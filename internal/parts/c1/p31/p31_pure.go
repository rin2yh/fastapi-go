//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p30"
	"unsafe"
)

func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1073(m *base.Module, l0 int32, l1 int32) int32 {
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
	p6 = Fn772(m, gJ, gK, gL)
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
	Fn780(m, px+74812, bF, px+2244)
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
	ao = Fn769(m, qg)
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
	ec = Fn783(m, eb)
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
	qC = m.Env.PyErr_Format(m, qB, qz+71878, b+16)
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
	Fn746(m, cW)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = hc + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
		qr = m.G16
		qs = *(*int32)(unsafe.Add(a, uint32(qr)))
		qt = m.Env.PyErr_Format(m, qs, hc+29047, b)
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
	qw = Fn772(m, bH, hi, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn746(m, qx)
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
	Fn815(m, ho, ei, ei)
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
	qM = m.Env.Py_EnterRecursiveCall(m, qL+14230)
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
	m.Env.PyErr_SetString(m, qQ, qO+53211)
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
	q4 = m.Env.PyErr_Format(m, q3, q1+71878, b+48)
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
	qW = Fn804(m, hM, qV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR + 29282
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, hR+55781, b+32)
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
	as = Fn769(m, rI)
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
	rl = Fn1074(m, c, f)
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
		rs = Fn1075(m, c, f)
		a = m.M
		h = rs
		goto a
	}
	rt = m.G38
	if id != rt {
		goto i
	}
	ru = Fn1076(m, c, f)
	a = m.M
	h = ru
	goto a
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rw = m.G38
	if ie == rw {
		rx = Fn1077(m, c, f)
		a = m.M
		h = rx
		goto a
	}
	ry = m.G42
	if ie != ry {
		goto i
	}
	rz = Fn1078(m, c, f)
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
	Fn746(m, c4)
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
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = is + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = rS
		rT = m.G16
		rU = *(*int32)(unsafe.Add(a, uint32(rT)))
		rV = m.Env.PyErr_Format(m, rU, is+29047, b+240)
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
	rY = Fn772(m, bM, iy, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn746(m, rZ)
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
	Fn815(m, iE, ey, ey)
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
	m.Env.PyErr_SetString(m, r5, r3+107094)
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
	iT = Fn783(m, eB)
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
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jK + 29282
	sX = m.G34
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = m.Env.PyErr_Format(m, sY, jK+55781, b+192)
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
	m.Env.PyErr_SetString(m, sr, sp+72594)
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
	jq = Fn1079(m, eJ, sE)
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
	eH = Fn783(m, eG)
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
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = jv + 8167
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = sI
		sJ = m.G16
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
		sL = m.Env.PyErr_Format(m, sK, jv+29047, b+224)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jA + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sQ
	sR = m.G16
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = m.Env.PyErr_Format(m, sS, jA+29047, b+208)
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
	sW = Fn804(m, jE, sV)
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
	j8 = Fn783(m, eS)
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
	tm = Fn772(m, ki, kh, kj)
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
	tn = Fn1026(m, dg, ko)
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
	e1 = Fn783(m, e0)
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
	tM = Fn772(m, aF, di, dj)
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
	Fn746(m, bq)
	a = m.M
	Fn746(m, eZ)
	a = m.M
	Fn746(m, bp)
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
	vG = Fn1035(m)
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
	vK = m.Env.PyErr_Format(m, vJ, vH+55781, b+176)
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
	dH = tZ + 29282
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
	tV = m.Env.PyErr_Format(m, tU, tS+107006, b+144)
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
	k9 = 29282
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k8 + k9
	tW = m.G34
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, k8+55781, b+160)
	a = m.M
	cs = e9
	goto s
e3:
	k9 = 107542
	goto e4
eX:
	t1 = m.G1
	aH = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH == 0 {
		dG = 1
		dH = t1 + 107542
		cr = 0
		goto A
	}
	t2 = m.G1
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b4 == 0 {
		dG = 2
		dH = t2 + 29282
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	t3 = m.G1
	b5 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b5 == 0 {
		dG = 3
		dH = t3 + 29282
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b5
	t4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	t5 = Fn1038(m, t4, 4)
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
	Fn746(m, aI)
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
	bv = Fn948(m, i, b9, b9)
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
	W = Fn769(m, uu)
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
	ux = Fn772(m, cb, lX, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ux
	Fn746(m, fq)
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
	Fn746(m, bu)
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
	uP = Fn1026(m, e, bx)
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
	ng = Fn948(m, p, ck, ck)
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
	bA = Fn769(m, vl)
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
	Z = Fn769(m, uR)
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
	uW = Fn772(m, cf, mA, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uW
	Fn746(m, fA)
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
	Fn746(m, b8)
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
	aa = Fn769(m, u0)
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
	fn = Fn783(m, fm)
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
	uJ = Fn1035(m)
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
	mn = 29282
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mm + mn
	uK = m.G34
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, mm+55781, b+112)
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
	uE = m.Env.PyErr_Format(m, uD, uB+107006, b+80)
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
	ma = 29282
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l9 + ma
	uF = m.G34
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, l9+55781, b+96)
	a = m.M
	r = fs
	s = X
	goto b
fJ:
	ma = 107542
	goto fK
fD:
	mo = 0
	uN = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	uO = Fn1038(m, uN, 2)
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
	mn = 107542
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
	u7 = Fn772(m, ch, mW, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	Fn746(m, fD)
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
	Fn746(m, bt)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	mZ = 1120
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[31])))
	av = Fn769(m, u9)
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
	u1 = Fn1035(m)
	a = m.M
	if u1 != 0 {
		D = mO
		E = by
		goto d
	}
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mQ + 29282
	u2 = m.G34
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, mQ+55781, b+128)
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
	vc = Fn772(m, cj, m6, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vc
	Fn746(m, fI)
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
	vd = Fn1026(m, e, ci)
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
	aw = Fn769(m, vs)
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
	vB = Fn772(m, aL, dD, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn746(m, vC)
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
	vD = Fn1026(m, aK, nA)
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
	Fn780(m, f7+74812, 1106, f7+2244)
	a = m.M
	Fn941(m, dh, b+268, b+260, b+264)
	a = m.M
	ov = 0
	vW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[33])))
	G = Fn769(m, vW)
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
	Fn746(m, cu)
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = oC + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = v6
		v7 = m.G16
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
		v9 = m.Env.PyErr_Format(m, v8, oC+29047, b+64)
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
	cw = Fn772(m, cv, oI, oH)
	a = m.M
	Fn746(m, gc)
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
	Fn815(m, cw, oO, oO)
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
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ez, kb, b, eA, cA, eB, do, eC, dp, eD, dq, eE, dr, kc, kd, ds int32
	var eF, dt, eG, du, eH, cB, ke, kf, kg, dv, kh, ki, eI, eJ, dw, dx int32
	var kj, dy, dz, aQ, aR, kk, kl, km, kn, eK, d, eL, ak, D, ko, kp int32
	var eM, kq, kr, eN, e, eO, eP, eQ, ks, kt, ku, dA, b8, dB, f, eR int32
	var kv, eS, kw, eT, kx, ky, E, eU, kz, kA, eV, eW, eX, eY, eZ, cC int32
	var kB, e0, kC, dC, cD, cE, cF, e1, cG, g, b9, af, al, kD, kE, e2 int32
	var kF, dD, e3, dE, e4, e5, dF, dG, e6, e7, kG, kH, kI, e8, e9, kJ int32
	var fa, kK, fb, kL, kM, F, kN, kO, kP, fc, fd, fe, kQ, dH, cH, ff int32
	var cI, fg, fh, I, p, cJ, fi, fj, fk, kR, dI, kS, ca, fl, fm, kT int32
	var kU, kV, fn, i, kW, fo, kX, fp, kY, kZ, A, am, cb, q, ax, k0 int32
	var fq, k1, fr, k2, k3, G, dJ, aS, fs, k4, k5, ft, fu, fv, cK, cc int32
	var k6, fw, cL, k7, dK, cM, cN, cO, fx, cP, cd, x, J, ay, k8, k9 int32
	var fy, la, dL, fz, dM, fA, dN, fB, dO, fC, fD, lb, lc, ld, fE, fF int32
	var fG, fH, le, lf, fI, az, fJ, dP, dQ, fK, fL, fM, fN, fO, fP, aT int32
	var ce, fQ, an, fR, fS, fT, fU, fV, fW, fX, fY, aU, fZ, cQ, f0, lg int32
	var lh, f1, f2, h, f3, f4, f5, f6, li, dR, lj, cf, f7, f8, lk, ll int32
	var lm, f9, y, ln, ga, lo, gb, lp, lq, j, cR, dS, cS, lr, ls, lt int32
	var lu, gc, gd, dT, ge, aA, gf, lv, dU, gg, lw, lx, H, ly, gh, lz int32
	var gi, lA, lB, k, dV, lC, lD, lE, lF, gj, gk, gl, gm, aB, gn, lG int32
	var dW, gp, lH, lI, K, lJ, gq, lK, gr, lL, lM, l, gs, lN, lO, lP int32
	var lQ, gt, gu, gv, aC, gw, lR, dX, gx, lS, lT, ao, lU, lV, dY, dZ int32
	var gy, gz, gA, gB, cg, aV, gC, gD, gE, aD, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, gP, lW, d0, lX, d1, gQ, gR, cT, ch, ci, lY, lZ int32
	var l4, d2, gS, l5, gT, gU, v, gV, B, gW, l6, l7, gX, gY, gZ, g0 int32
	var g1, cU, d3, l8, g2, d4, d5, C, cV, aE, L, l9, ma, g3, mb, d6 int32
	var g4, d7, g5, d8, g6, d9, g7, g8, mc, md, me, g9, ha, hb, hc, cW int32
	var hd, he, ea, cj, hf, w, hg, hh, aW, ck, mf, mg, mh, hi, mi, eb int32
	var mj, cl, hj, hk, mk, ml, mm, hl, hm, ag, aX, hn, mn, mo, mp, ec int32
	var ed, ho, hp, hq, hr, hs, aY, cm, ht, mq, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, aw, mr, ee, ms, ef, hD, hE, cX, hF, ap, aq, ar, as int32
	var hG, cY, hH, at, r, s, c, t, n, mt, mu, mv, mw, mx, my, u int32
	var hI, hJ, au, eg, hK, hL, mz, mA, z, hM, hN, hO, mB, mC, hP, hQ int32
	var ah, mD, eh, mE, ei, hR, hS, cZ, hT, hU, hV, ej, hW, hX, hY, hZ int32
	var mF, mG, aZ, c0, c1, c2, c3, c4, c5, c6, h0, h1, h2, mH, mI, mJ int32
	var h3, h4, mK, mL, h5, h6, h7, mM, mN, h8, mO, mP, mQ, a0, mR, mS int32
	var a1, h9, ia, ib, ic, id, mT, mU, mV, ie, ig, ih, ii, ij, ik, il int32
	var im, in, c7, ek, el, em, en, eo, ep, eq, er, es, et, eu, io, ip int32
	var iq, ai, cn, co, cp, cq, cr, cs, ct, cu, ir, N, O, P, Q, R int32
	var S, T, U, V, W, is, ev, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var cv, iS, o, iT, iU, iV, iW, c8, X, Y, Z, aa, ab, ac, ad, ae int32
	var iX, iY, iZ, c9, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, aj, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, jj, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, jk, jl, aF, aG, da, aH int32
	var aI, aJ, db, dc, dd, de, df, dg, aK, aL, aM, aN, aO, aP, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, bP, bQ, bR, bS, bT, bU, bV, ew, ex, ey, jI, jJ int32
	var jK, jL, jM, bW, bX, bY, bZ, b0, b1, b2, jN, b3, av, b4, cw, b5 int32
	var b6, b7, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, dh, jY, jZ, di int32
	var j0, j1, dj, j2, j3, cx, dk, mW, mX, mY, dl, j4, j5, dm, j6, j7 int32
	var dn, j8, j9, ka, cy, cz int32
	var mZ, m0 int64
	_, _ = kg, mY
	ez = 0
	kb = m.G0
	b = kb - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = m.G1
	mZ = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(eA)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = m0
	if l3 == ez {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cA < 0 {
		goto m
	}
	if cA == 0 {
		goto ak
	}
	eB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bk
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cB + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB + 29282
	ke = m.G16
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, cB+106922, b)
	a = m.M
n:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto x
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < j6 {
		goto x
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = j7
	if j7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
x:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dn == 0 {
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < j8 {
		goto y
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j9
	if j9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	ka = m.G1
	Fn2266(m, ka+64813, 335, ka+777)
	a = m.M
	cy = 0
	cz = b
o:
	m.G0 = cz + 96
	return cy
m:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dl == 0 {
		goto n
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < j4 {
		goto n
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = j5
	if j5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto n
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dk + 65172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk + 29282
	mW = m.G16
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, dk+106922, b+32)
	a = m.M
	goto m
bn:
	cx = aR + 2
	goto f
bo:
	cx = aR + 3
	goto f
bp:
	cx = l2 + dx
	goto f
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eL + 1
bq:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(ko)+87)))
	if kp&16 == 0 {
		goto br
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	eN = 0
	e = m.Env.PyObject_VectorcallMethod(m, kr, b+80, int32(-2147483646), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	if e != 0 {
		goto bt
	}
	ew = d
	ex = eN
	ey = 340
ao:
	jI = ew
	jJ = ex
	jK = ey
	jL = 0
bu:
	jM = 0
	bW = b
	bX = jM
	bY = jI
	bZ = jJ
	b0 = jK
	b1 = jL
	b2 = jM
g:
	jN = m.G1
	Fn2266(m, jN+64813, b0, jN+777)
	a = m.M
	b3 = 0
	av = bW
	b4 = bX
	cw = bY
	b5 = bZ
	b6 = b1
	b7 = b2
ap:
	if b5 == 0 {
		goto z
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jO {
		goto z
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jP
	if jP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if b6 == 0 {
		goto A
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jQ {
		goto A
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jR
	if jR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
A:
	if b4 == 0 {
		goto B
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jS {
		goto B
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jT
	if jT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
B:
	if b7 == 0 {
		goto C
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jU {
		goto C
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jV
	if jV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	jW = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jW {
		goto aq
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jX
	if jX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if dh == 0 {
		goto D
	}
	jY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jY {
		goto D
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jZ
	if jZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
D:
	di = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if di == 0 {
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < j0 {
		goto E
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = j1
	if j1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
E:
	dj = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if dj == 0 {
		cy = b3
		cz = av
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < j2 {
		cy = b3
		cz = av
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = j3
	if j3 != 0 {
		cy = b3
		cz = av
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	cy = b3
	cz = av
	goto o
ar:
	eI = 3
	eJ = l2 & eI
	if eJ == eI {
		dz = l2
		goto bv
	}
	dw = b + 64 + l2<<2
	dx = 0
bw:
	kj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if kj == 0 {
		goto bp
	}
	dy = dx + 1
	if eJ^dy != 3 {
		dw = dw + 4
		dx = dy
		goto bw
	}
	dz = l2 + dy
bv:
	if uint32(l2) < 3 {
		goto p
	}
	aQ = b + 64 + dz<<2
	aR = dz
bx:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if kk == 0 {
		cx = aR
		goto f
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if kl != 0 {
		goto by
	}
	cx = aR + 1
	goto f
bk:
	dv = 0
	kh = m.G1
	ki = Fn2356(m, l3, eB, b+80, dv, b+64, l2, cA, kh+65172, dv)
	a = m.M
	if ki < dv {
		goto m
	}
	goto ar
ak:
	if l2 != 3 {
		goto bm
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < eF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = eF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < eG {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = eG + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eH {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eH + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = du
	goto p
al:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < eE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = eE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = 0
	kc = m.G1
	kd = Fn2356(m, l3, eB, b+80, dr, b+64, l2, cA, kc+65172, dr)
	a = m.M
	if kd < dr {
		goto m
	}
	if 2 < uint32(l2) {
		goto p
	}
	goto ar
am:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < eD {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = eD + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	goto al
bl:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < eC {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = eC + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	goto am
by:
	km = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if km == 0 {
		goto bn
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if kn == 0 {
		goto bo
	}
	eK = aR + 4
	if eK != 3 {
		aQ = aQ + 16
		aR = eK
		goto bx
	}
	goto p
c:
	bW = bP
	bX = bU
	bY = bQ
	bZ = bR
	b0 = bS
	b1 = bT
	b2 = bV
	goto g
q:
	if aK == 0 {
		goto F
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jm {
		goto F
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jn
	if jn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	jo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jo {
		goto G
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	if jp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aP == 0 {
		goto H
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jq {
		goto H
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jr
	if jr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < js {
		goto I
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jt
	if jt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aN == 0 {
		goto J
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ju {
		goto J
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jv
	if jv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jw {
		goto K
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jx
	if jx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jy {
		goto L
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz
	if jz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aF == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
M:
	if aH == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aL == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
O:
	if aG == 0 {
		goto P
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jG {
		goto P
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jH
	if jH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	bP = da
	bQ = db
	bR = dc
	bS = dd
	bT = de
	bU = df
	bV = dg
	goto c
r:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jk {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jl
	if jl != 0 {
		aF = bw
		aG = bx
		da = by
		aH = bz
		aI = bA
		aJ = bB
		db = bC
		dc = bD
		dd = bE
		de = bF
		df = bG
		dg = bH
		aK = bJ
		aL = bK
		aM = bL
		aN = bM
		aO = bN
		aP = bO
		goto q
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	aF = bw
	aG = bx
	da = by
	aH = bz
	aI = bA
	aJ = bB
	db = bC
	dc = bD
	dd = bE
	de = bF
	df = bG
	dg = bH
	aK = bJ
	aL = bK
	aM = bL
	aN = bM
	aO = bN
	aP = bO
	goto q
d:
	jj = 0
	bw = bl
	bx = bm
	by = b
	bz = bn
	bA = bo
	bB = bp
	bC = d
	bD = e
	bE = bq
	bF = f
	bG = p
	bH = jj
	bI = g
	bJ = jj
	bK = br
	bL = bs
	bM = bt
	bN = bu
	bO = bv
	goto r
as:
	aj = 0
	bl = aj
	bm = aj
	bn = aj
	bo = aj
	bp = aj
	bq = 343
	br = aj
	bs = aj
	bt = aj
	bu = aj
	bv = aj
	goto d
h:
	if be == 0 {
		aF = a2
		aG = a3
		da = a4
		aH = a5
		aI = a6
		aJ = a7
		db = a8
		dc = a9
		dd = ba
		de = bb
		df = bc
		dg = bd
		aK = bf
		aL = bg
		aM = bh
		aN = bi
		aO = bj
		aP = bk
		goto q
	}
	bw = a2
	bx = a3
	by = a4
	bz = a5
	bA = a6
	bB = a7
	bC = a8
	bD = a9
	bE = ba
	bF = bb
	bG = bc
	bH = bd
	bI = be
	bJ = bf
	bK = bg
	bL = bh
	bM = bi
	bN = bj
	bO = bk
	goto r
at:
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
	a2 = i1
	a3 = i2
	a4 = b
	a5 = i3
	a6 = i4
	a7 = i5
	a8 = i7
	a9 = i8
	ba = i9
	bb = ja
	bc = jb
	bd = jc
	be = jd
	bf = i6
	bg = je
	bh = jf
	bi = jg
	bj = jh
	bk = ji
	goto h
a:
	iX = *(*int32)(unsafe.Add(a, uint32(X)))
	if iX <= 1073741823 {
		goto bF
	}
	iY = 0
	a2 = Y
	a3 = Z
	a4 = b
	a5 = aa
	a6 = i
	a7 = ab
	a8 = d
	a9 = e
	ba = ac
	bb = f
	bc = p
	bd = iY
	be = g
	bf = iY
	bg = ad
	bh = x
	bi = ae
	bj = q
	bk = A
	goto h
au:
	c8 = 0
	X = h
	Y = c8
	Z = iU
	aa = c8
	ab = c8
	ac = iV
	ad = c8
	ae = iW
	goto a
av:
	iT = 0
	iU = iT
	iV = 344
	iW = iT
	goto au
bG:
	iS = is + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	o = 0
	if iS != 0 {
		a2 = o
		a3 = o
		a4 = b
		a5 = o
		a6 = O
		a7 = o
		a8 = Q
		a9 = R
		ba = S
		bb = T
		bc = U
		bd = V
		be = W
		bf = P
		bg = o
		bh = o
		bi = o
		bj = o
		bk = o
		goto h
	}
	i0 = N
	i1 = o
	i2 = o
	i3 = o
	i4 = O
	i5 = o
	i6 = P
	i7 = Q
	i8 = R
	i9 = S
	ja = T
	jb = U
	jc = V
	jd = W
	je = o
	jf = o
	jg = o
	jh = o
	ji = o
	goto at
aw:
	cv = 0
	a2 = cv
	a3 = cv
	a4 = b
	a5 = cv
	a6 = iF
	a7 = cv
	a8 = iG
	a9 = iH
	ba = iI
	bb = iJ
	bc = iK
	bd = iL
	be = iM
	bf = iN
	bg = cv
	bh = iO
	bi = iP
	bj = iQ
	bk = iR
	goto h
ax:
	iF = it
	iG = iu
	iH = iv
	iI = iw
	iJ = ix
	iK = iy
	iL = iz
	iM = iA
	iN = iB
	iO = 0
	iP = iC
	iQ = iD
	iR = iE
	goto aw
b:
	is = *(*int32)(unsafe.Add(a, uint32(N)))
	if is <= 1073741823 {
		goto bG
	}
	ev = 0
	it = O
	iu = Q
	iv = R
	iw = S
	ix = T
	iy = U
	iz = V
	iA = W
	iB = P
	iC = ev
	iD = ev
	iE = ev
	goto ax
i:
	ir = 0
	N = cn
	O = ir
	P = ir
	Q = co
	R = cp
	S = cq
	T = cr
	U = cs
	V = ct
	W = cu
	goto b
ay:
	ai = 0
	bw = ai
	bx = ai
	by = b
	bz = ai
	bA = ai
	bB = io
	bC = r
	bD = s
	bE = ip
	bF = c
	bG = t
	bH = n
	bI = iq
	bJ = ai
	bK = ai
	bL = ai
	bM = ai
	bN = ai
	bO = ai
	goto r
Q:
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	N = ek
	O = em
	P = en
	Q = eo
	R = ep
	S = eq
	T = er
	U = es
	V = et
	W = eu
	goto b
bH:
	ik = *(*int32)(unsafe.Add(a, uint32(z)))
	if ik <= 1073741823 {
		goto bI
	}
	il = 0
	N = u
	O = il
	P = il
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
bJ:
	h0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < h0 {
		goto az
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = h1
	if h1 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
az:
	h2 = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[38])))
	mJ = m.Env.PyObject_SetItem(m, ak, mI, aZ)
	a = m.M
	if h2 <= mJ {
		goto bK
	}
	io = h2
	ip = 359
	iq = aZ
	goto ay
s:
	cn = c0
	co = c1
	cp = c2
	cq = c3
	cr = c4
	cs = c5
	ct = c6
	cu = 0
	goto i
aA:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[39])))
	mv = m.Env.PyObject_SetItem(m, ak, mu, c)
	a = m.M
	if 0 <= mv {
		goto bL
	}
	bP = b
	bQ = r
	bR = s
	bS = 357
	bT = c
	bU = t
	bV = n
	goto c
br:
	ci = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[40])))
	l4 = m.Env.PyObject_HasAttrWithError(m, d, lZ)
	a = m.M
	switch l4 + 1 {
	case 0:
		bW = b
		bX = ci
		bY = d
		bZ = ci
		b0 = 351
		b1 = ci
		b2 = ci
		goto g
	case 1:
		goto bM
	default:
		v = d
	}
bN:
	gV = 0
	B = m.Env.PyList_New(m, gV)
	a = m.M
	if B != 0 {
		goto bO
	}
	ew = v
	ex = gV
	ey = 353
	goto ao
bt:
	eQ = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[41])))
	ku = m.Env.PyObject_SetItem(m, ak, kt, e)
	a = m.M
	if !(eQ <= ku) {
		dA = 0
		c0 = e
		c1 = d
		c2 = eQ
		c3 = 340
		c4 = dA
		c5 = dA
		c6 = dA
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b8 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8 + 1
	if b8 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dB = 0
	f = m.Env.PyList_New(m, dB)
	a = m.M
	if f == 0 {
		eR = 0
		bW = b
		bX = dB
		bY = d
		bZ = e
		b0 = 341
		b1 = eR
		b2 = eR
		goto g
	}
	kv = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[42])))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kw)+72))
	if eT == 0 {
		goto bP
	}
	kx = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	E = kx
bQ:
	if E != 0 {
		goto bR
	}
	bW = b
	bX = dB
	bY = d
	bZ = e
	b0 = 342
	b1 = f
	b2 = 0
	goto g
bP:
	ky = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	E = ky
	goto bQ
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kz = m.G11
	if eU == kz {
		goto bS
	}
	kA = m.G13
	if eU != kA {
		goto bT
	}
bS:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if eV <= 1073741823 {
		goto bU
	}
	cG = 0
	g = E
	b9 = 0
S:
	af = 0
	al = cG
T:
	if b9 != 0 {
		goto bV
	}
	kD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kE = m.G11
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kD != kE {
		goto bW
	}
	if e2 <= al {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(kF+al<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if e3 < 1073741824 {
		e5 = e3
		dF = dD
		goto aB
	}
	dG = dD
aC:
	p = dG
	cJ = al + 1
bX:
	if af == 0 {
		goto U
	}
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto U
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fj
	if fj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	fk = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[43])))
	dI = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[44])))
	kS = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, kR, dI, kS)
	a = m.M
	if ca == 0 {
		goto bY
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		i = ca
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
	i = ca
aD:
	kW = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[45])))
	kX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fp == 0 {
		goto bZ
	}
	kY = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, p, fo)
	a = m.M
	A = kY
b0:
	if A != 0 {
		goto b1
	}
	am = 0
	bl = am
	bm = am
	bn = am
	bo = i
	bp = am
	bq = 343
	br = am
	bs = am
	bt = am
	bu = am
	bv = am
	goto d
aE:
	if 1073741823 < dC {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	e1 = dC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e1
	if e1 != 0 {
		cG = cD
		g = cE
		b9 = cF
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	cG = cD
	g = cE
	b9 = cF
	goto S
bT:
	eY = 342
	eZ = 0
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC != 0 {
		goto b2
	}
	c0 = E
	c1 = d
	c2 = e
	c3 = eY
	c4 = f
	c5 = eZ
	c6 = 0
	goto s
bU:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	eX = 0
	dC = eW
	cD = eX
	cE = E
	cF = eX
	goto aE
b2:
	kB = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if e0 == 0 {
		cn = E
		co = d
		cp = e
		cq = eY
		cr = f
		cs = eZ
		ct = 0
		cu = cC
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	dC = kC
	cD = -1
	cE = cC
	cF = e0
	goto aE
aF:
	I = 0
	bw = I
	bx = I
	by = b
	bz = I
	bA = I
	bB = I
	bC = d
	bD = e
	bE = fg
	bF = f
	bG = af
	bH = I
	bI = fh
	bJ = I
	bK = I
	bL = I
	bM = I
	bN = I
	bO = I
	goto r
t:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[46])))
	kK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto b3
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, e, fa)
	a = m.M
	F = kL
b4:
	if F != 0 {
		goto b5
	}
	bW = b
	bX = af
	bY = d
	bZ = e
	b0 = 348
	b1 = f
	b2 = 0
	goto g
bV:
	e6 = m.T0[b9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if e6 != 0 {
		p = e6
		cJ = al
		goto bX
	}
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto t
	}
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn2288(m, e7, kH)
	a = m.M
	if kI != 0 {
		goto b6
	}
	fg = 342
	fh = g
	goto aF
aB:
	*(*int32)(unsafe.Add(a, uint32(dF))) = e5 + 1
	dG = dF
	goto aC
bW:
	if e2 <= al {
		goto t
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g+16+al<<2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e4 {
		dG = dE
		goto aC
	}
	e5 = e4
	dF = dE
	goto aB
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
b3:
	kM = m.Env.PyObject_GetAttr(m, e, fa)
	a = m.M
	F = kM
	goto b4
b5:
	kN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kO = m.G11
	if kN != kO {
		goto aH
	}
	kP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, F)
	a = m.M
	if kP == 0 {
		goto aH
	}
	fc = *(*int32)(unsafe.Add(a, uint32(F)))
	if fc <= 1073741823 {
		goto b7
	}
	cI = F
V:
	r = d
	s = e
	c = f
	t = af
	n = cI
	goto aA
aI:
	if 1073741823 < dH {
		cI = cH
		goto V
	}
	ff = dH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		cI = cH
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cI = cH
	goto V
aH:
	fe = m.Env.PySequence_List(m, F)
	a = m.M
	if fe != 0 {
		goto b8
	}
	fg = 348
	fh = F
	goto aF
b7:
	fd = fc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = fd
	dH = fd
	cH = F
	goto aI
b8:
	kQ = *(*int32)(unsafe.Add(a, uint32(F)))
	dH = kQ
	cH = fe
	goto aI
bY:
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto b9
	}
	kT = m.G20
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, fm, kU)
	a = m.M
	if kV == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	fn = Fn2273(m, dI)
	a = m.M
	if fn == 0 {
		goto as
	}
	i = fn
	goto aD
bZ:
	kZ = m.Env.PyObject_GetAttr(m, p, fo)
	a = m.M
	A = kZ
	goto b0
b1:
	cb = 0
	q = m.Env.PyList_New(m, cb)
	a = m.M
	if q == 0 {
		ax = 0
		bl = ax
		bm = ax
		bn = ax
		bo = i
		bp = cb
		bq = 344
		br = ax
		bs = ax
		bt = ax
		bu = ax
		bv = A
		goto d
	}
	k0 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[47])))
	k1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fr == 0 {
		goto ca
	}
	k2 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, p, fq)
	a = m.M
	G = k2
cb:
	dJ = 347
	if G != 0 {
		goto cc
	}
	aS = 0
	bl = aS
	bm = aS
	bn = aS
	bo = i
	bp = cb
	bq = dJ
	br = aS
	bs = aS
	bt = aS
	bu = q
	bv = A
	goto d
ca:
	k3 = m.Env.PyObject_GetAttr(m, p, fq)
	a = m.M
	G = k3
	goto cb
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k4 = m.G11
	if fs == k4 {
		goto cd
	}
	k5 = m.G13
	if fs != k5 {
		goto ce
	}
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(G)))
	if ft <= 1073741823 {
		goto cf
	}
	cP = 0
	cd = 0
	x = G
W:
	J = 0
	ay = cP
cg:
	if cd != 0 {
		goto ch
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	k9 = m.G11
	fy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if k8 != k9 {
		goto ci
	}
	if fy <= ay {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(la+ay<<2)))
	fz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if fz < 1073741824 {
		dN = dL
		fB = fz
		goto aJ
	}
	dO = dL
aK:
	h = dO
	f3 = ay + 1
cj:
	if J == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f5
	if f5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
X:
	f6 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[43])))
	dR = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[48])))
	lj = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, li, dR, lj)
	a = m.M
	if cf == 0 {
		goto ck
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f7 {
		y = cf
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = f7 + 1
	y = cf
aL:
	ln = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[45])))
	lo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if gb == 0 {
		goto cl
	}
	lp = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, h, ga)
	a = m.M
	j = lp
cm:
	cR = 344
	dS = 0
	if j != 0 {
		goto cn
	}
	cS = 0
	X = h
	Y = cS
	Z = cS
	aa = cS
	ab = y
	ac = cR
	ad = cS
	ae = dS
	goto a
aM:
	if 1073741823 < dK {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	fx = dK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fx
	if fx != 0 {
		cP = cM
		cd = cN
		x = cO
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	cP = cM
	cd = cN
	x = cO
	goto W
ce:
	cK = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if cK != 0 {
		goto co
	}
	cc = 0
	bl = cc
	bm = cc
	bn = cc
	bo = i
	bp = cb
	bq = dJ
	br = cc
	bs = cc
	bt = G
	bu = q
	bv = A
	goto d
cf:
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = fu
	fv = 0
	dK = fu
	cM = fv
	cN = fv
	cO = G
	goto aM
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if fw == 0 {
		cL = 0
		bl = cL
		bm = cL
		bn = cL
		bo = i
		bp = cb
		bq = dJ
		br = cL
		bs = cK
		bt = G
		bu = q
		bv = A
		goto d
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(G)))
	dK = k7
	cM = -1
	cN = fw
	cO = cK
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	fQ = 0
	an = Fn2257(m, ce, fP, fO, fQ)
	a = m.M
	if aT == fQ {
		goto Y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fR {
		goto Y
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fS
	if fS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Y:
	fT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fT {
		goto aO
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fU
	if fU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto aP
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	fX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fX {
		goto aQ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fY
	if fY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	if an != 0 {
		goto cp
	}
	aU = 0
	it = aU
	iu = d
	iv = e
	iw = 343
	ix = f
	iy = p
	iz = aU
	iA = g
	iB = aU
	iC = aU
	iD = aU
	iE = aU
	goto ax
cq:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < fK {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = fK + 1
cr:
	fL = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fL {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fL + 1
cs:
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fO = 3
	fP = b + 80
	aT = dQ
	ce = dP
	goto aN
ct:
	fI = 347
	az = 0
	if J != 0 {
		X = J
		Y = az
		Z = az
		aa = az
		ab = az
		ac = fI
		ad = az
		ae = az
		goto a
	}
	fJ = 0
	iF = i
	iG = d
	iH = e
	iI = fI
	iJ = f
	iK = p
	iL = fJ
	iM = g
	iN = fJ
	iO = x
	iP = az
	iQ = q
	iR = A
	goto aw
u:
	fE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fE {
		goto aS
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fF
	if fF != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	if J == 0 {
		goto Z
	}
	fG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fG {
		goto Z
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fH
	if fH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	le = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lf = m.G32
	if le == lf {
		goto cq
	}
	fO = -2147483646
	fP = b + 84
	aT = 0
	ce = i
	goto aN
ch:
	fC = m.T0[cd].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if fC != 0 {
		h = fC
		f3 = ay
		goto cj
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto u
	}
	lb = m.G15
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn2288(m, fD, lc)
	a = m.M
	if ld == 0 {
		goto ct
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(dN))) = fB + 1
	dO = dN
	goto aK
ci:
	if fy <= ay {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(x+16+ay<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < fA {
		dO = dM
		goto aK
	}
	dN = dM
	fB = fA
	goto aJ
cp:
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fZ <= cQ {
		goto aT
	}
	if cQ <= fZ>>1 {
		goto aT
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f0 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cQ + 1
	lg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(lg+cQ<<2))) = an
cv:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		af = p
		al = cJ
		goto T
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		af = p
		al = cJ
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	af = p
	al = cJ
	goto T
aT:
	lh = m.Env.PyList_Append(m, f, an)
	a = m.M
	if lh != -1 {
		goto cv
	}
	cn = an
	co = d
	cp = e
	cq = 343
	cr = f
	cs = p
	ct = 0
	cu = g
	goto i
ck:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cw
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, f8, ll)
	a = m.M
	if lm == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	f9 = Fn2273(m, dR)
	a = m.M
	if f9 == 0 {
		goto av
	}
	y = f9
	goto aL
cl:
	lq = m.Env.PyObject_GetAttr(m, h, ga)
	a = m.M
	j = lq
	goto cm
cn:
	lr = m.G26
	if j == lr {
		goto aU
	}
	ls = m.G14
	if j == ls {
		goto aU
	}
	lt = m.G5
	if j != lt {
		goto cx
	}
aU:
	lu = m.G26
	ge = base.B2i32(j == lu)
cy:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if ge != 0 {
		goto cz
	}
	if 1073741823 < aA {
		goto aV
	}
	gf = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	lv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[49])))
	gg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gg {
		H = dU
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gg + 1
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[49])))
	H = lx
j:
	ly = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[50])))
	lz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gi == 0 {
		goto cA
	}
	lA = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, h, gh)
	a = m.M
	k = lA
cB:
	if k != 0 {
		goto cC
	}
	dV = 0
	X = h
	Y = H
	Z = dV
	aa = dV
	ab = y
	ac = 345
	ad = dV
	ae = dS
	goto a
cx:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gc <= gd {
		ge = gd
		goto cy
	}
	dT = 0
	X = h
	Y = dT
	Z = gc
	aa = j
	ab = y
	ac = cR
	ad = dT
	ae = dT
	goto a
cz:
	if 1073741823 < aA {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
	if aA == 1073741823 {
		H = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		H = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = j
	goto j
cA:
	lB = m.Env.PyObject_GetAttr(m, h, gh)
	a = m.M
	k = lB
	goto cB
cC:
	lC = m.G26
	if k == lC {
		goto aW
	}
	lD = m.G14
	if k == lD {
		goto aW
	}
	lE = m.G5
	if k != lE {
		goto cD
	}
aW:
	lF = m.G26
	gm = base.B2i32(k == lF)
cE:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if gm != 0 {
		goto cF
	}
	if 1073741823 < aB {
		goto aX
	}
	gn = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gn
	if gn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	lG = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[49])))
	gp = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gp {
		K = dW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gp + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[49])))
	K = lI
k:
	lJ = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[51])))
	lK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gr == 0 {
		goto cG
	}
	lL = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, gq)
	a = m.M
	l = lL
cH:
	if l != 0 {
		goto cI
	}
	gs = 0
	X = h
	Y = H
	Z = gs
	aa = K
	ab = y
	ac = 346
	ad = gs
	ae = dS
	goto a
cD:
	gj = 0
	gk = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gj <= gk {
		gm = gk
		goto cE
	}
	gl = 0
	X = h
	Y = H
	Z = gj
	aa = gl
	ab = y
	ac = 345
	ad = k
	ae = gl
	goto a
cF:
	if 1073741823 < aB {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	if aB == 1073741823 {
		K = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		K = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	K = k
	goto k
cG:
	lM = m.Env.PyObject_GetAttr(m, h, gq)
	a = m.M
	l = lM
	goto cH
cI:
	lN = m.G26
	if l == lN {
		goto aY
	}
	lO = m.G14
	if l == lO {
		goto aY
	}
	lP = m.G5
	if l != lP {
		goto cJ
	}
aY:
	lQ = m.G26
	gv = base.B2i32(l == lQ)
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if gv != 0 {
		goto cL
	}
	if 1073741823 < aC {
		goto aZ
	}
	gw = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	lR = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[49])))
	gx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gx {
		ao = dX
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gx + 1
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[49])))
	ao = lT
l:
	lU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lV = m.G32
	if lU == lV {
		goto cM
	}
	cg = y
	aV = 0
	gC = b + 80 | 4
	gD = -2147483645
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	gE = 0
	aD = Fn2257(m, cg, gC, gD, gE)
	a = m.M
	if aV == gE {
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gF {
		goto aa
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gG
	if gG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	gH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	gJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gJ {
		goto a1
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gK
	if gK != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a2:
	gN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a3:
	gP = 0
	if aD != 0 {
		goto cO
	}
	iU = gP
	iV = cR
	iW = 0
	goto au
cJ:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cK
	}
	X = h
	Y = H
	Z = l
	aa = K
	ab = y
	ac = 346
	ad = 0
	ae = gt
	goto a
cL:
	if 1073741823 < aC {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	if aC == 1073741823 {
		ao = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		ao = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ao = l
	goto l
cM:
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gy + 1
cP:
	gz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gz {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gz + 1
cQ:
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	cg = dY
	aV = dZ
	gC = b + 80
	gD = 4
	goto cN
cO:
	lW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lW <= d0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d0 + 1
	lX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(lX+d0<<2))) = aD
	cT = 0
ab:
	ch = 0
	if cT == ch {
		J = h
		ay = f3
		goto cg
	}
	X = h
	Y = ch
	Z = gP
	aa = ch
	ab = ch
	ac = cR
	ad = ch
	ae = aD
	goto a
cR:
	d1 = m.Env.PyList_Append(m, q, aD)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gQ {
		cT = d1
		goto ab
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gR
	if gR != 0 {
		cT = d1
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cT = d1
	goto ab
bM:
	d2 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d2 == 0 {
		ew = d
		ex = ci
		ey = 352
		goto ao
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gS + 1
cS:
	l5 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	gT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	v = d2
	goto bN
bO:
	gW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l6 = m.G11
	if gW == l6 {
		goto cT
	}
	l7 = m.G13
	if gW != l7 {
		goto cU
	}
cT:
	gX = 0
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		d5 = gX
		C = v
		cV = gX
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gY + 1
	gZ = 0
	d5 = gZ
	C = v
	cV = gZ
a6:
	aE = d5
	L = 0
cV:
	if cV != 0 {
		goto cW
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ma = m.G11
	g3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if l9 != ma {
		goto cX
	}
	if g3 <= aE {
		goto v
	}
	mb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(mb+aE<<2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if g4 < 1073741824 {
		d8 = d6
		g6 = g4
		goto a7
	}
	d9 = d6
a8:
	hf = aE + 1
	w = d9
cY:
	if L == 0 {
		goto ac
	}
	hg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hg {
		goto ac
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hh
	if hh != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	aW = 353
	ck = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[42])))
	mh = m.Env.PyObject_HasAttrWithError(m, w, mg)
	a = m.M
	switch mh + 1 {
	case 0:
		ap = w
		aq = ck
		ar = ck
		as = aW
		goto e
	case 1:
		goto cZ
	default:
	}
	hm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hm {
		aw = w
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hm + 1
	aw = w
a9:
	mr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mr <= ee {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ee + 1
	ms = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ms+ee<<2))) = aw
	cX = 0
ad:
	hF = 0
	if cX == hF {
		aE = hf
		L = w
		goto cV
	}
	ap = w
	aq = aw
	ar = hF
	as = aW
e:
	hG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hG <= 1073741823 {
		goto c1
	}
	cY = 0
	N = B
	O = aq
	P = ar
	Q = v
	R = cY
	S = as
	T = cY
	U = cY
	V = cY
	W = C
	goto b
cU:
	g0 = 355
	g1 = 0
	cU = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if cU == 0 {
		d3 = 0
		c0 = B
		c1 = v
		c2 = g1
		c3 = g0
		c4 = d3
		c5 = d3
		c6 = d3
		goto s
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(l8)+112))
	if g2 != 0 {
		d5 = -1
		C = cU
		cV = g2
		goto a6
	}
	d4 = 0
	cn = B
	co = v
	cp = g1
	cq = g0
	cr = d4
	cs = d4
	ct = d4
	cu = cU
	goto i
c2:
	he = 355
	ea = 0
	if L != 0 {
		ap = L
		aq = ea
		ar = ea
		as = he
		goto e
	}
	cj = 0
	N = B
	O = cj
	P = ea
	Q = v
	R = cj
	S = he
	T = cj
	U = cj
	V = cj
	W = C
	goto b
v:
	g9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g9 {
		goto ba
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ha
	if ha != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	if L == 0 {
		goto ae
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hb {
		goto ae
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hc
	if hc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	cW = 0
	hd = m.Env.PyList_New(m, cW)
	a = m.M
	if hd == cW {
		goto c3
	}
	r = v
	s = cW
	c = B
	t = 0
	n = hd
	goto aA
cW:
	g7 = m.T0[cV].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if g7 != 0 {
		hf = aE
		w = g7
		goto cY
	}
	g8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g8 == 0 {
		goto v
	}
	mc = m.G15
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = Fn2288(m, g8, md)
	a = m.M
	if me == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
a7:
	*(*int32)(unsafe.Add(a, uint32(d8))) = g6 + 1
	d9 = d8
	goto a8
cX:
	if g3 <= aE {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C+16+aE<<2)))
	g5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g5 {
		d9 = d7
		goto a8
	}
	d8 = d7
	g6 = g5
	goto a7
c3:
	jI = v
	jJ = cW
	jK = 356
	jL = B
	goto bu
af:
	aX = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aX == 0 {
		ap = w
		aq = ck
		ar = ag
		as = aW
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hn + 1
c4:
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(mn))) = w
	mo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mp = m.G32
	if mo == mp {
		goto c5
	}
	hs = -2147483646
	aY = 0
	cm = ag
	ht = b + 84
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	hu = 0
	hv = Fn2257(m, cm, ht, hs, hu)
	a = m.M
	if aY == hu {
		goto ag
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hw {
		goto ag
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx
	if hx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ag:
	hy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hy {
		goto bb
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hz
	if hz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bb:
	hA = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hA {
		goto bc
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hB
	if hB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	if hv != 0 {
		aw = hv
		goto a9
	}
	hC = 0
	ap = w
	aq = hC
	ar = hC
	as = aW
	goto e
cZ:
	hi = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[43])))
	eb = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[44])))
	mj = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, mi, eb, mj)
	a = m.M
	if cl == 0 {
		goto c7
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hj {
		ag = cl
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hj + 1
	ag = cl
	goto af
c7:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto bd
	}
	mk = m.G20
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, hk, ml)
	a = m.M
	if mm != 0 {
		goto c8
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
bd:
	hl = Fn2273(m, eb)
	a = m.M
	if hl != 0 {
		ag = hl
		goto af
	}
	ap = w
	aq = ck
	ar = 0
	as = aW
	goto e
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
c5:
	ec = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ho {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ho + 1
c9:
	hp = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hp {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hp + 1
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto be
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	hs = 3
	aY = ed
	cm = ec
	ht = b + 80
	goto c6
c0:
	ef = m.Env.PyList_Append(m, B, aw)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		cX = ef
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		cX = ef
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cX = ef
	goto ad
c1:
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hH
	at = 0
	if hH == at {
		ek = B
		el = ap
		em = aq
		en = ar
		eo = v
		ep = at
		eq = as
		er = at
		es = at
		et = at
		eu = C
		goto Q
	}
	N = B
	O = aq
	P = ar
	Q = v
	R = at
	S = as
	T = at
	U = at
	V = at
	W = C
	goto b
bL:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[52])))
	my = m.Env.PyObject_SetItem(m, ak, mx, n)
	a = m.M
	if !(0 <= my) {
		bP = b
		bQ = r
		bR = s
		bS = 358
		bT = c
		bU = t
		bV = n
		goto c
	}
	u = m.Env.PyList_New(m, int32(0))
	a = m.M
	if u == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 359
		bT = c
		bU = t
		bV = n
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hI + 1
db:
	hJ = 0
	au = hJ
	eg = hJ
	hK = -1
dc:
	hL = hK + 1
	mz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if mz <= hL {
		goto dd
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(mA+eg)))
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hM + 1
de:
	if au == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hN {
		goto ah
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hO
	if hO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ah:
	mB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mC = m.G33
	if mB != mC {
		goto df
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		ah = z
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hP + 1
	ah = z
bf:
	mD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if mD <= eh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eh + 1
	mE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(mE+eh<<2))) = ah
	cZ = 0
ai:
	if cZ == 0 {
		au = z
		eg = eg + 4
		hK = hL
		goto dc
	}
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if hT <= 1073741823 {
		goto dh
	}
	N = u
	O = ah
	P = 0
	Q = r
	R = s
	S = 359
	T = c
	U = t
	V = n
	W = c
	goto b
dd:
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bg
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	if au == 0 {
		goto aj
	}
	hY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hY {
		goto aj
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hZ
	if hZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[53])))
	aZ = m.Env.PyUnicode_Join(m, mG, u)
	a = m.M
	if aZ != 0 {
		goto bJ
	}
	c0 = u
	c1 = r
	c2 = s
	c3 = 359
	c4 = c
	c5 = t
	c6 = n
	goto s
df:
	hQ = m.Env.PyObject_Str(m, z)
	a = m.M
	if hQ == 0 {
		goto bH
	}
	ah = hQ
	goto bf
dg:
	ei = m.Env.PyList_Append(m, u, ah)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hR {
		cZ = ei
		goto ai
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hS
	if hS != 0 {
		cZ = ei
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	cZ = ei
	goto ai
dh:
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	hV = 359
	ej = 0
	if hU == ej {
		ek = u
		el = z
		em = ah
		en = ej
		eo = r
		ep = s
		eq = hV
		er = c
		es = t
		et = n
		eu = c
		goto Q
	}
	N = u
	O = ah
	P = ej
	Q = r
	R = s
	S = hV
	T = c
	U = t
	V = n
	W = c
	goto b
bK:
	h3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h3 {
		goto bh
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h4
	if h4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[41])))
	h5 = m.Env.PySequence_Contains(m, ak, mL)
	a = m.M
	if !(0 <= h5) {
		bP = b
		bQ = r
		bR = s
		bS = 360
		bT = c
		bU = t
		bV = n
		goto c
	}
	if h5 != 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h6 + 1
di:
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mM = m.G9
	mN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[38])))
	if h7 == mM {
		goto dj
	}
	mO = m.G10
	if h7 != mO {
		goto dk
	}
dj:
	mP = Fn2392(m, ak, h8)
	a = m.M
	a0 = mP
dl:
	if a0 != 0 {
		goto dm
	}
	cn = D
	co = r
	cp = s
	cq = 361
	cr = c
	cs = t
	ct = n
	cu = 0
	goto i
w:
	ih = m.G5
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	if ii <= 1073741823 {
		goto dn
	}
	b3 = ih
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
dk:
	mQ = m.Env.PyObject_GetItem(m, ak, h8)
	a = m.M
	a0 = mQ
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a1 = m.Env.PyObject_VectorcallMethod(m, mS, b+80, int32(-2147483646), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto bi
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bi:
	ib = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ib {
		goto bj
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ic
	if ic != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bj:
	if a1 == 0 {
		bP = b
		bQ = r
		bR = s
		bS = 361
		bT = c
		bU = t
		bV = n
		goto c
	}
	id = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[41])))
	mV = m.Env.PyObject_SetItem(m, ak, mU, a1)
	a = m.M
	if !(id <= mV) {
		io = id
		ip = 361
		iq = a1
		goto ay
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ie {
		goto w
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ig
	if ig != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto w
dn:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(ij))) = ii + 1
	b3 = ij
	av = b
	b4 = t
	cw = r
	b5 = s
	b6 = c
	b7 = n
	goto ap
bI:
	im = ik + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = im
	in = 359
	c7 = 0
	if im != 0 {
		N = u
		O = c7
		P = c7
		Q = r
		R = s
		S = in
		T = c
		U = t
		V = n
		W = c
		goto b
	}
	ek = u
	el = z
	em = c7
	en = c7
	eo = r
	ep = s
	eq = in
	er = c
	es = t
	et = n
	eu = c
	goto Q
bF:
	iZ = iX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iZ
	c9 = 0
	if iZ != 0 {
		a2 = Y
		a3 = Z
		a4 = b
		a5 = aa
		a6 = i
		a7 = ab
		a8 = d
		a9 = e
		ba = ac
		bb = f
		bc = p
		bd = c9
		be = g
		bf = c9
		bg = ad
		bh = x
		bi = ae
		bj = q
		bk = A
		goto h
	}
	i0 = X
	i1 = Y
	i2 = Z
	i3 = aa
	i4 = i
	i5 = ab
	i6 = c9
	i7 = d
	i8 = e
	i9 = ac
	ja = f
	jb = p
	jc = c9
	jd = g
	je = ad
	jf = x
	jg = ae
	jh = q
	ji = A
	goto at
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, vL, b, ir, vM, gr, vN, dF, is, it, vO, vP, vQ, iu, aR, iv int32
	var vR, gs, vS, dG, iw, ix, vT, vU, vV, iy, cI, vW, vX, gt, gu, iz int32
	var iA, iB, iC, dH, iD, iE, cJ, iF, c, iG, iH, iI, iJ, iK, iL, gv int32
	var iM, vY, vZ, gw, gx, iN, iO, iP, iQ, cK, bC, iR, iS, v0, bD, iT int32
	var w, iU, iV, iW, iX, iY, iZ, i0, i1, i2, r, i3, v1, gy, v2, dI int32
	var i4, i5, v3, v4, v5, i6, J, i7, v6, gz, v7, dJ, i8, i9, v8, v9 int32
	var wa, ja, aS, jb, wb, gA, wc, dK, jc, jd, wd, we, wf, je, cL, wg int32
	var wh, gB, gC, jf, jg, jh, ji, jj, dL, cM, jk, jl, d, jm, jn, jo int32
	var jp, jq, jr, js, wi, wj, bo, e, jt, ju, wk, jv, wl, jw, wm, wn int32
	var f, wo, jx, wp, jy, wq, wr, g, jz, ws, jA, wt, jB, wu, wv, h int32
	var ww, jC, wx, jD, wy, wz, Q, ej, wA, wB, wC, jE, jF, jG, jH, wD int32
	var gD, ek, jI, i, wE, jJ, wF, jK, wG, wH, bE, jL, wI, jM, jN, wJ int32
	var jO, wK, jP, wL, wM, R, el, gE, jQ, jR, wN, wO, wP, jS, jT, jU int32
	var jV, wQ, gF, em, jW, j, wR, jX, wS, jY, wT, wU, bF, jZ, wV, j0 int32
	var j1, wW, j2, wX, j3, wY, wZ, k, A, w0, j4, w1, j5, w2, w3, l int32
	var w4, j6, w5, j7, w6, w7, p, w8, j8, w9, j9, xa, xb, P, bG, xc int32
	var xd, xe, xf, xg, xh, xi, xj, en, ka, kb, kc, kd, gG, xk, eo, ke int32
	var kf, kg, kh, n, xl, ki, xm, kj, xn, xo, aT, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, kk, kl, xE, km, xF, kn int32
	var xG, xH, K, gH, xI, xJ, xK, xL, ko, kp, kq, kr, bH, ks, xM, kt int32
	var xN, ku, xO, xP, bd, dM, gI, s, xQ, kv, xR, kw, xS, xT, v, xU int32
	var kx, xV, ky, xW, xX, x, xY, kz, xZ, kA, x0, x1, y, x2, kB, x3 int32
	var kC, x4, x5, z, x6, kD, x7, kE, x8, x9, B, ya, kF, yb, kG, yc int32
	var yd, C, ye, kH, yf, kI, yg, yh, F, yi, kJ, yj, kK, yk, yl, I int32
	var ym, kL, yn, kM, yo, yp, L, kN, yq, yr, ys, yt, kO, kP, S, kQ int32
	var bI, kR, yu, kS, yv, kT, yw, yx, be, dN, gJ, D, kU, yy, gK, yz int32
	var dO, kV, kW, yA, yB, yC, kX, V, yD, kY, yE, kZ, yF, yG, bp, aU int32
	var yH, k0, yI, k1, yJ, yK, bf, k2, bq, yL, k3, yM, k4, yN, yO, bJ int32
	var br, k5, k6, yP, k7, yQ, k8, yR, yS, cN, bK, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, yT, yU, gL, gM, li, lj, lk, ll, cO, lm, ln, dP int32
	var lo, T, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, bL, yV, lz, yW int32
	var lA, yX, yY, E, aH, yZ, lB, y0, lC, y1, y2, G, aV, y3, lD, y4 int32
	var lE, y5, y6, U, cP, bg, y7, y8, y9, lF, lG, lH, bs, za, gN, ep int32
	var lI, H, zb, lJ, zc, lK, zd, ze, N, zf, zg, zh, zi, lL, lM, bt int32
	var lN, bM, lO, gO, bu, dQ, gP, aI, lP, zj, bN, lQ, lR, zk, lS, zl int32
	var lT, zm, zn, O, dR, zo, zp, aJ, zq, lU, zr, lV, zs, zt, bv, cQ int32
	var zu, lW, zv, lX, zw, zx, bh, gQ, zy, lY, zz, lZ, zA, zB, bO, eq int32
	var l4, l5, zC, l6, zD, l7, zE, zF, cR, l8, l9, ma, mb, mc, md, zG int32
	var zH, gR, gS, me, mf, mg, mh, gT, mi, dS, mj, aK, mk, ml, mm, mn int32
	var mo, mp, mq, mr, cS, zI, zJ, aL, zK, ms, zL, mt, zM, zN, bw, mu int32
	var zO, mv, zP, mw, zQ, zR, bi, mx, zS, my, zT, mz, zU, zV, bP, er int32
	var mA, mB, zW, mC, zX, mD, zY, zZ, cT, mE, mF, mG, z0, z1, gU, gV int32
	var mH, mI, mJ, mK, gW, mL, dT, mM, bj, mN, mO, mP, mQ, mR, mS, mT int32
	var mU, cU, z2, mV, z3, mW, z4, z5, aW, gX, z6, z7, aX, z8, mX, z9 int32
	var mY, Aa, Ab, bQ, es, Ac, mZ, Ad, m0, Ae, Af, cV, gY, Ag, Ah, gZ int32
	var g0, m1, m2, m3, m4, g1, m5, m6, dU, cW, m7, m8, m9, na, nb, nc int32
	var Ai, Aj, g2, g3, nd, ne, nf, ng, et, nh, ni, cX, Ak, bR, nj, eu int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol int32
	var t, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, Al, Am, bx, An, oU, Ao, oV, Ap, Aq, bk, ev, oW, oX int32
	var Ar, As, g4, g5, oY, oZ, o0, o1, o2, o3, dV, g6, aY, o4, o5, o6 int32
	var o7, At, Au, aM, Av, Aw, bl, o8, g7, o9, Ax, Ay, dW, Az, AA, g8 int32
	var g9, pa, pb, pc, pd, dX, pe, ha, pf, cY, pg, ph, pi, pj, pk, pl int32
	var AB, pm, AC, pn, AD, AE, cZ, AF, AG, hb, hc, po, pp, pq, pr, dY int32
	var hd, ps, pt, bS, pu, pv, pw, px, py, pz, he, AH, pA, AI, pB, AJ int32
	var AK, pC, pD, pE, pF, pG, AL, AM, by, AN, pH, AO, pI, AP, AQ, bm int32
	var ew, pJ, pK, AR, AS, hf, hg, pL, pM, pN, pO, hh, pP, dZ, pQ, ex int32
	var pR, pS, pT, pU, pV, ey, ez, eA, eB, pW, pX, pY, pZ, p0, d0, u int32
	var AT, AU, bz, AV, p1, AW, p2, AX, AY, bn, p3, p4, AZ, A0, hi, hj int32
	var p5, p6, p7, p8, hk, d1, p9, qa, eC, qb, qc, qd, qe, A1, A2, A3 int32
	var A4, A5, A6, c0, hl, A7, A8, A9, Ba, o, Bb, Bc, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, eD, qf int32
	var qg, qh, qi, qj, qk, ql, qm, hU, qn, hV, qo, qp, qq, qr, qs, qt int32
	var qu, qv, qw, qx, qy, qz, qA, qB, qC, bT, hW, hX, bA, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, hY, qD, hZ, qE, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, h0, qR, qS, qT, qU, qV int32
	var qW, h1, h2, h3, h4, h5, h6, h7, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, re, rf int32
	var rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, rN, rO, rP, rQ, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy int32
	var sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO int32
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4 int32
	var s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk int32
	var tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA int32
	var tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, us, ut, uu, bc, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, uv, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, uw, ux, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, q, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, uy int32
	var uz, b9, ca, d2, cb, d3, cc, d4, cd, d5, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, d6, d7, d8, d9, ea, cu int32
	var cv, cw, cx, cy, cz, cA, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ int32
	var uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ int32
	var u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, vu, vv, eb, ec, ed, ee, ef, eg, eh int32
	var ei, gi, gj, gk, gl, gm, gn, gp, gq, vw, vx, cB, cC, cD, cE, cF int32
	var cG, cH, vy, vz, vA, vB, vC, vD, ip, aN, aO, aP, aQ, vE, iq, dC int32
	var dD, dE, vF, vG, vH, vI, vJ, vK int32
	_ = xD
	bB = 0
	vL = m.G0
	b = vL - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	ir = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[54])))
	gr = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[55])))
	vN = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dF = m.Env.X_PyDict_GetItem_KnownHash(m, vM, gr, vN)
	a = m.M
	if dF == bB {
		goto cn
	}
	is = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < is {
		aR = dF
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = is + 1
	aR = dF
ai:
	iv = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[54])))
	gs = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[56])))
	vS = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, vR, gs, vS)
	a = m.M
	if dG == 0 {
		goto co
	}
	iw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iw {
		cI = dG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iw + 1
	cI = dG
aj:
	vW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	vX = m.G32
	if vW == vX {
		goto cp
	}
	dH = aR
	iD = b + 20
	iE = -2147483646
	cJ = 0
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	iF = 0
	c = Fn6235(m, dH, iD, iE, iF)
	a = m.M
	if cJ == iF {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
m:
	iI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iI {
		goto ak
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iJ
	if iJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ak:
	iK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iK {
		goto al
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iL
	if iL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
al:
	if c != 0 {
		goto cr
	}
	gv = 0
	aN = gv
	aO = gv
	aP = gv
	aQ = 1601
a:
	vE = m.G1
	Fn6255(m, vE+62247, aQ, vE+2714)
	a = m.M
	iq = 0
	dC = aN
	dD = aO
	dE = aP
am:
	if dC == 0 {
		goto n
	}
	vF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < vF {
		goto n
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = vG
	if vG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
n:
	if dD == 0 {
		goto o
	}
	vH = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vH {
		goto o
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vI
	if vI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
o:
	if dE == 0 {
		goto p
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < vJ {
		goto p
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = vK
	if vK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
p:
	m.G0 = b + 176
	return iq
an:
	ip = 0
	aN = ip
	aO = ip
	aP = ip
	aQ = 1601
	goto a
cn:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it == 0 {
		goto cs
	}
	vO = m.G20
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, it, vP)
	a = m.M
	if vQ == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	iu = Fn6258(m, gr)
	a = m.M
	if iu == 0 {
		goto an
	}
	aR = iu
	goto ai
i:
	if cH == 0 {
		goto q
	}
	vy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < vy {
		goto q
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = vz
	if vz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
q:
	if cG == 0 {
		goto r
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < vA {
		goto r
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = vB
	if vB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
r:
	if cF == 0 {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	vC = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < vC {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = vD
	if vD != 0 {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	aN = cB
	aO = cC
	aP = cD
	aQ = cE
	goto a
ao:
	vw = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < vw {
		cB = gi
		cC = gj
		cD = gk
		cE = gl
		cF = gm
		cG = gn
		cH = gp
		goto i
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = vx
	if vx != 0 {
		cB = gi
		cC = gj
		cD = gk
		cE = gl
		cF = gm
		cG = gn
		cH = gp
		goto i
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
	cB = gi
	cC = gj
	cD = gk
	cE = gl
	cF = gm
	cG = gn
	cH = gp
	goto i
j:
	if ei == 0 {
		cB = eb
		cC = ec
		cD = ed
		cE = ee
		cF = ef
		cG = eg
		cH = eh
		goto i
	}
	gi = eb
	gj = ec
	gk = ed
	gl = ee
	gm = ef
	gn = eg
	gp = eh
	gq = ei
	goto ao
ap:
	vu = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < vu {
		eb = f9
		ec = ga
		ed = gb
		ee = gc
		ef = gd
		eg = ge
		eh = gf
		ei = gg
		goto j
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = vv
	if vv != 0 {
		eb = f9
		ec = ga
		ed = gb
		ee = gc
		ef = gd
		eg = ge
		eh = gf
		ei = gg
		goto j
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	eb = f9
	ec = ga
	ed = gb
	ee = gc
	ef = gd
	eg = ge
	eh = gf
	ei = gg
	goto j
k:
	if b9 == 0 {
		goto s
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < uA {
		goto s
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = uB
	if uB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
s:
	if ce == 0 {
		goto t
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < uC {
		goto t
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = uD
	if uD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
t:
	if cb == 0 {
		goto u
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < uE {
		goto u
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = uF
	if uF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
u:
	if cf == 0 {
		goto v
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < uG {
		goto v
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uH
	if uH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	if cg == 0 {
		goto w
	}
	uI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < uI {
		goto w
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = uJ
	if uJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	if ch == 0 {
		goto x
	}
	uK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uK {
		goto x
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = uL
	if uL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	if cc == 0 {
		goto y
	}
	uM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < uM {
		goto y
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = uN
	if uN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
y:
	if cd == 0 {
		goto z
	}
	uO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < uO {
		goto z
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = uP
	if uP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
z:
	if ci == 0 {
		goto A
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < uQ {
		goto A
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = uR
	if uR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
A:
	if cj == 0 {
		goto B
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uS {
		goto B
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uT
	if uT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
B:
	if ck == 0 {
		goto C
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uU {
		goto C
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = uV
	if uV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
C:
	if cl == 0 {
		goto D
	}
	uW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < uW {
		goto D
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = uX
	if uX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	if cm == 0 {
		goto E
	}
	uY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uY {
		goto E
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = uZ
	if uZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	if cn == 0 {
		goto F
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < u0 {
		goto F
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = u1
	if u1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
F:
	if co == 0 {
		goto G
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < u2 {
		goto G
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = u3
	if u3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
G:
	if cp == 0 {
		goto H
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < u4 {
		goto H
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = u5
	if u5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
H:
	if cq == 0 {
		goto I
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < u6 {
		goto I
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = u7
	if u7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cr == 0 {
		goto J
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < u8 {
		goto J
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = u9
	if u9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
J:
	if cs == 0 {
		goto K
	}
	va = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < va {
		goto K
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = vb
	if vb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
K:
	if ct == 0 {
		goto L
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < vc {
		goto L
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = vd
	if vd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
L:
	if ca == 0 {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ve {
		goto M
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vf
	if vf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	if cA == 0 {
		goto N
	}
	vg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < vg {
		goto N
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = vh
	if vh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
N:
	if cz == 0 {
		goto O
	}
	vi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vi {
		goto O
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vj
	if vj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
O:
	if cy == 0 {
		goto P
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vk {
		goto P
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vl
	if vl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
P:
	if cx == 0 {
		goto Q
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vm {
		goto Q
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vn
	if vn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Q:
	if cw == 0 {
		goto R
	}
	vo = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < vo {
		goto R
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = vp
	if vp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
R:
	if cv == 0 {
		goto S
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < vq {
		goto S
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = vr
	if vr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
S:
	if cu == 0 {
		goto T
	}
	vs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < vs {
		goto T
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = vt
	if vt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	if ea == 0 {
		eb = d2
		ec = d3
		ed = d4
		ee = d5
		ef = d6
		eg = d7
		eh = d8
		ei = d9
		goto j
	}
	f9 = d2
	ga = d3
	gb = d4
	gc = d5
	gd = d6
	ge = d7
	gf = d8
	gg = d9
	gh = ea
	goto ap
aq:
	uy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < uy {
		b9 = fx
		ca = fy
		d2 = fA
		cb = fB
		d3 = fC
		cc = fD
		d4 = fE
		cd = fF
		d5 = fG
		ce = fH
		cf = fI
		cg = fJ
		ch = fK
		ci = fL
		cj = fM
		ck = fN
		cl = fO
		cm = fP
		cn = fQ
		co = fR
		cp = fS
		cq = fT
		cr = fU
		cs = fV
		ct = fW
		d6 = fX
		d7 = fY
		d8 = fZ
		d9 = f0
		ea = f1
		cu = f2
		cv = f3
		cw = f4
		cx = f5
		cy = f6
		cz = f7
		cA = f8
		goto k
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uz
	if uz != 0 {
		b9 = fx
		ca = fy
		d2 = fA
		cb = fB
		d3 = fC
		cc = fD
		d4 = fE
		cd = fF
		d5 = fG
		ce = fH
		cf = fI
		cg = fJ
		ch = fK
		ci = fL
		cj = fM
		ck = fN
		cl = fO
		cm = fP
		cn = fQ
		co = fR
		cp = fS
		cq = fT
		cr = fU
		cs = fV
		ct = fW
		d6 = fX
		d7 = fY
		d8 = fZ
		d9 = f0
		ea = f1
		cu = f2
		cv = f3
		cw = f4
		cx = f5
		cy = f6
		cz = f7
		cA = f8
		goto k
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	b9 = fx
	ca = fy
	d2 = fA
	cb = fB
	d3 = fC
	cc = fD
	d4 = fE
	cd = fF
	d5 = fG
	ce = fH
	cf = fI
	cg = fJ
	ch = fK
	ci = fL
	cj = fM
	ck = fN
	cl = fO
	cm = fP
	cn = fQ
	co = fR
	cp = fS
	cq = fT
	cr = fU
	cs = fV
	ct = fW
	d6 = fX
	d7 = fY
	d8 = fZ
	d9 = f0
	ea = f1
	cu = f2
	cv = f3
	cw = f4
	cx = f5
	cy = f6
	cz = f7
	cA = f8
	goto k
ar:
	q = 0
	fx = q
	fy = q
	fz = aR
	fA = q
	fB = q
	fC = q
	fD = q
	fE = q
	fF = q
	fG = 1601
	fH = q
	fI = q
	fJ = q
	fK = q
	fL = q
	fM = q
	fN = q
	fO = q
	fP = q
	fQ = q
	fR = q
	fS = q
	fT = q
	fU = q
	fV = q
	fW = q
	fX = q
	fY = q
	fZ = q
	f0 = q
	f1 = q
	f2 = q
	f3 = q
	f4 = q
	f5 = q
	f6 = q
	f7 = q
	f8 = q
	goto aq
co:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto ct
	}
	vT = m.G20
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_GivenExceptionMatches(m, ix, vU)
	a = m.M
	if vV == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	iy = Fn6258(m, gs)
	a = m.M
	if iy == 0 {
		goto ar
	}
	cI = iy
	goto aj
cp:
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < iz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = iz + 1
cu:
	iA = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < iA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = iA + 1
cv:
	iB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iB {
		goto as
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iC
	if iC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
as:
	dH = gt
	iD = b + 16
	iE = 3
	cJ = gu
	goto cq
cr:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM + 1
cw:
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vZ = m.G32
	if vY == vZ {
		goto cx
	}
	cK = l0
	bC = 0
	iR = -2147483648
	iS = b + 20
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	v0 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[57])))
	if bD == 0 {
		i1 = cK
		i2 = bC
		goto cz
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iT {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = iT + 1
cA:
	w = m.Env.PyObject_Vectorcall(m, cK, iS, iR, bD)
	a = m.M
	if bC == 0 {
		goto U
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iU {
		goto U
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iV
	if iV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
U:
	iW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iW {
		goto at
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iX
	if iX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto au
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iZ
	if iZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
au:
	if w != 0 {
		goto cB
	}
	i0 = 0
	i1 = i0
	i2 = i0
cz:
	r = 0
	c1 = i1
	c2 = r
	c3 = i2
	c4 = r
	c5 = r
	c6 = r
	c7 = r
	c8 = r
	c9 = 1602
	da = r
	db = r
	dc = r
	dd = r
	de = r
	df = r
	dg = r
	dh = r
	di = r
	dj = r
	dk = r
	dl = r
	dm = r
	dn = r
	do = r
	dp = r
	dq = r
	dr = r
	ds = r
	dt = r
	du = r
	dv = r
	dw = r
	dx = r
	dy = r
	dz = r
	dA = r
	dB = r
l:
	if c3 == 0 {
		b9 = c1
		ca = c2
		d2 = c
		cb = c4
		d3 = c5
		cc = c6
		d4 = c7
		cd = c8
		d5 = c9
		ce = da
		cf = db
		cg = dc
		ch = dd
		ci = de
		cj = df
		ck = dg
		cl = dh
		cm = di
		cn = dj
		co = dk
		cp = dl
		cq = dm
		cr = dn
		cs = do
		ct = dp
		d6 = dq
		d7 = dr
		d8 = ds
		d9 = dt
		ea = du
		cu = dv
		cv = dw
		cw = dx
		cx = dy
		cy = dz
		cz = dA
		cA = dB
		goto k
	}
	fx = c1
	fy = c2
	fz = c3
	fA = c
	fB = c4
	fC = c5
	fD = c6
	fE = c7
	fF = c8
	fG = c9
	fH = da
	fI = db
	fJ = dc
	fK = dd
	fL = de
	fM = df
	fN = dg
	fO = dh
	fP = di
	fQ = dj
	fR = dk
	fS = dl
	fT = dm
	fU = dn
	fV = do
	fW = dp
	fX = dq
	fY = dr
	fZ = ds
	f0 = dt
	f1 = du
	f2 = dv
	f3 = dw
	f4 = dx
	f5 = dy
	f6 = dz
	f7 = dA
	f8 = dB
	goto aq
cx:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < iN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = iN + 1
cC:
	iO = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < iO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = iO + 1
cD:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iP {
		goto av
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iQ
	if iQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
av:
	cK = gw
	bC = gx
	iR = 1
	iS = b + 16
	goto cy
aw:
	aN = c
	aO = w
	aP = 0
	aQ = 1603
	goto a
cB:
	i3 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[54])))
	gy = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[58])))
	v2 = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	dI = m.Env.X_PyDict_GetItem_KnownHash(m, v1, gy, v2)
	a = m.M
	if dI == 0 {
		goto cE
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i4 {
		J = dI
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = i4 + 1
	J = dI
ax:
	i7 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[54])))
	gz = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[55])))
	v7 = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, v6, gz, v7)
	a = m.M
	if dJ == 0 {
		goto cF
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < i8 {
		aS = dJ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i8 + 1
	aS = dJ
ay:
	jb = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[54])))
	gA = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[56])))
	wc = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, wb, gA, wc)
	a = m.M
	if dK == 0 {
		goto cG
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jc {
		cL = dK
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jc + 1
	cL = dK
az:
	wg = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	wh = m.G32
	if wg == wh {
		goto cH
	}
	jj = b + 20
	dL = aS
	cM = 0
	jk = -2147483646
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	jl = 0
	d = Fn6235(m, dL, jj, jk, jl)
	a = m.M
	if cM == jl {
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jm {
		goto V
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jn
	if jn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	jo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jo {
		goto aA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jp
	if jp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	jq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jq {
		goto aB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = jr
	if jr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aB:
	if d == 0 {
		goto W
	}
	js = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = js + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = 0
	e = m.Env.PyObject_VectorcallMethod(m, wj, b+16, int32(-2147483646), bo)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aC:
	if e != 0 {
		goto cK
	}
	qO = d
	qP = bo
	qQ = 1605
cL:
	h0 = 0
	qR = h0
	qS = qO
	qT = h0
	qU = qP
	qV = qQ
	qW = h0
cM:
	h1 = qR
	h2 = qS
	h3 = qT
	h4 = qU
	h5 = qV
	h6 = qW
	h7 = 0
aD:
	qX = h1
	qY = h2
	qZ = h3
	q0 = h4
	q1 = h5
	q2 = h6
	q3 = h7
	q4 = 0
cN:
	q5 = qX
	q6 = qY
	q7 = qZ
	q8 = q0
	q9 = q1
	ra = q2
	rb = q3
	rc = q4
	rd = 0
cO:
	eE = q5
	eF = q6
	eG = q7
	eH = 0
	eI = q8
	eJ = q9
	eK = ra
	eL = rb
	eM = rc
	eN = rd
X:
	eO = eE
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = 0
	eU = eJ
	eV = eK
	eW = eL
	eX = eM
	eY = eN
Y:
	re = eO
	rf = eP
	rg = eQ
	rh = eR
	ri = eS
	rj = eT
	rk = eU
	rl = eV
	rm = eW
	rn = eX
	ro = eY
	rp = 0
cP:
	rq = re
	rr = rf
	rs = rg
	rt = rh
	ru = ri
	rv = rj
	rw = rk
	rx = rl
	ry = rm
	rz = rn
	rA = ro
	rB = rp
	rC = 0
cQ:
	rD = rq
	rE = rr
	rF = rs
	rG = rt
	rH = ru
	rI = rv
	rJ = rw
	rK = rx
	rL = ry
	rM = rz
	rN = rA
	rO = rB
	rP = rC
	rQ = 0
cR:
	bU = rD
	bV = rE
	bW = rF
	bX = rG
	bY = rH
	bZ = rI
	b0 = rJ
	b1 = rK
	b2 = rL
	b3 = rM
	b4 = rN
	b5 = rO
	b6 = rP
	b7 = rQ
	b8 = 0
e:
	h8 = bU
	h9 = bV
	ia = bW
	ib = bX
	ic = bY
	id = bZ
	ie = b0
	ig = b1
	ih = b2
	ii = b3
	ij = b4
	ik = b5
	il = b6
	im = b7
	in = b8
	io = 0
aE:
	rR = h8
	rS = h9
	rT = ia
	rU = ib
	rV = ic
	rW = id
	rX = ie
	rY = ig
	rZ = ih
	r0 = ii
	r1 = ij
	r2 = ik
	r3 = il
	r4 = im
	r5 = in
	r6 = io
	r7 = 0
cS:
	r8 = rR
	r9 = rS
	sa = rT
	sb = rU
	sc = rV
	sd = rW
	se = rX
	sf = rY
	sg = rZ
	sh = r0
	si = r1
	sj = r2
	sk = r3
	sl = r4
	sm = r5
	sn = r6
	so = r7
	sp = 0
cT:
	sq = r8
	sr = r9
	ss = sa
	st = sb
	su = sc
	sv = sd
	sw = se
	sx = sf
	sy = sg
	sz = sh
	sA = si
	sB = sj
	sC = sk
	sD = sl
	sE = sm
	sF = sn
	sG = so
	sH = sp
	sI = 0
cU:
	sJ = sq
	sK = sr
	sL = ss
	sM = st
	sN = su
	sO = sv
	sP = sw
	sQ = sx
	sR = sy
	sS = sz
	sT = sA
	sU = sB
	sV = sC
	sW = sD
	sX = sE
	sY = sF
	sZ = sG
	s0 = sH
	s1 = sI
	s2 = 0
cV:
	s3 = sJ
	s4 = sK
	s5 = sL
	s6 = sM
	s7 = sN
	s8 = sO
	s9 = sP
	ta = sQ
	tb = sR
	tc = sS
	td = sT
	te = sU
	tf = sV
	tg = sW
	th = sX
	ti = sY
	tj = sZ
	tk = s0
	tl = s1
	tm = s2
	tn = 0
cW:
	to = s3
	tp = s4
	tq = s5
	tr = s6
	ts = s7
	tt = s8
	tu = s9
	tv = ta
	tw = tb
	tx = tc
	ty = td
	tz = te
	tA = tf
	tB = tg
	tC = th
	tD = ti
	tE = tj
	tF = tk
	tG = tl
	tH = tm
	tI = tn
	tJ = 0
cX:
	tK = to
	tL = tp
	tM = tq
	tN = tr
	tO = ts
	tP = tt
	tQ = tu
	tR = tv
	tS = tw
	tT = tx
	tU = ty
	tV = tz
	tW = tA
	tX = tB
	tY = tC
	tZ = tD
	t0 = tE
	t1 = tF
	t2 = tG
	t3 = tH
	t4 = tI
	t5 = tJ
	t6 = 0
cY:
	t7 = tK
	t8 = 0
	t9 = tL
	ua = tM
	ub = tN
	uc = tO
	ud = tP
	ue = tQ
	uf = tR
	ug = tS
	uh = tT
	ui = tU
	uj = tV
	uk = tW
	ul = tX
	um = tY
	un = tZ
	uo = t0
	up = t1
	uq = t2
	ur = t3
	us = t4
	ut = t5
	uu = t6
cZ:
	bc = 0
	eZ = t7
	e0 = t8
	e1 = t9
	e2 = ua
	e3 = ub
	e4 = uc
	e5 = ud
	e6 = ue
	e7 = uf
	e8 = ug
	e9 = uh
	fa = ui
	fb = uj
	fc = uk
	fd = ul
	fe = um
	ff = un
	fg = uo
	fh = up
	fi = uq
	fj = ur
	fk = us
	fl = ut
	fm = uu
	fn = bc
	fo = bc
	fp = bc
	fq = bc
	fr = bc
	fs = bc
	ft = bc
	fu = bc
	fv = bc
	fw = bc
Z:
	uv = 0
	W = eZ
	X = e0
	Y = e1
	Z = e2
	aa = e3
	ab = e4
	ac = e5
	ad = e6
	ae = e7
	af = e8
	ag = e9
	ah = fa
	ai = fb
	aj = fc
	ak = fd
	al = fe
	am = ff
	an = fg
	ao = fh
	ap = fi
	aq = fj
	ar = fk
	as = fl
	at = fm
	au = fn
	av = fo
	aw = fp
	ax = fq
	ay = fr
	az = fs
	aA = ft
	aB = fu
	aC = fv
	aD = fw
	aE = uv
	aF = uv
	aG = J
b:
	uw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < uw {
		c1 = W
		c2 = X
		c3 = Y
		c4 = Z
		c5 = w
		c6 = aa
		c7 = ab
		c8 = ac
		c9 = ad
		da = ae
		db = af
		dc = ag
		dd = ah
		de = ai
		df = aj
		dg = ak
		dh = al
		di = am
		dj = an
		dk = ao
		dl = ap
		dm = aq
		dn = ar
		do = as
		dp = at
		dq = au
		dr = av
		ds = aw
		dt = ax
		du = ay
		dv = az
		dw = aA
		dx = aB
		dy = aC
		dz = aD
		dA = aE
		dB = aF
		goto l
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ux
	if ux != 0 {
		c1 = W
		c2 = X
		c3 = Y
		c4 = Z
		c5 = w
		c6 = aa
		c7 = ab
		c8 = ac
		c9 = ad
		da = ae
		db = af
		dc = ag
		dd = ah
		de = ai
		df = aj
		dg = ak
		dh = al
		di = am
		dj = an
		dk = ao
		dl = ap
		dm = aq
		dn = ar
		do = as
		dp = at
		dq = au
		dr = av
		ds = aw
		dt = ax
		du = ay
		dv = az
		dw = aA
		dx = aB
		dy = aC
		dz = aD
		dA = aE
		dB = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c1 = W
	c2 = X
	c3 = Y
	c4 = Z
	c5 = w
	c6 = aa
	c7 = ab
	c8 = ac
	c9 = ad
	da = ae
	db = af
	dc = ag
	dd = ah
	de = ai
	df = aj
	dg = ak
	dh = al
	di = am
	dj = an
	dk = ao
	dl = ap
	dm = aq
	dn = ar
	do = as
	dp = at
	dq = au
	dr = av
	ds = aw
	dt = ax
	du = ay
	dv = az
	dw = aA
	dx = aB
	dy = aC
	dz = aD
	dA = aE
	dB = aF
	goto l
cE:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto c0
	}
	v3 = m.G20
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_GivenExceptionMatches(m, i5, v4)
	a = m.M
	if v5 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	i6 = Fn6258(m, gy)
	a = m.M
	if i6 == 0 {
		goto aw
	}
	J = i6
	goto ax
W:
	qN = 0
	qO = qN
	qP = qN
	qQ = 1604
	goto cL
cF:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto c1
	}
	v8 = m.G20
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, i9, v9)
	a = m.M
	if wa == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	ja = Fn6258(m, gz)
	a = m.M
	if ja == 0 {
		goto W
	}
	aS = ja
	goto ay
aF:
	qM = 0
	qR = qM
	qS = qI
	qT = qJ
	qU = qK
	qV = qL
	qW = qM
	goto cM
aG:
	qH = 0
	qI = qH
	qJ = aS
	qK = qH
	qL = 1604
	goto aF
cG:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto c2
	}
	wd = m.G20
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.Env.PyErr_GivenExceptionMatches(m, jd, we)
	a = m.M
	if wf == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	je = Fn6258(m, gA)
	a = m.M
	if je == 0 {
		goto aG
	}
	cL = je
	goto az
cH:
	gB = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < jf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = jf + 1
c3:
	jg = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < jg {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = jg + 1
c4:
	jh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jh {
		goto aH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ji
	if ji != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	jj = b + 16
	dL = gB
	cM = gC
	jk = 3
	goto cI
cK:
	wk = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[60])))
	wl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(wl)+72))
	if jw == 0 {
		goto c5
	}
	wm = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, c, jv)
	a = m.M
	f = wm
c6:
	if f != 0 {
		goto c7
	}
	qI = d
	qJ = e
	qK = bo
	qL = 1606
	goto aF
c5:
	wn = m.Env.PyObject_GetAttr(m, c, jv)
	a = m.M
	f = wn
	goto c6
c7:
	wo = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[61])))
	wp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(wp)+72))
	if jy == 0 {
		goto c8
	}
	wq = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	g = wq
c9:
	if g != 0 {
		goto da
	}
	jz = 0
	h1 = jz
	h2 = d
	h3 = e
	h4 = bo
	h5 = 1608
	h6 = jz
	h7 = f
	goto aD
c8:
	wr = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	g = wr
	goto c9
da:
	ws = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[62])))
	wt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(wt)+72))
	if jB == 0 {
		goto db
	}
	wu = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, c, jA)
	a = m.M
	h = wu
dc:
	if h != 0 {
		goto dd
	}
	h1 = 0
	h2 = d
	h3 = e
	h4 = bo
	h5 = 1609
	h6 = g
	h7 = f
	goto aD
db:
	wv = m.Env.PyObject_GetAttr(m, c, jA)
	a = m.M
	h = wv
	goto dc
dd:
	ww = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[63])))
	wx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if jD == 0 {
		goto de
	}
	wy = m.T0[jD].(func(*base.Module, int32, int32) int32)(m, l2, jC)
	a = m.M
	Q = wy
df:
	ej = 1610
	if Q != 0 {
		goto dg
	}
	qX = 0
	qY = d
	qZ = e
	q0 = bo
	q1 = ej
	q2 = g
	q3 = f
	q4 = h
	goto cN
de:
	wz = m.Env.PyObject_GetAttr(m, l2, jC)
	a = m.M
	Q = wz
	goto df
dg:
	wA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	wB = m.G11
	if wA != wB {
		goto aI
	}
	wC = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, Q)
	a = m.M
	if wC == 0 {
		goto aI
	}
	jE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jE <= 1073741823 {
		goto dh
	}
	i = Q
aa:
	wE = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[63])))
	wF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(wF)+72))
	if jK == 0 {
		goto di
	}
	wG = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, c, jJ)
	a = m.M
	bE = wG
dj:
	if bE == 0 {
		jQ = bo
		jR = ej
		goto dk
	}
	jL = 0
	wI = m.Env.PyList_Extend(m, i, bE)
	a = m.M
	if wI < jL {
		qE = bE
		qF = jL
		qG = ej
		goto aJ
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jM {
		goto aK
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jN
	if jN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	wJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[64])))
	wK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if jP == 0 {
		goto dl
	}
	wL = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l2, jO)
	a = m.M
	R = wL
dm:
	el = 1611
	gE = 0
	if R != 0 {
		goto dn
	}
	jQ = gE
	jR = el
dk:
	q5 = 0
	q6 = d
	q7 = e
	q8 = jQ
	q9 = jR
	ra = g
	rb = f
	rc = h
	rd = i
	goto cO
aL:
	if 1073741823 < gD {
		i = ek
		goto aa
	}
	jI = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jI
	if jI != 0 {
		i = ek
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	i = ek
	goto aa
aI:
	jG = m.Env.PySequence_List(m, Q)
	a = m.M
	if jG != 0 {
		goto do
	}
	jH = 0
	eE = jH
	eF = d
	eG = e
	eH = Q
	eI = bo
	eJ = ej
	eK = g
	eL = f
	eM = h
	eN = jH
	goto X
dh:
	jF = jE + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jF
	gD = jF
	ek = Q
	goto aL
do:
	wD = *(*int32)(unsafe.Add(a, uint32(Q)))
	gD = wD
	ek = jG
	goto aL
di:
	wH = m.Env.PyObject_GetAttr(m, c, jJ)
	a = m.M
	bE = wH
	goto dj
aJ:
	eE = 0
	eF = d
	eG = e
	eH = qE
	eI = qF
	eJ = qG
	eK = g
	eL = f
	eM = h
	eN = i
	goto X
dn:
	wN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	wO = m.G11
	if wN != wO {
		goto aM
	}
	wP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, R)
	a = m.M
	if wP == 0 {
		goto aM
	}
	jS = *(*int32)(unsafe.Add(a, uint32(R)))
	if jS <= 1073741823 {
		goto dp
	}
	j = R
ab:
	wR = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[64])))
	wS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if jY == 0 {
		goto dq
	}
	wT = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	bF = wT
dr:
	if bF == 0 {
		qE = j
		qF = gE
		qG = el
		goto aJ
	}
	jZ = 0
	wV = m.Env.PyList_Extend(m, j, bF)
	a = m.M
	if jZ <= wV {
		goto ds
	}
	eO = 0
	eP = d
	eQ = e
	eR = j
	eS = jZ
	eT = bF
	eU = el
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dl:
	wM = m.Env.PyObject_GetAttr(m, l2, jO)
	a = m.M
	R = wM
	goto dm
aN:
	if 1073741823 < gF {
		j = em
		goto ab
	}
	jW = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jW
	if jW != 0 {
		j = em
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	j = em
	goto ab
aM:
	jU = m.Env.PySequence_List(m, R)
	a = m.M
	if jU != 0 {
		goto dt
	}
	jV = 0
	eO = jV
	eP = d
	eQ = e
	eR = jV
	eS = gE
	eT = R
	eU = el
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dp:
	jT = jS + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = jT
	gF = jT
	em = R
	goto aN
dt:
	wQ = *(*int32)(unsafe.Add(a, uint32(R)))
	gF = wQ
	em = jU
	goto aN
dq:
	wU = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	bF = wU
	goto dr
ds:
	j0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j0 {
		goto aO
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j1
	if j1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	wW = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[65])))
	wX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(wX)+72))
	if j3 == 0 {
		goto du
	}
	wY = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, c, j2)
	a = m.M
	k = wY
dv:
	A = 0
	if k != 0 {
		goto dw
	}
	eE = 0
	eF = d
	eG = e
	eH = j
	eI = A
	eJ = 1612
	eK = g
	eL = f
	eM = h
	eN = i
	goto X
du:
	wZ = m.Env.PyObject_GetAttr(m, c, j2)
	a = m.M
	k = wZ
	goto dv
dw:
	w0 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[66])))
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(w1)+72))
	if j5 == 0 {
		goto dx
	}
	w2 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, c, j4)
	a = m.M
	l = w2
dy:
	if l != 0 {
		goto dz
	}
	eO = 0
	eP = d
	eQ = e
	eR = j
	eS = A
	eT = k
	eU = 1613
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dx:
	w3 = m.Env.PyObject_GetAttr(m, c, j4)
	a = m.M
	l = w3
	goto dy
dz:
	w4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[67])))
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(w5)+72))
	if j7 == 0 {
		goto dA
	}
	w6 = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, c, j6)
	a = m.M
	p = w6
dB:
	if p != 0 {
		goto dC
	}
	re = 0
	rf = d
	rg = e
	rh = j
	ri = A
	rj = k
	rk = 1614
	rl = g
	rm = f
	rn = h
	ro = i
	rp = l
	goto cP
dA:
	w7 = m.Env.PyObject_GetAttr(m, c, j6)
	a = m.M
	p = w7
	goto dB
dC:
	w8 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[68])))
	w9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(w9)+72))
	if j9 == 0 {
		goto dD
	}
	xa = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, l2, j8)
	a = m.M
	P = xa
dE:
	bG = 1615
	if P != 0 {
		goto dF
	}
	rq = 0
	rr = d
	rs = e
	rt = j
	ru = A
	rv = k
	rw = bG
	rx = g
	ry = f
	rz = h
	rA = i
	rB = l
	rC = p
	goto cQ
dD:
	xb = m.Env.PyObject_GetAttr(m, l2, j8)
	a = m.M
	P = xb
	goto dE
dF:
	xc = m.G5
	if P != xc {
		goto dG
	}
	xd = m.G1
	xe = m.G16
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	m.Env.PyErr_SetString(m, xf, xd+67634)
	a = m.M
	xg = m.G5
	ka = xg
dH:
	kb = 0
	bU = kb
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = kb
	b8 = ka
	goto e
f:
	xl = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[68])))
	xm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(xm)+72))
	if kj == 0 {
		goto dI
	}
	xn = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, c, ki)
	a = m.M
	aT = xn
dJ:
	if aT == 0 {
		hZ = bG
		goto ac
	}
	xp = m.G5
	if aT != xp {
		goto dK
	}
	xq = m.G1
	xr = m.G16
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.Env.PyErr_SetString(m, xs, xq+67634)
	a = m.M
	xt = m.G5
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = xt
	goto e
aP:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = kh
	goto f
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gG
	xk = m.G9
	eo = Fn6235(m, xk, b+20, -2147483647, gG)
	a = m.M
	if eo != 0 {
		goto dM
	}
	ke = 0
	bU = gG
	bV = d
	bW = e
	bX = j
	bY = ke
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = ke
	b8 = P
	goto e
dN:
	kc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kc {
		n = en
		goto f
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kd
	if kd == 0 {
		kh = en
		goto aP
	}
	n = en
	goto f
dG:
	xh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xi = m.G9
	if xh != xi {
		goto dL
	}
	xj = *(*int32)(unsafe.Add(a, uint32(P)))
	if xj == 1 {
		n = P
		goto f
	}
	en = m.Env.PyDict_Copy(m, P)
	a = m.M
	if en != 0 {
		goto dN
	}
	ka = P
	goto dH
dM:
	kf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kf {
		n = eo
		goto f
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kg
	if kg != 0 {
		n = eo
		goto f
	}
	kh = eo
	goto aP
dI:
	xo = m.Env.PyObject_GetAttr(m, c, ki)
	a = m.M
	aT = xo
	goto dJ
ac:
	rD = 0
	rE = d
	rF = e
	rG = j
	rH = A
	rI = k
	rJ = hZ
	rK = g
	rL = f
	rM = h
	rN = i
	rO = l
	rP = p
	rQ = n
	goto cR
dK:
	xu = m.Env.PyDict_Update(m, n, aT)
	a = m.M
	if -1 < xu {
		goto dO
	}
	xv = m.G4
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.Env.PyErr_ExceptionMatches(m, xw)
	a = m.M
	if xx != 0 {
		goto dP
	}
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = aT
	goto e
dO:
	kk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kk {
		goto aQ
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kl
	if kl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	xE = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[69])))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(xF)+72))
	if kn == 0 {
		goto dQ
	}
	xG = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, c, km)
	a = m.M
	K = xG
dR:
	gH = 1616
	if K == 0 {
		hZ = gH
		goto ac
	}
	xI = m.G26
	if K == xI {
		goto aR
	}
	xJ = m.G14
	if K == xJ {
		goto aR
	}
	xK = m.G5
	if K != xK {
		goto dS
	}
aR:
	xL = m.G26
	kr = base.B2i32(K == xL)
dT:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if kr != 0 {
		goto dU
	}
	if 1073741823 < bH {
		goto aS
	}
	ks = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ks
	if ks != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	xM = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[69])))
	xN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if ku == 0 {
		goto dV
	}
	xO = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l2, kt)
	a = m.M
	bd = xO
dW:
	if bd == 0 {
		hZ = gH
		goto ac
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dM {
		s = bd
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM + 1
	if dM == 1073741823 {
		s = bd
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM
	if dM == 0 {
		gI = bd
		goto aT
	}
	s = bd
g:
	xQ = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[70])))
	xR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(xR)+72))
	if kw == 0 {
		goto dX
	}
	xS = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, c, kv)
	a = m.M
	v = xS
dY:
	if v != 0 {
		goto dZ
	}
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = 1617
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = s
	goto e
dP:
	xy = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = xz
	xA = m.G1
	xB = m.G16
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+59230, b)
	a = m.M
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = aT
	goto e
dQ:
	xH = m.Env.PyObject_GetAttr(m, c, km)
	a = m.M
	K = xH
	goto dR
dS:
	ko = 0
	kp = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if ko <= kp {
		kr = kp
		goto dT
	}
	kq = 0
	h8 = ko
	h9 = d
	ia = e
	ib = j
	ic = kq
	id = k
	ie = gH
	ig = g
	ih = f
	ii = h
	ij = i
	ik = l
	il = p
	im = n
	in = kq
	io = K
	goto aE
aT:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	s = gI
	goto g
dU:
	if 1073741823 < bH {
		s = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	if bH == 1073741823 {
		s = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		s = K
		goto g
	}
	gI = K
	goto aT
dV:
	xP = m.Env.PyObject_GetAttr(m, l2, kt)
	a = m.M
	bd = xP
	goto dW
dX:
	xT = m.Env.PyObject_GetAttr(m, c, kv)
	a = m.M
	v = xT
	goto dY
dZ:
	xU = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[71])))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if ky == 0 {
		goto d0
	}
	xW = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, c, kx)
	a = m.M
	x = xW
d1:
	if x != 0 {
		goto d2
	}
	h8 = 0
	h9 = d
	ia = e
	ib = j
	ic = A
	id = k
	ie = 1618
	ig = g
	ih = f
	ii = h
	ij = i
	ik = l
	il = p
	im = n
	in = s
	io = v
	goto aE
d0:
	xX = m.Env.PyObject_GetAttr(m, c, kx)
	a = m.M
	x = xX
	goto d1
d2:
	xY = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[72])))
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if kA == 0 {
		goto d3
	}
	x0 = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, c, kz)
	a = m.M
	y = x0
d4:
	if y != 0 {
		goto d5
	}
	rR = 0
	rS = d
	rT = e
	rU = j
	rV = A
	rW = k
	rX = 1619
	rY = g
	rZ = f
	r0 = h
	r1 = i
	r2 = l
	r3 = p
	r4 = n
	r5 = s
	r6 = v
	r7 = x
	goto cS
d3:
	x1 = m.Env.PyObject_GetAttr(m, c, kz)
	a = m.M
	y = x1
	goto d4
d5:
	x2 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[73])))
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if kC == 0 {
		goto d6
	}
	x4 = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, c, kB)
	a = m.M
	z = x4
d7:
	if z != 0 {
		goto d8
	}
	r8 = 0
	r9 = d
	sa = e
	sb = j
	sc = A
	sd = k
	se = 1620
	sf = g
	sg = f
	sh = h
	si = i
	sj = l
	sk = p
	sl = n
	sm = s
	sn = v
	so = x
	sp = y
	goto cT
d6:
	x5 = m.Env.PyObject_GetAttr(m, c, kB)
	a = m.M
	z = x5
	goto d7
d8:
	x6 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[74])))
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if kE == 0 {
		goto d9
	}
	x8 = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	B = x8
ea:
	if B != 0 {
		goto eb
	}
	sq = 0
	sr = d
	ss = e
	st = j
	su = A
	sv = k
	sw = 1621
	sx = g
	sy = f
	sz = h
	sA = i
	sB = l
	sC = p
	sD = n
	sE = s
	sF = v
	sG = x
	sH = y
	sI = z
	goto cU
d9:
	x9 = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	B = x9
	goto ea
eb:
	ya = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[75])))
	yb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(yb)+72))
	if kG == 0 {
		goto ec
	}
	yc = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, c, kF)
	a = m.M
	C = yc
ed:
	if C != 0 {
		goto ee
	}
	sJ = 0
	sK = d
	sL = e
	sM = j
	sN = A
	sO = k
	sP = 1622
	sQ = g
	sR = f
	sS = h
	sT = i
	sU = l
	sV = p
	sW = n
	sX = s
	sY = v
	sZ = x
	s0 = y
	s1 = z
	s2 = B
	goto cV
ec:
	yd = m.Env.PyObject_GetAttr(m, c, kF)
	a = m.M
	C = yd
	goto ed
ee:
	ye = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[76])))
	yf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(yf)+72))
	if kI == 0 {
		goto ef
	}
	yg = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c, kH)
	a = m.M
	F = yg
eg:
	if F != 0 {
		goto eh
	}
	s3 = 0
	s4 = d
	s5 = e
	s6 = j
	s7 = A
	s8 = k
	s9 = 1623
	ta = g
	tb = f
	tc = h
	td = i
	te = l
	tf = p
	tg = n
	th = s
	ti = v
	tj = x
	tk = y
	tl = z
	tm = B
	tn = C
	goto cW
ef:
	yh = m.Env.PyObject_GetAttr(m, c, kH)
	a = m.M
	F = yh
	goto eg
eh:
	yi = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[77])))
	yj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if kK == 0 {
		goto ei
	}
	yk = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, c, kJ)
	a = m.M
	I = yk
ej:
	if I != 0 {
		goto ek
	}
	to = 0
	tp = d
	tq = e
	tr = j
	ts = A
	tt = k
	tu = 1624
	tv = g
	tw = f
	tx = h
	ty = i
	tz = l
	tA = p
	tB = n
	tC = s
	tD = v
	tE = x
	tF = y
	tG = z
	tH = B
	tI = C
	tJ = F
	goto cX
ei:
	yl = m.Env.PyObject_GetAttr(m, c, kJ)
	a = m.M
	I = yl
	goto ej
ek:
	ym = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[78])))
	yn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(yn)+72))
	if kM == 0 {
		goto el
	}
	yo = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, c, kL)
	a = m.M
	L = yo
em:
	kN = 1625
	if L == 0 {
		qD = kN
		goto en
	}
	yq = m.G26
	if L == yq {
		goto aU
	}
	yr = m.G14
	if L == yr {
		goto aU
	}
	ys = m.G5
	if L != ys {
		goto eo
	}
aU:
	yt = m.G26
	kQ = base.B2i32(L == yt)
ep:
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if kQ == 0 {
		goto eq
	}
	if 1073741823 < bI {
		goto aV
	}
	kR = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kR
	if kR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	yu = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[78])))
	yv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(yv)+72))
	if kT == 0 {
		goto er
	}
	yw = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, l2, kS)
	a = m.M
	be = yw
es:
	if be != 0 {
		goto et
	}
	qD = 1626
en:
	tK = 0
	tL = d
	tM = e
	tN = j
	tO = A
	tP = k
	tQ = qD
	tR = g
	tS = f
	tT = h
	tU = i
	tV = l
	tW = p
	tX = n
	tY = s
	tZ = v
	t0 = x
	t1 = y
	t2 = z
	t3 = B
	t4 = C
	t5 = F
	t6 = I
	goto cY
el:
	yp = m.Env.PyObject_GetAttr(m, c, kL)
	a = m.M
	L = yp
	goto em
eo:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if kO <= kP {
		kQ = kP
		goto ep
	}
	S = 0
	W = kO
	X = S
	Y = d
	Z = e
	aa = j
	ab = S
	ac = k
	ad = kN
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = S
	av = S
	aw = S
	ax = S
	ay = S
	az = S
	aA = S
	aB = S
	aC = S
	aD = S
	aE = S
	aF = L
	aG = J
	goto b
d:
	kU = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[54])))
	gK = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[79])))
	yz = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	dO = m.Env.X_PyDict_GetItem_KnownHash(m, yy, gK, yz)
	a = m.M
	if dO == 0 {
		goto eu
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kV {
		V = dO
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kV + 1
	V = dO
aW:
	yD = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[80])))
	yE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if kZ == 0 {
		goto ev
	}
	yF = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, c, kY)
	a = m.M
	bp = yF
ew:
	if bp != 0 {
		goto ex
	}
	aU = 0
	eZ = aU
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = 1628
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = aU
	fo = aU
	fp = aU
	fq = aU
	fr = aU
	fs = aU
	ft = aU
	fu = aU
	fv = aU
	fw = V
	goto Z
aX:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	D = gJ
	goto d
et:
	dN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dN {
		D = be
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dN + 1
	if dN == 1073741823 {
		D = be
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dN
	if dN != 0 {
		D = be
		goto d
	}
	gJ = be
	goto aX
eq:
	if 1073741823 < bI {
		D = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	if bI == 1073741823 {
		D = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI == 0 {
		gJ = L
		goto aX
	}
	D = L
	goto d
er:
	yx = m.Env.PyObject_GetAttr(m, l2, kS)
	a = m.M
	be = yx
	goto es
ad:
	t7 = 0
	t8 = D
	t9 = d
	ua = e
	ub = j
	uc = hY
	ud = k
	ue = 1627
	uf = g
	ug = f
	uh = h
	ui = i
	uj = l
	uk = p
	ul = n
	um = s
	un = v
	uo = x
	up = y
	uq = z
	ur = B
	us = C
	ut = F
	uu = I
	goto cZ
eu:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto ey
	}
	yA = m.G20
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = m.Env.PyErr_GivenExceptionMatches(m, kW, yB)
	a = m.M
	if yC == 0 {
		hY = A
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	kX = Fn6258(m, gK)
	a = m.M
	if kX == 0 {
		hY = A
		goto ad
	}
	V = kX
	goto aW
ev:
	yG = m.Env.PyObject_GetAttr(m, c, kY)
	a = m.M
	bp = yG
	goto ew
ex:
	yH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[81])))
	yI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(yI)+72))
	if k1 == 0 {
		goto ez
	}
	yJ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, l2, k0)
	a = m.M
	bf = yJ
eA:
	k2 = 1629
	if bf != 0 {
		goto eB
	}
	bq = 0
	k9 = bq
	la = k2
	lb = bq
	lc = bq
	ld = bq
	le = bq
	lf = bq
	lg = bq
	lh = bq
eC:
	eZ = k9
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = la
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = lb
	fo = lc
	fp = ld
	fq = le
	fr = lf
	fs = lg
	ft = lh
	fu = 0
	fv = bp
	fw = V
	goto Z
ez:
	yK = m.Env.PyObject_GetAttr(m, l2, k0)
	a = m.M
	bf = yK
	goto eA
eD:
	yT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	yU = m.G32
	if yT == yU {
		goto eE
	}
	cO = 0
	lm = -2147483645
	ln = b + 16 | 4
	dP = V
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	lo = 0
	T = Fn6235(m, dP, ln, lm, lo)
	a = m.M
	if cO == lo {
		goto ae
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lp {
		goto ae
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lq
	if lq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ae:
	lr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lr {
		goto aY
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ls
	if ls != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aY:
	lt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lt {
		goto aZ
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lu
	if lu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lv {
		goto a0
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lw
	if lw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a0:
	lx = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lx {
		goto a1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ly
	if ly != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a1:
	bL = 0
	if T == bL {
		hY = bL
		goto ad
	}
	yV = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[82])))
	yW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(yW)+72))
	if lA == 0 {
		goto eG
	}
	yX = m.T0[lA].(func(*base.Module, int32, int32) int32)(m, c, lz)
	a = m.M
	E = yX
eH:
	if E != 0 {
		goto eI
	}
	aH = 0
	aZ = aH
	a0 = bL
	a1 = 1632
	a2 = aH
	a3 = aH
	a4 = aH
	a5 = aH
	a6 = aH
	a7 = aH
	a8 = aH
	a9 = aH
	ba = aH
	bb = aH
c:
	W = aZ
	X = D
	Y = d
	Z = e
	aa = j
	ab = a0
	ac = k
	ad = a1
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = a2
	av = a3
	aw = a4
	ax = a5
	ay = a6
	az = a7
	aA = a8
	aB = a9
	aC = ba
	aD = bb
	aE = 0
	aF = T
	aG = J
	goto b
eB:
	yL = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[83])))
	yM = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if k4 == 0 {
		goto eJ
	}
	yN = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, bf, k3)
	a = m.M
	bJ = yN
eK:
	if bJ != 0 {
		goto eL
	}
	br = 0
	eZ = br
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = k2
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = br
	fo = br
	fp = br
	fq = br
	fr = br
	fs = br
	ft = br
	fu = bf
	fv = bp
	fw = V
	goto Z
eJ:
	yO = m.Env.PyObject_GetAttr(m, bf, k3)
	a = m.M
	bJ = yO
	goto eK
eL:
	k5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < k5 {
		goto a2
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k6
	if k6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	yP = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[83])))
	yQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if k8 == 0 {
		goto eM
	}
	yR = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, l2, k7)
	a = m.M
	cN = yR
eN:
	if cN != 0 {
		goto eD
	}
	bK = 0
	k9 = bK
	la = 1630
	lb = bK
	lc = bK
	ld = bK
	le = bK
	lf = bK
	lg = bK
	lh = bJ
	goto eC
eM:
	yS = m.Env.PyObject_GetAttr(m, l2, k7)
	a = m.M
	cN = yS
	goto eN
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	li = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < li {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = li + 1
eO:
	lj = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < lj {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = lj + 1
eP:
	lk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lk {
		goto a3
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ll
	if ll != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	cO = gM
	lm = 4
	ln = b + 16
	dP = gL
	goto eF
eG:
	yY = m.Env.PyObject_GetAttr(m, c, lz)
	a = m.M
	E = yY
	goto eH
eI:
	yZ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[84])))
	y0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if lC == 0 {
		goto eQ
	}
	y1 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l2, lB)
	a = m.M
	G = y1
eR:
	if G != 0 {
		goto eS
	}
	aV = 0
	aZ = aV
	a0 = bL
	a1 = 1633
	a2 = aV
	a3 = aV
	a4 = aV
	a5 = aV
	a6 = aV
	a7 = aV
	a8 = aV
	a9 = aV
	ba = aV
	bb = E
	goto c
eQ:
	y2 = m.Env.PyObject_GetAttr(m, l2, lB)
	a = m.M
	G = y2
	goto eR
eS:
	y3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[85])))
	y4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(y4)+72))
	if lE == 0 {
		goto eT
	}
	y5 = m.T0[lE].(func(*base.Module, int32, int32) int32)(m, l2, lD)
	a = m.M
	U = y5
eU:
	cP = 1634
	if U != 0 {
		goto eV
	}
	bg = 0
	aZ = bg
	a0 = bL
	a1 = cP
	a2 = bg
	a3 = bg
	a4 = bg
	a5 = bg
	a6 = bg
	a7 = bg
	a8 = bg
	a9 = G
	ba = bg
	bb = E
	goto c
eT:
	y6 = m.Env.PyObject_GetAttr(m, l2, lD)
	a = m.M
	U = y6
	goto eU
eV:
	y7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y8 = m.G11
	if y7 != y8 {
		goto a4
	}
	y9 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, U)
	a = m.M
	if y9 == 0 {
		goto a4
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if lF <= 1073741823 {
		goto eW
	}
	H = U
af:
	zb = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[85])))
	zc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(zc)+72))
	if lK == 0 {
		goto eX
	}
	zd = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, c, lJ)
	a = m.M
	N = zd
eY:
	if N == 0 {
		hW = bL
		hX = cP
		goto ag
	}
	zf = m.G26
	if N == zf {
		goto a5
	}
	zg = m.G14
	if N == zg {
		goto a5
	}
	zh = m.G5
	if N != zh {
		goto eZ
	}
a5:
	zi = m.G26
	lN = base.B2i32(N == zi)
e0:
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if lN != 0 {
		goto e1
	}
	if 1073741823 < bM {
		goto a6
	}
	lO = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a6:
	gO = 0
	bu = m.Env.PyList_New(m, gO)
	a = m.M
	if bu == gO {
		hW = gO
		hX = cP
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dQ {
		aI = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dQ + 1
	if dQ == 1073741823 {
		aI = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dQ
	if dQ == 0 {
		gP = bu
		goto a7
	}
	aI = bu
h:
	lP = 0
	zj = m.Env.PyList_Extend(m, H, aI)
	a = m.M
	if lP <= zj {
		goto e2
	}
	bN = 0
	aZ = bN
	a0 = lP
	a1 = cP
	a2 = bN
	a3 = bN
	a4 = bN
	a5 = bN
	a6 = bN
	a7 = bN
	a8 = H
	a9 = G
	ba = aI
	bb = E
	goto c
a8:
	if 1073741823 < gN {
		H = ep
		goto af
	}
	lI = gN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lI
	if lI != 0 {
		H = ep
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = ep
	goto af
a4:
	lH = m.Env.PySequence_List(m, U)
	a = m.M
	if lH != 0 {
		goto e3
	}
	bs = 0
	aZ = bs
	a0 = bL
	a1 = cP
	a2 = bs
	a3 = bs
	a4 = bs
	a5 = bs
	a6 = bs
	a7 = bs
	a8 = bs
	a9 = G
	ba = U
	bb = E
	goto c
eW:
	lG = lF + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	gN = lG
	ep = U
	goto a8
e3:
	za = *(*int32)(unsafe.Add(a, uint32(U)))
	gN = za
	ep = lH
	goto a8
eX:
	ze = m.Env.PyObject_GetAttr(m, c, lJ)
	a = m.M
	N = ze
	goto eY
ag:
	bA = 0
	aZ = bA
	a0 = hW
	a1 = hX
	a2 = bA
	a3 = bA
	a4 = bA
	a5 = bA
	a6 = bA
	a7 = bA
	a8 = H
	a9 = G
	ba = bA
	bb = E
	goto c
eZ:
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if lL <= lM {
		lN = lM
		goto e0
	}
	bt = 0
	W = bt
	X = D
	Y = d
	Z = e
	aa = j
	ab = lL
	ac = k
	ad = cP
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = bt
	av = bt
	aw = bt
	ax = bt
	ay = bt
	az = bt
	aA = H
	aB = G
	aC = bt
	aD = E
	aE = N
	aF = T
	aG = J
	goto b
a7:
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
	aI = gP
	goto h
e1:
	if 1073741823 < bM {
		aI = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	if bM == 1073741823 {
		aI = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		aI = N
		goto h
	}
	gP = N
	goto a7
e2:
	lQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lQ {
		goto a9
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lR
	if lR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a9:
	zk = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[86])))
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(zl)+72))
	if lT == 0 {
		goto e4
	}
	zm = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, c, lS)
	a = m.M
	O = zm
e5:
	dR = 0
	if O != 0 {
		goto e6
	}
	hW = dR
	hX = 1635
	goto ag
e4:
	zn = m.Env.PyObject_GetAttr(m, c, lS)
	a = m.M
	O = zn
	goto e5
e6:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[79])))
	aJ = Fn6228(m, zp)
	a = m.M
	if aJ == 0 {
		qC = dR
		goto ba
	}
	zq = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[87])))
	zr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if lV == 0 {
		goto e7
	}
	zs = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, c, lU)
	a = m.M
	bv = zs
e8:
	if bv != 0 {
		goto e9
	}
	cQ = 0
	aZ = cQ
	a0 = dR
	a1 = 1637
	a2 = cQ
	a3 = cQ
	a4 = cQ
	a5 = cQ
	a6 = aJ
	a7 = cQ
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
ba:
	bT = 0
	aZ = bT
	a0 = qC
	a1 = 1636
	a2 = bT
	a3 = bT
	a4 = bT
	a5 = bT
	a6 = bT
	a7 = bT
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
e7:
	zt = m.Env.PyObject_GetAttr(m, c, lU)
	a = m.M
	bv = zt
	goto e8
e9:
	zu = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[81])))
	zv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(zv)+72))
	if lX == 0 {
		goto fa
	}
	zw = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l2, lW)
	a = m.M
	bh = zw
fb:
	if bh != 0 {
		goto fc
	}
	gQ = 0
	l9 = gQ
	ma = 1638
	mb = gQ
	mc = gQ
fd:
	md = 0
	aZ = l9
	a0 = dR
	a1 = ma
	a2 = mb
	a3 = mc
	a4 = md
	a5 = bv
	a6 = aJ
	a7 = md
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
fa:
	zx = m.Env.PyObject_GetAttr(m, l2, lW)
	a = m.M
	bh = zx
	goto fb
fe:
	zG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	zH = m.G32
	if zG == zH {
		goto ff
	}
	gT = 0
	mi = b + 16 | 4
	dS = aJ
	mj = -2147483645
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	aK = Fn6235(m, dS, mi, mj, 0)
	a = m.M
	Fn6160(m, gT)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mk {
		goto bb
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ml
	if ml != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bb:
	mm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mm {
		goto bc
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mn
	if mn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	mo = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mo {
		goto bd
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mp
	if mp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bd:
	mq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mq {
		goto be
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mr
	if mr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
be:
	cS = 0
	if aK == cS {
		qC = cS
		goto ba
	}
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[79])))
	aL = Fn6228(m, zJ)
	a = m.M
	if aL == 0 {
		qn = cS
		goto bf
	}
	zK = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[88])))
	zL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if mt == 0 {
		goto fh
	}
	zM = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, c, ms)
	a = m.M
	bw = zM
fi:
	if bw != 0 {
		goto fj
	}
	mu = 0
	qo = mu
	qp = cS
	qq = 1642
	qr = mu
	qs = aL
fk:
	qt = 0
	qu = qo
	qv = qp
	qw = qq
	qx = qr
	qy = qs
	qz = qt
	qA = qt
fl:
	qB = 0
	W = qu
	X = D
	Y = d
	Z = e
	aa = j
	ab = qv
	ac = k
	ad = qw
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = qx
	av = qy
	aw = qz
	ax = qA
	ay = qB
	az = qB
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fc:
	zy = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[87])))
	zz = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(zz)+72))
	if lZ == 0 {
		goto fm
	}
	zA = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, bh, lY)
	a = m.M
	bO = zA
fn:
	if bO != 0 {
		goto fo
	}
	eq = 0
	aZ = eq
	a0 = dR
	a1 = 1638
	a2 = eq
	a3 = eq
	a4 = bh
	a5 = bv
	a6 = aJ
	a7 = eq
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
fm:
	zB = m.Env.PyObject_GetAttr(m, bh, lY)
	a = m.M
	bO = zB
	goto fn
fo:
	l4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < l4 {
		goto bg
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = l5
	if l5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bg:
	zC = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[87])))
	zD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(zD)+72))
	if l7 == 0 {
		goto fp
	}
	zE = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, l2, l6)
	a = m.M
	cR = zE
fq:
	if cR != 0 {
		goto fe
	}
	l8 = 0
	l9 = l8
	ma = 1639
	mb = l8
	mc = bO
	goto fd
fp:
	zF = m.Env.PyObject_GetAttr(m, l2, l6)
	a = m.M
	cR = zF
	goto fq
ff:
	gR = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	me = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < me {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = me + 1
fr:
	mf = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < mf {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = mf + 1
fs:
	mg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mg {
		goto bh
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mh
	if mh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	gT = gS
	mi = b + 16
	dS = gR
	mj = 4
	goto fg
bf:
	hV = 0
	qo = hV
	qp = qn
	qq = 1641
	qr = hV
	qs = hV
	goto fk
fh:
	zN = m.Env.PyObject_GetAttr(m, c, ms)
	a = m.M
	bw = zN
	goto fi
fj:
	zO = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[81])))
	zP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mw == 0 {
		goto ft
	}
	zQ = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, l2, mv)
	a = m.M
	bi = zQ
fu:
	if bi != 0 {
		goto fv
	}
	mx = 0
	mE = mx
	mF = 1643
	mG = mx
fw:
	qu = mE
	qv = cS
	qw = mF
	qx = mG
	qy = aL
	qz = 0
	qA = bw
	goto fl
ft:
	zR = m.Env.PyObject_GetAttr(m, l2, mv)
	a = m.M
	bi = zR
	goto fu
fx:
	z0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z1 = m.G32
	if z0 == z1 {
		goto fy
	}
	gW = 0
	mL = b + 16 | 4
	dT = aL
	mM = -2147483645
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	bj = Fn6235(m, dT, mL, mM, 0)
	a = m.M
	Fn6160(m, gW)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mN {
		goto bi
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mO
	if mO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bi:
	mP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mP {
		goto bj
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mQ
	if mQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	mR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mR {
		goto bk
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mS
	if mS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bk:
	mT = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mT {
		goto bl
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mU
	if mU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bl:
	cU = 0
	if bj == cU {
		qn = cU
		goto bf
	}
	z2 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[89])))
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if mW == 0 {
		goto fA
	}
	z4 = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, c, mV)
	a = m.M
	aW = z4
fB:
	if aW != 0 {
		goto fC
	}
	gX = 0
	qi = gX
	qj = cU
	qk = 1646
	ql = gX
	qm = gX
fD:
	hU = 0
	W = qi
	X = D
	Y = d
	Z = e
	aa = j
	ab = qj
	ac = k
	ad = qk
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = ql
	av = qm
	aw = hU
	ax = hU
	ay = bj
	az = hU
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fv:
	zS = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[88])))
	zT = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(zT)+72))
	if mz == 0 {
		goto fE
	}
	zU = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bi, my)
	a = m.M
	bP = zU
fF:
	if bP != 0 {
		goto fG
	}
	er = 0
	W = er
	X = D
	Y = d
	Z = e
	aa = j
	ab = cS
	ac = k
	ad = 1643
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = er
	av = aL
	aw = er
	ax = bw
	ay = er
	az = bi
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fE:
	zV = m.Env.PyObject_GetAttr(m, bi, my)
	a = m.M
	bP = zV
	goto fF
fG:
	mA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mA {
		goto bm
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mB
	if mB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bm:
	zW = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[88])))
	zX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(zX)+72))
	if mD == 0 {
		goto fH
	}
	zY = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, l2, mC)
	a = m.M
	cT = zY
fI:
	if cT != 0 {
		goto fx
	}
	mE = 0
	mF = 1644
	mG = bP
	goto fw
fH:
	zZ = m.Env.PyObject_GetAttr(m, l2, mC)
	a = m.M
	cT = zZ
	goto fI
fy:
	gU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	mH = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < mH {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = mH + 1
fJ:
	mI = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < mI {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = mI + 1
fK:
	mJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mJ {
		goto bn
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mK
	if mK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bn:
	gW = gV
	mL = b + 16
	dT = gU
	mM = 4
	goto fz
fA:
	z5 = m.Env.PyObject_GetAttr(m, c, mV)
	a = m.M
	aW = z5
	goto fB
fC:
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[90])))
	aX = Fn6228(m, z7)
	a = m.M
	if aX == 0 {
		qg = cU
		goto bo
	}
	z8 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[91])))
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(z9)+72))
	if mY == 0 {
		goto fL
	}
	Aa = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, c, mX)
	a = m.M
	bQ = Aa
fM:
	if bQ != 0 {
		goto fN
	}
	es = 0
	W = es
	X = D
	Y = d
	Z = e
	aa = j
	ab = cU
	ac = k
	ad = 1648
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = es
	av = aW
	aw = es
	ax = aX
	ay = bj
	az = es
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
bo:
	qh = 0
	qi = qh
	qj = qg
	qk = 1647
	ql = qh
	qm = aW
	goto fD
fL:
	Ab = m.Env.PyObject_GetAttr(m, c, mX)
	a = m.M
	bQ = Ab
	goto fM
fN:
	Ac = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[91])))
	Ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(Ad)+72))
	if m0 == 0 {
		goto fO
	}
	Ae = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, l2, mZ)
	a = m.M
	cV = Ae
fP:
	if cV != 0 {
		goto fQ
	}
	gY = 0
	W = gY
	X = D
	Y = d
	Z = e
	aa = j
	ab = cU
	ac = k
	ad = 1648
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = gY
	av = aW
	aw = bQ
	ax = aX
	ay = bj
	az = gY
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fO:
	Af = m.Env.PyObject_GetAttr(m, l2, mZ)
	a = m.M
	cV = Af
	goto fP
fQ:
	Ag = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Ah = m.G32
	if Ag == Ah {
		goto fR
	}
	g1 = 0
	m5 = b + 20
	m6 = -2147483646
	dU = aX
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	cW = Fn6235(m, dU, m5, m6, 0)
	a = m.M
	Fn6160(m, g1)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < m7 {
		goto bp
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m8
	if m8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bp:
	m9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < m9 {
		goto bq
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = na
	if na != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bq:
	nb = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nb {
		goto br
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nc
	if nc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
br:
	if cW != 0 {
		goto fT
	}
	qg = 0
	goto bo
fR:
	gZ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m1 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = m1 + 1
fU:
	m2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < m2 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = m2 + 1
fV:
	m3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < m3 {
		goto bs
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = m4
	if m4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bs:
	g1 = g0
	m5 = b + 16
	m6 = 3
	dU = gZ
	goto fS
fT:
	Ai = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Aj = m.G32
	if Ai == Aj {
		goto fW
	}
	et = 0
	nh = b + 16 | 4
	ni = -2147483645
	cX = J
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et
	Ak = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[92])))
	if bR != 0 {
		goto fY
	}
	om = et
	on = D
	oo = d
	op = e
	oq = j
	or = k
	os = g
	ot = f
	ou = h
	ov = i
	ow = l
	ox = p
	oy = n
	oz = s
	oA = v
	oB = x
	oC = y
	oD = z
	oE = B
	oF = C
	oG = F
	oH = I
	oI = aW
	oJ = bj
	oK = cW
	oL = H
	oM = G
	oN = O
	oO = E
	oP = aK
	oQ = T
	oR = cX
fZ:
	hm = om
	hn = on
	ho = oo
	hp = op
	hq = oq
	hr = 0
	hs = or
	ht = 1603
	hu = os
	hv = ot
	hw = ou
	hx = ov
	hy = ow
	hz = ox
	hA = oy
	hB = oz
	hC = oA
	hD = oB
	hE = oC
	hF = oD
	hG = oE
	hH = oF
	hI = oG
	hJ = oH
	hK = oI
	hL = oJ
	hM = oK
	hN = oL
	hO = oM
	hP = oN
	hQ = oO
	hR = oP
	hS = oQ
	hT = oR
f0:
	eD = 0
	if hT != 0 {
		W = hm
		X = hn
		Y = ho
		Z = hp
		aa = hq
		ab = hr
		ac = hs
		ad = ht
		ae = hu
		af = hv
		ag = hw
		ah = hx
		ai = hy
		aj = hz
		ak = hA
		al = hB
		am = hC
		an = hD
		ao = hE
		ap = hF
		aq = hG
		ar = hH
		as = hI
		at = hJ
		au = eD
		av = hK
		aw = eD
		ax = eD
		ay = hL
		az = hM
		aA = hN
		aB = hO
		aC = hP
		aD = hQ
		aE = hR
		aF = hS
		aG = hT
		goto b
	}
	qf = 0
	c1 = hm
	c2 = hn
	c3 = ho
	c4 = hp
	c5 = w
	c6 = hq
	c7 = hr
	c8 = hs
	c9 = ht
	da = hu
	db = hv
	dc = hw
	dd = hx
	de = hy
	df = hz
	dg = hA
	dh = hB
	di = hC
	dj = hD
	dk = hE
	dl = hF
	dm = hG
	dn = hH
	do = hI
	dp = hJ
	dq = eD
	dr = hK
	ds = qf
	dt = qf
	du = hL
	dv = hM
	dw = hN
	dx = hO
	dy = hP
	dz = hQ
	dA = hR
	dB = hS
	goto l
fW:
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nd {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = nd + 1
f1:
	ne = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ne {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = ne + 1
f2:
	nf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nf {
		goto bt
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ng
	if ng != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bt:
	et = g3
	nh = b + 16
	ni = 4
	cX = g2
	goto fX
bu:
	aN = c
	aO = w
	aP = 0
	aQ = 1653
	goto a
f3:
	oS = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < oS {
		goto bv
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = oT
	if oT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bv:
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[93])))
	bx = Fn6228(m, Am)
	a = m.M
	if bx == 0 {
		goto bu
	}
	An = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[94])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(Ao)+72))
	if oV == 0 {
		goto f4
	}
	Ap = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, bx, oU)
	a = m.M
	bk = Ap
f5:
	if bk != 0 {
		goto f6
	}
	ev = 0
	gi = c
	gj = w
	gk = ev
	gl = 1653
	gm = ev
	gn = ev
	gp = ev
	gq = bx
	goto ao
fY:
	nj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nj {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = nj + 1
f7:
	eu = m.Env.PyObject_Vectorcall(m, cX, nh, ni, bR)
	a = m.M
	Fn6160(m, et)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nk {
		goto bw
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nl
	if nl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bw:
	nm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nm {
		goto bx
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nn
	if nn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bx:
	no = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < no {
		goto by
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = np
	if np != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
by:
	nq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nq {
		goto bz
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nr
	if nr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bz:
	ns = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ns {
		goto bA
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nt
	if nt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bA:
	nu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nu {
		goto bB
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nv
	if nv != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	nw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nw {
		goto bC
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nx
	if nx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bC:
	ny = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ny {
		goto bD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nz
	if nz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bD:
	nA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nA {
		goto bE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nB
	if nB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bE:
	nC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nC {
		goto bF
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nD
	if nD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	nE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nE {
		goto bG
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nF
	if nF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bG:
	nG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nG {
		goto bH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nH
	if nH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bH:
	nI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nI {
		goto bI
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nJ
	if nJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bI:
	nK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bJ:
	nM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nM {
		goto bK
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nN
	if nN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bK:
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto bL
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bL:
	nQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nQ {
		goto bM
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nR
	if nR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	nS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nS {
		goto bN
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nT
	if nT != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bN:
	nU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nU {
		goto bO
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nV
	if nV != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bO:
	nW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nW {
		goto bP
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nX
	if nX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bP:
	nY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nY {
		goto bQ
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nZ
	if nZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	n0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n0 {
		goto bR
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = n1
	if n1 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bR:
	n2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n2 {
		goto bS
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n3
	if n3 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bS:
	n4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < n4 {
		goto bT
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = n5
	if n5 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	n6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n6 {
		goto bU
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n7
	if n7 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bU:
	n8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n8 {
		goto bV
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n9
	if n9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bV:
	oa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bW:
	oc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oc {
		goto bX
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = od
	if od != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bX:
	oe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bY:
	og = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < og {
		goto bZ
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oh
	if oh != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bZ:
	oi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oi {
		goto b0
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oj
	if oj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b0:
	ok = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ok {
		goto b1
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ol
	if ol != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b1:
	if eu != 0 {
		goto f3
	}
	t = 0
	om = t
	on = t
	oo = t
	op = t
	oq = t
	or = t
	os = t
	ot = t
	ou = t
	ov = t
	ow = t
	ox = t
	oy = t
	oz = t
	oA = t
	oB = t
	oC = t
	oD = t
	oE = t
	oF = t
	oG = t
	oH = t
	oI = t
	oJ = t
	oK = t
	oL = t
	oM = t
	oN = t
	oO = t
	oP = t
	oQ = t
	oR = t
	goto fZ
f4:
	Aq = m.Env.PyObject_GetAttr(m, bx, oU)
	a = m.M
	bk = Aq
	goto f5
f6:
	oW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oW {
		goto b2
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oX
	if oX != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b2:
	Ar = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	As = m.G32
	if Ar == As {
		goto f8
	}
	o2 = b + 20
	o3 = -2147483647
	dV = bk
	g6 = 0
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g6
	aY = Fn6235(m, dV, o2, o3, 0)
	a = m.M
	Fn6160(m, g6)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
b3:
	if aY == 0 {
		goto bu
	}
	o6 = 1655
	o7 = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[95])))
	aM = Fn6228(m, Au)
	a = m.M
	if aM == o7 {
		goto b4
	}
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[96])))
	bl = Fn6228(m, Aw)
	a = m.M
	if bl != 0 {
		goto ga
	}
	pl = 0
gb:
	ey = aM
	ez = pl
	eA = 0
	eB = 1656
ah:
	pW = ey
	pX = ez
	pY = eA
	pZ = 0
	p0 = eB
gc:
	d0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	Fn6160(m, pZ)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, pW)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, pX)
	a = m.M
	Fn6160(m, pY)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6160(m, u)
	a = m.M
	Fn6760(m, d0, b+160, b+156, b+152)
	a = m.M
	Fn6697(m, d0, b+172, b+168, b+164)
	a = m.M
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[93])))
	bz = Fn6228(m, AU)
	a = m.M
	if bz == u {
		hl = o7
		goto b5
	}
	AV = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[97])))
	AW = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(AW)+72))
	if p2 == 0 {
		goto gd
	}
	AX = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, bz, p1)
	a = m.M
	bn = AX
ge:
	if bn != 0 {
		goto gf
	}
	hl = bz
b5:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6707(m, d0, A7, A8, A9)
	a = m.M
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, Ba)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6160(m, Bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6160(m, Bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	hm = o
	hn = o
	ho = o
	hp = o
	hq = o
	hr = aY
	hs = o
	ht = 1660
	hu = o
	hv = o
	hw = o
	hx = o
	hy = o
	hz = o
	hA = o
	hB = o
	hC = o
	hD = o
	hE = o
	hF = o
	hG = o
	hH = o
	hI = o
	hJ = o
	hK = o
	hL = o
	hM = o
	hN = o
	hO = o
	hP = o
	hQ = o
	hR = o
	hS = o
	hT = hl
	goto f0
f8:
	g4 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < oY {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = oY + 1
gg:
	oZ = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < oZ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = oZ + 1
gh:
	o0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o0 {
		goto b6
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o1
	if o1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b6:
	o2 = b + 16
	o3 = 2
	dV = g4
	g6 = g5
	goto f9
gi:
	AH = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[98])))
	AI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(AI)+76))
	if pB == 0 {
		goto gj
	}
	AJ = m.T0[pB].(func(*base.Module, int32, int32, int32) int32)(m, w, pA, bS)
	a = m.M
	pC = AJ
gk:
	pD = 0
	if pD <= pC {
		goto gl
	}
	pE = 0
	pW = pE
	pX = pD
	pY = pE
	pZ = bS
	p0 = o6
	goto gc
b4:
	he = 0
	ey = he
	ez = he
	eA = he
	eB = o6
	goto ah
gm:
	AB = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[91])))
	AC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if pn == 0 {
		goto gn
	}
	AD = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, w, pm)
	a = m.M
	cZ = AD
gp:
	if cZ != 0 {
		goto gq
	}
	ey = aM
	ez = pk
	eA = cY
	eB = 1657
	goto ah
ga:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o8 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o8 + 1
gr:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o9 = -2147483647
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[99])))
	dW = m.Env.PyObject_VectorcallMethod(m, Ay, b+16, o9, g7)
	a = m.M
	Fn6160(m, l1)
	a = m.M
	if dW == 0 {
		ey = aM
		ez = bl
		eA = g7
		eB = 1656
		goto ah
	}
	Az = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	AA = m.G32
	if Az == AA {
		goto gs
	}
	dX = bl
	pe = b + 20
	ha = 0
	pf = o9
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	cY = Fn6235(m, dX, pe, pf, 0)
	a = m.M
	Fn6160(m, ha)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pg {
		goto b7
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ph
	if ph != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
b7:
	pi = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < pi {
		goto b8
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pj
	if pj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
b8:
	pk = 0
	if cY != 0 {
		goto gm
	}
	pl = pk
	goto gb
gs:
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pa {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = pa + 1
gu:
	pb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pb {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pb + 1
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pc {
		goto b9
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pd
	if pd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b9:
	dX = g8
	pe = b + 16
	ha = g9
	pf = 2
	goto gt
gn:
	AE = m.Env.PyObject_GetAttr(m, w, pm)
	a = m.M
	cZ = AE
	goto gp
gq:
	AF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	AG = m.G32
	if AF == AG {
		goto gw
	}
	dY = aM
	hd = 0
	ps = b + 20
	pt = -2147483646
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY
	bS = Fn6235(m, dY, ps, pt, 0)
	a = m.M
	Fn6160(m, hd)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pu {
		goto ca
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pv
	if pv != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ca:
	pw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pw {
		goto cb
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = px
	if px != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cb:
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto cc
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pz
	if pz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cc:
	if bS != 0 {
		goto gi
	}
	goto b4
gw:
	hb = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	po = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < po {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = po + 1
gy:
	pp = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pp {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pp + 1
gz:
	pq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pq {
		goto cd
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pr
	if pr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cd:
	dY = hb
	hd = hc
	ps = b + 16
	pt = 3
	goto gx
gj:
	AK = m.Env.PyObject_SetAttr(m, w, pA, bS)
	a = m.M
	pC = AK
	goto gk
gl:
	pF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pF {
		goto ce
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pG
	if pG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ce:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[93])))
	by = Fn6228(m, AM)
	a = m.M
	if by == 0 {
		aN = c
		aO = w
		aP = aY
		aQ = 1660
		goto a
	}
	AN = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[97])))
	AO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(AO)+72))
	if pI == 0 {
		goto gA
	}
	AP = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, by, pH)
	a = m.M
	bm = AP
gB:
	if bm != 0 {
		goto gC
	}
	ew = 0
	f9 = c
	ga = w
	gb = aY
	gc = 1660
	gd = ew
	ge = ew
	gf = ew
	gg = ew
	gh = by
	goto ap
gA:
	AQ = m.Env.PyObject_GetAttr(m, by, pH)
	a = m.M
	bm = AQ
	goto gB
gC:
	pJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pJ {
		goto cf
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pK
	if pK != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cf:
	AR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	AS = m.G32
	if AR == AS {
		goto gD
	}
	hh = 0
	pP = -2147483647
	dZ = bm
	pQ = b + 20
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	ex = Fn6235(m, dZ, pQ, pP, 0)
	a = m.M
	Fn6160(m, hh)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pR {
		goto cg
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pS
	if pS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cg:
	if ex != 0 {
		goto gF
	}
	aN = c
	aO = w
	aP = aY
	aQ = 1660
	goto a
gD:
	hf = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	pL = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pL {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = pL + 1
gG:
	pM = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pM {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = pM + 1
gH:
	pN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pN {
		goto ch
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pO
	if pO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ch:
	hh = hg
	pP = 2
	dZ = hf
	pQ = b + 16
	goto gE
gF:
	pT = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < pT {
		goto ci
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = pU
	if pU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(pV <= 1073741823) {
		iq = w
		dC = c
		dD = w
		dE = aY
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = pV + 1
	iq = w
	dC = c
	dD = w
	dE = aY
	goto am
gd:
	AY = m.Env.PyObject_GetAttr(m, bz, p1)
	a = m.M
	bn = AY
	goto ge
gf:
	p3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p3 {
		goto cj
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p4
	if p4 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cj:
	AZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	A0 = m.G32
	if AZ == A0 {
		goto gI
	}
	hk = 0
	d1 = bn
	p9 = b + 20
	qa = -2147483647
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hk
	eC = Fn6235(m, d1, p9, qa, 0)
	a = m.M
	Fn6160(m, hk)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qb {
		goto ck
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qc
	if qc != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ck:
	if eC != 0 {
		goto gK
	}
	hl = 0
	goto b5
gI:
	hi = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < p5 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = p5 + 1
gL:
	p6 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < p6 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = p6 + 1
gM:
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cl
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cl:
	hk = hj
	d1 = hi
	p9 = b + 16
	qa = 2
	goto gJ
gK:
	qd = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < qd {
		goto cm
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = qe
	if qe != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cm:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6707(m, d0, A1, A2, A3)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6286(m, d0, A4, A5, A6)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	aN = c
	aO = w
	aP = aY
	aQ = p0
	goto a
}
func Fn12486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aY, n8, b, fi, n9, oa, fj, fk, bH, fl, ob, fm, cG, fn, fo, bI int32
	var oc, od, oe, of, dF, fp, fq, fr, og, oh, oi, cH, fs, cI, ft, I int32
	var cJ, oj, dG, cK, dH, Q, ok, ol, fu, fv, g, c, bJ, f, aZ, fw int32
	var om, on, a0, dI, fx, fy, fz, oo, op, oq, or, os, ot, ou, ov, fA int32
	var fB, ow, ar, bK, fC, dJ, ox, oy, bL, oz, ad, fD, fE, fF, fG, as int32
	var fH, oA, oB, oC, oD, oE, fI, fJ, fK, oF, oG, a1, dK, fL, fM, fN int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, fO, fP, oP, a2, a3, oQ, oR, bM int32
	var bN, fQ, fR, dL, dM, fS, fT, ae, cL, at, cM, N, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, oS, oT, E, f3, dN, f4, f5, f6, cN, f7, f8 int32
	var f9, oU, oV, a4, dO, ga, gb, gc, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var gd, ge, o4, au, bO, gf, dP, o5, o6, bP, o7, dQ, gg, gh, gi, gj int32
	var gk, gl, F, A, o8, gm, o9, pa, pb, pc, bQ, dR, gn, gp, pd, pe int32
	var pf, pg, ph, pi, gq, gr, pj, pk, pl, pm, pn, gs, po, gt, pp, bR int32
	var gu, pq, gv, pr, gw, ps, pt, cO, cP, gx, gy, gz, gA, a5, bS, gB int32
	var gC, dS, gD, gE, gF, gG, gH, gI, gJ, a6, gK, pu, pv, a7, dT, gL int32
	var gM, gN, pw, px, py, pz, pA, pB, pC, pD, gO, gP, pE, av, gQ, bT int32
	var gR, bU, cQ, gS, gT, pF, gU, pG, gV, pH, pI, h, bV, dU, dV, a8 int32
	var a9, x, ba, aw, pJ, dW, ax, pK, gW, dX, gX, dY, gY, pL, bb, X int32
	var Y, gZ, pM, pN, bc, bd, g0, g1, dZ, d0, g2, g3, cR, cS, ay, af int32
	var B, g4, g5, g6, g7, g8, pO, pP, g9, ha, cT, hb, pQ, hc, d1, hd int32
	var he, bW, d2, pR, pS, pT, pU, d3, hf, hg, pV, pW, pX, bX, hh, d4 int32
	var hi, d5, hj, hk, J, hl, hm, d6, pY, d7, R, hn, ho, hp, hq, pZ int32
	var hr, hs, p0, p1, p2, ht, hu, p3, p4, hv, hw, j, hx, hy, i, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, p5, p6, cU, cV, hI, hJ, hK, az int32
	var S, hL, cW, hM, hN, hO, cX, hP, hQ, hR, hS, hT, hU, p7, cY, aA int32
	var ag, p8, hV, p9, qa, qb, qc, qd, d8, hW, d9, hX, qe, hY, ea, hZ int32
	var qf, qg, eb, h0, Z, h1, h2, qh, ec, qi, bY, h3, h4, qj, qk, ql int32
	var h5, be, bf, h6, h7, ed, ee, h8, h9, aB, ah, cZ, c0, bZ, ia, ib int32
	var ic, id, ef, ie, ig, ih, qm, qn, bg, eg, ii, ij, ik, qo, qp, qq int32
	var qr, qs, qt, qu, qv, il, im, qw, aC, in, io, eh, qx, qy, b0, qz int32
	var T, ip, iq, ei, ir, is, it, iu, aD, iv, qA, qB, qC, qD, qE, iw int32
	var ix, iy, qF, qG, bh, ej, iz, iA, iB, qH, qI, qJ, qK, qL, qM, qN int32
	var qO, iC, iD, qP, bi, bj, qQ, qR, b1, b2, iE, iF, ek, el, iG, iH int32
	var c1, aE, c2, ai, O, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, qS, qT int32
	var C, iR, em, iS, iT, iU, iV, iW, iX, iY, qU, qV, bk, en, iZ, i0 int32
	var i1, qW, qX, qY, qZ, q0, q1, q2, q3, i2, i3, q4, aF, b3, i4, eo int32
	var q5, q6, b4, q7, b5, i5, i6, i7, i8, i9, ja, D, d, jb, q8, q9 int32
	var bl, ep, jc, ra, rb, rc, rd, re, jd, je, jf, rf, rg, rh, ri, rj int32
	var rk, rl, rm, jg, jh, rn, aG, e, ji, jj, ro, jk, rp, rq, rr, rs int32
	var b6, eq, jl, jm, rt, jn, ru, rv, rw, rx, ry, jo, rz, jp, rA, b7 int32
	var jq, rB, jr, rC, js, rD, rE, rF, b8, er, jt, ju, rG, jv, rH, rI int32
	var rJ, rK, rL, jw, rM, jx, rN, b9, jy, rO, jz, rP, rQ, rR, jA, rS int32
	var rT, jB, es, rU, jC, jD, rV, rW, rX, rY, rZ, r0, r1, r2, jE, jF int32
	var r3, P, jG, jH, aH, r4, et, aI, r5, jI, eu, jJ, ev, jK, r6, aJ int32
	var K, G, jL, jM, jN, jO, r7, r8, r9, sa, aj, jP, ak, jQ, jR, jS int32
	var jT, sb, sc, bm, ew, jU, jV, jW, sd, se, sf, sg, sh, si, sj, sk int32
	var jX, jY, sl, aK, y, jZ, j0, j1, j2, j3, j4, j5, sm, sn, so, sp int32
	var al, j6, j7, j8, j9, ka, kb, sq, sr, bn, ex, kc, kd, ke, ss, st int32
	var su, sv, sw, sx, sy, sz, kf, kg, sA, bo, bp, sB, sC, sD, bq, ca int32
	var kh, ki, ey, ez, kj, kk, am, c3, aL, c4, U, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, sE, sF, eA, ku, eB, kv, kw, kx, ky, kz, z, kA int32
	var sG, sH, br, eC, kB, kC, kD, sI, sJ, sK, sL, sM, sN, sO, sP, kE int32
	var kF, sQ, aM, kG, kH, eD, sR, kI, sS, cb, sT, cc, kJ, kK, eE, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, sU, sV, sW, sX, sY, eF, H int32
	var aa, L, c5, kV, kW, kX, kY, kZ, c6, k0, k1, k2, c7, k3, k4, k5 int32
	var cd, sZ, aN, an, s0, k6, s1, s2, s3, s4, s5, eG, k7, eH, k8, s6 int32
	var k9, eI, la, s7, s8, eJ, s9, c8, lb, c9, lc, ld, le, da, lf, lg int32
	var lh, li, lj, lk, db, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, ao int32
	var k, ta, lv, eK, tb, tc, td, te, ce, eL, lw, lx, tf, ly, tg, th int32
	var ti, tj, tk, lz, tl, lA, tm, cf, lB, tn, lC, dc, eM, to, tp, ab int32
	var cg, tq, tr, bs, ch, lD, lE, eN, eO, lF, lG, aO, dd, ci, de, ts int32
	var tt, cj, lH, lI, eP, df, lJ, lK, bt, bu, dg, tu, tv, ap, lL, tw int32
	var tx, ck, ty, tz, tA, tB, bv, cl, lM, lN, eQ, eR, lO, lP, aP, cm int32
	var dh, di, tC, tD, bw, lQ, lR, lS, lT, eS, lU, lV, lW, lX, eT, tE int32
	var lY, tF, tG, bx, by, lZ, l5, eU, eV, l6, l7, aQ, cn, dj, dk, l8 int32
	var l9, ma, mb, mc, md, bz, dl, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var eW, eX, V, mn, tH, dm, mo, tI, mp, mq, tJ, tK, eY, bA, tL, tM int32
	var eZ, e0, mr, ms, mt, mu, co, bB, mv, mw, tN, tO, cp, mx, my, mz int32
	var mA, mB, mC, cq, tP, mD, mE, W, cr, dn, mF, mG, mH, ac, mI, tQ int32
	var mJ, mK, mL, e1, mM, cs, mN, e2, mO, ct, mP, cu, mQ, mR, mS, do int32
	var mT, mU, mV, mW, mX, mY, bC, dp, dq, tR, tS, dr, mZ, m0, m1, m2 int32
	var m3, m4, e3, cv, m5, ds, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, cw, l, n, o, p int32
	var q, r, s, t, u, v, w, ng, nh, ni, ff, tT, nj, nk, tU, tV int32
	var tW, bD, bE, aq, aR, dt, du, fg, bF, bG, dv, dw, dx, dy, dz, dA int32
	var nl, nm, dB, nn, no, dC, np, nq, nr, ns, nt, nu, nv, fh, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, nw, nx, dD, dE, aS, aT, aU, aV, aW int32
	var aX, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var tX, tY, nK, nL, tZ, t0, nM, nN, t1, t2, nO, nP, t3, t4, nQ, nR int64
	var t5, t6, nS, nT, t7, t8, nU, nV, t9, ua, nW, nX, ub, uc, nY, nZ int64
	var ud, ue, n0, n1, uf, ug, n2, n3, uh, ui, n4, n5, uj, uk, n6, n7 int64
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = of, oi, oE, pi, pU, pX, p2, qE, re, sY, tS, tW
	aY = 0
	n8 = m.G0
	b = n8 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n9 = m.G13
	if fi == n9 {
		goto cy
	}
	oa = m.G11
	if fi != oa {
		goto cz
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fj != 2 {
		bI = fj
		goto a1
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fl {
		fm = fk
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fl + 1
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fm = ob
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	cG = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fn {
		g = cG
		c = bH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fn + 1
	g = cG
	c = bH
u:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bJ
	f = m.Env.PyList_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	if f != 0 {
		goto cB
	}
	aZ = 0
	l = b
	n = c
	o = g
	p = 223
	q = bJ
	r = aZ
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = aZ
a:
	aR = l
	dt = n
	du = o
	fg = p
	bF = q
	bG = r
	dv = s
	dw = t
	dx = u
	dy = v
	dz = w
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(aR)+220))
	if dA == 0 {
		goto E
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nl {
		goto E
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nm
	if nm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(aR)+216))
	if dB == 0 {
		goto F
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nn {
		goto F
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = no
	if no != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(aR)+212))
	if dC == 0 {
		goto G
	}
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < np {
		goto G
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nq
	if nq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nr {
		goto H
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ns
	if ns != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bF == 0 {
		goto I
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nt {
		goto I
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nu
	if nu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	nv = m.G1
	Fn12379(m, nv+4631, fg, nv+2383)
	a = m.M
	fh = 0
	if dt == fh {
		dD = fh
		dE = aR
		aS = du
		aT = dv
		aU = dw
		aV = dx
		aW = dy
		aX = dz
		goto J
	}
	cx = fh
	cy = aR
	cz = dt
	cA = du
	cB = dv
	cC = dw
	cD = dx
	cE = dy
	cF = dz
a3:
	nw = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nw {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nx
	if nx != 0 {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	dD = cx
	dE = cy
	aS = cA
	aT = cB
	aU = cC
	aV = cD
	aW = cE
	aX = cF
J:
	if aS == 0 {
		goto K
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ny {
		goto K
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nz
	if nz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	nA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nA {
		goto L
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nB
	if nB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aW == 0 {
		goto M
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto M
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	if aV == 0 {
		goto N
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nE {
		goto N
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nF
	if nF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nG {
		goto O
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nH
	if nH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aT == 0 {
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nI {
		goto P
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nJ
	if nJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	m.G0 = dE + 224
	return dD
e:
	aq = 0
	aR = b
	dt = aq
	du = bD
	fg = bE
	bF = aq
	bG = aq
	dv = aq
	dw = aq
	dx = aq
	dy = aq
	dz = aq
	goto a2
a4:
	nh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nh {
		goto a5
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ni
	if ni != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ff
	tT = Fn12469(m)
	a = m.M
	if tT != 0 {
		bD = ff
		bE = cJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ng
	nj = m.G1
	if cK != 0 {
		goto cC
	}
	nk = 29282
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nj + nk
	tU = m.G34
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_Format(m, tV, nj+55781, b+160)
	a = m.M
	bD = ff
	bE = cJ
	goto e
cz:
	I = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = I
	cJ = 222
	if I != 0 {
		goto cE
	}
	bD = 0
	bE = cJ
	goto e
cF:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fs {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fs + 1
cG:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ft {
		g = cI
		c = cH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft + 1
	g = cI
	c = cH
	goto u
a1:
	if bI < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oc = m.G1
	od = m.G34
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+107006, b+128)
	a = m.M
	bD = 0
	bE = 222
	goto e
cy:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fo == 2 {
		goto cF
	}
	bI = fo
	goto a1
cH:
	dF = 0
	fp = 222
	if bI < dF {
		bD = dF
		bE = fp
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	fq = m.G1
	if bI != 0 {
		goto cI
	}
	fr = 29282
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fq + fr
	og = m.G34
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, fq+55781, b+144)
	a = m.M
	bD = dF
	bE = fp
	goto e
cI:
	fr = 107542
	goto cJ
cE:
	oj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	cK = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cK
	if cK == 0 {
		ng = 0
		goto a4
	}
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dH
	if dH == 0 {
		ng = 1
		goto a4
	}
	Q = 0
	ok = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ol = Fn12470(m, ok)
	a = m.M
	if ol < Q {
		aR = b
		dt = Q
		du = Q
		fg = cJ
		bF = Q
		bG = Q
		dv = Q
		dw = Q
		dx = Q
		dy = Q
		dz = Q
		goto a2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fu {
		goto a6
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fv
	if fv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g = dH
	c = cK
	goto u
cB:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	om = m.G27
	on = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[100])))
	if fw != om {
		goto cK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dI&1 == 0 {
		goto cL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a0
	bK = a0
cN:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if dJ == 0 {
		goto a7
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if ox == 0 {
		goto a7
	}
	oy = m.G5
	bL = m.Env.PySlice_New(m, g, bK, oy)
	a = m.M
	if bL == 0 {
		goto a8
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ad = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto a9
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fE
	if fE != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ad
	if ad == 0 {
		fe = bJ
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fF {
		goto ba
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fG
	if fG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as
	fH = m.Env.PySequence_Contains(m, l4, ad)
	a = m.M
	if as <= fH {
		goto cO
	}
	e9 = g
	fa = 225
	fb = 0
	fc = as
bb:
	fd = 0
	l = b
	n = c
	o = e9
	p = fa
	q = fb
	r = fc
	s = fd
	t = fd
	u = fd
	v = ad
	w = f
	goto a
Q:
	cw = 0
	l = b
	n = c
	o = g
	p = 224
	q = fe
	r = cw
	s = cw
	t = cw
	u = cw
	v = cw
	w = f
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ar
	if ar == 0 {
		fe = bJ
		goto Q
	}
	bK = ar
	goto cN
cP:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fy != 0 {
		goto cQ
	}
	fB = fA
cR:
	ow = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	ar = ow
	goto h
cK:
	ot = m.G25
	if fw != ot {
		goto cS
	}
	ul = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ou = m.Env.PyFloat_FromDouble(m, base.F64_add(ul, float64(1)))
	a = m.M
	ar = ou
	goto h
cL:
	fy = dI & 2
	fz = int32(uint32(dI) >> 3)
	if fz == 1 {
		goto cP
	}
	if fz != 2 {
		goto cT
	}
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nK = tX<<30 | tY
	if fy != 0 {
		goto cU
	}
	nL = nK
cV:
	oo = m.Env.PyLong_FromLongLong(m, nL+1)
	a = m.M
	ar = oo
	goto h
cT:
	op = m.G27
	oq = *(*int32)(unsafe.Add(a, uint32(op)+48))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.T0[or].(func(*base.Module, int32, int32) int32)(m, g, a0)
	a = m.M
	ar = os
	goto h
cU:
	nL = 0 - nK
	goto cV
cS:
	ov = m.Env.PyNumber_Add(m, g, a0)
	a = m.M
	ar = ov
	goto h
cQ:
	fB = 0 - fA
	goto cR
cO:
	if fH == 1 {
		goto cW
	}
	F = g
	A = ad
cX:
	o8 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[101])))
	if A == gm {
		goto R
	}
	o9 = m.G5
	if A == o9 {
		goto S
	}
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pb = m.G33
	if pa != pb {
		goto cY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if pc != 1 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dR = bQ & 32
	gn = int32(uint32(bQ)>>2) & 7
	if gn == 1 {
		goto cZ
	}
	if gn != 2 {
		goto c0
	}
	if dR == 0 {
		goto c1
	}
	if bQ&64 != 0 {
		goto c2
	}
	gp = 28
c3:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(A+gp))))
	bR = pd
v:
	if bR == 93 {
		goto R
	}
S:
	pF = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[102])))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gV == 0 {
		goto c4
	}
	pH = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, f, gU)
	a = m.M
	h = pH
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	if h != 0 {
		goto c6
	}
	nd = 233
	ne = 0
	nf = as
c7:
	e4 = 0
	l = b
	n = c
	o = F
	p = nd
	q = ne
	r = nf
	s = e4
	t = e4
	u = e4
	v = A
	w = f
	goto a
a8:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fI
	fe = fI
	goto Q
a7:
	oA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = oA
	oB = m.G1
	oC = m.G16
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+71878, b)
	a = m.M
	goto a8
T:
	e9 = e6
	fa = e7
	fb = e8
	fc = 0
	goto bb
U:
	e6 = E
	e7 = 227
	e8 = e5
	goto T
bc:
	nd = gS
	ne = gT
	nf = 0
	goto c7
R:
	pr = m.G5
	if l2 != pr {
		goto c8
	}
	a6 = f
c9:
	gK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pu = m.G27
	pv = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[100])))
	if gK != pu {
		goto da
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dT&1 == 0 {
		goto db
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gL + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a7
	gQ = a7
dd:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bT
	if bT == 0 {
		goto bd
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gR + 1
de:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = a6
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bU
	cx = bT
	cy = b
	cz = c
	cA = F
	cB = bU
	cC = bU
	cD = bU
	cE = A
	cF = a6
	goto a3
cY:
	gu = 0
	pq = m.Env.PyObject_RichCompare(m, A, gm, int32(2))
	a = m.M
	gv = Fn12471(m, pq)
	a = m.M
	if gu <= gv {
		goto df
	}
	gS = 229
	gT = gu
	goto bc
c0:
	if dR == 0 {
		goto dg
	}
	if bQ&64 != 0 {
		goto dh
	}
	gs = 28
di:
	gt = A + gs
dj:
	pp = *(*int32)(unsafe.Add(a, uint32(gt)))
	bR = pp
	goto v
c1:
	pm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(pm))))
	bR = pn
	goto v
cZ:
	if dR == 0 {
		goto dk
	}
	if bQ&64 != 0 {
		goto dl
	}
	gr = 28
dm:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(A+gr))))
	bR = pj
	goto v
be:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gq
	e5 = gq
	goto U
bf:
	pe = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pe
	pf = m.G1
	pg = m.G16
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, pf+71878, b+16)
	a = m.M
	goto be
cW:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fJ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fJ + 1
dn:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oF = m.G27
	oG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[100])))
	if fK != oF {
		goto do
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK&1 == 0 {
		goto dp
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fL {
		a3 = a1
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fL + 1
	a3 = a1
bg:
	oQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	oR = m.G32
	if oQ == oR {
		goto dq
	}
	ae = 0
	cL = -2147483646
	at = l3
	cM = b + 180
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	N = Fn12391(m, at, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = N
	if ae == 0 {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto W
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	fW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fW {
		goto bh
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX
	if fX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bh:
	fY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fY {
		goto bi
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fZ
	if fZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bi:
	f0 = 226
	if N != 0 {
		goto dr
	}
	e6 = g
	e7 = f0
	e8 = 0
	goto T
i:
	if a2 != 0 {
		a3 = a2
		goto bg
	}
	e9 = g
	fa = 226
	fb = l3
	fc = as
	goto bb
ds:
	fO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fM != 0 {
		goto dt
	}
	fP = fO
du:
	oP = m.Env.PyLong_FromLong(m, fP+1)
	a = m.M
	a2 = oP
	goto i
do:
	oM = m.G25
	if fK != oM {
		goto dv
	}
	um = *(*float64)(unsafe.Add(a, uint32(g)+8))
	oN = m.Env.PyFloat_FromDouble(m, base.F64_add(um, float64(1)))
	a = m.M
	a2 = oN
	goto i
dp:
	fM = dK & 2
	fN = int32(uint32(dK) >> 3)
	if fN == 1 {
		goto ds
	}
	if fN != 2 {
		goto dw
	}
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nM = tZ<<30 | t0
	if fM != 0 {
		goto dx
	}
	nN = nM
dy:
	oH = m.Env.PyLong_FromLongLong(m, nN+1)
	a = m.M
	a2 = oH
	goto i
dw:
	oI = m.G27
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	a2 = oL
	goto i
dx:
	nN = 0 - nM
	goto dy
dv:
	oO = m.Env.PyNumber_Add(m, g, a1)
	a = m.M
	a2 = oO
	goto i
dt:
	fP = 0 - fO
	goto du
dq:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fQ + 1
dz:
	fR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fR + 1
dA:
	dL = 3
	dM = b + 176
	fS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fS {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fT
	if fT != 0 {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	ae = bN
	cL = dL
	at = bM
	cM = dM
	goto V
dr:
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f1 + 1
dB:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f2
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	E = m.Env.PyObject_VectorcallMethod(m, oT, b+176, int32(-2147483647), f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	f3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f3 < 1073741824 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
X:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if E != 0 {
		goto dD
	}
	e6 = g
	e7 = f0
	e8 = cN
	goto T
dC:
	dN = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f5 = dN
dF:
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto X
dE:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4
	goto dF
dD:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto bj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bj:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G27
	oV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[100])))
	if f9 != oU {
		goto dG
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dO&1 == 0 {
		goto dH
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4
	bO = a4
dJ:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if dP == 0 {
		goto bf
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if o5 == 0 {
		goto bf
	}
	o6 = m.G5
	bP = m.Env.PySlice_New(m, E, bO, o6)
	a = m.M
	if bP == 0 {
		goto be
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto bk
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	if dQ == 0 {
		e5 = cN
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	F = E
	A = dQ
	goto cX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	if au == 0 {
		e5 = cN
		goto U
	}
	bO = au
	goto dJ
dK:
	gd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if gb != 0 {
		goto dL
	}
	ge = gd
dM:
	o4 = m.Env.PyLong_FromLong(m, ge+1)
	a = m.M
	au = o4
	goto j
dG:
	o1 = m.G25
	if f9 != o1 {
		goto dN
	}
	un = *(*float64)(unsafe.Add(a, uint32(E)+8))
	o2 = m.Env.PyFloat_FromDouble(m, base.F64_add(un, float64(1)))
	a = m.M
	au = o2
	goto j
dH:
	gb = dO & 2
	gc = int32(uint32(dO) >> 3)
	if gc == 1 {
		goto dK
	}
	if gc != 2 {
		goto dO
	}
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	nO = t1<<30 | t2
	if gb != 0 {
		goto dP
	}
	nP = nO
dQ:
	oW = m.Env.PyLong_FromLongLong(m, nP+1)
	a = m.M
	au = oW
	goto j
dO:
	oX = m.G27
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+48))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.T0[oZ].(func(*base.Module, int32, int32) int32)(m, E, a4)
	a = m.M
	au = o0
	goto j
dP:
	nP = 0 - nO
	goto dQ
dN:
	o3 = m.Env.PyNumber_Add(m, E, a4)
	a = m.M
	au = o3
	goto j
dL:
	ge = 0 - gd
	goto dM
c2:
	gp = 20
	goto c3
dk:
	pk = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk))))
	bR = pl
	goto v
dl:
	gr = 20
	goto dm
dg:
	po = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gt = po
	goto dj
dh:
	gs = 20
	goto di
df:
	if gv == 0 {
		goto S
	}
	goto R
c8:
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gw {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gw + 1
dR:
	ps = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pt = m.G32
	if ps == pt {
		goto dS
	}
	a5 = 0
	bS = l2
	gB = b + 180
	gC = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	dS = Fn12391(m, bS, gB, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	if a5 == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gG {
		goto bn
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gH
	if gH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS != 0 {
		goto dU
	}
	gS = 231
	gT = gF
	goto bc
dS:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gx {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gx + 1
dV:
	gy = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gy {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gy + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gz {
		goto bo
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gA
	if gA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bo:
	a5 = cO
	bS = cP
	gB = b + 176
	gC = 2
	goto dT
dU:
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		goto bp
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	if gJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	a6 = dS
	goto c9
bd:
	cQ = 0
	l = b
	n = c
	o = F
	p = 232
	q = cQ
	r = as
	s = cQ
	t = cQ
	u = cQ
	v = A
	w = a6
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = av
	if av == 0 {
		goto bd
	}
	gQ = av
	goto dd
dX:
	gO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if gM != 0 {
		goto dY
	}
	gP = gO
dZ:
	pE = m.Env.PyLong_FromLong(m, gP+1)
	a = m.M
	av = pE
	goto k
da:
	pB = m.G25
	if gK != pB {
		goto d0
	}
	uo = *(*float64)(unsafe.Add(a, uint32(F)+8))
	pC = m.Env.PyFloat_FromDouble(m, base.F64_add(uo, float64(1)))
	a = m.M
	av = pC
	goto k
db:
	gM = dT & 2
	gN = int32(uint32(dT) >> 3)
	if gN == 1 {
		goto dX
	}
	if gN != 2 {
		goto d1
	}
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	nQ = t3<<30 | t4
	if gM != 0 {
		goto d2
	}
	nR = nQ
d3:
	pw = m.Env.PyLong_FromLongLong(m, nR+1)
	a = m.M
	av = pw
	goto k
d1:
	px = m.G27
	py = *(*int32)(unsafe.Add(a, uint32(px)+48))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, F, a7)
	a = m.M
	av = pA
	goto k
d2:
	nR = 0 - nQ
	goto d3
d0:
	pD = m.Env.PyNumber_Add(m, F, a7)
	a = m.M
	av = pD
	goto k
dY:
	gP = 0 - gO
	goto dZ
c4:
	pI = m.Env.PyObject_GetAttr(m, f, gU)
	a = m.M
	h = pI
	goto c5
c6:
	bV = b + 180
	dU = b + 176 | 4
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	a8 = F
	a9 = A
	x = dV
	ba = dV
d4:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	dW = pJ
d5:
	ax = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ax == 0 {
		goto d6
	}
	pK = m.G5
	if ax != pK {
		goto d7
	}
d6:
	gW = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if gW != 0 {
		dW = gW
		goto d5
	}
	dX = 0
	bb = dX
	X = dX
	Y = dX
d8:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gZ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gZ + 1
d9:
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pN = m.G32
	if pM == pN {
		goto ea
	}
	cR = -2147483646
	cS = bV
	ay = l1
	af = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	B = Fn12391(m, ay, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	if af == 0 {
		goto aa
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g4 {
		goto aa
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g5
	if g5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g6 {
		goto bq
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g7
	if g7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bq:
	if B == 0 {
		goto br
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pO = m.G13
	if g8 == pO {
		goto eb
	}
	pP = m.G11
	if g8 != pP {
		goto ec
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if g9 != 2 {
		bW = g9
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hb {
		hc = ha
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hb + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hc = pQ
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cT
	d1 = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hd {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hd + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d5 = cT
bt:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto bu
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	j = d5
ab:
	if ba == 0 {
		goto ac
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hz {
		goto bv
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bv:
	if X == 0 {
		goto ad
	}
	hB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hB {
		goto ad
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hC
	if hC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if bb == 0 {
		goto ae
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto ae
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto af
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	p5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G32
	if p5 == p6 {
		goto eg
	}
	aB = h
	ah = 0
	cZ = bV
	c0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	bZ = Fn12391(m, aB, cZ, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bZ
	if ah == 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bw
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ef
	if bZ != 0 {
		goto eh
	}
	eW = 239
	eX = ef
bx:
	l = b
	n = c
	o = i
	p = eW
	q = eX
	r = 0
	s = x
	t = j
	u = h
	v = a9
	w = f
	goto a
l:
	m5 = *(*int32)(unsafe.Add(a, uint32(az)))
	ds = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = bb
	if ds == 0 {
		goto ai
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < m6 {
		goto ai
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = m7
	if m7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ai:
	if X == 0 {
		goto aj
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m8 {
		goto aj
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = m9
	if m9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	na = 0
	if Y == na {
		goto ak
	}
	nb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nb {
		goto ak
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nc
	if nc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	l = b
	n = c
	o = a8
	p = cv
	q = na
	r = 0
	s = x
	t = ba
	u = h
	v = a9
	w = f
	goto a
c:
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	if W == dn {
		goto al
	}
	mF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mF {
		goto al
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mG
	if mG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	mH = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(mH))) = mI
	if ac == mI {
		goto ei
	}
	tQ = m.G5
	if ac != tQ {
		goto ej
	}
ei:
	mJ = 0
	if ac == mJ {
		goto am
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mK {
		goto am
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mL
	if mL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	mO = 0
	ct = mO
	mP = mJ
	cu = mO
ek:
	Fn12380(m, cr, b+208, b+204, b+200)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mQ {
		goto by
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mR
	if mR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
by:
	mS = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	do = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mP
	if do == 0 {
		goto an
	}
	mT = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mT {
		goto an
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mU
	if mU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
an:
	if cu == 0 {
		goto ao
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mV {
		goto ao
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mW
	if mW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ao:
	if ct == 0 {
		goto ap
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mX {
		goto ap
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mY
	if mY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dq == 0 {
		goto bz
	}
	tR = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if tR == bC {
		goto bz
	}
	tS = m.Env.PyException_SetTraceback(m, dq, bC)
	a = m.M
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = dq
	if dr == 0 {
		goto aq
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mZ {
		goto aq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = m0
	if m0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aq:
	if dp == 0 {
		goto ar
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m1 {
		goto ar
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2
	if m2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ar:
	if bC == 0 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < m3 {
		goto as
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = m4
	if m4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	cv = 238
	goto l
at:
	mn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tH = m.G15
	if mn != tH {
		goto el
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	mo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mo {
		bA = dm
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mo + 1
	bA = dm
bA:
	tL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tM = m.G32
	if tL == tM {
		goto em
	}
	co = V
	bB = 0
	mv = -2147483645
	mw = dU
en:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tO
	cp = Fn12391(m, co, mw, mv)
	a = m.M
	if bB == 0 {
		goto au
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mx {
		goto au
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = my
	if my != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	mz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mz {
		goto bB
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mA
	if mA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bB:
	mB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mB {
		goto bC
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mC
	if mC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bC:
	cq = 0
	if cp == cq {
		W = cq
		goto c
	}
	tP = m.G5
	Fn12466(m, cp, tP)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mD {
		W = cq
		goto c
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mE
	if mE != 0 {
		W = cq
		goto c
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	W = cq
	goto c
bD:
	l = b
	n = c
	o = mk
	p = ml
	q = mm
	r = 0
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
bE:
	mk = i
	ml = mi
	mm = mj
	goto bD
bF:
	l = b
	n = c
	o = mg
	p = mh
	q = 0
	r = iV
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
av:
	tE = m.G5
	if l2 == tE {
		bz = f
		goto bG
	}
	lY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = lY + 1
eo:
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G32
	if tF == tG {
		goto ep
	}
	aQ = l2
	cn = 0
	dj = -2147483647
	dk = bV
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	l8 = Fn12391(m, aQ, dk, dj)
	a = m.M
	Fn12366(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l9 {
		goto bH
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ma
	if ma != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bH:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mb
	if l8 != 0 {
		goto eq
	}
	l = b
	n = c
	o = e
	p = 262
	q = 0
	r = mb
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
w:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[105])))
	ap = Fn12383(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ap
	lL = 248
	if ap == dg {
		eT = dg
		goto ax
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[100])))
	ck = Fn12477(m, e, tx, 1)
	a = m.M
	if ck == 0 {
		eT = dg
		goto ax
	}
	ty = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	tz = m.G32
	if ty == tz {
		goto er
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aP = tA
	cm = tB
	dh = -2147483645
	di = dU
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	bw = Fn12391(m, aP, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	Fn12366(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lQ {
		goto bI
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lR
	if lR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bI:
	lS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lS {
		goto bJ
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lT
	if lT != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bJ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	if bw == eS {
		eT = eS
		goto ax
	}
	lU = 0
	Fn12466(m, bw, lU)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lV {
		goto bK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lW
	if lW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bK:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lX
	l = b
	n = c
	o = e
	p = lL
	q = lU
	r = lX
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
x:
	l = b
	n = c
	o = H
	p = aa
	q = lp
	r = 0
	s = P
	t = j
	u = h
	v = d
	w = f
	goto a
f:
	l = b
	n = c
	o = ao
	p = bt
	q = bu
	r = 0
	s = P
	t = j
	u = h
	v = k
	w = f
	goto a
es:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eM
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[105])))
	ab = Fn12383(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	cg = 259
	if ab == eM {
		bt = cg
		bu = eM
		goto f
	}
	tq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	tr = m.G32
	if tq == tr {
		goto et
	}
	aO = ab
	dd = -2147483645
	ci = 0
	de = dU
az:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tt
	cj = Fn12391(m, aO, de, dd)
	a = m.M
	Fn12366(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lH {
		goto bL
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lI
	if lI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bL:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	if cj == eP {
		bt = cg
		bu = eP
		goto f
	}
	df = 0
	Fn12466(m, cj, df)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lJ {
		bt = cg
		bu = df
		goto f
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lK
	if lK != 0 {
		bt = cg
		bu = df
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = cg
	bu = df
	goto f
d7:
	gX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gX {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gX + 1
eu:
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gY + 1
ev:
	pL = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	bb = ax
	X = dY
	Y = pL
	goto d8
ea:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = g0 + 1
ew:
	g1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g1 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g1 + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bd
	dZ = 3
	d0 = b + 176
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g2 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g3
	if g3 != 0 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cR = dZ
	cS = d0
	ay = bd
	af = bc
	goto Z
eg:
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h6 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = h6 + 1
ey:
	h7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h7 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = h7 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
	ed = 2
	ee = b + 176
	h8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h8 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h9
	if h9 != 0 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aB = bf
	ah = be
	cZ = ee
	c0 = ed
	goto ag
d:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hL
	cW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cW == hL {
		goto aA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hM {
		goto aA
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN
	if hN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aA:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hO
	cX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cX == hO {
		goto aB
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aB:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hR
	if S == hR {
		goto aC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	p7 = m.G15
	cY = 236
	if hU == 0 {
		cv = cY
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p7)))
	if aA == ag {
		goto aD
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if hV&67108864 == 0 {
		goto eA
	}
	p9 = Fn12399(m, aA, ag)
	a = m.M
	eb = p9
bM:
	if eb == 0 {
		cv = cY
		goto l
	}
aD:
	h0 = m.G1
	Fn12379(m, h0+4631, 236, h0+2383)
	a = m.M
	Fn12380(m, aw, b+216, b+212, b+220)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h1 + 1
eB:
	h2 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[108])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[105])))
	qi = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, qh, ec, qi)
	a = m.M
	if bY == 0 {
		goto eC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h3 {
		V = bY
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = h3 + 1
	V = bY
	goto at
bN:
	az = hK
	S = 0
	goto d
br:
	hK = aw + 92
	goto bN
bO:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		az = cU
		S = cV
		goto d
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		az = cU
		S = cV
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	az = cU
	S = cV
	goto d
eD:
	cU = aw + 92
	cV = J
	goto bO
ec:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J == 0 {
		goto br
	}
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto bP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d6
	pY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(pY)+112))
	R = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	if R == d6 {
		ho = d6
		goto eE
	}
	hn = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	if hn != 0 {
		goto eF
	}
	ho = 1
eE:
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto bQ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bQ:
	pZ = Fn12469(m)
	a = m.M
	if pZ != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ho
	hr = m.G1
	if R != 0 {
		goto eH
	}
	hs = 29282
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr + hs
	p0 = m.G34
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, hr+55781, b+112)
	a = m.M
eG:
	ht = aw + 92
	hu = 0
	if R != 0 {
		cU = ht
		cV = hu
		goto bO
	}
	az = ht
	S = hu
	goto d
eJ:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bX
	hh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh + 1
eK:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d4
	hi = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hi {
		d5 = bX
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hi + 1
	d5 = bX
	goto bt
bs:
	d2 = aw + 92
	if bW < 3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	pR = m.G1
	pS = m.G34
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_Format(m, pT, pR+107006, b+80)
	a = m.M
	hK = d2
	goto bN
eb:
	he = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if he == 2 {
		goto eJ
	}
	bW = he
	goto bs
eL:
	d3 = 0
	if bW < d3 {
		az = d2
		S = d3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	hf = m.G1
	if bW != 0 {
		goto eM
	}
	hg = 29282
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hf + hg
	pV = m.G34
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, hf+55781, b+96)
	a = m.M
	az = d2
	S = d3
	goto d
eM:
	hg = 107542
	goto eN
eF:
	p3 = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	p4 = Fn12470(m, p3)
	a = m.M
	if p4 < 0 {
		goto eD
	}
	hv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hv {
		j = R
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hw
	if hw != 0 {
		j = R
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = R
	goto ab
eH:
	hs = 107542
	goto eI
eA:
	qa = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+84))
	if -1 < qb {
		goto y
	}
	if -1 < hV {
		goto y
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if qc&1073741824 == 0 {
		goto y
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if qd&64 == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if d8 == 0 {
		goto eO
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if hW < 1 {
		cv = cY
		goto l
	}
	d9 = d8 + 16
	hX = hW
eP:
	qe = *(*int32)(unsafe.Add(a, uint32(d9)))
	if qe == ag {
		goto aD
	}
	hY = hX + -1
	if hY == 0 {
		cv = cY
		goto l
	}
	d9 = d9 + 4
	hX = hY
	goto eP
y:
	qg = m.Env.PyErr_GivenExceptionMatches(m, aA, ag)
	a = m.M
	eb = qg
	goto bM
eO:
	ea = aA
eQ:
	if ea == 0 {
		goto eR
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if hZ != ag {
		ea = hZ
		goto eQ
	}
	goto aD
eR:
	qf = m.G23
	eb = base.B2i32(ag == qf)
	goto bM
eC:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bR
	}
	qj = m.G20
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_GivenExceptionMatches(m, h4, qk)
	a = m.M
	if ql != 0 {
		goto eS
	}
	W = 0
	goto c
bR:
	h5 = Fn12401(m, ec)
	a = m.M
	if h5 != 0 {
		V = h5
		goto at
	}
	W = 0
	goto c
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eh:
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ie {
		goto bS
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ig
	if ig != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bS:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qm = m.G27
	qn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[100])))
	if ih != qm {
		goto eT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eg&1 == 0 {
		goto eU
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ii {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ii + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bg
	in = bg
eW:
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(io)+56))
	if eh == 0 {
		goto bT
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if qx == 0 {
		goto bT
	}
	qy = m.G5
	b0 = m.Env.PySlice_New(m, i, in, qy)
	a = m.M
	if b0 == 0 {
		goto bU
	}
	qz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	T = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ip {
		goto bV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iq
	if iq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	if T == 0 {
		goto bW
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ir = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		goto bY
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	iv = m.Env.PySequence_Contains(m, l4, T)
	a = m.M
	if !(aD <= iv) {
		mi = 241
		mj = aD
		goto bE
	}
	if iv == 1 {
		goto eX
	}
	D = i
	d = T
aE:
	jb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q8 = m.G27
	q9 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[100])))
	if jb != q8 {
		goto eY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ep&1 == 0 {
		goto eZ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jc {
		e = bl
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jc + 1
	e = bl
bZ:
	ji = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ji {
		goto b0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jj
	if jj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ro = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[101])))
	if d == jk {
		goto av
	}
	rp = m.G5
	if d == rp {
		goto e0
	}
	rq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = m.G33
	if rq != rr {
		goto e1
	}
	rs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rs != 1 {
		goto b1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eq = b6 & 32
	jl = int32(uint32(b6)>>2) & 7
	if jl == 1 {
		goto e2
	}
	if jl != 2 {
		goto e3
	}
	if eq == 0 {
		goto e4
	}
	if b6&64 != 0 {
		goto e5
	}
	jm = 28
e6:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(d+jm))))
	b7 = rt
z:
	if b7 == 93 {
		goto av
	}
b1:
	rC = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[109])))
	if d == js {
		goto aF
	}
	rD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rE = m.G33
	if rD != rE {
		goto e7
	}
	rF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rF != 1 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = b8 & 32
	jt = int32(uint32(b8)>>2) & 7
	if jt == 1 {
		goto e8
	}
	if jt != 2 {
		goto e9
	}
	if er == 0 {
		goto fa
	}
	if b8&64 != 0 {
		goto fb
	}
	ju = 28
fc:
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(d+ju))))
	b9 = rG
A:
	if b9 != 44 {
		goto w
	}
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rS = m.G27
	rT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[100])))
	if jA != rS {
		goto fd
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if es&1 == 0 {
		goto fe
	}
	rU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	P = rU
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	if P != 0 {
		goto ff
	}
	l = b
	n = c
	o = e
	p = 249
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
bU:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iw
	eW = 240
	eX = iw
	goto bx
bT:
	qA = *(*int32)(unsafe.Add(a, uint32(io)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qA
	qB = m.G1
	qC = m.G16
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = m.Env.PyErr_Format(m, qD, qB+71878, b+32)
	a = m.M
	goto bU
bW:
	eW = 240
	eX = ef
	goto bx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	if aC == 0 {
		goto bW
	}
	in = aC
	goto eW
fg:
	il = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ij != 0 {
		goto fh
	}
	im = il
fi:
	qw = m.Env.PyLong_FromLong(m, im+1)
	a = m.M
	aC = qw
	goto n
eT:
	qt = m.G25
	if ih != qt {
		goto fj
	}
	up = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qu = m.Env.PyFloat_FromDouble(m, base.F64_add(up, float64(1)))
	a = m.M
	aC = qu
	goto n
eU:
	ij = eg & 2
	ik = int32(uint32(eg) >> 3)
	if ik == 1 {
		goto fg
	}
	if ik != 2 {
		goto fk
	}
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nS = t5<<30 | t6
	if ij != 0 {
		goto fl
	}
	nT = nS
fm:
	qo = m.Env.PyLong_FromLongLong(m, nT+1)
	a = m.M
	aC = qo
	goto n
fk:
	qp = m.G27
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+48))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	aC = qs
	goto n
fl:
	nT = 0 - nS
	goto fm
fj:
	qv = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	aC = qv
	goto n
fh:
	im = 0 - il
	goto fi
o:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	if aG != 0 {
		e = aG
		goto bZ
	}
	l = b
	n = c
	o = D
	p = 244
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
fn:
	jg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if je != 0 {
		goto fo
	}
	jh = jg
fp:
	rn = m.Env.PyLong_FromLong(m, jh+1)
	a = m.M
	aG = rn
	goto o
eY:
	rk = m.G25
	if jb != rk {
		goto fq
	}
	us = *(*float64)(unsafe.Add(a, uint32(D)+8))
	rl = m.Env.PyFloat_FromDouble(m, base.F64_add(us, float64(1)))
	a = m.M
	aG = rl
	goto o
eZ:
	je = ep & 2
	jf = int32(uint32(ep) >> 3)
	if jf == 1 {
		goto fn
	}
	if jf != 2 {
		goto fr
	}
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(D)+16)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(D)+12)))
	nY = ub<<30 | uc
	if je != 0 {
		goto fs
	}
	nZ = nY
ft:
	rf = m.Env.PyLong_FromLongLong(m, nZ+1)
	a = m.M
	aG = rf
	goto o
b2:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jd
	mk = C
	ml = 243
	mm = jd
	goto bD
b3:
	ra = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ra
	rb = m.G1
	rc = m.G16
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, rb+71878, b+48)
	a = m.M
	goto b2
b4:
	mg = C
	mh = 243
	goto bF
eX:
	ix = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ix {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ix + 1
fu:
	iy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qF = m.G27
	qG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[100])))
	if iy != qF {
		goto fv
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej&1 == 0 {
		goto fw
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iz {
		bj = bh
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iz + 1
	bj = bh
b5:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qR = m.G32
	if qQ == qR {
		goto fx
	}
	c1 = -2147483646
	aE = l3
	c2 = bV
	ai = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	O = Fn12391(m, aE, c2, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	if ai == 0 {
		goto aH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto aH
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	iK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iK {
		goto b6
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iL
	if iL != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto b7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b7:
	iO = 242
	if O != 0 {
		goto fy
	}
	mi = iO
	mj = 0
	goto bE
p:
	if bi != 0 {
		bj = bi
		goto b5
	}
	l = b
	n = c
	o = i
	p = 242
	q = aD
	r = l3
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
fz:
	iC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iA != 0 {
		goto fA
	}
	iD = iC
fB:
	qP = m.Env.PyLong_FromLong(m, iD+1)
	a = m.M
	bi = qP
	goto p
fv:
	qM = m.G25
	if iy != qM {
		goto fC
	}
	uq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qN = m.Env.PyFloat_FromDouble(m, base.F64_add(uq, float64(1)))
	a = m.M
	bi = qN
	goto p
fw:
	iA = ej & 2
	iB = int32(uint32(ej) >> 3)
	if iB == 1 {
		goto fz
	}
	if iB != 2 {
		goto fD
	}
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nU = t7<<30 | t8
	if iA != 0 {
		goto fE
	}
	nV = nU
fF:
	qH = m.Env.PyLong_FromLongLong(m, nV+1)
	a = m.M
	bi = qH
	goto p
fD:
	qI = m.G27
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+48))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	bi = qL
	goto p
fE:
	nV = 0 - nU
	goto fF
fC:
	qO = m.Env.PyNumber_Add(m, i, bh)
	a = m.M
	bi = qO
	goto p
fA:
	iD = 0 - iC
	goto fB
fx:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iE {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iE + 1
fG:
	iF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iF {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iF + 1
fH:
	ek = 3
	el = b + 176
	iG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iG {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = iH
	if iH != 0 {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	c1 = ek
	aE = b1
	c2 = el
	ai = b2
	goto aG
fy:
	iP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iP {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iP + 1
fI:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iQ
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	C = m.Env.PyObject_VectorcallMethod(m, qT, b+176, int32(-2147483647), iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if iR < 1073741824 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aI:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iV
	if C != 0 {
		goto fK
	}
	mg = i
	mh = iO
	goto bF
fJ:
	em = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = em
	if em == 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iT = em
fM:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iU
	if iU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto aI
fL:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS
	goto fM
fK:
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iW {
		goto b8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iX
	if iX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b8:
	iY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qU = m.G27
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[100])))
	if iY != qU {
		goto fN
	}
	en = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if en&1 == 0 {
		goto fO
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iZ {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iZ + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bk
	b3 = bk
fQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if eo == 0 {
		goto b3
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if q5 == 0 {
		goto b3
	}
	q6 = m.G5
	b4 = m.Env.PySlice_New(m, C, b3, q6)
	a = m.M
	if b4 == 0 {
		goto b2
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	b5 = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		goto b9
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i6
	if i6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	if b5 == 0 {
		goto b4
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i7 {
		goto ca
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i8
	if i8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i9 {
		D = C
		d = b5
		goto aE
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ja
	if ja != 0 {
		D = C
		d = b5
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = C
	d = b5
	goto aE
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	if aF == 0 {
		goto b4
	}
	b3 = aF
	goto fQ
fR:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i0 != 0 {
		goto fS
	}
	i3 = i2
fT:
	q4 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aF = q4
	goto q
fN:
	q1 = m.G25
	if iY != q1 {
		goto fU
	}
	ur = *(*float64)(unsafe.Add(a, uint32(C)+8))
	q2 = m.Env.PyFloat_FromDouble(m, base.F64_add(ur, float64(1)))
	a = m.M
	aF = q2
	goto q
fO:
	i0 = en & 2
	i1 = int32(uint32(en) >> 3)
	if i1 == 1 {
		goto fR
	}
	if i1 != 2 {
		goto fV
	}
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	nW = t9<<30 | ua
	if i0 != 0 {
		goto fW
	}
	nX = nW
fX:
	qW = m.Env.PyLong_FromLongLong(m, nX+1)
	a = m.M
	aF = qW
	goto q
fV:
	qX = m.G27
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+48))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, C, bk)
	a = m.M
	aF = q0
	goto q
fW:
	nX = 0 - nW
	goto fX
fU:
	q3 = m.Env.PyNumber_Add(m, C, bk)
	a = m.M
	aF = q3
	goto q
fS:
	i3 = 0 - i2
	goto fT
fr:
	rg = m.G27
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+48))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, D, bl)
	a = m.M
	aG = rj
	goto o
fs:
	nZ = 0 - nY
	goto ft
fq:
	rm = m.Env.PyNumber_InPlaceAdd(m, D, bl)
	a = m.M
	aG = rm
	goto o
fo:
	jh = 0 - jg
	goto fp
e0:
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[109])))
	rR = m.G5
	if rQ != rR {
		goto w
	}
	goto aF
e1:
	jq = 0
	rB = m.Env.PyObject_RichCompare(m, d, jk, int32(2))
	a = m.M
	jr = Fn12471(m, rB)
	a = m.M
	if jq <= jr {
		goto fY
	}
	l = b
	n = c
	o = e
	p = 245
	q = 0
	r = jq
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e3:
	if eq == 0 {
		goto fZ
	}
	if b6&64 != 0 {
		goto f0
	}
	jo = 28
f1:
	jp = d + jo
f2:
	rA = *(*int32)(unsafe.Add(a, uint32(jp)))
	b7 = rA
	goto z
e4:
	rx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(rx))))
	b7 = ry
	goto z
e2:
	if eq == 0 {
		goto f3
	}
	if b6&64 != 0 {
		goto f4
	}
	jn = 28
f5:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(d+jn))))
	b7 = ru
	goto z
e5:
	jm = 20
	goto e6
f3:
	rv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv))))
	b7 = rw
	goto z
f4:
	jn = 20
	goto f5
fZ:
	rz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jp = rz
	goto f2
f0:
	jo = 20
	goto f1
fY:
	if jr != 0 {
		goto av
	}
	goto b1
e7:
	jy = 0
	rO = m.Env.PyObject_RichCompare(m, d, js, int32(3))
	a = m.M
	jz = Fn12471(m, rO)
	a = m.M
	if jy <= jz {
		goto f6
	}
	l = b
	n = c
	o = e
	p = 247
	q = 0
	r = jy
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e9:
	if er == 0 {
		goto f7
	}
	if b8&64 != 0 {
		goto f8
	}
	jw = 28
f9:
	jx = d + jw
ga:
	rN = *(*int32)(unsafe.Add(a, uint32(jx)))
	b9 = rN
	goto A
fa:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(rK))))
	b9 = rL
	goto A
e8:
	if er == 0 {
		goto gb
	}
	if b8&64 != 0 {
		goto gc
	}
	jv = 28
gd:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(d+jv))))
	b9 = rH
	goto A
fb:
	ju = 20
	goto fc
gb:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI))))
	b9 = rJ
	goto A
gc:
	jv = 20
	goto gd
f7:
	rM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jx = rM
	goto ga
f8:
	jw = 20
	goto f9
f6:
	if jz == 0 {
		goto aF
	}
	goto w
ge:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jC != 0 {
		goto gf
	}
	jF = jE
gg:
	r3 = m.Env.PyLong_FromLong(m, jF+-1)
	a = m.M
	P = r3
	goto m
fd:
	r0 = m.G25
	if jA != r0 {
		goto gh
	}
	ut = *(*float64)(unsafe.Add(a, uint32(e)+8))
	r1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ut, float64(-1)))
	a = m.M
	P = r1
	goto m
fe:
	jC = es & 2
	jD = int32(uint32(es) >> 3)
	if jD == 1 {
		goto ge
	}
	if jD != 2 {
		goto gi
	}
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n0 = ud<<30 | ue
	if jC != 0 {
		goto gj
	}
	n1 = n0
gk:
	rV = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	P = rV
	goto m
gi:
	rW = m.G27
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+48))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	rZ = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, e, jB)
	a = m.M
	P = rZ
	goto m
gj:
	n1 = 0 - n0
	goto gk
gh:
	r2 = m.Env.PyNumber_Subtract(m, e, jB)
	a = m.M
	P = r2
	goto m
gf:
	jF = 0 - jE
	goto gg
ff:
	if x == 0 {
		goto aJ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	et = r4
gl:
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	if aI == 0 {
		goto gm
	}
	r5 = m.G5
	if aI != r5 {
		goto gn
	}
gm:
	jI = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jI != 0 {
		et = jI
		goto gl
	}
	eu = 0
	aJ = eu
	K = eu
	G = eu
gp:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(jL)+56))
	if jN == 0 {
		goto cb
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if jO == 0 {
		goto cb
	}
	r7 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	aj = r7
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	jP = 251
	ak = 0
	if aj == ak {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jQ = m.Env.PySequence_Contains(m, l4, aj)
	a = m.M
	if jQ < 0 {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jR {
		goto cd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jS
	if jS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if jQ != 1 {
		z = e
		goto aK
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sb = m.G27
	sc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[100])))
	if jT != sb {
		goto gq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ew&1 == 0 {
		goto gr
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jU {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	y = bm
gt:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jZ {
		goto ce
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j0
	if j0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ce:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j2)+56))
	if j4 == j1 {
		goto cf
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if j5 == 0 {
		goto cf
	}
	sm = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	al = sm
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = al
	j6 = 253
	if al != 0 {
		goto gu
	}
	H = y
	aa = j6
	L = ak
b:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c5 == 0 {
		goto aL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kV {
		goto aL
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kW
	if kW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kX
	if L == kX {
		goto aM
	}
	kY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kY {
		goto aM
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kZ
	if kZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c6 == 0 {
		goto aN
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k0 {
		goto aN
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k1
	if k1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aN:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k2
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c7 == k2 {
		goto aO
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto aO
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aO:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k5
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	sZ = m.G19
	if cd == k5 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	an = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if aN != an {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = 0
	c9 = cd
gw:
	lc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lc {
		goto aP
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ld
	if ld != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aP:
	le = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	da = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = aJ
	if da == 0 {
		goto aQ
	}
	lf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lf {
		goto aQ
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lg
	if lg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aQ:
	if G == 0 {
		goto aR
	}
	lh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lh {
		goto aR
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = li
	if li != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	if K != 0 {
		goto gx
	}
	ao = H
	k = d
g:
	ta = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[101])))
	if k == lv {
		goto ch
	}
	eK = 0
	tb = m.G5
	if k == tb {
		dc = eK
		goto aS
	}
	tc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	td = m.G33
	if tc != td {
		goto gy
	}
	te = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if te != 1 {
		dc = eK
		goto aS
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eL = ce & 32
	lw = int32(uint32(ce)>>2) & 7
	if lw == 1 {
		goto gz
	}
	if lw != 2 {
		goto gA
	}
	if eL == 0 {
		goto gB
	}
	if ce&64 != 0 {
		goto gC
	}
	lx = 28
gD:
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(k+lx))))
	cf = tf
C:
	if cf == 93 {
		goto ch
	}
	dc = eK
aS:
	if dc == 0 {
		a8 = ao
		a9 = k
		x = P
		ba = j
		goto d4
	}
ch:
	goto es
gn:
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jJ {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = jJ + 1
gE:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jK {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jK + 1
gF:
	r6 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	K = r6
	G = ev
	goto gp
cb:
	if jM == 0 {
		goto gG
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	if r8 != 0 {
		r9 = Fn12472(m, c, e)
		a = m.M
		aj = r9
		goto cc
	}
gG:
	sa = Fn12473(m, c, e)
	a = m.M
	aj = sa
	goto cc
ci:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ao = lt
	k = lu
	goto g
aT:
	H = y
	aa = eF
	L = 0
	goto b
aK:
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	sG = m.G27
	sH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[100])))
	if kA != sG {
		goto gH
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if eC&1 == 0 {
		goto gI
	}
	kB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kB {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = kB + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	kG = br
gK:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kH)+56))
	if eD == 0 {
		goto cj
	}
	sR = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if sR == 0 {
		goto cj
	}
	kI = 255
	sS = m.G5
	cb = m.Env.PySlice_New(m, z, kG, sS)
	a = m.M
	if cb == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	cc = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kJ {
		goto ck
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kK
	if kK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ck:
	if cc == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kL = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kL {
		goto cl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kM
	if kM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kN {
		goto cm
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kO
	if kO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cm:
	if G == 0 {
		goto aU
	}
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aU
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kQ
	if kQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	if aJ == 0 {
		goto aV
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kR {
		goto aV
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kS
	if kS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aV:
	if K == 0 {
		ao = z
		k = cc
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kT {
		ao = z
		k = cc
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kU
	if kU == 0 {
		lt = z
		lu = cc
		goto ci
	}
	ao = z
	k = cc
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aK
	if aK != 0 {
		y = aK
		goto gt
	}
	H = e
	aa = 252
	L = ak
	goto b
gL:
	jX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jV != 0 {
		goto gM
	}
	jY = jX
gN:
	sl = m.Env.PyLong_FromLong(m, jY+1)
	a = m.M
	aK = sl
	goto r
gq:
	si = m.G25
	if jT != si {
		goto gO
	}
	uu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	sj = m.Env.PyFloat_FromDouble(m, base.F64_add(uu, float64(1)))
	a = m.M
	aK = sj
	goto r
gr:
	jV = ew & 2
	jW = int32(uint32(ew) >> 3)
	if jW == 1 {
		goto gL
	}
	if jW != 2 {
		goto gP
	}
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n2 = uf<<30 | ug
	if jV != 0 {
		goto gQ
	}
	n3 = n2
gR:
	sd = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	aK = sd
	goto r
gP:
	se = m.G27
	sf = *(*int32)(unsafe.Add(a, uint32(se)+48))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.T0[sg].(func(*base.Module, int32, int32) int32)(m, e, bm)
	a = m.M
	aK = sh
	goto r
gQ:
	n3 = 0 - n2
	goto gR
gO:
	sk = m.Env.PyNumber_InPlaceAdd(m, e, bm)
	a = m.M
	aK = sk
	goto r
gM:
	jY = 0 - jX
	goto gN
cf:
	if j3 == 0 {
		goto gS
	}
	sn = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	if sn != 0 {
		so = Fn12472(m, c, y)
		a = m.M
		al = so
		goto cg
	}
gS:
	sp = Fn12473(m, c, y)
	a = m.M
	al = sp
	goto cg
gu:
	j7 = m.Env.PySequence_Contains(m, l4, al)
	a = m.M
	if j7 < 0 {
		eF = j6
		goto aT
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j8 {
		goto cn
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j9
	if j9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if j7 != 1 {
		z = y
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ka {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ka + 1
gT:
	kb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sq = m.G27
	sr = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[100])))
	if kb != sq {
		goto gU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ex&1 == 0 {
		goto gV
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kc {
		bp = bn
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kc + 1
	bp = bn
co:
	sB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sC = m.G32
	if sB == sC {
		goto gW
	}
	sD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	am = sD
	c3 = -2147483646
	aL = l3
	c4 = bV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	U = Fn12391(m, aL, c4, c3)
	a = m.M
	if am == 0 {
		goto aX
	}
	kl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kl {
		goto aX
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = km
	if km != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kn {
		goto cp
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ko
	if ko != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cp:
	kp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kp {
		goto cq
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kq
	if kq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cq:
	kr = 254
	if U == 0 {
		eF = kr
		goto aT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ks {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ks + 1
gX:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kt
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	eA = m.Env.PyObject_VectorcallMethod(m, sF, b+176, int32(-2147483647), kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	ku = *(*int32)(unsafe.Add(a, uint32(U)))
	if ku < 1073741824 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aY:
	if eA == 0 {
		eF = kr
		goto aT
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ky {
		goto cr
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kz
	if kz != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	z = eA
	goto aK
s:
	if bo != 0 {
		bp = bo
		goto co
	}
	H = y
	aa = 254
	L = l3
	goto b
gZ:
	kf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kd != 0 {
		goto g0
	}
	kg = kf
g1:
	sA = m.Env.PyLong_FromLong(m, kg+1)
	a = m.M
	bo = sA
	goto s
gU:
	sx = m.G25
	if kb != sx {
		goto g2
	}
	uv = *(*float64)(unsafe.Add(a, uint32(y)+8))
	sy = m.Env.PyFloat_FromDouble(m, base.F64_add(uv, float64(1)))
	a = m.M
	bo = sy
	goto s
gV:
	kd = ex & 2
	ke = int32(uint32(ex) >> 3)
	if ke == 1 {
		goto gZ
	}
	if ke != 2 {
		goto g3
	}
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	n4 = uh<<30 | ui
	if kd != 0 {
		goto g4
	}
	n5 = n4
g5:
	ss = m.Env.PyLong_FromLongLong(m, n5+1)
	a = m.M
	bo = ss
	goto s
g3:
	st = m.G27
	su = *(*int32)(unsafe.Add(a, uint32(st)+48))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, y, bn)
	a = m.M
	bo = sw
	goto s
g4:
	n5 = 0 - n4
	goto g5
g2:
	sz = m.Env.PyNumber_Add(m, y, bn)
	a = m.M
	bo = sz
	goto s
g0:
	kg = 0 - kf
	goto g1
gW:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bq
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kh {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kh + 1
g6:
	ki = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ki {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ki + 1
g7:
	ey = 3
	ez = b + 176
	kj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < kj {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = kk
	if kk != 0 {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	am = bq
	c3 = ey
	aL = ca
	c4 = ez
	goto aW
gY:
	eB = ku + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB == 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kw = eB
g9:
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto aY
g8:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kv {
		goto aY
	}
	kw = kv
	goto g9
cs:
	H = z
	aa = 255
	L = ak
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	if aM == 0 {
		goto cs
	}
	kG = aM
	goto gK
ha:
	kE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if kC != 0 {
		goto hb
	}
	kF = kE
hc:
	sQ = m.Env.PyLong_FromLong(m, kF+1)
	a = m.M
	aM = sQ
	goto t
gH:
	sN = m.G25
	if kA != sN {
		goto hd
	}
	uw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	sO = m.Env.PyFloat_FromDouble(m, base.F64_add(uw, float64(1)))
	a = m.M
	aM = sO
	goto t
gI:
	kC = eC & 2
	kD = int32(uint32(eC) >> 3)
	if kD == 1 {
		goto ha
	}
	if kD != 2 {
		goto he
	}
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	n6 = uj<<30 | uk
	if kC != 0 {
		goto hf
	}
	n7 = n6
hg:
	sI = m.Env.PyLong_FromLongLong(m, n7+1)
	a = m.M
	aM = sI
	goto t
he:
	sJ = m.G27
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+48))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, z, br)
	a = m.M
	aM = sM
	goto t
hf:
	n7 = 0 - n6
	goto hg
hd:
	sP = m.Env.PyNumber_Add(m, z, br)
	a = m.M
	aM = sP
	goto t
hb:
	kF = 0 - kE
	goto hc
cj:
	sU = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sU
	sV = m.G1
	sW = m.G16
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+71878, b+64)
	a = m.M
	goto cs
hh:
	ls = lj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ls
	if ls != 0 {
		ao = H
		k = d
		goto g
	}
	lt = H
	lu = d
	goto ci
B:
	lk = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	db = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = aJ
	if db == 0 {
		goto aZ
	}
	ll = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ll {
		goto aZ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lm
	if lm != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aZ:
	if G == 0 {
		goto a0
	}
	ln = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ln {
		goto a0
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lo
	if lo != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	lp = 0
	if K == lp {
		goto x
	}
	lq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lq {
		goto x
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lr
	if lr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto x
gv:
	s0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(s0)+84))
	if k6&67108864 == 0 {
		goto hi
	}
	s1 = Fn12399(m, aN, an)
	a = m.M
	eJ = s1
ct:
	if eJ == 0 {
		goto B
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	c8 = s9
cu:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = lb
	if c8 == lb {
		goto aP
	}
	c9 = c8
	goto gw
hi:
	s2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+84))
	if -1 < s3 {
		goto D
	}
	if -1 < k6 {
		goto D
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if s4&1073741824 == 0 {
		goto D
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if s5&64 == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+172))
	if eG == 0 {
		goto hj
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if k7 < 1 {
		goto B
	}
	eH = eG + 16
	k8 = k7
hk:
	s6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if s6 == an {
		c8 = cd
		goto cu
	}
	k9 = k8 + -1
	if k9 == 0 {
		goto B
	}
	eH = eH + 4
	k8 = k9
	goto hk
D:
	s8 = m.Env.PyErr_GivenExceptionMatches(m, aN, an)
	a = m.M
	eJ = s8
	goto ct
hj:
	eI = aN
hl:
	if eI == 0 {
		goto hm
	}
	la = *(*int32)(unsafe.Add(a, uint32(eI)+128))
	if la != an {
		eI = la
		goto hl
	}
	c8 = cd
	goto cu
hm:
	s7 = m.G23
	eJ = base.B2i32(an == s7)
	goto ct
gx:
	lj = *(*int32)(unsafe.Add(a, uint32(K)))
	if lj <= 1073741823 {
		goto hh
	}
	ao = H
	k = d
	goto g
gy:
	lB = 0
	tn = m.Env.PyObject_RichCompare(m, k, lv, int32(2))
	a = m.M
	lC = Fn12471(m, tn)
	a = m.M
	if lB <= lC {
		dc = lC
		goto aS
	}
	bt = 258
	bu = lB
	goto f
gA:
	if eL == 0 {
		goto hn
	}
	if ce&64 != 0 {
		goto ho
	}
	lz = 28
hp:
	lA = k + lz
hq:
	tm = *(*int32)(unsafe.Add(a, uint32(lA)))
	cf = tm
	goto C
gB:
	tj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	cf = tk
	goto C
gz:
	if eL == 0 {
		goto hr
	}
	if ce&64 != 0 {
		goto hs
	}
	ly = 28
ht:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(k+ly))))
	cf = tg
	goto C
gC:
	lx = 20
	goto gD
hr:
	th = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	cf = ti
	goto C
hs:
	ly = 20
	goto ht
hn:
	tl = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lA = tl
	goto hq
ho:
	lz = 20
	goto hp
et:
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lD {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = lD + 1
hu:
	lE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lE {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lE + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	eN = 4
	eO = b + 176
	lF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lF {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lG
	if lG != 0 {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aO = bs
	dd = eN
	ci = ch
	de = eO
	goto az
ax:
	l = b
	n = c
	o = e
	p = lL
	q = eT
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
er:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lM {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lM + 1
hw:
	lN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lN {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lN + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bv
	eQ = 4
	eR = b + 176
	lO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lO {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lP
	if lP != 0 {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aP = bv
	cm = cl
	dh = eQ
	di = eR
	goto ay
bG:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dl != 0 {
		goto hy
	}
	l = b
	n = c
	o = e
	p = 263
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = bz
	goto a
ep:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lZ {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = lZ + 1
hz:
	l5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < l5 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = l5 + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = by
	eU = 2
	eV = b + 176
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l6 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l7
	if l7 != 0 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aQ = by
	cn = bx
	dj = eU
	dk = eV
	goto aw
eq:
	mc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mc {
		goto cv
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = md
	if md != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cv:
	bz = l8
	goto bG
hy:
	me = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < me {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = me + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = bz
	mf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mf {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mf + 1
hC:
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = e
	cx = dl
	cy = b
	cz = c
	cA = e
	cB = x
	cC = j
	cD = h
	cE = d
	cF = bz
	goto a3
el:
	tI = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[110])))
	mq = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if mq == 0 {
		goto hD
	}
	tJ = m.T0[mq].(func(*base.Module, int32, int32) int32)(m, Z, mp)
	a = m.M
	eY = tJ
hE:
	if eY == 0 {
		W = V
		goto c
	}
	bA = eY
	goto bA
hD:
	tK = m.Env.PyObject_GetAttr(m, Z, mp)
	a = m.M
	eY = tK
	goto hE
em:
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mr {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = mr + 1
hF:
	ms = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ms {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ms + 1
hG:
	mt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mt {
		goto cw
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mu
	if mu != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cw:
	co = eZ
	bB = e0
	mv = 4
	mw = b + 176
	goto en
ej:
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mM {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mM + 1
hH:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cs != 0 {
		goto hI
	}
	e2 = 0
cx:
	ct = e2
	mP = ac
	cu = e1
	goto ek
hI:
	mN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mN {
		e2 = cs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = mN + 1
	e2 = cs
	goto cx
cC:
	nk = 107542
	goto cD
}
