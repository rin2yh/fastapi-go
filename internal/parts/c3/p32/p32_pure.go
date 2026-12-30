//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p31"
	"unsafe"
)

func Fn3361(m *base.Module, l0 int32) int32 {
	a := m.M
	var af, ol, b, om, fl, on, oo, op, fm, fn, bu, aa, fo, fp, fq, fr int32
	var fs, ft, b6, oq, or, os, ot, b7, fu, b8, fv, ou, b9, ov, bv, ca int32
	var ow, fw, cb, fx, fy, cc, fz, fA, cd, u, ay, fB, fC, ce, ox, oy int32
	var al, bw, ag, oz, oA, fD, fE, oB, fF, fG, cf, az, oC, oD, cg, ch int32
	var bx, ci, by, bz, cj, ck, bA, cl, oE, fH, fI, bB, oF, bC, fJ, fK int32
	var oG, fL, fM, cm, bD, fN, fO, fP, cn, fQ, fR, fS, fT, fU, co, cp int32
	var oH, oI, oJ, fV, oK, fW, cq, oL, fX, fY, oM, fZ, oN, f0, aA, f1 int32
	var f2, f3, f4, oO, oP, f5, oQ, f6, oR, oS, oT, f7, cr, oU, oV, oW int32
	var oX, cs, oY, oZ, f8, f9, o0, o1, B, o2, ct, ga, gb, o3, gc, o4 int32
	var gd, aB, o5, cu, bE, o6, o7, bF, ge, gf, gg, o8, o9, pa, cv, gh int32
	var gi, aC, pb, pc, bG, gj, aD, gk, pd, pe, pf, cw, gl, gm, bH, gn int32
	var pg, J, ph, bI, cx, pi, gp, cy, gq, pj, pk, pl, cz, gr, gs, cA int32
	var cB, gt, gu, gv, gw, pm, bJ, aE, gx, gy, gz, cC, gA, pn, po, pp int32
	var cD, gB, gC, cE, pq, cF, aF, pr, ps, pt, cG, gD, gE, cH, cI, gF int32
	var gG, gH, gI, pu, bK, pv, bL, cJ, pw, px, cK, aG, gJ, py, pz, pA int32
	var cL, gK, gL, cM, gM, gN, gO, aH, gP, pB, pC, cN, pD, gQ, cO, pE int32
	var pF, pG, cP, gR, gS, cQ, gT, gU, bM, pH, pI, pJ, pK, cR, pL, pM int32
	var pN, pO, bN, pP, pQ, pR, pS, gV, pT, pU, pV, pW, gW, pX, pY, pZ int32
	var p0, p1, am, p2, p3, p4, p5, p6, an, gX, gY, aI, gZ, p7, p8, p9 int32
	var g0, g1, aJ, g2, qa, qb, ao, qc, g3, cS, qd, qe, qf, cT, g4, g5 int32
	var g6, g7, bO, qg, qh, qi, qj, aK, qk, ql, qm, qn, g8, qo, qp, aL int32
	var r, g9, cU, ha, v, hb, hc, G, cV, hd, qq, qr, K, cW, cX, qs int32
	var qt, he, hf, qu, qv, ah, qw, hg, qx, qy, qz, hh, hi, hj, hk, hl int32
	var hm, hn, ho, qA, cY, qB, qC, qD, qE, qF, qG, qH, hp, ap, hq, qI int32
	var hr, L, bP, bQ, cZ, hs, ht, bR, c0, c1, hu, qJ, qK, N, c2, hv int32
	var qL, qM, qN, bS, hw, hx, hy, qO, qP, qQ, c3, qR, hz, hA, qS, qT int32
	var qU, qV, c4, hB, hC, hD, hE, c5, hF, hG, c6, hH, hI, qW, qX, bT int32
	var C, c7, hJ, qY, hK, w, c8, hL, hM, c9, da, db, hN, qZ, q0, dc int32
	var hO, q1, q2, hP, hQ, q3, q4, q5, q6, ai, k, hR, q7, hS, hT, q8 int32
	var q9, ra, hU, hV, dd, hW, hX, de, hY, hZ, df, h0, h1, dg, h2, bU int32
	var rb, h3, rc, rd, c, aM, re, rf, rg, rh, dh, ri, rj, rk, di, h4 int32
	var rl, rm, rn, h5, h6, ro, rp, h7, h8, dj, h9, ia, dk, aN, rq, rr int32
	var rs, rt, dl, ru, rv, rw, rx, ib, ic, ry, rz, id, ie, dm, ig, ih int32
	var dn, aO, rA, rB, rC, rD, do, rE, rF, rG, rH, ii, ij, rI, rJ, ik int32
	var il, dp, im, in, dq, aP, rK, rL, rM, rN, dr, rO, rP, rQ, rR, io int32
	var ip, rS, rT, iq, ir, ds, is, it, dt, aQ, rU, rV, rW, rX, du, rY int32
	var rZ, r0, r1, iu, iv, r2, r3, iw, ix, dv, iy, iz, dw, aR, r4, r5 int32
	var r6, r7, dx, r8, r9, sa, sb, iA, iB, sc, sd, iC, iD, dy, iE, iF int32
	var dz, aS, se, sf, sg, sh, dA, si, sj, sk, dB, iG, sl, sm, sn, iH int32
	var iI, so, sp, iJ, iK, dC, iL, iM, dD, aT, sq, sr, ss, st, dE, su int32
	var sv, sw, dF, iN, sx, sy, sz, iO, iP, sA, sB, iQ, iR, dG, iS, iT int32
	var dH, aU, sC, sD, sE, sF, dI, sG, sH, sI, sJ, iU, iV, sK, sL, iW int32
	var iX, dJ, iY, iZ, dK, aV, sM, sN, sO, sP, dL, sQ, sR, sS, sT, i0 int32
	var i1, sU, sV, i2, i3, dM, i4, i5, dN, aW, sW, sX, sY, sZ, dO, s0 int32
	var s1, s2, dP, i6, s3, s4, s5, i7, i8, s6, s7, i9, ja, dQ, jb, jc int32
	var dR, aX, s8, s9, ta, tb, dS, tc, td, te, tf, jd, je, tg, th, jf int32
	var jg, dT, jh, ji, dU, aY, ti, tj, tk, tl, dV, tm, tn, to, tp, jj int32
	var jk, tq, tr, jl, jm, dW, jn, jo, dX, aZ, ts, tt, tu, tv, dY, tw int32
	var tx, ty, tz, jp, jq, tA, tB, jr, js, dZ, jt, ju, d0, a0, tC, tD int32
	var tE, tF, d1, tG, tH, tI, tJ, jv, jw, tK, tL, jx, jy, d2, jz, jA int32
	var jB, tM, tN, a1, tO, jC, tP, jD, tQ, tR, d3, d4, jE, jF, d5, tS int32
	var jG, bV, d6, jH, jI, tT, tU, tV, jJ, jK, tW, tX, jL, jM, d7, jN int32
	var jO, d8, jP, tY, tZ, t0, d9, t1, jQ, jR, t2, t3, t4, t5, ea, jS int32
	var jT, eb, jU, jV, jW, t6, t7, aq, jX, jY, jZ, j0, aj, j1, j2, j3 int32
	var j4, O, a2, ec, t8, s, ed, t9, j5, ua, ub, l, uc, ee, j6, ud int32
	var ue, uf, bW, j7, j8, ef, a3, ug, uh, ui, uj, eg, uk, ul, um, un int32
	var j9, ka, uo, up, kb, kc, eh, kd, ke, ei, a4, uq, ur, us, ut, ej int32
	var uu, uv, uw, ux, kf, kg, uy, uz, kh, ki, ek, kj, kk, el, a5, uA int32
	var uB, uC, uD, em, uE, uF, uG, uH, kl, km, uI, uJ, kn, ko, en, kp int32
	var kq, eo, a6, uK, uL, uM, uN, ep, uO, uP, uQ, uR, kr, ks, uS, uT int32
	var kt, ku, eq, kv, kw, er, uU, uV, uW, es, uX, kx, ky, uY, uZ, u0 int32
	var u1, et, kz, kA, kB, kC, kD, kE, eu, kF, kG, kH, u2, u3, ev, ew int32
	var kI, ex, t, ey, kJ, kK, kL, u4, kM, P, ez, kN, kO, kP, eA, eB int32
	var kQ, u5, u6, eC, Q, bX, kR, u7, u8, kS, kT, a7, u9, va, vb, vc int32
	var ab, eD, vd, eE, ve, vf, vg, kU, vh, vi, kV, kW, kX, kY, kZ, k0 int32
	var k1, a8, vj, vk, vl, vm, ac, eF, vn, eG, vo, vp, vq, k2, vr, vs int32
	var k3, k4, k5, k6, k7, k8, k9, a9, vt, vu, vv, vw, ad, eH, vx, eI int32
	var vy, vz, vA, la, vB, vC, lb, lc, ld, le, lf, lg, lh, ba, vD, vE int32
	var vF, vG, ae, eJ, vH, eK, vI, vJ, vK, li, vL, vM, lj, lk, ll, lm int32
	var ln, lo, lp, vN, vO, vP, vQ, ak, vR, lq, lr, vS, vT, vU, ls, lt int32
	var eL, lu, lv, eM, lw, lx, ly, lz, eN, bY, vV, lA, vW, vX, j, bb int32
	var vY, vZ, v0, v1, eO, v2, v3, v4, v5, lB, lC, v6, v7, lD, lE, eP int32
	var lF, lG, lH, bc, v8, v9, wa, wb, eQ, wc, wd, we, eR, lI, wf, wg int32
	var wh, lJ, lK, wi, wj, lL, lM, eS, lN, lO, lP, bd, wk, wl, wm, wn int32
	var eT, wo, wp, wq, eU, lQ, wr, ws, wt, lR, lS, wu, wv, lT, lU, eV int32
	var lV, lW, lX, be, ww, wx, wy, wz, eW, wA, wB, wC, wD, lY, lZ, wE int32
	var wF, l1, l2, eX, l3, l4, l5, bf, wG, wH, wI, wJ, eY, wK, wL, wM int32
	var wN, l6, l7, wO, wP, l8, l9, eZ, ma, mb, mc, bg, wQ, wR, wS, wT int32
	var e0, wU, wV, wW, wX, md, me, wY, wZ, mf, mg, e1, mh, mi, mj, bh int32
	var w0, w1, w2, w3, e2, w4, w5, w6, w7, mk, ml, w8, w9, mm, mn, e3 int32
	var mo, mp, e4, xa, xb, bi, xc, mq, xd, mr, xe, xf, e5, e6, ms, mt int32
	var e7, xg, mu, e8, mv, mw, xh, xi, xj, mx, my, xk, xl, mz, mA, e9 int32
	var mB, mC, mD, mE, xm, xn, xo, fa, xp, mF, bZ, mG, xq, xr, xs, xt int32
	var fb, mH, mI, mJ, mK, mL, xu, xv, ar, mM, mN, xw, xx, xy, as, mO int32
	var bj, mP, xz, xA, xB, mQ, mR, at, mS, mT, xC, xD, xE, mU, mV, mW int32
	var mX, mY, H, I, mZ, m0, m1, fc, m2, m3, m4, m5, m6, m7, m8, m9 int32
	var fd, fe, ff, fg, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, R, S, T, bk, bl, bm, nG, x, y, z, A, nH int32
	var bn, bo, bp, bq, br, xF, xG, xH, bs, bt, nI, D, E, F, n, o int32
	var p, q, nJ, au, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV int32
	var xI, xJ, xK, fh, nW, nX, nY, b0, b1, av, U, V, nZ, n0, n1, fi int32
	var d, e, f, g, h, i, b2, n2, n3, W, aw, X, Y, Z, ax, b3 int32
	var n4, n5, b4, n6, n7, n8, n9, oa, ob, oc, od, oe, of, xL, og, xM int32
	var xN, fj, oh, b5, xO, oi, oj, xP, xQ, xR, xS, xT, xU, ok, fk int32
	var xV, xW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ou, qw, qR, q7, ri, ru, rE, rO, rY, r8, si, su, sG, sQ, s0, tc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tm, tw, tG, t1, uk, uu, uE, uO, uX, vd, vn, vx, vH, vR, v2, wc
	_, _, _, _, _, _ = wo, wA, wK, wU, w4, xp
	af = 0
	ol = m.G0
	b = ol - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	om = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[0])))
	if fl == af {
		goto bH
	}
	if fl == l0 {
		fk = af
		goto z
	}
	on = m.G1
	oo = m.G6
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	m.Env.PyErr_SetString(m, op, on+103074)
	a = m.M
	fk = -1
z:
	m.G0 = b + 272
	return fk
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	fm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fm {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fm + 1
bI:
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[0]))) = l0
	bu = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[1]))) = bu
	aa = 1
	if bu == 0 {
		av = aa
		goto i
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fo {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fo + 1
bJ:
	fp = m.G1
	fq = m.Env.PyImport_AddModuleRef(m, fp+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[2]))) = fq
	if fq == 0 {
		av = aa
		goto i
	}
	fr = m.G1
	fs = m.Env.PyImport_AddModuleRef(m, fr+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3]))) = fs
	if fs == 0 {
		av = aa
		goto i
	}
	ft = 0
	b6 = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	or = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[2])))
	os = m.Env.PyObject_SetAttrString(m, oq, b6+84169, or)
	a = m.M
	if os < ft {
		U = ft
		V = aa
		goto e
	}
	ot = m.G7
	b7 = *(*int32)(unsafe.Add(a, uint32(ot)))
	if b7&-65536 == 51314688 {
		goto A
	}
	fu = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b7)>>(uint(fu)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b8 + 50168
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b8 + 46433
	fv = b + 64
	ou = m.Env.PyOS_snprintf(m, fv, int32(200), b8+68343, b+fu)
	a = m.M
	b9 = 0
	ov = m.Env.PyErr_WarnEx(m, b9, fv, int32(1))
	a = m.M
	if b9 <= ov {
		goto A
	}
	bv = 0
	d = b9
	e = 1
	f = bv
	g = bv
	h = bv
	i = bv
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b2 == 0 {
		W = d
		aw = e
		X = f
		Y = g
		Z = h
		ax = i
		goto k
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < n2 {
		W = d
		aw = e
		X = f
		Y = g
		Z = h
		ax = i
		goto k
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = n3
	if n3 != 0 {
		W = d
		aw = e
		X = f
		Y = g
		Z = h
		ax = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	W = d
	aw = e
	X = f
	Y = g
	Z = h
	ax = i
k:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b3 == 0 {
		goto p
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < n4 {
		goto p
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = n5
	if n5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b4 == 0 {
		goto q
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < n6 {
		goto q
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = n7
	if n7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
q:
	if Z == 0 {
		goto r
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < n8 {
		goto r
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n9
	if n9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	oa = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oa {
		goto s
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ob
	if ob != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	oc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oc {
		goto t
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = od
	if od != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if Y == 0 {
		goto u
	}
	oe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < oe {
		goto u
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = of
	if of != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
u:
	xL = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[0])))
	if og == 0 {
		goto bK
	}
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[1])))
	if ax^1|base.B2i32(xN == 0) != 0 {
		b5 = og
		goto bL
	}
	fj = m.G1
	Fn3370(m, fj+50163, aw, fj+2398)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[0])))
	if oh == 0 {
		goto h
	}
	b5 = oh
bL:
	xO = m.G1
	*(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[0]))) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < oi {
		goto h
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = oj
	if oj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
h:
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[0])))
	if xU != 0 {
		goto bM
	}
	ok = -1
bN:
	fk = ok
	goto z
B:
	fi = 0
	d = nZ
	e = n0
	f = n1
	g = fi
	h = fi
	i = fi
	goto a
e:
	nZ = U
	n0 = V
	n1 = 0
	goto B
i:
	U = 0
	V = av
	goto e
A:
	ca = 0
	ow = m.G1
	fw = m.Env.PyTuple_New(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[4]))) = fw
	if fw == ca {
		U = ca
		V = aa
		goto e
	}
	cb = 0
	fx = m.G1
	fy = m.Env.PyBytes_FromStringAndSize(m, fx+104833, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[5]))) = fy
	if fy == cb {
		U = cb
		V = aa
		goto e
	}
	cc = 0
	fz = m.G1
	fA = m.Env.PyUnicode_FromStringAndSize(m, fz+104833, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[6]))) = fA
	if fA == cc {
		U = cc
		V = aa
		goto e
	}
	cd = 0
	u = m.Env.PyBytes_FromStringAndSize(m, cd, int32(2886))
	a = m.M
	if u == cd {
		U = cd
		V = aa
		goto e
	}
	ay = u + 16
	fB = 0
	fC = fB
	ce = fB
bO:
	ox = m.G1
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox+322240+ce))))
	al = fC
	bw = oy | 65280
	ag = ce + 1
bP:
	if bw&1 == 0 {
		goto bQ
	}
	oz = m.G1
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz+322240+ag))))
	*(*uint8)(unsafe.Add(a, uint32(ay+al))) = uint8(oA)
	fD = 1
	by = al + fD
	bz = ag + fD
bR:
	if 2886 <= uint32(by) {
		goto bS
	}
	if bw&512 == 0 {
		fC = by
		ce = bz
		goto bO
	}
	al = by
	bw = int32(uint32(bw) >> 1)
	ag = bz
	goto bP
bS:
	if bz != 2012 {
		goto bT
	}
	cj = 0
	ck = cj
	bA = cj
	cl = cj
bU:
	oE = m.G1
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(oE+321632+bA))))
	fI = 0
	bB = m.Env.PyUnicode_DecodeUTF8(m, ay+ck, fH, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	if bB == fI {
		bC = bB
		goto C
	}
	if uint32(cl) < 12 {
		bC = bB
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = oF
C:
	if bC != 0 {
		goto bV
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fJ {
		goto D
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fK
	if fK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	U = 0
	V = 1
	goto e
bQ:
	fE = ag + 2
	oB = m.G1
	fF = oB + 322240 + ag
	fG = int32(*(*int8)(unsafe.Add(a, uint32(fF))))
	cf = fG & 255
	az = int32(*(*uint8)(unsafe.Add(a, uint32(fF+1))))
	if fG <= -1 {
		goto bW
	}
	cg = fE
	ch = cf
	bx = az
E:
	ci = bx + 3
	if ci == 0 {
		goto bX
	}
	base.MemoryCopy(m, ay+al, ay+(al-(ch+bx))+-3, ci)
bX:
	by = ci + al
	bz = cg
	goto bR
bW:
	if !(base.I32_extend8_s(az) < 0) {
		cg = fE
		ch = az<<2&384 + cf
		bx = az & 31
		goto E
	}
	oC = m.G1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(oC+322240+ag+2))))
	cg = ag + 3
	ch = az<<7&16256 + cf
	bx = oD
	goto E
o:
	nZ = 0
	n0 = b0
	n1 = b1
	goto B
F:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	U = 0
	V = nY
	goto e
bT:
	xI = m.G1
	xJ = m.G6
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)))
	m.Env.PyErr_SetString(m, xK, xI+67512)
	a = m.M
	fh = 1
	nW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nW {
		b0 = fh
		b1 = 0
		goto o
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nX
	if nX != 0 {
		b0 = fh
		b1 = 0
		goto o
	}
	nY = fh
	goto F
bY:
	cm = fL
	bD = -96
bZ:
	fN = m.G1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN+322144+bD+96))))
	fP = m.Env.PyBytes_FromStringAndSize(m, ay+cm, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fN+904980+bD+844))) = fP
	if fP != 0 {
		goto b0
	}
	cn = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fQ {
		b0 = cn
		b1 = 0
		goto o
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fR
	if fR != 0 {
		b0 = cn
		b1 = 0
		goto o
	}
	nY = cn
	goto F
bV:
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(oG+904980+bA+244))) = bC
	fL = ck + fH
	fM = cl + 1
	if fM != 126 {
		ck = fL
		bA = bA + 4
		cl = fM
		goto bU
	}
	goto bY
b1:
	fT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fT {
		goto G
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fU
	if fU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	co = 244
b2:
	cp = 1
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH+904980+co)))
	oJ = m.Env.PyObject_Hash(m, oI)
	a = m.M
	if oJ == -1 {
		av = cp
		goto i
	}
	fV = co + 4
	if fV != 844 {
		co = fV
		goto b2
	}
	oK = m.G1
	fW = m.Env.PyFloat_FromDouble(m, float64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[7]))) = fW
	if fW == 0 {
		av = cp
		goto i
	}
	cq = 0
	oL = m.G1
	fX = m.Env.PyLong_FromLong(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[8]))) = fX
	if fX == cq {
		U = cq
		V = cp
		goto e
	}
	fY = 1
	oM = m.G1
	fZ = m.Env.PyLong_FromLong(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[9]))) = fZ
	if fZ == 0 {
		av = fY
		goto i
	}
	oN = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oN
	f0 = 1
	aA = m.Env.PyTuple_Pack(m, f0, b)
	a = m.M
	if aA == 0 {
		goto b3
	}
	f1 = m.G1
	f2 = Fn3362(m, 0, f1+728384, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[10]))) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f3 {
		f5 = f2
		goto b4
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f4
	if f4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b5:
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[10])))
	f5 = oP
b4:
	if f5 != 0 {
		goto b6
	}
b3:
	oQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oQ != 0 {
		nK = f0
		goto H
	}
b6:
	f6 = 0
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR != 0 {
		au = f6
		goto j
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[11])))
	if oT == 0 {
		goto I
	}
	f7 = 0
	cr = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[0])))
	oV = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	oW = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[13])))
	oX = m.Env.PyObject_SetAttr(m, oU, oV, oW)
	a = m.M
	if f7 <= oX {
		goto I
	}
	nN = 0
	nO = 1
	nP = f7
b7:
	nQ = 0
	nR = nN
	nS = nO
	nT = nP
	nU = nQ
	nV = nQ
b8:
	d = nR
	e = nS
	f = nT
	g = nU
	h = nV
	i = 1
	goto a
b0:
	fS = bD + 4
	if fS != 0 {
		cm = cm + fO
		bD = fS
		goto bZ
	}
	goto b1
J:
	nN = nL
	nO = nM
	nP = 0
	goto b7
H:
	nL = 0
	nM = nK
	goto J
j:
	nL = au
	nM = 1
	goto J
I:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		au = f6
		goto j
	}
	oY = m.G1
	oZ = m.Env.PyDict_GetItemString(m, cs, oY+50168)
	a = m.M
	if oZ != 0 {
		goto b9
	}
	f8 = 0
	f9 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[0])))
	o1 = m.Env.PyDict_SetItemString(m, cs, f9+50168, o0)
	a = m.M
	if o1 < f8 {
		au = f8
		goto j
	}
b9:
	B = m.G1
	o2 = m.G32
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))) = o2
	ct = m.G11
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15]))) = ct
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16]))) = ct
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17]))) = ct
	ga = B + 905648
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18]))) = ga
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19]))) = B + 905720
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = ga
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21]))) = B + 905612
	gb = 0
	o3 = Fn3363(m)
	a = m.M
	if o3 < gb {
		au = gb
		goto j
	}
	gc = 0
	o4 = Fn3364(m)
	a = m.M
	if o4 < gc {
		au = gc
		goto j
	}
	gd = 0
	aB = 1
	o5 = Fn3365(m)
	a = m.M
	if !(gd <= o5) {
		cu = 0
		d = gd
		e = 1
		f = cu
		g = cu
		h = cu
		i = aB
		goto a
	}
	bE = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[22])))
	bF = Fn3366(m, o7, bE, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	ge = 3
	if bF == bE {
		R = ge
		S = bE
		T = aB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	gf = 0
	gg = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	o9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[22])))
	pa = m.Env.PyDict_SetItem(m, o8, o9, bF)
	a = m.M
	if pa < gf {
		R = ge
		S = gf
		T = aB
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gh {
		goto K
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gi
	if gi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[23])))
	bG = Fn3366(m, pc, aC, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	gj = 4
	if bG == aC {
		R = gj
		S = aC
		T = aB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	aD = 0
	gk = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[1])))
	pe = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[23])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, bG)
	a = m.M
	if pf < aD {
		d = aD
		e = gj
		f = aD
		g = aD
		h = aD
		i = aB
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gl {
		goto L
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = gm
	if gm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
L:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	gn = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	J = 1
	ph = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[25])))
	bI = Fn3366(m, ph, b+64, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	cx = 5
	if bI == bH {
		D = bH
		E = cx
		F = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	pi = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[24])))
	cy = Fn3367(m, bI, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	if cy == 0 {
		D = bH
		E = cx
		F = J
		goto d
	}
	gq = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	pl = m.Env.PyDict_SetItem(m, pk, gp, cy)
	a = m.M
	if pl < gq {
		R = cx
		S = gq
		T = J
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gr {
		goto M
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gs
	if gs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
M:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gt {
		goto N
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gu
	if gu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
N:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gv
	gw = m.G1
	xV = *(*int64)(unsafe.Add(a, uint32(gw)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(xV, int64(32))
	pm = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[27])))
	bJ = Fn3366(m, pm, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	aE = 6
	if bJ == gv {
		D = cA
		E = aE
		F = J
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[26])))
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[28])))
	cC = Fn3367(m, bJ, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cC
	if cC == 0 {
		D = cA
		E = aE
		F = J
		goto d
	}
	gA = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[1])))
	pp = m.Env.PyDict_SetItem(m, po, gz, cC)
	a = m.M
	if pp < gA {
		R = aE
		S = gA
		T = J
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gB {
		goto O
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = gC
	if gC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
O:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	pq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = Fn3367(m, pq, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	if cF == cE {
		R = aE
		S = cE
		T = J
		goto f
	}
	aF = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	pt = m.Env.PyDict_SetItem(m, ps, gy, cF)
	a = m.M
	if pt < aF {
		d = aF
		e = aE
		f = aF
		g = aF
		h = aF
		i = J
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gD = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gD {
		goto P
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gE
	if gE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
P:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gF {
		goto Q
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gG
	if gG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Q:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gH
	gI = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pu
	bK = 1
	pv = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[30])))
	bL = Fn3366(m, pv, b+64, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	cJ = 7
	if bL == gH {
		D = cH
		E = cJ
		F = bK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[29])))
	cK = Fn3367(m, bL, px)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	if cK == 0 {
		D = cH
		E = cJ
		F = bK
		goto d
	}
	aG = 0
	gJ = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[1])))
	pz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[30])))
	pA = m.Env.PyDict_SetItem(m, py, pz, cK)
	a = m.M
	if pA < aG {
		d = aG
		e = cJ
		f = aG
		g = aG
		h = aG
		i = bK
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
S:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3368(m, aH, b+60, b+48, b+44)
	a = m.M
	gP = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[32])))
	cN = Fn3366(m, pC, b+64, 1)
	a = m.M
	if cN == gO {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	pD = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[31])))
	cO = Fn3367(m, cN, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	if cO == 0 {
		goto v
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[1])))
	pG = m.Env.PyDict_SetItem(m, pF, gQ, cO)
	a = m.M
	if pG < 0 {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gR = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gR {
		goto T
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = gS
	if gS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gT {
		goto U
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gU
	if gU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
U:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	pH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3360(m, pH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	pI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3360(m, pI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bM
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3360(m, pJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
ca:
	am = m.G1
	xW = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xW
	p2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p6
	an = Fn3373(m, b+64, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	gX = 1
	gY = 13
	if an == 0 {
		bs = gY
		bt = gX
		goto l
	}
	aI = 0
	gZ = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[1])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[38])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, an)
	a = m.M
	if p9 < aI {
		d = aI
		e = gY
		f = aI
		g = aI
		h = aI
		i = gX
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g0 {
		goto V
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g1
	if g1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	aJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3368(m, aJ, b+44, b+48, b+60)
	a = m.M
	g2 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[32])))
	ao = Fn3366(m, qb, b+64, 1)
	a = m.M
	if ao == 0 {
		goto w
	}
	qc = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[33])))
	cS = Fn3367(m, ao, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	if cS == 0 {
		goto w
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[1])))
	qf = m.Env.PyDict_SetItem(m, qe, g3, cS)
	a = m.M
	if qf < 0 {
		goto w
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < g4 {
		goto W
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = g5
	if g5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g6 {
		goto X
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g7
	if g7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bO
	qg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3360(m, qg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bO
	qh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn3360(m, qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	qi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3360(m, qi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
cb:
	qG = m.G16
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qH
	hp = 1
	ap = m.Env.PyTuple_FromArray(m, b+64, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if ap != 0 {
		goto cc
	}
	mZ = 31
	m0 = 0
	m1 = hp
cd:
	fc = 0
	W = fc
	aw = mZ
	X = fc
	Y = fc
	Z = m0
	ax = m1
	goto k
b:
	nJ = 0
	d = n
	e = o
	f = p
	g = nJ
	h = nJ
	i = q
	goto a
d:
	n = D
	o = E
	p = 0
	q = F
	goto b
l:
	nI = 0
	n = nI
	o = bs
	p = nI
	q = bt
	goto b
m:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	xG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	xH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3372(m, aJ, xF, xG, xH)
	a = m.M
	nR = bn
	nS = bo
	nT = bp
	nU = bq
	nV = br
	goto b8
c:
	nH = 0
	d = nH
	e = x
	f = y
	g = z
	h = nH
	i = A
	goto a
n:
	nG = 0
	W = nG
	aw = bk
	X = bl
	Y = nG
	Z = bm
	ax = 1
	goto k
f:
	n = 0
	o = R
	p = S
	q = T
	goto b
v:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3360(m, pK)
	a = m.M
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	pL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3360(m, pL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	pM = m.G3
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = Fn3369(m, aH, pN)
	a = m.M
	if pO != 0 {
		goto ce
	}
	gV = 9
cf:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3372(m, aH, pT, pU, pV)
	a = m.M
	n = cR
	o = gV
	p = 0
	q = 1
	goto b
cg:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3360(m, pW)
	a = m.M
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gW
	pX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3360(m, pX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3360(m, pY)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3372(m, aH, pZ, p0, p1)
	a = m.M
	goto ca
ce:
	bN = m.G1
	Fn3370(m, bN+50168, 9, bN+2398)
	a = m.M
	Fn3371(m, aH, b+56, b+52, b+40)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
	pR = m.G5
	pS = m.Env.PyDict_SetItem(m, pP, pQ, pR)
	a = m.M
	if 0 <= pS {
		goto cg
	}
	gV = 11
	goto cf
w:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3360(m, qj)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	qk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3360(m, qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	Fn3360(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	ql = m.G3
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = Fn3369(m, aJ, qm)
	a = m.M
	if qn != 0 {
		goto ch
	}
	g9 = 25
ci:
	cU = 0
	bn = cU
	bo = g9
	bp = cU
	bq = cU
	br = aK
	goto m
cj:
	ha = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ha {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ha + 1
ck:
	v = Fn3374(m, r)
	a = m.M
	if v != 0 {
		goto cl
	}
	cW = r
	cX = 0
Y:
	bn = cW
	bo = aL
	bp = cX
	bq = 0
	br = r
	goto m
ch:
	g8 = m.G1
	Fn3370(m, g8+50168, 25, g8+2398)
	a = m.M
	Fn3371(m, aJ, b+40, b+52, b+56)
	a = m.M
	qo = m.G16
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qp
	aL = 27
	r = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if r != 0 {
		goto cj
	}
	g9 = aL
	goto ci
cm:
	if v == r {
		goto Z
	}
	qs = m.G1
	qt = m.Env.PyDict_SetItemString(m, K, qs+84701, r)
	a = m.M
	if 0 <= qt {
		goto Z
	}
	bn = G
	bo = aL
	bp = v
	bq = K
	br = r
	goto m
cl:
	hb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hb {
		goto aa
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hc
	if hc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aa:
	G = Fn3375(m, v)
	a = m.M
	if G == 0 {
		cW = 0
		cX = v
		goto Y
	}
	cV = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[33])))
	qq = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[39])))
	qr = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[40])))
	K = Fn3376(m, G, v, hd, hd, qq, qr)
	a = m.M
	if K != 0 {
		goto cm
	}
	cW = G
	cX = v
	goto Y
Z:
	he = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hf
	if hf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[33])))
	ah = Fn3377(m, G, qv, v, K)
	a = m.M
	if ah == 0 {
		bn = G
		bo = aL
		bp = v
		bq = K
		br = aK
		goto m
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	hg = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[1])))
	qy = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[33])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, ah)
	a = m.M
	if !(0 <= qz) {
		bn = G
		bo = aL
		bp = v
		bq = K
		br = ah
		goto m
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hh {
		goto ac
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hi
	if hi != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	hj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hj {
		goto ad
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hk
	if hk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	hl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hl {
		goto ae
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hm
	if hm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ae:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto af
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3360(m, qA)
	a = m.M
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	qB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3360(m, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	qC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3360(m, qC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	qD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3372(m, aJ, qD, qE, qF)
	a = m.M
	goto cb
ag:
	d = nE
	e = 46
	f = c
	g = nF
	h = 0
	i = k
	goto a
ah:
	nD = 0
	d = nD
	e = 72
	f = c
	g = nC
	h = nD
	i = k
	goto a
ai:
	nB = 0
	d = nB
	e = 94
	f = c
	g = nA
	h = nB
	i = k
	goto a
aj:
	nz = 0
	d = nz
	e = 107
	f = c
	g = ny
	h = nz
	i = k
	goto a
ak:
	nx = 0
	d = nx
	e = 112
	f = c
	g = nw
	h = nx
	i = k
	goto a
al:
	nv = 0
	d = nv
	e = 126
	f = c
	g = nu
	h = nv
	i = k
	goto a
am:
	nt = 0
	d = nt
	e = 137
	f = c
	g = ns
	h = nt
	i = k
	goto a
an:
	nr = 0
	d = nr
	e = 177
	f = c
	g = nq
	h = nr
	i = k
	goto a
ao:
	np = 0
	d = np
	e = 217
	f = c
	g = no
	h = np
	i = k
	goto a
ap:
	nn = 0
	d = nn
	e = 225
	f = c
	g = nm
	h = nn
	i = k
	goto a
aq:
	nl = 0
	d = nl
	e = 233
	f = c
	g = nk
	h = nl
	i = k
	goto a
ar:
	nj = 0
	d = nj
	e = 263
	f = c
	g = ni
	h = nj
	i = k
	goto a
as:
	nh = 0
	d = nh
	e = 266
	f = c
	g = ng
	h = nh
	i = k
	goto a
at:
	nf = 0
	d = nf
	e = 270
	f = c
	g = ne
	h = nf
	i = k
	goto a
au:
	nd = 0
	d = nd
	e = 274
	f = c
	g = nc
	h = nd
	i = k
	goto a
av:
	nb = 0
	d = nb
	e = 277
	f = c
	g = na
	h = nb
	i = bV
	goto a
x:
	fg = 0
	d = fg
	e = fd
	f = fg
	g = fe
	h = fg
	i = ff
	goto a
aw:
	m9 = 0
	d = m9
	e = 286
	f = s
	g = m8
	h = m9
	i = O
	goto a
ax:
	m7 = 0
	d = m7
	e = 289
	f = s
	g = m6
	h = m7
	i = O
	goto a
ay:
	m5 = 0
	d = m5
	e = 292
	f = s
	g = m4
	h = m5
	i = O
	goto a
az:
	m3 = 0
	d = m3
	e = 295
	f = s
	g = m2
	h = m3
	i = O
	goto a
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	hq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hq {
		hr = ap
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hq + 1
	qI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hr = qI
cn:
	L = Fn3374(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	bP = 1
	bQ = 31
	if L == 0 {
		bs = bQ
		bt = bP
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hs = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hs {
		goto aA
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ht
	if ht != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aA:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	c0 = Fn3375(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c0
	if c0 == bR {
		D = bR
		E = bQ
		F = bP
		goto d
	}
	c1 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[41])))
	qJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[39])))
	qK = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[42])))
	N = Fn3376(m, c0, L, hu, hu, qJ, qK)
	a = m.M
	if N == 0 {
		D = bR
		E = bQ
		F = bP
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == c2 {
		bS = c2
		goto co
	}
	hv = 0
	qL = m.G1
	qM = m.Env.PyDict_SetItemString(m, N, qL+84701, c2)
	a = m.M
	if qM < hv {
		x = bQ
		y = N
		z = hv
		A = bP
		goto c
	}
	qN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bS = qN
co:
	hw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hw {
		goto aB
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hx
	if hx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aB:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	qQ = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[41])))
	c3 = Fn3377(m, qP, qQ, L, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	if c3 == 0 {
		bk = 31
		bl = N
		bm = hy
		goto n
	}
	qR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	hz = 0
	hA = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	qT = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[41])))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qV = m.Env.PyDict_SetItem(m, qS, qT, qU)
	a = m.M
	if !(hz <= qV) {
		n = hz
		o = 31
		p = N
		q = 1
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hB {
		goto aC
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = hC
	if hC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hD {
		goto aD
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hE
	if hE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aD:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aE:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	hH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hH {
		goto aF
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hI
	if hI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	qW = m.G16
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qX
	bT = 1
	C = m.Env.PyTuple_FromArray(m, b+64, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	c7 = 36
	if C == 0 {
		D = c6
		E = c7
		F = bT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	hJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hJ {
		hK = C
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = hJ + 1
	qY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hK = qY
cp:
	w = Fn3374(m, hK)
	a = m.M
	if w == 0 {
		D = c6
		E = c7
		F = bT
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hL = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aG:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	da = Fn3375(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if da == c9 {
		x = c7
		y = w
		z = c9
		A = bT
		goto c
	}
	db = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[34])))
	qZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[39])))
	q0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[43])))
	dc = Fn3376(m, da, w, hN, hN, qZ, q0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dc
	if dc == 0 {
		bk = 36
		bl = w
		bm = 0
		goto n
	}
	if w == C {
		goto cq
	}
	hO = 0
	q1 = m.G1
	q2 = m.Env.PyDict_SetItemString(m, dc, q1+84701, C)
	a = m.M
	if !(hO <= q2) {
		n = hO
		o = 36
		p = w
		q = 1
		goto b
	}
cq:
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hP {
		goto aH
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ
	if hQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q5 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[34])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = Fn3377(m, q4, q5, w, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	k = 1
	hR = 36
	if ai == 0 {
		R = hR
		S = w
		T = k
		goto f
	}
	q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	hS = 0
	hT = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	q9 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[34])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, ai)
	a = m.M
	if ra < hS {
		x = hR
		y = w
		z = hS
		A = k
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hU {
		goto aI
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hV
	if hV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aK:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = df
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aL:
	dg = 40
	h2 = 0
	bU = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[4])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	rc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[39])))
	rd = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[44])))
	c = Fn3376(m, h2, rb, h3, h3, rc, rd)
	a = m.M
	if c == h2 {
		D = df
		E = dg
		F = k
		goto d
	}
	aM = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[45])))
	rf = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[39])))
	rg = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[1])))
	rh = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[46])))
	dh = Fn3378(m, aM+727904, re, rf, rg, rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh
	if dh == 0 {
		nE = df
		nF = 0
		goto ag
	}
	ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dh)
	a = m.M
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	di = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(rk)+64)) = di
	h4 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h4 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = h4 + 1
cr:
	rl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rm = m.G11
	rn = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[48])))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rl != rm {
		goto cs
	}
	ro = m.Env.PyDict_SetItem(m, c, h5, h6)
	a = m.M
	h7 = ro
ct:
	h8 = 0
	if h8 <= h7 {
		goto cu
	}
	nE = 0
	nF = h8
	goto ag
cs:
	rp = m.Env.PyObject_SetItem(m, c, h5, h6)
	a = m.M
	h7 = rp
	goto ct
cu:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < h9 {
		goto aM
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ia
	if ia != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
aM:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	aN = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[49])))
	rr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	rs = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	rt = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	dl = Fn3378(m, aN+727920, rq, rr, rs, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	if dl == dk {
		nC = dk
		goto ah
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rw = m.G11
	rx = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[51])))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rv != rw {
		goto cv
	}
	ry = m.Env.PyDict_SetItem(m, c, ib, ic)
	a = m.M
	id = ry
cw:
	ie = 0
	if id < ie {
		nC = ie
		goto ah
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ig = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ig {
		goto aN
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ih
	if ih != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aN:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	aO = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[52])))
	rB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	rC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[1])))
	rD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[53])))
	do = Fn3378(m, aO+727936, rA, rB, rC, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = do
	if do == dn {
		nA = dn
		goto ai
	}
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rG = m.G11
	rH = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[54])))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rF != rG {
		goto cx
	}
	rI = m.Env.PyDict_SetItem(m, c, ii, ij)
	a = m.M
	ik = rI
cy:
	il = 0
	if ik < il {
		nA = il
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < im {
		goto aO
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = in
	if in != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aO:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	aP = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[55])))
	rL = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	rM = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[1])))
	rN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[56])))
	dr = Fn3378(m, aP+727952, rK, rL, rM, rN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	if dr == dq {
		ny = dq
		goto aj
	}
	rO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rQ = m.G11
	rR = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[57])))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rP != rQ {
		goto cz
	}
	rS = m.Env.PyDict_SetItem(m, c, io, ip)
	a = m.M
	iq = rS
cA:
	ir = 0
	if iq < ir {
		ny = ir
		goto aj
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	is = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < is {
		goto aP
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = it
	if it != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aP:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	aQ = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[58])))
	rV = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[39])))
	rW = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[1])))
	rX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[59])))
	du = Fn3378(m, aQ+727968, rU, rV, rW, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	if du == dt {
		nw = dt
		goto ak
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r0 = m.G11
	r1 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[60])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if rZ != r0 {
		goto cB
	}
	r2 = m.Env.PyDict_SetItem(m, c, iu, iv)
	a = m.M
	iw = r2
cC:
	ix = 0
	if iw < ix {
		nw = ix
		goto ak
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iy = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < iy {
		goto aQ
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = iz
	if iz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aQ:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	aR = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[61])))
	r5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[39])))
	r6 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	r7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	dx = Fn3378(m, aR+727984, r4, r5, r6, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	if dx == dw {
		nu = dw
		goto al
	}
	r8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = m.G11
	sb = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[63])))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r9 != sa {
		goto cD
	}
	sc = m.Env.PyDict_SetItem(m, c, iA, iB)
	a = m.M
	iC = sc
cE:
	iD = 0
	if iC < iD {
		nu = iD
		goto al
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iE {
		goto aR
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iF
	if iF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aR:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	aS = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[64])))
	sf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[39])))
	sg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[1])))
	sh = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
	dA = Fn3378(m, aS+728000, se, sf, sg, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	if dA == dz {
		ns = dz
		goto am
	}
	si = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dB = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(sk)+64)) = dB
	iG = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iG {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = iG + 1
cF:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sm = m.G11
	sn = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[67])))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if sl != sm {
		goto cG
	}
	so = m.Env.PyDict_SetItem(m, c, iH, iI)
	a = m.M
	iJ = so
cH:
	iK = 0
	if iJ < iK {
		ns = iK
		goto am
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iL {
		goto aS
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iM
	if iM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aS:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dD
	aT = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	sr = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[39])))
	ss = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[1])))
	st = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[69])))
	dE = Fn3378(m, aT+728016, sq, sr, ss, st)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	if dE == dD {
		nq = dD
		goto an
	}
	su = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dF = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(sw)+64)) = dF
	iN = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iN {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iN + 1
cI:
	sx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sy = m.G11
	sz = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[70])))
	iP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if sx != sy {
		goto cJ
	}
	sA = m.Env.PyDict_SetItem(m, c, iO, iP)
	a = m.M
	iQ = sA
cK:
	iR = 0
	if iQ < iR {
		nq = iR
		goto an
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iS {
		goto aT
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = iT
	if iT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aT:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dH
	aU = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[71])))
	sD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[39])))
	sE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[1])))
	sF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[72])))
	dI = Fn3378(m, aU+728032, sC, sD, sE, sF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dI
	if dI == dH {
		no = dH
		goto ao
	}
	sG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = m.G11
	sJ = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[73])))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if sH != sI {
		goto cL
	}
	sK = m.Env.PyDict_SetItem(m, c, iU, iV)
	a = m.M
	iW = sK
cM:
	iX = 0
	if iW < iX {
		no = iX
		goto ao
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iY {
		goto aU
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iZ
	if iZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aU:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	aV = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[74])))
	sN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[39])))
	sO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[1])))
	sP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	dL = Fn3378(m, aV+728048, sM, sN, sO, sP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL
	if dL == dK {
		nm = dK
		goto ap
	}
	sQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	sR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sS = m.G11
	sT = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[76])))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if sR != sS {
		goto cN
	}
	sU = m.Env.PyDict_SetItem(m, c, i0, i1)
	a = m.M
	i2 = sU
cO:
	i3 = 0
	if i2 < i3 {
		nm = i3
		goto ap
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < i4 {
		goto aV
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = i5
	if i5 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aV:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	aW = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[77])))
	sX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	sY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[1])))
	sZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[78])))
	dO = Fn3378(m, aW+728064, sW, sX, sY, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dO
	if dO == dN {
		nk = dN
		goto aq
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dP = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(s2)+64)) = dP
	i6 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < i6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = i6 + 1
cP:
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s4 = m.G11
	s5 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[80])))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s3 != s4 {
		goto cQ
	}
	s6 = m.Env.PyDict_SetItem(m, c, i7, i8)
	a = m.M
	i9 = s6
cR:
	ja = 0
	if i9 < ja {
		nk = ja
		goto aq
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jb = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jb {
		goto aW
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jc
	if jc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aW:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dR
	aX = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[81])))
	s9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	ta = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[1])))
	tb = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[82])))
	dS = Fn3378(m, aX+728080, s8, s9, ta, tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	if dS == dR {
		ni = dR
		goto ar
	}
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	td = *(*int32)(unsafe.Add(a, uint32(c)+4))
	te = m.G11
	tf = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[83])))
	je = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if td != te {
		goto cS
	}
	tg = m.Env.PyDict_SetItem(m, c, jd, je)
	a = m.M
	jf = tg
cT:
	jg = 0
	if jf < jg {
		ni = jg
		goto ar
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jh = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jh {
		goto aX
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ji
	if ji != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aX:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	aY = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[84])))
	tj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[39])))
	tk = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	tl = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[85])))
	dV = Fn3378(m, aY+728096, ti, tj, tk, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	if dV == dU {
		ng = dU
		goto as
	}
	tm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	to = m.G11
	tp = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[86])))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if tn != to {
		goto cU
	}
	tq = m.Env.PyDict_SetItem(m, c, jj, jk)
	a = m.M
	jl = tq
cV:
	jm = 0
	if jl < jm {
		ng = jm
		goto as
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jn = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < jn {
		goto aY
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = jo
	if jo != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aY:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	aZ = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[87])))
	tt = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[39])))
	tu = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	tv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	dY = Fn3378(m, aZ+728112, ts, tt, tu, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	if dY == dX {
		ne = dX
		goto at
	}
	tw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ty = m.G11
	tz = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[89])))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if tx != ty {
		goto cW
	}
	tA = m.Env.PyDict_SetItem(m, c, jp, jq)
	a = m.M
	jr = tA
cX:
	js = 0
	if jr < js {
		ne = js
		goto at
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jt = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < jt {
		goto aZ
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ju
	if ju != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aZ:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d0
	a0 = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[90])))
	tD = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	tE = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[1])))
	tF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	d1 = Fn3378(m, a0+728128, tC, tD, tE, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d1
	if d1 == d0 {
		nc = d0
		goto au
	}
	tG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tI = m.G11
	tJ = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[92])))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if tH != tI {
		goto cY
	}
	tK = m.Env.PyDict_SetItem(m, c, jv, jw)
	a = m.M
	jx = tK
cZ:
	jy = 0
	if jx < jy {
		nc = jy
		goto au
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jz = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jz {
		goto a0
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = jA
	if jA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
a0:
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jB
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[23])))
	a1 = Fn3379(m, tN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	if a1 != 0 {
		goto c0
	}
	n = jB
	o = 277
	p = c
	q = k
	goto b
cv:
	rz = m.Env.PyObject_SetItem(m, c, ib, ic)
	a = m.M
	id = rz
	goto cw
cx:
	rJ = m.Env.PyObject_SetItem(m, c, ii, ij)
	a = m.M
	ik = rJ
	goto cy
cz:
	rT = m.Env.PyObject_SetItem(m, c, io, ip)
	a = m.M
	iq = rT
	goto cA
cB:
	r3 = m.Env.PyObject_SetItem(m, c, iu, iv)
	a = m.M
	iw = r3
	goto cC
cD:
	sd = m.Env.PyObject_SetItem(m, c, iA, iB)
	a = m.M
	iC = sd
	goto cE
cG:
	sp = m.Env.PyObject_SetItem(m, c, iH, iI)
	a = m.M
	iJ = sp
	goto cH
cJ:
	sB = m.Env.PyObject_SetItem(m, c, iO, iP)
	a = m.M
	iQ = sB
	goto cK
cL:
	sL = m.Env.PyObject_SetItem(m, c, iU, iV)
	a = m.M
	iW = sL
	goto cM
cN:
	sV = m.Env.PyObject_SetItem(m, c, i0, i1)
	a = m.M
	i2 = sV
	goto cO
cQ:
	s7 = m.Env.PyObject_SetItem(m, c, i7, i8)
	a = m.M
	i9 = s7
	goto cR
cS:
	th = m.Env.PyObject_SetItem(m, c, jd, je)
	a = m.M
	jf = th
	goto cT
cU:
	tr = m.Env.PyObject_SetItem(m, c, jj, jk)
	a = m.M
	jl = tr
	goto cV
cW:
	tB = m.Env.PyObject_SetItem(m, c, jp, jq)
	a = m.M
	jr = tB
	goto cX
cY:
	tL = m.Env.PyObject_SetItem(m, c, jv, jw)
	a = m.M
	jx = tL
	goto cZ
c0:
	tO = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[93])))
	tP = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if jD == 0 {
		goto c1
	}
	tQ = m.T0[jD].(func(*base.Module, int32, int32) int32)(m, a1, jC)
	a = m.M
	d3 = tQ
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	if d3 != 0 {
		goto c3
	}
	bk = 277
	bl = c
	bm = 0
	goto n
c1:
	tR = m.Env.PyObject_GetAttr(m, a1, jC)
	a = m.M
	d3 = tR
	goto c2
c3:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jE = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jE {
		goto a1
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = jF
	if jF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a1:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	tS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = Fn3380(m, tS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jG
	bV = 1
	if jG == d5 {
		na = d5
		goto av
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jH = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jH {
		goto a2
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = jI
	if jI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tU = m.G11
	tV = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[94])))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if tT != tU {
		goto c4
	}
	tW = m.Env.PyDict_SetItem(m, c, jJ, jK)
	a = m.M
	jL = tW
c5:
	jM = 0
	if jL < jM {
		na = jM
		goto av
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jN {
		goto a3
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = jO
	if jO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a3:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	jP = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[35])))
	tZ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[4])))
	t0 = m.G8
	d9 = Fn3377(m, t0, tY, tZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9
	if d9 == d8 {
		x = dg
		y = c
		z = d8
		A = bV
		goto c
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d9)
	a = m.M
	jQ = 0
	jR = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	t3 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[35])))
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t5 = m.Env.PyDict_SetItem(m, t2, t3, t4)
	a = m.M
	if t5 < jQ {
		x = dg
		y = c
		z = jQ
		A = bV
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jS = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jS {
		goto a4
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = jT
	if jT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
a4:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto a5
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	jW = 280
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[35])))
	aq = Fn3379(m, t7)
	a = m.M
	if aq == 0 {
		fd = jW
		fe = eb
		ff = bV
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	jX = 1
	jY = m.Env.PyTuple_FromArray(m, b+64, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jY
	if jY == 0 {
		x = jW
		y = aq
		z = eb
		A = jX
		goto c
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jZ {
		goto a6
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = j0
	if j0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < j1 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = j1 + 1
c6:
	j2 = Fn3374(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j2
	if j2 != 0 {
		goto c7
	}
	bk = 280
	bl = aj
	bm = 0
	goto n
c4:
	tX = m.Env.PyObject_SetItem(m, c, jJ, jK)
	a = m.M
	jL = tX
	goto c5
c7:
	j3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < j3 {
		goto a7
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = j4
	if j4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	O = 1
	a2 = 280
	ec = 0
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = Fn3375(m, t8)
	a = m.M
	if s == ec {
		fd = a2
		fe = ec
		ff = O
		goto x
	}
	ed = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j5 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[36])))
	ua = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[39])))
	ub = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[95])))
	l = Fn3376(m, s, t9, j5, j5, ua, ub)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	if l == 0 {
		x = a2
		y = s
		z = ec
		A = O
		goto c
	}
	uc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uc == ee {
		bW = ee
		goto c8
	}
	j6 = 0
	ud = m.G1
	ue = m.Env.PyDict_SetItemString(m, l, ud+84701, ee)
	a = m.M
	if ue < j6 {
		x = a2
		y = s
		z = j6
		A = O
		goto c
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bW = uf
c8:
	j7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < j7 {
		goto a8
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = j8
	if j8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a8:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ef
	a3 = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[96])))
	uh = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[39])))
	ui = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[1])))
	uj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[97])))
	eg = Fn3378(m, a3+728144, ug, uh, ui, uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	if eg == ef {
		m8 = ef
		goto aw
	}
	uk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(l)+4))
	um = m.G11
	un = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[83])))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ul != um {
		goto c9
	}
	uo = m.Env.PyDict_SetItem(m, l, j9, ka)
	a = m.M
	kb = uo
da:
	kc = 0
	if kb < kc {
		m8 = kc
		goto aw
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kd = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < kd {
		goto a9
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ke
	if ke != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
a9:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	a4 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[98])))
	ur = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	us = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	ut = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[99])))
	ej = Fn3378(m, a4+728160, uq, ur, us, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	if ej == ei {
		m6 = ei
		goto ax
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uw = m.G11
	ux = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[86])))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uv != uw {
		goto db
	}
	uy = m.Env.PyDict_SetItem(m, l, kf, kg)
	a = m.M
	kh = uy
dc:
	ki = 0
	if kh < ki {
		m6 = ki
		goto ax
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kj = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < kj {
		goto ba
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = kk
	if kk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ba:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	a5 = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[100])))
	uB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
	uC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	uD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[101])))
	em = Fn3378(m, a5+728176, uA, uB, uC, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	if em == el {
		m4 = el
		goto ay
	}
	uE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uG = m.G11
	uH = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[89])))
	km = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uF != uG {
		goto dd
	}
	uI = m.Env.PyDict_SetItem(m, l, kl, km)
	a = m.M
	kn = uI
de:
	ko = 0
	if kn < ko {
		m4 = ko
		goto ay
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kp = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < kp {
		goto bb
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = kq
	if kq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bb:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	a6 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[102])))
	uL = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[39])))
	uM = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[1])))
	uN = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[103])))
	ep = Fn3378(m, a6+728192, uK, uL, uM, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ep
	if ep == eo {
		m2 = eo
		goto az
	}
	uO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ep)
	a = m.M
	uP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	uQ = m.G11
	uR = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[92])))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uP != uQ {
		goto df
	}
	uS = m.Env.PyDict_SetItem(m, l, kr, ks)
	a = m.M
	kt = uS
dg:
	ku = 0
	if kt < ku {
		m2 = ku
		goto az
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kv = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kv {
		goto bc
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = kw
	if kw != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
bc:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[36])))
	uW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	es = Fn3377(m, s, uV, uW, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	if es == er {
		x = a2
		y = s
		z = er
		A = O
		goto c
	}
	uX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	kx = 0
	ky = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	uZ = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[36])))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u1 = m.Env.PyDict_SetItem(m, uY, uZ, u0)
	a = m.M
	if u1 < kx {
		x = a2
		y = s
		z = kx
		A = O
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < kz {
		goto bd
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = kA
	if kA != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kB {
		goto be
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kC
	if kC != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kD {
		goto bf
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kE
	if kE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kF = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < kF {
		goto bg
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = kG
	if kG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bg:
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kH
	u2 = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[35])))
	ev = Fn3379(m, u3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ev
	if ev != 0 {
		goto dh
	}
	H = 299
	I = kH
g:
	mZ = H
	m0 = I
	m1 = 1
	goto cd
c9:
	up = m.Env.PyObject_SetItem(m, l, j9, ka)
	a = m.M
	kb = up
	goto da
db:
	uz = m.Env.PyObject_SetItem(m, l, kf, kg)
	a = m.M
	kh = uz
	goto dc
dd:
	uJ = m.Env.PyObject_SetItem(m, l, kl, km)
	a = m.M
	kn = uJ
	goto de
df:
	uT = m.Env.PyObject_SetItem(m, l, kr, ks)
	a = m.M
	kt = uT
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ev
	ew = 1
	kI = 299
	ex = 0
	t = m.Env.PyTuple_FromArray(m, b+64, ew)
	a = m.M
	if t == ex {
		fd = kI
		fe = ex
		ff = ew
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kJ {
		goto bh
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kK
	if kK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	kL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kL {
		kM = t
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = kL + 1
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kM = u4
di:
	P = Fn3374(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if P == 0 {
		x = kI
		y = t
		z = ex
		A = ew
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kN = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kN {
		goto bi
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kO
	if kO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bi:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kP
	eA = Fn3375(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eA
	if eA == 0 {
		bk = 299
		bl = t
		bm = kP
		goto n
	}
	eB = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[37])))
	u5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[39])))
	u6 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[104])))
	eC = Fn3376(m, eA, P, kQ, kQ, u5, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	Q = 1
	bX = 299
	if eC == 0 {
		R = bX
		S = t
		T = Q
		goto f
	}
	if P == t {
		goto dj
	}
	kR = 0
	u7 = m.G1
	u8 = m.Env.PyDict_SetItemString(m, eC, u7+84701, t)
	a = m.M
	if u8 < kR {
		x = bX
		y = t
		z = kR
		A = Q
		goto c
	}
dj:
	kS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kS {
		goto bj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kT
	if kT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	a7 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	va = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[39])))
	vb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[1])))
	vc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[106])))
	ab = Fn3378(m, a7+728208, u9, va, vb, vc)
	a = m.M
	if ab != 0 {
		goto dk
	}
	eD = 0
	kX = eD
	kY = eD
	kZ = eD
dl:
	d = kX
	e = 302
	f = kY
	g = kZ
	h = 0
	i = Q
	goto a
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k0 {
		goto bk
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k1
	if k1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bk:
	a8 = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[107])))
	vk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
	vl = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	vm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[108])))
	ac = Fn3378(m, a8+728224, vj, vk, vl, vm)
	a = m.M
	if ac != 0 {
		goto dn
	}
	eF = 0
	k5 = eF
	k6 = eF
	k7 = eF
do:
	d = k5
	e = 305
	f = k6
	g = k7
	h = 0
	i = Q
	goto a
dk:
	vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ve = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	vf = m.G11
	vg = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[83])))
	if ve != vf {
		goto dp
	}
	vh = m.Env.PyDict_SetItem(m, eE, kU, ab)
	a = m.M
	kV = vh
dq:
	kW = 0
	if kW <= kV {
		goto dm
	}
	kX = 0
	kY = ab
	kZ = kW
	goto dl
dp:
	vi = m.Env.PyObject_SetItem(m, eE, kU, ab)
	a = m.M
	kV = vi
	goto dq
dr:
	k8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k8 {
		goto bl
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k9
	if k9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bl:
	a9 = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	vu = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	vv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	vw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	ad = Fn3378(m, a9+728240, vt, vu, vv, vw)
	a = m.M
	if ad != 0 {
		goto ds
	}
	eH = 0
	ld = eH
	le = eH
	lf = eH
dt:
	d = ld
	e = 308
	f = le
	g = lf
	h = 0
	i = Q
	goto a
dn:
	vn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vo = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	vp = m.G11
	vq = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[86])))
	if vo != vp {
		goto du
	}
	vr = m.Env.PyDict_SetItem(m, eG, k2, ac)
	a = m.M
	k3 = vr
dv:
	k4 = 0
	if k4 <= k3 {
		goto dr
	}
	k5 = 0
	k6 = ac
	k7 = k4
	goto do
du:
	vs = m.Env.PyObject_SetItem(m, eG, k2, ac)
	a = m.M
	k3 = vs
	goto dv
dw:
	lg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lg {
		goto bm
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lh
	if lh != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bm:
	ba = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[111])))
	vE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	vF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[1])))
	vG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[112])))
	ae = Fn3378(m, ba+728256, vD, vE, vF, vG)
	a = m.M
	if ae != 0 {
		goto dx
	}
	eJ = 0
	ll = eJ
	lm = eJ
	ln = eJ
dy:
	d = ll
	e = 311
	f = lm
	g = ln
	h = 0
	i = Q
	goto a
ds:
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vy = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	vz = m.G11
	vA = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[89])))
	if vy != vz {
		goto dz
	}
	vB = m.Env.PyDict_SetItem(m, eI, la, ad)
	a = m.M
	lb = vB
dA:
	lc = 0
	if lc <= lb {
		goto dw
	}
	ld = 0
	le = ad
	lf = lc
	goto dt
dz:
	vC = m.Env.PyObject_SetItem(m, eI, la, ad)
	a = m.M
	lb = vC
	goto dA
dB:
	lo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lo {
		goto bn
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lp
	if lp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bn:
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vP = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[37])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak = Fn3377(m, vO, vP, P, vQ)
	a = m.M
	if ak == 0 {
		bs = bX
		bt = Q
		goto l
	}
	vR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lq = 0
	lr = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[1])))
	vT = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[37])))
	vU = m.Env.PyDict_SetItem(m, vS, vT, ak)
	a = m.M
	if vU < lq {
		x = bX
		y = ak
		z = lq
		A = Q
		goto c
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ls {
		goto bo
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lt
	if lt != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bo:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lu {
		goto bp
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = lv
	if lv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lw = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < lw {
		goto bq
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lx
	if lx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ly = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ly {
		goto br
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lz
	if lz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
br:
	eN = 0
	bY = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[4])))
	lA = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[113])))
	vW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[39])))
	vX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[114])))
	j = Fn3376(m, eN, vV, lA, lA, vW, vX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == eN {
		mX = eN
		mY = Q
		goto bs
	}
	bb = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[115])))
	vZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[39])))
	v0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	v1 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[116])))
	eO = Fn3378(m, bb+728272, vY, vZ, v0, v1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	if eO != 0 {
		goto dC
	}
	H = 325
	I = 0
	goto g
dx:
	vH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vI = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	vJ = m.G11
	vK = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[92])))
	if vI != vJ {
		goto dD
	}
	vL = m.Env.PyDict_SetItem(m, eK, li, ae)
	a = m.M
	lj = vL
dE:
	lk = 0
	if lk <= lj {
		goto dB
	}
	ll = 0
	lm = ae
	ln = lk
	goto dy
dD:
	vM = m.Env.PyObject_SetItem(m, eK, li, ae)
	a = m.M
	lj = vM
	goto dE
bs:
	n = mX
	o = 315
	p = 0
	q = mY
	goto b
dC:
	v2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	v3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v4 = m.G11
	v5 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[48])))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v3 != v4 {
		goto dF
	}
	v6 = m.Env.PyDict_SetItem(m, j, lB, lC)
	a = m.M
	lD = v6
dG:
	lE = 0
	if lE <= lD {
		goto dH
	}
	n = lE
	o = 325
	p = 0
	q = 1
	goto b
dF:
	v7 = m.Env.PyObject_SetItem(m, j, lB, lC)
	a = m.M
	lD = v7
	goto dG
dH:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lF = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < lF {
		goto bt
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = lG
	if lG != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bt:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lH
	bc = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[117])))
	v9 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
	wa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	wb = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[118])))
	eQ = Fn3378(m, bc+728288, v8, v9, wa, wb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	if eQ == 0 {
		H = 329
		I = lH
		goto g
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eR = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(we)+64)) = eR
	lI = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lI {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = lI + 1
dI:
	wf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	wg = m.G11
	wh = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[67])))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wf != wg {
		goto dJ
	}
	wi = m.Env.PyDict_SetItem(m, j, lJ, lK)
	a = m.M
	lL = wi
dK:
	lM = 0
	if lM <= lL {
		goto dL
	}
	n = lM
	o = 329
	p = 0
	q = 1
	goto b
dJ:
	wj = m.Env.PyObject_SetItem(m, j, lJ, lK)
	a = m.M
	lL = wj
	goto dK
dL:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lN = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lN {
		goto bu
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lO
	if lO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bu:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	bd = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[119])))
	wl = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
	wm = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	wn = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120])))
	eT = Fn3378(m, bd+728304, wk, wl, wm, wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	if eT == 0 {
		H = 338
		I = lP
		goto g
	}
	wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eU = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(wq)+64)) = eU
	lQ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lQ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lQ + 1
dM:
	wr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ws = m.G11
	wt = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[70])))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wr != ws {
		goto dN
	}
	wu = m.Env.PyDict_SetItem(m, j, lR, lS)
	a = m.M
	lT = wu
dO:
	lU = 0
	if lU <= lT {
		goto dP
	}
	n = lU
	o = 338
	p = 0
	q = 1
	goto b
dN:
	wv = m.Env.PyObject_SetItem(m, j, lR, lS)
	a = m.M
	lT = wv
	goto dO
dP:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lV = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lV {
		goto bv
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = lW
	if lW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bv:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lX
	be = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[121])))
	wx = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[39])))
	wy = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	wz = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[122])))
	eW = Fn3378(m, be+728320, ww, wx, wy, wz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	if eW == 0 {
		H = 357
		I = lX
		goto g
	}
	wA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	wC = m.G11
	wD = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[73])))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wB != wC {
		goto dQ
	}
	wE = m.Env.PyDict_SetItem(m, j, lY, lZ)
	a = m.M
	l1 = wE
dR:
	l2 = 0
	if l2 <= l1 {
		goto dS
	}
	n = l2
	o = 357
	p = 0
	q = 1
	goto b
dQ:
	wF = m.Env.PyObject_SetItem(m, j, lY, lZ)
	a = m.M
	l1 = wF
	goto dR
dS:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < l3 {
		goto bw
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = l4
	if l4 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bw:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	bf = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	wH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	wI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	wJ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[124])))
	eY = Fn3378(m, bf+728336, wG, wH, wI, wJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	if eY == 0 {
		H = 365
		I = l5
		goto g
	}
	wK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	wL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	wM = m.G11
	wN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[76])))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wL != wM {
		goto dT
	}
	wO = m.Env.PyDict_SetItem(m, j, l6, l7)
	a = m.M
	l8 = wO
dU:
	l9 = 0
	if l9 <= l8 {
		goto dV
	}
	n = l9
	o = 365
	p = 0
	q = 1
	goto b
dT:
	wP = m.Env.PyObject_SetItem(m, j, l6, l7)
	a = m.M
	l8 = wP
	goto dU
dV:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ma {
		goto bx
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mb
	if mb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bx:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mc
	bg = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[125])))
	wR = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[39])))
	wS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	wT = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[126])))
	e0 = Fn3378(m, bg+728352, wQ, wR, wS, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e0
	if e0 == 0 {
		H = 373
		I = mc
		goto g
	}
	wU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	wV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	wW = m.G11
	wX = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[60])))
	me = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if wV != wW {
		goto dW
	}
	wY = m.Env.PyDict_SetItem(m, j, md, me)
	a = m.M
	mf = wY
dX:
	mg = 0
	if mg <= mf {
		goto dY
	}
	n = mg
	o = 373
	p = 0
	q = 1
	goto b
dW:
	wZ = m.Env.PyObject_SetItem(m, j, md, me)
	a = m.M
	mf = wZ
	goto dX
dY:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mh = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mh {
		goto by
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = mi
	if mi != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
by:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mj
	bh = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[127])))
	w1 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	w2 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	w3 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[128])))
	e2 = Fn3378(m, bh+728368, w0, w1, w2, w3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	if e2 == 0 {
		H = 377
		I = mj
		goto g
	}
	w4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w6 = m.G11
	w7 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[57])))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w5 != w6 {
		goto dZ
	}
	w8 = m.Env.PyDict_SetItem(m, j, mk, ml)
	a = m.M
	mm = w8
d0:
	mn = 0
	if mn <= mm {
		goto d1
	}
	n = mn
	o = 377
	p = 0
	q = 1
	goto b
dZ:
	w9 = m.Env.PyObject_SetItem(m, j, mk, ml)
	a = m.M
	mm = w9
	goto d0
d1:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < mo {
		goto bz
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = mp
	if mp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bz:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[23])))
	bi = Fn3379(m, xb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	if bi == e4 {
		mW = e4
		goto bA
	}
	xc = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[93])))
	xd = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if mr == 0 {
		goto d2
	}
	xe = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, bi, mq)
	a = m.M
	e5 = xe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	if e5 != 0 {
		goto d4
	}
	bs = 381
	bt = 1
	goto l
bA:
	H = 381
	I = mW
	goto g
d2:
	xf = m.Env.PyObject_GetAttr(m, bi, mq)
	a = m.M
	e5 = xf
	goto d3
d4:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ms = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ms {
		goto bB
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = mt
	if mt != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bB:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	xg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mu = Fn3380(m, xg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	if mu == e7 {
		mW = e7
		goto bA
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mv = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mv {
		goto bC
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mw
	if mw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	xh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	xi = m.G11
	xj = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[94])))
	my = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if xh != xi {
		goto d5
	}
	xk = m.Env.PyDict_SetItem(m, j, mx, my)
	a = m.M
	mz = xk
d6:
	mA = 0
	if mA <= mz {
		goto d7
	}
	n = mA
	o = 381
	p = 0
	q = 1
	goto b
d5:
	xl = m.Env.PyObject_SetItem(m, j, mx, my)
	a = m.M
	mz = xl
	goto d6
d7:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mB = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mB {
		goto bD
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = mC
	if mC != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bD:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mD
	mE = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[113])))
	xn = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[4])))
	xo = m.G8
	fa = Fn3377(m, xo, xm, xn, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	if fa == 0 {
		H = 315
		I = mD
		goto g
	}
	xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	mF = 0
	bZ = 1
	mG = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	xr = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[113])))
	xs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xt = m.Env.PyDict_SetItem(m, xq, xr, xs)
	a = m.M
	if xt < mF {
		mX = mF
		mY = bZ
		goto bs
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mH = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mH {
		goto bE
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mI
	if mI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bE:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mK {
		goto bF
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mL
	if mL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bF:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[31])))
	ar = Fn3379(m, xv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	if ar == 0 {
		bs = 384
		bt = bZ
		goto l
	}
	mM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mM {
		goto bG
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mN
	if mN != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bG:
	xw = m.G5
	if ar != xw {
		goto y
	}
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[113])))
	as = Fn3379(m, xy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	mO = 385
	if as == 0 {
		R = mO
		S = mJ
		T = bZ
		goto f
	}
	bj = 0
	mP = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[1])))
	xA = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[31])))
	xB = m.Env.PyDict_SetItem(m, xz, xA, as)
	a = m.M
	if xB < bj {
		d = bj
		e = mO
		f = bj
		g = bj
		h = bj
		i = bZ
		goto a
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mQ {
		goto y
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mR
	if mR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	at = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if at == 0 {
		nK = 1
		goto H
	}
	mS = 0
	mT = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	xD = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[129])))
	xE = m.Env.PyDict_SetItem(m, xC, xD, at)
	a = m.M
	if xE < mS {
		au = mS
		goto j
	}
	mU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mU {
		goto h
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mV
	if mV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto h
bK:
	xP = m.Env.PyErr_Occurred(m)
	a = m.M
	if xP != 0 {
		goto h
	}
	xQ = m.G1
	xR = m.G3
	xS = *(*int32)(unsafe.Add(a, uint32(xR)))
	m.Env.PyErr_SetString(m, xS, xQ+50163)
	a = m.M
	goto h
bM:
	ok = 0
	goto bN
}
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, qd, b, gi, cQ, gj, qe, gk, gl, b0, qf, qg, gm, gn, gp, gq int32
	var gr, gs, d, gt, gu, qh, qi, gv, qj, dW, qk, b1, gw, gx, ql, qm int32
	var qn, gy, dX, bb, qo, gz, qp, gA, qq, qr, Q, bc, gB, gC, gD, qs int32
	var qt, p, gE, dY, gF, gG, gH, cR, gI, qu, qv, gJ, gK, dZ, gL, qw int32
	var gM, cS, gN, gO, b2, qx, qy, qz, qA, d0, gP, gQ, qB, qC, qD, cT int32
	var gR, b3, gS, b4, b5, gT, gU, gV, gW, d1, gX, qE, d2, bK, qF, b6 int32
	var gY, d3, gZ, g0, cU, qG, g1, qH, qI, qJ, d4, g2, g3, g4, g5, g6 int32
	var qK, qL, qM, g7, g8, g9, ha, hb, hc, b7, e, c, hd, he, qN, qO int32
	var qP, qQ, hf, hg, hh, d5, d6, hi, qR, d7, qS, hj, hk, hl, qT, hm int32
	var qU, d8, qV, b8, hn, ho, qW, qX, qY, hp, qZ, d9, q0, bd, q1, hq int32
	var q2, hr, q3, q4, am, q5, ea, cV, hs, ht, q6, hu, q7, hv, q8, q9 int32
	var an, ra, hw, hx, rb, hy, rc, hz, rd, re, hA, rf, rg, rh, ri, hB int32
	var rj, eb, ec, rk, ed, hC, hD, rl, hE, rm, hF, rn, ro, b9, ee, rp int32
	var rq, aD, rr, hG, rs, hH, rt, ru, ef, hI, hJ, eg, rv, rw, bL, eh int32
	var hK, hL, ei, ej, ek, hM, hN, cW, ca, cX, rx, ry, rz, hO, hP, el int32
	var hQ, hR, em, rA, hS, rB, hT, rC, cY, rD, rE, rF, en, bM, rG, hU int32
	var rH, hV, rI, rJ, rK, rL, rM, eo, hW, rN, aE, rO, hX, rP, hY, rQ int32
	var rR, ep, hZ, h0, rS, h1, rT, h2, rU, rV, eq, rW, rX, rY, rZ, r0 int32
	var f, r1, r2, r3, r4, h3, h4, h5, h6, h7, h8, cZ, r5, c0, r6, r7 int32
	var r8, cb, h9, ia, r9, sa, sb, ib, er, es, aF, sc, ic, sd, id, se int32
	var sf, ao, ie, ig, sg, sh, et, eu, ih, ii, ij, ik, il, cc, im, si int32
	var ev, sj, sk, in, io, R, ip, iq, ir, is, sl, sm, cd, it, sn, iu int32
	var so, iv, sp, sq, bN, ew, iw, ix, ex, sr, ss, ce, iy, iz, iA, iB int32
	var be, st, iC, su, iD, sv, sw, ap, iE, iF, iG, sx, sy, ey, ez, iH int32
	var iI, iJ, iK, cf, iL, iM, sz, iN, sA, c1, iO, iP, iQ, iR, iS, h int32
	var iT, iU, cg, iV, bO, sB, sC, aG, sD, iW, sE, iX, sF, sG, S, iY int32
	var iZ, sH, sI, aH, sJ, i0, sK, i1, sL, sM, bP, i2, i3, sN, sO, c2 int32
	var eA, i4, i5, i6, i7, i8, ch, i9, ja, jb, sP, sQ, jc, jd, je, jf int32
	var jg, jh, ji, sR, sS, ci, eB, jj, jk, jl, jm, jn, aq, ar, as, jo int32
	var jp, jq, jr, js, jt, aa, ju, jv, J, sT, sU, aI, eC, bQ, sV, jw int32
	var sW, jx, sX, sY, bf, jy, jz, eD, sZ, s0, jA, jB, jC, eE, s1, s2 int32
	var aJ, s3, s4, eF, eG, jD, jE, jF, jG, eH, cj, jH, jI, jJ, ab, jK int32
	var jL, s5, s6, s7, s8, jM, jN, jO, jP, jQ, ck, jR, s9, ta, aK, tb int32
	var jS, tc, jT, td, te, aL, jU, jV, tf, tg, aM, th, jW, ti, jX, tj int32
	var tk, eI, jY, jZ, eJ, tl, tm, eK, cl, j0, j1, eL, eM, eN, j2, j3 int32
	var cm, c3, c4, tn, c5, eO, j4, j5, eP, j6, j7, aN, j8, to, j9, ka int32
	var tp, eQ, tq, c6, tr, T, kb, kc, eR, U, c7, i, H, kd, ts, eS int32
	var tt, cn, ke, kf, tu, tv, tw, kg, at, tx, kh, ty, ki, tz, tA, c8 int32
	var eT, kj, kk, tB, bg, tC, co, tD, tE, eU, tF, tG, tH, au, tI, tJ int32
	var tK, tL, tM, eV, kl, km, kn, tN, cp, eW, ko, kp, eX, kq, tO, eY int32
	var tP, cq, kr, ks, tQ, tR, tS, eZ, e0, kt, e1, ku, tT, kv, bh, tU int32
	var kw, tV, kx, tW, tX, av, cr, ky, kz, tY, tZ, e2, e3, kA, kB, kC int32
	var kD, kE, bR, cs, kF, t0, t1, kG, s, kH, kI, kJ, kK, c9, t2, t3 int32
	var t4, t5, kL, kM, kN, da, kO, kP, t6, e4, t7, ct, kQ, kR, kS, t8 int32
	var t9, ua, e5, ub, kT, kU, db, e6, bS, kV, kW, kX, g, kY, kZ, uc int32
	var e7, ud, cu, k0, k1, ue, uf, ug, k2, aw, uh, k3, ui, k4, uj, uk int32
	var bT, k5, k6, k7, ul, um, un, k8, k9, la, lb, V, lc, bi, ld, le int32
	var uo, up, lf, lg, lh, dc, dd, e8, uq, li, e9, de, K, ax, L, ur int32
	var us, lj, ut, fa, lk, fb, ll, lm, fc, fd, ln, lo, uu, uv, uw, lp int32
	var lq, lr, ls, W, lt, lu, df, lv, lw, lx, ux, uy, ly, lz, lA, dg int32
	var lB, uz, lC, fe, N, dh, bj, bk, uA, uB, lD, uC, ff, lE, fg, lF int32
	var lG, fh, fi, lH, lI, uD, uE, uF, lJ, lK, uG, lL, lM, lN, di, lO int32
	var lP, lQ, uH, fj, uI, cv, lR, lS, uJ, uK, uL, lT, fk, bl, uM, lU int32
	var uN, lV, uO, uP, ac, lW, lX, lY, uQ, uR, bU, cw, lZ, l3, fl, fm int32
	var l4, l5, bm, dj, aO, dk, l6, bn, l7, l8, l9, ma, fn, cx, uS, fo int32
	var uT, fp, mb, mc, dl, j, bV, md, me, uU, uV, mf, mg, mh, dm, dn int32
	var fq, uW, mi, do, fr, O, bo, bp, uX, uY, mj, uZ, fs, mk, ft, ml int32
	var fu, mm, fv, mn, mo, u0, u1, u2, mp, mq, X, mr, ms, mt, u3, u4 int32
	var u5, mu, dp, u6, u7, cy, bW, u8, mv, u9, mw, va, vb, bq, fw, mx int32
	var my, fx, mz, mA, mB, vc, bX, vd, ve, vf, mC, mD, vg, mE, dq, mF int32
	var mG, fy, fz, ad, fA, mH, mI, vh, vi, vj, vk, mJ, mK, mL, mM, mN int32
	var mO, vl, mP, mQ, dr, mR, mS, mT, fB, br, cz, vm, fC, vn, fD, mU int32
	var mV, ds, mW, cA, cB, cC, dt, mX, du, dv, dw, mY, mZ, m0, m1, m2 int32
	var bs, dx, q, m3, m4, vo, vp, vq, vr, m5, m6, m7, m8, m9, vs, vt int32
	var bt, na, nb, cD, vu, fE, vv, vw, nc, nd, I, ae, af, fF, Y, ne int32
	var vx, vy, nf, ng, nh, dy, ni, vz, nj, nk, nl, cE, fG, r, dz, dA int32
	var nm, nn, no, bu, bv, bw, aP, ay, vA, vB, np, vC, fH, nq, fI, nr int32
	var fJ, ns, dB, fK, nt, vD, vE, vF, fL, nu, nv, nw, nx, ny, aQ, fM int32
	var nz, nA, nB, nC, vG, fN, vH, cF, nD, nE, vI, vJ, vK, nF, fO, nG int32
	var bx, vL, nH, vM, nI, vN, vO, Z, fP, nJ, nK, nL, vP, vQ, nM, nN int32
	var fQ, nO, nP, nQ, vR, az, nR, nS, nT, nU, nV, nW, vS, nX, bY, fR int32
	var by, nY, nZ, cG, vT, vU, bz, n0, n1, n2, n3, vV, fS, vW, cH, n4 int32
	var n5, vX, vY, vZ, n6, fT, n7, n8, bA, v0, n9, v1, oa, v2, v3, P int32
	var ob, oc, od, oe, v4, v5, aR, of, fU, og, oh, oi, fV, dC, dD, oj int32
	var ok, ol, om, on, v6, fW, v7, cI, oo, op, v8, v9, wa, oq, aA, wb int32
	var wc, dE, fX, or, os, ot, ou, cJ, ov, ow, ox, oy, ag, dF, oz, oA int32
	var oB, oC, oD, oE, wd, we, wf, wg, oF, oG, oH, oI, oJ, oK, fY, oL int32
	var oM, oN, oO, fZ, f0, f1, oP, oQ, oR, f2, f3, f4, f5, f6, f7, oS int32
	var oT, oU, aS, aT, aU, aV, aW, oV, oW, oX, oY, oZ, o0, o1, o2, bZ int32
	var f8, cK, cL, cM, bB, o3, o4, o5, o6, o7, o8, o9, aX, dG, dH, pa int32
	var pb, pc, bC, bD, bE, pd, pe, pf, pg, aB, f9, ga, gb, cN, cO, ph int32
	var pi, pj, pk, pl, ah, pm, aY, pn, po, pp, wh, wi, wj, wk, pq, bF int32
	var bG, bH, gc, gd, ge, gf, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, aC, gg, pr, ai, aj, ak, gh, ps, pt, pu, pv, pw, px, al, k int32
	var l, t, u, n, v, w, x, y, z, A, B, o, C, D, E, F int32
	var G, dT, py, pz, dU, pA, pB, dV, pC, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, bI, aZ, a0, a1, a2, a3, a4, a5, a6, cP, a7, a8, a9 int32
	var ba, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int32
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int32
	_, _, _, _ = qf, qA, qD, qM
	bJ = 0
	qd = m.G0
	b = qd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	gi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[130])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[131])))
	if gj < 1 {
		goto aw
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	if qe != 12 {
		goto aw
	}
	gk = m.G1
	gl = gj + -1
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[131]))) = gl
	b0 = *(*int32)(unsafe.Add(a, uint32(gk+912836+gl<<2)+3216))
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b0))) = 0
	qf = m.Env.PyObject_Init(m, b0, cQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, b0)
	a = m.M
	d = b0
cF:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gt {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gt + 1
cG:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 1
cH:
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+84))
	gv = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[132])))
	dW = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[133])))
	qk = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, qj, dW, qk)
	a = m.M
	if b1 == 0 {
		goto cI
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	bb = b1
cK:
	qo = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[134])))
	qp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(qp)+72))
	if gA == 0 {
		goto cL
	}
	qq = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, bb, gz)
	a = m.M
	Q = qq
cM:
	bc = 1586
	if Q != 0 {
		goto cN
	}
	ai = 0
	aj = d
	ak = bc
b:
	gh = 0
	ps = gh
	pt = ai
	pu = aj
	pv = ak
	pw = gh
	px = gh
cO:
	al = 0
	k = ps
	l = pt
	t = pu
	u = pv
	n = pw
	v = al
	w = l0
	x = al
	y = l2
	z = al
	A = al
	B = al
	o = px
	C = al
	D = al
	E = al
	F = al
	G = al
a:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dT == 0 {
		goto y
	}
	py = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < py {
		goto y
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pz
	if pz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
y:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == 0 {
		goto z
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pA {
		goto z
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = pB
	if pB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
z:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dV == 0 {
		goto A
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pC {
		goto A
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pD
	if pD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
A:
	if o == 0 {
		goto B
	}
	pE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pE {
		goto B
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = pF
	if pF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	pG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pG {
		goto C
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pH
	if pH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	pI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pI {
		goto D
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pJ
	if pJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pK {
		goto E
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pL
	if pL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	pM = m.G1
	Fn4346(m, pM+46482, u, pM+2225)
	a = m.M
	bI = t
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	cP = 0
	a7 = D
	a8 = E
	a9 = F
	ba = G
j:
	if aZ == 0 {
		goto F
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pN {
		goto F
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pO
	if pO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if a3 == 0 {
		goto G
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pP {
		goto G
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pQ
	if pQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if ba == 0 {
		goto H
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pR {
		goto H
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pS
	if pS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	if a9 == 0 {
		goto I
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pT {
		goto I
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pU
	if pU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if a8 == 0 {
		goto J
	}
	pV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pV {
		goto J
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pW
	if pW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pX {
		goto K
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pY
	if pY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	if a4 == 0 {
		goto L
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pZ {
		goto L
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = p0
	if p0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	if a5 == 0 {
		goto M
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < p1 {
		goto M
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = p2
	if p2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < p3 {
		goto N
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = p4
	if p4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	if a6 == 0 {
		goto O
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p5 {
		goto O
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p6
	if p6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	if a0 == 0 {
		goto P
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < p7 {
		goto P
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = p8
	if p8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
P:
	if a2 == 0 {
		goto Q
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < p9 {
		goto Q
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qa
	if qa != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Q:
	qb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qb {
		goto ax
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qc
	if qc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ax:
	m.G0 = b + 80
	return cP
aw:
	qg = *(*int32)(unsafe.Add(a, uint32(cQ)+152))
	gm = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, cQ, 0)
	a = m.M
	if gm != 0 {
		d = gm
		goto cF
	}
	gn = 0
	gp = 1571
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		ai = gn
		aj = gq
		ak = gp
		goto b
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	ai = gn
	aj = gs
	ak = gp
	goto b
cI:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto ay
	}
	ql = m.G16
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_GivenExceptionMatches(m, gx, qm)
	a = m.M
	if qn != 0 {
		goto cP
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gy
	ai = gy
	aj = d
	ak = 1586
	goto b
ay:
	dX = Fn4370(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	if dX != 0 {
		bb = dX
		goto cK
	}
	ai = 0
	aj = d
	ak = 1586
	goto b
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cL:
	qr = m.Env.PyObject_GetAttr(m, bb, gz)
	a = m.M
	Q = qr
	goto cM
cN:
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gD + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	p = m.Env.PyObject_VectorcallMethod(m, qt, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gE < 1073741824 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
R:
	cR = 0
	if p == cR {
		ai = cR
		aj = d
		ak = bc
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qu = m.G31
	if gI == qu {
		goto cS
	}
	qv = m.G32
	if gI != qv {
		goto cT
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gJ != 2 {
		b2 = gJ
		goto aA
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gL {
		gM = gK
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gL + 1
	qw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gM = qw
cU:
	cS = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gN + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	b4 = dZ
	b5 = cS
aB:
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	if gT <= 1073741823 {
		goto cW
	}
	b7 = b + 76
	e = b4
	c = b5
k:
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qN = m.G9
	if e == qN {
		goto aD
	}
	qO = m.G10
	if e == qO {
		goto aD
	}
	qP = m.G5
	if e != qP {
		goto cX
	}
aD:
	qQ = m.G9
	hh = base.B2i32(e == qQ)
cY:
	d5 = int32(uint32(qi)>>27) & 1
	if hh == 0 {
		goto cZ
	}
	d6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	if d6 != 0 {
		goto c0
	}
	aq = l2
	ar = 0
	as = 1588
c:
	jo = 0
	jp = aq
	jq = jo
	jr = ar
	js = as
	jt = jo
c1:
	aa = 0
	k = jq
	l = jr
	t = d
	u = js
	n = jt
	v = e
	w = c
	x = aa
	y = jp
	z = aa
	A = aa
	B = aa
	o = aa
	C = aa
	D = aa
	E = aa
	F = aa
	G = aa
	goto a
cR:
	dY = gE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gG = dY
c3:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto R
c2:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto R
	}
	gG = gF
	goto c3
S:
	pr = 0
	ps = pr
	pt = gg
	pu = d
	pv = bc
	pw = pr
	px = bK
	goto cO
aE:
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
	b7 = g9
	e = hb
	c = hc
	goto k
cW:
	g7 = gT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	g8 = b + 76
	if g7 != 0 {
		b7 = g8
		e = b4
		c = b5
		goto k
	}
	g9 = g8
	ha = p
	hb = b4
	hc = b5
	goto aE
cT:
	gU = m.Env.PyObject_GetIter(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	if gU == 0 {
		ai = cR
		aj = d
		ak = bc
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto aF
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qE = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(qE)+112))
	bK = m.T0[d2].(func(*base.Module, int32) int32)(m, gX)
	a = m.M
	if bK == d1 {
		gY = d1
		goto c4
	}
	qF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = m.T0[d2].(func(*base.Module, int32) int32)(m, qF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	if b6 != 0 {
		goto c5
	}
	gY = 1
c4:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gZ {
		goto aG
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = g0
	if g0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aG:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	qG = Fn4561(m)
	a = m.M
	if qG == cU {
		goto c6
	}
	gg = cU
	goto S
c7:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gR {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gR + 1
c8:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		b4 = cT
		b5 = b3
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gS + 1
	b4 = cT
	b5 = b3
	goto aB
aA:
	if b2 < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	qx = m.G1
	qy = m.G22
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_Format(m, qz, qx+104371, b)
	a = m.M
	ai = cR
	aj = d
	ak = bc
	goto b
cS:
	gO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gO == 2 {
		goto c7
	}
	b2 = gO
	goto aA
c9:
	d0 = 0
	if b2 < d0 {
		ai = d0
		aj = d
		ak = bc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	gP = m.G1
	if b2 == 1 {
		goto da
	}
	gQ = 21920
db:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + gQ
	qB = m.G22
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_Format(m, qC, gP+45284, b+16)
	a = m.M
	ai = d0
	aj = d
	ak = bc
	goto b
da:
	gQ = 104833
	goto db
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	g5 = m.G1
	if bK != 0 {
		goto dc
	}
	g6 = 21920
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	qK = m.G22
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, g5+45284, b+32)
	a = m.M
	gg = cU
	goto S
c5:
	g1 = 0
	qH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qI = m.T0[d2].(func(*base.Module, int32) int32)(m, qH)
	a = m.M
	qJ = Fn4560(m, qI, 2)
	a = m.M
	if qJ < g1 {
		gg = g1
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if !(g2 <= 1073741823) {
		b7 = b + 68
		e = bK
		c = b6
		goto k
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = g3
	g4 = b + 68
	if g3 == 0 {
		g9 = g4
		ha = d4
		hb = bK
		hc = b6
		goto aE
	}
	b7 = g4
	e = bK
	c = b6
	goto k
dc:
	g6 = 104833
	goto dd
l:
	aC = 0
	k = dN
	l = dO
	t = d
	u = dP
	n = dQ
	v = e
	w = c
	x = aC
	y = dR
	z = aC
	A = aC
	B = aC
	o = dS
	C = aC
	D = aC
	E = aC
	F = aC
	G = aC
	goto a
m:
	dN = dI
	dO = dJ
	dP = dK
	dQ = dL
	dR = dM
	dS = 0
	goto l
T:
	dI = gc
	dJ = gd
	dK = ge
	dL = 0
	dM = gf
	goto m
e:
	gc = 0
	gd = bF
	ge = bG
	gf = bH
	goto T
aH:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4348(m, b9, wh, wi, wj)
	a = m.M
	wk = m.G5
	pq = 0
	dN = pq
	dO = 0
	dP = po
	dQ = pq
	dR = wk
	dS = pp
	goto l
aI:
	po = pn
	pp = 0
	goto aH
aJ:
	aY = 0
	bI = d
	aZ = e
	a0 = c
	a1 = aY
	a2 = f
	a3 = aY
	a4 = aY
	a5 = aY
	a6 = 0
	cP = pm
	a7 = aY
	a8 = aY
	a9 = aY
	ba = aY
	goto j
aK:
	ah = 0
	k = pi
	l = pj
	t = d
	u = pk
	n = pl
	v = e
	w = c
	x = ah
	y = J
	z = ah
	A = ah
	B = ah
	o = ah
	C = ah
	D = ah
	E = ah
	F = ah
	G = ah
	goto a
g:
	ph = 0
	pi = ph
	pj = cN
	pk = cO
	pl = ph
	goto aK
U:
	pi = 0
	pj = f9
	pk = ga
	pl = gb
	goto aK
aL:
	kd = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[132])))
	eS = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[136])))
	tt = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eS, tt)
	a = m.M
	if cn == 0 {
		goto de
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ke {
		at = cn
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ke + 1
	at = cn
aM:
	tx = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[137])))
	ty = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if ki == 0 {
		goto df
	}
	tz = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, at, kh)
	a = m.M
	c8 = tz
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	eT = 1619
	if c8 != 0 {
		goto dh
	}
	bC = at
	bD = 0
	bE = eT
f:
	pd = bC
	pe = bD
	pf = bE
	pg = 0
di:
	aB = 0
	k = pd
	l = pe
	t = d
	u = pf
	n = pg
	v = e
	w = c
	x = aB
	y = i
	z = H
	A = aB
	B = aB
	o = aB
	C = aB
	D = aB
	E = aB
	F = aB
	G = aB
	goto a
h:
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[136])))
	aI = Fn4350(m, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	eC = 0
	bQ = 1613
	if aI == eC {
		cN = eC
		cO = bQ
		goto g
	}
	sV = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[137])))
	sW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if jx == 0 {
		goto dj
	}
	sX = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aI, jw)
	a = m.M
	bf = sX
dk:
	if bf == 0 {
		cN = eC
		cO = bQ
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jy {
		goto aN
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jz
	if jz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[138])))
	jA = Fn4352(m, bf, s0)
	a = m.M
	if jA < eD {
		f9 = eD
		ga = bQ
		gb = bf
		goto U
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jB {
		goto aO
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jC
	if jC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aO:
	if jA == 0 {
		goto aP
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[139])))
	aJ = Fn4350(m, s2)
	a = m.M
	if aJ == eE {
		cN = eE
		cO = bQ
		goto g
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	s4 = m.G21
	if s3 == s4 {
		goto dl
	}
	eH = 0
	cj = aJ
	jH = b + 48
	jI = -2147483646
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eH
	jJ = 0
	ab = Fn4371(m, cj, jH, jI, jJ)
	a = m.M
	Fn4328(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jK {
		goto aQ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jL
	if jL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aQ:
	if ab != 0 {
		goto dn
	}
	cN = 0
	cO = bQ
	goto g
aR:
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	J = ju
	goto h
cX:
	hf = 0
	hg = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hf <= hg {
		hh = hg
		goto cY
	}
	aq = l2
	ar = hf
	as = 1587
	goto c
cZ:
	qT = m.G5
	if l2 != qT {
		f = l2
		goto n
	}
	hm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[132])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[133])))
	qV = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, qU, d8, qV)
	a = m.M
	if b8 == 0 {
		goto do
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hn {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hn + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	bd = b8
dq:
	q1 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[140])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if hr == 0 {
		goto dr
	}
	q3 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, bd, hq)
	a = m.M
	am = q3
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	q5 = m.G5
	ea = 0
	cV = 1591
	if am == ea {
		bF = ea
		bG = cV
		bH = q5
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hs {
		goto aS
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ht
	if ht != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aS:
	q6 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[141])))
	q7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	if hv == 0 {
		goto dt
	}
	q8 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, am, hu)
	a = m.M
	an = q8
du:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ra = m.G5
	if an == 0 {
		bF = ea
		bG = cV
		bH = ra
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hw {
		goto aT
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hx
	if hx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	rb = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[142])))
	rc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(rc)+64))
	if hz == 0 {
		goto dv
	}
	rd = m.G1
	re = m.Env.Py_EnterRecursiveCall(m, rd+11065)
	a = m.M
	if re != 0 {
		goto aU
	}
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, an, hy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hA != 0 {
		ed = hA
		goto aV
	}
	rf = m.Env.PyErr_Occurred(m)
	a = m.M
	if rf != 0 {
		goto aU
	}
	rg = m.G1
	rh = m.G19
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	m.Env.PyErr_SetString(m, ri, rg+43629)
	a = m.M
aU:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hB
	rj = m.G5
	bF = hB
	bG = cV
	bH = rj
	goto e
c0:
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hi {
		d7 = d6
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hi + 1
	qR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d7 = qR
dw:
	qS = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(qS))) = e
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hj {
		goto aW
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hk
	if hk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hl
	i = d7
	H = hl
	goto aL
n:
	r1 = m.G9
	if f == r1 {
		goto aX
	}
	r2 = m.G10
	if f == r2 {
		goto aX
	}
	r3 = m.G5
	if f != r3 {
		goto dx
	}
aX:
	r4 = m.G9
	h5 = base.B2i32(f == r4)
dy:
	if h5 != 0 {
		goto dz
	}
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		pm = h6
		goto aJ
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	pm = h8
	goto aJ
do:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto aY
	}
	qW = m.G16
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, ho, qX)
	a = m.M
	if qY != 0 {
		goto dA
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hp
	qZ = m.G5
	bF = hp
	bG = 1591
	bH = qZ
	goto e
aY:
	d9 = Fn4370(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	q0 = m.G5
	if d9 != 0 {
		bd = d9
		goto dq
	}
	bF = 0
	bG = 1591
	bH = q0
	goto e
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dr:
	q4 = m.Env.PyObject_GetAttr(m, bd, hq)
	a = m.M
	am = q4
	goto ds
dt:
	q9 = m.Env.PyObject_GetAttr(m, am, hu)
	a = m.M
	an = q9
	goto du
aV:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto aZ
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rl = m.G5
	hE = *(*int32)(unsafe.Add(a, uint32(rl)))
	if 1073741823 < hE {
		goto a0
	}
	rm = m.G5
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = hF
	if hF != 0 {
		goto a0
	}
	rn = m.G5
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ro = m.G5
	if ed != ro {
		f = ed
		goto n
	}
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4344(m, b9, b+64, b+60, b+56)
	a = m.M
	ee = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[133])))
	aD = Fn4350(m, rq)
	a = m.M
	if aD == ee {
		en = ee
		goto a1
	}
	rr = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[143])))
	rs = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(rs)+72))
	if hH == 0 {
		goto dB
	}
	rt = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	ef = rt
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ef
	if ef != 0 {
		goto dD
	}
	en = aD
a1:
	bM = 0
	Fn4328(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	Fn4328(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	rG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4328(m, rG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	Fn4328(m, en)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	if hU == bM {
		hV = ee
		goto dE
	}
	rH = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = rH
dE:
	rI = m.G22
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.G4
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = Fn4401(m, hV, rL, rJ)
	a = m.M
	if rM != 0 {
		goto dF
	}
	pn = 1594
	goto aI
dv:
	eb = 0
	ec = m.Env.PyObject_Call(m, an, hy, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ec
	rk = m.G5
	if ec == eb {
		bF = eb
		bG = cV
		bH = rk
		goto e
	}
	ed = ec
	goto aV
dB:
	ru = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	ef = ru
	goto dC
dD:
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto a2
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a2:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rv = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	rw = m.G21
	if rv == rw {
		goto dG
	}
	cW = b + 48
	ca = 0
	cX = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hO = 0
	hP = Fn4371(m, rz, cW, cX, hO)
	a = m.M
	Fn4328(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	el = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hQ {
		goto a3
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hR
	if hR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
a3:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	if hP == em {
		en = em
		goto a1
	}
	rA = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < hS {
		goto a4
	}
	rB = m.G5
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = hT
	if hT != 0 {
		goto a4
	}
	rC = m.G5
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
a4:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	rD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4328(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	rE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4328(m, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	rF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	f = hP
	goto n
dG:
	bL = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dH:
	hL = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hL {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hL + 1
dI:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	ej = 2
	ek = b + 44
	hM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hM {
		cW = ek
		ca = bL
		cX = ej
		goto V
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = hN
	if hN != 0 {
		cW = ek
		ca = bL
		cX = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	cW = ek
	ca = bL
	cX = ej
	goto V
dF:
	eo = m.G1
	Fn4346(m, eo+46482, 1594, eo+2225)
	a = m.M
	Fn4347(m, b9, b+72, b+68, b+76)
	a = m.M
	hW = 1597
	rN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[133])))
	aE = Fn4350(m, rN)
	a = m.M
	if aE == 0 {
		pn = hW
		goto aI
	}
	rO = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[145])))
	rP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if hY == 0 {
		goto dJ
	}
	rQ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, aE, hX)
	a = m.M
	ep = rQ
dK:
	if ep == 0 {
		po = hW
		pp = aE
		goto aH
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto a5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	rS = m.G5
	h1 = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < h1 {
		goto a6
	}
	rT = m.G5
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = h2
	if h2 != 0 {
		goto a6
	}
	rU = m.G5
	m.Env.X_Py_Dealloc(m, rU)
	a = m.M
a6:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4328(m, rV)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	rW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4328(m, rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	rX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4328(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eq
	rY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4348(m, b9, rY, rZ, r0)
	a = m.M
	f = ep
	goto n
dJ:
	rR = m.Env.PyObject_GetAttr(m, aE, hX)
	a = m.M
	ep = rR
	goto dK
dx:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto dy
	}
	aq = f
	ar = h3
	as = 1603
	goto c
dz:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	r5 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[133])))
	if d5 == cZ {
		goto dL
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[132])))
	r8 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, r7, c0, r8)
	a = m.M
	if cb == 0 {
		goto dM
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h9 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = h9 + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	be = cb
dO:
	st = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[146])))
	su = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(su)+72))
	if iD == 0 {
		goto dP
	}
	sv = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, be, iC)
	a = m.M
	ap = sv
dQ:
	iE = 1607
	if ap != 0 {
		goto dR
	}
	aq = f
	ar = 0
	as = iE
	goto c
dL:
	es = 1610
	aF = Fn4350(m, c0)
	a = m.M
	if aF == 0 {
		aq = f
		ar = cZ
		as = es
		goto c
	}
	sc = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[147])))
	sd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	id = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if id == 0 {
		goto dS
	}
	se = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aF, ic)
	a = m.M
	ao = se
dT:
	if ao != 0 {
		goto dU
	}
	jp = f
	jq = 0
	jr = cZ
	js = es
	jt = aF
	goto c1
dM:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto a7
	}
	r9 = m.G16
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, ia, sa)
	a = m.M
	if sb != 0 {
		goto dV
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ib
	aq = f
	ar = ib
	as = 1607
	goto c
a7:
	er = Fn4370(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er != 0 {
		be = er
		goto dO
	}
	aq = f
	ar = 0
	as = 1607
	goto c
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
dS:
	sf = m.Env.PyObject_GetAttr(m, aF, ic)
	a = m.M
	ao = sf
	goto dT
dU:
	ie = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ie {
		goto a8
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ig
	if ig != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a8:
	sg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	sh = m.G21
	if sg == sh {
		goto dW
	}
	il = b + 48
	cc = ao
	im = -2147483647
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	si = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = si
	ev = 0
	sj = Fn4371(m, cc, il, im, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4328(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	in = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < in {
		goto a9
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = io
	if io != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a9:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		aq = f
		ar = ev
		as = es
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		goto ba
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	if iq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < is {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = is + 1
dY:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[133])))
	cd = Fn4350(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	it = 1611
	if cd == 0 {
		goto bb
	}
	sn = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[148])))
	so = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(so)+72))
	if iv == 0 {
		goto dZ
	}
	sp = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, cd, iu)
	a = m.M
	bN = sp
d0:
	if bN == 0 {
		goto bb
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iw = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iw {
		goto bc
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ix
	if ix != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bc:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	ce = m.Env.PyObject_VectorcallMethod(m, ss, b+44, int32(-2147483646), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	Fn4328(m, R)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iy {
		goto bd
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iz
	if iz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bd:
	if ce != 0 {
		goto d1
	}
	gc = ex
	gd = 0
	ge = it
	gf = R
	goto T
dW:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ih {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = ih + 1
d2:
	ii = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ii {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ii + 1
d3:
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto be
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	il = b + 44
	cc = eu
	im = 2
	goto dX
bb:
	gc = R
	gd = ir
	ge = it
	gf = R
	goto T
dZ:
	sq = m.Env.PyObject_GetAttr(m, cd, iu)
	a = m.M
	bN = sq
	goto d0
d1:
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		J = ce
		goto h
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		J = ce
		goto h
	}
	ju = ce
	jv = R
	goto aR
dP:
	sw = m.Env.PyObject_GetAttr(m, be, iC)
	a = m.M
	ap = sw
	goto dQ
dR:
	iF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iF {
		goto bf
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iG
	if iG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	sx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sy = m.G21
	if sx == sy {
		goto d4
	}
	cf = ap
	iL = b + 48
	iM = -2147483647
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	sz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sz
	iN = 0
	sA = Fn4371(m, cf, iL, iM, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sA
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c1 == iN {
		goto W
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iO {
		goto W
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iP
	if iP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
W:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iR {
		goto bg
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iS
	if iS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bg:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		aq = f
		ar = iQ
		as = iE
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto bh
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	iV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iV {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iV + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bO = 1608
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[133])))
	aG = Fn4350(m, sC)
	a = m.M
	if aG != 0 {
		goto d7
	}
	dI = 0
	dJ = cg
	dK = bO
	dL = h
	dM = h
	goto m
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iH + 1
d8:
	iI = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iI {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = iI + 1
d9:
	iJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bi:
	cf = ez
	iL = b + 44
	iM = 2
	goto d5
d7:
	sD = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[146])))
	sE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if iX == 0 {
		goto ea
	}
	sF = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, aG, iW)
	a = m.M
	S = sF
eb:
	if S != 0 {
		goto ec
	}
	dN = 0
	dO = cg
	dP = bO
	dQ = h
	dR = h
	dS = aG
	goto l
ea:
	sG = m.Env.PyObject_GetAttr(m, aG, iW)
	a = m.M
	S = sG
	goto eb
ec:
	iY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[133])))
	aH = Fn4350(m, sI)
	a = m.M
	if aH == 0 {
		dI = S
		dJ = cg
		dK = bO
		dL = h
		dM = h
		goto m
	}
	sJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[148])))
	sK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if i1 == 0 {
		goto ed
	}
	sL = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, aH, i0)
	a = m.M
	bP = sL
ee:
	if bP != 0 {
		goto ef
	}
	dN = S
	dO = cg
	dP = bO
	dQ = h
	dR = h
	dS = aH
	goto l
ed:
	sM = m.Env.PyObject_GetAttr(m, aH, i0)
	a = m.M
	bP = sM
	goto ee
ef:
	i2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i2 {
		goto bk
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i3
	if i3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	sN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	sO = m.G21
	if sN == sO {
		goto eg
	}
	i8 = -2147483647
	ch = S
	i9 = 0
	ja = b + 48
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	jb = 0
	sP = Fn4371(m, ch, ja, i8, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4328(m, sQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jc {
		goto bl
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jd
	if jd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bl:
	je = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < je {
		goto bm
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jf
	if jf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bm:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if jg != 0 {
		goto ei
	}
	jh = 0
	dI = jh
	dJ = jh
	dK = bO
	dL = h
	dM = h
	goto m
eg:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	eA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < i4 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = i4 + 1
ej:
	i5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i5 + 1
ek:
	i6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i6 {
		goto bn
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = i7
	if i7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	i8 = 2
	ch = eA
	i9 = c2
	ja = b + 44
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	ji = 0
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[135])))
	ci = m.Env.PyObject_VectorcallMethod(m, sS, b+44, int32(-2147483646), ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	Fn4328(m, h)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jj {
		goto bo
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jk
	if jk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bo:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	if ci == jl {
		bF = ji
		bG = bO
		bH = h
		goto e
	}
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		J = ci
		goto h
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jn
	if jn == 0 {
		ju = ci
		jv = h
		goto aR
	}
	J = ci
	goto h
dj:
	sY = m.Env.PyObject_GetAttr(m, aI, jw)
	a = m.M
	bf = sY
	goto dk
o:
	i = J
	H = c7
	goto aL
aP:
	c7 = 0
	goto o
dl:
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jD {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jD + 1
el:
	jE = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jE + 1
em:
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jF {
		goto bp
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jG
	if jG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	eH = eG
	cj = eF
	jH = b + 44
	jI = 3
	goto dm
dn:
	s5 = m.G9
	if ab == s5 {
		goto bq
	}
	s6 = m.G10
	if ab == s6 {
		goto bq
	}
	s7 = m.G5
	if ab != s7 {
		goto en
	}
bq:
	s8 = m.G9
	jO = base.B2i32(ab == s8)
eo:
	jP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jP {
		goto br
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jQ
	if jQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
br:
	if jO == 0 {
		goto aP
	}
	ck = 0
	jR = 1614
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[133])))
	aK = Fn4350(m, ta)
	a = m.M
	if aK == ck {
		cN = ck
		cO = jR
		goto g
	}
	tb = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[149])))
	tc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if jT == 0 {
		goto ep
	}
	td = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aK, jS)
	a = m.M
	aL = td
eq:
	if aL == 0 {
		f9 = ck
		ga = jR
		gb = aK
		goto U
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jU {
		goto bs
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jV
	if jV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bs:
	if d5 != 0 {
		goto er
	}
	aN = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	j8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j8 {
		j9 = J
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j8 + 1
	to = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j9 = to
es:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	ka = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tp
	eQ = 0
	tq = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[151])))
	c6 = m.Env.PyObject_VectorcallMethod(m, tq, b+44, int32(-2147483645), eQ)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4328(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	if c6 != 0 {
		goto et
	}
	T = 0
	k = T
	l = eQ
	t = d
	u = 1617
	n = T
	v = e
	w = c
	x = T
	y = J
	z = aN
	A = T
	B = T
	o = T
	C = T
	D = T
	E = T
	F = T
	G = T
	goto a
en:
	jM = 0
	jN = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if jN < jM {
		f9 = jM
		ga = bQ
		gb = ab
		goto U
	}
	jO = jN
	goto eo
ep:
	te = m.Env.PyObject_GetAttr(m, aK, jS)
	a = m.M
	aL = te
	goto eq
Y:
	U = 0
	k = U
	l = eR
	t = d
	u = 1616
	n = U
	v = e
	w = c
	x = U
	y = J
	z = aL
	A = U
	B = U
	o = U
	C = U
	D = U
	E = U
	F = U
	G = U
	goto a
er:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[133])))
	aM = Fn4350(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	if aM == 0 {
		eR = ck
		goto Y
	}
	th = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[146])))
	ti = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if jX == 0 {
		goto eu
	}
	tj = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, aM, jW)
	a = m.M
	eI = tj
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	if eI == 0 {
		eR = ck
		goto Y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jY {
		goto bt
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jZ
	if jZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tl = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	tm = m.G21
	if tl == tm {
		goto ew
	}
	cm = 0
	c3 = b + 48
	c4 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	tn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c5 = Fn4371(m, tn, c3, c4, 0)
	a = m.M
	Fn4328(m, cm)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < j4 {
		goto bu
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = j5
	if j5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bu:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	if c5 == eP {
		eR = eP
		goto Y
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j6 {
		aN = c5
		goto X
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j7
	if j7 != 0 {
		aN = c5
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aN = c5
	goto X
eu:
	tk = m.Env.PyObject_GetAttr(m, aM, jW)
	a = m.M
	eI = tk
	goto ev
ew:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = j0 + 1
ex:
	j1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = j1 + 1
ey:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	eM = 2
	eN = b + 44
	j2 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j2 {
		cm = cl
		c3 = eN
		c4 = eM
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = j3
	if j3 != 0 {
		cm = cl
		c3 = eN
		c4 = eM
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	cm = cl
	c3 = eN
	c4 = eM
	goto Z
et:
	kb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kb {
		c7 = aN
		goto o
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kc
	if kc != 0 {
		c7 = aN
		goto o
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	c7 = aN
	goto o
bv:
	pc = 0
	bC = pc
	bD = pc
	bE = 1619
	goto f
de:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto ez
	}
	tu = m.G16
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, kf, tv)
	a = m.M
	if tw == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	kg = Fn4370(m, eS)
	a = m.M
	if kg == 0 {
		goto bv
	}
	at = kg
	goto aM
df:
	tA = m.Env.PyObject_GetAttr(m, at, kh)
	a = m.M
	c8 = tA
	goto dg
dh:
	kj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kj {
		bg = c8
		goto eA
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kk
	if kk != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
eB:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = tB
eA:
	tC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[138])))
	tD = m.G5
	if co != tD {
		goto eC
	}
	tE = m.G5
	if bg != tE {
		goto p
	}
	cp = 1
q:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ko = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < ko {
		goto bw
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = kp
	if kp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bw:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	if cp == eX {
		goto eD
	}
	kq = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[132])))
	eY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[133])))
	tP = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, tO, eY, tP)
	a = m.M
	if cq == 0 {
		goto eE
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kr + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	bh = cq
eG:
	tU = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[152])))
	tV = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(tV)+72))
	if kx == 0 {
		goto eH
	}
	tW = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, bh, kw)
	a = m.M
	av = tW
eI:
	cr = 1621
	if av == 0 {
		pa = cr
		goto bx
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ky {
		goto by
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kz
	if kz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	tY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tZ = m.G21
	if tY == tZ {
		goto eJ
	}
	kE = b + 48
	bR = 0
	cs = av
	kF = -2147483647
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t1
	kG = 0
	s = Fn4371(m, cs, kE, kF, kG)
	a = m.M
	if bR == kG {
		goto aa
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto aa
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	kJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kJ {
		goto bz
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kK
	if kK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bz:
	c9 = 0
	if s == c9 {
		dG = c9
		dH = cr
		goto r
	}
	t2 = m.G9
	if s == t2 {
		goto bA
	}
	t3 = m.G10
	if s == t3 {
		goto bA
	}
	t4 = m.G5
	if s != t4 {
		goto eL
	}
bA:
	t5 = m.G9
	kN = base.B2i32(s == t5)
eM:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if kN != 0 {
		goto eN
	}
	if 1073741823 < da {
		goto bB
	}
	kO = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kO
	if kO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bB:
	kP = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[132])))
	e4 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[154])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, t6, e4, t7)
	a = m.M
	if ct == 0 {
		goto eO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kQ {
		bS = ct
		goto bC
	}
	kR = kQ + 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kR
	db = ct
	e6 = kR
eP:
	if 1073741823 < e6 {
		bS = db
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = e6 + 1
	bS = db
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	kV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kV {
		goto s
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kW
	if kW != 0 {
		goto s
	}
	kX = bS
eQ:
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kY {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kY + 1
eR:
	kZ = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[132])))
	e7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[133])))
	ud = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uc, e7, ud)
	a = m.M
	if cu == 0 {
		goto eS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k0 {
		aw = cu
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k0 + 1
	aw = cu
bD:
	uh = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[148])))
	ui = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(ui)+72))
	if k4 == 0 {
		goto eT
	}
	uj = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, aw, k3)
	a = m.M
	bT = uj
eU:
	k5 = 1622
	if bT != 0 {
		goto eV
	}
	o6 = g
	o7 = aw
	o8 = k5
	o9 = 0
eW:
	aX = 0
	k = o6
	l = o7
	t = d
	u = o8
	n = o9
	v = e
	w = c
	x = aX
	y = i
	z = H
	A = aX
	B = aX
	o = aX
	C = aX
	D = aX
	E = aX
	F = aX
	G = g
	goto a
bx:
	pb = 0
	bC = pb
	bD = pb
	bE = pa
	goto f
r:
	bC = 0
	bD = dG
	bE = dH
	goto f
eX:
	tN = m.Env.PyUnicode_Equal(m, bg, co)
	a = m.M
	cp = base.B2i32(tN != 0)
	goto q
p:
	au = m.Env.PyObject_RichCompare(m, bg, co, int32(2))
	a = m.M
	if au == 0 {
		pa = eT
		goto bx
	}
	tI = m.G9
	if au == tI {
		goto bE
	}
	tJ = m.G10
	if au == tJ {
		goto bE
	}
	tK = m.G5
	if au != tK {
		goto eY
	}
bE:
	tL = m.G9
	eV = base.B2i32(au == tL)
eZ:
	kl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kl {
		goto bF
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = km
	if km != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bF:
	kn = 0
	if kn <= eV {
		cp = eV
		goto q
	}
	dG = kn
	dH = eT
	goto r
eC:
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	tF = m.G29
	if eU == tF {
		goto p
	}
	tG = m.G28
	if eU != tG {
		goto e0
	}
	if bg != co {
		goto p
	}
	cp = 1
	goto q
e0:
	tH = m.G27
	if eU != tH {
		goto p
	}
	if bg != co {
		goto eX
	}
	cp = 1
	goto q
eY:
	tM = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	eV = tM
	goto eZ
bG:
	o6 = o3
	o7 = o4
	o8 = o5
	o9 = 0
	goto eW
bH:
	o3 = g
	o4 = 0
	o5 = 1622
	goto bG
i:
	Fn4328(m, cM)
	a = m.M
	bB = 0
	k = cK
	l = bi
	t = d
	u = 1623
	n = cL
	v = e
	w = c
	x = bB
	y = i
	z = H
	A = bB
	B = bB
	o = bB
	C = bB
	D = bB
	E = bB
	F = V
	G = g
	goto a
ab:
	cK = f8
	cL = K
	cM = q
	goto i
bI:
	bZ = 0
	k = oW
	l = oX
	t = d
	u = oY
	n = oZ
	v = e
	w = c
	x = bZ
	y = i
	z = H
	A = bZ
	B = bZ
	o = bZ
	C = bZ
	D = bZ
	E = o0
	F = o1
	G = o2
	goto a
d:
	oV = 0
	oW = oV
	oX = aS
	oY = aT
	oZ = oV
	o0 = aU
	o1 = aV
	o2 = aW
	goto bI
ac:
	fF = 0
	Y = m.Env.PySet_New(m, fF)
	a = m.M
	if Y != 0 {
		goto e1
	}
	aS = fF
	aT = 1642
	aU = I
	aV = ae
	aW = af
	goto d
eD:
	e1 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e1 != 0 {
		goto e2
	}
	bC = 0
	bD = eX
	bE = 1640
	goto f
eE:
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto bJ
	}
	tQ = m.G16
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_GivenExceptionMatches(m, ks, tR)
	a = m.M
	if tS != 0 {
		goto e3
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eZ
	bC = eZ
	bD = eZ
	bE = 1621
	goto f
bJ:
	e0 = Fn4370(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	if e0 != 0 {
		bh = e0
		goto eG
	}
	kt = 0
	bC = kt
	bD = kt
	bE = 1621
	goto f
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
e2:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ku {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ku + 1
e4:
	tT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(tT))) = c
	kv = 0
	I = e1
	ae = kv
	af = kv
	goto ac
eH:
	tX = m.Env.PyObject_GetAttr(m, bh, kw)
	a = m.M
	av = tX
	goto eI
eJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kA + 1
e5:
	kB = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kB {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = kB + 1
e6:
	kC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kC {
		goto bK
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kD
	if kD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bK:
	kE = b + 44
	bR = e3
	cs = e2
	kF = 2
	goto eK
eL:
	kL = 0
	kM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if kL <= kM {
		kN = kM
		goto eM
	}
	pd = s
	pe = 0
	pf = cr
	pg = kL
	goto di
eN:
	if 1073741823 < da {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = da + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	kT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kT {
		goto s
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kU
	if kU != 0 {
		goto s
	}
	kX = s
	goto eQ
eO:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto e8
	}
	t8 = m.G16
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_GivenExceptionMatches(m, kS, t9)
	a = m.M
	if ua == 0 {
		dG = c9
		dH = cr
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	e5 = Fn4370(m, e4)
	a = m.M
	if e5 == 0 {
		dG = c9
		dH = cr
		goto r
	}
	ub = *(*int32)(unsafe.Add(a, uint32(e5)))
	db = e5
	e6 = ub
	goto eP
eS:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto e9
	}
	ue = m.G16
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, k1, uf)
	a = m.M
	if ug == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e9:
	k2 = Fn4370(m, e7)
	a = m.M
	if k2 == 0 {
		goto bH
	}
	aw = k2
	goto bD
eT:
	uk = m.Env.PyObject_GetAttr(m, aw, k3)
	a = m.M
	bT = uk
	goto eU
eV:
	k6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < k6 {
		goto bL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	un = m.Env.PyObject_VectorcallMethod(m, um, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = un
	k8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k8 {
		goto bM
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k9
	if k9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bM:
	la = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < la {
		goto bN
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lb
	if lb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bN:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		lc = 0
		o3 = lc
		o4 = lc
		o5 = k5
		goto bG
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	ld = m.Env.PyList_New(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ld
	if ld == bi {
		cK = bi
		cL = bi
		cM = bi
		goto i
	}
	le = *(*int32)(unsafe.Add(a, uint32(V)+4))
	uo = m.G32
	if le == uo {
		goto fa
	}
	up = m.G31
	if le != up {
		goto fb
	}
fa:
	lf = 0
	lg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lg {
		e9 = lf
		de = lf
		K = V
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lg + 1
	lh = 0
	e9 = lh
	de = lh
	K = V
bO:
	ax = e9
	L = 0
ad:
	if de != 0 {
		goto fc
	}
	ur = *(*int32)(unsafe.Add(a, uint32(K)+4))
	us = m.G32
	lj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ur != us {
		goto fd
	}
	if lj <= ax {
		goto t
	}
	ut = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ut+ax<<2)))
	lk = *(*int32)(unsafe.Add(a, uint32(fa)))
	if lk < 1073741824 {
		lm = lk
		fc = fa
		goto bP
	}
	fd = fa
bQ:
	dx = ax + 1
	q = fd
fe:
	if L == 0 {
		goto ae
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m3 {
		goto ae
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m4
	if m4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	vo = m.G9
	if q == vo {
		goto bR
	}
	vp = m.G10
	if q == vp {
		goto bR
	}
	vq = m.G5
	if q != vq {
		goto ff
	}
bR:
	vr = m.G9
	m7 = base.B2i32(q == vr)
fg:
	if m7 == 0 {
		ax = dx
		L = q
		goto ad
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < m8 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = m8 + 1
fh:
	m9 = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vs
	vt = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	bt = m.Env.PyObject_VectorcallMethod(m, vt, b+44, int32(-2147483646), int32(0))
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < na {
		goto bS
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nb
	if nb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bS:
	if bt != 0 {
		goto fi
	}
	f8 = 0
	goto ab
fb:
	dc = 0
	dd = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if dd == dc {
		cK = dc
		cL = dc
		cM = dc
		goto i
	}
	e8 = 0
	uq = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	li = *(*int32)(unsafe.Add(a, uint32(uq)+112))
	if li == e8 {
		cK = e8
		cL = dd
		cM = e8
		goto i
	}
	e9 = -1
	de = li
	K = dd
	goto bO
t:
	lp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lp {
		goto bT
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lq
	if lq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bT:
	if L == 0 {
		goto af
	}
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lr {
		goto af
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ls
	if ls != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lt {
		goto bU
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lu
	if lu != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bU:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	if d5 == df {
		j = W
		goto bV
	}
	lv = 0
	lw = m.Env.PyList_New(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lw
	if lw == lv {
		goto bW
	}
	lx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ux = m.G32
	if lx == ux {
		goto fj
	}
	uy = m.G31
	if lx != uy {
		goto fk
	}
fj:
	ly = 0
	lz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lz {
		fe = ly
		N = W
		dh = ly
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = lz + 1
	lA = 0
	fe = lA
	N = W
	dh = lA
bX:
	bj = fe
	bk = 0
fl:
	if dh != 0 {
		goto fm
	}
	uA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uB = m.G32
	lD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uA != uB {
		goto fn
	}
	if lD <= bj {
		goto u
	}
	uC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(uC+bj<<2)))
	lE = *(*int32)(unsafe.Add(a, uint32(ff)))
	if lE < 1073741824 {
		lG = lE
		fh = ff
		goto bY
	}
	fi = ff
bZ:
	lN = bj + 1
	di = fi
fo:
	if bk == 0 {
		goto ag
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lO {
		goto ag
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lP
	if lP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	lQ = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[132])))
	fj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[133])))
	uI = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, uH, fj, uI)
	a = m.M
	if cv == 0 {
		goto fp
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lR {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lR + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	bl = cv
fr:
	uM = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[146])))
	uN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(uN)+72))
	if lV == 0 {
		goto fs
	}
	uO = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, bl, lU)
	a = m.M
	ac = uO
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	if ac == 0 {
		goto b0
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lW {
		goto b1
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lX
	if lX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b1:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lY
	uQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	uR = m.G21
	if uQ == uR {
		goto fu
	}
	bm = ac
	dj = b + 48
	aO = lY
	dk = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	l6 = 0
	bn = Fn4371(m, bm, dj, dk, l6)
	a = m.M
	if aO == l6 {
		goto ai
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l7 {
		goto ai
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l8
	if l8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	l9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < l9 {
		goto b2
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ma
	if ma != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b2:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	if bn == fn {
		dt = fn
		goto aj
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uS = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uS <= fo {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = fo + 1
	uT = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(uT+fo<<2))) = bn
	dl = 0
ak:
	if dl == 0 {
		bj = lN
		bk = di
		goto fl
	}
	dt = bn
aj:
	du = dt
	dv = di
	dw = N
al:
	Fn4328(m, dv)
	a = m.M
	mY = du
	mZ = 0
	m0 = 1626
	m1 = dw
	m2 = W
fw:
	bs = 0
	k = mY
	l = mZ
	t = d
	u = m0
	n = m1
	v = e
	w = c
	x = bs
	y = i
	z = H
	A = bs
	B = bs
	o = bs
	C = bs
	D = bs
	E = bs
	F = m2
	G = g
	goto a
fc:
	ln = m.T0[de].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ln != 0 {
		dx = ax
		q = ln
		goto fe
	}
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto t
	}
	uu = m.G23
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = Fn4390(m, lo, uv)
	a = m.M
	if uw != 0 {
		goto fx
	}
	cK = 0
	cL = K
	cM = L
	goto i
bP:
	*(*int32)(unsafe.Add(a, uint32(fc))) = lm + 1
	fd = fc
	goto bQ
fd:
	if lj <= ax {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K+16+ax<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ll {
		fd = fb
		goto bQ
	}
	lm = ll
	fc = fb
	goto bP
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
bW:
	mX = 0
	du = df
	dv = mX
	dw = mX
	goto al
b0:
	dt = 0
	goto aj
bV:
	bV = 0
	md = m.Env.PyList_New(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = md
	if md == bV {
		cA = bV
		cB = bV
		cC = bV
		goto v
	}
	me = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uU = m.G32
	if me == uU {
		goto fy
	}
	uV = m.G31
	if me != uV {
		goto fz
	}
fy:
	mf = 0
	mg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mg {
		do = mf
		fr = mf
		O = j
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = mg + 1
	mh = 0
	do = mh
	fr = mh
	O = j
b3:
	bo = 0
	bp = fr
fA:
	if do != 0 {
		goto fB
	}
	uX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	uY = m.G32
	mj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uX != uY {
		goto fC
	}
	if mj <= bp {
		goto w
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(uZ+bp<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if mk < 1073741824 {
		fu = fs
		mm = mk
		goto b4
	}
	fv = fs
b5:
	dr = fv
	mR = bp + 1
fD:
	if bo == 0 {
		goto am
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mS {
		goto am
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mT
	if mT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
am:
	fB = 0
	br = Fn4510(m, c, dr, fB)
	a = m.M
	if br == fB {
		mW = fB
		goto fE
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vm = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if vm <= fC {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = fC + 1
	vn = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+fC<<2))) = br
	ds = 0
an:
	if ds == 0 {
		bo = dr
		bp = mR
		goto fA
	}
	mW = br
fE:
	cA = mW
	cB = O
	cC = dr
v:
	Fn4328(m, cC)
	a = m.M
	mY = cA
	mZ = bV
	m0 = 1628
	m1 = cB
	m2 = j
	goto fw
fk:
	dg = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if dg == 0 {
		goto bW
	}
	lB = 0
	uz = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(uz)+112))
	if lC == lB {
		du = df
		dv = lB
		dw = dg
		goto al
	}
	fe = -1
	N = dg
	dh = lC
	goto bX
u:
	lJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lJ {
		goto b6
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lK
	if lK != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b6:
	Fn4328(m, bk)
	a = m.M
	uG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lL {
		goto b7
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lM
	if lM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j = uG
	goto bV
fm:
	lH = m.T0[dh].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if lH != 0 {
		lN = bj
		di = lH
		goto fo
	}
	lI = m.Env.PyErr_Occurred(m)
	a = m.M
	if lI == 0 {
		goto u
	}
	uD = m.G23
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = Fn4390(m, lI, uE)
	a = m.M
	if uF != 0 {
		goto fG
	}
	du = 0
	dv = bk
	dw = N
	goto al
bY:
	*(*int32)(unsafe.Add(a, uint32(fh))) = lG + 1
	fi = fh
	goto bZ
fn:
	if lD <= bj {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N+16+bj<<2)))
	lF = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lF {
		fi = fg
		goto bZ
	}
	lG = lF
	fh = fg
	goto bY
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
fp:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto b8
	}
	uJ = m.G16
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_GivenExceptionMatches(m, lS, uK)
	a = m.M
	if uL != 0 {
		goto fH
	}
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lT
	dt = lT
	goto aj
b8:
	fk = Fn4370(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fk
	if fk == 0 {
		goto b0
	}
	bl = fk
	goto fr
fH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fs:
	uP = m.Env.PyObject_GetAttr(m, bl, lU)
	a = m.M
	ac = uP
	goto ft
fu:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lZ {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lZ + 1
fI:
	l3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < l3 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = l3 + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	fl = 2
	fm = b + 44
	l4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l4 {
		bm = bU
		dj = fm
		aO = cw
		dk = fl
		goto ah
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = l5
	if l5 != 0 {
		bm = bU
		dj = fm
		aO = cw
		dk = fl
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	bm = bU
	dj = fm
	aO = cw
	dk = fl
	goto ah
fv:
	fp = m.Env.PyList_Append(m, cx, bn)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mb {
		dl = fp
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mc
	if mc != 0 {
		dl = fp
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	dl = fp
	goto ak
fz:
	dm = 0
	dn = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if dn == dm {
		cA = dm
		cB = dm
		cC = dm
		goto v
	}
	fq = 0
	uW = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(uW)+112))
	if mi == fq {
		cA = fq
		cB = dn
		cC = fq
		goto v
	}
	do = mi
	fr = -1
	O = dn
	goto b3
w:
	mp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mp {
		goto b9
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mq
	if mq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	Fn4328(m, bo)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ms + 1
fK:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[157])))
	u5 = m.Env.PyObject_VectorcallMethod(m, u4, b+44, int32(-2147483647), mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u5
	Fn4328(m, c)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mu != 0 {
		goto fL
	}
	aS = mr
	aT = 1634
	aU = X
	aV = j
	aW = g
	goto d
fB:
	mn = m.T0[do].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if mn != 0 {
		dr = mn
		mR = bp
		goto fD
	}
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto w
	}
	u0 = m.G23
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = Fn4390(m, mo, u1)
	a = m.M
	if u2 != 0 {
		goto fM
	}
	cA = 0
	cB = O
	cC = bo
	goto v
b4:
	*(*int32)(unsafe.Add(a, uint32(fu))) = mm + 1
	fv = fu
	goto b5
fC:
	if mj <= bp {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(O+16+bp<<2)))
	ml = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ml {
		fv = ft
		goto b5
	}
	fu = ft
	mm = ml
	goto b4
fM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
fL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mu
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[133])))
	cy = Fn4350(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	bW = 1635
	if cy == dp {
		aS = dp
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	u8 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[158])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if mw == 0 {
		goto fN
	}
	va = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, cy, mv)
	a = m.M
	bq = va
fO:
	if bq == 0 {
		aS = dp
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mx {
		goto ca
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = my
	if my != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ca:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fx
	mz = Fn4556(m, l1, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	if mz == fx {
		mP = fx
		mQ = bq
		goto cb
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mA {
		goto cc
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mB
	if mB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cc:
	vc = m.G9
	bX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if vc == bX {
		goto cd
	}
	vd = m.G10
	if bX == vd {
		goto cd
	}
	ve = m.G5
	if bX != ve {
		goto fP
	}
cd:
	vf = m.G9
	mE = base.B2i32(bX != vf)
	dq = bX
fQ:
	mF = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mF {
		goto ce
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mG
	if mG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ce:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fy
	if mE != 0 {
		goto fR
	}
	fz = Fn4625(m, d, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	if fz == 0 {
		aS = fy
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	ad = Fn4626(m, fz)
	a = m.M
	if ad == 0 {
		aS = fy
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mH = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mH {
		goto cf
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mI
	if mI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vh = m.G9
	if ad == vh {
		goto cg
	}
	vi = m.G10
	if ad == vi {
		goto cg
	}
	vj = m.G5
	if ad != vj {
		goto fS
	}
cg:
	vk = m.G9
	mL = base.B2i32(ad == vk)
fT:
	mM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mM {
		goto ch
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mN
	if mN != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ch:
	if mL == 0 {
		I = X
		ae = j
		af = g
		goto ac
	}
fR:
	mO = 0
	vl = m.Env.PyList_Insert(m, X, mO, c)
	a = m.M
	if vl != -1 {
		I = X
		ae = j
		af = g
		goto ac
	}
	aS = mO
	aT = 1636
	aU = X
	aV = j
	aW = g
	goto d
fN:
	vb = m.Env.PyObject_GetAttr(m, cy, mv)
	a = m.M
	bq = vb
	goto fO
cb:
	oW = 0
	oX = mP
	oY = bW
	oZ = mQ
	o0 = X
	o1 = j
	o2 = g
	goto bI
fP:
	mC = 0
	mD = m.Env.PyObject_IsTrue(m, bX)
	a = m.M
	if mD < mC {
		aS = mC
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mE = base.B2i32(mD == 0)
	dq = vg
	goto fQ
fS:
	mJ = 0
	mK = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if mK < mJ {
		mP = mJ
		mQ = ad
		goto cb
	}
	mL = mK
	goto fT
fF:
	fD = m.Env.PyList_Append(m, cz, br)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mU {
		ds = fD
		goto an
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mV
	if mV != 0 {
		ds = fD
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ds = fD
	goto an
ff:
	m5 = 0
	m6 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if m6 < m5 {
		f8 = m5
		goto ab
	}
	m7 = m6
	goto fg
fi:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vu = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if !(vu <= fE) {
		*(*int32)(unsafe.Add(a, uint32(cD)+8)) = fE + 1
		vv = *(*int32)(unsafe.Add(a, uint32(cD)+12))
		*(*int32)(unsafe.Add(a, uint32(vv+fE<<2))) = bt
		ax = dx
		L = q
		goto ad
	}
	vw = m.Env.PyList_Append(m, cD, bt)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nc {
		goto ci
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nd
	if nd != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ci:
	if vw == 0 {
		ax = dx
		L = q
		goto ad
	}
	f8 = bt
	goto ab
e1:
	ne = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vx = m.G32
	if ne == vx {
		goto fU
	}
	vy = m.G31
	if ne != vy {
		goto fV
	}
fU:
	nf = 0
	ng = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ng {
		fG = nf
		r = i
		dz = nf
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ng + 1
	nh = 0
	fG = nh
	r = i
	dz = nh
cj:
	dA = 0
	nm = dA
	nn = fG
	no = dA
	bu = dA
	bv = dA
fW:
	bw = nn
	aP = nm
	ay = no
fX:
	if dz != 0 {
		goto fY
	}
	vA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	vB = m.G32
	np = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if vA != vB {
		goto fZ
	}
	if np <= bw {
		goto x
	}
	vC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(vC+bw<<2)))
	nq = *(*int32)(unsafe.Add(a, uint32(fH)))
	if nq < 1073741824 {
		fJ = fH
		ns = nq
		goto ck
	}
	dB = fH
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	aQ = dB
	fM = bw + 1
f0:
	if aP == 0 {
		goto ao
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nz {
		goto ao
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nA
	if nA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nB
	nC = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[132])))
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[133])))
	vH = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, vG, fN, vH)
	a = m.M
	if cF == nB {
		goto f1
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nD {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nD + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	bx = cF
f3:
	vL = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[134])))
	vM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if nI == 0 {
		goto f4
	}
	vN = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, bx, nH)
	a = m.M
	Z = vN
f5:
	fP = 0
	if Z == fP {
		goto cm
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nJ {
		goto cn
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nK
	if nK != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nL {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nL + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	nM = m.Env.PyObject_VectorcallMethod(m, vQ, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nN {
		az = nM
		goto f7
	}
	fQ = nN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fQ
	if fQ != 0 {
		nP = fQ
		goto f8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nO {
		goto co
	}
	nP = nO
f8:
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nQ
	if nQ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
co:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	az = vR
f7:
	if az == 0 {
		goto cm
	}
	if ay == 0 {
		goto ap
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nR {
		goto ap
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nS
	if nS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nT = m.Env.PySet_Contains(m, Y, az)
	a = m.M
	if -1 < nT {
		nW = nT
		goto cp
	}
	nU = 0
	nV = Fn4627(m, Y, az)
	a = m.M
	if nU <= nV {
		nW = nV
		goto cp
	}
	oP = 0
	oQ = nU
	oR = 1645
f9:
	f2 = oP
	f3 = oQ
	f4 = oR
	f5 = 0
	f6 = bu
	f7 = bv
cq:
	k = f2
	l = f3
	t = d
	u = f4
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aQ
	B = az
	o = f5
	C = f6
	D = f7
	E = I
	F = ae
	G = af
	goto a
fV:
	dy = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if dy != 0 {
		goto ga
	}
	ni = 0
	nk = ni
	nl = ni
gb:
	cE = 0
	k = nk
	l = fF
	t = d
	u = 1643
	n = nl
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = cE
	B = cE
	o = cE
	C = cE
	D = cE
	E = I
	F = ae
	G = af
	goto a
ga:
	vz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(vz)+112))
	if nj != 0 {
		fG = -1
		r = dy
		dz = nj
		goto cj
	}
	nk = 0
	nl = dy
	goto gb
cr:
	k = oS
	l = oT
	t = d
	u = oU
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aQ
	B = ay
	o = 0
	C = bu
	D = bv
	E = I
	F = ae
	G = af
	goto a
cm:
	oS = fP
	oT = 0
	oU = 1644
	goto cr
aq:
	f2 = fZ
	f3 = f0
	f4 = f1
	f5 = 0
	f6 = aR
	f7 = bz
	goto cq
cs:
	fZ = 0
	f0 = fV
	f1 = 1649
	goto aq
gc:
	oK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < oK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = oK + 1
gd:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oL = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < oL {
		goto ct
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = oM
	if oM != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oN {
		goto cu
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oO
	if oO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cu:
	bI = d
	aZ = e
	a0 = c
	a1 = Y
	a2 = i
	a3 = H
	a4 = aQ
	a5 = az
	a6 = aR
	cP = aR
	a7 = bz
	a8 = I
	a9 = ae
	ba = af
	goto j
ge:
	vS = m.Env.PySet_Add(m, Y, az)
	a = m.M
	if vS != -1 {
		goto gf
	}
	oP = fP
	oQ = 0
	oR = 1646
	goto f9
x:
	nu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nu {
		goto cv
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nv
	if nv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cv:
	nw = m.G5
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < nx {
		bI = d
		aZ = e
		a0 = c
		a1 = Y
		a2 = i
		a3 = H
		a4 = aP
		a5 = ay
		a6 = bu
		cP = nw
		a7 = bv
		a8 = I
		a9 = ae
		ba = af
		goto j
	}
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(ny))) = nx + 1
	bI = d
	aZ = e
	a0 = c
	a1 = Y
	a2 = i
	a3 = H
	a4 = aP
	a5 = ay
	a6 = bu
	cP = ny
	a7 = bv
	a8 = I
	a9 = ae
	ba = af
	goto j
fY:
	fK = m.T0[dz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK != 0 {
		aQ = fK
		fM = bw
		goto f0
	}
	nt = m.Env.PyErr_Occurred(m)
	a = m.M
	if nt == 0 {
		goto x
	}
	vD = m.G23
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = Fn4390(m, nt, vE)
	a = m.M
	if vF != 0 {
		goto gg
	}
	fL = 0
	k = fL
	l = fL
	t = d
	u = 1643
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aP
	B = ay
	o = fL
	C = bu
	D = bv
	E = I
	F = ae
	G = af
	goto a
ck:
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ns + 1
	dB = fJ
	goto cl
fZ:
	if np <= bw {
		goto x
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r+16+bw<<2)))
	nr = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < nr {
		dB = fI
		goto cl
	}
	fJ = fI
	ns = nr
	goto ck
gg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
f1:
	nE = m.Env.PyErr_Occurred(m)
	a = m.M
	if nE == 0 {
		goto cw
	}
	vI = m.G16
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_GivenExceptionMatches(m, nE, vJ)
	a = m.M
	if vK != 0 {
		goto gh
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	nG = nF
gi:
	oS = 0
	oT = nG
	oU = 1644
	goto cr
cw:
	fO = Fn4370(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fO
	if fO != 0 {
		bx = fO
		goto f3
	}
	nG = 0
	goto gi
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
f4:
	vO = m.Env.PyObject_GetAttr(m, bx, nH)
	a = m.M
	Z = vO
	goto f5
cp:
	if nW != 0 {
		bw = fM
		aP = aQ
		ay = az
		goto fX
	}
	goto ge
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	nX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nX {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = nX + 1
gj:
	bY = bv
	fR = 0
	by = bu
	nY = -1
gk:
	nZ = nY + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vT = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if vT <= nZ {
		goto gl
	}
	vU = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(vU+fR)))
	n0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < n0 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = n0 + 1
gm:
	if bY == 0 {
		goto ar
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n1 {
		goto ar
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = n2
	if n2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ar:
	n3 = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[132])))
	fS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[133])))
	vW = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, vV, fS, vW)
	a = m.M
	if cH == 0 {
		goto gn
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n4 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n4 + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	bA = cH
gq:
	v0 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[134])))
	v1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(v1)+72))
	if oa == 0 {
		goto gr
	}
	v2 = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, bA, n9)
	a = m.M
	P = v2
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	ob = 1648
	if P != 0 {
		goto gt
	}
	dC = 0
	dD = ob
as:
	oj = 0
	f2 = oj
	f3 = dC
	f4 = dD
	f5 = oj
	f6 = by
	f7 = bz
	goto cq
gu:
	if by == 0 {
		goto at
	}
	ok = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ok {
		goto at
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ol
	if ol != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = om
	on = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[132])))
	fW = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[160])))
	v7 = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, v6, fW, v7)
	a = m.M
	if cI == om {
		goto gv
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oo {
		aA = cI
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = oo + 1
	aA = cI
cx:
	wb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	wc = m.G21
	if wb == wc {
		goto gw
	}
	cJ = aA
	ov = 0
	ow = -2147483646
	ox = b + 48
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	oy = 0
	ag = Fn4371(m, cJ, ox, ow, oy)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dF == oy {
		goto au
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oz {
		goto au
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oA
	if oA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	oB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oB {
		goto cy
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oC
	if oC != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cy:
	oD = 1649
	if ag != 0 {
		goto gy
	}
	oE = 0
	fZ = oE
	f0 = oE
	f1 = oD
	goto aq
gl:
	n7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n7 {
		goto cz
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = n8
	if n8 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nm = aQ
	nn = fM
	no = az
	bu = by
	bv = bY
	goto fW
gn:
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 == 0 {
		goto cA
	}
	vX = m.G16
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	vZ = m.Env.PyErr_GivenExceptionMatches(m, n5, vY)
	a = m.M
	if vZ != 0 {
		goto gz
	}
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n6
	dC = n6
	dD = 1648
	goto as
cA:
	fT = Fn4370(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fT
	if fT != 0 {
		bA = fT
		goto gq
	}
	dC = 0
	dD = 1648
	goto as
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cA
gr:
	v3 = m.Env.PyObject_GetAttr(m, bA, n9)
	a = m.M
	P = v3
	goto gs
gt:
	oc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oc {
		goto cB
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = od
	if od != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oe {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = oe + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	aR = m.Env.PyObject_VectorcallMethod(m, v5, b+44, int32(-2147483645), int32(0))
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < of {
		goto av
	}
	fU = of + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fU
	if fU != 0 {
		oh = fU
		goto gB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < og {
		goto av
	}
	oh = og
gB:
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oi
	if oi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	if aR != 0 {
		goto gu
	}
	dC = fV
	dD = ob
	goto as
gv:
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op == 0 {
		goto gC
	}
	v8 = m.G16
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, op, v9)
	a = m.M
	if wa == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gC:
	oq = Fn4370(m, fW)
	a = m.M
	if oq == 0 {
		goto cs
	}
	aA = oq
	goto cx
gw:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
	fX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	or = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < or {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = or + 1
gD:
	os = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < os {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = os + 1
gE:
	ot = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ot {
		goto cC
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ou
	if ou != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cC:
	cJ = fX
	ov = dE
	ow = 3
	ox = b + 44
	goto gx
gy:
	wd = m.G9
	if ag == wd {
		goto cD
	}
	we = m.G10
	if ag == we {
		goto cD
	}
	wf = m.G5
	if ag != wf {
		goto gF
	}
cD:
	wg = m.G9
	oH = base.B2i32(ag == wg)
gG:
	oI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oI {
		goto cE
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = oJ
	if oJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cE:
	if oH == 0 {
		bY = bz
		fR = fR + 4
		by = aR
		nY = nZ
		goto gk
	}
	goto gc
gF:
	oF = 0
	oG = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if oG < oF {
		fZ = oF
		f0 = ag
		f1 = oD
		goto aq
	}
	oH = oG
	goto gG
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+67975)
	a = m.M
	return 0
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hd, b, cu, he, aR, cv, bp, cw, bq, cx, hf, hg, br, cy, bs, cz int32
	var aS, hh, hi, hj, hk, hl, cA, bt, bu, cB, hm, cC, cD, bv, ak, al int32
	var hn, ho, hp, hq, cE, am, L, cF, cG, cH, hr, hs, G, cI, cJ, cK int32
	var ht, hu, hv, hw, cL, cM, cN, cO, cP, cQ, hx, bw, hy, as, cR, cS int32
	var hz, hA, hB, cT, N, hC, cU, hD, cV, hE, hF, t, cW, cX, hG, at int32
	var hH, hI, bx, hJ, hK, hL, hM, cY, O, hN, hO, hP, hQ, hR, by, cZ int32
	var c0, au, av, c1, c2, bz, hS, hT, c3, hU, bA, c4, hV, hW, hX, c5 int32
	var hY, c6, hZ, h0, u, c7, h1, h2, c8, c9, da, aT, h3, db, h4, aU int32
	var bB, aV, aW, dc, c, aX, aw, aY, A, g, v, B, h5, h6, dd, h7 int32
	var bC, de, bD, df, dg, bE, aZ, bF, dh, h8, h9, ia, di, dj, ib, bG int32
	var dk, ic, id, dl, an, h, dm, dn, do, dp, ie, bH, ig, ax, dq, dr int32
	var ih, ii, ij, ds, bI, ac, ik, dt, il, du, im, in, C, dv, H, dw int32
	var dx, dy, io, ip, d, dz, bJ, dA, dB, dC, dD, dE, iq, dF, ir, dG int32
	var is, it, D, dH, iu, iv, iw, ix, dI, dJ, dK, dL, dM, dN, iy, a0 int32
	var iz, I, dO, dP, iA, iB, iC, dQ, bK, dR, dS, dT, iD, iE, iF, dU int32
	var bL, dV, ad, iG, dW, iH, dX, iI, iJ, E, dY, dZ, d0, d1, iK, iL int32
	var ae, d2, bM, d3, d4, d5, d6, d7, d8, d9, iM, bN, iN, ay, ea, eb int32
	var iO, iP, iQ, ec, bO, af, iR, ed, iS, ee, iT, iU, w, ef, bP, bQ int32
	var eg, eh, ei, iV, iW, az, ej, bR, ek, el, em, en, eo, ep, ag, iX int32
	var eq, iY, er, iZ, i0, x, es, et, eu, ev, i1, i2, Z, ew, bS, ex int32
	var ey, ez, eA, eB, eC, eD, eE, i3, bT, i4, aA, eF, eG, i5, i6, i7 int32
	var eH, P, i8, eI, i9, eJ, ja, jb, y, eK, eL, eM, eN, jc, jd, aB int32
	var eO, bU, eP, eQ, eR, eS, eT, eU, eV, eW, bV, bW, e, f, eX, eY int32
	var je, bX, jf, aC, eZ, e0, jg, jh, ji, e1, Q, jj, e2, jk, e3, jl int32
	var jm, q, ao, e4, e5, e6, ah, e7, e8, e9, jn, fa, jo, jp, aa, fb int32
	var fc, fd, fe, ff, fg, aD, jq, jr, fh, bY, ap, js, jt, bZ, ju, jv int32
	var jw, R, jx, jy, jz, jA, jB, b0, fi, fj, fk, jC, aE, b1, fl, fm int32
	var b2, fn, fo, aq, jD, b3, ai, jE, fp, b4, fq, b5, fr, jF, a1, r int32
	var s, fs, ft, jG, b6, jH, aF, fu, fv, jI, jJ, jK, fw, J, jL, fx int32
	var jM, fy, jN, jO, K, a2, fz, jP, jQ, a3, a4, fA, fB, fC, fD, aG int32
	var ar, fE, fF, b7, fG, fH, fI, fJ, fK, ab, fL, fM, fN, fO, fP, a5 int32
	var fQ, fR, fS, fT, fU, fV, fW, a6, fX, fY, fZ, a7, f0, f1, f2, a8 int32
	var f3, f4, b8, f5, jR, i, jS, aj, jT, F, jU, jV, jW, aH, b9, ca int32
	var f6, f7, cb, cc, f8, cd, jX, ce, f9, jY, ga, cf, gb, cg, ch, gc int32
	var gd, ci, ge, jZ, z, a9, j0, j1, gf, gg, cj, gh, gi, ck, gj, gk int32
	var gl, ba, gm, gn, gp, bb, gq, gr, gs, gt, gu, gv, gw, gx, bc, gy int32
	var gz, gA, gB, bd, aI, gC, gD, S, T, cl, cm, gE, be, bf, bg, cn int32
	var gF, gG, co, cp, cq, cr, cs, j, k, l, n, o, p, gH, gI, aJ int32
	var aK, aL, aM, aN, bh, gJ, gK, gL, gM, ct, gN, gO, aO, gP, gQ, bi int32
	var gR, gS, bj, gT, gU, gV, gW, gX, U, V, W, X, gY, gZ, g0, g1 int32
	var g2, g3, Y, bk, g4, g5, bl, g6, g7, aP, bm, j2, j3, j4, bn, g8 int32
	var g9, bo, ha, hb, hc, aQ int32
	var j5 int64
	_, _ = hj, j4
	hd = m.G0
	b = hd - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = he
	j5 = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	if l3 == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto i
	}
	if aR == 0 {
		goto ad
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto a5
	case 1:
		goto ae
	case 2:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 46042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 21920
	hh = m.G12
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aS+104287, b)
	a = m.M
j:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ha {
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hb
	if hb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	hc = m.G1
	Fn8828(m, hc+46008, 160, hc+1834)
	a = m.M
	aQ = 0
k:
	m.G0 = b + 96
	return aQ
i:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bn == 0 {
		goto j
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g8 {
		goto j
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9
	if g9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm + 46042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bm + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm + 21920
	j2 = m.G12
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, bm+104287, b+32)
	a = m.M
	goto i
a8:
	aP = ak + 2
	goto e
a9:
	aP = ak + 3
	goto e
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cG + 1
ba:
	cH = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	G = m.Env.PyObject_VectorcallMethod(m, hs, b+72, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto af
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if G != 0 {
		goto bb
	}
	gL = cK
	gM = 162
bc:
	ct = 0
	gN = ct
	gO = ct
	aO = gL
	gP = ct
	gQ = gM
bd:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bi == 0 {
		goto v
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gR {
		goto v
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gS
	if gS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
v:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bj == 0 {
		goto w
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gT {
		goto w
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gU
	if gU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
w:
	if aO == 0 {
		goto x
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gV {
		goto x
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gW
	if gW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	gX = m.G1
	Fn8828(m, gX+46008, gQ, gX+1834)
	a = m.M
	U = 0
	V = gN
	W = gO
	X = gP
f:
	if V == 0 {
		goto y
	}
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gY {
		goto y
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gZ
	if gZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if X == 0 {
		goto z
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g0 {
		goto z
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g1
	if g1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if W == 0 {
		Y = U
		goto g
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g2 {
		Y = U
		goto g
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g3
	if g3 != 0 {
		Y = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	Y = U
g:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk == 0 {
		goto A
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g4 {
		goto A
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g5
	if g5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bl == 0 {
		aQ = Y
		goto k
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g6 {
		aQ = Y
		goto k
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = g7
	if g7 != 0 {
		aQ = Y
		goto k
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aQ = Y
	goto k
ag:
	cA = (2 - l2) & 3
	if cA == 0 {
		bv = l2
		goto be
	}
	bt = l2
	bu = b + 64 + l2<<2
	cB = cA
bf:
	hm = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hm == 0 {
		aP = bt
		goto e
	}
	cC = bt + 1
	cD = cB + -1
	if cD != 0 {
		bt = cC
		bu = bu + 4
		cB = cD
		goto bf
	}
	bv = cC
be:
	if uint32(l2+1) < 3 {
		goto l
	}
	ak = bv
	al = b + 64 + bv<<2
bg:
	hn = *(*int32)(unsafe.Add(a, uint32(al)))
	if hn == 0 {
		aP = ak
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if ho != 0 {
		goto bh
	}
	aP = ak + 1
	goto e
a5:
	hk = m.G1
	hl = Fn8936(m, l3, cv, b+72, b+64, l2, aR, hk+46042)
	a = m.M
	if hl < 0 {
		goto i
	}
	goto ag
ad:
	if l2 != 2 {
		goto a7
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cy {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cy + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cz + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	goto l
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cx {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cx + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	hf = m.G1
	hg = Fn8936(m, l3, cv, b+72, b+64, l2, aR, hf+46042)
	a = m.M
	if hg < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ag
a6:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cw {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cw + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	goto ae
bh:
	hp = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if hp == 0 {
		goto a8
	}
	hq = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if hq == 0 {
		goto a9
	}
	cE = ak + 4
	if cE != 2 {
		ak = cE
		al = al + 16
		goto bg
	}
	goto l
bb:
	ht = m.G9
	if G == ht {
		goto ah
	}
	hu = m.G10
	if G == hu {
		goto ah
	}
	hv = m.G5
	if G != hv {
		goto bm
	}
ah:
	hw = m.G9
	cN = base.B2i32(G == hw)
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto ai
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	if cN != 0 {
		goto aj
	}
	cQ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[166])))
	bw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[167])))
	hy = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hx, bw, hy)
	a = m.M
	if as == 0 {
		goto bo
	}
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cR {
		N = as
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cR + 1
	N = as
ak:
	hC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[168])))
	hD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cV == 0 {
		goto bp
	}
	hE = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, N, cU)
	a = m.M
	t = hE
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto br
	}
	cp = N
	cq = 0
	cr = 162
al:
	cs = 0
	j = cp
	k = cq
	l = cs
	n = cs
	o = cr
	p = cs
a:
	gH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gH {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gI
	if gI != 0 {
		aJ = k
		aK = l
		aL = n
		aM = o
		aN = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aJ = k
	aK = l
	aL = n
	aM = o
	aN = p
m:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bh == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
B:
	gN = aJ
	gO = aK
	aO = aL
	gP = aN
	gQ = aM
	goto bd
bm:
	cL = 0
	cM = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if cL <= cM {
		cN = cM
		goto bn
	}
	cp = G
	cq = cL
	cr = 162
	goto al
am:
	co = 0
	aJ = gF
	aK = co
	aL = co
	aM = gG
	aN = co
	goto m
C:
	gF = 0
	gG = cn
	goto am
an:
	cn = 162
	goto C
ao:
	hX = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[169])))
	hY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if c6 == 0 {
		goto bs
	}
	hZ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, am, c5)
	a = m.M
	u = hZ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	if u != 0 {
		goto bu
	}
	gL = 0
	gM = 164
	goto bc
aj:
	hU = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[170])))
	c4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < c4 {
		Y = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c4 + 1
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[170])))
	Y = hW
	goto g
bo:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto bv
	}
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cS, hA)
	a = m.M
	if hB == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cT = Fn8831(m, bw)
	a = m.M
	if cT == 0 {
		goto an
	}
	N = cT
	goto ak
bp:
	hF = m.Env.PyObject_GetAttr(m, N, cU)
	a = m.M
	t = hF
	goto bq
br:
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto ap
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	hG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[171])))
	hH = m.G5
	if at != hH {
		goto bw
	}
	hI = m.G5
	if t != hI {
		goto n
	}
	av = 1
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto aq
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bz
	if av == bz {
		goto ao
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[172])))
	c3 = m.Env.PySequence_Contains(m, L, hT)
	a = m.M
	if 0 <= c3 {
		goto bx
	}
	gF = bz
	gG = 162
	goto am
n:
	cY = 162
	O = m.Env.PyObject_RichCompare(m, t, at, int32(2))
	a = m.M
	if O == 0 {
		cn = cY
		goto C
	}
	hN = m.G9
	if O == hN {
		goto ar
	}
	hO = m.G10
	if O == hO {
		goto ar
	}
	hP = m.G5
	if O != hP {
		goto by
	}
ar:
	hQ = m.G9
	by = base.B2i32(O == hQ)
bz:
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto as
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	au = 0
	if by < au {
		aJ = au
		aK = au
		aL = au
		aM = cY
		aN = au
		goto m
	}
	av = by
	goto o
bw:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hJ = m.G29
	if bx == hJ {
		goto n
	}
	hK = m.G28
	if bx != hK {
		goto bA
	}
	if t != at {
		goto n
	}
	av = 1
	goto o
bA:
	hL = m.G27
	if bx != hL {
		goto n
	}
	if t == at {
		av = 1
		goto o
	}
	hM = m.Env.PyUnicode_Equal(m, t, at)
	a = m.M
	av = base.B2i32(hM != 0)
	goto o
by:
	hR = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	by = hR
	goto bz
bx:
	if c3 != 1 {
		goto ao
	}
	goto aj
bs:
	h0 = m.Env.PyObject_GetAttr(m, am, c5)
	a = m.M
	u = h0
	goto bt
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h1 = m.G32
	if c7 == h1 {
		goto bB
	}
	h2 = m.G31
	if c7 != h2 {
		goto bC
	}
bB:
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if c8 <= 1073741823 {
		goto bD
	}
	c = u
	aX = 0
	aw = 0
D:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	A = aY
	g = aY
	v = aY
	B = aX
h:
	if aw != 0 {
		goto bE
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = m.G32
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h5 != h6 {
		goto bF
	}
	if dd <= B {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(h7+B<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(bC)))
	if de < 1073741824 {
		dg = de
		bE = bC
		goto at
	}
	aZ = bC
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	an = B + 1
	h = aZ
bG:
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = do
	dp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[166])))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[167])))
	ig = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, ie, bH, ig)
	a = m.M
	if ax == do {
		goto bH
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dq {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dq + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ac = ax
bJ:
	ik = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[173])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	du = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if du == 0 {
		goto bK
	}
	im = m.T0[du].(func(*base.Module, int32, int32) int32)(m, ac, dt)
	a = m.M
	C = im
bL:
	dv = 165
	H = 0
	if C == H {
		bf = H
		bg = dv
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto av
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dx
	if dx != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dy + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	d = m.Env.PyObject_VectorcallMethod(m, ip, b+72, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if dz < 1073741824 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
F:
	if d == 0 {
		bf = H
		bg = dv
		goto q
	}
	if v == 0 {
		goto G
	}
	dD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dD {
		goto G
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dE
	if dE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	iq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[175])))
	ir = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dG == 0 {
		goto bO
	}
	is = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, am, dF)
	a = m.M
	D = is
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	dH = 166
	if D == 0 {
		be = dH
		goto r
	}
	iu = m.G9
	if D == iu {
		goto aw
	}
	iv = m.G10
	if D == iv {
		goto aw
	}
	iw = m.G5
	if D != iw {
		goto bQ
	}
aw:
	ix = m.G9
	dJ = base.B2i32(D == ix)
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dM
	dN = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[166])))
	a0 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[167])))
	iz = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, iy, a0, iz)
	a = m.M
	if dJ == dM {
		goto bS
	}
	if I == 0 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dO + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	ag = I
bV:
	iX = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[173])))
	iY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	er = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if er == 0 {
		goto bW
	}
	iZ = m.T0[er].(func(*base.Module, int32, int32) int32)(m, ag, eq)
	a = m.M
	x = iZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	es = 167
	if x == 0 {
		be = es
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ev {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ev + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	Z = m.Env.PyObject_VectorcallMethod(m, i2, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ew = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ew {
		goto H
	}
	bS = ew + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	if bS != 0 {
		ey = bS
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex
bZ:
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ez
	if ez != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	if Z == eA {
		gE = es
		goto az
	}
	if g == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	eE = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[166])))
	bT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[167])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, bT, i4)
	a = m.M
	if aA == eD {
		goto b0
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		P = aA
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eF + 1
	P = aA
aA:
	i8 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[173])))
	i9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if eJ == 0 {
		goto b1
	}
	ja = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, P, eI)
	a = m.M
	y = ja
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	eK = 168
	if y != 0 {
		goto b3
	}
	j = c
	k = h
	l = Z
	n = P
	o = eK
	p = d
	goto a
aB:
	if 1073741823 < bB {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	dc = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		c = aU
		aX = aV
		aw = aW
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = aU
	aX = aV
	aw = aW
	goto D
bC:
	aT = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aT != 0 {
		goto b4
	}
	cn = 164
	goto C
bD:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	da = 0
	aU = u
	bB = c9
	aV = da
	aW = da
	goto aB
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	db = *(*int32)(unsafe.Add(a, uint32(h3)+112))
	if db == 0 {
		cp = aT
		cq = 0
		cr = 164
		goto al
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(u)))
	aU = aT
	bB = h4
	aV = -1
	aW = db
	goto aB
q:
	j = c
	k = h
	l = g
	n = bf
	o = bg
	p = v
	goto a
r:
	j = c
	k = h
	l = g
	n = H
	o = be
	p = d
	goto a
az:
	j = c
	k = h
	l = g
	n = 0
	o = gE
	p = d
	goto a
J:
	j = c
	k = h
	l = cm
	n = 0
	o = cl
	p = d
	goto a
aC:
	cl = 168
	cm = Z
	goto J
aD:
	j = c
	k = e
	l = f
	n = H
	o = 172
	p = d
	goto a
c:
	j = c
	k = e
	l = f
	n = S
	o = T
	p = d
	goto a
b5:
	gx = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = a1
	if bc == 0 {
		goto K
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto K
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gA {
		goto L
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gB
	if gB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	bd = 176
	aI = 0
	if s == aI {
		S = aI
		T = bd
		goto c
	}
	gC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gC {
		S = aI
		T = bd
		goto c
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gD
	if gD != 0 {
		S = aI
		T = bd
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	S = aI
	T = bd
	goto c
p:
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aE
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	ib = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[170])))
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		dl = bG
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[170])))
	dl = id
b6:
	U = dl
	V = A
	W = g
	X = v
	goto f
bE:
	bF = m.T0[aw].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	if bF != 0 {
		an = B
		h = bF
		goto bG
	}
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto p
	}
	h8 = m.G23
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = Fn8865(m, dh, h9)
	a = m.M
	if ia != 0 {
		goto b7
	}
	j = c
	k = A
	l = g
	n = 0
	o = 164
	p = v
	goto a
at:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dg + 1
	aZ = bE
	goto au
bF:
	if dd <= B {
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+16+B<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < df {
		aZ = bD
		goto au
	}
	dg = df
	bE = bD
	goto at
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bH:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto aF
	}
	ih = m.G16
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, dr, ii)
	a = m.M
	if ij != 0 {
		goto b8
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	bf = ds
	bg = 165
	goto q
aF:
	bI = Fn8831(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	if bI != 0 {
		ac = bI
		goto bJ
	}
	bf = 0
	bg = 165
	goto q
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bK:
	in = m.Env.PyObject_GetAttr(m, ac, dt)
	a = m.M
	C = in
	goto bL
bN:
	bJ = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dB = bJ
ca:
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dC
	if dC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto F
b9:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA
	goto ca
bO:
	it = m.Env.PyObject_GetAttr(m, am, dF)
	a = m.M
	D = it
	goto bP
bQ:
	dI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dI < 0 {
		gE = dH
		goto az
	}
	dJ = dI
	goto bR
M:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eX
	eY = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[166])))
	bX = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[167])))
	jf = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, je, bX, jf)
	a = m.M
	if aC == eX {
		goto cb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		Q = aC
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eZ + 1
	Q = aC
aG:
	jj = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[173])))
	jk = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if e3 == 0 {
		goto cc
	}
	jl = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, Q, e2)
	a = m.M
	q = jl
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	ao = 172
	if q != 0 {
		goto ce
	}
	j = c
	k = e
	l = f
	n = Q
	o = ao
	p = d
	goto a
N:
	e = bV
	f = bW
	goto M
aH:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bV = eV
	bW = eW
	goto N
bS:
	if I == 0 {
		goto cf
	}
	dS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dS + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	ad = I
ch:
	iG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[173])))
	iH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dX == 0 {
		goto ci
	}
	iI = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	E = iI
cj:
	dY = 170
	if E == 0 {
		be = dY
		goto r
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d1 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	ae = m.Env.PyObject_VectorcallMethod(m, iL, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d2 < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
O:
	if ae == 0 {
		be = dY
		goto r
	}
	if g == 0 {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d6 {
		goto P
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d7
	if d7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
P:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d8
	d9 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[166])))
	bN = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[167])))
	iN = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iM, bN, iN)
	a = m.M
	if ay == d8 {
		goto cm
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	af = ay
co:
	iR = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[173])))
	iS = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iS)+72))
	if ee == 0 {
		goto cp
	}
	iT = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, af, ed)
	a = m.M
	w = iT
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	ef = 171
	if w != 0 {
		goto cr
	}
	bP = H
	bQ = ef
aJ:
	j = c
	k = h
	l = ae
	n = bP
	o = bQ
	p = d
	goto a
bT:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	iA = m.G16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, dP, iB)
	a = m.M
	if iC != 0 {
		goto cs
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dQ
	dR = dQ
ct:
	j = c
	k = h
	l = g
	n = dR
	o = 167
	p = d
	goto a
aK:
	bK = Fn8831(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	if bK != 0 {
		ag = bK
		goto bV
	}
	dR = H
	goto ct
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cf:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto aL
	}
	iD = m.G16
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = m.Env.PyErr_GivenExceptionMatches(m, dT, iE)
	a = m.M
	if iF != 0 {
		goto cu
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	dV = dU
cv:
	j = c
	k = h
	l = g
	n = dV
	o = 170
	p = d
	goto a
aL:
	bL = Fn8831(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	if bL != 0 {
		ad = bL
		goto ch
	}
	dV = H
	goto cv
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
ci:
	iJ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	E = iJ
	goto cj
cl:
	bM = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d4 = bM
cx:
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto O
cw:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d3 {
		goto O
	}
	d4 = d3
	goto cx
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eg {
		goto aM
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eh
	if eh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ei + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	az = m.Env.PyObject_VectorcallMethod(m, iW, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto Q
	}
	bR = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		el = bR
		goto cz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto Q
	}
	el = ek
cz:
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = en
	if az == en {
		cl = ef
		cm = ae
		goto J
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		bV = az
		bW = ae
		goto N
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		e = az
		f = ae
		goto M
	}
	eV = az
	eW = ae
	goto aH
cm:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto aN
	}
	iO = m.G16
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_GivenExceptionMatches(m, eb, iP)
	a = m.M
	if iQ != 0 {
		goto cA
	}
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ec
	bP = ec
	bQ = 171
	goto aJ
aN:
	bO = Fn8831(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	if bO != 0 {
		af = bO
		goto co
	}
	bP = H
	bQ = 171
	goto aJ
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cp:
	iU = m.Env.PyObject_GetAttr(m, af, ed)
	a = m.M
	w = iU
	goto cq
bW:
	i0 = m.Env.PyObject_GetAttr(m, ag, eq)
	a = m.M
	x = i0
	goto bX
b0:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto cB
	}
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eG, i6)
	a = m.M
	if i7 == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	eH = Fn8831(m, bT)
	a = m.M
	if eH == 0 {
		goto aC
	}
	P = eH
	goto aA
b1:
	jb = m.Env.PyObject_GetAttr(m, P, eI)
	a = m.M
	y = jb
	goto b2
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eN + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aB = m.Env.PyObject_VectorcallMethod(m, jd, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if eO < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
R:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eS
	if aB == eS {
		cl = eK
		cm = Z
		goto J
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		bV = aB
		bW = Z
		goto N
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eU
	if eU != 0 {
		e = aB
		f = Z
		goto M
	}
	eV = aB
	eW = Z
	goto aH
cD:
	bU = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bU
	if bU == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eQ = bU
cF:
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto R
cE:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP
	goto cF
cb:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cG
	}
	jg = m.G16
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_GivenExceptionMatches(m, e0, jh)
	a = m.M
	if ji == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	e1 = Fn8831(m, bX)
	a = m.M
	if e1 == 0 {
		goto aD
	}
	Q = e1
	goto aG
cc:
	jm = m.Env.PyObject_GetAttr(m, Q, e2)
	a = m.M
	q = jm
	goto cd
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e4 {
		goto aP
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e5
	if e5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	e6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e6 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = e6 + 1
cH:
	ah = m.Env.PyList_New(m, int32(2))
	a = m.M
	if ah == 0 {
		S = H
		T = ao
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(e8))) = f
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		fa = e8
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	jn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fa = jn
cJ:
	*(*int32)(unsafe.Add(a, uint32(fa)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, jp, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto aQ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto aR
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aR:
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	if aa == aD {
		S = aD
		T = ao
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jr = m.G27
	if jq != jr {
		goto cK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fh {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fh + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	ap = e
cM:
	js = m.G5
	if ap != js {
		goto cN
	}
	jt = m.G5
	if aa != jt {
		goto s
	}
	aE = 0
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fl {
		goto aT
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fm
	if fm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fn {
		goto aU
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fo
	if fo != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aE != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	aq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	b3 = jD
cO:
	ai = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ai == 0 {
		goto cP
	}
	jE = m.G5
	if ai != jE {
		goto cQ
	}
cP:
	fp = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if fp != 0 {
		b3 = fp
		goto cO
	}
	b4 = 0
	a1 = b4
	r = b4
	s = b4
cR:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fs
	ft = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[166])))
	b6 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[167])))
	jH = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jG, b6, jH)
	a = m.M
	if aF == fs {
		goto cS
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fu {
		J = aF
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu + 1
	J = aF
aV:
	jL = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[179])))
	jM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(jM)+72))
	if fy == 0 {
		goto cT
	}
	jN = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, J, fx)
	a = m.M
	K = jN
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 0 {
		goto cV
	}
	if 1073741823 < a2 {
		goto aW
	}
	fz = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fz
	if fz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aW:
	jP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jQ = m.G21
	if jP == jQ {
		goto cW
	}
	aG = K
	ar = 0
	fE = -2147483647
	fF = b + 76
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	b7 = Fn8834(m, aG, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b7
	if ar == 0 {
		goto S
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fG {
		goto S
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fH
	if fH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto aX
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ
	if fJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aX:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fK
	if b7 == fK {
		goto d
	}
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	if ab == 0 {
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fL {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fL + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = b7
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = f
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aY
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	fP = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = a1
	if a5 == 0 {
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
T:
	if r == 0 {
		goto U
	}
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	if s == 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fU {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	if fV != 0 {
		U = ab
		V = e
		W = f
		X = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	U = ab
	V = e
	W = f
	X = d
	goto f
cK:
	bY = m.Env.PyObject_Str(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	if bY == 0 {
		S = aD
		T = ao
		goto c
	}
	ap = bY
	goto cM
cZ:
	jC = m.Env.PyUnicode_Equal(m, aa, ap)
	a = m.M
	aE = base.B2i32(jC == 0)
	goto t
s:
	R = m.Env.PyObject_RichCompare(m, aa, ap, int32(3))
	a = m.M
	if R == 0 {
		S = aD
		T = ao
		goto c
	}
	jx = m.G9
	if R == jx {
		goto aZ
	}
	jy = m.G10
	if R == jy {
		goto aZ
	}
	jz = m.G5
	if R != jz {
		goto c0
	}
aZ:
	jA = m.G9
	b0 = base.B2i32(R == jA)
c1:
	fi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fi {
		goto a0
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fj
	if fj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a0:
	fk = 0
	if fk <= b0 {
		aE = b0
		goto t
	}
	S = fk
	T = ao
	goto c
cN:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ju = m.G29
	if bZ == ju {
		goto s
	}
	jv = m.G28
	if bZ != jv {
		goto c2
	}
	if aa != ap {
		goto s
	}
	aE = 0
	goto t
c2:
	jw = m.G27
	if bZ != jw {
		goto s
	}
	if aa != ap {
		goto cZ
	}
	aE = 0
	goto t
c0:
	jB = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	b0 = jB
	goto c1
cQ:
	fq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fq {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq + 1
c3:
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fr {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fr + 1
c4:
	jF = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	a1 = ai
	r = b5
	s = jF
	goto cR
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		goto V
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fX {
		goto V
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fY
	if fY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fZ
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == fZ {
		goto W
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
W:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f2
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == f2 {
		goto X
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f3 {
		goto X
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f4
	if f4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)+88))
	if f5 == b8 {
		i = b8
		goto c5
	}
	jR = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	i = jR
c5:
	jS = m.G63
	aj = *(*int32)(unsafe.Add(a, uint32(jS)))
	jT = m.G68
	if i == aj {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(jT)))
	if i == F {
		goto Y
	}
	jU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto a1
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jW&64 == 0 {
		goto a1
	}
	if aj == 0 {
		goto c6
	}
	aH = 1
	if i == aj {
		z = aH
		goto b
	}
	if i == F {
		z = aH
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if b9 != 0 {
		goto c7
	}
	ca = i
c8:
	if ca == 0 {
		goto c9
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if f6 != aj {
		ca = f6
		goto c8
	}
	z = aH
b:
	a9 = z
Z:
	gf = a9
da:
	if gf == 0 {
		goto b5
	}
Y:
	gg = m.G1
	Fn8828(m, gg+46008, 176, gg+1834)
	a = m.M
	Fn8956(m, aq, b+84, b+88, b+92)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gh {
		goto a2
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gi
	if gi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gj {
		goto a3
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gk
	if gk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a3:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gl
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba == gl {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto aa
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aa:
	gp = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = a1
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	if bb == gq {
		goto ab
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gr {
		goto ab
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gs
	if gs != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ab:
	if r == 0 {
		goto ac
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if s == 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		A = e
		g = f
		v = d
		B = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = e
	g = f
	v = d
	B = an
	goto h
cS:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto db
	}
	jI = m.G16
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_GivenExceptionMatches(m, fv, jJ)
	a = m.M
	if jK == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	fw = Fn8831(m, b6)
	a = m.M
	if fw == 0 {
		goto d
	}
	J = fw
	goto aV
cT:
	jO = m.Env.PyObject_GetAttr(m, J, fx)
	a = m.M
	K = jO
	goto cU
cV:
	if 1073741823 < a2 {
		goto d
	}
	fW = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fW
	if fW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
cW:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fA + 1
dc:
	fB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fB {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = fB + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto a4
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	aG = a4
	ar = a3
	fE = 2
	fF = b + 72
	goto cX
a1:
	j0 = m.Env.PyErr_GivenExceptionMatches(m, i, aj)
	a = m.M
	if j0 != 0 {
		goto Y
	}
	j1 = m.Env.PyErr_GivenExceptionMatches(m, i, F)
	a = m.M
	gf = j1
	goto da
c6:
	ga = 1
	if i == F {
		z = ga
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cf == 0 {
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if 1 <= gb {
		goto df
	}
	a9 = 0
	goto Z
c9:
	jX = m.G18
	if aj == jX {
		z = aH
		goto b
	}
	ce = i
dg:
	if ce == 0 {
		goto dh
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ce)+128))
	if f9 != F {
		ce = f9
		goto dg
	}
	z = aH
	goto b
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if !(1 <= f7) {
		a9 = 0
		goto Z
	}
	cb = b9 + 16
	cc = f7 + -1
di:
	f8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = base.B2i32(f8 == aj) | base.B2i32(f8 == F)
	if cd != 0 {
		z = cd
		goto b
	}
	if cc != 0 {
		cb = cb + 4
		cc = cc + -1
		goto di
	}
	z = cd
	goto b
dh:
	jY = m.G18
	a9 = base.B2i32(F == jY)
	goto Z
de:
	ci = i
dj:
	if ci == 0 {
		goto dk
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if ge != F {
		ci = ge
		goto dj
	}
	z = ga
	goto b
df:
	cg = cf + 16
	ch = gb + -1
dl:
	gc = *(*int32)(unsafe.Add(a, uint32(cg)))
	gd = base.B2i32(gc == F)
	if gc == F {
		z = gd
		goto b
	}
	if ch != 0 {
		cg = cg + 4
		ch = ch + -1
		goto dl
	}
	z = gd
	goto b
dk:
	jZ = m.G18
	z = base.B2i32(F == jZ)
	goto b
}
func Fn10426(m *base.Module, l0 int32) int32 {
	a := m.M
	var nJ, b, nK, eE, nL, nM, nN, eF, eG, c4, dp, eH, eI, eJ, eK, eL int32
	var eM, dq, nO, nP, nQ, nR, dr, eN, ds, eO, nS, eP, dt, nT, eQ, nU int32
	var eR, eS, eT, eU, eV, eW, eX, du, ab, ck, eY, eZ, dv, nV, nW, bF int32
	var c5, aY, nX, nY, e0, e1, nZ, e2, e3, dw, cl, n0, n1, dx, c6, dy int32
	var dz, c7, c8, dA, dB, c9, dC, n2, n3, e4, e5, da, n4, db, e6, e7 int32
	var n5, e8, e9, dD, dc, fa, n6, fb, fc, dE, dF, fd, fe, ff, fg, fh int32
	var dG, dH, dI, n7, n8, n9, fi, oa, fj, ob, fk, oc, fl, cm, fm, fn int32
	var fo, fp, od, oe, dJ, of, og, oh, fq, fr, fs, oi, oj, ok, ol, om int32
	var dK, on, oo, op, oq, dL, or, os, ft, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, bG, cn, oD, oE, bH, fu, oF, oG, oH, fv, fw, co, oI int32
	var oJ, bI, fx, oK, oL, oM, fy, fz, fA, oN, dM, oO, aZ, fB, oP, fC int32
	var bJ, fD, oQ, oR, oS, fE, fF, fG, fH, fI, oT, dN, oU, a0, fJ, oV int32
	var fK, bK, fL, oW, oX, oY, fM, fN, fO, fP, dd, oZ, o0, o1, dO, o2 int32
	var ac, dP, fQ, fR, bL, fS, bM, fT, o3, o4, o5, fU, fV, bN, fW, o6 int32
	var o7, o8, fX, fY, bO, fZ, o9, pa, pb, f0, f1, f2, f3, bP, pc, pd int32
	var pe, pf, pg, dQ, ph, s, cp, f4, f5, f6, f7, ak, f8, bQ, f9, pi int32
	var pj, pk, ga, gb, bR, gc, pl, pm, pn, gd, ge, bS, gf, po, pp, pq int32
	var gg, gh, bT, gi, pr, ps, pt, gj, gk, bU, gl, pu, pv, pw, gm, gn int32
	var gp, gq, de, px, py, pz, dR, pA, ad, dS, gr, gs, bV, gt, bW, gu int32
	var pB, pC, pD, gv, gw, bX, gx, pE, pF, pG, gy, gz, bY, gA, pH, pI int32
	var pJ, gB, gC, gD, gE, dT, pK, pL, gF, pM, a1, gG, pN, gH, bZ, gI int32
	var pO, pP, pQ, gJ, gK, gL, gM, dU, pR, pS, pT, pU, pV, pW, aE, pX int32
	var gN, pY, gO, pZ, p0, a2, gP, gQ, dV, p1, p2, p3, gR, gS, gT, u int32
	var gU, gV, p4, p5, p6, dW, gW, p7, p8, p9, cq, qa, qb, qc, qd, aF int32
	var qe, cr, gX, gY, qf, qg, qh, gZ, g0, g1, g2, qi, qj, qk, dX, g3 int32
	var ql, qm, qn, cs, qo, qp, qq, qr, aG, qs, ct, g4, g5, qt, qu, qv int32
	var g6, g7, g8, qw, qx, b0, qy, b1, g9, ha, qz, a3, hb, hc, qA, qB int32
	var b2, hd, aH, he, hf, hg, hh, qC, qD, aI, qE, hi, qF, hj, qG, qH int32
	var a4, dY, hk, hl, b3, hm, hn, ho, hp, hq, hr, qI, qJ, qK, hs, ht int32
	var ae, hu, dZ, hv, qL, qM, qN, d0, hw, qO, qP, qQ, cu, qR, qS, qT int32
	var qU, aJ, qV, cv, hx, hy, qW, qX, qY, hz, hA, af, hB, d1, hC, qZ int32
	var q0, q1, d2, hD, q2, q3, q4, cw, q5, q6, q7, q8, aK, q9, cx, hE int32
	var hF, ra, rb, rc, hG, hH, z, hI, aL, rd, re, rf, rg, d3, hJ, rh int32
	var ri, rj, I, hK, hL, rk, rl, rm, hM, hN, rn, ro, rp, hO, hP, rq int32
	var rr, rs, d4, hQ, rt, ru, rv, cy, rw, rx, ry, rz, ar, rA, hR, hS int32
	var hT, hU, hV, hW, d5, hX, rB, rC, rD, hY, hZ, rE, rF, b4, rG, rH int32
	var b5, h0, h1, h2, h3, rI, rJ, rK, h4, h5, rL, rM, b6, rN, rO, cz int32
	var b7, h6, h7, h8, h9, b8, ia, ib, ic, df, id, rP, rQ, rR, ie, ig int32
	var rS, rT, b9, ih, A, ii, ij, ik, f, d6, il, im, o, dg, d7, in int32
	var rU, rV, c, d8, io, rW, rX, ip, iq, ir, rY, rZ, cA, a5, is, it int32
	var r0, r1, r2, iu, r3, r4, iv, iw, ix, iy, iz, r5, r6, cB, a6, iA int32
	var iB, r7, r8, r9, iC, sa, sb, iD, iE, iF, iG, iH, sc, sd, cC, a7 int32
	var iI, iJ, se, sf, sg, iK, sh, si, iL, iM, iN, iO, iP, sj, sk, cD int32
	var a8, iQ, iR, sl, sm, sn, iS, so, sp, iT, iU, iV, iW, iX, sq, sr int32
	var cE, a9, iY, iZ, ss, st, su, i0, sv, sw, i1, i2, i3, i4, i5, sx int32
	var sy, cF, ba, i6, i7, sz, sA, sB, i8, sC, sD, i9, ja, jb, jc, jd int32
	var sE, sF, cG, bb, je, jf, sG, sH, sI, jg, sJ, sK, jh, ji, jj, jk int32
	var jl, sL, sM, cH, bc, jm, jn, sN, sO, sP, jo, sQ, sR, jp, jq, jr int32
	var js, as, jt, d9, ju, sS, sT, sU, cI, sV, sW, sX, sY, bd, sZ, cJ int32
	var jv, s0, s1, be, jw, jx, s2, s3, s4, jy, s5, s6, jz, jA, jB, jC int32
	var s7, s8, bf, s9, jD, jE, ta, tb, tc, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, td, te, B, jN, C, ea, jO, jP, X, ca, eb, jQ, tf, tg, t int32
	var jR, th, ti, jS, jT, at, jU, jV, tj, tk, tl, tm, tn, to, jW, tp int32
	var tq, jX, jY, jZ, j0, au, j1, j2, tr, ts, tt, ec, j3, tu, tv, tw int32
	var cK, tx, ty, tz, tA, av, tB, cL, tC, tD, tE, j4, tF, tG, j5, j6 int32
	var j7, j8, tH, tI, bg, tJ, j9, ka, tK, tL, tM, kb, kc, kd, ke, kf int32
	var kg, kh, ki, tN, tO, cb, D, kj, kk, kl, dh, q, ed, km, kn, r int32
	var ko, kp, kq, tP, p, kr, ks, tQ, tR, kt, ku, kv, ee, tS, tT, cM int32
	var bh, kw, kx, tU, tV, tW, ky, tX, tY, kz, kA, kB, kC, aw, ef, kD int32
	var kE, tZ, t0, t1, cN, t2, t3, t4, t5, ax, t6, cO, t7, t8, t9, kF int32
	var ua, ub, kG, kH, kI, kJ, eg, ay, eh, kK, uc, ud, ue, cP, uf, ug int32
	var uh, ui, az, uj, cQ, uk, ul, um, kL, un, uo, kM, kN, kO, kP, up int32
	var uq, bi, ur, kQ, kR, us, ut, uu, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var uv, uw, aM, ux, k0, uy, k1, uz, uA, bj, k2, k3, k4, ei, k5, uB int32
	var uC, uD, k6, k7, uE, uF, aN, uG, uH, aO, uI, k8, uJ, k9, uK, uL int32
	var bk, la, lb, cc, lc, ld, le, lf, di, lg, uM, uN, uO, lh, li, uP int32
	var uQ, cd, lj, E, lk, ll, lm, ag, ln, lo, aP, ej, ek, lp, uR, uS int32
	var al, lq, uT, uU, lr, ls, el, am, lt, lu, uV, uW, uX, lv, lw, uY int32
	var uZ, u0, lx, ly, u1, u2, u3, u4, u5, u6, lz, u7, u8, lA, lB, lC int32
	var lD, u9, va, bl, vb, lE, lF, vc, vd, ve, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, R, em, lO, lP, vf, vg, vh, J, lQ, cR, lR, vi, vj, vk int32
	var lS, lT, vl, vm, vn, lU, lV, vo, vp, vq, en, lW, vr, vs, vt, cS int32
	var vu, vv, vw, vx, aA, vy, lX, lY, lZ, l1, l2, l3, l4, l5, vz, vA int32
	var vB, l6, l7, S, l8, cT, l9, vC, vD, vE, ma, mb, vF, vG, vH, mc int32
	var md, vI, vJ, vK, eo, me, vL, vM, vN, cU, vO, vP, vQ, vR, aQ, vS int32
	var cV, mf, mg, vT, vU, vV, mh, mi, Y, ep, mj, mk, vW, vX, vY, Z int32
	var ml, dj, mm, vZ, v0, v1, mn, mo, v2, v3, v4, eq, mp, v5, v6, v7 int32
	var cW, v8, v9, wa, wb, aB, wc, mq, mr, ms, mt, mu, mv, mw, mx, wd int32
	var we, wf, my, mz, aa, mA, cX, mB, wg, wh, wi, mC, mD, wj, wk, wl int32
	var mE, mF, wm, wn, wo, mG, mH, wp, wq, wr, mI, mJ, ws, wt, wu, mK int32
	var mL, mM, mN, mO, mP, mQ, ce, cf, cg, er, dk, mR, dl, dm, dn, mS int32
	var mT, bm, bn, bo, bp, bq, mU, es, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var et, eu, br, bs, bt, m3, m4, m5, m6, m7, T, U, V, W, ch, ci int32
	var cj, ah, ai, aj, m8, m9, ev, ew, ex, v, w, x, y, ey, aC, aD int32
	var an, ao, ap, aq, na, nb, nc, nd, ne, nf, F, G, H, ng, nh, ni int32
	var nj, nk, K, L, N, O, P, Q, g, h, i, j, k, l, n, nl int32
	var nm, ez, aR, aS, aT, aU, aV, aW, aX, nn, no, cY, cZ, c0, c1, c2 int32
	var c3, bu, bv, bw, bx, by, bz, np, nq, bA, bB, bC, bD, bE, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, wv, ww, wx, eA, eB, nA, nB, nC, nD int32
	var d, e, wy, nE, wz, wA, eC, nF, do, wB, nG, nH, wC, wD, wE, wF int32
	var wG, wH, nI, eD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nS, qe, qs, qV, q9, rA, sZ, s9, tB, tJ, t6, uj, ur, vb, vy, vS
	_ = wc
	nJ = m.G0
	b = nJ - 256
	m.G0 = b
	nK = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[180])))
	if eE == 0 {
		goto b5
	}
	if eE != l0 {
		goto b6
	}
	eD = 0
M:
	m.G0 = b + 256
	return eD
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
b7:
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[180]))) = l0
	c4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[181]))) = c4
	dp = 0
	if c4 != 0 {
		goto b8
	}
	d = dp
	e = 1
a:
	wy = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[180])))
	if nE == 0 {
		goto b9
	}
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[181])))
	if d^1|base.B2i32(wA == 0) != 0 {
		do = nE
		goto ca
	}
	eC = m.G1
	Fn10448(m, eC+39365, e, eC+1987)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[180])))
	if nF == 0 {
		goto k
	}
	do = nF
ca:
	wB = m.G1
	*(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[180]))) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nG {
		goto k
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nH
	if nH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
k:
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[180])))
	if wH != 0 {
		goto cb
	}
	nI = -1
cc:
	eD = nI
	goto M
b6:
	nL = m.G1
	nM = m.G6
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	m.Env.PyErr_SetString(m, nN, nL+101640)
	a = m.M
	eD = -1
	goto M
b8:
	eH = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eH + 1
cd:
	eI = m.G1
	eJ = m.Env.PyImport_AddModuleRef(m, eI+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[182]))) = eJ
	if eJ == 0 {
		d = dp
		e = 1
		goto a
	}
	eK = m.G1
	eL = m.Env.PyImport_AddModuleRef(m, eK+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[183]))) = eL
	if eL == 0 {
		d = dp
		e = 1
		goto a
	}
	eM = 0
	dq = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[180])))
	nP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[182])))
	nQ = m.Env.PyObject_SetAttrString(m, nO, dq+84169, nP)
	a = m.M
	if !(eM <= nQ) {
		d = eM
		e = 1
		goto a
	}
	nR = m.G7
	dr = *(*int32)(unsafe.Add(a, uint32(nR)))
	if dr&-65536 == 51314688 {
		goto ce
	}
	eN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dr)>>(uint(eN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ds = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ds + 39370
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds + 46433
	eO = b + 48
	nS = m.Env.PyOS_snprintf(m, eO, int32(200), ds+68343, b+eN)
	a = m.M
	eP = 1
	dt = 0
	nT = m.Env.PyErr_WarnEx(m, dt, eO, eP)
	a = m.M
	if nT < dt {
		d = dt
		e = eP
		goto a
	}
ce:
	eQ = 0
	nU = m.G1
	eR = m.Env.PyTuple_New(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[184]))) = eR
	if eR == 0 {
		d = eQ
		e = 1
		goto a
	}
	eS = 0
	eT = m.G1
	eU = m.Env.PyBytes_FromStringAndSize(m, eT+104833, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[185]))) = eU
	if eU == 0 {
		d = eS
		e = 1
		goto a
	}
	eV = 0
	eW = m.G1
	eX = m.Env.PyUnicode_FromStringAndSize(m, eW+104833, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[186]))) = eX
	if eX == 0 {
		d = eV
		e = 1
		goto a
	}
	du = 0
	ab = m.Env.PyBytes_FromStringAndSize(m, du, int32(9035))
	a = m.M
	if ab == du {
		d = du
		e = 1
		goto a
	}
	ck = ab + 16
	eY = 0
	eZ = eY
	dv = eY
cf:
	nV = m.G1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV+566128+dv))))
	bF = eZ
	c5 = nW | 65280
	aY = dv + 1
cg:
	if c5&1 == 0 {
		goto ch
	}
	nX = m.G1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX+566128+aY))))
	*(*uint8)(unsafe.Add(a, uint32(ck+bF))) = uint8(nY)
	e0 = 1
	c7 = bF + e0
	c8 = aY + e0
ci:
	if 9035 <= uint32(c7) {
		goto cj
	}
	if c5&512 == 0 {
		eZ = c7
		dv = c8
		goto cf
	}
	bF = c7
	c5 = int32(uint32(c5) >> 1)
	aY = c8
	goto cg
cj:
	if c8 != 4311 {
		goto ck
	}
	dA = 0
	dB = dA
	c9 = dA
	dC = dA
cl:
	n2 = m.G1
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(n2+565392+c9))))
	e4 = n3 & 4095
	e5 = 0
	da = m.Env.PyUnicode_DecodeUTF8(m, ck+dB, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	if da == e5 {
		db = da
		goto N
	}
	if uint32(dC) < 27 {
		db = da
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	db = n4
N:
	if db != 0 {
		goto cm
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e6 {
		goto O
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e7
	if e7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	d = 0
	e = 1
	goto a
ch:
	e1 = aY + 2
	nZ = m.G1
	e2 = nZ + 566128 + aY
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	dw = e3 & 255
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if e3 <= -1 {
		goto cn
	}
	dx = e1
	c6 = cl
	dy = dw
P:
	dz = c6 + 3
	if dz == 0 {
		goto co
	}
	base.MemoryCopy(m, ck+bF, ck+(bF-(dy+c6))+-3, dz)
co:
	c7 = dz + bF
	c8 = dx
	goto ci
cn:
	if !(base.I32_extend8_s(cl) < 0) {
		dx = e1
		c6 = cl & 31
		dy = cl<<2&384 + dw
		goto P
	}
	n0 = m.G1
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0+566128+aY+2))))
	dx = aY + 3
	c6 = n1
	dy = cl<<7&16256 + dw
	goto P
Q:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = nC
	e = nD
	goto a
ck:
	wv = m.G1
	ww = m.G6
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	m.Env.PyErr_SetString(m, wx, wv+67512)
	a = m.M
	eA = 1
	eB = 0
	nA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nA {
		d = eB
		e = eA
		goto a
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nB
	if nB != 0 {
		d = eB
		e = eA
		goto a
	}
	nC = eB
	nD = eA
	goto Q
cp:
	dD = e8
	dc = -56
cq:
	fa = m.G1
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(fa+566064+dc+56))))
	fb = n6 & 1023
	fc = m.Env.PyBytes_FromStringAndSize(m, ck+dD, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa+964852+dc+920))) = fc
	if fc != 0 {
		goto cr
	}
	dE = 1
	dF = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		d = dF
		e = dE
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe == 0 {
		nC = dF
		nD = dE
		goto Q
	}
	d = dF
	e = dE
	goto a
cm:
	n5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n5+964852+c9+200))) = db
	e8 = dB + e4
	e9 = dC + 1
	if e9 != 166 {
		dB = e8
		c9 = c9 + 4
		dC = e9
		goto cl
	}
	goto cp
cs:
	fg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fg {
		goto R
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fh
	if fh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	dG = 200
ct:
	dH = 1
	dI = 0
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+964852+dG)))
	n9 = m.Env.PyObject_Hash(m, n8)
	a = m.M
	if n9 == -1 {
		d = dI
		e = dH
		goto a
	}
	fi = dG + 4
	if fi != 920 {
		dG = fi
		goto ct
	}
	oa = m.G1
	fj = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[187]))) = fj
	if fj == 0 {
		d = dI
		e = dH
		goto a
	}
	ob = m.G1
	fk = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[188]))) = fk
	if fk == 0 {
		d = dI
		e = dH
		goto a
	}
	oc = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oc
	fl = 1
	cm = m.Env.PyTuple_Pack(m, fl, b)
	a = m.M
	if cm == 0 {
		goto cu
	}
	fm = m.G1
	fn = Fn10427(m, 0, fm+838880, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[189]))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fo {
		dJ = fn
		goto cv
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fp
	if fp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cw:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[189])))
	dJ = oe
cv:
	if dJ != 0 {
		fq = dJ
		goto S
	}
cu:
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		goto cx
	}
	d = fl
	e = 1
	goto a
cr:
	ff = dc + 4
	if ff != 0 {
		dD = dD + fb
		dc = ff
		goto cq
	}
	goto cs
S:
	fr = m.G1
	fs = Fn10427(m, fq, fr+838968, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[190]))) = fs
	if fs != 0 {
		goto cy
	}
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		goto e
	}
cy:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj != 0 {
		goto e
	}
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok != 0 {
		goto e
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[191])))
	if om == 0 {
		goto cz
	}
	dK = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[180])))
	oo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[192])))
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[193])))
	oq = m.Env.PyObject_SetAttr(m, on, oo, op)
	a = m.M
	if oq < 0 {
		goto e
	}
cz:
	dL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dL == 0 {
		goto e
	}
	or = m.G1
	os = m.Env.PyDict_GetItemString(m, dL, or+39370)
	a = m.M
	if os != 0 {
		goto cA
	}
	ft = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[180])))
	ou = m.Env.PyDict_SetItemString(m, dL, ft+39370, ot)
	a = m.M
	if ou < 0 {
		goto e
	}
cA:
	ov = Fn10428(m)
	a = m.M
	if ov < 0 {
		goto e
	}
	ow = Fn10429(m)
	a = m.M
	if ow < 0 {
		goto e
	}
	ox = Fn10430(m)
	a = m.M
	if ox < 0 {
		goto e
	}
	oy = Fn10431(m)
	a = m.M
	if oy < 0 {
		goto e
	}
	oz = Fn10432(m)
	a = m.M
	if oz < 0 {
		goto e
	}
	oA = Fn10433(m)
	a = m.M
	if oA < 0 {
		goto e
	}
	oB = Fn10434(m)
	a = m.M
	if oB < 0 {
		goto e
	}
	oC = Fn10435(m)
	a = m.M
	if oC < 0 {
		goto e
	}
	bG = 1
	cn = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[194])))
	bH = Fn10436(m, oE, cn, cn, cn, cn)
	a = m.M
	if bH != 0 {
		goto cB
	}
	d = bG
	e = 5
	goto a
cx:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[189])))
	fq = oh
	goto S
e:
	nz = 1
	d = nz
	e = nz
	goto a
cB:
	fu = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[181])))
	oG = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[194])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, bH)
	a = m.M
	if 0 <= oH {
		goto cC
	}
	F = bH
	G = 5
	H = cn
d:
	ng = F
	nh = G
	ni = H
	nj = 0
cD:
	nk = 0
	K = ng
	L = nh
	N = ni
	O = nk
	P = nj
	Q = nk
f:
	g = K
	h = L
	i = N
	j = O
	k = 0
	l = P
	n = Q
b:
	nl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nl {
		goto T
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nm
	if nm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	ez = 0
	if k == ez {
		cY = h
		cZ = ez
		c0 = i
		c1 = j
		c2 = l
		c3 = n
		goto u
	}
	aR = h
	aS = ez
	aT = i
	aU = j
	aV = k
	aW = l
	aX = n
p:
	nn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nn {
		cY = aR
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aW
		c3 = aX
		goto u
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = no
	if no != 0 {
		cY = aR
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aW
		c3 = aX
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	cY = aR
	cZ = aS
	c0 = aT
	c1 = aU
	c2 = aW
	c3 = aX
u:
	if c3 == 0 {
		bA = cY
		bB = cZ
		bC = c0
		bD = c1
		bE = c2
		goto v
	}
	bu = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	bz = c3
r:
	np = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < np {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = by
		goto v
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nq
	if nq != 0 {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bA = bu
	bB = bv
	bC = bw
	bD = bx
	bE = by
v:
	if bD == 0 {
		goto w
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < nr {
		goto w
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ns
	if ns != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bB == 0 {
		goto x
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < nt {
		goto x
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nu
	if nu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	if bE == 0 {
		goto y
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nv {
		goto y
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nw
	if nw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
y:
	if bC == 0 {
		d = bG
		e = bA
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nx {
		d = bG
		e = bA
		goto a
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ny
	if ny != 0 {
		d = bG
		e = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bG
	e = bA
	goto a
cC:
	fv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fw
	if fw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
U:
	co = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[195])))
	bI = Fn10436(m, oJ, co, co, co, co)
	a = m.M
	if bI == 0 {
		d = bG
		e = 6
		goto a
	}
	fx = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[181])))
	oL = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[195])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, bI)
	a = m.M
	if !(0 <= oM) {
		F = bI
		G = 6
		H = co
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	fA = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oN
	dM = 0
	oO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[197])))
	aZ = Fn10436(m, oO, b+48, 1, dM, dM)
	a = m.M
	if aZ == 0 {
		d = 1
		e = 7
		goto a
	}
	fB = 7
	oP = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[196])))
	bJ = Fn10437(m, aZ, fC)
	a = m.M
	if bJ == 0 {
		F = aZ
		G = fB
		H = dM
		goto d
	}
	fD = 0
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[181])))
	oS = m.Env.PyDict_SetItem(m, oR, fC, bJ)
	a = m.M
	if oS < fD {
		T = aZ
		U = fB
		V = bJ
		W = fD
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fE {
		goto W
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fF
	if fF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	fI = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oT
	dN = 0
	oU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[199])))
	a0 = Fn10436(m, oU, b+48, 1, dN, dN)
	a = m.M
	if a0 != 0 {
		goto cE
	}
	d = 1
	e = 8
	goto a
Y:
	nf = 0
	g = na
	h = nb
	i = nc
	j = nf
	k = nd
	l = ne
	n = nf
	goto b
i:
	na = an
	nb = ao
	nc = ap
	nd = aq
	ne = 0
	goto Y
j:
	F = aC
	G = aD
	H = 0
	goto d
c:
	ey = 0
	aR = v
	aS = ey
	aT = ey
	aU = w
	aV = x
	aW = ey
	aX = y
	goto p
z:
	v = 28
	w = ex
	x = u
	y = 0
	goto c
A:
	ew = 0
	K = u
	L = 62
	N = ev
	O = ew
	P = ew
	Q = ew
	goto f
Z:
	v = 94
	w = 0
	x = m8
	y = m9
	goto c
h:
	ng = ah
	nh = ai
	ni = 0
	nj = aj
	goto cD
m:
	v = ch
	w = 0
	x = ci
	y = cj
	goto c
g:
	na = T
	nb = U
	nc = 0
	nd = V
	ne = W
	goto Y
cE:
	fJ = 8
	oV = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[198])))
	bK = Fn10437(m, a0, fK)
	a = m.M
	if bK == 0 {
		F = a0
		G = fJ
		H = dN
		goto d
	}
	fL = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[181])))
	oY = m.Env.PyDict_SetItem(m, oX, fK, bK)
	a = m.M
	if oY < fL {
		T = a0
		U = fJ
		V = bK
		W = fL
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fM {
		goto aa
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fN
	if fN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aa:
	fO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fO {
		goto ab
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fP
	if fP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	dd = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	dO = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[203])))
	ac = Fn10436(m, o2, b+48, 3, dO, dO)
	a = m.M
	if ac == 0 {
		d = 1
		e = 9
		goto a
	}
	dP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[202])))
	fR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[201])))
	bL = 9
	fS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[200])))
	bM = Fn10437(m, ac, fS)
	a = m.M
	if bM == 0 {
		F = ac
		G = bL
		H = dO
		goto d
	}
	fT = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[181])))
	o5 = m.Env.PyDict_SetItem(m, o4, fS, bM)
	a = m.M
	if o5 < fT {
		an = ac
		ao = bL
		ap = fT
		aq = bM
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fU {
		goto ac
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fV
	if fV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ac:
	bN = Fn10437(m, ac, fR)
	a = m.M
	if bN == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fW = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[181])))
	o8 = m.Env.PyDict_SetItem(m, o7, fR, bN)
	a = m.M
	if o8 < fW {
		an = ac
		ao = bL
		ap = fW
		aq = bN
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ad:
	bO = Fn10437(m, ac, fQ)
	a = m.M
	if bO == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fZ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[181])))
	pb = m.Env.PyDict_SetItem(m, pa, fQ, bO)
	a = m.M
	if pb < fZ {
		T = ac
		U = bL
		V = bO
		W = fZ
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < f0 {
		goto ae
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = f1
	if f1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	bP = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	dQ = 0
	ph = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[209])))
	s = Fn10436(m, ph, b+48, 5, dQ, dQ)
	a = m.M
	if s == 0 {
		d = 1
		e = 10
		goto a
	}
	cp = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[208])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[207])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[206])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[205])))
	ak = 10
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[204])))
	bQ = Fn10437(m, s, f8)
	a = m.M
	if bQ == 0 {
		F = s
		G = ak
		H = dQ
		goto d
	}
	f9 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[181])))
	pk = m.Env.PyDict_SetItem(m, pj, f8, bQ)
	a = m.M
	if pk < f9 {
		an = s
		ao = ak
		ap = f9
		aq = bQ
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ga {
		goto ag
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gb
	if gb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ag:
	bR = Fn10437(m, s, f7)
	a = m.M
	if bR == 0 {
		aC = s
		aD = ak
		goto j
	}
	gc = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[181])))
	pn = m.Env.PyDict_SetItem(m, pm, f7, bR)
	a = m.M
	if pn < gc {
		an = s
		ao = ak
		ap = gc
		aq = bR
		goto i
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gd {
		goto ah
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ge
	if ge != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ah:
	bS = Fn10437(m, s, f6)
	a = m.M
	if bS == 0 {
		aC = s
		aD = ak
		goto j
	}
	gf = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[181])))
	pq = m.Env.PyDict_SetItem(m, pp, f6, bS)
	a = m.M
	if pq < gf {
		an = s
		ao = ak
		ap = gf
		aq = bS
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gg {
		goto ai
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh
	if gh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ai:
	bT = Fn10437(m, s, f5)
	a = m.M
	if bT == 0 {
		aC = s
		aD = ak
		goto j
	}
	gi = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[181])))
	pt = m.Env.PyDict_SetItem(m, ps, f5, bT)
	a = m.M
	if pt < gi {
		an = s
		ao = ak
		ap = gi
		aq = bT
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aj:
	bU = Fn10437(m, s, f4)
	a = m.M
	if bU == 0 {
		aC = s
		aD = ak
		goto j
	}
	gl = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[181])))
	pw = m.Env.PyDict_SetItem(m, pv, f4, bU)
	a = m.M
	if pw < gl {
		T = s
		U = ak
		V = bU
		W = gl
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	de = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = px
	py = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pz
	dR = 0
	pA = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[213])))
	ad = Fn10436(m, pA, b+48, 3, dR, dR)
	a = m.M
	if ad == 0 {
		d = 1
		e = 12
		goto a
	}
	dS = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[212])))
	gs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[211])))
	bV = 12
	gt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[210])))
	bW = Fn10437(m, ad, gt)
	a = m.M
	if bW == 0 {
		F = ad
		G = bV
		H = dR
		goto d
	}
	gu = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[181])))
	pD = m.Env.PyDict_SetItem(m, pC, gt, bW)
	a = m.M
	if pD < gu {
		an = ad
		ao = bV
		ap = gu
		aq = bW
		goto i
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
am:
	bX = Fn10437(m, ad, gs)
	a = m.M
	if bX == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gx = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[181])))
	pG = m.Env.PyDict_SetItem(m, pF, gs, bX)
	a = m.M
	if pG < gx {
		an = ad
		ao = bV
		ap = gx
		aq = bX
		goto i
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
an:
	bY = Fn10437(m, ad, gr)
	a = m.M
	if bY == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gA = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[181])))
	pJ = m.Env.PyDict_SetItem(m, pI, gr, bY)
	a = m.M
	if pJ < gA {
		T = ad
		U = bV
		V = bY
		W = gA
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gB {
		goto ao
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gC
	if gC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ao:
	gD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gD {
		goto ap
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gE
	if gE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	dT = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[215])))
	gF = 1
	pM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[216])))
	a1 = Fn10436(m, pL, b+48, gF, pM, gF)
	a = m.M
	if a1 == 0 {
		d = 1
		e = 14
		goto a
	}
	gG = 14
	pN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[214])))
	bZ = Fn10437(m, a1, gH)
	a = m.M
	if bZ == 0 {
		aC = a1
		aD = gG
		goto j
	}
	gI = 0
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[181])))
	pQ = m.Env.PyDict_SetItem(m, pP, gH, bZ)
	a = m.M
	if pQ < gI {
		T = a1
		U = gG
		V = bZ
		W = gI
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gJ {
		goto aq
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gK
	if gK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	gL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gL {
		goto ar
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gM
	if gM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	dU = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[181])))
	pS = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[217])))
	pT = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[218])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if !(0 <= pU) {
		d = 1
		e = 16
		goto a
	}
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[194])))
	aE = Fn10438(m, pW)
	a = m.M
	if aE == 0 {
		d = 1
		e = 26
		goto a
	}
	pX = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[219])))
	pY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(pY)+72))
	if gO == 0 {
		goto cF
	}
	pZ = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, aE, gN)
	a = m.M
	a2 = pZ
cG:
	if a2 != 0 {
		goto cH
	}
	F = aE
	G = 26
	H = 0
	goto d
cF:
	p0 = m.Env.PyObject_GetAttr(m, aE, gN)
	a = m.M
	a2 = p0
	goto cG
cH:
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto as
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	dV = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[220])))
	p3 = m.Env.PyObject_RichCompare(m, a2, p2, int32(5))
	a = m.M
	gR = Fn10439(m, p3)
	a = m.M
	if !(dV <= gR) {
		v = 26
		w = 0
		x = a2
		y = dV
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
at:
	u = m.Env.PyDict_New(m)
	a = m.M
	if gR == 0 {
		goto cI
	}
	if u != 0 {
		goto cJ
	}
	d = 1
	e = 28
	goto a
q:
	qw = m.G35
	qx = m.G28
	b0 = m.Env.PyNumber_Or(m, qx, qw)
	a = m.M
	if b0 != 0 {
		goto cK
	}
	d = 1
	e = 94
	goto a
au:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	goto q
cI:
	if u != 0 {
		goto cL
	}
	d = 1
	e = 62
	goto a
cJ:
	gU = 0
	gV = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[221])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[204])))
	p6 = m.Env.PyDict_SetItem(m, u, p4, p5)
	a = m.M
	if p6 < gU {
		ex = gU
		goto z
	}
	dW = 0
	gW = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[222])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[223])))
	p9 = m.Env.PyDict_SetItem(m, u, p7, p8)
	a = m.M
	if p9 < dW {
		ex = dW
		goto z
	}
	cq = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[224])))
	qb = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[225])))
	qc = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[181])))
	qd = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[226])))
	aF = Fn10440(m, cq+838688, qa, qb, qc, qd)
	a = m.M
	if aF == 0 {
		ex = dW
		goto z
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = u
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cr + 1
	if cr == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	gX = 0
	gY = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[181])))
	qg = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[224])))
	qh = m.Env.PyDict_SetItem(m, qf, qg, aF)
	a = m.M
	if !(gX <= qh) {
		F = aF
		G = 28
		H = gX
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gZ {
		goto q
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g0
	if g0 == 0 {
		g8 = aF
		goto au
	}
	goto q
cL:
	g1 = 0
	g2 = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[221])))
	qj = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[204])))
	qk = m.Env.PyDict_SetItem(m, u, qi, qj)
	a = m.M
	if qk < g1 {
		ev = g1
		goto A
	}
	dX = 0
	g3 = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[222])))
	qm = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[223])))
	qn = m.Env.PyDict_SetItem(m, u, ql, qm)
	a = m.M
	if qn < dX {
		ev = dX
		goto A
	}
	cs = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[224])))
	qp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[225])))
	qq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[181])))
	qr = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[227])))
	aG = Fn10440(m, cs+838704, qo, qp, qq, qr)
	a = m.M
	if aG == 0 {
		ev = dX
		goto A
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = u
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ct + 1
	if ct == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	g4 = 0
	g5 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[181])))
	qu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[224])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, aG)
	a = m.M
	if !(g4 <= qv) {
		v = 62
		w = g4
		x = aG
		y = 0
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto q
	}
	g8 = aG
	goto au
cK:
	qy = m.G27
	b1 = m.Env.PyNumber_Or(m, b0, qy)
	a = m.M
	if b1 == 0 {
		m8 = b0
		m9 = dV
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
av:
	qz = m.G47
	a3 = m.Env.PyNumber_Or(m, b1, qz)
	a = m.M
	if a3 == 0 {
		F = b1
		G = 94
		H = 0
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hb {
		goto aw
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hc
	if hc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aw:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[200])))
	b2 = Fn10438(m, qB)
	a = m.M
	if b2 == 0 {
		hd = 0
		v = 94
		w = hd
		x = a3
		y = hd
		goto c
	}
	aH = Fn10441(m, a3, b2)
	a = m.M
	if aH == 0 {
		an = b2
		ao = 94
		ap = 0
		aq = a3
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < he {
		goto ax
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hf
	if hf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ax:
	hg = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hg {
		goto ay
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hh
	if hh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ay:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[214])))
	aI = Fn10438(m, qD)
	a = m.M
	if aI != 0 {
		goto cM
	}
	br = 94
	bs = 0
	bt = aH
n:
	m3 = br
	m4 = bs
	m5 = 0
	m6 = bt
cN:
	m7 = 0
	bu = m3
	bv = m7
	bw = m4
	bx = m7
	by = m5
	bz = m6
	goto r
cM:
	qE = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[228])))
	qF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if hj == 0 {
		goto cO
	}
	qG = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, aI, hi)
	a = m.M
	a4 = qG
cP:
	if a4 != 0 {
		goto cQ
	}
	dY = 0
	K = aI
	L = 94
	N = dY
	O = dY
	P = dY
	Q = aH
	goto f
cO:
	qH = m.Env.PyObject_GetAttr(m, aI, hi)
	a = m.M
	a4 = qH
	goto cP
cQ:
	hk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hk {
		goto az
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hl
	if hl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	b3 = Fn10441(m, aH, a4)
	a = m.M
	if b3 == 0 {
		m8 = a4
		m9 = aH
		goto Z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hm {
		goto aA
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hn
	if hn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	hq = 0
	hr = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[181])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[229])))
	qK = m.Env.PyDict_SetItem(m, qI, qJ, b3)
	a = m.M
	if !(hq <= qK) {
		F = b3
		G = 94
		H = hq
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hs {
		goto aC
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ht
	if ht != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aC:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = 1
		e = 97
		goto a
	}
	hu = 0
	dZ = 97
	hv = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[230])))
	qM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[204])))
	qN = m.Env.PyDict_SetItem(m, ae, qL, qM)
	a = m.M
	if qN < hu {
		ah = ae
		ai = dZ
		aj = hu
		goto h
	}
	d0 = 0
	hw = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[222])))
	qP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[231])))
	qQ = m.Env.PyDict_SetItem(m, ae, qO, qP)
	a = m.M
	if qQ < d0 {
		ah = ae
		ai = dZ
		aj = d0
		goto h
	}
	cu = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[232])))
	qS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[225])))
	qT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[181])))
	qU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[233])))
	aJ = Fn10440(m, cu+838720, qR, qS, qT, qU)
	a = m.M
	if aJ == 0 {
		ah = ae
		ai = dZ
		aj = d0
		goto h
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ae
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	if cv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	hx = 0
	hy = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[181])))
	qX = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[232])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, aJ)
	a = m.M
	if !(hx <= qY) {
		v = 97
		w = 0
		x = aJ
		y = hx
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = 1
		e = 103
		goto a
	}
	hB = 0
	d1 = 103
	hC = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[234])))
	q0 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[204])))
	q1 = m.Env.PyDict_SetItem(m, af, qZ, q0)
	a = m.M
	if q1 < hB {
		ch = d1
		ci = af
		cj = hB
		goto m
	}
	d2 = 0
	hD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[222])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[204])))
	q4 = m.Env.PyDict_SetItem(m, af, q2, q3)
	a = m.M
	if q4 < d2 {
		ch = d1
		ci = af
		cj = d2
		goto m
	}
	cw = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[235])))
	q6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[225])))
	q7 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[181])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[236])))
	aK = Fn10440(m, cw+838736, q5, q6, q7, q8)
	a = m.M
	if aK == 0 {
		ch = d1
		ci = af
		cj = d2
		goto m
	}
	q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = af
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx + 1
	if cx == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	hE = 0
	hF = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[181])))
	rb = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[235])))
	rc = m.Env.PyDict_SetItem(m, ra, rb, aK)
	a = m.M
	if !(hE <= rc) {
		F = aK
		G = 103
		H = hE
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto aE
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		d = 1
		e = 108
		goto a
	}
	hI = 0
	aL = 108
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[237])))
	rf = m.G10
	rg = m.Env.PyDict_SetItem(m, z, re, rf)
	a = m.M
	if rg < hI {
		ah = z
		ai = aL
		aj = hI
		goto h
	}
	d3 = 0
	hJ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[238])))
	ri = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[239])))
	rj = m.Env.PyDict_SetItem(m, z, rh, ri)
	a = m.M
	if rj < d3 {
		ah = z
		ai = aL
		aj = d3
		goto h
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ah = z
		ai = aL
		aj = d3
		goto h
	}
	hK = 0
	hL = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[240])))
	rl = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[204])))
	rm = m.Env.PyDict_SetItem(m, I, rk, rl)
	a = m.M
	if rm < hK {
		T = z
		U = aL
		V = I
		W = hK
		goto g
	}
	hM = 0
	hN = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[237])))
	ro = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[223])))
	rp = m.Env.PyDict_SetItem(m, I, rn, ro)
	a = m.M
	if rp < hM {
		T = z
		U = aL
		V = I
		W = hM
		goto g
	}
	hO = 0
	hP = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[238])))
	rr = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[241])))
	rs = m.Env.PyDict_SetItem(m, I, rq, rr)
	a = m.M
	if rs < hO {
		T = z
		U = aL
		V = I
		W = hO
		goto g
	}
	d4 = 0
	hQ = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[222])))
	ru = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[242])))
	rv = m.Env.PyDict_SetItem(m, I, rt, ru)
	a = m.M
	if rv < d4 {
		T = z
		U = aL
		V = I
		W = d4
		goto g
	}
	cy = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[243])))
	rx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[225])))
	ry = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[181])))
	rz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[244])))
	ar = Fn10440(m, cy+838752, rw, rx, ry, rz)
	a = m.M
	if ar == 0 {
		T = z
		U = aL
		V = I
		W = d4
		goto g
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = z
	hR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hR + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = I
	hS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hS + 1
cS:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		goto aF
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	hV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hV {
		goto aG
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hW
	if hW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	d5 = 0
	hX = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[181])))
	rC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[243])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, ar)
	a = m.M
	if !(d5 <= rD) {
		br = 108
		bs = d5
		bt = ar
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hY {
		goto aH
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hZ
	if hZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[205])))
	b4 = Fn10438(m, rF)
	a = m.M
	if b4 == 0 {
		d = 1
		e = 232
		goto a
	}
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[245])))
	b5 = Fn10442(m, b4, rH)
	a = m.M
	if b5 == 0 {
		br = 232
		bs = d5
		bt = b4
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h0 {
		goto aI
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h1
	if h1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aI:
	h2 = 0
	h3 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[181])))
	rJ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[246])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, b5)
	a = m.M
	if !(h2 <= rK) {
		v = 232
		w = 0
		x = b5
		y = h2
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h4 {
		goto aJ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h5
	if h5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aJ:
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[211])))
	b6 = Fn10438(m, rM)
	a = m.M
	if b6 == 0 {
		goto aK
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[246])))
	cz = Fn10438(m, rO)
	a = m.M
	if cz != 0 {
		goto cT
	}
	F = b6
	G = 235
	H = 0
	goto d
aK:
	d = 1
	e = 235
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	b7 = Fn10443(m, b6, b+52, -2147483647)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aL:
	h8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h8 {
		goto aM
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h9
	if h9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aM:
	if b7 == 0 {
		goto aK
	}
	b8 = m.Env.PySet_New(m, b7)
	a = m.M
	if b8 == 0 {
		ia = 0
		v = 235
		w = ia
		x = b7
		y = ia
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aN:
	df = 0
	id = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[181])))
	rQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[247])))
	rR = m.Env.PyDict_SetItem(m, rP, rQ, b8)
	a = m.M
	if !(df <= rR) {
		F = b8
		G = 235
		H = df
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aO:
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[201])))
	b9 = Fn10438(m, rT)
	a = m.M
	if b9 == 0 {
		d = 1
		e = 240
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ih = 240
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		F = b9
		G = ih
		H = df
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ik {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ik + 1
cU:
	f = Fn10444(m, A)
	a = m.M
	if f == 0 {
		d6 = 0
		g = A
		h = ih
		i = df
		j = d6
		k = A
		l = d6
		n = d6
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < il {
		goto aQ
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = im
	if im != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aQ:
	o = Fn10445(m, f)
	a = m.M
	if o == 0 {
		v = 240
		w = f
		x = A
		y = 0
		goto c
	}
	dg = 240
	d7 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[248])))
	rU = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[225])))
	rV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[249])))
	c = Fn10446(m, o, f, in, in, rU, rV)
	a = m.M
	if c == 0 {
		d8 = 0
		g = o
		h = dg
		i = d8
		j = f
		k = A
		l = d8
		n = d8
		goto b
	}
	if f == A {
		goto cV
	}
	io = 0
	rW = m.G1
	rX = m.Env.PyDict_SetItemString(m, c, rW+84701, A)
	a = m.M
	if !(io <= rX) {
		g = o
		h = dg
		i = 0
		j = f
		k = A
		l = io
		n = c
		goto b
	}
cV:
	ip = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	ir = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[202])))
	cA = Fn10438(m, rZ)
	a = m.M
	if cA == ir {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a5 = Fn10443(m, cA, b+52, -2147483648)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < is {
		goto aT
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = it
	if it != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aT:
	if a5 == 0 {
		goto aS
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r1 = m.G11
	r2 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[250])))
	if r0 != r1 {
		goto cW
	}
	r3 = m.Env.PyDict_SetItem(m, c, iu, a5)
	a = m.M
	iv = r3
cX:
	iw = 0
	if iw <= iv {
		goto cY
	}
	g = o
	h = 249
	i = 0
	j = f
	k = a5
	l = iw
	n = c
	goto b
aS:
	K = o
	L = 249
	N = 0
	O = f
	P = ir
	Q = c
	goto f
cW:
	r4 = m.Env.PyObject_SetItem(m, c, iu, a5)
	a = m.M
	iv = r4
	goto cX
cY:
	ix = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ix {
		goto aU
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iy
	if iy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aU:
	iz = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[202])))
	cB = Fn10438(m, r6)
	a = m.M
	if cB == iz {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a6 = Fn10443(m, cB, b+52, -2147483648)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iA {
		goto aW
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iB
	if iB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aW:
	if a6 == 0 {
		goto aV
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r8 = m.G11
	r9 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[251])))
	if r7 != r8 {
		goto cZ
	}
	sa = m.Env.PyDict_SetItem(m, c, iC, a6)
	a = m.M
	iD = sa
c0:
	iE = 0
	if iE <= iD {
		goto c1
	}
	g = o
	h = 260
	i = 0
	j = f
	k = a6
	l = iE
	n = c
	goto b
aV:
	K = o
	L = 260
	N = 0
	O = f
	P = iz
	Q = c
	goto f
cZ:
	sb = m.Env.PyObject_SetItem(m, c, iC, a6)
	a = m.M
	iD = sb
	goto c0
c1:
	iF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iF {
		goto aX
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iG
	if iG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aX:
	iH = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[202])))
	cC = Fn10438(m, sd)
	a = m.M
	if cC == iH {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a7 = Fn10443(m, cC, b+52, -2147483648)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iI {
		goto aZ
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iJ
	if iJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aZ:
	if a7 == 0 {
		goto aY
	}
	se = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sf = m.G11
	sg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[252])))
	if se != sf {
		goto c2
	}
	sh = m.Env.PyDict_SetItem(m, c, iK, a7)
	a = m.M
	iL = sh
c3:
	iM = 0
	if iM <= iL {
		goto c4
	}
	g = o
	h = 272
	i = 0
	j = f
	k = a7
	l = iM
	n = c
	goto b
aY:
	K = o
	L = 272
	N = 0
	O = f
	P = iH
	Q = c
	goto f
c2:
	si = m.Env.PyObject_SetItem(m, c, iK, a7)
	a = m.M
	iL = si
	goto c3
c4:
	iN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iN {
		goto a0
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iO
	if iO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a0:
	iP = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[202])))
	cD = Fn10438(m, sk)
	a = m.M
	if cD == iP {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a8 = Fn10443(m, cD, b+52, -2147483648)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iQ {
		goto a2
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iR
	if iR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a2:
	if a8 == 0 {
		goto a1
	}
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sm = m.G11
	sn = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[253])))
	if sl != sm {
		goto c5
	}
	so = m.Env.PyDict_SetItem(m, c, iS, a8)
	a = m.M
	iT = so
c6:
	iU = 0
	if iU <= iT {
		goto c7
	}
	g = o
	h = 285
	i = 0
	j = f
	k = a8
	l = iU
	n = c
	goto b
a1:
	K = o
	L = 285
	N = 0
	O = f
	P = iP
	Q = c
	goto f
c5:
	sp = m.Env.PyObject_SetItem(m, c, iS, a8)
	a = m.M
	iT = sp
	goto c6
c7:
	iV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iV {
		goto a3
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iW
	if iW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a3:
	iX = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[202])))
	cE = Fn10438(m, sr)
	a = m.M
	if cE == iX {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a9 = Fn10443(m, cE, b+52, -2147483648)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iY {
		goto a5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iZ
	if iZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a5:
	if a9 == 0 {
		goto a4
	}
	ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	st = m.G11
	su = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[254])))
	if ss != st {
		goto c8
	}
	sv = m.Env.PyDict_SetItem(m, c, i0, a9)
	a = m.M
	i1 = sv
c9:
	i2 = 0
	if i2 <= i1 {
		goto da
	}
	g = o
	h = 298
	i = 0
	j = f
	k = a9
	l = i2
	n = c
	goto b
a4:
	K = o
	L = 298
	N = 0
	O = f
	P = iX
	Q = c
	goto f
c8:
	sw = m.Env.PyObject_SetItem(m, c, i0, a9)
	a = m.M
	i1 = sw
	goto c9
da:
	i3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i3 {
		goto a6
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i4
	if i4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a6:
	i5 = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[202])))
	cF = Fn10438(m, sy)
	a = m.M
	if cF == i5 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ba = Fn10443(m, cF, b+52, -2147483648)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i6 {
		goto a8
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i7
	if i7 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a8:
	if ba == 0 {
		goto a7
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sA = m.G11
	sB = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[255])))
	if sz != sA {
		goto db
	}
	sC = m.Env.PyDict_SetItem(m, c, i8, ba)
	a = m.M
	i9 = sC
dc:
	ja = 0
	if ja <= i9 {
		goto dd
	}
	g = o
	h = 310
	i = 0
	j = f
	k = ba
	l = ja
	n = c
	goto b
a7:
	K = o
	L = 310
	N = 0
	O = f
	P = i5
	Q = c
	goto f
db:
	sD = m.Env.PyObject_SetItem(m, c, i8, ba)
	a = m.M
	i9 = sD
	goto dc
dd:
	jb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jb {
		goto a9
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jc
	if jc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a9:
	jd = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[202])))
	cG = Fn10438(m, sF)
	a = m.M
	if cG == jd {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bb = Fn10443(m, cG, b+52, -2147483648)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < je {
		goto bb
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jf
	if jf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bb:
	if bb == 0 {
		goto ba
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G11
	sI = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[256])))
	if sG != sH {
		goto de
	}
	sJ = m.Env.PyDict_SetItem(m, c, jg, bb)
	a = m.M
	jh = sJ
df:
	ji = 0
	if ji <= jh {
		goto dg
	}
	g = o
	h = 321
	i = 0
	j = f
	k = bb
	l = ji
	n = c
	goto b
ba:
	K = o
	L = 321
	N = 0
	O = f
	P = jd
	Q = c
	goto f
de:
	sK = m.Env.PyObject_SetItem(m, c, jg, bb)
	a = m.M
	jh = sK
	goto df
dg:
	jj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jj {
		goto bc
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jk
	if jk != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bc:
	jl = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[202])))
	cH = Fn10438(m, sM)
	a = m.M
	if cH == jl {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bc = Fn10443(m, cH, b+52, -2147483648)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jm {
		goto be
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jn
	if jn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
be:
	if bc == 0 {
		goto bd
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sO = m.G11
	sP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[257])))
	if sN != sO {
		goto dh
	}
	sQ = m.Env.PyDict_SetItem(m, c, jo, bc)
	a = m.M
	jp = sQ
di:
	jq = 0
	if jq <= jp {
		goto dj
	}
	g = o
	h = 327
	i = 0
	j = f
	k = bc
	l = jq
	n = c
	goto b
bd:
	K = o
	L = 327
	N = 0
	O = f
	P = jl
	Q = c
	goto f
dh:
	sR = m.Env.PyObject_SetItem(m, c, jo, bc)
	a = m.M
	jp = sR
	goto di
dj:
	jr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jr {
		goto bf
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = js
	if js != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bf:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		jt = 0
		K = o
		L = 333
		N = jt
		O = f
		P = jt
		Q = c
		goto f
	}
	d9 = 0
	ju = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[222])))
	sT = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[258])))
	sU = m.Env.PyDict_SetItem(m, as, sS, sT)
	a = m.M
	if sU < d9 {
		et = d9
		eu = as
		goto F
	}
	cI = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[259])))
	sW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[225])))
	sX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[181])))
	sY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[260])))
	bd = Fn10440(m, cI+838768, sV, sW, sX, sY)
	a = m.M
	if bd == 0 {
		et = d9
		eu = as
		goto F
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = as
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	if cJ == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jv
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn10443(m, s1, b+52, -2147483647)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jw {
		goto bg
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jx
	if jx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	if be != 0 {
		goto dk
	}
	K = o
	L = 333
	N = 0
	O = f
	P = jv
	Q = c
	goto f
F:
	g = o
	h = 333
	i = 0
	j = f
	k = et
	l = eu
	n = c
	goto b
dk:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s3 = m.G11
	s4 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[262])))
	if s2 != s3 {
		goto dl
	}
	s5 = m.Env.PyDict_SetItem(m, c, jy, be)
	a = m.M
	jz = s5
dm:
	jA = 0
	if jz < jA {
		et = be
		eu = jA
		goto F
	}
	jB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jB {
		goto bh
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jC
	if jC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[248])))
	bf = Fn10447(m, o, s8, f, c)
	a = m.M
	if bf == 0 {
		mY = o
		mZ = dg
		m0 = f
		m1 = c
		goto bi
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	jD = 0
	jE = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[181])))
	tb = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[248])))
	tc = m.Env.PyDict_SetItem(m, ta, tb, bf)
	a = m.M
	if jD <= tc {
		goto dn
	}
	g = o
	h = dg
	i = 0
	j = f
	k = bf
	l = jD
	n = c
	goto b
dl:
	s6 = m.Env.PyObject_SetItem(m, c, jy, be)
	a = m.M
	jz = s6
	goto dm
bi:
	m2 = 0
	K = mY
	L = mZ
	N = m2
	O = m0
	P = m2
	Q = m1
	goto f
dn:
	jF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jF {
		goto bj
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jG
	if jG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto bk
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	jJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jJ {
		goto bl
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jK
	if jK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	jL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jL {
		goto bm
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jM
	if jM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bm:
	td = m.G16
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = te
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		d = 1
		e = 353
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jN {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jN + 1
do:
	C = Fn10444(m, B)
	a = m.M
	if C == 0 {
		ea = 0
		K = B
		L = 353
		N = ea
		O = B
		P = ea
		Q = ea
		goto f
	}
	jO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jO {
		goto bn
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jP
	if jP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	X = Fn10445(m, C)
	a = m.M
	if X != 0 {
		goto dp
	}
	mK = 353
	mL = 0
	mM = B
	mN = C
dq:
	mO = 0
	bu = mK
	bv = mO
	bw = mL
	bx = mM
	by = mO
	bz = mN
	goto r
bo:
	mX = 0
	g = X
	h = mV
	i = mW
	j = mX
	k = t
	l = mX
	n = C
	goto b
bp:
	mV = ca
	mW = 0
	goto bo
H:
	g = X
	h = 359
	i = 0
	j = au
	k = t
	l = es
	n = C
	goto b
l:
	mU = 0
	aR = bm
	aS = mU
	aT = bn
	aU = bo
	aV = bp
	aW = mU
	aX = bq
	goto p
bq:
	v = 376
	w = 0
	x = mS
	y = mT
	goto c
s:
	g = al
	h = dl
	i = dm
	j = 0
	k = aP
	l = dn
	n = ag
	goto b
br:
	mR = 0
	dl = el
	dm = mR
	dn = mR
	goto s
t:
	dl = el
	dm = am
	dn = dk
	goto s
o:
	er = 0
	bu = ce
	bv = cf
	bw = er
	bx = er
	by = er
	bz = cg
	goto r
dr:
	mP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mP {
		goto k
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mQ
	if mQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto k
dp:
	ca = 353
	eb = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[263])))
	tf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[225])))
	tg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[264])))
	t = Fn10446(m, X, C, jQ, jQ, tf, tg)
	a = m.M
	if t == 0 {
		mY = X
		mZ = ca
		m0 = B
		m1 = C
		goto bi
	}
	if C == B {
		goto ds
	}
	jR = 0
	th = m.G1
	ti = m.Env.PyDict_SetItemString(m, t, th+84701, B)
	a = m.M
	if !(jR <= ti) {
		g = X
		h = ca
		i = 0
		j = B
		k = t
		l = jR
		n = C
		goto b
	}
ds:
	jS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jS {
		goto bs
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jT
	if jT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bs:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		goto bp
	}
	jU = 0
	jV = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[265])))
	tk = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[246])))
	tl = m.Env.PyDict_SetItem(m, at, tj, tk)
	a = m.M
	if !(jU <= tl) {
		g = X
		h = ca
		i = 0
		j = at
		k = t
		l = jU
		n = C
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tn = m.G11
	to = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[266])))
	if tm != tn {
		goto dt
	}
	tp = m.Env.PyDict_SetItem(m, t, jW, at)
	a = m.M
	jX = tp
du:
	jY = 0
	if jY <= jX {
		goto dv
	}
	g = X
	h = ca
	i = 0
	j = at
	k = t
	l = jY
	n = C
	goto b
dt:
	tq = m.Env.PyObject_SetItem(m, t, jW, at)
	a = m.M
	jX = tq
	goto du
dv:
	jZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jZ {
		goto bt
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j0
	if j0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		mV = 359
		mW = 0
		goto bo
	}
	j1 = 0
	j2 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[265])))
	ts = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[246])))
	tt = m.Env.PyDict_SetItem(m, au, tr, ts)
	a = m.M
	if tt < j1 {
		es = j1
		goto H
	}
	ec = 0
	j3 = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[222])))
	tv = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[231])))
	tw = m.Env.PyDict_SetItem(m, au, tu, tv)
	a = m.M
	if tw < ec {
		es = ec
		goto H
	}
	cK = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[267])))
	ty = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[225])))
	tz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[181])))
	tA = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[268])))
	av = Fn10440(m, cK+838784, tx, ty, tz, tA)
	a = m.M
	if av == 0 {
		es = ec
		goto H
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = au
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	if cL == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	tC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tD = m.G11
	tE = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[269])))
	if tC != tD {
		goto dw
	}
	tF = m.Env.PyDict_SetItem(m, t, j4, av)
	a = m.M
	j5 = tF
dx:
	j6 = 0
	if j6 <= j5 {
		goto dy
	}
	g = X
	h = 359
	i = av
	j = 0
	k = t
	l = j6
	n = C
	goto b
dw:
	tG = m.Env.PyObject_SetItem(m, t, j4, av)
	a = m.M
	j5 = tG
	goto dx
dy:
	j7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j7 {
		goto bu
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j8
	if j8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bu:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[263])))
	bg = Fn10447(m, X, tI, C, t)
	a = m.M
	if bg == 0 {
		goto bp
	}
	tJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	j9 = 0
	ka = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[181])))
	tL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[263])))
	tM = m.Env.PyDict_SetItem(m, tK, tL, bg)
	a = m.M
	if !(j9 <= tM) {
		g = X
		h = ca
		i = bg
		j = 0
		k = t
		l = j9
		n = C
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kb {
		goto bv
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kc
	if kc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bv:
	kd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kd {
		goto bw
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ke
	if ke != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bw:
	kf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kf {
		goto bx
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kg
	if kg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bx:
	kh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kh {
		goto by
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ki
	if ki != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
by:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[200])))
	cb = Fn10438(m, tO)
	a = m.M
	if cb == 0 {
		d = 1
		e = 363
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		br = 363
		bs = 0
		bt = cb
		goto n
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kj {
		goto bz
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kk
	if kk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bz:
	kl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kl {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kl + 1
dz:
	dh = 363
	q = Fn10444(m, D)
	a = m.M
	if q == 0 {
		ed = 0
		K = D
		L = dh
		N = ed
		O = ed
		P = ed
		Q = D
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < km {
		goto bA
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kn
	if kn != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bA:
	r = Fn10445(m, q)
	a = m.M
	if r == 0 {
		an = D
		ao = dh
		ap = 0
		aq = q
		goto i
	}
	ko = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[270])))
	tP = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[225])))
	p = Fn10446(m, r, q, kq, kq, tP, ko)
	a = m.M
	if p == 0 {
		kr = 0
		g = D
		h = dh
		i = kr
		j = kr
		k = q
		l = ko
		n = r
		goto b
	}
	if q == D {
		goto dA
	}
	ks = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, p, tQ+84701, D)
	a = m.M
	if !(ks <= tR) {
		g = D
		h = dh
		i = p
		j = 0
		k = q
		l = ks
		n = r
		goto b
	}
dA:
	kt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kt {
		goto bB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ku
	if ku != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bB:
	kv = 364
	ee = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[202])))
	cM = Fn10438(m, tT)
	a = m.M
	if cM == ee {
		bm = kv
		bn = p
		bo = ee
		bp = q
		bq = r
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bh = Fn10443(m, cM, b+52, -2147483648)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kw {
		goto bC
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kx
	if kx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bC:
	if bh == 0 {
		bm = kv
		bn = p
		bo = ee
		bp = q
		bq = r
		goto l
	}
	tU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tV = m.G11
	tW = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[271])))
	if tU != tV {
		goto dB
	}
	tX = m.Env.PyDict_SetItem(m, p, ky, bh)
	a = m.M
	kz = tX
dC:
	kA = 0
	if kA <= kz {
		goto dD
	}
	g = bh
	h = 364
	i = p
	j = 0
	k = q
	l = kA
	n = r
	goto b
dB:
	tY = m.Env.PyObject_SetItem(m, p, ky, bh)
	a = m.M
	kz = tY
	goto dC
dD:
	kB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kB {
		goto bD
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kC
	if kC != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bD:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		bm = 366
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	ef = 0
	kD = 366
	kE = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[222])))
	t0 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[272])))
	t1 = m.Env.PyDict_SetItem(m, aw, tZ, t0)
	a = m.M
	if !(ef <= t1) {
		g = aw
		h = kD
		i = p
		j = 0
		k = q
		l = ef
		n = r
		goto b
	}
	cN = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[273])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[225])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[181])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[274])))
	ax = Fn10440(m, cN+838800, t2, t3, t4, t5)
	a = m.M
	if ax == 0 {
		g = aw
		h = kD
		i = p
		j = 0
		k = q
		l = ef
		n = r
		goto b
	}
	t6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aw
	cO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cO + 1
	if cO == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t8 = m.G11
	t9 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[275])))
	if t7 != t8 {
		goto dE
	}
	ua = m.Env.PyDict_SetItem(m, p, kF, ax)
	a = m.M
	kG = ua
dF:
	kH = 0
	if kH <= kG {
		goto dG
	}
	aR = 366
	aS = ax
	aT = p
	aU = kH
	aV = q
	aW = 0
	aX = r
	goto p
dE:
	ub = m.Env.PyObject_SetItem(m, p, kF, ax)
	a = m.M
	kG = ub
	goto dF
dG:
	kI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kI {
		goto bE
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kJ
	if kJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bE:
	eg = 369
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		bm = eg
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	eh = 0
	kK = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[222])))
	ud = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[272])))
	ue = m.Env.PyDict_SetItem(m, ay, uc, ud)
	a = m.M
	if !(eh <= ue) {
		aR = eg
		aS = ay
		aT = p
		aU = eh
		aV = q
		aW = 0
		aX = r
		goto p
	}
	cP = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[276])))
	ug = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[225])))
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[181])))
	ui = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[277])))
	az = Fn10440(m, cP+838816, uf, ug, uh, ui)
	a = m.M
	if az == 0 {
		aR = eg
		aS = ay
		aT = p
		aU = eh
		aV = q
		aW = 0
		aX = r
		goto p
	}
	uj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ + 1
	if cQ == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	uk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ul = m.G11
	um = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[278])))
	if uk != ul {
		goto dH
	}
	un = m.Env.PyDict_SetItem(m, p, kL, az)
	a = m.M
	kM = un
dI:
	kN = 0
	if kN <= kM {
		goto dJ
	}
	g = az
	h = 369
	i = p
	j = 0
	k = q
	l = kN
	n = r
	goto b
dH:
	uo = m.Env.PyObject_SetItem(m, p, kL, az)
	a = m.M
	kM = uo
	goto dI
dJ:
	kO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kO {
		goto bF
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kP
	if kP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bF:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[270])))
	bi = Fn10447(m, r, uq, q, p)
	a = m.M
	if bi == 0 {
		bm = 363
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	kQ = 0
	kR = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[181])))
	ut = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[270])))
	uu = m.Env.PyDict_SetItem(m, us, ut, bi)
	a = m.M
	if !(kQ <= uu) {
		g = bi
		h = 363
		i = p
		j = 0
		k = q
		l = kQ
		n = r
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kS {
		goto bG
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kT
	if kT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kU {
		goto bH
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kV
	if kV != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bH:
	kW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kW {
		goto bI
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kX
	if kX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	kY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kY {
		goto bJ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kZ
	if kZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bJ:
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[270])))
	aM = Fn10438(m, uw)
	a = m.M
	if aM == 0 {
		d = 1
		e = 373
		goto a
	}
	ux = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[271])))
	uy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if k1 == 0 {
		goto dK
	}
	uz = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, aM, k0)
	a = m.M
	bj = uz
dL:
	if bj != 0 {
		goto dM
	}
	k2 = 0
	v = 373
	w = k2
	x = aM
	y = k2
	goto c
dK:
	uA = m.Env.PyObject_GetAttr(m, aM, k0)
	a = m.M
	bj = uA
	goto dL
dM:
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < k3 {
		goto bK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = k4
	if k4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bK:
	ei = 0
	k5 = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[181])))
	uC = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[271])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, bj)
	a = m.M
	if !(ei <= uD) {
		br = 373
		bs = ei
		bt = bj
		goto n
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k6 {
		goto bL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bL:
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[205])))
	aN = Fn10438(m, uF)
	a = m.M
	if aN == 0 {
		d = 1
		e = 376
		goto a
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[270])))
	aO = Fn10438(m, uH)
	a = m.M
	if aO == 0 {
		br = 376
		bs = ei
		bt = aN
		goto n
	}
	uI = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[271])))
	uJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if k9 == 0 {
		goto dN
	}
	uK = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, aO, k8)
	a = m.M
	bk = uK
dO:
	if bk == 0 {
		mS = aO
		mT = aN
		goto bq
	}
	la = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < la {
		goto bM
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lb
	if lb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	cc = Fn10442(m, aN, bk)
	a = m.M
	if cc != 0 {
		goto dP
	}
	m3 = 376
	m4 = bk
	m5 = 0
	m6 = aN
	goto cN
dN:
	uL = m.Env.PyObject_GetAttr(m, aO, k8)
	a = m.M
	bk = uL
	goto dO
dP:
	lc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lc {
		goto bN
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ld
	if ld != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bN:
	le = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bO:
	di = 0
	lg = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[181])))
	uN = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[279])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, cc)
	a = m.M
	if uO < di {
		mS = cc
		mT = di
		goto bq
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lh {
		goto bP
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = li
	if li != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bP:
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[206])))
	cd = Fn10438(m, uQ)
	a = m.M
	if cd == 0 {
		d = 1
		e = 380
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	lj = 380
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		ch = lj
		ci = cd
		cj = di
		goto m
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lk {
		goto bQ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ll
	if ll != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bQ:
	lm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lm {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = lm + 1
dQ:
	ag = Fn10444(m, E)
	a = m.M
	if ag == 0 {
		bm = lj
		bn = E
		bo = 0
		bp = E
		bq = di
		goto l
	}
	ln = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ln {
		goto bR
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lo
	if lo != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bR:
	aP = Fn10445(m, ag)
	a = m.M
	if aP == 0 {
		ej = 0
		bu = 380
		bv = ej
		bw = E
		bx = ej
		by = ej
		bz = ag
		goto r
	}
	ek = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[280])))
	uR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[225])))
	uS = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[281])))
	al = Fn10446(m, aP, ag, lp, lp, uR, uS)
	a = m.M
	if al == 0 {
		bm = 380
		bn = E
		bo = 0
		bp = aP
		bq = ag
		goto l
	}
	if ag == E {
		goto dR
	}
	lq = 0
	uT = m.G1
	uU = m.Env.PyDict_SetItemString(m, al, uT+84701, E)
	a = m.M
	if !(lq <= uU) {
		dl = 380
		dm = E
		dn = lq
		goto s
	}
dR:
	lr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lr {
		goto bS
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ls
	if ls != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bS:
	el = 380
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		goto br
	}
	lt = 0
	lu = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[282])))
	uW = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[283])))
	uX = m.Env.PyDict_SetItem(m, am, uV, uW)
	a = m.M
	if uX < lt {
		dk = lt
		goto t
	}
	lv = 0
	lw = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[284])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[258])))
	u0 = m.Env.PyDict_SetItem(m, am, uY, uZ)
	a = m.M
	if u0 < lv {
		dk = lv
		goto t
	}
	lx = 0
	ly = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[285])))
	u2 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[286])))
	u3 = m.Env.PyDict_SetItem(m, am, u1, u2)
	a = m.M
	if u3 < lx {
		dk = lx
		goto t
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u5 = m.G11
	u6 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[266])))
	if u4 != u5 {
		goto dS
	}
	u7 = m.Env.PyDict_SetItem(m, al, lz, am)
	a = m.M
	lA = u7
dT:
	lB = 0
	if lA < lB {
		dk = lB
		goto t
	}
	lC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lC {
		goto bT
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lD
	if lD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bT:
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[280])))
	bl = Fn10447(m, aP, va, ag, al)
	a = m.M
	if bl == 0 {
		goto br
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lE = 0
	lF = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[181])))
	vd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[280])))
	ve = m.Env.PyDict_SetItem(m, vc, vd, bl)
	a = m.M
	if lE <= ve {
		goto dU
	}
	dl = el
	dm = bl
	dn = lE
	goto s
dS:
	u8 = m.Env.PyObject_SetItem(m, al, lz, am)
	a = m.M
	lA = u8
	goto dT
dU:
	lG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lG {
		goto bU
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lH
	if lH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	lI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lI {
		goto bV
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lJ
	if lJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bV:
	lK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bW:
	lM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lM {
		goto bX
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lN
	if lN != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bX:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = 1
		e = 404
		goto a
	}
	em = 0
	lO = 404
	lP = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[238])))
	vg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[287])))
	vh = m.Env.PyDict_SetItem(m, R, vf, vg)
	a = m.M
	if vh < em {
		ce = lO
		cf = em
		cg = R
		goto o
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		ce = lO
		cf = em
		cg = R
		goto o
	}
	lQ = 0
	cR = 404
	lR = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[240])))
	vj = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[204])))
	vk = m.Env.PyDict_SetItem(m, J, vi, vj)
	a = m.M
	if vk < lQ {
		v = cR
		w = lQ
		x = J
		y = R
		goto c
	}
	lS = 0
	lT = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[288])))
	vm = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[248])))
	vn = m.Env.PyDict_SetItem(m, J, vl, vm)
	a = m.M
	if vn < lS {
		v = cR
		w = lS
		x = J
		y = R
		goto c
	}
	lU = 0
	lV = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[238])))
	vp = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[241])))
	vq = m.Env.PyDict_SetItem(m, J, vo, vp)
	a = m.M
	if vq < lU {
		v = cR
		w = lU
		x = J
		y = R
		goto c
	}
	en = 0
	lW = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[222])))
	vs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[280])))
	vt = m.Env.PyDict_SetItem(m, J, vr, vs)
	a = m.M
	if vt < en {
		v = cR
		w = en
		x = J
		y = R
		goto c
	}
	cS = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[289])))
	vv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[225])))
	vw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[181])))
	vx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[290])))
	aA = Fn10440(m, cS+838832, vu, vv, vw, vx)
	a = m.M
	if aA == 0 {
		v = cR
		w = en
		x = J
		y = R
		goto c
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = R
	lX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lX {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = lX + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = J
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = lY + 1
dW:
	lZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lZ {
		goto bY
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	if l1 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bY:
	l2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < l2 {
		goto bZ
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = l3
	if l3 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	l4 = 0
	l5 = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[181])))
	vA = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[289])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, aA)
	a = m.M
	if !(l4 <= vB) {
		F = aA
		G = 404
		H = l4
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l6 {
		goto b0
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l7
	if l7 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = 1
		e = 528
		goto a
	}
	l8 = 0
	cT = 528
	l9 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[240])))
	vD = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[204])))
	vE = m.Env.PyDict_SetItem(m, S, vC, vD)
	a = m.M
	if vE < l8 {
		ah = S
		ai = cT
		aj = l8
		goto h
	}
	ma = 0
	mb = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[238])))
	vG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[291])))
	vH = m.Env.PyDict_SetItem(m, S, vF, vG)
	a = m.M
	if vH < ma {
		ah = S
		ai = cT
		aj = ma
		goto h
	}
	mc = 0
	md = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[292])))
	vJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[223])))
	vK = m.Env.PyDict_SetItem(m, S, vI, vJ)
	a = m.M
	if vK < mc {
		ah = S
		ai = cT
		aj = mc
		goto h
	}
	eo = 0
	me = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[222])))
	vM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[293])))
	vN = m.Env.PyDict_SetItem(m, S, vL, vM)
	a = m.M
	if vN < eo {
		ah = S
		ai = cT
		aj = eo
		goto h
	}
	cU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[294])))
	vP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[225])))
	vQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[181])))
	vR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[295])))
	aQ = Fn10440(m, cU+838848, vO, vP, vQ, vR)
	a = m.M
	if aQ == 0 {
		ah = S
		ai = cT
		aj = eo
		goto h
	}
	vS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = S
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cV + 1
	if cV == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	mf = 0
	mg = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[181])))
	vU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[294])))
	vV = m.Env.PyDict_SetItem(m, vT, vU, aQ)
	a = m.M
	if !(mf <= vV) {
		v = 528
		w = 0
		x = aQ
		y = mf
		goto c
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mh {
		goto b1
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mi
	if mi != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b1:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		d = 1
		e = 595
		goto a
	}
	ep = 0
	mj = 595
	mk = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[238])))
	vX = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[239])))
	vY = m.Env.PyDict_SetItem(m, Y, vW, vX)
	a = m.M
	if vY < ep {
		ch = mj
		ci = Y
		cj = ep
		goto m
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ch = mj
		ci = Y
		cj = ep
		goto m
	}
	ml = 0
	dj = 595
	mm = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[240])))
	v0 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[204])))
	v1 = m.Env.PyDict_SetItem(m, Z, vZ, v0)
	a = m.M
	if v1 < ml {
		T = Z
		U = dj
		V = Y
		W = ml
		goto g
	}
	mn = 0
	mo = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[238])))
	v3 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[241])))
	v4 = m.Env.PyDict_SetItem(m, Z, v2, v3)
	a = m.M
	if v4 < mn {
		T = Z
		U = dj
		V = Y
		W = mn
		goto g
	}
	eq = 0
	mp = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[222])))
	v6 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[293])))
	v7 = m.Env.PyDict_SetItem(m, Z, v5, v6)
	a = m.M
	if v7 < eq {
		T = Z
		U = dj
		V = Y
		W = eq
		goto g
	}
	cW = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[296])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[225])))
	wa = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[181])))
	wb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[297])))
	aB = Fn10440(m, cW+838864, v8, v9, wa, wb)
	a = m.M
	if aB == 0 {
		T = Z
		U = dj
		V = Y
		W = eq
		goto g
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = Y
	mq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mq {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mq + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = Z
	mr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = mr + 1
dY:
	ms = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ms {
		goto b2
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mt
	if mt != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b2:
	mu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	mw = 0
	mx = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[181])))
	we = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[296])))
	wf = m.Env.PyDict_SetItem(m, wd, we, aB)
	a = m.M
	if !(mw <= wf) {
		br = 595
		bs = mw
		bt = aB
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < my {
		goto b4
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz
	if mz != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b4:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	mA = 0
	cX = 1
	mB = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[298])))
	wh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[299])))
	wi = m.Env.PyDict_SetItem(m, aa, wg, wh)
	a = m.M
	if wi < mA {
		ce = cX
		cf = mA
		cg = aa
		goto o
	}
	mC = 0
	mD = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[300])))
	wk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[299])))
	wl = m.Env.PyDict_SetItem(m, aa, wj, wk)
	a = m.M
	if wl < mC {
		ce = cX
		cf = mC
		cg = aa
		goto o
	}
	mE = 0
	mF = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[301])))
	wn = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[302])))
	wo = m.Env.PyDict_SetItem(m, aa, wm, wn)
	a = m.M
	if wo < mE {
		ce = cX
		cf = mE
		cg = aa
		goto o
	}
	mG = 0
	mH = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[303])))
	wq = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[304])))
	wr = m.Env.PyDict_SetItem(m, aa, wp, wq)
	a = m.M
	if wr < mG {
		ce = cX
		cf = mG
		cg = aa
		goto o
	}
	mI = 0
	mJ = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[181])))
	wt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[305])))
	wu = m.Env.PyDict_SetItem(m, ws, wt, aa)
	a = m.M
	if mI <= wu {
		goto dr
	}
	mK = cX
	mL = 0
	mM = mI
	mN = aa
	goto dq
b9:
	wC = m.Env.PyErr_Occurred(m)
	a = m.M
	if wC != 0 {
		goto k
	}
	wD = m.G1
	wE = m.G3
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	m.Env.PyErr_SetString(m, wF, wD+39365)
	a = m.M
	goto k
cb:
	nI = 0
	goto cc
}
