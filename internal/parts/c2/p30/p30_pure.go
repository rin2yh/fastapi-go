//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p29"
	"unsafe"
)

func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, pI, b, pJ, fZ, pK, f0, pL, pM, f, f1, pN, f2, pO, f3, pP int32
	var pQ, c, pR, f4, pS, f5, pT, pU, D, f6, pV, pW, pX, pY, f7, f8 int32
	var f9, ga, gb, pZ, bN, cA, p0, p1, gc, gd, p2, p3, ge, gf, gg, ei int32
	var ej, gh, p4, gi, cB, ek, gj, gk, au, av, aw, aa, p5, p6, gl, p7 int32
	var el, gm, em, gn, gp, en, cC, eo, gq, p8, p9, qa, cD, gr, gs, gt int32
	var ep, gu, gv, gw, gx, gy, gz, gA, cE, gB, gC, gD, r, gE, gF, gG int32
	var gH, qb, qc, bb, eq, gI, gJ, gK, qd, qe, qf, qg, qh, qi, qj, qk int32
	var gL, gM, ql, ax, er, gN, gO, cF, qm, es, ay, qn, gP, et, gQ, eu int32
	var gR, qo, bc, J, K, gS, qp, qq, bd, be, gT, gU, ev, ew, gV, gW int32
	var az, ab, cG, cH, bO, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var g8, g9, ha, hb, qr, ex, qs, bP, hc, cI, hd, qt, cJ, aA, ac, qu int32
	var he, qv, qw, qx, qy, qz, ey, hf, ez, hg, qA, hh, eA, hi, qB, qC int32
	var eB, hj, u, cK, hk, qD, eC, qE, bQ, hl, hm, qF, qG, qH, hn, aB int32
	var ho, cL, z, hp, hq, eD, qI, hr, hs, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, qS, qT, cM, qU, cN, eE, ht, E, eF, qV, hu, qW, qX, qY int32
	var qZ, q0, q1, q2, q3, q4, q5, q6, cO, L, hv, q7, q8, hw, q9, ra int32
	var hx, hy, hz, hA, hB, bR, hC, hD, hE, hF, rb, rc, bS, hG, hH, hI int32
	var hJ, hK, hL, hM, cP, rd, bf, re, cQ, hN, hO, hP, hQ, hR, hS, cR int32
	var hT, hU, hV, hW, rf, rg, rh, hX, eG, hY, hZ, h0, aC, cS, aD, aE int32
	var bT, aF, cT, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, N, ri, rj int32
	var ib, ic, id, eH, ie, bU, ig, eI, ih, bg, bh, eJ, ii, ij, ik, cU int32
	var il, im, in, io, ip, iq, bi, cV, cW, rk, rl, cX, ir, is, it, iu int32
	var iv, iw, bj, ad, ix, cY, iy, iz, iA, iB, bV, iC, iD, bW, rm, rn int32
	var bk, bl, iE, iF, eK, eL, iG, iH, aG, ae, cZ, c0, bX, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, ro, rp, eM, iR, iS, rq, eN, rr, bY, iT int32
	var iU, rs, rt, ru, iV, eO, af, rv, iW, rw, iX, rx, ry, aH, bZ, rz int32
	var rA, c1, c2, iY, iZ, i0, i1, b0, bm, i2, i3, H, i4, i5, i6, i7 int32
	var i8, i9, b1, ja, rB, rC, jb, jc, jd, je, eP, rD, jf, rE, eQ, c3 int32
	var c4, jg, c5, b2, b3, b4, s, t, aI, ag, d, aJ, ah, rF, rG, jh int32
	var rH, eR, ji, eS, jj, jk, eT, c6, eU, jl, rI, rJ, rK, jm, jn, jo int32
	var jp, jq, jr, h, js, jt, ju, eV, jv, c7, rL, rM, jw, rN, rO, e int32
	var jx, jy, rP, jz, jA, rQ, rR, rS, rT, jB, rU, jC, eW, jD, jE, rV int32
	var eX, rW, b5, jF, jG, rX, rY, rZ, jH, eY, c8, r0, eZ, aK, r1, jI int32
	var e0, jJ, e1, jK, r2, bn, O, P, jL, e2, b6, r3, r4, r5, r6, bo int32
	var bp, jM, jN, e3, e4, jO, jP, aL, ai, c9, da, b7, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, r7, e5 int32
	var r8, b8, j8, db, j9, ka, kb, dc, kc, kd, e6, dd, ke, kf, kg, de int32
	var kh, ki, kj, kk, r9, df, aM, aj, sa, kl, sb, sc, sd, se, sf, e7 int32
	var km, e8, kn, sg, ko, e9, kp, sh, si, fa, kq, ak, dg, kr, sj, fb int32
	var sk, b9, ks, kt, sl, sm, sn, ku, aN, ca, A, kv, kw, fc, so, kx int32
	var ky, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, dh, sA, di, fd int32
	var kz, F, fe, sB, kA, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM int32
	var dj, kB, sN, sO, sP, kC, ff, Q, kD, sQ, sR, kE, sS, sT, kF, kG int32
	var kH, kI, kJ, cb, kK, kL, kM, kN, cc, sU, sV, kO, cd, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, bq, dk, dl, sW, sX, dm, kX, kY, kZ, k0, k1 int32
	var k2, dn, do, dp, aO, dq, aP, ce, aQ, dr, k3, k4, k5, k6, k7, k8 int32
	var k9, ds, la, lb, lc, R, sY, fg, sZ, ld, le, fh, lf, cf, lg, fi int32
	var lh, br, bs, fj, li, lj, lk, dt, ll, lm, ln, lo, lp, lq, bt, du int32
	var dv, s0, s1, dw, lr, ls, lt, lu, lv, lw, bu, al, lx, dx, ly, lz int32
	var lA, lB, cg, lC, lD, ch, s2, s3, bv, bw, lE, lF, fk, fl, lG, lH int32
	var aR, am, dy, dz, ci, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, cj int32
	var s4, s5, bx, by, lS, lT, fm, fn, lU, lV, aS, an, dA, dB, ck, lW int32
	var lX, lY, lZ, l3, l4, dC, l5, l6, l7, l8, s6, s7, l9, ma, mb, fo int32
	var s8, mc, fp, dD, v, S, w, T, I, U, g, V, ao, s9, ta, md int32
	var tb, fq, me, fr, mf, mg, fs, dE, ft, mh, tc, td, te, mi, mj, mk int32
	var ml, mm, mn, tf, fu, tg, cl, mo, mp, th, ti, tj, mq, fv, cm, tk int32
	var tl, bz, bA, mr, ms, fw, fx, mt, mu, aT, ap, dF, dG, cn, mv, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, aU, co, mF, mG, mH, mI, mJ, mK int32
	var tm, tn, cp, fy, mL, mM, mN, to, tp, tq, tr, ts, tt, tu, tv, mO int32
	var mP, tw, bB, mQ, mR, cq, dH, tx, fz, aV, ty, mS, fA, mT, fB, mU int32
	var tz, bC, W, X, mV, tA, tB, bD, bE, mW, mX, fC, fD, mY, mZ, aW int32
	var aq, dI, dJ, cr, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, dK, ne, nf, cs, ng, tC, dL, aX, ar, tD, nh, tE, tF, tG int32
	var tH, tI, fE, ni, fF, nj, tJ, nk, fG, nl, tK, tL, fH, nm, x, dM int32
	var nn, tM, fI, tN, ct, no, np, tO, tP, tQ, nq, aY, nr, dN, B, ns int32
	var nt, fJ, tR, nu, nv, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2 int32
	var dO, t3, dP, fK, nw, G, fL, t4, nx, t5, t6, t7, t8, t9, ua, ub int32
	var uc, ud, ue, uf, dQ, Y, ny, ug, uh, nz, ui, uj, nA, nB, nC, nD int32
	var nE, cu, nF, nG, nH, nI, uk, ul, cv, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, bF, dR, dS, um, un, dT, nR, nS, nT, nU, nV, nW, dU, nX, nY int32
	var nZ, n0, n1, n2, aZ, cw, a0, uo, up, n3, uq, n4, n5, n6, ur, n7 int32
	var n8, us, ut, n9, uu, oa, ob, uv, uw, oc, od, ux, oe, uy, of, uz int32
	var og, uA, uB, uC, uD, uE, uF, uG, uH, uI, oh, uJ, uK, C, oi, oj int32
	var ok, ol, om, on, a1, dV, a2, a3, cx, a4, dW, oo, op, oq, or, os int32
	var ot, ou, ov, ow, ox, Z, uL, uM, oy, oz, oA, fM, oB, cy, oC, fN int32
	var oD, bG, fO, bH, oE, oF, oG, dX, oH, oI, oJ, oK, oL, oM, bI, dY int32
	var dZ, uN, uO, d0, oN, oO, oP, oQ, oR, oS, bJ, cz, oT, d1, oU, oV int32
	var oW, oX, oY, oZ, o0, o1, o2, fP, bK, bL, o3, as, at, fQ, d2, d3 int32
	var fR, o4, o5, o6, o7, o8, o9, pa, bM, j, k, i, l, n, o, p int32
	var q, d4, pb, pc, d5, pd, pe, d6, pf, pg, d7, ph, pi, d8, pj, pk int32
	var d9, pl, pm, pn, po, pp, fS, fT, fU, fV, fW, fX, fY, ea, eb, ec int32
	var ed, ee, ef, eg, pq, pr, a5, eh, a6, a7, a8, a9, ba, ps, pt, pu int32
	var pv, pw, px, py, pz, pA, pB, pC, pD int32
	var uP, uQ, pE, pF, uR, uS, pG, pH int64
	var uT, uU, uV float64
	_, _, _, _, _, _, _ = re, rl, sX, s1, un, uI, uO
	y = 0
	pI = m.G0
	b = pI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	pJ = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[0])))
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if f0 == y {
		goto da
	}
	pL = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, l0, fZ)
	a = m.M
	f = pL
db:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	f1 = 0
	if f != 0 {
		goto dc
	}
	pa = 1033
dd:
	bM = 0
	j = bM
	k = bM
	i = f1
	l = pa
	n = bM
	o = bM
	p = bM
	q = bM
a:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d4 == 0 {
		goto y
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pb {
		goto y
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pc
	if pc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
y:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d5 == 0 {
		goto z
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pd {
		goto z
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pe
	if pe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
z:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d6 == 0 {
		goto A
	}
	pf = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pf {
		goto A
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pg
	if pg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
A:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if d7 == 0 {
		goto B
	}
	ph = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < ph {
		goto B
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pi
	if pi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
B:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto C
	}
	pj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pj {
		goto C
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pk
	if pk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
C:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 == 0 {
		goto D
	}
	pl = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < pl {
		goto D
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pm
	if pm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	pn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < pn {
		goto E
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = po
	if po != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	pp = m.G1
	Fn886(m, pp+19850, l, pp+2447)
	a = m.M
	fS = j
	fT = 0
	fU = k
	fV = n
	fW = o
	fX = p
	fY = q
de:
	if f == 0 {
		a5 = fS
		eh = fT
		a6 = fU
		a7 = fV
		a8 = fW
		a9 = fX
		ba = fY
		goto F
	}
	ea = fS
	eb = fT
	ec = fU
	ed = fV
	ee = fW
	ef = fX
	eg = fY
df:
	pq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pq {
		a5 = ea
		eh = eb
		a6 = ec
		a7 = ed
		a8 = ee
		a9 = ef
		ba = eg
		goto F
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pr
	if pr != 0 {
		a5 = ea
		eh = eb
		a6 = ec
		a7 = ed
		a8 = ee
		a9 = ef
		ba = eg
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	a5 = ea
	eh = eb
	a6 = ec
	a7 = ed
	a8 = ee
	a9 = ef
	ba = eg
F:
	if a7 == 0 {
		goto G
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ps {
		goto G
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = pt
	if pt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	if a6 == 0 {
		goto H
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pu {
		goto H
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pv
	if pv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
H:
	if a5 == 0 {
		goto I
	}
	pw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pw {
		goto I
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = px
	if px != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
I:
	if a8 == 0 {
		goto J
	}
	py = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < py {
		goto J
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pz
	if pz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if a9 == 0 {
		goto K
	}
	pA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pA {
		goto K
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pB
	if pB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	if ba == 0 {
		goto L
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pC {
		goto L
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pD
	if pD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
L:
	m.G0 = b + 96
	return eh
da:
	pM = m.Env.PyObject_GetAttr(m, l0, fZ)
	a = m.M
	f = pM
	goto db
dc:
	pN = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[1])))
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if f3 == 0 {
		goto dg
	}
	pP = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, l0, f2)
	a = m.M
	c = pP
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c != 0 {
		goto di
	}
	pa = 1034
	goto dd
dg:
	pQ = m.Env.PyObject_GetAttr(m, l0, f2)
	a = m.M
	c = pQ
	goto dh
di:
	pR = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[2])))
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if f5 == 0 {
		goto dj
	}
	pT = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, l0, f4)
	a = m.M
	D = pT
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	f6 = 1036
	if D == 0 {
		d2 = f1
		d3 = f6
		goto l
	}
	pV = m.G12
	if D == pV {
		goto br
	}
	pW = m.G11
	if D == pW {
		goto br
	}
	pX = m.G5
	if D != pX {
		goto dl
	}
br:
	pY = m.G12
	f9 = base.B2i32(D == pY)
dm:
	ga = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ga {
		goto bs
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gb
	if gb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	pZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[3])))
	cA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if f9 != 0 {
		goto dn
	}
	if 1073741823 < cA {
		gc = bN
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cA + 1
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[3])))
	gc = p1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p2 = m.G37
	if gd == p2 {
		goto dp
	}
	p3 = m.G32
	if gd != p3 {
		goto dq
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	ge = 0
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gf {
		cB = ge
		ek = ge
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gf + 1
	gg = 0
	cB = gg
	ek = gg
bt:
	gj = b + 52
	gk = 0
	au = gk
	av = gk
	aw = ek
dr:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cB != 0 {
		goto ds
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	p6 = m.G37
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if p5 != p6 {
		goto dt
	}
	if gl <= aw {
		goto m
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	el = *(*int32)(unsafe.Add(a, uint32(p7+aw<<2)))
	gm = *(*int32)(unsafe.Add(a, uint32(el)))
	if gm < 1073741824 {
		gp = gm
		en = el
		goto bu
	}
	cC = el
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cC
	cE = cC
	gB = aw + 1
du:
	if au == 0 {
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto M
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gE + 1
dv:
	if av == 0 {
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gG
	if gG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
N:
	gH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qb = m.G24
	qc = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[4])))
	if gH != qb {
		goto dw
	}
	eq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eq&1 == 0 {
		goto dx
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gI {
		er = bb
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gI + 1
	er = bb
bw:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto bx
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	cF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qm = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	es = qm
dy:
	ay = *(*int32)(unsafe.Add(a, uint32(es)))
	if ay == 0 {
		goto dz
	}
	qn = m.G5
	if ay != qn {
		goto dA
	}
dz:
	gP = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if gP != 0 {
		es = gP
		goto dy
	}
	et = 0
	bc = et
	J = et
	K = et
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gS {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gS + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	qp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qq = m.G22
	if qp == qq {
		goto dD
	}
	az = f
	ab = 0
	cG = -2147483647
	cH = gj
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	bO = Fn895(m, az, cH, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	if ab == 0 {
		goto P
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gX {
		goto P
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gY
	if gY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gZ {
		goto by
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g0
	if g0 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
by:
	if bO == 0 {
		goto dE
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < g1 {
		goto bz
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = g2
	if g2 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bz:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g3
	if J == g3 {
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g4 {
		goto Q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g5
	if g5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	if bc == 0 {
		goto R
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g6 {
		goto R
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = g7
	if g7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	if K == 0 {
		goto S
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		goto S
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g9
	if g9 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	hb = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[5])))
	ex = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[6])))
	qs = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qr, ex, qs)
	a = m.M
	if bP == 0 {
		goto dG
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hc {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hc + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	bW = bP
dI:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rn = m.G22
	if rm == rn {
		goto dJ
	}
	aG = c
	ae = 0
	cZ = -2147483647
	c0 = gj
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	bX = Fn895(m, aG, c0, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	if ae == 0 {
		goto U
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iI {
		goto U
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iJ
	if iJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iK {
		goto bA
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iL
	if iL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iM {
		goto bB
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iN
	if iN != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bB:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iO
	if bX != 0 {
		goto dK
	}
	as = iO
	at = 1043
c:
	fQ = 0
	j = cE
	k = r
	i = as
	l = at
	n = c
	o = fQ
	p = fQ
	q = fQ
	goto a
dj:
	pU = m.Env.PyObject_GetAttr(m, l0, f4)
	a = m.M
	D = pU
	goto dk
bC:
	o9 = 0
	j = o9
	k = o9
	i = o4
	l = o5
	n = c
	o = o6
	p = o7
	q = o8
	goto a
l:
	fR = 0
	o4 = d2
	o5 = d3
	o6 = fR
	o7 = fR
	o8 = fR
	goto bC
dl:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f8 < f7 {
		d2 = f7
		d3 = f6
		goto l
	}
	f9 = f8
	goto dm
dn:
	if 1073741823 < cA {
		eM = bN
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cA + 1
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[3])))
	eM = rp
dL:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iR
	iS = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[5])))
	eN = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[7])))
	rr = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, rq, eN, rr)
	a = m.M
	if bY == iR {
		goto dM
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iT {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	af = bY
dO:
	rv = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[8])))
	rw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if iX == 0 {
		goto dP
	}
	rx = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, l0, iW)
	a = m.M
	aH = rx
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	bZ = 1047
	if aH != 0 {
		goto dR
	}
	bK = 0
	bL = bZ
d:
	o3 = 0
	o4 = bK
	o5 = bL
	o6 = eM
	o7 = o3
	o8 = o3
	goto bC
dq:
	ei = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = 0
	gh = 1037
	if ei == ej {
		d2 = ej
		d3 = gh
		goto l
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(p4)+112))
	if gi == 0 {
		d2 = ej
		d3 = gh
		goto l
	}
	cB = gi
	ek = -1
	goto bt
m:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto bD
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bD:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gt
	ep = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gu = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gu {
		goto bE
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gv
	if gv != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gw = m.G5
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < gx {
		gz = gw
		goto dS
	}
	gy = m.G5
	*(*int32)(unsafe.Add(a, uint32(gy))) = gx + 1
	gz = gy
dS:
	gA = 0
	ea = au
	eb = gz
	ec = av
	ed = c
	ee = gt
	ef = gA
	eg = gA
	goto df
ds:
	eo = m.T0[cB].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eo
	if eo != 0 {
		cE = eo
		gB = aw
		goto du
	}
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto m
	}
	p8 = m.G27
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = Fn924(m, gq, p9)
	a = m.M
	if qa != 0 {
		goto dT
	}
	cD = 0
	j = au
	k = av
	i = cD
	l = 1037
	n = c
	o = cD
	p = cD
	q = cD
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(en))) = gp + 1
	cC = en
	goto bv
dt:
	if gl <= aw {
		goto m
	}
	em = *(*int32)(unsafe.Add(a, uint32(aa+aw<<2+16)))
	gn = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gn {
		cC = em
		goto bv
	}
	gp = gn
	en = em
	goto bu
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	if ax != 0 {
		er = ax
		goto bw
	}
	as = 0
	at = 1037
	goto c
dU:
	gL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if gJ != 0 {
		goto dV
	}
	gM = gL
dW:
	ql = m.Env.PyLong_FromLong(m, gM+1)
	a = m.M
	ax = ql
	goto e
dw:
	qi = m.G23
	if gH != qi {
		goto dX
	}
	uT = *(*float64)(unsafe.Add(a, uint32(r)+8))
	qj = m.Env.PyFloat_FromDouble(m, base.F64_add(uT, float64(1)))
	a = m.M
	ax = qj
	goto e
dx:
	gJ = eq & 2
	gK = int32(uint32(eq) >> 3)
	if gK == 1 {
		goto dU
	}
	if gK != 2 {
		goto dY
	}
	uP = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	uQ = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	pE = uP<<30 | uQ
	if gJ != 0 {
		goto dZ
	}
	pF = pE
d0:
	qd = m.Env.PyLong_FromLongLong(m, pF+1)
	a = m.M
	ax = qd
	goto e
dY:
	qe = m.G24
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+48))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, r, bb)
	a = m.M
	ax = qh
	goto e
dZ:
	pF = 0 - pE
	goto d0
dX:
	qk = m.Env.PyNumber_Add(m, r, bb)
	a = m.M
	ax = qk
	goto e
dV:
	gM = 0 - gL
	goto dW
dA:
	gQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gQ {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = gQ + 1
d1:
	eu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < gR {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = gR + 1
d2:
	qo = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	bc = ay
	J = eu
	K = qo
	goto dB
dD:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gT {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gT + 1
d3:
	gU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	ev = 2
	ew = b + 48
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gV {
		az = be
		ab = bd
		cG = ev
		cH = ew
		goto O
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gW
	if gW != 0 {
		az = be
		ab = bd
		cG = ev
		cH = ew
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = be
	ab = bd
	cG = ev
	cH = ew
	goto O
f:
	ix = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	cY = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = bc
	if cY == 0 {
		goto V
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iy {
		goto V
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iz
	if iz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
V:
	if J == 0 {
		goto W
	}
	iA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iA {
		goto W
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iB
	if iB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	bV = 0
	if K == bV {
		as = bV
		at = ad
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iC {
		as = bV
		at = ad
		goto c
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iD
	if iD != 0 {
		as = bV
		at = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	as = bV
	at = ad
	goto c
n:
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cT == aF {
		goto X
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < h1 {
		goto X
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = h2
	if h2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
X:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h3
	if aE == h3 {
		goto Y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h4 {
		goto Y
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h5
	if h5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	if aD == 0 {
		goto Z
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h6 {
		goto Z
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h7
	if h7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	if aC == 0 {
		goto aa
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h8 {
		goto aa
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h9
	if h9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	ia = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	N = *(*int32)(unsafe.Add(a, uint32(ia)))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ri
	if N == 0 {
		goto d5
	}
	rj = m.G5
	if N != rj {
		goto d6
	}
d5:
	ib = 0
	if N == ib {
		goto ab
	}
	ic = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ic {
		goto ab
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = id
	if id != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	ih = 0
	bg = ih
	bh = ih
	eJ = ib
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	Fn887(m, bT, b+44, b+40, b+36)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ii {
		goto bF
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ij
	if ij != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bF:
	ik = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = eJ
	if cU == 0 {
		goto ac
	}
	il = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < il {
		goto ac
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = im
	if im != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ac:
	if bh == 0 {
		goto ad
	}
	in = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < in {
		goto ad
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = io
	if io != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ad:
	if bg == 0 {
		goto ae
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ip {
		goto ae
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iq
	if iq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cW == 0 {
		goto bG
	}
	rk = *(*int32)(unsafe.Add(a, uint32(cW)+20))
	if rk == bi {
		goto bG
	}
	rl = m.Env.PyException_SetTraceback(m, cW, bi)
	a = m.M
bG:
	cX = *(*int32)(unsafe.Add(a, uint32(bT)+88))
	*(*int32)(unsafe.Add(a, uint32(bT)+88)) = cW
	if cX == 0 {
		goto af
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ir {
		goto af
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = is
	if is != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
af:
	if cV == 0 {
		goto ag
	}
	it = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < it {
		goto ag
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iu
	if iu != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ag:
	if bi == 0 {
		goto ah
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iv {
		goto ah
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iw
	if iw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ah:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	ad = cS
	goto f
bH:
	aC = hZ
	cS = h0
	aD = 0
	aE = u
	goto n
bI:
	hZ = 0
	h0 = 1041
	goto bH
bJ:
	aC = 0
	cS = cL
	aD = hY
	aE = u
	goto n
dG:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto bK
	}
	rf = m.G17
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	rh = m.Env.PyErr_GivenExceptionMatches(m, hW, rg)
	a = m.M
	if rh != 0 {
		goto d8
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hX
	as = hX
	at = 1043
	goto c
dE:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	hd = *(*int32)(unsafe.Add(a, uint32(cF)+88))
	qt = m.G53
	cJ = 1039
	if hd == cI {
		ad = cJ
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(hd)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(qt)))
	if aA == ac {
		goto ai
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	he = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if he&67108864 == 0 {
		goto d9
	}
	qv = Fn900(m, aA, ac)
	a = m.M
	eB = qv
bL:
	if eB == 0 {
		ad = cJ
		goto f
	}
ai:
	hj = m.G1
	Fn886(m, hj+19850, 1039, hj+2447)
	a = m.M
	Fn887(m, cF, b+84, b+76, b+80)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cK {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cK + 1
	if cK == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cK + 2
bM:
	hk = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[5])))
	eC = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[9])))
	qE = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, qD, eC, qE)
	a = m.M
	if bQ == 0 {
		goto ea
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hl {
		aB = bQ
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hl + 1
	aB = bQ
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ho
	cL = 1041
	z = Fn895(m, aB, b+52, -2147483647)
	a = m.M
	if z == ho {
		hY = aB
		goto bJ
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hp {
		goto bO
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hq
	if hq != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bO:
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qI = m.G25
	if eD != qI {
		goto eb
	}
	hr = *(*int32)(unsafe.Add(a, uint32(z)))
	if hr <= 1073741823 {
		goto ec
	}
	E = z
aj:
	eF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qV = m.G25
	if eF != qV {
		goto ed
	}
	hu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hu {
		L = r
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hu + 1
	L = r
bP:
	hv = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	hw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	q9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ra = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hy = 25
	hz = 31
	hA = 2
	hB = 7
	bR = Fn1025(m, b+48, 4, q9+ra+23, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
	a = m.M
	if bR != 0 {
		goto ee
	}
	aC = L
	cS = cL
	aD = E
	aE = u
	goto n
d9:
	qw = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+84))
	if -1 < qx {
		goto o
	}
	if -1 < he {
		goto o
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if qy&1073741824 == 0 {
		goto o
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+87)))
	if qz&64 == 0 {
		goto o
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if ey == 0 {
		goto ef
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hf < 1 {
		ad = cJ
		goto f
	}
	ez = ey + 16
	hg = hf
eg:
	qA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if qA == ac {
		goto ai
	}
	hh = hg + -1
	if hh == 0 {
		ad = cJ
		goto f
	}
	ez = ez + 4
	hg = hh
	goto eg
o:
	qC = m.Env.PyErr_GivenExceptionMatches(m, aA, ac)
	a = m.M
	eB = qC
	goto bL
ef:
	eA = aA
eh:
	if eA == 0 {
		goto ei
	}
	hi = *(*int32)(unsafe.Add(a, uint32(eA)+128))
	if hi != ac {
		eA = hi
		goto eh
	}
	goto ai
ei:
	qB = m.G19
	eB = base.B2i32(ac == qB)
	goto bL
ea:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto ej
	}
	qF = m.G17
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, hm, qG)
	a = m.M
	if qH == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	hn = Fn899(m, eC)
	a = m.M
	if hn == 0 {
		goto bI
	}
	aB = hn
	goto bN
bQ:
	if 1073741823 < eE {
		E = cN
		goto aj
	}
	ht = eE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ht
	if ht != 0 {
		E = cN
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	E = cN
	goto aj
eb:
	qJ = m.G24
	if eD != qJ {
		goto ek
	}
	qK = m.G24
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
	qM = m.T0[qL].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	cM = qM
bR:
	if cM == 0 {
		hZ = z
		h0 = cL
		goto bH
	}
	qU = *(*int32)(unsafe.Add(a, uint32(z)))
	cN = cM
	eE = qU
	goto bQ
ec:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = hs
	cN = z
	eE = hs
	goto bQ
ek:
	qN = m.G23
	if eD == qN {
		qO = m.G23
		qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
		qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		cM = qQ
		goto bR
	}
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[12])))
	qT = m.Env.PyObject_Format(m, z, qS)
	a = m.M
	cM = qT
	goto bR
ed:
	qW = m.G24
	if eF != qW {
		goto el
	}
	qX = m.G24
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+44))
	qZ = m.T0[qY].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	cO = qZ
bS:
	if cO == 0 {
		hY = E
		goto bJ
	}
	L = cO
	goto bP
el:
	q0 = m.G23
	if eF == q0 {
		q1 = m.G23
		q2 = *(*int32)(unsafe.Add(a, uint32(q1)+44))
		q3 = m.T0[q2].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		cO = q3
		goto bS
	}
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[12])))
	q6 = m.Env.PyObject_Format(m, r, q5)
	a = m.M
	cO = q6
	goto bS
ee:
	hC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hC {
		goto bT
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hD
	if hD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bT:
	hE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hE {
		goto bU
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hF
	if hF != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	bS = m.Env.PyObject_VectorcallMethod(m, rc, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	hG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hG {
		goto bV
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hH
	if hH != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	hI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hI {
		goto bW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hJ
	if hJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bW:
	if bS != 0 {
		goto em
	}
	hT = 0
	hU = cL
en:
	hV = 0
	aC = hT
	cS = hU
	aD = hV
	aE = hV
	goto n
em:
	hK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hK {
		goto bX
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hL
	if hL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hM = m.Env.PyThreadState_Get(m)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	rd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if rd == bf {
		goto eo
	}
	re = m.Env.PyException_SetTraceback(m, u, bf)
	a = m.M
eo:
	cQ = *(*int32)(unsafe.Add(a, uint32(hM)+88))
	*(*int32)(unsafe.Add(a, uint32(hM)+88)) = u
	if cQ == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hN {
		goto ak
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hO
	if hO != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ak:
	if cP == 0 {
		goto al
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hP {
		goto al
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = hQ
	if hQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
al:
	if bf == 0 {
		goto am
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hR {
		goto am
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hS
	if hS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
am:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	hT = cR
	hU = 1042
	goto en
bK:
	eG = Fn899(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eG
	if eG != 0 {
		bW = eG
		goto dI
	}
	as = 0
	at = 1043
	goto c
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bK
d6:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ie {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ie + 1
ep:
	bU = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bU != 0 {
		goto eq
	}
	eI = 0
bY:
	bg = eI
	bh = eH
	eJ = N
	goto d7
eq:
	ig = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ig {
		eI = bU
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ig + 1
	eI = bU
	goto bY
dJ:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iE {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iE + 1
er:
	iF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iF {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iF + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	eK = 2
	eL = b + 48
	iG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iG {
		aG = bl
		ae = bk
		cZ = eK
		c0 = eL
		goto T
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iH
	if iH != 0 {
		aG = bl
		ae = bk
		cZ = eK
		c0 = eL
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aG = bl
	ae = bk
	cZ = eK
	c0 = eL
	goto T
dK:
	iP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iP {
		goto bZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iQ
	if iQ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = cE
	av = r
	aw = gB
	goto dr
dM:
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto b0
	}
	rs = m.G17
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, iU, rt)
	a = m.M
	if ru != 0 {
		goto et
	}
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iV
	bK = iV
	bL = 1047
	goto d
b0:
	eO = Fn899(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eO
	if eO != 0 {
		af = eO
		goto dO
	}
	bK = 0
	bL = 1047
	goto d
et:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
dP:
	ry = m.Env.PyObject_GetAttr(m, l0, iW)
	a = m.M
	aH = ry
	goto dQ
dR:
	rz = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rA = m.G22
	if rz == rA {
		goto eu
	}
	b0 = af
	bm = 0
	i2 = b + 52
	i3 = -2147483646
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	H = Fn895(m, b0, i2, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if bm == 0 {
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i4 {
		goto an
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i5
	if i5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i6 {
		goto b1
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i7
	if i7 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i8 {
		goto b2
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i9
	if i9 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
b2:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	if H == b1 {
		bK = b1
		bL = bZ
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rB = m.G37
	if ja == rB {
		goto ew
	}
	rC = m.G32
	if ja != rC {
		goto ex
	}
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	jb = 0
	jc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jc {
		c5 = jb
		b2 = jb
		goto ao
	}
	jd = jc + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = jd
	je = 0
	eQ = jd
	c3 = je
	c4 = je
ey:
	if 1073741823 < eQ {
		c5 = c3
		b2 = c4
		goto ao
	}
	jg = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jg
	if jg != 0 {
		c5 = c3
		b2 = c4
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	c5 = c3
	b2 = c4
ao:
	b3 = b + 52
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	s = b4
	t = b4
	aI = b4
	ag = b4
	d = eM
	aJ = c5
ez:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b2 != 0 {
		goto eA
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rG = m.G37
	jh = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if rF != rG {
		goto eB
	}
	if jh <= aJ {
		goto p
	}
	rH = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(rH+aJ<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(eR)))
	if ji < 1073741824 {
		jk = ji
		eT = eR
		goto b3
	}
	c6 = eR
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c6
	h = c6
	js = aJ + 1
eC:
	if aI == 0 {
		goto ap
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jt {
		goto ap
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ju
	if ju != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	jv = m.Env.PyObject_Size(m, h)
	a = m.M
	if jv == -1 {
		fP = eV
		goto aq
	}
	c7 = m.Env.PyLong_FromSsize_t(m, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	if c7 == 0 {
		fP = eV
		goto aq
	}
	rL = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	rM = m.G24
	if rL == rM {
		e = c7
		goto eD
	}
	jw = 0
	rN = Fn1070(m, b+92)
	a = m.M
	if rN < jw {
		fP = jw
		goto aq
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = rO
eD:
	if ag == 0 {
		goto ar
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto ar
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	rP = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[4])))
	if e == jz {
		goto b5
	}
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rQ = m.G24
	if jA != rQ {
		goto eE
	}
	rR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rR&-6 != 8 {
		goto eF
	}
	rS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eW = base.B2i32(rS != 1)
b6:
	if eW == 0 {
		goto b5
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jD + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	jE = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[5])))
	eX = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[14])))
	rW = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, rV, eX, rW)
	a = m.M
	if b5 == 0 {
		goto eH
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jF {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	cj = b5
eJ:
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s5 = m.G22
	if s4 == s5 {
		goto eK
	}
	aS = c
	an = 0
	dA = -2147483647
	dB = b3
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	ck = Fn895(m, aS, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	if an == 0 {
		goto at
	}
	lW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lW {
		goto at
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lX
	if lX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lY {
		goto b7
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lZ
	if lZ != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < l3 {
		goto b8
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = l4
	if l4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b8:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	if ck == dC {
		o2 = dC
		goto b9
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < l5 {
		goto ca
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = l6
	if l6 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l7 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l7 + 1
eL:
	l8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s6 = m.G37
	if l8 == s6 {
		goto eM
	}
	s7 = m.G32
	if l8 != s7 {
		goto eN
	}
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	l9 = 0
	ma = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ma {
		fp = l9
		dD = l9
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ma + 1
	mb = 0
	fp = mb
	dD = mb
cb:
	S = s
	T = t
	U = fp
	V = d
	v = S
	w = T
	I = U
	g = V
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dD != 0 {
		goto eO
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ta = m.G37
	md = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if s9 != ta {
		goto eP
	}
	if md <= I {
		goto r
	}
	tb = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(tb+I<<2)))
	me = *(*int32)(unsafe.Add(a, uint32(fq)))
	if me < 1073741824 {
		mg = me
		fs = fq
		goto cc
	}
	dE = fq
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	aU = dE
	co = I + 1
eQ:
	if v == 0 {
		goto au
	}
	mF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mF {
		goto au
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mG
	if mG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mH {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mH + 1
eR:
	if w == 0 {
		goto av
	}
	mI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mI {
		goto av
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = mJ
	if mJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	mK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tm = m.G24
	tn = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[4])))
	if mK != tm {
		goto eS
	}
	fy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fy&1 == 0 {
		goto eT
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mL {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = mL + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cp
eV:
	mQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mQ {
		goto ce
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mR
	if mR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ce:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	fz = tx
eW:
	aV = *(*int32)(unsafe.Add(a, uint32(fz)))
	if aV == 0 {
		goto eX
	}
	ty = m.G5
	if aV != ty {
		goto eY
	}
eX:
	mS = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	if mS != 0 {
		fz = mS
		goto eW
	}
	fA = 0
	bC = fA
	W = fA
	X = fA
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mV {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = mV + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	tA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tB = m.G22
	if tA == tB {
		goto e1
	}
	aW = f
	aq = 0
	dI = -2147483647
	dJ = b3
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	cr = Fn895(m, aW, dJ, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	if aq == 0 {
		goto ax
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < m0 {
		goto ax
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = m1
	if m1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cf:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = m4
	if cr == m4 {
		goto e2
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < m5 {
		goto cg
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = m6
	if m6 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cg:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m7
	if W == m7 {
		goto ay
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < m8 {
		goto ay
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = m9
	if m9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if bC == 0 {
		goto az
	}
	na = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < na {
		goto az
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nb
	if nb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
az:
	if X == 0 {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	nc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nc {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nd
	if nd != 0 {
		S = aU
		T = g
		U = co
		V = cq
		v = S
		w = T
		I = U
		g = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	S = aU
	T = g
	U = co
	V = cq
	v = S
	w = T
	I = U
	g = V
	goto q
eu:
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iY {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = iY + 1
e3:
	iZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iZ {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = iZ + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c2
	i0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i0 {
		goto ch
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i1
	if i1 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ch:
	b0 = c2
	bm = c1
	i2 = b + 48
	i3 = 3
	goto ev
ex:
	eP = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	if eP == 0 {
		bK = b1
		bL = bZ
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(rD)+112))
	if jf == 0 {
		bK = b1
		bL = bZ
		goto d
	}
	rE = *(*int32)(unsafe.Add(a, uint32(H)))
	eQ = rE
	c3 = -1
	c4 = jf
	goto ey
aq:
	j = s
	k = t
	i = fP
	l = 1048
	n = c
	o = d
	p = h
	q = ag
	goto a
b9:
	j = s
	k = t
	i = o2
	l = 1050
	n = c
	o = d
	p = h
	q = e
	goto a
ci:
	j = s
	k = t
	i = d
	l = 1051
	n = c
	o = d
	p = h
	q = e
	goto a
cj:
	j = aU
	k = g
	i = o0
	l = o1
	n = c
	o = d
	p = h
	q = e
	goto a
g:
	oT = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	d1 = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = bC
	if d1 == 0 {
		goto aA
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oU {
		goto aA
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oV
	if oV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aA:
	if W == 0 {
		goto aB
	}
	oW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < oW {
		goto aB
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = oX
	if oX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	if X == 0 {
		goto aC
	}
	oY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oY {
		goto aC
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = oZ
	if oZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	o0 = cq
	o1 = cz
	goto cj
s:
	cx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	dW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dW == a4 {
		goto aD
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oo {
		goto aD
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = op
	if op != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aD:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oq
	if a2 == oq {
		goto aE
	}
	or = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < or {
		goto aE
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = os
	if os != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aE:
	if a1 == 0 {
		goto aF
	}
	ot = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ot {
		goto aF
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ou
	if ou != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aF:
	if a3 == 0 {
		goto aG
	}
	ov = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ov {
		goto aG
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ow
	if ow != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aG:
	ox = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(ox)))
	uL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ox))) = uL
	if Z == 0 {
		goto e5
	}
	uM = m.G5
	if Z != uM {
		goto e6
	}
e5:
	oy = 0
	if Z == oy {
		goto aH
	}
	oz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < oz {
		goto aH
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = oA
	if oA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	oD = 0
	bG = oD
	fO = oy
	bH = oD
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn887(m, cx, b+24, b+28, b+32)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < oE {
		goto ck
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oF
	if oF != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ck:
	oG = *(*int32)(unsafe.Add(a, uint32(cx)+92))
	dX = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oG))) = fO
	if dX == 0 {
		goto aI
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < oH {
		goto aI
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oI
	if oI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aI:
	if bH == 0 {
		goto aJ
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oJ {
		goto aJ
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = oK
	if oK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aJ:
	if bG == 0 {
		goto aK
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < oL {
		goto aK
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = oM
	if oM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dZ == 0 {
		goto cl
	}
	uN = *(*int32)(unsafe.Add(a, uint32(dZ)+20))
	if uN == bI {
		goto cl
	}
	uO = m.Env.PyException_SetTraceback(m, dZ, bI)
	a = m.M
cl:
	d0 = *(*int32)(unsafe.Add(a, uint32(cx)+88))
	*(*int32)(unsafe.Add(a, uint32(cx)+88)) = dZ
	if d0 == 0 {
		goto aL
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oN {
		goto aL
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oO
	if oO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aL:
	if dY == 0 {
		goto aM
	}
	oP = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oP {
		goto aM
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oQ
	if oQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aM:
	if bI == 0 {
		goto aN
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oR {
		goto aN
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oS
	if oS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aN:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	cz = dV
	goto g
cm:
	a1 = ol
	dV = om
	a2 = 0
	a3 = on
	goto s
cn:
	ol = 0
	om = 1055
	on = x
	goto cm
e8:
	a1 = 0
	dV = dN
	a2 = ok
	a3 = x
	goto s
p:
	jm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jm {
		goto co
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jn
	if jn != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	jo = m.G5
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < jp {
		jr = jo
		goto e9
	}
	jq = m.G5
	*(*int32)(unsafe.Add(a, uint32(jq))) = jp + 1
	jr = jq
e9:
	fS = s
	fT = jr
	fU = t
	fV = c
	fW = d
	fX = aI
	fY = ag
	goto de
eA:
	eU = m.T0[b2].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	if eU != 0 {
		h = eU
		js = aJ
		goto eC
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto p
	}
	rI = m.G27
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = Fn924(m, jl, rJ)
	a = m.M
	if rK != 0 {
		goto fa
	}
	j = s
	k = t
	i = 0
	l = bZ
	n = c
	o = d
	p = aI
	q = ag
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(eT))) = jk + 1
	c6 = eT
	goto b4
eB:
	if jh <= aJ {
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ah+aJ<<2+16)))
	jj = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < jj {
		c6 = eS
		goto b4
	}
	jk = jj
	eT = eS
	goto b3
fa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cp:
	goto e8
h:
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	uo = m.G5
	if d == uo {
		goto fb
	}
	up = m.G5
	if e == up {
		goto aO
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(n3) {
		goto fc
	}
	uq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n4 = uq * (1 - n3&3)
	if n4 != 0 {
		goto fd
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n5 {
		C = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n5 + 1
	C = e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	if C != 0 {
		goto fe
	}
	j = aZ
	k = a0
	i = 0
	l = 1065
	n = c
	o = d
	p = h
	q = e
	goto a
cq:
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
	aZ = nZ
	cw = n0
	a0 = n1
	goto h
b5:
	c8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	eZ = r0
ff:
	aK = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if aK == 0 {
		goto fg
	}
	r1 = m.G5
	if aK != r1 {
		goto fh
	}
fg:
	jI = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if jI != 0 {
		eZ = jI
		goto ff
	}
	e0 = 0
	bn = e0
	O = e0
	P = e0
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jL {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jL + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	e2 = 0
	b6 = Fn896(m, h, e2, e2)
	a = m.M
	if b6 == e2 {
		goto fk
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r4 = m.G22
	if r3 == r4 {
		goto fl
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = r5
	ai = r6
	c9 = -2147483647
	da = b3
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	b7 = Fn895(m, aL, da, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b7
	if ai == 0 {
		goto aQ
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jQ {
		goto aQ
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jR
	if jR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	jS = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jS {
		goto cr
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jT
	if jT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jU {
		goto cs
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jV
	if jV != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cs:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jW
	if b7 == jW {
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jX {
		goto ct
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jY
	if jY != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ct:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jZ
	if O == jZ {
		goto aR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j0 {
		goto aR
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j1
	if j1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	if bn == 0 {
		goto aS
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j2 {
		goto aS
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j3
	if j3 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aS:
	if P == 0 {
		goto aT
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j4 {
		goto aT
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j5
	if j5 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	j7 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[5])))
	e5 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[6])))
	r8 = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, r7, e5, r8)
	a = m.M
	if b8 == 0 {
		goto fn
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j8 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = j8 + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	ch = b8
fp:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s3 = m.G22
	if s2 == s3 {
		goto fq
	}
	aR = c
	am = 0
	dy = -2147483647
	dz = b3
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	ci = Fn895(m, aR, dz, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	if am == 0 {
		goto aV
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lI {
		goto aV
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lJ
	if lJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	lK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lK {
		goto cu
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lL
	if lL != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lM {
		goto cv
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = lN
	if lN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cv:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lO
	if ci != 0 {
		goto fr
	}
	j = s
	k = t
	i = lO
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
eE:
	rT = m.G23
	if jA == rT {
		uU = *(*float64)(unsafe.Add(a, uint32(e)+8))
		eW = base.F64_ne(uU, float64(1))
		goto b6
	}
	jB = 0
	rU = m.Env.PyObject_RichCompare(m, e, jz, int32(3))
	a = m.M
	jC = Fn988(m, rU)
	a = m.M
	if jB <= jC {
		eW = jC
		goto b6
	}
	j = s
	k = t
	i = jB
	l = 1049
	n = c
	o = d
	p = h
	q = e
	goto a
eH:
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto cw
	}
	rX = m.G17
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, jG, rY)
	a = m.M
	if rZ != 0 {
		goto fs
	}
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jH
	o2 = jH
	goto b9
cw:
	eY = Fn899(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eY
	if eY != 0 {
		cj = eY
		goto eJ
	}
	j = s
	k = t
	i = 0
	l = 1050
	n = c
	o = d
	p = h
	q = e
	goto a
fs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
fh:
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jJ {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = jJ + 1
ft:
	e1 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jK {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jK + 1
fu:
	r2 = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	bn = aK
	O = e1
	P = r2
	goto fi
j:
	lx = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	dx = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = bn
	if dx == 0 {
		goto aW
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ly {
		goto aW
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lz
	if lz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aW:
	if O == 0 {
		goto aX
	}
	lA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lA {
		goto aX
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lB
	if lB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	cg = 0
	if P == cg {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lC {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lD
	if lD != 0 {
		j = s
		k = t
		i = cg
		l = al
		n = c
		o = d
		p = h
		q = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	j = s
	k = t
	i = cg
	l = al
	n = c
	o = d
	p = h
	q = e
	goto a
t:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dr == aQ {
		goto aY
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < k3 {
		goto aY
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = k4
	if k4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aY:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k5
	if aP == k5 {
		goto aZ
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < k6 {
		goto aZ
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = k7
	if k7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aZ:
	if aO == 0 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k8 {
		goto a0
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k9
	if k9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a0:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ds == 0 {
		goto a1
	}
	la = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < la {
		goto a1
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lb
	if lb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
a1:
	lc = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	R = *(*int32)(unsafe.Add(a, uint32(lc)))
	sY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(lc))) = sY
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fg
	if R == fg {
		goto fv
	}
	sZ = m.G5
	if R != sZ {
		goto fw
	}
fv:
	if R == 0 {
		goto a2
	}
	ld = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ld {
		goto a2
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = le
	if le != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	lh = 0
	br = lh
	bs = lh
	fj = fg
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn887(m, ce, b+44, b+40, b+36)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < li {
		goto cx
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lj
	if lj != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cx:
	lk = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	dt = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = fj
	if dt == 0 {
		goto a3
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ll {
		goto a3
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lm
	if lm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
a3:
	if bs == 0 {
		goto a4
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ln {
		goto a4
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lo
	if lo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a4:
	if br == 0 {
		goto a5
	}
	lp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lp {
		goto a5
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lq
	if lq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	du = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dv == 0 {
		goto cy
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if s0 == bt {
		goto cy
	}
	s1 = m.Env.PyException_SetTraceback(m, dv, bt)
	a = m.M
cy:
	dw = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = dv
	if dw == 0 {
		goto a6
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lr {
		goto a6
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ls
	if ls != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
a6:
	if du == 0 {
		goto a7
	}
	lt = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lt {
		goto a7
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lu
	if lu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a7:
	if bt == 0 {
		goto a8
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lv {
		goto a8
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lw
	if lw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a8:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu
	al = dq
	goto j
u:
	aO = do
	dq = dp
	aP = 0
	goto t
cz:
	do = 0
	dp = 1062
	goto u
a9:
	kD = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sQ
	sR = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	kE = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	sS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	sT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kF = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	kG = 25
	kH = 31
	kI = 2
	kJ = 7
	cb = Fn1025(m, b+48, 4, sS+sT+23, kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ|(kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ))
	a = m.M
	if cb == 0 {
		aO = Q
		dq = ca
		aP = F
		goto t
	}
	kK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kK {
		goto cA
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kL
	if kL != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cA:
	kM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kM {
		goto cB
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kN
	if kN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[13])))
	kO = 0
	cd = m.Env.PyObject_VectorcallMethod(m, sV, b+16, int32(-2147483646), kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	if cc == kO {
		goto ba
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kP {
		goto ba
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kQ
	if kQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	kR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kR {
		goto cC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kS
	if kS != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cC:
	if cd != 0 {
		goto fy
	}
	do = 0
	dp = ca
	goto u
fn:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto cD
	}
	sN = m.G17
	sO = *(*int32)(unsafe.Add(a, uint32(sN)))
	sP = m.Env.PyErr_GivenExceptionMatches(m, kB, sO)
	a = m.M
	if sP != 0 {
		goto fz
	}
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kC
	j = s
	k = t
	i = kC
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
i:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kb
	dc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dc == kb {
		goto bb
	}
	kc = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kc {
		goto bb
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kd
	if kd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bb:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e6
	dd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dd == e6 {
		goto bc
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ke {
		goto bc
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = kf
	if kf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bc:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kg
	de = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if de == kg {
		goto bd
	}
	kh = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kh {
		goto bd
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = ki
	if ki != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bd:
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(c8)+88))
	r9 = m.G53
	df = 1060
	if kk == kj {
		al = df
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(kk)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(r9)))
	if aM == aj {
		goto be
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(sa)+84))
	if kl&67108864 == 0 {
		goto fA
	}
	sb = Fn900(m, aM, aj)
	a = m.M
	fa = sb
cE:
	if fa == 0 {
		al = df
		goto j
	}
be:
	kq = m.G1
	Fn886(m, kq+19850, 1060, kq+2447)
	a = m.M
	Fn887(m, c8, b+92, b+88, b+72)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if dg < 1073741824 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
cF:
	kr = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[5])))
	fb = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[9])))
	sk = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, sj, fb, sk)
	a = m.M
	if b9 == 0 {
		goto fC
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ks {
		aN = b9
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = ks + 1
	aN = b9
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ca = 1062
	A = Fn895(m, aN, b+52, -2147483647)
	a = m.M
	if A != 0 {
		goto fD
	}
	aO = 0
	dq = ca
	aP = aN
	goto t
fk:
	db = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if db == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < j9 {
		goto i
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = ka
	if ka != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto i
fl:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jM {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jM + 1
fE:
	jN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jN {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jN + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	e3 = 2
	e4 = b + 48
	jO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jO {
		aL = bp
		ai = bo
		c9 = e3
		da = e4
		goto aP
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jP
	if jP != 0 {
		aL = bp
		ai = bo
		c9 = e3
		da = e4
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = bp
	ai = bo
	c9 = e3
	da = e4
	goto aP
fA:
	sc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+84))
	if -1 < sd {
		goto v
	}
	if -1 < kl {
		goto v
	}
	se = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if se&1073741824 == 0 {
		goto v
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if sf&64 == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)+172))
	if e7 == 0 {
		goto fG
	}
	km = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	if km < 1 {
		al = df
		goto j
	}
	e8 = e7 + 16
	kn = km
fH:
	sg = *(*int32)(unsafe.Add(a, uint32(e8)))
	if sg == aj {
		goto be
	}
	ko = kn + -1
	if ko == 0 {
		al = df
		goto j
	}
	e8 = e8 + 4
	kn = ko
	goto fH
v:
	si = m.Env.PyErr_GivenExceptionMatches(m, aM, aj)
	a = m.M
	fa = si
	goto cE
fG:
	e9 = aM
fI:
	if e9 == 0 {
		goto fJ
	}
	kp = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	if kp != aj {
		e9 = kp
		goto fI
	}
	goto be
fJ:
	sh = m.G19
	fa = base.B2i32(aj == sh)
	goto cE
fB:
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if dg == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dg + 2
	goto cF
fC:
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto fK
	}
	sl = m.G17
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.Env.PyErr_GivenExceptionMatches(m, kt, sm)
	a = m.M
	if sn == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fK:
	ku = Fn899(m, fb)
	a = m.M
	if ku == 0 {
		goto cz
	}
	aN = ku
	goto cG
fD:
	kv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kv {
		goto cH
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kw
	if kw != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cH:
	fc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G25
	if fc != so {
		goto fL
	}
	kx = *(*int32)(unsafe.Add(a, uint32(A)))
	if kx <= 1073741823 {
		goto fM
	}
	F = A
bf:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sB = m.G25
	if fe != sB {
		goto fN
	}
	kA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kA {
		Q = d
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kA + 1
	Q = d
	goto a9
cI:
	if 1073741823 < fd {
		F = di
		goto bf
	}
	kz = fd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kz
	if kz != 0 {
		F = di
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	F = di
	goto bf
fL:
	sp = m.G24
	if fc != sp {
		goto fO
	}
	sq = m.G24
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+44))
	ss = m.T0[sr].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dh = ss
cJ:
	if dh == 0 {
		do = A
		dp = ca
		goto u
	}
	sA = *(*int32)(unsafe.Add(a, uint32(A)))
	di = dh
	fd = sA
	goto cI
fM:
	ky = kx + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ky
	di = A
	fd = ky
	goto cI
fO:
	st = m.G23
	if fc == st {
		su = m.G23
		sv = *(*int32)(unsafe.Add(a, uint32(su)+44))
		sw = m.T0[sv].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dh = sw
		goto cJ
	}
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[12])))
	sz = m.Env.PyObject_Format(m, A, sy)
	a = m.M
	dh = sz
	goto cJ
fN:
	sC = m.G24
	if fe != sC {
		goto fP
	}
	sD = m.G24
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+44))
	sF = m.T0[sE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dj = sF
cK:
	if dj != 0 {
		Q = dj
		goto a9
	}
	aO = 0
	dq = ca
	aP = F
	goto t
fP:
	sG = m.G23
	if fe == sG {
		sH = m.G23
		sI = *(*int32)(unsafe.Add(a, uint32(sH)+44))
		sJ = m.T0[sI].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dj = sJ
		goto cK
	}
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[12])))
	sM = m.Env.PyObject_Format(m, d, sL)
	a = m.M
	dj = sM
	goto cK
cD:
	ff = Fn899(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ff
	if ff != 0 {
		ch = ff
		goto fp
	}
	j = s
	k = t
	i = 0
	l = 1064
	n = c
	o = d
	p = h
	q = e
	goto a
fz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cD
fy:
	kT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kT {
		goto cL
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kU
	if kU != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cL:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
	kW = m.Env.PyThreadState_Get(m)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dl == kV {
		goto cM
	}
	sW = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if sW == bq {
		goto cM
	}
	sX = m.Env.PyException_SetTraceback(m, dl, bq)
	a = m.M
cM:
	dm = *(*int32)(unsafe.Add(a, uint32(kW)+88))
	*(*int32)(unsafe.Add(a, uint32(kW)+88)) = dl
	if dm == 0 {
		goto bg
	}
	kX = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kX {
		goto bg
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kY
	if kY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bg:
	if dk == 0 {
		goto bh
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < kZ {
		goto bh
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k0
	if k0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bh:
	if bq == 0 {
		goto bi
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k1 {
		goto bi
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k2
	if k2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bi:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dn
	do = dn
	dp = 1063
	goto u
fw:
	fh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lf {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = lf + 1
fQ:
	cf = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if cf != 0 {
		goto fR
	}
	fi = 0
cN:
	br = fi
	bs = fh
	fj = R
	goto fx
fR:
	lg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lg {
		fi = cf
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lg + 1
	fi = cf
	goto cN
fq:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lE {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lE + 1
fS:
	lF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lF {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lF + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	fk = 2
	fl = b + 48
	lG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lG {
		aR = bw
		am = bv
		dy = fk
		dz = fl
		goto aU
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lH
	if lH != 0 {
		aR = bw
		am = bv
		dy = fk
		dz = fl
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aR = bw
	am = bv
	dy = fk
	dz = fl
	goto aU
fr:
	lP = *(*int32)(unsafe.Add(a, uint32(ci)))
	if !(lP <= 1073741823) {
		aZ = s
		cw = b + 72
		a0 = t
		goto h
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lQ
	lR = b + 72
	if lQ != 0 {
		aZ = s
		cw = lR
		a0 = t
		goto h
	}
	nZ = s
	n0 = lR
	n1 = t
	n2 = ci
	goto cq
eK:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lS {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = lS + 1
fU:
	lT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lT {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lT + 1
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	fm = 2
	fn = b + 48
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lU {
		aS = by
		an = bx
		dA = fm
		dB = fn
		goto as
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lV
	if lV != 0 {
		aS = by
		an = bx
		dA = fm
		dB = fn
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aS = by
	an = bx
	dA = fm
	dB = fn
	goto as
eN:
	fo = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fo
	if fo == 0 {
		goto ci
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(s8)+112))
	if mc == 0 {
		goto ci
	}
	fp = -1
	dD = mc
	goto cb
e2:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dK == 0 {
		goto bj
	}
	ne = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ne {
		goto bj
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nf
	if nf != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cs
	ng = *(*int32)(unsafe.Add(a, uint32(dH)+88))
	tC = m.G53
	dL = 1053
	if ng == cs {
		cz = dL
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ng)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(tC)))
	if aX == ar {
		goto bk
	}
	tD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(tD)+84))
	if nh&67108864 == 0 {
		goto fW
	}
	tE = Fn900(m, aX, ar)
	a = m.M
	fH = tE
cO:
	if fH == 0 {
		cz = dL
		goto g
	}
bk:
	nm = m.G1
	Fn886(m, nm+19850, 1053, nm+2447)
	a = m.M
	Fn887(m, dH, b+88, b+84, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dM {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dM + 1
	if dM == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dM + 2
cP:
	nn = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[5])))
	fI = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[9])))
	tN = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, tM, fI, tN)
	a = m.M
	if ct == 0 {
		goto fX
	}
	no = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < no {
		aY = ct
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = no + 1
	aY = ct
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nr
	dN = 1055
	B = Fn895(m, aY, b+52, -2147483647)
	a = m.M
	if B == nr {
		ok = aY
		goto cp
	}
	ns = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ns {
		goto cR
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nt
	if nt != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cR:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	tR = m.G25
	if fJ != tR {
		goto fY
	}
	nu = *(*int32)(unsafe.Add(a, uint32(B)))
	if nu <= 1073741823 {
		goto fZ
	}
	G = B
bl:
	fL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t4 = m.G25
	if fL != t4 {
		goto f0
	}
	nx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nx {
		Y = g
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = nx + 1
	Y = g
cS:
	ny = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	uh = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	nz = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	ui = *(*int32)(unsafe.Add(a, uint32(G)+8))
	uj = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	nA = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	nB = 25
	nC = 31
	nD = 2
	nE = 7
	cu = Fn1025(m, b+48, 4, ui+uj+23, nA<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nA)>>(uint(nD)%32))&nE|(nz<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nz)>>(uint(nD)%32))&nE))
	a = m.M
	if cu != 0 {
		goto f1
	}
	a1 = Y
	dV = dN
	a2 = G
	a3 = x
	goto s
r:
	mi = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mi {
		goto cT
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mj
	if mj != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mk {
		goto cU
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ml
	if ml != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mm {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mm + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	mn = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[5])))
	fu = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[15])))
	tg = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, tf, fu, tg)
	a = m.M
	if cl == 0 {
		goto f3
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mo {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mo + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = cl
f5:
	tk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tl = m.G22
	if tk == tl {
		goto f6
	}
	aT = c
	ap = 0
	dF = -2147483647
	dG = b3
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	cn = Fn895(m, aT, dG, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	if ap == 0 {
		goto bn
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mv {
		goto bn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mw
	if mw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mx {
		goto cV
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = my
	if my != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mz {
		goto cW
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mA
	if mA != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cW:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mB
	if cn != 0 {
		goto f7
	}
	j = v
	k = w
	i = mB
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
eO:
	ft = m.T0[dD].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ft
	if ft != 0 {
		aU = ft
		co = I
		goto eQ
	}
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto r
	}
	tc = m.G27
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn924(m, mh, td)
	a = m.M
	if te != 0 {
		goto f8
	}
	j = v
	k = w
	i = g
	l = 1051
	n = c
	o = d
	p = h
	q = e
	goto a
cc:
	*(*int32)(unsafe.Add(a, uint32(fs))) = mg + 1
	dE = fs
	goto cd
eP:
	if md <= I {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao+I<<2+16)))
	mf = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mf {
		dE = fr
		goto cd
	}
	mg = mf
	fs = fr
	goto cc
f8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
f3:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto cX
	}
	th = m.G17
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_GivenExceptionMatches(m, mp, ti)
	a = m.M
	if tj != 0 {
		goto f9
	}
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mq
	j = v
	k = w
	i = mq
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
cX:
	fv = Fn899(m, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fv
	if fv != 0 {
		cm = fv
		goto f5
	}
	j = v
	k = w
	i = dC
	l = 1057
	n = c
	o = d
	p = h
	q = e
	goto a
f9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cX
f6:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mr {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = mr + 1
ga:
	ms = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ms {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ms + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	fw = 2
	fx = b + 48
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mt {
		aT = bA
		ap = bz
		dF = fw
		dG = fx
		goto bm
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mu
	if mu != 0 {
		aT = bA
		ap = bz
		dF = fw
		dG = fx
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aT = bA
	ap = bz
	dF = fw
	dG = fx
	goto bm
f7:
	mC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(mC <= 1073741823) {
		aZ = v
		cw = b + 92
		a0 = w
		goto h
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mD
	mE = b + 92
	if mD == 0 {
		nZ = v
		n0 = mE
		n1 = w
		n2 = cn
		goto cq
	}
	aZ = v
	cw = mE
	a0 = w
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	if bB != 0 {
		goto eV
	}
	o0 = g
	o1 = 1051
	goto cj
gc:
	mO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if mM != 0 {
		goto gd
	}
	mP = mO
ge:
	tw = m.Env.PyLong_FromLong(m, mP+1)
	a = m.M
	bB = tw
	goto k
eS:
	tt = m.G23
	if mK != tt {
		goto gf
	}
	uV = *(*float64)(unsafe.Add(a, uint32(g)+8))
	tu = m.Env.PyFloat_FromDouble(m, base.F64_add(uV, float64(1)))
	a = m.M
	bB = tu
	goto k
eT:
	mM = fy & 2
	mN = int32(uint32(fy) >> 3)
	if mN == 1 {
		goto gc
	}
	if mN != 2 {
		goto gg
	}
	uR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	uS = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	pG = uR<<30 | uS
	if mM != 0 {
		goto gh
	}
	pH = pG
gi:
	to = m.Env.PyLong_FromLongLong(m, pH+1)
	a = m.M
	bB = to
	goto k
gg:
	tp = m.G24
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+48))
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.T0[tr].(func(*base.Module, int32, int32) int32)(m, g, cp)
	a = m.M
	bB = ts
	goto k
gh:
	pH = 0 - pG
	goto gi
gf:
	tv = m.Env.PyNumber_Add(m, g, cp)
	a = m.M
	bB = tv
	goto k
gd:
	mP = 0 - mO
	goto ge
eY:
	mT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mT {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = mT + 1
gj:
	fB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mU {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mU + 1
gk:
	tz = m.Env.PyException_GetTraceback(m, aV)
	a = m.M
	bC = aV
	W = fB
	X = tz
	goto eZ
e1:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	mW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mW {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = mW + 1
gl:
	mX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mX {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = mX + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	fC = 2
	fD = b + 48
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		aW = bE
		aq = bD
		dI = fC
		dJ = fD
		goto aw
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mZ
	if mZ != 0 {
		aW = bE
		aq = bD
		dI = fC
		dJ = fD
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aW = bE
	aq = bD
	dI = fC
	dJ = fD
	goto aw
fW:
	tF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+84))
	if -1 < tG {
		goto w
	}
	if -1 < nh {
		goto w
	}
	tH = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if tH&1073741824 == 0 {
		goto w
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if tI&64 == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if fE == 0 {
		goto gn
	}
	ni = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	if ni < 1 {
		cz = dL
		goto g
	}
	fF = fE + 16
	nj = ni
gp:
	tJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if tJ == ar {
		goto bk
	}
	nk = nj + -1
	if nk == 0 {
		cz = dL
		goto g
	}
	fF = fF + 4
	nj = nk
	goto gp
w:
	tL = m.Env.PyErr_GivenExceptionMatches(m, aX, ar)
	a = m.M
	fH = tL
	goto cO
gn:
	fG = aX
gq:
	if fG == 0 {
		goto gr
	}
	nl = *(*int32)(unsafe.Add(a, uint32(fG)+128))
	if nl != ar {
		fG = nl
		goto gq
	}
	goto bk
gr:
	tK = m.G19
	fH = base.B2i32(ar == tK)
	goto cO
fX:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np == 0 {
		goto gs
	}
	tO = m.G17
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, np, tP)
	a = m.M
	if tQ == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gs:
	nq = Fn899(m, fI)
	a = m.M
	if nq == 0 {
		goto cn
	}
	aY = nq
	goto cQ
cY:
	if 1073741823 < fK {
		G = dP
		goto bl
	}
	nw = fK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nw
	if nw != 0 {
		G = dP
		goto bl
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	G = dP
	goto bl
fY:
	tS = m.G24
	if fJ != tS {
		goto gt
	}
	tT = m.G24
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+44))
	tV = m.T0[tU].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dO = tV
cZ:
	if dO != 0 {
		goto gu
	}
	a1 = B
	dV = dN
	a2 = 0
	a3 = x
	goto s
fZ:
	nv = nu + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = nv
	dP = B
	fK = nv
	goto cY
gt:
	tW = m.G23
	if fJ == tW {
		tX = m.G23
		tY = *(*int32)(unsafe.Add(a, uint32(tX)+44))
		tZ = m.T0[tY].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dO = tZ
		goto cZ
	}
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[12])))
	t2 = m.Env.PyObject_Format(m, B, t1)
	a = m.M
	dO = t2
	goto cZ
gu:
	t3 = *(*int32)(unsafe.Add(a, uint32(B)))
	dP = dO
	fK = t3
	goto cY
f0:
	t5 = m.G24
	if fL != t5 {
		goto gv
	}
	t6 = m.G24
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+44))
	t8 = m.T0[t7].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dQ = t8
c0:
	if dQ == 0 {
		ok = G
		goto cp
	}
	Y = dQ
	goto cS
gv:
	t9 = m.G23
	if fL == t9 {
		ua = m.G23
		ub = *(*int32)(unsafe.Add(a, uint32(ua)+44))
		uc = m.T0[ub].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		dQ = uc
		goto c0
	}
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[12])))
	uf = m.Env.PyObject_Format(m, g, ue)
	a = m.M
	dQ = uf
	goto c0
f1:
	nF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nF {
		goto c1
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nG
	if nG != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
c1:
	nH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nH {
		goto c2
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nI
	if nI != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	cv = m.Env.PyObject_VectorcallMethod(m, ul, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	nJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nJ {
		goto c3
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nK
	if nK != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
c3:
	nL = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nL {
		goto c4
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nM
	if nM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
c4:
	if cv != 0 {
		goto gw
	}
	nX = dN
	nY = 0
gx:
	ol = 0
	om = nX
	on = nY
	goto cm
gw:
	nN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nN {
		goto c5
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nO
	if nO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
c5:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nP
	nQ = m.Env.PyThreadState_Get(m)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dS == nP {
		goto c6
	}
	um = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	if um == bF {
		goto c6
	}
	un = m.Env.PyException_SetTraceback(m, dS, bF)
	a = m.M
c6:
	dT = *(*int32)(unsafe.Add(a, uint32(nQ)+88))
	*(*int32)(unsafe.Add(a, uint32(nQ)+88)) = dS
	if dT == 0 {
		goto bo
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < nR {
		goto bo
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = nS
	if nS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bo:
	if dR == 0 {
		goto bp
	}
	nT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nT {
		goto bp
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nU
	if nU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bp:
	if bF == 0 {
		goto bq
	}
	nV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nV {
		goto bq
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nW
	if nW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bq:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dU
	nX = 1056
	nY = dU
	goto gx
fb:
	uJ = m.G5
	uK = m.Env.PyNumber_InPlaceAdd(m, uJ, e)
	a = m.M
	C = uK
	goto b
aO:
	uw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(uw)+48))
	if oc == 0 {
		goto x
	}
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	if od == 0 {
		goto x
	}
	ux = m.G34
	oe = m.T0[od].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if ux != oe {
		C = oe
		goto b
	}
	uy = m.G34
	of = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < of {
		goto x
	}
	uz = m.G34
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(uz))) = og
	if og != 0 {
		goto x
	}
	uA = m.G34
	m.Env.X_Py_Dealloc(m, uA)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 15659
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+12))
	uD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = uC
	uF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	uG = m.G13
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+104640, b)
	a = m.M
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oh
	j = aZ
	k = a0
	i = oh
	l = 1065
	n = c
	o = d
	p = h
	q = e
	goto a
c7:
	uu = m.G24
	oa = *(*int32)(unsafe.Add(a, uint32(uu)+48))
	if oa == 0 {
		goto aO
	}
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	if ob == 0 {
		goto aO
	}
	uv = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	C = uv
	goto b
fc:
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ut&1 == 0 {
		goto c7
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n9 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n9 + 1
	C = d
	goto b
fd:
	n6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(n6) {
		goto c7
	}
	ur = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n7 = ur * (1 - n6&3)
	if n7 != 0 {
		goto gy
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n8 {
		C = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n8 + 1
	C = d
	goto b
gy:
	us = m.Env.PyLong_FromSsize_t(m, n7+n4)
	a = m.M
	C = us
	goto b
fe:
	oi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oi {
		goto c8
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oj
	if oj != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	s = aZ
	t = a0
	aI = h
	ag = e
	d = C
	aJ = js
	goto ez
e6:
	fM = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < oB {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = oB + 1
gz:
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if cy != 0 {
		goto gA
	}
	fN = 0
c9:
	bG = fN
	fO = Z
	bH = fM
	goto e7
gA:
	oC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oC {
		fN = cy
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = oC + 1
	fN = cy
	goto c9
}
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gc, b, co, gd, aO, cp, bB, cq, bC, cr, ge, gf, bD, cs, bE, ct int32
	var aP, gg, gh, gi, gj, gk, cu, bF, bG, cv, gl, cw, cx, bH, af, ag int32
	var gm, gn, gp, gq, cy, av, c, aQ, S, aw, ax, o, cz, gr, gs, cA int32
	var cB, aR, cC, cD, ay, gt, cE, az, f, bI, cF, aA, g, h, i, e int32
	var d, u, gu, gv, cG, gw, bJ, cH, bK, cI, bL, cJ, aS, bM, cK, gx int32
	var gy, gz, cL, cM, v, cN, cO, cP, gA, gB, gC, cQ, gD, gE, gF, gG int32
	var cR, gH, gI, gJ, cS, k, T, cT, gK, gL, cU, cV, bN, cW, gM, bO int32
	var bP, cX, gN, cY, bQ, cZ, c0, aB, gO, gP, gQ, gR, bR, c1, c2, c3 int32
	var gS, gT, gU, aT, aU, aV, aW, c4, bS, c5, bT, c6, bU, c7, c8, aX int32
	var q, c9, da, db, gV, gW, aY, U, dc, gX, dd, gY, gZ, g0, de, df int32
	var w, dg, dh, p, di, dj, dk, r, dl, dm, dn, g1, do, g2, dp, g3 int32
	var g4, x, dq, g5, g6, g7, g8, dr, ds, dt, du, dv, dw, g9, ha, bV int32
	var dx, dy, dz, dA, dB, l, O, hb, bW, V, hc, dC, bX, dD, bY, dE int32
	var hd, W, s, t, dF, he, hf, H, dG, dH, dI, dJ, hg, hh, I, dK int32
	var bZ, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, b0 int32
	var hi, hj, dZ, aZ, d0, d1, P, b1, d2, ah, d3, ai, d4, K, j, d5 int32
	var hk, b2, hl, aC, d6, d7, hm, hn, ho, d8, b3, hp, hq, J, d9, ea int32
	var b4, hr, hs, ht, hu, eb, ec, ed, ee, ef, b5, hv, hw, aD, eg, eh int32
	var ei, ej, ek, b6, hx, hy, hz, hA, a0, L, hB, hC, N, el, em, en int32
	var eo, ep, a1, hD, hE, hF, hG, hH, eq, er, a2, a3, a4, a5, a6, es int32
	var et, a7, eu, hI, hJ, n, hK, hL, hM, hN, ev, hO, ew, b7, ex, b8 int32
	var b9, ey, ez, ca, eA, hP, aE, eB, cb, cc, eC, hQ, eD, cd, aj, hR int32
	var hS, hT, a8, ce, eE, cf, eF, hU, eG, cg, eH, hV, eI, aF, ch, hW int32
	var a9, eJ, eK, hX, hY, ba, eL, eM, eN, eO, eP, eQ, ci, eR, cj, eS int32
	var eT, ck, eU, eV, eW, bb, eX, eY, eZ, bc, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, aG, fp, bd, fq, fr, fs, ft, aH, fu, fv, ak, al, am int32
	var an, aI, aJ, aK, cl, cm, fw, fx, fy, hZ, h0, h1, h2, h3, be, bf int32
	var bg, bh, bi, bj, bk, fz, y, z, A, B, C, D, E, F, G, fA int32
	var fB, ao, ap, Q, R, aL, aq, ar, as, at, au, bl, fC, fD, fE, fF int32
	var bm, fG, fH, bn, fI, fJ, fK, fL, fM, cn, bo, bp, bq, br, bs, bt int32
	var bu, bv, fN, fO, X, Y, Z, aa, ab, ac, ad, ae, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, bw, f3, f4, bx, f5, f6 int32
	var aM, by, h4, h5, h6, bz, f7, f8, bA, f9, ga, gb, aN int32
	var h7 int64
	_, _, _, _, _, _ = gi, gR, gU, hY, h3, h6
	gc = m.G0
	b = gc - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	co = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gd
	h7 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h7
	if l3 == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto j
	}
	if aO == 0 {
		goto af
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto ag
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 62674
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP + 21106
	gg = m.G13
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aP+104387, b+48)
	a = m.M
k:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA == 0 {
		goto r
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto r
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	gb = m.G1
	Fn5516(m, gb+62634, 1663, gb+2659)
	a = m.M
	aN = 0
l:
	m.G0 = b + 144
	return aN
j:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bz == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto k
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	by = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = by + 62674
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by + 21106
	h4 = m.G13
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, by+104387, b+80)
	a = m.M
	goto j
aR:
	aM = af + 2
	goto d
aS:
	aM = af + 3
	goto d
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	S = m.Env.PyDict_New(m)
	a = m.M
	if S != 0 {
		goto aT
	}
	aw = 0
	e9 = aw
	fa = aw
	fb = 1666
	fc = aQ
	fd = aw
	fe = aw
	ff = aw
aU:
	fg = e9
	fh = fa
	fi = fb
	fj = fc
	fk = fd
	fl = fe
	fm = ff
	fn = 0
aV:
	fo = 0
	ao = fg
	ap = fh
	Q = fo
	R = fo
	aL = fi
	aq = fj
	ar = fk
	as = fl
	at = fm
	au = fn
n:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == 0 {
		goto s
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fC {
		goto s
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fD
	if fD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
s:
	if Q == 0 {
		goto t
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fE {
		goto t
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fF
	if fF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
t:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bm == 0 {
		goto u
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fG {
		goto u
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fH
	if fH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bn == 0 {
		goto v
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fI {
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fJ
	if fJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	fM = m.G1
	Fn5516(m, fM+62634, aL, fM+2659)
	a = m.M
	cn = 0
	if S == cn {
		X = ao
		Y = ap
		Z = cn
		aa = aq
		ab = ar
		ac = as
		ad = at
		ae = au
		goto x
	}
	bo = ao
	bp = ap
	bq = cn
	br = aq
	bs = ar
	bt = as
	bu = at
	bv = au
aW:
	fN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fN {
		X = bo
		Y = bp
		Z = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto x
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fO
	if fO != 0 {
		X = bo
		Y = bp
		Z = bq
		aa = br
		ab = bs
		ac = bt
		ad = bu
		ae = bv
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	X = bo
	Y = bp
	Z = bq
	aa = br
	ab = bs
	ac = bt
	ad = bu
	ae = bv
x:
	if aa == 0 {
		goto y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fP {
		goto y
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fQ
	if fQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ab == 0 {
		goto z
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fR {
		goto z
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fS
	if fS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	if X == 0 {
		goto A
	}
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		goto A
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
A:
	if Y == 0 {
		goto B
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto B
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	if ac == 0 {
		goto C
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		goto C
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
C:
	if ad == 0 {
		goto D
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fZ {
		goto D
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f0
	if f0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
D:
	if ae == 0 {
		goto E
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto E
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bw == 0 {
		goto F
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f3 {
		goto F
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4
	if f4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == 0 {
		aN = Z
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f5 {
		aN = Z
		goto l
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f6
	if f6 != 0 {
		aN = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aN = Z
	goto l
ah:
	cu = (2 - l2) & 3
	if cu == 0 {
		bH = l2
		goto aX
	}
	bF = l2
	bG = b + 112 + l2<<2
	cv = cu
aY:
	gl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gl == 0 {
		aM = bF
		goto d
	}
	cw = bF + 1
	cx = cv + -1
	if cx != 0 {
		bF = cw
		bG = bG + 4
		cv = cx
		goto aY
	}
	bH = cw
aX:
	if uint32(l2+1) < 3 {
		goto m
	}
	af = bH
	ag = b + 112 + bH<<2
aZ:
	gm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gm == 0 {
		aM = af
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if gn != 0 {
		goto a0
	}
	aM = af + 1
	goto d
aO:
	gj = m.G1
	gk = Fn5653(m, l3, cp, b+120, b+112, l2, aO, gj+62674)
	a = m.M
	if gk < 0 {
		goto j
	}
	goto ah
af:
	if l2 != 2 {
		goto aQ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cs {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cs + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ct {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ct + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	goto m
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cr + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	ge = m.G1
	gf = Fn5653(m, l3, cp, b+120, b+112, l2, aO, ge+62674)
	a = m.M
	if gf < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ah
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	goto ag
a0:
	gp = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if gp == 0 {
		goto aR
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if gq == 0 {
		goto aS
	}
	cy = af + 4
	if cy != 2 {
		af = cy
		ag = ag + 16
		goto aZ
	}
	goto m
a:
	fA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fA {
		ao = y
		ap = z
		Q = A
		R = B
		aL = C
		aq = o
		ar = E
		as = F
		at = G
		au = ax
		goto n
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		ao = y
		ap = z
		Q = A
		R = B
		aL = C
		aq = o
		ar = E
		as = F
		at = G
		au = ax
		goto n
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ao = y
	ap = z
	Q = A
	R = B
	aL = C
	aq = o
	ar = E
	as = F
	at = G
	au = ax
	goto n
o:
	fz = 0
	y = be
	z = bf
	A = fz
	B = fz
	C = bg
	D = bh
	E = bi
	F = bj
	G = bk
	goto a
G:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto ai
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	fy = 0
	hZ = Fn5676(m)
	a = m.M
	if hZ != 0 {
		y = g
		z = h
		A = U
		B = fy
		C = aX
		D = f
		E = i
		F = e
		G = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cl
	h0 = m.G1
	h1 = m.G26
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, h0+41674, b+32)
	a = m.M
	y = g
	z = h
	A = U
	B = fy
	C = aX
	D = f
	E = i
	F = e
	G = d
	goto a
e:
	y = p
	z = r
	A = aI
	B = 0
	C = aJ
	D = f
	E = l
	F = I
	G = aK
	goto a
b:
	y = p
	z = r
	A = ak
	B = 0
	C = al
	D = f
	E = l
	F = am
	G = an
	goto a
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = W
	if bd == 0 {
		goto H
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fq {
		goto H
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fr
	if fr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
H:
	if s == 0 {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fs {
		goto I
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ft
	if ft != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	aH = 0
	if t == aH {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fu {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fv
	if fv != 0 {
		ak = aH
		al = aG
		am = e
		an = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ak = aH
	al = aG
	am = e
	an = d
	goto b
aT:
	ax = 0
	o = m.Env.PyList_New(m, ax)
	a = m.M
	if o != 0 {
		goto a5
	}
	cC = 1667
	cD = 0
a6:
	ay = 0
	fg = ay
	fh = ay
	fi = cC
	fj = cD
	fk = ay
	fl = ay
	fm = ay
	fn = ax
	goto aV
ak:
	aA = 0
	g = aA
	h = aA
	i = aA
	e = aA
	d = aA
	u = cF
c:
	if bI != 0 {
		goto a7
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gv = m.G37
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gu != gv {
		goto a8
	}
	if cG <= u {
		goto p
	}
	gw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(gw+u<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cH < 1073741824 {
		bL = bJ
		cJ = cH
		goto al
	}
	aS = bJ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	k = aS
	T = u + 1
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gK = m.G32
	if cT == gK {
		goto ba
	}
	gL = m.G37
	if cT != gL {
		goto bb
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cU != 3 {
		aB = cU
		goto an
	}
	cV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cW {
		bO = cV
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cW + 1
	gM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = gM
bc:
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cX {
		cY = bO
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cX + 1
	gN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cY = gN
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cZ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cZ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bQ
	bU = bN
ao:
	c7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c7 {
		goto ap
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c8
	if c8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = bU
J:
	if i == 0 {
		goto K
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto K
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g == 0 {
		goto L
	}
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < di {
		goto L
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dj
	if dj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dk
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if h == dk {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dn
	g1 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[18])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dp == dn {
		goto bf
	}
	g3 = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	x = g3
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	dq = 1669
	if x != 0 {
		goto bh
	}
	a2 = 0
	a3 = dq
	a4 = w
	a5 = e
	a6 = d
N:
	y = p
	z = r
	A = 0
	B = a2
	C = a3
	D = f
	E = a4
	F = a5
	G = a6
	goto a
bi:
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gt)+112))
	if cE != 0 {
		f = aR
		bI = cE
		cF = -1
		goto ak
	}
	az = 0
	be = az
	bf = az
	bg = 1668
	bh = aR
	bi = az
	bj = az
	bk = az
	goto o
a5:
	cz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gr = m.G37
	if cz == gr {
		goto bj
	}
	gs = m.G32
	if cz != gs {
		goto bk
	}
bj:
	cA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cA {
		cB = 0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cA + 1
	cB = 0
bl:
	f = av
	bI = cB
	cF = 0
	goto ak
bk:
	aR = m.Env.PyObject_GetIter(m, av)
	a = m.M
	if aR != 0 {
		goto bi
	}
	cC = 1668
	cD = o
	goto a6
bb:
	aX = 1668
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q == 0 {
		be = g
		bf = h
		bg = aX
		bh = f
		bi = i
		bj = e
		bk = d
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		goto aq
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(gW)+112))
	U = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if U != 0 {
		goto bm
	}
	cl = gV + 21106
	cm = db
	goto G
bn:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = c4 + 1
bo:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bS
	c5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c5 + 1
bp:
	bT = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < c6 {
		bU = aW
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = c6 + 1
	bU = aW
	goto ao
q:
	y = g
	z = h
	A = aT
	B = 0
	C = aU
	D = aV
	E = i
	F = e
	G = d
	goto a
p:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bq
	}
	e9 = g
	fa = h
	fb = 1683
	fc = o
	fd = i
	fe = e
	ff = d
	goto aU
a7:
	bM = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	if bM != 0 {
		k = bM
		T = u
		goto a9
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto p
	}
	gx = m.G27
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn5540(m, cK, gy)
	a = m.M
	if gz != 0 {
		goto br
	}
	be = g
	bf = h
	bg = 1668
	bh = f
	bi = i
	bj = e
	bk = d
	goto o
al:
	*(*int32)(unsafe.Add(a, uint32(bL))) = cJ + 1
	aS = bL
	goto am
a8:
	if cG <= u {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f+16+u<<2)))
	cI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cI {
		aS = bK
		goto am
	}
	bL = bK
	cJ = cI
	goto al
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bq:
	cN = 0
	cO = 1683
	cP = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[19])))
	gB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[20])))
	gC = m.Env.PyDict_SetItem(m, v, gA, gB)
	a = m.M
	if gC < cN {
		aT = cN
		aU = cO
		aV = v
		goto q
	}
	cQ = 0
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[21])))
	gF = m.Env.PyDict_SetItem(m, v, gE, S)
	a = m.M
	if gF < cQ {
		aT = cQ
		aU = cO
		aV = v
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gG == 0 {
		goto bs
	}
	cR = 0
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[22])))
	gJ = m.Env.PyDict_SetItem(m, v, gI, o)
	a = m.M
	if !(cR <= gJ) {
		ao = g
		ap = h
		Q = cR
		R = 0
		aL = 1685
		aq = o
		ar = i
		as = e
		at = d
		au = v
		goto n
	}
bs:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cS + 1
bt:
	bo = g
	bp = h
	bq = v
	br = o
	bs = i
	bt = e
	bu = d
	bv = v
	goto aW
an:
	if aB < 4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gO = m.G1
	gP = m.G26
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+104471, b)
	a = m.M
	be = g
	bf = h
	bg = 1668
	bh = f
	bi = i
	bj = e
	bk = d
	goto o
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c0 == 3 {
		goto bn
	}
	aB = c0
	goto an
bu:
	bR = 0
	c1 = 1668
	if aB < bR {
		aT = bR
		aU = c1
		aV = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	c2 = m.G1
	if aB == 1 {
		goto bv
	}
	c3 = 21106
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2 + c3
	gS = m.G26
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, c2+41674, b+16)
	a = m.M
	aT = bR
	aU = c1
	aV = f
	goto q
bv:
	c3 = 104795
	goto bw
bm:
	dc = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	gX = m.G1
	if dc == 0 {
		cl = gX + 104795
		cm = 1
		goto G
	}
	dd = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	gY = m.G1
	if dd == 0 {
		cl = gY + 21106
		cm = 2
		goto G
	}
	gZ = m.T0[aY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	g0 = Fn5680(m, gZ, 3)
	a = m.M
	if g0 < 0 {
		y = g
		z = h
		A = U
		B = q
		C = aX
		D = f
		E = i
		F = e
		G = d
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < de {
		w = U
		goto J
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		w = U
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	w = U
	goto J
bf:
	g4 = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	x = g4
	goto bg
as:
	g = p
	h = r
	i = l
	e = e7
	d = e8
	u = T
	goto c
O:
	if j == n {
		a9 = 1
		goto P
	}
	hK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+84))
	if -1 < hL {
		goto Q
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if hM&64 == 0 {
		goto Q
	}
	hN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hN)+84))
	if -1 < ev {
		goto at
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if hO&64 == 0 {
		goto at
	}
	ew = 1
	if j == n {
		aE = ew
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if b7 == 0 {
		goto bx
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if 1 <= ex {
		goto by
	}
	eB = 0
bz:
	a9 = eB
P:
	eJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eJ {
		goto au
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eK
	if eK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if P == 0 {
		goto av
	}
	hX = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if hX == K {
		goto av
	}
	hY = m.Env.PyException_SetTraceback(m, P, K)
	a = m.M
av:
	ba = *(*int32)(unsafe.Add(a, uint32(O)+88))
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = P
	if ba == 0 {
		goto R
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
R:
	if j == 0 {
		goto S
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if K == 0 {
		goto T
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto T
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ci
	if a9 != 0 {
		goto bA
	}
	aG = 1672
	goto aj
aw:
	aG = 1673
	goto aj
ax:
	if es == 0 {
		g = p
		h = r
		i = l
		e = N
		d = L
		u = T
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if et <= a7 {
		goto ay
	}
	if a7 <= et>>1 {
		goto ay
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eu {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eu + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a7 + 1
	hI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(hI+a7<<2))) = l
	e7 = N
	e8 = L
	goto as
bh:
	g5 = m.G12
	if x == g5 {
		goto az
	}
	g6 = m.G11
	if x == g6 {
		goto az
	}
	g7 = m.G5
	if x != g7 {
		goto bC
	}
az:
	g8 = m.G12
	dt = base.B2i32(x == g8)
bD:
	du = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < du {
		goto aA
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dv
	if dv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	if dt != 0 {
		goto bE
	}
	l = w
bF:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bW = hb
bG:
	V = *(*int32)(unsafe.Add(a, uint32(bW)))
	if V == 0 {
		goto bH
	}
	hc = m.G5
	if V != hc {
		goto bI
	}
bH:
	dC = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if dC != 0 {
		bW = dC
		goto bG
	}
	bX = 0
	W = bX
	s = bX
	t = bX
bJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	H = m.Env.PyObject_VectorcallMethod(m, hf, b+120, int32(-2147483646), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto aB
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	if H == 0 {
		goto bL
	}
	dI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dI {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dI + 1
bM:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dJ
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	I = m.Env.PyObject_VectorcallMethod(m, hh, b+120, int32(-2147483647), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	if dK < 1073741824 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
U:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	if I == dO {
		goto g
	}
	if e == 0 {
		goto V
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto V
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	if dQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dR
	if s == dR {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if W == 0 {
		goto X
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
X:
	if t == 0 {
		goto Y
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	dY = 0
	b0 = 1675
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[25])))
	dZ = m.Env.PySequence_Contains(m, I, hj)
	a = m.M
	if dY <= dZ {
		goto bO
	}
	aI = dY
	aJ = b0
	aK = d
	goto e
bC:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bD
	}
	a2 = dr
	a3 = dq
	a4 = w
	a5 = e
	a6 = d
	goto N
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	bV = m.Env.PyObject_VectorcallMethod(m, ha, b+120, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto aC
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	if bV == 0 {
		a2 = dz
		a3 = 1670
		a4 = w
		a5 = e
		a6 = d
		goto N
	}
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto aD
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	l = bV
	goto bF
bI:
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dD + 1
bQ:
	bY = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dE {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dE + 1
bR:
	hd = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	s = bY
	t = hd
	goto bJ
bO:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ != 0 {
		a0 = b3
		L = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < b3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	J = m.Env.PyObject_VectorcallMethod(m, hq, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto aE
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b4
	if J == b4 {
		aI = b4
		aJ = b0
		aK = d
		goto e
	}
	hr = m.G12
	if J == hr {
		goto aF
	}
	hs = m.G11
	if J == hs {
		goto aF
	}
	ht = m.G5
	if J != ht {
		goto bT
	}
aF:
	hu = m.G12
	ed = base.B2i32(J == hu)
bU:
	ee = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ed == 0 {
		a0 = b5
		L = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < b5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b5 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	aD = m.Env.PyObject_VectorcallMethod(m, hw, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eg {
		goto aH
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eh
	if eh != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	if aD != 0 {
		goto bW
	}
	aI = ei
	aJ = 1676
	aK = d
	goto e
g:
	P = *(*int32)(unsafe.Add(a, uint32(O)+88))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	if P != 0 {
		goto bX
	}
	d2 = 0
	K = d2
	j = d2
aa:
	d5 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[29])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[30])))
	hl = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hk, b2, hl)
	a = m.M
	if aC == 0 {
		goto bY
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d6 {
		n = aC
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d6 + 1
	n = aC
	goto O
bL:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aZ == 0 {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d0 {
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d1
	if d1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto g
bN:
	bZ = dK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dM = bZ
b0:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dN
	if dN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto U
bZ:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL
	goto b0
bX:
	ah = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3 + 1
b1:
	ai = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	if ai == 0 {
		K = 0
		j = ah
		goto aa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d4 {
		K = ai
		j = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d4 + 1
	K = ai
	j = ah
	goto aa
bY:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto b2
	}
	hm = m.G17
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, d7, hn)
	a = m.M
	if ho == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	d8 = Fn5519(m, b2)
	a = m.M
	if d8 != 0 {
		n = d8
		goto O
	}
	goto aw
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	if 1073741823 < a0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	N = m.Env.PyObject_VectorcallMethod(m, hC, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aI
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = en
	if N != 0 {
		goto b4
	}
	aI = en
	aJ = 1678
	aK = L
	goto e
bT:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if ec < eb {
		aI = eb
		aJ = b0
		aK = d
		goto e
	}
	ed = ec
	goto bU
bW:
	if d == 0 {
		goto ab
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto ab
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b6
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[25])))
	hz = m.Env.PyObject_SetItem(m, I, hy, aD)
	a = m.M
	if !(b6 <= hz) {
		y = p
		z = r
		A = b6
		B = 0
		C = 1677
		D = f
		E = l
		F = I
		G = aD
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = hA
	L = aD
	goto Z
b4:
	eo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eo {
		goto aJ
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ep
	if ep != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	hD = m.Env.PyDict_SetItem(m, S, l, N)
	a = m.M
	if !(a1 <= hD) {
		ak = a1
		al = 1679
		am = N
		an = L
		goto b
	}
	hE = m.G12
	if p == hE {
		goto aK
	}
	hF = m.G11
	if p == hF {
		goto aK
	}
	hG = m.G5
	if p != hG {
		goto b5
	}
aK:
	hH = m.G12
	es = base.B2i32(p == hH)
	goto ax
b5:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eq <= er {
		es = er
		goto ax
	}
	a2 = eq
	a3 = 1680
	a4 = l
	a5 = N
	a6 = L
	goto N
ay:
	hJ = m.Env.PyList_Append(m, o, l)
	a = m.M
	if hJ != -1 {
		g = p
		h = r
		i = l
		e = N
		d = L
		u = T
		goto c
	}
	ak = a1
	al = 1681
	am = N
	an = L
	goto b
Q:
	hW = m.Env.PyErr_GivenExceptionMatches(m, j, n)
	a = m.M
	a9 = hW
	goto P
at:
	if ev&67108864 == 0 {
		goto Q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= cb {
		goto b6
	}
	ch = 0
aL:
	a9 = ch
	goto P
f:
	eB = aE
	goto bz
bx:
	ca = j
b7:
	if ca == 0 {
		goto b8
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ca)+128))
	if eA != n {
		ca = eA
		goto b7
	}
	aE = ew
	goto f
by:
	b8 = b7 + 16
	b9 = ex + -1
b9:
	ey = *(*int32)(unsafe.Add(a, uint32(b8)))
	ez = base.B2i32(ey == n)
	if ey == n {
		aE = ez
		goto f
	}
	if b9 != 0 {
		b8 = b8 + 4
		b9 = b9 + -1
		goto b9
	}
	aE = ez
	goto f
b8:
	hP = m.G19
	aE = base.B2i32(n == hP)
	goto f
b6:
	cc = n + 16
	eC = cb
ca:
	hQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if j == hQ {
		goto cb
	}
	eD = eC + -1
	if eD != 0 {
		cc = cc + 4
		eC = eD
		goto ca
	}
	cd = 0
cc:
	aj = *(*int32)(unsafe.Add(a, uint32(n+16+cd<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+84))
	if -1 < hS {
		goto h
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if hT&64 == 0 {
		goto h
	}
	a8 = 1
	if j == aj {
		aF = a8
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ce == 0 {
		goto cd
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if eE < 1 {
		goto h
	}
	cf = ce + 16
	eF = eE
ce:
	hU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if hU == aj {
		aF = a8
		goto i
	}
	eG = eF + -1
	if eG == 0 {
		goto h
	}
	cf = cf + 4
	eF = eG
	goto ce
cb:
	ch = 1
	goto aL
i:
	ch = aF
	goto aL
cf:
	aF = 0
	goto i
h:
	eI = cd + 1
	if eI != cb {
		cd = eI
		goto cc
	}
	goto cf
cd:
	cg = j
cg:
	if cg == 0 {
		goto ch
	}
	eH = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	if eH != aj {
		cg = eH
		goto cg
	}
	aF = a8
	goto i
ch:
	hV = m.G19
	if aj == hV {
		aF = a8
		goto i
	}
	goto h
bA:
	eR = m.G1
	Fn5516(m, eR+62634, 1672, eR+2659)
	a = m.M
	Fn5668(m, O, b+132, b+136, b+140)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		goto aM
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = eT
	if eT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eU {
		goto aN
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eV
	if eV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aN:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eW
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bb == eW {
		goto ac
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eX {
		goto ac
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eY
	if eY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = W
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	if bc == e0 {
		goto ad
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto ad
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ad:
	if s == 0 {
		goto ae
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	if t == 0 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e5 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e6
	if e6 != 0 {
		g = p
		h = r
		i = l
		u = T
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e7 = e
	e8 = d
	goto as
}
func Fn7229(m *base.Module, l0 int32) int32 {
	a := m.M
	var nV, c, nW, d6, nX, nY, nZ, d7, d8, cr, c0, d9, ea, eb, ec, ed int32
	var ee, c1, n0, n1, n2, n3, c2, ef, c3, eg, n4, eh, c4, n5, ei, n6 int32
	var ej, ek, el, em, en, eo, ep, c5, H, b3, eq, er, c6, n7, n8, be int32
	var cs, aA, n9, oa, es, et, ob, eu, ev, c7, b4, oc, od, c8, ct, c9 int32
	var da, cu, cv, db, cw, dc, dd, oe, of, ew, ex, cx, og, cy, ey, ez int32
	var oh, eA, eB, oi, aB, eC, oj, eD, ok, eE, ol, eF, om, eG, on, eH int32
	var oo, eI, eJ, eK, de, eL, op, oq, or, eM, b5, os, eN, df, ot, eO int32
	var ou, eP, ov, ow, eQ, b6, eR, eS, eT, eU, ox, oy, eV, oz, oA, oB int32
	var oC, dg, oD, oE, oF, oG, dh, oH, oI, eW, oJ, oK, K, cz, oL, oM int32
	var oN, oO, oP, di, bf, dj, eX, oQ, oR, oS, eY, eZ, e0, oT, b7, oU int32
	var aC, e1, oV, e2, bg, e3, oW, oX, oY, e4, e5, e6, e7, ad, oZ, o0 int32
	var o1, o2, o3, o4, o5, o6, bh, aj, o7, o8, o9, pa, pb, pc, pd, dk int32
	var e8, bi, pe, pf, pg, e9, fa, fb, fc, fd, dl, ph, pi, pj, U, fe int32
	var ff, cA, fg, bj, fh, pk, pl, pm, fi, fj, bk, fk, pn, po, pp, fl int32
	var fm, fn, fo, fp, pq, V, fq, fr, cB, fs, bl, ft, pr, ps, pt, fu int32
	var fv, bm, fw, pu, pv, pw, fx, fy, fz, fA, fB, px, fC, py, aD, fD int32
	var pz, fE, bn, fF, pA, pB, pC, fG, fH, fI, fJ, fK, pD, L, pE, aE int32
	var fL, pF, fM, bo, fN, pG, pH, pI, fO, fP, fQ, fR, pJ, pK, W, pL int32
	var pM, pN, pO, fS, fT, fU, fV, fW, fX, pP, pQ, aF, fY, pR, fZ, bp int32
	var f0, pS, pT, pU, f1, f2, f3, f4, f5, pV, pW, aG, f6, pX, f7, bq int32
	var f8, pY, pZ, p0, f9, ga, gb, gc, gd, p1, p2, aH, ge, p3, gf, br int32
	var gg, p4, p5, p6, gh, gi, gj, gk, p7, p8, ak, gl, p9, qa, gm, qb int32
	var qc, qd, aI, gn, gp, gq, dm, gr, qe, qf, qg, gs, gt, qh, qi, bs int32
	var E, gu, gv, gw, cC, z, dn, gx, gy, do, C, gz, gA, gB, qj, y int32
	var qk, ql, gC, gD, bt, dp, qm, qn, ae, N, gE, gF, qo, qp, qq, gG int32
	var gH, qr, qs, qt, gI, b8, qu, qv, qw, qx, aJ, qy, b9, gJ, aK, gK int32
	var gL, gM, gN, qz, qA, qB, gO, qC, qD, gP, gQ, gR, gS, dq, dr, qE int32
	var qF, bu, X, gT, gU, qG, qH, qI, gV, gW, qJ, qK, qL, gX, gY, qM int32
	var qN, qO, ds, ca, qP, qQ, qR, qS, aL, qT, cb, gZ, aM, g0, g1, g2 int32
	var g3, qU, qV, qW, g4, qX, qY, g5, g6, g7, g8, g9, qZ, q0, aN, q1 int32
	var ha, hb, q2, q3, q4, hc, hd, he, hf, hg, hh, hi, hj, q5, q6, bv int32
	var q7, q8, bw, cc, hk, hl, hm, hn, q9, ra, rb, ho, hp, hq, dt, rc int32
	var rd, re, rf, rg, rh, bx, ri, F, hr, hs, ht, G, hu, hv, hw, I int32
	var du, hx, hy, hz, rj, B, hA, rk, rl, hB, hC, rm, rn, ro, cD, rp int32
	var rq, hD, hE, rr, rs, rt, cE, ru, rv, hF, hG, rw, rx, ry, cF, rz int32
	var rA, hH, hI, hJ, hK, rB, rC, aO, rD, hL, rE, rF, rG, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, rH, rI, Y, rJ, rK, rL, rM, hU, hV, dv, hW int32
	var hX, hY, hZ, rN, rO, aP, rP, h0, by, h1, rQ, rR, rS, h2, h3, h4 int32
	var h5, rT, rU, bz, D, h6, h7, h8, o, h9, ia, t, p, rV, rW, rX int32
	var rY, r, ib, ic, rZ, q, r0, r1, id, ie, d, ig, r2, r3, r4, ih int32
	var r5, r6, r7, ii, r8, r9, sa, ij, sb, sc, sd, ik, se, sf, sg, il int32
	var sh, si, sj, im, sk, sl, sm, in, sn, so, sp, io, sq, sr, ss, ip int32
	var st, su, sv, iq, sw, sx, sy, ir, sz, sA, sB, is, sC, sD, sE, it int32
	var sF, sG, sH, iu, sI, sJ, sK, iv, sL, sM, sN, iw, sO, sP, sQ, ix int32
	var sR, sS, sT, iy, sU, sV, sW, iz, sX, sY, sZ, iA, s0, s1, s2, iB int32
	var s3, s4, s5, iC, s6, s7, s8, iD, s9, ta, tb, iE, tc, td, te, iF int32
	var tf, tg, th, iG, ti, tj, tk, tl, tm, tn, iH, to, tp, iI, iJ, iK int32
	var tq, tr, aQ, ts, iL, tt, tu, tv, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, tw, tx, ty, tz, dw, dx, tA, iX, tB, b, s, iY, iZ int32
	var tC, tD, tE, i0, i1, tF, tG, tH, i2, i3, tI, tJ, tK, i4, i5, tL int32
	var tM, tN, i6, i7, tO, tP, tQ, i8, i9, tR, tS, tT, ja, jb, tU, tV int32
	var tW, jc, jd, tX, tY, tZ, je, jf, t0, t1, t2, jg, jh, t3, t4, t5 int32
	var ji, jj, t6, t7, t8, jk, jl, t9, ua, ub, jm, jn, uc, ud, ue, jo int32
	var jp, uf, ug, uh, jq, jr, ui, uj, uk, js, jt, ul, um, un, ju, jv int32
	var uo, up, uq, jw, jx, ur, us, ut, jy, jz, uu, uv, uw, jA, jB, ux int32
	var uy, uz, jC, jD, uA, uB, uC, jE, jF, uD, uE, uF, jG, jH, uG, uH int32
	var uI, jI, jJ, uJ, uK, uL, jK, jL, uM, uN, uO, jM, jN, uP, uQ, uR int32
	var jO, jP, uS, uT, uU, jQ, jR, uV, uW, uX, jS, jT, uY, uZ, u0, u1 int32
	var u2, u3, jU, u4, u5, jV, jW, jX, jY, u6, u7, u8, jZ, u9, va, vb int32
	var vc, j0, j1, vd, ve, vf, j2, vg, vh, vi, vj, j3, j4, vk, vl, vm int32
	var j5, vn, vo, vp, vq, j6, j7, vr, vs, vt, j8, vu, vv, vw, vx, j9 int32
	var ka, vy, vz, kb, kc, kd, vA, vB, ke, kf, vC, vD, vE, kg, vF, vG int32
	var vH, vI, kh, ki, vJ, vK, vL, kj, vM, vN, vO, vP, kk, cG, dy, vQ int32
	var vR, al, vS, kl, vT, km, vU, vV, am, kn, ko, vW, vX, vY, kp, vZ int32
	var v0, kq, kr, ks, kt, v1, v2, v3, ku, v4, v5, v6, v7, kv, kw, v8 int32
	var v9, wa, kx, wb, wc, wd, we, ky, kz, wf, wg, wh, kA, wi, wj, wk int32
	var wl, kB, kC, wm, wn, wo, kD, wp, wq, wr, ws, kE, dz, kF, aR, wt int32
	var wu, wv, kG, ww, wx, kH, kI, kJ, kK, wy, wz, wA, kL, wB, wC, wD int32
	var wE, kM, dA, kN, aS, wF, wG, wH, kO, wI, wJ, kP, kQ, kR, kS, wK int32
	var wL, wM, kT, wN, wO, wP, wQ, kU, kV, wR, wS, wT, kW, wU, wV, wW int32
	var wX, kX, dB, kY, wY, wZ, aT, w0, w1, w2, kZ, w3, w4, k0, k1, k2 int32
	var k3, w5, w6, w7, k4, w8, w9, xa, xb, k5, k6, xc, xd, k7, k8, k9 int32
	var xe, xf, la, dC, lb, aU, xg, xh, xi, lc, xj, xk, ld, le, lf, lg int32
	var dD, dE, xl, xm, an, xn, lh, xo, li, xp, xq, ao, lj, lk, xr, xs int32
	var xt, ll, xu, xv, lm, ln, lo, lp, lq, lr, dF, xw, xx, ap, xy, ls int32
	var xz, lt, xA, xB, aq, lu, lv, xC, xD, xE, lw, xF, xG, lx, ly, lz int32
	var lA, lB, lC, aV, xH, xI, xJ, lD, xK, xL, lE, lF, lG, lH, xM, xN int32
	var xO, lI, xP, xQ, xR, xS, lJ, lK, xT, xU, xV, lL, xW, xX, xY, xZ int32
	var lM, lN, x0, x1, lO, lP, lQ, x2, x3, lR, lS, x4, x5, x6, lT, x7 int32
	var x8, x9, ya, lU, lV, yb, yc, lW, lX, lY, yd, ye, lZ, dG, bA, O int32
	var l1, l2, yf, yg, yh, dH, l3, yi, yj, yk, cd, yl, ym, yn, yo, ar int32
	var yp, ce, aW, l4, l5, yq, yr, ys, l6, yt, yu, l7, l8, l9, ma, bB int32
	var P, mb, mc, yv, yw, yx, dI, md, yy, yz, yA, cf, yB, yC, yD, yE int32
	var as, yF, cg, aX, me, mf, yG, yH, yI, mg, yJ, yK, mh, mi, mj, mk int32
	var ml, yL, yM, mm, yN, aY, yO, mn, mo, yP, yQ, yR, mp, mq, mr, ms int32
	var Q, mt, dJ, mu, yS, yT, yU, mv, mw, yV, yW, yX, dK, ch, yY, yZ int32
	var y0, y1, at, y2, ci, mx, my, y3, y4, y5, mz, mA, R, mB, mC, y6 int32
	var y7, y8, mD, mE, y9, za, zb, mF, mG, zc, zd, ze, mH, mI, zf, zg int32
	var zh, dL, cj, zi, zj, zk, zl, au, zm, ck, mJ, mK, zn, zo, zp, mL int32
	var mM, J, mN, cH, mO, zq, zr, zs, mP, mQ, zt, zu, zv, mR, mS, zw int32
	var zx, zy, dM, cl, zz, zA, zB, zC, av, zD, cm, mT, mU, zE, zF, zG int32
	var mV, mW, bC, mX, mY, zH, zI, zJ, mZ, m0, cn, dN, dO, dP, m1, m2 int32
	var m3, m4, dQ, m5, m6, m7, dR, aw, ax, ay, cI, cJ, cK, m8, af, ag int32
	var ah, m9, A, co, cp, cq, na, aZ, Z, aa, ab, ac, nb, nc, nd, cL int32
	var ne, nf, ng, cM, nh, ni, a0, a1, a2, a3, nj, nk, nl, bD, bE, bF int32
	var bG, bH, bI, nm, nn, no, np, nq, nr, cN, cO, cP, cQ, ns, S, T int32
	var nt, a4, a5, a6, u, v, w, x, nu, f, g, h, i, e, j, nv int32
	var nw, a7, bJ, az, bK, bL, bM, bN, bO, bP, nx, ny, dS, dT, dU, dV int32
	var dW, dX, dY, bQ, bR, bS, bT, bU, bV, bW, nz, nA, bX, bY, bZ, b0 int32
	var b1, b2, cR, cS, cT, cU, cV, cW, cX, nB, nC, a8, a9, ba, bb, bc int32
	var bd, nD, nE, nF, nG, nH, nI, cY, nJ, nK, nL, dZ, d0, nM, nN, zK int32
	var zL, zM, d1, d2, nO, nP, l, k, n, zN, nQ, zO, zP, d3, nR, cZ int32
	var zQ, nS, nT, zR, zS, zT, zU, ai, zV, zW, nU, d4, d5 int32
	var zX, zY, zZ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = n4, qy, qT, q1, rD, ts, yp, yF, yO, y2, zm, zD
	nV = m.G0
	c = nV - 256
	m.G0 = c
	nW = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[32])))
	if d6 == 0 {
		goto bu
	}
	if d6 != l0 {
		goto bv
	}
	d4 = 0
	d5 = c
K:
	m.G0 = d5 + 256
	return d4
bu:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d7 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7 + 1
bw:
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[32]))) = l0
	cr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[33]))) = cr
	c0 = 0
	if cr != 0 {
		goto bx
	}
	l = c0
	k = c
	n = 1
b:
	zN = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[32])))
	if nQ == 0 {
		goto by
	}
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[33])))
	if l^1|base.B2i32(zP == 0) != 0 {
		cZ = nQ
		goto bz
	}
	d3 = m.G1
	Fn7247(m, d3+44849, n, d3+2271)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[32])))
	if nR == 0 {
		ai = k
		goto i
	}
	cZ = nR
bz:
	zQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[32]))) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nS {
		ai = k
		goto i
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nT
	if nT != 0 {
		ai = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	ai = k
i:
	zV = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[32])))
	if zW != 0 {
		goto bA
	}
	nU = -1
bB:
	d4 = nU
	d5 = ai
	goto K
bv:
	nX = m.G1
	nY = m.G6
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	m.Env.PyErr_SetString(m, nZ, nX+102992)
	a = m.M
	d4 = -1
	d5 = c
	goto K
bx:
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d9 + 1
bC:
	ea = m.G1
	eb = m.Env.PyImport_AddModuleRef(m, ea+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[34]))) = eb
	if eb == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ec = m.G1
	ed = m.Env.PyImport_AddModuleRef(m, ec+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[35]))) = ed
	if ed == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ee = 0
	c1 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[32])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[34])))
	n2 = m.Env.PyObject_SetAttrString(m, n0, c1+79008, n1)
	a = m.M
	if !(ee <= n2) {
		l = ee
		k = c
		n = 1
		goto b
	}
	n3 = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(n3)))
	if c2&-65536 == 51314688 {
		goto bD
	}
	ef = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(c2)>>(uint(ef)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3 + 44854
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c3 + 43003
	eg = c + 48
	n4 = m.Env.PyOS_snprintf(m, eg, int32(200), c3+57353, c+ef)
	a = m.M
	eh = 1
	c4 = 0
	n5 = m.Env.PyErr_WarnEx(m, c4, eg, eh)
	a = m.M
	if n5 < c4 {
		l = c4
		k = c
		n = eh
		goto b
	}
bD:
	ei = 0
	n6 = m.G1
	ej = m.Env.PyTuple_New(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[36]))) = ej
	if ej == 0 {
		l = ei
		k = c
		n = 1
		goto b
	}
	ek = 0
	el = m.G1
	em = m.Env.PyBytes_FromStringAndSize(m, el+104795, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[37]))) = em
	if em == 0 {
		l = ek
		k = c
		n = 1
		goto b
	}
	en = 0
	eo = m.G1
	ep = m.Env.PyUnicode_FromStringAndSize(m, eo+104795, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[38]))) = ep
	if ep == 0 {
		l = en
		k = c
		n = 1
		goto b
	}
	c5 = 0
	H = m.Env.PyBytes_FromStringAndSize(m, c5, int32(2620))
	a = m.M
	if H == c5 {
		l = c5
		k = c
		n = 1
		goto b
	}
	b3 = H + 16
	eq = 0
	er = eq
	c6 = eq
bE:
	n7 = m.G1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+547280+c6))))
	be = er
	cs = n8 | 65280
	aA = c6 + 1
bF:
	if cs&1 == 0 {
		goto bG
	}
	n9 = m.G1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(n9+547280+aA))))
	*(*uint8)(unsafe.Add(a, uint32(b3+be))) = uint8(oa)
	es = 1
	cu = be + es
	cv = aA + es
bH:
	if 2620 <= uint32(cu) {
		goto bI
	}
	if cs&512 == 0 {
		er = cu
		c6 = cv
		goto bE
	}
	be = cu
	cs = int32(uint32(cs) >> 1)
	aA = cv
	goto bF
bI:
	if cv != 1830 {
		goto bJ
	}
	db = 0
	cw = db
	dc = db
	dd = db
bK:
	oe = m.G1
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe+546608+cw))))
	ew = of & 63
	ex = 0
	cx = m.Env.PyUnicode_DecodeUTF8(m, b3+dc, ew, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cx
	if cx == ex {
		cy = cx
		goto L
	}
	if uint32(dd) < 30 {
		cy = cx
		goto L
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cy = og
L:
	if cy != 0 {
		goto bL
	}
	ey = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	l = 0
	k = c
	n = 1
	goto b
bG:
	et = aA + 2
	ob = m.G1
	eu = ob + 547280 + aA
	ev = int32(*(*int8)(unsafe.Add(a, uint32(eu))))
	c7 = ev & 255
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(eu+1))))
	if ev <= -1 {
		goto bM
	}
	c8 = et
	ct = b4
	c9 = c7
N:
	da = ct + 3
	if da == 0 {
		goto bN
	}
	base.MemoryCopy(m, b3+be, b3+(be-(c9+ct))+-3, da)
bN:
	cu = da + be
	cv = c8
	goto bH
bM:
	if !(base.I32_extend8_s(b4) < 0) {
		c8 = et
		ct = b4 & 31
		c9 = b4<<2&384 + c7
		goto N
	}
	oc = m.G1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc+547280+aA+2))))
	c8 = aA + 3
	ct = od
	c9 = b4<<7&16256 + c7
	goto N
bJ:
	zK = m.G1
	zL = m.G6
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	m.Env.PyErr_SetString(m, zM, zK+56996)
	a = m.M
	d1 = 0
	d2 = 1
	nO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nO {
		l = d1
		k = c
		n = d2
		goto b
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nP
	if nP != 0 {
		l = d1
		k = c
		n = d2
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = d1
	k = c
	n = d2
	goto b
bO:
	oi = m.G1
	aB = b3 + eA
	eC = m.Env.PyBytes_FromStringAndSize(m, aB, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[39]))) = eC
	if eC == 0 {
		goto k
	}
	oj = m.G1
	eD = m.Env.PyBytes_FromStringAndSize(m, aB+166, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[40]))) = eD
	if eD == 0 {
		goto k
	}
	ok = m.G1
	eE = m.Env.PyBytes_FromStringAndSize(m, aB+173, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[41]))) = eE
	if eE == 0 {
		goto k
	}
	ol = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, aB+180, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[42]))) = eF
	if eF == 0 {
		goto k
	}
	om = m.G1
	eG = m.Env.PyBytes_FromStringAndSize(m, aB+191, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[43]))) = eG
	if eG == 0 {
		goto k
	}
	on = m.G1
	eH = m.Env.PyBytes_FromStringAndSize(m, aB+305, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[44]))) = eH
	if eH == 0 {
		goto k
	}
	oo = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, aB+368, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[45]))) = eI
	if eI == 0 {
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eJ {
		goto O
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eK
	if eK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	de = 152
bP:
	eL = 1
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op+860372+de)))
	or = m.Env.PyObject_Hash(m, oq)
	a = m.M
	if or == -1 {
		goto bQ
	}
	eM = de + 4
	if eM != 840 {
		de = eM
		goto bP
	}
	b5 = 0
	os = m.G1
	eN = m.Env.PyLong_FromLong(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[46]))) = eN
	if eN == b5 {
		l = b5
		k = c
		n = eL
		goto b
	}
	df = 1
	ot = m.G1
	eO = m.Env.PyLong_FromLong(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[47]))) = eO
	if eO == 0 {
		l = b5
		k = c
		n = df
		goto b
	}
	ou = m.G1
	eP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[48]))) = eP
	if eP == 0 {
		l = b5
		k = c
		n = df
		goto b
	}
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto f
	}
	ow = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	eQ = 1
	b6 = m.Env.PyTuple_Pack(m, eQ, c)
	a = m.M
	if b6 == 0 {
		goto bR
	}
	eR = m.G1
	eS = Fn7230(m, 0, eR+749408, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[49]))) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eT {
		eV = eS
		goto bS
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eU
	if eU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bT:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[49])))
	eV = oy
bS:
	if eV != 0 {
		goto P
	}
bR:
	oz = m.Env.PyErr_Occurred(m)
	a = m.M
	if oz == 0 {
		goto P
	}
	l = 1
	k = c
	n = eQ
	goto b
bL:
	oh = m.G1
	*(*int32)(unsafe.Add(a, uint32(oh+860372+cw+152))) = cy
	eA = dc + ew
	eB = dd + 1
	if eB != 165 {
		cw = cw + 4
		dc = eA
		dd = eB
		goto bK
	}
	goto bO
k:
	dZ = 0
	d0 = 1
	nM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nM {
		l = dZ
		k = c
		n = d0
		goto b
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nN
	if nN != 0 {
		l = dZ
		k = c
		n = d0
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	l = dZ
	k = c
	n = d0
	goto b
f:
	nL = 1
	l = nL
	k = c
	n = nL
	goto b
u:
	if bb == 0 {
		goto A
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nD {
		goto A
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nE
	if nE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
A:
	if a8 == 0 {
		goto B
	}
	nF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nF {
		goto B
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nG
	if nG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	if bd == 0 {
		goto C
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nH {
		goto C
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nI
	if nI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
C:
	cY = 1
	if bc == 0 {
		l = cY
		k = a9
		n = ba
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nJ {
		l = cY
		k = a9
		n = ba
		goto b
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nK
	if nK != 0 {
		l = cY
		k = a9
		n = ba
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	l = cY
	k = a9
	n = ba
	goto b
Q:
	nB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nB {
		a8 = cR
		a9 = cS
		ba = cT
		bb = cU
		bc = cV
		bd = cW
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nC
	if nC != 0 {
		a8 = cR
		a9 = cS
		ba = cT
		bb = cU
		bc = cV
		bd = cW
		goto u
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	a8 = cR
	a9 = cS
	ba = cT
	bb = cU
	bc = cV
	bd = cW
	goto u
q:
	if b2 == 0 {
		a8 = bX
		a9 = c
		ba = bY
		bb = bZ
		bc = b0
		bd = b1
		goto u
	}
	cR = bX
	cS = c
	cT = bY
	cU = bZ
	cV = b0
	cW = b1
	cX = b2
	goto Q
v:
	nz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nz {
		bX = bQ
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bV
		b2 = bW
		goto q
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nA
	if nA != 0 {
		bX = bQ
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bV
		b2 = bW
		goto q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	bX = bQ
	bY = bR
	bZ = bS
	b0 = bT
	b1 = bV
	b2 = bW
	goto q
R:
	if dW == 0 {
		bX = dS
		bY = dT
		bZ = dU
		b0 = dV
		b1 = dX
		b2 = dY
		goto q
	}
	bQ = dS
	bR = dT
	bS = dU
	bT = dV
	bU = dW
	bV = dX
	bW = dY
	goto v
o:
	nx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nx {
		goto S
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ny
	if ny != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	dS = bP
	dT = bJ
	dU = bK
	dV = bL
	dW = bM
	dX = bN
	dY = bO
	goto R
a:
	nv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nv {
		goto T
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nw
	if nw != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	a7 = 0
	if g == a7 {
		dS = a7
		dT = f
		dU = a7
		dV = h
		dW = i
		dX = a7
		dY = j
		goto R
	}
	bJ = f
	az = g
	bK = a7
	bL = h
	bM = i
	bN = a7
	bO = j
	bP = a7
	goto o
c:
	nu = 0
	f = u
	g = nu
	h = v
	i = nu
	e = w
	j = x
	goto a
l:
	u = a4
	v = a5
	w = a6
	x = 0
	goto c
e:
	nt = 0
	u = S
	v = nt
	w = T
	x = nt
	goto c
w:
	ns = 0
	f = cN
	g = cO
	h = cP
	i = ns
	e = cQ
	j = ns
	goto a
U:
	nr = 0
	f = nn
	g = nr
	h = no
	i = np
	e = nq
	j = nr
	goto a
p:
	nm = 0
	bJ = bD
	az = bE
	bK = bF
	bL = nm
	bM = bG
	bN = nm
	bO = bH
	bP = bI
	goto o
V:
	bD = nk
	bE = C
	bF = nl
	bG = z
	bH = y
	bI = 0
	goto p
m:
	nj = 0
	bD = a0
	bE = a1
	bF = nj
	bG = a2
	bH = a3
	bI = nj
	goto p
W:
	bJ = dq
	az = C
	bK = nh
	bL = bu
	bM = z
	bN = 0
	bO = y
	bP = ni
	goto o
x:
	nh = X
	ni = cM
	goto W
X:
	ng = 0
	bD = 34
	bE = ne
	bF = 0
	bG = nf
	bH = ng
	bI = ng
	goto p
Y:
	cL = 0
	cR = cL
	cS = c
	cT = nc
	cU = cL
	cV = cL
	cW = cL
	cX = nd
	goto Q
g:
	nb = 0
	f = Z
	g = aa
	h = nb
	i = nb
	e = ab
	j = ac
	goto a
Z:
	fV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fV {
		goto aa
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fW
	if fW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aa:
	if fU == 0 {
		goto bU
	}
	fX = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[51])))
	aF = Fn7234(m, pQ, c+48, 1)
	a = m.M
	if aF != 0 {
		goto bV
	}
	l = 1
	k = c
	n = 12
	goto b
ab:
	cN = 3
	cO = bi
	cP = 0
	cQ = bh
	goto w
bQ:
	l = 0
	k = c
	n = eL
	goto b
P:
	oA = m.Env.PyErr_Occurred(m)
	a = m.M
	if oA != 0 {
		goto f
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[52])))
	if oC == 0 {
		goto bW
	}
	dg = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	oE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[53])))
	oF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[54])))
	oG = m.Env.PyObject_SetAttr(m, oD, oE, oF)
	a = m.M
	if oG < 0 {
		goto f
	}
bW:
	dh = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dh == 0 {
		goto f
	}
	oH = m.G1
	oI = m.Env.PyDict_GetItemString(m, dh, oH+44854)
	a = m.M
	if oI != 0 {
		goto bX
	}
	eW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[32])))
	oK = m.Env.PyDict_SetItemString(m, dh, eW+44854, oJ)
	a = m.M
	if oK < 0 {
		goto f
	}
bX:
	K = m.G1
	cz = m.G10
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59]))) = K + 861180
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60]))) = K + 861060
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61]))) = K + 860992
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[62]))) = K + 860960
	oL = Fn7231(m)
	a = m.M
	if oL < 0 {
		goto f
	}
	oM = Fn7232(m)
	a = m.M
	if oM < 0 {
		goto f
	}
	oN = Fn7233(m)
	a = m.M
	if oN < 0 {
		goto f
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[63])))
	di = 0
	bf = Fn7234(m, oP, di, di)
	a = m.M
	if bf == di {
		goto f
	}
	dj = 0
	eX = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[33])))
	oR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[63])))
	oS = m.Env.PyDict_SetItem(m, oQ, oR, bf)
	a = m.M
	if !(dj <= oS) {
		u = 1
		v = dj
		w = bf
		x = 0
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ac:
	e0 = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oT
	b7 = 1
	oU = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[65])))
	aC = Fn7234(m, oU, c+48, b7)
	a = m.M
	if aC == 0 {
		l = b7
		k = c
		n = 2
		goto b
	}
	e1 = 2
	oV = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[64])))
	bg = Fn7235(m, aC, e2)
	a = m.M
	if bg == 0 {
		a4 = e1
		a5 = dj
		a6 = aC
		goto l
	}
	e3 = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[33])))
	oY = m.Env.PyDict_SetItem(m, oX, e2, bg)
	a = m.M
	if oY < e3 {
		Z = e1
		aa = bg
		ab = aC
		ac = e3
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e4 {
		goto ad
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e5
	if e5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto ae
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ae:
	ad = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o4
	zX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zX
	o5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[51])))
	bh = Fn7234(m, o6, c+48, 9)
	a = m.M
	if bh == 0 {
		l = b7
		k = c
		n = 3
		goto b
	}
	aj = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pc
	zY = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zY
	pd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pd
	dk = 0
bY:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+48+dk)))
	bi = Fn7235(m, bh, e8)
	a = m.M
	if bi == 0 {
		goto ab
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[33])))
	pg = m.Env.PyDict_SetItem(m, pf, e8, bi)
	a = m.M
	if pg < 0 {
		goto ab
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e9 {
		goto af
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fa
	if fa != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
af:
	fb = dk + 4
	if fb != 36 {
		dk = fb
		goto bY
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fc {
		goto ag
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fd
	if fd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ag:
	dl = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[76])))
	U = Fn7234(m, pj, c+48, 2)
	a = m.M
	if U == 0 {
		l = b7
		k = c
		n = 5
		goto b
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[75])))
	cA = 5
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[74])))
	bj = Fn7235(m, U, fg)
	a = m.M
	if bj == 0 {
		S = cA
		T = U
		goto e
	}
	fh = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[33])))
	pm = m.Env.PyDict_SetItem(m, pl, fg, bj)
	a = m.M
	if pm < fh {
		cN = cA
		cO = bj
		cP = fh
		cQ = U
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fi {
		goto ah
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fj
	if fj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ah:
	bk = Fn7235(m, U, ff)
	a = m.M
	if bk == 0 {
		S = cA
		T = U
		goto e
	}
	fk = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[33])))
	pp = m.Env.PyDict_SetItem(m, po, ff, bk)
	a = m.M
	if pp < fk {
		Z = cA
		aa = bk
		ab = U
		ac = fk
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ai:
	fn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fn {
		goto aj
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fo
	if fo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	fp = m.G1
	zZ = *(*int64)(unsafe.Add(a, uint32(fp)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = zZ
	pq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[78])))
	V = Fn7234(m, pq, c+48, 2)
	a = m.M
	if V == 0 {
		l = b7
		k = c
		n = 7
		goto b
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[79])))
	cB = 7
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[77])))
	bl = Fn7235(m, V, fs)
	a = m.M
	if bl == 0 {
		S = cB
		T = V
		goto e
	}
	ft = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[33])))
	pt = m.Env.PyDict_SetItem(m, ps, fs, bl)
	a = m.M
	if pt < ft {
		cN = cB
		cO = bl
		cP = ft
		cQ = V
		goto w
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fu {
		goto ak
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fv
	if fv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ak:
	bm = Fn7235(m, V, fr)
	a = m.M
	if bm == 0 {
		S = cB
		T = V
		goto e
	}
	fw = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[33])))
	pw = m.Env.PyDict_SetItem(m, pv, fr, bm)
	a = m.M
	if pw < fw {
		Z = cB
		aa = bm
		ab = V
		ac = fw
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fx {
		goto al
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fy
	if fy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
al:
	fz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	fB = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = px
	fC = 1
	py = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[81])))
	aD = Fn7234(m, py, c+48, fC)
	a = m.M
	if aD == 0 {
		l = fC
		k = c
		n = 8
		goto b
	}
	fD = 8
	pz = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[80])))
	bn = Fn7235(m, aD, fE)
	a = m.M
	if bn == 0 {
		S = fD
		T = aD
		goto e
	}
	fF = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[33])))
	pC = m.Env.PyDict_SetItem(m, pB, fE, bn)
	a = m.M
	if pC < fF {
		Z = fD
		aa = bn
		ab = aD
		ac = fF
		goto g
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fG {
		goto an
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fH
	if fH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
an:
	fI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ao:
	fK = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pD
	L = 1
	pE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[83])))
	aE = Fn7234(m, pE, c+48, L)
	a = m.M
	if aE == 0 {
		l = L
		k = c
		n = 9
		goto b
	}
	fL = 9
	pF = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[82])))
	bo = Fn7235(m, aE, fM)
	a = m.M
	if bo == 0 {
		S = fL
		T = aE
		goto e
	}
	fN = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[33])))
	pI = m.Env.PyDict_SetItem(m, pH, fM, bo)
	a = m.M
	if pI < fN {
		Z = fL
		aa = bo
		ab = aE
		ac = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fO {
		goto ap
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fP
	if fP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ap:
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto aq
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[66])))
	W = Fn7236(m, pK)
	a = m.M
	if W == 0 {
		l = L
		k = c
		n = 11
		goto b
	}
	pL = m.G12
	if W == pL {
		goto ar
	}
	pM = m.G11
	if W == pM {
		goto ar
	}
	pN = m.G5
	if W != pN {
		goto bZ
	}
ar:
	pO = m.G12
	fU = base.B2i32(W == pO)
	goto Z
bZ:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if fS <= fT {
		fU = fT
		goto Z
	}
	u = 11
	v = fS
	w = W
	x = 0
	goto c
r:
	dt = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[33])))
	rd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[84])))
	re = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[85])))
	rf = m.Env.PyDict_SetItem(m, rc, rd, re)
	a = m.M
	if 0 <= rf {
		goto b0
	}
	l = L
	k = c
	n = 31
	goto b
as:
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	goto r
bU:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[68])))
	bv = Fn7236(m, q6)
	a = m.M
	if bv != 0 {
		goto b1
	}
	l = L
	k = c
	n = 29
	goto b
bV:
	fY = 12
	pR = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[50])))
	bp = Fn7235(m, aF, fZ)
	a = m.M
	if bp == 0 {
		S = fY
		T = aF
		goto e
	}
	f0 = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[33])))
	pU = m.Env.PyDict_SetItem(m, pT, fZ, bp)
	a = m.M
	if pU < f0 {
		Z = fY
		aa = bp
		ab = aF
		ac = f0
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f1 {
		goto at
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f2
	if f2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
at:
	f3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f3 {
		goto au
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f4
	if f4 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
au:
	f5 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[87])))
	aG = Fn7234(m, pW, c+48, 1)
	a = m.M
	if aG == 0 {
		l = 1
		k = c
		n = 14
		goto b
	}
	f6 = 14
	pX = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[86])))
	bq = Fn7235(m, aG, f7)
	a = m.M
	if bq == 0 {
		S = f6
		T = aG
		goto e
	}
	f8 = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[33])))
	p0 = m.Env.PyDict_SetItem(m, pZ, f7, bq)
	a = m.M
	if p0 < f8 {
		Z = f6
		aa = bq
		ab = aG
		ac = f8
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
av:
	gb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gb {
		goto aw
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc
	if gc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	gd = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[89])))
	aH = Fn7234(m, p2, c+48, 1)
	a = m.M
	if aH == 0 {
		l = 1
		k = c
		n = 15
		goto b
	}
	ge = 15
	p3 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[88])))
	br = Fn7235(m, aH, gf)
	a = m.M
	if br == 0 {
		S = ge
		T = aH
		goto e
	}
	gg = 0
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[33])))
	p6 = m.Env.PyDict_SetItem(m, p5, gf, br)
	a = m.M
	if p6 < gg {
		Z = ge
		aa = br
		ab = aH
		ac = gg
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gh {
		goto ax
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gi
	if gi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ax:
	gj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gj {
		goto ay
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gk
	if gk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[90])))
	ak = Fn7236(m, p8)
	a = m.M
	if ak == 0 {
		l = 1
		k = c
		n = 17
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G10
	qa = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[91])))
	if gl == p9 {
		goto b2
	}
	qb = m.G38
	if gl != qb {
		goto b3
	}
b2:
	qc = Fn7237(m, ak, gm)
	a = m.M
	aI = qc
b4:
	if aI != 0 {
		goto b5
	}
	gn = 0
	u = 17
	v = gn
	w = ak
	x = gn
	goto c
b3:
	qd = m.Env.PyObject_GetItem(m, ak, gm)
	a = m.M
	aI = qd
	goto b4
b5:
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gp {
		goto az
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gq
	if gq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	dm = 0
	gr = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[33])))
	qf = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[92])))
	qg = m.Env.PyDict_SetItem(m, qe, qf, aI)
	a = m.M
	if !(dm <= qg) {
		a0 = 17
		a1 = aI
		a2 = dm
		a3 = 0
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aA:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[75])))
	bs = Fn7236(m, qi)
	a = m.M
	if bs == 0 {
		l = 1
		k = c
		n = 19
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bs
	E = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if E == 0 {
		a0 = 19
		a1 = bs
		a2 = dm
		a3 = 0
		goto m
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gu {
		goto aB
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gv
	if gv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aB:
	gw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gw {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gw + 1
b6:
	cC = 19
	z = Fn7238(m, E)
	a = m.M
	if z == 0 {
		dn = 0
		f = cC
		g = E
		h = dn
		i = dn
		e = E
		j = dn
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gx {
		goto aC
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gy
	if gy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	do = 0
	C = Fn7239(m, do, z)
	a = m.M
	if C == do {
		nn = cC
		no = do
		np = z
		nq = E
		goto U
	}
	gz = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[93])))
	qj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[94])))
	y = Fn7240(m, C, z, gB, gB, gz, qj)
	a = m.M
	if y == 0 {
		f = cC
		g = C
		h = gz
		i = z
		e = E
		j = 0
		goto a
	}
	if z == E {
		goto b7
	}
	qk = m.G1
	ql = m.Env.PyDict_SetItemString(m, y, qk+79956, E)
	a = m.M
	if !(0 <= ql) {
		f = cC
		g = C
		h = 0
		i = z
		e = E
		j = y
		goto a
	}
b7:
	gC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gC {
		goto aD
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gD
	if gD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aD:
	bt = 20
	dp = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[50])))
	ae = Fn7236(m, qn)
	a = m.M
	if ae == dp {
		nk = bt
		nl = dp
		goto V
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		bD = bt
		bE = C
		bF = dp
		bG = z
		bH = y
		bI = ae
		goto p
	}
	gE = 0
	gF = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[95])))
	qp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[96])))
	qq = m.Env.PyDict_SetItem(m, N, qo, qp)
	a = m.M
	if !(gE <= qq) {
		bJ = bt
		az = C
		bK = gE
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	gG = 0
	gH = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[97])))
	qs = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[98])))
	qt = m.Env.PyDict_SetItem(m, N, qr, qs)
	a = m.M
	if !(gG <= qt) {
		bJ = bt
		az = C
		bK = gG
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	gI = 0
	b8 = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
	qv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[94])))
	qw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[33])))
	qx = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[100])))
	aJ = Fn7241(m, b8+749296, gI, qu, qv, qw, qx)
	a = m.M
	if aJ == 0 {
		bJ = bt
		az = C
		bK = gI
		bL = 0
		bM = z
		bN = N
		bO = y
		bP = ae
		goto o
	}
	qy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = N
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9 + 1
	if b9 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gJ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn7242(m, ae, c+52, -2147483647, gJ)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gK {
		goto aE
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gL
	if gL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aE:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aF
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	if aK == 0 {
		a0 = bt
		a1 = C
		a2 = z
		a3 = y
		goto m
	}
	qz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qA = m.G10
	qB = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[101])))
	if qz != qA {
		goto b8
	}
	qC = m.Env.PyDict_SetItem(m, y, gO, aK)
	a = m.M
	gP = qC
b9:
	gQ = 0
	if gQ <= gP {
		goto ca
	}
	f = 20
	g = C
	h = gQ
	i = z
	e = aK
	j = y
	goto a
b8:
	qD = m.Env.PyObject_SetItem(m, y, gO, aK)
	a = m.M
	gP = qD
	goto b9
ca:
	gR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gR {
		goto aG
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gS
	if gS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	dq = 24
	dr = 0
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[50])))
	bu = Fn7236(m, qF)
	a = m.M
	if bu == dr {
		nk = dq
		nl = dr
		goto V
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		nh = dr
		ni = 0
		goto W
	}
	gT = 0
	gU = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[95])))
	qH = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[96])))
	qI = m.Env.PyDict_SetItem(m, X, qG, qH)
	a = m.M
	if qI < gT {
		cM = gT
		goto x
	}
	gV = 0
	gW = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[102])))
	qK = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[103])))
	qL = m.Env.PyDict_SetItem(m, X, qJ, qK)
	a = m.M
	if qL < gV {
		cM = gV
		goto x
	}
	gX = 0
	gY = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[97])))
	qN = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[98])))
	qO = m.Env.PyDict_SetItem(m, X, qM, qN)
	a = m.M
	if qO < gX {
		cM = gX
		goto x
	}
	ds = 0
	ca = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[99])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	qR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[33])))
	qS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[104])))
	aL = Fn7241(m, ca+749312, ds, qP, qQ, qR, qS)
	a = m.M
	if aL == ds {
		cM = ds
		goto x
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = X
	cb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cb {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb + 1
	if cb == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn7242(m, bu, c+52, -2147483647, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g0 {
		goto aH
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g1
	if g1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	g2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < g2 {
		goto aI
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = g3
	if g3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aI:
	if aM == 0 {
		a0 = dq
		a1 = C
		a2 = z
		a3 = y
		goto m
	}
	qU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qV = m.G10
	qW = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[101])))
	if qU != qV {
		goto cb
	}
	qX = m.Env.PyDict_SetItem(m, y, g4, aM)
	a = m.M
	g5 = qX
cc:
	g6 = 0
	if g6 <= g5 {
		goto cd
	}
	f = 24
	g = C
	h = g6
	i = z
	e = aM
	j = y
	goto a
cb:
	qY = m.Env.PyObject_SetItem(m, y, g4, aM)
	a = m.M
	g5 = qY
	goto cc
cd:
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < g7 {
		goto aJ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = g8
	if g8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aJ:
	g9 = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[93])))
	aN = Fn7243(m, C, q0, z, y, g9)
	a = m.M
	if aN == 0 {
		bD = 19
		bE = C
		bF = g9
		bG = z
		bH = y
		bI = 0
		goto p
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	ha = 0
	hb = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[33])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[93])))
	q4 = m.Env.PyDict_SetItem(m, q2, q3, aN)
	a = m.M
	if !(ha <= q4) {
		f = 19
		g = C
		h = ha
		i = z
		e = aN
		j = y
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hc {
		goto aK
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hd
	if hd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aK:
	he = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < he {
		goto aL
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hf
	if hf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	hg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hg {
		goto aM
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hh
	if hh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	hi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hi {
		goto r
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hj
	if hj == 0 {
		hq = z
		goto as
	}
	goto r
b1:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[105])))
	bw = Fn7244(m, bv, q8)
	a = m.M
	if bw == 0 {
		cc = 0
		bQ = cc
		bR = 29
		bS = cc
		bT = cc
		bU = bv
		bV = cc
		bW = cc
		goto v
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hk {
		goto aN
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hl
	if hl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aN:
	hm = 0
	hn = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	ra = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[93])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, bw)
	a = m.M
	if !(hm <= rb) {
		a0 = 29
		a1 = bw
		a2 = 0
		a3 = hm
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ho {
		goto r
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hp
	if hp != 0 {
		goto r
	}
	hq = bw
	goto as
b0:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[64])))
	bx = Fn7236(m, rh)
	a = m.M
	if bx == 0 {
		l = L
		k = c
		n = 34
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	ri = m.G25
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ri
	F = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if F == 0 {
		ne = bx
		nf = 0
		goto X
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aO:
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ht + 1
ce:
	G = Fn7238(m, F)
	a = m.M
	if G == 0 {
		ne = F
		nf = F
		goto X
	}
	hu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hu {
		goto aP
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hv
	if hv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aP:
	hw = 0
	I = Fn7239(m, hw, G)
	a = m.M
	if I == 0 {
		du = 0
		bQ = du
		bR = 34
		bS = du
		bT = hw
		bU = F
		bV = du
		bW = G
		goto v
	}
	hx = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[106])))
	rj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[94])))
	B = Fn7240(m, I, G, hz, hz, hx, rj)
	a = m.M
	if B == 0 {
		bD = 34
		bE = I
		bF = hx
		bG = F
		bH = G
		bI = 0
		goto p
	}
	if G == F {
		goto cf
	}
	hA = 0
	rk = m.G1
	rl = m.Env.PyDict_SetItemString(m, B, rk+79956, F)
	a = m.M
	if !(hA <= rl) {
		f = 34
		g = I
		h = hA
		i = F
		e = B
		j = G
		goto a
	}
cf:
	hB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	rm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rn = m.G10
	ro = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[107])))
	if rm != rn {
		goto cg
	}
	rp = m.Env.PyDict_SetItem(m, B, cD, cD)
	a = m.M
	hD = rp
ch:
	hE = 0
	if hE <= hD {
		goto ci
	}
	f = 35
	g = I
	h = hE
	i = 0
	e = B
	j = G
	goto a
cg:
	rq = m.Env.PyObject_SetItem(m, B, cD, cD)
	a = m.M
	hD = rq
	goto ch
ci:
	rr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rs = m.G10
	rt = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[108])))
	if rr != rs {
		goto cj
	}
	ru = m.Env.PyDict_SetItem(m, B, cE, cE)
	a = m.M
	hF = ru
ck:
	hG = 0
	if hG <= hF {
		goto cl
	}
	f = 36
	g = I
	h = hG
	i = 0
	e = B
	j = G
	goto a
cj:
	rv = m.Env.PyObject_SetItem(m, B, cE, cE)
	a = m.M
	hF = rv
	goto ck
cl:
	rw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rx = m.G10
	ry = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[109])))
	if rw != rx {
		goto cm
	}
	rz = m.Env.PyDict_SetItem(m, B, cF, cF)
	a = m.M
	hH = rz
cn:
	hI = 0
	if hI <= hH {
		goto co
	}
	f = 37
	g = I
	h = hI
	i = 0
	e = B
	j = G
	goto a
cm:
	rA = m.Env.PyObject_SetItem(m, B, cF, cF)
	a = m.M
	hH = rA
	goto cn
co:
	hJ = 0
	hK = 34
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[106])))
	aO = Fn7243(m, I, rC, G, B, hJ)
	a = m.M
	if aO == 0 {
		f = hK
		g = I
		h = hJ
		i = 0
		e = B
		j = G
		goto a
	}
	rD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hL = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[33])))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[106])))
	rG = m.Env.PyDict_SetItem(m, rE, rF, aO)
	a = m.M
	if !(0 <= rG) {
		f = hK
		g = I
		h = 0
		i = aO
		e = B
		j = G
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hM {
		goto aR
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hN
	if hN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	hO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hO {
		goto aS
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hP
	if hP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aS:
	hQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hQ {
		goto aT
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hR
	if hR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hS {
		goto aU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	if hT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[82])))
	Y = Fn7236(m, rI)
	a = m.M
	if Y == 0 {
		l = L
		k = c
		n = 43
		goto b
	}
	rJ = m.G12
	if Y == rJ {
		goto aV
	}
	rK = m.G11
	if Y == rK {
		goto aV
	}
	rL = m.G5
	if Y != rL {
		goto cp
	}
aV:
	rM = m.G12
	hW = base.B2i32(Y == rM)
cq:
	hX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aW:
	if hW != 0 {
		goto cr
	}
	hZ = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[76])))
	aP = Fn7234(m, rO, c+48, 1)
	a = m.M
	if aP != 0 {
		goto cs
	}
	l = 1
	k = c
	n = 44
	goto b
cp:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if hU <= hV {
		hW = hV
		goto cq
	}
	dv = 0
	bX = dv
	bY = 43
	bZ = dv
	b0 = hU
	b1 = dv
	b2 = Y
	goto q
y:
	dw = 0
	dx = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[36])))
	iX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	tB = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[94])))
	b = Fn7240(m, dw, tA, iX, iX, dw, tB)
	a = m.M
	if b != 0 {
		goto ct
	}
	l = L
	k = c
	n = 80
	goto b
cr:
	iW = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[33])))
	tx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[111])))
	ty = m.G10
	tz = m.Env.PyDict_SetItem(m, tw, tx, ty)
	a = m.M
	if 0 <= tz {
		goto y
	}
	l = L
	k = c
	n = 77
	goto b
cs:
	rP = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[110])))
	by = Fn7235(m, aP, h0)
	a = m.M
	if by == 0 {
		nc = 44
		nd = aP
		goto Y
	}
	h1 = 0
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[33])))
	rS = m.Env.PyDict_SetItem(m, rR, h0, by)
	a = m.M
	if !(h1 <= rS) {
		a0 = 44
		a1 = by
		a2 = h1
		a3 = aP
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h2 {
		goto aX
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h3
	if h3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aX:
	h4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h4 {
		goto aY
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h5
	if h5 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aY:
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[110])))
	bz = Fn7236(m, rU)
	a = m.M
	if bz == 0 {
		l = 1
		k = c
		n = 46
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bz
	D = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if D == 0 {
		nc = 46
		nd = bz
		goto Y
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h6 {
		goto aZ
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h7
	if h7 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aZ:
	h8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = h8 + 1
cu:
	o = Fn7238(m, D)
	a = m.M
	if o == 0 {
		a0 = 46
		a1 = D
		a2 = 0
		a3 = D
		goto m
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h9 {
		goto a0
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ia
	if ia != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	t = 46
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		cN = t
		cO = D
		cP = 0
		cQ = o
		goto w
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[112])))
	rX = m.G11
	rY = m.Env.PyDict_SetItem(m, p, rW, rX)
	a = m.M
	if rY < 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	r = Fn7245(m, o, p)
	a = m.M
	if r == 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[111])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[94])))
	q = Fn7240(m, r, o, ic, ic, p, rZ)
	a = m.M
	if q == 0 {
		f = t
		g = D
		h = 0
		i = r
		e = o
		j = p
		goto a
	}
	if o == D {
		goto cv
	}
	r0 = m.G1
	r1 = m.Env.PyDict_SetItemString(m, q, r0+79956, D)
	a = m.M
	if r1 < 0 {
		f = t
		g = D
		h = q
		i = r
		e = o
		j = p
		goto a
	}
cv:
	id = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < id {
		goto a1
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ie
	if ie != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a1:
	d = m.Env.X_PyDict_NewPresized(m, int32(27))
	a = m.M
	if d == 0 {
		f = t
		g = 0
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ig = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[113])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[114])))
	r4 = m.Env.PyDict_SetItem(m, d, r2, r3)
	a = m.M
	if r4 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ih = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[115])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[116])))
	r7 = m.Env.PyDict_SetItem(m, d, r5, r6)
	a = m.M
	if r7 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ii = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[117])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[116])))
	sa = m.Env.PyDict_SetItem(m, d, r8, r9)
	a = m.M
	if sa < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ij = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[118])))
	sc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[119])))
	sd = m.Env.PyDict_SetItem(m, d, sb, sc)
	a = m.M
	if sd < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ik = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[120])))
	sf = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[121])))
	sg = m.Env.PyDict_SetItem(m, d, se, sf)
	a = m.M
	if sg < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	il = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[122])))
	si = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[116])))
	sj = m.Env.PyDict_SetItem(m, d, sh, si)
	a = m.M
	if sj < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	im = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[123])))
	sl = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[106])))
	sm = m.Env.PyDict_SetItem(m, d, sk, sl)
	a = m.M
	if sm < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	in = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[124])))
	so = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[116])))
	sp = m.Env.PyDict_SetItem(m, d, sn, so)
	a = m.M
	if sp < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	io = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[125])))
	sr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[116])))
	ss = m.Env.PyDict_SetItem(m, d, sq, sr)
	a = m.M
	if ss < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ip = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[126])))
	su = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[116])))
	sv = m.Env.PyDict_SetItem(m, d, st, su)
	a = m.M
	if sv < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iq = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[127])))
	sx = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[116])))
	sy = m.Env.PyDict_SetItem(m, d, sw, sx)
	a = m.M
	if sy < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ir = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[128])))
	sA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[129])))
	sB = m.Env.PyDict_SetItem(m, d, sz, sA)
	a = m.M
	if sB < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	is = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[130])))
	sD = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[116])))
	sE = m.Env.PyDict_SetItem(m, d, sC, sD)
	a = m.M
	if sE < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	it = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[131])))
	sG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[132])))
	sH = m.Env.PyDict_SetItem(m, d, sF, sG)
	a = m.M
	if sH < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iu = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[133])))
	sJ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[116])))
	sK = m.Env.PyDict_SetItem(m, d, sI, sJ)
	a = m.M
	if sK < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iv = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[134])))
	sM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[116])))
	sN = m.Env.PyDict_SetItem(m, d, sL, sM)
	a = m.M
	if sN < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iw = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[135])))
	sP = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[136])))
	sQ = m.Env.PyDict_SetItem(m, d, sO, sP)
	a = m.M
	if sQ < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	ix = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[137])))
	sS = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[138])))
	sT = m.Env.PyDict_SetItem(m, d, sR, sS)
	a = m.M
	if sT < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iy = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[139])))
	sV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[140])))
	sW = m.Env.PyDict_SetItem(m, d, sU, sV)
	a = m.M
	if sW < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iz = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[141])))
	sY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[142])))
	sZ = m.Env.PyDict_SetItem(m, d, sX, sY)
	a = m.M
	if sZ < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iA = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[143])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[144])))
	s2 = m.Env.PyDict_SetItem(m, d, s0, s1)
	a = m.M
	if s2 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iB = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[145])))
	s4 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[146])))
	s5 = m.Env.PyDict_SetItem(m, d, s3, s4)
	a = m.M
	if s5 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iC = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[147])))
	s7 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[148])))
	s8 = m.Env.PyDict_SetItem(m, d, s6, s7)
	a = m.M
	if s8 < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iD = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[149])))
	ta = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[116])))
	tb = m.Env.PyDict_SetItem(m, d, s9, ta)
	a = m.M
	if tb < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iE = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[150])))
	td = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[116])))
	te = m.Env.PyDict_SetItem(m, d, tc, td)
	a = m.M
	if te < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iF = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[151])))
	tg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[152])))
	th = m.Env.PyDict_SetItem(m, d, tf, tg)
	a = m.M
	if th < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iG = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[153])))
	tj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[154])))
	tk = m.Env.PyDict_SetItem(m, d, ti, tj)
	a = m.M
	if tk < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	tm = m.G10
	tn = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[155])))
	if tl != tm {
		goto cw
	}
	to = m.Env.PyDict_SetItem(m, q, iH, d)
	a = m.M
	iI = to
cx:
	if iI < 0 {
		f = t
		g = d
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto a2
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	if iK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[111])))
	aQ = Fn7243(m, r, tr, o, q, p)
	a = m.M
	if aQ != 0 {
		goto cy
	}
	f = t
	g = 0
	h = q
	i = r
	e = o
	j = p
	goto a
cw:
	tp = m.Env.PyObject_SetItem(m, q, iH, d)
	a = m.M
	iI = tp
	goto cx
cy:
	ts = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	iL = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[33])))
	tu = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[111])))
	tv = m.Env.PyDict_SetItem(m, tt, tu, aQ)
	a = m.M
	if tv < 0 {
		f = t
		g = aQ
		h = q
		i = r
		e = o
		j = p
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iM {
		goto a3
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iN
	if iN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a3:
	iO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iO {
		goto a4
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iP
	if iP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto a5
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a5:
	iS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iS {
		goto a6
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iT
	if iT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	iU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto y
ct:
	s = m.Env.X_PyDict_NewPresized(m, int32(29))
	a = m.M
	if s == 0 {
		u = 80
		v = dw
		w = b
		x = 0
		goto c
	}
	iY = 0
	iZ = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[113])))
	tD = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[114])))
	tE = m.Env.PyDict_SetItem(m, s, tC, tD)
	a = m.M
	if tE < iY {
		aZ = iY
		goto n
	}
	i0 = 0
	i1 = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[115])))
	tG = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[116])))
	tH = m.Env.PyDict_SetItem(m, s, tF, tG)
	a = m.M
	if tH < i0 {
		aZ = i0
		goto n
	}
	i2 = 0
	i3 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[156])))
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[116])))
	tK = m.Env.PyDict_SetItem(m, s, tI, tJ)
	a = m.M
	if tK < i2 {
		aZ = i2
		goto n
	}
	i4 = 0
	i5 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[117])))
	tM = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[116])))
	tN = m.Env.PyDict_SetItem(m, s, tL, tM)
	a = m.M
	if tN < i4 {
		aZ = i4
		goto n
	}
	i6 = 0
	i7 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[118])))
	tP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[119])))
	tQ = m.Env.PyDict_SetItem(m, s, tO, tP)
	a = m.M
	if tQ < i6 {
		aZ = i6
		goto n
	}
	i8 = 0
	i9 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[120])))
	tS = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[121])))
	tT = m.Env.PyDict_SetItem(m, s, tR, tS)
	a = m.M
	if tT < i8 {
		aZ = i8
		goto n
	}
	ja = 0
	jb = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[122])))
	tV = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[116])))
	tW = m.Env.PyDict_SetItem(m, s, tU, tV)
	a = m.M
	if tW < ja {
		aZ = ja
		goto n
	}
	jc = 0
	jd = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[123])))
	tY = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[106])))
	tZ = m.Env.PyDict_SetItem(m, s, tX, tY)
	a = m.M
	if tZ < jc {
		A = jc
		goto d
	}
	je = 0
	jf = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[124])))
	t1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[116])))
	t2 = m.Env.PyDict_SetItem(m, s, t0, t1)
	a = m.M
	if t2 < je {
		A = je
		goto d
	}
	jg = 0
	jh = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[125])))
	t4 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[116])))
	t5 = m.Env.PyDict_SetItem(m, s, t3, t4)
	a = m.M
	if t5 < jg {
		A = jg
		goto d
	}
	ji = 0
	jj = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[126])))
	t7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[116])))
	t8 = m.Env.PyDict_SetItem(m, s, t6, t7)
	a = m.M
	if t8 < ji {
		A = ji
		goto d
	}
	jk = 0
	jl = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[127])))
	ua = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[116])))
	ub = m.Env.PyDict_SetItem(m, s, t9, ua)
	a = m.M
	if ub < jk {
		A = jk
		goto d
	}
	jm = 0
	jn = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[128])))
	ud = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[129])))
	ue = m.Env.PyDict_SetItem(m, s, uc, ud)
	a = m.M
	if ue < jm {
		A = jm
		goto d
	}
	jo = 0
	jp = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[130])))
	ug = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[116])))
	uh = m.Env.PyDict_SetItem(m, s, uf, ug)
	a = m.M
	if uh < jo {
		A = jo
		goto d
	}
	jq = 0
	jr = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[131])))
	uj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[132])))
	uk = m.Env.PyDict_SetItem(m, s, ui, uj)
	a = m.M
	if uk < jq {
		A = jq
		goto d
	}
	js = 0
	jt = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[133])))
	um = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[116])))
	un = m.Env.PyDict_SetItem(m, s, ul, um)
	a = m.M
	if un < js {
		A = js
		goto d
	}
	ju = 0
	jv = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[134])))
	up = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[116])))
	uq = m.Env.PyDict_SetItem(m, s, uo, up)
	a = m.M
	if uq < ju {
		A = ju
		goto d
	}
	jw = 0
	jx = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[135])))
	us = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[136])))
	ut = m.Env.PyDict_SetItem(m, s, ur, us)
	a = m.M
	if ut < jw {
		A = jw
		goto d
	}
	jy = 0
	jz = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[137])))
	uv = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[138])))
	uw = m.Env.PyDict_SetItem(m, s, uu, uv)
	a = m.M
	if uw < jy {
		A = jy
		goto d
	}
	jA = 0
	jB = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[139])))
	uy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[140])))
	uz = m.Env.PyDict_SetItem(m, s, ux, uy)
	a = m.M
	if uz < jA {
		A = jA
		goto d
	}
	jC = 0
	jD = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[141])))
	uB = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[157])))
	uC = m.Env.PyDict_SetItem(m, s, uA, uB)
	a = m.M
	if uC < jC {
		A = jC
		goto d
	}
	jE = 0
	jF = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[143])))
	uE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[158])))
	uF = m.Env.PyDict_SetItem(m, s, uD, uE)
	a = m.M
	if uF < jE {
		A = jE
		goto d
	}
	jG = 0
	jH = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[145])))
	uH = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[159])))
	uI = m.Env.PyDict_SetItem(m, s, uG, uH)
	a = m.M
	if uI < jG {
		A = jG
		goto d
	}
	jI = 0
	jJ = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[147])))
	uK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[160])))
	uL = m.Env.PyDict_SetItem(m, s, uJ, uK)
	a = m.M
	if uL < jI {
		A = jI
		goto d
	}
	jK = 0
	jL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[149])))
	uN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[116])))
	uO = m.Env.PyDict_SetItem(m, s, uM, uN)
	a = m.M
	if uO < jK {
		A = jK
		goto d
	}
	jM = 0
	jN = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[150])))
	uQ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[116])))
	uR = m.Env.PyDict_SetItem(m, s, uP, uQ)
	a = m.M
	if uR < jM {
		A = jM
		goto d
	}
	jO = 0
	jP = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[151])))
	uT = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[152])))
	uU = m.Env.PyDict_SetItem(m, s, uS, uT)
	a = m.M
	if uU < jO {
		A = jO
		goto d
	}
	jQ = 0
	jR = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[161])))
	uW = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[116])))
	uX = m.Env.PyDict_SetItem(m, s, uV, uW)
	a = m.M
	if uX < jQ {
		A = jQ
		goto d
	}
	jS = 0
	jT = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[153])))
	uZ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[154])))
	u0 = m.Env.PyDict_SetItem(m, s, uY, uZ)
	a = m.M
	if u0 < jS {
		A = jS
		goto d
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u2 = m.G10
	u3 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[155])))
	if u1 != u2 {
		goto cz
	}
	u4 = m.Env.PyDict_SetItem(m, b, jU, s)
	a = m.M
	jV = u4
cA:
	jW = 0
	if jV < jW {
		A = jW
		goto d
	}
	jX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jX {
		goto a7
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jY
	if jY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a7:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u7 = m.G10
	u8 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[113])))
	if u6 != u7 {
		goto cB
	}
	u9 = m.G5
	va = m.Env.PyDict_SetItem(m, b, jZ, u9)
	a = m.M
	j0 = va
cC:
	j1 = 0
	if j1 <= j0 {
		goto cD
	}
	u = 81
	v = j1
	w = b
	x = 0
	goto c
n:
	u = 80
	v = aZ
	w = b
	x = s
	goto c
s:
	na = 0
	f = co
	g = na
	h = na
	i = cp
	e = b
	j = cq
	goto a
d:
	co = 80
	cp = A
	cq = s
	goto s
cz:
	u5 = m.Env.PyObject_SetItem(m, b, jU, s)
	a = m.M
	jV = u5
	goto cA
cB:
	vb = m.G5
	vc = m.Env.PyObject_SetItem(m, b, jZ, vb)
	a = m.M
	j0 = vc
	goto cC
cD:
	vd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ve = m.G10
	vf = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[115])))
	if vd != ve {
		goto cE
	}
	vg = m.G11
	vh = m.Env.PyDict_SetItem(m, b, j2, vg)
	a = m.M
	j3 = vh
cF:
	j4 = 0
	if j4 <= j3 {
		goto cG
	}
	u = 82
	v = j4
	w = b
	x = 0
	goto c
cE:
	vi = m.G11
	vj = m.Env.PyObject_SetItem(m, b, j2, vi)
	a = m.M
	j3 = vj
	goto cF
cG:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vl = m.G10
	vm = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[156])))
	if vk != vl {
		goto cH
	}
	vn = m.G11
	vo = m.Env.PyDict_SetItem(m, b, j5, vn)
	a = m.M
	j6 = vo
cI:
	j7 = 0
	if j7 <= j6 {
		goto cJ
	}
	u = 83
	v = j7
	w = b
	x = 0
	goto c
cH:
	vp = m.G11
	vq = m.Env.PyObject_SetItem(m, b, j5, vp)
	a = m.M
	j6 = vq
	goto cI
cJ:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vs = m.G10
	vt = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[117])))
	if vr != vs {
		goto cK
	}
	vu = m.G11
	vv = m.Env.PyDict_SetItem(m, b, j8, vu)
	a = m.M
	j9 = vv
cL:
	ka = 0
	if ka <= j9 {
		goto cM
	}
	u = 84
	v = ka
	w = b
	x = 0
	goto c
cK:
	vw = m.G11
	vx = m.Env.PyObject_SetItem(m, b, j8, vw)
	a = m.M
	j9 = vx
	goto cL
cM:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vz = m.G10
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[46])))
	kd = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[118])))
	if vy != vz {
		goto cN
	}
	vA = m.Env.PyDict_SetItem(m, b, kd, kc)
	a = m.M
	ke = vA
cO:
	kf = 0
	if kf <= ke {
		goto cP
	}
	u = 85
	v = kf
	w = b
	x = 0
	goto c
cN:
	vB = m.Env.PyObject_SetItem(m, b, kd, kc)
	a = m.M
	ke = vB
	goto cO
cP:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vD = m.G10
	vE = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[120])))
	if vC != vD {
		goto cQ
	}
	vF = m.G5
	vG = m.Env.PyDict_SetItem(m, b, kg, vF)
	a = m.M
	kh = vG
cR:
	ki = 0
	if ki <= kh {
		goto cS
	}
	u = 86
	v = ki
	w = b
	x = 0
	goto c
cQ:
	vH = m.G5
	vI = m.Env.PyObject_SetItem(m, b, kg, vH)
	a = m.M
	kh = vI
	goto cR
cS:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vK = m.G10
	vL = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[122])))
	if vJ != vK {
		goto cT
	}
	vM = m.G11
	vN = m.Env.PyDict_SetItem(m, b, kj, vM)
	a = m.M
	kk = vN
cU:
	cG = 0
	if cG <= kk {
		goto cV
	}
	u = 87
	v = cG
	w = b
	x = 0
	goto c
cT:
	vO = m.G11
	vP = m.Env.PyObject_SetItem(m, b, kj, vO)
	a = m.M
	kk = vP
	goto cU
cV:
	dy = 88
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[106])))
	al = Fn7236(m, vR)
	a = m.M
	if al == 0 {
		a4 = dy
		a5 = cG
		a6 = b
		goto l
	}
	vS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[108])))
	vT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	km = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if km == 0 {
		goto cW
	}
	vU = m.T0[km].(func(*base.Module, int32, int32) int32)(m, al, kl)
	a = m.M
	am = vU
cX:
	if am == 0 {
		u = dy
		v = cG
		w = b
		x = al
		goto c
	}
	kn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kn {
		goto a8
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ko
	if ko != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a8:
	vW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vX = m.G10
	vY = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[123])))
	if vW != vX {
		goto cY
	}
	vZ = m.Env.PyDict_SetItem(m, b, kp, am)
	a = m.M
	kq = vZ
cZ:
	kr = 0
	if kq < kr {
		af = dy
		ag = am
		ah = kr
		goto h
	}
	ks = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ks {
		goto a9
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kt
	if kt != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v2 = m.G10
	v3 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[124])))
	if v1 != v2 {
		goto c0
	}
	v4 = m.G12
	v5 = m.Env.PyDict_SetItem(m, b, ku, v4)
	a = m.M
	kv = v5
c1:
	kw = 0
	if kw <= kv {
		goto c2
	}
	u = 89
	v = kw
	w = b
	x = 0
	goto c
cW:
	vV = m.Env.PyObject_GetAttr(m, al, kl)
	a = m.M
	am = vV
	goto cX
cY:
	v0 = m.Env.PyObject_SetItem(m, b, kp, am)
	a = m.M
	kq = v0
	goto cZ
h:
	m9 = 0
	f = af
	g = m9
	h = m9
	i = ag
	e = b
	j = ah
	goto a
c0:
	v6 = m.G12
	v7 = m.Env.PyObject_SetItem(m, b, ku, v6)
	a = m.M
	kv = v7
	goto c1
c2:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v9 = m.G10
	wa = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[125])))
	if v8 != v9 {
		goto c3
	}
	wb = m.G11
	wc = m.Env.PyDict_SetItem(m, b, kx, wb)
	a = m.M
	ky = wc
c4:
	kz = 0
	if kz <= ky {
		goto c5
	}
	u = 90
	v = kz
	w = b
	x = 0
	goto c
c3:
	wd = m.G11
	we = m.Env.PyObject_SetItem(m, b, kx, wd)
	a = m.M
	ky = we
	goto c4
c5:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wg = m.G10
	wh = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[126])))
	if wf != wg {
		goto c6
	}
	wi = m.G11
	wj = m.Env.PyDict_SetItem(m, b, kA, wi)
	a = m.M
	kB = wj
c7:
	kC = 0
	if kC <= kB {
		goto c8
	}
	u = 91
	v = kC
	w = b
	x = 0
	goto c
c6:
	wk = m.G11
	wl = m.Env.PyObject_SetItem(m, b, kA, wk)
	a = m.M
	kB = wl
	goto c7
c8:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wn = m.G10
	wo = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[127])))
	if wm != wn {
		goto c9
	}
	wp = m.G11
	wq = m.Env.PyDict_SetItem(m, b, kD, wp)
	a = m.M
	kE = wq
da:
	dz = 0
	if dz <= kE {
		goto db
	}
	u = 92
	v = dz
	w = b
	x = 0
	goto c
c9:
	wr = m.G11
	ws = m.Env.PyObject_SetItem(m, b, kD, wr)
	a = m.M
	kE = ws
	goto da
db:
	kF = 93
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		a4 = kF
		a5 = dz
		a6 = b
		goto l
	}
	wt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wu = m.G10
	wv = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[128])))
	if wt != wu {
		goto dc
	}
	ww = m.Env.PyDict_SetItem(m, b, kG, aR)
	a = m.M
	kH = ww
dd:
	kI = 0
	if kH < kI {
		af = kF
		ag = aR
		ah = kI
		goto h
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kJ {
		goto ba
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kK
	if kK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ba:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wz = m.G10
	wA = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[130])))
	if wy != wz {
		goto de
	}
	wB = m.G11
	wC = m.Env.PyDict_SetItem(m, b, kL, wB)
	a = m.M
	kM = wC
df:
	dA = 0
	if dA <= kM {
		goto dg
	}
	u = 94
	v = dA
	w = b
	x = 0
	goto c
dc:
	wx = m.Env.PyObject_SetItem(m, b, kG, aR)
	a = m.M
	kH = wx
	goto dd
de:
	wD = m.G11
	wE = m.Env.PyObject_SetItem(m, b, kL, wD)
	a = m.M
	kM = wE
	goto df
dg:
	kN = 95
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		a4 = kN
		a5 = dA
		a6 = b
		goto l
	}
	wF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wG = m.G10
	wH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[131])))
	if wF != wG {
		goto dh
	}
	wI = m.Env.PyDict_SetItem(m, b, kO, aS)
	a = m.M
	kP = wI
di:
	kQ = 0
	if kP < kQ {
		af = kN
		ag = aS
		ah = kQ
		goto h
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kR {
		goto bb
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kS
	if kS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bb:
	wK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wL = m.G10
	wM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[133])))
	if wK != wL {
		goto dj
	}
	wN = m.G11
	wO = m.Env.PyDict_SetItem(m, b, kT, wN)
	a = m.M
	kU = wO
dk:
	kV = 0
	if kV <= kU {
		goto dl
	}
	u = 96
	v = kV
	w = b
	x = 0
	goto c
dh:
	wJ = m.Env.PyObject_SetItem(m, b, kO, aS)
	a = m.M
	kP = wJ
	goto di
dj:
	wP = m.G11
	wQ = m.Env.PyObject_SetItem(m, b, kT, wP)
	a = m.M
	kU = wQ
	goto dk
dl:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wS = m.G10
	wT = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[134])))
	if wR != wS {
		goto dm
	}
	wU = m.G11
	wV = m.Env.PyDict_SetItem(m, b, kW, wU)
	a = m.M
	kX = wV
dn:
	dB = 0
	if dB <= kX {
		goto do
	}
	u = 97
	v = dB
	w = b
	x = 0
	goto c
dm:
	wW = m.G11
	wX = m.Env.PyObject_SetItem(m, b, kW, wW)
	a = m.M
	kX = wX
	goto dn
do:
	kY = 98
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[80])))
	aT = Fn7236(m, wZ)
	a = m.M
	if aT == 0 {
		a4 = kY
		a5 = dB
		a6 = b
		goto l
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w1 = m.G10
	w2 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[135])))
	if w0 != w1 {
		goto dp
	}
	w3 = m.Env.PyDict_SetItem(m, b, kZ, aT)
	a = m.M
	k0 = w3
dq:
	k1 = 0
	if k0 < k1 {
		af = kY
		ag = aT
		ah = k1
		goto h
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k2 {
		goto bc
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k3
	if k3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w6 = m.G10
	w7 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[137])))
	if w5 != w6 {
		goto dr
	}
	w8 = m.G5
	w9 = m.Env.PyDict_SetItem(m, b, k4, w8)
	a = m.M
	k5 = w9
ds:
	k6 = 0
	if k6 <= k5 {
		goto dt
	}
	u = 99
	v = k6
	w = b
	x = 0
	goto c
dp:
	w4 = m.Env.PyObject_SetItem(m, b, kZ, aT)
	a = m.M
	k0 = w4
	goto dq
dr:
	xa = m.G5
	xb = m.Env.PyObject_SetItem(m, b, k4, xa)
	a = m.M
	k5 = xb
	goto ds
dt:
	xc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xd = m.G10
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[36])))
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[139])))
	if xc != xd {
		goto du
	}
	xe = m.Env.PyDict_SetItem(m, b, k9, k8)
	a = m.M
	la = xe
dv:
	dC = 0
	if dC <= la {
		goto dw
	}
	u = 100
	v = dC
	w = b
	x = 0
	goto c
du:
	xf = m.Env.PyObject_SetItem(m, b, k9, k8)
	a = m.M
	la = xf
	goto dv
dw:
	lb = 101
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		a4 = lb
		a5 = dC
		a6 = b
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xh = m.G10
	xi = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[141])))
	if xg != xh {
		goto dx
	}
	xj = m.Env.PyDict_SetItem(m, b, lc, aU)
	a = m.M
	ld = xj
dy:
	le = 0
	if ld < le {
		af = lb
		ag = aU
		ah = le
		goto h
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	dD = 0
	dE = 102
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[63])))
	an = Fn7236(m, xm)
	a = m.M
	if an == dD {
		aw = dE
		ax = b
		ay = dD
		goto j
	}
	xn = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[162])))
	xo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	li = *(*int32)(unsafe.Add(a, uint32(xo)+72))
	if li == 0 {
		goto dz
	}
	xp = m.T0[li].(func(*base.Module, int32, int32) int32)(m, an, lh)
	a = m.M
	ao = xp
dA:
	if ao == 0 {
		co = dE
		cp = an
		cq = dD
		goto s
	}
	lj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lj {
		goto be
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lk
	if lk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xs = m.G10
	xt = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[143])))
	if xr != xs {
		goto dB
	}
	xu = m.Env.PyDict_SetItem(m, b, ll, ao)
	a = m.M
	lm = xu
dC:
	ln = 0
	if ln <= lm {
		goto dD
	}
	lo = 0
	f = dE
	g = lo
	h = lo
	i = ln
	e = b
	j = ao
	goto a
dx:
	xk = m.Env.PyObject_SetItem(m, b, lc, aU)
	a = m.M
	ld = xk
	goto dy
z:
	m8 = 0
	f = cI
	g = cJ
	h = m8
	i = cK
	e = b
	j = m8
	goto a
j:
	u = aw
	v = 0
	w = ax
	x = ay
	goto c
dz:
	xq = m.Env.PyObject_GetAttr(m, an, lh)
	a = m.M
	ao = xq
	goto dA
dB:
	xv = m.Env.PyObject_SetItem(m, b, ll, ao)
	a = m.M
	lm = xv
	goto dC
dD:
	lp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lp {
		goto bf
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lq
	if lq != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bf:
	lr = 0
	dF = 103
	xw = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[63])))
	ap = Fn7236(m, xx)
	a = m.M
	if ap == 0 {
		nn = dF
		no = 0
		np = lr
		nq = b
		goto U
	}
	xy = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[163])))
	xz = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(xz)+72))
	if lt == 0 {
		goto dE
	}
	xA = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, ap, ls)
	a = m.M
	aq = xA
dF:
	if aq == 0 {
		co = dF
		cp = lr
		cq = ap
		goto s
	}
	lu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lu {
		goto bg
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lv
	if lv != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bg:
	xC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xD = m.G10
	xE = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[145])))
	if xC != xD {
		goto dG
	}
	xF = m.Env.PyDict_SetItem(m, b, lw, aq)
	a = m.M
	lx = xF
dH:
	ly = 0
	if ly <= lx {
		goto dI
	}
	lz = 0
	f = dF
	g = lz
	h = lz
	i = aq
	e = b
	j = ly
	goto a
dE:
	xB = m.Env.PyObject_GetAttr(m, ap, ls)
	a = m.M
	aq = xB
	goto dF
dG:
	xG = m.Env.PyObject_SetItem(m, b, lw, aq)
	a = m.M
	lx = xG
	goto dH
dI:
	lA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lA {
		goto bh
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lB
	if lB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bh:
	lC = 104
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		S = lC
		T = b
		goto e
	}
	xH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xI = m.G10
	xJ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[147])))
	if xH != xI {
		goto dJ
	}
	xK = m.Env.PyDict_SetItem(m, b, lD, aV)
	a = m.M
	lE = xK
dK:
	lF = 0
	if lE < lF {
		af = lC
		ag = aV
		ah = lF
		goto h
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lG {
		goto bi
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lH
	if lH != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bi:
	xM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xN = m.G10
	xO = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[149])))
	if xM != xN {
		goto dL
	}
	xP = m.G11
	xQ = m.Env.PyDict_SetItem(m, b, lI, xP)
	a = m.M
	lJ = xQ
dM:
	lK = 0
	if lK <= lJ {
		goto dN
	}
	u = 105
	v = lK
	w = b
	x = 0
	goto c
dJ:
	xL = m.Env.PyObject_SetItem(m, b, lD, aV)
	a = m.M
	lE = xL
	goto dK
dL:
	xR = m.G11
	xS = m.Env.PyObject_SetItem(m, b, lI, xR)
	a = m.M
	lJ = xS
	goto dM
dN:
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G10
	xV = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[150])))
	if xT != xU {
		goto dO
	}
	xW = m.G12
	xX = m.Env.PyDict_SetItem(m, b, lL, xW)
	a = m.M
	lM = xX
dP:
	lN = 0
	if lN <= lM {
		goto dQ
	}
	u = 106
	v = lN
	w = b
	x = 0
	goto c
dO:
	xY = m.G12
	xZ = m.Env.PyObject_SetItem(m, b, lL, xY)
	a = m.M
	lM = xZ
	goto dP
dQ:
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x1 = m.G10
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[164])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[151])))
	if x0 != x1 {
		goto dR
	}
	x2 = m.Env.PyDict_SetItem(m, b, lQ, lP)
	a = m.M
	lR = x2
dS:
	lS = 0
	if lS <= lR {
		goto dT
	}
	u = 110
	v = lS
	w = b
	x = 0
	goto c
dR:
	x3 = m.Env.PyObject_SetItem(m, b, lQ, lP)
	a = m.M
	lR = x3
	goto dS
dT:
	x4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x5 = m.G10
	x6 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[161])))
	if x4 != x5 {
		goto dU
	}
	x7 = m.G11
	x8 = m.Env.PyDict_SetItem(m, b, lT, x7)
	a = m.M
	lU = x8
dV:
	lV = 0
	if lV <= lU {
		goto dW
	}
	u = 113
	v = lV
	w = b
	x = 0
	goto c
dU:
	x9 = m.G11
	ya = m.Env.PyObject_SetItem(m, b, lT, x9)
	a = m.M
	lU = ya
	goto dV
dW:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G10
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[165])))
	lY = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[153])))
	if yb != yc {
		goto dX
	}
	yd = m.Env.PyDict_SetItem(m, b, lY, lX)
	a = m.M
	lZ = yd
dY:
	dG = 0
	if dG <= lZ {
		goto dZ
	}
	u = 115
	v = dG
	w = b
	x = 0
	goto c
dX:
	ye = m.Env.PyObject_SetItem(m, b, lY, lX)
	a = m.M
	lZ = ye
	goto dY
dZ:
	bA = 117
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		a4 = bA
		a5 = dG
		a6 = b
		goto l
	}
	l1 = 0
	l2 = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[166])))
	yg = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[167])))
	yh = m.Env.PyDict_SetItem(m, O, yf, yg)
	a = m.M
	if yh < l1 {
		co = bA
		cp = O
		cq = l1
		goto s
	}
	dH = 0
	l3 = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[97])))
	yj = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[96])))
	yk = m.Env.PyDict_SetItem(m, O, yi, yj)
	a = m.M
	if yk < dH {
		cI = bA
		cJ = dH
		cK = O
		goto z
	}
	cd = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[168])))
	ym = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[94])))
	yn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	yo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[169])))
	ar = Fn7241(m, cd+749328, 2, yl, ym, yn, yo)
	a = m.M
	if ar == 0 {
		cI = bA
		cJ = dH
		cK = O
		goto z
	}
	yp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = O
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce + 1
	if ce == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	aW = Fn7246(m, ar)
	a = m.M
	if aW == 0 {
		aw = bA
		ax = b
		ay = ar
		goto j
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < l4 {
		goto bj
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = l5
	if l5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	yq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yr = m.G10
	ys = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[170])))
	if yq != yr {
		goto d0
	}
	yt = m.Env.PyDict_SetItem(m, b, l6, aW)
	a = m.M
	l7 = yt
d1:
	l8 = 0
	if l7 < l8 {
		af = bA
		ag = aW
		ah = l8
		goto h
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < l9 {
		goto bk
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ma
	if ma != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bk:
	bB = 142
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		S = bB
		T = b
		goto e
	}
	mb = 0
	mc = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[171])))
	yw = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[172])))
	yx = m.Env.PyDict_SetItem(m, P, yv, yw)
	a = m.M
	if yx < mb {
		co = bB
		cp = P
		cq = mb
		goto s
	}
	dI = 0
	md = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[97])))
	yz = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[98])))
	yA = m.Env.PyDict_SetItem(m, P, yy, yz)
	a = m.M
	if yA < dI {
		cI = bB
		cJ = dI
		cK = P
		goto z
	}
	cf = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[173])))
	yC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[94])))
	yD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	yE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[174])))
	as = Fn7241(m, cf+749344, 2, yB, yC, yD, yE)
	a = m.M
	if as == 0 {
		cI = bB
		cJ = dI
		cK = P
		goto z
	}
	yF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = P
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
	if cg == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	if cg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	aX = Fn7246(m, as)
	a = m.M
	if aX == 0 {
		aw = bB
		ax = b
		ay = as
		goto j
	}
	me = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < me {
		goto bl
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mf
	if mf != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	yG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yH = m.G10
	yI = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[175])))
	if yG != yH {
		goto d2
	}
	yJ = m.Env.PyDict_SetItem(m, b, mg, aX)
	a = m.M
	mh = yJ
d3:
	mi = 0
	if mh < mi {
		af = bB
		ag = aX
		ah = mi
		goto h
	}
	mj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mj {
		goto bm
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mk
	if mk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	ml = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[36])))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[91])))
	mm = 0
	yN = m.G8
	aY = Fn7243(m, yN, yM, yL, b, mm)
	a = m.M
	if aY != 0 {
		goto d4
	}
	u = 80
	v = 0
	w = b
	x = mm
	goto c
d0:
	yu = m.Env.PyObject_SetItem(m, b, l6, aW)
	a = m.M
	l7 = yu
	goto d1
d2:
	yK = m.Env.PyObject_SetItem(m, b, mg, aX)
	a = m.M
	mh = yK
	goto d3
d4:
	yO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	mn = 0
	mo = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[33])))
	yQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[91])))
	yR = m.Env.PyDict_SetItem(m, yP, yQ, aY)
	a = m.M
	if !(mn <= yR) {
		af = 80
		ag = aY
		ah = mn
		goto h
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mp {
		goto bn
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mq
	if mq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bn:
	mr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < mr {
		goto bo
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ms
	if ms != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bo:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		l = L
		k = c
		n = 150
		goto b
	}
	mt = 0
	dJ = 150
	mu = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[176])))
	yT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[177])))
	yU = m.Env.PyDict_SetItem(m, Q, yS, yT)
	a = m.M
	if yU < mt {
		aw = dJ
		ax = Q
		ay = mt
		goto j
	}
	mv = 0
	mw = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[97])))
	yW = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[178])))
	yX = m.Env.PyDict_SetItem(m, Q, yV, yW)
	a = m.M
	if yX < mv {
		aw = dJ
		ax = Q
		ay = mv
		goto j
	}
	dK = 0
	ch = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[179])))
	yZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[94])))
	y0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[33])))
	y1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[180])))
	at = Fn7241(m, ch+749360, dK, yY, yZ, y0, y1)
	a = m.M
	if at == dK {
		m5 = dJ
		m6 = Q
		m7 = dK
		goto bp
	}
	y2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = Q
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci + 1
	if ci == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ci
	if ci != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	mx = 0
	my = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[33])))
	y4 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[179])))
	y5 = m.Env.PyDict_SetItem(m, y3, y4, at)
	a = m.M
	if mx <= y5 {
		goto d5
	}
	dN = 150
	dO = mx
	dP = at
bq:
	m1 = dN
	m2 = dO
	m3 = dP
	m4 = 0
d6:
	dQ = 0
	bQ = dQ
	bR = m1
	bS = dQ
	bT = m2
	bU = m3
	bV = m4
	bW = dQ
	goto v
bp:
	dR = 0
	f = m5
	g = dR
	h = dR
	i = dR
	e = m6
	j = m7
	goto a
d5:
	mz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < mz {
		goto br
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mA
	if mA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		l = L
		k = c
		n = 169
		goto b
	}
	mB = 0
	mC = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[181])))
	y7 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[182])))
	y8 = m.Env.PyDict_SetItem(m, R, y6, y7)
	a = m.M
	if y8 < mB {
		cn = mB
		goto t
	}
	mD = 0
	mE = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[183])))
	za = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[182])))
	zb = m.Env.PyDict_SetItem(m, R, y9, za)
	a = m.M
	if zb < mD {
		cn = mD
		goto t
	}
	mF = 0
	mG = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[184])))
	zd = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[67])))
	ze = m.Env.PyDict_SetItem(m, R, zc, zd)
	a = m.M
	if ze < mF {
		cn = mF
		goto t
	}
	mH = 0
	mI = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[97])))
	zg = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[182])))
	zh = m.Env.PyDict_SetItem(m, R, zf, zg)
	a = m.M
	if zh < mH {
		cn = mH
		goto t
	}
	dL = 0
	cj = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[185])))
	zj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94])))
	zk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[33])))
	zl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[186])))
	au = Fn7241(m, cj+749376, dL, zi, zj, zk, zl)
	a = m.M
	if au == dL {
		cn = dL
		goto t
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = R
	ck = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ck {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ck + 1
	if ck == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	mJ = 0
	mK = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[33])))
	zo = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[185])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, au)
	a = m.M
	if mJ <= zp {
		goto d7
	}
	u = 169
	v = mJ
	w = au
	x = 0
	goto c
t:
	m1 = 169
	m2 = 0
	m3 = R
	m4 = cn
	goto d6
d7:
	mL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mL {
		goto bs
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mM
	if mM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		l = L
		k = c
		n = 186
		goto b
	}
	mN = 0
	cH = 186
	mO = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[176])))
	zr = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[178])))
	zs = m.Env.PyDict_SetItem(m, J, zq, zr)
	a = m.M
	if zs < mN {
		aw = cH
		ax = J
		ay = mN
		goto j
	}
	mP = 0
	mQ = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[187])))
	zu = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[167])))
	zv = m.Env.PyDict_SetItem(m, J, zt, zu)
	a = m.M
	if zv < mP {
		aw = cH
		ax = J
		ay = mP
		goto j
	}
	mR = 0
	mS = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[97])))
	zx = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[98])))
	zy = m.Env.PyDict_SetItem(m, J, zw, zx)
	a = m.M
	if zy < mR {
		aw = cH
		ax = J
		ay = mR
		goto j
	}
	dM = 0
	cl = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[188])))
	zA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[94])))
	zB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[33])))
	zC = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[189])))
	av = Fn7241(m, cl+749392, dM, zz, zA, zB, zC)
	a = m.M
	if av == dM {
		m5 = cH
		m6 = J
		m7 = dM
		goto bp
	}
	zD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = J
	cm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cm {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cm + 1
	if cm == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	mT = 0
	mU = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[33])))
	zF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[188])))
	zG = m.Env.PyDict_SetItem(m, zE, zF, av)
	a = m.M
	if !(mT <= zG) {
		dN = 186
		dO = mT
		dP = av
		goto bq
	}
	mV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < mV {
		goto bt
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = mW
	if mW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bt:
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		goto f
	}
	mX = 0
	mY = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[33])))
	zI = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[190])))
	zJ = m.Env.PyDict_SetItem(m, zH, zI, bC)
	a = m.M
	if !(mX <= zJ) {
		dN = 1
		dO = mX
		dP = bC
		goto bq
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mZ {
		ai = c
		goto i
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = m0
	if m0 != 0 {
		ai = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	ai = c
	goto i
by:
	zR = m.Env.PyErr_Occurred(m)
	a = m.M
	if zR != 0 {
		ai = k
		goto i
	}
	zS = m.G1
	zT = m.G3
	zU = *(*int32)(unsafe.Add(a, uint32(zT)))
	m.Env.PyErr_SetString(m, zU, zS+44849)
	a = m.M
	ai = k
	goto i
bA:
	nU = 0
	goto bB
}
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, x3, b, lR, x4, x5, du, o, x6, x7, e, iU, fk, lS, lT, c int32
	var ac, iV, d, ai, x8, lU, x9, lV, ya, yb, i, lW, yc, iW, yd, fl int32
	var lX, lY, ye, yf, yg, lZ, bB, l7, bC, l8, l9, ma, mb, yh, iX, yi int32
	var fm, mc, md, yj, yk, yl, me, bD, mf, mg, mh, mi, mj, ym, iY, yn int32
	var fn, mk, ml, yo, yp, yq, mm, bE, mn, mo, mp, mq, yr, ys, dv, mr int32
	var ms, mt, mu, yt, yu, dw, mv, mw, mx, my, yv, yw, dx, mz, mA, mB int32
	var mC, yx, yy, dy, mD, mE, mF, mG, mH, mI, yz, mJ, yA, mK, yB, mL int32
	var mM, mN, yC, iZ, yD, fo, mO, mP, yE, yF, yG, mQ, a0, yH, yI, i0 int32
	var i1, mR, mS, mT, mU, mV, mW, dz, bF, yJ, bG, mX, l, mY, mZ, m0 int32
	var m1, m2, m3, m4, m5, m6, af, m7, yK, yL, m8, m9, gQ, na, yM, i2 int32
	var gR, nb, yN, nc, i3, nd, ne, fp, yO, yP, yQ, yR, i4, nf, ng, nh int32
	var yS, yT, yU, gS, ni, gT, nj, i5, nk, nl, nm, i6, nn, fq, fr, fs int32
	var no, np, aA, nq, nr, yV, yW, gU, dA, ns, yX, dB, yY, ft, nt, yZ int32
	var y0, nu, nv, nw, nx, ny, nz, aK, aL, aM, y1, gV, nA, nB, y2, gW int32
	var nC, nD, a1, nE, nF, y3, y4, y5, nG, y6, y7, y8, y9, nH, za, nI int32
	var zb, zc, aG, nJ, zd, ze, dC, nK, nL, nM, nN, zf, zg, dD, nO, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, zh, zi, zj, zk, nX, nY, aT, zl, bd int32
	var nZ, zm, zn, dE, n0, n1, n2, n3, n4, n5, ag, n6, n7, zo, zp, zq int32
	var i7, zr, zs, aU, zt, zu, dF, aN, zv, n8, zw, n9, zx, zy, dG, ap int32
	var zz, zA, i8, i9, oa, ob, oc, od, oe, ja, of, fu, aj, og, oh, oi int32
	var oj, ok, ol, om, on, aV, zB, oo, zC, op, zD, zE, bH, a2, zF, zG int32
	var ah, ak, oq, or, zH, zI, be, a3, zJ, zK, jb, jc, os, ot, ou, ov int32
	var dH, ow, ox, gX, zL, bI, oy, p, oz, oA, oB, oC, oD, oE, oF, aB int32
	var oG, zM, zN, oH, oI, gY, oJ, zO, jd, gZ, oK, zP, oL, je, oM, oN int32
	var fv, zQ, zR, zS, zT, jf, oO, oP, oQ, zU, zV, zW, g0, oR, g1, oS int32
	var jg, oT, oU, oV, jh, oW, fw, fx, fy, oX, oY, aC, oZ, o0, zX, zY int32
	var g2, dI, o1, zZ, dJ, z0, fz, o2, z1, z2, aO, o3, o4, o5, o6, o7 int32
	var o8, al, a4, a5, ji, z3, g3, o9, pa, z4, g4, pb, pc, z5, z6, z7 int32
	var z8, pd, pe, z9, pf, Aa, pg, Ab, Ac, bf, Ad, Ae, dK, ph, pi, pj int32
	var pk, pl, pm, Af, pn, Ag, po, Ah, Ai, bg, pp, Aj, Ak, dL, g5, pq int32
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, Al, pB, Am, pC, An, Ao int32
	var bJ, pD, pE, pF, jj, h, Ap, Aq, aH, g6, g7, Ar, As, bK, fA, At int32
	var Au, dM, aI, dN, aq, pG, pH, pI, pJ, Av, pK, Aw, pL, Ax, Ay, dO int32
	var am, Az, AA, jk, jl, pM, pN, pO, pP, fB, pQ, jm, pR, j, pS, pT int32
	var pU, pV, pW, pX, jn, pY, AB, AC, pZ, p0, p1, g8, dP, AD, p2, bL int32
	var AE, AF, AG, p3, AH, p4, AI, AJ, aD, jo, AK, AL, dQ, p5, p6, p7 int32
	var p8, AM, AN, dR, p9, qa, qb, qc, qd, qe, AO, qf, AP, qg, AQ, AR int32
	var bM, fC, qh, qi, qj, AS, AT, qk, ql, an, qm, qn, qo, qp, qq, AU int32
	var AV, bh, AW, AX, jp, jq, qr, qs, qt, qu, fD, bN, qv, qw, AY, bO int32
	var qx, n, qy, qz, qA, qB, jr, qC, AZ, A0, qD, qE, g9, qF, A1, js int32
	var ha, qG, A2, qH, jt, qI, qJ, fE, A3, A4, A5, A6, ju, qK, qL, qM int32
	var A7, A8, A9, hb, qN, hc, qO, jv, qP, jw, qQ, qR, qS, fF, fG, fH int32
	var qT, qU, aE, qV, qW, Ba, Bb, hd, dS, qX, Bc, dT, Bd, fI, qY, Be int32
	var Bf, ar, qZ, q0, q1, q2, q3, q4, a6, bi, a7, Bg, he, q5, q6, Bh int32
	var hf, q7, bP, q8, ad, q9, g, ra, aP, jx, jy, jz, rb, rc, Bi, Bj int32
	var Bk, Bl, Bm, ao, rd, re, aQ, hg, jA, ae, hh, q, bQ, r, as, s int32
	var Bn, Bo, rf, Bp, jB, rg, jC, rh, ri, jD, jE, rj, rk, Bq, Br, Bs int32
	var rl, rm, rn, fJ, Bt, ro, Bu, rp, Bv, Bw, bj, Bx, By, dU, rq, rr int32
	var rs, rt, ru, rv, Bz, BA, hi, rw, rx, ry, fK, rz, rA, BB, BC, BD int32
	var rB, BE, BF, BG, aJ, bR, rC, rD, bS, dV, rE, BH, rF, BI, BJ, BK int32
	var fL, rG, hj, rH, bk, aW, jF, jG, rI, BL, BM, BN, dW, rJ, BO, BP int32
	var BQ, rK, rL, dX, rM, BR, BS, BT, rN, rO, rP, BU, BV, BW, bT, dY int32
	var jH, jI, jJ, jK, fM, jL, jM, fN, rQ, fO, fP, rR, rS, rT, rU, rV int32
	var rW, rX, rY, rZ, a8, BX, BY, bl, jN, BZ, B0, jO, jP, r0, r1, r2 int32
	var r3, r4, hk, r5, dZ, B1, bU, r6, t, r7, r8, r9, sa, sb, sc, sd int32
	var bV, se, B2, B3, sf, sg, hl, sh, B4, jQ, hm, si, B5, sj, jR, sk int32
	var sl, fQ, B6, B7, B8, B9, jS, sm, sn, so, Ca, Cb, Cc, hn, sp, ho int32
	var sq, jT, sr, jU, ss, st, su, fR, fS, fT, sv, sw, aF, sx, sy, Cd int32
	var Ce, hp, d0, sz, Cf, d1, Cg, fU, sA, Ch, Ci, sB, sC, sD, sE, sF int32
	var sG, bW, bX, bY, Cj, hq, sH, sI, Ck, hr, sJ, sK, Cl, jV, bm, sL int32
	var sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1 int32
	var s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th int32
	var ti, jW, jX, jY, tj, tk, Cm, Cn, Co, Cp, Cq, bn, jZ, j0, fV, tl int32
	var tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB int32
	var tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR int32
	var tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, bZ, t2, hs, ht, hu, bo int32
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, d2, t3, bp, j1, t4 int32
	var Cr, Cs, bq, Ct, t5, Cu, t6, Cv, Cw, a9, t7, t8, Cx, Cy, j2, j3 int32
	var t9, ua, ub, uc, ud, fW, j4, ue, d3, uf, ug, j5, Cz, ba, uh, ui int32
	var uj, CA, CB, CC, uk, ul, CD, CE, CF, CG, um, un, uo, up, CH, CI int32
	var CJ, b0, uq, j6, j7, j8, b1, fX, fY, ur, us, ut, b2, j9, ka, kb int32
	var uu, uv, CK, CL, CM, CN, CO, aR, kc, kd, br, uw, ux, uy, uz, uA int32
	var uB, uC, uD, uE, uF, uG, uH, uI, ke, kf, kg, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, kr, ks, kt, bb, u, v, w, x, k, y, z int32
	var A, B, C, D, E, F, CP, uJ, CQ, uK, CR, CS, bs, uL, CT, uM int32
	var CU, uN, CV, CW, b3, uO, uP, uQ, uR, uS, uT, uU, uV, CX, uW, CY int32
	var uX, CZ, C0, bt, uY, uZ, C1, C2, d4, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, u9, C3, hG, C4, va, C5, C6, ku, vb, C7, vc, C8, C9, kv int32
	var vd, aX, Da, Db, at, Dc, Dd, De, Df, ve, vf, vg, Dg, Dh, bu, Di int32
	var Dj, kw, kx, vh, vi, vj, vk, fZ, vl, ky, vm, hH, vn, vo, vp, vq int32
	var d5, d6, f0, vr, vs, vt, vu, vv, vw, bc, kz, aS, hI, hJ, hK, hL int32
	var hM, hN, b4, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ int32
	var d7, kA, kB, kC, vK, vL, Dk, Dl, Dm, Dn, Do, au, aY, aZ, vM, vN int32
	var vO, vP, vQ, d8, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, d9, bv int32
	var bw, bx, by, hO, vR, vS, vT, vU, vV, vW, vX, vY, bz, av, aw, ax int32
	var ay, az, hP, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, wb int32
	var wc, wd, we, wf, wg, wh, wi, wj, gb, wk, wl, wm, wn, wo, wp, wq int32
	var wr, ws, wt, wu, wv, ww, wx, wy, wz, kD, kE, kF, kG, kH, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, wA, wB, wC, wD int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ, wR, wS, lc int32
	var ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, wT, ea, eb, ec, ed, bA, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, wU, wV, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, wW int32
	var wX, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, wY int32
	var wZ, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, w0, w1, gc int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, iu, iv, iw, ix, iy, w2, w3, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, iz int32
	var w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi, xj int32
	var xk, xl, xm, xn, xo, xp, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, G int32
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, xq, gy, gz, gA, gB, gC, gD, xr, xs, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, xt, xu, xv, xw, xx, xy, xz int32
	var xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP int32
	var xQ, xR, xS, xT, xU, xV, xW, xX, xY, xZ, x0, x1, x2 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = yR, yU, zT, zW, A6, A9, Bm, B9, Cc, Cq, CO, Do
	f = 0
	x3 = m.G0
	b = x3 - 224
	m.G0 = b
	lR = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x4
	x5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[192])))
	du = Fn9220(m, x5, b+192, 1)
	a = m.M
	if du != 0 {
		goto cG
	}
	o = 0
	G = o
	H = o
	I = o
	J = o
	K = o
	L = o
	N = b
	O = f
	P = 448
	Q = o
	R = o
	S = o
	T = o
	U = o
	V = o
	W = o
	X = o
	Y = o
	Z = o
	aa = o
	ab = o
a:
	xq = m.G1
	Fn9234(m, xq+68227, P, xq+2736)
	a = m.M
	gy = G
	gz = H
	gA = I
	gB = J
	gC = K
	gD = L
	xr = N
	xs = O
	gE = Q
	gF = R
	gG = S
	gH = T
	gI = U
	gJ = V
	gK = W
	gL = X
	gM = Y
	gN = Z
	gO = aa
	gP = ab
cH:
	if gP == 0 {
		goto A
	}
	xt = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < xt {
		goto A
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = xu
	if xu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
A:
	if gO == 0 {
		goto B
	}
	xv = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < xv {
		goto B
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = xw
	if xw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
B:
	if gN == 0 {
		goto C
	}
	xx = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < xx {
		goto C
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = xy
	if xy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
C:
	if gD == 0 {
		goto D
	}
	xz = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < xz {
		goto D
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = xA
	if xA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
D:
	if gA == 0 {
		goto E
	}
	xB = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < xB {
		goto E
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = xC
	if xC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
E:
	if gy == 0 {
		goto F
	}
	xD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < xD {
		goto F
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = xE
	if xE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
F:
	if gz == 0 {
		goto G
	}
	xF = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xF {
		goto G
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xG
	if xG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
G:
	if gM == 0 {
		goto H
	}
	xH = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < xH {
		goto H
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = xI
	if xI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
H:
	if gL == 0 {
		goto I
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < xJ {
		goto I
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = xK
	if xK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
I:
	if gK == 0 {
		goto J
	}
	xL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < xL {
		goto J
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = xM
	if xM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
J:
	if gJ == 0 {
		goto K
	}
	xN = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < xN {
		goto K
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = xO
	if xO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
K:
	if gB == 0 {
		goto L
	}
	xP = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < xP {
		goto L
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = xQ
	if xQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
L:
	if gI == 0 {
		goto M
	}
	xR = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < xR {
		goto M
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = xS
	if xS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
M:
	if gH == 0 {
		goto N
	}
	xT = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < xT {
		goto N
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = xU
	if xU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
N:
	if gG == 0 {
		goto O
	}
	xV = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < xV {
		goto O
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = xW
	if xW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
O:
	if gF == 0 {
		goto P
	}
	xX = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < xX {
		goto P
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = xY
	if xY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
P:
	if gC == 0 {
		goto Q
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < xZ {
		goto Q
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = x0
	if x0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
Q:
	if gE == 0 {
		goto R
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < x1 {
		goto R
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = x2
	if x2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
R:
	m.G0 = xr + 224
	return xs
cG:
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[191])))
	e = Fn9221(m, du, x7)
	a = m.M
	if e != 0 {
		goto cI
	}
	iU = 0
	av = du
	aw = 448
	ax = iU
	ay = iU
	az = iU
b:
	hP = 0
	vZ = hP
	v0 = hP
	v1 = av
	v2 = aw
	v3 = ax
	v4 = ay
	v5 = az
	v6 = hP
	v7 = hP
cJ:
	v8 = 0
	v9 = vZ
	wa = v0
	wb = v1
	wc = v2
	wd = v3
	we = v4
	wf = v5
	wg = v6
	wh = v7
	wi = v8
	wj = v8
cK:
	gb = 0
	wk = v9
	wl = gb
	wm = wa
	wn = wb
	wo = wc
	wp = wd
	wq = we
	wr = wf
	ws = wg
	wt = wh
	wu = wi
	wv = wj
	ww = gb
	wx = gb
	wy = gb
	wz = gb
cL:
	kD = wk
	kE = wl
	kF = wm
	kG = wn
	kH = wo
	kI = wp
	kJ = wq
	kK = wr
	kL = ws
	kM = wt
	kN = wu
	kO = wv
	kP = ww
	kQ = wx
	kR = wy
	kS = wz
	kT = 0
an:
	kU = kD
	kV = kE
	kW = kF
	kX = kG
	kY = kH
	kZ = kI
	k0 = kJ
	k1 = kK
	k2 = 0
	k3 = kL
	k4 = kM
	k5 = kN
	k6 = kO
	k7 = kP
	k8 = kQ
	k9 = kR
	la = kS
	lb = kT
ao:
	wA = kU
	wB = kV
	wC = kW
	wD = kX
	wE = kY
	wF = kZ
	wG = k0
	wH = k1
	wI = k2
	wJ = k3
	wK = k4
	wL = 0
	wM = k5
	wN = k6
	wO = k7
	wP = k8
	wQ = k9
	wR = la
	wS = lb
cM:
	lc = wA
	ld = wB
	le = wC
	lf = wD
	lg = wE
	lh = wF
	li = wG
	lj = wH
	lk = wI
	ll = wJ
	lm = wK
	ln = 0
	lo = wL
	lp = wM
	lq = wN
	lr = wO
	ls = wP
	lt = wQ
	lu = wR
	lv = wS
ap:
	wT = 0
	ea = lc
	eb = ld
	ec = le
	ed = b
	bA = lf
	ee = f
	ef = lg
	eg = wT
	eh = lh
	ei = li
	ej = e
	ek = lj
	el = lk
	em = ll
	en = lm
	eo = ln
	ep = lo
	eq = lp
	er = lq
	es = lr
	et = ls
	eu = lt
	ev = lu
	ew = lv
	ex = wT
g:
	wU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < wU {
		goto aq
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = wV
	if wV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aq:
	ey = ea
	ez = en
	eA = em
	eB = ed
	eC = ee
	eD = ef
	eE = eg
	eF = ew
	eG = ev
	eH = eu
	eI = et
	eJ = es
	eK = er
	eL = eq
	eM = ec
	eN = eh
	eO = ei
	eP = ej
	eQ = ek
	eR = ep
	eS = el
	eT = eo
	eU = eb
	eV = ex
m:
	if eS == 0 {
		b5 = ey
		b6 = ez
		b7 = eA
		b8 = eB
		b9 = eC
		ca = eD
		cb = eE
		cc = eF
		cd = eG
		ce = eH
		cf = eI
		cg = eJ
		ch = eK
		ci = eL
		cj = eM
		ck = eN
		cl = eO
		cm = eP
		cn = eQ
		co = eR
		cp = eT
		cq = eU
		cr = eV
		goto h
	}
	eW = ey
	eX = ez
	eY = eA
	eZ = eB
	e0 = eC
	e1 = eD
	e2 = eE
	e3 = eF
	e4 = eG
	e5 = eH
	e6 = eI
	e7 = eJ
	e8 = eK
	e9 = eL
	fa = eM
	fb = eN
	fc = eO
	fd = eP
	fe = eQ
	ff = eR
	fg = eS
	fh = eT
	fi = eU
	fj = eV
S:
	wW = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < wW {
		b5 = eW
		b6 = eX
		b7 = eY
		b8 = eZ
		b9 = e0
		ca = e1
		cb = e2
		cc = e3
		cd = e4
		ce = e5
		cf = e6
		cg = e7
		ch = e8
		ci = e9
		cj = fa
		ck = fb
		cl = fc
		cm = fd
		cn = fe
		co = ff
		cp = fh
		cq = fi
		cr = fj
		goto h
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = wX
	if wX != 0 {
		b5 = eW
		b6 = eX
		b7 = eY
		b8 = eZ
		b9 = e0
		ca = e1
		cb = e2
		cc = e3
		cd = e4
		ce = e5
		cf = e6
		cg = e7
		ch = e8
		ci = e9
		cj = fa
		ck = fb
		cl = fc
		cm = fd
		cn = fe
		co = ff
		cp = fh
		cq = fi
		cr = fj
		goto h
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	b5 = eW
	b6 = eX
	b7 = eY
	b8 = eZ
	b9 = e0
	ca = e1
	cb = e2
	cc = e3
	cd = e4
	ce = e5
	cf = e6
	cg = e7
	ch = e8
	ci = e9
	cj = fa
	ck = fb
	cl = fc
	cm = fd
	cn = fe
	co = ff
	cp = fh
	cq = fi
	cr = fj
h:
	if co == 0 {
		cs = b5
		ct = b6
		cu = b7
		cv = b8
		cw = b9
		cx = ca
		cy = cb
		cz = cc
		cA = cd
		cB = ce
		cC = cf
		cD = cg
		cE = ch
		cF = ci
		cG = cj
		cH = ck
		cI = cl
		cJ = cm
		cK = cn
		cL = cp
		cM = cq
		cN = cr
		goto i
	}
	hQ = b5
	hR = b6
	hS = b7
	hT = b8
	hU = b9
	hV = ca
	hW = cb
	hX = cc
	hY = cd
	hZ = ce
	h0 = cf
	h1 = cg
	h2 = ch
	h3 = ci
	h4 = cj
	h5 = ck
	h6 = cl
	h7 = cm
	h8 = cn
	h9 = co
	ia = cp
	ib = cq
	ic = cr
cN:
	wY = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < wY {
		cs = hQ
		ct = hR
		cu = hS
		cv = hT
		cw = hU
		cx = hV
		cy = hW
		cz = hX
		cA = hY
		cB = hZ
		cC = h0
		cD = h1
		cE = h2
		cF = h3
		cG = h4
		cH = h5
		cI = h6
		cJ = h7
		cK = h8
		cL = ia
		cM = ib
		cN = ic
		goto i
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = wZ
	if wZ != 0 {
		cs = hQ
		ct = hR
		cu = hS
		cv = hT
		cw = hU
		cx = hV
		cy = hW
		cz = hX
		cA = hY
		cB = hZ
		cC = h0
		cD = h1
		cE = h2
		cF = h3
		cG = h4
		cH = h5
		cI = h6
		cJ = h7
		cK = h8
		cL = ia
		cM = ib
		cN = ic
		goto i
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
	cs = hQ
	ct = hR
	cu = hS
	cv = hT
	cw = hU
	cx = hV
	cy = hW
	cz = hX
	cA = hY
	cB = hZ
	cC = h0
	cD = h1
	cE = h2
	cF = h3
	cG = h4
	cH = h5
	cI = h6
	cJ = h7
	cK = h8
	cL = ia
	cM = ib
	cN = ic
i:
	if cL == 0 {
		gc = cs
		gd = ct
		ge = cu
		gf = cv
		gg = cw
		gh = cx
		gi = cy
		gj = cz
		gk = cA
		gl = cB
		gm = cC
		gn = cD
		gp = cE
		gq = cF
		gr = cG
		gs = cH
		gt = cI
		gu = cJ
		gv = cK
		gw = cM
		gx = cN
		goto T
	}
	cO = cs
	cP = ct
	cQ = cu
	cR = cv
	cS = cw
	cT = cx
	cU = cy
	cV = cz
	cW = cA
	cX = cB
	cY = cC
	cZ = cD
	c0 = cE
	c1 = cF
	c2 = cG
	c3 = cH
	c4 = cI
	c5 = cJ
	c6 = cK
	c7 = cL
	c8 = cM
	c9 = cN
n:
	w0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < w0 {
		gc = cO
		gd = cP
		ge = cQ
		gf = cR
		gg = cS
		gh = cT
		gi = cU
		gj = cV
		gk = cW
		gl = cX
		gm = cY
		gn = cZ
		gp = c0
		gq = c1
		gr = c2
		gs = c3
		gt = c4
		gu = c5
		gv = c6
		gw = c8
		gx = c9
		goto T
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = w1
	if w1 != 0 {
		gc = cO
		gd = cP
		ge = cQ
		gf = cR
		gg = cS
		gh = cT
		gi = cU
		gj = cV
		gk = cW
		gl = cX
		gm = cY
		gn = cZ
		gp = c0
		gq = c1
		gr = c2
		gs = c3
		gt = c4
		gu = c5
		gv = c6
		gw = c8
		gx = c9
		goto T
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	gc = cO
	gd = cP
	ge = cQ
	gf = cR
	gg = cS
	gh = cT
	gi = cU
	gj = cV
	gk = cW
	gl = cX
	gm = cY
	gn = cZ
	gp = c0
	gq = c1
	gr = c2
	gs = c3
	gt = c4
	gu = c5
	gv = c6
	gw = c8
	gx = c9
T:
	if gi == 0 {
		da = gc
		db = gd
		dc = ge
		dd = gf
		de = gg
		df = gh
		dg = gj
		dh = gk
		di = gl
		dj = gm
		dk = gn
		dl = gp
		dm = gq
		dn = gr
		do = gs
		dp = gt
		dq = gu
		dr = gv
		ds = gw
		dt = gx
		goto U
	}
	id = gc
	ie = gd
	ig = ge
	ih = gf
	ii = gg
	ij = gh
	ik = gi
	il = gj
	im = gk
	in = gl
	io = gm
	ip = gn
	iq = gp
	ir = gq
	is = gr
	it = gs
	iu = gt
	iv = gu
	iw = gv
	ix = gw
	iy = gx
cO:
	w2 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < w2 {
		da = id
		db = ie
		dc = ig
		dd = ih
		de = ii
		df = ij
		dg = il
		dh = im
		di = in
		dj = io
		dk = ip
		dl = iq
		dm = ir
		dn = is
		do = it
		dp = iu
		dq = iv
		dr = iw
		ds = ix
		dt = iy
		goto U
	}
	w3 = w2 + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = w3
	if w3 != 0 {
		da = id
		db = ie
		dc = ig
		dd = ih
		de = ii
		df = ij
		dg = il
		dh = im
		di = in
		dj = io
		dk = ip
		dl = iq
		dm = ir
		dn = is
		do = it
		dp = iu
		dq = iv
		dr = iw
		ds = ix
		dt = iy
		goto U
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	da = id
	db = ie
	dc = ig
	dd = ih
	de = ii
	df = ij
	dg = il
	dh = im
	di = in
	dj = io
	dk = ip
	dl = iq
	dm = ir
	dn = is
	do = it
	dp = iu
	dq = iv
	dr = iw
	ds = ix
	dt = iy
U:
	iz = 0
	if dt == iz {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < w4 {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = w5
	if w5 != 0 {
		iA = da
		iB = db
		iC = dc
		iD = dd
		iE = de
		iF = df
		iG = iz
		iH = dg
		iI = dh
		iJ = di
		iK = dj
		iL = dk
		iM = dl
		iN = dm
		iO = dn
		iP = do
		iQ = dp
		iR = dq
		iS = dr
		iT = ds
		goto V
	}
	w6 = da
	w7 = db
	w8 = dc
	w9 = dd
	xa = de
	xb = df
	xc = dg
	xd = dh
	xe = di
	xf = dj
	xg = dk
	xh = dl
	xi = dm
	xj = dn
	xk = do
	xl = dp
	xm = dq
	xn = dr
	xo = ds
	xp = dt
cP:
	m.Env.X_Py_Dealloc(m, xp)
	a = m.M
	iA = w6
	iB = w7
	iC = w8
	iD = w9
	iE = xa
	iF = xb
	iG = 0
	iH = xc
	iI = xd
	iJ = xe
	iK = xf
	iL = xg
	iM = xh
	iN = xi
	iO = xj
	iP = xk
	iQ = xl
	iR = xm
	iS = xn
	iT = xo
V:
	lw = iA
	lx = iB
	ly = iC
	lz = iT
	lA = 0
	lB = iD
	lC = iE
	lD = iF
	lE = iG
	lF = iH
	lG = iI
	lH = iJ
	lI = iK
	lJ = iL
	lK = iM
	lL = iN
	lM = iO
	lN = iP
	lO = iQ
	lP = iR
	lQ = iS
ar:
	G = lw
	H = lx
	I = ly
	J = lz
	K = lA
	L = lQ
	N = lB
	O = lC
	P = lD
	Q = lE
	R = lF
	S = lG
	T = lH
	U = lI
	V = lJ
	W = lK
	X = lL
	Y = lM
	Z = lN
	aa = lO
	ab = lP
	goto a
cI:
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fk {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fk + 1
	if fk == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fk
	if fk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	lS = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lS {
		goto as
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lT
	if lT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
as:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ac = 0
		G = ac
		H = ac
		I = ac
		J = ac
		K = ac
		L = ac
		N = b
		O = f
		P = 450
		Q = ac
		R = ac
		S = ac
		T = ac
		U = ac
		V = ac
		W = ac
		X = ac
		Y = ac
		Z = ac
		aa = ac
		ab = e
		goto a
	}
	iV = 0
	d = m.Env.PySet_New(m, iV)
	a = m.M
	if d == 0 {
		ai = 0
		G = ai
		H = ai
		I = ai
		J = ai
		K = ai
		L = ai
		N = b
		O = f
		P = 451
		Q = iV
		R = ai
		S = ai
		T = ai
		U = ai
		V = ai
		W = ai
		X = ai
		Y = ai
		Z = ai
		aa = c
		ab = e
		goto a
	}
	x8 = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[193])))
	x9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(x9)+72))
	if lV == 0 {
		goto cQ
	}
	ya = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, l0, lU)
	a = m.M
	i = ya
cR:
	if i != 0 {
		goto cS
	}
	aY = 453
	aZ = iV
c:
	vM = 0
	vN = vM
	vO = aY
	vP = aZ
	vQ = vM
cT:
	d8 = 0
	f1 = d8
	f2 = vN
	f3 = vO
	f4 = vP
	f5 = vQ
	f6 = d8
	f7 = d8
	f8 = d8
	f9 = d8
	ga = d8
o:
	d9 = 0
	G = d9
	H = d9
	I = d9
	J = f1
	K = f2
	L = d9
	N = b
	O = f
	P = f3
	Q = f4
	R = f5
	S = f6
	T = f7
	U = f8
	V = f9
	W = ga
	X = d9
	Y = d9
	Z = d
	aa = c
	ab = e
	goto a
cQ:
	yb = m.Env.PyObject_GetAttr(m, l0, lU)
	a = m.M
	i = yb
	goto cR
at:
	av = i
	aw = 454
	ax = d
	ay = c
	az = 0
	goto b
au:
	bz = 0
	kU = vR
	kV = bz
	kW = vS
	kX = vT
	kY = vU
	kZ = d
	k0 = c
	k1 = vV
	k2 = vW
	k3 = vX
	k4 = vY
	k5 = bz
	k6 = bz
	k7 = bz
	k8 = bz
	k9 = bz
	la = bz
	lb = bz
	goto ao
d:
	hO = 0
	vR = hO
	vS = hO
	vT = bv
	vU = bw
	vV = bx
	vW = by
	vX = hO
	vY = hO
	goto au
av:
	av = i
	aw = 455
	ax = d
	ay = c
	az = 0
	goto b
aw:
	av = i
	aw = 456
	ax = d
	ay = c
	az = 0
	goto b
cS:
	lW = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[194])))
	iW = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[195])))
	yd = *(*int32)(unsafe.Add(a, uint32(iW)+12))
	fl = m.Env.X_PyDict_GetItem_KnownHash(m, yc, iW, yd)
	a = m.M
	if fl == 0 {
		goto cU
	}
	lX = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lX {
		bB = fl
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lX + 1
	bB = fl
ax:
	l7 = 0
	bC = 453
	l8 = Fn9404(m, i, bB)
	a = m.M
	if l8 < l7 {
		bv = i
		bw = bC
		bx = l7
		by = bB
		goto d
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < l9 {
		goto ay
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ma
	if ma != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ay:
	if l8 != 0 {
		goto e
	}
	mb = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[194])))
	iX = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[196])))
	yi = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	fm = m.Env.X_PyDict_GetItem_KnownHash(m, yh, iX, yi)
	a = m.M
	if fm == 0 {
		goto cV
	}
	mc = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < mc {
		bD = fm
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = mc + 1
	bD = fm
az:
	mf = 0
	mg = Fn9404(m, i, bD)
	a = m.M
	if mg < mf {
		bv = i
		bw = bC
		bx = mf
		by = bD
		goto d
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mh {
		goto aA
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mi
	if mi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aA:
	if mg != 0 {
		goto e
	}
	mj = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[194])))
	iY = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[197])))
	yn = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	fn = m.Env.X_PyDict_GetItem_KnownHash(m, ym, iY, yn)
	a = m.M
	if fn == 0 {
		goto cW
	}
	mk = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mk {
		bE = fn
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = mk + 1
	bE = fn
aB:
	mn = 0
	mo = Fn9404(m, i, bE)
	a = m.M
	if mo < mn {
		bv = i
		bw = bC
		bx = mn
		by = bE
		goto d
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mp {
		goto aC
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mq
	if mq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aC:
	if mo != 0 {
		goto e
	}
	yr = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[198])))
	dv = Fn9222(m, ys)
	a = m.M
	if dv != 0 {
		goto cX
	}
	av = i
	aw = 457
	ax = d
	ay = c
	az = 0
	goto b
cU:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto cY
	}
	ye = m.G17
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, lY, yf)
	a = m.M
	if yg == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	lZ = Fn9237(m, iW)
	a = m.M
	if lZ == 0 {
		goto at
	}
	bB = lZ
	goto ax
aD:
	aY = 462
	aZ = 0
	goto c
X:
	vK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < vK {
		goto aE
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = vL
	if vL != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	Dk = Fn9383(m)
	a = m.M
	if Dk != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kA
	Dl = m.G1
	Dm = m.G26
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)))
	Do = m.Env.PyErr_Format(m, Dn, Dl+41674, b+176)
	a = m.M
cZ:
	au = 0
	b5 = au
	b6 = au
	b7 = au
	b8 = b
	b9 = f
	ca = 462
	cb = au
	cc = au
	cd = au
	ce = au
	cf = au
	cg = au
	ch = au
	ci = au
	cj = au
	ck = d
	cl = c
	cm = e
	cn = au
	co = dA
	cp = kC
	cq = au
	cr = 0
	goto h
aF:
	d7 = 0
	eW = d7
	eX = d7
	eY = d7
	eZ = b
	e0 = f
	e1 = vx
	e2 = vy
	e3 = vz
	e4 = vA
	e5 = vB
	e6 = vC
	e7 = vD
	e8 = vE
	e9 = d7
	fa = d7
	fb = d
	fc = c
	fd = e
	fe = d7
	ff = vF
	fg = vG
	fh = vH
	fi = vI
	fj = vJ
	goto S
p:
	b4 = 0
	vx = hI
	vy = hJ
	vz = b4
	vA = b4
	vB = b4
	vC = b4
	vD = b4
	vE = b4
	vF = hK
	vG = hL
	vH = hM
	vI = b4
	vJ = hN
	goto aF
Y:
	aS = 0
	G = aM
	H = aL
	I = aK
	J = aS
	K = aS
	L = aS
	N = b
	O = f
	P = kz
	Q = 0
	R = aS
	S = aS
	T = aS
	U = aS
	V = aS
	W = aS
	X = aS
	Y = aS
	Z = d
	aa = c
	ab = e
	goto a
aG:
	bc = 0
	kD = aM
	kE = bc
	kF = bc
	kG = a1
	kH = 472
	kI = d
	kJ = c
	kK = vw
	kL = aK
	kM = aL
	kN = bc
	kO = bc
	kP = bc
	kQ = bc
	kR = bc
	kS = bc
	kT = bc
	goto an
aH:
	vZ = aM
	v0 = 0
	v1 = aG
	v2 = nJ
	v3 = d
	v4 = c
	v5 = a1
	v6 = aK
	v7 = aL
	goto cJ
aI:
	vR = aM
	vS = vu
	vT = aG
	vU = nJ
	vV = a1
	vW = vv
	vX = aK
	vY = aL
	goto au
f:
	CP = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[199])))
	CQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(CQ)+72))
	if uK == 0 {
		goto c0
	}
	CR = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, l0, uJ)
	a = m.M
	bs = CR
c1:
	if bs != 0 {
		goto c2
	}
	uL = 0
	G = u
	H = v
	I = w
	J = x
	K = uL
	L = k
	N = b
	O = f
	P = 540
	Q = uL
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
aJ:
	bb = 0
	u = aM
	v = aL
	w = aK
	x = bb
	k = a1
	y = bb
	z = bb
	A = bb
	B = bb
	C = bb
	D = bb
	E = bb
	F = bb
	goto f
aK:
	if bd != 0 {
		goto c3
	}
	aY = 476
	aZ = 0
	goto c
c4:
	zl = m.Env.PyObject_GetAttr(m, l0, mJ)
	a = m.M
	bd = zl
	goto aK
q:
	mN = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[194])))
	iZ = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[200])))
	yD = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	fo = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iZ, yD)
	a = m.M
	if fo == 0 {
		goto c5
	}
	mO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mO {
		a0 = fo
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mO + 1
	a0 = fo
aL:
	yH = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	yI = m.G22
	if yH == yI {
		goto c6
	}
	mV = b + 192 | 4
	mW = -2147483647
	dz = a0
	bF = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bF
	yJ = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[201])))
	if bG == 0 {
		m5 = dz
		m6 = bF
		goto c8
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mX {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mX + 1
c9:
	l = m.Env.PyObject_Vectorcall(m, dz, mV, mW, bG)
	a = m.M
	if bF == 0 {
		goto Z
	}
	mY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mY {
		goto Z
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mZ
	if mZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < m0 {
		goto aM
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = m1
	if m1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aM:
	m2 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < m2 {
		goto aN
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = m3
	if m3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aN:
	if l != 0 {
		goto da
	}
	m4 = 0
	m5 = m4
	m6 = m4
c8:
	af = 0
	ey = af
	ez = af
	eA = af
	eB = b
	eC = f
	eD = 462
	eE = af
	eF = af
	eG = af
	eH = af
	eI = af
	eJ = af
	eK = af
	eL = af
	eM = af
	eN = d
	eO = c
	eP = e
	eQ = af
	eR = m5
	eS = m6
	eT = af
	eU = af
	eV = af
	goto m
e:
	mL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mL {
		goto q
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mM
	if mM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto q
cV:
	md = m.Env.PyErr_Occurred(m)
	a = m.M
	if md == 0 {
		goto db
	}
	yj = m.G17
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	yl = m.Env.PyErr_GivenExceptionMatches(m, md, yk)
	a = m.M
	if yl == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	me = Fn9237(m, iX)
	a = m.M
	if me == 0 {
		goto av
	}
	bD = me
	goto az
cW:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto dc
	}
	yo = m.G17
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = m.Env.PyErr_GivenExceptionMatches(m, ml, yp)
	a = m.M
	if yq == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	mm = Fn9237(m, iY)
	a = m.M
	if mm == 0 {
		goto aw
	}
	bE = mm
	goto aB
cX:
	mr = 0
	ms = Fn9404(m, i, dv)
	a = m.M
	if ms < mr {
		bv = i
		bw = bC
		bx = mr
		by = dv
		goto d
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mt {
		goto aO
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = mu
	if mu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
aO:
	if ms != 0 {
		goto e
	}
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[202])))
	dw = Fn9222(m, yu)
	a = m.M
	if dw == 0 {
		av = i
		aw = 458
		ax = d
		ay = c
		az = 0
		goto b
	}
	mv = 0
	mw = Fn9404(m, i, dw)
	a = m.M
	if mw < mv {
		bv = i
		bw = bC
		bx = mv
		by = dw
		goto d
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mx {
		goto aP
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = my
	if my != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aP:
	if mw != 0 {
		goto e
	}
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[203])))
	dx = Fn9222(m, yw)
	a = m.M
	if dx == 0 {
		av = i
		aw = 459
		ax = d
		ay = c
		az = 0
		goto b
	}
	mz = 0
	mA = Fn9404(m, i, dx)
	a = m.M
	if mA < mz {
		bv = i
		bw = bC
		bx = mz
		by = dx
		goto d
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mB {
		goto aQ
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mC
	if mC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aQ:
	if mA != 0 {
		goto e
	}
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[204])))
	dy = Fn9222(m, yy)
	a = m.M
	if dy == 0 {
		av = i
		aw = 460
		ax = d
		ay = c
		az = 0
		goto b
	}
	mD = 0
	mE = Fn9404(m, i, dy)
	a = m.M
	if mE < mD {
		bv = i
		bw = bC
		bx = mD
		by = dy
		goto d
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mF {
		goto aR
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mG
	if mG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aR:
	mH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mH {
		goto aS
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mI
	if mI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	if mE != 0 {
		goto q
	}
	yz = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[193])))
	yA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(yA)+72))
	if mK == 0 {
		goto c4
	}
	yB = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, l0, mJ)
	a = m.M
	bd = yB
	goto aK
c5:
	mP = m.Env.PyErr_Occurred(m)
	a = m.M
	if mP == 0 {
		goto dd
	}
	yE = m.G17
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, mP, yF)
	a = m.M
	if yG == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	mQ = Fn9237(m, iZ)
	a = m.M
	if mQ == 0 {
		goto aD
	}
	a0 = mQ
	goto aL
c6:
	i0 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	mR = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < mR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = mR + 1
de:
	mS = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < mS {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = mS + 1
df:
	mT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mT {
		goto aT
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mU
	if mU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aT:
	mV = b + 192
	mW = 2
	dz = i0
	bF = i1
	goto c7
da:
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yK = m.G32
	if m7 == yK {
		goto dg
	}
	yL = m.G37
	if m7 != yL {
		goto dh
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m8 != 3 {
		fp = m8
		goto aU
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(m9)))
	na = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < na {
		i2 = m9
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = na + 1
	yM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i2 = yM
di:
	gR = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < nb {
		nc = i2
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = nb + 1
	yN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	nc = yN
dj:
	i3 = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(i3)))
	if nd <= 1073741823 {
		nl = nd
		nm = gQ
		i6 = i3
		nn = gR
		goto aV
	}
	fq = gQ
	fr = i3
	fs = gR
aW:
	no = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < no {
		aK = fq
		aL = fr
		aM = fs
		goto r
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = np
	if np == 0 {
		nw = l
		nx = fq
		ny = fr
		nz = fs
		goto aX
	}
	aK = fq
	aL = fr
	aM = fs
r:
	y1 = m.G1
	gV = Fn9382(m, y1+879296, c, aM)
	a = m.M
	if gV != 0 {
		goto dk
	}
	kz = 470
	goto Y
aX:
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
	aK = nx
	aL = ny
	aM = nz
	goto r
dh:
	aA = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if aA != 0 {
		goto dl
	}
	av = l
	aw = 462
	ax = d
	ay = c
	az = 0
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(i6))) = nl + 1
	fq = nm
	fr = i6
	fs = nn
	goto aW
dm:
	gS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ni = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ni {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = ni + 1
dn:
	gT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	nj = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nj {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nj + 1
do:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	nk = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741824 <= nk {
		fq = gS
		fr = i5
		fs = gT
		goto aW
	}
	nl = nk
	nm = gS
	i6 = i5
	nn = gT
	goto aV
aU:
	if fp < 4 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	yO = m.G1
	yP = m.G26
	yQ = *(*int32)(unsafe.Add(a, uint32(yP)))
	yR = m.Env.PyErr_Format(m, yQ, yO+104471, b+144)
	a = m.M
	av = l
	aw = 462
	ax = d
	ay = c
	az = 0
	goto b
dg:
	ne = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ne == 3 {
		goto dm
	}
	fp = ne
	goto aU
dp:
	i4 = 0
	nf = 462
	if fp < i4 {
		av = l
		aw = nf
		ax = d
		ay = c
		az = i4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fp
	ng = m.G1
	if fp == 1 {
		goto dq
	}
	nh = 21106
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ng + nh
	yS = m.G26
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, ng+41674, b+160)
	a = m.M
	av = l
	aw = nf
	ax = d
	ay = c
	az = i4
	goto b
dq:
	nh = 104795
	goto dr
dl:
	nq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nq {
		goto aY
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nr
	if nr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aY:
	yV = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(yW)+112))
	dA = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if dA == 0 {
		ns = 0
		kA = yV + 21106
		kB = ns
		kC = ns
		goto X
	}
	yX = m.G1
	dB = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if dB == 0 {
		kA = yX + 104795
		kB = 1
		kC = 0
		goto X
	}
	yY = m.G1
	ft = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	if ft == 0 {
		kA = yY + 21106
		kB = 2
		kC = dB
		goto X
	}
	nt = 0
	yZ = m.T0[gU].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	y0 = Fn9381(m, yZ, 3)
	a = m.M
	if !(nt <= y0) {
		hI = 462
		hJ = aA
		hK = dA
		hL = ft
		hM = dB
		hN = nt
		goto p
	}
	nu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nu {
		aK = dA
		aL = ft
		aM = dB
		goto r
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nv
	if nv != 0 {
		aK = dA
		aL = ft
		aM = dB
		goto r
	}
	nw = aA
	nx = dA
	ny = ft
	nz = dB
	goto aX
dk:
	nA = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < nA {
		goto aZ
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = nB
	if nB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
aZ:
	y2 = m.G1
	gW = Fn9382(m, y2+879316, d, aL)
	a = m.M
	if gW == 0 {
		kz = 471
		goto Y
	}
	nC = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < nC {
		goto a0
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = nD
	if nD != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
a0:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		kz = 472
		goto Y
	}
	nE = 0
	nF = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[205])))
	y4 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[206])))
	y5 = m.Env.PyDict_SetItem(m, a1, y3, y4)
	a = m.M
	if y5 < nE {
		vw = nE
		goto aG
	}
	nG = 0
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[207])))
	y8 = m.Env.PyDict_SetItem(m, a1, y7, aK)
	a = m.M
	if y8 < nG {
		vw = nG
		goto aG
	}
	y9 = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[193])))
	za = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(za)+72))
	if nI == 0 {
		goto ds
	}
	zb = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l0, nH)
	a = m.M
	aG = zb
dt:
	if aG != 0 {
		goto du
	}
	nX = 473
	nY = 0
dv:
	aT = 0
	G = aM
	H = aL
	I = aK
	J = aT
	K = aT
	L = a1
	N = b
	O = f
	P = nX
	Q = nY
	R = aT
	S = aT
	T = aT
	U = aT
	V = aT
	W = aT
	X = aT
	Y = aT
	Z = d
	aa = c
	ab = e
	goto a
ds:
	zc = m.Env.PyObject_GetAttr(m, l0, nH)
	a = m.M
	aG = zc
	goto dt
du:
	nJ = 473
	zd = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[198])))
	dC = Fn9222(m, ze)
	a = m.M
	if dC == 0 {
		goto aH
	}
	nK = 0
	nL = Fn9404(m, aG, dC)
	a = m.M
	if nL < nK {
		vu = nK
		vv = dC
		goto aI
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nM {
		goto a1
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nN
	if nN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
a1:
	if nL != 0 {
		goto dw
	}
	zf = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[202])))
	dD = Fn9222(m, zg)
	a = m.M
	if dD == 0 {
		goto aH
	}
	nO = 0
	nP = Fn9404(m, aG, dD)
	a = m.M
	if nP < nO {
		vu = nO
		vv = dD
		goto aI
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nQ {
		goto a2
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nR
	if nR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
a2:
	nS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nS {
		goto a3
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nT
	if nT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a3:
	if nP == 0 {
		goto aJ
	}
aa:
	nW = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[208])))
	zj = m.G12
	zk = m.Env.PyObject_SetItem(m, a1, zi, zj)
	a = m.M
	if nW <= zk {
		goto aJ
	}
	nX = 474
	nY = nW
	goto dv
dw:
	nU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nU {
		goto aa
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nV
	if nV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto aa
c3:
	nZ = 476
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[209])))
	dE = Fn9222(m, zn)
	a = m.M
	if dE == 0 {
		ks = bd
		kt = nZ
		goto ab
	}
	n0 = 0
	n1 = m.Env.PySequence_Contains(m, dE, bd)
	a = m.M
	if n1 < n0 {
		bv = bd
		bw = nZ
		bx = n0
		by = dE
		goto d
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n2 {
		goto a4
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n3
	if n3 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	n4 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < n4 {
		goto a5
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = n5
	if n5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
a5:
	if n1 != 1 {
		goto dx
	}
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag != 0 {
		goto dy
	}
	aY = 477
	aZ = 0
	goto c
ab:
	av = ks
	aw = kt
	ax = d
	ay = c
	az = 0
	goto b
ac:
	kr = 0
	lw = kr
	lx = kr
	ly = kr
	lz = kf
	lA = kg
	lB = b
	lC = f
	lD = kh
	lE = ki
	lF = kj
	lG = kk
	lH = kl
	lI = km
	lJ = kn
	lK = ko
	lL = kp
	lM = kq
	lN = d
	lO = c
	lP = e
	lQ = ag
	goto ar
a6:
	ke = 0
	cO = ke
	cP = ke
	cQ = ke
	cR = b
	cS = f
	cT = uw
	cU = ux
	cV = uy
	cW = uz
	cX = uA
	cY = uB
	cZ = uC
	c0 = uD
	c1 = uE
	c2 = uF
	c3 = d
	c4 = c
	c5 = e
	c6 = ag
	c7 = uG
	c8 = uH
	c9 = uI
	goto n
ad:
	br = 0
	uw = kc
	ux = br
	uy = br
	uz = br
	uA = br
	uB = br
	uC = br
	uD = br
	uE = ah
	uF = aj
	uG = p
	uH = br
	uI = kd
	goto a6
ae:
	uu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < uu {
		goto a7
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = uv
	if uv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	CK = Fn9383(m)
	a = m.M
	if CK != 0 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9
	CL = m.G1
	CM = m.G26
	CN = *(*int32)(unsafe.Add(a, uint32(CM)))
	CO = m.Env.PyErr_Format(m, CN, CL+41674, b+32)
	a = m.M
dz:
	aR = 0
	b5 = aR
	b6 = aR
	b7 = aR
	b8 = b
	b9 = f
	ca = 480
	cb = dI
	cc = aR
	cd = aR
	ce = aR
	cf = aR
	cg = aR
	ch = aR
	ci = ah
	cj = aj
	ck = d
	cl = c
	cm = e
	cn = ag
	co = kb
	cp = aR
	cq = aR
	cr = 0
	goto h
a8:
	b2 = 0
	lw = a5
	lx = a4
	ly = al
	lz = b2
	lA = ur
	lB = b
	lC = f
	lD = us
	lE = ut
	lF = b2
	lG = b2
	lH = b2
	lI = b2
	lJ = b2
	lK = b2
	lL = ah
	lM = aj
	lN = d
	lO = c
	lP = e
	lQ = ag
	goto ar
j:
	ur = 0
	us = fX
	ut = fY
	goto a8
a9:
	if t3 == 0 {
		goto s
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp != 0 {
		goto dA
	}
	fX = 493
	fY = ji
	goto j
dx:
	z9 = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[193])))
	Aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pg = *(*int32)(unsafe.Add(a, uint32(Aa)+72))
	if pg == 0 {
		goto dB
	}
	Ab = m.T0[pg].(func(*base.Module, int32, int32) int32)(m, l0, pf)
	a = m.M
	bf = Ab
dC:
	if bf == 0 {
		goto af
	}
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[210])))
	dK = Fn9222(m, Ae)
	a = m.M
	if dK == 0 {
		t2 = bf
		goto ba
	}
	ph = 0
	pi = Fn9404(m, bf, dK)
	a = m.M
	if ph <= pi {
		goto dD
	}
	ps = 497
	pt = dK
	pu = bf
	pv = ph
dE:
	pw = 0
	hI = ps
	hJ = pw
	hK = pw
	hL = pt
	hM = pu
	hN = pv
	goto p
dy:
	n6 = 0
	n7 = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[205])))
	zp = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[211])))
	zq = m.Env.PyDict_SetItem(m, ag, zo, zp)
	a = m.M
	if !(n6 <= zq) {
		i7 = 0
		hI = 477
		hJ = i7
		hK = i7
		hL = ag
		hM = i7
		hN = n6
		goto p
	}
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[212])))
	aU = Fn9222(m, zs)
	a = m.M
	if aU != 0 {
		goto dF
	}
	on = 0
dG:
	aV = 0
	kf = aV
	kg = aV
	kh = 478
	ki = on
	kj = aV
	kk = aV
	kl = aV
	km = aV
	kn = aV
	ko = aV
	kp = aV
	kq = aV
	goto ac
dH:
	zB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[199])))
	zC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	op = *(*int32)(unsafe.Add(a, uint32(zC)+72))
	if op == 0 {
		goto dI
	}
	zD = m.T0[op].(func(*base.Module, int32, int32) int32)(m, aj, oo)
	a = m.M
	bH = zD
dJ:
	if bH != 0 {
		goto dK
	}
	a2 = 0
	kf = a2
	kg = a2
	kh = 479
	ki = om
	kj = a2
	kk = a2
	kl = a2
	km = a2
	kn = a2
	ko = a2
	kp = a2
	kq = aj
	goto ac
dF:
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[213])))
	dF = Fn9222(m, zu)
	a = m.M
	if dF == 0 {
		aN = 0
		uw = 478
		ux = aN
		uy = aN
		uz = aN
		uA = aN
		uB = aN
		uC = aN
		uD = aN
		uE = aN
		uF = aN
		uG = aU
		uH = aN
		uI = aN
		goto a6
	}
	zv = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[214])))
	zw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(zw)+72))
	if n9 == 0 {
		goto dL
	}
	zx = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, l0, n8)
	a = m.M
	dG = zx
dM:
	if dG != 0 {
		goto dN
	}
	ap = 0
	hQ = ap
	hR = ap
	hS = ap
	hT = b
	hU = f
	hV = 478
	hW = ap
	hX = ap
	hY = ap
	hZ = ap
	h0 = ap
	h1 = ap
	h2 = ap
	h3 = ap
	h4 = ap
	h5 = d
	h6 = c
	h7 = e
	h8 = ag
	h9 = dF
	ia = aU
	ib = ap
	ic = ap
	goto cN
dL:
	zy = m.Env.PyObject_GetAttr(m, l0, n8)
	a = m.M
	dG = zy
	goto dM
dN:
	zz = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	zA = m.G22
	if zz == zA {
		goto dO
	}
	oe = -2147483646
	ja = 0
	of = b + 196
	fu = aU
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dF
	aj = Fn9244(m, fu, of, oe)
	a = m.M
	Fn9202(m, ja)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < og {
		goto bb
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oh
	if oh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bb:
	oi = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oi {
		goto bc
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oj
	if oj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bc:
	ok = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ok {
		goto bd
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ol
	if ol != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bd:
	om = 0
	if aj != 0 {
		goto dH
	}
	on = om
	goto dG
dO:
	i8 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < oa {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = oa + 1
dQ:
	ob = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < ob {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = ob + 1
dR:
	oc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oc {
		goto be
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = od
	if od != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
be:
	oe = 3
	ja = i9
	of = b + 192
	fu = i8
	goto dP
dI:
	zE = m.Env.PyObject_GetAttr(m, aj, oo)
	a = m.M
	bH = zE
	goto dJ
dK:
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[215])))
	ah = Fn9390(m, bH, zG)
	a = m.M
	if ah == 0 {
		ak = 0
		eW = ak
		eX = ak
		eY = ak
		eZ = b
		e0 = f
		e1 = 479
		e2 = ak
		e3 = ak
		e4 = ak
		e5 = ak
		e6 = ak
		e7 = ak
		e8 = ak
		e9 = ak
		fa = aj
		fb = d
		fc = c
		fd = e
		fe = ag
		ff = ak
		fg = bH
		fh = ak
		fi = ak
		fj = ak
		goto S
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < oq {
		goto bf
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = or
	if or != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bf:
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[200])))
	be = Fn9222(m, zI)
	a = m.M
	if be == 0 {
		a3 = 0
		kf = a3
		kg = a3
		kh = 480
		ki = a3
		kj = a3
		kk = a3
		kl = a3
		km = a3
		kn = a3
		ko = a3
		kp = ah
		kq = aj
		goto ac
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	zK = m.G22
	if zJ == zK {
		goto dS
	}
	dH = be
	ow = b + 192 | 4
	ox = -2147483647
	gX = 0
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gX
	zL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[201])))
	if bI == 0 {
		oE = dH
		oF = gX
		goto dU
	}
	oy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oy {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = oy + 1
dV:
	p = m.Env.PyObject_Vectorcall(m, dH, ow, ox, bI)
	a = m.M
	Fn9202(m, gX)
	a = m.M
	oz = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < oz {
		goto bg
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = oA
	if oA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bg:
	oB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < oB {
		goto bh
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = oC
	if oC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bh:
	if p != 0 {
		goto dW
	}
	oD = 0
	oE = oD
	oF = oD
dU:
	aB = 0
	ey = aB
	ez = aB
	eA = aB
	eB = b
	eC = f
	eD = 480
	eE = oE
	eF = aB
	eG = aB
	eH = aB
	eI = aB
	eJ = aB
	eK = aB
	eL = ah
	eM = aj
	eN = d
	eO = c
	eP = e
	eQ = ag
	eR = aB
	eS = oF
	eT = aB
	eU = aB
	eV = aB
	goto m
dS:
	jb = *(*int32)(unsafe.Add(a, uint32(be)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(be)+12))
	os = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < os {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = os + 1
dX:
	ot = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < ot {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = ot + 1
dY:
	ou = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ou {
		goto bi
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ov
	if ov != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bi:
	dH = jb
	ow = b + 192
	ox = 2
	gX = jc
	goto dT
dW:
	oG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	zM = m.G32
	if oG == zM {
		goto dZ
	}
	zN = m.G37
	if oG != zN {
		goto d0
	}
	oH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oH != 3 {
		fv = oH
		goto bj
	}
	oI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(oI)))
	oJ = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < oJ {
		jd = oI
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = oJ + 1
	zO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jd = zO
d1:
	gZ = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < oK {
		oL = jd
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = oK + 1
	zP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	oL = zP
d2:
	je = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(je)))
	if oM <= 1073741823 {
		oU = gY
		oV = oM
		jh = je
		oW = gZ
		goto bk
	}
	fw = gY
	fx = je
	fy = gZ
bl:
	oX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oX {
		al = fw
		a4 = fx
		a5 = fy
		goto t
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = oY
	if oY == 0 {
		o5 = fw
		o6 = fx
		o7 = p
		o8 = fy
		goto bm
	}
	al = fw
	a4 = fx
	a5 = fy
t:
	ji = 0
	z3 = m.G1
	g3 = Fn9382(m, z3+879296, c, a5)
	a = m.M
	if g3 != 0 {
		goto d3
	}
	fX = 488
	fY = ji
	goto j
bm:
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
	al = o5
	a4 = o6
	a5 = o8
	goto t
d4:
	oZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oZ {
		goto bn
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = o0
	if o0 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bn:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(zY)+112))
	dI = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if dI != 0 {
		goto d5
	}
	o1 = 0
	j9 = zX + 21106
	ka = o1
	kb = o1
	goto ae
bo:
	kc = 480
	kd = 0
	goto ad
d0:
	aC = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aC != 0 {
		goto d4
	}
	goto bo
bk:
	*(*int32)(unsafe.Add(a, uint32(jh))) = oV + 1
	fw = oU
	fx = jh
	fy = oW
	goto bl
d6:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < oR {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = oR + 1
d7:
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	oS = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < oS {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = oS + 1
d8:
	jg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	oT = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741824 <= oT {
		fw = g0
		fx = jg
		fy = g1
		goto bl
	}
	oU = g0
	oV = oT
	jh = jg
	oW = g1
	goto bk
bj:
	if fv < 4 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	zQ = m.G1
	zR = m.G26
	zS = *(*int32)(unsafe.Add(a, uint32(zR)))
	zT = m.Env.PyErr_Format(m, zS, zQ+104471, b)
	a = m.M
	goto bo
dZ:
	oN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oN == 3 {
		goto d6
	}
	fv = oN
	goto bj
d9:
	jf = 0
	oO = 480
	if fv < jf {
		kc = oO
		kd = jf
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fv
	oP = m.G1
	if fv == 1 {
		goto ea
	}
	oQ = 21106
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oP + oQ
	zU = m.G26
	zV = *(*int32)(unsafe.Add(a, uint32(zU)))
	zW = m.Env.PyErr_Format(m, zV, oP+41674, b+16)
	a = m.M
	kc = oO
	kd = jf
	goto ad
ea:
	oQ = 104795
	goto eb
d5:
	zZ = m.G1
	dJ = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if dJ == 0 {
		j9 = zZ + 104795
		ka = 1
		kb = 0
		goto ae
	}
	z0 = m.G1
	fz = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	if fz == 0 {
		j9 = z0 + 21106
		ka = 2
		kb = dJ
		goto ae
	}
	o2 = 0
	z1 = m.T0[g2].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	z2 = Fn9381(m, z1, 3)
	a = m.M
	if !(o2 <= z2) {
		aO = 0
		ea = aO
		eb = aO
		ec = aj
		ed = b
		bA = aC
		ee = f
		ef = 480
		eg = dI
		eh = d
		ei = c
		ej = e
		ek = ag
		el = fz
		em = o2
		en = aO
		eo = aO
		ep = dJ
		eq = ah
		er = aO
		es = aO
		et = aO
		eu = aO
		ev = aO
		ew = aO
		ex = aO
		goto g
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < o3 {
		al = dI
		a4 = fz
		a5 = dJ
		goto t
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = o4
	if o4 != 0 {
		al = dI
		a4 = fz
		a5 = dJ
		goto t
	}
	o5 = dI
	o6 = fz
	o7 = aC
	o8 = dJ
	goto bm
d3:
	o9 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < o9 {
		goto bp
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = pa
	if pa != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
bp:
	z4 = m.G1
	g4 = Fn9382(m, z4+879316, d, a4)
	a = m.M
	if g4 == 0 {
		fX = 489
		fY = ji
		goto j
	}
	pb = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < pb {
		goto bq
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = pc
	if pc != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bq:
	z5 = m.G12
	if ah == z5 {
		goto br
	}
	z6 = m.G11
	if ah == z6 {
		goto br
	}
	z7 = m.G5
	if ah != z7 {
		goto ec
	}
br:
	z8 = m.G12
	t3 = base.B2i32(ah == z8)
	goto a9
ec:
	pd = 0
	pe = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if pd <= pe {
		t3 = pe
		goto a9
	}
	ur = pd
	us = 490
	ut = 0
	goto a8
dB:
	Ac = m.Env.PyObject_GetAttr(m, l0, pf)
	a = m.M
	bf = Ac
	goto dC
af:
	aY = 497
	aZ = 0
	goto c
u:
	d2 = 0
	cO = d2
	cP = d2
	cQ = d2
	cR = b
	cS = f
	cT = hv
	cU = hw
	cV = hx
	cW = hy
	cX = hz
	cY = hA
	cZ = hB
	c0 = hC
	c1 = d2
	c2 = d2
	c3 = d
	c4 = c
	c5 = e
	c6 = d2
	c7 = hD
	c8 = hE
	c9 = hF
	goto n
v:
	bo = 0
	hv = hs
	hw = bo
	hx = bo
	hy = bo
	hz = bo
	hA = bo
	hB = bo
	hC = bo
	hD = ht
	hE = bo
	hF = hu
	goto u
ba:
	hs = 497
	ht = t2
	hu = 0
	goto v
bs:
	bZ = 0
	f1 = bZ
	f2 = bZ
	f3 = 499
	f4 = t1
	f5 = bZ
	f6 = bZ
	f7 = bZ
	f8 = bZ
	f9 = bZ
	ga = h
	goto o
bt:
	t0 = 0
	lc = tK
	ld = tL
	le = tM
	lf = tN
	lg = tO
	lh = d
	li = c
	lj = tP
	lk = t0
	ll = tQ
	lm = tR
	ln = tS
	lo = t0
	lp = tT
	lq = tU
	lr = tV
	ls = tW
	lt = tX
	lu = tY
	lv = tZ
	goto ap
bu:
	tK = tv
	tL = tw
	tM = tx
	tN = ty
	tO = tz
	tP = tA
	tQ = tB
	tR = tC
	tS = tD
	tT = tE
	tU = tF
	tV = tG
	tW = tH
	tX = tI
	tY = tJ
	tZ = 0
	goto bt
bv:
	tv = tl
	tw = tm
	tx = tn
	ty = to
	tz = tp
	tA = tq
	tB = tr
	tC = ts
	tD = tt
	tE = tu
	tF = h
	tG = j
	tH = s
	tI = r
	tJ = q
	goto bu
ag:
	fV = 0
	tl = fV
	tm = a8
	tn = fV
	to = t
	tp = jZ
	tq = j0
	tr = fV
	ts = fV
	tt = ae
	tu = fV
	goto bv
ah:
	tj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < tj {
		goto bw
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = tk
	if tk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bw:
	Cm = Fn9383(m)
	a = m.M
	if Cm != 0 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jX
	Cn = m.G1
	Co = m.G26
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)))
	Cq = m.Env.PyErr_Format(m, Cp, Cn+41674, b+128)
	a = m.M
ed:
	bn = 0
	ey = bn
	ez = bn
	eA = bn
	eB = b
	eC = f
	eD = 501
	eE = bn
	eF = bn
	eG = q
	eH = r
	eI = s
	eJ = j
	eK = h
	eL = bn
	eM = bn
	eN = d
	eO = c
	eP = e
	eQ = 0
	eR = bn
	eS = jY
	eT = ae
	eU = a8
	eV = d0
	goto m
bx:
	u = s7
	v = s8
	w = 0
	x = s9
	k = ta
	y = tb
	z = tc
	A = td
	B = te
	C = tf
	D = tg
	E = th
	F = ti
	goto f
by:
	s6 = 0
	s7 = s5
	s8 = sW
	s9 = sX
	ta = sY
	tb = sZ
	tc = s0
	td = s1
	te = s2
	tf = s3
	tg = s4
	th = s6
	ti = s6
	goto bx
bz:
	m.Env.X_Py_Dealloc(m, sV)
	a = m.M
	sW = sL
	sX = sM
	sY = sN
	sZ = sO
	s0 = sP
	s1 = sQ
	s2 = sR
	s3 = sS
	s4 = sT
	s5 = sU
	goto by
ai:
	hh = 0
	q = hh
	bQ = jA
	r = hh
	as = hh
	s = hh
ee:
	if hg != 0 {
		goto ef
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Bo = m.G37
	rf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if Bn != Bo {
		goto eg
	}
	if rf <= bQ {
		goto w
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(Bp+bQ<<2)))
	rg = *(*int32)(unsafe.Add(a, uint32(jB)))
	if rg < 1073741824 {
		ri = rg
		jD = jB
		goto bA
	}
	jE = jB
bB:
	rZ = bQ + 1
	a8 = jE
eh:
	Fn9202(m, as)
	a = m.M
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[216])))
	bl = Fn9222(m, BY)
	a = m.M
	if bl != 0 {
		goto ei
	}
	jN = 0
	hv = 501
	hw = jN
	hx = jN
	hy = q
	hz = r
	hA = s
	hB = j
	hC = h
	hD = ae
	hE = a8
	hF = jN
	goto u
bC:
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[217])))
	if AF == 0 {
		goto k
	}
	AG = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[193])))
	AH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(AH)+72))
	if p4 == 0 {
		goto ej
	}
	AI = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, l0, p3)
	a = m.M
	aD = AI
ek:
	if aD == 0 {
		goto bD
	}
	jo = 526
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[218])))
	dQ = Fn9222(m, AL)
	a = m.M
	if dQ == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p5 = 0
	p6 = Fn9404(m, aD, dQ)
	a = m.M
	if p6 < p5 {
		rd = p5
		re = dQ
		goto bE
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < p7 {
		goto bF
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p8
	if p8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bF:
	if p6 != 0 {
		goto el
	}
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[219])))
	dR = Fn9222(m, AN)
	a = m.M
	if dR == 0 {
		ks = aD
		kt = jo
		goto ab
	}
	p9 = 0
	qa = Fn9404(m, aD, dR)
	a = m.M
	if qa < p9 {
		rd = p9
		re = dR
		goto bE
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < qb {
		goto bG
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = qc
	if qc != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bG:
	qd = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qd {
		goto bH
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qe
	if qe != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bH:
	if qa != 0 {
		goto k
	}
	AO = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[193])))
	AP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(AP)+72))
	if qg == 0 {
		goto em
	}
	AQ = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, l0, qf)
	a = m.M
	bM = AQ
en:
	if bM == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bM
	fC = m.Env.PyTuple_FromArray(m, b+192, int32(1))
	a = m.M
	if fC != 0 {
		goto eo
	}
	av = bM
	aw = 526
	ax = d
	ay = c
	az = 0
	goto b
bI:
	jj = 0
	h = m.Env.PyList_New(m, jj)
	a = m.M
	if h != 0 {
		goto ep
	}
	aY = 498
	aZ = jj
	goto c
eq:
	px = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < px {
		goto bJ
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = py
	if py != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bJ:
	pz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < pz {
		goto bK
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = pA
	if pA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bK:
	if pr == 0 {
		goto bC
	}
	Al = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[199])))
	Am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(Am)+72))
	if pC == 0 {
		goto er
	}
	An = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, l0, pB)
	a = m.M
	bJ = An
es:
	if bJ == 0 {
		goto af
	}
	pD = m.Env.PyObject_IsSubclass(m, bJ, e)
	a = m.M
	if pD == -1 {
		t2 = bJ
		goto ba
	}
	pE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < pE {
		goto bL
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = pF
	if pF != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bL:
	if pD != 0 {
		goto bC
	}
	goto bI
dD:
	pj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pj {
		goto bM
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pk
	if pk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bM:
	pl = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < pl {
		goto bN
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = pm
	if pm != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bN:
	if pi != 0 {
		goto bI
	}
	Af = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[193])))
	Ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	po = *(*int32)(unsafe.Add(a, uint32(Ag)+72))
	if po == 0 {
		goto et
	}
	Ah = m.T0[po].(func(*base.Module, int32, int32) int32)(m, l0, pn)
	a = m.M
	bg = Ah
eu:
	if bg == 0 {
		goto af
	}
	pp = 497
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[219])))
	dL = Fn9222(m, Ak)
	a = m.M
	if dL != 0 {
		goto ev
	}
	g5 = 0
	hI = pp
	hJ = g5
	hK = g5
	hL = bg
	hM = g5
	hN = g5
	goto p
et:
	Ai = m.Env.PyObject_GetAttr(m, l0, pn)
	a = m.M
	bg = Ai
	goto eu
ev:
	pq = 0
	pr = Fn9404(m, bg, dL)
	a = m.M
	if pq <= pr {
		goto eq
	}
	ps = pp
	pt = bg
	pu = dL
	pv = pq
	goto dE
er:
	Ao = m.Env.PyObject_GetAttr(m, l0, pB)
	a = m.M
	bJ = Ao
	goto es
ep:
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[212])))
	aH = Fn9222(m, Aq)
	a = m.M
	if aH == 0 {
		t1 = jj
		goto bs
	}
	g6 = 499
	g7 = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[220])))
	bK = Fn9222(m, As)
	a = m.M
	if bK == 0 {
		fA = 0
		v9 = fA
		wa = fA
		wb = aH
		wc = g6
		wd = d
		we = c
		wf = g7
		wg = fA
		wh = fA
		wi = fA
		wj = h
		goto cK
	}
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[213])))
	dM = Fn9222(m, Au)
	a = m.M
	if dM == 0 {
		aI = 0
		wA = aI
		wB = aI
		wC = aI
		wD = aH
		wE = g6
		wF = d
		wG = c
		wH = g7
		wI = aI
		wJ = aI
		wK = aI
		wL = bK
		wM = aI
		wN = h
		wO = aI
		wP = aI
		wQ = aI
		wR = aI
		wS = aI
		goto cM
	}
	dN = Fn9224(m, bK, dM)
	a = m.M
	if dN == 0 {
		aq = 0
		ea = aq
		eb = aq
		ec = aq
		ed = b
		bA = aH
		ee = f
		ef = g6
		eg = dM
		eh = d
		ei = c
		ej = e
		ek = g7
		el = aq
		em = aq
		en = aq
		eo = aq
		ep = bK
		eq = aq
		er = h
		es = aq
		et = aq
		eu = aq
		ev = aq
		ew = aq
		ex = aq
		goto g
	}
	pG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < pG {
		goto bO
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = pH
	if pH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bO:
	pI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < pI {
		goto bP
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = pJ
	if pJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
bP:
	Av = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[221])))
	Aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(Aw)+72))
	if pL == 0 {
		goto ew
	}
	Ax = m.T0[pL].(func(*base.Module, int32, int32) int32)(m, l0, pK)
	a = m.M
	dO = Ax
ex:
	if dO != 0 {
		goto ey
	}
	am = 0
	ea = am
	eb = am
	ec = am
	ed = b
	bA = aH
	ee = f
	ef = g6
	eg = am
	eh = d
	ei = c
	ej = e
	ek = g7
	el = am
	em = am
	en = am
	eo = am
	ep = am
	eq = am
	er = h
	es = am
	et = am
	eu = am
	ev = am
	ew = am
	ex = dN
	goto g
ew:
	Ay = m.Env.PyObject_GetAttr(m, l0, pK)
	a = m.M
	dO = Ay
	goto ex
ey:
	Az = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	AA = m.G22
	if Az == AA {
		goto ez
	}
	fB = aH
	pQ = -2147483646
	jm = 0
	pR = b + 196
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jm
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dN
	j = Fn9244(m, fB, pR, pQ)
	a = m.M
	Fn9202(m, jm)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < pS {
		goto bQ
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = pT
	if pT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bQ:
	pU = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < pU {
		goto bR
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = pV
	if pV != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bR:
	pW = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pW {
		goto bS
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pX
	if pX != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bS:
	jn = 0
	if j == jn {
		t1 = jn
		goto bs
	}
	pY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	AB = m.G37
	if pY == AB {
		goto eB
	}
	AC = m.G32
	if pY != AC {
		goto eC
	}
eB:
	pZ = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p0 {
		hg = pZ
		jA = pZ
		ae = j
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p0 + 1
	p1 = 0
	hg = p1
	jA = p1
	ae = j
	goto ai
ez:
	jk = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < pM {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(jl))) = pM + 1
eD:
	pN = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < pN {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = pN + 1
eE:
	pO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pO {
		goto bT
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pP
	if pP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bT:
	fB = jk
	pQ = 3
	jm = jl
	pR = b + 192
	goto eA
eC:
	g8 = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if g8 == 0 {
		dP = 0
		f1 = dP
		f2 = dP
		f3 = 500
		f4 = jn
		f5 = dP
		f6 = dP
		f7 = dP
		f8 = dP
		f9 = j
		ga = h
		goto o
	}
	AD = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(AD)+112))
	if p2 != 0 {
		hg = p2
		jA = -1
		ae = g8
		goto ai
	}
	bL = 0
	hv = 500
	hw = bL
	hx = bL
	hy = bL
	hz = bL
	hA = bL
	hB = j
	hC = h
	hD = g8
	hE = bL
	hF = bL
	goto u
bD:
	aY = 526
	aZ = 0
	goto c
bE:
	aQ = 0
	tv = aQ
	tw = aQ
	tx = aQ
	ty = aD
	tz = jo
	tA = rd
	tB = aQ
	tC = aQ
	tD = re
	tE = aQ
	tF = aQ
	tG = aQ
	tH = aQ
	tI = aQ
	tJ = aQ
	goto bu
k:
	qq = 527
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[200])))
	bh = Fn9222(m, AV)
	a = m.M
	if bh != 0 {
		goto eF
	}
	aY = qq
	aZ = 0
	goto c
ej:
	AJ = m.Env.PyObject_GetAttr(m, l0, p3)
	a = m.M
	aD = AJ
	goto ek
el:
	qo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qo {
		goto k
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qp
	if qp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto k
em:
	AR = m.Env.PyObject_GetAttr(m, l0, qf)
	a = m.M
	bM = AR
	goto en
eo:
	qh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < qh {
		goto bU
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = qi
	if qi != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bU:
	qj = 0
	AS = m.G52
	AT = *(*int32)(unsafe.Add(a, uint32(AS)))
	Fn9271(m, AT, fC, qj)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(fC)))
	if !(qk <= 1073741823) {
		aY = 526
		aZ = qj
		goto c
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = ql
	an = 0
	qm = 526
	if ql == an {
		w6 = an
		w7 = an
		w8 = an
		w9 = b
		xa = f
		xb = qm
		xc = an
		xd = an
		xe = an
		xf = an
		xg = an
		xh = an
		xi = an
		xj = an
		xk = d
		xl = c
		xm = e
		xn = an
		xo = an
		xp = fC
		goto cP
	}
	qn = 0
	vN = qn
	vO = qm
	vP = qn
	vQ = an
	goto cT
eF:
	AW = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	AX = m.G22
	if AW == AX {
		goto eG
	}
	fD = 0
	bN = bh
	qv = b + 192 | 4
	qw = -2147483647
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	AY = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[222])))
	if bO == 0 {
		goto eI
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qx {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = qx + 1
eJ:
	n = m.Env.PyObject_Vectorcall(m, bN, qv, qw, bO)
	a = m.M
	Fn9202(m, fD)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qy {
		goto bV
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qz
	if qz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bV:
	qA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < qA {
		goto bW
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = qB
	if qB != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bW:
	jr = 0
	if n == jr {
		aY = qq
		aZ = jr
		goto c
	}
	qC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	AZ = m.G32
	if qC == AZ {
		goto eK
	}
	A0 = m.G37
	if qC != A0 {
		goto eL
	}
	qD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qD != 3 {
		fE = qD
		goto bX
	}
	qE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(qE)))
	qF = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < qF {
		js = qE
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = qF + 1
	A1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	js = A1
eM:
	ha = *(*int32)(unsafe.Add(a, uint32(js)+4))
	qG = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < qG {
		qH = js
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = qG + 1
	A2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	qH = A2
eN:
	jt = *(*int32)(unsafe.Add(a, uint32(qH)+8))
	qI = *(*int32)(unsafe.Add(a, uint32(jt)))
	if qI <= 1073741823 {
		jw = jt
		qQ = g9
		qR = qI
		qS = ha
		goto bY
	}
	fF = jt
	fG = g9
	fH = ha
bZ:
	qT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qT {
		a6 = fF
		bi = fG
		a7 = fH
		goto x
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qU
	if qU == 0 {
		q1 = fF
		q2 = fG
		q3 = fH
		q4 = n
		goto b0
	}
	a6 = fF
	bi = fG
	a7 = fH
x:
	Bg = m.G1
	he = Fn9382(m, Bg+879296, c, a7)
	a = m.M
	if he != 0 {
		goto eO
	}
	ra = 536
eP:
	aP = 0
	G = a7
	H = a6
	I = aP
	J = aP
	K = aP
	L = bi
	N = b
	O = f
	P = ra
	Q = jr
	R = aP
	S = aP
	T = aP
	U = aP
	V = aP
	W = aP
	X = aP
	Y = aP
	Z = d
	aa = c
	ab = e
	goto a
eG:
	jp = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	jq = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < qr {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = qr + 1
eQ:
	qs = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < qs {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = qs + 1
eR:
	qt = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qt {
		goto b1
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qu
	if qu != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b1:
	fD = jq
	bN = jp
	qv = b + 192
	qw = 2
	goto eH
aj:
	rb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < rb {
		goto b2
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = rc
	if rc != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b2:
	Bi = Fn9383(m)
	a = m.M
	if Bi != 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jy
	Bj = m.G1
	Bk = m.G26
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, Bj+41674, b+80)
	a = m.M
eS:
	ao = 0
	ey = ao
	ez = ao
	eA = ao
	eB = b
	eC = f
	eD = 527
	eE = dS
	eF = ao
	eG = ao
	eH = ao
	eI = ao
	eJ = ao
	eK = ao
	eL = ao
	eM = ao
	eN = d
	eO = c
	eP = e
	eQ = 0
	eR = ao
	eS = jx
	eT = ao
	eU = ao
	eV = ao
	goto m
eI:
	q9 = 527
	g = 0
	if fD == g {
		id = g
		ie = g
		ig = g
		ih = b
		ii = f
		ij = q9
		ik = bN
		il = g
		im = g
		in = g
		io = g
		ip = g
		iq = g
		ir = g
		is = g
		it = d
		iu = c
		iv = e
		iw = g
		ix = g
		iy = g
		goto cO
	}
	ea = g
	eb = g
	ec = g
	ed = b
	bA = fD
	ee = f
	ef = q9
	eg = bN
	eh = d
	ei = c
	ej = e
	ek = g
	el = g
	em = g
	en = g
	eo = g
	ep = g
	eq = g
	er = g
	es = g
	et = g
	eu = g
	ev = g
	ew = g
	ex = g
	goto g
b0:
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
	a6 = q1
	bi = q2
	a7 = q3
	goto x
eT:
	qV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qV {
		goto b3
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qW
	if qW != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b3:
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(Bb)+112))
	dS = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if dS != 0 {
		goto eU
	}
	qX = 0
	jx = qX
	jy = Ba + 21106
	jz = qX
	goto aj
b4:
	hs = 527
	ht = n
	hu = 0
	goto v
eL:
	aE = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if aE != 0 {
		goto eT
	}
	goto b4
bY:
	*(*int32)(unsafe.Add(a, uint32(jw))) = qR + 1
	fF = jw
	fG = qQ
	fH = qS
	goto bZ
eV:
	hb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	qN = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < qN {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = qN + 1
eW:
	hc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < qO {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = qO + 1
eX:
	jv = *(*int32)(unsafe.Add(a, uint32(n)+24))
	qP = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741824 <= qP {
		fF = jv
		fG = hb
		fH = hc
		goto bZ
	}
	jw = jv
	qQ = hb
	qR = qP
	qS = hc
	goto bY
bX:
	if fE < 4 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	A3 = m.G1
	A4 = m.G26
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, A3+104471, b+48)
	a = m.M
	goto b4
eK:
	qJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if qJ == 3 {
		goto eV
	}
	fE = qJ
	goto bX
eY:
	ju = 0
	qK = 527
	if fE < ju {
		hs = qK
		ht = n
		hu = ju
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fE
	qL = m.G1
	if fE == 1 {
		goto eZ
	}
	qM = 21106
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qL + qM
	A7 = m.G26
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)))
	A9 = m.Env.PyErr_Format(m, A8, qL+41674, b+64)
	a = m.M
	hs = qK
	ht = n
	hu = ju
	goto v
eZ:
	qM = 104795
	goto e0
eU:
	Bc = m.G1
	dT = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if dT == 0 {
		jx = 0
		jy = Bc + 104795
		jz = 1
		goto aj
	}
	Bd = m.G1
	fI = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	if fI == 0 {
		jx = dT
		jy = Bd + 21106
		jz = 2
		goto aj
	}
	qY = 0
	Be = m.T0[hd].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	Bf = Fn9381(m, Be, 3)
	a = m.M
	if !(qY <= Bf) {
		ar = 0
		ea = ar
		eb = ar
		ec = ar
		ed = b
		bA = fI
		ee = f
		ef = 527
		eg = dS
		eh = d
		ei = c
		ej = e
		ek = qY
		el = dT
		em = ar
		en = ar
		eo = ar
		ep = ar
		eq = ar
		er = ar
		es = ar
		et = ar
		eu = ar
		ev = ar
		ew = ar
		ex = aE
		goto g
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < qZ {
		a6 = fI
		bi = dS
		a7 = dT
		goto x
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q0
	if q0 != 0 {
		a6 = fI
		bi = dS
		a7 = dT
		goto x
	}
	q1 = fI
	q2 = dS
	q3 = dT
	q4 = aE
	goto b0
eO:
	q5 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < q5 {
		goto b5
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = q6
	if q6 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
b5:
	Bh = m.G1
	hf = Fn9382(m, Bh+879316, d, a6)
	a = m.M
	if hf == 0 {
		ra = 537
		goto eP
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if !(q7 <= 1073741823) {
		bP = 0
		sW = a6
		sX = bP
		sY = bi
		sZ = bP
		s0 = bP
		s1 = bP
		s2 = bP
		s3 = bP
		s4 = bP
		s5 = a7
		goto by
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = q8
	ad = 0
	if q8 != 0 {
		u = a7
		v = a6
		w = ad
		x = ad
		k = bi
		y = ad
		z = ad
		A = ad
		B = ad
		C = ad
		D = ad
		E = ad
		F = ad
		goto f
	}
	sL = a6
	sM = ad
	sN = bi
	sO = ad
	sP = ad
	sQ = ad
	sR = ad
	sS = ad
	sT = ad
	sU = a7
	sV = hf
	goto bz
e1:
	bm = 0
	cs = bm
	ct = bm
	cu = bm
	cv = b
	cw = f
	cx = jV
	cy = bm
	cz = bm
	cA = bW
	cB = bX
	cC = bY
	cD = j
	cE = h
	cF = bm
	cG = bm
	cH = d
	cI = c
	cJ = e
	cK = 0
	cL = ae
	cM = a8
	cN = bm
	goto i
b6:
	hv = rV
	hw = rW
	hx = 0
	hy = q
	hz = r
	hA = s
	hB = j
	hC = h
	hD = rX
	hE = as
	hF = rY
	goto u
b7:
	rV = rS
	rW = 0
	rX = rT
	rY = rU
	goto b6
w:
	rl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rl {
		goto b8
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rm
	if rm != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b8:
	rn = 0
	fJ = m.Env.PyObject_Size(m, j)
	a = m.M
	if fJ != -1 {
		goto e2
	}
	fO = 513
	fP = rn
y:
	rR = 0
	f1 = as
	f2 = rR
	f3 = fO
	f4 = fP
	f5 = rR
	f6 = q
	f7 = r
	f8 = s
	f9 = j
	ga = h
	goto o
ef:
	rj = m.T0[hg].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if rj != 0 {
		rZ = bQ
		a8 = rj
		goto eh
	}
	rk = m.Env.PyErr_Occurred(m)
	a = m.M
	if rk == 0 {
		goto w
	}
	Bq = m.G27
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)))
	Bs = Fn9259(m, rk, Br)
	a = m.M
	if Bs != 0 {
		goto e3
	}
	rS = 500
	rT = ae
	rU = 0
	goto b7
bA:
	*(*int32)(unsafe.Add(a, uint32(jD))) = ri + 1
	jE = jD
	goto bB
eg:
	if rf <= bQ {
		goto w
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ae+16+bQ<<2)))
	rh = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < rh {
		jE = jC
		goto bB
	}
	ri = rh
	jD = jC
	goto bA
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e2:
	Bt = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[193])))
	Bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(Bu)+72))
	if rp == 0 {
		goto e4
	}
	Bv = m.T0[rp].(func(*base.Module, int32, int32) int32)(m, l0, ro)
	a = m.M
	bj = Bv
e5:
	if bj != 0 {
		goto e6
	}
	fO = 514
	fP = rn
	goto y
e4:
	Bw = m.Env.PyObject_GetAttr(m, l0, ro)
	a = m.M
	bj = Bw
	goto e5
e6:
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[219])))
	dU = Fn9222(m, By)
	a = m.M
	if dU == 0 {
		rS = 514
		rT = bj
		rU = 0
		goto b7
	}
	rq = 0
	rr = Fn9404(m, bj, dU)
	a = m.M
	if rq <= rr {
		goto e7
	}
	jH = dU
	jI = 514
	jJ = rq
	jK = bj
b9:
	fM = 0
	tl = fM
	tm = as
	tn = fM
	to = jH
	tp = jI
	tq = jJ
	tr = fM
	ts = fM
	tt = jK
	tu = fM
	goto bv
ca:
	rV = 515
	rW = 0
	rX = fK
	rY = rQ
	goto b6
ak:
	fN = 0
	wk = fN
	wl = as
	wm = fN
	wn = aW
	wo = jL
	wp = d
	wq = c
	wr = jM
	ws = fN
	wt = fN
	wu = fN
	wv = h
	ww = j
	wx = s
	wy = r
	wz = q
	goto cL
e7:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rs {
		goto cb
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rt
	if rt != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cb:
	ru = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ru {
		goto cc
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = rv
	if rv != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cc:
	if rr == 0 {
		goto e8
	}
	if fJ != 1 {
		goto e9
	}
	Bz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if Bz == 0 {
		goto fa
	}
	BA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(BA)))
	rw = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < rw {
		aJ = hi
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = rw + 1
	aJ = hi
al:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR != 0 {
		goto fb
	}
	rC = 0
	f1 = as
	f2 = rC
	f3 = 516
	f4 = rC
	f5 = aJ
	f6 = q
	f7 = r
	f8 = s
	f9 = j
	ga = h
	goto o
e8:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW != 0 {
		goto fc
	}
	fO = 519
	fP = 0
	goto y
e9:
	fK = m.Env.PyDict_New(m)
	a = m.M
	if fK != 0 {
		goto fd
	}
	fO = 515
	fP = 0
	goto y
fa:
	rx = 0
	ry = Fn9372(m, h, rx)
	a = m.M
	if ry != 0 {
		aJ = ry
		goto al
	}
	fO = 515
	fP = rx
	goto y
fd:
	rz = 0
	rA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[205])))
	BC = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[206])))
	BD = m.Env.PyDict_SetItem(m, fK, BB, BC)
	a = m.M
	if BD < rz {
		rQ = rz
		goto ca
	}
	rB = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[207])))
	BG = m.Env.PyDict_SetItem(m, fK, BF, h)
	a = m.M
	if BG < rB {
		rQ = rB
		goto ca
	}
	aJ = fK
	goto al
fb:
	rD = 516
	bS = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bS == 0 {
		dV = 0
		kD = dV
		kE = as
		kF = dV
		kG = bR
		kH = rD
		kI = d
		kJ = c
		kK = dV
		kL = dV
		kM = dV
		kN = dV
		kO = h
		kP = j
		kQ = s
		kR = r
		kS = q
		kT = aJ
		goto an
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rE {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rE + 1
fe:
	BH = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(BH))) = aJ
	rF = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[223])))
	BK = m.Env.PyDict_SetItem(m, bR, BJ, bS)
	a = m.M
	if !(rF <= BK) {
		fL = 0
		tK = fL
		tL = as
		tM = fL
		tN = bR
		tO = rD
		tP = rF
		tQ = fL
		tR = fL
		tS = bS
		tT = fL
		tU = h
		tV = j
		tW = s
		tX = r
		tY = q
		tZ = aJ
		goto bt
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if !(rG <= 1073741823) {
		hj = 0
		s7 = hj
		s8 = hj
		s9 = as
		ta = bR
		tb = aJ
		tc = q
		td = r
		te = s
		tf = j
		tg = h
		th = hj
		ti = hj
		goto bx
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = rH
	bk = 0
	if rH == bk {
		sL = bk
		sM = as
		sN = bR
		sO = aJ
		sP = q
		sQ = r
		sR = s
		sS = j
		sT = h
		sU = bk
		sV = bS
		goto bz
	}
	u = bk
	v = bk
	w = bk
	x = as
	k = bR
	y = aJ
	z = q
	A = r
	B = s
	C = j
	D = h
	E = bk
	F = bk
	goto f
fc:
	jF = 0
	jG = 519
	rI = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[205])))
	BM = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[206])))
	BN = m.Env.PyDict_SetItem(m, aW, BL, BM)
	a = m.M
	if BN < jF {
		jL = jG
		jM = jF
		goto ak
	}
	dW = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if dW == 0 {
		jL = 520
		jM = jF
		goto ak
	}
	rJ = 0
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[224])))
	BQ = m.Env.PyDict_SetItem(m, aW, BP, dW)
	a = m.M
	if BQ < rJ {
		jH = aW
		jI = jG
		jJ = rJ
		jK = dW
		goto b9
	}
	rK = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < rK {
		goto cd
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = rL
	if rL != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
cd:
	dX = m.Env.PyLong_FromSsize_t(m, fJ)
	a = m.M
	if dX == 0 {
		jL = 521
		jM = 0
		goto ak
	}
	rM = 0
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[225])))
	BT = m.Env.PyDict_SetItem(m, aW, BS, dX)
	a = m.M
	if BT < rM {
		jH = aW
		jI = jG
		jJ = rM
		jK = dX
		goto b9
	}
	rN = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < rN {
		goto ce
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = rO
	if rO != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
ce:
	if fJ < 1 {
		goto ff
	}
	rP = 0
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[207])))
	BW = m.Env.PyObject_SetItem(m, aW, BV, h)
	a = m.M
	if !(rP <= BW) {
		bT = 0
		G = bT
		H = bT
		I = bT
		J = as
		K = bT
		L = aW
		N = b
		O = f
		P = 524
		Q = rP
		R = bT
		S = q
		T = r
		U = s
		V = j
		W = h
		X = bT
		Y = bT
		Z = d
		aa = c
		ab = e
		goto a
	}
ff:
	dY = 0
	u = dY
	v = dY
	w = dY
	x = as
	k = aW
	y = dY
	z = q
	A = r
	B = s
	C = j
	D = h
	E = dY
	F = dY
	goto f
ei:
	BZ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	B0 = m.G22
	if BZ == B0 {
		goto fg
	}
	r4 = -2147483647
	hk = 0
	r5 = b + 192 | 4
	dZ = bl
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hk
	B1 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[201])))
	if bU == 0 {
		sc = hk
		sd = dZ
		goto fi
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r6 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = r6 + 1
fj:
	t = m.Env.PyObject_Vectorcall(m, dZ, r5, r4, bU)
	a = m.M
	Fn9202(m, hk)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r7 {
		goto cf
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r8
	if r8 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cf:
	r9 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < r9 {
		goto cg
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = sa
	if sa != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cg:
	if t != 0 {
		goto fk
	}
	sb = 0
	sc = sb
	sd = sb
fi:
	bV = 0
	cs = bV
	ct = bV
	cu = bV
	cv = b
	cw = f
	cx = 501
	cy = sc
	cz = bV
	cA = q
	cB = r
	cC = s
	cD = j
	cE = h
	cF = bV
	cG = bV
	cH = d
	cI = c
	cJ = e
	cK = bV
	cL = ae
	cM = a8
	cN = sd
	goto i
fg:
	jO = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	r0 = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < r0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jP))) = r0 + 1
fl:
	r1 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < r1 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(jO))) = r1 + 1
fm:
	r2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < r2 {
		goto ch
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = r3
	if r3 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ch:
	r4 = 2
	hk = jP
	r5 = b + 192
	dZ = jO
	goto fh
fk:
	se = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B2 = m.G32
	if se == B2 {
		goto fn
	}
	B3 = m.G37
	if se != B3 {
		goto fo
	}
	sf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sf != 3 {
		fQ = sf
		goto ci
	}
	sg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(sg)))
	sh = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < sh {
		jQ = sg
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = sh + 1
	B4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jQ = B4
fp:
	hm = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	si = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < si {
		sj = jQ
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = si + 1
	B5 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sj = B5
fq:
	jR = *(*int32)(unsafe.Add(a, uint32(sj)+8))
	sk = *(*int32)(unsafe.Add(a, uint32(jR)))
	if sk <= 1073741823 {
		jU = jR
		ss = sk
		st = hm
		su = hl
		goto cj
	}
	fR = jR
	fS = hm
	fT = hl
ck:
	sv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sv {
		bW = fR
		bX = fS
		bY = fT
		goto z
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sw
	if sw == 0 {
		sD = t
		sE = fR
		sF = fS
		sG = fT
		goto cl
	}
	bW = fR
	bX = fS
	bY = fT
z:
	Fn9202(m, s)
	a = m.M
	Fn9202(m, r)
	a = m.M
	Fn9202(m, q)
	a = m.M
	Cj = m.G1
	hq = Fn9382(m, Cj+879296, c, bX)
	a = m.M
	if hq != 0 {
		goto fr
	}
	jV = 509
cm:
	goto e1
cl:
	m.Env.X_Py_Dealloc(m, sD)
	a = m.M
	bW = sE
	bX = sF
	bY = sG
	goto z
fs:
	sx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sx {
		goto cn
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sy
	if sy != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cn:
	Cd = m.G1
	Ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(Ce)+112))
	d0 = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if d0 != 0 {
		goto ft
	}
	sz = 0
	jW = sz
	jX = Cd + 21106
	jY = sz
	goto ah
co:
	jZ = 501
	j0 = 0
	goto ag
fo:
	aF = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if aF != 0 {
		goto fs
	}
	goto co
cj:
	*(*int32)(unsafe.Add(a, uint32(jU))) = ss + 1
	fR = jU
	fS = st
	fT = su
	goto ck
fu:
	hn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	sp = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < sp {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = sp + 1
fv:
	ho = *(*int32)(unsafe.Add(a, uint32(t)+20))
	sq = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < sq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = sq + 1
fw:
	jT = *(*int32)(unsafe.Add(a, uint32(t)+24))
	sr = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741824 <= sr {
		fR = jT
		fS = ho
		fT = hn
		goto ck
	}
	jU = jT
	ss = sr
	st = ho
	su = hn
	goto cj
ci:
	if fQ < 4 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	B6 = m.G1
	B7 = m.G26
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	B9 = m.Env.PyErr_Format(m, B8, B6+104471, b+96)
	a = m.M
	goto co
fn:
	sl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if sl == 3 {
		goto fu
	}
	fQ = sl
	goto ci
fx:
	jS = 0
	sm = 501
	if fQ < jS {
		jZ = sm
		j0 = jS
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fQ
	sn = m.G1
	if fQ == 1 {
		goto fy
	}
	so = 21106
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = sn + so
	Ca = m.G26
	Cb = *(*int32)(unsafe.Add(a, uint32(Ca)))
	Cc = m.Env.PyErr_Format(m, Cb, sn+41674, b+112)
	a = m.M
	jZ = sm
	j0 = jS
	goto ag
fy:
	so = 104795
	goto fz
ft:
	Cf = m.G1
	d1 = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if d1 == 0 {
		jW = 1
		jX = Cf + 104795
		jY = 0
		goto ah
	}
	Cg = m.G1
	fU = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	if fU == 0 {
		jW = 2
		jX = Cg + 21106
		jY = d1
		goto ah
	}
	sA = 0
	Ch = m.T0[hp].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	Ci = Fn9381(m, Ch, 3)
	a = m.M
	if !(sA <= Ci) {
		vx = 501
		vy = fU
		vz = sA
		vA = q
		vB = r
		vC = s
		vD = j
		vE = h
		vF = aF
		vG = d1
		vH = ae
		vI = a8
		vJ = d0
		goto aF
	}
	sB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < sB {
		bW = fU
		bX = d1
		bY = d0
		goto z
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = sC
	if sC != 0 {
		bW = fU
		bX = d1
		bY = d0
		goto z
	}
	sD = aF
	sE = fU
	sF = d1
	sG = d0
	goto cl
fr:
	sH = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < sH {
		goto cp
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = sI
	if sI != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
cp:
	Ck = m.G1
	hr = Fn9382(m, Ck+879316, d, bW)
	a = m.M
	if hr == 0 {
		jV = 510
		goto cm
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < sJ {
		goto cq
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = sK
	if sK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
cq:
	Cl = Fn9405(m, h, bY)
	a = m.M
	if Cl != -1 {
		q = bW
		bQ = rZ
		r = bX
		as = a8
		s = bY
		goto ee
	}
	jV = 511
	goto cm
am:
	b1 = 0
	cO = a5
	cP = a4
	cQ = al
	cR = b
	cS = f
	cT = j6
	cU = j7
	cV = b1
	cW = b1
	cX = b1
	cY = b1
	cZ = b1
	c0 = b1
	c1 = ah
	c2 = aj
	c3 = d
	c4 = c
	c5 = e
	c6 = ag
	c7 = bp
	c8 = b1
	c9 = j8
	goto n
cr:
	j6 = t4
	j7 = 0
	j8 = uq
	goto am
s:
	CD = m.G12
	if al == CD {
		goto cs
	}
	CE = m.G11
	if al == CE {
		goto cs
	}
	CF = m.G5
	if al != CF {
		goto fA
	}
cs:
	CG = m.G12
	uo = base.B2i32(al == CG)
fB:
	if uo == 0 {
		goto ct
	}
	up = 0
	CH = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+uint32(_consts[226])))
	CJ = m.Env.PyObject_SetItem(m, ag, CI, al)
	a = m.M
	if up <= CJ {
		goto ct
	}
	fX = 496
	fY = up
	goto j
dA:
	j1 = 0
	t4 = 493
	Cr = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[227])))
	bq = Fn9222(m, Cs)
	a = m.M
	if bq == j1 {
		uq = j1
		goto cr
	}
	Ct = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[228])))
	Cu = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	t6 = *(*int32)(unsafe.Add(a, uint32(Cu)+72))
	if t6 == 0 {
		goto fC
	}
	Cv = m.T0[t6].(func(*base.Module, int32, int32) int32)(m, bq, t5)
	a = m.M
	a9 = Cv
fD:
	if a9 == 0 {
		j6 = t4
		j7 = bq
		j8 = j1
		goto am
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < t7 {
		goto cu
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = t8
	if t8 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cu:
	Cx = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	Cy = m.G22
	if Cx == Cy {
		goto fE
	}
	ud = -2147483647
	fW = a9
	j4 = 0
	ue = b + 196
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j4
	d3 = Fn9244(m, fW, ue, ud)
	a = m.M
	Fn9202(m, j4)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < uf {
		goto cv
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = ug
	if ug != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
cv:
	j5 = 0
	if d3 == j5 {
		uq = j5
		goto cr
	}
	Cz = m.Env.PyDict_SetItem(m, bp, d3, al)
	a = m.M
	if 0 <= Cz {
		goto fG
	}
	ba = 0
	eW = a5
	eX = a4
	eY = al
	eZ = b
	e0 = f
	e1 = 493
	e2 = ba
	e3 = ba
	e4 = ba
	e5 = ba
	e6 = ba
	e7 = ba
	e8 = ba
	e9 = ah
	fa = aj
	fb = d
	fc = c
	fd = e
	fe = ag
	ff = ba
	fg = d3
	fh = bp
	fi = ba
	fj = j5
	goto S
fC:
	Cw = m.Env.PyObject_GetAttr(m, bq, t5)
	a = m.M
	a9 = Cw
	goto fD
fE:
	j2 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	j3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	t9 = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < t9 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = t9 + 1
fH:
	ua = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < ua {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = ua + 1
fI:
	ub = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ub {
		goto cw
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = uc
	if uc != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cw:
	ud = 2
	fW = j2
	j4 = j3
	ue = b + 192
	goto fF
fG:
	uh = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uh {
		goto cx
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ui
	if ui != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cx:
	uj = 0
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[229])))
	CC = m.Env.PyObject_SetItem(m, ag, CB, bp)
	a = m.M
	if !(uj <= CC) {
		j6 = 493
		j7 = 0
		j8 = uj
		goto am
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < uk {
		goto s
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ul
	if ul != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto s
fA:
	um = 0
	un = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if um <= un {
		uo = un
		goto fB
	}
	fX = 494
	fY = um
	goto j
ct:
	b0 = 0
	u = a5
	v = a4
	w = al
	x = b0
	k = ag
	y = b0
	z = b0
	A = b0
	B = b0
	C = b0
	D = b0
	E = ah
	F = aj
	goto f
c0:
	CS = m.Env.PyObject_GetAttr(m, l0, uJ)
	a = m.M
	bs = CS
	goto c1
c2:
	CT = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[230])))
	CU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(CU)+72))
	if uN == 0 {
		goto fJ
	}
	CV = m.T0[uN].(func(*base.Module, int32, int32) int32)(m, l0, uM)
	a = m.M
	b3 = CV
fK:
	if b3 != 0 {
		goto fL
	}
	uO = 0
	cO = u
	cP = v
	cQ = w
	cR = b
	cS = f
	cT = 540
	cU = uO
	cV = y
	cW = z
	cX = A
	cY = B
	cZ = C
	c0 = D
	c1 = E
	c2 = F
	c3 = d
	c4 = c
	c5 = e
	c6 = k
	c7 = bs
	c8 = x
	c9 = uO
	goto n
fJ:
	CW = m.Env.PyObject_GetAttr(m, l0, uM)
	a = m.M
	b3 = CW
	goto fK
fL:
	uP = 0
	uQ = Fn9406(m, bs, b3)
	a = m.M
	if uP <= uQ {
		goto fM
	}
	u2 = b3
	u3 = 540
	u4 = uP
	u5 = bs
fN:
	lc = u
	ld = x
	le = F
	lf = u2
	lg = u3
	lh = d
	li = c
	lj = k
	lk = u4
	ll = w
	lm = v
	ln = u5
	lo = 0
	lp = E
	lq = D
	lr = C
	ls = B
	lt = A
	lu = z
	lv = y
	goto ap
l:
	f0 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f0 != 0 {
		goto fO
	}
	G = u
	H = v
	I = w
	J = x
	K = d5
	L = k
	N = b
	O = f
	P = 548
	Q = d6
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fP:
	u6 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < u6 {
		goto cy
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = u7
	if u7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cy:
	u8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < u8 {
		goto cz
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = u9
	if u9 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
cz:
	C3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(C3)+72))
	if u1 == 0 {
		goto fQ
	}
	C4 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[199])))
	if hG == 0 {
		goto fR
	}
	C5 = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, l0, va)
	a = m.M
	ku = C5
fS:
	if ku != 0 {
		aX = ku
		goto cA
	}
	vb = 0
	G = u
	H = v
	I = w
	J = x
	K = vb
	L = k
	N = b
	O = f
	P = 542
	Q = vb
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fM:
	uR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < uR {
		goto cB
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = uS
	if uS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cB:
	uT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < uT {
		goto cC
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = uU
	if uU != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cC:
	if uQ == 0 {
		uV = 0
		d5 = uV
		d6 = uV
		goto l
	}
	CX = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[193])))
	CY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uX = *(*int32)(unsafe.Add(a, uint32(CY)+72))
	if uX == 0 {
		goto fT
	}
	CZ = m.T0[uX].(func(*base.Module, int32, int32) int32)(m, l0, uW)
	a = m.M
	bt = CZ
fU:
	if bt != 0 {
		goto fV
	}
	uY = 0
	G = u
	H = v
	I = w
	J = x
	K = uY
	L = k
	N = b
	O = f
	P = 541
	Q = uY
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fT:
	C0 = m.Env.PyObject_GetAttr(m, l0, uW)
	a = m.M
	bt = C0
	goto fU
fV:
	uZ = 541
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[219])))
	d4 = Fn9222(m, C2)
	a = m.M
	if d4 == 0 {
		kU = u
		kV = x
		kW = F
		kX = bt
		kY = uZ
		kZ = d
		k0 = c
		k1 = k
		k2 = 0
		k3 = w
		k4 = v
		k5 = E
		k6 = D
		k7 = C
		k8 = B
		k9 = A
		la = z
		lb = y
		goto ao
	}
	u0 = 0
	u1 = Fn9404(m, bt, d4)
	a = m.M
	if u0 <= u1 {
		goto fP
	}
	u2 = bt
	u3 = uZ
	u4 = u0
	u5 = d4
	goto fN
cA:
	Da = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[231])))
	at = Fn9390(m, aX, Db)
	a = m.M
	if at != 0 {
		goto fW
	}
	G = u
	H = v
	I = w
	J = x
	K = aX
	L = k
	N = b
	O = f
	P = 545
	Q = 0
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fQ:
	C7 = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[230])))
	if hG == 0 {
		goto fX
	}
	C8 = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, l0, vc)
	a = m.M
	kv = C8
fY:
	if kv != 0 {
		aX = kv
		goto cA
	}
	vd = 0
	G = u
	H = v
	I = w
	J = x
	K = vd
	L = k
	N = b
	O = f
	P = 544
	Q = vd
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
fR:
	C6 = m.Env.PyObject_GetAttr(m, l0, va)
	a = m.M
	ku = C6
	goto fS
fX:
	C9 = m.Env.PyObject_GetAttr(m, l0, vc)
	a = m.M
	kv = C9
	goto fY
fW:
	Dc = m.G12
	if at == Dc {
		goto cD
	}
	Dd = m.G11
	if at == Dd {
		goto cD
	}
	De = m.G5
	if at != De {
		goto fZ
	}
cD:
	Df = m.G12
	vf = base.B2i32(at == Df)
f0:
	if vf == 0 {
		d5 = aX
		d6 = at
		goto l
	}
	vg = 547
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[232])))
	bu = Fn9222(m, Dh)
	a = m.M
	if bu == 0 {
		G = u
		H = v
		I = w
		J = x
		K = aX
		L = k
		N = b
		O = f
		P = vg
		Q = at
		R = y
		S = z
		T = A
		U = B
		V = C
		W = D
		X = E
		Y = F
		Z = d
		aa = c
		ab = e
		goto a
	}
	Di = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Dj = m.G22
	if Di == Dj {
		goto f1
	}
	fZ = bu
	vl = b + 192 | 4
	ky = 0
	vm = -2147483645
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ky
	hH = Fn9244(m, fZ, vl, vm)
	a = m.M
	Fn9202(m, ky)
	a = m.M
	vn = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < vn {
		goto cE
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = vo
	if vo != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
cE:
	if hH == 0 {
		G = u
		H = v
		I = w
		J = x
		K = aX
		L = k
		N = b
		O = f
		P = vg
		Q = at
		R = y
		S = z
		T = A
		U = B
		V = C
		W = D
		X = E
		Y = F
		Z = d
		aa = c
		ab = e
		goto a
	}
	vp = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < vp {
		d5 = aX
		d6 = at
		goto l
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = vq
	if vq != 0 {
		d5 = aX
		d6 = at
		goto l
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	d5 = aX
	d6 = at
	goto l
fZ:
	ve = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= ve {
		vf = ve
		goto f0
	}
	G = u
	H = v
	I = w
	J = x
	K = aX
	L = k
	N = b
	O = f
	P = 546
	Q = at
	R = y
	S = z
	T = A
	U = B
	V = C
	W = D
	X = E
	Y = F
	Z = d
	aa = c
	ab = e
	goto a
f1:
	kw = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	vh = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < vh {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = vh + 1
f3:
	vi = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < vi {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(kw))) = vi + 1
f4:
	vj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < vj {
		goto cF
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = vk
	if vk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cF:
	fZ = kw
	vl = b + 192
	ky = kx
	vm = 4
	goto f2
fO:
	vr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < vr {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = vr + 1
f5:
	*(*int32)(unsafe.Add(a, uint32(f0)+16)) = k
	vs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < vs {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = vs + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(f0)+20)) = c
	vt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < vt {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = vt + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(f0)+24)) = d
	gy = u
	gz = v
	gA = w
	gB = x
	gC = d5
	gD = k
	xr = b
	xs = f0
	gE = d6
	gF = y
	gG = z
	gH = A
	gI = B
	gJ = C
	gK = D
	gL = E
	gM = F
	gN = d
	gO = c
	gP = e
	goto cH
}
