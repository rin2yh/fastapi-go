//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p27"
	"unsafe"
)

func Fn295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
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
	p6 = Fn1001(m, gJ, gK, gL)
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
	Fn1009(m, px+65843, bF, px+2354)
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
	qa = m.G33
	if R == qa {
		goto ay
	}
	qb = m.G34
	if R == qb {
		goto ay
	}
	qc = m.G5
	if R != qc {
		goto cs
	}
ay:
	qd = m.G33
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
	ao = Fn998(m, qg)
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
	p1 = m.G8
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
	ec = Fn1012(m, eb)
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
	qA = m.G26
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.Env.PyErr_Format(m, qB, qz+62991, b+16)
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
	Fn975(m, cW)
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
	qo = m.G15
	if hb == qo {
		goto cE
	}
	qp = m.G5
	if ap != qp {
		hc = m.G1
		qq = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hc + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
		qr = m.G26
		qs = *(*int32)(unsafe.Add(a, uint32(qr)))
		qt = m.Env.PyErr_Format(m, qs, hc+26051, b)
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
	qw = Fn1001(m, bH, hi, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn975(m, qx)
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
	Fn1044(m, ho, ei, ei)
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
	qM = m.Env.Py_EnterRecursiveCall(m, qL+12836)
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
	qP = m.G28
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	m.Env.PyErr_SetString(m, qQ, qO+47128)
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
	q2 = m.G26
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, q1+62991, b+48)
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
	qU = m.G37
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = Fn1033(m, hM, qV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR + 26280
	qX = m.G39
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, hR+49410, b+32)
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
	q7 = m.G12
	if bJ != q7 {
		goto cT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q8 = m.G12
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
	as = Fn998(m, rI)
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
	rA = m.G33
	if T == rA {
		goto aP
	}
	rB = m.G34
	if T == rB {
		goto aP
	}
	rC = m.G5
	if T != rC {
		goto c0
	}
aP:
	rD = m.G33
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
	rg = m.G11
	if bJ != rg {
		goto c2
	}
	if c == f {
		h = 1
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rh = m.G11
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
	q9 = m.G11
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
	rb = m.G33
	if S == rb {
		goto aQ
	}
	rc = m.G34
	if S == rc {
		goto aQ
	}
	rd = m.G5
	if S != rd {
		goto db
	}
aQ:
	re = m.G33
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
	rm = m.G15
	if bJ != rm {
		goto dd
	}
	if c != f {
		goto de
	}
	h = 1
	goto a
c3:
	rk = m.G12
	if h4 != rk {
		goto i
	}
	rl = Fn1302(m, c, f)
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
	rq = m.G17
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
	ro = m.G15
	if rn != ro {
		goto i
	}
	rp = m.Env.PyUnicode_Equal(m, c, f)
	a = m.M
	h = base.B2i32(rp != 0)
	goto a
df:
	rv = m.G25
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
	rr = m.G17
	if id == rr {
		rs = Fn1303(m, c, f)
		a = m.M
		h = rs
		goto a
	}
	rt = m.G25
	if id != rt {
		goto i
	}
	ru = Fn1304(m, c, f)
	a = m.M
	h = ru
	goto a
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rw = m.G25
	if ie == rw {
		rx = Fn1305(m, c, f)
		a = m.M
		h = rx
		goto a
	}
	ry = m.G17
	if ie != ry {
		goto i
	}
	rz = Fn1306(m, c, f)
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
	Fn975(m, c4)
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
	rQ = m.G15
	if ir == rQ {
		goto dk
	}
	rR = m.G5
	if at != rR {
		is = m.G1
		rS = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = is + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = rS
		rT = m.G26
		rU = *(*int32)(unsafe.Add(a, uint32(rT)))
		rV = m.Env.PyErr_Format(m, rU, is+26051, b+240)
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
	rY = Fn1001(m, bM, iy, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn975(m, rZ)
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
	Fn1044(m, iE, ey, ey)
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
	r4 = m.G26
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	m.Env.PyErr_SetString(m, r5, r3+98569)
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
	sg = m.G8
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
	iT = Fn1012(m, eB)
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
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jK + 26280
	sX = m.G39
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = m.Env.PyErr_Format(m, sY, jK+49410, b+192)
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
	sq = m.G36
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	m.Env.PyErr_SetString(m, sr, sp+63853)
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
	jq = Fn1307(m, eJ, sE)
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
	sx = m.G8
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
	eH = Fn1012(m, eG)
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
	sH = m.G22
	if ju != sH {
		jv = m.G1
		sI = *(*int32)(unsafe.Add(a, uint32(ju)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = jv + 7338
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = sI
		sJ = m.G26
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
		sL = m.Env.PyErr_Format(m, sK, jv+26051, b+224)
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
	sO = m.G15
	if jz == sO {
		goto bc
	}
	sP = m.G5
	if au == sP {
		goto bc
	}
	jA = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jA + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sQ
	sR = m.G26
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = m.Env.PyErr_Format(m, sS, jA+26051, b+208)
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
	sU = m.G37
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = Fn1033(m, jE, sV)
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
	tb = m.G8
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
	j8 = Fn1012(m, eS)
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
	tm = Fn1001(m, ki, kh, kj)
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
	tn = Fn1254(m, dg, ko)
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
	vM = m.G39
	aM = *(*int32)(unsafe.Add(a, uint32(vM)))
	vN = m.G38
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
	tz = m.G8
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
	e1 = Fn1012(m, e0)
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
	tM = Fn1001(m, aF, di, dj)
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
	tN = m.G16
	if kZ == tN {
		goto eN
	}
	tO = m.G22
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
	Fn975(m, bq)
	a = m.M
	Fn975(m, eZ)
	a = m.M
	Fn975(m, bp)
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
	vG = Fn1263(m)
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
	vI = m.G39
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_Format(m, vJ, vH+49410, b+176)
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
	dH = tZ + 26280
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
	tT = m.G39
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, tS+98481, b+144)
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
	k9 = 26280
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k8 + k9
	tW = m.G39
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, k8+49410, b+160)
	a = m.M
	cs = e9
	goto s
e3:
	k9 = 99017
	goto e4
eX:
	t1 = m.G1
	aH = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH == 0 {
		dG = 1
		dH = t1 + 99017
		cr = 0
		goto A
	}
	t2 = m.G1
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b4 == 0 {
		dG = 2
		dH = t2 + 26280
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	t3 = m.G1
	b5 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b5 == 0 {
		dG = 3
		dH = t3 + 26280
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b5
	t4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	t5 = Fn1266(m, t4, 4)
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
	Fn975(m, aI)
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
	uk = m.G33
	if i == uk {
		goto bF
	}
	ul = m.G34
	if i == ul {
		goto bF
	}
	um = m.G5
	if i != um {
		goto ff
	}
bF:
	un = m.G33
	lG = base.B2i32(i == un)
fg:
	if lG == 0 {
		goto fh
	}
	b9 = 0
	bv = Fn1176(m, i, b9, b9)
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
	W = Fn998(m, uu)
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
	ux = Fn1001(m, cb, lX, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ux
	Fn975(m, fq)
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
	uy = m.G16
	if l2 == uy {
		goto fo
	}
	uz = m.G22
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
	Fn975(m, bu)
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
	uP = Fn1254(m, e, bx)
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
	vg = m.G33
	if p == vg {
		goto bQ
	}
	vh = m.G34
	if p == vh {
		goto bQ
	}
	vi = m.G5
	if p != vi {
		goto fs
	}
bQ:
	vj = m.G33
	nf = base.B2i32(p == vj)
ft:
	if nf == 0 {
		goto at
	}
	ck = 0
	ng = Fn1176(m, p, ck, ck)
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
	bA = Fn998(m, vl)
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
	Z = Fn998(m, uR)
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
	uW = Fn1001(m, cf, mA, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uW
	Fn975(m, fA)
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
	Fn975(m, b8)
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
	aa = Fn998(m, u0)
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
	uq = m.G8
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
	fn = Fn1012(m, fm)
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
	uJ = Fn1263(m)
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
	mn = 26280
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mm + mn
	uK = m.G39
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, mm+49410, b+112)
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
	uC = m.G39
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+98481, b+80)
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
	ma = 26280
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l9 + ma
	uF = m.G39
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, l9+49410, b+96)
	a = m.M
	r = fs
	s = X
	goto b
fJ:
	ma = 99017
	goto fK
fD:
	mo = 0
	uN = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	uO = Fn1266(m, uN, 2)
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
	mn = 99017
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
	u7 = Fn1001(m, ch, mW, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	Fn975(m, fD)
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
	Fn975(m, bt)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	mZ = 1120
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[31])))
	av = Fn998(m, u9)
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
	u1 = Fn1263(m)
	a = m.M
	if u1 != 0 {
		D = mO
		E = by
		goto d
	}
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mQ + 26280
	u2 = m.G39
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, mQ+49410, b+128)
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
	vc = Fn1001(m, cj, m6, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vc
	Fn975(m, fI)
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
	vd = Fn1254(m, e, ci)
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
	aw = Fn998(m, vs)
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
	vB = Fn1001(m, aL, dD, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn975(m, vC)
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
	vD = Fn1254(m, aK, nA)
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
	Fn1009(m, f7+65843, 1106, f7+2354)
	a = m.M
	Fn1169(m, dh, b+268, b+260, b+264)
	a = m.M
	ov = 0
	vW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[33])))
	G = Fn998(m, vW)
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
	vR = m.G30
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
	vS = m.G30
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
	vT = m.G30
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
	Fn975(m, cu)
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
	v4 = m.G15
	if oB == v4 {
		goto gm
	}
	v5 = m.G5
	if ay != v5 {
		oC = m.G1
		v6 = *(*int32)(unsafe.Add(a, uint32(oB)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = oC + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = v6
		v7 = m.G26
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
		v9 = m.Env.PyErr_Format(m, v8, oC+26051, b+64)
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
	cw = Fn1001(m, cv, oI, oH)
	a = m.M
	Fn975(m, gc)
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
	Fn1044(m, cw, oO, oO)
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
func Fn1376(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, or, b, fe, ff, os, du, ot, bl, fg, fh, ou, ov, ow, fi, dv int32
	var ag, ox, oy, cd, dw, fj, fk, fl, fm, fn, aJ, fo, fp, fq, c, fr int32
	var fs, dx, ft, fu, fv, dy, bm, oz, oA, oB, oC, fw, fx, fy, oD, fz int32
	var oE, fA, oF, oG, r, bn, ax, fB, oH, dz, oI, bo, fC, fD, oJ, oK int32
	var oL, fE, S, oM, fF, oN, fG, oO, oP, G, dA, fH, fI, oQ, oR, ce int32
	var dB, fJ, fK, fL, fM, aK, bp, fN, fO, oS, oT, oU, fP, fQ, fR, fS int32
	var dC, T, oV, oW, fT, cf, fU, oX, fV, oY, oZ, o0, dD, cg, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, v, ah, o1, dE, ay, o2, f4, dF, f5, dG int32
	var f6, o3, f7, f8, f9, o4, dH, o5, bq, ga, gb, o6, o7, o8, dI, dJ int32
	var dK, ai, o9, pa, ch, ci, gc, gd, ge, gf, br, gg, aL, gh, p, gi int32
	var gj, cj, gk, gl, gm, pb, pc, gn, gp, ck, gq, pd, gr, cl, gs, gt int32
	var bs, pe, pf, pg, ph, dL, gu, gv, pi, pj, pk, dM, bt, gw, bu, gx int32
	var dN, dO, gy, gz, gA, s, gB, gC, dP, pl, dQ, aj, bv, gD, gE, gF int32
	var gG, pm, gH, gI, pn, po, pp, pq, pr, gJ, gK, e, d, gL, gM, gN int32
	var cm, gO, gP, gQ, cn, gR, gS, gT, co, gU, gV, dR, ps, pt, gW, cp int32
	var gX, pu, gY, pv, pw, px, cq, gZ, g0, py, pz, pA, g1, pB, g2, g3 int32
	var g4, cr, j, g5, g6, pC, g7, pD, pE, pF, pG, bw, dS, g8, g9, pH int32
	var ha, pI, pJ, pK, pL, pM, hb, pN, hc, pO, bx, hd, pP, he, by, hf int32
	var hg, hh, pQ, hi, pR, hj, pS, pT, dT, az, hk, hl, pU, dU, pV, bz int32
	var hm, hn, pW, pX, pY, ho, U, pZ, hp, p0, hq, p1, p2, H, dV, hr int32
	var hs, p3, p4, cs, ct, ht, hu, hv, hw, bA, aM, hx, hy, p5, p6, I int32
	var hz, hA, hB, hC, hD, hE, J, p7, p8, hF, cu, hG, p9, hH, qa, qb int32
	var qc, dW, cv, hI, hJ, hK, hL, hM, hN, hO, qd, hP, hQ, qe, hR, qf int32
	var hS, qg, qh, w, cw, hT, hU, qi, qj, V, hV, dX, hW, hX, hY, hZ int32
	var cx, qk, ql, aA, h0, h1, h2, qm, h3, qn, h4, qo, qp, h5, dY, h6 int32
	var h7, qq, qr, aN, dZ, d0, qs, qt, aO, h8, h9, ia, qu, ib, ic, d1 int32
	var id, ie, ig, qv, qw, qx, qy, qz, qA, qB, K, ih, ii, cy, aB, qC int32
	var qD, W, qE, qF, cz, cA, ij, ik, il, im, bB, in, d2, io, q, ip int32
	var iq, bC, ir, qG, qH, is, it, cB, iu, qI, iv, d3, iw, ix, bD, qJ int32
	var qK, qL, qM, d4, iy, iz, qN, qO, qP, bE, iA, d5, iB, d6, iC, iD int32
	var iE, t, iF, iG, d7, qQ, d8, aP, d9, iH, iI, iJ, iK, qR, iL, iM int32
	var qS, qT, qU, qV, qW, iN, iO, X, iP, iQ, ea, u, iR, iS, cC, qX int32
	var qY, qZ, q0, q1, iT, q2, iU, q3, q4, x, cD, iV, eb, q5, q6, Y int32
	var iW, ec, iX, iY, iZ, i0, cE, q7, q8, aC, i1, i2, i3, q9, i4, ra int32
	var i5, rb, rc, i6, i7, i8, i9, rd, re, rf, rg, ja, jb, jc, jd, cF int32
	var k, je, rh, jf, ri, rj, rk, rl, bF, ed, jg, jh, rm, ji, rn, ro int32
	var rp, rq, rr, jj, rs, jk, rt, bG, jl, jm, ru, jn, cG, jo, jp, ee int32
	var rv, jq, rw, jr, rx, ry, ef, bH, cH, rz, rA, ak, rB, js, rC, jt int32
	var rD, rE, y, ju, jv, rF, cI, jw, cJ, rG, rH, al, jx, rI, rJ, jy int32
	var rK, rL, rM, rN, rO, rP, aQ, bI, jz, jA, eg, eh, jB, jC, cK, aD int32
	var cL, cM, rQ, rR, jD, jE, jF, jG, ei, bJ, cN, rS, jH, jI, jJ, jK int32
	var jL, rT, jM, rU, jN, rV, rW, jO, jP, jQ, rX, jR, rY, jS, rZ, r0 int32
	var jT, jU, ej, jV, r1, r2, am, r3, r4, bK, bL, jW, jX, ek, el, jY int32
	var jZ, bM, aE, cO, cP, bN, j0, j1, j2, j3, j4, r5, r6, aR, em, en int32
	var r7, r8, aS, j5, j6, j7, r9, j8, j9, bO, sa, sb, Z, bP, ka, kb int32
	var kc, sc, sd, se, sf, sg, sh, si, bQ, sj, sk, aT, aU, kd, ke, eo int32
	var ep, kf, kg, aF, bR, cQ, cR, aV, kh, ki, kj, kk, cS, sl, kl, km int32
	var kn, eq, er, es, ko, kp, kq, kr, ks, kt, l, n, aW, aX, aY, ku int32
	var kv, kw, kx, ky, kz, cT, aZ, a0, a1, sm, sn, so, bS, kA, a2, kB int32
	var a3, kC, cU, bT, kD, kE, sp, sq, an, sr, kF, ss, kG, st, su, aG int32
	var kH, kI, kJ, sv, kK, kL, a4, et, kM, sw, kN, sx, sy, eu, sz, sA int32
	var ao, sB, kO, sC, kP, sD, sE, L, kQ, kR, sF, cV, kS, kT, sG, sH int32
	var ap, kU, sI, sJ, kV, sK, sL, sM, sN, kW, sO, sP, ev, ew, kX, kY int32
	var kZ, k0, k1, ex, bU, k2, a5, k3, k4, k5, k6, k7, cW, sQ, k8, k9 int32
	var la, lb, ey, lc, sR, sS, aq, sT, sU, bV, bW, ld, le, ez, eA, lf int32
	var lg, aH, bX, cX, cY, cZ, lh, li, lj, lk, ll, lm, eB, ln, lo, eC int32
	var lp, lq, eD, lr, ls, sV, sW, sX, eE, eF, lt, lu, lv, a6, a7, a8 int32
	var a9, sY, sZ, s0, lw, lx, ly, s1, eG, s2, bY, lz, lA, s3, s4, s5 int32
	var lB, eH, ar, s6, s7, c0, c1, lC, lD, lE, lF, lG, lH, bZ, lI, b0 int32
	var c2, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, c3, f, g int32
	var eI, eJ, eK, lV, z, A, c4, lW, lX, lY, lZ, c5, l1, l2, l3, l4 int32
	var as, eL, l5, ba, l6, bb, l7, aa, i, l8, s8, eM, s9, b1, l9, ma int32
	var ta, tb, tc, mb, ab, td, mc, te, md, tf, tg, o, me, mf, mg, th int32
	var ti, tj, tk, mh, tl, mi, eN, mj, eO, eP, mk, ml, eQ, mm, tm, b2 int32
	var mn, eR, eS, mo, tn, mp, eT, bc, to, tp, tq, c6, eU, mq, eV, mr int32
	var tr, ms, eW, mt, ts, mu, b3, eX, tt, c7, mv, mw, tu, tv, c8, mx int32
	var my, mz, mA, mB, mC, bd, eY, mD, tw, mE, tx, ty, h, mF, tz, eZ int32
	var tA, b4, mG, mH, tB, tC, tD, mI, ac, tE, mJ, tF, mK, tG, tH, N int32
	var mL, mM, tI, be, mN, tJ, tK, e0, at, mO, mP, mQ, mR, tL, tM, mS int32
	var tN, tO, tP, tQ, tR, tS, c9, e1, mT, mU, mV, mW, mX, b5, bf, mY int32
	var B, mZ, m0, m1, m2, m3, m4, m5, tT, tU, m6, da, m7, tV, m8, tW int32
	var tX, tY, m9, db, na, nb, nc, nd, ne, nf, ng, tZ, e2, t0, b6, nh int32
	var ni, t1, t2, t3, nj, e3, au, t4, t5, dc, e4, nk, nl, nm, nn, b7 int32
	var bg, no, np, dd, nq, nr, ns, nt, nu, e5, nv, nw, nx, e6, ny, nz int32
	var e7, nA, nB, e8, nC, nD, nE, de, t6, nF, df, dg, nG, nH, nI, nJ int32
	var b8, nK, nL, bh, bi, nM, nN, nO, nP, nQ, O, P, Q, R, nR, dh int32
	var t7, di, dj, nS, nT, nU, nV, nW, nX, nY, bj, bk, nZ, n0, n1, e9 int32
	var ad, C, D, ae, af, E, F, av, dk, n2, n3, n4, n5, dl, n6, n7 int32
	var n8, n9, dm, oa, ob, oc, od, oe, of, dn, og, oh, oi, fa, oj, ok int32
	var fb, ol, t8, do, dp, fc, fd, dq, om, b9, ca, cb, dr, ds, dt, on int32
	var oo, aw, cc, op, oq int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ph, pk, pp, qz, qM, qP, qU, rN, sg, sN, tv, tQ
	aI = 0
	or = m.G0
	b = or - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe + 1
ck:
	ff = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[0])))
	du = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[35])))
	ot = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, os, du, ot)
	a = m.M
	if bl == 0 {
		goto cl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fg + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	ag = bl
cn:
	ox = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	oy = m.G32
	if ox == oy {
		goto co
	}
	fn = ag
	aJ = 0
	fo = b + 172
	fp = -2147483648
cp:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	c = Fn1001(m, fn, fo, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	if aJ == fq {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ft = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
at:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fv
	if c != 0 {
		goto cq
	}
	dy = fv
au:
	bm = 0
	ad = l0
	C = dy
	D = bm
	ae = bm
	af = bm
	E = bm
	F = bm
	av = 2710
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dk == 0 {
		goto y
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < n2 {
		goto y
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = n3
	if n3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < n4 {
		goto z
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = n5
	if n5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dl == 0 {
		goto A
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < n6 {
		goto A
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = n7
	if n7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n8 {
		goto B
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n9
	if n9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dm == 0 {
		goto C
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oa {
		goto C
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ob
	if ob != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
C:
	if F == 0 {
		goto D
	}
	oc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oc {
		goto D
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = od
	if od != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	oe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oe {
		goto E
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = of
	if of != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dn == 0 {
		goto F
	}
	og = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < og {
		goto F
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oh
	if oh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
F:
	oi = m.G1
	Fn1009(m, oi+40014, av, oi+2354)
	a = m.M
	fa = 0
	if ae == fa {
		b9 = ad
		ca = fa
		cb = af
		goto G
	}
	oj = ad
	ok = fa
	fb = ae
	ol = af
cr:
	t8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	do = oj
	dp = ok
	fc = t8
	fd = fb
	dq = ol
cs:
	if 1073741823 < fc {
		b9 = do
		ca = dp
		cb = dq
		goto G
	}
	om = fc + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = om
	if om != 0 {
		b9 = do
		ca = dp
		cb = dq
		goto G
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	b9 = do
	ca = dp
	cb = dq
G:
	if cb == 0 {
		aw = b9
		cc = ca
		goto n
	}
	dr = b9
	ds = ca
	dt = cb
ct:
	on = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < on {
		aw = dr
		cc = ds
		goto n
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oo
	if oo != 0 {
		aw = dr
		cc = ds
		goto n
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	aw = dr
	cc = ds
n:
	if aw == 0 {
		goto H
	}
	op = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < op {
		goto H
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oq
	if oq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	m.G0 = b + 208
	return cc
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oz = m.G33
	if l0 == oz {
		goto av
	}
	oA = m.G34
	if l0 == oA {
		goto av
	}
	oB = m.G5
	if l0 != oB {
		goto cu
	}
av:
	oC = m.G33
	fy = base.B2i32(l0 == oC)
cv:
	if fy != 0 {
		goto cw
	}
	oD = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[12])))
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if fA == 0 {
		goto cx
	}
	oF = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	r = oF
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	bn = 0
	ax = 2712
	if r == bn {
		bj = bn
		bk = ax
		goto f
	}
	fB = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[0])))
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[4])))
	oI = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, oH, dz, oI)
	a = m.M
	if bo == 0 {
		goto cz
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fC {
		S = bo
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fC + 1
	S = bo
aw:
	oM = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[36])))
	oN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if fG == 0 {
		goto cA
	}
	oO = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, S, fF)
	a = m.M
	G = oO
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = G
	if G != 0 {
		goto cC
	}
	dA = 0
	ad = l0
	C = bn
	D = dA
	ae = c
	af = dA
	E = S
	F = dA
	av = ax
	goto e
cl:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto ax
	}
	ou = m.G8
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_GivenExceptionMatches(m, fh, ov)
	a = m.M
	if ow != 0 {
		goto cD
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fi
	dy = fi
	goto au
ax:
	dv = Fn1012(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dv
	if dv != 0 {
		ag = dv
		goto cn
	}
	dy = 0
	goto au
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
co:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fj {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = fj + 1
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	fl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fl {
		goto ay
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	fn = cd
	aJ = dw
	fo = b + 168
	fp = 1
	goto cp
az:
	e9 = 0
	ad = l0
	C = nZ
	D = e9
	ae = c
	af = e9
	E = e9
	F = n0
	av = n1
	goto e
f:
	nZ = bj
	n0 = 0
	n1 = bk
	goto az
cu:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cv
	}
	bj = fw
	bk = 2711
	goto f
c:
	nR = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dh = *(*int32)(unsafe.Add(a, uint32(nR)))
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(nR))) = t7
	di = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dh == 0 {
		goto I
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nS {
		goto I
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nT
	if nT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
I:
	if dj == 0 {
		goto J
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < nU {
		goto J
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nV
	if nV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
J:
	nW = 0
	if di == nW {
		goto K
	}
	nX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nX {
		goto K
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nY
	if nY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
K:
	ad = l0
	C = O
	D = P
	ae = c
	af = 0
	E = Q
	F = nW
	av = R
	goto e
aA:
	nQ = 0
	O = nO
	P = nQ
	Q = nQ
	R = nP
	goto c
aB:
	nO = 0
	nP = 2717
	goto aA
aC:
	nN = 0
	O = nN
	P = bd
	Q = nN
	R = nM
	goto c
aD:
	O = 0
	P = bd
	Q = h
	R = 2718
	goto c
g:
	oj = bh
	ok = c
	fb = c
	ol = bi
	goto cr
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c4 == 0 {
		goto L
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lW {
		goto L
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lX
	if lX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
L:
	if A == 0 {
		goto M
	}
	lY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lY {
		goto M
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lZ
	if lZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c5 == 0 {
		goto N
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l1 {
		goto N
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = l2
	if l2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	if z == 0 {
		goto O
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < l3 {
		goto O
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = l4
	if l4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	as = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = as
	if as != 0 {
		goto cG
	}
	l5 = 0
	aa = l5
	i = l5
P:
	l8 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[0])))
	eM = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[4])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, s8, eM, s9)
	a = m.M
	if b1 == 0 {
		goto cH
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l9 {
		ab = b1
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = l9 + 1
	ab = b1
aE:
	td = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[5])))
	te = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	md = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if md == 0 {
		goto cI
	}
	tf = m.T0[md].(func(*base.Module, int32, int32) int32)(m, ab, mc)
	a = m.M
	o = tf
cJ:
	if o != 0 {
		goto cK
	}
	me = 0
	O = me
	P = ab
	Q = me
	R = 2717
	goto c
Q:
	lV = 0
	ad = d
	C = eI
	D = lV
	ae = c
	af = e
	E = lV
	F = eJ
	av = eK
	goto e
a:
	eI = f
	eJ = 0
	eK = g
	goto Q
o:
	f = 0
	g = c3
	goto a
aF:
	do = lS
	dp = c
	fc = lT
	fd = c
	dq = lU
	goto cs
cw:
	v = b + 172
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dE = o1
cL:
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	if ay == 0 {
		goto cM
	}
	o2 = m.G5
	if ay != o2 {
		goto cN
	}
cM:
	f4 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if f4 != 0 {
		dE = f4
		goto cL
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	f7 = dF
cO:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f7
	f9 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[0])))
	dH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[37])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, o4, dH, o5)
	a = m.M
	if bq == f8 {
		goto cP
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ga {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ga + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	ai = bq
cR:
	o9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pa = m.G32
	if o9 == pa {
		goto cS
	}
	br = ai
	gg = -2147483647
	aL = 0
	gh = v
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	p = Fn1001(m, br, gh, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	if aL == 0 {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gj
	if gj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
R:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	gk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gk {
		goto aG
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gl
	if gl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	if p == 0 {
		dM = cj
		goto S
	}
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pb = m.G16
	if gm == pb {
		goto cU
	}
	pc = m.G22
	if gm != pc {
		goto cV
	}
	gn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gn != 2 {
		bs = gn
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gq {
		gr = gp
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gq + 1
	pd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gr = pd
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gs {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gs + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	dN = ck
	dO = cl
aI:
	gy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e = dN
	d = dO
T:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto aK
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	if gM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gN
	cm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cm == gN {
		goto U
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
U:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn == gQ {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
V:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gT
	co = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if co == gT {
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gU {
		goto W
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gV
	if gV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dR
	ps = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pt = m.G22
	if ps != pt {
		goto cY
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW <= cp {
		goto aL
	}
	if cp <= gW>>1 {
		goto aL
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	pu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pu+cp<<2))) = e
p:
	py = m.G5
	pz = m.G34
	pA = m.G33
	g1 = base.B2i32(d == pA) | (base.B2i32(d == pz) | base.B2i32(d == py))
	if g1 != 1 {
		goto c0
	}
	pB = m.G33
	g4 = base.B2i32(d == pB)
c1:
	if g4 == 0 {
		goto c2
	}
	cr = 0
	j = Fn1176(m, d, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	g5 = 2725
	if j == cr {
		f = cr
		g = g5
		goto a
	}
	g6 = 0
	pC = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[38])))
	if j == g7 {
		by = g6
		goto q
	}
	pD = m.G5
	if j != pD {
		goto c3
	}
	by = 1
q:
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hh
	if by == hh {
		goto c4
	}
c2:
	pQ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[12])))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if hj == 0 {
		goto c5
	}
	pS = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	dT = pS
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	az = 2726
	if dT != 0 {
		goto c7
	}
	eI = 0
	eJ = dR
	eK = az
	goto Q
cx:
	oG = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	r = oG
	goto cy
cz:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c8
	}
	oJ = m.G8
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, fD, oK)
	a = m.M
	if oL == 0 {
		bj = bn
		bk = ax
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fE = Fn1012(m, dz)
	a = m.M
	if fE == 0 {
		bj = bn
		bk = ax
		goto f
	}
	S = fE
	goto aw
cA:
	oP = m.Env.PyObject_GetAttr(m, S, fF)
	a = m.M
	G = oP
	goto cB
cC:
	fH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	oQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oR = m.G32
	if oQ == oR {
		goto c9
	}
	aK = 0
	bp = G
	fN = b + 172
	fO = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oT
	oU = Fn1001(m, bp, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oU
	if aK == 0 {
		goto X
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
X:
	fR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aO:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	T = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T == dC {
		bj = dC
		bk = ax
		goto f
	}
	oV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oW = m.G22
	if oV != oW {
		goto db
	}
	fT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fT <= cf {
		goto aP
	}
	if cf <= fT>>1 {
		goto aP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf + 1
	oX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(oX+cf<<2))) = T
r:
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f0 {
		goto aR
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f1
	if f1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f2 <= 1073741823 {
		goto dd
	}
	aw = l0
	cc = c
	goto n
c9:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fJ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fJ + 1
de:
	fK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fK {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fK + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ce
	fL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	aK = dB
	bp = ce
	fN = b + 168
	fO = 2
	goto da
db:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	dD = 0
	cg = m.Env.PyObject_VectorcallMethod(m, o0, b+168, int32(-2147483646), dD)
	a = m.M
	if cg == dD {
		bj = dD
		bk = ax
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fW {
		goto r
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fX
	if fX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto r
aP:
	fV = 0
	oY = m.Env.PyList_Append(m, r, T)
	a = m.M
	if fV <= oY {
		goto r
	}
	nZ = 0
	n0 = fV
	n1 = ax
	goto az
dd:
	f3 = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	lS = l0
	lT = f3
	lU = 0
	goto aF
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f5 + 1
dg:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	f6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < f6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = f6 + 1
dh:
	o3 = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	f7 = o3
	goto cO
cP:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto aT
	}
	o6 = m.G8
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_GivenExceptionMatches(m, gb, o7)
	a = m.M
	if o8 != 0 {
		goto di
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dI
	z = dI
	A = dI
	goto d
aT:
	dJ = Fn1012(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	dK = 0
	if dJ == dK {
		z = dK
		A = dK
		goto d
	}
	ai = dJ
	goto cR
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cS:
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gc {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gc + 1
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gd {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gd + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	ge = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	br = ci
	gg = 2
	aL = ch
	gh = b + 168
	goto cT
cV:
	gA = 0
	s = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if s == gA {
		z = cj
		A = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dP
	pl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(pl)+112))
	aj = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aj == dP {
		gD = dP
		goto dl
	}
	bv = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
	if bv != 0 {
		goto dm
	}
	gD = 1
dl:
	gE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	gG = 0
	pm = Fn1263(m)
	a = m.M
	if pm != 0 {
		z = aj
		A = gG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gD
	gH = m.G1
	if aj != 0 {
		goto dn
	}
	gI = 26280
do:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gH + gI
	pn = m.G39
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_Format(m, po, gH+49410, b+160)
	a = m.M
	z = aj
	A = gG
	goto d
dp:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	gw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gw {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gw + 1
dq:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	gx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gx {
		dN = bt
		dO = bu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gx + 1
	dN = bt
	dO = bu
	goto aI
S:
	z = dM
	A = 0
	goto d
aH:
	if bs < 3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	pe = m.G1
	pf = m.G39
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+98481, b+128)
	a = m.M
	z = cj
	A = 0
	goto d
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gt == 2 {
		goto dp
	}
	bs = gt
	goto aH
dr:
	dL = 0
	if bs < dL {
		dM = dL
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	gu = m.G1
	if bs == 1 {
		goto ds
	}
	gv = 26280
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	pi = m.G39
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_Format(m, pj, gu+49410, b+144)
	a = m.M
	dM = dL
	goto S
ds:
	gv = 99017
	goto dt
dm:
	pq = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pr = Fn1266(m, pq, 2)
	a = m.M
	if 0 <= pr {
		goto du
	}
	z = aj
	A = s
	goto d
dn:
	gI = 99017
	goto do
du:
	gJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gJ {
		e = aj
		d = bv
		goto T
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gK
	if gK != 0 {
		e = aj
		d = bv
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = aj
	d = bv
	goto T
cY:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cq = m.Env.PyObject_VectorcallMethod(m, px, b+168, int32(-2147483646), int32(0))
	a = m.M
	if cq != 0 {
		goto dv
	}
	eI = 0
	eJ = dR
	eK = 2722
	goto Q
aL:
	gY = 0
	pv = m.Env.PyList_Append(m, c, e)
	a = m.M
	if gY <= pv {
		goto p
	}
	f = gY
	g = 2722
	goto a
dv:
	gZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gZ {
		goto p
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = g0
	if g0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto p
c0:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto c1
	}
	f = g2
	g = 2725
	goto a
aX:
	if lw == 0 {
		goto aY
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lx
	ly = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[41])))
	s2 = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, s1, eG, s2)
	a = m.M
	if bY == lx {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lz {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	ar = bY
dy:
	s6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s7 = m.G32
	if s6 == s7 {
		goto dz
	}
	lG = -2147483646
	lH = 0
	bZ = ar
	lI = v
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lH
	b0 = Fn1001(m, bZ, lI, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c2 == 0 {
		goto Y
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lJ {
		goto Y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lK
	if lK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
Y:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lM {
		goto aZ
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lN
	if lN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if b0 != 0 {
		goto dB
	}
	f = lL
	g = 2729
	goto a
c4:
	qe = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[42])))
	qf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if hS == 0 {
		goto dC
	}
	qg = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, e, hR)
	a = m.M
	w = qg
dD:
	cw = 2731
	if w == 0 {
		c3 = cw
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hT {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hT + 1
dE:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hU
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	V = m.Env.PyObject_VectorcallMethod(m, qj, b+168, int32(-2147483647), hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	hV = *(*int32)(unsafe.Add(a, uint32(w)))
	if hV < 1073741824 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
Z:
	if V == 0 {
		c3 = cw
		goto o
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hZ {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hZ + 1
dG:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[44])))
	aA = m.Env.PyObject_VectorcallMethod(m, ql, b+168, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	Fn975(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	h0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h2
	if aA == h2 {
		f = cx
		g = cw
		goto a
	}
	qm = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[45])))
	qn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if h4 == 0 {
		goto dH
	}
	qo = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, c, h3, aA)
	a = m.M
	h5 = qo
dI:
	dY = 0
	if h5 < dY {
		f = dY
		g = cw
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h6 {
		goto a1
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h7
	if h7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a1:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[30])))
	aN = Fn998(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	dZ = 2732
	if aN == 0 {
		f = dY
		g = dZ
		goto a
	}
	d0 = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[46])))
	aO = Fn1008(m, aN, qt, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	if aO == d0 {
		f = d0
		g = dZ
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h8 {
		goto a2
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9
	if h9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ia
	qu = Fn1254(m, c, aO)
	a = m.M
	if qu == -1 {
		f = ia
		g = dZ
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ib {
		goto a3
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ic
	if ic != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	id = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+56))
	if ie == d1 {
		goto dJ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if ig != 0 {
		goto dK
	}
dJ:
	qv = *(*int32)(unsafe.Add(a, uint32(id)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qv
	qw = m.G1
	qx = m.G26
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+62991, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = d1
	g = 2733
	goto a
c3:
	pE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pF = m.G15
	if pE != pF {
		goto dL
	}
	pG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if pG != 1 {
		goto dM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dS = bw & 32
	g8 = int32(uint32(bw)>>2) & 7
	if g8 == 1 {
		goto dN
	}
	if g8 != 2 {
		goto dO
	}
	if dS == 0 {
		goto dP
	}
	if bw&64 != 0 {
		goto dQ
	}
	g9 = 28
dR:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(j+g9))))
	bx = pH
s:
	if bx == 47 {
		by = g6
		goto q
	}
dM:
	by = 1
	goto q
dL:
	hd = 0
	pP = m.Env.PyObject_RichCompare(m, j, g7, int32(3))
	a = m.M
	he = Fn1191(m, pP)
	a = m.M
	if he < hd {
		f = hd
		g = g5
		goto a
	}
	by = he
	goto q
dO:
	if dS == 0 {
		goto dS
	}
	if bw&64 != 0 {
		goto dT
	}
	hb = 28
dU:
	hc = j + hb
dV:
	pO = *(*int32)(unsafe.Add(a, uint32(hc)))
	bx = pO
	goto s
dP:
	pL = *(*int32)(unsafe.Add(a, uint32(j)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bx = pM
	goto s
dN:
	if dS == 0 {
		goto dW
	}
	if bw&64 != 0 {
		goto dX
	}
	ha = 28
dY:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(j+ha))))
	bx = pI
	goto s
dQ:
	g9 = 20
	goto dR
dW:
	pJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bx = pK
	goto s
dX:
	ha = 20
	goto dY
dS:
	pN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	hc = pN
	goto dV
dT:
	hb = 20
	goto dU
c5:
	pT = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	dT = pT
	goto c6
c7:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	dU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[4])))
	pV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, pU, dU, pV)
	a = m.M
	if bz == hk {
		goto dZ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hm {
		U = bz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm + 1
	U = bz
a4:
	pZ = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[13])))
	p0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hq == 0 {
		goto d0
	}
	p1 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, U, hp)
	a = m.M
	H = p1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H != 0 {
		goto d2
	}
	dV = 0
	ad = d
	C = dV
	D = U
	ae = c
	af = e
	E = dV
	F = dV
	av = az
	goto e
dZ:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto d3
	}
	pW = m.G8
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY == 0 {
		c3 = az
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ho = Fn1012(m, dU)
	a = m.M
	if ho == 0 {
		c3 = az
		goto o
	}
	U = ho
	goto a4
d0:
	p2 = m.Env.PyObject_GetAttr(m, U, hp)
	a = m.M
	H = p2
	goto d1
d2:
	hr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hr {
		goto a5
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hs
	if hs != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	p3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p4 = m.G32
	if p3 == p4 {
		goto d4
	}
	bA = H
	aM = 0
	hx = -2147483647
	hy = v
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p6
	I = Fn1001(m, bA, hy, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	if aM == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hC {
		goto a6
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hD
	if hD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hE
	if I == hE {
		f = hB
		g = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+200))
	p7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p8 = m.G22
	if p7 != p8 {
		goto d6
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hF <= cu {
		goto a7
	}
	if cu <= hF>>1 {
		goto a7
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hG + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cu + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(p9+cu<<2))) = I
t:
	hK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto a9
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hO
	if g1 == hO {
		goto d8
	}
	qd = m.G33
	lw = base.B2i32(d == qd)
	goto aX
d4:
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ht {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht + 1
d9:
	hu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hu {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hu + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		goto ba
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	bA = ct
	aM = cs
	hx = 2
	hy = b + 168
	goto d5
d6:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	dW = 0
	cv = m.Env.PyObject_VectorcallMethod(m, qc, b+168, int32(-2147483646), dW)
	a = m.M
	if cv == dW {
		f = dW
		g = az
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hI {
		goto t
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hJ
	if hJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto t
a7:
	hH = 0
	qa = m.Env.PyList_Append(m, J, I)
	a = m.M
	if qa < hH {
		f = hH
		g = az
		goto a
	}
	goto t
d8:
	hP = 0
	hQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if hP <= hQ {
		lw = hQ
		goto aX
	}
	f = hP
	g = 2728
	goto a
dC:
	qh = m.Env.PyObject_GetAttr(m, e, hR)
	a = m.M
	w = qh
	goto dD
dF:
	dX = hV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX == 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hX = dX
ec:
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hY
	if hY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto Z
eb:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto Z
	}
	hX = hW
	goto ec
dH:
	qp = m.Env.PyObject_SetAttr(m, c, h3, aA)
	a = m.M
	h5 = qp
	goto dI
dK:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[48])))
	K = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, d, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K
	if K == 0 {
		f = 0
		g = 2733
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bb
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1272(m, aB, b+184, b+188, b+192)
	a = m.M
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[37])))
	W = Fn998(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	if W == cy {
		aZ = cy
		a0 = cy
		goto h
	}
	qE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qF = m.G32
	if qE == qF {
		goto ed
	}
	bB = W
	in = -2147483647
	d2 = 0
	io = v
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d2
	q = Fn1001(m, bB, io, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	Fn975(m, d2)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ip {
		goto bc
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iq
	if iq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bc:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	if q == bC {
		cT = bC
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qG = m.G16
	if ir == qG {
		goto ef
	}
	qH = m.G22
	if ir != qH {
		goto eg
	}
	is = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if is != 2 {
		bD = is
		goto bd
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iu {
		iv = it
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iu + 1
	qI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iv = qI
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	d3 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iw {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iw + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	d6 = cB
be:
	iC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iC {
		goto bf
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iD
	if iD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	X = d6
ab:
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	u = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iR {
		goto bh
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iS
	if iS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bh:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cC
	qX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn975(m, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	qY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn975(m, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn975(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	q0 = Fn1254(m, c, X)
	a = m.M
	if q0 != -1 {
		goto ej
	}
	aW = ea
	aX = 0
	aY = 2741
i:
	ku = 0
	kv = aW
	kw = ku
	kx = ku
	ky = aX
	kz = aY
ek:
	ad = u
	C = kv
	D = kw
	ae = c
	af = X
	E = kx
	F = ky
	av = kz
	goto e
h:
	Fn975(m, aZ)
	a = m.M
	a1 = 0
	Fn975(m, a1)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn975(m, sm)
	a = m.M
	Fn975(m, a0)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn975(m, sn)
	a = m.M
	Fn975(m, a1)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn975(m, so)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
	if bS != 0 {
		goto el
	}
	kA = 0
	cU = kA
	bT = kA
ac:
	kD = 0
	kE = 2736
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[4])))
	an = Fn998(m, sq)
	a = m.M
	if an == kD {
		lj = kE
		goto bi
	}
	sr = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[5])))
	ss = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if kG == 0 {
		goto em
	}
	st = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, an, kF)
	a = m.M
	aG = st
en:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aG
	if aG != 0 {
		goto eo
	}
	kH = 0
	a6 = kH
	a7 = an
	a8 = kH
	a9 = kE
j:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn1268(m, aB, sY, sZ, s0)
	a = m.M
	ad = K
	C = a6
	D = a7
	ae = c
	af = e
	E = kD
	F = a8
	av = a9
	goto e
ed:
	cz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ij {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ij + 1
ep:
	ik = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ik {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ik + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	il = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	bB = cA
	in = 2
	d2 = cz
	io = b + 168
	goto ee
u:
	aZ = cT
	a0 = 0
	goto h
eg:
	iE = 0
	t = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if t == iE {
		aZ = bC
		a0 = iE
		goto h
	}
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		goto bk
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d7
	qQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(qQ)+112))
	aP = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aP == d7 {
		iH = d7
		goto er
	}
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d9
	if d9 != 0 {
		goto es
	}
	iH = 1
er:
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto bl
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iJ
	if iJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	iK = 0
	qR = Fn1263(m)
	a = m.M
	if qR != 0 {
		cT = iK
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iH
	iL = m.G1
	if aP != 0 {
		goto et
	}
	iM = 26280
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iL + iM
	qS = m.G39
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, iL+49410, b+112)
	a = m.M
	aZ = iK
	a0 = 0
	goto h
ev:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	iA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iA {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iA + 1
ew:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d5
	iB = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iB {
		d6 = bE
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iB + 1
	d6 = bE
	goto be
bd:
	if bD < 3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qJ = m.G1
	qK = m.G39
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, qJ+98481, b+80)
	a = m.M
	aZ = bC
	a0 = 0
	goto h
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ix == 2 {
		goto ev
	}
	bD = ix
	goto bd
ex:
	d4 = 0
	if bD < d4 {
		cT = d4
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	iy = m.G1
	if bD == 1 {
		goto ey
	}
	iz = 26280
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	qN = m.G39
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_Format(m, qO, iy+49410, b+96)
	a = m.M
	cT = d4
	goto u
ey:
	iz = 99017
	goto ez
es:
	qV = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	qW = Fn1266(m, qV, 2)
	a = m.M
	if 0 <= qW {
		goto eA
	}
	aZ = d9
	a0 = t
	goto h
et:
	iM = 99017
	goto eu
eA:
	iN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iN {
		X = aP
		goto ab
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	if iO != 0 {
		X = aP
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	X = aP
	goto ab
ej:
	q1 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[42])))
	q2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if iU == 0 {
		goto eB
	}
	q3 = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, X, iT)
	a = m.M
	x = q3
eC:
	cD = 2742
	if x == 0 {
		l = ea
		n = cD
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iV + 1
eD:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	Y = m.Env.PyObject_VectorcallMethod(m, q6, b+168, int32(-2147483647), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	iW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iW {
		goto ad
	}
	ec = iW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		iY = ec
		goto eE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iX {
		goto ad
	}
	iY = iX
eE:
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iZ
	if iZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if Y == 0 {
		l = eb
		n = cD
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = i0 + 1
eF:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[44])))
	aC = m.Env.PyObject_VectorcallMethod(m, q8, b+168, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn975(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i1 {
		goto bm
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i2
	if i2 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bm:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i3
	if aC == i3 {
		l = cE
		n = cD
		goto b
	}
	q9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[49])))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(ra)+76))
	if i5 == 0 {
		goto eG
	}
	rb = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, c, i4, aC)
	a = m.M
	i6 = rb
eH:
	i7 = 0
	if i6 < i7 {
		l = i7
		n = cD
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i8 {
		goto bn
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i9
	if i9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	rd = m.G33
	if u == rd {
		goto bo
	}
	re = m.G34
	if u == re {
		goto bo
	}
	rf = m.G5
	if u != rf {
		goto eI
	}
bo:
	rg = m.G33
	jc = base.B2i32(u == rg)
eJ:
	if jc != 0 {
		goto eK
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
eL:
	Fn975(m, 0)
	a = m.M
bp:
	bh = u
	bi = X
	goto g
eB:
	q4 = m.Env.PyObject_GetAttr(m, X, iT)
	a = m.M
	x = q4
	goto eC
b:
	aW = l
	aX = 0
	aY = n
	goto i
eG:
	rc = m.Env.PyObject_SetAttr(m, c, i4, aC)
	a = m.M
	i6 = rc
	goto eH
eI:
	ja = 0
	jb = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ja <= jb {
		jc = jb
		goto eJ
	}
	aW = ja
	aX = 0
	aY = 2743
	goto i
bq:
	kt = 0
	aW = kt
	aX = kt
	aY = ks
	goto i
eK:
	cF = 0
	k = Fn1176(m, u, cF, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	je = 2745
	if k == cF {
		l = cF
		n = je
		goto b
	}
	rh = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[50])))
	if k != jf {
		goto eM
	}
	cG = 0
ae:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto br
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jp
	if jp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
br:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ee
	if cG == ee {
		goto eN
	}
	rv = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[12])))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jr == 0 {
		goto eO
	}
	rx = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, c, jq)
	a = m.M
	ef = rx
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ef
	bH = 2746
	if ef == 0 {
		ks = bH
		goto bq
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[4])))
	ak = Fn998(m, rA)
	a = m.M
	if ak == cH {
		l = cH
		n = bH
		goto b
	}
	rB = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[13])))
	rC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	if jt == 0 {
		goto eQ
	}
	rD = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, ak, js)
	a = m.M
	y = rD
eR:
	if y == 0 {
		aW = cH
		aX = ak
		aY = bH
		goto i
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ju {
		goto bs
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jv
	if jv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	rF = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[51])))
	jw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = jw + 1
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[7])))
	al = m.Env.PyObject_VectorcallMethod(m, rH, b+168, int32(-2147483646), cJ)
	a = m.M
	Fn975(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	if al != 0 {
		goto eT
	}
	eq = cJ
	er = y
	es = 2748
bt:
	ko = eq
	kp = er
	kq = 0
	kr = es
eU:
	kv = ko
	kw = kp
	kx = 0
	ky = kq
	kz = kr
	goto ek
eM:
	ri = m.G5
	if k == ri {
		cG = 1
		goto ae
	}
	rj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rk = m.G15
	if rj != rk {
		goto eV
	}
	rl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if rl != 1 {
		goto eW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = bF & 32
	jg = int32(uint32(bF)>>2) & 7
	if jg == 1 {
		goto eX
	}
	if jg != 2 {
		goto eY
	}
	if ed == 0 {
		goto eZ
	}
	if bF&64 != 0 {
		goto e0
	}
	jh = 28
e1:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(k+jh))))
	bG = rm
v:
	if bG == 59 {
		jl = 2
		goto e2
	}
eW:
	jl = 3
e2:
	cG = base.B2i32(3 == jl)
	goto ae
eV:
	jm = 0
	ru = m.Env.PyObject_RichCompare(m, k, jf, int32(3))
	a = m.M
	jn = Fn1191(m, ru)
	a = m.M
	if jn < jm {
		l = jm
		n = je
		goto b
	}
	cG = jn
	goto ae
eY:
	if ed == 0 {
		goto e3
	}
	if bF&64 != 0 {
		goto e4
	}
	jj = 28
e5:
	jk = k + jj
e6:
	rt = *(*int32)(unsafe.Add(a, uint32(jk)))
	bG = rt
	goto v
eZ:
	rq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(rq))))
	bG = rr
	goto v
eX:
	if ed == 0 {
		goto e7
	}
	if bF&64 != 0 {
		goto e8
	}
	ji = 28
e9:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(k+ji))))
	bG = rn
	goto v
e0:
	jh = 20
	goto e1
e7:
	ro = *(*int32)(unsafe.Add(a, uint32(k)+28))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro))))
	bG = rp
	goto v
e8:
	ji = 20
	goto e9
e3:
	rs = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jk = rs
	goto e6
e4:
	jj = 20
	goto e5
eN:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[30])))
	aR = Fn998(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	em = 2755
	if aR == 0 {
		l = ee
		n = em
		goto b
	}
	en = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[52])))
	aS = Fn1008(m, aR, r8, en)
	a = m.M
	if aS == en {
		l = en
		n = em
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j5 {
		goto bu
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j6
	if j6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bu:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	r9 = Fn1254(m, c, aS)
	a = m.M
	if r9 == -1 {
		eq = j7
		er = aS
		es = em
		goto bt
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j8 {
		goto bv
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j9
	if j9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bO
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[53])))
	Z = Fn998(m, sb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	bP = 2756
	if Z == bO {
		l = bO
		n = bP
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+56))
	if kb == 0 {
		goto fa
	}
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	if kc != 0 {
		goto fb
	}
fa:
	sc = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sc
	sd = m.G1
	se = m.G26
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, sd+62991, b+48)
	a = m.M
	aW = bO
	aX = 0
	aY = bP
	goto i
eO:
	ry = m.Env.PyObject_GetAttr(m, c, jq)
	a = m.M
	ef = ry
	goto eP
eQ:
	rE = m.Env.PyObject_GetAttr(m, ak, js)
	a = m.M
	y = rE
	goto eR
eT:
	jx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rI = m.G15
	if jx == rI {
		goto fc
	}
	rJ = m.G5
	if al != rJ {
		jy = m.G1
		rK = *(*int32)(unsafe.Add(a, uint32(jx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = rK
		rL = m.G26
		rM = *(*int32)(unsafe.Add(a, uint32(rL)))
		rN = m.Env.PyErr_Format(m, rM, jy+26051, b+64)
		a = m.M
		ko = cJ
		kp = y
		kq = al
		kr = 2748
		goto eU
	}
fc:
	rO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rP = m.G32
	if rO == rP {
		goto fd
	}
	cK = 0
	aD = y
	cL = -2147483647
	cM = v
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	rQ = Fn1001(m, aD, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn975(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jD {
		goto bw
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jE
	if jE != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bw:
	jF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jF {
		goto bx
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jG
	if jG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bx:
	ei = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == ei {
		l = ei
		n = bH
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rS = Fn1254(m, cN, bJ)
	a = m.M
	if rS == -1 {
		l = ei
		n = bH
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jJ {
		goto bz
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jK
	if jK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bz:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jL
	rT = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[45])))
	rU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(rU)+76))
	if jN == jL {
		goto fe
	}
	rV = m.T0[jN].(func(*base.Module, int32, int32, int32) int32)(m, c, jM, 0)
	a = m.M
	jO = rV
ff:
	jP = 0
	jQ = 2752
	if jO < jP {
		l = jP
		n = jQ
		goto b
	}
	rX = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[49])))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rY)+76))
	if jS == 0 {
		goto fg
	}
	rZ = m.T0[jS].(func(*base.Module, int32, int32, int32) int32)(m, c, jR, 0)
	a = m.M
	jT = rZ
fh:
	jU = 0
	if jT < jU {
		l = jU
		n = jQ
		goto b
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ej
	jV = 2753
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[41])))
	am = Fn998(m, r2)
	a = m.M
	if am == ej {
		l = ej
		n = jV
		goto b
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r4 = m.G32
	if r3 == r4 {
		goto fi
	}
	bM = 0
	aE = am
	cO = -2147483646
	cP = v
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = Fn1001(m, aE, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	Fn975(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j0 {
		goto bA
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j1
	if j1 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bA:
	if bN == 0 {
		ks = jV
		goto bq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j2 {
		goto bB
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j3
	if j3 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
fj:
	Fn975(m, 0)
	a = m.M
	goto bp
fd:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jz + 1
fk:
	jA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jA {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jA + 1
fl:
	eg = 2
	eh = b + 168
	jB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jB {
		cK = aQ
		aD = bI
		cL = eg
		cM = eh
		goto af
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jC
	if jC != 0 {
		cK = aQ
		aD = bI
		cL = eg
		cM = eh
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cK = aQ
	aD = bI
	cL = eg
	cM = eh
	goto af
fe:
	rW = m.Env.PyObject_SetAttr(m, c, jM, int32(0))
	a = m.M
	jO = rW
	goto ff
fg:
	r0 = m.Env.PyObject_SetAttr(m, c, jR, int32(0))
	a = m.M
	jT = r0
	goto fh
fi:
	bK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jW + 1
fm:
	jX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jX {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jX + 1
fn:
	ek = 3
	el = b + 168
	jY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jY {
		bM = bL
		aE = bK
		cO = ek
		cP = el
		goto ag
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jZ
	if jZ != 0 {
		bM = bL
		aE = bK
		cO = ek
		cP = el
		goto ag
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bM = bL
	aE = bK
	cO = ek
	cP = el
	goto ag
fb:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[48])))
	bQ = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, u, si)
	a = m.M
	if bQ == 0 {
		l = bO
		n = bP
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	sk = m.G32
	if sj == sk {
		goto fo
	}
	aF = Z
	bR = 0
	cQ = -2147483647
	cR = v
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	aV = Fn1001(m, aF, cR, cQ)
	a = m.M
	Fn975(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kh {
		goto bC
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ki
	if ki != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bC:
	kj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kj {
		goto bD
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kk
	if kk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	if aV == cS {
		l = cS
		n = bP
		goto b
	}
	sl = Fn1254(m, c, aV)
	a = m.M
	if sl == -1 {
		eq = cS
		er = aV
		es = bP
		goto bt
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kl {
		goto bE
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = km
	if km != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bE:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kn {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kn + 1
fp:
	Fn975(m, 0)
	a = m.M
	goto bp
fo:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kd {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = kd + 1
fq:
	ke = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ke {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ke + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	eo = 2
	ep = b + 168
	kf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kf {
		aF = aU
		bR = aT
		cQ = eo
		cR = ep
		goto ah
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kg
	if kg != 0 {
		aF = aU
		bR = aT
		cQ = eo
		cR = ep
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aF = aU
	bR = aT
	cQ = eo
	cR = ep
	goto ah
el:
	a2 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a2
	kB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kB {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = kB + 1
fs:
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	if a3 == 0 {
		cU = 0
		bT = a2
		goto ac
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kC {
		cU = a3
		bT = a2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = kC + 1
	cU = a3
	bT = a2
	goto ac
bF:
	lv = 0
	a6 = lv
	a7 = lv
	a8 = a4
	a9 = lu
	goto j
bG:
	lu = 2737
	goto bF
ai:
	lt = 0
	a6 = eE
	a7 = lt
	a8 = lt
	a9 = eF
	goto j
ft:
	lk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lk {
		goto bH
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ll
	if ll != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bH:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lm + 1
fu:
	Fn975(m, 0)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ln = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ln {
		goto bI
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lo
	if lo != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	lp = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lp {
		goto bJ
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lq
	if lq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lr {
		goto bK
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = ls
	if ls != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn1268(m, aB, sV, sW, sX)
	a = m.M
	bh = K
	bi = e
	goto g
bi:
	eE = 0
	eF = lj
	goto ai
em:
	su = m.Env.PyObject_GetAttr(m, an, kF)
	a = m.M
	aG = su
	goto en
eo:
	kI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kI {
		goto bL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kJ
	if kJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bL:
	sv = Fn1033(m, bT, aG)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kK {
		goto bM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kL
	if kL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bM:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	Fn1034(m, aB, bT, bS, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	if sv == 0 {
		lu = 2735
		goto bF
	}
	et = m.G1
	Fn1009(m, et+40014, 2735, et+2354)
	a = m.M
	Fn1169(m, aB, b+180, b+204, b+200)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[12])))
	sw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(sw)+72))
	if kN == 0 {
		goto fv
	}
	sx = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, c, kM)
	a = m.M
	eu = sx
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	if eu == 0 {
		goto bG
	}
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[4])))
	ao = Fn998(m, sA)
	a = m.M
	if ao == 0 {
		goto bG
	}
	sB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[13])))
	sC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(sC)+72))
	if kP == 0 {
		goto fx
	}
	sD = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, ao, kO)
	a = m.M
	L = sD
fy:
	if L != 0 {
		goto fz
	}
	a6 = ao
	a7 = 0
	a8 = a4
	a9 = 2737
	goto j
fv:
	sy = m.Env.PyObject_GetAttr(m, c, kM)
	a = m.M
	eu = sy
	goto fw
fx:
	sE = m.Env.PyObject_GetAttr(m, ao, kO)
	a = m.M
	L = sE
	goto fy
fz:
	kQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kQ {
		goto bN
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kR
	if kR != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bN:
	sF = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[54])))
	kS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kS {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kS + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	kT = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[7])))
	ap = m.Env.PyObject_VectorcallMethod(m, sH, b+168, int32(-2147483646), kT)
	a = m.M
	Fn975(m, cV)
	a = m.M
	if ap != 0 {
		goto fB
	}
	kW = 0
fC:
	a6 = kW
	a7 = kT
	a8 = L
	a9 = 2738
	goto j
bO:
	sO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	sP = m.G32
	if sO == sP {
		goto fD
	}
	k1 = -2147483647
	ex = 0
	bU = L
	k2 = v
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	a5 = Fn1001(m, bU, k2, k1)
	a = m.M
	Fn975(m, ex)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < k3 {
		goto bP
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = k4
	if k4 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bP:
	k5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < k5 {
		goto bQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = k6
	if k6 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bQ:
	k7 = 0
	if a5 != 0 {
		goto fF
	}
	eE = k7
	eF = 2737
	goto ai
fB:
	kU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sI = m.G15
	if kU == sI {
		goto bO
	}
	sJ = m.G5
	if ap == sJ {
		goto bO
	}
	kV = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kV + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sK
	sL = m.G26
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, kV+26051, b+32)
	a = m.M
	kW = ap
	goto fC
fD:
	ev = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kX {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kX + 1
fG:
	kY = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < kY {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = kY + 1
fH:
	kZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kZ {
		goto bR
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k0
	if k0 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bR:
	k1 = 2
	ex = ew
	bU = ev
	k2 = b + 168
	goto fE
fF:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sQ = Fn1254(m, cW, a5)
	a = m.M
	if sQ == -1 {
		a6 = k7
		a7 = a5
		a8 = 0
		a9 = 2737
		goto j
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < k8 {
		goto bS
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = k9
	if k9 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bS:
	la = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < la {
		goto bT
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lb
	if lb != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bT:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ey
	lc = 2739
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[41])))
	aq = Fn998(m, sS)
	a = m.M
	if aq == ey {
		eE = ey
		eF = lc
		goto ai
	}
	sT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sU = m.G32
	if sT == sU {
		goto fI
	}
	aH = aq
	bX = 0
	cX = -2147483646
	cY = v
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	cZ = Fn1001(m, aH, cY, cX)
	a = m.M
	Fn975(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lh {
		goto bU
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = li
	if li != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if cZ != 0 {
		goto ft
	}
	lj = lc
	goto bi
fI:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ld {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ld + 1
fJ:
	le = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < le {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = le + 1
fK:
	ez = 3
	eA = b + 168
	lf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lf {
		aH = bV
		bX = bW
		cX = ez
		cY = eA
		goto aj
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lg
	if lg != 0 {
		aH = bV
		bX = bW
		cX = ez
		cY = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aH = bV
	bX = bW
	cX = ez
	cY = eA
	goto aj
aY:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if lQ <= 1073741823 {
		goto fL
	}
	dr = d
	ds = c
	dt = e
	goto ct
dw:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto bV
	}
	s3 = m.G8
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_GivenExceptionMatches(m, lA, s4)
	a = m.M
	if s5 != 0 {
		goto fM
	}
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lB
	f = lB
	g = 2729
	goto a
bV:
	eH = Fn1012(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	if eH != 0 {
		ar = eH
		goto dy
	}
	f = 0
	g = 2729
	goto a
fM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
dz:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lC {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lC + 1
fN:
	lD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lD {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = lD + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	lE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lE {
		goto bW
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lF
	if lF != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bW:
	lG = 3
	lH = c0
	bZ = c1
	lI = b + 168
	goto dA
dB:
	lO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lO {
		goto bX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lP
	if lP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	goto aY
fL:
	lR = lQ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = lR
	lS = d
	lT = lR
	lU = e
	goto aF
cG:
	ba = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	l6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < l6 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = l6 + 1
fP:
	bb = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	if bb == 0 {
		aa = 0
		i = ba
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < l7 {
		aa = bb
		i = ba
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = l7 + 1
	aa = bb
	i = ba
	goto P
cH:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto fQ
	}
	ta = m.G8
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, ma, tb)
	a = m.M
	if tc == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	mb = Fn1012(m, eM)
	a = m.M
	if mb == 0 {
		goto aB
	}
	ab = mb
	goto aE
cI:
	tg = m.Env.PyObject_GetAttr(m, ab, mc)
	a = m.M
	o = tg
	goto cJ
cK:
	mf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mf {
		goto bY
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mg
	if mg != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bY:
	if i == o {
		c7 = 1
		goto ak
	}
	th = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(th)+84))
	if -1 < ti {
		goto al
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if tj&64 == 0 {
		goto al
	}
	tk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(tk)+84))
	if -1 < mh {
		goto bZ
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if tl&64 == 0 {
		goto bZ
	}
	mi = 1
	if i == o {
		b2 = mi
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eN == 0 {
		goto fR
	}
	mj = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if 1 <= mj {
		goto fS
	}
	mn = 0
fT:
	c7 = mn
ak:
	mv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mv {
		goto b0
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mw
	if mw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b0:
	if as == 0 {
		goto b1
	}
	tu = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if tu == aa {
		goto b1
	}
	tv = m.Env.PyException_SetTraceback(m, as, aa)
	a = m.M
b1:
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = as
	if c8 == 0 {
		goto am
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mx {
		goto am
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = my
	if my != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	mz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mz {
		goto an
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mA
	if mA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if aa == 0 {
		goto ao
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mB {
		goto ao
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mC
	if mC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	if c7 != 0 {
		goto fU
	}
	nM = 2716
	goto aC
al:
	tt = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	c7 = tt
	goto ak
bZ:
	if mh&67108864 == 0 {
		goto al
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= eR {
		goto fV
	}
	eX = 0
b2:
	c7 = eX
	goto ak
k:
	mn = b2
	goto fT
fR:
	eQ = i
fW:
	if eQ == 0 {
		goto fX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(eQ)+128))
	if mm != o {
		eQ = mm
		goto fW
	}
	b2 = mi
	goto k
fS:
	eO = eN + 16
	eP = mj + -1
fY:
	mk = *(*int32)(unsafe.Add(a, uint32(eO)))
	ml = base.B2i32(mk == o)
	if mk == o {
		b2 = ml
		goto k
	}
	if eP != 0 {
		eO = eO + 4
		eP = eP + -1
		goto fY
	}
	b2 = ml
	goto k
fX:
	tm = m.G30
	b2 = base.B2i32(o == tm)
	goto k
fV:
	eS = o + 16
	mo = eR
fZ:
	tn = *(*int32)(unsafe.Add(a, uint32(eS)))
	if i == tn {
		goto f0
	}
	mp = mo + -1
	if mp != 0 {
		eS = eS + 4
		mo = mp
		goto fZ
	}
	eT = 0
f1:
	bc = *(*int32)(unsafe.Add(a, uint32(o+16+eT<<2)))
	to = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(to)+84))
	if -1 < tp {
		goto l
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+87)))
	if tq&64 == 0 {
		goto l
	}
	c6 = 1
	if i == bc {
		b3 = c6
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eU == 0 {
		goto f2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if mq < 1 {
		goto l
	}
	eV = eU + 16
	mr = mq
f3:
	tr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if tr == bc {
		b3 = c6
		goto m
	}
	ms = mr + -1
	if ms == 0 {
		goto l
	}
	eV = eV + 4
	mr = ms
	goto f3
f0:
	eX = 1
	goto b2
m:
	eX = b3
	goto b2
f4:
	b3 = 0
	goto m
l:
	mu = eT + 1
	if mu != eR {
		eT = mu
		goto f1
	}
	goto f4
f2:
	eW = i
f5:
	if eW == 0 {
		goto f6
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eW)+128))
	if mt != bc {
		eW = mt
		goto f5
	}
	b3 = c6
	goto m
f6:
	ts = m.G30
	if bc == ts {
		b3 = c6
		goto m
	}
	goto l
fU:
	eY = m.G1
	Fn1009(m, eY+40014, 2716, eY+2354)
	a = m.M
	Fn1169(m, ah, b+196, b+204, b+200)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[12])))
	tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(tw)+72))
	if mE == 0 {
		goto f7
	}
	tx = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, c, mD)
	a = m.M
	h = tx
f8:
	if h != 0 {
		goto f9
	}
	nM = 2718
	goto aC
f7:
	ty = m.Env.PyObject_GetAttr(m, c, mD)
	a = m.M
	h = ty
	goto f8
f9:
	mF = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[4])))
	tA = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, tz, eZ, tA)
	a = m.M
	if b4 == 0 {
		goto ga
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mG {
		ac = b4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = mG + 1
	ac = b4
b3:
	tE = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[13])))
	tF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if mK == 0 {
		goto gb
	}
	tG = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, ac, mJ)
	a = m.M
	N = tG
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	if N != 0 {
		goto gd
	}
	O = ac
	P = bd
	Q = h
	R = 2718
	goto c
ga:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto ge
	}
	tB = m.G8
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tC)
	a = m.M
	if tD == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ge:
	mI = Fn1012(m, eZ)
	a = m.M
	if mI == 0 {
		goto aD
	}
	ac = mI
	goto b3
gb:
	tH = m.Env.PyObject_GetAttr(m, ac, mJ)
	a = m.M
	N = tH
	goto gc
gd:
	mL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mL {
		goto b4
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mM
	if mM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b4:
	tI = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[55])))
	mN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mN {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = mN + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	e0 = 0
	at = m.Env.PyObject_VectorcallMethod(m, tK, b+168, int32(-2147483646), e0)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mO {
		goto b5
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mP
	if mP != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
b5:
	mQ = 2719
	if at == 0 {
		O = 0
		P = e0
		Q = h
		R = mQ
		goto c
	}
	mR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tL = m.G15
	if mR == tL {
		goto gg
	}
	tM = m.G5
	if at != tM {
		mS = m.G1
		tN = *(*int32)(unsafe.Add(a, uint32(mR)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = mS + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = tN
		tO = m.G26
		tP = *(*int32)(unsafe.Add(a, uint32(tO)))
		tQ = m.Env.PyErr_Format(m, tP, mS+26051, b)
		a = m.M
		O = at
		P = e0
		Q = h
		R = mQ
		goto c
	}
gg:
	tR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	tS = m.G32
	if tR == tS {
		goto gh
	}
	mX = -2147483647
	b5 = N
	bf = 0
	mY = v
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	B = Fn1001(m, b5, mY, mX)
	a = m.M
	if bf == 0 {
		goto ap
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mZ {
		goto ap
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = m0
	if m0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	m1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m1 {
		goto b6
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m2
	if m2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b6:
	m3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < m3 {
		goto b7
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = m4
	if m4 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
b7:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = m5
	if B != 0 {
		goto gj
	}
	O = m5
	P = 0
	Q = h
	R = 2718
	goto c
gh:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mT {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mT + 1
gk:
	mU = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mU {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = mU + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9
	mV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mV {
		goto b8
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mW
	if mW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b8:
	mX = 2
	b5 = c9
	bf = e1
	mY = b + 168
	goto gi
gj:
	tT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tU = m.G22
	if tT != tU {
		goto gm
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if m6 <= da {
		goto b9
	}
	if da <= m6>>1 {
		goto b9
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = m7 + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = da + 1
	tV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(tV+da<<2))) = B
w:
	nc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nc {
		goto ca
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nd
	if nd != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ca:
	ne = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ne {
		goto cb
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nf
	if nf != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	ng = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[0])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[41])))
	t0 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tZ, e2, t0)
	a = m.M
	if b6 == 0 {
		goto gp
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nh {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = nh + 1
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b6
	au = b6
gr:
	t4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t5 = m.G32
	if t4 == t5 {
		goto gs
	}
	b7 = au
	bg = 0
	no = -2147483646
	np = v
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	dd = Fn1001(m, b7, np, no)
	a = m.M
	if bg == 0 {
		goto aq
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nq {
		goto aq
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nr
	if nr != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aq:
	ns = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ns {
		goto cc
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nt
	if nt != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cc:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nu
	if dd != 0 {
		goto gu
	}
	e5 = nu
cd:
	nO = e5
	nP = 2720
	goto aA
gm:
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	m9 = 0
	db = m.Env.PyObject_VectorcallMethod(m, tY, b+168, int32(-2147483646), m9)
	a = m.M
	if db != 0 {
		goto gv
	}
	O = m9
	P = B
	Q = h
	R = 2718
	goto c
b9:
	m8 = 0
	tW = m.Env.PyList_Append(m, h, B)
	a = m.M
	if m8 <= tW {
		goto w
	}
	O = m8
	P = B
	Q = h
	R = 2718
	goto c
gv:
	na = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < na {
		goto w
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nb
	if nb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto w
gu:
	nv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nv {
		goto ce
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nw
	if nw != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ce:
	nx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nx {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nx + 1
gw:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ny = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ny {
		goto cf
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = nz
	if nz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nA {
		goto cg
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = nB
	if nB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < nC {
		goto ch
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = nD
	if nD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ch:
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	de = *(*int32)(unsafe.Add(a, uint32(nE)))
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(nE))) = t6
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nF
	df = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if de == nF {
		goto ar
	}
	nG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nG {
		goto ar
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nH
	if nH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ar:
	if dg == 0 {
		goto as
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nI {
		goto as
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nJ
	if nJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
as:
	b8 = 0
	if df == b8 {
		bh = l0
		bi = b8
		goto g
	}
	nK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nK {
		bh = l0
		bi = b8
		goto g
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nL
	if nL != 0 {
		bh = l0
		bi = b8
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	bh = l0
	bi = b8
	goto g
gp:
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni == 0 {
		goto ci
	}
	t1 = m.G8
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_GivenExceptionMatches(m, ni, t2)
	a = m.M
	if t3 != 0 {
		goto gx
	}
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nj
	e5 = nj
	goto cd
ci:
	e3 = Fn1012(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	if e3 != 0 {
		au = e3
		goto gr
	}
	e5 = 0
	goto cd
gx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ci
gs:
	dc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < nk {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = nk + 1
gy:
	nl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nl {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = nl + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dc
	nm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nm {
		goto cj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nn
	if nn != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cj:
	b7 = dc
	bg = e4
	no = 3
	np = b + 168
	goto gt
}
func Fn5515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g4, b, an, g5, bz, g6, g7, g8, cw, g9, aN, cx, B, cy, ha, aO int32
	var cz, C, cA, hb, aP, cB, D, cC, hc, cD, hd, cE, n, cF, he, cG int32
	var hf, cH, O, cI, hg, cJ, hh, cK, P, x, E, cL, cM, hi, hj, hk int32
	var hl, hm, ao, cN, cO, bA, hn, ho, hp, hq, bB, cP, hr, bC, hs, ap int32
	var cQ, cR, ht, hu, hv, cS, bD, cT, bE, aQ, hw, hx, hy, Q, hz, cU int32
	var hA, cV, hB, hC, F, cW, cX, cY, hD, hE, bF, bG, cZ, c0, c1, c2 int32
	var c3, aq, aa, c4, c5, c, c6, c7, c8, c9, da, db, dc, bH, hF, hG int32
	var hH, hI, dd, de, df, dg, hJ, hK, dh, aR, di, dj, dk, dl, bI, hL int32
	var dm, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, aS, v, bJ, hX int32
	var dn, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, aT, do, t, bK int32
	var h9, dp, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, aU, w, bL int32
	var im, dq, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, ar, R, bM int32
	var iy, dr, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, as, S, ab int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, ds, dt, at, au, av int32
	var aw, du, dv, dw, dx, dy, ac, ad, ae, dz, dA, aV, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, iV, dM, iW, iX, iY, iZ, dN, i0, i1 int32
	var dO, i2, dP, dQ, dR, dS, T, dT, dU, i3, i4, bN, bO, dV, dW, i5 int32
	var aW, aX, ax, bP, bQ, dX, d, dY, dZ, bR, bS, e, f, i6, i7, i8 int32
	var i9, ja, bT, d0, jb, d1, bU, d2, jc, d3, d4, jd, bV, je, bW, d5 int32
	var jf, bX, jg, jh, bY, d6, d7, bZ, d8, ji, aY, d9, ea, jj, jk, jl int32
	var jm, eb, ec, ed, b0, jn, ee, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, aZ, G, ef, jz, jA, eg, jB, eh, af, ei, ej, ek, el, em int32
	var b1, en, eo, ag, jC, jD, ep, b2, eq, er, jE, jF, jG, jH, es, et int32
	var eu, ev, jI, b3, jJ, ay, ew, ex, jK, jL, jM, ey, y, ez, jN, b4 int32
	var jO, az, eA, eB, jP, jQ, jR, eC, U, ah, eD, eE, eF, q, eG, eH int32
	var eI, eJ, b5, jS, eK, eL, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, a0, j4, b6, a1, eM, z, eN, j5, j6, j7, eO, ai, eP, eQ, eR int32
	var eS, eT, eU, b7, eV, eW, j8, j9, eX, b8, eY, eZ, e0, ka, b9, kb int32
	var aA, e1, e2, kc, kd, ke, e3, H, kf, kg, ca, cb, e4, e5, e6, e7 int32
	var aB, aj, e8, e9, kh, fa, fb, fc, fd, fe, a2, a3, ff, fg, fh, fi int32
	var u, ki, kj, fj, cc, fk, cd, fl, fm, fn, ce, fo, kk, o, fp, fq int32
	var fr, p, fs, ft, fu, kl, a4, km, aC, fv, fw, kn, ko, kp, kq, kr int32
	var ks, fx, kt, ku, kv, kw, kx, V, ak, r, aD, fy, fz, cf, ky, cg int32
	var fA, fB, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, aE, kK, ch int32
	var W, fC, fD, kL, a5, kM, aF, fE, fF, kN, kO, kP, kQ, kR, kS, fG int32
	var kT, kU, kV, kW, kX, fH, X, fI, kY, a6, kZ, aG, fJ, fK, k0, k1 int32
	var k2, k3, k4, k5, fL, k6, k7, k8, k9, la, Y, ci, al, fM, fN, fO int32
	var fP, s, fQ, fR, fS, fT, cj, lb, fU, fV, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, a7, ln, a8, ck, fW, A, fX, lo, lp, fY, fZ int32
	var lq, lr, f0, f1, f2, f3, f4, am, f5, f6, f7, f8, f9, ga, gb, cl int32
	var gc, gd, cm, cn, aH, co, cp, cq, cr, ge, gf, I, J, K, L, N int32
	var a9, ba, bb, cs, ct, cu, cv, gg, h, i, g, j, k, l, bc, gh int32
	var gi, gj, gk, bd, Z, be, bf, bg, bh, gl, gm, gn, gp, gq, aI, aJ int32
	var aK, aL, gr, gs, bi, gt, gu, gv, gw, gx, gy, bj, gz, gA, bk, gB int32
	var gC, bl, gD, gE, bm, gF, gG, bn, gH, gI, bo, gJ, gK, bp, gL, gM int32
	var bq, gN, gO, br, gP, gQ, bs, gR, gS, bt, gT, gU, bu, gV, gW, bv int32
	var gX, gY, bw, gZ, g0, bx, g1, g2, g3, aM int32
	var by, ls, lt, lu, lv int64
	_, _, _, _, _, _, _, _, _, _ = hm, hq, hy, iY, ks, kx, kS, kX, k5, la
	g4 = m.G0
	b = g4 - 272
	m.G0 = b
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = by
	an = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g5
	ls = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lv
	if l3 == 0 {
		goto U
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bz < 0 {
		goto c
	}
	if bz == 0 {
		goto U
	}
	if l2 != 0 {
		goto V
	}
	g6 = m.G1
	g7 = Fn5509(m, l3, l1+l2<<2, b+208, b+128, 0, bz, g6+46858)
	a = m.M
	if -1 < g7 {
		goto bf
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = g8
bg:
	if ao == 0 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cN {
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cO
	if cO != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c:
	br = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if br == 0 {
		goto m
	}
	gP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gP {
		goto m
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gQ
	if gQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
m:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bs == 0 {
		goto n
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gR {
		goto n
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gS
	if gS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
n:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bt == 0 {
		goto o
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gT {
		goto o
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gU
	if gU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bu == 0 {
		goto p
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gV {
		goto p
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gW
	if gW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
p:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bv == 0 {
		goto q
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gX {
		goto q
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gY
	if gY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bw == 0 {
		goto r
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gZ {
		goto r
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = g0
	if g0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
r:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bx == 0 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g1 {
		goto s
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = g2
	if g2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
s:
	g3 = m.G1
	Fn5469(m, g3+46837, 40, g3+2296)
	a = m.M
	aM = 0
d:
	m.G0 = b + 272
	return aM
W:
	if aI == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
t:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bi == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
u:
	if aK == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if aL == 0 {
		goto w
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gx {
		goto w
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gy
	if gy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bj == 0 {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gz {
		goto x
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gA
	if gA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bk == 0 {
		goto y
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gB {
		goto y
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gC
	if gC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bl == 0 {
		goto z
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gD {
		goto z
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gE
	if gE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bm == 0 {
		goto A
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gF {
		goto A
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gG
	if gG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bn == 0 {
		goto B
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gH {
		goto B
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gI
	if gI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bo == 0 {
		goto C
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gJ {
		goto C
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gK
	if gK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bp == 0 {
		goto D
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		goto D
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gM
	if gM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
D:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bq == 0 {
		aM = aJ
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		aM = aJ
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gO
	if gO != 0 {
		aM = aJ
		goto d
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aM = aJ
	goto d
e:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bh == 0 {
		goto E
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gl {
		goto E
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gm
	if gm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	if Z == 0 {
		goto F
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gn {
		goto F
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	if gp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
F:
	gq = m.G1
	Fn5469(m, gq+46837, bg, gq+2296)
	a = m.M
	aI = bd
	aJ = 0
	aK = be
	aL = bf
	goto W
X:
	hz = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[61])))
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if cV == 0 {
		goto bh
	}
	hB = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, Q, cU)
	a = m.M
	F = hB
bi:
	if F != 0 {
		goto bj
	}
	cW = 0
	db = cW
	dc = cW
bk:
	bH = 0
	h = bH
	i = db
	g = dc
	j = bH
	k = bH
	l = 148
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bc == 0 {
		goto G
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gh {
		goto G
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gi
	if gi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
G:
	if g == 0 {
		goto H
	}
	gj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gj {
		goto H
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gk
	if gk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bd = h
	Z = i
	be = k
	bf = j
	bg = l
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ + 46858
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ + 26280
	hw = m.G26
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aQ+98397, b+16)
	a = m.M
	goto c
bl:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bB
	cP = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[62])))
	bC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[63])))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, hr, bC, hs)
	a = m.M
	if ap == bB {
		goto bm
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ap
	Q = ap
	goto X
U:
	if l2 != 0 {
		goto V
	}
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 46858
	hn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hn
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bA+88246, b)
	a = m.M
	goto c
bf:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cw != 0 {
		B = cw
		goto bo
	}
	g9 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[65])))
	cx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cx {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cx + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	B = aN
bo:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		C = cy
		goto bq
	}
	ha = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[66])))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	C = aO
bq:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cA != 0 {
		D = cA
		goto bs
	}
	hb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[67])))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cB {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cB + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	D = aP
bs:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cC != 0 {
		n = cC
		goto bu
	}
	hc = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < cD {
		goto bv
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = cD + 1
bv:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	n = cE
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cF != 0 {
		O = cF
		goto bw
	}
	he = m.G5
	cG = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < cG {
		goto bx
	}
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(hf))) = cG + 1
bx:
	cH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cH
	O = cH
bw:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI != 0 {
		P = cI
		goto by
	}
	hg = m.G5
	cJ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < cJ {
		goto bz
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = cJ + 1
bz:
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cK
	P = cK
by:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if x != 0 {
		goto bA
	}
	cL = b + 208
bB:
	cM = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cL)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM + 46858
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hj
	hk = m.G26
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, cM+88246, b+48)
	a = m.M
	ao = x
	goto bg
bA:
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if E != 0 {
		goto bl
	}
	cL = b + 208 | 4
	goto bB
bm:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto Y
	}
	ht = m.G8
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, cR, hu)
	a = m.M
	if hv != 0 {
		goto bC
	}
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cS
	cT = cS
bD:
	bE = 0
	bd = bE
	Z = cT
	be = bE
	bf = bE
	bg = 148
	goto e
Y:
	bD = Fn5510(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	if bD != 0 {
		Q = bD
		goto X
	}
	cT = 0
	goto bD
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bh:
	hC = m.Env.PyObject_GetAttr(m, Q, cU)
	a = m.M
	F = hC
	goto bi
bE:
	hF = m.G33
	if P == hF {
		goto Z
	}
	hG = m.G34
	if P == hG {
		goto Z
	}
	hH = m.G5
	if P != hH {
		goto bF
	}
Z:
	hI = m.G33
	df = base.B2i32(P == hI)
bG:
	if df == 0 {
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	dh = 0
	aR = m.Env.PyObject_VectorcallMethod(m, hK, b+208, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	if aR != 0 {
		goto bI
	}
	a9 = c
	ba = dh
	bb = 150
I:
	cs = a9
	ct = ba
	cu = 0
	cv = bb
ab:
	gg = 0
	h = cs
	i = ct
	g = cu
	j = gg
	k = gg
	l = cv
	goto a
bj:
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cX {
		goto ac
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cY
	if cY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hE = m.G32
	if hD == hE {
		goto bJ
	}
	c3 = b + 212
	aq = F
	aa = 0
	c4 = -2147483648
bK:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aa
	c = Fn5489(m, aq, c3, c4)
	a = m.M
	if aa == c5 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ad:
	da = 0
	if c != 0 {
		goto bE
	}
	db = 0
	dc = da
	goto bk
bJ:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cZ + 1
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < c0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = c0 + 1
bM:
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	c3 = b + 208
	aq = bF
	aa = bG
	c4 = 1
	goto bK
bF:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if dd <= de {
		df = de
		goto bG
	}
	a9 = c
	ba = dd
	bb = 149
	goto I
f:
	bI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hL = m.G15
	if bI != hL {
		goto bN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		v = C
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dm + 1
	v = C
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hX = m.G15
	if bJ != hX {
		goto bO
	}
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dn {
		t = D
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dn + 1
	t = D
ag:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	h9 = m.G15
	if bK != h9 {
		goto bP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dp {
		w = E
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dp + 1
	w = E
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	im = m.G15
	if bL != im {
		goto bQ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = B
	R = B
bS:
	bM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iy = m.G15
	if bM != iy {
		goto bT
	}
	dr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dr {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dr + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	S = x
bV:
	ab = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	iQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = v
	iR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = w
	iS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = R
	iT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = S
	iU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ds = iT + (iS + (iR + iQ)) + iU + 445
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = 25
	au = 31
	av = 2
	aw = 7
	du = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dy = Fn5516(m, b+208, 11, ds, dt<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dt)>>(uint(av)%32))&aw|(du<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(du)>>(uint(av)%32))&aw)|(dv<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dv)>>(uint(av)%32))&aw)|(dw<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dw)>>(uint(av)%32))&aw)|(dx<<(uint(at)%32)>>(uint(au)%32)+int32(uint32(dx)>>(uint(av)%32))&aw))
	a = m.M
	if dy != 0 {
		goto bW
	}
	ac = w
	ad = t
	ae = 152
g:
	dz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	aV = 0
	if ac != 0 {
		cn = aV
		aH = ac
		co = aV
		cp = aV
		cq = ad
		cr = ae
		goto K
	}
	cs = c
	ct = aV
	cu = ad
	cv = ae
	goto ab
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto f
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto f
bN:
	hM = m.G11
	if bI != hM {
		goto bX
	}
	hN = m.G11
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+44))
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aS = hP
aj:
	if aS != 0 {
		v = aS
		goto af
	}
	cs = c
	ct = 0
	cu = da
	cv = 157
	goto ab
bX:
	hQ = m.G12
	if bI == hQ {
		hR = m.G12
		hS = *(*int32)(unsafe.Add(a, uint32(hR)+44))
		hT = m.T0[hS].(func(*base.Module, int32) int32)(m, C)
		a = m.M
		aS = hT
		goto aj
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[75])))
	hW = m.Env.PyObject_Format(m, C, hV)
	a = m.M
	aS = hW
	goto aj
b:
	h = c
	i = I
	g = J
	j = L
	k = K
	l = N
	goto a
K:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto ak
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	I = cn
	J = cq
	K = co
	L = cp
	N = cr
	goto b
bW:
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dB {
		goto al
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dC
	if dC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	dF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto ao
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dJ {
		goto ap
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dK
	if dK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dy
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dL
	iV = m.G5
	if c != iV {
		goto bY
	}
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dM + 19215
	iW = m.G4
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, dM+98657, b+64)
	a = m.M
	iZ = m.G5
	dX = iZ
bZ:
	a9 = dX
	ba = 0
	bb = 171
	goto I
bO:
	hY = m.G11
	if bJ != hY {
		goto b0
	}
	hZ = m.G11
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aT = h1
aq:
	if aT != 0 {
		t = aT
		goto ag
	}
	do = 0
	ac = do
	ad = do
	ae = 158
	goto g
b0:
	h2 = m.G12
	if bJ == h2 {
		h3 = m.G12
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		aT = h5
		goto aq
	}
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[75])))
	h8 = m.Env.PyObject_Format(m, D, h7)
	a = m.M
	aT = h8
	goto aq
bP:
	ia = m.G11
	if bK != ia {
		goto b1
	}
	ib = m.G11
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	aU = id
ar:
	if aU != 0 {
		w = aU
		goto ah
	}
	ac = 0
	ad = t
	ae = 159
	goto g
b1:
	ie = m.G12
	if bK == ie {
		ig = m.G12
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, E)
		a = m.M
		aU = ii
		goto ar
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[75])))
	il = m.Env.PyObject_Format(m, E, ik)
	a = m.M
	aU = il
	goto ar
bQ:
	in = m.G11
	if bL != in {
		goto b2
	}
	io = m.G11
	ip = *(*int32)(unsafe.Add(a, uint32(io)+44))
	iq = m.T0[ip].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	ar = iq
as:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ar
	if ar != 0 {
		R = ar
		goto bS
	}
	ac = w
	ad = t
	ae = 164
	goto g
b2:
	ir = m.G12
	if bL == ir {
		is = m.G12
		it = *(*int32)(unsafe.Add(a, uint32(is)+44))
		iu = m.T0[it].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		ar = iu
		goto as
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[75])))
	ix = m.Env.PyObject_Format(m, B, iw)
	a = m.M
	ar = ix
	goto as
bT:
	iz = m.G11
	if bM != iz {
		goto b3
	}
	iA = m.G11
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+44))
	iC = m.T0[iB].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	as = iC
at:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as != 0 {
		S = as
		goto bV
	}
	ac = w
	ad = t
	ae = 168
	goto g
b3:
	iD = m.G12
	if bM == iD {
		iE = m.G12
		iF = *(*int32)(unsafe.Add(a, uint32(iE)+44))
		iG = m.T0[iF].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		as = iG
		goto at
	}
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[75])))
	iJ = m.Env.PyObject_Format(m, x, iI)
	a = m.M
	as = iJ
	goto at
au:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bR
	bS = b + 168
	e = bR
	f = bR
L:
	if dY == 0 {
		goto b4
	}
	i6 = m.Env.PyDict_Size(m, d)
	a = m.M
	if dZ == i6 {
		goto b5
	}
	i7 = m.G1
	i8 = m.G6
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	m.Env.PyErr_SetString(m, i9, i7+43941)
	a = m.M
	aY = -1
M:
	switch aY + 1 {
	case 0:
		h = c
		i = d
		g = 0
		j = e
		k = f
		l = 171
		goto a
	case 1:
		goto N
	default:
	}
av:
	o = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if f == 0 {
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fp {
		goto O
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fq
	if fq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fr
	p = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if e == fr {
		goto P
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto P
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	if ft != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	fu = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[62])))
	a4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[76])))
	km = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, kl, a4, km)
	a = m.M
	if aC == 0 {
		goto b6
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fv {
		V = aC
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fv + 1
	V = aC
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	r = Fn5489(m, V, bS, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = r
	aD = 172
	if r == ak {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ky = m.G15
	if cf != ky {
		goto b7
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		fB = cg
		goto b8
	}
	fA = cg + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = fA
	fB = fA
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	ch = fB
	W = r
b9:
	if 1073741823 < ch {
		goto ay
	}
	fC = ch + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	fD = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[62])))
	a5 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[76])))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, kL, a5, kM)
	a = m.M
	if aF == 0 {
		goto ca
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fE {
		X = aF
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fE + 1
	X = aF
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = X
	fI = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[62])))
	a6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[77])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, kY, a6, kZ)
	a = m.M
	if aG == 0 {
		goto cb
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fJ {
		Y = aG
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ + 1
	Y = aG
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ci
	al = Fn5489(m, Y, bS, -2147483647)
	a = m.M
	if al == ci {
		cm = Y
		goto Q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	fP = 172
	s = Fn5489(m, X, bS, -2147483647)
	a = m.M
	if s == fO {
		I = d
		J = al
		K = o
		L = p
		N = fP
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fQ {
		goto aC
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lb = m.G15
	if cj != lb {
		goto cc
	}
	fU = *(*int32)(unsafe.Add(a, uint32(s)))
	if fU <= 1073741823 {
		goto cd
	}
	A = s
R:
	fX = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lp
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	fY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A
	fZ = 4
	lq = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	f1 = 25
	f2 = 31
	f3 = 2
	f4 = 7
	am = Fn5516(m, b+176, fZ, lq+lr+fZ, f0<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(f0)>>(uint(f3)%32))&f4|(fY<<(uint(f1)%32)>>(uint(f2)%32)+int32(uint32(fY)>>(uint(f3)%32))&f4))
	a = m.M
	if am == 0 {
		I = d
		J = A
		K = o
		L = p
		N = fP
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < f5 {
		goto aE
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = f6
	if f6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	f9 = Fn5518(m, b+260, am)
	a = m.M
	if f9 == 0 {
		cm = am
		goto Q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ga {
		goto aG
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gb
	if gb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f9
	gc = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gc {
		e = p
		f = o
		goto L
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gd
	if gd != 0 {
		e = p
		f = o
		goto L
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	e = p
	f = o
	goto L
aH:
	d = T
	dY = 0
	dZ = dS
	goto au
bY:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = m.G23
	i1 = m.G1
	if dN == i0 {
		goto ce
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[80])))
	i2 = m.G18
	if dN != i2 {
		goto cf
	}
ce:
	dP = m.Env.PyDict_Size(m, c)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dQ <= 1073741823 {
		goto cg
	}
	ax = c
	bP = 1
	bQ = dP
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ax
	if ax != 0 {
		d = ax
		dY = bP
		dZ = bQ
		goto au
	}
	dX = c
	goto bZ
cf:
	if dO == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dS = 0
	T = m.Env.PyObject_VectorcallMethod(m, dO, b+176, int32(-2147483647), dS)
	a = m.M
	if T != 0 {
		goto ci
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dT
	a9 = c
	ba = dT
	bb = 171
	goto I
cg:
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + dR
	ax = c
	bP = dR
	bQ = dP
	goto aI
h:
	ax = aW
	bP = aX
	bQ = 0
	goto aI
ch:
	i5 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aW = i5
	aX = 0
	goto h
ci:
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i3 = m.G16
	if dU == i3 {
		goto aH
	}
	i4 = m.G22
	if dU == i4 {
		goto aH
	}
	bN = m.Env.PyObject_GetIter(m, T)
	a = m.M
	bO = 0
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		aW = bN
		aX = bO
		goto h
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		aW = bN
		aX = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	aW = bN
	aX = bO
	goto h
cj:
	cn = d
	aH = cm
	co = o
	cp = p
	cq = ci
	cr = 172
	goto K
i:
	ki = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki)+87)))
	if kj&4 == 0 {
		goto ck
	}
	fj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if fj != 2 {
		goto cl
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fk {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fk + 1
cm:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fl {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fl + 1
cn:
	fm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cc
	goto av
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto aK
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	if ea != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	jj = m.G33
	if n == jj {
		goto aL
	}
	jk = m.G34
	if n == jk {
		goto aL
	}
	jl = m.G5
	if n != jl {
		goto co
	}
aL:
	jm = m.G33
	ed = base.B2i32(n == jm)
cp:
	if ed == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jn = m.G15
	if b0 != jn {
		goto cq
	}
	ee = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ee {
		G = n
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ee + 1
	G = n
aM:
	ef = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = G
	eg = 175
	jB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	af = Fn5516(m, b+164, 3, jB+47, eh<<25>>31+int32(uint32(eh)>>2)&7)
	a = m.M
	if af != 0 {
		goto cr
	}
	h = c
	i = G
	g = 0
	j = e
	k = f
	l = eg
	goto a
b4:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jd = m.G16
	if d4 != jd {
		goto cs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	je = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if je <= bV {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d+16+bV<<2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if d5 < 1073741824 {
		d7 = d5
		bZ = bW
		goto aN
	}
	u = bW
	goto i
b5:
	ja = m.Env.PyDict_Next(m, d, b+204, b+164, b+264)
	a = m.M
	if ja == 0 {
		aY = 0
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d0 {
		d1 = bT
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d0 + 1
	jb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d1 = jb
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d2 {
		d3 = bU
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d2 + 1
	jc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d3 = jc
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	aY = 1
	goto M
cv:
	d8 = m.Env.PyIter_Next(m, d)
	a = m.M
	if d8 != 0 {
		u = d8
		goto i
	}
	ji = Fn5517(m)
	a = m.M
	aY = ji
	goto M
aN:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
	u = bZ
	goto i
cs:
	jf = m.G22
	if d4 != jf {
		goto cv
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jg <= bX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bX + 1
	jh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(jh+bX<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741824 <= d6 {
		u = bY
		goto i
	}
	d7 = d6
	bZ = bY
	goto aN
aO:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 186
	goto a
aP:
	cn = ff
	aH = fg
	co = f
	cp = e
	cq = fh
	cr = fi
	goto K
aQ:
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 194
	goto a
k:
	h = c
	i = a2
	g = 0
	j = e
	k = f
	l = a3
	goto a
co:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eb <= ec {
		ed = ec
		goto cp
	}
	a2 = eb
	a3 = 174
	goto k
j:
	ag = 0
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[83])))
	ep = Fn5518(m, b+260, jD)
	a = m.M
	if ep != 0 {
		goto cw
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 177
	goto a
cq:
	jo = m.G11
	if b0 != jo {
		goto cx
	}
	jp = m.G11
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+44))
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aZ = jr
aR:
	if aZ != 0 {
		G = aZ
		goto aM
	}
	a2 = 0
	a3 = 175
	goto k
cx:
	js = m.G12
	if b0 == js {
		jt = m.G12
		ju = *(*int32)(unsafe.Add(a, uint32(jt)+44))
		jv = m.T0[ju].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aZ = jv
		goto aR
	}
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[75])))
	jy = m.Env.PyObject_Format(m, n, jx)
	a = m.M
	aZ = jy
	goto aR
cr:
	ei = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ei {
		goto aS
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	ek = Fn5518(m, b+260, af)
	a = m.M
	if ek == 0 {
		h = c
		i = 0
		g = af
		j = e
		k = f
		l = eg
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto aT
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ek
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < en {
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = eo
	if eo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto j
cw:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eq {
		goto aU
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = er
	if er != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	jE = m.G33
	if O == jE {
		goto aV
	}
	jF = m.G34
	if O == jF {
		goto aV
	}
	jG = m.G5
	if O != jG {
		goto cy
	}
aV:
	jH = m.G33
	eu = base.B2i32(O == jH)
cz:
	if eu == 0 {
		goto l
	}
	ev = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[62])))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[76])))
	jJ = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, jI, b3, jJ)
	a = m.M
	if ay == 0 {
		goto cA
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		y = ay
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	y = ay
aW:
	ez = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[77])))
	jO = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jN, b4, jO)
	a = m.M
	if az == 0 {
		goto cB
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		U = az
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	U = az
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	ah = Fn5489(m, U, b+268, -2147483647)
	a = m.M
	if ah != 0 {
		goto cC
	}
	h = c
	i = y
	g = U
	j = e
	k = f
	l = 186
	goto a
cy:
	es = 0
	et = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if es <= et {
		eu = et
		goto cz
	}
	a2 = es
	a3 = 184
	goto k
l:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[84])))
	eX = Fn5518(m, b+260, j9)
	a = m.M
	if eX != 0 {
		goto cD
	}
	h = c
	i = 0
	g = ag
	j = e
	k = f
	l = 189
	goto a
cA:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto cE
	}
	jK = m.G8
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, ex, jL)
	a = m.M
	if jM == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	ey = Fn5510(m, b3)
	a = m.M
	if ey == 0 {
		goto aO
	}
	y = ey
	goto aW
cB:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto aY
	}
	jP = m.G8
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, eB, jQ)
	a = m.M
	if jR != 0 {
		goto cF
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
aY:
	eC = Fn5510(m, b4)
	a = m.M
	if eC != 0 {
		U = eC
		goto aX
	}
	h = c
	i = y
	g = ag
	j = e
	k = f
	l = 186
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cC:
	eD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eD {
		goto aZ
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eE
	if eE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ah
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eF
	q = Fn5489(m, y, b+268, -2147483647)
	a = m.M
	if q == 0 {
		ff = y
		fg = ah
		fh = eF
		fi = 186
		goto aP
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eG {
		goto a0
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eH
	if eH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a0:
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto a1
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jS = m.G15
	if b5 != jS {
		goto cG
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if eK <= 1073741823 {
		goto cH
	}
	z = q
S:
	eN = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ai = Fn5516(m, b+164, 3, j7+32, eO<<25>>31+int32(uint32(eO)>>2)&7)
	a = m.M
	if ai != 0 {
		goto cI
	}
	eP = 0
	ff = eP
	fg = z
	fh = eP
	fi = 185
	goto aP
a2:
	if 1073741823 < b6 {
		z = a1
		goto S
	}
	eM = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM != 0 {
		z = a1
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	z = a1
	goto S
cG:
	jT = m.G11
	if b5 != jT {
		goto cJ
	}
	jU = m.G11
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
	jW = m.T0[jV].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a0 = jW
a3:
	if a0 != 0 {
		goto cK
	}
	h = c
	i = 0
	g = q
	j = e
	k = f
	l = 186
	goto a
cH:
	eL = eK + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	b6 = eL
	a1 = q
	goto a2
cJ:
	jX = m.G12
	if b5 == jX {
		jY = m.G12
		jZ = *(*int32)(unsafe.Add(a, uint32(jY)+44))
		j0 = m.T0[jZ].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		a0 = j0
		goto a3
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[75])))
	j3 = m.Env.PyObject_Format(m, q, j2)
	a = m.M
	a0 = j3
	goto a3
cK:
	j4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = j4
	a1 = a0
	goto a2
cI:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eQ {
		goto a4
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eR
	if eR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	eS = Fn5518(m, b+260, ai)
	a = m.M
	if eS == 0 {
		h = c
		i = 0
		g = ai
		j = e
		k = f
		l = 185
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eT {
		goto a5
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eU
	if eU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a5:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eS
	eV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eV {
		goto l
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = eW
	if eW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto l
cD:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eY {
		goto a6
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eZ
	if eZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	e0 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[62])))
	b9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[87])))
	kb = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, ka, b9, kb)
	a = m.M
	if aA == 0 {
		goto cL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		H = aA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1 + 1
	H = aA
a7:
	kf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kg = m.G32
	if kf == kg {
		goto cM
	}
	aB = H
	aj = 0
	e8 = -2147483647
	e9 = b + 268
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	kh = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kh
	fa = Fn5489(m, aB, e9, e8)
	a = m.M
	if aj == 0 {
		goto T
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto T
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	fd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fd {
		goto a8
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fe
	if fe != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a8:
	if fa == 0 {
		goto cO
	}
	aI = c
	aJ = fa
	aK = f
	aL = e
	goto W
cL:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto cP
	}
	kc = m.G8
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, e2, kd)
	a = m.M
	if ke == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	e3 = Fn5510(m, b9)
	a = m.M
	if e3 == 0 {
		goto aQ
	}
	H = e3
	goto a7
cM:
	ca = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < e4 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = e4 + 1
cQ:
	e5 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < e5 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = e5 + 1
cR:
	e6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e6 {
		goto a9
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e7
	if e7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	aB = ca
	aj = cb
	e8 = 2
	e9 = b + 264
	goto cN
cO:
	a2 = 0
	a3 = 194
	goto k
ck:
	kk = Fn5520(m, u, b+252, b+256)
	a = m.M
	if kk == 0 {
		goto av
	}
	h = c
	i = d
	g = 0
	j = e
	k = f
	l = 171
	goto a
cl:
	ce = 0
	fo = 171
	if fj < ce {
		h = c
		i = d
		g = ce
		j = e
		k = f
		l = fo
		goto a
	}
	Fn5519(m, u)
	a = m.M
	h = c
	i = d
	g = ce
	j = e
	k = f
	l = fo
	goto a
b6:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cS
	}
	kn = m.G8
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, fw, ko)
	a = m.M
	if kp == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[88])))
	ks = m.Env.PyObject_GetOptionalAttr(m, kr, a4, b+164)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fx != 0 {
		V = fx
		goto aw
	}
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a4
	ku = m.G1
	kv = m.G9
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+68755, b+80)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
b7:
	kz = m.G11
	if cf != kz {
		goto cT
	}
	kA = m.G11
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aE = kC
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aE
	if aE != 0 {
		goto cU
	}
	bd = c
	Z = d
	be = o
	bf = p
	bg = 172
	goto e
cT:
	kD = m.G12
	if cf == kD {
		kE = m.G12
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		aE = kG
		goto bb
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[75])))
	kJ = m.Env.PyObject_Format(m, r, kI)
	a = m.M
	aE = kJ
	goto bb
cU:
	kK = *(*int32)(unsafe.Add(a, uint32(r)))
	ch = kK
	W = aE
	goto b9
ca:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cV
	}
	kN = m.G8
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, fF, kO)
	a = m.M
	if kP == 0 {
		goto bc
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[88])))
	kS = m.Env.PyObject_GetOptionalAttr(m, kR, a5, b+164)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fG != 0 {
		X = fG
		goto az
	}
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	kU = m.G1
	kV = m.G9
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = m.Env.PyErr_Format(m, kW, kU+68755, b+96)
	a = m.M
bc:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fH
	I = d
	J = fH
	K = o
	L = p
	N = aD
	goto b
cb:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cW
	}
	k0 = m.G8
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.Env.PyErr_GivenExceptionMatches(m, fK, k1)
	a = m.M
	if k2 == 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[88])))
	k5 = m.Env.PyObject_GetOptionalAttr(m, k4, a6, b+164)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fL != 0 {
		Y = fL
		goto aA
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		I = d
		J = ak
		K = o
		L = p
		N = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	k7 = m.G1
	k8 = m.G9
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_Format(m, k9, k7+68755, b+112)
	a = m.M
	I = d
	J = ak
	K = o
	L = p
	N = aD
	goto b
Q:
	goto cj
bd:
	if 1073741823 < ck {
		A = a8
		goto R
	}
	fW = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fW
	if fW != 0 {
		A = a8
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	A = a8
	goto R
cc:
	lc = m.G11
	if cj != lc {
		goto cX
	}
	ld = m.G11
	le = *(*int32)(unsafe.Add(a, uint32(ld)+44))
	lf = m.T0[le].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a7 = lf
be:
	if a7 == 0 {
		cm = s
		goto Q
	}
	ln = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = a7
	ck = ln
	goto bd
cd:
	fV = fU + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fV
	a8 = s
	ck = fV
	goto bd
cX:
	lg = m.G12
	if cj == lg {
		lh = m.G12
		li = *(*int32)(unsafe.Add(a, uint32(lh)+44))
		lj = m.T0[li].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		a7 = lj
		goto be
	}
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[75])))
	lm = m.Env.PyObject_Format(m, s, ll)
	a = m.M
	a7 = lm
	goto be
}
func Fn11518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n9 = m.G16
	if fi == n9 {
		goto cy
	}
	oa = m.G22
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
	Fn11411(m, nv+4880, fg, nv+2493)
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
	tT = Fn11501(m)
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
	nk = 26280
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nj + nk
	tU = m.G39
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_Format(m, tV, nj+49410, b+160)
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
	od = m.G39
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+98481, b+128)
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
	fr = 26280
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fq + fr
	og = m.G39
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, fq+49410, b+144)
	a = m.M
	bD = dF
	bE = fp
	goto e
cI:
	fr = 99017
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
	ol = Fn11502(m, ok)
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
	om = m.G11
	on = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[89])))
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
	ot = m.G12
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
	op = m.G11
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
	gm = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[90])))
	if A == gm {
		goto R
	}
	o9 = m.G5
	if A == o9 {
		goto S
	}
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pb = m.G15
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
	gU = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[91])))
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
	oC = m.G26
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+62991, b)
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
	pu = m.G11
	pv = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[89])))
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
	gv = Fn11503(m, pq)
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
	pg = m.G26
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, pf+62991, b+16)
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
	oF = m.G11
	oG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[89])))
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
	N = Fn11423(m, at, cM, cL)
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
	oM = m.G12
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
	oI = m.G11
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[92])))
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
	oU = m.G11
	oV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[89])))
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
	o1 = m.G12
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
	oX = m.G11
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
	dS = Fn11423(m, bS, gB, gC)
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
	pB = m.G12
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
	px = m.G11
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
	B = Fn11423(m, ay, cS, cR)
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
	pO = m.G16
	if g8 == pO {
		goto eb
	}
	pP = m.G22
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
	bZ = Fn11423(m, aB, cZ, c0)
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
	Fn11412(m, cr, b+208, b+204, b+200)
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
	tH = m.G37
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
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tO
	cp = Fn11423(m, co, mw, mv)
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
	Fn11498(m, cp, tP)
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
	l8 = Fn11423(m, aQ, dk, dj)
	a = m.M
	Fn11398(m, cn)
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
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[94])))
	ap = Fn11415(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ap
	lL = 248
	if ap == dg {
		eT = dg
		goto ax
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[89])))
	ck = Fn11509(m, e, tx, 1)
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
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	bw = Fn11423(m, aP, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	Fn11398(m, cm)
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
	Fn11498(m, bw, lU)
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
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[94])))
	ab = Fn11415(m, tp)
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
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tt
	cj = Fn11423(m, aO, de, dd)
	a = m.M
	Fn11398(m, ci)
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
	Fn11498(m, cj, df)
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
	p7 = m.G37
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
	p9 = Fn11431(m, aA, ag)
	a = m.M
	eb = p9
bM:
	if eb == 0 {
		cv = cY
		goto l
	}
aD:
	h0 = m.G1
	Fn11411(m, h0+4880, 236, h0+2493)
	a = m.M
	Fn11412(m, aw, b+216, b+212, b+220)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h1 + 1
eB:
	h2 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[97])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[94])))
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
	pZ = Fn11501(m)
	a = m.M
	if pZ != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ho
	hr = m.G1
	if R != 0 {
		goto eH
	}
	hs = 26280
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr + hs
	p0 = m.G39
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, hr+49410, b+112)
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
	pS = m.G39
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_Format(m, pT, pR+98481, b+80)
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
	hg = 26280
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hf + hg
	pV = m.G39
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, hf+49410, b+96)
	a = m.M
	az = d2
	S = d3
	goto d
eM:
	hg = 99017
	goto eN
eF:
	p3 = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	p4 = Fn11502(m, p3)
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
	hs = 99017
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
	qf = m.G30
	eb = base.B2i32(ag == qf)
	goto bM
eC:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bR
	}
	qj = m.G8
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_GivenExceptionMatches(m, h4, qk)
	a = m.M
	if ql != 0 {
		goto eS
	}
	W = 0
	goto c
bR:
	h5 = Fn11433(m, ec)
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
	qm = m.G11
	qn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[89])))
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
	q8 = m.G11
	q9 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[89])))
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
	jk = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[90])))
	if d == jk {
		goto av
	}
	rp = m.G5
	if d == rp {
		goto e0
	}
	rq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = m.G15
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
	js = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[98])))
	if d == js {
		goto aF
	}
	rD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rE = m.G15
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
	rS = m.G11
	rT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[89])))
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
	qC = m.G26
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = m.Env.PyErr_Format(m, qD, qB+62991, b+32)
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
	qt = m.G12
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
	qp = m.G11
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
	rk = m.G12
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
	rc = m.G26
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, rb+62991, b+48)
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
	qF = m.G11
	qG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[89])))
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
	O = Fn11423(m, aE, c2, c1)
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
	qM = m.G12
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
	qI = m.G11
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[92])))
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
	qU = m.G11
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[89])))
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
	q1 = m.G12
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
	qX = m.G11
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
	rg = m.G11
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
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[98])))
	rR = m.G5
	if rQ != rR {
		goto w
	}
	goto aF
e1:
	jq = 0
	rB = m.Env.PyObject_RichCompare(m, d, jk, int32(2))
	a = m.M
	jr = Fn11503(m, rB)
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
	jz = Fn11503(m, rO)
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
	r0 = m.G12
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
	rW = m.G11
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
	sb = m.G11
	sc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[89])))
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
	sZ = m.G36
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
	lv = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[90])))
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
	td = m.G15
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
		r9 = Fn11504(m, c, e)
		a = m.M
		aj = r9
		goto cc
	}
gG:
	sa = Fn11505(m, c, e)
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
	sG = m.G11
	sH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[89])))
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
	si = m.G12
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
	se = m.G11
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
		so = Fn11504(m, c, y)
		a = m.M
		al = so
		goto cg
	}
gS:
	sp = Fn11505(m, c, y)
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
	sq = m.G11
	sr = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[89])))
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
	U = Fn11423(m, aL, c4, c3)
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
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[92])))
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
	sx = m.G12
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
	st = m.G11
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
	sN = m.G12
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
	sJ = m.G11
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
	sW = m.G26
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+62991, b+64)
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
	s1 = Fn11431(m, aN, an)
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
	s7 = m.G30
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
	lC = Fn11503(m, tn)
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
	mp = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[99])))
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
	nk = 99017
	goto cD
}
