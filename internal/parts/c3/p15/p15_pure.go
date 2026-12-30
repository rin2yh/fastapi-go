//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p14"
	"unsafe"
)

func Fn251(m *base.Module) int32 {
	a := m.M
	var d, e, b, f, c, g int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if e != 0 {
		goto a
	}
	b = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	c = Fn237(m, f, b+679348, 0)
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
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Aa = m.G21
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
	gR = Fn255(m, Ac, d8, d9, rl)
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
	Fn269(m, rG+84716, H, rG+2151)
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
	sG = m.G27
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
	sT = m.G27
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
	by = Fn423(m, b+160, 5, hO, hP<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hP)>>(uint(hR)%32))&hS|(hT<<(uint(ew)%32)>>(uint(hQ)%32)+int32(uint32(hT)>>(uint(hR)%32))&hS))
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
	s9 = m.G22
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = Fn255(m, ta, b+120, -2147483647, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn235(m, tc)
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
	Fn304(m, h0, bz, bz, bz)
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
	r4 = m.G16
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
	ek = Fn272(m, ej)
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
	r9 = m.G16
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
	em = Fn272(m, el)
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
	sm = m.G16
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
	ep = Fn272(m, eo)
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
	tl = m.G9
	if S == tl {
		goto aU
	}
	tm = m.G10
	if S == tm {
		goto aU
	}
	tn = m.G5
	if S != tn {
		goto dt
	}
aU:
	to = m.G9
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
	tx = m.G9
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tx == ay {
		goto aX
	}
	ty = m.G10
	if ay == ty {
		goto aX
	}
	tz = m.G5
	if ay != tz {
		goto dA
	}
aX:
	tA = m.G9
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
	tJ = m.G27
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
	bB = Fn423(m, b+160, 3, iC, iD<<25>>31+int32(uint32(iD)>>2)&7)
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
	tY = m.G12
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)))
	iG = Fn255(m, tZ, b+120, -2147483647, cp)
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
	Fn304(m, eH, bC, bC, bC)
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
	sH = m.G28
	if es != sH {
		goto dM
	}
	sI = m.G28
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
	sL = m.G29
	if es == sL {
		sM = m.G29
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
	sU = m.G28
	if ev != sU {
		goto dN
	}
	sV = m.G28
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
	sY = m.G29
	if ev == sY {
		sZ = m.G29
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
	uh = m.G9
	aA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if uh == aA {
		goto ba
	}
	ui = m.G10
	if aA == ui {
		goto ba
	}
	uj = m.G5
	if aA != uj {
		goto dU
	}
ba:
	uk = m.G9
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
	ut = m.G27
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
	uF = m.G27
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
	bH = Fn423(m, b+160, 5, jl, jm<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jm)>>(uint(jp)%32))&jq|(jr<<(uint(jn)%32)>>(uint(jo)%32)+int32(uint32(jr)>>(uint(jp)%32))&jq))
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
	uW = m.G12
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = Fn255(m, uX, b+120, -2147483647, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uY
	Fn235(m, cs)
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
	Fn304(m, jy, bI, bI, bI)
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
	tK = m.G28
	if eE != tK {
		goto d6
	}
	tL = m.G28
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
	tO = m.G29
	if eE == tO {
		tP = m.G29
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
	u7 = m.G9
	if U == u7 {
		goto bi
	}
	u8 = m.G10
	if U == u8 {
		goto bi
	}
	u9 = m.G5
	if U != u9 {
		goto eb
	}
bi:
	va = m.G9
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
	vh = m.G12
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	m.Env.PyErr_SetString(m, vi, vg+56954)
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
		ub = Fn459(m, Y, l1)
		a = m.M
		Z = ub
		goto a7
	}
eh:
	uc = Fn460(m, Y, l1)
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
	uu = m.G28
	if eL != uu {
		goto ei
	}
	uv = m.G28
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
	uy = m.G29
	if eL == uy {
		uz = m.G29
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
	uG = m.G28
	if eM != uG {
		goto ej
	}
	uH = m.G28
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
	uK = m.G29
	if eM == uK {
		uL = m.G29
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
	Fn442(m, c3, b+144, b+140, b+136)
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
	vk = m.G11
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
	vs = m.G32
	if jV == vs {
		goto ex
	}
	vt = m.G31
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
	vw = m.G32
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
	yY = m.G21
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
	b1 = Fn255(m, y0, dQ, dP, oD)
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
	y1 = m.G22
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
	y3 = Fn452(m, bh, aK)
	a = m.M
	gl = y3
bz:
	if gl != 0 {
		goto f
	}
bA:
	zb = m.G12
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
	zd = Fn452(m, bi, aL)
	a = m.M
	gq = zd
bB:
	if gq != 0 {
		goto f
	}
bC:
	zl = m.G40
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
	zn = Fn452(m, aM, af)
	a = m.M
	gv = zn
bD:
	if gv == 0 {
		c5 = dU
		goto l
	}
f:
	po = m.G1
	Fn269(m, po+84716, 392, po+2151)
	a = m.M
	Fn442(m, bX, b+204, b+196, b+152)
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
	zL = m.G21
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
	vm = m.G11
	cv = Fn255(m, vm, b+164, -2147483647, dm)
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
	Fn235(m, a0)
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
	vK = m.G9
	if e == vK {
		goto bO
	}
	vL = m.G10
	if e == vL {
		goto bO
	}
	vM = m.G5
	if e != vM {
		goto e3
	}
bO:
	vN = m.G9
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
	vz = m.G23
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = Fn293(m, j6, vA)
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
	Fn235(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aI
	Fn235(m, aI)
	a = m.M
	Fn235(m, f5)
	a = m.M
	Fn235(m, f6)
	a = m.M
	Fn235(m, f4)
	a = m.M
	Fn455(m, dN, b+136, b+140, b+144)
	a = m.M
	Fn442(m, dN, b+124, b+128, b+132)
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
	Fn456(m, dN, yK, yL, yM)
	a = m.M
	yN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	yO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	yP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn294(m, dN, yN, yO, yP)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	Fn456(m, aG, cS, cR, cT)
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
	vW = m.G9
	bK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if vW == bK {
		goto bR
	}
	vX = m.G10
	if bK == vX {
		goto bR
	}
	vY = m.G5
	if bK != vY {
		goto fd
	}
bR:
	vZ = m.G9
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
	v5 = m.G27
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
	bL = Fn423(m, b+160, 3, kD, kF)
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
	wm = m.G12
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	wo = Fn255(m, wn, b+120, -2147483647, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = wo
	wp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn235(m, wp)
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
	Fn304(m, kL, dt, dt, dt)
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
	Fn235(m, a4)
	a = m.M
	Fn235(m, a3)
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
	v6 = m.G28
	if e7 != v6 {
		goto fo
	}
	v7 = m.G28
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
	wa = m.G29
	if e7 == wa {
		wb = m.G29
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
	Fn235(m, aC)
	a = m.M
	Fn235(m, aB)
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
	Fn235(m, e)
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
	wN = m.G31
	if lf == wN {
		goto fu
	}
	wO = m.G32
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
	w4 = m.G9
	if aa == w4 {
		goto b4
	}
	w5 = m.G10
	if aa == w5 {
		goto b4
	}
	w6 = m.G5
	if aa != w6 {
		goto fz
	}
b4:
	w7 = m.G9
	lN = base.B2i32(aa == w7)
fA:
	if lN == 0 {
		goto fB
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cG
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[27])))
	aq = Fn254(m, w9)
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
	xg = m.G21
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
	xi = Fn255(m, a8, dA, dz, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xi
	xj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn235(m, xj)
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
	Fn304(m, l7, dB, dB, dB)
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = kU + 16426
		wv = m.G4
		ww = *(*int32)(unsafe.Add(a, uint32(wv)))
		wx = m.Env.PyErr_Format(m, ww, kU+104538, b+48)
		a = m.M
		a3 = kT
		a4 = 0
		goto k
	}
	du = 0
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[37])))
	a2 = Fn416(m, cz, du, wz, b+116, b+148)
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
	Fn235(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	wA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = cA
	aC = cA
ca:
	wC = Fn413(m, a2, wB, b+156, b+204, b+200, wA)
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
	k3 = Fn418(m, bM, l1)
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
	wR = m.G22
	wS = *(*int32)(unsafe.Add(a, uint32(wR)))
	wT = m.Env.PyErr_Format(m, wS, wQ+104371, b+64)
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
	ln = 21920
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lm + ln
	wU = m.G22
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = m.Env.PyErr_Format(m, wV, lm+45284, b+80)
	a = m.M
	ac = fe
	goto e
fM:
	ln = 104833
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
	wY = Fn424(m)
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
	ly = 21920
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lx + ly
	wZ = m.G22
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_Format(m, w0, lx+45284, b+96)
	a = m.M
	ac = fk
	goto e
fP:
	lz = 0
	w2 = m.T0[fj].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	w3 = Fn425(m, w2, 2)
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
	ly = 104833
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
	xp = m.G32
	if mf == xp {
		goto fX
	}
	xq = m.G31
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
	xt = m.G32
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
	xR = m.G31
	if mZ == xR {
		goto f7
	}
	xS = m.G32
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
	ya = m.G9
	if D == ya {
		goto cj
	}
	yb = m.G10
	if D == yb {
		goto cj
	}
	yc = m.G5
	if D != yc {
		goto gc
	}
cj:
	yd = m.G9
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
	yn = m.G21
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
	yp = Fn255(m, bb, dK, dL, nL)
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
	Fn235(m, cS)
	a = m.M
	Fn235(m, cR)
	a = m.M
	Fn235(m, cT)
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
	ar = Fn254(m, xA)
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
	xG = m.G21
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
	bQ = Fn255(m, a9, dG, dF, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bQ
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn235(m, xJ)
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
	Fn304(m, bQ, fB, fB, fB)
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
	xv = m.G23
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = Fn293(m, mu, xw)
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
	cJ = Fn254(m, xL)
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
	xN = m.G21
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
	cM = Fn255(m, xQ, dI, dH, mT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cM
	Fn235(m, cL)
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
	x3 = Fn424(m)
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
	nk = 21920
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nj + nk
	x4 = m.G22
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)))
	x6 = m.Env.PyErr_Format(m, x5, nj+45284, b+32)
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
	xV = m.G22
	xW = *(*int32)(unsafe.Add(a, uint32(xV)))
	xX = m.Env.PyErr_Format(m, xW, xU+104371, b)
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
	m7 = 21920
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = m6 + m7
	xY = m.G22
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_Format(m, xZ, m6+45284, b+16)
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
	m7 = 104833
	goto gE
gx:
	x7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	x8 = m.T0[fM].(func(*base.Module, int32) int32)(m, x7)
	a = m.M
	x9 = Fn425(m, x8, 2)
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
	nk = 104833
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
	Fn235(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	Fn235(m, P)
	a = m.M
	yq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn235(m, yq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	yr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn235(m, yr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	Fn235(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = P
	ys = m.G22
	yt = *(*int32)(unsafe.Add(a, uint32(ys)))
	yu = Fn454(m, aG, yt)
	a = m.M
	if yu != 0 {
		goto cw
	}
	yv = m.G12
	yw = *(*int32)(unsafe.Add(a, uint32(yv)))
	yx = Fn454(m, aG, yw)
	a = m.M
	if yx != 0 {
		goto cw
	}
	yy = m.G40
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	nW = Fn454(m, aG, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = base.B2i32(nW != 0)
	if nW != 0 {
		goto cx
	}
	Fn456(m, aG, cS, cR, cT)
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
	Fn269(m, nX+84716, 416, nX+2151)
	a = m.M
	Fn442(m, aG, b+196, b+192, b+200)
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
	at = Fn254(m, yB)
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
	Fn235(m, yI)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f2
	Fn235(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f2
	yJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn235(m, yJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f2
	Fn456(m, aG, cS, cR, cT)
	a = m.M
	mo = A
	mp = D
	goto f2
gL:
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[29])))
	bU = Fn254(m, yD)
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
	yF = m.G21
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
	Fn235(m, dM)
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
	yH = Fn461(m, f, bd)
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
	y9 = m.G18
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
	zj = m.G18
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
	zs = m.G18
	cU = base.B2i32(af == zs)
	goto m
eS:
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps == 0 {
		goto hd
	}
	zx = m.G16
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	zz = m.Env.PyErr_GivenExceptionMatches(m, ps, zy)
	a = m.M
	if zz == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hd:
	pt = Fn272(m, gx)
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
	zC = m.G16
	zD = *(*int32)(unsafe.Add(a, uint32(zC)))
	zE = m.Env.PyErr_GivenExceptionMatches(m, pw, zD)
	a = m.M
	if zE == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
he:
	px = Fn272(m, gy)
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
	zH = m.G16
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
	pB = Fn272(m, gz)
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
	zT = m.G21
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
	zU = Fn255(m, bn, dW, dV, p0)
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
	Fn304(m, c1, dX, dX, dX)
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
func Fn4329(m *base.Module, l0 int32) int32 {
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
	var GS, GT, GU, cU, GV, cV, GW, GX, GY, GZ, eX, G4, Ha, Hb, Hc, m1 int32
	var Hd, He, Hf, Hg, gz, Hh, Hi, Hj, gA, Hk, Hl, Hm, Hn, Ho, cW, m2 int32
	var Hp, gB, Hq, bi, Hr, m3, gC, Hs, Ht, Hu, gD, m4, m5, m6, m7, m8 int32
	var m9, na, gE, Hv, nb, Hw, Hx, nc, nd, ne, nf, Hy, Hz, HA, HB, cX int32
	var cg, HC, eY, HD, HE, HF, HG, eZ, HH, HI, HJ, HK, ng, HL, HM, HN int32
	var HO, gF, HP, HQ, HR, gG, HS, HT, HU, HV, HW, HX, HY, cY, HZ, nh int32
	var H0, ni, H1, H2, gH, gI, nj, nk, nl, H3, H4, H5, nm, gJ, nn, no int32
	var gK, gL, np, H6, H7, H8, H9, gM, nq, nr, ns, nt, nu, Ia, Ib, Ic int32
	var Id, e0, nv, Ie, If, Ig, Ih, Ii, Ij, cZ, Ik, nw, Il, nx, Im, In int32
	var gN, am, ny, gO, nz, nA, nB, Io, Ip, Iq, nC, gP, nD, nE, c0, Ir int32
	var Is, gQ, e1, nF, nG, It, Iu, Iv, gR, nH, nI, Iw, Ix, aK, nJ, Iy int32
	var Iz, IA, IB, nK, IC, e2, nL, nM, nN, ID, IE, gS, e3, nO, nP, IF int32
	var IG, IH, gT, nQ, nR, nS, II, IJ, c1, IK, nT, IL, nU, IM, IN, gU int32
	var gV, nV, nW, gW, IO, R, IP, IQ, nX, gX, nY, nZ, e4, IR, IS, gY int32
	var e5, n0, n1, IT, IU, IV, gZ, n2, n3, n4, n5, IW, IX, IY, IZ, I0 int32
	var I1, aL, g0, I2, I3, I4, I5, n6, I6, e6, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, ok, g1, ol, om, I7, I8, I9, g2, on int32
	var oo, e7, Ja, Jb, g3, g4, Jc, Jd, op, g5, oq, or, g6, Je, os, Jf int32
	var Jg, Jh, Ji, aM, ot, Jj, ou, Jk, ov, Jl, Jm, an, ow, ox, oy, oz int32
	var Jn, Jo, oA, Jp, oB, oC, e8, oD, Jq, c2, oE, oF, c3, oG, Jr, Js int32
	var Jt, Ju, g7, oH, oI, oJ, Jv, Jw, g8, aN, oK, Jx, Jy, oL, g9, oM int32
	var oN, Jz, JA, c4, oO, oP, JB, JC, JD, ha, oQ, oR, oS, JE, JF, bj int32
	var c5, JG, JH, JI, JJ, oT, oU, c6, e9, oV, fa, JK, JL, hb, JM, JN int32
	var oW, hc, oX, oY, JO, JP, fb, oZ, JQ, c7, o0, o1, o2, o3, JR, JS int32
	var JT, JU, hd, o4, o5, he, hf, JV, JW, JX, JY, x, JZ, J0, J1, J2 int32
	var J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki int32
	var Kj, Kk, hg, o6, o7, Kl, Km, Kn, hh, o8, o9, pa, Ko, Kp, pb, ch int32
	var pc, Kq, pd, fc, fd, S, hi, pe, pf, pg, hj, ph, pi, Kr, pj, bk int32
	var hk, Ks, Kt, Ku, fe, pk, pl, pm, Kv, Kw, Kx, hl, Ky, pn, po, pp int32
	var Kz, KA, KB, KC, hm, pq, pr, ps, pt, hn, pu, pv, c8, pw, px, ff int32
	var KD, KE, ci, fg, py, pz, pA, bl, pB, ao, pC, pD, ho, ap, hp, pE int32
	var KF, KG, hq, hr, pF, KH, KI, KJ, fh, pG, pH, pI, KK, KL, KM, hs int32
	var KN, pJ, KO, KP, KQ, KR, ht, pK, pL, hu, pM, pN, pO, pP, pQ, pR int32
	var KS, KT, pS, K, pT, pU, pV, pW, fi, fj, fk, KU, aq, hv, KV, pX int32
	var KW, KX, hw, KY, KZ, K0, pY, pZ, K1, K2, K3, K4, bm, K5, p0, K6 int32
	var K7, K8, p1, p2, hx, p3, p4, p5, p6, hy, p7, p8, p9, K9, La, qa int32
	var ar, qb, qc, fl, fm, qd, qe, hz, Lb, ad, hA, Lc, qf, Ld, Le, bn int32
	var Lf, hB, Lg, Lh, Li, fn, qg, qh, qi, Lj, Lk, Ll, hC, Lm, qj, qk int32
	var Ln, Lo, Lp, Lq, hD, ql, qm, qn, qo, qp, qq, hE, qr, qs, c9, Lr int32
	var Ls, fo, as, hF, qt, at, qu, qv, hG, au, hH, qw, Lt, Lu, hI, hJ int32
	var qx, Lv, Lw, Lx, fp, qy, qz, qA, Ly, Lz, LA, hK, LB, qB, LC, LD int32
	var LE, LF, hL, qC, qD, hM, qE, qF, qG, qH, qI, qJ, LG, LH, qK, L int32
	var qL, qM, qN, qO, hN, hO, hP, LI, aO, hQ, LJ, qP, LK, LL, hR, LM int32
	var LN, LO, qQ, qR, LP, LQ, LR, LS, bo, LT, qS, LU, LV, LW, qT, qU int32
	var hS, qV, qW, qX, qY, hT, qZ, q0, hU, da, LX, LY, LZ, L0, hV, L3 int32
	var q1, q2, L4, L6, Ma, Mb, hW, q3, q4, hX, db, Mc, Md, Me, Mf, hY int32
	var Mg, q5, q6, Mh, Mi, Mj, Mk, hZ, q7, q8, h0, dc, Ml, Mm, Mn, Mo int32
	var h1, Mp, q9, ra, Mq, Mr, Ms, Mt, h2, rb, rc, h3, dd, Mu, Mv, Mw int32
	var Mx, h4, My, rd, re, Mz, MA, MB, MC, h5, rf, rg, h6, de, MD, ME int32
	var MF, MG, h7, MH, MI, fq, MJ, MK, rh, h8, h9, ML, MM, ri, ia, MN int32
	var MO, fr, rj, MP, MQ, MR, ib, rk, rl, ic, df, MS, MT, MU, MV, id int32
	var MW, MX, rm, ie, rn, MY, ro, rp, rq, MZ, M0, M1, ig, rr, rs, ih int32
	var dg, M2, M3, M4, M5, ii, M6, rt, ru, M7, M8, M9, Na, ij, rv, rw int32
	var ik, dh, Nb, Nc, Nd, Ne, il, Nf, rx, ry, Ng, Nh, Ni, Nj, im, rz int32
	var rA, in, di, Nk, Nl, Nm, Nn, io, No, rB, rC, Np, Nq, Nr, Ns, ip int32
	var rD, rE, rF, iq, dj, ir, Nt, Nu, Nv, Nw, dk, Nx, rG, Ny, Nz, NA int32
	var aP, NB, is, rH, it, rI, rJ, rK, rL, NC, ND, NE, rM, rN, rO, rP int32
	var av, NF, NG, NH, NI, rQ, dl, NJ, NK, NL, NM, iu, NN, NO, dm, rR int32
	var rS, NP, NQ, NR, NS, iv, rT, rU, rV, NT, NU, iw, dn, NV, NW, rW int32
	var ix, rX, rY, iy, iz, iA, NX, NY, NZ, N0, do, N1, rZ, N2, N3, N4 int32
	var aQ, N5, iB, r0, iC, r1, r2, r3, r4, N6, N7, N8, r5, r6, r7, dp int32
	var N9, r8, Oa, Ob, Oc, bp, Od, r9, Oe, Of, Og, sa, sb, sc, sd, se int32
	var aw, Oh, Oi, Oj, Ok, sf, dq, Ol, Om, On, Oo, iD, Op, Oq, dr, sg int32
	var sh, Or, Os, Ot, Ou, iE, si, sj, sk, iF, ds, iG, Ov, Ow, Ox, Oy int32
	var dt, Oz, sl, OA, OB, OC, aR, OD, iH, sm, iI, sn, so, sp, sq, OE int32
	var OF, OG, sr, ss, st, su, ax, OH, OI, OJ, OK, sv, du, OL, OM, ON int32
	var OO, iJ, OP, OQ, dv, sw, sx, OR, OS, OT, OU, iK, sy, sz, iL, dw int32
	var OV, OW, OX, OY, iM, OZ, sA, sB, O0, O1, O2, O3, iN, sC, sD, iO int32
	var dx, O4, O5, O6, O7, iP, O8, O9, sE, iQ, sF, Pa, sG, sH, sI, Pb int32
	var Pc, Pd, iR, sJ, sK, iS, dy, Pe, Pf, Pg, Ph, iT, Pi, Pj, fs, Pk int32
	var Pl, sL, iU, iV, Pm, Pn, sM, iW, Po, Pp, ft, sN, Pq, Pr, Ps, iX int32
	var sO, sP, sQ, Pt, Pu, dz, Pv, sR, Pw, sS, Px, Py, bq, Z, sT, iY int32
	var sU, sV, Pz, PA, sW, sX, sY, sZ, iZ, s0, s1, s2, s3, s4, s5, PB int32
	var br, PC, s6, PD, PE, PF, s7, s8, s9, ta, tb, PG, bs, PH, tc, PI int32
	var PJ, PK, td, te, tf, tg, dA, PL, th, PM, PN, PO, bt, PP, ti, PQ int32
	var PR, PS, tj, tk, tl, tm, dB, PT, tn, PU, PV, PW, bu, PX, to, PY int32
	var PZ, P0, tp, tq, tr, ts, dC, P1, tt, P2, P3, P4, bv, P5, tu, P6 int32
	var P7, P8, tv, tw, tx, P9, Qa, dD, Qb, ty, Qc, tz, Qd, Qe, i0, i1 int32
	var tA, tB, i2, Qf, Qg, dE, Qh, tC, Qi, tD, Qj, Qk, bw, i3, tE, tF int32
	var i4, Ql, Qm, dF, Qn, tG, Qo, tH, Qp, Qq, T, i5, tI, tJ, tK, Qr int32
	var Qs, dG, Qt, tL, Qu, tM, Qv, Qw, aS, i6, tN, tO, i7, i8, i9, Qx int32
	var Qy, ja, tP, tQ, tR, Qz, QA, tS, tT, tU, QB, QC, tV, tW, tX, QD int32
	var QE, tY, tZ, t0, jb, QF, QG, aT, QH, t1, QI, t2, QJ, QK, bx, t3 int32
	var t4, t5, QL, E, t6, jc, t7, t8, t9, ua, QM, QN, QO, QP, ub, uc int32
	var ud, by, ue, jd, QQ, QR, aU, QS, uf, QT, ug, QU, QV, ay, uh, ui int32
	var QW, QX, aV, QY, uj, QZ, uk, Q0, Q1, je, ul, um, un, Q2, uo, up int32
	var uq, jf, ur, us, ut, uu, Q3, uv, Q4, Q5, Q6, Q7, dH, Q8, uw, Q9 int32
	var ux, Ra, Rb, az, jg, uy, uz, uA, Rc, Rd, dI, Re, uB, Rf, uC, Rg int32
	var Rh, bz, uD, uE, jh, uF, uG, uH, uI, uJ, uK, uL, uM, Ri, Rj, dJ int32
	var uN, aa, uO, Rk, Rl, Rm, uP, uQ, dK, fu, Rn, Ro, ae, Rp, Rq, Rr int32
	var Rs, uR, uS, uT, uU, Rt, Ru, uV, Rv, Rw, uW, cj, uX, Rx, Ry, Rz int32
	var uY, uZ, ji, af, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, RL int32
	var dL, RM, u0, RN, RO, RP, aA, RQ, RR, jj, u1, dM, u2, u3, RS, RT int32
	var RU, u4, u5, jk, jl, RV, RW, aW, RX, RY, aX, RZ, u6, R0, u7, R1 int32
	var R2, u8, u9, va, vb, vc, vd, ve, dN, R3, vf, R4, R5, R6, bA, R7 int32
	var vg, R8, R9, Sa, vh, vi, jm, dO, Sb, vj, Sc, Sd, Se, ab, Sf, jn int32
	var Sg, Sh, vk, Si, Sj, vl, Sk, Sl, vm, Sm, Sn, So, vn, vo, vp, dP int32
	var Sp, vq, Sq, Sr, Ss, bB, St, vr, Su, Sv, Sw, vs, vt, vu, dQ, Sx int32
	var vv, Sy, Sz, SA, bC, SB, vw, SC, SD, SE, vx, vy, vz, dR, SF, vA int32
	var SG, SH, SI, bD, SJ, vB, SK, SL, SM, vC, vD, vE, dS, SN, vF, SO int32
	var SP, SQ, bE, SR, vG, SS, ST, SU, vH, vI, vJ, dT, SV, vK, SW, SX int32
	var SY, aY, SZ, S0, jo, vL, vM, S1, S2, S3, vN, vO, vP, dU, S4, vQ int32
	var S5, S6, S7, aZ, S8, S9, jp, vR, vS, Ta, Tb, Tc, vT, vU, vV, Td int32
	var Te, a0, Tf, vW, Tg, vX, Th, Ti, Tj, Tk, vY, vZ, v0, v1, Tl, Tm int32
	var a1, Tn, v2, To, v3, Tp, Tq, Tr, Ts, v4, v5, v6, jq, ac, Tt, Tu int32
	var bF, Tv, Tw, v7, ck, Tx, Ty, v8, v9, wa, wb, wc, wd, j, Tz, TA int32
	var TB, TC, jr, we, wf, js, wg, TD, TE, TF, wh, wi, wj, aB, TG, TH int32
	var ag, TI, TJ, TK, TL, wk, wl, wm, wn, wo, TM, TN, bG, TO, TP, wp int32
	var jt, TQ, TR, bH, wq, wr, ws, ju, wt, wu, wv, TS, TT, jv, TU, TV int32
	var TW, ww, jw, wx, wy, wz, wA, TX, TY, bI, wB, jx, TZ, T1, bJ, wC int32
	var wD, jy, wE, wF, wG, T2, T3, jz, wH, T4, T5, T6, jA, wI, wJ, wK int32
	var wL, wM, T7, T8, ah, T9, Ua, Ub, Uc, wN, wO, wP, wQ, wR, Ud, Ue int32
	var bK, Uf, Ug, wS, jB, Uh, Ui, bL, wT, wU, wV, jC, wW, wX, wY, Uj int32
	var Uk, jD, Ul, Um, Un, jE, wZ, w0, w1, w2, w3, Uo, Up, ai, Uq, Ur int32
	var Us, Ut, w4, w5, w6, w7, w8, Uu, Uv, bM, Uw, Ux, w9, jF, Uy, Uz int32
	var bN, xa, xb, jG, xc, xd, xe, UA, UB, jH, xf, UC, UD, UE, jI, xg int32
	var xh, xi, xj, xk, UF, UG, aj, UH, UI, UJ, UK, xl, xm, xn, xo, xp int32
	var UL, UM, bO, UN, UO, xq, jJ, UP, UQ, bP, xr, xs, xt, jK, xu, xv int32
	var xw, UR, US, jL, xx, UT, UU, UV, jM, xy, xz, xA, xB, xC, dV, UW int32
	var xD, UX, UY, UZ, bQ, U0, xE, U1, U2, U3, xF, xG, xH, xI, dW, U4 int32
	var xJ, U5, U6, U7, a2, U8, U9, jN, xK, xL, Va, Vb, Vc, xM, xN, xO int32
	var xP, dX, Vd, xQ, Ve, Vf, Vg, bR, Vh, xR, Vi, Vj, Vk, xS, xT, xU int32
	var xV, dY, Vl, xW, Vm, Vn, Vo, a3, Vp, Vq, jO, xX, xY, Vr, Vs, Vt int32
	var xZ, x0, x1, x2, dZ, Vu, x3, Vv, Vw, Vx, bS, Vy, x4, Vz, VA, VB int32
	var x5, x6, x7, x8, d0, VC, x9, VD, VE, VF, bT, VG, ya, VH, VI, VJ int32
	var yb, yc, yd, ye, d1, VK, yf, VL, VM, VN, a4, VO, VP, jP, yg, yh int32
	var VQ, VR, VS, yi, yj, yk, yl, d2, VT, ym, VU, VV, VW, bU, VX, yn int32
	var VY, VZ, V0, yo, yp, yq, yr, d3, V1, ys, V2, V3, V4, bV, V5, yt int32
	var V6, V7, V8, yu, yv, yw, yx, d4, V9, yy, Wa, Wb, Wc, bW, Wd, yz int32
	var We, Wf, Wg, yA, yB, yC, yD, aC, Wh, Wi, Wj, Wk, yE, d5, Wl, Wm int32
	var Wn, Wo, jQ, Wp, Wq, d6, yF, yG, Wr, Ws, Wt, Wu, jR, yH, yI, yJ int32
	var yK, Wv, Ww, d7, d8, yL, bX, Wx, Wy, cl, yM, cm, Wz, WA, cn, yN int32
	var yO, yP, yQ, yR, yS, WB, jS, WC, WD, WE, yT, yU, WF, WG, d9, co int32
	var WH, WI, bY, jT, cp, WJ, WK, cq, yV, yW, yX, yY, yZ, y0, WL, WM int32
	var WN, WO, y1, y2, y3, y4, y5, WP, WQ, WR, WS, jU, y6, y7, y8, WT int32
	var WU, a5, y9, WV, WW, WX, WY, za, zb, WZ, fv, zc, zd, ze, zf, zg int32
	var W0, W1, zh, ea, eb, W2, W3, bZ, zi, cr, W4, W5, W6, b0, jV, zj int32
	var zk, zl, zm, zn, zo, W7, W8, cs, zp, zq, W9, Xa, Xb, zr, zs, zt int32
	var zu, ec, zv, fw, Xc, Xd, ak, Xe, Xf, Xg, Xh, zw, zx, zy, zz, zA int32
	var Xi, Xj, jW, a6, Xk, Xl, b1, zB, ct, Xm, Xn, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, Xo, Xp, cu, Xq, Xr, Xs, Xt, zL, zM, zN, jX, zO int32
	var zP, Xu, Xv, a7, zQ, Xw, Xx, Xy, Xz, zR, zS, XA, fx, zT, zU, zV int32
	var zW, zX, XB, XC, zY, ed, ee, XD, XE, b2, zZ, cv, XF, XG, XH, b3 int32
	var jY, z0, z1, z2, z3, z4, z5, XI, XJ, cw, z6, z7, XK, XL, XM, z8 int32
	var z9, Aa, Ab, ef, Ac, fy, XN, XO, al, XP, XQ, XR, XS, Ad, Ae, Af int32
	var Ag, Ah, XT, XU, jZ, a8, XV, XW, b4, Ai, cx, XX, XY, Aj, Ak, Al int32
	var Am, An, Ao, Ap, Aq, Ar, XZ, X0, cy, X1, X2, X3, X4, As, At, Au int32
	var j0, Av, Aw, Ax, eg, X5, X6, X7, X8, j1, X9, Ay, Az, Ya, Yb, Yc int32
	var Yd, j2, AA, AB, AC, j3, a9, j4, Ye, Yf, Yg, Yh, eh, Yi, AD, Yj int32
	var Yk, Yl, aD, Ym, Yn, j5, AE, j6, AF, j7, AG, AH, AI, AJ, Yo, Yp int32
	var Yq, AK, AL, AM, AN, cz, Yr, Ys, cA, Yt, Yu, AO, AP, AQ, AR, Yv int32
	var Yw, cB, Yx, Yy, Yz, AS, AT, YA, YB, ba, YC, AU, YD, AV, YE, YF int32
	var j8, AW, AX, YG, j9, AY, YH, YI, AZ, cC, ka, A0, A1, A2, A3, YJ int32
	var YK, YL, A4, A5, A6, YM, YN, bb, YO, A7, YP, A8, YQ, YR, kb, A9 int32
	var Ba, Bb, Bc, Bd, kc, YS, Be, YT, YU, Bf, Bg, kd, Bh, Bi, Bj, YV int32
	var YW, ei, YX, Bk, YY, Bl, YZ, Y0, aE, ke, Bm, kf, Bn, Bo, Bp, Bq int32
	var Br, Bs, Y1, Bt, Y2, Y3, Bu, Bv, Bw, Bx, Y4, Y5, bc, Y6, By, Y7 int32
	var Bz, Y8, Y9, kg, BA, BB, BC, BD, BE, kh, Za, BF, Zb, Zc, BG, BH int32
	var ki, BI, BJ, kj, ej, Zd, Ze, Zf, Zg, kk, Zh, BK, BL, Zi, Zj, Zk int32
	var Zl, kl, BM, BN, Zm, Zn, bd, BO, Zo, Zp, Zq, Zr, BP, BQ, Zs, fz int32
	var BR, BS, BT, BU, Zt, Zu, km, Zv, Zw, Zx, kn, BV, BW, BX, Zy, Zz int32
	var ek, ZA, BY, ZB, BZ, ZC, ZD, b5, ko, B0, B1, kp, ZE, ZF, B2, B3 int32
	var B4, B5, B6, ZG, ZH, ZI, ZJ, kq, B7, B8, kr, el, ZK, ZL, ZM, ZN int32
	var ks, ZO, B9, Ca, ZP, ZQ, ZR, ZS, kt, Cb, Cc, Cd, ku, U, fA, ZT int32
	var ZU, ZV, ZW, ZX, ZY, ZZ, Z0, Z1, em, Z2, Ce, Z3, Z4, Z5, aF, Z6 int32
	var Z7, kv, Cf, kw, Cg, kx, Ch, Ci, Cj, Ck, Z8, Z9, aaa, Cl, Cm, Cn int32
	var Co, en, aab, Cp, aac, aad, aae, be, aaf, aag, ky, Cq, Cr, aah, aai, aaj int32
	var Cs, Ct, Cu, Cv, eo, aak, Cw, aal, aam, aan, b6, aao, Cx, aap, aaq, aar int32
	var Cy, Cz, CA, CB, ep, aas, CC, aat, aau, aav, b7, aaw, CD, aax, aay, aaz int32
	var CE, CF, CG, CH, eq, aaA, CI, aaB, aaC, aaD, N, aaE, aaF, aaG, CJ, CK int32
	var aaH, aaI, er, aaJ, CL, aaK, CM, aaL, aaM, bf, kz, CN, CO, kA, aaN, aaO int32
	var es, aaP, CP, aaQ, CQ, aaR, aaS, b8, kB, CR, CS, kC, CT, CU, CV, CW int32
	var CX, aaT, aaU, aaV, kD, kE, CY, aaW, aaX, aaY, CZ, C0, C1, C2, C3, et int32
	var aaZ, C4, aa0, aa1, aa2, b9, aa3, C5, aa4, aa5, aa6, C6, C7, C8, ca, C9 int32
	var Da, aa7, aa8, aa9, Db, Dc, aba, abb, abc, Dd, De, Df, Dg, Dh, fB, fC int32
	var Di, Dj, Dk, Dl, Dm, Dn, Do, Dp, Dq, Dr, cD, cE, kF, kG, kH, kI int32
	var kJ, kK, kL, fD, Ds, fE, fF, fG, fH, fI, fJ, fK, fL, Dt, kM, kN int32
	var kO, Du, fM, Dv, Dw, Dx, Dy, V, Dz, DA, DB, u, v, w, DC, DD int32
	var fN, fO, fP, DE, DF, DG, DH, G, H, I, DI, DJ, DK, cb, cc, k int32
	var l, n, DL, cF, s, t, o, p, q, r, O, P, B, C, D, DM int32
	var J, eu, ev, y, z, A, h, i, ew, ex, ey, DN, abd, abe, abf, DO int32
	var DP, DQ, DR, DS, kP, aG, aH, kQ, c, d, e, f, g, fQ, DT, DU int32
	var W, X, Y, aI, aJ, fR, DV, DW, fS, DX, DY, DZ, D0, D1, D2, D3 int32
	var D4, abg, D5, abh, abi, kR, D6, fT, abj, D7, D8, abk, abl, abm, abn, abo int32
	var abp, D9, kS int32
	var abq, abr, kT, abs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ej, Ky, KN, K5, Lm, LB, LT, L3, Mg, Mp, My, MH, MW, M6, Nf, No
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = NB, NN, N5, Od, Op, OD, OP, OZ, O8, Pi, PC, PH, PP, PX, P5, RQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R7, Sf, St, SB, SJ, SR, SZ, S8, U0, U8, Vh, Vp, Vy, VG, VO, VX
	_, _, _, _, _, _, _, _, _, _, _, _, _ = V5, Wd, Wp, X9, Ym, Zh, ZO, Z6, aaf, aao, aaw, aaE, aa3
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
	m.Env.PyErr_SetString(m, Ee, Ec+102197)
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
	kZ = m.Env.PyImport_AddModuleRef(m, kY+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[41]))) = kZ
	if kZ == 0 {
		goto Q
	}
	k0 = m.G1
	k1 = m.Env.PyImport_AddModuleRef(m, k0+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[42]))) = k1
	if k1 == 0 {
		goto Q
	}
	k2 = 0
	fU = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[39])))
	Eg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[41])))
	Eh = m.Env.PyObject_SetAttrString(m, Ef, fU+84169, Eg)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + 43707
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fW + 46433
	k4 = b + 64
	Ej = m.Env.PyOS_snprintf(m, k4, int32(200), fW+68343, b+k3)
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
	abg = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[39])))
	if D5 == 0 {
		goto eV
	}
	abh = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[40])))
	if aJ^1|base.B2i32(abi == 0) != 0 {
		fT = D5
		goto eW
	}
	kR = m.G1
	Fn4346(m, kR+43702, aI, kR+2225)
	a = m.M
	D6 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[39])))
	if D6 == 0 {
		goto o
	}
	fT = D6
eW:
	abj = m.G1
	*(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[39]))) = 0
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
	abo = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[39])))
	if abp != 0 {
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
	k7 = m.Env.PyBytes_FromStringAndSize(m, k6+104833, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[44]))) = k7
	if k7 == fZ {
		aG = fZ
		aH = cd
		goto m
	}
	f0 = 0
	k8 = m.G1
	k9 = m.Env.PyUnicode_FromStringAndSize(m, k8+104833, f0)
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
	En = int32(*(*uint8)(unsafe.Add(a, uint32(Em+370320+f2))))
	ce = lb
	eA = En | 65280
	bh = f2 + 1
e0:
	if eA&1 == 0 {
		goto e1
	}
	Eo = m.G1
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(Eo+370320+bh))))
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
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et+367904+eE))))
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
	le = Eq + 370320 + bh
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
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(Er+370320+bh+2))))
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
	abd = m.G1
	abe = m.G6
	abf = *(*int32)(unsafe.Add(a, uint32(abe)))
	m.Env.PyErr_SetString(m, abf, abd+67512)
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
	Ex = int32(*(*uint16)(unsafe.Add(a, uint32(lm+370048+eH+264))))
	ln = Ex & 511
	lo = m.Env.PyBytes_FromStringAndSize(m, cG+ga, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lm+912836+eH+2984))) = lo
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
	*(*int32)(unsafe.Add(a, uint32(Ew+912836+eE+588))) = eG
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
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey+912836+gc)))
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
	abq = int64(*(*int8)(unsafe.Add(a, uint32(EB+380621+eI))))
	kT = abq
ax:
	ED = m.G1
	lv = m.Env.PyLong_FromLongLong(m, kT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ED+912836+cI+3028))) = lv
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
	lz = Fn4330(m, 0, ly+740272, cJ)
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
	abr = int64(*(*int32)(unsafe.Add(a, uint32(EC+380628+cI+16))))
	kT = abr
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
	cK = m.Env.PyUnicode_FromStringAndSize(m, EK+94257, int32(9))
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
	lL = Fn4330(m, EO, ge+740360, lK)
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
	EX = m.Env.PyDict_GetItemString(m, gg, EW+43707)
	a = m.M
	if EX != 0 {
		goto fn
	}
	lN = 0
	lO = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[39])))
	EZ = m.Env.PyDict_SetItemString(m, gg, lO+43707, EY)
	a = m.M
	if EZ < lN {
		J = lN
		goto i
	}
fn:
	lP = 0
	E0 = Fn4331(m)
	a = m.M
	if E0 < lP {
		J = lP
		goto i
	}
	lQ = 0
	E1 = Fn4332(m)
	a = m.M
	if E1 < lQ {
		J = lQ
		goto i
	}
	lR = 0
	E2 = Fn4333(m)
	a = m.M
	if E2 < lR {
		J = lR
		goto i
	}
	lS = 0
	E3 = Fn4334(m)
	a = m.M
	if E3 < lS {
		J = lS
		goto i
	}
	lT = 0
	E4 = Fn4335(m)
	a = m.M
	if E4 < lT {
		J = lT
		goto i
	}
	lU = 0
	E5 = Fn4336(m)
	a = m.M
	if E5 < lU {
		J = lU
		goto i
	}
	lV = 0
	E6 = Fn4337(m)
	a = m.M
	if E6 < lV {
		J = lV
		goto i
	}
	lW = 0
	E7 = Fn4338(m)
	a = m.M
	if E7 < lW {
		J = lW
		goto i
	}
	lX = 0
	E8 = Fn4339(m)
	a = m.M
	if E8 < lX {
		J = lX
		goto i
	}
	lY = 0
	E9 = Fn4340(m)
	a = m.M
	if E9 < lY {
		J = lY
		goto i
	}
	lZ = 0
	Fa = Fn4341(m)
	a = m.M
	if Fa < lZ {
		J = lZ
		goto i
	}
	l1 = 0
	F = 1
	Fb = Fn4342(m)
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
	eK = Fn4343(m, Fd, eJ, eJ)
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
	eL = Fn4343(m, Fi, cM, cM)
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
	eM = Fn4343(m, Fn, cN, cN)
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
	eN = Fn4343(m, Fs, cO, cO)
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
	eP = Fn4343(m, Fx, eO, eO)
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
	eR = Fn4343(m, FC, eQ, eQ)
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
	Fn4344(m, cP, b+60, b+52, b+48)
	a = m.M
	mq = 15
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[58])))
	gn = Fn4343(m, FH, eS, eS)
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
	Fn4328(m, FS)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mA
	FT = m.G3
	FU = *(*int32)(unsafe.Add(a, uint32(FT)))
	FV = Fn4345(m, cP, FU)
	a = m.M
	if FV == mA {
		mB = cQ
		goto fs
	}
	eT = m.G1
	Fn4346(m, eT+43707, cQ, eT+2225)
	a = m.M
	Fn4347(m, cP, b+56, b+44, b+40)
	a = m.M
	FW = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[40])))
	FX = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[59])))
	FY = m.G10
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
	Fn4348(m, cP, F0, F1, F2)
	a = m.M
	k = 0
	l = mB
	n = F
	goto c
aI:
	cR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4344(m, cR, b+48, b+52, b+60)
	a = m.M
	mD = 22
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[60])))
	mE = 0
	cf = Fn4343(m, Gd, mE, mE)
	a = m.M
	if cf != 0 {
		goto fu
	}
	eU = 0
	cS = mD
Y:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, Go)
	a = m.M
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eV
	Fn4328(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	Gq = m.G3
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)))
	Gs = Fn4345(m, cR, Gr)
	a = m.M
	if Gs == eV {
		mQ = cS
		goto fv
	}
	eW = m.G1
	Fn4346(m, eW+43707, cS, eW+2225)
	a = m.M
	Fn4347(m, cR, b+40, b+44, b+56)
	a = m.M
	Gt = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[40])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[61])))
	Gv = m.G10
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
	Fn4348(m, cR, Gx, Gy, Gz)
	a = m.M
	k = 0
	l = mQ
	n = F
	goto c
ft:
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, F6)
	a = m.M
	mC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mC
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, F7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mC
	F8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4328(m, F8)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4348(m, cP, F9, Ga, Gb)
	a = m.M
	goto aI
fx:
	F3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4328(m, F3)
	a = m.M
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gr
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4328(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gr
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4328(m, F5)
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
	FQ = m.G9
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
	Fn4344(m, cT, b+60, b+52, b+48)
	a = m.M
	mR = 29
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[62])))
	gv = 0
	gw = Fn4343(m, GK, gv, gv)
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
	Fn4328(m, GV)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	Fn4328(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	GX = m.G3
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = Fn4345(m, cT, GY)
	a = m.M
	if GZ == cV {
		m1 = cU
		goto fB
	}
	eX = m.G1
	Fn4346(m, eX+43707, cU, eX+2225)
	a = m.M
	Fn4347(m, cT, b+56, b+44, b+40)
	a = m.M
	G4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[40])))
	Ha = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
	Hb = m.G10
	Hc = m.Env.PyDict_SetItem(m, G4, Ha, Hb)
	a = m.M
	if 0 <= Hc {
		goto fC
	}
	m1 = 33
fB:
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	He = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4348(m, cT, Hd, He, Hf)
	a = m.M
	k = 0
	l = m1
	n = F
	goto c
fw:
	GD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4328(m, GD)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gu
	GE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, GE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gu
	GF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, GF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gu
	GG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4348(m, cR, GG, GH, GI)
	a = m.M
	goto aJ
fD:
	GA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4328(m, GA)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	GB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4328(m, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gt
	GC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4328(m, GC)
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
	Gm = m.G9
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
	Fn4344(m, cW, b+48, b+52, b+60)
	a = m.M
	m2 = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Hp
	gB = 36
	Hq = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[65])))
	bi = Fn4343(m, Hq, b+64, 1)
	a = m.M
	if bi != 0 {
		goto fH
	}
	cX = 0
	cg = gB
z:
	HC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, HC)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	HD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, HD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eY
	Fn4328(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eY
	HE = m.G3
	HF = *(*int32)(unsafe.Add(a, uint32(HE)))
	HG = Fn4345(m, cW, HF)
	a = m.M
	if HG == eY {
		ng = cg
		goto fI
	}
	eZ = m.G1
	Fn4346(m, eZ+43707, cg, eZ+2225)
	a = m.M
	Fn4347(m, cW, b+40, b+44, b+56)
	a = m.M
	HH = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[40])))
	HI = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[66])))
	HJ = m.G10
	HK = m.Env.PyDict_SetItem(m, HH, HI, HJ)
	a = m.M
	if 0 <= HK {
		goto fJ
	}
	ng = 40
fI:
	HL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4348(m, cW, HL, HM, HN)
	a = m.M
	k = 0
	l = ng
	n = 1
	goto c
fC:
	Hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, Hj)
	a = m.M
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gA
	Hk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, Hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gA
	Hl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4328(m, Hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gA
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4348(m, cT, Hm, Hn, Ho)
	a = m.M
	goto aM
fK:
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4328(m, Hg)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	Hh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4328(m, Hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4328(m, Hi)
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
	GT = m.G9
	GU = m.Env.PyDict_SetItem(m, GR, GS, GT)
	a = m.M
	if 0 <= GU {
		goto fK
	}
	cU = 31
	goto Z
aN:
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[52])))
	cY = Fn4350(m, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	if cY != 0 {
		goto fL
	}
	cF = 42
	goto r
fJ:
	HR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4328(m, HR)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gG
	HS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4328(m, HS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gG
	HT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4328(m, HT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gG
	HU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	HV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4348(m, cW, HU, HV, HW)
	a = m.M
	goto aN
fM:
	HO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4328(m, HO)
	a = m.M
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	HP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4328(m, HP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4328(m, HQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gF
	goto aN
fH:
	Hr = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[64])))
	gC = Fn4349(m, bi, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gC
	if gC == 0 {
		cX = bi
		cg = gB
		goto z
	}
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[40])))
	Hu = m.Env.PyDict_SetItem(m, Ht, m3, gC)
	a = m.M
	if Hu < 0 {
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
	Hv = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(Hv)+76))
	if nb == m8 {
		goto fN
	}
	Hw = m.T0[nb].(func(*base.Module, int32, int32, int32) int32)(m, gE, na, 0)
	a = m.M
	nc = Hw
fO:
	nd = 0
	if nd <= nc {
		goto fP
	}
	cX = nd
	cg = 37
	goto z
fN:
	Hx = m.Env.PyObject_SetAttr(m, gE, na, int32(0))
	a = m.M
	nc = Hx
	goto fO
fP:
	ne = 0
	nf = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[40])))
	Hz = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[66])))
	HA = m.G9
	HB = m.Env.PyDict_SetItem(m, Hy, Hz, HA)
	a = m.M
	if ne <= HB {
		goto fM
	}
	cX = ne
	cg = 38
	goto z
fL:
	HZ = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[67])))
	H0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(H0)+72))
	if ni == 0 {
		goto fQ
	}
	H1 = m.T0[ni].(func(*base.Module, int32, int32) int32)(m, cY, nh)
	a = m.M
	gH = H1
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
	H2 = m.Env.PyObject_GetAttr(m, cY, nh)
	a = m.M
	gH = H2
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
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H5 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[68])))
	nm = Fn4351(m, H4, H5)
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
	H6 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[40])))
	H7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[69])))
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H9 = m.Env.PyDict_SetItem(m, H6, H7, H8)
	a = m.M
	if !(gK <= H9) {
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
	Ia = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[40])))
	Ib = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[70])))
	Ic = m.G5
	Id = m.Env.PyDict_SetItem(m, Ia, Ib, Ic)
	a = m.M
	if Id < ns {
		h = nt
		i = gL
		goto b
	}
	e0 = 0
	nv = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[40])))
	If = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[68])))
	Ig = m.G5
	Ih = m.Env.PyDict_SetItem(m, Ie, If, Ig)
	a = m.M
	if Ih < e0 {
		c = e0
		d = e0
		e = e0
		f = nt
		g = gL
		goto a
	}
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[52])))
	cZ = Fn4350(m, Ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	if cZ == 0 {
		cF = 44
		goto r
	}
	Ik = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[67])))
	Il = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Il)+72))
	if nx == 0 {
		goto fT
	}
	Im = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, cZ, nw)
	a = m.M
	gN = Im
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
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Iq = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[70])))
	nC = Fn4352(m, Ip, Iq)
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
	Ir = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[70])))
	gQ = 0
	e1 = Fn4343(m, Is, gQ, gQ)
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
	It = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[40])))
	Iu = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[70])))
	Iv = m.Env.PyDict_SetItem(m, It, Iu, e1)
	a = m.M
	if Iv < 0 {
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
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[53])))
	c1 = Fn4350(m, IJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c1
	if c1 == 0 {
		DJ = c0
		DK = am
		goto aW
	}
	IK = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[71])))
	IL = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(IL)+72))
	if nU == 0 {
		goto fX
	}
	IM = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c1, nT)
	a = m.M
	gU = IM
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gU
	if gU != 0 {
		goto fZ
	}
	cF = 49
	goto r
fT:
	In = m.Env.PyObject_GetAttr(m, cZ, nw)
	a = m.M
	gN = In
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
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[69])))
	aK = Fn4350(m, Ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	nJ = 46
	if aK == 0 {
		k = c0
		l = nJ
		n = am
		goto c
	}
	Iy = m.G9
	if aK == Iy {
		goto aX
	}
	Iz = m.G10
	if aK == Iz {
		goto aX
	}
	IA = m.G5
	if aK != IA {
		goto f0
	}
aX:
	IB = m.G9
	e2 = aK
	nL = base.B2i32(aK != IB)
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
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[68])))
	gS = 0
	e3 = Fn4343(m, IE, gS, gS)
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
	IF = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[40])))
	IG = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[68])))
	IH = m.Env.PyDict_SetItem(m, IF, IG, e3)
	a = m.M
	if IH < 0 {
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
	IC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e2 = IC
	nL = base.B2i32(nK == 0)
	goto f1
aW:
	k = DJ
	l = 49
	n = DK
	goto c
fX:
	IN = m.Env.PyObject_GetAttr(m, c1, nT)
	a = m.M
	gU = IN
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
	IO = m.G1
	R = 1
	IP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	IQ = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[72])))
	nX = Fn4352(m, IP, IQ)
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
	IR = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[73])))
	gY = 0
	e5 = Fn4343(m, IS, gY, gY)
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
	IT = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[40])))
	IU = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[73])))
	IV = m.Env.PyDict_SetItem(m, IT, IU, e5)
	a = m.M
	if IV < 0 {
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
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[69])))
	aL = Fn4350(m, I1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	g0 = 54
	if aL == 0 {
		G = e4
		H = g0
		I = R
		goto j
	}
	I2 = m.G9
	if aL == I2 {
		goto a2
	}
	I3 = m.G10
	if aL == I3 {
		goto a2
	}
	I4 = m.G5
	if aL != I4 {
		goto f4
	}
a2:
	I5 = m.G9
	e6 = aL
	n7 = base.B2i32(aL != I5)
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
	ob = oa + 915852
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
	I7 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[40])))
	I8 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[75])))
	I9 = m.Env.PyDict_SetItem(m, I7, I8, ol)
	a = m.M
	if I9 < 0 {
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
	Ja = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[52])))
	g3 = Fn4350(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g3
	g4 = 57
	if g3 == e7 {
		u = e7
		v = g4
		w = R
		goto f
	}
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[76])))
	op = m.Env.PyObject_HasAttrWithError(m, g3, Jd)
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
	Je = m.G10
	os = *(*int32)(unsafe.Add(a, uint32(Je)))
	if 1073741823 < os {
		goto f8
	}
	Jf = m.G10
	*(*int32)(unsafe.Add(a, uint32(Jf))) = os + 1
f8:
	Jg = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Jg
aa:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c3
	oG = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[40])))
	Js = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[77])))
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ju = m.Env.PyDict_SetItem(m, Jr, Js, Jt)
	a = m.M
	if Ju < c3 {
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
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[52])))
	g8 = Fn4350(m, Jw)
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
	IW = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[40])))
	IX = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[73])))
	IY = m.G5
	IZ = m.Env.PyDict_SetItem(m, IW, IX, IY)
	a = m.M
	if n4 <= IZ {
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
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = I6
	n7 = base.B2i32(n6 == 0)
	goto f5
a4:
	*(*int32)(unsafe.Add(a, uint32(oj))) = ok + 1
	g1 = oi
	goto a5
f6:
	oe = m.G1
	of = oe + 915848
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
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[53])))
	aM = Fn4350(m, Ji)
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
	Jj = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[71])))
	Jk = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(Jk)+72))
	if ov == 0 {
		goto ga
	}
	Jl = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aM, ou)
	a = m.M
	an = Jl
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
	Jm = m.Env.PyObject_GetAttr(m, aM, ou)
	a = m.M
	an = Jm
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
	Jn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jn
	Jo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[80])))
	oA = 0
	Jp = m.Env.PyObject_VectorcallMethod(m, Jo, b+64, int32(-2147483646), oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Jp
	Fn4328(m, an)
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
	Jq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c2 = Jq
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
	Jx = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[81])))
	oL = m.Env.PyObject_HasAttrWithError(m, g8, Jy)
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
	Jz = m.G10
	JA = m.G9
	if oL != 0 {
		goto gf
	}
	c4 = Jz
gg:
	oO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oO {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = oO + 1
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	oP = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[40])))
	JC = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[82])))
	JD = m.Env.PyDict_SetItem(m, JB, JC, c4)
	a = m.M
	if JD < 0 {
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
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[70])))
	bj = Fn4350(m, JF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	c5 = 60
	if bj == oS {
		h = c5
		i = aN
		goto b
	}
	JG = m.G9
	if bj == JG {
		goto bg
	}
	JH = m.G10
	if bj == JH {
		goto bg
	}
	JI = m.G5
	if bj != JI {
		goto gi
	}
bg:
	JJ = m.G9
	oU = base.B2i32(bj == JJ)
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
	JK = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[70])))
	hb = Fn4350(m, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hb
	if hb == fa {
		u = fa
		v = c5
		w = aN
		goto f
	}
	JM = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[83])))
	oW = m.Env.PyObject_HasAttrWithError(m, hb, JN)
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
	JO = m.G10
	JP = m.G9
	if oW != 0 {
		goto gl
	}
	fb = JO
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
	JR = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[40])))
	JS = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[84])))
	JT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	JU = m.Env.PyDict_SetItem(m, JR, JS, JT)
	a = m.M
	if JU < o2 {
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
	JV = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[40])))
	JW = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[85])))
	JX = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[86])))
	JY = m.Env.PyDict_SetItem(m, JV, JW, JX)
	a = m.M
	if he <= JY {
		goto gp
	}
	k = he
	l = 63
	n = aN
	goto c
gf:
	c4 = JA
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
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c7 = JQ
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
	fb = JP
	goto gm
gp:
	x = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = JZ
	J0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J0
	J1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J1
	J2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J2
	abs = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = abs
	J3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J4
	J5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J5
	J6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J6
	J7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J7
	J8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J8
	J9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J9
	Ka = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ka
	Kb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kd
	Ke = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ke
	Kf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Kf
	Kg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Kg
	Kh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Kh
	Ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Ki
	Kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Kj
	Kk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Kk
	hg = Fn4353(m, b+64, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hg
	if hg == 0 {
		cF = 65
		goto r
	}
	o6 = 0
	o7 = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[40])))
	Km = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[110])))
	Kn = m.Env.PyDict_SetItem(m, Kl, Km, hg)
	a = m.M
	if !(o6 <= Kn) {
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
	Ko = m.G55
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kp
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
	Kq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pd = Kq
gr:
	fc = 1
	fd = 75
	S = Fn4354(m, pd)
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
	hj = Fn4355(m, S)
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
	Kr = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[111])))
	pj = 0
	bk = Fn4356(m, hj, S, pi, pi, Kr, pj)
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
	Ks = m.G1
	Kt = m.Env.PyDict_SetItemString(m, bk, Ks+84701, hk)
	a = m.M
	if Kt < 0 {
		G = S
		H = fd
		I = fc
		goto j
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = Ku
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
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Kx = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[95])))
	hl = Fn4357(m, Kw, Kx, S, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	if hl == 0 {
		o = pm
		p = S
		q = 75
		r = 1
		goto d
	}
	Ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	pn = 0
	po = 1
	pp = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[40])))
	KA = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[95])))
	KB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KC = m.Env.PyDict_SetItem(m, Kz, KA, KB)
	a = m.M
	if !(pn <= KC) {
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
	KD = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[95])))
	ci = Fn4350(m, KE)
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
	ao = Fn4354(m, bl)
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
	ap = Fn4355(m, ao)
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
	KF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	KG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[112])))
	hq = Fn4356(m, ap, ao, pE, pE, KF, KG)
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
	KH = m.G1
	KI = m.Env.PyDict_SetItemString(m, hq, KH+84701, hr)
	a = m.M
	if pF <= KI {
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
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[109])))
	KM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hs = Fn4357(m, ap, KL, ao, KM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hs
	if hs == pI {
		goto a9
	}
	KN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	pJ = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[40])))
	KP = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[109])))
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	KR = m.Env.PyDict_SetItem(m, KO, KP, KQ)
	a = m.M
	if KR < 0 {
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
	KS = m.G55
	KT = *(*int32)(unsafe.Add(a, uint32(KS)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KT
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
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fh = KJ
	goto bt
gv:
	pT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pT {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = pT + 1
gw:
	pU = Fn4354(m, K)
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
	KU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = Fn4355(m, KU)
	a = m.M
	if aq == fk {
		fN = fk
		fO = fj
		fP = fi
		goto B
	}
	hv = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[96])))
	KW = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[111])))
	KX = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[113])))
	hw = Fn4356(m, aq, KV, pX, pX, KW, KX)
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
	KY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if KY == K {
		goto gx
	}
	KZ = m.G1
	K0 = m.Env.PyDict_SetItemString(m, hw, KZ+84701, K)
	a = m.M
	if K0 < 0 {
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
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[96])))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = Fn4357(m, aq, K2, K3, K4)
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
	K5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	p0 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[40])))
	K7 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[96])))
	K8 = m.Env.PyDict_SetItem(m, K6, K7, bm)
	a = m.M
	if K8 < 0 {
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
	K9 = m.G55
	La = *(*int32)(unsafe.Add(a, uint32(K9)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = La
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
	qc = Fn4354(m, ar)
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
	Lb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ad = Fn4355(m, Lb)
	a = m.M
	if ad == hz {
		fN = hz
		fO = fm
		fP = fl
		goto B
	}
	hA = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[114])))
	Ld = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[111])))
	Le = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[115])))
	bn = Fn4356(m, ad, Lc, qf, qf, Ld, Le)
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
	Lf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Lf == hB {
		fn = hB
		goto gz
	}
	Lg = m.G1
	Lh = m.Env.PyDict_SetItemString(m, bn, Lg+84701, hB)
	a = m.M
	if Lh < 0 {
		G = ad
		H = fm
		I = fl
		goto j
	}
	Li = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = Li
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
	Lj = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[114])))
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hC = Fn4357(m, ad, Lk, Ll, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	if hC == 0 {
		o = qi
		p = ad
		q = 86
		r = 1
		goto d
	}
	Lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	qj = 0
	qk = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[40])))
	Lo = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[114])))
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lq = m.Env.PyDict_SetItem(m, Ln, Lo, Lp)
	a = m.M
	if !(qj <= Lq) {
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
	Lr = m.G16
	Ls = *(*int32)(unsafe.Add(a, uint32(Lr)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ls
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
	at = Fn4354(m, as)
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
	au = Fn4355(m, at)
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
	Lt = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[111])))
	Lu = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[117])))
	hI = Fn4356(m, au, at, qw, qw, Lt, Lu)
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
	Lv = m.G1
	Lw = m.Env.PyDict_SetItemString(m, hI, Lv+84701, hJ)
	a = m.M
	if qx <= Lw {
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
	Ly = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(Ly)+uint32(_consts[116])))
	LA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hK = Fn4357(m, au, Lz, at, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	if hK == qA {
		goto bO
	}
	LB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hK)
	a = m.M
	qB = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	LD = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[116])))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	LF = m.Env.PyDict_SetItem(m, LC, LD, LE)
	a = m.M
	if LF < 0 {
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
	LG = m.G16
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = LH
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
	Lx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = Lx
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
	qM = Fn4354(m, L)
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
	LI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aO = Fn4355(m, LI)
	a = m.M
	if aO == hP {
		B = hP
		C = hO
		D = hN
		goto h
	}
	hQ = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qP = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[118])))
	LK = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[111])))
	LL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[119])))
	hR = Fn4356(m, aO, LJ, qP, qP, LK, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	if hR == 0 {
		goto bU
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if LM == L {
		goto gE
	}
	LN = m.G1
	LO = m.Env.PyDict_SetItemString(m, hR, LN+84701, L)
	a = m.M
	if LO < 0 {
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
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[118])))
	LR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bo = Fn4357(m, aO, LQ, LR, LS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	if bo == 0 {
		goto bU
	}
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	qS = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[40])))
	LV = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[118])))
	LW = m.Env.PyDict_SetItem(m, LU, LV, bo)
	a = m.M
	if LW < 0 {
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
	LX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[120])))
	LY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[111])))
	LZ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[40])))
	L0 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	hV = Fn4358(m, da+739408, LX, hU, LY, LZ, L0)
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
	L3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	q1 = 0
	q2 = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[40])))
	L6 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[120])))
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mb = m.Env.PyDict_SetItem(m, L4, L6, Ma)
	a = m.M
	if !(q1 <= Mb) {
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
	Mc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[122])))
	Md = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[111])))
	Me = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[40])))
	Mf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[123])))
	hY = Fn4358(m, db+739424, Mc, hX, Md, Me, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	if hY == 0 {
		s = hX
		t = 118
		goto e
	}
	Mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	q5 = 0
	q6 = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[40])))
	Mi = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[122])))
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mk = m.Env.PyDict_SetItem(m, Mh, Mi, Mj)
	a = m.M
	if !(q5 <= Mk) {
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
	Ml = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[124])))
	Mm = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[111])))
	Mn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[40])))
	Mo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[125])))
	h1 = Fn4358(m, dc+739440, Ml, h0, Mm, Mn, Mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	if h1 == 0 {
		s = h0
		t = 137
		goto e
	}
	Mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	q9 = 0
	ra = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[40])))
	Mr = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[124])))
	Ms = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Mt = m.Env.PyDict_SetItem(m, Mq, Mr, Ms)
	a = m.M
	if !(q9 <= Mt) {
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
	Mu = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[126])))
	Mv = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[111])))
	Mw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[40])))
	Mx = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	h4 = Fn4358(m, dd+739456, Mu, h3, Mv, Mw, Mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	if h4 == 0 {
		s = h3
		t = 178
		goto e
	}
	My = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h4)
	a = m.M
	rd = 0
	re = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[40])))
	MA = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[126])))
	MB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MC = m.Env.PyDict_SetItem(m, Mz, MA, MB)
	a = m.M
	if !(rd <= MC) {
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
	MD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[128])))
	ME = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[111])))
	MF = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[40])))
	MG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[129])))
	h7 = Fn4358(m, de+739472, MD, h6, ME, MF, MG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	if h7 == 0 {
		s = h6
		t = 229
		goto e
	}
	MH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	MI = m.G1
	fq = 0
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MK = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[130])))
	rh = m.Env.PyObject_CallObject(m, MK, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(MJ)+56)) = rh
	h8 = 1
	h9 = 229
	if rh == fq {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ML = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[75])))
	ri = Fn4350(m, MM)
	a = m.M
	if ri == 0 {
		B = fq
		C = h9
		D = h8
		goto h
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+56))
	MN = *(*int32)(unsafe.Add(a, uint32(ia)+56))
	*(*int32)(unsafe.Add(a, uint32(MN)+8)) = ri
	MO = m.G2
	*(*int32)(unsafe.Add(a, uint32(ia)+72)) = MO + 2296
	fr = 0
	rj = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[40])))
	MQ = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[128])))
	MR = m.Env.PyDict_SetItem(m, MP, MQ, ia)
	a = m.M
	if MR < fr {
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
	MS = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[87])))
	MT = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[111])))
	MU = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[40])))
	MV = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[131])))
	id = Fn4358(m, df+739488, MS, ic, MT, MU, MV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	if id == 0 {
		s = ic
		t = 249
		goto e
	}
	MW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	MX = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ie = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(rm)+64)) = ie
	rn = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rn {
		ro = rm
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = rn + 1
	MY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ro = MY
gG:
	rp = 0
	rq = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[40])))
	M0 = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[87])))
	M1 = m.Env.PyDict_SetItem(m, MZ, M0, ro)
	a = m.M
	if !(rp <= M1) {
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
	M2 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[133])))
	M3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[111])))
	M4 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[40])))
	M5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[134])))
	ii = Fn4358(m, dg+739504, M2, ih, M3, M4, M5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ii
	if ii == 0 {
		s = ih
		t = 259
		goto e
	}
	M6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ii)
	a = m.M
	rt = 0
	ru = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[40])))
	M8 = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[133])))
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Na = m.Env.PyDict_SetItem(m, M7, M8, M9)
	a = m.M
	if !(rt <= Na) {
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
	Nb = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[135])))
	Nc = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[111])))
	Nd = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[40])))
	Ne = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[136])))
	il = Fn4358(m, dh+739520, Nb, ik, Nc, Nd, Ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = il
	if il == 0 {
		s = ik
		t = 277
		goto e
	}
	Nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, il)
	a = m.M
	rx = 0
	ry = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[40])))
	Nh = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[135])))
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nj = m.Env.PyDict_SetItem(m, Ng, Nh, Ni)
	a = m.M
	if !(rx <= Nj) {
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
	Nk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[137])))
	Nl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[111])))
	Nm = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[40])))
	Nn = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[138])))
	io = Fn4358(m, di+739536, Nk, in, Nl, Nm, Nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = io
	if io == 0 {
		s = in
		t = 280
		goto e
	}
	No = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, io)
	a = m.M
	rB = 0
	rC = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[40])))
	Nq = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[137])))
	Nr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ns = m.Env.PyDict_SetItem(m, Np, Nq, Nr)
	a = m.M
	if !(rB <= Ns) {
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
	Nt = m.G1
	Nu = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[139])))
	Nv = m.G9
	Nw = m.Env.PyDict_SetItem(m, iq, Nu, Nv)
	a = m.M
	if Nw < 0 {
		h = ir
		i = dj
		goto b
	}
	dk = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[88])))
	rG = 0
	Ny = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[111])))
	Nz = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[40])))
	NA = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[140])))
	aP = Fn4358(m, dk+739552, Nx, rG, Ny, Nz, NA)
	a = m.M
	if aP == rG {
		h = ir
		i = dj
		goto b
	}
	NB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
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
	NC = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[40])))
	ND = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[88])))
	NE = m.Env.PyDict_SetItem(m, NC, ND, aP)
	a = m.M
	if !(rK <= NE) {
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
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[139])))
	NH = m.G9
	NI = m.Env.PyDict_SetItem(m, av, NG, NH)
	a = m.M
	if NI < 0 {
		G = av
		H = rP
		I = dj
		goto j
	}
	rQ = 0
	dl = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[89])))
	NK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[111])))
	NL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[40])))
	NM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[141])))
	iu = Fn4358(m, dl+739568, NJ, rQ, NK, NL, NM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iu
	if iu == 0 {
		o = rQ
		p = av
		q = 355
		r = 1
		goto d
	}
	NN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iu)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(NO)+68)) = av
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
	NP = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[40])))
	NQ = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[89])))
	NR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NS = m.Env.PyDict_SetItem(m, NP, NQ, NR)
	a = m.M
	if !(rR <= NS) {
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
	NT = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[52])))
	iw = Fn4350(m, NU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iw
	if iw == 0 {
		s = rV
		t = 381
		goto e
	}
	dn = 1
	NV = m.G1
	NW = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[142])))
	rW = m.Env.PyObject_HasAttrWithError(m, iw, NW)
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
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[139])))
	Oj = m.G9
	Ok = m.Env.PyDict_SetItem(m, aw, Oi, Oj)
	a = m.M
	if Ok < 0 {
		G = aw
		H = se
		I = dn
		goto j
	}
	sf = 0
	dq = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[90])))
	Om = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[111])))
	On = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[40])))
	Oo = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	iD = Fn4358(m, dq+739616, Ol, sf, Om, On, Oo)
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
	N9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[144])))
	r8 = 0
	Oa = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[111])))
	Ob = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[40])))
	Oc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[145])))
	bp = Fn4358(m, dp+739600, N9, r8, Oa, Ob, Oc)
	a = m.M
	if bp == r8 {
		h = r7
		i = dn
		goto b
	}
	Od = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	r9 = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[40])))
	Of = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[144])))
	Og = m.Env.PyDict_SetItem(m, Oe, Of, bp)
	a = m.M
	if 0 <= Og {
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
	NX = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(NX)+uint32(_consts[139])))
	NZ = m.G9
	N0 = m.Env.PyDict_SetItem(m, iz, NY, NZ)
	a = m.M
	if N0 < 0 {
		V = iA
		goto l
	}
	do = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[144])))
	rZ = 0
	N2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[111])))
	N3 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[40])))
	N4 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[146])))
	aQ = Fn4358(m, do+739584, N1, rZ, N2, N3, N4)
	a = m.M
	if aQ == rZ {
		V = iA
		goto l
	}
	N5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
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
	N6 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[40])))
	N7 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[144])))
	N8 = m.Env.PyDict_SetItem(m, N6, N7, aQ)
	a = m.M
	if !(r3 <= N8) {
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
	Op = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Oq)+68)) = aw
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
	Or = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[40])))
	Os = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[90])))
	Ot = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ou = m.Env.PyDict_SetItem(m, Or, Os, Ot)
	a = m.M
	if !(sg <= Ou) {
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
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[139])))
	Ox = m.G9
	Oy = m.Env.PyDict_SetItem(m, iF, Ow, Ox)
	a = m.M
	if Oy < 0 {
		h = iG
		i = ds
		goto b
	}
	dt = m.G1
	Oz = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[91])))
	sl = 0
	OA = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[111])))
	OB = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[40])))
	OC = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[147])))
	aR = Fn4358(m, dt+739632, Oz, sl, OA, OB, OC)
	a = m.M
	if aR == sl {
		h = iG
		i = ds
		goto b
	}
	OD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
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
	OE = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[40])))
	OF = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[91])))
	OG = m.Env.PyDict_SetItem(m, OE, OF, aR)
	a = m.M
	if !(sp <= OG) {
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
	OH = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[139])))
	OJ = m.G9
	OK = m.Env.PyDict_SetItem(m, ax, OI, OJ)
	a = m.M
	if OK < 0 {
		G = ax
		H = su
		I = ds
		goto j
	}
	sv = 0
	du = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[148])))
	OM = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[111])))
	ON = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[40])))
	OO = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[149])))
	iJ = Fn4358(m, du+739648, OL, sv, OM, ON, OO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		o = sv
		p = ax
		q = 493
		r = 1
		goto d
	}
	OP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iJ)
	a = m.M
	OQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(OQ)+68)) = ax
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
	OR = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[40])))
	OS = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[148])))
	OT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OU = m.Env.PyDict_SetItem(m, OR, OS, OT)
	a = m.M
	if !(sw <= OU) {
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
	OV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[105])))
	OW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111])))
	OX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[40])))
	OY = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[150])))
	iM = Fn4358(m, dw+739664, OV, iL, OW, OX, OY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iM
	if iM == 0 {
		s = iL
		t = 533
		goto e
	}
	OZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	sA = 0
	sB = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[40])))
	O1 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[105])))
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	O3 = m.Env.PyDict_SetItem(m, O0, O1, O2)
	a = m.M
	if !(sA <= O3) {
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
	O4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[151])))
	O5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[111])))
	O6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[40])))
	O7 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[152])))
	iP = Fn4358(m, dx+739680, O4, iO, O5, O6, O7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iP
	if iP == 0 {
		s = iO
		t = 545
		goto e
	}
	O8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iP)
	a = m.M
	O9 = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iQ = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(sE)+64)) = iQ
	sF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < sF {
		sG = sE
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(iQ))) = sF + 1
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sG = Pa
gL:
	sH = 0
	sI = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[40])))
	Pc = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[151])))
	Pd = m.Env.PyDict_SetItem(m, Pb, Pc, sG)
	a = m.M
	if !(sH <= Pd) {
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
	Pe = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	Pf = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[111])))
	Pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[40])))
	Ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[154])))
	iT = Fn4358(m, dy+739696, Pe, iS, Pf, Pg, Ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == 0 {
		s = iS
		t = 611
		goto e
	}
	Pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Pj = m.G1
	fs = 0
	Pk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pl = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[130])))
	sL = m.Env.PyObject_CallObject(m, Pl, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Pk)+56)) = sL
	iU = 1
	iV = 611
	if sL == fs {
		B = fs
		C = iV
		D = iU
		goto h
	}
	Pm = m.G1
	Pn = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[148])))
	sM = Fn4350(m, Pn)
	a = m.M
	if sM == 0 {
		B = fs
		C = iV
		D = iU
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Po = *(*int32)(unsafe.Add(a, uint32(iW)+56))
	*(*int32)(unsafe.Add(a, uint32(Po)+8)) = sM
	Pp = m.G2
	*(*int32)(unsafe.Add(a, uint32(iW)+72)) = Pp + 2297
	ft = 0
	sN = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[40])))
	Pr = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[92])))
	Ps = m.Env.PyDict_SetItem(m, Pq, Pr, iW)
	a = m.M
	if Ps < ft {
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
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[52])))
	dz = Fn4350(m, Pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dz
	if dz == 0 {
		s = sQ
		t = 659
		goto e
	}
	Pv = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[155])))
	Pw = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Pw)+72))
	if sS == 0 {
		goto gM
	}
	Px = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, dz, sR)
	a = m.M
	bq = Px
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
	Pz = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[156])))
	sW = m.Env.PyObject_HasAttrWithError(m, bq, PA)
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
	Py = m.Env.PyObject_GetAttr(m, dz, sR)
	a = m.M
	bq = Py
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
	PB = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[158])))
	br = Fn4358(m, s4+739712, s2, s5, s1, s0, PB)
	a = m.M
	if br == s5 {
		h = s3
		i = Z
		goto b
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	s6 = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[40])))
	PE = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[157])))
	PF = m.Env.PyDict_SetItem(m, PD, PE, br)
	a = m.M
	if PF < 0 {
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
	PL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[159])))
	th = 0
	PM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[111])))
	PN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[40])))
	PO = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[160])))
	bt = Fn4358(m, dA+739744, PL, th, PM, PN, PO)
	a = m.M
	if bt == th {
		h = tg
		i = Z
		goto b
	}
	PP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	ti = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[40])))
	PR = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[159])))
	PS = m.Env.PyDict_SetItem(m, PQ, PR, bt)
	a = m.M
	if 0 <= PS {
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
	PG = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[161])))
	bs = Fn4358(m, ta+739728, s2, tb, s1, s0, PG)
	a = m.M
	if bs == tb {
		h = s9
		i = Z
		goto b
	}
	PH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	tc = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[40])))
	PJ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[157])))
	PK = m.Env.PyDict_SetItem(m, PI, PJ, bs)
	a = m.M
	if PK < 0 {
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
	PT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[162])))
	tn = 0
	PU = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[111])))
	PV = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[40])))
	PW = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[163])))
	bu = Fn4358(m, dB+739760, PT, tn, PU, PV, PW)
	a = m.M
	if bu == tn {
		h = tm
		i = Z
		goto b
	}
	PX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	to = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[40])))
	PZ = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[162])))
	P0 = m.Env.PyDict_SetItem(m, PY, PZ, bu)
	a = m.M
	if !(0 <= P0) {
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
	P1 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[164])))
	tt = 0
	P2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[111])))
	P3 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40])))
	P4 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[165])))
	bv = Fn4358(m, dC+739776, P1, tt, P2, P3, P4)
	a = m.M
	if bv == tt {
		h = ts
		i = Z
		goto b
	}
	P5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	tu = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[40])))
	P7 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[164])))
	P8 = m.Env.PyDict_SetItem(m, P6, P7, bv)
	a = m.M
	if !(0 <= P8) {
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
	P9 = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[52])))
	dD = Fn4350(m, Qa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	if dD == 0 {
		cF = 805
		goto r
	}
	Qb = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[166])))
	Qc = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	tz = *(*int32)(unsafe.Add(a, uint32(Qc)+72))
	if tz == 0 {
		goto gR
	}
	Qd = m.T0[tz].(func(*base.Module, int32, int32) int32)(m, dD, ty)
	a = m.M
	i0 = Qd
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
	Qf = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[52])))
	dE = Fn4350(m, Qg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dE
	if dE == i2 {
		Dv = i2
		goto cs
	}
	Qh = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[54])))
	Qi = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(Qi)+72))
	if tD == 0 {
		goto gT
	}
	Qj = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, dE, tC)
	a = m.M
	bw = Qj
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
	Ql = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[52])))
	dF = Fn4350(m, Qm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dF
	if dF == i4 {
		Dv = i4
		goto cs
	}
	Qn = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[167])))
	Qo = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(Qo)+72))
	if tH == 0 {
		goto gV
	}
	Qp = m.T0[tH].(func(*base.Module, int32, int32) int32)(m, dF, tG)
	a = m.M
	T = Qp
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
	Qr = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[52])))
	dG = Fn4350(m, Qs)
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
	Qe = m.Env.PyObject_GetAttr(m, dD, ty)
	a = m.M
	i0 = Qe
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
	Qk = m.Env.PyObject_GetAttr(m, dE, tC)
	a = m.M
	bw = Qk
	goto gU
gV:
	Qq = m.Env.PyObject_GetAttr(m, dF, tG)
	a = m.M
	T = Qq
	goto gW
gX:
	Qt = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[168])))
	Qu = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	tM = *(*int32)(unsafe.Add(a, uint32(Qu)+72))
	if tM == 0 {
		goto gY
	}
	Qv = m.T0[tM].(func(*base.Module, int32, int32) int32)(m, dG, tL)
	a = m.M
	aS = Qv
gZ:
	if aS != 0 {
		goto g0
	}
	fN = T
	fO = 805
	fP = 1
	goto B
gY:
	Qw = m.Env.PyObject_GetAttr(m, dG, tL)
	a = m.M
	aS = Qw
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
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Qy = m.Env.PySet_Add(m, i8, Qx)
	a = m.M
	if Qy < 0 {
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
	Qz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QA = m.Env.PySet_Add(m, Qz, bw)
	a = m.M
	if QA < tR {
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
	QB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QC = m.Env.PySet_Add(m, QB, T)
	a = m.M
	if QC < tU {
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
	QD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QE = m.Env.PySet_Add(m, QD, aS)
	a = m.M
	if QE < tX {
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
	QF = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[52])))
	aT = Fn4350(m, QG)
	a = m.M
	if aT == jb {
		B = jb
		C = t0
		D = i9
		goto h
	}
	QH = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[169])))
	QI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	t2 = *(*int32)(unsafe.Add(a, uint32(QI)+72))
	if t2 == 0 {
		goto g1
	}
	QJ = m.T0[t2].(func(*base.Module, int32, int32) int32)(m, aT, t1)
	a = m.M
	bx = QJ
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
	QK = m.Env.PyObject_GetAttr(m, aT, t1)
	a = m.M
	bx = QK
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
	QL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	E = m.Env.PyObject_RichCompare(m, QL, bx, t5)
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
	QM = m.G9
	if E == QM {
		goto cD
	}
	QN = m.G10
	if E == QN {
		goto cD
	}
	QO = m.G5
	if E != QO {
		goto g4
	}
cD:
	QP = m.G9
	ud = base.B2i32(E == QP)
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
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[52])))
	aU = Fn4350(m, QR)
	a = m.M
	if aU == 0 {
		V = jd
		goto l
	}
	QS = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[170])))
	QT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ug = *(*int32)(unsafe.Add(a, uint32(QT)+72))
	if ug == 0 {
		goto g7
	}
	QU = m.T0[ug].(func(*base.Module, int32, int32) int32)(m, aU, uf)
	a = m.M
	ay = QU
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
	Rk = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[40])))
	Rl = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[171])))
	Rm = m.Env.PyDict_SetItem(m, Rk, Rl, aa)
	a = m.M
	if 0 <= Rm {
		goto ha
	}
	y = 0
	z = aa
	A = 805
	goto g
g7:
	QV = m.Env.PyObject_GetAttr(m, aU, uf)
	a = m.M
	ay = QV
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
	QW = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[52])))
	aV = Fn4350(m, QX)
	a = m.M
	if aV == 0 {
		kM = ay
		kN = jd
		kO = t5
		goto aj
	}
	QY = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[172])))
	QZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uk = *(*int32)(unsafe.Add(a, uint32(QZ)+72))
	if uk == 0 {
		goto hb
	}
	Q0 = m.T0[uk].(func(*base.Module, int32, int32) int32)(m, aV, uj)
	a = m.M
	je = Q0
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
	Q1 = m.Env.PyObject_GetAttr(m, aV, uj)
	a = m.M
	je = Q1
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
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uo = m.Env.PySequence_Contains(m, Q2, ay)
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
	Q3 = m.G10
	uv = *(*int32)(unsafe.Add(a, uint32(Q3)))
	if 1073741823 < uv {
		goto hf
	}
	Q4 = m.G10
	*(*int32)(unsafe.Add(a, uint32(Q4))) = uv + 1
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Q5 = m.G10
	aa = Q5
	goto q
he:
	Q6 = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[52])))
	dH = Fn4350(m, Q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dH
	if dH == 0 {
		o = ut
		p = 0
		q = 808
		r = uu
		goto d
	}
	Q8 = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Q8)+uint32(_consts[54])))
	Q9 = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(Q9)+72))
	if ux == 0 {
		goto hg
	}
	Ra = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, dH, uw)
	a = m.M
	az = Ra
hh:
	if az != 0 {
		goto hi
	}
	u = 0
	v = 808
	w = 1
	goto f
hg:
	Rb = m.Env.PyObject_GetAttr(m, dH, uw)
	a = m.M
	az = Rb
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
	Rc = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[52])))
	dI = Fn4350(m, Rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dI
	if dI == 0 {
		o = az
		p = uA
		q = 808
		r = 1
		goto d
	}
	Re = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[173])))
	Rf = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(Rf)+72))
	if uC == 0 {
		goto hj
	}
	Rg = m.T0[uC].(func(*base.Module, int32, int32) int32)(m, dI, uB)
	a = m.M
	bz = Rg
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
	Rh = m.Env.PyObject_GetAttr(m, dI, uB)
	a = m.M
	bz = Rh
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
	Ri = m.G10
	Rj = m.G9
	if uI == 1 {
		goto hm
	}
	dJ = Ri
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
	dJ = Rj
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
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[171])))
	ae = Fn4350(m, Ro)
	a = m.M
	if ae == fu {
		fE = fu
		fF = dK
		goto G
	}
	Rp = m.G9
	if ae == Rp {
		goto cO
	}
	Rq = m.G10
	if ae == Rq {
		goto cO
	}
	Rr = m.G5
	if ae != Rr {
		goto ho
	}
cO:
	Rs = m.G9
	uS = base.B2i32(ae == Rs)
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
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[162])))
	uV = Fn4350(m, Ru)
	a = m.M
	if uV == 0 {
		fE = fu
		fF = dK
		goto G
	}
	cj = uV
hr:
	uX = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[40])))
	Ry = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[174])))
	Rz = m.Env.PyDict_SetItem(m, Rx, Ry, cj)
	a = m.M
	if 0 <= Rz {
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
	Rv = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[159])))
	uW = Fn4350(m, Rw)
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
	RA = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[175])))
	RC = m.G5
	RD = m.Env.PyDict_SetItem(m, af, RB, RC)
	a = m.M
	if RD < 0 {
		goto I
	}
	RE = m.G1
	RF = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[176])))
	RG = m.G5
	RH = m.Env.PyDict_SetItem(m, af, RF, RG)
	a = m.M
	if RH < 0 {
		goto I
	}
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[177])))
	RK = m.G10
	RL = m.Env.PyDict_SetItem(m, af, RJ, RK)
	a = m.M
	if RL < 0 {
		goto I
	}
	dL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[94])))
	u0 = 0
	RN = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[111])))
	RO = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[40])))
	RP = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[178])))
	aA = Fn4358(m, dL+739792, RM, u0, RN, RO, RP)
	a = m.M
	if aA == u0 {
		goto I
	}
	RQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	RR = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[179])))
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
	RS = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[40])))
	RT = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[94])))
	RU = m.Env.PyDict_SetItem(m, RS, RT, aA)
	a = m.M
	if u2 <= RU {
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
	RV = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[171])))
	aW = Fn4350(m, RW)
	a = m.M
	if aW == jl {
		fE = jl
		fF = jk
		goto G
	}
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[94])))
	aX = Fn4350(m, RY)
	a = m.M
	if aX == 0 {
		fG = aW
		fH = jl
		fI = jk
		goto F
	}
	RZ = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[180])))
	R0 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	u7 = *(*int32)(unsafe.Add(a, uint32(R0)+76))
	if u7 == 0 {
		goto hv
	}
	R1 = m.T0[u7].(func(*base.Module, int32, int32, int32) int32)(m, aX, u6, aW)
	a = m.M
	u8 = R1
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
	R2 = m.Env.PyObject_SetAttr(m, aX, u6, aW)
	a = m.M
	u8 = R2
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
	R3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[181])))
	vf = 0
	R4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[111])))
	R5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	R6 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[182])))
	bA = Fn4358(m, dN+739808, R3, vf, R4, R5, R6)
	a = m.M
	if bA == vf {
		V = ve
		goto l
	}
	R7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	vg = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[40])))
	R9 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[181])))
	Sa = m.Env.PyDict_SetItem(m, R8, R9, bA)
	a = m.M
	if !(0 <= Sa) {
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
	Sb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	vj = 0
	Sc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[111])))
	Sd = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[40])))
	Se = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[183])))
	ab = Fn4358(m, dO+739824, Sb, vj, Sc, Sd, Se)
	a = m.M
	if ab == vj {
		V = jm
		goto l
	}
	Sf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	jn = 0
	Sg = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[130])))
	vk = m.Env.PyObject_CallObject(m, Sh, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = vk
	if vk == jn {
		goto cV
	}
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[148])))
	vl = Fn4350(m, Sj)
	a = m.M
	if vl == 0 {
		goto cV
	}
	Sk = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	*(*int32)(unsafe.Add(a, uint32(Sk)+8)) = vl
	Sl = m.G2
	*(*int32)(unsafe.Add(a, uint32(ab)+72)) = Sl + 2298
	vm = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[40])))
	Sn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[93])))
	So = m.Env.PyDict_SetItem(m, Sm, Sn, ab)
	a = m.M
	if 0 <= So {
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
	Sp = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[184])))
	vq = 0
	Sq = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[111])))
	Sr = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[40])))
	Ss = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[185])))
	bB = Fn4358(m, dP+739840, Sp, vq, Sq, Sr, Ss)
	a = m.M
	if bB == vq {
		V = vp
		goto l
	}
	St = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	vr = m.G1
	Su = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[40])))
	Sv = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[184])))
	Sw = m.Env.PyDict_SetItem(m, Su, Sv, bB)
	a = m.M
	if !(0 <= Sw) {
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
	Sx = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[186])))
	vv = 0
	Sy = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[111])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[40])))
	SA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[187])))
	bC = Fn4358(m, dQ+739856, Sx, vv, Sy, Sz, SA)
	a = m.M
	if bC == vv {
		V = vu
		goto l
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	vw = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[40])))
	SD = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[186])))
	SE = m.Env.PyDict_SetItem(m, SC, SD, bC)
	a = m.M
	if !(0 <= SE) {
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
	SF = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[188])))
	vA = 0
	SG = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[111])))
	SH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[40])))
	SI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[189])))
	bD = Fn4358(m, dR+739872, SF, vA, SG, SH, SI)
	a = m.M
	if bD == vA {
		V = vz
		goto l
	}
	SJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	vB = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[40])))
	SL = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[188])))
	SM = m.Env.PyDict_SetItem(m, SK, SL, bD)
	a = m.M
	if !(0 <= SM) {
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
	SN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[190])))
	vF = 0
	SO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[111])))
	SP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[40])))
	SQ = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[191])))
	bE = Fn4358(m, dS+739888, SN, vF, SO, SP, SQ)
	a = m.M
	if bE == vF {
		V = vE
		goto l
	}
	SR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	vG = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[40])))
	ST = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[190])))
	SU = m.Env.PyDict_SetItem(m, SS, ST, bE)
	a = m.M
	if !(0 <= SU) {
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
	SV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[192])))
	vK = 0
	SW = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[111])))
	SX = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[40])))
	SY = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[193])))
	aY = Fn4358(m, dT+739904, SV, vK, SW, SX, SY)
	a = m.M
	if aY == vK {
		V = vJ
		goto l
	}
	SZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	S0 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(aY)+64)) = jo
	vL = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < vL {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = vL + 1
hz:
	vM = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[40])))
	S2 = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[192])))
	S3 = m.Env.PyDict_SetItem(m, S1, S2, aY)
	a = m.M
	if !(0 <= S3) {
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
	S4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[195])))
	vQ = 0
	S5 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[111])))
	S6 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[40])))
	S7 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[196])))
	aZ = Fn4358(m, dU+739920, S4, vQ, S5, S6, S7)
	a = m.M
	if aZ == vQ {
		V = vP
		goto l
	}
	S8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	S9 = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = jp
	vR = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < vR {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = vR + 1
hA:
	vS = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[40])))
	Tb = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[195])))
	Tc = m.Env.PyDict_SetItem(m, Ta, Tb, aZ)
	a = m.M
	if !(0 <= Tc) {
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
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[192])))
	a0 = Fn4350(m, Te)
	a = m.M
	if a0 == 0 {
		fD = vV
		goto H
	}
	Tf = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[198])))
	Tg = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	vX = *(*int32)(unsafe.Add(a, uint32(Tg)+76))
	if vX == 0 {
		goto hB
	}
	Th = m.G9
	Ti = m.T0[vX].(func(*base.Module, int32, int32, int32) int32)(m, a0, vW, Th)
	a = m.M
	vY = Ti
hC:
	if 0 <= vY {
		goto hD
	}
	y = 0
	z = a0
	A = vV
	goto g
hB:
	Tj = m.G9
	Tk = m.Env.PyObject_SetAttr(m, a0, vW, Tj)
	a = m.M
	vY = Tk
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
	Tl = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[195])))
	a1 = Fn4350(m, Tm)
	a = m.M
	if a1 == 0 {
		fD = v1
		goto H
	}
	Tn = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[198])))
	To = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(To)+76))
	if v3 == 0 {
		goto hE
	}
	Tp = m.G9
	Tq = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, a1, v2, Tp)
	a = m.M
	v4 = Tq
hF:
	if 0 <= v4 {
		goto hG
	}
	y = 0
	z = a1
	A = v1
	goto g
hE:
	Tr = m.G9
	Ts = m.Env.PyObject_SetAttr(m, a1, v2, Tr)
	a = m.M
	v4 = Ts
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
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[192])))
	bF = Fn4350(m, Tu)
	a = m.M
	if bF == 0 {
		y = 0
		z = ac
		A = jq
		goto g
	}
	Tv = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Tw
	v7 = 1
	ck = Fn4353(m, b+64, v7)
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
	Tx = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ty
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
	Tz = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(Tz)+uint32(_consts[201])))
	TB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TC = m.Env.PyDict_SetItem(m, ac, TA, TB)
	a = m.M
	if !(wd <= TC) {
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
	TD = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[40])))
	TE = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[202])))
	TF = m.Env.PyDict_SetItem(m, TD, TE, ac)
	a = m.M
	if !(js <= TF) {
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
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[59])))
	ag = Fn4350(m, TH)
	a = m.M
	if ag == aB {
		G = aB
		H = wj
		I = j
		goto j
	}
	TI = m.G9
	if ag == TI {
		goto c9
	}
	TJ = m.G10
	if ag == TJ {
		goto c9
	}
	TK = m.G5
	if ag != TK {
		goto hI
	}
c9:
	TL = m.G9
	wm = base.B2i32(ag == TL)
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
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[192])))
	bG = Fn4350(m, TN)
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
	T7 = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[61])))
	ah = Fn4350(m, T8)
	a = m.M
	if ah == 0 {
		G = aB
		H = wM
		I = j
		goto j
	}
	T9 = m.G9
	if ah == T9 {
		goto db
	}
	Ua = m.G10
	if ah == Ua {
		goto db
	}
	Ub = m.G5
	if ah != Ub {
		goto hL
	}
db:
	Uc = m.G9
	wP = base.B2i32(ah == Uc)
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
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[192])))
	bK = Fn4350(m, Ue)
	a = m.M
	if bK != 0 {
		goto hN
	}
	u = aB
	v = 1150
	w = j
	goto f
hK:
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = TP
	wp = 1
	jt = Fn4353(m, b+64, wp)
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
	TQ = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TR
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
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[202])))
	jv = Fn4350(m, TT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jv
	if jv == 0 {
		kF = wv
		kG = bH
		kH = 1145
		goto am
	}
	TU = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[205])))
	TW = m.Env.PyObject_SetItem(m, jv, TV, bH)
	a = m.M
	if !(0 <= TW) {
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
	TX = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(TX)+uint32(_consts[195])))
	bI = Fn4350(m, TY)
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
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T1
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
	T2 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[202])))
	jz = Fn4350(m, T3)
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
	T4 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[207])))
	T6 = m.Env.PyObject_SetItem(m, jz, T5, bJ)
	a = m.M
	if !(wH <= T6) {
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
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[63])))
	ai = Fn4350(m, Up)
	a = m.M
	if ai == 0 {
		G = aB
		H = w3
		I = j
		goto j
	}
	Uq = m.G9
	if ai == Uq {
		goto dk
	}
	Ur = m.G10
	if ai == Ur {
		goto dk
	}
	Us = m.G5
	if ai != Us {
		goto hO
	}
dk:
	Ut = m.G9
	w6 = base.B2i32(ai == Ut)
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
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[192])))
	bM = Fn4350(m, Uv)
	a = m.M
	if bM != 0 {
		goto hQ
	}
	u = aB
	v = 1154
	w = j
	goto f
hN:
	Uf = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ug
	wS = 1
	jB = Fn4353(m, b+64, wS)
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
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ui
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
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[202])))
	jD = Fn4350(m, Uk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jD
	if jD == 0 {
		kF = wY
		kG = bL
		kH = 1150
		goto am
	}
	Ul = m.G1
	Um = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[210])))
	Un = m.Env.PyObject_SetItem(m, jD, Um, bL)
	a = m.M
	if !(0 <= Un) {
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
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[66])))
	aj = Fn4350(m, UG)
	a = m.M
	if aj == 0 {
		G = aB
		H = xk
		I = j
		goto j
	}
	UH = m.G9
	if aj == UH {
		goto dp
	}
	UI = m.G10
	if aj == UI {
		goto dp
	}
	UJ = m.G5
	if aj != UJ {
		goto hR
	}
dp:
	UK = m.G9
	xn = base.B2i32(aj == UK)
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
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[192])))
	bO = Fn4350(m, UM)
	a = m.M
	if bO != 0 {
		goto hT
	}
	u = aB
	v = 1158
	w = j
	goto f
hQ:
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ux
	w9 = 1
	jF = Fn4353(m, b+64, w9)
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
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uz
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
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[202])))
	jH = Fn4350(m, UB)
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
	UC = m.G1
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[213])))
	UE = m.Env.PyObject_SetItem(m, jH, UD, bN)
	a = m.M
	if !(xf <= UE) {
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
	UW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[98])))
	xD = 0
	UX = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[111])))
	UY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[40])))
	UZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[214])))
	bQ = Fn4358(m, dV+739936, UW, xD, UX, UY, UZ)
	a = m.M
	if bQ == xD {
		h = xC
		i = j
		goto b
	}
	U0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	xE = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[40])))
	U2 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[98])))
	U3 = m.Env.PyDict_SetItem(m, U1, U2, bQ)
	a = m.M
	if 0 <= U3 {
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
	UN = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UO
	xq = 1
	jJ = Fn4353(m, b+64, xq)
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
	UP = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UQ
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
	UR = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[202])))
	jL = Fn4350(m, US)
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
	UT = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[217])))
	UV = m.Env.PyObject_SetItem(m, jL, UU, bP)
	a = m.M
	if !(xx <= UV) {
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
	U4 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[99])))
	xJ = 0
	U5 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[111])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	U7 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[218])))
	a2 = Fn4358(m, dW+739952, U4, xJ, U5, U6, U7)
	a = m.M
	if a2 == xJ {
		h = xI
		i = j
		goto b
	}
	U8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	U9 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(U9)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = jN
	xK = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < xK {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = xK + 1
hV:
	xL = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[40])))
	Vb = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[99])))
	Vc = m.Env.PyDict_SetItem(m, Va, Vb, a2)
	a = m.M
	if !(0 <= Vc) {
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
	Vd = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[100])))
	xQ = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[111])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[40])))
	Vg = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[220])))
	bR = Fn4358(m, dX+739968, Vd, xQ, Ve, Vf, Vg)
	a = m.M
	if bR == xQ {
		h = xP
		i = j
		goto b
	}
	Vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	xR = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[40])))
	Vj = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[100])))
	Vk = m.Env.PyDict_SetItem(m, Vi, Vj, bR)
	a = m.M
	if !(0 <= Vk) {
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
	Vl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[97])))
	xW = 0
	Vm = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[111])))
	Vn = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[40])))
	Vo = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[221])))
	a3 = Fn4358(m, dY+739984, Vl, xW, Vm, Vn, Vo)
	a = m.M
	if a3 == xW {
		h = xV
		i = j
		goto b
	}
	Vp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Vq = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(a3)+64)) = jO
	xX = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < xX {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = xX + 1
hW:
	xY = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[40])))
	Vs = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[97])))
	Vt = m.Env.PyDict_SetItem(m, Vr, Vs, a3)
	a = m.M
	if !(0 <= Vt) {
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
	Vu = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[101])))
	x3 = 0
	Vv = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[111])))
	Vw = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[40])))
	Vx = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[223])))
	bS = Fn4358(m, dZ+740000, Vu, x3, Vv, Vw, Vx)
	a = m.M
	if bS == x3 {
		h = x2
		i = j
		goto b
	}
	Vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	x4 = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[40])))
	VA = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[101])))
	VB = m.Env.PyDict_SetItem(m, Vz, VA, bS)
	a = m.M
	if !(0 <= VB) {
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
	VC = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[224])))
	x9 = 0
	VD = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[111])))
	VE = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[40])))
	VF = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[225])))
	bT = Fn4358(m, d0+740016, VC, x9, VD, VE, VF)
	a = m.M
	if bT == x9 {
		h = x8
		i = j
		goto b
	}
	VG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	ya = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[40])))
	VI = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[224])))
	VJ = m.Env.PyDict_SetItem(m, VH, VI, bT)
	a = m.M
	if !(0 <= VJ) {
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
	VK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[102])))
	yf = 0
	VL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[111])))
	VM = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[40])))
	VN = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[226])))
	a4 = Fn4358(m, d1+740032, VK, yf, VL, VM, VN)
	a = m.M
	if a4 == yf {
		h = ye
		i = j
		goto b
	}
	VO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	VP = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(a4)+64)) = jP
	yg = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yg {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = yg + 1
hX:
	yh = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[40])))
	VR = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[102])))
	VS = m.Env.PyDict_SetItem(m, VQ, VR, a4)
	a = m.M
	if !(0 <= VS) {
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
	VT = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[103])))
	ym = 0
	VU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[111])))
	VV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[40])))
	VW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[227])))
	bU = Fn4358(m, d2+740048, VT, ym, VU, VV, VW)
	a = m.M
	if bU == ym {
		h = yl
		i = j
		goto b
	}
	VX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	yn = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[40])))
	VZ = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[103])))
	V0 = m.Env.PyDict_SetItem(m, VY, VZ, bU)
	a = m.M
	if !(0 <= V0) {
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
	V1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[228])))
	ys = 0
	V2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[111])))
	V3 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[40])))
	V4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[229])))
	bV = Fn4358(m, d3+740064, V1, ys, V2, V3, V4)
	a = m.M
	if bV == ys {
		h = yr
		i = j
		goto b
	}
	V5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	yt = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[40])))
	V7 = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[228])))
	V8 = m.Env.PyDict_SetItem(m, V6, V7, bV)
	a = m.M
	if !(0 <= V8) {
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
	V9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[230])))
	yy = 0
	Wa = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[111])))
	Wb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[40])))
	Wc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[231])))
	bW = Fn4358(m, d4+740080, V9, yy, Wa, Wb, Wc)
	a = m.M
	if bW == yy {
		h = yx
		i = j
		goto b
	}
	Wd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	yz = m.G1
	We = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[40])))
	Wf = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[230])))
	Wg = m.Env.PyDict_SetItem(m, We, Wf, bW)
	a = m.M
	if !(0 <= Wg) {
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
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[232])))
	Wj = m.G5
	Wk = m.Env.PyDict_SetItem(m, aC, Wi, Wj)
	a = m.M
	if Wk < 0 {
		kM = aC
		kN = yD
		kO = j
		goto aj
	}
	yE = 0
	d5 = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[233])))
	Wm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[111])))
	Wn = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[40])))
	Wo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[234])))
	jQ = Fn4358(m, d5+740096, Wl, yE, Wm, Wn, Wo)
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
	Wp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jQ)
	a = m.M
	Wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(Wq)+68)) = aC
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
	Wr = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[40])))
	Ws = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[233])))
	Wt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wu = m.Env.PyDict_SetItem(m, Wr, Ws, Wt)
	a = m.M
	if !(yF <= Wu) {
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
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ww
	d7 = 1
	d8 = 1355
	yL = 0
	bX = Fn4353(m, b+64, d7)
	a = m.M
	if bX == yL {
		B = yL
		C = d8
		D = d7
		goto h
	}
	Wx = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[233])))
	cl = Fn4350(m, Wy)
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
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WA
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
	WB = m.G1
	jS = 0
	WC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WD = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[201])))
	WE = m.Env.PyDict_SetItem(m, WC, WD, cn)
	a = m.M
	if WE < jS {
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
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = WG
	d9 = 1
	co = Fn4353(m, b+64, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	if co == 0 {
		goto dM
	}
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[230])))
	bY = Fn4350(m, WI)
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
	WJ = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = WK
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
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WN = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[207])))
	WO = m.Env.PyDict_SetItem(m, WM, WN, cq)
	a = m.M
	if !(0 <= WO) {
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
	WP = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[40])))
	WQ = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[237])))
	WR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WS = m.Env.PyDict_SetItem(m, WP, WQ, WR)
	a = m.M
	if !(y4 <= WS) {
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
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[59])))
	a5 = Fn4350(m, WU)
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
	WV = m.G9
	if a5 == WV {
		goto dS
	}
	WW = m.G10
	if a5 == WW {
		goto dS
	}
	WX = m.G5
	if a5 != WX {
		goto h3
	}
dS:
	WY = m.G9
	fv = a5
	zc = base.B2i32(a5 != WY)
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
	W0 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W0
	W1 = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W1
	zh = Fn4353(m, b+64, 2)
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
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = WZ
	zc = base.B2i32(zb == 0)
	goto h4
N:
	ec = 1
	zv = 1363
	fw = 0
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[61])))
	ak = Fn4350(m, Xd)
	a = m.M
	if ak == fw {
		B = fw
		C = zv
		D = ec
		goto h
	}
	Xe = m.G9
	if ak == Xe {
		goto dU
	}
	Xf = m.G10
	if ak == Xf {
		goto dU
	}
	Xg = m.G5
	if ak != Xg {
		goto h6
	}
dU:
	Xh = m.G9
	zx = base.B2i32(ak == Xh)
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
	Xi = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Xi
	Xj = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xj
	jW = 1364
	a6 = Fn4353(m, b+64, 2)
	a = m.M
	if a6 == 0 {
		B = fw
		C = jW
		D = ec
		goto h
	}
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[233])))
	b1 = Fn4350(m, Xl)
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
	Xm = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Xn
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
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[233])))
	bZ = Fn4350(m, W3)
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
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W4
	W5 = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W6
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
	W7 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[237])))
	cs = Fn4350(m, W8)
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
	W9 = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[205])))
	Xb = m.Env.PyObject_SetItem(m, cs, Xa, b0)
	a = m.M
	if !(zq <= Xb) {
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
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[63])))
	a7 = Fn4350(m, Xv)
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
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[237])))
	cu = Fn4350(m, Xp)
	a = m.M
	if cu == 0 {
		cD = zK
		cE = zJ
		goto s
	}
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[210])))
	Xs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xt = m.Env.PyObject_SetItem(m, cu, Xr, Xs)
	a = m.M
	if !(0 <= Xt) {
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
	Xw = m.G9
	if a7 == Xw {
		goto d7
	}
	Xx = m.G10
	if a7 == Xx {
		goto d7
	}
	Xy = m.G5
	if a7 != Xy {
		goto ib
	}
d7:
	Xz = m.G9
	fx = a7
	zT = base.B2i32(a7 != Xz)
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
	XB = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XB
	XC = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XC
	zY = Fn4353(m, b+64, 2)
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
	XA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fx = XA
	zT = base.B2i32(zS == 0)
	goto ic
O:
	ef = 1
	Ac = 1371
	fy = 0
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[66])))
	al = Fn4350(m, XO)
	a = m.M
	if al == fy {
		B = fy
		C = Ac
		D = ef
		goto h
	}
	XP = m.G9
	if al == XP {
		goto d9
	}
	XQ = m.G10
	if al == XQ {
		goto d9
	}
	XR = m.G5
	if al != XR {
		goto ie
	}
d9:
	XS = m.G9
	Ae = base.B2i32(al == XS)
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
	XT = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XT
	XU = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XU
	jZ = 1372
	a8 = Fn4353(m, b+64, 2)
	a = m.M
	if a8 == 0 {
		B = fy
		C = jZ
		D = ef
		goto h
	}
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[233])))
	b4 = Fn4350(m, XW)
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
	XX = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(XX)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XY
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
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[233])))
	b2 = Fn4350(m, XE)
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
	XF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XF
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XH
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
	XI = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[237])))
	cw = Fn4350(m, XJ)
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
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[213])))
	XM = m.Env.PyObject_SetItem(m, cw, XL, b3)
	a = m.M
	if !(z7 <= XM) {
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
	X5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[246])))
	X6 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[111])))
	X7 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[40])))
	X8 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[247])))
	j1 = Fn4358(m, eg+740112, X5, Ax, X6, X7, X8)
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
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[237])))
	cy = Fn4350(m, X0)
	a = m.M
	if cy == 0 {
		cD = Ar
		cE = Aq
		goto s
	}
	X1 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[217])))
	X3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X4 = m.Env.PyObject_SetItem(m, cy, X2, X3)
	a = m.M
	if !(0 <= X4) {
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
	X9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j1)
	a = m.M
	Ay = 0
	Az = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[40])))
	Yb = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[246])))
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yd = m.Env.PyDict_SetItem(m, Ya, Yb, Yc)
	a = m.M
	if !(Ay <= Yd) {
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
	Ye = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[232])))
	Yg = m.G5
	Yh = m.Env.PyDict_SetItem(m, j3, Yf, Yg)
	a = m.M
	if Yh < 0 {
		h = j4
		i = a9
		goto b
	}
	eh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[104])))
	AD = 0
	Yj = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[111])))
	Yk = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[40])))
	Yl = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[248])))
	aD = Fn4358(m, eh+740128, Yi, AD, Yj, Yk, Yl)
	a = m.M
	if aD == AD {
		h = j4
		i = a9
		goto b
	}
	Ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Yn = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(Yn)+uint32(_consts[249])))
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
	Yo = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[40])))
	Yp = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[104])))
	Yq = m.Env.PyDict_SetItem(m, Yo, Yp, aD)
	a = m.M
	if !(AI <= Yq) {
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
	Yr = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[52])))
	cA = Fn4350(m, Ys)
	a = m.M
	if cA == cz {
		G = cz
		H = AN
		I = a9
		goto j
	}
	Yt = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[250])))
	AO = m.Env.PyObject_HasAttrWithError(m, cA, Yu)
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
	Yv = m.G1
	Yw = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[110])))
	cB = Fn4350(m, Yw)
	a = m.M
	if cB == 0 {
		G = cz
		H = AR
		I = a9
		goto j
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[251])))
	Yz = Fn4362(m, cB, Yy)
	a = m.M
	if Yz != -1 {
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
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[69])))
	bd = Fn4350(m, Zn)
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
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[56])))
	ba = Fn4350(m, YB)
	a = m.M
	if ba == 0 {
		u = cz
		v = 1434
		w = a9
		goto f
	}
	YC = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[252])))
	YD = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	AV = *(*int32)(unsafe.Add(a, uint32(YD)+72))
	if AV == 0 {
		goto io
	}
	YE = m.T0[AV].(func(*base.Module, int32, int32) int32)(m, ba, AU)
	a = m.M
	j8 = YE
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j8
	if j8 != 0 {
		goto iq
	}
	fB = ba
	fC = 1434
	goto P
io:
	YF = m.Env.PyObject_GetAttr(m, ba, AU)
	a = m.M
	j8 = YF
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
	YG = m.G1
	j9 = 1
	AY = 1434
	YH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YI = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[253])))
	AZ = 0
	cC = Fn4363(m, YH, YI, AZ)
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
	YJ = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[40])))
	YK = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[254])))
	YL = m.Env.PyDict_SetItem(m, YJ, YK, cC)
	a = m.M
	if !(A2 <= YL) {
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
	YM = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[254])))
	bb = Fn4350(m, YN)
	a = m.M
	if bb == 0 {
		u = 0
		v = 1435
		w = j9
		goto f
	}
	YO = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[255])))
	YP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(YP)+72))
	if A8 == 0 {
		goto ir
	}
	YQ = m.T0[A8].(func(*base.Module, int32, int32) int32)(m, bb, A7)
	a = m.M
	kb = YQ
is:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kb
	if kb != 0 {
		goto it
	}
	fB = bb
	fC = 1435
	goto P
ir:
	YR = m.Env.PyObject_GetAttr(m, bb, A7)
	a = m.M
	kb = YR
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
	YS = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	Be = *(*int32)(unsafe.Add(a, uint32(YS)+76))
	if Be == 0 {
		goto iu
	}
	YT = m.T0[Be].(func(*base.Module, int32, int32, int32) int32)(m, kc, Bd, Bc)
	a = m.M
	Bf = YT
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
	YU = m.Env.PyObject_SetAttr(m, kc, Bd, Bc)
	a = m.M
	Bf = YU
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
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[254])))
	ei = Fn4350(m, YW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	if ei == 0 {
		s = Bj
		t = 1436
		goto e
	}
	YX = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[258])))
	YY = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	Bl = *(*int32)(unsafe.Add(a, uint32(YY)+72))
	if Bl == 0 {
		goto ix
	}
	YZ = m.T0[Bl].(func(*base.Module, int32, int32) int32)(m, ei, Bk)
	a = m.M
	aE = YZ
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
	Y1 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	Bt = *(*int32)(unsafe.Add(a, uint32(Y1)+76))
	if Bt == Bp {
		goto iz
	}
	Y2 = m.T0[Bt].(func(*base.Module, int32, int32, int32) int32)(m, aE, Bs, Br)
	a = m.M
	Bu = Y2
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
	Y0 = m.Env.PyObject_GetAttr(m, ei, Bk)
	a = m.M
	aE = Y0
	goto iy
iz:
	Y3 = m.Env.PyObject_SetAttr(m, aE, Bs, Br)
	a = m.M
	Bu = Y3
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
	Y4 = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(Y4)+uint32(_consts[254])))
	bc = Fn4350(m, Y5)
	a = m.M
	if bc == 0 {
		u = 0
		v = 1437
		w = ke
		goto f
	}
	Y6 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[260])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Bz = *(*int32)(unsafe.Add(a, uint32(Y7)+72))
	if Bz == 0 {
		goto iC
	}
	Y8 = m.T0[Bz].(func(*base.Module, int32, int32) int32)(m, bc, By)
	a = m.M
	kg = Y8
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kg
	if kg != 0 {
		goto iE
	}
	fB = bc
	fC = 1437
	goto P
iC:
	Y9 = m.Env.PyObject_GetAttr(m, bc, By)
	a = m.M
	kg = Y9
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
	Za = *(*int32)(unsafe.Add(a, uint32(kh)+4))
	BF = *(*int32)(unsafe.Add(a, uint32(Za)+76))
	if BF == 0 {
		goto iF
	}
	Zb = m.T0[BF].(func(*base.Module, int32, int32, int32) int32)(m, kh, BE, BD)
	a = m.M
	BG = Zb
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
	Zc = m.Env.PyObject_SetAttr(m, kh, BE, BD)
	a = m.M
	BG = Zc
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
	Zd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[251])))
	Ze = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[111])))
	Zf = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[40])))
	Zg = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[262])))
	kk = Fn4358(m, ej+740144, Zd, kj, Ze, Zf, Zg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kk
	if kk == 0 {
		s = kj
		t = 1439
		goto e
	}
	Zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kk)
	a = m.M
	BK = 0
	BL = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[40])))
	Zj = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[251])))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zl = m.Env.PyDict_SetItem(m, Zi, Zj, Zk)
	a = m.M
	if !(BK <= Zl) {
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
	Zo = m.G9
	if bd == Zo {
		goto eA
	}
	Zp = m.G10
	if bd == Zp {
		goto eA
	}
	Zq = m.G5
	if bd != Zq {
		goto iI
	}
eA:
	Zr = m.G9
	fz = bd
	BR = base.B2i32(bd != Zr)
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
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[110])))
	km = Fn4350(m, Zu)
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
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fz = Zs
	BR = base.B2i32(BQ == 0)
	goto iJ
iK:
	Zv = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[251])))
	Zx = Fn4362(m, km, Zw)
	a = m.M
	if Zx == -1 {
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
	Zy = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(Zy)+uint32(_consts[56])))
	ek = Fn4350(m, Zz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ek
	if ek == 0 {
		s = BX
		t = 1454
		goto e
	}
	ZA = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[252])))
	ZB = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(ZB)+72))
	if BZ == 0 {
		goto iL
	}
	ZC = m.T0[BZ].(func(*base.Module, int32, int32) int32)(m, ek, BY)
	a = m.M
	b5 = ZC
iM:
	if b5 != 0 {
		goto iN
	}
	u = 0
	v = 1454
	w = 1
	goto f
iL:
	ZD = m.Env.PyObject_GetAttr(m, ek, BY)
	a = m.M
	b5 = ZD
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
	ZE = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[253])))
	B2 = Fn4363(m, b5, ZF, kp)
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
	ZG = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[40])))
	ZH = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[254])))
	ZI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZJ = m.Env.PyDict_SetItem(m, ZG, ZH, ZI)
	a = m.M
	if !(B5 <= ZJ) {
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
	ZK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[251])))
	ZL = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[111])))
	ZM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[40])))
	ZN = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[263])))
	ks = Fn4358(m, el+740160, ZK, kr, ZL, ZM, ZN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		s = kr
		t = 1456
		goto e
	}
	ZO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	B9 = 0
	Ca = m.G1
	ZP = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[40])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[251])))
	ZR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZS = m.Env.PyDict_SetItem(m, ZP, ZQ, ZR)
	a = m.M
	if !(B9 <= ZS) {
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
	ZT = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[176])))
	ZV = m.G5
	ZW = m.Env.PyDict_SetItem(m, ku, ZU, ZV)
	a = m.M
	if ZW < 0 {
		h = fA
		i = U
		goto b
	}
	ZX = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[139])))
	Z0 = m.G9
	Z1 = m.Env.PyDict_SetItem(m, ZY, ZZ, Z0)
	a = m.M
	if Z1 < 0 {
		h = fA
		i = U
		goto b
	}
	em = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[106])))
	Ce = 0
	Z3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[111])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[40])))
	Z5 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[264])))
	aF = Fn4358(m, em+740176, Z2, Ce, Z3, Z4, Z5)
	a = m.M
	if aF == Ce {
		h = fA
		i = U
		goto b
	}
	Z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Z7 = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[249])))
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
	Z8 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[40])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[106])))
	aaa = m.Env.PyDict_SetItem(m, Z8, Z9, aF)
	a = m.M
	if !(Cj <= aaa) {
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
	aab = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[108])))
	Cp = 0
	aac = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[111])))
	aad = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[40])))
	aae = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[265])))
	be = Fn4358(m, en+740192, aab, Cp, aac, aad, aae)
	a = m.M
	if be == Cp {
		h = Co
		i = U
		goto b
	}
	aaf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	aag = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aag)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = ky
	Cq = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < Cq {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(ky))) = Cq + 1
iP:
	Cr = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[40])))
	aai = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[108])))
	aaj = m.Env.PyDict_SetItem(m, aah, aai, be)
	a = m.M
	if !(0 <= aaj) {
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
	aak = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[267])))
	Cw = 0
	aal = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[111])))
	aam = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[40])))
	aan = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[268])))
	b6 = Fn4358(m, eo+740208, aak, Cw, aal, aam, aan)
	a = m.M
	if b6 == Cw {
		h = Cv
		i = U
		goto b
	}
	aao = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	Cx = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[40])))
	aaq = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[267])))
	aar = m.Env.PyDict_SetItem(m, aap, aaq, b6)
	a = m.M
	if !(0 <= aar) {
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
	aas = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[269])))
	CC = 0
	aat = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[111])))
	aau = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[40])))
	aav = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[270])))
	b7 = Fn4358(m, ep+740224, aas, CC, aat, aau, aav)
	a = m.M
	if b7 == CC {
		h = CB
		i = U
		goto b
	}
	aaw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	CD = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[40])))
	aay = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[269])))
	aaz = m.Env.PyDict_SetItem(m, aax, aay, b7)
	a = m.M
	if !(0 <= aaz) {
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
	aaA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[107])))
	CI = 0
	aaB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[111])))
	aaC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[40])))
	aaD = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[271])))
	N = Fn4358(m, eq+740240, aaA, CI, aaB, aaC, aaD)
	a = m.M
	if N == CI {
		h = CH
		i = U
		goto b
	}
	aaE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aaF = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[130])))
	CJ = 0
	CK = m.Env.PyObject_CallObject(m, aaG, CJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = CK
	if CK == CJ {
		kM = N
		kN = CH
		kO = U
		goto aj
	}
	aaH = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[52])))
	er = Fn4350(m, aaI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = er
	if er == 0 {
		fB = N
		fC = 1571
		goto P
	}
	aaJ = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aaJ)+uint32(_consts[272])))
	aaK = *(*int32)(unsafe.Add(a, uint32(er)+4))
	CM = *(*int32)(unsafe.Add(a, uint32(aaK)+72))
	if CM == 0 {
		goto iQ
	}
	aaL = m.T0[CM].(func(*base.Module, int32, int32) int32)(m, er, CL)
	a = m.M
	bf = aaL
iR:
	if bf != 0 {
		goto iS
	}
	fJ = N
	fK = 1571
	fL = 1
	goto E
iQ:
	aaM = m.Env.PyObject_GetAttr(m, er, CL)
	a = m.M
	bf = aaM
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
	aaN = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[52])))
	es = Fn4350(m, aaO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = es
	if es == kA {
		Dh = kA
		goto eL
	}
	aaP = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[273])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(es)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(aaQ)+72))
	if CQ == 0 {
		goto iT
	}
	aaR = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, es, CP)
	a = m.M
	b8 = aaR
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
	aaS = m.Env.PyObject_GetAttr(m, es, CP)
	a = m.M
	b8 = aaS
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
	aaZ = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[274])))
	C4 = 0
	aa0 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[111])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[40])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[275])))
	b9 = Fn4358(m, et+740256, aaZ, C4, aa0, aa1, aa2)
	a = m.M
	if b9 == C4 {
		h = C3
		i = kE
		goto b
	}
	aa3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	C5 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[40])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[274])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, b9)
	a = m.M
	if 0 <= aa6 {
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
	CT = Fn4364(m, bf, b8, kC)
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
	aaT = *(*int32)(unsafe.Add(a, uint32(N)+56))
	aaU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(aaT)+8)) = aaU
	aaV = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = aaV + 2299
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	kE = 1
	CY = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[40])))
	aaX = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[107])))
	aaY = m.Env.PyDict_SetItem(m, aaW, aaX, N)
	a = m.M
	if kD <= aaY {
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
	aa7 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[276])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[277])))
	aa9 = m.Env.PyDict_SetItem(m, ca, aa7, aa8)
	a = m.M
	if aa9 < C9 {
		Df = C9
		goto eR
	}
	Db = 0
	Dc = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[40])))
	abb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[278])))
	abc = m.Env.PyDict_SetItem(m, aba, abb, ca)
	a = m.M
	if abc < Db {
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
	abk = m.Env.PyErr_Occurred(m)
	a = m.M
	if abk != 0 {
		goto o
	}
	abl = m.G1
	abm = m.G3
	abn = *(*int32)(unsafe.Add(a, uint32(abm)))
	m.Env.PyErr_SetString(m, abn, abl+43702)
	a = m.M
	goto o
eX:
	D9 = 0
	goto eY
}
