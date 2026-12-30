//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p15"
	"unsafe"
)

func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, rf, b, rg, gS, rh, gT, ri, rj, c, gU, rk, gV, rl, gW, rm int32
	var rn, d, ro, gX, rp, gY, rq, rr, F, rs, rt, ru, rv, gZ, g0, g1 int32
	var g2, g3, g4, rw, rx, g5, g6, g7, eA, ry, g8, g9, ha, rz, eB, rA int32
	var bZ, hb, hc, rB, rC, rD, hd, eC, Z, rE, he, rF, hf, rG, rH, aD int32
	var eD, rI, rJ, cQ, cR, hg, hh, hi, hj, b0, hk, hl, hm, K, cS, hn int32
	var ho, hp, hq, hr, hs, b1, ht, rK, rL, hu, hv, hw, hx, eE, rM, hy int32
	var rN, eF, cT, cU, hz, cV, b2, aE, cW, k, l, O, P, aa, rO, rP int32
	var hA, rQ, eG, hB, eH, hC, hD, eI, cX, eJ, hE, rR, rS, rT, hF, hG int32
	var hH, hI, hJ, hK, cY, e, hL, hM, eK, rU, hN, hO, rV, eL, rW, b3 int32
	var hP, hQ, rX, rY, rZ, hR, eM, eN, q, hS, r0, r1, hT, hU, cZ, hV int32
	var r2, hW, eO, hX, hY, b4, r3, r4, r5, r6, eP, hZ, h0, h1, r7, r8 int32
	var r9, b5, h2, eQ, h3, b6, h4, y, c0, h5, h6, eR, sa, eS, be, h7 int32
	var h8, h9, ia, eT, sb, ib, ic, sc, sd, se, id, sf, sg, ie, ig, ih int32
	var ii, ij, ik, il, im, b7, G, in, io, ip, iq, bf, ir, is, it, sh int32
	var si, bg, bh, iu, iv, eU, eV, iw, ix, aF, c1, ab, c2, b8, iy, iz int32
	var iA, iB, iC, iD, iE, c3, sj, eW, aG, sk, iF, eX, iG, eY, iH, sl int32
	var bi, Q, R, iI, sm, sn, bj, bk, iJ, iK, eZ, e0, iL, iM, aH, c4 int32
	var ac, c5, b9, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, so, e1, sp, ca, i2, e2, c6, i3, i4, i5, c7, i6, i7, i8 int32
	var i9, sq, c8, aI, ad, sr, ja, ss, st, su, sv, sw, e3, jb, e4, jc int32
	var sx, jd, e5, je, sy, sz, e6, jf, p, c9, jg, sA, e7, sB, cb, jh int32
	var ji, sC, sD, sE, jj, aJ, jk, da, u, jl, jm, e8, sF, jn, jo, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, db, sR, dc, e9, jp, z int32
	var sS, dd, sT, sU, sV, jq, ae, jr, sW, sX, js, sY, sZ, jt, ju, jv int32
	var jw, jx, cc, jy, jz, jA, jB, s0, s1, cd, jC, jD, jE, jF, jG, jH int32
	var jI, de, s2, bl, s3, df, jJ, jK, jL, jM, jN, jO, dg, jP, jQ, jR int32
	var s4, s5, s6, jS, fa, fb, fc, fd, fe, bm, ff, bn, bo, ce, aK, jT int32
	var jU, jV, jW, jX, jY, dh, jZ, j0, j1, S, s7, fg, s8, j2, j3, fh int32
	var j4, cf, j5, fi, j6, bp, fj, bq, j7, j8, j9, di, ka, kb, kc, kd int32
	var ke, kf, br, dj, dk, s9, ta, dl, kg, kh, ki, kj, kk, kl, bs, af int32
	var km, dm, kn, ko, kp, kq, cg, kr, ks, aL, aM, ch, tb, tc, bt, bu int32
	var kt, ku, fk, fl, kv, kw, dn, aN, ag, do, ci, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, cj, td, te, bv, bw, kH, kI, fm, fn, kJ, kK int32
	var dp, ah, dq, dr, ck, kL, kM, kN, kO, fo, kP, kQ, bx, kR, kS, kT int32
	var tf, tg, kU, kV, kW, fp, th, kX, fq, ds, n, o, L, ai, ti, tj int32
	var kY, tk, fr, kZ, fs, k0, ft, k1, dt, fu, k2, tl, tm, tn, k3, k4 int32
	var k5, k6, k7, to, fv, tp, cl, k8, k9, tq, tr, ts, la, fw, cm, tt int32
	var tu, by, bz, lb, lc, fx, fy, ld, le, du, aO, aj, dv, cn, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, A, co, lp, tv, tw, lq, lr, fz int32
	var ls, tx, lt, fA, lu, lv, cp, ty, tz, tA, tB, fB, lw, lx, ly, tC int32
	var tD, tE, fC, lz, fD, lA, lB, lC, tF, dw, B, fE, lD, lE, fF, tG int32
	var fG, bA, lF, lG, lH, lI, lJ, tH, lK, lL, tI, tJ, tK, tL, tM, lM int32
	var lN, N, lO, lP, lQ, bB, lR, lS, lT, tN, tO, bC, bD, lU, lV, fH int32
	var fI, lW, lX, aP, ak, dx, dy, tP, lY, lZ, l3, l4, dz, l5, l6, dA int32
	var tQ, fJ, aQ, tR, l7, fK, l8, fL, l9, tS, bE, T, U, ma, tT, tU int32
	var bF, bG, mb, mc, fM, fN, md, me, aR, al, dB, dC, cq, mf, mg, mh int32
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, dD, mt, mu, mv, dE int32
	var mw, mx, fO, my, tV, dF, aS, am, tW, mz, tX, tY, tZ, t0, t1, fP int32
	var mA, fQ, mB, t2, mC, fR, mD, t3, t4, fS, mE, r, dG, mF, t5, fT int32
	var t6, cr, mG, mH, t7, t8, t9, mI, aT, mJ, bH, v, mK, mL, fU, ua int32
	var mM, mN, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, dH, um, dI int32
	var fV, mO, C, un, dJ, uo, up, uq, mP, an, mQ, ur, us, mR, ut, uu int32
	var mS, mT, mU, mV, mW, cs, mX, mY, mZ, m0, uv, uw, dK, m1, m2, m3 int32
	var m4, m5, m6, m7, dL, ux, bI, uy, dM, m8, m9, na, nb, nc, nd, dN int32
	var ne, nf, ng, nh, ni, nj, nk, fW, fX, fY, dO, dP, aU, dQ, aV, aW int32
	var ct, aX, nl, nm, nn, no, np, nq, nr, V, uz, uA, ns, nt, nu, fZ int32
	var nv, cu, nw, f0, nx, bJ, bK, f1, ny, nz, nA, dR, nB, nC, nD, nE int32
	var nF, nG, bL, dS, dT, uB, uC, dU, nH, nI, nJ, nK, nL, nM, bM, ao int32
	var nN, dV, nO, nP, nQ, nR, cv, nS, nT, cw, cx, aY, aZ, f2, f3, dW int32
	var f4, nU, H, I, a0, ap, uD, uE, nV, uF, f5, nW, f6, nX, f7, nY int32
	var dX, f8, nZ, uG, uH, uI, n0, n1, f9, n2, n3, n4, t, n5, n6, uJ int32
	var uK, n7, n8, ga, n9, uL, oa, gb, ob, oc, cy, uM, uN, uO, uP, gc int32
	var od, oe, of, uQ, uR, uS, gd, og, ge, oh, oi, oj, uT, D, dY, ok int32
	var ol, om, gf, uU, gg, dZ, on, oo, op, oq, gh, uV, or, os, uW, uX int32
	var uY, ot, uZ, u0, ou, ov, cz, ow, ox, gi, oy, oz, oA, u1, u2, bN int32
	var bO, oB, oC, gj, gk, oD, oE, aq, d0, d1, d2, cA, oF, oG, gl, oH int32
	var oI, oJ, oK, oL, d3, u3, gm, a1, u4, oM, gn, oN, gp, oO, u5, bP int32
	var W, X, oP, u6, u7, bQ, bR, oQ, oR, gq, gr, oS, oT, a2, d4, ar int32
	var d5, cB, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, u8, gs, u9, cC, o9, pa, d6, pb, pc, gt, d7, pd, pe, pf, pg int32
	var va, d8, a3, as, vb, ph, vc, vd, ve, vf, vg, gu, pi, gv, pj, vh int32
	var pk, gw, pl, vi, vj, gx, pm, s, d9, pn, vk, gy, vl, cD, po, pp int32
	var vm, vn, vo, pq, a4, pr, ea, w, ps, pt, gz, vp, pu, pv, vq, vr int32
	var vs, vt, vu, vv, vw, vx, vy, vz, vA, eb, vB, gA, ec, pw, E, vC int32
	var ed, vD, vE, vF, px, at, py, vG, vH, pz, vI, vJ, pA, pB, pC, pD int32
	var pE, cE, pF, pG, pH, pI, vK, vL, cF, pJ, pK, pL, pM, pN, pO, pP int32
	var ee, vM, bS, vN, ef, pQ, pR, pS, pT, pU, pV, eg, pW, pX, pY, pZ int32
	var vO, vP, vQ, p0, gB, gC, p1, p2, a5, eh, a6, a7, cG, a8, p3, p4 int32
	var p5, p6, p7, p8, ei, p9, qa, qb, Y, vR, gD, vS, qc, qd, gE, qe int32
	var cH, qf, gF, qg, bT, bU, gG, qh, qi, qj, ej, qk, ql, qm, qn, qo int32
	var qp, bV, ek, el, vT, vU, em, qq, qr, qs, qt, qu, qv, bW, au, qw int32
	var en, qx, qy, qz, qA, cI, qB, qC, cJ, vV, vW, bX, bY, qD, qE, gH int32
	var gI, qF, qG, eo, a9, av, ep, vX, qH, qI, qJ, qK, qL, qM, qN, eq int32
	var qO, qP, aw, ax, er, es, qQ, f, g, h, i, j, et, qR, qS, qT int32
	var gJ, gK, gL, gM, ay, az, aA, aB, J, aC, eu, qU, qV, ev, qW, qX int32
	var ew, qY, qZ, ex, q0, q1, q2, q3, q4, gN, gO, gP, gQ, gR, cK, cL int32
	var cM, cN, cO, cP, q5, q6, ey, ez, ba, bb, bc, bd, q7, q8, q9, ra int32
	var rb, rc, rd, re int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r6, r9, se, s3, ta, tB, tE, tK, uy, uC, uP, uS, uY, vN, vU
	x = 0
	rf = m.G0
	b = rf - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	rg = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[0])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if gT == x {
		goto dh
	}
	ri = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l0, gS)
	a = m.M
	c = ri
di:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	gU = 0
	if c != 0 {
		goto dj
	}
	qT = 1080
dk:
	gJ = gU
	gK = qT
	gL = 0
bu:
	gM = 0
	ay = gJ
	az = gK
	aA = gL
	aB = gM
	J = gM
	aC = gM
b:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eu == 0 {
		goto v
	}
	qU = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qU {
		goto v
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qV
	if qV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
v:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ev == 0 {
		goto w
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qW {
		goto w
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = qX
	if qX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
w:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ew == 0 {
		goto x
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qY {
		goto x
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = qZ
	if qZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ex == 0 {
		goto y
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < q0 {
		goto y
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = q1
	if q1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < q2 {
		goto z
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = q3
	if q3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	q4 = m.G1
	Fn886(m, q4+14730, az, q4+2447)
	a = m.M
	gN = 0
	gO = ay
	gP = aA
	gQ = aB
	gR = aC
dl:
	if c == 0 {
		ey = gN
		ez = b
		ba = gO
		bb = gP
		bc = gQ
		bd = gR
		goto A
	}
	cK = gN
	cL = b
	cM = gO
	cN = gP
	cO = gQ
	cP = gR
bv:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q5 {
		ey = cK
		ez = cL
		ba = cM
		bb = cN
		bc = cO
		bd = cP
		goto A
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q6
	if q6 != 0 {
		ey = cK
		ez = cL
		ba = cM
		bb = cN
		bc = cO
		bd = cP
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ey = cK
	ez = cL
	ba = cM
	bb = cN
	bc = cO
	bd = cP
A:
	if bb == 0 {
		goto B
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < q7 {
		goto B
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = q8
	if q8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < q9 {
		goto C
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ra
	if ra != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	if bc == 0 {
		goto D
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < rb {
		goto D
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rc
	if rc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	if bd == 0 {
		goto E
	}
	rd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rd {
		goto E
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = re
	if re != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	m.G0 = ez + 224
	return ey
dh:
	rj = m.Env.PyObject_GetAttr(m, l0, gS)
	a = m.M
	c = rj
	goto di
dj:
	rk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[1])))
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if gW == 0 {
		goto dm
	}
	rm = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l0, gV)
	a = m.M
	d = rm
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	if d != 0 {
		goto do
	}
	qT = 1081
	goto dk
dm:
	rn = m.Env.PyObject_GetAttr(m, l0, gV)
	a = m.M
	d = rn
	goto dn
do:
	ro = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[2])))
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if gY == 0 {
		goto dp
	}
	rq = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	F = rq
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = F
	if F != 0 {
		goto dr
	}
	gJ = gU
	gK = 1083
	gL = d
	goto bu
dp:
	rr = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	F = rr
	goto dq
dr:
	rs = m.G12
	if F == rs {
		goto bw
	}
	rt = m.G11
	if F == rt {
		goto bw
	}
	ru = m.G5
	if F != ru {
		goto ds
	}
bw:
	rv = m.G12
	g1 = base.B2i32(F == rv)
dt:
	g2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g2 {
		goto bx
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g3
	if g3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if g1 != 0 {
		goto du
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rw = m.G37
	if g4 == rw {
		goto dv
	}
	rx = m.G32
	if g4 != rx {
		goto dw
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l1
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		f3 = g5
		dW = g5
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
	g7 = 0
	f3 = g7
	dW = g7
by:
	f4 = b + 180
	nU = 0
	H = nU
	I = nU
	a0 = f3
dx:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dW != 0 {
		goto dy
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	uE = m.G37
	nV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uD != uE {
		goto dz
	}
	if nV <= a0 {
		goto j
	}
	uF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(uF+a0<<2)))
	nW = *(*int32)(unsafe.Add(a, uint32(f5)))
	if nW < 1073741824 {
		f7 = f5
		nY = nW
		goto bz
	}
	dX = f5
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dX
	t = dX
	n5 = a0 + 1
dA:
	n6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uJ = m.G32
	if n6 == uJ {
		goto dB
	}
	uK = m.G37
	if n6 != uK {
		goto dC
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if n7 != 2 {
		cy = n7
		goto bB
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < n9 {
		oa = n8
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = n9 + 1
	uL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	oa = uL
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ob {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ob + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gb
bC:
	oi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oi {
		goto bD
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oj
	if oj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cz = uT
dF:
	if H == 0 {
		goto F
	}
	ow = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ow {
		goto F
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ox
	if ox != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if I == 0 {
		goto G
	}
	oy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < oy {
		goto G
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = oz
	if oz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oA {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oA + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u2 = m.G22
	if u1 == u2 {
		goto dH
	}
	aq = 0
	d0 = f4
	d1 = c
	d2 = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	cA = Fn895(m, d1, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cA
	if aq == 0 {
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oF {
		goto I
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oG
	if oG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	oH = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oH {
		goto bE
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = oI
	if oI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bE:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oJ
	if cA != 0 {
		goto dI
	}
	aw = 1085
	ax = oJ
c:
	f = cz
	g = aw
	h = gi
	i = ax
	j = 0
a:
	et = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if et == 0 {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	qR = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qR {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qS
	if qS != 0 {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	ay = f
	az = g
	aA = d
	aB = h
	J = i
	aC = j
	goto b
d:
	f2 = 0
	f = f2
	g = aY
	h = f2
	i = aZ
	j = f2
	goto a
ds:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto dt
	}
	aY = 1083
	aZ = gZ
	goto d
du:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g9
	ha = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[3])))
	eB = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[4])))
	rA = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, rz, eB, rA)
	a = m.M
	if bZ == g9 {
		goto dJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	Z = bZ
dL:
	rE = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[5])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if hf == 0 {
		goto dM
	}
	rG = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	aD = rG
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aD
	eD = 1094
	if aD == 0 {
		goto bF
	}
	rI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rJ = m.G22
	if rI == rJ {
		goto dO
	}
	b0 = Z
	hk = 0
	hl = b + 180
	hm = -2147483646
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hk
	K = Fn895(m, b0, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K
	cS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cS == 0 {
		goto J
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hn {
		goto J
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ho
	if ho != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hp {
		goto bG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hq
	if hq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hr {
		goto bH
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hs
	if hs != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bH:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	if K == b1 {
		aY = eD
		aZ = b1
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rK = m.G37
	if ht == rK {
		goto dQ
	}
	rL = m.G32
	if ht != rL {
		goto dR
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = K
	hu = 0
	hv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hv {
		cV = hu
		b2 = hu
		goto K
	}
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = hw
	hx = 0
	eF = hw
	cT = hx
	cU = hx
dS:
	if 1073741823 < eF {
		cV = cT
		b2 = cU
		goto K
	}
	hz = eF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hz
	if hz != 0 {
		cV = cT
		b2 = cU
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cV = cT
	b2 = cU
K:
	aE = b + 180
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cW
	k = cW
	l = cW
	O = cV
	P = cW
L:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b2 != 0 {
		goto dT
	}
	rO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	rP = m.G37
	hA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rO != rP {
		goto dU
	}
	if hA <= O {
		goto k
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(rQ+O<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(eG)))
	if hB < 1073741824 {
		hD = hB
		eI = eG
		goto bI
	}
	cX = eG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cX
	cY = O + 1
	e = cX
dV:
	if P == 0 {
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hL {
		goto M
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hM
	if hM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eK
	rU = m.Env.PyObject_Size(m, e)
	a = m.M
	switch rU + 1 {
	case 0:
		f = k
		g = 1095
		h = l
		i = eK
		j = e
		goto a
	default:
	case 2:
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hN {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hN + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	hO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[3])))
	eL = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6])))
	rW = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rV, eL, rW)
	a = m.M
	if b3 == 0 {
		goto dY
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hP + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b3
	cj = b3
d0:
	td = *(*int32)(unsafe.Add(a, uint32(d)+4))
	te = m.G22
	if td == te {
		goto d1
	}
	dp = d
	ah = 0
	dq = -2147483647
	dr = aE
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	ck = Fn895(m, dp, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ck
	if ah == 0 {
		goto O
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kL {
		goto O
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kM
	if kM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kN {
		goto bK
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kO
	if kO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kP = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kP {
		goto bL
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kQ
	if kQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bx
	if ck != 0 {
		goto d2
	}
	f = k
	g = 1096
	h = l
	i = bx
	j = e
	goto a
dw:
	eA = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eA
	if eA == 0 {
		gJ = 0
		gK = 1084
		gL = d
		goto bu
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	if g8 != 0 {
		f3 = -1
		dW = g8
		goto by
	}
	aY = 1084
	aZ = 0
	goto d
bF:
	aY = 1094
	aZ = 0
	goto d
dJ:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto bM
	}
	rB = m.G17
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, hc, rC)
	a = m.M
	if rD != 0 {
		goto d3
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hd
	aY = 1094
	aZ = hd
	goto d
bM:
	eC = Fn899(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eC
	if eC == 0 {
		goto bF
	}
	Z = eC
	goto dL
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
dM:
	rH = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	aD = rH
	goto dN
dO:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hg {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hg + 1
d4:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
	hi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hi {
		goto bN
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hj
	if hj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	b0 = cR
	hk = cQ
	hl = b + 176
	hm = 3
	goto dP
dR:
	eE = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	if eE == 0 {
		aY = eD
		aZ = b1
		goto d
	}
	rM = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(rM)+112))
	if hy == 0 {
		aY = eD
		aZ = b1
		goto d
	}
	rN = *(*int32)(unsafe.Add(a, uint32(K)))
	eF = rN
	cT = -1
	cU = hy
	goto dS
f:
	f = N
	g = cw
	h = bB
	i = cx
	j = e
	goto a
g:
	nN = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	dV = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = bE
	if dV == 0 {
		goto P
	}
	nO = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nO {
		goto P
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nP
	if nP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
P:
	if T == 0 {
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nQ {
		goto Q
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nR
	if nR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cv = 0
	if U == cv {
		cw = ao
		cx = cv
		goto f
	}
	nS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nS {
		cw = ao
		cx = cv
		goto f
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nT
	if nT != 0 {
		cw = ao
		cx = cv
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cw = ao
	cx = cv
	goto f
l:
	ct = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aW == aX {
		goto R
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nl {
		goto R
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nm
	if nm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	if aU == 0 {
		goto S
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nn {
		goto S
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = no
	if no != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	if aV == 0 {
		goto T
	}
	np = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < np {
		goto T
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nq
	if nq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	nr = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	V = *(*int32)(unsafe.Add(a, uint32(nr)))
	uz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(nr))) = uz
	if V == 0 {
		goto d6
	}
	uA = m.G5
	if V != uA {
		goto d7
	}
d6:
	ns = 0
	if V == ns {
		goto U
	}
	nt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nt {
		goto U
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nu
	if nu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	nx = 0
	bJ = nx
	bK = nx
	f1 = ns
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bJ
	Fn887(m, ct, b+152, b+156, b+160)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ny {
		goto bO
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nz
	if nz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bO:
	nA = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	dR = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = f1
	if dR == 0 {
		goto V
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nB {
		goto V
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nC
	if nC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
V:
	if bK == 0 {
		goto W
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nD {
		goto W
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nE
	if nE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
W:
	if bJ == 0 {
		goto X
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nF {
		goto X
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nG
	if nG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dT == 0 {
		goto bP
	}
	uB = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	if uB == bL {
		goto bP
	}
	uC = m.Env.PyException_SetTraceback(m, dT, bL)
	a = m.M
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	*(*int32)(unsafe.Add(a, uint32(ct)+88)) = dT
	if dU == 0 {
		goto Y
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nH {
		goto Y
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nI
	if nI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
Y:
	if dS == 0 {
		goto Z
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nJ {
		goto Z
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nK
	if nK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
Z:
	if bL == 0 {
		goto aa
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nL {
		goto aa
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = nM
	if nM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aa:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	ao = dQ
	goto g
m:
	aU = 0
	dQ = dO
	aV = dP
	aW = r
	goto l
d9:
	dO = 1102
	dP = 0
	goto m
k:
	hF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hF {
		goto bQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hG
	if hG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	hH = m.G5
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < hI {
		hK = hH
		goto ea
	}
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hI + 1
	hK = hJ
ea:
	gN = hK
	gO = k
	gP = d
	gQ = l
	gR = P
	goto dl
dT:
	eJ = m.T0[b2].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eJ
	if eJ != 0 {
		cY = O
		e = eJ
		goto dV
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto k
	}
	rR = m.G27
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = Fn924(m, hE, rS)
	a = m.M
	if rT != 0 {
		goto eb
	}
	f = k
	g = 1094
	h = l
	i = 0
	j = P
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(eI))) = hD + 1
	cX = eI
	goto bJ
dU:
	if hA <= O {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa+O<<2+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hC {
		cX = eH
		goto bJ
	}
	hD = hC
	eI = eH
	goto bI
eb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bR:
	goto d9
ab:
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	k = fX
	l = fY
	O = cY
	P = e
	goto L
bS:
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
	fW = nh
	fX = nj
	fY = nk
	goto ab
dW:
	eN = 0
	q = Fn896(m, e, eN, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	if q != 0 {
		goto ec
	}
	ay = k
	az = 1106
	aA = d
	aB = l
	J = eN
	aC = e
	goto b
dY:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto bT
	}
	rX = m.G17
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, hQ, rY)
	a = m.M
	if rZ != 0 {
		goto ed
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hR
	f = k
	g = 1096
	h = l
	i = hR
	j = e
	goto a
bT:
	eM = Fn899(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	if eM != 0 {
		cj = eM
		goto d0
	}
	f = k
	g = 1096
	h = l
	i = eK
	j = e
	goto a
ed:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
ec:
	hS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r0 = m.G32
	if hS == r0 {
		goto ee
	}
	r1 = m.G37
	if hS != r1 {
		goto ef
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hT != 2 {
		b4 = hT
		goto bU
	}
	hU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hV {
		hW = hU
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hV + 1
	r2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hW = r2
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	eO = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < hX {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = hX + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eO
	b6 = cZ
bV:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if h4 <= 1073741823 {
		goto ei
	}
	b7 = b + 220
	G = b6
n:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = in
	if k == in {
		goto ac
	}
	io = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < io {
		goto ac
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ip
	if ip != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iq
	bf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if l == iq {
		goto ad
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ir {
		goto ad
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = is
	if is != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = it + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	sh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	si = m.G22
	if sh == si {
		goto ek
	}
	aF = c
	c1 = aE
	ab = 0
	c2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	b8 = Fn895(m, aF, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b8
	if ab == 0 {
		goto af
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iy {
		goto af
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz
	if iz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iA {
		goto bW
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iB
	if iB != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bW:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iC
	if b8 != 0 {
		goto el
	}
	aL = 1107
	aM = iC
e:
	f = G
	g = aL
	h = bf
	i = aM
	j = e
	goto a
bX:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	b7 = il
	G = im
	goto n
ei:
	ii = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ii
	ij = b + 220
	if ii != 0 {
		b7 = ij
		G = b6
		goto n
	}
	ik = q
	il = ij
	im = b6
	goto bX
ef:
	y = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	c0 = 1106
	if y != 0 {
		goto em
	}
	f = k
	g = c0
	h = l
	i = 0
	j = e
	goto a
en:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	h2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h2 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h2 + 1
eo:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eQ
	h3 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < h3 {
		b6 = b5
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = h3 + 1
	b6 = b5
	goto bV
bU:
	if b4 < 3 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	r3 = m.G1
	r4 = m.G26
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_Format(m, r5, r3+104471, b+96)
	a = m.M
	f = k
	g = 1106
	h = l
	i = 0
	j = e
	goto a
ee:
	hY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hY == 2 {
		goto en
	}
	b4 = hY
	goto bU
ep:
	eP = 0
	hZ = 1106
	if b4 < eP {
		f = k
		g = hZ
		h = l
		i = eP
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	h0 = m.G1
	if b4 == 1 {
		goto eq
	}
	h1 = 21106
er:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h0 + h1
	r7 = m.G26
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_Format(m, r8, h0+41674, b+112)
	a = m.M
	f = k
	g = hZ
	h = l
	i = eP
	j = e
	goto a
eq:
	h1 = 104795
	goto er
em:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h5 {
		goto bY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h6
	if h6 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bY:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eR
	sa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(sa)+112))
	be = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = be
	if be == eR {
		h8 = eR
		goto es
	}
	h7 = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h7
	if h7 != 0 {
		goto et
	}
	h8 = 1
es:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto bZ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bZ:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eT
	sb = Fn1027(m)
	a = m.M
	if sb != 0 {
		f = k
		g = c0
		h = l
		i = eT
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h8
	ib = m.G1
	if be != 0 {
		goto eu
	}
	ic = 21106
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ib + ic
	sc = m.G26
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = m.Env.PyErr_Format(m, sd, ib+41674, b+128)
	a = m.M
	f = k
	g = c0
	h = l
	i = eT
	j = e
	goto a
et:
	id = 0
	sf = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	sg = Fn1032(m, sf, 2)
	a = m.M
	if sg < id {
		f = k
		g = c0
		h = l
		i = id
		j = e
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(y)))
	if ie <= 1073741823 {
		goto ew
	}
	b7 = b + 208
	G = be
	goto n
eu:
	ic = 104795
	goto ev
ew:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ig
	ih = b + 208
	if ig == 0 {
		ik = y
		il = ih
		im = be
		goto bX
	}
	b7 = ih
	G = be
	goto n
ek:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iu + 1
ex:
	iv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iv {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iv + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	eU = 2
	eV = b + 176
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		aF = bh
		c1 = eV
		ab = bg
		c2 = eU
		goto ae
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ix
	if ix != 0 {
		aF = bh
		c1 = eV
		ab = bg
		c2 = eU
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = bh
	c1 = eV
	ab = bg
	c2 = eU
	goto ae
b0:
	tb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tc = m.G22
	if tb == tc {
		goto ez
	}
	dn = -2147483647
	aN = d
	ag = 0
	do = aE
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ag
	ci = Fn895(m, aN, do, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	if ag == 0 {
		goto ah
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kx {
		goto ah
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ky
	if ky != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kz {
		goto b1
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kA
	if kA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kB {
		goto b2
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kC
	if kC != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b2:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kD
	if ci != 0 {
		goto eA
	}
	ay = G
	az = 1113
	aA = d
	aB = bf
	J = kD
	aC = e
	goto b
el:
	iD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iD {
		goto b3
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iE
	if iE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	eW = sj
eB:
	aG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if aG == 0 {
		goto eC
	}
	sk = m.G5
	if aG != sk {
		goto eD
	}
eC:
	iF = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if iF != 0 {
		eW = iF
		goto eB
	}
	eX = 0
	bi = eX
	Q = eX
	R = eX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iI {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iI + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	sm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sn = m.G22
	if sm == sn {
		goto eG
	}
	aH = c
	c4 = -2147483647
	ac = 0
	c5 = aE
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	b9 = Fn895(m, aH, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b9
	if ac == 0 {
		goto aj
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iN {
		goto aj
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iO
	if iO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iP {
		goto b4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iQ
	if iQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b4:
	if b9 == 0 {
		goto eH
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iR {
		goto b5
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iS
	if iS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
b5:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iT
	if Q == iT {
		goto ak
	}
	iU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iU {
		goto ak
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iV
	if iV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if bi == 0 {
		goto al
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iW {
		goto al
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iX
	if iX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	if R == 0 {
		goto am
	}
	iY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iY {
		goto am
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iZ
	if iZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i0 + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	i1 = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[3])))
	e1 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[7])))
	sp = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, so, e1, sp)
	a = m.M
	if ca == 0 {
		goto eJ
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < i2 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = i2 + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ca
	ch = ca
	goto b0
eD:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = iG + 1
eL:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iH {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iH + 1
eM:
	sl = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	bi = aG
	Q = eY
	R = sl
	goto eE
eG:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iJ {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iJ + 1
eN:
	iK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iK {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iK + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	eZ = 2
	e0 = b + 176
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iL {
		aH = bk
		c4 = eZ
		ac = bj
		c5 = e0
		goto ai
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iM
	if iM != 0 {
		aH = bk
		c4 = eZ
		ac = bj
		c5 = e0
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aH = bk
	c4 = eZ
	ac = bj
	c5 = e0
	goto ai
h:
	km = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(km))) = bi
	if dm == 0 {
		goto an
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kn {
		goto an
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ko
	if ko != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	kp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kp {
		goto ao
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kq
	if kq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	cg = 0
	if R == cg {
		aL = af
		aM = cg
		goto e
	}
	kr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kr {
		aL = af
		aM = cg
		goto e
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ks
	if ks != 0 {
		aL = af
		aM = cg
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aL = af
	aM = cg
	goto e
ap:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if bm == aK {
		goto aq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jT {
		goto aq
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU
	if jU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if bo == 0 {
		goto ar
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jV {
		goto ar
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jW
	if jW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ar:
	if bn == 0 {
		goto as
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jX {
		goto as
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jY
	if jY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dh == 0 {
		goto at
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jZ {
		goto at
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = j0
	if j0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
at:
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	S = *(*int32)(unsafe.Add(a, uint32(j1)))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(j1))) = s7
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	if S == fg {
		goto eP
	}
	s8 = m.G5
	if S != s8 {
		goto eQ
	}
eP:
	if S == 0 {
		goto au
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j2 {
		goto au
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j3
	if j3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	j6 = 0
	bp = j6
	fj = fg
	bq = j6
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	Fn887(m, ce, b+172, b+168, b+164)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j7 {
		goto b6
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j8
	if j8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b6:
	j9 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	di = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = fj
	if di == 0 {
		goto av
	}
	ka = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ka {
		goto av
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kb
	if kb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
av:
	if bq == 0 {
		goto aw
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kc {
		goto aw
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kd
	if kd != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aw:
	if bp == 0 {
		goto ax
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ke {
		goto ax
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kf
	if kf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ax:
	br = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dk == 0 {
		goto b7
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if s9 == br {
		goto b7
	}
	ta = m.Env.PyException_SetTraceback(m, dk, br)
	a = m.M
b7:
	dl = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = dk
	if dl == 0 {
		goto ay
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kg {
		goto ay
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kh
	if kh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ay:
	if dj == 0 {
		goto az
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ki {
		goto az
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kj
	if kj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
az:
	if br == 0 {
		goto aA
	}
	kk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kk {
		goto aA
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kl
	if kl != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aA:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	af = ff
	goto h
aB:
	bm = 0
	ff = fc
	bn = fd
	bo = fe
	goto ap
b8:
	fc = 1111
	fd = 0
	fe = p
	goto aB
aC:
	fc = da
	fd = fb
	fe = p
	goto aB
eJ:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto b9
	}
	s4 = m.G17
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = m.Env.PyErr_GivenExceptionMatches(m, jR, s5)
	a = m.M
	if s6 != 0 {
		goto eS
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jS
	aL = 1113
	aM = jS
	goto e
eH:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c6 == e2 {
		goto aD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < i3 {
		goto aD
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = i4
	if i4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aD:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i5
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c7 == i5 {
		goto aE
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < i6 {
		goto aE
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = i7
	if i7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aE:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	sq = m.G53
	c8 = 1109
	if i9 == i8 {
		af = c8
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(sq)))
	if aI == ad {
		goto aF
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(sr)+84))
	if ja&67108864 == 0 {
		goto eT
	}
	ss = Fn900(m, aI, ad)
	a = m.M
	e6 = ss
ca:
	if e6 == 0 {
		af = c8
		goto h
	}
aF:
	jf = m.G1
	Fn886(m, jf+14730, 1109, jf+2447)
	a = m.M
	Fn887(m, c3, b+220, b+212, b+204)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 1
	if c9 == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 2
cb:
	jg = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[3])))
	e7 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[8])))
	sB = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, sA, e7, sB)
	a = m.M
	if cb == 0 {
		goto eU
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jh {
		aJ = cb
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jh + 1
	aJ = cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jk
	da = 1111
	u = Fn895(m, aJ, b+180, -2147483647)
	a = m.M
	if u == jk {
		fb = aJ
		goto aC
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jl {
		goto cd
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jm
	if jm != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cd:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sF = m.G25
	if e8 != sF {
		goto eV
	}
	jn = *(*int32)(unsafe.Add(a, uint32(u)))
	if jn <= 1073741823 {
		goto eW
	}
	z = u
aG:
	sS = m.G1
	dd = m.Env.PyObject_Repr(m, G)
	a = m.M
	if dd == 0 {
		fb = z
		goto aC
	}
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[9])))
	sU = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	sV = m.G25
	if sU == sV {
		ae = dd
		goto eX
	}
	jq = Fn1021(m, dd, sT)
	a = m.M
	if jq == 0 {
		fb = z
		goto aC
	}
	ae = jq
eX:
	jr = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	js = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	sY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ju = 25
	jv = 31
	jw = 2
	jx = 7
	cc = Fn1025(m, b+176, 4, sY+sZ+23, jt<<(uint(ju)%32)>>(uint(jv)%32)+int32(uint32(jt)>>(uint(jw)%32))&jx|(js<<(uint(ju)%32)>>(uint(jv)%32)+int32(uint32(js)>>(uint(jw)%32))&jx))
	a = m.M
	if cc != 0 {
		goto eY
	}
	bm = ae
	ff = da
	bn = z
	bo = p
	goto ap
eT:
	st = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	su = *(*int32)(unsafe.Add(a, uint32(st)+84))
	if -1 < su {
		goto o
	}
	if -1 < ja {
		goto o
	}
	sv = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if sv&1073741824 == 0 {
		goto o
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if sw&64 == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if e3 == 0 {
		goto eZ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if jb < 1 {
		af = c8
		goto h
	}
	e4 = e3 + 16
	jc = jb
e0:
	sx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if sx == ad {
		goto aF
	}
	jd = jc + -1
	if jd == 0 {
		af = c8
		goto h
	}
	e4 = e4 + 4
	jc = jd
	goto e0
o:
	sz = m.Env.PyErr_GivenExceptionMatches(m, aI, ad)
	a = m.M
	e6 = sz
	goto ca
eZ:
	e5 = aI
e1:
	if e5 == 0 {
		goto e2
	}
	je = *(*int32)(unsafe.Add(a, uint32(e5)+128))
	if je != ad {
		e5 = je
		goto e1
	}
	goto aF
e2:
	sy = m.G19
	e6 = base.B2i32(ad == sy)
	goto ca
eU:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto e3
	}
	sC = m.G17
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, ji, sD)
	a = m.M
	if sE == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e3:
	jj = Fn899(m, e7)
	a = m.M
	if jj == 0 {
		goto b8
	}
	aJ = jj
	goto cc
ce:
	if 1073741823 < e9 {
		z = dc
		goto aG
	}
	jp = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		z = dc
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = dc
	goto aG
eV:
	sG = m.G24
	if e8 != sG {
		goto e4
	}
	sH = m.G24
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+44))
	sJ = m.T0[sI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	db = sJ
cf:
	if db != 0 {
		goto e5
	}
	bm = u
	ff = da
	bn = 0
	bo = p
	goto ap
eW:
	jo = jn + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = jo
	dc = u
	e9 = jo
	goto ce
e4:
	sK = m.G23
	if e8 == sK {
		sL = m.G23
		sM = *(*int32)(unsafe.Add(a, uint32(sL)+44))
		sN = m.T0[sM].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		db = sN
		goto cf
	}
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[9])))
	sQ = m.Env.PyObject_Format(m, u, sP)
	a = m.M
	db = sQ
	goto cf
e5:
	sR = *(*int32)(unsafe.Add(a, uint32(u)))
	dc = db
	e9 = sR
	goto ce
eY:
	jy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jy {
		goto cg
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jz
	if jz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cg:
	jA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jA {
		goto ch
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jB
	if jB != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cd = m.Env.PyObject_VectorcallMethod(m, s1, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	jC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jC {
		goto ci
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jD
	if jD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ci:
	jE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jE {
		goto cj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jF
	if jF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cj:
	if cd != 0 {
		goto e6
	}
	jP = da
	jQ = 0
e7:
	fc = jP
	fd = jQ
	fe = 0
	goto aB
e6:
	jG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jG {
		goto ck
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jH
	if jH != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	jI = m.Env.PyThreadState_Get(m)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if s2 == bl {
		goto e8
	}
	s3 = m.Env.PyException_SetTraceback(m, p, bl)
	a = m.M
e8:
	df = *(*int32)(unsafe.Add(a, uint32(jI)+88))
	*(*int32)(unsafe.Add(a, uint32(jI)+88)) = p
	if df == 0 {
		goto aH
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jJ {
		goto aH
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jK
	if jK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aH:
	if de == 0 {
		goto aI
	}
	jL = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jL {
		goto aI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jM
	if jM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aI:
	if bl == 0 {
		goto aJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jN {
		goto aJ
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jO
	if jO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aJ:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dg
	jP = 1112
	jQ = dg
	goto e7
b9:
	fa = Fn899(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fa
	if fa != 0 {
		ch = fa
		goto b0
	}
	aL = 1113
	aM = 0
	goto e
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
eQ:
	fh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < j4 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = j4 + 1
e9:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cf != 0 {
		goto fa
	}
	fi = 0
cl:
	bp = fi
	fj = S
	bq = fh
	goto eR
fa:
	j5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j5 {
		fi = cf
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j5 + 1
	fi = cf
	goto cl
ez:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kt {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kt + 1
fb:
	ku = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ku {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ku + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bu
	fk = 2
	fl = b + 176
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		dn = fk
		aN = bu
		ag = bt
		do = fl
		goto ag
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kw
	if kw != 0 {
		dn = fk
		aN = bu
		ag = bt
		do = fl
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dn = fk
	aN = bu
	ag = bt
	do = fl
	goto ag
eA:
	kE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if !(kE <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+204))) = 0
		k = G
		l = bf
		O = cY
		P = e
		goto L
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kF
	kG = b + 204
	if kF != 0 {
		fW = kG
		fX = G
		fY = bf
		goto ab
	}
	nh = kG
	ni = ci
	nj = G
	nk = bf
	goto bS
d1:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kH {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kH + 1
fd:
	kI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kI {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = kI + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	fm = 2
	fn = b + 176
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kJ {
		dp = bw
		ah = bv
		dq = fm
		dr = fn
		goto N
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kK
	if kK != 0 {
		dp = bw
		ah = bv
		dq = fm
		dr = fn
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dp = bw
	ah = bv
	dq = fm
	dr = fn
	goto N
d2:
	kR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kR {
		goto cm
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kS
	if kS != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tf = m.G37
	if kT == tf {
		goto ff
	}
	tg = m.G32
	if kT != tg {
		goto fg
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	kU = 0
	kV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kV {
		fq = kU
		ds = kU
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kV + 1
	kW = 0
	fq = kW
	ds = kW
cn:
	n = k
	o = l
	L = fq
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ds != 0 {
		goto fh
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	tj = m.G37
	kY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ti != tj {
		goto fi
	}
	if kY <= L {
		goto q
	}
	tk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(tk+L<<2)))
	kZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	if kZ < 1073741824 {
		ft = fr
		k1 = kZ
		goto co
	}
	dt = fr
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dt
	A = dt
	co = L + 1
fj:
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tv = m.G32
	if lp == tv {
		goto fk
	}
	tw = m.G37
	if lp != tw {
		goto fl
	}
	lq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lq != 2 {
		cp = lq
		goto cq
	}
	lr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < ls {
		lt = lr
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = ls + 1
	tx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lt = tx
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lu {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lu + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fA
cr:
	lB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lB {
		goto cs
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lC
	if lC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	N = tF
aK:
	if n == 0 {
		goto aL
	}
	lO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lO {
		goto aL
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lP
	if lP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aL:
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lQ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if o == lQ {
		goto aM
	}
	lR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lR {
		goto aM
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lS
	if lS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lT {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lT + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	tN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tO = m.G22
	if tN == tO {
		goto fp
	}
	aP = c
	ak = 0
	dx = -2147483647
	dy = aE
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	tP = Fn895(m, aP, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tP
	if ak == 0 {
		goto aO
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lY {
		goto aO
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lZ
	if lZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l3 {
		goto ct
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l4
	if l4 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dz != 0 {
		goto fq
	}
	cw = 1098
	cx = 0
	goto f
fg:
	fp = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fp
	if fp == 0 {
		ay = k
		az = 1097
		aA = d
		aB = l
		J = 0
		aC = e
		goto b
	}
	th = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(th)+112))
	if kX != 0 {
		fq = -1
		ds = kX
		goto cn
	}
	f = k
	g = 1097
	h = l
	i = 0
	j = e
	goto a
fr:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dD == 0 {
		goto aP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mt {
		goto aP
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mu
	if mu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aP:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mv
	dE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dE == mv {
		goto aQ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aQ:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fO
	my = *(*int32)(unsafe.Add(a, uint32(dA)+88))
	tV = m.G53
	dF = 1100
	if my == fO {
		ao = dF
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(my)+4))
	am = *(*int32)(unsafe.Add(a, uint32(tV)))
	if aS == am {
		goto aR
	}
	tW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(tW)+84))
	if mz&67108864 == 0 {
		goto fs
	}
	tX = Fn900(m, aS, am)
	a = m.M
	fS = tX
cu:
	if fS == 0 {
		ao = dF
		goto g
	}
aR:
	mE = m.G1
	Fn886(m, mE+14730, 1100, mE+2447)
	a = m.M
	Fn887(m, dA, b+212, b+204, b+208)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dG {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dG + 1
	if dG == 1073741823 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dG + 2
cv:
	mF = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[3])))
	fT = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[8])))
	t6 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, t5, fT, t6)
	a = m.M
	if cr == 0 {
		goto ft
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mG {
		aT = cr
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = mG + 1
	aT = cr
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mJ
	bH = 1102
	v = Fn895(m, aT, b+180, -2147483647)
	a = m.M
	if v == mJ {
		dO = bH
		dP = aT
		goto m
	}
	mK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mK {
		goto cx
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mL
	if mL != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cx:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ua = m.G25
	if fU != ua {
		goto fu
	}
	mM = *(*int32)(unsafe.Add(a, uint32(v)))
	if mM <= 1073741823 {
		goto fv
	}
	C = v
aS:
	un = m.G1
	dJ = m.Env.PyObject_Repr(m, N)
	a = m.M
	if dJ == 0 {
		dO = bH
		dP = C
		goto m
	}
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[9])))
	up = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	uq = m.G25
	if up == uq {
		an = dJ
		goto fw
	}
	mP = Fn1021(m, dJ, uo)
	a = m.M
	if mP == 0 {
		dO = bH
		dP = C
		goto m
	}
	an = mP
fw:
	mQ = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = us
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	mR = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ut = *(*int32)(unsafe.Add(a, uint32(C)+8))
	uu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	mS = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mT = 25
	mU = 31
	mV = 2
	mW = 7
	cs = Fn1025(m, b+176, 4, ut+uu+23, mS<<(uint(mT)%32)>>(uint(mU)%32)+int32(uint32(mS)>>(uint(mV)%32))&mW|(mR<<(uint(mT)%32)>>(uint(mU)%32)+int32(uint32(mR)>>(uint(mV)%32))&mW))
	a = m.M
	if cs != 0 {
		goto fx
	}
	aU = an
	dQ = bH
	aV = C
	aW = r
	goto l
q:
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k3 {
		goto cy
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k4
	if k4 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cy:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k6 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	k7 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[3])))
	fv = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[13])))
	tp = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, to, fv, tp)
	a = m.M
	if cl == 0 {
		goto fz
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k8 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k8 + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cl
	cm = cl
fB:
	tt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tu = m.G22
	if tt == tu {
		goto fC
	}
	du = -2147483647
	aO = d
	aj = 0
	dv = aE
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	cn = Fn895(m, aO, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cn
	if aj == 0 {
		goto aU
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lf {
		goto aU
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lg
	if lg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lh {
		goto cz
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = li
	if li != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lj {
		goto cA
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lk
	if lk != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cA:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ll
	if cn != 0 {
		goto fD
	}
	f = n
	g = 1104
	h = o
	i = ll
	j = e
	goto a
fh:
	fu = m.T0[ds].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fu
	if fu != 0 {
		A = fu
		co = L
		goto fj
	}
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto q
	}
	tl = m.G27
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = Fn924(m, k2, tm)
	a = m.M
	if tn != 0 {
		goto fE
	}
	f = n
	g = 1097
	h = o
	i = bx
	j = e
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(ft))) = k1 + 1
	dt = ft
	goto cp
fi:
	if kY <= L {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ai+L<<2+16)))
	k0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < k0 {
		dt = fs
		goto cp
	}
	ft = fs
	k1 = k0
	goto co
fE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
fz:
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 == 0 {
		goto cB
	}
	tq = m.G17
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_GivenExceptionMatches(m, k9, tr)
	a = m.M
	if ts != 0 {
		goto fF
	}
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = la
	f = n
	g = 1104
	h = o
	i = la
	j = e
	goto a
cB:
	fw = Fn899(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fw
	if fw != 0 {
		cm = fw
		goto fB
	}
	f = n
	g = 1104
	h = o
	i = bx
	j = e
	goto a
fF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cB
fC:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lb {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lb + 1
fG:
	lc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lc {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lc + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	fx = 2
	fy = b + 176
	ld = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ld {
		du = fx
		aO = bz
		aj = by
		dv = fy
		goto aT
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = le
	if le != 0 {
		du = fx
		aO = bz
		aj = by
		dv = fy
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	du = fx
	aO = bz
	aj = by
	dv = fy
	goto aT
fD:
	lm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(lm <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+220))) = 0
		k = n
		l = o
		O = cY
		P = e
		goto L
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ln
	lo = b + 220
	if ln == 0 {
		nh = lo
		ni = cn
		nj = n
		nk = o
		goto bS
	}
	fW = lo
	fX = n
	fY = o
	goto ab
fl:
	dw = 1097
	B = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if B == 0 {
		f = n
		g = dw
		h = o
		i = bx
		j = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lD = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lD {
		goto cC
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = lE
	if lE != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cC:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fF
	tG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(tG)+112))
	bA = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	if bA == fF {
		lG = fF
		goto fI
	}
	lF = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lF
	if lF != 0 {
		goto fJ
	}
	lG = 1
fI:
	lH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lH {
		goto cD
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lI
	if lI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cD:
	lJ = 0
	tH = Fn1027(m)
	a = m.M
	if tH != 0 {
		f = n
		g = dw
		h = o
		i = lJ
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lG
	lK = m.G1
	if bA != 0 {
		goto fK
	}
	lL = 21106
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lK + lL
	tI = m.G26
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, lK+41674, b+80)
	a = m.M
	f = n
	g = dw
	h = o
	i = lJ
	j = e
	goto a
fM:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fC
	lz = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lz {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lz + 1
fN:
	fD = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	lA = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lA + 1
	goto cr
cq:
	if cp < 3 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ty = m.G1
	tz = m.G26
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_Format(m, tA, ty+104471, b+48)
	a = m.M
	f = n
	g = 1097
	h = o
	i = bx
	j = e
	goto a
fk:
	lv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lv == 2 {
		goto fM
	}
	cp = lv
	goto cq
fO:
	fB = 0
	lw = 1097
	if cp < fB {
		f = n
		g = lw
		h = o
		i = fB
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	lx = m.G1
	if cp == 1 {
		goto fP
	}
	ly = 21106
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lx + ly
	tC = m.G26
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_Format(m, tD, lx+41674, b+64)
	a = m.M
	f = n
	g = lw
	h = o
	i = fB
	j = e
	goto a
fP:
	ly = 104795
	goto fQ
fJ:
	tL = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	tM = Fn1032(m, tL, 2)
	a = m.M
	if 0 <= tM {
		goto fR
	}
	f = n
	g = dw
	h = o
	i = B
	j = e
	goto a
fK:
	lL = 104795
	goto fL
fR:
	lM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lM {
		N = bA
		goto aK
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lN
	if lN != 0 {
		N = bA
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = bA
	goto aK
fp:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lU + 1
fS:
	lV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lV {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lV + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bD
	fH = 2
	fI = b + 176
	lW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lW {
		aP = bD
		ak = bC
		dx = fH
		dy = fI
		goto aN
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lX
	if lX != 0 {
		aP = bD
		ak = bC
		dx = fH
		dy = fI
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aP = bD
	ak = bC
	dx = fH
	dy = fI
	goto aN
fq:
	l5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < l5 {
		goto cE
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = l6
	if l6 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	fJ = tQ
fU:
	aQ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if aQ == 0 {
		goto fV
	}
	tR = m.G5
	if aQ != tR {
		goto fW
	}
fV:
	l7 = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if l7 != 0 {
		fJ = l7
		goto fU
	}
	fK = 0
	bE = fK
	T = fK
	U = fK
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	ma = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ma {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ma + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	tT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tU = m.G22
	if tT == tU {
		goto fZ
	}
	aR = c
	al = 0
	dB = aE
	dC = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	cq = Fn895(m, aR, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	if al == 0 {
		goto aW
	}
	mf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mf {
		goto aW
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mg
	if mg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mh {
		goto cF
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mi
	if mi != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cF:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mj
	if cq == mj {
		goto fr
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mk {
		goto cG
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ml
	if ml != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cG:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mm
	if T == mm {
		goto aX
	}
	mn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mn {
		goto aX
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mo
	if mo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	if bE == 0 {
		goto aY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mp {
		goto aY
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mq
	if mq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aY:
	if U == 0 {
		n = N
		o = bB
		L = co
		goto p
	}
	mr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mr {
		n = N
		o = bB
		L = co
		goto p
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ms
	if ms != 0 {
		n = N
		o = bB
		L = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = N
	o = bB
	L = co
	goto p
fW:
	l8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l8 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l8 + 1
f0:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < l9 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = l9 + 1
f1:
	tS = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	bE = aQ
	T = fL
	U = tS
	goto fX
fZ:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mb {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = mb + 1
f2:
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mc + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	fM = 2
	fN = b + 176
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < md {
		aR = bG
		al = bF
		dB = fN
		dC = fM
		goto aV
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = me
	if me != 0 {
		aR = bG
		al = bF
		dB = fN
		dC = fM
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aR = bG
	al = bF
	dB = fN
	dC = fM
	goto aV
fs:
	tY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+84))
	if -1 < tZ {
		goto r
	}
	if -1 < mz {
		goto r
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if t0&1073741824 == 0 {
		goto r
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if t1&64 == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if fP == 0 {
		goto f4
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	if mA < 1 {
		ao = dF
		goto g
	}
	fQ = fP + 16
	mB = mA
f5:
	t2 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if t2 == am {
		goto aR
	}
	mC = mB + -1
	if mC == 0 {
		ao = dF
		goto g
	}
	fQ = fQ + 4
	mB = mC
	goto f5
r:
	t4 = m.Env.PyErr_GivenExceptionMatches(m, aS, am)
	a = m.M
	fS = t4
	goto cu
f4:
	fR = aS
f6:
	if fR == 0 {
		goto f7
	}
	mD = *(*int32)(unsafe.Add(a, uint32(fR)+128))
	if mD != am {
		fR = mD
		goto f6
	}
	goto aR
f7:
	t3 = m.G19
	fS = base.B2i32(am == t3)
	goto cu
ft:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto f8
	}
	t7 = m.G17
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, mH, t8)
	a = m.M
	if t9 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f8:
	mI = Fn899(m, fT)
	a = m.M
	if mI == 0 {
		goto bR
	}
	aT = mI
	goto cw
cH:
	if 1073741823 < fV {
		C = dI
		goto aS
	}
	mO = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mO
	if mO != 0 {
		C = dI
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = dI
	goto aS
fu:
	ub = m.G24
	if fU != ub {
		goto f9
	}
	uc = m.G24
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+44))
	ue = m.T0[ud].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	dH = ue
cI:
	if dH != 0 {
		goto ga
	}
	aU = v
	dQ = bH
	aV = 0
	aW = r
	goto l
fv:
	mN = mM + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = mN
	dI = v
	fV = mN
	goto cH
f9:
	uf = m.G23
	if fU == uf {
		ug = m.G23
		uh = *(*int32)(unsafe.Add(a, uint32(ug)+44))
		ui = m.T0[uh].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		dH = ui
		goto cI
	}
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[9])))
	ul = m.Env.PyObject_Format(m, v, uk)
	a = m.M
	dH = ul
	goto cI
ga:
	um = *(*int32)(unsafe.Add(a, uint32(v)))
	dI = dH
	fV = um
	goto cH
fx:
	mX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mX {
		goto cJ
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mY
	if mY != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mZ {
		goto cK
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = m0
	if m0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	dK = m.Env.PyObject_VectorcallMethod(m, uw, b+144, int32(-2147483646), int32(0))
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m1 {
		goto cL
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = m2
	if m2 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cL:
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto cM
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cM:
	if dK != 0 {
		goto gb
	}
	ne = bH
	nf = 0
gc:
	ng = 0
	aU = ng
	dQ = ne
	aV = nf
	aW = ng
	goto l
gb:
	m5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < m5 {
		goto cN
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = m6
	if m6 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cN:
	m7 = m.Env.PyThreadState_Get(m)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ux = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ux == bI {
		goto gd
	}
	uy = m.Env.PyException_SetTraceback(m, r, bI)
	a = m.M
gd:
	dM = *(*int32)(unsafe.Add(a, uint32(m7)+88))
	*(*int32)(unsafe.Add(a, uint32(m7)+88)) = r
	if dM == 0 {
		goto aZ
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < m8 {
		goto aZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = m9
	if m9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aZ:
	if dL == 0 {
		goto a0
	}
	na = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < na {
		goto a0
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nb
	if nb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
a0:
	if bI == 0 {
		goto a1
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nc {
		goto a1
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = nd
	if nd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a1:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dN
	ne = 1103
	nf = dN
	goto gc
d7:
	fZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nv {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nv + 1
ge:
	cu = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cu != 0 {
		goto gf
	}
	f0 = 0
cO:
	bJ = f0
	bK = fZ
	f1 = V
	goto d8
gf:
	nw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nw {
		f0 = cu
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nw + 1
	f0 = cu
	goto cO
cP:
	qQ = 0
	f = H
	g = 1084
	h = I
	i = qQ
	j = qQ
	goto a
s:
	f = H
	g = er
	h = I
	i = es
	j = 0
	goto a
j:
	n0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cQ:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f9
	n2 = m.G5
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < n3 {
		cK = n2
		cL = b
		cM = H
		cN = d
		cO = I
		cP = f9
		goto bv
	}
	n4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n4))) = n3 + 1
	cK = n4
	cL = b
	cM = H
	cN = d
	cO = I
	cP = f9
	goto bv
dy:
	f8 = m.T0[dW].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f8
	if f8 != 0 {
		t = f8
		n5 = a0
		goto dA
	}
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ == 0 {
		goto j
	}
	uG = m.G27
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = Fn924(m, nZ, uH)
	a = m.M
	if uI == 0 {
		goto cP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	*(*int32)(unsafe.Add(a, uint32(f7))) = nY + 1
	dX = f7
	goto bA
dz:
	if nV <= a0 {
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ap+a0<<2+16)))
	nX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nX {
		dX = f6
		goto bA
	}
	f7 = f6
	nY = nX
	goto bz
dC:
	D = m.Env.PyObject_GetIter(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	dY = 1084
	if D != 0 {
		goto gg
	}
	ok = 0
	f = H
	g = dY
	h = I
	i = ok
	j = ok
	goto a
gh:
	gd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gd
	og = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < og {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = og + 1
gi:
	ge = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ge
	oh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = oh + 1
	goto bC
bB:
	if cy < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uM = m.G1
	uN = m.G26
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+104471, b)
	a = m.M
	goto cP
dB:
	oc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if oc == 2 {
		goto gh
	}
	cy = oc
	goto bB
gj:
	gc = 0
	od = 1084
	if cy < gc {
		er = od
		es = gc
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	oe = m.G1
	if cy == 1 {
		goto gk
	}
	of = 21106
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oe + of
	uQ = m.G26
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = m.Env.PyErr_Format(m, uR, oe+41674, b+16)
	a = m.M
	er = od
	es = gc
	goto s
gk:
	of = 104795
	goto gl
gg:
	ol = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ol {
		goto cR
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = om
	if om != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cR:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gf
	uU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(uU)+112))
	dZ = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	if dZ == gf {
		oo = gf
		goto gm
	}
	on = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = on
	if on != 0 {
		goto gn
	}
	oo = 1
gm:
	op = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < op {
		goto cS
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oq
	if oq != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cS:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	uV = Fn1027(m)
	a = m.M
	if uV != 0 {
		er = dY
		es = gh
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oo
	or = m.G1
	if dZ != 0 {
		goto gp
	}
	os = 21106
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = or + os
	uW = m.G26
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, or+41674, b+32)
	a = m.M
	f = H
	g = dY
	h = I
	i = gh
	j = 0
	goto a
gn:
	ot = 0
	uZ = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	u0 = Fn1032(m, uZ, 2)
	a = m.M
	if u0 < ot {
		er = dY
		es = ot
		goto s
	}
	ou = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ou {
		goto cT
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ov
	if ov != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cz = dZ
	goto dF
gp:
	os = 104795
	goto gq
dH:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oB {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = oB + 1
gr:
	oC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < oC {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = oC + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	gj = 2
	gk = b + 176
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oD {
		aq = bN
		d0 = gk
		d1 = bO
		d2 = gj
		goto H
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oE
	if oE != 0 {
		aq = bN
		d0 = gk
		d1 = bO
		d2 = gj
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bN
	d0 = gk
	d1 = bO
	d2 = gj
	goto H
dI:
	oK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oK {
		goto cU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = oL
	if oL != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	d3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(d3)+92))
	gm = u3
gt:
	a1 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if a1 == 0 {
		goto gu
	}
	u4 = m.G5
	if a1 != u4 {
		goto gv
	}
gu:
	oM = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if oM != 0 {
		gm = oM
		goto gt
	}
	gn = 0
	bP = gn
	W = gn
	X = gn
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oP {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oP + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u7 = m.G22
	if u6 == u7 {
		goto gy
	}
	a2 = c
	d4 = -2147483647
	ar = 0
	d5 = f4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	cB = Fn895(m, a2, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cB
	if ar == 0 {
		goto a3
	}
	oU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oU {
		goto a3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oV
	if oV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	oW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oW {
		goto cV
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oX
	if oX != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cV:
	if cB == 0 {
		goto gz
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oY {
		goto cW
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oZ
	if oZ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o0
	if W == o0 {
		goto a4
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < o1 {
		goto a4
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = o2
	if o2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	if bP == 0 {
		goto a5
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < o3 {
		goto a5
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = o4
	if o4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	if X == 0 {
		goto a6
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < o5 {
		goto a6
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = o6
	if o6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o7 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o7 + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	o8 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[3])))
	gs = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[7])))
	u9 = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, u8, gs, u9)
	a = m.M
	if cC == 0 {
		goto gB
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < o9 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = o9 + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cC
	cJ = cC
gD:
	vV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vW = m.G22
	if vV == vW {
		goto gE
	}
	eo = -2147483647
	a9 = d
	av = 0
	ep = f4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = av
	vX = Fn895(m, a9, ep, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vX
	if av == 0 {
		goto a8
	}
	qH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qH {
		goto a8
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qI
	if qI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qJ {
		goto cX
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qK
	if qK != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	qL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qL {
		goto cY
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qM
	if qM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cY:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = qN
	eq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if eq != 0 {
		goto gF
	}
	aw = 1091
	ax = qN
	goto c
gv:
	oN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oN {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = oN + 1
gG:
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < oO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = oO + 1
gH:
	u5 = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	bP = a1
	W = gp
	X = u5
	goto gw
gy:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < oQ {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = oQ + 1
gI:
	oR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oR {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = oR + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bR
	gq = 2
	gr = b + 176
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oS {
		a2 = bR
		d4 = gq
		ar = bQ
		d5 = gr
		goto a2
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oT
	if oT != 0 {
		a2 = bR
		d4 = gq
		ar = bQ
		d5 = gr
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = bR
	d4 = gq
	ar = bQ
	d5 = gr
	goto a2
i:
	qw = *(*int32)(unsafe.Add(a, uint32(d3)+92))
	en = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = bP
	if en == 0 {
		goto a9
	}
	qx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qx {
		goto a9
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qy
	if qy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
a9:
	if W == 0 {
		goto ba
	}
	qz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qz {
		goto ba
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qA
	if qA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	cI = 0
	if X == cI {
		aw = au
		ax = cI
		goto c
	}
	qB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qB {
		aw = au
		ax = cI
		goto c
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qC
	if qC != 0 {
		aw = au
		ax = cI
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aw = au
	ax = cI
	goto c
t:
	cG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	if a7 == a8 {
		goto bb
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < p3 {
		goto bb
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = p4
	if p4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	if a6 == 0 {
		goto bc
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p5 {
		goto bc
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p6
	if p6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	if a5 == 0 {
		goto bd
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < p7 {
		goto bd
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = p8
	if p8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bd:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ei == 0 {
		goto be
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < p9 {
		goto be
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qa
	if qa != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
be:
	qb = *(*int32)(unsafe.Add(a, uint32(cG)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(qb)))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(qb))) = vR
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gD
	if Y == gD {
		goto gK
	}
	vS = m.G5
	if Y != vS {
		goto gL
	}
gK:
	if Y == 0 {
		goto bf
	}
	qc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qc {
		goto bf
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qd
	if qd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bf:
	qg = 0
	bT = qg
	bU = qg
	gG = gD
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn887(m, cG, b+172, b+168, b+164)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qh {
		goto cZ
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qi
	if qi != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cZ:
	qj = *(*int32)(unsafe.Add(a, uint32(cG)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = gG
	if ej == 0 {
		goto bg
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qk {
		goto bg
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ql
	if ql != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bg:
	if bU == 0 {
		goto bh
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qm {
		goto bh
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qn
	if qn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bh:
	if bT == 0 {
		goto bi
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qo {
		goto bi
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qp
	if qp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bi:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if el == 0 {
		goto c0
	}
	vT = *(*int32)(unsafe.Add(a, uint32(el)+20))
	if vT == bV {
		goto c0
	}
	vU = m.Env.PyException_SetTraceback(m, el, bV)
	a = m.M
c0:
	em = *(*int32)(unsafe.Add(a, uint32(cG)+88))
	*(*int32)(unsafe.Add(a, uint32(cG)+88)) = el
	if em == 0 {
		goto bj
	}
	qq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qq {
		goto bj
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qr
	if qr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bj:
	if ek == 0 {
		goto bk
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qs {
		goto bk
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qt
	if qt != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bk:
	if bV == 0 {
		goto bl
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qu {
		goto bl
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qv
	if qv != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bl:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	au = eh
	goto i
c1:
	a5 = p1
	eh = p2
	a6 = 0
	a7 = s
	goto t
c2:
	p1 = 0
	p2 = 1089
	goto c1
bm:
	a5 = 0
	eh = ea
	a6 = gC
	a7 = s
	goto t
gB:
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ == 0 {
		goto c3
	}
	vO = m.G17
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, pZ, vP)
	a = m.M
	if vQ != 0 {
		goto gN
	}
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p0
	aw = 1091
	ax = p0
	goto c
gz:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pa
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d6 == pa {
		goto bn
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pb {
		goto bn
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pc
	if pc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bn:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gt
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d7 == gt {
		goto bo
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pd {
		goto bo
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pe
	if pe != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bo:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(d3)+88))
	va = m.G53
	d8 = 1087
	if pg == pf {
		au = d8
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	as = *(*int32)(unsafe.Add(a, uint32(va)))
	if a3 == as {
		goto bp
	}
	vb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(vb)+84))
	if ph&67108864 == 0 {
		goto gO
	}
	vc = Fn900(m, a3, as)
	a = m.M
	gx = vc
c4:
	if gx == 0 {
		au = d8
		goto i
	}
bp:
	pm = m.G1
	Fn886(m, pm+14730, 1087, pm+2447)
	a = m.M
	Fn887(m, d3, b+216, b+208, b+212)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d9 + 1
	if d9 == 1073741823 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d9 + 2
c5:
	pn = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[3])))
	gy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[8])))
	vl = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, vk, gy, vl)
	a = m.M
	if cD == 0 {
		goto gP
	}
	po = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < po {
		a4 = cD
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = po + 1
	a4 = cD
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pr
	ea = 1089
	w = Fn895(m, a4, b+180, -2147483647)
	a = m.M
	if w == pr {
		gC = a4
		goto bm
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ps {
		goto c7
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pt
	if pt != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c7:
	gz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	vp = m.G25
	if gz != vp {
		goto gQ
	}
	pu = *(*int32)(unsafe.Add(a, uint32(w)))
	if pu <= 1073741823 {
		goto gR
	}
	E = w
bq:
	vC = m.G1
	ed = m.Env.PyObject_Repr(m, cz)
	a = m.M
	if ed == 0 {
		gC = E
		goto bm
	}
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[9])))
	vE = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	vF = m.G25
	if vE == vF {
		at = ed
		goto gS
	}
	px = Fn1021(m, ed, vD)
	a = m.M
	if px == 0 {
		gC = E
		goto bm
	}
	at = px
gS:
	py = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = vH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	pz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	vI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	vJ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(at)+16))
	pB = 25
	pC = 31
	pD = 2
	pE = 7
	cE = Fn1025(m, b+176, 4, vI+vJ+23, pA<<(uint(pB)%32)>>(uint(pC)%32)+int32(uint32(pA)>>(uint(pD)%32))&pE|(pz<<(uint(pB)%32)>>(uint(pC)%32)+int32(uint32(pz)>>(uint(pD)%32))&pE))
	a = m.M
	if cE != 0 {
		goto gT
	}
	a5 = at
	eh = ea
	a6 = E
	a7 = s
	goto t
gO:
	vd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+84))
	if -1 < ve {
		goto u
	}
	if -1 < ph {
		goto u
	}
	vf = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if vf&1073741824 == 0 {
		goto u
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if vg&64 == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+172))
	if gu == 0 {
		goto gU
	}
	pi = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if pi < 1 {
		au = d8
		goto i
	}
	gv = gu + 16
	pj = pi
gV:
	vh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if vh == as {
		goto bp
	}
	pk = pj + -1
	if pk == 0 {
		au = d8
		goto i
	}
	gv = gv + 4
	pj = pk
	goto gV
u:
	vj = m.Env.PyErr_GivenExceptionMatches(m, a3, as)
	a = m.M
	gx = vj
	goto c4
gU:
	gw = a3
gW:
	if gw == 0 {
		goto gX
	}
	pl = *(*int32)(unsafe.Add(a, uint32(gw)+128))
	if pl != as {
		gw = pl
		goto gW
	}
	goto bp
gX:
	vi = m.G19
	gx = base.B2i32(as == vi)
	goto c4
gP:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto gY
	}
	vm = m.G17
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, pp, vn)
	a = m.M
	if vo == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gY:
	pq = Fn899(m, gy)
	a = m.M
	if pq == 0 {
		goto c2
	}
	a4 = pq
	goto c6
c8:
	if 1073741823 < gA {
		E = ec
		goto bq
	}
	pw = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	if pw != 0 {
		E = ec
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	E = ec
	goto bq
gQ:
	vq = m.G24
	if gz != vq {
		goto gZ
	}
	vr = m.G24
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+44))
	vt = m.T0[vs].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	eb = vt
c9:
	if eb == 0 {
		p1 = w
		p2 = ea
		goto c1
	}
	vB = *(*int32)(unsafe.Add(a, uint32(w)))
	gA = vB
	ec = eb
	goto c8
gR:
	pv = pu + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pv
	gA = pv
	ec = w
	goto c8
gZ:
	vu = m.G23
	if gz == vu {
		vv = m.G23
		vw = *(*int32)(unsafe.Add(a, uint32(vv)+44))
		vx = m.T0[vw].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		eb = vx
		goto c9
	}
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[9])))
	vA = m.Env.PyObject_Format(m, w, vz)
	a = m.M
	eb = vA
	goto c9
gT:
	pF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pF {
		goto da
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pG
	if pG != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
da:
	pH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pH {
		goto db
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pI
	if pI != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	cF = m.Env.PyObject_VectorcallMethod(m, vL, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	pJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pJ {
		goto dc
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pK
	if pK != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dc:
	pL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pL {
		goto dd
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pM
	if pM != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dd:
	if cF != 0 {
		goto g0
	}
	pW = 0
	pX = ea
g1:
	pY = 0
	a5 = pW
	eh = pX
	a6 = pY
	a7 = pY
	goto t
g0:
	pN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pN {
		goto de
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pO
	if pO != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pP = m.Env.PyThreadState_Get(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+216))
	vM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if vM == bS {
		goto g2
	}
	vN = m.Env.PyException_SetTraceback(m, s, bS)
	a = m.M
g2:
	ef = *(*int32)(unsafe.Add(a, uint32(pP)+88))
	*(*int32)(unsafe.Add(a, uint32(pP)+88)) = s
	if ef == 0 {
		goto br
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < pQ {
		goto br
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pR
	if pR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
br:
	if ee == 0 {
		goto bs
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pS {
		goto bs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pT
	if pT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bs:
	if bS == 0 {
		goto bt
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pU {
		goto bt
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pV
	if pV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bt:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eg
	pW = eg
	pX = 1090
	goto g1
c3:
	gB = Fn899(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gB
	if gB != 0 {
		cJ = gB
		goto gD
	}
	aw = 1091
	ax = 0
	goto c
gN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c3
gL:
	gE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < qe {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = qe + 1
g3:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if cH != 0 {
		goto g4
	}
	gF = 0
df:
	bT = gF
	bU = gE
	gG = Y
	goto gM
g4:
	qf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < qf {
		gF = cH
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = qf + 1
	gF = cH
	goto df
gE:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qD {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = qD + 1
g5:
	qE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qE {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = qE + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bY
	gH = 2
	gI = b + 176
	qF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qF {
		eo = gH
		a9 = bY
		av = bX
		ep = gI
		goto a7
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qG
	if qG != 0 {
		eo = gH
		a9 = bY
		av = bX
		ep = gI
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	eo = gH
	a9 = bY
	av = bX
	ep = gI
	goto a7
gF:
	qO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qO {
		goto dg
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qP
	if qP != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	H = cz
	I = gi
	a0 = n5
	goto dx
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, d, n, o, p, e, f, q, g, r, h, s, i, t, u int32
	var j int32
	var k, b, v float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G23
	if c != l {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = base.F64_convert_i32_s(n * (1 - d&3))
b:
	v = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_sub(b, v))
	a = m.M
	return p
c:
	return j
d:
	j = 0
	goto c
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto a
	}
	q = m.G34
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if q != g {
		j = g
		goto c
	}
	r = m.G34
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto a
	}
	s = m.G34
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i != 0 {
		goto a
	}
	t = m.G34
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a:
	u = m.G1
	Fn5849(m, l0, l1, u+104338)
	a = m.M
	goto d
f:
	k = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(k, float64(-1)) != 0 {
		b = k
		goto b
	}
	o = m.Env.PyErr_Occurred(m)
	a = m.M
	if o != 0 {
		goto d
	}
	b = float64(-1)
	goto b
}
func Fn9203(m *base.Module, l0 int32) int32 {
	a := m.M
	var QW, b, QX, ot, QY, QZ, Q0, ou, ov, j8, gD, ow, ox, oy, oz, oA int32
	var oB, lx, Q1, Q2, Q3, Q4, ly, oC, lz, oD, Q5, lA, Q6, lB, Q7, oE int32
	var lC, oF, oG, lD, oH, oI, lE, bY, hY, oJ, oK, lF, Q8, Q9, gE, j9 int32
	var fJ, Ra, Rb, oL, oM, Rc, oN, oO, lG, hZ, Rd, Re, lH, ka, lI, lJ int32
	var kb, kc, lK, lL, kd, lM, Rf, Rg, oP, oQ, ke, Rh, kf, oR, oS, Ri int32
	var oT, oU, lN, kg, oV, Rj, oW, oX, lO, oY, oZ, o0, o1, o2, o3, lP int32
	var kh, Rk, Rl, Rm, o4, Rn, o5, Ro, h0, h1, o6, o7, o8, o9, pa, Rp int32
	var pb, Rq, Rr, Rs, pc, h2, pd, pe, pf, pg, Rt, Ru, ph, Rv, Rw, lQ int32
	var pi, Rx, pj, Ry, Rz, RA, pk, lR, RB, RC, RD, RE, lS, pl, pm, RF int32
	var RG, pn, po, RH, RI, pp, RJ, pq, RK, pr, RL, ps, RM, pt, RN, pu int32
	var RO, pv, RP, pw, RQ, px, RR, py, RS, pz, RT, pA, RU, pB, RV, pC int32
	var RW, pD, RX, ki, RY, RZ, gF, pE, pF, R0, R1, R2, ej, pG, pH, lT int32
	var R3, R4, gG, pI, pJ, R5, R6, R7, pK, pL, pM, R8, R9, fK, pN, Sa int32
	var pO, gH, pP, Sb, Sc, Sd, pQ, pR, pS, pT, pU, Se, Sf, fL, pV, Sg int32
	var pW, gI, pX, Sh, Si, Sj, pY, pZ, p0, p1, lU, Sk, p2, bx, kj, p3 int32
	var p4, p5, eY, p6, gJ, p7, Sl, Sm, Sn, p8, p9, gK, qa, So, Sp, Sq int32
	var qb, qc, gL, qd, Sr, Ss, St, qe, qf, gM, qg, Su, Sv, Sw, qh, qi int32
	var qj, qk, ql, Sx, Sy, fM, qm, Sz, qn, gN, qo, SA, SB, SC, qp, qq int32
	var qr, qs, qt, SD, SE, fN, qu, SF, qv, gO, qw, SG, SH, SI, qx, qy int32
	var qz, qA, kk, SJ, gP, lV, lW, qB, gQ, SK, SL, SM, qC, qD, qE, qF int32
	var qG, qH, SN, SO, fO, qI, SP, qJ, gR, qK, SQ, SR, SS, qL, qM, qN int32
	var qO, bL, ST, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, gS, bZ, S4 int32
	var S5, S6, S7, S8, S9, Ta, Tb, Tc, Td, lX, qP, gT, Te, Tf, Tg, qQ int32
	var qR, qS, qT, qU, qV, Th, Ti, fP, qW, Tj, qX, gU, qY, Tk, Tl, Tm int32
	var qZ, q0, q1, q2, lY, Tn, To, Tp, dH, q3, q4, kl, q5, gV, q6, Tq int32
	var Tr, Ts, q7, q8, gW, q9, Tt, Tu, Tv, ra, rb, rc, rd, ek, Tw, Tx int32
	var Ty, Tz, gX, eZ, TA, TB, TC, lZ, re, gY, TD, TE, TF, rf, rg, rh int32
	var ri, rj, rk, TG, TH, fQ, rl, TI, rm, gZ, rn, TJ, TK, TL, ro, rp int32
	var rq, rr, l1, TM, TN, TO, dI, rs, rt, km, ru, g0, rv, TP, TQ, TR int32
	var rw, rx, g1, ry, TS, TT, TU, rz, rA, rB, rC, cv, TV, TW, TX, TY int32
	var g2, cS, TZ, T0, T1, l2, rD, g3, T2, T3, T4, rE, rF, rG, rH, rI int32
	var e0, T5, T6, T7, T8, T9, Ua, g4, fR, Ub, Uc, Ud, Ue, Uf, l3, rJ int32
	var g5, Ug, Uh, Ui, rK, rL, rM, rN, rO, kn, Uj, Uk, Ul, Um, cb, l4 int32
	var rP, rQ, g6, rR, g7, rS, Un, Uo, Up, rT, rU, g8, rV, Uq, Ur, Us int32
	var rW, rX, g9, rY, Ut, Uu, Uv, rZ, r0, r1, r2, r3, Uw, Ux, dJ, Uy int32
	var Uz, UA, UB, r4, r5, r6, r7, r8, r9, UC, UD, fS, sa, UE, sb, ha int32
	var sc, UF, UG, UH, sd, se, sf, sg, sh, UI, UJ, fT, si, UK, sj, hb int32
	var sk, UL, UM, UN, sl, sm, sn, so, sp, l5, UO, UP, UQ, UR, l6, l7 int32
	var US, UT, UU, UV, UW, UX, cw, e1, fU, UY, UZ, e2, sq, U0, U1, sr int32
	var U2, U3, U4, dK, ss, st, U5, U6, fV, ko, U7, U8, hc, ay, hd, aG int32
	var su, sv, sw, sx, he, kp, sy, sz, sA, sB, hf, kq, sC, sD, sE, sF int32
	var sG, sH, U9, Va, Vb, cx, sI, sJ, l8, l9, Vc, Vd, fW, cy, Ve, Vf int32
	var hg, cz, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX int32
	var sY, sZ, fX, hh, cA, s0, s1, s2, s3, s4, s5, Vg, Vh, Vi, s6, s7 int32
	var bM, s8, h3, s9, Vj, Vk, Vl, ta, tb, Vm, Vn, Vo, tc, td, Vp, Vq int32
	var Vr, te, tf, Vs, Vt, Vu, tg, h4, Vv, Vw, Vx, Vy, e3, cT, Vz, h5 int32
	var th, ti, VA, VB, VC, tj, tk, ma, bm, tl, tm, VD, VE, VF, cB, tn int32
	var to, VG, VH, VI, tp, tq, VJ, VK, VL, tr, ts, VM, VN, VO, tt, tu int32
	var VP, VQ, VR, tv, tw, VS, VT, VU, tx, ty, VV, VW, VX, mb, h6, VY int32
	var VZ, V0, V1, cc, V2, kr, V3, V4, tz, tA, V5, V6, tB, V7, V8, h7 int32
	var tC, tD, V9, Wa, Wb, cC, tE, tF, aQ, tG, fY, tH, Wc, Wd, We, tI int32
	var tJ, Wf, Wg, Wh, tK, tL, Wi, Wj, Wk, tM, tN, Wl, Wm, Wn, tO, tP int32
	var Wo, Wp, Wq, mc, h8, Wr, Ws, Wt, Wu, cd, Wv, ks, Ww, Wx, tQ, Wy int32
	var Wz, tR, WA, WB, h9, tS, tT, WC, WD, WE, tU, tV, ia, ce, tW, tX int32
	var WF, WG, WH, tY, tZ, WI, WJ, WK, t0, t1, WL, WM, WN, md, ib, WO int32
	var WP, WQ, WR, el, WS, WT, me, t2, ic, t3, t4, WU, WV, WW, t5, t6 int32
	var az, t7, fZ, t8, WX, WY, WZ, t9, ua, W0, W1, W2, ub, uc, W3, W4 int32
	var W5, ud, ue, W6, W7, W8, uf, ug, W9, Xa, Xb, uh, ui, Xc, Xd, Xe int32
	var uj, uk, Xf, Xg, Xh, mf, id, Xi, Xj, Xk, Xl, cf, Xm, kt, Xn, Xo int32
	var ul, Xp, Xq, um, Xr, Xs, ie, un, uo, Xt, Xu, Xv, up, uq, ur, us int32
	var Xw, Xx, hi, b0, Xy, Xz, hj, ut, uu, uv, uw, XA, XB, XC, ux, uy int32
	var XD, XE, hk, uz, XF, XG, uA, em, uB, uC, XH, XI, hl, uD, XJ, XK int32
	var f0, ku, uE, uF, XL, uG, XM, XN, hm, cg, hn, uH, uI, uJ, uK, uL int32
	var uM, uN, uO, XO, XP, XQ, uP, uQ, uR, uS, XR, XS, ho, bN, uT, XT int32
	var XU, b1, uU, uV, en, uW, XV, XW, hp, uX, uY, uZ, mg, u0, XX, XY int32
	var cD, kv, u1, u2, u3, XZ, X0, hq, aR, u4, X1, X2, dL, kw, u5, u6 int32
	var u7, X3, X4, hr, u8, u9, va, vb, vc, aS, vd, X5, X6, e4, bb, ve int32
	var vf, vg, X7, X8, hs, aH, vh, X9, Ya, ht, aT, vi, vj, hu, aU, vk int32
	var vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, Yb, Yc, Yd, vw, vx int32
	var ig, cU, vy, vz, Ye, Yf, Yg, vA, vB, Yh, Yi, Yj, mh, ih, Yk, Yl int32
	var Ym, Yn, e5, Yo, ii, vC, vD, Yp, Yq, Yr, vE, vF, ij, cV, vG, vH int32
	var Ys, Yt, Yu, vI, vJ, Yv, Yw, Yx, mi, ik, Yy, Yz, YA, YB, e6, YC int32
	var il, vK, vL, YD, YE, YF, vM, vN, hv, ch, vO, vP, YG, YH, YI, vQ int32
	var vR, YJ, YK, YL, vS, vT, YM, YN, YO, mj, im, YP, YQ, YR, YS, eo int32
	var YT, YU, mk, vU, in, vV, vW, YV, YW, YX, vX, vY, hw, ci, vZ, v0 int32
	var YY, YZ, Y0, v1, v2, Y1, Y2, Y3, v3, v4, Y4, Y5, Y6, ml, io, Y7 int32
	var Y8, Y9, Za, e7, Zb, ip, v5, v6, Zc, Zd, Ze, v7, v8, hx, cj, v9 int32
	var wa, Zf, Zg, Zh, wb, wc, Zi, Zj, Zk, wd, we, Zl, Zm, Zn, mm, iq int32
	var Zo, Zp, Zq, Zr, e8, Zs, ir, wf, wg, Zt, Zu, Zv, wh, wi, mn, ep int32
	var wj, wk, Zw, Zx, Zy, wl, wm, Zz, ZA, ZB, mo, is, ZC, ZD, ZE, ZF int32
	var e9, ZG, it, wn, wo, ZH, ZI, ZJ, wp, wq, iu, cW, wr, ws, ZK, ZL int32
	var ZM, wt, wu, ZN, ZO, ZP, wv, iv, ZQ, ZR, ZS, ZT, fa, bc, ZU, iw int32
	var ww, wx, ZV, ZW, ZX, wy, wz, hy, ck, wA, ZY, ZZ, Z0, Z1, mp, Z2 int32
	var Z3, Z4, Z5, by, wB, wC, Z6, Z7, Z8, wD, wE, Z9, aaa, aab, wF, wG int32
	var aac, aad, aae, wH, wI, aaf, aag, aah, wJ, wK, aai, aaj, aak, wL, wM, aal int32
	var aam, aan, wN, wO, aao, aap, aaq, wP, wQ, aar, aas, aat, mq, ix, aau, aav int32
	var aaw, aax, eq, aay, wR, wS, wT, wU, wV, wW, wX, wY, aaz, aaA, aaB, aI int32
	var wZ, w0, kx, bn, w1, w2, aaC, aaD, aaE, w3, w4, aaF, aaG, aaH, w5, w6 int32
	var aaI, aaJ, aaK, w7, w8, aaL, aaM, aaN, w9, xa, aaO, aaP, aaQ, xb, xc, aaR int32
	var aaS, aaT, xd, xe, aaU, aaV, aaW, xf, xg, aaX, aaY, aaZ, mr, iy, aa0, aa1 int32
	var aa2, aa3, cl, aa4, ms, aa5, aa6, xh, hz, aa7, aa8, xi, aA, aa9, aba, iz int32
	var xj, xk, abb, abc, abd, xl, xm, iA, cX, mt, abe, abf, abg, abh, bO, xn int32
	var xo, abi, abj, abk, xp, xq, abl, abm, abn, xr, xs, abo, abp, abq, xt, xu int32
	var abr, abs, abt, xv, xw, abu, abv, abw, xx, xy, abx, aby, abz, xz, xA, abA int32
	var abB, abC, mu, iB, abD, abE, abF, abG, er, abH, xB, xC, xD, xE, xF, xG int32
	var xH, xI, abI, abJ, abK, aJ, xJ, xK, iC, cY, xL, abL, abM, abN, abO, cE int32
	var xM, xN, abP, abQ, abR, xO, xP, abS, abT, abU, xQ, xR, abV, abW, abX, xS int32
	var iD, abY, abZ, ab0, ab1, es, aV, ab2, xT, xU, xV, xW, xX, xY, xZ, x0 int32
	var ab3, ab4, ab5, X, x1, x2, ky, cZ, x3, ab6, ab7, ab8, ab9, mv, aca, acb int32
	var acc, acd, bz, x4, ace, acf, acg, x5, ach, aci, acj, x6, ack, acl, acm, x7 int32
	var acn, aco, acp, x8, acq, acr, acs, x9, act, acu, acv, ya, acw, acx, acy, yb int32
	var acz, acA, acB, iE, acC, yc, acD, acE, acF, et, acG, yd, ye, yf, yg, yh int32
	var yi, yj, yk, acH, acI, acJ, aW, yl, ym, mw, kz, acK, acL, fb, eu, aX int32
	var yn, yo, acM, acN, acO, aB, yp, acP, acQ, acR, c, yq, yr, ys, yt, yu int32
	var acS, acT, hA, fc, aK, yv, acU, acV, acW, yw, acX, acY, acZ, d, yx, yy int32
	var yz, yA, mx, ac0, ac1, f1, fd, aY, yB, ac2, ac3, ac4, yC, ac5, ac6, ac7 int32
	var e, yD, yE, yF, yG, my, ac8, ac9, f2, aC, fe, aL, yH, ada, adb, adc int32
	var yI, add, ade, adf, f, yJ, yK, yL, yM, yN, kA, adg, adh, ff, bd, ev int32
	var aZ, yO, yP, adi, adj, adk, mz, yQ, adl, adm, adn, h, be, yR, yS, yT int32
	var yU, yV, kB, ado, adp, fg, bo, ew, bf, yW, yX, adq, adr, ads, mA, yY int32
	var adt, adu, adv, J, bp, yZ, y0, y1, y2, y3, kC, adw, adx, fh, bA, ex int32
	var bq, y4, y5, ady, adz, adA, mB, y6, adB, adC, adD, K, bB, y7, y8, y9 int32
	var za, zb, kD, adE, adF, fi, bP, ey, bC, zc, zd, adG, adH, adI, mC, ze int32
	var adJ, adK, adL, L, bQ, zf, zg, zh, zi, zj, kE, adM, adN, fj, b2, ez int32
	var bR, zk, zl, adO, adP, adQ, mD, zm, adR, adS, adT, N, b3, zn, zo, zp int32
	var zq, zr, kF, adU, adV, fk, cm, eA, b4, zs, zt, adW, adX, adY, mE, zu int32
	var adZ, ad0, ad1, O, cn, zv, zw, zx, zy, zz, kG, ad2, ad3, fl, cF, eB int32
	var co, zA, zB, ad4, ad5, ad6, mF, zC, ad7, ad8, ad9, P, cG, zD, zE, zF int32
	var zG, zH, kH, aea, aeb, fm, c0, eC, cH, zI, zJ, aec, aed, aee, mG, zK int32
	var aef, aeg, aeh, Q, c1, zL, zM, zN, zO, mH, fn, c2, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, zP, mI, zQ, aei, aej, aek, c3, ael, R, c4, zR, zS int32
	var mJ, eD, cI, zT, zU, aem, aen, aeo, mK, zV, aep, aeq, aer, aes, S, ea int32
	var zW, zX, mL, fo, c5, mM, zY, aet, aeu, aev, eE, aew, T, eF, zZ, z0 int32
	var mN, fp, eb, z1, aex, aey, aez, eG, aeA, U, eH, z2, z3, mO, fq, eI int32
	var z4, aeB, aeC, aeD, fr, aeE, V, fs, z5, z6, kI, aeF, aeG, ft, f3, fu int32
	var f4, z7, aeH, aeI, aeJ, hB, aD, hC, z8, z9, Aa, Ab, Ac, kJ, aeK, aeL int32
	var fv, hD, eJ, iF, Ad, aeM, aeN, aeO, Ae, aeP, aeQ, aeR, br, iG, Af, Ag int32
	var Ah, Ai, mP, fw, hE, Aj, aeS, aeT, aeU, iH, aeV, b5, iI, Ak, Al, kK int32
	var ec, iJ, Am, aeW, aeX, aeY, hF, aeZ, ae0, ae1, mQ, An, Ao, ae2, b6, Ap int32
	var Aq, iK, c6, Ar, ae3, ae4, ae5, hG, ae6, ae7, ae8, As, At, Au, ae9, eK int32
	var iL, iM, iN, mR, Av, Aw, mS, cp, Ax, afa, afb, afc, hH, afd, afe, aff int32
	var Ay, Az, afg, afh, afi, afj, afk, hI, AA, AB, AC, mT, cq, AD, afl, afm int32
	var afn, hJ, afo, afp, afq, AE, AF, afr, afs, aft, afu, afv, hK, AG, AH, hL int32
	var AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX int32
	var AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd int32
	var Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt int32
	var Bu, Bv, afw, afx, afy, bS, Bw, Bx, By, fx, Bz, BA, afz, afA, afB, BB int32
	var BC, afC, afD, afE, BD, BE, afF, afG, afH, BF, BG, mU, ed, BH, BI, afI int32
	var afJ, afK, BJ, BK, afL, afM, afN, BL, BM, afO, afP, afQ, mV, iO, afR, afS int32
	var afT, afU, fy, afV, iP, BN, BO, afW, afX, afY, BP, BQ, mW, cJ, BR, BS int32
	var afZ, af0, af1, BT, BU, af2, af3, af4, BV, BW, af5, af6, af7, BX, BY, af8 int32
	var af9, aga, BZ, B0, agb, agc, agd, mX, iQ, age, agf, agg, agh, fz, agi, iR int32
	var B1, B2, agj, agk, agl, a0, B3, B4, kL, c7, B5, agm, agn, ago, agp, mY int32
	var agq, agr, ags, agt, bs, B6, B7, agu, agv, agw, B8, B9, agx, agy, agz, Ca int32
	var Cb, agA, agB, agC, Cc, Cd, agD, agE, agF, Ce, Cf, agG, agH, agI, Cg, agJ int32
	var agK, agL, Ch, agM, agN, agO, Ci, agP, agQ, agR, iS, agS, Cj, agT, agU, agV int32
	var eL, agW, Ck, Cl, Cm, Cn, Co, Cp, Cq, agX, agY, agZ, Cr, Cs, mZ, ee int32
	var Ct, ag0, ag1, ag2, Cu, ag3, ag4, ag5, Cv, ag6, ag7, ag8, iT, ag9, Cw, aha int32
	var ahb, ahc, fA, ahd, iU, Cx, ahe, ahf, ahg, Cy, Cz, m0, eM, CA, ahh, ahi int32
	var ahj, CB, ahk, ahl, ahm, iV, ahn, CC, aho, ahp, ahq, fB, ahr, iW, CD, ahs int32
	var aht, ahu, CE, CF, f5, b7, ahv, ahw, hM, ahx, ahy, CG, CH, ahz, ahA, hN int32
	var CI, ahB, ahC, CJ, CK, ahD, ahE, f6, ahF, ahG, hO, ahH, bt, CL, CM, CN int32
	var CO, CP, ahI, ahJ, ahK, CQ, CR, m1, cK, CS, ahL, ahM, ahN, CT, ahO, ahP int32
	var ahQ, CU, ahR, ahS, ahT, CV, ahU, ahV, ahW, CW, ahX, ahY, ahZ, iX, ah0, CX int32
	var ah1, ah2, ah3, eN, ah4, ah5, m2, CY, iY, CZ, ah6, ah7, ah8, a1, C0, C1 int32
	var m3, ef, C2, ah9, aia, aib, C3, aic, aid, aie, C4, aif, aig, aih, iZ, aii int32
	var C5, aij, aik, ail, fC, aim, i0, C6, ain, aio, aip, C7, C8, m4, eO, C9 int32
	var aiq, air, ais, Da, ait, aiu, aiv, i1, aiw, Db, aix, aiy, aiz, fD, aiA, i2 int32
	var Dc, aiB, aiC, aiD, a2, Dd, De, aiE, aiF, kM, b8, Df, bD, Dg, Dh, cr int32
	var m5, Di, aiG, aiH, bT, aiI, aiJ, Dj, Dk, eP, Dl, aiK, aiL, aiM, Dm, aiN int32
	var aiO, aiP, i3, aiQ, Dn, aiR, aiS, aiT, eQ, aiU, i4, aiV, aiW, aiX, Do, aiY int32
	var aiZ, Dp, Dq, Dr, ai0, ai1, f7, ai2, Ds, ai3, ai4, ai5, Dt, Du, Dv, Dw int32
	var Dx, Dy, Dz, DA, hP, DB, DC, DD, DE, ai6, ai7, ai8, DF, DG, DH, DI int32
	var DJ, DK, DL, DM, DN, DO, DP, DQ, i5, DR, DS, bE, m6, m7, m8, DT int32
	var DU, DV, DW, bF, a3, DX, bg, i6, m9, DY, DZ, D0, bh, hQ, kN, a4 int32
	var na, a5, eR, nb, D1, D2, D3, D4, D5, i7, kO, kP, kQ, kR, kS, D6 int32
	var kT, i8, D7, eg, D8, c8, D9, cL, Ea, cs, Eb, b9, Ec, bU, Ed, bG int32
	var Ee, bu, Ef, bi, a6, aM, a7, Eg, Eh, Ei, Ej, Ek, El, Em, En, Eo int32
	var Ep, Eq, Er, Es, Et, Eu, Ev, Ew, Ex, Ey, Ez, EA, EB, Y, EC, ED int32
	var nc, nd, ne, nf, i9, Z, ng, f8, nh, aE, aN, fE, aF, kU, kV, kW int32
	var aO, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO, EP, EQ, ER, ES int32
	var ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, E4, E5, E6, E7, E8 int32
	var E9, Fa, Fb, Fc, Fd, ct, Fe, Ff, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn int32
	var Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, eS int32
	var aP, FD, FE, FF, FG, FH, FI, FJ, FK, FL, FM, FN, FO, FP, FQ, FR int32
	var FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, eT, a8, kX, kY, kZ, bj int32
	var ni, nj, nk, bk, nl, bl, fF, f9, ja, jb, jc, bv, k0, k1, k2, bw int32
	var jd, je, jf, bH, k3, k4, k5, bI, F2, F3, F4, bV, F5, F6, F7, F8 int32
	var F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go int32
	var Gp, Gq, Gr, Gs, Gt, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE int32
	var GF, GG, GH, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU int32
	var GV, GW, GX, GY, GZ, G4, G9, Ha, k6, nm, nn, jg, k7, k8, k9, bW int32
	var Hb, Hc, Hd, jh, He, Hf, Hg, Hh, Hi, Hj, Hk, Hl, Hm, eh, Hn, Ho int32
	var Hp, Hq, Hr, Hs, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA, HB, HC, HD, HE int32
	var HF, HG, HH, HI, HJ, HK, HL, HM, HN, HO, HP, HQ, HR, HS, HT, HU int32
	var HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, Ia int32
	var Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, no, np, nq, nr, ns, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, Il, Im, In, Io, Ip, Iq, Ir, Is, It int32
	var Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, IE, IF, IG, IH, II, IJ int32
	var IK, IL, IM, ji, nK, hR, jj, jk, jl, ca, c9, da, db, jm, hS, hT int32
	var hU, hV, nL, IN, IO, IP, IQ, IR, IS, IT, IU, IV, IW, IX, IY, IZ int32
	var I0, I1, bJ, gy, cu, I2, I3, I4, I5, jn, I6, I7, I8, I9, Ja, Jb int32
	var Jc, Jd, Je, gz, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, Jp, Jq int32
	var Jr, Js, Jt, Ju, Jv, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG int32
	var JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW int32
	var JX, JY, JZ, J0, J1, J2, J3, hW, J4, J5, J6, J7, J8, J9, Ka, Kb int32
	var Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, gA, Kl, Km, Kn, Ko, Kp, Kq int32
	var Kr, Ks, Kt, bX, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, bK, KC, KD, KE int32
	var KF, KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU int32
	var KV, KW, KX, KY, KZ, K0, jo, jp, jq, la, gB, gC, lb, cM, cN, nM int32
	var lc, ld, jr, js, jt, K1, nN, nO, nP, nQ, le, lf, lg, lh, li, dc int32
	var ju, jv, jw, jx, nR, jy, jz, jA, jB, ei, dd, de, K2, jC, jD, jE int32
	var jF, nS, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg int32
	var Lh, jG, lj, lk, ll, lm, eU, Li, Lj, Lk, Ll, Lm, Ln, Lo, Lp, Lq int32
	var Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC, LD, LE, LF, LG int32
	var LH, LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, LV, LW int32
	var LX, df, jH, jI, LY, LZ, L0, L3, L5, L7, Ma, Mb, Mc, Md, Me, Mf int32
	var Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv int32
	var Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ, nT, MK int32
	var ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0 int32
	var M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng int32
	var Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, fG, Nt, Nu, Nv int32
	var Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI, NJ, NK, NL int32
	var NM, NN, NO, NP, NQ, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, NR, g int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, NS, NT, ln, fH, fI, NU int32
	var dg, NV, hX, NW, ai9, aja, ajb, oj, NX, NY, NZ, ok, N0, eV, eW, dh int32
	var di, dj, cO, cP, cQ, cR, ol, om, on, oo, op, lo, lp, lq, lr, ls int32
	var lt, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov int32
	var Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL int32
	var OM, ON, lu, OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX, OY, OZ, O0 int32
	var O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd, Pe, Pf, Pg int32
	var Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt, Pu, Pv, Pw int32
	var Px, Py, Pz, PA, PB, PC, PD, PE, PF, lv, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, PG, PH, PI, PJ, PK, PL, PM, PN, PO, PP, PQ, PR, PS, PT, PU int32
	var PV, PW, PX, PY, PZ, P0, P1, P2, P3, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, P4, a9, W, aa, ba, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, P5, P6 int32
	var P7, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm int32
	var Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, QA, QB, QC int32
	var QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, QP, QQ, ajc, QR int32
	var ajd, aje, oq, QS, lw, ajf, QT, QU, ajg, ajh, aji, ajj, eX, ajk, ajl, QV int32
	var or, os int32
	var ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB int64
	var ajC, ajD, ajE, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR int64
	var ajS, ajT, ajU, ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q5, Vz, V2, Wv, WS, Xm, Yo, YC, YT, Zb, Zs, ZG, ZU, aay, aa4, abH
	_, _, _, _, _, _, _, _, _, _, _, _ = ab2, acG, afV, agi, agW, ahd, ahr, ah4, aim, aiA, aiU, ai2
	QW = m.G0
	b = QW - 256
	m.G0 = b
	QX = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[14])))
	if ot == 0 {
		goto fr
	}
	if ot != l0 {
		goto fs
	}
	or = 0
	os = b
bi:
	m.G0 = os + 256
	return or
fr:
	ou = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ou {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ou + 1
ft:
	ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[14]))) = l0
	j8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[15]))) = j8
	gD = 1
	if j8 == 0 {
		goto ac
	}
	ow = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < ow {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = ow + 1
fu:
	ox = m.G1
	oy = m.Env.PyImport_AddModuleRef(m, ox+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[16]))) = oy
	if oy == 0 {
		goto ac
	}
	oz = m.G1
	oA = m.Env.PyImport_AddModuleRef(m, oz+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[17]))) = oA
	if oA == 0 {
		goto ac
	}
	oB = 0
	lx = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[14])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[16])))
	Q3 = m.Env.PyObject_SetAttrString(m, Q1, lx+79008, Q2)
	a = m.M
	if Q3 < oB {
		eV = oB
		eW = gD
		goto o
	}
	Q4 = m.G7
	ly = *(*int32)(unsafe.Add(a, uint32(Q4)))
	if ly&-65536 == 51314688 {
		goto bj
	}
	oC = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ly) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ly)>>(uint(oC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	lz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lz + 70765
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lz + 43003
	oD = b + 48
	Q5 = m.Env.PyOS_snprintf(m, oD, int32(200), lz+57353, b+oC)
	a = m.M
	lA = 0
	Q6 = m.Env.PyErr_WarnEx(m, lA, oD, int32(1))
	a = m.M
	if lA <= Q6 {
		goto bj
	}
	eV = lA
	eW = 1
o:
	dh = eV
	di = 0
	dj = eW
h:
	cO = dh
	cP = di
	cQ = dj
	cR = 0
c:
	ol = cO
	om = cP
	on = cQ
	oo = 0
	op = cR
bk:
	lo = ol
	lp = om
	lq = on
	lr = oo
	ls = op
	lt = 0
ad:
	N1 = lo
	N2 = lp
	N3 = lq
	N4 = 0
	N5 = lr
	N6 = ls
	N7 = lt
fv:
	N8 = N1
	N9 = b
	Oa = N2
	Ob = N3
	Oc = N4
	Od = N5
	Oe = N6
	Of = N7
	Og = 0
fw:
	Oh = N8
	Oi = N9
	Oj = Oa
	Ok = Ob
	Ol = Oc
	Om = Od
	On = Oe
	Oo = Of
	Op = Og
	Oq = 0
fx:
	Or = Oh
	Os = Oi
	Ot = Oj
	Ou = Ok
	Ov = Ol
	Ow = Om
	Ox = On
	Oy = Oo
	Oz = Op
	OA = Oq
	OB = 0
fy:
	OC = Or
	OD = Os
	OE = Ot
	OF = Ou
	OG = Ov
	OH = Ow
	OI = Ox
	OJ = Oy
	OK = Oz
	OL = OA
	OM = OB
	ON = 0
fz:
	lu = 0
	OO = OC
	OP = OD
	OQ = OE
	OR = OF
	OS = OG
	OT = OH
	OU = OI
	OV = OJ
	OW = lu
	OX = lu
	OY = OK
	OZ = OL
	O0 = OM
	O1 = ON
	O2 = lu
	O3 = lu
fA:
	O4 = 0
	O5 = OO
	O6 = OP
	O7 = OQ
	O8 = OR
	O9 = OS
	Pa = OT
	Pb = OU
	Pc = OV
	Pd = OW
	Pe = OX
	Pf = OY
	Pg = OZ
	Ph = O0
	Pi = O1
	Pj = O2
	Pk = O3
	Pl = O4
	Pm = O4
fB:
	Pn = O5
	Po = O6
	Pp = O7
	Pq = O8
	Pr = O9
	Ps = Pa
	Pt = Pb
	Pu = Pc
	Pv = Pd
	Pw = Pe
	Px = Pf
	Py = Pg
	Pz = Ph
	PA = Pi
	PB = Pj
	PC = Pk
	PD = Pl
	PE = Pm
	PF = 0
fC:
	lv = 0
	dk = Pn
	dl = Po
	dm = Pp
	dn = Pq
	do = Pr
	dp = Ps
	dq = Pt
	dr = Pu
	ds = Pv
	dt = Pw
	du = Px
	dv = Py
	dw = Pz
	dx = PA
	dy = PB
	dz = PC
	dA = PD
	dB = PE
	dC = PF
	dD = lv
	dE = lv
	dF = lv
	dG = lv
i:
	PG = dk
	PH = dl
	PI = dm
	PJ = dn
	PK = do
	PL = dp
	PM = dq
	PN = dr
	PO = ds
	PP = dt
	PQ = du
	PR = dv
	PS = dw
	PT = dx
	PU = dy
	PV = dz
	PW = dA
	PX = dB
	PY = dC
	PZ = dD
	P0 = dE
	P1 = dF
	P2 = dG
	P3 = 0
fD:
	jJ = PG
	jK = PH
	jL = PI
	jM = PJ
	jN = PK
	jO = PL
	jP = PM
	jQ = PN
	jR = PO
	jS = PP
	jT = PQ
	jU = PR
	jV = PS
	jW = PT
	jX = PU
	jY = 0
	jZ = PV
	j0 = PW
	j1 = PX
	j2 = PY
	j3 = PZ
	j4 = P0
	j5 = P1
	j6 = P2
	j7 = P3
K:
	P4 = 0
	a9 = jJ
	W = jK
	aa = jL
	ba = jM
	ab = jN
	ac = jO
	ad = jP
	ae = jQ
	af = P4
	ag = jR
	ah = jS
	ai = jT
	aj = jU
	ak = jV
	al = jW
	am = jX
	an = P4
	ao = jY
	ap = jZ
	aq = j0
	ar = j1
	as = j2
	at = j3
	au = j4
	av = j5
	aw = j6
	ax = j7
b:
	if af == 0 {
		goto ae
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < P5 {
		goto ae
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = P6
	if P6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if an == 0 {
		goto af
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < P7 {
		goto af
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = P8
	if P8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	if ao == 0 {
		goto ag
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < P9 {
		goto ag
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Qa
	if Qa != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	if ax == 0 {
		goto ah
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Qb {
		goto ah
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Qc
	if Qc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	if aw == 0 {
		goto ai
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Qd {
		goto ai
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Qe
	if Qe != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ai:
	if av == 0 {
		goto aj
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Qf {
		goto aj
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = Qg
	if Qg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	if au == 0 {
		goto ak
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Qh {
		goto ak
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Qi
	if Qi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ak:
	if at == 0 {
		goto al
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < Qj {
		goto al
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Qk
	if Qk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
al:
	if as == 0 {
		goto am
	}
	Ql = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Ql {
		goto am
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Qm
	if Qm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
am:
	if ar == 0 {
		goto an
	}
	Qn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Qn {
		goto an
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Qo
	if Qo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	if aq == 0 {
		goto ao
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Qp {
		goto ao
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Qq
	if Qq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ao:
	if ap == 0 {
		goto ap
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Qr {
		goto ap
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Qs
	if Qs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ap:
	if am == 0 {
		goto aq
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Qt {
		goto aq
	}
	Qu = Qt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Qu
	if Qu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	if ah == 0 {
		goto ar
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Qv {
		goto ar
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Qw
	if Qw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if ag == 0 {
		goto as
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < Qx {
		goto as
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = Qy
	if Qy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
as:
	if al == 0 {
		goto at
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Qz {
		goto at
	}
	QA = Qz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = QA
	if QA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	if ak == 0 {
		goto au
	}
	QB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < QB {
		goto au
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = QC
	if QC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if aj == 0 {
		goto av
	}
	QD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < QD {
		goto av
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = QE
	if QE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
av:
	if ai == 0 {
		goto aw
	}
	QF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < QF {
		goto aw
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = QG
	if QG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	if ab == 0 {
		goto ax
	}
	QH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < QH {
		goto ax
	}
	QI = QH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = QI
	if QI != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	if ae == 0 {
		goto ay
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < QJ {
		goto ay
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = QK
	if QK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	if ac == 0 {
		goto az
	}
	QL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < QL {
		goto az
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = QM
	if QM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	if ad == 0 {
		goto aA
	}
	QN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < QN {
		goto aA
	}
	QO = QN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = QO
	if QO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	if aa == 0 {
		goto aB
	}
	QP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < QP {
		goto aB
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = QQ
	if QQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	ajc = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(ajc)+uint32(_consts[14])))
	if QR == 0 {
		goto fE
	}
	ajd = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[15])))
	if a9^1|base.B2i32(aje == 0) != 0 {
		lw = QR
		goto fF
	}
	oq = m.G1
	Fn9234(m, oq+70760, ba, oq+2736)
	a = m.M
	QS = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[14])))
	if QS == 0 {
		eX = W
		goto p
	}
	lw = QS
fF:
	ajf = m.G1
	*(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[14]))) = 0
	QT = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < QT {
		eX = W
		goto p
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = QU
	if QU != 0 {
		eX = W
		goto p
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
	eX = W
p:
	ajk = m.G1
	ajl = *(*int32)(unsafe.Add(a, uint32(ajk)+uint32(_consts[14])))
	if ajl != 0 {
		goto fG
	}
	QV = -1
fH:
	or = QV
	os = eX
	goto bi
fs:
	QY = m.G1
	QZ = m.G6
	Q0 = *(*int32)(unsafe.Add(a, uint32(QZ)))
	m.Env.PyErr_SetString(m, Q0, QY+104184)
	a = m.M
	or = -1
	os = b
	goto bi
ac:
	eV = 0
	eW = gD
	goto o
bj:
	lB = 0
	Q7 = m.G1
	oE = m.Env.PyTuple_New(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[18]))) = oE
	if oE == lB {
		eV = lB
		eW = gD
		goto o
	}
	lC = 0
	oF = m.G1
	oG = m.Env.PyBytes_FromStringAndSize(m, oF+104795, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[19]))) = oG
	if oG == lC {
		eV = lC
		eW = gD
		goto o
	}
	lD = 0
	oH = m.G1
	oI = m.Env.PyUnicode_FromStringAndSize(m, oH+104795, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[20]))) = oI
	if oI == lD {
		eV = lD
		eW = gD
		goto o
	}
	lE = 0
	bY = m.Env.PyBytes_FromStringAndSize(m, lE, int32(10939))
	a = m.M
	if bY == lE {
		eV = lE
		eW = gD
		goto o
	}
	hY = bY + 16
	oJ = 0
	oK = oJ
	lF = oJ
fI:
	Q8 = m.G1
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q8+625120+lF))))
	gE = oK
	j9 = Q9 | 65280
	fJ = lF + 1
fJ:
	if j9&1 == 0 {
		goto fK
	}
	Ra = m.G1
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(Ra+625120+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(hY+gE))) = uint8(Rb)
	oL = 1
	kb = gE + oL
	kc = fJ + oL
fL:
	if 10939 <= uint32(kb) {
		goto fM
	}
	if j9&512 == 0 {
		oK = kb
		lF = kc
		goto fI
	}
	gE = kb
	j9 = int32(uint32(j9) >> 1)
	fJ = kc
	goto fJ
fM:
	if kc != 7344 {
		goto fN
	}
	lK = 0
	lL = lK
	kd = lK
	lM = lK
fO:
	Rf = m.G1
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(Rf+623344+kd))))
	oP = Rg & 127
	oQ = 0
	ke = m.Env.PyUnicode_DecodeUTF8(m, hY+lL, oP, oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ke
	if ke == oQ {
		kf = ke
		goto bl
	}
	if uint32(lM) < 42 {
		kf = ke
		goto bl
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Rh = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kf = Rh
bl:
	if kf != 0 {
		goto fP
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oR {
		goto bm
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oS
	if oS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bm:
	eV = 0
	eW = 1
	goto o
fK:
	oM = fJ + 2
	Rc = m.G1
	oN = Rc + 625120 + fJ
	oO = int32(*(*int8)(unsafe.Add(a, uint32(oN))))
	lG = oO & 255
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(oN+1))))
	if oO <= -1 {
		goto fQ
	}
	lH = oM
	ka = hZ
	lI = lG
bn:
	lJ = ka + 3
	if lJ == 0 {
		goto fR
	}
	base.MemoryCopy(m, hY+gE, hY+(gE-(lI+ka))+-3, lJ)
fR:
	kb = lJ + gE
	kc = lH
	goto fL
fQ:
	if !(base.I32_extend8_s(hZ) < 0) {
		lH = oM
		ka = hZ & 31
		lI = hZ<<2&384 + lG
		goto bn
	}
	Rd = m.G1
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(Rd+625120+fJ+2))))
	lH = fJ + 3
	ka = Re
	lI = hZ<<7&16256 + lG
	goto bn
fS:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	eV = 0
	eW = oj
	goto o
aC:
	N0 = 0
	dh = N0
	di = N0
	dj = ok
	goto h
fN:
	ai9 = m.G1
	aja = m.G6
	ajb = *(*int32)(unsafe.Add(a, uint32(aja)))
	m.Env.PyErr_SetString(m, ajb, ai9+56996)
	a = m.M
	oj = 1
	NX = *(*int32)(unsafe.Add(a, uint32(bY)))
	if NX <= 1073741823 {
		goto fT
	}
	NY = 0
	dh = NY
	di = NY
	dj = oj
	goto h
fU:
	lN = oT
	kg = -144
fV:
	oV = m.G1
	Rj = int32(*(*uint16)(unsafe.Add(a, uint32(oV+624976+kg+144))))
	oW = Rj & 1023
	oX = m.Env.PyBytes_FromStringAndSize(m, hY+lN, oW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oV+879124+kg+2204))) = oX
	if oX != 0 {
		goto fW
	}
	lO = 1
	oY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oY {
		ok = lO
		goto aC
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oZ
	if oZ != 0 {
		ok = lO
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	o0 = 0
	dh = o0
	di = o0
	dj = lO
	goto h
fP:
	Ri = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ri+879124+kd+436))) = kf
	oT = lL + oP
	oU = lM + 1
	if oU != 406 {
		lL = oT
		kd = kd + 4
		lM = oU
		goto fO
	}
	goto fU
fX:
	o2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < o2 {
		goto bo
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = o3
	if o3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bo:
	lP = 436
fY:
	kh = 0
	Rk = m.G1
	Rl = *(*int32)(unsafe.Add(a, uint32(Rk+879124+lP)))
	Rm = m.Env.PyObject_Hash(m, Rl)
	a = m.M
	if Rm == -1 {
		goto fZ
	}
	o4 = lP + 4
	if o4 == 2204 {
		goto f0
	}
	lP = o4
	goto fY
fW:
	o1 = kg + 4
	if o1 != 0 {
		lN = lN + oW
		kg = o1
		goto fV
	}
	goto fX
f0:
	Rn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rn != 0 {
		hX = kh
		goto w
	}
	o5 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if o5 == 0 {
		goto L
	}
	Ro = m.G1
	h0 = m.Env.PyUnicode_FromStringAndSize(m, Ro+86943, int32(9))
	a = m.M
	if h0 == 0 {
		goto L
	}
	h1 = m.Env.PyObject_GetItem(m, o5, h0)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < o6 {
		goto bp
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = o7
	if o7 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bp:
	if h1 == 0 {
		goto L
	}
	o8 = m.Env.PyObject_IsTrue(m, h1)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < o9 {
		goto bq
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = pa
	if pa != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
bq:
	if o8 == -1 {
		goto L
	}
	Rp = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[21]))) = o8
f1:
	Rs = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Rs
	pc = 1
	h2 = m.Env.PyTuple_Pack(m, pc, b)
	a = m.M
	if h2 == 0 {
		goto f2
	}
	pd = m.G1
	pe = Fn9204(m, 0, pd+779184, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[22]))) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < pf {
		ph = pe
		goto f3
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = pg
	if pg != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
f4:
	Rt = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[22])))
	ph = Ru
f3:
	if ph != 0 {
		goto f5
	}
f2:
	Rv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rv != 0 {
		pm = pc
		goto br
	}
f5:
	Rw = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rw != 0 {
		hX = kh
		goto w
	}
	lQ = m.G1
	pi = 0
	Rx = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[22])))
	pj = Fn9204(m, Rx, lQ+779272, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[23]))) = pj
	if pj != 0 {
		goto f6
	}
	Ry = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ry != 0 {
		hX = pi
		goto w
	}
f6:
	Rz = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(Rz)+uint32(_consts[24])))
	if RA == 0 {
		goto f7
	}
	pk = 0
	lR = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[14])))
	RC = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[25])))
	RD = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[26])))
	RE = m.Env.PyObject_SetAttr(m, RB, RC, RD)
	a = m.M
	if RE < pk {
		hX = pk
		goto w
	}
f7:
	lS = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if lS != 0 {
		goto f8
	}
	pl = 1
	dh = pl
	di = 0
	dj = pl
	goto h
fZ:
	dh = 0
	di = kh
	dj = 1
	goto h
w:
	NW = 1
	dh = NW
	di = hX
	dj = NW
	goto h
f8:
	RF = m.G1
	RG = m.Env.PyDict_GetItemString(m, lS, RF+70765)
	a = m.M
	if RG != 0 {
		goto f9
	}
	pn = 0
	po = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[14])))
	RI = m.Env.PyDict_SetItemString(m, lS, po+70765, RH)
	a = m.M
	if RI < pn {
		hX = pn
		goto w
	}
f9:
	pp = 0
	RJ = Fn9205(m)
	a = m.M
	if RJ < pp {
		hX = pp
		goto w
	}
	pq = 0
	RK = Fn9206(m)
	a = m.M
	if RK < pq {
		dg = pq
		goto d
	}
	pr = 0
	RL = Fn9207(m)
	a = m.M
	if RL < pr {
		dg = pr
		goto d
	}
	ps = 0
	RM = Fn9208(m)
	a = m.M
	if RM < ps {
		dg = ps
		goto d
	}
	pt = 0
	RN = Fn9209(m)
	a = m.M
	if RN < pt {
		dg = pt
		goto d
	}
	pu = 0
	RO = Fn9210(m)
	a = m.M
	if RO < pu {
		dg = pu
		goto d
	}
	pv = 0
	RP = Fn9211(m)
	a = m.M
	if RP < pv {
		dg = pv
		goto d
	}
	pw = 0
	RQ = Fn9212(m)
	a = m.M
	if RQ < pw {
		dg = pw
		goto d
	}
	px = 0
	RR = Fn9213(m)
	a = m.M
	if RR < px {
		dg = px
		goto d
	}
	py = 0
	RS = Fn9214(m)
	a = m.M
	if RS < py {
		dg = py
		goto d
	}
	pz = 0
	RT = Fn9215(m)
	a = m.M
	if RT < pz {
		dg = pz
		goto d
	}
	pA = 0
	RU = Fn9216(m)
	a = m.M
	if RU < pA {
		dg = pA
		goto d
	}
	pB = 0
	RV = Fn9217(m)
	a = m.M
	if RV < pB {
		ln = pB
		goto M
	}
	pC = 0
	RW = Fn9218(m)
	a = m.M
	if RW < pC {
		ln = pC
		goto M
	}
	pD = 0
	RX = Fn9219(m)
	a = m.M
	if RX < pD {
		ln = pD
		goto M
	}
	ki = 0
	RY = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(RY)+uint32(_consts[27])))
	gF = Fn9220(m, RZ, ki, ki)
	a = m.M
	if gF == ki {
		ln = ki
		goto M
	}
	pE = 0
	pF = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[15])))
	R1 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[27])))
	R2 = m.Env.PyDict_SetItem(m, R0, R1, gF)
	a = m.M
	if pE <= R2 {
		goto ga
	}
	ej = 0
	MK = gF
	ML = b
	MM = ej
	MN = 1
	MO = ej
	MP = ej
	MQ = ej
	MR = ej
	MS = pE
	MT = ej
	MU = ej
	MV = ej
	MW = ej
gb:
	MX = 0
	MY = MK
	MZ = ML
	M0 = MM
	M1 = MN
	M2 = MO
	M3 = MP
	M4 = MQ
	M5 = MR
	M6 = MS
	M7 = MX
	M8 = MT
	M9 = MU
	Na = MV
	Nb = MW
	Nc = MX
gc:
	Nd = MY
	Ne = MZ
	Nf = M0
	Ng = M1
	Nh = M2
	Ni = M3
	Nj = M4
	Nk = M5
	Nl = M6
	Nm = M7
	Nn = M8
	No = M9
	Np = Na
	Nq = Nb
	Nr = Nc
	Ns = 0
gd:
	fG = 0
	Nt = Nd
	Nu = Ne
	Nv = Nf
	Nw = Ng
	Nx = Nh
	Ny = Ni
	Nz = Nj
	NA = Nk
	NB = Nl
	NC = Nm
	ND = Nn
	NE = No
	NF = Np
	NG = Nq
	NH = Nr
	NI = Ns
	NJ = fG
	NK = fG
	NL = fG
	NM = fG
	NN = fG
	NO = fG
	NP = fG
	NQ = fG
ge:
	nU = Nt
	nV = Nu
	nW = Nv
	nX = Nw
	nY = Nx
	nZ = Ny
	n0 = Nz
	n1 = NA
	n2 = NB
	n3 = NC
	n4 = ND
	n5 = NE
	n6 = NF
	n7 = NG
	n8 = NH
	n9 = 0
	oa = NI
	ob = NJ
	oc = NK
	od = NL
	oe = NM
	of = NN
	og = NO
	oh = NP
	oi = NQ
bs:
	NR = 0
	g = nU
	i = nV
	j = nW
	k = nX
	l = nY
	n = nZ
	o = n0
	p = n1
	q = NR
	r = n2
	s = n3
	t = n4
	u = n5
	v = n6
	w = n7
	x = n8
	y = NR
	z = n9
	A = oa
	B = ob
	C = oc
	D = od
	E = oe
	F = of
	G = og
	H = oh
	I = oi
a:
	NS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < NS {
		goto bt
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = NT
	if NT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a9 = 1
	W = i
	aa = j
	ba = k
	ab = l
	ac = n
	ad = o
	ae = p
	af = q
	ag = r
	ah = s
	ai = t
	aj = u
	ak = v
	al = w
	am = x
	an = y
	ao = z
	ap = A
	aq = B
	ar = C
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
	goto b
br:
	dh = 1
	di = kh
	dj = pm
	goto h
L:
	pb = 1
	Rq = m.G1
	*(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[21]))) = pb
	Rr = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rr != 0 {
		pm = pb
		goto br
	}
	goto f1
d:
	NV = 1
	cO = NV
	cP = 0
	cQ = NV
	cR = dg
	goto c
q:
	NU = 0
	ol = 1
	om = NU
	on = fH
	oo = fI
	op = NU
	goto bk
M:
	fH = 1
	fI = ln
	goto q
ga:
	pG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pG {
		goto bu
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pH
	if pH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
bu:
	lT = 0
	R3 = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[28])))
	gG = Fn9220(m, R4, lT, lT)
	a = m.M
	if gG == 0 {
		fH = 2
		fI = lT
		goto q
	}
	pI = 0
	pJ = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[15])))
	R6 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[28])))
	R7 = m.Env.PyDict_SetItem(m, R5, R6, gG)
	a = m.M
	if pI <= R7 {
		goto gf
	}
	LY = gG
	LZ = pI
	L0 = 2
gg:
	L3 = LY
	L5 = LZ
	L7 = L0
	Ma = 0
gh:
	Mb = L3
	Mc = L5
	Md = L7
	Me = 0
	Mf = Ma
gi:
	Mg = Mb
	Mh = Mc
	Mi = Md
	Mj = Me
	Mk = Mf
	Ml = 0
gj:
	Mm = Mg
	Mn = Mh
	Mo = Mi
	Mp = 0
	Mq = Mj
	Mr = Mk
	Ms = Ml
gk:
	Mt = Mm
	Mu = Mn
	Mv = Mo
	Mw = Mp
	Mx = Mq
	My = Mr
	Mz = Ms
	MA = 0
gl:
	MB = Mt
	MC = Mu
	MD = Mv
	ME = Mw
	MF = Mx
	MG = My
	MH = Mz
	MI = MA
	MJ = 0
gm:
	nT = 0
	MK = MB
	ML = b
	MM = MC
	MN = MD
	MO = ME
	MP = MF
	MQ = MG
	MR = MH
	MS = nT
	MT = MI
	MU = MJ
	MV = nT
	MW = nT
	goto gb
gf:
	pK = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < pK {
		goto bv
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = pL
	if pL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
bv:
	pM = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R8
	R9 = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[30])))
	fK = Fn9220(m, R9, b+48, 1)
	a = m.M
	if fK == 0 {
		fH = 3
		fI = 0
		goto q
	}
	pN = 3
	Sa = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[29])))
	gH = Fn9221(m, fK, pO)
	a = m.M
	if gH == 0 {
		jH = fK
		jI = pN
		goto z
	}
	pP = 0
	Sb = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[15])))
	Sd = m.Env.PyDict_SetItem(m, Sc, pO, gH)
	a = m.M
	if Sd < pP {
		lj = fK
		lk = pN
		ll = gH
		lm = pP
		goto N
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < pQ {
		goto bw
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = pR
	if pR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bw:
	pS = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < pS {
		goto bx
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = pT
	if pT != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
bx:
	pU = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Se
	Sf = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[32])))
	fL = Fn9220(m, Sf, b+48, 1)
	a = m.M
	if fL != 0 {
		goto gn
	}
	fH = 4
	fI = 0
	goto q
z:
	LY = jH
	LZ = 0
	L0 = jI
	goto gg
by:
	df = 0
	g = LJ
	i = b
	j = LK
	k = LL
	l = LM
	n = LN
	o = LO
	p = LP
	q = LQ
	r = LR
	s = LS
	t = LT
	u = LU
	v = LV
	w = LW
	x = LX
	y = df
	z = df
	A = df
	B = df
	C = df
	D = df
	E = df
	F = df
	G = df
	H = df
	I = df
	goto a
bz:
	LJ = Lv
	LK = Lw
	LL = Lx
	LM = Ly
	LN = Lz
	LO = LA
	LP = LB
	LQ = LC
	LR = LD
	LS = LE
	LT = LF
	LU = LG
	LV = LH
	LW = LI
	LX = 0
	goto by
bA:
	Lv = Li
	Lw = Lj
	Lx = Lk
	Ly = Ll
	Lz = Lm
	LA = Ln
	LB = Lo
	LC = Lp
	LD = Lq
	LE = 0
	LF = Lr
	LG = Ls
	LH = Lt
	LI = Lu
	goto bz
N:
	eU = 0
	Li = lj
	Lj = eU
	Lk = lk
	Ll = eU
	Lm = eU
	Ln = eU
	Lo = eU
	Lp = ll
	Lq = lm
	Lr = eU
	Ls = eU
	Lt = eU
	Lu = eU
	goto bA
gn:
	pV = 4
	Sg = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[31])))
	gI = Fn9221(m, fL, pW)
	a = m.M
	if gI == 0 {
		jH = fL
		jI = pV
		goto z
	}
	pX = 0
	Sh = m.G1
	Si = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[15])))
	Sj = m.Env.PyDict_SetItem(m, Si, pW, gI)
	a = m.M
	if Sj < pX {
		lj = fL
		lk = pV
		ll = gI
		lm = pX
		goto N
	}
	pY = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < pY {
		goto bB
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = pZ
	if pZ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
bB:
	p0 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < p0 {
		goto bC
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = p1
	if p1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
bC:
	lU = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sk
	p2 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p2
	ajm = *(*int64)(unsafe.Add(a, uint32(lU)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajm
	bx = Fn9220(m, p2, b+48, 4)
	a = m.M
	if bx == 0 {
		fH = 5
		fI = 0
		goto q
	}
	kj = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[36])))
	p4 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[35])))
	p5 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[34])))
	eY = 5
	p6 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[33])))
	gJ = Fn9221(m, bx, p6)
	a = m.M
	if gJ == 0 {
		jH = bx
		jI = eY
		goto z
	}
	p7 = 0
	Sl = m.G1
	Sm = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[15])))
	Sn = m.Env.PyDict_SetItem(m, Sm, p6, gJ)
	a = m.M
	if Sn < p7 {
		jC = bx
		jD = eY
		jE = p7
		jF = gJ
		goto A
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < p8 {
		goto bD
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = p9
	if p9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
bD:
	gK = Fn9221(m, bx, p5)
	a = m.M
	if gK == 0 {
		jH = bx
		jI = eY
		goto z
	}
	qa = 0
	So = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[15])))
	Sq = m.Env.PyDict_SetItem(m, Sp, p5, gK)
	a = m.M
	if Sq < qa {
		jC = bx
		jD = eY
		jE = qa
		jF = gK
		goto A
	}
	qb = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < qb {
		goto bE
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = qc
	if qc != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
bE:
	gL = Fn9221(m, bx, p4)
	a = m.M
	if gL == 0 {
		jH = bx
		jI = eY
		goto z
	}
	qd = 0
	Sr = m.G1
	Ss = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[15])))
	St = m.Env.PyDict_SetItem(m, Ss, p4, gL)
	a = m.M
	if St < qd {
		jC = bx
		jD = eY
		jE = qd
		jF = gL
		goto A
	}
	qe = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < qe {
		goto bF
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = qf
	if qf != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
bF:
	gM = Fn9221(m, bx, p3)
	a = m.M
	if gM == 0 {
		dd = bx
		de = eY
		goto e
	}
	qg = 0
	Su = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[15])))
	Sw = m.Env.PyDict_SetItem(m, Sv, p3, gM)
	a = m.M
	if Sw < qg {
		lj = bx
		lk = eY
		ll = gM
		lm = qg
		goto N
	}
	qh = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qh {
		goto bG
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qi
	if qi != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bG:
	qj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < qj {
		goto bH
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = qk
	if qk != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bH:
	ql = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sx
	Sy = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[38])))
	fM = Fn9220(m, Sy, b+48, 1)
	a = m.M
	if fM != 0 {
		goto gp
	}
	fH = 6
	fI = 0
	goto q
bI:
	jG = 0
	Li = La
	Lj = Lb
	Lk = Lc
	Ll = Ld
	Lm = Le
	Ln = Lf
	Lo = Lg
	Lp = Lh
	Lq = jG
	Lr = jG
	Ls = jG
	Lt = jG
	Lu = jG
	goto bA
bJ:
	La = K3
	Lb = K4
	Lc = K5
	Ld = 0
	Le = K6
	Lf = K7
	Lg = K8
	Lh = K9
	goto bI
A:
	nS = 0
	K3 = jC
	K4 = nS
	K5 = jD
	K6 = nS
	K7 = nS
	K8 = jE
	K9 = jF
	goto bJ
e:
	K2 = 0
	L3 = dd
	L5 = K2
	L7 = de
	Ma = K2
	goto gh
gp:
	qm = 6
	Sz = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[37])))
	gN = Fn9221(m, fM, qn)
	a = m.M
	if gN == 0 {
		dd = fM
		de = qm
		goto e
	}
	qo = 0
	SA = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[15])))
	SC = m.Env.PyDict_SetItem(m, SB, qn, gN)
	a = m.M
	if SC < qo {
		lj = fM
		lk = qm
		ll = gN
		lm = qo
		goto N
	}
	qp = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qp {
		goto bK
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = qq
	if qq != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bK:
	qr = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < qr {
		goto bL
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = qs
	if qs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
bL:
	qt = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SD
	SE = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[40])))
	fN = Fn9220(m, SE, b+48, 1)
	a = m.M
	if fN == 0 {
		fH = 7
		fI = 0
		goto q
	}
	qu = 7
	SF = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[39])))
	gO = Fn9221(m, fN, qv)
	a = m.M
	if gO == 0 {
		dd = fN
		de = qu
		goto e
	}
	qw = 0
	SG = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[15])))
	SI = m.Env.PyDict_SetItem(m, SH, qv, gO)
	a = m.M
	if SI < qw {
		jy = fN
		jz = qu
		jA = gO
		jB = qw
		goto B
	}
	qx = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < qx {
		goto bM
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = qy
	if qy != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
bM:
	qz = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < qz {
		goto bN
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = qA
	if qA != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bN:
	kk = m.G1
	ajn = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ajn
	ajo = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajo
	ajp = *(*int64)(unsafe.Add(a, uint32(kk)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ajp
	SJ = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[44])))
	gP = Fn9220(m, SJ, b+48, 6)
	a = m.M
	if gP != 0 {
		goto gq
	}
	fH = 8
	fI = 0
	goto q
B:
	ei = 0
	Lv = jy
	Lw = ei
	Lx = jz
	Ly = ei
	Lz = ei
	LA = ei
	LB = ei
	LC = jA
	LD = ei
	LE = jB
	LF = ei
	LG = ei
	LH = ei
	LI = ei
	goto bz
gq:
	lV = m.G1
	ajq = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ajq
	ajr = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ajr
	ajs = *(*int64)(unsafe.Add(a, uint32(lV)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ajs
	lW = 0
gr:
	qB = *(*int32)(unsafe.Add(a, uint32(b+48+lW)))
	gQ = Fn9221(m, gP, qB)
	a = m.M
	if gQ == 0 {
		goto bO
	}
	SK = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[15])))
	SM = m.Env.PyDict_SetItem(m, SL, qB, gQ)
	a = m.M
	if SM < 0 {
		goto bO
	}
	qC = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < qC {
		goto bP
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = qD
	if qD != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bP:
	qE = lW + 4
	if qE != 24 {
		lW = qE
		goto gr
	}
	qF = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < qF {
		goto bQ
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = qG
	if qG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
bQ:
	qH = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SN
	SO = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[46])))
	fO = Fn9220(m, SO, b+48, 1)
	a = m.M
	if fO != 0 {
		goto gs
	}
	cM = 9
	cN = 0
f:
	nM = 0
	lo = 1
	lp = nM
	lq = cM
	lr = nM
	ls = nM
	lt = cN
	goto ad
C:
	nR = 0
	K3 = ju
	K4 = jv
	K5 = jw
	K6 = nR
	K7 = nR
	K8 = nR
	K9 = jx
	goto bJ
O:
	dc = 0
	LJ = lf
	LK = dc
	LL = lg
	LM = dc
	LN = dc
	LO = dc
	LP = dc
	LQ = lh
	LR = dc
	LS = dc
	LT = dc
	LU = dc
	LV = dc
	LW = dc
	LX = li
	goto by
aD:
	le = 0
	La = nN
	Lb = le
	Lc = nO
	Ld = nP
	Le = le
	Lf = le
	Lg = le
	Lh = nQ
	goto bI
D:
	K1 = 0
	Mb = jr
	Mc = K1
	Md = js
	Me = jt
	Mf = K1
	goto gi
P:
	jr = lc
	js = ld
	jt = 0
	goto D
gs:
	qI = 9
	SP = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[45])))
	gR = Fn9221(m, fO, qJ)
	a = m.M
	if gR == 0 {
		dd = fO
		de = qI
		goto e
	}
	qK = 0
	SQ = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[15])))
	SS = m.Env.PyDict_SetItem(m, SR, qJ, gR)
	a = m.M
	if SS < qK {
		jy = fO
		jz = qI
		jA = gR
		jB = qK
		goto B
	}
	qL = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < qL {
		goto bR
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = qM
	if qM != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
bR:
	qN = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qN {
		goto bS
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = qO
	if qO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
bS:
	bL = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ST
	SU = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = SU
	SV = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SV
	SW = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = SW
	SX = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = SX
	ajt = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajt
	aju = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aju
	SY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = SY
	SZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = SZ
	ajv = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajv
	ajw = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajw
	S0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S0
	S1 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S1
	S2 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S2
	S3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[61])))
	gS = Fn9220(m, S3, b+48, 18)
	a = m.M
	if gS != 0 {
		goto gt
	}
	cM = 10
	cN = 0
	goto f
bO:
	ju = gP
	jv = 0
	jw = 8
	jx = gQ
	goto C
gt:
	bZ = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S4
	S5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S5
	S6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S6
	S7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S7
	S8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S8
	ajx = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajx
	ajy = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajy
	S9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S9
	Ta = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ta
	ajz = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajz
	ajA = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajA
	Tb = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Tb
	Tc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Tc
	Td = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Td
	lX = 0
gu:
	qP = *(*int32)(unsafe.Add(a, uint32(b+48+lX)))
	gT = Fn9221(m, gS, qP)
	a = m.M
	if gT == 0 {
		goto bT
	}
	Te = m.G1
	Tf = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[15])))
	Tg = m.Env.PyDict_SetItem(m, Tf, qP, gT)
	a = m.M
	if Tg < 0 {
		goto bT
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < qQ {
		goto bU
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = qR
	if qR != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bU:
	qS = lX + 4
	if qS != 72 {
		lX = qS
		goto gu
	}
	qT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < qT {
		goto bV
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = qU
	if qU != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bV:
	qV = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Th
	Ti = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[63])))
	fP = Fn9220(m, Ti, b+48, 1)
	a = m.M
	if fP != 0 {
		goto gv
	}
	cM = 30
	cN = 0
	goto f
bW:
	r7 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < r7 {
		goto bX
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = r8
	if r8 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bX:
	if r6 == 0 {
		goto Q
	}
	r9 = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UC
	UD = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[65])))
	fS = Fn9220(m, UD, b+48, 1)
	a = m.M
	if fS != 0 {
		goto gw
	}
	cM = 86
	cN = r3
	goto f
bY:
	ju = g4
	jv = 0
	jw = 72
	jx = g5
	goto C
bZ:
	ju = g2
	jv = 0
	jw = 51
	jx = g3
	goto C
b0:
	ju = gX
	jv = 0
	jw = 34
	jx = gY
	goto C
bT:
	ju = gS
	jv = 0
	jw = 10
	jx = gT
	goto C
gv:
	qW = 30
	Tj = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[62])))
	gU = Fn9221(m, fP, qX)
	a = m.M
	if gU == 0 {
		dd = fP
		de = qW
		goto e
	}
	qY = 0
	Tk = m.G1
	Tl = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[15])))
	Tm = m.Env.PyDict_SetItem(m, Tl, qX, gU)
	a = m.M
	if Tm < qY {
		jy = fP
		jz = qW
		jA = gU
		jB = qY
		goto B
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < qZ {
		goto b1
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = q0
	if q0 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
b1:
	q1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < q1 {
		goto b2
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = q2
	if q2 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
b2:
	lY = m.G1
	Tn = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tn
	To = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = To
	Tp = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[68])))
	dH = Fn9220(m, Tp, b+48, 2)
	a = m.M
	if dH == 0 {
		cM = 32
		cN = 0
		goto f
	}
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[67])))
	kl = 32
	q5 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[66])))
	gV = Fn9221(m, dH, q5)
	a = m.M
	if gV == 0 {
		dd = dH
		de = kl
		goto e
	}
	q6 = 0
	Tq = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[15])))
	Ts = m.Env.PyDict_SetItem(m, Tr, q5, gV)
	a = m.M
	if Ts < q6 {
		jC = dH
		jD = kl
		jE = q6
		jF = gV
		goto A
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < q7 {
		goto b3
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = q8
	if q8 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
b3:
	gW = Fn9221(m, dH, q4)
	a = m.M
	if gW == 0 {
		dd = dH
		de = kl
		goto e
	}
	q9 = 0
	Tt = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[15])))
	Tv = m.Env.PyDict_SetItem(m, Tu, q4, gW)
	a = m.M
	if Tv < q9 {
		jy = dH
		jz = kl
		jA = gW
		jB = q9
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ra {
		goto b4
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = rb
	if rb != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
b4:
	rc = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < rc {
		goto b5
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = rd
	if rd != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b5:
	ek = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Tw
	ajB = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajB
	ajC = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajC
	ajD = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajD
	ajE = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajE
	ajF = *(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajF
	Tx = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Tx
	Ty = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ty
	Tz = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[77])))
	gX = Fn9220(m, Tz, b+48, 13)
	a = m.M
	if gX == 0 {
		cM = 34
		cN = 0
		goto f
	}
	eZ = m.G1
	TA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TA
	ajG = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajG
	ajH = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajH
	ajI = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajI
	ajJ = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajJ
	ajK = *(*int64)(unsafe.Add(a, uint32(eZ)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajK
	TB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = TB
	TC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = TC
	lZ = 0
gx:
	re = *(*int32)(unsafe.Add(a, uint32(b+48+lZ)))
	gY = Fn9221(m, gX, re)
	a = m.M
	if gY == 0 {
		goto b0
	}
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[15])))
	TF = m.Env.PyDict_SetItem(m, TE, re, gY)
	a = m.M
	if TF < 0 {
		goto b0
	}
	rf = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < rf {
		goto b6
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = rg
	if rg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
b6:
	rh = lZ + 4
	if rh != 52 {
		lZ = rh
		goto gx
	}
	ri = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < ri {
		goto b7
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = rj
	if rj != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
b7:
	rk = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TG
	TH = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[79])))
	fQ = Fn9220(m, TH, b+48, 1)
	a = m.M
	if fQ == 0 {
		cM = 49
		cN = 0
		goto f
	}
	rl = 49
	TI = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[78])))
	gZ = Fn9221(m, fQ, rm)
	a = m.M
	if gZ == 0 {
		dd = fQ
		de = rl
		goto e
	}
	rn = 0
	TJ = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[15])))
	TL = m.Env.PyDict_SetItem(m, TK, rm, gZ)
	a = m.M
	if TL < rn {
		jy = fQ
		jz = rl
		jA = gZ
		jB = rn
		goto B
	}
	ro = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ro {
		goto b8
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = rp
	if rp != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
b8:
	rq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < rq {
		goto b9
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = rr
	if rr != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
b9:
	l1 = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TM
	TN = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TN
	TO = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[82])))
	dI = Fn9220(m, TO, b+48, 2)
	a = m.M
	if dI == 0 {
		cM = 50
		cN = 0
		goto f
	}
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[81])))
	km = 50
	ru = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[80])))
	g0 = Fn9221(m, dI, ru)
	a = m.M
	if g0 == 0 {
		dd = dI
		de = km
		goto e
	}
	rv = 0
	TP = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[15])))
	TR = m.Env.PyDict_SetItem(m, TQ, ru, g0)
	a = m.M
	if TR < rv {
		jC = dI
		jD = km
		jE = rv
		jF = g0
		goto A
	}
	rw = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < rw {
		goto ca
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = rx
	if rx != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ca:
	g1 = Fn9221(m, dI, rt)
	a = m.M
	if g1 == 0 {
		dd = dI
		de = km
		goto e
	}
	ry = 0
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[15])))
	TU = m.Env.PyDict_SetItem(m, TT, rt, g1)
	a = m.M
	if TU < ry {
		lf = dI
		lg = km
		lh = g1
		li = ry
		goto O
	}
	rz = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < rz {
		goto cb
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = rA
	if rA != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cb:
	rB = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < rB {
		goto cc
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = rC
	if rC != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cc:
	cv = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TV
	ajL = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajL
	ajM = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajM
	ajN = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajN
	ajO = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajO
	ajP = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajP
	ajQ = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajQ
	ajR = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajR
	TW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = TW
	ajS = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ajS
	TX = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = TX
	TY = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[94])))
	g2 = Fn9220(m, TY, b+48, 19)
	a = m.M
	if g2 == 0 {
		cM = 51
		cN = 0
		goto f
	}
	cS = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = TZ
	ajT = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ajT
	ajU = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ajU
	ajV = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ajV
	ajW = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ajW
	ajX = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ajX
	ajY = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ajY
	ajZ = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ajZ
	T0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T0
	aj0 = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj0
	T1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T1
	l2 = 0
gy:
	rD = *(*int32)(unsafe.Add(a, uint32(b+48+l2)))
	g3 = Fn9221(m, g2, rD)
	a = m.M
	if g3 == 0 {
		goto bZ
	}
	T2 = m.G1
	T3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[15])))
	T4 = m.Env.PyDict_SetItem(m, T3, rD, g3)
	a = m.M
	if T4 < 0 {
		goto bZ
	}
	rE = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < rE {
		goto cd
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = rF
	if rF != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
cd:
	rG = l2 + 4
	if rG != 76 {
		l2 = rG
		goto gy
	}
	rH = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < rH {
		goto ce
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = rI
	if rI != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
ce:
	e0 = m.G1
	T5 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T5
	T6 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T6
	T7 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T7
	T8 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T8
	T9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T9
	aj1 = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aj1
	aj2 = *(*int64)(unsafe.Add(a, uint32(e0)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj2
	Ua = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[102])))
	g4 = Fn9220(m, Ua, b+48, 9)
	a = m.M
	if g4 == 0 {
		cM = 72
		cN = 0
		goto f
	}
	fR = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ub
	Uc = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Uc
	Ud = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ud
	Ue = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ue
	Uf = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Uf
	aj3 = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aj3
	aj4 = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj4
	l3 = 0
gz:
	rJ = *(*int32)(unsafe.Add(a, uint32(b+48+l3)))
	g5 = Fn9221(m, g4, rJ)
	a = m.M
	if g5 == 0 {
		goto bY
	}
	Ug = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[15])))
	Ui = m.Env.PyDict_SetItem(m, Uh, rJ, g5)
	a = m.M
	if Ui < 0 {
		goto bY
	}
	rK = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < rK {
		goto cf
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = rL
	if rL != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
cf:
	rM = l3 + 4
	if rM != 36 {
		l3 = rM
		goto gz
	}
	rN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < rN {
		goto cg
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = rO
	if rO != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
cg:
	kn = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uj
	Uk = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Uk
	Ul = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ul
	Um = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[106])))
	cb = Fn9220(m, Um, b+48, 3)
	a = m.M
	if cb == 0 {
		cM = 83
		cN = 0
		goto f
	}
	l4 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[105])))
	rQ = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[104])))
	g6 = 83
	rR = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[103])))
	g7 = Fn9221(m, cb, rR)
	a = m.M
	if g7 == 0 {
		dd = cb
		de = g6
		goto e
	}
	rS = 0
	Un = m.G1
	Uo = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[15])))
	Up = m.Env.PyDict_SetItem(m, Uo, rR, g7)
	a = m.M
	if Up < rS {
		nN = cb
		nO = g6
		nP = rS
		nQ = g7
		goto aD
	}
	rT = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < rT {
		goto ch
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = rU
	if rU != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ch:
	g8 = Fn9221(m, cb, rQ)
	a = m.M
	if g8 == 0 {
		lc = cb
		ld = g6
		goto P
	}
	rV = 0
	Uq = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[15])))
	Us = m.Env.PyDict_SetItem(m, Ur, rQ, g8)
	a = m.M
	if Us < rV {
		nN = cb
		nO = g6
		nP = rV
		nQ = g8
		goto aD
	}
	rW = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < rW {
		goto ci
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = rX
	if rX != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ci:
	g9 = Fn9221(m, cb, rP)
	a = m.M
	if g9 == 0 {
		lc = cb
		ld = g6
		goto P
	}
	rY = 0
	Ut = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[15])))
	Uv = m.Env.PyDict_SetItem(m, Uu, rP, g9)
	a = m.M
	if Uv < rY {
		lf = cb
		lg = g6
		lh = g9
		li = rY
		goto O
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < rZ {
		goto cj
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = r0
	if r0 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
cj:
	r1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < r1 {
		goto ck
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = r2
	if r2 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ck:
	r3 = 0
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[47])))
	dJ = Fn9222(m, Ux)
	a = m.M
	if dJ == 0 {
		cM = 85
		cN = r3
		goto f
	}
	Uy = m.G12
	if dJ == Uy {
		goto cl
	}
	Uz = m.G11
	if dJ == Uz {
		goto cl
	}
	UA = m.G5
	if dJ != UA {
		goto gA
	}
cl:
	UB = m.G12
	r6 = base.B2i32(dJ == UB)
	goto bW
gA:
	r4 = 0
	r5 = m.Env.PyObject_IsTrue(m, dJ)
	a = m.M
	if r4 <= r5 {
		r6 = r5
		goto bW
	}
	jr = dJ
	js = 85
	jt = r4
	goto D
t:
	lb = 0
	N1 = 1
	N2 = lb
	N3 = gB
	N4 = gC
	N5 = lb
	N6 = lb
	N7 = lb
	goto fv
Q:
	sp = 0
	l5 = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[15])))
	UP = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[107])))
	UQ = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[108])))
	UR = m.Env.PyDict_SetItem(m, UO, UP, UQ)
	a = m.M
	if sp <= UR {
		goto gB
	}
	gB = 89
	gC = sp
	goto t
gw:
	sa = 86
	UE = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[64])))
	ha = Fn9221(m, fS, sb)
	a = m.M
	if ha == 0 {
		lc = fS
		ld = sa
		goto P
	}
	sc = 0
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[15])))
	UH = m.Env.PyDict_SetItem(m, UG, sb, ha)
	a = m.M
	if UH < sc {
		lf = fS
		lg = sa
		lh = ha
		li = sc
		goto O
	}
	sd = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < sd {
		goto cm
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = se
	if se != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
cm:
	sf = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < sf {
		goto cn
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = sg
	if sg != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cn:
	sh = m.G1
	UI = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UI
	UJ = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[110])))
	fT = Fn9220(m, UJ, b+48, 1)
	a = m.M
	if fT == 0 {
		gB = 87
		gC = 0
		goto t
	}
	si = 87
	UK = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[109])))
	hb = Fn9221(m, fT, sj)
	a = m.M
	if hb == 0 {
		lc = fT
		ld = si
		goto P
	}
	sk = 0
	UL = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[15])))
	UN = m.Env.PyDict_SetItem(m, UM, sj, hb)
	a = m.M
	if UN < sk {
		lf = fT
		lg = si
		lh = hb
		li = sk
		goto O
	}
	sl = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < sl {
		goto co
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = sm
	if sm != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
co:
	sn = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sn {
		goto Q
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = so
	if so != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	goto Q
gB:
	l6 = 0
	l7 = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[15])))
	UT = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[111])))
	UU = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[112])))
	UV = m.Env.PyDict_SetItem(m, US, UT, UU)
	a = m.M
	if !(l6 <= UV) {
		gB = 90
		gC = l6
		goto t
	}
	UW = m.G1
	UX = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[59])))
	cw = Fn9222(m, UX)
	a = m.M
	if cw == 0 {
		gB = 92
		gC = l6
		goto t
	}
	e1 = 0
	fU = 92
	UY = m.G1
	UZ = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[113])))
	e2 = Fn9222(m, UZ)
	a = m.M
	if e2 == e1 {
		jo = cw
		jp = fU
		jq = e1
		goto E
	}
	sq = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	U0 = m.G10
	U1 = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[109])))
	if sq == U0 {
		goto gC
	}
	U2 = m.G38
	if sq != U2 {
		goto gD
	}
gC:
	U3 = Fn9223(m, e2, sr)
	a = m.M
	dK = U3
gE:
	if dK == 0 {
		nN = cw
		nO = fU
		nP = e1
		nQ = e2
		goto aD
	}
	ss = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < ss {
		goto cp
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = st
	if st != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cp:
	U5 = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[113])))
	fV = Fn9222(m, U6)
	a = m.M
	if fV != 0 {
		goto gF
	}
	ko = 0
	Ku = cw
	Kv = ko
	Kw = fU
	Kx = e1
	Ky = ko
	Kz = ko
	KA = ko
	KB = dK
gG:
	bK = 0
	KC = Ku
	KD = Kv
	KE = Kw
	KF = Kx
	KG = Ky
	KH = Kz
	KI = KA
	KJ = bK
	KK = bK
	KL = bK
	KM = bK
	KN = bK
	KO = bK
	KP = bK
	KQ = KB
	KR = bK
	KS = bK
	KT = bK
	KU = bK
	KV = bK
	KW = bK
	KX = bK
	KY = bK
	KZ = bK
gH:
	K0 = 0
	g = KC
	i = b
	j = KD
	k = KE
	l = KF
	n = KG
	o = KH
	p = KI
	q = K0
	r = KJ
	s = KK
	t = KL
	u = KM
	v = KN
	w = KO
	x = KP
	y = KQ
	z = K0
	A = KR
	B = KS
	C = KT
	D = KU
	E = KV
	F = KW
	G = KX
	H = KY
	I = KZ
	goto a
E:
	la = 0
	Mm = jo
	Mn = la
	Mo = jp
	Mp = jq
	Mq = la
	Mr = la
	Ms = la
	goto gk
gD:
	U4 = m.Env.PyObject_GetItem(m, e2, sr)
	a = m.M
	dK = U4
	goto gE
gF:
	U7 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[39])))
	hc = Fn9222(m, U8)
	a = m.M
	if hc == 0 {
		ay = 0
		g = cw
		i = b
		j = ay
		k = fU
		l = e1
		n = ay
		o = ay
		p = ay
		q = fV
		r = ay
		s = ay
		t = ay
		u = ay
		v = ay
		w = ay
		x = ay
		y = dK
		z = ay
		A = ay
		B = ay
		C = ay
		D = ay
		E = ay
		F = ay
		G = ay
		H = ay
		I = ay
		goto a
	}
	hd = Fn9224(m, fV, hc)
	a = m.M
	if hd == 0 {
		aG = 0
		g = cw
		i = b
		j = aG
		k = fU
		l = e1
		n = aG
		o = aG
		p = aG
		q = fV
		r = aG
		s = aG
		t = aG
		u = aG
		v = aG
		w = aG
		x = aG
		y = dK
		z = hc
		A = aG
		B = aG
		C = aG
		D = aG
		E = aG
		F = aG
		G = aG
		H = aG
		I = aG
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < su {
		goto cq
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sv
	if sv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cq:
	sw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < sw {
		goto cr
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = sx
	if sx != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	he = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if he != 0 {
		goto gI
	}
	kp = 0
	Kl = cw
	Km = kp
	Kn = fU
	Ko = e1
	Kp = kp
	Kq = kp
	Kr = kp
	Ks = dK
	Kt = hd
gJ:
	bX = 0
	KC = Kl
	KD = Km
	KE = Kn
	KF = Ko
	KG = Kp
	KH = Kq
	KI = Kr
	KJ = bX
	KK = bX
	KL = bX
	KM = bX
	KN = bX
	KO = bX
	KP = bX
	KQ = Ks
	KR = bX
	KS = bX
	KT = bX
	KU = bX
	KV = bX
	KW = bX
	KX = bX
	KY = bX
	KZ = Kt
	goto gH
gI:
	sy = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < sy {
		goto cs
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = sz
	if sz != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cs:
	sA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < sA {
		goto ct
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = sB
	if sB != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ct:
	hf = Fn9224(m, cw, he)
	a = m.M
	if hf != 0 {
		goto gK
	}
	kq = 0
	IU = cw
	IV = kq
	IW = fU
	IX = e1
	IY = kq
	IZ = kq
	I0 = kq
	I1 = he
gL:
	bJ = 0
	nU = IU
	nV = b
	nW = IV
	nX = IW
	nY = IX
	nZ = IY
	n0 = IZ
	n1 = I0
	n2 = bJ
	n3 = bJ
	n4 = bJ
	n5 = bJ
	n6 = bJ
	n7 = bJ
	n8 = bJ
	n9 = I1
	oa = bJ
	ob = bJ
	oc = bJ
	od = bJ
	oe = bJ
	of = bJ
	og = bJ
	oh = bJ
	oi = bJ
	goto bs
cu:
	gA = 0
	jJ = J4
	jK = b
	jL = J5
	jM = J6
	jN = J7
	jO = J8
	jP = J9
	jQ = Ka
	jR = Kb
	jS = Kc
	jT = Kd
	jU = Ke
	jV = Kf
	jW = Kg
	jX = Kh
	jY = Ki
	jZ = Kj
	j0 = gA
	j1 = gA
	j2 = gA
	j3 = gA
	j4 = gA
	j5 = gA
	j6 = gA
	j7 = Kk
	goto K
cv:
	hW = 0
	jJ = JM
	jK = b
	jL = JN
	jM = JO
	jN = JP
	jO = JQ
	jP = JR
	jQ = JS
	jR = JT
	jS = JU
	jT = JV
	jU = JW
	jV = JX
	jW = JY
	jX = JZ
	jY = J0
	jZ = J1
	j0 = J2
	j1 = J3
	j2 = hW
	j3 = hW
	j4 = hW
	j5 = hW
	j6 = hW
	j7 = hW
	goto K
cw:
	JM = Jv
	JN = Jw
	JO = Jx
	JP = Jy
	JQ = Jz
	JR = JA
	JS = JB
	JT = JC
	JU = JD
	JV = JE
	JW = JF
	JX = JG
	JY = JH
	JZ = JI
	J0 = JJ
	J1 = JK
	J2 = JL
	J3 = 0
	goto cv
cx:
	Jv = Jf
	Jw = Jg
	Jx = Jh
	Jy = Ji
	Jz = Jj
	JA = Jk
	JB = Jl
	JC = Jm
	JD = Jn
	JE = Jo
	JF = Jp
	JG = Jq
	JH = Jr
	JI = Js
	JJ = Jt
	JK = Ju
	JL = 0
	goto cw
cy:
	gz = 0
	Jf = I6
	Jg = I7
	Jh = I8
	Ji = I9
	Jj = Ja
	Jk = Jb
	Jl = Jc
	Jm = gz
	Jn = gz
	Jo = Jd
	Jp = gz
	Jq = gz
	Jr = gz
	Js = gz
	Jt = Je
	Ju = gz
	goto cx
cz:
	jn = 0
	I6 = 1
	I7 = jn
	I8 = I3
	I9 = I4
	Ja = jn
	Jb = jn
	Jc = jn
	Jd = jn
	Je = I5
	goto cy
cA:
	gB = I2
	gC = 0
	goto t
u:
	cu = 0
	Jv = 1
	Jw = cu
	Jx = ma
	Jy = cu
	Jz = cu
	JA = cu
	JB = cu
	JC = cu
	JD = cu
	JE = cu
	JF = cu
	JG = cu
	JH = cu
	JI = cu
	JJ = bm
	JK = cu
	JL = gy
	goto cw
gK:
	sC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < sC {
		goto cB
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = sD
	if sD != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cB:
	sE = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < sE {
		goto cC
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = sF
	if sF != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
cC:
	sG = 0
	sH = m.G1
	U9 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[15])))
	Va = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[114])))
	Vb = m.Env.PyDict_SetItem(m, U9, Va, hf)
	a = m.M
	if sG <= Vb {
		goto gM
	}
	cx = 0
	sK = 1
	sL = cx
	sM = 92
	sN = sG
	sO = cx
	sP = cx
	sQ = cx
	sR = cx
	sS = cx
	sT = cx
	sU = cx
	sV = cx
	sW = cx
	sX = cx
	sY = cx
	sZ = hf
gN:
	fX = 0
	PG = sK
	PH = b
	PI = sL
	PJ = sM
	PK = sN
	PL = sO
	PM = sP
	PN = sQ
	PO = sR
	PP = sS
	PQ = sT
	PR = sU
	PS = sV
	PT = sW
	PU = sX
	PV = sY
	PW = fX
	PX = fX
	PY = fX
	PZ = fX
	P0 = fX
	P1 = fX
	P2 = fX
	P3 = sZ
	goto fD
gO:
	hh = Fn9224(m, fW, hg)
	a = m.M
	if hh != 0 {
		goto gP
	}
	cA = 0
	J4 = 1
	J5 = cA
	J6 = l9
	J7 = cA
	J8 = cA
	J9 = cA
	Ka = cA
	Kb = cA
	Kc = cA
	Kd = cA
	Ke = cA
	Kf = cA
	Kg = cA
	Kh = cA
	Ki = hg
	Kj = l8
	Kk = fW
	goto cu
gM:
	sI = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < sI {
		goto cD
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = sJ
	if sJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
cD:
	l8 = 0
	l9 = 93
	Vc = m.G1
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[115])))
	fW = Fn9222(m, Vd)
	a = m.M
	if fW == 0 {
		cy = 0
		OO = 1
		OP = b
		OQ = cy
		OR = l9
		OS = cy
		OT = cy
		OU = cy
		OV = cy
		OW = cy
		OX = cy
		OY = cy
		OZ = cy
		O0 = cy
		O1 = cy
		O2 = cy
		O3 = l8
		goto fA
	}
	Ve = m.G1
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[114])))
	hg = Fn9222(m, Vf)
	a = m.M
	if hg != 0 {
		goto gO
	}
	cz = 0
	sK = 1
	sL = cz
	sM = l9
	sN = cz
	sO = cz
	sP = cz
	sQ = cz
	sR = cz
	sS = cz
	sT = cz
	sU = cz
	sV = cz
	sW = cz
	sX = cz
	sY = l8
	sZ = fW
	goto gN
gP:
	s0 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < s0 {
		goto cE
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = s1
	if s1 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cE:
	s2 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < s2 {
		goto cF
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = s3
	if s3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
cF:
	s4 = 0
	s5 = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[15])))
	Vh = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[116])))
	Vi = m.Env.PyDict_SetItem(m, Vg, Vh, hh)
	a = m.M
	if !(s4 <= Vi) {
		jr = hh
		js = 93
		jt = s4
		goto D
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < s6 {
		goto cG
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = s7
	if s7 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
cG:
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		gB = 96
		gC = 0
		goto t
	}
	s8 = 0
	h3 = 96
	s9 = m.G1
	Vj = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[117])))
	Vk = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[118])))
	Vl = m.Env.PyDict_SetItem(m, bM, Vj, Vk)
	a = m.M
	if Vl < s8 {
		jo = bM
		jp = h3
		jq = s8
		goto E
	}
	ta = 0
	tb = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[119])))
	Vn = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[120])))
	Vo = m.Env.PyDict_SetItem(m, bM, Vm, Vn)
	a = m.M
	if Vo < ta {
		jo = bM
		jp = h3
		jq = ta
		goto E
	}
	tc = 0
	td = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[121])))
	Vq = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[122])))
	Vr = m.Env.PyDict_SetItem(m, bM, Vp, Vq)
	a = m.M
	if Vr < tc {
		jo = bM
		jp = h3
		jq = tc
		goto E
	}
	te = 0
	tf = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[123])))
	Vt = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[124])))
	Vu = m.Env.PyDict_SetItem(m, bM, Vs, Vt)
	a = m.M
	if Vu < te {
		jo = bM
		jp = h3
		jq = te
		goto E
	}
	tg = 0
	h4 = m.G1
	Vv = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[125])))
	Vw = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[126])))
	Vx = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[15])))
	Vy = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[127])))
	e3 = Fn9225(m, h4+778768, Vv, tg, Vw, Vx, Vy)
	a = m.M
	if e3 == 0 {
		cT = 0
		MY = bM
		MZ = b
		M0 = cT
		M1 = h3
		M2 = cT
		M3 = cT
		M4 = cT
		M5 = cT
		M6 = cT
		M7 = cT
		M8 = cT
		M9 = cT
		Na = cT
		Nb = cT
		Nc = tg
		goto gc
	}
	Vz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = bM
	h5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = h5 + 1
	if h5 == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = h5
	if h5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aE:
	th = 0
	ti = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[15])))
	VB = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[125])))
	VC = m.Env.PyDict_SetItem(m, VA, VB, e3)
	a = m.M
	if !(th <= VC) {
		I3 = 96
		I4 = th
		I5 = e3
		goto cz
	}
	tj = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < tj {
		goto cH
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = tk
	if tk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
cH:
	ma = 109
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		I2 = ma
		goto cA
	}
	tl = 0
	tm = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[128])))
	VE = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[129])))
	VF = m.Env.PyDict_SetItem(m, bm, VD, VE)
	a = m.M
	if !(tl <= VF) {
		cB = 0
		Jf = 1
		Jg = cB
		Jh = ma
		Ji = cB
		Jj = cB
		Jk = cB
		Jl = cB
		Jm = cB
		Jn = cB
		Jo = cB
		Jp = cB
		Jq = cB
		Jr = cB
		Js = cB
		Jt = bm
		Ju = tl
		goto cx
	}
	tn = 0
	to = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[130])))
	VH = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[131])))
	VI = m.Env.PyDict_SetItem(m, bm, VG, VH)
	a = m.M
	if VI < tn {
		gy = tn
		goto u
	}
	tp = 0
	tq = m.G1
	VJ = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[132])))
	VK = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[133])))
	VL = m.Env.PyDict_SetItem(m, bm, VJ, VK)
	a = m.M
	if VL < tp {
		gy = tp
		goto u
	}
	tr = 0
	ts = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[134])))
	VN = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[133])))
	VO = m.Env.PyDict_SetItem(m, bm, VM, VN)
	a = m.M
	if VO < tr {
		gy = tr
		goto u
	}
	tt = 0
	tu = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[135])))
	VQ = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[133])))
	VR = m.Env.PyDict_SetItem(m, bm, VP, VQ)
	a = m.M
	if VR < tt {
		gy = tt
		goto u
	}
	tv = 0
	tw = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[136])))
	VT = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[137])))
	VU = m.Env.PyDict_SetItem(m, bm, VS, VT)
	a = m.M
	if VU < tv {
		gy = tv
		goto u
	}
	tx = 0
	ty = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[123])))
	VW = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[122])))
	VX = m.Env.PyDict_SetItem(m, bm, VV, VW)
	a = m.M
	if VX < tx {
		gy = tx
		goto u
	}
	mb = 0
	h6 = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[138])))
	VZ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[126])))
	V0 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[15])))
	V1 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[139])))
	cc = Fn9225(m, h6+778784, VY, mb, VZ, V0, V1)
	a = m.M
	if cc == mb {
		gy = mb
		goto u
	}
	V2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	kr = 0
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[140])))
	tz = m.Env.PyObject_CallObject(m, V4, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+56)) = tz
	tA = 109
	if tz == kr {
		hS = cc
		hT = tA
		hU = kr
		hV = bm
		goto F
	}
	V5 = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[111])))
	tB = Fn9222(m, V6)
	a = m.M
	if tB != 0 {
		goto gQ
	}
	hS = cc
	hT = 116
	hU = kr
	hV = bm
F:
	nL = 0
	IN = hS
	IO = nL
	IP = hT
	IQ = hU
	IR = nL
	IS = nL
	IT = hV
gR:
	IU = IN
	IV = IO
	IW = IP
	IX = 0
	IY = IQ
	IZ = IR
	I0 = IS
	I1 = IT
	goto gL
gQ:
	*(*int32)(unsafe.Add(a, uint32(cc)+76)) = bm
	V7 = *(*int32)(unsafe.Add(a, uint32(cc)+56))
	*(*int32)(unsafe.Add(a, uint32(V7)+8)) = tB
	V8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(cc)+72)) = V8 + 5028
	h7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < h7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h7 + 1
	if h7 == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = h7
	if h7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aF:
	tC = 0
	tD = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[15])))
	Wa = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[138])))
	Wb = m.Env.PyDict_SetItem(m, V9, Wa, cc)
	a = m.M
	if !(tC <= Wb) {
		cC = 0
		Nd = cc
		Ne = b
		Nf = cC
		Ng = tA
		Nh = cC
		Ni = cC
		Nj = cC
		Nk = cC
		Nl = cC
		Nm = cC
		Nn = cC
		No = cC
		Np = cC
		Nq = cC
		Nr = cC
		Ns = tC
		goto gd
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < tE {
		goto cI
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = tF
	if tF != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cI:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		gB = 162
		gC = 0
		goto t
	}
	tG = 0
	fY = 162
	tH = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[141])))
	Wd = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[142])))
	We = m.Env.PyDict_SetItem(m, aQ, Wc, Wd)
	a = m.M
	if We < tG {
		c9 = aQ
		da = fY
		db = tG
		goto g
	}
	tI = 0
	tJ = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[130])))
	Wg = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[131])))
	Wh = m.Env.PyDict_SetItem(m, aQ, Wf, Wg)
	a = m.M
	if Wh < tI {
		c9 = aQ
		da = fY
		db = tI
		goto g
	}
	tK = 0
	tL = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[135])))
	Wj = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[133])))
	Wk = m.Env.PyDict_SetItem(m, aQ, Wi, Wj)
	a = m.M
	if Wk < tK {
		c9 = aQ
		da = fY
		db = tK
		goto g
	}
	tM = 0
	tN = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[136])))
	Wm = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[137])))
	Wn = m.Env.PyDict_SetItem(m, aQ, Wl, Wm)
	a = m.M
	if Wn < tM {
		c9 = aQ
		da = fY
		db = tM
		goto g
	}
	tO = 0
	tP = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[123])))
	Wp = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[122])))
	Wq = m.Env.PyDict_SetItem(m, aQ, Wo, Wp)
	a = m.M
	if Wq < tO {
		c9 = aQ
		da = fY
		db = tO
		goto g
	}
	mc = 0
	h8 = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[143])))
	Ws = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[126])))
	Wt = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[15])))
	Wu = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[144])))
	cd = Fn9225(m, h8+778800, Wr, mc, Ws, Wt, Wu)
	a = m.M
	if cd == mc {
		c9 = aQ
		da = fY
		db = mc
		goto g
	}
	Wv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	ks = 0
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[140])))
	tQ = m.Env.PyObject_CallObject(m, Wx, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+56)) = tQ
	if tQ == ks {
		hS = aQ
		hT = fY
		hU = ks
		hV = cd
		goto F
	}
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[111])))
	tR = Fn9222(m, Wz)
	a = m.M
	if tR != 0 {
		goto gS
	}
	hS = aQ
	hT = 166
	hU = ks
	hV = cd
	goto F
g:
	jm = 0
	Mt = c9
	Mu = jm
	Mv = da
	Mw = jm
	Mx = jm
	My = jm
	Mz = jm
	MA = db
	goto gl
gS:
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = aQ
	WA = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	*(*int32)(unsafe.Add(a, uint32(WA)+8)) = tR
	WB = m.G2
	*(*int32)(unsafe.Add(a, uint32(cd)+72)) = WB + 5029
	h9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h9 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h9 + 1
	if h9 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h9
	if h9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aG:
	tS = 0
	tT = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[15])))
	WD = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[143])))
	WE = m.Env.PyDict_SetItem(m, WC, WD, cd)
	a = m.M
	if !(tS <= WE) {
		I3 = 162
		I4 = tS
		I5 = cd
		goto cz
	}
	tU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < tU {
		goto cJ
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = tV
	if tV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cJ:
	ia = 200
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		I2 = ia
		goto cA
	}
	tW = 0
	tX = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[119])))
	WG = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[76])))
	WH = m.Env.PyDict_SetItem(m, ce, WF, WG)
	a = m.M
	if WH < tW {
		jj = ia
		jk = ce
		jl = tW
		goto G
	}
	tY = 0
	tZ = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[145])))
	WJ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[131])))
	WK = m.Env.PyDict_SetItem(m, ce, WI, WJ)
	a = m.M
	if WK < tY {
		jj = ia
		jk = ce
		jl = tY
		goto G
	}
	t0 = 0
	t1 = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[123])))
	WM = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[146])))
	WN = m.Env.PyDict_SetItem(m, ce, WL, WM)
	a = m.M
	if WN < t0 {
		jj = ia
		jk = ce
		jl = t0
		goto G
	}
	md = 0
	ib = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[147])))
	WP = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[126])))
	WQ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[15])))
	WR = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[148])))
	el = Fn9225(m, ib+778816, WO, md, WP, WQ, WR)
	a = m.M
	if el == md {
		jj = ia
		jk = ce
		jl = md
		goto G
	}
	WS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	WT = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(el)+64)) = me
	t2 = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < t2 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(me))) = t2 + 1
gT:
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = ce
	ic = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ic {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic + 1
	if ic == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aH:
	t3 = 0
	t4 = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[15])))
	WV = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[147])))
	WW = m.Env.PyDict_SetItem(m, WU, WV, el)
	a = m.M
	if t3 <= WW {
		goto gU
	}
	jr = el
	js = 200
	jt = t3
	goto D
G:
	ca = 0
	JM = 1
	JN = ca
	JO = jj
	JP = ca
	JQ = ca
	JR = ca
	JS = ca
	JT = ca
	JU = ca
	JV = ca
	JW = ca
	JX = ca
	JY = ca
	JZ = ca
	J0 = jk
	J1 = ca
	J2 = ca
	J3 = jl
	goto cv
gU:
	t5 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < t5 {
		goto cK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = t6
	if t6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cK:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az != 0 {
		goto gV
	}
	nm = 222
	nn = 0
cL:
	jg = 0
	N8 = 1
	N9 = b
	Oa = jg
	Ob = nm
	Oc = jg
	Od = jg
	Oe = jg
	Of = jg
	Og = nn
	goto fw
aI:
	hR = 0
	MB = az
	MC = hR
	MD = fZ
	ME = hR
	MF = hR
	MG = hR
	MH = hR
	MI = hR
	MJ = nK
	goto gm
cM:
	ji = 0
	I6 = 1
	I7 = ji
	I8 = IK
	I9 = ji
	Ja = ji
	Jb = ji
	Jc = ji
	Jd = IL
	Je = IM
	goto cy
cN:
	IJ = 0
	a9 = Il
	W = b
	aa = Im
	ba = In
	ab = Io
	ac = Ip
	ad = Iq
	ae = Ir
	af = IJ
	ag = Is
	ah = It
	ai = Iu
	aj = Iv
	ak = Iw
	al = Ix
	am = Iy
	an = Iz
	ao = IJ
	ap = IA
	aq = IB
	ar = IC
	as = ID
	at = IE
	au = IF
	av = IG
	aw = IH
	ax = II
	goto b
v:
	Il = ga
	Im = gb
	In = gc
	Io = gd
	Ip = ge
	Iq = gf
	Ir = gg
	Is = gh
	It = gi
	Iu = gj
	Iv = gk
	Iw = gl
	Ix = gm
	Iy = gn
	Iz = gp
	IA = gq
	IB = gr
	IC = gs
	ID = gt
	IE = gu
	IF = gv
	IG = gw
	IH = gx
	II = 0
	goto cN
aJ:
	ga = no
	gb = np
	gc = nq
	gd = nr
	ge = ns
	gf = nt
	gg = nu
	gh = nv
	gi = nw
	gj = nx
	gk = ny
	gl = nz
	gm = nA
	gn = nB
	gp = nC
	gq = nD
	gr = nE
	gs = nF
	gt = nG
	gu = nH
	gv = nI
	gw = nJ
	gx = 0
	goto v
cO:
	no = H0
	np = H1
	nq = H2
	nr = H3
	ns = H4
	nt = H5
	nu = H6
	nv = H7
	nw = H8
	nx = H9
	ny = Ia
	nz = Ib
	nA = Ic
	nB = Id
	nC = Ie
	nD = If
	nE = Ig
	nF = Ih
	nG = Ii
	nH = Ij
	nI = Ik
	nJ = 0
	goto aJ
cP:
	H0 = HG
	H1 = HH
	H2 = HI
	H3 = HJ
	H4 = HK
	H5 = HL
	H6 = HM
	H7 = HN
	H8 = HO
	H9 = HP
	Ia = HQ
	Ib = HR
	Ic = HS
	Id = HT
	Ie = HU
	If = HV
	Ig = HW
	Ih = HX
	Ii = HY
	Ij = HZ
	Ik = 0
	goto cO
cQ:
	HG = Hn
	HH = Ho
	HI = Hp
	HJ = Hq
	HK = Hr
	HL = Hs
	HM = Ht
	HN = Hu
	HO = Hv
	HP = Hw
	HQ = Hx
	HR = Hy
	HS = Hz
	HT = HA
	HU = HB
	HV = HC
	HW = HD
	HX = HE
	HY = HF
	HZ = 0
	goto cP
cR:
	eh = 0
	Hn = He
	Ho = Hf
	Hp = Hg
	Hq = Hh
	Hr = Hi
	Hs = Hj
	Ht = Hk
	Hu = eh
	Hv = eh
	Hw = Hl
	Hx = eh
	Hy = eh
	Hz = eh
	HA = eh
	HB = Hm
	HC = eh
	HD = eh
	HE = eh
	HF = eh
	goto cQ
cS:
	jh = 0
	He = 1
	Hf = jh
	Hg = Hb
	Hh = jh
	Hi = jh
	Hj = jh
	Hk = jh
	Hl = Hc
	Hm = Hd
	goto cR
R:
	bW = 0
	Hn = 1
	Ho = bW
	Hp = k7
	Hq = bW
	Hr = bW
	Hs = bW
	Ht = bW
	Hu = bW
	Hv = bW
	Hw = bW
	Hx = bW
	Hy = bW
	Hz = bW
	HA = bW
	HB = k8
	HC = bW
	HD = bW
	HE = bW
	HF = k9
	goto cQ
gV:
	t7 = 0
	fZ = 222
	t8 = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[119])))
	WY = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[76])))
	WZ = m.Env.PyDict_SetItem(m, az, WX, WY)
	a = m.M
	if WZ < t7 {
		c9 = az
		da = fZ
		db = t7
		goto g
	}
	t9 = 0
	ua = m.G1
	W0 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[130])))
	W1 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[131])))
	W2 = m.Env.PyDict_SetItem(m, az, W0, W1)
	a = m.M
	if W2 < t9 {
		c9 = az
		da = fZ
		db = t9
		goto g
	}
	ub = 0
	uc = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[150])))
	W4 = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[151])))
	W5 = m.Env.PyDict_SetItem(m, az, W3, W4)
	a = m.M
	if W5 < ub {
		c9 = az
		da = fZ
		db = ub
		goto g
	}
	ud = 0
	ue = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[135])))
	W7 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[133])))
	W8 = m.Env.PyDict_SetItem(m, az, W6, W7)
	a = m.M
	if W8 < ud {
		c9 = az
		da = fZ
		db = ud
		goto g
	}
	uf = 0
	ug = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[136])))
	Xa = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[137])))
	Xb = m.Env.PyDict_SetItem(m, az, W9, Xa)
	a = m.M
	if Xb < uf {
		c9 = az
		da = fZ
		db = uf
		goto g
	}
	uh = 0
	ui = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[152])))
	Xd = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[153])))
	Xe = m.Env.PyDict_SetItem(m, az, Xc, Xd)
	a = m.M
	if Xe < uh {
		nK = uh
		goto aI
	}
	uj = 0
	uk = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[123])))
	Xg = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[154])))
	Xh = m.Env.PyDict_SetItem(m, az, Xf, Xg)
	a = m.M
	if Xh < uj {
		nK = uj
		goto aI
	}
	mf = 0
	id = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[121])))
	Xj = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[126])))
	Xk = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[15])))
	Xl = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[155])))
	cf = Fn9225(m, id+778832, Xi, mf, Xj, Xk, Xl)
	a = m.M
	if cf == mf {
		nK = mf
		goto aI
	}
	Xm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	kt = 0
	Xn = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[140])))
	ul = m.Env.PyObject_CallObject(m, Xo, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+56)) = ul
	if ul == kt {
		hS = az
		hT = fZ
		hU = kt
		hV = cf
		goto F
	}
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[111])))
	um = Fn9222(m, Xq)
	a = m.M
	if um == 0 {
		hS = az
		hT = 228
		hU = kt
		hV = cf
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = az
	Xr = *(*int32)(unsafe.Add(a, uint32(cf)+56))
	*(*int32)(unsafe.Add(a, uint32(Xr)+8)) = um
	Xs = m.G2
	*(*int32)(unsafe.Add(a, uint32(cf)+72)) = Xs + 5030
	ie = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ie {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ie + 1
	if ie == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ie
	if ie != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	un = 0
	uo = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[15])))
	Xu = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[121])))
	Xv = m.Env.PyDict_SetItem(m, Xt, Xu, cf)
	a = m.M
	if !(un <= Xv) {
		IK = 222
		IL = un
		IM = cf
		goto cM
	}
	up = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < up {
		goto cT
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uq
	if uq != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
cT:
	ur = 0
	us = 273
	Xw = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[37])))
	hi = Fn9222(m, Xx)
	a = m.M
	if hi == 0 {
		b0 = 0
		O5 = 1
		O6 = b
		O7 = b0
		O8 = us
		O9 = b0
		Pa = b0
		Pb = b0
		Pc = b0
		Pd = b0
		Pe = b0
		Pf = b0
		Pg = b0
		Ph = b0
		Pi = b0
		Pj = b0
		Pk = b0
		Pl = b0
		Pm = ur
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hi
	Xy = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xy
	Xz = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xz
	hj = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hj == 0 {
		jj = us
		jk = hi
		jl = ur
		goto G
	}
	ut = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < ut {
		goto cU
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = uu
	if uu != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
cU:
	uv = 0
	uw = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[15])))
	XB = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[156])))
	XC = m.Env.PyDict_SetItem(m, XA, XB, hj)
	a = m.M
	if !(uv <= XC) {
		jr = hj
		js = 273
		jt = uv
		goto D
	}
	ux = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ux {
		goto cV
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = uy
	if uy != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
cV:
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[156])))
	hk = Fn9222(m, XE)
	a = m.M
	if hk == 0 {
		nm = 275
		nn = 0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hk
	uz = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XF
	XG = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XG
	uA = 275
	em = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if em != 0 {
		goto gW
	}
	uX = hk
	uY = uA
	uZ = 0
gX:
	mg = 0
	Mg = uX
	Mh = mg
	Mi = uY
	Mj = mg
	Mk = mg
	Ml = uZ
	goto gj
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hr
	vd = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X5
	X6 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X6
	e4 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if e4 != 0 {
		goto gZ
	}
	bb = 0
	dM = b1
	dN = bb
	dO = u7
	dP = bb
	dQ = bb
	dR = bb
	dS = en
	dT = bb
	dU = bb
	dV = bb
	dW = bb
	dX = bb
	dY = bb
	dZ = bb
	d0 = hr
	d1 = dL
	d2 = bb
	d3 = bb
	d4 = bb
	d5 = bb
	d6 = bb
	d7 = bb
	d8 = bb
	d9 = cD
j:
	zP = 0
	g = dM
	i = b
	j = dN
	k = dO
	l = dP
	n = dQ
	o = dR
	p = dS
	q = zP
	r = dT
	s = dU
	t = dV
	u = dW
	v = dX
	w = dY
	x = dZ
	y = d0
	z = d1
	A = d2
	B = d3
	C = d4
	D = d5
	E = d6
	F = d7
	G = d8
	H = zP
	I = d9
	goto a
cW:
	aS = 0
	nU = u8
	nV = b
	nW = aS
	nX = u9
	nY = aS
	nZ = aS
	n0 = aS
	n1 = va
	n2 = aS
	n3 = aS
	n4 = aS
	n5 = aS
	n6 = aS
	n7 = aS
	n8 = aS
	n9 = vb
	oa = aS
	ob = aS
	oc = aS
	od = aS
	oe = aS
	of = aS
	og = aS
	oh = aS
	oi = vc
	goto bs
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hp
	u0 = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XX
	XY = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XY
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cD != 0 {
		goto g1
	}
	kv = 0
	Ku = b1
	Kv = kv
	Kw = uW
	Kx = kv
	Ky = kv
	Kz = kv
	KA = en
	KB = hp
	goto gG
gW:
	uB = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < uB {
		goto cX
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = uC
	if uC != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
cX:
	XH = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[156])))
	hl = Fn9222(m, XI)
	a = m.M
	if hl == 0 {
		IK = 276
		IL = 0
		IM = em
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hl
	uD = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XJ
	XK = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XK
	f0 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if f0 == 0 {
		ku = 0
		IN = hl
		IO = ku
		IP = 276
		IQ = ku
		IR = ku
		IS = ku
		IT = em
		goto gR
	}
	uE = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < uE {
		goto cY
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = uF
	if uF != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
cY:
	XL = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XL
	uG = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XM
	XN = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XN
	hm = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hm == 0 {
		cg = 0
		J4 = 1
		J5 = cg
		J6 = 277
		J7 = cg
		J8 = cg
		J9 = cg
		Ka = cg
		Kb = cg
		Kc = cg
		Kd = cg
		Ke = cg
		Kf = cg
		Kg = cg
		Kh = cg
		Ki = em
		Kj = cg
		Kk = f0
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = em
	hn = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if hn == 0 {
		u8 = hm
		u9 = uA
		va = 0
		vb = em
		vc = f0
		goto cW
	}
	uH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < uH {
		goto cZ
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = uI
	if uI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cZ:
	uJ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < uJ {
		goto c0
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = uK
	if uK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
c0:
	uL = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < uL {
		goto c1
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = uM
	if uM != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
c1:
	uN = 0
	uO = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[15])))
	XP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[167])))
	XQ = m.Env.PyDict_SetItem(m, XO, XP, hn)
	a = m.M
	if !(uN <= XQ) {
		Hb = 274
		Hc = uN
		Hd = hn
		goto cS
	}
	uP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < uP {
		goto c2
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = uQ
	if uQ != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
c2:
	uR = 0
	uS = 281
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[156])))
	ho = Fn9222(m, XS)
	a = m.M
	if ho == 0 {
		bN = 0
		Pn = 1
		Po = b
		Pp = bN
		Pq = uS
		Pr = bN
		Ps = bN
		Pt = bN
		Pu = bN
		Pv = bN
		Pw = bN
		Px = bN
		Py = bN
		Pz = bN
		PA = bN
		PB = bN
		PC = bN
		PD = bN
		PE = bN
		PF = uR
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ho
	uT = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XT
	XU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XU
	b1 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if b1 == 0 {
		k7 = uS
		k8 = ho
		k9 = uR
		goto R
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < uU {
		goto c3
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = uV
	if uV != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
c3:
	en = 0
	uW = 282
	XV = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[156])))
	hp = Fn9222(m, XW)
	a = m.M
	if hp != 0 {
		goto g0
	}
	uX = b1
	uY = uW
	uZ = en
	goto gX
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < u1 {
		goto c4
	}
	u2 = u1 + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = u2
	if u2 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
c4:
	u3 = 283
	XZ = m.G1
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[156])))
	hq = Fn9222(m, X0)
	a = m.M
	if hq == 0 {
		aR = 0
		Nt = b1
		Nu = b
		Nv = aR
		Nw = u3
		Nx = aR
		Ny = aR
		Nz = aR
		NA = en
		NB = aR
		NC = aR
		ND = aR
		NE = aR
		NF = aR
		NG = aR
		NH = aR
		NI = aR
		NJ = aR
		NK = aR
		NL = aR
		NM = aR
		NN = aR
		NO = aR
		NP = aR
		NQ = cD
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hq
	u4 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X1
	X2 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X2
	dL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if dL == 0 {
		kw = 0
		Kl = b1
		Km = kw
		Kn = u3
		Ko = kw
		Kp = kw
		Kq = kw
		Kr = en
		Ks = hq
		Kt = cD
		goto gJ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < u5 {
		goto c5
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = u6
	if u6 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
c5:
	u7 = 284
	X3 = m.G1
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[156])))
	hr = Fn9222(m, X4)
	a = m.M
	if hr != 0 {
		goto gY
	}
	u8 = b1
	u9 = u7
	va = en
	vb = dL
	vc = cD
	goto cW
S:
	nm = k6
	nn = 0
	goto cL
c6:
	dk = GI
	dl = b
	dm = GJ
	dn = GK
	do = GL
	dp = GM
	dq = GN
	dr = GO
	ds = GP
	dt = GQ
	du = GR
	dv = GS
	dw = GT
	dx = GU
	dy = GV
	dz = GW
	dA = GX
	dB = GY
	dC = GZ
	dD = G4
	dE = G9
	dF = 0
	dG = Ha
	goto i
c7:
	GI = Go
	GJ = Gp
	GK = Gq
	GL = Gr
	GM = Gs
	GN = Gt
	GO = Gu
	GP = Gv
	GQ = Gw
	GR = Gx
	GS = Gy
	GT = Gz
	GU = GA
	GV = GB
	GW = GC
	GX = GD
	GY = GE
	GZ = GF
	G4 = GG
	G9 = 0
	Ha = GH
	goto c6
c8:
	Go = F5
	Gp = F6
	Gq = F7
	Gr = F8
	Gs = F9
	Gt = Ga
	Gu = Gb
	Gv = Gc
	Gw = Gd
	Gx = Ge
	Gy = Gf
	Gz = Gg
	GA = Gh
	GB = Gi
	GC = Gj
	GD = Gk
	GE = Gl
	GF = Gm
	GG = 0
	GH = Gn
	goto c7
c9:
	bV = 0
	F5 = 1
	F6 = bV
	F7 = F2
	F8 = bV
	F9 = bV
	Ga = bV
	Gb = bV
	Gc = bV
	Gd = bV
	Ge = bV
	Gf = bV
	Gg = bV
	Gh = bV
	Gi = bV
	Gj = bV
	Gk = bV
	Gl = bV
	Gm = F3
	Gn = F4
	goto c8
T:
	bI = 0
	Go = 1
	Gp = bI
	Gq = k3
	Gr = bI
	Gs = bI
	Gt = bI
	Gu = bI
	Gv = bI
	Gw = bI
	Gx = bI
	Gy = bI
	Gz = bI
	GA = bI
	GB = bI
	GC = bI
	GD = bI
	GE = bI
	GF = bI
	GG = k4
	GH = k5
	goto c7
H:
	bH = 0
	HG = 1
	HH = bH
	HI = jd
	HJ = bH
	HK = bH
	HL = bH
	HM = bH
	HN = bH
	HO = bH
	HP = bH
	HQ = bH
	HR = bH
	HS = bH
	HT = bH
	HU = je
	HV = bH
	HW = bH
	HX = bH
	HY = bH
	HZ = jf
	goto cP
U:
	bw = 0
	GI = 1
	GJ = bw
	GK = k0
	GL = bw
	GM = bw
	GN = bw
	GO = bw
	GP = bw
	GQ = bw
	GR = bw
	GS = bw
	GT = bw
	GU = bw
	GV = bw
	GW = bw
	GX = bw
	GY = bw
	GZ = bw
	G4 = bw
	G9 = k1
	Ha = k2
	goto c6
I:
	bv = 0
	H0 = 1
	H1 = bv
	H2 = ja
	H3 = bv
	H4 = bv
	H5 = bv
	H6 = bv
	H7 = bv
	H8 = bv
	H9 = bv
	Ia = bv
	Ib = bv
	Ic = bv
	Id = bv
	Ie = jb
	If = bv
	Ig = bv
	Ih = bv
	Ii = bv
	Ij = bv
	Ik = jc
	goto cO
r:
	f9 = 0
	Oh = 1
	Oi = b
	Oj = f9
	Ok = fF
	Ol = f9
	Om = f9
	On = f9
	Oo = f9
	Op = f9
	Oq = f9
	goto fx
aL:
	bl = 0
	dk = 1
	dl = b
	dm = bl
	dn = mn
	do = bl
	dp = bl
	dq = bl
	dr = bl
	ds = bl
	dt = bl
	du = bl
	dv = bl
	dw = bl
	dx = bl
	dy = bl
	dz = bl
	dA = bl
	dB = bl
	dC = bl
	dD = bl
	dE = bl
	dF = nl
	dG = ep
	goto i
aM:
	bk = 0
	no = 1
	np = bk
	nq = ni
	nr = bk
	ns = bk
	nt = bk
	nu = bk
	nv = bk
	nw = bk
	nx = bk
	ny = bk
	nz = bk
	nA = bk
	nB = bk
	nC = nj
	nD = bk
	nE = bk
	nF = bk
	nG = bk
	nH = bk
	nI = bk
	nJ = nk
	goto aJ
V:
	bj = 0
	dk = 1
	dl = b
	dm = bj
	dn = kX
	do = bj
	dp = bj
	dq = bj
	dr = bj
	ds = bj
	dt = bj
	du = bj
	dv = bj
	dw = bj
	dx = bj
	dy = bj
	dz = bj
	dA = bj
	dB = bj
	dC = bj
	dD = bj
	dE = bj
	dF = kY
	dG = kZ
	goto i
k:
	a8 = 0
	Il = 1
	Im = a8
	In = hy
	Io = a8
	Ip = a8
	Iq = a8
	Ir = a8
	Is = a8
	It = a8
	Iu = a8
	Iv = a8
	Iw = a8
	Ix = a8
	Iy = a8
	Iz = by
	IA = a8
	IB = a8
	IC = a8
	ID = a8
	IE = a8
	IF = a8
	IG = a8
	IH = ck
	II = eT
	goto cN
da:
	F1 = 0
	a9 = FD
	W = b
	aa = FE
	ba = FF
	ab = FG
	ac = FH
	ad = FI
	ae = FJ
	af = FK
	ag = FL
	ah = FM
	ai = FN
	aj = FO
	ak = FP
	al = FQ
	am = FR
	an = F1
	ao = F1
	ap = FS
	aq = FT
	ar = FU
	as = FV
	at = FW
	au = FX
	av = FY
	aw = FZ
	ax = F0
	goto b
l:
	aP = 0
	FD = 1
	FE = aP
	FF = kx
	FG = aP
	FH = aP
	FI = aP
	FJ = aP
	FK = bn
	FL = aP
	FM = aP
	FN = aP
	FO = aP
	FP = aP
	FQ = aP
	FR = aP
	FS = aP
	FT = aP
	FU = aP
	FV = aP
	FW = aP
	FX = aP
	FY = aP
	FZ = aP
	F0 = eS
	goto da
db:
	FC = 0
	a9 = Fe
	W = b
	aa = Ff
	ba = Fg
	ab = Fh
	ac = Fi
	ad = Fj
	ae = Fk
	af = Fl
	ag = Fm
	ah = Fn
	ai = Fo
	aj = Fp
	ak = Fq
	al = Fr
	am = Fs
	an = Ft
	ao = FC
	ap = Fu
	aq = Fv
	ar = Fw
	as = Fx
	at = Fy
	au = Fz
	av = FA
	aw = FB
	ax = FC
	goto b
dc:
	ct = 0
	Fe = E3
	Ff = E4
	Fg = E5
	Fh = E6
	Fi = E7
	Fj = E8
	Fk = E9
	Fl = Fa
	Fm = ct
	Fn = ct
	Fo = Fb
	Fp = Fc
	Fq = ct
	Fr = ct
	Fs = ct
	Ft = Fd
	Fu = ct
	Fv = ct
	Fw = ct
	Fx = ct
	Fy = ct
	Fz = ct
	FA = ct
	FB = ct
	goto db
dd:
	E2 = 0
	a9 = EE
	W = b
	aa = EF
	ba = EG
	ab = EH
	ac = EI
	ad = EJ
	ae = EK
	af = E2
	ag = EL
	ah = EM
	ai = EN
	aj = EO
	ak = EP
	al = EQ
	am = ER
	an = ES
	ao = ET
	ap = EU
	aq = EV
	ar = EW
	as = EX
	at = EY
	au = EZ
	av = E0
	aw = E1
	ax = E2
	goto b
W:
	aO = 0
	EE = 1
	EF = aO
	EG = kU
	EH = aO
	EI = aO
	EJ = aO
	EK = aO
	EL = aO
	EM = aO
	EN = aO
	EO = aO
	EP = aO
	EQ = aO
	ER = aO
	ES = kV
	ET = kW
	EU = aO
	EV = aO
	EW = aO
	EX = aO
	EY = aO
	EZ = aO
	E0 = aO
	E1 = aO
	goto dd
s:
	aF = 0
	a9 = 1
	W = b
	aa = aF
	ba = iA
	ab = aF
	ac = aF
	ad = aF
	ae = aF
	af = bO
	ag = aF
	ah = aF
	ai = aF
	aj = aF
	ak = aF
	al = aF
	am = aF
	an = cX
	ao = fE
	ap = aF
	aq = aF
	ar = aF
	as = aF
	at = aF
	au = aF
	av = aF
	aw = aF
	ax = aF
	goto b
de:
	aN = 0
	jJ = 1
	jK = b
	jL = aN
	jM = iC
	jN = aN
	jO = aN
	jP = aN
	jQ = aN
	jR = aN
	jS = aN
	jT = aN
	jU = aN
	jV = aN
	jW = aN
	jX = aN
	jY = xL
	jZ = aN
	j0 = aN
	j1 = aN
	j2 = aN
	j3 = aN
	j4 = aN
	j5 = aN
	j6 = cY
	j7 = aN
	goto K
aN:
	aE = 0
	a9 = 1
	W = b
	aa = aE
	ba = iC
	ab = aE
	ac = aE
	ad = aE
	ae = aE
	af = cE
	ag = aE
	ah = aE
	ai = aE
	aj = aE
	ak = aE
	al = aE
	am = aE
	an = aE
	ao = nh
	ap = aE
	aq = aE
	ar = aE
	as = aE
	at = aE
	au = aE
	av = aE
	aw = cY
	ax = aE
	goto b
aO:
	f8 = 0
	E3 = 1
	E4 = f8
	E5 = ky
	E6 = f8
	E7 = f8
	E8 = f8
	E9 = f8
	Fa = ng
	Fb = f8
	Fc = f8
	Fd = cZ
	goto dc
m:
	Z = 0
	a9 = 1
	W = b
	aa = Z
	ba = ky
	ab = Z
	ac = Z
	ad = Z
	ae = Z
	af = bz
	ag = Z
	ah = Z
	ai = Z
	aj = Z
	ak = Z
	al = Z
	am = Z
	an = cZ
	ao = Z
	ap = Z
	aq = Z
	ar = Z
	as = Z
	at = Z
	au = Z
	av = Z
	aw = Z
	ax = Z
	goto b
aP:
	i9 = 0
	He = nc
	Hf = nd
	Hg = ne
	Hh = i9
	Hi = i9
	Hj = i9
	Hk = i9
	Hl = i9
	Hm = nf
	goto cR
df:
	nc = 1
	nd = 0
	ne = EC
	nf = ED
	goto aP
dg:
	Y = 0
	a9 = 1
	W = b
	aa = Y
	ba = kz
	ab = Y
	ac = Y
	ad = Y
	ae = Y
	af = eu
	ag = Y
	ah = Y
	ai = Y
	aj = Y
	ak = Y
	al = Y
	am = Y
	an = Y
	ao = Y
	ap = Y
	aq = Y
	ar = Y
	as = Y
	at = Y
	au = Y
	av = Y
	aw = fb
	ax = Y
	goto b
dh:
	EB = 0
	a9 = Eg
	W = b
	aa = Eh
	ba = yu
	ab = Ei
	ac = Ej
	ad = Ek
	ae = El
	af = hA
	ag = Em
	ah = En
	ai = Eo
	aj = Ep
	ak = Eq
	al = Er
	am = Es
	an = c
	ao = EB
	ap = Et
	aq = Eu
	ar = Ev
	as = Ew
	at = Ex
	au = Ey
	av = Ez
	aw = EA
	ax = EB
	goto b
aQ:
	a7 = 0
	Eg = 1
	Eh = a7
	Ei = a7
	Ej = a7
	Ek = a7
	El = a7
	Em = a7
	En = a7
	Eo = a7
	Ep = a7
	Eq = a7
	Er = a7
	Es = a7
	Et = a7
	Eu = a7
	Ev = a7
	Ew = a7
	Ex = a7
	Ey = a7
	Ez = a7
	EA = fc
	goto dh
aR:
	aM = 0
	a9 = 1
	W = b
	aa = aM
	ba = mx
	ab = aM
	ac = aM
	ad = aM
	ae = aM
	af = fd
	ag = aM
	ah = aM
	ai = aM
	aj = aM
	ak = aM
	al = aM
	am = aM
	an = c
	ao = d
	ap = aM
	aq = aM
	ar = aM
	as = aM
	at = aM
	au = aM
	av = aM
	aw = f1
	ax = aM
	goto b
aS:
	a6 = 0
	a9 = 1
	W = b
	aa = a6
	ba = my
	ab = a6
	ac = a6
	ad = a6
	ae = a6
	af = f2
	ag = a6
	ah = a6
	ai = a6
	aj = a6
	ak = a6
	al = a6
	am = a6
	an = c
	ao = d
	ap = a6
	aq = a6
	ar = a6
	as = a6
	at = a6
	au = a6
	av = a6
	aw = fe
	ax = e
	goto b
di:
	bi = 0
	g = f
	i = b
	j = bi
	k = kA
	l = bi
	n = bi
	o = bi
	p = bi
	q = ev
	r = bi
	s = bi
	t = bi
	u = Ef
	v = bi
	w = bi
	x = bi
	y = c
	z = d
	A = bi
	B = bi
	C = bi
	D = bi
	E = bi
	F = bi
	G = bi
	H = ff
	I = e
	goto a
dj:
	bu = 0
	g = f
	i = b
	j = bu
	k = kB
	l = bu
	n = bu
	o = bu
	p = bu
	q = fg
	r = bu
	s = bu
	t = bu
	u = Ee
	v = bu
	w = bu
	x = bu
	y = c
	z = d
	A = bu
	B = bu
	C = bu
	D = bu
	E = bu
	F = bu
	G = h
	H = ew
	I = e
	goto a
dk:
	bG = 0
	g = f
	i = b
	j = bG
	k = kC
	l = bG
	n = bG
	o = bG
	p = bG
	q = ex
	r = bG
	s = bG
	t = bG
	u = bG
	v = Ed
	w = bG
	x = bG
	y = c
	z = d
	A = bG
	B = bG
	C = bG
	D = bG
	E = bG
	F = J
	G = h
	H = fh
	I = e
	goto a
dl:
	bU = 0
	g = f
	i = b
	j = bU
	k = kD
	l = bU
	n = bU
	o = bU
	p = bU
	q = fi
	r = bU
	s = bU
	t = bU
	u = bU
	v = Ec
	w = bU
	x = bU
	y = c
	z = d
	A = bU
	B = bU
	C = bU
	D = bU
	E = K
	F = J
	G = h
	H = ey
	I = e
	goto a
dm:
	b9 = 0
	g = f
	i = b
	j = b9
	k = kE
	l = b9
	n = b9
	o = b9
	p = b9
	q = ez
	r = b9
	s = b9
	t = b9
	u = b9
	v = Eb
	w = b9
	x = b9
	y = c
	z = d
	A = b9
	B = b9
	C = b9
	D = L
	E = K
	F = J
	G = h
	H = fj
	I = e
	goto a
dn:
	cs = 0
	g = f
	i = b
	j = cs
	k = kF
	l = cs
	n = cs
	o = cs
	p = cs
	q = fk
	r = cs
	s = cs
	t = cs
	u = cs
	v = Ea
	w = cs
	x = cs
	y = c
	z = d
	A = cs
	B = cs
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eA
	I = e
	goto a
do:
	cL = 0
	g = f
	i = b
	j = cL
	k = kG
	l = cL
	n = cL
	o = cL
	p = cL
	q = eB
	r = cL
	s = cL
	t = cL
	u = cL
	v = D9
	w = cL
	x = cL
	y = c
	z = d
	A = cL
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = fl
	I = e
	goto a
dp:
	c8 = 0
	g = f
	i = b
	j = c8
	k = kH
	l = c8
	n = c8
	o = c8
	p = c8
	q = fm
	r = c8
	s = c8
	t = c8
	u = c8
	v = D8
	w = c8
	x = c8
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eC
	I = e
	goto a
g2:
	mI = 0
	zQ = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[172])))
	aej = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[173])))
	aek = m.Env.PyDict_SetItem(m, fn, aei, aej)
	a = m.M
	if mI <= aek {
		goto g3
	}
	c3 = 0
	g = f
	i = b
	j = c3
	k = mH
	l = c3
	n = c3
	o = c3
	p = c3
	q = c3
	r = c3
	s = c3
	t = c3
	u = c3
	v = mI
	w = c3
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = fn
	I = e
	goto a
gZ:
	ve = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < ve {
		goto dq
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = vf
	if vf != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
dq:
	vg = 285
	X7 = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[156])))
	hs = Fn9222(m, X8)
	a = m.M
	if hs == 0 {
		aH = 0
		g = b1
		i = b
		j = aH
		k = vg
		l = aH
		n = aH
		o = aH
		p = en
		q = e4
		r = aH
		s = aH
		t = aH
		u = aH
		v = aH
		w = aH
		x = aH
		y = aH
		z = dL
		A = aH
		B = aH
		C = aH
		D = aH
		E = aH
		F = aH
		G = aH
		H = aH
		I = cD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hs
	vh = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X9
	Ya = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ya
	ht = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ht == 0 {
		aT = 0
		g = b1
		i = b
		j = aT
		k = vg
		l = aT
		n = aT
		o = aT
		p = en
		q = e4
		r = aT
		s = aT
		t = aT
		u = aT
		v = aT
		w = aT
		x = aT
		y = hs
		z = dL
		A = aT
		B = aT
		C = aT
		D = aT
		E = aT
		F = aT
		G = aT
		H = aT
		I = cD
		goto a
	}
	vi = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < vi {
		goto dr
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = vj
	if vj != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b1
	hu = m.Env.PyTuple_FromArray(m, b+48, int32(5))
	a = m.M
	if hu == 0 {
		aU = 0
		g = b1
		i = b
		j = aU
		k = 281
		l = aU
		n = aU
		o = aU
		p = en
		q = e4
		r = aU
		s = aU
		t = aU
		u = aU
		v = aU
		w = aU
		x = aU
		y = aU
		z = dL
		A = aU
		B = aU
		C = aU
		D = aU
		E = aU
		F = aU
		G = aU
		H = ht
		I = cD
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < vk {
		goto ds
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = vl
	if vl != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ds:
	vm = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < vm {
		goto dt
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = vn
	if vn != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
dt:
	vo = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vo {
		goto du
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = vp
	if vp != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
du:
	vq = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < vq {
		goto dv
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = vr
	if vr != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dv:
	vs = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < vs {
		goto dw
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = vt
	if vt != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
dw:
	vu = 0
	vv = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[15])))
	Yc = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[176])))
	Yd = m.Env.PyDict_SetItem(m, Yb, Yc, hu)
	a = m.M
	if !(vu <= Yd) {
		Hb = 280
		Hc = vu
		Hd = hu
		goto cS
	}
	vw = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < vw {
		goto dx
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = vx
	if vx != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
dx:
	ig = 289
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		k6 = ig
		goto S
	}
	vy = 0
	vz = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[119])))
	Yf = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[76])))
	Yg = m.Env.PyDict_SetItem(m, cU, Ye, Yf)
	a = m.M
	if Yg < vy {
		k7 = ig
		k8 = cU
		k9 = vy
		goto R
	}
	vA = 0
	vB = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[123])))
	Yi = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[122])))
	Yj = m.Env.PyDict_SetItem(m, cU, Yh, Yi)
	a = m.M
	if Yj < vA {
		k7 = ig
		k8 = cU
		k9 = vA
		goto R
	}
	mh = 0
	ih = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[177])))
	Yl = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[126])))
	Ym = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[15])))
	Yn = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[178])))
	e5 = Fn9225(m, ih+778848, Yk, mh, Yl, Ym, Yn)
	a = m.M
	if e5 == mh {
		k7 = ig
		k8 = cU
		k9 = mh
		goto R
	}
	Yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = cU
	ii = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ii {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ii + 1
	if ii == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ii
	if ii != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aT:
	vC = 0
	vD = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[15])))
	Yq = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[177])))
	Yr = m.Env.PyDict_SetItem(m, Yp, Yq, e5)
	a = m.M
	if Yr < vC {
		F2 = ig
		F3 = vC
		F4 = e5
		goto c9
	}
	vE = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < vE {
		goto dy
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = vF
	if vF != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dy:
	ij = 322
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		k6 = ij
		goto S
	}
	vG = 0
	vH = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[179])))
	Yt = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[116])))
	Yu = m.Env.PyDict_SetItem(m, cV, Ys, Yt)
	a = m.M
	if Yu < vG {
		F2 = ij
		F3 = vG
		F4 = cV
		goto c9
	}
	vI = 0
	vJ = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[123])))
	Yw = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[151])))
	Yx = m.Env.PyDict_SetItem(m, cV, Yv, Yw)
	a = m.M
	if Yx < vI {
		k3 = ij
		k4 = vI
		k5 = cV
		goto T
	}
	mi = 0
	ik = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[180])))
	Yz = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[126])))
	YA = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[15])))
	YB = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[181])))
	e6 = Fn9225(m, ik+778864, Yy, mi, Yz, YA, YB)
	a = m.M
	if e6 == mi {
		k3 = ij
		k4 = mi
		k5 = cV
		goto T
	}
	YC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = cV
	il = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < il {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = il + 1
	if il == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = il
	if il != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aU:
	vK = 0
	vL = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[15])))
	YE = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[180])))
	YF = m.Env.PyDict_SetItem(m, YD, YE, e6)
	a = m.M
	if YF < vK {
		jd = ij
		je = e6
		jf = vK
		goto H
	}
	vM = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < vM {
		goto dz
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = vN
	if vN != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dz:
	hv = 349
	ch = m.Env.PyDict_New(m)
	a = m.M
	if ch == 0 {
		k6 = hv
		goto S
	}
	vO = 0
	vP = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[141])))
	YH = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[182])))
	YI = m.Env.PyDict_SetItem(m, ch, YG, YH)
	a = m.M
	if YI < vO {
		jd = hv
		je = ch
		jf = vO
		goto H
	}
	vQ = 0
	vR = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[152])))
	YK = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[153])))
	YL = m.Env.PyDict_SetItem(m, ch, YJ, YK)
	a = m.M
	if YL < vQ {
		jd = hv
		je = ch
		jf = vQ
		goto H
	}
	vS = 0
	vT = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[123])))
	YN = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[116])))
	YO = m.Env.PyDict_SetItem(m, ch, YM, YN)
	a = m.M
	if YO < vS {
		jd = hv
		je = ch
		jf = vS
		goto H
	}
	mj = 0
	im = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[183])))
	YQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[126])))
	YR = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[15])))
	YS = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[184])))
	eo = Fn9225(m, im+778880, YP, mj, YQ, YR, YS)
	a = m.M
	if eo == mj {
		jd = hv
		je = ch
		jf = mj
		goto H
	}
	YT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	YU = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(YU)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(eo)+64)) = mk
	vU = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < vU {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = vU + 1
g4:
	*(*int32)(unsafe.Add(a, uint32(eo)+76)) = ch
	in = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < in {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = in + 1
	if in == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aV:
	vV = 0
	vW = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[15])))
	YW = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[183])))
	YX = m.Env.PyDict_SetItem(m, YV, YW, eo)
	a = m.M
	if YX < vV {
		k3 = hv
		k4 = vV
		k5 = eo
		goto T
	}
	vX = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < vX {
		goto dA
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = vY
	if vY != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
dA:
	hw = 369
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		k6 = hw
		goto S
	}
	vZ = 0
	v0 = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[119])))
	YZ = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[76])))
	Y0 = m.Env.PyDict_SetItem(m, ci, YY, YZ)
	a = m.M
	if Y0 < vZ {
		k3 = hw
		k4 = vZ
		k5 = ci
		goto T
	}
	v1 = 0
	v2 = m.G1
	Y1 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[152])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[116])))
	Y3 = m.Env.PyDict_SetItem(m, ci, Y1, Y2)
	a = m.M
	if Y3 < v1 {
		k0 = hw
		k1 = v1
		k2 = ci
		goto U
	}
	v3 = 0
	v4 = m.G1
	Y4 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[123])))
	Y5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[116])))
	Y6 = m.Env.PyDict_SetItem(m, ci, Y4, Y5)
	a = m.M
	if Y6 < v3 {
		k0 = hw
		k1 = v3
		k2 = ci
		goto U
	}
	ml = 0
	io = m.G1
	Y7 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[186])))
	Y8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[126])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[15])))
	Za = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[187])))
	e7 = Fn9225(m, io+778896, Y7, ml, Y8, Y9, Za)
	a = m.M
	if e7 == ml {
		k0 = hw
		k1 = ml
		k2 = ci
		goto U
	}
	Zb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = ci
	ip = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ip {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip + 1
	if ip == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aW:
	v5 = 0
	v6 = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[15])))
	Zd = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[186])))
	Ze = m.Env.PyDict_SetItem(m, Zc, Zd, e7)
	a = m.M
	if Ze < v5 {
		ja = hw
		jb = e7
		jc = v5
		goto I
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < v7 {
		goto dB
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = v8
	if v8 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dB:
	hx = 398
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		fF = hx
		goto r
	}
	v9 = 0
	wa = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[188])))
	Zg = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[189])))
	Zh = m.Env.PyDict_SetItem(m, cj, Zf, Zg)
	a = m.M
	if Zh < v9 {
		ja = hx
		jb = cj
		jc = v9
		goto I
	}
	wb = 0
	wc = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[152])))
	Zj = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[116])))
	Zk = m.Env.PyDict_SetItem(m, cj, Zi, Zj)
	a = m.M
	if Zk < wb {
		ja = hx
		jb = cj
		jc = wb
		goto I
	}
	wd = 0
	we = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[123])))
	Zm = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[116])))
	Zn = m.Env.PyDict_SetItem(m, cj, Zl, Zm)
	a = m.M
	if Zn < wd {
		ja = hx
		jb = cj
		jc = wd
		goto I
	}
	mm = 0
	iq = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[190])))
	Zp = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[126])))
	Zq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[15])))
	Zr = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[191])))
	e8 = Fn9225(m, iq+778912, Zo, mm, Zp, Zq, Zr)
	a = m.M
	if e8 == mm {
		ja = hx
		jb = cj
		jc = mm
		goto I
	}
	Zs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+76)) = cj
	ir = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ir {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ir + 1
	if ir == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aX:
	wf = 0
	wg = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[15])))
	Zu = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[190])))
	Zv = m.Env.PyDict_SetItem(m, Zt, Zu, e8)
	a = m.M
	if Zv < wf {
		k0 = hx
		k1 = wf
		k2 = e8
		goto U
	}
	wh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < wh {
		goto dC
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = wi
	if wi != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dC:
	mn = 416
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		fF = mn
		goto r
	}
	wj = 0
	wk = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[128])))
	Zx = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[192])))
	Zy = m.Env.PyDict_SetItem(m, ep, Zw, Zx)
	a = m.M
	if Zy < wj {
		nl = wj
		goto aL
	}
	wl = 0
	wm = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[123])))
	ZA = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[116])))
	ZB = m.Env.PyDict_SetItem(m, ep, Zz, ZA)
	a = m.M
	if ZB < wl {
		nl = wl
		goto aL
	}
	mo = 0
	is = m.G1
	ZC = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[193])))
	ZD = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[126])))
	ZE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[15])))
	ZF = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[194])))
	e9 = Fn9225(m, is+778928, ZC, mo, ZD, ZE, ZF)
	a = m.M
	if e9 == mo {
		nl = mo
		goto aL
	}
	ZG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+76)) = ep
	it = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < it {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = it + 1
	if it == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = it
	if it != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aY:
	wn = 0
	wo = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[15])))
	ZI = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[193])))
	ZJ = m.Env.PyDict_SetItem(m, ZH, ZI, e9)
	a = m.M
	if ZJ < wn {
		ni = mn
		nj = e9
		nk = wn
		goto aM
	}
	wp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wp {
		goto dD
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wq
	if wq != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dD:
	iu = 428
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		fF = iu
		goto r
	}
	wr = 0
	ws = m.G1
	ZK = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[141])))
	ZL = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[114])))
	ZM = m.Env.PyDict_SetItem(m, cW, ZK, ZL)
	a = m.M
	if ZM < wr {
		ni = iu
		nj = cW
		nk = wr
		goto aM
	}
	wt = 0
	wu = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[123])))
	ZO = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[137])))
	ZP = m.Env.PyDict_SetItem(m, cW, ZN, ZO)
	a = m.M
	if ZP < wt {
		ni = iu
		nj = cW
		nk = wt
		goto aM
	}
	wv = 0
	iv = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[195])))
	ZR = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[126])))
	ZS = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[15])))
	ZT = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[196])))
	fa = Fn9225(m, iv+778944, ZQ, wv, ZR, ZS, ZT)
	a = m.M
	if fa == 0 {
		bc = 0
		no = 1
		np = bc
		nq = iu
		nr = bc
		ns = bc
		nt = bc
		nu = bc
		nv = bc
		nw = bc
		nx = bc
		ny = bc
		nz = bc
		nA = bc
		nB = bc
		nC = cW
		nD = bc
		nE = bc
		nF = bc
		nG = bc
		nH = bc
		nI = bc
		nJ = wv
		goto aJ
	}
	ZU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+76)) = cW
	iw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iw + 1
	if iw == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = iw
	if iw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aZ:
	ww = 0
	wx = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[15])))
	ZW = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[195])))
	ZX = m.Env.PyDict_SetItem(m, ZV, ZW, fa)
	a = m.M
	if ZX < ww {
		kX = iu
		kY = ww
		kZ = fa
		goto V
	}
	wy = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < wy {
		goto dE
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = wz
	if wz != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dE:
	hy = 432
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		fF = hy
		goto r
	}
	wA = 0
	ZY = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[145])))
	Z0 = m.G11
	Z1 = m.Env.PyDict_SetItem(m, ck, ZZ, Z0)
	a = m.M
	if Z1 < wA {
		kX = hy
		kY = wA
		kZ = ck
		goto V
	}
	mp = 0
	Z2 = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(Z2)+uint32(_consts[135])))
	Z4 = m.G5
	Z5 = m.Env.PyDict_SetItem(m, ck, Z3, Z4)
	a = m.M
	if Z5 < mp {
		kX = hy
		kY = mp
		kZ = ck
		goto V
	}
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		kX = hy
		kY = mp
		kZ = ck
		goto V
	}
	wB = 0
	wC = m.G1
	Z6 = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[119])))
	Z7 = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[76])))
	Z8 = m.Env.PyDict_SetItem(m, by, Z6, Z7)
	a = m.M
	if Z8 < wB {
		eT = wB
		goto k
	}
	wD = 0
	wE = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[130])))
	aaa = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[131])))
	aab = m.Env.PyDict_SetItem(m, by, Z9, aaa)
	a = m.M
	if aab < wD {
		eT = wD
		goto k
	}
	wF = 0
	wG = m.G1
	aac = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[150])))
	aad = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[151])))
	aae = m.Env.PyDict_SetItem(m, by, aac, aad)
	a = m.M
	if aae < wF {
		eT = wF
		goto k
	}
	wH = 0
	wI = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[136])))
	aag = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[137])))
	aah = m.Env.PyDict_SetItem(m, by, aaf, aag)
	a = m.M
	if aah < wH {
		eT = wH
		goto k
	}
	wJ = 0
	wK = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[145])))
	aaj = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[131])))
	aak = m.Env.PyDict_SetItem(m, by, aai, aaj)
	a = m.M
	if aak < wJ {
		eT = wJ
		goto k
	}
	wL = 0
	wM = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[135])))
	aam = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[133])))
	aan = m.Env.PyDict_SetItem(m, by, aal, aam)
	a = m.M
	if aan < wL {
		eT = wL
		goto k
	}
	wN = 0
	wO = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[152])))
	aap = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[116])))
	aaq = m.Env.PyDict_SetItem(m, by, aao, aap)
	a = m.M
	if aaq < wN {
		eT = wN
		goto k
	}
	wP = 0
	wQ = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[123])))
	aas = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[154])))
	aat = m.Env.PyDict_SetItem(m, by, aar, aas)
	a = m.M
	if aat < wP {
		eT = wP
		goto k
	}
	mq = 0
	ix = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[197])))
	aav = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[126])))
	aaw = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[15])))
	aax = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[198])))
	eq = Fn9225(m, ix+778960, aau, mq, aav, aaw, aax)
	a = m.M
	if eq == mq {
		eT = mq
		goto k
	}
	aay = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+68)) = ck
	wR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wR {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = wR + 1
g5:
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = by
	wS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wS {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = wS + 1
g6:
	wT = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < wT {
		goto dF
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = wU
	if wU != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
dF:
	wV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wV {
		goto dG
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = wW
	if wW != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dG:
	wX = 0
	wY = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[15])))
	aaA = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[197])))
	aaB = m.Env.PyDict_SetItem(m, aaz, aaA, eq)
	a = m.M
	if !(wX <= aaB) {
		aI = 0
		FD = 1
		FE = aI
		FF = hy
		FG = aI
		FH = aI
		FI = aI
		FJ = aI
		FK = eq
		FL = aI
		FM = aI
		FN = aI
		FO = aI
		FP = aI
		FQ = aI
		FR = aI
		FS = aI
		FT = aI
		FU = aI
		FV = aI
		FW = aI
		FX = aI
		FY = aI
		FZ = wX
		F0 = aI
		goto da
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < wZ {
		goto dH
	}
	w0 = wZ + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = w0
	if w0 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dH:
	kx = 551
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		fF = kx
		goto r
	}
	w1 = 0
	w2 = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[141])))
	aaD = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[114])))
	aaE = m.Env.PyDict_SetItem(m, bn, aaC, aaD)
	a = m.M
	if aaE < w1 {
		eS = w1
		goto l
	}
	w3 = 0
	w4 = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[130])))
	aaG = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[131])))
	aaH = m.Env.PyDict_SetItem(m, bn, aaF, aaG)
	a = m.M
	if aaH < w3 {
		eS = w3
		goto l
	}
	w5 = 0
	w6 = m.G1
	aaI = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[150])))
	aaJ = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[151])))
	aaK = m.Env.PyDict_SetItem(m, bn, aaI, aaJ)
	a = m.M
	if aaK < w5 {
		eS = w5
		goto l
	}
	w7 = 0
	w8 = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[135])))
	aaM = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[133])))
	aaN = m.Env.PyDict_SetItem(m, bn, aaL, aaM)
	a = m.M
	if aaN < w7 {
		eS = w7
		goto l
	}
	w9 = 0
	xa = m.G1
	aaO = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[136])))
	aaP = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[137])))
	aaQ = m.Env.PyDict_SetItem(m, bn, aaO, aaP)
	a = m.M
	if aaQ < w9 {
		eS = w9
		goto l
	}
	xb = 0
	xc = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[152])))
	aaS = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[153])))
	aaT = m.Env.PyDict_SetItem(m, bn, aaR, aaS)
	a = m.M
	if aaT < xb {
		eS = xb
		goto l
	}
	xd = 0
	xe = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[119])))
	aaV = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[120])))
	aaW = m.Env.PyDict_SetItem(m, bn, aaU, aaV)
	a = m.M
	if aaW < xd {
		eS = xd
		goto l
	}
	xf = 0
	xg = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[123])))
	aaY = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[154])))
	aaZ = m.Env.PyDict_SetItem(m, bn, aaX, aaY)
	a = m.M
	if aaZ < xf {
		eS = xf
		goto l
	}
	mr = 0
	iy = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[199])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[126])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[15])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[200])))
	cl = Fn9225(m, iy+778976, aa0, mr, aa1, aa2, aa3)
	a = m.M
	if cl == mr {
		eS = mr
		goto l
	}
	aa4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	ms = 0
	aa5 = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[140])))
	xh = m.Env.PyObject_CallObject(m, aa6, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+56)) = xh
	if xh == 0 {
		hz = 0
		E3 = 1
		E4 = hz
		E5 = kx
		E6 = hz
		E7 = hz
		E8 = hz
		E9 = hz
		Fa = bn
		Fb = hz
		Fc = ms
		Fd = cl
		goto dc
	}
	aa7 = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[111])))
	xi = Fn9222(m, aa8)
	a = m.M
	if xi == 0 {
		aA = 0
		a9 = 1
		W = b
		aa = aA
		ba = 557
		ab = aA
		ac = aA
		ad = aA
		ae = aA
		af = bn
		ag = aA
		ah = aA
		ai = aA
		aj = ms
		ak = aA
		al = aA
		am = aA
		an = cl
		ao = aA
		ap = aA
		aq = aA
		ar = aA
		as = aA
		at = aA
		au = aA
		av = aA
		aw = aA
		ax = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = bn
	aa9 = *(*int32)(unsafe.Add(a, uint32(cl)+56))
	*(*int32)(unsafe.Add(a, uint32(aa9)+8)) = xi
	aba = m.G2
	*(*int32)(unsafe.Add(a, uint32(cl)+72)) = aba + 5031
	iz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iz {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iz + 1
	if iz == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iz
	if iz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a0:
	xj = 0
	xk = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[15])))
	abc = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[199])))
	abd = m.Env.PyDict_SetItem(m, abb, abc, cl)
	a = m.M
	if abd < xj {
		kU = kx
		kV = cl
		kW = xj
		goto W
	}
	xl = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xl {
		goto dI
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xm
	if xm != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dI:
	iA = 601
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		fF = iA
		goto r
	}
	mt = 0
	abe = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[135])))
	abg = m.G5
	abh = m.Env.PyDict_SetItem(m, cX, abf, abg)
	a = m.M
	if abh < mt {
		kU = iA
		kV = cX
		kW = mt
		goto W
	}
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		kU = iA
		kV = cX
		kW = mt
		goto W
	}
	xn = 0
	xo = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[141])))
	abj = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[182])))
	abk = m.Env.PyDict_SetItem(m, bO, abi, abj)
	a = m.M
	if abk < xn {
		fE = xn
		goto s
	}
	xp = 0
	xq = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[130])))
	abm = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[131])))
	abn = m.Env.PyDict_SetItem(m, bO, abl, abm)
	a = m.M
	if abn < xp {
		fE = xp
		goto s
	}
	xr = 0
	xs = m.G1
	abo = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[150])))
	abp = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[151])))
	abq = m.Env.PyDict_SetItem(m, bO, abo, abp)
	a = m.M
	if abq < xr {
		fE = xr
		goto s
	}
	xt = 0
	xu = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[136])))
	abs = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[137])))
	abt = m.Env.PyDict_SetItem(m, bO, abr, abs)
	a = m.M
	if abt < xt {
		fE = xt
		goto s
	}
	xv = 0
	xw = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[135])))
	abv = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[133])))
	abw = m.Env.PyDict_SetItem(m, bO, abu, abv)
	a = m.M
	if abw < xv {
		fE = xv
		goto s
	}
	xx = 0
	xy = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[152])))
	aby = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[116])))
	abz = m.Env.PyDict_SetItem(m, bO, abx, aby)
	a = m.M
	if abz < xx {
		fE = xx
		goto s
	}
	xz = 0
	xA = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[123])))
	abB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[154])))
	abC = m.Env.PyDict_SetItem(m, bO, abA, abB)
	a = m.M
	if abC < xz {
		fE = xz
		goto s
	}
	mu = 0
	iB = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[201])))
	abE = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[126])))
	abF = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[15])))
	abG = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[202])))
	er = Fn9225(m, iB+778992, abD, mu, abE, abF, abG)
	a = m.M
	if er == mu {
		fE = mu
		goto s
	}
	abH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+68)) = cX
	xB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xB {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = xB + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = bO
	xC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xC {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = xC + 1
g8:
	xD = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < xD {
		goto dJ
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = xE
	if xE != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dJ:
	xF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xF {
		goto dK
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xG
	if xG != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dK:
	xH = 0
	xI = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[15])))
	abJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[201])))
	abK = m.Env.PyDict_SetItem(m, abI, abJ, er)
	a = m.M
	if !(xH <= abK) {
		aJ = 0
		jJ = 1
		jK = b
		jL = aJ
		jM = iA
		jN = aJ
		jO = aJ
		jP = aJ
		jQ = aJ
		jR = aJ
		jS = aJ
		jT = aJ
		jU = aJ
		jV = aJ
		jW = aJ
		jX = aJ
		jY = xH
		jZ = aJ
		j0 = aJ
		j1 = aJ
		j2 = aJ
		j3 = aJ
		j4 = aJ
		j5 = aJ
		j6 = er
		j7 = aJ
		goto K
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < xJ {
		goto dL
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = xK
	if xK != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
dL:
	iC = 655
	cY = m.Env.PyDict_New(m)
	a = m.M
	if cY == 0 {
		fF = iC
		goto r
	}
	xL = 0
	abL = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(abL)+uint32(_consts[119])))
	abN = m.G5
	abO = m.Env.PyDict_SetItem(m, cY, abM, abN)
	a = m.M
	if abO < xL {
		goto de
	}
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		goto de
	}
	xM = 0
	xN = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[40])))
	abQ = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[203])))
	abR = m.Env.PyDict_SetItem(m, cE, abP, abQ)
	a = m.M
	if abR < xM {
		nh = xM
		goto aN
	}
	xO = 0
	xP = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[119])))
	abT = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[120])))
	abU = m.Env.PyDict_SetItem(m, cE, abS, abT)
	a = m.M
	if abU < xO {
		nh = xO
		goto aN
	}
	xQ = 0
	xR = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[123])))
	abW = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[122])))
	abX = m.Env.PyDict_SetItem(m, cE, abV, abW)
	a = m.M
	if abX < xQ {
		nh = xQ
		goto aN
	}
	xS = 0
	iD = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[204])))
	abZ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[126])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[15])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[205])))
	es = Fn9225(m, iD+779008, abY, xS, abZ, ab0, ab1)
	a = m.M
	if es == 0 {
		aV = 0
		Fe = 1
		Ff = aV
		Fg = iC
		Fh = aV
		Fi = aV
		Fj = aV
		Fk = aV
		Fl = cE
		Fm = aV
		Fn = aV
		Fo = aV
		Fp = aV
		Fq = aV
		Fr = aV
		Fs = aV
		Ft = xS
		Fu = aV
		Fv = aV
		Fw = aV
		Fx = aV
		Fy = aV
		Fz = aV
		FA = aV
		FB = cY
		goto db
	}
	ab2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+68)) = cY
	xT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < xT {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = xT + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(es)+76)) = cE
	xU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xU {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = xU + 1
ha:
	xV = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < xV {
		goto dM
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = xW
	if xW != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dM:
	xX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < xX {
		goto dN
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = xY
	if xY != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dN:
	xZ = 0
	x0 = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[15])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[204])))
	ab5 = m.Env.PyDict_SetItem(m, ab3, ab4, es)
	a = m.M
	if !(xZ <= ab5) {
		X = 0
		a9 = 1
		W = b
		aa = X
		ba = iC
		ab = X
		ac = X
		ad = X
		ae = X
		af = xZ
		ag = X
		ah = X
		ai = X
		aj = X
		ak = X
		al = X
		am = X
		an = es
		ao = X
		ap = X
		aq = X
		ar = X
		as = X
		at = X
		au = X
		av = X
		aw = X
		ax = X
		goto b
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < x1 {
		goto dO
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = x2
	if x2 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
dO:
	ky = 681
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		fF = ky
		goto r
	}
	x3 = 0
	ab6 = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[145])))
	ab8 = m.G11
	ab9 = m.Env.PyDict_SetItem(m, cZ, ab7, ab8)
	a = m.M
	if ab9 < x3 {
		ng = x3
		goto aO
	}
	mv = 0
	aca = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[135])))
	acc = m.G5
	acd = m.Env.PyDict_SetItem(m, cZ, acb, acc)
	a = m.M
	if acd < mv {
		ng = mv
		goto aO
	}
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		ng = mv
		goto aO
	}
	x4 = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[119])))
	acf = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[76])))
	acg = m.Env.PyDict_SetItem(m, bz, ace, acf)
	a = m.M
	if acg < 0 {
		goto m
	}
	x5 = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[130])))
	aci = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[131])))
	acj = m.Env.PyDict_SetItem(m, bz, ach, aci)
	a = m.M
	if acj < 0 {
		goto m
	}
	x6 = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[150])))
	acl = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[151])))
	acm = m.Env.PyDict_SetItem(m, bz, ack, acl)
	a = m.M
	if acm < 0 {
		goto m
	}
	x7 = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[136])))
	aco = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[137])))
	acp = m.Env.PyDict_SetItem(m, bz, acn, aco)
	a = m.M
	if acp < 0 {
		goto m
	}
	x8 = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[145])))
	acr = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[131])))
	acs = m.Env.PyDict_SetItem(m, bz, acq, acr)
	a = m.M
	if acs < 0 {
		goto m
	}
	x9 = m.G1
	act = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[135])))
	acu = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[133])))
	acv = m.Env.PyDict_SetItem(m, bz, act, acu)
	a = m.M
	if acv < 0 {
		goto m
	}
	ya = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[152])))
	acx = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[116])))
	acy = m.Env.PyDict_SetItem(m, bz, acw, acx)
	a = m.M
	if acy < 0 {
		goto m
	}
	yb = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[123])))
	acA = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[154])))
	acB = m.Env.PyDict_SetItem(m, bz, acz, acA)
	a = m.M
	if acB < 0 {
		goto m
	}
	iE = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[206])))
	yc = 0
	acD = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[126])))
	acE = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[15])))
	acF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[207])))
	et = Fn9225(m, iE+779024, acC, yc, acD, acE, acF)
	a = m.M
	if et == yc {
		goto m
	}
	acG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+68)) = cZ
	yd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yd {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yd + 1
hb:
	*(*int32)(unsafe.Add(a, uint32(et)+76)) = bz
	ye = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ye {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ye + 1
hc:
	yf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < yf {
		goto dP
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = yg
	if yg != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dP:
	yh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < yh {
		goto dQ
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = yi
	if yi != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dQ:
	yj = 0
	yk = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[15])))
	acI = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[206])))
	acJ = m.Env.PyDict_SetItem(m, acH, acI, et)
	a = m.M
	if !(yj <= acJ) {
		aW = 0
		ga = 1
		gb = aW
		gc = ky
		gd = aW
		ge = aW
		gf = aW
		gg = aW
		gh = aW
		gi = aW
		gj = aW
		gk = aW
		gl = aW
		gm = aW
		gn = aW
		gp = yj
		gq = aW
		gr = aW
		gs = aW
		gt = aW
		gu = aW
		gv = aW
		gw = aW
		gx = et
		goto v
	}
	yl = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < yl {
		goto dR
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ym
	if ym != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
dR:
	mw = 0
	kz = 775
	acK = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(acK)+uint32(_consts[45])))
	fb = Fn9222(m, acL)
	a = m.M
	if fb == mw {
		EC = kz
		ED = mw
		goto df
	}
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		aX = 0
		ga = 1
		gb = aX
		gc = kz
		gd = aX
		ge = aX
		gf = aX
		gg = aX
		gh = aX
		gi = aX
		gj = aX
		gk = aX
		gl = aX
		gm = aX
		gn = aX
		gp = mw
		gq = aX
		gr = aX
		gs = aX
		gt = aX
		gu = aX
		gv = aX
		gw = aX
		gx = fb
		goto v
	}
	yn = 0
	yo = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[172])))
	acN = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[173])))
	acO = m.Env.PyDict_SetItem(m, eu, acM, acN)
	a = m.M
	if !(yn <= acO) {
		aB = 0
		a9 = 1
		W = b
		aa = aB
		ba = kz
		ab = aB
		ac = aB
		ad = aB
		ae = aB
		af = eu
		ag = aB
		ah = aB
		ai = aB
		aj = aB
		ak = aB
		al = aB
		am = aB
		an = yn
		ao = aB
		ap = aB
		aq = aB
		ar = aB
		as = aB
		at = aB
		au = aB
		av = aB
		aw = fb
		ax = aB
		goto b
	}
	yp = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[208])))
	acQ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[209])))
	acR = m.Env.PyDict_SetItem(m, eu, acP, acQ)
	a = m.M
	if acR < 0 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	c = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if c == 0 {
		goto dg
	}
	yq = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < yq {
		goto dS
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = yr
	if yr != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dS:
	ys = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ys {
		goto dT
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = yt
	if yt != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dT:
	yu = 776
	acS = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(acS)+uint32(_consts[34])))
	hA = Fn9222(m, acT)
	a = m.M
	if hA == 0 {
		EC = yu
		ED = c
		goto df
	}
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		aK = 0
		Eg = 1
		Eh = aK
		Ei = aK
		Ej = aK
		Ek = aK
		El = aK
		Em = aK
		En = aK
		Eo = aK
		Ep = aK
		Eq = aK
		Er = aK
		Es = aK
		Et = aK
		Eu = aK
		Ev = aK
		Ew = aK
		Ex = aK
		Ey = aK
		Ez = aK
		EA = aK
		goto dh
	}
	yv = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[172])))
	acV = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[173])))
	acW = m.Env.PyDict_SetItem(m, fc, acU, acV)
	a = m.M
	if acW < 0 {
		goto aQ
	}
	yw = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[208])))
	acY = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[210])))
	acZ = m.Env.PyDict_SetItem(m, fc, acX, acY)
	a = m.M
	if acZ < 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	d = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d == 0 {
		goto aQ
	}
	yx = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < yx {
		goto dU
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = yy
	if yy != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
dU:
	yz = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < yz {
		goto dV
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = yA
	if yA != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dV:
	mx = 777
	ac0 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[33])))
	f1 = Fn9222(m, ac1)
	a = m.M
	if f1 == 0 {
		kU = mx
		kV = c
		kW = d
		goto W
	}
	fd = m.Env.PyDict_New(m)
	a = m.M
	if fd == 0 {
		aY = 0
		EE = 1
		EF = aY
		EG = mx
		EH = aY
		EI = aY
		EJ = aY
		EK = aY
		EL = aY
		EM = aY
		EN = aY
		EO = aY
		EP = aY
		EQ = aY
		ER = aY
		ES = c
		ET = d
		EU = aY
		EV = aY
		EW = aY
		EX = aY
		EY = aY
		EZ = aY
		E0 = aY
		E1 = f1
		goto dd
	}
	yB = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[172])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[173])))
	ac4 = m.Env.PyDict_SetItem(m, fd, ac2, ac3)
	a = m.M
	if ac4 < 0 {
		goto aR
	}
	yC = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[208])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[33])))
	ac7 = m.Env.PyDict_SetItem(m, fd, ac5, ac6)
	a = m.M
	if ac7 < 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	e = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if e == 0 {
		goto aR
	}
	yD = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < yD {
		goto dW
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = yE
	if yE != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
dW:
	yF = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < yF {
		goto dX
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = yG
	if yG != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dX:
	my = 778
	ac8 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[35])))
	f2 = Fn9222(m, ac9)
	a = m.M
	if f2 == 0 {
		aC = 0
		a9 = 1
		W = b
		aa = aC
		ba = my
		ab = aC
		ac = aC
		ad = aC
		ae = aC
		af = aC
		ag = aC
		ah = aC
		ai = aC
		aj = aC
		ak = aC
		al = aC
		am = aC
		an = c
		ao = d
		ap = aC
		aq = aC
		ar = aC
		as = aC
		at = aC
		au = aC
		av = aC
		aw = aC
		ax = e
		goto b
	}
	fe = m.Env.PyDict_New(m)
	a = m.M
	if fe == 0 {
		aL = 0
		a9 = 1
		W = b
		aa = aL
		ba = my
		ab = aL
		ac = aL
		ad = aL
		ae = aL
		af = f2
		ag = aL
		ah = aL
		ai = aL
		aj = aL
		ak = aL
		al = aL
		am = aL
		an = c
		ao = d
		ap = aL
		aq = aL
		ar = aL
		as = aL
		at = aL
		au = aL
		av = aL
		aw = aL
		ax = e
		goto b
	}
	yH = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[172])))
	adb = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[173])))
	adc = m.Env.PyDict_SetItem(m, fe, ada, adb)
	a = m.M
	if adc < 0 {
		goto aS
	}
	yI = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[208])))
	ade = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[35])))
	adf = m.Env.PyDict_SetItem(m, fe, add, ade)
	a = m.M
	if adf < 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2
	f = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if f == 0 {
		goto aS
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < yJ {
		goto dY
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = yK
	if yK != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
dY:
	yL = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < yL {
		goto dZ
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = yM
	if yM != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dZ:
	yN = 0
	kA = 779
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[36])))
	ff = Fn9222(m, adh)
	a = m.M
	if ff == 0 {
		bd = 0
		dM = f
		dN = bd
		dO = kA
		dP = bd
		dQ = bd
		dR = bd
		dS = bd
		dT = bd
		dU = bd
		dV = bd
		dW = yN
		dX = bd
		dY = bd
		dZ = bd
		d0 = c
		d1 = d
		d2 = bd
		d3 = bd
		d4 = bd
		d5 = bd
		d6 = bd
		d7 = bd
		d8 = bd
		d9 = e
		goto j
	}
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		aZ = 0
		g = f
		i = b
		j = aZ
		k = kA
		l = aZ
		n = aZ
		o = aZ
		p = aZ
		q = aZ
		r = aZ
		s = aZ
		t = aZ
		u = yN
		v = aZ
		w = aZ
		x = aZ
		y = c
		z = d
		A = aZ
		B = aZ
		C = aZ
		D = aZ
		E = aZ
		F = aZ
		G = aZ
		H = ff
		I = e
		goto a
	}
	yO = 0
	yP = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[172])))
	adj = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[211])))
	adk = m.Env.PyDict_SetItem(m, ev, adi, adj)
	a = m.M
	if adk < yO {
		Ef = yO
		goto di
	}
	mz = 0
	yQ = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[208])))
	adm = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[212])))
	adn = m.Env.PyDict_SetItem(m, ev, adl, adm)
	a = m.M
	if adn < mz {
		Ef = mz
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ff
	h = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if h == 0 {
		be = 0
		g = f
		i = b
		j = be
		k = kA
		l = be
		n = be
		o = be
		p = be
		q = ev
		r = be
		s = be
		t = be
		u = mz
		v = be
		w = be
		x = be
		y = c
		z = d
		A = be
		B = be
		C = be
		D = be
		E = be
		F = be
		G = be
		H = ff
		I = e
		goto a
	}
	yR = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < yR {
		goto d0
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = yS
	if yS != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
d0:
	yT = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < yT {
		goto d1
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = yU
	if yU != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
d1:
	yV = 0
	kB = 780
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[42])))
	fg = Fn9222(m, adp)
	a = m.M
	if fg == 0 {
		bo = 0
		dM = f
		dN = bo
		dO = kB
		dP = bo
		dQ = bo
		dR = bo
		dS = bo
		dT = bo
		dU = bo
		dV = bo
		dW = yV
		dX = bo
		dY = bo
		dZ = bo
		d0 = c
		d1 = d
		d2 = bo
		d3 = bo
		d4 = bo
		d5 = bo
		d6 = bo
		d7 = bo
		d8 = h
		d9 = e
		goto j
	}
	ew = m.Env.PyDict_New(m)
	a = m.M
	if ew == 0 {
		bf = 0
		g = f
		i = b
		j = bf
		k = kB
		l = bf
		n = bf
		o = bf
		p = bf
		q = fg
		r = bf
		s = bf
		t = bf
		u = yV
		v = bf
		w = bf
		x = bf
		y = c
		z = d
		A = bf
		B = bf
		C = bf
		D = bf
		E = bf
		F = bf
		G = h
		H = bf
		I = e
		goto a
	}
	yW = 0
	yX = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[172])))
	adr = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[173])))
	ads = m.Env.PyDict_SetItem(m, ew, adq, adr)
	a = m.M
	if ads < yW {
		Ee = yW
		goto dj
	}
	mA = 0
	yY = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[208])))
	adu = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[213])))
	adv = m.Env.PyDict_SetItem(m, ew, adt, adu)
	a = m.M
	if adv < mA {
		Ee = mA
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	J = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if J == 0 {
		bp = 0
		g = f
		i = b
		j = bp
		k = kB
		l = bp
		n = bp
		o = bp
		p = bp
		q = fg
		r = bp
		s = bp
		t = bp
		u = mA
		v = bp
		w = bp
		x = bp
		y = c
		z = d
		A = bp
		B = bp
		C = bp
		D = bp
		E = bp
		F = bp
		G = h
		H = ew
		I = e
		goto a
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < yZ {
		goto d2
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = y0
	if y0 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
d2:
	y1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < y1 {
		goto d3
	}
	y2 = y1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = y2
	if y2 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
d3:
	y3 = 0
	kC = 781
	adw = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[214])))
	fh = Fn9222(m, adx)
	a = m.M
	if fh == 0 {
		bA = 0
		dM = f
		dN = bA
		dO = kC
		dP = bA
		dQ = bA
		dR = bA
		dS = bA
		dT = bA
		dU = bA
		dV = bA
		dW = y3
		dX = bA
		dY = bA
		dZ = bA
		d0 = c
		d1 = d
		d2 = bA
		d3 = bA
		d4 = bA
		d5 = bA
		d6 = bA
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex == 0 {
		bq = 0
		g = f
		i = b
		j = bq
		k = kC
		l = bq
		n = bq
		o = bq
		p = bq
		q = bq
		r = bq
		s = bq
		t = bq
		u = y3
		v = bq
		w = bq
		x = bq
		y = c
		z = d
		A = bq
		B = bq
		C = bq
		D = bq
		E = bq
		F = J
		G = h
		H = fh
		I = e
		goto a
	}
	y4 = 0
	y5 = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[172])))
	adz = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[173])))
	adA = m.Env.PyDict_SetItem(m, ex, ady, adz)
	a = m.M
	if adA < y4 {
		Ed = y4
		goto dk
	}
	mB = 0
	y6 = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[208])))
	adC = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[215])))
	adD = m.Env.PyDict_SetItem(m, ex, adB, adC)
	a = m.M
	if adD < mB {
		Ed = mB
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fh
	K = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if K == 0 {
		bB = 0
		g = f
		i = b
		j = bB
		k = kC
		l = bB
		n = bB
		o = bB
		p = bB
		q = ex
		r = bB
		s = bB
		t = bB
		u = bB
		v = mB
		w = bB
		x = bB
		y = c
		z = d
		A = bB
		B = bB
		C = bB
		D = bB
		E = bB
		F = J
		G = h
		H = fh
		I = e
		goto a
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < y7 {
		goto d4
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = y8
	if y8 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
d4:
	y9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < y9 {
		goto d5
	}
	za = y9 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = za
	if za != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
d5:
	zb = 0
	kD = 782
	adE = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(adE)+uint32(_consts[216])))
	fi = Fn9222(m, adF)
	a = m.M
	if fi == 0 {
		bP = 0
		dM = f
		dN = bP
		dO = kD
		dP = bP
		dQ = bP
		dR = bP
		dS = bP
		dT = bP
		dU = bP
		dV = bP
		dW = bP
		dX = zb
		dY = bP
		dZ = bP
		d0 = c
		d1 = d
		d2 = bP
		d3 = bP
		d4 = bP
		d5 = bP
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		bC = 0
		g = f
		i = b
		j = bC
		k = kD
		l = bC
		n = bC
		o = bC
		p = bC
		q = fi
		r = bC
		s = bC
		t = bC
		u = bC
		v = zb
		w = bC
		x = bC
		y = c
		z = d
		A = bC
		B = bC
		C = bC
		D = bC
		E = K
		F = J
		G = h
		H = bC
		I = e
		goto a
	}
	zc = 0
	zd = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[172])))
	adH = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[173])))
	adI = m.Env.PyDict_SetItem(m, ey, adG, adH)
	a = m.M
	if adI < zc {
		Ec = zc
		goto dl
	}
	mC = 0
	ze = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[208])))
	adK = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[217])))
	adL = m.Env.PyDict_SetItem(m, ey, adJ, adK)
	a = m.M
	if adL < mC {
		Ec = mC
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fi
	L = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if L == 0 {
		bQ = 0
		g = f
		i = b
		j = bQ
		k = kD
		l = bQ
		n = bQ
		o = bQ
		p = bQ
		q = fi
		r = bQ
		s = bQ
		t = bQ
		u = bQ
		v = mC
		w = bQ
		x = bQ
		y = c
		z = d
		A = bQ
		B = bQ
		C = bQ
		D = bQ
		E = K
		F = J
		G = h
		H = ey
		I = e
		goto a
	}
	zf = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < zf {
		goto d6
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = zg
	if zg != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
d6:
	zh = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < zh {
		goto d7
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = zi
	if zi != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
d7:
	zj = 0
	kE = 783
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[43])))
	fj = Fn9222(m, adN)
	a = m.M
	if fj == 0 {
		b2 = 0
		dM = f
		dN = b2
		dO = kE
		dP = b2
		dQ = b2
		dR = b2
		dS = b2
		dT = b2
		dU = b2
		dV = b2
		dW = b2
		dX = zj
		dY = b2
		dZ = b2
		d0 = c
		d1 = d
		d2 = b2
		d3 = b2
		d4 = b2
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		bR = 0
		g = f
		i = b
		j = bR
		k = kE
		l = bR
		n = bR
		o = bR
		p = bR
		q = bR
		r = bR
		s = bR
		t = bR
		u = bR
		v = zj
		w = bR
		x = bR
		y = c
		z = d
		A = bR
		B = bR
		C = bR
		D = L
		E = K
		F = J
		G = h
		H = fj
		I = e
		goto a
	}
	zk = 0
	zl = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[172])))
	adP = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[173])))
	adQ = m.Env.PyDict_SetItem(m, ez, adO, adP)
	a = m.M
	if adQ < zk {
		Eb = zk
		goto dm
	}
	mD = 0
	zm = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[208])))
	adS = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[218])))
	adT = m.Env.PyDict_SetItem(m, ez, adR, adS)
	a = m.M
	if adT < mD {
		Eb = mD
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fj
	N = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if N == 0 {
		b3 = 0
		g = f
		i = b
		j = b3
		k = kE
		l = b3
		n = b3
		o = b3
		p = b3
		q = ez
		r = b3
		s = b3
		t = b3
		u = b3
		v = mD
		w = b3
		x = b3
		y = c
		z = d
		A = b3
		B = b3
		C = b3
		D = L
		E = K
		F = J
		G = h
		H = fj
		I = e
		goto a
	}
	zn = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < zn {
		goto d8
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = zo
	if zo != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
d8:
	zp = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < zp {
		goto d9
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = zq
	if zq != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
d9:
	zr = 0
	kF = 784
	adU = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[41])))
	fk = Fn9222(m, adV)
	a = m.M
	if fk == 0 {
		cm = 0
		dM = f
		dN = cm
		dO = kF
		dP = cm
		dQ = cm
		dR = cm
		dS = cm
		dT = cm
		dU = cm
		dV = cm
		dW = cm
		dX = zr
		dY = cm
		dZ = cm
		d0 = c
		d1 = d
		d2 = cm
		d3 = cm
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		b4 = 0
		g = f
		i = b
		j = b4
		k = kF
		l = b4
		n = b4
		o = b4
		p = b4
		q = fk
		r = b4
		s = b4
		t = b4
		u = b4
		v = zr
		w = b4
		x = b4
		y = c
		z = d
		A = b4
		B = b4
		C = N
		D = L
		E = K
		F = J
		G = h
		H = b4
		I = e
		goto a
	}
	zs = 0
	zt = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[172])))
	adX = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[173])))
	adY = m.Env.PyDict_SetItem(m, eA, adW, adX)
	a = m.M
	if adY < zs {
		Ea = zs
		goto dn
	}
	mE = 0
	zu = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[208])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[219])))
	ad1 = m.Env.PyDict_SetItem(m, eA, adZ, ad0)
	a = m.M
	if ad1 < mE {
		Ea = mE
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	O = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if O == 0 {
		cn = 0
		g = f
		i = b
		j = cn
		k = kF
		l = cn
		n = cn
		o = cn
		p = cn
		q = fk
		r = cn
		s = cn
		t = cn
		u = cn
		v = mE
		w = cn
		x = cn
		y = c
		z = d
		A = cn
		B = cn
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eA
		I = e
		goto a
	}
	zv = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < zv {
		goto ea
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = zw
	if zw != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ea:
	zx = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < zx {
		goto eb
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = zy
	if zy != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
eb:
	zz = 0
	kG = 785
	ad2 = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[220])))
	fl = Fn9222(m, ad3)
	a = m.M
	if fl == 0 {
		cF = 0
		dM = f
		dN = cF
		dO = kG
		dP = cF
		dQ = cF
		dR = cF
		dS = cF
		dT = cF
		dU = cF
		dV = cF
		dW = cF
		dX = zz
		dY = cF
		dZ = cF
		d0 = c
		d1 = d
		d2 = cF
		d3 = O
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		co = 0
		g = f
		i = b
		j = co
		k = kG
		l = co
		n = co
		o = co
		p = co
		q = co
		r = co
		s = co
		t = co
		u = co
		v = zz
		w = co
		x = co
		y = c
		z = d
		A = co
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fl
		I = e
		goto a
	}
	zA = 0
	zB = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[172])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[173])))
	ad6 = m.Env.PyDict_SetItem(m, eB, ad4, ad5)
	a = m.M
	if ad6 < zA {
		D9 = zA
		goto do
	}
	mF = 0
	zC = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[208])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[221])))
	ad9 = m.Env.PyDict_SetItem(m, eB, ad7, ad8)
	a = m.M
	if ad9 < mF {
		D9 = mF
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	P = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if P == 0 {
		cG = 0
		g = f
		i = b
		j = cG
		k = kG
		l = cG
		n = cG
		o = cG
		p = cG
		q = eB
		r = cG
		s = cG
		t = cG
		u = cG
		v = mF
		w = cG
		x = cG
		y = c
		z = d
		A = cG
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fl
		I = e
		goto a
	}
	zD = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < zD {
		goto ec
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = zE
	if zE != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ec:
	zF = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < zF {
		goto ed
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = zG
	if zG != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
ed:
	zH = 0
	kH = 786
	aea = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[55])))
	fm = Fn9222(m, aeb)
	a = m.M
	if fm == 0 {
		c0 = 0
		dM = f
		dN = c0
		dO = kH
		dP = c0
		dQ = c0
		dR = c0
		dS = c0
		dT = c0
		dU = c0
		dV = c0
		dW = c0
		dX = zH
		dY = c0
		dZ = c0
		d0 = c
		d1 = d
		d2 = P
		d3 = O
		d4 = N
		d5 = L
		d6 = K
		d7 = J
		d8 = h
		d9 = e
		goto j
	}
	eC = m.Env.PyDict_New(m)
	a = m.M
	if eC == 0 {
		cH = 0
		g = f
		i = b
		j = cH
		k = kH
		l = cH
		n = cH
		o = cH
		p = cH
		q = fm
		r = cH
		s = cH
		t = cH
		u = cH
		v = zH
		w = cH
		x = cH
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cH
		I = e
		goto a
	}
	zI = 0
	zJ = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[172])))
	aed = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[173])))
	aee = m.Env.PyDict_SetItem(m, eC, aec, aed)
	a = m.M
	if aee < zI {
		D8 = zI
		goto dp
	}
	mG = 0
	zK = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[208])))
	aeg = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[165])))
	aeh = m.Env.PyDict_SetItem(m, eC, aef, aeg)
	a = m.M
	if aeh < mG {
		D8 = mG
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if Q == 0 {
		c1 = 0
		g = f
		i = b
		j = c1
		k = kH
		l = c1
		n = c1
		o = c1
		p = c1
		q = fm
		r = c1
		s = c1
		t = c1
		u = c1
		v = mG
		w = c1
		x = c1
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eC
		I = e
		goto a
	}
	zL = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < zL {
		goto ee
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = zM
	if zM != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ee:
	zN = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < zN {
		goto ef
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = zO
	if zO != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ef:
	mH = 787
	fn = m.Env.PyDict_New(m)
	a = m.M
	if fn != 0 {
		goto g2
	}
	c2 = 0
	dM = f
	dN = c2
	dO = mH
	dP = c2
	dQ = c2
	dR = c2
	dS = c2
	dT = c2
	dU = c2
	dV = c2
	dW = c2
	dX = c2
	dY = c2
	dZ = Q
	d0 = c
	d1 = d
	d2 = P
	d3 = O
	d4 = N
	d5 = L
	d6 = K
	d7 = J
	d8 = h
	d9 = e
	goto j
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fn
	ael = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ael
	R = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if R == 0 {
		c4 = 0
		g = f
		i = b
		j = c4
		k = mH
		l = c4
		n = c4
		o = c4
		p = c4
		q = c4
		r = c4
		s = c4
		t = c4
		u = c4
		v = mI
		w = c4
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fn
		I = e
		goto a
	}
	zR = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < zR {
		goto eg
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = zS
	if zS != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eg:
	mJ = 788
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD == 0 {
		cI = 0
		g = f
		i = b
		j = cI
		k = mJ
		l = cI
		n = cI
		o = cI
		p = cI
		q = R
		r = cI
		s = cI
		t = cI
		u = cI
		v = cI
		w = cI
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cI
		I = e
		goto a
	}
	zT = 0
	zU = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[172])))
	aen = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[173])))
	aeo = m.Env.PyDict_SetItem(m, eD, aem, aen)
	a = m.M
	if aeo < zT {
		D7 = zT
		goto eh
	}
	mK = 0
	zV = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[208])))
	aeq = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[222])))
	aer = m.Env.PyDict_SetItem(m, eD, aep, aeq)
	a = m.M
	if aer < mK {
		D7 = mK
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	aes = m.G39
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aes
	S = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if S != 0 {
		goto hd
	}
	ea = 0
	g = f
	i = b
	j = ea
	k = mJ
	l = ea
	n = ea
	o = ea
	p = ea
	q = R
	r = ea
	s = ea
	t = ea
	u = ea
	v = ea
	w = mK
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eD
	I = e
	goto a
eh:
	eg = 0
	g = f
	i = b
	j = eg
	k = mJ
	l = eg
	n = eg
	o = eg
	p = eg
	q = R
	r = eg
	s = eg
	t = eg
	u = eg
	v = eg
	w = D7
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eD
	I = e
	goto a
hd:
	zW = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < zW {
		goto ei
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = zX
	if zX != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
ei:
	mL = 789
	fo = m.Env.PyDict_New(m)
	a = m.M
	if fo == 0 {
		c5 = 0
		g = f
		i = b
		j = c5
		k = mL
		l = c5
		n = c5
		o = c5
		p = c5
		q = R
		r = c5
		s = S
		t = c5
		u = c5
		v = c5
		w = c5
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = c5
		I = e
		goto a
	}
	mM = 0
	zY = m.G1
	aet = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[172])))
	aeu = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[223])))
	aev = m.Env.PyDict_SetItem(m, fo, aet, aeu)
	a = m.M
	if !(mM <= aev) {
		eE = 0
		g = f
		i = b
		j = eE
		k = mL
		l = eE
		n = eE
		o = eE
		p = eE
		q = R
		r = eE
		s = S
		t = eE
		u = eE
		v = eE
		w = mM
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fo
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	aew = m.G46
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aew
	T = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if T == 0 {
		eF = 0
		g = f
		i = b
		j = eF
		k = mL
		l = eF
		n = eF
		o = eF
		p = eF
		q = R
		r = eF
		s = S
		t = eF
		u = eF
		v = eF
		w = mM
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fo
		I = e
		goto a
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < zZ {
		goto ej
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = z0
	if z0 != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ej:
	mN = 790
	fp = m.Env.PyDict_New(m)
	a = m.M
	if fp == 0 {
		eb = 0
		g = f
		i = b
		j = eb
		k = mN
		l = eb
		n = eb
		o = eb
		p = eb
		q = R
		r = T
		s = S
		t = eb
		u = eb
		v = eb
		w = eb
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eb
		I = e
		goto a
	}
	z1 = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[172])))
	aey = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[224])))
	aez = m.Env.PyDict_SetItem(m, fp, aex, aey)
	a = m.M
	if !(0 <= aez) {
		eG = 0
		g = f
		i = b
		j = eG
		k = mN
		l = eG
		n = eG
		o = eG
		p = eG
		q = R
		r = T
		s = S
		t = eG
		u = eG
		v = eG
		w = eG
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fp
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	aeA = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeA
	U = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if U == 0 {
		eH = 0
		g = f
		i = b
		j = eH
		k = mN
		l = eH
		n = eH
		o = eH
		p = eH
		q = R
		r = T
		s = S
		t = eH
		u = eH
		v = eH
		w = eH
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fp
		I = e
		goto a
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < z2 {
		goto ek
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = z3
	if z3 != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ek:
	mO = 791
	fq = m.Env.PyDict_New(m)
	a = m.M
	if fq == 0 {
		eI = 0
		g = f
		i = b
		j = eI
		k = mO
		l = eI
		n = eI
		o = eI
		p = eI
		q = R
		r = T
		s = S
		t = eI
		u = eI
		v = eI
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = eI
		I = e
		goto a
	}
	z4 = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[172])))
	aeC = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[211])))
	aeD = m.Env.PyDict_SetItem(m, fq, aeB, aeC)
	a = m.M
	if !(0 <= aeD) {
		fr = 0
		g = f
		i = b
		j = fr
		k = mO
		l = fr
		n = fr
		o = fr
		p = fr
		q = R
		r = T
		s = S
		t = fr
		u = fr
		v = fr
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fq
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	aeE = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeE
	V = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if V == 0 {
		fs = 0
		g = f
		i = b
		j = fs
		k = mO
		l = fs
		n = fs
		o = fs
		p = fs
		q = R
		r = T
		s = S
		t = fs
		u = fs
		v = fs
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fq
		I = e
		goto a
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < z5 {
		goto el
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = z6
	if z6 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
el:
	kI = 792
	aeF = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[37])))
	ft = Fn9222(m, aeG)
	a = m.M
	if ft == 0 {
		f3 = 0
		g = f
		i = b
		j = f3
		k = kI
		l = f3
		n = f3
		o = f3
		p = f3
		q = R
		r = T
		s = S
		t = f3
		u = f3
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = 0
		I = e
		goto a
	}
	fu = m.Env.PyDict_New(m)
	a = m.M
	if fu == 0 {
		f4 = 0
		g = f
		i = b
		j = f4
		k = kI
		l = f4
		n = f4
		o = f4
		p = f4
		q = R
		r = T
		s = S
		t = f4
		u = f4
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	z7 = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[172])))
	aeI = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[211])))
	aeJ = m.Env.PyDict_SetItem(m, fu, aeH, aeI)
	a = m.M
	if !(0 <= aeJ) {
		hB = 0
		g = f
		i = b
		j = hB
		k = kI
		l = hB
		n = hB
		o = hB
		p = hB
		q = R
		r = T
		s = S
		t = hB
		u = fu
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ft
	aD = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aD == 0 {
		hC = 0
		g = f
		i = b
		j = hC
		k = kI
		l = hC
		n = hC
		o = hC
		p = hC
		q = R
		r = T
		s = S
		t = hC
		u = fu
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = ft
		I = e
		goto a
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < z8 {
		goto em
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = z9
	if z9 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
em:
	Aa = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Aa {
		goto en
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = Ab
	if Ab != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
en:
	Ac = 0
	kJ = 793
	aeK = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[62])))
	fv = Fn9222(m, aeL)
	a = m.M
	if fv == 0 {
		hD = 0
		g = f
		i = b
		j = hD
		k = kJ
		l = hD
		n = hD
		o = hD
		p = hD
		q = R
		r = T
		s = S
		t = aD
		u = hD
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = Ac
		I = e
		goto a
	}
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		iF = 0
		g = f
		i = b
		j = iF
		k = kJ
		l = iF
		n = iF
		o = iF
		p = iF
		q = R
		r = T
		s = S
		t = aD
		u = fv
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = Ac
		I = e
		goto a
	}
	Ad = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[172])))
	aeN = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[173])))
	aeO = m.Env.PyDict_SetItem(m, eJ, aeM, aeN)
	a = m.M
	if aeO < 0 {
		goto eo
	}
	Ae = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[208])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[63])))
	aeR = m.Env.PyDict_SetItem(m, eJ, aeP, aeQ)
	a = m.M
	if aeR < 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	br = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if br != 0 {
		goto he
	}
	iG = 0
	g = f
	i = b
	j = iG
	k = kJ
	l = iG
	n = iG
	o = iG
	p = iG
	q = R
	r = T
	s = S
	t = aD
	u = fv
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eJ
	I = e
	goto a
eo:
	i8 = 0
	g = f
	i = b
	j = i8
	k = kJ
	l = i8
	n = i8
	o = i8
	p = i8
	q = R
	r = T
	s = S
	t = aD
	u = fv
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = eJ
	I = e
	goto a
he:
	Af = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Af {
		goto ep
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ag
	if Ag != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ep:
	Ah = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Ah {
		goto eq
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Ai
	if Ai != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
eq:
	mP = 794
	fw = m.Env.PyDict_New(m)
	a = m.M
	if fw == 0 {
		hE = 0
		g = f
		i = b
		j = hE
		k = mP
		l = br
		n = hE
		o = hE
		p = hE
		q = R
		r = T
		s = S
		t = aD
		u = hE
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = hE
		I = e
		goto a
	}
	Aj = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[172])))
	aeT = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[225])))
	aeU = m.Env.PyDict_SetItem(m, fw, aeS, aeT)
	a = m.M
	if !(0 <= aeU) {
		iH = 0
		g = f
		i = b
		j = iH
		k = mP
		l = br
		n = iH
		o = iH
		p = iH
		q = R
		r = T
		s = S
		t = aD
		u = iH
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fw
		I = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fw
	aeV = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aeV
	b5 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b5 == 0 {
		iI = 0
		g = f
		i = b
		j = iI
		k = mP
		l = br
		n = iI
		o = iI
		p = iI
		q = R
		r = T
		s = S
		t = aD
		u = iI
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = fw
		I = e
		goto a
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < Ak {
		goto er
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Al
	if Al != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
er:
	kK = 795
	ec = m.Env.PyDict_New(m)
	a = m.M
	if ec == 0 {
		iJ = 0
		g = f
		i = b
		j = iJ
		k = kK
		l = br
		n = iJ
		o = iJ
		p = iJ
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = iJ
		I = e
		goto a
	}
	Am = m.G1
	aeW = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[172])))
	aeX = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[226])))
	aeY = m.Env.PyDict_SetItem(m, ec, aeW, aeX)
	a = m.M
	if aeY < 0 {
		goto es
	}
	hF = m.Env.PyDict_New(m)
	a = m.M
	if hF == 0 {
		goto es
	}
	aeZ = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[227])))
	ae1 = m.Env.PyDict_SetItem(m, ec, ae0, hF)
	a = m.M
	if 0 <= ae1 {
		goto hf
	}
	mQ = 0
	g = f
	i = b
	j = mQ
	k = kK
	l = br
	n = mQ
	o = mQ
	p = hF
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = ec
	I = e
	goto a
es:
	kT = 0
	g = f
	i = b
	j = kT
	k = kK
	l = br
	n = kT
	o = kT
	p = kT
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = ec
	I = e
	goto a
hf:
	An = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < An {
		goto et
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Ao
	if Ao != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	ae2 = m.G37
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae2
	b6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b6 != 0 {
		goto hg
	}
	iL = kK
	iM = 0
	iN = ec
X:
	mR = 0
	g = f
	i = b
	j = mR
	k = iL
	l = br
	n = mR
	o = mR
	p = iM
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = iN
	I = e
	goto a
hh:
	Av = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Av {
		goto eu
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Aw
	if Aw != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
eu:
	mS = 797
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp != 0 {
		goto hi
	}
	kS = 0
a1:
	D6 = 0
	g = f
	i = b
	j = D6
	k = mS
	l = br
	n = eK
	o = D6
	p = b6
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = kS
	I = e
	goto a
hg:
	Ap = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Ap {
		goto ev
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Aq
	if Aq != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ev:
	iK = 796
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		iL = iK
		iM = b6
		iN = 0
		goto X
	}
	Ar = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[172])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[226])))
	ae5 = m.Env.PyDict_SetItem(m, c6, ae3, ae4)
	a = m.M
	if ae5 < 0 {
		iL = iK
		iM = b6
		iN = c6
		goto X
	}
	hG = m.Env.PyDict_New(m)
	a = m.M
	if hG == 0 {
		iL = iK
		iM = b6
		iN = c6
		goto X
	}
	ae6 = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[227])))
	ae8 = m.Env.PyDict_SetItem(m, c6, ae7, hG)
	a = m.M
	if !(0 <= ae8) {
		As = 0
		g = f
		i = b
		j = As
		k = iK
		l = br
		n = hG
		o = As
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = c6
		I = e
		goto a
	}
	At = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < At {
		goto ew
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Au
	if Au != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	ae9 = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae9
	eK = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if eK != 0 {
		goto hh
	}
	iL = iK
	iM = b6
	iN = c6
	goto X
hi:
	Ax = m.G1
	afa = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[172])))
	afb = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[226])))
	afc = m.Env.PyDict_SetItem(m, cp, afa, afb)
	a = m.M
	if afc < 0 {
		kS = cp
		goto a1
	}
	hH = m.Env.PyDict_New(m)
	a = m.M
	if hH == 0 {
		kS = cp
		goto a1
	}
	afd = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(afd)+uint32(_consts[227])))
	aff = m.Env.PyDict_SetItem(m, cp, afe, hH)
	a = m.M
	if !(0 <= aff) {
		g = f
		i = b
		j = 0
		k = mS
		l = br
		n = eK
		o = hH
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cp
		I = e
		goto a
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Ay {
		goto ex
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Az
	if Az != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
ex:
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[228])))
	afi = m.G12
	afj = m.Env.PyDict_SetItem(m, cp, afh, afi)
	a = m.M
	if afj < 0 {
		kS = cp
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	afk = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afk
	hI = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if hI == 0 {
		AA = 0
		g = f
		i = b
		j = AA
		k = mS
		l = br
		n = eK
		o = AA
		p = b6
		q = R
		r = T
		s = S
		t = aD
		u = b5
		v = V
		w = U
		x = Q
		y = c
		z = d
		A = P
		B = O
		C = N
		D = L
		E = K
		F = J
		G = h
		H = cp
		I = e
		goto a
	}
	AB = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < AB {
		goto ey
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = AC
	if AC != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ey:
	mT = 798
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto hj
	}
	kO = 0
a2:
	kP = 0
	kQ = mT
	kR = kO
a3:
	g = f
	i = b
	j = kP
	k = kQ
	l = br
	n = eK
	o = hI
	p = b6
	q = R
	r = T
	s = S
	t = aD
	u = b5
	v = V
	w = U
	x = Q
	y = c
	z = d
	A = P
	B = O
	C = N
	D = L
	E = K
	F = J
	G = h
	H = kR
	I = e
	goto a
hj:
	AD = m.G1
	afl = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[172])))
	afm = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[226])))
	afn = m.Env.PyDict_SetItem(m, cq, afl, afm)
	a = m.M
	if afn < 0 {
		kO = cq
		goto a2
	}
	hJ = m.Env.PyDict_New(m)
	a = m.M
	if hJ == 0 {
		kO = cq
		goto a2
	}
	afo = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[227])))
	afq = m.Env.PyDict_SetItem(m, cq, afp, hJ)
	a = m.M
	if !(0 <= afq) {
		kP = hJ
		kQ = mT
		kR = cq
		goto a3
	}
	AE = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < AE {
		goto ez
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = AF
	if AF != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
ez:
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[228])))
	aft = m.G12
	afu = m.Env.PyDict_SetItem(m, cq, afs, aft)
	a = m.M
	if afu < 0 {
		kO = cq
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cq
	afv = m.G48
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = afv
	hK = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if hK == 0 {
		kP = 0
		kQ = mT
		kR = cq
		goto a3
	}
	AG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < AG {
		goto eA
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = AH
	if AH != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	hL = m.Env.PyTuple_FromArray(m, b+48, int32(24))
	a = m.M
	if hL == 0 {
		kP = hK
		kQ = 775
		kR = 0
		goto a3
	}
	AI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < AI {
		goto eB
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = AJ
	if AJ != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eB:
	AK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < AK {
		goto eC
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = AL
	if AL != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eC:
	AM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < AM {
		goto eD
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = AN
	if AN != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eD:
	AO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < AO {
		goto eE
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = AP
	if AP != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
eE:
	AQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < AQ {
		goto eF
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = AR
	if AR != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
eF:
	AS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < AS {
		goto eG
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = AT
	if AT != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
eG:
	AU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < AU {
		goto eH
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = AV
	if AV != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
eH:
	AW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < AW {
		goto eI
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = AX
	if AX != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
eI:
	AY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < AY {
		goto eJ
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = AZ
	if AZ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
eJ:
	A0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < A0 {
		goto eK
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = A1
	if A1 != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
eK:
	A2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < A2 {
		goto eL
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = A3
	if A3 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
eL:
	A4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < A4 {
		goto eM
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = A5
	if A5 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
eM:
	A6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < A6 {
		goto eN
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = A7
	if A7 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eN:
	A8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < A8 {
		goto eO
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = A9
	if A9 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
eO:
	Ba = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ba {
		goto eP
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Bb
	if Bb != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
eP:
	Bc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Bc {
		goto eQ
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Bd
	if Bd != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eQ:
	Be = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < Be {
		goto eR
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = Bf
	if Bf != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
eR:
	Bg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bg {
		goto eS
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Bh
	if Bh != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
eS:
	Bi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Bi {
		goto eT
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Bj
	if Bj != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
eT:
	Bk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Bk {
		goto eU
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Bl
	if Bl != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
eU:
	Bm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Bm {
		goto eV
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Bn
	if Bn != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
eV:
	Bo = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Bo {
		goto eW
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Bp
	if Bp != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
eW:
	Bq = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Bq {
		goto eX
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Br
	if Br != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
eX:
	Bs = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Bs {
		goto eY
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Bt
	if Bt != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
eY:
	Bu = 0
	Bv = m.G1
	afw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[15])))
	afx = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[229])))
	afy = m.Env.PyDict_SetItem(m, afw, afx, hL)
	a = m.M
	if !(Bu <= afy) {
		bS = 0
		F5 = 1
		F6 = bS
		F7 = 774
		F8 = bS
		F9 = bS
		Ga = bS
		Gb = bS
		Gc = bS
		Gd = bS
		Ge = bS
		Gf = Bu
		Gg = bS
		Gh = bS
		Gi = bS
		Gj = bS
		Gk = bS
		Gl = bS
		Gm = bS
		Gn = hL
		goto c8
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Bw {
		goto eZ
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Bx
	if Bx != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
eZ:
	By = 801
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		eR = By
		goto n
	}
	Bz = 0
	BA = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[172])))
	afA = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[173])))
	afB = m.Env.PyDict_SetItem(m, fx, afz, afA)
	a = m.M
	if afB < Bz {
		na = Bz
		goto a4
	}
	BB = 0
	BC = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[208])))
	afD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[230])))
	afE = m.Env.PyDict_SetItem(m, fx, afC, afD)
	a = m.M
	if afE < BB {
		na = BB
		goto a4
	}
	BD = 0
	BE = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[15])))
	afG = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[231])))
	afH = m.Env.PyDict_SetItem(m, afF, afG, fx)
	a = m.M
	if afH < BD {
		na = BD
		goto a4
	}
	BF = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < BF {
		goto e0
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = BG
	if BG != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
e0:
	mU = 804
	ed = m.Env.PyDict_New(m)
	a = m.M
	if ed == 0 {
		eR = mU
		goto n
	}
	BH = 0
	BI = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[232])))
	afJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[48])))
	afK = m.Env.PyDict_SetItem(m, ed, afI, afJ)
	a = m.M
	if afK < BH {
		kN = BH
		goto Y
	}
	BJ = 0
	BK = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[233])))
	afM = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[122])))
	afN = m.Env.PyDict_SetItem(m, ed, afL, afM)
	a = m.M
	if afN < BJ {
		kN = BJ
		goto Y
	}
	BL = 0
	BM = m.G1
	afO = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[123])))
	afP = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[124])))
	afQ = m.Env.PyDict_SetItem(m, ed, afO, afP)
	a = m.M
	if afQ < BL {
		kN = BL
		goto Y
	}
	mV = 0
	iO = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[234])))
	afS = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[126])))
	afT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[15])))
	afU = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[235])))
	fy = Fn9225(m, iO+779040, afR, mV, afS, afT, afU)
	a = m.M
	if fy == mV {
		kN = mV
		goto Y
	}
	afV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+76)) = ed
	iP = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iP {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iP + 1
	if iP == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iP
	if iP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
a5:
	BN = 0
	BO = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[15])))
	afX = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[234])))
	afY = m.Env.PyDict_SetItem(m, afW, afX, fy)
	a = m.M
	if BN <= afY {
		goto hk
	}
	nc = 1
	nd = fy
	ne = mU
	nf = BN
	goto aP
e1:
	i7 = 0
	Or = D1
	Os = b
	Ot = D2
	Ou = D3
	Ov = i7
	Ow = i7
	Ox = D4
	Oy = i7
	Oz = i7
	OA = i7
	OB = D5
	goto fy
n:
	nb = 0
	D1 = 1
	D2 = nb
	D3 = eR
	D4 = nb
	D5 = nb
	goto e1
a4:
	a5 = 0
	ga = 1
	gb = a5
	gc = By
	gd = a5
	ge = a5
	gf = a5
	gg = a5
	gh = a5
	gi = a5
	gj = a5
	gk = a5
	gl = a5
	gm = a5
	gn = a5
	gp = na
	gq = a5
	gr = a5
	gs = a5
	gt = a5
	gu = a5
	gv = a5
	gw = a5
	gx = fx
	goto v
Y:
	a4 = 0
	ga = 1
	gb = a4
	gc = mU
	gd = a4
	ge = a4
	gf = a4
	gg = a4
	gh = a4
	gi = a4
	gj = a4
	gk = a4
	gl = a4
	gm = a4
	gn = a4
	gp = kN
	gq = a4
	gr = a4
	gs = a4
	gt = a4
	gu = a4
	gv = a4
	gw = a4
	gx = ed
	goto v
hk:
	BP = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < BP {
		goto e2
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = BQ
	if BQ != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
e2:
	mW = 818
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		eR = mW
		goto n
	}
	BR = 0
	BS = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[236])))
	af0 = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[137])))
	af1 = m.Env.PyDict_SetItem(m, cJ, afZ, af0)
	a = m.M
	if af1 < BR {
		hQ = BR
		goto x
	}
	BT = 0
	BU = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[135])))
	af3 = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[133])))
	af4 = m.Env.PyDict_SetItem(m, cJ, af2, af3)
	a = m.M
	if af4 < BT {
		hQ = BT
		goto x
	}
	BV = 0
	BW = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[136])))
	af6 = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[137])))
	af7 = m.Env.PyDict_SetItem(m, cJ, af5, af6)
	a = m.M
	if af7 < BV {
		hQ = BV
		goto x
	}
	BX = 0
	BY = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[145])))
	af9 = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[131])))
	aga = m.Env.PyDict_SetItem(m, cJ, af8, af9)
	a = m.M
	if aga < BX {
		hQ = BX
		goto x
	}
	BZ = 0
	B0 = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[123])))
	agc = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[122])))
	agd = m.Env.PyDict_SetItem(m, cJ, agb, agc)
	a = m.M
	if agd < BZ {
		hQ = BZ
		goto x
	}
	mX = 0
	iQ = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[237])))
	agf = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[126])))
	agg = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[15])))
	agh = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[238])))
	fz = Fn9225(m, iQ+779056, age, mX, agf, agg, agh)
	a = m.M
	if fz == mX {
		hQ = mX
		goto x
	}
	agi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+76)) = cJ
	iR = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iR {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iR + 1
	if iR == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iR
	if iR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a6:
	B1 = 0
	B2 = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[15])))
	agk = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[237])))
	agl = m.Env.PyDict_SetItem(m, agj, agk, fz)
	a = m.M
	if B1 <= agl {
		goto hl
	}
	a0 = 0
	ga = 1
	gb = a0
	gc = mW
	gd = a0
	ge = a0
	gf = a0
	gg = a0
	gh = a0
	gi = a0
	gj = a0
	gk = a0
	gl = a0
	gm = a0
	gn = a0
	gp = B1
	gq = a0
	gr = a0
	gs = a0
	gt = a0
	gu = a0
	gv = a0
	gw = a0
	gx = fz
	goto v
x:
	nc = 1
	nd = cJ
	ne = mW
	nf = hQ
	goto aP
hl:
	B3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < B3 {
		goto e3
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = B4
	if B4 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
e3:
	kL = 826
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		eR = kL
		goto n
	}
	B5 = 0
	agm = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[145])))
	ago = m.G11
	agp = m.Env.PyDict_SetItem(m, c7, agn, ago)
	a = m.M
	if agp < B5 {
		m9 = B5
		goto a7
	}
	mY = 0
	agq = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[135])))
	ags = m.G5
	agt = m.Env.PyDict_SetItem(m, c7, agr, ags)
	a = m.M
	if agt < mY {
		m9 = mY
		goto a7
	}
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		m9 = mY
		goto a7
	}
	B6 = 0
	B7 = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[119])))
	agv = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[76])))
	agw = m.Env.PyDict_SetItem(m, bs, agu, agv)
	a = m.M
	if agw < B6 {
		i6 = B6
		goto J
	}
	B8 = 0
	B9 = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[130])))
	agy = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[131])))
	agz = m.Env.PyDict_SetItem(m, bs, agx, agy)
	a = m.M
	if agz < B8 {
		i6 = B8
		goto J
	}
	Ca = 0
	Cb = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[150])))
	agB = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[151])))
	agC = m.Env.PyDict_SetItem(m, bs, agA, agB)
	a = m.M
	if agC < Ca {
		i6 = Ca
		goto J
	}
	Cc = 0
	Cd = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[136])))
	agE = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[137])))
	agF = m.Env.PyDict_SetItem(m, bs, agD, agE)
	a = m.M
	if agF < Cc {
		i6 = Cc
		goto J
	}
	Ce = 0
	Cf = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[145])))
	agH = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[131])))
	agI = m.Env.PyDict_SetItem(m, bs, agG, agH)
	a = m.M
	if agI < Ce {
		i6 = Ce
		goto J
	}
	Cg = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[135])))
	agK = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[133])))
	agL = m.Env.PyDict_SetItem(m, bs, agJ, agK)
	a = m.M
	if agL < 0 {
		goto Z
	}
	Ch = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[152])))
	agN = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[116])))
	agO = m.Env.PyDict_SetItem(m, bs, agM, agN)
	a = m.M
	if agO < 0 {
		goto Z
	}
	Ci = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[123])))
	agQ = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[154])))
	agR = m.Env.PyDict_SetItem(m, bs, agP, agQ)
	a = m.M
	if agR < 0 {
		goto Z
	}
	iS = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[239])))
	Cj = 0
	agT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[126])))
	agU = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[15])))
	agV = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[240])))
	eL = Fn9225(m, iS+779072, agS, Cj, agT, agU, agV)
	a = m.M
	if eL == Cj {
		goto Z
	}
	agW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+68)) = c7
	Ck = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Ck {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = Ck + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = bs
	Cl = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Cl {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = Cl + 1
hn:
	Cm = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Cm {
		goto e4
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Cn
	if Cn != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
e4:
	Co = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < Co {
		goto e5
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Cp
	if Cp != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
e5:
	Cq = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[15])))
	agY = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[239])))
	agZ = m.Env.PyDict_SetItem(m, agX, agY, eL)
	a = m.M
	if 0 <= agZ {
		goto ho
	}
	cO = 1
	cP = 0
	cQ = kL
	cR = eL
	goto c
e6:
	bh = 0
	ga = DY
	gb = DZ
	gc = kL
	gd = bh
	ge = bh
	gf = bh
	gg = bh
	gh = bh
	gi = bh
	gj = bh
	gk = bh
	gl = bh
	gm = bh
	gn = bh
	gp = D0
	gq = bh
	gr = bh
	gs = bh
	gt = bh
	gu = bh
	gv = bh
	gw = bh
	gx = c7
	goto v
a7:
	DY = 1
	DZ = 0
	D0 = m9
	goto e6
J:
	DY = 1
	DZ = bs
	D0 = i6
	goto e6
Z:
	bg = 0
	dk = 1
	dl = b
	dm = bs
	dn = kL
	do = bg
	dp = bg
	dq = bg
	dr = bg
	ds = bg
	dt = bg
	du = bg
	dv = bg
	dw = bg
	dx = bg
	dy = bg
	dz = bg
	dA = bg
	dB = bg
	dC = bg
	dD = bg
	dE = bg
	dF = bg
	dG = c7
	goto i
ho:
	Cr = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Cr {
		goto e7
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Cs
	if Cs != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
e7:
	mZ = 954
	ee = m.Env.PyDict_New(m)
	a = m.M
	if ee == 0 {
		eR = mZ
		goto n
	}
	Ct = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[241])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[242])))
	ag2 = m.Env.PyDict_SetItem(m, ee, ag0, ag1)
	a = m.M
	if ag2 < 0 {
		goto aa
	}
	Cu = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[119])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[76])))
	ag5 = m.Env.PyDict_SetItem(m, ee, ag3, ag4)
	a = m.M
	if ag5 < 0 {
		goto aa
	}
	Cv = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[123])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[76])))
	ag8 = m.Env.PyDict_SetItem(m, ee, ag6, ag7)
	a = m.M
	if ag8 < 0 {
		goto aa
	}
	iT = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[243])))
	Cw = 0
	aha = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[126])))
	ahb = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[15])))
	ahc = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[244])))
	fA = Fn9225(m, iT+779088, ag9, Cw, aha, ahb, ahc)
	a = m.M
	if fA == Cw {
		goto aa
	}
	ahd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+76)) = ee
	iU = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iU {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iU + 1
	if iU == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iU
	if iU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
a8:
	Cx = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[15])))
	ahf = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[243])))
	ahg = m.Env.PyDict_SetItem(m, ahe, ahf, fA)
	a = m.M
	if 0 <= ahg {
		goto hp
	}
	dh = 1
	di = fA
	dj = mZ
	goto h
aa:
	cO = 1
	cP = 0
	cQ = mZ
	cR = ee
	goto c
hp:
	Cy = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Cy {
		goto e8
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Cz
	if Cz != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
e8:
	m0 = 976
	eM = m.Env.PyDict_New(m)
	a = m.M
	if eM == 0 {
		eR = m0
		goto n
	}
	CA = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[245])))
	ahi = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[48])))
	ahj = m.Env.PyDict_SetItem(m, eM, ahh, ahi)
	a = m.M
	if ahj < 0 {
		goto a9
	}
	CB = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[123])))
	ahl = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[48])))
	ahm = m.Env.PyDict_SetItem(m, eM, ahk, ahl)
	a = m.M
	if ahm < 0 {
		goto a9
	}
	iV = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[246])))
	CC = 0
	aho = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[126])))
	ahp = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[15])))
	ahq = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[247])))
	fB = Fn9225(m, iV+779104, ahn, CC, aho, ahp, ahq)
	a = m.M
	if fB == CC {
		goto a9
	}
	ahr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+76)) = eM
	iW = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iW {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iW + 1
	if iW == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iW
	if iW != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ba:
	CD = m.G1
	ahs = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[15])))
	aht = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[246])))
	ahu = m.Env.PyDict_SetItem(m, ahs, aht, fB)
	a = m.M
	if 0 <= ahu {
		goto hq
	}
	cO = 1
	cP = 0
	cQ = m0
	cR = fB
	goto c
a9:
	dh = 1
	di = eM
	dj = m0
	goto h
hq:
	CE = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < CE {
		goto e9
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = CF
	if CF != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
e9:
	f5 = 998
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		DX = f5
		goto fa
	}
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[91])))
	hM = Fn9222(m, ahw)
	a = m.M
	if hM == 0 {
		goto bb
	}
	ahx = m.G24
	ahy = m.Env.PyDict_SetItem(m, b7, ahx, hM)
	a = m.M
	if 0 <= ahy {
		goto hr
	}
	cO = 1
	cP = hM
	cQ = f5
	cR = b7
	goto c
fa:
	dh = 1
	di = 0
	dj = DX
	goto h
bb:
	cO = 1
	cP = 0
	cQ = f5
	cR = b7
	goto c
hr:
	CG = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < CG {
		goto fb
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = CH
	if CH != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
fb:
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[90])))
	hN = Fn9222(m, ahA)
	a = m.M
	if hN == 0 {
		CI = 0
		D1 = 1
		D2 = CI
		D3 = f5
		D4 = b7
		D5 = CI
		goto e1
	}
	ahB = m.G23
	ahC = m.Env.PyDict_SetItem(m, b7, ahB, hN)
	a = m.M
	if !(0 <= ahC) {
		cO = 1
		cP = hN
		cQ = f5
		cR = b7
		goto c
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < CJ {
		goto fc
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = CK
	if CK != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
fc:
	ahD = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(ahD)+uint32(_consts[37])))
	f6 = Fn9222(m, ahE)
	a = m.M
	if f6 == 0 {
		goto bb
	}
	ahF = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[248])))
	hO = Fn9222(m, ahG)
	a = m.M
	if hO == 0 {
		cO = 1
		cP = f6
		cQ = f5
		cR = b7
		goto c
	}
	ahH = m.Env.PyDict_SetItem(m, b7, f6, hO)
	a = m.M
	if !(0 <= ahH) {
		bt = 0
		dk = 1
		dl = b
		dm = f6
		dn = f5
		do = bt
		dp = bt
		dq = b7
		dr = bt
		ds = bt
		dt = bt
		du = bt
		dv = bt
		dw = bt
		dx = bt
		dy = bt
		dz = bt
		dA = bt
		dB = bt
		dC = bt
		dD = bt
		dE = bt
		dF = bt
		dG = hO
		goto i
	}
	CL = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < CL {
		goto fd
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = CM
	if CM != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
fd:
	CN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < CN {
		goto fe
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = CO
	if CO != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
fe:
	CP = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[15])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[249])))
	ahK = m.Env.PyDict_SetItem(m, ahI, ahJ, b7)
	a = m.M
	if ahK < 0 {
		goto bb
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < CQ {
		goto ff
	}
	CR = CQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = CR
	if CR != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ff:
	m1 = 1001
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		eR = m1
		goto n
	}
	CS = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[250])))
	ahM = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[48])))
	ahN = m.Env.PyDict_SetItem(m, cK, ahL, ahM)
	a = m.M
	if ahN < 0 {
		goto y
	}
	CT = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[251])))
	ahP = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[75])))
	ahQ = m.Env.PyDict_SetItem(m, cK, ahO, ahP)
	a = m.M
	if ahQ < 0 {
		goto y
	}
	CU = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[252])))
	ahS = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[137])))
	ahT = m.Env.PyDict_SetItem(m, cK, ahR, ahS)
	a = m.M
	if ahT < 0 {
		goto y
	}
	CV = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[253])))
	ahV = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[131])))
	ahW = m.Env.PyDict_SetItem(m, cK, ahU, ahV)
	a = m.M
	if ahW < 0 {
		goto y
	}
	CW = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[123])))
	ahY = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[254])))
	ahZ = m.Env.PyDict_SetItem(m, cK, ahX, ahY)
	a = m.M
	if ahZ < 0 {
		goto y
	}
	iX = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[255])))
	CX = 0
	ah1 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[126])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[15])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[256])))
	eN = Fn9225(m, iX+779120, ah0, CX, ah1, ah2, ah3)
	a = m.M
	if eN == CX {
		goto y
	}
	ah4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	ah5 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(eN)+64)) = m2
	CY = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < CY {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = CY + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = cK
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = iY + 1
	if iY == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = iY
	if iY != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bc:
	CZ = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[15])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[255])))
	ah8 = m.Env.PyDict_SetItem(m, ah6, ah7, eN)
	a = m.M
	if 0 <= ah8 {
		goto ht
	}
	a1 = 0
	dk = 1
	dl = b
	dm = a1
	dn = m1
	do = a1
	dp = a1
	dq = a1
	dr = a1
	ds = a1
	dt = a1
	du = a1
	dv = a1
	dw = a1
	dx = a1
	dy = a1
	dz = a1
	dA = a1
	dB = a1
	dC = a1
	dD = a1
	dE = a1
	dF = a1
	dG = eN
	goto i
y:
	cO = 1
	cP = 0
	cQ = m1
	cR = cK
	goto c
ht:
	C0 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < C0 {
		goto fg
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = C1
	if C1 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
fg:
	m3 = 1030
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		eR = m3
		goto n
	}
	C2 = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[250])))
	aia = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[48])))
	aib = m.Env.PyDict_SetItem(m, ef, ah9, aia)
	a = m.M
	if aib < 0 {
		goto ab
	}
	C3 = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[251])))
	aid = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[75])))
	aie = m.Env.PyDict_SetItem(m, ef, aic, aid)
	a = m.M
	if aie < 0 {
		goto ab
	}
	C4 = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[123])))
	aig = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[257])))
	aih = m.Env.PyDict_SetItem(m, ef, aif, aig)
	a = m.M
	if aih < 0 {
		goto ab
	}
	iZ = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[258])))
	C5 = 0
	aij = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[126])))
	aik = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[15])))
	ail = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[259])))
	fC = Fn9225(m, iZ+779136, aii, C5, aij, aik, ail)
	a = m.M
	if fC == C5 {
		goto ab
	}
	aim = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+76)) = ef
	i0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < i0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = i0 + 1
	if i0 == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = i0
	if i0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bd:
	C6 = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[15])))
	aio = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[258])))
	aip = m.Env.PyDict_SetItem(m, ain, aio, fC)
	a = m.M
	if 0 <= aip {
		goto hu
	}
	cO = 1
	cP = 0
	cQ = m3
	cR = fC
	goto c
ab:
	a3 = 0
	dk = 1
	dl = b
	dm = a3
	dn = m3
	do = a3
	dp = a3
	dq = a3
	dr = a3
	ds = a3
	dt = a3
	du = a3
	dv = a3
	dw = a3
	dx = a3
	dy = a3
	dz = a3
	dA = a3
	dB = a3
	dC = a3
	dD = a3
	dE = a3
	dF = a3
	dG = ef
	goto i
hu:
	C7 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < C7 {
		goto fh
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = C8
	if C8 != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
fh:
	m4 = 1150
	eO = m.Env.PyDict_New(m)
	a = m.M
	if eO == 0 {
		eR = m4
		goto n
	}
	C9 = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[236])))
	air = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[137])))
	ais = m.Env.PyDict_SetItem(m, eO, aiq, air)
	a = m.M
	if ais < 0 {
		goto be
	}
	Da = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[123])))
	aiu = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[137])))
	aiv = m.Env.PyDict_SetItem(m, eO, ait, aiu)
	a = m.M
	if aiv < 0 {
		goto be
	}
	i1 = m.G1
	aiw = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[260])))
	Db = 0
	aix = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[126])))
	aiy = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[15])))
	aiz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[261])))
	fD = Fn9225(m, i1+779152, aiw, Db, aix, aiy, aiz)
	a = m.M
	if fD == Db {
		goto be
	}
	aiA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+76)) = eO
	i2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i2 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i2 + 1
	if i2 == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i2
	if i2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bf:
	Dc = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[15])))
	aiC = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[260])))
	aiD = m.Env.PyDict_SetItem(m, aiB, aiC, fD)
	a = m.M
	if 0 <= aiD {
		goto hv
	}
	a2 = 0
	dk = 1
	dl = b
	dm = a2
	dn = m4
	do = a2
	dp = a2
	dq = a2
	dr = a2
	ds = a2
	dt = a2
	du = a2
	dv = a2
	dw = a2
	dx = a2
	dy = a2
	dz = a2
	dA = a2
	dB = a2
	dC = a2
	dD = a2
	dE = a2
	dF = a2
	dG = fD
	goto i
be:
	cO = 1
	cP = 0
	cQ = m4
	cR = eO
	goto c
hv:
	Dd = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < Dd {
		goto fi
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = De
	if De != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
fi:
	aiE = m.G17
	aiF = *(*int32)(unsafe.Add(a, uint32(aiE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aiF
	kM = 1157
	b8 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if b8 == 0 {
		DX = kM
		goto fa
	}
	Df = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Df {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = Df + 1
hw:
	bD = Fn9230(m, b8)
	a = m.M
	if bD != 0 {
		goto hx
	}
	m6 = 1
	m7 = 0
	m8 = b8
fj:
	DT = m6
	DU = m7
	DV = 0
	DW = m8
hy:
	bF = 0
	dk = DT
	dl = b
	dm = DU
	dn = kM
	do = bF
	dp = DV
	dq = DW
	dr = bF
	ds = bF
	dt = bF
	du = bF
	dv = bF
	dw = bF
	dx = bF
	dy = bF
	dz = bF
	dA = bF
	dB = bF
	dC = bF
	dD = bF
	dE = bF
	dF = bF
	dG = b8
	goto i
hx:
	Dg = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Dg {
		goto fk
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Dh
	if Dh != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fk:
	cr = Fn9231(m, bD)
	a = m.M
	if cr == 0 {
		m6 = 1
		m7 = bD
		m8 = 0
		goto fj
	}
	m5 = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[262])))
	aiG = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[126])))
	aiH = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[263])))
	bT = Fn9232(m, cr, bD, Di, Di, aiG, aiH)
	a = m.M
	if bT == 0 {
		m6 = 1
		m7 = bD
		m8 = cr
		goto fj
	}
	if bD == b8 {
		goto hz
	}
	aiI = m.G1
	aiJ = m.Env.PyDict_SetItemString(m, bT, aiI+79956, b8)
	a = m.M
	if !(0 <= aiJ) {
		DT = 1
		DU = bD
		DV = bT
		DW = cr
		goto hy
	}
hz:
	Dj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Dj {
		goto fl
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Dk
	if Dk != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fl:
	eP = m.Env.PyDict_New(m)
	a = m.M
	if eP == 0 {
		ol = 1
		om = bD
		on = 1162
		oo = bT
		op = cr
		goto bk
	}
	Dl = m.G1
	aiK = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[264])))
	aiL = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[137])))
	aiM = m.Env.PyDict_SetItem(m, eP, aiK, aiL)
	a = m.M
	if aiM < 0 {
		goto bg
	}
	Dm = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[123])))
	aiO = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[124])))
	aiP = m.Env.PyDict_SetItem(m, eP, aiN, aiO)
	a = m.M
	if aiP < 0 {
		goto bg
	}
	i3 = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[265])))
	Dn = 0
	aiR = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[126])))
	aiS = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[15])))
	aiT = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[266])))
	eQ = Fn9225(m, i3+779168, aiQ, Dn, aiR, aiS, aiT)
	a = m.M
	if eQ == Dn {
		goto bg
	}
	aiU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+76)) = eP
	i4 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i4 + 1
	if i4 == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i4
	if i4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
bh:
	aiV = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aiW = m.G10
	aiX = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[267])))
	if aiV != aiW {
		goto hA
	}
	aiY = m.Env.PyDict_SetItem(m, bT, Do, eQ)
	a = m.M
	Dp = aiY
hB:
	if 0 <= Dp {
		goto hC
	}
	lo = 1
	lp = bD
	lq = 1162
	lr = bT
	ls = cr
	lt = eQ
	goto ad
bg:
	bE = 0
	dk = 1
	dl = b
	dm = bD
	dn = 1162
	do = bE
	dp = bT
	dq = cr
	dr = bE
	ds = bE
	dt = bE
	du = bE
	dv = bE
	dw = bE
	dx = bE
	dy = bE
	dz = bE
	dA = bE
	dB = bE
	dC = bE
	dD = bE
	dE = bE
	dF = bE
	dG = eP
	goto i
hA:
	aiZ = m.Env.PyObject_SetItem(m, bT, Do, eQ)
	a = m.M
	Dp = aiZ
	goto hB
hC:
	Dq = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < Dq {
		goto fm
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = Dr
	if Dr != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
fm:
	ai0 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[262])))
	f7 = Fn9233(m, cr, ai1, bD, bT)
	a = m.M
	if f7 != 0 {
		goto hD
	}
	DL = 1
	DM = bD
	DN = kM
	DO = bT
	DP = cr
	DQ = 0
hE:
	i5 = 0
	OC = DL
	OD = b
	OE = DM
	OF = DN
	OG = i5
	OH = DO
	OI = DP
	OJ = i5
	OK = i5
	OL = i5
	OM = i5
	ON = DQ
	goto fz
hF:
	DR = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < DR {
		eX = b
		goto p
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = DS
	if DS != 0 {
		eX = b
		goto p
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
	eX = b
	goto p
hD:
	ai2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f7)
	a = m.M
	Ds = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[15])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[262])))
	ai5 = m.Env.PyDict_SetItem(m, ai3, ai4, f7)
	a = m.M
	if !(0 <= ai5) {
		lo = 1
		lp = bD
		lq = kM
		lr = bT
		ls = cr
		lt = f7
		goto ad
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Dt {
		goto fn
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Du
	if Du != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
fn:
	Dv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Dv {
		goto fo
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Dw
	if Dw != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fo:
	Dx = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Dx {
		goto fp
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Dy
	if Dy != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fp:
	Dz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Dz {
		goto fq
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = DA
	if DA != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
fq:
	hP = m.Env.PyDict_New(m)
	a = m.M
	if hP != 0 {
		goto hG
	}
	DB = 0
	DC = 1
	DG = DC
	DH = DB
	DI = DC
	DJ = DB
hH:
	DK = 0
	DL = DG
	DM = DH
	DN = DI
	DO = DK
	DP = DK
	DQ = DJ
	goto hE
hG:
	DD = 0
	DE = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[15])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[268])))
	ai8 = m.Env.PyDict_SetItem(m, ai6, ai7, hP)
	a = m.M
	if DD <= ai8 {
		goto hF
	}
	DF = 1
	DG = DF
	DH = hP
	DI = DF
	DJ = DD
	goto hH
bt:
	a9 = 1
	W = i
	aa = j
	ba = k
	ab = l
	ac = n
	ad = o
	ae = p
	af = q
	ag = r
	ah = s
	ai = t
	aj = u
	ak = v
	al = w
	am = x
	an = y
	ao = z
	ap = A
	aq = B
	ar = C
	as = D
	at = E
	au = F
	av = G
	aw = H
	ax = I
	goto b
fT:
	NZ = NX + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = NZ
	if NZ == 0 {
		goto fS
	}
	ok = oj
	goto aC
fE:
	ajg = m.Env.PyErr_Occurred(m)
	a = m.M
	if ajg != 0 {
		eX = W
		goto p
	}
	ajh = m.G1
	aji = m.G3
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)))
	m.Env.PyErr_SetString(m, ajj, ajh+70760)
	a = m.M
	eX = W
	goto p
fG:
	QV = 0
	goto fH
}
