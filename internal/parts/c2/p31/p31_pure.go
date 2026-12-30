//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p30"
	"unsafe"
)

func Fn2910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G15
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+72517)
	a = m.M
	return 0
}
func Fn4319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4121(m, pp+25960, l, pp+3506)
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
	pV = m.G18
	if D == pV {
		goto br
	}
	pW = m.G17
	if D == pW {
		goto br
	}
	pX = m.G5
	if D != pX {
		goto dl
	}
br:
	pY = m.G18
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
	p2 = m.G14
	if gd == p2 {
		goto dp
	}
	p3 = m.G13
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
	p6 = m.G14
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
	qb = m.G26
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
	qq = m.G12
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
	bO = Fn4130(m, az, cH, cG)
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
	rn = m.G12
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
	bX = Fn4130(m, aG, c0, cZ)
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
	p8 = m.G25
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = Fn4159(m, gq, p9)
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
	qi = m.G10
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
	qe = m.G26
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
	Fn4122(m, bT, b+44, b+40, b+36)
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
	rf = m.G22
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
	qt = m.G58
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
	qv = Fn4135(m, aA, ac)
	a = m.M
	eB = qv
bL:
	if eB == 0 {
		ad = cJ
		goto f
	}
ai:
	hj = m.G1
	Fn4121(m, hj+25960, 1039, hj+3506)
	a = m.M
	Fn4122(m, cF, b+84, b+76, b+80)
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
	z = Fn4130(m, aB, b+52, -2147483647)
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
	qI = m.G27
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
	qV = m.G27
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
	bR = Fn4261(m, b+48, 4, q9+ra+23, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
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
	qB = m.G24
	eB = base.B2i32(ac == qB)
	goto bL
ea:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto ej
	}
	qF = m.G22
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, hm, qG)
	a = m.M
	if qH == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	hn = Fn4134(m, eC)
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
	qJ = m.G26
	if eD != qJ {
		goto ek
	}
	qK = m.G26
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
	qN = m.G10
	if eD == qN {
		qO = m.G10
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
	qW = m.G26
	if eF != qW {
		goto el
	}
	qX = m.G26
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
	q0 = m.G10
	if eF == q0 {
		q1 = m.G10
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
	eG = Fn4134(m, ex)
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
	rs = m.G22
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
	eO = Fn4134(m, eN)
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
	rA = m.G12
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
	H = Fn4130(m, b0, i2, i3)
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
	rB = m.G14
	if ja == rB {
		goto ew
	}
	rC = m.G13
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
	rG = m.G14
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
	rM = m.G26
	if rL == rM {
		e = c7
		goto eD
	}
	jw = 0
	rN = Fn4306(m, b+92)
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
	rQ = m.G26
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
	s5 = m.G12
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
	ck = Fn4130(m, aS, dB, dA)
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
	s6 = m.G14
	if l8 == s6 {
		goto eM
	}
	s7 = m.G13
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
	ta = m.G14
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
	tm = m.G26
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
	tB = m.G12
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
	cr = Fn4130(m, aW, dJ, dI)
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
	Fn4122(m, cx, b+24, b+28, b+32)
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
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = Fn4159(m, jl, rJ)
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
	b6 = Fn4131(m, h, e2, e2)
	a = m.M
	if b6 == e2 {
		goto fk
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r4 = m.G12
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
	b7 = Fn4130(m, aL, da, c9)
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
	s3 = m.G12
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
	ci = Fn4130(m, aR, dz, dy)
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
	rT = m.G10
	if jA == rT {
		uU = *(*float64)(unsafe.Add(a, uint32(e)+8))
		eW = base.F64_ne(uU, float64(1))
		goto b6
	}
	jB = 0
	rU = m.Env.PyObject_RichCompare(m, e, jz, int32(3))
	a = m.M
	jC = Fn4224(m, rU)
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
	rX = m.G22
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
	eY = Fn4134(m, eX)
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
	Fn4122(m, ce, b+44, b+40, b+36)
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
	cb = Fn4261(m, b+48, 4, sS+sT+23, kF<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kF)>>(uint(kI)%32))&kJ|(kE<<(uint(kG)%32)>>(uint(kH)%32)+int32(uint32(kE)>>(uint(kI)%32))&kJ))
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
	sN = m.G22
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
	r9 = m.G58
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
	sb = Fn4135(m, aM, aj)
	a = m.M
	fa = sb
cE:
	if fa == 0 {
		al = df
		goto j
	}
be:
	kq = m.G1
	Fn4121(m, kq+25960, 1060, kq+3506)
	a = m.M
	Fn4122(m, c8, b+92, b+88, b+72)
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
	A = Fn4130(m, aN, b+52, -2147483647)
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
	sh = m.G24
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
	sl = m.G22
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	sn = m.Env.PyErr_GivenExceptionMatches(m, kt, sm)
	a = m.M
	if sn == 0 {
		goto cz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fK:
	ku = Fn4134(m, fb)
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
	so = m.G27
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
	sB = m.G27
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
	sp = m.G26
	if fc != sp {
		goto fO
	}
	sq = m.G26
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
	st = m.G10
	if fc == st {
		su = m.G10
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
	sC = m.G26
	if fe != sC {
		goto fP
	}
	sD = m.G26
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
	sG = m.G10
	if fe == sG {
		sH = m.G10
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
	ff = Fn4134(m, e5)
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
	tC = m.G58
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
	tE = Fn4135(m, aX, ar)
	a = m.M
	fH = tE
cO:
	if fH == 0 {
		cz = dL
		goto g
	}
bk:
	nm = m.G1
	Fn4121(m, nm+25960, 1053, nm+3506)
	a = m.M
	Fn4122(m, dH, b+88, b+84, b+72)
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
	B = Fn4130(m, aY, b+52, -2147483647)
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
	tR = m.G27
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
	t4 = m.G27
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
	cu = Fn4261(m, b+48, 4, ui+uj+23, nA<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nA)>>(uint(nD)%32))&nE|(nz<<(uint(nB)%32)>>(uint(nC)%32)+int32(uint32(nz)>>(uint(nD)%32))&nE))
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
	tl = m.G12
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
	cn = Fn4130(m, aT, dG, dF)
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
	tc = m.G25
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn4159(m, mh, td)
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
	th = m.G22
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
	fv = Fn4134(m, fu)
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
	tt = m.G10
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
	tp = m.G26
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
	tK = m.G24
	fH = base.B2i32(ar == tK)
	goto cO
fX:
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np == 0 {
		goto gs
	}
	tO = m.G22
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, np, tP)
	a = m.M
	if tQ == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gs:
	nq = Fn4134(m, fI)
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
	tS = m.G26
	if fJ != tS {
		goto gt
	}
	tT = m.G26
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
	tW = m.G10
	if fJ == tW {
		tX = m.G10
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
	t5 = m.G26
	if fL != t5 {
		goto gv
	}
	t6 = m.G26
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
	t9 = m.G10
	if fL == t9 {
		ua = m.G10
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
	ux = m.G33
	oe = m.T0[od].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	if ux != oe {
		C = oe
		goto b
	}
	uy = m.G33
	of = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < of {
		goto x
	}
	uz = m.G33
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(uz))) = og
	if og != 0 {
		goto x
	}
	uA = m.G33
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
	uG = m.G15
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_Format(m, uH, uF+125165, b)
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
	uu = m.G26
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
func Fn6061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hH, b, dw, hI, bE, dx, cB, dy, cC, dz, hJ, hK, cD, dA, cE, dB int32
	var bF, hL, hM, hN, hO, hP, dC, cF, cG, dD, hQ, dE, dF, cH, au, av int32
	var hR, hS, hT, hU, dG, hV, k, dH, hW, hX, Y, dI, hY, hZ, h, dJ int32
	var dK, dL, dM, dN, dO, d, dP, h0, h1, dQ, dR, dS, bG, h2, dT, aw int32
	var cI, i, bH, aM, cJ, c, j, bI, bJ, h3, h4, dU, h5, cK, dV, cL int32
	var dW, dX, cM, cN, dY, dZ, h6, h7, h8, d0, d1, bK, h9, d2, ia, cO int32
	var ib, aN, d3, d4, ic, id, ie, d5, D, ig, d6, ih, d7, ii, ij, E int32
	var cP, d8, d9, ik, il, aO, aP, ea, eb, cQ, cR, ec, ed, Z, S, bL int32
	var bM, ee, ef, eg, eh, ei, ej, ek, cS, im, cT, el, em, g, cU, cV int32
	var en, eo, in, ep, bN, aQ, n, cW, eq, io, e, er, es, et, eu, ip int32
	var cX, iq, aR, ev, ew, ir, is, it, ex, l, ey, iu, cY, iv, aS, ez int32
	var eA, iw, ix, iy, eB, T, eC, bO, aT, eD, eE, iz, iA, aU, eF, eG int32
	var eH, eI, cZ, iB, iC, c0, c1, eJ, eK, eL, eM, eN, ax, aV, eO, y int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, ay, eX, eY, iD, iE, F, eZ, c2 int32
	var e0, e1, e2, e3, e4, iF, e5, o, e6, e7, e8, bP, e9, iG, iH, fa int32
	var bQ, fb, iI, iJ, iK, fc, fd, fe, iL, iM, bR, c3, bS, ff, fg, iN int32
	var c4, iO, aW, fh, fi, iP, iQ, iR, fj, G, iS, fk, iT, fl, iU, iV int32
	var H, fm, fn, iW, iX, c5, c6, fo, fp, fq, fr, aX, fs, az, ft, fu int32
	var fv, fw, fx, fy, bT, aY, aZ, a0, fz, I, z, J, K, fA, iY, c7 int32
	var iZ, a1, fB, fC, i0, i1, i2, fD, L, i3, fE, i4, fF, i5, i6, N int32
	var c8, fG, fH, i7, i8, c9, da, fI, fJ, fK, fL, a2, fM, fN, aA, bU int32
	var fO, fP, fQ, fR, fS, fT, U, V, W, p, fU, i9, db, ja, a3, fV int32
	var fW, jb, jc, jd, fX, O, je, fY, jf, fZ, jg, jh, P, bV, f0, f1 int32
	var ji, jj, dc, dd, f2, f3, f4, f5, aB, f6, f7, a4, bW, f8, f9, ga int32
	var gb, gc, gd, Q, ge, f, A, gf, gg, gh, jk, de, jl, a5, gi, gj int32
	var gk, jm, jn, jo, df, jp, dg, a6, gl, gm, jq, dh, jr, a7, gn, gp int32
	var gq, js, jt, ju, di, jv, dj, a8, gr, gs, jw, jx, R, gt, gu, gv int32
	var gw, gx, bX, gy, jy, jz, gz, gA, gB, a9, ba, bb, bc, bd, be, bf int32
	var bg, gC, gD, gE, gF, gG, gH, bY, bZ, b0, b1, dk, dl, dm, dn, do int32
	var dp, dq, dr, gI, gJ, gK, gL, gM, gN, gO, gP, ds, bh, bi, bj, bk int32
	var bl, aC, bm, bn, bo, bp, bq, gQ, gR, dt, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, gS, gT, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, gU, gV int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, gW, gX, gY, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, q, r, s, t int32
	var u, v, w, x, B, hc, du, hd, he, hf, hg, hh, hi, dv, cq, cr int32
	var cs, ct, cu, cv, hj, aD, aE, aF, aG, aH, aI, aJ, aK, aL, hk, hl int32
	var am, an, ao, ap, aq, ar, as, at, hm, hn, ho, hp, hq, hr, hs, ht int32
	var hu, hv, hw, hx, C, X, cw, hy, hz, cx, hA, hB, bB, cy, jA, jB int32
	var jC, cz, hC, hD, cA, hE, hF, hG, bC, bD int32
	var jD int64
	_, _ = hN, jC
	hH = m.G0
	b = hH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	jD = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jD
	if l3 == 0 {
		goto S
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bE < 0 {
		goto g
	}
	if bE == 0 {
		goto S
	}
	dx = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto T
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF + 80129
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF + 27635
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bF+124861, b)
	a = m.M
h:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == 0 {
		goto t
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hE {
		goto t
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hF
	if hF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
t:
	hG = m.G1
	Fn5700(m, hG+80078, 1421, hG+3818)
	a = m.M
	bC = b
	bD = 0
i:
	m.G0 = bC + 80
	return bD
g:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cz == 0 {
		goto h
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hC {
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hD
	if hD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy + 80129
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 27635
	jA = m.G15
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_Format(m, jB, cy+124861, b+32)
	a = m.M
	goto g
a3:
	bB = au + 2
	goto c
a4:
	bB = au + 3
	goto c
j:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dH + 1
a5:
	hW = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	hX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[18])))
	if Y == 0 {
		goto a6
	}
	dI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dI {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dI + 1
a7:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[19])))
	h = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483646), Y)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if h != 0 {
		goto a8
	}
	dN = m.G1
	Fn5700(m, dN+80078, 1423, dN+3818)
	a = m.M
	C = b
	X = 0
k:
	cw = *(*int32)(unsafe.Add(a, uint32(C)+56))
	if cw == 0 {
		goto u
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hy {
		goto u
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hz
	if hz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
u:
	cx = *(*int32)(unsafe.Add(a, uint32(C)+60))
	if cx == 0 {
		bC = C
		bD = X
		goto i
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hA {
		bC = C
		bD = X
		goto i
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hB
	if hB != 0 {
		bC = C
		bD = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	bC = C
	bD = X
	goto i
W:
	dC = (2 - l2) & 3
	if dC == 0 {
		cH = l2
		goto a9
	}
	cF = l2
	cG = b + 56 + l2<<2
	dD = dC
ba:
	hQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if hQ == 0 {
		bB = cF
		goto c
	}
	dE = cF + 1
	dF = dD + -1
	if dF != 0 {
		cF = dE
		cG = cG + 4
		dD = dF
		goto ba
	}
	cH = dE
a9:
	if uint32(l2+1) < 3 {
		goto j
	}
	au = cH
	av = b + 56 + cH<<2
bb:
	hR = *(*int32)(unsafe.Add(a, uint32(av)))
	if hR == 0 {
		bB = au
		goto c
	}
	hS = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if hS != 0 {
		goto bc
	}
	bB = au + 1
	goto c
a0:
	hO = m.G1
	hP = Fn5903(m, l3, dx, b+64, b+56, l2, bE, hO+80129)
	a = m.M
	if hP < 0 {
		goto g
	}
	goto W
S:
	if l2 != 2 {
		goto a2
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dA = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dA + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dB + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	goto j
T:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	dz = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	hJ = m.G1
	hK = Fn5903(m, l3, dx, b+64, b+56, l2, bE, hJ+80129)
	a = m.M
	if hK < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto W
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dy + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	goto T
bc:
	hT = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if hT == 0 {
		goto a3
	}
	hU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if hU == 0 {
		goto a4
	}
	dG = au + 4
	if dG != 2 {
		au = dG
		av = av + 16
		goto bb
	}
	goto j
l:
	if at == 0 {
		goto v
	}
	hm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hm {
		goto v
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hn
	if hn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
v:
	if am == 0 {
		goto w
	}
	ho = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ho {
		goto w
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hp
	if hp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	if ap == 0 {
		goto x
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hq {
		goto x
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hr
	if hr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
x:
	if ar == 0 {
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hs {
		goto y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ht
	if ht != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	hu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hu {
		goto z
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hv
	if hv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if aq == 0 {
		C = ao
		X = as
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hw {
		C = ao
		X = as
		goto k
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hx
	if hx != 0 {
		C = ao
		X = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	C = ao
	X = as
	goto k
m:
	hk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hk {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hl
	if hl != 0 {
		am = aD
		an = aE
		ao = aF
		ap = aG
		aq = aH
		ar = aI
		as = aK
		at = aL
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	am = aD
	an = aE
	ao = aF
	ap = aG
	aq = aH
	ar = aI
	as = aK
	at = aL
	goto l
n:
	hj = m.G1
	Fn5700(m, hj+80078, cr, hj+3818)
	a = m.M
	aD = cq
	aE = cs
	aF = b
	aG = ct
	aH = cu
	aI = cv
	aJ = h
	aK = dO
	aL = d
	goto m
X:
	dv = 0
	cq = hg
	cr = hh
	cs = dv
	ct = hi
	cu = dv
	cv = dv
	goto n
Y:
	hg = he
	hh = hf
	hi = 0
	goto X
Z:
	he = 0
	hf = hd
	goto Y
a:
	hc = m.G1
	Fn5700(m, hc+80078, B, hc+3818)
	a = m.M
	du = 0
	if w == du {
		am = q
		an = r
		ao = s
		ap = t
		aq = u
		ar = v
		as = du
		at = x
		goto l
	}
	aD = q
	aE = r
	aF = s
	aG = t
	aH = u
	aI = v
	aJ = w
	aK = du
	aL = x
	goto m
aa:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	q = g2
	r = g3
	s = g4
	t = g5
	u = g6
	v = g7
	w = g9
	x = ha
	B = hb
	goto a
o:
	if aj == 0 {
		goto A
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto A
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	if al == 0 {
		goto B
	}
	gY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gY {
		goto B
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gZ
	if gZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if ag == 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g1
	if g1 != 0 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = ae
		v = af
		w = ah
		x = ai
		B = ak
		goto a
	}
	g2 = aa
	g3 = ab
	g4 = ac
	g5 = ad
	g6 = ae
	g7 = af
	g8 = ag
	g9 = ah
	ha = ai
	hb = ak
	goto aa
ab:
	gU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < gU {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gV
	if gV != 0 {
		aa = cd
		ab = ce
		ac = cf
		ad = cg
		ae = ch
		af = ci
		ag = cj
		ah = ck
		ai = cl
		aj = cm
		ak = cn
		al = co
		goto o
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	aa = cd
	ab = ce
	ac = cf
	ad = cg
	ae = ch
	af = ci
	ag = cj
	ah = ck
	ai = cl
	aj = cm
	ak = cn
	al = co
	goto o
p:
	if bA == 0 {
		aa = br
		ab = bs
		ac = b
		ad = bt
		ae = bu
		af = bv
		ag = bw
		ah = h
		ai = d
		aj = bx
		ak = by
		al = bz
		goto o
	}
	cd = br
	ce = bs
	cf = b
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = h
	cl = d
	cm = bx
	cn = by
	co = bz
	cp = bA
	goto ab
ac:
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gT
	if gT != 0 {
		br = b2
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		bw = b8
		bx = b9
		by = ca
		bz = cb
		bA = cc
		goto p
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = b2
	bs = b4
	bt = b5
	bu = b6
	bv = b7
	bw = b8
	bx = b9
	by = ca
	bz = cb
	bA = cc
	goto p
q:
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	dt = 0
	if bi == dt {
		br = bh
		bs = bj
		bt = dt
		bu = bk
		bv = bl
		bw = bm
		bx = bn
		by = bo
		bz = bp
		bA = bq
		goto p
	}
	b2 = bh
	b3 = bi
	b4 = bj
	b5 = dt
	b6 = bk
	b7 = bl
	b8 = bm
	b9 = bn
	ca = bo
	cb = bp
	cc = bq
	goto ac
ae:
	ds = 0
	bh = gI
	bi = gJ
	bj = gK
	bk = gL
	bl = gM
	aC = gN
	bm = ds
	bn = ds
	bo = gO
	bp = ds
	bq = gP
	goto q
C:
	gI = dl
	gJ = dm
	gK = dn
	gL = do
	gM = dp
	gN = dq
	gO = dr
	gP = 0
	goto ae
r:
	dk = 0
	dl = bY
	dm = dk
	dn = dk
	do = dk
	dp = bZ
	dq = b0
	dr = b1
	goto C
af:
	bY = gF
	bZ = 0
	b0 = gG
	b1 = gH
	goto r
ag:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1428
	goto r
ah:
	bY = f
	bZ = 0
	b0 = i
	b1 = 1430
	goto r
D:
	gC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if gC <= 1073741823 {
		goto bh
	}
	q = a9
	r = ba
	s = b
	t = 0
	u = bb
	v = bc
	w = be
	x = bf
	B = bg
	goto a
E:
	aM = b + 68
	cJ = 0
	c = cJ
	j = cI
	bI = cJ
	bJ = cJ
b:
	if bH != 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h4 = m.G14
	dU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h3 != h4 {
		goto bj
	}
	if dU <= j {
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(h5+j<<2)))
	dV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if dV < 1073741824 {
		dX = dV
		cM = cK
		goto ai
	}
	cN = cK
aj:
	f = cN
	A = j + 1
bk:
	if c == 0 {
		goto F
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		goto F
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gg
	if gg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	gh = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[20])))
	de = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[21])))
	jl = *(*int32)(unsafe.Add(a, uint32(de)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jk, de, jl)
	a = m.M
	if a5 == 0 {
		goto bl
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a5)))
	if gi < 1073741824 {
		goto bm
	}
	if f == a5 {
		c = f
		j = A
		bJ = 1
		goto b
	}
ak:
	gm = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[20])))
	dh = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[22])))
	jr = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jq, dh, jr)
	a = m.M
	if a7 == 0 {
		goto bn
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gn < 1073741824 {
		goto bo
	}
	if f == a7 {
		c = f
		j = A
		bI = 1
		goto b
	}
al:
	gs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gs + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	R = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483646), int32(0))
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	gv = 1433
	gw = 0
	if R != 0 {
		goto bq
	}
	bY = f
	bZ = gw
	b0 = i
	b1 = gv
	goto r
a6:
	aw = 0
	a9 = aw
	ba = aw
	bb = aw
	bc = aw
	bd = k
	be = aw
	bf = aw
	bg = 1423
	goto D
a8:
	dO = 0
	d = m.Env.PyList_New(m, dO)
	a = m.M
	if d == 0 {
		hd = 1424
		goto Z
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G14
	if dP == h0 {
		goto br
	}
	h1 = m.G13
	if dP != h1 {
		goto bs
	}
br:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dR {
		cI = dQ
		i = h
		bH = dQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dR + 1
	dS = 0
	cI = dS
	i = h
	bH = dS
	goto E
bs:
	bG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if bG == 0 {
		hd = 1427
		goto Z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(h2)+112))
	if dT != 0 {
		cI = -1
		i = bG
		bH = dT
		goto E
	}
	gF = 0
	gG = bG
	gH = 1427
	goto af
s:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto an
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d1
	if d1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	bK = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch h9 + 1 {
	case 0:
		q = c
		r = bK
		s = b
		t = bK
		u = bK
		v = bK
		w = h
		x = d
		B = 1439
		goto a
	case 1:
		goto bt
	case 2:
		goto bu
	default:
	}
	em = 0
	g = m.Env.PyList_New(m, em)
	a = m.M
	if g != 0 {
		goto bv
	}
	cU = 0
	q = c
	r = cU
	s = b
	t = em
	u = cU
	v = cU
	w = h
	x = d
	B = 1442
	goto a
bi:
	dY = m.T0[bH].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dY != 0 {
		f = dY
		A = j
		goto bk
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto s
	}
	h6 = m.G25
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = Fn5724(m, dZ, h7)
	a = m.M
	if h8 != 0 {
		goto bw
	}
	gF = c
	gG = i
	gH = 1427
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
	cN = cM
	goto aj
bj:
	if dU <= j {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(i+16+j<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < dW {
		cN = cL
		goto aj
	}
	dX = dW
	cM = cL
	goto ai
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ao:
	he = c
	hf = 1437
	goto Y
d:
	if bI != 0 {
		goto bx
	}
	Q = p
G:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ge <= 1073741823 {
		goto by
	}
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
ap:
	if bJ != 0 {
		goto bz
	}
	U = I
	V = J
	W = K
	p = z
	goto d
aq:
	fz = 0
	I = fz
	z = cT
	J = 0
	K = fz
	goto ap
bu:
	im = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(im)))
	el = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < el {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = el + 1
	goto aq
bt:
	d2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[20])))
	cO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[24])))
	ib = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, ia, cO, ib)
	a = m.M
	if aN == 0 {
		goto bA
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		D = aN
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
	D = aN
ar:
	ig = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[25])))
	ih = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if d7 == 0 {
		goto bB
	}
	ii = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, D, d6)
	a = m.M
	E = ii
bC:
	if E != 0 {
		goto bD
	}
	cP = 0
	a9 = c
	ba = cP
	bb = cP
	bc = cP
	bd = D
	be = h
	bf = d
	bg = 1437
	goto D
bA:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto bE
	}
	ic = m.G22
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, d4, id)
	a = m.M
	if ie == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	d5 = Fn5703(m, cO)
	a = m.M
	if d5 == 0 {
		goto ao
	}
	D = d5
	goto ar
bB:
	ij = m.Env.PyObject_GetAttr(m, D, d6)
	a = m.M
	E = ij
	goto bC
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	ik = *(*int32)(unsafe.Add(a, uint32(E)+4))
	il = m.G12
	if ik == il {
		goto bF
	}
	Z = E
	S = 0
	bL = -2147483648
	bM = aM
H:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	ef = Fn5687(m, Z, bM, bL)
	a = m.M
	if S == ee {
		goto I
	}
	eg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eg {
		goto I
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eh
	if eh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	ei = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ek = 0
	if ef == ek {
		goto bG
	}
	cS = 0
	U = cS
	V = cS
	W = cS
	p = ef
	goto d
bF:
	aO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ea + 1
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
bI:
	cQ = 1
	cR = b + 64
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		Z = aO
		S = aP
		bL = cQ
		bM = cR
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	Z = aO
	S = aP
	bL = cQ
	bM = cR
	goto H
bG:
	hg = c
	hh = 1437
	hi = ek
	goto X
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		eo = cV
		goto bJ
	}
	en = cV + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	eo = en
bJ:
	in = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= in {
		goto bK
	}
	ep = 0
	bR = ep
	c3 = eo
	bS = ep
bL:
	if 1073741823 < c3 {
		goto au
	}
	ff = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	fg = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[20])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[24])))
	iO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iN, c4, iO)
	a = m.M
	if aW == 0 {
		goto bM
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fh {
		G = aW
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fh + 1
	G = aW
av:
	iS = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[26])))
	iT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if fl == 0 {
		goto bN
	}
	iU = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, G, fk)
	a = m.M
	H = iU
bO:
	if H != 0 {
		goto bP
	}
	a9 = c
	ba = bR
	bb = bS
	bc = g
	bd = G
	be = h
	bf = d
	bg = 1449
	goto D
e:
	dl = c
	dm = aY
	dn = e
	do = aZ
	dp = g
	dq = d
	dr = a0
	goto C
aw:
	aY = 0
	aZ = n
	a0 = 1444
	goto e
ax:
	bT = 0
	bh = c
	bi = bT
	bj = e
	bk = n
	bl = g
	aC = d
	bm = bT
	bn = l
	bo = 1444
	bp = bT
	bq = bT
	goto q
bK:
	bN = 0
	aQ = bN
	n = bN
	cW = bN
	eq = bN
bQ:
	io = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(io+cW)))
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
bR:
	if aQ == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
J:
	eu = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[20])))
	cX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[27])))
	iq = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cX, iq)
	a = m.M
	if aR == 0 {
		goto bS
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		l = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ev + 1
	l = aR
ay:
	ey = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[20])))
	cY = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[28])))
	iv = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iu, cY, iv)
	a = m.M
	if aS == 0 {
		goto bT
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ez {
		T = aS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ez + 1
	T = aS
az:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eC {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eC + 1
bU:
	bO = 1444
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT != 0 {
		goto bV
	}
	eD = 0
	bh = c
	bi = eD
	bj = e
	bk = n
	bl = g
	aC = d
	bm = e
	bn = l
	bo = bO
	bp = T
	bq = eD
	goto q
bW:
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = e
	c3 = iM
	bS = F
	goto bL
bS:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto bX
	}
	ir = m.G22
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ew, is)
	a = m.M
	if it == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ex = Fn5703(m, cX)
	a = m.M
	if ex == 0 {
		goto aw
	}
	l = ex
	goto ay
bT:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bY
	}
	iw = m.G22
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = m.Env.PyErr_GivenExceptionMatches(m, eA, ix)
	a = m.M
	if iy == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	eB = Fn5703(m, cY)
	a = m.M
	if eB == 0 {
		goto ax
	}
	T = eB
	goto az
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	eE = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aU = m.Env.PyObject_VectorcallMethod(m, iA, b+64, int32(-2147483645), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	if aU == 0 {
		cZ = 0
		bh = c
		bi = cZ
		bj = e
		bk = n
		bl = g
		aC = d
		bm = cZ
		bn = l
		bo = bO
		bp = T
		bq = cZ
		goto q
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iC = m.G12
	if iB == iC {
		goto bZ
	}
	eN = -2147483646
	ax = 0
	aV = l
	eO = aM
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	y = Fn5687(m, aV, eO, eN)
	a = m.M
	if ax == 0 {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eP {
		goto K
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eQ
	if eQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		goto aC
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	if eS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eT {
		goto aD
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eU
	if eU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aD:
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	ay = 0
	if y == ay {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eX {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eX + 1
b1:
	eY = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	F = m.Env.PyObject_VectorcallMethod(m, iE, b+64, int32(-2147483646), int32(0))
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto L
	}
	c2 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c2
	if c2 != 0 {
		e1 = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto L
	}
	e1 = e0
b2:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if F == 0 {
		aY = ay
		aZ = n
		a0 = bO
		goto e
	}
	if n == 0 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	iF = m.G5
	if F == iF {
		goto b3
	}
	e5 = 1446
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto b4
	}
	aY = ay
	aZ = F
	a0 = e5
	goto e
bZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eJ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eJ + 1
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eK + 1
b6:
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	eN = 3
	ax = c1
	aV = c0
	eO = b + 64
	goto b0
f:
	fe = eq + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fe < iL {
		aQ = e
		n = F
		cW = cW + 4
		eq = fe
		goto bQ
	}
	goto bW
aG:
	fc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fc {
		goto f
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fd
	if fd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
b3:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fa <= bQ {
		goto aH
	}
	if bQ <= fa>>1 {
		goto aH
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fb + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bQ + 1
	iI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+bQ<<2))) = e
	goto f
b4:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = e
	e7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e7 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e7 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = F
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e8 <= bP {
		goto aI
	}
	if bP <= e8>>1 {
		goto aI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e9 + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP + 1
	iG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iG+bP<<2))) = o
	goto aG
aI:
	iH = m.Env.PyList_Append(m, g, o)
	a = m.M
	if iH != -1 {
		goto aG
	}
	gI = c
	gJ = ay
	gK = e
	gL = F
	gM = g
	gN = d
	gO = e5
	gP = o
	goto ae
aH:
	iJ = m.Env.PyList_Append(m, g, e)
	a = m.M
	iK = m.G5
	if iJ != -1 {
		goto f
	}
	aY = ay
	aZ = iK
	a0 = 1448
	goto e
N:
	cq = c
	cr = 1449
	cs = bR
	ct = 0
	cu = bS
	cv = g
	goto n
bM:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cb
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, fi, iQ)
	a = m.M
	if iR == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	fj = Fn5703(m, c4)
	a = m.M
	if fj == 0 {
		goto N
	}
	G = fj
	goto av
bN:
	iV = m.Env.PyObject_GetAttr(m, G, fk)
	a = m.M
	H = iV
	goto bO
bP:
	fm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iX = m.G12
	if iW == iX {
		goto cc
	}
	aX = H
	fs = -2147483647
	az = 0
	ft = aM
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	fu = Fn5687(m, aX, ft, fs)
	a = m.M
	if az == 0 {
		goto O
	}
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto O
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	fx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fx {
		goto aK
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy
	if fy != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aK:
	if fu == 0 {
		goto N
	}
	I = bR
	z = fu
	J = bS
	K = g
	goto ap
cc:
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fo {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fo + 1
ce:
	fp = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fp {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fp + 1
cf:
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fq {
		goto aL
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fr
	if fr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aL:
	aX = c5
	fs = 2
	az = c6
	ft = b + 64
	goto cd
bz:
	fA = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[20])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[24])))
	iZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, iY, c7, iZ)
	a = m.M
	if a1 == 0 {
		goto cg
	}
	fB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fB {
		L = a1
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fB + 1
	L = a1
aM:
	i3 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[32])))
	i4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i4)+72))
	if fF == 0 {
		goto ch
	}
	i5 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, L, fE)
	a = m.M
	N = i5
ci:
	if N != 0 {
		goto cj
	}
	c8 = 0
	cd = c
	ce = I
	cf = b
	cg = z
	ch = J
	ci = K
	cj = c8
	ck = h
	cl = d
	cm = c8
	cn = 1452
	co = c8
	cp = L
	goto ab
cg:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto aN
	}
	i0 = m.G22
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, fC, i1)
	a = m.M
	if i2 != 0 {
		goto ck
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
aN:
	fD = Fn5703(m, c7)
	a = m.M
	if fD != 0 {
		L = fD
		goto aM
	}
	q = c
	r = I
	s = b
	t = z
	u = J
	v = K
	w = h
	x = d
	B = 1452
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
ch:
	i6 = m.Env.PyObject_GetAttr(m, L, fE)
	a = m.M
	N = i6
	goto ci
cj:
	fG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fG {
		goto aO
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fH
	if fH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aO:
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	i8 = m.G12
	if i7 == i8 {
		goto cl
	}
	a2 = N
	fM = -2147483647
	fN = aM
	aA = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	bU = Fn5687(m, a2, fN, fM)
	a = m.M
	if aA == 0 {
		goto P
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fO {
		goto P
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fP
	if fP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
P:
	fQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fQ {
		goto aP
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if bU != 0 {
		goto cn
	}
	cq = c
	cr = 1452
	cs = I
	ct = z
	cu = J
	cv = K
	goto n
cl:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	da = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fI {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fI + 1
co:
	fJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fJ {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fJ + 1
cp:
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aQ
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	a2 = c9
	fM = 2
	fN = b + 64
	aA = da
	goto cm
cn:
	fS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fS {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fT
	if fT != 0 {
		U = I
		V = J
		W = K
		p = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	U = I
	V = J
	W = K
	p = bU
	goto d
Q:
	cq = c
	cr = 1454
	cs = U
	ct = p
	cu = V
	cv = W
	goto n
bx:
	fU = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[20])))
	db = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[24])))
	ja = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, i9, db, ja)
	a = m.M
	if a3 == 0 {
		goto cq
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fV {
		O = a3
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV + 1
	O = a3
aR:
	je = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[33])))
	jf = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if fZ == 0 {
		goto cr
	}
	jg = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, O, fY)
	a = m.M
	P = jg
cs:
	if P != 0 {
		goto ct
	}
	bV = 0
	b2 = c
	b3 = O
	b4 = U
	b5 = p
	b6 = V
	b7 = W
	b8 = bV
	b9 = bV
	ca = 1454
	cb = bV
	cc = bV
	goto ac
cq:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cu
	}
	jb = m.G22
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	jd = m.Env.PyErr_GivenExceptionMatches(m, fW, jc)
	a = m.M
	if jd == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	fX = Fn5703(m, db)
	a = m.M
	if fX == 0 {
		goto Q
	}
	O = fX
	goto aR
cr:
	jh = m.Env.PyObject_GetAttr(m, O, fY)
	a = m.M
	P = jh
	goto cs
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	ji = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jj = m.G12
	if ji == jj {
		goto cv
	}
	aB = 0
	f6 = -2147483647
	f7 = aM
	a4 = P
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	bW = Fn5687(m, a4, f7, f6)
	a = m.M
	if aB == 0 {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto aT
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gb
	if gb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aT:
	if bW == 0 {
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gc {
		Q = bW
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gd
	if gd != 0 {
		Q = bW
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	Q = bW
	goto G
cv:
	dc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < f2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = f2 + 1
cx:
	f3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < f3 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = f3 + 1
cy:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto aU
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	aB = dd
	f6 = 2
	f7 = b + 64
	a4 = dc
	goto cw
by:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ge + 1
	aD = c
	aE = U
	aF = b
	aG = Q
	aH = V
	aI = W
	aJ = h
	aK = Q
	aL = d
	goto m
aV:
	if 1073741823 < dg {
		goto aW
	}
	gl = dg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gl
	if gl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
bl:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto cz
	}
	jm = m.G22
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, gk, jn)
	a = m.M
	if jo == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	df = Fn5703(m, de)
	a = m.M
	if df == 0 {
		goto ag
	}
	jp = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = jp
	a6 = df
	goto aV
bm:
	gj = gi + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gj
	dg = gj
	a6 = a5
	goto aV
aW:
	if f == a6 {
		c = f
		j = A
		bJ = 1
		goto b
	}
	goto ak
aX:
	if 1073741823 < dj {
		goto aY
	}
	gr = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bn:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cA
	}
	js = m.G22
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_GivenExceptionMatches(m, gq, jt)
	a = m.M
	if ju == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	di = Fn5703(m, dh)
	a = m.M
	if di == 0 {
		goto ah
	}
	jv = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = jv
	a8 = di
	goto aX
bo:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	dj = gp
	a8 = a7
	goto aX
aY:
	if f == a8 {
		c = f
		j = A
		bI = 1
		goto b
	}
	goto al
bq:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gx <= bX {
		goto aZ
	}
	if bX <= gx>>1 {
		goto aZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gy {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gy + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bX + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(jy+bX<<2))) = R
cC:
	gA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gA {
		c = f
		j = A
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gB
	if gB != 0 {
		c = f
		j = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	c = f
	j = A
	goto b
aZ:
	jz = m.Env.PyList_Append(m, d, R)
	a = m.M
	if jz != -1 {
		goto cC
	}
	gz = 0
	dl = f
	dm = R
	dn = gz
	do = gz
	dp = gw
	dq = i
	dr = gv
	goto C
bh:
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gD
	gE = 0
	if gD != 0 {
		q = a9
		r = ba
		s = b
		t = gE
		u = bb
		v = bc
		w = be
		x = bf
		B = bg
		goto a
	}
	g2 = a9
	g3 = ba
	g4 = b
	g5 = gE
	g6 = bb
	g7 = bc
	g8 = bd
	g9 = be
	ha = bf
	hb = bg
	goto aa
}
func Fn10037(m *base.Module, l0 int32) int32 {
	a := m.M
	var oe, b, of, fk, og, oh, oi, fl, fm, dB, dZ, fn, fo, fp, fq, fr int32
	var fs, d0, oj, ok, ol, om, d1, ft, d2, fu, on, fv, d3, oo, fw, op int32
	var fx, fy, fz, fA, fB, fC, fD, d4, C, ck, fE, fF, d5, oq, or, bz int32
	var dC, a1, os, ot, fG, fH, ou, fI, fJ, d6, cl, ov, ow, d7, dD, d8 int32
	var d9, dE, dF, ea, eb, dG, ec, ox, fK, fL, dH, oy, dI, fM, fN, oz int32
	var fO, fP, ed, dJ, fQ, fR, fS, ee, ef, fT, fU, fV, fW, fX, eg, fY int32
	var oA, oB, oC, fZ, eh, oD, f0, oE, f1, oF, cm, cn, f2, f3, f4, f5 int32
	var f6, oG, f7, oH, oI, oJ, f8, co, f9, ga, gb, gc, oK, oL, gd, oM int32
	var oN, ei, oO, ge, oP, oQ, oR, ej, oS, oT, oU, oV, ek, oW, oX, gf int32
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, cp, pc int32
	var pd, bA, gg, pe, pf, pg, gh, gi, gj, ph, el, pi, a2, gk, pj, gl int32
	var bB, gm, pk, pl, pm, gn, gp, gq, gr, em, pn, gs, po, D, en, gt int32
	var gu, bC, gv, bD, gw, pp, pq, pr, gx, gy, bE, gz, ps, pt, pu, gA int32
	var gB, bF, gC, pv, pw, px, gD, gE, gF, gG, gH, py, gI, pz, a3, gJ int32
	var pA, gK, bG, gL, pB, pC, pD, gM, gN, gO, gP, gQ, pE, eo, pF, a4 int32
	var gR, pG, gS, bH, gT, pH, pI, pJ, gU, gV, gW, gX, U, pK, pL, pM int32
	var pN, pO, pP, pQ, pR, pS, bI, ah, pT, pU, pV, pW, pX, pY, pZ, p0 int32
	var ep, gY, bJ, p1, p2, p3, gZ, g0, g1, g2, g3, g4, p4, g5, p5, a5 int32
	var g6, p6, g7, bK, g8, p7, p8, p9, g9, ha, hb, hc, hd, qa, f, qb int32
	var a6, he, qc, hf, bL, hg, qd, qe, qf, hh, hi, hj, hk, eq, qg, qh int32
	var qi, ai, hl, hm, dK, hn, bM, ho, qj, qk, ql, hp, hq, bN, hr, qm int32
	var qn, qo, hs, ht, hu, hv, qp, qq, aj, qr, qs, qt, qu, hw, hx, hy int32
	var hz, hA, hB, qv, qw, a7, hC, qx, hD, bO, hE, qy, qz, qA, hF, hG int32
	var hH, hI, hJ, qB, qC, h, qD, qE, hK, hL, hM, qF, qG, hN, er, au int32
	var j, hO, hP, qH, qI, qJ, hQ, hR, qK, qL, qM, hS, hT, qN, qO, qP int32
	var hU, hV, qQ, qR, qS, hW, hX, qT, qU, qV, hY, hZ, qW, qX, qY, es int32
	var cq, qZ, q0, q1, q2, ak, q3, q4, et, h0, cr, q5, q6, q7, h1, q8 int32
	var q9, h2, h3, h4, h5, h6, h7, ra, rb, a8, rc, h8, h9, rd, re, rf int32
	var ia, ib, ic, id, rg, rh, al, ri, rj, rk, rl, ie, ig, ih, ii, ij int32
	var ik, rm, rn, a9, il, ro, im, bP, in, rp, rq, rr, io, ip, iq, ir int32
	var is, rs, rt, ba, it, ru, iu, bQ, iv, rv, rw, rx, iw, ix, iy, iz int32
	var iA, ry, rz, bb, iB, rA, iC, bR, iD, rB, rC, rD, iE, iF, iG, iH int32
	var iI, rE, rF, bc, iJ, rG, iK, bS, iL, rH, rI, rJ, iM, iN, iO, iP int32
	var rK, rL, l, bT, H, rM, rN, bd, rO, rP, bU, cs, V, ct, iQ, iR int32
	var iS, iT, rQ, rR, am, cu, rS, rT, be, dL, rU, rV, bV, eu, rW, bW int32
	var ev, iU, iV, av, iW, iX, iY, iZ, i0, i1, i2, i3, rX, rY, aL, ew int32
	var rZ, r0, bf, r1, r2, bX, i4, bY, i5, i6, i7, i8, bg, i9, ja, jb int32
	var jc, jd, je, jf, jg, jh, ji, r3, r4, bZ, b0, jj, jk, jl, jm, b1 int32
	var aw, ax, ay, az, jn, jo, jp, jq, jr, js, r5, r6, r7, jt, ju, r8 int32
	var r9, bh, sa, sb, b2, b3, jv, jw, jx, jy, bi, jz, sc, sd, se, jA int32
	var jB, sf, sg, an, cv, sh, si, bj, sj, sk, b4, b5, jC, jD, jE, jF int32
	var sl, b6, jG, jH, b7, jI, jJ, jK, jL, jM, jN, sm, sn, so, jO, jP int32
	var jQ, b8, jR, sp, sq, sr, jS, jT, ex, ss, st, su, sv, ey, sw, sx int32
	var sy, sz, r, jU, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, q, jV, sY, sZ int32
	var s0, jW, s1, s2, s3, jX, s4, s5, s6, jY, s7, s8, s9, jZ, ta, tb int32
	var tc, j0, td, te, tf, j1, tg, th, ti, j2, tj, tk, tl, cw, tm, j3 int32
	var tn, to, tp, aA, tq, j4, j5, j6, j7, j8, j9, ka, kb, tr, ts, tt int32
	var kc, kd, tu, tv, aB, W, ez, ke, tw, tx, ty, kf, tz, tA, tB, cx int32
	var tC, tD, tE, tF, bk, tG, cy, b9, kg, kh, ki, kj, kk, kl, tH, tI int32
	var tJ, km, kn, tK, tL, aM, eA, I, ko, tM, tN, tO, tP, kp, tQ, tR int32
	var tS, tT, eB, tU, tV, tW, tX, J, kq, tY, tZ, t0, kr, t1, t2, t3 int32
	var ks, t4, t5, t6, kt, t7, t8, t9, cz, ua, ku, ub, uc, ud, aN, ue int32
	var kv, kw, kx, ky, kz, kA, ca, kB, kC, kD, kE, kF, kG, uf, ug, uh int32
	var kH, kI, i, kJ, ao, ui, uj, uk, ul, kK, um, un, uo, up, eC, uq int32
	var ur, us, ut, k, kL, kM, uu, uv, uw, kN, kO, ux, uy, uz, kP, kQ int32
	var uA, uB, uC, kR, kS, uD, uE, uF, kT, kU, uG, uH, uI, eD, cA, uJ int32
	var uK, uL, uM, ap, uN, uO, eE, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var uP, uQ, uR, k4, k5, E, k6, dM, k7, uS, uT, uU, k8, k9, uV, uW int32
	var uX, la, lb, uY, uZ, u0, eF, cB, u1, u2, u3, u4, aO, u5, cC, eG int32
	var lc, u6, u7, u8, ld, le, lf, u9, va, g, X, lg, eH, lh, vb, vc int32
	var vd, li, lj, ve, vf, vg, eI, cD, vh, vi, vj, vk, aC, vl, cE, vm int32
	var vn, vo, lk, vp, vq, ll, lm, ln, lo, Y, lp, eJ, lq, vr, vs, vt int32
	var lr, ls, vu, vv, vw, eK, cF, vx, vy, vz, vA, aD, vB, cG, vC, vD int32
	var vE, lt, vF, vG, lu, lv, lw, lx, aE, ly, lz, lA, vH, vI, vJ, lB int32
	var cH, vK, vL, vM, vN, aF, lC, vO, cI, vP, vQ, vR, lD, vS, vT, lE int32
	var lF, lG, lH, lI, vU, vV, bl, vW, lJ, lK, vX, vY, vZ, lL, lM, lN int32
	var lO, Z, lP, eL, lQ, v0, v1, v2, lR, lS, v3, v4, v5, eM, cJ, v6 int32
	var v7, v8, v9, aP, wa, cK, lT, lU, wb, wc, wd, lV, lW, aa, lX, eN int32
	var lY, we, wf, wg, lZ, l1, wh, wi, wj, eO, cL, wk, wl, wm, wn, aQ int32
	var wo, cM, l2, l3, wp, wq, wr, l4, l5, F, l6, dN, l7, ws, wt, wu int32
	var l8, l9, wv, ww, wx, ma, mb, wy, wz, wA, eP, cN, wB, wC, wD, wE int32
	var aR, wF, cO, mc, md, wG, wH, wI, me, mf, ab, mg, eQ, mh, wJ, wK int32
	var wL, mi, mj, wM, wN, wO, eR, cP, wP, wQ, wR, wS, aS, wT, cQ, mk int32
	var ml, wU, wV, wW, mm, mn, ac, mo, eS, mp, wX, wY, wZ, mq, mr, w0 int32
	var w1, w2, eT, cR, w3, w4, w5, w6, aT, w7, cS, ms, mt, w8, w9, xa int32
	var mu, mv, mw, K, dO, xb, xc, xd, mx, xe, xf, xg, my, xh, xi, xj int32
	var mz, mA, xk, xl, xm, mB, mC, s, mD, cT, mE, xn, xo, xp, mF, mG int32
	var xq, xr, xs, mH, mI, xt, xu, xv, mJ, mK, xw, xx, xy, eU, cU, xz int32
	var xA, xB, xC, aU, xD, cV, mL, mM, xE, xF, xG, mN, mO, t, mP, cW int32
	var mQ, xH, xI, xJ, mR, mS, xK, xL, xM, mT, mU, xN, xO, xP, mV, mW int32
	var xQ, xR, xS, eV, cX, xT, xU, xV, xW, aV, xX, cY, mX, mY, xY, xZ int32
	var x0, mZ, m0, ad, m1, eW, m2, x1, x2, x3, m3, m4, x4, x5, x6, eX int32
	var cZ, x7, x8, x9, ya, aW, yb, c0, m5, m6, yc, yd, ye, m7, m8, cb int32
	var m9, na, yf, yg, yh, nb, nc, c1, c2, c3, eY, u, v, w, nd, cc int32
	var cd, ce, cf, c4, c5, c6, c7, c8, c9, ne, nf, ng, nh, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, n, o, p, dP, ae, af, ag, nr, aG, aH int32
	var aI, aJ, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, eZ, e0, e1 int32
	var e2, cg, ch, ci, cj, da, aq, ar, as, at, e3, e4, e5, e6, e7, e8 int32
	var e9, fa, fb, nD, nE, nF, nG, nH, nI, fc, x, y, z, A, B, nJ int32
	var nK, nL, nM, nN, db, dc, dd, de, df, dg, fd, L, G, N, O, P int32
	var Q, R, S, T, nO, nP, dQ, dR, dS, dT, dU, dV, dW, dX, nQ, nR int32
	var dh, di, bm, dj, dk, dl, bn, nS, nT, nU, nV, bo, bp, bq, br, bs int32
	var bt, nW, nX, dm, dn, do, dp, dq, bu, bv, bw, bx, by, nY, nZ, dr int32
	var ds, dt, du, aX, aY, aZ, a0, n0, n1, dv, dw, dx, dy, dz, dA, fe int32
	var n2, n3, n4, yi, yj, yk, ff, fg, n5, n6, n7, n8, d, c, e, yl int32
	var n9, ym, yn, fh, oa, dY, yo, ob, oc, yp, yq, yr, ys, aK, yt, yu int32
	var od, fi, fj int32
	var yv, yw, yx, yy, yz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = on, q3, rc, tq, tG, ue, uN, u5, vl, vB, vO, vW, wa, wo, wF, wT
	_, _, _, _ = w7, xD, xX, yb
	oe = m.G0
	b = oe - 256
	m.G0 = b
	of = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[34])))
	if fk == 0 {
		goto bV
	}
	if fk != l0 {
		goto bW
	}
	fi = 0
	fj = b
aa:
	m.G0 = fj + 256
	return fi
bV:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fl {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fl + 1
bX:
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[34]))) = l0
	dB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[35]))) = dB
	dZ = 0
	if dB != 0 {
		goto bY
	}
	d = dZ
	c = b
	e = 1
a:
	yl = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[34])))
	if n9 == 0 {
		goto bZ
	}
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[35])))
	if d^1|base.B2i32(yn == 0) != 0 {
		dY = n9
		goto b0
	}
	fh = m.G1
	Fn10060(m, fh+17405, e, fh+1596)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[34])))
	if oa == 0 {
		aK = c
		goto m
	}
	dY = oa
b0:
	yo = m.G1
	*(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[34]))) = 0
	ob = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ob {
		aK = c
		goto m
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = oc
	if oc != 0 {
		aK = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	aK = c
m:
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[34])))
	if yu != 0 {
		goto b1
	}
	od = -1
b2:
	fi = od
	fj = aK
	goto aa
bW:
	og = m.G1
	oh = m.G6
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	m.Env.PyErr_SetString(m, oi, og+118900)
	a = m.M
	fi = -1
	fj = b
	goto aa
bY:
	fn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fn {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fn + 1
b3:
	fo = m.G1
	fp = m.Env.PyImport_AddModuleRef(m, fo+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[36]))) = fp
	if fp == 0 {
		d = dZ
		c = b
		e = 1
		goto a
	}
	fq = m.G1
	fr = m.Env.PyImport_AddModuleRef(m, fq+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[37]))) = fr
	if fr == 0 {
		d = dZ
		c = b
		e = 1
		goto a
	}
	fs = 0
	d0 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[34])))
	ok = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[36])))
	ol = m.Env.PyObject_SetAttrString(m, oj, d0+95811, ok)
	a = m.M
	if !(fs <= ol) {
		d = fs
		c = b
		e = 1
		goto a
	}
	om = m.G7
	d1 = *(*int32)(unsafe.Add(a, uint32(om)))
	if d1&-65536 == 51314688 {
		goto b4
	}
	ft = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(d1) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(d1)>>(uint(ft)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d2 + 17410
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2 + 54375
	fu = b + 48
	on = m.Env.PyOS_snprintf(m, fu, int32(200), d2+72655, b+ft)
	a = m.M
	fv = 1
	d3 = 0
	oo = m.Env.PyErr_WarnEx(m, d3, fu, fv)
	a = m.M
	if oo < d3 {
		d = d3
		c = b
		e = fv
		goto a
	}
b4:
	fw = 0
	op = m.G1
	fx = m.Env.PyTuple_New(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[38]))) = fx
	if fx == 0 {
		d = fw
		c = b
		e = 1
		goto a
	}
	fy = 0
	fz = m.G1
	fA = m.Env.PyBytes_FromStringAndSize(m, fz+125320, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[39]))) = fA
	if fA == 0 {
		d = fy
		c = b
		e = 1
		goto a
	}
	fB = 0
	fC = m.G1
	fD = m.Env.PyUnicode_FromStringAndSize(m, fC+125320, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[40]))) = fD
	if fD == 0 {
		d = fB
		c = b
		e = 1
		goto a
	}
	d4 = 0
	C = m.Env.PyBytes_FromStringAndSize(m, d4, int32(5631))
	a = m.M
	if C == d4 {
		d = d4
		c = b
		e = 1
		goto a
	}
	ck = C + 16
	fE = 0
	fF = fE
	d5 = fE
b5:
	oq = m.G1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(oq+705024+d5))))
	bz = fF
	dC = or | 65280
	a1 = d5 + 1
b6:
	if dC&1 == 0 {
		goto b7
	}
	os = m.G1
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(os+705024+a1))))
	*(*uint8)(unsafe.Add(a, uint32(ck+bz))) = uint8(ot)
	fG = 1
	dE = bz + fG
	dF = a1 + fG
b8:
	if 5631 <= uint32(dE) {
		goto b9
	}
	if dC&512 == 0 {
		fF = dE
		d5 = dF
		goto b5
	}
	bz = dE
	dC = int32(uint32(dC) >> 1)
	a1 = dF
	goto b6
b9:
	if dF != 3412 {
		goto ca
	}
	ea = 0
	eb = ea
	dG = ea
	ec = ea
cb:
	ox = m.G1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(ox+704032+dG))))
	fL = 0
	dH = m.Env.PyUnicode_DecodeUTF8(m, ck+eb, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	if dH == fL {
		dI = dH
		goto ab
	}
	if uint32(ec) < 48 {
		dI = dH
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dI = oy
ab:
	if dI != 0 {
		goto cc
	}
	fM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fM {
		goto ac
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fN
	if fN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	d = 0
	c = b
	e = 1
	goto a
b7:
	fH = a1 + 2
	ou = m.G1
	fI = ou + 705024 + a1
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(fI))))
	d6 = fJ & 255
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(fI+1))))
	if fJ <= -1 {
		goto cd
	}
	d7 = fH
	dD = cl
	d8 = d6
ad:
	d9 = dD + 3
	if d9 == 0 {
		goto ce
	}
	base.MemoryCopy(m, ck+bz, ck+(bz-(d8+dD))+-3, d9)
ce:
	dE = d9 + bz
	dF = d7
	goto b8
cd:
	if !(base.I32_extend8_s(cl) < 0) {
		d7 = fH
		dD = cl & 31
		d8 = cl<<2&384 + d6
		goto ad
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+705024+a1+2))))
	d7 = a1 + 3
	dD = ow
	d8 = cl<<7&16256 + d6
	goto ad
ae:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = n7
	c = b
	e = n8
	goto a
ca:
	yi = m.G1
	yj = m.G6
	yk = *(*int32)(unsafe.Add(a, uint32(yj)))
	m.Env.PyErr_SetString(m, yk, yi+71636)
	a = m.M
	ff = 0
	fg = 1
	n5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < n5 {
		d = ff
		c = b
		e = fg
		goto a
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = n6
	if n6 != 0 {
		d = ff
		c = b
		e = fg
		goto a
	}
	n7 = ff
	n8 = fg
	goto ae
cf:
	ed = fO
	dJ = -136
cg:
	fQ = m.G1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+704880+dJ+136))))
	fS = m.Env.PyBytes_FromStringAndSize(m, ck+ed, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ+1049380+dJ+1336))) = fS
	if fS != 0 {
		goto ch
	}
	ee = 0
	ef = 1
	fT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fT {
		d = ee
		c = b
		e = ef
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fU
	if fU == 0 {
		n7 = ee
		n8 = ef
		goto ae
	}
	d = ee
	c = b
	e = ef
	goto a
cc:
	oz = m.G1
	*(*int32)(unsafe.Add(a, uint32(oz+1049380+dG+356))) = dI
	fO = eb + fK
	fP = ec + 1
	if fP != 211 {
		eb = fO
		dG = dG + 4
		ec = fP
		goto cb
	}
	goto cf
ci:
	fW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
af:
	eg = 356
cj:
	fY = 1
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA+1049380+eg)))
	oC = m.Env.PyObject_Hash(m, oB)
	a = m.M
	if oC == -1 {
		goto ck
	}
	fZ = eg + 4
	if fZ == 1336 {
		goto cl
	}
	eg = fZ
	goto cj
ch:
	fV = dJ + 4
	if fV != 0 {
		ed = ed + fR
		dJ = fV
		goto cg
	}
	goto ci
cl:
	eh = 0
	oD = m.G1
	f0 = m.Env.PyLong_FromLong(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[41]))) = f0
	if f0 == eh {
		d = eh
		c = b
		e = fY
		goto a
	}
	oE = m.Env.PyErr_Occurred(m)
	a = m.M
	if oE != 0 {
		goto b
	}
	f1 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if f1 == 0 {
		goto v
	}
	oF = m.G1
	cm = m.Env.PyUnicode_FromStringAndSize(m, oF+105021, int32(9))
	a = m.M
	if cm == 0 {
		goto v
	}
	cn = m.Env.PyObject_GetItem(m, f1, cm)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ag:
	if cn == 0 {
		goto v
	}
	f4 = m.Env.PyObject_IsTrue(m, cn)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f5 {
		goto ah
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = f6
	if f6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ah:
	if f4 == -1 {
		goto v
	}
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[42]))) = f4
cm:
	oJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oJ
	f8 = 1
	co = m.Env.PyTuple_Pack(m, f8, b)
	a = m.M
	if co == 0 {
		goto cn
	}
	f9 = m.G1
	ga = Fn10038(m, 0, f9+917472, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[43]))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gb {
		gd = ga
		goto co
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gc
	if gc != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cp:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[43])))
	gd = oL
co:
	if gd != 0 {
		goto ai
	}
cn:
	oM = m.Env.PyErr_Occurred(m)
	a = m.M
	if oM == 0 {
		goto ai
	}
	d = 1
	c = b
	e = f8
	goto a
ck:
	d = 0
	c = b
	e = fY
	goto a
b:
	n4 = 1
	d = n4
	c = b
	e = n4
	goto a
v:
	f7 = 1
	oH = m.G1
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[42]))) = f7
	oI = m.Env.PyErr_Occurred(m)
	a = m.M
	if oI == 0 {
		goto cm
	}
	d = 1
	c = b
	e = f7
	goto a
ai:
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto b
	}
	ei = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[43])))
	ge = Fn10038(m, oO, ei+917560, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[44]))) = ge
	if ge != 0 {
		goto cq
	}
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto b
	}
cq:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[45])))
	if oR == 0 {
		goto cr
	}
	ej = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[34])))
	oT = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[46])))
	oU = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[47])))
	oV = m.Env.PyObject_SetAttr(m, oS, oT, oU)
	a = m.M
	if oV < 0 {
		goto b
	}
cr:
	ek = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ek == 0 {
		goto b
	}
	oW = m.G1
	oX = m.Env.PyDict_GetItemString(m, ek, oW+17410)
	a = m.M
	if oX != 0 {
		goto cs
	}
	gf = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[34])))
	oZ = m.Env.PyDict_SetItemString(m, ek, gf+17410, oY)
	a = m.M
	if oZ < 0 {
		goto b
	}
cs:
	o0 = Fn10039(m)
	a = m.M
	if o0 < 0 {
		goto b
	}
	o1 = Fn10040(m)
	a = m.M
	if o1 < 0 {
		goto b
	}
	o2 = Fn10041(m)
	a = m.M
	if o2 < 0 {
		goto b
	}
	o3 = Fn10042(m)
	a = m.M
	if o3 < 0 {
		goto b
	}
	o4 = Fn10043(m)
	a = m.M
	if o4 < 0 {
		goto b
	}
	o5 = Fn10044(m)
	a = m.M
	if o5 < 0 {
		goto b
	}
	o6 = Fn10045(m)
	a = m.M
	if o6 < 0 {
		goto b
	}
	o7 = Fn10046(m)
	a = m.M
	if o7 < 0 {
		goto b
	}
	o8 = Fn10047(m)
	a = m.M
	if o8 < 0 {
		goto b
	}
	o9 = Fn10048(m)
	a = m.M
	if o9 < 0 {
		goto b
	}
	pa = Fn10049(m)
	a = m.M
	if pa < 0 {
		goto b
	}
	pb = Fn10050(m)
	a = m.M
	if pb < 0 {
		goto b
	}
	cp = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[48])))
	bA = Fn10051(m, pd, cp, cp)
	a = m.M
	if bA == cp {
		goto b
	}
	gg = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[35])))
	pf = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[48])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, bA)
	a = m.M
	if 0 <= pg {
		goto ct
	}
	z = 1
	A = bA
	B = cp
f:
	nJ = z
	nK = A
	nL = B
	nM = 0
cu:
	nN = 0
	db = nJ
	dc = nK
	dd = nN
	de = nL
	df = nN
	dg = nM
w:
	fd = 0
	L = db
	G = dc
	N = dd
	O = fd
	P = fd
	Q = de
	R = df
	S = dg
	T = fd
h:
	nO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	if O == 0 {
		dh = L
		di = N
		bm = P
		dj = Q
		dk = R
		dl = S
		bn = T
		goto C
	}
	dQ = L
	dR = N
	dS = O
	dT = P
	dU = Q
	dV = R
	dW = S
	dX = T
cv:
	nQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nQ {
		dh = dQ
		di = dR
		bm = dT
		dj = dU
		dk = dV
		dl = dW
		bn = dX
		goto C
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nR
	if nR != 0 {
		dh = dQ
		di = dR
		bm = dT
		dj = dU
		dk = dV
		dl = dW
		bn = dX
		goto C
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	dh = dQ
	di = dR
	bm = dT
	dj = dU
	dk = dV
	dl = dW
	bn = dX
C:
	if bm == 0 {
		goto D
	}
	nS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nS {
		goto D
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nT
	if nT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	if bn == 0 {
		goto E
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nU {
		goto E
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nV
	if nV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
E:
	if di == 0 {
		dm = b
		dn = dh
		do = dj
		dp = dk
		dq = dl
		goto F
	}
	bo = b
	bp = dh
	bq = di
	br = dj
	bs = dk
	bt = dl
x:
	nW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nW {
		dm = bo
		dn = bp
		do = br
		dp = bs
		dq = bt
		goto F
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nX
	if nX != 0 {
		dm = bo
		dn = bp
		do = br
		dp = bs
		dq = bt
		goto F
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	dm = bo
	dn = bp
	do = br
	dp = bs
	dq = bt
F:
	if dp == 0 {
		dr = dm
		ds = dn
		dt = do
		du = dq
		goto G
	}
	bu = dm
	bv = dn
	bw = do
	bx = dp
	by = dq
y:
	nY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nY {
		dr = bu
		ds = bv
		dt = bw
		du = by
		goto G
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nZ
	if nZ != 0 {
		dr = bu
		ds = bv
		dt = bw
		du = by
		goto G
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	dr = bu
	ds = bv
	dt = bw
	du = by
G:
	if du == 0 {
		dv = dr
		dw = ds
		dx = dt
		goto H
	}
	aX = dr
	aY = ds
	aZ = dt
	a0 = du
q:
	n0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n0 {
		dv = aX
		dw = aY
		dx = aZ
		goto H
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n1
	if n1 != 0 {
		dv = aX
		dw = aY
		dx = aZ
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dv = aX
	dw = aY
	dx = aZ
H:
	if dx != 0 {
		dy = dv
		dz = dw
		dA = dx
		goto I
	}
	d = 1
	c = dv
	e = dw
	goto a
I:
	fe = 1
	n2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < n2 {
		d = fe
		c = dy
		e = dz
		goto a
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = n3
	if n3 != 0 {
		d = fe
		c = dy
		e = dz
		goto a
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	d = fe
	c = dy
	e = dz
	goto a
ct:
	gh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gh {
		goto ak
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gi
	if gi != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ak:
	gj = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ph
	el = 1
	pi = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[50])))
	a2 = Fn10051(m, pi, b+48, el)
	a = m.M
	if a2 == 0 {
		d = el
		c = b
		e = 2
		goto a
	}
	gk = 2
	pj = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[49])))
	bB = Fn10052(m, a2, gl)
	a = m.M
	if bB == 0 {
		z = gk
		A = a2
		B = cp
		goto f
	}
	gm = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[35])))
	pm = m.Env.PyDict_SetItem(m, pl, gl, bB)
	a = m.M
	if pm < gm {
		aw = gk
		ax = a2
		ay = bB
		az = gm
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gn {
		goto al
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gp
	if gp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
al:
	gq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gq {
		goto am
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gr
	if gr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	em = m.G1
	yv = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = yv
	pn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pn
	gs = 3
	po = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53])))
	D = Fn10051(m, po, b+48, gs)
	a = m.M
	if D == 0 {
		d = el
		c = b
		e = gs
		goto a
	}
	en = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[52])))
	gu = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[54])))
	bC = 3
	gv = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[51])))
	bD = Fn10052(m, D, gv)
	a = m.M
	if bD == 0 {
		x = bC
		y = D
		goto d
	}
	gw = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[35])))
	pr = m.Env.PyDict_SetItem(m, pq, gv, bD)
	a = m.M
	if pr < gw {
		e3 = bC
		e4 = D
		e5 = bD
		e6 = gw
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gx {
		goto an
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gy
	if gy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
an:
	bE = Fn10052(m, D, gu)
	a = m.M
	if bE == 0 {
		x = bC
		y = D
		goto d
	}
	gz = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[35])))
	pu = m.Env.PyDict_SetItem(m, pt, gu, bE)
	a = m.M
	if pu < gz {
		aq = bC
		ar = D
		as = bE
		at = gz
		goto i
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gA {
		goto ao
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gB
	if gB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ao:
	bF = Fn10052(m, D, gt)
	a = m.M
	if bF == 0 {
		x = bC
		y = D
		goto d
	}
	gC = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[35])))
	px = m.Env.PyDict_SetItem(m, pw, gt, bF)
	a = m.M
	if px < gC {
		aw = bC
		ax = D
		ay = bF
		az = gC
		goto j
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gD {
		goto ap
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gE
	if gE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ap:
	gF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gF {
		goto aq
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gG
	if gG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	gH = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = py
	gI = 1
	pz = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[56])))
	a3 = Fn10051(m, pz, b+48, gI)
	a = m.M
	if a3 != 0 {
		goto cw
	}
	d = gI
	c = b
	e = 4
	goto a
d:
	z = x
	A = y
	B = 0
	goto f
ar:
	fc = 0
	L = nD
	G = nE
	N = fc
	O = nF
	P = fc
	Q = nG
	R = nH
	S = nI
	T = fc
	goto h
K:
	nD = e7
	nE = e8
	nF = e9
	nG = fa
	nH = 0
	nI = fb
	goto ar
J:
	e7 = e3
	e8 = e4
	e9 = e5
	fa = e6
	fb = 0
	goto K
i:
	e7 = aq
	e8 = ar
	e9 = as
	fa = 0
	fb = at
	goto K
o:
	da = 0
	L = cg
	G = ch
	N = da
	O = da
	P = ci
	Q = da
	R = cj
	S = da
	T = da
	goto h
L:
	L = H
	G = l
	N = eZ
	O = am
	P = 0
	Q = e0
	R = e1
	S = e2
	T = V
	goto h
as:
	eZ = av
	e0 = nC
	e1 = aL
	e2 = 0
	goto L
at:
	nB = 0
	db = nx
	dc = ny
	dd = nz
	de = nB
	df = nA
	dg = nB
	goto w
au:
	db = ns
	dc = nt
	dd = nu
	de = nv
	df = 0
	dg = nw
	goto w
k:
	ns = aG
	nt = aH
	nu = aI
	nv = 0
	nw = aJ
	goto au
n:
	aX = b
	aY = jU
	aZ = 0
	a0 = r
	goto q
l:
	aX = b
	aY = jU
	aZ = q
	a0 = r
	goto q
g:
	nr = 0
	bo = b
	bp = ae
	bq = af
	br = ag
	bs = nr
	bt = nr
	goto x
z:
	bo = b
	bp = eA
	bq = aM
	br = I
	bs = dP
	bt = 0
	goto x
r:
	bo = b
	bp = eA
	bq = aM
	br = I
	bs = J
	bt = 0
	goto x
c:
	nJ = n
	nK = o
	nL = 0
	nM = p
	goto cu
av:
	nq = 0
	dQ = nk
	dR = nl
	dS = nm
	dT = nn
	dU = nq
	dV = no
	dW = nq
	dX = np
	goto cv
aw:
	nk = nf
	nl = ng
	nm = nh
	nn = ni
	no = 0
	np = nj
	goto av
s:
	ne = 0
	nf = c7
	ng = ne
	nh = c8
	ni = c9
	nj = ne
	goto aw
t:
	nf = c4
	ng = g
	nh = c5
	ni = c6
	nj = 0
	goto aw
p:
	ns = cc
	nt = cd
	nu = ce
	nv = cf
	nw = 0
	goto au
A:
	jQ = 0
	b8 = m.Env.PySet_New(m, jQ)
	a = m.M
	if b8 != 0 {
		goto cx
	}
	d = f
	c = b
	e = 47
	goto a
cy:
	jo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jo {
		goto ax
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jp
	if jp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ax:
	jq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jq {
		goto ay
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jr
	if jr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ay:
	js = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[35])))
	r6 = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[57])))
	r7 = m.Env.PyDict_SetItem(m, r5, r6, b1)
	a = m.M
	if 0 <= r7 {
		goto cz
	}
	dy = b
	dz = 43
	dA = b1
	goto I
j:
	jn = 0
	nD = aw
	nE = ax
	nF = ay
	nG = jn
	nH = az
	nI = jn
	goto ar
cw:
	gJ = 4
	pA = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[55])))
	bG = Fn10052(m, a3, gK)
	a = m.M
	if bG == 0 {
		x = gJ
		y = a3
		goto d
	}
	gL = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[35])))
	pD = m.Env.PyDict_SetItem(m, pC, gK, bG)
	a = m.M
	if pD < gL {
		aw = gJ
		ax = a3
		ay = bG
		az = gL
		goto j
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gM {
		goto az
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gN
	if gN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
az:
	gO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gO {
		goto aA
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gP
	if gP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aA:
	gQ = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pE
	eo = 1
	pF = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[59])))
	a4 = Fn10051(m, pF, b+48, eo)
	a = m.M
	if a4 == 0 {
		d = eo
		c = b
		e = 5
		goto a
	}
	gR = 5
	pG = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[58])))
	bH = Fn10052(m, a4, gS)
	a = m.M
	if bH == 0 {
		x = gR
		y = a4
		goto d
	}
	gT = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[35])))
	pJ = m.Env.PyDict_SetItem(m, pI, gS, bH)
	a = m.M
	if pJ < gT {
		aw = gR
		ax = a4
		ay = bH
		az = gT
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gU {
		goto aB
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gV
	if gV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aB:
	gW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gW {
		goto aC
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gX
	if gX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	U = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pN
	yw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yw
	pO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pP
	yx = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yx
	pQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[70])))
	bI = Fn10051(m, pS, b+48, 12)
	a = m.M
	if bI == 0 {
		d = eo
		c = b
		e = 6
		goto a
	}
	ah = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	pU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pW
	yy = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = yy
	pX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pY
	yz = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = yz
	pZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p0
	ep = 0
cA:
	gY = *(*int32)(unsafe.Add(a, uint32(b+48+ep)))
	bJ = Fn10052(m, bI, gY)
	a = m.M
	if bJ == 0 {
		goto aD
	}
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[35])))
	p3 = m.Env.PyDict_SetItem(m, p2, gY, bJ)
	a = m.M
	if p3 < 0 {
		goto aD
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gZ {
		goto aE
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = g0
	if g0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aE:
	g1 = ep + 4
	if g1 != 48 {
		ep = g1
		goto cA
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g2 {
		goto aF
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g3
	if g3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	g4 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p4
	g5 = 1
	p5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[72])))
	a5 = Fn10051(m, p5, b+48, g5)
	a = m.M
	if a5 != 0 {
		goto cB
	}
	d = g5
	c = b
	e = 8
	goto a
aG:
	hz = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hz {
		goto aH
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hA
	if hA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	if hy == 0 {
		goto B
	}
	hB = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[74])))
	a7 = Fn10051(m, qw, b+48, 1)
	a = m.M
	if a7 != 0 {
		goto cC
	}
	d = 1
	c = b
	e = 13
	goto a
aD:
	e3 = 6
	e4 = bI
	e5 = bJ
	e6 = 0
	goto J
cB:
	g6 = 8
	p6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[71])))
	bK = Fn10052(m, a5, g7)
	a = m.M
	if bK == 0 {
		x = g6
		y = a5
		goto d
	}
	g8 = 0
	p7 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[35])))
	p9 = m.Env.PyDict_SetItem(m, p8, g7, bK)
	a = m.M
	if p9 < g8 {
		aw = g6
		ax = a5
		ay = bK
		az = g8
		goto j
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g9 {
		goto aI
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ha
	if ha != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aI:
	hb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hb {
		goto aJ
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hc
	if hc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aJ:
	hd = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qa
	f = 1
	qb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[74])))
	a6 = Fn10051(m, qb, b+48, f)
	a = m.M
	if a6 == 0 {
		d = f
		c = b
		e = 9
		goto a
	}
	he = 9
	qc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[75])))
	bL = Fn10052(m, a6, hf)
	a = m.M
	if bL == 0 {
		x = he
		y = a6
		goto d
	}
	hg = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[35])))
	qf = m.Env.PyDict_SetItem(m, qe, hf, bL)
	a = m.M
	if qf < hg {
		aw = he
		ax = a6
		ay = bL
		az = hg
		goto j
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hh {
		goto aK
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hi
	if hi != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aK:
	hj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hj {
		goto aL
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hk
	if hk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	eq = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[78])))
	ai = Fn10051(m, qi, b+48, 2)
	a = m.M
	if ai == 0 {
		d = f
		c = b
		e = 10
		goto a
	}
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[77])))
	dK = 10
	hn = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[76])))
	bM = Fn10052(m, ai, hn)
	a = m.M
	if bM == 0 {
		x = dK
		y = ai
		goto d
	}
	ho = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[35])))
	ql = m.Env.PyDict_SetItem(m, qk, hn, bM)
	a = m.M
	if ql < ho {
		aq = dK
		ar = ai
		as = bM
		at = ho
		goto i
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hp {
		goto aM
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hq
	if hq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aM:
	bN = Fn10052(m, ai, hm)
	a = m.M
	if bN == 0 {
		x = dK
		y = ai
		goto d
	}
	hr = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[35])))
	qo = m.Env.PyDict_SetItem(m, qn, hm, bN)
	a = m.M
	if qo < hr {
		aw = dK
		ax = ai
		ay = bN
		az = hr
		goto j
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hs {
		goto aN
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ht
	if ht != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aN:
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hu {
		goto aO
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hv
	if hv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[60])))
	aj = Fn10053(m, qq)
	a = m.M
	if aj == 0 {
		d = f
		c = b
		e = 12
		goto a
	}
	qr = m.G18
	if aj == qr {
		goto aP
	}
	qs = m.G17
	if aj == qs {
		goto aP
	}
	qt = m.G5
	if aj != qt {
		goto cD
	}
aP:
	qu = m.G18
	hy = base.B2i32(aj == qu)
	goto aG
cD:
	hw = 0
	hx = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if hw <= hx {
		hy = hx
		goto aG
	}
	z = 12
	A = aj
	B = hw
	goto f
B:
	hJ = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[79])))
	qC = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[80])))
	h = Fn10054(m, qB, qC)
	a = m.M
	if h != 0 {
		goto cE
	}
	d = f
	c = b
	e = 16
	goto a
cC:
	hC = 13
	qx = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[73])))
	bO = Fn10052(m, a7, hD)
	a = m.M
	if bO == 0 {
		x = hC
		y = a7
		goto d
	}
	hE = 0
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[35])))
	qA = m.Env.PyDict_SetItem(m, qz, hD, bO)
	a = m.M
	if qA < hE {
		aw = hC
		ax = a7
		ay = bO
		az = hE
		goto j
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aQ:
	hH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hH {
		goto B
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hI
	if hI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto B
cE:
	qD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qE = m.G16
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[81])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[82])))
	if qD != qE {
		goto cF
	}
	qF = m.Env.PyDict_SetItem(m, h, hM, hL)
	a = m.M
	hN = qF
cG:
	er = 0
	if er <= hN {
		goto cH
	}
	z = 17
	A = h
	B = er
	goto f
cF:
	qG = m.Env.PyObject_SetItem(m, h, hM, hL)
	a = m.M
	hN = qG
	goto cG
cH:
	au = 19
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		z = au
		A = h
		B = er
		goto f
	}
	hO = 0
	hP = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[83])))
	qI = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[75])))
	qJ = m.Env.PyDict_SetItem(m, j, qH, qI)
	a = m.M
	if qJ < hO {
		aq = au
		ar = h
		as = j
		at = hO
		goto i
	}
	hQ = 0
	hR = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[84])))
	qL = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[85])))
	qM = m.Env.PyDict_SetItem(m, j, qK, qL)
	a = m.M
	if qM < hQ {
		aq = au
		ar = h
		as = j
		at = hQ
		goto i
	}
	hS = 0
	hT = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[86])))
	qO = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[85])))
	qP = m.Env.PyDict_SetItem(m, j, qN, qO)
	a = m.M
	if qP < hS {
		aq = au
		ar = h
		as = j
		at = hS
		goto i
	}
	hU = 0
	hV = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[87])))
	qR = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[85])))
	qS = m.Env.PyDict_SetItem(m, j, qQ, qR)
	a = m.M
	if qS < hU {
		aq = au
		ar = h
		as = j
		at = hU
		goto i
	}
	hW = 0
	hX = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[88])))
	qU = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[85])))
	qV = m.Env.PyDict_SetItem(m, j, qT, qU)
	a = m.M
	if qV < hW {
		aq = au
		ar = h
		as = j
		at = hW
		goto i
	}
	hY = 0
	hZ = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[89])))
	qX = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[85])))
	qY = m.Env.PyDict_SetItem(m, j, qW, qX)
	a = m.M
	if qY < hY {
		aq = au
		ar = h
		as = j
		at = hY
		goto i
	}
	es = 0
	cq = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[90])))
	q0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[80])))
	q1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[35])))
	q2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[91])))
	ak = Fn10055(m, cq+917200, qZ, es, q0, q1, q2)
	a = m.M
	if ak == es {
		aq = au
		ar = h
		as = j
		at = es
		goto i
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	q4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(ak)+64)) = et
	h0 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h0 + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = j
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr + 1
	if cr == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	q5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q6 = m.G16
	q7 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[93])))
	if q5 != q6 {
		goto cJ
	}
	q8 = m.Env.PyDict_SetItem(m, h, h1, ak)
	a = m.M
	h2 = q8
cK:
	h3 = 0
	if h2 < h3 {
		cg = au
		ch = h
		ci = ak
		cj = h3
		goto o
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h4 {
		goto aR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h5
	if h5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	h6 = 16
	h7 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[79])))
	rb = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[38])))
	a8 = Fn10056(m, ra, rb, h)
	a = m.M
	if a8 == 0 {
		x = h6
		y = h
		goto d
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	h8 = 0
	h9 = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[35])))
	re = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[79])))
	rf = m.Env.PyDict_SetItem(m, rd, re, a8)
	a = m.M
	if rf < h8 {
		cg = h6
		ch = h
		ci = a8
		cj = h8
		goto o
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ia {
		goto aS
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ib
	if ib != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aS:
	ic = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ic {
		goto aT
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = id
	if id != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[60])))
	al = Fn10053(m, rh)
	a = m.M
	if al != 0 {
		goto cL
	}
	d = f
	c = b
	e = 36
	goto a
cJ:
	q9 = m.Env.PyObject_SetItem(m, h, h1, ak)
	a = m.M
	h2 = q9
	goto cK
cL:
	ri = m.G18
	if al == ri {
		goto aU
	}
	rj = m.G17
	if al == rj {
		goto aU
	}
	rk = m.G5
	if al != rk {
		goto cM
	}
aU:
	rl = m.G18
	ih = base.B2i32(al == rl)
cN:
	ii = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	if ih == 0 {
		goto A
	}
	ik = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	rn = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[95])))
	a9 = Fn10051(m, rn, b+48, 1)
	a = m.M
	if a9 != 0 {
		goto cO
	}
	d = 1
	c = b
	e = 37
	goto a
cM:
	ie = 0
	ig = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if ie <= ig {
		ih = ig
		goto cN
	}
	z = 36
	A = al
	B = ie
	goto f
cO:
	il = 37
	ro = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[94])))
	bP = Fn10052(m, a9, im)
	a = m.M
	if bP == 0 {
		x = il
		y = a9
		goto d
	}
	in = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[35])))
	rr = m.Env.PyDict_SetItem(m, rq, im, bP)
	a = m.M
	if rr < in {
		cg = il
		ch = a9
		ci = bP
		cj = in
		goto o
	}
	io = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < io {
		goto aW
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ip
	if ip != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aW:
	iq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iq {
		goto aX
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ir
	if ir != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aX:
	is = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[97])))
	ba = Fn10051(m, rt, b+48, 1)
	a = m.M
	if ba == 0 {
		d = 1
		c = b
		e = 39
		goto a
	}
	it = 39
	ru = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[96])))
	bQ = Fn10052(m, ba, iu)
	a = m.M
	if bQ == 0 {
		x = it
		y = ba
		goto d
	}
	iv = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[35])))
	rx = m.Env.PyDict_SetItem(m, rw, iu, bQ)
	a = m.M
	if rx < iv {
		cg = it
		ch = ba
		ci = bQ
		cj = iv
		goto o
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto aY
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	iy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iy {
		goto aZ
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iz
	if iz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aZ:
	iA = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[99])))
	bb = Fn10051(m, rz, b+48, 1)
	a = m.M
	if bb == 0 {
		d = 1
		c = b
		e = 40
		goto a
	}
	iB = 40
	rA = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[98])))
	bR = Fn10052(m, bb, iC)
	a = m.M
	if bR == 0 {
		x = iB
		y = bb
		goto d
	}
	iD = 0
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[35])))
	rD = m.Env.PyDict_SetItem(m, rC, iC, bR)
	a = m.M
	if rD < iD {
		cg = iB
		ch = bb
		ci = bR
		cj = iD
		goto o
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iE {
		goto a0
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iF
	if iF != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iG {
		goto a1
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iH
	if iH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a1:
	iI = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[101])))
	bc = Fn10051(m, rF, b+48, 1)
	a = m.M
	if bc == 0 {
		d = 1
		c = b
		e = 41
		goto a
	}
	iJ = 41
	rG = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[100])))
	bS = Fn10052(m, bc, iK)
	a = m.M
	if bS == 0 {
		x = iJ
		y = bc
		goto d
	}
	iL = 0
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[35])))
	rJ = m.Env.PyDict_SetItem(m, rI, iK, bS)
	a = m.M
	if rJ < iL {
		cg = iJ
		ch = bc
		ci = bS
		cj = iL
		goto o
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iM {
		goto a2
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iN
	if iN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a2:
	iO = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iO {
		goto a3
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iP
	if iP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a3:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[62])))
	l = Fn10053(m, rL)
	a = m.M
	if l == 0 {
		d = 1
		c = b
		e = 43
		goto a
	}
	bT = 0
	H = 43
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[65])))
	bd = Fn10053(m, rN)
	a = m.M
	if bd == 0 {
		e3 = H
		e4 = l
		e5 = bT
		e6 = 0
		goto J
	}
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[100])))
	bU = Fn10053(m, rP)
	a = m.M
	if bU == 0 {
		cs = 0
		L = H
		G = l
		N = cs
		O = bT
		P = bd
		Q = cs
		R = cs
		S = cs
		T = cs
		goto h
	}
	V = Fn10057(m, bd, bU)
	a = m.M
	if V == 0 {
		ct = 0
		L = H
		G = l
		N = ct
		O = bU
		P = bd
		Q = ct
		R = ct
		S = ct
		T = ct
		goto h
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iQ {
		goto a4
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iR
	if iR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	iS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iS {
		goto a5
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iT
	if iT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a5:
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[61])))
	am = Fn10053(m, rR)
	a = m.M
	if am == 0 {
		cu = 0
		L = H
		G = l
		N = cu
		O = bT
		P = cu
		Q = cu
		R = cu
		S = cu
		T = V
		goto h
	}
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[63])))
	be = Fn10053(m, rT)
	a = m.M
	if be == 0 {
		dL = 0
		eZ = dL
		e0 = dL
		e1 = dL
		e2 = dL
		goto L
	}
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[61])))
	bV = Fn10053(m, rV)
	a = m.M
	if bV != 0 {
		goto cP
	}
	eu = 0
	iX = eu
	iY = eu
	iZ = eu
cQ:
	L = H
	G = l
	N = 0
	O = am
	P = be
	Q = iX
	R = iY
	S = iZ
	T = V
	goto h
cR:
	i0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < i0 {
		goto a6
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = i1
	if i1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a6:
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i2 {
		goto a7
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i3
	if i3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a7:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[98])))
	aL = Fn10053(m, rY)
	a = m.M
	if aL != 0 {
		goto cS
	}
	ew = 0
	eZ = av
	e0 = ew
	e1 = ew
	e2 = ew
	goto L
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	rW = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	bW = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bW == 0 {
		ev = 0
		L = H
		G = l
		N = bV
		O = am
		P = be
		Q = ev
		R = ev
		S = ev
		T = V
		goto h
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iU {
		goto a8
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iV
	if iV != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a8:
	av = Fn10057(m, be, bW)
	a = m.M
	if av != 0 {
		goto cR
	}
	iW = 0
	iX = iW
	iY = bW
	iZ = iW
	goto cQ
cS:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[102])))
	bf = Fn10053(m, r0)
	a = m.M
	if bf == 0 {
		nC = 0
		goto as
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[96])))
	bX = Fn10053(m, r2)
	a = m.M
	if bX == 0 {
		i4 = 0
		L = H
		G = l
		N = av
		O = am
		P = bf
		Q = i4
		R = aL
		S = i4
		T = V
		goto h
	}
	bY = Fn10057(m, bf, bX)
	a = m.M
	if bY == 0 {
		L = H
		G = l
		N = av
		O = am
		P = bf
		Q = 0
		R = aL
		S = bX
		T = V
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < i5 {
		goto a9
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = i6
	if i6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a9:
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < i7 {
		goto ba
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = i8
	if i8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bg = Fn10058(m, b+48, 5)
	a = m.M
	if bg == 0 {
		nC = bY
		goto as
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto bb
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	jb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jb {
		goto bc
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jc
	if jc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bc:
	jd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jd {
		goto bd
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = je
	if je != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	jf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jg
	if jg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
be:
	jh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jh {
		goto bf
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ji
	if ji != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bf:
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[61])))
	bZ = Fn10053(m, r4)
	a = m.M
	if bZ == 0 {
		aq = H
		ar = l
		as = bT
		at = bg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	b0 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b0 == 0 {
		e7 = H
		e8 = l
		e9 = bT
		fa = bZ
		fb = bg
		goto K
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jj {
		goto bg
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jk
	if jk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	jl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jl {
		goto bh
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jm
	if jm != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bh:
	b1 = Fn10057(m, l, b0)
	a = m.M
	if b1 != 0 {
		goto cy
	}
	aw = H
	ax = l
	ay = bT
	az = b0
	goto j
cz:
	jt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jt {
		goto bi
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ju
	if ju != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bi:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[103])))
	bh = Fn10053(m, r9)
	a = m.M
	if bh == 0 {
		d = 1
		c = b
		e = 44
		goto a
	}
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[57])))
	b2 = Fn10053(m, sb)
	a = m.M
	if b2 == 0 {
		dy = b
		dz = 44
		dA = bh
		goto I
	}
	b3 = Fn10057(m, bh, b2)
	a = m.M
	if b3 == 0 {
		bu = b
		bv = 44
		bw = bh
		bx = b2
		by = 0
		goto y
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jv {
		goto bj
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jw
	if jw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	jx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jx {
		goto bk
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jy
	if jy != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bk:
	bi = 0
	jz = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[35])))
	sd = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[104])))
	se = m.Env.PyDict_SetItem(m, sc, sd, b3)
	a = m.M
	if !(bi <= se) {
		cc = 44
		cd = b3
		ce = bi
		cf = 0
		goto p
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto bl
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bl:
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[63])))
	an = Fn10053(m, sg)
	a = m.M
	if an == 0 {
		d = 1
		c = b
		e = 45
		goto a
	}
	cv = 45
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[103])))
	bj = Fn10053(m, si)
	a = m.M
	if bj == 0 {
		cc = cv
		cd = an
		ce = bi
		cf = 0
		goto p
	}
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[79])))
	b4 = Fn10053(m, sk)
	a = m.M
	if b4 == 0 {
		nx = cv
		ny = an
		nz = bi
		nA = bj
		goto at
	}
	b5 = Fn10057(m, bj, b4)
	a = m.M
	if b5 == 0 {
		db = cv
		dc = an
		dd = bi
		de = b4
		df = bj
		dg = 0
		goto w
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jC {
		goto bm
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jD
	if jD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bm:
	jE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jE {
		goto bn
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jF
	if jF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	sl = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sl
	b6 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if b6 == 0 {
		aG = cv
		aH = an
		aI = bi
		aJ = b5
		goto k
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jG {
		goto bo
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jH
	if jH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bo:
	b7 = Fn10057(m, an, b6)
	a = m.M
	if b7 == 0 {
		cc = cv
		cd = an
		ce = bi
		cf = b6
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jI {
		goto bp
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jJ
	if jJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	jK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bq:
	jM = 0
	jN = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[35])))
	sn = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[105])))
	so = m.Env.PyDict_SetItem(m, sm, sn, b7)
	a = m.M
	if !(jM <= so) {
		aX = b
		aY = 45
		aZ = jM
		a0 = b7
		goto q
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jO {
		goto A
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jP
	if jP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	goto A
cx:
	jR = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[35])))
	sq = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[106])))
	sr = m.Env.PyDict_SetItem(m, sp, sq, b8)
	a = m.M
	if !(0 <= sr) {
		aX = b
		aY = 47
		aZ = jQ
		a0 = b8
		goto q
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jS {
		goto br
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jT
	if jT != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
br:
	ex = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[35])))
	st = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[107])))
	su = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[108])))
	sv = m.Env.PyDict_SetItem(m, ss, st, su)
	a = m.M
	if !(0 <= sv) {
		d = f
		c = b
		e = 48
		goto a
	}
	ey = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[35])))
	sx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[109])))
	sy = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[110])))
	sz = m.Env.PyDict_SetItem(m, sw, sx, sy)
	a = m.M
	if !(0 <= sz) {
		d = f
		c = b
		e = 49
		goto a
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		d = f
		c = b
		e = 52
		goto a
	}
	jU = 52
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[84])))
	sC = m.G17
	sD = m.Env.PyDict_SetItem(m, r, sB, sC)
	a = m.M
	if sD < 0 {
		goto n
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[86])))
	sG = m.G17
	sH = m.Env.PyDict_SetItem(m, r, sF, sG)
	a = m.M
	if sH < 0 {
		goto n
	}
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[87])))
	sK = m.G17
	sL = m.Env.PyDict_SetItem(m, r, sJ, sK)
	a = m.M
	if sL < 0 {
		goto n
	}
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[88])))
	sO = m.G18
	sP = m.Env.PyDict_SetItem(m, r, sN, sO)
	a = m.M
	if sP < 0 {
		goto n
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[111])))
	sS = m.G5
	sT = m.Env.PyDict_SetItem(m, r, sR, sS)
	a = m.M
	if sT < 0 {
		goto n
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[112])))
	sW = m.G17
	sX = m.Env.PyDict_SetItem(m, r, sV, sW)
	a = m.M
	if sX < 0 {
		goto n
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto n
	}
	jV = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[84])))
	sZ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[85])))
	s0 = m.Env.PyDict_SetItem(m, q, sY, sZ)
	a = m.M
	if s0 < 0 {
		goto l
	}
	jW = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[86])))
	s2 = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[85])))
	s3 = m.Env.PyDict_SetItem(m, q, s1, s2)
	a = m.M
	if s3 < 0 {
		goto l
	}
	jX = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[87])))
	s5 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[85])))
	s6 = m.Env.PyDict_SetItem(m, q, s4, s5)
	a = m.M
	if s6 < 0 {
		goto l
	}
	jY = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[88])))
	s8 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[85])))
	s9 = m.Env.PyDict_SetItem(m, q, s7, s8)
	a = m.M
	if s9 < 0 {
		goto l
	}
	jZ = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[111])))
	tb = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[113])))
	tc = m.Env.PyDict_SetItem(m, q, ta, tb)
	a = m.M
	if tc < 0 {
		goto l
	}
	j0 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[112])))
	te = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[85])))
	tf = m.Env.PyDict_SetItem(m, q, td, te)
	a = m.M
	if tf < 0 {
		goto l
	}
	j1 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[114])))
	th = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[115])))
	ti = m.Env.PyDict_SetItem(m, q, tg, th)
	a = m.M
	if ti < 0 {
		goto l
	}
	j2 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[116])))
	tk = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[117])))
	tl = m.Env.PyDict_SetItem(m, q, tj, tk)
	a = m.M
	if tl < 0 {
		goto l
	}
	cw = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[118])))
	j3 = 0
	tn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[80])))
	to = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	tp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[119])))
	aA = Fn10055(m, cw+917216, tm, j3, tn, to, tp)
	a = m.M
	if aA == j3 {
		goto l
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = r
	j4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j4 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = j4 + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = q
	j5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j5 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = j5 + 1
cU:
	j6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j6 {
		goto bs
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j7
	if j7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bs:
	j8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < j8 {
		goto bt
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j9
	if j9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bt:
	ka = 0
	kb = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[35])))
	ts = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[118])))
	tt = m.Env.PyDict_SetItem(m, tr, ts, aA)
	a = m.M
	if !(ka <= tt) {
		z = 52
		A = aA
		B = ka
		goto f
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kc {
		goto bu
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kd
	if kd != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bu:
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[69])))
	aB = Fn10053(m, tv)
	a = m.M
	if aB == 0 {
		d = f
		c = b
		e = 107
		goto a
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		aX = b
		aY = 107
		aZ = 0
		a0 = aB
		goto q
	}
	ez = 107
	ke = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[120])))
	tx = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[75])))
	ty = m.Env.PyDict_SetItem(m, W, tw, tx)
	a = m.M
	if !(0 <= ty) {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	kf = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[116])))
	tA = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[121])))
	tB = m.Env.PyDict_SetItem(m, W, tz, tA)
	a = m.M
	if !(0 <= tB) {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	cx = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[122])))
	tD = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	tE = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[35])))
	tF = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[123])))
	bk = Fn10055(m, cx+917232, tC, 0, tD, tE, tF)
	a = m.M
	if bk == 0 {
		bu = b
		bv = ez
		bw = 0
		bx = W
		by = aB
		goto y
	}
	tG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = W
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cy + 1
	if cy == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cy
	if cy != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	b9 = Fn10059(m, aB, b+52, -2147483647)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kg {
		goto bv
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kh
	if kh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bv:
	ki = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ki {
		goto bw
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kj
	if kj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	if b9 == 0 {
		d = f
		c = b
		e = 107
		goto a
	}
	kk = 0
	kl = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[35])))
	tI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[122])))
	tJ = m.Env.PyDict_SetItem(m, tH, tI, b9)
	a = m.M
	if !(kk <= tJ) {
		z = 107
		A = b9
		B = kk
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < km {
		goto bx
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kn
	if kn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bx:
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[69])))
	aM = Fn10053(m, tL)
	a = m.M
	if aM == 0 {
		d = f
		c = b
		e = 112
		goto a
	}
	eA = 112
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ae = eA
		af = aM
		ag = 0
		goto g
	}
	ko = 0
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[84])))
	tO = m.G17
	tP = m.Env.PyDict_SetItem(m, I, tN, tO)
	a = m.M
	if tP < ko {
		dP = ko
		goto z
	}
	kp = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[112])))
	tS = m.G17
	tT = m.Env.PyDict_SetItem(m, I, tR, tS)
	a = m.M
	if tT < kp {
		dP = kp
		goto z
	}
	eB = 0
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[89])))
	tW = m.G17
	tX = m.Env.PyDict_SetItem(m, I, tV, tW)
	a = m.M
	if tX < eB {
		dP = eB
		goto z
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		dP = eB
		goto z
	}
	kq = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[84])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[85])))
	t0 = m.Env.PyDict_SetItem(m, J, tY, tZ)
	a = m.M
	if t0 < 0 {
		goto r
	}
	kr = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[112])))
	t2 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[85])))
	t3 = m.Env.PyDict_SetItem(m, J, t1, t2)
	a = m.M
	if t3 < 0 {
		goto r
	}
	ks = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[89])))
	t5 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[85])))
	t6 = m.Env.PyDict_SetItem(m, J, t4, t5)
	a = m.M
	if t6 < 0 {
		goto r
	}
	kt = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[116])))
	t8 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[117])))
	t9 = m.Env.PyDict_SetItem(m, J, t7, t8)
	a = m.M
	if t9 < 0 {
		goto r
	}
	cz = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[122])))
	ku = 0
	ub = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[80])))
	uc = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[35])))
	ud = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[124])))
	aN = Fn10055(m, cz+917248, ua, ku, ub, uc, ud)
	a = m.M
	if aN == ku {
		goto r
	}
	ue = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = I
	kv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kv {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = kv + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = J
	kw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kw + 1
cW:
	kx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kx {
		goto by
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ky
	if ky != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
by:
	kz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kz {
		goto bz
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kA
	if kA != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	ca = Fn10059(m, aM, b+52, -2147483647)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kB {
		goto bA
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kC
	if kC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bA:
	kD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kD {
		goto bB
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kE
	if kE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	if ca == 0 {
		d = f
		c = b
		e = 112
		goto a
	}
	kF = 0
	kG = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[35])))
	ug = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[122])))
	uh = m.Env.PyDict_SetItem(m, uf, ug, ca)
	a = m.M
	if !(kF <= uh) {
		z = 112
		A = ca
		B = kF
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kH {
		goto bC
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kI
	if kI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
bC:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = f
		c = b
		e = 119
		goto a
	}
	kJ = 0
	ao = 119
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[84])))
	uk = m.G17
	ul = m.Env.PyDict_SetItem(m, i, uj, uk)
	a = m.M
	if ul < kJ {
		n = ao
		o = i
		p = kJ
		goto c
	}
	kK = 0
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[112])))
	uo = m.G17
	up = m.Env.PyDict_SetItem(m, i, un, uo)
	a = m.M
	if up < kK {
		n = ao
		o = i
		p = kK
		goto c
	}
	eC = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[89])))
	us = m.G17
	ut = m.Env.PyDict_SetItem(m, i, ur, us)
	a = m.M
	if ut < eC {
		n = ao
		o = i
		p = eC
		goto c
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		n = ao
		o = i
		p = eC
		goto c
	}
	kL = 0
	kM = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[120])))
	uv = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[125])))
	uw = m.Env.PyDict_SetItem(m, k, uu, uv)
	a = m.M
	if uw < kL {
		aG = ao
		aH = i
		aI = k
		aJ = kL
		goto k
	}
	kN = 0
	kO = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[84])))
	uy = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[85])))
	uz = m.Env.PyDict_SetItem(m, k, ux, uy)
	a = m.M
	if uz < kN {
		aG = ao
		aH = i
		aI = k
		aJ = kN
		goto k
	}
	kP = 0
	kQ = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[112])))
	uB = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[85])))
	uC = m.Env.PyDict_SetItem(m, k, uA, uB)
	a = m.M
	if uC < kP {
		aG = ao
		aH = i
		aI = k
		aJ = kP
		goto k
	}
	kR = 0
	kS = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[89])))
	uE = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[85])))
	uF = m.Env.PyDict_SetItem(m, k, uD, uE)
	a = m.M
	if uF < kR {
		aG = ao
		aH = i
		aI = k
		aJ = kR
		goto k
	}
	kT = 0
	kU = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[116])))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[126])))
	uI = m.Env.PyDict_SetItem(m, k, uG, uH)
	a = m.M
	if uI < kT {
		aG = ao
		aH = i
		aI = k
		aJ = kT
		goto k
	}
	eD = 0
	cA = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[122])))
	uK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[80])))
	uL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[35])))
	uM = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[127])))
	ap = Fn10055(m, cA+917264, uJ, eD, uK, uL, uM)
	a = m.M
	if ap == eD {
		aG = ao
		aH = i
		aI = k
		aJ = eD
		goto k
	}
	uN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	uO = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = eE
	kV = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kV {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kV + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = i
	kW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kW {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kW + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = k
	kX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kX + 1
cZ:
	kY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kY {
		goto bD
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kZ
	if kZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bD:
	k0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k0 {
		goto bE
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k1
	if k1 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bE:
	k2 = 0
	k3 = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[35])))
	uQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[122])))
	uR = m.Env.PyDict_SetItem(m, uP, uQ, ap)
	a = m.M
	if !(k2 <= uR) {
		c7 = 119
		c8 = ap
		c9 = k2
		goto s
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < k4 {
		goto bF
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = k5
	if k5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bF:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = f
		c = b
		e = 143
		goto a
	}
	k6 = 0
	dM = 143
	k7 = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[129])))
	uT = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[75])))
	uU = m.Env.PyDict_SetItem(m, E, uS, uT)
	a = m.M
	if uU < k6 {
		c7 = dM
		c8 = E
		c9 = k6
		goto s
	}
	k8 = 0
	k9 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[112])))
	uW = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[85])))
	uX = m.Env.PyDict_SetItem(m, E, uV, uW)
	a = m.M
	if uX < k8 {
		c7 = dM
		c8 = E
		c9 = k8
		goto s
	}
	la = 0
	lb = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[116])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[121])))
	u0 = m.Env.PyDict_SetItem(m, E, uY, uZ)
	a = m.M
	if u0 < la {
		c7 = dM
		c8 = E
		c9 = la
		goto s
	}
	eF = 0
	cB = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[130])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[80])))
	u3 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[35])))
	u4 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[131])))
	aO = Fn10055(m, cB+917280, u1, eF, u2, u3, u4)
	a = m.M
	if aO == eF {
		c7 = dM
		c8 = E
		c9 = eF
		goto s
	}
	u5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = E
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cC + 1
	if cC == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	eG = 0
	lc = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[35])))
	u7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[130])))
	u8 = m.Env.PyDict_SetItem(m, u6, u7, aO)
	a = m.M
	if !(eG <= u8) {
		ae = 143
		af = aO
		ag = eG
		goto g
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ld {
		goto bG
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = le
	if le != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bG:
	lf = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[132])))
	va = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[80])))
	g = Fn10054(m, u9, va)
	a = m.M
	if g == 0 {
		d = f
		c = b
		e = 161
		goto a
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		ae = 162
		af = g
		ag = eG
		goto g
	}
	lg = 0
	eH = 162
	lh = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[133])))
	vc = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[134])))
	vd = m.Env.PyDict_SetItem(m, X, vb, vc)
	a = m.M
	if vd < lg {
		c4 = eH
		c5 = X
		c6 = lg
		goto t
	}
	li = 0
	lj = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[116])))
	vf = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[135])))
	vg = m.Env.PyDict_SetItem(m, X, ve, vf)
	a = m.M
	if vg < li {
		c4 = eH
		c5 = X
		c6 = li
		goto t
	}
	eI = 0
	cD = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[136])))
	vi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[80])))
	vj = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[35])))
	vk = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[137])))
	aC = Fn10055(m, cD+917296, vh, eI, vi, vj, vk)
	a = m.M
	if aC == eI {
		c4 = eH
		c5 = X
		c6 = eI
		goto t
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = X
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE + 1
	if cE == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cE
	if cE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	vm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vn = m.G16
	vo = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[93])))
	if vm != vn {
		goto c0
	}
	vp = m.Env.PyDict_SetItem(m, g, lk, aC)
	a = m.M
	ll = vp
c1:
	lm = 0
	if lm <= ll {
		goto c2
	}
	cc = 162
	cd = aC
	ce = g
	cf = lm
	goto p
c0:
	vq = m.Env.PyObject_SetItem(m, g, lk, aC)
	a = m.M
	ll = vq
	goto c1
c2:
	ln = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ln {
		goto bH
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lo
	if lo != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bH:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		ae = 166
		af = g
		ag = 0
		goto g
	}
	lp = 0
	eJ = 166
	lq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[138])))
	vs = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[115])))
	vt = m.Env.PyDict_SetItem(m, Y, vr, vs)
	a = m.M
	if vt < lp {
		aG = eJ
		aH = Y
		aI = g
		aJ = lp
		goto k
	}
	lr = 0
	ls = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[116])))
	vv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[139])))
	vw = m.Env.PyDict_SetItem(m, Y, vu, vv)
	a = m.M
	if vw < lr {
		aG = eJ
		aH = Y
		aI = g
		aJ = lr
		goto k
	}
	eK = 0
	cF = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[140])))
	vy = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[80])))
	vz = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[35])))
	vA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[141])))
	aD = Fn10055(m, cF+917312, vx, eK, vy, vz, vA)
	a = m.M
	if aD == eK {
		nx = eJ
		ny = Y
		nz = g
		nA = eK
		goto at
	}
	vB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+76)) = Y
	cG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG + 1
	if cG == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cG
	if cG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
Q:
	vC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vD = m.G16
	vE = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[142])))
	if vC != vD {
		goto c3
	}
	vF = m.Env.PyDict_SetItem(m, g, lt, aD)
	a = m.M
	lu = vF
c4:
	lv = 0
	if lv <= lu {
		goto c5
	}
	c4 = 166
	c5 = aD
	c6 = lv
	goto t
c3:
	vG = m.Env.PyObject_SetItem(m, g, lt, aD)
	a = m.M
	lu = vG
	goto c4
c5:
	lw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lw {
		goto bI
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lx
	if lx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bI:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		ae = 176
		af = g
		ag = 0
		goto g
	}
	ly = 0
	lz = 176
	lA = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[116])))
	vI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[135])))
	vJ = m.Env.PyDict_SetItem(m, aE, vH, vI)
	a = m.M
	if vJ < ly {
		c4 = lz
		c5 = aE
		c6 = ly
		goto t
	}
	lB = 0
	cH = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[143])))
	vL = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[80])))
	vM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
	vN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[144])))
	aF = Fn10055(m, cH+917328, vK, lB, vL, vM, vN)
	a = m.M
	if aF == 0 {
		lC = 0
		nk = lz
		nl = g
		nm = aE
		nn = lC
		no = lB
		np = lC
		goto av
	}
	vO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = aE
	cI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cI {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cI + 1
	if cI == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
R:
	vP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vQ = m.G16
	vR = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[145])))
	if vP != vQ {
		goto c6
	}
	vS = m.Env.PyDict_SetItem(m, g, lD, aF)
	a = m.M
	lE = vS
c7:
	lF = 0
	if lF <= lE {
		goto c8
	}
	cc = 176
	cd = aF
	ce = g
	cf = lF
	goto p
c6:
	vT = m.Env.PyObject_SetItem(m, g, lD, aF)
	a = m.M
	lE = vT
	goto c7
c8:
	lG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lG {
		goto bJ
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lH
	if lH != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bJ:
	lI = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[132])))
	vV = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[38])))
	bl = Fn10056(m, vU, vV, g)
	a = m.M
	if bl == 0 {
		ae = 161
		af = g
		ag = 0
		goto g
	}
	vW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lJ = 0
	lK = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[35])))
	vY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[132])))
	vZ = m.Env.PyDict_SetItem(m, vX, vY, bl)
	a = m.M
	if !(lJ <= vZ) {
		cc = 161
		cd = bl
		ce = g
		cf = lJ
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lL {
		goto bK
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lM
	if lM != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bK:
	lN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lN {
		goto bL
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lO
	if lO != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bL:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		d = f
		c = b
		e = 195
		goto a
	}
	lP = 0
	eL = 195
	lQ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[146])))
	v1 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[147])))
	v2 = m.Env.PyDict_SetItem(m, Z, v0, v1)
	a = m.M
	if v2 < lP {
		u = eL
		v = Z
		w = lP
		goto e
	}
	lR = 0
	lS = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[116])))
	v4 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[148])))
	v5 = m.Env.PyDict_SetItem(m, Z, v3, v4)
	a = m.M
	if v5 < lR {
		u = eL
		v = Z
		w = lR
		goto e
	}
	eM = 0
	cJ = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[149])))
	v7 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[80])))
	v8 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[35])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[150])))
	aP = Fn10055(m, cJ+917344, v6, eM, v7, v8, v9)
	a = m.M
	if aP == eM {
		u = eL
		v = Z
		w = eM
		goto e
	}
	wa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = Z
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK + 1
	if cK == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cK
	if cK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	lT = 0
	lU = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[35])))
	wc = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[149])))
	wd = m.Env.PyDict_SetItem(m, wb, wc, aP)
	a = m.M
	if lT <= wd {
		goto c9
	}
	z = 195
	A = aP
	B = lT
	goto f
e:
	nd = 0
	bo = b
	bp = u
	bq = v
	br = nd
	bs = w
	bt = nd
	goto x
c9:
	lV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lV {
		goto bM
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lW
	if lW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bM:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = f
		c = b
		e = 209
		goto a
	}
	lX = 0
	eN = 209
	lY = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[146])))
	wf = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[147])))
	wg = m.Env.PyDict_SetItem(m, aa, we, wf)
	a = m.M
	if wg < lX {
		n = eN
		o = aa
		p = lX
		goto c
	}
	lZ = 0
	l1 = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[116])))
	wi = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[151])))
	wj = m.Env.PyDict_SetItem(m, aa, wh, wi)
	a = m.M
	if wj < lZ {
		n = eN
		o = aa
		p = lZ
		goto c
	}
	eO = 0
	cL = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[152])))
	wl = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[80])))
	wm = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[35])))
	wn = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[153])))
	aQ = Fn10055(m, cL+917360, wk, eO, wl, wm, wn)
	a = m.M
	if aQ == eO {
		c1 = eN
		c2 = aa
		c3 = eO
		goto u
	}
	wo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aa
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM + 1
	if cM == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cM
	if cM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
T:
	l2 = 0
	l3 = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[35])))
	wq = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[152])))
	wr = m.Env.PyDict_SetItem(m, wp, wq, aQ)
	a = m.M
	if l2 <= wr {
		goto da
	}
	ae = 209
	af = aQ
	ag = l2
	goto g
u:
	eY = 0
	db = c1
	dc = c2
	dd = eY
	de = eY
	df = c3
	dg = eY
	goto w
da:
	l4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l4 {
		goto bN
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l5
	if l5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bN:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		d = f
		c = b
		e = 234
		goto a
	}
	l6 = 0
	dN = 234
	l7 = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[154])))
	wt = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[134])))
	wu = m.Env.PyDict_SetItem(m, F, ws, wt)
	a = m.M
	if wu < l6 {
		u = dN
		v = F
		w = l6
		goto e
	}
	l8 = 0
	l9 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[133])))
	ww = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[134])))
	wx = m.Env.PyDict_SetItem(m, F, wv, ww)
	a = m.M
	if wx < l8 {
		u = dN
		v = F
		w = l8
		goto e
	}
	ma = 0
	mb = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[116])))
	wz = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[134])))
	wA = m.Env.PyDict_SetItem(m, F, wy, wz)
	a = m.M
	if wA < ma {
		u = dN
		v = F
		w = ma
		goto e
	}
	eP = 0
	cN = m.G1
	wB = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[155])))
	wC = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[80])))
	wD = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[35])))
	wE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[156])))
	aR = Fn10055(m, cN+917376, wB, eP, wC, wD, wE)
	a = m.M
	if aR == eP {
		u = dN
		v = F
		w = eP
		goto e
	}
	wF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = F
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cO + 1
	if cO == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cO
	if cO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	mc = 0
	md = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[35])))
	wH = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[155])))
	wI = m.Env.PyDict_SetItem(m, wG, wH, aR)
	a = m.M
	if !(mc <= wI) {
		z = 234
		A = aR
		B = mc
		goto f
	}
	me = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < me {
		goto bO
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mf
	if mf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bO:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		d = f
		c = b
		e = 242
		goto a
	}
	mg = 0
	eQ = 242
	mh = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[118])))
	wK = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[75])))
	wL = m.Env.PyDict_SetItem(m, ab, wJ, wK)
	a = m.M
	if wL < mg {
		n = eQ
		o = ab
		p = mg
		goto c
	}
	mi = 0
	mj = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[116])))
	wN = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[157])))
	wO = m.Env.PyDict_SetItem(m, ab, wM, wN)
	a = m.M
	if wO < mi {
		n = eQ
		o = ab
		p = mi
		goto c
	}
	eR = 0
	cP = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[158])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[80])))
	wR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[35])))
	wS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[159])))
	aS = Fn10055(m, cP+917392, wP, eR, wQ, wR, wS)
	a = m.M
	if aS == eR {
		c1 = eQ
		c2 = ab
		c3 = eR
		goto u
	}
	wT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = ab
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cQ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ + 1
	if cQ == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cQ
	if cQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	mk = 0
	ml = m.G1
	wU = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[35])))
	wV = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[158])))
	wW = m.Env.PyDict_SetItem(m, wU, wV, aS)
	a = m.M
	if !(mk <= wW) {
		ae = 242
		af = aS
		ag = mk
		goto g
	}
	mm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mm {
		goto bP
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mn
	if mn != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bP:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		d = f
		c = b
		e = 281
		goto a
	}
	mo = 0
	eS = 281
	mp = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[160])))
	wY = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[161])))
	wZ = m.Env.PyDict_SetItem(m, ac, wX, wY)
	a = m.M
	if wZ < mo {
		u = eS
		v = ac
		w = mo
		goto e
	}
	mq = 0
	mr = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[116])))
	w1 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[162])))
	w2 = m.Env.PyDict_SetItem(m, ac, w0, w1)
	a = m.M
	if w2 < mq {
		u = eS
		v = ac
		w = mq
		goto e
	}
	eT = 0
	cR = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[163])))
	w4 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[80])))
	w5 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[35])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[164])))
	aT = Fn10055(m, cR+917408, w3, eT, w4, w5, w6)
	a = m.M
	if aT == eT {
		u = eS
		v = ac
		w = eT
		goto e
	}
	w7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = ac
	cS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cS {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS + 1
	if cS == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	ms = 0
	mt = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[35])))
	w9 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[163])))
	xa = m.Env.PyDict_SetItem(m, w8, w9, aT)
	a = m.M
	if !(ms <= xa) {
		z = 281
		A = aT
		B = ms
		goto f
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mu {
		goto bQ
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mv
	if mv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bQ:
	mw = 0
	K = m.Env.PySet_New(m, mw)
	a = m.M
	if K == 0 {
		d = f
		c = b
		e = 285
		goto a
	}
	dO = 285
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[165])))
	xd = m.Env.PySet_Add(m, K, xc)
	a = m.M
	if xd < 0 {
		n = dO
		o = K
		p = mw
		goto c
	}
	mx = 0
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[166])))
	xg = m.Env.PySet_Add(m, K, xf)
	a = m.M
	if xg < mx {
		n = dO
		o = K
		p = mx
		goto c
	}
	my = 0
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[167])))
	xj = m.Env.PySet_Add(m, K, xi)
	a = m.M
	if xj < my {
		n = dO
		o = K
		p = my
		goto c
	}
	mz = 0
	mA = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[35])))
	xl = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[168])))
	xm = m.Env.PyDict_SetItem(m, xk, xl, K)
	a = m.M
	if xm < mz {
		c1 = dO
		c2 = K
		c3 = mz
		goto u
	}
	mB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < mB {
		goto bR
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = mC
	if mC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bR:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		d = f
		c = b
		e = 288
		goto a
	}
	mD = 0
	cT = 288
	mE = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[118])))
	xo = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[75])))
	xp = m.Env.PyDict_SetItem(m, s, xn, xo)
	a = m.M
	if xp < mD {
		n = cT
		o = s
		p = mD
		goto c
	}
	mF = 0
	mG = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[169])))
	xr = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[170])))
	xs = m.Env.PyDict_SetItem(m, s, xq, xr)
	a = m.M
	if xs < mF {
		n = cT
		o = s
		p = mF
		goto c
	}
	mH = 0
	mI = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[171])))
	xu = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[172])))
	xv = m.Env.PyDict_SetItem(m, s, xt, xu)
	a = m.M
	if xv < mH {
		n = cT
		o = s
		p = mH
		goto c
	}
	mJ = 0
	mK = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[116])))
	xx = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[157])))
	xy = m.Env.PyDict_SetItem(m, s, xw, xx)
	a = m.M
	if xy < mJ {
		n = cT
		o = s
		p = mJ
		goto c
	}
	eU = 0
	cU = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[173])))
	xA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[80])))
	xB = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[35])))
	xC = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[174])))
	aU = Fn10055(m, cU+917424, xz, eU, xA, xB, xC)
	a = m.M
	if aU == eU {
		c1 = cT
		c2 = s
		c3 = eU
		goto u
	}
	xD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = s
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV + 1
	if cV == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	mL = 0
	mM = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[35])))
	xF = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[173])))
	xG = m.Env.PyDict_SetItem(m, xE, xF, aU)
	a = m.M
	if !(mL <= xG) {
		ae = 288
		af = aU
		ag = mL
		goto g
	}
	mN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mN {
		goto bS
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mO
	if mO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bS:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		d = f
		c = b
		e = 322
		goto a
	}
	mP = 0
	cW = 322
	mQ = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[118])))
	xI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[75])))
	xJ = m.Env.PyDict_SetItem(m, t, xH, xI)
	a = m.M
	if xJ < mP {
		u = cW
		v = t
		w = mP
		goto e
	}
	mR = 0
	mS = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[169])))
	xL = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[170])))
	xM = m.Env.PyDict_SetItem(m, t, xK, xL)
	a = m.M
	if xM < mR {
		u = cW
		v = t
		w = mR
		goto e
	}
	mT = 0
	mU = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[171])))
	xO = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[172])))
	xP = m.Env.PyDict_SetItem(m, t, xN, xO)
	a = m.M
	if xP < mT {
		u = cW
		v = t
		w = mT
		goto e
	}
	mV = 0
	mW = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[116])))
	xR = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[157])))
	xS = m.Env.PyDict_SetItem(m, t, xQ, xR)
	a = m.M
	if xS < mV {
		u = cW
		v = t
		w = mV
		goto e
	}
	eV = 0
	cX = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[175])))
	xU = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[80])))
	xV = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[35])))
	xW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[176])))
	aV = Fn10055(m, cX+917440, xT, eV, xU, xV, xW)
	a = m.M
	if aV == eV {
		u = cW
		v = t
		w = eV
		goto e
	}
	xX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = t
	cY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY + 1
	if cY == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	mX = 0
	mY = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[35])))
	xZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[175])))
	x0 = m.Env.PyDict_SetItem(m, xY, xZ, aV)
	a = m.M
	if !(mX <= x0) {
		z = 322
		A = aV
		B = mX
		goto f
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mZ {
		goto bT
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = m0
	if m0 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bT:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = f
		c = b
		e = 355
		goto a
	}
	m1 = 0
	eW = 355
	m2 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[177])))
	x2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[178])))
	x3 = m.Env.PyDict_SetItem(m, ad, x1, x2)
	a = m.M
	if x3 < m1 {
		n = eW
		o = ad
		p = m1
		goto c
	}
	m3 = 0
	m4 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[116])))
	x5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[179])))
	x6 = m.Env.PyDict_SetItem(m, ad, x4, x5)
	a = m.M
	if x6 < m3 {
		n = eW
		o = ad
		p = m3
		goto c
	}
	eX = 0
	cZ = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[180])))
	x8 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[80])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[35])))
	ya = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[181])))
	aW = Fn10055(m, cZ+917456, x7, eX, x8, x9, ya)
	a = m.M
	if aW == eX {
		c1 = eW
		c2 = ad
		c3 = eX
		goto u
	}
	yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = ad
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0 + 1
	if c0 == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Z:
	m5 = 0
	m6 = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[35])))
	yd = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[180])))
	ye = m.Env.PyDict_SetItem(m, yc, yd, aW)
	a = m.M
	if !(m5 <= ye) {
		ae = 355
		af = aW
		ag = m5
		goto g
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < m7 {
		goto bU
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = m8
	if m8 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bU:
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		goto b
	}
	m9 = 0
	na = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[35])))
	yg = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[182])))
	yh = m.Env.PyDict_SetItem(m, yf, yg, cb)
	a = m.M
	if !(m9 <= yh) {
		ae = 1
		af = cb
		ag = m9
		goto g
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nb {
		aK = b
		goto m
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nc
	if nc != 0 {
		aK = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aK = b
	goto m
bZ:
	yp = m.Env.PyErr_Occurred(m)
	a = m.M
	if yp != 0 {
		aK = c
		goto m
	}
	yq = m.G1
	yr = m.G3
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	m.Env.PyErr_SetString(m, ys, yq+17405)
	a = m.M
	aK = c
	goto m
b1:
	od = 0
	goto b2
}
func Fn10484(m *base.Module, l0 int32) int32 {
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
	d6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[183])))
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
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[183]))) = l0
	cr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[184]))) = cr
	c0 = 0
	if cr != 0 {
		goto bx
	}
	l = c0
	k = c
	n = 1
b:
	zN = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[183])))
	if nQ == 0 {
		goto by
	}
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[184])))
	if l^1|base.B2i32(zP == 0) != 0 {
		cZ = nQ
		goto bz
	}
	d3 = m.G1
	Fn10502(m, d3+56839, n, d3+3312)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[183])))
	if nR == 0 {
		ai = k
		goto i
	}
	cZ = nR
bz:
	zQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[183]))) = 0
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
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[183])))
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
	m.Env.PyErr_SetString(m, nZ, nX+123065)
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
	eb = m.Env.PyImport_AddModuleRef(m, ea+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[185]))) = eb
	if eb == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ec = m.G1
	ed = m.Env.PyImport_AddModuleRef(m, ec+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[186]))) = ed
	if ed == 0 {
		l = c0
		k = c
		n = 1
		goto b
	}
	ee = 0
	c1 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[183])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[185])))
	n2 = m.Env.PyObject_SetAttrString(m, n0, c1+95811, n1)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c3 + 56844
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c3 + 54375
	eg = c + 48
	n4 = m.Env.PyOS_snprintf(m, eg, int32(200), c3+72655, c+ef)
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
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[187]))) = ej
	if ej == 0 {
		l = ei
		k = c
		n = 1
		goto b
	}
	ek = 0
	el = m.G1
	em = m.Env.PyBytes_FromStringAndSize(m, el+125320, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[188]))) = em
	if em == 0 {
		l = ek
		k = c
		n = 1
		goto b
	}
	en = 0
	eo = m.G1
	ep = m.Env.PyUnicode_FromStringAndSize(m, eo+125320, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[189]))) = ep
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
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7+719248+c6))))
	be = er
	cs = n8 | 65280
	aA = c6 + 1
bF:
	if cs&1 == 0 {
		goto bG
	}
	n9 = m.G1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(n9+719248+aA))))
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
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe+718576+cw))))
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
	eu = ob + 719248 + aA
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
	od = int32(*(*uint8)(unsafe.Add(a, uint32(oc+719248+aA+2))))
	c8 = aA + 3
	ct = od
	c9 = b4<<7&16256 + c7
	goto N
bJ:
	zK = m.G1
	zL = m.G6
	zM = *(*int32)(unsafe.Add(a, uint32(zL)))
	m.Env.PyErr_SetString(m, zM, zK+71636)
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
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[190]))) = eC
	if eC == 0 {
		goto k
	}
	oj = m.G1
	eD = m.Env.PyBytes_FromStringAndSize(m, aB+166, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[191]))) = eD
	if eD == 0 {
		goto k
	}
	ok = m.G1
	eE = m.Env.PyBytes_FromStringAndSize(m, aB+173, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[192]))) = eE
	if eE == 0 {
		goto k
	}
	ol = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, aB+180, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[193]))) = eF
	if eF == 0 {
		goto k
	}
	om = m.G1
	eG = m.Env.PyBytes_FromStringAndSize(m, aB+191, int32(114))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[194]))) = eG
	if eG == 0 {
		goto k
	}
	on = m.G1
	eH = m.Env.PyBytes_FromStringAndSize(m, aB+305, int32(63))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[195]))) = eH
	if eH == 0 {
		goto k
	}
	oo = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, aB+368, int32(104))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[196]))) = eI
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
	oq = *(*int32)(unsafe.Add(a, uint32(op+1054500+de)))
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
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[197]))) = eN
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
	*(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[198]))) = eO
	if eO == 0 {
		l = b5
		k = c
		n = df
		goto b
	}
	ou = m.G1
	eP = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[199]))) = eP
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
	eS = Fn10485(m, 0, eR+925120, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[200]))) = eS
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[200])))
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
	*(*int32)(unsafe.Add(a, uint32(oh+1054500+cw+152))) = cy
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
	pP = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[202])))
	aF = Fn10489(m, pQ, c+48, 1)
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
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[203])))
	if oC == 0 {
		goto bW
	}
	dg = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[183])))
	oE = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[204])))
	oF = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[205])))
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
	oI = m.Env.PyDict_GetItemString(m, dh, oH+56844)
	a = m.M
	if oI != 0 {
		goto bX
	}
	eW = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[183])))
	oK = m.Env.PyDict_SetItemString(m, dh, eW+56844, oJ)
	a = m.M
	if oK < 0 {
		goto f
	}
bX:
	K = m.G1
	cz = m.G16
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[208]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[209]))) = cz
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[210]))) = K + 1055308
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211]))) = K + 1055188
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[212]))) = K + 1055120
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[213]))) = K + 1055088
	oL = Fn10486(m)
	a = m.M
	if oL < 0 {
		goto f
	}
	oM = Fn10487(m)
	a = m.M
	if oM < 0 {
		goto f
	}
	oN = Fn10488(m)
	a = m.M
	if oN < 0 {
		goto f
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[214])))
	di = 0
	bf = Fn10489(m, oP, di, di)
	a = m.M
	if bf == di {
		goto f
	}
	dj = 0
	eX = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[184])))
	oR = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[214])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oT
	b7 = 1
	oU = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[216])))
	aC = Fn10489(m, oU, c+48, b7)
	a = m.M
	if aC == 0 {
		l = b7
		k = c
		n = 2
		goto b
	}
	e1 = 2
	oV = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[215])))
	bg = Fn10490(m, aC, e2)
	a = m.M
	if bg == 0 {
		a4 = e1
		a5 = dj
		a6 = aC
		goto l
	}
	e3 = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[184])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o4
	zX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zX
	o5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[202])))
	bh = Fn10489(m, o6, c+48, 9)
	a = m.M
	if bh == 0 {
		l = b7
		k = c
		n = 3
		goto b
	}
	aj = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pc
	zY = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = zY
	pd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = pd
	dk = 0
bY:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+48+dk)))
	bi = Fn10490(m, bh, e8)
	a = m.M
	if bi == 0 {
		goto ab
	}
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[184])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[227])))
	U = Fn10489(m, pj, c+48, 2)
	a = m.M
	if U == 0 {
		l = b7
		k = c
		n = 5
		goto b
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[226])))
	cA = 5
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[225])))
	bj = Fn10490(m, U, fg)
	a = m.M
	if bj == 0 {
		S = cA
		T = U
		goto e
	}
	fh = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[184])))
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
	bk = Fn10490(m, U, ff)
	a = m.M
	if bk == 0 {
		S = cA
		T = U
		goto e
	}
	fk = 0
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[184])))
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
	zZ = *(*int64)(unsafe.Add(a, uint32(fp)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = zZ
	pq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[229])))
	V = Fn10489(m, pq, c+48, 2)
	a = m.M
	if V == 0 {
		l = b7
		k = c
		n = 7
		goto b
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[230])))
	cB = 7
	fs = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[228])))
	bl = Fn10490(m, V, fs)
	a = m.M
	if bl == 0 {
		S = cB
		T = V
		goto e
	}
	ft = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[184])))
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
	bm = Fn10490(m, V, fr)
	a = m.M
	if bm == 0 {
		S = cB
		T = V
		goto e
	}
	fw = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[184])))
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
	px = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = px
	fC = 1
	py = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[232])))
	aD = Fn10489(m, py, c+48, fC)
	a = m.M
	if aD == 0 {
		l = fC
		k = c
		n = 8
		goto b
	}
	fD = 8
	pz = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[231])))
	bn = Fn10490(m, aD, fE)
	a = m.M
	if bn == 0 {
		S = fD
		T = aD
		goto e
	}
	fF = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[184])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pD
	L = 1
	pE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[234])))
	aE = Fn10489(m, pE, c+48, L)
	a = m.M
	if aE == 0 {
		l = L
		k = c
		n = 9
		goto b
	}
	fL = 9
	pF = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[233])))
	bo = Fn10490(m, aE, fM)
	a = m.M
	if bo == 0 {
		S = fL
		T = aE
		goto e
	}
	fN = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[184])))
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
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[217])))
	W = Fn10491(m, pK)
	a = m.M
	if W == 0 {
		l = L
		k = c
		n = 11
		goto b
	}
	pL = m.G18
	if W == pL {
		goto ar
	}
	pM = m.G17
	if W == pM {
		goto ar
	}
	pN = m.G5
	if W != pN {
		goto bZ
	}
ar:
	pO = m.G18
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
	rc = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[184])))
	rd = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[235])))
	re = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[236])))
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[219])))
	bv = Fn10491(m, q6)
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
	fZ = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[201])))
	bp = Fn10490(m, aF, fZ)
	a = m.M
	if bp == 0 {
		S = fY
		T = aF
		goto e
	}
	f0 = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[184])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[238])))
	aG = Fn10489(m, pW, c+48, 1)
	a = m.M
	if aG == 0 {
		l = 1
		k = c
		n = 14
		goto b
	}
	f6 = 14
	pX = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[237])))
	bq = Fn10490(m, aG, f7)
	a = m.M
	if bq == 0 {
		S = f6
		T = aG
		goto e
	}
	f8 = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[184])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[240])))
	aH = Fn10489(m, p2, c+48, 1)
	a = m.M
	if aH == 0 {
		l = 1
		k = c
		n = 15
		goto b
	}
	ge = 15
	p3 = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[239])))
	br = Fn10490(m, aH, gf)
	a = m.M
	if br == 0 {
		S = ge
		T = aH
		goto e
	}
	gg = 0
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[184])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[241])))
	ak = Fn10491(m, p8)
	a = m.M
	if ak == 0 {
		l = 1
		k = c
		n = 17
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G16
	qa = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[242])))
	if gl == p9 {
		goto b2
	}
	qb = m.G35
	if gl != qb {
		goto b3
	}
b2:
	qc = Fn10492(m, ak, gm)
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
	qe = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[184])))
	qf = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[243])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[226])))
	bs = Fn10491(m, qi)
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
	z = Fn10493(m, E)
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
	C = Fn10494(m, do, z)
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[244])))
	qj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[245])))
	y = Fn10495(m, C, z, gB, gB, gz, qj)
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
	ql = m.Env.PyDict_SetItemString(m, y, qk+96764, E)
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
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[201])))
	ae = Fn10491(m, qn)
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
	qo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[246])))
	qp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[247])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[248])))
	qs = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[249])))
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
	qu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[250])))
	qv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[245])))
	qw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[184])))
	qx = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[251])))
	aJ = Fn10496(m, b8+925008, gI, qu, qv, qw, qx)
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
	aK = Fn10497(m, ae, c+52, -2147483647, gJ)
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
	qA = m.G16
	qB = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[252])))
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
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[201])))
	bu = Fn10491(m, qF)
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
	qG = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[246])))
	qH = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[247])))
	qI = m.Env.PyDict_SetItem(m, X, qG, qH)
	a = m.M
	if qI < gT {
		cM = gT
		goto x
	}
	gV = 0
	gW = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[253])))
	qK = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[254])))
	qL = m.Env.PyDict_SetItem(m, X, qJ, qK)
	a = m.M
	if qL < gV {
		cM = gV
		goto x
	}
	gX = 0
	gY = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[248])))
	qN = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[249])))
	qO = m.Env.PyDict_SetItem(m, X, qM, qN)
	a = m.M
	if qO < gX {
		cM = gX
		goto x
	}
	ds = 0
	ca = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[250])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[245])))
	qR = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[184])))
	qS = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[255])))
	aL = Fn10496(m, ca+925024, ds, qP, qQ, qR, qS)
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
	aM = Fn10497(m, bu, c+52, -2147483647, gZ)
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
	qV = m.G16
	qW = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[252])))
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
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[244])))
	aN = Fn10498(m, C, q0, z, y, g9)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[184])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[244])))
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
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[256])))
	bw = Fn10499(m, bv, q8)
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
	q9 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[184])))
	ra = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[244])))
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
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[215])))
	bx = Fn10491(m, rh)
	a = m.M
	if bx == 0 {
		l = L
		k = c
		n = 34
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bx
	ri = m.G27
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
	G = Fn10493(m, F)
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
	I = Fn10494(m, hw, G)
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
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[257])))
	rj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[245])))
	B = Fn10495(m, I, G, hz, hz, hx, rj)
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
	rl = m.Env.PyDict_SetItemString(m, B, rk+96764, F)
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
	rn = m.G16
	ro = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[258])))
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
	rs = m.G16
	rt = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[259])))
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
	rx = m.G16
	ry = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[260])))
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
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[257])))
	aO = Fn10498(m, I, rC, G, B, hJ)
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
	rE = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[184])))
	rF = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[257])))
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
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[233])))
	Y = Fn10491(m, rI)
	a = m.M
	if Y == 0 {
		l = L
		k = c
		n = 43
		goto b
	}
	rJ = m.G18
	if Y == rJ {
		goto aV
	}
	rK = m.G17
	if Y == rK {
		goto aV
	}
	rL = m.G5
	if Y != rL {
		goto cp
	}
aV:
	rM = m.G18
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
	rN = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[227])))
	aP = Fn10489(m, rO, c+48, 1)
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
	tA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[187])))
	iX = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[242])))
	tB = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[245])))
	b = Fn10495(m, dw, tA, iX, iX, dw, tB)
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
	tw = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[184])))
	tx = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[262])))
	ty = m.G16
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
	h0 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[261])))
	by = Fn10490(m, aP, h0)
	a = m.M
	if by == 0 {
		nc = 44
		nd = aP
		goto Y
	}
	h1 = 0
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[184])))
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
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[261])))
	bz = Fn10491(m, rU)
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
	o = Fn10493(m, D)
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
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[263])))
	rX = m.G17
	rY = m.Env.PyDict_SetItem(m, p, rW, rX)
	a = m.M
	if rY < 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	r = Fn10500(m, o, p)
	a = m.M
	if r == 0 {
		Z = t
		aa = D
		ab = o
		ac = p
		goto g
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[262])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[245])))
	q = Fn10495(m, r, o, ic, ic, p, rZ)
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
	r1 = m.Env.PyDict_SetItemString(m, q, r0+96764, D)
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
	r2 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[264])))
	r3 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[265])))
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
	r5 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[266])))
	r6 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[267])))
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
	r8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[268])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[267])))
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
	sb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[269])))
	sc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[270])))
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
	se = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[271])))
	sf = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[272])))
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
	sh = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[273])))
	si = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[267])))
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
	sk = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[274])))
	sl = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[257])))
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
	sn = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[275])))
	so = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[267])))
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
	sq = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[276])))
	sr = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[267])))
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
	st = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[277])))
	su = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[267])))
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
	sw = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[278])))
	sx = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[267])))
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
	sz = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[279])))
	sA = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[280])))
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
	sC = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[281])))
	sD = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[267])))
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
	sF = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[282])))
	sG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[283])))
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
	sI = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[284])))
	sJ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[267])))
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
	sL = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[285])))
	sM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[267])))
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
	sO = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[286])))
	sP = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[287])))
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
	sR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[288])))
	sS = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[289])))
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
	sU = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[290])))
	sV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[291])))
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
	sX = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[292])))
	sY = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[293])))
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
	s0 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[294])))
	s1 = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[295])))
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
	s3 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[296])))
	s4 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[297])))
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
	s6 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[298])))
	s7 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[299])))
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
	s9 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[300])))
	ta = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[267])))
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
	tc = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[301])))
	td = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[267])))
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
	tf = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[302])))
	tg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[303])))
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
	ti = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[304])))
	tj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[305])))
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
	tm = m.G16
	tn = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[306])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[262])))
	aQ = Fn10498(m, r, tr, o, q, p)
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
	tt = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[184])))
	tu = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[262])))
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
	tC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[264])))
	tD = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[265])))
	tE = m.Env.PyDict_SetItem(m, s, tC, tD)
	a = m.M
	if tE < iY {
		aZ = iY
		goto n
	}
	i0 = 0
	i1 = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[266])))
	tG = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[267])))
	tH = m.Env.PyDict_SetItem(m, s, tF, tG)
	a = m.M
	if tH < i0 {
		aZ = i0
		goto n
	}
	i2 = 0
	i3 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[307])))
	tJ = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[267])))
	tK = m.Env.PyDict_SetItem(m, s, tI, tJ)
	a = m.M
	if tK < i2 {
		aZ = i2
		goto n
	}
	i4 = 0
	i5 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[268])))
	tM = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[267])))
	tN = m.Env.PyDict_SetItem(m, s, tL, tM)
	a = m.M
	if tN < i4 {
		aZ = i4
		goto n
	}
	i6 = 0
	i7 = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[269])))
	tP = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[270])))
	tQ = m.Env.PyDict_SetItem(m, s, tO, tP)
	a = m.M
	if tQ < i6 {
		aZ = i6
		goto n
	}
	i8 = 0
	i9 = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[271])))
	tS = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[272])))
	tT = m.Env.PyDict_SetItem(m, s, tR, tS)
	a = m.M
	if tT < i8 {
		aZ = i8
		goto n
	}
	ja = 0
	jb = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[273])))
	tV = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[267])))
	tW = m.Env.PyDict_SetItem(m, s, tU, tV)
	a = m.M
	if tW < ja {
		aZ = ja
		goto n
	}
	jc = 0
	jd = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[274])))
	tY = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[257])))
	tZ = m.Env.PyDict_SetItem(m, s, tX, tY)
	a = m.M
	if tZ < jc {
		A = jc
		goto d
	}
	je = 0
	jf = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[275])))
	t1 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[267])))
	t2 = m.Env.PyDict_SetItem(m, s, t0, t1)
	a = m.M
	if t2 < je {
		A = je
		goto d
	}
	jg = 0
	jh = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[276])))
	t4 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[267])))
	t5 = m.Env.PyDict_SetItem(m, s, t3, t4)
	a = m.M
	if t5 < jg {
		A = jg
		goto d
	}
	ji = 0
	jj = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[277])))
	t7 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[267])))
	t8 = m.Env.PyDict_SetItem(m, s, t6, t7)
	a = m.M
	if t8 < ji {
		A = ji
		goto d
	}
	jk = 0
	jl = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[278])))
	ua = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[267])))
	ub = m.Env.PyDict_SetItem(m, s, t9, ua)
	a = m.M
	if ub < jk {
		A = jk
		goto d
	}
	jm = 0
	jn = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[279])))
	ud = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[280])))
	ue = m.Env.PyDict_SetItem(m, s, uc, ud)
	a = m.M
	if ue < jm {
		A = jm
		goto d
	}
	jo = 0
	jp = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[281])))
	ug = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[267])))
	uh = m.Env.PyDict_SetItem(m, s, uf, ug)
	a = m.M
	if uh < jo {
		A = jo
		goto d
	}
	jq = 0
	jr = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[282])))
	uj = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[283])))
	uk = m.Env.PyDict_SetItem(m, s, ui, uj)
	a = m.M
	if uk < jq {
		A = jq
		goto d
	}
	js = 0
	jt = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[284])))
	um = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[267])))
	un = m.Env.PyDict_SetItem(m, s, ul, um)
	a = m.M
	if un < js {
		A = js
		goto d
	}
	ju = 0
	jv = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[285])))
	up = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[267])))
	uq = m.Env.PyDict_SetItem(m, s, uo, up)
	a = m.M
	if uq < ju {
		A = ju
		goto d
	}
	jw = 0
	jx = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[286])))
	us = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[287])))
	ut = m.Env.PyDict_SetItem(m, s, ur, us)
	a = m.M
	if ut < jw {
		A = jw
		goto d
	}
	jy = 0
	jz = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[288])))
	uv = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[289])))
	uw = m.Env.PyDict_SetItem(m, s, uu, uv)
	a = m.M
	if uw < jy {
		A = jy
		goto d
	}
	jA = 0
	jB = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[290])))
	uy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[291])))
	uz = m.Env.PyDict_SetItem(m, s, ux, uy)
	a = m.M
	if uz < jA {
		A = jA
		goto d
	}
	jC = 0
	jD = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[292])))
	uB = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[308])))
	uC = m.Env.PyDict_SetItem(m, s, uA, uB)
	a = m.M
	if uC < jC {
		A = jC
		goto d
	}
	jE = 0
	jF = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[294])))
	uE = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[309])))
	uF = m.Env.PyDict_SetItem(m, s, uD, uE)
	a = m.M
	if uF < jE {
		A = jE
		goto d
	}
	jG = 0
	jH = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[296])))
	uH = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[310])))
	uI = m.Env.PyDict_SetItem(m, s, uG, uH)
	a = m.M
	if uI < jG {
		A = jG
		goto d
	}
	jI = 0
	jJ = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[298])))
	uK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[311])))
	uL = m.Env.PyDict_SetItem(m, s, uJ, uK)
	a = m.M
	if uL < jI {
		A = jI
		goto d
	}
	jK = 0
	jL = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[300])))
	uN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[267])))
	uO = m.Env.PyDict_SetItem(m, s, uM, uN)
	a = m.M
	if uO < jK {
		A = jK
		goto d
	}
	jM = 0
	jN = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[301])))
	uQ = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[267])))
	uR = m.Env.PyDict_SetItem(m, s, uP, uQ)
	a = m.M
	if uR < jM {
		A = jM
		goto d
	}
	jO = 0
	jP = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[302])))
	uT = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[303])))
	uU = m.Env.PyDict_SetItem(m, s, uS, uT)
	a = m.M
	if uU < jO {
		A = jO
		goto d
	}
	jQ = 0
	jR = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[312])))
	uW = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[267])))
	uX = m.Env.PyDict_SetItem(m, s, uV, uW)
	a = m.M
	if uX < jQ {
		A = jQ
		goto d
	}
	jS = 0
	jT = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[304])))
	uZ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[305])))
	u0 = m.Env.PyDict_SetItem(m, s, uY, uZ)
	a = m.M
	if u0 < jS {
		A = jS
		goto d
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u2 = m.G16
	u3 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[306])))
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
	u7 = m.G16
	u8 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[264])))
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
	ve = m.G16
	vf = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[266])))
	if vd != ve {
		goto cE
	}
	vg = m.G17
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
	vi = m.G17
	vj = m.Env.PyObject_SetItem(m, b, j2, vi)
	a = m.M
	j3 = vj
	goto cF
cG:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vl = m.G16
	vm = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[307])))
	if vk != vl {
		goto cH
	}
	vn = m.G17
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
	vp = m.G17
	vq = m.Env.PyObject_SetItem(m, b, j5, vp)
	a = m.M
	j6 = vq
	goto cI
cJ:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vs = m.G16
	vt = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[268])))
	if vr != vs {
		goto cK
	}
	vu = m.G17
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
	vw = m.G17
	vx = m.Env.PyObject_SetItem(m, b, j8, vw)
	a = m.M
	j9 = vx
	goto cL
cM:
	vy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	vz = m.G16
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[197])))
	kd = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[269])))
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
	vD = m.G16
	vE = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[271])))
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
	vK = m.G16
	vL = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[273])))
	if vJ != vK {
		goto cT
	}
	vM = m.G17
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
	vO = m.G17
	vP = m.Env.PyObject_SetItem(m, b, kj, vO)
	a = m.M
	kk = vP
	goto cU
cV:
	dy = 88
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[257])))
	al = Fn10491(m, vR)
	a = m.M
	if al == 0 {
		a4 = dy
		a5 = cG
		a6 = b
		goto l
	}
	vS = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[259])))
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
	vX = m.G16
	vY = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[274])))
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
	v2 = m.G16
	v3 = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[275])))
	if v1 != v2 {
		goto c0
	}
	v4 = m.G18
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
	v6 = m.G18
	v7 = m.Env.PyObject_SetItem(m, b, ku, v6)
	a = m.M
	kv = v7
	goto c1
c2:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v9 = m.G16
	wa = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[276])))
	if v8 != v9 {
		goto c3
	}
	wb = m.G17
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
	wd = m.G17
	we = m.Env.PyObject_SetItem(m, b, kx, wd)
	a = m.M
	ky = we
	goto c4
c5:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wg = m.G16
	wh = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[277])))
	if wf != wg {
		goto c6
	}
	wi = m.G17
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
	wk = m.G17
	wl = m.Env.PyObject_SetItem(m, b, kA, wk)
	a = m.M
	kB = wl
	goto c7
c8:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wn = m.G16
	wo = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[278])))
	if wm != wn {
		goto c9
	}
	wp = m.G17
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
	wr = m.G17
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
	wu = m.G16
	wv = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[279])))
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
	wz = m.G16
	wA = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[281])))
	if wy != wz {
		goto de
	}
	wB = m.G17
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
	wD = m.G17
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
	wG = m.G16
	wH = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[282])))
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
	wL = m.G16
	wM = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[284])))
	if wK != wL {
		goto dj
	}
	wN = m.G17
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
	wP = m.G17
	wQ = m.Env.PyObject_SetItem(m, b, kT, wP)
	a = m.M
	kU = wQ
	goto dk
dl:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	wS = m.G16
	wT = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[285])))
	if wR != wS {
		goto dm
	}
	wU = m.G17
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
	wW = m.G17
	wX = m.Env.PyObject_SetItem(m, b, kW, wW)
	a = m.M
	kX = wX
	goto dn
do:
	kY = 98
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[231])))
	aT = Fn10491(m, wZ)
	a = m.M
	if aT == 0 {
		a4 = kY
		a5 = dB
		a6 = b
		goto l
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w1 = m.G16
	w2 = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[286])))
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
	w6 = m.G16
	w7 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[288])))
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
	xd = m.G16
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[187])))
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[290])))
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
	xh = m.G16
	xi = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[292])))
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
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[214])))
	an = Fn10491(m, xm)
	a = m.M
	if an == dD {
		aw = dE
		ax = b
		ay = dD
		goto j
	}
	xn = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[313])))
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
	xs = m.G16
	xt = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[294])))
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
	xx = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[214])))
	ap = Fn10491(m, xx)
	a = m.M
	if ap == 0 {
		nn = dF
		no = 0
		np = lr
		nq = b
		goto U
	}
	xy = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(xy)+uint32(_consts[314])))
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
	xD = m.G16
	xE = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[296])))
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
	xI = m.G16
	xJ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[298])))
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
	xN = m.G16
	xO = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[300])))
	if xM != xN {
		goto dL
	}
	xP = m.G17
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
	xR = m.G17
	xS = m.Env.PyObject_SetItem(m, b, lI, xR)
	a = m.M
	lJ = xS
	goto dM
dN:
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G16
	xV = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[301])))
	if xT != xU {
		goto dO
	}
	xW = m.G18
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
	xY = m.G18
	xZ = m.Env.PyObject_SetItem(m, b, lL, xY)
	a = m.M
	lM = xZ
	goto dP
dQ:
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x1 = m.G16
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[315])))
	lQ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[302])))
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
	x5 = m.G16
	x6 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[312])))
	if x4 != x5 {
		goto dU
	}
	x7 = m.G17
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
	x9 = m.G17
	ya = m.Env.PyObject_SetItem(m, b, lT, x9)
	a = m.M
	lU = ya
	goto dV
dW:
	yb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yc = m.G16
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[316])))
	lY = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[304])))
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
	yf = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[317])))
	yg = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[318])))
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
	yi = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[248])))
	yj = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[247])))
	yk = m.Env.PyDict_SetItem(m, O, yi, yj)
	a = m.M
	if yk < dH {
		cI = bA
		cJ = dH
		cK = O
		goto z
	}
	cd = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[319])))
	ym = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[245])))
	yn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[184])))
	yo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[320])))
	ar = Fn10496(m, cd+925040, 2, yl, ym, yn, yo)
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
	aW = Fn10501(m, ar)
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
	yr = m.G16
	ys = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[321])))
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
	yv = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[322])))
	yw = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[323])))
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
	yy = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[248])))
	yz = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[249])))
	yA = m.Env.PyDict_SetItem(m, P, yy, yz)
	a = m.M
	if yA < dI {
		cI = bB
		cJ = dI
		cK = P
		goto z
	}
	cf = m.G1
	yB = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[324])))
	yC = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[245])))
	yD = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[184])))
	yE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[325])))
	as = Fn10496(m, cf+925056, 2, yB, yC, yD, yE)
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
	aX = Fn10501(m, as)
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
	yH = m.G16
	yI = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[326])))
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
	yL = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[187])))
	yM = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[242])))
	mm = 0
	yN = m.G8
	aY = Fn10498(m, yN, yM, yL, b, mm)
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
	yP = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[184])))
	yQ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[242])))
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
	yS = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[327])))
	yT = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[328])))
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
	yV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[248])))
	yW = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[329])))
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
	yY = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[330])))
	yZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[245])))
	y0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[184])))
	y1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[331])))
	at = Fn10496(m, ch+925072, dK, yY, yZ, y0, y1)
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
	y3 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[184])))
	y4 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[330])))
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
	y6 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[332])))
	y7 = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[333])))
	y8 = m.Env.PyDict_SetItem(m, R, y6, y7)
	a = m.M
	if y8 < mB {
		cn = mB
		goto t
	}
	mD = 0
	mE = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[334])))
	za = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[333])))
	zb = m.Env.PyDict_SetItem(m, R, y9, za)
	a = m.M
	if zb < mD {
		cn = mD
		goto t
	}
	mF = 0
	mG = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[335])))
	zd = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[218])))
	ze = m.Env.PyDict_SetItem(m, R, zc, zd)
	a = m.M
	if ze < mF {
		cn = mF
		goto t
	}
	mH = 0
	mI = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[248])))
	zg = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[333])))
	zh = m.Env.PyDict_SetItem(m, R, zf, zg)
	a = m.M
	if zh < mH {
		cn = mH
		goto t
	}
	dL = 0
	cj = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[336])))
	zj = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[245])))
	zk = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[184])))
	zl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[337])))
	au = Fn10496(m, cj+925088, dL, zi, zj, zk, zl)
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
	zn = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[184])))
	zo = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[336])))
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
	zq = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[327])))
	zr = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[329])))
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
	zt = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[338])))
	zu = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[318])))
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
	zw = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[248])))
	zx = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[249])))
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
	zz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[339])))
	zA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[245])))
	zB = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[184])))
	zC = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[340])))
	av = Fn10496(m, cl+925104, dM, zz, zA, zB, zC)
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
	zE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[184])))
	zF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[339])))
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
	zH = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[184])))
	zI = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[341])))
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
	m.Env.PyErr_SetString(m, zU, zS+56839)
	a = m.M
	ai = k
	goto i
bA:
	nU = 0
	goto bB
}
