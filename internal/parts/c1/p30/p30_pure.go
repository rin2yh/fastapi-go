//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p29"
	"unsafe"
)

func Fn1070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var gz, pY, b, gA, gB, pZ, eb, p0, bG, gC, gD, p1, p2, p3, gE, ec int32
	var an, p4, p5, cS, ed, gF, gG, gH, gI, gJ, bk, gK, gL, gM, p6, gN int32
	var gO, ee, gP, gQ, gR, e, gS, gT, gU, k, gV, gW, p7, p8, ef, gX int32
	var gY, p9, R, eg, gZ, qa, qb, qc, qd, g0, g1, qe, cT, g2, g3, g4 int32
	var cU, g5, cV, qf, qg, ao, qh, g6, qi, g7, qj, qk, x, g8, g9, ql int32
	var cW, ha, cX, qm, qn, ap, hb, qo, qp, hc, qq, qr, qs, qt, qu, qv int32
	var cY, eh, hd, he, hf, hg, hh, bH, hi, hj, qw, qx, hk, hl, hm, hn int32
	var ho, ei, ej, hp, hq, hr, hs, ht, qy, qz, qA, qB, qC, hu, qD, qE int32
	var bI, aq, ek, qF, hv, qG, hw, qH, qI, I, el, hx, hy, em, qJ, hz int32
	var qK, hA, qL, qM, hB, hC, qN, qO, qP, qQ, hD, hE, hF, hG, qR, y int32
	var en, hH, hI, eo, qS, qT, c, u, hJ, hK, ep, hL, hM, qU, qV, qW int32
	var cZ, hN, hO, hP, hQ, hR, qX, qY, qZ, hS, hT, eq, hU, hV, hW, q0 int32
	var q1, q2, q3, q4, q5, q6, f, hX, hY, bJ, q7, hZ, q8, q9, er, h0 int32
	var ra, h1, S, rb, rc, rd, re, rf, c0, h2, h3, rg, h4, rh, c1, es int32
	var h5, h6, h7, h8, h9, bK, ia, et, eu, ev, ri, rj, ib, ic, rk, rl int32
	var rm, rn, ro, rp, rq, id, rr, rs, rt, ru, rv, ie, rw, rx, ry, rz int32
	var T, rA, rB, rC, rD, rE, c2, ig, ih, ar, ii, rF, rG, h, ew, ij int32
	var ik, bL, il, c3, rH, rI, as, rJ, im, rK, in, rL, rM, z, io, ip int32
	var rN, c4, iq, c5, rO, rP, at, ir, rQ, rR, is, rS, rT, rU, rV, rW int32
	var rX, c6, ex, it, iu, iv, iw, ix, bM, iy, iz, rY, rZ, iA, iB, iC int32
	var iD, iE, ey, ez, iF, iG, r0, r1, d, iH, r2, r3, r4, r5, r6, iI int32
	var iJ, bN, eA, iK, r7, iL, r8, r9, sa, iM, sb, iN, iO, sc, sd, bO int32
	var iP, c7, c8, iQ, se, eB, sf, bP, iR, iS, sg, sh, si, iT, aA, iU int32
	var sj, iV, eC, iW, iX, iY, iZ, i0, sk, bQ, eD, i1, sl, i2, sm, sn int32
	var so, i3, sp, sq, sr, ss, i4, i5, st, su, bR, eE, eF, aB, i6, sv int32
	var eG, sw, bS, i7, i8, sx, sy, sz, i9, eH, ja, jb, jc, jd, je, eI int32
	var jf, jg, jh, ji, jj, jk, sA, sB, jl, jm, jn, jo, sC, eJ, jp, sD int32
	var sE, jq, eK, jr, js, jt, sF, sG, c9, bl, da, ju, sH, jv, sI, sJ int32
	var sK, sL, A, eL, jw, jx, jy, sM, sN, au, jz, sO, sP, jA, sQ, sR int32
	var sS, sT, jB, jC, eM, jD, jE, sU, sV, sW, eN, jF, db, jG, jH, jI int32
	var jJ, jK, sX, sY, sZ, bT, jL, jM, jN, jO, dc, s0, s1, eO, jP, eP int32
	var eQ, jQ, jR, jS, jT, g, l, j, jU, s2, jV, bU, s3, s4, bm, dd int32
	var jW, jX, jY, jZ, j0, j1, j2, s5, j3, s6, j4, s7, s8, eR, bn, bV int32
	var j5, s9, eS, ta, bW, j6, j7, tb, tc, td, j8, U, te, j9, tf, ka int32
	var tg, th, J, kb, kc, ti, tj, de, eT, kd, ke, kf, kg, bo, kh, ki int32
	var kj, tk, tl, tm, kk, kl, eU, km, kn, df, ko, dg, tn, kp, kq, eV int32
	var kr, ks, to, kt, tp, ku, tq, tr, kv, kw, ts, tt, p, kx, ky, aC int32
	var dh, tu, eW, aD, tv, kz, eX, kA, eY, kB, tw, eZ, bp, bq, kC, kD int32
	var tx, e0, ty, bX, kE, kF, tz, tA, tB, kG, e1, aE, tC, kH, tD, kI int32
	var tE, tF, B, e2, kJ, kK, kL, tG, tH, br, tI, tJ, bY, kM, kN, kO int32
	var tK, tL, bs, bZ, kP, kQ, e3, e4, kR, kS, aF, di, dj, dk, tM, dl int32
	var kT, kU, kV, kW, kX, kY, q, kZ, tN, tO, k0, k1, e5, k2, tP, e6 int32
	var e7, k3, tQ, e8, dm, k4, tR, k5, dn, k6, k7, b0, tS, tT, tU, tV int32
	var e9, k8, k9, tW, tX, tY, do, la, dp, lb, b1, lc, b2, ld, fa, fb int32
	var fc, fd, fe, le, lf, o, ff, lg, lh, li, tZ, t0, b3, aG, t1, aH int32
	var t2, b4, t3, b5, t4, t5, lj, lk, b6, V, K, L, fg, t6, ll, t7 int32
	var lm, t8, t9, ln, lo, ua, lp, ub, lq, uc, ud, lr, fh, ue, ls, uf int32
	var lt, ug, uh, aI, lu, fi, fj, lv, lw, fk, ui, uj, b7, fl, lx, ly int32
	var lz, lA, lB, dq, lC, lD, aJ, bt, b8, i, bu, uk, ul, um, un, lE int32
	var lF, lG, b9, bv, dr, lH, uo, fm, up, ca, lI, lJ, uq, ur, us, lK int32
	var fn, lL, ds, lM, lN, lO, fo, lP, lQ, lR, ut, uu, W, X, uv, uw int32
	var dt, fp, lS, lT, lU, lV, cb, fq, lW, lX, ux, lY, lZ, cc, Y, l2 int32
	var uy, uz, l3, l4, du, l5, uA, l6, fr, l7, l8, cd, uB, uC, uD, uE int32
	var fs, l9, ma, uF, uG, uH, ce, mb, ft, mc, fu, fv, md, me, v, fw int32
	var mf, mg, fx, uI, fy, bw, mh, mi, mj, mk, ml, uJ, mm, mn, uK, uL int32
	var uM, mo, uN, uO, mp, mq, bx, mr, ms, mt, mu, uP, dv, uQ, uR, Z int32
	var by, uS, uT, dw, fz, mv, mw, mx, my, cf, fA, mz, mA, uU, uV, uW int32
	var mB, mC, bz, mD, C, fB, mE, mF, mG, uX, uY, cg, dx, mH, mI, mJ int32
	var mK, mL, uZ, u0, aa, mM, mN, mO, u1, mP, mQ, u2, u3, u4, u5, u6 int32
	var dy, fC, mR, mS, mT, mU, ch, fD, mV, mW, u7, mX, mY, fE, ci, fF int32
	var mZ, u8, u9, av, m0, va, vb, fG, fH, m1, m2, m3, m4, cj, fI, m5 int32
	var m6, vc, m7, m8, dz, m9, na, fJ, vd, ve, vf, fK, nb, nc, vg, vh int32
	var vi, vj, nd, ne, nf, ck, ng, fL, vk, vl, bA, nh, vm, ni, fM, nj int32
	var nk, nl, nm, vn, nn, vo, no, vp, vq, aK, np, dA, vr, vs, aw, vt int32
	var nq, vu, nr, vv, vw, ab, ns, nt, vx, vy, bB, cl, nu, nv, fN, fO int32
	var nw, nx, aL, dB, dC, dD, vz, vA, vB, vC, ny, nz, fP, nA, vD, nB int32
	var nC, fQ, nD, nE, fR, nF, vE, fS, nG, vF, fT, dE, fU, fV, nH, nI int32
	var nJ, nK, nL, nM, nN, dF, nO, nP, nQ, nR, nS, nT, nU, r, s, nV int32
	var D, E, nW, cm, cn, co, cp, nX, nY, nZ, n0, n1, cq, dG, dH, cr int32
	var n2, n3, n4, vG, vH, vI, vJ, vK, cs, n5, N, O, P, dI, n6, n7 int32
	var n8, n9, oa, ob, oc, ax, dJ, od, oe, of, og, oh, dK, oi, oj, fW int32
	var ok, vL, n, vM, aM, vN, F, vO, vP, vQ, ct, fX, fY, ol, om, fZ int32
	var f0, on, f1, vR, f2, oo, vS, op, f3, oq, f4, f5, or, os, f6, ot int32
	var vT, w, dL, vU, vV, ou, f7, ov, vW, G, vX, cu, ow, vY, ox, vZ int32
	var oy, v0, v1, bC, f8, v2, v3, f9, ay, oz, oA, oB, v4, v5, oC, v6 int32
	var v7, v8, v9, wa, wb, ga, gb, oD, oE, oF, oG, oH, gc, cv, oI, cw int32
	var oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, dM, dN, dO int32
	var dP, oW, dQ, oX, oY, oZ, o0, o1, o2, o3, az, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, o4, o5, ac, ad, ae, af, ag int32
	var o6, gd, ge, gf, gg, gh, gi, gj, ah, o7, o8, bD, bE, gk, gl, gm int32
	var aN, aO, aP, aQ, gn, gp, gq, gr, gs, Q, gt, gu, gv, gw, o9, pa int32
	var pb, pc, cL, cM, cN, cO, H, cP, cQ, pd, gx, dR, dS, pe, pf, pg int32
	var aR, aS, aT, aU, t, aV, ai, aj, ak, al, bF, aW, aX, aY, aZ, am int32
	var a0, a1, a2, a3, a4, a5, a6, a7, dT, ph, pi, pj, pk, dU, pl, pm int32
	var pn, po, dV, pp, pq, pr, ps, pt, pu, pv, pw, px, gy, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, py, pz, a8, ea, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, pA, pB, pC, pD, pE, pF int32
	var pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV int32
	var pW, pX int32
	var wc, wd, cR float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qt, qC, qZ, q4, rV, sL, sT, sZ, tV, tY, uE, uH, uM, u4, vK, v9
	gz = 0
	pY = m.G0
	b = pY - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gA {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA + 1
ch:
	gB = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[0])))
	eb = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[1])))
	p0 = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, pZ, eb, p0)
	a = m.M
	if bG == 0 {
		goto ci
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = gC + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bG
	an = bG
ck:
	p4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p5 = m.G32
	if p4 == p5 {
		goto cl
	}
	gJ = an
	bk = 0
	gK = b + 252
	gL = -2147483648
cm:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bk
	p6 = Fn770(m, gJ, gK, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = p6
	if bk == gM {
		goto C
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		goto C
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	if gO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
C:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gP = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gP {
		goto aw
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = gQ
	if gQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aw:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	e = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if e != 0 {
		goto cn
	}
	gS = gR
co:
	gT = gS
	gU = 1084
cp:
	k = 0
	aV = l0
	ai = k
	aj = k
	ak = k
	al = gT
	bF = gU
	aW = k
	aX = k
	aY = k
	aZ = k
	am = k
	a0 = k
	a1 = k
	a2 = k
	a3 = k
	a4 = k
	a5 = k
	a6 = k
	a7 = k
n:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dT == 0 {
		goto D
	}
	ph = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < ph {
		goto D
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pi
	if pi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	pj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < pj {
		goto E
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = pk
	if pk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dU == 0 {
		goto F
	}
	pl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pl {
		goto F
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = pm
	if pm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
F:
	if ak == 0 {
		goto G
	}
	pn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < pn {
		goto G
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = po
	if po != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dV == 0 {
		goto H
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pp {
		goto H
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pq
	if pq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
H:
	if am == 0 {
		goto I
	}
	pr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pr {
		goto I
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ps
	if ps != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	if ai == 0 {
		goto J
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < pt {
		goto J
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = pu
	if pu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	if aj == 0 {
		goto K
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pv {
		goto K
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pw
	if pw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	px = m.G1
	Fn778(m, px+73934, bF, px+2244)
	a = m.M
	gy = 0
	if aZ == gy {
		a8 = aV
		ea = gy
		a9 = aW
		ba = aX
		bb = aY
		bc = a0
		bd = a1
		be = a2
		bf = a3
		bg = a4
		bh = a5
		bi = a6
		bj = a7
		goto L
	}
	dW = aV
	dX = gy
	dY = aW
	dZ = aX
	d0 = aY
	d1 = aZ
	d2 = a0
	d3 = a1
	d4 = a2
	d5 = a3
	d6 = a4
	d7 = a5
	d8 = a6
	d9 = a7
cq:
	py = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < py {
		a8 = dW
		ea = dX
		a9 = dY
		ba = dZ
		bb = d0
		bc = d2
		bd = d3
		be = d4
		bf = d5
		bg = d6
		bh = d7
		bi = d8
		bj = d9
		goto L
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pz
	if pz != 0 {
		a8 = dW
		ea = dX
		a9 = dY
		ba = dZ
		bb = d0
		bc = d2
		bd = d3
		be = d4
		bf = d5
		bg = d6
		bh = d7
		bi = d8
		bj = d9
		goto L
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	a8 = dW
	ea = dX
	a9 = dY
	ba = dZ
	bb = d0
	bc = d2
	bd = d3
	be = d4
	bf = d5
	bg = d6
	bh = d7
	bi = d8
	bj = d9
L:
	if a9 == 0 {
		goto M
	}
	pA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pA {
		goto M
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pB
	if pB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
M:
	if bj == 0 {
		goto N
	}
	pC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pC {
		goto N
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pD
	if pD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
N:
	if ba == 0 {
		goto O
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pE {
		goto O
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pF
	if pF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
O:
	if bi == 0 {
		goto P
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < pG {
		goto P
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = pH
	if pH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	if bb == 0 {
		goto Q
	}
	pI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pI {
		goto Q
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pJ
	if pJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Q:
	if bh == 0 {
		goto R
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pK {
		goto R
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pL
	if pL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
R:
	if bg == 0 {
		goto S
	}
	pM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pM {
		goto S
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pN
	if pN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	if bf == 0 {
		goto T
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pO {
		goto T
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pP
	if pP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
T:
	if be == 0 {
		goto U
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pQ {
		goto U
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pR
	if pR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
U:
	if bd == 0 {
		goto V
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pS {
		goto V
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pT
	if pT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
V:
	if bc == 0 {
		goto W
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pU {
		goto W
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pV
	if pV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
W:
	if a8 == 0 {
		goto X
	}
	pW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pW {
		goto X
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pX
	if pX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	m.G0 = b + 272
	return ea
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l0
	gV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gV {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gV + 1
cr:
	gW = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l0
	ef = m.Env.PyObject_VectorcallMethod(m, p8, b+248, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ef
	gX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gX {
		R = ef
		goto ax
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gY
	if gY != 0 {
		R = ef
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	R = p9
ax:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eg
	gZ = 1085
	if R == eg {
		cP = eg
		cQ = gZ
		goto o
	}
	qa = m.G26
	if R == qa {
		goto ay
	}
	qb = m.G14
	if R == qb {
		goto ay
	}
	qc = m.G5
	if R != qc {
		goto cs
	}
ay:
	qd = m.G26
	cT = R
	g2 = base.B2i32(R != qd)
ct:
	g3 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < g3 {
		goto az
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = g4
	if g4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
az:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	if g2 == cU {
		goto cu
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g5
	cV = 1086
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[4])))
	ao = Fn767(m, qg)
	a = m.M
	if ao == g5 {
		cP = cU
		cQ = cV
		goto o
	}
	qh = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[5])))
	qi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if g7 == 0 {
		goto cv
	}
	qj = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, ao, g6)
	a = m.M
	x = qj
cw:
	if x != 0 {
		goto cx
	}
	aR = cU
	aS = 0
	aT = ao
	aU = cV
h:
	t = 0
	aV = l0
	ai = t
	aj = aR
	ak = aS
	al = aT
	bF = aU
	aW = t
	aX = t
	aY = t
	aZ = e
	am = t
	a0 = t
	a1 = t
	a2 = t
	a3 = t
	a4 = t
	a5 = t
	a6 = t
	a7 = t
	goto n
ci:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto aA
	}
	p1 = m.G20
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_GivenExceptionMatches(m, gD, p2)
	a = m.M
	if p3 != 0 {
		goto cy
	}
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gE
	gS = gE
	goto co
aA:
	ec = Fn781(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ec
	if ec != 0 {
		an = ec
		goto ck
	}
	gT = 0
	gU = 1084
	goto cp
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cl:
	cS = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(an)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < gF {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = gF + 1
cz:
	gG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gG {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gG + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cS
	gH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gH {
		goto aB
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gI
	if gI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	gJ = cS
	bk = ed
	gK = b + 248
	gL = 1
	goto cm
aC:
	aR = 0
	aS = pe
	aT = pf
	aU = pg
	goto h
u:
	pe = 0
	pf = dR
	pg = dS
	goto aC
Y:
	dR = 0
	dS = gx
	goto u
o:
	pd = 0
	aR = cP
	aS = pd
	aT = pd
	aU = cQ
	goto h
cs:
	g0 = 0
	g1 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if g1 < g0 {
		cP = g0
		cQ = gZ
		goto o
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cT = qe
	g2 = base.B2i32(g1 == 0)
	goto ct
cu:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+56))
	if hs == 0 {
		goto cB
	}
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	if ht != 0 {
		goto cC
	}
cB:
	qy = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qy
	qz = m.G1
	qA = m.G16
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.Env.PyErr_Format(m, qB, qz+71074, b+16)
	a = m.M
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hu
	dR = hu
	dS = 1088
	goto u
cv:
	qk = m.Env.PyObject_GetAttr(m, ao, g6)
	a = m.M
	x = qk
	goto cw
cx:
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto aD
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aD:
	ql = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[6])))
	ha = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ha {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ha + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cW
	cX = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[7])))
	ap = m.Env.PyObject_VectorcallMethod(m, qn, b+248, int32(-2147483646), cX)
	a = m.M
	Fn744(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cX
	if ap == 0 {
		aR = cX
		aS = x
		aT = 0
		aU = 1087
		goto h
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qo = m.G33
	if hb == qo {
		goto cE
	}
	qp = m.G5
	if ap != qp {
		hc = m.G1
		qq = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hc + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
		qr = m.G16
		qs = *(*int32)(unsafe.Add(a, uint32(qr)))
		qt = m.Env.PyErr_Format(m, qs, hc+28805, b)
		a = m.M
		aR = cX
		aS = x
		aT = ap
		aU = 1087
		goto h
	}
cE:
	qu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qv = m.G32
	if qu == qv {
		goto cF
	}
	hh = 0
	bH = x
	hi = b + 252
	hj = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ap
	qw = Fn770(m, bH, hi, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn744(m, qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto aE
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	hm = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hm {
		goto aF
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hn
	if hn != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aF:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ho == 0 {
		gx = cV
		goto Y
	}
	ei = 0
	Fn813(m, ho, ei, ei)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hp = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hp {
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = hq
	if hq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dR = ei
	dS = cV
	goto u
cF:
	cY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cY
	eh = *(*int32)(unsafe.Add(a, uint32(x)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hd {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hd + 1
cH:
	he = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < he {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = he + 1
cI:
	hf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hf {
		goto aH
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hg
	if hg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	hh = cY
	bH = eh
	hi = b + 248
	hj = 2
	goto cG
cC:
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[8])))
	bI = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l0, qE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bI
	aq = 1088
	ek = 0
	if bI == ek {
		cP = ek
		cQ = aq
		goto o
	}
	qF = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[9])))
	qG = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if hw == 0 {
		goto cJ
	}
	qH = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, bI, hv)
	a = m.M
	I = qH
cK:
	if I == 0 {
		cP = ek
		cQ = aq
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hx {
		goto aI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hy
	if hy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aI:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = em
	qJ = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[10])))
	qK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(qK)+64))
	if hA == em {
		goto cL
	}
	qL = m.G1
	qM = m.Env.Py_EnterRecursiveCall(m, qL+14034)
	a = m.M
	if qM != 0 {
		goto Z
	}
	hB = 0
	hC = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, I, hz, hB)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hC == hB {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hC
cN:
	hF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hF {
		goto aJ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hG
	if hG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+268))
	y = m.Env.PyObject_GetIter(m, qR)
	a = m.M
	if y == 0 {
		gx = aq
		goto Y
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+268))
	hH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hH {
		goto aK
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = hI
	if hI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aK:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eo
	qS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+112))
	c = m.T0[qT].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if c == eo {
		goto cO
	}
	u = m.Env.PySequence_List(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = u
	if u != 0 {
		goto cP
	}
	aR = eo
	aS = c
	aT = y
	aU = aq
	goto h
cJ:
	qI = m.Env.PyObject_GetAttr(m, bI, hv)
	a = m.M
	I = qI
	goto cK
cL:
	hE = m.Env.PyObject_Call(m, I, hz, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hE
	if hE != 0 {
		goto cN
	}
	aR = em
	aS = I
	aT = 0
	aU = aq
	goto h
Z:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hD
	pe = I
	pf = hD
	pg = aq
	goto aC
cM:
	qN = m.Env.PyErr_Occurred(m)
	a = m.M
	if qN != 0 {
		goto Z
	}
	qO = m.G1
	qP = m.G24
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	m.Env.PyErr_SetString(m, qQ, qO+52893)
	a = m.M
	goto Z
cP:
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hS {
		goto aL
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	if hT != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eq
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+56))
	if hV == eq {
		goto cQ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	if hW != 0 {
		goto cR
	}
cQ:
	q0 = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q0
	q1 = m.G1
	q2 = m.G16
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, q1+71074, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	gt = eq
	gu = 1089
aM:
	pa = 0
	pb = gt
	pc = gu
cS:
	cL = 0
	cM = pa
	cN = pb
	cO = pc
v:
	H = 0
	aV = l0
	ai = H
	aj = cL
	ak = cM
	al = cN
	bF = cO
	aW = c
	aX = H
	aY = H
	aZ = e
	am = H
	a0 = H
	a1 = H
	a2 = H
	a3 = H
	a4 = H
	a5 = H
	a6 = H
	a7 = u
	goto n
cO:
	hJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aN:
	ep = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(ep)+88))
	if hL == 0 {
		goto p
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if hM == 0 {
		goto p
	}
	qU = m.G15
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = Fn802(m, hM, qV)
	a = m.M
	if qW == 0 {
		gx = aq
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ep)+88))
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(ep)+88)) = hN
	if cZ == hN {
		goto p
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hO {
		goto p
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hP
	if hP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
p:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hQ
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR + 29034
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, hR+55203, b+32)
	a = m.M
	dR = hQ
	dS = aq
	goto u
aa:
	pa = hY
	pb = 0
	pc = hX
	goto cS
ab:
	o9 = 0
	cL = gv
	cM = o9
	cN = o9
	cO = gw
	goto v
cR:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[8])))
	f = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, l0, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	hX = 1089
	hY = 0
	if f == hY {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = m.G25
	if bJ != q7 {
		goto cT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q8 = m.G25
	if hZ != q8 {
		goto cU
	}
	wc = *(*float64)(unsafe.Add(a, uint32(c)+8))
	wd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(wc, wd) != 0 {
		goto f
	}
	h = 1
a:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ij = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ij {
		goto aO
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ik
	if ik != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
aO:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bL
	if h == bL {
		goto cV
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = il
	c3 = 1090
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[4])))
	as = Fn767(m, rI)
	a = m.M
	if as == il {
		gv = bL
		gw = c3
		goto ab
	}
	rJ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[5])))
	rK = *(*int32)(unsafe.Add(a, uint32(as)+4))
	in = *(*int32)(unsafe.Add(a, uint32(rK)+72))
	if in == 0 {
		goto cW
	}
	rL = m.T0[in].(func(*base.Module, int32, int32) int32)(m, as, im)
	a = m.M
	z = rL
cX:
	if z != 0 {
		goto cY
	}
	cL = bL
	cM = as
	cN = 0
	cO = c3
	goto v
f:
	h = 0
	goto a
cZ:
	rF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	rG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = base.B2i32(rF-rG == 0)
	goto a
g:
	ii = 0
	if ar < ii {
		gv = ii
		gw = hX
		goto ab
	}
	h = ar
	goto a
i:
	T = m.Env.PyObject_RichCompare(m, c, f, int32(2))
	a = m.M
	if T == 0 {
		goto aa
	}
	rA = m.G26
	if T == rA {
		goto aP
	}
	rB = m.G14
	if T == rB {
		goto aP
	}
	rC = m.G5
	if T != rC {
		goto c0
	}
aP:
	rD = m.G26
	c2 = base.B2i32(T == rD)
c1:
	ig = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ig {
		ar = c2
		goto g
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ih
	if ih != 0 {
		ar = c2
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ar = c2
	goto g
cT:
	rg = m.G27
	if bJ != rg {
		goto c2
	}
	if c == f {
		h = 1
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rh = m.G27
	if h4 != rh {
		goto c3
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	es = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c1 != es {
		goto c4
	}
	bK = int32(uint32(c1) >> 3)
c5:
	if bK == 0 {
		h = 1
		goto a
	}
	if bK == 1 {
		goto cZ
	}
	ia = bK<<2 + 8
	et = f + ia
	eu = bK
	ev = c + ia
c6:
	ri = *(*int32)(unsafe.Add(a, uint32(ev)))
	rj = *(*int32)(unsafe.Add(a, uint32(et)))
	ib = ri - rj
	if uint32(eu) < 2 {
		goto c7
	}
	ic = -4
	if ib == 0 {
		et = et + ic
		eu = eu + -1
		ev = ev + ic
		goto c6
	}
c7:
	h = base.B2i32(ib == 0)
	goto a
cU:
	q9 = m.G27
	if hZ != q9 {
		goto i
	}
	cR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	er = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(er) {
		goto c8
	}
	h0 = 1
	ra = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_eq(cR, base.F64_convert_i32_s(ra*(h0-er&3))) != 0 {
		h = h0
		goto a
	}
	goto f
c8:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cR)<<1) {
		goto f
	}
	h1 = er & 3
	if base.F64_ge(cR, float64(0)) == 0 {
		goto c9
	}
	if 1 < uint32(h1) {
		goto f
	}
	if base.F64_lt(cR, float64(1.073741824e+09)) != 0 {
		goto f
	}
da:
	S = m.Env.PyObject_RichCompare(m, c, f, int32(2))
	a = m.M
	if S == 0 {
		goto aa
	}
	rb = m.G26
	if S == rb {
		goto aQ
	}
	rc = m.G14
	if S == rc {
		goto aQ
	}
	rd = m.G5
	if S != rd {
		goto db
	}
aQ:
	re = m.G26
	c0 = base.B2i32(S == re)
dc:
	h2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h2 {
		ar = c0
		goto g
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h3
	if h3 != 0 {
		ar = c0
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ar = c0
	goto g
c9:
	if h1 == 0 {
		goto f
	}
	if base.F64_gt(cR, float64(-1.073741824e+09)) != 0 {
		goto f
	}
	goto da
db:
	rf = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	c0 = rf
	goto dc
c2:
	rm = m.G33
	if bJ != rm {
		goto dd
	}
	if c != f {
		goto de
	}
	h = 1
	goto a
c3:
	rk = m.G25
	if h4 != rk {
		goto i
	}
	rl = Fn1071(m, c, f)
	a = m.M
	ar = rl
	goto g
c4:
	h5 = 3
	h6 = c1 & h5
	if h6 != es&h5 {
		h = 0
		goto a
	}
	h7 = 0
	h8 = 3
	h9 = int32(uint32(c1) >> (uint(h8) % 32))
	if base.B2i32(h9-int32(uint32(es)>>(uint(h8)%32)) != h7)&base.B2i32(h6 != 1) != 0 {
		h = h7
		goto a
	}
	bK = h9
	goto c5
dd:
	rq = m.G42
	if bJ != rq {
		goto df
	}
	if c != f {
		goto dg
	}
	h = 1
	goto a
de:
	rn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ro = m.G33
	if rn != ro {
		goto i
	}
	rp = m.Env.PyUnicode_Equal(m, c, f)
	a = m.M
	h = base.B2i32(rp != 0)
	goto a
df:
	rv = m.G38
	if bJ != rv {
		goto i
	}
	if c != f {
		goto dh
	}
	h = 1
	goto a
dg:
	id = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rr = m.G42
	if id == rr {
		rs = Fn1072(m, c, f)
		a = m.M
		h = rs
		goto a
	}
	rt = m.G38
	if id != rt {
		goto i
	}
	ru = Fn1073(m, c, f)
	a = m.M
	h = ru
	goto a
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rw = m.G38
	if ie == rw {
		rx = Fn1074(m, c, f)
		a = m.M
		h = rx
		goto a
	}
	ry = m.G42
	if ie != ry {
		goto i
	}
	rz = Fn1075(m, c, f)
	a = m.M
	h = rz
	goto a
c0:
	rE = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	c2 = rE
	goto c1
cV:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[11])))
	d = m.Env.PyUnicode_Join(m, r1, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d
	if d != 0 {
		goto di
	}
	gv = bL
	gw = 1092
	goto ab
cW:
	rM = m.Env.PyObject_GetAttr(m, as, im)
	a = m.M
	z = rM
	goto cX
cY:
	io = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < io {
		goto aR
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ip
	if ip != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aR:
	rN = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[6])))
	iq = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iq {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = iq + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c4
	c5 = 0
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[7])))
	at = m.Env.PyObject_VectorcallMethod(m, rP, b+248, int32(-2147483646), c5)
	a = m.M
	Fn744(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c5
	if at == 0 {
		cL = c5
		cM = 0
		cN = z
		cO = 1091
		goto v
	}
	ir = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rQ = m.G33
	if ir == rQ {
		goto dk
	}
	rR = m.G5
	if at != rR {
		is = m.G1
		rS = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = is + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = rS
		rT = m.G16
		rU = *(*int32)(unsafe.Add(a, uint32(rT)))
		rV = m.Env.PyErr_Format(m, rU, is+28805, b+240)
		a = m.M
		cL = c5
		cM = at
		cN = z
		cO = 1091
		goto v
	}
dk:
	rW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rX = m.G32
	if rW == rX {
		goto dl
	}
	ix = 0
	bM = z
	iy = b + 252
	iz = -2147483647
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = at
	rY = Fn770(m, bM, iy, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn744(m, rZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iA {
		goto aS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iB
	if iB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aS:
	iC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iC {
		goto aT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iD
	if iD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aT:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if iE != 0 {
		goto dn
	}
	gt = 0
	gu = c3
	goto aM
dl:
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c6
	ex = *(*int32)(unsafe.Add(a, uint32(z)+8))
	it = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < it {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = it + 1
do:
	iu = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < iu {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = iu + 1
dp:
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto aU
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	ix = c6
	bM = ex
	iy = b + 248
	iz = 2
	goto dm
dn:
	ey = 0
	Fn813(m, iE, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+268))
	iF = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iF {
		goto aV
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = iG
	if iG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	gt = ey
	gu = c3
	goto aM
di:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iH
	r2 = m.G5
	if d != r2 {
		goto dq
	}
	r3 = m.G1
	r4 = m.G16
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	m.Env.PyErr_SetString(m, r5, r3+106140)
	a = m.M
	r6 = m.G5
	iJ = r6
dr:
	gk = iH
	gl = 1093
	gm = iJ
aW:
	aN = 0
	aO = gk
	aP = gl
	aQ = gm
j:
	gn = 0
	gp = aN
	gq = aO
	gr = aP
	gs = aQ
aX:
	Q = 0
	aV = l0
	ai = Q
	aj = gn
	ak = gp
	al = gq
	bF = gr
	aW = c
	aX = gs
	aY = Q
	aZ = e
	am = Q
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = u
	goto n
ds:
	if 2 <= iI {
		goto dt
	}
	g = c
	l = 0
	j = u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	jU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jU {
		jV = g
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jU + 1
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jV = s2
du:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jV
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[9])))
	bm = m.Env.PyObject_VectorcallMethod(m, s4, b+248, int32(-2147483647), bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dd == bU {
		goto ac
	}
	jW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jW {
		goto ac
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jX
	if jX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ac:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jY
	jZ = 1100
	if bm == jY {
		ac = bU
		ad = jZ
		ae = g
		af = l
		ag = j
		goto e
	}
	j0 = m.Env.PyObject_Size(m, bm)
	a = m.M
	if j0 == -1 {
		ac = bU
		ad = jZ
		ae = g
		af = l
		ag = j
		goto e
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j1 {
		goto aY
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = j2
	if j2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	if j0 < 2 {
		goto aZ
	}
	s5 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[12])))
	s6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(s6)+72))
	if j4 == 0 {
		goto dv
	}
	s7 = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, e, j3)
	a = m.M
	eR = s7
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eR
	bn = 1101
	bV = 0
	if eR == bV {
		ac = bV
		ad = bn
		ae = g
		af = l
		ag = j
		goto e
	}
	j5 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[0])))
	eS = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[4])))
	ta = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, s9, eS, ta)
	a = m.M
	if bW == 0 {
		goto dx
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < j6 {
		U = bW
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = j6 + 1
	U = bW
a0:
	te = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[13])))
	tf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(tf)+72))
	if ka == 0 {
		goto dy
	}
	tg = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, U, j9)
	a = m.M
	J = tg
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = J
	if J != 0 {
		goto dA
	}
	gd = bV
	ge = U
	gf = 0
	gg = bn
	gh = g
	gi = l
	gj = j
a1:
	ah = 0
	aV = l0
	ai = ah
	aj = gd
	ak = ge
	al = gf
	bF = gg
	aW = gh
	aX = d
	aY = ah
	aZ = e
	am = ah
	a0 = ah
	a1 = ah
	a2 = ah
	a3 = ah
	a4 = ah
	a5 = ah
	a6 = gi
	a7 = gj
	goto n
dq:
	iI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iI != -1 {
		goto ds
	}
	iJ = d
	goto dr
k:
	aN = bD
	aO = 0
	aP = bE
	aQ = d
	goto j
a2:
	o8 = 0
	gn = o7
	gp = o8
	gq = o8
	gr = 1096
	gs = d
	goto aX
e:
	o6 = 0
	gd = ac
	ge = o6
	gf = o6
	gg = ad
	gh = ae
	gi = af
	gj = ag
	goto a1
dt:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eA = bN & 32
	switch int32(uint32(bN)>>2)&7 + -1 {
	case 0:
		goto dB
	case 1:
		goto dC
	default:
	}
	if eA == 0 {
		goto dD
	}
	if bN&64 != 0 {
		goto dE
	}
	iM = 28
dF:
	iN = d + iM
dG:
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	if iO != -1 {
		bO = iO
		goto q
	}
	gk = 0
	gl = 1094
	gm = d
	goto aW
q:
	iP = m.Env.PyUnicode_FromOrdinal(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iP
	c7 = 1094
	c8 = 0
	if iP == c8 {
		bD = c8
		bE = c7
		goto k
	}
	iQ = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[0])))
	eB = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[14])))
	sf = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, se, eB, sf)
	a = m.M
	if bP == 0 {
		goto dH
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iR {
		aA = bP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = iR + 1
	aA = bP
a3:
	iU = 0
	sj = *(*int32)(unsafe.Add(a, uint32(b)+268))
	iV = m.Env.PySequence_Contains(m, aA, sj)
	a = m.M
	if iU <= iV {
		goto dI
	}
	aN = iU
	aO = aA
	aP = c7
	aQ = d
	goto j
dJ:
	sc = *(*int32)(unsafe.Add(a, uint32(d)+28))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc))))
	bO = sd
	goto q
dC:
	if eA == 0 {
		goto dK
	}
	if bN&64 != 0 {
		goto dL
	}
	iL = 28
dM:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+iL))))
	bO = r8
	goto q
dB:
	if eA == 0 {
		goto dJ
	}
	if bN&64 != 0 {
		goto dN
	}
	iK = 28
dO:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+iK))))
	bO = r7
	goto q
dN:
	iK = 20
	goto dO
dK:
	r9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(r9))))
	bO = sa
	goto q
dL:
	iL = 20
	goto dM
dD:
	sb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iN = sb
	goto dG
dE:
	iM = 20
	goto dF
dH:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto dP
	}
	sg = m.G20
	sh = *(*int32)(unsafe.Add(a, uint32(sg)))
	si = m.Env.PyErr_GivenExceptionMatches(m, iS, sh)
	a = m.M
	if si == 0 {
		bD = c8
		bE = c7
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	iT = Fn781(m, eB)
	a = m.M
	if iT == 0 {
		bD = c8
		bE = c7
		goto k
	}
	aA = iT
	goto a3
dI:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	iW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iW {
		goto a4
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = iX
	if iX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
a4:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iZ {
		goto a5
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i0
	if i0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	if iV != 1 {
		g = c
		l = iY
		j = u
		goto w
	}
	sk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(sk) < 2 {
		goto dQ
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eD = bQ & 32
	switch int32(uint32(bQ)>>2)&7 + -1 {
	case 0:
		goto dR
	case 1:
		goto dS
	default:
	}
	if eD == 0 {
		goto dT
	}
	if bQ&64 != 0 {
		goto dU
	}
	i3 = 28
dV:
	i4 = d + i3
dW:
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	if i5 != -1 {
		bR = i5
		goto r
	}
	eN = 1095
a6:
	jF = 0
	aN = jF
	aO = jF
	aP = eN
	aQ = d
	goto j
dX:
	jL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jL {
		goto a7
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jM
	if jM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	jN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jN {
		goto a8
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jO
	if jO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a8:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dc
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[15])))
	eO = m.Env.PyNumber_Add(m, c, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eO
	jP = 1099
	if eO == dc {
		ac = dc
		ad = jP
		ae = c
		af = au
		ag = bT
		goto e
	}
	eP = m.Env.PyNumber_Add(m, eO, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eP
	if eP == 0 {
		ac = dc
		ad = jP
		ae = c
		af = au
		ag = bT
		goto e
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jQ {
		goto a9
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jR
	if jR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jS {
		goto ba
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jT
	if jT != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	g = eP
	l = au
	j = bT
	goto w
bb:
	gn = 0
	gp = A
	gq = au
	gr = bl
	gs = d
	goto aX
bc:
	bT = m.Env.PySequence_List(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bT
	if bT != 0 {
		goto dX
	}
	goto bb
l:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jJ
	jK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jK + 29034
	sX = m.G34
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = m.Env.PyErr_Format(m, sY, jK+55203, b+192)
	a = m.M
	gk = jJ
	gl = bl
	gm = d
	goto aW
dY:
	db = *(*int32)(unsafe.Add(a, uint32(eM)+88))
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(eM)+88)) = jG
	if db == jG {
		goto l
	}
	jH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < jH {
		goto l
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = jI
	if jI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto l
r:
	eE = 1095
	eF = 0
	aB = m.Env.PyUnicode_FromOrdinal(m, bR)
	a = m.M
	if aB == eF {
		bD = eF
		bE = eE
		goto k
	}
	i6 = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[14])))
	sw = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, sv, eG, sw)
	a = m.M
	if bS == 0 {
		goto dZ
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < i7 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = i7 + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bS
	ja = bS
d1:
	jb = 0
	jc = m.Env.PySequence_Contains(m, ja, aB)
	a = m.M
	if jc < jb {
		ji = jb
		goto bd
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jd {
		goto be
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = je
	if je != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jf = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < jf {
		goto bf
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = jg
	if jg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bf:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jh
	if jc == 1 {
		goto d2
	}
	g = c
	l = jh
	j = u
	goto w
d3:
	st = *(*int32)(unsafe.Add(a, uint32(d)+28))
	su = int32(*(*uint8)(unsafe.Add(a, uint32(st)+1)))
	bR = su
	goto r
dT:
	ss = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i4 = ss
	goto dW
dQ:
	sp = m.G1
	sq = m.G19
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	m.Env.PyErr_SetString(m, sr, sp+71790)
	a = m.M
	eN = 1095
	goto a6
dS:
	if eD == 0 {
		goto d4
	}
	if bQ&64 != 0 {
		goto d5
	}
	i2 = 28
d6:
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(d+i2)+2)))
	bR = sm
	goto r
dR:
	if eD == 0 {
		goto d3
	}
	if bQ&64 != 0 {
		goto d7
	}
	i1 = 28
d8:
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(d+i1)+1)))
	bR = sl
	goto r
d7:
	i1 = 20
	goto d8
d4:
	sn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	so = int32(*(*uint16)(unsafe.Add(a, uint32(sn)+2)))
	bR = so
	goto r
d5:
	i2 = 20
	goto d6
dU:
	i3 = 20
	goto dV
d2:
	jj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jj {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jj + 1
d9:
	jk = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	jl = 0
	jm = m.Env.PyObject_VectorcallMethod(m, sB, b+248, int32(-2147483646), jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jn {
		eJ = jm
		goto ea
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jo
	if jo != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eb:
	sC = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eJ = sC
ea:
	if eJ == 0 {
		o7 = jl
		goto a2
	}
	jp = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[18])))
	jq = Fn1076(m, eJ, sE)
	a = m.M
	if jq < jp {
		o7 = jp
		goto a2
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jr = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jr {
		goto bg
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = js
	if js != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bg:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jt
	if jq != 0 {
		goto ec
	}
	g = c
	l = jt
	j = u
	goto w
bd:
	aN = ji
	aO = aB
	aP = eE
	aQ = d
	goto j
dZ:
	i8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i8 == 0 {
		goto bh
	}
	sx = m.G20
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_GivenExceptionMatches(m, i8, sy)
	a = m.M
	if sz != 0 {
		goto ed
	}
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i9
	aN = i9
	aO = aB
	aP = eE
	aQ = d
	goto j
bh:
	eH = Fn781(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eH
	if eH == 0 {
		ji = eF
		goto bd
	}
	ja = eH
	goto d1
ed:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
ec:
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[15])))
	c9 = m.Env.PyUnicode_Split(m, d, sG, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c9
	bl = 1098
	da = 0
	if c9 == da {
		bD = da
		bE = bl
		goto k
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	sH = m.G11
	if ju != sH {
		jv = m.G1
		sI = *(*int32)(unsafe.Add(a, uint32(ju)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = jv + 7995
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = sI
		sJ = m.G16
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
		sL = m.Env.PyErr_Format(m, sK, jv+28805, b+224)
		a = m.M
		aN = da
		aO = 0
		aP = bl
		aQ = d
		goto j
	}
	A = m.Env.PyObject_GetIter(m, c9)
	a = m.M
	if A == 0 {
		bD = da
		bE = bl
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jw = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jw {
		goto bi
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = jx
	if jx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bi:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jy
	sM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+112))
	au = m.T0[sN].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if au == jy {
		goto ee
	}
	jz = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sO = m.G33
	if jz == sO {
		goto bc
	}
	sP = m.G5
	if au == sP {
		goto bc
	}
	jA = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jA + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sQ
	sR = m.G16
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = m.Env.PyErr_Format(m, sS, jA+28805, b+208)
	a = m.M
	goto bb
ee:
	jB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jB {
		goto bj
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jC
	if jC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bj:
	eM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(eM)+88))
	if jD == 0 {
		goto l
	}
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	if jE == 0 {
		goto l
	}
	sU = m.G15
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = Fn802(m, jE, sV)
	a = m.M
	if sW != 0 {
		goto dY
	}
	eN = bl
	goto a6
aZ:
	to = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[19])))
	tp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(tp)+76))
	if ku == 0 {
		goto ef
	}
	tq = m.T0[ku].(func(*base.Module, int32, int32, int32) int32)(m, e, kt, l0)
	a = m.M
	kv = tq
eg:
	kw = 0
	if kw <= kv {
		goto eh
	}
	o4 = 1103
ei:
	o5 = 0
	gd = o5
	ge = kw
	gf = o5
	gg = o4
	gh = g
	gi = l
	gj = j
	goto a1
dv:
	s8 = m.Env.PyObject_GetAttr(m, e, j3)
	a = m.M
	eR = s8
	goto dw
dx:
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 == 0 {
		goto ej
	}
	tb = m.G20
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	td = m.Env.PyErr_GivenExceptionMatches(m, j7, tc)
	a = m.M
	if td == 0 {
		ac = bV
		ad = bn
		ae = g
		af = l
		ag = j
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	j8 = Fn781(m, eS)
	a = m.M
	if j8 == 0 {
		ac = bV
		ad = bn
		ae = g
		af = l
		ag = j
		goto e
	}
	U = j8
	goto a0
dy:
	th = m.Env.PyObject_GetAttr(m, U, j9)
	a = m.M
	J = th
	goto dz
dA:
	kb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kb {
		goto bk
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kc
	if kc != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	ti = *(*int32)(unsafe.Add(a, uint32(J)+4))
	tj = m.G32
	if ti == tj {
		goto ek
	}
	bo = 0
	kh = b + 252
	ki = J
	kj = -2147483647
el:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tl
	tm = Fn770(m, ki, kh, kj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = tm
	if bo == 0 {
		goto ad
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kk {
		goto ad
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kl
	if kl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	km = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < km {
		goto bl
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = kn
	if kn != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bl:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = df
	ko = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ko == df {
		ac = df
		ad = bn
		ae = g
		af = l
		ag = j
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	tn = Fn1023(m, dg, ko)
	a = m.M
	if tn == -1 {
		ac = df
		ad = bn
		ae = g
		af = l
		ag = j
		goto e
	}
	kp = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kp {
		goto bm
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kq
	if kq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	kr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kr {
		goto bn
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = ks
	if ks != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	goto aZ
ek:
	de = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kd {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = kd + 1
em:
	ke = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ke {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ke + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = de
	kf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kf {
		goto bo
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kg
	if kg != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bo:
	bo = eT
	kh = b + 248
	ki = de
	kj = 2
	goto el
ef:
	tr = m.Env.PyObject_SetAttr(m, e, kt, l0)
	a = m.M
	kv = tr
	goto eg
eh:
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[11])))
	p = m.Env.PyUnicode_Join(m, tt, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = p
	if p == 0 {
		o4 = 1104
		goto ei
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kx {
		goto bp
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ky
	if ky != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bp:
	aC = b + 252
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tu = *(*int32)(unsafe.Add(a, uint32(dh)+92))
	eW = tu
eo:
	aD = *(*int32)(unsafe.Add(a, uint32(eW)))
	if aD == 0 {
		goto ep
	}
	tv = m.G5
	if aD != tv {
		goto eq
	}
ep:
	kz = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if kz != 0 {
		eW = kz
		goto eo
	}
	eX = 0
	eZ = eX
	bp = eX
	bq = eX
er:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kC
	kD = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[0])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[21])))
	ty = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, tx, e0, ty)
	a = m.M
	if bX == kC {
		goto es
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kE {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = kE + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bX
	aE = bX
eu:
	tC = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[22])))
	tD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if kI == 0 {
		goto ev
	}
	tE = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aE, kH)
	a = m.M
	B = tE
ew:
	e2 = 0
	if B != 0 {
		goto ex
	}
	kJ = 0
	N = kJ
	O = kJ
	P = e2
m:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dI == 0 {
		goto ae
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < n6 {
		goto ae
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = n7
	if n7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ae:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = n8
	if O == n8 {
		goto af
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n9 {
		goto af
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = oa
	if oa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
af:
	if N == 0 {
		ax = P
		goto x
	}
	ob = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ob {
		ax = P
		goto x
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = oc
	if oc != 0 {
		ax = P
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ax = P
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dJ == 0 {
		goto ag
	}
	od = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < od {
		goto ag
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = oe
	if oe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
ag:
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = of
	if ax == of {
		goto ah
	}
	og = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < og {
		goto ah
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oh
	if oh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dK == 0 {
		goto ai
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oi {
		goto ai
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oj
	if oj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
ai:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fW
	ok = *(*int32)(unsafe.Add(a, uint32(dh)+88))
	if ok == fW {
		n = fW
		goto ey
	}
	vL = *(*int32)(unsafe.Add(a, uint32(ok)+4))
	n = vL
ey:
	vM = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(vM)))
	vN = m.G21
	if n == aM {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(vN)))
	if n == F {
		goto y
	}
	vO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+84))
	if -1 < vP {
		goto bq
	}
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if vQ&64 == 0 {
		goto bq
	}
	if aM == 0 {
		goto ez
	}
	ct = 1
	if n == aM {
		w = ct
		goto c
	}
	if n == F {
		w = ct
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if fX != 0 {
		goto eA
	}
	fY = n
eB:
	if fY == 0 {
		goto eC
	}
	ol = *(*int32)(unsafe.Add(a, uint32(fY)+128))
	if ol != aM {
		fY = ol
		goto eB
	}
	w = ct
c:
	dL = w
aj:
	ou = dL
eD:
	if ou != 0 {
		goto y
	}
	oR = 0
	oS = 1106
eE:
	oT = 0
	oU = oR
	oV = oS
eF:
	dM = oT
	dN = oU
	dO = oV
	dP = 0
ak:
	oW = *(*int32)(unsafe.Add(a, uint32(dh)+92))
	dQ = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = eZ
	if dQ == 0 {
		goto al
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oX {
		goto al
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oY
	if oY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
al:
	if bq == 0 {
		goto am
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < oZ {
		goto am
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o0
	if o0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
am:
	o1 = 0
	if bp == o1 {
		goto an
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < o2 {
		goto an
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = o3
	if o3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
an:
	az = 0
	cx = dM
	cy = dN
	cz = o1
	cA = az
	cB = dO
	cC = az
	cD = dP
	cE = az
	cF = az
	cG = az
	cH = az
	cI = az
	cJ = az
	cK = j
z:
	aV = p
	ai = cx
	aj = cy
	ak = cz
	al = cA
	bF = cB
	aW = g
	aX = d
	aY = cC
	aZ = e
	am = cD
	a0 = cE
	a1 = cF
	a2 = cG
	a3 = cH
	a4 = cI
	a5 = cJ
	a6 = l
	a7 = cK
	goto n
eq:
	kA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kA {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kA + 1
eG:
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kB {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kB + 1
eH:
	tw = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	eZ = aD
	bp = tw
	bq = eY
	goto er
s:
	n5 = 0
	N = cs
	O = n5
	P = n5
	goto m
br:
	cs = 0
	goto s
es:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto bs
	}
	tz = m.G20
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_GivenExceptionMatches(m, kF, tA)
	a = m.M
	if tB != 0 {
		goto eI
	}
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kG
	cs = kG
	goto s
bs:
	e1 = Fn781(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e1
	if e1 == 0 {
		goto br
	}
	aE = e1
	goto eu
eI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
ev:
	tF = m.Env.PyObject_GetAttr(m, aE, kH)
	a = m.M
	B = tF
	goto ew
ex:
	kK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kK {
		goto bt
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kL
	if kL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bt:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[2])))
	br = m.Env.PyNumber_Add(m, tH, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = br
	if br == 0 {
		N = B
		O = 0
		P = e2
		goto m
	}
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[15])))
	bY = m.Env.PyNumber_Add(m, br, tJ)
	a = m.M
	if bY == 0 {
		N = B
		O = 0
		P = e2
		goto m
	}
	kM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kM {
		goto bu
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kN
	if kN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bu:
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = kO
	tK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tL = m.G32
	if tK == tL {
		goto eJ
	}
	aF = B
	di = aC
	dj = -2147483647
	dk = kO
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dk
	tM = Fn770(m, aF, di, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = tM
	dl = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dl == 0 {
		goto ap
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kT {
		goto ap
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kU
	if kU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kV {
		goto bv
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kW
	if kW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bv:
	kX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kX {
		goto bw
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kY
	if kY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bw:
	q = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if q != 0 {
		goto eK
	}
	ax = 0
	goto x
eJ:
	bs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bs
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kP {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = kP + 1
eL:
	kQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kQ {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kQ + 1
eM:
	e3 = 2
	e4 = b + 248
	kR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kR {
		aF = bZ
		di = e4
		dj = e3
		dk = bs
		goto ao
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kS
	if kS != 0 {
		aF = bZ
		di = e4
		dj = e3
		dk = bs
		goto ao
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	aF = bZ
	di = e4
	dj = e3
	dk = bs
	goto ao
eK:
	kZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tN = m.G13
	if kZ == tN {
		goto eN
	}
	tO = m.G11
	if kZ != tO {
		goto eO
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k0 != 4 {
		b0 = k0
		goto bx
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < k2 {
		e6 = k1
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = k2 + 1
	tP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e6 = tP
eP:
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < k3 {
		e8 = e6
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = k3 + 1
	tQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e8 = tQ
eQ:
	dm = *(*int32)(unsafe.Add(a, uint32(e8)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < k4 {
		k5 = e8
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = k4 + 1
	tR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	k5 = tR
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(k5)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k6 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = k6 + 1
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dn
	fa = e5
	fb = dn
	fc = dm
	fd = e7
by:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+268))
	le = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < le {
		goto bz
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = lf
	if lf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	b6 = fa
	V = fb
	K = fc
	L = fd
aq:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fg
	Fn744(m, bq)
	a = m.M
	Fn744(m, eZ)
	a = m.M
	Fn744(m, bp)
	a = m.M
	t6 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[23])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(t7)+76))
	if lm == fg {
		goto eT
	}
	t8 = m.T0[lm].(func(*base.Module, int32, int32, int32) int32)(m, e, ll, L)
	a = m.M
	ln = t8
eU:
	lo = 0
	if lo <= ln {
		goto eV
	}
	fi = lo
	fj = 1110
bA:
	lv = 0
	nY = lv
	nZ = fi
	n0 = lv
	n1 = fj
eW:
	cq = 0
	cx = cq
	cy = nY
	cz = nZ
	cA = n0
	cB = n1
	cC = b6
	cD = cq
	cE = cq
	cF = cq
	cG = cq
	cH = V
	cI = K
	cJ = L
	cK = j
	goto z
A:
	n2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < n2 {
		goto bB
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = n3
	if n3 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bB:
	n4 = 0
	vG = Fn1032(m)
	a = m.M
	if vG != 0 {
		N = aG
		O = n4
		P = cr
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	vH = m.G1
	vI = m.G34
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_Format(m, vJ, vH+55203, b+176)
	a = m.M
	N = aG
	O = n4
	P = cr
	goto m
eO:
	o = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if o == 0 {
		goto br
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lg {
		goto bC
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lh
	if lh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bC:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = li
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(t0)+112))
	aG = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aG != 0 {
		goto eX
	}
	dG = 0
	dH = tZ + 29034
	cr = li
	goto A
eY:
	do = *(*int32)(unsafe.Add(a, uint32(q)+16))
	la = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < la {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = la + 1
eZ:
	dp = *(*int32)(unsafe.Add(a, uint32(q)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lb {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = lb + 1
e0:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b1
	lc = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lc {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = lc + 1
e1:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b2
	ld = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ld {
		fa = do
		fb = b2
		fc = b1
		fd = dp
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ld + 1
	fa = do
	fb = b2
	fc = b1
	fd = dp
	goto by
bx:
	if b0 < 5 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 4
	tS = m.G1
	tT = m.G34
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, tS+106052, b+144)
	a = m.M
	cs = 0
	goto s
eN:
	k7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if k7 == 4 {
		goto eY
	}
	b0 = k7
	goto bx
e2:
	e9 = 0
	if b0 < e9 {
		cs = e9
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b0
	k8 = m.G1
	if b0 == 1 {
		goto e3
	}
	k9 = 29034
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k8 + k9
	tW = m.G34
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, k8+55203, b+160)
	a = m.M
	cs = e9
	goto s
e3:
	k9 = 106588
	goto e4
eX:
	t1 = m.G1
	aH = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH == 0 {
		dG = 1
		dH = t1 + 106588
		cr = 0
		goto A
	}
	t2 = m.G1
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b4 == 0 {
		dG = 2
		dH = t2 + 29034
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	t3 = m.G1
	b5 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b5 == 0 {
		dG = 3
		dH = t3 + 29034
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b5
	t4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	t5 = Fn1035(m, t4, 4)
	a = m.M
	if t5 < 0 {
		N = aG
		O = o
		P = aH
		goto m
	}
	lj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lj {
		b6 = aG
		V = b5
		K = b4
		L = aH
		goto aq
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lk
	if lk != 0 {
		b6 = aG
		V = b5
		K = b4
		L = aH
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	b6 = aG
	V = b5
	K = b4
	L = aH
	goto aq
eT:
	t9 = m.Env.PyObject_SetAttr(m, e, ll, L)
	a = m.M
	ln = t9
	goto eU
e5:
	lw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lw {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = lw + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aI
	fk = 0
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[24])))
	b7 = m.Env.PyObject_VectorcallMethod(m, uj, b+248, int32(-2147483646), fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	Fn744(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lx = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lx {
		goto bD
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ly
	if ly != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	if b7 != 0 {
		goto e7
	}
	lz = 0
	nY = fk
	nZ = lz
	n0 = lz
	n1 = lu
	goto eW
eV:
	ua = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[25])))
	ub = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(ub)+76))
	if lq == 0 {
		goto e8
	}
	uc = m.T0[lq].(func(*base.Module, int32, int32, int32) int32)(m, e, lp, K)
	a = m.M
	lr = uc
e9:
	fh = 0
	if fh <= lr {
		goto fa
	}
	fi = fh
	fj = 1111
	goto bA
e8:
	ud = m.Env.PyObject_SetAttr(m, e, lp, K)
	a = m.M
	lr = ud
	goto e9
fa:
	ue = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[12])))
	uf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if lt == 0 {
		goto fb
	}
	ug = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, e, ls)
	a = m.M
	aI = ug
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aI
	lu = 1112
	if aI != 0 {
		goto e5
	}
	fi = fh
	fj = lu
	goto bA
fb:
	uh = m.Env.PyObject_GetAttr(m, e, ls)
	a = m.M
	aI = uh
	goto fc
e7:
	lA = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lA {
		goto bE
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lB
	if lB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bE:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dq
	lC = b6
	lD = dq
	aJ = j
	bt = dq
	b8 = dq
fd:
	i = lC
	bu = lD
fe:
	uk = m.G26
	if i == uk {
		goto bF
	}
	ul = m.G14
	if i == ul {
		goto bF
	}
	um = m.G5
	if i != um {
		goto ff
	}
bF:
	un = m.G26
	lG = base.B2i32(i == un)
fg:
	if lG == 0 {
		goto fh
	}
	b9 = 0
	bv = Fn945(m, i, b9, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	dr = 1114
	if bv == b9 {
		D = b9
		E = dr
		goto d
	}
	lH = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[0])))
	fm = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[26])))
	up = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, uo, fm, up)
	a = m.M
	if ca == 0 {
		goto fi
	}
	lI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = lI + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ca
	lL = ca
fk:
	ds = 0
	lM = m.Env.PySequence_Contains(m, lL, bv)
	a = m.M
	if lM < ds {
		D = ds
		E = dr
		goto d
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lN {
		goto bG
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lO
	if lO != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bG:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+268))
	lP = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lP {
		goto bH
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = lQ
	if lQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bH:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lR
	if lM != 1 {
		goto fl
	}
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[27])))
	W = Fn767(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = W
	X = 1115
	if W == 0 {
		D = ds
		E = X
		goto d
	}
	uv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	uw = m.G32
	if uv == uw {
		goto fm
	}
	cb = W
	fq = 0
	lW = -2147483647
	lX = aC
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	ux = Fn770(m, cb, lX, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ux
	Fn744(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lY {
		goto bI
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lZ
	if lZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bI:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cc
	Y = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if Y == cc {
		r = cc
		s = X
		goto b
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	uy = m.G13
	if l2 == uy {
		goto fo
	}
	uz = m.G11
	if l2 != uz {
		goto fp
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if l3 != 2 {
		cd = l3
		goto bJ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	du = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < l5 {
		l6 = l4
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = l5 + 1
	uA = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	l6 = uA
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = du
	fr = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < l7 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = l7 + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fr
	fu = du
bK:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	md = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < md {
		goto bL
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = me
	if me != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	bx = fu
ar:
	Fn744(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	mr = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ms = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ms {
		goto bM
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mt
	if mt != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bM:
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mu
	uP = Fn1023(m, e, bx)
	a = m.M
	if uP != -1 {
		i = mr
		bu = bx
		goto fe
	}
	dv = 0
	cx = dv
	cy = mu
	cz = dv
	cA = dv
	cB = 1116
	cC = mr
	cD = dv
	cE = bt
	cF = b8
	cG = bx
	cH = V
	cI = K
	cJ = L
	cK = aJ
	goto z
t:
	nX = 0
	cx = nX
	cy = cm
	cz = cn
	cA = co
	cB = cp
	cC = i
	cD = nX
	cE = bt
	cF = b8
	cG = bu
	cH = V
	cI = K
	cJ = L
	cK = aJ
	goto z
d:
	nW = 0
	cm = D
	cn = nW
	co = nW
	cp = E
	goto t
b:
	nV = 0
	cm = nV
	cn = r
	co = nV
	cp = s
	goto t
bN:
	cx = nO
	cy = nP
	cz = nQ
	cA = nR
	cB = nS
	cC = i
	cD = nT
	cE = nU
	cF = cg
	cG = bu
	cH = V
	cI = K
	cJ = L
	cK = dx
	goto z
bO:
	dF = 0
	nO = dF
	nP = nN
	nQ = dF
	nR = dF
	nS = 1119
	nT = dF
	nU = bt
	goto bN
bP:
	nM = 0
	nO = nM
	nP = nI
	nQ = nJ
	nR = nK
	nS = nL
	nT = nM
	nU = ci
	goto bN
as:
	nH = 0
	nI = nH
	nJ = fU
	nK = nH
	nL = fV
	goto bP
fh:
	vg = m.G26
	if p == vg {
		goto bQ
	}
	vh = m.G14
	if p == vh {
		goto bQ
	}
	vi = m.G5
	if p != vi {
		goto fs
	}
bQ:
	vj = m.G26
	nf = base.B2i32(p == vj)
ft:
	if nf == 0 {
		goto at
	}
	ck = 0
	ng = Fn945(m, p, ck, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ng
	fL = 1124
	if ng == ck {
		D = ck
		E = fL
		goto d
	}
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[26])))
	bA = Fn767(m, vl)
	a = m.M
	if bA == 0 {
		D = ck
		E = fL
		goto d
	}
	nh = 0
	vm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ni = m.Env.PySequence_Contains(m, bA, vm)
	a = m.M
	if nh <= ni {
		goto fu
	}
	cm = nh
	cn = bA
	co = 0
	cp = fL
	goto t
fl:
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[28])))
	Z = Fn767(m, uR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Z
	by = 1118
	if Z == 0 {
		D = ds
		E = by
		goto d
	}
	uS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	uT = m.G32
	if uS == uT {
		goto fv
	}
	cf = Z
	fA = 0
	mz = -2147483646
	mA = aC
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	uU = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uV
	uW = Fn770(m, cf, mA, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uW
	Fn744(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	mB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mB {
		goto bR
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = mC
	if mC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bR:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bz
	mD = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if mD == bz {
		D = bz
		E = by
		goto d
	}
	C = m.Env.PyObject_GetIter(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = C
	if C == 0 {
		D = bz
		E = by
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mE = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mE {
		goto bS
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = mF
	if mF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bS:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mG
	uX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+112))
	cg = m.T0[uY].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if cg == mG {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cg
	dx = m.Env.PySequence_List(m, C)
	a = m.M
	if dx == 0 {
		D = bz
		E = by
		goto d
	}
	mH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mH {
		goto bT
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mI
	if mI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mJ
	Fn744(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mK {
		goto bU
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mL
	if mL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bU:
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[30])))
	aa = Fn767(m, u0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = aa
	if aa != 0 {
		goto fy
	}
	nN = bz
	goto bO
ff:
	lE = 0
	lF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if lE <= lF {
		lG = lF
		goto fg
	}
	r = lE
	s = 1113
	goto b
fi:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto bV
	}
	uq = m.G20
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	us = m.Env.PyErr_GivenExceptionMatches(m, lJ, ur)
	a = m.M
	if us != 0 {
		goto fz
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = lK
	r = lK
	s = dr
	goto b
bV:
	fn = Fn781(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fn
	if fn == 0 {
		D = b9
		E = dr
		goto d
	}
	lL = fn
	goto fk
fz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
fm:
	dt = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < lS {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = lS + 1
fA:
	lT = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lT {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = lT + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dt
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lU {
		goto bW
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lV
	if lV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bW:
	cb = dt
	fq = fp
	lW = 2
	lX = b + 248
	goto fn
fp:
	v = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	if v == 0 {
		r = cc
		s = X
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	mf = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mf {
		goto bX
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = mg
	if mg != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bX:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fx
	uI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(uI)+112))
	bw = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bw
	if bw == fx {
		mi = fx
		goto fC
	}
	mh = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mh
	if mh != 0 {
		goto fD
	}
	mi = 1
fC:
	mj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mj {
		goto bY
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mk
	if mk != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bY:
	ml = 0
	uJ = Fn1032(m)
	a = m.M
	if uJ != 0 {
		r = ml
		s = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mi
	mm = m.G1
	if bw != 0 {
		goto fE
	}
	mn = 29034
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mm + mn
	uK = m.G34
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, mm+55203, b+112)
	a = m.M
	r = ml
	s = X
	goto b
fG:
	ce = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ce
	mb = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mb {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = mb + 1
fH:
	ft = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ft
	mc = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mc {
		fu = ce
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mc + 1
	fu = ce
	goto bK
bJ:
	if cd < 3 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	uB = m.G1
	uC = m.G34
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+106052, b+80)
	a = m.M
	r = cc
	s = X
	goto b
fo:
	l8 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if l8 == 2 {
		goto fG
	}
	cd = l8
	goto bJ
fI:
	fs = 0
	if cd < fs {
		r = fs
		s = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	l9 = m.G1
	if cd == 1 {
		goto fJ
	}
	ma = 29034
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l9 + ma
	uF = m.G34
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, l9+55203, b+96)
	a = m.M
	r = fs
	s = X
	goto b
fJ:
	ma = 106588
	goto fK
fD:
	mo = 0
	uN = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	uO = Fn1035(m, uN, 2)
	a = m.M
	if mo <= uO {
		goto fL
	}
	cm = mo
	cn = v
	co = 0
	cp = X
	goto t
fE:
	mn = 106588
	goto fF
fL:
	mp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mp {
		bx = bw
		goto ar
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mq
	if mq != 0 {
		bx = bw
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	bx = bw
	goto ar
fv:
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	mv = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < mv {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = mv + 1
fM:
	mw = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mw {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mw + 1
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
	mx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mx {
		goto bZ
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = my
	if my != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bZ:
	cf = dw
	fA = fz
	mz = 3
	mA = b + 248
	goto fw
fy:
	u5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u6 = m.G32
	if u5 == u6 {
		goto fO
	}
	ch = aa
	fD = 0
	mV = -2147483646
	mW = aC
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fD
	u7 = Fn770(m, ch, mW, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	Fn744(m, fD)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mX {
		goto b0
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mY
	if mY != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b0:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fE
	ci = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ci == fE {
		nN = fE
		goto bO
	}
	Fn744(m, bt)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	mZ = 1120
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[31])))
	av = Fn767(m, u9)
	a = m.M
	if av != 0 {
		goto fQ
	}
	m0 = 0
	nI = fF
	nJ = m0
	nK = m0
	nL = mZ
	goto bP
fx:
	mM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mM {
		goto b1
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mN
	if mN != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b1:
	mO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mO
	u1 = Fn1032(m)
	a = m.M
	if u1 != 0 {
		D = mO
		E = by
		goto d
	}
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mQ + 29034
	u2 = m.G34
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, mQ+55203, b+128)
	a = m.M
	r = mP
	s = by
	goto b
fO:
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mR {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = mR + 1
fR:
	mS = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mS {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = mS + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dy
	mT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mT {
		goto b2
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mU
	if mU != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b2:
	ch = dy
	fD = fC
	mV = 3
	mW = b + 248
	goto fP
fQ:
	va = *(*int32)(unsafe.Add(a, uint32(av)+4))
	vb = m.G32
	if va == vb {
		goto fT
	}
	cj = av
	fI = 0
	m5 = -2147483647
	m6 = aC
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fI
	vc = Fn770(m, cj, m6, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vc
	Fn744(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < m7 {
		goto b3
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = m8
	if m8 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b3:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dz != 0 {
		goto fV
	}
	fU = 0
	fV = mZ
	goto as
fT:
	fG = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m1 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m1 + 1
fW:
	m2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m2 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = m2 + 1
fX:
	m3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < m3 {
		goto b4
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = m4
	if m4 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b4:
	cj = fG
	fI = fH
	m5 = 2
	m6 = b + 248
	goto fU
fV:
	m9 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < m9 {
		goto b5
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = na
	if na != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
b5:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fJ
	vd = Fn1023(m, e, ci)
	a = m.M
	if vd == -1 {
		fU = fJ
		fV = 1121
		goto as
	}
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[11])))
	fK = m.Env.PyUnicode_Join(m, vf, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fK
	if fK == 0 {
		fU = fJ
		fV = 1122
		goto as
	}
	nb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nb {
		goto b6
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nc
	if nc != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	lC = fK
	lD = bu
	aJ = dx
	bt = ci
	b8 = cg
	goto fd
fs:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if nd <= ne {
		nf = ne
		goto ft
	}
	r = nd
	s = 1124
	goto b
B:
	cm = dE
	cn = aK
	co = 0
	cp = np
	goto t
at:
	fR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fR
	if fR != 0 {
		goto fY
	}
	r = 0
	s = 1127
	goto b
fu:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nj = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nj {
		goto b7
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nk
	if nk != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < nl {
		goto b8
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = nm
	if nm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b8:
	if ni != 0 {
		goto at
	}
	vn = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[12])))
	vo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	no = *(*int32)(unsafe.Add(a, uint32(vo)+72))
	if no == 0 {
		goto fZ
	}
	vp = m.T0[no].(func(*base.Module, int32, int32) int32)(m, e, nn)
	a = m.M
	aK = vp
f0:
	np = 1125
	if aK != 0 {
		goto f1
	}
	r = 0
	s = np
	goto b
fZ:
	vq = m.Env.PyObject_GetAttr(m, e, nn)
	a = m.M
	aK = vq
	goto f0
f1:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[4])))
	aw = Fn767(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aw
	if aw == dA {
		dE = dA
		goto B
	}
	vt = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[13])))
	vu = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if nr == 0 {
		goto f2
	}
	vv = m.T0[nr].(func(*base.Module, int32, int32) int32)(m, aw, nq)
	a = m.M
	ab = vv
f3:
	if ab == 0 {
		dE = dA
		goto B
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ns {
		goto b9
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nt
	if nt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	vx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vy = m.G32
	if vx == vy {
		goto f4
	}
	aL = ab
	dB = -2147483647
	dC = 0
	dD = aC
au:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vA
	vB = Fn770(m, aL, dD, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn744(m, vC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	ny = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ny {
		goto ca
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nz
	if nz != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ca:
	fP = 0
	nA = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if nA == fP {
		dE = fP
		goto B
	}
	vD = Fn1023(m, aK, nA)
	a = m.M
	if vD == -1 {
		dE = fP
		goto B
	}
	nB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nB {
		goto cb
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nC
	if nC != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cb:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	nD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nD {
		goto cc
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nE
	if nE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	goto at
f2:
	vw = m.Env.PyObject_GetAttr(m, aw, nq)
	a = m.M
	ab = vw
	goto f3
f4:
	bB = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	nu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < nu {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = nu + 1
f5:
	nv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nv {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = nv + 1
f6:
	fN = 2
	fO = b + 248
	nw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nw {
		aL = cl
		dB = fN
		dC = bB
		dD = fO
		goto au
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nx
	if nx != 0 {
		aL = cl
		dB = fN
		dC = bB
		dD = fO
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aL = cl
	dB = fN
	dC = bB
	dD = fO
	goto au
fY:
	nF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nF {
		fS = fR
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nF + 1
	vE = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fS = vE
f7:
	*(*int32)(unsafe.Add(a, uint32(fS)+16)) = e
	nG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nG {
		fT = fS
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = nG + 1
	vF = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fT = vF
f8:
	*(*int32)(unsafe.Add(a, uint32(fT)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	dW = p
	dX = fT
	dY = g
	dZ = d
	d0 = i
	d1 = e
	d2 = bt
	d3 = b8
	d4 = bu
	d5 = V
	d6 = K
	d7 = L
	d8 = l
	d9 = aJ
	goto cq
y:
	f7 = m.G1
	Fn778(m, f7+73934, 1106, f7+2244)
	a = m.M
	Fn938(m, dh, b+268, b+260, b+264)
	a = m.M
	ov = 0
	vW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[33])))
	G = Fn767(m, vW)
	a = m.M
	if G != 0 {
		goto f9
	}
	oT = ov
	oU = 0
	oV = 1108
	goto eF
bq:
	vU = m.Env.PyErr_GivenExceptionMatches(m, n, aM)
	a = m.M
	if vU != 0 {
		goto y
	}
	vV = m.Env.PyErr_GivenExceptionMatches(m, n, F)
	a = m.M
	ou = vV
	goto eD
ez:
	op = 1
	if n == F {
		w = op
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if f3 == 0 {
		goto ga
	}
	oq = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	if 1 <= oq {
		goto gb
	}
	dL = 0
	goto aj
eC:
	vR = m.G23
	if aM == vR {
		w = ct
		goto c
	}
	f2 = n
gc:
	if f2 == 0 {
		goto gd
	}
	oo = *(*int32)(unsafe.Add(a, uint32(f2)+128))
	if oo != F {
		f2 = oo
		goto gc
	}
	w = ct
	goto c
eA:
	om = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	if !(1 <= om) {
		dL = 0
		goto aj
	}
	fZ = fX + 16
	f0 = om + -1
ge:
	on = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = base.B2i32(on == aM) | base.B2i32(on == F)
	if f1 != 0 {
		w = f1
		goto c
	}
	if f0 != 0 {
		fZ = fZ + 4
		f0 = f0 + -1
		goto ge
	}
	w = f1
	goto c
gd:
	vS = m.G23
	dL = base.B2i32(F == vS)
	goto aj
ga:
	f6 = n
gf:
	if f6 == 0 {
		goto gg
	}
	ot = *(*int32)(unsafe.Add(a, uint32(f6)+128))
	if ot != F {
		f6 = ot
		goto gf
	}
	w = op
	goto c
gb:
	f4 = f3 + 16
	f5 = oq + -1
gh:
	or = *(*int32)(unsafe.Add(a, uint32(f4)))
	os = base.B2i32(or == F)
	if or == F {
		w = os
		goto c
	}
	if f5 != 0 {
		f4 = f4 + 4
		f5 = f5 + -1
		goto gh
	}
	w = os
	goto c
gg:
	vT = m.G23
	w = base.B2i32(F == vT)
	goto c
f9:
	vX = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[34])))
	ow = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ow {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ow + 1
gi:
	vY = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[19])))
	vZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if oy == 0 {
		goto gj
	}
	v0 = m.T0[oy].(func(*base.Module, int32, int32) int32)(m, e, ox)
	a = m.M
	bC = v0
gk:
	f8 = 1109
	if bC != 0 {
		goto gl
	}
	dM = ov
	dN = cu
	dO = f8
	dP = G
	goto ak
gj:
	v1 = m.Env.PyObject_GetAttr(m, e, ox)
	a = m.M
	bC = v1
	goto gk
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cu
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	f9 = 0
	ay = m.Env.PyObject_VectorcallMethod(m, v3, b+248, int32(-2147483646), f9)
	a = m.M
	Fn744(m, cu)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oz {
		goto cd
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = oA
	if oA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cd:
	if ay == 0 {
		dM = 0
		dN = f9
		dO = f8
		dP = G
		goto ak
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	v4 = m.G33
	if oB == v4 {
		goto gm
	}
	v5 = m.G5
	if ay != v5 {
		oC = m.G1
		v6 = *(*int32)(unsafe.Add(a, uint32(oB)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = oC + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = v6
		v7 = m.G16
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
		v9 = m.Env.PyErr_Format(m, v8, oC+28805, b+64)
		a = m.M
		dM = ay
		dN = f9
		dO = f8
		dP = G
		goto ak
	}
gm:
	wa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	wb = m.G32
	if wa == wb {
		goto gn
	}
	oH = -2147483647
	gc = 0
	cv = G
	oI = aC
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ay
	cw = Fn770(m, cv, oI, oH)
	a = m.M
	Fn744(m, gc)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oJ {
		goto ce
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oK
	if oK != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	oL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oL {
		goto cf
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = oM
	if oM != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cf:
	oN = 0
	if cw == oN {
		goto av
	}
	oO = 0
	Fn813(m, cw, oO, oO)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < oP {
		goto av
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = oQ
	if oQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
av:
	oR = oN
	oS = 1108
	goto eE
gn:
	ga = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	oD = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < oD {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = oD + 1
gq:
	oE = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oE {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oE + 1
gr:
	oF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oF {
		goto cg
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oG
	if oG != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cg:
	oH = 2
	gc = gb
	cv = ga
	oI = b + 248
	goto gp
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cF, hw, c, b, cG, hx, hy, cH, hz, hA, hB, cI, hC, bF, hD, aA int32
	var cJ, cK, hE, hF, hG, cL, bG, cM, cN, cO, cP, cQ, a3, cR, hH, hI int32
	var hJ, hK, cS, cT, bH, hL, hM, z, hN, hO, bI, bJ, cU, cV, cW, cX int32
	var aB, cY, Y, cZ, hP, hQ, c0, r, c1, c2, c3, c4, c5, hR, hS, c6 int32
	var c7, c8, c9, da, a4, db, hT, dc, hU, bK, a5, a6, a7, dd, A, aC int32
	var Z, I, aa, hV, hW, de, hX, bL, df, bM, dg, dh, bN, bO, di, dj int32
	var hY, hZ, h0, ab, dk, dl, dm, dn, h1, j, d, J, K, do, h2, h3 int32
	var dp, dq, a8, dr, h4, bP, a9, ds, h5, dt, bQ, du, dv, aD, h6, h7 int32
	var h8, h9, bR, dw, dx, dy, ia, ib, ic, ba, dz, bb, dA, bS, dB, dC int32
	var dD, dE, bT, aE, aF, aG, dF, dG, q, dH, dI, id, dJ, ie, bc, ac int32
	var ig, ad, ih, aH, ii, ij, dK, dL, dM, dN, dO, dP, aI, aJ, S, bd int32
	var dQ, dR, be, dS, dT, bf, dU, dV, ik, ae, il, im, dW, in, dX, io int32
	var ip, B, dY, iq, bU, ir, aK, dZ, d0, is, it, iu, d1, C, iv, d2 int32
	var iw, d3, ix, iy, T, d4, d5, d6, d7, d8, d9, ea, eb, ec, iz, bV int32
	var iA, aL, ed, ee, iB, iC, iD, ef, s, iE, eg, bW, iF, eh, iG, iH int32
	var t, ei, iI, ej, iJ, ek, iK, iL, af, el, em, en, iM, iN, bX, bY int32
	var eo, ep, eq, er, es, ag, et, aM, eu, u, ev, ew, ex, ey, ez, eA int32
	var U, eB, iO, iP, iQ, iR, eC, eD, eE, eF, eG, eH, iS, iT, ah, iU int32
	var eI, eJ, eK, bZ, iV, iW, L, iX, iY, b0, b1, eL, eM, eN, eO, aN int32
	var eP, b2, eQ, iZ, aO, eR, eS, b3, eT, eU, eV, i0, b4, aP, aQ, aR int32
	var b5, eW, eX, b6, i1, i2, v, i3, eY, b7, i4, eZ, i5, i6, D, i7 int32
	var e0, i8, e1, i9, ja, ai, e2, e3, jb, jc, b8, b9, e4, e5, e6, e7 int32
	var ca, e8, e9, aS, w, fa, fb, fc, fd, cb, jd, je, jf, jg, fe, ff int32
	var fg, fh, fi, cc, jh, ji, N, jj, jk, cd, ce, fj, fk, fl, fm, aT int32
	var fn, fo, cf, jl, x, fp, fq, bg, jm, jn, jo, jp, fr, fs, ft, fu int32
	var fv, jq, jr, cg, js, jt, aj, ju, fw, fx, fy, bh, jv, jw, bi, fz int32
	var jx, ak, fA, jy, jz, fB, fC, fD, bj, fE, jA, fF, ch, ci, cj, fG int32
	var fH, p, aU, aV, o, bk, fI, al, fJ, ck, O, jB, jC, fK, jD, cl int32
	var fL, cm, fM, fN, cn, co, fO, fP, jE, jF, jG, fQ, fR, fS, jH, jI int32
	var P, jJ, jK, cp, cq, fT, fU, fV, fW, bl, fX, am, fY, jL, jM, jN int32
	var V, fZ, f0, f1, f2, f3, f4, f5, f6, f7, cr, f8, f9, aW, ga, bm int32
	var gb, gc, gd, jO, cs, jP, aX, ge, gf, jQ, jR, jS, gg, W, jT, gh int32
	var gi, gj, gk, gl, jU, ct, jV, aY, gm, gn, jW, jX, jY, gp, E, jZ int32
	var j0, aZ, a0, gq, gr, cu, cv, gs, gt, bn, X, Q, bo, j1, gu, a1 int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, bp, gE, gF, j2, bq, a2, gG int32
	var br, gH, j3, j4, gI, j5, j6, gJ, gK, gL, gM, gN, gO, y, F, G int32
	var R, gP, gQ, cw, gR, j7, gS, cx, gT, j8, gU, cy, gV, j9, gW, bs int32
	var gX, gY, ka, gZ, g0, g1, g2, kb, kc, g3, cz, g4, g5, bt, g6, g7 int32
	var g8, g9, k, l, n, ha, hb, hc, hd, cA, cB, cC, he, hf, kd, ke int32
	var kf, kg, kh, bu, bv, bw, bx, by, cD, an, ao, ap, aq, ar, as, hg int32
	var hh, hi, hj, hk, bz, bA, bB, bC, at, au, av, aw, ax, cE, hl, hm int32
	var e, f, g, h, i, hn, ho, hp, hq, hr, hs, ht, hu, H, ki, hv int32
	var bD, bE, kj, ay, az int32
	_, _, _ = h9, ic, kh
	cF = 0
	hw = m.G0
	c = hw - 64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cF
	cG = c + 52
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hx {
	case 0:
		goto aY
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	default:
		ay = c
		az = cF
	}
e:
	m.G0 = ay + 64
	return az
n:
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+60))
	ay = bE
	az = kj
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4651(m, l0)
	a = m.M
	bE = bD
	goto n
c:
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ki == 0 {
		bD = c
		goto f
	}
	Fn4929(m, 1)
	a = m.M
	hv = m.G1
	Fn4640(m, hv+4224, H, hv+1823)
	a = m.M
	bD = c
	goto f
a:
	if f == 0 {
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hn {
		goto o
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ho
	if ho != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if h == 0 {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hp {
		goto p
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hq
	if hq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	hr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hr {
		goto q
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hs
	if hs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if g == 0 {
		H = e
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ht {
		H = e
		goto c
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hu
	if hu != 0 {
		H = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = e
	goto c
g:
	cE = 0
	hl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hl {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hm
	if hm != 0 {
		e = au
		f = av
		g = cE
		h = aw
		i = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	e = au
	f = av
	g = cE
	h = aw
	i = ax
	goto a
h:
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = 0
	goto g
E:
	hk = 0
	at = hi
	au = hj
	av = d
	aw = hk
	ax = hk
	goto g
i:
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		e = ao
		f = ap
		g = aq
		h = ar
		i = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	e = ao
	f = ap
	g = aq
	h = ar
	i = as
	goto a
r:
	cD = 0
	if bu == cD {
		e = bv
		f = bw
		g = bx
		h = by
		i = cD
		goto a
	}
	an = bu
	ao = bv
	ap = bw
	aq = bx
	ar = by
	as = cD
	goto i
s:
	he = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < he {
		goto F
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hf
	if hf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	kd = Fn4911(m)
	a = m.M
	if kd != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cA
	ke = m.G1
	kf = m.G34
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+55203, c+32)
	a = m.M
a2:
	bu = ac
	bv = 1247
	bw = d
	bx = 0
	by = cC
	goto r
G:
	hi = B
	hj = 1248
	goto E
H:
	at = hb
	au = hc
	av = d
	aw = 0
	ax = hd
	goto g
b:
	ha = 0
	e = k
	f = l
	g = n
	h = ha
	i = ha
	goto a
I:
	k = 1249
	l = d
	n = 0
	goto b
J:
	g9 = 0
	e = 1259
	f = p
	g = g9
	h = o
	i = g9
	goto a
K:
	e = 1260
	f = g6
	g = g7
	h = g8
	i = 0
	goto a
L:
	g6 = p
	g7 = 0
	g8 = o
	goto K
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gR {
		gS = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gR + 1
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gS = j7
a4:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = gS
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gT {
		gU = cx
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gT + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gU = j8
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = gU
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gV {
		gW = cy
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = gV + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gW = j9
a6:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gX {
		goto t
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gY
	if gY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ka = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[35])))
	if gZ == 0 {
		goto a7
	}
	g0 = m.G1
	g1 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[35]))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(g0+940788+g1<<2)+uint32(_consts[36])))
	m.Env.X_Py_NewReference(m, g2)
	a = m.M
	bt = g2
a8:
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = R
	m.Env.PyObject_GC_Track(m, bt)
	a = m.M
	ay = c
	az = bt
	goto e
M:
	k = 1264
	l = gP
	n = gQ
	goto b
d:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R != 0 {
		goto a3
	}
	gP = y
	gQ = 0
	goto M
N:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	y = gM
	F = gN
	G = gO
	goto d
O:
	al = fG
	fJ = fH
	ck = fI
P:
	switch ck {
	case 0:
		goto a9
	default:
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j6 = Fn4932(m, j5, al)
	a = m.M
	if j6 != -1 {
		goto ba
	}
	bu = al
	bv = 1260
	bw = p
	bx = 0
	by = o
	goto r
Q:
	b6 = 1253
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[37])))
	v = Fn4635(m, i2)
	a = m.M
	if v == 0 {
		k = b6
		l = d
		n = U
		goto b
	}
	i3 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[38])))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if eZ == 0 {
		goto bb
	}
	i5 = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, b7, eY)
	a = m.M
	D = i5
bc:
	if D != 0 {
		goto bd
	}
	e = 1254
	f = d
	g = U
	h = 0
	i = v
	goto a
u:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4
	eW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < eW {
		y = aP
		F = aQ
		G = aR
		goto d
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = eX
	if eX == 0 {
		gL = b5
		gM = aP
		gN = aQ
		gO = aR
		goto N
	}
	y = aP
	F = aQ
	G = aR
	goto d
R:
	do = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = m.G13
	if do == h2 {
		goto be
	}
	h3 = m.G11
	if do != h3 {
		goto bf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dp != 3 {
		aD = dp
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dr {
		bP = dq
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dr + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = h4
bg:
	a9 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ds {
		dt = bP
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ds + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dt = h5
bh:
	bQ = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if du <= 1073741823 {
		dC = a8
		dD = du
		dE = a9
		bT = bQ
		goto T
	}
	aE = a8
	aF = a9
	aG = bQ
U:
	dF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dF {
		aI = aE
		aJ = aF
		S = aG
		goto j
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dM = aE
		dN = j
		dO = aF
		dP = aG
		goto V
	}
	aI = aE
	aJ = aF
	S = aG
j:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	if bd == 0 {
		goto v
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dQ {
		goto v
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dR
	if dR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	if be == 0 {
		goto w
	}
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dS {
		goto w
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dT
	if dT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if bf == 0 {
		ae = S
		goto W
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dU {
		ae = S
		goto W
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = dV
	if dV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bi:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = ik
W:
	il = m.G5
	if ae == il {
		y = d
		F = J
		G = K
		goto d
	}
	im = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[38])))
	in = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(in)+72))
	if dX == 0 {
		goto bj
	}
	io = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ae, dW)
	a = m.M
	B = io
bk:
	if B != 0 {
		goto bl
	}
	k = 1248
	l = d
	n = 0
	goto b
k:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto X
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		bD = c
		goto f
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = dn + 1
	bD = c
	goto f
bm:
	di = m.T0[Z].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if di != 0 {
		j = di
		d = A
		J = aC
		K = Z
		goto R
	}
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		ab = A
		goto k
	}
	hY = m.G15
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = Fn4675(m, dj, hZ)
	a = m.M
	if h0 != 0 {
		goto bn
	}
	k = 1247
	l = A
	n = 0
	goto b
Y:
	hV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hW = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if hV != hW {
		goto bo
	}
	if de <= aa {
		ab = I
		goto k
	}
	hX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(hX+aa<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if df < 1073741824 {
		dh = df
		bN = bL
		goto Z
	}
	bO = bL
aa:
	j = bO
	d = I
	J = aa + 1
	K = 0
	goto R
l:
	if Z != 0 {
		goto bm
	}
	I = A
	aa = aC
	goto Y
x:
	hN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hO = m.G32
	if hN == hO {
		goto bp
	}
	aB = z
	cY = c + 52
	Y = 0
	cZ = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Y
	hP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hQ
	c0 = 0
	r = Fn4636(m, aB, cY, cZ, c0)
	a = m.M
	if Y == c0 {
		goto y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto y
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ab:
	if r != 0 {
		goto br
	}
	H = 1247
	goto c
ac:
	fG = l2
	fH = hJ
	p = cQ
	aU = hI
	aV = hH
	o = cR
	bk = hK
	fI = 1
	goto O
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	if l2 == bH {
		gP = cT
		gQ = bH
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = cT
	aC = hM
	Z = hL
	goto l
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	cR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	if l2 == a3 {
		g6 = cQ
		g7 = a3
		g8 = cR
		goto K
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cS + 1
	goto ac
aZ:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	if l2 != 0 {
		goto bs
	}
	k = 1252
	l = bG
	n = cM
	goto b
aY:
	hy = m.G5
	if l2 == hy {
		goto bt
	}
	cH = 1243
	if l2 == 0 {
		H = cH
		goto c
	}
	hz = m.G1
	hA = m.G16
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	m.Env.PyErr_SetString(m, hB, hz+38783)
	a = m.M
	H = cH
	goto c
bt:
	cI = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[39])))
	bF = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	hD = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hC, bF, hD)
	a = m.M
	if aA == 0 {
		goto bu
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cJ {
		z = aA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cJ + 1
	z = aA
	goto x
bu:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	hE = m.G20
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_GivenExceptionMatches(m, cK, hF)
	a = m.M
	if hG != 0 {
		goto bv
	}
	H = 1247
	goto c
ad:
	cL = Fn4647(m, bF)
	a = m.M
	if cL != 0 {
		z = cL
		goto x
	}
	H = 1247
	goto c
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bs:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cP {
		b4 = l2
		aP = bG
		aQ = cN
		aR = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cP + 1
	b4 = l2
	aP = bG
	aQ = cN
	aR = cO
	goto u
bp:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cU {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cU + 1
bw:
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cV + 1
bx:
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cW {
		goto ae
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cX
	if cX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	aB = bI
	cY = c + 48
	Y = bJ
	cZ = 3
	goto bq
br:
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hR = m.G11
	if c5 == hR {
		goto by
	}
	hS = m.G13
	if c5 != hS {
		goto bz
	}
by:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c6 <= 1073741823 {
		goto bA
	}
	I = r
	aa = 0
	goto Y
af:
	if 1073741823 < bK {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	dd = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		A = a5
		aC = a6
		Z = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = a5
	aC = a6
	Z = a7
	goto l
bz:
	c9 = 1247
	da = 0
	a4 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if a4 != 0 {
		goto bB
	}
	db = 0
	at = r
	au = c9
	av = db
	aw = da
	ax = db
	goto g
bA:
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c7
	c8 = 0
	bK = c7
	a5 = r
	a6 = c8
	a7 = c8
	goto af
bB:
	hT = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(hT)+112))
	if dc == 0 {
		bz = r
		bA = c9
		bB = a4
		bC = da
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	bK = hU
	a5 = a4
	a6 = -1
	a7 = dc
	goto af
Z:
	*(*int32)(unsafe.Add(a, uint32(bN))) = dh + 1
	bO = bN
	goto aa
bo:
	if de <= aa {
		ab = I
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I+aa<<2+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dg {
		bO = bM
		goto aa
	}
	dh = dg
	bN = bM
	goto Z
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	ab = A
	goto k
V:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	aI = dM
	aJ = dO
	S = dP
	goto j
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dH {
		goto ag
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dI
	if dI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	id = m.G1
	dJ = 0
	ie = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ie)+112))
	ac = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ac != 0 {
		goto bD
	}
	cA = id + 29034
	cB = 0
	cC = dJ
	goto s
ah:
	hi = j
	hj = 1247
	goto E
bf:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto bC
	}
	goto ah
T:
	*(*int32)(unsafe.Add(a, uint32(bT))) = dD + 1
	aE = dC
	aF = dE
	aG = bT
	goto U
bE:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dz + 1
bF:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dA {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dA + 1
bG:
	bS = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dB {
		aE = ba
		aF = bb
		aG = bS
		goto U
	}
	dC = ba
	dD = dB
	dE = bb
	bT = bS
	goto T
S:
	if aD < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	h6 = m.G1
	h7 = m.G34
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+106052, c)
	a = m.M
	goto ah
be:
	dv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dv == 3 {
		goto bE
	}
	aD = dv
	goto S
bH:
	bR = 0
	dw = 1247
	if aD < bR {
		bz = j
		bA = dw
		bB = d
		bC = bR
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	dx = m.G1
	if aD == 1 {
		goto bI
	}
	dy = 29034
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dy
	ia = m.G34
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, dx+55203, c+16)
	a = m.M
	bz = j
	bA = dw
	bB = d
	bC = bR
	goto h
bI:
	dy = 106588
	goto bJ
bD:
	ig = m.G1
	ad = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ad == 0 {
		cA = ig + 106588
		cB = 1
		cC = dJ
		goto s
	}
	ih = m.G1
	aH = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH == 0 {
		cA = ih + 29034
		cB = 2
		cC = ad
		goto s
	}
	ii = m.T0[bc].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ij = Fn4914(m, ii, 3)
	a = m.M
	if !(0 <= ij) {
		an = ac
		ao = 1247
		ap = d
		aq = q
		ar = ad
		as = aH
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dK {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dL
	if dL != 0 {
		aI = ac
		aJ = ad
		S = aH
		goto j
	}
	dM = ac
	dN = q
	dO = ad
	dP = aH
	goto V
bj:
	ip = m.Env.PyObject_GetAttr(m, ae, dW)
	a = m.M
	B = ip
	goto bk
bl:
	dY = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[39])))
	bU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[41])))
	ir = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bU, ir)
	a = m.M
	if aK == 0 {
		goto bK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dZ {
		C = aK
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dZ + 1
	C = aK
ai:
	iv = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[42])))
	iw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if d3 == 0 {
		goto bL
	}
	ix = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, C, d2)
	a = m.M
	T = ix
bM:
	d4 = 1248
	if T == 0 {
		hb = B
		hc = d4
		hd = C
		goto H
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	d7 = m.Env.PyObject_IsInstance(m, B, T)
	a = m.M
	if d7 == -1 {
		bz = B
		bA = d4
		bB = d
		bC = T
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto ak
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ak:
	ea = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ea {
		goto al
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eb
	if eb != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if d7 == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	ec = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[39])))
	bV = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[43])))
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bV, iA)
	a = m.M
	if aL == 0 {
		goto bN
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		s = aL
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = ed + 1
	s = aL
am:
	iE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[38])))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if eh == 0 {
		goto bO
	}
	iG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, bW, eg)
	a = m.M
	t = iG
bP:
	if t != 0 {
		goto bQ
	}
	ei = 0
	e = 1250
	f = d
	g = ei
	h = ei
	i = s
	goto a
bK:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto bR
	}
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, d0, it)
	a = m.M
	if iu == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	d1 = Fn4647(m, bU)
	a = m.M
	if d1 == 0 {
		goto G
	}
	C = d1
	goto ai
bL:
	iy = m.Env.PyObject_GetAttr(m, C, d2)
	a = m.M
	T = iy
	goto bM
bN:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bS
	}
	iB = m.G20
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, ee, iC)
	a = m.M
	if iD == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	ef = Fn4647(m, bV)
	a = m.M
	if ef == 0 {
		goto I
	}
	s = ef
	goto am
bO:
	iH = m.Env.PyObject_GetAttr(m, bW, eg)
	a = m.M
	t = iH
	goto bP
bQ:
	iI = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[44])))
	iJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if ek == 0 {
		goto bT
	}
	iK = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, t, ej)
	a = m.M
	af = iK
bU:
	if af != 0 {
		goto bV
	}
	el = 0
	an = t
	ao = 1250
	ap = d
	aq = el
	ar = el
	as = s
	goto i
bT:
	iL = m.Env.PyObject_GetAttr(m, t, ej)
	a = m.M
	af = iL
	goto bU
bV:
	em = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
an:
	iM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iN = m.G32
	if iM == iN {
		goto bW
	}
	es = -2147483647
	ag = 0
	et = c + 52
	aM = s
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ag
	eu = 0
	u = Fn4636(m, aM, et, es, eu)
	a = m.M
	if ag == eu {
		goto z
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ex {
		goto ao
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ey
	if ey != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	ez = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ez {
		goto ap
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eA
	if eA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	U = 0
	eB = 1249
	if u == U {
		k = eB
		l = d
		n = U
		goto b
	}
	iO = m.G26
	if u == iO {
		goto aq
	}
	iP = m.G14
	if u == iP {
		goto aq
	}
	iQ = m.G5
	if u != iQ {
		goto bY
	}
aq:
	iR = m.G26
	eE = base.B2i32(u == iR)
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eF {
		goto ar
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eG
	if eG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	if eE == 0 {
		goto Q
	}
	eH = 1251
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[45])))
	ah = Fn4635(m, iT)
	a = m.M
	if ah == 0 {
		k = eH
		l = d
		n = U
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eI = m.Env.PyObject_IsInstance(m, iU, ah)
	a = m.M
	if eI != -1 {
		goto b0
	}
	e = eH
	f = d
	g = U
	h = ah
	i = 0
	goto a
bW:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eo {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = eo + 1
b1:
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	es = 2
	ag = bY
	et = c + 48
	aM = bX
	goto bX
bY:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bZ
	}
	e = eB
	f = d
	g = 0
	h = u
	i = eC
	goto a
b0:
	eJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
at:
	if eI == 0 {
		goto Q
	}
	bZ = 1252
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[46])))
	L = Fn4635(m, iW)
	a = m.M
	if L == 0 {
		k = bZ
		l = d
		n = U
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iY = m.G32
	if iX == iY {
		goto b3
	}
	aN = L
	eP = c + 52
	b2 = 0
	eQ = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b2
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iZ
	aO = Fn4636(m, aN, eP, eQ, 0)
	a = m.M
	Fn4597(m, b2)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto au
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
au:
	b3 = 0
	if aO == b3 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	eT = Fn4974(m, l0, aO, c+60)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	if eT == 1 {
		goto b5
	}
	if eT != 0 {
		k = bZ
		l = d
		n = b3
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	b4 = i0
	aP = d
	aQ = J
	aR = K
	goto u
b3:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eL {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL + 1
b6:
	eM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eM {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eM + 1
b7:
	eN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eN {
		goto aw
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eO
	if eO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	aN = b0
	eP = c + 48
	b2 = b1
	eQ = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	Fn4662(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bE = c
	goto n
bb:
	i6 = m.Env.PyObject_GetAttr(m, b7, eY)
	a = m.M
	D = i6
	goto bc
bd:
	i7 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[44])))
	i8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if e1 == 0 {
		goto b8
	}
	i9 = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, D, e0)
	a = m.M
	ai = i9
b9:
	if ai != 0 {
		goto ca
	}
	hb = D
	hc = 1254
	hd = v
	goto H
b8:
	ja = m.Env.PyObject_GetAttr(m, D, e0)
	a = m.M
	ai = ja
	goto b9
ca:
	e2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e2 {
		goto ax
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e3
	if e3 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	jb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jc = m.G32
	if jb == jc {
		goto cb
	}
	ca = 0
	e8 = c + 52
	e9 = -2147483647
	aS = v
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ai
	w = Fn4636(m, aS, e8, e9, 0)
	a = m.M
	Fn4597(m, ca)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fa {
		goto ay
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fb
	if fb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ay:
	fc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fc {
		goto az
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fd
	if fd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
az:
	cb = 0
	if w == cb {
		k = b6
		l = d
		n = cb
		goto b
	}
	jd = m.G26
	if w == jd {
		goto aA
	}
	je = m.G14
	if w == je {
		goto aA
	}
	jf = m.G5
	if w != jf {
		goto cd
	}
aA:
	jg = m.G26
	fg = base.B2i32(w == jg)
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto aB
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fi
	if fi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	if fg == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	cc = 1255
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[47])))
	N = Fn4635(m, ji)
	a = m.M
	if N == 0 {
		k = cc
		l = d
		n = cb
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jk = m.G32
	if jj == jk {
		goto cf
	}
	aT = N
	fn = -2147483647
	fo = c + 52
	cf = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cf
	jl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jl
	x = Fn4636(m, aT, fo, fn, 0)
	a = m.M
	Fn4597(m, cf)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aC:
	bg = 0
	if x == bg {
		k = cc
		l = d
		n = bg
		goto b
	}
	jm = m.G26
	if x == jm {
		goto aD
	}
	jn = m.G14
	if x == jn {
		goto aD
	}
	jo = m.G5
	if x != jo {
		goto ch
	}
aD:
	jp = m.G26
	ft = base.B2i32(x == jp)
ci:
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto aE
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if ft == 0 {
		y = d
		F = J
		G = K
		goto d
	}
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[48])))
	if jr == 0 {
		goto aF
	}
	cg = 1256
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[49])))
	aj = Fn4635(m, jt)
	a = m.M
	if aj == 0 {
		k = cg
		l = d
		n = bg
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fw = m.Env.PyObject_IsInstance(m, ju, aj)
	a = m.M
	if fw != -1 {
		goto cj
	}
	e = cg
	f = d
	g = bg
	h = aj
	i = 0
	goto a
cb:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = e4 + 1
ck:
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
cl:
	e6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e6 {
		goto aG
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e7
	if e7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ca = b9
	e8 = c + 48
	e9 = 2
	aS = b8
	goto cc
cd:
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if fe <= ff {
		fg = ff
		goto ce
	}
	e = b6
	f = d
	g = 0
	h = w
	i = fe
	goto a
cf:
	cd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fj + 1
cm:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cn:
	fl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	aT = cd
	fn = 2
	fo = c + 48
	cf = ce
	goto cg
ch:
	fr = 0
	fs = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if fr <= fs {
		ft = fs
		goto ci
	}
	e = cc
	f = d
	g = 0
	h = x
	i = fr
	goto a
aF:
	bi = 0
	fz = m.Env.PyList_New(m, bi)
	a = m.M
	if fz != 0 {
		goto co
	}
	k = 1257
	l = d
	n = bi
	goto b
cj:
	fx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	if fw != 0 {
		goto aF
	}
	bh = 0
	jv = m.G12
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn4674(m, jw, bh, bh, bh)
	a = m.M
	k = cg
	l = d
	n = bh
	goto b
co:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	Fn4597(m, jx)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jy = m.G11
	if fA == jy {
		goto cp
	}
	jz = m.G13
	if fA != jz {
		goto cq
	}
cp:
	fB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fB <= 1073741823 {
		goto cr
	}
	ch = 0
	ci = ak
	cj = 0
aJ:
	fG = t
	fH = ch
	p = d
	aU = J
	aV = K
	o = ci
	bk = cj
	fI = 0
	goto O
cq:
	fD = 1258
	bj = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if bj == 0 {
		k = fD
		l = d
		n = bi
		goto b
	}
	fE = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(jA)+112))
	if fF == fE {
		e = fD
		f = d
		g = bi
		h = bj
		i = fE
		goto a
	}
	ch = -1
	ci = bj
	cj = fF
	goto aJ
cr:
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB + 1
	fC = 0
	ch = fC
	ci = ak
	cj = fC
	goto aJ
a9:
	O = fJ
aK:
	if bk != 0 {
		goto cs
	}
	jB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jC = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jB != jC {
		goto ct
	}
	if fK <= O {
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(jD+O<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if fL < 1073741824 {
		fN = fL
		cn = cl
		goto aL
	}
	co = cl
aM:
	aW = O + 1
	ga = co
cu:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ga
	if bm == 0 {
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gb {
		goto A
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gc
	if gc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	gd = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[39])))
	cs = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[45])))
	jP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, jO, cs, jP)
	a = m.M
	if aX == 0 {
		goto cv
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ge {
		W = aX
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ge + 1
	W = aX
aN:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gh = m.Env.PyObject_IsInstance(m, jT, W)
	a = m.M
	if gh != -1 {
		goto cw
	}
	gi = 0
	an = W
	ao = 1259
	ap = p
	aq = gi
	ar = o
	as = gi
	goto i
cx:
	gI = 0
	e = 1262
	f = p
	g = gI
	h = o
	i = gI
	goto a
m:
	fR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[50])))
	P = Fn4635(m, jI)
	a = m.M
	if P != 0 {
		goto cy
	}
	k = 1263
	l = p
	n = 0
	goto b
cs:
	fO = m.T0[bk].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if fO != 0 {
		aW = O
		ga = fO
		goto cu
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto m
	}
	jE = m.G15
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = Fn4675(m, fP, jF)
	a = m.M
	if jG != 0 {
		goto cz
	}
	fQ = 0
	e = 1258
	f = p
	g = fQ
	h = o
	i = fQ
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
	co = cn
	goto aM
ct:
	if fK <= O {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o+16+O<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fM {
		co = cm
		goto aM
	}
	fN = fM
	cn = cm
	goto aL
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cy:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jK = m.G32
	if jJ == jK {
		goto cA
	}
	bl = 0
	fX = cG
	am = P
	fY = -2147483648
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bl
	jL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jM
	jN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[51])))
	if V == 0 {
		f6 = bl
		f7 = am
		goto cC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fZ {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fZ + 1
cD:
	f0 = m.Env.PyObject_Vectorcall(m, am, fX, fY, V)
	a = m.M
	Fn4597(m, bl)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f1 {
		goto aP
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f2
	if f2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	f3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	if f0 != 0 {
		goto cE
	}
	f5 = 0
	f6 = f5
	f7 = f5
cC:
	bu = f6
	bv = 1263
	bw = p
	bx = f7
	by = 0
	goto r
cA:
	cp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
cF:
	fU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fU + 1
cG:
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto aR
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aR:
	bl = cq
	fX = c + 48
	am = cp
	fY = 1
	goto cB
cE:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f0
	f8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f8 {
		y = p
		F = aU
		G = aV
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = f9
	if f9 != 0 {
		y = p
		F = aU
		G = aV
		goto d
	}
	gL = cr
	gM = p
	gN = aU
	gO = aV
	goto N
cv:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto cH
	}
	jQ = m.G20
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = m.Env.PyErr_GivenExceptionMatches(m, gf, jR)
	a = m.M
	if jS == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	gg = Fn4647(m, cs)
	a = m.M
	if gg == 0 {
		goto J
	}
	W = gg
	goto aN
cw:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto aS
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	if gh == 0 {
		goto cI
	}
	gl = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[39])))
	ct = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	jV = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jU, ct, jV)
	a = m.M
	if aY == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gm {
		E = aY
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gm + 1
	E = aY
aT:
	jZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	j0 = m.G32
	if jZ == j0 {
		goto cK
	}
	bn = -2147483647
	X = E
	Q = 0
	bo = cG
B:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j1
	gu = 0
	a1 = Fn4636(m, X, bo, bn, gu)
	a = m.M
	if Q == gu {
		goto C
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto C
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
C:
	gx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gx {
		goto aU
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gy
	if gy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	gz = 0
	gA = 1260
	if a1 != 0 {
		goto cL
	}
	e = gA
	f = p
	g = gz
	h = o
	i = 0
	goto a
cI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gG = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	br = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if gG <= br {
		goto aV
	}
	if br <= gG>>1 {
		goto aV
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gH + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = br + 1
	j3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(j3+br<<2))) = bq
	O = aW
	goto aK
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cN
	}
	jW = m.G20
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = m.Env.PyErr_GivenExceptionMatches(m, gn, jX)
	a = m.M
	if jY == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	gp = Fn4647(m, ct)
	a = m.M
	if gp == 0 {
		goto L
	}
	E = gp
	goto aT
cK:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gq + 1
cO:
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gr + 1
cP:
	cu = 2
	cv = c + 48
	gs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gs {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gt
	if gt != 0 {
		bn = cu
		X = aZ
		Q = a0
		bo = cv
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bn = cu
	X = aZ
	Q = a0
	bo = cv
	goto B
cL:
	gB = Fn4974(m, l0, a1, c+60)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aW
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aW:
	if gB == 1 {
		goto cQ
	}
	if gB != 0 {
		e = gA
		f = p
		g = gz
		h = o
		i = 0
		goto a
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	al = j2
	fJ = aW
	ck = 1
	goto P
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bp == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bE = c
	goto n
aV:
	j4 = m.Env.PyList_Append(m, a2, bq)
	a = m.M
	if j4 != -1 {
		O = aW
		goto aK
	}
	goto cx
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gJ {
		goto aX
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gK
	if gK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aX:
	ck = 0
	goto P
a7:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[52])))
	g3 = m.Env.X_PyObject_GC_New(m, kc)
	a = m.M
	if g3 != 0 {
		bt = g3
		goto a8
	}
	cz = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		ay = c
		az = cz
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		ay = c
		az = cz
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ay = c
	az = cz
	goto e
}
func Fn5041(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, nk, b, nl, fF, nm, nn, no, fG, fH, aG, t, fI, fJ, fK, fL int32
	var fM, fN, bA, np, nq, nr, ns, bB, fO, bC, fP, nt, bD, nu, fQ, bE int32
	var nv, fR, bF, fS, fT, bG, fU, fV, bH, l, aa, fW, fX, bI, nw, nx int32
	var O, aH, A, ny, nz, fY, fZ, nA, f0, f1, bJ, ab, nB, nC, bK, aI int32
	var bL, bM, aJ, aK, bN, aL, bO, bP, nD, nE, f2, f3, aM, nF, aN, f4 int32
	var f5, nG, f6, f7, nH, u, f8, nI, f9, nJ, ga, nK, gb, nL, gc, nM int32
	var gd, nN, ge, nO, gf, gg, gh, bQ, gi, nP, nQ, nR, gj, bR, nS, gk int32
	var ac, nT, gl, nU, ad, ae, gm, gn, gp, gq, gr, nV, gs, nW, nX, nY int32
	var gt, af, gu, gv, gw, gx, nZ, n0, gy, n1, n2, n3, n4, gz, bS, n5 int32
	var n6, n7, n8, gA, bT, n9, oa, gB, gC, ob, oc, gD, od, gE, oe, gF int32
	var of, gG, og, P, oh, oi, aO, gH, v, gI, oj, ok, ol, bU, gJ, gK int32
	var Q, om, on, aP, gL, gM, gN, oo, op, oq, bV, gO, gP, ag, gQ, or int32
	var aQ, ah, gR, gS, gT, bW, gU, os, ot, ou, bX, gV, gW, gX, ov, bY int32
	var bZ, ow, ox, oy, b0, gY, gZ, b1, b2, g0, g1, b3, g2, oz, aR, oA int32
	var aS, b4, oB, g3, b5, b6, oC, oD, oE, b7, g4, g5, b8, b9, g6, g7 int32
	var ca, g8, oF, aT, oG, aU, cb, oH, g9, cc, cd, oI, oJ, oK, ce, ha int32
	var hb, cf, cg, hc, hd, ch, he, oL, o, oM, aV, ci, oN, hf, cj, hg int32
	var oO, oP, oQ, ck, hh, hi, hj, cl, hk, hl, cm, aW, oR, cn, co, cp int32
	var cq, oS, hm, cr, oT, oU, oV, cs, hn, ho, hp, ct, hq, hr, ai, cu int32
	var oW, oX, oY, aX, aj, hs, ht, hu, cv, hv, oZ, o0, o1, cw, hw, hx int32
	var hy, o2, cx, cy, o3, o4, o5, cz, hz, hA, cA, cB, hB, hC, cC, hD int32
	var o6, aY, o7, aZ, cD, o8, hE, cE, cF, o9, pa, pb, cG, hF, hG, cH int32
	var cI, hH, hI, cJ, hJ, pc, s, pd, a0, cK, pe, hK, cL, hL, pf, pg int32
	var ph, cM, hM, hN, cN, cO, hO, hP, cP, hQ, pi, a1, ak, hR, hS, hT int32
	var cQ, hU, pj, pk, pl, cR, hV, hW, hX, pm, cS, cT, pn, po, pp, cU int32
	var hY, hZ, cV, cW, h0, h1, cX, h2, pq, a2, pr, a3, cY, ps, h3, cZ int32
	var c0, pt, pu, pv, c1, h4, h5, c2, c3, h6, h7, c4, h8, pw, a4, px int32
	var a5, c5, py, h9, c6, c7, pz, pA, pB, c8, ia, ib, c9, da, ic, id int32
	var db, ie, pC, a6, pD, a7, dc, pE, ig, dd, de, pF, pG, pH, df, ih int32
	var ii, dg, dh, ij, ik, di, il, pI, a8, pJ, a9, dj, pK, im, dk, dl int32
	var pL, pM, pN, dm, in, io, dn, do, ip, iq, dp, ir, pO, k, pP, ba int32
	var dq, pQ, is, dr, it, pR, pS, pT, ds, iu, iv, dt, du, iw, ix, dv int32
	var dw, pU, pV, pW, bb, al, iy, iz, iA, dx, iB, pX, pY, pZ, dy, iC int32
	var iD, iE, p0, dz, iF, p1, p2, p3, dA, iG, iH, dB, dC, iI, iJ, dD int32
	var iK, p4, bc, am, iL, iM, iN, dE, iO, p5, p6, p7, dF, iP, iQ, iR int32
	var p8, dG, dH, p9, qa, qb, dI, iS, iT, dJ, dK, iU, iV, dL, iW, qc int32
	var bd, qd, be, dM, qe, iX, dN, dO, qf, qg, qh, dP, iY, iZ, dQ, dR int32
	var i0, i1, bf, qi, qj, R, qk, ql, bg, an, i2, i3, i4, dS, i5, qm int32
	var qn, qo, dT, i6, i7, i8, qp, dU, dV, qq, qr, qs, dW, i9, ja, dX int32
	var jb, jc, bh, ao, jd, qt, qu, dY, qv, je, dZ, qw, qx, qy, d0, jf int32
	var jg, d1, jh, ji, bi, qz, qA, qB, qC, bj, qD, qE, qF, qG, bk, d2 int32
	var qH, qI, B, jj, qJ, qK, C, qL, jk, qM, qN, qO, jl, jm, jn, jo int32
	var qP, d3, qQ, qR, qS, qT, qU, ap, jp, qV, qW, jq, D, qX, qY, qZ int32
	var d4, jr, q0, q1, q2, d5, js, jt, ju, jv, bl, q3, q4, q5, d6, E int32
	var q6, q7, q8, q9, ra, bm, d7, rb, rc, F, jw, rd, re, G, rf, jx int32
	var rg, rh, ri, jy, jz, jA, jB, rj, d8, rk, rl, rm, rn, ro, d9, jC int32
	var H, bn, jD, rp, rq, rr, jE, ea, rs, rt, ru, rv, aq, rw, rx, ry int32
	var rz, eb, rA, rB, ec, jF, ed, jG, jH, ee, jI, rC, rD, rE, rF, ef int32
	var jJ, jK, jL, eg, eh, jM, jN, rG, rH, rI, jO, ei, rJ, rK, rL, rM int32
	var ar, rN, rO, rP, rQ, ej, rR, rS, ek, jP, el, jQ, jR, em, jS, rT int32
	var rU, rV, rW, en, jT, jU, jV, jW, as, rX, rY, rZ, r0, eo, g, h int32
	var ep, eq, jX, r1, jY, r2, r3, r4, r5, er, jZ, j0, j1, r6, r7, es int32
	var j2, r8, r9, sa, et, j3, j4, j5, sb, sc, eu, j6, sd, se, sf, ev int32
	var j7, j8, ew, sg, sh, at, si, j9, sj, ka, sk, sl, I, ex, kb, kc int32
	var kd, sm, sn, ey, ke, so, sp, kf, kg, kh, ez, ki, kj, kk, sq, sr int32
	var au, ss, kl, st, km, su, sv, J, eA, kn, ko, kp, sw, sx, eB, kq int32
	var sy, sz, kr, ks, kt, eC, ku, kv, kw, sA, sB, av, sC, kx, sD, ky int32
	var sE, sF, K, eD, kz, kA, kB, sG, sH, eE, kC, sI, sJ, kD, kE, kF int32
	var eF, kG, kH, kI, sK, sL, aw, sM, kJ, sN, kK, sO, sP, L, eG, kL int32
	var kM, kN, ax, sQ, sR, sS, sT, eH, sU, kO, sV, sW, sX, kP, kQ, eI int32
	var eJ, kR, kS, sY, sZ, kT, s0, s1, S, kU, s2, s3, s4, eK, kV, kW int32
	var eL, kX, kY, s5, s6, T, ay, s7, s8, s9, ta, eM, tb, kZ, tc, td int32
	var te, k0, k1, eN, eO, k2, k3, k4, tf, tg, th, ti, tj, tk, eP, k5 int32
	var tl, tm, tn, eQ, k6, k7, k8, to, tp, eR, k9, tq, tr, ts, eS, la int32
	var lb, lc, tt, tu, eT, ld, tv, tw, tx, eU, le, lf, lg, ty, tz, eV int32
	var lh, tA, tB, tC, eW, li, lj, lk, tD, tE, eX, ll, tF, tG, tH, eY int32
	var lm, ln, lo, tI, tJ, eZ, lp, tK, tL, tM, e0, lq, lr, ls, tN, tO int32
	var e1, lt, tP, tQ, tR, e2, lu, lv, lw, tS, tT, e3, lx, tU, tV, tW int32
	var e4, ly, lz, lA, tX, tY, e5, lB, tZ, t0, t1, e6, lC, lD, lE, t2 int32
	var t3, e7, lF, t4, t5, t6, e8, lG, lH, e9, t7, t8, lI, az, t9, ua int32
	var ub, uc, N, ud, lJ, ue, uf, ug, fa, lK, lL, lM, lN, lO, uh, ui int32
	var U, fb, uj, uk, ul, lP, lQ, um, un, V, lR, uo, up, uq, lS, lT int32
	var bo, ur, us, ut, uu, uv, uw, W, fc, ux, uy, uz, lU, lV, uA, uB int32
	var X, fd, uC, uD, uE, lW, lX, uF, uG, Y, lY, uH, uI, uJ, lZ, l1 int32
	var fe, l2, uK, uL, uM, uN, ff, l3, l4, l5, fg, l6, i, bp, l7, uO int32
	var uP, uQ, l8, fh, uR, uS, uT, uU, aA, uV, uW, uX, uY, w, uZ, fi int32
	var l9, fj, ma, mb, fk, mc, u0, u1, u2, md, me, bq, u3, u4, mf, br int32
	var u5, u6, aB, u7, u8, Z, u9, mg, mh, fl, mi, mj, mk, fm, ml, va int32
	var vb, vc, mm, mn, j, n, mo, mp, vd, ve, vf, mq, mr, vg, vh, vi int32
	var ms, mt, vj, vk, vl, mu, mv, vm, vn, vo, mw, mx, vp, vq, vr, my int32
	var mz, vs, vt, vu, mA, mB, vv, vw, vx, mC, mD, vy, vz, vA, mE, mF int32
	var vB, vC, vD, fn, mG, vE, vF, vG, aC, vH, vI, vJ, vK, fo, vL, vM int32
	var mH, fp, mI, vN, mJ, aD, bs, mK, vO, vP, vQ, vR, fq, mL, mM, fr int32
	var fs, mN, mO, vS, vT, vU, mP, mQ, vV, vW, vX, vY, ft, mR, mS, bt int32
	var bu, mT, fu, fv, fw, vZ, v0, v1, mU, fx, fy, fz, v2, v3, v4, p int32
	var fA, fB, mV, mW, mX, mY, mZ, m0, v5, v6, v7, fC, m1, m2, m3, bv int32
	var q, r, m4, c, d, e, f, bw, m5, m6, x, aE, y, aF, bx, m7 int32
	var m8, by, m9, na, nb, nc, nd, ne, v8, nf, v9, wa, fD, ng, bz, wb int32
	var nh, ni, wc, wd, we, wf, wg, wh, nj, fE int32
	var wi, wj, wk, wl, wm, wn, wo, wp, wq int64
	_, _, _, _, _, _, _, _, _, _, _ = nt, qL, rf, rA, rR, r1, sU, tb, ud, uZ, vL
	z = 0
	nk = m.G0
	b = nk - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	nl = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[53])))
	if fF == z {
		goto bw
	}
	if fF == l0 {
		fE = z
		goto w
	}
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+100876)
	a = m.M
	fE = -1
w:
	m.G0 = b + 272
	return fE
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
bx:
	fH = m.G1
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[53]))) = l0
	aG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[54]))) = aG
	t = 1
	if aG == 0 {
		bv = t
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fI + 1
by:
	fJ = m.G1
	fK = m.Env.PyImport_AddModuleRef(m, fJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[55]))) = fK
	if fK == 0 {
		bv = t
		goto f
	}
	fL = m.G1
	fM = m.Env.PyImport_AddModuleRef(m, fL+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[56]))) = fM
	if fM == 0 {
		bv = t
		goto f
	}
	fN = 0
	bA = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[53])))
	nq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	nr = m.Env.PyObject_SetAttrString(m, np, bA+87779, nq)
	a = m.M
	if nr < fN {
		q = fN
		r = t
		goto c
	}
	ns = m.G7
	bB = *(*int32)(unsafe.Add(a, uint32(ns)))
	if bB&-65536 == 51314688 {
		goto x
	}
	fO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bB)>>(uint(fO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC + 19312
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC + 57446
	fP = b + 64
	nt = m.Env.PyOS_snprintf(m, fP, int32(200), bC+78798, b+fO)
	a = m.M
	bD = 0
	nu = m.Env.PyErr_WarnEx(m, bD, fP, int32(1))
	a = m.M
	if bD <= nu {
		goto x
	}
	fQ = 0
	c = bD
	d = 1
	e = fQ
	f = fQ
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bw == 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < m5 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = m6
	if m6 != 0 {
		x = c
		aE = d
		y = e
		aF = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	x = c
	aE = d
	y = e
	aF = f
g:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx == 0 {
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < m7 {
		goto j
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = m8
	if m8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
j:
	by = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if by == 0 {
		goto k
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < m9 {
		goto k
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = na
	if na != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
k:
	if y == 0 {
		goto l
	}
	nb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nb {
		goto l
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nc
	if nc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	nd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nd {
		goto m
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ne
	if ne != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	v8 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[53])))
	if nf == 0 {
		goto bz
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[54])))
	if aF^1|base.B2i32(wa == 0) != 0 {
		bz = nf
		goto bA
	}
	fD = m.G1
	Fn5051(m, fD+19307, aE, fD+1482)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[53])))
	if ng == 0 {
		goto d
	}
	bz = ng
bA:
	wb = m.G1
	*(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[53]))) = 0
	nh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nh {
		goto d
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ni
	if ni != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
d:
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[53])))
	if wh != 0 {
		goto bB
	}
	nj = -1
bC:
	fE = nj
	goto w
c:
	m4 = 0
	c = q
	d = r
	e = m4
	f = m4
	goto a
f:
	q = 0
	r = bv
	goto c
x:
	bE = 0
	nv = m.G1
	fR = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[57]))) = fR
	if fR == bE {
		q = bE
		r = t
		goto c
	}
	bF = 0
	fS = m.G1
	fT = m.Env.PyBytes_FromStringAndSize(m, fS+106588, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[58]))) = fT
	if fT == bF {
		q = bF
		r = t
		goto c
	}
	bG = 0
	fU = m.G1
	fV = m.Env.PyUnicode_FromStringAndSize(m, fU+106588, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[59]))) = fV
	if fV == bG {
		q = bG
		r = t
		goto c
	}
	bH = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bH, int32(5271))
	a = m.M
	if l == bH {
		q = bH
		r = t
		goto c
	}
	aa = l + 16
	fW = 0
	fX = fW
	bI = fW
bD:
	nw = m.G1
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(nw+336688+bI))))
	O = fX
	aH = nx | 65280
	A = bI + 1
bE:
	if aH&1 == 0 {
		goto bF
	}
	ny = m.G1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny+336688+A))))
	*(*uint8)(unsafe.Add(a, uint32(aa+O))) = uint8(nz)
	fY = 1
	aJ = O + fY
	aK = A + fY
bG:
	if 5271 <= uint32(aJ) {
		goto bH
	}
	if aH&512 == 0 {
		fX = aJ
		bI = aK
		goto bD
	}
	O = aJ
	aH = int32(uint32(aH) >> 1)
	A = aK
	goto bE
bH:
	if aK != 3068 {
		goto bI
	}
	bN = 0
	aL = bN
	bO = bN
	bP = bN
bJ:
	nD = m.G1
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(nD+336080+aL))))
	f2 = nE & 511
	f3 = 0
	aM = m.Env.PyUnicode_DecodeUTF8(m, aa+bO, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	if aM == f3 {
		aN = aM
		goto y
	}
	if uint32(bP) < 20 {
		aN = aM
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = nF
y:
	if aN != 0 {
		goto bK
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f4 {
		goto z
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f5
	if f5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	q = 0
	r = 1
	goto c
bF:
	fZ = A + 2
	nA = m.G1
	f0 = nA + 336688 + A
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	bJ = f1 & 255
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f0+1))))
	if f1 <= -1 {
		goto bL
	}
	bK = fZ
	aI = ab
	bL = bJ
A:
	bM = aI + 3
	if bM == 0 {
		goto bM
	}
	base.MemoryCopy(m, aa+O, aa+(O-(bL+aI))+-3, bM)
bM:
	aJ = bM + O
	aK = bK
	goto bG
bL:
	if !(base.I32_extend8_s(ab) < 0) {
		bK = fZ
		aI = ab & 31
		bL = ab<<2&384 + bJ
		goto A
	}
	nB = m.G1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(nB+336688+A+2))))
	bK = A + 3
	aI = nC
	bL = ab<<7&16256 + bJ
	goto A
B:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = 0
	r = m3
	goto c
bI:
	v5 = m.G1
	v6 = m.G6
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	m.Env.PyErr_SetString(m, v7, v5+77302)
	a = m.M
	fC = 1
	m1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < m1 {
		q = 0
		r = fC
		goto c
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = m2
	if m2 != 0 {
		q = 0
		r = fC
		goto c
	}
	m3 = fC
	goto B
bN:
	nH = m.G1
	u = aa + f6
	f8 = m.Env.PyBytes_FromStringAndSize(m, u, int32(1002))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[60]))) = f8
	if f8 == 0 {
		goto e
	}
	nI = m.G1
	f9 = m.Env.PyBytes_FromStringAndSize(m, u+1002, int32(47))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[61]))) = f9
	if f9 == 0 {
		goto e
	}
	nJ = m.G1
	ga = m.Env.PyBytes_FromStringAndSize(m, u+1049, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[62]))) = ga
	if ga == 0 {
		goto e
	}
	nK = m.G1
	gb = m.Env.PyBytes_FromStringAndSize(m, u+1055, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[63]))) = gb
	if gb == 0 {
		goto e
	}
	nL = m.G1
	gc = m.Env.PyBytes_FromStringAndSize(m, u+1063, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[64]))) = gc
	if gc == 0 {
		goto e
	}
	nM = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, u+1069, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[65]))) = gd
	if gd == 0 {
		goto e
	}
	nN = m.G1
	ge = m.Env.PyBytes_FromStringAndSize(m, u+1077, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[66]))) = ge
	if ge == 0 {
		goto e
	}
	nO = m.G1
	gf = m.Env.PyBytes_FromStringAndSize(m, u+1094, int32(57))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[67]))) = gf
	if gf == 0 {
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto C
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bQ = 136
bO:
	gi = 1
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP+946020+bQ)))
	nR = m.Env.PyObject_Hash(m, nQ)
	a = m.M
	if nR == -1 {
		bv = gi
		goto f
	}
	gj = bQ + 4
	if gj != 764 {
		bQ = gj
		goto bO
	}
	bR = 0
	nS = m.G1
	gk = m.Env.PyLong_FromLong(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[68]))) = gk
	if gk == bR {
		q = bR
		r = gi
		goto c
	}
	ac = 0
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT != 0 {
		p = ac
		goto b
	}
	gl = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gl == 0 {
		goto h
	}
	nU = m.G1
	ad = m.Env.PyUnicode_FromStringAndSize(m, nU+94580, int32(9))
	a = m.M
	if ad == 0 {
		goto h
	}
	ae = m.Env.PyObject_GetItem(m, gl, ad)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gm {
		goto D
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gn
	if gn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto h
	}
	gp = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gq {
		goto E
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gr
	if gr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if gp == -1 {
		goto h
	}
	nV = m.G1
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[69]))) = gp
bP:
	nY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nY
	gt = 1
	af = m.Env.PyTuple_Pack(m, gt, b)
	a = m.M
	if af == 0 {
		goto bQ
	}
	gu = m.G1
	gv = Fn5042(m, 0, gu+780816, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70]))) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gw {
		gy = gv
		goto bR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gx
	if gx != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bS:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[70])))
	gy = n0
bR:
	if gy != 0 {
		goto bT
	}
bQ:
	n1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n1 != 0 {
		fA = ac
		fB = gt
		goto n
	}
bT:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 != 0 {
		p = ac
		goto b
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[71])))
	if n4 == 0 {
		goto F
	}
	gz = 0
	bS = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[53])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[72])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[73])))
	n8 = m.Env.PyObject_SetAttr(m, n5, n6, n7)
	a = m.M
	if gz <= n8 {
		goto F
	}
	gA = 1
	c = 0
	d = gA
	e = gz
	f = gA
	goto a
bK:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(nG+946020+aL+136))) = aN
	f6 = bO + f2
	f7 = bP + 1
	if f7 != 149 {
		aL = aL + 4
		bO = f6
		bP = f7
		goto bJ
	}
	goto bN
e:
	mV = 1
	mW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mW {
		mZ = 0
		goto bU
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mX
	mY = 0
	if mX == mY {
		m3 = mV
		goto B
	}
	mZ = mY
bU:
	m0 = 0
	c = m0
	d = mV
	e = mZ
	f = m0
	goto a
n:
	c = fA
	d = fB
	e = 0
	f = 1
	goto a
b:
	fA = p
	fB = 1
	goto n
h:
	gs = 1
	nW = m.G1
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[69]))) = gs
	nX = m.Env.PyErr_Occurred(m)
	a = m.M
	if nX != 0 {
		fA = ac
		fB = gs
		goto n
	}
	goto bP
F:
	bT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bT == 0 {
		p = ac
		goto b
	}
	n9 = m.G1
	oa = m.Env.PyDict_GetItemString(m, bT, n9+19312)
	a = m.M
	if oa != 0 {
		goto bV
	}
	gB = 0
	gC = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[53])))
	oc = m.Env.PyDict_SetItemString(m, bT, gC+19312, ob)
	a = m.M
	if oc < gB {
		p = gB
		goto b
	}
bV:
	gD = 0
	od = Fn5043(m)
	a = m.M
	if od < gD {
		p = gD
		goto b
	}
	gE = 0
	oe = Fn5044(m)
	a = m.M
	if oe < gE {
		p = gE
		goto b
	}
	gF = 0
	of = Fn5045(m)
	a = m.M
	if of < gF {
		p = gF
		goto b
	}
	gG = 0
	og = Fn5046(m)
	a = m.M
	if og < gG {
		p = gG
		goto b
	}
	P = 0
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[74])))
	aO = Fn5047(m, oi, P, P, P, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	if aO == P {
		p = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	gH = 0
	v = 1
	gI = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[54])))
	ok = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[74])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aO)
	a = m.M
	if !(gH <= ol) {
		c = gH
		d = 1
		e = 0
		f = v
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gJ {
		goto G
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gK
	if gK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
G:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[75])))
	aP = Fn5047(m, on, Q, Q, Q, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	gL = 2
	if aP == 0 {
		c = Q
		d = gL
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	gM = 0
	gN = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[54])))
	op = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[75])))
	oq = m.Env.PyDict_SetItem(m, oo, op, aP)
	a = m.M
	if !(gM <= oq) {
		c = 0
		d = gL
		e = gM
		f = v
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gO {
		goto H
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gP
	if gP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
H:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	gQ = m.G1
	wi = *(*int64)(unsafe.Add(a, uint32(gQ)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wi
	or = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[77])))
	aQ = Fn5047(m, or, b+64, 2, ag, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	ah = 3
	if aQ == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[78])))
	gT = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[76])))
	bW = Fn5048(m, aQ, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	if bW == 0 {
		c = ag
		d = ah
		e = 0
		f = v
		goto a
	}
	gU = 0
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[54])))
	ou = m.Env.PyDict_SetItem(m, ot, gT, bW)
	a = m.M
	if !(gU <= ou) {
		c = gU
		d = ah
		e = 0
		f = v
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gV {
		goto I
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gW
	if gW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
I:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gX
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn5048(m, ov, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if bY == 0 {
		c = gX
		d = ah
		e = 0
		f = v
		goto a
	}
	bZ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[54])))
	oy = m.Env.PyDict_SetItem(m, ox, gS, bY)
	a = m.M
	if oy < bZ {
		c = bZ
		d = ah
		e = bZ
		f = v
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gY {
		goto J
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gZ
	if gZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g0 {
		goto K
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g1
	if g1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
K:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	g2 = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oz
	aR = 1
	oA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[80])))
	aS = Fn5047(m, oA, b+64, aR, b3, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b4 = 4
	if aS == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	oB = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[79])))
	b5 = Fn5048(m, aS, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	if b5 == 0 {
		c = b1
		d = b4
		e = 0
		f = aR
		goto a
	}
	b6 = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[54])))
	oE = m.Env.PyDict_SetItem(m, oD, g3, b5)
	a = m.M
	if oE < b6 {
		c = b6
		d = b4
		e = b6
		f = aR
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g4 {
		goto L
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g5
	if g5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
L:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < g6 {
		goto M
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = g7
	if g7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
M:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	g8 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	aT = 1
	oG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[82])))
	aU = Fn5047(m, oG, b+64, aT, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	cb = 5
	if aU == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	oH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[81])))
	cc = Fn5048(m, aU, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc
	if cc == 0 {
		c = b8
		d = cb
		e = 0
		f = aT
		goto a
	}
	cd = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[54])))
	oK = m.Env.PyDict_SetItem(m, oJ, g9, cc)
	a = m.M
	if oK < cd {
		c = cd
		d = cb
		e = cd
		f = aT
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ha = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hc {
		goto O
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hd
	if hd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
O:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	he = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oL
	o = 1
	oM = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[84])))
	aV = Fn5047(m, oM, b+64, o, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	ci = 6
	if aV == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	oN = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[83])))
	cj = Fn5048(m, aV, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	if cj == 0 {
		c = cf
		d = ci
		e = 0
		f = o
		goto a
	}
	hg = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[54])))
	oQ = m.Env.PyDict_SetItem(m, oP, hf, cj)
	a = m.M
	if !(hg <= oQ) {
		c = 0
		d = ci
		e = hg
		f = o
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto P
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hk {
		goto Q
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hl
	if hl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
Q:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	aW = m.G1
	wj = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wl
	oR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	cn = Fn5047(m, oR, b+64, 6, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	co = 7
	if cn == 0 {
		c = hj
		d = co
		e = 0
		f = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	cp = m.G1
	wm = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wo
	cq = 0
bW:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hm = *(*int32)(unsafe.Add(a, uint32(b+64+cq)))
	cr = Fn5048(m, oS, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	if cr == 0 {
		ep = co
		eq = o
		goto o
	}
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[54])))
	oV = m.Env.PyDict_SetItem(m, oU, hm, cr)
	a = m.M
	if oV < 0 {
		ep = co
		eq = o
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto R
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hp = cq + 4
	if hp != 24 {
		cq = hp
		goto bW
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hq {
		goto S
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hr
	if hr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
S:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	cu = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[91])))
	aX = Fn5047(m, oY, b+64, 2, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	aj = 15
	if aX != 0 {
		goto bX
	}
	c = ai
	d = aj
	e = 0
	f = o
	goto a
p:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5055(m, ao, v2, v3, v4)
	a = m.M
	c = fx
	d = fy
	e = fz
	f = 1
	goto a
T:
	fx = bj
	fy = mU
	fz = 0
	goto p
q:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5055(m, ap, vZ, v0, v1)
	a = m.M
	c = fu
	d = fv
	e = fw
	f = 1
	goto a
U:
	fu = E
	fv = mT
	fw = 0
	goto q
i:
	x = 0
	aE = bt
	y = bu
	aF = 1
	goto g
bY:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	jY = 0
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r4 = m.G42
	r5 = m.Env.PyDict_SetItem(m, r3, r4, r2)
	a = m.M
	if jY <= r5 {
		goto bZ
	}
	c = 0
	d = h
	e = jY
	f = g
	goto a
o:
	jX = 0
	c = jX
	d = ep
	e = jX
	f = eq
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[90])))
	hu = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[89])))
	cv = Fn5048(m, aX, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	if cv == 0 {
		c = ai
		d = aj
		e = 0
		f = o
		goto a
	}
	hv = 0
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[54])))
	o1 = m.Env.PyDict_SetItem(m, o0, hu, cv)
	a = m.M
	if !(hv <= o1) {
		c = hv
		d = aj
		e = 0
		f = o
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hw {
		goto V
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hx
	if hx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
V:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hy
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cx = Fn5048(m, o2, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	if cx == 0 {
		c = hy
		d = aj
		e = 0
		f = o
		goto a
	}
	cy = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[54])))
	o5 = m.Env.PyDict_SetItem(m, o4, ht, cx)
	a = m.M
	if o5 < cy {
		c = cy
		d = aj
		e = cy
		f = o
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hz {
		goto W
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hA
	if hA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
W:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hB {
		goto X
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hC
	if hC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
X:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hD = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o6
	aY = 1
	o7 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[93])))
	aZ = Fn5047(m, o7, b+64, aY, cC, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	cD = 16
	if aZ == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	o8 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[92])))
	cE = Fn5048(m, aZ, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if cE == 0 {
		c = cA
		d = cD
		e = 0
		f = aY
		goto a
	}
	cF = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[54])))
	pb = m.Env.PyDict_SetItem(m, pa, hE, cE)
	a = m.M
	if pb < cF {
		c = cF
		d = cD
		e = cF
		f = aY
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hF {
		goto Y
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = hG
	if hG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hH {
		goto Z
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hI
	if hI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
Z:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cJ
	hJ = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pc
	s = 1
	pd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[95])))
	a0 = Fn5047(m, pd, b+64, s, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cK = 17
	if a0 == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	pe = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[94])))
	cL = Fn5048(m, a0, hK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	if cL == 0 {
		c = cH
		d = cK
		e = 0
		f = s
		goto a
	}
	hL = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[54])))
	ph = m.Env.PyDict_SetItem(m, pg, hK, cL)
	a = m.M
	if !(hL <= ph) {
		c = 0
		d = cK
		e = hL
		f = s
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hM {
		goto aa
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hN
	if hN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aa:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hO {
		goto ab
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = hP
	if hP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ab:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cP
	hQ = m.G1
	wp = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wp
	pi = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[97])))
	a1 = Fn5047(m, pi, b+64, 2, cP, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ak = 18
	if a1 == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[98])))
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[96])))
	cQ = Fn5048(m, a1, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	if cQ == 0 {
		c = cN
		d = ak
		e = 0
		f = s
		goto a
	}
	hU = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[54])))
	pl = m.Env.PyDict_SetItem(m, pk, hT, cQ)
	a = m.M
	if !(hU <= pl) {
		c = hU
		d = ak
		e = 0
		f = s
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hV = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hV {
		goto ac
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hW
	if hW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ac:
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hX
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cS = Fn5048(m, pm, hS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	if cS == 0 {
		c = hX
		d = ak
		e = 0
		f = s
		goto a
	}
	cT = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[54])))
	pp = m.Env.PyDict_SetItem(m, po, hS, cS)
	a = m.M
	if pp < cT {
		c = cT
		d = ak
		e = cT
		f = s
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hY {
		goto ad
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hZ
	if hZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < h0 {
		goto ae
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = h1
	if h1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ae:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	h2 = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pq
	a2 = 1
	pr = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[100])))
	a3 = Fn5047(m, pr, b+64, a2, cX, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	cY = 19
	if a3 == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	ps = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[99])))
	cZ = Fn5048(m, a3, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	if cZ == 0 {
		c = cV
		d = cY
		e = 0
		f = a2
		goto a
	}
	c0 = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[54])))
	pv = m.Env.PyDict_SetItem(m, pu, h3, cZ)
	a = m.M
	if pv < c0 {
		c = c0
		d = cY
		e = c0
		f = a2
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h4 {
		goto af
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = h5
	if h5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
af:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < h6 {
		goto ag
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = h7
	if h7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ag:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	a4 = 1
	px = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[102])))
	a5 = Fn5047(m, px, b+64, a4, c4, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	c5 = 21
	if a5 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	py = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[101])))
	c6 = Fn5048(m, a5, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c6
	if c6 == 0 {
		c = c2
		d = c5
		e = 0
		f = a4
		goto a
	}
	c7 = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[54])))
	pB = m.Env.PyDict_SetItem(m, pA, h9, c6)
	a = m.M
	if pB < c7 {
		c = c7
		d = c5
		e = c7
		f = a4
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ah:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ic = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ic {
		goto ai
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = id
	if id != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ai:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = db
	ie = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pC
	a6 = 1
	pD = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[104])))
	a7 = Fn5047(m, pD, b+64, a6, db, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	dc = 22
	if a7 == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	pE = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[103])))
	dd = Fn5048(m, a7, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd == 0 {
		c = c9
		d = dc
		e = 0
		f = a6
		goto a
	}
	de = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[54])))
	pH = m.Env.PyDict_SetItem(m, pG, ig, dd)
	a = m.M
	if pH < de {
		c = de
		d = dc
		e = de
		f = a6
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ih {
		goto aj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ii
	if ii != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aj:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ij = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ij {
		goto ak
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik
	if ik != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ak:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = di
	il = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	a8 = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[106])))
	a9 = Fn5047(m, pJ, b+64, a8, di, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	dj = 23
	if a9 == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	pK = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[105])))
	dk = Fn5048(m, a9, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	if dk == 0 {
		c = dg
		d = dj
		e = 0
		f = a8
		goto a
	}
	dl = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[54])))
	pN = m.Env.PyDict_SetItem(m, pM, im, dk)
	a = m.M
	if pN < dl {
		c = dl
		d = dj
		e = dl
		f = a8
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	in = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < in {
		goto al
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = io
	if io != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
al:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ip {
		goto am
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iq
	if iq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
am:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dp
	ir = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pO
	k = 1
	pP = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[108])))
	ba = Fn5047(m, pP, b+64, k, dp, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	dq = 24
	if ba == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	pQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[107])))
	dr = Fn5048(m, ba, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dr
	if dr == 0 {
		c = dn
		d = dq
		e = 0
		f = k
		goto a
	}
	it = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[54])))
	pT = m.Env.PyDict_SetItem(m, pS, is, dr)
	a = m.M
	if !(it <= pT) {
		c = 0
		d = dq
		e = it
		f = k
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iu {
		goto an
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = iv
	if iv != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
an:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < iw {
		goto ao
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ix
	if ix != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
ao:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[111])))
	bb = Fn5047(m, pW, b+64, 2, dv, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	al = 25
	if bb == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bb
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[110])))
	iA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[109])))
	dx = Fn5048(m, bb, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	if dx == 0 {
		c = dt
		d = al
		e = 0
		f = k
		goto a
	}
	iB = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[54])))
	pZ = m.Env.PyDict_SetItem(m, pY, iA, dx)
	a = m.M
	if !(iB <= pZ) {
		c = iB
		d = al
		e = 0
		f = k
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iC {
		goto ap
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iD
	if iD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
ap:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iE
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dz = Fn5048(m, p0, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	if dz == 0 {
		c = iE
		d = al
		e = 0
		f = k
		goto a
	}
	iF = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[54])))
	p3 = m.Env.PyDict_SetItem(m, p2, iz, dz)
	a = m.M
	if !(iF <= p3) {
		c = 0
		d = al
		e = iF
		f = k
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iG = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aq:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
ar:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	iK = m.G1
	wq = *(*int64)(unsafe.Add(a, uint32(iK)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = wq
	p4 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	bc = Fn5047(m, p4, b+64, 2, dD, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	am = 26
	if bc == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[114])))
	iN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[112])))
	dE = Fn5048(m, bc, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	if dE == 0 {
		c = dB
		d = am
		e = 0
		f = k
		goto a
	}
	iO = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[54])))
	p7 = m.Env.PyDict_SetItem(m, p6, iN, dE)
	a = m.M
	if !(iO <= p7) {
		c = 0
		d = am
		e = iO
		f = k
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iP = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iP {
		goto as
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iQ
	if iQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
as:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iR
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dG = Fn5048(m, p8, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	if dG == 0 {
		c = 0
		d = am
		e = iR
		f = k
		goto a
	}
	dH = 0
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[54])))
	qb = m.Env.PyDict_SetItem(m, qa, iM, dG)
	a = m.M
	if qb < dH {
		c = dH
		d = am
		e = dH
		f = k
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto at
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
at:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iU {
		goto au
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = iV
	if iV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
au:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	iW = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qc
	bd = 1
	qd = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[116])))
	be = Fn5047(m, qd, b+64, bd, dL, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	dM = 27
	if be == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	qe = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[115])))
	dN = Fn5048(m, be, iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dN
	if dN == 0 {
		c = dJ
		d = dM
		e = 0
		f = bd
		goto a
	}
	dO = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[54])))
	qh = m.Env.PyDict_SetItem(m, qg, iX, dN)
	a = m.M
	if qh < dO {
		c = dO
		d = dM
		e = dO
		f = bd
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iY {
		goto av
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = iZ
	if iZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
av:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i0 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i0 {
		goto aw
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i1
	if i1 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bf = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	R = 1
	qk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[119])))
	ql = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[120])))
	bg = Fn5047(m, qk, b+64, 2, ql, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	an = 29
	if bg == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[118])))
	i4 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[117])))
	dS = Fn5048(m, bg, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	if dS == 0 {
		c = dQ
		d = an
		e = 0
		f = R
		goto a
	}
	i5 = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[54])))
	qo = m.Env.PyDict_SetItem(m, qn, i4, dS)
	a = m.M
	if !(i5 <= qo) {
		c = 0
		d = an
		e = i5
		f = R
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i6 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < i6 {
		goto ax
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = i7
	if i7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
ax:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i8
	qp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dU = Fn5048(m, qp, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	if dU == 0 {
		c = 0
		d = an
		e = i8
		f = R
		goto a
	}
	dV = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[54])))
	qs = m.Env.PyDict_SetItem(m, qr, i3, dU)
	a = m.M
	if qs < dV {
		c = dV
		d = an
		e = dV
		f = R
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < i9 {
		goto ay
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ja
	if ja != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < jb {
		goto az
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = jc
	if jc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
az:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5049(m, ao, b+60, b+48, b+44)
	a = m.M
	jd = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[122])))
	dY = Fn5047(m, qu, b+64, 1, bh, bh)
	a = m.M
	if dY == bh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	qv = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[121])))
	dZ = Fn5048(m, dY, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dZ
	if dZ == 0 {
		goto r
	}
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[54])))
	qy = m.Env.PyDict_SetItem(m, qx, je, dZ)
	a = m.M
	if qy < 0 {
		goto r
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < jf {
		goto aA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = jg
	if jg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jh {
		goto aB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = ji
	if ji != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aB:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	qz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5040(m, qz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	qA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5040(m, qA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	qB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5040(m, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
b0:
	ap = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5049(m, ap, b+44, b+48, b+60)
	a = m.M
	jp = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	qW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[123])))
	jq = 0
	D = Fn5047(m, qW, b+64, 1, jq, jq)
	a = m.M
	if D != 0 {
		goto b1
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d6 = qX
aC:
	E = 0
	Fn5040(m, E)
	a = m.M
	Fn5040(m, E)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5040(m, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5040(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	Fn5040(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	q8 = m.G3
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = Fn5050(m, ap, q9)
	a = m.M
	if ra != 0 {
		goto b2
	}
	mT = 45
	goto U
r:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5040(m, qC)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	qD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5040(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bj
	qE = m.G3
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	qG = Fn5050(m, ao, qF)
	a = m.M
	if qG == 0 {
		mU = 36
		goto T
	}
	bk = m.G1
	Fn5051(m, bk+19312, 36, bk+1482)
	a = m.M
	Fn5052(m, ao, b+56, b+52, b+40)
	a = m.M
	d2 = 39
	qH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[121])))
	qI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[124])))
	B = Fn5053(m, qH, qI)
	a = m.M
	if B == 0 {
		mU = d2
		goto T
	}
	jj = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[121])))
	qK = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[57])))
	C = Fn5054(m, qJ, qK, B)
	a = m.M
	if C == 0 {
		fx = bj
		fy = d2
		fz = B
		goto p
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[54])))
	qN = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[121])))
	qO = m.Env.PyDict_SetItem(m, qM, qN, C)
	a = m.M
	if !(0 <= qO) {
		fx = C
		fy = d2
		fz = B
		goto p
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto aD
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	jn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jn {
		goto aE
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jo
	if jo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5040(m, qP)
	a = m.M
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d3
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5040(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d3
	qR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5040(m, qR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d3
	qS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	qT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5055(m, ao, qS, qT, qU)
	a = m.M
	goto b0
aF:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	if d9 != 0 {
		goto b3
	}
	bt = 53
	bu = 0
	goto i
b1:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[121])))
	d4 = Fn5048(m, D, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	if d4 == 0 {
		d6 = D
		goto aC
	}
	jr = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[54])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[125])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, d4)
	a = m.M
	if q2 < 0 {
		d6 = D
		goto aC
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	js = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < js {
		goto aG
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jt
	if jt != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ju {
		goto aH
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jv
	if jv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aH:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bl
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5040(m, q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5040(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5040(m, q5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	goto aF
b2:
	bm = m.G1
	Fn5051(m, bm+19312, 45, bm+1482)
	a = m.M
	Fn5052(m, ap, b+40, b+52, b+56)
	a = m.M
	d7 = 48
	rb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[125])))
	rc = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[124])))
	F = Fn5053(m, rb, rc)
	a = m.M
	if F == 0 {
		mT = d7
		goto U
	}
	jw = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[125])))
	re = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[57])))
	G = Fn5054(m, rd, re, F)
	a = m.M
	if G == 0 {
		fu = E
		fv = d7
		fw = F
		goto q
	}
	rf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	jx = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[54])))
	rh = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[125])))
	ri = m.Env.PyDict_SetItem(m, rg, rh, G)
	a = m.M
	if !(0 <= ri) {
		fu = G
		fv = d7
		fw = F
		goto q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto aI
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	jA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jA {
		goto aJ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jB
	if jB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aJ:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5040(m, rj)
	a = m.M
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d8
	rk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5040(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5040(m, rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d8
	rm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5055(m, ap, rm, rn, ro)
	a = m.M
	goto aF
b3:
	jC = 0
	H = 1
	bn = 53
	jD = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[126])))
	rq = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[127])))
	rr = m.Env.PyDict_SetItem(m, d9, rp, rq)
	a = m.M
	if !(jC <= rr) {
		c = 0
		d = bn
		e = jC
		f = H
		goto a
	}
	jE = m.G1
	ea = 0
	rs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rt = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[128])))
	ru = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[129])))
	rv = m.Env.PyDict_SetItem(m, rs, rt, ru)
	a = m.M
	if !(ea <= rv) {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	aq = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[130])))
	rx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[124])))
	ry = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[54])))
	rz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[131])))
	eb = Fn5056(m, aq+780688, rw, rx, ry, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if eb == 0 {
		c = ea
		d = bn
		e = 0
		f = H
		goto a
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	rB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(rB)+76)) = ec
	jF = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jF {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jF + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jG = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jG {
		goto s
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jH
	if jH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
s:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ee
	jI = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[54])))
	rD = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[130])))
	rE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rF = m.Env.PyDict_SetItem(m, rC, rD, rE)
	a = m.M
	if !(ee <= rF) {
		c = 0
		d = bn
		e = ee
		f = H
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jJ {
		goto aK
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jK
	if jK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
aK:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jL
	eg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eg
	eh = 59
	if eg == 0 {
		c = 0
		d = eh
		e = jL
		f = H
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[132])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[81])))
	rI = m.Env.PyDict_SetItem(m, eg, rG, rH)
	a = m.M
	if !(jM <= rI) {
		c = 0
		d = eh
		e = jM
		f = H
		goto a
	}
	jO = m.G1
	ei = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	rK = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[128])))
	rL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[133])))
	rM = m.Env.PyDict_SetItem(m, rJ, rK, rL)
	a = m.M
	if rM < ei {
		c = ei
		d = eh
		e = ei
		f = H
		goto a
	}
	ar = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[134])))
	rO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[124])))
	rP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	rQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[135])))
	ej = Fn5056(m, ar+780704, rN, rO, rP, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if ej == 0 {
		bt = 59
		bu = 0
		goto i
	}
	rR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(rS)+76)) = ek
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = jP + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jQ {
		goto t
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jR
	if jR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
t:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	jS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[54])))
	rU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[134])))
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rW = m.Env.PyDict_SetItem(m, rT, rU, rV)
	a = m.M
	if !(em <= rW) {
		c = em
		d = 59
		e = 0
		f = 1
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jT = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jT {
		goto aL
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jU
	if jU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
aL:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jV
	jW = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW == 0 {
		bt = 85
		bu = jV
		goto i
	}
	as = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	rY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[124])))
	rZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[54])))
	r0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[137])))
	eo = Fn5056(m, as+780720, rX, rY, rZ, r0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	g = 1
	h = 85
	if eo != 0 {
		goto bY
	}
	ep = h
	eq = g
	goto o
bZ:
	er = *(*int32)(unsafe.Add(a, uint32(b)+52))
	jZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jZ {
		goto aM
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = j0
	if j0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aM:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j1
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[121])))
	es = Fn5057(m, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = es
	if es == 0 {
		c = j1
		d = 86
		e = 0
		f = g
		goto a
	}
	j2 = 0
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r9 = m.G33
	sa = m.Env.PyDict_SetItem(m, r8, es, r9)
	a = m.M
	if !(j2 <= sa) {
		c = 0
		d = h
		e = j2
		f = g
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto aN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aN:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[125])))
	eu = Fn5057(m, sc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	if eu == 0 {
		c = j5
		d = 87
		e = 0
		f = g
		goto a
	}
	j6 = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	se = m.G33
	sf = m.Env.PyDict_SetItem(m, sd, eu, se)
	a = m.M
	if !(j6 <= sf) {
		c = 0
		d = h
		e = j6
		f = g
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j7 {
		goto aO
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8
	if j8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aO:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ew
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[75])))
	at = Fn5057(m, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	if at == ew {
		goto aP
	}
	si = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[138])))
	sj = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if ka == 0 {
		goto b4
	}
	sk = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, at, j9)
	a = m.M
	I = sk
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I == 0 {
		goto aP
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kb = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kb {
		goto aQ
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = kc
	if kc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aQ:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kd
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[130])))
	ey = Fn5057(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ey
	if ey != 0 {
		goto b6
	}
	c = 0
	d = 88
	e = kd
	f = g
	goto a
aP:
	c = ew
	d = 88
	e = 0
	f = g
	goto a
b4:
	sl = m.Env.PyObject_GetAttr(m, at, j9)
	a = m.M
	I = sl
	goto b5
b6:
	ke = 0
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sp = m.Env.PyDict_SetItem(m, so, I, ey)
	a = m.M
	if !(ke <= sp) {
		c = 0
		d = h
		e = ke
		f = g
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kf {
		goto aR
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kg
	if kg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ez = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ki {
		goto aS
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = kj
	if kj != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
aS:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kk
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[75])))
	au = Fn5057(m, sr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	if au == kk {
		goto aT
	}
	ss = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[75])))
	st = *(*int32)(unsafe.Add(a, uint32(au)+4))
	km = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if km == 0 {
		goto b7
	}
	su = m.T0[km].(func(*base.Module, int32, int32) int32)(m, au, kl)
	a = m.M
	J = su
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		goto aT
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kn = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < kn {
		goto aU
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ko
	if ko != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
aU:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kp
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[130])))
	eB = Fn5057(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eB
	if eB != 0 {
		goto b9
	}
	c = 0
	d = 89
	e = kp
	f = g
	goto a
aT:
	c = kh
	d = 89
	e = 0
	f = g
	goto a
b7:
	sv = m.Env.PyObject_GetAttr(m, au, kl)
	a = m.M
	J = sv
	goto b8
b9:
	kq = 0
	sy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sz = m.Env.PyDict_SetItem(m, sy, J, eB)
	a = m.M
	if !(kq <= sz) {
		c = 0
		d = h
		e = kq
		f = g
		goto a
	}
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aV
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ks
	if ks != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aV:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kt
	eC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ku = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ku {
		goto aW
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = kv
	if kv != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
aW:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kw
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[75])))
	av = Fn5057(m, sB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	if av == kw {
		goto aX
	}
	sC = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[139])))
	sD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if ky == 0 {
		goto ca
	}
	sE = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, av, kx)
	a = m.M
	K = sE
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto aX
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kz {
		goto aY
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kA
	if kA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
aY:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[130])))
	eE = Fn5057(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eE
	if eE != 0 {
		goto cc
	}
	c = 0
	d = 90
	e = kB
	f = g
	goto a
aX:
	c = kt
	d = 90
	e = 0
	f = g
	goto a
ca:
	sF = m.Env.PyObject_GetAttr(m, av, kx)
	a = m.M
	K = sF
	goto cb
cc:
	kC = 0
	sI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sJ = m.Env.PyDict_SetItem(m, sI, K, eE)
	a = m.M
	if !(kC <= sJ) {
		c = 0
		d = h
		e = kC
		f = g
		goto a
	}
	kD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kD {
		goto aZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kE
	if kE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aZ:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kF
	eF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kG {
		goto a0
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kH
	if kH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
a0:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[75])))
	aw = Fn5057(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	if aw == kI {
		goto a1
	}
	sM = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[140])))
	sN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(sN)+72))
	if kK == 0 {
		goto cd
	}
	sO = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aw, kJ)
	a = m.M
	L = sO
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	if L == 0 {
		goto a1
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kL = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kL {
		goto a2
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kM
	if kM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
a2:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	ax = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[136])))
	sR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	sS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[54])))
	sT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[141])))
	eH = Fn5056(m, ax+780736, sQ, sR, sS, sT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eH
	if eH != 0 {
		goto cf
	}
	c = 0
	d = 91
	e = kN
	f = g
	goto a
a1:
	c = kF
	d = 91
	e = 0
	f = g
	goto a
cd:
	sP = m.Env.PyObject_GetAttr(m, aw, kJ)
	a = m.M
	L = sP
	goto ce
cf:
	sU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	kO = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sX = m.Env.PyDict_SetItem(m, sV, L, sW)
	a = m.M
	if !(kO <= sX) {
		c = 0
		d = h
		e = kO
		f = g
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kP {
		goto a3
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kQ
	if kQ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kR {
		goto a4
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kS
	if kS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[81])))
	kT = Fn5057(m, sZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	if kT == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[134])))
	S = Fn5057(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	if S == 0 {
		c = eI
		d = 92
		e = 0
		f = g
		goto a
	}
	kU = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s4 = m.Env.PyDict_SetItem(m, s2, s3, S)
	a = m.M
	if !(kU <= s4) {
		c = 0
		d = h
		e = kU
		f = g
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kV {
		goto a5
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kW
	if kW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
a5:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	kX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kX {
		goto a6
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kY
	if kY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[83])))
	T = Fn5057(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	ay = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[136])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[124])))
	s9 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[54])))
	ta = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[142])))
	eM = Fn5056(m, ay+780752, s7, s8, s9, ta)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eM
	if eM == 0 {
		c = eL
		d = 93
		e = 0
		f = g
		goto a
	}
	tb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	kZ = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	td = *(*int32)(unsafe.Add(a, uint32(b)+52))
	te = m.Env.PyDict_SetItem(m, tc, T, td)
	a = m.M
	if !(kZ <= te) {
		c = 0
		d = h
		e = kZ
		f = g
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < k0 {
		goto a7
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = k1
	if k1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k2 {
		goto a8
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k3
	if k3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
a8:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	tf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tg = m.G11
	th = m.G45
	ti = m.Env.PyDict_SetItem(m, tf, th, tg)
	a = m.M
	if !(k4 <= ti) {
		c = eN
		d = h
		e = 0
		f = g
		goto a
	}
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[78])))
	eP = Fn5057(m, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eP
	if eP == 0 {
		c = eN
		d = 95
		e = 0
		f = g
		goto a
	}
	k5 = 0
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tm = m.G11
	tn = m.Env.PyDict_SetItem(m, tl, eP, tm)
	a = m.M
	if !(k5 <= tn) {
		c = 0
		d = h
		e = k5
		f = g
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	k6 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < k6 {
		goto a9
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k7
	if k7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
a9:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k8
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[94])))
	eR = Fn5057(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR
	if eR == 0 {
		c = k8
		d = 96
		e = 0
		f = g
		goto a
	}
	k9 = 0
	tq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tr = m.G11
	ts = m.Env.PyDict_SetItem(m, tq, eR, tr)
	a = m.M
	if !(k9 <= ts) {
		c = 0
		d = h
		e = k9
		f = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	la = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < la {
		goto ba
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb
	if lb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ba:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lc
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[85])))
	eT = Fn5057(m, tu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	if eT == 0 {
		c = lc
		d = 97
		e = 0
		f = g
		goto a
	}
	ld = 0
	tv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tw = m.G33
	tx = m.Env.PyDict_SetItem(m, tv, eT, tw)
	a = m.M
	if !(ld <= tx) {
		c = 0
		d = h
		e = ld
		f = g
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	le = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < le {
		goto bb
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = lf
	if lf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bb:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[143])))
	eV = Fn5057(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eV
	if eV == 0 {
		c = lg
		d = 98
		e = 0
		f = g
		goto a
	}
	lh = 0
	tA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tB = m.G33
	tC = m.Env.PyDict_SetItem(m, tA, eV, tB)
	a = m.M
	if !(lh <= tC) {
		c = 0
		d = h
		e = lh
		f = g
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	li = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < li {
		goto bc
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = lj
	if lj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bc:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[86])))
	eX = Fn5057(m, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eX
	if eX == 0 {
		c = lk
		d = 99
		e = 0
		f = g
		goto a
	}
	ll = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tG = m.G33
	tH = m.Env.PyDict_SetItem(m, tF, eX, tG)
	a = m.M
	if !(ll <= tH) {
		c = 0
		d = h
		e = ll
		f = g
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lm = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lm {
		goto bd
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = ln
	if ln != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bd:
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[144])))
	eZ = Fn5057(m, tJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eZ
	if eZ == 0 {
		c = lo
		d = 100
		e = 0
		f = g
		goto a
	}
	lp = 0
	tK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tL = m.G33
	tM = m.Env.PyDict_SetItem(m, tK, eZ, tL)
	a = m.M
	if !(lp <= tM) {
		c = 0
		d = h
		e = lp
		f = g
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lq = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lq {
		goto be
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lr
	if lr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
be:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ls
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[87])))
	e1 = Fn5057(m, tO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e1
	if e1 == 0 {
		c = ls
		d = 101
		e = 0
		f = g
		goto a
	}
	lt = 0
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tQ = m.G33
	tR = m.Env.PyDict_SetItem(m, tP, e1, tQ)
	a = m.M
	if !(lt <= tR) {
		c = 0
		d = h
		e = lt
		f = g
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lu {
		goto bf
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = lv
	if lv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
bf:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lw
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[145])))
	e3 = Fn5057(m, tT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	if e3 == 0 {
		c = lw
		d = 102
		e = 0
		f = g
		goto a
	}
	lx = 0
	tU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	tV = m.G33
	tW = m.Env.PyDict_SetItem(m, tU, e3, tV)
	a = m.M
	if !(lx <= tW) {
		c = 0
		d = h
		e = lx
		f = g
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ly = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ly {
		goto bg
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = lz
	if lz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bg:
	lA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[110])))
	e5 = Fn5057(m, tY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e5
	if e5 == 0 {
		c = lA
		d = 103
		e = 0
		f = g
		goto a
	}
	lB = 0
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t0 = m.G33
	t1 = m.Env.PyDict_SetItem(m, tZ, e5, t0)
	a = m.M
	if !(lB <= t1) {
		c = 0
		d = h
		e = lB
		f = g
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bh:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[89])))
	e7 = Fn5057(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e7
	if e7 == 0 {
		c = lE
		d = 104
		e = 0
		f = g
		goto a
	}
	lF = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t5 = m.G33
	t6 = m.Env.PyDict_SetItem(m, t4, e7, t5)
	a = m.M
	if !(lF <= t6) {
		c = 0
		d = h
		e = lF
		f = g
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bi:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[92])))
	lI = Fn5057(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	if lI == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	az = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[136])))
	ua = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[124])))
	ub = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[54])))
	uc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[146])))
	N = Fn5056(m, az+780768, t9, ua, ub, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	if N == 0 {
		c = e9
		d = 105
		e = 0
		f = g
		goto a
	}
	ud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lJ = 0
	ue = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ug = m.Env.PyDict_SetItem(m, ue, uf, N)
	a = m.M
	if !(lJ <= ug) {
		c = 0
		d = h
		e = lJ
		f = g
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	lK = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bj:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lN {
		goto bk
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[112])))
	U = Fn5057(m, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	if U == 0 {
		c = lM
		d = 106
		e = 0
		f = g
		goto a
	}
	fb = 0
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uk = m.G33
	ul = m.Env.PyDict_SetItem(m, uj, U, uk)
	a = m.M
	if !(fb <= ul) {
		c = fb
		d = h
		e = 0
		f = g
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lP {
		goto bl
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lQ
	if lQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[114])))
	V = Fn5057(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	if V == 0 {
		c = fb
		d = 107
		e = 0
		f = g
		goto a
	}
	lR = 0
	uo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	up = m.G33
	uq = m.Env.PyDict_SetItem(m, uo, V, up)
	a = m.M
	if !(lR <= uq) {
		c = 0
		d = h
		e = lR
		f = g
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lS {
		goto bm
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lT
	if lT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bm:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bo
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	us = m.G11
	ut = m.G44
	uu = m.Env.PyDict_SetItem(m, ur, ut, us)
	a = m.M
	if !(bo <= uu) {
		c = bo
		d = h
		e = 0
		f = g
		goto a
	}
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[99])))
	W = Fn5057(m, uw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	if W == 0 {
		c = bo
		d = 109
		e = 0
		f = g
		goto a
	}
	fc = 0
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uy = m.G33
	uz = m.Env.PyDict_SetItem(m, ux, W, uy)
	a = m.M
	if !(fc <= uz) {
		c = fc
		d = h
		e = 0
		f = g
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lU {
		goto bn
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lV
	if lV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[117])))
	X = Fn5057(m, uB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	if X == 0 {
		c = fc
		d = 110
		e = 0
		f = g
		goto a
	}
	fd = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uD = m.G33
	uE = m.Env.PyDict_SetItem(m, uC, X, uD)
	a = m.M
	if !(fd <= uE) {
		c = fd
		d = h
		e = 0
		f = g
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lW {
		goto bo
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lX
	if lX != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[109])))
	Y = Fn5057(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	if Y == 0 {
		c = fd
		d = 111
		e = 0
		f = g
		goto a
	}
	lY = 0
	uH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uI = m.G33
	uJ = m.Env.PyDict_SetItem(m, uH, Y, uI)
	a = m.M
	if !(lY <= uJ) {
		c = 0
		d = h
		e = lY
		f = g
		goto a
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lZ {
		goto bp
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l1
	if l1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bp:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fe
	l2 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	uL = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[147])))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uN = m.Env.PyDict_SetItem(m, uK, uL, uM)
	a = m.M
	if !(fe <= uN) {
		c = fe
		d = 84
		e = 0
		f = g
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < l3 {
		goto bq
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = l4
	if l4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bq:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	fg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	if fg == 0 {
		bt = 115
		bu = l5
		goto i
	}
	l6 = 0
	i = 1
	bp = 115
	l7 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[148])))
	uP = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[149])))
	uQ = m.Env.PyDict_SetItem(m, fg, uO, uP)
	a = m.M
	if !(l6 <= uQ) {
		c = 0
		d = bp
		e = l6
		f = i
		goto a
	}
	l8 = m.G1
	fh = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[128])))
	uT = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[150])))
	uU = m.Env.PyDict_SetItem(m, uR, uS, uT)
	a = m.M
	if !(fh <= uU) {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	aA = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[151])))
	uW = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	uX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[54])))
	uY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[152])))
	w = Fn5056(m, aA+780784, uV, uW, uX, uY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w == 0 {
		c = fh
		d = bp
		e = 0
		f = i
		goto a
	}
	uZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = fi
	l9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < l9 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = l9 + 1
	fj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ma = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ma {
		goto u
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = mb
	if mb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
u:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fk
	mc = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[54])))
	u1 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[151])))
	u2 = m.Env.PyDict_SetItem(m, u0, u1, w)
	a = m.M
	if !(fk <= u2) {
		c = 0
		d = bp
		e = fk
		f = i
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < md {
		goto br
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = me
	if me != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
br:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[151])))
	mf = Fn5057(m, u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	br = 126
	if mf == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[147])))
	aB = Fn5057(m, u6)
	a = m.M
	if aB == 0 {
		c = bq
		d = br
		e = 0
		f = i
		goto a
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = Fn5058(m, u8, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5040(m, u9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	mg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mg {
		goto bs
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mh
	if mh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < mi {
		goto bt
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = mj
	if mj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
bt:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mk
	if Z == 0 {
		c = 0
		d = br
		e = mk
		f = i
		goto a
	}
	fm = 0
	ml = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[54])))
	vb = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[153])))
	vc = m.Env.PyDict_SetItem(m, va, vb, Z)
	a = m.M
	if !(fm <= vc) {
		c = fm
		d = br
		e = 0
		f = i
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mm {
		goto bu
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mn
	if mn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bu:
	j = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	n = 129
	if j == 0 {
		c = fm
		d = n
		e = 0
		f = i
		goto a
	}
	mo = 0
	mp = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[154])))
	ve = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[155])))
	vf = m.Env.PyDict_SetItem(m, j, vd, ve)
	a = m.M
	if !(mo <= vf) {
		c = 0
		d = n
		e = mo
		f = i
		goto a
	}
	mq = 0
	mr = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[156])))
	vh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[157])))
	vi = m.Env.PyDict_SetItem(m, j, vg, vh)
	a = m.M
	if !(mq <= vi) {
		c = 0
		d = n
		e = mq
		f = i
		goto a
	}
	ms = 0
	mt = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[158])))
	vk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[159])))
	vl = m.Env.PyDict_SetItem(m, j, vj, vk)
	a = m.M
	if !(ms <= vl) {
		c = 0
		d = n
		e = ms
		f = i
		goto a
	}
	mu = 0
	mv = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[160])))
	vn = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[161])))
	vo = m.Env.PyDict_SetItem(m, j, vm, vn)
	a = m.M
	if !(mu <= vo) {
		c = 0
		d = n
		e = mu
		f = i
		goto a
	}
	mw = 0
	mx = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[162])))
	vq = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[163])))
	vr = m.Env.PyDict_SetItem(m, j, vp, vq)
	a = m.M
	if !(mw <= vr) {
		c = 0
		d = n
		e = mw
		f = i
		goto a
	}
	my = 0
	mz = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[164])))
	vt = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[165])))
	vu = m.Env.PyDict_SetItem(m, j, vs, vt)
	a = m.M
	if !(my <= vu) {
		c = 0
		d = n
		e = my
		f = i
		goto a
	}
	mA = 0
	mB = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[166])))
	vw = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[167])))
	vx = m.Env.PyDict_SetItem(m, j, vv, vw)
	a = m.M
	if !(mA <= vx) {
		c = 0
		d = n
		e = mA
		f = i
		goto a
	}
	mC = 0
	mD = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[168])))
	vz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[169])))
	vA = m.Env.PyDict_SetItem(m, j, vy, vz)
	a = m.M
	if !(mC <= vA) {
		c = 0
		d = n
		e = mC
		f = i
		goto a
	}
	mE = 0
	mF = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[170])))
	vC = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[171])))
	vD = m.Env.PyDict_SetItem(m, j, vB, vC)
	a = m.M
	if !(mE <= vD) {
		c = 0
		d = n
		e = mE
		f = i
		goto a
	}
	fn = 0
	mG = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[128])))
	vF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[98])))
	vG = m.Env.PyDict_SetItem(m, j, vE, vF)
	a = m.M
	if !(fn <= vG) {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	aC = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172])))
	vI = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	vJ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[54])))
	vK = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[173])))
	fo = Fn5056(m, aC+780800, vH, vI, vJ, vK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	if fo == 0 {
		c = fn
		d = n
		e = 0
		f = i
		goto a
	}
	vL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	vM = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fp = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(mH)+64)) = fp
	mI = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mI {
		mJ = mH
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mI + 1
	vN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mJ = vN
cg:
	*(*int32)(unsafe.Add(a, uint32(mJ)+76)) = j
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD + 1
	if aD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	mK = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[54])))
	vP = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[172])))
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vR = m.Env.PyDict_SetItem(m, vO, vP, vQ)
	a = m.M
	if vR < bs {
		c = bs
		d = n
		e = bs
		f = i
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mL = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mL {
		goto bv
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mM
	if mM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bv:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fr
	fs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	if fs == fr {
		p = fr
		goto b
	}
	mN = 0
	mO = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[175])))
	vT = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[176])))
	vU = m.Env.PyDict_SetItem(m, fs, vS, vT)
	a = m.M
	if vU < mN {
		p = mN
		goto b
	}
	mP = 0
	mQ = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[54])))
	vW = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[177])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if vY < mP {
		p = mP
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+52))
	mR = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mR {
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mS
	if mS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	goto d
bz:
	wc = m.Env.PyErr_Occurred(m)
	a = m.M
	if wc != 0 {
		goto d
	}
	wd = m.G1
	we = m.G3
	wf = *(*int32)(unsafe.Add(a, uint32(we)))
	m.Env.PyErr_SetString(m, wf, wd+19307)
	a = m.M
	goto d
bB:
	nj = 0
	goto bC
}
func Fn5132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var j, p7, b, g6, g7, g8, p8, p9, qa, qb, g9, ha, hb, dw, hc, bv int32
	var hd, qc, bw, he, hf, qd, qe, c, b0, hg, qf, qg, qh, qi, hh, hi int32
	var hj, hk, hl, qj, hm, hn, dx, ho, hp, hq, hr, qk, ql, qm, qn, R int32
	var hs, qo, qp, dy, dz, ht, hu, dA, dB, hv, hw, b1, b2, qq, b3, qr int32
	var b4, hx, hy, hz, hA, hB, hC, hD, hE, qs, hF, qt, qu, qv, qw, dC int32
	var qx, qy, hG, hH, qz, dD, aq, hI, qA, hJ, hK, hL, qB, qC, dE, dF int32
	var hM, hN, qD, ar, bc, hO, b5, hP, hQ, qE, dG, as, at, G, qF, qG int32
	var qH, au, hR, hS, hT, J, hU, hV, k, qI, hW, qJ, qK, dH, dI, hX int32
	var hY, dJ, dK, dL, hZ, h0, b6, b7, qL, qM, qN, b8, h1, h2, h3, dM int32
	var h4, h5, b9, ca, dN, h6, h7, dO, h8, h9, f, g, ia, ib, qO, qP int32
	var qQ, qR, qS, dP, ic, id, d, ie, ig, qT, qU, qV, qW, qX, dQ, ih int32
	var ii, ij, e, ik, qY, dR, qZ, bx, il, im, q0, q1, q2, in, dS, io int32
	var ip, dT, iq, ir, is, it, iu, q3, by, iv, q4, iw, q5, q6, q7, cb int32
	var ix, iy, dU, iz, iA, bz, iB, dV, iC, q8, dW, q9, bA, iD, iE, ra int32
	var rb, rc, iF, dX, iG, iH, iI, rd, dY, re, bB, iJ, iK, rf, rg, rh int32
	var iL, dZ, iM, cc, ri, iN, rj, iO, rk, rl, d0, d1, d2, iP, iQ, d3 int32
	var rm, rn, d4, d5, iR, iS, d6, d7, d8, iT, iU, cd, ce, ro, rp, rq int32
	var cf, iV, iW, iX, d9, iY, iZ, i0, av, rr, rs, rt, ru, i1, i2, rv int32
	var cg, i3, i4, i5, rw, rx, ry, rz, ea, rA, rB, i6, i7, rC, eb, rD int32
	var bC, i8, i9, rE, rF, rG, ja, ec, jb, jc, rH, ed, rI, bD, jd, je int32
	var rJ, rK, rL, jf, ee, jg, jh, ji, ef, jj, jk, ch, rM, jl, rN, jm int32
	var rO, rP, ci, jn, rQ, rR, eg, jo, jp, eh, jq, jr, js, rS, rT, jt int32
	var ei, rU, ej, ju, rV, rW, bE, ek, jv, rX, rY, rZ, jw, r0, el, jx int32
	var jy, em, r1, r2, en, jz, jA, eo, jB, jC, cj, jD, jE, jF, bd, jG int32
	var jH, jI, jJ, r3, r4, H, jK, jL, ck, r5, r6, r7, r8, jM, jN, ep int32
	var jO, jP, bF, aw, r9, eq, jQ, jR, er, jS, jT, sa, jU, jV, ax, sb int32
	var es, jW, et, jX, jY, sc, jZ, j0, ab, eu, sd, j1, se, sf, sg, sh int32
	var si, j2, j3, j4, sj, j5, be, j6, j7, j8, j9, ka, kb, S, Z, cl int32
	var cm, bf, sk, sl, sm, T, kc, cn, kd, ke, kf, sn, so, kg, sp, kh int32
	var ki, sq, co, sr, ss, st, ay, su, sv, sw, sx, kj, kk, sy, cp, kl int32
	var km, kn, ko, sz, kp, kq, sA, bg, kr, ks, kt, ev, sB, sC, bG, sD int32
	var sE, ew, ex, ku, kv, ey, ez, eA, kw, kx, cq, cr, sF, sG, ac, ky int32
	var sH, sI, sJ, kz, kA, eB, kB, kC, cs, kD, ct, sK, sL, aa, sM, sN int32
	var eC, bh, kE, kF, eD, eE, kG, kH, az, cu, cv, sO, sP, bH, kI, sQ int32
	var kJ, sR, sS, eF, kK, kL, kM, kN, cw, bI, eG, sT, cx, cy, sU, eH int32
	var kO, kP, kQ, kR, sV, sW, kS, eI, kT, sX, sY, kU, eJ, sZ, s0, s1 int32
	var s2, kV, s3, s4, s5, s6, s7, s8, s9, ta, tb, eK, kW, kX, eL, kY int32
	var kZ, tc, td, eM, k0, eN, k1, k2, eO, k3, k4, k5, U, k6, te, tf int32
	var k7, k8, eP, k9, tg, la, eQ, th, cz, cA, bJ, ti, tj, lb, cB, tk int32
	var eR, lc, eS, ld, le, eT, cC, tl, eU, eV, lf, tm, tn, to, eW, eX int32
	var lg, lh, li, lj, eY, cD, tp, tq, bK, tr, ts, eZ, bL, lk, ll, e0 int32
	var e1, e2, lm, ln, bi, cE, cF, tt, aA, lo, tu, tv, lp, lq, e3, lr int32
	var ls, lt, lu, lv, lw, tw, e4, lx, ly, lz, bM, lA, tx, lB, e5, lC int32
	var lD, cG, cH, ty, tz, e6, e7, tA, lE, e8, lF, lG, e9, tB, tC, fa int32
	var fb, lH, lI, fc, fd, fe, lJ, lK, cI, cJ, tD, tE, tF, tG, ff, lL int32
	var lM, fg, lN, lO, lP, tH, tI, cK, fh, tJ, lQ, tK, tL, tM, tN, tO int32
	var lR, fi, lS, lT, lU, cL, tP, tQ, tR, ad, ae, N, tS, tT, tU, V int32
	var I, bN, tV, lV, tW, tX, fj, fk, lW, lX, fl, fm, fn, lY, lZ, cM int32
	var cN, tY, tZ, t0, t1, l9, fo, ma, mb, mc, fp, md, fq, me, mf, mg int32
	var fr, mh, mi, cO, t2, t3, bO, fs, t4, t5, ft, fu, mj, mk, fv, fw int32
	var fx, ml, mm, cP, cQ, t6, t7, t8, t9, mn, fy, mo, mp, mq, aB, ua int32
	var ub, uc, ud, mr, ms, ue, cR, mt, mu, mv, cS, mw, uf, ug, mx, fz int32
	var uh, bP, my, ui, uj, uk, fA, bQ, cT, ul, um, un, mz, bR, uo, up int32
	var uq, ur, bj, us, ut, uu, uv, uw, ux, mA, mB, fB, mC, uy, O, aC int32
	var uz, cU, fC, uA, uB, uC, uD, mD, fD, uE, uF, uG, mE, mF, fE, mG int32
	var uH, bk, mH, mI, uI, mJ, cV, uJ, uK, bS, mK, mL, bl, fF, cW, mM int32
	var mN, uL, uM, uN, uO, uP, uQ, bm, mO, mP, uR, uS, uT, fG, fH, cX int32
	var K, uU, uV, uW, uX, uY, uZ, u0, u1, u2, mQ, mR, u3, u4, u5, cY int32
	var u6, u7, u8, mS, mT, u9, fI, va, vb, vc, vd, ve, fJ, cZ, fK, vf int32
	var vg, bT, vh, vi, fL, fM, mU, mV, fN, fO, fP, mW, mX, c0, c1, vj int32
	var vk, af, mY, vl, fQ, vm, mZ, m0, fR, m1, m2, m3, m4, c2, m5, vn int32
	var vo, vp, m6, m7, m8, bn, fS, m9, na, fT, vq, vr, fU, fV, nb, nc int32
	var fW, fX, fY, nd, ne, c3, c4, vs, vt, vu, vv, nf, ng, nh, fZ, ni int32
	var nj, nk, nl, nm, f0, nn, no, np, ag, ah, f1, nq, nr, ns, nt, nu int32
	var f2, c5, bo, nv, nw, nx, ny, nz, nA, nB, nC, nD, f3, f4, nE, nF int32
	var nG, nH, nI, f5, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, W, c6, c7 int32
	var c8, X, P, bp, bq, nS, f6, c9, vw, nT, vx, nU, vy, vz, f7, nV int32
	var f8, nW, nX, f9, vA, vB, ga, gb, nY, nZ, gc, gd, ge, n0, n1, da int32
	var db, vC, vD, vE, dc, n2, n3, n4, gf, n5, n6, n7, br, gg, n8, vF int32
	var gh, vG, bU, n9, oa, vH, vI, vJ, ob, gi, dd, vK, vL, gj, gk, oc int32
	var od, gl, gm, gn, oe, of, de, df, vM, vN, bV, og, vO, oh, vP, vQ int32
	var dg, oi, oj, gp, ok, ol, gq, om, on, oo, op, oq, h, i, or, os int32
	var ot, gr, gs, gt, dh, vR, vS, gu, gv, ou, ov, gw, gx, gy, ow, ox int32
	var di, dj, vT, vU, bW, oy, vV, oz, vW, vX, dk, oA, oB, gz, oC, oD int32
	var gA, oE, oF, oG, oH, oI, oJ, gB, oK, Q, gC, gD, gE, gF, Y, dl int32
	var dm, dn, bX, do, dp, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, aD, gR, gS, gT, gU, gV, gW, ai, aj, ak, al, am, an int32
	var ao, o4, o5, o6, o7, o8, o9, pa, pb, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, pc, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, bs int32
	var bt, bu, pd, pe, pf, pg, ph, pi, L, pj, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, dq, pk int32
	var pl, dr, pm, pn, ds, po, pp, dt, pq, pr, du, ps, pt, dv, pu, pv int32
	var pw, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, bY, ba, bb, bZ, ap, p1, p2, p3, p4, p5, p6 int32
	_, _, _ = qv, sg, tM
	j = 0
	p7 = m.G0
	b = p7 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
ci:
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g7 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g7 + 1
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < g8 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = g8 + 1
ck:
	p8 = m.G26
	if l7 == p8 {
		goto ar
	}
	p9 = m.G14
	if l7 == p9 {
		goto ar
	}
	qa = m.G5
	if l7 != qa {
		goto cl
	}
ar:
	qb = m.G26
	hb = base.B2i32(l7 == qb)
cm:
	if hb == 0 {
		goto cn
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dw <= 1073741823 {
		goto co
	}
	c = l7
	b0 = dw
as:
	if 1073741823 < b0 {
		goto at
	}
	hg = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hg
	if hg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	qf = m.G26
	if c == qf {
		goto au
	}
	qg = m.G14
	if c == qg {
		goto au
	}
	qh = m.G5
	if c != qh {
		goto cp
	}
au:
	qi = m.G26
	hj = base.B2i32(c == qi)
cq:
	if hj != 0 {
		goto cr
	}
	hk = 0
	f = hk
	g = hk
cs:
	ia = m.G5
	if l1 == ia {
		d = ia
		goto j
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qO = m.G44
	if ib != qO {
		goto ct
	}
	d = l1
j:
	ie = m.G5
	if l2 == ie {
		e = ie
		goto k
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qT = m.G44
	if ig != qT {
		goto cu
	}
	e = l2
k:
	ik = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[54])))
	dR = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[107])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, qY, dR, qZ)
	a = m.M
	if bx == 0 {
		goto cv
	}
	il = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < il {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = il + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	io = bx
cx:
	ip = m.Env.PyObject_IsInstance(m, l0, io)
	a = m.M
	if ip == -1 {
		goto av
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iq {
		goto aw
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ir
	if ir != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aw:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	if ip == is {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l0
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < it {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = it + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	iu = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q3
	by = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if by == 0 {
		goto cA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iv {
		iw = by
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = iv + 1
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iw = q4
cB:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[180])))
	q7 = m.Env.PyObject_VectorcallMethod(m, q6, b+48, int32(-2147483647), iw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q7
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cb == 0 {
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ix {
		goto r
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iy
	if iy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iz = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < iz {
		goto ax
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = iA
	if iA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bz != 0 {
		goto cC
	}
cA:
	gR = d
	gS = e
	gT = 0
	gU = 244
	gV = f
	gW = g
ay:
	ai = gR
	aj = gS
	ak = gT
	al = gU
	am = gV
	an = 0
	ao = gW
c:
	o4 = ai
	o5 = aj
	o6 = ak
	o7 = al
	o8 = am
	o9 = 0
	pa = an
	pb = ao
cD:
	gX = o4
	gY = o5
	gZ = o6
	g0 = o7
	g1 = o8
	g2 = o9
	g3 = pa
	g4 = pb
	g5 = 0
az:
	pc = 0
	aE = gX
	aF = gY
	aG = gZ
	aH = g0
	aI = g1
	aJ = g2
	aK = g3
	aL = g4
	aM = g5
	aN = pc
	aO = pc
f:
	aP = 0
	n = aE
	o = aF
	p = c
	q = aG
	r = aH
	s = aI
	t = aJ
	u = aK
	v = aL
	w = aM
	x = aN
	y = aO
	z = aP
	A = aP
	B = aP
	C = aP
	D = aP
	E = aP
	F = aP
b:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dq == 0 {
		goto s
	}
	pk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < pk {
		goto s
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pl
	if pl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
s:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dr == 0 {
		goto t
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pm {
		goto t
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pn
	if pn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
t:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto u
	}
	po = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < po {
		goto u
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = pp
	if pp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
u:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dt == 0 {
		goto v
	}
	pq = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < pq {
		goto v
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = pr
	if pr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if du == 0 {
		goto w
	}
	ps = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < ps {
		goto w
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pt
	if pt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
w:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if dv == 0 {
		goto x
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pu {
		goto x
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pv
	if pv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
x:
	pw = m.G1
	Fn5051(m, pw+43367, r, pw+1482)
	a = m.M
	aQ = 0
	aR = n
	aS = o
	aT = b
	aU = p
	aV = q
	aW = s
	aX = t
	aY = u
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	a7 = D
	a8 = E
	a9 = F
y:
	if aZ == 0 {
		goto z
	}
	px = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < px {
		goto z
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = py
	if py != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	pz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pz {
		goto A
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pA
	if pA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if a9 == 0 {
		goto B
	}
	pB = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pB {
		goto B
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pC
	if pC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
B:
	if a8 == 0 {
		goto C
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pD {
		goto C
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pE
	if pE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	if a7 == 0 {
		goto D
	}
	pF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < pF {
		goto D
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pG
	if pG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	if a6 == 0 {
		goto E
	}
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto E
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pI
	if pI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	if a5 == 0 {
		goto F
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pJ {
		goto F
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pK
	if pK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
F:
	if a4 == 0 {
		goto G
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pL {
		goto G
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pM
	if pM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
G:
	if a3 == 0 {
		goto H
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pN {
		goto H
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pO
	if pO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pP {
		goto I
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pQ
	if pQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a1 == 0 {
		goto J
	}
	pR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pR {
		goto J
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pS
	if pS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	if a0 == 0 {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pV {
		goto L
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pW
	if pW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aY == 0 {
		goto M
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pX {
		goto M
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pY
	if pY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
M:
	if aV == 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < pZ {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = p0
	if p0 != 0 {
		bY = aQ
		ba = aR
		bb = aS
		bZ = aT
		ap = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bY = aQ
	ba = aR
	bb = aS
	bZ = aT
	ap = aU
l:
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < p1 {
		goto aA
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = p2
	if p2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aA:
	p3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < p3 {
		goto aB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = p4
	if p4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	if ap == 0 {
		goto N
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < p5 {
		goto N
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = p6
	if p6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	m.G0 = bZ + 176
	return bY
aC:
	l = 0
	n = l1
	o = l2
	p = l7
	q = pj
	r = 231
	s = l
	t = l
	u = l
	v = l
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
	E = l
	F = l
	goto b
cl:
	g9 = 0
	ha = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if ha < g9 {
		pj = g9
		goto aC
	}
	hb = ha
	goto cm
cn:
	bv = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bv
	if bv != 0 {
		goto cE
	}
	pj = 0
	goto aC
co:
	hc = dw + 1
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc
	c = l7
	b0 = hc
	goto as
cE:
	hd = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hd {
		bw = bv
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hd + 1
	qc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bw = qc
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bw
	he = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < he {
		goto aD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf
	if hf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l7)))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = qe
	b0 = qd
	goto as
aE:
	L = 0
	n = l1
	o = l2
	p = pe
	q = pf
	r = pg
	s = L
	t = ph
	u = pi
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	goto b
g:
	pd = 0
	pe = bs
	pf = bt
	pg = bu
	ph = pd
	pi = pd
	goto aE
cp:
	hh = 0
	hi = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hh <= hi {
		hj = hi
		goto cq
	}
	bs = c
	bt = hh
	bu = 232
	goto g
O:
	aD = 0
	aQ = gG
	aR = gH
	aS = gI
	aT = b
	aU = c
	aV = gJ
	aW = gK
	aX = gL
	aY = gM
	aZ = gN
	a0 = gO
	a1 = gP
	a2 = gQ
	a3 = aD
	a4 = aD
	a5 = aD
	a6 = aD
	a7 = aD
	a8 = aD
	a9 = aD
	goto y
aF:
	o3 = 0
	gG = oU
	gH = oV
	gI = oW
	gJ = oX
	gK = oY
	gL = oZ
	gM = o0
	gN = o1
	gO = o2
	gP = o3
	gQ = o3
	goto O
aG:
	oU = oM
	oV = oN
	oW = oO
	oX = oP
	oY = oQ
	oZ = oR
	o0 = oS
	o1 = oT
	o2 = 0
	goto aF
m:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bX
	oL = 0
	oM = dl
	oN = dm
	oO = dn
	oP = bX
	oQ = do
	oR = oL
	oS = oL
	oT = dp
	goto aG
cr:
	hl = 0
	qj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hm = m.Env.PySequence_Contains(m, c, qj)
	a = m.M
	if !(hl <= hm) {
		bs = c
		bt = hl
		bu = 233
		goto g
	}
	if hm != 1 {
		goto cG
	}
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hn
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+52))
	hq = *(*int32)(unsafe.Add(a, uint32(ho)+56))
	if hq == hn {
		goto aH
	}
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+4))
	if hr == 0 {
		goto aH
	}
	qk = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	R = qk
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	hs = 234
	if R != 0 {
		goto cH
	}
	bs = c
	bt = 0
	bu = hs
	goto g
cG:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hE
	qs = m.G5
	if c != qs {
		goto cI
	}
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hF + 21148
	qt = m.G4
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.Env.PyErr_Format(m, qu, hF+106228, b+32)
	a = m.M
	qw = m.G5
	bs = qw
	bt = hE
	bu = 236
	goto g
aH:
	if hp == 0 {
		goto cJ
	}
	ql = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	if ql != 0 {
		qm = Fn5121(m, c, dx)
		a = m.M
		R = qm
		goto aI
	}
cJ:
	qn = Fn5122(m, c, dx)
	a = m.M
	R = qn
	goto aI
cH:
	qo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qp = m.G32
	if qo == qp {
		goto cK
	}
	b1 = b + 52
	b2 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qq
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qr = Fn5058(m, b3, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qr
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b4 == 0 {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto aJ
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hB
	if hB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if hC != 0 {
		goto cL
	}
	hD = 0
	pe = c
	pf = hD
	pg = hs
	ph = hz
	pi = hD
	goto aE
cK:
	dy = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ht {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = ht + 1
cM:
	hu = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hu {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hu + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	dA = 2
	dB = b + 48
	hv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hv {
		b1 = dB
		b2 = dA
		goto P
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hw
	if hw != 0 {
		b1 = dB
		b2 = dA
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b1 = dB
	b2 = dA
	goto P
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bY = hC
	ba = l1
	bb = l2
	bZ = b
	ap = c
	goto l
cI:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qx = m.G9
	qy = m.G1
	if dC == qx {
		goto cO
	}
	hG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[181])))
	hH = m.G10
	qz = base.B2i32(dC == hH)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = qz
	if dC == hH {
		goto aK
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	if hG == dD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hG, b+48, int32(-2147483647), int32(0))
	a = m.M
	if aq != 0 {
		goto cQ
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hI
	bs = c
	bt = hI
	bu = 236
	goto g
aL:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b5 == 0 {
		goto R
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hP {
		goto R
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hQ
	if hQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
R:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qE
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dG
	as = dG
	at = dG
cR:
	G = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qH = Fn5120(m, qF, qG, b+160, b+164, b+168, hO)
	a = m.M
	switch qH + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = G
		r = 236
		s = as
		t = G
		u = G
		v = at
		w = G
		x = G
		y = G
		z = G
		A = G
		B = G
		C = G
		D = G
		E = G
		F = G
		goto b
	case 1:
		goto cS
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if at == 0 {
		goto S
	}
	hR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hR {
		goto S
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hS
	if hS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
S:
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hT
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if as == hT {
		goto T
	}
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hU {
		goto T
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hV
	if hV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	qI = m.Env.PyObject_IsInstance(m, l0, au)
	a = m.M
	switch qI + 1 {
	case 0:
		n = l1
		o = l2
		p = c
		q = k
		r = 237
		s = J
		t = k
		u = k
		v = au
		w = k
		x = k
		y = k
		z = k
		A = k
		B = k
		C = k
		D = k
		E = k
		F = k
		goto b
	case 1:
		as = J
		at = au
		goto cR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hW + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	qJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qK = m.G32
	if qJ != qK {
		b6 = -2147483647
		b7 = b + 52
		goto U
	}
	dH = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hX + 1
cU:
	hY = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hY {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hY + 1
cV:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	dK = 2
	dL = b + 48
	hZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < hZ {
		b6 = dK
		b7 = dL
		goto U
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = h0
	if h0 != 0 {
		b6 = dK
		b7 = dL
		goto U
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	b6 = dK
	b7 = dL
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qN = Fn5058(m, qM, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qN
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b8 == 0 {
		goto V
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h1 {
		goto V
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h2
	if h2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h3
	dM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	h4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h4 {
		goto aM
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = h5
	if h5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b9 != 0 {
		goto cW
	}
	gR = l1
	gS = l2
	gT = h3
	gU = 238
	gV = J
	gW = au
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ar
	if ar != 0 {
		hO = bc
		goto aL
	}
	bs = c
	bt = 0
	bu = 236
	goto g
cP:
	qD = m.Env.PyObject_GetIter(m, c)
	a = m.M
	ar = qD
	bc = dD
	goto h
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	qB = m.G13
	if hL == qB {
		goto cX
	}
	qC = m.G11
	if hL != qC {
		goto cY
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aq
	hO = 0
	goto aL
aK:
	qA = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qA
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		ar = c
		bc = 1
		goto h
	}
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + hK
	ar = c
	bc = hK
	goto h
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	goto aK
cY:
	dE = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	dF = 0
	hM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hM {
		ar = dE
		bc = dF
		goto h
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hN
	if hN != 0 {
		ar = dE
		bc = dF
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ar = dE
	bc = dF
	goto h
cS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f = as
	g = at
	goto cs
cW:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < h6 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = h7
	if h7 != 0 {
		dl = b9
		dm = l1
		dn = l2
		bX = ca
		do = J
		dp = au
		goto m
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	dl = b9
	dm = l1
	dn = l2
	bX = ca
	do = J
	dp = au
	goto m
ct:
	qP = m.G44
	qQ = m.Env.PyType_IsSubtype(m, ib, qP)
	a = m.M
	if qQ != 0 {
		d = l1
		goto j
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(qR)+87)))
	if qS&32 != 0 {
		d = l1
		goto j
	}
	dP = m.Env.PySet_New(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if dP == 0 {
		gR = l1
		gS = l2
		gT = 0
		gU = 240
		gV = f
		gW = g
		goto ay
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ic {
		goto aO
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = id
	if id != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = dP
	goto j
cu:
	qU = m.G44
	qV = m.Env.PyType_IsSubtype(m, ig, qU)
	a = m.M
	if qV != 0 {
		e = l2
		goto k
	}
	qW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+87)))
	if qX&32 != 0 {
		e = l2
		goto k
	}
	dQ = m.Env.PySet_New(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	if dQ == 0 {
		ih = 0
		ai = d
		aj = l2
		ak = ih
		al = 242
		am = f
		an = ih
		ao = g
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e = dQ
	goto k
W:
	Y = 0
	n = d
	o = e
	p = c
	q = gC
	r = gD
	s = f
	t = Y
	u = gE
	v = g
	w = Y
	x = Y
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = gF
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gB
	Q = 0
	aQ = oJ
	aR = d
	aS = e
	aT = b
	aU = c
	aV = Q
	aW = f
	aX = Q
	aY = gB
	aZ = g
	a0 = Q
	a1 = Q
	a2 = Q
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = oK
	goto y
aR:
	vR = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	vS = m.G32
	if vR == vS {
		goto cZ
	}
	di = b + 48 | 4
	dj = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	vT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vT
	vU = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	if bW == 0 {
		goto c0
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oy {
		oz = bW
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = oy + 1
	vV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oz = vV
c1:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vX = m.Env.PyObject_Vectorcall(m, vW, di, dj, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vX
	dk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dk == 0 {
		goto Y
	}
	oA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oA {
		goto Y
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oB
	if oB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oC = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < oC {
		goto aS
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = oD
	if oD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oE = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oE {
		goto aT
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oF
	if oF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
aT:
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if oH != 0 {
		oJ = oH
		gB = oG
		oK = bz
		goto aQ
	}
c0:
	oI = 0
	gC = oI
	gD = 253
	gE = oI
	gF = bz
	goto W
Z:
	gC = 0
	gD = gr
	gE = gs
	gF = gt
	goto W
cy:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iH
	iI = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[54])))
	dY = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[74])))
	re = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, rd, dY, re)
	a = m.M
	if bB == iH {
		goto c2
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iJ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iJ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	cc = bB
c4:
	ri = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[183])))
	rj = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if iO == 0 {
		goto c5
	}
	rk = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, cc, iN)
	a = m.M
	d0 = rk
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	d1 = 259
	if d0 == 0 {
		os = d1
		goto aU
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iP = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < iP {
		goto aV
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = iQ
	if iQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G32
	if rm == rn {
		goto c7
	}
	cd = b + 52
	ce = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	rq = Fn5058(m, rp, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rq
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto ab
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iV {
		goto ab
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iW
	if iW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iX
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aW:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i0
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if av == i0 {
		h = d1
		i = iX
		goto a
	}
	rr = m.G26
	if av == rr {
		goto aX
	}
	rs = m.G14
	if av == rs {
		goto aX
	}
	rt = m.G5
	if av != rt {
		goto c8
	}
aX:
	ru = m.G26
	cg = av
	i3 = base.B2i32(av != ru)
c9:
	i4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i4 {
		goto aY
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i5
	if i5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if i3 != 0 {
		goto da
	}
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[69])))
	if rx == 0 {
		goto aZ
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto aZ
	}
	ea = 0
	rA = m.G12
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	Fn5133(m, rB, ea)
	a = m.M
	ai = d
	aj = e
	ak = ea
	al = 260
	am = f
	an = ea
	ao = g
	goto c
cC:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dV
	iC = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[54])))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[172])))
	q9 = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, q8, dW, q9)
	a = m.M
	if bA == dV {
		goto db
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bA
	dh = bA
	goto aR
a0:
	ai = d
	aj = e
	ak = 0
	al = 243
	am = f
	an = iB
	ao = g
	goto c
av:
	iB = 0
	goto a0
cv:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto a1
	}
	q0 = m.G20
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = m.Env.PyErr_GivenExceptionMatches(m, im, q1)
	a = m.M
	if q2 != 0 {
		goto dd
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = in
	iB = in
	goto a0
a1:
	dS = Fn5066(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	if dS == 0 {
		goto av
	}
	io = dS
	goto cx
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
db:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto a2
	}
	ra = m.G20
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	rc = m.Env.PyErr_GivenExceptionMatches(m, iE, rb)
	a = m.M
	if rc != 0 {
		goto de
	}
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	iG = iF
df:
	gr = 253
	gs = iG
	gt = bz
	goto Z
a2:
	dX = Fn5066(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dX
	if dX != 0 {
		dh = dX
		goto aR
	}
	iG = 0
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
c2:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto a3
	}
	rf = m.G20
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, iK, rg)
	a = m.M
	if rh != 0 {
		goto dg
	}
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iL
	iM = iL
dh:
	ai = d
	aj = e
	ak = 0
	al = 259
	am = f
	an = iM
	ao = g
	goto c
a3:
	dZ = Fn5066(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dZ
	if dZ != 0 {
		cc = dZ
		goto c4
	}
	iM = 0
	goto dh
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
c5:
	rl = m.Env.PyObject_GetAttr(m, cc, iN)
	a = m.M
	d0 = rl
	goto c6
aU:
	ot = 0
	ai = d
	aj = e
	ak = ot
	al = os
	am = f
	an = ot
	ao = g
	goto c
c7:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iR {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iR + 1
di:
	iS = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iS + 1
dj:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	d7 = 2
	d8 = b + 48
	iT = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iT {
		cd = d8
		ce = d7
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iU
	if iU != 0 {
		cd = d8
		ce = d7
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	cd = d8
	ce = d7
	goto aa
a:
	or = 0
	o4 = d
	o5 = e
	o6 = or
	o7 = h
	o8 = f
	o9 = i
	pa = or
	pb = g
	goto cD
c8:
	i1 = 0
	i2 = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if i2 < i1 {
		h = d1
		i = i1
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cg = rv
	i3 = base.B2i32(i2 == 0)
	goto c9
a4:
	vw = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[184])))
	vx = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(vx)+72))
	if nU == 0 {
		goto dk
	}
	vy = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, c9, nT)
	a = m.M
	f7 = vy
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	nV = 261
	if f7 == 0 {
		os = nV
		goto aU
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	nW = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < nW {
		goto a5
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = nX
	if nX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vA = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	vB = m.G32
	if vA == vB {
		goto dm
	}
	da = b + 52
	db = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	vC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vE = Fn5058(m, vD, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vE
	dc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dc == 0 {
		goto ad
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < n2 {
		goto ad
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = n3
	if n3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ad:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n5 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < n5 {
		goto a6
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = n6
	if n6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
a6:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n7
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if br == n7 {
		h = nV
		i = n4
		goto a
	}
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gg
	n8 = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[54])))
	gh = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[172])))
	vG = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, vF, gh, vG)
	a = m.M
	if bU == gg {
		goto dn
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	dd = bU
dp:
	vK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	vL = m.G32
	if vK == vL {
		goto dq
	}
	de = b + 48 | 4
	df = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
	vM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vM
	vN = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bV
	if bV == 0 {
		goto dr
	}
	og = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < og {
		oh = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = og + 1
	vO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	oh = vO
ds:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vQ = m.Env.PyObject_Vectorcall(m, vP, de, df, oh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = vQ
	dg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dg == 0 {
		goto af
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oi {
		goto af
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oj
	if oj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ok = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ok {
		goto a7
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = ol
	if ol != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	om = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < om {
		goto a8
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = on
	if on != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a8:
	oo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if op != 0 {
		oJ = op
		gB = oo
		oK = br
		goto aQ
	}
dr:
	oq = 0
	gC = oq
	gD = 262
	gE = oq
	gF = br
	goto W
da:
	jc = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[54])))
	ed = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[83])))
	rI = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, rH, ed, rI)
	a = m.M
	if bD == 0 {
		goto dt
	}
	jd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jd {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jd + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	jh = bD
dv:
	ji = m.Env.PyObject_IsInstance(m, l0, jh)
	a = m.M
	if ji != -1 {
		goto dw
	}
	h = 273
	i = 0
	goto a
aZ:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i6
	i7 = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[54])))
	eb = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[74])))
	rD = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, rC, eb, rD)
	a = m.M
	if bC == i6 {
		goto dx
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = i8 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bC
	c9 = bC
	goto a4
dx:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto a9
	}
	rE = m.G20
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_GivenExceptionMatches(m, i9, rF)
	a = m.M
	if rG != 0 {
		goto dz
	}
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = ja
dA:
	ai = d
	aj = e
	ak = 0
	al = 261
	am = f
	an = jb
	ao = g
	goto c
a9:
	ec = Fn5066(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ec
	if ec != 0 {
		c9 = ec
		goto a4
	}
	jb = 0
	goto dA
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
dt:
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je == 0 {
		goto ba
	}
	rJ = m.G20
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = m.Env.PyErr_GivenExceptionMatches(m, je, rK)
	a = m.M
	if rL != 0 {
		goto dB
	}
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jf
	jg = jf
dC:
	ai = d
	aj = e
	ak = 0
	al = 273
	am = f
	an = jg
	ao = g
	goto c
ba:
	ee = Fn5066(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	if ee != 0 {
		jh = ee
		goto dv
	}
	jg = 0
	goto dC
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ba
dw:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < jj {
		goto bb
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = jk
	if jk != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bb:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	if ji == ch {
		goto dD
	}
	rM = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[186])))
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(rN)+72))
	if jm == 0 {
		goto dE
	}
	rO = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l0, jl)
	a = m.M
	ci = rO
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	jn = 0
	if ci != 0 {
		goto dG
	}
	h = 274
	i = jn
	goto a
ag:
	dl = f6
	dm = d
	dn = e
	bX = 0
	do = f
	dp = g
	goto m
i:
	nS = 0
	oM = bp
	oN = d
	oO = e
	oP = nS
	oQ = f
	oR = bq
	oS = nS
	oT = g
	goto aG
dD:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[90])))
	eg = Fn5057(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eg
	jo = 275
	if eg == 0 {
		h = jo
		i = ch
		goto a
	}
	jp = m.Env.PyObject_IsInstance(m, l0, eg)
	a = m.M
	if jp == -1 {
		h = jo
		i = ch
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jq = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jq {
		goto bc
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jr
	if jr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bc:
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	if jp == js {
		goto dH
	}
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rT = m.G33
	if rS != rT {
		goto dI
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jt {
		f6 = l0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jt + 1
	f6 = l0
	goto ag
dE:
	rP = m.Env.PyObject_GetAttr(m, l0, jl)
	a = m.M
	ci = rP
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bp = ci
	bq = jn
	goto i
dH:
	rU = m.G5
	ej = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ju {
		bE = ej
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = ju + 1
	rV = m.G5
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	bE = rW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bE
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(ek)+84))
	if jv&268435456 != 0 {
		bd = bE
		goto n
	}
	rX = m.G25
	if ek == rX {
		bd = bE
		goto n
	}
	if jv&16777216 != 0 {
		bd = bE
		goto n
	}
	rY = m.G25
	rZ = m.Env.PyType_IsSubtype(m, ek, rY)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if rZ != 0 {
		bd = jw
		goto n
	}
	r0 = m.Env.PyObject_IsInstance(m, l0, jw)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < jx {
		goto bd
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jy
	if jy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bd:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	if r0 != 0 {
		goto be
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[115])))
	en = Fn5057(m, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = en
	jz = 279
	if en == 0 {
		h = jz
		i = em
		goto a
	}
	jA = m.Env.PyObject_IsInstance(m, l0, en)
	a = m.M
	if jA == -1 {
		h = jz
		i = em
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jB {
		goto bf
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jC
	if jC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bf:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	if jA == cj {
		goto dK
	}
	jD = m.G5
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < jE {
		bp = jD
		bq = cj
		goto i
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = jE + 1
	bp = jF
	bq = cj
	goto i
dI:
	ei = m.Env.PyObject_Str(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	if ei != 0 {
		f6 = ei
		goto ag
	}
	h = 276
	i = 0
	goto a
dK:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(r3)+87)))
	if r4&32 == 0 {
		goto dL
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	jK = 0
	if H != 0 {
		goto dM
	}
	h = 282
	i = jK
	goto a
be:
	jI = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jJ {
		bp = l0
		bq = jI
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ + 1
	bp = l0
	bq = jI
	goto i
n:
	jG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jG {
		goto bg
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jH
	if jH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto be
bh:
	P = 0
	n = d
	o = e
	p = c
	q = P
	r = 283
	s = f
	t = jK
	u = P
	v = g
	w = P
	x = P
	y = P
	z = P
	A = P
	B = P
	C = P
	D = P
	E = H
	F = P
	goto b
o:
	X = 0
	n = d
	o = e
	p = c
	q = X
	r = c6
	s = f
	t = c7
	u = X
	v = g
	w = X
	x = X
	y = X
	z = X
	A = X
	B = X
	C = X
	D = c8
	E = H
	F = X
	goto b
bi:
	W = 0
	n = d
	o = e
	p = c
	q = W
	r = 287
	s = f
	t = bF
	u = W
	v = g
	w = W
	x = W
	y = W
	z = W
	A = W
	B = W
	C = W
	D = ax
	E = H
	F = W
	goto b
bj:
	n = d
	o = e
	p = c
	q = nJ
	r = nK
	s = f
	t = nL
	u = nM
	v = g
	w = nN
	x = nO
	y = nP
	z = nQ
	A = nR
	B = cn
	C = T
	D = ab
	E = H
	F = 0
	goto b
bk:
	f5 = 0
	nJ = nF
	nK = nG
	nL = nH
	nM = nI
	nN = f5
	nO = f5
	nP = f5
	nQ = S
	nR = Z
	goto bj
ah:
	nE = 0
	nF = nE
	nG = f3
	nH = f4
	nI = nE
	goto bk
bl:
	f3 = 293
	f4 = nD
	goto ah
bm:
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	nO = nA
	nP = nB
	nQ = nC
	nR = cs
	goto bj
bn:
	bo = 0
	aQ = H
	aR = d
	aS = e
	aT = b
	aU = c
	aV = bo
	aW = f
	aX = kQ
	aY = bo
	aZ = g
	a0 = bo
	a1 = bo
	a2 = bo
	a3 = S
	a4 = Z
	a5 = cl
	a6 = cm
	a7 = ab
	a8 = H
	a9 = bo
	goto y
bo:
	c5 = 0
	aE = d
	aF = e
	aG = c5
	aH = 320
	aI = f
	aJ = k9
	aK = c5
	aL = g
	aM = c5
	aN = c5
	aO = U
	goto f
bp:
	f2 = 0
	aE = d
	aF = e
	aG = nt
	aH = nu
	aI = f
	aJ = f2
	aK = f2
	aL = g
	aM = f2
	aN = cD
	aO = U
	goto f
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nr
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ns
	nt = ns
	nu = nq
	goto bp
dN:
	lA = 0
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lB = m.Env.PySequence_Contains(m, eM, tx)
	a = m.M
	if lB < lA {
		h = k0
		i = lA
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lC {
		goto br
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lD
	if lD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
br:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cG
	if lB != 1 {
		goto dO
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cH
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[147])))
	e6 = Fn5057(m, tz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e6
	e7 = 337
	if e6 == cH {
		h = e7
		i = cH
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = Fn5127(m, e6, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lE
	if lE == 0 {
		h = e7
		i = cH
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lF = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lF {
		goto bs
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lG
	if lG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tB = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	tC = m.G32
	if tB == tC {
		goto dP
	}
	cI = b + 52
	cJ = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tF = Fn5058(m, tE, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tF
	tG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, tG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lL = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lL {
		goto bt
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lM
	if lM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bt:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fg
	lN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if lN == fg {
		h = e7
		i = fg
		goto a
	}
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lO
	bp = lN
	bq = lO
	goto i
dQ:
	bM = 0
	nv = bM
	nw = 316
	nx = eG
	ny = bM
	nz = bM
	nA = bM
	nB = bM
	nC = cw
	goto bm
dL:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[94])))
	kS = Fn5057(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kS
	eI = 0
	kT = 318
	if kS == eI {
		h = kT
		i = eI
		goto a
	}
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[78])))
	kU = Fn5057(m, sY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU == 0 {
		h = kT
		i = eI
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(eJ)+84))
	s0 = m.G44
	if eJ == s0 {
		goto d
	}
	if sZ&33554432 != 0 {
		goto d
	}
	s1 = m.G44
	s2 = m.Env.PyType_IsSubtype(m, eJ, s1)
	a = m.M
	if s2 != 0 {
		goto d
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s3 = m.G45
	if kV == s3 {
		goto d
	}
	s4 = m.G45
	s5 = m.Env.PyType_IsSubtype(m, kV, s4)
	a = m.M
	if s5 != 0 {
		goto d
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s7 = m.Env.PyObject_IsInstance(m, l0, s6)
	a = m.M
	if s7 != 0 {
		goto d
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(s8)+87)))
	if s9&4 != 0 {
		goto d
	}
	ta = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tb = m.Env.PyObject_IsInstance(m, l0, ta)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kW {
		goto bu
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kX
	if kX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kY = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kY {
		goto bv
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kZ
	if kZ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if tb != 0 {
		goto bw
	}
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[147])))
	eM = Fn5057(m, td)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eM
	k0 = 336
	if eM != 0 {
		goto dN
	}
	h = k0
	i = 0
	goto a
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL + 1
dR:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[187])))
	r7 = m.Env.PyObject_VectorcallMethod(m, r6, b+48, int32(-2147483647), ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5040(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	jM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jM == ck {
		goto bh
	}
	jN = m.Env.PySet_New(m, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	if jN == 0 {
		goto bh
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jO = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jO {
		goto bx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jP
	if jP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bx:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bF
	aw = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bF
	r9 = m.G5
	if d != r9 {
		goto dS
	}
	ax = aw
dT:
	sb = m.G5
	if e != sb {
		goto dU
	}
	ab = ax
dV:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	sd = m.G5
	if l0 != sd {
		goto dW
	}
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j1 + 21148
	se = m.G4
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, j1+106228, b+16)
	a = m.M
	c6 = 288
	c7 = eu
	c8 = ab
	goto o
dS:
	eq = m.Env.PySet_New(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eq
	jQ = 285
	if eq == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	jR = m.Env.PyNumber_InPlaceAnd(m, aw, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jR
	if jR == 0 {
		c6 = jQ
		c7 = bF
		c8 = aw
		goto o
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jS = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jS {
		goto by
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = jT
	if jT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sa = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ax = sa
	goto dT
dU:
	es = m.Env.PySet_New(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	if es == 0 {
		goto bi
	}
	jW = m.Env.PyNumber_InPlaceSubtract(m, ax, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jW
	if jW == 0 {
		goto bi
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jX = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jX {
		goto bA
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = jY
	if jY != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	sc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jZ {
		goto bB
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j0
	if j0 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ab = sc
	goto dV
dW:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[181])))
	j2 = Fn5123(m, l0, si, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j2
	j3 = 288
	if j2 == 0 {
		c6 = j3
		c7 = eu
		c8 = ab
		goto o
	}
	j4 = b + 48 | 4
	sj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5040(m, sj)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	j6 = m.G5
	j7 = m.G14
	j8 = m.G26
	j9 = base.B2i32(l6 == j8)
	ka = base.B2i32(l8 == j8)
	kb = j5
	S = be
	Z = be
	cl = be
	cm = be
dX:
	bf = 0
	sk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	sm = Fn5120(m, kb, sk, b+156, b+172, b+168, sl)
	a = m.M
	switch sm + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = be
		r = j3
		s = f
		t = bf
		u = bf
		v = g
		w = bf
		x = bf
		y = bf
		z = S
		A = Z
		B = cl
		C = cm
		D = ab
		E = H
		F = bf
		goto b
	case 1:
		goto dY
	default:
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, cm)
	a = m.M
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kc
	cn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kc
	if ka|(base.B2i32(l8 == j7)|base.B2i32(l8 == j6)) != 0 {
		kf = ka
		goto bC
	}
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if kd <= ke {
		kf = ke
		goto bC
	}
	f3 = 291
	f4 = kd
	goto ah
dY:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kO = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kO {
		goto bD
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = kP
	if kP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bD:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kR {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kR + 1
	goto bn
bC:
	if kf == 0 {
		goto bE
	}
	sn = *(*int32)(unsafe.Add(a, uint32(T)+4))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sn)+87)))
	if so&16 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	kg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kg {
		kh = T
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kg + 1
	sp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kh = sp
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kh
	ki = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	co = 0
	sr = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[189])))
	ss = m.Env.PyObject_VectorcallMethod(m, sr, b+48, int32(-2147483646), co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, st)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	ay = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ay == co {
		nD = co
		goto bl
	}
	su = m.G26
	if ay == su {
		goto bF
	}
	sv = m.G14
	if ay == sv {
		goto bF
	}
	sw = m.G5
	if ay != sw {
		goto d0
	}
bF:
	sx = m.G26
	cp = ay
	kl = base.B2i32(ay != sx)
d1:
	km = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < km {
		goto bG
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kn
	if kn != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bG:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	if kl == ko {
		cx = S
		cy = Z
		goto p
	}
bE:
	sz = m.G5
	if cn != sz {
		goto bH
	}
	if j9|(base.B2i32(l6 == j7)|base.B2i32(l6 == j6)) != 0 {
		kr = j9
		goto bI
	}
	kp = 0
	kq = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	sA = m.G5
	if kp <= kq {
		kr = kq
		goto bI
	}
	bg = 0
	n = d
	o = e
	p = c
	q = bg
	r = 295
	s = f
	t = kp
	u = bg
	v = g
	w = bg
	x = bg
	y = bg
	z = S
	A = Z
	B = sA
	C = T
	D = ab
	E = H
	F = bg
	goto b
p:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kb = sU
	S = cx
	Z = cy
	cl = cn
	cm = T
	goto dX
d0:
	kj = 0
	kk = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if kk < kj {
		nD = kj
		goto bl
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cp = sy
	kl = base.B2i32(kk == 0)
	goto d1
bH:
	ks = 0
	kt = m.Env.PySequence_Contains(m, ab, T)
	a = m.M
	if ks <= kt {
		goto d2
	}
	f3 = 296
	f4 = ks
	goto ah
bI:
	if kr != 0 {
		cx = S
		cy = Z
		goto p
	}
	goto bH
d2:
	if kt != 1 {
		cx = S
		cy = Z
		goto p
	}
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[172])))
	bG = Fn5057(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bG
	if bG == ev {
		goto bJ
	}
	sD = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	sE = m.G32
	if sD != sE {
		cq = -2147483647
		cr = j4
		goto aj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ku {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ku + 1
d3:
	kv = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kv {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kv + 1
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ex
	ez = 2
	eA = b + 48
	kw = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kw {
		cq = ez
		cr = eA
		goto aj
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = kx
	if kx != 0 {
		cq = ez
		cr = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	cq = ez
	cr = eA
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	sF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	sG = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	if ac == 0 {
		goto bJ
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ky {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ky + 1
d5:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sI = m.Env.PyObject_Vectorcall(m, sH, cr, cq, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, sJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kz {
		goto bK
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kA
	if kA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kB = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < kB {
		goto bL
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kC
	if kC != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cs != 0 {
		goto d6
	}
bJ:
	kD = 0
	nF = kD
	nG = 298
	nH = kD
	nI = ev
	goto bk
d6:
	Fn5040(m, Z)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[172])))
	aa = Fn5057(m, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	if aa == ct {
		goto bM
	}
	sM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	sN = m.G32
	if sM == sN {
		goto d7
	}
	az = aa
	cu = -2147483647
	cv = j4
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	sO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sO
	sP = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bH
	if bH == 0 {
		goto bM
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kI {
		kJ = bH
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kI + 1
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kJ = sQ
d8:
	sR = m.Env.PyObject_Vectorcall(m, az, cv, cu, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, sS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kM {
		goto bO
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kN
	if kN != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cw != 0 {
		goto d9
	}
bM:
	bI = 0
	nv = bI
	nw = 307
	nx = bI
	ny = ct
	nz = bI
	nA = bI
	nB = bI
	nC = S
	goto bm
d9:
	Fn5040(m, S)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eG
	sT = m.Env.PyDict_SetItem(m, H, cs, cw)
	a = m.M
	if sT < eG {
		goto dQ
	}
	cx = cw
	cy = cs
	goto p
d7:
	eC = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eC
	bh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kE = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kE {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kE + 1
ea:
	kF = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kF {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = kF + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	eD = 2
	eE = b + 48
	kG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kG {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kH
	if kH != 0 {
		az = bh
		cu = eD
		cv = eE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	az = bh
	cu = eD
	cv = eE
	goto ak
bw:
	k5 = 0
	U = m.Env.PyList_New(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	if U != 0 {
		goto ec
	}
	h = 319
	i = k5
	goto a
d:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < k1 {
		goto bP
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = k2
	if k2 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	k3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < k3 {
		goto bQ
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = k4
	if k4 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bw
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	te = m.G11
	if k6 == te {
		goto ed
	}
	tf = m.G13
	if k6 != tf {
		goto ee
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k7 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k7 + 1
ef:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k8
	eQ = k8
eg:
	th = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cz = th
	cA = 0
eh:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eQ != 0 {
		goto ei
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	tj = m.G11
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ti != tj {
		goto ej
	}
	if lb <= cB {
		goto bR
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(tk+cB<<2)))
	lc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if lc < 1073741824 {
		le = lc
		eT = eR
		goto bS
	}
	cC = eR
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	tl = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tl + 1
	cD = cC
ek:
	Fn5040(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[172])))
	bK = Fn5057(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bK
	if bK != 0 {
		goto el
	}
	nq = 322
	nr = cz
	goto bq
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	eP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eP
	k9 = 0
	if eP == k9 {
		goto bo
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	la = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	if la == 0 {
		goto bo
	}
	eQ = la
	goto eg
al:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lg = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lg {
		goto bU
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lh
	if lh != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bU:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lj {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lj + 1
em:
	eY = 0
	gG = U
	gH = d
	gI = e
	gJ = eY
	gK = f
	gL = li
	gM = eY
	gN = g
	gO = eY
	gP = cA
	gQ = U
	goto O
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto al
ei:
	eU = m.T0[eQ].(func(*base.Module, int32) int32)(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eU
	if eU != 0 {
		cD = eU
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cz
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eV
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == eV {
		goto al
	}
	tm = m.G15
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = Fn5100(m, lf, tn)
	a = m.M
	if to != 0 {
		goto en
	}
	eW = 0
	aE = d
	aF = e
	aG = eW
	aH = 320
	aI = f
	aJ = eV
	aK = eW
	aL = g
	aM = eW
	aN = cA
	aO = U
	goto f
bS:
	*(*int32)(unsafe.Add(a, uint32(eT))) = le + 1
	cC = eT
	goto bT
ej:
	if lb <= cB {
		goto bR
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bJ+cB<<2+16)))
	ld = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ld {
		cC = eS
		goto bT
	}
	le = ld
	eT = eS
	goto bS
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
el:
	tr = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ts = m.G32
	if tr == ts {
		goto eo
	}
	bi = 0
	cE = -2147483647
	cF = b + 48 | 4
am:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bi
	tt = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[185])))
	if aA == 0 {
		lv = bi
		goto ep
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lo {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = lo + 1
eq:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	tv = m.Env.PyObject_Vectorcall(m, tu, cF, cE, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tv
	Fn5040(m, bi)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lp {
		goto bV
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lq
	if lq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bV:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lr {
		goto bW
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ls
	if ls != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
bW:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if lu != 0 {
		goto er
	}
	lv = lt
ep:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lv
	nt = lw
	nu = 322
	goto bp
eo:
	eZ = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = lk + 1
es:
	ll = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ll {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ll + 1
et:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eZ
	e1 = 2
	e2 = b + 48
	lm = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < lm {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = ln
	if ln != 0 {
		bi = bL
		cE = e1
		cF = e2
		goto am
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	bi = bL
	cE = e1
	cF = e2
	goto am
er:
	tw = Fn5134(m, U, lu)
	a = m.M
	if tw == -1 {
		nq = 321
		nr = 0
		goto bq
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lx {
		goto bX
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ly
	if ly != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bX:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lz
	cz = lz
	cA = cD
	goto eh
dO:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lP
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[153])))
	cK = Fn5057(m, tI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cK
	fh = 338
	if cK == lP {
		h = fh
		i = cG
		goto a
	}
	tJ = m.G5
	if cK != tJ {
		goto eu
	}
	lQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lQ + 21148
	tK = m.G4
	tL = *(*int32)(unsafe.Add(a, uint32(tK)))
	tM = m.Env.PyErr_Format(m, tL, lQ+106228, b)
	a = m.M
	h = fh
	i = cG
	goto a
dP:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e9)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lH {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = lH + 1
ev:
	lI = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < lI {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = lI + 1
ew:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fb
	fd = 2
	fe = b + 48
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < lJ {
		cI = fe
		cJ = fd
		goto ai
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = lK
	if lK != 0 {
		cI = fe
		cJ = fd
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
	cI = fe
	cJ = fd
	goto ai
eu:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[181])))
	lR = Fn5123(m, cK, tO, b+156, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lR
	if lR == 0 {
		h = fh
		i = cG
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lS = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lS {
		goto bY
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lT
	if lT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bY:
	lU = b + 52
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cL
	tP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5040(m, tP)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	tR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = cL
	ae = cL
ex:
	N = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	tU = Fn5120(m, tS, tT, b+160, b+168, b+164, tR)
	a = m.M
	switch tU + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = N
		r = 338
		s = f
		t = ad
		u = N
		v = g
		w = ae
		x = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		goto b
	case 1:
		goto ey
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, ae)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	bN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	tV = m.Env.PyObject_IsInstance(m, l0, bN)
	a = m.M
	switch tV + 1 {
	case 0:
		n = d
		o = e
		p = c
		q = I
		r = 339
		s = f
		t = bN
		u = I
		v = g
		w = V
		x = I
		y = I
		z = I
		A = I
		B = I
		C = I
		D = I
		E = I
		F = I
		goto b
	case 1:
		ad = bN
		ae = V
		goto ex
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lV + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	tW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tX = m.G32
	if tW != tX {
		cM = -2147483647
		cN = lU
		goto an
	}
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lW {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lW + 1
eA:
	lX = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < lX {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = lX + 1
eB:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fk
	fm = 2
	fn = b + 48
	lY = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lY {
		cM = fm
		cN = fn
		goto an
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = lZ
	if lZ != 0 {
		cM = fm
		cN = fn
		goto an
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
	cM = fm
	cN = fn
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t0 = Fn5058(m, tZ, cN, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, t1)
	a = m.M
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l9
	fo = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ma = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ma {
		goto bZ
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = mb
	if mb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if mc != 0 {
		goto eC
	}
	fp = 0
	aE = d
	aF = e
	aG = fp
	aH = 340
	aI = f
	aJ = bN
	aK = fp
	aL = g
	aM = V
	aN = l9
	aO = fp
	goto f
ey:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mh = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mh {
		goto b0
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = mi
	if mi != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b0:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	t2 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[118])))
	bO = Fn5057(m, t3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bO
	fs = 341
	if bO == cO {
		ag = fs
		ah = cO
		goto e
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	t5 = m.G32
	if t4 != t5 {
		cP = -2147483647
		cQ = lU
		goto ao
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mj {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = mj + 1
eD:
	mk = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mk {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mk + 1
eE:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fu
	fw = 2
	fx = b + 48
	ml = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ml {
		cP = fw
		cQ = fx
		goto ao
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = mm
	if mm != 0 {
		cP = fw
		cQ = fx
		goto ao
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	cP = fw
	cQ = fx
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t8 = Fn5058(m, t7, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, t9)
	a = m.M
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mn
	fy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mo = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < mo {
		goto b1
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = mp
	if mp != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
b1:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mq
	aB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aB == mq {
		ag = fs
		ah = mn
		goto e
	}
	ua = m.G26
	if aB == ua {
		goto b2
	}
	ub = m.G14
	if aB == ub {
		goto b2
	}
	uc = m.G5
	if aB != uc {
		goto eF
	}
b2:
	ud = m.G26
	cR = aB
	mt = base.B2i32(aB != ud)
eG:
	mu = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cS
	if mt != 0 {
		goto eH
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mw
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[103])))
	mx = Fn5057(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mx
	fz = 342
	if mx == mw {
		ag = fz
		ah = cS
		goto e
	}
	uh = m.G1
	bP = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if bP != 0 {
		goto eI
	}
	my = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = my
	ag = 344
	ah = my
e:
	f1 = 0
	aE = d
	aF = e
	aG = f1
	aH = ag
	aI = f
	aJ = ad
	aK = f1
	aL = g
	aM = ae
	aN = ah
	aO = f1
	goto f
eC:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < me {
		goto b4
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = mf
	if mf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
b4:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mg
	oU = mc
	oV = d
	oW = e
	oX = md
	oY = f
	oZ = bN
	o0 = mg
	o1 = g
	o2 = V
	goto aF
eF:
	mr = 0
	ms = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if ms < mr {
		ag = fs
		ah = mr
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cR = ue
	mt = base.B2i32(ms == 0)
	goto eG
b5:
	m5 = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2
	vp = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	m6 = vp + 80
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	m8 = m7<<25>>31 + int32(uint32(m7)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = m8
	bn = Fn5137(m, b+48, m6, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	if bn != 0 {
		goto eJ
	}
	ag = 343
	ah = cS
	goto e
eH:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5049(m, bQ, b+140, b+136, b+132)
	a = m.M
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	ul = m.G9
	um = Fn5058(m, ul, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = um
	un = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	mz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mz == cT {
		goto eK
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bR
	uo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn5040(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	up = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn5040(m, up)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	uq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5040(m, uq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	fJ = bR
	cZ = mz
eL:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fK
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[172])))
	bT = Fn5057(m, vg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	if bT == fK {
		goto b6
	}
	vh = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	vi = m.G32
	if vh != vi {
		c0 = -2147483647
		c1 = b + 48 | 4
		goto ap
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < mU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = mU + 1
eM:
	mV = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < mV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = mV + 1
eN:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fM
	fO = 2
	fP = b + 48
	mW = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < mW {
		c0 = fO
		c1 = fP
		goto ap
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = mX
	if mX != 0 {
		c0 = fO
		c1 = fP
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
	c0 = fO
	c1 = fP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cZ
	vj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vj
	vk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af == 0 {
		goto b6
	}
	mY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mY {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = mY + 1
eO:
	vl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fQ = m.Env.PyObject_Vectorcall(m, vl, c1, c0, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fQ
	vm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, vm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mZ {
		goto b7
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = m0
	if m0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m1 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < m1 {
		goto b8
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = m2
	if m2 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
b8:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m3
	if fQ != 0 {
		goto eP
	}
b6:
	aE = d
	aF = e
	aG = fJ
	aH = 356
	aI = f
	aJ = ad
	aK = cZ
	aL = g
	aM = ae
	aN = fK
	aO = 0
	goto f
eI:
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[59])))
	uj = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	uk = m.G33
	if uj == uk {
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
		c2 = bP
		goto b5
	}
	fA = Fn5135(m, bP, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fA
	if fA != 0 {
		c2 = fA
		goto b5
	}
	ag = 344
	ah = cS
	goto e
eK:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, ur)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	us = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5040(m, us)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ut = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5040(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bj
	uu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, uv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bj
	uw = m.G20
	ux = *(*int32)(unsafe.Add(a, uint32(uw)))
	mA = Fn5050(m, bQ, ux)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mA
	if mA != 0 {
		goto eQ
	}
	mQ = 0
	mR = 347
eR:
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5055(m, bQ, u3, u4, u5)
	a = m.M
	gX = d
	gY = e
	gZ = mQ
	g0 = mR
	g1 = f
	g2 = ad
	g3 = bj
	g4 = g
	g5 = ae
	goto az
eS:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cY
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5040(m, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5040(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5040(m, u8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	mS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mS {
		goto b9
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mT
	if mT != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5040(m, u9)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fI
	va = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5040(m, va)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fI
	vb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn5040(m, vb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fI
	vc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ve = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn5055(m, bQ, vc, vd, ve)
	a = m.M
	fJ = aC
	cZ = mD
	goto eL
eQ:
	mB = m.G1
	Fn5051(m, mB+43367, 347, mB+1482)
	a = m.M
	Fn5052(m, bQ, b+148, b+164, b+144)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mC {
		O = fB
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mC + 1
	uy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	O = uy
eT:
	aC = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	if aC != 0 {
		goto eU
	}
	fG = 349
	fH = O
ca:
	cX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	uU = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, uU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	uV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5040(m, uV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	Fn5040(m, K)
	a = m.M
	uW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, uW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = K
	Fn5136(m, cX, b+92, b+96, b+100)
	a = m.M
	Fn5052(m, cX, b+120, b+124, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	Fn5040(m, fH)
	a = m.M
	uX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn5055(m, cX, uX, uY, uZ)
	a = m.M
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5101(m, cX, u0, u1, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	mQ = aC
	mR = fG
	goto eR
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uz = Fn5134(m, aC, O)
	a = m.M
	if uz == -1 {
		fG = 350
		fH = O
		goto ca
	}
	cU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5049(m, cU, b+128, b+124, b+120)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[193])))
	uC = Fn5058(m, uB, b+52, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if mD != 0 {
		goto eS
	}
	fD = 0
	Fn5040(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5040(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fD
	uF = m.G20
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	mE = Fn5050(m, cU, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mE
	if mE != 0 {
		goto eV
	}
	mO = 352
	mP = O
eW:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	uS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5055(m, cU, uR, uS, uT)
	a = m.M
	fG = mO
	fH = mP
	goto ca
eV:
	mF = m.G1
	Fn5051(m, mF+43367, 352, mF+1482)
	a = m.M
	Fn5052(m, cU, b+172, b+168, b+116)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	mG = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < mG {
		bk = fE
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = mG + 1
	uH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bk = uH
eX:
	mH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mH {
		goto cb
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mI
	if mI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cb:
	uI = Fn5134(m, aC, bk)
	a = m.M
	if uI != -1 {
		goto eY
	}
	bl = 354
q:
	fF = 0
	cW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fF
	Fn5040(m, fF)
	a = m.M
	Fn5136(m, cW, b+100, b+96, b+92)
	a = m.M
	Fn5052(m, cW, b+112, b+108, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bl
	mM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mM {
		goto cc
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mN
	if mN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cc:
	uL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+96))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5055(m, cW, uL, uM, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5101(m, cW, uO, uP, uQ)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bm
	mO = bl
	mP = fF
	goto eW
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mJ
	cV = 355
	uJ = m.G34
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	bS = Fn5058(m, uK, b+52, -2147483647)
	a = m.M
	if bS == mJ {
		bl = cV
		goto q
	}
	Fn5133(m, bS, bk)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mK {
		bl = cV
		goto q
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mL
	if mL != 0 {
		bl = cV
		goto q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	bl = cV
	goto q
eP:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = m4
	gG = fQ
	gH = d
	gI = e
	gJ = fJ
	gK = f
	gL = ad
	gM = cZ
	gN = g
	gO = ae
	gP = m4
	gQ = m3
	goto O
eJ:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	m9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < m9 {
		goto cd
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = na
	if na != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vq = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	vr = m.G32
	if vq != vr {
		c3 = -2147483647
		c4 = b + 44
		goto aq
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nb {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = nb + 1
eZ:
	nc = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nc {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = nc + 1
e0:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fV
	fX = 2
	fY = b + 40
	nd = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nd {
		c3 = fX
		c4 = fY
		goto aq
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ne
	if ne != 0 {
		c3 = fX
		c4 = fY
		goto aq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	c3 = fX
	c4 = fY
aq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vs
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn
	vt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vu = Fn5058(m, vt, c4, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn5040(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nf {
		goto ce
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ng
	if ng != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ce:
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nh
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ni = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < ni {
		goto cf
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nj
	if nj != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cf:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if nl == nk {
		ag = fz
		ah = nh
		goto e
	}
	nm = 0
	Fn5133(m, nl, nm)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	nn = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < nn {
		goto cg
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = no
	if no != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cg:
	np = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = np
	gX = d
	gY = e
	gZ = nm
	g0 = fz
	g1 = f
	g2 = ad
	g3 = np
	g4 = g
	g5 = ae
	goto az
dk:
	vz = m.Env.PyObject_GetAttr(m, c9, nT)
	a = m.M
	f7 = vz
	goto dl
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < nY {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = nY + 1
e1:
	nZ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < nZ {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = nZ + 1
e2:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gb
	gd = 2
	ge = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < n0 {
		da = ge
		db = gd
		goto ac
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = n1
	if n1 != 0 {
		da = ge
		db = gd
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	da = ge
	db = gd
	goto ac
dn:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto ch
	}
	vH = m.G20
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_GivenExceptionMatches(m, oa, vI)
	a = m.M
	if vJ != 0 {
		goto e3
	}
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ob
	gr = 262
	gs = ob
	gt = br
	goto Z
ch:
	gi = Fn5066(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if gi != 0 {
		dd = gi
		goto dp
	}
	gr = 262
	gs = 0
	gt = br
	goto Z
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ch
dq:
	gj = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	oc = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < oc {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = oc + 1
e4:
	od = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < od {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = od + 1
e5:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gk
	gm = 2
	gn = b + 48
	oe = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oe {
		de = gn
		df = gm
		goto ae
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = of
	if of != 0 {
		de = gn
		df = gm
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	de = gn
	df = gm
	goto ae
cZ:
	gu = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ou {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ou + 1
e6:
	ov = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < ov {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = ov + 1
e7:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gv
	gx = 2
	gy = b + 48
	ow = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < ow {
		di = gy
		dj = gx
		goto X
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = ox
	if ox != 0 {
		di = gy
		dj = gx
		goto X
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
	di = gy
	dj = gx
	goto X
}
func Fn6755(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6728(m, l0)
	return a
}
