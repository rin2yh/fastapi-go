//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p14"
	"unsafe"
)

func Fn241(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	c = Fn238(m, f, b+671896, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = c
	if c != 0 {
		goto a
	}
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g != 0 {
		return -1
	}
a:
	return 0
}
func Fn547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rX, b, gV, rY, gW, rZ, gX, r0, r1, aP, ch, gY, gZ, g0, g1 int32
	var g2, r2, ej, r3, ci, g3, g4, r4, r5, r6, ek, cj, g5, g6, g7, g8 int32
	var g9, ha, r7, el, r8, ck, hb, hc, r9, sa, sb, hd, em, sc, he, sd int32
	var hf, se, sf, ah, cl, aQ, sg, hg, sh, hh, si, sj, en, hi, hj, hk int32
	var sk, eo, sl, cm, hl, hm, sm, sn, so, ep, aR, sp, hn, sq, ho, sr int32
	var ss, eq, hp, hq, st, df, hr, hs, er, ht, hu, su, hv, sv, hw, sw int32
	var sx, aS, hx, hy, hz, hA, hB, sy, hC, sz, hD, sA, sB, ai, bx, aj int32
	var sC, hE, sD, hF, sE, sF, y, hG, hH, es, sG, et, hI, hJ, sH, sI int32
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, cn, sS, aT, eu, hK, ev, sT int32
	var hL, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, co, aU, hM, hN int32
	var s5, s6, s7, ew, hO, hP, hQ, hR, hS, hT, by, hU, hV, hW, hX, ex int32
	var s8, s9, ta, tb, tc, hY, hZ, ey, h0, bz, ez, h1, h2, td, h3, te int32
	var h4, tf, tg, ak, eA, bA, th, h5, ti, h6, tj, tk, S, h7, h8, tl int32
	var tm, tn, to, h9, ia, ib, ic, id, tp, ie, tq, ig, tr, ts, al, eB int32
	var tt, ih, tu, ii, tv, tw, eC, ij, ik, tx, ay, ty, tz, tA, il, im int32
	var in, io, ip, iq, ir, tB, is, tC, it, tD, tE, am, eD, az, tF, iu int32
	var tG, iv, tH, tI, B, iw, ix, eE, tJ, iy, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, dg, iz, iA, eF, iB, tV, tW, tX, iC, iD, bB int32
	var eG, iE, iF, cp, tY, tZ, iG, iH, iI, t0, eH, iJ, bC, eI, iK, iL int32
	var t1, iM, t2, iN, t3, t4, aV, bD, aW, iO, iP, iQ, t5, iR, t6, iS int32
	var t7, t8, Y, iT, iU, iV, iW, t9, ua, ub, uc, Z, iX, iY, ud, iZ int32
	var ue, i0, uf, ug, eJ, i1, i2, uh, aA, ui, uj, uk, i3, i4, i5, i6 int32
	var i7, i8, i9, ul, ja, um, jb, un, uo, an, bE, cq, up, jc, uq, jd int32
	var ur, us, eK, je, jf, T, eL, ut, jg, jh, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, bF, bG, ji, jj, aX, eM, uF, jk, uG, uH, uI int32
	var uJ, uK, uL, uM, uN, uO, uP, uQ, cr, dh, eN, uR, uS, uT, uU, uV int32
	var jl, jm, jn, jo, jp, jq, jr, bH, js, jt, eO, ju, jv, cs, uW, uX int32
	var uY, jw, jx, eP, di, jy, bI, eQ, jz, jA, uZ, jB, u0, jC, u1, u2 int32
	var ao, eR, u3, jD, u4, jE, u5, u6, U, jF, jG, u7, u8, u9, va, jH int32
	var jI, jJ, jK, jL, jM, vb, dj, vc, dk, vd, ve, C, dl, ct, vf, vg int32
	var vh, vi, vj, vk, vl, cu, jN, jO, dm, vm, cv, eS, jP, jQ, aY, dn int32
	var vn, vo, jR, jS, vp, jT, vq, vr, V, jU, jV, vs, vt, jW, jX, eT int32
	var vu, jY, eU, jZ, j0, aZ, j1, o, n, cw, vv, vw, j2, do, vx, eV int32
	var j3, eW, j4, j5, eX, dp, vy, eY, j6, vz, vA, vB, eZ, j7, j8, j9 int32
	var vC, ka, vD, kb, vE, vF, a0, kc, kd, vG, e0, vH, vI, vJ, e1, ke int32
	var kf, kg, e, vK, vL, vM, vN, kh, ki, kj, kk, vO, kl, vP, km, vQ int32
	var vR, bJ, e2, e3, vS, kn, vT, ko, vU, vV, e4, e5, kp, kq, vW, bK int32
	var vX, vY, vZ, kr, ks, v0, dq, kt, ku, kv, e6, kw, v1, kx, v2, ky int32
	var v3, v4, z, dr, cx, e7, v5, e8, kz, kA, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, cy, wh, e9, a1, kB, kC, wi, wj, wk, kD, kE int32
	var kF, bL, kG, kH, ds, wl, wm, wn, wo, wp, kI, kJ, kK, kL, dt, fa int32
	var kM, kN, kO, kP, kQ, wq, kR, wr, kS, ws, wt, cz, kT, wu, kU, wv int32
	var ww, wx, du, wy, wz, a2, fb, kV, kW, cA, wA, wB, aB, aC, wC, bM int32
	var kX, kY, kZ, cB, k0, k1, k2, k3, wD, wE, a3, a4, k4, k5, dv, k6 int32
	var wF, k7, wG, k8, wH, wI, dw, dx, wJ, aD, k9, wK, wL, wM, fc, la int32
	var lb, lc, ld, le, ap, lf, wN, wO, lg, lh, dy, li, wP, lj, fd, lk int32
	var ll, cC, wQ, wR, wS, wT, fe, lm, ln, wU, wV, wW, cD, lo, ff, lp int32
	var cE, fg, lq, O, fh, lr, ls, fi, wX, fj, bN, lt, lu, lv, lw, fk int32
	var wY, lx, ly, wZ, w0, w1, lz, w2, w3, lA, lB, lC, lD, lE, lF, lG int32
	var lH, cF, a5, lI, lJ, lK, aa, w4, w5, w6, w7, lL, lM, lN, cG, w8 int32
	var w9, aq, cH, a6, lO, xa, xb, lP, xc, lQ, xd, xe, a7, xf, xg, fl int32
	var bO, lR, lS, fm, fn, lT, lU, a8, dz, dA, xh, lV, xi, xj, lW, lX int32
	var lY, lZ, l3, l4, l5, l6, l7, dB, fo, l8, l9, ma, xk, h, i, j int32
	var f, mb, mc, xl, md, xm, me, xn, xo, aE, dC, W, mf, xp, xq, mg int32
	var mh, fp, xr, mi, fq, fr, mj, mk, ml, mm, g, mn, mo, mp, k, l int32
	var aF, xs, xt, mq, cI, xu, fs, mr, ft, ms, fu, mt, dD, fv, mu, xv int32
	var xw, xx, mv, mw, mx, xy, my, xz, xA, ar, dE, xB, mz, xC, mA, xD int32
	var xE, fw, xF, xG, fx, bP, mB, mC, fy, fz, mD, mE, a9, dF, dG, xH int32
	var xI, mF, bQ, xJ, fA, mG, mH, mI, mJ, mK, fB, mL, mM, mN, xK, xL int32
	var cJ, mO, xM, xN, fC, cK, mP, mQ, fD, fE, fF, mR, mS, cL, dH, dI int32
	var xO, xP, xQ, mT, cM, fG, mU, mV, mW, mX, mY, as, mZ, xR, xS, m0 int32
	var m1, dJ, m2, xT, m3, fH, m4, m5, cN, xU, xV, xW, xX, m6, m7, xY int32
	var xZ, x0, cO, m8, fI, m9, cP, fJ, na, nb, fK, nc, nd, fL, ne, x1 int32
	var fM, bR, x2, nf, ng, fN, nh, ni, x3, nj, nk, x4, x5, x6, x7, x8 int32
	var x9, fO, nl, nm, nn, no, np, nq, nr, ns, cQ, D, nt, nu, nv, nw int32
	var A, nx, ny, ya, yb, yc, yd, nz, nA, ye, aG, yf, fP, ba, yg, nB int32
	var fQ, nC, fR, nD, yh, cR, cS, cT, nE, yi, nF, yj, nG, yk, yl, fS int32
	var ym, yn, bS, bT, nH, nI, fT, fU, nJ, nK, aH, bb, dK, dL, yo, nL int32
	var yp, nM, nN, fV, nO, nP, nQ, nR, fW, nS, nT, nU, nV, P, yq, yr int32
	var ys, yt, yu, yv, yw, yx, yy, yz, nW, nX, ab, nY, yA, yB, at, yC int32
	var yD, bU, fX, yE, yF, fY, fZ, nZ, n0, n1, n2, n3, dM, bV, n4, yG int32
	var bc, n5, bd, n6, n7, n8, n9, oa, ob, f0, oc, od, oe, yH, of, f1 int32
	var og, oh, oi, oj, yI, f2, yJ, f3, f4, f5, f6, dN, aI, ok, ol, om int32
	var yK, yL, yM, yN, yO, yP, bW, f7, be, bf, ac, on, ad, ae, f8, oo int32
	var op, oq, dO, au, or, os, bX, yQ, f9, bg, yR, ot, ga, ou, gb, ov int32
	var yS, bY, av, aw, ow, yT, ox, yU, oy, yV, yW, bZ, gc, yX, yY, yZ int32
	var b0, gd, oz, oA, ge, gf, gg, oB, oC, dP, aJ, dQ, y0, oD, b1, oE int32
	var oF, oG, oH, gh, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT int32
	var oU, dR, oV, oW, oX, dS, oY, oZ, o0, dT, o1, o2, o3, o4, y1, dU int32
	var bh, aK, y2, o5, y3, y4, y5, y6, y7, gi, o6, o7, gj, y8, o8, gk int32
	var o9, y9, za, gl, zb, pa, bi, aL, zc, pb, zd, ze, zf, zg, zh, gm int32
	var pc, pd, gn, zi, pe, gp, pf, zj, zk, gq, zl, pg, aM, af, zm, ph int32
	var zn, zo, zp, zq, zr, pi, gr, pj, gs, gt, pk, pl, gu, pm, zs, cU int32
	var pn, zt, gv, po, gw, pp, zu, cV, pq, zv, gx, zw, cW, pr, ps, zx int32
	var zy, zz, pt, Q, pu, zA, gy, zB, cX, pv, pw, zC, zD, zE, px, X int32
	var py, zF, gz, zG, cY, pz, pA, zH, zI, zJ, pB, bj, zK, zL, gA, gB int32
	var pC, pD, pE, pF, b2, pG, bk, pH, zM, bl, pI, gC, pJ, pK, pL, pM int32
	var pN, pO, pP, pQ, gD, pR, pS, pT, bm, gE, zN, zO, pU, zP, pV, zQ int32
	var zR, b3, zS, zT, cZ, c0, pW, pX, gF, gG, pY, pZ, aN, dV, bn, dW int32
	var p0, zU, p1, p2, p3, p4, p5, p6, p7, p8, c1, dX, p9, qa, zV, zW int32
	var bo, qb, qc, zX, qd, qe, b4, b5, b6, b7, b8, b9, ca, cb, cc, qf int32
	var zY, qg, zZ, qh, z0, z1, ag, qi, qj, z2, qk, z3, z4, ql, c2, dY int32
	var qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, p, q, r, s, t int32
	var u, v, w, x, gH, qx, qy, qz, qA, qB, dZ, bp, bq, br, bs, bt int32
	var c3, bu, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, d0, qM, qN, qO int32
	var ax, z5, gI, z6, qP, qQ, gJ, qR, c4, qS, gK, qT, cd, gL, ce, qU int32
	var qV, qW, d1, qX, qY, qZ, q0, q1, q2, cf, d2, d3, z7, z8, d4, q3 int32
	var q4, q5, q6, q7, q8, cg, c5, q9, d5, ra, rb, rc, rd, re, rf, rg int32
	var d6, c6, aO, bv, d7, z9, Aa, gM, gN, rh, ri, gO, gP, gQ, rj, rk int32
	var d8, d9, Ab, Ac, rl, gR, ea, rm, rn, gS, ro, rp, rq, rr, rs, bw int32
	var c, d, rt, ru, rv, c7, E, F, G, H, I, J, K, L, N, eb int32
	var rw, rx, ec, ry, rz, ed, rA, rB, ee, rC, rD, ef, rE, rF, rG, gT int32
	var gU, c8, c9, da, db, dc, dd, de, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var rP, rQ, rR, rS, rT, rU, eg, eh, rV, rW, ei int32
	_, _, _, _, _, _, _, _ = wx, wT, wW, w1, xX, x0, x6, z8
	R = 0
	rX = m.G0
	b = rX - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	gV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gV {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gV + 1
cL:
	rY = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[2])))
	rZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(rZ)+72))
	if gX == 0 {
		goto cM
	}
	r0 = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, l0, gW)
	a = m.M
	aP = r0
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aP
	ch = 376
	if aP == 0 {
		bw = ch
		goto g
	}
	gY = 0
	gZ = m.Env.PySequence_Contains(m, aP, l1)
	a = m.M
	if gZ < gY {
		c = gY
		d = ch
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g0 {
		goto aD
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g1
	if g1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if gZ == 1 {
		goto cO
	}
	g2 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[3])))
	ej = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[4])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, r2, ej, r3)
	a = m.M
	if ci == 0 {
		goto cP
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g3 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	cj = ci
cR:
	g5 = 0
	g6 = m.Env.PySequence_Contains(m, cj, l1)
	a = m.M
	if g6 < g5 {
		c = g5
		d = ch
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < g7 {
		goto aE
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = g8
	if g8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if g6 != 1 {
		goto cS
	}
cO:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g9
	ha = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[3])))
	el = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[5])))
	r8 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, r7, el, r8)
	a = m.M
	if ck == g9 {
		goto cT
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hb {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hb + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	d7 = ck
cV:
	z9 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Aa = m.G28
	if z9 == Aa {
		goto cW
	}
	d8 = b + 160 | 4
	d9 = -2147483645
z:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rl = 0
	gR = Fn345(m, Ac, d8, d9, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gR
	ea = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ea == rl {
		goto A
	}
	rm = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < rm {
		goto A
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rn
	if rn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ro = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ro {
		goto aF
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = rp
	if rp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aF:
	rq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rq
	if gR != 0 {
		goto cX
	}
	c = rq
	d = 377
a:
	rt = c
	ru = d
	rv = 0
cY:
	c7 = 0
	E = l2
	F = rt
	G = c7
	H = ru
	I = c7
	J = rv
	K = c7
	L = c7
	N = c7
c:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if eb == 0 {
		goto B
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rw {
		goto B
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rx
	if rx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
B:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ec == 0 {
		goto C
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ry {
		goto C
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = rz
	if rz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ed == 0 {
		goto D
	}
	rA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rA {
		goto D
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rB
	if rB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ee == 0 {
		goto E
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < rC {
		goto E
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rD
	if rD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
E:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ef == 0 {
		goto F
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rE {
		goto F
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rF
	if rF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
F:
	rG = m.G1
	Fn359(m, rG+83099, H, rG+2146)
	a = m.M
	gT = 0
	gU = E
	c8 = F
	c9 = G
	da = I
	db = J
	dc = K
	dd = L
	de = N
cZ:
	if da == 0 {
		goto G
	}
	rH = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rH {
		goto G
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = rI
	if rI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
G:
	if c9 == 0 {
		goto H
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rJ {
		goto H
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rK
	if rK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
H:
	if dc == 0 {
		goto I
	}
	rL = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rL {
		goto I
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = rM
	if rM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
I:
	if de == 0 {
		goto J
	}
	rN = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < rN {
		goto J
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = rO
	if rO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
J:
	if dd == 0 {
		goto K
	}
	rP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < rP {
		goto K
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = rQ
	if rQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
K:
	if db == 0 {
		goto L
	}
	rR = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rR {
		goto L
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rS
	if rS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
L:
	if c8 == 0 {
		goto M
	}
	rT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < rT {
		goto M
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = rU
	if rU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
M:
	if gU == 0 {
		ei = gT
		goto N
	}
	eg = gT
	eh = gU
c0:
	rV = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < rV {
		ei = eg
		goto N
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = rW
	if rW != 0 {
		ei = eg
		goto N
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	ei = eg
N:
	m.G0 = b + 208
	return ei
cM:
	r1 = m.Env.PyObject_GetAttr(m, l0, gW)
	a = m.M
	aP = r1
	goto cN
g:
	c = 0
	d = bw
	goto a
aG:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rs
	c = rs
	d = rr
	goto a
cS:
	sc = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[6])))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if hf == 0 {
		goto c1
	}
	se = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	ah = se
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ah
	cl = 0
	aQ = 379
	if ah == cl {
		c = cl
		d = aQ
		goto a
	}
	sg = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[7])))
	sh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(sh)+72))
	if hh == 0 {
		goto c3
	}
	si = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ah, hg)
	a = m.M
	en = si
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = en
	if en == 0 {
		c = cl
		d = aQ
		goto a
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hi {
		goto aH
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hj
	if hj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
	hk = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[3])))
	eo = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[8])))
	sl = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, sk, eo, sl)
	a = m.M
	if cm == 0 {
		goto c5
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hl {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = hl + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cm
	aR = cm
c7:
	sp = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[9])))
	sq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(sq)+72))
	if ho == 0 {
		goto c8
	}
	sr = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aR, hn)
	a = m.M
	eq = sr
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eq
	if eq == 0 {
		c = cl
		d = aQ
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	st = *(*int32)(unsafe.Add(a, uint32(b)+200))
	df = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hr = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hr {
		goto aJ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = hs
	if hs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ht = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aK:
	if df == st {
		goto aL
	}
	su = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[10])))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hw == 0 {
		goto da
	}
	sw = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	aS = sw
db:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aS
	if aS == 0 {
		bw = aQ
		goto g
	}
	hx = 0
	hy = m.Env.PySequence_Contains(m, aS, l1)
	a = m.M
	if hy < hx {
		c = hx
		d = aQ
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto aM
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hA
	if hA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if hy != 0 {
		goto aL
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hB
	sy = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[11])))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(sz)+72))
	if hD == hB {
		goto dc
	}
	sA = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, l0, hC)
	a = m.M
	ai = sA
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	bx = 0
	aj = 380
	if ai == bx {
		c = bx
		d = aj
		goto a
	}
	sC = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[12])))
	sD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if hF == 0 {
		goto de
	}
	sE = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, ai, hE)
	a = m.M
	y = sE
df:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = y
	if y == 0 {
		c = bx
		d = aj
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hG {
		goto aN
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hH
	if hH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	es = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sG = m.G11
	if es != sG {
		goto dg
	}
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < et {
		hJ = et
		goto dh
	}
	hI = et + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hI
	hJ = hI
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	aT = y
	eu = hJ
di:
	if 1073741823 < eu {
		goto aO
	}
	hK = eu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sT = m.G11
	if ev != sT {
		goto dj
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hL {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hL + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	aU = l1
dl:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hN
	s5 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = s5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	s6 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT
	s7 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ew = 25
	hO = s6 + s7 + ew
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	hQ = 31
	hR = 2
	hS = 7
	hT = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	by = Fn512(m, b+160, 5, hO, hP<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hP)>>(uint(hR)%32))&hS|(hT<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hT)>>(uint(hR)%32))&hS))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	if by == 0 {
		c = bx
		d = aj
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto aP
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hW {
		goto aQ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hX
	if hX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aQ:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ex
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	s9 = m.G35
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = Fn345(m, ta, b+120, -2147483647, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn325(m, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ex
	hY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hY {
		goto aR
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hZ
	if hZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aR:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h0 == ey {
		c = ey
		d = aj
		goto a
	}
	bz = 0
	Fn394(m, h0, bz, bz, bz)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+200))
	h1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < h1 {
		aO = bz
		bv = aj
		goto i
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = h2
	if h2 != 0 {
		aO = bz
		bv = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	aO = bz
	bv = aj
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	c = aO
	d = bv
	goto a
cP:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto dm
	}
	r4 = m.G17
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_GivenExceptionMatches(m, g4, r5)
	a = m.M
	if r6 == 0 {
		rr = ch
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	ek = Fn362(m, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ek
	if ek == 0 {
		bw = ch
		goto g
	}
	cj = ek
	goto cR
cT:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto aS
	}
	r9 = m.G17
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, hc, sa)
	a = m.M
	if sb != 0 {
		goto dn
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hd
	c = hd
	d = 377
	goto a
aS:
	em = Fn362(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = em
	if em != 0 {
		d7 = em
		goto cV
	}
	c = 0
	d = 377
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
c1:
	sf = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	ah = sf
	goto c2
c3:
	sj = m.Env.PyObject_GetAttr(m, ah, hg)
	a = m.M
	en = sj
	goto c4
c5:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto do
	}
	sm = m.G17
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_GivenExceptionMatches(m, hm, sn)
	a = m.M
	if so == 0 {
		rr = aQ
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ep = Fn362(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ep
	if ep == 0 {
		c = cl
		d = aQ
		goto a
	}
	aR = ep
	goto c7
c8:
	ss = m.Env.PyObject_GetAttr(m, aR, hn)
	a = m.M
	eq = ss
	goto c9
aL:
	td = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[6])))
	te = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if h4 == 0 {
		goto dp
	}
	tf = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, l0, h3)
	a = m.M
	ak = tf
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	eA = 0
	bA = 381
	if ak == eA {
		c = eA
		d = bA
		goto a
	}
	th = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[15])))
	ti = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if h6 == 0 {
		goto dr
	}
	tj = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ak, h5)
	a = m.M
	S = tj
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	if S == 0 {
		c = eA
		d = bA
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h7 {
		goto aT
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h8
	if h8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	tl = m.G23
	if S == tl {
		goto aU
	}
	tm = m.G24
	if S == tm {
		goto aU
	}
	tn = m.G5
	if S != tn {
		goto dt
	}
aU:
	to = m.G23
	ib = base.B2i32(S == to)
du:
	ic = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ic {
		goto aV
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = id
	if id != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	if ib == 0 {
		goto dv
	}
	tp = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[6])))
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if ig == 0 {
		goto dw
	}
	tr = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, l0, ie)
	a = m.M
	al = tr
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	eB = 0
	if al == eB {
		c = eB
		d = bA
		goto a
	}
	tt = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[16])))
	tu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if ii == 0 {
		goto dy
	}
	tv = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, al, ih)
	a = m.M
	eC = tv
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eC
	if eC == 0 {
		c = eB
		d = bA
		goto a
	}
	ij = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ij {
		goto aW
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ik
	if ik != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	tx = m.G23
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tx == ay {
		goto aX
	}
	ty = m.G24
	if ay == ty {
		goto aX
	}
	tz = m.G5
	if ay != tz {
		goto dA
	}
aX:
	tA = m.G23
	in = base.B2i32(ay == tA)
dB:
	io = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < io {
		goto aY
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ip
	if ip != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aY:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iq
	if in == iq {
		goto dC
	}
dv:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ir
	tB = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[11])))
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	it = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if it == ir {
		goto dD
	}
	tD = m.T0[it].(func(*base.Module, int32, int32) int32)(m, l0, is)
	a = m.M
	am = tD
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = am
	eD = 0
	az = 382
	if am == eD {
		c = eD
		d = az
		goto a
	}
	tF = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[12])))
	tG = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(tG)+72))
	if iv == 0 {
		goto dF
	}
	tH = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, am, iu)
	a = m.M
	B = tH
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = B
	if B == 0 {
		c = eD
		d = az
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iw {
		goto aZ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ix
	if ix != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tJ = m.G11
	if eE != tJ {
		goto dH
	}
	iy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iy + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
dJ:
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iz {
		goto a0
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iA
	if iA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eF
	iB = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	iC = tX + 52
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(eF)+16))
	bB = Fn512(m, b+160, 3, iC, iD<<25>>31+int32(uint32(iD)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bB
	if bB == 0 {
		bw = az
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	iE = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < iE {
		goto a1
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = iF
	if iF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a1:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	tY = m.G15
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	iG = Fn345(m, tZ, b+120, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	iH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iH {
		eH = iG
		goto dK
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iI
	if iI != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dL:
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	eH = t0
dK:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iJ
	if eH == iJ {
		c = cp
		d = az
		goto a
	}
	bC = 0
	Fn394(m, eH, bC, bC, bC)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iK = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iK {
		aO = bC
		bv = az
		goto i
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL
	if iL != 0 {
		aO = bC
		bv = az
		goto i
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bC
	d = az
	goto a
da:
	sx = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	aS = sx
	goto db
dc:
	sB = m.Env.PyObject_GetAttr(m, l0, hC)
	a = m.M
	ai = sB
	goto dd
de:
	sF = m.Env.PyObject_GetAttr(m, ai, hE)
	a = m.M
	y = sF
	goto df
dg:
	sH = m.G25
	if es != sH {
		goto dM
	}
	sI = m.G25
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+44))
	sK = m.T0[sJ].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cn = sK
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cn
	if cn == 0 {
		c = bx
		d = aj
		goto a
	}
	sS = *(*int32)(unsafe.Add(a, uint32(y)))
	aT = cn
	eu = sS
	goto di
dM:
	sL = m.G22
	if es == sL {
		sM = m.G22
		sN = *(*int32)(unsafe.Add(a, uint32(sM)+44))
		sO = m.T0[sN].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cn = sO
		goto a2
	}
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[18])))
	sR = m.Env.PyObject_Format(m, y, sQ)
	a = m.M
	cn = sR
	goto a2
dj:
	sU = m.G25
	if ev != sU {
		goto dN
	}
	sV = m.G25
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
	sX = m.T0[sW].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	co = sX
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = co
	if co == 0 {
		c = bx
		d = aj
		goto a
	}
	aU = co
	goto dl
dN:
	sY = m.G22
	if ev == sY {
		sZ = m.G22
		s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+44))
		s1 = m.T0[s0].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		co = s1
		goto a3
	}
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[18])))
	s4 = m.Env.PyObject_Format(m, l1, s3)
	a = m.M
	co = s4
	goto a3
dp:
	tg = m.Env.PyObject_GetAttr(m, l0, h3)
	a = m.M
	ak = tg
	goto dq
dr:
	tk = m.Env.PyObject_GetAttr(m, ak, h5)
	a = m.M
	S = tk
	goto ds
dt:
	h9 = 0
	ia = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if ia < h9 {
		c = h9
		d = bA
		goto a
	}
	ib = ia
	goto du
dC:
	t1 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[10])))
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(t2)+72))
	if iN == 0 {
		goto dO
	}
	t3 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, l0, iM)
	a = m.M
	aV = t3
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aV
	bD = 383
	if aV == 0 {
		bw = bD
		goto g
	}
	aW = 0
	iO = m.Env.PySequence_Contains(m, aV, l1)
	a = m.M
	if iO < aW {
		c = aW
		d = bD
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iP {
		goto a4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iQ
	if iQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a4:
	if iO != 1 {
		goto a5
	}
	t5 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[10])))
	t6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(t6)+72))
	if iS == 0 {
		goto dQ
	}
	t7 = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l0, iR)
	a = m.M
	Y = t7
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Y
	if Y == 0 {
		c = aW
		d = bD
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+52))
	iV = *(*int32)(unsafe.Add(a, uint32(iT)+56))
	if iV == 0 {
		goto a6
	}
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+4))
	if iW == 0 {
		goto a6
	}
	t9 = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, Y, l1)
	a = m.M
	Z = t9
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	if Z == 0 {
		c = aW
		d = bD
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iX {
		goto a8
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iY
	if iY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	ud = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[19])))
	ue = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if i0 == 0 {
		goto dS
	}
	uf = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, Z, iZ)
	a = m.M
	eJ = uf
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eJ
	if eJ == 0 {
		c = aW
		d = bD
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i1 {
		goto a9
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i2
	if i2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uh = m.G23
	aA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uh == aA {
		goto ba
	}
	ui = m.G24
	if aA == ui {
		goto ba
	}
	uj = m.G5
	if aA != uj {
		goto dU
	}
ba:
	uk = m.G23
	i5 = base.B2i32(aA == uk)
dV:
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i6 {
		goto bb
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bb:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = i8
	if i5 == i8 {
		goto a5
	}
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i9
	ul = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[11])))
	um = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(um)+72))
	if jb == i9 {
		goto dW
	}
	un = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, l0, ja)
	a = m.M
	an = un
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	bE = 0
	cq = 385
	if an == bE {
		c = bE
		d = cq
		goto a
	}
	up = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[12])))
	uq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uq)+72))
	if jd == 0 {
		goto dY
	}
	ur = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, an, jc)
	a = m.M
	eK = ur
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eK
	if eK == 0 {
		c = bE
		d = cq
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < je {
		goto bc
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jf
	if jf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	T = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ut = m.G11
	if eL != ut {
		goto d0
	}
	jg = *(*int32)(unsafe.Add(a, uint32(T)))
	if jg < 1073741824 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	aX = T
d2:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uF = m.G11
	if eM != uF {
		goto d3
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jk {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jk + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	dh = l1
d5:
	eN = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = uR
	uS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uS
	uT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = uT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dh
	uU = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	uV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jl = uU + uV + 61
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(dh)+16))
	jn = 25
	jo = 31
	jp = 2
	jq = 7
	jr = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	bH = Fn512(m, b+160, 5, jl, jm<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jm)>>(uint(jp)%32))&jq|(jr<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jr)>>(uint(jp)%32))&jq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bH
	if bH == 0 {
		c = bE
		d = cq
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < js {
		goto bd
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jt
	if jt != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ju = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ju {
		goto be
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jv
	if jv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
be:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	uW = m.G15
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = Fn345(m, uX, b+120, -2147483647, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uY
	Fn325(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	jw = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jw {
		goto bf
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jx
	if jx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bf:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	di = 384
	jy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jy == eP {
		c = eP
		d = di
		goto a
	}
	bI = 0
	Fn394(m, jy, bI, bI, bI)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jz {
		aO = bI
		bv = di
		goto i
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jA
	if jA != 0 {
		aO = bI
		bv = di
		goto i
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	c = bI
	d = di
	goto a
dw:
	ts = m.Env.PyObject_GetAttr(m, l0, ie)
	a = m.M
	al = ts
	goto dx
dy:
	tw = m.Env.PyObject_GetAttr(m, al, ih)
	a = m.M
	eC = tw
	goto dz
dA:
	il = 0
	im = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if im < il {
		c = il
		d = bA
		goto a
	}
	in = im
	goto dB
dD:
	tE = m.Env.PyObject_GetAttr(m, l0, is)
	a = m.M
	am = tE
	goto dE
dF:
	tI = m.Env.PyObject_GetAttr(m, am, iu)
	a = m.M
	B = tI
	goto dG
dH:
	tK = m.G25
	if eE != tK {
		goto d6
	}
	tL = m.G25
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+44))
	tN = m.T0[tM].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dg = tN
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	if dg == 0 {
		bw = az
		goto g
	}
	goto dJ
d6:
	tO = m.G22
	if eE == tO {
		tP = m.G22
		tQ = *(*int32)(unsafe.Add(a, uint32(tP)+44))
		tR = m.T0[tQ].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dg = tR
		goto bg
	}
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[18])))
	tU = m.Env.PyObject_Format(m, B, tT)
	a = m.M
	dg = tU
	goto bg
dO:
	t4 = m.Env.PyObject_GetAttr(m, l0, iM)
	a = m.M
	aV = t4
	goto dP
a5:
	uZ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[6])))
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(u0)+72))
	if jC == 0 {
		goto d7
	}
	u1 = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, l0, jB)
	a = m.M
	ao = u1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	eR = 387
	if ao == 0 {
		c = aW
		d = eR
		goto a
	}
	u3 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[22])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(u4)+72))
	if jE == 0 {
		goto d9
	}
	u5 = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, ao, jD)
	a = m.M
	U = u5
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = U
	if U == 0 {
		c = aW
		d = eR
		goto a
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jF {
		goto bh
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jG
	if jG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	u7 = m.G23
	if U == u7 {
		goto bi
	}
	u8 = m.G24
	if U == u8 {
		goto bi
	}
	u9 = m.G5
	if U != u9 {
		goto eb
	}
bi:
	va = m.G23
	jJ = base.B2i32(U == va)
ec:
	jK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jK {
		goto bj
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jL
	if jL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jM
	vb = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[23])))
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if jJ == jM {
		goto ed
	}
	if dk == 0 {
		goto ee
	}
	vd = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	C = vd
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	dl = 0
	ct = 388
	if C == dl {
		c = dl
		d = ct
		goto a
	}
	vf = m.G5
	if C != vf {
		goto eg
	}
	vg = m.G1
	vh = m.G15
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	m.Env.PyErr_SetString(m, vi, vg+55479)
	a = m.M
	c = dl
	d = ct
	goto a
dQ:
	t8 = m.Env.PyObject_GetAttr(m, l0, iR)
	a = m.M
	Y = t8
	goto dR
a6:
	if iU == 0 {
		goto eh
	}
	ua = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if ua != 0 {
		ub = Fn548(m, Y, l1)
		a = m.M
		Z = ub
		goto a7
	}
eh:
	uc = Fn549(m, Y, l1)
	a = m.M
	Z = uc
	goto a7
dS:
	ug = m.Env.PyObject_GetAttr(m, Z, iZ)
	a = m.M
	eJ = ug
	goto dT
dU:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if i3 <= i4 {
		i5 = i4
		goto dV
	}
	rt = 0
	ru = bD
	rv = i3
	goto cY
dW:
	uo = m.Env.PyObject_GetAttr(m, l0, ja)
	a = m.M
	an = uo
	goto dX
dY:
	us = m.Env.PyObject_GetAttr(m, an, jc)
	a = m.M
	eK = us
	goto dZ
n:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bF
	if bF == 0 {
		c = bE
		d = cq
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ji {
		goto bk
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jj
	if jj != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bk:
	aX = bF
	goto d2
d0:
	uu = m.G25
	if eL != uu {
		goto ei
	}
	uv = m.G25
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+44))
	ux = m.T0[uw].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	bF = ux
	bG = T
	goto n
d1:
	*(*int32)(unsafe.Add(a, uint32(T))) = jg + 1
	jh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bF = jh
	bG = jh
	goto n
ei:
	uy = m.G22
	if eL == uy {
		uz = m.G22
		uA = *(*int32)(unsafe.Add(a, uint32(uz)+44))
		uB = m.T0[uA].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		bF = uB
		bG = T
		goto n
	}
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[18])))
	uE = m.Env.PyObject_Format(m, T, uD)
	a = m.M
	bF = uE
	bG = T
	goto n
d3:
	uG = m.G25
	if eM != uG {
		goto ej
	}
	uH = m.G25
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+44))
	uJ = m.T0[uI].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cr = uJ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cr
	if cr == 0 {
		c = bE
		d = cq
		goto a
	}
	dh = cr
	goto d5
ej:
	uK = m.G22
	if eM == uK {
		uL = m.G22
		uM = *(*int32)(unsafe.Add(a, uint32(uL)+44))
		uN = m.T0[uM].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		cr = uN
		goto bl
	}
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[18])))
	uQ = m.Env.PyObject_Format(m, l1, uP)
	a = m.M
	cr = uQ
	goto bl
d7:
	u2 = m.Env.PyObject_GetAttr(m, l0, jB)
	a = m.M
	ao = u2
	goto d8
d9:
	u6 = m.Env.PyObject_GetAttr(m, ao, jD)
	a = m.M
	U = u6
	goto ea
eb:
	jH = 0
	jI = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jI < jH {
		c = jH
		d = eR
		goto a
	}
	jJ = jI
	goto ec
O:
	c6 = 0
	E = l2
	F = dn
	G = c6
	H = jU
	I = jS
	J = c6
	K = c6
	L = c6
	N = c6
	goto c
l:
	q9 = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	d5 = *(*int32)(unsafe.Add(a, uint32(q9)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = bY
	if d5 == 0 {
		goto P
	}
	ra = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < ra {
		goto P
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = rb
	if rb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
P:
	if av == 0 {
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rc {
		goto Q
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rd
	if rd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Q:
	re = 0
	if aw == re {
		goto R
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < rf {
		goto R
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = rg
	if rg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	d6 = 0
	E = l2
	F = re
	G = au
	H = c5
	I = n
	J = d6
	K = d6
	L = d6
	N = d6
	goto c
o:
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bt == bu {
		goto S
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qC {
		goto S
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qD
	if qD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	if br == 0 {
		goto T
	}
	qE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qE {
		goto T
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qF
	if qF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
T:
	if bs == 0 {
		goto U
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qG {
		goto U
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qH
	if qH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
U:
	if bq == 0 {
		goto V
	}
	qI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qI {
		goto V
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qJ
	if qJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if bp == 0 {
		goto W
	}
	qK = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qK {
		goto W
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qL
	if qL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
W:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if d0 == 0 {
		goto X
	}
	qM = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qM {
		goto X
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qN
	if qN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
X:
	qO = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(qO)))
	z5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(qO))) = z5
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gI
	if ax == gI {
		goto ek
	}
	z6 = m.G5
	if ax != z6 {
		goto el
	}
ek:
	if ax == 0 {
		goto Y
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qP {
		goto Y
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qQ
	if qQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Y:
	qT = 0
	cd = qT
	gL = gI
	ce = qT
em:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cd
	Fn531(m, c3, b+144, b+140, b+136)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qU = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < qU {
		goto bm
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = qV
	if qV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bm:
	qW = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = gL
	if d1 == 0 {
		goto Z
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto Z
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
Z:
	if ce == 0 {
		goto aa
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qZ {
		goto aa
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = q0
	if q0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aa:
	if cd == 0 {
		goto ab
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < q1 {
		goto ab
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = q2
	if q2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d3 == 0 {
		goto bn
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if z7 == cf {
		goto bn
	}
	z8 = m.Env.PyException_SetTraceback(m, d3, cf)
	a = m.M
bn:
	d4 = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	*(*int32)(unsafe.Add(a, uint32(c3)+88)) = d3
	if d4 == 0 {
		goto ac
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q3 {
		goto ac
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q4
	if q4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ac:
	if d2 == 0 {
		goto ad
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < q5 {
		goto ad
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = q6
	if q6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ad:
	if cf == 0 {
		goto ae
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < q7 {
		goto ae
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = q8
	if q8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ae:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cg
	c5 = 394
	goto l
bo:
	dZ = 0
	bp = qB
	bq = dZ
	br = dZ
	bs = dZ
	bt = dZ
	goto o
af:
	qB = 0
	goto bo
bp:
	qA = 0
	bp = qy
	bq = qz
	br = qA
	bs = qA
	bt = Q
	goto o
bq:
	qx = 0
	qy = qx
	qz = qx
	goto bp
ag:
	qy = 0
	qz = gH
	goto bp
b:
	E = p
	F = q
	G = w
	H = r
	I = x
	J = s
	K = t
	L = u
	N = v
	goto c
p:
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qf
	zY = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[24])))
	zZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if qh == qf {
		goto en
	}
	z0 = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, l0, qg)
	a = m.M
	ag = z0
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	qi = 428
	if ag == 0 {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	qj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qj {
		qk = ag
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = qj + 1
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qk = z2
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qk
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[25])))
	ql = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, z4, b+160, int32(-2147483646), ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c2
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY == ql {
		goto ah
	}
	qm = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qm {
		goto ah
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = qn
	if qn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	qo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < qo {
		goto br
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = qp
	if qp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
br:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qq
	if c2 == qq {
		p = b5
		q = b6
		r = qi
		s = b7
		t = b8
		u = b9
		v = ca
		w = cb
		x = cc
		goto b
	}
	qr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qr {
		goto bs
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qs
	if qs != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	qt = m.G5
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < qu {
		qw = qt
		goto eq
	}
	qv = m.G5
	*(*int32)(unsafe.Add(a, uint32(qv))) = qu + 1
	qw = qv
eq:
	gT = qw
	gU = b5
	c8 = b6
	c9 = cb
	da = cc
	db = b7
	dc = b8
	dd = b9
	de = ca
	goto cZ
ed:
	if dk == 0 {
		goto er
	}
	zV = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, l0, dj)
	a = m.M
	bo = zV
es:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	qb = 426
	if bo == 0 {
		bw = qb
		goto g
	}
	qc = 0
	zX = m.Env.PyObject_SetItem(m, bo, l1, l2)
	a = m.M
	if zX < qc {
		c = qc
		d = qb
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qd {
		goto bt
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qe
	if qe != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bt:
	b4 = 0
	b5 = l2
	b6 = 0
	b7 = b4
	b8 = b4
	b9 = b4
	ca = b4
	cb = b4
	cc = b4
	goto p
ee:
	ve = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	C = ve
	goto ef
eg:
	vj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	vk = m.G9
	if vj != vk {
		goto et
	}
	vl = *(*int32)(unsafe.Add(a, uint32(C)))
	if vl != 1 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	aY = C
j:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	vn = m.Env.PyDict_SetItem(m, aY, l1, l2)
	a = m.M
	if vn < dn {
		c = dn
		d = ct
		goto a
	}
	vo = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[26])))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	vp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(vp)+72))
	if jT == 0 {
		goto ev
	}
	vq = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l0, jR)
	a = m.M
	V = vq
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = V
	jU = 390
	if V == 0 {
		goto O
	}
	jV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vs = m.G12
	if jV == vs {
		goto ex
	}
	vt = m.G29
	if jV != vt {
		goto ey
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	jW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = jW + 1
ez:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jX
	eU = jX
eA:
	jZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jZ {
		goto bu
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j0
	if j0 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bu:
	aZ = b + 164
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j1
	o = j1
	n = jS
q:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eU != 0 {
		goto eB
	}
	vv = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	vw = m.G12
	j2 = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	do = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if vv != vw {
		goto eC
	}
	if j2 <= do {
		goto r
	}
	vx = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(vx+do<<2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if j3 < 1073741824 {
		j5 = j3
		eX = eV
		goto bv
	}
	dp = eV
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dp
	vy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vy + 1
	au = dp
eD:
	if o == 0 {
		goto ai
	}
	or = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < or {
		goto ai
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = os
	if os != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+92))
	f9 = yQ
eE:
	bg = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bg == 0 {
		goto eF
	}
	yR = m.G5
	if bg != yR {
		goto eG
	}
eF:
	ot = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if ot != 0 {
		f9 = ot
		goto eE
	}
	ga = 0
	bY = ga
	av = ga
	aw = ga
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ow {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ow + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = au
	yT = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[11])))
	yU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oy == 0 {
		goto eJ
	}
	yV = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, l0, ox)
	a = m.M
	bZ = yV
eK:
	if bZ == 0 {
		goto eL
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yX = *(*int32)(unsafe.Add(a, uint32(gc)+4))
	yY = m.G28
	if yX == yY {
		goto eM
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dP = -2147483646
	aJ = yZ
	dQ = aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aJ
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oD = 0
	b1 = Fn345(m, y0, dQ, dP, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b1
	if aJ == oD {
		goto ak
	}
	oE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oE {
		goto ak
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oF
	if oF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oG {
		goto bx
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oH
	if oH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oI = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oI {
		goto by
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oJ
	if oJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if b1 != 0 {
		goto eN
	}
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oK
s:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o0
	dT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dT == o0 {
		goto al
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < o1 {
		goto al
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = o2
	if o2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
al:
	o3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	y1 = m.G35
	dU = 392
	if o4 == o3 {
		c5 = dU
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o4)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(y1)))
	if bh == aK {
		goto f
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(y2)+84))
	if o5&67108864 == 0 {
		goto eO
	}
	y3 = Fn541(m, bh, aK)
	a = m.M
	gl = y3
bz:
	if gl != 0 {
		goto f
	}
bA:
	zb = m.G15
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pa == 0 {
		c5 = dU
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(zb)))
	if bi == aL {
		goto f
	}
	zc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(zc)+84))
	if pb&67108864 == 0 {
		goto eP
	}
	zd = Fn541(m, bi, aL)
	a = m.M
	gq = zd
bB:
	if gq != 0 {
		goto f
	}
bC:
	zl = m.G44
	pg = *(*int32)(unsafe.Add(a, uint32(bX)+88))
	if pg == 0 {
		c5 = dU
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	af = *(*int32)(unsafe.Add(a, uint32(zl)))
	if aM == af {
		goto f
	}
	zm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(zm)+84))
	if ph&67108864 == 0 {
		goto eQ
	}
	zn = Fn541(m, aM, af)
	a = m.M
	gv = zn
bD:
	if gv == 0 {
		c5 = dU
		goto l
	}
f:
	po = m.G1
	Fn359(m, po+83099, 392, po+2146)
	a = m.M
	Fn531(m, bX, b+204, b+196, b+152)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pp = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < pp {
		cV = gw
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = pp + 1
	zu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cV = zu
eR:
	pq = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[3])))
	gx = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[27])))
	zw = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, zv, gx, zw)
	a = m.M
	if cW == 0 {
		goto eS
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pr {
		Q = cW
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = pr + 1
	Q = cW
bE:
	pu = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[3])))
	gy = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[28])))
	zB = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, zA, gy, zB)
	a = m.M
	if cX == 0 {
		goto eT
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pv {
		X = cX
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pv + 1
	X = cX
bF:
	py = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[3])))
	gz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[29])))
	zG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, zF, gz, zG)
	a = m.M
	if cY == 0 {
		goto eU
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pz {
		bj = cY
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = pz + 1
	bj = cY
bG:
	zK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	zL = m.G28
	if zK == zL {
		goto eV
	}
	b2 = X
	pG = -2147483647
	bk = 0
	pH = aZ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	zM = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[30])))
	if bl == 0 {
		pR = bj
		pS = b2
		pT = bk
		goto eX
	}
	pI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pI {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pI + 1
eY:
	gC = m.Env.PyObject_Vectorcall(m, b2, pH, pG, bl)
	a = m.M
	if bk == 0 {
		goto am
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pJ {
		goto am
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pK
	if pK != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
am:
	pL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pL {
		goto bH
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pM
	if pM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bH:
	pN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pN {
		goto bI
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pO
	if pO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bI:
	pP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pP {
		goto bJ
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pQ
	if pQ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bJ:
	if gC != 0 {
		goto eZ
	}
	gD = 0
	pR = gD
	pS = gD
	pT = gD
eX:
	bp = pR
	bq = pS
	br = 0
	bs = pT
	bt = Q
	goto o
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dm
	vm = m.G9
	cv = Fn345(m, vm, b+164, -2147483647, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	if cv == dm {
		c = dm
		d = ct
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jP {
		aY = cv
		goto j
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = jQ
	if jQ != 0 {
		aY = cv
		goto j
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	aY = cv
	goto j
eu:
	cu = m.Env.PyDict_Copy(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	if cu == 0 {
		c = dl
		d = ct
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(C)))
	if !(jN <= 1073741823) {
		aY = cu
		goto j
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jO
	if jO != 0 {
		aY = cu
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	aY = cu
	goto j
ev:
	vr = m.Env.PyObject_GetAttr(m, l0, jR)
	a = m.M
	V = vr
	goto ew
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	eT = m.Env.PyObject_GetIter(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eT
	if eT == 0 {
		goto O
	}
	vu = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(vu)+112))
	if jY == 0 {
		goto O
	}
	eU = jY
	goto eA
eL:
	oU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oU
	dR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dR == oU {
		goto an
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oV {
		goto an
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = oW
	if oW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
an:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oX
	dS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dS == oX {
		goto s
	}
	oY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < oY {
		goto s
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = oZ
	if oZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto s
bK:
	dO = 0
	E = l2
	F = op
	G = o
	H = oq
	I = n
	J = dO
	K = dO
	L = dO
	N = dO
	goto c
bL:
	op = 0
	oq = oo
	goto bK
r:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	j7 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < j7 {
		goto bM
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j8
	if j8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bM:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j9
	vC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[10])))
	vD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kb == j9 {
		goto e0
	}
	vE = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, l0, ka)
	a = m.M
	a0 = vE
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	kc = 396
	if a0 == 0 {
		oo = kc
		goto bL
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kd {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kd + 1
e2:
	vG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	e0 = 0
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[31])))
	vJ = m.Env.PyObject_VectorcallMethod(m, vI, b+160, int32(-2147483645), e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vJ
	Fn325(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ke = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < ke {
		goto bN
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = kf
	if kf != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
bN:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kg
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e == kg {
		op = e0
		oq = kc
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vK = m.G23
	if e == vK {
		goto bO
	}
	vL = m.G24
	if e == vL {
		goto bO
	}
	vM = m.G5
	if e != vM {
		goto e3
	}
bO:
	vN = m.G23
	kj = base.B2i32(e == vN)
e4:
	if kj != 0 {
		goto e5
	}
	kk = 0
	h = l2
	i = kk
	j = kk
e6:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	if f != 0 {
		goto e7
	}
	mb = 0
	E = h
	F = mb
	G = o
	H = 411
	I = n
	J = mb
	K = e
	L = i
	N = j
	goto c
eB:
	eY = m.T0[eU].(func(*base.Module, int32) int32)(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eY
	if eY != 0 {
		au = eY
		goto eD
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 == 0 {
		goto r
	}
	vz = m.G30
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = Fn383(m, j6, vA)
	a = m.M
	if vB == 0 {
		oo = jU
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bv:
	*(*int32)(unsafe.Add(a, uint32(eX))) = j5 + 1
	dp = eX
	goto bw
eC:
	if j2 <= do {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cw+do<<2+16)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j4 {
		dp = eW
		goto bw
	}
	j5 = j4
	eX = eW
	goto bv
e0:
	vF = m.Env.PyObject_GetAttr(m, l0, ka)
	a = m.M
	a0 = vF
	goto e1
d:
	f8 = 0
	E = l2
	F = ad
	G = o
	H = ae
	I = n
	J = f8
	K = e
	L = f8
	N = f8
	goto c
e3:
	kh = 0
	ki = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if kh <= ki {
		kj = ki
		goto e4
	}
	ad = kh
	ae = 397
	goto d
e:
	on = 0
	E = l2
	F = ac
	G = o
	H = 405
	I = n
	J = on
	K = e
	L = on
	N = dv
	goto c
h:
	E = a5
	F = be
	G = o
	H = bf
	I = n
	J = 0
	K = e
	L = aa
	N = dv
	goto c
ao:
	E = h
	F = D
	G = A
	H = f7
	I = g
	J = f
	K = e
	L = i
	N = j
	goto c
ap:
	dN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	Fn325(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn325(m, aI)
	a = m.M
	Fn325(m, f5)
	a = m.M
	Fn325(m, f6)
	a = m.M
	Fn325(m, f4)
	a = m.M
	Fn544(m, dN, b+136, b+140, b+144)
	a = m.M
	Fn531(m, dN, b+124, b+128, b+132)
	a = m.M
	ok = 418
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ol {
		goto bP
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = om
	if om != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bP:
	yK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	yL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	yM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn545(m, dN, yK, yL, yM)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	yO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn384(m, dN, yN, yO, yP)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	Fn545(m, aG, cS, cR, cT)
	a = m.M
	f7 = ok
	goto ao
e8:
	be = ma
	bf = 409
	goto h
e5:
	vO = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[32])))
	vP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vP)+72))
	if km == 0 {
		goto e9
	}
	vQ = m.T0[km].(func(*base.Module, int32, int32) int32)(m, e, kl)
	a = m.M
	bJ = vQ
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	e2 = 0
	e3 = 402
	if bJ == e2 {
		ad = e2
		ae = e3
		goto d
	}
	vS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[15])))
	vT = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if ko == 0 {
		goto fb
	}
	vU = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, bJ, kn)
	a = m.M
	e4 = vU
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e4
	if e4 == 0 {
		ad = e2
		ae = e3
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kp = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kp {
		goto bQ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = kq
	if kq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	vW = m.G23
	bK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if vW == bK {
		goto bR
	}
	vX = m.G24
	if bK == vX {
		goto bR
	}
	vY = m.G5
	if bK != vY {
		goto fd
	}
bR:
	vZ = m.G23
	dq = bK
	kt = base.B2i32(bK != vZ)
fe:
	ku = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ku {
		goto bS
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kv
	if kv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bS:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e6
	if kt == e6 {
		goto ff
	}
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kw
	v1 = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[33])))
	v2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(v2)+72))
	if ky == kw {
		goto fg
	}
	v3 = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, e, kx)
	a = m.M
	z = v3
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	dr = 0
	cx = 403
	if z == dr {
		ad = dr
		ae = cx
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v5 = m.G11
	if e7 != v5 {
		goto fi
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e8 {
		kA = e8
		goto fj
	}
	kz = e8 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = kz
	kA = kz
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z
	e9 = kA
	a1 = z
fk:
	if 1073741823 < e9 {
		goto bT
	}
	kB = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kB
	if kB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bT:
	kC = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = wj
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a1
	wk = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	kD = wk + 57
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kF = kE<<25>>31 + int32(uint32(kE)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kF
	bL = Fn512(m, b+160, 3, kD, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	if bL == 0 {
		ad = dr
		ae = cx
		goto d
	}
	kG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kG {
		goto bU
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kH
	if kH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bU:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	wl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wl
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	wm = m.G15
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = Fn345(m, wn, b+120, -2147483647, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ds
	kI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kI {
		goto bV
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kJ
	if kJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bV:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if kL == kK {
		ad = ds
		ae = cx
		goto d
	}
	dt = 0
	Fn394(m, kL, dt, dt, dt)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kM = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kM {
		goto bW
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = kN
	if kN != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ad = dt
	ae = cx
	goto d
e9:
	vR = m.Env.PyObject_GetAttr(m, e, kl)
	a = m.M
	bJ = vR
	goto fa
fb:
	vV = m.Env.PyObject_GetAttr(m, bJ, kn)
	a = m.M
	e4 = vV
	goto fc
fd:
	kr = 0
	ks = m.Env.PyObject_IsTrue(m, bK)
	a = m.M
	if ks < kr {
		ad = kr
		ae = e3
		goto d
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	dq = v0
	kt = base.B2i32(ks == 0)
	goto fe
ff:
	kO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kO
	kP = 0
	if kO == kP {
		a3 = e6
		a4 = kP
		goto k
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kQ
	wq = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[23])))
	wr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if kS == kQ {
		goto fl
	}
	ws = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, l0, kR)
	a = m.M
	cz = ws
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cz
	kT = 0
	if cz != 0 {
		goto fn
	}
	a3 = kT
	a4 = 0
k:
	Fn325(m, a4)
	a = m.M
	Fn325(m, a3)
	a = m.M
	ad = 0
	ae = 404
	goto d
fg:
	v4 = m.Env.PyObject_GetAttr(m, e, kx)
	a = m.M
	z = v4
	goto fh
fi:
	v6 = m.G25
	if e7 != v6 {
		goto fo
	}
	v7 = m.G25
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+44))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cy = v9
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	if cy == 0 {
		ad = dr
		ae = cx
		goto d
	}
	wh = *(*int32)(unsafe.Add(a, uint32(z)))
	e9 = wh
	a1 = cy
	goto fk
fo:
	wa = m.G22
	if e7 == wa {
		wb = m.G22
		wc = *(*int32)(unsafe.Add(a, uint32(wb)+44))
		wd = m.T0[wc].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		cy = wd
		goto bX
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[18])))
	wg = m.Env.PyObject_Format(m, z, wf)
	a = m.M
	cy = wg
	goto bX
fp:
	k4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < k4 {
		goto bY
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = k5
	if k5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bY:
	Fn325(m, aC)
	a = m.M
	Fn325(m, aB)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	k6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k6 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k6 + 1
fq:
	wF = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[11])))
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if k8 == 0 {
		goto fr
	}
	wH = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, l0, k7)
	a = m.M
	dw = wH
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = 0
	if dw == dx {
		ac = dx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	wJ = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aD
	if aD == 0 {
		ac = dx
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < k9 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = k9 + 1
ft:
	wK = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[36])))
	wM = m.Env.PyObject_VectorcallMethod(m, wL, b+160, int32(-2147483645), aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wM
	Fn325(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	la = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < la {
		goto bZ
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lb
	if lb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lc {
		goto b0
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ld
	if ld != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b0:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = le
	ap = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ap == le {
		ac = dx
		goto e
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	wN = m.G29
	if lf == wN {
		goto fu
	}
	wO = m.G12
	if lf != wO {
		goto fv
	}
	lg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if lg != 2 {
		cC = lg
		goto b1
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < li {
		lj = lh
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = li + 1
	wP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lj = wP
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dy
	fd = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < lk {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = lk + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fd
	cE = dy
b2:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lq = *(*int32)(unsafe.Add(a, uint32(fg)))
	if lq <= 1073741823 {
		goto fy
	}
	cF = b + 196
	a5 = cE
t:
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lI {
		goto b3
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = lJ
	if lJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b3:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lK
	aa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lK
	w4 = m.G23
	if aa == w4 {
		goto b4
	}
	w5 = m.G24
	if aa == w5 {
		goto b4
	}
	w6 = m.G5
	if aa != w6 {
		goto fz
	}
b4:
	w7 = m.G23
	lN = base.B2i32(aa == w7)
fA:
	if lN == 0 {
		goto fB
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[27])))
	aq = Fn344(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aq
	cH = 407
	if aq == cG {
		be = cG
		bf = cH
		goto h
	}
	a6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	if a6 == 0 {
		be = cG
		bf = cH
		goto h
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lO {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lO + 1
fC:
	xa = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(xa))) = aa
	xb = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[11])))
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(xc)+72))
	if lQ == 0 {
		goto fD
	}
	xd = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	a7 = xd
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	if a7 == 0 {
		be = cG
		bf = cH
		goto h
	}
	xf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	xg = m.G28
	if xf == xg {
		goto fF
	}
	a8 = aq
	dz = -2147483646
	dA = aZ
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	xh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	lV = 0
	xi = Fn345(m, a8, dA, dz, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xi
	xj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < lW {
		goto b5
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = lX
	if lX != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lY {
		goto b6
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lZ
	if lZ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b6:
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < l4 {
		goto b7
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = l5
	if l5 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b7:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if l7 == l6 {
		be = l3
		bf = cH
		goto h
	}
	dB = 0
	Fn394(m, l7, dB, dB, dB)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	l8 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < l8 {
		goto b8
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = l9
	if l9 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	be = dB
	bf = cH
	goto h
fl:
	wt = m.Env.PyObject_GetAttr(m, l0, kR)
	a = m.M
	cz = wt
	goto fm
fn:
	wu = m.G5
	if cz == wu {
		kU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kU + 16104
		wv = m.G4
		ww = *(*int32)(unsafe.Add(a, uint32(wv)))
		wx = m.Env.PyErr_Format(m, ww, kU+102649, b+48)
		a = m.M
		a3 = kT
		a4 = 0
		goto k
	}
	du = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[37])))
	a2 = Fn505(m, cz, du, wz, b+116, b+148)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	if a2 == du {
		a3 = du
		a4 = du
		goto k
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kV = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < kV {
		goto b9
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = kW
	if kW != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
b9:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cA
	Fn325(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	wA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = cA
	aC = cA
ca:
	wC = Fn502(m, a2, wB, b+156, b+204, b+200, wA)
	a = m.M
	switch wC + 1 {
	case 0:
		a3 = aB
		a4 = aC
		goto k
	case 1:
		goto fp
	default:
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aC == 0 {
		goto ar
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kX {
		goto ar
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kY
	if kY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ar:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kZ
	cB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aB == kZ {
		goto as
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k0 {
		goto as
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = k1
	if k1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k2
	k3 = Fn507(m, bM, l1)
	a = m.M
	if k2 <= k3 {
		goto fG
	}
	a3 = cB
	a4 = bM
	goto k
fH:
	a3 = cB
	a4 = bM
	goto k
fG:
	if k3 == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	wD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wE = m.Env.PyDict_SetItem(m, wD, bM, cB)
	a = m.M
	if wE == 0 {
		aB = cB
		aC = bM
		goto ca
	}
	goto fH
fr:
	wI = m.Env.PyObject_GetAttr(m, l0, k7)
	a = m.M
	dw = wI
	goto fs
cb:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	cF = lF
	a5 = lH
	goto t
fy:
	lD = lq + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lD
	lE = b + 196
	if lD != 0 {
		cF = lE
		a5 = cE
		goto t
	}
	lF = lE
	lG = fg
	lH = cE
	goto cb
fv:
	O = m.Env.PyObject_GetIter(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	if O != 0 {
		goto fI
	}
	ac = 0
	goto e
fJ:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cD
	lo = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lo {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lo + 1
fK:
	ff = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ff
	lp = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lp {
		cE = cD
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = lp + 1
	cE = cD
	goto b2
b1:
	if cC < 3 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	wQ = m.G1
	wR = m.G35
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, wQ+102482, b+64)
	a = m.M
	ac = 0
	goto e
fu:
	ll = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if ll == 2 {
		goto fJ
	}
	cC = ll
	goto b1
fL:
	fe = 0
	if cC < fe {
		ac = fe
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	lm = m.G1
	if cC == 1 {
		goto fM
	}
	ln = 21592
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm + ln
	wU = m.G35
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_Format(m, wV, lm+44210, b+80)
	a = m.M
	ac = fe
	goto e
fM:
	ln = 102944
	goto fN
fI:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	lr = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lr {
		goto cc
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ls
	if ls != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
cc:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	wX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(wX)+112))
	bN = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bN
	if bN == fi {
		lu = fi
		goto fO
	}
	lt = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lt
	if lt != 0 {
		goto fP
	}
	lu = 1
fO:
	lv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lv {
		goto cd
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lw
	if lw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cd:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	wY = Fn513(m)
	a = m.M
	if wY != 0 {
		ac = fk
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lu
	lx = m.G1
	if bN != 0 {
		goto fQ
	}
	ly = 21592
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx + ly
	wZ = m.G35
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_Format(m, w0, lx+44210, b+96)
	a = m.M
	ac = fk
	goto e
fP:
	lz = 0
	w2 = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	w3 = Fn514(m, w2, 2)
	a = m.M
	if w3 < lz {
		ac = lz
		goto e
	}
	lA = *(*int32)(unsafe.Add(a, uint32(O)))
	if lA <= 1073741823 {
		goto fS
	}
	cF = b + 152
	a5 = bN
	goto t
fQ:
	ly = 102944
	goto fR
fS:
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lB
	lC = b + 152
	if lB == 0 {
		lF = lC
		lG = O
		lH = bN
		goto cb
	}
	cF = lC
	a5 = bN
	goto t
fz:
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if lL <= lM {
		lN = lM
		goto fA
	}
	be = lL
	bf = 406
	goto h
fB:
	ma = 0
	xk = m.Env.PyObject_SetItem(m, n, l1, a5)
	a = m.M
	if xk < ma {
		goto e8
	}
	h = a5
	i = aa
	j = dv
	goto e6
fD:
	xe = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	a7 = xe
	goto fE
fF:
	fl = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fl
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lR {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lR + 1
fT:
	lS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = lS + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bO
	fm = 3
	fn = b + 160
	lT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lT {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lU
	if lU != 0 {
		a8 = bO
		dz = fm
		dA = fn
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a8 = bO
	dz = fm
	dA = fn
	goto aq
e7:
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mc
	xl = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[38])))
	xm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	me = *(*int32)(unsafe.Add(a, uint32(xm)+72))
	if me == mc {
		goto fV
	}
	xn = m.T0[me].(func(*base.Module, int32, int32) int32)(m, l0, md)
	a = m.M
	aE = xn
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aE
	dC = 0
	W = 412
	if aE == dC {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xp = m.G12
	if mf == xp {
		goto fX
	}
	xq = m.G29
	if mf != xq {
		goto fY
	}
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aE
	mg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < mg {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = mg + 1
fZ:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mh
	fq = mh
f0:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mj = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mj {
		goto ce
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mk
	if mk != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
ce:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ml
	mm = o
	g = n
	mn = ml
f1:
	mo = mm
	mp = mn
f2:
	k = mp
	l = mo
f3:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fq != 0 {
		goto f4
	}
	xs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	xt = m.G12
	mq = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if xs != xt {
		goto f5
	}
	if mq <= cI {
		goto u
	}
	xu = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(xu+cI<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if mr < 1073741824 {
		fu = fs
		mt = mr
		goto cf
	}
	dD = fs
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 1
	as = dD
f6:
	mZ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	xR = m.G29
	if mZ == xR {
		goto f7
	}
	xS = m.G12
	if mZ != xS {
		goto f8
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m0 != 2 {
		cN = m0
		goto ch
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < m2 {
		m3 = m1
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = m2 + 1
	xT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m3 = xT
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dJ
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m4 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m4 + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fH
	cP = dJ
ci:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	na = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if na <= 1073741823 {
		goto gb
	}
	cQ = b + 196
	D = cP
v:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nt
	if k == nt {
		goto at
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nu {
		goto at
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nv
	if nv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
at:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nw
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if l == nw {
		goto au
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nx {
		goto au
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ny
	if ny != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ya = m.G23
	if D == ya {
		goto cj
	}
	yb = m.G24
	if D == yb {
		goto cj
	}
	yc = m.G5
	if D != yc {
		goto gc
	}
cj:
	yd = m.G23
	nA = base.B2i32(D == yd)
gd:
	if nA == 0 {
		goto ge
	}
	ye = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ye != 0 {
		k = D
		l = A
		goto f3
	}
ge:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fP = yf
gf:
	ba = *(*int32)(unsafe.Add(a, uint32(fP)))
	if ba == 0 {
		goto gg
	}
	yg = m.G5
	if ba != yg {
		goto gh
	}
gg:
	nB = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if nB != 0 {
		fP = nB
		goto gf
	}
	fQ = 0
	cR = fQ
	cS = fQ
	cT = fQ
gi:
	nE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nE {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nE + 1
gj:
	yi = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[11])))
	yj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if nG == 0 {
		goto gk
	}
	yk = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l0, nF)
	a = m.M
	fS = yk
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fS
	if fS == 0 {
		nV = A
		goto ck
	}
	ym = *(*int32)(unsafe.Add(a, uint32(A)+4))
	yn = m.G28
	if ym == yn {
		goto gm
	}
	aH = 0
	bb = A
	dK = aZ
	dL = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	yo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yo
	nL = 0
	yp = Fn345(m, bb, dK, dL, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yp
	if aH == nL {
		goto aw
	}
	nM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nM {
		goto aw
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nN
	if nN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nO = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nO {
		goto cl
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nP
	if nP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nQ {
		goto cm
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nR
	if nR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cm:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	nS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if nS == fW {
		nV = fW
		goto ck
	}
	nT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nT {
		goto cn
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nU
	if nU != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	Fn325(m, cS)
	a = m.M
	Fn325(m, cR)
	a = m.M
	Fn325(m, cT)
	a = m.M
	mm = A
	g = nS
	mn = D
	goto f1
fV:
	xo = m.Env.PyObject_GetAttr(m, l0, md)
	a = m.M
	aE = xo
	goto fW
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	fp = m.Env.PyObject_GetIter(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fp
	if fp == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	xr = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(xr)+112))
	if mi == 0 {
		E = h
		F = dC
		G = o
		H = W
		I = n
		J = f
		K = e
		L = i
		N = j
		goto c
	}
	fq = mi
	goto f0
u:
	mv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mv {
		goto co
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mw
	if mw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
co:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mx
	xy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if xy == mx {
		goto gn
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = my
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[27])))
	ar = Fn344(m, xA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ar
	dE = 420
	if ar == my {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xB = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[11])))
	xC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if mA == 0 {
		goto gp
	}
	xD = m.T0[mA].(func(*base.Module, int32, int32) int32)(m, l0, mz)
	a = m.M
	fw = xD
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fw
	if fw == 0 {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	xG = m.G28
	if xF == xG {
		goto gr
	}
	a9 = ar
	dF = -2147483646
	dG = aZ
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	xH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xH
	xI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	mF = 0
	bQ = Fn345(m, a9, dG, dF, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, xJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mF
	fA = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mG = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mG {
		goto cp
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mH
	if mH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	mI = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mI {
		goto cq
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mJ
	if mJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cq:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mK
	if bQ == mK {
		p = h
		q = k
		r = dE
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fB = 0
	Fn394(m, bQ, fB, fB, fB)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mL {
		goto cr
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mM
	if mM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	p = h
	q = k
	r = dE
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f4:
	fv = m.T0[fq].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fv
	if fv != 0 {
		as = fv
		goto f6
	}
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto u
	}
	xv = m.G30
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = Fn383(m, mu, xw)
	a = m.M
	if xx == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cf:
	*(*int32)(unsafe.Add(a, uint32(fu))) = mt + 1
	dD = fu
	goto cg
f5:
	if mq <= cI {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aF+cI<<2+16)))
	ms = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ms {
		dD = ft
		goto cg
	}
	fu = ft
	mt = ms
	goto cf
gn:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mN
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[5])))
	cJ = Fn344(m, xL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	mO = 424
	if cJ == mN {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	xM = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	xN = m.G28
	if xM != xN {
		cL = 0
		dH = -2147483645
		dI = b + 160 | 4
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	mP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mP {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mP + 1
gs:
	mQ = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mQ {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = mQ + 1
gt:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fC
	fE = 4
	fF = b + 160
	mR = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < mR {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = mS
	if mS != 0 {
		cL = cK
		dH = fE
		dI = fF
		goto ay
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
	cL = cK
	dH = fE
	dI = fF
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	xO = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xP
	xQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mT = 0
	cM = Fn345(m, xQ, dI, dH, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cM
	Fn325(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mT
	fG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	mU = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < mU {
		goto cs
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mV
	if mV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cs:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mW
	if cM == mW {
		p = h
		q = k
		r = mO
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mX {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mY
	if mY != 0 {
		b5 = h
		b6 = k
		b7 = f
		b8 = e
		b9 = i
		ca = j
		cb = l
		cc = g
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	b5 = h
	b6 = k
	b7 = f
	b8 = e
	b9 = i
	ca = j
	cb = l
	cc = g
	goto p
gp:
	xE = m.Env.PyObject_GetAttr(m, l0, mz)
	a = m.M
	fw = xE
	goto gq
gr:
	fx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fx
	bP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mB {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mB + 1
gu:
	mC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mC {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mC + 1
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	fy = 3
	fz = b + 160
	mD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mD {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mE
	if mE != 0 {
		a9 = bP
		dF = fy
		dG = fz
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	a9 = bP
	dF = fy
	dG = fz
	goto ax
ct:
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
	cQ = nq
	D = ns
	goto v
gb:
	no = na + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = no
	np = b + 196
	if no != 0 {
		cQ = np
		D = cP
		goto v
	}
	nq = np
	nr = fJ
	ns = cP
	goto ct
f8:
	nb = m.Env.PyObject_GetIter(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nb
	if nb == 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nc = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nc {
		goto cu
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nd
	if nd != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cu:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fL
	ne = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x1 = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(x1)+112))
	bR = m.T0[fM].(func(*base.Module, int32) int32)(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bR
	if bR == fL {
		ng = fL
		goto gw
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nf = m.T0[fM].(func(*base.Module, int32) int32)(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nf
	if nf != 0 {
		goto gx
	}
	ng = 1
gw:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nh = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nh {
		goto cv
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ni
	if ni != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	x3 = Fn513(m)
	a = m.M
	if x3 != 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ng
	nj = m.G1
	if bR != 0 {
		goto gy
	}
	nk = 21592
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nj + nk
	x4 = m.G35
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_Format(m, x5, nj+44210, b+32)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gA:
	cO = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	m8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < m8 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = m8 + 1
gB:
	fI = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fI
	m9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < m9 {
		cP = cO
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = m9 + 1
	cP = cO
	goto ci
ch:
	if cN < 3 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xU = m.G1
	xV = m.G35
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+102482, b)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
f7:
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m5 == 2 {
		goto gA
	}
	cN = m5
	goto ch
gC:
	if cN < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cN
	m6 = m.G1
	if cN == 1 {
		goto gD
	}
	m7 = 21592
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m6 + m7
	xY = m.G35
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, m6+44210, b+16)
	a = m.M
	p = h
	q = k
	r = W
	s = f
	t = e
	u = i
	v = j
	w = l
	x = g
	goto b
gD:
	m7 = 102944
	goto gE
gx:
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x8 = m.T0[fM].(func(*base.Module, int32) int32)(m, x7)
	a = m.M
	x9 = Fn514(m, x8, 2)
	a = m.M
	if x9 < 0 {
		p = h
		q = k
		r = W
		s = f
		t = e
		u = i
		v = j
		w = l
		x = g
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nl = *(*int32)(unsafe.Add(a, uint32(fO)))
	if nl <= 1073741823 {
		goto gF
	}
	cQ = b + 200
	D = bR
	goto v
gy:
	nk = 102944
	goto gz
gF:
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nm
	nn = b + 200
	if nm == 0 {
		nq = nn
		nr = fO
		ns = bR
		goto ct
	}
	cQ = nn
	D = bR
	goto v
gc:
	nz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= nz {
		nA = nz
		goto gd
	}
	f7 = 413
	goto ao
gh:
	nC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nC {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = nC + 1
gG:
	fR = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	nD = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nD {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nD + 1
gH:
	yh = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cR = ba
	cS = fR
	cT = yh
	goto gi
gk:
	yl = m.Env.PyObject_GetAttr(m, l0, nF)
	a = m.M
	fS = yl
	goto gl
ck:
	P = 0
	Fn325(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	Fn325(m, P)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	yr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn325(m, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	Fn325(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = P
	ys = m.G35
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = Fn543(m, aG, yt)
	a = m.M
	if yu != 0 {
		goto cw
	}
	yv = m.G15
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = Fn543(m, aG, yw)
	a = m.M
	if yx != 0 {
		goto cw
	}
	yy = m.G44
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	nW = Fn543(m, aG, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(nW != 0)
	if nW != 0 {
		goto cx
	}
	Fn545(m, aG, cS, cR, cT)
	a = m.M
	f7 = 416
	goto ao
gm:
	bS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nH {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = nH + 1
gI:
	nI = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nI {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nI + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bT
	fT = 3
	fU = b + 160
	nJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nJ {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nK
	if nK != 0 {
		aH = bS
		bb = bT
		dK = fU
		dL = fT
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aH = bS
	bb = bT
	dK = fU
	dL = fT
	goto av
cx:
	nX = m.G1
	Fn359(m, nX+83099, 416, nX+2146)
	a = m.M
	Fn531(m, aG, b+196, b+192, b+200)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nY {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = nY + 1
gK:
	yA = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[28])))
	at = Fn344(m, yB)
	a = m.M
	if at != 0 {
		goto gL
	}
	of = 0
gM:
	f1 = 0
	f3 = of
	f4 = f1
	f5 = f1
	f6 = f1
	goto ap
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 1
	goto cx
gN:
	og = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < og {
		goto cy
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oh
	if oh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < oi {
		goto cz
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = oj
	if oj != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cz:
	yI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn325(m, yI)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	Fn325(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f2
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn545(m, aG, cS, cR, cT)
	a = m.M
	mo = A
	mp = D
	goto f2
gL:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[29])))
	bU = Fn344(m, yD)
	a = m.M
	if bU == 0 {
		fX = 0
		f3 = fX
		f4 = fX
		f5 = fX
		f6 = at
		goto ap
	}
	yE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	yF = m.G28
	if yE == yF {
		goto gO
	}
	n3 = -2147483647
	dM = 0
	bV = at
	n4 = aZ
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dM
	yG = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[30])))
	if bc == 0 {
		oc = bU
		od = dM
		oe = bV
		goto gQ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n5 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = n5 + 1
gR:
	bd = m.Env.PyObject_Vectorcall(m, bV, n4, n3, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bd
	Fn325(m, dM)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n6 {
		goto cA
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = n7
	if n7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cA:
	n8 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n8 {
		goto cB
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = n9
	if n9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cB:
	oa = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oa {
		goto cC
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ob
	if ob != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cC:
	if bd != 0 {
		goto gS
	}
	f0 = 0
	oc = f0
	od = f0
	oe = f0
gQ:
	f3 = 0
	f4 = oc
	f5 = od
	f6 = oe
	goto ap
gO:
	fY = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nZ {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nZ + 1
gT:
	n0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = n0 + 1
gU:
	n1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < n1 {
		goto cD
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = n2
	if n2 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cD:
	n3 = 2
	dM = fZ
	bV = fY
	n4 = b + 160
	goto gP
gS:
	yH = Fn550(m, f, bd)
	a = m.M
	if yH != -1 {
		goto gN
	}
	of = bd
	goto gM
eG:
	ou = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ou {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ou + 1
gV:
	gb = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ov {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ov + 1
gW:
	yS = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	bY = bg
	av = gb
	aw = yS
	goto eH
eJ:
	yW = m.Env.PyObject_GetAttr(m, l0, ox)
	a = m.M
	bZ = yW
	goto eK
eM:
	b0 = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < oz {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = oz + 1
gX:
	oA = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < oA {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = oA + 1
gY:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gd
	gf = 3
	gg = b + 160
	oB = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oB {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = oC
	if oC != 0 {
		dP = gf
		aJ = b0
		dQ = gg
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
	dP = gf
	aJ = b0
	dQ = gg
	goto aj
eN:
	oL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oL {
		goto cE
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oM
	if oM != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cE:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oN
	if av == oN {
		goto az
	}
	oO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	if bY == 0 {
		goto aA
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oQ {
		goto aA
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oR
	if oR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aA:
	if aw == 0 {
		o = au
		n = b1
		goto q
	}
	oS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oS {
		o = au
		n = b1
		goto q
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oT
	if oT != 0 {
		o = au
		n = b1
		goto q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	o = au
	n = b1
	goto q
eO:
	y4 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+84))
	if -1 < y5 {
		goto w
	}
	if -1 < o5 {
		goto w
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(bh)+84))
	if y6&1073741824 == 0 {
		goto w
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if y7&64 == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bh)+172))
	if gi == 0 {
		goto gZ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	if o6 < 1 {
		goto bA
	}
	o7 = o6
	gj = gi + 16
g0:
	y8 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if y8 == aK {
		goto f
	}
	o8 = o7 + -1
	if o8 == 0 {
		goto bA
	}
	o7 = o8
	gj = gj + 4
	goto g0
w:
	za = m.Env.PyErr_GivenExceptionMatches(m, bh, aK)
	a = m.M
	gl = za
	goto bz
gZ:
	gk = bh
g1:
	if gk == 0 {
		goto g2
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(gk)+128))
	if o9 != aK {
		gk = o9
		goto g1
	}
	goto f
g2:
	y9 = m.G20
	gl = base.B2i32(aK == y9)
	goto bz
eP:
	ze = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+84))
	if -1 < zf {
		goto x
	}
	if -1 < pb {
		goto x
	}
	zg = *(*int32)(unsafe.Add(a, uint32(bi)+84))
	if zg&1073741824 == 0 {
		goto x
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+87)))
	if zh&64 == 0 {
		goto x
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bi)+172))
	if gm == 0 {
		goto g3
	}
	pc = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if pc < 1 {
		goto bC
	}
	pd = pc
	gn = gm + 16
g4:
	zi = *(*int32)(unsafe.Add(a, uint32(gn)))
	if zi == aL {
		goto f
	}
	pe = pd + -1
	if pe == 0 {
		goto bC
	}
	pd = pe
	gn = gn + 4
	goto g4
x:
	zk = m.Env.PyErr_GivenExceptionMatches(m, bi, aL)
	a = m.M
	gq = zk
	goto bB
g3:
	gp = bi
g5:
	if gp == 0 {
		goto g6
	}
	pf = *(*int32)(unsafe.Add(a, uint32(gp)+128))
	if pf != aL {
		gp = pf
		goto g5
	}
	goto f
g6:
	zj = m.G20
	gq = base.B2i32(aL == zj)
	goto bB
eQ:
	zo = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+84))
	if -1 < zp {
		goto y
	}
	if -1 < ph {
		goto y
	}
	zq = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if zq&1073741824 == 0 {
		goto y
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if zr&64 == 0 {
		goto y
	}
	pi = 1
	if aM == af {
		cU = pi
		goto m
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if gr == 0 {
		goto g7
	}
	pj = *(*int32)(unsafe.Add(a, uint32(gr)+8))
	if 1 <= pj {
		goto g8
	}
	pn = 0
g9:
	gv = pn
	goto bD
y:
	zt = m.Env.PyErr_GivenExceptionMatches(m, aM, af)
	a = m.M
	gv = zt
	goto bD
m:
	pn = cU
	goto g9
g7:
	gu = aM
ha:
	if gu == 0 {
		goto hb
	}
	pm = *(*int32)(unsafe.Add(a, uint32(gu)+128))
	if pm != af {
		gu = pm
		goto ha
	}
	cU = pi
	goto m
g8:
	gs = gr + 16
	gt = pj + -1
hc:
	pk = *(*int32)(unsafe.Add(a, uint32(gs)))
	pl = base.B2i32(pk == af)
	if pk == af {
		cU = pl
		goto m
	}
	if gt != 0 {
		gs = gs + 4
		gt = gt + -1
		goto hc
	}
	cU = pl
	goto m
hb:
	zs = m.G20
	cU = base.B2i32(af == zs)
	goto m
eS:
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps == 0 {
		goto hd
	}
	zx = m.G17
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zz = m.Env.PyErr_GivenExceptionMatches(m, ps, zy)
	a = m.M
	if zz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hd:
	pt = Fn362(m, gx)
	a = m.M
	if pt == 0 {
		goto af
	}
	Q = pt
	goto bE
eT:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw == 0 {
		goto he
	}
	zC = m.G17
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = m.Env.PyErr_GivenExceptionMatches(m, pw, zD)
	a = m.M
	if zE == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
he:
	px = Fn362(m, gy)
	a = m.M
	if px == 0 {
		goto bq
	}
	X = px
	goto bF
eU:
	pA = m.Env.PyErr_Occurred(m)
	a = m.M
	if pA == 0 {
		goto hf
	}
	zH = m.G17
	zI = *(*int32)(unsafe.Add(a, uint32(zH)))
	zJ = m.Env.PyErr_GivenExceptionMatches(m, pA, zI)
	a = m.M
	if zJ == 0 {
		gH = X
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hf:
	pB = Fn362(m, gz)
	a = m.M
	if pB == 0 {
		gH = X
		goto ag
	}
	bj = pB
	goto bG
eV:
	gA = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < pC {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = pC + 1
hg:
	pD = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < pD {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = pD + 1
hh:
	pE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < pE {
		goto cF
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = pF
	if pF != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cF:
	b2 = gA
	pG = 2
	bk = gB
	pH = b + 160
	goto eW
eZ:
	bm = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bm == 0 {
		gE = 0
		bp = gE
		bq = gE
		br = gC
		bs = gE
		bt = Q
		goto o
	}
	zN = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	*(*int32)(unsafe.Add(a, uint32(zN))) = gC
	zO = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[11])))
	zP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if pV == 0 {
		goto hi
	}
	zQ = m.T0[pV].(func(*base.Module, int32, int32) int32)(m, l0, pU)
	a = m.M
	b3 = zQ
hj:
	if b3 == 0 {
		gH = bm
		goto ag
	}
	zS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	zT = m.G28
	if zS == zT {
		goto hk
	}
	aN = 0
	dV = -2147483646
	bn = Q
	dW = aZ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	p0 = 0
	zU = Fn345(m, bn, dW, dV, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zU
	if aN == p0 {
		goto aC
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < p1 {
		goto aC
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = p2
	if p2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	p3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p3 {
		goto cG
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p4
	if p4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cG:
	p5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < p5 {
		goto cH
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = p6
	if p6 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cH:
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cI
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cI:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c1 == 0 {
		goto af
	}
	dX = 0
	Fn394(m, c1, dX, dX, dX)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < p9 {
		goto cJ
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qa
	if qa != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	qB = dX
	goto bo
hi:
	zR = m.Env.PyObject_GetAttr(m, l0, pU)
	a = m.M
	b3 = zR
	goto hj
hk:
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < pW {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = pW + 1
hl:
	pX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pX {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = pX + 1
hm:
	gF = 3
	gG = b + 160
	pY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pY {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pZ
	if pZ != 0 {
		aN = c0
		dV = gF
		bn = cZ
		dW = gG
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aN = c0
	dV = gF
	bn = cZ
	dW = gG
	goto aB
er:
	zW = m.Env.PyObject_GetAttr(m, l0, dj)
	a = m.M
	bo = zW
	goto es
en:
	z1 = m.Env.PyObject_GetAttr(m, l0, qg)
	a = m.M
	ag = z1
	goto eo
el:
	gJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < qR {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = qR + 1
hn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if c4 != 0 {
		goto ho
	}
	gK = 0
cK:
	cd = gK
	gL = ax
	ce = gJ
	goto em
ho:
	qS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qS {
		gK = c4
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qS + 1
	gK = c4
	goto cK
cW:
	gM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < rh {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = rh + 1
hp:
	ri = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ri {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = ri + 1
hq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gN
	gP = 4
	gQ = b + 160
	rj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < rj {
		d8 = gQ
		d9 = gP
		goto z
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = rk
	if rk != 0 {
		d8 = gQ
		d9 = gP
		goto z
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	d8 = gQ
	d9 = gP
	goto z
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eg = gR
	eh = l2
	goto c0
}
func Fn4406(m *base.Module, l0 int32) int32 {
	a := m.M
	var bg, Ea, b, Eb, kU, Ec, Ed, Ee, kV, kW, ez, cd, kX, kY, kZ, k0 int32
	var k1, k2, fU, Ef, Eg, Eh, Ei, fV, k3, fW, k4, Ej, fX, Ek, fY, El int32
	var k5, fZ, k6, k7, f0, k8, k9, f1, Q, cG, la, lb, f2, Em, En, ce int32
	var eA, bh, Eo, Ep, lc, ld, Eq, le, lf, f3, cH, Er, Es, f4, eB, f5 int32
	var f6, eC, eD, f7, f8, eE, f9, Et, Eu, lg, lh, eF, Ev, eG, li, lj int32
	var Ew, lk, ll, ga, eH, lm, Ex, ln, lo, gb, lp, lq, lr, ls, lt, gc int32
	var Ey, Ez, EA, lu, cI, eI, EB, EC, ED, lv, lw, EE, lx, cJ, ly, lz int32
	var lA, lB, EF, EG, lC, EH, gd, EI, EJ, lD, EK, cK, cL, lE, lF, lG int32
	var lH, lI, EL, lJ, EM, EN, ge, lK, EO, lL, EP, EQ, ER, lM, gf, ES int32
	var ET, EU, EV, gg, EW, EX, lN, lO, EY, EZ, lP, E0, lQ, E1, lR, E2 int32
	var lS, E3, lT, E4, lU, E5, lV, E6, lW, E7, lX, E8, lY, E9, lZ, Fa int32
	var l1, F, Fb, eJ, Fc, Fd, eK, l2, l3, Fe, Ff, Fg, gh, l4, l5, cM int32
	var Fh, Fi, eL, l6, l7, Fj, Fk, Fl, gi, l8, l9, cN, Fm, Fn, eM, ma int32
	var mb, Fo, Fp, Fq, gj, mc, md, cO, Fr, Fs, eN, me, mf, Ft, Fu, Fv int32
	var gk, mg, mh, eO, Fw, Fx, eP, mi, mj, Fy, Fz, FA, gl, mk, ml, eQ int32
	var FB, FC, eR, mm, mn, FD, FE, FF, gm, mo, mp, eS, cP, mq, FG, FH int32
	var gn, mr, FI, FJ, FK, gp, ms, mt, mu, mv, mw, gq, FL, mx, FM, FN int32
	var my, mz, FO, FP, FQ, FR, cQ, FS, mA, FT, FU, FV, eT, FW, FX, FY int32
	var FZ, mB, F0, F1, F2, F3, gr, F4, F5, F6, mC, F7, F8, F9, Ga, Gb int32
	var cR, mD, Gc, Gd, mE, cf, mF, Ge, Gf, Gg, mG, mH, mI, mJ, mK, gs int32
	var Gh, mL, Gi, Gj, mM, mN, mO, mP, Gk, Gl, Gm, Gn, eU, cS, Go, eV int32
	var Gp, Gq, Gr, Gs, eW, Gt, Gu, Gv, Gw, mQ, Gx, Gy, Gz, GA, gt, GB int32
	var GC, GD, gu, GE, GF, GG, GH, GI, cT, mR, GJ, GK, gv, gw, mS, GL int32
	var GM, GN, gx, mT, mU, mV, mW, mX, gy, GO, mY, GP, GQ, mZ, m0, GR int32
	var GS, GT, GU, cU, GV, cV, GW, GX, GY, GZ, eX, G4, G9, Ha, Hb, m1 int32
	var Hc, Hd, He, Hf, gz, Hg, Hh, Hi, gA, Hj, Hk, Hl, Hm, Hn, cW, m2 int32
	var Ho, gB, Hp, bi, Hq, m3, gC, Hr, Hs, Ht, gD, m4, m5, m6, m7, m8 int32
	var m9, na, gE, Hu, nb, Hv, Hw, nc, nd, ne, nf, Hx, Hy, Hz, HA, cX int32
	var cg, HB, eY, HC, HD, HE, HF, eZ, HG, HH, HI, HJ, ng, HK, HL, HM int32
	var HN, gF, HO, HP, HQ, gG, HR, HS, HT, HU, HV, HW, HX, cY, HY, nh int32
	var HZ, ni, H0, H1, gH, gI, nj, nk, nl, H2, H3, H4, nm, gJ, nn, no int32
	var gK, gL, np, H5, H6, H7, H8, gM, nq, nr, ns, nt, nu, H9, Ia, Ib int32
	var Ic, e0, nv, Id, Ie, If, Ig, Ih, Ii, cZ, Ij, nw, Ik, nx, Il, Im int32
	var gN, am, ny, gO, nz, nA, nB, In, Io, Ip, nC, gP, nD, nE, c0, Iq int32
	var Ir, gQ, e1, nF, nG, Is, It, Iu, gR, nH, nI, Iv, Iw, aK, nJ, Ix int32
	var Iy, Iz, IA, nK, IB, e2, nL, nM, nN, IC, ID, gS, e3, nO, nP, IE int32
	var IF, IG, gT, nQ, nR, nS, IH, II, c1, IJ, nT, IK, nU, IL, IM, gU int32
	var gV, nV, nW, gW, IN, R, IO, IP, nX, gX, nY, nZ, e4, IQ, IR, gY int32
	var e5, n0, n1, IS, IT, IU, gZ, n2, n3, n4, n5, IV, IW, IX, IY, IZ int32
	var I0, aL, g0, I1, I2, I3, I4, n6, I5, e6, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, g1, ol, om, I6, I7, I8, g2, on int32
	var oo, e7, I9, Ja, g3, g4, Jb, Jc, op, g5, oq, or, g6, Jd, os, Je int32
	var Jf, Jg, Jh, aM, ot, Ji, ou, Jj, ov, Jk, Jl, an, ow, ox, oy, oz int32
	var Jm, Jn, oA, Jo, oB, oC, e8, oD, Jp, c2, oE, oF, c3, oG, Jq, Jr int32
	var Js, Jt, g7, oH, oI, oJ, Ju, Jv, g8, aN, oK, Jw, Jx, oL, g9, oM int32
	var oN, Jy, Jz, c4, oO, oP, JA, JB, JC, ha, oQ, oR, oS, JD, JE, bj int32
	var c5, JF, JG, JH, JI, oT, oU, c6, e9, oV, fa, JJ, JK, hb, JL, JM int32
	var oW, hc, oX, oY, JN, JO, fb, oZ, JP, c7, o0, o1, o2, o3, JQ, JR int32
	var JS, JT, hd, o4, o5, he, hf, JU, JV, JW, JX, x, JY, JZ, J0, J1 int32
	var J2, J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh int32
	var Ki, Kj, hg, o6, o7, Kk, Kl, Km, hh, o8, o9, pa, Kn, Ko, pb, ch int32
	var pc, Kp, pd, fc, fd, S, hi, pe, pf, pg, hj, ph, pi, Kq, pj, bk int32
	var hk, Kr, Ks, Kt, fe, pk, pl, pm, Ku, Kv, Kw, hl, Kx, pn, po, pp int32
	var Ky, Kz, KA, KB, hm, pq, pr, ps, pt, hn, pu, pv, c8, pw, px, ff int32
	var KC, KD, ci, fg, py, pz, pA, bl, pB, ao, pC, pD, ho, ap, hp, pE int32
	var KE, KF, hq, hr, pF, KG, KH, KI, fh, pG, pH, pI, KJ, KK, KL, hs int32
	var KM, pJ, KN, KO, KP, KQ, ht, pK, pL, hu, pM, pN, pO, pP, pQ, pR int32
	var KR, KS, pS, K, pT, pU, pV, pW, fi, fj, fk, KT, aq, hv, KU, pX int32
	var KV, KW, hw, KX, KY, KZ, pY, pZ, K0, K1, K2, K3, bm, K4, p0, K5 int32
	var K6, K7, p1, p2, hx, p3, p4, p5, p6, hy, p7, p8, p9, K8, K9, qa int32
	var ar, qb, qc, fl, fm, qd, qe, hz, La, ad, hA, Lb, qf, Lc, Ld, bn int32
	var Le, hB, Lf, Lg, Lh, fn, qg, qh, qi, Li, Lj, Lk, hC, Ll, qj, qk int32
	var Lm, Ln, Lo, Lp, hD, ql, qm, qn, qo, qp, qq, hE, qr, qs, c9, Lq int32
	var Lr, fo, as, hF, qt, at, qu, qv, hG, au, hH, qw, Ls, Lt, hI, hJ int32
	var qx, Lu, Lv, Lw, fp, qy, qz, qA, Lx, Ly, Lz, hK, LA, qB, LB, LC int32
	var LD, LE, hL, qC, qD, hM, qE, qF, qG, qH, qI, qJ, LF, LG, qK, L int32
	var qL, qM, qN, qO, hN, hO, hP, LH, aO, hQ, LI, qP, LJ, LK, hR, LL int32
	var LM, LN, qQ, qR, LO, LP, LQ, LR, bo, LS, qS, LT, LU, LV, qT, qU int32
	var hS, qV, qW, qX, qY, hT, qZ, q0, hU, da, LW, LX, LY, LZ, hV, L0 int32
	var q1, q2, L3, L4, L6, Ma, hW, q3, q4, hX, db, Mb, Mc, Md, Me, hY int32
	var Mf, q5, q6, Mg, Mh, Mi, Mj, hZ, q7, q8, h0, dc, Mk, Ml, Mm, Mn int32
	var h1, Mo, q9, ra, Mp, Mq, Mr, Ms, h2, rb, rc, h3, dd, Mt, Mu, Mv int32
	var Mw, h4, Mx, rd, re, My, Mz, MA, MB, h5, rf, rg, h6, de, MC, MD int32
	var ME, MF, h7, MG, MH, fq, MI, MJ, rh, h8, h9, MK, ML, ri, ia, MM int32
	var MN, fr, rj, MO, MP, MQ, ib, rk, rl, ic, df, MR, MS, MT, MU, id int32
	var MV, MW, rm, ie, rn, MX, ro, rp, rq, MY, MZ, M0, ig, rr, rs, ih int32
	var dg, M1, M2, M3, M4, ii, M5, rt, ru, M6, M7, M8, M9, ij, rv, rw int32
	var ik, dh, Na, Nb, Nc, Nd, il, Ne, rx, ry, Nf, Ng, Nh, Ni, im, rz int32
	var rA, in, di, Nj, Nk, Nl, Nm, io, Nn, rB, rC, No, Np, Nq, Nr, ip int32
	var rD, rE, rF, iq, dj, ir, Ns, Nt, Nu, Nv, dk, Nw, rG, Nx, Ny, Nz int32
	var aP, NA, is, rH, it, rI, rJ, rK, rL, NB, NC, ND, rM, rN, rO, rP int32
	var av, NE, NF, NG, NH, rQ, dl, NI, NJ, NK, NL, iu, NM, NN, dm, rR int32
	var rS, NO, NP, NQ, NR, iv, rT, rU, rV, NS, NT, iw, dn, NU, NV, rW int32
	var ix, rX, rY, iy, iz, iA, NW, NX, NY, NZ, do, N0, rZ, N1, N2, N3 int32
	var aQ, N4, iB, r0, iC, r1, r2, r3, r4, N5, N6, N7, r5, r6, r7, dp int32
	var N8, r8, N9, Oa, Ob, bp, Oc, r9, Od, Oe, Of, sa, sb, sc, sd, se int32
	var aw, Og, Oh, Oi, Oj, sf, dq, Ok, Ol, Om, On, iD, Oo, Op, dr, sg int32
	var sh, Oq, Or, Os, Ot, iE, si, sj, sk, iF, ds, iG, Ou, Ov, Ow, Ox int32
	var dt, Oy, sl, Oz, OA, OB, aR, OC, iH, sm, iI, sn, so, sp, sq, OD int32
	var OE, OF, sr, ss, st, su, ax, OG, OH, OI, OJ, sv, du, OK, OL, OM int32
	var ON, iJ, OO, OP, dv, sw, sx, OQ, OR, OS, OT, iK, sy, sz, iL, dw int32
	var OU, OV, OW, OX, iM, OY, sA, sB, OZ, O0, O1, O2, iN, sC, sD, iO int32
	var dx, O3, O4, O5, O6, iP, O7, O8, sE, iQ, sF, O9, sG, sH, sI, Pa int32
	var Pb, Pc, iR, sJ, sK, iS, dy, Pd, Pe, Pf, Pg, iT, Ph, Pi, fs, Pj int32
	var Pk, sL, iU, iV, Pl, Pm, sM, iW, Pn, Po, ft, sN, Pp, Pq, Pr, iX int32
	var sO, sP, sQ, Ps, Pt, dz, Pu, sR, Pv, sS, Pw, Px, bq, Z, sT, iY int32
	var sU, sV, Py, Pz, sW, sX, sY, sZ, iZ, s0, s1, s2, s3, s4, s5, PA int32
	var br, PB, s6, PC, PD, PE, s7, s8, s9, ta, tb, PF, bs, PG, tc, PH int32
	var PI, PJ, td, te, tf, tg, dA, PK, th, PL, PM, PN, bt, PO, ti, PP int32
	var PQ, PR, tj, tk, tl, tm, dB, PS, tn, PT, PU, PV, bu, PW, to, PX int32
	var PY, PZ, tp, tq, tr, ts, dC, P0, tt, P1, P2, P3, bv, P4, tu, P5 int32
	var P6, P7, tv, tw, tx, P8, P9, dD, Qa, ty, Qb, tz, Qc, Qd, i0, i1 int32
	var tA, tB, i2, Qe, Qf, dE, Qg, tC, Qh, tD, Qi, Qj, bw, i3, tE, tF int32
	var i4, Qk, Ql, dF, Qm, tG, Qn, tH, Qo, Qp, T, i5, tI, tJ, tK, Qq int32
	var Qr, dG, Qs, tL, Qt, tM, Qu, Qv, aS, i6, tN, tO, i7, i8, i9, Qw int32
	var Qx, ja, tP, tQ, tR, Qy, Qz, tS, tT, tU, QA, QB, tV, tW, tX, QC int32
	var QD, tY, tZ, t0, jb, QE, QF, aT, QG, t1, QH, t2, QI, QJ, bx, t3 int32
	var t4, t5, QK, E, t6, jc, t7, t8, t9, ua, QL, QM, QN, QO, ub, uc int32
	var ud, by, ue, jd, QP, QQ, aU, QR, uf, QS, ug, QT, QU, ay, uh, ui int32
	var QV, QW, aV, QX, uj, QY, uk, QZ, Q0, je, ul, um, un, Q1, uo, up int32
	var uq, jf, ur, us, ut, uu, Q2, uv, Q3, Q4, Q5, Q6, dH, Q7, uw, Q8 int32
	var ux, Q9, Ra, az, jg, uy, uz, uA, Rb, Rc, dI, Rd, uB, Re, uC, Rf int32
	var Rg, bz, uD, uE, jh, uF, uG, uH, uI, uJ, uK, uL, uM, Rh, Ri, dJ int32
	var uN, aa, uO, Rj, Rk, Rl, uP, uQ, dK, fu, Rm, Rn, ae, Ro, Rp, Rq int32
	var Rr, uR, uS, uT, uU, Rs, Rt, uV, Ru, Rv, uW, cj, uX, Rw, Rx, Ry int32
	var uY, uZ, ji, af, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK int32
	var dL, RL, u0, RM, RN, RO, aA, RP, RQ, jj, u1, dM, u2, u3, RR, RS int32
	var RT, u4, u5, jk, jl, RU, RV, aW, RW, RX, aX, RY, u6, RZ, u7, R0 int32
	var R1, u8, u9, va, vb, vc, vd, ve, dN, R2, vf, R3, R4, R5, bA, R6 int32
	var vg, R7, R8, R9, vh, vi, jm, dO, Sa, vj, Sb, Sc, Sd, ab, Se, jn int32
	var Sf, Sg, vk, Sh, Si, vl, Sj, Sk, vm, Sl, Sm, Sn, vn, vo, vp, dP int32
	var So, vq, Sp, Sq, Sr, bB, Ss, vr, St, Su, Sv, vs, vt, vu, dQ, Sw int32
	var vv, Sx, Sy, Sz, bC, SA, vw, SB, SC, SD, vx, vy, vz, dR, SE, vA int32
	var SF, SG, SH, bD, SI, vB, SJ, SK, SL, vC, vD, vE, dS, SM, vF, SN int32
	var SO, SP, bE, SQ, vG, SR, SS, ST, vH, vI, vJ, dT, SU, vK, SV, SW int32
	var SX, aY, SY, SZ, jo, vL, vM, S0, S1, S2, vN, vO, vP, dU, S3, vQ int32
	var S4, S5, S6, aZ, S7, S8, jp, vR, vS, S9, Ta, Tb, vT, vU, vV, Tc int32
	var Td, a0, Te, vW, Tf, vX, Tg, Th, Ti, Tj, vY, vZ, v0, v1, Tk, Tl int32
	var a1, Tm, v2, Tn, v3, To, Tp, Tq, Tr, v4, v5, v6, jq, ac, Ts, Tt int32
	var bF, Tu, Tv, v7, ck, Tw, Tx, v8, v9, wa, wb, wc, wd, j, Ty, Tz int32
	var TA, TB, jr, we, wf, js, wg, TC, TD, TE, wh, wi, wj, aB, TF, TG int32
	var ag, TH, TI, TJ, TK, wk, wl, wm, wn, wo, TL, TM, bG, TN, TO, wp int32
	var jt, TP, TQ, bH, wq, wr, ws, ju, wt, wu, wv, TR, TS, jv, TT, TU int32
	var TV, ww, jw, wx, wy, wz, wA, TW, TX, bI, wB, jx, TY, TZ, bJ, wC int32
	var wD, jy, wE, wF, wG, T1, T2, jz, wH, T3, T4, T5, jA, wI, wJ, wK int32
	var wL, wM, T6, T7, ah, T8, T9, Ua, Ub, wN, wO, wP, wQ, wR, Uc, Ud int32
	var bK, Ue, Uf, wS, jB, Ug, Uh, bL, wT, wU, wV, jC, wW, wX, wY, Ui int32
	var Uj, jD, Uk, Ul, Um, jE, wZ, w0, w1, w2, w3, Un, Uo, ai, Up, Uq int32
	var Ur, Us, w4, w5, w6, w7, w8, Ut, Uu, bM, Uv, Uw, w9, jF, Ux, Uy int32
	var bN, xa, xb, jG, xc, xd, xe, Uz, UA, jH, xf, UB, UC, UD, jI, xg int32
	var xh, xi, xj, xk, UE, UF, aj, UG, UH, UI, UJ, xl, xm, xn, xo, xp int32
	var UK, UL, bO, UM, UN, xq, jJ, UO, UP, bP, xr, xs, xt, jK, xu, xv int32
	var xw, UQ, UR, jL, xx, US, UT, UU, jM, xy, xz, xA, xB, xC, dV, UV int32
	var xD, UW, UX, UY, bQ, UZ, xE, U0, U1, U2, xF, xG, xH, xI, dW, U3 int32
	var xJ, U4, U5, U6, a2, U7, U8, jN, xK, xL, U9, Va, Vb, xM, xN, xO int32
	var xP, dX, Vc, xQ, Vd, Ve, Vf, bR, Vg, xR, Vh, Vi, Vj, xS, xT, xU int32
	var xV, dY, Vk, xW, Vl, Vm, Vn, a3, Vo, Vp, jO, xX, xY, Vq, Vr, Vs int32
	var xZ, x0, x1, x2, dZ, Vt, x3, Vu, Vv, Vw, bS, Vx, x4, Vy, Vz, VA int32
	var x5, x6, x7, x8, d0, VB, x9, VC, VD, VE, bT, VF, ya, VG, VH, VI int32
	var yb, yc, yd, ye, d1, VJ, yf, VK, VL, VM, a4, VN, VO, jP, yg, yh int32
	var VP, VQ, VR, yi, yj, yk, yl, d2, VS, ym, VT, VU, VV, bU, VW, yn int32
	var VX, VY, VZ, yo, yp, yq, yr, d3, V0, ys, V1, V2, V3, bV, V4, yt int32
	var V5, V6, V7, yu, yv, yw, yx, d4, V8, yy, V9, Wa, Wb, bW, Wc, yz int32
	var Wd, We, Wf, yA, yB, yC, yD, aC, Wg, Wh, Wi, Wj, yE, d5, Wk, Wl int32
	var Wm, Wn, jQ, Wo, Wp, d6, yF, yG, Wq, Wr, Ws, Wt, jR, yH, yI, yJ int32
	var yK, Wu, Wv, d7, d8, yL, bX, Ww, Wx, cl, yM, cm, Wy, Wz, cn, yN int32
	var yO, yP, yQ, yR, yS, WA, jS, WB, WC, WD, yT, yU, WE, WF, d9, co int32
	var WG, WH, bY, jT, cp, WI, WJ, cq, yV, yW, yX, yY, yZ, y0, WK, WL int32
	var WM, WN, y1, y2, y3, y4, y5, WO, WP, WQ, WR, jU, y6, y7, y8, WS int32
	var WT, a5, y9, WU, WV, WW, WX, za, zb, WY, fv, zc, zd, ze, zf, zg int32
	var WZ, W0, zh, ea, eb, W1, W2, bZ, zi, cr, W3, W4, W5, b0, jV, zj int32
	var zk, zl, zm, zn, zo, W6, W7, cs, zp, zq, W8, W9, Xa, zr, zs, zt int32
	var zu, ec, zv, fw, Xb, Xc, ak, Xd, Xe, Xf, Xg, zw, zx, zy, zz, zA int32
	var Xh, Xi, jW, a6, Xj, Xk, b1, zB, ct, Xl, Xm, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, Xn, Xo, cu, Xp, Xq, Xr, Xs, zL, zM, zN, jX, zO int32
	var zP, Xt, Xu, a7, zQ, Xv, Xw, Xx, Xy, zR, zS, Xz, fx, zT, zU, zV int32
	var zW, zX, XA, XB, zY, ed, ee, XC, XD, b2, zZ, cv, XE, XF, XG, b3 int32
	var jY, z0, z1, z2, z3, z4, z5, XH, XI, cw, z6, z7, XJ, XK, XL, z8 int32
	var z9, Aa, Ab, ef, Ac, fy, XM, XN, al, XO, XP, XQ, XR, Ad, Ae, Af int32
	var Ag, Ah, XS, XT, jZ, a8, XU, XV, b4, Ai, cx, XW, XX, Aj, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, XY, XZ, cy, X0, X1, X2, X3, As, At, Au int32
	var j0, Av, Aw, Ax, eg, X4, X5, X6, X7, j1, X8, Ay, Az, X9, Ya, Yb int32
	var Yc, j2, AA, AB, AC, j3, a9, j4, Yd, Ye, Yf, Yg, eh, Yh, AD, Yi int32
	var Yj, Yk, aD, Yl, Ym, j5, AE, j6, AF, j7, AG, AH, AI, AJ, Yn, Yo int32
	var Yp, AK, AL, AM, AN, cz, Yq, Yr, cA, Ys, Yt, AO, AP, AQ, AR, Yu int32
	var Yv, cB, Yw, Yx, Yy, AS, AT, Yz, YA, ba, YB, AU, YC, AV, YD, YE int32
	var j8, AW, AX, YF, j9, AY, YG, YH, AZ, cC, ka, A0, A1, A2, A3, YI int32
	var YJ, YK, A4, A5, A6, YL, YM, bb, YN, A7, YO, A8, YP, YQ, kb, A9 int32
	var Ba, Bb, Bc, Bd, kc, YR, Be, YS, YT, Bf, Bg, kd, Bh, Bi, Bj, YU int32
	var YV, ei, YW, Bk, YX, Bl, YY, YZ, aE, ke, Bm, kf, Bn, Bo, Bp, Bq int32
	var Br, Bs, Y0, Bt, Y1, Y2, Bu, Bv, Bw, Bx, Y3, Y4, bc, Y5, By, Y6 int32
	var Bz, Y7, Y8, kg, BA, BB, BC, BD, BE, kh, Y9, BF, Za, Zb, BG, BH int32
	var ki, BI, BJ, kj, ej, Zc, Zd, Ze, Zf, kk, Zg, BK, BL, Zh, Zi, Zj int32
	var Zk, kl, BM, BN, Zl, Zm, bd, BO, Zn, Zo, Zp, Zq, BP, BQ, Zr, fz int32
	var BR, BS, BT, BU, Zs, Zt, km, Zu, Zv, Zw, kn, BV, BW, BX, Zx, Zy int32
	var ek, Zz, BY, ZA, BZ, ZB, ZC, b5, ko, B0, B1, kp, ZD, ZE, B2, B3 int32
	var B4, B5, B6, ZF, ZG, ZH, ZI, kq, B7, B8, kr, el, ZJ, ZK, ZL, ZM int32
	var ks, ZN, B9, Ca, ZO, ZP, ZQ, ZR, kt, Cb, Cc, Cd, ku, U, fA, ZS int32
	var ZT, ZU, ZV, ZW, ZX, ZY, ZZ, Z0, em, Z1, Ce, Z2, Z3, Z4, aF, Z5 int32
	var Z6, kv, Cf, kw, Cg, kx, Ch, Ci, Cj, Ck, Z7, Z8, Z9, Cl, Cm, Cn int32
	var Co, en, aaa, Cp, aab, aac, aad, be, aae, aaf, ky, Cq, Cr, aag, aah, aai int32
	var Cs, Ct, Cu, Cv, eo, aaj, Cw, aak, aal, aam, b6, aan, Cx, aao, aap, aaq int32
	var Cy, Cz, CA, CB, ep, aar, CC, aas, aat, aau, b7, aav, CD, aaw, aax, aay int32
	var CE, CF, CG, CH, eq, aaz, CI, aaA, aaB, aaC, N, aaD, aaE, aaF, CJ, CK int32
	var aaG, aaH, er, aaI, CL, aaJ, CM, aaK, aaL, bf, kz, CN, CO, kA, aaM, aaN int32
	var es, aaO, CP, aaP, CQ, aaQ, aaR, b8, kB, CR, CS, kC, CT, CU, CV, CW int32
	var CX, aaS, aaT, aaU, kD, kE, CY, aaV, aaW, aaX, CZ, C0, C1, C2, C3, et int32
	var aaY, C4, aaZ, aa0, aa1, b9, aa2, C5, aa3, aa4, aa5, C6, C7, C8, ca, C9 int32
	var Da, aa6, aa7, aa8, Db, Dc, aa9, aba, abb, Dd, De, Df, Dg, Dh, fB, fC int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, cD, cE, kF, kG, kH, kI int32
	var kJ, kK, kL, fD, Ds, fE, fF, fG, fH, fI, fJ, fK, fL, Dt, kM, kN int32
	var kO, Du, fM, Dv, Dw, Dx, Dy, V, Dz, DA, DB, u, v, w, DC, DD int32
	var fN, fO, fP, DE, DF, DG, DH, G, H, I, DI, DJ, DK, cb, cc, k int32
	var l, n, DL, cF, s, t, o, p, q, r, O, P, B, C, D, DM int32
	var J, eu, ev, y, z, A, h, i, ew, ex, ey, DN, abc, abd, abe, DO int32
	var DP, DQ, DR, DS, kP, aG, aH, kQ, c, d, e, f, g, fQ, DT, DU int32
	var W, X, Y, aI, aJ, fR, DV, DW, fS, DX, DY, DZ, D0, D1, D2, D3 int32
	var D4, abf, D5, abg, abh, kR, D6, fT, abi, D7, D8, abj, abk, abl, abm, abn int32
	var abo, D9, kS int32
	var abp, abq, kT, abr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ej, Kx, KM, K4, Ll, LA, LS, L0, Mf, Mo, Mx, MG, MV, M5, Ne, Nn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NA, NM, N4, Oc, Oo, OC, OO, OY, O7, Ph, PB, PG, PO, PW, P4, RP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R6, Se, Ss, SA, SI, SQ, SY, S7, UZ, U7, Vg, Vo, Vx, VF, VN, VW
	_, _, _, _, _, _, _, _, _, _, _, _, _ = V4, Wc, Wo, X8, Yl, Zg, ZN, Z5, aae, aan, aav, aaD, aa2
	bg = 0
	Ea = m.G0
	b = Ea - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	Eb = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[39])))
	if kU == bg {
		goto eS
	}
	if kU == l0 {
		kS = bg
		goto aq
	}
	Ec = m.G1
	Ed = m.G6
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)))
	m.Env.PyErr_SetString(m, Ee, Ec+100385)
	a = m.M
	kS = -1
aq:
	m.G0 = b + 272
	return kS
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kV {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV + 1
eT:
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[39]))) = l0
	ez = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[40]))) = ez
	cd = 1
	if ez == 0 {
		goto Q
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < kX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = kX + 1
eU:
	kY = m.G1
	kZ = m.Env.PyImport_AddModuleRef(m, kY+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[41]))) = kZ
	if kZ == 0 {
		goto Q
	}
	k0 = m.G1
	k1 = m.Env.PyImport_AddModuleRef(m, k0+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[42]))) = k1
	if k1 == 0 {
		goto Q
	}
	k2 = 0
	fU = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[39])))
	Eg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[41])))
	Eh = m.Env.PyObject_SetAttrString(m, Ef, fU+82552, Eg)
	a = m.M
	if Eh < k2 {
		aG = k2
		aH = cd
		goto m
	}
	Ei = m.G7
	fV = *(*int32)(unsafe.Add(a, uint32(Ei)))
	if fV&-65536 == 51314688 {
		goto ar
	}
	k3 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(fV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(fV)>>(uint(k3)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	fW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + 42639
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fW + 45249
	k4 = b + 64
	Ej = m.Env.PyOS_snprintf(m, k4, int32(200), fW+66868, b+k3)
	a = m.M
	fX = 0
	Ek = m.Env.PyErr_WarnEx(m, fX, k4, int32(1))
	a = m.M
	if fX <= Ek {
		goto ar
	}
	aG = fX
	aH = 1
m:
	kQ = 0
	c = aG
	d = kQ
	e = kQ
	f = aH
	g = kQ
a:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fQ == 0 {
		goto R
	}
	DT = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < DT {
		goto R
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = DU
	if DU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
R:
	W = c
	X = d
	Y = e
	aI = f
	aJ = g
n:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fR == 0 {
		goto S
	}
	DV = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < DV {
		goto S
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = DW
	if DW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
S:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fS == 0 {
		goto T
	}
	DX = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < DX {
		goto T
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = DY
	if DY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
T:
	if X == 0 {
		goto U
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < DZ {
		goto U
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = D0
	if D0 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
U:
	if Y == 0 {
		goto V
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < D1 {
		goto V
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = D2
	if D2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if W == 0 {
		goto W
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < D3 {
		goto W
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = D4
	if D4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
W:
	abf = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[39])))
	if D5 == 0 {
		goto eV
	}
	abg = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[40])))
	if aJ^1|base.B2i32(abh == 0) != 0 {
		fT = D5
		goto eW
	}
	kR = m.G1
	Fn4423(m, kR+42634, aI, kR+2220)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[39])))
	if D6 == 0 {
		goto o
	}
	fT = D6
eW:
	abi = m.G1
	*(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[39]))) = 0
	D7 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < D7 {
		goto o
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = D8
	if D8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
o:
	abn = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[39])))
	if abo != 0 {
		goto eX
	}
	D9 = -1
eY:
	kS = D9
	goto aq
Q:
	aG = 0
	aH = cd
	goto m
ar:
	fY = 0
	El = m.G1
	k5 = m.Env.PyTuple_New(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[43]))) = k5
	if k5 == fY {
		aG = fY
		aH = cd
		goto m
	}
	fZ = 0
	k6 = m.G1
	k7 = m.Env.PyBytes_FromStringAndSize(m, k6+102944, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[44]))) = k7
	if k7 == fZ {
		aG = fZ
		aH = cd
		goto m
	}
	f0 = 0
	k8 = m.G1
	k9 = m.Env.PyUnicode_FromStringAndSize(m, k8+102944, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[45]))) = k9
	if k9 == f0 {
		aG = f0
		aH = cd
		goto m
	}
	f1 = 0
	Q = m.Env.PyBytes_FromStringAndSize(m, f1, int32(14225))
	a = m.M
	if Q == f1 {
		aG = f1
		aH = cd
		goto m
	}
	cG = Q + 16
	la = 0
	lb = la
	f2 = la
eZ:
	Em = m.G1
	En = int32(*(*uint8)(unsafe.Add(a, uint32(Em+370880+f2))))
	ce = lb
	eA = En | 65280
	bh = f2 + 1
e0:
	if eA&1 == 0 {
		goto e1
	}
	Eo = m.G1
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(Eo+370880+bh))))
	*(*uint8)(unsafe.Add(a, uint32(cG+ce))) = uint8(Ep)
	lc = 1
	eC = ce + lc
	eD = bh + lc
e2:
	if 14225 <= uint32(eC) {
		goto e3
	}
	if eA&512 == 0 {
		lb = eC
		f2 = eD
		goto eZ
	}
	ce = eC
	eA = int32(uint32(eA) >> 1)
	bh = eD
	goto e0
e3:
	if eD != 10300 {
		goto e4
	}
	f7 = 0
	f8 = f7
	eE = f7
	f9 = f7
e5:
	Et = m.G1
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et+368464+eE))))
	lg = Eu & 511
	lh = 0
	eF = m.Env.PyUnicode_DecodeUTF8(m, cG+f8, lg, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	if eF == lh {
		eG = eF
		goto as
	}
	if uint32(f9) < 82 {
		eG = eF
		goto as
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eG = Ev
as:
	if eG != 0 {
		goto e6
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < li {
		goto w
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lj
	if lj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	aG = 0
	aH = 1
	goto m
e1:
	ld = bh + 2
	Eq = m.G1
	le = Eq + 370880 + bh
	lf = int32(*(*int8)(unsafe.Add(a, uint32(le))))
	f3 = lf & 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(le+1))))
	if lf <= -1 {
		goto e7
	}
	f4 = ld
	eB = cH
	f5 = f3
at:
	f6 = eB + 3
	if f6 == 0 {
		goto e8
	}
	base.MemoryCopy(m, cG+ce, cG+(ce-(f5+eB))+-3, f6)
e8:
	eC = f6 + ce
	eD = f4
	goto e2
e7:
	if !(base.I32_extend8_s(cH) < 0) {
		f4 = ld
		eB = cH & 31
		f5 = cH<<2&384 + f3
		goto at
	}
	Er = m.G1
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(Er+370880+bh+2))))
	f4 = bh + 3
	eB = Es
	f5 = cH<<7&16256 + f3
	goto at
au:
	kP = 0
	c = kP
	d = DS
	e = kP
	f = DO
	g = kP
	goto a
av:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aG = 0
	aH = DR
	goto m
e4:
	abc = m.G1
	abd = m.G6
	abe = *(*int32)(unsafe.Add(a, uint32(abd)))
	m.Env.PyErr_SetString(m, abe, abc+66037)
	a = m.M
	DO = 1
	DP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < DP {
		DS = 0
		goto au
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = DQ
	if DQ != 0 {
		DS = 0
		goto au
	}
	DR = DO
	goto av
e9:
	ga = lk
	eH = -264
fa:
	lm = m.G1
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(lm+370608+eH+264))))
	ln = Ex & 511
	lo = m.Env.PyBytes_FromStringAndSize(m, cG+ga, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lm+901380+eH+2984))) = lo
	if lo != 0 {
		goto fb
	}
	gb = 1
	lp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lp {
		h = gb
		i = 0
		goto b
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lq
	if lq != 0 {
		h = gb
		i = 0
		goto b
	}
	DR = gb
	goto av
e6:
	Ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ew+901380+eE+588))) = eG
	lk = f8 + lg
	ll = f9 + 1
	if ll != 533 {
		f8 = lk
		eE = eE + 4
		f9 = ll
		goto e5
	}
	goto e9
t:
	DN = 0
	c = ew
	d = DN
	e = DN
	f = ex
	g = ey
	goto a
b:
	ew = 0
	ex = h
	ey = i
	goto t
fc:
	ls = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ls {
		goto aw
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lt
	if lt != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aw:
	gc = 588
fd:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey+901380+gc)))
	EA = m.Env.PyObject_Hash(m, Ez)
	a = m.M
	if EA == -1 {
		goto w
	}
	lu = gc + 4
	if lu != 2984 {
		gc = lu
		goto fd
	}
	cI = -44
	eI = 0
fe:
	if 6 < uint32(eI) {
		goto ff
	}
	EB = m.G1
	abp = int64(*(*int8)(unsafe.Add(a, uint32(EB+381181+eI))))
	kT = abp
ax:
	ED = m.G1
	lv = m.Env.PyLong_FromLongLong(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ED+901380+cI+3028))) = lv
	if lv == 0 {
		goto w
	}
	lw = cI + 4
	if lw != 0 {
		cI = lw
		eI = eI + 1
		goto fe
	}
	EE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = EE
	lx = 1
	cJ = m.Env.PyTuple_Pack(m, lx, b)
	a = m.M
	if cJ == 0 {
		goto fg
	}
	ly = m.G1
	lz = Fn4407(m, 0, ly+736608, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[46]))) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lA {
		lC = lz
		goto fh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fi:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[46])))
	lC = EG
fh:
	if lC != 0 {
		goto ay
	}
fg:
	EH = m.Env.PyErr_Occurred(m)
	a = m.M
	if EH == 0 {
		goto ay
	}
	eu = 0
	ev = lx
x:
	y = eu
	z = 0
	A = ev
g:
	c = y
	d = 0
	e = z
	f = A
	g = 1
	goto a
fb:
	lr = eH + 4
	if lr != 0 {
		ga = ga + ln
		eH = lr
		goto fa
	}
	goto fc
ff:
	if cI == -4 {
		kT = 4294967296
		goto ax
	}
	EC = m.G1
	abq = int64(*(*int32)(unsafe.Add(a, uint32(EC+381188+cI+16))))
	kT = abq
	goto ax
ay:
	gd = 0
	EI = m.Env.PyErr_Occurred(m)
	a = m.M
	if EI != 0 {
		J = gd
		goto i
	}
	EJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if EJ != 0 {
		J = gd
		goto i
	}
	lD = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if lD == 0 {
		goto y
	}
	EK = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, EK+92420, int32(9))
	a = m.M
	if cK == 0 {
		goto y
	}
	cL = m.Env.PyObject_GetItem(m, lD, cK)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lE {
		goto az
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lF
	if lF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
az:
	if cL == 0 {
		goto y
	}
	lG = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lH {
		goto aA
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lI
	if lI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	if lG == -1 {
		goto y
	}
	EL = m.G1
	*(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[47]))) = lG
fj:
	ge = m.G1
	lK = 0
	EO = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[46])))
	lL = Fn4407(m, EO, ge+736696, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[48]))) = lL
	if lL != 0 {
		goto fk
	}
	EP = m.Env.PyErr_Occurred(m)
	a = m.M
	if EP != 0 {
		J = lK
		goto i
	}
fk:
	EQ = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[49])))
	if ER == 0 {
		goto fl
	}
	lM = 0
	gf = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[39])))
	ET = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[50])))
	EU = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[51])))
	EV = m.Env.PyObject_SetAttr(m, ES, ET, EU)
	a = m.M
	if EV < lM {
		J = lM
		goto i
	}
fl:
	gg = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gg != 0 {
		goto fm
	}
	eu = 0
	ev = 1
	goto x
i:
	eu = J
	ev = 1
	goto x
y:
	lJ = 1
	EM = m.G1
	*(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[47]))) = lJ
	EN = m.Env.PyErr_Occurred(m)
	a = m.M
	if EN != 0 {
		eu = gd
		ev = lJ
		goto x
	}
	goto fj
fm:
	EW = m.G1
	EX = m.Env.PyDict_GetItemString(m, gg, EW+42639)
	a = m.M
	if EX != 0 {
		goto fn
	}
	lN = 0
	lO = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[39])))
	EZ = m.Env.PyDict_SetItemString(m, gg, lO+42639, EY)
	a = m.M
	if EZ < lN {
		J = lN
		goto i
	}
fn:
	lP = 0
	E0 = Fn4408(m)
	a = m.M
	if E0 < lP {
		J = lP
		goto i
	}
	lQ = 0
	E1 = Fn4409(m)
	a = m.M
	if E1 < lQ {
		J = lQ
		goto i
	}
	lR = 0
	E2 = Fn4410(m)
	a = m.M
	if E2 < lR {
		J = lR
		goto i
	}
	lS = 0
	E3 = Fn4411(m)
	a = m.M
	if E3 < lS {
		J = lS
		goto i
	}
	lT = 0
	E4 = Fn4412(m)
	a = m.M
	if E4 < lT {
		J = lT
		goto i
	}
	lU = 0
	E5 = Fn4413(m)
	a = m.M
	if E5 < lU {
		J = lU
		goto i
	}
	lV = 0
	E6 = Fn4414(m)
	a = m.M
	if E6 < lV {
		J = lV
		goto i
	}
	lW = 0
	E7 = Fn4415(m)
	a = m.M
	if E7 < lW {
		J = lW
		goto i
	}
	lX = 0
	E8 = Fn4416(m)
	a = m.M
	if E8 < lX {
		J = lX
		goto i
	}
	lY = 0
	E9 = Fn4417(m)
	a = m.M
	if E9 < lY {
		J = lY
		goto i
	}
	lZ = 0
	Fa = Fn4418(m)
	a = m.M
	if Fa < lZ {
		J = lZ
		goto i
	}
	l1 = 0
	F = 1
	Fb = Fn4419(m)
	a = m.M
	if l1 <= Fb {
		goto fo
	}
	k = l1
	l = 1
	n = F
c:
	DL = 0
	c = k
	d = DL
	e = DL
	f = l
	g = n
	goto a
h:
	DM = 0
	c = DM
	d = B
	e = DM
	f = C
	g = D
	goto a
k:
	ew = 0
	ex = O
	ey = P
	goto t
d:
	W = 0
	X = o
	Y = p
	aI = q
	aJ = r
	goto n
e:
	o = s
	p = 0
	q = t
	r = 1
	goto d
r:
	s = 0
	t = cF
	goto e
fo:
	eJ = 0
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[52])))
	eK = Fn4420(m, Fd, eJ, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eK
	l2 = 7
	if eK == eJ {
		B = eJ
		C = l2
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eK
	l3 = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[40])))
	Ff = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[52])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, eK)
	a = m.M
	if Fg < 0 {
		O = l2
		P = F
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < l4 {
		goto aB
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = l5
	if l5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aB:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[53])))
	eL = Fn4420(m, Fi, cM, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eL
	l6 = 8
	if eL == cM {
		B = cM
		C = l6
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eL
	l7 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[40])))
	Fk = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[53])))
	Fl = m.Env.PyDict_SetItem(m, Fj, Fk, eL)
	a = m.M
	if Fl < 0 {
		O = l6
		P = F
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l8 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < l8 {
		goto aC
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = l9
	if l9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aC:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cN
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[54])))
	eM = Fn4420(m, Fn, cN, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eM
	ma = 9
	if eM == cN {
		B = cN
		C = ma
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eM
	mb = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[40])))
	Fp = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[54])))
	Fq = m.Env.PyDict_SetItem(m, Fo, Fp, eM)
	a = m.M
	if Fq < 0 {
		O = ma
		P = F
		goto k
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < mc {
		goto aD
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = md
	if md != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
aD:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cO
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[55])))
	eN = Fn4420(m, Fs, cO, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eN
	me = 10
	if eN == cO {
		B = cO
		C = me
		D = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	mf = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[40])))
	Fu = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[55])))
	Fv = m.Env.PyDict_SetItem(m, Ft, Fu, eN)
	a = m.M
	if Fv < 0 {
		O = me
		P = F
		goto k
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mg = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < mg {
		goto aE
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = mh
	if mh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
aE:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eO
	Fw = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[56])))
	eP = Fn4420(m, Fx, eO, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eP
	mi = 11
	if eP == eO {
		h = mi
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eP
	mj = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[40])))
	Fz = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[56])))
	FA = m.Env.PyDict_SetItem(m, Fy, Fz, eP)
	a = m.M
	if FA < 0 {
		O = mi
		P = F
		goto k
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mk = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < mk {
		goto aF
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = ml
	if ml != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
aF:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[57])))
	eR = Fn4420(m, FC, eQ, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eR
	mm = 12
	if eR == eQ {
		h = mm
		i = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	mn = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[40])))
	FE = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[57])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, eR)
	a = m.M
	if FF < 0 {
		O = mm
		P = F
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mo = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < mo {
		goto aG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = mp
	if mp != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
aG:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eS
	cP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, cP, b+60, b+52, b+48)
	a = m.M
	mq = 15
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[58])))
	gn = Fn4420(m, FH, eS, eS)
	a = m.M
	if gn == eS {
		cQ = mq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	mr = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[40])))
	FJ = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[58])))
	FK = m.Env.PyDict_SetItem(m, FI, FJ, gn)
	a = m.M
	if FK < 0 {
		cQ = mq
		goto X
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ms = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ms {
		goto aH
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mt
	if mt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
aH:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mu
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[58])))
	gq = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[39])))
	FL = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(FL)+76))
	if mx == mu {
		goto fp
	}
	FM = m.T0[mx].(func(*base.Module, int32, int32, int32) int32)(m, gq, mw, 0)
	a = m.M
	my = FM
fq:
	if 0 <= my {
		goto fr
	}
	cQ = 16
X:
	FS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, FS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mA
	FT = m.G3
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	FV = Fn4422(m, cP, FU)
	a = m.M
	if FV == mA {
		mB = cQ
		goto fs
	}
	eT = m.G1
	Fn4423(m, eT+42639, cQ, eT+2220)
	a = m.M
	Fn4424(m, cP, b+56, b+44, b+40)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[40])))
	FX = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[59])))
	FY = m.G24
	FZ = m.Env.PyDict_SetItem(m, FW, FX, FY)
	a = m.M
	if 0 <= FZ {
		goto ft
	}
	mB = 19
fs:
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, cP, F0, F1, F2)
	a = m.M
	k = 0
	l = mB
	n = F
	goto c
aI:
	cR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, cR, b+48, b+52, b+60)
	a = m.M
	mD = 22
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[60])))
	mE = 0
	cf = Fn4420(m, Gd, mE, mE)
	a = m.M
	if cf != 0 {
		goto fu
	}
	eU = 0
	cS = mD
Y:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, Go)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	Fn4405(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	Gq = m.G3
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = Fn4422(m, cR, Gr)
	a = m.M
	if Gs == eV {
		mQ = cS
		goto fv
	}
	eW = m.G1
	Fn4423(m, eW+42639, cS, eW+2220)
	a = m.M
	Fn4424(m, cR, b+40, b+44, b+56)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[40])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[61])))
	Gv = m.G24
	Gw = m.Env.PyDict_SetItem(m, Gt, Gu, Gv)
	a = m.M
	if 0 <= Gw {
		goto fw
	}
	mQ = 26
fv:
	Gx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4425(m, cR, Gx, Gy, Gz)
	a = m.M
	k = 0
	l = mQ
	n = F
	goto c
ft:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, F6)
	a = m.M
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, F7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mC
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4405(m, F8)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, cP, F9, Ga, Gb)
	a = m.M
	goto aI
fx:
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4405(m, F3)
	a = m.M
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4405(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4405(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gr
	goto aI
fp:
	FN = m.Env.PyObject_SetAttr(m, gq, mw, int32(0))
	a = m.M
	my = FN
	goto fq
fr:
	mz = m.G1
	FO = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[40])))
	FP = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[59])))
	FQ = m.G23
	FR = m.Env.PyDict_SetItem(m, FO, FP, FQ)
	a = m.M
	if 0 <= FR {
		goto fx
	}
	cQ = 17
	goto X
aJ:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, cT, b+60, b+52, b+48)
	a = m.M
	mR = 29
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[62])))
	gv = 0
	gw = Fn4420(m, GK, gv, gv)
	a = m.M
	if gw == gv {
		cU = mR
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gw
	mS = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[40])))
	GM = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[62])))
	GN = m.Env.PyDict_SetItem(m, GL, GM, gw)
	a = m.M
	if GN < 0 {
		cU = mR
		goto Z
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mT = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mT {
		goto aK
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = mU
	if mU != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
aK:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mV
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[62])))
	gy = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[39])))
	GO = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if mY == mV {
		goto fy
	}
	GP = m.T0[mY].(func(*base.Module, int32, int32, int32) int32)(m, gy, mX, 0)
	a = m.M
	mZ = GP
fz:
	if 0 <= mZ {
		goto fA
	}
	cU = 30
Z:
	GV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, GV)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	Fn4405(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	GX = m.G3
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = Fn4422(m, cT, GY)
	a = m.M
	if GZ == cV {
		m1 = cU
		goto fB
	}
	eX = m.G1
	Fn4423(m, eX+42639, cU, eX+2220)
	a = m.M
	Fn4424(m, cT, b+56, b+44, b+40)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[40])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
	Ha = m.G24
	Hb = m.Env.PyDict_SetItem(m, G4, G9, Ha)
	a = m.M
	if 0 <= Hb {
		goto fC
	}
	m1 = 33
fB:
	Hc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	He = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, cT, Hc, Hd, He)
	a = m.M
	k = 0
	l = m1
	n = F
	goto c
fw:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4405(m, GD)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gu
	GE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gu
	GF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	GG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4425(m, cR, GG, GH, GI)
	a = m.M
	goto aJ
fD:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4405(m, GA)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	GB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4405(m, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	GC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4405(m, GC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	goto aJ
fu:
	mF = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[40])))
	Gf = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[60])))
	Gg = m.Env.PyDict_SetItem(m, Ge, Gf, cf)
	a = m.M
	if Gg < 0 {
		eU = cf
		cS = mD
		goto Y
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mG {
		goto aL
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mH
	if mH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mI
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[60])))
	gs = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[39])))
	Gh = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(Gh)+76))
	if mL == mI {
		goto fE
	}
	Gi = m.T0[mL].(func(*base.Module, int32, int32, int32) int32)(m, gs, mK, 0)
	a = m.M
	mM = Gi
fF:
	mN = 0
	if mN <= mM {
		goto fG
	}
	eU = mN
	cS = 23
	goto Y
fE:
	Gj = m.Env.PyObject_SetAttr(m, gs, mK, int32(0))
	a = m.M
	mM = Gj
	goto fF
fG:
	mO = 0
	mP = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[40])))
	Gl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[61])))
	Gm = m.G23
	Gn = m.Env.PyDict_SetItem(m, Gk, Gl, Gm)
	a = m.M
	if mO <= Gn {
		goto fD
	}
	eU = mO
	cS = 24
	goto Y
aM:
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4421(m, cW, b+48, b+52, b+60)
	a = m.M
	m2 = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ho
	gB = 36
	Hp = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[65])))
	bi = Fn4420(m, Hp, b+64, 1)
	a = m.M
	if bi != 0 {
		goto fH
	}
	cX = 0
	cg = gB
z:
	HB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, HB)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	HC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, HC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	Fn4405(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	HD = m.G3
	HE = *(*int32)(unsafe.Add(a, uint32(HD)))
	HF = Fn4422(m, cW, HE)
	a = m.M
	if HF == eY {
		ng = cg
		goto fI
	}
	eZ = m.G1
	Fn4423(m, eZ+42639, cg, eZ+2220)
	a = m.M
	Fn4424(m, cW, b+40, b+44, b+56)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[40])))
	HH = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[66])))
	HI = m.G24
	HJ = m.Env.PyDict_SetItem(m, HG, HH, HI)
	a = m.M
	if 0 <= HJ {
		goto fJ
	}
	ng = 40
fI:
	HK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4425(m, cW, HK, HL, HM)
	a = m.M
	k = 0
	l = ng
	n = 1
	goto c
fC:
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, Hi)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, Hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4405(m, Hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gA
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4425(m, cT, Hl, Hm, Hn)
	a = m.M
	goto aM
fK:
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4405(m, Hf)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4405(m, Hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4405(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gz
	goto aM
fy:
	GQ = m.Env.PyObject_SetAttr(m, gy, mX, int32(0))
	a = m.M
	mZ = GQ
	goto fz
fA:
	m0 = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[40])))
	GS = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[63])))
	GT = m.G23
	GU = m.Env.PyDict_SetItem(m, GR, GS, GT)
	a = m.M
	if 0 <= GU {
		goto fK
	}
	cU = 31
	goto Z
aN:
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[52])))
	cY = Fn4427(m, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cY != 0 {
		goto fL
	}
	cF = 42
	goto r
fJ:
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4405(m, HQ)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	HR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, HR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	HS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4405(m, HS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	HT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4425(m, cW, HT, HU, HV)
	a = m.M
	goto aN
fM:
	HN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4405(m, HN)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	HO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4405(m, HO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	HP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4405(m, HP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gF
	goto aN
fH:
	Hq = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[64])))
	gC = Fn4426(m, bi, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	if gC == 0 {
		cX = bi
		cg = gB
		goto z
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[40])))
	Ht = m.Env.PyDict_SetItem(m, Hs, m3, gC)
	a = m.M
	if Ht < 0 {
		cX = bi
		cg = gB
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < m4 {
		goto aO
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = m5
	if m5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < m6 {
		goto aP
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = m7
	if m7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aP:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[64])))
	gE = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[39])))
	Hu = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Hu)+76))
	if nb == m8 {
		goto fN
	}
	Hv = m.T0[nb].(func(*base.Module, int32, int32, int32) int32)(m, gE, na, 0)
	a = m.M
	nc = Hv
fO:
	nd = 0
	if nd <= nc {
		goto fP
	}
	cX = nd
	cg = 37
	goto z
fN:
	Hw = m.Env.PyObject_SetAttr(m, gE, na, int32(0))
	a = m.M
	nc = Hw
	goto fO
fP:
	ne = 0
	nf = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[40])))
	Hy = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[66])))
	Hz = m.G23
	HA = m.Env.PyDict_SetItem(m, Hx, Hy, Hz)
	a = m.M
	if ne <= HA {
		goto fM
	}
	cX = ne
	cg = 38
	goto z
fL:
	HY = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[67])))
	HZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(HZ)+72))
	if ni == 0 {
		goto fQ
	}
	H0 = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cY, nh)
	a = m.M
	gH = H0
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gH
	if gH != 0 {
		goto fS
	}
	k = 0
	l = 42
	n = 1
	goto c
fQ:
	H1 = m.Env.PyObject_GetAttr(m, cY, nh)
	a = m.M
	gH = H1
	goto fR
fS:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nj = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < nj {
		goto aQ
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = nk
	if nk != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
aQ:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nl
	H2 = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H4 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[68])))
	nm = Fn4428(m, H3, H4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	if nm == 0 {
		s = nl
		t = 42
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nn = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nn {
		goto aR
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = no
	if no != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
aR:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gK
	gL = 1
	np = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[40])))
	H6 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[69])))
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H8 = m.Env.PyDict_SetItem(m, H5, H6, H7)
	a = m.M
	if !(gK <= H8) {
		k = gK
		l = 42
		n = gL
		goto c
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nq = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < nq {
		goto aS
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = nr
	if nr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
aS:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ns
	nt = 43
	nu = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[40])))
	Ia = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[70])))
	Ib = m.G5
	Ic = m.Env.PyDict_SetItem(m, H9, Ia, Ib)
	a = m.M
	if Ic < ns {
		h = nt
		i = gL
		goto b
	}
	e0 = 0
	nv = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[40])))
	Ie = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[68])))
	If = m.G5
	Ig = m.Env.PyDict_SetItem(m, Id, Ie, If)
	a = m.M
	if Ig < e0 {
		c = e0
		d = e0
		e = e0
		f = nt
		g = gL
		goto a
	}
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[52])))
	cZ = Fn4427(m, Ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	if cZ == 0 {
		cF = 44
		goto r
	}
	Ij = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[67])))
	Ik = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if nx == 0 {
		goto fT
	}
	Il = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, cZ, nw)
	a = m.M
	gN = Il
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gN
	am = 1
	ny = 44
	if gN == 0 {
		cb = ny
		cc = am
		goto p
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nz {
		goto aT
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = nA
	if nA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
aT:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nB
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Ip = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[70])))
	nC = Fn4429(m, Io, Ip)
	a = m.M
	if nC < nB {
		O = ny
		P = am
		goto k
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nD = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nD {
		goto aU
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = nE
	if nE != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
aU:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c0
	if nC == c0 {
		goto fV
	}
	Iq = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[70])))
	gQ = 0
	e1 = Fn4420(m, Ir, gQ, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e1
	nF = 45
	if e1 == gQ {
		k = c0
		l = nF
		n = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e1
	nG = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[40])))
	It = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[70])))
	Iu = m.Env.PyDict_SetItem(m, Is, It, e1)
	a = m.M
	if Iu < 0 {
		O = nF
		P = am
		goto k
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nH = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nH {
		goto A
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = nI
	if nI == 0 {
		nS = gR
		goto aV
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
fW:
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[53])))
	c1 = Fn4427(m, II)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	if c1 == 0 {
		DJ = c0
		DK = am
		goto aW
	}
	IJ = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[71])))
	IK = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(IK)+72))
	if nU == 0 {
		goto fX
	}
	IL = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c1, nT)
	a = m.M
	gU = IL
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gU
	if gU != 0 {
		goto fZ
	}
	cF = 49
	goto r
fT:
	Im = m.Env.PyObject_GetAttr(m, cZ, nw)
	a = m.M
	gN = Im
	goto fU
p:
	k = 0
	l = cb
	n = cc
	goto c
aV:
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
	goto A
fV:
	Iv = m.G1
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[69])))
	aK = Fn4427(m, Iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	nJ = 46
	if aK == 0 {
		k = c0
		l = nJ
		n = am
		goto c
	}
	Ix = m.G23
	if aK == Ix {
		goto aX
	}
	Iy = m.G24
	if aK == Iy {
		goto aX
	}
	Iz = m.G5
	if aK != Iz {
		goto f0
	}
aX:
	IA = m.G23
	e2 = aK
	nL = base.B2i32(aK != IA)
f1:
	nM = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < nM {
		goto aY
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = nN
	if nN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if nL != 0 {
		goto fW
	}
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[68])))
	gS = 0
	e3 = Fn4420(m, ID, gS, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	nO = 47
	if e3 == gS {
		h = nO
		i = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e3
	nP = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[40])))
	IF = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[68])))
	IG = m.Env.PyDict_SetItem(m, IE, IF, e3)
	a = m.M
	if IG < 0 {
		O = nO
		P = am
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nQ {
		goto A
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = nR
	if nR != 0 {
		goto A
	}
	nS = gT
	goto aV
f0:
	nK = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if nK < 0 {
		O = nJ
		P = am
		goto k
	}
	IB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e2 = IB
	nL = base.B2i32(nK == 0)
	goto f1
aW:
	k = DJ
	l = 49
	n = DK
	goto c
fX:
	IM = m.Env.PyObject_GetAttr(m, c1, nT)
	a = m.M
	gU = IM
	goto fY
fZ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nV {
		goto aZ
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nW
	if nW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aZ:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gW
	IN = m.G1
	R = 1
	IO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IP = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[72])))
	nX = Fn4429(m, IO, IP)
	a = m.M
	if nX < gW {
		DJ = gW
		DK = R
		goto aW
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nY = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < nY {
		goto a0
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = nZ
	if nZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
a0:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	if nX == e4 {
		goto f2
	}
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[73])))
	gY = 0
	e5 = Fn4420(m, IR, gY, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	n0 = 50
	if e5 == gY {
		u = e4
		v = n0
		w = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	n1 = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[40])))
	IT = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[73])))
	IU = m.Env.PyDict_SetItem(m, IS, IT, e5)
	a = m.M
	if IU < 0 {
		O = n0
		P = R
		goto k
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < n2 {
		goto a1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = n3
	if n3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
f3:
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[69])))
	aL = Fn4427(m, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	g0 = 54
	if aL == 0 {
		G = e4
		H = g0
		I = R
		goto j
	}
	I1 = m.G23
	if aL == I1 {
		goto a2
	}
	I2 = m.G24
	if aL == I2 {
		goto a2
	}
	I3 = m.G5
	if aL != I3 {
		goto f4
	}
a2:
	I4 = m.G23
	e6 = aL
	n7 = base.B2i32(aL != I4)
f5:
	n8 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < n8 {
		goto a3
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = n9
	if n9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if n7 != 0 {
		goto f6
	}
	oa = m.G1
	ob = oa + 904396
	oc = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[74])))
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od < 1073741824 {
		oi = ob
		oj = oc
		ok = od
		goto a4
	}
	g1 = ob
a5:
	ol = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ol
	om = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[40])))
	I7 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[75])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, ol)
	a = m.M
	if I8 < 0 {
		O = g0
		P = R
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	on = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < on {
		goto a6
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = oo
	if oo != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
a6:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	I9 = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[52])))
	g3 = Fn4427(m, Ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = 57
	if g3 == e7 {
		u = e7
		v = g4
		w = R
		goto f
	}
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[76])))
	op = m.Env.PyObject_HasAttrWithError(m, g3, Jc)
	a = m.M
	if op == -1 {
		G = e7
		H = g4
		I = R
		goto j
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oq = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < oq {
		goto a7
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = or
	if or != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
a7:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g6
	if op != 0 {
		goto f7
	}
	Jd = m.G24
	os = *(*int32)(unsafe.Add(a, uint32(Jd)))
	if 1073741823 < os {
		goto f8
	}
	Je = m.G24
	*(*int32)(unsafe.Add(a, uint32(Je))) = os + 1
f8:
	Jf = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jf
aa:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c3
	oG = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[40])))
	Jr = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[77])))
	Js = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Jt = m.Env.PyDict_SetItem(m, Jq, Jr, Js)
	a = m.M
	if Jt < c3 {
		c = c3
		d = c3
		e = c3
		f = g4
		g = R
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oH = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < oH {
		goto a8
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = oI
	if oI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
a8:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oJ
	Ju = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[52])))
	g8 = Fn4427(m, Jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if g8 != 0 {
		goto f9
	}
	s = oJ
	t = 59
	goto e
j:
	DI = 0
	c = DI
	d = DI
	e = G
	f = H
	g = I
	goto a
a9:
	DH = 0
	c = DH
	d = DH
	e = ap
	f = 78
	g = 1
	goto a
ba:
	o = 0
	p = DF
	q = DG
	r = 1
	goto d
B:
	DE = 0
	c = DE
	d = fN
	e = DE
	f = fO
	g = fP
	goto a
bb:
	DD = 0
	c = DD
	d = DD
	e = aq
	f = fj
	g = fi
	goto a
f:
	DC = 0
	c = DC
	d = DC
	e = u
	f = v
	g = w
	goto a
f2:
	n4 = 0
	n5 = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[40])))
	IW = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[73])))
	IX = m.G5
	IY = m.Env.PyDict_SetItem(m, IV, IW, IX)
	a = m.M
	if n4 <= IY {
		goto f3
	}
	k = n4
	l = 52
	n = R
	goto c
f4:
	n6 = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if n6 < 0 {
		h = g0
		i = R
		goto b
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = I5
	n7 = base.B2i32(n6 == 0)
	goto f5
a4:
	*(*int32)(unsafe.Add(a, uint32(oj))) = ok + 1
	g1 = oi
	goto a5
f6:
	oe = m.G1
	of = oe + 904392
	og = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[78])))
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < oh {
		g1 = of
		goto a5
	}
	oi = of
	oj = og
	ok = oh
	goto a4
f7:
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[53])))
	aM = Fn4427(m, Jh)
	a = m.M
	if aM == 0 {
		ot = 0
		c = ot
		d = ot
		e = g6
		f = 58
		g = R
		goto a
	}
	Ji = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[71])))
	Jj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(Jj)+72))
	if ov == 0 {
		goto ga
	}
	Jk = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aM, ou)
	a = m.M
	an = Jk
gb:
	if an != 0 {
		goto gc
	}
	c = 0
	d = aM
	e = g6
	f = 58
	g = R
	goto a
ga:
	Jl = m.Env.PyObject_GetAttr(m, aM, ou)
	a = m.M
	an = Jl
	goto gb
gc:
	ow = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ow {
		goto bc
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ox
	if ox != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bc:
	oy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oy {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = oy + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	oz = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[80])))
	oA = 0
	Jo = m.Env.PyObject_VectorcallMethod(m, Jn, b+64, int32(-2147483646), oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jo
	Fn4405(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < oB {
		goto bd
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oC
	if oC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e8 == 0 {
		ew = 0
		ex = 58
		ey = R
		goto t
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oD {
		c2 = e8
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = oD + 1
	Jp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = Jp
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c2
	oE = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < oE {
		goto aa
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oF
	if oF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto aa
f9:
	aN = 1
	oK = 59
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[81])))
	oL = m.Env.PyObject_HasAttrWithError(m, g8, Jx)
	a = m.M
	if oL == -1 {
		cb = oK
		cc = aN
		goto p
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oM = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oM {
		goto be
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oN
	if oN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
be:
	Jy = m.G24
	Jz = m.G23
	if oL != 0 {
		goto gf
	}
	c4 = Jy
gg:
	oO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oO {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = oO + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	oP = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[40])))
	JB = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[82])))
	JC = m.Env.PyDict_SetItem(m, JA, JB, c4)
	a = m.M
	if JC < 0 {
		O = oK
		P = aN
		goto k
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oQ = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < oQ {
		goto bf
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = oR
	if oR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
bf:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oS
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[70])))
	bj = Fn4427(m, JE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	c5 = 60
	if bj == oS {
		h = c5
		i = aN
		goto b
	}
	JF = m.G23
	if bj == JF {
		goto bg
	}
	JG = m.G24
	if bj == JG {
		goto bg
	}
	JH = m.G5
	if bj != JH {
		goto gi
	}
bg:
	JI = m.G23
	oU = base.B2i32(bj == JI)
gj:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if oU == 0 {
		goto gk
	}
	if 1073741823 < e9 {
		goto bh
	}
	oV = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oV
	if oV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bh:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fa
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[70])))
	hb = Fn4427(m, JK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == fa {
		u = fa
		v = c5
		w = aN
		goto f
	}
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[83])))
	oW = m.Env.PyObject_HasAttrWithError(m, hb, JM)
	a = m.M
	if oW == -1 {
		G = fa
		H = c5
		I = aN
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oX = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < oX {
		goto bi
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = oY
	if oY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bi:
	JN = m.G24
	JO = m.G23
	if oW != 0 {
		goto gl
	}
	fb = JN
gm:
	oZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < oZ {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = oZ + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
ab:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o2
	o3 = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[40])))
	JR = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[84])))
	JS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JT = m.Env.PyDict_SetItem(m, JQ, JR, JS)
	a = m.M
	if JT < o2 {
		O = c5
		P = aN
		goto k
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o4 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < o4 {
		goto bj
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = o5
	if o5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bj:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = he
	hf = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[40])))
	JV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[85])))
	JW = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[86])))
	JX = m.Env.PyDict_SetItem(m, JU, JV, JW)
	a = m.M
	if he <= JX {
		goto gp
	}
	k = he
	l = 63
	n = aN
	goto c
gf:
	c4 = Jz
	goto gg
gi:
	oT = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if oT < 0 {
		h = c5
		i = aN
		goto b
	}
	oU = oT
	goto gj
gk:
	if 1073741823 < e9 {
		c7 = c6
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e9 + 1
	JP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c7 = JP
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	o0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < o0 {
		goto ab
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = o1
	if o1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	goto ab
gl:
	fb = JO
	goto gm
gp:
	x = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = JY
	JZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = JZ
	J0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J1
	abr = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abr
	J2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Kh
	Ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Kj
	hg = Fn4430(m, b+64, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	if hg == 0 {
		cF = 65
		goto r
	}
	o6 = 0
	o7 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[40])))
	Kl = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[110])))
	Km = m.Env.PyDict_SetItem(m, Kk, Kl, hg)
	a = m.M
	if !(o6 <= Km) {
		k = o6
		l = 65
		n = 1
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < o8 {
		goto bk
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = o9
	if o9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bk:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pa
	Kn = m.G55
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ko
	pb = 1
	ch = m.Env.PyTuple_FromArray(m, b+64, pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	if ch == 0 {
		o = pa
		p = 0
		q = 75
		r = pb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	pc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < pc {
		pd = ch
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = pc + 1
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pd = Kp
gr:
	fc = 1
	fd = 75
	S = Fn4431(m, pd)
	a = m.M
	if S == 0 {
		cb = fd
		cc = fc
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pe = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pe {
		goto bl
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = pf
	if pf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bl:
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pg
	hj = Fn4432(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hj
	if hj == pg {
		G = S
		H = fd
		I = fc
		goto j
	}
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[95])))
	Kq = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[111])))
	pj = 0
	bk = Fn4433(m, hj, S, pi, pi, Kq, pj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	if bk == pj {
		G = S
		H = fd
		I = fc
		goto j
	}
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == hk {
		fe = hk
		goto gs
	}
	Kr = m.G1
	Ks = m.Env.PyDict_SetItemString(m, bk, Kr+83084, hk)
	a = m.M
	if Ks < 0 {
		G = S
		H = fd
		I = fc
		goto j
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = Kt
gs:
	pk = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < pk {
		goto bm
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = pl
	if pl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
bm:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kw = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[95])))
	hl = Fn4434(m, Kv, Kw, S, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	if hl == 0 {
		o = pm
		p = S
		q = 75
		r = 1
		goto d
	}
	Kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	pn = 0
	po = 1
	pp = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[40])))
	Kz = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[95])))
	KA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KB = m.Env.PyDict_SetItem(m, Ky, Kz, KA)
	a = m.M
	if !(pn <= KB) {
		c = pn
		d = 0
		e = S
		f = 75
		g = po
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pq = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pq {
		goto bn
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pr
	if pr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ps = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ps {
		goto bo
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pt
	if pt != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pu = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < pu {
		goto bp
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = pv
	if pv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bp:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c8
	pw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pw {
		goto bq
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = px
	if px != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	ff = 78
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[95])))
	ci = Fn4427(m, KD)
	a = m.M
	if ci == 0 {
		k = c8
		l = ff
		n = po
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	fg = 1
	py = m.Env.PyTuple_FromArray(m, b+64, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = py
	if py == 0 {
		c = c8
		d = 0
		e = ci
		f = ff
		g = fg
		goto a
	}
	pz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < pz {
		goto br
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = pA
	if pA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
br:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pB {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = pB + 1
gt:
	ao = Fn4431(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	if ao == 0 {
		c = c8
		d = 0
		e = bl
		f = ff
		g = fg
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pC {
		goto bs
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pD
	if pD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bs:
	ho = 0
	ap = Fn4432(m, ao)
	a = m.M
	if ap == ho {
		c = c8
		d = ho
		e = ho
		f = ff
		g = fg
		goto a
	}
	hp = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[109])))
	KE = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	KF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[112])))
	hq = Fn4433(m, ap, ao, pE, pE, KE, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq
	if hq == 0 {
		o = 0
		p = ap
		q = 78
		r = 1
		goto d
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ao == hr {
		fh = hr
		goto bt
	}
	pF = 0
	KG = m.G1
	KH = m.Env.PyDict_SetItemString(m, hq, KG+83084, hr)
	a = m.M
	if pF <= KH {
		goto gu
	}
	c = pF
	d = 0
	e = ap
	f = 78
	g = 1
	goto a
bt:
	pG = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < pG {
		goto bu
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = pH
	if pH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
bu:
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = pI
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[109])))
	KL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hs = Fn4434(m, ap, KK, ao, KL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	if hs == pI {
		goto a9
	}
	KM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	pJ = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[40])))
	KO = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[109])))
	KP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KQ = m.Env.PyDict_SetItem(m, KN, KO, KP)
	a = m.M
	if KQ < 0 {
		goto a9
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pK = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < pK {
		goto bv
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = pL
	if pL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pM = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < pM {
		goto bw
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = pN
	if pN != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	pO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pO {
		goto bx
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = pP
	if pP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bx:
	pQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pQ {
		goto by
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pR
	if pR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
by:
	KR = m.G55
	KS = *(*int32)(unsafe.Add(a, uint32(KR)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KS
	pS = 1
	K = m.Env.PyTuple_FromArray(m, b+64, pS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K != 0 {
		goto gv
	}
	k = 0
	l = 81
	n = pS
	goto c
gu:
	KI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = KI
	goto bt
gv:
	pT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pT {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = pT + 1
gw:
	pU = Fn4431(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pU
	if pU == 0 {
		DF = K
		DG = 81
		goto ba
	}
	pV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pV {
		goto bz
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pW
	if pW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bz:
	fi = 1
	fj = 81
	fk = 0
	KT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn4432(m, KT)
	a = m.M
	if aq == fk {
		fN = fk
		fO = fj
		fP = fi
		goto B
	}
	hv = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[96])))
	KV = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[111])))
	KW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[113])))
	hw = Fn4433(m, aq, KU, pX, pX, KV, KW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	if hw == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	KX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KX == K {
		goto gx
	}
	KY = m.G1
	KZ = m.Env.PyDict_SetItemString(m, hw, KY+83084, K)
	a = m.M
	if KZ < 0 {
		goto bb
	}
gx:
	pY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pY {
		goto bA
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pZ
	if pZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bA:
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[96])))
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = Fn4434(m, aq, K1, K2, K3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	if bm == 0 {
		c = 0
		d = fk
		e = aq
		f = fj
		g = fi
		goto a
	}
	K4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	p0 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[40])))
	K6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[96])))
	K7 = m.Env.PyDict_SetItem(m, K5, K6, bm)
	a = m.M
	if K7 < 0 {
		goto bb
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < p1 {
		goto bB
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = p2
	if p2 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	p3 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < p3 {
		goto bC
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = p4
	if p4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p5 {
		goto bD
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p6
	if p6 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bD:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p7 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < p7 {
		goto bE
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = p8
	if p8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bE:
	p9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p9
	K8 = m.G55
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K9
	qa = 1
	ar = m.Env.PyTuple_FromArray(m, b+64, qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	if ar == 0 {
		o = p9
		p = 0
		q = 86
		r = qa
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qb {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qb + 1
gy:
	qc = Fn4431(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qc
	fl = 1
	fm = 86
	if qc == 0 {
		u = ar
		v = fm
		w = fl
		goto f
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qd {
		goto bF
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qe
	if qe != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bF:
	hz = 0
	La = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn4432(m, La)
	a = m.M
	if ad == hz {
		fN = hz
		fO = fm
		fP = fl
		goto B
	}
	hA = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[114])))
	Lc = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[111])))
	Ld = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[115])))
	bn = Fn4433(m, ad, Lb, qf, qf, Lc, Ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	if bn == 0 {
		c = 0
		d = hz
		e = ad
		f = fm
		g = fl
		goto a
	}
	Le = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Le == hB {
		fn = hB
		goto gz
	}
	Lf = m.G1
	Lg = m.Env.PyDict_SetItemString(m, bn, Lf+83084, hB)
	a = m.M
	if Lg < 0 {
		G = ad
		H = fm
		I = fl
		goto j
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = Lh
gz:
	qg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < qg {
		goto bG
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = qh
	if qh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bG:
	qi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qi
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[114])))
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hC = Fn4434(m, ad, Lj, Lk, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		o = qi
		p = ad
		q = 86
		r = 1
		goto d
	}
	Ll = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	qj = 0
	qk = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[40])))
	Ln = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[114])))
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lp = m.Env.PyDict_SetItem(m, Lm, Ln, Lo)
	a = m.M
	if !(qj <= Lp) {
		c = qj
		d = 0
		e = ad
		f = 86
		g = 1
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ql = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < ql {
		goto bH
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qm
	if qm != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qn {
		goto bI
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qo
	if qo != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qp {
		goto bJ
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qq
	if qq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bJ:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qr = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qr {
		goto bK
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = qs
	if qs != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bK:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c9
	Lq = m.G17
	Lr = *(*int32)(unsafe.Add(a, uint32(Lq)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lr
	fo = 1
	as = m.Env.PyTuple_FromArray(m, b+64, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	hF = 89
	if as == c9 {
		k = c9
		l = hF
		n = fo
		goto c
	}
	qt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qt {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = qt + 1
gA:
	at = Fn4431(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	if at == 0 {
		c = c9
		d = 0
		e = as
		f = hF
		g = fo
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < qu {
		goto bL
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = qv
	if qv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bL:
	hG = 0
	au = Fn4432(m, at)
	a = m.M
	if au == hG {
		c = c9
		d = hG
		e = hG
		f = hF
		g = fo
		goto a
	}
	hH = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[116])))
	Ls = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[111])))
	Lt = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[117])))
	hI = Fn4433(m, au, at, qw, qw, Ls, Lt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hI
	if hI == 0 {
		o = 0
		p = au
		q = 89
		r = 1
		goto d
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == hJ {
		fp = hJ
		goto bM
	}
	qx = 0
	Lu = m.G1
	Lv = m.Env.PyDict_SetItemString(m, hI, Lu+83084, hJ)
	a = m.M
	if qx <= Lv {
		goto gB
	}
	c = qx
	d = 0
	e = au
	f = 89
	g = 1
	goto a
bM:
	qy = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < qy {
		goto bN
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = qz
	if qz != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bN:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = qA
	Lx = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[116])))
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = Fn4434(m, au, Ly, at, Lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	if hK == qA {
		goto bO
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hK)
	a = m.M
	qB = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	LC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[116])))
	LD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LE = m.Env.PyDict_SetItem(m, LB, LC, LD)
	a = m.M
	if LE < 0 {
		goto bO
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qC = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qC {
		goto bP
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qD
	if qD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qE = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < qE {
		goto bQ
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = qF
	if qF != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qG {
		goto bR
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qH
	if qH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bR:
	qI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < qI {
		goto bS
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = qJ
	if qJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bS:
	LF = m.G17
	LG = *(*int32)(unsafe.Add(a, uint32(LF)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LG
	qK = 1
	L = m.Env.PyTuple_FromArray(m, b+64, qK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L != 0 {
		goto gC
	}
	k = 0
	l = 93
	n = qK
	goto c
gB:
	Lw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = Lw
	goto bM
bO:
	DB = 0
	c = DB
	d = DB
	e = au
	f = 89
	g = 1
	goto a
gC:
	qL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qL {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = qL + 1
gD:
	qM = Fn4431(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qM
	if qM == 0 {
		DF = L
		DG = 93
		goto ba
	}
	qN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qN {
		goto bT
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qO
	if qO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bT:
	hN = 1
	hO = 93
	hP = 0
	LH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = Fn4432(m, LH)
	a = m.M
	if aO == hP {
		B = hP
		C = hO
		D = hN
		goto h
	}
	hQ = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[118])))
	LJ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[111])))
	LK = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[119])))
	hR = Fn4433(m, aO, LI, qP, qP, LJ, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	if hR == 0 {
		goto bU
	}
	LL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if LL == L {
		goto gE
	}
	LM = m.G1
	LN = m.Env.PyDict_SetItemString(m, hR, LM+83084, L)
	a = m.M
	if LN < 0 {
		goto bV
	}
gE:
	qQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < qQ {
		goto bW
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = qR
	if qR != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bW:
	LO = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[118])))
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn4434(m, aO, LP, LQ, LR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bo == 0 {
		goto bU
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qS = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[40])))
	LU = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[118])))
	LV = m.Env.PyDict_SetItem(m, LT, LU, bo)
	a = m.M
	if LV < 0 {
		goto bV
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qT {
		goto bX
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qU
	if qU != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qV = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < qV {
		goto bY
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = qW
	if qW != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	qX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < qX {
		goto bZ
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = qY
	if qY != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bZ:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qZ {
		goto b0
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q0
	if q0 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b0:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	da = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[120])))
	LX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[111])))
	LY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[40])))
	LZ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	hV = Fn4435(m, da+735744, LW, hU, LX, LY, LZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	if hV != 0 {
		goto gF
	}
	s = hU
	t = 98
	goto e
bU:
	c = 0
	d = hP
	e = aO
	f = hO
	g = hN
	goto a
bV:
	DA = 0
	c = DA
	d = DA
	e = aO
	f = hO
	g = hN
	goto a
gF:
	L0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	q1 = 0
	q2 = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[40])))
	L4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[120])))
	L6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ma = m.Env.PyDict_SetItem(m, L3, L4, L6)
	a = m.M
	if !(q1 <= Ma) {
		k = q1
		l = 98
		n = 1
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q3 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q3 {
		goto b1
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = q4
	if q4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
b1:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hX
	db = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[122])))
	Mc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[111])))
	Md = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[40])))
	Me = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[123])))
	hY = Fn4435(m, db+735760, Mb, hX, Mc, Md, Me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	if hY == 0 {
		s = hX
		t = 118
		goto e
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	q5 = 0
	q6 = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[40])))
	Mh = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[122])))
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mj = m.Env.PyDict_SetItem(m, Mg, Mh, Mi)
	a = m.M
	if !(q5 <= Mj) {
		k = q5
		l = 118
		n = 1
		goto c
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q7 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < q7 {
		goto b2
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = q8
	if q8 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b2:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	dc = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[124])))
	Ml = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[111])))
	Mm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[40])))
	Mn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[125])))
	h1 = Fn4435(m, dc+735776, Mk, h0, Ml, Mm, Mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		s = h0
		t = 137
		goto e
	}
	Mo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	q9 = 0
	ra = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[40])))
	Mq = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[124])))
	Mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ms = m.Env.PyDict_SetItem(m, Mp, Mq, Mr)
	a = m.M
	if !(q9 <= Ms) {
		k = q9
		l = 137
		n = 1
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rb = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < rb {
		goto b3
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = rc
	if rc != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
b3:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h3
	dd = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	Mu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[111])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	h4 = Fn4435(m, dd+735792, Mt, h3, Mu, Mv, Mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if h4 == 0 {
		s = h3
		t = 178
		goto e
	}
	Mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h4)
	a = m.M
	rd = 0
	re = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[40])))
	Mz = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[126])))
	MA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MB = m.Env.PyDict_SetItem(m, My, Mz, MA)
	a = m.M
	if !(rd <= MB) {
		k = rd
		l = 178
		n = 1
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rf = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < rf {
		goto b4
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = rg
	if rg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
b4:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h6
	de = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	MD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[111])))
	ME = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	MF = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[129])))
	h7 = Fn4435(m, de+735808, MC, h6, MD, ME, MF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		s = h6
		t = 229
		goto e
	}
	MG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	MH = m.G1
	fq = 0
	MI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MJ = *(*int32)(unsafe.Add(a, uint32(MH)+uint32(_consts[130])))
	rh = m.Env.PyObject_CallObject(m, MJ, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MI)+56)) = rh
	h8 = 1
	h9 = 229
	if rh == fq {
		B = fq
		C = h9
		D = h8
		goto h
	}
	MK = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[75])))
	ri = Fn4427(m, ML)
	a = m.M
	if ri == 0 {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MM = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	*(*int32)(unsafe.Add(a, uint32(MM)+8)) = ri
	MN = m.G2
	*(*int32)(unsafe.Add(a, uint32(ia)+72)) = MN + 2324
	fr = 0
	rj = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[40])))
	MP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[128])))
	MQ = m.Env.PyDict_SetItem(m, MO, MP, ia)
	a = m.M
	if MQ < fr {
		c = fr
		d = fr
		e = fr
		f = h9
		g = h8
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rk = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rk {
		goto b5
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rl
	if rl != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
b5:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	df = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[87])))
	MS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[111])))
	MT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[40])))
	MU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[131])))
	id = Fn4435(m, df+735824, MR, ic, MS, MT, MU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		s = ic
		t = 249
		goto e
	}
	MV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	MW = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(rm)+64)) = ie
	rn = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rn {
		ro = rm
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = rn + 1
	MX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = MX
gG:
	rp = 0
	rq = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[40])))
	MZ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[87])))
	M0 = m.Env.PyDict_SetItem(m, MY, MZ, ro)
	a = m.M
	if !(rp <= M0) {
		k = rp
		l = 249
		n = 1
		goto c
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rr = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rr {
		goto b6
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = rs
	if rs != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
b6:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ih
	dg = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[133])))
	M2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[111])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[40])))
	M4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[134])))
	ii = Fn4435(m, dg+735840, M1, ih, M2, M3, M4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	if ii == 0 {
		s = ih
		t = 259
		goto e
	}
	M5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	rt = 0
	ru = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[40])))
	M7 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[133])))
	M8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M9 = m.Env.PyDict_SetItem(m, M6, M7, M8)
	a = m.M
	if !(rt <= M9) {
		k = rt
		l = 259
		n = 1
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rv = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < rv {
		goto b7
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = rw
	if rw != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
b7:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	dh = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[135])))
	Nb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[111])))
	Nc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[40])))
	Nd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[136])))
	il = Fn4435(m, dh+735856, Na, ik, Nb, Nc, Nd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = il
	if il == 0 {
		s = ik
		t = 277
		goto e
	}
	Ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	rx = 0
	ry = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[40])))
	Ng = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[135])))
	Nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ni = m.Env.PyDict_SetItem(m, Nf, Ng, Nh)
	a = m.M
	if !(rx <= Ni) {
		k = rx
		l = 277
		n = 1
		goto c
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rz = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < rz {
		goto b8
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rA
	if rA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
b8:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	di = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[137])))
	Nk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[111])))
	Nl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[40])))
	Nm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[138])))
	io = Fn4435(m, di+735872, Nj, in, Nk, Nl, Nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io == 0 {
		s = in
		t = 280
		goto e
	}
	Nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	rB = 0
	rC = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[40])))
	Np = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[137])))
	Nq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nr = m.Env.PyDict_SetItem(m, No, Np, Nq)
	a = m.M
	if !(rB <= Nr) {
		k = rB
		l = 280
		n = 1
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rD = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < rD {
		goto b9
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = rE
	if rE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
b9:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rF
	iq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	if iq == 0 {
		s = rF
		t = 283
		goto e
	}
	dj = 1
	ir = 283
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[139])))
	Nu = m.G23
	Nv = m.Env.PyDict_SetItem(m, iq, Nt, Nu)
	a = m.M
	if Nv < 0 {
		h = ir
		i = dj
		goto b
	}
	dk = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[88])))
	rG = 0
	Nx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111])))
	Ny = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	Nz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[140])))
	aP = Fn4435(m, dk+735888, Nw, rG, Nx, Ny, Nz)
	a = m.M
	if aP == rG {
		h = ir
		i = dj
		goto b
	}
	NA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aP)+68)) = is
	rH = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < rH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = rH + 1
	it = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rI = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < rI {
		goto ac
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = rJ
	if rJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ac:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rK
	rL = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[40])))
	NC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[88])))
	ND = m.Env.PyDict_SetItem(m, NB, NC, aP)
	a = m.M
	if !(rK <= ND) {
		rM = 0
		c = rM
		d = rM
		e = aP
		f = ir
		g = dj
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < rN {
		goto ca
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = rO
	if rO != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ca:
	rP = 355
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		cb = rP
		cc = dj
		goto p
	}
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[139])))
	NG = m.G23
	NH = m.Env.PyDict_SetItem(m, av, NF, NG)
	a = m.M
	if NH < 0 {
		G = av
		H = rP
		I = dj
		goto j
	}
	rQ = 0
	dl = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[89])))
	NJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	NK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[40])))
	NL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[141])))
	iu = Fn4435(m, dl+735904, NI, rQ, NJ, NK, NL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	if iu == 0 {
		o = rQ
		p = av
		q = 355
		r = 1
		goto d
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	NN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(NN)+68)) = av
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
	if dm == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm
	if dm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	rR = 0
	rS = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[40])))
	NP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[89])))
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NR = m.Env.PyDict_SetItem(m, NO, NP, NQ)
	a = m.M
	if !(rR <= NR) {
		k = rR
		l = 355
		n = 1
		goto c
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rT = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < rT {
		goto cb
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = rU
	if rU != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
cb:
	rV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[52])))
	iw = Fn4427(m, NT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iw
	if iw == 0 {
		s = rV
		t = 381
		goto e
	}
	dn = 1
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[142])))
	rW = m.Env.PyObject_HasAttrWithError(m, iw, NV)
	a = m.M
	if rW == -1 {
		k = 0
		l = 381
		n = dn
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rX = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rX {
		goto cc
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rY
	if rY != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
cc:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iy
	if rW == iy {
		goto gH
	}
	iz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	if iz != 0 {
		goto gI
	}
	s = iy
	t = 382
	goto e
l:
	Dz = 0
	y = Dz
	z = Dz
	A = V
	goto g
u:
	se = 409
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		cb = se
		cc = dn
		goto p
	}
	Og = m.G1
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[139])))
	Oi = m.G23
	Oj = m.Env.PyDict_SetItem(m, aw, Oh, Oi)
	a = m.M
	if Oj < 0 {
		G = aw
		H = se
		I = dn
		goto j
	}
	sf = 0
	dq = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[90])))
	Ol = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[111])))
	Om = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[40])))
	On = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	iD = Fn4435(m, dq+735952, Ok, sf, Ol, Om, On)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iD
	if iD != 0 {
		goto gJ
	}
	o = sf
	p = aw
	q = 409
	r = 1
	goto d
cd:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	goto u
gH:
	r7 = 406
	dp = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[144])))
	r8 = 0
	N9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[111])))
	Oa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[40])))
	Ob = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[145])))
	bp = Fn4435(m, dp+735936, N8, r8, N9, Oa, Ob)
	a = m.M
	if bp == r8 {
		h = r7
		i = dn
		goto b
	}
	Oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	r9 = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[40])))
	Oe = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[144])))
	Of = m.Env.PyDict_SetItem(m, Od, Oe, bp)
	a = m.M
	if 0 <= Of {
		goto gK
	}
	sa = 0
	c = sa
	d = sa
	e = bp
	f = r7
	g = dn
	goto a
gI:
	iA = 382
	NW = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+uint32(_consts[139])))
	NY = m.G23
	NZ = m.Env.PyDict_SetItem(m, iz, NX, NY)
	a = m.M
	if NZ < 0 {
		V = iA
		goto l
	}
	do = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[144])))
	rZ = 0
	N1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[111])))
	N2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[40])))
	N3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[146])))
	aQ = Fn4435(m, do+735920, N0, rZ, N1, N2, N3)
	a = m.M
	if aQ == rZ {
		V = iA
		goto l
	}
	N4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ)+68)) = iB
	r0 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < r0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = r0 + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < r1 {
		goto ae
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = r2
	if r2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
ae:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r3
	r4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[40])))
	N6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[144])))
	N7 = m.Env.PyDict_SetItem(m, N5, N6, aQ)
	a = m.M
	if !(r3 <= N7) {
		y = 0
		z = aQ
		A = iA
		goto g
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < r5 {
		goto u
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = r6
	if r6 == 0 {
		sd = aQ
		goto cd
	}
	goto u
gK:
	sb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sb {
		goto u
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sc
	if sc != 0 {
		goto u
	}
	sd = bp
	goto cd
gJ:
	Oo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	Op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Op)+68)) = aw
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	if dr == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr
	if dr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
af:
	sg = 0
	sh = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[40])))
	Or = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[90])))
	Os = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ot = m.Env.PyDict_SetItem(m, Oq, Or, Os)
	a = m.M
	if !(sg <= Ot) {
		k = sg
		l = 409
		n = 1
		goto c
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	si = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < si {
		goto ce
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = sj
	if sj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
ce:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sk
	iF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	if iF == 0 {
		s = sk
		t = 475
		goto e
	}
	ds = 1
	iG = 475
	Ou = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[139])))
	Ow = m.G23
	Ox = m.Env.PyDict_SetItem(m, iF, Ov, Ow)
	a = m.M
	if Ox < 0 {
		h = iG
		i = ds
		goto b
	}
	dt = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[91])))
	sl = 0
	Oz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[111])))
	OA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[40])))
	OB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[147])))
	aR = Fn4435(m, dt+735968, Oy, sl, Oz, OA, OB)
	a = m.M
	if aR == sl {
		h = iG
		i = ds
		goto b
	}
	OC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aR)+68)) = iH
	sm = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < sm {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = sm + 1
	iI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sn = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < sn {
		goto ag
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = so
	if so != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
ag:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sp
	sq = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[40])))
	OE = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[91])))
	OF = m.Env.PyDict_SetItem(m, OD, OE, aR)
	a = m.M
	if !(sp <= OF) {
		sr = 0
		c = sr
		d = sr
		e = aR
		f = iG
		g = ds
		goto a
	}
	ss = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ss {
		goto cf
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = st
	if st != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	su = 493
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		cb = su
		cc = ds
		goto p
	}
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[139])))
	OI = m.G23
	OJ = m.Env.PyDict_SetItem(m, ax, OH, OI)
	a = m.M
	if OJ < 0 {
		G = ax
		H = su
		I = ds
		goto j
	}
	sv = 0
	du = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[148])))
	OL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[111])))
	OM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[40])))
	ON = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[149])))
	iJ = Fn4435(m, du+735984, OK, sv, OL, OM, ON)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		o = sv
		p = ax
		q = 493
		r = 1
		goto d
	}
	OO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iJ)
	a = m.M
	OP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(OP)+68)) = ax
	dv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dv {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv + 1
	if dv == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dv
	if dv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	sw = 0
	sx = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[40])))
	OR = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[148])))
	OS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OT = m.Env.PyDict_SetItem(m, OQ, OR, OS)
	a = m.M
	if !(sw <= OT) {
		k = sw
		l = 493
		n = 1
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sy = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < sy {
		goto cg
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = sz
	if sz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cg:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	dw = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[105])))
	OV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111])))
	OW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[40])))
	OX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[150])))
	iM = Fn4435(m, dw+736000, OU, iL, OV, OW, OX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	if iM == 0 {
		s = iL
		t = 533
		goto e
	}
	OY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	sA = 0
	sB = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[40])))
	O0 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[105])))
	O1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O2 = m.Env.PyDict_SetItem(m, OZ, O0, O1)
	a = m.M
	if !(sA <= O2) {
		k = sA
		l = 533
		n = 1
		goto c
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sC = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < sC {
		goto ch
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = sD
	if sD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
ch:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iO
	dx = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[151])))
	O4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[111])))
	O5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[40])))
	O6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[152])))
	iP = Fn4435(m, dx+736016, O3, iO, O4, O5, O6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	if iP == 0 {
		s = iO
		t = 545
		goto e
	}
	O7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	O8 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(sE)+64)) = iQ
	sF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < sF {
		sG = sE
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = sF + 1
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sG = O9
gL:
	sH = 0
	sI = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[40])))
	Pb = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[151])))
	Pc = m.Env.PyDict_SetItem(m, Pa, Pb, sG)
	a = m.M
	if !(sH <= Pc) {
		k = sH
		l = 545
		n = 1
		goto c
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < sJ {
		goto ci
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = sK
	if sK != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
ci:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iS
	dy = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	Pe = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
	Pf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[40])))
	Pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[154])))
	iT = Fn4435(m, dy+736032, Pd, iS, Pe, Pf, Pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == 0 {
		s = iS
		t = 611
		goto e
	}
	Ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Pi = m.G1
	fs = 0
	Pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pk = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[130])))
	sL = m.Env.PyObject_CallObject(m, Pk, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Pj)+56)) = sL
	iU = 1
	iV = 611
	if sL == fs {
		B = fs
		C = iV
		D = iU
		goto h
	}
	Pl = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[148])))
	sM = Fn4427(m, Pm)
	a = m.M
	if sM == 0 {
		B = fs
		C = iV
		D = iU
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pn = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	*(*int32)(unsafe.Add(a, uint32(Pn)+8)) = sM
	Po = m.G2
	*(*int32)(unsafe.Add(a, uint32(iW)+72)) = Po + 2325
	ft = 0
	sN = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[40])))
	Pq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[92])))
	Pr = m.Env.PyDict_SetItem(m, Pp, Pq, iW)
	a = m.M
	if Pr < ft {
		c = ft
		d = ft
		e = ft
		f = iV
		g = iU
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sO = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < sO {
		goto cj
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = sP
	if sP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cj:
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sQ
	Ps = m.G1
	Pt = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[52])))
	dz = Fn4427(m, Pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dz
	if dz == 0 {
		s = sQ
		t = 659
		goto e
	}
	Pu = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[155])))
	Pv = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Pv)+72))
	if sS == 0 {
		goto gM
	}
	Pw = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, dz, sR)
	a = m.M
	bq = Pw
gN:
	Z = 1
	sT = 659
	if bq == 0 {
		cb = sT
		cc = Z
		goto p
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sU = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < sU {
		goto ck
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = sV
	if sV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Py = m.G1
	Pz = *(*int32)(unsafe.Add(a, uint32(Py)+uint32(_consts[156])))
	sW = m.Env.PyObject_HasAttrWithError(m, bq, Pz)
	a = m.M
	if sW != -1 {
		goto gO
	}
	sX = 0
	c = sX
	d = sX
	e = bq
	f = sT
	g = Z
	goto a
gM:
	Px = m.Env.PyObject_GetAttr(m, dz, sR)
	a = m.M
	bq = Px
	goto gN
gO:
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cl
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cl:
	iZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[40])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[111])))
	s2 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[157])))
	if sW == 0 {
		goto gP
	}
	s3 = 660
	s4 = m.G1
	s5 = 0
	PA = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[158])))
	br = Fn4435(m, s4+736048, s2, s5, s1, s0, PA)
	a = m.M
	if br == s5 {
		h = s3
		i = Z
		goto b
	}
	PB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	s6 = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[40])))
	PD = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[157])))
	PE = m.Env.PyDict_SetItem(m, PC, PD, br)
	a = m.M
	if PE < 0 {
		Dw = br
		Dx = s3
		goto cm
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s7 {
		goto C
	}
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = s8
	if s8 == 0 {
		tf = br
		goto cn
	}
C:
	tg = 669
	dA = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[159])))
	th = 0
	PL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[111])))
	PM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	PN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	bt = Fn4435(m, dA+736080, PK, th, PL, PM, PN)
	a = m.M
	if bt == th {
		h = tg
		i = Z
		goto b
	}
	PO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	ti = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[40])))
	PQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[159])))
	PR = m.Env.PyDict_SetItem(m, PP, PQ, bt)
	a = m.M
	if 0 <= PR {
		goto gQ
	}
	tj = 0
	c = tj
	d = tj
	e = bt
	f = tg
	g = Z
	goto a
cm:
	Dy = 0
	c = Dy
	d = Dy
	e = Dw
	f = Dx
	g = Z
	goto a
cn:
	m.Env.X_Py_Dealloc(m, tf)
	a = m.M
	goto C
gP:
	s9 = 665
	ta = m.G1
	tb = 0
	PF = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[161])))
	bs = Fn4435(m, ta+736064, s2, tb, s1, s0, PF)
	a = m.M
	if bs == tb {
		h = s9
		i = Z
		goto b
	}
	PG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	tc = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[40])))
	PI = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[157])))
	PJ = m.Env.PyDict_SetItem(m, PH, PI, bs)
	a = m.M
	if PJ < 0 {
		Dw = bs
		Dx = s9
		goto cm
	}
	td = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < td {
		goto C
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = te
	if te != 0 {
		goto C
	}
	tf = bs
	goto cn
gQ:
	tk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tk {
		goto co
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tl
	if tl != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
co:
	tm = 714
	dB = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[162])))
	tn = 0
	PT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[111])))
	PU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[40])))
	PV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[163])))
	bu = Fn4435(m, dB+736096, PS, tn, PT, PU, PV)
	a = m.M
	if bu == tn {
		h = tm
		i = Z
		goto b
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	to = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[40])))
	PY = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[162])))
	PZ = m.Env.PyDict_SetItem(m, PX, PY, bu)
	a = m.M
	if !(0 <= PZ) {
		tp = 0
		c = tp
		d = tp
		e = bu
		f = tm
		g = Z
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < tq {
		goto cp
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = tr
	if tr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cp:
	ts = 733
	dC = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[164])))
	tt = 0
	P1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[111])))
	P2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40])))
	P3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[165])))
	bv = Fn4435(m, dC+736112, P0, tt, P1, P2, P3)
	a = m.M
	if bv == tt {
		h = ts
		i = Z
		goto b
	}
	P4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	tu = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[40])))
	P6 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[164])))
	P7 = m.Env.PyDict_SetItem(m, P5, P6, bv)
	a = m.M
	if !(0 <= P7) {
		tv = 0
		c = tv
		d = tv
		e = bv
		f = ts
		g = Z
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tw {
		goto cq
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tx
	if tx != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cq:
	P8 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[52])))
	dD = Fn4427(m, P9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	if dD == 0 {
		cF = 805
		goto r
	}
	Qa = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[166])))
	Qb = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Qb)+72))
	if tz == 0 {
		goto gR
	}
	Qc = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, dD, ty)
	a = m.M
	i0 = Qc
gS:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i0
	if i0 == 0 {
		goto ai
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tA = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < tA {
		goto cr
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = tB
	if tB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
cr:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i2
	Qe = m.G1
	Qf = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[52])))
	dE = Fn4427(m, Qf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	if dE == i2 {
		Dv = i2
		goto cs
	}
	Qg = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[54])))
	Qh = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Qh)+72))
	if tD == 0 {
		goto gT
	}
	Qi = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, dE, tC)
	a = m.M
	bw = Qi
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	if bw == 0 {
		goto ai
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tE = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < tE {
		goto ct
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = tF
	if tF != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
ct:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i4
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[52])))
	dF = Fn4427(m, Ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF == i4 {
		Dv = i4
		goto cs
	}
	Qm = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[167])))
	Qn = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(Qn)+72))
	if tH == 0 {
		goto gV
	}
	Qo = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, dF, tG)
	a = m.M
	T = Qo
gW:
	if T == 0 {
		goto ai
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tI = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < tI {
		goto cu
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = tJ
	if tJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cu:
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tK
	Qq = m.G1
	Qr = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[52])))
	dG = Fn4427(m, Qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dG
	if dG != 0 {
		goto gX
	}
	o = T
	p = tK
	q = 805
	r = 1
	goto d
gR:
	Qd = m.Env.PyObject_GetAttr(m, dD, ty)
	a = m.M
	i0 = Qd
	goto gS
ai:
	k = 0
	l = 805
	n = 1
	goto c
cs:
	s = Dv
	t = 805
	goto e
gT:
	Qj = m.Env.PyObject_GetAttr(m, dE, tC)
	a = m.M
	bw = Qj
	goto gU
gV:
	Qp = m.Env.PyObject_GetAttr(m, dF, tG)
	a = m.M
	T = Qp
	goto gW
gX:
	Qs = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[168])))
	Qt = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Qt)+72))
	if tM == 0 {
		goto gY
	}
	Qu = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, dG, tL)
	a = m.M
	aS = Qu
gZ:
	if aS != 0 {
		goto g0
	}
	fN = T
	fO = 805
	fP = 1
	goto B
gY:
	Qv = m.Env.PyObject_GetAttr(m, dG, tL)
	a = m.M
	aS = Qv
	goto gZ
g0:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tN = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < tN {
		goto cv
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = tO
	if tO != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cv:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	i8 = m.Env.PySet_New(m, i7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i8
	if i8 == 0 {
		W = aS
		X = T
		Y = i7
		aI = 805
		aJ = 1
		goto n
	}
	i9 = 1
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qx = m.Env.PySet_Add(m, i8, Qw)
	a = m.M
	if Qx < 0 {
		fM = T
		goto D
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tP = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < tP {
		goto cw
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = tQ
	if tQ != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cw:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = tR
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qz = m.Env.PySet_Add(m, Qy, bw)
	a = m.M
	if Qz < tR {
		fM = T
		goto D
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tS {
		goto cx
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tT
	if tT != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cx:
	tU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tU
	QA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QB = m.Env.PySet_Add(m, QA, T)
	a = m.M
	if QB < tU {
		fM = T
		goto D
	}
	tV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < tV {
		goto cy
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = tW
	if tW != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cy:
	tX = 0
	QC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QD = m.Env.PySet_Add(m, QC, aS)
	a = m.M
	if QD < tX {
		fM = tX
		goto D
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < tY {
		goto cz
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = tZ
	if tZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cz:
	t0 = 806
	jb = 0
	QE = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[52])))
	aT = Fn4427(m, QF)
	a = m.M
	if aT == jb {
		B = jb
		C = t0
		D = i9
		goto h
	}
	QG = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[169])))
	QH = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(QH)+72))
	if t2 == 0 {
		goto g1
	}
	QI = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, aT, t1)
	a = m.M
	bx = QI
g2:
	if bx != 0 {
		goto g3
	}
	c = aT
	d = jb
	e = 0
	f = t0
	g = i9
	goto a
D:
	c = aS
	d = fM
	e = 0
	f = 805
	g = i9
	goto a
g1:
	QJ = m.Env.PyObject_GetAttr(m, aT, t1)
	a = m.M
	bx = QJ
	goto g2
g3:
	t3 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t3 {
		goto cA
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t4
	if t4 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cA:
	t5 = 1
	QK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = m.Env.PyObject_RichCompare(m, QK, bx, t5)
	a = m.M
	if E == 0 {
		t6 = 0
		c = t6
		d = bx
		e = t6
		f = 805
		g = 1
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t7 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < t7 {
		goto cB
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = t8
	if t8 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	t9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < t9 {
		goto cC
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ua
	if ua != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cC:
	QL = m.G23
	if E == QL {
		goto cD
	}
	QM = m.G24
	if E == QM {
		goto cD
	}
	QN = m.G5
	if E != QN {
		goto g4
	}
cD:
	QO = m.G23
	ud = base.B2i32(E == QO)
g5:
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if ud == 0 {
		goto g6
	}
	if 1073741823 < by {
		goto cE
	}
	ue = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ue
	if ue != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cE:
	jd = 807
	QP = m.G1
	QQ = *(*int32)(unsafe.Add(a, uint32(QP)+uint32(_consts[52])))
	aU = Fn4427(m, QQ)
	a = m.M
	if aU == 0 {
		V = jd
		goto l
	}
	QR = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[170])))
	QS = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(QS)+72))
	if ug == 0 {
		goto g7
	}
	QT = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, aU, uf)
	a = m.M
	ay = QT
g8:
	if ay != 0 {
		goto g9
	}
	y = aU
	z = 0
	A = jd
	goto g
aj:
	Du = 0
	c = Du
	d = kM
	e = Du
	f = kN
	g = kO
	goto a
E:
	Dt = 0
	c = Dt
	d = fJ
	e = Dt
	f = fK
	g = fL
	goto a
F:
	c = fG
	d = fH
	e = 0
	f = fI
	g = 1
	goto a
g4:
	ub = 0
	uc = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if ub <= uc {
		ud = uc
		goto g5
	}
	fG = E
	fH = ub
	fI = 805
	goto F
q:
	uO = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[40])))
	Rk = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[171])))
	Rl = m.Env.PyDict_SetItem(m, Rj, Rk, aa)
	a = m.M
	if 0 <= Rl {
		goto ha
	}
	y = 0
	z = aa
	A = 805
	goto g
g7:
	QU = m.Env.PyObject_GetAttr(m, aU, uf)
	a = m.M
	ay = QU
	goto g8
g6:
	if 1073741823 < by {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by + 1
	if by == 1073741823 {
		aa = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		aa = E
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aa = E
	goto q
g9:
	uh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uh {
		goto cF
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ui
	if ui != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cF:
	QV = m.G1
	QW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[52])))
	aV = Fn4427(m, QW)
	a = m.M
	if aV == 0 {
		kM = ay
		kN = jd
		kO = t5
		goto aj
	}
	QX = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[172])))
	QY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QY)+72))
	if uk == 0 {
		goto hb
	}
	QZ = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, aV, uj)
	a = m.M
	je = QZ
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = je
	if je != 0 {
		goto hd
	}
	W = aV
	X = ay
	Y = 0
	aI = 807
	aJ = 1
	goto n
hb:
	Q0 = m.Env.PyObject_GetAttr(m, aV, uj)
	a = m.M
	je = Q0
	goto hc
hd:
	ul = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ul {
		goto cG
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = um
	if um != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cG:
	un = 0
	Q1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = m.Env.PySequence_Contains(m, Q1, ay)
	a = m.M
	if !(un <= uo) {
		c = 0
		d = ay
		e = un
		f = 807
		g = 1
		goto a
	}
	up = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < up {
		goto cH
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = uq
	if uq != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cH:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ur = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < ur {
		goto cI
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = us
	if us != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cI:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	uu = 1
	if uo == uu {
		goto he
	}
	Q2 = m.G24
	uv = *(*int32)(unsafe.Add(a, uint32(Q2)))
	if 1073741823 < uv {
		goto hf
	}
	Q3 = m.G24
	*(*int32)(unsafe.Add(a, uint32(Q3))) = uv + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q4 = m.G24
	aa = Q4
	goto q
he:
	Q5 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[52])))
	dH = Fn4427(m, Q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	if dH == 0 {
		o = ut
		p = 0
		q = 808
		r = uu
		goto d
	}
	Q7 = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[54])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(Q8)+72))
	if ux == 0 {
		goto hg
	}
	Q9 = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, dH, uw)
	a = m.M
	az = Q9
hh:
	if az != 0 {
		goto hi
	}
	u = 0
	v = 808
	w = 1
	goto f
hg:
	Ra = m.Env.PyObject_GetAttr(m, dH, uw)
	a = m.M
	az = Ra
	goto hh
hi:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uy {
		goto cJ
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = uz
	if uz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cJ:
	uA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uA
	Rb = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[52])))
	dI = Fn4427(m, Rc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dI
	if dI == 0 {
		o = az
		p = uA
		q = 808
		r = 1
		goto d
	}
	Rd = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[173])))
	Re = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(Re)+72))
	if uC == 0 {
		goto hj
	}
	Rf = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, dI, uB)
	a = m.M
	bz = Rf
hk:
	uD = 1
	uE = 808
	if bz == 0 {
		fJ = az
		fK = uE
		fL = uD
		goto E
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uF = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uF {
		goto cK
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = uG
	if uG != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
cK:
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uH
	uI = m.Env.PySequence_Contains(m, bz, az)
	a = m.M
	if uH <= uI {
		goto hl
	}
	c = bz
	d = az
	e = 0
	f = uE
	g = uD
	goto a
hj:
	Rg = m.Env.PyObject_GetAttr(m, dI, uB)
	a = m.M
	bz = Rg
	goto hk
hl:
	uJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uJ {
		goto cL
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uK
	if uK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cL:
	uL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < uL {
		goto cM
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = uM
	if uM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cM:
	Rh = m.G24
	Ri = m.G23
	if uI == 1 {
		goto hm
	}
	dJ = Rh
hn:
	uN = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < uN {
		aa = dJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = uN + 1
	aa = dJ
	goto q
hm:
	dJ = Ri
	goto hn
ha:
	uP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < uP {
		goto cN
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = uQ
	if uQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cN:
	dK = 809
	fu = 0
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[171])))
	ae = Fn4427(m, Rn)
	a = m.M
	if ae == fu {
		fE = fu
		fF = dK
		goto G
	}
	Ro = m.G23
	if ae == Ro {
		goto cO
	}
	Rp = m.G24
	if ae == Rp {
		goto cO
	}
	Rq = m.G5
	if ae != Rq {
		goto ho
	}
cO:
	Rr = m.G23
	uS = base.B2i32(ae == Rr)
hp:
	uT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < uT {
		goto cP
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = uU
	if uU != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cP:
	if uS == 0 {
		goto hq
	}
	Rs = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[162])))
	uV = Fn4427(m, Rt)
	a = m.M
	if uV == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uV
hr:
	uX = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[40])))
	Rx = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[174])))
	Ry = m.Env.PyDict_SetItem(m, Rw, Rx, cj)
	a = m.M
	if 0 <= Ry {
		goto hs
	}
	y = 0
	z = cj
	A = dK
	goto g
G:
	fG = 0
	fH = fE
	fI = fF
	goto F
ho:
	uR = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if 0 <= uR {
		uS = uR
		goto hp
	}
	y = ae
	z = 0
	A = dK
	goto g
hq:
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[159])))
	uW = Fn4427(m, Rv)
	a = m.M
	if uW == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uW
	goto hr
hs:
	uY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uY {
		goto cQ
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uZ
	if uZ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cQ:
	ji = 811
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		fD = ji
		goto H
	}
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[175])))
	RB = m.G5
	RC = m.Env.PyDict_SetItem(m, af, RA, RB)
	a = m.M
	if RC < 0 {
		goto I
	}
	RD = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[176])))
	RF = m.G5
	RG = m.Env.PyDict_SetItem(m, af, RE, RF)
	a = m.M
	if RG < 0 {
		goto I
	}
	RH = m.G1
	RI = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[177])))
	RJ = m.G24
	RK = m.Env.PyDict_SetItem(m, af, RI, RJ)
	a = m.M
	if RK < 0 {
		goto I
	}
	dL = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[94])))
	u0 = 0
	RM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[111])))
	RN = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[40])))
	RO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[178])))
	aA = Fn4435(m, dL+736128, RL, u0, RM, RN, RO)
	a = m.M
	if aA == u0 {
		goto I
	}
	RP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	RQ = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = jj
	u1 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < u1 {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = u1 + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = af
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	if dM == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM
	if dM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ak:
	u2 = 0
	u3 = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[40])))
	RS = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[94])))
	RT = m.Env.PyDict_SetItem(m, RR, RS, aA)
	a = m.M
	if u2 <= RT {
		goto hu
	}
	fG = aA
	fH = u2
	fI = ji
	goto F
H:
	Ds = 0
	y = Ds
	z = Ds
	A = fD
	goto g
I:
	y = 0
	z = af
	A = ji
	goto g
hu:
	u4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < u4 {
		goto cR
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = u5
	if u5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	jk = 863
	jl = 0
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[171])))
	aW = Fn4427(m, RV)
	a = m.M
	if aW == jl {
		fE = jl
		fF = jk
		goto G
	}
	RW = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[94])))
	aX = Fn4427(m, RX)
	a = m.M
	if aX == 0 {
		fG = aW
		fH = jl
		fI = jk
		goto F
	}
	RY = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[180])))
	RZ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(RZ)+76))
	if u7 == 0 {
		goto hv
	}
	R0 = m.T0[u7].(func(*base.Module, int32, int32, int32) int32)(m, aX, u6, aW)
	a = m.M
	u8 = R0
hw:
	u9 = 0
	if u9 <= u8 {
		goto hx
	}
	c = aW
	d = u9
	e = aX
	f = jk
	g = 1
	goto a
hv:
	R1 = m.Env.PyObject_SetAttr(m, aX, u6, aW)
	a = m.M
	u8 = R1
	goto hw
hx:
	va = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < va {
		goto cS
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vb
	if vb != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cS:
	vc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vc {
		goto cT
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vd
	if vd != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cT:
	ve = 865
	dN = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[181])))
	vf = 0
	R3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[111])))
	R4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	R5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[182])))
	bA = Fn4435(m, dN+736144, R2, vf, R3, R4, R5)
	a = m.M
	if bA == vf {
		V = ve
		goto l
	}
	R6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	vg = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[40])))
	R8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[181])))
	R9 = m.Env.PyDict_SetItem(m, R7, R8, bA)
	a = m.M
	if !(0 <= R9) {
		y = 0
		z = bA
		A = ve
		goto g
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vh {
		goto cU
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vi
	if vi != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cU:
	jm = 883
	dO = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	vj = 0
	Sb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[111])))
	Sc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[40])))
	Sd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[183])))
	ab = Fn4435(m, dO+736160, Sa, vj, Sb, Sc, Sd)
	a = m.M
	if ab == vj {
		V = jm
		goto l
	}
	Se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	jn = 0
	Sf = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[130])))
	vk = m.Env.PyObject_CallObject(m, Sg, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = vk
	if vk == jn {
		goto cV
	}
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[148])))
	vl = Fn4427(m, Si)
	a = m.M
	if vl == 0 {
		goto cV
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Sj)+8)) = vl
	Sk = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Sk + 2326
	vm = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[40])))
	Sm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[93])))
	Sn = m.Env.PyDict_SetItem(m, Sl, Sm, ab)
	a = m.M
	if 0 <= Sn {
		goto hy
	}
	y = 0
	z = ab
	A = jm
	goto g
cV:
	c = 0
	d = jn
	e = ab
	f = jm
	g = 1
	goto a
hy:
	vn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < vn {
		goto cW
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = vo
	if vo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cW:
	vp = 953
	dP = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[184])))
	vq = 0
	Sp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[111])))
	Sq = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[40])))
	Sr = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[185])))
	bB = Fn4435(m, dP+736176, So, vq, Sp, Sq, Sr)
	a = m.M
	if bB == vq {
		V = vp
		goto l
	}
	Ss = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	vr = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[40])))
	Su = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[184])))
	Sv = m.Env.PyDict_SetItem(m, St, Su, bB)
	a = m.M
	if !(0 <= Sv) {
		y = 0
		z = bB
		A = vp
		goto g
	}
	vs = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vs {
		goto cX
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vt
	if vt != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cX:
	vu = 962
	dQ = m.G1
	Sw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[186])))
	vv = 0
	Sx = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[111])))
	Sy = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[40])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[187])))
	bC = Fn4435(m, dQ+736192, Sw, vv, Sx, Sy, Sz)
	a = m.M
	if bC == vv {
		V = vu
		goto l
	}
	SA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	vw = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[40])))
	SC = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[186])))
	SD = m.Env.PyDict_SetItem(m, SB, SC, bC)
	a = m.M
	if !(0 <= SD) {
		y = 0
		z = bC
		A = vu
		goto g
	}
	vx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vx {
		goto cY
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = vy
	if vy != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cY:
	vz = 967
	dR = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[188])))
	vA = 0
	SF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[111])))
	SG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[40])))
	SH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[189])))
	bD = Fn4435(m, dR+736208, SE, vA, SF, SG, SH)
	a = m.M
	if bD == vA {
		V = vz
		goto l
	}
	SI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	vB = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[40])))
	SK = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[188])))
	SL = m.Env.PyDict_SetItem(m, SJ, SK, bD)
	a = m.M
	if !(0 <= SL) {
		y = 0
		z = bD
		A = vz
		goto g
	}
	vC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vC {
		goto cZ
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = vD
	if vD != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cZ:
	vE = 985
	dS = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[190])))
	vF = 0
	SN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[111])))
	SO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[40])))
	SP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[191])))
	bE = Fn4435(m, dS+736224, SM, vF, SN, SO, SP)
	a = m.M
	if bE == vF {
		V = vE
		goto l
	}
	SQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	vG = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[40])))
	SS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[190])))
	ST = m.Env.PyDict_SetItem(m, SR, SS, bE)
	a = m.M
	if !(0 <= ST) {
		y = 0
		z = bE
		A = vE
		goto g
	}
	vH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vH {
		goto c0
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vI
	if vI != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
c0:
	vJ = 1003
	dT = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[192])))
	vK = 0
	SV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[111])))
	SW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[40])))
	SX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[193])))
	aY = Fn4435(m, dT+736240, SU, vK, SV, SW, SX)
	a = m.M
	if aY == vK {
		V = vJ
		goto l
	}
	SY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	SZ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jo
	vL = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vL {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vL + 1
hz:
	vM = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[40])))
	S1 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[192])))
	S2 = m.Env.PyDict_SetItem(m, S0, S1, aY)
	a = m.M
	if !(0 <= S2) {
		y = 0
		z = aY
		A = vJ
		goto g
	}
	vN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < vN {
		goto c1
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = vO
	if vO != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
c1:
	vP = 1075
	dU = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[195])))
	vQ = 0
	S4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[111])))
	S5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[40])))
	S6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[196])))
	aZ = Fn4435(m, dU+736256, S3, vQ, S4, S5, S6)
	a = m.M
	if aZ == vQ {
		V = vP
		goto l
	}
	S7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	S8 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = jp
	vR = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < vR {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = vR + 1
hA:
	vS = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[40])))
	Ta = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[195])))
	Tb = m.Env.PyDict_SetItem(m, S9, Ta, aZ)
	a = m.M
	if !(0 <= Tb) {
		y = 0
		z = aZ
		A = vP
		goto g
	}
	vT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < vT {
		goto c2
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = vU
	if vU != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c2:
	vV = 1132
	Tc = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[192])))
	a0 = Fn4427(m, Td)
	a = m.M
	if a0 == 0 {
		fD = vV
		goto H
	}
	Te = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[198])))
	Tf = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(Tf)+76))
	if vX == 0 {
		goto hB
	}
	Tg = m.G23
	Th = m.T0[vX].(func(*base.Module, int32, int32, int32) int32)(m, a0, vW, Tg)
	a = m.M
	vY = Th
hC:
	if 0 <= vY {
		goto hD
	}
	y = 0
	z = a0
	A = vV
	goto g
hB:
	Ti = m.G23
	Tj = m.Env.PyObject_SetAttr(m, a0, vW, Ti)
	a = m.M
	vY = Tj
	goto hC
hD:
	vZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vZ {
		goto c3
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = v0
	if v0 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
c3:
	v1 = 1133
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[195])))
	a1 = Fn4427(m, Tl)
	a = m.M
	if a1 == 0 {
		fD = v1
		goto H
	}
	Tm = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[198])))
	Tn = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(Tn)+76))
	if v3 == 0 {
		goto hE
	}
	To = m.G23
	Tp = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, a1, v2, To)
	a = m.M
	v4 = Tp
hF:
	if 0 <= v4 {
		goto hG
	}
	y = 0
	z = a1
	A = v1
	goto g
hE:
	Tq = m.G23
	Tr = m.Env.PyObject_SetAttr(m, a1, v2, Tq)
	a = m.M
	v4 = Tr
	goto hF
hG:
	v5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < v5 {
		goto c4
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = v6
	if v6 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
c4:
	jq = 1140
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		V = jq
		goto l
	}
	Ts = m.G1
	Tt = *(*int32)(unsafe.Add(a, uint32(Ts)+uint32(_consts[192])))
	bF = Fn4427(m, Tt)
	a = m.M
	if bF == 0 {
		y = 0
		z = ac
		A = jq
		goto g
	}
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Tv
	v7 = 1
	ck = Fn4430(m, b+64, v7)
	a = m.M
	if ck == 0 {
		kI = bF
		kJ = ac
		kK = jq
		kL = v7
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	Tw = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tx
	v8 = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v8
	if v8 != 0 {
		goto hH
	}
	W = bF
	X = ck
	Y = ac
	aI = 1140
	aJ = 1
	goto n
al:
	c = kI
	d = 0
	e = kJ
	f = kK
	g = kL
	goto a
hH:
	v9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < v9 {
		goto c5
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wa
	if wa != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
c5:
	wb = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wb {
		goto c6
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = wc
	if wc != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
c6:
	wd = 0
	j = 1
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[201])))
	TA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TB = m.Env.PyDict_SetItem(m, ac, Tz, TA)
	a = m.M
	if !(wd <= TB) {
		c = 0
		d = wd
		e = ac
		f = 1140
		g = j
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	we = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < we {
		goto c7
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = wf
	if wf != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
c7:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = js
	wg = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[40])))
	TD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[202])))
	TE = m.Env.PyDict_SetItem(m, TC, TD, ac)
	a = m.M
	if !(js <= TE) {
		c = 0
		d = js
		e = ac
		f = 1139
		g = j
		goto a
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < wh {
		goto c8
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = wi
	if wi != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c8:
	wj = 1144
	aB = 0
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[59])))
	ag = Fn4427(m, TG)
	a = m.M
	if ag == aB {
		G = aB
		H = wj
		I = j
		goto j
	}
	TH = m.G23
	if ag == TH {
		goto c9
	}
	TI = m.G24
	if ag == TI {
		goto c9
	}
	TJ = m.G5
	if ag != TJ {
		goto hI
	}
c9:
	TK = m.G23
	wm = base.B2i32(ag == TK)
hJ:
	wn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < wn {
		goto da
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = wo
	if wo != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
da:
	if wm == 0 {
		goto J
	}
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[192])))
	bG = Fn4427(m, TM)
	a = m.M
	if bG != 0 {
		goto hK
	}
	u = aB
	v = 1145
	w = j
	goto f
hI:
	wk = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if 0 <= wk {
		wm = wk
		goto hJ
	}
	wl = 0
	c = wl
	d = wl
	e = ag
	f = wj
	g = j
	goto a
am:
	W = kF
	X = kG
	Y = 0
	aI = kH
	aJ = 1
	goto n
J:
	wM = 1149
	T6 = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[61])))
	ah = Fn4427(m, T7)
	a = m.M
	if ah == 0 {
		G = aB
		H = wM
		I = j
		goto j
	}
	T8 = m.G23
	if ah == T8 {
		goto db
	}
	T9 = m.G24
	if ah == T9 {
		goto db
	}
	Ua = m.G5
	if ah != Ua {
		goto hL
	}
db:
	Ub = m.G23
	wP = base.B2i32(ah == Ub)
hM:
	wQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < wQ {
		goto dc
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = wR
	if wR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
dc:
	if wP == 0 {
		goto K
	}
	Uc = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[192])))
	bK = Fn4427(m, Ud)
	a = m.M
	if bK != 0 {
		goto hN
	}
	u = aB
	v = 1150
	w = j
	goto f
hK:
	TN = m.G1
	TO = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = TO
	wp = 1
	jt = Fn4430(m, b+64, wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jt
	if jt == 0 {
		o = 0
		p = bG
		q = 1145
		r = wp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TQ
	bH = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bH == 0 {
		wq = 0
		c = wq
		d = wq
		e = bG
		f = 1145
		g = 1
		goto a
	}
	wr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wr {
		goto dd
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ws
	if ws != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dd:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wt = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < wt {
		goto de
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = wu
	if wu != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
de:
	wv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wv
	TR = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[202])))
	jv = Fn4427(m, TS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv
	if jv == 0 {
		kF = wv
		kG = bH
		kH = 1145
		goto am
	}
	TT = m.G1
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[205])))
	TV = m.Env.PyObject_SetItem(m, jv, TU, bH)
	a = m.M
	if !(0 <= TV) {
		ww = 0
		c = ww
		d = bH
		e = ww
		f = 1145
		g = 1
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wx = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < wx {
		goto df
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = wy
	if wy != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wz {
		goto dg
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wA
	if wA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dg:
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[195])))
	bI = Fn4427(m, TX)
	a = m.M
	if bI == 0 {
		eu = 0
		ev = 1147
		goto x
	}
	wB = 0
	jx = m.Env.PyList_New(m, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jx
	if jx == 0 {
		kF = wB
		kG = bI
		kH = 1147
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	TY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(TY)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TZ
	bJ = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bJ == 0 {
		fJ = bI
		fK = 1147
		fL = 1
		goto E
	}
	wC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wC {
		goto dh
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wD
	if wD != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dh:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wE = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < wE {
		goto di
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = wF
	if wF != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
di:
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wG
	T1 = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[202])))
	jz = Fn4427(m, T2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jz
	if jz == 0 {
		o = wG
		p = bJ
		q = 1147
		r = 1
		goto d
	}
	wH = 0
	T3 = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[207])))
	T5 = m.Env.PyObject_SetItem(m, jz, T4, bJ)
	a = m.M
	if !(wH <= T5) {
		c = 0
		d = wH
		e = bJ
		f = 1147
		g = 1
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wI = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < wI {
		goto dj
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = wJ
	if wJ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < wK {
		goto J
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = wL
	if wL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto J
hL:
	wN = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if 0 <= wN {
		wP = wN
		goto hM
	}
	wO = 0
	c = wO
	d = wO
	e = ah
	f = wM
	g = j
	goto a
K:
	w3 = 1153
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[63])))
	ai = Fn4427(m, Uo)
	a = m.M
	if ai == 0 {
		G = aB
		H = w3
		I = j
		goto j
	}
	Up = m.G23
	if ai == Up {
		goto dk
	}
	Uq = m.G24
	if ai == Uq {
		goto dk
	}
	Ur = m.G5
	if ai != Ur {
		goto hO
	}
dk:
	Us = m.G23
	w6 = base.B2i32(ai == Us)
hP:
	w7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w7 {
		goto dl
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = w8
	if w8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
dl:
	if w6 == 0 {
		goto L
	}
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[192])))
	bM = Fn4427(m, Uu)
	a = m.M
	if bM != 0 {
		goto hQ
	}
	u = aB
	v = 1154
	w = j
	goto f
hN:
	Ue = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Uf
	wS = 1
	jB = Fn4430(m, b+64, wS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jB
	if jB == 0 {
		o = 0
		p = bK
		q = 1150
		r = wS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bK
	Ug = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uh
	bL = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bL == 0 {
		wT = 0
		c = wT
		d = wT
		e = bK
		f = 1150
		g = 1
		goto a
	}
	wU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < wU {
		goto dm
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = wV
	if wV != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dm:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wW = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < wW {
		goto dn
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = wX
	if wX != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dn:
	wY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wY
	Ui = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[202])))
	jD = Fn4427(m, Uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD
	if jD == 0 {
		kF = wY
		kG = bL
		kH = 1150
		goto am
	}
	Uk = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[210])))
	Um = m.Env.PyObject_SetItem(m, jD, Ul, bL)
	a = m.M
	if !(0 <= Um) {
		fN = bL
		fO = 1150
		fP = 1
		goto B
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	wZ = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < wZ {
		goto do
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = w0
	if w0 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < w1 {
		goto K
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = w2
	if w2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto K
hO:
	w4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if 0 <= w4 {
		w6 = w4
		goto hP
	}
	w5 = 0
	c = w5
	d = ai
	e = w5
	f = w3
	g = j
	goto a
L:
	xk = 1157
	UE = m.G1
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[66])))
	aj = Fn4427(m, UF)
	a = m.M
	if aj == 0 {
		G = aB
		H = xk
		I = j
		goto j
	}
	UG = m.G23
	if aj == UG {
		goto dp
	}
	UH = m.G24
	if aj == UH {
		goto dp
	}
	UI = m.G5
	if aj != UI {
		goto hR
	}
dp:
	UJ = m.G23
	xn = base.B2i32(aj == UJ)
hS:
	xo = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < xo {
		goto dq
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = xp
	if xp != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dq:
	if xn == 0 {
		goto M
	}
	UK = m.G1
	UL = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[192])))
	bO = Fn4427(m, UL)
	a = m.M
	if bO != 0 {
		goto hT
	}
	u = aB
	v = 1158
	w = j
	goto f
hQ:
	Uv = m.G1
	Uw = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Uw
	w9 = 1
	jF = Fn4430(m, b+64, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jF
	if jF == 0 {
		o = bM
		p = 0
		q = 1154
		r = w9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uy
	bN = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bN == 0 {
		fJ = bM
		fK = 1154
		fL = 1
		goto E
	}
	xa = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < xa {
		goto dr
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = xb
	if xb != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
dr:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xc = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < xc {
		goto ds
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = xd
	if xd != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
ds:
	xe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xe
	Uz = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(Uz)+uint32(_consts[202])))
	jH = Fn4427(m, UA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jH
	if jH == 0 {
		o = xe
		p = bN
		q = 1154
		r = 1
		goto d
	}
	xf = 0
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[213])))
	UD = m.Env.PyObject_SetItem(m, jH, UC, bN)
	a = m.M
	if !(xf <= UD) {
		c = 0
		d = xf
		e = bN
		f = 1154
		g = 1
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xg = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < xg {
		goto dt
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = xh
	if xh != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xi = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < xi {
		goto L
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = xj
	if xj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto L
hR:
	xl = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if 0 <= xl {
		xn = xl
		goto hS
	}
	xm = 0
	c = xm
	d = xm
	e = aj
	f = xk
	g = j
	goto a
M:
	xC = 1161
	dV = m.G1
	UV = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[98])))
	xD = 0
	UW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[111])))
	UX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[40])))
	UY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[214])))
	bQ = Fn4435(m, dV+736272, UV, xD, UW, UX, UY)
	a = m.M
	if bQ == xD {
		h = xC
		i = j
		goto b
	}
	UZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	xE = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[40])))
	U1 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[98])))
	U2 = m.Env.PyDict_SetItem(m, U0, U1, bQ)
	a = m.M
	if 0 <= U2 {
		goto hU
	}
	xF = 0
	c = xF
	d = bQ
	e = xF
	f = xC
	g = j
	goto a
hT:
	UM = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UN
	xq = 1
	jJ = Fn4430(m, b+64, xq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jJ
	if jJ == 0 {
		o = 0
		p = bO
		q = 1158
		r = xq
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	UO = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UP
	bP = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if bP == 0 {
		xr = 0
		c = xr
		d = xr
		e = bO
		f = 1158
		g = 1
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xs {
		goto du
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xt
	if xt != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
du:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xu = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < xu {
		goto dv
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = xv
	if xv != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
dv:
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xw
	UQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[202])))
	jL = Fn4427(m, UR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jL
	if jL == 0 {
		o = bP
		p = xw
		q = 1158
		r = 1
		goto d
	}
	xx = 0
	US = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[217])))
	UU = m.Env.PyObject_SetItem(m, jL, UT, bP)
	a = m.M
	if !(xx <= UU) {
		c = 0
		d = bP
		e = xx
		f = 1158
		g = 1
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	xy = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < xy {
		goto dw
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = xz
	if xz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < xA {
		goto M
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = xB
	if xB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto M
hU:
	xG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xG {
		goto dx
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xH
	if xH != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dx:
	xI = 1171
	dW = m.G1
	U3 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[99])))
	xJ = 0
	U4 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[111])))
	U5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[218])))
	a2 = Fn4435(m, dW+736288, U3, xJ, U4, U5, U6)
	a = m.M
	if a2 == xJ {
		h = xI
		i = j
		goto b
	}
	U7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	U8 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(U8)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = jN
	xK = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xK {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = xK + 1
hV:
	xL = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[40])))
	Va = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[99])))
	Vb = m.Env.PyDict_SetItem(m, U9, Va, a2)
	a = m.M
	if !(0 <= Vb) {
		xM = 0
		c = xM
		d = a2
		e = xM
		f = xI
		g = j
		goto a
	}
	xN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < xN {
		goto dy
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = xO
	if xO != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
dy:
	xP = 1192
	dX = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[100])))
	xQ = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[111])))
	Ve = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[40])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[220])))
	bR = Fn4435(m, dX+736304, Vc, xQ, Vd, Ve, Vf)
	a = m.M
	if bR == xQ {
		h = xP
		i = j
		goto b
	}
	Vg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	xR = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[40])))
	Vi = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[100])))
	Vj = m.Env.PyDict_SetItem(m, Vh, Vi, bR)
	a = m.M
	if !(0 <= Vj) {
		xS = 0
		c = xS
		d = bR
		e = xS
		f = xP
		g = j
		goto a
	}
	xT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < xT {
		goto dz
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = xU
	if xU != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dz:
	xV = 1195
	dY = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[97])))
	xW = 0
	Vl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[111])))
	Vm = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[40])))
	Vn = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[221])))
	a3 = Fn4435(m, dY+736320, Vk, xW, Vl, Vm, Vn)
	a = m.M
	if a3 == xW {
		h = xV
		i = j
		goto b
	}
	Vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Vp = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = jO
	xX = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < xX {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = xX + 1
hW:
	xY = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[40])))
	Vr = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[97])))
	Vs = m.Env.PyDict_SetItem(m, Vq, Vr, a3)
	a = m.M
	if !(0 <= Vs) {
		xZ = 0
		c = xZ
		d = a3
		e = xZ
		f = xV
		g = j
		goto a
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < x0 {
		goto dA
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = x1
	if x1 != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
dA:
	x2 = 1262
	dZ = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[101])))
	x3 = 0
	Vu = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[111])))
	Vv = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	Vw = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[223])))
	bS = Fn4435(m, dZ+736336, Vt, x3, Vu, Vv, Vw)
	a = m.M
	if bS == x3 {
		h = x2
		i = j
		goto b
	}
	Vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	x4 = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[40])))
	Vz = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[101])))
	VA = m.Env.PyDict_SetItem(m, Vy, Vz, bS)
	a = m.M
	if !(0 <= VA) {
		x5 = 0
		c = x5
		d = bS
		e = x5
		f = x2
		g = j
		goto a
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < x6 {
		goto dB
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = x7
	if x7 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dB:
	x8 = 1273
	d0 = m.G1
	VB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[224])))
	x9 = 0
	VC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[111])))
	VD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[40])))
	VE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[225])))
	bT = Fn4435(m, d0+736352, VB, x9, VC, VD, VE)
	a = m.M
	if bT == x9 {
		h = x8
		i = j
		goto b
	}
	VF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ya = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[40])))
	VH = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[224])))
	VI = m.Env.PyDict_SetItem(m, VG, VH, bT)
	a = m.M
	if !(0 <= VI) {
		yb = 0
		c = yb
		d = bT
		e = yb
		f = x8
		g = j
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yc {
		goto dC
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yd
	if yd != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
dC:
	ye = 1291
	d1 = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[102])))
	yf = 0
	VK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[111])))
	VL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[40])))
	VM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[226])))
	a4 = Fn4435(m, d1+736368, VJ, yf, VK, VL, VM)
	a = m.M
	if a4 == yf {
		h = ye
		i = j
		goto b
	}
	VN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	VO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = jP
	yg = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yg {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = yg + 1
hX:
	yh = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[40])))
	VQ = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[102])))
	VR = m.Env.PyDict_SetItem(m, VP, VQ, a4)
	a = m.M
	if !(0 <= VR) {
		yi = 0
		c = yi
		d = a4
		e = yi
		f = ye
		g = j
		goto a
	}
	yj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < yj {
		goto dD
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = yk
	if yk != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
dD:
	yl = 1313
	d2 = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	ym = 0
	VT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[111])))
	VU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[40])))
	VV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[227])))
	bU = Fn4435(m, d2+736384, VS, ym, VT, VU, VV)
	a = m.M
	if bU == ym {
		h = yl
		i = j
		goto b
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	yn = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[40])))
	VY = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[103])))
	VZ = m.Env.PyDict_SetItem(m, VX, VY, bU)
	a = m.M
	if !(0 <= VZ) {
		yo = 0
		c = yo
		d = bU
		e = yo
		f = yl
		g = j
		goto a
	}
	yp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < yp {
		goto dE
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = yq
	if yq != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
dE:
	yr = 1317
	d3 = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[228])))
	ys = 0
	V1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[111])))
	V2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	V3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[229])))
	bV = Fn4435(m, d3+736400, V0, ys, V1, V2, V3)
	a = m.M
	if bV == ys {
		h = yr
		i = j
		goto b
	}
	V4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	yt = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[40])))
	V6 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[228])))
	V7 = m.Env.PyDict_SetItem(m, V5, V6, bV)
	a = m.M
	if !(0 <= V7) {
		yu = 0
		c = yu
		d = bV
		e = yu
		f = yr
		g = j
		goto a
	}
	yv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < yv {
		goto dF
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = yw
	if yw != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
dF:
	yx = 1323
	d4 = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[230])))
	yy = 0
	V9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[111])))
	Wa = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	Wb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[231])))
	bW = Fn4435(m, d4+736416, V8, yy, V9, Wa, Wb)
	a = m.M
	if bW == yy {
		h = yx
		i = j
		goto b
	}
	Wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	yz = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[40])))
	We = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[230])))
	Wf = m.Env.PyDict_SetItem(m, Wd, We, bW)
	a = m.M
	if !(0 <= Wf) {
		yA = 0
		c = yA
		d = bW
		e = yA
		f = yx
		g = j
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < yB {
		goto dG
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = yC
	if yC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dG:
	yD = 1335
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cD = yD
		cE = j
		goto s
	}
	Wg = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[232])))
	Wi = m.G5
	Wj = m.Env.PyDict_SetItem(m, aC, Wh, Wi)
	a = m.M
	if Wj < 0 {
		kM = aC
		kN = yD
		kO = j
		goto aj
	}
	yE = 0
	d5 = m.G1
	Wk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[233])))
	Wl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[111])))
	Wm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[40])))
	Wn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[234])))
	jQ = Fn4435(m, d5+736432, Wk, yE, Wl, Wm, Wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jQ
	if jQ != 0 {
		goto hY
	}
	o = aC
	p = yE
	q = 1335
	r = 1
	goto d
s:
	u = 0
	v = cD
	w = cE
	goto f
hY:
	Wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Wp)+68)) = aC
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6 + 1
	if d6 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6
	if d6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	yF = 0
	yG = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[40])))
	Wr = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[233])))
	Ws = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wt = m.Env.PyDict_SetItem(m, Wq, Wr, Ws)
	a = m.M
	if !(yF <= Wt) {
		u = yF
		v = 1335
		w = 1
		goto f
	}
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yH = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < yH {
		goto dH
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = yI
	if yI != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
dH:
	yJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yJ
	yK = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yK
	if yK == 0 {
		s = yJ
		t = 1355
		goto e
	}
	Wu = m.G1
	Wv = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Wv
	d7 = 1
	d8 = 1355
	yL = 0
	bX = Fn4430(m, b+64, d7)
	a = m.M
	if bX == yL {
		B = yL
		C = d8
		D = d7
		goto h
	}
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[233])))
	cl = Fn4427(m, Wx)
	a = m.M
	if cl == 0 {
		yM = 0
		c = yM
		d = bX
		e = yM
		f = d8
		g = d7
		goto a
	}
	cm = m.Env.PyList_New(m, int32(0))
	a = m.M
	if cm != 0 {
		goto hZ
	}
	Dr = 0
h0:
	c = Dr
	d = bX
	e = cl
	f = d8
	g = d7
	goto a
hZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Wz
	cn = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	if cn == 0 {
		Dr = cm
		goto h0
	}
	yN = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < yN {
		goto dI
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = yO
	if yO != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dI:
	yP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < yP {
		goto dJ
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = yQ
	if yQ != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dJ:
	yR = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < yR {
		goto dK
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = yS
	if yS != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
dK:
	WA = m.G1
	jS = 0
	WB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WC = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[201])))
	WD = m.Env.PyDict_SetItem(m, WB, WC, cn)
	a = m.M
	if WD < jS {
		B = jS
		C = d8
		D = d7
		goto h
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yT {
		goto dL
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yU
	if yU != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
dL:
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WF
	d9 = 1
	co = Fn4430(m, b+64, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	if co == 0 {
		goto dM
	}
	WG = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(WG)+uint32(_consts[230])))
	bY = Fn4427(m, WH)
	a = m.M
	if bY == 0 {
		goto dM
	}
	jT = 0
	cp = m.Env.PyList_New(m, jT)
	a = m.M
	if cp != 0 {
		goto h1
	}
	Dp = bY
	Dq = jT
h2:
	c = Dp
	d = Dq
	e = 0
	f = 1356
	g = d9
	goto a
dM:
	Dp = 0
	Dq = jS
	goto h2
h1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = co
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WJ
	cq = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if cq == 0 {
		c = bY
		d = jT
		e = cp
		f = 1356
		g = d9
		goto a
	}
	yV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yV {
		goto dN
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yW
	if yW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	yX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < yX {
		goto dO
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = yY
	if yY != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dO:
	yZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < yZ {
		goto dP
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = y0
	if y0 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
dP:
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WM = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[207])))
	WN = m.Env.PyDict_SetItem(m, WL, WM, cq)
	a = m.M
	if !(0 <= WN) {
		y1 = 0
		c = y1
		d = cq
		e = y1
		f = d8
		g = d9
		goto a
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < y2 {
		goto dQ
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = y3
	if y3 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dQ:
	y4 = 0
	y5 = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[40])))
	WP = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[237])))
	WQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WR = m.Env.PyDict_SetItem(m, WO, WP, WQ)
	a = m.M
	if !(y4 <= WR) {
		u = y4
		v = 1354
		w = d9
		goto f
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y6 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < y6 {
		goto dR
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = y7
	if y7 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
dR:
	y8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y8
	WS = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[59])))
	a5 = Fn4427(m, WT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	y9 = 1
	if a5 == 0 {
		o = y8
		p = 0
		q = 1359
		r = y9
		goto d
	}
	WU = m.G23
	if a5 == WU {
		goto dS
	}
	WV = m.G24
	if a5 == WV {
		goto dS
	}
	WW = m.G5
	if a5 != WW {
		goto h3
	}
dS:
	WX = m.G23
	fv = a5
	zc = base.B2i32(a5 != WX)
h4:
	zd = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < zd {
		goto dT
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = ze
	if ze != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
dT:
	zf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zf
	if zc != 0 {
		goto N
	}
	zg = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WZ
	W0 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W0
	zh = Fn4430(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zh
	if zh != 0 {
		goto h5
	}
	o = zf
	p = 0
	q = 1360
	r = y9
	goto d
h3:
	za = 0
	zb = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if !(za <= zb) {
		u = za
		v = 1359
		w = 1
		goto f
	}
	WY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = WY
	zc = base.B2i32(zb == 0)
	goto h4
N:
	ec = 1
	zv = 1363
	fw = 0
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[61])))
	ak = Fn4427(m, Xc)
	a = m.M
	if ak == fw {
		B = fw
		C = zv
		D = ec
		goto h
	}
	Xd = m.G23
	if ak == Xd {
		goto dU
	}
	Xe = m.G24
	if ak == Xe {
		goto dU
	}
	Xf = m.G5
	if ak != Xf {
		goto h6
	}
dU:
	Xg = m.G23
	zx = base.B2i32(ak == Xg)
h7:
	zy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zy {
		goto dV
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = zz
	if zz != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dV:
	if zx == 0 {
		goto dW
	}
	zA = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Xh
	Xi = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xi
	jW = 1364
	a6 = Fn4430(m, b+64, 2)
	a = m.M
	if a6 == 0 {
		B = fw
		C = jW
		D = ec
		goto h
	}
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[233])))
	b1 = Fn4427(m, Xk)
	a = m.M
	if b1 == 0 {
		Dl = a6
		Dm = fw
		Dn = jW
		Do = ec
		goto dX
	}
	zB = 0
	ct = m.Env.PyList_New(m, zB)
	a = m.M
	if ct == zB {
		kI = a6
		kJ = b1
		kK = jW
		kL = ec
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	Xl = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Xm
	zC = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zC
	if zC != 0 {
		goto h8
	}
	W = a6
	X = ct
	Y = b1
	aI = 1364
	aJ = 1
	goto n
h5:
	ea = 1
	eb = 1360
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[233])))
	bZ = Fn4427(m, W2)
	a = m.M
	if bZ == 0 {
		cD = eb
		cE = ea
		goto s
	}
	zi = 0
	cr = m.Env.PyList_New(m, zi)
	a = m.M
	if cr == zi {
		B = bZ
		C = eb
		D = ea
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	W3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W3
	W4 = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W5
	b0 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b0 == 0 {
		c = 0
		d = bZ
		e = cr
		f = eb
		g = ea
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zj = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < zj {
		goto dY
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = zk
	if zk != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zl {
		goto dZ
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zm
	if zm != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dZ:
	zn = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < zn {
		goto d0
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = zo
	if zo != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
d0:
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[237])))
	cs = Fn4427(m, W7)
	a = m.M
	if cs == 0 {
		zp = 0
		c = b0
		d = zp
		e = zp
		f = eb
		g = ea
		goto a
	}
	zq = 0
	W8 = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[205])))
	Xa = m.Env.PyObject_SetItem(m, cs, W9, b0)
	a = m.M
	if !(zq <= Xa) {
		c = b0
		d = zq
		e = cs
		f = eb
		g = ea
		goto a
	}
	zr = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < zr {
		goto d1
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = zs
	if zs != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
d1:
	zt = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < zt {
		goto N
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = zu
	if zu != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto N
h6:
	zw = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if 0 <= zw {
		zx = zw
		goto h7
	}
	ew = ak
	ex = zv
	ey = ec
	goto t
dX:
	c = Dl
	d = Dm
	e = 0
	f = Dn
	g = Do
	goto a
dW:
	Xt = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[63])))
	a7 = Fn4427(m, Xu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	zQ = 1
	if a7 != 0 {
		goto h9
	}
	Di = 1367
	Dj = zQ
ia:
	Dk = 0
	o = Dk
	p = Dk
	q = Di
	r = Dj
	goto d
h8:
	zD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < zD {
		goto d2
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = zE
	if zE != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
d2:
	zF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < zF {
		goto d3
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = zG
	if zG != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
d3:
	zH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < zH {
		goto d4
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = zI
	if zI != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
d4:
	zJ = 1
	zK = 1364
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[237])))
	cu = Fn4427(m, Xo)
	a = m.M
	if cu == 0 {
		cD = zK
		cE = zJ
		goto s
	}
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[210])))
	Xr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xs = m.Env.PyObject_SetItem(m, cu, Xq, Xr)
	a = m.M
	if !(0 <= Xs) {
		zL = 0
		c = zL
		d = cu
		e = zL
		f = zK
		g = zJ
		goto a
	}
	zM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < zM {
		goto d5
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = zN
	if zN != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
d5:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zO = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < zO {
		goto d6
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = zP
	if zP != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto dW
h9:
	Xv = m.G23
	if a7 == Xv {
		goto d7
	}
	Xw = m.G24
	if a7 == Xw {
		goto d7
	}
	Xx = m.G5
	if a7 != Xx {
		goto ib
	}
d7:
	Xy = m.G23
	fx = a7
	zT = base.B2i32(a7 != Xy)
ic:
	zU = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < zU {
		goto d8
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = zV
	if zV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
d8:
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zW
	if zT != 0 {
		goto O
	}
	zX = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XA
	XB = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XB
	zY = Fn4430(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zY
	if zY != 0 {
		goto id
	}
	o = zW
	p = 0
	q = 1368
	r = zQ
	goto d
ib:
	zR = 0
	zS = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if !(zR <= zS) {
		u = zR
		v = 1367
		w = 1
		goto f
	}
	Xz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fx = Xz
	zT = base.B2i32(zS == 0)
	goto ic
O:
	ef = 1
	Ac = 1371
	fy = 0
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[66])))
	al = Fn4427(m, XN)
	a = m.M
	if al == fy {
		B = fy
		C = Ac
		D = ef
		goto h
	}
	XO = m.G23
	if al == XO {
		goto d9
	}
	XP = m.G24
	if al == XP {
		goto d9
	}
	XQ = m.G5
	if al != XQ {
		goto ie
	}
d9:
	XR = m.G23
	Ae = base.B2i32(al == XR)
ig:
	Af = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Af {
		goto ea
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Ag
	if Ag != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ea:
	if Ae == 0 {
		goto eb
	}
	Ah = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XS
	XT = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XT
	jZ = 1372
	a8 = Fn4430(m, b+64, 2)
	a = m.M
	if a8 == 0 {
		B = fy
		C = jZ
		D = ef
		goto h
	}
	XU = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[233])))
	b4 = Fn4427(m, XV)
	a = m.M
	if b4 == 0 {
		Dl = a8
		Dm = fy
		Dn = jZ
		Do = ef
		goto dX
	}
	Ai = 0
	cx = m.Env.PyList_New(m, Ai)
	a = m.M
	if cx == Ai {
		kI = a8
		kJ = b4
		kK = jZ
		kL = ef
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	XW = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XX
	Aj = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Aj
	if Aj != 0 {
		goto ih
	}
	W = a8
	X = cx
	Y = b4
	aI = 1372
	aJ = 1
	goto n
id:
	ed = 1
	ee = 1368
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[233])))
	b2 = Fn4427(m, XD)
	a = m.M
	if b2 == 0 {
		cD = ee
		cE = ed
		goto s
	}
	zZ = 0
	cv = m.Env.PyList_New(m, zZ)
	a = m.M
	if cv == zZ {
		B = b2
		C = ee
		D = ed
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	XE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XE
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XG
	b3 = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if b3 == 0 {
		c = 0
		d = b2
		e = cv
		f = ee
		g = ed
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z0 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < z0 {
		goto ec
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = z1
	if z1 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	z2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < z2 {
		goto ed
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = z3
	if z3 != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ed:
	z4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < z4 {
		goto ee
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = z5
	if z5 != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ee:
	XH = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[237])))
	cw = Fn4427(m, XI)
	a = m.M
	if cw == 0 {
		z6 = 0
		c = b3
		d = z6
		e = z6
		f = ee
		g = ed
		goto a
	}
	z7 = 0
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[213])))
	XL = m.Env.PyObject_SetItem(m, cw, XK, b3)
	a = m.M
	if !(z7 <= XL) {
		c = b3
		d = z7
		e = cw
		f = ee
		g = ed
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < z8 {
		goto ef
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = z9
	if z9 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ef:
	Aa = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Aa {
		goto O
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = Ab
	if Ab != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto O
ie:
	Ad = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if 0 <= Ad {
		Ae = Ad
		goto ig
	}
	ew = al
	ex = Ac
	ey = ef
	goto t
eb:
	Ax = 0
	eg = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[246])))
	X5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[111])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[40])))
	X7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[247])))
	j1 = Fn4435(m, eg+736448, X4, Ax, X5, X6, X7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j1
	if j1 != 0 {
		goto ii
	}
	s = Ax
	t = 1375
	goto e
ih:
	Ak = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ak {
		goto eg
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Al
	if Al != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
eg:
	Am = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Am {
		goto eh
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = An
	if An != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
eh:
	Ao = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Ao {
		goto ei
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Ap
	if Ap != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ei:
	Aq = 1
	Ar = 1372
	XY = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[237])))
	cy = Fn4427(m, XZ)
	a = m.M
	if cy == 0 {
		cD = Ar
		cE = Aq
		goto s
	}
	X0 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[217])))
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X3 = m.Env.PyObject_SetItem(m, cy, X1, X2)
	a = m.M
	if !(0 <= X3) {
		As = 0
		c = As
		d = cy
		e = As
		f = Ar
		g = Aq
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < At {
		goto ej
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Au
	if Au != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ej:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Av = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < Av {
		goto ek
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = Aw
	if Aw != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eb
ii:
	X8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	Ay = 0
	Az = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[40])))
	Ya = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[246])))
	Yb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yc = m.Env.PyDict_SetItem(m, X9, Ya, Yb)
	a = m.M
	if !(Ay <= Yc) {
		u = Ay
		v = 1375
		w = 1
		goto f
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AA = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < AA {
		goto el
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = AB
	if AB != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
el:
	AC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AC
	j3 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	if j3 == 0 {
		s = AC
		t = 1382
		goto e
	}
	a9 = 1
	j4 = 1382
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[232])))
	Yf = m.G5
	Yg = m.Env.PyDict_SetItem(m, j3, Ye, Yf)
	a = m.M
	if Yg < 0 {
		h = j4
		i = a9
		goto b
	}
	eh = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[104])))
	AD = 0
	Yi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	Yj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	Yk = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[248])))
	aD = Fn4435(m, eh+736464, Yh, AD, Yi, Yj, Yk)
	a = m.M
	if aD == AD {
		h = j4
		i = a9
		goto b
	}
	Yl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Ym = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(aD)+64)) = j5
	AE = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < AE {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(j5))) = AE + 1
ij:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aD)+68)) = j6
	AF = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < AF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j6))) = AF + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AG = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < AG {
		goto ao
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = AH
	if AH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
ao:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AI
	AJ = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[40])))
	Yo = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[104])))
	Yp = m.Env.PyDict_SetItem(m, Yn, Yo, aD)
	a = m.M
	if !(AI <= Yp) {
		AK = 0
		c = AK
		d = aD
		e = AK
		f = j4
		g = a9
		goto a
	}
	AL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < AL {
		goto em
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = AM
	if AM != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
em:
	AN = 1431
	cz = 0
	Yq = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[52])))
	cA = Fn4427(m, Yr)
	a = m.M
	if cA == cz {
		G = cz
		H = AN
		I = a9
		goto j
	}
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[250])))
	AO = m.Env.PyObject_HasAttrWithError(m, cA, Yt)
	a = m.M
	if AO == -1 {
		c = 0
		d = cA
		e = cz
		f = AN
		g = a9
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < AP {
		goto en
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = AQ
	if AQ != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
en:
	if AO == 0 {
		goto ik
	}
	AR = 1433
	Yu = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[110])))
	cB = Fn4427(m, Yv)
	a = m.M
	if cB == 0 {
		G = cz
		H = AR
		I = a9
		goto j
	}
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[251])))
	Yy = Fn4439(m, cB, Yx)
	a = m.M
	if Yy != -1 {
		goto il
	}
	c = 0
	d = cB
	e = cz
	f = AR
	g = a9
	goto a
P:
	o = fB
	p = 0
	q = fC
	r = 1
	goto d
eo:
	ku = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ku
	if ku != 0 {
		goto im
	}
	cF = 1467
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto eo
ep:
	m.Env.X_Py_Dealloc(m, Cd)
	a = m.M
	goto v
ik:
	Zl = m.G1
	Zm = *(*int32)(unsafe.Add(a, uint32(Zl)+uint32(_consts[69])))
	bd = Fn4427(m, Zm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	BO = 1
	if bd != 0 {
		goto in
	}
	Di = 1451
	Dj = BO
	goto ia
il:
	AS = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < AS {
		goto eq
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = AT
	if AT != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
eq:
	Yz = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[56])))
	ba = Fn4427(m, YA)
	a = m.M
	if ba == 0 {
		u = cz
		v = 1434
		w = a9
		goto f
	}
	YB = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[252])))
	YC = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(YC)+72))
	if AV == 0 {
		goto io
	}
	YD = m.T0[AV].(func(*base.Module, int32, int32) int32)(m, ba, AU)
	a = m.M
	j8 = YD
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 != 0 {
		goto iq
	}
	fB = ba
	fC = 1434
	goto P
io:
	YE = m.Env.PyObject_GetAttr(m, ba, AU)
	a = m.M
	j8 = YE
	goto ip
iq:
	AW = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AW {
		goto er
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = AX
	if AX != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
er:
	YF = m.G1
	j9 = 1
	AY = 1434
	YG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YH = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[253])))
	AZ = 0
	cC = Fn4440(m, YG, YH, AZ)
	a = m.M
	if cC == AZ {
		h = AY
		i = j9
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A0 = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < A0 {
		goto es
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = A1
	if A1 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
es:
	A2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A2
	A3 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[40])))
	YJ = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[254])))
	YK = m.Env.PyDict_SetItem(m, YI, YJ, cC)
	a = m.M
	if !(A2 <= YK) {
		A4 = 0
		c = A4
		d = cC
		e = A4
		f = AY
		g = j9
		goto a
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < A5 {
		goto et
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = A6
	if A6 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
et:
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[254])))
	bb = Fn4427(m, YM)
	a = m.M
	if bb == 0 {
		u = 0
		v = 1435
		w = j9
		goto f
	}
	YN = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[255])))
	YO = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(YO)+72))
	if A8 == 0 {
		goto ir
	}
	YP = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, bb, A7)
	a = m.M
	kb = YP
is:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kb
	if kb != 0 {
		goto it
	}
	fB = bb
	fC = 1435
	goto P
ir:
	YQ = m.Env.PyObject_GetAttr(m, bb, A7)
	a = m.M
	kb = YQ
	goto is
it:
	A9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < A9 {
		goto eu
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ba
	if Ba != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eu:
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[256])))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[257])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YR = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(YR)+76))
	if Be == 0 {
		goto iu
	}
	YS = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, kc, Bd, Bc)
	a = m.M
	Bf = YS
iv:
	Bg = 0
	if Bg <= Bf {
		goto iw
	}
	u = Bg
	v = 1435
	w = 1
	goto f
iu:
	YT = m.Env.PyObject_SetAttr(m, kc, Bd, Bc)
	a = m.M
	Bf = YT
	goto iv
iw:
	kd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bh = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < Bh {
		goto ev
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = Bi
	if Bi != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
ev:
	Bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bj
	YU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[254])))
	ei = Fn4427(m, YV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	if ei == 0 {
		s = Bj
		t = 1436
		goto e
	}
	YW = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[258])))
	YX = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(YX)+72))
	if Bl == 0 {
		goto ix
	}
	YY = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, ei, Bk)
	a = m.M
	aE = YY
iy:
	ke = 1
	Bm = 1436
	if aE == 0 {
		cD = Bm
		cE = ke
		goto s
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Bn = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < Bn {
		goto ew
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = Bo
	if Bo != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
ew:
	Bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bp
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[259])))
	Bs = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[257])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(Y0)+76))
	if Bt == Bp {
		goto iz
	}
	Y1 = m.T0[Bt].(func(*base.Module, int32, int32, int32) int32)(m, aE, Bs, Br)
	a = m.M
	Bu = Y1
iA:
	if 0 <= Bu {
		goto iB
	}
	Bv = 0
	c = Bv
	d = aE
	e = Bv
	f = Bm
	g = ke
	goto a
ix:
	YZ = m.Env.PyObject_GetAttr(m, ei, Bk)
	a = m.M
	aE = YZ
	goto iy
iz:
	Y2 = m.Env.PyObject_SetAttr(m, aE, Bs, Br)
	a = m.M
	Bu = Y2
	goto iA
iB:
	Bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bw {
		goto ex
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bx
	if Bx != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ex:
	Y3 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(Y3)+uint32(_consts[254])))
	bc = Fn4427(m, Y4)
	a = m.M
	if bc == 0 {
		u = 0
		v = 1437
		w = ke
		goto f
	}
	Y5 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[260])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(Y6)+72))
	if Bz == 0 {
		goto iC
	}
	Y7 = m.T0[Bz].(func(*base.Module, int32, int32) int32)(m, bc, By)
	a = m.M
	kg = Y7
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kg
	if kg != 0 {
		goto iE
	}
	fB = bc
	fC = 1437
	goto P
iC:
	Y8 = m.Env.PyObject_GetAttr(m, bc, By)
	a = m.M
	kg = Y8
	goto iD
iE:
	BA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < BA {
		goto ey
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = BB
	if BB != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ey:
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[261])))
	BE = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[257])))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y9 = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(Y9)+76))
	if BF == 0 {
		goto iF
	}
	Za = m.T0[BF].(func(*base.Module, int32, int32, int32) int32)(m, kh, BE, BD)
	a = m.M
	BG = Za
iG:
	BH = 0
	if BH <= BG {
		goto iH
	}
	u = BH
	v = 1437
	w = 1
	goto f
iF:
	Zb = m.Env.PyObject_SetAttr(m, kh, BE, BD)
	a = m.M
	BG = Zb
	goto iG
iH:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BI = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < BI {
		goto ez
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = BJ
	if BJ != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
ez:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kj
	ej = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[251])))
	Zd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[111])))
	Ze = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[40])))
	Zf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[262])))
	kk = Fn4435(m, ej+736480, Zc, kj, Zd, Ze, Zf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		s = kj
		t = 1439
		goto e
	}
	Zg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kk)
	a = m.M
	BK = 0
	BL = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[40])))
	Zi = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[251])))
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zk = m.Env.PyDict_SetItem(m, Zh, Zi, Zj)
	a = m.M
	if !(BK <= Zk) {
		u = BK
		v = 1439
		w = 1
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BM = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < BM {
		goto v
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = BN
	if BN == 0 {
		Cd = kl
		goto ep
	}
	goto v
in:
	Zn = m.G23
	if bd == Zn {
		goto eA
	}
	Zo = m.G24
	if bd == Zo {
		goto eA
	}
	Zp = m.G5
	if bd != Zp {
		goto iI
	}
eA:
	Zq = m.G23
	fz = bd
	BR = base.B2i32(bd != Zq)
iJ:
	BS = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < BS {
		goto eB
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = BT
	if BT != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
eB:
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BU
	if BR != 0 {
		goto eo
	}
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[110])))
	km = Fn4427(m, Zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = km
	if km != 0 {
		goto iK
	}
	o = BU
	p = 0
	q = 1453
	r = BO
	goto d
iI:
	BP = 0
	BQ = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if !(BP <= BQ) {
		u = BP
		v = 1451
		w = 1
		goto f
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = Zr
	BR = base.B2i32(BQ == 0)
	goto iJ
iK:
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[251])))
	Zw = Fn4439(m, km, Zv)
	a = m.M
	if Zw == -1 {
		u = 0
		v = 1453
		w = 1
		goto f
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BV = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < BV {
		goto eC
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = BW
	if BW != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
eC:
	BX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BX
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[56])))
	ek = Fn4427(m, Zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek == 0 {
		s = BX
		t = 1454
		goto e
	}
	Zz = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(Zz)+uint32(_consts[252])))
	ZA = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(ZA)+72))
	if BZ == 0 {
		goto iL
	}
	ZB = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, ek, BY)
	a = m.M
	b5 = ZB
iM:
	if b5 != 0 {
		goto iN
	}
	u = 0
	v = 1454
	w = 1
	goto f
iL:
	ZC = m.Env.PyObject_GetAttr(m, ek, BY)
	a = m.M
	b5 = ZC
	goto iM
iN:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B0 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < B0 {
		goto eD
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = B1
	if B1 != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
eD:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	ZD = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[253])))
	B2 = Fn4440(m, b5, ZE, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B2
	if B2 == 0 {
		o = b5
		p = kp
		q = 1454
		r = 1
		goto d
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < B3 {
		goto eE
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = B4
	if B4 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eE:
	B5 = 0
	B6 = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[40])))
	ZG = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[254])))
	ZH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZI = m.Env.PyDict_SetItem(m, ZF, ZG, ZH)
	a = m.M
	if !(B5 <= ZI) {
		u = B5
		v = 1454
		w = 1
		goto f
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B7 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < B7 {
		goto eF
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = B8
	if B8 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
eF:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kr
	el = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[251])))
	ZK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[111])))
	ZL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[40])))
	ZM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[263])))
	ks = Fn4435(m, el+736496, ZJ, kr, ZK, ZL, ZM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		s = kr
		t = 1456
		goto e
	}
	ZN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	B9 = 0
	Ca = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[40])))
	ZP = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[251])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZR = m.Env.PyDict_SetItem(m, ZO, ZP, ZQ)
	a = m.M
	if !(B9 <= ZR) {
		u = B9
		v = 1456
		w = 1
		goto f
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cb = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < Cb {
		goto v
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = Cc
	if Cc != 0 {
		goto v
	}
	Cd = kt
	goto ep
im:
	U = 1
	fA = 1467
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[176])))
	ZU = m.G5
	ZV = m.Env.PyDict_SetItem(m, ku, ZT, ZU)
	a = m.M
	if ZV < 0 {
		h = fA
		i = U
		goto b
	}
	ZW = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZY = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[139])))
	ZZ = m.G23
	Z0 = m.Env.PyDict_SetItem(m, ZX, ZY, ZZ)
	a = m.M
	if Z0 < 0 {
		h = fA
		i = U
		goto b
	}
	em = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[106])))
	Ce = 0
	Z2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[111])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[40])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[264])))
	aF = Fn4435(m, em+736512, Z1, Ce, Z2, Z3, Z4)
	a = m.M
	if aF == Ce {
		h = fA
		i = U
		goto b
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Z6 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(aF)+64)) = kv
	Cf = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Cf {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(kv))) = Cf + 1
iO:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = kw
	Cg = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < Cg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = Cg + 1
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ch = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < Ch {
		goto ap
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = Ci
	if Ci != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
ap:
	Cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cj
	Ck = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[40])))
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[106])))
	Z9 = m.Env.PyDict_SetItem(m, Z7, Z8, aF)
	a = m.M
	if !(Cj <= Z9) {
		Cl = 0
		c = Cl
		d = aF
		e = Cl
		f = fA
		g = U
		goto a
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < Cm {
		goto eG
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = Cn
	if Cn != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
eG:
	Co = 1507
	en = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[108])))
	Cp = 0
	aab = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[111])))
	aac = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	aad = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[265])))
	be = Fn4435(m, en+736528, aaa, Cp, aab, aac, aad)
	a = m.M
	if be == Cp {
		h = Co
		i = U
		goto b
	}
	aae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	aaf = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aaf)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = ky
	Cq = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Cq {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = Cq + 1
iP:
	Cr = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[40])))
	aah = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[108])))
	aai = m.Env.PyDict_SetItem(m, aag, aah, be)
	a = m.M
	if !(0 <= aai) {
		Cs = 0
		c = Cs
		d = be
		e = Cs
		f = Co
		g = U
		goto a
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ct {
		goto eH
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Cu
	if Cu != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eH:
	Cv = 1556
	eo = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[267])))
	Cw = 0
	aak = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[111])))
	aal = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[40])))
	aam = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[268])))
	b6 = Fn4435(m, eo+736544, aaj, Cw, aak, aal, aam)
	a = m.M
	if b6 == Cw {
		h = Cv
		i = U
		goto b
	}
	aan = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Cx = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[40])))
	aap = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[267])))
	aaq = m.Env.PyDict_SetItem(m, aao, aap, b6)
	a = m.M
	if !(0 <= aaq) {
		Cy = 0
		c = Cy
		d = b6
		e = Cy
		f = Cv
		g = U
		goto a
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Cz {
		goto eI
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = CA
	if CA != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
eI:
	CB = 1561
	ep = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[269])))
	CC = 0
	aas = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[111])))
	aat = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
	aau = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[270])))
	b7 = Fn4435(m, ep+736560, aar, CC, aas, aat, aau)
	a = m.M
	if b7 == CC {
		h = CB
		i = U
		goto b
	}
	aav = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	CD = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[40])))
	aax = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[269])))
	aay = m.Env.PyDict_SetItem(m, aaw, aax, b7)
	a = m.M
	if !(0 <= aay) {
		CE = 0
		c = CE
		d = b7
		e = CE
		f = CB
		g = U
		goto a
	}
	CF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CF {
		goto eJ
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CG
	if CG != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eJ:
	CH = 1571
	eq = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[107])))
	CI = 0
	aaA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[111])))
	aaB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[40])))
	aaC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[271])))
	N = Fn4435(m, eq+736576, aaz, CI, aaA, aaB, aaC)
	a = m.M
	if N == CI {
		h = CH
		i = U
		goto b
	}
	aaD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[130])))
	CJ = 0
	CK = m.Env.PyObject_CallObject(m, aaF, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = CK
	if CK == CJ {
		kM = N
		kN = CH
		kO = U
		goto aj
	}
	aaG = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[52])))
	er = Fn4427(m, aaH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		fB = N
		fC = 1571
		goto P
	}
	aaI = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[272])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(er)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(aaJ)+72))
	if CM == 0 {
		goto iQ
	}
	aaK = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, er, CL)
	a = m.M
	bf = aaK
iR:
	if bf != 0 {
		goto iS
	}
	fJ = N
	fK = 1571
	fL = 1
	goto E
iQ:
	aaL = m.Env.PyObject_GetAttr(m, er, CL)
	a = m.M
	bf = aaL
	goto iR
iS:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CN = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < CN {
		goto eK
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(kz))) = CO
	if CO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, kz)
	a = m.M
eK:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kA
	aaM = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[52])))
	es = Fn4427(m, aaN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	if es == kA {
		Dh = kA
		goto eL
	}
	aaO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[273])))
	aaP = *(*int32)(unsafe.Add(a, uint32(es)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(aaP)+72))
	if CQ == 0 {
		goto iT
	}
	aaQ = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, es, CP)
	a = m.M
	b8 = aaQ
iU:
	if b8 != 0 {
		goto iV
	}
	CZ = bf
	C0 = 1
iW:
	c = 0
	d = N
	e = CZ
	f = 1571
	g = C0
	goto a
eL:
	W = Dh
	X = N
	Y = bf
	aI = 1571
	aJ = 1
	goto n
iT:
	aaR = m.Env.PyObject_GetAttr(m, es, CP)
	a = m.M
	b8 = aaR
	goto iU
iX:
	C1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < C1 {
		goto eM
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = C2
	if C2 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
eM:
	C3 = 1653
	et = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[274])))
	C4 = 0
	aaZ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[111])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[40])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[275])))
	b9 = Fn4435(m, et+736592, aaY, C4, aaZ, aa0, aa1)
	a = m.M
	if b9 == C4 {
		h = C3
		i = kE
		goto b
	}
	aa2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	C5 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[40])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[274])))
	aa5 = m.Env.PyDict_SetItem(m, aa3, aa4, b9)
	a = m.M
	if 0 <= aa5 {
		goto iY
	}
	C6 = 0
	c = C6
	d = b9
	e = C6
	f = C3
	g = kE
	goto a
iV:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CR = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < CR {
		goto eN
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = CS
	if CS != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
eN:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	CT = Fn4441(m, bf, b8, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CT
	if CT == kC {
		Dh = b8
		goto eL
	}
	CU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < CU {
		goto eO
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = CV
	if CV != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eO:
	CW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < CW {
		goto eP
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = CX
	if CX != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
eP:
	aaS = *(*int32)(unsafe.Add(a, uint32(N)+56))
	aaT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aaS)+8)) = aaT
	aaU = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = aaU + 2327
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	kE = 1
	CY = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[40])))
	aaW = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[107])))
	aaX = m.Env.PyDict_SetItem(m, aaV, aaW, N)
	a = m.M
	if kD <= aaX {
		goto iX
	}
	CZ = kD
	C0 = kE
	goto iW
iY:
	C7 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < C7 {
		goto eQ
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = C8
	if C8 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
eQ:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		fD = 1
		goto H
	}
	C9 = 0
	Da = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[276])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[277])))
	aa8 = m.Env.PyDict_SetItem(m, ca, aa6, aa7)
	a = m.M
	if aa8 < C9 {
		Df = C9
		goto eR
	}
	Db = 0
	Dc = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[40])))
	aba = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[278])))
	abb = m.Env.PyDict_SetItem(m, aa9, aba, ca)
	a = m.M
	if abb < Db {
		Df = Db
		goto eR
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Dd {
		goto o
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = De
	if De != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto o
eR:
	Dg = 1
	c = 0
	d = ca
	e = Df
	f = Dg
	g = Dg
	goto a
eV:
	abj = m.Env.PyErr_Occurred(m)
	a = m.M
	if abj != 0 {
		goto o
	}
	abk = m.G1
	abl = m.G3
	abm = *(*int32)(unsafe.Add(a, uint32(abl)))
	m.Env.PyErr_SetString(m, abm, abk+42634)
	a = m.M
	goto o
eX:
	D9 = 0
	goto eY
}
