//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p21"
	"unsafe"
)

func Fn246(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyUnicode_FromString(m, a+115232)
	return b
}
func Fn1504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var at, ql, b, gt, gu, gv, gw, gx, gy, qm, ed, qn, bM, gz, gA, qo int32
	var qp, qq, gB, ee, gC, aT, qr, gD, qs, gE, qt, qu, ef, gF, gG, gH int32
	var eg, cL, gI, gJ, gK, gL, qv, gM, qw, gN, qx, qy, cM, gO, gP, gQ int32
	var qz, eh, qA, bN, gR, gS, qB, qC, qD, gT, ei, aU, qE, gU, qF, gV int32
	var qG, qH, ej, gW, gX, gY, ek, cN, bO, gZ, g0, g1, qI, el, qJ, bP int32
	var g2, g3, qK, qL, qM, g4, em, aV, qN, g5, qO, g6, qP, qQ, en, g7 int32
	var g8, g9, eo, cO, ha, hb, hc, hd, cP, qR, qS, qT, qU, he, hf, ep int32
	var eq, hg, hh, hi, hj, qV, hk, qW, hl, qX, qY, aW, cQ, bQ, hm, qZ int32
	var er, q0, bR, hn, ho, q1, q2, q3, hp, es, aX, q4, hq, q5, hr, q6 int32
	var q7, et, hs, ht, hu, q8, hv, hw, hx, eu, hy, hz, hA, aY, q9, ev int32
	var au, ra, hB, bS, hC, cR, hD, rb, cS, av, aZ, rc, hE, rd, hF, re int32
	var rf, Z, rg, hG, rh, hH, ri, rj, bp, hI, hJ, ew, hK, cT, hL, hM int32
	var hN, hO, hP, hQ, bq, rk, rl, rm, rn, cU, hR, hS, hT, ro, rp, hU int32
	var rq, hV, rr, rs, cV, rt, T, ru, hW, rv, hX, rw, c, hY, rx, ry int32
	var hZ, rz, h0, rA, rB, a0, rC, h1, h2, rD, h3, rE, ex, rF, bT, h4 int32
	var h5, rG, rH, rI, h6, rJ, ey, rK, a1, rL, h7, rM, h8, rN, rO, al int32
	var rP, ez, h9, ia, ib, rQ, ic, rR, id, rS, rT, cW, rU, rV, rW, rX int32
	var rY, ie, br, cX, ig, ih, eA, ii, ij, eB, ik, il, rZ, r0, r1, r2 int32
	var r3, im, r4, r5, eC, r6, X, eD, in, io, ip, r7, iq, r8, ir, r9 int32
	var is, sa, sb, it, sc, iu, sd, se, bU, sf, U, sg, iv, sh, iw, si int32
	var eE, sj, sk, sl, sm, sn, so, sp, ix, sq, iy, sr, V, ss, iz, iA int32
	var eF, st, su, iB, iC, sv, iD, sw, eG, sx, bV, iE, iF, sy, sz, sA int32
	var iG, sB, eH, sC, iH, iI, a2, sD, iJ, sE, iK, sF, sG, eI, sH, iL int32
	var iM, iN, iO, iP, sI, iQ, sJ, cY, eJ, iR, iS, eK, sK, sL, iT, bW int32
	var Y, sM, iU, iV, sN, iW, iX, bX, sO, sP, iY, sQ, sR, iZ, bY, W int32
	var sS, i0, i1, sT, i2, i3, cZ, bZ, H, i4, sU, eL, sV, b0, i5, i6 int32
	var sW, sX, sY, i7, sZ, eM, s0, c0, s1, i8, s2, i9, s3, s4, eN, s5 int32
	var ja, eO, jb, jc, a3, jd, s6, s7, s8, L, je, jf, jg, eP, jh, ji int32
	var s9, jj, ta, tb, tc, td, jk, jl, te, jm, tf, tg, jn, b1, aa, th int32
	var jo, ti, jp, jq, eQ, eR, eS, eT, tj, aw, a4, ax, ay, tk, b2, b3 int32
	var eU, tl, ab, tm, jr, tn, js, to, d, j, k, tp, tq, tr, ts, tt int32
	var tu, eV, tv, jt, ju, jv, eW, tw, tx, ty, jw, eX, tz, jx, tA, h int32
	var tB, J, tC, ac, tD, jy, tE, jz, tF, tG, tH, jA, c1, tI, tJ, bs int32
	var c2, jB, jC, jD, jE, tK, tL, tM, jF, jG, jH, jI, eY, c3, jJ, jK int32
	var tN, tO, jL, tP, jM, tQ, tR, a5, tS, ad, tT, tU, jN, jO, tV, jP int32
	var tW, jQ, tX, tY, am, tZ, jR, ae, t0, t1, t2, t3, jS, jT, t4, an int32
	var t5, c4, jU, jV, jW, jX, eZ, t6, b4, jY, jZ, j0, j1, b5, N, t7 int32
	var j2, t8, t9, j3, j4, e0, e1, j5, ua, j6, e2, ub, uc, ao, c5, b6 int32
	var b7, ud, ue, j7, c6, uf, e3, j8, e4, j9, e5, ka, e6, ug, kb, e7 int32
	var kc, uh, ui, uj, e8, kd, ke, ap, kf, kg, kh, uk, ki, ul, kj, um int32
	var un, c7, uo, up, c8, kk, kl, e9, km, kn, fa, c9, ko, kp, e, D int32
	var uq, kq, ur, kr, us, ut, a6, uu, uv, ks, kt, b8, ku, uw, kv, ux int32
	var kw, uy, uz, K, kx, fb, uA, ky, uB, uC, uD, kz, uE, uF, kA, uG int32
	var kB, kC, kD, kE, a7, da, kF, uH, uI, kG, fc, fd, kH, kI, uJ, db int32
	var dc, dd, fe, ff, kJ, kK, kL, kM, kN, de, kO, kP, kQ, df, kR, a8 int32
	var aq, a9, uK, fg, kS, kT, kU, b9, kV, kW, bt, uL, fh, az, uM, kX int32
	var ca, kY, dg, kZ, uN, fi, dh, fj, uO, k0, uP, k1, uQ, uR, bu, di int32
	var uS, uT, uU, uV, uW, k2, k3, k4, uX, k5, uY, uZ, k6, cb, dj, k7 int32
	var k8, u0, u1, u2, k9, la, cc, cd, lb, lc, dk, ld, le, lf, lg, lh int32
	var li, lj, dl, lk, ll, lm, dm, ln, lo, lp, dn, lq, lr, u3, do, ls int32
	var lt, lu, u4, lv, lw, fk, lx, ly, lz, lA, E, F, G, u5, lB, u6 int32
	var lC, u7, u8, ar, lD, u9, va, vb, vc, lE, lF, vd, dp, lG, lH, lI int32
	var lJ, ve, lK, vf, lL, vg, vh, dq, lM, fl, vi, vj, vk, fm, lN, lO int32
	var lP, dr, lQ, lR, vl, lS, vm, lT, vn, vo, i, lU, vp, lV, fn, vq int32
	var vr, lW, ds, lX, lY, vs, aA, fo, bv, vt, vu, vv, vw, lZ, l6, vx int32
	var dt, l7, l8, l9, du, ma, vy, vz, aB, vA, mb, vB, mc, vC, vD, af int32
	var md, me, vE, vF, fp, dv, mf, mg, mh, mi, ce, mj, mk, vG, vH, vI int32
	var ml, mm, fq, ba, vJ, vK, vL, vM, mn, mo, vN, dw, mp, mq, mr, fr int32
	var vO, vP, O, dx, ms, fs, mt, mu, cf, mv, ft, mw, mx, vQ, vR, fu int32
	var my, mz, fv, mA, mB, fw, vS, vT, fx, mC, cg, fy, mD, mE, mF, mG int32
	var C, vU, vV, bw, mH, mI, fz, vW, vX, aC, fA, vY, mJ, vZ, mK, v0 int32
	var v1, fB, mL, mM, mN, v2, mO, fC, mP, mQ, mR, bx, mS, ch, v3, v4 int32
	var v5, mT, dy, v6, v7, v8, v9, by, wa, wb, wc, wd, we, mU, wf, wg int32
	var wh, wi, fD, mV, wj, wk, wl, mW, fE, mX, mY, fF, mZ, m0, m1, fG int32
	var m2, m3, wm, wn, wo, m4, m5, m6, m7, fH, fI, m8, dz, bb, wp, wq int32
	var aD, wr, m9, ws, na, wt, wu, ag, nb, nc, wv, ww, dA, dB, nd, ne int32
	var nf, ng, fJ, ci, nh, ni, wx, bc, nj, wy, nk, nl, nm, nn, no, np int32
	var nq, wz, aE, nr, wA, wB, wC, ns, fK, nt, nu, nv, nw, nx, ny, nz int32
	var fL, nA, nB, nC, wD, nD, wE, nE, wF, wG, ah, fM, bz, wH, cj, nF int32
	var wI, nG, wJ, wK, wL, nH, fN, nI, nJ, nK, wM, bA, wN, wO, wP, wQ int32
	var wR, wS, nL, wT, wU, wV, wW, fO, nM, wX, wY, wZ, ck, w0, w1, w2 int32
	var w3, ai, w4, w5, w6, w7, w8, w9, xa, nN, fP, xb, xc, aF, xd, nO int32
	var xe, nP, xf, xg, I, nQ, nR, xh, xi, xj, xk, xl, xm, xn, cl, nS int32
	var nT, fQ, xo, fR, nU, nV, cm, nW, xp, xq, xr, xs, xt, xu, fS, xv int32
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, cn, xJ, fT int32
	var xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, nX, xU, nY, xV, xW, bd int32
	var fU, fV, xX, xY, fW, fX, nZ, n0, fY, fZ, f0, n1, n2, dC, dD, xZ int32
	var x0, be, n3, x1, aj, x2, n4, n5, n6, n7, n8, n9, f1, oa, ob, dE int32
	var dF, f2, bB, f3, x3, bf, oc, x4, x5, aG, x6, od, oe, of, x7, og int32
	var x8, oh, x9, ya, dG, oi, yb, yc, co, f4, oj, ok, ol, om, on, as int32
	var yd, ye, yf, yg, yh, oo, f5, f6, f7, yi, yj, yk, dH, dI, op, oq int32
	var or, f8, os, ot, f9, ga, ou, yl, ym, yn, gb, gc, gd, ge, dJ, dK int32
	var dL, dM, dN, cp, cq, bg, bh, bi, bj, ov, ow, ox, oy, oz, oA, bk int32
	var bl, gf, gg, gh, gi, cr, cs, oB, oC, oD, oE, bC, bD, gj, oF, gk int32
	var ct, cu, dO, cv, oG, oH, ak, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, oW, oX, oY, oZ, cw, dP, dQ, dR, o0, gl, gm int32
	var gn, gp, gq, gr, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, bm, dS int32
	var dT, dU, dV, pb, pc, pd, pe, pf, pg, ph, aH, dW, dX, pi, dY, dZ int32
	var gs, cx, cy, cz, P, Q, R, S, cA, cB, cC, cD, cE, pj, pk, pl int32
	var pm, pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	var pC, pD, bn, l, n, o, p, f, q, g, r, s, t, u, v, w int32
	var x, y, z, A, B, d0, pE, pF, d1, pG, pH, d2, pI, pJ, d3, pK int32
	var pL, pM, pN, d4, pO, pP, pQ, cF, cG, cH, cI, cJ, cK, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, pR, pS, pT, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, bE, bF int32
	var bG, bH, bI, bJ, d5, d6, d7, d8, d9, ea, qd, qe, bo, bK, bL, eb int32
	var ec, qf, qg, qh, qi, qj, qk int32
	_, _, _ = uD, xD, xS
	at = 0
	ql = m.G0
	b = ql - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gt {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gt + 1
cs:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gu {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 1
ct:
	gv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gv {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gv + 1
cu:
	gw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < gw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l5
	gx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gx {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gx + 1
cw:
	gy = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[0])))
	ed = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[1])))
	qn = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, qm, ed, qn)
	a = m.M
	if bM == 0 {
		goto cx
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gz {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gz + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	aT = bM
cz:
	qr = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[2])))
	qs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if gE == 0 {
		goto cA
	}
	qt = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, aT, gD)
	a = m.M
	ef = qt
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ef
	gF = 117
	if ef == 0 {
		cx = l1
		cy = l4
		cz = gF
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gG {
		goto ax
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gH
	if gH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	cL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gI = Fn1505(m, l5, cL)
	a = m.M
	if gI < eg {
		dY = gF
		dZ = eg
		goto n
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ay:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gL
	if gI == gL {
		goto cC
	}
	qv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[3])))
	qw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if gN == 0 {
		goto cD
	}
	qx = m.T0[gN].(func(*base.Module, int32, int32) int32)(m, l0, gM)
	a = m.M
	cM = qx
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	if cM != 0 {
		goto cF
	}
	P = l1
	Q = l4
	R = 0
	S = 118
b:
	cA = P
	cB = Q
	cC = R
	cD = S
	cE = 0
o:
	pj = cA
	pk = cB
	pl = cC
	pm = cD
	pn = 0
	po = cE
cG:
	pp = pj
	pq = pk
	pr = pl
	ps = pm
	pt = 0
	pu = pn
	pv = po
cH:
	pw = pp
	px = pq
	py = pr
	pz = ps
	pA = pt
	pB = pu
	pC = pv
	pD = 0
cI:
	bn = 0
	l = pw
	n = l2
	o = l3
	p = px
	f = b
	q = bn
	g = py
	r = pz
	s = pA
	t = pB
	u = bn
	v = bn
	w = pC
	x = pD
	y = bn
	z = bn
	A = bn
	B = bn
a:
	d0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if d0 == 0 {
		goto z
	}
	pE = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pE {
		goto z
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pF
	if pF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
z:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if d1 == 0 {
		goto A
	}
	pG = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pG {
		goto A
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pH
	if pH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
A:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if d2 == 0 {
		goto B
	}
	pI = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pI {
		goto B
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pJ
	if pJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if d3 == 0 {
		goto C
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < pK {
		goto C
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = pL
	if pL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
C:
	if g == 0 {
		goto D
	}
	pM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pM {
		goto D
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pN
	if pN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if d4 == 0 {
		goto E
	}
	pO = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pO {
		goto E
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pP
	if pP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
E:
	pQ = m.G1
	Fn1370(m, pQ+70928, r, pQ+2819)
	a = m.M
	cF = 0
	cG = l
	cH = n
	cI = o
	cJ = p
	cK = f
	aI = q
	aJ = s
	aK = t
	aL = u
	aM = v
	aN = w
	aO = x
	aP = y
	aQ = z
	aR = A
	aS = B
p:
	if aS == 0 {
		goto F
	}
	pR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pR {
		goto F
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pS
	if pS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if aR == 0 {
		goto G
	}
	pT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pT {
		goto G
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pU
	if pU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pV {
		goto H
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pW
	if pW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if aQ == 0 {
		goto I
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < pX {
		goto I
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = pY
	if pY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	if aM == 0 {
		goto J
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pZ {
		goto J
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = p0
	if p0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
J:
	if aP == 0 {
		goto K
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p1 {
		goto K
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p2
	if p2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	if aL == 0 {
		goto L
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < p3 {
		goto L
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = p4
	if p4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if aO == 0 {
		goto M
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < p5 {
		goto M
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = p6
	if p6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
M:
	if aJ == 0 {
		goto N
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < p7 {
		goto N
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = p8
	if p8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	if aK == 0 {
		goto O
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < p9 {
		goto O
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qa
	if qa != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
O:
	if aN == 0 {
		goto P
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qb {
		goto P
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qc
	if qc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	bE = cG
	bF = cH
	bG = cI
	bH = cJ
	bI = cK
	bJ = cF
q:
	if bE == 0 {
		bo = bF
		bK = bG
		bL = bH
		eb = bI
		ec = bJ
		goto Q
	}
	d5 = bE
	d6 = bF
	d7 = bG
	d8 = bH
	d9 = bI
	ea = bJ
cJ:
	qd = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qd {
		bo = d6
		bK = d7
		bL = d8
		eb = d9
		ec = ea
		goto Q
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qe
	if qe != 0 {
		bo = d6
		bK = d7
		bL = d8
		eb = d9
		ec = ea
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	bo = d6
	bK = d7
	bL = d8
	eb = d9
	ec = ea
Q:
	if bo == 0 {
		goto R
	}
	qf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qf {
		goto R
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qg
	if qg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
R:
	qh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < qh {
		goto az
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = qi
	if qi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
az:
	qj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < qj {
		goto aA
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = qk
	if qk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aA:
	m.G0 = eb + 112
	return ec
cx:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto aB
	}
	qo = m.G11
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_GivenExceptionMatches(m, gA, qp)
	a = m.M
	if qq != 0 {
		goto cK
	}
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = gB
cL:
	P = l1
	Q = l4
	R = gC
	S = 117
	goto b
aB:
	ee = Fn1373(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ee
	if ee != 0 {
		aT = ee
		goto cz
	}
	gC = 0
	goto cL
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
cA:
	qu = m.Env.PyObject_GetAttr(m, aT, gD)
	a = m.M
	ef = qu
	goto cB
h:
	P = cx
	Q = cy
	R = 0
	S = cz
	goto b
n:
	gs = 0
	pp = l1
	pq = l4
	pr = gs
	ps = dY
	pt = dZ
	pu = gs
	pv = gs
	goto cH
cC:
	gQ = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[1])))
	qA = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, qz, eh, qA)
	a = m.M
	if bN == 0 {
		goto cM
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gR {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	aU = bN
cO:
	qE = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[4])))
	qF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if gV == 0 {
		goto cP
	}
	qG = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, aU, gU)
	a = m.M
	ej = qG
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	gW = 119
	if ej == 0 {
		cx = l1
		cy = l4
		cz = gW
		goto h
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aC:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ek
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bO = Fn1505(m, l5, cN)
	a = m.M
	if bO < ek {
		dY = gW
		dZ = ek
		goto n
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gZ {
		goto aD
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = g0
	if g0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if bO != 0 {
		goto aE
	}
	g1 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[0])))
	el = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[1])))
	qJ = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qI, el, qJ)
	a = m.M
	if bP == 0 {
		goto cR
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g2 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = g2 + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	aV = bP
cT:
	qN = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[5])))
	qO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(qO)+72))
	if g6 == 0 {
		goto cU
	}
	qP = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aV, g5)
	a = m.M
	en = qP
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	g7 = 121
	if en == 0 {
		cx = l1
		cy = l4
		cz = g7
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g8 {
		goto aF
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g9
	if g9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eo
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ha = Fn1505(m, l5, cO)
	a = m.M
	if ha < eo {
		dY = g7
		dZ = eo
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hb {
		goto aG
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hc
	if hc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aG:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hd
	if ha != 0 {
		goto aE
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	qR = m.G57
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = Fn1362(m, qS, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	he = 124
	hf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if hf == cP {
		dW = he
		dX = hd
		goto r
	}
	ep = 0
	Fn1403(m, hf, ep, ep)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hg = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hg {
		goto aH
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = hh
	if hh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	P = l1
	Q = l4
	R = ep
	S = he
	goto b
cD:
	qy = m.Env.PyObject_GetAttr(m, l0, gM)
	a = m.M
	cM = qy
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d5 = l1
	d6 = l2
	d7 = l3
	d8 = l4
	d9 = b
	ea = cM
	goto cJ
cM:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto aJ
	}
	qB = m.G11
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, gS, qC)
	a = m.M
	if qD != 0 {
		goto cW
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gT
	P = l1
	Q = l4
	R = gT
	S = 119
	goto b
aJ:
	ei = Fn1373(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ei
	if ei != 0 {
		aU = ei
		goto cO
	}
	P = l1
	Q = l4
	R = 0
	S = 119
	goto b
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cP:
	qH = m.Env.PyObject_GetAttr(m, aU, gU)
	a = m.M
	ej = qH
	goto cQ
r:
	pi = 0
	pj = l1
	pk = l4
	pl = pi
	pm = dW
	pn = dX
	po = pi
	goto cG
aE:
	hi = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hi {
		goto aK
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hj
	if hj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aK:
	qV = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[6])))
	qW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(qW)+72))
	if hl == 0 {
		goto cX
	}
	qX = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l0, hk)
	a = m.M
	aW = qX
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	cQ = 0
	bQ = 125
	if aW == cQ {
		dW = bQ
		dX = cQ
		goto r
	}
	hm = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[7])))
	q0 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qZ, er, q0)
	a = m.M
	if bR == 0 {
		goto cZ
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	aX = bR
c1:
	q4 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[8])))
	q5 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(q5)+72))
	if hr == 0 {
		goto c2
	}
	q6 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, aX, hq)
	a = m.M
	et = q6
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	if et == 0 {
		dW = bQ
		dX = cQ
		goto r
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hs {
		goto aL
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ht
	if ht != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hu
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hv = m.Env.PyObject_IsInstance(m, aW, q8)
	a = m.M
	if hv == -1 {
		dY = bQ
		dZ = hu
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hw {
		goto aM
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hx
	if hx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hy {
		goto aN
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = hz
	if hz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aN:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hA
	if hv == hA {
		goto aO
	}
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	ev = q9
c4:
	au = *(*int32)(unsafe.Add(a, uint32(ev)))
	if au == 0 {
		goto c5
	}
	ra = m.G5
	if au != ra {
		goto c6
	}
c5:
	hB = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if hB != 0 {
		ev = hB
		goto c4
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	cS = bS
	av = bS
	aZ = bS
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	rc = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[6])))
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if hF == 0 {
		goto c8
	}
	re = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, l0, hE)
	a = m.M
	Z = re
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z == 0 {
		goto aP
	}
	rg = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[9])))
	rh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if hH == 0 {
		goto da
	}
	ri = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, Z, hG)
	a = m.M
	bp = ri
db:
	if bp == 0 {
		goto aP
	}
	hI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hI {
		goto aQ
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hJ
	if hJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ew
	hK = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ew
	if cT == ew {
		goto S
	}
	hL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hL {
		goto S
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = hM
	if hM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
S:
	if aZ == 0 {
		goto T
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hN {
		goto T
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hO
	if hO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
T:
	if av == 0 {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	hP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hP {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hQ
	if hQ != 0 {
		bE = l1
		bF = l2
		bG = l3
		bH = l4
		bI = b
		bJ = bp
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	bE = l1
	bF = l2
	bG = l3
	bH = l4
	bI = b
	bJ = bp
	goto q
cR:
	g3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g3 == 0 {
		goto aR
	}
	qK = m.G11
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_GivenExceptionMatches(m, g3, qL)
	a = m.M
	if qM != 0 {
		goto dc
	}
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g4
	P = l1
	Q = l4
	R = g4
	S = 121
	goto b
aR:
	em = Fn1373(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	if em != 0 {
		aV = em
		goto cT
	}
	P = l1
	Q = l4
	R = 0
	S = 121
	goto b
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cU:
	qQ = m.Env.PyObject_GetAttr(m, aV, g5)
	a = m.M
	en = qQ
	goto cV
cX:
	qY = m.Env.PyObject_GetAttr(m, l0, hk)
	a = m.M
	aW = qY
	goto cY
cZ:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto aS
	}
	q1 = m.G11
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = m.Env.PyErr_GivenExceptionMatches(m, ho, q2)
	a = m.M
	if q3 != 0 {
		goto dd
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hp
	P = l1
	Q = l4
	R = hp
	S = bQ
	goto b
aS:
	es = Fn1373(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = es
	if es == 0 {
		dW = bQ
		dX = cQ
		goto r
	}
	aX = es
	goto c1
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
c2:
	q7 = m.Env.PyObject_GetAttr(m, aX, hq)
	a = m.M
	et = q7
	goto c3
aT:
	aH = 0
	l = pc
	n = l2
	o = l3
	p = c
	f = b
	q = aH
	g = pd
	r = pe
	s = aH
	t = pf
	u = aH
	v = aH
	w = pg
	x = aH
	y = aH
	z = aH
	A = aH
	B = ph
	goto a
s:
	pb = 0
	pc = dS
	pd = pb
	pe = dT
	pf = pb
	pg = dU
	ph = dV
	goto aT
aU:
	bm = 0
	l = o2
	n = o3
	o = o4
	p = c
	f = b
	q = bm
	g = o5
	r = o6
	s = bm
	t = o7
	u = bm
	v = bm
	w = o8
	x = bm
	y = bm
	z = bm
	A = o9
	B = pa
	goto a
U:
	o1 = 0
	o2 = gl
	o3 = l2
	o4 = gm
	o5 = o1
	o6 = gn
	o7 = o1
	o8 = gp
	o9 = gq
	pa = gr
	goto aU
i:
	tp = m.G5
	if l3 != tp {
		h = l3
		goto aV
	}
	tq = m.G5
	if c == tq {
		h = l3
		goto aV
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[10])))
	tt = m.Env.PyObject_GetOptionalAttr(m, c, ts, b+48)
	a = m.M
	if tt != 0 {
		goto de
	}
	tu = m.G5
	eV = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < eV {
		ju = eV
		goto df
	}
	tv = m.G5
	jt = eV + 1
	*(*int32)(unsafe.Add(a, uint32(tv))) = jt
	ju = jt
df:
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = jv
	eX = ju
dg:
	if 1073741823 < eX {
		goto aW
	}
	tz = m.G5
	jx = eX + -1
	*(*int32)(unsafe.Add(a, uint32(tz))) = jx
	if jx != 0 {
		goto aW
	}
	tA = m.G5
	m.Env.X_Py_Dealloc(m, tA)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	h = jw
aV:
	tB = m.G5
	if l2 != tB {
		goto dh
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	tC = m.G5
	if J != 0 {
		goto di
	}
	ac = 0
	l = d
	n = tC
	o = h
	p = c
	f = b
	q = ac
	g = ac
	r = 159
	s = ac
	t = ac
	u = ac
	v = ac
	w = ac
	x = ac
	y = ac
	z = ac
	A = j
	B = k
	goto a
aX:
	sb = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[11])))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if iu == 0 {
		goto dj
	}
	sd = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, l0, it)
	a = m.M
	bU = sd
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	sf = m.G5
	if bU != 0 {
		goto dl
	}
	U = 0
	l = sf
	n = l2
	o = l3
	p = c
	f = b
	q = U
	g = U
	r = 138
	s = U
	t = U
	u = U
	v = U
	w = U
	x = U
	y = U
	z = U
	A = U
	B = U
	goto a
aY:
	rL = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[12])))
	rM = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(rM)+72))
	if h8 == 0 {
		goto dm
	}
	rN = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, a1, h7)
	a = m.M
	al = rN
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	rP = m.G5
	ez = 135
	if al == 0 {
		cx = rP
		cy = c
		cz = ez
		goto h
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h9 {
		goto aZ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ia
	if ia != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	ib = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ib {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ib + 1
do:
	rQ = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[13])))
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if id == 0 {
		goto dp
	}
	rS = m.T0[id].(func(*base.Module, int32, int32) int32)(m, l0, ic)
	a = m.M
	cW = rS
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	rU = m.G5
	if cW == 0 {
		cx = rU
		cy = c
		cz = ez
		goto h
	}
	rV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	rW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[14])))
	ie = 0
	br = m.Env.PyObject_VectorcallMethod(m, rY, b+48, int32(-2147483645), ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX == ie {
		goto V
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ig {
		goto V
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ih
	if ih != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ii = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < ii {
		goto a0
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ij
	if ij != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
a0:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eB
	ik = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ik {
		goto a1
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = il
	if il != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	rZ = m.G5
	if br != 0 {
		goto dr
	}
	cA = rZ
	cB = c
	cC = 0
	cD = ez
	cE = eB
	goto o
ds:
	Fn1507(m, aY, aZ, cS, av)
	a = m.M
	P = l1
	Q = l4
	R = bq
	S = 127
	goto b
aO:
	ro = m.G5
	if l4 != ro {
		c = l4
		goto a2
	}
	rp = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[15])))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(rq)+72))
	if hV == 0 {
		goto dt
	}
	rr = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, l0, hU)
	a = m.M
	cV = rr
du:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cV
	rt = m.G5
	if cV != 0 {
		goto dv
	}
	T = 0
	l = l1
	n = l2
	o = l3
	p = rt
	f = b
	q = T
	g = T
	r = 131
	s = T
	t = T
	u = T
	v = T
	w = T
	x = T
	y = T
	z = T
	A = T
	B = T
	goto a
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	hC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hC {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hC + 1
dw:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	hD = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hD + 1
dx:
	rb = m.Env.PyException_GetTraceback(m, au)
	a = m.M
	cS = au
	av = rb
	aZ = cR
	goto c7
c8:
	rf = m.Env.PyObject_GetAttr(m, l0, hE)
	a = m.M
	Z = rf
	goto c9
aP:
	bq = 0
	Fn1339(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq
	Fn1339(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
	rk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	rl = m.G25
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = Fn1506(m, aY, rm)
	a = m.M
	if rn == bq {
		goto ds
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+88)) = hR
	if cU == hR {
		goto W
	}
	hS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hS {
		goto W
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hT
	if hT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
W:
	Fn1507(m, aY, aZ, cS, av)
	a = m.M
	goto aO
da:
	rj = m.Env.PyObject_GetAttr(m, Z, hG)
	a = m.M
	bp = rj
	goto db
a2:
	hY = 0
	rx = m.G5
	if l1 != rx {
		d = l1
		j = hY
		k = hY
		goto i
	}
	ry = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[13])))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(rz)+72))
	if h0 == 0 {
		goto dy
	}
	rA = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	a0 = rA
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	rC = m.G5
	if a0 != 0 {
		goto dA
	}
	P = rC
	Q = c
	R = 0
	S = 133
	goto b
dt:
	rs = m.Env.PyObject_GetAttr(m, l0, hU)
	a = m.M
	cV = rs
	goto du
dv:
	ru = m.G5
	hW = *(*int32)(unsafe.Add(a, uint32(ru)))
	if 1073741823 < hW {
		goto a3
	}
	rv = m.G5
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = hX
	if hX != 0 {
		goto a3
	}
	rw = m.G5
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	c = cV
	goto a2
dy:
	rB = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	a0 = rB
	goto dz
dA:
	h1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	rD = m.G5
	if a0 == rD {
		goto aX
	}
	h3 = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[0])))
	ex = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[16])))
	rF = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, rE, ex, rF)
	a = m.M
	if bT == 0 {
		goto dB
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h4 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = h4 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bT
	a1 = bT
	goto aY
dB:
	h5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h5 == 0 {
		goto a5
	}
	rG = m.G11
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = m.Env.PyErr_GivenExceptionMatches(m, h5, rH)
	a = m.M
	if rI != 0 {
		goto dD
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h6
	rJ = m.G5
	P = rJ
	Q = c
	R = h6
	S = 135
	goto b
a5:
	ey = Fn1373(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	rK = m.G5
	if ey != 0 {
		a1 = ey
		goto aY
	}
	P = rK
	Q = c
	R = 0
	S = 135
	goto b
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dm:
	rO = m.Env.PyObject_GetAttr(m, a1, h7)
	a = m.M
	al = rO
	goto dn
dp:
	rT = m.Env.PyObject_GetAttr(m, l0, ic)
	a = m.M
	cW = rT
	goto dq
dr:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[17])))
	r2 = m.Env.PyObject_GetOptionalAttr(m, br, r1, b+48)
	a = m.M
	if r2 != 0 {
		goto dE
	}
	r3 = m.G5
	im = *(*int32)(unsafe.Add(a, uint32(r3)))
	if 1073741823 < im {
		goto dF
	}
	r4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(r4))) = im + 1
dF:
	r5 = m.G5
	eD = r5
dG:
	in = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a6:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ip
	r7 = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < iq {
		goto a7
	}
	r8 = m.G5
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = ir
	if ir != 0 {
		goto a7
	}
	r9 = m.G5
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
a7:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = is
	sa = m.G5
	if eD != sa {
		d = eD
		j = is
		k = ip
		goto i
	}
	goto aX
dE:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eC
	r6 = m.G5
	if eC != 0 {
		eD = eC
		goto dG
	}
	X = 0
	l = r6
	n = l2
	o = l3
	p = c
	f = b
	q = X
	g = X
	r = 134
	s = X
	t = X
	u = X
	v = X
	w = eB
	x = X
	y = X
	z = X
	A = X
	B = X
	goto a
dj:
	se = m.Env.PyObject_GetAttr(m, l0, it)
	a = m.M
	bU = se
	goto dk
dl:
	sg = m.G5
	iv = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < iv {
		goto a8
	}
	sh = m.G5
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = iw
	if iw != 0 {
		goto a8
	}
	si = m.G5
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
a8:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	sj = m.G5
	if bU != sj {
		d = bU
		j = eE
		k = eE
		goto i
	}
	sk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+84))
	if -1 < sl {
		goto dH
	}
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[18])))
	so = m.Env.PyObject_GetOptionalAttr(m, c, sn, b+48)
	a = m.M
	if so != 0 {
		goto dI
	}
	sp = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < ix {
		goto dJ
	}
	sq = m.G5
	*(*int32)(unsafe.Add(a, uint32(sq))) = ix + 1
dJ:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iy
	sr = m.G5
	bZ = iy
	H = sr
t:
	if bZ != 0 {
		goto dK
	}
	b2 = 0
	b3 = H
X:
	eU = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	tl = m.G5
	if eU != 0 {
		goto dL
	}
	ab = 0
	l = tl
	n = l2
	o = l3
	p = c
	f = b
	q = ab
	g = ab
	r = 153
	s = ab
	t = ab
	u = ab
	v = ab
	w = ab
	x = ab
	y = ab
	z = ab
	A = b2
	B = b3
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	tk = m.G5
	if aw != tk {
		d = aw
		j = ax
		k = ay
		goto i
	}
	b2 = ax
	b3 = ay
	goto X
Y:
	tj = m.G5
	m.Env.X_Py_Dealloc(m, tj)
	a = m.M
	aw = eQ
	a4 = eR
	ax = eS
	ay = eT
	goto c
dH:
	iD = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[7])))
	sx = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, sw, eG, sx)
	a = m.M
	if bV == 0 {
		goto dM
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iE {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iE + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	a2 = bV
dO:
	sD = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[19])))
	sE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if iK == 0 {
		goto dP
	}
	sF = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, a2, iJ)
	a = m.M
	eI = sF
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eI
	sH = m.G5
	iL = 146
	if eI != 0 {
		goto dR
	}
	iM = 0
	cA = sH
	cB = c
	cC = iM
	cD = iL
	cE = iM
	goto o
dI:
	V = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	ss = m.G5
	if V == 0 {
		iz = 0
		cA = ss
		cB = c
		cC = iz
		cD = 141
		cE = iz
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	iA = m.G31
	eF = base.B2i32(V == iA)
	if V == iA {
		bZ = eF
		H = V
		goto t
	}
	st = m.G30
	if V == st {
		bZ = eF
		H = V
		goto t
	}
	su = m.G5
	if V == su {
		bZ = eF
		H = V
		goto t
	}
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	sv = m.G5
	if iB <= iC {
		bZ = iC
		H = V
		goto t
	}
	dS = sv
	dT = 142
	dU = iB
	dV = V
	goto s
dM:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto a9
	}
	sy = m.G11
	sz = *(*int32)(unsafe.Add(a, uint32(sy)))
	sA = m.Env.PyErr_GivenExceptionMatches(m, iF, sz)
	a = m.M
	if sA != 0 {
		goto dS
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	sB = m.G5
	iH = sB
	iI = iG
dT:
	cA = iH
	cB = c
	cC = 0
	cD = 146
	cE = iI
	goto o
a9:
	eH = Fn1373(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	sC = m.G5
	if eH != 0 {
		a2 = eH
		goto dO
	}
	iH = sC
	iI = 0
	goto dT
dS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dP:
	sG = m.Env.PyObject_GetAttr(m, a2, iJ)
	a = m.M
	eI = sG
	goto dQ
dR:
	iN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iN {
		goto ba
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iO
	if iO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ba:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iP
	sI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iQ = m.Env.PyObject_IsInstance(m, c, sI)
	a = m.M
	sJ = m.G5
	if iQ == -1 {
		cY = 0
		pw = sJ
		px = c
		py = cY
		pz = iL
		pA = cY
		pB = cY
		pC = cY
		pD = iP
		goto cI
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iR {
		goto bb
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iS
	if iS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bb:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	if iQ == eK {
		goto dU
	}
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[17])))
	iT = m.G5
	bW = Fn1508(m, c, sL, iT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	if bW != 0 {
		goto dV
	}
	Y = 0
	l = iT
	n = l2
	o = l3
	p = c
	f = b
	q = Y
	g = Y
	r = 147
	s = Y
	t = Y
	u = Y
	v = Y
	w = eK
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	goto a
dU:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+64))
	if sP != 0 {
		goto dW
	}
	iY = 0
	b2 = iY
	b3 = iY
	goto X
dV:
	sM = m.G5
	iU = *(*int32)(unsafe.Add(a, uint32(sM)))
	if !(iU <= 1073741823) {
		iV = 0
		aw = bW
		a4 = b + 104
		ax = iV
		ay = iV
		goto c
	}
	sN = m.G5
	iW = iU + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = iW
	iX = b + 104
	bX = 0
	if iW == bX {
		eQ = bW
		eR = iX
		eS = bX
		eT = bX
		goto Y
	}
	aw = bW
	a4 = iX
	ax = bX
	ay = bX
	goto c
dW:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[11])))
	iZ = m.G5
	bY = Fn1508(m, c, sR, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	if bY == 0 {
		W = 0
		l = iZ
		n = l2
		o = l3
		p = c
		f = b
		q = W
		g = W
		r = 149
		s = W
		t = W
		u = W
		v = W
		w = W
		x = W
		y = W
		z = W
		A = W
		B = W
		goto a
	}
	sS = m.G5
	i0 = *(*int32)(unsafe.Add(a, uint32(sS)))
	if !(i0 <= 1073741823) {
		i1 = 0
		aw = bY
		a4 = b + 104
		ax = i1
		ay = i1
		goto c
	}
	sT = m.G5
	i2 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(sT))) = i2
	i3 = b + 104
	cZ = 0
	if i2 != 0 {
		aw = bY
		a4 = i3
		ax = cZ
		ay = cZ
		goto c
	}
	eQ = bY
	eR = i3
	eS = cZ
	eT = cZ
	goto Y
dK:
	i4 = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[0])))
	eL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[16])))
	sV = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, sU, eL, sV)
	a = m.M
	if b0 == 0 {
		goto dX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i5 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = i5 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	c0 = b0
dZ:
	s1 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[12])))
	s2 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if i9 == 0 {
		goto d0
	}
	s3 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, c0, i8)
	a = m.M
	eN = s3
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eN
	s5 = m.G5
	ja = 143
	if eN != 0 {
		goto d2
	}
	dS = s5
	dT = ja
	dU = 0
	dV = H
	goto s
dX:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto bc
	}
	sW = m.G11
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_GivenExceptionMatches(m, i6, sX)
	a = m.M
	if sY != 0 {
		goto d3
	}
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i7
	sZ = m.G5
	dS = sZ
	dT = 143
	dU = i7
	dV = H
	goto s
bc:
	eM = Fn1373(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eM
	s0 = m.G5
	if eM != 0 {
		c0 = eM
		goto dZ
	}
	dS = s0
	dT = 143
	dU = 0
	dV = H
	goto s
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
d0:
	s4 = m.Env.PyObject_GetAttr(m, c0, i8)
	a = m.M
	eN = s4
	goto d1
d2:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jb = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jb {
		goto bd
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jc
	if jc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	jd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jd {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = jd + 1
d4:
	s6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	L = m.Env.PyObject_VectorcallMethod(m, s8, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	je = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < je {
		goto be
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jf
	if jf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
be:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jg
	eP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jh = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	s9 = m.G5
	if L == 0 {
		jj = 0
		pc = s9
		pd = jj
		pe = ja
		pf = jg
		pg = jj
		ph = H
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ta = m.G31
	if L == ta {
		goto bg
	}
	tb = m.G30
	if L == tb {
		goto bg
	}
	tc = m.G5
	if L != tc {
		goto d5
	}
bg:
	td = m.G31
	jm = base.B2i32(L == td)
d6:
	if jm == 0 {
		b2 = L
		b3 = H
		goto X
	}
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[17])))
	jn = m.G5
	b1 = Fn1508(m, L, tg, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	if b1 != 0 {
		goto d7
	}
	aa = 0
	l = jn
	n = l2
	o = l3
	p = c
	f = b
	q = aa
	g = aa
	r = 145
	s = aa
	t = aa
	u = aa
	v = aa
	w = aa
	x = aa
	y = aa
	z = aa
	A = L
	B = H
	goto a
d5:
	jk = 0
	jl = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	te = m.G5
	if jk <= jl {
		jm = jl
		goto d6
	}
	gl = te
	gm = l3
	gn = 144
	gp = jk
	gq = L
	gr = H
	goto U
d7:
	th = m.G5
	jo = *(*int32)(unsafe.Add(a, uint32(th)))
	if !(jo <= 1073741823) {
		aw = b1
		a4 = b + 84
		ax = L
		ay = H
		goto c
	}
	ti = m.G5
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = jp
	jq = b + 84
	if jp != 0 {
		aw = b1
		a4 = jq
		ax = L
		ay = H
		goto c
	}
	eQ = b1
	eR = jq
	eS = L
	eT = H
	goto Y
dL:
	tm = m.G5
	jr = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < jr {
		goto bh
	}
	tn = m.G5
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = js
	if js != 0 {
		goto bh
	}
	to = m.G5
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = eU
	j = b2
	k = b3
	goto i
de:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	tw = m.G5
	if eW == 0 {
		gl = d
		gm = tw
		gn = 156
		gp = 0
		gq = j
		gr = k
		goto U
	}
	tx = m.G5
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	jw = eW
	eX = ty
	goto dg
u:
	o0 = 0
	o2 = d
	o3 = dP
	o4 = h
	o5 = o0
	o6 = dQ
	o7 = dR
	o8 = o0
	o9 = j
	pa = k
	goto aU
bi:
	cw = 0
	l = d
	n = oT
	o = h
	p = c
	f = b
	q = oU
	g = oV
	r = oW
	s = oX
	t = oY
	u = cw
	v = cw
	w = oZ
	x = cw
	y = cw
	z = cw
	A = j
	B = k
	goto a
bj:
	oT = oN
	oU = oO
	oV = oP
	oW = oQ
	oX = 0
	oY = oR
	oZ = oS
	goto bi
bk:
	oM = 0
	oN = oI
	oO = oJ
	oP = oM
	oQ = oK
	oR = oM
	oS = oL
	goto bj
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = oH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	l = d
	n = N
	o = h
	p = c
	f = b
	q = ap
	g = ak
	r = 176
	s = ak
	t = ak
	u = ak
	v = ak
	w = ak
	x = ak
	y = ak
	z = ak
	A = j
	B = k
	goto a
Z:
	uq = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[6])))
	ur = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(ur)+72))
	if kr == 0 {
		goto d8
	}
	us = m.T0[kr].(func(*base.Module, int32, int32) int32)(m, l0, kq)
	a = m.M
	a6 = us
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 != 0 {
		goto ea
	}
	oI = e
	oJ = D
	oK = 180
	oL = 0
	goto bk
bm:
	t7 = m.G5
	if h != t7 {
		goto eb
	}
	e = N
	D = 0
	goto Z
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	N = b5
	goto bm
bn:
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	b5 = j0
	goto j
dh:
	tN = m.G5
	if h != tN {
		goto aa
	}
	tO = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[6])))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(tP)+72))
	if jM == 0 {
		goto ec
	}
	tQ = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l0, jL)
	a = m.M
	a5 = tQ
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	tS = m.G5
	if a5 != 0 {
		goto ee
	}
	ad = 0
	l = d
	n = l2
	o = tS
	p = c
	f = b
	q = ad
	g = ad
	r = 164
	s = ad
	t = ad
	u = ad
	v = ad
	w = ad
	x = ad
	y = ad
	z = ad
	A = j
	B = k
	goto a
di:
	tD = m.G5
	jy = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < jy {
		goto bo
	}
	tE = m.G5
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = jz
	if jz != 0 {
		goto bo
	}
	tF = m.G5
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+84))
	if -1 < tH {
		N = J
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	jA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jA + 1
ef:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c1
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[20])))
	bs = Fn1362(m, tJ, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c2 == c1 {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ab:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jD
	jE = 161
	if bs == jD {
		dP = J
		dQ = jE
		dR = c1
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	tM = m.Env.PyObject_VectorcallMethod(m, tL, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tM
	jF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jF {
		goto bp
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jG
	if jG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jH {
		goto bq
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jI
	if jI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bq:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eY
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c3 == eY {
		dP = J
		dQ = jE
		dR = eY
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jJ {
		b5 = J
		goto j
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jK
	if jK == 0 {
		j0 = J
		j1 = c3
		goto bn
	}
	b5 = J
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eZ
	t6 = m.G9
	b4 = Fn1362(m, t6, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	if b4 != 0 {
		goto eg
	}
	gl = d
	gm = h
	gn = 169
	gp = eZ
	gq = j
	gr = k
	goto U
ec:
	tR = m.Env.PyObject_GetAttr(m, l0, jL)
	a = m.M
	a5 = tR
	goto ed
ee:
	tT = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+84))
	jN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jN {
		goto br
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jO
	if jO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if tU&536870912 != 0 {
		goto aa
	}
	tV = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[22])))
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if jQ == 0 {
		goto eh
	}
	tX = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l0, jP)
	a = m.M
	am = tX
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	tZ = m.G5
	jR = 165
	if am != 0 {
		goto ej
	}
	ae = 0
	l = d
	n = l2
	o = tZ
	p = c
	f = b
	q = ae
	g = ae
	r = jR
	s = ae
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
	y = ae
	z = ae
	A = j
	B = k
	goto a
eh:
	tY = m.Env.PyObject_GetAttr(m, l0, jP)
	a = m.M
	am = tY
	goto ei
ej:
	t0 = m.G31
	if am == t0 {
		goto bs
	}
	t1 = m.G30
	if am == t1 {
		goto bs
	}
	t2 = m.G5
	if am != t2 {
		goto ek
	}
bs:
	t3 = m.G31
	c4 = am
	jU = base.B2i32(am != t3)
el:
	jV = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bt:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jX
	if jU != 0 {
		e = l2
		D = jX
		goto Z
	}
	goto aa
ek:
	jS = 0
	jT = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	t4 = m.G5
	if !(jS <= jT) {
		an = 0
		l = d
		n = l2
		o = t4
		p = c
		f = b
		q = an
		g = an
		r = jR
		s = an
		t = jS
		u = an
		v = an
		w = an
		x = an
		y = an
		z = an
		A = j
		B = k
		goto a
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c4 = t5
	jU = base.B2i32(jT == 0)
	goto el
eg:
	jY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(jY <= 1073741823) {
		b5 = b4
		goto j
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = jZ
	if jZ != 0 {
		b5 = b4
		goto j
	}
	j0 = b4
	j1 = l2
	goto bn
eb:
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t8 = m.G20
	if j2 == t8 {
		goto em
	}
	t9 = m.G21
	if j2 != t9 {
		goto en
	}
em:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	j3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j3 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j3 + 1
eo:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j4
	e2 = j4
ep:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+84))
	uc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = 0
	c5 = uc
	b6 = ub
ac:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e2 != 0 {
		goto eq
	}
	ud = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ue = m.G20
	j7 = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ud != ue {
		goto er
	}
	if j7 <= c6 {
		goto bu
	}
	uf = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(uf+c6<<2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if j8 < 1073741824 {
		e5 = e3
		ka = j8
		goto bv
	}
	e6 = e3
bw:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ug + 1
	ap = e6
es:
	if ao == 0 {
		goto ad
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kf {
		goto ad
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kg
	if kg != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ad:
	kh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kh {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = kh + 1
et:
	uk = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[23])))
	ul = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ul)+72))
	if kj == 0 {
		goto eu
	}
	um = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, ap, ki)
	a = m.M
	c7 = um
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	if c7 != 0 {
		goto ew
	}
	oH = N
	goto bl
en:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	e0 = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	e1 = 0
	j5 = 175
	if e0 == e1 {
		dP = N
		dQ = j5
		dR = e1
		goto u
	}
	ua = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ua)+112))
	if j6 == 0 {
		dP = N
		dQ = j5
		dR = e1
		goto u
	}
	e2 = j6
	goto ep
ae:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kd = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kd {
		goto bx
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = ke
	if ke != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e = N
	D = ao
	goto Z
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5
	goto ae
eq:
	kb = m.T0[e2].(func(*base.Module, int32) int32)(m, b7)
	a = m.M
	if kb != 0 {
		ap = kb
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e7
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == e7 {
		goto ae
	}
	uh = m.G22
	ui = *(*int32)(unsafe.Add(a, uint32(uh)))
	uj = Fn1392(m, kc, ui)
	a = m.M
	if uj != 0 {
		goto ex
	}
	oI = N
	oJ = ao
	oK = 175
	oL = e7
	goto bk
bv:
	*(*int32)(unsafe.Add(a, uint32(e5))) = ka + 1
	e6 = e5
	goto bw
er:
	if j7 <= c6 {
		goto bu
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b7+c6<<2+16)))
	j9 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j9 {
		e6 = e4
		goto bw
	}
	e5 = e4
	ka = j9
	goto bv
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
eu:
	un = m.Env.PyObject_GetAttr(m, ap, ki)
	a = m.M
	c7 = un
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	c8 = m.Env.PyObject_VectorcallMethod(m, up, b+48, int32(-2147483645), int32(0))
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kk {
		goto by
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kl
	if kl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
by:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	km = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < km {
		goto bz
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = kn
	if kn != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
bz:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fa
	if c8 == fa {
		oH = fa
		goto bl
	}
	c9 = 0
	ko = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ko {
		ao = ap
		c5 = c9
		b6 = c9
		goto ac
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kp
	if kp != 0 {
		ao = ap
		c5 = 0
		b6 = c9
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ao = ap
	c5 = 0
	b6 = c9
	goto ac
d8:
	ut = m.Env.PyObject_GetAttr(m, l0, kq)
	a = m.M
	a6 = ut
	goto d9
ea:
	uu = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+84))
	ks = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ks {
		goto bA
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kt
	if kt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bA:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if uv&536870912 == b8 {
		E = b8
		F = b8
		G = b8
		goto bB
	}
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ku
	uw = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[6])))
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if kw == ku {
		goto ey
	}
	uy = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, l0, kv)
	a = m.M
	K = uy
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	kx = 0
	fb = 181
	if K == kx {
		goto bC
	}
	uA = m.G5
	if K != uA {
		goto eA
	}
	ky = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ky + 25335
	uB = m.G4
	uC = *(*int32)(unsafe.Add(a, uint32(uB)))
	uD = m.Env.PyErr_Format(m, uC, ky+123566, b+32)
	a = m.M
bC:
	oG = 0
	oN = e
	oO = D
	oP = oG
	oQ = fb
	oR = kx
	oS = oG
	goto bj
v:
	cv = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = cv
	r = k9
	s = cv
	t = 0
	u = cv
	v = b9
	w = cv
	x = cv
	y = lb
	z = fg
	A = j
	B = k
	goto a
k:
	dO = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = dO
	r = ct
	s = dO
	t = cu
	u = i
	v = E
	w = dO
	x = dO
	y = F
	z = G
	A = j
	B = k
	goto a
bD:
	gk = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gk
	r = oF
	s = gk
	t = dx
	u = i
	v = E
	w = gk
	x = O
	y = F
	z = G
	A = j
	B = k
	goto a
f:
	gj = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gj
	r = bC
	s = bD
	t = gj
	u = i
	v = E
	w = gj
	x = O
	y = F
	z = G
	A = j
	B = k
	goto a
bE:
	oE = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = oB
	r = oC
	s = oE
	t = oD
	u = i
	v = E
	w = oE
	x = C
	y = F
	z = G
	A = j
	B = k
	goto a
l:
	oB = 0
	oC = cr
	oD = cs
	goto bE
af:
	gi = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = gf
	r = gg
	s = gi
	t = gi
	u = i
	v = E
	w = gi
	x = gh
	y = F
	z = G
	A = j
	B = k
	goto a
d:
	gf = 0
	gg = bk
	gh = bl
	goto af
bF:
	oA = 0
	l = ov
	n = ow
	o = h
	p = c
	f = b
	q = D
	g = ox
	r = oy
	s = ah
	t = oz
	u = i
	v = E
	w = oA
	x = oA
	y = F
	z = G
	A = j
	B = k
	goto a
e:
	ov = bg
	ow = bh
	ox = 0
	oy = bi
	oz = bj
	goto bF
m:
	bg = d
	bh = e
	bi = 230
	bj = cq
	goto e
w:
	cp = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = cp
	r = dJ
	s = cp
	t = dK
	u = cp
	v = dL
	w = cp
	x = cp
	y = dM
	z = dN
	A = j
	B = k
	goto a
ag:
	dJ = gb
	dK = 0
	dL = gc
	dM = gd
	dN = ge
	goto w
bB:
	u5 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[22])))
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(u6)+72))
	if lC == 0 {
		goto eB
	}
	u7 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l0, lB)
	a = m.M
	ar = u7
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	lD = 189
	if ar == 0 {
		gb = lD
		gc = E
		gd = F
		ge = G
		goto ag
	}
	u9 = m.G31
	if ar == u9 {
		goto bG
	}
	va = m.G30
	if ar == va {
		goto bG
	}
	vb = m.G5
	if ar != vb {
		goto eD
	}
bG:
	vc = m.G31
	dp = ar
	lG = base.B2i32(ar != vc)
eE:
	lH = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lH {
		goto bH
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lI
	if lI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if lG != 0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	lJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lJ {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lJ + 1
eG:
	ve = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[22])))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if lL == 0 {
		goto eH
	}
	vg = m.T0[lL].(func(*base.Module, int32, int32) int32)(m, l0, lK)
	a = m.M
	dq = vg
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	lM = 190
	if dq == 0 {
		gb = lM
		gc = E
		gd = F
		ge = G
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	fl = 0
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[21])))
	vk = m.Env.PyObject_VectorcallMethod(m, vj, b+48, int32(-2147483646), fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vk
	Fn1339(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lN = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lN {
		goto bI
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lO
	if lO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bI:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lP
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == lP {
		dJ = lM
		dK = fl
		dL = E
		dM = F
		dN = G
		goto w
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lQ {
		goto bJ
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lR
	if lR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
eF:
	vl = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[25])))
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(vm)+72))
	if lT == 0 {
		goto eJ
	}
	vn = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, l0, lS)
	a = m.M
	i = vn
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	if i != 0 {
		goto eL
	}
	dJ = 192
	dK = 0
	dL = E
	dM = F
	dN = G
	goto w
ey:
	uz = m.Env.PyObject_GetAttr(m, l0, kv)
	a = m.M
	K = uz
	goto ez
eA:
	kz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	uE = m.G9
	uF = m.G1
	if kz == uE {
		goto eM
	}
	kA = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[26])))
	uG = m.G28
	if kz != uG {
		goto eN
	}
eM:
	kB = m.Env.PyDict_Size(m, K)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(K)))
	if kC <= 1073741823 {
		goto eO
	}
	dd = K
	fe = 1
	ff = kB
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	if dd == 0 {
		goto bC
	}
	kJ = fe
	kK = ff
eP:
	kL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kL {
		goto bL
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kM
	if kM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bL:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kN
	de = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if de == kN {
		goto ah
	}
	kO = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kO {
		goto ah
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kP
	if kP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ah:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kQ
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	kR = kQ
	a8 = df
	aq = df
	a9 = df
eQ:
	uK = Fn1509(m, kR, kK, b+80, b+100, b+108, kJ)
	a = m.M
	switch uK + 1 {
	case 0:
		gb = fb
		gc = a8
		gd = aq
		ge = a9
		goto ag
	case 1:
		goto eR
	default:
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto ai
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kS {
		goto ai
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kT
	if kT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ai:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kU
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == kU {
		goto aj
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kV {
		goto aj
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kW
	if kW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aj:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uL = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	fh = uL
eS:
	az = *(*int32)(unsafe.Add(a, uint32(fh)))
	if az == 0 {
		goto eT
	}
	uM = m.G5
	if az != uM {
		goto eU
	}
eT:
	kX = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if kX != 0 {
		fh = kX
		goto eS
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	fi = ca
	dh = ca
	fj = ca
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	uO = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[9])))
	uP = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(uP)+72))
	if k1 == 0 {
		goto eW
	}
	uQ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, b9, k0)
	a = m.M
	bu = uQ
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	if bu != 0 {
		goto eY
	}
	di = 0
	Fn1339(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	uS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1339(m, uS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	uT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	uU = m.G25
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = Fn1506(m, bt, uV)
	a = m.M
	if uW != 0 {
		goto eZ
	}
	k9 = 183
	la = fi
	cc = dh
	cd = fj
	lb = aq
e0:
	lc = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = la
	if dk == 0 {
		goto ak
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ld {
		goto ak
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = le
	if le != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ak:
	if cd == 0 {
		goto al
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lf {
		goto al
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = lg
	if lg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
al:
	if cc != 0 {
		goto e1
	}
	goto v
eN:
	if kA == 0 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	kE = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, kA, b+48, int32(-2147483647), kE)
	a = m.M
	if a7 != 0 {
		goto e3
	}
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = da
	oT = e
	oU = D
	oV = da
	oW = fb
	oX = kE
	oY = da
	oZ = da
	goto bi
eO:
	kD = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = kC + kD
	dd = K
	fe = kD
	ff = kB
	goto bK
x:
	dd = db
	fe = dc
	ff = 0
	goto bK
e2:
	uJ = m.Env.PyObject_GetIter(m, K)
	a = m.M
	db = uJ
	dc = 0
	goto x
e3:
	kF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	uH = m.G21
	if kF == uH {
		goto e4
	}
	uI = m.G20
	if kF != uI {
		goto e5
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	kG = 0
	kJ = kG
	kK = kG
	goto eP
e5:
	fc = m.Env.PyObject_GetIter(m, a7)
	a = m.M
	fd = 0
	kH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kH {
		db = fc
		dc = fd
		goto x
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kI
	if kI != 0 {
		db = fc
		dc = fd
		goto x
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	db = fc
	dc = fd
	goto x
bM:
	kR = lz
	a8 = b9
	aq = lA
	a9 = fg
	goto eQ
eR:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lx = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lx {
		goto bN
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ly
	if ly != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	E = a8
	F = aq
	G = a9
	goto bB
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	kY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kY {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kY + 1
e6:
	dg = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	kZ = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kZ {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = kZ + 1
e7:
	uN = m.Env.PyException_GetTraceback(m, az)
	a = m.M
	fi = az
	dh = uN
	fj = dg
	goto eV
eW:
	uR = m.Env.PyObject_GetAttr(m, b9, k0)
	a = m.M
	bu = uR
	goto eX
e1:
	lv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lv {
		goto v
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = lw
	if lw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto v
eZ:
	do = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+88)) = ls
	if do == ls {
		goto am
	}
	lt = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lt {
		goto am
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lu
	if lu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	Fn1507(m, bt, fj, fi, dh)
	a = m.M
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lz = u4
	lA = aq
	goto bM
e8:
	lh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lh {
		goto bO
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = li
	if li != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bO:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lj
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl == lj {
		goto an
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lk {
		goto an
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ll
	if ll != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lm
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dm == lm {
		goto ao
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ln {
		goto ao
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lo
	if lo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lp
	dn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dn == lp {
		goto ap
	}
	lq = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lq {
		goto ap
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lr
	if lr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lz = u3
	lA = bu
	goto bM
eY:
	if aq == 0 {
		goto aq
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < k2 {
		goto aq
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = k3
	if k3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	k4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k4 {
		k5 = e
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k4 + 1
	uX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	k5 = uX
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k5
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[24])))
	k6 = 0
	cb = m.Env.PyObject_VectorcallMethod(m, uZ, b+48, int32(-2147483645), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	dj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dj == k6 {
		goto ar
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k7 {
		goto ar
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k8
	if k8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if cb != 0 {
		goto e8
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k9 = 187
	la = u1
	cc = u0
	cd = u2
	lb = bu
	goto e0
eB:
	u8 = m.Env.PyObject_GetAttr(m, l0, lB)
	a = m.M
	ar = u8
	goto eC
eD:
	lE = 0
	lF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	if lF < lE {
		dJ = lD
		dK = lE
		dL = E
		dM = F
		dN = G
		goto w
	}
	vd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dp = vd
	lG = base.B2i32(lF == 0)
	goto eE
eH:
	vh = m.Env.PyObject_GetAttr(m, l0, lK)
	a = m.M
	dq = vh
	goto eI
eJ:
	vo = m.Env.PyObject_GetAttr(m, l0, lS)
	a = m.M
	i = vo
	goto eK
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	lU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lU {
		lV = i
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lU + 1
	vp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lV = vp
fa:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[27])))
	lW = m.Env.PyObject_VectorcallMethod(m, vr, b+48, int32(-2147483647), fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lW
	ds = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ds == fn {
		aA = lW
		goto fb
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lX {
		goto bP
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lY
	if lY != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bP:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = vs
fb:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fo
	bv = 193
	if aA == fo {
		ct = bv
		cu = fo
		goto k
	}
	vt = m.G31
	if aA == vt {
		goto bQ
	}
	vu = m.G30
	if aA == vu {
		goto bQ
	}
	vv = m.G5
	if aA != vv {
		goto fc
	}
bQ:
	vw = m.G31
	dt = aA
	l7 = base.B2i32(aA != vw)
fd:
	l8 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < l8 {
		goto bR
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = l9
	if l9 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bR:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = du
	if l7 != 0 {
		goto bS
	}
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[28])))
	aB = Fn1357(m, vz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	if aB == ma {
		bk = bv
		bl = du
		goto d
	}
	vA = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[29])))
	vB = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if mc == 0 {
		goto fe
	}
	vC = m.T0[mc].(func(*base.Module, int32, int32) int32)(m, aB, mb)
	a = m.M
	af = vC
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	if af == 0 {
		bk = bv
		bl = du
		goto d
	}
	md = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < md {
		goto bT
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = me
	if me != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	vE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	vF = m.G43
	if vE == vF {
		goto fg
	}
	ce = af
	mj = b + 52
	mk = -2147483647
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	vG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vG
	vH = Fn1362(m, ce, mj, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vH
	vI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, vI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ml {
		goto bU
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mm
	if mm != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bU:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fq
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == fq {
		ct = bv
		cu = fq
		goto k
	}
	vJ = m.G31
	if ba == vJ {
		goto bV
	}
	vK = m.G30
	if ba == vK {
		goto bV
	}
	vL = m.G5
	if ba != vL {
		goto fi
	}
bV:
	vM = m.G31
	dw = ba
	mp = base.B2i32(ba != vM)
fj:
	mq = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mq {
		goto bW
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mr
	if mr != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	if mp == fr {
		goto bS
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[30])))
	O = Fn1357(m, vP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	if O != 0 {
		goto fk
	}
	ct = 194
	cu = fr
	goto k
fc:
	lZ = 0
	l6 = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if l6 < lZ {
		ct = bv
		cu = lZ
		goto k
	}
	vx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dt = vx
	l7 = base.B2i32(l6 == 0)
	goto fd
bS:
	wD = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[31])))
	wE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(wE)+72))
	if nE == 0 {
		goto fl
	}
	wF = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, l0, nD)
	a = m.M
	ah = wF
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if ah != 0 {
		goto fn
	}
	bk = 220
	bl = du
	goto d
fe:
	vD = m.Env.PyObject_GetAttr(m, aB, mb)
	a = m.M
	af = vD
	goto ff
fg:
	fp = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fp
	dv = *(*int32)(unsafe.Add(a, uint32(af)+8))
	mf = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mf + 1
fo:
	mg = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mg {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mg + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	mh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mh {
		goto bX
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mi
	if mi != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bX:
	ce = dv
	mj = b + 48
	mk = 2
	goto fh
fi:
	mn = 0
	mo = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	if mo < mn {
		ct = bv
		cu = mn
		goto k
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dw = vN
	mp = base.B2i32(mo == 0)
	goto fj
fk:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	ms = m.Env.PySequence_Contains(m, e, i)
	a = m.M
	if !(dx <= ms) {
		oF = 195
		goto bD
	}
	if ms != 1 {
		goto fq
	}
	fs = Fn1510(m, e, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fs
	if fs != 0 {
		goto fr
	}
	oF = 196
	goto bD
g:
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[30])))
	bw = Fn1357(m, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	if bw != 0 {
		goto fs
	}
	cr = 202
	cs = dx
	goto l
fq:
	cf = 0
	mv = m.Env.PySequence_Contains(m, d, i)
	a = m.M
	if cf <= mv {
		goto ft
	}
	bC = 197
	bD = cf
	goto f
fr:
	mt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mt {
		goto bY
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mu
	if mu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	C = fs
	goto g
ft:
	if mv != 1 {
		goto fu
	}
	ft = Fn1510(m, d, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ft
	if ft != 0 {
		goto fv
	}
	bC = 198
	bD = cf
	goto f
fu:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[32])))
	fu = Fn1357(m, vR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fu
	my = 199
	if fu == 0 {
		bC = my
		bD = cf
		goto f
	}
	mz = m.Env.PyObject_HasAttrWithError(m, fu, i)
	a = m.M
	if mz == -1 {
		bC = my
		bD = cf
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mA = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < mA {
		goto bZ
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mB
	if mB != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bZ:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fw
	if mz != 0 {
		goto fw
	}
	C = O
	goto g
fv:
	mw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mw {
		goto b0
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mx
	if mx != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	C = ft
	goto g
fw:
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[32])))
	fx = Fn1357(m, vT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fx
	mC = 200
	if fx == 0 {
		bC = mC
		bD = fw
		goto f
	}
	cg = Fn1511(m, fx, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cg
	if cg == 0 {
		bC = mC
		bD = fw
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mD = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mD {
		goto b1
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mE
	if mE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	mF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mF {
		C = cg
		goto g
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mG
	if mG != 0 {
		C = cg
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	C = cg
	goto g
fs:
	mH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mH {
		goto b2
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mI
	if mI != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b2:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fz
	if C == bw {
		goto fx
	}
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[7])))
	aC = Fn1357(m, vX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	fA = 203
	if aC == 0 {
		cr = fA
		cs = fz
		goto l
	}
	vY = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[33])))
	vZ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if mK == 0 {
		goto fy
	}
	v0 = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, aC, mJ)
	a = m.M
	fB = v0
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fB
	if fB == 0 {
		cr = fA
		cs = fz
		goto l
	}
	mL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mL {
		goto b3
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mM
	if mM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b3:
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mN
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mO = m.Env.PyObject_IsInstance(m, C, v2)
	a = m.M
	if mO == -1 {
		cr = fA
		cs = mN
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mP = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mP {
		goto b4
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = mQ
	if mQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
b4:
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mR
	if mO == mR {
		goto fA
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1512(m, bx, b+96, b+92, b+88)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mS {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = mS + 1
fB:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[34])))
	v5 = m.Env.PyObject_VectorcallMethod(m, v4, b+48, int32(-2147483647), ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v5
	Fn1339(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	mT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if mT == ch {
		goto fC
	}
	dy = 0
	Fn1339(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dy
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1507(m, bx, v6, v7, v8)
	a = m.M
	cF = mT
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = dy
	aK = ch
	aL = i
	aM = E
	aN = dy
	aO = C
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fD:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	bb = 218
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[35])))
	aD = Fn1357(m, wq)
	a = m.M
	if aD == dz {
		cr = bb
		cs = dz
		goto l
	}
	wr = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[36])))
	ws = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	na = *(*int32)(unsafe.Add(a, uint32(ws)+72))
	if na == 0 {
		goto fE
	}
	wt = m.T0[na].(func(*base.Module, int32, int32) int32)(m, aD, m9)
	a = m.M
	ag = wt
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	if ag != 0 {
		goto fG
	}
	oB = aD
	oC = bb
	oD = dz
	goto bE
as:
	m8 = 0
	cF = fH
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = m8
	aK = m8
	aL = i
	aM = E
	aN = fI
	aO = C
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fx:
	if bO != 0 {
		goto fD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m6 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m6 + 1
fH:
	m7 = 0
	Fn1339(m, m7)
	a = m.M
	fH = l0
	fI = m7
	goto as
fy:
	v1 = m.Env.PyObject_GetAttr(m, aC, mJ)
	a = m.M
	fB = v1
	goto fz
fA:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < m4 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = m4 + 1
fI:
	m5 = 0
	Fn1339(m, m5)
	a = m.M
	fH = C
	fI = m5
	goto as
fC:
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1339(m, v9)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = by
	Fn1339(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	wa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = by
	wb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, wb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	wc = m.G11
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = Fn1506(m, bx, wd)
	a = m.M
	if we != 0 {
		goto fJ
	}
	mV = 208
fK:
	wj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1507(m, bx, wj, wk, wl)
	a = m.M
	gf = by
	gg = mV
	gh = C
	goto af
fL:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mW {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mW + 1
fM:
	Fn1339(m, 0)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mX {
		goto b5
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = mY
	if mY != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mZ {
		goto b6
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = m0
	if m0 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
b6:
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m1
	fG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	m2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m2 {
		goto b7
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = m3
	if m3 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	wm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	wn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1507(m, bx, wm, wn, wo)
	a = m.M
	fH = l0
	fI = m1
	goto as
fJ:
	mU = m.G1
	Fn1370(m, mU+70928, 208, mU+2819)
	a = m.M
	Fn1513(m, bx, b+104, b+84, b+100)
	a = m.M
	if bO == 0 {
		goto fL
	}
	wf = m.Env.PyThreadState_Get(m)
	a = m.M
	wg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1393(m, wf, wg, wh, wi)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fD
	mV = 211
	goto fK
fE:
	wu = m.Env.PyObject_GetAttr(m, aD, m9)
	a = m.M
	ag = wu
	goto fF
fG:
	nb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nb {
		goto b8
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nc
	if nc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b8:
	wv = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ww = m.G43
	if wv == ww {
		goto fN
	}
	fJ = 0
	ci = ag
	nh = b + 52
	ni = -2147483648
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fJ
	wx = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[37])))
	if bc == 0 {
		bk = bb
		bl = C
		goto d
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nj {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = nj + 1
fP:
	wy = m.Env.PyObject_Vectorcall(m, ci, nh, ni, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wy
	Fn1339(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	nk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nk {
		goto b9
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nl
	if nl != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b9:
	nm = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < nm {
		goto ca
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = nn
	if nn != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ca:
	no = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = no
	np = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if np == no {
		bk = bb
		bl = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	nq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	wz = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if aE == nq {
		bk = bb
		bl = C
		goto d
	}
	nr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nr {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = nr + 1
fQ:
	wA = m.G15
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyObject_Vectorcall(m, wB, b+52, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wC
	ns = 0
	Fn1339(m, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ns
	fK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < nt {
		goto cb
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = nu
	if nu != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nv {
		goto cc
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nw
	if nw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cc:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ny == nx {
		bk = bb
		bl = C
		goto d
	}
	nz = 0
	Fn1403(m, ny, nz, nz)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nA = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nA {
		goto cd
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = nB
	if nB != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
cd:
	nC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nC
	gf = nC
	gg = bb
	gh = C
	goto af
fN:
	dA = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nd {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = nd + 1
fR:
	ne = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < ne {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = ne + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
	nf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ce:
	fJ = dA
	ci = dB
	nh = b + 48
	ni = 1
	goto fO
fl:
	wG = m.Env.PyObject_GetAttr(m, l0, nD)
	a = m.M
	ah = wG
	goto fm
fn:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fM
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1512(m, bz, b+88, b+92, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fM
	wH = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cj
	if cj == fM {
		goto fT
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < nF {
		nG = cj
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = nF + 1
	wI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nG = wI
fU:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[39])))
	wL = m.Env.PyObject_Vectorcall(m, wK, b+48|4, int32(-2147483647), nG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = wL
	nH = 0
	Fn1339(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nH
	fN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nI = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < nI {
		goto cf
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = nJ
	if nJ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if nK != 0 {
		goto fV
	}
fT:
	wM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1339(m, wM)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	wN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1339(m, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	Fn1339(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	wO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	wP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, wP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	wQ = m.G11
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	wS = Fn1506(m, bz, wR)
	a = m.M
	if wS != 0 {
		goto fW
	}
	nM = 222
fX:
	wX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1507(m, bz, wX, wY, wZ)
	a = m.M
	dE = 0
	dF = nM
at:
	f2 = 0
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = dE
	r = dF
	s = ah
	t = f2
	u = i
	v = E
	w = f2
	x = f2
	y = F
	z = G
	A = j
	B = k
	goto a
fY:
	bB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1512(m, bB, b+96, b+92, b+88)
	a = m.M
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	x3 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[38])))
	if bf == f3 {
		goto cg
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oc {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = oc + 1
fZ:
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[39])))
	aG = m.Env.PyObject_Vectorcall(m, x5, b+48|4, int32(-2147483647), bf)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, x6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < od {
		goto ch
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = oe
	if oe != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ch:
	if aG == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	of = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < of {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = of + 1
f0:
	x7 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[6])))
	x8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(x8)+72))
	if oh == 0 {
		goto f1
	}
	x9 = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, l0, og)
	a = m.M
	dG = x9
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dG
	oi = 241
	if dG != 0 {
		goto f3
	}
	f5 = aj
	f6 = oi
	f7 = aG
ci:
	yi = *(*int32)(unsafe.Add(a, uint32(b)+96))
	yj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1507(m, bB, yi, yj, yk)
	a = m.M
	l = d
	n = e
	o = h
	p = c
	f = b
	q = D
	g = f5
	r = f6
	s = ah
	t = aj
	u = i
	v = E
	w = f7
	x = 0
	y = F
	z = G
	A = j
	B = k
	goto a
f4:
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, w3)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, w4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1339(m, w5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1507(m, bz, w6, w7, w8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[40])))
	nN = Fn1357(m, xa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nN
	fP = 229
	if nN == ai {
		bg = d
		bh = e
		bi = fP
		bj = ai
		goto e
	}
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[32])))
	aF = Fn1357(m, xc)
	a = m.M
	if aF == 0 {
		cq = ai
		goto m
	}
	xd = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[17])))
	xe = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(xe)+72))
	if nP == 0 {
		goto f5
	}
	xf = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, aF, nO)
	a = m.M
	I = xf
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	if I != 0 {
		goto f7
	}
	ov = d
	ow = e
	ox = aF
	oy = 230
	oz = ai
	goto bF
fV:
	ck = 0
	Fn1339(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn1507(m, bz, w0, w1, w2)
	a = m.M
	cF = nK
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = ah
	aK = ck
	aL = i
	aM = E
	aN = ck
	aO = ck
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
fW:
	nL = m.G1
	Fn1370(m, nL+70928, 222, nL+2819)
	a = m.M
	Fn1513(m, bz, b+100, b+104, b+76)
	a = m.M
	if bO == 0 {
		goto f4
	}
	wT = m.Env.PyThreadState_Get(m)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn1393(m, wT, wU, wV, wW)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	nM = 225
	goto fX
f5:
	xg = m.Env.PyObject_GetAttr(m, aF, nO)
	a = m.M
	I = xg
	goto f6
f7:
	nQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nQ {
		goto cj
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nR
	if nR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cj:
	xh = m.G5
	if I == xh {
		xi = m.G1
		xj = m.G10
		xk = *(*int32)(unsafe.Add(a, uint32(xj)))
		m.Env.PyErr_SetString(m, xk, xi+76850)
		a = m.M
		bg = d
		bh = e
		bi = 230
		bj = ai
		goto e
	}
	xl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xm = m.G9
	if xl != xm {
		goto f8
	}
	xn = *(*int32)(unsafe.Add(a, uint32(I)))
	if xn != 1 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	cm = I
y:
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nW
	xp = m.G5
	if d != xp {
		goto ga
	}
	xq = m.G1
	xr = m.G10
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.Env.PyErr_SetString(m, xs, xq+76850)
	a = m.M
	xt = m.G5
	bg = xt
	bh = e
	bi = 230
	bj = nW
	goto e
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fQ
	xo = m.G9
	fR = Fn1362(m, xo, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fR
	if fR == fQ {
		cq = fQ
		goto m
	}
	nU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nU {
		goto ck
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nV
	if nV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ck:
	cm = fR
	goto y
f9:
	cl = m.Env.PyDict_Copy(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	if cl == 0 {
		cq = ai
		goto m
	}
	nS = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(nS <= 1073741823) {
		cm = cl
		goto y
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nT
	if nT != 0 {
		cm = cl
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cm = cl
	goto y
ga:
	xu = m.Env.PyDict_Update(m, cm, d)
	a = m.M
	if -1 < xu {
		goto gb
	}
	fS = 0
	xv = m.G4
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.Env.PyErr_ExceptionMatches(m, xw)
	a = m.M
	if xx == fS {
		cq = fS
		goto m
	}
	xy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = xz
	xA = m.G1
	xB = m.G10
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+63097, b)
	a = m.M
	bg = d
	bh = e
	bi = 230
	bj = fS
	goto e
gb:
	xE = m.G5
	if e == xE {
		xF = m.G1
		xG = m.G10
		xH = *(*int32)(unsafe.Add(a, uint32(xG)))
		m.Env.PyErr_SetString(m, xH, xF+76850)
		a = m.M
		xI = m.G5
		bg = d
		bh = xI
		bi = 230
		bj = 0
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	xJ = m.Env.PyDict_Update(m, cn, e)
	a = m.M
	if -1 < xJ {
		goto gc
	}
	fT = 0
	xK = m.G4
	xL = *(*int32)(unsafe.Add(a, uint32(xK)))
	xM = m.Env.PyErr_ExceptionMatches(m, xL)
	a = m.M
	if xM == fT {
		cq = fT
		goto m
	}
	xN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xO
	xP = m.G1
	xQ = m.G10
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xS = m.Env.PyErr_Format(m, xR, xP+63097, b+16)
	a = m.M
	bg = d
	bh = e
	bi = 230
	bj = fT
	goto e
gc:
	xT = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[41])))
	xU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(xU)+72))
	if nY == 0 {
		goto gd
	}
	xV = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, l0, nX)
	a = m.M
	bd = xV
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	fU = 0
	if bd != 0 {
		goto gf
	}
	dE = fU
	dF = 233
	goto at
gd:
	xW = m.Env.PyObject_GetAttr(m, l0, nX)
	a = m.M
	bd = xW
	goto ge
gf:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	xX = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	xY = m.G43
	if xX == xY {
		goto gg
	}
	dC = b + 48 | 4
	dD = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xZ
	x0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[42])))
	if be == 0 {
		dE = fU
		dF = fP
		goto at
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n3 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = n3 + 1
gh:
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aj = m.Env.PyObject_Vectorcall(m, x1, dC, dD, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < n4 {
		goto cl
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = n5
	if n5 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n6 {
		goto cm
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n7
	if n7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n8 {
		goto cn
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = n9
	if n9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cn:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oa = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < oa {
		goto co
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ob
	if ob != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aj != 0 {
		goto fY
	}
	dE = fU
	dF = fP
	goto at
gg:
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nZ {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = nZ + 1
gi:
	n0 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < n0 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = n0 + 1
gj:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	fZ = 2
	f0 = b + 48
	n1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < n1 {
		dC = f0
		dD = fZ
		goto au
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = n2
	if n2 != 0 {
		dC = f0
		dD = fZ
		goto au
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	dC = f0
	dD = fZ
	goto au
av:
	ou = 0
	Fn1339(m, ou)
	a = m.M
	yl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+92))
	yn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1507(m, bB, yl, ym, yn)
	a = m.M
	cF = f9
	cG = d
	cH = e
	cI = h
	cJ = c
	cK = b
	aI = D
	aJ = ah
	aK = aj
	aL = i
	aM = E
	aN = ga
	aO = ou
	aP = F
	aQ = G
	aR = j
	aS = k
	goto p
cp:
	*(*int32)(unsafe.Add(a, uint32(f8))) = os + 1
	f9 = f8
	ga = ot
	goto av
gk:
	dH = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = dI
	if dH == dI {
		goto aw
	}
	op = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < op {
		goto aw
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oq
	if oq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aw:
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741824 <= or {
		f9 = l0
		ga = dI
		goto av
	}
	f8 = l0
	os = or
	ot = dI
	goto cp
cg:
	as = 0
	Fn1339(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	Fn1339(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	Fn1339(m, as)
	a = m.M
	Fn1339(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	yd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1339(m, yd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	ye = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1339(m, ye)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	yf = m.G11
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = Fn1506(m, bB, yg)
	a = m.M
	if yh != 0 {
		goto gk
	}
	oo = 0
	f5 = oo
	f6 = 237
	f7 = oo
	goto ci
f1:
	ya = m.Env.PyObject_GetAttr(m, l0, og)
	a = m.M
	dG = ya
	goto f2
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[43])))
	co = m.Env.PyObject_VectorcallMethod(m, yc, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = co
	Fn1339(m, aj)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oj = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oj {
		goto cq
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = ok
	if ok != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if co == 0 {
		f5 = 0
		f6 = oi
		f7 = aG
		goto ci
	}
	ol = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ol {
		goto cr
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = om
	if om != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	on = *(*int32)(unsafe.Add(a, uint32(aG)))
	if on < 1073741824 {
		f8 = aG
		os = on
		ot = aG
		goto cp
	}
	f9 = aG
	ga = aG
	goto av
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, qa, b, c, qb, qc, gm, dJ, qd, qe, qf, gn, gp, qg, dK, qh int32
	var bj, gq, gr, qi, qj, qk, gs, J, ql, qm, b7, dL, gt, gu, gv, gw int32
	var gx, bk, gy, gz, gA, qn, b8, gB, gC, gD, gE, gF, gG, gH, dM, gI int32
	var qo, gJ, aN, dN, gK, qp, gL, gM, gN, dO, dP, qq, dQ, gO, gP, b9 int32
	var ca, gQ, gR, ag, bl, dR, qr, gS, gT, at, qs, qt, qu, gU, qv, cb int32
	var qw, dS, gV, dT, cc, bm, gW, gX, gY, dU, dV, au, qx, qy, qz, qA int32
	var d, gZ, g0, qB, qC, qD, g1, g2, qE, qF, qG, g3, g4, qH, qI, qJ int32
	var g5, g6, qK, qL, qM, dW, bn, qN, qO, qP, qQ, bo, dX, g7, g8, dY int32
	var g9, ha, hb, hc, hd, qR, qS, he, qT, qU, ah, bp, dZ, qV, hf, qW int32
	var hg, qX, qY, av, hh, hi, d0, qZ, q0, hj, hk, hl, hm, d1, q1, q2 int32
	var ai, q3, hn, q4, ho, q5, q6, aO, hp, hq, hr, q7, d2, hs, q8, q9 int32
	var o, ra, rb, aj, aP, bq, rc, ht, rd, hu, re, rf, K, hv, hw, rg int32
	var rh, ak, ri, hx, rj, hy, rk, rl, aw, hz, hA, aQ, hB, hC, hD, hE int32
	var d3, rm, rn, d4, br, hF, hG, d5, d6, d7, hH, hI, aR, cd, ce, ro int32
	var rp, ax, hJ, rq, hK, hL, hM, hN, hO, hP, hQ, d8, hR, hS, d9, hT int32
	var hU, cf, hV, hW, hX, hY, hZ, rr, ea, eb, ay, cg, bs, h0, rs, rt int32
	var h1, h2, h3, ec, ru, h4, rv, rw, h5, rx, ry, rz, rA, rB, ed, rC int32
	var ee, ch, h6, al, bt, rD, rE, h7, rF, ef, h8, eg, h9, ia, eh, ei int32
	var ib, ej, ic, rG, rH, rI, ek, id, ie, ig, ih, ii, ij, el, rJ, rK int32
	var rL, em, rM, rN, ik, rO, en, rP, bu, il, im, rQ, rR, rS, in, eo int32
	var ci, rT, io, rU, ip, rV, rW, az, iq, ep, ir, is, eq, rX, it, iu int32
	var iv, iw, ix, iy, rY, er, rZ, bv, iz, iA, r0, r1, r2, iB, L, r3 int32
	var iC, r4, iD, r5, r6, N, es, iE, iF, r7, r8, et, bw, iG, iH, eu int32
	var ev, iI, iJ, cj, aA, ck, iK, r9, sa, cl, iL, iM, iN, iO, O, sb int32
	var sc, sd, se, iP, iQ, iR, iS, iT, iU, iV, cm, ew, iW, sf, iX, iY int32
	var aS, sg, sh, iZ, i0, i1, i2, aB, i3, si, bx, sj, sk, sl, sm, sn int32
	var B, i4, i5, so, sp, ex, i6, sq, sr, ss, st, i7, by, i8, i9, ja int32
	var jb, ey, cn, su, sv, jc, C, jd, je, sw, sx, sy, sz, jf, jg, jh int32
	var ji, jj, ez, jk, sA, eA, sB, bz, jl, jm, sC, sD, sE, jn, P, sF int32
	var jo, sG, jp, sH, sI, co, cp, jq, jr, bA, sJ, eB, js, sK, sL, jt int32
	var eC, ju, sM, jv, cq, eD, eE, D, eF, sN, sO, sP, sQ, jw, eG, sR int32
	var jx, sS, sT, eH, sU, sV, sW, sX, jy, eI, jz, eJ, eK, jA, jB, jC int32
	var jD, aT, jE, sY, jF, sZ, s0, jG, eL, jH, jI, jJ, jK, s1, eM, s2 int32
	var cr, jL, jM, s3, s4, s5, jN, jO, aU, eN, jP, s6, jQ, s7, eO, s8 int32
	var s9, eP, bB, jR, jS, eQ, eR, eS, jT, jU, am, cs, ct, ta, eT, jV int32
	var jW, jX, jY, eU, jZ, j0, j1, cu, j2, j3, eV, j4, cv, j5, j6, eW int32
	var tb, Q, j7, tc, eX, td, bC, j8, j9, te, tf, tg, ka, kb, kc, R int32
	var th, kd, ti, ke, tj, tk, aC, kf, kg, kh, ki, kj, kk, kl, km, tl int32
	var tm, eY, cw, cx, cy, kn, ko, kp, kq, eZ, bD, E, cz, e0, cA, kr int32
	var ks, e1, cB, kt, ku, e2, kv, tn, kw, cC, kx, ky, to, e3, aD, tp int32
	var kz, e4, kA, e5, kB, tq, kC, aV, e6, kD, kE, kF, tr, kG, kH, e7 int32
	var e8, kI, ts, cD, kJ, s, e9, kK, kL, kM, tt, tu, cE, aW, kN, kO int32
	var fa, kP, kQ, fb, tv, tw, tx, cF, kR, kS, kT, kU, kV, ty, tz, tA int32
	var kW, kX, bE, kY, kZ, tB, tC, tD, tE, tF, cG, k0, k1, fc, k2, k3 int32
	var cH, k4, k5, cI, aX, tG, fd, cJ, k6, fe, k7, tH, tI, k8, k9, la int32
	var lb, lc, ld, tJ, tK, tL, tM, tN, le, tO, tP, aY, lf, tQ, tR, lg int32
	var lh, tS, ff, fg, li, lj, fh, lk, ll, lm, fi, fj, ln, tT, tU, fk int32
	var lo, fl, lp, tV, tW, cK, lq, fm, tX, lr, tY, tZ, ls, t0, t1, t2 int32
	var t3, lt, cL, cM, lu, lv, lw, fn, lx, ly, cN, lz, lA, lB, t4, bF int32
	var lC, lD, t5, t6, t7, lE, t8, lF, fo, t9, lG, cO, lH, ua, lI, fp int32
	var ub, uc, aZ, cP, lJ, lK, lL, lM, lN, lO, lP, lQ, fq, ud, lR, lS int32
	var a0, lT, ue, uf, ug, lU, lV, lW, uh, a1, lX, fr, bG, lY, cQ, lZ int32
	var ui, l3, uj, fs, l4, l5, l6, l7, cR, uk, ul, ft, fu, l8, l9, ma int32
	var cS, mb, mc, md, cT, me, mf, mg, cU, mh, mi, fv, mj, um, fw, un int32
	var bH, mk, ml, uo, up, uq, fx, fy, ur, mm, cV, mn, us, ut, uu, mo int32
	var bI, fz, mp, mq, cW, uv, uw, a2, mr, ms, fA, ux, uy, bJ, mt, uz int32
	var uA, fB, bK, mu, mv, fC, fD, fE, mw, mx, bL, cX, cY, uB, uC, uD int32
	var uE, bM, fF, my, mz, mA, mB, mC, mD, mE, mF, fG, bN, uF, uG, fH int32
	var mG, cZ, mH, mI, a3, mJ, mK, uH, uI, bO, mL, mM, mN, fI, mO, mP int32
	var mQ, fJ, mR, mS, uJ, uK, uL, uM, uN, uO, mT, mU, uP, fK, c0, c1 int32
	var fL, fM, mV, mW, fN, mX, uQ, mY, uR, uS, mZ, m0, uT, uU, t, bP int32
	var c2, m1, m2, uV, fO, uW, bQ, m3, m4, uX, uY, uZ, m5, S, u0, m6 int32
	var u1, m7, u2, u3, aE, m8, m9, na, nb, nc, nd, ne, nf, u4, bR, ng int32
	var nh, u5, u6, u7, ni, u8, nj, fP, bS, u9, va, vb, vc, nk, nl, nm int32
	var c3, bT, nn, c4, no, vd, ve, a4, vf, vg, np, c5, fQ, nq, nr, vh int32
	var ns, bU, vi, vj, fR, nt, nu, vk, vl, vm, p, nv, fS, bV, nw, c6 int32
	var nx, vn, vo, ny, nz, fT, nA, nB, fU, nC, nD, fV, nE, nF, nG, c7 int32
	var nH, nI, nJ, c8, vp, nK, c9, da, nL, nM, nN, nO, nP, nQ, nR, a5 int32
	var db, dc, vq, vr, dd, nS, nT, nU, nV, nW, nX, de, a6, a7, an, vs int32
	var vt, fW, a8, nY, nZ, fX, fY, n0, n1, df, dg, aF, vu, vv, fZ, dh int32
	var n2, n3, n4, n5, di, n6, n7, f0, n8, n9, oa, f1, f2, a9, ba, ob int32
	var oc, od, oe, of, og, oh, oi, bb, T, bc, dj, oj, ok, ol, om, on int32
	var bd, bW, dk, oo, op, oq, or, os, dl, ot, ou, ov, ow, vw, aG, ao int32
	var vx, ox, vy, vz, vA, vB, vC, f3, oy, f4, oz, vD, oA, f5, oB, vE int32
	var vF, f6, oC, f7, oD, vG, oE, f8, oF, dm, dn, do, F, aH, G, H int32
	var be, dp, oG, oH, oI, oJ, oK, oL, oM, U, f9, vH, oN, oO, ga, oP int32
	var bX, oQ, gb, oR, bY, bZ, oS, gc, oT, oU, oV, oW, dq, oX, oY, oZ int32
	var o0, o1, o2, bf, dr, ds, vI, vJ, dt, o3, o4, o5, o6, o7, o8, gd int32
	var b0, ap, o9, du, vK, dv, dw, pa, pb, pc, pd, pe, pf, k, bg, dx int32
	var dy, pg, ph, pi, dz, pj, pk, pl, dA, pm, pn, po, V, ge, vL, pp int32
	var pq, pr, gf, ps, b1, pt, gg, pu, b2, b3, pv, gh, pw, px, py, pz int32
	var dB, pA, pB, pC, pD, pE, pF, bh, dC, dD, vM, vN, dE, pG, pH, pI int32
	var pJ, pK, pL, b4, gi, gj, l, n, aI, aJ, aK, pM, pN, pO, pP, W int32
	var X, gk, Y, pQ, e, f, g, h, i, j, pR, u, v, r, w, x int32
	var y, z, A, dF, pS, pT, Z, aa, I, ab, ac, ad, ae, af, dG, pU int32
	var pV, pW, pX, pY, pZ, bi, b5, aL, b6, aq, ar, dH, p0, p1, p2, p3 int32
	var p4, p5, vO, p6, as, aM, dI, vP, p7, p8 int32
	var vQ, gl, p9 int64
	var vR, vS float64
	_, _, _, _, _, _, _, _ = sg, sv, tA, tD, tN, vr, vJ, vN
	q = 0
	qa = m.G0
	b = qa - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qb {
	case 0:
		goto cO
	case 1:
		goto cP
	case 2:
		goto cQ
	default:
		p7 = b
		p8 = q
	}
cR:
	m.G0 = p7 + 112
	return p8
x:
	vP = *(*int32)(unsafe.Add(a, uint32(dI)+108))
	p7 = dI
	p8 = vP
	goto cR
g:
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = -1
	Fn3450(m, as)
	a = m.M
	dI = aM
	goto x
o:
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	if dH == 0 {
		goto y
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < p0 {
		goto y
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = p1
	if p1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
y:
	if ar == 0 {
		goto z
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < p2 {
		goto z
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = p3
	if p3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if aq == 0 {
		goto A
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p4 {
		goto A
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p5
	if p5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	vO = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	if vO == 0 {
		as = bi
		aM = aL
		goto g
	}
	p6 = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, p6+39605, b6, p6+1025)
	a = m.M
	as = bi
	aM = aL
	goto g
j:
	dG = *(*int32)(unsafe.Add(a, uint32(I)+100))
	if dG == 0 {
		goto B
	}
	pU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pU {
		goto B
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pV
	if pV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if ab == 0 {
		goto C
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pW {
		goto C
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pX
	if pX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if ad == 0 {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pY {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pZ
	if pZ != 0 {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bi = Z
	b5 = aa
	aL = I
	b6 = ac
	aq = ae
	ar = af
	goto o
f:
	dF = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if dF == 0 {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pS {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = pT
	if pT != 0 {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	Z = u
	aa = v
	I = r
	ab = w
	ac = x
	ad = y
	ae = z
	af = A
	goto j
a:
	pR = 0
	u = e
	v = f
	r = g
	w = pR
	x = h
	y = i
	z = j
	A = pR
	goto f
d:
	pQ = 0
	e = l0
	f = l1
	g = b
	h = Y
	i = pQ
	j = pQ
	goto a
aW:
	Y = 336
	goto d
e:
	gk = 0
	Z = l0
	aa = l1
	I = b
	ab = gk
	ac = W
	ad = X
	ae = gk
	af = gk
	goto j
aX:
	u = l0
	v = l1
	r = b
	w = pM
	x = pN
	y = pO
	z = pP
	A = 0
	goto f
h:
	pM = aI
	pN = aJ
	pO = aK
	pP = 0
	goto aX
b:
	e = l0
	f = l1
	g = b
	h = l
	i = n
	j = 0
	goto a
D:
	e = l0
	f = l1
	g = b
	h = gi
	i = 0
	j = gj
	goto a
c:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy == dx {
		goto E
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pg {
		goto E
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ph
	if ph != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
E:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pi
	dz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dz == pi {
		goto F
	}
	pj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pj {
		goto F
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pk
	if pk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
F:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pl
	dA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dA == pl {
		goto G
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pm {
		goto G
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pn
	if pn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	po = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	V = *(*int32)(unsafe.Add(a, uint32(po)))
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(po))) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ge
	if V == ge {
		goto cS
	}
	vL = m.G5
	if V != vL {
		goto cT
	}
cS:
	pp = 0
	if V == pp {
		goto H
	}
	pq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pq {
		goto H
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pr
	if pr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	pu = 0
	b2 = pu
	b3 = pu
	pv = pp
cU:
	Fn3634(m, bg, b+84, b+88, b+92)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pw = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pw {
		goto aY
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = px
	if px != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aY:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	dB = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pv
	if dB == py {
		goto I
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pA {
		goto I
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pB
	if pB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
I:
	if b2 == 0 {
		goto J
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pC {
		goto J
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pD
	if pD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
J:
	if b3 == 0 {
		goto K
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < pE {
		goto K
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = pF
	if pF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dD == 0 {
		goto aZ
	}
	vM = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	if vM == bh {
		goto aZ
	}
	vN = m.Env.PyException_SetTraceback(m, dD, bh)
	a = m.M
aZ:
	dE = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = dD
	if dE == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pG {
		goto L
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pH
	if pH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
L:
	if dC == 0 {
		goto M
	}
	pI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < pI {
		goto M
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pJ
	if pJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pK {
		goto N
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pL
	if pL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	e = l0
	f = bg
	g = b
	h = k
	i = b4
	j = b4
	goto a
p:
	o9 = *(*int32)(unsafe.Add(a, uint32(b0)+92))
	du = *(*int32)(unsafe.Add(a, uint32(o9)))
	vK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(o9))) = vK
	dv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if du == 0 {
		goto O
	}
	pa = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pa {
		goto O
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pb
	if pb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
O:
	if dw == 0 {
		goto P
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pc {
		goto P
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pd
	if pd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
P:
	if dv == 0 {
		k = ap
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pe {
		k = ap
		goto c
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pf
	if pf != 0 {
		k = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	k = ap
	goto c
i:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	if H == dp {
		goto Q
	}
	oG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oG {
		goto Q
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oH
	if oH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if F == 0 {
		goto R
	}
	oI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oI {
		goto R
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oJ
	if oJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if G == 0 {
		goto S
	}
	oK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oK {
		goto S
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oL
	if oL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	oM = *(*int32)(unsafe.Add(a, uint32(be)+92))
	U = *(*int32)(unsafe.Add(a, uint32(oM)))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(oM))) = f9
	if U == f9 {
		goto cV
	}
	vH = m.G5
	if U != vH {
		goto cW
	}
cV:
	if U == 0 {
		goto T
	}
	oN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oN {
		goto T
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oO
	if oO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	oR = 0
	bY = oR
	bZ = oR
	oS = f9
cX:
	Fn3634(m, be, b+80, b+76, b+72)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oT {
		goto a0
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oU
	if oU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
a0:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oS
	if dq == oV {
		goto U
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oX {
		goto U
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oY
	if oY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	if bY == 0 {
		goto V
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oZ {
		goto V
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = o0
	if o0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
V:
	if bZ == 0 {
		goto W
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < o1 {
		goto W
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o2
	if o2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
W:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ds == 0 {
		goto a1
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if vI == bf {
		goto a1
	}
	vJ = m.Env.PyException_SetTraceback(m, ds, bf)
	a = m.M
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = ds
	if dt == 0 {
		goto X
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o3 {
		goto X
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o4
	if o4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
X:
	if dr == 0 {
		goto Y
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < o5 {
		goto Y
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = o6
	if o6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
Y:
	if bf == 0 {
		goto Z
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < o7 {
		goto Z
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = o8
	if o8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
Z:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	b0 = be
	ap = aH
	goto p
t:
	F = 0
	aH = dm
	G = dn
	H = do
	goto i
a2:
	eZ = kn
	bD = ko
	E = kp
	cz = kq
a3:
	switch eZ {
	case 0:
		goto cY
	default:
	}
	fG = cz << 2
	bN = cz
cZ:
	uF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uF <= bN {
		goto c0
	}
	uG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(uG+fG)))
	mG = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < mG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = mG + 1
c1:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fH
	if cZ == 0 {
		goto aa
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mH {
		goto aa
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mI
	if mI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mJ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = mJ + 1
c2:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mK
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	bO = m.Env.PyObject_VectorcallMethod(m, uI, b+48, int32(-2147483647), mK)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mL {
		goto a4
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mM
	if mM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	mN = 423
	fI = 0
	if bO == fI {
		dm = mN
		dn = fI
		do = E
		goto t
	}
	mO = Fn3655(m, l0, bO, b+108)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mP {
		goto a5
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mQ
	if mQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a5:
	if mO == 1 {
		goto c3
	}
	if mO != 0 {
		dm = mN
		dn = fI
		do = E
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mR {
		goto a6
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mS
	if mS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fG = fG + 4
	bN = bN + 1
	goto cZ
ab:
	h6 = b + 52
	al = ee
a7:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ch != 0 {
		goto c4
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	rE = m.G20
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if rD != rE {
		goto c5
	}
	if h7 <= al {
		goto a8
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(rF+al<<2)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if h8 < 1073741824 {
		ia = h8
		eh = ef
		goto a9
	}
	ei = ef
ba:
	eV = al + 1
	j4 = ei
c6:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j4
	if cv == 0 {
		goto ac
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j5 {
		goto ac
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j6
	if j6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ac:
	eW = 0
	tb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Q = Fn3627(m, tb, 1, eW)
	a = m.M
	if Q == eW {
		goto bb
	}
	j7 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[45])))
	eX = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[46])))
	td = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, tc, eX, td)
	a = m.M
	if bC == 0 {
		goto c7
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j8 {
		R = bC
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = j8 + 1
	R = bC
bc:
	th = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[47])))
	ti = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if ke == 0 {
		goto c8
	}
	tj = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, R, kd)
	a = m.M
	aC = tj
c9:
	if aC != 0 {
		goto da
	}
	cw = R
	cx = 0
	cy = Q
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	u = l0
	v = l1
	r = b
	w = 0
	x = cg
	y = cx
	z = cy
	A = eW
	goto f
cQ:
	rv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gl
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	rx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gl
	ry = *(*int32)(unsafe.Add(a, uint32(c)+112))
	rz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ry
	rA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	rB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rB
	if l2 == ed {
		goto db
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	kn = 1
	ko = rA
	kp = h5
	kq = rC
	goto a2
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ea
	eb = 0
	ay = m.Env.PySet_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	cg = 390
	if ay == eb {
		l = cg
		n = eb
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h0 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	rs = m.G20
	if h0 == rs {
		goto dc
	}
	rt = m.G21
	if h0 != rt {
		goto dd
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h2 {
		ee = h1
		ch = h1
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h2 + 1
	h3 = 0
	ee = h3
	ch = h3
	goto ab
de:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ea = rr
	goto ae
cP:
	if l2 != 0 {
		goto df
	}
	Y = 380
	goto d
cO:
	qc = m.G5
	if l2 == qc {
		goto dg
	}
	gm = 311
	dJ = 0
	if l2 == dJ {
		l = gm
		n = dJ
		goto b
	}
	qd = m.G1
	qe = m.G10
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	m.Env.PyErr_SetString(m, qf, qd+78268)
	a = m.M
	e = l0
	f = l1
	g = b
	h = gm
	i = dJ
	j = 0
	goto a
dg:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gn
	gp = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[45])))
	dK = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[48])))
	qh = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, qg, dK, qh)
	a = m.M
	if bj == gn {
		goto dh
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gq {
		J = bj
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gq + 1
	J = bj
bd:
	ql = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qm = m.G43
	if ql == qm {
		goto di
	}
	gx = b + 52
	bk = J
	gy = 0
	gz = -2147483648
dj:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gy
	qn = Fn3427(m, bk, gx, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qn
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 == gA {
		goto af
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gB {
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gC
	if gC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
af:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gE {
		goto be
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gF
	if gF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
be:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gG != 0 {
		goto dk
	}
	W = 336
	X = gD
	goto e
dh:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto dl
	}
	qi = m.G11
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_GivenExceptionMatches(m, gr, qj)
	a = m.M
	if qk == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gs = Fn3440(m, dK)
	a = m.M
	if gs == 0 {
		goto aW
	}
	J = gs
	goto bd
di:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	dL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gt {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gt + 1
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gu {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gu + 1
dn:
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	gx = b + 48
	bk = dL
	gy = b7
	gz = 1
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gG
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gH
	dM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < gI {
		gJ = dM
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = gI + 1
	qo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gJ = qo
do:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gJ
	aN = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	dN = 337
	if aN == 0 {
		l = dN
		n = gH
		goto b
	}
	gK = 0
	qp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gL = Fn3674(m, aN, qp)
	a = m.M
	if gL < gK {
		l = dN
		n = gK
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gM {
		goto bg
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gN
	if gN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bg:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if gL == dO {
		goto dp
	}
	dP = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	if dP == 0 {
		l = dN
		n = dO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = dP
	ca = qq
dq:
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		ag = b9
		goto ag
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		ag = b9
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	ag = b9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
	if bl == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qr
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto bh
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = gT
	if gT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qs = m.G5
	if at == qs {
		goto dr
	}
	qt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qu = m.G17
	if qt != qu {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		cb = at
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gU + 1
	cb = at
bi:
	if cb != 0 {
		goto dt
	}
	Y = 338
	goto d
dp:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gO {
		ag = dQ
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gO + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = gP
	ca = gP
	goto dq
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	gW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gW {
		goto bj
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gX
	if gX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gY
	dU = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if dU != 0 {
		goto du
	}
	W = 340
	X = gY
	goto e
dr:
	dS = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gV {
		cc = dS
		bm = dS
		goto ai
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = gV + 1
	cc = dT
	bm = dT
	goto ai
ds:
	qv = m.Env.PyObject_Str(m, at)
	a = m.M
	cb = qv
	goto bi
dt:
	qw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cc = cb
	bm = qw
	goto ai
du:
	dV = 0
	au = 340
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[49])))
	qz = m.G31
	qA = m.Env.PyDict_SetItem(m, dU, qy, qz)
	a = m.M
	if qA < dV {
		l = au
		n = dV
		goto b
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = au
		n = dV
		goto b
	}
	gZ = 0
	g0 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[50])))
	qC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[51])))
	qD = m.Env.PyDict_SetItem(m, d, qB, qC)
	a = m.M
	if qD < gZ {
		aI = d
		aJ = au
		aK = gZ
		goto h
	}
	g1 = 0
	g2 = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[52])))
	qF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[53])))
	qG = m.Env.PyDict_SetItem(m, d, qE, qF)
	a = m.M
	if qG < g1 {
		aI = d
		aJ = au
		aK = g1
		goto h
	}
	g3 = 0
	g4 = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[49])))
	qI = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[54])))
	qJ = m.Env.PyDict_SetItem(m, d, qH, qI)
	a = m.M
	if qJ < g3 {
		aI = d
		aJ = au
		aK = g3
		goto h
	}
	g5 = 0
	g6 = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[55])))
	qL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[56])))
	qM = m.Env.PyDict_SetItem(m, d, qK, qL)
	a = m.M
	if qM < g5 {
		aI = d
		aJ = au
		aK = g5
		goto h
	}
	dW = 0
	bn = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[57])))
	qO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	qP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[45])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	bo = Fn3426(m, bn+709176, dW, qN, c, qO, qP, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	if bo == dW {
		aI = d
		aJ = au
		aK = dW
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bo)+68)) = dX
	g7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < g7 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = g7 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = d
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g8 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g8 + 1
dw:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < g9 {
		goto bk
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ha
	if ha != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bk:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hc {
		goto bl
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hd
	if hd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[60])))
	he = Fn3422(m, qS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = he
	if he == 0 {
		bi = l0
		b5 = l1
		aL = b
		b6 = 380
		aq = hb
		ar = 0
		goto o
	}
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[61])))
	ah = Fn3422(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	bp = 384
	dZ = 0
	if ah == dZ {
		l = bp
		n = dZ
		goto b
	}
	qV = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[62])))
	qW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(qW)+72))
	if hg == 0 {
		goto dx
	}
	qX = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ah, hf)
	a = m.M
	av = qX
dy:
	if av == 0 {
		l = bp
		n = dZ
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hh {
		goto bm
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hi
	if hi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[63])))
	hj = Fn3675(m, av, q0)
	a = m.M
	if d0 <= hj {
		goto dz
	}
	hk = 0
	u = l0
	v = l1
	r = b
	w = hk
	x = bp
	y = d0
	z = hk
	A = av
	goto f
dx:
	qY = m.Env.PyObject_GetAttr(m, ah, hf)
	a = m.M
	av = qY
	goto dy
dz:
	hl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hl {
		goto bn
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hm
	if hm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bn:
	if hj == 0 {
		goto dA
	}
	d1 = 0
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[64])))
	ai = Fn3422(m, q2)
	a = m.M
	if ai == d1 {
		gi = bp
		gj = d1
		goto D
	}
	q3 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[47])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(q4)+72))
	if ho == 0 {
		goto dB
	}
	q5 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ai, hn)
	a = m.M
	aO = q5
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	if aO != 0 {
		goto dD
	}
	hp = 0
	u = l0
	v = l1
	r = b
	w = hp
	x = bp
	y = hp
	z = d1
	A = ai
	goto f
q:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[64])))
	aj = Fn3422(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	aP = 0
	bq = 385
	if aj == aP {
		aI = aP
		aJ = bq
		aK = o
		goto h
	}
	rc = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[65])))
	rd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if hu == 0 {
		goto dE
	}
	re = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, aj, ht)
	a = m.M
	K = re
dF:
	if K == 0 {
		aI = aP
		aJ = bq
		aK = o
		goto h
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hv {
		goto bo
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bo:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[64])))
	ak = Fn3422(m, rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ak != 0 {
		goto dG
	}
	u = l0
	v = l1
	r = b
	w = aP
	x = bq
	y = o
	z = 0
	A = K
	goto f
dA:
	q7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[66])))
	hs = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hs {
		o = d2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hs + 1
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[66])))
	o = q9
	goto q
dB:
	q6 = m.Env.PyObject_GetAttr(m, ai, hn)
	a = m.M
	aO = q6
	goto dC
dD:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hq {
		o = aO
		goto q
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr
	if hr != 0 {
		o = aO
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	o = aO
	goto q
dE:
	rf = m.Env.PyObject_GetAttr(m, aj, ht)
	a = m.M
	K = rf
	goto dF
dG:
	ri = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[67])))
	rj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if hy == 0 {
		goto dH
	}
	rk = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, ak, hx)
	a = m.M
	aw = rk
dI:
	if aw != 0 {
		goto dJ
	}
	u = l0
	v = l1
	r = b
	w = aP
	x = bq
	y = o
	z = 0
	A = K
	goto f
dH:
	rl = m.Env.PyObject_GetAttr(m, ak, hx)
	a = m.M
	aw = rl
	goto dI
dJ:
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto bp
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bp:
	aQ = Fn3676(m, K, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	if aQ == 0 {
		u = l0
		v = l1
		r = b
		w = aP
		x = bq
		y = o
		z = aw
		A = K
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hB {
		goto bq
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	if hC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto br
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G43
	if rm == rn {
		goto dK
	}
	aR = 0
	cd = b + 48 | 4
	ce = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	vQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = vQ
	ro = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ro
	rp = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[68])))
	if ax == 0 {
		hT = aR
		hU = o
		goto dL
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hJ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ + 1
dM:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hK = m.Env.PyObject_Vectorcall(m, rq, cd, ce, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	Fn3393(m, aR)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto bs
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hN {
		goto bt
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hO
	if hO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hP {
		goto bu
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hQ
	if hQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hR {
		goto bv
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hS
	if hS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bv:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	if hK != 0 {
		goto dN
	}
	hT = d9
	hU = d9
dL:
	pM = hT
	pN = 380
	pO = hU
	pP = 0
	goto aX
dK:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hF {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hF + 1
dO:
	hG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hG {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hG + 1
dP:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	d6 = 3
	d7 = b + 48
	hH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hH {
		aR = br
		cd = d7
		ce = d6
		goto aj
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = hI
	if hI != 0 {
		aR = br
		cd = d7
		ce = d6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	aR = br
	cd = d7
	ce = d6
	goto aj
dN:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hV = Fn3655(m, l0, cf, b+108)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hW {
		goto bw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hX
	if hX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bw:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hY
	if hV == 1 {
		goto dQ
	}
	if hV == 0 {
		goto de
	}
	e = l0
	f = l1
	g = b
	h = 380
	i = hY
	j = 0
	goto a
dQ:
	Fn3460(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dI = b
	goto x
df:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hZ {
		ea = l2
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hZ + 1
	ea = l2
	goto ae
dd:
	ec = m.Env.PyObject_GetIter(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	if ec == 0 {
		W = 390
		X = 0
		goto e
	}
	ru = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ru)+112))
	if h4 != 0 {
		ee = -1
		ch = h4
		goto ab
	}
	Y = 390
	goto d
db:
	dm = 423
	dn = ed
	do = h5
	goto t
dR:
	eY = 0
	cw = eY
	cx = eY
	cy = eY
	goto ad
ak:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	id = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < id {
		goto bx
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ie
	if ie != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bx:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ig
	ih = m.Env.PySequence_List(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ih
	if ih != 0 {
		goto dS
	}
	W = 390
	X = ig
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto ak
c4:
	ib = m.T0[ch].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	if ib != 0 {
		eV = al
		j4 = ib
		goto c6
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == ej {
		goto ak
	}
	rG = m.G22
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = Fn3473(m, ic, rH)
	a = m.M
	if rI == 0 {
		l = cg
		n = ej
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
a9:
	*(*int32)(unsafe.Add(a, uint32(eh))) = ia + 1
	ei = eh
	goto ba
c5:
	if h7 <= al {
		goto a8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bt+al<<2+16)))
	h9 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < h9 {
		ei = eg
		goto ba
	}
	ia = h9
	eh = eg
	goto a9
dS:
	ii = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ij
	if ij != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rK = m.Env.PyList_Sort(m, rJ)
	a = m.M
	if !(el <= rK) {
		e = l0
		f = l1
		g = b
		h = 390
		i = el
		j = 0
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rL
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	rM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rN = m.G5
	if rM != rN {
		goto u
	}
	ik = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[45])))
	en = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[51])))
	rP = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, rO, en, rP)
	a = m.M
	if bu == 0 {
		goto dT
	}
	il = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < il {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = il + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	ci = bu
dV:
	rT = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[69])))
	rU = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if ip == 0 {
		goto dW
	}
	rV = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ci, io)
	a = m.M
	az = rV
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	iq = 395
	if az == 0 {
		gi = iq
		gj = em
		goto D
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ir = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ir {
		goto bz
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = is
	if is != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bz:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	rX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	it = Fn3656(m, rX, az)
	a = m.M
	if it < eq {
		l = iq
		n = eq
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iu {
		goto bA
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iv
	if iv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bA:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iw
	if it == iw {
		goto u
	}
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ix
	iy = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[45])))
	er = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[64])))
	rZ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, rY, er, rZ)
	a = m.M
	if bv == ix {
		goto dY
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iz {
		L = bv
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iz + 1
	L = bv
bB:
	r3 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[70])))
	r4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(r4)+72))
	if iD == 0 {
		goto dZ
	}
	r5 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, L, iC)
	a = m.M
	N = r5
d0:
	es = 396
	if N == 0 {
		l = es
		n = L
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iE {
		goto bC
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iF
	if iF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bC:
	r7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r8 = m.G43
	if r7 == r8 {
		goto d1
	}
	cj = -2147483648
	aA = N
	ck = h6
al:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iK
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r9
	sa = Fn3427(m, aA, ck, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sa
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cl == iK {
		goto am
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iL {
		goto am
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iM
	if iM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iN {
		goto bD
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iO
	if iO != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bD:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		Y = es
		goto d
	}
	sb = m.G31
	if O == sb {
		goto bE
	}
	sc = m.G30
	if O == sc {
		goto bE
	}
	sd = m.G5
	if O != sd {
		goto d2
	}
bE:
	se = m.G31
	iR = base.B2i32(O == se)
d3:
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto bF
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iT
	if iT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bF:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iU
	if iR == iU {
		goto u
	}
	iV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[71])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[72])))
	if iW < 1 {
		goto bG
	}
	sf = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if sf != 20 {
		goto bG
	}
	iX = m.G1
	iY = iW + -1
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[72]))) = iY
	aS = *(*int32)(unsafe.Add(a, uint32(iX+926020+iY<<2)+2204))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 0
	p9 = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = p9
	*(*int64)(unsafe.Add(a, uint32(aS))) = p9
	sg = m.Env.PyObject_Init(m, aS, cm)
	a = m.M
	m.Env.PyObject_GC_Track(m, aS)
	a = m.M
	aB = aS
d4:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ew
	i3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < i3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = i3 + 1
d5:
	si = m.G2
	bx = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[73])))
	sk = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[74])))
	sl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[75])))
	sm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[76])))
	sn = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[58])))
	B = Fn3643(m, sj, si+2104, sk, aB, sl, sm, sn)
	a = m.M
	if B == 0 {
		by = aB
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i4 {
		goto bH
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i5
	if i5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	so = int32(*(*uint8)(unsafe.Add(a, uint32(B)+60)))
	sp = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+60)) = uint8(sp)
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	if so == ex {
		goto d6
	}
	i6 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[77])))
	sr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ss = m.G25
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	if sr == sq {
		goto d7
	}
	i7 = 61832
d8:
	m.Env.PyErr_SetString(m, st, i6+i7)
	a = m.M
	e = l0
	f = l1
	g = b
	h = 397
	i = ex
	j = 0
	goto a
bI:
	Y = 396
	goto d
bJ:
	Y = 400
	goto d
bK:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jA {
		goto bL
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = jB
	if jB != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jC {
		goto bM
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jD
	if jD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eJ
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jE {
		jF = eJ
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jE + 1
	sY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jF = sY
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	jG = 0
	eL = m.Env.PyObject_VectorcallMethod(m, s0, b+48, int32(-2147483646), jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eL
	jH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jH {
		goto bN
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jI
	if jI != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bN:
	if eL != 0 {
		goto ea
	}
	e = l0
	f = l1
	g = b
	h = 402
	i = jG
	j = 0
	goto a
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ez
	jz = 0
	kn = jz
	ko = jz
	kp = q
	kq = q
	goto a2
ec:
	jk = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[45])))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[51])))
	sB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, sA, eA, sB)
	a = m.M
	if bz == 0 {
		goto ed
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jl {
		P = bz
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jl + 1
	P = bz
bO:
	sF = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[79])))
	sG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if jp == 0 {
		goto ee
	}
	sH = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, P, jo)
	a = m.M
	co = sH
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = 400
	if co == 0 {
		gi = cp
		gj = P
		goto D
	}
	jq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jq {
		goto bP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jr
	if jr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bP:
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bA == 0 {
		Y = cp
		goto d
	}
	sJ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[80])))
	js = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < js {
		jt = eB
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = js + 1
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[80])))
	jt = sL
eg:
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = jt
	eC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ju = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ju {
		jv = eC
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = ju + 1
	sM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jv = sM
eh:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = jv
	cq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	if cq != 0 {
		goto ei
	}
	eD = 0
	Z = l0
	aa = l1
	I = b
	ab = eD
	ac = 399
	ad = eD
	ae = bA
	af = eD
	goto j
u:
	ez = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	if ez != 0 {
		goto eb
	}
	e = l0
	f = l1
	g = b
	h = 405
	i = 0
	j = em
	goto a
dT:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto bQ
	}
	rQ = m.G11
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_GivenExceptionMatches(m, im, rR)
	a = m.M
	if rS != 0 {
		goto ej
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = in
	W = 395
	X = in
	goto e
bQ:
	eo = Fn3440(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eo
	if eo != 0 {
		ci = eo
		goto dV
	}
	W = 395
	X = 0
	goto e
ej:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
dW:
	rW = m.Env.PyObject_GetAttr(m, ci, io)
	a = m.M
	az = rW
	goto dX
dY:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto ek
	}
	r0 = m.G11
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = m.Env.PyErr_GivenExceptionMatches(m, iA, r1)
	a = m.M
	if r2 == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	iB = Fn3440(m, er)
	a = m.M
	if iB == 0 {
		goto bI
	}
	L = iB
	goto bB
dZ:
	r6 = m.Env.PyObject_GetAttr(m, L, iC)
	a = m.M
	N = r6
	goto d0
d1:
	et = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	bw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iG {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iG + 1
el:
	iH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iH {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iH + 1
em:
	eu = 1
	ev = b + 48
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iI {
		cj = eu
		aA = bw
		ck = ev
		goto al
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iJ
	if iJ != 0 {
		cj = eu
		aA = bw
		ck = ev
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cj = eu
	aA = bw
	ck = ev
	goto al
d2:
	iP = 0
	iQ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if iQ < iP {
		l = es
		n = iP
		goto b
	}
	iR = iQ
	goto d3
d6:
	cn = 0
	su = m.G5
	sv = Fn3458(m, B, su, b+48, cn)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(B)+60)) = uint8(cn)
	jc = 397
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == cn {
		l = jc
		n = cn
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jd {
		goto bR
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = je
	if je != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	sw = m.G31
	if C == sw {
		goto bS
	}
	sx = m.G30
	if C == sx {
		goto bS
	}
	sy = m.G5
	if C != sy {
		goto en
	}
bS:
	sz = m.G31
	jh = base.B2i32(C == sz)
eo:
	ji = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ji {
		goto bT
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jj
	if jj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	if jh != 0 {
		goto ec
	}
	goto u
an:
	i8 = 397
	i9 = m.G1
	Fn3437(m, i9+32734, i8, i9+1025)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ja {
		goto bU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jb
	if jb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bU:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	e = l0
	f = l1
	g = b
	h = i8
	i = ey
	j = ey
	goto a
bG:
	sh = *(*int32)(unsafe.Add(a, uint32(cm)+152))
	iZ = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, cm, 0)
	a = m.M
	if iZ != 0 {
		aB = iZ
		goto d4
	}
	i0 = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < i1 {
		by = i0
		goto an
	}
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1 + 1
	by = i2
	goto an
d7:
	i7 = 61860
	goto d8
en:
	jf = 0
	jg = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if jf <= jg {
		jh = jg
		goto eo
	}
	e = l0
	f = l1
	g = b
	h = jc
	i = jf
	j = C
	goto a
ed:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto ep
	}
	sC = m.G11
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, jm, sD)
	a = m.M
	if sE == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	jn = Fn3440(m, eA)
	a = m.M
	if jn == 0 {
		goto bJ
	}
	P = jn
	goto bO
ee:
	sI = m.Env.PyObject_GetAttr(m, P, jo)
	a = m.M
	co = sI
	goto ef
ei:
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = co
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == eE {
		l = cp
		n = eE
		goto b
	}
	eF = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[49])))
	sP = m.G30
	sQ = m.Env.PyDict_SetItem(m, D, sO, sP)
	a = m.M
	if sQ < eF {
		e = l0
		f = l1
		g = b
		h = cp
		i = eF
		j = D
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(sR)+64))
	if jx == 0 {
		goto eq
	}
	sS = m.G1
	sT = m.Env.Py_EnterRecursiveCall(m, sS+19374)
	a = m.M
	if sT != 0 {
		goto ao
	}
	eH = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, eG, jw, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	eJ = eH
	goto bK
eq:
	eI = m.Env.PyObject_Call(m, eG, jw, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	if eI != 0 {
		eJ = eI
		goto bK
	}
	e = l0
	f = l1
	g = b
	h = 399
	i = eF
	j = D
	goto a
ao:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jy
	e = l0
	f = l1
	g = b
	h = 399
	i = jy
	j = D
	goto a
er:
	sU = m.Env.PyErr_Occurred(m)
	a = m.M
	if sU != 0 {
		goto ao
	}
	sV = m.G1
	sW = m.G12
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	m.Env.PyErr_SetString(m, sX, sV+55649)
	a = m.M
	goto ao
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eL
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jJ
	jK = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[45])))
	eM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[81])))
	s2 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, s1, eM, s2)
	a = m.M
	if cr == jJ {
		goto es
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jL {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jL + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
eu:
	aU = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aU != 0 {
		goto ev
	}
	Y = 403
	goto d
es:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto bV
	}
	s3 = m.G11
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_GivenExceptionMatches(m, jM, s4)
	a = m.M
	if s5 != 0 {
		goto ew
	}
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jN
	W = 403
	X = jN
	goto e
bV:
	jO = Fn3440(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jO
	if jO != 0 {
		goto eu
	}
	W = 403
	X = 0
	goto e
ew:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
ev:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jP = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < jP {
		jQ = eN
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = jP + 1
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jQ = s6
ex:
	s7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(s7))) = jQ
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s8 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	s9 = m.G43
	if s8 == s9 {
		goto ey
	}
	am = 0
	cs = -2147483647
	ct = h6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	ta = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = Fn3427(m, ta, ct, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if am == 0 {
		goto aq
	}
	jV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jV {
		goto aq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jW
	if jW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	jX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jX {
		goto bW
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jY
	if jY != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bW:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jZ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jZ {
		goto bX
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = j0
	if j0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bX:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j1
	if eT != 0 {
		goto ez
	}
	W = 403
	X = j1
	goto e
ey:
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jR {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jR + 1
eA:
	jS = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jS {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jS + 1
eB:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eP
	eR = 2
	eS = b + 48
	jT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jT {
		am = bB
		cs = eR
		ct = eS
		goto ap
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jU
	if jU != 0 {
		am = bB
		cs = eR
		ct = eS
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	am = bB
	cs = eR
	ct = eS
	goto ap
ez:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eT
	if cu == 0 {
		as = l0
		aM = b
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j2 {
		as = l0
		aM = b
		goto g
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = j3
	if j3 != 0 {
		as = l0
		aM = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	as = l0
	aM = b
	goto g
bb:
	goto dR
c7:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto bY
	}
	te = m.G11
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, j9, tf)
	a = m.M
	if tg != 0 {
		goto eC
	}
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ka
	e = l0
	f = l1
	g = b
	h = cg
	i = ka
	j = Q
	goto a
bY:
	kb = Fn3440(m, eX)
	a = m.M
	if kb != 0 {
		R = kb
		goto bc
	}
	kc = 0
	cw = kc
	cx = kc
	cy = Q
	goto ad
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
c8:
	tk = m.Env.PyObject_GetAttr(m, R, kd)
	a = m.M
	aC = tk
	goto c9
da:
	kf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kf {
		goto bZ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kg
	if kg != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bZ:
	kh = 0
	ki = Fn3656(m, Q, aC)
	a = m.M
	if ki < kh {
		cw = kh
		cx = aC
		cy = Q
		goto ad
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kj {
		goto b0
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kk
	if kk != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b0:
	kl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kl {
		goto b1
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = km
	if km != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b1:
	if ki == 0 {
		al = eV
		goto a7
	}
	tl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	tm = m.Env.PySet_Add(m, ay, tl)
	a = m.M
	if tm == 0 {
		al = eV
		goto a7
	}
	goto bb
b2:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dk == 0 {
		goto ar
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oo {
		goto ar
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = op
	if op != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ar:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oq
	if bW == oq {
		goto as
	}
	or = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < or {
		goto as
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = os
	if os != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
as:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dl == 0 {
		goto at
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ot {
		goto at
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ou
	if ou != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
at:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vw = m.G70
	if ow == ov {
		b0 = l1
		ap = bd
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ow)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(vw)))
	if aG == ao {
		goto au
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(vx)+84))
	if ox&67108864 == 0 {
		goto eD
	}
	vy = Fn3633(m, aG, ao)
	a = m.M
	f6 = vy
b3:
	if f6 == 0 {
		b0 = l1
		ap = bd
		goto p
	}
au:
	oC = m.G1
	Fn3437(m, oC+39530, bd, oC+1025)
	a = m.M
	Fn3634(m, l1, b+100, b+104, b+96)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oD = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < oD {
		oE = f7
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = oD + 1
	vG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oE = vG
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oE
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	oF = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oF {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = oF + 1
eF:
	eZ = 1
	E = f8
	cz = 0
	goto a3
k:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dj == 0 {
		goto av
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oj {
		goto av
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ok
	if ok != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
av:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ol
	if T == ol {
		goto aw
	}
	om = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < om {
		goto aw
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = on
	if on != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	bd = bc
	bW = bb
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oi
	bb = of
	T = og
	bc = oh
	goto k
b5:
	of = oc
	og = od
	oh = oe
	oi = 0
	goto b4
l:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ob
	bb = a9
	T = ob
	bc = ba
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f2
	bd = f1
	bW = 0
	goto b2
b6:
	f1 = oa
	f2 = 0
	goto ax
b7:
	vs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vt = m.G43
	if vs == vt {
		goto eG
	}
	df = -2147483647
	dg = b + 52
	aF = an
ay:
	vu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vv
	fZ = Fn3427(m, aF, dg, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fZ
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dh == 0 {
		goto az
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < n2 {
		goto az
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = n3
	if n3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < n4 {
		goto b8
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = n5
	if n5 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if fZ != 0 {
		goto eH
	}
	k = 439
	goto c
cY:
	if 9 < bD {
		goto eI
	}
	e0 = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if e0 != 0 {
		goto eJ
	}
	k = 407
	goto c
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fy = 442
	ur = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mm = *(*int32)(unsafe.Add(a, uint32(ur)+8))
	if mm == -1 {
		k = fy
		goto c
	}
	cV = Fn3678(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	if cV == 0 {
		k = fy
		goto c
	}
	mn = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = us
	ut = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	uu = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	mo = 0
	bI = Fn3679(m, b+48, 3, uu+50, mo)
	a = m.M
	if bI == mo {
		k = fy
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mp = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < mp {
		goto b9
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = mq
	if mq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
b9:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	uv = m.G67
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	a2 = Fn3427(m, uw, b+40, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn3393(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	mr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mr {
		goto ca
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ms
	if ms != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ca:
	if a2 == 0 {
		goto aA
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[84])))
	bJ = Fn3422(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	mt = 443
	if bJ == fA {
		k = mt
		goto c
	}
	uz = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	uA = m.G43
	if uz != uA {
		bL = fA
		cX = b + 40
		cY = -2147483646
		goto aB
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mu {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = mu + 1
eK:
	mv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mv {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mv + 1
eL:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fB
	fD = 3
	fE = b + 36
	mw = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mw {
		bL = bK
		cX = fE
		cY = fD
		goto aB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = mx
	if mx != 0 {
		bL = bK
		cX = fE
		cY = fD
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	bL = bK
	cX = fE
	cY = fD
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	uB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uB
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bM = Fn3427(m, uE, cX, cY)
	a = m.M
	Fn3393(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	my = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < my {
		goto cb
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mz
	if mz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
cb:
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mA
	if bM == mA {
		k = mt
		goto c
	}
	mB = 0
	Fn3472(m, a2, mB, mB, bM)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mC {
		goto cc
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mD
	if mD != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mE {
		goto aA
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mF
	if mF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aA:
	k = 441
	goto c
eJ:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e0
	if cA == 0 {
		goto aC
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kr {
		goto aC
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ks
	if ks != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aC:
	e1 = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e1 == 0 {
		k = 408
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e1
	if cB == 0 {
		goto aD
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kt {
		goto aD
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ku
	if ku != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kv = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kv {
		kw = e2
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = kv + 1
	tn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kw = tn
eM:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kw
	if cC == 0 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kx {
		goto aE
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ky
	if ky != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aE:
	to = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e3 = to
eN:
	aD = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aD == 0 {
		goto eO
	}
	tp = m.G5
	if aD != tp {
		goto eP
	}
eO:
	kz = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if kz != 0 {
		e3 = kz
		goto eN
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	kC = e4
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kC
	aV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		kE = e6
		goto eR
	}
	kD = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kD
	kE = kD
eR:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	tr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if tr < 1 {
		ft = aV
		fu = kE
		l8 = kF
		goto cd
	}
	kG = 0
	kH = aV
	e7 = kF
	e8 = kG
	kI = kG
eS:
	ts = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(ts+e8)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kJ + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	s = m.Env.PyObject_GetIter(m, cD)
	a = m.M
	if s == 0 {
		goto eU
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kK {
		goto ce
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = kL
	if kL != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ce:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kM
	tt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+112))
	cE = m.T0[tu].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cE == kM {
		goto eV
	}
	aW = m.Env.PySequence_List(m, s)
	a = m.M
	if aW != 0 {
		goto eW
	}
	oc = cE
	od = s
	oe = 411
	goto b5
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	kA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kA {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kA + 1
eX:
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	kB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kB {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = kB + 1
eY:
	tq = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	kC = tq
	goto eQ
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l8
	if 1073741823 < fu {
		goto cf
	}
	l9 = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = l9
	if l9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cf:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS == ma {
		goto aF
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mb {
		goto aF
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mc
	if mc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aF:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = md
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == md {
		goto aG
	}
	me = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < me {
		goto aG
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mf
	if mf != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aG:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mg
	cU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cU == mg {
		goto aH
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mh {
		goto aH
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mi
	if mi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fv
	mj = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[45])))
	fw = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[81])))
	un = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, um, fw, un)
	a = m.M
	if bH == fv {
		goto eZ
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mk {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = mk + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	an = bH
	goto b7
e1:
	ul = *(*int32)(unsafe.Add(a, uint32(cR)))
	ft = cR
	fu = ul
	l8 = 0
	goto cd
cg:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lx = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lx {
		goto ch
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = ly
	if ly != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ch:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lw
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lz
	if cN == lz {
		goto aI
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lA {
		goto aI
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lB
	if lB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aI:
	t4 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lC = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[66])))
	if bF == lC {
		goto e2
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	t5 = m.G36
	if lD != t5 {
		goto e3
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	fo = t6 & 1
ci:
	if fo == 0 {
		goto aJ
	}
e2:
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lG = m.Env.PyObject_Size(m, t9)
	a = m.M
	if lG != -1 {
		goto e4
	}
	a9 = 0
	ba = 417
	goto l
e5:
	lu = 0
	lv = m.Env.PyObject_Call(m, fm, cK, lu)
	a = m.M
	if lv != 0 {
		lw = lv
		goto cg
	}
	a9 = lu
	ba = 413
	goto l
v:
	bb = cL
	T = 0
	bc = cM
	goto k
eW:
	kW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kW {
		goto cj
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kX
	if kX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cj:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 0 < bE {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE + 1
	kY = m.G1
	if bE != 0 {
		goto e7
	}
	kZ = 123923
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kY + kZ
	tB = m.G25
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_Format(m, tC, kY+59554, b+16)
	a = m.M
	bb = cE
	T = 0
	bc = 411
	goto k
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	cL = 0
	cM = 411
	goto v
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	kN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kN {
		goto ck
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kO
	if kO != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ck:
	fa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	if kP == 0 {
		goto r
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	if kQ == 0 {
		goto r
	}
	fb = 0
	tv = m.G22
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = Fn3473(m, kQ, tw)
	a = m.M
	if tx == fb {
		bb = fb
		T = fb
		bc = 411
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(fa)+88)) = kR
	if cF == kR {
		goto r
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kS {
		goto r
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kT
	if kT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
r:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = kU
	kV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kV + 30434
	ty = m.G25
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = m.Env.PyErr_Format(m, tz, kV+59554, b)
	a = m.M
	cL = kU
	cM = 411
	goto v
e6:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bE + -1
	tE = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(tE+bE<<2+-4)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cE
	if cG == 0 {
		goto aK
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k0 {
		goto aK
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1
	if k1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aK:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	k2 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < k2 {
		goto cl
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = k3
	if k3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
cl:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = tF
	if cH == 0 {
		goto aL
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k4 {
		goto aL
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k5
	if k5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aL:
	cI = 412
	aX = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fd = Fn3627(m, tG, aX, aX)
	a = m.M
	if fd == aX {
		a9 = aX
		ba = cI
		goto l
	}
	cJ = m.Env.PyList_New(m, int32(2))
	a = m.M
	if cJ == 0 {
		oc = aX
		od = fd
		oe = cI
		goto b5
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(k6))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k7 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < k7 {
		k8 = fe
		k9 = k6
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = k7 + 1
	tH = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k8 = tI
	k9 = tH
e9:
	*(*int32)(unsafe.Add(a, uint32(k9)+4)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	la = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+56))
	if lc == 0 {
		goto fa
	}
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	if ld != 0 {
		goto fb
	}
fa:
	tJ = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = tJ
	tK = m.G1
	tL = m.G10
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, tK+81690, b+32)
	a = m.M
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = le
	cL = le
	cM = 412
	goto v
e7:
	kZ = 30434
	goto e8
fb:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[86])))
	aY = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, la, tP)
	a = m.M
	if aY == 0 {
		a9 = aX
		ba = cI
		goto l
	}
	lf = 0
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tR = m.Env.PyList_Extend(m, tQ, aY)
	a = m.M
	if !(lf <= tR) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
		bb = lf
		T = 0
		bc = cI
		goto k
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lg {
		goto cm
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh
	if lh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cm:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ff = m.Env.PyList_AsTuple(m, tS)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	li = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff
	if ff == 0 {
		oa = 412
		goto b6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ff
	lk = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lk {
		goto co
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ll
	if ll != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
co:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lm
	fi = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fi
	if fi == 0 {
		f1 = 413
		f2 = lm
		goto ax
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ln = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ln {
		fk = fi
		lo = fj
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = ln + 1
	tT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fk = tU
	lo = tT
fc:
	*(*int32)(unsafe.Add(a, uint32(fk)+16)) = lo
	fl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lp = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lp {
		cK = fk
		lq = fl
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lp + 1
	tV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = tW
	lq = tV
fd:
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = lq
	fm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	tX = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(tX)+64))
	if lr == 0 {
		goto e5
	}
	tY = m.G1
	tZ = m.Env.Py_EnterRecursiveCall(m, tY+19374)
	a = m.M
	if tZ != 0 {
		goto cp
	}
	ls = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, fm, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ls != 0 {
		lw = ls
		goto cg
	}
	t0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t0 != 0 {
		goto cp
	}
	t1 = m.G1
	t2 = m.G12
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	m.Env.PyErr_SetString(m, t3, t1+55649)
	a = m.M
cp:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lt
	cL = lt
	cM = 413
	goto v
aJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lT {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = lT + 1
fe:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ue
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	lU = m.Env.PyObject_VectorcallMethod(m, ug, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lV {
		a1 = lU
		goto ff
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lW
	if lW != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
fg:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a1 = uh
ff:
	lX = 420
	fr = 0
	if a1 == fr {
		a9 = fr
		ba = lX
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lY = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if lY <= cQ {
		goto cq
	}
	if cQ <= lY>>1 {
		goto cq
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lZ {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = lZ + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cQ + 1
	ui = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(ui+cQ<<2))) = a1
fi:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l4 {
		goto cr
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = l5
	if l5 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cr:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l6
	l7 = kI + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uk = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if l7 < uk {
		kH = cR
		e7 = l6
		e8 = e8 + 4
		kI = l7
		goto eS
	}
	goto e1
e3:
	t7 = m.G35
	if lD == t7 {
		vR = *(*float64)(unsafe.Add(a, uint32(bF)+8))
		fo = base.F64_eq(vR, float64(0))
		goto ci
	}
	lE = 0
	t8 = m.Env.PyObject_RichCompare(m, bF, lC, int32(2))
	a = m.M
	lF = Fn3423(m, t8)
	a = m.M
	if lE <= lF {
		fo = lF
		goto ci
	}
	a9 = lE
	ba = 417
	goto l
e4:
	if lG < 2 {
		goto aJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	lH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lH {
		lI = cO
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = lH + 1
	ua = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lI = ua
fj:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lI
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[87])))
	aZ = m.Env.PyObject_VectorcallMethod(m, uc, b+48, int32(-2147483647), fp)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cP == fp {
		goto aM
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lJ {
		goto aM
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lK
	if lK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aM:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lL
	lM = 418
	if aZ == lL {
		oa = lM
		goto b6
	}
	lN = 0
	lO = Fn3627(m, aZ, 1, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lO
	if lO == lN {
		f1 = lM
		f2 = aZ
		goto ax
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lP {
		goto cs
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lQ
	if lQ != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ud
	lR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lR {
		goto ct
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lS
	if lS != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aJ
cq:
	l3 = 0
	uj = m.Env.PyList_Append(m, bG, a1)
	a = m.M
	if uj == -1 {
		of = fr
		og = l3
		oh = lX
		oi = l3
		goto b4
	}
	goto fi
eZ:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto cu
	}
	uo = m.G11
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.Env.PyErr_GivenExceptionMatches(m, ml, up)
	a = m.M
	if uq != 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k = 439
	goto c
cu:
	fx = Fn3440(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx
	if fx != 0 {
		an = fx
		goto b7
	}
	k = 439
	goto c
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
c0:
	mT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mT {
		goto cv
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mU
	if mU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	uP = m.G67
	fK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(uP)))
	if c0 == c1 {
		goto aN
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c0)+172))
	if fL != 0 {
		goto fl
	}
	fM = c0
fm:
	if fM == 0 {
		goto fn
	}
	mV = *(*int32)(unsafe.Add(a, uint32(fM)+128))
	if mV != c1 {
		fM = mV
		goto fm
	}
aN:
	uS = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[88])))
	m0 = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if m0 == 0 {
		goto fo
	}
	uT = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, fK, mZ)
	a = m.M
	t = uT
fp:
	bP = 429
	c2 = 0
	if t != 0 {
		goto fq
	}
	m1 = 0
	F = c2
	aH = bP
	G = m1
	H = m1
	goto i
c3:
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = uK
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = E
	uL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bN + 1
	dI = b
	goto x
fr:
	eZ = 0
	bD = bD + 1
	E = t
	cz = bN
	goto a3
m:
	dm = a6
	dn = a7
	do = 0
	goto t
n:
	nR = m.Env.PyThreadState_Get(m)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	db = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dc == 0 {
		goto cw
	}
	vq = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	if vq == a5 {
		goto cw
	}
	vr = m.Env.PyException_SetTraceback(m, dc, a5)
	a = m.M
cw:
	dd = *(*int32)(unsafe.Add(a, uint32(nR)+88))
	*(*int32)(unsafe.Add(a, uint32(nR)+88)) = dc
	if dd == 0 {
		goto aO
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nS {
		goto aO
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nT
	if nT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aO:
	if db == 0 {
		goto aP
	}
	nU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nU {
		goto aP
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nV
	if nV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aP:
	if a5 == 0 {
		goto aQ
	}
	nW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nW {
		goto aQ
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nX
	if nX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aQ:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	a6 = 437
	a7 = de
	goto m
fn:
	uR = m.G14
	if c1 != uR {
		goto n
	}
	goto aN
fl:
	mW = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if mW < 1 {
		goto n
	}
	fN = fL + 16
	mX = mW
fs:
	uQ = *(*int32)(unsafe.Add(a, uint32(fN)))
	if uQ == c1 {
		goto aN
	}
	mY = mX + -1
	if mY == 0 {
		goto n
	}
	fN = fN + 4
	mX = mY
	goto fs
fo:
	uU = m.Env.PyObject_GetAttr(m, fK, mZ)
	a = m.M
	t = uU
	goto fp
fq:
	m2 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[45])))
	fO = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[88])))
	uW = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, uV, fO, uW)
	a = m.M
	if bQ == 0 {
		goto ft
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < m3 {
		S = bQ
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m3 + 1
	S = bQ
cx:
	u0 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[89])))
	u1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(u1)+72))
	if m7 == 0 {
		goto fu
	}
	u2 = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, S, m6)
	a = m.M
	aE = u2
fv:
	if aE == 0 {
		F = c2
		aH = bP
		G = S
		H = t
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < m8 {
		goto cy
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m9
	if m9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cy:
	na = 0
	nb = Fn3656(m, t, aE)
	a = m.M
	if na <= nb {
		goto fw
	}
	F = aE
	aH = bP
	G = na
	H = t
	goto i
fu:
	u3 = m.Env.PyObject_GetAttr(m, S, m6)
	a = m.M
	aE = u3
	goto fv
fx:
	F = c2
	aH = bP
	G = 0
	H = t
	goto i
ft:
	m4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m4 == 0 {
		goto cz
	}
	uX = m.G11
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_GivenExceptionMatches(m, m4, uY)
	a = m.M
	if uZ != 0 {
		goto fy
	}
	F = c2
	aH = bP
	G = 0
	H = t
	goto i
cz:
	m5 = Fn3440(m, fO)
	a = m.M
	if m5 == 0 {
		goto fx
	}
	S = m5
	goto cx
fy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
fw:
	nc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nc {
		goto cA
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nd
	if nd != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cA:
	ne = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ne {
		goto cB
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nf
	if nf != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cB:
	if nb == 0 {
		goto n
	}
	u4 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ng = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[66])))
	if bR == ng {
		goto fz
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	u5 = m.G36
	if nh != u5 {
		goto fA
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	fP = u6 & 1
cC:
	if fP == 0 {
		goto n
	}
fz:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u9 = m.G31
	if bS == u9 {
		goto cD
	}
	va = m.G30
	if bS == va {
		goto cD
	}
	vb = m.G5
	if bS != vb {
		goto fB
	}
cD:
	vc = m.G31
	nm = base.B2i32(bS == vc)
fC:
	if nm == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nn = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if nn <= c4 {
		goto cE
	}
	if c4 <= nn>>1 {
		goto cE
	}
	no = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < no {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = no + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = c4 + 1
	vd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(vd+c4<<2))) = c3
fE:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	vf = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	vg = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[66])))
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if c5 == 0 {
		goto cF
	}
	if c5 <= vf>>1 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = c5 + -1
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	nr = c5<<2 + -4
	if nr == 0 {
		p = nq
		goto s
	}
	base.MemoryCopy(m, fQ, fQ+4, nr)
	p = nq
s:
	nv = 434
	fS = 0
	if p == fS {
		a6 = nv
		a7 = fS
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	nw = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if nw <= c6 {
		goto cG
	}
	if c6 <= nw>>1 {
		goto cG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nx {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = nx + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c6 + 1
	vn = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+c6<<2))) = p
fG:
	ny = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ny {
		goto cH
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nz
	if nz != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cH:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nA {
		goto cI
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = nB
	if nB != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nC = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nC {
		goto cJ
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nD
	if nD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nE = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nE {
		goto cK
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nF
	if nF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cK:
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nG
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c7 == nG {
		goto aR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nH {
		goto aR
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nI
	if nI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aR:
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c8 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = vp
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nK
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c8 == nK {
		goto aS
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nL {
		goto aS
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = nM
	if nM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aS:
	if da == 0 {
		goto aT
	}
	nN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nN {
		goto aT
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nO
	if nO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aT:
	if c9 == 0 {
		goto aU
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nP {
		goto aU
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = nQ
	if nQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aU:
	goto fr
cF:
	vh = m.G5
	if np != vh {
		goto fH
	}
	ns = 0
	bU = m.Env.PyLong_FromSsize_t(m, ns)
	a = m.M
	if bU != 0 {
		goto fI
	}
	a6 = 434
	a7 = ns
	goto m
fJ:
	a6 = 433
	a7 = 0
	goto m
cE:
	ve = m.Env.PyList_Append(m, bT, c3)
	a = m.M
	if ve == -1 {
		goto fJ
	}
	goto fE
fK:
	a6 = 431
	a7 = nk
	goto m
fB:
	nk = 0
	nl = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	if nl < nk {
		goto fK
	}
	nm = nl
	goto fC
fL:
	a6 = 430
	a7 = ni
	goto m
fA:
	u7 = m.G35
	if nh == u7 {
		vS = *(*float64)(unsafe.Add(a, uint32(bR)+8))
		fP = base.F64_eq(vS, float64(0))
		goto cC
	}
	ni = 0
	u8 = m.Env.PyObject_RichCompare(m, bR, ng, int32(2))
	a = m.M
	nj = Fn3423(m, u8)
	a = m.M
	if nj < ni {
		goto fL
	}
	fP = nj
	goto cC
fH:
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	vm = m.Env.PyObject_VectorcallMethod(m, vl, b+48, int32(-2147483646), int32(0))
	a = m.M
	p = vm
	goto s
fI:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	fR = m.Env.PyObject_VectorcallMethod(m, vj, b+48, int32(-2147483646), int32(0))
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nt {
		p = fR
		goto s
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nu
	if nu != 0 {
		p = fR
		goto s
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	p = fR
	goto s
fM:
	F = p
	aH = nv
	G = fS
	H = 0
	goto i
cG:
	vo = m.Env.PyList_Append(m, bV, p)
	a = m.M
	if vo == -1 {
		goto fM
	}
	goto fG
eG:
	fW = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nY {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = nY + 1
fN:
	nZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nZ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nZ + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	fX = 2
	fY = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < n0 {
		df = fX
		dg = fY
		aF = a8
		goto ay
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = n1
	if n1 != 0 {
		df = fX
		dg = fY
		aF = a8
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	df = fX
	dg = fY
	aF = a8
	goto ay
eH:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di == 0 {
		goto aV
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < n6 {
		goto aV
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = n7
	if n7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aV:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n8 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < n8 {
		goto cL
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = n9
	if n9 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	as = l0
	aM = b
	goto g
eD:
	vz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+84))
	if -1 < vA {
		goto w
	}
	if -1 < ox {
		goto w
	}
	vB = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if vB&1073741824 == 0 {
		goto w
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if vC&64 == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if f3 == 0 {
		goto fP
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	if oy < 1 {
		b0 = l1
		ap = bd
		goto p
	}
	f4 = f3 + 16
	oz = oy
fQ:
	vD = *(*int32)(unsafe.Add(a, uint32(f4)))
	if vD == ao {
		goto au
	}
	oA = oz + -1
	if oA == 0 {
		b0 = l1
		ap = bd
		goto p
	}
	f4 = f4 + 4
	oz = oA
	goto fQ
w:
	vF = m.Env.PyErr_GivenExceptionMatches(m, aG, ao)
	a = m.M
	f6 = vF
	goto b3
fP:
	f5 = aG
fR:
	if f5 == 0 {
		goto fS
	}
	oB = *(*int32)(unsafe.Add(a, uint32(f5)+128))
	if oB != ao {
		f5 = oB
		goto fR
	}
	goto au
fS:
	vE = m.G14
	f6 = base.B2i32(ao == vE)
	goto b3
cW:
	ga = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oP {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oP + 1
fT:
	bX = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if bX != 0 {
		goto fU
	}
	gb = 0
cM:
	bY = ga
	bZ = gb
	oS = U
	goto cX
fU:
	oQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oQ {
		gb = bX
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oQ + 1
	gb = bX
	goto cM
cT:
	gf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < ps {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = ps + 1
fV:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if b1 != 0 {
		goto fW
	}
	gg = 0
cN:
	b2 = gf
	b3 = gg
	pv = V
	goto cU
fW:
	pt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pt {
		gg = b1
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pt + 1
	gg = b1
	goto cN
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e4, b, c, e5, e6, bN, e7, e8, e9, fa, bO, a0, fb, bP, fc int32
	var fd, B, fe, ff, fg, fh, bQ, a1, a2, a3, bR, a4, a5, a6, bS, ay int32
	var az, aA, bT, bU, bV, aB, fi, fj, ad, a7, bW, bX, bY, bZ, b0, b1 int32
	var b2, a8, ae, af, ag, fk, b3, a9, fl, b4, fm, fn, I, b5, b6, b7 int32
	var f, p, b8, fo, fp, b9, fq, ca, cb, fr, fs, ft, fu, cc, cd, fv int32
	var fw, ce, fx, cf, fy, cg, fz, fA, fB, fC, fD, ch, ci, fE, cj, ck int32
	var fF, cl, ba, fG, cm, cn, fH, fI, co, cp, fJ, cq, fK, cr, fL, cs int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, J, ct, cu, cv int32
	var aC, cw, cx, cy, fY, D, fZ, K, cz, f0, bb, f1, cA, E, f2, f3 int32
	var f4, f5, f6, aD, cB, cC, f7, ah, bc, cD, bd, cE, cF, cG, cH, ai int32
	var cI, be, bf, bg, f8, f9, bh, cJ, ga, gb, aj, gc, cK, cL, cM, cN int32
	var cO, cP, cQ, gd, cR, bi, ge, cS, gf, gg, y, cT, cU, gh, gi, gj int32
	var ak, cV, bj, cW, cX, cY, cZ, c0, c1, gk, gl, al, c2, aE, c3, gm int32
	var bk, Q, gn, c4, bl, gp, c5, bm, gq, c6, gr, gs, L, c7, bn, gt int32
	var gu, c8, c9, am, gv, da, db, dc, dd, de, df, gw, dg, bo, gx, dh int32
	var gy, gz, N, di, bp, gA, gB, dj, dk, an, gC, gD, dl, dm, dn, do int32
	var dp, gE, gF, dq, gG, dr, bq, ds, gH, r, s, t, gI, dt, br, gJ int32
	var du, gK, gL, C, aF, dv, gM, bs, gN, ao, dw, dx, gO, gP, gQ, bt int32
	var ap, dy, dz, dA, dB, dC, dD, gR, aG, aq, gS, aH, gT, gU, z, dE int32
	var dF, gV, gW, gX, V, dG, bu, dH, dI, dJ, dK, dL, dM, dN, aI, dO int32
	var dP, dQ, gY, gZ, A, dR, dS, dT, g0, g1, W, dU, bv, dV, dW, dX int32
	var dY, dZ, d0, d1, aJ, d2, d3, g2, d4, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, d5, d6, u, v, w, x, aK, d7, d8, R, X, F, G int32
	var aL, d9, ea, O, bw, eb, Y, ec, Z, ed, H, g, ee, hd, bx, he int32
	var ar, ef, eg, hf, hg, hh, eh, o, hi, hj, hk, hl, ei, hm, ej, by int32
	var ek, bz, bA, el, em, bB, en, hn, as, eo, bC, bD, ep, ho, eq, bE int32
	var aa, hp, hq, hr, aM, bF, er, bG, es, hs, et, bH, eu, ht, ev, at int32
	var bI, hu, aN, ew, ex, hv, hw, aO, ey, ez, eA, eB, eC, eD, aP, eE int32
	var bJ, eF, hx, hy, au, eG, hz, eH, eI, av, eJ, bK, eK, eL, S, hA int32
	var hB, hC, hD, hE, hF, P, T, eM, aQ, eN, eO, eP, eQ, eR, eS, h int32
	var i, d, j, eT, aR, aS, aT, aU, aV, eU, eV, k, l, e, n, aW int32
	var eW, eX, ab, aw, U, ax, aX, eY, eZ, hG, e0, aY, bL, aZ, hH, e1 int32
	var e2 int32
	var e3, bM, hI, ac float64
	_, _, _, _ = fU, g7, hc, hw
	q = 0
	e4 = m.G0
	b = e4 - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e5 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		e1 = b
		e2 = q
	}
aE:
	m.G0 = e1 + 96
	return e2
q:
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	e1 = aZ
	e2 = hH
	goto aE
r:
	*(*int32)(unsafe.Add(a, uint32(aY)+56)) = -1
	Fn7386(m, aY)
	a = m.M
	aZ = bL
	goto q
h:
	aX = *(*int32)(unsafe.Add(a, uint32(U)+80))
	if aX == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	hG = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	if hG == 0 {
		aY = ab
		bL = U
		goto r
	}
	e0 = m.G1
	Fn7503(m)
	a = m.M
	Fn7375(m, e0+3217, ax, e0+2679)
	a = m.M
	aY = ab
	bL = U
	goto r
b:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if aW == 0 {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		ab = k
		aw = l
		U = e
		ax = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ab = k
	aw = l
	U = e
	ax = n
	goto h
U:
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		k = aR
		l = aS
		e = aT
		n = aV
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		k = aR
		l = aS
		e = aT
		n = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	k = aR
	l = aS
	e = aT
	n = aV
	goto b
a:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if eT == 0 {
		k = h
		l = i
		e = d
		n = j
		goto b
	}
	aR = h
	aS = i
	aT = d
	aU = eT
	aV = j
	goto U
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aL == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ea
	if ea != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	if O != 0 {
		goto aF
	}
	eb = 0
	H = eb
	g = eb
u:
	ee = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[91])))
	bx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[92])))
	he = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hd, bx, he)
	a = m.M
	if ar == 0 {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ef {
		o = ar
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ef + 1
	o = ar
V:
	if g == o {
		aN = 1
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+84))
	if -1 < hj {
		goto w
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if hk&64 == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(hl)+84))
	if -1 < ei {
		goto W
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if hm&64 == 0 {
		goto W
	}
	ej = 1
	if g == o {
		as = ej
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if by == 0 {
		goto aH
	}
	ek = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if 1 <= ek {
		goto aI
	}
	eo = 0
aJ:
	aN = eo
v:
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if hv == H {
		goto Y
	}
	hw = m.Env.PyException_SetTraceback(m, O, H)
	a = m.M
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = O
	if aO == 0 {
		goto x
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
x:
	if g == 0 {
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eA {
		goto y
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eB
	if eB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if H == 0 {
		goto z
	}
	eC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eC {
		goto z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eD
	if eD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if aN == aP {
		P = l1
		T = R
		goto A
	}
	eE = m.G1
	Fn7375(m, eE+3168, R, eE+2679)
	a = m.M
	Fn7505(m, l1, b+80, b+88, b+84)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[93])))
	au = Fn7366(m, hy)
	a = m.M
	if au == 0 {
		goto B
	}
	eG = 0
	hz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn7407(m, au, eG, eG, hz)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eH {
		goto B
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	if eI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eJ
	Fn7350(m, eJ)
	a = m.M
	Fn7517(m, av, b+64, b+60, b+56)
	a = m.M
	Fn7505(m, av, b+76, b+72, b+68)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Z:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	hA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7518(m, av, hA, hB, hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn7402(m, av, hD, hE, hF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	P = av
	T = 121
A:
	eM = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = X
	if aQ == 0 {
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		goto C
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eO
	if eO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
C:
	if F == 0 {
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eP {
		goto D
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eQ
	if eQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if G == 0 {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eR {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eS
	if eS != 0 {
		h = l0
		i = P
		d = b
		j = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	h = l0
	i = P
	d = b
	j = T
	goto a
c:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aK == 0 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		R = u
		X = v
		F = w
		G = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	R = u
	X = v
	F = w
	G = x
	goto e
aa:
	b2 = l2
	a8 = bY
	ae = bZ
	af = b0
	ag = b1
ab:
	switch a8 {
	case 0:
		goto aL
	default:
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b2
	Fn7350(m, gc)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	if af == cK {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	if ae == 0 {
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	if ag == 0 {
		goto G
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	gd = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[94])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cS == 0 {
		goto aM
	}
	gf = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bi, cR)
	a = m.M
	y = gf
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	cT = 123
	if y == 0 {
		h = l0
		i = l1
		d = b
		j = cT
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cU + 1
aO:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gh
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	ak = m.Env.PyObject_VectorcallMethod(m, gj, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	cV = *(*int32)(unsafe.Add(a, uint32(y)))
	if cV < 1073741824 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
H:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cZ
	if ak == cZ {
		h = l0
		i = l1
		d = b
		j = cT
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c0 {
		goto ac
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	if c1 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a8 = 0
	goto ab
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto ae
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	if bT == 0 {
		goto aQ
	}
	aB = 106
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[96])))
	ad = Fn7366(m, fj)
	a = m.M
	if ad == 0 {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	a7 = 0
	Fn7407(m, ad, a7, a7, a7)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bW {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bX
	if bX != 0 {
		k = l0
		l = l1
		e = b
		n = aB
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	k = l0
	l = l1
	e = b
	n = aB
	goto b
l:
	bY = 1
	bZ = ay
	b0 = az
	b1 = aA
	goto aa
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto aR
	}
	u = 119
	v = a4
	w = a5
	x = a6
	goto c
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	if l2 != 0 {
		goto aS
	}
	u = 117
	v = a1
	w = a2
	x = a3
	goto c
aB:
	e6 = m.G5
	if l2 == e6 {
		goto aT
	}
	bN = 94
	if l2 == 0 {
		h = l0
		i = l1
		d = b
		j = bN
		goto a
	}
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+78268)
	a = m.M
	h = l0
	i = l1
	d = b
	j = bN
	goto a
aT:
	fa = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[97])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if bP == 0 {
		goto aU
	}
	fc = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, a0, bO)
	a = m.M
	B = fc
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B != 0 {
		goto aW
	}
	k = l0
	l = l1
	e = b
	n = 105
	goto b
aU:
	fd = m.Env.PyObject_GetAttr(m, a0, bO)
	a = m.M
	B = fd
	goto aV
aW:
	fe = m.G31
	if B == fe {
		goto af
	}
	ff = m.G30
	if B == ff {
		goto af
	}
	fg = m.G5
	if B != fg {
		goto aX
	}
af:
	fh = m.G31
	bT = base.B2i32(B == fh)
	goto ad
aX:
	bQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= bQ {
		bT = bQ
		goto ad
	}
	h = l0
	i = l1
	d = b
	j = 105
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bR {
		ay = a1
		az = a2
		aA = a3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR + 1
	ay = a1
	az = a2
	aA = a3
	goto l
aR:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bS {
		ay = a4
		az = a5
		aA = a6
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bS + 1
	ay = a4
	az = a5
	aA = a6
	goto l
aQ:
	bY = 0
	bZ = q
	b0 = q
	b1 = q
	goto aa
I:
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = aF
	v = r
	w = s
	x = t
	goto c
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g8
	g9 = m.G1
	ha = m.G10
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, g9+81690, b)
	a = m.M
	k = l0
	l = l1
	e = b
	n = 111
	goto b
ah:
	g3 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g3
	g4 = m.G1
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, g4+49892, b+16)
	a = m.M
	h = l0
	i = l1
	d = b
	j = 112
	goto a
ai:
	gI = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[98])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gJ = *(*int32)(unsafe.Add(a, uint32(br)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if du == 0 {
		goto aY
	}
	gK = m.T0[du].(func(*base.Module, int32, int32) int32)(m, br, dt)
	a = m.M
	C = gK
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	aF = 116
	if C == 0 {
		u = aF
		v = r
		w = s
		x = t
		goto c
	}
	dv = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[91])))
	bs = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[99])))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bs, gN)
	a = m.M
	if ao == 0 {
		goto a0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dw + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	ap = ao
a2:
	dy = m.Env.PyObject_IsInstance(m, C, ap)
	a = m.M
	if dy == -1 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dB {
		goto ak
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dC
	if dC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dD
	gR = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[98])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gS = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dy == dD {
		goto a3
	}
	if aH == 0 {
		goto a4
	}
	gT = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aq, aG)
	a = m.M
	z = gT
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	dE = 117
	if z == 0 {
		u = dE
		v = r
		w = s
		x = t
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dF + 1
a6:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gV
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	V = m.Env.PyObject_VectorcallMethod(m, gX, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if dG < 1073741824 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
J:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	if V == dK {
		u = dE
		v = r
		w = s
		x = t
		goto c
	}
	dL = Fn7502(m, l0, V, b+92)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	if dL == 1 {
		goto a8
	}
	if dL == 0 {
		goto a9
	}
	R = 117
	X = r
	F = s
	G = t
	goto e
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dr {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dr + 1
bb:
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ds {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ds + 1
bc:
	gH = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	r = Q
	s = bq
	t = gH
	goto ai
d:
	gp = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[94])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gq = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if c6 == 0 {
		goto bd
	}
	gr = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, bm, c5)
	a = m.M
	L = gr
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	if L != 0 {
		goto bf
	}
	h = l0
	i = l1
	d = b
	j = 111
	goto a
j:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bk = gm
bg:
	Q = *(*int32)(unsafe.Add(a, uint32(bk)))
	if Q == 0 {
		goto bh
	}
	gn = m.G5
	if Q != gn {
		goto ba
	}
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if c4 != 0 {
		bk = c4
		goto bg
	}
	bl = 0
	r = bl
	s = bl
	t = bl
	goto ai
am:
	if c3 != 0 {
		goto d
	}
	goto j
m:
	c3 = base.B2i32(aE < 1)
	goto am
K:
	if al == 0 {
		goto d
	}
	if ah&2 != 0 {
		goto bi
	}
	c2 = al
bj:
	aE = c2
	goto m
bk:
	gk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	al = gk - gl
	goto K
aL:
	fk = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[94])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fl)+72))
	if b4 == 0 {
		goto bl
	}
	fm = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, a9, b3)
	a = m.M
	I = fm
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	if I != 0 {
		goto bn
	}
	k = l0
	l = l1
	e = b
	n = 109
	goto b
bl:
	fn = m.Env.PyObject_GetAttr(m, a9, b3)
	a = m.M
	I = fn
	goto bm
bn:
	b5 = m.Env.PyObject_Size(m, I)
	a = m.M
	if b5 == -1 {
		aR = l0
		aS = l1
		aT = b
		aU = I
		aV = 109
		goto U
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto an
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	f = m.Env.PyLong_FromSsize_t(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	if f == 0 {
		k = l0
		l = l1
		e = b
		n = 109
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fo = m.G35
	if b8 != fo {
		goto bo
	}
	fp = m.G5
	if f == fp {
		goto bp
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b9) {
		goto bq
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = fq * (1 - b9&3)
	if ca != 0 {
		goto br
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if cb < 1073741824 {
		ba = cb
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	ct = p
bs:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto ao
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ct
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	if aC == cw {
		goto N
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cx {
		goto N
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fY = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[101])))
	fZ = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == fZ {
		goto ap
	}
	if K == D {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f0 = m.G35
	if cz != f0 {
		goto bt
	}
	ac = *(*float64)(unsafe.Add(a, uint32(K)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(bb) {
		goto bu
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_le(ac, base.F64_convert_i32_s(f1*(1-bb&3))) != 0 {
		goto d
	}
	goto j
n:
	if 0 <= aj {
		c3 = aj
		goto am
	}
	h = l0
	i = l1
	d = b
	j = 110
	goto a
ap:
	ga = m.Env.PyObject_RichCompare(m, K, D, int32(1))
	a = m.M
	gb = Fn7367(m, ga)
	a = m.M
	aj = gb
	goto n
bt:
	f7 = m.G36
	if cz != f7 {
		goto ap
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ah != bc {
		goto bv
	}
	ai = int32(uint32(ah) >> 3)
bw:
	if ai == 0 {
		goto d
	}
	if ai == 1 {
		goto bk
	}
	cI = ai<<2 + 8
	be = ai
	bf = K + cI
	bg = D + cI
bx:
	f8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = f8 - f9
	if uint32(be) < 2 {
		al = bh
		goto K
	}
	cJ = -4
	if bh == 0 {
		be = be + -1
		bf = bf + cJ
		bg = bg + cJ
		goto bx
	}
	al = bh
	goto K
bu:
	if uint64(base.I64_reinterpret_f64(ac)<<1) < 18437736874454810624 {
		goto by
	}
	if base.F64_le(ac, float64(0)) == 0 {
		goto j
	}
	goto d
bz:
	h = l0
	i = l1
	d = b
	j = 109
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	if J == 0 {
		goto bz
	}
	ct = J
	goto bs
bA:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fX = m.Env.PyLong_FromSsize_t(m, fW*(1-ch&3)-cj)
	a = m.M
	J = fX
	goto f
bB:
	fV = m.Env.PyNumber_Subtract(m, p, f)
	a = m.M
	J = fV
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	h = l0
	i = l1
	d = b
	j = 109
	goto a
P:
	fI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fI)+48))
	if co == 0 {
		goto o
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto o
	}
	fJ = m.G41
	cq = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	if fJ != cq {
		J = cq
		goto f
	}
	fK = m.G41
	cr = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cr {
		goto o
	}
	fL = m.G41
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = cs
	if cs != 0 {
		goto o
	}
	fM = m.G41
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 45
	fN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	fR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	fS = m.G10
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+123706, b+32)
	a = m.M
	goto O
aq:
	fG = m.G36
	cm = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	if cm == 0 {
		goto P
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if cn == 0 {
		goto P
	}
	fH = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, p, f)
	a = m.M
	J = fH
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(p))) = ba + 1
	goto M
bo:
	fC = m.G36
	if b8 != fC {
		goto bB
	}
	fD = m.G5
	if f == fD {
		goto P
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(ch) {
		goto bC
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(ci) {
		goto aq
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = fE * (1 - ci&3)
	if cj != 0 {
		goto bA
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= ck {
		goto M
	}
	ba = ck
	goto L
bp:
	ft = m.G5
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fu)+48))
	if cc == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cd == 0 {
		goto p
	}
	fv = m.G41
	fw = m.G5
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, p, fw)
	a = m.M
	if fv != ce {
		J = ce
		goto f
	}
	fx = m.G41
	cf = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < cf {
		goto p
	}
	fy = m.G41
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = cg
	if cg != 0 {
		goto p
	}
	fz = m.G41
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
p:
	fA = m.G1
	fB = m.G5
	Fn7516(m, p, fB, fA+123300)
	a = m.M
	goto O
Q:
	hI = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fs = m.Env.PyFloat_FromDouble(m, base.F64_sub(hI, bM))
	a = m.M
	J = fs
	goto f
bq:
	e3 = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(e3, float64(-1)) != 0 {
		bM = e3
		goto Q
	}
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr != 0 {
		goto O
	}
	bM = float64(-1)
	goto Q
br:
	bM = base.F64_convert_i32_s(ca)
	goto Q
bC:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if fF&1 == 0 {
		goto aq
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= cl {
		goto M
	}
	ba = cl
	goto L
by:
	cA = bb & 3
	if base.F64_ge(ac, float64(0)) == 0 {
		goto bD
	}
	if 1 < uint32(cA) {
		goto j
	}
	if base.F64_lt(ac, float64(1.073741824e+09)) != 0 {
		goto d
	}
bE:
	E = m.Env.PyObject_RichCompare(m, K, D, int32(1))
	a = m.M
	if E != 0 {
		goto bF
	}
	h = l0
	i = l1
	d = b
	j = 110
	goto a
bD:
	if cA == 0 {
		goto d
	}
	if base.F64_gt(ac, float64(-1.073741824e+09)) != 0 {
		goto j
	}
	goto bE
bF:
	f2 = m.G31
	if E == f2 {
		goto ar
	}
	f3 = m.G30
	if E == f3 {
		goto ar
	}
	f4 = m.G5
	if E != f4 {
		goto bG
	}
ar:
	f5 = m.G31
	aD = base.B2i32(E == f5)
bH:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		aj = aD
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		aj = aD
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aj = aD
	goto n
bG:
	f6 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	aD = f6
	goto bH
bv:
	cD = 3
	bd = ah & cD
	cE = bc & cD
	if uint32(cE) < uint32(bd) {
		aE = -1
		goto m
	}
	if uint32(bd) < uint32(cE) {
		aE = 1
		goto m
	}
	cF = 3
	cG = int32(uint32(ah) >> (uint(cF) % 32))
	cH = (cG - int32(uint32(bc)>>(uint(cF)%32))) * (1 - bd)
	if cH != 0 {
		aE = cH
		goto m
	}
	ai = cG
	goto bw
aM:
	gg = m.Env.PyObject_GetAttr(m, bi, cR)
	a = m.M
	y = gg
	goto aN
aP:
	bj = cV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cX = bj
bJ:
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto H
bI:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW
	goto bJ
bi:
	c2 = 0 - al
	goto bj
bd:
	gs = m.Env.PyObject_GetAttr(m, bm, c5)
	a = m.M
	L = gs
	goto be
bf:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+56))
	if bn == 0 {
		goto ag
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if gt == 0 {
		goto ag
	}
	gu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c8 = 111
	c9 = m.G5
	am = m.Env.PySlice_New(m, c9, gu, c9)
	a = m.M
	if am == 0 {
		k = l0
		l = l1
		e = b
		n = c8
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	da = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, L, am)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < db {
		goto as
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dc
	if dc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	if da == 0 {
		k = l0
		l = l1
		e = b
		n = c8
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = da
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	gw = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[94])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if dh == df {
		goto bK
	}
	gy = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, bo, dg)
	a = m.M
	N = gy
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if N != 0 {
		goto bM
	}
	k = l0
	l = l1
	e = b
	n = 112
	goto b
bK:
	gz = m.Env.PyObject_GetAttr(m, bo, dg)
	a = m.M
	N = gz
	goto bL
bM:
	di = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(di)+56))
	if bp == 0 {
		goto ah
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if gA == 0 {
		goto ah
	}
	gB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = 112
	dk = m.G5
	an = m.Env.PySlice_New(m, dk, gB, dk)
	a = m.M
	if an == 0 {
		h = l0
		i = l1
		d = b
		j = dj
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	gD = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, N, an, 0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
au:
	if gD < 0 {
		h = l0
		i = l1
		d = b
		j = dj
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
av:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dp
	gE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	gF = m.G37
	dq = Fn7372(m, gF, b+52, -2147483647)
	a = m.M
	Fn7350(m, dp)
	a = m.M
	if dq == 0 {
		ab = l0
		aw = l1
		U = b
		ax = 113
		goto h
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dq
	Fn7350(m, gG)
	a = m.M
	aY = l0
	bL = b
	goto r
aY:
	gL = m.Env.PyObject_GetAttr(m, br, dt)
	a = m.M
	C = gL
	goto aZ
a0:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto aw
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dx, gP)
	a = m.M
	if gQ != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto I
aw:
	bt = Fn7378(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	if bt == 0 {
		goto I
	}
	ap = bt
	goto a2
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	b2 = d4
	a8 = 1
	ae = r
	af = s
	ag = t
	goto ab
a3:
	if aH == 0 {
		goto bO
	}
	gY = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, aq, aG)
	a = m.M
	A = gY
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	dR = 119
	if A == 0 {
		u = dR
		v = r
		w = s
		x = t
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bQ:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	W = m.Env.PyObject_VectorcallMethod(m, g1, b+48, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	dU = *(*int32)(unsafe.Add(a, uint32(A)))
	if dU < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
R:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	if W == dY {
		u = dR
		v = r
		w = s
		x = t
		goto c
	}
	dZ = Fn7502(m, l0, W, b+92)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if dZ == 1 {
		goto bS
	}
	if dZ == 0 {
		goto bT
	}
	R = 119
	X = r
	F = s
	G = t
	goto e
a4:
	gU = m.Env.PyObject_GetAttr(m, aq, aG)
	a = m.M
	z = gU
	goto a5
a7:
	bu = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dI = bu
bV:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto J
bU:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dH {
		goto J
	}
	dI = dH
	goto bV
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = dQ
	goto ax
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dO {
		goto S
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dP
	if dP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aZ = b
	goto q
bO:
	gZ = m.Env.PyObject_GetAttr(m, aq, aG)
	a = m.M
	A = gZ
	goto bP
bR:
	bv = dU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dW = bv
bX:
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dX
	if dX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto R
bW:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dV {
		goto R
	}
	dW = dV
	goto bX
bT:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d4 = g2
	goto ax
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto T
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aZ = b
	goto q
aF:
	Y = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	ec = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ec {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ec + 1
bY:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if Z == 0 {
		H = 0
		g = Y
		goto u
	}
	ed = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ed {
		H = Z
		g = Y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ed + 1
	H = Z
	g = Y
	goto u
aG:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto az
	}
	hf = m.G11
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_GivenExceptionMatches(m, eg, hg)
	a = m.M
	if hh != 0 {
		goto bZ
	}
	P = l1
	T = 120
	goto A
az:
	eh = Fn7378(m, bx)
	a = m.M
	if eh != 0 {
		o = eh
		goto V
	}
	P = l1
	T = 120
	goto A
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
w:
	hu = m.Env.PyErr_GivenExceptionMatches(m, g, o)
	a = m.M
	aN = hu
	goto v
W:
	if ei&67108864 == 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= bC {
		goto b0
	}
	bI = 0
aA:
	aN = bI
	goto v
i:
	eo = as
	goto aJ
aH:
	bB = g
b1:
	if bB == 0 {
		goto b2
	}
	en = *(*int32)(unsafe.Add(a, uint32(bB)+128))
	if en != o {
		bB = en
		goto b1
	}
	as = ej
	goto i
aI:
	bz = by + 16
	bA = ek + -1
b3:
	el = *(*int32)(unsafe.Add(a, uint32(bz)))
	em = base.B2i32(el == o)
	if el == o {
		as = em
		goto i
	}
	if bA != 0 {
		bz = bz + 4
		bA = bA + -1
		goto b3
	}
	as = em
	goto i
b2:
	hn = m.G14
	as = base.B2i32(o == hn)
	goto i
b0:
	bD = o + 16
	ep = bC
b4:
	ho = *(*int32)(unsafe.Add(a, uint32(bD)))
	if g == ho {
		goto b5
	}
	eq = ep + -1
	if eq != 0 {
		bD = bD + 4
		ep = eq
		goto b4
	}
	bE = 0
b6:
	aa = *(*int32)(unsafe.Add(a, uint32(o+16+bE<<2)))
	hp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+84))
	if -1 < hq {
		goto g
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if hr&64 == 0 {
		goto g
	}
	aM = 1
	if g == aa {
		at = aM
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bF == 0 {
		goto b7
	}
	er = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if er < 1 {
		goto g
	}
	bG = bF + 16
	es = er
b8:
	hs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hs == aa {
		at = aM
		goto k
	}
	et = es + -1
	if et == 0 {
		goto g
	}
	bG = bG + 4
	es = et
	goto b8
b5:
	bI = 1
	goto aA
k:
	bI = at
	goto aA
b9:
	at = 0
	goto k
g:
	ev = bE + 1
	if ev != bC {
		bE = ev
		goto b6
	}
	goto b9
b7:
	bH = g
ca:
	if bH == 0 {
		goto cb
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if eu != aa {
		bH = eu
		goto ca
	}
	at = aM
	goto k
cb:
	ht = m.G14
	if aa == ht {
		at = aM
		goto k
	}
	goto g
	goto g
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, oJ, b, c, oK, oL, fB, di, oM, oN, oO, oP, oQ, a2, oR, oS int32
	var oT, oU, fC, fD, fE, fF, dj, fG, bW, bX, bY, oV, oW, fH, fI, fJ int32
	var fK, ac, oX, oY, oZ, o0, a3, o1, dk, dl, fL, fM, o2, o3, a4, o4 int32
	var o5, o6, o7, fN, fO, fP, a5, o8, o9, pa, pb, fQ, fR, fS, ad, pc int32
	var pd, pe, pf, a6, pg, dm, dn, fT, fU, do, fV, ph, fW, dp, fX, fY int32
	var pi, pj, a7, pk, pl, pm, pn, fZ, f0, f1, ae, po, pp, pq, pr, a8 int32
	var ps, dq, dr, f2, f3, pt, pu, a9, pv, pw, px, py, f4, f5, f6, af int32
	var pz, pA, pB, pC, ba, pD, ds, dt, f7, f8, pE, pF, f9, ga, pG, du int32
	var pH, bb, gb, gc, pI, pJ, pK, gd, H, pL, pM, dv, dw, ge, gf, gg int32
	var gh, bc, gi, gj, pN, pO, gk, bZ, b0, gl, gm, gn, gp, gq, gr, pP int32
	var pQ, pR, pS, pT, dx, gs, pU, pV, pW, pX, b1, gt, gu, gv, pY, pZ int32
	var p0, p1, p2, bd, gw, p3, b2, p4, p5, b3, p6, p7, be, ay, gx, gy int32
	var u, gz, dy, dz, gA, p8, p9, dA, gB, dB, gC, qa, qb, gD, gE, gF int32
	var qc, dC, qd, bf, gG, gH, qe, qf, qg, dD, qh, dE, qi, qj, qk, ql int32
	var dF, gI, dG, dH, gJ, gK, qm, gL, qn, gM, qo, qp, dI, qq, qr, N int32
	var qs, gN, qt, gO, qu, qv, ag, gP, gQ, qw, gR, dJ, gS, gT, gU, gV int32
	var b4, qx, gW, qy, b5, qz, qA, qB, gX, az, qC, qD, aA, gY, gZ, qE int32
	var dK, qF, qG, bg, qH, g0, g1, g2, b6, aB, g3, g4, ah, qI, g5, qJ int32
	var g6, qK, qL, ai, g7, g8, qM, qN, qO, qP, qQ, qR, O, g9, qS, qT int32
	var bh, ha, hb, dL, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, b7 int32
	var hn, ho, qU, P, qV, qW, qX, qY, hp, hq, hr, aC, qZ, q0, q1, q2 int32
	var bi, b8, aD, hs, ht, q3, q4, aj, hu, hv, q5, dM, q6, bj, hw, hx int32
	var q7, q8, q9, hy, dN, ra, hz, rb, rc, ak, rd, hA, re, hB, rf, rg int32
	var dO, hC, hD, rh, ri, rj, rk, rl, rm, rn, Q, hE, ro, rp, bk, hF int32
	var hG, dP, hH, hI, hJ, hK, hL, hM, hN, hO, rq, b9, hP, hQ, R, rr int32
	var rs, rt, ru, hR, hS, hT, aE, rv, rw, rx, ry, bl, ca, aF, hU, hV int32
	var bm, rz, rA, rB, rC, hW, hX, hY, hZ, h0, rD, dQ, rE, bn, h1, h2 int32
	var rF, rG, rH, dR, cb, rI, rJ, aG, dS, h3, h4, dT, dU, dV, h5, h6 int32
	var cc, S, cd, rK, h7, h8, h9, ia, dW, ib, ic, dX, id, ie, dY, ig int32
	var rL, rM, bo, ih, rN, rO, ii, ij, ce, rP, ik, il, im, rQ, dZ, rR int32
	var bp, in, io, rS, rT, rU, ip, d0, al, rV, iq, rW, ir, rX, rY, d1 int32
	var is, it, iu, cf, d2, iv, rZ, iw, ix, am, r0, r1, iy, iz, iA, iB int32
	var T, iC, iD, r2, bq, r3, r4, r5, r6, r7, aH, iE, iF, d3, r8, r9 int32
	var br, iG, iH, iI, iJ, iK, aI, d4, iL, iM, d5, d6, d7, iN, iO, cg int32
	var U, ch, sa, sb, sc, an, iP, sd, bs, iQ, iR, iS, iT, iU, iV, d8 int32
	var iW, iX, iY, iZ, i0, i1, se, ci, i2, i3, V, cj, i4, i5, i6, i7 int32
	var d9, sf, i8, i9, ja, jb, jc, jd, je, q, jf, jg, ck, jh, ea, aJ int32
	var aK, eb, ao, sg, sh, ji, si, ec, jj, ed, jk, ee, jl, cl, ef, jm int32
	var eg, cm, jn, jo, sj, eh, W, sk, jp, bt, jq, sl, sm, sn, jr, js int32
	var jt, cn, ju, so, bu, co, cp, aL, jv, sp, sq, sr, ss, st, jw, jx int32
	var jy, su, ei, jz, jA, ej, jB, jC, jD, cq, jE, jF, jG, cr, jH, jI int32
	var ek, jJ, sv, ap, X, sw, jK, sx, sy, sz, sA, sB, el, jL, em, jM int32
	var sC, jN, en, jO, sD, sE, eo, jP, ep, jQ, jR, eq, jS, jT, jU, cs int32
	var jV, jW, jX, ct, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, er int32
	var aM, bv, aN, es, et, j9, ka, kb, kc, cu, kd, ke, kf, kg, kh, ki int32
	var kj, kk, sF, sG, kl, v, eu, km, kn, ko, sH, cv, ev, sI, ew, kp int32
	var cw, kq, kr, r, ex, sJ, sK, ks, ey, ez, kt, ku, sL, kv, eA, kw int32
	var E, sM, eB, kx, sN, eC, ky, kz, kA, eD, kB, kC, kD, eE, eF, aq int32
	var eG, eH, eI, eJ, eK, eL, cx, kE, kF, cy, bw, sO, eM, sP, kG, sQ int32
	var Y, sR, sS, kH, sT, eN, kI, eO, kJ, eP, kK, eQ, kL, eR, kM, cz int32
	var kN, kO, cA, bx, sU, eS, kP, sV, sW, cB, eT, kQ, sX, sY, sZ, ar int32
	var Z, kR, kS, kT, s0, s1, eU, kU, kV, eV, s2, kW, kX, by, s3, s4 int32
	var s5, s6, kY, kZ, eW, k0, as, k1, s7, s8, s9, ta, tb, bz, k2, tc int32
	var k3, td, te, bA, k4, k5, eX, k6, k7, k8, k9, la, lb, tf, cC, lc int32
	var ld, j, le, tg, th, lf, lg, eY, lh, ti, li, cD, lj, lk, bB, tj int32
	var tk, tl, tm, ll, lm, ln, tn, to, tp, eZ, lo, bC, lp, bD, lq, lr int32
	var e0, s, ls, lt, tq, e1, e2, bE, lu, tr, ts, lv, lw, lx, ly, bF int32
	var tt, e3, tu, lz, e4, tv, lA, tw, tx, w, lB, lC, ty, tz, tA, tB int32
	var lD, x, y, z, A, B, C, lE, lF, lG, lH, lI, at, lJ, lK, tC int32
	var tD, lL, lM, lN, lO, e5, lP, lQ, lR, lS, tE, e6, tF, bG, lT, lU int32
	var tG, tH, tI, e7, cE, tJ, lV, tK, lW, tL, tM, I, lX, e8, lY, lZ int32
	var tN, tO, cF, e9, l3, l4, l5, l6, bH, l7, l8, l9, tP, tQ, tR, tS int32
	var tT, tU, tV, ma, cG, cH, mb, mc, md, me, mf, mg, mh, cI, fa, mi int32
	var tW, mj, fb, mk, tX, ml, cJ, mm, mn, mo, mp, mq, mr, tY, ms, mt int32
	var tZ, t0, t1, mu, bI, t2, t3, bJ, fc, t4, t5, t6, mv, mw, mx, t7 int32
	var fd, aO, fe, my, mz, cK, mA, t8, bK, mB, mC, mD, cL, mE, t9, cM int32
	var mF, mG, ff, ua, J, mH, ub, uc, mI, mJ, cN, ud, ue, uf, ug, fg int32
	var cO, aP, fh, mK, mL, fi, fj, mM, mN, mO, cP, fk, mP, uh, mQ, mR int32
	var aQ, ui, uj, mS, mT, mU, mV, aa, mW, mX, uk, bL, ul, um, un, uo int32
	var up, D, mY, mZ, uq, ur, fl, m0, us, ut, uu, uv, m1, bM, cQ, m2 int32
	var fm, m3, m4, cR, uw, ux, m5, m6, m7, m8, uy, aR, uz, uA, uB, cS int32
	var m9, uC, na, cT, nb, nc, fn, uD, uE, cU, nd, ne, fo, uF, au, nf int32
	var ng, cV, fp, nh, uG, ni, nj, bN, uH, uI, nk, nl, nm, nn, av, no int32
	var uJ, bO, uK, uL, uM, uN, uO, F, np, nq, uP, uQ, fq, nr, uR, uS int32
	var uT, uU, ns, bP, nt, nu, nv, nw, nx, cW, uV, uW, ny, aS, nz, nA int32
	var uX, uY, aT, nB, nC, uZ, u0, ab, nD, nE, nF, nG, cX, aU, nH, u1 int32
	var u2, nI, u3, u4, u5, u6, fr, u7, u8, nJ, nK, nL, u9, fs, aV, ft int32
	var nM, nN, G, K, nO, cY, fu, nP, nQ, nR, cZ, fv, nS, nT, o, p int32
	var bQ, bR, bS, aW, aX, fw, aY, aZ, c0, nU, nV, nW, nX, c1, nY, nZ int32
	var n0, n1, n2, c2, n3, n4, n5, c3, n6, n7, n8, L, fx, va, n9, oa int32
	var ob, fy, oc, bT, od, fz, oe, bU, of, bV, vb, og, vc, fA, vd, oh int32
	var oi, oj, c4, ok, ol, om, on, oo, op, a0, c5, c6, ve, vf, c7, oq int32
	var or, os, ot, ou, ov, c8, e, f, d, g, h, c9, ow, ox, da, db int32
	var dc, dd, de, oy, oz, k, l, i, n, df, oA, oB, dg, oC, oD, vg int32
	var oE, aw, a1, ax, vh, oF, oG int32
	var vi, dh, vj, oH, oI int64
	_, _, _, _, _, _, _, _, _, _ = r0, tm, tp, t1, ui, ux, uH, uW, u6, vf
	t = 0
	oJ = m.G0
	b = oJ - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch oK {
	case 0:
		goto co
	case 1:
		goto cp
	case 2:
		goto cq
	case 3:
		goto cr
	case 4:
		goto cs
	case 5:
		goto ct
	default:
		oF = b
		oG = t
	}
cu:
	m.G0 = oF + 128
	return oG
g:
	vh = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	oF = ax
	oG = vh
	goto cu
h:
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = -1
	Fn8975(m, aw)
	a = m.M
	ax = a1
	goto g
b:
	df = *(*int32)(unsafe.Add(a, uint32(i)+116))
	if df == 0 {
		goto v
	}
	oA = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oA {
		goto v
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oB
	if oB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
v:
	dg = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if dg == 0 {
		goto w
	}
	oC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oC {
		goto w
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oD
	if oD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
w:
	vg = *(*int32)(unsafe.Add(a, uint32(l)+88))
	if vg == 0 {
		aw = k
		a1 = i
		goto h
	}
	oE = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, oE+50582, n, oE+967)
	a = m.M
	aw = k
	a1 = i
	goto h
av:
	oy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oy {
		k = da
		l = db
		i = dc
		n = dd
		goto b
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oz
	if oz != 0 {
		k = da
		l = db
		i = dc
		n = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	k = da
	l = db
	i = dc
	n = dd
	goto b
a:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if c9 == 0 {
		goto x
	}
	ow = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ow {
		goto x
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ox
	if ox != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
x:
	if h == 0 {
		k = e
		l = f
		i = d
		n = g
		goto b
	}
	da = e
	db = f
	dc = d
	dd = g
	de = h
	goto av
y:
	e = l0
	f = l1
	d = b
	g = 1113
	h = 0
	goto a
m:
	e = l0
	f = l1
	d = b
	g = 1131
	h = 0
	goto a
z:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	if aW == c0 {
		goto A
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nU {
		goto A
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nV
	if nV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aX == 0 {
		goto B
	}
	nW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nW {
		goto B
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nX
	if nX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
B:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if c1 == 0 {
		goto C
	}
	nY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < nY {
		goto C
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = nZ
	if nZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
C:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n0
	if aY == n0 {
		goto D
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < n1 {
		goto D
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = n2
	if n2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
D:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c2 == 0 {
		goto E
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < n3 {
		goto E
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = n4
	if n4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
E:
	n5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n5
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c3 == n5 {
		goto F
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < n6 {
		goto F
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = n7
	if n7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	n8 = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	L = *(*int32)(unsafe.Add(a, uint32(n8)))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(n8))) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	if L == fx {
		goto cv
	}
	va = m.G5
	if L != va {
		goto cw
	}
cv:
	n9 = 0
	if L == n9 {
		goto G
	}
	oa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oa {
		goto G
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ob
	if ob != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	oe = 0
	bU = oe
	of = n9
	bV = oe
cx:
	Fn8948(m, aZ, b+100, b+104, b+108)
	a = m.M
	vb = m.G5
	og = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < og {
		goto cy
	}
	vc = m.G5
	*(*int32)(unsafe.Add(a, uint32(vc))) = og + 1
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = vd
	oh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < oh {
		goto aw
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = oi
	if oi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aw:
	oj = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	c4 = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oj))) = of
	if c4 == 0 {
		goto H
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ok {
		goto H
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ol
	if ol != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
H:
	if bU == 0 {
		goto I
	}
	om = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < om {
		goto I
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = on
	if on != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
I:
	if bV == 0 {
		goto J
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oo {
		goto J
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = op
	if op != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c6 == 0 {
		goto ax
	}
	ve = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	if ve == a0 {
		goto ax
	}
	vf = m.Env.PyException_SetTraceback(m, c6, a0)
	a = m.M
ax:
	c7 = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	*(*int32)(unsafe.Add(a, uint32(aZ)+88)) = c6
	if c7 == 0 {
		goto K
	}
	oq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < oq {
		goto K
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = or
	if or != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
K:
	if c5 == 0 {
		goto L
	}
	os = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < os {
		goto L
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ot
	if ot != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
L:
	if a0 == 0 {
		goto M
	}
	ou = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ou {
		goto M
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ov
	if ov != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	e = l0
	f = aZ
	d = b
	g = fw
	h = c8
	goto a
j:
	aW = bQ
	aX = 0
	fw = bR
	aY = bS
	goto z
c:
	bQ = o
	bR = p
	bS = 0
	goto j
ay:
	if mu == 0 {
		goto cz
	}
	bI = 1171
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[102])))
	bJ = Fn8951(m, t3)
	a = m.M
	if bJ != 0 {
		goto cA
	}
	o = 0
	p = bI
	goto c
n:
	e = l0
	f = l1
	d = b
	g = 1203
	h = 0
	goto a
az:
	mp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mp {
		goto aA
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mq
	if mq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	mr = 0
	tY = Fn9329(m)
	a = m.M
	if tY != 0 {
		e = l0
		f = l1
		d = b
		g = e0
		h = mr
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mo
	ms = m.G1
	if e2 != 0 {
		goto cB
	}
	mt = 30434
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ms + mt
	tZ = m.G25
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, ms+59554, b+32)
	a = m.M
	e = l0
	f = l1
	d = b
	g = e0
	h = mr
	goto a
aB:
	lH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lH {
		goto aC
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lI
	if lI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aC:
	if lG == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	lJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lJ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = lJ + 1
cD:
	lK = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	lL = 0
	lM = m.Env.PyObject_VectorcallMethod(m, tD, b+64, int32(-2147483646), lL)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lN {
		goto aD
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lO
	if lO != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if lM != 0 {
		goto cE
	}
	e = l0
	f = l1
	d = b
	g = 1210
	h = lL
	goto a
d:
	lE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lE {
		e = x
		f = y
		d = z
		g = A
		h = B
		goto a
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lF
	if lF != 0 {
		e = x
		f = y
		d = z
		g = A
		h = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	e = x
	f = y
	d = z
	g = A
	h = B
	goto a
N:
	le = *(*int32)(unsafe.Add(a, uint32(j)+4))
	tg = m.G21
	if le == tg {
		goto cF
	}
	th = m.G20
	if le != th {
		goto cG
	}
	lf = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lf != 2 {
		bB = lf
		goto aE
	}
	lg = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(lg)))
	lh = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lh {
		li = lg
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = lh + 1
	ti = *(*int32)(unsafe.Add(a, uint32(j)+12))
	li = ti
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	cD = *(*int32)(unsafe.Add(a, uint32(li)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lj {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = lj + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	bD = cD
aF:
	lq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lq {
		bF = bD
		goto p
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lr
	if lr == 0 {
		lx = j
		ly = bD
		goto aG
	}
	bF = bD
p:
	tt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tt
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bF
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e3
	tu = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[105])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tv = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(tv)+72))
	if lA == e3 {
		goto cJ
	}
	tw = m.T0[lA].(func(*base.Module, int32, int32) int32)(m, e4, lz)
	a = m.M
	w = tw
cK:
	lB = 1207
	lC = 0
	if w == lC {
		e = l0
		f = l1
		d = b
		g = lB
		h = lC
		goto a
	}
	ty = m.G31
	if w == ty {
		goto aH
	}
	tz = m.G30
	if w == tz {
		goto aH
	}
	tA = m.G5
	if w != tA {
		goto cL
	}
aH:
	tB = m.G31
	lG = base.B2i32(w == tB)
	goto aB
aI:
	as = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	k1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < k1 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = k1 + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ta
	vj = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = vj
	tb = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	if bz == 0 {
		goto n
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k2 {
		k3 = bz
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k2 + 1
	tc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k3 = tc
cN:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[107])))
	bA = m.Env.PyObject_VectorcallMethod(m, te, b+64, int32(-2147483643), k3)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < k4 {
		goto aJ
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = k5
	if k5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k6 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < k6 {
		goto aK
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = k7
	if k7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aK:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k8
	if bA == k8 {
		goto n
	}
	k9 = Fn9287(m, l0, bA, b+124)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < la {
		goto aL
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = lb
	if lb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aL:
	if k9 == 1 {
		goto cO
	}
	if k9 != 0 {
		goto n
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j = tf
	goto N
f:
	sF = *(*int32)(unsafe.Add(a, uint32(c)+88))
	sG = m.G5
	if sF != sG {
		goto aI
	}
	kl = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kl
	if kl != 0 {
		goto cP
	}
	k = l0
	l = l1
	i = b
	n = 1168
	goto b
O:
	et = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = er
	j9 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j9 {
		goto aM
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ka
	if ka != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aM:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = es
	if cu == kb {
		goto P
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kd {
		goto P
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ke
	if ke != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
P:
	if aN == 0 {
		goto Q
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kf {
		goto Q
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kg
	if kg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	if aM == 0 {
		goto R
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kh {
		goto R
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ki
	if ki != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	kj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kj {
		goto f
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kk
	if kk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto f
aN:
	ea = jd
	aJ = je
	aK = jf
	eb = jg
	ao = jh
aO:
	switch ea {
	case 0:
		goto cQ
	default:
	}
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jG
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cr == jG {
		goto S
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jH {
		goto S
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jI
	if jI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ek
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	sv = m.G67
	if jJ == ek {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	X = *(*int32)(unsafe.Add(a, uint32(sv)))
	if ap == X {
		goto T
	}
	sw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(sw)+84))
	if jK&67108864 == 0 {
		goto cR
	}
	sx = Fn8965(m, ap, X)
	a = m.M
	eo = sx
aP:
	if eo == 0 {
		goto q
	}
T:
	jP = m.G1
	Fn8947(m, jP+50548, 1148, jP+967)
	a = m.M
	Fn8948(m, l1, b+120, b+112, b+116)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jQ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jQ {
		goto aQ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jR
	if jR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jS = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jS {
		goto aR
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = jT
	if jT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aR:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jU
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cs == jU {
		goto U
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jV {
		goto U
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jW
	if jW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
U:
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = eb
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jY
	if ct == jY {
		goto V
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jZ {
		goto V
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j0
	if j0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
V:
	if aK == 0 {
		goto W
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j1 {
		goto W
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j2
	if j2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
W:
	if aJ == 0 {
		goto X
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < j3 {
		goto X
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j4
	if j4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
X:
	ea = 0
	goto aO
aS:
	jd = 0
	je = t
	q = ja
	jf = t
	jg = t
	ck = jb
	jh = jc
	goto aN
k:
	e = l0
	f = l1
	d = b
	g = 1154
	h = 0
	goto a
Y:
	cj = 0
	i4 = Fn9272(m, V, cj, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i4
	if i4 != 0 {
		goto cS
	}
	i5 = 1165
	if V != 0 {
		x = l0
		y = l1
		z = b
		A = i5
		B = cj
		C = V
		goto d
	}
	e = l0
	f = l1
	d = b
	g = i5
	h = cj
	goto a
aT:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	rz = m.G31
	if bm == rz {
		goto aU
	}
	rA = m.G30
	if bm == rA {
		goto aU
	}
	rB = m.G5
	if bm != rB {
		goto cT
	}
aU:
	rC = m.G31
	hY = base.B2i32(bm == rC)
cU:
	if hY == 0 {
		goto r
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hZ
	h0 = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[108])))
	dQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[109])))
	rE = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, rD, dQ, rE)
	a = m.M
	if bn == hZ {
		goto cV
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h1 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = h1 + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	cb = bn
cX:
	rI = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	rJ = m.G43
	if rI == rJ {
		goto cY
	}
	cc = b + 68
	S = 0
	cd = -2147483646
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	vi = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = vi
	rK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h7 = 0
	h8 = Fn8957(m, rK, cc, cd, h7)
	a = m.M
	if S == h7 {
		goto aa
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h9 {
		goto aa
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ia
	if ia != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ib = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < ib {
		goto aV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ic
	if ic != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if h8 != 0 {
		goto cZ
	}
	k = l0
	l = l1
	i = b
	n = 1141
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	rr = m.G31
	if R == rr {
		goto aW
	}
	rs = m.G30
	if R == rs {
		goto aW
	}
	rt = m.G5
	if R != rt {
		goto c0
	}
aW:
	ru = m.G31
	hT = base.B2i32(R == ru)
c1:
	if hT != 0 {
		goto aT
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rw
	rx = m.G67
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	bl = Fn8957(m, ry, b+68, -2147483647, aE)
	a = m.M
	Fn8899(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aE
	ca = 1136
	if bl == aE {
		e = l0
		f = l1
		d = b
		g = ca
		h = aE
		goto a
	}
	aF = 0
	Fn8996(m, bl, aF, aF, aF)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hU {
		e = l0
		f = l1
		d = b
		g = ca
		h = aF
		goto a
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hV
	if hV != 0 {
		e = l0
		f = l1
		d = b
		g = ca
		h = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	e = l0
	f = l1
	d = b
	g = ca
	h = aF
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	qV = m.G31
	if P == qV {
		goto aX
	}
	qW = m.G30
	if P == qW {
		goto aX
	}
	qX = m.G5
	if P != qX {
		goto c2
	}
aX:
	qY = m.G31
	hr = base.B2i32(P == qY)
c3:
	if hr != 0 {
		goto c4
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q0
	q1 = m.G67
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	bi = Fn8957(m, q2, b+68, -2147483647, aC)
	a = m.M
	Fn8899(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	b8 = 1128
	if bi == aC {
		e = l0
		f = l1
		d = b
		g = b8
		h = aC
		goto a
	}
	aD = 0
	Fn8996(m, bi, aD, aD, aD)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hs {
		e = l0
		f = l1
		d = b
		g = b8
		h = aD
		goto a
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ht
	if ht != 0 {
		e = l0
		f = l1
		d = b
		g = b8
		h = aD
		goto a
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	e = l0
	f = l1
	d = b
	g = b8
	h = aD
	goto a
c5:
	qU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	P = qU
	goto ac
c6:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hn {
		goto ad
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ho
	if ho != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ax = b
	goto g
aY:
	e = l0
	f = l1
	d = b
	g = 1124
	h = 0
	goto a
l:
	pi = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pj = m.G5
	if pi == pj {
		goto aZ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	pk = m.G31
	if a7 == pk {
		goto a0
	}
	pl = m.G30
	if a7 == pl {
		goto a0
	}
	pm = m.G5
	if a7 != pm {
		goto c7
	}
a0:
	pn = m.G31
	f1 = base.B2i32(a7 == pn)
c8:
	if f1 != 0 {
		goto aZ
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	pq = m.G25
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	a8 = Fn8957(m, pr, b+68, -2147483647, ae)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	if a8 != 0 {
		goto c9
	}
	k = l0
	l = l1
	i = b
	n = 1105
	goto b
a1:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	o4 = m.G31
	if a4 == o4 {
		goto a2
	}
	o5 = m.G30
	if a4 == o5 {
		goto a2
	}
	o6 = m.G5
	if a4 != o6 {
		goto da
	}
a2:
	o7 = m.G31
	fP = base.B2i32(a4 == o7)
db:
	if fP == 0 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	o8 = m.G31
	if a5 == o8 {
		goto a3
	}
	o9 = m.G30
	if a5 == o9 {
		goto a3
	}
	pa = m.G5
	if a5 != pa {
		goto dc
	}
a3:
	pb = m.G31
	fS = base.B2i32(a5 == pb)
dd:
	if fS != 0 {
		goto de
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pd
	pe = m.G25
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	a6 = Fn8957(m, pf, b+68, -2147483647, ad)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	if a6 != 0 {
		goto df
	}
	k = l0
	l = l1
	i = b
	n = 1100
	goto b
a4:
	if fK != 0 {
		goto dg
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oY
	oZ = m.G25
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	a3 = Fn8957(m, o0, b+68, -2147483647, ac)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, o1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	if a3 != 0 {
		goto dh
	}
	k = l0
	l = l1
	i = b
	n = 1086
	goto b
ct:
	if l2 == 0 {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fJ {
		j = l2
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fJ + 1
	j = l2
	goto N
cs:
	if l2 == 0 {
		goto k
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fI {
		V = l2
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fI + 1
	V = l2
	goto Y
cr:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fG
	bW = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fG
	bX = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	if l2 != 0 {
		goto di
	}
	oV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	oW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jd = 1
	je = bX
	q = dj
	jf = bW
	jg = bY
	ck = oV
	jh = oW
	goto aN
cq:
	if l2 == 0 {
		goto m
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fF {
		R = l2
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fF + 1
	R = l2
	goto ab
cp:
	if l2 == 0 {
		goto aY
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fE {
		P = l2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fE + 1
	P = l2
	goto ac
co:
	oL = m.G5
	if l2 == oL {
		goto dj
	}
	fB = 1065
	di = 0
	if l2 == di {
		e = l0
		f = l1
		d = b
		g = fB
		h = di
		goto a
	}
	oM = m.G1
	oN = m.G10
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	m.Env.PyErr_SetString(m, oO, oM+78268)
	a = m.M
	e = l0
	f = l1
	d = b
	g = fB
	h = di
	goto a
dj:
	oP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oQ = m.G5
	if oP == oQ {
		goto a1
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	oR = m.G31
	if a2 == oR {
		goto a5
	}
	oS = m.G30
	if a2 == oS {
		goto a5
	}
	oT = m.G5
	if a2 != oT {
		goto dk
	}
a5:
	oU = m.G31
	fK = base.B2i32(a2 == oU)
	goto a4
dk:
	fC = 0
	fD = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if fC <= fD {
		fK = fD
		goto a4
	}
	e = l0
	f = l1
	d = b
	g = 1085
	h = fC
	goto a
di:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	fH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fH {
		er = l2
		aM = bX
		bv = dj
		aN = bW
		es = bY
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fH + 1
	er = l2
	aM = bX
	bv = dj
	aN = bW
	es = bY
	goto O
dg:
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	o3 = m.G5
	if o2 != o3 {
		goto l
	}
	goto a1
dh:
	dk = 0
	Fn8996(m, a3, dk, dk, dk)
	a = m.M
	dl = 1086
	fL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fL {
		e = l0
		f = l1
		d = b
		g = dl
		h = ac
		goto a
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fM
	if fM != 0 {
		e = l0
		f = l1
		d = b
		g = dl
		h = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	e = l0
	f = l1
	d = b
	g = dl
	h = ac
	goto a
da:
	fN = 0
	fO = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if fN <= fO {
		fP = fO
		goto db
	}
	e = l0
	f = l1
	d = b
	g = 1088
	h = fN
	goto a
dc:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if fQ <= fR {
		fS = fR
		goto dd
	}
	e = l0
	f = l1
	d = b
	g = 1099
	h = fQ
	goto a
de:
	do = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fV {
		fW = do
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fV + 1
	ph = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fW = ph
dl:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fX {
		goto l
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fY
	if fY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto l
df:
	dm = 0
	Fn8996(m, a6, dm, dm, dm)
	a = m.M
	dn = 1100
	fT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fT {
		e = l0
		f = l1
		d = b
		g = dn
		h = ad
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fU
	if fU != 0 {
		e = l0
		f = l1
		d = b
		g = dn
		h = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	e = l0
	f = l1
	d = b
	g = dn
	h = ad
	goto a
aZ:
	pt = *(*int32)(unsafe.Add(a, uint32(c)+100))
	pu = m.G5
	if pt == pu {
		goto a6
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	pv = m.G31
	if a9 == pv {
		goto a7
	}
	pw = m.G30
	if a9 == pw {
		goto a7
	}
	px = m.G5
	if a9 != px {
		goto dm
	}
a7:
	py = m.G31
	f6 = base.B2i32(a9 == py)
dn:
	if f6 != 0 {
		goto a6
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pA
	pB = m.G25
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	ba = Fn8957(m, pC, b+68, -2147483647, af)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	if ba != 0 {
		goto do
	}
	k = l0
	l = l1
	i = b
	n = 1109
	goto b
c7:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, a7)
	a = m.M
	if fZ <= f0 {
		f1 = f0
		goto c8
	}
	e = l0
	f = l1
	d = b
	g = 1104
	h = fZ
	goto a
c9:
	dq = 0
	Fn8996(m, a8, dq, dq, dq)
	a = m.M
	dr = 1105
	f2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f2 {
		e = l0
		f = l1
		d = b
		g = dr
		h = ae
		goto a
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f3
	if f3 != 0 {
		e = l0
		f = l1
		d = b
		g = dr
		h = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	e = l0
	f = l1
	d = b
	g = dr
	h = ae
	goto a
a6:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+88))
	pF = m.G5
	if pE == pF {
		goto ae
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f9
	ga = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[108])))
	du = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[115])))
	pH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, pG, du, pH)
	a = m.M
	if bb == f9 {
		goto dp
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gb {
		H = bb
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gb + 1
	H = bb
a8:
	pL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pM = m.G43
	if pL == pM {
		goto dq
	}
	bc = H
	gi = b + 68
	gj = -2147483647
dr:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pO
	gk = 0
	bZ = Fn8957(m, bc, gi, gj, gk)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 == gk {
		goto af
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gl {
		goto af
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gm
	if gm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gn {
		goto a9
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gp
	if gp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a9:
	if bZ == 0 {
		goto y
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gq {
		goto ae
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gr
	if gr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ae:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pQ = m.G5
	if pP == pQ {
		goto s
	}
	pR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pS = m.G5
	if pR != pS {
		goto s
	}
	pT = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[116])))
	gs = *(*int32)(unsafe.Add(a, uint32(dx)))
	pU = m.G5
	if 1073741823 < gs {
		b1 = pU
		gt = dx
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gs + 1
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[116])))
	pX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b1 = pX
	gt = pW
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gu {
		goto s
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gv
	if gv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
s:
	pY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	pZ = m.G5
	if pY == pZ {
		goto dt
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gw = p0
du:
	p3 = m.G5
	if gw == p3 {
		goto dv
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b2
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p5
	b3 = 1121
	p6 = m.G25
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	be = Fn8957(m, p7, b+68, -2147483647, b2)
	a = m.M
	if be == b2 {
		e = l0
		f = l1
		d = b
		g = b3
		h = b2
		goto a
	}
	ay = 0
	Fn8996(m, be, ay, ay, ay)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gx {
		e = l0
		f = l1
		d = b
		g = b3
		h = ay
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gy
	if gy != 0 {
		e = l0
		f = l1
		d = b
		g = b3
		h = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = l0
	f = l1
	d = b
	g = b3
	h = ay
	goto a
dm:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if f4 <= f5 {
		f6 = f5
		goto dn
	}
	e = l0
	f = l1
	d = b
	g = 1108
	h = f4
	goto a
do:
	ds = 0
	Fn8996(m, ba, ds, ds, ds)
	a = m.M
	dt = 1109
	f7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < f7 {
		e = l0
		f = l1
		d = b
		g = dt
		h = af
		goto a
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = f8
	if f8 != 0 {
		e = l0
		f = l1
		d = b
		g = dt
		h = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	e = l0
	f = l1
	d = b
	g = dt
	h = af
	goto a
dp:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto dw
	}
	pI = m.G11
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, gc, pJ)
	a = m.M
	if pK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	gd = Fn8967(m, du)
	a = m.M
	if gd == 0 {
		goto y
	}
	H = gd
	goto a8
dq:
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ge {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = ge + 1
dx:
	gf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gf {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gf + 1
dy:
	gg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	bc = dw
	gi = b + 64
	gj = 2
	goto dr
bb:
	qI = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[118])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if g6 == 0 {
		goto dz
	}
	qK = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, ah, g5)
	a = m.M
	ai = qK
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	if ai != 0 {
		goto dB
	}
	e = l0
	f = l1
	d = b
	g = 1126
	h = u
	goto a
dC:
	qh = m.G5
	if bd != qh {
		goto dD
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	qk = m.G25
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	dF = Fn8957(m, ql, b+68, -2147483647, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dF
	gI = 1191
	if dF == dE {
		k = l0
		l = l1
		i = b
		n = gI
		goto b
	}
	dG = 0
	Fn8996(m, dF, dG, dG, dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = l0
	l = l1
	i = b
	n = gI
	goto b
dt:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	p2 = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if p1 == p2 {
		goto dC
	}
	gw = bd
	goto du
dv:
	u = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gz {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gz + 1
dE:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dy
	if dy == 0 {
		da = l0
		db = l1
		dc = b
		dd = 1125
		de = u
		goto av
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gA {
		dA = dy
		gB = dz
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = gA + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	dA = p9
	gB = p8
dF:
	*(*int32)(unsafe.Add(a, uint32(dA)+16)) = gB
	dB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gC {
		gD = dA
		gE = dB
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gC + 1
	qa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gD = qb
	gE = qa
dG:
	*(*int32)(unsafe.Add(a, uint32(gD)+20)) = gE
	gF = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[108])))
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[103])))
	qd = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, qc, dC, qd)
	a = m.M
	if bf == 0 {
		goto dH
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	ah = bf
	goto bb
dH:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto bd
	}
	qe = m.G11
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_GivenExceptionMatches(m, gH, qf)
	a = m.M
	if qg != 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e = l0
	f = l1
	d = b
	g = 1126
	h = u
	goto a
bd:
	dD = Fn8967(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	if dD != 0 {
		ah = dD
		goto bb
	}
	e = l0
	f = l1
	d = b
	g = 1126
	h = u
	goto a
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
dD:
	qm = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[120])))
	qn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(qn)+72))
	if gM == 0 {
		goto dK
	}
	qo = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, bd, gL)
	a = m.M
	dI = qo
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dI
	if dI != 0 {
		goto dM
	}
	k = l0
	l = l1
	i = b
	n = 1193
	goto b
dK:
	qp = m.Env.PyObject_GetAttr(m, bd, gL)
	a = m.M
	dI = qp
	goto dL
dM:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[103])))
	N = Fn8951(m, qr)
	a = m.M
	if N == 0 {
		e = l0
		f = l1
		d = b
		g = 1193
		h = 0
		goto a
	}
	qs = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[118])))
	qt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(qt)+72))
	if gO == 0 {
		goto dN
	}
	qu = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, N, gN)
	a = m.M
	ag = qu
dO:
	if ag != 0 {
		goto dP
	}
	x = l0
	y = l1
	z = b
	A = 1193
	B = 0
	C = N
	goto d
dN:
	qv = m.Env.PyObject_GetAttr(m, N, gN)
	a = m.M
	ag = qv
	goto dO
dP:
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gP {
		goto be
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	if gQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
be:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gR = Fn9261(m, qw, ag)
	a = m.M
	if !(0 <= gR) {
		e = l0
		f = l1
		d = b
		g = 1193
		h = ag
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gS = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gS {
		goto bf
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gT
	if gT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gU {
		goto bg
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gV
	if gV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	if gR == 0 {
		goto aI
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	qx = m.G1
	gW = 1201
	qy = *(*int32)(unsafe.Add(a, uint32(c)+88))
	b5 = m.Env.PyObject_Repr(m, qy)
	a = m.M
	if b5 == b4 {
		e = l0
		f = l1
		d = b
		g = gW
		h = b4
		goto a
	}
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[121])))
	qA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qB = m.G17
	if qA == qB {
		az = b5
		goto dQ
	}
	gX = Fn9299(m, b5, qz)
	a = m.M
	if gX == 0 {
		e = l0
		f = l1
		d = b
		g = gW
		h = b4
		goto a
	}
	az = gX
dQ:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[122])))
	aA = m.Env.PyUnicode_Concat(m, qD, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	if aA == 0 {
		x = l0
		y = l1
		z = b
		A = 1201
		B = 0
		C = az
		goto d
	}
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto bh
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gZ
	if gZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bh:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	dK = 0
	qF = m.G25
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	bg = Fn8957(m, qG, b+68, -2147483647, dK)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8899(m, qH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dK
	g0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bi:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g2
	b6 = 1200
	if bg == g2 {
		e = l0
		f = l1
		d = b
		g = b6
		h = dK
		goto a
	}
	aB = 0
	Fn8996(m, bg, aB, aB, aB)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g3 {
		e = l0
		f = l1
		d = b
		g = b6
		h = aB
		goto a
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g4
	if g4 != 0 {
		e = l0
		f = l1
		d = b
		g = b6
		h = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	e = l0
	f = l1
	d = b
	g = b6
	h = aB
	goto a
dz:
	qL = m.Env.PyObject_GetAttr(m, ah, g5)
	a = m.M
	ai = qL
	goto dA
dB:
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g7 {
		goto bj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g8
	if g8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	qM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	qN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qN
	qP = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qQ
	qR = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	if O == 0 {
		hj = u
		goto dR
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g9 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = g9 + 1
dS:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[124])))
	bh = m.Env.PyObject_VectorcallMethod(m, qT, b+64, int32(-2147483646), O)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto bk
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hc = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < hc {
		goto bl
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = hd
	if hd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < he {
		goto bm
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hf
	if hf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hg {
		goto bn
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hh
	if hh != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bn:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hi
	if bh != 0 {
		goto dT
	}
	hj = hi
dR:
	e = l0
	f = l1
	d = b
	g = 1124
	h = hj
	goto a
dT:
	hk = Fn9287(m, l0, bh, b+124)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hl {
		goto bo
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hm
	if hm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bo:
	if hk == 1 {
		goto c6
	}
	if hk == 0 {
		goto c5
	}
	goto aY
c2:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hp <= hq {
		hr = hq
		goto c3
	}
	e = l0
	f = l1
	d = b
	g = 1127
	h = hp
	goto a
c4:
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	q4 = m.G5
	if q3 == q4 {
		goto dU
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hu {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu + 1
dV:
	hv = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[108])))
	dM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[103])))
	q6 = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, q5, dM, q6)
	a = m.M
	if bj == 0 {
		goto dW
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hw {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hw + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	ak = bj
dY:
	rd = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[118])))
	re = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if hB == 0 {
		goto dZ
	}
	rf = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, ak, hA)
	a = m.M
	dO = rf
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dO
	if dO != 0 {
		goto d1
	}
	k = l0
	l = l1
	i = b
	n = 1133
	goto b
dU:
	ra = m.G5
	hz = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 1073741823 < hz {
		goto d2
	}
	rb = m.G5
	*(*int32)(unsafe.Add(a, uint32(rb))) = hz + 1
d2:
	rc = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = rc
	goto aT
dW:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto bp
	}
	q7 = m.G11
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_GivenExceptionMatches(m, hx, q8)
	a = m.M
	if q9 != 0 {
		goto d3
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hy
	e = l0
	f = l1
	d = b
	g = 1133
	h = hy
	goto a
bp:
	dN = Fn8967(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dN
	if dN != 0 {
		ak = dN
		goto dY
	}
	e = l0
	f = l1
	d = b
	g = 1133
	h = 0
	goto a
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dZ:
	rg = m.Env.PyObject_GetAttr(m, ak, hA)
	a = m.M
	dO = rg
	goto d0
d1:
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		goto bq
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hD
	if hD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	rh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rj
	rl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rm
	rn = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	if Q == 0 {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE + 1
d4:
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[124])))
	bk = m.Env.PyObject_VectorcallMethod(m, rp, b+64, int32(-2147483646), Q)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hF {
		goto br
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hG
	if hG != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hH {
		goto bs
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = hI
	if hI != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hJ {
		goto bt
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hK
	if hK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bt:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hL
	if bk == hL {
		goto m
	}
	hM = Fn9287(m, l0, bk, b+124)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hN {
		goto bu
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hO
	if hO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bu:
	if hM == 1 {
		goto d5
	}
	if hM != 0 {
		goto m
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	R = rq
	goto ab
d5:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b9 == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hP {
		goto ag
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hQ
	if hQ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ax = b
	goto g
c0:
	hR = 0
	hS = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hR <= hS {
		hT = hS
		goto c1
	}
	e = l0
	f = l1
	d = b
	g = 1135
	h = hR
	goto a
cT:
	hW = 0
	hX = m.Env.PyObject_IsTrue(m, bm)
	a = m.M
	if hW <= hX {
		hY = hX
		goto cU
	}
	e = l0
	f = l1
	d = b
	g = 1140
	h = hW
	goto a
r:
	dY = 0
	ig = m.Env.PyList_New(m, dY)
	a = m.M
	if ig != 0 {
		goto d6
	}
	e = l0
	f = l1
	d = b
	g = 1143
	h = dY
	goto a
cV:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto bv
	}
	rF = m.G11
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_GivenExceptionMatches(m, h2, rG)
	a = m.M
	if rH != 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = l0
	l = l1
	i = b
	n = 1141
	goto b
bv:
	dR = Fn8967(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dR
	if dR != 0 {
		cb = dR
		goto cX
	}
	k = l0
	l = l1
	i = b
	n = 1141
	goto b
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	dS = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h3 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = h3 + 1
d8:
	h4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < h4 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = h4 + 1
d9:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dS
	dU = 3
	dV = b + 64
	h5 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < h5 {
		cc = dV
		S = aG
		cd = dU
		goto Z
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = h6
	if h6 != 0 {
		cc = dV
		S = aG
		cd = dU
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	cc = dV
	S = aG
	cd = dU
	goto Z
cZ:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h8
	id = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < id {
		goto r
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ie
	if ie != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	goto r
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ig
	rL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rM = m.G5
	if rL != rM {
		goto ea
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ih = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	rN = m.G20
	if ih == rN {
		goto eb
	}
	rO = m.G21
	if ih != rO {
		goto ec
	}
eb:
	ii = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ii {
		ij = 0
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ii + 1
	ij = 0
ed:
	ja = bo
	jb = ij
	jc = 0
	goto aS
ea:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = il
	im = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[108])))
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[125])))
	rR = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, rQ, dZ, rR)
	a = m.M
	if bp == il {
		goto ee
	}
	in = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < in {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = in + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
	al = bp
eg:
	rV = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[126])))
	rW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(rW)+72))
	if ir == 0 {
		goto eh
	}
	rX = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, al, iq)
	a = m.M
	d1 = rX
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d1
	if d1 != 0 {
		goto ej
	}
	k = l0
	l = l1
	i = b
	n = 1154
	goto b
ec:
	ce = m.Env.PyObject_GetIter(m, bo)
	a = m.M
	if ce == 0 {
		e = l0
		f = l1
		d = b
		g = 1146
		h = dY
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(rP)+112))
	if ik != 0 {
		ja = ce
		jb = ik
		jc = -1
		goto aS
	}
	x = l0
	y = l1
	z = b
	A = 1146
	B = 0
	C = ce
	goto d
ee:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto bw
	}
	rS = m.G11
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_GivenExceptionMatches(m, io, rT)
	a = m.M
	if rU != 0 {
		goto ek
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ip
	e = l0
	f = l1
	d = b
	g = 1154
	h = ip
	goto a
bw:
	d0 = Fn8967(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d0
	if d0 == 0 {
		goto k
	}
	al = d0
	goto eg
ek:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eh:
	rY = m.Env.PyObject_GetAttr(m, al, iq)
	a = m.M
	d1 = rY
	goto ei
ej:
	is = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < is {
		goto bx
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = it
	if it != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	iu = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[127])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[128])))
	if iv < 1 {
		goto by
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if rZ != 32 {
		goto by
	}
	iw = m.G1
	ix = iv + -1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[128]))) = ix
	am = *(*int32)(unsafe.Add(a, uint32(iw+963908+ix<<2)+uint32(_consts[129])))
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(am))) = dh
	r0 = m.Env.PyObject_Init(m, am, cf)
	a = m.M
	m.Env.PyObject_GC_Track(m, am)
	a = m.M
	T = am
el:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = c
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iC {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iC + 1
em:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = d2
	iD = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < iD {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = iD + 1
en:
	r2 = m.G2
	bq = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[130])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[131])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[132])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[133])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[134])))
	aH = Fn9271(m, r3, r2+5621, r4, T, r5, r6, r7)
	a = m.M
	if aH == 0 {
		br = T
		goto ah
	}
	iE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iE {
		goto bz
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iF
	if iF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r8 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	r9 = m.G43
	if r8 == r9 {
		goto eo
	}
	cg = b + 64 | 4
	U = 0
	ch = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	sa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sb
	sc = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[135])))
	if an == 0 {
		goto k
	}
	iP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iP {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = iP + 1
ep:
	sd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bs = m.Env.PyObject_Vectorcall(m, sd, cg, ch, an)
	a = m.M
	if U == 0 {
		goto aj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iQ {
		goto aj
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iR
	if iR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iS {
		goto bA
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iT
	if iT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iU {
		goto bB
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iV
	if iV != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bB:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iW = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iW {
		goto bC
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = iX
	if iX != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bC:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iY
	if bs == iY {
		goto k
	}
	iZ = Fn9287(m, l0, bs, b+124)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i0 {
		goto bD
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i1
	if i1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bD:
	if iZ == 1 {
		goto eq
	}
	if iZ != 0 {
		goto k
	}
	se = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	V = se
	goto Y
eo:
	aI = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iL {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = iL + 1
er:
	iM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iM {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iM + 1
es:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d4
	d6 = 3
	d7 = b + 64
	iN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iN {
		cg = d7
		U = aI
		ch = d6
		goto ai
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = iO
	if iO != 0 {
		cg = d7
		U = aI
		ch = d6
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	cg = d7
	U = aI
	ch = d6
	goto ai
ah:
	iG = 1158
	iH = m.G1
	Fn8947(m, iH+32994, iG, iH+967)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iI {
		goto bE
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iJ
	if iJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bE:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iK
	e = l0
	f = l1
	d = b
	g = iG
	h = iK
	goto a
by:
	r1 = *(*int32)(unsafe.Add(a, uint32(cf)+152))
	iy = m.T0[r1].(func(*base.Module, int32, int32) int32)(m, cf, 0)
	a = m.M
	if iy != 0 {
		T = iy
		goto el
	}
	iz = m.G5
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < iA {
		br = iz
		goto ah
	}
	iB = m.G5
	*(*int32)(unsafe.Add(a, uint32(iB))) = iA + 1
	br = iB
	goto ah
eq:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i2 {
		goto ak
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i3
	if i3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ax = b
	goto g
cS:
	i6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i6 {
		goto bF
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i7
	if i7 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bF:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = sf
	i8 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < i8 {
		goto bG
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = i9
	if i9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto f
bH:
	ea = 1
	aJ = bu
	aK = co
	eb = cp
	ao = eg
	goto aO
t:
	j7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j7 {
		goto f
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j8
	if j8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto f
et:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
cQ:
	if ck != 0 {
		goto eu
	}
	sg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	sh = m.G20
	ji = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if sg != sh {
		goto ev
	}
	if ji <= ao {
		goto t
	}
	si = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(si+ao<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(ec)))
	if jj < 1073741824 {
		ee = ec
		jl = jj
		goto bI
	}
	cl = ec
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	jm = cl
	eg = ao + 1
ew:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = jm
	if cm == 0 {
		goto al
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jn {
		goto al
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jo
	if jo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	sj = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eh = sj
ex:
	W = *(*int32)(unsafe.Add(a, uint32(eh)))
	if W == 0 {
		goto ey
	}
	sk = m.G5
	if W != sk {
		goto ez
	}
ey:
	jp = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if jp != 0 {
		eh = jp
		goto ex
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = bt
	co = bt
	cp = bt
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	aL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	jv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jv {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jv + 1
eB:
	sp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sr
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	jw = m.Env.PyObject_VectorcallMethod(m, st, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jx {
		ei = jw
		goto eC
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jy
	if jy != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eD:
	su = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ei = su
eC:
	jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jz
	if ei == jz {
		goto bH
	}
	jA = Fn9287(m, l0, ei, b+124)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jB {
		goto bK
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = jC
	if jC != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if jA == 1 {
		goto eE
	}
	if jA != 0 {
		goto bH
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	er = jD
	aM = bu
	bv = q
	aN = co
	es = cp
	goto O
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	jt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jt {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jt + 1
eF:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cn
	ju = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ju {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ju + 1
eG:
	so = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	bu = so
	co = cn
	cp = W
	goto eA
eH:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto t
	}
	sl = m.G22
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = Fn8997(m, jq, sm)
	a = m.M
	if sn != 0 {
		goto et
	}
	jr = 0
	js = 1146
	if q != 0 {
		x = l0
		y = l1
		z = b
		A = js
		B = jr
		C = q
		goto d
	}
	e = l0
	f = l1
	d = b
	g = js
	h = jr
	goto a
eu:
	ef = m.T0[ck].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ef
	if ef == 0 {
		goto eH
	}
	jm = ef
	eg = ao
	goto ew
bI:
	*(*int32)(unsafe.Add(a, uint32(ee))) = jl + 1
	cl = ee
	goto bJ
ev:
	if ji <= ao {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(q+ao<<2+16)))
	jk = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jk {
		cl = ed
		goto bJ
	}
	ee = ed
	jl = jk
	goto bI
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eg
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cq == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jE {
		goto am
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jF
	if jF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ax = b
	goto g
q:
	Fn8949(m, l1, aK, eb, aJ)
	a = m.M
	j5 = 0
	j6 = 1148
	if q != 0 {
		x = l0
		y = l1
		z = b
		A = j6
		B = j5
		C = q
		goto d
	}
	e = l0
	f = l1
	d = b
	g = j6
	h = j5
	goto a
cR:
	sy = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+84))
	if -1 < sz {
		goto u
	}
	if -1 < jK {
		goto u
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if sA&1073741824 == 0 {
		goto u
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if sB&64 == 0 {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if el == 0 {
		goto eI
	}
	jL = *(*int32)(unsafe.Add(a, uint32(el)+8))
	if jL < 1 {
		goto q
	}
	em = el + 16
	jM = jL
eJ:
	sC = *(*int32)(unsafe.Add(a, uint32(em)))
	if sC == X {
		goto T
	}
	jN = jM + -1
	if jN == 0 {
		goto q
	}
	em = em + 4
	jM = jN
	goto eJ
u:
	sE = m.Env.PyErr_GivenExceptionMatches(m, ap, X)
	a = m.M
	eo = sE
	goto aP
eI:
	en = ap
eK:
	if en == 0 {
		goto eL
	}
	jO = *(*int32)(unsafe.Add(a, uint32(en)+128))
	if jO != X {
		en = jO
		goto eK
	}
	goto T
eL:
	sD = m.G14
	eo = base.B2i32(X == sD)
	goto aP
cP:
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eu {
		kn = eu
		goto eM
	}
	km = eu + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = km
	kn = km
eM:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	sH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if sH < 1 {
		eU = kn
		kU = ko
		goto bL
	}
	cv = ko
	ev = 0
eN:
	sI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(sI+ev<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kp {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kp + 1
eO:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ew
	if cw == 0 {
		goto an
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kq {
		goto an
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kr
	if kr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
an:
	r = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ex = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sJ = m.G20
	if ex == sJ {
		goto eP
	}
	sK = m.G21
	if ex != sK {
		goto eQ
	}
eP:
	ks = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ks {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ks + 1
eR:
	ey = r + 12
	ez = r + 16
	kt = r + 8
	ku = r + 4
	sL = m.G20
	kv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ex == sL {
		goto eS
	}
	if kv < 1 {
		ar = cv
		Z = r
		goto i
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	kw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if kw < 1073741824 {
		kA = kw
		eD = eA
		goto bM
	}
	kC = eA
	kD = 1
eT:
	eE = 1
	eF = kC
	aq = r
	eG = ey
	eH = ku
	eI = kt
	eJ = kD
	eK = ez
	eL = 0
bN:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eF
	if cx == 0 {
		goto ao
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kE {
		goto ao
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kF
	if kF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ao:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sO = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if eM < sO {
		goto eU
	}
	sP = m.Env.PyList_Append(m, bw, cy)
	a = m.M
	if sP == 0 {
		goto bO
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eW = aq
eW:
	k0 = 1168
	if v != 0 {
		x = l0
		y = l1
		z = b
		A = k0
		B = eW
		C = v
		goto d
	}
	e = l0
	f = l1
	d = b
	g = k0
	h = eW
	goto a
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eW = cB
	goto eW
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kU
	if 1073741823 < eU {
		goto bP
	}
	kV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kV
	if kV != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bP:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s2
	kW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kW {
		goto bQ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kX
	if kX != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s3 = m.G31
	if by == s3 {
		goto bR
	}
	s4 = m.G30
	if by == s4 {
		goto bR
	}
	s5 = m.G5
	if by != s5 {
		goto eY
	}
bR:
	s6 = m.G31
	mu = base.B2i32(by == s6)
	goto ay
eZ:
	s1 = *(*int32)(unsafe.Add(a, uint32(v)))
	eU = s1
	kU = ar
	goto bL
i:
	kR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kR {
		goto bS
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kS
	if kS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bS:
	kT = ev + 1
	s0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if kT < s0 {
		cv = ar
		ev = kT
		goto eN
	}
	goto eZ
bT:
	eT = 0
	kQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kQ == eT {
		ar = eT
		Z = cB
		goto i
	}
	sX = m.G22
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = Fn8997(m, kQ, sY)
	a = m.M
	if sZ == 0 {
		goto eX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ar = eT
	Z = cB
	goto i
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	x = l0
	y = l1
	z = b
	A = 1168
	B = E
	C = v
	goto d
bM:
	kB = 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kA + kB
	kC = eD
	kD = kB
	goto eT
eS:
	if kv < 1 {
		ar = cv
		Z = r
		goto i
	}
	sN = *(*int32)(unsafe.Add(a, uint32(ey)))
	eC = *(*int32)(unsafe.Add(a, uint32(sN)))
	ky = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ky <= 1073741823 {
		kA = ky
		eD = eC
		goto bM
	}
	kz = 1
	eE = kz
	eF = eC
	aq = r
	eG = ey
	eH = ku
	eI = kt
	eJ = kz
	eK = ez
	eL = 0
	goto bN
eQ:
	E = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if E == 0 {
		goto bU
	}
	sM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(sM)+112))
	if eB == 0 {
		goto bU
	}
	kx = m.T0[eB].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if kx == 0 {
		cB = E
		goto bT
	}
	eE = -1
	eF = kx
	aq = E
	eG = E + 12
	eH = E + 4
	eI = E + 8
	eJ = 0
	eK = E + 16
	eL = eB
	goto bN
bO:
	Y = eE
bV:
	if eJ == 0 {
		goto e0
	}
	sR = *(*int32)(unsafe.Add(a, uint32(eH)))
	sS = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(eI)))
	if sR != sS {
		goto e1
	}
	if Y < kH {
		goto e2
	}
	ar = 0
	Z = aq
	goto i
eU:
	kG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kG {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = kG + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = eM + 1
	sQ = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	*(*int32)(unsafe.Add(a, uint32(sQ+eM<<2))) = cy
	goto bO
bW:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kM
	if cz == 0 {
		goto ap
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kN {
		goto ap
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kO
	if kO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sU = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if sU <= eS {
		goto e4
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kP {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kP + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = eS + 1
	sV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(sV+eS<<2))) = cA
	Y = eR
	goto bV
e0:
	kL = m.T0[eL].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	if kL == 0 {
		cB = aq
		goto bT
	}
	eR = Y
	kM = kL
	goto bW
aq:
	eR = Y + 1
	kM = eQ
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(eP))) = kK + 1
	eQ = eP
	goto aq
e1:
	if Y < kH {
		goto e6
	}
	ar = 0
	Z = aq
	goto i
e2:
	sT = *(*int32)(unsafe.Add(a, uint32(eG)))
	eN = *(*int32)(unsafe.Add(a, uint32(sT+Y<<2)))
	kI = *(*int32)(unsafe.Add(a, uint32(eN)))
	if kI < 1073741824 {
		eP = eN
		kK = kI
		goto bX
	}
	eQ = eN
	goto aq
e6:
	eO = *(*int32)(unsafe.Add(a, uint32(eK+Y<<2)))
	kJ = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kJ {
		eQ = eO
		goto aq
	}
	eP = eO
	kK = kJ
	goto bX
e4:
	sW = m.Env.PyList_Append(m, bx, cA)
	a = m.M
	if sW == 0 {
		Y = eR
		goto bV
	}
	goto eV
eY:
	kY = 0
	kZ = m.Env.PyObject_IsTrue(m, by)
	a = m.M
	if kY <= kZ {
		mu = kZ
		goto ay
	}
	o = kY
	p = 1170
	goto c
cO:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cC == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lc = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lc {
		goto ar
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ld
	if ld != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ax = b
	goto g
aG:
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
	bF = ly
	goto p
cG:
	e0 = 1203
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto e7
	}
	e = l0
	f = l1
	d = b
	g = e0
	h = j
	goto a
e8:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eZ
	lo = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lo {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lo + 1
e9:
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	lp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lp {
		bD = bC
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lp + 1
	bD = bC
	goto aF
aE:
	if bB < 3 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	tj = m.G1
	tk = m.G25
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_Format(m, tl, tj+123429, b)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 1203
	h = j
	goto a
cF:
	lk = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lk == 2 {
		goto e8
	}
	bB = lk
	goto aE
fa:
	ll = 1203
	if !(0 <= bB) {
		e = l0
		f = l1
		d = b
		g = ll
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	lm = m.G1
	if bB == 1 {
		goto fb
	}
	ln = 30434
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lm + ln
	tn = m.G25
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, lm+59554, b+16)
	a = m.M
	e = l0
	f = l1
	d = b
	g = ll
	h = j
	goto a
fb:
	ln = 123923
	goto fc
e7:
	ls = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ls {
		goto bY
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lt
	if lt != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bY:
	tq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(tq)+112))
	e2 = m.T0[e1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e2
	if e2 == 0 {
		mo = 0
		goto az
	}
	bE = m.T0[e1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE == 0 {
		mo = 1
		goto az
	}
	lu = 0
	tr = m.T0[e1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ts = Fn9332(m, tr, 2)
	a = m.M
	if !(lu <= ts) {
		x = l0
		y = l1
		z = b
		A = 1203
		B = lu
		C = s
		goto d
	}
	lv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lv {
		bF = bE
		goto p
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lw
	if lw != 0 {
		bF = bE
		goto p
	}
	lx = s
	ly = bE
	goto aG
cJ:
	tx = m.Env.PyObject_GetAttr(m, e4, lz)
	a = m.M
	w = tx
	goto cK
cL:
	lD = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= lD {
		lG = lD
		goto aB
	}
	e = l0
	f = l1
	d = b
	g = lB
	h = w
	goto a
o:
	cI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cI != 0 {
		goto fd
	}
	e = l0
	f = l1
	d = b
	g = 1213
	h = 0
	goto a
cE:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = lM
	lP = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lP {
		goto bZ
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lQ
	if lQ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bZ:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lR
	lS = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[108])))
	e6 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[137])))
	tF = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, tE, e6, tF)
	a = m.M
	if bG == lR {
		goto fe
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lT {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = lT + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	cE = bG
fg:
	tJ = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[138])))
	tK = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(tK)+72))
	if lW == 0 {
		goto fh
	}
	tL = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, cE, lV)
	a = m.M
	I = tL
fi:
	lX = 1211
	if I != 0 {
		goto fj
	}
	e = l0
	f = l1
	d = b
	g = lX
	h = 0
	goto a
fe:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU == 0 {
		goto b0
	}
	tG = m.G11
	tH = *(*int32)(unsafe.Add(a, uint32(tG)))
	tI = m.Env.PyErr_GivenExceptionMatches(m, lU, tH)
	a = m.M
	if tI != 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = l0
	l = l1
	i = b
	n = 1211
	goto b
b0:
	e7 = Fn8967(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e7
	if e7 != 0 {
		cE = e7
		goto fg
	}
	k = l0
	l = l1
	i = b
	n = 1211
	goto b
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
fh:
	tM = m.Env.PyObject_GetAttr(m, cE, lV)
	a = m.M
	I = tM
	goto fi
fj:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lY = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lY {
		goto b1
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lZ
	if lZ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	tN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	tO = m.G43
	if tN == tO {
		goto fl
	}
	bH = I
	l7 = b + 64 | 4
	l8 = -2147483642
	l9 = 0
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l9
	tP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tR
	tS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tT
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tV
	ma = 0
	cG = Fn8957(m, bH, l7, l8, ma)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cH == ma {
		goto as
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mb {
		goto as
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mc
	if mc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
as:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = md
	me = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < me {
		goto b2
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mf
	if mf != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
b2:
	if cG == 0 {
		e = l0
		f = l1
		d = b
		g = lX
		h = md
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mg {
		goto o
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mh
	if mh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	goto o
fl:
	cF = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	e9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	l3 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < l3 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = l3 + 1
fn:
	l4 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < l4 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = l4 + 1
fo:
	l5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < l5 {
		goto b3
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = l6
	if l6 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b3:
	bH = e9
	l7 = b + 64
	l8 = 7
	l9 = cF
	goto fm
fd:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mi = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < mi {
		mj = fa
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = mi + 1
	tW = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mj = tW
fp:
	*(*int32)(unsafe.Add(a, uint32(cI)+16)) = mj
	fb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mk = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mk {
		ml = fb
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = mk + 1
	tX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ml = tX
fq:
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = ml
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI
	if cJ == 0 {
		aw = l0
		a1 = b
		goto h
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < mm {
		aw = l0
		a1 = b
		goto h
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = mn
	if mn != 0 {
		aw = l0
		a1 = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	aw = l0
	a1 = b
	goto h
cB:
	mt = 123923
	goto cC
b4:
	cZ = 0
	Fn8996(m, nR, cZ, cZ, cZ)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nS = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < nS {
		goto b5
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = nT
	if nT != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	o = cZ
	p = 1173
	goto c
b6:
	cY = 0
	Fn8996(m, nO, cY, cY, cY)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nP = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < nP {
		goto b7
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = nQ
	if nQ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	o = cY
	p = 1178
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	o = G
	p = K
	goto c
cz:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cK
	mA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < mA {
		bK = cK
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = mA + 1
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = t8
fr:
	mB = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if mB != -1 {
		goto fs
	}
	o = 0
	p = 1172
	goto c
cA:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fc
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t4
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t6
	mv = Fn8957(m, bJ, b+68, -2147483646, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mw {
		fd = mv
		goto ft
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mx
	if mx != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
fu:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fd = t7
ft:
	if fd == 0 {
		o = fc
		p = bI
		goto c
	}
	aO = 0
	Fn8996(m, fd, aO, aO, aO)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+120))
	my = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < my {
		G = aO
		K = bI
		goto e
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = mz
	if mz != 0 {
		G = aO
		K = bI
		goto e
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	G = aO
	K = bI
	goto e
fs:
	mC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mC {
		goto b8
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mD
	if mD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mE = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	if mB != 1 {
		goto fv
	}
	if mE == 0 {
		goto fw
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(t9)))
	mF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mF {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = mF + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	nR = cM
	goto b4
fv:
	if mE == 0 {
		goto fy
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	J = *(*int32)(unsafe.Add(a, uint32(ua)))
	mH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mH {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = mH + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	ub = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uc = m.G17
	if ub != uc {
		goto fA
	}
	mI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mI {
		fi = J
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = mI + 1
	fi = J
b9:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < mM {
		goto ca
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mN
	if mN != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	mO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[141])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[142])))
	if mP < 1 {
		goto cb
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if uh != 20 {
		goto cb
	}
	mQ = m.G1
	mR = mP + -1
	*(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[142]))) = mR
	aQ = *(*int32)(unsafe.Add(a, uint32(mQ+963908+mR<<2)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = 0
	oH = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = oH
	*(*int64)(unsafe.Add(a, uint32(aQ))) = oH
	ui = m.Env.PyObject_Init(m, aQ, cP)
	a = m.M
	m.Env.PyObject_GC_Track(m, aQ)
	a = m.M
	aa = aQ
fB:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = c
	mW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mW {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mW + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = fk
	mX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < mX {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = mX + 1
fD:
	uk = m.G2
	bL = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[130])))
	um = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[144])))
	un = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[132])))
	uo = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[133])))
	up = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[134])))
	D = Fn9271(m, ul, uk+5622, um, aa, un, uo, up)
	a = m.M
	if D == 0 {
		bM = aa
		goto at
	}
	mY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mY {
		goto cc
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mZ
	if mZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cc:
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	ur = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(ur)
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	if uq == fl {
		goto fE
	}
	m0 = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[145])))
	ut = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uu = m.G25
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	if ut == us {
		goto fF
	}
	m1 = 61832
fG:
	m.Env.PyErr_SetString(m, uv, m0+m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bQ = fl
	bR = 1177
	bS = D
	goto j
fw:
	mG = 0
	ff = Fn9269(m, cL, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ff
	if ff != 0 {
		nR = ff
		goto b4
	}
	o = mG
	p = 1173
	goto c
fy:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ue
	uf = m.G77
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	fg = Fn8957(m, ug, b+68, -2147483647, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	cO = 1185
	if fg == cN {
		o = cN
		p = cO
		goto c
	}
	aP = 0
	Fn8996(m, fg, aP, aP, aP)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mK = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < mK {
		G = aP
		K = cO
		goto e
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = mL
	if mL != 0 {
		G = aP
		K = cO
		goto e
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	G = aP
	K = cO
	goto e
fA:
	mJ = m.Env.PyObject_Str(m, J)
	a = m.M
	if mJ != 0 {
		fi = mJ
		goto b9
	}
	o = 0
	p = 1176
	goto c
fE:
	cR = 0
	uw = m.G5
	ux = Fn8983(m, D, uw, b+64, cR)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(cR)
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = m5
	m6 = 1177
	if m5 == cR {
		bQ = cR
		bR = m6
		bS = D
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < m7 {
		goto cd
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = m8
	if m8 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cd:
	uy = m.G31
	aR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if uy == aR {
		goto ce
	}
	uz = m.G30
	if aR == uz {
		goto ce
	}
	uA = m.G5
	if aR != uA {
		goto fH
	}
ce:
	uB = m.G31
	na = base.B2i32(aR != uB)
	cT = aR
fI:
	nb = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nb {
		goto cf
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nc
	if nc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if na != 0 {
		goto fJ
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uD = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if uD == 0 {
		goto fK
	}
	uE = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(uE)))
	nd = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nd {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = nd + 1
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	nO = cU
	goto b6
at:
	cQ = 1177
	m2 = m.G1
	Fn8947(m, m2+32994, cQ, m2+967)
	a = m.M
	fm = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < m3 {
		o = fm
		p = cQ
		goto c
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = m4
	if m4 != 0 {
		o = fm
		p = cQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	o = fm
	p = cQ
	goto c
cb:
	uj = *(*int32)(unsafe.Add(a, uint32(cP)+152))
	mS = m.T0[uj].(func(*base.Module, int32, int32) int32)(m, cP, 0)
	a = m.M
	if mS != 0 {
		aa = mS
		goto fB
	}
	mT = m.G5
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < mU {
		bM = mT
		goto at
	}
	mV = m.G5
	*(*int32)(unsafe.Add(a, uint32(mV))) = mU + 1
	bM = mV
	goto at
fF:
	m1 = 61860
	goto fG
fH:
	cS = 0
	m9 = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if m9 < cS {
		aW = cS
		aX = cS
		fw = m6
		aY = cS
		goto z
	}
	uC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	na = base.B2i32(m9 == 0)
	cT = uC
	goto fI
fJ:
	uF = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	nf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nf {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = nf + 1
fM:
	ng = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[147])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[148])))
	if nh < 1 {
		goto cg
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if uG != 16 {
		goto cg
	}
	ni = m.G1
	nj = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[148]))) = nj
	bN = *(*int32)(unsafe.Add(a, uint32(ni+963908+nj<<2)+uint32(_consts[149])))
	oI = 0
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = oI
	*(*int64)(unsafe.Add(a, uint32(bN))) = oI
	uH = m.Env.PyObject_Init(m, bN, cV)
	a = m.M
	m.Env.PyObject_GC_Track(m, bN)
	a = m.M
	av = bN
fN:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fp
	no = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < no {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = no + 1
fO:
	uJ = m.G2
	bO = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[130])))
	uL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[150])))
	uM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[132])))
	uN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[133])))
	uO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[134])))
	F = Fn9271(m, uK, uJ+5623, uL, av, uM, uN, uO)
	a = m.M
	if F == 0 {
		bP = av
		goto au
	}
	np = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < np {
		goto ch
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nq
	if nq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(F)+60)))
	uQ = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(uQ)
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fq
	if uP == fq {
		goto fP
	}
	nr = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[145])))
	uS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uT = m.G25
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	if uS == uR {
		goto fQ
	}
	ns = 61832
fR:
	m.Env.PyErr_SetString(m, uU, nr+ns)
	a = m.M
	o = fq
	p = 1182
	goto c
fK:
	ne = 0
	fo = Fn9269(m, fn, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	if fo != 0 {
		nO = fo
		goto b6
	}
	o = ne
	p = 1178
	goto c
fP:
	cW = 0
	uV = m.G5
	uW = Fn8983(m, F, uV, b+64, cW)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(cW)
	ny = 1182
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS != 0 {
		goto fS
	}
	bQ = 0
	bR = ny
	bS = cW
	goto j
au:
	nt = 1182
	nu = m.G1
	Fn8947(m, nu+32994, nt, nu+967)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nv {
		goto ci
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = nw
	if nw != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ci:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nx
	o = nx
	p = nt
	goto c
cg:
	uI = *(*int32)(unsafe.Add(a, uint32(cV)+152))
	nk = m.T0[uI].(func(*base.Module, int32, int32) int32)(m, cV, 0)
	a = m.M
	if nk != 0 {
		av = nk
		goto fN
	}
	nl = m.G5
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < nm {
		bP = nl
		goto au
	}
	nn = m.G5
	*(*int32)(unsafe.Add(a, uint32(nn))) = nm + 1
	bP = nn
	goto au
fQ:
	ns = 61860
	goto fR
fS:
	nz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nz {
		goto cj
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nA
	if nA != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cj:
	uX = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[151])))
	aT = m.Env.PyUnicode_Join(m, uY, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	if aT == 0 {
		bQ = aS
		bR = ny
		bS = cW
		goto j
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nB {
		goto ck
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nC
	if nC != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	ab = m.Env.PyObject_VectorcallMethod(m, u0, b+64, int32(-2147483646), int32(0))
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nD {
		goto cl
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nE
	if nE != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	nF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nF {
		goto cm
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nG
	if nG != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cm:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	aU = 1181
	if ab == cX {
		o = cX
		p = aU
		goto c
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u1 = m.G17
	if nH == u1 {
		goto fT
	}
	u2 = m.G5
	if ab != u2 {
		nI = m.G1
		u3 = *(*int32)(unsafe.Add(a, uint32(nH)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI + 30500
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = u3
		u4 = m.G10
		u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
		u6 = m.Env.PyErr_Format(m, u5, nI+30205, b+48)
		a = m.M
		aW = cX
		aX = ab
		fw = aU
		aY = 0
		goto z
	}
fT:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	u7 = m.G67
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	nJ = Fn8957(m, u8, b+68, -2147483647, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nK {
		fs = nJ
		goto fU
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nL
	if nL != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
fV:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fs = u9
fU:
	if fs == 0 {
		o = fr
		p = aU
		goto c
	}
	aV = 0
	Fn8996(m, fs, aV, aV, aV)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+120))
	nM = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < nM {
		G = aV
		K = aU
		goto e
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nN
	if nN != 0 {
		G = aV
		K = aU
		goto e
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	G = aV
	K = aU
	goto e
cw:
	fy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < oc {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = oc + 1
fW:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bT != 0 {
		goto fX
	}
	fz = 0
cn:
	bU = fy
	of = L
	bV = fz
	goto cx
fX:
	od = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < od {
		fz = bT
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = od + 1
	fz = bT
	goto cn
}
