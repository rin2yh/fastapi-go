//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p4"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8315(m *base.Module, l0 int32) int32 {
	a := m.M
	var rD, b, gr, gs, rE, ee, rF, cD, gt, gu, rG, rH, rI, gv, ak, rJ int32
	var rK, ef, eg, gw, gx, gy, gz, cE, bR, gA, gB, gC, c, gD, gE, gF int32
	var gG, rL, rM, rN, rO, gH, gI, gJ, gK, rP, gL, rQ, gM, rR, rS, B int32
	var gN, gO, rT, eh, rU, cF, gP, gQ, rV, rW, rX, gR, al, rY, gS, rZ int32
	var gT, r0, r1, am, ei, ej, gU, gV, r2, r3, ek, el, gW, gX, gY, gZ int32
	var g0, cG, bS, g1, r4, r5, W, g2, g3, g4, g5, r6, r7, g6, dB, g7 int32
	var r8, g8, r9, sa, sb, g9, dC, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, em, bg, hl, sc, en, sd, cH, hm, hn, se, sf, sg, ho, bh int32
	var hp, hq, hr, hs, ht, hu, hv, hw, sh, eo, si, cI, hx, hy, sj, sk int32
	var sl, hz, an, sm, sn, ep, eq, hA, hB, hC, hD, cJ, hE, bT, hF, t int32
	var hG, hH, hI, hJ, er, hK, so, sp, hL, hM, dD, hN, sq, hO, es, hP int32
	var hQ, cK, sr, ss, st, su, et, hR, hS, hT, sv, sw, sx, dE, hU, eu int32
	var hV, ev, hW, hX, cL, cM, hY, hZ, L, h0, h1, sy, ew, bi, cN, h2 int32
	var sz, sA, h3, h4, h5, h6, h7, h8, C, D, h9, ia, sB, sC, ib, dF int32
	var ic, sD, sE, sF, sG, id, dG, ie, ig, sH, sI, sJ, sK, ih, ii, sL int32
	var ij, sM, ik, sN, sO, X, il, sP, ex, sQ, cO, im, in, sR, sS, sT int32
	var io, ao, sU, ip, sV, iq, sW, sX, ap, ey, ir, is, sY, sZ, ez, eA int32
	var it, iu, iv, iw, cP, bU, ix, iy, s0, s1, bV, iz, iA, iB, iC, iD int32
	var s2, iE, iF, iG, iH, iI, l, s3, eB, iJ, s4, s5, iK, E, e, d int32
	var s6, s7, s8, iL, s9, iM, iN, iO, iP, y, iQ, ta, iR, tb, tc, td int32
	var te, cQ, eC, iS, iT, tf, iU, tg, th, ti, tj, tk, iV, tl, iW, tm int32
	var cR, iX, tn, iY, dH, iZ, i0, i1, bj, i2, to, eD, tp, cS, i3, i4 int32
	var tq, tr, ts, i5, bk, i6, i7, i8, i9, ja, jb, jc, bW, bX, jd, je int32
	var jf, jg, jh, ji, jj, tt, tu, tv, tw, tx, ty, tz, dI, jk, jl, jm int32
	var jn, tA, tB, Y, jo, jp, tC, tD, tE, tF, jq, jr, js, jt, ju, tG int32
	var jv, tH, jw, tI, tJ, N, jx, tK, eE, tL, cT, jy, jz, tM, tN, tO int32
	var jA, aq, tP, jB, tQ, jC, tR, tS, T, jD, jE, jF, tT, bY, jG, tU int32
	var tV, jH, aF, jI, jJ, jK, tW, tX, tY, tZ, eF, eG, jL, jM, jN, jO int32
	var jP, cU, bZ, jQ, b0, jR, jS, jT, jU, jV, jW, t0, jX, jY, jZ, j0 int32
	var j1, t1, t2, aG, t3, t4, eH, eI, j2, j3, j4, j5, cV, j6, eJ, j7 int32
	var t5, t6, b1, j8, j9, t7, ka, kb, t8, t9, kc, kd, aH, ua, ke, ub int32
	var kf, uc, ud, kg, kh, ki, kj, kk, ue, eK, uf, cW, kl, km, ug, uh int32
	var ui, kn, ar, uj, uk, eL, eM, ko, kp, kq, kr, cX, ks, b2, kt, ul int32
	var um, Z, ku, kv, kw, kx, un, uo, ky, dJ, kz, up, kA, uq, ur, us int32
	var eN, dK, kB, kC, kD, kE, kF, ut, kG, kH, eO, bl, kI, uu, eP, uv int32
	var cY, kJ, kK, uw, ux, uy, kL, bm, kM, kN, kO, kP, kQ, kR, kS, uz int32
	var uA, aI, uB, uC, eQ, eR, kT, kU, kV, kW, kX, cZ, eS, kY, u, kZ int32
	var k0, k1, uD, uE, k2, k3, dL, k4, uF, k5, eT, k6, k7, c0, uG, uH int32
	var uI, uJ, eU, k8, k9, la, uK, uL, uM, dM, lb, eV, lc, eW, ld, le int32
	var c1, c2, lf, lg, O, lh, li, uN, eX, bn, c3, lj, uO, uP, lk, ll int32
	var lm, ln, lo, b3, bo, lp, lq, uQ, p, q, uR, uS, uT, lr, uU, ls int32
	var lt, dN, z, uV, lu, uW, uX, uY, uZ, c4, eY, lv, lw, u0, lx, u1 int32
	var u2, u3, u4, u5, ly, u6, lz, u7, c5, lA, lB, u8, lC, dO, lD, lE int32
	var u9, va, b4, vb, lF, vc, lG, vd, ve, b5, lH, lI, vf, vg, lJ, vh int32
	var lK, vi, vj, aa, eZ, e0, vk, vl, aJ, vm, lL, vn, lM, vo, vp, as int32
	var lN, lO, vq, vr, e1, e2, lP, lQ, lR, lS, lT, c6, e3, lU, vs, vt int32
	var b6, lV, lW, vu, lX, lY, lZ, l1, vv, l2, l3, vw, vx, b7, l4, l5 int32
	var vy, l6, l7, l8, l9, ma, vz, vA, vB, vC, vD, vE, vF, s, mb, mc int32
	var vG, vH, vI, vJ, md, me, dP, bp, vK, vL, b8, mf, mg, mh, mi, mj int32
	var mk, ml, vM, vN, aK, vO, vP, e4, e5, mm, mn, mo, mp, c7, e6, mq int32
	var mr, v, ms, mt, mu, vQ, vR, mv, mw, dQ, mx, vS, my, e7, mz, mA int32
	var c8, vT, vU, vV, vW, e8, mB, mC, mD, vX, vY, vZ, dR, mE, e9, mF int32
	var mG, mH, fa, c9, da, mI, mJ, P, mK, mL, v0, fb, bq, db, mM, v1 int32
	var v2, mN, mO, mP, mQ, mR, br, b9, mS, mT, v3, A, r, v4, v5, v6 int32
	var v7, mU, mV, v8, mW, v9, mX, wa, wb, ca, mY, mZ, wc, wd, m0, we int32
	var m1, wf, wg, ab, dS, m2, wh, wi, aL, wj, m3, wk, m4, wl, wm, at int32
	var m5, m6, wn, wo, fc, fd, m7, m8, m9, na, fe, dc, nb, nc, wp, wq int32
	var cb, nd, ne, nf, wr, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq int32
	var ws, ff, nr, wt, wu, dT, ns, nt, fg, fh, nu, fi, dU, bs, nv, fj int32
	var nw, fk, fl, dd, o, n, wv, ww, wx, nx, wy, ny, nz, fm, bt, nA int32
	var wz, fn, wA, de, nB, nC, wB, wC, wD, nD, bu, nE, nF, nG, nH, nI int32
	var nJ, nK, cc, cd, nL, nM, nN, nO, nP, nQ, nR, wE, wF, wG, wH, wI int32
	var wJ, wK, dV, nS, nT, nU, nV, wL, wM, ac, wN, wO, wP, wQ, nW, nX int32
	var nY, nZ, n0, wR, n1, wS, n2, wT, wU, U, wV, wW, aM, wX, n3, wY int32
	var n4, wZ, w0, V, n5, n6, w1, dW, n7, n8, w2, w3, aN, n9, w4, w5 int32
	var w6, w7, fo, fp, oa, ob, oc, od, fq, oe, df, of, ce, og, oh, oi int32
	var oj, w8, ok, ol, om, on, oo, w9, xa, aO, xb, xc, fr, fs, op, oq int32
	var or, os, dg, ft, ot, ou, xd, xe, cf, ov, ow, xf, ox, oy, xg, xh int32
	var oz, oA, aP, xi, oB, xj, oC, xk, xl, oD, oE, oF, oG, oH, xm, xn int32
	var aQ, xo, xp, fu, fv, oI, oJ, oK, oL, dh, fw, oM, oN, xq, xr, cg int32
	var oO, oP, xs, oQ, oR, oS, xt, oT, oU, dX, bv, oV, xu, xv, ch, di int32
	var dj, dk, oW, oX, fx, fy, fz, fA, oY, oZ, o0, o1, o2, xw, xx, aR int32
	var xy, xz, fB, fC, o3, o4, o5, o6, dl, fD, o7, o8, w, o9, pa, pb int32
	var xA, xB, pc, pd, dY, pe, xC, pf, fE, pg, ph, dm, xD, xE, xF, xG int32
	var fF, pi, pj, pk, xH, xI, xJ, dZ, pl, fG, pm, pn, fH, po, dn, do int32
	var pp, pq, Q, pr, ps, xK, fI, aS, dp, pt, xL, xM, pu, pv, pw, px int32
	var py, ci, bw, pz, pA, xN, x, R, xO, xP, xQ, xR, pB, pC, xS, pD int32
	var xT, pE, xU, xV, au, xW, xX, aT, xY, pF, xZ, pG, x0, x1, av, pH int32
	var pI, x2, x3, fJ, fK, pJ, pK, pL, pM, fL, pN, dq, pO, x4, x5, cj int32
	var pP, pQ, x6, pR, pS, pT, pU, pV, x7, x8, aU, x9, ya, fM, fN, pW int32
	var pX, pY, pZ, dr, p0, fO, p1, yb, yc, ck, p2, p3, yd, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, fP, ye, qc, qd, yf, yg, yh, qe, qf, qg, qh int32
	var qi, qj, qk, ql, qm, qn, qo, S, ds, dt, du, fQ, fR, fS, fT, fU int32
	var fV, fW, qp, qq, qr, qs, yi, qt, qu, yj, yk, yl, fX, qv, qw, ym int32
	var yn, aV, yo, yp, fY, fZ, qx, qy, qz, qA, dv, qB, f0, qC, yq, yr int32
	var cl, qD, qE, ys, qF, qG, qH, qI, f1, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, yt, qT, qU, yu, yv, yw, f2, f3, f4, f5, f6, f7, qV int32
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, yx int32
	var yy, yz, yA, bx, by, bz, bA, bB, f8, f9, ga, gb, gc, rb, rc, rd int32
	var re, rf, rg, yB, rh, ri, yC, yD, yE, rj, d0, dw, dx, dy, gd, ge int32
	var gf, gg, gh, F, G, H, I, J, K, ad, ae, af, ag, ah, ai, aj int32
	var rk, d1, d2, cm, d3, d4, d5, d6, d7, d8, rl, rm, gi, gj, gk, gl int32
	var gm, gn, gp, gq, aW, aX, aY, aZ, a0, a1, a2, a3, rn, ro, bC, bD int32
	var bE, bF, bG, bH, bI, aw, ax, ay, az, aA, aB, aC, aD, aE, rp, rq int32
	var cn, co, cp, cq, cr, cs, ct, cu, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var rr, rs, a4, a5, a6, a7, a8, a9, ba, rt, ru, g, h, i, f, j int32
	var k, rv, yF, cv, cw, cx, dz, cy, dA, cz, rw, bb, bc, bd, be, bf int32
	var rx, ry, rz, rA, cA, cB, cC, d9, ea, eb, rB, rC, ec, ed int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = su, sx, tx, uJ, uM, vD, vW, vZ, wI, xG, xJ, yh, yl, yw, yA, yE
	rD = m.G0
	b = rD - 272
	m.G0 = b
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gr {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gr + 1
de:
	gs = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[0])))
	ee = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[1])))
	rF = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rE, ee, rF)
	a = m.M
	if cD == 0 {
		goto df
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gt {
		ak = cD
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gt + 1
	ak = cD
ae:
	rJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rK = m.G43
	if rJ == rK {
		goto dg
	}
	cE = ak
	bR = 0
	gA = b + 264
	gB = -2147483648
dh:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bR
	c = Fn7958(m, cE, gA, gB)
	a = m.M
	if bR == gC {
		goto I
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gD {
		goto I
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gE
	if gE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
I:
	gF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gF {
		goto af
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = gG
	if gG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
af:
	if c == 0 {
		goto J
	}
	rL = m.G31
	if l0 == rL {
		goto ag
	}
	rM = m.G30
	if l0 == rM {
		goto ag
	}
	rN = m.G5
	if l0 != rN {
		goto di
	}
ag:
	rO = m.G31
	gK = base.B2i32(l0 == rO)
dj:
	if gK != 0 {
		goto dk
	}
	rP = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[2])))
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(rQ)+72))
	if gM == 0 {
		goto dl
	}
	rR = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, c, gL)
	a = m.M
	B = rR
dm:
	if B != 0 {
		goto dn
	}
	gN = 0
	g = l0
	h = b
	i = gN
	f = c
	j = 2240
	k = gN
a:
	rv = m.G1
	Fn7966(m, rv+42223, j, rv+1698)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(f)))
	cv = g
	cw = h
	cx = 0
	dz = yF
	cy = i
	dA = f
	cz = k
K:
	if 1073741823 < dz {
		bb = cv
		bc = cw
		bd = cx
		be = cy
		bf = cz
		goto q
	}
	rw = dz + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = rw
	if rw != 0 {
		bb = cv
		bc = cw
		bd = cx
		be = cy
		bf = cz
		goto q
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	bb = cv
	bc = cw
	bd = cx
	be = cy
	bf = cz
q:
	if bf == 0 {
		goto L
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < rx {
		goto L
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ry
	if ry != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
L:
	if be == 0 {
		cA = bb
		cB = bc
		cC = bd
		goto r
	}
	rz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < rz {
		cA = bb
		cB = bc
		cC = bd
		goto r
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = rA
	if rA != 0 {
		cA = bb
		cB = bc
		cC = bd
		goto r
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	cA = bb
	cB = bc
	cC = bd
r:
	if cA == 0 {
		ec = cB
		ed = cC
		goto M
	}
	d9 = cA
	ea = cB
	eb = cC
do:
	rB = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < rB {
		ec = ea
		ed = eb
		goto M
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = rC
	if rC != 0 {
		ec = ea
		ed = eb
		goto M
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	ec = ea
	ed = eb
M:
	m.G0 = ec + 272
	return ed
J:
	gJ = m.G1
	Fn7966(m, gJ+42223, 2238, gJ+1698)
	a = m.M
	d9 = l0
	ea = b
	eb = 0
	goto do
df:
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu == 0 {
		goto dp
	}
	rG = m.G11
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = m.Env.PyErr_GivenExceptionMatches(m, gu, rH)
	a = m.M
	if rI == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	gv = Fn7969(m, ee)
	a = m.M
	if gv == 0 {
		goto J
	}
	ak = gv
	goto ae
dg:
	ef = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gw {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = gw + 1
dq:
	gx = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gx {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gx + 1
dr:
	gy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gy {
		goto ah
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gz
	if gz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	cE = ef
	bR = eg
	gA = b + 260
	gB = 1
	goto dh
di:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if gH <= gI {
		gK = gI
		goto dj
	}
	g = l0
	h = b
	i = gH
	f = c
	j = 2239
	k = 0
	goto a
i:
	if a9 != 0 {
		goto ds
	}
	g = a4
	h = a5
	i = ba
	f = a6
	j = a7
	k = a8
	goto a
j:
	rr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rr {
		a4 = bJ
		a5 = bK
		a6 = bL
		a7 = bM
		a8 = bN
		a9 = bP
		ba = bQ
		goto i
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rs
	if rs != 0 {
		a4 = bJ
		a5 = bK
		a6 = bL
		a7 = bM
		a8 = bN
		a9 = bP
		ba = bQ
		goto i
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	a4 = bJ
	a5 = bK
	a6 = bL
	a7 = bM
	a8 = bN
	a9 = bP
	ba = bQ
	goto i
k:
	if cs == 0 {
		a4 = cn
		a5 = co
		a6 = cp
		a7 = cq
		a8 = cr
		a9 = ct
		ba = cu
		goto i
	}
	bJ = cn
	bK = co
	bL = cp
	bM = cq
	bN = cr
	bO = cs
	bP = ct
	bQ = cu
	goto j
e:
	rp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rp {
		cn = aw
		co = ax
		cp = az
		cq = aA
		cr = aB
		cs = aC
		ct = aD
		cu = aE
		goto k
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = rq
	if rq != 0 {
		cn = aw
		co = ax
		cp = az
		cq = aA
		cr = aB
		cs = aC
		ct = aD
		cu = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	cn = aw
	co = ax
	cp = az
	cq = aA
	cr = aB
	cs = aC
	ct = aD
	cu = aE
	goto k
g:
	if bD == 0 {
		cn = bC
		co = b
		cp = c
		cq = bE
		cr = bF
		cs = bG
		ct = bH
		cu = bI
		goto k
	}
	aw = bC
	ax = b
	ay = bD
	az = c
	aA = bE
	aB = bF
	aC = bG
	aD = bH
	aE = bI
	goto e
h:
	rn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < rn {
		bC = aW
		bD = aX
		bE = aZ
		bF = a0
		bG = a1
		bH = a2
		bI = a3
		goto g
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ro
	if ro != 0 {
		bC = aW
		bD = aX
		bE = aZ
		bF = a0
		bG = a1
		bH = a2
		bI = a3
		goto g
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	bC = aW
	bD = aX
	bE = aZ
	bF = a0
	bG = a1
	bH = a2
	bI = a3
	goto g
ai:
	if gk == 0 {
		bC = gi
		bD = gj
		bE = gl
		bF = gm
		bG = gn
		bH = gp
		bI = gq
		goto g
	}
	aW = gi
	aX = gj
	aY = gk
	aZ = gl
	a0 = gm
	a1 = gn
	a2 = gp
	a3 = gq
	goto h
s:
	rl = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < rl {
		goto aj
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = rm
	if rm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aj:
	gi = d1
	gj = d2
	gk = d5
	gl = d6
	gm = d8
	gn = d7
	gp = d4
	gq = d3
	goto ai
d:
	rk = 0
	d1 = ad
	d2 = ae
	cm = af
	d3 = ag
	d4 = rk
	d5 = ah
	d6 = ai
	d7 = rk
	d8 = aj
	goto s
b:
	ad = F
	ae = 0
	af = G
	ag = H
	ah = I
	ai = J
	aj = K
	goto d
N:
	F = gd
	G = ge
	H = gf
	I = 0
	J = gg
	K = gh
	goto b
l:
	gd = l0
	ge = dw
	gf = 0
	gg = dx
	gh = dy
	goto N
ak:
	dw = B
	dx = 2240
	dy = 0
	goto l
al:
	d0 = 0
	aw = l0
	ax = b
	ay = bg
	az = c
	aA = 2243
	aB = d0
	aC = d0
	aD = d0
	aE = d0
	goto e
am:
	g = l0
	h = b
	i = rj
	f = c
	j = 2244
	k = 0
	goto a
an:
	rj = 0
	goto am
ao:
	rf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rf {
		goto ap
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rg
	if rg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ap:
	yB = Fn8220(m)
	a = m.M
	if yB != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = re
	rh = m.G1
	if bi != 0 {
		goto du
	}
	ri = 24710
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = rh + ri
	yC = m.G25
	yD = *(*int32)(unsafe.Add(a, uint32(yC)))
	yE = m.Env.PyErr_Format(m, yD, rh+49421, b+240)
	a = m.M
dt:
	a4 = l0
	a5 = b
	a6 = c
	a7 = 2244
	a8 = 0
	a9 = bi
	ba = 0
	goto i
aq:
	g = C
	h = b
	i = rc
	f = c
	j = rd
	k = D
	goto a
ar:
	rc = 0
	rd = rb
	goto aq
as:
	rb = 2245
	goto ar
at:
	gd = C
	ge = X
	gf = 0
	gg = 2247
	gh = D
	goto N
O:
	bC = f8
	bD = f9
	bE = ga
	bF = gb
	bG = 0
	bH = gc
	bI = d
	goto g
f:
	aw = bx
	ax = b
	ay = by
	az = c
	aA = bz
	aB = bA
	aC = bB
	aD = 0
	aE = d
	goto e
au:
	bx = e
	by = bj
	bz = 2250
	bA = l
	bB = 0
	goto f
av:
	bx = e
	by = N
	bz = 2254
	bA = l
	bB = 0
	goto f
aw:
	ra = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(q3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ra + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yx
	yy = m.G10
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = m.Env.PyErr_Format(m, yz, ra+24481, b+64)
	a = m.M
	aW = q1
	aX = q2
	aY = q4
	aZ = q5
	a0 = q6
	a1 = q7
	a2 = q8
	a3 = q9
	goto h
ax:
	bx = qX
	by = qY
	bz = qZ
	bA = q0
	bB = 0
	goto f
P:
	g = e
	h = b
	i = d
	f = c
	j = 2259
	k = l
	goto a
ay:
	F = e
	G = Z
	H = d
	I = qW
	J = 2259
	K = l
	goto b
az:
	F = e
	G = bl
	H = d
	I = 0
	J = 2260
	K = l
	goto b
Q:
	qV = 0
	gi = f2
	gj = f3
	gk = f4
	gl = f5
	gm = f6
	gn = qV
	gp = qV
	gq = f7
	goto ai
aA:
	qR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < qR {
		goto aB
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = qS
	if qS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	yt = Fn8220(m)
	a = m.M
	if yt != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qQ
	qT = m.G1
	if bn != 0 {
		goto dx
	}
	qU = 24710
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qT + qU
	yu = m.G25
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, qT+49421, b+176)
	a = m.M
dw:
	f2 = e
	f3 = 0
	f4 = bn
	f5 = 2261
	f6 = l
	f7 = d
	goto Q
aC:
	g = qM
	h = b
	i = qN
	f = c
	j = qP
	k = qO
	goto a
aD:
	bb = qK
	bc = b
	bd = c
	be = d
	bf = qL
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	cv = qI
	cw = b
	cx = c
	dz = f1
	cy = d
	dA = c
	cz = qJ
	goto K
aF:
	if qv == 0 {
		goto t
	}
	qw = 2268
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[3])))
	aV = Fn7955(m, yn)
	a = m.M
	if aV != 0 {
		goto dz
	}
	g = p
	h = b
	i = d
	f = c
	j = qw
	k = q
	goto a
R:
	g = s
	h = b
	i = d
	f = c
	j = fX
	k = q
	goto a
aG:
	fX = 2272
	goto R
aH:
	qr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qr {
		goto aI
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qs
	if qs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	yi = Fn8220(m)
	a = m.M
	if yi != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qq
	qt = m.G1
	if bq != 0 {
		goto dB
	}
	qu = 24710
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qt + qu
	yj = m.G25
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_Format(m, yk, qt+49421, b+128)
	a = m.M
dA:
	bC = s
	bD = bq
	bE = 2273
	bF = q
	bG = 0
	bH = 0
	bI = d
	goto g
S:
	qp = 0
	d1 = fQ
	d2 = qp
	cm = fR
	d3 = fS
	d4 = qp
	d5 = fT
	d6 = fU
	d7 = fV
	d8 = fW
	goto s
dk:
	em = 0
	bg = Fn8133(m, l0, em, em)
	a = m.M
	if bg != 0 {
		goto dD
	}
	g = l0
	h = b
	i = em
	f = c
	j = 2243
	k = 0
	goto a
dl:
	rS = m.Env.PyObject_GetAttr(m, c, gL)
	a = m.M
	B = rS
	goto dm
dn:
	gO = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[0])))
	eh = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[4])))
	rU = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, rT, eh, rU)
	a = m.M
	if cF == 0 {
		goto dE
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gP {
		al = cF
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gP + 1
	al = cF
aJ:
	rY = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[5])))
	rZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(rZ)+72))
	if gT == 0 {
		goto dF
	}
	r0 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, al, gS)
	a = m.M
	am = r0
dG:
	ei = 2240
	if am != 0 {
		goto dH
	}
	ej = 0
	fQ = l0
	fR = B
	fS = ej
	fT = ej
	fU = ei
	fV = al
	fW = ej
	goto S
dE:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto dI
	}
	rV = m.G11
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = m.Env.PyErr_GivenExceptionMatches(m, gQ, rW)
	a = m.M
	if rX == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	gR = Fn7969(m, eh)
	a = m.M
	if gR == 0 {
		goto ak
	}
	al = gR
	goto aJ
dF:
	r1 = m.Env.PyObject_GetAttr(m, al, gS)
	a = m.M
	am = r1
	goto dG
dH:
	gU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gU {
		goto aK
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gV
	if gV != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aK:
	r2 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r3 = m.G43
	if r2 == r3 {
		goto dJ
	}
	g0 = b + 264
	cG = am
	bS = 0
	g1 = -2147483647
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bS
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = r5
	W = Fn7958(m, cG, g0, g1)
	a = m.M
	if bS == 0 {
		goto T
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g2 {
		goto T
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g3
	if g3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
T:
	g4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < g4 {
		goto aL
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = g5
	if g5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aL:
	if W != 0 {
		goto dL
	}
	dw = B
	dx = ei
	dy = 0
	goto l
dJ:
	ek = *(*int32)(unsafe.Add(a, uint32(am)+8))
	el = *(*int32)(unsafe.Add(a, uint32(am)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gW {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gW + 1
dM:
	gX = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < gX {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = gX + 1
dN:
	gY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gY {
		goto aM
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gZ
	if gZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aM:
	g0 = b + 260
	cG = ek
	bS = el
	g1 = 2
	goto dK
dL:
	r6 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r7 = m.G20
	if r6 != r7 {
		goto dO
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if g6 <= dB {
		goto aN
	}
	if dB <= g6>>1 {
		goto aN
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g7 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = g7 + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dB + 1
	r8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(r8+dB<<2))) = W
u:
	he = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < he {
		goto aO
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hf
	if hf != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	hg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hg {
		goto aP
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hh
	if hh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	if hi <= 1073741823 {
		goto dQ
	}
	cA = l0
	cB = b
	cC = c
	goto r
dR:
	hc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hc {
		goto u
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = hd
	if hd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	goto u
aQ:
	hb = 0
	ad = l0
	ae = W
	af = B
	ag = hb
	ah = hb
	ai = ei
	aj = ha
	goto d
dO:
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = B
	g9 = 0
	dC = m.Env.PyObject_VectorcallMethod(m, sb, b+260, int32(-2147483646), g9)
	a = m.M
	if dC != 0 {
		goto dR
	}
	ha = g9
	goto aQ
aN:
	g8 = 0
	r9 = m.Env.PyList_Append(m, B, W)
	a = m.M
	if r9 < g8 {
		ha = g8
		goto aQ
	}
	goto u
dQ:
	hj = hi + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hj
	hk = 0
	cv = l0
	cw = b
	cx = c
	dz = hj
	cy = hk
	dA = c
	cz = hk
	goto K
dD:
	hl = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	en = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[8])))
	sd = *(*int32)(unsafe.Add(a, uint32(en)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, sc, en, sd)
	a = m.M
	if cH == 0 {
		goto dS
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < hm {
		bh = cH
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = hm + 1
	bh = cH
aR:
	hp = 0
	hq = m.Env.PySequence_Contains(m, bh, bg)
	a = m.M
	if hp <= hq {
		goto dT
	}
	hr = 0
	ad = l0
	ae = bg
	af = bh
	ag = hr
	ah = hr
	ai = 2243
	aj = hp
	goto d
dS:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto dU
	}
	se = m.G11
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_GivenExceptionMatches(m, hn, sf)
	a = m.M
	if sg == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	ho = Fn7969(m, en)
	a = m.M
	if ho == 0 {
		goto al
	}
	bh = ho
	goto aR
dT:
	hs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hs {
		goto aS
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ht
	if ht != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aS:
	hu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hu {
		goto aT
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hv
	if hv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aT:
	if hq == 1 {
		goto dV
	}
	iI = l0
	l = 0
dW:
	s3 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[9])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iJ {
		iK = eB
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iJ + 1
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[9])))
	iK = s5
dX:
	E = b + 264
	e = iI
	d = iK
U:
	s6 = m.G5
	s7 = m.G30
	s8 = m.G31
	iL = base.B2i32(e == s8) | (base.B2i32(e == s7) | base.B2i32(e == s6))
	if iL != 1 {
		goto dY
	}
	s9 = m.G31
	iN = base.B2i32(e == s9)
dZ:
	if iN == 0 {
		goto V
	}
	iO = 2250
	iP = 0
	y = Fn8133(m, e, iP, iP)
	a = m.M
	if y != 0 {
		goto d0
	}
	g = e
	h = b
	i = d
	f = c
	j = iO
	k = l
	goto a
dV:
	hw = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[0])))
	eo = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[10])))
	si = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, sh, eo, si)
	a = m.M
	if cI == 0 {
		goto d1
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hx {
		an = cI
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hx + 1
	an = cI
aU:
	sm = *(*int32)(unsafe.Add(a, uint32(an)+4))
	sn = m.G43
	if sm == sn {
		goto d2
	}
	cJ = an
	hE = b + 264
	bT = 0
	hF = -2147483647
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	t = Fn7958(m, cJ, hE, hF)
	a = m.M
	if bT == 0 {
		goto W
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hG {
		goto W
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hH
	if hH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
W:
	hI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hI {
		goto aV
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hJ
	if hJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aV:
	er = 0
	if t == er {
		rj = er
		goto am
	}
	hK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	so = m.G21
	if hK == so {
		goto d4
	}
	sp = m.G20
	if hK != sp {
		goto d5
	}
	hL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hL != 2 {
		cK = hL
		goto aW
	}
	hM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hN {
		hO = hM
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hN + 1
	sq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hO = sq
d6:
	es = *(*int32)(unsafe.Add(a, uint32(hO)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(es)))
	if hP <= 1073741823 {
		ev = es
		hW = hP
		hX = dD
		goto aX
	}
	cL = es
	cM = dD
aY:
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hY {
		C = cL
		D = cM
		goto v
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hZ
	if hZ == 0 {
		h6 = cL
		h7 = t
		h8 = cM
		goto aZ
	}
	C = cL
	D = cM
v:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h9 {
		goto a0
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ia
	if ia != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	sB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sC = m.G20
	if sB != sC {
		goto d7
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ib <= dF {
		goto a1
	}
	if dF <= ib>>1 {
		goto a1
	}
	ic = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ic {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ic + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dF + 1
	sD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sD+dF<<2))) = D
w:
	sH = m.G31
	if C == sH {
		goto a2
	}
	sI = m.G30
	if C == sI {
		goto a2
	}
	sJ = m.G5
	if C != sJ {
		goto d9
	}
a2:
	sK = m.G31
	ii = base.B2i32(C == sK)
ea:
	if ii != 0 {
		goto x
	}
	sL = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[2])))
	sM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if ik == 0 {
		goto eb
	}
	sN = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, c, ij)
	a = m.M
	X = sN
ec:
	if X != 0 {
		goto ed
	}
	rc = er
	rd = 2247
	goto aq
d1:
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy == 0 {
		goto ee
	}
	sj = m.G11
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	sl = m.Env.PyErr_GivenExceptionMatches(m, hy, sk)
	a = m.M
	if sl == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ee:
	hz = Fn7969(m, eo)
	a = m.M
	if hz == 0 {
		goto an
	}
	an = hz
	goto aU
d2:
	ep = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hA {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hA + 1
ef:
	hB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hB {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hB + 1
eg:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto a3
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a3:
	cJ = ep
	hE = b + 260
	bT = eq
	hF = 2
	goto d3
aZ:
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	C = h6
	D = h8
	goto v
eh:
	h0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h0 {
		goto a4
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h1
	if h1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a4:
	sy = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(sy)+112))
	bi = m.T0[ew].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bi != 0 {
		goto ei
	}
	re = 0
	goto ao
a5:
	dw = t
	dx = 2244
	dy = 0
	goto l
d5:
	L = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if L != 0 {
		goto eh
	}
	goto a5
aX:
	*(*int32)(unsafe.Add(a, uint32(ev))) = hW + 1
	cL = ev
	cM = hX
	goto aY
ej:
	dE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < hU {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = hU + 1
ek:
	eu = *(*int32)(unsafe.Add(a, uint32(t)+20))
	hV = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741824 <= hV {
		cL = eu
		cM = dE
		goto aY
	}
	ev = eu
	hW = hV
	hX = dE
	goto aX
aW:
	if cK < 3 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	sr = m.G1
	ss = m.G25
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.Env.PyErr_Format(m, st, sr+98363, b+208)
	a = m.M
	goto a5
d4:
	hQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if hQ == 2 {
		goto ej
	}
	cK = hQ
	goto aW
el:
	et = 0
	hR = 2244
	if cK < et {
		dw = t
		dx = hR
		dy = et
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cK
	hS = m.G1
	if cK == 1 {
		goto em
	}
	hT = 24710
en:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hS + hT
	sv = m.G25
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	sx = m.Env.PyErr_Format(m, sw, hS+49421, b+224)
	a = m.M
	dw = t
	dx = hR
	dy = et
	goto l
em:
	hT = 98896
	goto en
ei:
	cN = m.T0[ew].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cN == 0 {
		re = 1
		goto ao
	}
	h2 = 0
	sz = m.T0[ew].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	sA = Fn8223(m, sz, 2)
	a = m.M
	if !(h2 <= sA) {
		h3 = 0
		aW = l0
		aX = cN
		aY = L
		aZ = 2244
		a0 = h3
		a1 = h2
		a2 = bi
		a3 = h3
		goto h
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h4 {
		C = cN
		D = bi
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h5
	if h5 != 0 {
		C = cN
		D = bi
		goto v
	}
	h6 = cN
	h7 = L
	h8 = bi
	goto aZ
d7:
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	id = 0
	dG = m.Env.PyObject_VectorcallMethod(m, sG, b+260, int32(-2147483646), id)
	a = m.M
	if dG == id {
		goto as
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ie {
		goto w
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ig
	if ig != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	goto w
a1:
	sE = m.Env.PyList_Append(m, c, D)
	a = m.M
	if 0 <= sE {
		goto w
	}
	goto as
d9:
	ih = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= ih {
		ii = ih
		goto ea
	}
	rb = 2246
	goto ar
x:
	iI = C
	l = D
	goto dW
eb:
	sO = m.Env.PyObject_GetAttr(m, c, ij)
	a = m.M
	X = sO
	goto ec
ed:
	il = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[0])))
	ex = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[4])))
	sQ = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	cO = m.Env.X_PyDict_GetItem_KnownHash(m, sP, ex, sQ)
	a = m.M
	if cO == 0 {
		goto eo
	}
	im = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < im {
		ao = cO
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = im + 1
	ao = cO
a6:
	sU = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[5])))
	sV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(sV)+72))
	if iq == 0 {
		goto ep
	}
	sW = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, ao, ip)
	a = m.M
	ap = sW
eq:
	ey = 2247
	if ap != 0 {
		goto er
	}
	F = C
	G = X
	H = 0
	I = ao
	J = ey
	K = D
	goto b
eo:
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in == 0 {
		goto es
	}
	sR = m.G11
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = m.Env.PyErr_GivenExceptionMatches(m, in, sS)
	a = m.M
	if sT == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	io = Fn7969(m, ex)
	a = m.M
	if io == 0 {
		goto at
	}
	ao = io
	goto a6
ep:
	sX = m.Env.PyObject_GetAttr(m, ao, ip)
	a = m.M
	ap = sX
	goto eq
er:
	ir = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ir {
		goto a7
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = is
	if is != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a7:
	sY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sZ = m.G43
	if sY == sZ {
		goto et
	}
	cP = ap
	bU = 0
	ix = b + 264
	iy = -2147483647
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bU
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s1
	bV = Fn7958(m, cP, ix, iy)
	a = m.M
	if bU == 0 {
		goto X
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iz {
		goto X
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iA
	if iA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	iB = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iB {
		goto a8
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iC
	if iC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a8:
	iD = 0
	if bV != 0 {
		goto ev
	}
	gd = C
	ge = X
	gf = iD
	gg = ey
	gh = D
	goto N
et:
	ez = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	it = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < it {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = it + 1
ew:
	iu = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = iu + 1
ex:
	iv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a9:
	cP = ez
	bU = eA
	ix = b + 260
	iy = 2
	goto eu
ev:
	s2 = Fn8211(m, X, bV)
	a = m.M
	if s2 == -1 {
		ad = C
		ae = bV
		af = X
		ag = iD
		ah = 0
		ai = ey
		aj = D
		goto d
	}
	iE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iE {
		goto ba
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iF
	if iF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ba:
	iG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iG {
		goto x
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iH
	if iH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto x
ey:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jm + 1
ez:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jn
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, tB, b+260, int32(-2147483647), jn)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jo {
		goto bb
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jp
	if jp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	if Y != 0 {
		goto eA
	}
	g = e
	h = b
	i = d
	f = c
	j = 2253
	k = l
	goto a
dY:
	iM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= iM {
		iN = iM
		goto dZ
	}
	g = e
	h = b
	i = d
	f = c
	j = 2250
	k = l
	goto a
V:
	goto ey
d0:
	iQ = 0
	ta = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[13])))
	if y == iR {
		dH = iQ
		goto Y
	}
	tb = m.G5
	if y == tb {
		goto bc
	}
	tc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	td = m.G17
	if tc != td {
		goto eB
	}
	te = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if te != 1 {
		goto bc
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eC = cQ & 32
	iS = int32(uint32(cQ)>>2) & 7
	if iS == 1 {
		goto eC
	}
	if iS != 2 {
		goto eD
	}
	if eC == 0 {
		goto eE
	}
	if cQ&64 != 0 {
		goto eF
	}
	iT = 28
eG:
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(y+iT))))
	cR = tf
y:
	if cR == 46 {
		dH = iQ
		goto Y
	}
bc:
	dH = 1
Y:
	iZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iZ {
		goto bd
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i0
	if i0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	if dH == 0 {
		goto V
	}
	i1 = 0
	bj = Fn8133(m, e, i1, i1)
	a = m.M
	if bj != 0 {
		goto eH
	}
	g = e
	h = b
	i = d
	f = c
	j = iO
	k = l
	goto a
eB:
	iX = 0
	tn = m.Env.PyObject_RichCompare(m, y, iR, int32(3))
	a = m.M
	iY = Fn8148(m, tn)
	a = m.M
	if iX <= iY {
		dH = iY
		goto Y
	}
	f8 = e
	f9 = y
	ga = 2250
	gb = l
	gc = iX
	goto O
eD:
	if eC == 0 {
		goto eI
	}
	if cQ&64 != 0 {
		goto eJ
	}
	iV = 28
eK:
	iW = y + iV
eL:
	tm = *(*int32)(unsafe.Add(a, uint32(iW)))
	cR = tm
	goto y
eE:
	tj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	cR = tk
	goto y
eC:
	if eC == 0 {
		goto eM
	}
	if cQ&64 != 0 {
		goto eN
	}
	iU = 28
eO:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(y+iU))))
	cR = tg
	goto y
eF:
	iT = 20
	goto eG
eM:
	th = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	cR = ti
	goto y
eN:
	iU = 20
	goto eO
eI:
	tl = *(*int32)(unsafe.Add(a, uint32(y)+28))
	iW = tl
	goto eL
eJ:
	iV = 20
	goto eK
eH:
	i2 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[0])))
	eD = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[8])))
	tp = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, to, eD, tp)
	a = m.M
	if cS == 0 {
		goto eP
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < i3 {
		bk = cS
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = i3 + 1
	bk = cS
be:
	i6 = 0
	i7 = m.Env.PySequence_Contains(m, bk, bj)
	a = m.M
	if i6 <= i7 {
		goto eQ
	}
	ad = e
	ae = bj
	af = bk
	ag = d
	ah = i6
	ai = 2250
	aj = l
	goto d
eP:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto eR
	}
	tq = m.G11
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_GivenExceptionMatches(m, i4, tr)
	a = m.M
	if ts == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	i5 = Fn7969(m, eD)
	a = m.M
	if i5 == 0 {
		goto au
	}
	bk = i5
	goto be
eQ:
	i8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < i8 {
		goto bf
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = i9
	if i9 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ja {
		goto bg
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jb
	if jb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bg:
	if i7 != 0 {
		goto V
	}
	jc = 0
	bW = Fn8133(m, e, jc, jc)
	a = m.M
	if bW == 0 {
		g = e
		h = b
		i = d
		f = c
		j = 2251
		k = l
		goto a
	}
	bX = Fn8185(m, d, bW, 1)
	a = m.M
	if bX == 0 {
		F = e
		G = bW
		H = d
		I = 0
		J = 2251
		K = l
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jd {
		goto bh
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = je
	if je != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bh:
	jf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jf {
		goto bi
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	if jg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bi:
	jh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+56))
	if ji == 0 {
		goto eS
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	if jj != 0 {
		goto eT
	}
eS:
	tt = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tt
	tu = m.G1
	tv = m.G10
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_Format(m, tw, tu+67404, b+192)
	a = m.M
	g = e
	h = b
	i = bX
	f = c
	j = 2252
	k = l
	goto a
eT:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[14])))
	dI = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, e, tz)
	a = m.M
	if dI == 0 {
		g = e
		h = b
		i = bX
		f = c
		j = 2252
		k = l
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jk {
		e = dI
		d = bX
		goto U
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jl
	if jl != 0 {
		e = dI
		d = bX
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = dI
	d = bX
	goto U
eA:
	tC = m.G31
	if Y == tC {
		goto bj
	}
	tD = m.G30
	if Y == tD {
		goto bj
	}
	tE = m.G5
	if Y != tE {
		goto eU
	}
bj:
	tF = m.G31
	js = base.B2i32(Y == tF)
eV:
	jt = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jt {
		goto bk
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ju
	if ju != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bk:
	if js != 0 {
		goto eW
	}
	tG = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[2])))
	tH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(tH)+72))
	if jw == 0 {
		goto eX
	}
	tI = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, c, jv)
	a = m.M
	N = tI
eY:
	if N != 0 {
		goto eZ
	}
	g = e
	h = b
	i = d
	f = c
	j = 2254
	k = l
	goto a
eU:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if jq <= jr {
		js = jr
		goto eV
	}
	f8 = e
	f9 = Y
	ga = 2253
	gb = l
	gc = jq
	goto O
m:
	if iL == 0 {
		goto e0
	}
	ut = m.G31
	kH = base.B2i32(e == ut)
e1:
	if kH == 0 {
		p = e
		q = l
		goto Z
	}
	eO = 0
	bl = Fn8133(m, e, eO, eO)
	a = m.M
	if bl == eO {
		goto bl
	}
	kI = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[0])))
	eP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[8])))
	uv = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, uu, eP, uv)
	a = m.M
	if cY == 0 {
		goto e2
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kJ {
		bm = cY
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kJ + 1
	bm = cY
bm:
	kM = 0
	kN = m.Env.PySequence_Contains(m, bm, bl)
	a = m.M
	if kM <= kN {
		goto e3
	}
	ad = e
	ae = bm
	af = bl
	ag = d
	ah = kM
	ai = 2260
	aj = l
	goto d
bn:
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
	goto m
eW:
	t8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t9 = m.G36
	if t8 != t9 {
		goto e4
	}
	kc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kc {
		aH = d
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kc + 1
	aH = d
bo:
	ua = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[15])))
	ub = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(ub)+76))
	if kf == 0 {
		goto e5
	}
	uc = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, c, ke, aH)
	a = m.M
	kg = uc
e6:
	kh = 0
	if kh <= kg {
		goto e7
	}
	F = e
	G = aH
	H = d
	I = kh
	J = 2258
	K = l
	goto b
eX:
	tJ = m.Env.PyObject_GetAttr(m, c, jv)
	a = m.M
	N = tJ
	goto eY
eZ:
	jx = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[0])))
	eE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[4])))
	tL = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, tK, eE, tL)
	a = m.M
	if cT == 0 {
		goto e8
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < jy {
		aq = cT
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = jy + 1
	aq = cT
bp:
	tP = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[16])))
	tQ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jC == 0 {
		goto e9
	}
	tR = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, aq, jB)
	a = m.M
	T = tR
fa:
	jD = 2254
	if T != 0 {
		goto fb
	}
	aw = e
	ax = b
	ay = N
	az = c
	aA = jD
	aB = l
	aC = 0
	aD = aq
	aE = d
	goto e
e8:
	jz = m.Env.PyErr_Occurred(m)
	a = m.M
	if jz == 0 {
		goto fc
	}
	tM = m.G11
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, jz, tN)
	a = m.M
	if tO == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fc:
	jA = Fn7969(m, eE)
	a = m.M
	if jA == 0 {
		goto av
	}
	aq = jA
	goto bp
e9:
	tS = m.Env.PyObject_GetAttr(m, aq, jB)
	a = m.M
	T = tS
	goto fa
fb:
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jE {
		goto bq
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	if jF != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	tT = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[17])))
	jG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jG {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jG + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bY
	jH = 0
	aF = m.Env.PyObject_VectorcallMethod(m, tV, b+260, int32(-2147483646), jH)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jI {
		goto br
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jJ
	if jJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	if aF == 0 {
		aW = e
		aX = N
		aY = T
		aZ = 2255
		a0 = l
		a1 = 0
		a2 = jH
		a3 = d
		goto h
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	tW = m.G17
	if jK == tW {
		goto fe
	}
	tX = m.G5
	if aF != tX {
		q1 = e
		q2 = N
		q3 = jK
		q4 = T
		q5 = 2255
		q6 = l
		q7 = 0
		q8 = aF
		q9 = d
		goto aw
	}
fe:
	tY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	tZ = m.G43
	if tY == tZ {
		goto ff
	}
	jP = -2147483647
	cU = T
	bZ = 0
	jQ = E
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bZ
	b0 = Fn7958(m, cU, jQ, jP)
	a = m.M
	if bZ == 0 {
		goto aa
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jR {
		goto aa
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jS
	if jS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	jT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jT {
		goto bs
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jU
	if jU != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bs:
	jV = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bt:
	if b0 == 0 {
		qX = e
		qY = N
		qZ = jD
		q0 = l
		goto ax
	}
	t0 = Fn8211(m, N, b0)
	a = m.M
	if t0 != -1 {
		goto fh
	}
	ad = e
	ae = N
	af = b0
	ag = d
	ah = 0
	ai = 2254
	aj = l
	goto d
ff:
	eF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jL {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jL + 1
fi:
	jM = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jM {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jM + 1
fj:
	jN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jN {
		goto bu
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jO
	if jO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bu:
	jP = 2
	cU = eF
	bZ = eG
	jQ = b + 260
	goto fg
fh:
	jX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jX {
		goto bv
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jY
	if jY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	jZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jZ {
		goto bw
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j0
	if j0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bw:
	j1 = 2256
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[3])))
	aG = Fn7955(m, t2)
	a = m.M
	if aG == 0 {
		g = e
		h = b
		i = d
		f = c
		j = j1
		k = l
		goto a
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	t4 = m.G43
	if t3 == t4 {
		goto fk
	}
	cV = aG
	j6 = -2147483646
	eJ = 0
	j7 = E
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eJ
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = t6
	b1 = Fn7958(m, cV, j7, j6)
	a = m.M
	Fn7932(m, eJ)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j8 {
		goto bx
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j9
	if j9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bx:
	if b1 != 0 {
		goto fm
	}
	g = e
	h = b
	i = d
	f = c
	j = j1
	k = l
	goto a
fk:
	eH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < j2 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = j2 + 1
fn:
	j3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < j3 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = j3 + 1
fo:
	j4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < j4 {
		goto by
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = j5
	if j5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
by:
	cV = eH
	j6 = 3
	eJ = eI
	j7 = b + 260
	goto fl
fm:
	t7 = Fn8211(m, c, b1)
	a = m.M
	if t7 == -1 {
		F = e
		G = b1
		H = d
		I = 0
		J = 2256
		K = l
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ka {
		goto m
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = kb
	if kb == 0 {
		kF = b1
		goto bn
	}
	goto m
e4:
	kd = m.Env.PyNumber_Long(m, d)
	a = m.M
	if kd != 0 {
		aH = kd
		goto bo
	}
	g = e
	h = b
	i = d
	f = c
	j = 2258
	k = l
	goto a
e5:
	ud = m.Env.PyObject_SetAttr(m, c, ke, aH)
	a = m.M
	kg = ud
	goto e6
e7:
	ki = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ki {
		goto bz
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kj
	if kj != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bz:
	kk = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[0])))
	eK = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[3])))
	uf = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	cW = m.Env.X_PyDict_GetItem_KnownHash(m, ue, eK, uf)
	a = m.M
	if cW == 0 {
		goto fp
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kl {
		ar = cW
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kl + 1
	ar = cW
bA:
	uj = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	uk = m.G43
	if uj == uk {
		goto fq
	}
	cX = ar
	ks = -2147483646
	b2 = 0
	kt = E
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = um
	Z = Fn7958(m, cX, kt, ks)
	a = m.M
	if b2 == 0 {
		goto ab
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ku {
		goto ab
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kv
	if kv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ab:
	kw = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kw {
		goto bB
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kx
	if kx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bB:
	if Z == 0 {
		goto P
	}
	un = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uo = m.G20
	if un != uo {
		goto fs
	}
	ky = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ky <= dJ {
		goto bC
	}
	if dJ <= ky>>1 {
		goto bC
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kz {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kz + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ + 1
	up = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(up+dJ<<2))) = Z
z:
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		goto m
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kE
	if kE != 0 {
		goto m
	}
	kF = Z
	goto bn
fp:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km == 0 {
		goto fu
	}
	ug = m.G11
	uh = *(*int32)(unsafe.Add(a, uint32(ug)))
	ui = m.Env.PyErr_GivenExceptionMatches(m, km, uh)
	a = m.M
	if ui == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fu:
	kn = Fn7969(m, eK)
	a = m.M
	if kn == 0 {
		goto P
	}
	ar = kn
	goto bA
fq:
	eL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ko {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = ko + 1
fv:
	kp = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kp {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kp + 1
fw:
	kq = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kq {
		goto bD
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kr
	if kr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bD:
	cX = eL
	ks = 3
	b2 = eM
	kt = b + 260
	goto fr
fs:
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c
	eN = 0
	dK = m.Env.PyObject_VectorcallMethod(m, us, b+260, int32(-2147483646), eN)
	a = m.M
	if dK == eN {
		qW = eN
		goto ay
	}
	kB = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kB {
		goto z
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = kC
	if kC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	goto z
bC:
	kA = 0
	uq = m.Env.PyList_Append(m, c, Z)
	a = m.M
	if kA <= uq {
		goto z
	}
	qW = kA
	goto ay
fx:
	l3 = 0
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[21])))
	b7 = Fn7965(m, b4, vx, l3)
	a = m.M
	if b7 != 0 {
		goto fy
	}
	F = p
	G = b4
	H = d
	I = l3
	J = 2270
	K = q
	goto b
bE:
	vb = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[15])))
	vc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if lG == 0 {
		goto fz
	}
	vd = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, c, lF)
	a = m.M
	b5 = vd
fA:
	if b5 != 0 {
		goto fB
	}
	g = p
	h = b
	i = d
	f = c
	j = 2264
	k = q
	goto a
A:
	lD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lD {
		goto bF
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lE
	if lE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bF:
	if dO != 0 {
		goto bE
	}
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[3])))
	b4 = Fn7955(m, va)
	a = m.M
	if b4 != 0 {
		goto fx
	}
	g = p
	h = b
	i = d
	f = c
	j = 2270
	k = q
	goto a
fC:
	uX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	uY = m.G17
	if uX != uY {
		goto fD
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uZ != 1 {
		goto fE
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eY = c4 & 32
	lv = int32(uint32(c4)>>2) & 7
	if lv == 1 {
		goto fF
	}
	if lv != 2 {
		goto fG
	}
	if eY == 0 {
		goto fH
	}
	if c4&64 != 0 {
		goto fI
	}
	lw = 28
fJ:
	u0 = int32(*(*uint16)(unsafe.Add(a, uint32(z+lw))))
	c5 = u0
B:
	if c5 == 46 {
		lA = 2
		goto fK
	}
fE:
	lA = 3
fK:
	dO = base.B2i32(3 == lA)
	goto A
bG:
	g = p
	h = b
	i = d
	f = c
	j = 2263
	k = q
	goto a
bH:
	if lt == 0 {
		goto bE
	}
	dN = 0
	z = Fn8133(m, p, dN, dN)
	a = m.M
	if z == dN {
		goto bG
	}
	uV = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[13])))
	if z == lu {
		dO = dN
		goto A
	}
	uW = m.G5
	if z != uW {
		goto fC
	}
	dO = 1
	goto A
fL:
	ls = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ls < 0 {
		goto bG
	}
	lt = ls
	goto bH
fM:
	qM = b3
	qN = d
	qO = bo
	qP = 2262
	goto aC
Z:
	uR = m.G5
	uS = m.G30
	uT = m.G31
	lr = base.B2i32(p == uT) | (base.B2i32(p == uS) | base.B2i32(p == uR))
	if lr != 1 {
		goto fL
	}
	uU = m.G31
	lt = base.B2i32(p == uU)
	goto bH
e2:
	kK = m.Env.PyErr_Occurred(m)
	a = m.M
	if kK == 0 {
		goto fN
	}
	uw = m.G11
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	uy = m.Env.PyErr_GivenExceptionMatches(m, kK, ux)
	a = m.M
	if uy == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fN:
	kL = Fn7969(m, eP)
	a = m.M
	if kL == 0 {
		goto az
	}
	bm = kL
	goto bm
bl:
	g = e
	h = b
	i = d
	f = c
	j = 2260
	k = l
	goto a
e0:
	kG = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if kG < 0 {
		goto bl
	}
	kH = kG
	goto e1
e3:
	kO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kO {
		goto bI
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kP
	if kP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bI:
	kQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kQ {
		goto bJ
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kR
	if kR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bJ:
	if kN != 1 {
		p = e
		q = l
		goto Z
	}
	kS = 2261
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[10])))
	aI = Fn7955(m, uA)
	a = m.M
	if aI == 0 {
		g = e
		h = b
		i = d
		f = c
		j = kS
		k = l
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	uC = m.G43
	if uB == uC {
		goto fO
	}
	kX = -2147483647
	cZ = aI
	eS = 0
	kY = E
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	u = Fn7958(m, cZ, kY, kX)
	a = m.M
	Fn7932(m, eS)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kZ {
		goto bK
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k0
	if k0 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bK:
	if u != 0 {
		goto fQ
	}
	g = e
	h = b
	i = d
	f = c
	j = kS
	k = l
	goto a
fO:
	eQ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < kT {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = kT + 1
fR:
	kU = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kU + 1
fS:
	kV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kV {
		goto bL
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kW
	if kW != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bL:
	kX = 2
	cZ = eQ
	eS = eR
	kY = b + 260
	goto fP
fQ:
	k1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	uD = m.G21
	if k1 == uD {
		goto fT
	}
	uE = m.G20
	if k1 != uE {
		goto fU
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if k2 != 2 {
		c0 = k2
		goto bM
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(k3)))
	k4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < k4 {
		k5 = k3
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = k4 + 1
	uF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k5 = uF
fV:
	eT = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if k6 <= 1073741823 {
		eW = eT
		ld = k6
		le = dL
		goto bN
	}
	c1 = eT
	c2 = dL
bO:
	lf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lf {
		b3 = c1
		bo = c2
		goto C
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lg
	if lg == 0 {
		lm = u
		ln = c1
		lo = c2
		goto bP
	}
	b3 = c1
	bo = c2
C:
	Fn7932(m, l)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lp {
		goto bQ
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lq
	if lq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bQ:
	uQ = Fn8211(m, c, bo)
	a = m.M
	if uQ == -1 {
		goto fM
	}
	p = b3
	q = bo
	goto Z
bP:
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
	b3 = ln
	bo = lo
	goto C
fW:
	lh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lh {
		goto bR
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = li
	if li != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bR:
	uN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(uN)+112))
	bn = m.T0[eX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bn != 0 {
		goto fX
	}
	qQ = 0
	goto aA
bS:
	bx = e
	by = u
	bz = 2261
	bA = l
	bB = 0
	goto f
fU:
	O = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if O != 0 {
		goto fW
	}
	goto bS
bN:
	*(*int32)(unsafe.Add(a, uint32(eW))) = ld + 1
	c1 = eW
	c2 = le
	goto bO
fY:
	dM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lb {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lb + 1
fZ:
	eV = *(*int32)(unsafe.Add(a, uint32(u)+20))
	lc = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741824 <= lc {
		c1 = eV
		c2 = dM
		goto bO
	}
	eW = eV
	ld = lc
	le = dM
	goto bN
bM:
	if c0 < 3 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	uG = m.G1
	uH = m.G25
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_Format(m, uI, uG+98363, b+144)
	a = m.M
	goto bS
fT:
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if k7 == 2 {
		goto fY
	}
	c0 = k7
	goto bM
f0:
	eU = 0
	k8 = 2261
	if c0 < eU {
		bx = e
		by = u
		bz = k8
		bA = l
		bB = eU
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	k9 = m.G1
	if c0 == 1 {
		goto f1
	}
	la = 24710
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k9 + la
	uK = m.G25
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, k9+49421, b+160)
	a = m.M
	bx = e
	by = u
	bz = k8
	bA = l
	bB = eU
	goto f
f1:
	la = 98896
	goto f2
fX:
	c3 = m.T0[eX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if c3 == 0 {
		qQ = 1
		goto aA
	}
	lj = 0
	uO = m.T0[eX].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	uP = Fn8223(m, uO, 2)
	a = m.M
	if !(lj <= uP) {
		d1 = e
		d2 = lj
		cm = c3
		d3 = d
		d4 = O
		d5 = bn
		d6 = 2261
		d7 = 0
		d8 = l
		goto s
	}
	lk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lk {
		b3 = c3
		bo = bn
		goto C
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ll
	if ll != 0 {
		b3 = c3
		bo = bn
		goto C
	}
	lm = O
	ln = c3
	lo = bn
	goto bP
fD:
	lB = 0
	u8 = m.Env.PyObject_RichCompare(m, z, lu, int32(3))
	a = m.M
	lC = Fn8148(m, u8)
	a = m.M
	if lB <= lC {
		dO = lC
		goto A
	}
	f8 = p
	f9 = z
	ga = 2263
	gb = q
	gc = lB
	goto O
fG:
	if eY == 0 {
		goto f3
	}
	if c4&64 != 0 {
		goto f4
	}
	ly = 28
f5:
	lz = z + ly
f6:
	u7 = *(*int32)(unsafe.Add(a, uint32(lz)))
	c5 = u7
	goto B
fH:
	u4 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(u4))))
	c5 = u5
	goto B
fF:
	if eY == 0 {
		goto f7
	}
	if c4&64 != 0 {
		goto f8
	}
	lx = 28
f9:
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+lx))))
	c5 = u1
	goto B
fI:
	lw = 20
	goto fJ
f7:
	u2 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(u2))))
	c5 = u3
	goto B
f8:
	lx = 20
	goto f9
f3:
	u6 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	lz = u6
	goto f6
f4:
	ly = 20
	goto f5
fz:
	ve = m.Env.PyObject_GetAttr(m, c, lF)
	a = m.M
	b5 = ve
	goto fA
fB:
	lH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lH {
		goto bT
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lI
	if lI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bT:
	vf = m.G5
	if b5 == vf {
		goto D
	}
	vg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[2])))
	vh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(vh)+72))
	if lK == 0 {
		goto ga
	}
	vi = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, c, lJ)
	a = m.M
	aa = vi
gb:
	if aa != 0 {
		goto gc
	}
	g = p
	h = b
	i = d
	f = c
	j = 2265
	k = q
	goto a
D:
	if lr == 0 {
		goto gd
	}
	vv = m.G31
	qv = base.B2i32(p == vv)
	goto aF
ga:
	vj = m.Env.PyObject_GetAttr(m, c, lJ)
	a = m.M
	aa = vj
	goto gb
gc:
	eZ = 2265
	e0 = 0
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[4])))
	aJ = Fn7955(m, vl)
	a = m.M
	if aJ == e0 {
		bx = p
		by = aa
		bz = eZ
		bA = q
		bB = e0
		goto f
	}
	vm = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[16])))
	vn = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(vn)+72))
	if lM == 0 {
		goto ge
	}
	vo = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, aJ, lL)
	a = m.M
	as = vo
gf:
	if as != 0 {
		goto gg
	}
	aw = p
	ax = b
	ay = aa
	az = c
	aA = eZ
	aB = q
	aC = e0
	aD = aJ
	aE = d
	goto e
ge:
	vp = m.Env.PyObject_GetAttr(m, aJ, lL)
	a = m.M
	as = vp
	goto gf
gg:
	lN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lN {
		goto bU
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lO
	if lO != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bU:
	vq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	vr = m.G43
	if vq == vr {
		goto gh
	}
	lT = -2147483647
	c6 = as
	e3 = 0
	lU = E
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e3
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = vt
	b6 = Fn7958(m, c6, lU, lT)
	a = m.M
	Fn7932(m, e3)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lV {
		goto bV
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lW
	if lW != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bV:
	if b6 == 0 {
		qX = p
		qY = aa
		qZ = eZ
		q0 = q
		goto ax
	}
	vu = Fn8211(m, aa, b6)
	a = m.M
	if vu != -1 {
		goto gj
	}
	ad = p
	ae = aa
	af = b6
	ag = d
	ah = 0
	ai = 2265
	aj = q
	goto d
gh:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lP {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = lP + 1
gk:
	lQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < lQ {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = lQ + 1
gl:
	lR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lR {
		goto bW
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lS
	if lS != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bW:
	lT = 2
	c6 = e1
	e3 = e2
	lU = b + 260
	goto gi
gj:
	lX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lX {
		goto bX
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lY
	if lY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bX:
	lZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lZ {
		goto D
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = l1
	if l1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto D
gd:
	l2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= l2 {
		qv = l2
		goto aF
	}
	g = p
	h = b
	i = d
	f = c
	j = 2267
	k = q
	goto a
fy:
	l4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < l4 {
		goto bY
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = l5
	if l5 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bY:
	vy = Fn8211(m, c, b7)
	a = m.M
	if vy == -1 {
		bJ = p
		bK = b
		bL = c
		bM = 2270
		bN = q
		bO = b7
		bP = 0
		bQ = d
		goto j
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < l6 {
		goto bZ
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = l7
	if l7 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bZ:
	l8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+56))
	if l9 == 0 {
		goto gm
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+4))
	if ma != 0 {
		goto gn
	}
gm:
	vz = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = vz
	vA = m.G1
	vB = m.G10
	vC = *(*int32)(unsafe.Add(a, uint32(vB)))
	vD = m.Env.PyErr_Format(m, vC, vA+67404, b)
	a = m.M
gp:
	g = p
	h = b
	i = d
	f = c
	j = 2271
	k = q
	goto a
gq:
	mb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mb {
		goto b0
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mc
	if mc != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b0:
	vG = m.G31
	if s == vG {
		goto b1
	}
	vH = m.G30
	if s == vH {
		goto b1
	}
	vI = m.G5
	if s != vI {
		goto gr
	}
b1:
	vJ = m.G31
	me = base.B2i32(s == vJ)
gs:
	if me != 0 {
		goto gt
	}
	A = s
	r = q
b2:
	v4 = m.G31
	if A == v4 {
		goto b3
	}
	v5 = m.G30
	if A == v5 {
		goto b3
	}
	v6 = m.G5
	if A != v6 {
		goto gu
	}
b3:
	v7 = m.G31
	mV = base.B2i32(A == v7)
gv:
	if mV != 0 {
		goto gw
	}
	v8 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[15])))
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mX = *(*int32)(unsafe.Add(a, uint32(v9)+72))
	if mX == 0 {
		goto gx
	}
	wa = m.T0[mX].(func(*base.Module, int32, int32) int32)(m, c, mW)
	a = m.M
	ca = wa
gy:
	if ca != 0 {
		goto gz
	}
	g = A
	h = b
	i = d
	f = c
	j = 2276
	k = r
	goto a
gn:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[14])))
	s = m.T0[ma].(func(*base.Module, int32, int32) int32)(m, p, vF)
	a = m.M
	if s != 0 {
		goto gq
	}
	goto gp
gr:
	md = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if md < 0 {
		goto aG
	}
	me = md
	goto gs
gw:
	ws = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[9])))
	nr = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nr {
		dT = ff
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = nr + 1
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[9])))
	dT = wu
gA:
	ns = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ns {
		goto gB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nt
	if nt != 0 {
		goto gC
	}
	fg = 0
	fh = dT
b4:
	fi = A
	bs = fg
	fj = d
	fk = dT
	dd = fh
	nu = fi
	dU = bs
	nv = fj
	nw = fk
	fl = dd
ac:
	switch dU {
	case 0:
		goto gD
	case 1:
		goto gE
	default:
	}
	o = nu
	n = fl
b5:
	wv = m.G5
	ww = m.G30
	wx = m.G31
	nx = base.B2i32(o == wx) | (base.B2i32(o == ww) | base.B2i32(o == wv))
	if nx != 1 {
		goto gF
	}
	wy = m.G31
	nz = base.B2i32(o == wy)
gG:
	if nz == 0 {
		goto b6
	}
	fm = 0
	bt = Fn8133(m, o, fm, fm)
	a = m.M
	if bt == fm {
		goto b7
	}
	nA = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[0])))
	fn = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[8])))
	wA = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, wz, fn, wA)
	a = m.M
	if de == 0 {
		goto gH
	}
	nB = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nB {
		bu = de
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = nB + 1
	bu = de
b8:
	nE = 0
	nF = m.Env.PySequence_Contains(m, bu, bt)
	a = m.M
	if nE <= nF {
		goto gI
	}
	fx = bu
	fy = nE
	fz = 2281
	fA = bt
b9:
	qe = o
	qf = fx
	qg = fy
	qh = fz
	qi = r
	qj = fA
gJ:
	fQ = qe
	fR = qf
	fS = n
	fT = qg
	fU = qh
	fV = qj
	fW = qi
	goto S
E:
	nq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nq {
		qK = A
		qL = r
		goto aD
	}
	qI = A
	f1 = nq + 1
	qJ = r
	goto aE
gK:
	nm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nm {
		goto ca
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nn
	if nn != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ca:
	no = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < no {
		goto E
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = np
	if np != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto E
cb:
	fQ = ng
	fR = nh
	fS = d
	fT = ni
	fU = nj
	fV = nl
	fW = nk
	goto S
gL:
	g = b9
	h = b
	i = d
	f = c
	j = 2274
	k = br
	goto a
gt:
	dP = 0
	bp = Fn8133(m, s, dP, dP)
	a = m.M
	if bp == dP {
		goto aG
	}
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[8])))
	b8 = Fn7955(m, vL)
	a = m.M
	if b8 == 0 {
		bJ = s
		bK = b
		bL = c
		bM = 2272
		bN = q
		bO = bp
		bP = dP
		bQ = d
		goto j
	}
	mf = 0
	mg = m.Env.PySequence_Contains(m, b8, bp)
	a = m.M
	if !(mf <= mg) {
		ng = s
		nh = b8
		ni = mf
		nj = 2272
		nk = q
		nl = bp
		goto cb
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mh {
		goto cc
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mi
	if mi != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cc:
	mj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mj {
		goto cd
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mk
	if mk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cd:
	if mg != 1 {
		A = s
		r = q
		goto b2
	}
	ml = 2273
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[10])))
	aK = Fn7955(m, vN)
	a = m.M
	if aK == 0 {
		fX = ml
		goto R
	}
	vO = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	vP = m.G43
	if vO == vP {
		goto gM
	}
	c7 = aK
	e6 = 0
	mq = -2147483647
	mr = E
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e6
	v = Fn7958(m, c7, mr, mq)
	a = m.M
	Fn7932(m, e6)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ms {
		goto ce
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mt
	if mt != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ce:
	if v == 0 {
		fX = ml
		goto R
	}
	mu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	vQ = m.G21
	if mu == vQ {
		goto gO
	}
	vR = m.G20
	if mu != vR {
		goto gP
	}
	mv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if mv != 2 {
		c8 = mv
		goto cf
	}
	mw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(mw)))
	mx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mx {
		my = mw
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mx + 1
	vS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	my = vS
gQ:
	e7 = *(*int32)(unsafe.Add(a, uint32(my)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(e7)))
	if mz <= 1073741823 {
		mG = mz
		mH = dQ
		fa = e7
		goto cg
	}
	c9 = dQ
	da = e7
ch:
	mI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mI {
		br = c9
		b9 = da
		goto F
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mJ
	if mJ == 0 {
		mP = c9
		mQ = v
		mR = da
		goto ci
	}
	br = c9
	b9 = da
F:
	Fn7932(m, q)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mS {
		goto cj
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mT
	if mT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cj:
	v3 = Fn8211(m, c, br)
	a = m.M
	if v3 == -1 {
		goto gL
	}
	A = b9
	r = br
	goto b2
gM:
	e4 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mm {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mm + 1
gR:
	mn = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mn {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mn + 1
gS:
	mo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mo {
		goto ck
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mp
	if mp != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ck:
	c7 = e4
	e6 = e5
	mq = 2
	mr = b + 260
	goto gN
ci:
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
	br = mP
	b9 = mR
	goto F
gT:
	mK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mK {
		goto cl
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mL
	if mL != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cl:
	v0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(v0)+112))
	bq = m.T0[fb].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if bq != 0 {
		goto gU
	}
	qq = 0
	goto aH
cm:
	F = s
	G = v
	H = d
	I = 0
	J = 2273
	K = q
	goto b
gP:
	P = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if P != 0 {
		goto gT
	}
	goto cm
cg:
	*(*int32)(unsafe.Add(a, uint32(fa))) = mG + 1
	c9 = mH
	da = fa
	goto ch
gV:
	dR = *(*int32)(unsafe.Add(a, uint32(v)+16))
	mE = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mE {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = mE + 1
gW:
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	mF = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741824 <= mF {
		c9 = dR
		da = e9
		goto ch
	}
	mG = mF
	mH = dR
	fa = e9
	goto cg
cf:
	if c8 < 3 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	vT = m.G1
	vU = m.G25
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_Format(m, vV, vT+98363, b+96)
	a = m.M
	goto cm
gO:
	mA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if mA == 2 {
		goto gV
	}
	c8 = mA
	goto cf
gX:
	e8 = 0
	mB = 2273
	if !(e8 <= c8) {
		F = s
		G = v
		H = d
		I = e8
		J = mB
		K = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	mC = m.G1
	if c8 == 1 {
		goto gY
	}
	mD = 24710
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mC + mD
	vX = m.G25
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	vZ = m.Env.PyErr_Format(m, vY, mC+49421, b+112)
	a = m.M
	F = s
	G = v
	H = d
	I = e8
	J = mB
	K = q
	goto b
gY:
	mD = 98896
	goto gZ
gU:
	db = m.T0[fb].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if db == 0 {
		qq = 1
		goto aH
	}
	mM = 0
	v1 = m.T0[fb].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	v2 = Fn8223(m, v1, 2)
	a = m.M
	if !(mM <= v2) {
		aW = s
		aX = bq
		aY = P
		aZ = 2273
		a0 = q
		a1 = db
		a2 = mM
		a3 = d
		goto h
	}
	mN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mN {
		br = bq
		b9 = db
		goto F
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mO
	if mO != 0 {
		br = bq
		b9 = db
		goto F
	}
	mP = bq
	mQ = P
	mR = db
	goto ci
gu:
	mU = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= mU {
		mV = mU
		goto gv
	}
	g = A
	h = b
	i = d
	f = c
	j = 2275
	k = r
	goto a
gx:
	wb = m.Env.PyObject_GetAttr(m, c, mW)
	a = m.M
	ca = wb
	goto gy
gz:
	mY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < mY {
		goto cn
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = mZ
	if mZ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cn:
	wc = m.G5
	if ca == wc {
		goto E
	}
	wd = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[2])))
	we = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(we)+72))
	if m1 == 0 {
		goto g0
	}
	wf = m.T0[m1].(func(*base.Module, int32, int32) int32)(m, c, m0)
	a = m.M
	ab = wf
g1:
	if ab != 0 {
		goto g2
	}
	g = A
	h = b
	i = d
	f = c
	j = 2277
	k = r
	goto a
g0:
	wg = m.Env.PyObject_GetAttr(m, c, m0)
	a = m.M
	ab = wg
	goto g1
g2:
	dS = 2277
	m2 = 0
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[4])))
	aL = Fn7955(m, wi)
	a = m.M
	if aL == 0 {
		ad = A
		ae = m2
		af = ab
		ag = d
		ah = 0
		ai = dS
		aj = r
		goto d
	}
	wj = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[16])))
	wk = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(wk)+72))
	if m4 == 0 {
		goto g3
	}
	wl = m.T0[m4].(func(*base.Module, int32, int32) int32)(m, aL, m3)
	a = m.M
	at = wl
g4:
	if at != 0 {
		goto g5
	}
	ad = A
	ae = m2
	af = ab
	ag = d
	ah = aL
	ai = dS
	aj = r
	goto d
g3:
	wm = m.Env.PyObject_GetAttr(m, aL, m3)
	a = m.M
	at = wm
	goto g4
g5:
	m5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m5 {
		goto co
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m6
	if m6 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
co:
	wn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	wo = m.G43
	if wn == wo {
		goto g6
	}
	fe = 0
	dc = at
	nb = -2147483647
	nc = E
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fe
	wp = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = wq
	cb = Fn7958(m, dc, nc, nb)
	a = m.M
	Fn7932(m, fe)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nd {
		goto cp
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ne
	if ne != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cp:
	nf = 0
	if cb != 0 {
		goto g8
	}
	F = A
	G = ab
	H = d
	I = nf
	J = dS
	K = r
	goto b
g6:
	fc = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m7 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < m7 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(fd))) = m7 + 1
g9:
	m8 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < m8 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = m8 + 1
ha:
	m9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m9 {
		goto cq
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = na
	if na != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cq:
	fe = fd
	dc = fc
	nb = 2
	nc = b + 260
	goto g7
g8:
	wr = Fn8211(m, ab, cb)
	a = m.M
	if wr != -1 {
		goto gK
	}
	ng = A
	nh = ab
	ni = nf
	nj = dS
	nk = r
	nl = cb
	goto cb
gB:
	fg = 1
	fh = 0
	goto b4
gC:
	fg = 2
	fh = dT
	goto b4
n:
	bJ = o
	bK = b
	bL = c
	bM = ds
	bN = r
	bO = dt
	bP = du
	bQ = n
	goto j
cr:
	ds = 2281
	dt = bt
	du = 0
	goto n
cs:
	ds = 2285
	dt = U
	du = 0
	goto n
c:
	g = o
	h = b
	i = n
	f = c
	j = S
	k = r
	goto a
ct:
	S = 2291
	goto c
cu:
	F = qk
	G = ql
	H = n
	I = qm
	J = qn
	K = qo
	goto b
cv:
	p9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < p9 {
		goto cw
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qa
	if qa != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cw:
	qb = 2292
	fP = 0
	ye = Fn8220(m)
	a = m.M
	if ye == fP {
		goto hb
	}
	f2 = o
	f3 = fP
	f4 = aS
	f5 = qb
	f6 = r
	f7 = n
	goto Q
cx:
	if pC == 0 {
		goto G
	}
	xS = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[2])))
	xT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(xT)+72))
	if pE == 0 {
		goto hc
	}
	xU = m.T0[pE].(func(*base.Module, int32, int32) int32)(m, c, pD)
	a = m.M
	au = xU
hd:
	if au != 0 {
		goto he
	}
	g = x
	h = b
	i = n
	f = c
	j = 2295
	k = R
	goto a
hf:
	qM = ci
	qN = n
	qO = bw
	qP = 2293
	goto aC
ad:
	xO = m.G31
	if x == xO {
		goto cy
	}
	xP = m.G30
	if x == xP {
		goto cy
	}
	xQ = m.G5
	if x != xQ {
		goto hg
	}
cy:
	xR = m.G31
	pC = base.B2i32(x == xR)
	goto cx
hh:
	oY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < oY {
		goto cz
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oZ
	if oZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cz:
	o0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < o0 {
		goto cA
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = o1
	if o1 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cA:
	if oX == 1 {
		goto hi
	}
	x = o
	R = r
	goto ad
hj:
	oW = 0
	oX = m.Env.PySequence_Contains(m, ch, bv)
	a = m.M
	if oW <= oX {
		goto hh
	}
	fx = bv
	fy = oW
	fz = oV
	fA = ch
	goto b9
o:
	qk = o
	ql = di
	qm = dj
	qn = dk
	qo = r
	goto cu
hk:
	nZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nZ {
		goto cB
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n0
	if n0 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cB:
	if nY != 0 {
		goto hl
	}
	wR = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[2])))
	wS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if n2 == 0 {
		goto hm
	}
	wT = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, c, n1)
	a = m.M
	U = wT
hn:
	if U != 0 {
		goto ho
	}
	S = 2285
	goto c
gE:
	bs = 2
	dd = nw
	dU = bs
	fl = dd
	goto ac
gD:
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
	bs = 1
	dU = bs
	goto ac
cC:
	goto hk
hp:
	fi = dV
	bs = 0
	fj = o
	fk = cd
	dd = cd
	nu = fi
	dU = bs
	nv = fj
	nw = fk
	fl = dd
	goto ac
b6:
	nU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nU {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = nU + 1
hq:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[12])))
	ac = m.Env.PyObject_VectorcallMethod(m, wM, b+260, int32(-2147483647), nV)
	a = m.M
	Fn7932(m, n)
	a = m.M
	if ac != 0 {
		goto hr
	}
	S = 2284
	goto c
gH:
	nC = m.Env.PyErr_Occurred(m)
	a = m.M
	if nC == 0 {
		goto hs
	}
	wB = m.G11
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_GivenExceptionMatches(m, nC, wC)
	a = m.M
	if wD == 0 {
		goto cr
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hs:
	nD = Fn7969(m, fn)
	a = m.M
	if nD == 0 {
		goto cr
	}
	bu = nD
	goto b8
b7:
	S = 2281
	goto c
gF:
	ny = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if ny < 0 {
		goto b7
	}
	nz = ny
	goto gG
gI:
	nG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nG {
		goto cD
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nH
	if nH != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cD:
	nI = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nI {
		goto cE
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nJ
	if nJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cE:
	if nF != 0 {
		goto b6
	}
	nK = 0
	cc = Fn8133(m, o, nK, nK)
	a = m.M
	if cc == 0 {
		S = 2282
		goto c
	}
	cd = Fn8185(m, n, cc, 1)
	a = m.M
	if cd == 0 {
		di = cc
		dj = 0
		dk = 2282
		goto o
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nL {
		goto cF
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nM
	if nM != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cF:
	nN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nN {
		goto cG
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nO
	if nO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cG:
	nP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+56))
	if nQ == 0 {
		goto ht
	}
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	if nR != 0 {
		goto hu
	}
ht:
	wE = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = wE
	wF = m.G1
	wG = m.G10
	wH = *(*int32)(unsafe.Add(a, uint32(wG)))
	wI = m.Env.PyErr_Format(m, wH, wF+67404, b+80)
	a = m.M
hv:
	g = o
	h = b
	i = cd
	f = c
	j = 2283
	k = r
	goto a
hw:
	nS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < nS {
		o = dV
		n = cd
		goto b5
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = nT
	if nT == 0 {
		goto hp
	}
	o = dV
	n = cd
	goto b5
hu:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[14])))
	dV = m.T0[nR].(func(*base.Module, int32, int32) int32)(m, o, wK)
	a = m.M
	if dV != 0 {
		goto hw
	}
	goto hv
hr:
	wN = m.G31
	if ac == wN {
		goto cH
	}
	wO = m.G30
	if ac == wO {
		goto cH
	}
	wP = m.G5
	if ac != wP {
		goto hx
	}
cH:
	wQ = m.G31
	nY = base.B2i32(ac == wQ)
	goto cC
hx:
	nW = 0
	nX = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if nW <= nX {
		nY = nX
		goto cC
	}
	cn = o
	co = b
	cp = c
	cq = 2284
	cr = r
	cs = ac
	ct = nW
	cu = n
	goto k
p:
	if nx == 0 {
		goto hy
	}
	xt = m.G31
	oU = base.B2i32(o == xt)
hz:
	if oU != 0 {
		goto hA
	}
	x = o
	R = r
	goto ad
cI:
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
	goto p
hl:
	xg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	xh = m.G36
	if xg != xh {
		goto hB
	}
	oz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oz {
		aP = n
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = oz + 1
	aP = n
cJ:
	xi = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[23])))
	xj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(xj)+76))
	if oC == 0 {
		goto hC
	}
	xk = m.T0[oC].(func(*base.Module, int32, int32, int32) int32)(m, c, oB, aP)
	a = m.M
	oD = xk
hD:
	oE = 0
	if oE <= oD {
		goto hE
	}
	di = aP
	dj = oE
	dk = 2289
	goto o
hm:
	wU = m.Env.PyObject_GetAttr(m, c, n1)
	a = m.M
	U = wU
	goto hn
ho:
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[4])))
	aM = Fn7955(m, wW)
	a = m.M
	if aM == 0 {
		goto cs
	}
	wX = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[16])))
	wY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if n4 == 0 {
		goto hF
	}
	wZ = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, aM, n3)
	a = m.M
	V = wZ
hG:
	if V != 0 {
		goto hH
	}
	aw = o
	ax = b
	ay = aM
	az = c
	aA = 2285
	aB = r
	aC = U
	aD = 0
	aE = n
	goto e
hF:
	w0 = m.Env.PyObject_GetAttr(m, aM, n3)
	a = m.M
	V = w0
	goto hG
hH:
	n5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < n5 {
		goto cK
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = n6
	if n6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cK:
	w1 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[24])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < n7 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = n7 + 1
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dW
	n8 = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[18])))
	aN = m.Env.PyObject_VectorcallMethod(m, w3, b+260, int32(-2147483646), n8)
	a = m.M
	Fn7932(m, dW)
	a = m.M
	if aN == 0 {
		aW = o
		aX = 0
		aY = V
		aZ = 2286
		a0 = r
		a1 = U
		a2 = n8
		a3 = n
		goto h
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	w4 = m.G17
	if n9 == w4 {
		goto hJ
	}
	w5 = m.G5
	if aN != w5 {
		q1 = o
		q2 = aN
		q3 = n9
		q4 = V
		q5 = 2286
		q6 = r
		q7 = U
		q8 = 0
		q9 = n
		goto aw
	}
hJ:
	w6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	w7 = m.G43
	if w6 == w7 {
		goto hK
	}
	fq = 0
	oe = -2147483647
	df = V
	of = E
hL:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aN
	ce = Fn7958(m, df, of, oe)
	a = m.M
	Fn7932(m, fq)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < og {
		goto cL
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = oh
	if oh != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cL:
	oi = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oi {
		goto cM
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oj
	if oj != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
cM:
	if ce == 0 {
		goto cs
	}
	w8 = Fn8211(m, U, ce)
	a = m.M
	if w8 != -1 {
		goto hM
	}
	fx = ce
	fy = 0
	fz = 2285
	fA = U
	goto b9
hK:
	fo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(V)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < oa {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = oa + 1
hN:
	ob = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ob {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = ob + 1
hO:
	oc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oc {
		goto cN
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = od
	if od != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cN:
	fq = fp
	oe = 2
	df = fo
	of = b + 260
	goto hL
hM:
	ok = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ok {
		goto cO
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ol
	if ol != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cO:
	om = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < om {
		goto cP
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = on
	if on != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cP:
	oo = 2287
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[3])))
	aO = Fn7955(m, xa)
	a = m.M
	if aO == 0 {
		S = oo
		goto c
	}
	xb = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	xc = m.G43
	if xb == xc {
		goto hP
	}
	dg = aO
	ft = 0
	ot = -2147483646
	ou = E
hQ:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ft
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xe
	cf = Fn7958(m, dg, ou, ot)
	a = m.M
	Fn7932(m, ft)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ov {
		goto cQ
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ow
	if ow != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cQ:
	if cf == 0 {
		S = oo
		goto c
	}
	xf = Fn8211(m, c, cf)
	a = m.M
	if xf != -1 {
		goto hR
	}
	di = cf
	dj = 0
	dk = 2287
	goto o
hP:
	fr = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	op = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < op {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = op + 1
hS:
	oq = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < oq {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = oq + 1
hT:
	or = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < or {
		goto cR
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = os
	if os != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cR:
	dg = fr
	ft = fs
	ot = 3
	ou = b + 260
	goto hQ
hR:
	ox = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ox {
		goto p
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oy
	if oy == 0 {
		oS = cf
		goto cI
	}
	goto p
hB:
	oA = m.Env.PyNumber_Long(m, n)
	a = m.M
	if oA != 0 {
		aP = oA
		goto cJ
	}
	S = 2289
	goto c
hC:
	xl = m.Env.PyObject_SetAttr(m, c, oB, aP)
	a = m.M
	oD = xl
	goto hD
hE:
	oF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oF {
		goto cS
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oG
	if oG != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cS:
	oH = 2290
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[3])))
	aQ = Fn7955(m, xn)
	a = m.M
	if aQ == 0 {
		S = oH
		goto c
	}
	xo = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	xp = m.G43
	if xo == xp {
		goto hU
	}
	dh = aQ
	fw = 0
	oM = -2147483646
	oN = E
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fw
	xq = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = xr
	cg = Fn7958(m, dh, oN, oM)
	a = m.M
	Fn7932(m, fw)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oO {
		goto cT
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = oP
	if oP != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
cT:
	if cg == 0 {
		S = oH
		goto c
	}
	xs = Fn8211(m, c, cg)
	a = m.M
	if xs != -1 {
		goto hW
	}
	di = cg
	dj = 0
	dk = 2290
	goto o
hU:
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	oI = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < oI {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = oI + 1
hX:
	oJ = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < oJ {
		goto hY
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = oJ + 1
hY:
	oK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oK {
		goto cU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oL
	if oL != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cU:
	dh = fu
	fw = fv
	oM = 3
	oN = b + 260
	goto hV
hW:
	oQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oQ {
		goto p
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oR
	if oR != 0 {
		goto p
	}
	oS = cg
	goto cI
hy:
	oT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if oT < 0 {
		goto ct
	}
	oU = oT
	goto hz
hA:
	dX = 0
	bv = Fn8133(m, o, dX, dX)
	a = m.M
	if bv == dX {
		goto ct
	}
	oV = 2291
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[8])))
	ch = Fn7955(m, xv)
	a = m.M
	if ch != 0 {
		goto hj
	}
	di = bv
	dj = dX
	dk = oV
	goto o
hi:
	o2 = 2292
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[10])))
	aR = Fn7955(m, xx)
	a = m.M
	if aR == 0 {
		S = o2
		goto c
	}
	xy = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	xz = m.G43
	if xy == xz {
		goto hZ
	}
	dl = aR
	fD = 0
	o7 = -2147483647
	o8 = E
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fD
	w = Fn7958(m, dl, o8, o7)
	a = m.M
	Fn7932(m, fD)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < o9 {
		goto cV
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = pa
	if pa != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cV:
	if w == 0 {
		S = o2
		goto c
	}
	pb = *(*int32)(unsafe.Add(a, uint32(w)+4))
	xA = m.G21
	if pb == xA {
		goto h1
	}
	xB = m.G20
	if pb != xB {
		goto h2
	}
	pc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if pc != 2 {
		dm = pc
		goto cW
	}
	pd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(pd)))
	pe = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < pe {
		pf = pd
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = pe + 1
	xC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	pf = xC
h3:
	fE = *(*int32)(unsafe.Add(a, uint32(pf)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(fE)))
	if pg <= 1073741823 {
		pn = pg
		fH = fE
		po = dY
		goto cX
	}
	dn = fE
	do = dY
cY:
	pp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pp {
		ci = dn
		bw = do
		goto H
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pq
	if pq == 0 {
		pw = dn
		px = do
		py = w
		goto cZ
	}
	ci = dn
	bw = do
H:
	Fn7932(m, r)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pz {
		goto c0
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = pA
	if pA != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c0:
	xN = Fn8211(m, c, bw)
	a = m.M
	if xN == -1 {
		goto hf
	}
	x = ci
	R = bw
	goto ad
hZ:
	fB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < o3 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = o3 + 1
h4:
	o4 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < o4 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = o4 + 1
h5:
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < o5 {
		goto c1
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = o6
	if o6 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c1:
	dl = fB
	fD = fC
	o7 = 2
	o8 = b + 260
	goto h0
cZ:
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
	ci = pw
	bw = px
	goto H
h6:
	pr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pr {
		goto c2
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ps
	if ps != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
c2:
	xK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(xK)+112))
	aS = m.T0[fI].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if aS != 0 {
		goto h7
	}
	p8 = 0
	goto cv
c3:
	ds = 2292
	dt = w
	du = 0
	goto n
h2:
	Q = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if Q != 0 {
		goto h6
	}
	goto c3
cX:
	*(*int32)(unsafe.Add(a, uint32(fH))) = pn + 1
	dn = fH
	do = po
	goto cY
h8:
	dZ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	pl = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pl {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pl + 1
h9:
	fG = *(*int32)(unsafe.Add(a, uint32(w)+20))
	pm = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741824 <= pm {
		dn = fG
		do = dZ
		goto cY
	}
	pn = pm
	fH = fG
	po = dZ
	goto cX
cW:
	if dm < 3 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	xD = m.G1
	xE = m.G25
	xF = *(*int32)(unsafe.Add(a, uint32(xE)))
	xG = m.Env.PyErr_Format(m, xF, xD+98363, b+16)
	a = m.M
	goto c3
h1:
	ph = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ph == 2 {
		goto h8
	}
	dm = ph
	goto cW
ia:
	fF = 0
	pi = 2292
	if dm < fF {
		ds = pi
		dt = w
		du = fF
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dm
	pj = m.G1
	if dm == 1 {
		goto ib
	}
	pk = 24710
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = pj + pk
	xH = m.G25
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_Format(m, xI, pj+49421, b+32)
	a = m.M
	ds = pi
	dt = w
	du = fF
	goto n
ib:
	pk = 98896
	goto ic
h7:
	dp = m.T0[fI].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dp == 0 {
		p8 = 1
		goto cv
	}
	pt = 0
	xL = m.T0[fI].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	xM = Fn8223(m, xL, 2)
	a = m.M
	if !(pt <= xM) {
		d1 = o
		d2 = Q
		cm = dp
		d3 = n
		d4 = 0
		d5 = aS
		d6 = 2292
		d7 = pt
		d8 = r
		goto s
	}
	pu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pu {
		ci = dp
		bw = aS
		goto H
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pv
	if pv != 0 {
		ci = dp
		bw = aS
		goto H
	}
	pw = dp
	px = aS
	py = Q
	goto cZ
hg:
	pB = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= pB {
		pC = pB
		goto cx
	}
	g = x
	h = b
	i = n
	f = c
	j = 2294
	k = R
	goto a
c4:
	bJ = x
	bK = b
	bL = c
	bM = 2295
	bN = R
	bO = au
	bP = 0
	bQ = n
	goto j
G:
	p6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if p6 <= 1073741823 {
		goto id
	}
	bb = x
	bc = b
	bd = c
	be = n
	bf = R
	goto q
hc:
	xV = m.Env.PyObject_GetAttr(m, c, pD)
	a = m.M
	au = xV
	goto hd
he:
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[4])))
	aT = Fn7955(m, xX)
	a = m.M
	if aT == 0 {
		goto c4
	}
	xY = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[16])))
	xZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if pG == 0 {
		goto ie
	}
	x0 = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, aT, pF)
	a = m.M
	av = x0
ig:
	if av != 0 {
		goto ih
	}
	aw = x
	ax = b
	ay = aT
	az = c
	aA = 2295
	aB = R
	aC = au
	aD = 0
	aE = n
	goto e
ie:
	x1 = m.Env.PyObject_GetAttr(m, aT, pF)
	a = m.M
	av = x1
	goto ig
ih:
	pH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < pH {
		goto c5
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = pI
	if pI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c5:
	x2 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x3 = m.G43
	if x2 == x3 {
		goto ii
	}
	fL = 0
	pN = -2147483647
	dq = av
	pO = E
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x5
	cj = Fn7958(m, dq, pO, pN)
	a = m.M
	Fn7932(m, fL)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pP {
		goto c6
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pQ
	if pQ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
c6:
	if cj == 0 {
		goto c4
	}
	x6 = Fn8211(m, au, cj)
	a = m.M
	if x6 != -1 {
		goto ik
	}
	qe = x
	qf = cj
	qg = 0
	qh = 2295
	qi = R
	qj = au
	goto gJ
ii:
	fJ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(av)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pJ {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = pJ + 1
il:
	pK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pK {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pK + 1
im:
	pL = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pL {
		goto c7
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pM
	if pM != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c7:
	fL = fK
	pN = 2
	dq = fJ
	pO = b + 260
	goto ij
ik:
	pR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < pR {
		goto c8
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = pS
	if pS != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c8:
	pT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < pT {
		goto c9
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = pU
	if pU != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
c9:
	pV = 2297
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[3])))
	aU = Fn7955(m, x8)
	a = m.M
	if aU == 0 {
		g = x
		h = b
		i = n
		f = c
		j = pV
		k = R
		goto a
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ya = m.G43
	if x9 == ya {
		goto in
	}
	dr = aU
	p0 = -2147483646
	fO = 0
	p1 = E
io:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fO
	yb = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yc
	ck = Fn7958(m, dr, p1, p0)
	a = m.M
	Fn7932(m, fO)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < p2 {
		goto da
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = p3
	if p3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
da:
	if ck != 0 {
		goto ip
	}
	g = x
	h = b
	i = n
	f = c
	j = pV
	k = R
	goto a
in:
	fM = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	pW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pW {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = pW + 1
iq:
	pX = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pX {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = pX + 1
ir:
	pY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < pY {
		goto db
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = pZ
	if pZ != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
db:
	dr = fM
	p0 = 3
	fO = fN
	p1 = b + 260
	goto io
ip:
	yd = Fn8211(m, c, ck)
	a = m.M
	if yd == -1 {
		qk = x
		ql = ck
		qm = 0
		qn = 2297
		qo = R
		goto cu
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < p4 {
		goto G
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = p5
	if p5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto G
id:
	p7 = p6 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p7
	cv = x
	cw = b
	cx = c
	dz = p7
	cy = n
	dA = c
	cz = R
	goto K
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p8
	qc = m.G1
	if aS != 0 {
		goto is
	}
	qd = 24710
it:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qc + qd
	yf = m.G25
	yg = *(*int32)(unsafe.Add(a, uint32(yf)))
	yh = m.Env.PyErr_Format(m, yg, qc+49421, b+48)
	a = m.M
	f2 = o
	f3 = fP
	f4 = aS
	f5 = qb
	f6 = r
	f7 = n
	goto Q
is:
	qd = 98896
	goto it
dB:
	qu = 98896
	goto dC
t:
	qH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qH {
		qK = p
		qL = q
		goto aD
	}
	qI = p
	f1 = qH + 1
	qJ = q
	goto aE
dz:
	yo = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	yp = m.G43
	if yo == yp {
		goto iu
	}
	dv = aV
	qB = -2147483646
	f0 = 0
	qC = E
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f0
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = yr
	cl = Fn7958(m, dv, qC, qB)
	a = m.M
	Fn7932(m, f0)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < qD {
		goto dc
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = qE
	if qE != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dc:
	if cl != 0 {
		goto iw
	}
	g = p
	h = b
	i = d
	f = c
	j = qw
	k = q
	goto a
iu:
	fY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < qx {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = qx + 1
ix:
	qy = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < qy {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = qy + 1
iy:
	qz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < qz {
		goto dd
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = qA
	if qA != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dd:
	dv = fY
	qB = 3
	f0 = fZ
	qC = b + 260
	goto iv
iw:
	ys = Fn8211(m, c, cl)
	a = m.M
	if ys == -1 {
		F = p
		G = cl
		H = d
		I = 0
		J = 2268
		K = q
		goto b
	}
	qF = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < qF {
		goto t
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = qG
	if qG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	goto t
dx:
	qU = 98896
	goto dy
du:
	ri = 98896
	goto dv
ds:
	rt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if !(rt <= 1073741823) {
		g = a4
		h = a5
		i = ba
		f = a6
		j = a7
		k = a8
		goto a
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ru
	if ru != 0 {
		g = a4
		h = a5
		i = ba
		f = a6
		j = a7
		k = a8
		goto a
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	g = a4
	h = a5
	i = ba
	f = a6
	j = a7
	k = a8
	goto a
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, Kq, b, c, b8, Kr, Ks, op, iv, Kt, Ku, Kv, cI, oq, iw, Kw int32
	var Kx, fN, or, os, ot, ou, ix, ov, Ky, ow, iy, Kz, ox, KA, KB, x int32
	var oy, KC, KD, oz, oA, oB, oC, oD, fO, KE, oE, KF, iz, fP, fQ, fR int32
	var oF, oG, iA, KG, KH, oH, iB, KI, KJ, oI, iC, KK, KL, oJ, iD, KM int32
	var KN, oK, iE, KO, KP, oL, iF, KQ, KR, oM, iG, KS, KT, oN, iH, KU int32
	var KV, dF, dG, t, b9, dH, dI, bC, KW, KX, oO, KY, iI, oP, iJ, oQ int32
	var iK, oR, iL, oS, oT, KZ, K0, K1, oU, oV, oW, oX, fS, fT, oY, oZ int32
	var o0, K2, iM, K3, dJ, o1, K4, o2, o3, K5, K6, K7, iN, K8, iO, dK int32
	var o4, o5, o6, K9, iP, La, dL, o7, o8, Lb, Lc, Ld, o9, iQ, fU, pa int32
	var pb, pc, pd, pe, Le, iR, Lf, dM, pf, pg, Lg, Lh, Li, iS, iT, ph int32
	var fV, Lj, pi, Lk, pj, Ll, Lm, aI, pk, pl, iU, pm, pn, po, Ln, Lo int32
	var dN, dO, pp, pq, iV, iW, pr, ps, fW, bD, fX, ca, Lp, ad, pt, pu int32
	var pv, pw, dP, Lq, Lr, Ls, Lt, px, py, pz, pA, pB, Lu, iX, Lv, dQ int32
	var pC, pD, Lw, Lx, Ly, pE, aJ, Lz, pF, LA, pG, LB, LC, iY, pH, pI int32
	var pJ, iZ, LD, LE, i0, dR, pK, pL, i1, i2, i3, pM, pN, fY, bE, fZ int32
	var LF, LG, V, pO, pP, i4, pQ, pR, i5, LH, LI, LJ, LK, pS, f0, dS int32
	var pT, f1, pU, LL, LM, pV, pW, pX, f2, i6, LN, LO, bF, LP, pY, LQ int32
	var pZ, LR, LS, aK, p0, p1, LT, LU, i7, dT, p2, p3, i8, i9, p4, p5 int32
	var f3, cb, f4, dU, LV, p6, LW, p7, p8, LX, p9, ja, LY, qa, LZ, L0 int32
	var az, jb, qb, Ma, qc, jc, Mb, qd, Mc, Md, cJ, Me, Mf, Mg, f5, qe int32
	var qf, qg, qh, jd, qi, qj, f6, qk, ql, Mh, qm, je, Mi, qn, Mj, Mk int32
	var aL, qo, qp, Ml, qq, Mm, jf, Mn, Mo, f7, Mp, qr, qs, qt, qu, qv int32
	var qw, qx, dV, cK, qy, Mq, Mr, Ms, jg, f8, qz, qA, qB, qC, Mt, qD int32
	var jh, Mu, qE, Mv, Mw, ak, Mx, My, Mz, MA, qF, qG, qH, qI, qJ, qK int32
	var qL, MB, qM, ji, MC, qN, MD, ME, al, qO, f9, qP, qQ, MF, MG, qR int32
	var qS, jj, qT, qU, qV, ga, qW, qX, qY, MH, jk, MI, dW, qZ, q0, q1 int32
	var q2, MJ, MK, ML, jl, MM, dX, jm, q3, q4, q5, MN, jn, MO, dY, q6 int32
	var q7, MP, MQ, MR, q8, jo, gb, q9, ra, MS, cc, MT, dZ, MU, MV, jp int32
	var MW, MX, MY, MZ, rb, aM, M0, M1, M2, M3, M4, jq, rc, rd, gc, re int32
	var gd, d0, rf, ge, rg, M5, M6, M7, rh, jr, M8, ri, M9, Na, aN, rj int32
	var rk, rl, Nb, Nc, cL, rm, rn, js, ro, rp, jt, Nd, Ne, rq, rr, rs int32
	var Nf, rt, ju, Ng, ru, Nh, Ni, am, rv, rw, jv, Nj, Nk, cM, rx, jw int32
	var ry, rz, rA, jx, rB, Nl, Nm, rC, rD, rE, cd, rF, jy, Nn, No, ae int32
	var rG, Np, Nq, rH, rI, rJ, rK, jz, gf, Nr, rL, rM, Ns, jA, gg, gh int32
	var gi, rN, cN, aO, d1, bG, cO, Nt, Nu, rO, Nv, jB, rP, jC, rQ, jD int32
	var rR, jE, rS, rT, Nw, Nx, Ny, cP, rU, rV, Nz, rW, NA, rX, NB, NC int32
	var an, jF, rY, jG, ND, NE, cQ, rZ, jH, r0, r1, r2, r3, NF, NG, r4 int32
	var r5, r6, NH, r7, jI, NI, r8, NJ, NK, ao, r9, sa, d2, NL, NM, jJ int32
	var sb, jK, sc, sd, se, NN, NO, NP, bH, NQ, sf, NR, sg, NS, NT, jL int32
	var sh, si, sj, jM, NU, NV, jN, d3, sk, sl, jO, jP, jQ, sm, sn, d4 int32
	var gj, gk, NW, so, jR, sp, sq, NX, NY, sr, jS, NZ, ss, N0, N1, aP int32
	var st, N2, su, jT, N3, sv, N4, N5, cR, N6, N7, N8, N9, sw, gl, Oa int32
	var sx, sy, sz, sA, sB, sC, gm, sD, Ob, sE, jU, Oc, sF, Od, Oe, W int32
	var sG, sH, Of, Og, sI, sJ, sK, gn, Oh, sL, Oi, gp, gq, jV, gr, sM int32
	var y, d5, ce, bI, Oj, Ok, sN, Ol, jW, sO, jX, sP, jY, sQ, jZ, sR int32
	var sS, Om, On, Oo, sT, sU, Op, sV, j0, Oq, sW, Or, Os, L, sX, sY int32
	var Ot, j1, Ou, d6, sZ, s0, Ov, Ow, Ox, s1, aQ, Oy, s2, Oz, s3, OA int32
	var OB, aR, s4, s5, s6, s7, OC, OD, j2, j3, s8, s9, ta, tb, tc, d7 int32
	var cS, td, OE, OF, te, tf, tg, th, ti, OG, OH, gs, tj, tk, j4, tl int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, tv, gt, gu, tw, tx, ty, OI int32
	var j5, OJ, d8, tz, OK, tA, tB, OL, OM, ON, j6, OO, j7, d9, tC, tD int32
	var tE, OP, j8, OQ, ea, tF, tG, OR, OS, OT, tH, j9, gv, tI, tJ, gw int32
	var eb, tK, gx, tL, OU, OV, gy, gz, gA, gB, bJ, ec, bK, cT, OW, tM int32
	var ka, OX, tN, OY, OZ, aA, tO, tP, O0, kb, O1, ed, tQ, tR, O2, O3 int32
	var O4, tS, aS, O5, tT, O6, tU, O7, O8, cU, tV, tW, O9, Pa, Pb, tX int32
	var gC, gD, tY, tZ, t0, t1, t2, t3, t4, t5, cV, t6, kc, Pc, Pd, af int32
	var t7, t8, t9, Pe, Pf, ua, ub, uc, gE, ud, Pg, ue, Ph, uf, kd, ug int32
	var uh, ui, bL, bM, Pi, Pj, uj, Pk, ke, uk, kf, ul, um, kg, kh, un int32
	var aT, uo, ee, ef, gF, up, uq, ur, Pl, ki, Pm, eg, us, Pn, ut, Po int32
	var Pp, Pq, uu, uv, Pr, Ps, Pt, kj, Pu, eh, kk, uw, ux, uy, uz, Pv int32
	var Pw, uA, bN, cW, uB, uC, kl, uD, uE, ei, ej, ek, cX, uF, gG, Px int32
	var Py, gH, uG, uH, uI, uJ, Pz, uK, km, PA, uL, PB, PC, ap, uM, uN int32
	var kn, PD, PE, gI, uO, ko, uP, uQ, uR, kp, uS, uT, PF, uU, kq, PG int32
	var uV, PH, PI, aq, uW, uX, el, PJ, PK, uY, uZ, kr, u0, u1, u2, gJ int32
	var u3, u4, u5, PL, ks, PM, em, u6, PN, PO, u7, kt, PP, u8, PQ, u9 int32
	var va, PR, PS, PT, ku, PU, en, kv, vb, vc, PV, PW, vd, PX, ar, ve int32
	var vf, vg, PY, PZ, vh, vi, kw, vj, vk, vl, gK, vm, vn, vo, P0, kx int32
	var P1, eo, vp, vq, vr, vs, P2, P3, P4, ky, P5, kz, ep, vt, vu, P6 int32
	var bO, vv, P7, P8, P9, Qa, Qb, vw, Qc, eq, Qd, Qe, kA, Qf, Qg, Qh int32
	var vx, aU, Qi, Qj, Qk, Ql, Qm, Qn, kB, vy, vz, gL, vA, Qo, vB, kC int32
	var Qp, vC, Qq, Qr, ag, vD, vE, vF, vG, Qs, Qt, Qu, Qv, Qw, vH, gM int32
	var vI, kD, vJ, vK, vL, kE, vM, vN, kF, vO, Qx, vP, kG, Qy, vQ, Qz int32
	var QA, X, vR, QB, QC, vS, vT, vU, kH, vV, gN, QD, vW, QE, kI, gO int32
	var gP, gQ, vX, er, z, cf, bP, QF, QG, vY, QH, kJ, vZ, kK, v0, kL int32
	var v1, kM, v2, v3, QI, QJ, QK, v4, v5, QL, v6, kN, QM, v7, QN, QO int32
	var N, v8, v9, QP, kO, QQ, es, wa, wb, QR, QS, QT, wc, aV, QU, wd int32
	var QV, we, QW, QX, aW, wf, wg, wh, wi, QY, QZ, kP, kQ, wj, wk, wl int32
	var wm, wn, wo, et, cY, Q0, Q1, wp, wq, wr, ws, wt, Q2, Q3, gR, wu int32
	var wv, kR, ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, gS, gT int32
	var wI, wJ, wK, Q4, kS, Q5, eu, wL, Q6, wM, wN, Q7, Q8, Q9, kT, Ra int32
	var kU, ev, wO, wP, wQ, Rb, kV, Rc, ew, wR, wS, Rd, Re, Rf, wT, kW int32
	var gU, wU, wV, gV, ex, wW, gW, wX, Rg, Rh, Ri, wY, kX, Rj, wZ, Rk int32
	var Rl, cZ, Rm, w0, Rn, w1, Ro, Rp, cg, kY, w2, w3, Rq, Rr, w4, w5 int32
	var w6, c0, Rs, Rt, w7, w8, as, kZ, w9, xa, xb, xc, Ru, Rv, u, xd int32
	var k0, xe, xf, xg, ey, xh, Rw, Rx, Ry, Rz, RA, xi, RB, RC, RD, RE int32
	var RF, RG, gX, RH, RI, RJ, RK, xj, RL, RM, xk, RN, k1, RO, RP, xl int32
	var RQ, RR, xm, RS, k2, RT, RU, RV, RW, RX, RY, RZ, xn, xo, ez, xp int32
	var xq, R0, R1, bQ, R2, xr, R3, xs, R4, R5, k3, xt, xu, xv, k4, R6 int32
	var R7, k5, eA, xw, xx, k6, k7, k8, xy, xz, eB, gY, gZ, R8, xA, k9 int32
	var xB, xC, R9, Sa, xD, la, Sb, xE, Sc, Sd, aX, lb, lc, xF, Se, xG int32
	var ld, Sf, xH, Sg, Sh, c1, Si, Sj, Sk, Sl, xI, c2, Sm, xJ, xK, xL int32
	var xM, xN, xO, le, c3, Sn, So, Sp, xP, eC, Sq, Sr, Ss, St, xQ, xR int32
	var xS, Su, xT, Sv, Sw, xU, lf, lg, lh, li, aB, g0, bR, c4, Sx, xV int32
	var lj, Sy, xW, Sz, SA, at, xX, g1, xY, xZ, SB, SC, x0, x1, lk, x2 int32
	var x3, x4, g2, x5, x6, x7, SD, ll, SE, eD, x8, x9, ya, yb, SF, SG int32
	var SH, lm, SI, eE, ln, yc, yd, SJ, SK, ye, SL, ch, SM, eF, SN, SO int32
	var lo, SP, SQ, SR, SS, yf, aY, ST, SU, SV, SW, SX, lp, yg, yh, g3 int32
	var yi, SY, SZ, yj, g4, yk, yl, eG, S0, S1, S2, S3, ym, yn, yo, c5 int32
	var yp, yq, S4, S5, au, yr, ys, S6, S7, S8, S9, yt, yu, Ta, Tb, Tc int32
	var lq, Td, Te, g5, eH, yv, g6, yw, Tf, Tg, yx, yy, yz, g7, yA, yB int32
	var Th, yC, Ti, yD, lr, yE, yF, Tj, yG, yH, Tk, ls, yI, g8, yJ, yK int32
	var yL, Tl, lt, Tm, eI, yM, yN, Tn, To, Tp, yO, aZ, Tq, yP, Tr, yQ int32
	var Ts, Tt, lu, yR, yS, lv, Tu, Tv, lw, eJ, yT, yU, lx, ly, lz, yV int32
	var yW, bS, g9, ha, Tw, Tx, yX, yY, yZ, lA, y0, y1, hb, y2, y3, eK int32
	var Ty, Tz, TA, TB, y4, y5, y6, hc, y7, TC, y8, y9, TD, TE, za, c6 int32
	var hd, zb, zc, zd, ze, zf, zg, zh, lB, TF, lC, eL, eM, zi, eN, zj int32
	var zk, TG, c7, zl, zm, lD, zn, TH, TI, zo, zp, zq, zr, TJ, lE, TK int32
	var eO, zs, zt, TL, TM, TN, zu, a0, TO, zv, TP, zw, TQ, TR, a1, zx int32
	var zy, zz, TS, TT, lF, eP, zA, zB, lG, lH, zC, zD, he, ci, hf, TU int32
	var TV, bT, hg, zE, zF, zG, zH, TW, zI, lI, TX, zJ, TY, TZ, a2, zK int32
	var T1, zL, T2, zM, T3, T4, zN, zO, zP, zQ, zR, zS, zT, T5, zU, lJ int32
	var T6, zV, T7, T8, a3, zW, zX, T9, Ua, Ub, hh, zY, zZ, lK, z0, z1 int32
	var z2, z3, z4, Uc, Ud, Ue, Uf, Ug, z5, z6, Uh, Ui, Uj, Uk, z7, lL int32
	var Ul, z8, Um, Un, a4, z9, Aa, Uo, Ab, lM, Up, Uq, Ac, hi, Ad, Ae int32
	var Af, Ag, eQ, lN, Ah, Ai, Aj, Ur, lO, Us, eR, Ak, Ut, Al, Am, Uu int32
	var Uv, Uw, lP, Ux, eS, lQ, An, Ao, Uy, Uz, Ap, UA, UB, Aq, lR, Ar int32
	var As, eT, UC, UD, UE, UF, At, Au, Av, UG, Aw, lS, UH, Ax, UI, UJ int32
	var a5, Ay, Az, UK, UL, UM, hj, AA, AB, lT, AC, AD, AE, AF, AG, UN int32
	var AH, lU, UO, AI, UP, UQ, a6, AJ, AK, UR, AL, US, UT, UU, AM, hk int32
	var hl, AN, AO, AP, AQ, AR, AS, c8, AT, hm, UV, UW, ah, AU, AV, AW int32
	var AX, UX, UY, AY, AZ, A0, hn, UZ, A1, U0, A2, lV, A3, A4, A5, bU int32
	var bV, U1, U2, A6, U3, lW, A7, lX, A8, A9, lY, lZ, cj, Ba, eU, eV int32
	var ho, Bb, Bc, Bd, U4, l3, U5, eW, Be, U6, Bf, Bg, U7, U8, U9, l4 int32
	var Va, eX, l5, Bh, Bi, Bj, Bk, Vb, Vc, Bl, c9, da, Bm, Bn, Bo, Bp int32
	var Bq, eY, eZ, Vd, Br, l6, Ve, Bs, Vf, Vg, a7, Bt, Bu, Bv, Vh, Vi int32
	var Y, Bw, Bx, l7, By, Bz, BA, Vj, e0, Vk, Vl, l8, Vm, Vn, Vo, BB int32
	var a8, Vp, Vq, Vr, Vs, Vt, Vu, l9, BC, BD, BE, e1, BF, BG, Vv, hp int32
	var e2, Vw, hq, Vx, Vy, Z, Vz, BH, VA, BI, VB, VC, ma, BJ, BK, hr int32
	var mb, BL, BM, VD, bW, VE, e3, VF, VG, mc, VH, VI, VJ, BN, a9, VK int32
	var VL, VM, VN, VO, VP, md, BO, BP, hs, BQ, VQ, BR, me, VR, BS, VS int32
	var VT, db, VU, BT, VV, BU, VW, VX, VY, VZ, BV, BW, mf, BX, BY, V0 int32
	var V1, BZ, V2, mg, V3, e4, B0, B1, V4, V5, V6, B2, ba, V7, B3, V8 int32
	var B4, V9, Wa, bb, B5, B6, Wb, Wc, e5, e6, B7, B8, mh, mi, B9, Ca int32
	var ck, ht, bX, hu, Wd, We, Cb, Cc, Cd, Ce, Cf, mj, Cg, Ch, e7, Wf int32
	var Wg, Wh, Wi, Ci, Cj, Ck, dc, Cl, Cm, Wj, Wk, mk, Cn, Co, Cp, Wl int32
	var ml, Cq, Cr, Cs, mm, Ct, Cu, hv, Wm, Wn, Cv, Wo, Wp, Cw, hw, Cx int32
	var Cy, Wq, mn, Cz, CA, mo, Wr, CB, mp, CC, e8, Ws, bY, CD, CE, mq int32
	var mr, CF, CG, CH, Wt, CI, ms, Wu, CJ, Wv, Ww, dd, CK, CL, Wx, CM int32
	var Wy, CN, Wz, WA, CO, CP, CQ, CR, mt, CS, CT, WB, WC, de, WD, CU int32
	var WE, CV, WF, WG, mu, mv, CW, CX, hx, CY, CZ, C0, WH, WI, WJ, C1 int32
	var C2, WK, mw, WL, e9, C3, C4, WM, WN, WO, C5, aa, WP, C6, WQ, C7 int32
	var WR, WS, bc, C8, C9, WT, WU, mx, fa, Da, Db, my, mz, Dc, Dd, hy int32
	var hz, cl, WV, WW, De, hA, Df, Dg, Dh, Di, Dj, mA, Dk, Dl, fb, WX int32
	var WY, WZ, W0, Dm, Dn, Do, df, Dp, Dq, W1, W2, Dr, dg, Ds, Dt, Du int32
	var Dv, Dw, Dx, Dy, Dz, DA, mB, W3, mC, dh, fc, DB, fd, DC, DD, W4 int32
	var DE, DF, DG, mD, DH, DI, W5, DJ, mE, W6, DK, W7, W8, bd, W9, DL int32
	var DM, Xa, DN, Xb, Xc, DO, DP, DQ, DR, be, Xd, DS, mF, Xe, DT, Xf int32
	var Xg, bf, DU, DV, DW, Xh, Xi, hB, DX, DY, mG, DZ, D0, D1, D2, D3 int32
	var hC, D4, Xj, D5, mH, Xk, Xl, hD, hE, D6, D7, D8, D9, Xm, Ea, mI int32
	var Xn, Eb, Xo, Xp, bZ, Xq, Ec, mJ, Xr, Ed, Xs, Xt, Ee, Ef, Eg, Eh int32
	var Xu, Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, Ei, mK, mL, mM, mN, Ej int32
	var XE, hF, mO, XF, XG, b0, XH, Ek, XI, El, XJ, XK, bg, Em, En, XL int32
	var XM, mP, fe, Eo, Ep, mQ, mR, Eq, Er, hG, cm, hH, mS, XN, Es, XO int32
	var Et, Eu, mT, XP, XQ, Ev, mU, XR, Ew, XS, XT, aC, Ex, XU, Ey, mV int32
	var XV, Ez, XW, XX, di, XY, XZ, X0, hI, EA, EB, EC, ED, mW, EE, EF int32
	var EG, EH, X1, EI, mX, X2, EJ, X3, X4, av, ff, hJ, EK, X5, X6, b1 int32
	var X7, EL, X8, EM, X9, Ya, bh, EN, EO, Yb, Yc, mY, mZ, EP, EQ, ER int32
	var ES, ET, m0, fg, EU, Yd, fh, EV, EW, Ye, Yf, Yg, EX, hK, Yh, EY int32
	var EZ, E0, E1, E2, E3, m1, E4, Yi, Yj, E5, m2, Yk, E6, Yl, Ym, ab int32
	var E7, Yn, Yo, E8, E9, Fa, Fb, Fc, hL, Fd, Fe, Ff, Yp, Fg, Yq, m3 int32
	var hM, hN, hO, Fh, fi, F, cn, bi, Yr, Ys, Fi, Yt, m4, Fj, m5, Fk int32
	var m6, Fl, m7, Fm, Fn, Yu, Yv, Yw, Fo, Fp, Fq, Yx, m8, Yy, fj, Fr int32
	var Fs, Yz, YA, YB, Ft, bj, YC, Fu, YD, Fv, YE, YF, m9, Fw, Fx, na int32
	var YG, YH, nb, fk, Fy, Fz, nc, nd, ne, FA, FB, b2, hP, hQ, YI, YJ int32
	var b3, FC, FD, nf, FE, FF, YK, FG, ng, YL, FH, YM, YN, dj, YO, FI int32
	var YP, FJ, YQ, YR, FK, FL, FM, FN, nh, FO, FP, FQ, FR, FS, FT, fl int32
	var hR, FU, FV, FW, YS, ni, YT, fm, FX, YU, FY, FZ, YV, YW, YX, nj int32
	var YY, nk, fn, F0, F1, F2, YZ, nl, Y0, fo, F3, F4, Y1, Y2, Y3, F5 int32
	var nm, hS, F6, F7, Y4, Y5, Y6, b4, Y7, F8, Y8, F9, Y9, Za, bk, Ga int32
	var Gb, Gc, Zb, Zc, fp, fq, Gd, Ge, nn, no, Gf, Gg, hT, hU, co, fr int32
	var Zd, Gh, Gi, Gj, Ze, Gk, Zf, Gl, np, Zg, Gm, Zh, Zi, ac, Gn, Zj int32
	var Go, nq, Zk, Gp, Zl, Zm, dk, nr, Zn, Zo, Zp, Zq, Gq, Gr, Gs, Gt int32
	var Gu, Gv, hV, Gw, Gx, Gy, Gz, GA, fs, Zr, Zs, Zt, Zu, GB, GC, GD int32
	var ns, Zv, nt, GE, Zw, Zx, Zy, GF, GG, Zz, ZA, ZB, nu, ZC, GH, GI int32
	var ZD, GJ, nv, ZE, GK, ZF, ZG, bl, GL, ZH, ZI, GM, GN, GO, nw, hW int32
	var GP, ZJ, GQ, nx, ny, nz, nA, GR, GS, G, GT, hX, GU, aw, ZK, ZL int32
	var GV, ZM, nB, GW, nC, GX, GY, nD, hY, nE, GZ, ZN, ZO, ZP, G2, G3 int32
	var ft, ZQ, ZR, ZS, ZT, G4, G7, G8, nF, ZU, ZV, hZ, G9, Ha, Hb, nG int32
	var Hc, Hd, ZW, nH, ZX, fu, He, Hf, ZY, ZZ, Z0, Hg, bm, Z1, Hh, Z2 int32
	var Hi, Z3, Z4, bn, Hj, Hk, Hl, Z5, Z6, nI, fv, Hm, Hn, nJ, nK, Ho int32
	var Hp, h0, cp, h1, Z7, Z8, cq, h2, Hq, Hr, Hs, Ht, Hu, Z9, aaa, aab int32
	var aac, Hv, Hw, Hx, h3, Hy, Hz, aad, h4, aae, dl, h5, HA, HB, HC, fw int32
	var aaf, dm, h6, aag, aah, HD, HE, HF, aai, nL, aaj, fx, HG, HH, aak, aal int32
	var aam, nM, h7, aan, HI, aao, HJ, aap, aaq, bo, nN, nO, HK, HL, HM, aar int32
	var aas, fy, fz, HN, HO, nP, nQ, HP, HQ, h8, b5, cr, h9, aat, b6, HR int32
	var HS, HT, HU, nR, aau, HV, nS, aav, HW, aaw, aax, bp, aay, HX, aaz, HY int32
	var aaA, aaB, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, cs, ia, H9, Ia int32
	var Ib, Ic, aaC, nT, aaD, fA, Id, Ie, aaE, aaF, aaG, nU, fB, aaH, If, Ig int32
	var Ih, aaI, nV, aaJ, fC, Ii, Ij, aaK, aaL, aaM, nW, ct, aaN, aaO, fD, Ik int32
	var ib, Il, aaP, Im, aaQ, aaR, aaS, nX, ic, In, Io, Ip, nY, Iq, id, Ir int32
	var Is, H, I, J, K, It, Iu, bq, br, Iv, Iw, nZ, ie, n0, Ix, Iy int32
	var Iz, cu, IA, ig, IB, IC, ID, aaT, n1, aaU, fE, IE, aaV, IF, IG, aaW int32
	var aaX, aaY, n2, aaZ, n3, fF, IH, II, aa0, aa1, IJ, ih, ii, IK, IL, IM int32
	var IN, dn, IO, n4, aa2, aa3, ij, IP, IQ, IR, IS, IT, IU, IV, IW, IX int32
	var IY, IZ, I0, I1, n5, aD, ax, ay, I2, I3, I4, A, B, C, b7, bs int32
	var bt, I5, aa4, I6, n6, aa5, I7, aa6, aa7, O, I8, I9, aa8, n7, aa9, fG int32
	var Ja, Jb, aba, abb, abc, Jc, bu, abd, Jd, abe, Je, abf, abg, bv, Jf, Jg int32
	var Jh, Ji, abh, abi, n8, n9, Jj, Jk, Jl, Jm, Jn, fH, do, Jo, abj, abk int32
	var Jp, Jq, Jr, Js, Jt, abl, abm, ik, Ju, Jv, oa, Jw, Jx, Jy, Jz, JA int32
	var JB, JC, JD, JE, JF, JG, o, p, JH, fI, fJ, ob, oc, P, Q, R int32
	var S, JI, aE, aF, aG, aH, JJ, cv, cw, bw, cx, cy, cz, JK, JL, il int32
	var im, in, io, ip, iq, dp, dq, dr, ds, dt, du, dv, dw, dx, JM, JN int32
	var cA, cB, cC, cD, cE, cF, cG, cH, JO, JP, d, e, JQ, h, i, g int32
	var j, k, l, n, ir, JR, JS, JT, JU, JV, JW, bx, by, bz, bA, bB int32
	var dy, dz, dA, dB, dC, JX, JY, q, r, f, s, abn, JZ, J0, abo, ai int32
	var abp, aj, abq, abr, abs, abt, J1, abu, J2, od, J3, oe, of, J4, J5, og int32
	var J6, abv, fK, J7, oh, oi, J8, abw, J9, oj, dD, abx, aby, abz, is, ok int32
	var Ka, ol, Kb, abA, Kc, om, Kd, abB, Ke, fL, on, abC, oo, it, Kf, Kg int32
	var iu, Kh, Ki, Kj, abD, abE, dE, fM, Kk, Kl, abF, abG, Km, Kn, Ko, Kp int32
	var v, D, E, T, U int32
	_, _, _, _, _, _ = P9, Qu, RE, Ug, Xy, XD
	w = 0
	Kq = m.G0
	b = Kq - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	b8 = b + 108
	Kr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch Kr {
	case 0:
		goto hm
	case 1:
		goto hn
	case 2:
		goto ho
	case 3:
		goto hp
	case 4:
		goto hq
	case 5:
		goto hr
	case 6:
		goto hs
	case 7:
		goto ht
	case 8:
		goto hu
	case 9:
		goto hv
	case 10:
		goto hw
	case 11:
		goto hx
	case 12:
		goto hy
	case 13:
		goto hz
	default:
		T = b
		U = w
	}
i:
	m.G0 = T + 128
	return U
e:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = -1
	Fn9109(m, v)
	a = m.M
	T = D
	U = E
	goto i
d:
	abn = *(*int32)(unsafe.Add(a, uint32(r)+88))
	if abn == 0 {
		goto hA
	}
	JZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J0 = *(*int32)(unsafe.Add(a, uint32(JZ)+88))
	if J0 != 0 {
		goto hB
	}
	ai = 0
hC:
	abp = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(abp)))
	if ai == aj {
		goto hD
	}
	abq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	abr = *(*int32)(unsafe.Add(a, uint32(abq)+84))
	if -1 < abr {
		goto al
	}
	abs = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if abs&64 == 0 {
		goto al
	}
	abt = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	J1 = *(*int32)(unsafe.Add(a, uint32(abt)+84))
	if -1 < J1 {
		goto bT
	}
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if abu&64 == 0 {
		goto bT
	}
	J2 = 1
	if ai == aj {
		fK = J2
		goto w
	}
	od = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if od == 0 {
		goto hE
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(od)+8))
	if 1 <= J3 {
		goto hF
	}
	J7 = 0
hG:
	oo = J7
bU:
	if oo == 0 {
		goto t
	}
hD:
	Fn9212(m, JZ, f+104, f+124, f+120)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if it == 0 {
		goto am
	}
	Kf = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Kf {
		goto am
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Kg
	if Kg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
am:
	iu = *(*int32)(unsafe.Add(a, uint32(f)+120))
	if iu == 0 {
		goto an
	}
	Kh = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Kh {
		goto an
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Ki
	if Ki != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
an:
	Kj = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = Kj + 42082
	abD = m.G6
	abE = *(*int32)(unsafe.Add(a, uint32(abD)))
	dE = m.Env.PyObject_CallFunction(m, abE, Kj+24710, f)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if dE != 0 {
		goto hH
	}
	if fM == 0 {
		goto t
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Kk {
		goto t
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Kl
	if Kl == 0 {
		Ko = fM
		goto bV
	}
t:
	Kp = m.G1
	Fn9098(m, Kp+43641, s, Kp+1671)
	a = m.M
hA:
	v = q
	D = f
	E = 0
	goto e
K:
	JX = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < JX {
		q = dy
		r = dz
		f = dA
		s = dB
		goto d
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = JY
	if JY != 0 {
		q = dy
		r = dz
		f = dA
		s = dB
		goto d
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	q = dy
	r = dz
	f = dA
	s = dB
	goto d
p:
	if bB == 0 {
		q = bx
		r = by
		f = bz
		s = bA
		goto d
	}
	dy = bx
	dz = by
	dA = bz
	dB = bA
	dC = bB
	goto K
c:
	ir = *(*int32)(unsafe.Add(a, uint32(g)+116))
	if ir == 0 {
		goto ao
	}
	JR = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < JR {
		goto ao
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = JS
	if JS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
ao:
	if k == 0 {
		goto ap
	}
	JT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < JT {
		goto ap
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = JU
	if JU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	if n == 0 {
		bx = h
		by = i
		bz = g
		bA = j
		bB = l
		goto p
	}
	JV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < JV {
		bx = h
		by = i
		bz = g
		bA = j
		bB = l
		goto p
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = JW
	if JW != 0 {
		bx = h
		by = i
		bz = g
		bA = j
		bB = l
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bx = h
	by = i
	bz = g
	bA = j
	bB = l
	goto p
a:
	JQ = 0
	h = l0
	i = l1
	g = b
	j = d
	k = e
	l = JQ
	n = JQ
	goto c
L:
	if cG != 0 {
		goto hI
	}
	h = cA
	i = cB
	g = cC
	j = cD
	k = cE
	l = cF
	n = cH
	goto c
M:
	JM = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < JM {
		cA = dp
		cB = dq
		cC = dr
		cD = ds
		cE = dt
		cF = du
		cG = dw
		cH = dx
		goto L
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = JN
	if JN != 0 {
		cA = dp
		cB = dq
		cC = dr
		cD = ds
		cE = dt
		cF = du
		cG = dw
		cH = dx
		goto L
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	cA = dp
	cB = dq
	cC = dr
	cD = ds
	cE = dt
	cF = du
	cG = dw
	cH = dx
	goto L
aq:
	if io == 0 {
		cA = l0
		cB = l1
		cC = b
		cD = il
		cE = im
		cF = in
		cG = ip
		cH = iq
		goto L
	}
	dp = l0
	dq = l1
	dr = b
	ds = il
	dt = im
	du = in
	dv = io
	dw = ip
	dx = iq
	goto M
q:
	JK = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < JK {
		goto bW
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = JL
	if JL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bW:
	il = cv
	im = cw
	in = cz
	io = cx
	ip = 0
	iq = cy
	goto aq
k:
	JJ = 0
	cv = aE
	cw = aF
	bw = aG
	cx = aH
	cy = JJ
	cz = JJ
	goto q
h:
	JI = 0
	il = P
	im = Q
	in = JI
	io = R
	ip = S
	iq = JI
	goto aq
ar:
	P = ob
	Q = oc
	R = t
	S = 0
	goto h
bX:
	P = 232
	Q = dP
	R = t
	S = 0
	goto h
x:
	P = fI
	Q = 0
	R = t
	S = fJ
	goto h
b:
	JH = 0
	h = l0
	i = l1
	g = b
	j = o
	k = JH
	l = JH
	n = p
	goto c
N:
	aa4 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[26])))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aa5 = *(*int32)(unsafe.Add(a, uint32(n6)+4))
	I7 = *(*int32)(unsafe.Add(a, uint32(aa5)+72))
	if I7 == 0 {
		goto hJ
	}
	aa6 = m.T0[I7].(func(*base.Module, int32, int32) int32)(m, n6, I6)
	a = m.M
	O = aa6
hK:
	if O != 0 {
		goto hL
	}
	d = 254
	e = 0
	goto a
as:
	d = 249
	e = 0
	goto a
bY:
	d = 263
	e = 0
	goto a
m:
	I5 = 0
	aE = bs
	aF = I5
	aG = bt
	aH = I5
	goto k
bZ:
	bs = 263
	bt = aA
	goto m
f:
	b7 = 0
	if B == b7 {
		il = A
		im = b7
		in = b7
		io = C
		ip = b7
		iq = b7
		goto aq
	}
	cv = A
	cw = b7
	bw = B
	cx = C
	cy = b7
	cz = b7
	goto q
b0:
	A = 265
	B = aT
	C = 0
	goto f
b1:
	A = 266
	B = I3
	C = I4
	goto f
j:
	I2 = 0
	h = l0
	i = l1
	g = b
	j = ax
	k = ay
	l = I2
	n = I2
	goto c
l:
	d = aD
	e = 0
	goto a
b2:
	d = 280
	e = el
	goto a
at:
	ax = n5
	ay = 0
	goto j
b3:
	d = 286
	e = 0
	goto a
b4:
	d = 287
	e = 0
	goto a
O:
	IZ = m.G5
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)))
	if 1073741823 < I0 {
		v = l0
		D = b
		E = IZ
		goto e
	}
	I1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(I1))) = I0 + 1
	v = l0
	D = b
	E = I1
	goto e
b5:
	aE = IW
	aF = 0
	aG = IX
	aH = IY
	goto k
y:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+84))
	IO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < IO {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = IO + 1
hM:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n4
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dn
	ij = m.Env.PyObject_VectorcallMethod(m, aa3, b+104, int32(-2147483647), n4)
	a = m.M
	IP = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < IP {
		goto b6
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = IQ
	if IQ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b6:
	if ij != 0 {
		goto hN
	}
	d = 303
	e = n4
	goto a
b7:
	m.Env.X_Py_Dealloc(m, IN)
	a = m.M
	goto y
au:
	IL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < IL {
		goto y
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = IM
	if IM != 0 {
		goto y
	}
	IN = cu
	goto b7
P:
	IK = 0
	h = l0
	i = l1
	g = b
	j = ih
	k = IK
	l = ii
	n = IK
	goto c
b8:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Iy
	if ig == 0 {
		goto av
	}
	IB = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < IB {
		goto av
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = IC
	if IC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
av:
	ID = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[28])))
	n1 = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[29])))
	aaU = *(*int32)(unsafe.Add(a, uint32(n1)+12))
	fE = m.Env.X_PyDict_GetItem_KnownHash(m, aaT, n1, aaU)
	a = m.M
	if fE == 0 {
		goto hO
	}
	IE = *(*int32)(unsafe.Add(a, uint32(fE)))
	if IE < 1073741824 {
		goto hP
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aaV == fE {
		goto aw
	}
	goto au
b9:
	d = 313
	e = 0
	goto a
ax:
	Ix = 0
	dp = l0
	dq = l1
	dr = b
	ds = nZ
	dt = Ix
	du = ie
	dv = ie
	dw = Ix
	dx = n0
	goto M
ca:
	d = 323
	e = Iw
	goto a
n:
	Iv = 0
	h = l0
	i = l1
	g = b
	j = bq
	k = Iv
	l = br
	n = Iv
	goto c
cb:
	o = Iu
	p = 0
	goto b
g:
	It = 0
	dp = l0
	dq = l1
	dr = b
	ds = H
	dt = It
	du = I
	dv = J
	dw = It
	dx = K
	goto M
cc:
	bq = 429
	br = F
	goto n
cd:
	bq = 430
	br = F
	goto n
ce:
	GU = b + 108
	aw = GT
z:
	if hX != 0 {
		goto hQ
	}
	ZK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ZL = m.G20
	GV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ZK != ZL {
		goto hR
	}
	if GV <= aw {
		goto Q
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(ZM+aw<<2)))
	GW = *(*int32)(unsafe.Add(a, uint32(nB)))
	if GW < 1073741824 {
		GY = GW
		nD = nB
		goto cf
	}
	hY = nB
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hY
	H8 = hY
	cs = aw + 1
hS:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H8
	if ia == 0 {
		goto ay
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < H9 {
		goto ay
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ia
	if Ia != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
ay:
	Ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Ib
	Ic = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[28])))
	nT = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[29])))
	aaD = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	fA = m.Env.X_PyDict_GetItem_KnownHash(m, aaC, nT, aaD)
	a = m.M
	if fA == Ib {
		goto hT
	}
	Id = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Id {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = Id + 1
hU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fA
	fB = fA
hV:
	aaH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	If = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < If {
		goto ch
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Ig
	if Ig != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aaH != fB {
		goto hW
	}
	Ih = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[28])))
	nV = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[29])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(nV)+12))
	fC = m.Env.X_PyDict_GetItem_KnownHash(m, aaI, nV, aaJ)
	a = m.M
	if fC == 0 {
		goto hX
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Ii {
		nY = fC
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = Ii + 1
	nY = fC
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = hX
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = cs
	Iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Iq
	id = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if id == Iq {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	Ir = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Ir {
		goto az
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = Is
	if Is != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	T = b
	U = nY
	goto i
hY:
	Y4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Y4 != 0 {
		goto hZ
	}
	Y5 = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[30])))
	b4 = Fn9089(m, Y6)
	a = m.M
	if b4 != 0 {
		goto h0
	}
	d = 437
	e = 0
	goto a
A:
	bi = fi
aA:
	if cn != 0 {
		goto h1
	}
	Yr = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Ys = m.G20
	Fi = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if Yr != Ys {
		goto h2
	}
	if Fi <= bi {
		goto R
	}
	Yt = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m4 = *(*int32)(unsafe.Add(a, uint32(Yt+bi<<2)))
	Fj = *(*int32)(unsafe.Add(a, uint32(m4)))
	if Fj < 1073741824 {
		m6 = m4
		Fl = Fj
		goto cj
	}
	m7 = m4
ck:
	FT = m7
	fl = bi + 1
h3:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = FT
	if hR == 0 {
		goto aB
	}
	FU = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < FU {
		goto aB
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = FV
	if FV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
aB:
	FW = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[28])))
	ni = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[29])))
	YT = *(*int32)(unsafe.Add(a, uint32(ni)+12))
	fm = m.Env.X_PyDict_GetItem_KnownHash(m, YS, ni, YT)
	a = m.M
	if fm == 0 {
		goto h4
	}
	FX = *(*int32)(unsafe.Add(a, uint32(fm)))
	if FX < 1073741824 {
		goto h5
	}
	YU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if YU != fm {
		bi = fl
		goto aA
	}
cl:
	F2 = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[28])))
	nl = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[29])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	fo = m.Env.X_PyDict_GetItem_KnownHash(m, YZ, nl, Y0)
	a = m.M
	if fo == 0 {
		goto h6
	}
	F3 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < F3 {
		nm = fo
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = F3 + 1
	nm = fo
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fl
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if hS == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	F6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < F6 {
		goto aC
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = F7
	if F7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	T = b
	U = nm
	goto i
cn:
	if 1073741823 < m3 {
		fi = hM
		F = hN
		cn = hO
		goto A
	}
	Fh = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = Fh
	if Fh != 0 {
		fi = hM
		F = hN
		cn = hO
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	fi = hM
	F = hN
	cn = hO
	goto A
h7:
	Yp = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	Fg = *(*int32)(unsafe.Add(a, uint32(Yp)+112))
	if Fg == 0 {
		H = Fc
		I = hL
		J = ab
		K = Fb
		goto g
	}
	Yq = *(*int32)(unsafe.Add(a, uint32(ab)))
	m3 = Yq
	hM = -1
	hN = hL
	hO = Fg
	goto cn
co:
	H = Fd
	I = 0
	J = Fe
	K = Ff
	goto g
r:
	XE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if XE == 0 {
		goto hY
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF
	mO = 424
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[30])))
	b0 = Fn9089(m, XG)
	a = m.M
	if b0 == hF {
		o = mO
		p = hF
		goto b
	}
	XH = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[31])))
	XI = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	El = *(*int32)(unsafe.Add(a, uint32(XI)+72))
	if El == 0 {
		goto h8
	}
	XJ = m.T0[El].(func(*base.Module, int32, int32) int32)(m, b0, Ek)
	a = m.M
	bg = XJ
h9:
	if bg != 0 {
		goto ia
	}
	h = l0
	i = l1
	g = b
	j = mO
	k = 0
	l = b0
	n = hF
	goto c
cp:
	d = 343
	e = 0
	goto a
cq:
	d = 363
	e = 0
	goto a
aD:
	d = 366
	e = 0
	goto a
aE:
	Ej = 0
	cv = mK
	cw = Ej
	bw = mL
	cx = mM
	cy = Ej
	cz = mN
	goto q
aF:
	aB = lf
	g0 = lg
	bR = lh
	c4 = li
aG:
	switch g0 {
	case 0:
		goto u
	case 1:
		goto ib
	default:
	}
	if bR == 0 {
		bU = aB
		bV = c4
		goto cr
	}
	z5 = m.T0[bR].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if z5 != 0 {
		cj = aB
		Ba = z5
		eU = bR
		eV = c4
		goto cs
	}
	z6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if z6 == 0 {
		c9 = aB
		da = c4
		goto S
	}
	Uh = m.G22
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)))
	Uj = Fn9121(m, z6, Ui)
	a = m.M
	if Uj != 0 {
		goto ic
	}
	A = 386
	B = aB
	C = 0
	goto f
ct:
	lf = xU
	lg = 0
	lh = w
	li = w
	goto aF
id:
	Ri = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[26])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Rj = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(Rj)+72))
	if wZ == 0 {
		goto ie
	}
	Rk = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, kX, wY)
	a = m.M
	cZ = Rk
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	if cZ != 0 {
		goto ih
	}
	q = l0
	r = l1
	f = b
	s = 323
	goto d
B:
	bP = er
cu:
	if cf != 0 {
		goto ii
	}
	QF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	QG = m.G20
	vY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if QF != QG {
		goto ij
	}
	if vY <= bP {
		goto T
	}
	QH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kJ = *(*int32)(unsafe.Add(a, uint32(QH+bP<<2)))
	vZ = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if vZ < 1073741824 {
		kL = kJ
		v1 = vZ
		goto cv
	}
	kM = kJ
cw:
	wH = kM
	gS = bP + 1
ik:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = wH
	if gT == 0 {
		goto aH
	}
	wI = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < wI {
		goto aH
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = wJ
	if wJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
aH:
	wK = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[28])))
	kS = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[29])))
	Q5 = *(*int32)(unsafe.Add(a, uint32(kS)+12))
	eu = m.Env.X_PyDict_GetItem_KnownHash(m, Q4, kS, Q5)
	a = m.M
	if eu == 0 {
		goto il
	}
	wL = *(*int32)(unsafe.Add(a, uint32(eu)))
	if wL < 1073741824 {
		goto im
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Q6 == eu {
		goto aI
	}
cx:
	gV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+60))
	wW = *(*int32)(unsafe.Add(a, uint32(ex)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if wW <= gW {
		goto cy
	}
	if gW <= wW>>1 {
		goto cy
	}
	wX = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < wX {
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = wX + 1
in:
	*(*int32)(unsafe.Add(a, uint32(ex)+8)) = gW + 1
	Rg = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	*(*int32)(unsafe.Add(a, uint32(Rg+gW<<2))) = gV
	bP = gS
	goto cu
io:
	kF = 0
	vO = m.Env.PyList_New(m, kF)
	a = m.M
	if vO != 0 {
		goto ip
	}
	o = 464
	p = kF
	goto b
U:
	bJ = gy
	ec = gz
	bK = gA
	cT = gB
V:
	switch ec {
	case 0:
		goto iq
	case 1:
		goto ir
	case 2:
		goto is
	default:
	}
	PO = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[32])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	PP = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	u8 = *(*int32)(unsafe.Add(a, uint32(PP)+72))
	if u8 == 0 {
		goto it
	}
	PQ = m.T0[u8].(func(*base.Module, int32, int32) int32)(m, kt, u7)
	a = m.M
	ar = PQ
iu:
	ve = 285
	if ar == 0 {
		aD = ve
		goto l
	}
	vf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vf {
		goto iv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = vf + 1
iv:
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = vg
	PY = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(PY)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	vh = m.Env.PyObject_VectorcallMethod(m, PZ, b+104, int32(-2147483647), vg)
	a = m.M
	vi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vi {
		goto aJ
	}
	kw = vi + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kw
	if kw != 0 {
		vk = kw
		goto iw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	vj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < vj {
		goto aJ
	}
	vk = vj
iw:
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = vl
	if vl != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aJ:
	if vh == 0 {
		n5 = ve
		goto at
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = vh
	if gK == 0 {
		goto aK
	}
	vm = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < vm {
		goto aK
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = vn
	if vn != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
aK:
	vo = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[28])))
	kx = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[29])))
	P1 = *(*int32)(unsafe.Add(a, uint32(kx)+12))
	eo = m.Env.X_PyDict_GetItem_KnownHash(m, P0, kx, P1)
	a = m.M
	if eo == 0 {
		goto ix
	}
	vp = *(*int32)(unsafe.Add(a, uint32(eo)))
	if vp < 1073741824 {
		goto iy
	}
	vq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if vq == eo {
		goto aL
	}
	bO = vq
iz:
	if bO != 0 {
		goto iA
	}
	vv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = vv + 64924
	P7 = m.G27
	P8 = *(*int32)(unsafe.Add(a, uint32(P7)))
	P9 = m.Env.PyErr_Format(m, P8, vv+11032, b+80)
	a = m.M
	d = 290
	e = 0
	goto a
C:
	bI = d5
cz:
	if ce != 0 {
		goto iB
	}
	Oj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Ok = m.G20
	sN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if Oj != Ok {
		goto iC
	}
	if sN <= bI {
		goto W
	}
	Ol = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(Ol+bI<<2)))
	sO = *(*int32)(unsafe.Add(a, uint32(jW)))
	if sO < 1073741824 {
		jY = jW
		sQ = sO
		goto cA
	}
	jZ = jW
cB:
	tv = jZ
	gt = bI + 1
iD:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = tv
	if gu == 0 {
		goto aM
	}
	tw = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < tw {
		goto aM
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = tx
	if tx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
aM:
	ty = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[28])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[29])))
	OJ = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	d8 = m.Env.X_PyDict_GetItem_KnownHash(m, OI, j5, OJ)
	a = m.M
	if d8 == 0 {
		goto iE
	}
	tz = *(*int32)(unsafe.Add(a, uint32(d8)))
	if tz < 1073741824 {
		goto iF
	}
	OK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if OK == d8 {
		goto aN
	}
cC:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	tK = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if tK <= gx {
		goto cD
	}
	if gx <= tK>>1 {
		goto cD
	}
	tL = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < tL {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = tL + 1
iG:
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = gx + 1
	OU = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	*(*int32)(unsafe.Add(a, uint32(OU+gx<<2))) = gw
	bI = gt
	goto cz
iH:
	Nz = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[26])))
	NA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(NA)+72))
	if rX == 0 {
		goto iI
	}
	NB = m.T0[rX].(func(*base.Module, int32, int32) int32)(m, cd, rW)
	a = m.M
	an = NB
iJ:
	jF = 305
	if an == 0 {
		aD = jF
		goto l
	}
	rY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rY {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rY + 1
iK:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jG
	ND = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(ND)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	cQ = m.Env.PyObject_VectorcallMethod(m, NE, b+104, int32(-2147483647), jG)
	a = m.M
	rZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rZ {
		goto aO
	}
	jH = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jH
	if jH != 0 {
		r1 = jH
		goto iL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < r0 {
		goto aO
	}
	r1 = r0
iL:
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = r2
	if r2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	if cQ == 0 {
		o = jF
		p = jG
		goto b
	}
	r3 = 0
	NF = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[35])))
	r4 = Fn9208(m, cQ, NG)
	a = m.M
	if r3 <= r4 {
		goto iM
	}
	h = l0
	i = l1
	g = b
	j = jF
	k = 0
	l = cQ
	n = r3
	goto c
X:
	rU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rU {
		goto y
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rV
	if rV != 0 {
		goto y
	}
	IN = cP
	goto b7
iN:
	rS = m.T0[cN].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	if rS != 0 {
		Iy = rS
		Iz = cN
		cu = aO
		IA = d1
		goto b8
	}
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT == 0 {
		cP = aO
		goto X
	}
	Nw = m.G22
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)))
	Ny = Fn9121(m, rT, Nx)
	a = m.M
	if Ny != 0 {
		goto iO
	}
	ih = 298
	ii = aO
	goto P
cE:
	Nt = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	Nu = m.G20
	rO = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if Nt != Nu {
		goto iP
	}
	if rO <= cO {
		cP = bG
		goto X
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(Nv+cO<<2)))
	rP = *(*int32)(unsafe.Add(a, uint32(jB)))
	if rP < 1073741824 {
		jD = jB
		rR = rP
		goto cF
	}
	jE = jB
cG:
	Iy = jE
	Iz = 0
	cu = bG
	IA = cO + 1
	goto b8
Y:
	if cN != 0 {
		goto iN
	}
	bG = aO
	cO = d1
	goto cE
iQ:
	M7 = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[26])))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	M8 = *(*int32)(unsafe.Add(a, uint32(jr)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(M8)+72))
	if ri == 0 {
		goto iR
	}
	M9 = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, jr, rh)
	a = m.M
	aN = M9
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	rj = 256
	if aN == 0 {
		q = l0
		r = l1
		f = b
		s = rj
		goto d
	}
	rk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rk {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = rk + 1
iT:
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = rl
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	cL = m.Env.PyObject_VectorcallMethod(m, Nc, b+104, int32(-2147483647), rl)
	a = m.M
	rm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rm {
		goto cH
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rn
	if rn != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cH:
	js = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ro = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < ro {
		goto cI
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = rp
	if rp != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
cI:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jt
	if cL == jt {
		q = l0
		r = l1
		f = b
		s = rj
		goto d
	}
	Nd = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[37])))
	rq = Fn9208(m, cL, Ne)
	a = m.M
	if 0 <= rq {
		goto iU
	}
	H = 256
	I = jt
	J = cL
	K = 0
	goto g
Z:
	MB = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[32])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+84))
	MC = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(MC)+72))
	if qN == 0 {
		goto iV
	}
	MD = m.T0[qN].(func(*base.Module, int32, int32) int32)(m, ji, qM)
	a = m.M
	al = MD
iW:
	qO = 247
	f9 = 0
	if al == f9 {
		o = qO
		p = f9
		goto b
	}
	qP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qP {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = qP + 1
iX:
	qQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qQ
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	qR = m.Env.PyObject_VectorcallMethod(m, MG, b+104, int32(-2147483647), qQ)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qS {
		goto aP
	}
	jj = qS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jj
	if jj != 0 {
		qU = jj
		goto iY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	qT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < qT {
		goto aP
	}
	qU = qT
iY:
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qV
	if qV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	if qR == 0 {
		o = qO
		p = f9
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = qR
	if ga == 0 {
		goto aQ
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < qW {
		goto aQ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = qX
	if qX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
aQ:
	qY = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[28])))
	jk = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[29])))
	MI = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	dW = m.Env.X_PyDict_GetItem_KnownHash(m, MH, jk, MI)
	a = m.M
	if dW == 0 {
		goto iZ
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if qZ < 1073741824 {
		goto i0
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q0 == dW {
		goto aR
	}
	cc = q0
i1:
	MT = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[38])))
	MU = m.G5
	if dZ != MU {
		goto i2
	}
	MV = m.G5
	if cc != MV {
		goto aa
	}
	goto N
D:
	dH = b + 108
	dI = dF
	bC = dG
cJ:
	if b9 != 0 {
		goto i3
	}
	KW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	KX = m.G20
	oO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if KW != KX {
		goto i4
	}
	if oO <= bC {
		goto ab
	}
	KY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(KY+bC<<2)))
	oP = *(*int32)(unsafe.Add(a, uint32(iI)))
	if oP < 1073741824 {
		iK = iI
		oR = oP
		goto cK
	}
	iL = iI
cL:
	oX = iL
	fS = bC + 1
i5:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oX
	if fT == 0 {
		goto aS
	}
	oY = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < oY {
		goto aS
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = oZ
	if oZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
aS:
	o0 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[28])))
	iM = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[29])))
	K3 = *(*int32)(unsafe.Add(a, uint32(iM)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, K2, iM, K3)
	a = m.M
	if dJ == 0 {
		goto i6
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if o1 < 1073741824 {
		goto i7
	}
	K4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if K4 == dJ {
		goto aT
	}
cM:
	pe = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[28])))
	iR = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[39])))
	Lf = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	dM = m.Env.X_PyDict_GetItem_KnownHash(m, Le, iR, Lf)
	a = m.M
	if dM == 0 {
		goto i8
	}
	pf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < pf {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = pf + 1
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dM
	fV = dM
ja:
	Lj = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[40])))
	Lk = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(Lk)+72))
	if pj == 0 {
		goto jb
	}
	Ll = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, fV, pi)
	a = m.M
	aI = Ll
jc:
	pk = 228
	if aI != 0 {
		goto jd
	}
	pl = 0
	P = pk
	Q = pl
	R = t
	S = pl
	goto h
je:
	lf = oK
	lg = 2
	lh = KO
	li = KP
	goto aF
jf:
	lf = w
	lg = 1
	lh = w
	li = w
	goto aF
jg:
	gy = w
	gz = 3
	gA = w
	gB = w
	goto U
jh:
	gy = w
	gz = 2
	gA = w
	gB = w
	goto U
ji:
	gy = oH
	gz = 1
	gA = KI
	gB = KJ
	goto U
hz:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iH
	if l2 == iH {
		goto jj
	}
	KU = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	er = KV
	z = oN
	cf = KU
	goto B
hy:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iG
	if l2 == iG {
		goto jk
	}
	KS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	G = oM
	GT = KT
	hX = KS
	goto ce
hx:
	oL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iF
	if l2 == iF {
		goto jl
	}
	KQ = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KR = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fi = KR
	F = oL
	cn = KQ
	goto A
hw:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iE
	if l2 == iE {
		goto jm
	}
	KO = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KP = *(*int32)(unsafe.Add(a, uint32(c)+96))
	goto je
hv:
	if l2 != 0 {
		goto jf
	}
	d = 377
	e = 0
	goto a
hu:
	if l2 != 0 {
		xU = w
		goto ct
	}
	goto cp
ht:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iD
	if l2 == iD {
		goto jn
	}
	KM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KN = *(*int32)(unsafe.Add(a, uint32(c)+96))
	y = oJ
	d5 = KN
	ce = KM
	goto C
hs:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iC
	if l2 == iC {
		goto jo
	}
	KK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KL = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cN = KK
	aO = oI
	d1 = KL
	goto Y
hr:
	if l2 != 0 {
		goto jg
	}
	goto b4
hq:
	if l2 != 0 {
		goto jh
	}
	d = 281
	e = 0
	goto a
hp:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iB
	if l2 == iB {
		I3 = oH
		I4 = iB
		goto b1
	}
	KI = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+96))
	goto ji
ho:
	if l2 != 0 {
		goto Z
	}
	goto as
hn:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iA
	if l2 == iA {
		goto jp
	}
	KG = *(*int32)(unsafe.Add(a, uint32(c)+100))
	KH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dF = w
	dG = KH
	t = oG
	b9 = KG
	goto D
hm:
	Ks = m.G5
	if l2 == Ks {
		goto jq
	}
	op = 218
	iv = 0
	if l2 == iv {
		d = op
		e = iv
		goto a
	}
	Kt = m.G1
	Ku = m.G10
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)))
	m.Env.PyErr_SetString(m, Kv, Kt+30419)
	a = m.M
	d = op
	e = iv
	goto a
jq:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oq = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oq {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = oq + 1
jr:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iw
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	fN = m.Env.PyObject_VectorcallMethod(m, Kx, b+104, int32(-2147483647), iw)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < or {
		goto cN
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = os
	if os != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cN:
	if fN == 0 {
		d = 220
		e = iw
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ot {
		goto cO
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = ou
	if ou != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cO:
	ix = 0
	ov = m.Env.PyList_New(m, ix)
	a = m.M
	if ov == 0 {
		d = 221
		e = ix
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ov
	Ky = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[32])))
	iy = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Kz = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(Kz)+72))
	if ox == 0 {
		goto js
	}
	KA = m.T0[ox].(func(*base.Module, int32, int32) int32)(m, iy, ow)
	a = m.M
	x = KA
jt:
	if x != 0 {
		goto ju
	}
	d = 224
	e = ix
	goto a
js:
	KB = m.Env.PyObject_GetAttr(m, iy, ow)
	a = m.M
	x = KB
	goto jt
ju:
	oy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	KC = m.G20
	if oy == KC {
		goto jv
	}
	KD = m.G21
	if oy != KD {
		goto jw
	}
jv:
	oz = *(*int32)(unsafe.Add(a, uint32(x)))
	if oz <= 1073741823 {
		goto jx
	}
	dF = x
	dG = 0
	t = x
	b9 = 0
	goto D
cP:
	if 1073741823 < iz {
		dF = x
		dG = fP
		t = fQ
		b9 = fR
		goto D
	}
	oF = iz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oF
	if oF != 0 {
		dF = x
		dG = fP
		t = fQ
		b9 = fR
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	dF = x
	dG = fP
	t = fQ
	b9 = fR
	goto D
jw:
	oC = 224
	oD = 0
	fO = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if fO != 0 {
		goto jy
	}
	aE = oC
	aF = oD
	aG = x
	aH = 0
	goto k
jx:
	oA = oz + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = oA
	oB = 0
	iz = oA
	fP = oB
	fQ = x
	fR = oB
	goto cP
jy:
	KE = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(KE)+112))
	if oE == 0 {
		aE = oC
		aF = oD
		aG = x
		aH = fO
		goto k
	}
	KF = *(*int32)(unsafe.Add(a, uint32(x)))
	iz = KF
	fP = -1
	fQ = fO
	fR = oE
	goto cP
jp:
	P = 226
	Q = 0
	R = oG
	S = iA
	goto h
jo:
	h = l0
	i = l1
	g = b
	j = 300
	k = iC
	l = oI
	n = 0
	goto c
jn:
	A = 317
	B = oJ
	C = iD
	goto f
jm:
	A = 388
	B = oK
	C = iE
	goto f
jl:
	h = l0
	i = l1
	g = b
	j = 430
	k = 0
	l = oL
	n = iF
	goto c
jk:
	h = l0
	i = l1
	g = b
	j = 449
	k = 0
	l = oM
	n = iG
	goto c
jj:
	h = l0
	i = l1
	g = b
	j = 467
	k = 0
	l = oN
	n = iH
	goto c
E:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	qy = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qy {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = qy + 1
jz:
	Mq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Mq
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	jg = 0
	f8 = m.Env.PyObject_VectorcallMethod(m, Ms, b+104, int32(-2147483646), jg)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qz {
		goto cQ
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qA
	if qA != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cQ:
	if f8 != 0 {
		goto jA
	}
	d = 240
	e = jg
	goto a
cR:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dV = qx
	goto E
cS:
	pW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pW {
		goto cT
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pX
	if pX != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cT:
	if pV != 0 {
		goto aU
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f2
	i6 = 233
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[30])))
	bF = Fn9089(m, LO)
	a = m.M
	if bF == f2 {
		fI = i6
		fJ = f2
		goto x
	}
	LP = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[43])))
	LQ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(LQ)+72))
	if pZ == 0 {
		goto jB
	}
	LR = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, bF, pY)
	a = m.M
	aK = LR
jC:
	if aK == 0 {
		P = i6
		Q = bF
		R = t
		S = f2
		goto h
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < p0 {
		goto cU
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = p1
	if p1 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cU:
	LT = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	LU = m.G43
	if LT == LU {
		goto jD
	}
	f3 = -2147483648
	cb = aK
	f4 = dH
aV:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dU
	LV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = LV
	p6 = Fn9090(m, cb, f4, f3)
	a = m.M
	LW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, LW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dU
	p7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < p7 {
		goto cV
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = p8
	if p8 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cV:
	if p6 == 0 {
		ob = i6
		oc = dU
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p6
	LX = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[44])))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+84))
	LY = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if qa == 0 {
		goto jE
	}
	LZ = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, ja, p9)
	a = m.M
	az = LZ
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	jb = 234
	if az == 0 {
		ob = jb
		oc = dU
		goto ar
	}
	qb = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qb {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qb + 1
jG:
	Ma = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[26])))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Mb = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(Mb)+72))
	if qd == 0 {
		goto jH
	}
	Mc = m.T0[qd].(func(*base.Module, int32, int32) int32)(m, jc, qc)
	a = m.M
	cJ = Mc
jI:
	if cJ == 0 {
		P = jb
		Q = dU
		R = t
		S = az
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cJ
	Me = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Me
	Mf = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	f5 = m.Env.PyObject_VectorcallMethod(m, Mg, b+104, int32(-2147483645), int32(0))
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qe {
		goto cW
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qf
	if qf != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cW:
	qg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qg {
		goto cX
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qh
	if qh != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cX:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qi = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < qi {
		goto cY
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = qj
	if qj != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cY:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f6
	if f5 == f6 {
		fI = jb
		fJ = f6
		goto x
	}
	qk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < qk {
		goto cZ
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = ql
	if ql != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cZ:
	Mh = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[32])))
	je = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Mi = *(*int32)(unsafe.Add(a, uint32(je)+4))
	qn = *(*int32)(unsafe.Add(a, uint32(Mi)+72))
	if qn == 0 {
		goto jJ
	}
	Mj = m.T0[qn].(func(*base.Module, int32, int32) int32)(m, je, qm)
	a = m.M
	aL = Mj
jK:
	qo = 235
	if aL == 0 {
		fI = qo
		fJ = f6
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	qp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qp {
		qq = aL
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = qp + 1
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+116))
	qq = Ml
jL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qq
	Mm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Mm
	jf = 0
	Mn = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[46])))
	f7 = m.Env.PyObject_VectorcallMethod(m, Mo, b+104, int32(-2147483646), jf)
	a = m.M
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, Mp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jf
	qr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < qr {
		goto c0
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = qs
	if qs != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
c0:
	if f7 == 0 {
		fI = qo
		fJ = jf
		goto x
	}
	qt = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < qt {
		goto aU
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = qu
	if qu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
aU:
	qv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < qv {
		dV = V
		goto E
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = qw
	if qw != 0 {
		dV = V
		goto E
	}
	qx = V
	goto cR
jM:
	P = 237
	Q = dP
	R = t
	S = 0
	goto h
ab:
	oV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oV {
		dV = dI
		goto E
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oW
	if oW != 0 {
		dV = dI
		goto E
	}
	qx = dI
	goto cR
i3:
	oS = m.T0[b9].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if oS != 0 {
		oX = oS
		fS = bC
		goto i5
	}
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT == 0 {
		goto ab
	}
	KZ = m.G22
	K0 = *(*int32)(unsafe.Add(a, uint32(KZ)))
	K1 = Fn9121(m, oT, K0)
	a = m.M
	if K1 != 0 {
		goto jN
	}
	oU = 0
	P = 224
	Q = oU
	R = t
	S = oU
	goto h
cK:
	*(*int32)(unsafe.Add(a, uint32(iK))) = oR + 1
	iL = iK
	goto cL
i4:
	if oO <= bC {
		goto ab
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(t+16+bC<<2)))
	oQ = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < oQ {
		iL = iJ
		goto cL
	}
	iK = iJ
	oR = oQ
	goto cK
jN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
c1:
	pd = 0
	P = 225
	Q = pd
	R = t
	S = pd
	goto h
aT:
	o6 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[28])))
	iP = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[29])))
	La = *(*int32)(unsafe.Add(a, uint32(iP)+12))
	dL = m.Env.X_PyDict_GetItem_KnownHash(m, K9, iP, La)
	a = m.M
	if dL == 0 {
		goto jO
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < o7 {
		iQ = dL
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = o7 + 1
	iQ = dL
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fS
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fU == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	pa = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < pa {
		goto aW
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = pb
	if pb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = b
	U = iQ
	goto i
c3:
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < iO {
		goto c4
	}
	o5 = iO + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = o5
	if o5 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	if o4 != dK {
		goto cM
	}
	goto aT
i6:
	o3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o3 == 0 {
		goto jP
	}
	K5 = m.G11
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)))
	K7 = m.Env.PyErr_GivenExceptionMatches(m, o3, K6)
	a = m.M
	if K7 == 0 {
		goto c1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jP:
	iN = Fn9101(m, iM)
	a = m.M
	if iN == 0 {
		goto c1
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = K8
	dK = iN
	goto c3
i7:
	o2 = o1 + 1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = o2
	iO = o2
	dK = dJ
	goto c3
c4:
	if o4 != dK {
		goto cM
	}
	goto aT
c5:
	pc = 0
	P = 226
	Q = pc
	R = t
	S = pc
	goto h
jO:
	o8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o8 == 0 {
		goto jQ
	}
	Lb = m.G11
	Lc = *(*int32)(unsafe.Add(a, uint32(Lb)))
	Ld = m.Env.PyErr_GivenExceptionMatches(m, o8, Lc)
	a = m.M
	if Ld == 0 {
		goto c5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jQ:
	o9 = Fn9101(m, iP)
	a = m.M
	if o9 == 0 {
		goto c5
	}
	iQ = o9
	goto c2
i8:
	pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if pg == 0 {
		goto c6
	}
	Lg = m.G11
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)))
	Li = m.Env.PyErr_GivenExceptionMatches(m, pg, Lh)
	a = m.M
	if Li != 0 {
		goto jR
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iS
	P = 228
	Q = iS
	R = t
	S = iS
	goto h
c6:
	iT = Fn9101(m, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iT
	if iT != 0 {
		fV = iT
		goto ja
	}
	ph = 0
	P = 228
	Q = ph
	R = t
	S = ph
	goto h
jR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c6
jb:
	Lm = m.Env.PyObject_GetAttr(m, fV, pi)
	a = m.M
	aI = Lm
	goto jc
jd:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pm = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < pm {
		goto c7
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = pn
	if pn != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
c7:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = po
	Ln = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Lo = m.G43
	if Ln == Lo {
		goto jS
	}
	fW = -2147483647
	bD = po
	fX = dH
	ca = aI
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Lp
	ad = Fn9090(m, ca, fX, fW)
	a = m.M
	if bD == 0 {
		goto aY
	}
	pt = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pt {
		goto aY
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = pu
	if pu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aY:
	pv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < pv {
		goto c8
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = pw
	if pw != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
c8:
	dP = 0
	if ad == dP {
		ob = pk
		oc = dP
		goto ar
	}
	Lq = m.G31
	if ad == Lq {
		goto c9
	}
	Lr = m.G30
	if ad == Lr {
		goto c9
	}
	Ls = m.G5
	if ad != Ls {
		goto jT
	}
c9:
	Lt = m.G31
	py = base.B2i32(ad == Lt)
jU:
	pz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pz {
		goto da
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pA
	if pA != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
da:
	if py != 0 {
		goto jV
	}
	pB = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[28])))
	iX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[47])))
	Lv = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	dQ = m.Env.X_PyDict_GetItem_KnownHash(m, Lu, iX, Lv)
	a = m.M
	if dQ == 0 {
		goto jW
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pC {
		aJ = dQ
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pC + 1
	aJ = dQ
db:
	Lz = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[40])))
	LA = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(LA)+72))
	if pG == 0 {
		goto jX
	}
	LB = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, aJ, pF)
	a = m.M
	iY = LB
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iY
	pH = 232
	if iY == 0 {
		P = pH
		Q = dP
		R = t
		S = aJ
		goto h
	}
	pI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pI {
		goto dc
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pJ
	if pJ != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dc:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	LD = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	LE = m.G43
	if LD == LE {
		goto jZ
	}
	fY = -2147483647
	bE = 0
	fZ = dH
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	LF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = LF
	LG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	V = Fn9090(m, LG, fZ, fY)
	a = m.M
	if bE == 0 {
		goto a0
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pO {
		goto a0
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pP
	if pP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a0:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	pQ = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < pQ {
		goto dd
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = pR
	if pR != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
dd:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i5
	if V == i5 {
		fI = pH
		fJ = i5
		goto x
	}
	LH = m.G31
	if V == LH {
		goto de
	}
	LI = m.G30
	if V == LI {
		goto de
	}
	LJ = m.G5
	if V != LJ {
		goto j0
	}
de:
	LK = m.G31
	pV = base.B2i32(V == LK)
	goto cS
jS:
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pp {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = pp + 1
j1:
	pq = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pq {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = pq + 1
j2:
	iV = 2
	iW = b + 104
	pr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pr {
		fW = iV
		bD = dO
		fX = iW
		ca = dN
		goto aX
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ps
	if ps != 0 {
		fW = iV
		bD = dO
		fX = iW
		ca = dN
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	fW = iV
	bD = dO
	fX = iW
	ca = dN
	goto aX
jT:
	px = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if 0 <= px {
		py = px
		goto jU
	}
	A = 228
	B = ad
	C = t
	goto f
jV:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pT = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if pT <= f1 {
		goto df
	}
	if f1 <= pT>>1 {
		goto df
	}
	pU = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < pU {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = pU + 1
j3:
	*(*int32)(unsafe.Add(a, uint32(dS)+8)) = f1 + 1
	LL = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(LL+f1<<2))) = f0
	dI = ad
	bC = fS
	goto cJ
jW:
	pD = m.Env.PyErr_Occurred(m)
	a = m.M
	if pD == 0 {
		goto j4
	}
	Lw = m.G11
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)))
	Ly = m.Env.PyErr_GivenExceptionMatches(m, pD, Lx)
	a = m.M
	if Ly == 0 {
		goto bX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j4:
	pE = Fn9101(m, iX)
	a = m.M
	if pE == 0 {
		goto bX
	}
	aJ = pE
	goto db
jX:
	LC = m.Env.PyObject_GetAttr(m, aJ, pF)
	a = m.M
	iY = LC
	goto jY
jZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	pK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < pK {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = pK + 1
j5:
	pL = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < pL {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = pL + 1
j6:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i0
	i2 = 2
	i3 = b + 104
	pM = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < pM {
		fY = i2
		bE = dR
		fZ = i3
		goto aZ
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = pN
	if pN != 0 {
		fY = i2
		bE = dR
		fZ = i3
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	fY = i2
	bE = dR
	fZ = i3
	goto aZ
j0:
	pS = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if 0 <= pS {
		pV = pS
		goto cS
	}
	A = 232
	B = V
	C = t
	goto f
df:
	LM = m.Env.PyList_Append(m, dS, f0)
	a = m.M
	if LM != -1 {
		dI = ad
		bC = fS
		goto cJ
	}
	goto jM
jB:
	LS = m.Env.PyObject_GetAttr(m, bF, pY)
	a = m.M
	aK = LS
	goto jC
jD:
	i7 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i7
	dT = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	p2 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < p2 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = p2 + 1
j7:
	p3 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < p3 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = p3 + 1
j8:
	i8 = 1
	i9 = b + 104
	p4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < p4 {
		f3 = i8
		cb = dT
		f4 = i9
		goto aV
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = p5
	if p5 != 0 {
		f3 = i8
		cb = dT
		f4 = i9
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f3 = i8
	cb = dT
	f4 = i9
	goto aV
jE:
	L0 = m.Env.PyObject_GetAttr(m, ja, p9)
	a = m.M
	az = L0
	goto jF
jH:
	Md = m.Env.PyObject_GetAttr(m, jc, qc)
	a = m.M
	cJ = Md
	goto jI
jJ:
	Mk = m.Env.PyObject_GetAttr(m, je, qm)
	a = m.M
	aL = Mk
	goto jK
jA:
	qB = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < qB {
		goto dg
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = qC
	if qC != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
dg:
	Mt = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[48])))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Mu = *(*int32)(unsafe.Add(a, uint32(jh)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if qE == 0 {
		goto j9
	}
	Mv = m.T0[qE].(func(*base.Module, int32, int32) int32)(m, jh, qD)
	a = m.M
	ak = Mv
ka:
	if ak != 0 {
		goto kb
	}
	d = 244
	e = jg
	goto a
j9:
	Mw = m.Env.PyObject_GetAttr(m, jh, qD)
	a = m.M
	ak = Mw
	goto ka
kb:
	Mx = m.G31
	if ak == Mx {
		goto dh
	}
	My = m.G30
	if ak == My {
		goto dh
	}
	Mz = m.G5
	if ak != Mz {
		goto kc
	}
dh:
	MA = m.G31
	qH = base.B2i32(ak == MA)
kd:
	qI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qI {
		goto di
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qJ
	if qJ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
di:
	if qH == 0 {
		goto iQ
	}
	qK = 0
	qL = m.Env.PyList_New(m, qK)
	a = m.M
	if qL != 0 {
		goto ke
	}
	d = 245
	e = qK
	goto a
kc:
	qF = 0
	qG = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if qF <= qG {
		qH = qG
		goto kd
	}
	P = 244
	Q = 0
	R = ak
	S = qF
	goto h
ke:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = qL
	goto Z
kf:
	d = 253
	e = 0
	goto a
iV:
	ME = m.Env.PyObject_GetAttr(m, ji, qM)
	a = m.M
	al = ME
	goto iW
dj:
	d = 248
	e = 0
	goto a
dk:
	MS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cc = MS
	goto i1
aR:
	q5 = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[28])))
	jn = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[29])))
	MO = *(*int32)(unsafe.Add(a, uint32(jn)+12))
	dY = m.Env.X_PyDict_GetItem_KnownHash(m, MN, jn, MO)
	a = m.M
	if dY == 0 {
		goto kg
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < q6 {
		jo = dY
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = q6 + 1
	jo = dY
dl:
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gb == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q9 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < q9 {
		goto a1
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = ra
	if ra != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	T = b
	U = jo
	goto i
dm:
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < jm {
		goto dn
	}
	q4 = jm + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = q4
	if q4 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
	if q3 == dX {
		goto aR
	}
	goto dk
iZ:
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 == 0 {
		goto kh
	}
	MJ = m.G11
	MK = *(*int32)(unsafe.Add(a, uint32(MJ)))
	ML = m.Env.PyErr_GivenExceptionMatches(m, q2, MK)
	a = m.M
	if ML == 0 {
		goto dj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kh:
	jl = Fn9101(m, jk)
	a = m.M
	if jl == 0 {
		goto dj
	}
	MM = *(*int32)(unsafe.Add(a, uint32(jl)))
	dX = jl
	jm = MM
	goto dm
i0:
	q1 = qZ + 1
	*(*int32)(unsafe.Add(a, uint32(dW))) = q1
	dX = dW
	jm = q1
	goto dm
dn:
	if q3 != dX {
		goto dk
	}
	goto aR
kg:
	q7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q7 == 0 {
		goto ki
	}
	MP = m.G11
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)))
	MR = m.Env.PyErr_GivenExceptionMatches(m, q7, MQ)
	a = m.M
	if MR == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ki:
	q8 = Fn9101(m, jn)
	a = m.M
	if q8 == 0 {
		goto as
	}
	jo = q8
	goto dl
do:
	if re != 0 {
		goto N
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	rf = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	if rf <= ge {
		goto dp
	}
	if ge <= rf>>1 {
		goto dp
	}
	rg = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rg {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = rg + 1
kj:
	*(*int32)(unsafe.Add(a, uint32(d0)+8)) = ge + 1
	M5 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	*(*int32)(unsafe.Add(a, uint32(M5+ge<<2))) = gd
	goto Z
aa:
	rb = 251
	aM = m.Env.PyObject_RichCompare(m, cc, dZ, int32(2))
	a = m.M
	if aM == 0 {
		o = rb
		p = f9
		goto b
	}
	M0 = m.G31
	if aM == M0 {
		goto dq
	}
	M1 = m.G30
	if aM == M1 {
		goto dq
	}
	M2 = m.G5
	if aM != M2 {
		goto kk
	}
dq:
	M3 = m.G31
	jq = base.B2i32(aM == M3)
kl:
	rc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < rc {
		goto dr
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = rd
	if rd != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dr:
	gc = 0
	if jq < gc {
		h = l0
		i = l1
		g = b
		j = rb
		k = gc
		l = gc
		n = gc
		goto c
	}
	re = jq
	goto do
i2:
	jp = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	MW = m.G35
	if jp == MW {
		goto aa
	}
	MX = m.G36
	if jp != MX {
		goto km
	}
	if cc == dZ {
		goto N
	}
	goto aa
km:
	MY = m.G17
	if jp != MY {
		goto aa
	}
	if cc == dZ {
		goto N
	}
	MZ = m.Env.PyUnicode_Equal(m, cc, dZ)
	a = m.M
	re = base.B2i32(MZ != 0)
	goto do
kk:
	M4 = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	jq = M4
	goto kl
dp:
	M6 = m.Env.PyList_Append(m, d0, gd)
	a = m.M
	if M6 != -1 {
		goto Z
	}
	goto kf
iR:
	Na = m.Env.PyObject_GetAttr(m, jr, rh)
	a = m.M
	aN = Na
	goto iS
iU:
	rr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < rr {
		goto ds
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = rs
	if rs != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ds:
	if rq != 0 {
		gy = dV
		gz = 0
		gA = w
		gB = w
		goto U
	}
	Nf = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[26])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Ng = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	ru = *(*int32)(unsafe.Add(a, uint32(Ng)+72))
	if ru == 0 {
		goto kn
	}
	Nh = m.T0[ru].(func(*base.Module, int32, int32) int32)(m, ju, rt)
	a = m.M
	am = Nh
ko:
	rv = 295
	if am == 0 {
		aD = rv
		goto l
	}
	rw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rw {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = rw + 1
kp:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jv
	Nj = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	cM = m.Env.PyObject_VectorcallMethod(m, Nk, b+104, int32(-2147483647), jv)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rx {
		goto a2
	}
	jw = rx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jw
	if jw != 0 {
		rz = jw
		goto kq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ry = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ry {
		goto a2
	}
	rz = ry
kq:
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rA
	if rA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	jx = 0
	if cM == jx {
		h = l0
		i = l1
		g = b
		j = rv
		k = jv
		l = jx
		n = jx
		goto c
	}
	rB = 0
	Nl = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[49])))
	rC = Fn9208(m, cM, Nm)
	a = m.M
	if rB <= rC {
		goto kr
	}
	aE = 295
	aF = 0
	aG = cM
	aH = rB
	goto k
kn:
	Ni = m.Env.PyObject_GetAttr(m, ju, rt)
	a = m.M
	am = Ni
	goto ko
kr:
	rD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < rD {
		goto dt
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = rE
	if rE != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dt:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if rC == 0 {
		goto iH
	}
	rF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < rF {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = rF + 1
ks:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	Nn = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[50])))
	ae = m.Env.PyObject_VectorcallMethod(m, No, b+104, int32(-2147483647), jy)
	a = m.M
	Fn9077(m, cd)
	a = m.M
	if ae == 0 {
		d = 298
		e = jy
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Np = m.G20
	if rG == Np {
		goto kt
	}
	Nq = m.G21
	if rG != Nq {
		goto ku
	}
kt:
	rH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if rH <= 1073741823 {
		goto kv
	}
	bG = ae
	cO = 0
	goto cE
du:
	if 1073741823 < jA {
		cN = gg
		aO = gh
		d1 = gi
		goto Y
	}
	rN = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rN
	if rN != 0 {
		cN = gg
		aO = gh
		d1 = gi
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	cN = gg
	aO = gh
	d1 = gi
	goto Y
ku:
	rK = 298
	jz = 0
	gf = m.Env.PyObject_GetIter(m, ae)
	a = m.M
	if gf == jz {
		IW = rK
		IX = ae
		IY = jz
		goto b5
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(Nr)+112))
	if rL != 0 {
		goto kw
	}
	rM = 0
	cv = rK
	cw = rM
	bw = ae
	cx = jz
	cy = rM
	cz = gf
	goto q
kv:
	rI = rH + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rI
	rJ = 0
	jA = rI
	gg = rJ
	gh = ae
	gi = rJ
	goto du
kw:
	Ns = *(*int32)(unsafe.Add(a, uint32(ae)))
	jA = Ns
	gg = rL
	gh = gf
	gi = -1
	goto du
cF:
	*(*int32)(unsafe.Add(a, uint32(jD))) = rR + 1
	jE = jD
	goto cG
iP:
	if rO <= cO {
		cP = bG
		goto X
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bG+cO<<2+16)))
	rQ = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < rQ {
		jE = jC
		goto cG
	}
	jD = jC
	rR = rQ
	goto cF
iO:
	m.Env.PyErr_Clear(m)
	a = m.M
	cP = aO
	goto X
iI:
	NC = m.Env.PyObject_GetAttr(m, cd, rW)
	a = m.M
	an = NC
	goto iJ
iM:
	r5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < r5 {
		goto dv
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = r6
	if r6 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dv:
	if r4 == 0 {
		goto io
	}
	NH = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[26])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	NI = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	r8 = *(*int32)(unsafe.Add(a, uint32(NI)+72))
	if r8 == 0 {
		goto kx
	}
	NJ = m.T0[r8].(func(*base.Module, int32, int32) int32)(m, jI, r7)
	a = m.M
	ao = NJ
ky:
	r9 = 306
	if ao == 0 {
		aD = r9
		goto l
	}
	sa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sa {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = sa + 1
kz:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d2
	NL = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	jJ = m.Env.PyObject_VectorcallMethod(m, NM, b+104, int32(-2147483647), d2)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sb {
		goto a3
	}
	jK = sb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jK
	if jK != 0 {
		sd = jK
		goto kA
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < sc {
		goto a3
	}
	sd = sc
kA:
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = se
	if se != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a3:
	if jJ == 0 {
		ax = r9
		ay = d2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = jJ
	NN = m.G5
	if jJ != NN {
		goto id
	}
	NO = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[30])))
	bH = Fn9089(m, NP)
	a = m.M
	if bH != 0 {
		goto kB
	}
	d = 312
	e = d2
	goto a
kx:
	NK = m.Env.PyObject_GetAttr(m, jI, r7)
	a = m.M
	ao = NK
	goto ky
kB:
	NQ = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[52])))
	NR = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	sg = *(*int32)(unsafe.Add(a, uint32(NR)+72))
	if sg == 0 {
		goto kC
	}
	NS = m.T0[sg].(func(*base.Module, int32, int32) int32)(m, bH, sf)
	a = m.M
	jL = NS
kD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jL
	if jL != 0 {
		goto kE
	}
	sh = 0
	H = 312
	I = sh
	J = bH
	K = sh
	goto g
kC:
	NT = m.Env.PyObject_GetAttr(m, bH, sf)
	a = m.M
	jL = NT
	goto kD
kE:
	si = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < si {
		goto dw
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = sj
	if sj != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dw:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	NU = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	NV = m.G43
	if NU != NV {
		d4 = 0
		gj = -2147483648
		gk = dH
		goto a4
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	sk = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < sk {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = sk + 1
kF:
	sl = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < sl {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(jN))) = sl + 1
kG:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jN
	jP = 1
	jQ = b + 104
	sm = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < sm {
		d4 = d3
		gj = jP
		gk = jQ
		goto a4
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = sn
	if sn != 0 {
		d4 = d3
		gj = jP
		gk = jQ
		goto a4
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	d4 = d3
	gj = jP
	gk = jQ
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	NW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	so = Fn9090(m, NW, gk, gj)
	a = m.M
	Fn9077(m, d4)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sp = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < sp {
		goto dx
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = sq
	if sq != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if so == 0 {
		q = l0
		r = l1
		f = b
		s = 312
		goto d
	}
	NX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = so
	Fn9077(m, NX)
	a = m.M
	NY = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[44])))
	jS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	NZ = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(NZ)+72))
	if ss == 0 {
		goto kH
	}
	N0 = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, jS, sr)
	a = m.M
	aP = N0
kI:
	if aP == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	st = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < st {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = st + 1
kJ:
	N2 = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[26])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	N3 = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(N3)+72))
	if sv == 0 {
		goto kK
	}
	N4 = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, jT, su)
	a = m.M
	cR = N4
kL:
	if cR != 0 {
		goto kM
	}
	bs = 313
	bt = aP
	goto m
kH:
	N1 = m.Env.PyObject_GetAttr(m, jS, sr)
	a = m.M
	aP = N1
	goto kI
kK:
	N5 = m.Env.PyObject_GetAttr(m, jT, su)
	a = m.M
	cR = N5
	goto kL
kM:
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N6
	N7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N7
	N8 = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cR
	sw = 0
	gl = m.Env.PyObject_VectorcallMethod(m, N9, b+104, int32(-2147483645), sw)
	a = m.M
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, Oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < sx {
		goto dy
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = sy
	if sy != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dy:
	sz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < sz {
		goto dz
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = sA
	if sA != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dz:
	if gl == 0 {
		goto b9
	}
	sB = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < sB {
		goto dA
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = sC
	if sC != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
dA:
	gm = 0
	sD = m.Env.PyList_New(m, gm)
	a = m.M
	if sD == 0 {
		d = 314
		e = gm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = sD
	Ob = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[32])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Oc = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(Oc)+72))
	if sF == 0 {
		goto kN
	}
	Od = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, jU, sE)
	a = m.M
	W = Od
kO:
	sG = 315
	if W == 0 {
		ax = sG
		ay = gm
		goto j
	}
	sH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Of = m.G20
	if sH == Of {
		goto kP
	}
	Og = m.G21
	if sH != Og {
		goto kQ
	}
kP:
	sI = *(*int32)(unsafe.Add(a, uint32(W)))
	if sI <= 1073741823 {
		goto kR
	}
	y = W
	d5 = 0
	ce = 0
	goto C
kN:
	Oe = m.Env.PyObject_GetAttr(m, jU, sE)
	a = m.M
	W = Oe
	goto kO
dB:
	if 1073741823 < jV {
		y = gp
		d5 = gq
		ce = gr
		goto C
	}
	sM = jV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sM
	if sM != 0 {
		y = gp
		d5 = gq
		ce = gr
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	y = gp
	d5 = gq
	ce = gr
	goto C
kQ:
	gn = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if gn != 0 {
		goto kS
	}
	h = l0
	i = l1
	g = b
	j = sG
	k = gm
	l = W
	n = 0
	goto c
kR:
	sJ = sI + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = sJ
	sK = 0
	gp = W
	gq = sK
	jV = sJ
	gr = sK
	goto dB
kS:
	Oh = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(Oh)+112))
	if sL == 0 {
		mK = 315
		mL = gn
		mM = 0
		mN = W
		goto aE
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(W)))
	gp = gn
	gq = -1
	jV = Oi
	gr = sL
	goto dB
kT:
	A = 319
	B = y
	C = 0
	goto f
W:
	sT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < sT {
		goto dC
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = sU
	if sU != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dC:
	Op = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[26])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Oq = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(Oq)+72))
	if sW == 0 {
		goto kU
	}
	Or = m.T0[sW].(func(*base.Module, int32, int32) int32)(m, j0, sV)
	a = m.M
	L = Or
kV:
	if L != 0 {
		goto kW
	}
	d = 320
	e = 0
	goto a
iB:
	sR = m.T0[ce].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if sR != 0 {
		tv = sR
		gt = bI
		goto iD
	}
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto W
	}
	Om = m.G22
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	Oo = Fn9121(m, sS, On)
	a = m.M
	if Oo != 0 {
		goto kX
	}
	A = 315
	B = y
	C = 0
	goto f
cA:
	*(*int32)(unsafe.Add(a, uint32(jY))) = sQ + 1
	jZ = jY
	goto cB
iC:
	if sN <= bI {
		goto W
	}
	jX = *(*int32)(unsafe.Add(a, uint32(y+16+bI<<2)))
	sP = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < sP {
		jZ = jX
		goto cB
	}
	jY = jX
	sQ = sP
	goto cA
kX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
kU:
	Os = m.Env.PyObject_GetAttr(m, j0, sV)
	a = m.M
	L = Os
	goto kV
kW:
	sX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < sX {
		goto kY
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = sX + 1
kY:
	sY = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[28])))
	j1 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[53])))
	Ou = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, Ot, j1, Ou)
	a = m.M
	if d6 == 0 {
		goto kZ
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sZ {
		aQ = d6
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = sZ + 1
	aQ = d6
dD:
	Oy = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[54])))
	Oz = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(Oz)+72))
	if s3 == 0 {
		goto k0
	}
	OA = m.T0[s3].(func(*base.Module, int32, int32) int32)(m, aQ, s2)
	a = m.M
	aR = OA
k1:
	s4 = 320
	if aR != 0 {
		goto k2
	}
	s5 = 0
	dp = l0
	dq = l1
	dr = b
	ds = s4
	dt = s5
	du = L
	dv = L
	dw = aQ
	dx = s5
	goto M
dE:
	nZ = 320
	ie = L
	n0 = 0
	goto ax
kZ:
	s0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if s0 == 0 {
		goto k3
	}
	Ov = m.G11
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	Ox = m.Env.PyErr_GivenExceptionMatches(m, s0, Ow)
	a = m.M
	if Ox == 0 {
		goto dE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
k3:
	s1 = Fn9101(m, j1)
	a = m.M
	if s1 == 0 {
		goto dE
	}
	aQ = s1
	goto dD
k0:
	OB = m.Env.PyObject_GetAttr(m, aQ, s2)
	a = m.M
	aR = OB
	goto k1
k2:
	s6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < s6 {
		goto dF
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = s7
	if s7 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dF:
	OC = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	OD = m.G43
	if OC == OD {
		goto k4
	}
	tc = -2147483647
	d7 = aR
	cS = 0
	td = b + 108
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cS
	OE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = OE
	OF = Fn9090(m, d7, td, tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = OF
	if cS == 0 {
		goto a5
	}
	te = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < te {
		goto a5
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = tf
	if tf != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
a5:
	tg = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < tg {
		goto dG
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = th
	if th != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
dG:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ti != 0 {
		goto k6
	}
	nZ = s4
	ie = L
	n0 = 0
	goto ax
k4:
	j2 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	s8 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < s8 {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = s8 + 1
k7:
	s9 = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < s9 {
		goto k8
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = s9 + 1
k8:
	ta = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ta {
		goto dH
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = tb
	if tb != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dH:
	tc = 2
	d7 = j2
	cS = j3
	td = b + 104
	goto k5
k6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ti
	OG = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	gs = m.Env.PyObject_VectorcallMethod(m, OH, b+104, int32(-2147483646), int32(0))
	a = m.M
	tj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < tj {
		goto dI
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tk
	if tk != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dI:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tl = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < tl {
		goto dJ
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = tm
	if tm != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dJ:
	tn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < to {
		goto dK
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = tp
	if tp != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
dK:
	if gs == 0 {
		d = 320
		e = tn
		goto a
	}
	tq = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < tq {
		goto dL
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = tr
	if tr != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
dL:
	ts = m.G5
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	if 1073741823 < tt {
		v = l0
		D = b
		E = ts
		goto e
	}
	tu = m.G5
	*(*int32)(unsafe.Add(a, uint32(tu))) = tt + 1
	v = l0
	D = b
	E = tu
	goto e
dM:
	A = 316
	B = y
	C = 0
	goto f
aN:
	tE = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[28])))
	j8 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[29])))
	OQ = *(*int32)(unsafe.Add(a, uint32(j8)+12))
	ea = m.Env.X_PyDict_GetItem_KnownHash(m, OP, j8, OQ)
	a = m.M
	if ea == 0 {
		goto k9
	}
	tF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < tF {
		j9 = ea
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = tF + 1
	j9 = ea
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gt
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gv == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tI {
		goto a6
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = tJ
	if tJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	T = b
	U = j9
	goto i
dO:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < j7 {
		goto dP
	}
	tD = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = tD
	if tD != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
	if tC != d9 {
		goto cC
	}
	goto aN
iE:
	tB = m.Env.PyErr_Occurred(m)
	a = m.M
	if tB == 0 {
		goto la
	}
	OL = m.G11
	OM = *(*int32)(unsafe.Add(a, uint32(OL)))
	ON = m.Env.PyErr_GivenExceptionMatches(m, tB, OM)
	a = m.M
	if ON == 0 {
		goto dM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
la:
	j6 = Fn9101(m, j5)
	a = m.M
	if j6 == 0 {
		goto dM
	}
	OO = *(*int32)(unsafe.Add(a, uint32(j6)))
	j7 = OO
	d9 = j6
	goto dO
iF:
	tA = tz + 1
	*(*int32)(unsafe.Add(a, uint32(d8))) = tA
	j7 = tA
	d9 = d8
	goto dO
dP:
	if tC != d9 {
		goto cC
	}
	goto aN
dQ:
	A = 317
	B = y
	C = 0
	goto f
k9:
	tG = m.Env.PyErr_Occurred(m)
	a = m.M
	if tG == 0 {
		goto lb
	}
	OR = m.G11
	OS = *(*int32)(unsafe.Add(a, uint32(OR)))
	OT = m.Env.PyErr_GivenExceptionMatches(m, tG, OS)
	a = m.M
	if OT == 0 {
		goto dQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lb:
	tH = Fn9101(m, j8)
	a = m.M
	if tH == 0 {
		goto dQ
	}
	j9 = tH
	goto dN
cD:
	OV = m.Env.PyList_Append(m, eb, gw)
	a = m.M
	if OV != -1 {
		bI = gt
		goto cz
	}
	goto kT
it:
	PX = m.Env.PyObject_GetAttr(m, kt, u7)
	a = m.M
	ar = PX
	goto iu
a7:
	PV = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[29])))
	vd = Fn9089(m, PW)
	a = m.M
	if vd != 0 {
		goto lc
	}
	d = 281
	e = el
	goto a
a8:
	ec = 3
	goto V
dR:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < kv {
		goto dS
	}
	vc = kv + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = vc
	if vc != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	if vb != en {
		goto a8
	}
	goto a7
ld:
	va = m.Env.PyErr_Occurred(m)
	a = m.M
	if va == 0 {
		goto le
	}
	PR = m.G11
	PS = *(*int32)(unsafe.Add(a, uint32(PR)))
	PT = m.Env.PyErr_GivenExceptionMatches(m, va, PS)
	a = m.M
	if PT == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
le:
	ku = Fn9101(m, ks)
	a = m.M
	if ku == 0 {
		goto b2
	}
	PU = *(*int32)(unsafe.Add(a, uint32(ku)))
	en = ku
	kv = PU
	goto dR
lf:
	u9 = u6 + 1
	*(*int32)(unsafe.Add(a, uint32(em))) = u9
	en = em
	kv = u9
	goto dR
is:
	PF = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[32])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	PG = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(PG)+72))
	if uV == 0 {
		goto lg
	}
	PH = m.T0[uV].(func(*base.Module, int32, int32) int32)(m, kq, uU)
	a = m.M
	aq = PH
lh:
	uW = 279
	if aq == 0 {
		aD = uW
		goto l
	}
	uX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uX {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = uX + 1
li:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = el
	PJ = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	uY = m.Env.PyObject_VectorcallMethod(m, PK, b+104, int32(-2147483647), el)
	a = m.M
	uZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < uZ {
		goto a9
	}
	kr = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		u1 = kr
		goto lj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < u0 {
		goto a9
	}
	u1 = u0
lj:
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = u2
	if u2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a9:
	if uY == 0 {
		ax = uW
		ay = el
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = uY
	if gJ == 0 {
		goto ba
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < u3 {
		goto ba
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = u4
	if u4 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ba:
	u5 = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[28])))
	ks = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[29])))
	PM = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	em = m.Env.X_PyDict_GetItem_KnownHash(m, PL, ks, PM)
	a = m.M
	if em == 0 {
		goto ld
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(em)))
	if u6 < 1073741824 {
		goto lf
	}
	PN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if PN == em {
		goto a7
	}
	goto a8
F:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	uF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < uF {
		goto lk
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = uF + 1
lk:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gG
	Px = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	gH = m.Env.PyObject_VectorcallMethod(m, Py, b+104, int32(-2147483647), gG)
	a = m.M
	uG = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < uG {
		goto dT
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = uH
	if uH != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dT:
	if gH != 0 {
		goto ll
	}
	d = 269
	e = gG
	goto a
dU:
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
	ei = kl
	ej = uD
	ek = uE
	goto F
ac:
	uB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uB {
		ei = bN
		ej = bK
		ek = cW
		goto F
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uC
	if uC != 0 {
		ei = bN
		ej = bK
		ek = cW
		goto F
	}
	kl = bN
	uD = bK
	uE = cW
	goto dU
lm:
	m.Env.PyErr_Clear(m)
	a = m.M
	bN = bJ
	cW = cT
	goto ac
bb:
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[29])))
	uA = Fn9089(m, Pw)
	a = m.M
	if uA != 0 {
		goto ln
	}
	I3 = aT
	I4 = 0
	goto b1
bc:
	uy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < uy {
		ei = aT
		ej = ee
		ek = ef
		goto F
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = uz
	if uz == 0 {
		kl = aT
		uD = ee
		uE = ef
		goto dU
	}
	ei = aT
	ej = ee
	ek = ef
	goto F
dV:
	uw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 1073741823 < kk {
		goto dW
	}
	ux = kk + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ux
	if ux != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	if uw != eh {
		goto bc
	}
	goto bb
lo:
	uv = m.Env.PyErr_Occurred(m)
	a = m.M
	if uv == 0 {
		goto lp
	}
	Pr = m.G11
	Ps = *(*int32)(unsafe.Add(a, uint32(Pr)))
	Pt = m.Env.PyErr_GivenExceptionMatches(m, uv, Ps)
	a = m.M
	if Pt == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lp:
	kj = Fn9101(m, ki)
	a = m.M
	if kj == 0 {
		goto b0
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(kj)))
	eh = kj
	kk = Pu
	goto dV
lq:
	uu = us + 1
	*(*int32)(unsafe.Add(a, uint32(eg))) = uu
	eh = eg
	kk = uu
	goto dV
lr:
	ut = m.Env.PyErr_Occurred(m)
	a = m.M
	if ut == 0 {
		bN = bJ
		cW = cT
		goto ac
	}
	Po = m.G22
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)))
	Pq = Fn9121(m, ut, Pp)
	a = m.M
	if Pq != 0 {
		goto lm
	}
	A = 264
	B = bJ
	C = 0
	goto f
dX:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = uo
	if gF == 0 {
		goto bd
	}
	up = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < up {
		goto bd
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = uq
	if uq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bd:
	ur = m.G1
	Pl = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[28])))
	ki = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[29])))
	Pm = *(*int32)(unsafe.Add(a, uint32(ki)+12))
	eg = m.Env.X_PyDict_GetItem_KnownHash(m, Pl, ki, Pm)
	a = m.M
	if eg == 0 {
		goto lo
	}
	us = *(*int32)(unsafe.Add(a, uint32(eg)))
	if us < 1073741824 {
		goto lq
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if Pn == eg {
		goto bb
	}
	goto bc
ls:
	un = m.T0[bK].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	if un == 0 {
		goto lr
	}
	aT = bJ
	uo = un
	ee = bK
	ef = cT
	goto dX
dY:
	Pi = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Pj = m.G20
	uj = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if Pi != Pj {
		goto lt
	}
	if uj <= bM {
		bN = bL
		cW = bM
		goto ac
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ke = *(*int32)(unsafe.Add(a, uint32(Pk+bM<<2)))
	uk = *(*int32)(unsafe.Add(a, uint32(ke)))
	if uk < 1073741824 {
		um = uk
		kg = ke
		goto dZ
	}
	kh = ke
d0:
	aT = bL
	uo = kh
	ee = 0
	ef = bM + 1
	goto dX
ir:
	if bK != 0 {
		goto ls
	}
	bL = bJ
	bM = cT
	goto dY
iq:
	OW = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[32])))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+84))
	OX = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	tN = *(*int32)(unsafe.Add(a, uint32(OX)+72))
	if tN == 0 {
		goto lu
	}
	OY = m.T0[tN].(func(*base.Module, int32, int32) int32)(m, ka, tM)
	a = m.M
	aA = OY
lv:
	if aA == 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	tO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < tO {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = tO + 1
lw:
	tP = m.G1
	O0 = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[28])))
	kb = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[47])))
	O1 = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	ed = m.Env.X_PyDict_GetItem_KnownHash(m, O0, kb, O1)
	a = m.M
	if ed == 0 {
		goto lx
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < tQ {
		aS = ed
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = tQ + 1
	aS = ed
d1:
	O5 = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(O5)+uint32(_consts[40])))
	O6 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	tU = *(*int32)(unsafe.Add(a, uint32(O6)+72))
	if tU == 0 {
		goto ly
	}
	O7 = m.T0[tU].(func(*base.Module, int32, int32) int32)(m, aS, tT)
	a = m.M
	cU = O7
lz:
	if cU != 0 {
		goto lA
	}
	aE = 263
	aF = aS
	aG = aA
	aH = 0
	goto k
lu:
	OZ = m.Env.PyObject_GetAttr(m, ka, tM)
	a = m.M
	aA = OZ
	goto lv
lx:
	tR = m.Env.PyErr_Occurred(m)
	a = m.M
	if tR == 0 {
		goto lB
	}
	O2 = m.G11
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	O4 = m.Env.PyErr_GivenExceptionMatches(m, tR, O3)
	a = m.M
	if O4 == 0 {
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lB:
	tS = Fn9101(m, kb)
	a = m.M
	if tS == 0 {
		goto bZ
	}
	aS = tS
	goto d1
ly:
	O8 = m.Env.PyObject_GetAttr(m, aS, tT)
	a = m.M
	cU = O8
	goto lz
lA:
	tV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < tV {
		goto d2
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = tW
	if tW != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU
	O9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O9
	Pa = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[56])))
	tX = 0
	gC = m.Env.PyObject_VectorcallMethod(m, Pb, b+104, int32(-2147483646), tX)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if gD == tX {
		goto be
	}
	tY = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < tY {
		goto be
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = tZ
	if tZ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	t0 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < t0 {
		goto d3
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = t1
	if t1 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
d3:
	t2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < t2 {
		goto d4
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = t3
	if t3 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
d4:
	if gC == 0 {
		goto bY
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < t4 {
		goto d5
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = t5
	if t5 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
d5:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	t6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < t6 {
		goto lC
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = t6 + 1
lC:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kc
	Pc = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	af = m.Env.PyObject_VectorcallMethod(m, Pd, b+104, int32(-2147483647), kc)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < t7 {
		goto d6
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = t8
	if t8 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
d6:
	if af == 0 {
		d = 264
		e = kc
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	Pe = m.G20
	if t9 == Pe {
		goto lD
	}
	Pf = m.G21
	if t9 != Pf {
		goto lE
	}
lD:
	ua = *(*int32)(unsafe.Add(a, uint32(af)))
	if ua <= 1073741823 {
		goto lF
	}
	bL = af
	bM = 0
	goto dY
d7:
	if 1073741823 < kd {
		goto d8
	}
	ui = kd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ui
	if ui != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d8:
	bJ = uf
	ec = 1
	bK = ug
	cT = uh
	goto V
lE:
	gE = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if gE != 0 {
		goto lG
	}
	ud = 0
	H = 264
	I = ud
	J = af
	K = ud
	goto g
lF:
	ub = ua + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ub
	uc = 0
	uf = af
	kd = ub
	ug = uc
	uh = uc
	goto d7
lG:
	Pg = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(Pg)+112))
	if ue == 0 {
		aE = 264
		aF = 0
		aG = gE
		aH = af
		goto k
	}
	Ph = *(*int32)(unsafe.Add(a, uint32(af)))
	uf = gE
	kd = Ph
	ug = ue
	uh = -1
	goto d7
dZ:
	*(*int32)(unsafe.Add(a, uint32(kg))) = um + 1
	kh = kg
	goto d0
lt:
	if uj <= bM {
		bN = bL
		cW = bM
		goto ac
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bL+bM<<2+16)))
	ul = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ul {
		kh = kf
		goto d0
	}
	um = ul
	kg = kf
	goto dZ
dW:
	if uw == eh {
		goto bb
	}
	goto bc
ln:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ee
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ef
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aT
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	T = b
	U = uA
	goto i
ll:
	uI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < uI {
		goto d9
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = uJ
	if uJ != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
d9:
	Pz = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[32])))
	km = *(*int32)(unsafe.Add(a, uint32(c)+84))
	PA = *(*int32)(unsafe.Add(a, uint32(km)+4))
	uL = *(*int32)(unsafe.Add(a, uint32(PA)+72))
	if uL == 0 {
		goto lH
	}
	PB = m.T0[uL].(func(*base.Module, int32, int32) int32)(m, km, uK)
	a = m.M
	ap = PB
lI:
	uM = 273
	if ap == 0 {
		ax = uM
		ay = gG
		goto j
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < uN {
		goto lJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = uN + 1
lJ:
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kn
	PD = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(PD)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	gI = m.Env.PyObject_VectorcallMethod(m, PE, b+104, int32(-2147483647), kn)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < uO {
		goto bf
	}
	ko = uO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ko
	if ko != 0 {
		uQ = ko
		goto lK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	uP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < uP {
		goto bf
	}
	uQ = uP
lK:
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = uR
	if uR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	kp = 0
	if gI == kp {
		h = l0
		i = l1
		g = b
		j = uM
		k = kn
		l = kp
		n = kp
		goto c
	}
	uS = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < uS {
		goto ea
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = uT
	if uT != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
ea:
	bJ = ei
	ec = 2
	bK = ej
	cT = ek
	goto V
lH:
	PC = m.Env.PyObject_GetAttr(m, km, uK)
	a = m.M
	ap = PC
	goto lI
lg:
	PI = m.Env.PyObject_GetAttr(m, kq, uU)
	a = m.M
	aq = PI
	goto lh
dS:
	if vb == en {
		goto a7
	}
	goto a8
lc:
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	T = b
	U = vd
	goto i
iA:
	Qc = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(Qc)+uint32(_consts[38])))
	Qd = m.G5
	if eq != Qd {
		goto lL
	}
	Qe = m.G5
	if bO != Qe {
		goto ad
	}
	goto O
aL:
	Qa = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[29])))
	vw = Fn9089(m, Qb)
	a = m.M
	if vw == 0 {
		goto b4
	}
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	T = b
	U = vw
	goto i
eb:
	vt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < kz {
		goto ec
	}
	vu = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = vu
	if vu != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	if vt == ep {
		goto aL
	}
lM:
	P6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bO = P6
	goto iz
ix:
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs == 0 {
		goto lN
	}
	P2 = m.G11
	P3 = *(*int32)(unsafe.Add(a, uint32(P2)))
	P4 = m.Env.PyErr_GivenExceptionMatches(m, vs, P3)
	a = m.M
	if P4 == 0 {
		goto b3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
lN:
	ky = Fn9101(m, kx)
	a = m.M
	if ky == 0 {
		goto b3
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = P5
	ep = ky
	goto eb
iy:
	vr = vp + 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = vr
	kz = vr
	ep = eo
	goto eb
ec:
	if vt == ep {
		goto aL
	}
	goto lM
ed:
	if vA != 0 {
		goto O
	}
	Qo = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(Qo)+uint32(_consts[32])))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Qp = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	vC = *(*int32)(unsafe.Add(a, uint32(Qp)+72))
	if vC == 0 {
		goto lO
	}
	Qq = m.T0[vC].(func(*base.Module, int32, int32) int32)(m, kC, vB)
	a = m.M
	ag = Qq
lP:
	vD = 293
	if ag == 0 {
		n5 = vD
		goto at
	}
	vE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < vE {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = vE + 1
lQ:
	vF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if vF != 0 {
		goto lR
	}
	vG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vG + 64924
	Qs = m.G27
	Qt = *(*int32)(unsafe.Add(a, uint32(Qs)))
	Qu = m.Env.PyErr_Format(m, Qt, vG+11032, b+96)
	a = m.M
	nZ = 293
	ie = ag
	n0 = 0
	goto ax
ee:
	vy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < vy {
		goto ef
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = vz
	if vz != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ef:
	gL = 0
	if kB < gL {
		h = l0
		i = l1
		g = b
		j = vx
		k = gL
		l = gL
		n = gL
		goto c
	}
	vA = kB
	goto ed
lS:
	Qn = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	kB = Qn
	goto ee
lT:
	if bO == eq {
		goto O
	}
	Qm = m.Env.PyUnicode_Equal(m, bO, eq)
	a = m.M
	vA = base.B2i32(Qm != 0)
	goto ed
ad:
	vx = 290
	aU = m.Env.PyObject_RichCompare(m, bO, eq, int32(2))
	a = m.M
	if aU == 0 {
		n5 = vx
		goto at
	}
	Qi = m.G31
	if aU == Qi {
		goto eg
	}
	Qj = m.G30
	if aU == Qj {
		goto eg
	}
	Qk = m.G5
	if aU != Qk {
		goto lS
	}
eg:
	Ql = m.G31
	kB = base.B2i32(aU == Ql)
	goto ee
lL:
	kA = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	Qf = m.G35
	if kA == Qf {
		goto ad
	}
	Qg = m.G36
	if kA != Qg {
		goto lU
	}
	if bO == eq {
		goto O
	}
	goto ad
lU:
	Qh = m.G17
	if kA == Qh {
		goto lT
	}
	goto ad
lO:
	Qr = m.Env.PyObject_GetAttr(m, kC, vB)
	a = m.M
	ag = Qr
	goto lP
lR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = vF
	Qv = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	vH = 0
	gM = m.Env.PyObject_VectorcallMethod(m, Qw, b+104, int32(-2147483646), vH)
	a = m.M
	vI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < vI {
		goto bg
	}
	kD = vI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kD
	if kD != 0 {
		vK = kD
		goto lV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	vJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < vJ {
		goto bg
	}
	vK = vJ
lV:
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = vL
	if vL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bg:
	kE = 0
	if gM == kE {
		h = l0
		i = l1
		g = b
		j = vD
		k = vH
		l = kE
		n = kE
		goto c
	}
	vM = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < vM {
		goto eh
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = vN
	if vN != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
eh:
	ec = 0
	goto V
ip:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = vO
	Qx = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(Qx)+uint32(_consts[32])))
	kG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Qy = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(Qy)+72))
	if vQ == 0 {
		goto lW
	}
	Qz = m.T0[vQ].(func(*base.Module, int32, int32) int32)(m, kG, vP)
	a = m.M
	X = Qz
lX:
	if X != 0 {
		goto lY
	}
	o = 465
	p = kF
	goto b
lW:
	QA = m.Env.PyObject_GetAttr(m, kG, vP)
	a = m.M
	X = QA
	goto lX
lY:
	vR = *(*int32)(unsafe.Add(a, uint32(X)+4))
	QB = m.G20
	if vR == QB {
		goto lZ
	}
	QC = m.G21
	if vR != QC {
		goto l0
	}
lZ:
	vS = *(*int32)(unsafe.Add(a, uint32(X)))
	if vS <= 1073741823 {
		goto l1
	}
	er = 0
	z = X
	cf = 0
	goto B
ei:
	if 1073741823 < kI {
		er = gO
		z = gP
		cf = gQ
		goto B
	}
	vX = kI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = vX
	if vX != 0 {
		er = gO
		z = gP
		cf = gQ
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	er = gO
	z = gP
	cf = gQ
	goto B
l0:
	kH = 0
	vV = 465
	gN = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if gN == kH {
		Fd = vV
		Fe = X
		Ff = kH
		goto co
	}
	QD = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(QD)+112))
	if vW == 0 {
		H = vV
		I = gN
		J = X
		K = kH
		goto g
	}
	QE = *(*int32)(unsafe.Add(a, uint32(X)))
	kI = QE
	gO = -1
	gP = gN
	gQ = vW
	goto ei
l1:
	vT = vS + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = vT
	vU = 0
	kI = vT
	gO = vU
	gP = X
	gQ = vU
	goto ei
l2:
	bq = 469
	br = z
	goto n
T:
	v4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < v4 {
		goto ej
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = v5
	if v5 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ej:
	QL = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[26])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	QM = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(QM)+72))
	if v7 == 0 {
		goto l3
	}
	QN = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, kN, v6)
	a = m.M
	N = QN
l4:
	if N != 0 {
		goto l5
	}
	o = 470
	p = 0
	goto b
ii:
	v2 = m.T0[cf].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if v2 != 0 {
		wH = v2
		gS = bP
		goto ik
	}
	v3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v3 == 0 {
		goto T
	}
	QI = m.G22
	QJ = *(*int32)(unsafe.Add(a, uint32(QI)))
	QK = Fn9121(m, v3, QJ)
	a = m.M
	if QK != 0 {
		goto l6
	}
	bq = 465
	br = z
	goto n
cv:
	*(*int32)(unsafe.Add(a, uint32(kL))) = v1 + 1
	kM = kL
	goto cw
ij:
	if vY <= bP {
		goto T
	}
	kK = *(*int32)(unsafe.Add(a, uint32(z+16+bP<<2)))
	v0 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < v0 {
		kM = kK
		goto cw
	}
	kL = kK
	v1 = v0
	goto cv
l6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
l3:
	QO = m.Env.PyObject_GetAttr(m, kN, v6)
	a = m.M
	N = QO
	goto l4
l5:
	v8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < v8 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = v8 + 1
l7:
	v9 = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[28])))
	kO = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[53])))
	QQ = *(*int32)(unsafe.Add(a, uint32(kO)+12))
	es = m.Env.X_PyDict_GetItem_KnownHash(m, QP, kO, QQ)
	a = m.M
	if es == 0 {
		goto l8
	}
	wa = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < wa {
		aV = es
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = wa + 1
	aV = es
ek:
	QU = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[54])))
	QV = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	we = *(*int32)(unsafe.Add(a, uint32(QV)+72))
	if we == 0 {
		goto l9
	}
	QW = m.T0[we].(func(*base.Module, int32, int32) int32)(m, aV, wd)
	a = m.M
	aW = QW
ma:
	wf = 470
	if aW != 0 {
		goto mb
	}
	wg = 0
	cv = wf
	cw = wg
	bw = N
	cx = N
	cy = aV
	cz = wg
	goto q
el:
	aE = wG
	aF = 0
	aG = N
	aH = N
	goto k
em:
	wG = 470
	goto el
l8:
	wb = m.Env.PyErr_Occurred(m)
	a = m.M
	if wb == 0 {
		goto mc
	}
	QR = m.G11
	QS = *(*int32)(unsafe.Add(a, uint32(QR)))
	QT = m.Env.PyErr_GivenExceptionMatches(m, wb, QS)
	a = m.M
	if QT == 0 {
		goto em
	}
	m.Env.PyErr_Clear(m)
	a = m.M
mc:
	wc = Fn9101(m, kO)
	a = m.M
	if wc == 0 {
		goto em
	}
	aV = wc
	goto ek
l9:
	QX = m.Env.PyObject_GetAttr(m, aV, wd)
	a = m.M
	aW = QX
	goto ma
mb:
	wh = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < wh {
		goto en
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = wi
	if wi != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
en:
	QY = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	QZ = m.G43
	if QY == QZ {
		goto md
	}
	wn = b + 108
	wo = -2147483647
	et = aW
	cY = 0
me:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	Q0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q0
	Q1 = Fn9090(m, et, wn, wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q1
	if cY == 0 {
		goto bh
	}
	wp = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < wp {
		goto bh
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = wq
	if wq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bh:
	wr = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < wr {
		goto eo
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ws
	if ws != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
eo:
	wt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if wt == 0 {
		wG = wf
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = wt
	Q2 = m.G1
	Q3 = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	gR = m.Env.PyObject_VectorcallMethod(m, Q3, b+104, int32(-2147483646), int32(0))
	a = m.M
	wu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wu {
		goto ep
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wv
	if wv != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ep:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ww = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < ww {
		goto eq
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = wx
	if wx != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
eq:
	wy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < wz {
		goto er
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = wA
	if wA != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
er:
	if gR != 0 {
		goto mf
	}
	o = 470
	p = wy
	goto b
md:
	kP = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	kQ = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	wj = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < wj {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(kQ))) = wj + 1
mg:
	wk = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < wk {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(kP))) = wk + 1
mh:
	wl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < wl {
		goto es
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = wm
	if wm != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
es:
	wn = b + 104
	wo = 2
	et = kP
	cY = kQ
	goto me
mf:
	wB = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < wB {
		goto et
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = wC
	if wC != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
et:
	wD = m.G5
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < wE {
		v = l0
		D = b
		E = wD
		goto e
	}
	wF = m.G5
	*(*int32)(unsafe.Add(a, uint32(wF))) = wE + 1
	v = l0
	D = b
	E = wF
	goto e
eu:
	bq = 466
	br = z
	goto n
aI:
	wQ = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[28])))
	kV = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[29])))
	Rc = *(*int32)(unsafe.Add(a, uint32(kV)+12))
	ew = m.Env.X_PyDict_GetItem_KnownHash(m, Rb, kV, Rc)
	a = m.M
	if ew == 0 {
		goto mi
	}
	wR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < wR {
		kW = ew
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = wR + 1
	kW = ew
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = gS
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gU == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	wU = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < wU {
		goto bi
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = wV
	if wV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	T = b
	U = kW
	goto i
ew:
	wO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < kU {
		goto ex
	}
	wP = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wP
	if wP != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	if wO != ev {
		goto cx
	}
	goto aI
il:
	wN = m.Env.PyErr_Occurred(m)
	a = m.M
	if wN == 0 {
		goto mj
	}
	Q7 = m.G11
	Q8 = *(*int32)(unsafe.Add(a, uint32(Q7)))
	Q9 = m.Env.PyErr_GivenExceptionMatches(m, wN, Q8)
	a = m.M
	if Q9 == 0 {
		goto eu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
mj:
	kT = Fn9101(m, kS)
	a = m.M
	if kT == 0 {
		goto eu
	}
	Ra = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = Ra
	ev = kT
	goto ew
im:
	wM = wL + 1
	*(*int32)(unsafe.Add(a, uint32(eu))) = wM
	kU = wM
	ev = eu
	goto ew
ex:
	if wO != ev {
		goto cx
	}
	goto aI
ey:
	bq = 467
	br = z
	goto n
mi:
	wS = m.Env.PyErr_Occurred(m)
	a = m.M
	if wS == 0 {
		goto mk
	}
	Rd = m.G11
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	Rf = m.Env.PyErr_GivenExceptionMatches(m, wS, Re)
	a = m.M
	if Rf == 0 {
		goto ey
	}
	m.Env.PyErr_Clear(m)
	a = m.M
mk:
	wT = Fn9101(m, kV)
	a = m.M
	if wT == 0 {
		goto ey
	}
	kW = wT
	goto ev
cy:
	Rh = m.Env.PyList_Append(m, ex, gV)
	a = m.M
	if Rh != -1 {
		bP = gS
		goto cu
	}
	goto l2
ie:
	Rl = m.Env.PyObject_GetAttr(m, kX, wY)
	a = m.M
	cZ = Rl
	goto ig
ih:
	Rm = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[58])))
	Rn = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	w1 = *(*int32)(unsafe.Add(a, uint32(Rn)+72))
	if w1 == 0 {
		goto ml
	}
	Ro = m.T0[w1].(func(*base.Module, int32, int32) int32)(m, cZ, w0)
	a = m.M
	cg = Ro
mm:
	if cg == 0 {
		Iw = d2
		goto ca
	}
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w2 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < w2 {
		goto ez
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = w3
	if w3 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Rq = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[59])))
	w4 = Fn9133(m, cg, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w4
	if w4 != 0 {
		goto mn
	}
	dy = l0
	dz = l1
	dA = b
	dB = 323
	dC = cg
	goto K
ml:
	Rp = m.Env.PyObject_GetAttr(m, cZ, w0)
	a = m.M
	cg = Rp
	goto mm
mn:
	w5 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < w5 {
		goto eA
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = w6
	if w6 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
eA:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Rs = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	Rt = m.G17
	if Rs != Rt {
		goto mo
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < w7 {
		as = c0
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = w7 + 1
	as = c0
eB:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w9 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < w9 {
		goto eC
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = xa
	if xa != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	xb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < xb {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = xb + 1
mp:
	xc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xc
	Ru = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	u = m.Env.PyObject_VectorcallMethod(m, Rv, b+104, int32(-2147483647), xc)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < xd {
		goto bj
	}
	k0 = xd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = k0
	if k0 != 0 {
		xf = k0
		goto mq
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	xe = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < xe {
		goto bj
	}
	xf = xe
mq:
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = xg
	if xg != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bj:
	ey = 0
	if u == ey {
		Iw = ey
		goto ca
	}
	xh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	Rw = m.G17
	if xh == Rw {
		goto mr
	}
	Rx = m.G5
	if u != Rx {
		goto ms
	}
	Ry = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)+uint32(_consts[61])))
	RA = m.G5
	if Rz == RA {
		goto s
	}
mt:
	RU = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[62])))
	RW = m.G5
	if RV == RW {
		goto s
	}
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[63])))
	RZ = m.G5
	if RY == RZ {
		goto eD
	}
	ez = 0
ae:
	xp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < xp {
		goto eE
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = xq
	if xq != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
eE:
	if ez != 0 {
		c3 = u
		goto v
	}
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[30])))
	bQ = Fn9089(m, R1)
	a = m.M
	if bQ != 0 {
		goto mu
	}
	d = 325
	e = ey
	goto a
mo:
	w8 = m.Env.PyObject_Str(m, c0)
	a = m.M
	if w8 != 0 {
		as = w8
		goto eB
	}
	d = 323
	e = 0
	goto a
v:
	Sn = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[64])))
	Sp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xP = m.Env.PyNumber_Add(m, So, Sp)
	a = m.M
	if xP != 0 {
		goto mv
	}
	d = 331
	e = ey
	goto a
eF:
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	c3 = le
	goto v
eD:
	ez = 1
	goto ae
s:
	xn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < xn {
		c3 = u
		goto v
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = xo
	if xo == 0 {
		le = u
		goto eF
	}
	c3 = u
	goto v
mr:
	RF = m.G5
	RG = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[61])))
	if u != RF {
		goto mw
	}
	RH = m.G5
	if gX != RH {
		goto mt
	}
	goto s
ms:
	xi = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(xh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xi + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RB
	RC = m.G10
	RD = *(*int32)(unsafe.Add(a, uint32(RC)))
	RE = m.Env.PyErr_Format(m, RD, xi+24481, b+64)
	a = m.M
	A = 323
	B = u
	C = 0
	goto f
mw:
	RI = m.G5
	if gX == RI {
		goto mx
	}
	if u == gX {
		goto s
	}
	RJ = m.Env.PyUnicode_Equal(m, u, gX)
	a = m.M
	if RJ != 0 {
		goto s
	}
	RK = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[62])))
	RL = m.G5
	if xj != RL {
		k1 = xj
		goto eG
	}
my:
	RR = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[63])))
	RS = m.G5
	if xm != RS {
		k2 = xm
		goto eH
	}
	ez = 0
	goto ae
eH:
	if u == k2 {
		goto eD
	}
	RT = m.Env.PyUnicode_Equal(m, u, k2)
	a = m.M
	ez = base.B2i32(RT != 0)
	goto ae
eG:
	if u == k1 {
		goto s
	}
	RO = m.Env.PyUnicode_Equal(m, u, k1)
	a = m.M
	if RO != 0 {
		goto s
	}
	RP = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[63])))
	RQ = m.G5
	if xl != RQ {
		k2 = xl
		goto eH
	}
	ez = 0
	goto ae
mx:
	RM = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(RM)+uint32(_consts[62])))
	RN = m.G5
	if xk == RN {
		goto my
	}
	k1 = xk
	goto eG
mu:
	R2 = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[65])))
	R3 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	xs = *(*int32)(unsafe.Add(a, uint32(R3)+72))
	if xs == 0 {
		goto mz
	}
	R4 = m.T0[xs].(func(*base.Module, int32, int32) int32)(m, bQ, xr)
	a = m.M
	k3 = R4
mA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k3
	if k3 != 0 {
		goto mB
	}
	xt = 0
	H = 325
	I = xt
	J = bQ
	K = xt
	goto g
mz:
	R5 = m.Env.PyObject_GetAttr(m, bQ, xr)
	a = m.M
	k3 = R5
	goto mA
mB:
	xu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < xu {
		goto eI
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = xv
	if xv != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eI:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	R6 = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	R7 = m.G43
	if R6 != R7 {
		eB = 0
		gY = -2147483648
		gZ = dH
		goto bk
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(k4)+12))
	xw = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < xw {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = xw + 1
mC:
	xx = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < xx {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = xx + 1
mD:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k5
	k7 = 1
	k8 = b + 104
	xy = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < xy {
		eB = eA
		gY = k7
		gZ = k8
		goto bk
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = xz
	if xz != 0 {
		eB = eA
		gY = k7
		gZ = k8
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
	eB = eA
	gY = k7
	gZ = k8
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eB
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	xA = Fn9090(m, R8, gZ, gY)
	a = m.M
	Fn9077(m, eB)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	xB = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < xB {
		goto eJ
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = xC
	if xC != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if xA == 0 {
		q = l0
		r = l1
		f = b
		s = 325
		goto d
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = xA
	Fn9077(m, R9)
	a = m.M
	Sa = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[44])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Sb = *(*int32)(unsafe.Add(a, uint32(la)+4))
	xE = *(*int32)(unsafe.Add(a, uint32(Sb)+72))
	if xE == 0 {
		goto mE
	}
	Sc = m.T0[xE].(func(*base.Module, int32, int32) int32)(m, la, xD)
	a = m.M
	aX = Sc
mF:
	lb = 326
	lc = 0
	if aX == lc {
		o = lb
		p = lc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	xF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xF {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = xF + 1
mG:
	Se = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[26])))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Sf = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(Sf)+72))
	if xH == 0 {
		goto mH
	}
	Sg = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, ld, xG)
	a = m.M
	c1 = Sg
mI:
	if c1 != 0 {
		goto mJ
	}
	h = l0
	i = l1
	g = b
	j = lb
	k = 0
	l = aX
	n = lc
	goto c
mE:
	Sd = m.Env.PyObject_GetAttr(m, la, xD)
	a = m.M
	aX = Sd
	goto mF
mH:
	Sh = m.Env.PyObject_GetAttr(m, ld, xG)
	a = m.M
	c1 = Sh
	goto mI
mJ:
	Si = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Si
	Sj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Sj
	Sk = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	xI = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, Sl, b+104, int32(-2147483645), xI)
	a = m.M
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, Sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = xI
	xJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < xJ {
		goto eK
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = xK
	if xK != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
eK:
	xL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < xL {
		goto eL
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = xM
	if xM != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
eL:
	if c2 == 0 {
		aD = lb
		goto l
	}
	xN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < xN {
		c3 = c2
		goto v
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = xO
	if xO != 0 {
		c3 = c2
		goto v
	}
	le = c2
	goto eF
mv:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = xP
	eC = m.G1
	Sq = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[66])))
	Sr = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[67])))
	Ss = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[28])))
	St = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[68])))
	xQ = Fn9094(m, eC+756344, Sq, c, Sr, Ss, St)
	a = m.M
	if xQ == 0 {
		d = 332
		e = ey
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = xQ
	xR = 0
	xS = m.Env.PyList_New(m, xR)
	a = m.M
	if xS == 0 {
		d = 337
		e = xR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = xS
	Su = m.G30
	xT = *(*int32)(unsafe.Add(a, uint32(Su)))
	if 1073741823 < xT {
		goto mK
	}
	Sv = m.G30
	*(*int32)(unsafe.Add(a, uint32(Sv))) = xT + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	Sw = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Sw
	xU = c3
	goto ct
eM:
	d = 376
	e = eQ
	goto a
eN:
	A = 387
	B = cj
	C = 0
	goto f
eO:
	d = 400
	e = 0
	goto a
eP:
	d = 407
	e = 0
	goto a
eQ:
	aB = Ei
	g0 = 1
	goto aG
G:
	Vd = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Vd)+uint32(_consts[69])))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Ve = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	Bs = *(*int32)(unsafe.Add(a, uint32(Ve)+72))
	if Bs == 0 {
		goto mL
	}
	Vf = m.T0[Bs].(func(*base.Module, int32, int32) int32)(m, l6, Br)
	a = m.M
	a7 = Vf
mM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	Bt = 395
	if a7 == 0 {
		q = l0
		r = l1
		f = b
		s = Bt
		goto d
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Bu {
		goto mN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = Bu + 1
mN:
	Bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Bv
	Vh = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	Y = m.Env.PyObject_VectorcallMethod(m, Vi, b+104, int32(-2147483647), Bv)
	a = m.M
	Bw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Bw {
		goto eR
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Bx
	if Bx != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
eR:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	By = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < By {
		goto eS
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = Bz
	if Bz != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
eS:
	BA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = BA
	if Y == BA {
		q = l0
		r = l1
		f = b
		s = Bt
		goto d
	}
	Vj = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[35])))
	Vk = m.G5
	if e0 != Vk {
		goto mO
	}
	Vl = m.G5
	if Y != Vl {
		goto af
	}
	e1 = 1
ag:
	BF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < BF {
		goto eT
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = BG
	if BG != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
eT:
	Vv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[69])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Vw = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(Vw)+72))
	if e1 == 0 {
		goto mP
	}
	if hq == 0 {
		goto mQ
	}
	Vx = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, e2, hp)
	a = m.M
	Z = Vx
mR:
	if Z != 0 {
		goto mS
	}
	d = 396
	e = 0
	goto a
eU:
	m.Env.X_Py_Dealloc(m, Bo)
	a = m.M
	eY = Bp
	eZ = Bq
	goto G
S:
	Bm = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Bm {
		eY = bR
		eZ = da
		goto G
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Bn
	if Bn != 0 {
		eY = bR
		eZ = da
		goto G
	}
	Bo = c9
	Bp = bR
	Bq = da
	goto eU
cs:
	ho = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = Ba
	if ho == 0 {
		goto bl
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Bb {
		goto bl
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Bc
	if Bc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bl:
	Bd = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[28])))
	l3 = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[29])))
	U5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eW = m.Env.X_PyDict_GetItem_KnownHash(m, U4, l3, U5)
	a = m.M
	if eW == 0 {
		goto mT
	}
	Be = *(*int32)(unsafe.Add(a, uint32(eW)))
	if Be < 1073741824 {
		goto mU
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if U6 == eW {
		goto bm
	}
eV:
	Bj = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < Bj {
		eY = eU
		eZ = eV
		goto G
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = Bk
	if Bk == 0 {
		Bo = cj
		Bp = eU
		Bq = eV
		goto eU
	}
	eY = eU
	eZ = eV
	goto G
cr:
	U1 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	U2 = m.G20
	A6 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if U1 != U2 {
		goto mV
	}
	if A6 <= bV {
		c9 = bU
		da = bV
		goto S
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	lW = *(*int32)(unsafe.Add(a, uint32(U3+bV<<2)))
	A7 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if A7 < 1073741824 {
		A9 = A7
		lY = lW
		goto eW
	}
	lZ = lW
eX:
	cj = bU
	Ba = lZ
	eU = 0
	eV = bV + 1
	goto cs
ib:
	Uk = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[32])))
	lL = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Ul = *(*int32)(unsafe.Add(a, uint32(lL)+4))
	z8 = *(*int32)(unsafe.Add(a, uint32(Ul)+72))
	if z8 == 0 {
		goto mW
	}
	Um = m.T0[z8].(func(*base.Module, int32, int32) int32)(m, lL, z7)
	a = m.M
	a4 = Um
mX:
	z9 = 375
	if a4 == 0 {
		aD = z9
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	Aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Aa {
		Ab = a4
		goto mY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Aa + 1
	Uo = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Ab = Uo
mY:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ab
	Up = m.G1
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[33])))
	Ac = m.Env.PyObject_VectorcallMethod(m, Uq, b+104, int32(-2147483647), lM)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hi == lM {
		goto bn
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < Ad {
		goto bn
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = Ae
	if Ae != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Af = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Af {
		goto eY
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Ag
	if Ag != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eY:
	eQ = 0
	if Ac == eQ {
		ax = z9
		ay = eQ
		goto j
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Ac
	Ah = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Ah {
		goto eZ
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Ai
	if Ai != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
eZ:
	Aj = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[28])))
	lO = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[29])))
	Us = *(*int32)(unsafe.Add(a, uint32(lO)+12))
	eR = m.Env.X_PyDict_GetItem_KnownHash(m, Ur, lO, Us)
	a = m.M
	if eR == 0 {
		goto mZ
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(eR)))
	if Ak < 1073741824 {
		goto m0
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if Ut == eR {
		goto bo
	}
e0:
	Uy = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Uz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Ap = Fn9221(m, Uy, Uz)
	a = m.M
	if Ap != 0 {
		goto m1
	}
	d = 379
	e = eQ
	goto a
u:
	Sx = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[32])))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Sy = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	xW = *(*int32)(unsafe.Add(a, uint32(Sy)+72))
	if xW == 0 {
		goto m2
	}
	Sz = m.T0[xW].(func(*base.Module, int32, int32) int32)(m, lj, xV)
	a = m.M
	at = Sz
m3:
	xX = 341
	g1 = 0
	if at == g1 {
		o = xX
		p = g1
		goto b
	}
	xY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < xY {
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = xY + 1
m4:
	xZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = xZ
	SB = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	x0 = m.Env.PyObject_VectorcallMethod(m, SC, b+104, int32(-2147483647), xZ)
	a = m.M
	x1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < x1 {
		goto bp
	}
	lk = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lk
	if lk != 0 {
		x3 = lk
		goto m5
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	x2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < x2 {
		goto bp
	}
	x3 = x2
m5:
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = x4
	if x4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bp:
	if x0 == 0 {
		o = xX
		p = g1
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = x0
	if g2 == 0 {
		goto bq
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < x5 {
		goto bq
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = x6
	if x6 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bq:
	x7 = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[28])))
	ll = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[29])))
	SE = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	eD = m.Env.X_PyDict_GetItem_KnownHash(m, SD, ll, SE)
	a = m.M
	if eD == 0 {
		goto m6
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if x8 < 1073741824 {
		goto m7
	}
	x9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if x9 == eD {
		goto br
	}
	ch = x9
m8:
	SM = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[38])))
	SN = m.G5
	if eF != SN {
		goto m9
	}
	SO = m.G5
	if ch != SO {
		goto ah
	}
	goto r
na:
	Uc = *(*int32)(unsafe.Add(a, uint32(zh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uc
	Ud = m.G1
	Ue = m.G10
	Uf = *(*int32)(unsafe.Add(a, uint32(Ue)))
	Ug = m.Env.PyErr_Format(m, Uf, Ud+67404, b+48)
	a = m.M
	d = 365
	e = 0
	goto a
m2:
	SA = m.Env.PyObject_GetAttr(m, lj, xV)
	a = m.M
	at = SA
	goto m3
e1:
	d = 342
	e = 0
	goto a
e2:
	SL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = SL
	goto m8
br:
	SJ = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[29])))
	ye = Fn9089(m, SK)
	a = m.M
	if ye == 0 {
		goto cp
	}
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	T = b
	U = ye
	goto i
e3:
	yc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < ln {
		goto e4
	}
	yd = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = yd
	if yd != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	if yc == eE {
		goto br
	}
	goto e2
m6:
	yb = m.Env.PyErr_Occurred(m)
	a = m.M
	if yb == 0 {
		goto nb
	}
	SF = m.G11
	SG = *(*int32)(unsafe.Add(a, uint32(SF)))
	SH = m.Env.PyErr_GivenExceptionMatches(m, yb, SG)
	a = m.M
	if SH == 0 {
		goto e1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
nb:
	lm = Fn9101(m, ll)
	a = m.M
	if lm == 0 {
		goto e1
	}
	SI = *(*int32)(unsafe.Add(a, uint32(lm)))
	eE = lm
	ln = SI
	goto e3
m7:
	ya = x8 + 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = ya
	eE = eD
	ln = ya
	goto e3
e4:
	if yc != eE {
		goto e2
	}
	goto br
e5:
	if yi != 0 {
		goto r
	}
	SY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	SZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	yj = Fn9221(m, SY, SZ)
	a = m.M
	if yj != 0 {
		goto nc
	}
	d = 347
	e = 0
	goto a
ah:
	yf = 345
	aY = m.Env.PyObject_RichCompare(m, ch, eF, int32(2))
	a = m.M
	if aY == 0 {
		o = yf
		p = g1
		goto b
	}
	ST = m.G31
	if aY == ST {
		goto e6
	}
	SU = m.G30
	if aY == SU {
		goto e6
	}
	SV = m.G5
	if aY != SV {
		goto nd
	}
e6:
	SW = m.G31
	lp = base.B2i32(aY == SW)
ne:
	yg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yg {
		goto e7
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = yh
	if yh != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
e7:
	g3 = 0
	if lp < g3 {
		h = l0
		i = l1
		g = b
		j = yf
		k = g3
		l = g3
		n = g3
		goto c
	}
	yi = lp
	goto e5
m9:
	lo = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	SP = m.G35
	if lo == SP {
		goto ah
	}
	SQ = m.G36
	if lo != SQ {
		goto nf
	}
	if ch == eF {
		goto r
	}
	goto ah
nf:
	SR = m.G17
	if lo != SR {
		goto ah
	}
	if ch == eF {
		goto r
	}
	SS = m.Env.PyUnicode_Equal(m, ch, eF)
	a = m.M
	yi = base.B2i32(SS != 0)
	goto e5
nd:
	SX = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	lp = SX
	goto ne
nc:
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = yj
	if g4 == 0 {
		goto bs
	}
	yk = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < yk {
		goto bs
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = yl
	if yl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bs:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+68))
	S0 = m.G31
	if eG == S0 {
		goto e8
	}
	S1 = m.G30
	if eG == S1 {
		goto e8
	}
	S2 = m.G5
	if eG != S2 {
		goto ng
	}
e8:
	S3 = m.G31
	yo = base.B2i32(eG == S3)
nh:
	if yo == 0 {
		goto ni
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	yp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < yp {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = yp + 1
nj:
	yq = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S4
	S5 = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	au = m.Env.PyObject_VectorcallMethod(m, S5, b+104, int32(-2147483646), int32(0))
	a = m.M
	yr = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < yr {
		goto e9
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ys
	if ys != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
e9:
	if au != 0 {
		goto nk
	}
	d = 353
	e = 0
	goto a
ng:
	ym = 0
	yn = m.Env.PyObject_IsTrue(m, eG)
	a = m.M
	if ym <= yn {
		yo = yn
		goto nh
	}
	d = 348
	e = ym
	goto a
fa:
	yy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < yy {
		goto fb
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = yz
	if yz != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fb:
	if yx == 0 {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	yA = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < yA {
		goto nm
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = yA + 1
nm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g7
	yB = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Th
	yC = 0
	Ti = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[71])))
	yD = m.Env.PyObject_VectorcallMethod(m, Ti, b+104, int32(-2147483646), yC)
	a = m.M
	Fn9077(m, g7)
	a = m.M
	if yD != 0 {
		goto nn
	}
	d = 355
	e = yC
	goto a
ni:
	Ta = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[73])))
	if Tb == 0 {
		goto fc
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Tc != 0 {
		goto fc
	}
	lq = 0
	Td = m.G23
	Te = *(*int32)(unsafe.Add(a, uint32(Td)))
	Fn9132(m, Te, lq, lq)
	a = m.M
	o = 418
	p = lq
	goto b
nk:
	S6 = m.G31
	if au == S6 {
		goto fd
	}
	S7 = m.G30
	if au == S7 {
		goto fd
	}
	S8 = m.G5
	if au != S8 {
		goto no
	}
fd:
	S9 = m.G31
	yx = base.B2i32(au == S9)
	goto fa
no:
	yt = 0
	yu = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if yt <= yu {
		yx = yu
		goto fa
	}
	A = 353
	B = au
	C = yt
	goto f
fc:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	yv = *(*int32)(unsafe.Add(a, uint32(eH)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if yv <= g6 {
		goto fe
	}
	if g6 <= yv>>1 {
		goto fe
	}
	yw = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < yw {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = yw + 1
np:
	*(*int32)(unsafe.Add(a, uint32(eH)+8)) = g6 + 1
	Tf = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	*(*int32)(unsafe.Add(a, uint32(Tf+g6<<2))) = g5
	goto u
fe:
	Tg = m.Env.PyList_Append(m, eH, g5)
	a = m.M
	if Tg != -1 {
		goto u
	}
	d = 419
	e = 0
	goto a
nl:
	Tj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Tj == 0 {
		Ei = au
		goto eQ
	}
	yG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	yH = *(*int32)(unsafe.Add(a, uint32(yG)+8))
	if yH == 0 {
		goto ai
	}
	Tk = *(*int32)(unsafe.Add(a, uint32(yG)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(Tk+yH<<2+-4)))
	yI = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < yI {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = yI + 1
nq:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ls
	if g8 == 0 {
		goto bt
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < yJ {
		goto bt
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = yK
	if yK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
bt:
	yL = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[28])))
	lt = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[74])))
	Tm = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	eI = m.Env.X_PyDict_GetItem_KnownHash(m, Tl, lt, Tm)
	a = m.M
	if eI == 0 {
		goto nr
	}
	yM = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < yM {
		aZ = eI
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = yM + 1
	aZ = eI
ff:
	Tq = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[75])))
	Tr = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(Tr)+72))
	if yQ == 0 {
		goto ns
	}
	Ts = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, aZ, yP)
	a = m.M
	lu = Ts
nt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lu
	if lu != 0 {
		goto nu
	}
	dy = l0
	dz = l1
	dA = b
	dB = 363
	dC = aZ
	goto K
nn:
	lr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < yE {
		goto r
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = yF
	if yF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
	goto r
fg:
	goto na
ai:
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = zT
	T5 = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[32])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	T6 = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(T6)+72))
	if zV == zT {
		goto nv
	}
	T7 = m.T0[zV].(func(*base.Module, int32, int32) int32)(m, lJ, zU)
	a = m.M
	a3 = T7
nw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	zW = 368
	if a3 == 0 {
		q = l0
		r = l1
		f = b
		s = zW
		goto d
	}
	zX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < zX {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = zX + 1
nx:
	T9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T9
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	hh = m.Env.PyObject_VectorcallMethod(m, Ub, b+104, int32(-2147483646), int32(0))
	a = m.M
	zY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < zY {
		goto fh
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = zZ
	if zZ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fh:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	z0 = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < z0 {
		goto fi
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = z1
	if z1 != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
fi:
	z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z2
	if hh == z2 {
		q = l0
		r = l1
		f = b
		s = zW
		goto d
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < z3 {
		goto u
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = z4
	if z4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
	goto u
nr:
	yN = m.Env.PyErr_Occurred(m)
	a = m.M
	if yN == 0 {
		goto ny
	}
	Tn = m.G11
	To = *(*int32)(unsafe.Add(a, uint32(Tn)))
	Tp = m.Env.PyErr_GivenExceptionMatches(m, yN, To)
	a = m.M
	if Tp == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ny:
	yO = Fn9101(m, lt)
	a = m.M
	if yO == 0 {
		goto cq
	}
	aZ = yO
	goto ff
ns:
	Tt = m.Env.PyObject_GetAttr(m, aZ, yP)
	a = m.M
	lu = Tt
	goto nt
nu:
	yR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < yR {
		goto fj
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = yS
	if yS != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
fj:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Tu = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	Tv = m.G43
	if Tu == Tv {
		goto nz
	}
	bS = 0
	g9 = -2147483647
	ha = b8
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	Tw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Tw
	Tx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	yX = Fn9090(m, Tx, ha, g9)
	a = m.M
	if bS == 0 {
		goto bv
	}
	yY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < yY {
		goto bv
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = yZ
	if yZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bv:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	y0 = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < y0 {
		goto fk
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = y1
	if y1 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if yX != 0 {
		goto nA
	}
	q = l0
	r = l1
	f = b
	s = 363
	goto d
nz:
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(lv)+12))
	yT = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < yT {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = yT + 1
nB:
	yU = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < yU {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(lw))) = yU + 1
nC:
	lx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lw
	ly = 2
	lz = b + 104
	yV = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < yV {
		bS = eJ
		g9 = ly
		ha = lz
		goto bu
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = yW
	if yW != 0 {
		bS = eJ
		g9 = ly
		ha = lz
		goto bu
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
	bS = eJ
	g9 = ly
	ha = lz
	goto bu
nA:
	hb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = yX
	if hb == 0 {
		goto bw
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < y2 {
		goto bw
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = y3
	if y3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
bw:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Ty = m.G31
	if eK == Ty {
		goto fl
	}
	Tz = m.G30
	if eK == Tz {
		goto fl
	}
	TA = m.G5
	if eK != TA {
		goto nD
	}
fl:
	TB = m.G31
	y6 = base.B2i32(eK == TB)
nE:
	if y6 == 0 {
		goto aj
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hc
	y7 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < y7 {
		y8 = hc
		goto nF
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = y7 + 1
	TC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	y8 = TC
nF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y8
	y9 = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = TD
	TE = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[71])))
	za = 0
	c6 = m.Env.PyObject_VectorcallMethod(m, TE, b+104, int32(-2147483646), za)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hd == za {
		goto bx
	}
	zb = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < zb {
		goto bx
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = zc
	if zc != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if c6 != 0 {
		goto nG
	}
	q = l0
	r = l1
	f = b
	s = 365
	goto d
nD:
	y4 = 0
	y5 = m.Env.PyObject_IsTrue(m, eK)
	a = m.M
	if y4 <= y5 {
		y6 = y5
		goto nE
	}
	d = 364
	e = y4
	goto a
aj:
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zq
	zr = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[28])))
	lE = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[53])))
	TK = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	eO = m.Env.X_PyDict_GetItem_KnownHash(m, TJ, lE, TK)
	a = m.M
	if eO == zq {
		goto nH
	}
	zs = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < zs {
		a0 = eO
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = zs + 1
	a0 = eO
fm:
	TO = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[54])))
	TP = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	zw = *(*int32)(unsafe.Add(a, uint32(TP)+72))
	if zw == 0 {
		goto nI
	}
	TQ = m.T0[zw].(func(*base.Module, int32, int32) int32)(m, a0, zv)
	a = m.M
	a1 = TQ
nJ:
	if a1 != 0 {
		goto nK
	}
	zx = 0
	H = 366
	I = zx
	J = a0
	K = zx
	goto g
nG:
	zd = m.Env.PyObject_Size(m, c6)
	a = m.M
	if zd == -1 {
		bs = 365
		bt = c6
		goto m
	}
	ze = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ze {
		goto fn
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = zf
	if zf != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
fn:
	zg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(zh)+56))
	if lB == 0 {
		goto fg
	}
	TF = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	if TF == 0 {
		goto fg
	}
	lC = 365
	eL = 0
	eM = m.Env.PyLong_FromSsize_t(m, eL-zd)
	a = m.M
	if eM == eL {
		ax = lC
		ay = eL
		goto j
	}
	zi = m.G5
	eN = m.Env.PySlice_New(m, zi, eM, zi)
	a = m.M
	zj = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < zj {
		goto fo
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = zk
	if zk != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
fo:
	if eN == 0 {
		ax = lC
		ay = eL
		goto j
	}
	TG = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	c7 = m.T0[TG].(func(*base.Module, int32, int32) int32)(m, zg, eN)
	a = m.M
	zl = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < zl {
		goto fp
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = zm
	if zm != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fp:
	lD = 0
	if c7 == lD {
		h = l0
		i = l1
		g = b
		j = lC
		k = eL
		l = lD
		n = lD
		goto c
	}
	zn = 0
	TH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	TI = Fn9222(m, TH, -1, c7, 1)
	a = m.M
	if !(zn <= TI) {
		aE = 365
		aF = 0
		aG = c7
		aH = zn
		goto k
	}
	zo = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < zo {
		goto aj
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = zp
	if zp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	goto aj
nH:
	zt = m.Env.PyErr_Occurred(m)
	a = m.M
	if zt == 0 {
		goto nL
	}
	TL = m.G11
	TM = *(*int32)(unsafe.Add(a, uint32(TL)))
	TN = m.Env.PyErr_GivenExceptionMatches(m, zt, TM)
	a = m.M
	if TN == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
nL:
	zu = Fn9101(m, lE)
	a = m.M
	if zu == 0 {
		goto aD
	}
	a0 = zu
	goto fm
nI:
	TR = m.Env.PyObject_GetAttr(m, a0, zv)
	a = m.M
	a1 = TR
	goto nJ
nK:
	zy = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < zy {
		goto fq
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = zz
	if zz != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
fq:
	TS = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	TT = m.G43
	if TS == TT {
		goto nM
	}
	he = b8
	ci = a1
	hf = -2147483647
by:
	TU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = TU
	TV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = TV
	bT = Fn9090(m, ci, he, hf)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hg == 0 {
		goto bz
	}
	zE = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < zE {
		goto bz
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = zF
	if zF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	zG = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < zG {
		goto fr
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = zH
	if zH != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
fr:
	if bT == 0 {
		goto aD
	}
	TW = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[26])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	TX = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	zJ = *(*int32)(unsafe.Add(a, uint32(TX)+72))
	if zJ == 0 {
		goto nN
	}
	TY = m.T0[zJ].(func(*base.Module, int32, int32) int32)(m, lI, zI)
	a = m.M
	a2 = TY
nO:
	zK = 366
	if a2 == 0 {
		bs = zK
		bt = bT
		goto m
	}
	T1 = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[77])))
	T2 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	zM = *(*int32)(unsafe.Add(a, uint32(T2)+76))
	if zM == 0 {
		goto nP
	}
	T3 = m.T0[zM].(func(*base.Module, int32, int32, int32) int32)(m, a2, zL, bT)
	a = m.M
	zN = T3
nQ:
	zO = 0
	if zN < zO {
		mK = zK
		mL = bT
		mM = zO
		mN = a2
		goto aE
	}
	zP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < zP {
		goto fs
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = zQ
	if zQ != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fs:
	zR = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < zR {
		goto ai
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = zS
	if zS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto ai
nM:
	lF = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lF
	eP = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	zA = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < zA {
		goto nR
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = zA + 1
nR:
	zB = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < zB {
		goto nS
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = zB + 1
nS:
	lG = 2
	lH = b + 104
	zC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < zC {
		he = lH
		ci = eP
		hf = lG
		goto by
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = zD
	if zD != 0 {
		he = lH
		ci = eP
		hf = lG
		goto by
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	he = lH
	ci = eP
	hf = lG
	goto by
nN:
	TZ = m.Env.PyObject_GetAttr(m, lI, zI)
	a = m.M
	a2 = TZ
	goto nO
nP:
	T4 = m.Env.PyObject_SetAttr(m, a2, zL, bT)
	a = m.M
	zN = T4
	goto nQ
nv:
	T8 = m.Env.PyObject_GetAttr(m, lJ, zU)
	a = m.M
	a3 = T8
	goto nw
ic:
	m.Env.PyErr_Clear(m)
	a = m.M
	c9 = aB
	da = c4
	goto S
mW:
	Un = m.Env.PyObject_GetAttr(m, lL, z7)
	a = m.M
	a4 = Un
	goto mX
m1:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Ap
	Ar = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < Ar {
		goto ft
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = As
	if As != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
ft:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	UC = m.G31
	if eT == UC {
		goto fu
	}
	UD = m.G30
	if eT == UD {
		goto fu
	}
	UE = m.G5
	if eT != UE {
		goto nT
	}
fu:
	UF = m.G31
	Av = base.B2i32(eT == UF)
nU:
	if Av != 0 {
		Ei = aB
		goto eQ
	}
	UG = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[32])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	UH = *(*int32)(unsafe.Add(a, uint32(lS)+4))
	Ax = *(*int32)(unsafe.Add(a, uint32(UH)+72))
	if Ax == 0 {
		goto nV
	}
	UI = m.T0[Ax].(func(*base.Module, int32, int32) int32)(m, lS, Aw)
	a = m.M
	a5 = UI
nW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	Ay = 381
	if a5 == 0 {
		q = l0
		r = l1
		f = b
		s = Ay
		goto d
	}
	Az = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Az {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Az + 1
nX:
	UK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = UK
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	hj = m.Env.PyObject_VectorcallMethod(m, UM, b+104, int32(-2147483646), int32(0))
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < AA {
		goto fv
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = AB
	if AB != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fv:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	AC = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < AC {
		goto fw
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = AD
	if AD != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
fw:
	AE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = AE
	if hj == AE {
		q = l0
		r = l1
		f = b
		s = Ay
		goto d
	}
	AF = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < AF {
		goto fx
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = AG
	if AG != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
fx:
	UN = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(UN)+uint32(_consts[32])))
	lU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	UO = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	AI = *(*int32)(unsafe.Add(a, uint32(UO)+72))
	if AI == 0 {
		goto nY
	}
	UP = m.T0[AI].(func(*base.Module, int32, int32) int32)(m, lU, AH)
	a = m.M
	a6 = UP
nZ:
	AJ = 385
	if a6 == 0 {
		aD = AJ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	AK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < AK {
		AL = a6
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = AK + 1
	UR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	AL = UR
n0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = AL
	US = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = US
	UT = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[56])))
	AM = 0
	hk = m.Env.PyObject_VectorcallMethod(m, UU, b+104, int32(-2147483646), AM)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hl == AM {
		goto bA
	}
	AN = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < AN {
		goto bA
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = AO
	if AO != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	AP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < AP {
		goto fy
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = AQ
	if AQ != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
fy:
	if hk == 0 {
		aD = AJ
		goto l
	}
	AR = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < AR {
		goto fz
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = AS
	if AS != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
fz:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	AT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < AT {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = AT + 1
n1:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hm
	UV = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	ah = m.Env.PyObject_VectorcallMethod(m, UW, b+104, int32(-2147483647), hm)
	a = m.M
	AU = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < AU {
		goto fA
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = AV
	if AV != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fA:
	AW = 386
	if ah == 0 {
		o = AW
		p = hm
		goto b
	}
	AX = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	UX = m.G20
	if AX == UX {
		goto n2
	}
	UY = m.G21
	if AX != UY {
		goto n3
	}
n2:
	AY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if AY <= 1073741823 {
		goto n4
	}
	bU = ah
	bV = 0
	goto cr
bo:
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[29])))
	Aq = Fn9089(m, UB)
	a = m.M
	if Aq != 0 {
		goto n5
	}
	d = 377
	e = eQ
	goto a
fB:
	An = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < lQ {
		goto fC
	}
	Ao = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = Ao
	if Ao != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
	if An != eS {
		goto e0
	}
	goto bo
mZ:
	Am = m.Env.PyErr_Occurred(m)
	a = m.M
	if Am == 0 {
		goto n6
	}
	Uu = m.G11
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)))
	Uw = m.Env.PyErr_GivenExceptionMatches(m, Am, Uv)
	a = m.M
	if Uw == 0 {
		goto eM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
n6:
	lP = Fn9101(m, lO)
	a = m.M
	if lP == 0 {
		goto eM
	}
	Ux = *(*int32)(unsafe.Add(a, uint32(lP)))
	eS = lP
	lQ = Ux
	goto fB
m0:
	Al = Ak + 1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Al
	eS = eR
	lQ = Al
	goto fB
fC:
	if An == eS {
		goto bo
	}
	goto e0
n5:
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	T = b
	U = Aq
	goto i
nV:
	UJ = m.Env.PyObject_GetAttr(m, lS, Aw)
	a = m.M
	a5 = UJ
	goto nW
n7:
	d = 380
	e = At
	goto a
nT:
	At = 0
	Au = m.Env.PyObject_IsTrue(m, eT)
	a = m.M
	if Au < At {
		goto n7
	}
	Av = Au
	goto nU
nY:
	UQ = m.Env.PyObject_GetAttr(m, lU, AH)
	a = m.M
	a6 = UQ
	goto nZ
fD:
	if 1073741823 < lV {
		goto fE
	}
	A5 = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = A5
	if A5 != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fE:
	aB = A2
	g0 = 2
	bR = A3
	c4 = A4
	goto aG
n3:
	hn = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	if hn != 0 {
		goto n8
	}
	h = l0
	i = l1
	g = b
	j = AW
	k = 0
	l = ah
	n = hm
	goto c
n4:
	AZ = AY + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = AZ
	A0 = 0
	A2 = ah
	lV = AZ
	A3 = A0
	A4 = A0
	goto fD
n8:
	UZ = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(UZ)+112))
	if A1 == 0 {
		mK = 386
		mL = hn
		mM = 0
		mN = ah
		goto aE
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	A2 = hn
	lV = U0
	A3 = A1
	A4 = -1
	goto fD
eW:
	*(*int32)(unsafe.Add(a, uint32(lY))) = A9 + 1
	lZ = lY
	goto eX
mV:
	if A6 <= bV {
		c9 = bU
		da = bV
		goto S
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bU+bV<<2+16)))
	A8 = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < A8 {
		lZ = lX
		goto eX
	}
	A9 = A8
	lY = lX
	goto eW
bm:
	Vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[29])))
	Bl = Fn9089(m, Vc)
	a = m.M
	if Bl != 0 {
		goto n9
	}
	A = 388
	B = cj
	C = 0
	goto f
fF:
	Bh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 1073741823 < l5 {
		goto fG
	}
	Bi = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Bi
	if Bi != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	if Bh != eX {
		goto eV
	}
	goto bm
mT:
	Bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bg == 0 {
		goto oa
	}
	U7 = m.G11
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)))
	U9 = m.Env.PyErr_GivenExceptionMatches(m, Bg, U8)
	a = m.M
	if U9 == 0 {
		goto eN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
oa:
	l4 = Fn9101(m, l3)
	a = m.M
	if l4 == 0 {
		goto eN
	}
	Va = *(*int32)(unsafe.Add(a, uint32(l4)))
	eX = l4
	l5 = Va
	goto fF
mU:
	Bf = Be + 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Bf
	eX = eW
	l5 = Bf
	goto fF
fG:
	if Bh == eX {
		goto bm
	}
	goto eV
n9:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cj
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	T = b
	U = Bl
	goto i
mL:
	Vg = m.Env.PyObject_GetAttr(m, l6, Br)
	a = m.M
	a7 = Vg
	goto mM
fH:
	BC = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < BC {
		goto fI
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = BD
	if BD != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
fI:
	BE = 0
	if l9 < BE {
		IW = BB
		IX = Y
		IY = BE
		goto b5
	}
	e1 = l9
	goto ag
ob:
	Vu = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	l9 = Vu
	goto fH
oc:
	if Y == e0 {
		e1 = 1
		goto ag
	}
	Vt = m.Env.PyUnicode_Equal(m, Y, e0)
	a = m.M
	e1 = base.B2i32(Vt != 0)
	goto ag
af:
	BB = 395
	a8 = m.Env.PyObject_RichCompare(m, Y, e0, int32(2))
	a = m.M
	if a8 == 0 {
		bs = BB
		bt = Y
		goto m
	}
	Vp = m.G31
	if a8 == Vp {
		goto fJ
	}
	Vq = m.G30
	if a8 == Vq {
		goto fJ
	}
	Vr = m.G5
	if a8 != Vr {
		goto ob
	}
fJ:
	Vs = m.G31
	l9 = base.B2i32(a8 == Vs)
	goto fH
mO:
	l8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Vm = m.G35
	if l8 == Vm {
		goto af
	}
	Vn = m.G36
	if l8 != Vn {
		goto od
	}
	if Y == e0 {
		e1 = 1
		goto ag
	}
	goto af
od:
	Vo = m.G17
	if l8 == Vo {
		goto oc
	}
	goto af
bB:
	aB = be
	g0 = 0
	bR = eY
	c4 = eZ
	goto aG
fK:
	Xz = *(*int32)(unsafe.Add(a, uint32(DA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Xz
	XA = m.G1
	XB = m.G10
	XC = *(*int32)(unsafe.Add(a, uint32(XB)))
	XD = m.Env.PyErr_Format(m, XC, XA+67404, b+16)
	a = m.M
	d = 409
	e = Dy
	goto a
fL:
	Xu = *(*int32)(unsafe.Add(a, uint32(CA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Xu
	Xv = m.G1
	Xw = m.G10
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)))
	Xy = m.Env.PyErr_Format(m, Xx, Xv+67404, b+32)
	a = m.M
	d = 403
	e = 0
	goto a
o:
	Xd = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[32])))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Xe = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	DT = *(*int32)(unsafe.Add(a, uint32(Xe)+72))
	if DT == 0 {
		goto oe
	}
	Xf = m.T0[DT].(func(*base.Module, int32, int32) int32)(m, mF, DS)
	a = m.M
	bf = Xf
of:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	DU = 411
	if bf == 0 {
		q = l0
		r = l1
		f = b
		s = DU
		goto d
	}
	DV = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < DV {
		goto og
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = DV + 1
og:
	DW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = DW
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	hB = m.Env.PyObject_VectorcallMethod(m, Xi, b+104, int32(-2147483647), DW)
	a = m.M
	DX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < DX {
		goto fM
	}
	DY = DX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = DY
	if DY != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
fM:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	DZ = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < DZ {
		goto fN
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = D0
	if D0 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
fN:
	D1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D1
	if hB == D1 {
		q = l0
		r = l1
		f = b
		s = DU
		goto d
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < D2 {
		goto fO
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = D3
	if D3 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
fO:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hC
	D4 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < D4 {
		D5 = hC
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = D4 + 1
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	D5 = Xj
oh:
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D5
	Xk = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[27])))
	hD = m.Env.PyObject_VectorcallMethod(m, Xl, b+104, int32(-2147483647), mH)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hE == mH {
		goto bC
	}
	D6 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < D6 {
		goto bC
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = D7
	if D7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if hD != 0 {
		goto oi
	}
	q = l0
	r = l1
	f = b
	s = 412
	goto d
mP:
	if hq == 0 {
		goto oj
	}
	WB = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, e2, hp)
	a = m.M
	de = WB
ok:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = de
	if de != 0 {
		goto ol
	}
	q = l0
	r = l1
	f = b
	s = 405
	goto d
mQ:
	Vy = m.Env.PyObject_GetAttr(m, e2, hp)
	a = m.M
	Z = Vy
	goto mR
mS:
	Vz = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(Vz)+uint32(_consts[78])))
	VA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	BI = *(*int32)(unsafe.Add(a, uint32(VA)+72))
	if BI == 0 {
		goto om
	}
	VB = m.T0[BI].(func(*base.Module, int32, int32) int32)(m, Z, BH)
	a = m.M
	ma = VB
on:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ma
	if ma != 0 {
		goto oo
	}
	bs = 396
	bt = Z
	goto m
om:
	VC = m.Env.PyObject_GetAttr(m, Z, BH)
	a = m.M
	ma = VC
	goto on
oo:
	BJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < BJ {
		goto fP
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = BK
	if BK != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
fP:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mb
	if hr == 0 {
		bW = mb
		goto fQ
	}
	BL = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < BL {
		bW = mb
		goto fQ
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = BM
	if BM != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
op:
	VD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = VD
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	VE = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[38])))
	VF = m.G5
	if e3 != VF {
		goto oq
	}
	VG = m.G5
	if bW != VG {
		goto ak
	}
bD:
	VQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[69])))
	me = *(*int32)(unsafe.Add(a, uint32(c)+84))
	VR = *(*int32)(unsafe.Add(a, uint32(me)+4))
	BS = *(*int32)(unsafe.Add(a, uint32(VR)+72))
	if BS == 0 {
		goto or
	}
	VS = m.T0[BS].(func(*base.Module, int32, int32) int32)(m, me, BR)
	a = m.M
	db = VS
os:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = db
	if db != 0 {
		goto ot
	}
	q = l0
	r = l1
	f = b
	s = 398
	goto d
ou:
	V0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V1 = m.G5
	if V0 == V1 {
		be = Z
		goto o
	}
	BZ = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[28])))
	mg = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[74])))
	V3 = *(*int32)(unsafe.Add(a, uint32(mg)+12))
	e4 = m.Env.X_PyDict_GetItem_KnownHash(m, V2, mg, V3)
	a = m.M
	if e4 == 0 {
		goto ov
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < B0 {
		ba = e4
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = B0 + 1
	ba = e4
fR:
	V7 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[75])))
	V8 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	B4 = *(*int32)(unsafe.Add(a, uint32(V8)+72))
	if B4 == 0 {
		goto ow
	}
	V9 = m.T0[B4].(func(*base.Module, int32, int32) int32)(m, ba, B3)
	a = m.M
	bb = V9
ox:
	if bb != 0 {
		goto oy
	}
	ih = 400
	ii = ba
	goto P
fS:
	if BQ == 0 {
		goto ou
	}
	goto bD
fT:
	BO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < BO {
		goto fU
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = BP
	if BP != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
fU:
	hs = 0
	if md < hs {
		h = l0
		i = l1
		g = b
		j = BN
		k = hs
		l = hs
		n = hs
		goto c
	}
	BQ = md
	goto fS
oz:
	VP = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	md = VP
	goto fT
oA:
	if bW == e3 {
		goto bD
	}
	VO = m.Env.PyUnicode_Equal(m, bW, e3)
	a = m.M
	BQ = base.B2i32(VO != 0)
	goto fS
ak:
	BN = 397
	a9 = m.Env.PyObject_RichCompare(m, bW, e3, int32(2))
	a = m.M
	if a9 == 0 {
		aD = BN
		goto l
	}
	VK = m.G31
	if a9 == VK {
		goto fV
	}
	VL = m.G30
	if a9 == VL {
		goto fV
	}
	VM = m.G5
	if a9 != VM {
		goto oz
	}
fV:
	VN = m.G31
	md = base.B2i32(a9 == VN)
	goto fT
oq:
	mc = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	VH = m.G35
	if mc == VH {
		goto ak
	}
	VI = m.G36
	if mc != VI {
		goto oB
	}
	if bW == e3 {
		goto bD
	}
	goto ak
oB:
	VJ = m.G17
	if mc == VJ {
		goto oA
	}
	goto ak
or:
	VT = m.Env.PyObject_GetAttr(m, me, BR)
	a = m.M
	db = VT
	goto os
ot:
	VU = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(VU)+uint32(_consts[78])))
	VV = *(*int32)(unsafe.Add(a, uint32(db)+4))
	BU = *(*int32)(unsafe.Add(a, uint32(VV)+76))
	if BU == 0 {
		goto oC
	}
	VW = m.G5
	VX = m.T0[BU].(func(*base.Module, int32, int32, int32) int32)(m, db, BT, VW)
	a = m.M
	BV = VX
oD:
	BW = 0
	if BW <= BV {
		goto oE
	}
	d = 398
	e = BW
	goto a
oC:
	VY = m.G5
	VZ = m.Env.PyObject_SetAttr(m, db, BT, VY)
	a = m.M
	BV = VZ
	goto oD
oE:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	BX = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < BX {
		goto fW
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = BY
	if BY != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	be = Z
	goto o
ov:
	B1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B1 == 0 {
		goto oF
	}
	V4 = m.G11
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)))
	V6 = m.Env.PyErr_GivenExceptionMatches(m, B1, V5)
	a = m.M
	if V6 == 0 {
		goto eO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
oF:
	B2 = Fn9101(m, mg)
	a = m.M
	if B2 == 0 {
		goto eO
	}
	ba = B2
	goto fR
ow:
	Wa = m.Env.PyObject_GetAttr(m, ba, B3)
	a = m.M
	bb = Wa
	goto ox
oy:
	B5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < B5 {
		goto fX
	}
	B6 = B5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = B6
	if B6 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
fX:
	Wb = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	Wc = m.G43
	if Wb == Wc {
		goto oG
	}
	ck = bb
	ht = -2147483647
	bX = 0
	hu = b8
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	Wd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Wd
	We = Fn9090(m, ck, hu, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = We
	if bX == 0 {
		goto bF
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Cb {
		goto bF
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Cc
	if Cc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bF:
	Cd = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < Cd {
		goto fY
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = Ce
	if Ce != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
fY:
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Cf != 0 {
		goto oH
	}
	q = l0
	r = l1
	f = b
	s = 400
	goto d
oG:
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	B7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < B7 {
		goto oI
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = B7 + 1
oI:
	B8 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < B8 {
		goto oJ
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = B8 + 1
oJ:
	mh = 2
	mi = b + 104
	B9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < B9 {
		ck = e5
		ht = mh
		bX = e6
		hu = mi
		goto bE
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Ca
	if Ca != 0 {
		ck = e5
		ht = mh
		bX = e6
		hu = mi
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ck = e5
	ht = mh
	bX = e6
	hu = mi
	goto bE
oH:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Cf
	Cg = *(*int32)(unsafe.Add(a, uint32(mj)))
	if 1073741823 < Cg {
		goto fZ
	}
	Ch = Cg + -1
	*(*int32)(unsafe.Add(a, uint32(mj))) = Ch
	if Ch != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Wf = m.G31
	if e7 == Wf {
		goto f0
	}
	Wg = m.G30
	if e7 == Wg {
		goto f0
	}
	Wh = m.G5
	if e7 != Wh {
		goto oK
	}
f0:
	Wi = m.G31
	Ck = base.B2i32(e7 == Wi)
oL:
	if Ck == 0 {
		be = Z
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Cl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Cl {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = Cl + 1
oM:
	Cm = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Wj
	Wk = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	mk = 0
	Cn = m.Env.PyObject_VectorcallMethod(m, Wk, b+104, int32(-2147483646), mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Cn
	Co = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Co {
		ml = Cn
		goto oN
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Cp
	if Cp != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
oO:
	Wl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ml = Wl
oN:
	Cq = 402
	if ml == 0 {
		ax = Cq
		ay = mk
		goto j
	}
	Cr = 0
	Cs = m.Env.PyObject_Size(m, ml)
	a = m.M
	if Cs == -1 {
		h = l0
		i = l1
		g = b
		j = Cq
		k = mk
		l = Cr
		n = Cr
		goto c
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Ct = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < Ct {
		goto f1
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = Cu
	if Cu != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hv = m.Env.PyLong_FromSsize_t(m, Cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hv
	if hv == 0 {
		q = l0
		r = l1
		f = b
		s = 402
		goto d
	}
	Wm = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	Wn = m.G36
	if Wm == Wn {
		Cw = hv
		goto f2
	}
	Cv = 0
	Wo = Fn9223(m, b+116)
	a = m.M
	if Cv <= Wo {
		goto oP
	}
	d = 402
	e = Cv
	goto a
oQ:
	d = 401
	e = Ci
	goto a
oK:
	Ci = 0
	Cj = m.Env.PyObject_IsTrue(m, e7)
	a = m.M
	if Cj < Ci {
		goto oQ
	}
	Ck = Cj
	goto oL
f2:
	hw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Cw
	if hw == 0 {
		goto bG
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Cx {
		goto bG
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Cy
	if Cy != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Wq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mn = m.Env.PyNumber_Negative(m, Wq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mn
	if mn != 0 {
		goto oR
	}
	q = l0
	r = l1
	f = b
	s = 403
	goto d
oP:
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Cw = Wp
	goto f2
oR:
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(CA)+56))
	if mo == 0 {
		goto fL
	}
	Wr = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	if Wr == 0 {
		goto fL
	}
	CB = 403
	mp = 0
	CC = m.G5
	e8 = m.Env.PySlice_New(m, CC, mn, CC)
	a = m.M
	if e8 == mp {
		ax = CB
		ay = mp
		goto j
	}
	Ws = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	bY = m.T0[Ws].(func(*base.Module, int32, int32) int32)(m, Cz, e8)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < CD {
		goto f3
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = CE
	if CE != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
f3:
	mq = 0
	if bY == mq {
		h = l0
		i = l1
		g = b
		j = CB
		k = mp
		l = mq
		n = mq
		goto c
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	CF = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < CF {
		goto f4
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = CG
	if CG != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
f4:
	CH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CH
	Wt = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[69])))
	ms = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Wu = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	CJ = *(*int32)(unsafe.Add(a, uint32(Wu)+72))
	if CJ == CH {
		goto oS
	}
	Wv = m.T0[CJ].(func(*base.Module, int32, int32) int32)(m, ms, CI)
	a = m.M
	dd = Wv
oT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	CK = 403
	if dd != 0 {
		goto oU
	}
	CL = 0
	H = CK
	I = CL
	J = bY
	K = CL
	goto g
oS:
	Ww = m.Env.PyObject_GetAttr(m, ms, CI)
	a = m.M
	dd = Ww
	goto oT
oU:
	Wx = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[78])))
	Wy = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	CN = *(*int32)(unsafe.Add(a, uint32(Wy)+76))
	if CN == 0 {
		goto oV
	}
	Wz = m.T0[CN].(func(*base.Module, int32, int32, int32) int32)(m, dd, CM, bY)
	a = m.M
	CO = Wz
oW:
	CP = 0
	if CP <= CO {
		goto oX
	}
	H = CK
	I = CP
	J = bY
	K = 0
	goto g
oV:
	WA = m.Env.PyObject_SetAttr(m, dd, CM, bY)
	a = m.M
	CO = WA
	goto oW
oX:
	CQ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < CQ {
		goto f5
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = CR
	if CR != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
f5:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	CS = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < CS {
		goto f6
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = CT
	if CT != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	be = Z
	goto o
oj:
	WC = m.Env.PyObject_GetAttr(m, e2, hp)
	a = m.M
	de = WC
	goto ok
ol:
	WD = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[79])))
	WE = *(*int32)(unsafe.Add(a, uint32(de)+4))
	CV = *(*int32)(unsafe.Add(a, uint32(WE)+72))
	if CV == 0 {
		goto oY
	}
	WF = m.T0[CV].(func(*base.Module, int32, int32) int32)(m, de, CU)
	a = m.M
	mu = WF
oZ:
	if mu != 0 {
		goto o0
	}
	d = 405
	e = 0
	goto a
oY:
	WG = m.Env.PyObject_GetAttr(m, de, CU)
	a = m.M
	mu = WG
	goto oZ
o0:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	CW = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < CW {
		goto f7
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = CX
	if CX != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
f7:
	hx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = mu
	CY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CY
	if hx == CY {
		goto bH
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < CZ {
		goto bH
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = C0
	if C0 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
bH:
	WH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+4))
	WJ = int32(*(*uint8)(unsafe.Add(a, uint32(WI)+87)))
	if WJ&16 == 0 {
		be = Y
		goto o
	}
	C1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C1
	C2 = m.G1
	WK = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[28])))
	mw = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[74])))
	WL = *(*int32)(unsafe.Add(a, uint32(mw)+12))
	e9 = m.Env.X_PyDict_GetItem_KnownHash(m, WK, mw, WL)
	a = m.M
	if e9 == C1 {
		goto o1
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < C3 {
		aa = e9
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = C3 + 1
	aa = e9
f8:
	WP = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[75])))
	WQ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	C7 = *(*int32)(unsafe.Add(a, uint32(WQ)+72))
	if C7 == 0 {
		goto o2
	}
	WR = m.T0[C7].(func(*base.Module, int32, int32) int32)(m, aa, C6)
	a = m.M
	bc = WR
o3:
	if bc != 0 {
		goto o4
	}
	bs = 407
	bt = aa
	goto m
o1:
	C4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if C4 == 0 {
		goto o5
	}
	WM = m.G11
	WN = *(*int32)(unsafe.Add(a, uint32(WM)))
	WO = m.Env.PyErr_GivenExceptionMatches(m, C4, WN)
	a = m.M
	if WO == 0 {
		goto eP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o5:
	C5 = Fn9101(m, mw)
	a = m.M
	if C5 == 0 {
		goto eP
	}
	aa = C5
	goto f8
o2:
	WS = m.Env.PyObject_GetAttr(m, aa, C6)
	a = m.M
	bc = WS
	goto o3
o4:
	C8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < C8 {
		goto f9
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = C9
	if C9 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
f9:
	WT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	WU = m.G43
	if WT == WU {
		goto o6
	}
	hy = -2147483647
	hz = b8
	cl = bc
bI:
	WV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = WV
	WW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = WW
	De = Fn9090(m, cl, hz, hy)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hA == 0 {
		goto bJ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < Df {
		goto bJ
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = Dg
	if Dg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bJ:
	Dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Dh
	Di = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Di {
		goto ga
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Dj
	if Dj != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ga:
	if De != 0 {
		goto o7
	}
	o = 407
	p = Dh
	goto b
o6:
	mx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mx
	fa = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	Da = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < Da {
		goto o8
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = Da + 1
o8:
	Db = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < Db {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = Db + 1
o9:
	my = 2
	mz = b + 104
	Dc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Dc {
		hy = my
		hz = mz
		cl = fa
		goto bI
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Dd
	if Dd != 0 {
		hy = my
		hz = mz
		cl = fa
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	hy = my
	hz = mz
	cl = fa
	goto bI
o7:
	mA = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = De
	Dk = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < Dk {
		goto gb
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = Dl
	if Dl != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
gb:
	fb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	WX = m.G31
	if fb == WX {
		goto gc
	}
	WY = m.G30
	if fb == WY {
		goto gc
	}
	WZ = m.G5
	if fb != WZ {
		goto pa
	}
gc:
	W0 = m.G31
	Do = base.B2i32(fb == W0)
pb:
	if Do == 0 {
		be = aa
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Dp = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Dp {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = Dp + 1
pc:
	Dq = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W1
	W2 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	Dr = 0
	dg = m.Env.PyObject_VectorcallMethod(m, W2, b+104, int32(-2147483646), Dr)
	a = m.M
	Ds = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Ds {
		goto gd
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Dt
	if Dt != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
gd:
	if dg == 0 {
		o = 409
		p = Dr
		goto b
	}
	Du = m.Env.PyObject_Size(m, dg)
	a = m.M
	if Du != -1 {
		goto pd
	}
	Dv = 0
	H = 409
	I = Dv
	J = dg
	K = Dv
	goto g
pe:
	o = 408
	p = Dm
	goto b
pa:
	Dm = 0
	Dn = m.Env.PyObject_IsTrue(m, fb)
	a = m.M
	if Dn < Dm {
		goto pe
	}
	Do = Dn
	goto pb
pd:
	Dw = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Dw {
		goto ge
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Dx
	if Dx != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
ge:
	Dy = 0
	Dz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+4))
	mB = *(*int32)(unsafe.Add(a, uint32(DA)+56))
	if mB == Dy {
		goto fK
	}
	W3 = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	if W3 == 0 {
		goto fK
	}
	mC = 409
	dh = 0
	fc = m.Env.PyLong_FromSsize_t(m, dh-Du)
	a = m.M
	if fc == dh {
		o = mC
		p = dh
		goto b
	}
	DB = m.G5
	fd = m.Env.PySlice_New(m, DB, fc, DB)
	a = m.M
	DC = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < DC {
		goto gf
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = DD
	if DD != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
gf:
	if fd == 0 {
		o = mC
		p = dh
		goto b
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	DE = m.T0[W4].(func(*base.Module, int32, int32) int32)(m, Dz, fd)
	a = m.M
	DF = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < DF {
		goto gg
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = DG
	if DG != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
gg:
	if DE == 0 {
		o = mC
		p = dh
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = DE
	DH = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < DH {
		goto gh
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = DI
	if DI != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
gh:
	W5 = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[69])))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	W6 = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(W6)+72))
	if DK == 0 {
		goto pf
	}
	W7 = m.T0[DK].(func(*base.Module, int32, int32) int32)(m, mE, DJ)
	a = m.M
	bd = W7
pg:
	if bd != 0 {
		goto ph
	}
	o = 410
	p = dh
	goto b
pf:
	W8 = m.Env.PyObject_GetAttr(m, mE, DJ)
	a = m.M
	bd = W8
	goto pg
ph:
	W9 = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[79])))
	DM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Xa = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	DN = *(*int32)(unsafe.Add(a, uint32(Xa)+76))
	if DN == 0 {
		goto pi
	}
	Xb = m.T0[DN].(func(*base.Module, int32, int32, int32) int32)(m, bd, DL, DM)
	a = m.M
	DO = Xb
pj:
	DP = 0
	if DP <= DO {
		goto pk
	}
	H = 410
	I = DP
	J = bd
	K = 0
	goto g
pi:
	Xc = m.Env.PyObject_SetAttr(m, bd, DL, DM)
	a = m.M
	DO = Xc
	goto pj
pk:
	DQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < DQ {
		be = aa
		goto o
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = DR
	if DR != 0 {
		be = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	be = aa
	goto o
oe:
	Xg = m.Env.PyObject_GetAttr(m, mF, DS)
	a = m.M
	bf = Xg
	goto of
oi:
	D8 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < D8 {
		goto gi
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = D9
	if D9 != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
gi:
	Xm = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[26])))
	mI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Xn = *(*int32)(unsafe.Add(a, uint32(mI)+4))
	Eb = *(*int32)(unsafe.Add(a, uint32(Xn)+72))
	if Eb == 0 {
		goto pl
	}
	Xo = m.T0[Eb].(func(*base.Module, int32, int32) int32)(m, mI, Ea)
	a = m.M
	bZ = Xo
pm:
	if bZ != 0 {
		goto pn
	}
	o = 415
	p = 0
	goto b
pl:
	Xp = m.Env.PyObject_GetAttr(m, mI, Ea)
	a = m.M
	bZ = Xp
	goto pm
pn:
	Xq = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[69])))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Xr = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	Ed = *(*int32)(unsafe.Add(a, uint32(Xr)+76))
	if Ed == 0 {
		goto po
	}
	Xs = m.T0[Ed].(func(*base.Module, int32, int32, int32) int32)(m, mJ, Ec, bZ)
	a = m.M
	Ee = Xs
pp:
	Ef = 0
	if Ef <= Ee {
		goto pq
	}
	H = 415
	I = Ef
	J = bZ
	K = 0
	goto g
po:
	Xt = m.Env.PyObject_SetAttr(m, mJ, Ec, bZ)
	a = m.M
	Ee = Xt
	goto pp
pq:
	Eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < Eg {
		goto bB
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Eh
	if Eh != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto bB
h8:
	XK = m.Env.PyObject_GetAttr(m, b0, Ek)
	a = m.M
	bg = XK
	goto h9
ia:
	Em = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < Em {
		goto gj
	}
	En = Em + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = En
	if En != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
gj:
	XL = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	XM = m.G43
	if XL == XM {
		goto pr
	}
	hG = b8
	cm = bg
	hH = -2147483648
bK:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mS
	XN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = XN
	Es = Fn9090(m, cm, hG, hH)
	a = m.M
	XO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, XO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mS
	Et = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Et {
		goto gk
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Eu
	if Eu != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gk:
	mT = 0
	if Es == mT {
		h = l0
		i = l1
		g = b
		j = mO
		k = mS
		l = mT
		n = mT
		goto c
	}
	XP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Es
	Fn9077(m, XP)
	a = m.M
	XQ = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[44])))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+84))
	XR = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(XR)+72))
	if Ew == 0 {
		goto ps
	}
	XS = m.T0[Ew].(func(*base.Module, int32, int32) int32)(m, mU, Ev)
	a = m.M
	aC = XS
pt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC != 0 {
		goto pu
	}
	q = l0
	r = l1
	f = b
	s = 425
	goto d
pr:
	mP = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mP
	fe = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Eo {
		goto pv
	}
	*(*int32)(unsafe.Add(a, uint32(mP))) = Eo + 1
pv:
	Ep = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Ep {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = Ep + 1
pw:
	mQ = 1
	mR = b + 104
	Eq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Eq {
		hG = mR
		cm = fe
		hH = mQ
		goto bK
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Er
	if Er != 0 {
		hG = mR
		cm = fe
		hH = mQ
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	hG = mR
	cm = fe
	hH = mQ
	goto bK
ps:
	XT = m.Env.PyObject_GetAttr(m, mU, Ev)
	a = m.M
	aC = XT
	goto pt
pu:
	Ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ex {
		goto px
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ex + 1
px:
	XU = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[26])))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	XV = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	Ez = *(*int32)(unsafe.Add(a, uint32(XV)+72))
	if Ez == 0 {
		goto py
	}
	XW = m.T0[Ez].(func(*base.Module, int32, int32) int32)(m, mV, Ey)
	a = m.M
	di = XW
pz:
	if di != 0 {
		goto pA
	}
	bs = 425
	bt = aC
	goto m
py:
	XX = m.Env.PyObject_GetAttr(m, mV, Ey)
	a = m.M
	di = XX
	goto pz
pA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	XY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = XY
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	hI = m.Env.PyObject_VectorcallMethod(m, X0, b+104, int32(-2147483645), int32(0))
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < EA {
		goto gl
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = EB
	if EB != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
gl:
	EC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < EC {
		goto gm
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ED
	if ED != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
gm:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	EE = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < EE {
		goto gn
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = EF
	if EF != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if hI == 0 {
		q = l0
		r = l1
		f = b
		s = 425
		goto d
	}
	EG = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < EG {
		goto gp
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = EH
	if EH != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
gp:
	X1 = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[26])))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	X2 = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	EJ = *(*int32)(unsafe.Add(a, uint32(X2)+72))
	if EJ == 0 {
		goto pB
	}
	X3 = m.T0[EJ].(func(*base.Module, int32, int32) int32)(m, mX, EI)
	a = m.M
	av = X3
pC:
	ff = 426
	hJ = 0
	if av == hJ {
		o = ff
		p = hJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	EK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < EK {
		goto pD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = EK + 1
pD:
	X5 = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[53])))
	b1 = Fn9089(m, X6)
	a = m.M
	if b1 != 0 {
		goto pE
	}
	h = l0
	i = l1
	g = b
	j = ff
	k = 0
	l = av
	n = hJ
	goto c
pB:
	X4 = m.Env.PyObject_GetAttr(m, mX, EI)
	a = m.M
	av = X4
	goto pC
pE:
	X7 = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[54])))
	X8 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(X8)+72))
	if EM == 0 {
		goto pF
	}
	X9 = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, b1, EL)
	a = m.M
	bh = X9
pG:
	if bh != 0 {
		goto pH
	}
	h = l0
	i = l1
	g = b
	j = ff
	k = b1
	l = av
	n = hJ
	goto c
pF:
	Ya = m.Env.PyObject_GetAttr(m, b1, EL)
	a = m.M
	bh = Ya
	goto pG
pH:
	EN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < EN {
		goto gq
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = EO
	if EO != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
gq:
	Yb = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	Yc = m.G43
	if Yb == Yc {
		goto pI
	}
	ET = b8
	m0 = 0
	fg = bh
	EU = -2147483647
pJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m0
	Yd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Yd
	fh = Fn9090(m, fg, ET, EU)
	a = m.M
	Fn9077(m, m0)
	a = m.M
	EV = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < EV {
		goto gr
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = EW
	if EW != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
gr:
	if fh == 0 {
		bq = ff
		br = av
		goto n
	}
	Ye = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ye
	Yf = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fh
	EX = 0
	hK = m.Env.PyObject_VectorcallMethod(m, Yg, b+104, int32(-2147483646), EX)
	a = m.M
	Yh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9077(m, Yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = EX
	EY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < EY {
		goto gs
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = EZ
	if EZ != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
gs:
	E0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < E0 {
		goto gt
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = E1
	if E1 != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
gt:
	if hK == 0 {
		Iu = ff
		goto cb
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < E2 {
		goto gu
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = E3
	if E3 != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
gu:
	m1 = 0
	E4 = m.Env.PyList_New(m, m1)
	a = m.M
	if E4 != 0 {
		goto pK
	}
	o = 427
	p = m1
	goto b
pI:
	mY = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	EP = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if 1073741823 < EP {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(mZ))) = EP + 1
pL:
	EQ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < EQ {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(mY))) = EQ + 1
pM:
	ER = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ER {
		goto gv
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ES
	if ES != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
gv:
	ET = b + 104
	m0 = mZ
	fg = mY
	EU = 2
	goto pJ
pK:
	Yi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E4
	Fn9077(m, Yi)
	a = m.M
	Yj = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[32])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Yk = *(*int32)(unsafe.Add(a, uint32(m2)+4))
	E6 = *(*int32)(unsafe.Add(a, uint32(Yk)+72))
	if E6 == 0 {
		goto pN
	}
	Yl = m.T0[E6].(func(*base.Module, int32, int32) int32)(m, m2, E5)
	a = m.M
	ab = Yl
pO:
	if ab != 0 {
		goto pP
	}
	o = 428
	p = m1
	goto b
pN:
	Ym = m.Env.PyObject_GetAttr(m, m2, E5)
	a = m.M
	ab = Ym
	goto pO
pP:
	E7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Yn = m.G20
	if E7 == Yn {
		goto pQ
	}
	Yo = m.G21
	if E7 != Yo {
		goto pR
	}
pQ:
	E8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if E8 <= 1073741823 {
		goto pS
	}
	fi = 0
	F = ab
	cn = 0
	goto A
pR:
	Fb = 0
	Fc = 428
	hL = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if hL != 0 {
		goto h7
	}
	Fd = Fc
	Fe = ab
	Ff = Fb
	goto co
pS:
	E9 = E8 + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = E9
	Fa = 0
	m3 = E9
	hM = Fa
	hN = ab
	hO = Fa
	goto cn
R:
	Fo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Fo {
		goto gw
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = Fp
	if Fp != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
gw:
	Fq = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[28])))
	m8 = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[53])))
	Yy = *(*int32)(unsafe.Add(a, uint32(m8)+12))
	fj = m.Env.X_PyDict_GetItem_KnownHash(m, Yx, m8, Yy)
	a = m.M
	if fj == 0 {
		goto pT
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Fr {
		bj = fj
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = Fr + 1
	bj = fj
gx:
	YC = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[54])))
	YD = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	Fv = *(*int32)(unsafe.Add(a, uint32(YD)+72))
	if Fv == 0 {
		goto pU
	}
	YE = m.T0[Fv].(func(*base.Module, int32, int32) int32)(m, bj, Fu)
	a = m.M
	m9 = YE
pV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m9
	if m9 != 0 {
		goto pW
	}
	bs = 432
	bt = bj
	goto m
h1:
	Fm = m.T0[cn].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if Fm != 0 {
		FT = Fm
		fl = bi
		goto h3
	}
	Fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fn == 0 {
		goto R
	}
	Yu = m.G22
	Yv = *(*int32)(unsafe.Add(a, uint32(Yu)))
	Yw = Fn9121(m, Fn, Yv)
	a = m.M
	if Yw != 0 {
		goto pX
	}
	bq = 428
	br = F
	goto n
cj:
	*(*int32)(unsafe.Add(a, uint32(m6))) = Fl + 1
	m7 = m6
	goto ck
h2:
	if Fi <= bi {
		goto R
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(F+16+bi<<2)))
	Fk = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < Fk {
		m7 = m5
		goto ck
	}
	m6 = m5
	Fl = Fk
	goto cj
pX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
gy:
	o = 432
	p = 0
	goto b
pT:
	Fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Fs == 0 {
		goto pY
	}
	Yz = m.G11
	YA = *(*int32)(unsafe.Add(a, uint32(Yz)))
	YB = m.Env.PyErr_GivenExceptionMatches(m, Fs, YA)
	a = m.M
	if YB == 0 {
		goto gy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pY:
	Ft = Fn9101(m, m8)
	a = m.M
	if Ft == 0 {
		goto gy
	}
	bj = Ft
	goto gx
pU:
	YF = m.Env.PyObject_GetAttr(m, bj, Fu)
	a = m.M
	m9 = YF
	goto pV
pW:
	Fw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Fw {
		goto gz
	}
	Fx = Fw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Fx
	if Fx != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
gz:
	na = *(*int32)(unsafe.Add(a, uint32(b)+116))
	YG = *(*int32)(unsafe.Add(a, uint32(na)+4))
	YH = m.G43
	if YG == YH {
		goto pZ
	}
	b2 = 0
	hP = -2147483647
	hQ = b + 108
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	YI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = YI
	YJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b3 = Fn9090(m, YJ, hQ, hP)
	a = m.M
	if b2 == 0 {
		goto bM
	}
	FC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < FC {
		goto bM
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = FD
	if FD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bM:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	FE = *(*int32)(unsafe.Add(a, uint32(nf)))
	if 1073741823 < FE {
		goto gA
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = FF
	if FF != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, nf)
	a = m.M
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if b3 != 0 {
		goto p0
	}
	q = l0
	r = l1
	f = b
	s = 432
	goto d
pZ:
	nb = *(*int32)(unsafe.Add(a, uint32(na)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(na)+12))
	Fy = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Fy {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = Fy + 1
p1:
	Fz = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < Fz {
		goto p2
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = Fz + 1
p2:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nb
	nd = 2
	ne = b + 104
	FA = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < FA {
		b2 = fk
		hP = nd
		hQ = ne
		goto bL
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = FB
	if FB != 0 {
		b2 = fk
		hP = nd
		hQ = ne
		goto bL
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	b2 = fk
	hP = nd
	hQ = ne
	goto bL
p0:
	YK = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[26])))
	ng = *(*int32)(unsafe.Add(a, uint32(c)+84))
	YL = *(*int32)(unsafe.Add(a, uint32(ng)+4))
	FH = *(*int32)(unsafe.Add(a, uint32(YL)+72))
	if FH == 0 {
		goto p3
	}
	YM = m.T0[FH].(func(*base.Module, int32, int32) int32)(m, ng, FG)
	a = m.M
	dj = YM
p4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dj
	if dj != 0 {
		goto p5
	}
	dy = l0
	dz = l1
	dA = b
	dB = 432
	dC = b3
	goto K
p3:
	YN = m.Env.PyObject_GetAttr(m, ng, FG)
	a = m.M
	dj = YN
	goto p4
p5:
	YO = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(YO)+uint32(_consts[78])))
	YP = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	FJ = *(*int32)(unsafe.Add(a, uint32(YP)+76))
	if FJ == 0 {
		goto p6
	}
	YQ = m.T0[FJ].(func(*base.Module, int32, int32, int32) int32)(m, dj, FI, b3)
	a = m.M
	FK = YQ
p7:
	FL = 0
	if FL <= FK {
		goto p8
	}
	h = l0
	i = l1
	g = b
	j = 432
	k = 0
	l = b3
	n = FL
	goto c
p6:
	YR = m.Env.PyObject_SetAttr(m, dj, FI, b3)
	a = m.M
	FK = YR
	goto p7
p8:
	FM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < FM {
		goto gB
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = FN
	if FN != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
gB:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	FO = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < FO {
		goto gC
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = FP
	if FP != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	FQ = m.G5
	FR = *(*int32)(unsafe.Add(a, uint32(FQ)))
	if 1073741823 < FR {
		v = l0
		D = b
		E = FQ
		goto e
	}
	FS = m.G5
	*(*int32)(unsafe.Add(a, uint32(FS))) = FR + 1
	v = l0
	D = b
	E = FS
	goto e
gD:
	F0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if 1073741823 < nk {
		goto gE
	}
	F1 = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = F1
	if F1 != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	if F0 != fn {
		bi = fl
		goto aA
	}
	goto cl
h4:
	FZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if FZ == 0 {
		goto p9
	}
	YV = m.G11
	YW = *(*int32)(unsafe.Add(a, uint32(YV)))
	YX = m.Env.PyErr_GivenExceptionMatches(m, FZ, YW)
	a = m.M
	if YX == 0 {
		goto cc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p9:
	nj = Fn9101(m, ni)
	a = m.M
	if nj == 0 {
		goto cc
	}
	YY = *(*int32)(unsafe.Add(a, uint32(nj)))
	nk = YY
	fn = nj
	goto gD
h5:
	FY = FX + 1
	*(*int32)(unsafe.Add(a, uint32(fm))) = FY
	nk = FY
	fn = fm
	goto gD
gE:
	if F0 != fn {
		bi = fl
		goto aA
	}
	goto cl
h6:
	F4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if F4 == 0 {
		goto qa
	}
	Y1 = m.G11
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)))
	Y3 = m.Env.PyErr_GivenExceptionMatches(m, F4, Y2)
	a = m.M
	if Y3 == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
qa:
	F5 = Fn9101(m, nl)
	a = m.M
	if F5 == 0 {
		goto cd
	}
	nm = F5
	goto cm
hZ:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Zr = m.G31
	if fs == Zr {
		goto gF
	}
	Zs = m.G30
	if fs == Zs {
		goto gF
	}
	Zt = m.G5
	if fs != Zt {
		goto qb
	}
gF:
	Zu = m.G31
	GD = base.B2i32(fs == Zu)
qc:
	if GD == 0 {
		goto qd
	}
	ns = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ns
	if ns != 0 {
		goto qe
	}
	q = l0
	r = l1
	f = b
	s = 444
	goto d
h0:
	Y7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[80])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	F9 = *(*int32)(unsafe.Add(a, uint32(Y8)+72))
	if F9 == 0 {
		goto qf
	}
	Y9 = m.T0[F9].(func(*base.Module, int32, int32) int32)(m, b4, F8)
	a = m.M
	bk = Y9
qg:
	if bk != 0 {
		goto qh
	}
	Ga = 0
	H = 437
	I = Ga
	J = b4
	K = Ga
	goto g
qf:
	Za = m.Env.PyObject_GetAttr(m, b4, F8)
	a = m.M
	bk = Za
	goto qg
qh:
	Gb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Gb {
		goto gG
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Gc
	if Gc != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
gG:
	Zb = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	Zc = m.G43
	if Zb == Zc {
		goto qi
	}
	hT = -2147483648
	hU = b8
	co = bk
	fr = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fr
	Zd = Fn9090(m, co, hU, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Zd
	Fn9077(m, fr)
	a = m.M
	Gh = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Gh {
		goto gH
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Gi
	if Gi != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
gH:
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Gj != 0 {
		goto qj
	}
	q = l0
	r = l1
	f = b
	s = 437
	goto d
qi:
	fp = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	Gd = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Gd {
		goto qk
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = Gd + 1
qk:
	Ge = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Ge {
		goto ql
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = Ge + 1
ql:
	nn = 1
	no = b + 104
	Gf = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Gf {
		hT = nn
		hU = no
		co = fp
		fr = fq
		goto bN
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Gg
	if Gg != 0 {
		hT = nn
		hU = no
		co = fp
		fr = fq
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	hT = nn
	hU = no
	co = fp
	fr = fq
	goto bN
qj:
	Ze = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Gj
	Fn9077(m, Ze)
	a = m.M
	Gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gk
	Zf = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Zf)+uint32(_consts[44])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Zg = *(*int32)(unsafe.Add(a, uint32(np)+4))
	Gm = *(*int32)(unsafe.Add(a, uint32(Zg)+72))
	if Gm == Gk {
		goto qm
	}
	Zh = m.T0[Gm].(func(*base.Module, int32, int32) int32)(m, np, Gl)
	a = m.M
	ac = Zh
qn:
	if ac != 0 {
		goto qo
	}
	o = 438
	p = 0
	goto b
qm:
	Zi = m.Env.PyObject_GetAttr(m, np, Gl)
	a = m.M
	ac = Zi
	goto qn
qo:
	Gn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Gn {
		goto qp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = Gn + 1
qp:
	Zj = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[26])))
	nq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	Zk = *(*int32)(unsafe.Add(a, uint32(nq)+4))
	Gp = *(*int32)(unsafe.Add(a, uint32(Zk)+72))
	if Gp == 0 {
		goto qq
	}
	Zl = m.T0[Gp].(func(*base.Module, int32, int32) int32)(m, nq, Go)
	a = m.M
	dk = Zl
qr:
	if dk != 0 {
		goto qs
	}
	nr = 0
	cv = 438
	cw = nr
	bw = ac
	cx = nr
	cy = nr
	cz = ac
	goto q
qq:
	Zm = m.Env.PyObject_GetAttr(m, nq, Go)
	a = m.M
	dk = Zm
	goto qr
qs:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dk
	Zn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Zn
	Zo = m.G1
	Zp = *(*int32)(unsafe.Add(a, uint32(Zo)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	Zq = m.Env.PyObject_VectorcallMethod(m, Zp, b+104, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Zq
	Gq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Gq {
		goto gI
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Gr
	if Gr != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
gI:
	Gs = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Gs {
		goto gJ
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Gt
	if Gt != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
gJ:
	Gu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Gu {
		goto gK
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Gv
	if Gv != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
gK:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hV == 0 {
		q = l0
		r = l1
		f = b
		s = 438
		goto d
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Gw {
		goto gL
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Gx
	if Gx != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Gy = m.G5
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)))
	if 1073741823 < Gz {
		v = l0
		D = b
		E = Gy
		goto e
	}
	GA = m.G5
	*(*int32)(unsafe.Add(a, uint32(GA))) = Gz + 1
	v = l0
	D = b
	E = GA
	goto e
qb:
	GB = 0
	GC = m.Env.PyObject_IsTrue(m, fs)
	a = m.M
	if GB <= GC {
		GD = GC
		goto qc
	}
	o = 443
	p = GB
	goto b
gM:
	Fn9077(m, GH)
	a = m.M
	GI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GI
	ZD = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ZD)+uint32(_consts[32])))
	nv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ZE = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	GK = *(*int32)(unsafe.Add(a, uint32(ZE)+72))
	if GK == GI {
		goto qt
	}
	ZF = m.T0[GK].(func(*base.Module, int32, int32) int32)(m, nv, GJ)
	a = m.M
	bl = ZF
qu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bl
	if bl != 0 {
		goto qv
	}
	q = l0
	r = l1
	f = b
	s = 447
	goto d
qd:
	nu = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nu
	if nu != 0 {
		goto qw
	}
	q = l0
	r = l1
	f = b
	s = 446
	goto d
qe:
	Zv = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[38])))
	GE = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < GE {
		GF = ns
		GG = nt
		goto qx
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = GE + 1
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[38])))
	Zy = *(*int32)(unsafe.Add(a, uint32(b)+116))
	GF = Zy
	GG = Zx
qx:
	Zz = *(*int32)(unsafe.Add(a, uint32(GF)+12))
	*(*int32)(unsafe.Add(a, uint32(Zz))) = GG
	ZA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ZB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ZB
	GH = ZA
	goto gM
qw:
	ZC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = nu
	GH = ZC
	goto gM
qt:
	ZG = m.Env.PyObject_GetAttr(m, nv, GJ)
	a = m.M
	bl = ZG
	goto qu
qv:
	GL = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ZH = m.G20
	if GL == ZH {
		goto qy
	}
	ZI = m.G21
	if GL != ZI {
		goto qz
	}
qy:
	GM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if GM <= 1073741823 {
		goto qA
	}
	nx = bl
	ny = 0
	nz = 0
gN:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	GR = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < GR {
		goto gO
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = GS
	if GS != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
gO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	G = nx
	GT = ny
	hX = nz
	goto ce
qz:
	GO = 447
	nw = 0
	hW = m.Env.PyObject_GetIter(m, bl)
	a = m.M
	if hW == nw {
		ax = GO
		ay = nw
		goto j
	}
	GP = 0
	ZJ = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	GQ = *(*int32)(unsafe.Add(a, uint32(ZJ)+112))
	if GQ == GP {
		h = l0
		i = l1
		g = b
		j = GO
		k = nw
		l = hW
		n = GP
		goto c
	}
	nx = hW
	ny = -1
	nz = GQ
	goto gN
qA:
	*(*int32)(unsafe.Add(a, uint32(bl))) = GM + 1
	GN = 0
	nx = bl
	ny = GN
	nz = GN
	goto gN
qB:
	h = l0
	i = l1
	g = b
	j = 451
	k = 0
	l = G
	n = Ip
	goto c
Q:
	G2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < G2 {
		goto gP
	}
	G3 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = G3
	if G3 != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
gP:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ZQ = m.G31
	if ft == ZQ {
		goto gQ
	}
	ZR = m.G30
	if ft == ZR {
		goto gQ
	}
	ZS = m.G5
	if ft != ZS {
		goto qC
	}
gQ:
	ZT = m.G31
	G8 = base.B2i32(ft == ZT)
qD:
	if G8 == 0 {
		goto H
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ZU = *(*int32)(unsafe.Add(a, uint32(nF)+8))
	if ZU == 0 {
		goto qE
	}
	ZV = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(ZV)))
	G9 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < G9 {
		nG = hZ
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = G9 + 1
	nG = hZ
gR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nG
	Hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Hc
	Hd = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[28])))
	nH = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[81])))
	ZX = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	fu = m.Env.X_PyDict_GetItem_KnownHash(m, ZW, nH, ZX)
	a = m.M
	if fu == Hc {
		goto qF
	}
	He = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < He {
		bm = fu
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = He + 1
	bm = fu
gS:
	Z1 = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[40])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Hi = *(*int32)(unsafe.Add(a, uint32(Z2)+72))
	if Hi == 0 {
		goto qG
	}
	Z3 = m.T0[Hi].(func(*base.Module, int32, int32) int32)(m, bm, Hh)
	a = m.M
	bn = Z3
qH:
	if bn != 0 {
		goto qI
	}
	Hj = 0
	H = 457
	I = Hj
	J = bm
	K = Hj
	goto g
hQ:
	nE = m.T0[hX].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nE
	if nE != 0 {
		H8 = nE
		cs = aw
		goto hS
	}
	GZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if GZ == 0 {
		goto Q
	}
	ZN = m.G22
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)))
	ZP = Fn9121(m, GZ, ZO)
	a = m.M
	if ZP != 0 {
		goto qJ
	}
	bq = 447
	br = G
	goto n
cf:
	*(*int32)(unsafe.Add(a, uint32(nD))) = GY + 1
	hY = nD
	goto cg
hR:
	if GV <= aw {
		goto Q
	}
	nC = *(*int32)(unsafe.Add(a, uint32(G+16+aw<<2)))
	GX = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < GX {
		hY = nC
		goto cg
	}
	GY = GX
	nD = nC
	goto cf
qJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
qC:
	G4 = 0
	G7 = m.Env.PyObject_IsTrue(m, ft)
	a = m.M
	if G4 <= G7 {
		G8 = G7
		goto qD
	}
	o = 455
	p = G4
	goto b
gT:
	o = 457
	p = 0
	goto b
H:
	HF = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[28])))
	nL = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[53])))
	aaj = *(*int32)(unsafe.Add(a, uint32(nL)+12))
	fx = m.Env.X_PyDict_GetItem_KnownHash(m, aai, nL, aaj)
	a = m.M
	if fx == 0 {
		goto qK
	}
	HG = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < HG {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = HG + 1
qL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx
	h7 = fx
qM:
	aan = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[54])))
	aao = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	HJ = *(*int32)(unsafe.Add(a, uint32(aao)+72))
	if HJ == 0 {
		goto qN
	}
	aap = m.T0[HJ].(func(*base.Module, int32, int32) int32)(m, h7, HI)
	a = m.M
	bo = aap
qO:
	nN = 460
	if bo == 0 {
		Iu = nN
		goto cb
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	HK = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < HK {
		goto gU
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = HL
	if HL != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
gU:
	HM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = HM
	aar = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	aas = m.G43
	if aar == aas {
		goto qP
	}
	h8 = -2147483647
	b5 = HM
	cr = bo
	h9 = GU
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	aat = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aat
	b6 = Fn9090(m, cr, h9, h8)
	a = m.M
	if b5 == 0 {
		goto bP
	}
	HR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < HR {
		goto bP
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = HS
	if HS != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bP:
	HT = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < HT {
		goto gV
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = HU
	if HU != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
gV:
	nR = 0
	if b6 == nR {
		o = nN
		p = nR
		goto b
	}
	aau = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[26])))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aav = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	HW = *(*int32)(unsafe.Add(a, uint32(aav)+72))
	if HW == 0 {
		goto qQ
	}
	aaw = m.T0[HW].(func(*base.Module, int32, int32) int32)(m, nS, HV)
	a = m.M
	bp = aaw
qR:
	if bp != 0 {
		goto qS
	}
	h = l0
	i = l1
	g = b
	j = nN
	k = 0
	l = b6
	n = nR
	goto c
qE:
	Ha = 0
	Hb = Fn9204(m, nF, Ha)
	a = m.M
	if Hb != 0 {
		nG = Hb
		goto gR
	}
	o = 456
	p = Ha
	goto b
qF:
	Hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hf == 0 {
		goto qT
	}
	ZY = m.G11
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	Z0 = m.Env.PyErr_GivenExceptionMatches(m, Hf, ZZ)
	a = m.M
	if Z0 == 0 {
		goto gT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
qT:
	Hg = Fn9101(m, nH)
	a = m.M
	if Hg == 0 {
		goto gT
	}
	bm = Hg
	goto gS
qG:
	Z4 = m.Env.PyObject_GetAttr(m, bm, Hh)
	a = m.M
	bn = Z4
	goto qH
qI:
	Hk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Hk {
		goto gW
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Hl
	if Hl != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
gW:
	Z5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	Z6 = m.G43
	if Z5 == Z6 {
		goto qU
	}
	h0 = GU
	cp = bn
	h1 = -2147483647
bQ:
	Z7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z7
	Z8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z8
	cq = Fn9090(m, cp, h0, h1)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if h2 == 0 {
		goto bR
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Hq {
		goto bR
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Hr
	if Hr != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
bR:
	Hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Hs
	Ht = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < Ht {
		goto gX
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = Hu
	if Hu != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
gX:
	if cq != 0 {
		goto qV
	}
	o = 457
	p = Hs
	goto b
qU:
	nI = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nI
	fv = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	Hm = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Hm {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(nI))) = Hm + 1
qW:
	Hn = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Hn {
		goto qX
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = Hn + 1
qX:
	nJ = 2
	nK = b + 104
	Ho = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Ho {
		h0 = nK
		cp = fv
		h1 = nJ
		goto bQ
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Hp
	if Hp != 0 {
		h0 = nK
		cp = fv
		h1 = nJ
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h0 = nK
	cp = fv
	h1 = nJ
	goto bQ
qV:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cq
	Z9 = m.G31
	if cq == Z9 {
		goto gY
	}
	aaa = m.G30
	if cq == aaa {
		goto gY
	}
	aab = m.G5
	if cq != aab {
		goto qY
	}
gY:
	aac = m.G31
	Hx = base.B2i32(cq == aac)
qZ:
	if Hx == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Hy = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Hy {
		goto q0
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = Hy + 1
q0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h3
	Hz = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aad
	h4 = 0
	aae = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[71])))
	dl = m.Env.PyObject_VectorcallMethod(m, aae, b+104, int32(-2147483646), h4)
	a = m.M
	Fn9077(m, h3)
	a = m.M
	h5 = 459
	if dl == h4 {
		o = h5
		p = h4
		goto b
	}
	HA = m.Env.PyObject_Size(m, dl)
	a = m.M
	if HA != -1 {
		goto q1
	}
	h = l0
	i = l1
	g = b
	j = h5
	k = 0
	l = dl
	n = h4
	goto c
qY:
	Hv = 0
	Hw = m.Env.PyObject_IsTrue(m, cq)
	a = m.M
	if Hv <= Hw {
		Hx = Hw
		goto qZ
	}
	o = 458
	p = Hv
	goto b
q1:
	HB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < HB {
		goto gZ
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = HC
	if HC != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
gZ:
	fw = 0
	aaf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dm = Fn9224(m, aaf, HA, fw, fw, 1, fw)
	a = m.M
	if dm == fw {
		o = h5
		p = fw
		goto b
	}
	h6 = 0
	aag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aah = Fn9222(m, aag, h6, dm, h6)
	a = m.M
	if !(h6 <= aah) {
		h = l0
		i = l1
		g = b
		j = h5
		k = 0
		l = dm
		n = h6
		goto c
	}
	HD = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < HD {
		goto H
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = HE
	if HE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto H
qK:
	HH = m.Env.PyErr_Occurred(m)
	a = m.M
	if HH == 0 {
		goto g0
	}
	aak = m.G11
	aal = *(*int32)(unsafe.Add(a, uint32(aak)))
	aam = m.Env.PyErr_GivenExceptionMatches(m, HH, aal)
	a = m.M
	if aam != 0 {
		goto q2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	q = l0
	r = l1
	f = b
	s = 460
	goto d
g0:
	nM = Fn9101(m, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nM
	if nM != 0 {
		h7 = nM
		goto qM
	}
	q = l0
	r = l1
	f = b
	s = 460
	goto d
q2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g0
qN:
	aaq = m.Env.PyObject_GetAttr(m, h7, HI)
	a = m.M
	bo = aaq
	goto qO
qP:
	fy = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	HN = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < HN {
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = HN + 1
q3:
	HO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < HO {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = HO + 1
q4:
	nP = 2
	nQ = b + 104
	HP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < HP {
		h8 = nP
		b5 = fz
		cr = fy
		h9 = nQ
		goto bO
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = HQ
	if HQ != 0 {
		h8 = nP
		b5 = fz
		cr = fy
		h9 = nQ
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	h8 = nP
	b5 = fz
	cr = fy
	h9 = nQ
	goto bO
qQ:
	aax = m.Env.PyObject_GetAttr(m, nS, HV)
	a = m.M
	bp = aax
	goto qR
qS:
	aay = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[78])))
	aaz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	HY = *(*int32)(unsafe.Add(a, uint32(aaz)+76))
	if HY == 0 {
		goto q5
	}
	aaA = m.T0[HY].(func(*base.Module, int32, int32, int32) int32)(m, bp, HX, b6)
	a = m.M
	HZ = aaA
q6:
	H0 = 0
	if H0 <= HZ {
		goto q7
	}
	H = 460
	I = b6
	J = bp
	K = H0
	goto g
q5:
	aaB = m.Env.PyObject_SetAttr(m, bp, HX, b6)
	a = m.M
	HZ = aaB
	goto q6
q7:
	H1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < H1 {
		goto g1
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = H2
	if H2 != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
g1:
	H3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < H3 {
		goto g2
	}
	H4 = H3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = H4
	if H4 != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
g2:
	H5 = m.G5
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)))
	if 1073741823 < H6 {
		v = l0
		D = b
		E = H5
		goto e
	}
	H7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(H7))) = H6 + 1
	v = l0
	D = b
	E = H7
	goto e
hT:
	Ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ie == 0 {
		goto g3
	}
	aaE = m.G11
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)))
	aaG = m.Env.PyErr_GivenExceptionMatches(m, Ie, aaF)
	a = m.M
	if aaG != 0 {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bx = l0
	by = l1
	bz = b
	bA = 448
	bB = G
	goto p
g3:
	nU = Fn9101(m, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nU
	if nU != 0 {
		fB = nU
		goto hV
	}
	bx = l0
	by = l1
	bz = b
	bA = 448
	bB = G
	goto p
q8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g3
hW:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aaN = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aaO = m.G20
	fD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if aaN != aaO {
		goto q9
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if Ik <= ib {
		goto g4
	}
	if ib <= Ik>>1 {
		goto g4
	}
	Il = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Il {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = Il + 1
ra:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = ib + 1
	aaP = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	*(*int32)(unsafe.Add(a, uint32(aaP+ib<<2))) = fD
	aw = cs
	goto z
hX:
	Ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ij == 0 {
		goto g5
	}
	aaK = m.G11
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)))
	aaM = m.Env.PyErr_GivenExceptionMatches(m, Ij, aaL)
	a = m.M
	if aaM != 0 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bx = l0
	by = l1
	bz = b
	bA = 449
	bB = G
	goto p
g5:
	nW = Fn9101(m, nV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = nW
	if nW != 0 {
		nY = nW
		goto ci
	}
	bx = l0
	by = l1
	bz = b
	bA = 449
	bB = G
	goto p
rb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g5
g6:
	goto qB
q9:
	aaR = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	nX = 0
	ic = m.Env.PyObject_VectorcallMethod(m, aaS, b+104, int32(-2147483646), nX)
	a = m.M
	if ic == nX {
		Ip = nX
		goto g6
	}
	In = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < In {
		aw = cs
		goto z
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Io
	if Io != 0 {
		aw = cs
		goto z
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
	aw = cs
	goto z
g4:
	Im = 0
	aaQ = m.Env.PyList_Append(m, ct, fD)
	a = m.M
	if Im <= aaQ {
		aw = cs
		goto z
	}
	Ip = Im
	goto g6
g7:
	ih = 299
	ii = cu
	goto P
aw:
	aa0 = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[29])))
	IJ = Fn9089(m, aa1)
	a = m.M
	if IJ != 0 {
		goto rc
	}
	ih = 300
	ii = cu
	goto P
g8:
	IH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 1073741823 < n3 {
		goto g9
	}
	II = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = II
	if II != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
	if IH != fF {
		goto au
	}
	goto aw
hO:
	IG = m.Env.PyErr_Occurred(m)
	a = m.M
	if IG == 0 {
		goto rd
	}
	aaW = m.G11
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)))
	aaY = m.Env.PyErr_GivenExceptionMatches(m, IG, aaX)
	a = m.M
	if aaY == 0 {
		goto g7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
rd:
	n2 = Fn9101(m, n1)
	a = m.M
	if n2 == 0 {
		goto g7
	}
	aaZ = *(*int32)(unsafe.Add(a, uint32(n2)))
	n3 = aaZ
	fF = n2
	goto g8
hP:
	IF = IE + 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = IF
	n3 = IF
	fF = fE
	goto g8
g9:
	if IH != fF {
		goto au
	}
	goto aw
rc:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Iz
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = IA
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cu
	Fn9120(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	T = b
	U = IJ
	goto i
hN:
	IR = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < IR {
		goto ha
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = IS
	if IS != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ha:
	IT = m.G5
	IU = *(*int32)(unsafe.Add(a, uint32(IT)))
	if 1073741823 < IU {
		v = l0
		D = b
		E = IT
		goto e
	}
	IV = m.G5
	*(*int32)(unsafe.Add(a, uint32(IV))) = IU + 1
	v = l0
	D = b
	E = IV
	goto e
hJ:
	aa7 = m.Env.PyObject_GetAttr(m, n6, I6)
	a = m.M
	O = aa7
	goto hK
hL:
	I8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < I8 {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = I8 + 1
re:
	I9 = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[28])))
	n7 = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[53])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	fG = m.Env.X_PyDict_GetItem_KnownHash(m, aa8, n7, aa9)
	a = m.M
	if fG == 0 {
		goto rf
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Ja {
		bu = fG
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = Ja + 1
	bu = fG
hb:
	abd = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[54])))
	abe = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Je = *(*int32)(unsafe.Add(a, uint32(abe)+72))
	if Je == 0 {
		goto rg
	}
	abf = m.T0[Je].(func(*base.Module, int32, int32) int32)(m, bu, Jd)
	a = m.M
	bv = abf
rh:
	Jf = 254
	if bv != 0 {
		goto ri
	}
	Jg = 0
	cv = Jf
	cw = O
	bw = O
	cx = Jg
	cy = bu
	cz = Jg
	goto q
hc:
	aE = JG
	aF = O
	aG = O
	aH = 0
	goto k
hd:
	JG = 254
	goto hc
rf:
	Jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jb == 0 {
		goto rj
	}
	aba = m.G11
	abb = *(*int32)(unsafe.Add(a, uint32(aba)))
	abc = m.Env.PyErr_GivenExceptionMatches(m, Jb, abb)
	a = m.M
	if abc == 0 {
		goto hd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
rj:
	Jc = Fn9101(m, n7)
	a = m.M
	if Jc == 0 {
		goto hd
	}
	bu = Jc
	goto hb
rg:
	abg = m.Env.PyObject_GetAttr(m, bu, Jd)
	a = m.M
	bv = abg
	goto rh
ri:
	Jh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Jh {
		goto he
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = Ji
	if Ji != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
he:
	abh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	abi = m.G43
	if abh == abi {
		goto rk
	}
	Jn = -2147483647
	fH = bv
	do = 0
	Jo = b + 108
rl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	abj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = abj
	abk = Fn9090(m, fH, Jo, Jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = abk
	if do == 0 {
		goto bS
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < Jp {
		goto bS
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = Jq
	if Jq != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bS:
	Jr = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Jr {
		goto hf
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Js
	if Js != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
hf:
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Jt == 0 {
		JG = Jf
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Jt
	abl = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	ik = m.Env.PyObject_VectorcallMethod(m, abm, b+104, int32(-2147483646), int32(0))
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Ju {
		goto hg
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Jv
	if Jv != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
hg:
	oa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Jw = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Jw {
		goto hh
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Jx
	if Jx != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
hh:
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Jy
	Jz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Jz {
		goto hi
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = JA
	if JA != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
hi:
	if ik != 0 {
		goto rm
	}
	d = 254
	e = Jy
	goto a
rk:
	n8 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	n9 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Jj = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Jj {
		goto rn
	}
	*(*int32)(unsafe.Add(a, uint32(n9))) = Jj + 1
rn:
	Jk = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < Jk {
		goto ro
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = Jk + 1
ro:
	Jl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Jl {
		goto hj
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Jm
	if Jm != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
hj:
	Jn = 2
	fH = n8
	do = n9
	Jo = b + 104
	goto rl
rm:
	JB = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < JB {
		goto hk
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = JC
	if JC != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
hk:
	JD = m.G5
	JE = *(*int32)(unsafe.Add(a, uint32(JD)))
	if 1073741823 < JE {
		v = l0
		D = b
		E = JD
		goto e
	}
	JF = m.G5
	*(*int32)(unsafe.Add(a, uint32(JF))) = JE + 1
	v = l0
	D = b
	E = JF
	goto e
hI:
	JO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if !(JO <= 1073741823) {
		h = cA
		i = cB
		g = cC
		j = cD
		k = cE
		l = cF
		n = cH
		goto c
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = JP
	if JP != 0 {
		h = cA
		i = cB
		g = cC
		j = cD
		k = cE
		l = cF
		n = cH
		goto c
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	h = cA
	i = cB
	g = cC
	j = cD
	k = cE
	l = cF
	n = cH
	goto c
hB:
	abo = *(*int32)(unsafe.Add(a, uint32(J0)+4))
	ai = abo
	goto hC
al:
	abC = m.Env.PyErr_GivenExceptionMatches(m, ai, aj)
	a = m.M
	oo = abC
	goto bU
bT:
	if J1&67108864 == 0 {
		goto al
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if 1 <= oh {
		goto rp
	}
	on = 0
hl:
	oo = on
	goto bU
w:
	J7 = fK
	goto hG
hE:
	og = ai
rq:
	if og == 0 {
		goto rr
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(og)+128))
	if J6 != aj {
		og = J6
		goto rq
	}
	fK = J2
	goto w
hF:
	oe = od + 16
	of = J3 + -1
rs:
	J4 = *(*int32)(unsafe.Add(a, uint32(oe)))
	J5 = base.B2i32(J4 == aj)
	if J4 == aj {
		fK = J5
		goto w
	}
	if of != 0 {
		oe = oe + 4
		of = of + -1
		goto rs
	}
	fK = J5
	goto w
rr:
	abv = m.G14
	fK = base.B2i32(aj == abv)
	goto w
rp:
	oi = aj + 16
	J8 = oh
rt:
	abw = *(*int32)(unsafe.Add(a, uint32(oi)))
	if ai == abw {
		goto ru
	}
	J9 = J8 + -1
	if J9 != 0 {
		oi = oi + 4
		J8 = J9
		goto rt
	}
	oj = 0
rv:
	dD = *(*int32)(unsafe.Add(a, uint32(aj+16+oj<<2)))
	abx = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	aby = *(*int32)(unsafe.Add(a, uint32(abx)+84))
	if -1 < aby {
		goto I
	}
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+87)))
	if abz&64 == 0 {
		goto I
	}
	is = 1
	if ai == dD {
		fL = is
		goto J
	}
	ok = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if ok == 0 {
		goto rw
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(ok)+8))
	if Ka < 1 {
		goto I
	}
	ol = ok + 16
	Kb = Ka
rx:
	abA = *(*int32)(unsafe.Add(a, uint32(ol)))
	if abA == dD {
		fL = is
		goto J
	}
	Kc = Kb + -1
	if Kc == 0 {
		goto I
	}
	ol = ol + 4
	Kb = Kc
	goto rx
ru:
	on = 1
	goto hl
J:
	on = fL
	goto hl
ry:
	fL = 0
	goto J
I:
	Ke = oj + 1
	if Ke != oh {
		oj = Ke
		goto rv
	}
	goto ry
rw:
	om = ai
rz:
	if om == 0 {
		goto rA
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(om)+128))
	if Kd != dD {
		om = Kd
		goto rz
	}
	fL = is
	goto J
rA:
	abB = m.G14
	if dD == abB {
		fL = is
		goto J
	}
	goto I
bV:
	m.Env.X_Py_Dealloc(m, Ko)
	a = m.M
	goto t
hH:
	m.Env.PyException_SetCause(m, dE, fM)
	a = m.M
	abF = m.G6
	abG = *(*int32)(unsafe.Add(a, uint32(abF)))
	m.Env.PyErr_SetObject(m, abG, dE)
	a = m.M
	Km = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Km {
		goto t
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Kn
	if Kn != 0 {
		goto t
	}
	Ko = dE
	goto bV
}
