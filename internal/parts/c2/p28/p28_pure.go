//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p27"
	"unsafe"
)

func Fn1024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn895(m, d, b+12, -2147483647)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+52517, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, rp, b, fT, rq, eg, rr, b4, fU, fV, rs, rt, ru, fW, eh, at int32
	var rv, rw, cU, cV, fX, fY, fZ, f0, b5, bF, f1, f2, f3, d, f4, f5 int32
	var ei, f6, f7, ej, R, rx, f8, ry, f9, rz, rA, S, rB, rC, rD, rE int32
	var ga, gb, gc, gd, ge, gf, gg, b6, rF, ek, aR, rG, gh, el, gi, em int32
	var gj, rH, cW, ab, ac, gk, gl, rI, en, rJ, b7, gm, gn, rK, rL, rM int32
	var eo, au, rN, rO, cX, cY, gp, gq, gr, gs, gt, bG, gu, gv, rP, av int32
	var gw, h, gx, gy, gz, gA, ep, gB, gC, gD, gE, rQ, rR, gF, gG, cZ int32
	var gH, rS, gI, eq, gJ, gK, b8, rT, rU, rV, rW, gL, gM, rX, rY, rZ int32
	var b9, gN, er, gO, ca, gP, B, gQ, gR, es, r0, et, bH, gS, gT, gU int32
	var gV, r1, gW, gX, r2, r3, r4, r5, r6, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, bI, cb, g6, r7, g7, r8, g8, r9, sa, g9, eu, ha, hb, hc, sb int32
	var hd, cc, sc, he, sd, se, hf, hg, hh, hi, c0, hj, hk, hl, c1, hm int32
	var hn, ho, c2, hp, hq, hr, c3, hs, ht, hu, hv, sf, aS, aw, sg, hw int32
	var sh, si, sj, sk, sl, ev, hx, ew, hy, sm, hz, ex, hA, sn, so, c4 int32
	var hB, ad, hC, hD, sp, ey, sq, cd, hE, hF, sr, ss, st, hG, aj, su int32
	var hH, sv, hI, sw, sx, ak, hJ, hK, hL, hM, sy, sz, ce, cf, hN, hO int32
	var ez, eA, hP, hQ, ax, aT, c5, c6, hR, sA, hS, hT, hU, hV, j, hW int32
	var hX, sB, eB, sC, cg, hY, hZ, sD, sE, sF, h0, T, sG, h1, sH, h2 int32
	var sI, sJ, bJ, eC, eD, h3, h4, sK, sL, h5, sM, h6, sN, sO, t, eE int32
	var sP, h7, h8, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, c7, s1 int32
	var c8, eF, h9, ae, s2, ia, s3, ib, ic, id, ie, c9, ig, ih, ii, ij int32
	var ik, ay, s4, s5, ch, ci, il, im, eG, eH, in, io, az, aU, da, db int32
	var ip, s6, iq, ir, is, it, iu, iv, dc, iw, ix, s7, s8, s9, ta, iy int32
	var iz, iA, eI, iB, iC, dd, iD, iE, iF, de, iG, iH, iI, df, iJ, iK int32
	var iL, dg, iM, iN, iO, iP, iQ, iR, iS, iT, dh, di, eJ, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, aV, aW, dj, cj, aX, aY, ck, aZ, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, dk, ja, jb, jc, al, tb, eK, tc, jd, je, eL int32
	var jf, cl, jg, eM, jh, eN, bK, bL, ji, jj, jk, dl, jl, jm, jn, jo int32
	var jp, jq, bM, dm, dn, td, te, do, jr, js, jt, ju, jv, jw, bN, C int32
	var tf, tg, th, ti, jx, jy, jz, tj, jA, tk, jB, tl, tm, U, jC, tn int32
	var to, tp, tq, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, tr, ts int32
	var tt, jO, tu, jP, tv, tw, V, eO, tx, ty, tz, tA, jQ, jR, jS, jT int32
	var jU, jV, tB, tC, eP, e, jW, jX, tD, eQ, tE, cm, jY, jZ, tF, tG int32
	var tH, j0, eR, aA, tI, tJ, dp, dq, j1, j2, j3, j4, cn, bO, j5, j6 int32
	var j7, c, j8, j9, ka, kb, kc, dr, eS, aB, tK, eT, a0, tL, kd, eU int32
	var ke, eV, kf, tM, x, y, a1, kg, tN, tO, aC, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, tP, kr, tQ, ks, tR, ds, kt, ku, aD, eW, kv int32
	var bP, kw, bQ, kx, f, am, ky, tS, eX, tT, co, kz, kA, tU, tV, tW int32
	var eY, tX, a2, kB, tY, aE, kC, tZ, t0, z, kD, kE, kF, kG, kH, kI int32
	var a3, a4, t1, eZ, a5, t2, kJ, e0, kK, e1, kL, t3, a6, a7, a8, kM int32
	var t4, t5, D, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, aF, e2 int32
	var a9, cp, kY, bR, kZ, bS, k0, cq, dt, t6, t7, bT, k1, k2, k3, du int32
	var e3, k4, t8, aG, t9, ua, cr, cs, k5, k6, e4, e5, k7, k8, dv, ba int32
	var ct, dw, cu, k9, la, lb, lc, ub, ld, uc, e6, le, lf, e7, lg, lh int32
	var e8, li, lj, ud, lk, ue, ll, uf, lm, ug, uh, an, ln, ui, lo, uj int32
	var lp, uk, ul, aH, lq, lr, ls, e9, um, lt, un, uo, up, fa, uq, ur int32
	var bb, lu, lv, cv, us, ut, bc, bd, uu, fb, lw, lx, ly, cw, lz, lA int32
	var uv, lB, uw, lC, ux, uy, be, uz, lD, lE, lF, lG, lH, uA, lI, uB int32
	var lJ, uC, uD, lK, lL, lM, lN, dx, uE, uF, ao, lO, uG, uH, bU, cx int32
	var lP, lQ, fc, fd, lR, lS, cy, bf, dy, dz, lT, cz, lU, lV, fe, lW int32
	var lX, lY, uI, lZ, uJ, l7, uK, uL, l8, l9, cA, uM, uN, ap, ff, uO int32
	var uP, uQ, ma, uR, mb, mc, md, me, uS, mf, uT, mg, uU, uV, E, cB int32
	var aI, uW, mh, uX, mi, uY, uZ, af, u0, mj, mk, fg, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, fh, u1, mx, bg, u2, my, u3, u4 int32
	var aJ, dA, u5, u6, u7, mz, u8, mA, mB, mC, u9, va, aK, mD, vb, vc int32
	var dB, dC, mE, mF, mG, mH, fi, cC, mI, mJ, vd, bh, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, cD, m0, m1, m2 int32
	var m3, fj, ve, m4, cE, vf, m5, vg, vh, m6, m7, m8, m9, dD, dE, vi int32
	var vj, aq, vk, na, nb, nc, vl, vm, aL, nd, vn, vo, dF, fk, ne, nf int32
	var ng, nh, ni, fl, bV, nj, vp, bi, nk, bj, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, vq, nv, vr, nw, vs, vt, nx, ny, nz, nA, fm, vu int32
	var vv, i, bk, fn, vw, vx, A, cF, vy, vz, ag, dG, vA, nB, vB, nC int32
	var vC, vD, bl, vE, nD, vF, nE, vG, vH, bm, vI, nF, vJ, nG, vK, vL int32
	var aM, vM, nH, vN, nI, vO, vP, bn, vQ, vR, dH, fo, nJ, nK, nL, nM int32
	var fp, bW, nN, nO, vS, bo, nP, cG, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, dI, bp, bq, br, bs, bt, bu, n4, vT, vU int32
	var cH, cI, n5, n6, fq, fr, n7, n8, cJ, bv, dJ, dK, vV, vW, bw, n9 int32
	var oa, ob, oc, vX, od, vY, oe, vZ, v0, of, og, oh, oi, oj, v1, ok int32
	var v2, ol, v3, v4, v5, v6, om, on, v7, v8, v9, wa, oo, op, oq, or int32
	var fs, wb, wc, cK, os, ot, wd, ou, we, wf, ov, dL, bx, by, bz, u int32
	var v, dM, dN, dO, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH int32
	var oI, oJ, oK, oL, g, wg, wh, wi, wj, oM, wk, oN, ft, oO, fu, fv int32
	var oP, oQ, fw, oR, wl, cL, oS, fx, fy, oT, wm, oU, fz, bX, wn, wo int32
	var wp, dP, fA, oV, fB, oW, wq, oX, fC, oY, wr, oZ, cM, fD, ws, dQ int32
	var o0, o1, o2, wt, wu, dR, o3, o4, o5, o6, o7, o8, fE, o9, k, pa int32
	var wv, ww, wx, wy, pb, pc, pd, wz, wA, wB, dS, pe, wC, fF, wD, cN int32
	var pf, pg, wE, wF, wG, ph, F, wH, pi, wI, pj, wJ, wK, bY, fG, dT int32
	var pk, pl, wL, wM, pm, wN, pn, wO, wP, w, fH, wQ, po, pp, wR, wS int32
	var wT, wU, wV, wW, wX, wY, wZ, w0, w1, dU, w2, dV, fI, pq, ah, w3 int32
	var pr, w4, ps, pt, pu, dW, pv, pw, px, py, pz, aN, w5, w6, cO, cP int32
	var pA, pB, fJ, fK, pC, pD, bA, dX, aO, dY, pE, w7, pF, pG, pH, pI int32
	var pJ, pK, dZ, pL, pM, w8, pN, w9, fL, pO, pP, fM, pQ, pR, fN, pS int32
	var pT, pU, pV, pW, d0, pX, pY, pZ, p0, p1, d1, xa, p2, xb, p3, xc int32
	var xd, d2, d3, p4, bB, bC, d4, bD, cQ, bE, p5, p6, p7, p8, p9, qa int32
	var d5, qb, qc, qd, ar, xe, fO, xf, qe, qf, fP, qg, cR, qh, fQ, qi int32
	var fR, bZ, b0, qj, qk, ql, d6, qm, qn, qo, qp, qq, qr, b1, d7, d8 int32
	var xg, xh, d9, qs, qt, qu, qv, qw, qx, cS, qy, qz, fS, qA, ea, qB int32
	var qC, qD, qE, qF, qG, qH, aP, qI, qJ, b2, b3, qK, eb, qL, qM, qN int32
	var qO, cT, qP, qQ, G, H, I, as, qR, ai, l, n, o, J, p, K int32
	var L, N, O, P, q, r, s, ec, qS, qT, ed, qU, qV, ee, qW, qX int32
	var ef, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, W, aQ, X, Y, Z, aa, rf, rg, rh, ri, rj, rk, rl, rm int32
	var rn, ro int32
	_, _, _, _, _, _, _ = rW, rZ, r4, te, up, wu, xh
	Q = 0
	rp = m.G0
	b = rp - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	fT = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[1])))
	eg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[2])))
	rr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, rq, eg, rr)
	a = m.M
	if b4 == Q {
		goto da
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fU + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	at = b4
dc:
	rv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rw = m.G22
	if rv == rw {
		goto dd
	}
	b5 = at
	bF = 0
	f1 = b + 68
	f2 = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	f3 = 0
	d = Fn3295(m, b5, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if bF == f3 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	f6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f6 {
		goto a9
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f7
	if f7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto df
	}
	ej = ei
ba:
	R = 0
	l = R
	n = R
	o = R
	J = R
	p = ej
	K = R
	L = R
	N = R
	O = R
	P = 593
	q = R
	r = R
	s = R
d:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ec == 0 {
		goto s
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qS {
		goto s
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qT
	if qT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
s:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ed == 0 {
		goto t
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qU {
		goto t
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qV
	if qV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
t:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ee == 0 {
		goto u
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qW {
		goto u
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qX
	if qX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
u:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ef == 0 {
		goto v
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qY {
		goto v
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qZ
	if qZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q0 {
		goto w
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = q1
	if q1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < q2 {
		goto x
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = q3
	if q3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q4 {
		goto y
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = q5
	if q5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q6 {
		goto z
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = q7
	if q7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if r == 0 {
		goto A
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < q8 {
		goto A
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = q9
	if q9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ra {
		goto B
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rb
	if rb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	rc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < rc {
		goto C
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = rd
	if rd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	re = m.G1
	Fn3304(m, re+11911, P, re+2006)
	a = m.M
	W = J
	aQ = 0
	X = K
	Y = L
	Z = N
	aa = O
e:
	if Y == 0 {
		goto D
	}
	rf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rf {
		goto D
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rg
	if rg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	rh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rh {
		goto E
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ri
	if ri != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	rj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rj {
		goto F
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rk
	if rk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	rl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < rl {
		goto G
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = rm
	if rm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if aa == 0 {
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rn {
		goto H
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ro
	if ro != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	m.G0 = b + 176
	return aQ
df:
	rx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[3])))
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if f9 == 0 {
		goto dg
	}
	rz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, l0, f8)
	a = m.M
	S = rz
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	if S == 0 {
		qR = ei
		goto bb
	}
	rB = m.G12
	if S == rB {
		goto bc
	}
	rC = m.G11
	if S == rC {
		goto bc
	}
	rD = m.G5
	if S != rD {
		goto di
	}
bc:
	rE = m.G12
	gc = base.B2i32(S == rE)
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto bd
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	if gc != 0 {
		e = gf
		goto I
	}
	gg = b + 68
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	ek = rF
dk:
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aR == 0 {
		goto dl
	}
	rG = m.G5
	if aR != rG {
		goto dm
	}
dl:
	gh = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if gh != 0 {
		ek = gh
		goto dk
	}
	el = 0
	cW = el
	ab = el
	ac = el
dn:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gk
	gl = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	en = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[4])))
	rJ = *(*int32)(unsafe.Add(a, uint32(en)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rI, en, rJ)
	a = m.M
	if b7 == gk {
		goto do
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gm {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gm + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	au = b7
dq:
	rN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	rO = m.G22
	if rN == rO {
		goto dr
	}
	gt = au
	bG = 0
	gu = b + 64 | 4
	gv = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	rP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	if av == 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gw + 1
dt:
	h = m.Env.PyObject_Vectorcall(m, gt, gu, gv, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if bG == 0 {
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gx {
		goto J
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gy
	if gy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gz {
		goto be
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gA
	if gA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bf:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	if h == gD {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rQ = m.G32
	if gE == rQ {
		goto du
	}
	rR = m.G37
	if gE != rR {
		goto dv
	}
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gF != 2 {
		b8 = gF
		goto bg
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gH {
		gI = gG
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gH + 1
	rS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gI = rS
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	eq = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gJ + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	ca = cZ
bh:
	gP = *(*int32)(unsafe.Add(a, uint32(h)))
	if gP <= 1073741823 {
		goto dy
	}
	bI = ca
	cb = b + 172
k:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = g6
	r7 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[6])))
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(r8)+76))
	if g8 == g6 {
		goto dz
	}
	r9 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, bI)
	a = m.M
	g9 = r9
dA:
	if g9 < 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ha = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bi:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hc
	sb = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[7])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	he = *(*int32)(unsafe.Add(a, uint32(sc)+76))
	if he == hc {
		goto dB
	}
	sd = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, l0, hd, cc)
	a = m.M
	hf = sd
dC:
	if hf < 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto bj
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hh
	if hh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bj:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hi
	Fn3280(m, ab)
	a = m.M
	Fn3280(m, cW)
	a = m.M
	Fn3280(m, ac)
	a = m.M
	C = hi
l:
	tf = m.G12
	if l3 == tf {
		goto bk
	}
	tg = m.G11
	if l3 == tg {
		goto bk
	}
	th = m.G5
	if l3 != th {
		goto dD
	}
bk:
	ti = m.G12
	jz = base.B2i32(l3 == ti)
dE:
	if jz != 0 {
		goto bl
	}
	tj = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[3])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(tk)+72))
	if jB == 0 {
		goto dF
	}
	tl = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, l0, jA)
	a = m.M
	U = tl
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	jC = 615
	if U == 0 {
		qI = jC
		goto bm
	}
	tn = m.G12
	if U == tn {
		goto bn
	}
	to = m.G11
	if U == to {
		goto bn
	}
	tp = m.G5
	if U != tp {
		goto dH
	}
bn:
	tq = m.G12
	jF = base.B2i32(U == tq)
dI:
	jG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jG {
		goto bo
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jH
	if jH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bo:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jI
	if jF != 0 {
		goto bl
	}
	jJ = m.G11
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		jM = jJ
		goto dJ
	}
	jL = m.G11
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	jM = jL
dJ:
	jN = 0
	W = jN
	aQ = jM
	X = jN
	Y = d
	Z = C
	aa = jI
	goto e
da:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto bp
	}
	rs = m.G17
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, fV, rt)
	a = m.M
	if ru != 0 {
		goto dK
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fW
	ej = fW
	goto ba
bp:
	eh = Fn3307(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	if eh != 0 {
		at = eh
		goto dc
	}
	ej = 0
	goto ba
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dd:
	cU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fX {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fX + 1
dL:
	fY = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fY {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fY + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	fZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fZ {
		goto bq
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f0
	if f0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	b5 = cV
	bF = cU
	f1 = b + 64
	f2 = 2
	goto de
dg:
	rA = m.Env.PyObject_GetAttr(m, l0, f8)
	a = m.M
	S = rA
	goto dh
bb:
	ai = 0
	l = ai
	n = ai
	o = ai
	J = ai
	p = qR
	K = ai
	L = d
	N = ai
	O = ai
	P = 595
	q = ai
	r = ai
	s = ai
	goto d
di:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if gb < ga {
		qR = ga
		goto bb
	}
	gc = gb
	goto dj
c:
	as = 0
	l = as
	n = as
	o = as
	J = as
	p = G
	K = as
	L = d
	N = H
	O = as
	P = I
	q = as
	r = as
	s = as
	goto d
K:
	qK = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	eb = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = cW
	if eb == 0 {
		goto L
	}
	qL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qL {
		goto L
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qM
	if qM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
L:
	if ab == 0 {
		goto M
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qN {
		goto M
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qO
	if qO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	cT = 0
	if ac == cT {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qP {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qQ
	if qQ != 0 {
		G = cT
		H = b2
		I = b3
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = cT
	H = b2
	I = b3
	goto c
N:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qJ
	b2 = qJ
	b3 = 603
	goto K
bm:
	G = 0
	H = C
	I = qI
	goto c
I:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[8])))
	tE = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tD, eQ, tE)
	a = m.M
	if cm == jW {
		goto dN
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	aA = cm
dP:
	tI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tJ = m.G22
	if tI == tJ {
		goto dQ
	}
	cn = aA
	bO = 0
	j5 = b + 64 | 4
	j6 = -2147483645
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	j7 = 0
	c = Fn3295(m, cn, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if bO == j7 {
		goto O
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j8 {
		goto O
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = j9
	if j9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kb {
		goto br
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kc
	if kc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto dS
	}
	G = ka
	H = e
	I = 621
	goto c
dm:
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gi {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gi + 1
dT:
	em = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gj {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gj + 1
dU:
	rH = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	cW = aR
	ab = em
	ac = rH
	goto dn
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c0 == 0 {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hj {
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hl
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c1 == hl {
		goto Q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hm {
		goto Q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn
	if hn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
Q:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ho
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c2 == ho {
		goto R
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hp {
		goto R
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hq
	if hq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
R:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hr
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c3 == hr {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hs {
		goto S
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ht
	if ht != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
S:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	sf = m.G14
	if hv == hu {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(sf)))
	if aS == aw {
		goto T
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sg)+84))
	if hw&67108864 == 0 {
		goto dV
	}
	sh = Fn3471(m, aS, aw)
	a = m.M
	c4 = sh
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	if c4 != 0 {
		goto bt
	}
	b2 = 0
	b3 = 603
	goto K
do:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto bu
	}
	rK = m.G17
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, gn, rL)
	a = m.M
	if rM != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a
bu:
	eo = Fn3307(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	if eo == 0 {
		goto a
	}
	au = eo
	goto dq
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dr:
	cX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gp {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gp + 1
dX:
	gq = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gq + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto bv
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bv:
	gt = cY
	bG = cX
	gu = b + 64
	gv = 2
	goto ds
bw:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	bI = g4
	cb = g5
	goto k
dy:
	g1 = gP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g1
	g2 = b + 172
	if g1 != 0 {
		bI = ca
		cb = g2
		goto k
	}
	g3 = h
	g4 = ca
	g5 = g2
	goto bw
dv:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	if B == 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bx
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	r0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	et = *(*int32)(unsafe.Add(a, uint32(r0)+112))
	bH = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	if bH == es {
		gT = es
		goto dZ
	}
	gS = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if gS != 0 {
		goto d0
	}
	gT = 1
dZ:
	gU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gU {
		goto by
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gV
	if gV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	r1 = Fn3425(m)
	a = m.M
	if r1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	gW = m.G1
	if bH != 0 {
		goto d1
	}
	gX = 21106
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	r2 = m.G26
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, gW+41674, b+48)
	a = m.M
	goto a
d3:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	gN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gN {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN + 1
d4:
	er = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	gO = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gO {
		ca = b9
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gO + 1
	ca = b9
	goto bh
bg:
	if b8 < 3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	rT = m.G1
	rU = m.G26
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, rT+104471, b+16)
	a = m.M
	goto a
du:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK == 2 {
		goto d3
	}
	b8 = gK
	goto bg
d5:
	if b8 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	gL = m.G1
	if b8 == 1 {
		goto d6
	}
	gM = 21106
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL + gM
	rX = m.G26
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, gL+41674, b+32)
	a = m.M
	goto a
d6:
	gM = 104795
	goto d7
d0:
	r5 = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	r6 = Fn3415(m, r5, 2)
	a = m.M
	if r6 < 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	if gY <= 1073741823 {
		goto d8
	}
	bI = bH
	cb = b + 164
	goto k
d1:
	gX = 104795
	goto d2
d8:
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gZ
	g0 = b + 164
	if gZ == 0 {
		g3 = B
		g4 = bH
		g5 = g0
		goto bw
	}
	bI = bH
	cb = g0
	goto k
dz:
	sa = m.Env.PyObject_SetAttr(m, l0, g7, bI)
	a = m.M
	g9 = sa
	goto dA
dB:
	se = m.Env.PyObject_SetAttr(m, l0, hd, cc)
	a = m.M
	hf = se
	goto dC
bt:
	hB = m.G1
	Fn3304(m, hB+11911, 603, hB+2006)
	a = m.M
	Fn3436(m, b6, b+172, b+160, b+168)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC + 1
d9:
	hD = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[1])))
	ey = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[9])))
	sq = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sp, ey, sq)
	a = m.M
	if cd == 0 {
		goto ea
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		aj = cd
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hE + 1
	aj = cd
bz:
	su = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[10])))
	sv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hI == 0 {
		goto eb
	}
	sw = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, aj, hH)
	a = m.M
	ak = sw
ec:
	hJ = 610
	if ak != 0 {
		goto ed
	}
	hK = 0
	iX = aj
	iY = hJ
	iZ = hK
	i0 = hK
ee:
	i1 = 0
	aV = iX
	aW = i1
	dj = i1
	cj = iY
	aX = iZ
	aY = i0
U:
	ck = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aW == aZ {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	if aV == 0 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if aY == 0 {
		goto X
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i6 {
		goto X
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i7
	if i7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	if aX == 0 {
		goto Y
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i8 {
		goto Y
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9
	if i9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dk == 0 {
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ja {
		goto Z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jb
	if jb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Z:
	jc = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	al = *(*int32)(unsafe.Add(a, uint32(jc)))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jc))) = tb
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if al == eK {
		goto ef
	}
	tc = m.G5
	if al != tc {
		goto eg
	}
ef:
	if al == 0 {
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aa
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	jh = 0
	eN = eK
	bK = jh
	bL = jh
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn3436(m, ck, b+136, b+132, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	ji = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ji {
		goto bA
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jj
	if jj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	jk = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = eN
	if dl == 0 {
		goto ab
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jl {
		goto ab
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jm
	if jm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ab:
	if bK == 0 {
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jn {
		goto ac
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jo
	if jo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if bL == 0 {
		goto ad
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jp {
		goto ad
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jq
	if jq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dn == 0 {
		goto bB
	}
	td = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	if td == bM {
		goto bB
	}
	te = m.Env.PyException_SetTraceback(m, dn, bM)
	a = m.M
bB:
	do = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	*(*int32)(unsafe.Add(a, uint32(ck)+88)) = dn
	if do == 0 {
		goto ae
	}
	jr = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jr {
		goto ae
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = js
	if js != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ae:
	if dm == 0 {
		goto af
	}
	jt = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jt {
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ju
	if ju != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
af:
	if bM == 0 {
		goto ag
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jv {
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jw
	if jw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ag:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	b2 = dj
	b3 = cj
	goto K
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	goto bt
dV:
	si = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+84))
	if -1 < sj {
		goto m
	}
	if -1 < hw {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if sk&1073741824 == 0 {
		goto m
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if sl&64 == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if ev == 0 {
		goto ei
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if hx < 1 {
		goto N
	}
	ew = ev + 16
	hy = hx
ej:
	sm = *(*int32)(unsafe.Add(a, uint32(ew)))
	if sm == aw {
		goto T
	}
	hz = hy + -1
	if hz == 0 {
		goto N
	}
	ew = ew + 4
	hy = hz
	goto ej
ek:
	so = m.G19
	c4 = base.B2i32(aw == so)
	goto bs
m:
	sn = m.Env.PyErr_GivenExceptionMatches(m, aS, aw)
	a = m.M
	c4 = sn
	goto bs
ei:
	ex = aS
el:
	if ex == 0 {
		goto ek
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if hA == aw {
		goto T
	}
	ex = hA
	goto el
bC:
	iW = 0
	iX = iW
	iY = iU
	iZ = iV
	i0 = iW
	goto ee
bD:
	iU = 610
	iV = 0
	goto bC
ea:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto em
	}
	sr = m.G17
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, hF, ss)
	a = m.M
	if st == 0 {
		goto bD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	hG = Fn3307(m, ey)
	a = m.M
	if hG == 0 {
		goto bD
	}
	aj = hG
	goto bz
eb:
	sx = m.Env.PyObject_GetAttr(m, aj, hH)
	a = m.M
	ak = sx
	goto ec
ed:
	hL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hL {
		goto bE
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hM
	if hM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bE:
	sy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sz = m.G22
	if sy == sz {
		goto en
	}
	ax = 0
	aT = ak
	c5 = -2147483647
	c6 = gg
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	hR = 0
	sA = Fn3295(m, aT, c6, c5, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sA
	if ax == hR {
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hS {
		goto ai
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hT
	if hT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ai:
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto bF
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bF:
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j != 0 {
		goto eo
	}
	iU = hJ
	iV = 0
	goto bC
en:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hO + 1
eq:
	ez = 2
	eA = b + 64
	hP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hP {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hQ
	if hQ != 0 {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ax = cf
	aT = ce
	c5 = ez
	c6 = eA
	goto ah
eo:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hW
	hX = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[1])))
	eB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[11])))
	sC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sB, eB, sC)
	a = m.M
	if cg == hW {
		goto er
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hY {
		T = cg
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hY + 1
	T = cg
bG:
	sG = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[12])))
	sH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if h2 == 0 {
		goto es
	}
	sI = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, j, h1)
	a = m.M
	bJ = sI
et:
	eC = 0
	eD = 611
	if bJ == eC {
		goto bH
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h3 {
		goto bI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h4
	if h4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	sK = m.G5
	if bJ == sK {
		goto eu
	}
	sL = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[12])))
	sM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if h6 == 0 {
		goto ev
	}
	sN = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, j, h5)
	a = m.M
	t = sN
ew:
	if t == 0 {
		goto bH
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sP = m.G25
	if eE != sP {
		goto ex
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if h7 <= 1073741823 {
		goto ey
	}
	ae = t
aj:
	s2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	s3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ib = 2
	ic = s3 + ib
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ie = id<<25>>31 + int32(uint32(id)>>(uint(ib)%32))&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	c9 = Fn3406(m, b+144, 3, ic, ie)
	a = m.M
	if c9 == 0 {
		iT = ae
		goto bJ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		ay = c9
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		ay = c9
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = c9
n:
	s4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s5 = m.G22
	if s4 == s5 {
		goto ez
	}
	az = 0
	aU = T
	da = gg
	db = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ip = 0
	s6 = Fn3295(m, aU, da, db, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s6
	if az == ip {
		goto al
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto al
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	is = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < is {
		goto bK
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = it
	if it != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	iu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iu {
		goto bL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iv
	if iv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dc != 0 {
		goto eA
	}
	dh = eD
	di = 0
am:
	eJ = 0
	aV = eJ
	aW = eJ
	dj = j
	cj = dh
	aX = di
	aY = eJ
	goto U
bM:
	dh = 611
	di = 0
	goto am
er:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto eB
	}
	sD = m.G17
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, hZ, sE)
	a = m.M
	if sF == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	h0 = Fn3307(m, eB)
	a = m.M
	if h0 == 0 {
		goto bM
	}
	T = h0
	goto bG
es:
	sJ = m.Env.PyObject_GetAttr(m, j, h1)
	a = m.M
	bJ = sJ
	goto et
bJ:
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = iT
	aY = 0
	goto U
bH:
	iT = 0
	goto bJ
eu:
	ii = m.G5
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ij {
		ay = ii
		goto n
	}
	ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(ik))) = ij + 1
	ay = ik
	goto n
ev:
	sO = m.Env.PyObject_GetAttr(m, j, h5)
	a = m.M
	t = sO
	goto ew
bN:
	if 1073741823 < eF {
		ae = c8
		goto aj
	}
	h9 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h9
	if h9 != 0 {
		ae = c8
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ae = c8
	goto aj
ex:
	sQ = m.G24
	if eE != sQ {
		goto eC
	}
	sR = m.G24
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+44))
	sT = m.T0[sS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c7 = sT
bO:
	if c7 != 0 {
		goto eD
	}
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = 0
	aY = t
	goto U
ey:
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = h8
	c8 = t
	eF = h8
	goto bN
eC:
	sU = m.G23
	if eE == sU {
		sV = m.G23
		sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
		sX = m.T0[sW].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		c7 = sX
		goto bO
	}
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[14])))
	s0 = m.Env.PyObject_Format(m, t, sZ)
	a = m.M
	c7 = s0
	goto bO
eD:
	s1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c8 = c7
	eF = s1
	goto bN
ez:
	ch = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(T)+12))
	il = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < il {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = il + 1
eE:
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = im + 1
eF:
	eG = 3
	eH = b + 64
	in = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < in {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = io
	if io != 0 {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	az = ci
	aU = ch
	da = eH
	db = eG
	goto ak
eA:
	iw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iw {
		goto bP
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ix
	if ix != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	s7 = m.G12
	if l3 == s7 {
		goto bQ
	}
	s8 = m.G11
	if l3 == s8 {
		goto bQ
	}
	s9 = m.G5
	if l3 != s9 {
		goto eG
	}
bQ:
	ta = m.G12
	iA = base.B2i32(l3 == ta)
eH:
	if iA == 0 {
		goto eI
	}
	eI = 0
	Fn3337(m, j, eI, eI, ad)
	a = m.M
	dh = 613
	di = eI
	goto am
eG:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if iy <= iz {
		iA = iz
		goto eH
	}
	dh = 612
	di = iy
	goto am
eI:
	iB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iB {
		goto bR
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC
	if iC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd == 0 {
		goto an
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iD {
		goto an
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iE
	if iE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
an:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == iF {
		goto ao
	}
	iG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iG {
		goto ao
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = iH
	if iH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ao:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iI
	df = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if df == iI {
		goto ap
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iJ {
		goto ap
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iK
	if iK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ap:
	iL = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cW
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iM
	if dg == iM {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aq:
	if ab == 0 {
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iP {
		goto ar
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iQ
	if iQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	if ac == 0 {
		C = j
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iR {
		C = j
		goto l
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iS
	if iS != 0 {
		C = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = j
	goto l
eg:
	eL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jf {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jf + 1
eJ:
	cl = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if cl != 0 {
		goto eK
	}
	eM = 0
bS:
	eN = al
	bK = eL
	bL = eM
	goto eh
eK:
	jg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jg {
		eM = cl
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg + 1
	eM = cl
	goto bS
dD:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if jx <= jy {
		jz = jy
		goto dE
	}
	G = jx
	H = C
	I = 615
	goto c
bl:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[15])))
	if ts == 0 {
		e = C
		goto I
	}
	tt = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[3])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if jP == 0 {
		goto eL
	}
	tv = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l0, jO)
	a = m.M
	V = tv
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	eO = 619
	if V == 0 {
		qI = eO
		goto bm
	}
	tx = m.G12
	if V == tx {
		goto bT
	}
	ty = m.G11
	if V == ty {
		goto bT
	}
	tz = m.G5
	if V != tz {
		goto eN
	}
bT:
	tA = m.G12
	jS = base.B2i32(V == tA)
eO:
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto bU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bU:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jV
	if jS != 0 {
		e = C
		goto I
	}
	tB = m.G52
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	eP = 0
	Fn3337(m, tC, eP, eP, eP)
	a = m.M
	G = jV
	H = C
	I = eO
	goto c
dF:
	tm = m.Env.PyObject_GetAttr(m, l0, jA)
	a = m.M
	U = tm
	goto dG
dH:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jE < jD {
		G = jD
		H = C
		I = jC
		goto c
	}
	jF = jE
	goto dI
eL:
	tw = m.Env.PyObject_GetAttr(m, l0, jO)
	a = m.M
	V = tw
	goto eM
eN:
	jQ = 0
	jR = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if jR < jQ {
		G = jQ
		H = C
		I = eO
		goto c
	}
	jS = jR
	goto eO
dN:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto bV
	}
	tF = m.G17
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, jZ, tG)
	a = m.M
	if tH != 0 {
		goto eP
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j0
	G = j0
	H = e
	I = 621
	goto c
bV:
	eR = Fn3307(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	if eR != 0 {
		aA = eR
		goto dP
	}
	G = 0
	H = e
	I = 621
	goto c
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
dQ:
	dp = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = j1 + 1
eQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j2 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = j2 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	j3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < j3 {
		goto bW
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = j4
	if j4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bW:
	cn = dq
	bO = dp
	j5 = b + 64
	j6 = 4
	goto dR
dS:
	dr = b + 68
	eS = b + 64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	eT = tK
eS:
	a0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if a0 == 0 {
		goto eT
	}
	tL = m.G5
	if a0 != tL {
		goto eU
	}
eT:
	kd = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if kd != 0 {
		eT = kd
		goto eS
	}
	eU = 0
	x = eU
	y = eU
	a1 = eU
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kg + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, tO, b+64, int32(-2147483646), int32(0))
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto bX
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bX:
	if aC == 0 {
		goto eX
	}
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kj
	if y == kj {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto as
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if a1 == 0 {
		goto at
	}
	km = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < km {
		goto at
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kn
	if kn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
at:
	if x == 0 {
		goto au
	}
	ko = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ko {
		goto au
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kp
	if kp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	kq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kq {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kq + 1
eY:
	tP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[17])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if ks == 0 {
		goto eZ
	}
	tR = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, l0, kr)
	a = m.M
	a2 = tR
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	kB = 0
	if a2 == kB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	tY = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		goto bY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kC {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = kC + 1
e1:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[19])))
	z = m.Env.PyObject_VectorcallMethod(m, t0, b+64, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	kD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kD {
		goto bZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kE
	if kE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kF {
		goto b0
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kG
	if kG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kH {
		goto b1
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kI
	if kI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if z != 0 {
		goto e2
	}
bY:
	a3 = 0
	l = a3
	n = a3
	o = a3
	J = aC
	p = kB
	K = c
	L = d
	N = e
	O = a3
	P = 635
	q = a3
	r = a3
	s = a3
	goto d
eU:
	ke = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ke {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ke + 1
e3:
	eV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kf {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = kf + 1
e4:
	tM = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	x = tM
	y = eV
	a1 = a0
	goto eV
av:
	qA = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = a1
	if ea == 0 {
		goto aw
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qB {
		goto aw
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qC
	if qC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aw:
	if y == 0 {
		goto ax
	}
	qD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qD {
		goto ax
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qE
	if qE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	qF = 0
	if x == qF {
		goto ay
	}
	qG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qG {
		goto ay
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qH
	if qH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	aP = 0
	l = aP
	n = aP
	o = aP
	J = aP
	p = qF
	K = c
	L = d
	N = e
	O = aP
	P = fS
	q = aP
	r = aP
	s = aP
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	fS = qz
	goto av
az:
	if f == g {
		dQ = 1
		goto aA
	}
	wg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+84))
	if -1 < wh {
		goto aB
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if wi&64 == 0 {
		goto aB
	}
	wj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(wj)+84))
	if -1 < oM {
		goto b3
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if wk&64 == 0 {
		goto b3
	}
	oN = 1
	if f == g {
		cL = oN
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ft == 0 {
		goto e5
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if 1 <= oO {
		goto e6
	}
	oS = 0
e7:
	dQ = oS
aA:
	o0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o0 {
		goto b4
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o1
	if o1 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b4:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o2
	if aD == o2 {
		goto b5
	}
	wt = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if wt == am {
		goto b5
	}
	wu = m.Env.PyException_SetTraceback(m, aD, am)
	a = m.M
b5:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = aD
	if dR == 0 {
		goto aC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o3 {
		goto aC
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = o4
	if o4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aC:
	if f == 0 {
		goto aD
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o5 {
		goto aD
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o6
	if o6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	if am == 0 {
		goto aE
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o7 {
		goto aE
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o8
	if o8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	if dQ != 0 {
		goto e8
	}
	fS = 628
	goto av
eZ:
	tX = m.Env.PyObject_GetAttr(m, l0, kr)
	a = m.M
	a2 = tX
	goto e0
eX:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto aF
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kt {
		goto aF
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ku
	if ku != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aF:
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		goto e9
	}
	kv = 0
	f = kv
	am = kv
aG:
	ky = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	eX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[9])))
	tT = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tS, eX, tT)
	a = m.M
	if co == 0 {
		goto fa
	}
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kz {
		g = co
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = kz + 1
	g = co
	goto az
e9:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	kw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kw {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kw + 1
fb:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ == 0 {
		f = bP
		am = 0
		goto aG
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kx {
		f = bP
		am = bQ
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kx + 1
	f = bP
	am = bQ
	goto aG
fa:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto b6
	}
	tU = m.G17
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, kA, tV)
	a = m.M
	if tW != 0 {
		goto fc
	}
	qy = b + 164
	qz = 629
	goto b2
b6:
	eY = Fn3307(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	if eY != 0 {
		g = eY
		goto az
	}
	fS = 629
	goto av
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(a4)+92))
	eZ = t1
fd:
	a5 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if a5 == 0 {
		goto fe
	}
	t2 = m.G5
	if a5 != t2 {
		goto ff
	}
fe:
	kJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if kJ != 0 {
		eZ = kJ
		goto fd
	}
	e0 = 0
	a6 = e0
	a7 = e0
	a8 = e0
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kM {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kM + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, t5, b+64, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b7
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b7:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kP
	if D == kP {
		goto fi
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kQ {
		goto b8
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kR
	if kR != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b8:
	if a6 == 0 {
		goto aH
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kS {
		goto aH
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kT
	if kT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aH:
	if a7 == 0 {
		goto aI
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kU {
		goto aI
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kV
	if kV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aI:
	if a8 == 0 {
		goto aJ
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto aJ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aJ:
	aF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	e2 = 0
	if aF != 0 {
		goto fj
	}
	by = e2
	bz = e2
g:
	Fn3280(m, by)
	a = m.M
	Fn3280(m, bz)
	a = m.M
	u = e2
	v = 645
b:
	dM = u
	dN = v
	dO = 0
aK:
	ow = dM
	ox = dN
	oy = dO
	oz = 0
fk:
	oA = 0
	oB = ow
	oC = ox
	oD = oy
	oE = oz
fl:
	oF = 0
	oG = oA
	oH = oB
	oI = oC
	oJ = oD
	oK = oE
fm:
	oL = 0
	l = oF
	n = oG
	o = oL
	J = D
	p = oH
	K = c
	L = d
	N = e
	O = z
	P = oI
	q = oJ
	r = oK
	s = oL
	goto d
ff:
	kK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = kK + 1
fn:
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kL + 1
fo:
	t3 = m.Env.PyException_GetTraceback(m, a5)
	a = m.M
	a6 = e1
	a7 = a5
	a8 = t3
	goto fg
o:
	Fn3472(m, a4, a6, a7, a8)
	a = m.M
	bx = 0
	l = bx
	n = bx
	o = bx
	J = aC
	p = bx
	K = c
	L = d
	N = e
	O = z
	P = dL
	q = bx
	r = bx
	s = bx
	goto d
fj:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lk
	ue = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[21])))
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if lm == lk {
		goto fp
	}
	ug = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, l0, ll)
	a = m.M
	an = ug
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ln = 0
	if an != 0 {
		goto fr
	}
	by = 0
	bz = ln
	goto g
fi:
	a9 = 0
	Fn3280(m, a9)
	a = m.M
	Fn3280(m, a9)
	a = m.M
	Fn3280(m, a9)
	a = m.M
	Fn3280(m, a9)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	*(*int32)(unsafe.Add(a, uint32(a4)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp != 0 {
		goto fs
	}
	kY = 0
	cq = kY
	dt = kY
aL:
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[22])))
	bT = Fn3294(m, t7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if bT != 0 {
		goto ft
	}
	dL = 639
	goto o
fs:
	bR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	kZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kZ {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kZ + 1
fu:
	bS = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	if bS == 0 {
		cq = bR
		dt = 0
		goto aL
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k0 {
		cq = bR
		dt = bS
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k0 + 1
	cq = bR
	dt = bS
	goto aL
ft:
	k1 = Fn3326(m, cq, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < k2 {
		goto b9
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = k3
	if k3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b9:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	Fn3327(m, a4, cq, cp, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	if k1 == 0 {
		dL = 638
		goto o
	}
	e3 = m.G1
	Fn3304(m, e3+11911, 638, e3+2006)
	a = m.M
	Fn3436(m, a4, b+160, b+164, b+168)
	a = m.M
	k4 = 640
	t8 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[11])))
	aG = Fn3294(m, t8)
	a = m.M
	if aG == 0 {
		dL = k4
		goto o
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ua = m.G22
	if t9 == ua {
		goto fv
	}
	dv = -2147483647
	ba = aG
	ct = 0
	dw = dr
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = Fn3295(m, ba, dw, dv, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	Fn3280(m, ct)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k9 {
		goto ca
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = la
	if la != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ca:
	if cu == 0 {
		dL = k4
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lb {
		goto cb
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lc
	if lc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ub = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < ld {
		goto fw
	}
	uc = m.G11
	*(*int32)(unsafe.Add(a, uint32(uc))) = ld + 1
fw:
	Fn3280(m, 0)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	le = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < le {
		goto cc
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lf
	if lf != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lg = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lg {
		goto cd
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = lh
	if lh != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	li = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < li {
		goto ce
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lj
	if lj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn3472(m, a4, a6, a7, a8)
	a = m.M
	ud = m.G11
	W = aC
	aQ = ud
	X = c
	Y = d
	Z = e
	aa = z
	goto e
fv:
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = k5 + 1
fx:
	k6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k6 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k6 + 1
fy:
	e4 = 2
	e5 = b + 64
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k7 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k8
	if k8 != 0 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dv = e4
	ba = cr
	ct = cs
	dw = e5
	goto aM
fp:
	uh = m.Env.PyObject_GetAttr(m, l0, ll)
	a = m.M
	an = uh
	goto fq
fr:
	ui = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[23])))
	uj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if lp == 0 {
		goto fz
	}
	uk = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, an, lo)
	a = m.M
	aH = uk
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	lq = 0
	if aH == lq {
		by = lq
		bz = ln
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lr {
		goto cf
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ls
	if ls != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cf:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e9
	um = m.G5
	if aH != um {
		goto fB
	}
	lt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lt + 14935
	un = m.G4
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, lt+104551, b)
	a = m.M
	by = 0
	bz = e9
	goto g
fz:
	ul = m.Env.PyObject_GetAttr(m, an, lo)
	a = m.M
	aH = ul
	goto fA
fB:
	fa = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[24])))
	bb = Fn3421(m, aH, fa, ur, b+112, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	if bb == fa {
		by = fa
		bz = e9
		goto g
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lu {
		goto cg
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lv
	if lv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	Fn3280(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	us = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bc = cv
	bd = cv
fC:
	uu = Fn3422(m, bb, ut, b+140, b+160, b+172, us)
	a = m.M
	switch uu + 1 {
	case 0:
		by = bc
		bz = bd
		goto g
	case 1:
		goto fD
	default:
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bc == 0 {
		goto aN
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		goto aN
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ly
	cw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bd == ly {
		goto aO
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lz {
		goto aO
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lA
	if lA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aO:
	uv = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[25])))
	uw = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if lC == 0 {
		goto fE
	}
	ux = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, cw, lB)
	a = m.M
	be = ux
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	if be == 0 {
		goto ch
	}
	uz = m.Env.PyDict_SetItem(m, aF, fb, be)
	a = m.M
	if uz != 0 {
		goto ch
	}
	lD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lD {
		goto ci
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lE
	if lE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bc = fb
	bd = cw
	goto fC
ch:
	by = fb
	bz = cw
	goto g
fD:
	lF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lF {
		goto cj
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lG
	if lG != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cj:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lH
	Fn3280(m, bc)
	a = m.M
	Fn3280(m, bd)
	a = m.M
	uA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[26])))
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(uB)+76))
	if lJ == lH {
		goto fG
	}
	uC = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, lI, aF)
	a = m.M
	lK = uC
fH:
	lL = 0
	if lL <= lK {
		goto fI
	}
	u = lL
	v = 645
	goto b
fE:
	uy = m.Env.PyObject_GetAttr(m, cw, lB)
	a = m.M
	be = uy
	goto fF
fG:
	uD = m.Env.PyObject_SetAttr(m, l0, lI, aF)
	a = m.M
	lK = uD
	goto fH
fI:
	lM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lM {
		goto ck
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lN
	if lN != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[27])))
	ao = Fn3294(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	lO = 647
	if ao == dx {
		u = dx
		v = lO
		goto b
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	uH = m.G22
	if uG == uH {
		goto fJ
	}
	cy = 0
	bf = ao
	dy = -2147483647
	dz = dr
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	lT = 0
	cz = Fn3295(m, bf, dz, dy, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	Fn3280(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cl:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	if cz == fe {
		u = fe
		v = lO
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cm:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lY
	uI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[28])))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(uJ)+76))
	if l7 == lY {
		goto fK
	}
	uK = m.T0[l7].(func(*base.Module, int32, int32, int32) int32)(m, l0, lZ, D)
	a = m.M
	l8 = uK
fL:
	l9 = 0
	if l9 <= l8 {
		goto fM
	}
	u = l9
	v = 649
	goto b
fJ:
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lP {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lP + 1
fN:
	lQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lQ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = lQ + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	fc = 2
	fd = b + 64
	lR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lR {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lS
	if lS != 0 {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	cy = cx
	bf = bU
	dy = fc
	dz = fd
	goto aP
fK:
	uL = m.Env.PyObject_SetAttr(m, l0, lZ, D)
	a = m.M
	l8 = uL
	goto fL
fM:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[29])))
	ap = Fn3294(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	ff = 651
	if ap == 0 {
		dM = 0
		dN = ff
		dO = cA
		goto aK
	}
	uO = m.G5
	uP = m.G11
	uQ = m.G12
	ma = base.B2i32(l5 == uQ) | (base.B2i32(l5 == uP) | base.B2i32(l5 == uO))
	if ma != 1 {
		goto fP
	}
	uR = m.G12
	md = base.B2i32(l5 == uR)
fQ:
	if md == 0 {
		goto fR
	}
	me = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < me {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = me + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l5
	aI = l5
p:
	uW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[30])))
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if mi == 0 {
		goto fT
	}
	uY = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l0, mh)
	a = m.M
	af = uY
fU:
	if af != 0 {
		goto fV
	}
	dM = 0
	dN = 655
	dO = cA
	goto aK
fP:
	mb = 0
	mc = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mb <= mc {
		md = mc
		goto fQ
	}
	u = mb
	v = 654
	goto b
fR:
	uS = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[31])))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if mg == 0 {
		goto fW
	}
	uU = m.T0[mg].(func(*base.Module, int32, int32) int32)(m, l0, mf)
	a = m.M
	E = uU
fX:
	if E != 0 {
		goto fY
	}
	dM = 0
	dN = 654
	dO = cA
	goto aK
fW:
	uV = m.Env.PyObject_GetAttr(m, l0, mf)
	a = m.M
	E = uV
	goto fX
fY:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(cB < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	if cB == 1073741823 {
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		aI = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aI = E
	goto p
fT:
	uZ = m.Env.PyObject_GetAttr(m, l0, mh)
	a = m.M
	af = uZ
	goto fU
fV:
	if ma == 0 {
		goto fZ
	}
	u0 = m.G12
	ml = base.B2i32(l5 == u0)
f0:
	if ml == 0 {
		goto f1
	}
	mm = m.G1
	mn = mm + 818416
	mo = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[32])))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if mp < 1073741824 {
		mu = mo
		mv = mp
		mw = mn
		goto cn
	}
	fh = mn
co:
	u1 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[33])))
	bg = *(*int32)(unsafe.Add(a, uint32(fh)))
	u2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	my = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if my == 0 {
		goto f2
	}
	u3 = m.T0[my].(func(*base.Module, int32, int32) int32)(m, l1, mx)
	a = m.M
	aJ = u3
f3:
	if aJ != 0 {
		goto f4
	}
	dA = 0
	l = af
	n = dA
	o = dA
	J = D
	p = dA
	K = c
	L = d
	N = e
	O = z
	P = 658
	q = cA
	r = dA
	s = bg
	goto d
fZ:
	mj = 0
	mk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mj <= mk {
		ml = mk
		goto f0
	}
	fg = 0
	oF = af
	oG = fg
	oH = mj
	oI = 656
	oJ = fg
	oK = fg
	goto fm
cn:
	*(*int32)(unsafe.Add(a, uint32(mu))) = mv + 1
	fh = mw
	goto co
f1:
	mq = m.G1
	mr = mq + 817688
	ms = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[34])))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < mt {
		fh = mr
		goto co
	}
	mu = ms
	mv = mt
	mw = mr
	goto cn
f2:
	u4 = m.Env.PyObject_GetAttr(m, l1, mx)
	a = m.M
	aJ = u4
	goto f3
f4:
	u5 = m.G5
	u6 = m.G11
	u7 = m.G12
	mz = base.B2i32(l6 == u7) | (base.B2i32(l6 == u6) | base.B2i32(l6 == u5))
	if mz != 1 {
		goto f5
	}
	u8 = m.G12
	mC = base.B2i32(l6 == u8)
f6:
	u9 = m.G12
	va = m.G11
	if mC != 0 {
		goto f7
	}
	aK = u9
f8:
	mD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mD {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = mD + 1
f9:
	vb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	vc = m.G22
	if vb == vc {
		goto ga
	}
	fi = 0
	cC = ap
	mI = -2147483641
	mJ = eS
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	vd = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[35])))
	if bh == 0 {
		m0 = af
		m1 = aK
		m2 = aJ
		m3 = bg
		goto gc
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mK + 1
gd:
	mL = m.Env.PyObject_Vectorcall(m, cC, mJ, mI, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mL
	Fn3280(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mM {
		goto cp
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mN
	if mN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mO {
		goto cq
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mP
	if mP != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cq:
	mQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mQ {
		goto cr
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mR
	if mR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cr:
	mS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mS {
		goto cs
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mT
	if mT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mU {
		goto ct
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mV
	if mV != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ct:
	mW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mW {
		goto cu
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mX
	if mX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cu:
	mY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mY {
		goto cv
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mZ
	if mZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cv:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	if mL != 0 {
		goto ge
	}
	m0 = cD
	m1 = cD
	m2 = cD
	m3 = cD
gc:
	fj = 0
	l = m0
	n = m1
	o = m2
	J = D
	p = fj
	K = c
	L = d
	N = e
	O = z
	P = ff
	q = fj
	r = fj
	s = m3
	goto d
cw:
	u = ov
	v = 666
	goto b
gf:
	vT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vU = m.G22
	if vT == vU {
		goto gg
	}
	cJ = 0
	bv = i
	dJ = -2147483646
	dK = dr
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	bw = Fn3295(m, bv, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn3280(m, cJ)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n9 {
		goto cx
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oa
	if oa != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cx:
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ob {
		goto cy
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oc
	if oc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	if bw != 0 {
		goto gh
	}
	u = 0
	v = 666
	goto b
f:
	n4 = 0
	l = bp
	n = n4
	o = bq
	J = D
	p = br
	K = c
	L = d
	N = e
	O = z
	P = bs
	q = bt
	r = n4
	s = bu
	goto d
f5:
	mA = 0
	mB = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mA <= mB {
		mC = mB
		goto f6
	}
	bp = af
	bq = aJ
	br = mA
	bs = 659
	bt = 0
	bu = bg
	goto f
f7:
	aK = va
	goto f8
ga:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mE {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = mE + 1
gi:
	mF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < mF {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = mF + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	mG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mG {
		goto cz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mH
	if mH != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cz:
	fi = dB
	cC = dC
	mI = 8
	mJ = b + 64
	goto gb
ge:
	ve = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[37])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(vf)+76))
	if m5 == 0 {
		goto gk
	}
	vg = m.T0[m5].(func(*base.Module, int32, int32, int32) int32)(m, l0, m4, cE)
	a = m.M
	m6 = vg
gl:
	m7 = 0
	if m6 < m7 {
		u = m7
		v = ff
		goto b
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < m8 {
		goto cA
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = m9
	if m9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = 661
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[38])))
	aq = Fn3294(m, vj)
	a = m.M
	if aq == dD {
		u = dD
		v = dE
		goto b
	}
	if mz == 0 {
		goto gm
	}
	vk = m.G12
	nc = base.B2i32(l6 == vk)
gn:
	vl = m.G12
	vm = m.G11
	if nc != 0 {
		goto gp
	}
	aL = vl
gq:
	nd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nd {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nd + 1
gr:
	vn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	vo = m.G22
	if vn == vo {
		goto gs
	}
	ni = -2147483646
	fl = 0
	bV = aq
	nj = eS
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	vp = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[35])))
	if bi == 0 {
		ns = aL
		nt = bV
		goto gu
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nk {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = nk + 1
gv:
	bj = m.Env.PyObject_Vectorcall(m, bV, nj, ni, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn3280(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nl {
		goto cB
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nm
	if nm != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	nn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nn {
		goto cC
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = no
	if no != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cC:
	np = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < np {
		goto cD
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nq
	if nq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cD:
	if bj != 0 {
		goto gw
	}
	nr = 0
	ns = nr
	nt = nr
gu:
	nu = 0
	oA = ns
	oB = nu
	oC = dE
	oD = nu
	oE = nt
	goto fl
gk:
	vh = m.Env.PyObject_SetAttr(m, l0, m4, cE)
	a = m.M
	m6 = vh
	goto gl
gm:
	na = 0
	nb = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if na <= nb {
		nc = nb
		goto gn
	}
	ow = na
	ox = dE
	oy = 0
	oz = aq
	goto fk
gp:
	aL = vm
	goto gq
gs:
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ne {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ne + 1
gx:
	nf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < nf {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = nf + 1
gy:
	ng = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ng {
		goto cE
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nh
	if nh != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	ni = 3
	fl = dF
	bV = fk
	nj = b + 64
	goto gt
gw:
	vq = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[39])))
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(vr)+76))
	if nw == 0 {
		goto gz
	}
	vs = m.T0[nw].(func(*base.Module, int32, int32, int32) int32)(m, l0, nv, bj)
	a = m.M
	nx = vs
gA:
	ny = 0
	if nx < ny {
		u = ny
		v = dE
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nz {
		goto cF
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nA
	if nA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cF:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[40])))
	i = Fn3294(m, vv)
	a = m.M
	if i == fm {
		ov = fm
		goto cw
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	fn = 668
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[41])))
	A = Fn3294(m, vx)
	a = m.M
	if A != 0 {
		goto gB
	}
	cF = 0
	l = cF
	n = cF
	o = i
	J = D
	p = bk
	K = c
	L = d
	N = e
	O = z
	P = fn
	q = cF
	r = cF
	s = cF
	goto d
gz:
	vt = m.Env.PyObject_SetAttr(m, l0, nv, bj)
	a = m.M
	nx = vt
	goto gA
gB:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[42])))
	ag = Fn3294(m, vz)
	a = m.M
	if ag == 0 {
		dG = 0
		l = dG
		n = dG
		o = i
		J = D
		p = bk
		K = c
		L = d
		N = e
		O = z
		P = 669
		q = dG
		r = dG
		s = A
		goto d
	}
	vA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[43])))
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if nC == 0 {
		goto gC
	}
	vC = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, nB)
	a = m.M
	bl = vC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	if bl != 0 {
		goto gE
	}
	bp = ag
	bq = i
	br = bk
	bs = 670
	bt = 0
	bu = A
	goto f
gC:
	vD = m.Env.PyObject_GetAttr(m, l0, nB)
	a = m.M
	bl = vD
	goto gD
gE:
	vE = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[6])))
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(vF)+72))
	if nE == 0 {
		goto gF
	}
	vG = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, l0, nD)
	a = m.M
	bm = vG
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto gH
	}
	bp = ag
	bq = i
	br = bk
	bs = 671
	bt = 0
	bu = A
	goto f
gF:
	vH = m.Env.PyObject_GetAttr(m, l0, nD)
	a = m.M
	bm = vH
	goto gG
gH:
	vI = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[44])))
	vJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(vJ)+72))
	if nG == 0 {
		goto gI
	}
	vK = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l1, nF)
	a = m.M
	aM = vK
gJ:
	if aM != 0 {
		goto gK
	}
	bp = ag
	bq = i
	br = bk
	bs = 672
	bt = 0
	bu = A
	goto f
gI:
	vL = m.Env.PyObject_GetAttr(m, l1, nF)
	a = m.M
	aM = vL
	goto gJ
gK:
	vM = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[45])))
	vN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(vN)+72))
	if nI == 0 {
		goto gL
	}
	vO = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l1, nH)
	a = m.M
	bn = vO
gM:
	if bn != 0 {
		goto gN
	}
	bp = ag
	bq = i
	br = bk
	bs = 673
	bt = aM
	bu = A
	goto f
gL:
	vP = m.Env.PyObject_GetAttr(m, l1, nH)
	a = m.M
	bn = vP
	goto gM
gN:
	vQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vR = m.G22
	if vQ == vR {
		goto gO
	}
	fp = 0
	bW = A
	nN = -2147483647
	nO = eS
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	vS = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[46])))
	if bo != 0 {
		goto gQ
	}
	bp = ag
	bq = i
	br = bn
	bs = fn
	bt = aM
	bu = bW
	goto f
gO:
	dH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	fo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = nJ + 1
gR:
	nK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nK {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nK + 1
gS:
	nL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nL {
		goto cG
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nM
	if nM != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cG:
	fp = dH
	bW = fo
	nN = 2
	nO = b + 64
	goto gP
gQ:
	nP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nP {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = nP + 1
gT:
	cG = m.Env.PyObject_Vectorcall(m, bW, nO, nN, bo)
	a = m.M
	Fn3280(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nQ {
		goto cH
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nR
	if nR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cH:
	nS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nS {
		goto cI
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nT
	if nT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nU {
		goto cJ
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nV
	if nV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nW {
		goto cK
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nX
	if nX != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cK:
	nY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nY {
		goto cL
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nZ
	if nZ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cL:
	n0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < n0 {
		goto cM
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = n1
	if n1 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cM:
	n2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n2 {
		goto cN
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n3
	if n3 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cN:
	if cG != 0 {
		goto gf
	}
	dI = 0
	bp = dI
	bq = i
	br = dI
	bs = fn
	bt = dI
	bu = dI
	goto f
gg:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n5 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = n5 + 1
gU:
	n6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n6 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n6 + 1
gV:
	fq = 3
	fr = b + 64
	n7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n7 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n8
	if n8 != 0 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cJ = cI
	bv = cH
	dJ = fq
	dK = fr
	goto aQ
gh:
	vX = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[36])))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(vY)+76))
	if oe == 0 {
		goto gW
	}
	vZ = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, l0, od, bw)
	a = m.M
	of = vZ
gX:
	og = 0
	if of < og {
		ov = og
		goto cw
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oh {
		goto cO
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oi
	if oi != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cO:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oj
	v1 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[47])))
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if ol == oj {
		goto gY
	}
	v3 = m.G12
	v4 = m.T0[ol].(func(*base.Module, int32, int32, int32) int32)(m, l0, ok, v3)
	a = m.M
	om = v4
gZ:
	on = 0
	if on <= om {
		goto g0
	}
	u = on
	v = 677
	goto b
gW:
	v0 = m.Env.PyObject_SetAttr(m, l0, od, bw)
	a = m.M
	of = v0
	goto gX
gY:
	v5 = m.G12
	v6 = m.Env.PyObject_SetAttr(m, l0, ok, v5)
	a = m.M
	om = v6
	goto gZ
g0:
	v7 = m.G12
	if l4 == v7 {
		goto cP
	}
	v8 = m.G11
	if l4 == v8 {
		goto cP
	}
	v9 = m.G5
	if l4 != v9 {
		goto g1
	}
cP:
	wa = m.G12
	oq = base.B2i32(l4 == wa)
g2:
	if oq == 0 {
		goto cQ
	}
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < or {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = or + 1
g3:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[48])))
	cK = m.Env.PyObject_VectorcallMethod(m, wc, b+64, int32(-2147483647), fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	Fn3280(m, l0)
	a = m.M
	if cK != 0 {
		goto g4
	}
	u = fs
	v = 680
	goto b
g1:
	oo = 0
	op = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if oo <= op {
		oq = op
		goto g2
	}
	u = oo
	v = 679
	goto b
cQ:
	wd = m.G12
	ou = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < ou {
		goto g5
	}
	we = m.G12
	*(*int32)(unsafe.Add(a, uint32(we))) = ou + 1
g5:
	Fn3280(m, 0)
	a = m.M
	wf = m.G12
	W = D
	aQ = wf
	X = c
	Y = d
	Z = e
	aa = z
	goto e
g4:
	os = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < os {
		goto cR
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ot
	if ot != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto cQ
aB:
	ws = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	dQ = ws
	goto aA
b3:
	if oM&67108864 == 0 {
		goto aB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= fx {
		goto g6
	}
	fD = 0
cS:
	dQ = fD
	goto aA
h:
	oS = cL
	goto e7
e5:
	fw = f
g7:
	if fw == 0 {
		goto g8
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if oR != g {
		fw = oR
		goto g7
	}
	cL = oN
	goto h
e6:
	fu = ft + 16
	fv = oO + -1
g9:
	oP = *(*int32)(unsafe.Add(a, uint32(fu)))
	oQ = base.B2i32(oP == g)
	if oP == g {
		cL = oQ
		goto h
	}
	if fv != 0 {
		fu = fu + 4
		fv = fv + -1
		goto g9
	}
	cL = oQ
	goto h
g8:
	wl = m.G19
	cL = base.B2i32(g == wl)
	goto h
g6:
	fy = g + 16
	oT = fx
ha:
	wm = *(*int32)(unsafe.Add(a, uint32(fy)))
	if f == wm {
		goto hb
	}
	oU = oT + -1
	if oU != 0 {
		fy = fy + 4
		oT = oU
		goto ha
	}
	fz = 0
hc:
	bX = *(*int32)(unsafe.Add(a, uint32(g+16+fz<<2)))
	wn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+84))
	if -1 < wo {
		goto i
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+87)))
	if wp&64 == 0 {
		goto i
	}
	dP = 1
	if f == bX {
		cM = dP
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if fA == 0 {
		goto hd
	}
	oV = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if oV < 1 {
		goto i
	}
	fB = fA + 16
	oW = oV
he:
	wq = *(*int32)(unsafe.Add(a, uint32(fB)))
	if wq == bX {
		cM = dP
		goto j
	}
	oX = oW + -1
	if oX == 0 {
		goto i
	}
	fB = fB + 4
	oW = oX
	goto he
hb:
	fD = 1
	goto cS
j:
	fD = cM
	goto cS
hf:
	cM = 0
	goto j
i:
	oZ = fz + 1
	if oZ != fx {
		fz = oZ
		goto hc
	}
	goto hf
hd:
	fC = f
hg:
	if fC == 0 {
		goto hh
	}
	oY = *(*int32)(unsafe.Add(a, uint32(fC)+128))
	if oY != bX {
		fC = oY
		goto hg
	}
	cM = dP
	goto j
hh:
	wr = m.G19
	if bX == wr {
		cM = dP
		goto j
	}
	goto i
e8:
	o9 = m.G1
	Fn3304(m, o9+11911, 628, o9+2006)
	a = m.M
	Fn3436(m, aB, b+160, b+172, b+168)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pa {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pa + 1
hi:
	wv = m.G12
	if l3 == wv {
		goto cT
	}
	ww = m.G11
	if l3 == ww {
		goto cT
	}
	wx = m.G5
	if l3 != wx {
		goto hj
	}
cT:
	wy = m.G12
	pd = base.B2i32(l3 == wy)
hk:
	if pd == 0 {
		goto hl
	}
	wz = m.Env.PyThreadState_Get(m)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn3327(m, wz, wA, k, wB)
	a = m.M
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dS
	d2 = 631
	d3 = dS
aR:
	p4 = 0
	bB = p4
	bC = p4
	d4 = d2
	bD = d3
aS:
	cQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	if bC == bE {
		goto aT
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p5 {
		goto aT
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p6
	if p6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aT:
	if bB == 0 {
		goto aU
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p7 {
		goto aU
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p8
	if p8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aU:
	if bD == 0 {
		goto aV
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p9 {
		goto aV
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qa
	if qa != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		goto aW
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qb {
		goto aW
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qc
	if qc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aW:
	qd = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(qd)))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(qd))) = xe
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	if ar == fO {
		goto hm
	}
	xf = m.G5
	if ar != xf {
		goto hn
	}
hm:
	if ar == 0 {
		goto aX
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qe {
		goto aX
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qf
	if qf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	qi = 0
	fR = fO
	bZ = qi
	b0 = qi
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn3436(m, cQ, b+116, b+120, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	qj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qj {
		goto cU
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qk
	if qk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cU:
	ql = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fR
	if d6 == 0 {
		goto aY
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qm {
		goto aY
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qn
	if qn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aY:
	if bZ == 0 {
		goto aZ
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qo {
		goto aZ
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	if b0 == 0 {
		goto a0
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qq {
		goto a0
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qr
	if qr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d8 == 0 {
		goto cV
	}
	xg = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if xg == b1 {
		goto cV
	}
	xh = m.Env.PyException_SetTraceback(m, d8, b1)
	a = m.M
cV:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+88))
	*(*int32)(unsafe.Add(a, uint32(cQ)+88)) = d8
	if d9 == 0 {
		goto a1
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qs {
		goto a1
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qt
	if qt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
a1:
	if d7 == 0 {
		goto a2
	}
	qu = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qu {
		goto a2
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qv
	if qv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a2:
	if b1 == 0 {
		goto a3
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qw {
		goto a3
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qx
	if qx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS
	qy = b + 136
	qz = d4
	goto b2
hj:
	pb = 0
	pc = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if pb <= pc {
		pd = pc
		goto hk
	}
	d2 = 630
	d3 = pb
	goto aR
hl:
	pe = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	fF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[11])))
	wD = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fF, wD)
	a = m.M
	if cN == 0 {
		goto hp
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pf {
		F = cN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pf + 1
	F = cN
cW:
	wH = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[12])))
	wI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if pj == 0 {
		goto hq
	}
	wJ = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, k, pi)
	a = m.M
	bY = wJ
hr:
	fG = 0
	dT = 632
	if bY == fG {
		goto cX
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pk {
		goto cY
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pl
	if pl != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cY:
	wL = m.G5
	if bY == wL {
		goto hs
	}
	wM = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[12])))
	wN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(wN)+72))
	if pn == 0 {
		goto ht
	}
	wO = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, k, pm)
	a = m.M
	w = wO
hu:
	if w == 0 {
		goto cX
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wQ = m.G25
	if fH != wQ {
		goto hv
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)))
	if po <= 1073741823 {
		goto hw
	}
	ah = w
a4:
	w3 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	w4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ps = 2
	pt = w4 + ps
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	dW = Fn3406(m, b+144, 3, pt, pu<<25>>31+int32(uint32(pu)>>(uint(ps)%32))&7)
	a = m.M
	if dW == 0 {
		bB = fG
		bC = F
		d4 = dT
		bD = ah
		goto aS
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pv {
		aN = dW
		goto q
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pw
	if pw != 0 {
		aN = dW
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aN = dW
q:
	w5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w6 = m.G22
	if w5 == w6 {
		goto hx
	}
	bA = F
	dX = dr
	aO = 0
	dY = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	pE = 0
	w7 = Fn3295(m, bA, dX, dY, pE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w7
	if aO == pE {
		goto a6
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pF {
		goto a6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pG
	if pG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a6:
	pH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pH {
		goto cZ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pI
	if pI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cZ:
	pJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pJ {
		goto c0
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pK
	if pK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dZ != 0 {
		goto hy
	}
	d2 = dT
	d3 = 0
	goto aR
c1:
	d2 = 632
	d3 = 0
	goto aR
hp:
	pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if pg == 0 {
		goto hz
	}
	wE = m.G17
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, pg, wF)
	a = m.M
	if wG == 0 {
		goto c1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hz:
	ph = Fn3307(m, fF)
	a = m.M
	if ph == 0 {
		goto c1
	}
	F = ph
	goto cW
hq:
	wK = m.Env.PyObject_GetAttr(m, k, pi)
	a = m.M
	bY = wK
	goto hr
cX:
	bB = fG
	bC = F
	d4 = dT
	bD = 0
	goto aS
hs:
	px = m.G5
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < py {
		aN = px
		goto q
	}
	pz = m.G5
	*(*int32)(unsafe.Add(a, uint32(pz))) = py + 1
	aN = pz
	goto q
ht:
	wP = m.Env.PyObject_GetAttr(m, k, pm)
	a = m.M
	w = wP
	goto hu
c2:
	if 1073741823 < fI {
		ah = dV
		goto a4
	}
	pq = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pq
	if pq != 0 {
		ah = dV
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ah = dV
	goto a4
hv:
	wR = m.G24
	if fH != wR {
		goto hA
	}
	wS = m.G24
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+44))
	wU = m.T0[wT].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	dU = wU
c3:
	if dU != 0 {
		goto hB
	}
	bB = w
	bC = F
	d4 = dT
	bD = 0
	goto aS
hw:
	pp = po + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pp
	dV = w
	fI = pp
	goto c2
hA:
	wV = m.G23
	if fH == wV {
		wW = m.G23
		wX = *(*int32)(unsafe.Add(a, uint32(wW)+44))
		wY = m.T0[wX].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		dU = wY
		goto c3
	}
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[14])))
	w1 = m.Env.PyObject_Format(m, w, w0)
	a = m.M
	dU = w1
	goto c3
hB:
	w2 = *(*int32)(unsafe.Add(a, uint32(w)))
	dV = dU
	fI = w2
	goto c2
hx:
	cO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pA {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pA + 1
hC:
	pB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pB {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pB + 1
hD:
	fJ = 3
	fK = b + 64
	pC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pC {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pD
	if pD != 0 {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bA = cO
	dX = fK
	aO = cP
	dY = fJ
	goto a5
hy:
	pL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pL {
		goto c4
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pM
	if pM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w8 = m.G11
	pN = *(*int32)(unsafe.Add(a, uint32(w8)))
	if 1073741823 < pN {
		goto hE
	}
	w9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(w9))) = pN + 1
hE:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pO = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < pO {
		goto c5
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = pP
	if pP != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pQ {
		goto c6
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = pR
	if pR != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	pS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pS {
		goto c7
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pT
	if pT != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	pU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pU {
		goto c8
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pV
	if pV != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	pW = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = a1
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pX
	if d0 == pX {
		goto a7
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pY {
		goto a7
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pZ
	if pZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
a7:
	if y == 0 {
		goto a8
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < p0 {
		goto a8
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = p1
	if p1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	d1 = 0
	xa = m.G11
	if x == 0 {
		W = 0
		aQ = xa
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(x)))
	xb = m.G11
	if !(p2 <= 1073741823) {
		W = 0
		aQ = xb
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = p3
	xc = m.G11
	if p3 != 0 {
		W = 0
		aQ = xc
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	xd = m.G11
	W = 0
	aQ = xd
	X = c
	Y = d
	Z = e
	aa = d1
	goto e
hn:
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qg {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qg + 1
hF:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if cR != 0 {
		goto hG
	}
	fQ = 0
c9:
	fR = ar
	bZ = fP
	b0 = fQ
	goto ho
hG:
	qh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qh {
		fQ = cR
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = qh + 1
	fQ = cR
	goto c9
}
func Fn7770(m *base.Module, l0 int32) int32 {
	a := m.M
	var qo, b, qp, ge, qq, qr, qs, gf, gg, dU, ez, gh, gi, gj, gk, gl int32
	var gm, eA, qt, qu, qv, qw, eB, gn, eC, gp, qx, gq, eD, qy, gr, qz int32
	var gs, gt, gu, gv, gw, gx, gy, eE, ai, cQ, gz, gA, eF, qA, qB, cb int32
	var dV, bx, qC, qD, gB, gC, qE, gD, gE, eG, cR, qF, qG, eH, dW, eI int32
	var eJ, dX, dY, eK, eL, dZ, eM, qH, gF, gG, d0, qI, d1, gH, gI, qJ int32
	var gJ, gK, eN, d2, gL, qK, gM, gN, eO, eP, gO, gP, gQ, gR, gS, eQ int32
	var eR, qL, qM, qN, gT, d3, qO, gU, qP, gV, qQ, qR, gW, cS, gX, gY int32
	var gZ, g0, qS, qT, g1, qU, qV, eS, qW, g2, qX, qY, qZ, eT, q0, q1 int32
	var q2, q3, eU, q4, q5, g3, q6, q7, q8, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ri, eV, cc, g4, g5, rj, rk, rl, g6, g7, d4, rm, rn, cd int32
	var g8, ro, rp, rq, g9, ha, hb, rr, d5, rs, by, hc, rt, hd, ce, he int32
	var ru, rv, rw, hf, hg, hh, hi, bd, rx, ry, rz, rA, cf, bz, rB, rC int32
	var rD, eW, hj, cg, rE, rF, rG, hk, hl, hm, hn, ho, eX, rH, rI, rJ int32
	var aJ, hp, hq, d6, hr, ch, hs, rK, rL, rM, ht, hu, ci, hv, rN, rO int32
	var rP, hw, hx, hy, hz, hA, rQ, hB, rR, bA, hC, rS, hD, cj, hE, rT int32
	var rU, rV, hF, hG, hH, hI, hJ, rW, hK, rX, bB, hL, rY, hM, ck, hN int32
	var rZ, r0, r1, hO, hP, hQ, hR, hS, r2, cl, r3, bC, hT, r4, hU, cm int32
	var hV, r5, r6, r7, hW, hX, hY, hZ, cT, r8, r9, sa, sb, sc, aa, d7 int32
	var h0, h1, h2, be, h3, cn, h4, sd, se, sf, h5, h6, co, h7, sg, sh int32
	var si, h8, h9, cp, ia, sj, sk, sl, ib, ic, cq, id, sm, sn, so, ie int32
	var ig, ih, ii, cU, sp, sq, sr, ss, st, ab, d8, ij, ik, il, bf, im int32
	var cr, in, su, sv, sw, io, ip, cs, iq, sx, sy, sz, ir, is, ct, it int32
	var sA, sB, sC, iu, iv, cu, iw, sD, sE, sF, ix, iy, iz, iA, sG, sH int32
	var ax, sI, sJ, iB, iC, iD, sK, eY, d9, iE, bg, eZ, iF, sL, sM, sN int32
	var iG, iH, sO, sP, as, sQ, sR, aK, cv, cV, sS, sT, bh, sU, sV, cw int32
	var ea, sW, cx, e0, iI, iJ, cy, e1, iK, iL, iM, iN, cz, e2, iO, iP int32
	var iQ, iR, cA, iS, iT, iU, iV, eb, iW, sX, sY, sZ, iX, iY, s0, s1 int32
	var ad, iZ, s2, s3, aj, s4, s5, bD, s6, s7, cB, e3, aL, e4, i0, i1 int32
	var i2, i3, s8, s9, bi, ec, e5, e6, ta, tb, cC, e7, tc, cD, i4, i5 int32
	var i6, cE, i7, i8, i9, ja, jb, cF, jc, jd, je, jf, jg, jh, ji, cG int32
	var jj, jk, jl, jm, ed, jn, td, te, tf, jo, jp, tg, th, e8, X, jq int32
	var ee, ak, e9, jr, js, aM, jt, ju, jv, ti, aQ, jw, jx, tj, tk, jy int32
	var jz, tl, tm, bE, tn, jA, jB, to, tp, tq, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, tr, ts, cH, jK, jL, Y, jM, jN, jO, e, jP, jQ, jR, jS int32
	var f, jT, fa, jU, tt, tu, d, jV, tv, tw, jW, jX, fb, g, bj, jY int32
	var jZ, tx, ty, tz, tA, tB, tC, j0, tD, tE, j1, j2, j3, j4, bk, O int32
	var j5, j6, tF, tG, tH, j7, j8, tI, tJ, tK, j9, ka, tL, tM, tN, kb int32
	var kc, tO, tP, tQ, kd, ke, tR, tS, tT, kf, kg, tU, tV, tW, fc, cW int32
	var tX, tY, tZ, t0, ae, t1, t2, fd, t3, t4, kh, ki, t5, t6, kj, t7 int32
	var t8, cX, t9, ua, ub, kk, uc, ud, kl, km, kn, ko, W, kp, cI, kq int32
	var ue, uf, ug, kr, ks, uh, ui, uj, kt, ku, uk, ul, um, kv, kw, un int32
	var uo, up, kx, ky, uq, ur, us, kz, kA, ut, uu, uv, fe, cY, uw, ux int32
	var uy, uz, aN, uA, uB, ff, kB, cZ, uC, uD, uE, kC, uF, uG, kD, kE int32
	var kF, kG, kH, kI, uH, uI, cJ, Z, kJ, kK, kL, ef, i, kM, kN, kO int32
	var j, bF, bG, bH, kP, fg, uJ, uK, uL, c, uM, uN, kQ, kR, N, aO int32
	var kS, uO, uP, uQ, kT, uR, uS, uT, kU, uU, uV, uW, kV, uX, uY, uZ int32
	var kW, u0, u1, u2, kX, u3, u4, u5, kY, u6, u7, u8, kZ, u9, va, vb int32
	var k0, vc, vd, ve, vf, vg, vh, k1, vi, vj, k2, k3, k4, vk, vl, k5 int32
	var k6, k7, vm, vn, k8, k9, vo, vp, vq, la, vr, vs, vt, vu, lb, lc int32
	var vv, vw, vx, ld, vy, vz, vA, vB, le, lf, vC, vD, vE, lg, vF, vG int32
	var vH, vI, lh, li, vJ, vK, vL, lj, vM, vN, vO, vP, lk, ll, vQ, vR int32
	var vS, lm, vT, vU, vV, vW, ln, fh, vX, vY, bl, vZ, lo, v0, lp, v1 int32
	var v2, bm, lq, lr, v3, v4, v5, ls, v6, v7, lt, lu, lv, v8, v9, wa int32
	var lw, wb, wc, wd, we, lx, ly, wf, wg, wh, lz, wi, wj, wk, wl, lA int32
	var fi, eg, ay, lB, wm, wn, wo, lC, wp, wq, wr, c0, ws, wt, wu, wv int32
	var bn, ww, c1, bI, lD, lE, wx, wy, wz, lF, wA, wB, lG, lH, lI, cK int32
	var af, lJ, wC, wD, wE, lK, wF, wG, wH, lL, wI, wJ, wK, lM, wL, wM int32
	var wN, c2, wO, wP, wQ, wR, bo, wS, c3, bJ, lN, lO, wT, wU, wV, lP int32
	var wW, wX, lQ, lR, lS, c4, al, lT, wY, wZ, w0, lU, w1, w2, w3, lV int32
	var w4, w5, w6, c5, w7, w8, w9, xa, bp, xb, c6, bK, lW, lX, xc, xd int32
	var xe, lY, xf, xg, lZ, l1, l2, l3, xh, xi, bq, xj, xk, xl, xm, l4 int32
	var xn, xo, l5, l6, l7, l8, l9, ma, mb, mc, md, xp, xq, br, xr, me int32
	var mf, mg, mh, xs, xt, xu, mi, mj, mk, ml, mm, mn, mo, mp, c7, mq int32
	var fj, xv, mr, xw, x, xx, xy, ms, mt, mu, xz, xA, mv, fk, fl, aR int32
	var mw, mx, xB, xC, xD, fm, c8, xE, xF, xG, xH, aS, xI, c9, xJ, xK int32
	var xL, my, xM, xN, mz, mA, mB, mC, az, mD, fn, mE, xO, xP, xQ, mF int32
	var mG, xR, xS, xT, fo, da, xU, xV, xW, xX, aT, xY, db, xZ, x0, x1 int32
	var mH, x2, x3, mI, mJ, mK, mL, fp, aU, mM, mN, x4, x5, x6, fq, dc int32
	var x7, x8, x9, ya, aV, yb, dd, yc, yd, ye, mO, yf, yg, mP, mQ, mR int32
	var mS, mT, yh, yi, yj, bL, yk, mU, mV, yl, ym, yn, mW, mX, mY, mZ int32
	var m0, fr, yo, m1, yp, h, yq, yr, m2, m3, m4, ys, yt, m5, fs, ag int32
	var m6, de, m7, yu, yv, yw, m8, m9, yx, yy, yz, na, nb, yA, yB, yC int32
	var nc, nd, yD, yE, yF, ft, df, yG, yH, yI, yJ, aP, yK, yL, fu, ne int32
	var dg, yM, yN, yO, nf, yP, yQ, ng, nh, ni, nj, eh, aA, nk, nl, yR int32
	var yS, yT, nm, nn, yU, yV, yW, fv, dh, yX, yY, yZ, y0, aW, y1, di int32
	var y2, y3, y4, no, y5, y6, np, nq, nr, ns, aB, nt, fw, nu, y7, y8 int32
	var y9, nv, nw, za, zb, zc, fx, dj, zd, ze, zf, zg, aX, zh, dk, zi int32
	var zj, zk, nx, zl, zm, ny, nz, nA, nB, ei, aC, nC, nD, zn, zo, zp int32
	var nE, nF, zq, zr, zs, fy, dl, zt, zu, zv, zw, aY, zx, dm, zy, zz int32
	var zA, nG, zB, zC, nH, nI, nJ, nK, am, nL, ej, nM, zD, zE, zF, nN int32
	var nO, zG, zH, zI, nP, nQ, zJ, zK, zL, fz, dn, zM, zN, zO, zP, aZ int32
	var zQ, do, zR, zS, zT, nR, zU, zV, nS, nT, nU, nV, fA, a0, nW, nX int32
	var zW, zX, zY, fB, dp, zZ, z0, z1, z2, a1, z3, dq, z4, z5, z6, nY int32
	var z7, z8, nZ, n0, n1, n2, n3, z9, Aa, Ab, bM, Ac, n4, n5, Ad, Ae int32
	var Af, n6, n7, n8, n9, oa, fC, Ag, ob, Ah, y, Ai, Aj, oc, od, oe int32
	var Ak, Al, of, fD, a2, og, oh, oi, Am, An, Ao, fE, dr, Ap, Aq, Ar int32
	var As, a3, At, ds, Au, Av, Aw, oj, Ax, Ay, ok, ol, om, on, ek, aD int32
	var oo, op, Az, AA, AB, oq, or, AC, AD, AE, fF, dt, AF, AG, AH, AI int32
	var a4, AJ, du, AK, AL, AM, os, AN, AO, ot, ou, ov, ow, a5, ox, oy int32
	var oz, AP, AQ, AR, fG, dv, AS, AT, AU, AV, a6, AW, dw, AX, AY, AZ int32
	var oA, A0, A1, oB, oC, oD, oE, oF, A2, A3, oG, A4, bN, A5, oH, oI int32
	var A6, A7, A8, oJ, oK, oL, oM, ah, oN, cL, A9, Ba, Bb, Bc, fH, Bd int32
	var Be, Bf, Bg, ac, oO, oP, Bh, Bi, Bj, oQ, oR, Bk, Bl, Bm, oS, oT int32
	var Bn, Bo, Bp, oU, oV, Bq, Br, Bs, fI, dx, Bt, Bu, Bv, Bw, a7, Bx int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, By, Bz, BA, o4, o5, aE, o6, o7 int32
	var BB, BC, BD, o8, o9, BE, BF, BG, pa, pb, BH, BI, BJ, pc, pd, BK int32
	var BL, BM, fJ, dy, BN, BO, BP, BQ, bs, BR, dz, pe, pf, BS, BT, BU int32
	var pg, ph, cM, pi, pj, BV, BW, BX, pk, pl, dA, fK, pm, el, em, en int32
	var eo, aF, aG, aH, aI, pn, cN, cO, bO, bP, bQ, bR, fL, at, au, av int32
	var aw, po, pp, pq, pr, ps, pt, pu, pv, an, ao, ap, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, fM, fN int32
	var fO, fP, fQ, pO, fR, fS, fT, fU, fV, fW, I, J, K, L, fX, P int32
	var Q, R, S, T, U, V, pP, bt, bu, bv, bw, fY, a8, a9, ba, bb int32
	var aq, ar, bS, bT, bU, bV, pQ, pR, pS, pT, pU, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, dB, dC, dD, cP, A, z, B, C, D, E, F, G int32
	var H, pV, pW, f8, o, p, q, r, s, t, u, v, w, pX, pY, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bW, bX, bY, bZ, b0, b1, b2, b3, pZ int32
	var p0, dM, dN, dO, dP, dQ, dR, dS, dT, ep, eq, er, es, et, eu, ev int32
	var ew, p1, p2, b4, b5, b6, b7, b8, b9, ca, p3, p4, p5, p6, p7, p8 int32
	var p9, qa, ex, qb, qc, qd, BY, BZ, B0, f9, ga, qe, qf, qg, qh, qi int32
	var l, k, n, B1, qj, B2, B3, gb, qk, ey, B4, ql, qm, B5, B6, B7 int32
	var B8, bc, B9, Ca, qn, gc, gd int32
	var Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qx, tn, t1, t2, uA, ww, wS, xb, xj, xr, xI, xY, yb, yk, yK, y1
	_, _, _, _, _, _, _, _, _, _, _ = zh, zx, zQ, z3, Ac, At, AJ, AW, A5, Bx, BR
	qo = m.G0
	b = qo - 256
	m.G0 = b
	qp = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[49])))
	if ge == 0 {
		goto b3
	}
	if ge != l0 {
		goto b4
	}
	gc = 0
	gd = b
aa:
	m.G0 = gd + 256
	return gc
b3:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gf {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gf + 1
b5:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[49]))) = l0
	dU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[50]))) = dU
	ez = 0
	if dU != 0 {
		goto b6
	}
	l = ez
	k = b
	n = 1
a:
	B1 = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[49])))
	if qj == 0 {
		goto b7
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[50])))
	if l^1|base.B2i32(B3 == 0) != 0 {
		ey = qj
		goto b8
	}
	gb = m.G1
	Fn7795(m, gb+16691, n, gb+1337)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[49])))
	if qk == 0 {
		bc = k
		goto l
	}
	ey = qk
b8:
	B4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[49]))) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ql {
		bc = k
		goto l
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qm
	if qm != 0 {
		bc = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	bc = k
l:
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[49])))
	if Ca != 0 {
		goto b9
	}
	qn = -1
ca:
	gc = qn
	gd = bc
	goto aa
b4:
	qq = m.G1
	qr = m.G6
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	m.Env.PyErr_SetString(m, qs, qq+100999)
	a = m.M
	gc = -1
	gd = b
	goto aa
b6:
	gh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gh + 1
cb:
	gi = m.G1
	gj = m.Env.PyImport_AddModuleRef(m, gi+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[51]))) = gj
	if gj == 0 {
		l = ez
		k = b
		n = 1
		goto a
	}
	gk = m.G1
	gl = m.Env.PyImport_AddModuleRef(m, gk+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[52]))) = gl
	if gl == 0 {
		l = ez
		k = b
		n = 1
		goto a
	}
	gm = 0
	eA = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
	qu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[51])))
	qv = m.Env.PyObject_SetAttrString(m, qt, eA+79008, qu)
	a = m.M
	if !(gm <= qv) {
		l = gm
		k = b
		n = 1
		goto a
	}
	qw = m.G7
	eB = *(*int32)(unsafe.Add(a, uint32(qw)))
	if eB&-65536 == 51314688 {
		goto cc
	}
	gn = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eB)>>(uint(gn)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eC + 16696
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eC + 43003
	gp = b + 48
	qx = m.Env.PyOS_snprintf(m, gp, int32(200), eC+57353, b+gn)
	a = m.M
	gq = 1
	eD = 0
	qy = m.Env.PyErr_WarnEx(m, eD, gp, gq)
	a = m.M
	if qy < eD {
		l = eD
		k = b
		n = gq
		goto a
	}
cc:
	gr = 0
	qz = m.G1
	gs = m.Env.PyTuple_New(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[53]))) = gs
	if gs == 0 {
		l = gr
		k = b
		n = 1
		goto a
	}
	gt = 0
	gu = m.G1
	gv = m.Env.PyBytes_FromStringAndSize(m, gu+104795, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[54]))) = gv
	if gv == 0 {
		l = gt
		k = b
		n = 1
		goto a
	}
	gw = 0
	gx = m.G1
	gy = m.Env.PyUnicode_FromStringAndSize(m, gx+104795, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[55]))) = gy
	if gy == 0 {
		l = gw
		k = b
		n = 1
		goto a
	}
	eE = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, eE, int32(5426))
	a = m.M
	if ai == eE {
		l = eE
		k = b
		n = 1
		goto a
	}
	cQ = ai + 16
	gz = 0
	gA = gz
	eF = gz
cd:
	qA = m.G1
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(qA+566288+eF))))
	cb = gA
	dV = qB | 65280
	bx = eF + 1
ce:
	if dV&1 == 0 {
		goto cf
	}
	qC = m.G1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC+566288+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cQ+cb))) = uint8(qD)
	gB = 1
	dX = cb + gB
	dY = bx + gB
cg:
	if 5426 <= uint32(dX) {
		goto ch
	}
	if dV&512 == 0 {
		gA = dX
		eF = dY
		goto cd
	}
	cb = dX
	dV = int32(uint32(dV) >> 1)
	bx = dY
	goto ce
ch:
	if dY != 3838 {
		goto ci
	}
	eK = 0
	eL = eK
	dZ = eK
	eM = eK
cj:
	qH = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+565200+dZ))))
	gG = 0
	d0 = m.Env.PyUnicode_DecodeUTF8(m, cQ+eL, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d0
	if d0 == gG {
		d1 = d0
		goto ab
	}
	if uint32(eM) < 38 {
		d1 = d0
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d1 = qI
ab:
	if d1 != 0 {
		goto ck
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	qi = 1
cl:
	l = 0
	k = b
	n = qi
	goto a
cf:
	gC = bx + 2
	qE = m.G1
	gD = qE + 566288 + bx
	gE = int32(*(*int8)(unsafe.Add(a, uint32(gD))))
	eG = gE & 255
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(gD+1))))
	if gE <= -1 {
		goto cm
	}
	eH = gC
	dW = cR
	eI = eG
ad:
	eJ = dW + 3
	if eJ == 0 {
		goto cn
	}
	base.MemoryCopy(m, cQ+cb, cQ+(cb-(eI+dW))+-3, eJ)
cn:
	dX = eJ + cb
	dY = eH
	goto cg
cm:
	if !(base.I32_extend8_s(cR) < 0) {
		eH = gC
		dW = cR & 31
		eI = cR<<2&384 + eG
		goto ad
	}
	qF = m.G1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qF+566288+bx+2))))
	eH = bx + 3
	dW = qG
	eI = cR<<7&16256 + eG
	goto ad
ae:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = qg
	k = b
	n = qh
	goto a
ci:
	BY = m.G1
	BZ = m.G6
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	m.Env.PyErr_SetString(m, B0, BY+56996)
	a = m.M
	f9 = 1
	ga = 0
	qe = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qe {
		l = ga
		k = b
		n = f9
		goto a
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qf
	if qf != 0 {
		l = ga
		k = b
		n = f9
		goto a
	}
	qg = ga
	qh = f9
	goto ae
co:
	eN = gJ
	d2 = -88
cp:
	gL = m.G1
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(gL+566192+d2+88))))
	gM = qK & 511
	gN = m.Env.PyBytes_FromStringAndSize(m, cQ+eN, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL+864932+d2+1352))) = gN
	if gN != 0 {
		goto cq
	}
	eO = 1
	eP = 0
	gO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gO {
		l = eP
		k = b
		n = eO
		goto a
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gP
	if gP == 0 {
		qg = eP
		qh = eO
		goto ae
	}
	l = eP
	k = b
	n = eO
	goto a
ck:
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(qJ+864932+dZ+276))) = d1
	gJ = eL + gF
	gK = eM + 1
	if gK != 247 {
		eL = gJ
		dZ = dZ + 4
		eM = gK
		goto cj
	}
	goto co
cr:
	gR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gR {
		goto af
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS
	if gS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	eQ = 276
cs:
	eR = 1
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL+864932+eQ)))
	qN = m.Env.PyObject_Hash(m, qM)
	a = m.M
	if qN == -1 {
		qi = eR
		goto cl
	}
	gT = eQ + 4
	if gT != 1352 {
		eQ = gT
		goto cs
	}
	d3 = 0
	qO = m.G1
	gU = m.Env.PyLong_FromLong(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[56]))) = gU
	if gU == d3 {
		l = d3
		k = b
		n = eR
		goto a
	}
	qP = m.G1
	gV = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[57]))) = gV
	if gV == 0 {
		l = d3
		k = b
		n = eR
		goto a
	}
	qQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qQ != 0 {
		goto f
	}
	qR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qR
	gW = 1
	cS = m.Env.PyTuple_Pack(m, gW, b)
	a = m.M
	if cS == 0 {
		goto ct
	}
	gX = m.G1
	gY = Fn7771(m, 0, gX+756752, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[58]))) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gZ {
		g1 = gY
		goto cu
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = g0
	if g0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cv:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[58])))
	g1 = qT
cu:
	if g1 != 0 {
		goto ag
	}
ct:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto ag
	}
	l = gW
	k = b
	n = 1
	goto a
cq:
	gQ = d2 + 4
	if gQ != 0 {
		eN = eN + gM
		d2 = gQ
		goto cp
	}
	goto cr
f:
	qd = 1
	l = qd
	k = b
	n = qd
	goto a
ag:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV != 0 {
		goto f
	}
	eS = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[58])))
	g2 = Fn7771(m, qW, eS+756840, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59]))) = g2
	if g2 != 0 {
		goto cw
	}
	qX = m.Env.PyErr_Occurred(m)
	a = m.M
	if qX != 0 {
		goto f
	}
cw:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[60])))
	if qZ == 0 {
		goto cx
	}
	eT = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[49])))
	q1 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[61])))
	q2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[62])))
	q3 = m.Env.PyObject_SetAttr(m, q0, q1, q2)
	a = m.M
	if q3 < 0 {
		goto f
	}
cx:
	eU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eU == 0 {
		goto f
	}
	q4 = m.G1
	q5 = m.Env.PyDict_GetItemString(m, eU, q4+16696)
	a = m.M
	if q5 != 0 {
		goto cy
	}
	g3 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[49])))
	q7 = m.Env.PyDict_SetItemString(m, eU, g3+16696, q6)
	a = m.M
	if q7 < 0 {
		goto f
	}
cy:
	q8 = Fn7772(m)
	a = m.M
	if q8 < 0 {
		goto f
	}
	q9 = Fn7773(m)
	a = m.M
	if q9 < 0 {
		goto f
	}
	ra = Fn7774(m)
	a = m.M
	if ra < 0 {
		goto f
	}
	rb = Fn7775(m)
	a = m.M
	if rb < 0 {
		goto f
	}
	rc = Fn7776(m)
	a = m.M
	if rc < 0 {
		goto f
	}
	rd = Fn7777(m)
	a = m.M
	if rd < 0 {
		goto f
	}
	re = Fn7778(m)
	a = m.M
	if re < 0 {
		goto f
	}
	rf = Fn7779(m)
	a = m.M
	if rf < 0 {
		goto f
	}
	rg = Fn7780(m)
	a = m.M
	if rg < 0 {
		goto f
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[63])))
	eV = 0
	cc = Fn7781(m, ri, eV, eV)
	a = m.M
	if cc == eV {
		goto f
	}
	g4 = 0
	g5 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[50])))
	rk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[63])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, cc)
	a = m.M
	if g4 <= rl {
		goto cz
	}
	dB = 1
	dC = cc
	dD = g4
s:
	cP = 0
	A = dB
	z = dC
	B = cP
	C = cP
	D = cP
	E = dD
	F = cP
	G = cP
	H = cP
c:
	pV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pV {
		goto ah
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pW
	if pW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	f8 = 0
	if C == f8 {
		dE = A
		dF = B
		dG = D
		dH = E
		dI = F
		dJ = G
		dK = H
		dL = f8
		goto v
	}
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
	w = f8
b:
	pX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < pX {
		dE = o
		dF = p
		dG = r
		dH = s
		dI = t
		dJ = u
		dK = v
		dL = w
		goto v
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pY
	if pY != 0 {
		dE = o
		dF = p
		dG = r
		dH = s
		dI = t
		dJ = u
		dK = v
		dL = w
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dE = o
	dF = p
	dG = r
	dH = s
	dI = t
	dJ = u
	dK = v
	dL = w
v:
	if dF == 0 {
		dM = b
		dN = dE
		dO = dG
		dP = dH
		dQ = dI
		dR = dJ
		dS = dK
		dT = dL
		goto w
	}
	bW = dE
	bX = dF
	bY = dG
	bZ = dH
	b0 = dI
	b1 = dJ
	b2 = dK
	b3 = dL
t:
	pZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pZ {
		dM = b
		dN = bW
		dO = bY
		dP = bZ
		dQ = b0
		dR = b1
		dS = b2
		dT = b3
		goto w
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = p0
	if p0 != 0 {
		dM = b
		dN = bW
		dO = bY
		dP = bZ
		dQ = b0
		dR = b1
		dS = b2
		dT = b3
		goto w
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	dM = b
	dN = bW
	dO = bY
	dP = bZ
	dQ = b0
	dR = b1
	dS = b2
	dT = b3
w:
	if dR == 0 {
		b4 = dM
		b5 = dN
		b6 = dO
		b7 = dP
		b8 = dQ
		b9 = dS
		ca = dT
		goto x
	}
	ep = dM
	eq = dN
	er = dO
	es = dP
	et = dQ
	eu = dR
	ev = dS
	ew = dT
cA:
	p1 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < p1 {
		b4 = ep
		b5 = eq
		b6 = er
		b7 = es
		b8 = et
		b9 = ev
		ca = ew
		goto x
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = p2
	if p2 != 0 {
		b4 = ep
		b5 = eq
		b6 = er
		b7 = es
		b8 = et
		b9 = ev
		ca = ew
		goto x
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	b4 = ep
	b5 = eq
	b6 = er
	b7 = es
	b8 = et
	b9 = ev
	ca = ew
x:
	if b6 == 0 {
		goto y
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < p3 {
		goto y
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = p4
	if p4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
y:
	if b9 == 0 {
		goto z
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < p5 {
		goto z
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = p6
	if p6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
z:
	if b8 == 0 {
		goto A
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p7 {
		goto A
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = p8
	if p8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
A:
	if b7 == 0 {
		goto B
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < p9 {
		goto B
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qa
	if qa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	ex = 1
	if ca == 0 {
		l = ex
		k = b4
		n = b5
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qb {
		l = ex
		k = b4
		n = b5
		goto a
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qc
	if qc != 0 {
		l = ex
		k = b4
		n = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	l = ex
	k = b4
	n = b5
	goto a
cz:
	g6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g6 {
		goto ai
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g7
	if g7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ai:
	d4 = 0
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[64])))
	cd = Fn7781(m, rn, d4, d4)
	a = m.M
	if cd == 0 {
		l = 1
		k = b
		n = 2
		goto a
	}
	g8 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[50])))
	rp = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[64])))
	rq = m.Env.PyDict_SetItem(m, ro, rp, cd)
	a = m.M
	if !(0 <= rq) {
		dB = 2
		dC = cd
		dD = d4
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g9 {
		goto aj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ha
	if ha != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aj:
	hb = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rr
	d5 = 1
	rs = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[66])))
	by = Fn7781(m, rs, b+48, d5)
	a = m.M
	if by == 0 {
		l = d5
		k = b
		n = 3
		goto a
	}
	hc = 3
	rt = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[65])))
	ce = Fn7782(m, by, hd)
	a = m.M
	if ce == 0 {
		dB = hc
		dC = by
		dD = d4
		goto s
	}
	he = 0
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[50])))
	rw = m.Env.PyDict_SetItem(m, rv, hd, ce)
	a = m.M
	if rw < he {
		bS = hc
		bT = by
		bU = ce
		bV = he
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hf {
		goto ak
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hg
	if hg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hh {
		goto al
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hi
	if hi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	bd = m.G1
	Cb = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Cc
	rx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rx
	Cd = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Cd
	ry = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ry
	Ce = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ce
	rz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[74])))
	cf = Fn7781(m, rA, b+48, 11)
	a = m.M
	if cf != 0 {
		goto cB
	}
	l = d5
	k = b
	n = 4
	goto a
C:
	A = f0
	z = f1
	B = 0
	C = f2
	D = f3
	E = f4
	F = f5
	G = f6
	H = f7
	goto c
am:
	fZ = 0
	f0 = pQ
	f1 = pR
	f2 = pS
	f3 = fZ
	f4 = pT
	f5 = pU
	f6 = fZ
	f7 = fZ
	goto C
n:
	pQ = bS
	pR = bT
	pS = bU
	pT = 0
	pU = bV
	goto am
cB:
	bz = m.G1
	Cf = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Cg
	rB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rB
	Ch = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Ch
	rC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rC
	Ci = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ci
	rD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rD
	eW = 0
cC:
	hj = *(*int32)(unsafe.Add(a, uint32(b+48+eW)))
	cg = Fn7782(m, cf, hj)
	a = m.M
	if cg == 0 {
		goto an
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[50])))
	rG = m.Env.PyDict_SetItem(m, rF, hj, cg)
	a = m.M
	if rG < 0 {
		goto an
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hk {
		goto ao
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl
	if hl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ao:
	hm = eW + 4
	if hm != 44 {
		eW = hm
		goto cC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hn {
		goto ap
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ho
	if ho != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ap:
	eX = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[77])))
	aJ = Fn7781(m, rJ, b+48, 2)
	a = m.M
	if aJ != 0 {
		goto cD
	}
	l = d5
	k = b
	n = 6
	goto a
g:
	dB = aq
	dC = ar
	dD = 0
	goto s
k:
	pQ = a8
	pR = a9
	pS = ba
	pT = bb
	pU = 0
	goto am
m:
	fY = 0
	ep = b
	eq = bt
	er = bu
	es = fY
	et = fY
	eu = bv
	ev = bw
	ew = fY
	goto cA
e:
	pP = 0
	o = P
	p = Q
	q = R
	r = S
	s = pP
	t = T
	u = U
	v = V
	w = pP
	goto b
d:
	fX = 0
	P = I
	Q = J
	R = K
	S = fX
	T = fX
	U = L
	V = fX
	goto e
D:
	fW = 0
	bW = fR
	bX = fS
	bY = fW
	bZ = fW
	b0 = fW
	b1 = fT
	b2 = fU
	b3 = fV
	goto t
E:
	pO = 0
	o = 23
	p = e
	q = d
	r = fO
	s = pO
	t = fP
	u = f
	v = fQ
	w = pO
	goto b
F:
	fO = fM
	fP = 0
	fQ = fN
	goto E
aq:
	fO = bj
	fP = pN
	fQ = g
	goto E
ar:
	pM = 0
	P = pL
	Q = e
	R = d
	S = pM
	T = pM
	U = f
	V = g
	goto e
as:
	pK = 0
	A = cI
	z = W
	B = e
	C = d
	D = pK
	E = pJ
	F = pK
	G = f
	H = g
	goto c
at:
	pI = 0
	bW = pC
	bX = pD
	bY = pI
	bZ = pE
	b0 = pF
	b1 = pI
	b2 = pG
	b3 = pH
	goto t
au:
	pC = px
	pD = py
	pE = pz
	pF = pA
	pG = 0
	pH = pB
	goto at
h:
	pw = 0
	px = an
	py = ao
	pz = pw
	pA = pw
	pB = ap
	goto au
av:
	pv = 0
	bW = pp
	bX = pq
	bY = pv
	bZ = pr
	b0 = ps
	b1 = pt
	b2 = pv
	b3 = pu
	goto t
i:
	po = 0
	pp = at
	pq = au
	pr = po
	ps = po
	pt = av
	pu = aw
	goto av
o:
	fL = 0
	P = bO
	Q = bP
	R = bQ
	S = bR
	T = fL
	U = fL
	V = fL
	goto e
q:
	an = cN
	ao = cO
	ap = 0
	goto h
j:
	pn = 0
	pp = aF
	pq = aG
	pr = pn
	ps = aH
	pt = aI
	pu = pn
	goto av
u:
	fR = el
	fS = em
	fT = en
	fU = eo
	fV = 0
	goto D
G:
	pm = 0
	px = cL
	py = ah
	pz = pm
	pA = fK
	pB = pm
	goto au
r:
	I = 341
	J = dA
	K = aE
	L = 0
	goto d
an:
	a8 = 4
	a9 = cf
	ba = cg
	bb = 0
	goto k
cD:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[76])))
	d6 = 6
	hr = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[75])))
	ch = Fn7782(m, aJ, hr)
	a = m.M
	if ch == 0 {
		aq = d6
		ar = aJ
		goto g
	}
	hs = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[50])))
	rM = m.Env.PyDict_SetItem(m, rL, hr, ch)
	a = m.M
	if rM < hs {
		a8 = d6
		a9 = aJ
		ba = ch
		bb = hs
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ht {
		goto aw
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hu
	if hu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aw:
	ci = Fn7782(m, aJ, hq)
	a = m.M
	if ci == 0 {
		aq = d6
		ar = aJ
		goto g
	}
	hv = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[50])))
	rP = m.Env.PyDict_SetItem(m, rO, hq, ci)
	a = m.M
	if rP < hv {
		bS = d6
		bT = aJ
		bU = ci
		bV = hv
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hw {
		goto ax
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hx
	if hx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ax:
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hy {
		goto ay
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hz
	if hz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	hA = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rQ
	hB = 1
	rR = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[79])))
	bA = Fn7781(m, rR, b+48, hB)
	a = m.M
	if bA == 0 {
		l = hB
		k = b
		n = 7
		goto a
	}
	hC = 7
	rS = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[78])))
	cj = Fn7782(m, bA, hD)
	a = m.M
	if cj == 0 {
		aq = hC
		ar = bA
		goto g
	}
	hE = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[50])))
	rV = m.Env.PyDict_SetItem(m, rU, hD, cj)
	a = m.M
	if rV < hE {
		bS = hC
		bT = bA
		bU = cj
		bV = hE
		goto n
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hF {
		goto az
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hG
	if hG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
az:
	hH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hH {
		goto aA
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hI
	if hI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aA:
	hJ = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	hK = 1
	rX = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[81])))
	bB = Fn7781(m, rX, b+48, hK)
	a = m.M
	if bB == 0 {
		l = hK
		k = b
		n = 8
		goto a
	}
	hL = 8
	rY = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[80])))
	ck = Fn7782(m, bB, hM)
	a = m.M
	if ck == 0 {
		aq = hL
		ar = bB
		goto g
	}
	hN = 0
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[50])))
	r1 = m.Env.PyDict_SetItem(m, r0, hM, ck)
	a = m.M
	if r1 < hN {
		bS = hL
		bT = bB
		bU = ck
		bV = hN
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hQ {
		goto aC
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hR
	if hR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aC:
	hS = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r2
	cl = 1
	r3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[83])))
	bC = Fn7781(m, r3, b+48, cl)
	a = m.M
	if bC == 0 {
		l = cl
		k = b
		n = 9
		goto a
	}
	hT = 9
	r4 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[82])))
	cm = Fn7782(m, bC, hU)
	a = m.M
	if cm == 0 {
		aq = hT
		ar = bC
		goto g
	}
	hV = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[50])))
	r7 = m.Env.PyDict_SetItem(m, r6, hU, cm)
	a = m.M
	if r7 < hV {
		bS = hT
		bT = bC
		bU = cm
		bV = hV
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aD:
	hY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hY {
		goto aE
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hZ
	if hZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aE:
	cT = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[88])))
	aa = Fn7781(m, sc, b+48, 4)
	a = m.M
	if aa == 0 {
		l = cl
		k = b
		n = 10
		goto a
	}
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[87])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[86])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[85])))
	be = 10
	h3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[84])))
	cn = Fn7782(m, aa, h3)
	a = m.M
	if cn == 0 {
		aq = be
		ar = aa
		goto g
	}
	h4 = 0
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[50])))
	sf = m.Env.PyDict_SetItem(m, se, h3, cn)
	a = m.M
	if sf < h4 {
		a8 = be
		a9 = aa
		ba = cn
		bb = h4
		goto k
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h5 {
		goto aF
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = h6
	if h6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aF:
	co = Fn7782(m, aa, h2)
	a = m.M
	if co == 0 {
		aq = be
		ar = aa
		goto g
	}
	h7 = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[50])))
	si = m.Env.PyDict_SetItem(m, sh, h2, co)
	a = m.M
	if si < h7 {
		a8 = be
		a9 = aa
		ba = co
		bb = h7
		goto k
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h8 {
		goto aG
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h9
	if h9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aG:
	cp = Fn7782(m, aa, h1)
	a = m.M
	if cp == 0 {
		aq = be
		ar = aa
		goto g
	}
	ia = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[50])))
	sl = m.Env.PyDict_SetItem(m, sk, h1, cp)
	a = m.M
	if sl < ia {
		a8 = be
		a9 = aa
		ba = cp
		bb = ia
		goto k
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ib {
		goto aH
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aH:
	cq = Fn7782(m, aa, h0)
	a = m.M
	if cq == 0 {
		aq = be
		ar = aa
		goto g
	}
	id = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[50])))
	so = m.Env.PyDict_SetItem(m, sn, h0, cq)
	a = m.M
	if so < id {
		bS = be
		bT = aa
		bU = cq
		bV = id
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ie {
		goto aI
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ig
	if ig != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aI:
	ih = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ih {
		goto aJ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ii
	if ii != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	cU = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[93])))
	ab = Fn7781(m, st, b+48, 4)
	a = m.M
	if ab == 0 {
		l = cl
		k = b
		n = 11
		goto a
	}
	d8 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[92])))
	ik = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[91])))
	il = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[90])))
	bf = 11
	im = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[89])))
	cr = Fn7782(m, ab, im)
	a = m.M
	if cr == 0 {
		aq = bf
		ar = ab
		goto g
	}
	in = 0
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[50])))
	sw = m.Env.PyDict_SetItem(m, sv, im, cr)
	a = m.M
	if sw < in {
		a8 = bf
		a9 = ab
		ba = cr
		bb = in
		goto k
	}
	io = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < io {
		goto aK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ip
	if ip != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aK:
	cs = Fn7782(m, ab, il)
	a = m.M
	if cs == 0 {
		aq = bf
		ar = ab
		goto g
	}
	iq = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[50])))
	sz = m.Env.PyDict_SetItem(m, sy, il, cs)
	a = m.M
	if sz < iq {
		a8 = bf
		a9 = ab
		ba = cs
		bb = iq
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ir {
		goto aL
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = is
	if is != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aL:
	ct = Fn7782(m, ab, ik)
	a = m.M
	if ct == 0 {
		aq = bf
		ar = ab
		goto g
	}
	it = 0
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[50])))
	sC = m.Env.PyDict_SetItem(m, sB, ik, ct)
	a = m.M
	if sC < it {
		a8 = bf
		a9 = ab
		ba = ct
		bb = it
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto aM
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aM:
	cu = Fn7782(m, ab, ij)
	a = m.M
	if cu == 0 {
		aq = bf
		ar = ab
		goto g
	}
	iw = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[50])))
	sF = m.Env.PyDict_SetItem(m, sE, ij, cu)
	a = m.M
	if sF < iw {
		bS = bf
		bT = ab
		bU = cu
		bV = iw
		goto n
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ix {
		goto aN
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iy
	if iy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aN:
	iz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iz {
		goto aO
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iA
	if iA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[94])))
	ax = Fn7783(m, sH, b+52, -2147483648)
	a = m.M
	if ax == 0 {
		l = cl
		k = b
		n = 13
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	sJ = m.G25
	if sI != sJ {
		goto cE
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if iB <= 1073741823 {
		goto cF
	}
	bg = ax
H:
	eZ = 0
	iF = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[50])))
	sM = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[95])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, bg)
	a = m.M
	if eZ <= sN {
		goto cG
	}
	I = 13
	J = eZ
	K = bg
	L = 0
	goto d
aP:
	if 1073741823 < eY {
		bg = d9
		goto H
	}
	iE = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		bg = d9
		goto H
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bg = d9
	goto H
cE:
	iD = m.Env.PyObject_Str(m, ax)
	a = m.M
	if iD != 0 {
		goto cH
	}
	dB = 13
	dC = ax
	dD = 0
	goto s
cF:
	iC = iB + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iC
	eY = iC
	d9 = ax
	goto aP
cH:
	sK = *(*int32)(unsafe.Add(a, uint32(ax)))
	eY = sK
	d9 = iD
	goto aP
cG:
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aQ:
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[68])))
	as = Fn7784(m, sP)
	a = m.M
	if as == 0 {
		l = cl
		k = b
		n = 15
		goto a
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	aK = Fn7785(m, b+48, 1)
	a = m.M
	if aK == 0 {
		I = 15
		J = eZ
		K = as
		L = 0
		goto d
	}
	cv = 0
	cV = 15
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[69])))
	bh = Fn7784(m, sT)
	a = m.M
	if bh == cv {
		a8 = cV
		a9 = aK
		ba = as
		bb = cv
		goto k
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[97])))
	cw = Fn7784(m, sV)
	a = m.M
	if cw == 0 {
		ea = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = ea
		E = cv
		F = ea
		G = ea
		H = ea
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	sW = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sW
	cx = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cx == 0 {
		e0 = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = e0
		E = cv
		F = e0
		G = cw
		H = e0
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iI {
		goto aR
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iJ
	if iJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aR:
	cy = Fn7786(m, bh, cx)
	a = m.M
	if cy == 0 {
		e1 = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = cx
		E = cv
		F = e1
		G = e1
		H = e1
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iM {
		goto aT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iN
	if iN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	cz = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cz == 0 {
		e2 = 0
		f0 = cV
		f1 = aK
		f2 = as
		f3 = e2
		f4 = cv
		f5 = e2
		f6 = cy
		f7 = e2
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iO {
		goto aU
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iP
	if iP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iQ {
		goto aV
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iR
	if iR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aV:
	cA = Fn7786(m, as, cz)
	a = m.M
	if cA == 0 {
		bO = 15
		bP = 0
		bQ = as
		bR = cz
		goto o
	}
	iS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iS {
		goto aW
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iT
	if iT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aW:
	iU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iU {
		goto aX
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iV
	if iV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aX:
	eb = 0
	iW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[50])))
	sY = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[98])))
	sZ = m.Env.PyDict_SetItem(m, sX, sY, cA)
	a = m.M
	if !(eb <= sZ) {
		bt = 15
		bu = 0
		bv = cA
		bw = eb
		goto m
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aY:
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[73])))
	ad = Fn7784(m, s1)
	a = m.M
	if ad == 0 {
		l = 1
		k = b
		n = 16
		goto a
	}
	iZ = 16
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[84])))
	aj = Fn7784(m, s3)
	a = m.M
	if aj == 0 {
		bt = iZ
		bu = 0
		bv = ad
		bw = eb
		goto m
	}
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[70])))
	bD = Fn7784(m, s5)
	a = m.M
	if bD == 0 {
		bt = iZ
		bu = aj
		bv = ad
		bw = eb
		goto m
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[84])))
	cB = Fn7784(m, s7)
	a = m.M
	if cB == 0 {
		e3 = 0
		P = 16
		Q = e3
		R = bD
		S = aj
		T = e3
		U = ad
		V = e3
		goto e
	}
	aL = Fn7786(m, bD, cB)
	a = m.M
	if aL == 0 {
		e4 = 0
		f0 = 16
		f1 = cB
		f2 = bD
		f3 = aj
		f4 = e4
		f5 = e4
		f6 = ad
		f7 = e4
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i0 {
		goto aZ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i1
	if i1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aZ:
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto a0
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a0:
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[72])))
	bi = Fn7784(m, s9)
	a = m.M
	if bi == 0 {
		ec = 0
		bW = 16
		bX = aL
		bY = aj
		bZ = ec
		b0 = ec
		b1 = ad
		b2 = ec
		b3 = ec
		goto t
	}
	e5 = 0
	e6 = 16
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[84])))
	cC = Fn7784(m, tb)
	a = m.M
	if cC == 0 {
		e7 = 0
		A = e6
		z = bi
		B = aL
		C = e7
		D = aj
		E = e5
		F = e7
		G = ad
		H = e7
		goto c
	}
	tc = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cD == 0 {
		i4 = 0
		A = e6
		z = bi
		B = aL
		C = cC
		D = aj
		E = e5
		F = i4
		G = ad
		H = i4
		goto c
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto a1
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a1:
	cE = Fn7786(m, bi, cD)
	a = m.M
	if cE == 0 {
		i7 = 0
		A = e6
		z = bi
		B = aL
		C = i7
		D = aj
		E = e5
		F = i7
		G = ad
		H = cD
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i8 {
		goto a2
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i9
	if i9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a2:
	ja = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ja {
		goto a3
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jb
	if jb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	cF = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cF == 0 {
		jc = 0
		P = 16
		Q = aL
		R = cE
		S = aj
		T = jc
		U = ad
		V = jc
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jd {
		goto a4
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = je
	if je != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	jf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jf {
		goto a5
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jg
	if jg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	jh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jh {
		goto a6
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ji
	if ji != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a6:
	cG = Fn7786(m, ad, cF)
	a = m.M
	if cG == 0 {
		bt = 16
		bu = 0
		bv = ad
		bw = cF
		goto m
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jj {
		goto a7
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jk
	if jk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	jl = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jl {
		goto a8
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jm
	if jm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a8:
	ed = 0
	jn = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[50])))
	te = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[99])))
	tf = m.Env.PyDict_SetItem(m, td, te, cG)
	a = m.M
	if !(ed <= tf) {
		I = 16
		J = ed
		K = cG
		L = 0
		goto d
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jo {
		goto a9
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jp
	if jp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a9:
	tg = m.G26
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = th
	e8 = 1
	X = m.Env.PyTuple_FromArray(m, b+48, e8)
	a = m.M
	if X == 0 {
		l = e8
		k = b
		n = 19
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jq {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jq + 1
cI:
	ee = 19
	ak = Fn7787(m, X)
	a = m.M
	if ak == 0 {
		e9 = 0
		P = ee
		Q = ed
		R = X
		S = e9
		T = e9
		U = e9
		V = X
		goto e
	}
	jr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jr {
		goto ba
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = js
	if js != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ba:
	aM = Fn7788(m, ak)
	a = m.M
	if aM == 0 {
		I = ee
		J = ed
		K = X
		L = ak
		goto d
	}
	jt = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[100])))
	ti = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[101])))
	aQ = Fn7789(m, aM, ak, jv, jv, ti, jt)
	a = m.M
	if aQ == 0 {
		jw = 0
		P = ee
		Q = jw
		R = X
		S = jt
		T = jw
		U = ak
		V = aM
		goto e
	}
	if ak == X {
		goto cJ
	}
	jx = 0
	tj = m.G1
	tk = m.Env.PyDict_SetItemString(m, aQ, tj+79956, X)
	a = m.M
	if !(jx <= tk) {
		P = ee
		Q = aQ
		R = X
		S = jx
		T = 0
		U = ak
		V = aM
		goto e
	}
cJ:
	jy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jy {
		goto bb
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jz
	if jz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bb:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[100])))
	bE = Fn7790(m, aM, tm, ak, aQ)
	a = m.M
	if bE == 0 {
		fR = 19
		fS = aQ
		fT = ak
		fU = aM
		fV = 0
		goto D
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	jA = 0
	jB = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[50])))
	tp = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[100])))
	tq = m.Env.PyDict_SetItem(m, to, tp, bE)
	a = m.M
	if !(jA <= tq) {
		P = 19
		Q = aQ
		R = bE
		S = jA
		T = 0
		U = ak
		V = aM
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jC {
		goto bc
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jD
	if jD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bc:
	jE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jE {
		goto bd
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jF
	if jF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bd:
	jG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	jI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jI {
		goto bf
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jJ
	if jJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[80])))
	cH = Fn7784(m, ts)
	a = m.M
	if cH == 0 {
		l = e8
		k = b
		n = 23
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	jK = 23
	jL = 0
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		bt = jK
		bu = jL
		bv = cH
		bw = 0
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jM {
		goto bg
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jN
	if jN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bg:
	jO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jO {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = jO + 1
cK:
	e = Fn7787(m, Y)
	a = m.M
	if e == 0 {
		bt = jK
		bu = jL
		bv = Y
		bw = Y
		goto m
	}
	jP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jP {
		goto bh
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jQ
	if jQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bh:
	jR = 0
	jS = 23
	f = Fn7788(m, e)
	a = m.M
	if f == 0 {
		jT = 0
		pC = jS
		pD = e
		pE = jT
		pF = jT
		pG = Y
		pH = jR
		goto at
	}
	fa = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[96])))
	tt = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[101])))
	tu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[102])))
	d = Fn7789(m, f, e, jU, jU, tt, tu)
	a = m.M
	if d == 0 {
		fR = jS
		fS = e
		fT = f
		fU = Y
		fV = jR
		goto D
	}
	if e == Y {
		goto cL
	}
	jV = 0
	tv = m.G1
	tw = m.Env.PyDict_SetItemString(m, d, tv+79956, Y)
	a = m.M
	if !(jV <= tw) {
		P = 23
		Q = e
		R = d
		S = jV
		T = 0
		U = f
		V = Y
		goto e
	}
cL:
	jW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jW {
		goto bi
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jX
	if jX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bi:
	fb = 0
	g = m.Env.PyList_New(m, fb)
	a = m.M
	if g == 0 {
		fM = fb
		fN = 0
		goto F
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		fM = fb
		fN = g
		goto F
	}
	jY = 0
	jZ = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[103])))
	ty = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[104])))
	tz = m.Env.PyDict_SetItem(m, bj, tx, ty)
	a = m.M
	if tz < jY {
		pN = jY
		goto aq
	}
	tA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tB = m.G10
	tC = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[105])))
	if tA != tB {
		goto cM
	}
	tD = m.Env.PyDict_SetItem(m, d, j0, bj)
	a = m.M
	j1 = tD
cN:
	j2 = 0
	if j1 < j2 {
		pN = j2
		goto aq
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j3 {
		goto bj
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4
	if j4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bj:
	bk = 31
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		pL = bk
		goto ar
	}
	j5 = 0
	j6 = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[106])))
	tG = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[107])))
	tH = m.Env.PyDict_SetItem(m, O, tF, tG)
	a = m.M
	if tH < j5 {
		P = bk
		Q = e
		R = d
		S = O
		T = j5
		U = f
		V = g
		goto e
	}
	j7 = 0
	j8 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[108])))
	tJ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[109])))
	tK = m.Env.PyDict_SetItem(m, O, tI, tJ)
	a = m.M
	if tK < j7 {
		P = bk
		Q = e
		R = d
		S = O
		T = j7
		U = f
		V = g
		goto e
	}
	j9 = 0
	ka = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[110])))
	tM = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[109])))
	tN = m.Env.PyDict_SetItem(m, O, tL, tM)
	a = m.M
	if tN < j9 {
		P = bk
		Q = e
		R = d
		S = O
		T = j9
		U = f
		V = g
		goto e
	}
	kb = 0
	kc = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[111])))
	tP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[112])))
	tQ = m.Env.PyDict_SetItem(m, O, tO, tP)
	a = m.M
	if tQ < kb {
		P = bk
		Q = e
		R = d
		S = O
		T = kb
		U = f
		V = g
		goto e
	}
	kd = 0
	ke = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[113])))
	tS = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[97])))
	tT = m.Env.PyDict_SetItem(m, O, tR, tS)
	a = m.M
	if tT < kd {
		P = bk
		Q = e
		R = d
		S = O
		T = kd
		U = f
		V = g
		goto e
	}
	kf = 0
	kg = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[114])))
	tV = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[115])))
	tW = m.Env.PyDict_SetItem(m, O, tU, tV)
	a = m.M
	if tW < kf {
		P = bk
		Q = e
		R = d
		S = O
		T = kf
		U = f
		V = g
		goto e
	}
	fc = 0
	cW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[116])))
	tY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[101])))
	tZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[50])))
	t0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[117])))
	ae = Fn7791(m, cW+756448, fc, tX, tY, tZ, t0)
	a = m.M
	if ae == fc {
		P = bk
		Q = e
		R = d
		S = O
		T = fc
		U = f
		V = g
		goto e
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	t2 = m.Env.PyList_Append(m, g, ae)
	a = m.M
	fd = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[118])))
	kh = m.Env.PyObject_CallObject(m, t4, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = kh
	ki = 31
	if kh != 0 {
		goto cO
	}
	A = ki
	z = ae
	B = e
	C = d
	D = O
	E = fd
	F = 0
	G = f
	H = g
	goto c
cM:
	tE = m.Env.PyObject_SetItem(m, d, j0, bj)
	a = m.M
	j1 = tE
	goto cN
cO:
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[95])))
	kj = Fn7784(m, t6)
	a = m.M
	if kj == 0 {
		A = 33
		z = ae
		B = e
		C = d
		D = O
		E = fd
		F = 0
		G = f
		H = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = O
	t7 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(t7)+8)) = kj
	t8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = t8 + 4240
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX + 1
	if cX == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ua = m.G10
	ub = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[119])))
	if t9 != ua {
		goto cP
	}
	uc = m.Env.PyDict_SetItem(m, d, kk, ae)
	a = m.M
	kl = uc
cQ:
	km = 0
	if kl < km {
		bF = ki
		bG = ae
		bH = km
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kn {
		goto bk
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ko
	if ko != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cR
	}
	pL = 50
	goto ar
cP:
	ud = m.Env.PyObject_SetItem(m, d, kk, ae)
	a = m.M
	kl = ud
	goto cQ
cS:
	fg = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[120])))
	uK = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[121])))
	uL = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[101])))
	c = Fn7789(m, j, i, uJ, uK, uL, 0)
	a = m.M
	if c != 0 {
		goto cT
	}
	A = ef
	z = Z
	B = e
	C = d
	D = j
	E = 0
	F = i
	G = f
	H = g
	goto c
p:
	kP = 0
	A = bF
	z = bG
	B = e
	C = d
	D = kP
	E = kP
	F = bH
	G = f
	H = g
	goto c
cR:
	kp = 0
	cI = 50
	kq = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[122])))
	uf = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[123])))
	ug = m.Env.PyDict_SetItem(m, W, ue, uf)
	a = m.M
	if ug < kp {
		pJ = kp
		goto as
	}
	kr = 0
	ks = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[106])))
	ui = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[107])))
	uj = m.Env.PyDict_SetItem(m, W, uh, ui)
	a = m.M
	if uj < kr {
		pJ = kr
		goto as
	}
	kt = 0
	ku = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[108])))
	ul = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[109])))
	um = m.Env.PyDict_SetItem(m, W, uk, ul)
	a = m.M
	if um < kt {
		bF = cI
		bG = W
		bH = kt
		goto p
	}
	kv = 0
	kw = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[110])))
	uo = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[109])))
	up = m.Env.PyDict_SetItem(m, W, un, uo)
	a = m.M
	if up < kv {
		bF = cI
		bG = W
		bH = kv
		goto p
	}
	kx = 0
	ky = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[111])))
	ur = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[112])))
	us = m.Env.PyDict_SetItem(m, W, uq, ur)
	a = m.M
	if us < kx {
		bF = cI
		bG = W
		bH = kx
		goto p
	}
	kz = 0
	kA = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[114])))
	uu = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[123])))
	uv = m.Env.PyDict_SetItem(m, W, ut, uu)
	a = m.M
	if uv < kz {
		bF = cI
		bG = W
		bH = kz
		goto p
	}
	fe = 0
	cY = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	ux = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101])))
	uy = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[50])))
	uz = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	aN = Fn7791(m, cY+756464, fe, uw, ux, uy, uz)
	a = m.M
	if aN == fe {
		bF = cI
		bG = W
		bH = fe
		goto p
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	uB = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = ff
	kB = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < kB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = kB + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cZ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ + 1
	if cZ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	uC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uD = m.G10
	uE = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[127])))
	if uC != uD {
		goto cV
	}
	uF = m.Env.PyDict_SetItem(m, d, kC, aN)
	a = m.M
	kD = uF
cW:
	kE = 0
	if kE <= kD {
		goto cX
	}
	P = 50
	Q = e
	R = d
	S = aN
	T = kE
	U = f
	V = g
	goto e
cV:
	uG = m.Env.PyObject_SetItem(m, d, kC, aN)
	a = m.M
	kD = uG
	goto cW
cX:
	kF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kF {
		goto bl
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kG
	if kG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	kH = 82
	kI = 0
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[75])))
	cJ = Fn7784(m, uI)
	a = m.M
	if cJ == 0 {
		P = kH
		Q = e
		R = d
		S = 0
		T = kI
		U = f
		V = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		P = kH
		Q = e
		R = d
		S = cJ
		T = kI
		U = f
		V = g
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bm:
	kL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kL {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kL + 1
cY:
	ef = 82
	i = Fn7787(m, Z)
	a = m.M
	if i == 0 {
		kM = 0
		A = ef
		z = Z
		B = e
		C = d
		D = Z
		E = kM
		F = kM
		G = f
		H = g
		goto c
	}
	kN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bn:
	j = Fn7788(m, i)
	a = m.M
	if j != 0 {
		goto cS
	}
	bF = ef
	bG = Z
	bH = i
	goto p
cT:
	if i == Z {
		goto cZ
	}
	uM = m.G1
	uN = m.Env.PyDict_SetItemString(m, c, uM+79956, Z)
	a = m.M
	if uN < 0 {
		A = ef
		z = Z
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
cZ:
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kQ {
		goto bo
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kR
	if kR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bo:
	N = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if N == 0 {
		o = 82
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	aO = 82
	kS = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[128])))
	uP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[129])))
	uQ = m.Env.PyDict_SetItem(m, N, uO, uP)
	a = m.M
	if uQ < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kT = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[130])))
	uS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[107])))
	uT = m.Env.PyDict_SetItem(m, N, uR, uS)
	a = m.M
	if uT < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kU = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[131])))
	uV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[109])))
	uW = m.Env.PyDict_SetItem(m, N, uU, uV)
	a = m.M
	if uW < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kV = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[132])))
	uY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[109])))
	uZ = m.Env.PyDict_SetItem(m, N, uX, uY)
	a = m.M
	if uZ < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kW = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[133])))
	u1 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[112])))
	u2 = m.Env.PyDict_SetItem(m, N, u0, u1)
	a = m.M
	if u2 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kX = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[134])))
	u4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[135])))
	u5 = m.Env.PyDict_SetItem(m, N, u3, u4)
	a = m.M
	if u5 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kY = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[136])))
	u7 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[76])))
	u8 = m.Env.PyDict_SetItem(m, N, u6, u7)
	a = m.M
	if u8 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kZ = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[137])))
	va = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[135])))
	vb = m.Env.PyDict_SetItem(m, N, u9, va)
	a = m.M
	if vb < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	k0 = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[138])))
	vd = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[135])))
	ve = m.Env.PyDict_SetItem(m, N, vc, vd)
	a = m.M
	if ve < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vg = m.G10
	vh = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[105])))
	if vf != vg {
		goto c0
	}
	vi = m.Env.PyDict_SetItem(m, c, k1, N)
	a = m.M
	k2 = vi
c1:
	if k2 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k3 {
		goto bp
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k4
	if k4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bp:
	vk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vl = m.G10
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[139])))
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[128])))
	if vk != vl {
		goto c2
	}
	vm = m.Env.PyDict_SetItem(m, c, k7, k6)
	a = m.M
	k8 = vm
c3:
	k9 = 0
	if k9 <= k8 {
		goto c4
	}
	o = 83
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = k9
	goto b
c0:
	vj = m.Env.PyObject_SetItem(m, c, k1, N)
	a = m.M
	k2 = vj
	goto c1
c2:
	vn = m.Env.PyObject_SetItem(m, c, k7, k6)
	a = m.M
	k8 = vn
	goto c3
c4:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vp = m.G10
	vq = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[130])))
	if vo != vp {
		goto c5
	}
	vr = m.G5
	vs = m.Env.PyDict_SetItem(m, c, la, vr)
	a = m.M
	lb = vs
c6:
	lc = 0
	if lc <= lb {
		goto c7
	}
	o = 84
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = lc
	goto b
c5:
	vt = m.G5
	vu = m.Env.PyObject_SetItem(m, c, la, vt)
	a = m.M
	lb = vu
	goto c6
c7:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vw = m.G10
	vx = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[131])))
	if vv != vw {
		goto c8
	}
	vy = m.G5
	vz = m.Env.PyDict_SetItem(m, c, ld, vy)
	a = m.M
	le = vz
c9:
	lf = 0
	if lf <= le {
		goto da
	}
	o = 85
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = lf
	goto b
c8:
	vA = m.G5
	vB = m.Env.PyObject_SetItem(m, c, ld, vA)
	a = m.M
	le = vB
	goto c9
da:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vD = m.G10
	vE = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[132])))
	if vC != vD {
		goto db
	}
	vF = m.G5
	vG = m.Env.PyDict_SetItem(m, c, lg, vF)
	a = m.M
	lh = vG
dc:
	li = 0
	if li <= lh {
		goto dd
	}
	o = 86
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = li
	goto b
db:
	vH = m.G5
	vI = m.Env.PyObject_SetItem(m, c, lg, vH)
	a = m.M
	lh = vI
	goto dc
dd:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vK = m.G10
	vL = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[133])))
	if vJ != vK {
		goto de
	}
	vM = m.G5
	vN = m.Env.PyDict_SetItem(m, c, lj, vM)
	a = m.M
	lk = vN
df:
	ll = 0
	if ll <= lk {
		goto dg
	}
	o = 87
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = ll
	goto b
de:
	vO = m.G5
	vP = m.Env.PyObject_SetItem(m, c, lj, vO)
	a = m.M
	lk = vP
	goto df
dg:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vR = m.G10
	vS = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[134])))
	if vQ != vR {
		goto dh
	}
	vT = m.G12
	vU = m.Env.PyDict_SetItem(m, c, lm, vT)
	a = m.M
	ln = vU
di:
	fh = 0
	if fh <= ln {
		goto dj
	}
	o = 88
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = fh
	goto b
dh:
	vV = m.G12
	vW = m.Env.PyObject_SetItem(m, c, lm, vV)
	a = m.M
	ln = vW
	goto di
dj:
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[76])))
	bl = Fn7784(m, vY)
	a = m.M
	if bl == 0 {
		o = 89
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = fh
		goto b
	}
	vZ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[140])))
	v0 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if lp == 0 {
		goto dk
	}
	v1 = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, bl, lo)
	a = m.M
	bm = v1
dl:
	if bm != 0 {
		goto dm
	}
	A = 89
	z = bl
	B = e
	C = d
	D = j
	E = c
	F = i
	G = f
	H = g
	goto c
dk:
	v2 = m.Env.PyObject_GetAttr(m, bl, lo)
	a = m.M
	bm = v2
	goto dl
dm:
	lq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lq {
		goto bq
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lr
	if lr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bq:
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v4 = m.G10
	v5 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[136])))
	if v3 != v4 {
		goto dn
	}
	v6 = m.Env.PyDict_SetItem(m, c, ls, bm)
	a = m.M
	lt = v6
do:
	if 0 <= lt {
		goto dp
	}
	o = 89
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bm
	goto b
dn:
	v7 = m.Env.PyObject_SetItem(m, c, ls, bm)
	a = m.M
	lt = v7
	goto do
dp:
	lu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lu {
		goto br
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lv
	if lv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
br:
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v9 = m.G10
	wa = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[137])))
	if v8 != v9 {
		goto dq
	}
	wb = m.G12
	wc = m.Env.PyDict_SetItem(m, c, lw, wb)
	a = m.M
	lx = wc
dr:
	ly = 0
	if ly <= lx {
		goto ds
	}
	o = 90
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = ly
	goto b
dq:
	wd = m.G12
	we = m.Env.PyObject_SetItem(m, c, lw, wd)
	a = m.M
	lx = we
	goto dr
ds:
	wf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wg = m.G10
	wh = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[138])))
	if wf != wg {
		goto dt
	}
	wi = m.G11
	wj = m.Env.PyDict_SetItem(m, c, lz, wi)
	a = m.M
	lA = wj
du:
	fi = 0
	if fi <= lA {
		goto dv
	}
	o = 91
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = fi
	goto b
dt:
	wk = m.G11
	wl = m.Env.PyObject_SetItem(m, c, lz, wk)
	a = m.M
	lA = wl
	goto du
dv:
	eg = 93
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = fi
		goto b
	}
	lB = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[141])))
	wn = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[78])))
	wo = m.Env.PyDict_SetItem(m, ay, wm, wn)
	a = m.M
	if !(0 <= wo) {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	lC = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[114])))
	wq = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[115])))
	wr = m.Env.PyDict_SetItem(m, ay, wp, wq)
	a = m.M
	if !(0 <= wr) {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	c0 = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[142])))
	wt = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[101])))
	wu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[50])))
	wv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[143])))
	bn = Fn7791(m, c0+756480, 2, ws, wt, wu, wv)
	a = m.M
	if bn == 0 {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = ay
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1 + 1
	if c1 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	bI = Fn7793(m, bn)
	a = m.M
	if bI == 0 {
		A = 93
		z = bn
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lD {
		goto bs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lE
	if lE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bs:
	wx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wy = m.G10
	wz = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[144])))
	if wx != wy {
		goto dw
	}
	wA = m.Env.PyDict_SetItem(m, c, lF, bI)
	a = m.M
	lG = wA
dx:
	if 0 <= lG {
		goto dy
	}
	o = 93
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bI
	goto b
dw:
	wB = m.Env.PyObject_SetItem(m, c, lF, bI)
	a = m.M
	lG = wB
	goto dx
dy:
	lH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lH {
		goto bt
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lI
	if lI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bt:
	cK = 121
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	lJ = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[145])))
	wD = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[98])))
	wE = m.Env.PyDict_SetItem(m, af, wC, wD)
	a = m.M
	if wE < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lK = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[146])))
	wG = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[98])))
	wH = m.Env.PyDict_SetItem(m, af, wF, wG)
	a = m.M
	if wH < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lL = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[147])))
	wJ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[98])))
	wK = m.Env.PyDict_SetItem(m, af, wI, wJ)
	a = m.M
	if wK < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lM = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[114])))
	wM = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[148])))
	wN = m.Env.PyDict_SetItem(m, af, wL, wM)
	a = m.M
	if wN < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	c2 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[149])))
	wP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[101])))
	wQ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[50])))
	wR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[150])))
	bo = Fn7791(m, c2+756496, 2, wO, wP, wQ, wR)
	a = m.M
	if bo == 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = af
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c3 + 1
	if c3 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c3
	if c3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	bJ = Fn7793(m, bo)
	a = m.M
	if bJ == 0 {
		A = 121
		z = bo
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lN {
		goto bu
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lO
	if lO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bu:
	wT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wU = m.G10
	wV = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[151])))
	if wT != wU {
		goto dz
	}
	wW = m.Env.PyDict_SetItem(m, c, lP, bJ)
	a = m.M
	lQ = wW
dA:
	if 0 <= lQ {
		goto dB
	}
	o = 121
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bJ
	goto b
dz:
	wX = m.Env.PyObject_SetItem(m, c, lP, bJ)
	a = m.M
	lQ = wX
	goto dA
dB:
	lR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lR {
		goto bv
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lS
	if lS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bv:
	c4 = 130
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	lT = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[152])))
	wZ = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[129])))
	w0 = m.Env.PyDict_SetItem(m, al, wY, wZ)
	a = m.M
	if w0 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	lU = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[153])))
	w2 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[129])))
	w3 = m.Env.PyDict_SetItem(m, al, w1, w2)
	a = m.M
	if w3 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	lV = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[114])))
	w5 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[97])))
	w6 = m.Env.PyDict_SetItem(m, al, w4, w5)
	a = m.M
	if w6 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	c5 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[154])))
	w8 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[101])))
	w9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[50])))
	xa = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[155])))
	bp = Fn7791(m, c5+756512, 2, w7, w8, w9, xa)
	a = m.M
	if bp == 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = al
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
	if c6 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	bK = Fn7793(m, bp)
	a = m.M
	if bK == 0 {
		A = 130
		z = bp
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lW {
		goto bw
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lX
	if lX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bw:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xd = m.G10
	xe = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[156])))
	if xc != xd {
		goto dC
	}
	xf = m.Env.PyDict_SetItem(m, c, lY, bK)
	a = m.M
	lZ = xf
dD:
	if 0 <= lZ {
		goto dE
	}
	o = 130
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bK
	goto b
dC:
	xg = m.Env.PyObject_SetItem(m, c, lY, bK)
	a = m.M
	lZ = xg
	goto dD
dE:
	l1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < l1 {
		goto bx
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = l2
	if l2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bx:
	l3 = 82
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[120])))
	bq = Fn7790(m, j, xi, i, c)
	a = m.M
	if bq == 0 {
		o = l3
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xl = m.G10
	xm = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[120])))
	if xk != xl {
		goto dF
	}
	xn = m.Env.PyDict_SetItem(m, d, l4, bq)
	a = m.M
	l5 = xn
dG:
	if l5 < 0 {
		o = l3
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = bq
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l6 {
		goto by
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l7
	if l7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l8 {
		goto bz
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l9
	if l9 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bz:
	ma = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ma {
		goto bA
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mb
	if mb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bA:
	mc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mc {
		goto bB
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = md
	if md != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[96])))
	br = Fn7790(m, f, xq, e, d)
	a = m.M
	if br != 0 {
		goto dH
	}
	fM = 0
	fN = g
	goto F
dF:
	xo = m.Env.PyObject_SetItem(m, d, l4, bq)
	a = m.M
	l5 = xo
	goto dG
dH:
	xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Fn7794(m, g, br)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < me {
		goto bC
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mf
	if mf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bC:
	mg = 0
	mh = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[50])))
	xt = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[96])))
	xu = m.Env.PyDict_SetItem(m, xs, xt, br)
	a = m.M
	if !(mg <= xu) {
		fO = mg
		fP = br
		fQ = 0
		goto E
	}
	mi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mi {
		goto bD
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mj
	if mj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bD:
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mk {
		goto bE
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ml
	if ml != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	mm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mm {
		goto bF
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mn
	if mn != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bF:
	mo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mo {
		goto bG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mp
	if mp != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bG:
	c7 = 1
	mq = 0
	fj = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[53])))
	mr = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[157])))
	xw = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[101])))
	x = Fn7789(m, mq, xv, mr, mr, xw, mq)
	a = m.M
	if x == 0 {
		l = c7
		k = b
		n = 138
		goto a
	}
	xx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xy = m.G10
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[158])))
	mu = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[159])))
	if xx != xy {
		goto dI
	}
	xz = m.Env.PyDict_SetItem(m, x, mu, mt)
	a = m.M
	mv = xz
dJ:
	fk = 0
	if fk <= mv {
		goto dK
	}
	an = 139
	ao = x
	ap = fk
	goto h
dI:
	xA = m.Env.PyObject_SetItem(m, x, mu, mt)
	a = m.M
	mv = xA
	goto dJ
dK:
	fl = 141
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		an = fl
		ao = x
		ap = fk
		goto h
	}
	mw = 0
	mx = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[122])))
	xC = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[123])))
	xD = m.Env.PyDict_SetItem(m, aR, xB, xC)
	a = m.M
	if xD < mw {
		at = fl
		au = x
		av = aR
		aw = mw
		goto i
	}
	fm = 0
	c8 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[160])))
	xF = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[101])))
	xG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[50])))
	xH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[161])))
	aS = Fn7791(m, c8+756528, fm, xE, xF, xG, xH)
	a = m.M
	if aS == fm {
		aF = fl
		aG = x
		aH = fm
		aI = aR
		goto j
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = aR
	c9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c9 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9 + 1
	if c9 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9
	if c9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	xJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xK = m.G10
	xL = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[119])))
	if xJ != xK {
		goto dL
	}
	xM = m.Env.PyDict_SetItem(m, x, my, aS)
	a = m.M
	mz = xM
dM:
	mA = 0
	if mA <= mz {
		goto dN
	}
	I = 141
	J = x
	K = aS
	L = mA
	goto d
dL:
	xN = m.Env.PyObject_SetItem(m, x, my, aS)
	a = m.M
	mz = xN
	goto dM
dN:
	mB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mB {
		goto bH
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mC
	if mC != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bH:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		an = 144
		ao = x
		ap = 0
		goto h
	}
	mD = 0
	fn = 144
	mE = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[162])))
	xP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[96])))
	xQ = m.Env.PyDict_SetItem(m, az, xO, xP)
	a = m.M
	if xQ < mD {
		I = fn
		J = x
		K = az
		L = mD
		goto d
	}
	mF = 0
	mG = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[114])))
	xS = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[123])))
	xT = m.Env.PyDict_SetItem(m, az, xR, xS)
	a = m.M
	if xT < mF {
		I = fn
		J = x
		K = az
		L = mF
		goto d
	}
	fo = 0
	da = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[163])))
	xV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[101])))
	xW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[50])))
	xX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[164])))
	aT = Fn7791(m, da+756544, fo, xU, xV, xW, xX)
	a = m.M
	if aT == fo {
		bO = fn
		bP = x
		bQ = az
		bR = fo
		goto o
	}
	xY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = az
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
	if db == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	xZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	x0 = m.G10
	x1 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[165])))
	if xZ != x0 {
		goto dO
	}
	x2 = m.Env.PyDict_SetItem(m, x, mH, aT)
	a = m.M
	mI = x2
dP:
	mJ = 0
	if mJ <= mI {
		goto dQ
	}
	at = 144
	au = x
	av = aT
	aw = mJ
	goto i
dO:
	x3 = m.Env.PyObject_SetItem(m, x, mH, aT)
	a = m.M
	mI = x3
	goto dP
dQ:
	mK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mK {
		goto bI
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mL
	if mL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bI:
	fp = 147
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		cN = fp
		cO = x
		goto q
	}
	mM = 0
	mN = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[114])))
	x5 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[129])))
	x6 = m.Env.PyDict_SetItem(m, aU, x4, x5)
	a = m.M
	if x6 < mM {
		at = fp
		au = x
		av = aU
		aw = mM
		goto i
	}
	fq = 0
	dc = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[166])))
	x8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[101])))
	x9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[50])))
	ya = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[167])))
	aV = Fn7791(m, dc+756560, fq, x7, x8, x9, ya)
	a = m.M
	if aV == fq {
		aF = fp
		aG = x
		aH = fq
		aI = aU
		goto j
	}
	yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = aU
	dd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dd {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dd + 1
	if dd == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dd
	if dd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	yc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	yd = m.G10
	ye = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[168])))
	if yc != yd {
		goto dR
	}
	yf = m.Env.PyDict_SetItem(m, x, mO, aV)
	a = m.M
	mP = yf
dS:
	mQ = 0
	if mQ <= mP {
		goto dT
	}
	I = 147
	J = x
	K = aV
	L = mQ
	goto d
dR:
	yg = m.Env.PyObject_SetItem(m, x, mO, aV)
	a = m.M
	mP = yg
	goto dS
dT:
	mR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mR {
		goto bJ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mS
	if mS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	mT = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[53])))
	yi = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[157])))
	yj = m.G8
	bL = Fn7790(m, yj, yi, yh, x)
	a = m.M
	if bL == 0 {
		an = 138
		ao = x
		ap = 0
		goto h
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	mU = 0
	mV = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[50])))
	ym = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[157])))
	yn = m.Env.PyDict_SetItem(m, yl, ym, bL)
	a = m.M
	if !(mU <= yn) {
		I = 138
		J = x
		K = bL
		L = mU
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mW {
		goto bK
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mX
	if mX != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bK:
	mY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mY {
		goto bL
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mZ
	if mZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bL:
	m0 = 0
	fr = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[53])))
	m1 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[169])))
	yp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[101])))
	h = Fn7789(m, m0, yo, m1, m1, yp, m0)
	a = m.M
	if h == 0 {
		l = c7
		k = b
		n = 151
		goto a
	}
	yq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yr = m.G10
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[170])))
	m4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[159])))
	if yq != yr {
		goto dU
	}
	ys = m.Env.PyDict_SetItem(m, h, m4, m3)
	a = m.M
	m5 = ys
dV:
	fs = 0
	if fs <= m5 {
		goto dW
	}
	an = 152
	ao = h
	ap = fs
	goto h
dU:
	yt = m.Env.PyObject_SetItem(m, h, m4, m3)
	a = m.M
	m5 = yt
	goto dV
dW:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		an = 154
		ao = h
		ap = fs
		goto h
	}
	m6 = 0
	de = 154
	m7 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[130])))
	yv = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[107])))
	yw = m.Env.PyDict_SetItem(m, ag, yu, yv)
	a = m.M
	if yw < m6 {
		I = de
		J = h
		K = ag
		L = m6
		goto d
	}
	m8 = 0
	m9 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[131])))
	yy = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[109])))
	yz = m.Env.PyDict_SetItem(m, ag, yx, yy)
	a = m.M
	if yz < m8 {
		I = de
		J = h
		K = ag
		L = m8
		goto d
	}
	na = 0
	nb = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[132])))
	yB = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[109])))
	yC = m.Env.PyDict_SetItem(m, ag, yA, yB)
	a = m.M
	if yC < na {
		I = de
		J = h
		K = ag
		L = na
		goto d
	}
	nc = 0
	nd = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[171])))
	yE = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[172])))
	yF = m.Env.PyDict_SetItem(m, ag, yD, yE)
	a = m.M
	if yF < nc {
		I = de
		J = h
		K = ag
		L = nc
		goto d
	}
	ft = 0
	df = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[173])))
	yH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[101])))
	yI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[50])))
	yJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[174])))
	aP = Fn7791(m, df+756576, ft, yG, yH, yI, yJ)
	a = m.M
	if aP == ft {
		bO = de
		bP = h
		bQ = ag
		bR = ft
		goto o
	}
	yK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	yL = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = fu
	ne = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ne {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ne + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = ag
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg + 1
	if dg == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	yM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yN = m.G10
	yO = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[119])))
	if yM != yN {
		goto dY
	}
	yP = m.Env.PyDict_SetItem(m, h, nf, aP)
	a = m.M
	ng = yP
dZ:
	nh = 0
	if nh <= ng {
		goto d0
	}
	at = 154
	au = h
	av = aP
	aw = nh
	goto i
dY:
	yQ = m.Env.PyObject_SetItem(m, h, nf, aP)
	a = m.M
	ng = yQ
	goto dZ
d0:
	ni = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ni {
		goto bM
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nj
	if nj != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bM:
	eh = 166
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		cN = eh
		cO = h
		goto q
	}
	nk = 0
	nl = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[162])))
	yS = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[96])))
	yT = m.Env.PyDict_SetItem(m, aA, yR, yS)
	a = m.M
	if yT < nk {
		at = eh
		au = h
		av = aA
		aw = nk
		goto i
	}
	nm = 0
	nn = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[114])))
	yV = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[123])))
	yW = m.Env.PyDict_SetItem(m, aA, yU, yV)
	a = m.M
	if yW < nm {
		at = eh
		au = h
		av = aA
		aw = nm
		goto i
	}
	fv = 0
	dh = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[176])))
	yY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[101])))
	yZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[50])))
	y0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[177])))
	aW = Fn7791(m, dh+756592, fv, yX, yY, yZ, y0)
	a = m.M
	if aW == fv {
		aF = eh
		aG = h
		aH = fv
		aI = aA
		goto j
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = aA
	di = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < di {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = di + 1
	if di == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	y2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y3 = m.G10
	y4 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[165])))
	if y2 != y3 {
		goto d1
	}
	y5 = m.Env.PyDict_SetItem(m, h, no, aW)
	a = m.M
	np = y5
d2:
	nq = 0
	if nq <= np {
		goto d3
	}
	I = 166
	J = h
	K = aW
	L = nq
	goto d
d1:
	y6 = m.Env.PyObject_SetItem(m, h, no, aW)
	a = m.M
	np = y6
	goto d2
d3:
	nr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nr {
		goto bN
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ns
	if ns != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bN:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		an = 213
		ao = h
		ap = 0
		goto h
	}
	nt = 0
	fw = 213
	nu = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[138])))
	y8 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[135])))
	y9 = m.Env.PyDict_SetItem(m, aB, y7, y8)
	a = m.M
	if y9 < nt {
		I = fw
		J = h
		K = aB
		L = nt
		goto d
	}
	nv = 0
	nw = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[114])))
	zb = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[178])))
	zc = m.Env.PyDict_SetItem(m, aB, za, zb)
	a = m.M
	if zc < nv {
		I = fw
		J = h
		K = aB
		L = nv
		goto d
	}
	fx = 0
	dj = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[179])))
	ze = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[101])))
	zf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[50])))
	zg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[180])))
	aX = Fn7791(m, dj+756608, fx, zd, ze, zf, zg)
	a = m.M
	if aX == fx {
		bO = fw
		bP = h
		bQ = aB
		bR = fx
		goto o
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aB
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dk {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk + 1
	if dk == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	zi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zj = m.G10
	zk = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[181])))
	if zi != zj {
		goto d4
	}
	zl = m.Env.PyDict_SetItem(m, h, nx, aX)
	a = m.M
	ny = zl
d5:
	nz = 0
	if nz <= ny {
		goto d6
	}
	at = 213
	au = h
	av = aX
	aw = nz
	goto i
d4:
	zm = m.Env.PyObject_SetItem(m, h, nx, aX)
	a = m.M
	ny = zm
	goto d5
d6:
	nA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nA {
		goto bO
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nB
	if nB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bO:
	ei = 231
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cN = ei
		cO = h
		goto q
	}
	nC = 0
	nD = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[141])))
	zo = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[78])))
	zp = m.Env.PyDict_SetItem(m, aC, zn, zo)
	a = m.M
	if zp < nC {
		at = ei
		au = h
		av = aC
		aw = nC
		goto i
	}
	nE = 0
	nF = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[114])))
	zr = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[182])))
	zs = m.Env.PyDict_SetItem(m, aC, zq, zr)
	a = m.M
	if zs < nE {
		at = ei
		au = h
		av = aC
		aw = nE
		goto i
	}
	fy = 0
	dl = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[183])))
	zu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[101])))
	zv = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[50])))
	zw = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[184])))
	aY = Fn7791(m, dl+756624, fy, zt, zu, zv, zw)
	a = m.M
	if aY == fy {
		aF = ei
		aG = h
		aH = fy
		aI = aC
		goto j
	}
	zx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aC
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm + 1
	if dm == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	zy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zz = m.G10
	zA = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[185])))
	if zy != zz {
		goto d7
	}
	zB = m.Env.PyDict_SetItem(m, h, nG, aY)
	a = m.M
	nH = zB
d8:
	nI = 0
	if nI <= nH {
		goto d9
	}
	I = 231
	J = h
	K = aY
	L = nI
	goto d
d7:
	zC = m.Env.PyObject_SetItem(m, h, nG, aY)
	a = m.M
	nH = zC
	goto d8
d9:
	nJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nJ {
		goto bP
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nK
	if nK != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bP:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		an = 247
		ao = h
		ap = 0
		goto h
	}
	nL = 0
	ej = 247
	nM = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[141])))
	zE = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[78])))
	zF = m.Env.PyDict_SetItem(m, am, zD, zE)
	a = m.M
	if zF < nL {
		I = ej
		J = h
		K = am
		L = nL
		goto d
	}
	nN = 0
	nO = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[186])))
	zH = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[187])))
	zI = m.Env.PyDict_SetItem(m, am, zG, zH)
	a = m.M
	if zI < nN {
		I = ej
		J = h
		K = am
		L = nN
		goto d
	}
	nP = 0
	nQ = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[114])))
	zK = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[123])))
	zL = m.Env.PyDict_SetItem(m, am, zJ, zK)
	a = m.M
	if zL < nP {
		I = ej
		J = h
		K = am
		L = nP
		goto d
	}
	fz = 0
	dn = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[188])))
	zN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[101])))
	zO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	zP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[189])))
	aZ = Fn7791(m, dn+756640, fz, zM, zN, zO, zP)
	a = m.M
	if aZ == fz {
		bO = ej
		bP = h
		bQ = am
		bR = fz
		goto o
	}
	zQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = am
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
	if do == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	zR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zS = m.G10
	zT = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[190])))
	if zR != zS {
		goto ea
	}
	zU = m.Env.PyDict_SetItem(m, h, nR, aZ)
	a = m.M
	nS = zU
eb:
	nT = 0
	if nT <= nS {
		goto ec
	}
	at = 247
	au = h
	av = aZ
	aw = nT
	goto i
ea:
	zV = m.Env.PyObject_SetItem(m, h, nR, aZ)
	a = m.M
	nS = zV
	goto eb
ec:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nU {
		goto bQ
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV
	if nV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bQ:
	fA = 268
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		cN = fA
		cO = h
		goto q
	}
	nW = 0
	nX = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[114])))
	zX = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[129])))
	zY = m.Env.PyDict_SetItem(m, a0, zW, zX)
	a = m.M
	if zY < nW {
		aF = fA
		aG = h
		aH = nW
		aI = a0
		goto j
	}
	fB = 0
	dp = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[191])))
	z0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[101])))
	z1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[50])))
	z2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[192])))
	a1 = Fn7791(m, dp+756656, fB, zZ, z0, z1, z2)
	a = m.M
	if a1 == fB {
		el = fA
		em = h
		en = a0
		eo = fB
		goto u
	}
	z3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq + 1
	if dq == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq
	if dq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	z4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z5 = m.G10
	z6 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[168])))
	if z4 != z5 {
		goto ed
	}
	z7 = m.Env.PyDict_SetItem(m, h, nY, a1)
	a = m.M
	nZ = z7
ee:
	n0 = 0
	if n0 <= nZ {
		goto ef
	}
	I = 268
	J = h
	K = a1
	L = n0
	goto d
ed:
	z8 = m.Env.PyObject_SetItem(m, h, nY, a1)
	a = m.M
	nZ = z8
	goto ee
ef:
	n1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n1 {
		goto bR
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n2
	if n2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bR:
	n3 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[53])))
	Aa = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[169])))
	Ab = m.G8
	bM = Fn7790(m, Ab, Aa, z9, h)
	a = m.M
	if bM == 0 {
		an = 151
		ao = h
		ap = 0
		goto h
	}
	Ac = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	n4 = 0
	n5 = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[50])))
	Ae = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[169])))
	Af = m.Env.PyDict_SetItem(m, Ad, Ae, bM)
	a = m.M
	if !(n4 <= Af) {
		I = 151
		J = h
		K = bM
		L = n4
		goto d
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < n6 {
		goto bS
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = n7
	if n7 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bS:
	n8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n8 {
		goto bT
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n9
	if n9 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bT:
	oa = 0
	fC = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[53])))
	ob = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[193])))
	Ah = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[101])))
	y = Fn7789(m, oa, Ag, ob, ob, Ah, oa)
	a = m.M
	if y == 0 {
		l = c7
		k = b
		n = 275
		goto a
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Aj = m.G10
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[194])))
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[159])))
	if Ai != Aj {
		goto eg
	}
	Ak = m.Env.PyDict_SetItem(m, y, oe, od)
	a = m.M
	of = Ak
eh:
	fD = 0
	if fD <= of {
		goto ei
	}
	an = 276
	ao = y
	ap = fD
	goto h
eg:
	Al = m.Env.PyObject_SetItem(m, y, oe, od)
	a = m.M
	of = Al
	goto eh
ei:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		an = 278
		ao = y
		ap = fD
		goto h
	}
	og = 0
	oh = 278
	oi = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[133])))
	An = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[112])))
	Ao = m.Env.PyDict_SetItem(m, a2, Am, An)
	a = m.M
	if Ao < og {
		I = oh
		J = y
		K = a2
		L = og
		goto d
	}
	fE = 0
	dr = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[195])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[101])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[50])))
	As = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[196])))
	a3 = Fn7791(m, dr+756672, fE, Ap, Aq, Ar, As)
	a = m.M
	if a3 == fE {
		bO = oh
		bP = y
		bQ = a2
		bR = fE
		goto o
	}
	At = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = a2
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ds {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds + 1
	if ds == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	Au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Av = m.G10
	Aw = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[119])))
	if Au != Av {
		goto ej
	}
	Ax = m.Env.PyDict_SetItem(m, y, oj, a3)
	a = m.M
	ok = Ax
ek:
	ol = 0
	if ol <= ok {
		goto el
	}
	at = 278
	au = y
	av = a3
	aw = ol
	goto i
ej:
	Ay = m.Env.PyObject_SetItem(m, y, oj, a3)
	a = m.M
	ok = Ay
	goto ek
el:
	om = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < om {
		goto bU
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = on
	if on != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bU:
	ek = 281
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		cN = ek
		cO = y
		goto q
	}
	oo = 0
	op = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[162])))
	AA = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[96])))
	AB = m.Env.PyDict_SetItem(m, aD, Az, AA)
	a = m.M
	if AB < oo {
		aF = ek
		aG = y
		aH = oo
		aI = aD
		goto j
	}
	oq = 0
	or = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[114])))
	AD = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[123])))
	AE = m.Env.PyDict_SetItem(m, aD, AC, AD)
	a = m.M
	if AE < oq {
		aF = ek
		aG = y
		aH = oq
		aI = aD
		goto j
	}
	fF = 0
	dt = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[197])))
	AG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[101])))
	AH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[50])))
	AI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[198])))
	a4 = Fn7791(m, dt+756688, fF, AF, AG, AH, AI)
	a = m.M
	if a4 == fF {
		el = ek
		em = y
		en = aD
		eo = fF
		goto u
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aD
	du = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < du {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = du + 1
	if du == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	if du != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	AK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	AL = m.G10
	AM = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[165])))
	if AK != AL {
		goto em
	}
	AN = m.Env.PyDict_SetItem(m, y, os, a4)
	a = m.M
	ot = AN
en:
	ou = 0
	if ou <= ot {
		goto eo
	}
	I = 281
	J = y
	K = a4
	L = ou
	goto d
em:
	AO = m.Env.PyObject_SetItem(m, y, os, a4)
	a = m.M
	ot = AO
	goto en
eo:
	ov = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ov {
		goto bV
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ow
	if ow != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bV:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		an = 322
		ao = y
		ap = 0
		goto h
	}
	ox = 0
	oy = 322
	oz = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[114])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[129])))
	AR = m.Env.PyDict_SetItem(m, a5, AP, AQ)
	a = m.M
	if AR < ox {
		I = oy
		J = y
		K = a5
		L = ox
		goto d
	}
	fG = 0
	dv = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[199])))
	AT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[101])))
	AU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[50])))
	AV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[200])))
	a6 = Fn7791(m, dv+756704, fG, AS, AT, AU, AV)
	a = m.M
	if a6 == fG {
		bO = oy
		bP = y
		bQ = a5
		bR = fG
		goto o
	}
	AW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = a5
	dw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw + 1
	if dw == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw
	if dw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	AX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	AY = m.G10
	AZ = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[168])))
	if AX != AY {
		goto ep
	}
	A0 = m.Env.PyDict_SetItem(m, y, oA, a6)
	a = m.M
	oB = A0
eq:
	oC = 0
	if oC <= oB {
		goto er
	}
	at = 322
	au = y
	av = a6
	aw = oC
	goto i
ep:
	A1 = m.Env.PyObject_SetItem(m, y, oA, a6)
	a = m.M
	oB = A1
	goto eq
er:
	oD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oD {
		goto bW
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oE
	if oE != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bW:
	oF = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[53])))
	A3 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[193])))
	oG = 275
	A4 = m.G8
	bN = Fn7790(m, A4, A3, A2, y)
	a = m.M
	if bN == 0 {
		cN = oG
		cO = y
		goto q
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	oH = 0
	oI = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[50])))
	A7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[193])))
	A8 = m.Env.PyDict_SetItem(m, A6, A7, bN)
	a = m.M
	if A8 < oH {
		el = oG
		em = y
		en = bN
		eo = oH
		goto u
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oJ {
		goto bX
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = oK
	if oK != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bX:
	oL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oL {
		goto bY
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oM
	if oM != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bY:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		l = c7
		k = b
		n = 326
		goto a
	}
	oN = 0
	cL = 326
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[201])))
	Bb = m.G5
	Bc = m.Env.PyDict_SetItem(m, ah, Ba, Bb)
	a = m.M
	if Bc < oN {
		fK = oN
		goto G
	}
	fH = 0
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[138])))
	Bf = m.G11
	Bg = m.Env.PyDict_SetItem(m, ah, Be, Bf)
	a = m.M
	if Bg < fH {
		fK = fH
		goto G
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		fK = fH
		goto G
	}
	oO = 0
	oP = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[202])))
	Bi = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[84])))
	Bj = m.Env.PyDict_SetItem(m, ac, Bh, Bi)
	a = m.M
	if Bj < oO {
		aF = cL
		aG = ah
		aH = oO
		aI = ac
		goto j
	}
	oQ = 0
	oR = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[201])))
	Bl = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[129])))
	Bm = m.Env.PyDict_SetItem(m, ac, Bk, Bl)
	a = m.M
	if Bm < oQ {
		aF = cL
		aG = ah
		aH = oQ
		aI = ac
		goto j
	}
	oS = 0
	oT = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[138])))
	Bo = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[135])))
	Bp = m.Env.PyDict_SetItem(m, ac, Bn, Bo)
	a = m.M
	if Bp < oS {
		aF = cL
		aG = ah
		aH = oS
		aI = ac
		goto j
	}
	oU = 0
	oV = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[114])))
	Br = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[178])))
	Bs = m.Env.PyDict_SetItem(m, ac, Bq, Br)
	a = m.M
	if Bs < oU {
		aF = cL
		aG = ah
		aH = oU
		aI = ac
		goto j
	}
	fI = 0
	dx = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[203])))
	Bu = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[101])))
	Bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[50])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[204])))
	a7 = Fn7791(m, dx+756720, fI, Bt, Bu, Bv, Bw)
	a = m.M
	if a7 == fI {
		el = cL
		em = ah
		en = ac
		eo = fI
		goto u
	}
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+68)) = ah
	oW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oW {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oW + 1
es:
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = ac
	oX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oX {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = oX + 1
et:
	oY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oY {
		goto bZ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oZ
	if oZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bZ:
	o0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < o0 {
		goto b0
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = o1
	if o1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b0:
	o2 = 0
	o3 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[50])))
	Bz = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[203])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, a7)
	a = m.M
	if !(o2 <= BA) {
		I = 326
		J = o2
		K = a7
		L = 0
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < o4 {
		goto b1
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = o5
	if o5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b1:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		l = c7
		k = b
		n = 341
		goto a
	}
	o6 = 0
	o7 = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[205])))
	BC = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[65])))
	BD = m.Env.PyDict_SetItem(m, aE, BB, BC)
	a = m.M
	if BD < o6 {
		dA = o6
		goto r
	}
	o8 = 0
	o9 = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[206])))
	BF = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[129])))
	BG = m.Env.PyDict_SetItem(m, aE, BE, BF)
	a = m.M
	if BG < o8 {
		dA = o8
		goto r
	}
	pa = 0
	pb = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[138])))
	BI = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[135])))
	BJ = m.Env.PyDict_SetItem(m, aE, BH, BI)
	a = m.M
	if BJ < pa {
		dA = pa
		goto r
	}
	pc = 0
	pd = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[114])))
	BL = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[207])))
	BM = m.Env.PyDict_SetItem(m, aE, BK, BL)
	a = m.M
	if BM < pc {
		dA = pc
		goto r
	}
	fJ = 0
	dy = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[208])))
	BO = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[101])))
	BP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[50])))
	BQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[209])))
	bs = Fn7791(m, dy+756736, fJ, BN, BO, BP, BQ)
	a = m.M
	if bs == fJ {
		dA = fJ
		goto r
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aE
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz + 1
	if dz == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	pe = 0
	pf = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[50])))
	BT = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[208])))
	BU = m.Env.PyDict_SetItem(m, BS, BT, bs)
	a = m.M
	if !(pe <= BU) {
		bt = 341
		bu = pe
		bv = bs
		bw = 0
		goto m
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < pg {
		goto b2
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ph
	if ph != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b2:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		goto f
	}
	pi = 0
	pj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[50])))
	BW = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[210])))
	BX = m.Env.PyDict_SetItem(m, BV, BW, cM)
	a = m.M
	if !(pi <= BX) {
		bt = 1
		bu = pi
		bv = cM
		bw = 0
		goto m
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pk {
		bc = b
		goto l
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pl
	if pl != 0 {
		bc = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	bc = b
	goto l
b7:
	B5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B5 != 0 {
		bc = k
		goto l
	}
	B6 = m.G1
	B7 = m.G3
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	m.Env.PyErr_SetString(m, B8, B6+16691)
	a = m.M
	bc = k
	goto l
b9:
	qn = 0
	goto ca
}
func Fn9436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var xn, b, ld, gQ, le, xo, lf, lg, dR, xp, iY, xq, lh, li, lj, lk int32
	var ll, c, iZ, lm, ln, lo, xr, i0, xs, dS, lp, lq, xt, xu, xv, lr int32
	var aY, xw, xx, i1, i2, ls, lt, lu, lv, cF, dT, lw, lx, xy, ao, ly int32
	var lz, lA, lB, xz, xA, xB, xC, lC, lD, ba, lE, lF, lG, bb, lH, lI int32
	var xD, i3, xE, dU, lJ, lK, xF, xG, xH, lL, bz, lM, lN, lO, lP, lQ int32
	var lR, lS, xI, i4, xJ, dV, lT, lU, xK, xL, xM, lV, ap, lW, xN, i5 int32
	var xO, dW, lX, lY, xP, xQ, xR, lZ, cG, l2, xS, i6, xT, dX, l3, l4 int32
	var xU, xV, xW, l5, dY, l6, xX, i7, xY, dZ, l7, l8, xZ, x0, x1, l9 int32
	var gR, bc, ma, x2, x3, i8, i9, mb, mc, md, me, mf, cH, mg, d0, x4 int32
	var aq, mh, mi, mj, mk, ml, mm, mn, x5, x6, x7, x8, mo, mp, ad, mq int32
	var mr, ms, ja, mt, x9, mu, ya, jb, yb, d1, mv, mw, yc, yd, ye, mx int32
	var aZ, yf, yg, jc, jd, my, mz, mA, mB, mC, d2, cI, mD, yh, d, mE int32
	var mF, mG, mH, yi, mI, yj, yk, bd, yl, ym, je, jf, mJ, mK, mL, mM int32
	var mN, d3, jg, mO, yn, e, mP, mQ, mR, mS, d4, cJ, ar, mT, mU, yo int32
	var yp, yq, yr, mV, mW, a0, mX, mY, mZ, m0, jh, m1, ys, m2, yt, yu int32
	var d5, m3, m4, ji, cK, yv, m5, m6, yw, yx, yy, gS, jj, m7, m8, m9 int32
	var yz, yA, be, yB, yC, jk, jl, na, nb, nc, nd, ne, d6, jm, nf, as int32
	var ng, nh, gT, yD, yE, yF, yG, ni, nj, a1, nk, nl, nm, yH, yI, bf int32
	var nn, jn, ae, yJ, yK, no, np, nq, bg, yL, jo, gU, nr, bh, gV, d7 int32
	var ns, nt, jp, nu, nv, yM, yN, cL, nw, gW, nx, ny, yO, gX, nz, yP int32
	var yQ, yR, yS, nA, yT, nB, yU, yV, cM, cN, nC, nD, yW, yX, gY, nE int32
	var yY, yZ, y0, y1, nF, y2, nG, y3, y4, cO, nH, nI, y5, y6, gZ, nJ int32
	var y7, y8, y9, za, nK, zb, nL, zc, zd, cP, nM, nN, ze, zf, zg, nO int32
	var zh, zi, zj, nP, a2, nQ, zk, zl, zm, nR, zn, zo, zp, jq, zq, zr int32
	var zs, zt, zu, zv, g0, nS, nT, nU, nV, zw, zx, o, jr, bA, zy, zz int32
	var nW, js, af, nX, nY, nZ, n0, n1, g1, n2, n3, zA, g2, n4, zB, zC int32
	var zD, zE, n5, zF, n6, zG, zH, ag, bB, zI, zJ, g3, zK, n7, zL, n8 int32
	var zM, zN, a3, jt, zO, zP, g4, n9, zQ, oa, zR, ob, zS, zT, bC, g5 int32
	var zU, zV, ju, jv, oc, od, oe, of, cQ, og, oh, g6, zW, bD, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, cR, ow, ox, oy int32
	var oz, oA, oB, zX, zY, cS, oC, oD, oE, zZ, g7, oF, z0, z1, z2, z3 int32
	var oG, z4, oH, z5, z6, cT, d8, jw, oI, oJ, z7, z8, g8, oK, z9, Aa int32
	var Ab, Ac, oL, Ad, oM, Ae, Af, cU, oN, oO, Ag, Ah, Ai, oP, Aj, Ak int32
	var Al, oQ, bi, oR, Am, An, Ao, jx, Ap, Aq, Ar, As, At, Au, g9, oS int32
	var oT, oU, oV, Av, Aw, v, jy, bE, Ax, Ay, oW, a4, jz, oX, oY, Az int32
	var ha, oZ, AA, AB, AC, AD, o0, AE, o1, AF, AG, a5, bF, AH, AI, hb int32
	var AJ, o2, AK, o3, AL, AM, bG, o4, AN, AO, jA, jB, o5, o6, o7, o8 int32
	var o9, hc, pa, cV, AP, bH, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk int32
	var pl, pm, d9, pn, po, pp, pq, pr, jC, AQ, AR, cW, ps, pt, pu, AS int32
	var hd, pv, AT, AU, AV, AW, pw, AX, px, AY, AZ, cX, ea, jD, py, pz int32
	var A0, A1, he, pA, A2, A3, A4, A5, pB, A6, pC, A7, A8, cY, pD, pE int32
	var A9, Ba, Bb, pF, Bc, Bd, Be, pG, at, pH, jE, Bf, Bg, Bh, jF, Bi int32
	var Bj, Bk, Bl, Bm, Bn, hf, pI, pJ, pK, pL, Bo, Bp, s, jG, bI, Bq int32
	var Br, pM, pN, au, hg, pO, pP, Bs, Bt, hh, Bu, pQ, Bv, pR, Bw, Bx int32
	var a6, jH, By, Bz, hi, jI, BA, pS, BB, pT, BC, BD, bJ, eb, BE, BF int32
	var jJ, jK, pU, pV, pW, pX, hj, pY, pZ, cZ, BG, bK, p0, p1, p2, p3 int32
	var p4, p5, p6, p7, p8, p9, qa, qb, ec, qc, qd, qe, qf, qg, qh, jL int32
	var BH, BI, c0, BJ, BK, ed, BL, BM, hk, BN, BO, hl, BP, BQ, jM, qi int32
	var qj, j, ee, ef, c1, qk, p, eg, BR, c2, ql, bL, BS, c3, qm, bM int32
	var BT, c4, qn, bN, BU, t, qo, bO, BV, a7, jN, ah, BW, BX, qp, qq int32
	var qr, BY, jO, hm, qs, bj, qt, qu, qv, qw, qx, qy, qz, BZ, B0, c5 int32
	var qA, qB, qC, B1, B2, ai, qD, jP, c6, qE, bP, B3, B4, qF, jQ, jR int32
	var hn, qG, qH, bk, qI, qJ, qK, qL, qM, qN, jS, qO, qP, jT, jU, qQ int32
	var qR, qS, qT, eh, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, B5 int32
	var B6, B7, B8, ho, hp, hq, hr, hs, ht, ei, q5, q6, q7, hu, jV, q8 int32
	var q9, ra, rb, rc, rd, re, rf, hv, hw, hx, hy, hz, hA, hB, hC, hD int32
	var hE, hF, bQ, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, rA, rB, hG, hH, hI, hJ, hK, hL, hM int32
	var hN, B9, Ca, Cb, Cc, rC, hO, ej, bR, bS, bT, bU, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, h, i, hP, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, hQ, jW, jX, jY, jZ, j0, j1, j2, j3, ek, bl, bm int32
	var hR, f, g, Cd, hS, Ce, Cf, c7, el, Cg, Ch, Ci, j4, hT, rY, rZ int32
	var av, r0, Cj, Ck, Cl, j5, r1, hU, Cm, Cn, Co, j6, Cp, bn, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, r2, Cq, r3, r4, r5, r6, r7, Cr, kf, r8 int32
	var Cs, Ct, c8, Cu, r9, Cv, sa, Cw, Cx, a8, sb, sc, Cy, Cz, CA, CB int32
	var kg, sd, CC, CD, CE, CF, em, CG, CH, CI, CJ, CK, en, eo, CL, se int32
	var CM, sf, kh, bV, sg, CN, sh, CO, ki, kj, si, sj, aw, sk, CP, CQ int32
	var CR, hV, CS, CT, CU, kk, sl, sm, sn, so, sp, sq, sr, CV, bo, hW int32
	var hX, hY, hZ, h0, h1, h2, ss, CW, st, su, sv, sw, sx, CX, kl, sy int32
	var CY, CZ, w, C0, sz, C1, sA, C2, bp, sB, C3, C4, C5, c9, sC, C6 int32
	var sD, sE, sF, sG, C7, aj, sH, sI, C8, C9, Da, Db, km, kn, sJ, Dc int32
	var Dd, De, Df, ep, Dg, Dh, Di, Dj, Dk, eq, er, Dl, sK, Dm, sL, ko int32
	var Dn, Do, Dp, h3, Dq, sM, Dr, sN, kp, bW, sO, Ds, sP, sQ, Dt, sR int32
	var sS, Du, kq, sT, Dv, Dw, x, Dx, sU, Dy, sV, Dz, bq, sW, DA, DB int32
	var DC, da, sX, DD, sY, sZ, s0, s1, DE, ak, s2, s3, DF, DG, DH, DI int32
	var kr, ks, s4, DJ, DK, DL, DM, es, DN, DO, DP, DQ, DR, et, eu, DS int32
	var s5, DT, s6, kt, DU, DV, DW, h4, DX, s7, DY, s8, ku, br, s9, DZ int32
	var D0, D1, db, ta, D2, tb, tc, td, te, tf, tg, th, C, ti, D3, D4 int32
	var D5, tj, bX, D6, D7, D8, dc, D9, Ea, h5, Eb, dd, tk, Ec, Ed, Ee int32
	var ev, tl, tm, tn, to, tp, Ef, Eg, Eh, h6, tq, Ei, Ej, Ek, kv, El int32
	var D, Em, tr, En, Eo, ts, Ep, tt, tu, tv, tw, tx, ty, tz, Eq, kw int32
	var tA, Er, Es, bs, Et, tB, Eu, tC, Ev, bY, tD, Ew, tE, tF, Ex, tG int32
	var tH, Ey, Ez, EA, h7, tI, tJ, al, bt, tK, EB, EC, ED, de, tL, EE int32
	var bZ, tM, tN, tO, tP, EF, EG, EH, h8, tQ, tR, tS, am, EI, EJ, EK int32
	var df, EL, dg, tT, tU, EM, b0, tV, tW, EN, EO, EP, dh, EQ, h9, b1 int32
	var tX, tY, ER, tZ, ES, t0, di, dj, dk, ET, y, z, k, t1, kx, EU int32
	var EV, t2, t3, ia, ib, n, q, l, EW, EX, t4, EY, EZ, E0, dl, E1 int32
	var E2, E3, ic, t5, t6, t7, t8, A, dm, Q, t9, ua, ub, E4, E5, uc int32
	var ud, ue, id, uf, ug, uh, ky, E6, ui, kz, E7, ie, kA, ig, ih, uj int32
	var u, ii, ew, uk, ax, bu, ay, E8, E9, ul, Fa, kB, um, kC, un, uo int32
	var kD, kE, up, uq, Fb, Fc, Fd, ur, us, ut, Fe, Ff, Fg, an, Fh, Fi int32
	var b2, uu, bv, Fj, uv, Fk, Fl, Fm, uw, Fn, Fo, ex, ux, uy, uz, uA int32
	var Fp, Fq, kF, kG, uB, uC, uD, uE, uF, kH, ey, uG, ez, uH, uI, uJ int32
	var uK, uL, uM, dn, Fr, Fs, uN, do, uO, uP, kI, r, uQ, Ft, Fu, uR int32
	var uS, ij, uT, Fv, uU, kJ, uV, uW, eA, Fw, Fx, Fy, Fz, kK, uX, uY int32
	var FA, FB, FC, ik, uZ, kL, u0, kM, u1, u2, eB, eC, u3, u4, R, u5 int32
	var u6, FD, kN, b3, eD, u7, FE, FF, u8, u9, va, vb, vc, a9, bw, vd int32
	var ve, vf, vg, FG, FH, il, vh, vi, vj, FI, vk, vl, FJ, FK, FL, vm int32
	var vn, vo, im, vp, vq, vr, vs, vt, vu, vv, vw, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, kO, kP, vx, FM, eM, eN, eO, eP, eQ, eR, eS, vy, vz int32
	var vA, vB, vC, vD, vE, vF, vG, kQ, kR, kS, kT, kU, kV, in, b4, b5 int32
	var b6, b7, b8, kW, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS int32
	var vT, vU, vV, io, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7 int32
	var v8, v9, wa, wb, wc, wd, we, kX, kY, eT, b9, ca, cb, cc, wf, wg int32
	var wh, wi, wj, wk, wl, wm, wn, wo, kZ, wp, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, k0, wG, wH, wI, wJ, wK int32
	var wL, wM, k1, ip, eU, iq, ir, is, it, iu, iv, bx, iw, ix, iy, iz int32
	var iA, iB, iC, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, wN, cd, ce int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, wO, S, B, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, E, wP, wQ, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, lc, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, wR, wS, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, wT, wU, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, wV, wW, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, wX int32
	var wY, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, wZ, w0, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, w1, w2, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, w3, w4, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, cC, cD, cE, dO, F, G, H int32
	var I, J, K, L, N, O, P, w5, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int32
	var dP, dQ, by, xk, xl int32
	var xm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xp, yy, yR, y0, y9, zj, zD, z2, Ab, Al, AC, AV, A4, Be, B8, Cc
	_, _, _, _ = E0, Fz, FC, FL
	xn = m.G0
	b = xn - 336
	m.G0 = b
	ld = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[211])))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[212])))
	if le < 1 {
		goto as
	}
	xo = *(*int32)(unsafe.Add(a, uint32(gQ)+16))
	if xo != 16 {
		goto as
	}
	lf = m.G1
	lg = le + -1
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[212]))) = lg
	dR = *(*int32)(unsafe.Add(a, uint32(lf+879124+lg<<2)+2356))
	xm = 0
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = xm
	*(*int64)(unsafe.Add(a, uint32(dR))) = xm
	xp = m.Env.PyObject_Init(m, dR, gQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, dR)
	a = m.M
	c = dR
de:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iZ
	lm = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < lm {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = lm + 1
df:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	ln = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ln {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ln + 1
dg:
	lo = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[213])))
	i0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[214])))
	xs = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	dS = m.Env.X_PyDict_GetItem_KnownHash(m, xr, i0, xs)
	a = m.M
	if dS == 0 {
		goto dh
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lp {
		aY = dS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = lp + 1
	aY = dS
at:
	xw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	xx = m.G22
	if xw == xx {
		goto di
	}
	cF = 0
	dT = aY
	lw = b + 308
	lx = -2147483647
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	xy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xy
	ao = Fn9244(m, dT, lw, lx)
	a = m.M
	if cF == 0 {
		goto D
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ly {
		goto D
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lz
	if lz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
D:
	lA = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lA {
		goto au
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lB
	if lB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
au:
	if ao == 0 {
		goto E
	}
	xz = m.G12
	if ao == xz {
		goto av
	}
	xA = m.G11
	if ao == xA {
		goto av
	}
	xB = m.G5
	if ao != xB {
		goto dk
	}
av:
	xC = m.G12
	lE = base.B2i32(ao == xC)
dl:
	lF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	if lE != 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lH {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = lH + 1
dm:
	lI = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[213])))
	i3 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[215])))
	xE = *(*int32)(unsafe.Add(a, uint32(i3)+12))
	dU = m.Env.X_PyDict_GetItem_KnownHash(m, xD, i3, xE)
	a = m.M
	if dU == 0 {
		goto dn
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lJ {
		bz = dU
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = lJ + 1
	bz = dU
ax:
	lM = m.Env.PyObject_IsInstance(m, bb, bz)
	a = m.M
	if lM != -1 {
		goto do
	}
	lN = 0
	nX = bz
	nY = bb
	nZ = 1043
	n0 = lN
	n1 = lN
dp:
	g1 = 0
	k3 = nX
	k4 = nY
	k5 = g1
	k6 = nZ
	k7 = n0
	k8 = g1
	k9 = n1
	la = g1
	lb = g1
ay:
	wN = 0
	cd = k3
	ce = k4
	cf = k5
	cg = k6
	ch = k7
	ci = wN
	cj = wN
	ck = k8
	cl = k9
	cm = la
	cn = lb
k:
	wO = 0
	S = cd
	B = ce
	T = cf
	U = cg
	V = ch
	W = wO
	X = wO
	Y = ci
	Z = cj
	aa = ck
	ab = cl
	ac = cm
	E = cn
d:
	wP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < wP {
		goto az
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = wQ
	if wQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eV = S
	eW = T
	eX = U
	eY = V
	eZ = E
	e0 = W
	e1 = X
	e2 = Y
	e3 = Z
	e4 = aa
	e5 = ab
	e6 = 0
	e7 = E
	e8 = ac
G:
	lc = 0
	if eW == lc {
		co = eV
		cp = lc
		cq = eX
		cr = eY
		cs = eZ
		ct = e0
		cu = e1
		cv = e2
		cw = e3
		cx = e4
		cy = e5
		cz = e6
		cA = e7
		cB = e8
		goto n
	}
	az = eV
	aA = lc
	aB = eX
	aC = eY
	aD = eZ
	aE = e0
	aF = e1
	aG = e2
	aH = e3
	aI = e4
	aJ = e5
	aK = eW
	aL = e6
	aM = e7
	aN = e8
f:
	wR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < wR {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = wS
	if wS != 0 {
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		cw = aH
		cx = aI
		cy = aJ
		cz = aL
		cA = aM
		cB = aN
		goto n
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
	cw = aH
	cx = aI
	cy = aJ
	cz = aL
	cA = aM
	cB = aN
n:
	if co == 0 {
		fn = cp
		fo = cq
		fp = cr
		fq = cs
		fr = ct
		fs = cu
		ft = cv
		fu = cw
		fv = cx
		fw = cy
		fx = cz
		fy = cA
		fz = cB
		goto H
	}
	e9 = co
	fa = cp
	fb = cq
	fc = cr
	fd = cs
	fe = ct
	ff = cu
	fg = cv
	fh = cw
	fi = cx
	fj = cy
	fk = cz
	fl = cA
	fm = cB
aA:
	wT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wT {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wU
	if wU != 0 {
		fn = fa
		fo = fb
		fp = fc
		fq = fd
		fr = fe
		fs = ff
		ft = fg
		fu = fh
		fv = fi
		fw = fj
		fx = fk
		fy = fl
		fz = fm
		goto H
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	fn = fa
	fo = fb
	fp = fc
	fq = fd
	fr = fe
	fs = ff
	ft = fg
	fu = fh
	fv = fi
	fw = fj
	fx = fk
	fy = fl
	fz = fm
H:
	if fv == 0 {
		fN = fn
		fO = b
		fP = c
		fQ = fo
		fR = fp
		fS = fq
		fT = fr
		fU = fs
		fV = ft
		fW = fu
		fX = fw
		fY = fx
		fZ = fy
		f0 = fz
		goto I
	}
	fA = fn
	fB = fo
	fC = fp
	fD = fq
	fE = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	fJ = fw
	fK = fx
	fL = fy
	fM = fz
aB:
	wV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < wV {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = wW
	if wW != 0 {
		fN = fA
		fO = b
		fP = c
		fQ = fB
		fR = fC
		fS = fD
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		fX = fJ
		fY = fK
		fZ = fL
		f0 = fM
		goto I
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	fN = fA
	fO = b
	fP = c
	fQ = fB
	fR = fC
	fS = fD
	fT = fE
	fU = fF
	fV = fG
	fW = fH
	fX = fJ
	fY = fK
	fZ = fL
	f0 = fM
I:
	if fW == 0 {
		gf = fN
		gg = fO
		gh = fP
		gi = fQ
		gj = fR
		gk = fS
		gl = fT
		gm = fU
		gn = fV
		gp = fX
		gq = fY
		gr = fZ
		gs = f0
		goto J
	}
	f1 = fN
	f2 = fO
	f3 = fP
	f4 = fQ
	f5 = fR
	f6 = fS
	f7 = fT
	f8 = fU
	f9 = fV
	ga = fW
	gb = fX
	gc = fY
	gd = fZ
	ge = f0
aC:
	wX = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < wX {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = wY
	if wY != 0 {
		gf = f1
		gg = f2
		gh = f3
		gi = f4
		gj = f5
		gk = f6
		gl = f7
		gm = f8
		gn = f9
		gp = gb
		gq = gc
		gr = gd
		gs = ge
		goto J
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
	gf = f1
	gg = f2
	gh = f3
	gi = f4
	gj = f5
	gk = f6
	gl = f7
	gm = f8
	gn = f9
	gp = gb
	gq = gc
	gr = gd
	gs = ge
J:
	if gn == 0 {
		gt = gf
		gu = gg
		gv = gh
		gw = gi
		gx = gj
		gy = gk
		gz = gl
		gA = gm
		gB = gp
		gC = gq
		gD = gr
		gE = gs
		goto K
	}
	dp = gf
	dq = gg
	dr = gh
	ds = gi
	dt = gj
	du = gk
	dv = gl
	dw = gm
	dx = gn
	dy = gp
	dz = gq
	dA = gr
	dB = gs
L:
	wZ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < wZ {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = w0
	if w0 != 0 {
		gt = dp
		gu = dq
		gv = dr
		gw = ds
		gx = dt
		gy = du
		gz = dv
		gA = dw
		gB = dy
		gC = dz
		gD = dA
		gE = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	gt = dp
	gu = dq
	gv = dr
	gw = ds
	gx = dt
	gy = du
	gz = dv
	gA = dw
	gB = dy
	gC = dz
	gD = dA
	gE = dB
K:
	if gA == 0 {
		gF = gt
		gG = gu
		gH = gv
		gI = gw
		gJ = gx
		gK = gy
		gL = gz
		gM = gB
		gN = gC
		gO = gD
		gP = gE
		goto M
	}
	dC = gt
	dD = gu
	dE = gv
	dF = gw
	dG = gx
	dH = gy
	dI = gz
	dJ = gA
	dK = gB
	dL = gC
	dM = gD
	dN = gE
N:
	w1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < w1 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = w2
	if w2 != 0 {
		gF = dC
		gG = dD
		gH = dE
		gI = dF
		gJ = dG
		gK = dH
		gL = dI
		gM = dK
		gN = dL
		gO = dM
		gP = dN
		goto M
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	gF = dC
	gG = dD
	gH = dE
	gI = dF
	gJ = dG
	gK = dH
	gL = dI
	gM = dK
	gN = dL
	gO = dM
	gP = dN
M:
	if gL == 0 {
		iO = gF
		iP = gG
		iQ = gH
		iR = gI
		iS = gJ
		iT = gK
		iU = gM
		iV = gN
		iW = gO
		iX = gP
		goto O
	}
	iD = gF
	iE = gG
	iF = gH
	iG = gI
	iH = gJ
	iI = gK
	iJ = gL
	iK = gM
	iL = gN
	iM = gO
	iN = gP
dq:
	w3 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < w3 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = w4
	if w4 != 0 {
		iO = iD
		iP = iE
		iQ = iF
		iR = iG
		iS = iH
		iT = iI
		iU = iK
		iV = iL
		iW = iM
		iX = iN
		goto O
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	iO = iD
	iP = iE
	iQ = iF
	iR = iG
	iS = iH
	iT = iI
	iU = iK
	iV = iL
	iW = iM
	iX = iN
O:
	F = iP
	G = iQ
	H = iO
	I = iR
	J = iS
	K = iT
	L = iU
	N = iV
	O = iW
	P = iX
c:
	w5 = m.G1
	Fn9234(m, w5+36071, I, w5+2736)
	a = m.M
	aO = 0
	aP = F
	aQ = G
	aR = H
	aS = J
	aT = K
	aU = L
	aV = N
	aW = O
	aX = P
l:
	if aS == 0 {
		goto P
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < w6 {
		goto P
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = w7
	if w7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	if aU == 0 {
		goto Q
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < w8 {
		goto Q
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = w9
	if w9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
Q:
	if aX == 0 {
		goto R
	}
	xa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xa {
		goto R
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xb
	if xb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	xc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < xc {
		goto S
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = xd
	if xd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aT == 0 {
		goto T
	}
	xe = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < xe {
		goto T
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = xf
	if xf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aV == 0 {
		goto U
	}
	xg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < xg {
		goto U
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = xh
	if xh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
U:
	if aR == 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < xi {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = xj
	if xj != 0 {
		dP = aO
		dQ = aP
		by = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	dP = aO
	dQ = aP
	by = aQ
o:
	xk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < xk {
		goto aD
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = xl
	if xl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aD:
	m.G0 = dQ + 336
	return dP
g:
	dO = 0
	F = b
	G = cC
	H = cD
	I = cE
	J = dO
	K = dO
	L = dO
	N = dO
	O = dO
	P = dO
	goto c
as:
	iY = 0
	xq = *(*int32)(unsafe.Add(a, uint32(gQ)+152))
	lh = m.T0[xq].(func(*base.Module, int32, int32) int32)(m, gQ, iY)
	a = m.M
	if lh != 0 {
		c = lh
		goto de
	}
	li = 1040
	lj = m.G5
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		cC = lj
		cD = iY
		cE = li
		goto g
	}
	ll = m.G5
	*(*int32)(unsafe.Add(a, uint32(ll))) = lk + 1
	cC = ll
	cD = iY
	cE = li
	goto g
E:
	cC = c
	cD = 0
	cE = 1042
	goto g
dh:
	lq = m.Env.PyErr_Occurred(m)
	a = m.M
	if lq == 0 {
		goto dr
	}
	xt = m.G17
	xu = *(*int32)(unsafe.Add(a, uint32(xt)))
	xv = m.Env.PyErr_GivenExceptionMatches(m, lq, xu)
	a = m.M
	if xv == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	lr = Fn9237(m, i0)
	a = m.M
	if lr == 0 {
		goto E
	}
	aY = lr
	goto at
di:
	i1 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ls {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = ls + 1
ds:
	lt = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < lt {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = lt + 1
dt:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lu {
		goto aE
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lv
	if lv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	cF = i2
	dT = i1
	lw = b + 304
	lx = 2
	goto dj
r:
	k2 = 0
	k3 = k2
	k4 = ix
	k5 = k2
	k6 = iy
	k7 = iz
	k8 = k2
	k9 = iA
	la = iB
	lb = iC
	goto ay
aF:
	iw = 0
	ix = bb
	iy = 1043
	iz = iw
	iA = iw
	iB = iw
	iC = iw
	goto r
aG:
	cC = c
	cD = 0
	cE = 1044
	goto g
s:
	bx = 0
	az = bx
	aA = bx
	aB = iq
	aC = bx
	aD = bx
	aE = ir
	aF = is
	aG = it
	aH = iu
	aI = iv
	aJ = bx
	aK = ap
	aL = bx
	aM = bx
	aN = bx
	goto f
aH:
	eU = 0
	iq = 1044
	ir = eU
	is = eU
	it = eU
	iu = eU
	iv = eU
	goto s
aI:
	ip = 0
	iq = 1044
	ir = ip
	is = ip
	it = ip
	iu = ip
	iv = cG
	goto s
aJ:
	k1 = 0
	iq = 1044
	ir = k1
	is = k1
	it = k1
	iu = dY
	iv = cG
	goto s
aK:
	cC = c
	cD = mn
	cE = 1047
	goto g
aL:
	wM = 0
	az = wE
	aA = wM
	aB = wF
	aC = d
	aD = k0
	aE = wG
	aF = wH
	aG = wI
	aH = wJ
	aI = wK
	aJ = f
	aK = wL
	aL = wM
	aM = k0
	aN = g
	goto f
aM:
	wE = 0
	wF = wx
	k0 = wy
	wG = wz
	wH = wA
	wI = wB
	wJ = wC
	wK = wD
	wL = ww
	goto aL
aN:
	ww = wp
	wx = wq
	wy = wr
	wz = ws
	wA = wt
	wB = wu
	wC = wv
	wD = 0
	goto aM
aO:
	kZ = 0
	wp = wl
	wq = wm
	wr = wn
	ws = kZ
	wt = wo
	wu = kZ
	wv = kZ
	goto aN
aP:
	wp = wf
	wq = wg
	wr = wh
	ws = wi
	wt = wj
	wu = 0
	wv = wk
	goto aN
h:
	F = b
	G = c
	H = b9
	I = ca
	J = d
	K = cb
	L = f
	N = 0
	O = cc
	P = g
	goto c
V:
	eT = 0
	fA = eT
	fB = 1093
	fC = d
	fD = kX
	fE = eT
	fF = eT
	fG = kY
	fH = eT
	fI = a8
	fJ = f
	fK = eT
	fL = c8
	fM = g
	goto aB
aQ:
	we = 0
	wE = we
	wF = v7
	k0 = v8
	wG = v9
	wH = wa
	wI = wb
	wJ = wc
	wK = we
	wL = wd
	goto aL
aR:
	v7 = v1
	v8 = v2
	v9 = v3
	wa = v4
	wb = v5
	wc = 0
	wd = v6
	goto aQ
aS:
	v0 = 0
	v1 = vW
	v2 = vX
	v3 = v0
	v4 = vY
	v5 = v0
	v6 = vZ
	goto aR
aT:
	io = 0
	az = io
	aA = io
	aB = vO
	aC = d
	aD = vP
	aE = vQ
	aF = vR
	aG = vS
	aH = vT
	aI = io
	aJ = f
	aK = vU
	aL = io
	aM = vV
	aN = g
	goto f
aU:
	vN = 0
	vO = vH
	vP = vI
	vQ = vJ
	vR = vN
	vS = vN
	vT = vK
	vU = vL
	vV = vM
	goto aT
i:
	kW = 0
	vO = b4
	vP = b5
	vQ = kW
	vR = b6
	vS = kW
	vT = kW
	vU = b7
	vV = b8
	goto aT
W:
	in = 0
	f1 = in
	f2 = b
	f3 = c
	f4 = kR
	f5 = d
	f6 = kS
	f7 = in
	f8 = in
	f9 = in
	ga = kT
	gb = f
	gc = kU
	gd = kV
	ge = g
	goto aC
aV:
	kR = vF
	kS = kQ
	kT = vG
	kU = sQ
	kV = kQ
	goto W
aW:
	vE = 0
	v7 = vz
	v8 = vA
	v9 = vE
	wa = vB
	wb = vE
	wc = vC
	wd = vD
	goto aQ
p:
	vy = 0
	dC = vy
	dD = b
	dE = c
	dF = eM
	dG = d
	dH = eN
	dI = vy
	dJ = eO
	dK = eP
	dL = eQ
	dM = eR
	dN = eS
	goto N
aX:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	vx = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < vx {
		aO = kP
		aP = b
		aQ = c
		aR = kO
		aS = d
		aT = n
		aU = f
		aV = q
		aW = l
		aX = g
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = vx + 1
	FM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = FM
	aP = b
	aQ = c
	aR = kO
	aS = d
	aT = n
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
q:
	Fn9202(m, eK)
	a = m.M
	Fn9202(m, eL)
	a = m.M
	eV = eE
	eW = A
	eX = eF
	eY = d
	eZ = n
	e0 = eG
	e1 = eH
	e2 = eI
	e3 = 0
	e4 = eJ
	e5 = f
	e6 = q
	e7 = l
	e8 = g
	goto G
aY:
	vw = 0
	eE = vq
	eF = vr
	eG = vs
	eH = vt
	eI = vu
	eJ = vv
	eK = vw
	eL = vw
	goto q
t:
	vp = 0
	eE = u
	eF = dm
	eG = vp
	eH = r
	eI = im
	eJ = vp
	eK = ax
	eL = ay
	goto q
aZ:
	vo = 0
	eE = u
	eF = dm
	eG = vm
	eH = vn
	eI = vo
	eJ = vo
	eK = ax
	eL = ay
	goto q
a0:
	vi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < vi {
		goto a1
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = vj
	if vj != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a1:
	FI = Fn9383(m)
	a = m.M
	if FI != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vh
	vk = m.G1
	if b3 != 0 {
		goto dv
	}
	vl = 21106
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vk + vl
	FJ = m.G26
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)))
	FL = m.Env.PyErr_Format(m, FK, vk+41674, b+48)
	a = m.M
du:
	vm = b3
	vn = 0
	goto aZ
dx:
	F = b
	G = c
	H = t2
	I = 1135
	J = d
	K = y
	L = f
	N = z
	O = k
	P = g
	goto c
u:
	if ib != 0 {
		goto dy
	}
	kO = 0
	goto aX
b:
	t1 = m.G12
	kx = base.B2i32(k == t1)
	if k == t1 {
		ia = kx
		goto X
	}
	EU = m.G11
	if k == EU {
		ia = kx
		goto X
	}
	EV = m.G5
	if k == EV {
		ia = kx
		goto X
	}
	t2 = 0
	t3 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if t3 < t2 {
		goto dx
	}
	ia = t3
X:
	ib = ia
	n = y
	q = z
	l = k
	goto u
m:
	ET = m.G5
	m.Env.X_Py_Dealloc(m, ET)
	a = m.M
	y = di
	z = dj
	k = dk
	goto b
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sO {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = sO + 1
dz:
	Ds = m.G39
	sP = m.Env.PyObject_IsSubclass(m, bW, Ds)
	a = m.M
	sQ = 0
	Dt = m.G5
	if sP != -1 {
		goto dA
	}
	vF = 1105
	vG = bW
	kQ = Dt
	goto aV
dB:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = kk
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = hV
	ss = m.Env.PyObject_IsSubclass(m, aw, bo)
	a = m.M
	CW = m.G5
	if ss != -1 {
		goto dC
	}
	st = 0
	wf = aw
	wg = 1096
	wh = CW
	wi = st
	wj = st
	wk = bo
	goto aP
v:
	k3 = 0
	k4 = hW
	k5 = hX
	k6 = hY
	k7 = d
	k8 = hZ
	k9 = h0
	la = h1
	lb = h2
	goto ay
dD:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = j6
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = hU
	r2 = m.Env.PyObject_IsSubclass(m, av, bn)
	a = m.M
	Cq = m.G5
	if r2 != -1 {
		goto dE
	}
	r3 = 0
	sl = av
	sm = 1090
	sn = Cq
	so = r3
	sp = r3
	sq = bn
dF:
	sr = 0
	ww = sl
	wx = sm
	wy = sn
	wz = so
	wA = sp
	wB = sr
	wC = sr
	wD = sq
	goto aM
Y:
	ke = 0
	cd = ke
	ce = j7
	cf = j8
	cg = j9
	ch = d
	ci = ke
	cj = ka
	ck = ke
	cl = kb
	cm = kc
	cn = kd
	goto k
a3:
	Cd = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(Cd)))
	if 1073741823 < hS {
		goto a4
	}
	Ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ce))) = hS + 1
	if hS == 1073741823 {
		goto a4
	}
	Cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(Cf))) = hS + 2
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	el = *(*int32)(unsafe.Add(a, uint32(c7)))
	if el < 1073741824 {
		goto dG
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+84))
	hT = Ch
Z:
	rY = 0
	rZ = m.G5
	if -1 < hT {
		ib = rY
		n = rZ
		q = rY
		l = rZ
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = r0 + 1
dH:
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[216])))
	Cl = m.G5
	j5 = 0
	r1 = 1090
	hU = Fn9222(m, Ck)
	a = m.M
	if hU == j5 {
		wl = av
		wm = r1
		wn = Cl
		wo = j5
		goto aO
	}
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[217])))
	Co = m.G5
	j6 = Fn9222(m, Cn)
	a = m.M
	if j6 != 0 {
		goto dI
	}
	wf = av
	wg = r1
	wh = Co
	wi = 0
	wj = j5
	wk = hU
	goto aP
e:
	hR = 0
	aO = bl
	aP = b
	aQ = c
	aR = bm
	aS = d
	aT = hR
	aU = e
	aV = hR
	aW = hR
	aX = hR
	goto l
aa:
	ek = 0
	az = jW
	aA = ek
	aB = jX
	aC = d
	aD = ek
	aE = jY
	aF = jZ
	aG = j0
	aH = j1
	aI = j2
	aJ = e
	aK = j3
	aL = ek
	aM = ek
	aN = ek
	goto f
a5:
	hQ = 0
	jW = hQ
	jX = rU
	jY = rV
	jZ = rW
	j0 = hQ
	j1 = hQ
	j2 = hQ
	j3 = rX
	goto aa
a6:
	rU = rR
	rV = rS
	rW = 0
	rX = rT
	goto a5
a7:
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
	bl = rO
	bm = rP
	goto e
a:
	hP = 0
	F = b
	G = c
	H = h
	I = i
	J = d
	K = hP
	L = e
	N = hP
	O = hP
	P = hP
	goto c
a8:
	rN = 0
	e9 = rD
	fa = rE
	fb = rF
	fc = d
	fd = rG
	fe = rN
	ff = rN
	fg = rH
	fh = rI
	fi = rJ
	fj = e
	fk = rK
	fl = rL
	fm = rM
	goto aA
j:
	bU = 0
	rD = bR
	rE = bU
	rF = bS
	rG = bU
	rH = bU
	rI = bU
	rJ = bU
	rK = bU
	rL = bU
	rM = bT
	goto a8
w:
	ej = 0
	dC = ej
	dD = b
	dE = c
	dF = 1064
	dG = d
	dH = ej
	dI = ej
	dJ = a2
	dK = e
	dL = ej
	dM = ej
	dN = hO
	goto N
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hH
	B9 = m.G1
	Ca = m.G14
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, B9+50000, b+80)
	a = m.M
	rC = 0
	cd = hG
	ce = hI
	cf = rC
	cg = hJ
	ch = d
	ci = hK
	cj = hL
	ck = hM
	cl = e
	cm = hN
	cn = rC
	goto k
a9:
	hG = rv
	hH = rw
	hI = rx
	hJ = ry
	hK = 0
	hL = rz
	hM = rA
	hN = rB
	goto x
ba:
	ru = 0
	hG = ro
	hH = rp
	hI = rq
	hJ = rr
	hK = rs
	hL = ru
	hM = ru
	hN = rt
	goto x
bb:
	rn = 0
	cd = rg
	ce = rh
	cf = ri
	cg = rj
	ch = d
	ci = rk
	cj = rn
	ck = rn
	cl = e
	cm = rl
	cn = rm
	goto k
ab:
	bQ = 0
	if hw == bQ {
		eV = hv
		eW = hx
		eX = hy
		eY = hz
		eZ = bQ
		e0 = hA
		e1 = hB
		e2 = hC
		e3 = hD
		e4 = hE
		e5 = hF
		e6 = bQ
		e7 = bQ
		e8 = bQ
		goto G
	}
	S = hv
	B = hw
	T = hx
	U = hy
	V = hz
	W = hA
	X = hB
	Y = hC
	Z = hD
	aa = hE
	ab = hF
	ac = bQ
	E = bQ
	goto d
dk:
	lC = 0
	lD = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if lC <= lD {
		lE = lD
		goto dl
	}
	ba = 0
	hv = ba
	hw = ao
	hx = ba
	hy = 1042
	hz = ba
	hA = lC
	hB = ba
	hC = ba
	hD = ba
	hE = ba
	hF = ba
	goto ab
bc:
	hv = q8
	hw = q9
	hx = 0
	hy = ra
	hz = d
	hA = rb
	hB = rc
	hC = rd
	hD = re
	hE = rf
	hF = e
	goto ab
bd:
	h = 0
	i = 1072
	goto a
ac:
	rU = 1073
	rV = 0
	rW = jV
	rX = bi
	goto a5
be:
	hu = 0
	iD = q5
	iE = b
	iF = c
	iG = q6
	iH = d
	iI = hu
	iJ = q7
	iK = e
	iL = hu
	iM = hu
	iN = hu
	goto dq
y:
	ei = 0
	fA = ei
	fB = ho
	fC = d
	fD = ei
	fE = hp
	fF = hq
	fG = hr
	fH = hs
	fI = ht
	fJ = e
	fK = ei
	fL = ei
	fM = ei
	goto aB
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qZ
	B5 = m.G1
	B6 = m.G14
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)))
	B8 = m.Env.PyErr_Format(m, B7, B5+50000, b+144)
	a = m.M
	ho = q0
	hp = q1
	hq = 0
	hr = q2
	hs = q3
	ht = q4
	goto y
bg:
	qZ = qU
	q0 = qV
	q1 = qW
	q2 = qX
	q3 = 0
	q4 = qY
	goto bf
bh:
	h = 0
	i = 1076
	goto a
bi:
	eh = 0
	dp = eh
	dq = b
	dr = c
	ds = qQ
	dt = d
	du = eh
	dv = qR
	dw = qS
	dx = qT
	dy = e
	dz = eh
	dA = eh
	dB = eh
	goto L
bj:
	BH = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[218])))
	c0 = Fn9222(m, BI)
	a = m.M
	if c0 != 0 {
		goto dJ
	}
	h = 0
	i = 1080
	goto a
ad:
	bl = jL
	bm = 0
	goto e
bk:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[219])))
	cS = Fn9222(m, zY)
	a = m.M
	if cS == 0 {
		goto bd
	}
	oC = m.Env.PyObject_IsSubclass(m, d, cS)
	a = m.M
	if oC != -1 {
		goto dK
	}
	rR = 1072
	rS = 0
	rT = cS
	goto a6
dL:
	n2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n2 {
		goto bl
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n3
	if n3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bl:
	zA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(zA)+8))
	if g2 != 0 {
		goto dM
	}
	n4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n4 + 36762
	zB = m.G14
	zC = *(*int32)(unsafe.Add(a, uint32(zB)))
	zD = m.Env.PyErr_Format(m, zC, n4+50000, b+288)
	a = m.M
dN:
	bB = 0
	rD = o
	rE = bB
	rF = 1067
	rG = bB
	rH = af
	rI = bB
	rJ = bB
	rK = bB
	rL = bB
	rM = bB
	goto a8
dO:
	mu = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[213])))
	jb = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[220])))
	yb = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	d1 = m.Env.X_PyDict_GetItem_KnownHash(m, ya, jb, yb)
	a = m.M
	if d1 == 0 {
		goto dP
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mv {
		aZ = d1
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = mv + 1
	aZ = d1
bm:
	yf = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yg = m.G22
	if yf == yg {
		goto dQ
	}
	mC = b + 308
	d2 = aZ
	cI = 0
	mD = -2147483647
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cI
	yh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yh
	d = Fn9244(m, d2, mC, mD)
	a = m.M
	if cI == 0 {
		goto ae
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mE {
		goto ae
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mF
	if mF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ae:
	mG = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mG {
		goto bn
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mH
	if mH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bn:
	if d != 0 {
		goto dS
	}
	cC = c
	cD = 0
	cE = 1047
	goto g
F:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < mt {
		dP = ja
		dQ = b
		by = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = mt + 1
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = x9
	dQ = b
	by = c
	goto o
dn:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK == 0 {
		goto dT
	}
	xF = m.G17
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, lK, xG)
	a = m.M
	if xH == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dT:
	lL = Fn9237(m, i3)
	a = m.M
	if lL == 0 {
		goto aF
	}
	bz = lL
	goto ax
do:
	lO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lO {
		goto bo
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lP
	if lP != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bo:
	lQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lQ {
		goto bp
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lR
	if lR != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bp:
	if lM != 0 {
		goto F
	}
	lS = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[213])))
	i4 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[221])))
	xJ = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	dV = m.Env.X_PyDict_GetItem_KnownHash(m, xI, i4, xJ)
	a = m.M
	if dV == 0 {
		goto dU
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lT {
		ap = dV
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = lT + 1
	ap = dV
bq:
	lW = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[213])))
	i5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[222])))
	xO = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, xN, i5, xO)
	a = m.M
	if dW == 0 {
		goto dV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lX {
		cG = dW
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = lX + 1
	cG = dW
br:
	l2 = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[213])))
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[223])))
	xT = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	dX = m.Env.X_PyDict_GetItem_KnownHash(m, xS, i6, xT)
	a = m.M
	if dX == 0 {
		goto dW
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l3 {
		dY = dX
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = l3 + 1
	dY = dX
bs:
	l6 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[213])))
	i7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[224])))
	xY = *(*int32)(unsafe.Add(a, uint32(i7)+12))
	dZ = m.Env.X_PyDict_GetItem_KnownHash(m, xX, i7, xY)
	a = m.M
	if dZ == 0 {
		goto dX
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < l7 {
		gR = dZ
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l7 + 1
	gR = dZ
bt:
	bc = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bc != 0 {
		goto dY
	}
	ma = 0
	iq = 1044
	ir = ma
	is = ma
	it = gR
	iu = dY
	iv = cG
	goto s
dU:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto dZ
	}
	xK = m.G17
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_GivenExceptionMatches(m, lU, xL)
	a = m.M
	if xM == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	lV = Fn9237(m, i4)
	a = m.M
	if lV == 0 {
		goto aG
	}
	ap = lV
	goto bq
dV:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto d0
	}
	xP = m.G17
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_GivenExceptionMatches(m, lY, xQ)
	a = m.M
	if xR == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	lZ = Fn9237(m, i5)
	a = m.M
	if lZ == 0 {
		goto aH
	}
	cG = lZ
	goto br
dW:
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto d1
	}
	xU = m.G17
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	xW = m.Env.PyErr_GivenExceptionMatches(m, l4, xV)
	a = m.M
	if xW == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	l5 = Fn9237(m, i6)
	a = m.M
	if l5 == 0 {
		goto aI
	}
	dY = l5
	goto bs
dX:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto d2
	}
	xZ = m.G17
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_GivenExceptionMatches(m, l8, x0)
	a = m.M
	if x1 == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	l9 = Fn9237(m, i7)
	a = m.M
	if l9 == 0 {
		goto aJ
	}
	gR = l9
	goto bt
dY:
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = gR
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = cG
	x2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	x3 = m.G22
	if x2 == x3 {
		goto d3
	}
	mf = b + 308
	cH = 0
	mg = -2147483646
	d0 = ap
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bc
	x4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x4
	aq = Fn9244(m, d0, mf, mg)
	a = m.M
	if cH == 0 {
		goto af
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mh {
		goto af
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mi
	if mi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
af:
	mj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mj {
		goto bu
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mk
	if mk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bu:
	ml = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bv:
	mn = 0
	if aq != 0 {
		goto d5
	}
	cC = c
	cD = mn
	cE = 1044
	goto g
d3:
	i8 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	mb = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < mb {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = mb + 1
d6:
	mc = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < mc {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = mc + 1
d7:
	md = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < md {
		goto bw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = me
	if me != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bw:
	mf = b + 304
	cH = i9
	mg = 3
	d0 = i8
	goto d4
d5:
	x5 = m.G12
	if aq == x5 {
		goto bx
	}
	x6 = m.G11
	if aq == x6 {
		goto bx
	}
	x7 = m.G5
	if aq != x7 {
		goto d8
	}
bx:
	x8 = m.G12
	mq = base.B2i32(aq == x8)
d9:
	mr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
by:
	if mq == 0 {
		goto dO
	}
	goto F
d8:
	mo = 0
	mp = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if mo <= mp {
		mq = mp
		goto d9
	}
	ad = 0
	co = aq
	cp = ad
	cq = 1044
	cr = ad
	cs = ad
	ct = mo
	cu = ad
	cv = ad
	cw = ad
	cx = ad
	cy = ad
	cz = ad
	cA = ad
	cB = ad
	goto n
dP:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto ea
	}
	yc = m.G17
	yd = *(*int32)(unsafe.Add(a, uint32(yc)))
	ye = m.Env.PyErr_GivenExceptionMatches(m, mw, yd)
	a = m.M
	if ye == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ea:
	mx = Fn9237(m, jb)
	a = m.M
	if mx == 0 {
		goto aK
	}
	aZ = mx
	goto bm
dQ:
	jc = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	jd = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	my = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < my {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(jd))) = my + 1
eb:
	mz = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < mz {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = mz + 1
ec:
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mA {
		goto bz
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mB
	if mB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bz:
	mC = b + 304
	d2 = jc
	cI = jd
	mD = 2
	goto dR
dS:
	yi = m.G5
	if d == yi {
		mI = 0
		f = mI
		g = mI
		goto a3
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[225])))
	bd = Fn9222(m, yk)
	a = m.M
	if bd != 0 {
		goto ed
	}
	mS = 0
ee:
	d4 = 0
	F = b
	G = c
	H = mS
	I = 1049
	J = d
	K = d4
	L = d4
	N = d4
	O = d4
	P = d4
	goto c
ef:
	cJ = Fn9437(m, e)
	a = m.M
	if cJ != 0 {
		goto eg
	}
	h = mR
	i = 1050
	goto a
ed:
	yl = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ym = m.G22
	if yl == ym {
		goto eh
	}
	mN = b + 308
	d3 = bd
	jg = 0
	mO = -2147483647
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jg
	yn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yn
	e = Fn9244(m, d3, mN, mO)
	a = m.M
	Fn9202(m, jg)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < mP {
		goto bA
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = mQ
	if mQ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bA:
	mR = 0
	if e != 0 {
		goto ef
	}
	mS = mR
	goto ee
eh:
	je = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < mJ {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = mJ + 1
ej:
	mK = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < mK {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(je))) = mK + 1
ek:
	mL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mL {
		goto bB
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mM
	if mM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bB:
	mN = b + 304
	d3 = je
	jg = jf
	mO = 2
	goto ei
eg:
	ar = Fn9438(m, cJ)
	a = m.M
	if ar == 0 {
		bR = cJ
		bS = 1050
		bT = 0
		goto j
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mT {
		goto bC
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mU
	if mU != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bC:
	yo = m.G12
	if ar == yo {
		goto bD
	}
	yp = m.G11
	if ar == yp {
		goto bD
	}
	yq = m.G5
	if ar != yq {
		goto el
	}
bD:
	yr = m.G12
	mX = base.B2i32(ar == yr)
em:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bE
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bE:
	if mX == 0 {
		goto en
	}
	m0 = 0
	jh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < m1 {
		bl = jh
		bm = m0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = m1 + 1
	ys = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = ys
	bm = m0
	goto e
el:
	mV = 0
	mW = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if mV <= mW {
		mX = mW
		goto em
	}
	a0 = 0
	eV = a0
	eW = ar
	eX = 1050
	eY = d
	eZ = a0
	e0 = a0
	e1 = a0
	e2 = a0
	e3 = a0
	e4 = a0
	e5 = e
	e6 = a0
	e7 = a0
	e8 = mV
	goto G
en:
	m2 = 0
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[226])))
	d5 = Fn9222(m, yu)
	a = m.M
	if d5 == 0 {
		h = m2
		i = 1054
		goto a
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < m3 {
		goto bF
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = m4
	if m4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bF:
	if d != d5 {
		goto eo
	}
	ji = 0
	cK = Fn9369(m, e, ji, ji)
	a = m.M
	if cK != 0 {
		goto ep
	}
	h = ji
	i = 1055
	goto a
eo:
	m9 = 1056
	yz = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[227])))
	be = Fn9222(m, yA)
	a = m.M
	if be == 0 {
		h = m2
		i = m9
		goto a
	}
	yB = *(*int32)(unsafe.Add(a, uint32(be)+4))
	yC = m.G22
	if yB == yC {
		goto eq
	}
	ne = b + 308
	d6 = be
	jm = 0
	nf = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = jm
	as = Fn9244(m, d6, ne, nf)
	a = m.M
	Fn9202(m, jm)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ng {
		goto bG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nh
	if nh != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bG:
	gT = 0
	if as == gT {
		h = gT
		i = m9
		goto a
	}
	yD = m.G12
	if as == yD {
		goto bH
	}
	yE = m.G11
	if as == yE {
		goto bH
	}
	yF = m.G5
	if as != yF {
		goto es
	}
bH:
	yG = m.G12
	nk = base.B2i32(as == yG)
et:
	nl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nl {
		goto bI
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nm
	if nm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	if nk == 0 {
		goto eu
	}
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[228])))
	bf = Fn9222(m, yI)
	a = m.M
	if bf != 0 {
		goto ev
	}
	h = gT
	i = 1057
	goto a
ep:
	yv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(yv)+12))
	if m5 != 0 {
		goto ew
	}
	m6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m6 + 36122
	yw = m.G14
	yx = *(*int32)(unsafe.Add(a, uint32(yw)))
	yy = m.Env.PyErr_Format(m, yx, m6+50000, b+64)
	a = m.M
ex:
	rR = 1055
	rS = 0
	rT = cK
	goto a6
ey:
	jj = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m7 {
		bl = gS
		bm = jj
		goto e
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m8
	if m8 != 0 {
		bl = gS
		bm = jj
		goto e
	}
	rO = gS
	rP = jj
	rQ = cK
	goto a7
ew:
	gS = Fn9436(m, m5, cK)
	a = m.M
	if gS != 0 {
		goto ey
	}
	goto ex
eq:
	jk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(be)+12))
	na = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < na {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = na + 1
ez:
	nb = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < nb {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = nb + 1
eA:
	nc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nc {
		goto bJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nd
	if nd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bJ:
	ne = b + 304
	d6 = jk
	jm = jl
	nf = 2
	goto er
es:
	ni = 0
	nj = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if ni <= nj {
		nk = nj
		goto et
	}
	a1 = 0
	co = as
	cp = a1
	cq = 1056
	cr = d
	cs = a1
	ct = ni
	cu = a1
	cv = a1
	cw = a1
	cx = a1
	cy = e
	cz = a1
	cA = a1
	cB = a1
	goto n
eu:
	yM = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[229])))
	cL = Fn9222(m, yN)
	a = m.M
	if cL != 0 {
		goto eB
	}
	h = gT
	i = 1059
	goto a
ev:
	nn = 1057
	jn = 0
	ae = Fn9439(m, c, e)
	a = m.M
	if ae == jn {
		bR = bf
		bS = nn
		bT = jn
		goto j
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	yK = m.G32
	if yJ != yK {
		goto eC
	}
	no = *(*int32)(unsafe.Add(a, uint32(ae)))
	if no <= 1073741823 {
		goto eD
	}
	bh = ae
ag:
	gV = Fn9224(m, bf, bh)
	a = m.M
	if gV != 0 {
		goto eE
	}
	d7 = 0
	jW = bf
	jX = 1057
	jY = d7
	jZ = d7
	j0 = d7
	j1 = d7
	j2 = d7
	j3 = bh
	goto aa
bK:
	if 1073741823 < jo {
		bh = gU
		goto ag
	}
	nr = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nr
	if nr != 0 {
		bh = gU
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	bh = gU
	goto ag
eC:
	nq = m.Env.PySequence_Tuple(m, ae)
	a = m.M
	if nq != 0 {
		goto eF
	}
	bg = 0
	e9 = bf
	fa = bg
	fb = nn
	fc = d
	fd = bg
	fe = bg
	ff = ae
	fg = bg
	fh = bg
	fi = bg
	fj = e
	fk = bg
	fl = bg
	fm = jn
	goto aA
eD:
	np = no + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = np
	jo = np
	gU = ae
	goto bK
eF:
	yL = *(*int32)(unsafe.Add(a, uint32(ae)))
	jo = yL
	gU = nq
	goto bK
eE:
	ns = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ns {
		goto bL
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = nt
	if nt != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	jp = 0
	nu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nu {
		bl = gV
		bm = jp
		goto e
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = nv
	if nv != 0 {
		bl = gV
		bm = jp
		goto e
	}
	rO = gV
	rP = jp
	rQ = bh
	goto a7
eB:
	nw = m.Env.PyObject_IsSubclass(m, d, cL)
	a = m.M
	if nw == -1 {
		gW = 0
		eM = 1059
		eN = gW
		eO = cL
		eP = e
		eQ = gW
		eR = gW
		eS = gW
		goto p
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nx {
		goto bM
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ny
	if ny != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bM:
	if nw == 0 {
		goto bk
	}
	yO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(yO)+8))
	if gX == 0 {
		nz = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = nz + 36762
		yP = m.G14
		yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
		yR = m.Env.PyErr_Format(m, yQ, nz+50000, b+224)
		a = m.M
		h = 0
		i = 1060
		goto a
	}
	yS = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[230])))
	yT = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(yT)+72))
	if nB == 0 {
		goto eG
	}
	yU = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, gX, nA)
	a = m.M
	cM = yU
eH:
	cN = 0
	if cM != 0 {
		goto eI
	}
	h = cN
	i = 1060
	goto a
eG:
	yV = m.Env.PyObject_GetAttr(m, gX, nA)
	a = m.M
	cM = yV
	goto eH
eI:
	nC = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nC {
		goto bN
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nD
	if nD != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bN:
	yW = m.G5
	if cM != yW {
		goto ah
	}
	yX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(yX)+8))
	if gY != 0 {
		goto eJ
	}
	nE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nE + 36762
	yY = m.G14
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, nE+50000, b+240)
	a = m.M
	h = cN
	i = 1061
	goto a
ah:
	zf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+16))
	if zg != 0 {
		goto eK
	}
	nO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = nO + 10208
	zh = m.G14
	zi = *(*int32)(unsafe.Add(a, uint32(zh)))
	zj = m.Env.PyErr_Format(m, zi, nO+50000, b+272)
	a = m.M
	h = cN
	i = 1064
	goto a
eJ:
	y1 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[231])))
	y2 = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if nG == 0 {
		goto eL
	}
	y3 = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, gY, nF)
	a = m.M
	cO = y3
eM:
	if cO != 0 {
		goto eN
	}
	h = cN
	i = 1061
	goto a
eL:
	y4 = m.Env.PyObject_GetAttr(m, gY, nF)
	a = m.M
	cO = y4
	goto eM
eN:
	nH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nH {
		goto bO
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nI
	if nI != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bO:
	y5 = m.G5
	if cO != y5 {
		goto ah
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(y6)+8))
	if gZ == 0 {
		nJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = nJ + 36762
		y7 = m.G14
		y8 = *(*int32)(unsafe.Add(a, uint32(y7)))
		y9 = m.Env.PyErr_Format(m, y8, nJ+50000, b+256)
		a = m.M
		h = cN
		i = 1062
		goto a
	}
	za = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[232])))
	zb = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(zb)+72))
	if nL == 0 {
		goto eO
	}
	zc = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, gZ, nK)
	a = m.M
	cP = zc
eP:
	if cP != 0 {
		goto eQ
	}
	h = cN
	i = 1062
	goto a
eO:
	zd = m.Env.PyObject_GetAttr(m, gZ, nK)
	a = m.M
	cP = zd
	goto eP
eQ:
	nM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nM {
		goto bP
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nN
	if nN != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bP:
	ze = m.G5
	if cP == ze {
		goto bk
	}
	goto ah
eK:
	nP = 0
	a2 = m.Env.PySet_New(m, nP)
	a = m.M
	if a2 == 0 {
		h = nP
		i = 1064
		goto a
	}
	nQ = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[230])))
	zm = m.Env.PySet_Add(m, a2, zl)
	a = m.M
	if zm < nQ {
		hO = nQ
		goto w
	}
	nR = 0
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[231])))
	zp = m.Env.PySet_Add(m, a2, zo)
	a = m.M
	if zp < nR {
		hO = nR
		goto w
	}
	jq = 0
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[232])))
	zs = m.Env.PySet_Add(m, a2, zr)
	a = m.M
	if zs < jq {
		hO = jq
		goto w
	}
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+16))
	g0 = Fn9382(m, zt+879316, zv, a2)
	a = m.M
	if g0 == 0 {
		hO = jq
		goto w
	}
	nS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nS {
		goto bQ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nT
	if nT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bQ:
	nU = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < nU {
		goto bR
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = nV
	if nV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bR:
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[233])))
	o = Fn9222(m, zx)
	a = m.M
	if o == 0 {
		h = 0
		i = 1065
		goto a
	}
	jr = 0
	bA = Fn9369(m, e, jr, jr)
	a = m.M
	if bA == 0 {
		bR = o
		bS = 1066
		bT = jr
		goto j
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	nW = *(*int32)(unsafe.Add(a, uint32(zz)+12))
	if nW == 0 {
		js = 0
		rv = o
		rw = zy + 36122
		rx = bA
		ry = 1066
		rz = js
		rA = js
		rB = js
		goto a9
	}
	af = Fn9436(m, nW, bA)
	a = m.M
	if af != 0 {
		goto dL
	}
	nX = o
	nY = bA
	nZ = 1066
	n0 = d
	n1 = e
	goto dp
eR:
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(zJ)+8))
	if g3 != 0 {
		goto eS
	}
	ro = o
	rp = zI + 36762
	rq = ag
	rr = 1068
	rs = af
	rt = 0
	goto ba
dM:
	zE = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[230])))
	zF = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(zF)+72))
	if n6 == 0 {
		goto eT
	}
	zG = m.T0[n6].(func(*base.Module, int32, int32) int32)(m, g2, n5)
	a = m.M
	ag = zG
eU:
	if ag != 0 {
		goto eR
	}
	goto dN
eT:
	zH = m.Env.PyObject_GetAttr(m, g2, n5)
	a = m.M
	ag = zH
	goto eU
eS:
	zK = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[231])))
	zL = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if n8 == 0 {
		goto eV
	}
	zM = m.T0[n8].(func(*base.Module, int32, int32) int32)(m, g3, n7)
	a = m.M
	a3 = zM
eW:
	if a3 != 0 {
		goto eX
	}
	jt = 0
	rg = o
	rh = ag
	ri = jt
	rj = 1068
	rk = af
	rl = jt
	rm = jt
	goto bb
eV:
	zN = m.Env.PyObject_GetAttr(m, g3, n7)
	a = m.M
	a3 = zN
	goto eW
eX:
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g4 = *(*int32)(unsafe.Add(a, uint32(zP)+8))
	if g4 == 0 {
		n9 = 0
		hG = o
		hH = zO + 36762
		hI = ag
		hJ = 1069
		hK = af
		hL = a3
		hM = n9
		hN = n9
		goto x
	}
	zQ = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[232])))
	zR = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(zR)+72))
	if ob == 0 {
		goto eY
	}
	zS = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, g4, oa)
	a = m.M
	bC = zS
eZ:
	if bC != 0 {
		goto e0
	}
	g5 = 0
	cd = o
	ce = ag
	cf = g5
	cg = 1069
	ch = d
	ci = af
	cj = a3
	ck = g5
	cl = e
	cm = g5
	cn = g5
	goto k
eY:
	zT = m.Env.PyObject_GetAttr(m, g4, oa)
	a = m.M
	bC = zT
	goto eZ
e0:
	zU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	zV = m.G22
	if zU == zV {
		goto e1
	}
	cQ = o
	og = b + 304 | 4
	oh = -2147483647
	g6 = 0
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	zW = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[234])))
	if bD == 0 {
		ow = cQ
		ox = ag
		oy = g6
		oz = af
		oA = a3
		oB = bC
		goto e3
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < oi {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = oi + 1
e4:
	oj = m.Env.PyObject_Vectorcall(m, cQ, og, oh, bD)
	a = m.M
	Fn9202(m, g6)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ok {
		goto bS
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ol
	if ol != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	om = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < om {
		goto bT
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = on
	if on != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bT:
	oo = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oo {
		goto bU
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = op
	if op != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bU:
	oq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oq {
		goto bV
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = or
	if or != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bV:
	os = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < os {
		goto bW
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ot
	if ot != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bW:
	ou = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ou {
		goto bX
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ov
	if ov != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bX:
	if oj != 0 {
		jL = oj
		goto ad
	}
	cR = 0
	ow = cR
	ox = cR
	oy = cR
	oz = cR
	oA = cR
	oB = cR
e3:
	q8 = ow
	q9 = ox
	ra = 1065
	rb = 0
	rc = oy
	rd = oz
	re = oA
	rf = oB
	goto bc
e1:
	ju = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < oc {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(jv))) = oc + 1
e5:
	od = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < od {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = od + 1
e6:
	oe = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bY:
	cQ = ju
	og = b + 304
	oh = 2
	g6 = jv
	goto e2
dK:
	oD = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < oD {
		goto bZ
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = oE
	if oE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bZ:
	if oC == 0 {
		goto b0
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(zZ)+8))
	if g7 != 0 {
		goto e7
	}
	oF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oF + 36762
	z0 = m.G14
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)))
	z2 = m.Env.PyErr_Format(m, z1, oF+50000, b+160)
	a = m.M
	goto bd
b0:
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[235])))
	cW = Fn9222(m, AR)
	a = m.M
	if cW == 0 {
		goto bh
	}
	ps = m.Env.PyObject_IsSubclass(m, d, cW)
	a = m.M
	if ps != -1 {
		goto e8
	}
	bR = cW
	bS = 1076
	bT = 0
	goto j
e7:
	z3 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[230])))
	z4 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(z4)+72))
	if oH == 0 {
		goto e9
	}
	z5 = m.T0[oH].(func(*base.Module, int32, int32) int32)(m, g7, oG)
	a = m.M
	cT = z5
fa:
	d8 = 0
	jw = 1072
	if cT == d8 {
		h = d8
		i = jw
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < oI {
		goto b1
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oJ
	if oJ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b1:
	z7 = m.G5
	if cT != z7 {
		goto b2
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(z8)+8))
	if g8 != 0 {
		goto fb
	}
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oK + 36762
	z9 = m.G14
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	Ab = m.Env.PyErr_Format(m, Aa, oK+50000, b+176)
	a = m.M
	h = d8
	i = jw
	goto a
e9:
	z6 = m.Env.PyObject_GetAttr(m, g7, oG)
	a = m.M
	cT = z6
	goto fa
b2:
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+16))
	if Ai != 0 {
		goto fc
	}
	oP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oP + 10208
	Aj = m.G14
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = m.Env.PyErr_Format(m, Ak, oP+50000, b+192)
	a = m.M
	h = d8
	i = 1073
	goto a
fb:
	Ac = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[231])))
	Ad = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(Ad)+72))
	if oM == 0 {
		goto fd
	}
	Ae = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, g8, oL)
	a = m.M
	cU = Ae
fe:
	if cU == 0 {
		h = d8
		i = jw
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oN {
		goto b3
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oO
	if oO != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
b3:
	Ag = m.G5
	if cU == Ag {
		goto b0
	}
	goto b2
fd:
	Af = m.Env.PyObject_GetAttr(m, g8, oL)
	a = m.M
	cU = Af
	goto fe
fc:
	oQ = 0
	bi = m.Env.PySet_New(m, oQ)
	a = m.M
	if bi == 0 {
		h = oQ
		i = 1073
		goto a
	}
	oR = 0
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[230])))
	Ao = m.Env.PySet_Add(m, bi, An)
	a = m.M
	if Ao < oR {
		jV = oR
		goto ac
	}
	jx = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[231])))
	Ar = m.Env.PySet_Add(m, bi, Aq)
	a = m.M
	if Ar < jx {
		jV = jx
		goto ac
	}
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(At)+16))
	g9 = Fn9382(m, As+879316, Au, bi)
	a = m.M
	if g9 == 0 {
		jV = jx
		goto ac
	}
	oS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oS {
		goto b4
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oT
	if oT != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b4:
	oU = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < oU {
		goto b5
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = oV
	if oV != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
b5:
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[236])))
	v = Fn9222(m, Aw)
	a = m.M
	if v == 0 {
		h = 0
		i = 1074
		goto a
	}
	jy = 0
	bE = Fn9369(m, e, jy, jy)
	a = m.M
	if bE == 0 {
		q5 = jy
		q6 = 1074
		q7 = v
		goto be
	}
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(Ay)+12))
	if oW == 0 {
		qU = Ax + 36122
		qV = 1074
		qW = v
		qX = 0
		qY = bE
		goto bg
	}
	a4 = Fn9436(m, oW, bE)
	a = m.M
	if a4 == 0 {
		jz = 0
		ho = 1074
		hp = v
		hq = jz
		hr = jz
		hs = jz
		ht = bE
		goto y
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < oX {
		goto b6
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = oY
	if oY != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
b6:
	Az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(Az)+8))
	if ha != 0 {
		goto ff
	}
	oZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = oZ + 36762
	AA = m.G14
	AB = *(*int32)(unsafe.Add(a, uint32(AA)))
	AC = m.Env.PyErr_Format(m, AB, oZ+50000, b+208)
	a = m.M
fg:
	bF = 0
	f1 = bF
	f2 = b
	f3 = c
	f4 = 1074
	f5 = d
	f6 = bF
	f7 = v
	f8 = bF
	f9 = bF
	ga = a4
	gb = e
	gc = bF
	gd = bF
	ge = bF
	goto aC
fh:
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(AI)+8))
	if hb != 0 {
		goto fi
	}
	qZ = AH + 36762
	q0 = 1074
	q1 = v
	q2 = 0
	q3 = a4
	q4 = a5
	goto bf
ff:
	AD = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[230])))
	AE = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(AE)+72))
	if o1 == 0 {
		goto fj
	}
	AF = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ha, o0)
	a = m.M
	a5 = AF
fk:
	if a5 != 0 {
		goto fh
	}
	goto fg
fj:
	AG = m.Env.PyObject_GetAttr(m, ha, o0)
	a = m.M
	a5 = AG
	goto fk
fi:
	AJ = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[231])))
	AK = *(*int32)(unsafe.Add(a, uint32(hb)+4))
	o3 = *(*int32)(unsafe.Add(a, uint32(AK)+72))
	if o3 == 0 {
		goto fl
	}
	AL = m.T0[o3].(func(*base.Module, int32, int32) int32)(m, hb, o2)
	a = m.M
	bG = AL
fm:
	if bG != 0 {
		goto fn
	}
	o4 = 0
	ho = 1074
	hp = v
	hq = o4
	hr = o4
	hs = a4
	ht = a5
	goto y
fl:
	AM = m.Env.PyObject_GetAttr(m, hb, o2)
	a = m.M
	bG = AM
	goto fm
fn:
	AN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	AO = m.G22
	if AN == AO {
		goto fo
	}
	o9 = b + 304 | 4
	hc = 0
	pa = -2147483647
	cV = v
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hc
	AP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[237])))
	if bH == 0 {
		pn = bG
		po = hc
		pp = cV
		pq = a4
		pr = a5
		goto fq
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pb {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = pb + 1
fr:
	pc = m.Env.PyObject_Vectorcall(m, cV, o9, pa, bH)
	a = m.M
	Fn9202(m, hc)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pd {
		goto b7
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pe
	if pe != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b7:
	pf = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pf {
		goto b8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pg
	if pg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
b8:
	ph = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ph {
		goto b9
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = pi
	if pi != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b9:
	pj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < pj {
		goto ca
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = pk
	if pk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ca:
	pl = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pl {
		goto cb
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pm
	if pm != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cb:
	if pc != 0 {
		jL = pc
		goto ad
	}
	d9 = 0
	pn = d9
	po = d9
	pp = d9
	pq = d9
	pr = d9
fq:
	jC = 0
	hv = jC
	hw = pn
	hx = po
	hy = 1074
	hz = d
	hA = pp
	hB = jC
	hC = jC
	hD = pq
	hE = pr
	hF = e
	goto ab
fo:
	jA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < o5 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(jB))) = o5 + 1
fs:
	o6 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < o6 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = o6 + 1
ft:
	o7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < o7 {
		goto cc
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = o8
	if o8 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cc:
	o9 = b + 304
	hc = jB
	pa = 2
	cV = jA
	goto fp
e8:
	pt = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < pt {
		goto cd
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = pu
	if pu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cd:
	if ps == 0 {
		goto bj
	}
	AS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(AS)+8))
	if hd == 0 {
		pv = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = pv + 36762
		AT = m.G14
		AU = *(*int32)(unsafe.Add(a, uint32(AT)))
		AV = m.Env.PyErr_Format(m, AU, pv+50000, b+96)
		a = m.M
		goto bh
	}
	AW = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[230])))
	AX = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	px = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if px == 0 {
		goto fu
	}
	AY = m.T0[px].(func(*base.Module, int32, int32) int32)(m, hd, pw)
	a = m.M
	cX = AY
fv:
	ea = 0
	jD = 1076
	if cX == ea {
		h = ea
		i = jD
		goto a
	}
	py = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ce:
	A0 = m.G5
	if cX != A0 {
		goto cf
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	he = *(*int32)(unsafe.Add(a, uint32(A1)+8))
	if he != 0 {
		goto fw
	}
	pA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = pA + 36762
	A2 = m.G14
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)))
	A4 = m.Env.PyErr_Format(m, A3, pA+50000, b+112)
	a = m.M
	h = ea
	i = jD
	goto a
fu:
	AZ = m.Env.PyObject_GetAttr(m, hd, pw)
	a = m.M
	cX = AZ
	goto fv
cf:
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+16))
	if Bb != 0 {
		goto fx
	}
	pF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pF + 10208
	Bc = m.G14
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	Be = m.Env.PyErr_Format(m, Bd, pF+50000, b+128)
	a = m.M
	h = ea
	i = 1077
	goto a
fw:
	A5 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[231])))
	A6 = *(*int32)(unsafe.Add(a, uint32(he)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if pC == 0 {
		goto fy
	}
	A7 = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, he, pB)
	a = m.M
	cY = A7
fz:
	if cY == 0 {
		h = ea
		i = jD
		goto a
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pD {
		goto cg
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pE
	if pE != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
cg:
	A9 = m.G5
	if cY == A9 {
		goto bj
	}
	goto cf
fy:
	A8 = m.Env.PyObject_GetAttr(m, he, pB)
	a = m.M
	cY = A8
	goto fz
fx:
	pG = 0
	at = m.Env.PySet_New(m, pG)
	a = m.M
	if at == 0 {
		h = pG
		i = 1077
		goto a
	}
	pH = 0
	jE = 1077
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[230])))
	Bh = m.Env.PySet_Add(m, at, Bg)
	a = m.M
	if Bh < pH {
		bR = at
		bS = jE
		bT = pH
		goto j
	}
	jF = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[231])))
	Bk = m.Env.PySet_Add(m, at, Bj)
	a = m.M
	if Bk < jF {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Bn = *(*int32)(unsafe.Add(a, uint32(Bm)+16))
	hf = Fn9382(m, Bl+879316, Bn, at)
	a = m.M
	if hf == 0 {
		bR = at
		bS = jE
		bT = jF
		goto j
	}
	pI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ch:
	pK = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ci:
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[238])))
	s = Fn9222(m, Bp)
	a = m.M
	if s == 0 {
		h = 0
		i = 1078
		goto a
	}
	jG = 0
	bI = Fn9369(m, e, jG, jG)
	a = m.M
	if bI == 0 {
		qQ = 1078
		qR = jG
		qS = 0
		qT = s
		goto bi
	}
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(Br)+12))
	if pM == 0 {
		pN = 0
		ro = pN
		rp = Bq + 36122
		rq = bI
		rr = 1078
		rs = s
		rt = pN
		goto ba
	}
	au = Fn9436(m, pM, bI)
	a = m.M
	if au == 0 {
		hg = 0
		rg = hg
		rh = bI
		ri = hg
		rj = 1078
		rk = s
		rl = hg
		rm = hg
		goto bb
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < pO {
		goto cj
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = pP
	if pP != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cj:
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(Bt)+8))
	if hh == 0 {
		qU = Bs + 36762
		qV = 1078
		qW = 0
		qX = s
		qY = au
		goto bg
	}
	Bu = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[230])))
	Bv = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(Bv)+72))
	if pR == 0 {
		goto fA
	}
	Bw = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, hh, pQ)
	a = m.M
	a6 = Bw
fB:
	if a6 != 0 {
		goto fC
	}
	jH = 0
	ho = 1078
	hp = jH
	hq = jH
	hr = s
	hs = jH
	ht = au
	goto y
fA:
	Bx = m.Env.PyObject_GetAttr(m, hh, pQ)
	a = m.M
	a6 = Bx
	goto fB
fC:
	By = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(Bz)+8))
	if hi == 0 {
		jI = 0
		hG = jI
		hH = By + 36762
		hI = a6
		hJ = 1078
		hK = s
		hL = jI
		hM = au
		hN = jI
		goto x
	}
	BA = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[231])))
	BB = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(BB)+72))
	if pT == 0 {
		goto fD
	}
	BC = m.T0[pT].(func(*base.Module, int32, int32) int32)(m, hi, pS)
	a = m.M
	bJ = BC
fE:
	if bJ != 0 {
		goto fF
	}
	eb = 0
	cd = eb
	ce = a6
	cf = eb
	cg = 1078
	ch = d
	ci = s
	cj = eb
	ck = au
	cl = e
	cm = eb
	cn = eb
	goto k
fD:
	BD = m.Env.PyObject_GetAttr(m, hi, pS)
	a = m.M
	bJ = BD
	goto fE
fF:
	BE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	BF = m.G22
	if BE == BF {
		goto fG
	}
	hj = 0
	pY = b + 304 | 4
	pZ = -2147483647
	cZ = s
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hj
	BG = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[237])))
	if bK == 0 {
		qc = hj
		qd = a6
		qe = cZ
		qf = bJ
		qg = au
		goto fI
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p0 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = p0 + 1
fJ:
	p1 = m.Env.PyObject_Vectorcall(m, cZ, pY, pZ, bK)
	a = m.M
	Fn9202(m, hj)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < p2 {
		goto ck
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = p3
	if p3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ck:
	p4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p4 {
		goto cl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p5
	if p5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cl:
	p6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < p6 {
		goto cm
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = p7
	if p7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cm:
	p8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < p8 {
		goto cn
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = p9
	if p9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cn:
	qa = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qa {
		goto co
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qb
	if qb != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
co:
	if p1 != 0 {
		jL = p1
		goto ad
	}
	ec = 0
	qc = ec
	qd = ec
	qe = ec
	qf = ec
	qg = ec
fI:
	qh = 0
	q8 = qc
	q9 = qd
	ra = 1078
	rb = qh
	rc = qh
	rd = qe
	re = qf
	rf = qg
	goto bc
fG:
	jJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < pU {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = pU + 1
fK:
	pV = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < pV {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = pV + 1
fL:
	pW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pW {
		goto cp
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pX
	if pX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cp:
	hj = jK
	pY = b + 304
	pZ = 2
	cZ = jJ
	goto fH
dJ:
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[229])))
	ed = Fn9222(m, BK)
	a = m.M
	if ed == 0 {
		q5 = 0
		q6 = 1080
		q7 = c0
		goto be
	}
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[219])))
	hk = Fn9222(m, BM)
	a = m.M
	if hk == 0 {
		qQ = 1080
		qR = c0
		qS = 0
		qT = ed
		goto bi
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[235])))
	hl = Fn9222(m, BO)
	a = m.M
	if hl != 0 {
		goto fM
	}
	qi = 0
fN:
	qj = 0
	jW = qj
	jX = 1080
	jY = c0
	jZ = 0
	j0 = ed
	j1 = qi
	j2 = qj
	j3 = hk
	goto aa
fO:
	j = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if j != 0 {
		goto fP
	}
	ee = 0
	S = ee
	B = jM
	T = hk
	U = 1080
	V = d
	W = c0
	X = ee
	Y = ed
	Z = hl
	aa = ee
	ab = e
	ac = ee
	E = ee
	goto d
fM:
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[239])))
	jM = Fn9222(m, BQ)
	a = m.M
	if jM != 0 {
		goto fO
	}
	qi = hl
	goto fN
fP:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = jM
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hk
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c0
	ef = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ef {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef + 1
	if ef == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ef
	if ef != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	qk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qk {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = qk + 1
fQ:
	p = 0
	Fn9202(m, p)
	a = m.M
	eg = 1081
	BR = m.Env.PyObject_IsSubclass(m, d, c1)
	a = m.M
	switch BR + 1 {
	case 0:
		S = p
		B = j
		T = p
		U = eg
		V = d
		W = p
		X = p
		Y = p
		Z = p
		aa = p
		ab = e
		ac = c1
		E = p
		goto d
	case 1:
		goto fR
	default:
		a7 = c1
	}
z:
	jN = 1082
	ah = Fn9440(m, c, e)
	a = m.M
	if ah == 0 {
		ix = j
		iy = jN
		iz = d
		iA = e
		iB = a7
		iC = p
		goto r
	}
	BW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	BX = m.G32
	if BW != BX {
		goto fS
	}
	qp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if qp <= 1073741823 {
		goto fT
	}
	bj = ah
aj:
	qt = Fn9224(m, a7, bj)
	a = m.M
	if qt != 0 {
		goto fU
	}
	j7 = j
	j8 = 0
	j9 = jN
	ka = bj
	kb = e
	kc = a7
	kd = p
	goto Y
ak:
	jU = 0
	aO = qt
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jU
	aU = e
	aV = jU
	aW = jU
	aX = a7
	goto l
fV:
	qy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= qy {
		goto cq
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qz
	if qz != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
cq:
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[240])))
	c5 = Fn9222(m, B0)
	a = m.M
	if c5 != 0 {
		goto fW
	}
	qO = 0
	qP = 1084
fX:
	jT = 0
	F = b
	G = c
	H = qO
	I = qP
	J = d
	K = jT
	L = e
	N = jT
	O = jT
	P = t
	goto c
fR:
	c2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ql = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ql {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ql + 1
fY:
	Fn9202(m, c1)
	a = m.M
	bL = 0
	BS = m.Env.PyObject_IsSubclass(m, d, c2)
	a = m.M
	switch BS + 1 {
	case 0:
		S = bL
		B = j
		T = bL
		U = eg
		V = d
		W = bL
		X = bL
		Y = bL
		Z = bL
		aa = bL
		ab = e
		ac = c2
		E = p
		goto d
	case 1:
	default:
		a7 = c2
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	qm = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qm {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = qm + 1
fZ:
	Fn9202(m, c2)
	a = m.M
	bM = 0
	BT = m.Env.PyObject_IsSubclass(m, d, c3)
	a = m.M
	switch BT + 1 {
	case 0:
		S = bM
		B = j
		T = bM
		U = eg
		V = d
		W = bM
		X = bM
		Y = bM
		Z = bM
		aa = bM
		ab = e
		ac = c3
		E = p
		goto d
	case 1:
	default:
		a7 = c3
		goto z
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qn {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = qn + 1
f0:
	Fn9202(m, c3)
	a = m.M
	bN = 0
	BU = m.Env.PyObject_IsSubclass(m, d, c4)
	a = m.M
	switch BU + 1 {
	case 0:
		S = bN
		B = j
		T = bN
		U = eg
		V = d
		W = bN
		X = bN
		Y = bN
		Z = bN
		aa = bN
		ab = e
		ac = c4
		E = p
		goto d
	case 1:
	default:
		a7 = c4
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qo {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = qo + 1
f1:
	Fn9202(m, c4)
	a = m.M
	bO = 0
	BV = m.Env.PyObject_IsSubclass(m, d, t)
	a = m.M
	switch BV + 1 {
	case 0:
		S = bO
		B = j
		T = bO
		U = eg
		V = d
		W = bO
		X = bO
		Y = bO
		Z = bO
		aa = bO
		ab = e
		ac = t
		E = p
		goto d
	case 1:
		goto fV
	default:
		a7 = t
		goto z
	}
cr:
	if 1073741823 < jO {
		bj = hm
		goto aj
	}
	qs = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qs
	if qs != 0 {
		bj = hm
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bj = hm
	goto aj
fS:
	qr = m.Env.PySequence_Tuple(m, ah)
	a = m.M
	if qr != 0 {
		goto f2
	}
	hW = j
	hX = 0
	hY = jN
	hZ = ah
	h0 = e
	h1 = a7
	h2 = p
	goto v
fT:
	qq = qp + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = qq
	jO = qq
	hm = ah
	goto cr
f2:
	BY = *(*int32)(unsafe.Add(a, uint32(ah)))
	jO = BY
	hm = qr
	goto cr
fU:
	qu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < qu {
		goto cs
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = qv
	if qv != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cs:
	qw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qw {
		goto ak
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qx
	if qx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto ak
fW:
	qA = m.Env.PyObject_IsSubclass(m, d, c5)
	a = m.M
	if qA == -1 {
		ix = c5
		iy = 1084
		iz = d
		iA = e
		iB = t
		iC = 0
		goto r
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qB {
		goto ct
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qC
	if qC != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
ct:
	if qA == 0 {
		f = e
		g = t
		goto a3
	}
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[240])))
	ai = Fn9222(m, B2)
	a = m.M
	if ai == 0 {
		qO = 0
		qP = 1085
		goto fX
	}
	qD = 1085
	jP = 0
	c6 = Fn9369(m, e, jP, jP)
	a = m.M
	if c6 == 0 {
		ix = ai
		iy = qD
		iz = d
		iA = e
		iB = t
		iC = jP
		goto r
	}
	qE = 0
	bP = Fn9369(m, e, 1, qE)
	a = m.M
	if bP == 0 {
		hW = ai
		hX = 0
		hY = qD
		hZ = c6
		h0 = e
		h1 = t
		h2 = qE
		goto v
	}
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(B4)+12))
	if qF == 0 {
		rv = 0
		rw = B3 + 36122
		rx = ai
		ry = 1085
		rz = bP
		rA = c6
		rB = t
		goto a9
	}
	jQ = 1085
	jR = Fn9436(m, qF, bP)
	a = m.M
	if jR == 0 {
		hn = 0
		cd = hn
		ce = ai
		cf = hn
		cg = jQ
		ch = d
		ci = hn
		cj = bP
		ck = c6
		cl = e
		cm = t
		cn = hn
		goto k
	}
	qG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qG {
		goto cu
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qH
	if qH != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cu:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk == 0 {
		hW = ai
		hX = jR
		hY = jQ
		hZ = c6
		h0 = e
		h1 = t
		h2 = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = jR
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = c6
	qI = Fn9224(m, ai, bk)
	a = m.M
	if qI == 0 {
		qJ = 0
		j7 = ai
		j8 = qJ
		j9 = jQ
		ka = bk
		kb = e
		kc = t
		kd = qJ
		goto Y
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qK {
		goto cv
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qL
	if qL != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cv:
	qM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < qM {
		goto cw
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = qN
	if qN != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cw:
	jS = 0
	aO = qI
	aP = b
	aQ = c
	aR = 0
	aS = d
	aT = jS
	aU = e
	aV = jS
	aW = jS
	aX = t
	goto l
dG:
	*(*int32)(unsafe.Add(a, uint32(c7))) = el + 1
	Ci = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(Ci)+84))
	if el == 1073741823 {
		hT = j4
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = el
	if el != 0 {
		hT = j4
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	hT = j4
	goto Z
dI:
	Cp = m.G5
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto dD
	}
	j7 = j6
	j8 = av
	j9 = 1090
	ka = hU
	kb = f
	kc = g
	kd = Cp
	goto Y
f3:
	CV = m.G5
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bo != 0 {
		goto dB
	}
	hW = kk
	hX = aw
	hY = 1096
	hZ = hV
	h0 = f
	h1 = g
	h2 = CV
	goto v
dE:
	r4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r4 {
		goto cx
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = r5
	if r5 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cx:
	r6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < r6 {
		goto cy
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = r7
	if r7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cy:
	if r2 == 0 {
		goto f4
	}
	Cr = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[241])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < r8 {
		c8 = kf
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(kf))) = r8 + 1
	Cs = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[241])))
	c8 = Ct
f5:
	Cu = m.G5
	r9 = *(*int32)(unsafe.Add(a, uint32(Cu)))
	if 1073741823 < r9 {
		goto cz
	}
	Cv = m.G5
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(Cv))) = sa
	if sa != 0 {
		goto cz
	}
	Cw = m.G5
	m.Env.X_Py_Dealloc(m, Cw)
	a = m.M
cz:
	Cx = m.G5
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 != 0 {
		goto f6
	}
	b9 = 0
	ca = 1093
	cb = Cx
	cc = c8
	goto h
f4:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sg {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = sg + 1
f7:
	CN = m.G25
	sh = m.Env.PyObject_IsSubclass(m, bV, CN)
	a = m.M
	CO = m.G5
	ki = 0
	kj = 1096
	if sh == -1 {
		vW = kj
		vX = CO
		vY = ki
		vZ = bV
		goto aS
	}
	si = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < si {
		goto cA
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sj
	if sj != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cA:
	if sh == 0 {
		goto a2
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < sk {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = sk + 1
f8:
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[242])))
	CR = m.G5
	hV = Fn9222(m, CQ)
	a = m.M
	if hV == 0 {
		wl = aw
		wm = kj
		wn = CR
		wo = ki
		goto aO
	}
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[243])))
	CU = m.G5
	kk = Fn9222(m, CT)
	a = m.M
	if kk != 0 {
		goto f3
	}
	sl = aw
	sm = kj
	sn = CU
	so = 0
	sp = ki
	sq = hV
	goto dF
f6:
	sb = 0
	sc = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[244])))
	Cz = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[245])))
	CA = m.Env.PyDict_SetItem(m, a8, Cy, Cz)
	a = m.M
	CB = m.G5
	if CA < sb {
		kX = CB
		kY = sb
		goto V
	}
	kg = 0
	sd = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[246])))
	CD = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[247])))
	CE = m.Env.PyDict_SetItem(m, a8, CC, CD)
	a = m.M
	CF = m.G5
	if CE < kg {
		kX = CF
		kY = kg
		goto V
	}
	em = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[248])))
	CH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[213])))
	CI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[249])))
	CJ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[250])))
	CK = m.G5
	en = Fn9225(m, em+783080, CJ, c, CI, CH, CG)
	a = m.M
	if en == 0 {
		kX = CK
		kY = kg
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(en)+76)) = a8
	eo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eo {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo + 1
	if eo == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
al:
	CL = m.G5
	se = *(*int32)(unsafe.Add(a, uint32(CL)))
	if !(se <= 1073741823) {
		y = en
		z = 0
		k = c8
		goto b
	}
	CM = m.G5
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(CM))) = sf
	kh = 0
	if sf == kh {
		di = en
		dj = kh
		dk = c8
		goto m
	}
	y = en
	z = kh
	k = c8
	goto b
dC:
	su = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < su {
		goto cB
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = sv
	if sv != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cB:
	sw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < sw {
		goto cC
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = sx
	if sx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cC:
	if ss != 0 {
		goto a2
	}
	CX = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[251])))
	sy = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < sy {
		w = kl
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = sy + 1
	CY = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[251])))
	w = CZ
f9:
	C0 = m.G5
	sz = *(*int32)(unsafe.Add(a, uint32(C0)))
	if 1073741823 < sz {
		goto cD
	}
	C1 = m.G5
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(C1))) = sA
	if sA != 0 {
		goto cD
	}
	C2 = m.G5
	m.Env.X_Py_Dealloc(m, C2)
	a = m.M
cD:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sB {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = sB + 1
ga:
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[252])))
	C5 = m.G5
	c9 = Fn9222(m, C4)
	a = m.M
	if c9 == 0 {
		kR = 1098
		kS = C5
		kT = bp
		kU = 0
		kV = w
		goto W
	}
	sC = m.Env.PyObject_IsSubclass(m, bp, c9)
	a = m.M
	C6 = m.G5
	if sC == -1 {
		vH = 1098
		vI = C6
		vJ = 0
		vK = bp
		vL = c9
		vM = w
		goto aU
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < sD {
		goto cE
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = sE
	if sE != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cE:
	sF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sF {
		goto cF
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = sG
	if sG != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cF:
	if sC == 0 {
		goto gb
	}
	C7 = m.G5
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj != 0 {
		goto gc
	}
	b9 = 0
	ca = 1100
	cb = C7
	cc = w
	goto h
gb:
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[253])))
	Dp = m.G5
	h3 = Fn9222(m, Do)
	a = m.M
	if h3 != 0 {
		goto gd
	}
	b9 = 0
	ca = 1104
	cb = Dp
	cc = w
	goto h
gc:
	sH = 0
	sI = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[244])))
	C9 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[245])))
	Da = m.Env.PyDict_SetItem(m, aj, C8, C9)
	a = m.M
	Db = m.G5
	km = 1100
	if Da < sH {
		b4 = km
		b5 = Db
		b6 = sH
		b7 = aj
		b8 = w
		goto i
	}
	kn = 0
	sJ = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[246])))
	Dd = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[247])))
	De = m.Env.PyDict_SetItem(m, aj, Dc, Dd)
	a = m.M
	Df = m.G5
	if De < kn {
		b4 = km
		b5 = Df
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	ep = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[254])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[213])))
	Di = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[249])))
	Dj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[250])))
	Dk = m.G5
	eq = Fn9225(m, ep+783096, Dj, c, Di, Dh, Dg)
	a = m.M
	if eq == 0 {
		b4 = km
		b5 = Dk
		b6 = kn
		b7 = aj
		b8 = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = aj
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er + 1
	if er == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	Dl = m.G5
	sK = *(*int32)(unsafe.Add(a, uint32(Dl)))
	if !(sK <= 1073741823) {
		y = eq
		z = 0
		k = w
		goto b
	}
	Dm = m.G5
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(Dm))) = sL
	ko = 0
	if sL == ko {
		di = eq
		dj = ko
		dk = w
		goto m
	}
	y = eq
	z = ko
	k = w
	goto b
gd:
	Dq = m.G5
	sM = *(*int32)(unsafe.Add(a, uint32(Dq)))
	if !(sM <= 1073741823) {
		y = h3
		z = 0
		k = w
		goto b
	}
	Dr = m.G5
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(Dr))) = sN
	kp = 0
	if sN == kp {
		di = h3
		dj = kp
		dk = w
		goto m
	}
	y = h3
	z = kp
	k = w
	goto b
dA:
	sR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < sR {
		goto cG
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sS
	if sS != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cG:
	if sP == 0 {
		goto ge
	}
	Du = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[251])))
	sT = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < sT {
		x = kq
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(kq))) = sT + 1
	Dv = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[251])))
	x = Dw
gf:
	Dx = m.G5
	sU = *(*int32)(unsafe.Add(a, uint32(Dx)))
	if 1073741823 < sU {
		goto cH
	}
	Dy = m.G5
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(Dy))) = sV
	if sV != 0 {
		goto cH
	}
	Dz = m.G5
	m.Env.X_Py_Dealloc(m, Dz)
	a = m.M
cH:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sW {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = sW + 1
gg:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[255])))
	DC = m.G5
	da = Fn9222(m, DB)
	a = m.M
	if da != 0 {
		goto gh
	}
	kR = 1107
	kS = DC
	kT = bq
	kU = sQ
	kV = x
	goto W
ge:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < s9 {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = s9 + 1
gi:
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[256])))
	D1 = m.G5
	db = Fn9222(m, D0)
	a = m.M
	if db != 0 {
		goto gj
	}
	vF = 1114
	vG = br
	kQ = D1
	goto aV
gh:
	sX = m.Env.PyObject_IsSubclass(m, bq, da)
	a = m.M
	DD = m.G5
	if sX == -1 {
		vH = 1107
		vI = DD
		vJ = 0
		vK = bq
		vL = da
		vM = x
		goto aU
	}
	sY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < sY {
		goto cI
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = sZ
	if sZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cI:
	s0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < s0 {
		goto cJ
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = s1
	if s1 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
cJ:
	if sX == 0 {
		goto gk
	}
	DE = m.G5
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto gl
	}
	b9 = 0
	ca = 1109
	cb = DE
	cc = x
	goto h
gk:
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[257])))
	DW = m.G5
	h4 = Fn9222(m, DV)
	a = m.M
	if h4 != 0 {
		goto gm
	}
	b9 = 0
	ca = 1113
	cb = DW
	cc = x
	goto h
gl:
	s2 = 0
	s3 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[244])))
	DG = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[245])))
	DH = m.Env.PyDict_SetItem(m, ak, DF, DG)
	a = m.M
	DI = m.G5
	kr = 1109
	if DH < s2 {
		b4 = kr
		b5 = DI
		b6 = s2
		b7 = ak
		b8 = x
		goto i
	}
	ks = 0
	s4 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[246])))
	DK = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[247])))
	DL = m.Env.PyDict_SetItem(m, ak, DJ, DK)
	a = m.M
	DM = m.G5
	if DL < ks {
		b4 = kr
		b5 = DM
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	es = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[258])))
	DO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[213])))
	DP = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[249])))
	DQ = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[250])))
	DR = m.G5
	et = Fn9225(m, es+783112, DQ, c, DP, DO, DN)
	a = m.M
	if et == 0 {
		b4 = kr
		b5 = DR
		b6 = ks
		b7 = ak
		b8 = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = ak
	eu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eu {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu + 1
	if eu == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = eu
	if eu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
an:
	DS = m.G5
	s5 = *(*int32)(unsafe.Add(a, uint32(DS)))
	if !(s5 <= 1073741823) {
		y = et
		z = 0
		k = x
		goto b
	}
	DT = m.G5
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(DT))) = s6
	kt = 0
	if s6 == kt {
		di = et
		dj = kt
		dk = x
		goto m
	}
	y = et
	z = kt
	k = x
	goto b
gm:
	DX = m.G5
	s7 = *(*int32)(unsafe.Add(a, uint32(DX)))
	if !(s7 <= 1073741823) {
		y = h4
		z = 0
		k = x
		goto b
	}
	DY = m.G5
	s8 = s7 + -1
	*(*int32)(unsafe.Add(a, uint32(DY))) = s8
	ku = 0
	if s8 == ku {
		di = h4
		dj = ku
		dk = x
		goto m
	}
	y = h4
	z = ku
	k = x
	goto b
gj:
	ta = m.Env.PyObject_IsSubclass(m, br, db)
	a = m.M
	D2 = m.G5
	tb = 1114
	if ta == -1 {
		vz = tb
		vA = D2
		vB = 0
		vC = br
		vD = db
		goto aW
	}
	tc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tc {
		goto cK
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = td
	if td != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cK:
	te = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < te {
		goto cL
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = tf
	if tf != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
cL:
	tg = m.G5
	if ta == 0 {
		th = 0
		ib = th
		n = tg
		q = th
		l = tg
		goto u
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ti = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ti {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ti + 1
gn:
	D3 = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[259])))
	D5 = m.G5
	tj = 0
	bX = Fn9222(m, D4)
	a = m.M
	if bX == 0 {
		vW = 1117
		vX = D5
		vY = tj
		vZ = C
		goto aS
	}
	D6 = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[260])))
	D8 = m.G5
	dc = Fn9222(m, D7)
	a = m.M
	if dc == 0 {
		vz = 1118
		vA = D8
		vB = tj
		vC = bX
		vD = C
		goto aW
	}
	D9 = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[261])))
	h5 = 0
	Eb = m.G5
	dd = Fn9222(m, Ea)
	a = m.M
	if dd != 0 {
		goto gp
	}
	tk = 0
	tl = tk
	tm = 1119
	tn = tk
	to = Eb
gq:
	tp = 0
	S = tl
	B = dc
	T = C
	U = tm
	V = d
	W = tp
	X = h5
	Y = tp
	Z = bX
	aa = tn
	ab = f
	ac = g
	E = to
	goto d
gr:
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[223])))
	Eh = m.G5
	h6 = Fn9222(m, Eg)
	a = m.M
	if h6 != 0 {
		goto gs
	}
	tq = 0
	S = tq
	B = dc
	T = C
	U = 1121
	V = d
	W = tq
	X = h5
	Y = ev
	Z = bX
	aa = dd
	ab = f
	ac = g
	E = Eh
	goto d
gp:
	Ec = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[222])))
	Ee = m.G5
	ev = Fn9222(m, Ed)
	a = m.M
	if ev != 0 {
		goto gr
	}
	tl = 0
	tm = 1120
	tn = dd
	to = Ee
	goto gq
gs:
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[224])))
	Ek = m.G5
	kv = Fn9222(m, Ej)
	a = m.M
	if kv == 0 {
		S = 0
		B = dc
		T = C
		U = 1122
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = Ek
		goto d
	}
	El = m.G5
	D = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if D == 0 {
		S = kv
		B = dc
		T = C
		U = 1117
		V = d
		W = h6
		X = h5
		Y = ev
		Z = bX
		aa = dd
		ab = f
		ac = g
		E = El
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = kv
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = h6
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = ev
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = dc
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bX
	Em = m.G46
	tr = *(*int32)(unsafe.Add(a, uint32(Em)))
	if 1073741823 < tr {
		goto gt
	}
	En = m.G46
	*(*int32)(unsafe.Add(a, uint32(En))) = tr + 1
gt:
	Eo = m.G46
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = Eo
	ts = m.Env.PyObject_IsSubclass(m, C, D)
	a = m.M
	Ep = m.G5
	if ts == -1 {
		tt = 0
		v1 = tb
		v2 = Ep
		v3 = tt
		v4 = D
		v5 = tt
		v6 = C
		goto aR
	}
	tu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < tu {
		goto cM
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = tv
	if tv != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cM:
	tw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < tw {
		goto cN
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = tx
	if tx != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cN:
	ty = 0
	tz = m.G5
	if ts != 0 {
		ib = ty
		n = tz
		q = ty
		l = tz
		goto u
	}
	Eq = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[262])))
	tA = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < tA {
		bs = kw
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = tA + 1
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[262])))
	bs = Es
gu:
	Et = m.G5
	tB = *(*int32)(unsafe.Add(a, uint32(Et)))
	if 1073741823 < tB {
		goto cO
	}
	Eu = m.G5
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(Eu))) = tC
	if tC != 0 {
		goto cO
	}
	Ev = m.G5
	m.Env.X_Py_Dealloc(m, Ev)
	a = m.M
cO:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tD {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = tD + 1
gv:
	Ew = m.G23
	tE = m.Env.PyObject_IsSubclass(m, bY, Ew)
	a = m.M
	tF = 0
	Ex = m.G5
	if tE == -1 {
		eM = 1128
		eN = Ex
		eO = bY
		eP = f
		eQ = tF
		eR = bs
		eS = g
		goto p
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < tG {
		goto cP
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = tH
	if tH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cP:
	if tE != 0 {
		goto gw
	}
	al = bs
ao:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tK {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = tK + 1
gx:
	EB = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[263])))
	ED = m.G5
	de = Fn9222(m, EC)
	a = m.M
	if de != 0 {
		goto gy
	}
	eM = 1130
	eN = ED
	eO = bt
	eP = f
	eQ = tF
	eR = al
	eS = g
	goto p
gw:
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[264])))
	EA = m.G5
	h7 = m.Env.PyNumber_InPlaceAdd(m, bs, Ez)
	a = m.M
	if h7 == 0 {
		b9 = 0
		ca = 1129
		cb = EA
		cc = bs
		goto h
	}
	tI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < tI {
		al = h7
		goto ao
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = tJ
	if tJ != 0 {
		al = h7
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	al = h7
	goto ao
gy:
	tL = m.Env.PyObject_IsSubclass(m, bt, de)
	a = m.M
	EE = m.G5
	if tL == -1 {
		bZ = 0
		az = bZ
		aA = bZ
		aB = 1130
		aC = d
		aD = EE
		aE = bZ
		aF = bt
		aG = bZ
		aH = bZ
		aI = bZ
		aJ = f
		aK = de
		aL = bZ
		aM = al
		aN = g
		goto f
	}
	tM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < tM {
		goto cQ
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = tN
	if tN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cQ:
	tO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < tO {
		goto cR
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = tP
	if tP != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
cR:
	if tL != 0 {
		goto gz
	}
	am = al
ap:
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[256])))
	EK = m.G5
	df = Fn9222(m, EJ)
	a = m.M
	if df != 0 {
		goto gA
	}
	b9 = 0
	ca = 1132
	cb = EK
	cc = am
	goto h
gz:
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[265])))
	EH = m.G5
	h8 = m.Env.PyNumber_InPlaceAdd(m, al, EG)
	a = m.M
	if h8 == 0 {
		tQ = 0
		F = b
		G = c
		H = tQ
		I = 1131
		J = d
		K = EH
		L = f
		N = tQ
		O = al
		P = g
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < tR {
		am = h8
		goto ap
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = tS
	if tS != 0 {
		am = h8
		goto ap
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	am = h8
	goto ap
gA:
	EL = m.G5
	dg = Fn9441(m, c, df)
	a = m.M
	if dg == 0 {
		b4 = 1132
		b5 = EL
		b6 = 0
		b7 = df
		b8 = am
		goto i
	}
	tT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < tT {
		goto cS
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = tU
	if tU != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cS:
	EM = m.G5
	b0 = Fn9442(m, dg)
	a = m.M
	if b0 == 0 {
		eM = 1132
		eN = EM
		eO = dg
		eP = f
		eQ = 0
		eR = am
		eS = g
		goto p
	}
	tV = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tV {
		goto cT
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = tW
	if tW != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cT:
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[266])))
	EP = m.G5
	dh = Fn9222(m, EO)
	a = m.M
	if dh == 0 {
		F = b
		G = c
		H = 0
		I = 1133
		J = d
		K = EP
		L = f
		N = b0
		O = am
		P = g
		goto c
	}
	EQ = m.G5
	h9 = Fn9224(m, dh, b0)
	a = m.M
	if h9 == 0 {
		b1 = 0
		az = b1
		aA = b1
		aB = 1133
		aC = d
		aD = EQ
		aE = b1
		aF = b1
		aG = b1
		aH = b1
		aI = b1
		aJ = f
		aK = dh
		aL = b0
		aM = am
		aN = g
		goto f
	}
	tX = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tX {
		goto cU
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = tY
	if tY != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cU:
	ER = m.G5
	tZ = *(*int32)(unsafe.Add(a, uint32(ER)))
	if 1073741823 < tZ {
		y = h9
		z = b0
		k = am
		goto b
	}
	ES = m.G5
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(ES))) = t0
	if t0 != 0 {
		y = h9
		z = b0
		k = am
		goto b
	}
	di = h9
	dj = b0
	dk = am
	goto m
dy:
	EW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(EW)+16))
	if EX != 0 {
		goto gB
	}
	t4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t4 + 10208
	EY = m.G14
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)))
	E0 = m.Env.PyErr_Format(m, EZ, t4+50000, b)
	a = m.M
gC:
	F = b
	G = c
	H = 0
	I = 1136
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gD:
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+16))
	ic = Fn9382(m, E1+879316, E3, dl)
	a = m.M
	if ic != 0 {
		goto gE
	}
	eM = 1136
	eN = n
	eO = dl
	eP = f
	eQ = q
	eR = l
	eS = g
	goto p
gB:
	dl = m.Env.PySet_New(m, l)
	a = m.M
	if dl != 0 {
		goto gD
	}
	goto gC
gE:
	t5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < t5 {
		goto cV
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = t6
	if t6 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cV:
	t7 = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < t7 {
		goto cW
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = t8
	if t8 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cW:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto gF
	}
	t9 = 1137
gG:
	ua = 0
	uf = t9
	ug = ua
	uh = ua
gH:
	ky = 0
	vq = ky
	vr = uf
	vs = ug
	vt = uh
	vu = ky
	vv = ky
	goto aY
A:
	uk = 0
	ax = uk
	bu = ii
	ay = uk
cX:
	if ew != 0 {
		goto gI
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	E9 = m.G37
	ul = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if E8 != E9 {
		goto gJ
	}
	if ul <= bu {
		goto B
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(u)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(Fa+bu<<2)))
	um = *(*int32)(unsafe.Add(a, uint32(kB)))
	if um < 1073741824 {
		uo = um
		kD = kB
		goto cY
	}
	kE = kB
cZ:
	kI = bu + 1
	r = kE
gK:
	uQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Ft = m.G32
	if uQ == Ft {
		goto gL
	}
	Fu = m.G37
	if uQ != Fu {
		goto gM
	}
	uR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uR != 2 {
		eA = uR
		goto c0
	}
	uS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(uS)))
	uT = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < uT {
		uU = uS
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = uT + 1
	Fv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	uU = Fv
gN:
	kJ = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if uV <= 1073741823 {
		kM = kJ
		u1 = uV
		u2 = ij
		goto c1
	}
	eB = kJ
	eC = ij
c2:
	u3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u3 {
		a9 = eB
		bw = eC
		goto C
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u4
	if u4 == 0 {
		va = eB
		vb = r
		vc = eC
		goto c3
	}
	a9 = eB
	bw = eC
C:
	if ay == 0 {
		goto aq
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vd {
		goto aq
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ve
	if ve != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if ax == 0 {
		goto ar
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < vf {
		goto ar
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = vg
	if vg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	FG = m.G5
	if a9 == FG {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	FH = m.Env.PyDict_SetItem(m, A, bw, a9)
	a = m.M
	if FH == 0 {
		ax = a9
		bu = kI
		ay = bw
		goto cX
	}
	il = 0
	eE = u
	eF = 1138
	eG = il
	eH = il
	eI = il
	eJ = il
	eK = a9
	eL = bw
	goto q
c4:
	if 1073741823 < kA {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	uj = kA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = uj
	if uj != 0 {
		u = ie
		ii = ig
		ew = ih
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	u = ie
	ii = ig
	ew = ih
	goto A
gO:
	E6 = *(*int32)(unsafe.Add(a, uint32(id)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(E6)+112))
	if ui != 0 {
		goto gP
	}
	kz = 0
	vq = id
	vr = dm
	vs = kz
	vt = Q
	vu = kz
	vv = kz
	goto aY
gQ:
	ub = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E4 = m.G37
	if ub == E4 {
		goto gR
	}
	E5 = m.G32
	if ub != E5 {
		goto gS
	}
gR:
	uc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uc <= 1073741823 {
		goto gT
	}
	u = Q
	ii = 0
	ew = 0
	goto A
gF:
	dm = 1139
	Q = Fn9443(m, c, l)
	a = m.M
	if Q != 0 {
		goto gQ
	}
	t9 = dm
	goto gG
gS:
	id = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if id != 0 {
		goto gO
	}
	uf = dm
	ug = 0
	uh = Q
	goto gH
gT:
	ud = uc + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ud
	ue = 0
	ie = Q
	kA = ud
	ig = ue
	ih = ue
	goto c4
gP:
	E7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	ie = id
	kA = E7
	ig = -1
	ih = ui
	goto c4
B:
	us = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < us {
		goto c5
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ut
	if ut != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
c5:
	Fn9202(m, ax)
	a = m.M
	Fn9202(m, ay)
	a = m.M
	Fe = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if Fe == 0 {
		kO = A
		goto aX
	}
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[267])))
	an = Fn9222(m, Fg)
	a = m.M
	if an != 0 {
		goto gU
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gI:
	up = m.T0[ew].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if up != 0 {
		kI = bu
		r = up
		goto gK
	}
	uq = m.Env.PyErr_Occurred(m)
	a = m.M
	if uq == 0 {
		goto B
	}
	Fb = m.G27
	Fc = *(*int32)(unsafe.Add(a, uint32(Fb)))
	Fd = Fn9259(m, uq, Fc)
	a = m.M
	if Fd != 0 {
		goto gV
	}
	ur = 0
	vm = ur
	vn = ur
	goto aZ
cY:
	*(*int32)(unsafe.Add(a, uint32(kD))) = uo + 1
	kE = kD
	goto cZ
gJ:
	if ul <= bu {
		goto B
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u+16+bu<<2)))
	un = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < un {
		kE = kC
		goto cZ
	}
	uo = un
	kD = kC
	goto cY
gV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
gU:
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[268])))
	b2 = Fn9222(m, Fi)
	a = m.M
	if b2 == 0 {
		dC = A
		dD = b
		dE = c
		dF = 1143
		dG = d
		dH = n
		dI = 0
		dJ = an
		dK = f
		dL = q
		dM = l
		dN = g
		goto N
	}
	uu = 1143
	bv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bv == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = 0
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	Fj = m.G49
	uv = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if 1073741823 < uv {
		goto gW
	}
	Fk = m.G49
	*(*int32)(unsafe.Add(a, uint32(Fk))) = uv + 1
gW:
	Fl = m.G49
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = Fl
	Fm = m.G8
	uw = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < uw {
		goto gX
	}
	Fn = m.G8
	*(*int32)(unsafe.Add(a, uint32(Fn))) = uw + 1
gX:
	Fo = m.G8
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = Fo
	ex = Fn9224(m, b2, bv)
	a = m.M
	if ex == 0 {
		dp = A
		dq = b
		dr = c
		ds = uu
		dt = d
		du = n
		dv = bv
		dw = an
		dx = b2
		dy = f
		dz = q
		dA = l
		dB = g
		goto L
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ux {
		goto c6
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = uy
	if uy != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c6:
	uz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < uz {
		goto c7
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = uA
	if uA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
c7:
	Fp = *(*int32)(unsafe.Add(a, uint32(an)+4))
	Fq = m.G22
	if Fp == Fq {
		goto gY
	}
	uF = -2147483646
	kH = 0
	ey = an
	uG = b + 308
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ex
	ez = Fn9244(m, ey, uG, uF)
	a = m.M
	Fn9202(m, kH)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < uH {
		goto c8
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = uI
	if uI != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
c8:
	uJ = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < uJ {
		goto c9
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = uK
	if uK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
c9:
	if ez != 0 {
		goto g0
	}
	F = b
	G = c
	H = A
	I = 1143
	J = d
	K = n
	L = f
	N = q
	O = l
	P = g
	goto c
gY:
	kF = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(an)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < uB {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = uB + 1
g1:
	uC = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < uC {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = uC + 1
g2:
	uD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < uD {
		goto da
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = uE
	if uE != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
da:
	uF = 3
	kH = kG
	ey = kF
	uG = b + 304
	goto gZ
g0:
	uL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
db:
	dn = m.Env.PyDict_Copy(m, A)
	a = m.M
	if dn == 0 {
		F = b
		G = c
		H = A
		I = 1144
		J = d
		K = ez
		L = f
		N = q
		O = l
		P = g
		goto c
	}
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[269])))
	uN = Fn9264(m, ez, Fs, dn)
	a = m.M
	if uN == 0 {
		do = 0
		az = do
		aA = A
		aB = 1144
		aC = d
		aD = ez
		aE = do
		aF = do
		aG = do
		aH = do
		aI = do
		aJ = f
		aK = dn
		aL = q
		aM = l
		aN = g
		goto f
	}
	uO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uO {
		goto dc
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = uP
	if uP != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
dc:
	aO = uN
	aP = b
	aQ = c
	aR = A
	aS = d
	aT = ez
	aU = f
	aV = q
	aW = l
	aX = g
	goto l
c3:
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
	a9 = va
	bw = vc
	goto C
gM:
	R = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if R != 0 {
		goto g3
	}
	im = 0
	goto t
c1:
	*(*int32)(unsafe.Add(a, uint32(kM))) = u1 + 1
	eB = kM
	eC = u2
	goto c2
g4:
	ik = *(*int32)(unsafe.Add(a, uint32(r)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < uZ {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = uZ + 1
g5:
	kL = *(*int32)(unsafe.Add(a, uint32(r)+20))
	u0 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741824 <= u0 {
		eB = kL
		eC = ik
		goto c2
	}
	kM = kL
	u1 = u0
	u2 = ik
	goto c1
c0:
	if eA < 3 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	Fw = m.G1
	Fx = m.G26
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)))
	Fz = m.Env.PyErr_Format(m, Fy, Fw+104471, b+16)
	a = m.M
	im = 0
	goto t
gL:
	uW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uW == 2 {
		goto g4
	}
	eA = uW
	goto c0
g6:
	kK = 0
	if eA < kK {
		im = kK
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eA
	uX = m.G1
	if eA == 1 {
		goto g7
	}
	uY = 21106
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = uX + uY
	FA = m.G26
	FB = *(*int32)(unsafe.Add(a, uint32(FA)))
	FC = m.Env.PyErr_Format(m, FB, uX+41674, b+32)
	a = m.M
	im = kK
	goto t
g7:
	uY = 104795
	goto g8
g3:
	u5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u5 {
		goto dd
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = u6
	if u6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dd:
	FD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(FD)+112))
	b3 = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if b3 == 0 {
		vh = 0
		goto a0
	}
	eD = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if eD == 0 {
		vh = 1
		goto a0
	}
	u7 = 0
	FE = m.T0[kN].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	FF = Fn9381(m, FE, 2)
	a = m.M
	if !(u7 <= FF) {
		eE = u
		eF = dm
		eG = b3
		eH = u7
		eI = eD
		eJ = R
		eK = ax
		eL = ay
		goto q
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < u8 {
		a9 = eD
		bw = b3
		goto C
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = u9
	if u9 != 0 {
		a9 = eD
		bw = b3
		goto C
	}
	va = eD
	vb = R
	vc = b3
	goto c3
dv:
	vl = 104795
	goto dw
}
