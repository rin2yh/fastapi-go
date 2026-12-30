//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p24"
	"unsafe"
)

func Fn2721(m *base.Module) int32 {
	a := m.M
	var C, on, b, eW, oo, d, cm, eX, op, e, ai, oq, dw, aj, or, eY int32
	var bf, eZ, cn, e0, os, bg, bh, aM, e1, ot, e2, ou, e3, ov, ow, ak int32
	var e4, e5, e6, ox, oy, oz, oA, oB, oC, oD, aN, e7, e8, e9, fa, oE int32
	var oF, o, fb, fc, fd, fe, ff, fg, oG, oH, fh, fi, co, fj, oI, fk int32
	var cp, fl, fm, bi, oJ, oK, oL, oM, fn, fo, oN, oO, oP, bj, fp, bk int32
	var fq, bl, bm, fr, I, fs, ft, dx, oQ, dy, aO, aP, fu, fv, fw, oR int32
	var fx, fy, oS, oT, oU, oV, oW, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var bn, B, f, cq, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, oX, oY, fR int32
	var fS, fT, dz, oZ, o0, o1, fU, fV, cr, dA, cs, ct, al, g, h, R int32
	var am, an, o2, o3, fW, o4, dB, fX, dC, fY, fZ, dD, cu, dE, f0, o5 int32
	var o6, o7, o8, f1, f2, f3, o9, f4, pa, f5, pb, pc, ao, pd, f6, pe int32
	var f7, pf, f8, pg, ph, f9, pi, ga, gb, gc, dF, dG, pj, pk, bo, gd int32
	var ge, gf, gg, pl, pm, gh, bp, gi, gj, pn, gk, gl, po, pp, pq, pr int32
	var ps, gm, gn, gp, cv, pt, pu, dH, gq, pv, pw, gr, px, gs, gt, l int32
	var gu, py, pz, gv, gw, gx, dI, pA, pB, pC, gy, gz, gA, cw, dJ, pD int32
	var pE, bq, gB, br, bs, D, bt, j, F, bu, ap, pF, pG, gC, pH, dK int32
	var gD, dL, gE, gF, dM, cx, dN, gG, pI, pJ, pK, pL, gH, gI, gJ, gK int32
	var pM, bv, pN, pO, bw, gL, gM, gN, gO, pP, gP, gQ, gR, gS, gT, gU int32
	var gV, c, X, gW, gX, pQ, gY, pR, pS, pT, pU, bx, dO, gZ, g0, pV int32
	var g1, pW, pX, pY, pZ, p0, g2, p1, g3, p2, by, g4, p3, g5, p4, p5 int32
	var g6, p6, g7, p7, p8, Y, p9, g8, g9, qa, ha, qb, hb, qc, qd, cy int32
	var qe, hc, hd, he, hf, hg, bz, qf, dP, aq, qg, hh, bA, hi, cz, hj int32
	var qh, bB, bC, aQ, dQ, qi, cA, dR, qj, qk, ql, hk, hl, qm, qn, aR int32
	var hm, qo, hn, ho, hp, cB, hq, hr, hs, cC, ht, hu, hv, cD, hw, hx int32
	var i, hy, hz, qp, dS, qq, bD, hA, dT, cE, hB, hC, qr, hD, qs, hE int32
	var ar, as, aC, at, qt, hF, qu, qv, qw, qx, qy, dU, qz, hG, dV, hH int32
	var qA, hI, dW, hJ, qB, qC, dX, hK, qD, qE, qF, hL, dY, hM, hN, qG int32
	var dZ, qH, bE, hO, hP, qI, qJ, qK, hQ, S, qL, hR, qM, hS, qN, qO int32
	var Z, d0, d1, qP, hT, qQ, hU, qR, qS, aS, hV, hW, hX, qT, qU, cF int32
	var d2, hY, hZ, h0, h1, h2, h3, bF, h4, qV, cG, h5, h6, h7, h8, d3 int32
	var h9, ia, ib, ic, cH, id, ie, qW, J, ig, qX, ih, qY, ii, qZ, q0 int32
	var y, ij, q1, cI, q2, q3, q4, ik, H, q5, cJ, q6, q7, q8, il, T int32
	var d4, q9, ra, im, rb, rc, in, io, ip, iq, ir, is, it, iu, d5, rd int32
	var K, cK, iv, iw, re, ix, iy, iz, aT, d6, bG, bH, d7, iA, rf, iB int32
	var iC, iD, rg, iE, iF, iG, iH, iI, iJ, rh, ri, cL, iK, iL, iM, iN int32
	var iO, iP, d8, rj, rk, rl, iQ, iR, iS, iT, iU, iV, d9, iW, iX, iY int32
	var iZ, i0, cM, i1, i2, i3, cN, rm, i4, cO, cP, i5, i6, i7, i8, cQ int32
	var i9, ja, jb, G, U, V, bI, aD, jc, ea, jd, je, jf, jg, jh, ji int32
	var jj, jk, aa, rn, ro, jl, jm, jn, eb, jo, bJ, jp, ec, jq, aU, aV int32
	var ed, jr, js, jt, cR, ju, jv, jw, jx, jy, jz, aW, cS, cT, rp, rq int32
	var cU, jA, jB, jC, jD, jE, jF, aX, rr, rs, rt, ru, bK, au, av, aw int32
	var ax, jG, cV, jH, jI, jJ, jK, bL, jL, jM, ay, rv, jN, rw, jO, rx int32
	var ry, ab, ee, ef, rz, jP, rA, jQ, rB, rC, aY, jR, jS, rD, rE, cW int32
	var cX, jT, jU, jV, jW, bM, aZ, jX, jY, bN, jZ, j0, j1, j2, j3, j4 int32
	var cY, j5, j6, j7, rF, j8, rG, rH, rI, rJ, bO, eg, j9, ka, rK, kb int32
	var rL, rM, rN, rO, rP, kc, rQ, kd, rR, bP, ke, rS, kf, rT, kg, kh int32
	var rU, rV, ki, kj, kk, rW, bQ, rX, kl, km, bR, bS, az, bT, aA, a0 int32
	var aE, kn, ko, kp, kq, cZ, kr, ks, kt, c0, ku, kv, kw, c1, kx, ky int32
	var kz, ac, rY, eh, rZ, kA, kB, ei, kC, bU, kD, ej, kE, ek, el, em int32
	var r0, kF, r1, r2, r3, r4, bV, en, kG, kH, r5, kI, r6, r7, r8, r9 int32
	var sa, kJ, sb, kK, sc, bW, kL, sd, kM, kN, kO, kP, se, sf, kQ, kR int32
	var kS, sg, bX, kT, sh, si, sj, sk, aF, sl, sm, sn, kU, kV, so, sp int32
	var sq, bY, bZ, kW, kX, c2, kY, kZ, k0, k1, k2, k3, a1, c3, c4, sr int32
	var ss, c5, k4, k5, k6, k7, k8, k9, aG, st, E, a2, la, su, sv, lb int32
	var lc, eo, ld, sw, le, ep, lf, lg, b0, lh, sx, sy, sz, sA, eq, li int32
	var er, lj, sB, sC, sD, es, lk, et, ll, lm, ln, sE, sF, c6, L, lo int32
	var lp, eu, sG, ev, a3, lq, lr, ls, lt, sH, ew, sI, sJ, lu, sK, sL int32
	var lv, lw, n, lx, ly, lz, a4, lA, lB, sM, b1, sN, sO, ex, sP, sQ int32
	var sR, sS, ey, sT, lC, sU, ez, lD, sV, sW, sX, sY, lE, ad, sZ, s0 int32
	var s1, s2, s3, eA, lF, lG, s4, lH, lI, lJ, b2, s5, lK, s6, lL, aH int32
	var aI, eB, s7, s8, s9, ta, c7, c8, tb, lM, ae, tc, td, te, tf, tg int32
	var eC, lN, lO, th, lP, lQ, lR, lS, lT, lU, eD, eE, eF, lV, lW, N int32
	var O, P, lX, lY, lZ, l0, l1, l2, a5, l3, l4, c9, l5, l6, da, l7 int32
	var l8, aB, eG, l9, a6, ma, a7, mb, z, af, ti, mc, tj, md, tk, tl int32
	var A, tm, tn, to, tp, me, tq, mf, eH, mg, mh, eI, mi, tr, mj, eJ int32
	var mk, ts, b3, ml, eK, eL, mm, tt, mn, eM, a8, tu, tv, tw, db, eN int32
	var mo, eO, mp, tx, mq, eP, mr, ty, ms, b4, eQ, tz, dc, mt, mu, mv int32
	var tA, tB, dd, mw, mx, my, mz, mA, mB, eR, mC, Q, mD, tC, mE, tD int32
	var mF, tE, tF, ag, mG, tG, mH, tH, mI, tI, tJ, mJ, mK, mL, mM, tK int32
	var tL, b5, mN, mO, mP, mQ, tM, tN, b6, mR, mS, mT, mU, tO, tP, b7 int32
	var mV, mW, mX, mY, tQ, tR, b8, mZ, m0, m1, m2, tS, tT, m3, b9, m4 int32
	var m5, m6, m7, m8, m9, de, na, nb, nc, nd, ne, df, nf, ng, nh, dg int32
	var tU, ni, dh, di, nj, nk, nl, nm, nn, no, eS, tV, tW, tX, W, aJ int32
	var ca, aK, np, nq, nr, ah, dj, tY, ns, nt, eT, nu, cb, nv, eU, nw int32
	var a9, ba, eV, nx, ny, nz, dk, nA, nB, nC, nD, nE, nF, bb, dl, dm int32
	var tZ, t0, dn, nG, nH, nI, nJ, nK, nL, bc, bd, nM, do, t1, dp, dq int32
	var nN, nO, nP, nQ, t2, dr, t3, nR, nS, t4, t5, cc, cd, ce, be, nT int32
	var nU, nV, aL, k, p, q, r, s, t, u, v, w, x, ds, nW, nX int32
	var dt, nY, nZ, du, n0, n1, dv, n2, n3, n4, n5, t6, n6, cf, cg, ch int32
	var ci, cj, ck, cl, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int32
	var oj, ok, ol, om int32
	_, _, _, _, _, _, _, _, _, _, _, _ = oB, oM, oP, oU, rq, ss, sz, sD, sX, tB, tX, t0
	C = 0
	on = m.G0
	b = on - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	eW = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[0])))
	d = Fn2626(m, oo, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	if d != 0 {
		goto cL
	}
	nT = C
	nU = eW + 2013
	nV = 189
cM:
	aL = 0
	k = nT
	p = nU
	q = nV
	r = aL
	s = aL
	t = aL
	u = aL
	v = aL
	w = aL
	x = aL
a:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ds == 0 {
		goto C
	}
	nW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nW {
		goto C
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = nX
	if nX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
C:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dt == 0 {
		goto D
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nY {
		goto D
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nZ
	if nZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
D:
	du = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if du == 0 {
		goto E
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < n0 {
		goto E
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = n1
	if n1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
E:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dv == 0 {
		goto F
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < n2 {
		goto F
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = n3
	if n3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n4 {
		goto G
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = n5
	if n5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	t6 = m.G1
	Fn2629(m, t6+34930, q, p)
	a = m.M
	n6 = 0
	cf = r
	cg = s
	ch = t
	ci = u
	cj = v
	ck = w
	cl = x
cN:
	if d == 0 {
		goto H
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n7 {
		goto H
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n8
	if n8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if cf == 0 {
		goto I
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n9 {
		goto I
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oa
	if oa != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
I:
	if cj == 0 {
		goto J
	}
	ob = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ob {
		goto J
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = oc
	if oc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
J:
	if cl == 0 {
		goto K
	}
	od = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < od {
		goto K
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = oe
	if oe != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
K:
	if cg == 0 {
		goto L
	}
	of = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < of {
		goto L
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = og
	if og != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
L:
	if ch == 0 {
		goto M
	}
	oh = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < oh {
		goto M
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = oi
	if oi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	if ci == 0 {
		goto N
	}
	oj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < oj {
		goto N
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ok
	if ok != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	if ck == 0 {
		goto O
	}
	ol = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ol {
		goto O
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = om
	if om != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
O:
	m.G0 = b + 224
	return n6
cL:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cm
	eX = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1])))
	e = Fn2626(m, op, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	if e == 0 {
		nT = cm
		nU = eX + 2013
		nV = 190
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	ai = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	dw = oq
cO:
	aj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if aj == 0 {
		goto cP
	}
	or = m.G5
	if aj != or {
		goto cQ
	}
cP:
	eY = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if eY != 0 {
		dw = eY
		goto cO
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bf
	bg = bf
	bh = bf
	aM = bf
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e1 + 1
cS:
	ot = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[2])))
	ou = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if e3 == 0 {
		goto cT
	}
	ov = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, d, e2)
	a = m.M
	ak = ov
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ak
	if ak == 0 {
		a5 = e
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+56))
	if e5 == 0 {
		goto cV
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if e6 != 0 {
		goto cW
	}
cV:
	ox = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ox
	oy = m.G1
	oz = m.G13
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+52105, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	a5 = e
P:
	l3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < l3 {
		goto n
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = l4
	if l4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c9 == 0 {
		goto Q
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < l5 {
		goto Q
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = l6
	if l6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
Q:
	da = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if da == 0 {
		goto R
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < l7 {
		goto R
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = l8
	if l8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
R:
	aB = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	if aB != 0 {
		goto cX
	}
	l9 = 0
	z = l9
	af = l9
S:
	ti = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[3])))
	tj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	md = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if md == 0 {
		goto cY
	}
	tk = m.T0[md].(func(*base.Module, int32, int32) int32)(m, e, mc)
	a = m.M
	A = tk
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = A
	if A != 0 {
		goto c0
	}
	bd = 193
a6:
	nM = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	do = *(*int32)(unsafe.Add(a, uint32(nM)))
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(nM))) = t1
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if do == 0 {
		goto T
	}
	nN = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nN {
		goto T
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nO
	if nO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
T:
	if dq == 0 {
		goto U
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nP {
		goto U
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nQ
	if nQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	t2 = m.G1
	dr = 0
	if dp != 0 {
		goto c1
	}
	cc = dr
	cd = t2 + 2013
	ce = bd
o:
	be = 0
	k = cc
	p = cd
	q = ce
	r = e
	s = be
	t = be
	u = be
	v = be
	w = be
	x = be
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ + 1
c2:
	cn = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cn
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e0 + 1
c3:
	os = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	bg = aj
	bh = cn
	aM = os
	goto cR
cT:
	ow = m.Env.PyObject_GetAttr(m, d, e2)
	a = m.M
	ak = ow
	goto cU
cW:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[4])))
	aN = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, ak, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aN
	if aN == 0 {
		a5 = e
		goto P
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e7 {
		goto a7
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e8
	if e8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a7:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN
	fa = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	o = m.Env.PyObject_VectorcallMethod(m, oF, b+144, int32(-2147483645), e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fd {
		goto a9
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fe
	if fe != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a9:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if o == ff {
		goto V
	}
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	oG = m.G21
	if fg == oG {
		goto c4
	}
	oH = m.G20
	if fg != oH {
		goto c5
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fh != 2 {
		bi = fh
		goto ba
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	co = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fj {
		fk = fi
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fj + 1
	oI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fk = oI
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fl {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fl + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	bl = cp
	bm = co
bb:
	fr = *(*int32)(unsafe.Add(a, uint32(o)))
	if fr <= 1073741823 {
		goto c8
	}
	bn = b + 220
	B = bl
	f = bm
p:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(bn))) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cq
	if bh == cq {
		goto W
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fI {
		goto W
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fJ
	if fJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fK
	if bg == fK {
		goto X
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto X
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
X:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fN
	if aM == fN {
		goto Y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fO {
		goto Y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fP
	if fP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oX = m.G20
	if fQ == oX {
		goto c9
	}
	oY = m.G21
	if fQ != oY {
		goto da
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fS {
		dA = fR
		cs = fR
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fS + 1
	fT = 0
	dA = fT
	cs = fT
bc:
	ct = 0
	al = ct
	g = ct
	h = ct
	R = dA
	am = ct
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cs != 0 {
		goto db
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o3 = m.G20
	fW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if o2 != o3 {
		goto dc
	}
	if fW <= R {
		goto q
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(o4+R<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fX < 1073741824 {
		fZ = fX
		dD = dB
		goto bd
	}
	cu = dB
be:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	E = cu
	a2 = R + 1
dd:
	la = *(*int32)(unsafe.Add(a, uint32(E)+4))
	su = m.G21
	if la == su {
		goto de
	}
	sv = m.G20
	if la != sv {
		goto df
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lb != 2 {
		b0 = lb
		goto bf
	}
	lc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(lc)))
	ld = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ld {
		le = lc
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = ld + 1
	sw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	le = sw
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(le)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < lf {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = lf + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
bg:
	lm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	sE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	n = sE
Z:
	if g == 0 {
		goto aa
	}
	lx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lx {
		goto aa
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ly
	if ly != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lz
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h == lz {
		goto ab
	}
	lA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lA {
		goto ab
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lB
	if lB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	sM = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[6])))
	sN = m.G5
	if b1 != sN {
		goto di
	}
	sO = m.G5
	if n == sO {
		goto dj
	}
ac:
	sY = m.G1
	lE = 203
	ad = m.Env.PyObject_RichCompare(m, n, b1, int32(2))
	a = m.M
	if ad != 0 {
		goto dk
	}
	lT = sY + 2013
	lU = lE
dl:
	eD = 0
	eE = lT
	eF = lU
bi:
	lV = 0
	k = eD
	p = eE
	q = eF
	r = e
	s = n
	t = a4
	u = lV
	v = f
	w = lV
	x = B
	goto a
r:
	l1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < l1 {
		goto bj
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	if l2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto n
bk:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	bn = fF
	B = fG
	f = fH
	goto p
c8:
	fC = fr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	fD = b + 220
	if fC != 0 {
		bn = fD
		B = bl
		f = bm
		goto p
	}
	fE = o
	fF = fD
	fG = bl
	fH = bm
	goto bk
dm:
	oV = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	oW = Fn2723(m, oV)
	a = m.M
	if oW < 0 {
		a5 = aP
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(I)))
	if fz <= 1073741823 {
		goto dn
	}
	bn = b + 200
	B = aP
	f = aO
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto n
c5:
	I = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = I
	if I == 0 {
		goto r
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fs {
		goto bl
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ft
	if ft != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
	oQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(oQ)+112))
	aO = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aO
	if aO == dx {
		fu = dx
		goto do
	}
	aP = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aP
	if aP != 0 {
		goto dm
	}
	fu = 1
do:
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto bm
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fw
	if fw != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	oR = Fn2722(m)
	a = m.M
	if oR != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	fx = m.G1
	if aO != 0 {
		goto dp
	}
	fy = 18628
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx + fy
	oS = m.G38
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, fx+37992, b+112)
	a = m.M
	goto V
dr:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bj
	fp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fp {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fp + 1
ds:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	fq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fq {
		bl = bk
		bm = bj
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fq + 1
	bl = bk
	bm = bj
	goto bb
ba:
	if bi < 3 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	oJ = m.G1
	oK = m.G38
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, oJ+88972, b+80)
	a = m.M
	goto r
c4:
	fm = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fm == 2 {
		goto dr
	}
	bi = fm
	goto ba
dt:
	if bi < 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	fn = m.G1
	if bi != 0 {
		goto du
	}
	fo = 18628
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	oN = m.G38
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, fn+37992, b+96)
	a = m.M
	goto r
du:
	fo = 89434
	goto dv
dp:
	fy = 89434
	goto dq
dn:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fA
	fB = b + 200
	if fA == 0 {
		fE = I
		fF = fB
		fG = aP
		fH = aO
		goto bk
	}
	bn = fB
	B = aP
	f = aO
	goto p
da:
	dz = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dz
	oZ = m.G1
	if dz != 0 {
		goto dw
	}
	fV = oZ + 2013
dx:
	cr = 0
	k = 0
	p = fV
	q = 202
	r = e
	s = cr
	t = cr
	u = cr
	v = f
	w = cr
	x = B
	goto a
dw:
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(o1)+112))
	if fU != 0 {
		dA = -1
		cs = fU
		goto bc
	}
	fV = o0 + 2013
	goto dx
bn:
	k = lX
	p = lY
	q = lZ
	r = e
	s = g
	t = h
	u = 0
	v = f
	w = l0
	x = B
	goto a
b:
	lX = N
	lY = O
	lZ = P
	l0 = 0
	goto bn
bo:
	N = 0
	O = lW
	P = 202
	goto b
q:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		goto bp
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f3
	if am == f3 {
		goto ad
	}
	if al == 0 {
		goto ad
	}
	o9 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[7])))
	pa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if f5 == 0 {
		goto dy
	}
	pb = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, d, f4)
	a = m.M
	ao = pb
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ao
	pd = m.G1
	f6 = 206
	if ao != 0 {
		goto dA
	}
	N = 0
	O = pd + 2013
	P = f6
	goto b
db:
	dE = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dE
	if dE != 0 {
		E = dE
		a2 = R
		goto dd
	}
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto q
	}
	o5 = m.G1
	o6 = m.G37
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = Fn2683(m, f0, o7)
	a = m.M
	if o8 != 0 {
		goto dB
	}
	lW = o5 + 2013
	goto bo
bd:
	*(*int32)(unsafe.Add(a, uint32(dD))) = fZ + 1
	cu = dD
	goto be
dc:
	if fW <= R {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an+R<<2+16)))
	fY = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fY {
		cu = dC
		goto be
	}
	fZ = fY
	dD = dC
	goto bd
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ad:
	po = m.G11
	if B == po {
		goto bq
	}
	pp = m.G12
	if B == pp {
		goto bq
	}
	pq = m.G5
	if B != pq {
		goto dC
	}
bq:
	pr = m.G11
	gp = base.B2i32(B == pr)
dD:
	if gp == 0 {
		goto dE
	}
	l = B
dF:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	py = m.G20
	if gu == py {
		goto dG
	}
	pz = m.G21
	if gu != pz {
		goto dH
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	gv = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		cw = gv
		dJ = gv
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gw + 1
	gx = 0
	cw = gx
	dJ = gx
br:
	pD = m.G12
	pE = m.G11
	if am != 0 {
		goto dI
	}
	bq = pD
dJ:
	gB = b + 132
	br = 0
	bs = br
	D = br
	bt = br
	j = br
	F = dJ
	bu = br
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cw != 0 {
		goto dK
	}
	pF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pG = m.G20
	gC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if pF != pG {
		goto dL
	}
	if gC <= F {
		goto s
	}
	pH = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(pH+F<<2)))
	gD = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gD < 1073741824 {
		gF = gD
		dM = dK
		goto bs
	}
	cx = dK
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	c = cx
	X = F + 1
dM:
	if D == 0 {
		goto ae
	}
	gW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gW {
		goto ae
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gX
	if gX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pQ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[8])))
	if c == gY {
		goto bu
	}
	pR = m.G5
	if c == pR {
		goto t
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pT = m.G10
	if pS != pT {
		goto dN
	}
	pU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if pU != 1 {
		goto t
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dO = bx & 32
	gZ = int32(uint32(bx)>>2) & 7
	if gZ == 1 {
		goto dO
	}
	if gZ != 2 {
		goto dP
	}
	if dO == 0 {
		goto dQ
	}
	if bx&64 != 0 {
		goto dR
	}
	g0 = 28
dS:
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(c+g0))))
	by = pV
u:
	if by != 45 {
		goto t
	}
bu:
	p5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[9])))
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if g7 == 0 {
		goto dT
	}
	p7 = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, d, g6)
	a = m.M
	Y = p7
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Y
	p9 = m.G1
	g8 = 0
	g9 = 213
	if Y != 0 {
		goto dV
	}
	k = g8
	p = p9 + 2013
	q = g9
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
dy:
	pc = m.Env.PyObject_GetAttr(m, d, f4)
	a = m.M
	ao = pc
	goto dz
dA:
	pe = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[10])))
	pf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if f8 == 0 {
		goto dW
	}
	pg = m.T0[f8].(func(*base.Module, int32, int32, int32) int32)(m, d, f7, ao)
	a = m.M
	f9 = pg
dX:
	pi = m.G1
	ga = 0
	if ga <= f9 {
		goto dY
	}
	N = ga
	O = pi + 2013
	P = f6
	goto b
dW:
	ph = m.Env.PyObject_SetAttr(m, d, f7, ao)
	a = m.M
	f9 = ph
	goto dX
dY:
	gb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gb {
		goto bv
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gc
	if gc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bv:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[12])))
	bo = Fn2635(m, pk, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	if bo == 0 {
		N = dF
		O = dG + 2013
		P = 207
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gd {
		goto bw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ge
	if ge != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gf + 1
dZ:
	gg = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gh = 0
	bp = m.Env.PyObject_VectorcallMethod(m, pm, b+144, int32(-2147483646), gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bp
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gi {
		goto bx
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gj
	if gj != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pn = m.G1
	if bp == 0 {
		N = gh
		O = pn + 2013
		P = 208
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gk {
		goto by
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gl
	if gl != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto ad
dC:
	ps = m.G1
	gm = 0
	gn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if gm <= gn {
		gp = gn
		goto dD
	}
	N = gm
	O = ps + 2013
	P = 209
	goto b
dE:
	cv = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cv
	pt = m.G1
	if cv == 0 {
		N = 0
		O = pt + 2013
		P = 209
		goto b
	}
	pu = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[8])))
	gq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < gq {
		gr = dH
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = gq + 1
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[8])))
	gr = pw
d0:
	px = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(px))) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gs {
		goto bz
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gt
	if gt != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	l = cv
	goto dF
dH:
	dI = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dI
	pA = m.G1
	if dI != 0 {
		goto d1
	}
	gz = pA + 2013
d2:
	gA = 0
	k = 0
	p = gz
	q = 211
	r = e
	s = g
	t = h
	u = gA
	v = f
	w = gA
	x = l
	goto a
d1:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(pC)+112))
	if gy != 0 {
		cw = gy
		dJ = -1
		goto br
	}
	gz = pB + 2013
	goto d2
dI:
	bq = pE
	goto dJ
g:
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	if az == aE {
		goto af
	}
	kn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kn {
		goto af
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ko
	if ko != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	if aA == 0 {
		goto ag
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kp {
		goto ag
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq
	if kq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cZ == 0 {
		goto ah
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kr {
		goto ah
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ks
	if ks != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ah:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kt
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c0 == kt {
		goto ai
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ku {
		goto ai
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kv
	if kv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ai:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kw
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if c1 == kw {
		goto aj
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kx {
		goto aj
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ky
	if ky != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aj:
	kz = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(kz)))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(kz))) = rY
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eh
	if ac == eh {
		goto d3
	}
	rZ = m.G5
	if ac != rZ {
		goto d4
	}
d3:
	if ac == 0 {
		goto ak
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kA {
		goto ak
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kB
	if kB != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kE = 0
	ek = kE
	el = kE
	em = eh
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	Fn2630(m, a0, b+216, b+212, b+208)
	a = m.M
	r0 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[8])))
	if c == kF {
		bY = ek
		bZ = el
		kW = em
		goto bA
	}
	r1 = m.G5
	if c == r1 {
		goto d6
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r3 = m.G10
	if r2 != r3 {
		goto d7
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r4 != 1 {
		goto d8
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	en = bV & 32
	kG = int32(uint32(bV)>>2) & 7
	if kG == 1 {
		goto d9
	}
	if kG != 2 {
		goto ea
	}
	if en == 0 {
		goto eb
	}
	if bV&64 != 0 {
		goto ec
	}
	kH = 28
ed:
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+kH))))
	bW = r5
v:
	if bW == 45 {
		kL = 2
		goto ee
	}
d8:
	kL = 3
ee:
	kN = base.B2i32(3 == kL)
ef:
	if kN == 0 {
		goto bB
	}
d6:
	kO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kO + 1
eg:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kP
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	kQ = m.Env.PyObject_VectorcallMethod(m, sf, b+128, int32(-2147483647), kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kR {
		bX = kQ
		goto eh
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kS
	if kS != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ei:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bX = sg
eh:
	if bX != 0 {
		goto ej
	}
	kT = 228
ek:
	sh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	si = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2631(m, a0, sh, si, sj)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2616(m, sk)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	sl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn2616(m, sl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	sm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn2616(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	sn = m.G1
	k = aF
	p = sn + 2013
	q = kT
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
el:
	az = 0
	bT = bR
	aA = bS
	goto g
s:
	gH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gH {
		goto bC
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gI
	if gI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bC:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gJ
	if bt == gJ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	gK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gK {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gK + 1
em:
	pM = m.G1
	bv = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if bv != 0 {
		goto en
	}
	gV = pM + 2013
eo:
	k = 0
	p = gV
	q = 230
	r = e
	s = g
	t = h
	u = D
	v = f
	w = j
	x = l
	goto a
dK:
	dN = m.T0[cw].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dN
	if dN != 0 {
		c = dN
		X = F
		goto dM
	}
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto s
	}
	pI = m.G1
	pJ = m.G37
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = Fn2683(m, gG, pK)
	a = m.M
	if pL != 0 {
		goto ep
	}
	k = 0
	p = pI + 2013
	q = 211
	r = e
	s = g
	t = h
	u = D
	v = f
	w = j
	x = l
	goto a
bs:
	*(*int32)(unsafe.Add(a, uint32(dM))) = gF + 1
	cx = dM
	goto bt
dL:
	if gC <= F {
		goto s
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ap+F<<2+16)))
	gE = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gE {
		cx = dL
		goto bt
	}
	gF = gE
	dM = dL
	goto bs
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bD:
	gR = m.G5
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < gS {
		gU = gR
		goto eq
	}
	gT = m.G5
	*(*int32)(unsafe.Add(a, uint32(gT))) = gS + 1
	gU = gT
eq:
	n6 = gU
	cf = e
	cg = g
	ch = h
	ci = D
	cj = f
	ck = j
	cl = l
	goto cN
en:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	bw = m.Env.PyObject_VectorcallMethod(m, pO, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bw
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gL {
		goto bE
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gM
	if gM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gN {
		goto bF
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gO
	if gO != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bF:
	pP = m.G1
	if bw == 0 {
		gV = pP + 2013
		goto eo
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gP {
		goto bG
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gQ
	if gQ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	goto bD
h:
	goto el
i:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	rF = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[8])))
	if c == j8 {
		D = c
		j = i
		F = X
		goto c
	}
	rG = m.G5
	if c == rG {
		goto al
	}
	rH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rI = m.G10
	if rH != rI {
		goto er
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if rJ != 1 {
		goto al
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eg = bO & 32
	j9 = int32(uint32(bO)>>2) & 7
	if j9 == 1 {
		goto es
	}
	if j9 != 2 {
		goto et
	}
	if eg == 0 {
		goto eu
	}
	if bO&64 != 0 {
		goto ev
	}
	ka = 28
ew:
	rK = int32(*(*uint16)(unsafe.Add(a, uint32(c+ka))))
	bP = rK
w:
	if bP == 45 {
		D = c
		j = i
		F = X
		goto c
	}
al:
	kg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kg {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = kg + 1
ex:
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kh
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	ki = m.Env.PyObject_VectorcallMethod(m, rV, b+128, int32(-2147483647), kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < kj {
		bQ = ki
		goto ey
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = kk
	if kk != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ez:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bQ = rW
ey:
	rX = m.G1
	if bQ != 0 {
		goto eA
	}
	k = 0
	p = rX + 2013
	q = 228
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
bH:
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
	goto i
bI:
	rv = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[10])))
	rw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jO == 0 {
		goto eB
	}
	rx = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, d, jN)
	a = m.M
	ab = rx
eC:
	ee = 223
	ef = 0
	if ab == ef {
		bR = ee
		bS = ef
		goto h
	}
	rz = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[16])))
	rA = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if jQ == 0 {
		goto eD
	}
	rB = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, ab, jP)
	a = m.M
	aY = rB
eE:
	if aY == 0 {
		az = ab
		bT = ee
		aA = ef
		goto g
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jR {
		goto bJ
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jS
	if jS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bJ:
	rD = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	rE = m.G28
	if rD == rE {
		goto eF
	}
	bM = ay
	aZ = 0
	jX = b + 132
	jY = -2147483646
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	bN = Fn2635(m, bM, jX, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bN
	if aZ == 0 {
		goto am
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jZ {
		goto am
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j0
	if j0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j1 {
		goto bK
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j2
	if j2 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bK:
	j3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j3 {
		goto bL
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j4
	if j4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bL:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
	if bN == cY {
		az = cY
		bT = ee
		aA = cY
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j6
	if j6 != 0 {
		goto i
	}
	j7 = bN
	goto bH
j:
	jG = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	cV = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = bK
	if cV == 0 {
		goto an
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < jH {
		goto an
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = jI
	if jI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
an:
	if aw == 0 {
		goto ao
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jJ {
		goto ao
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jK
	if jK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ao:
	bL = 0
	if ax == bL {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jL {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jM
	if jM != 0 {
		k = bL
		p = au
		q = av
		r = e
		s = g
		t = h
		u = c
		v = f
		w = j
		x = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	k = bL
	p = au
	q = av
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
x:
	qW = m.G1
	Fn2629(m, qW+34930, ar, as)
	a = m.M
	Fn2630(m, bz, b+200, b+204, b+196)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ig = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ig {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ig + 1
eH:
	qX = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[7])))
	qY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qY)+72))
	if ii == 0 {
		goto eI
	}
	qZ = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, d, ih)
	a = m.M
	y = qZ
eJ:
	if y == 0 {
		goto bM
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ij {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ij + 1
eK:
	q1 = m.G1
	cI = m.Env.PyObject_Str(m, c)
	a = m.M
	if cI == 0 {
		goto bN
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[17])))
	q3 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	q4 = m.G10
	if q3 == q4 {
		H = cI
		goto eL
	}
	ik = Fn2724(m, cI, q2)
	a = m.M
	if ik == 0 {
		goto bN
	}
	H = ik
eL:
	q5 = m.G1
	cJ = m.Env.PyObject_Str(m, J)
	a = m.M
	if cJ != 0 {
		goto eM
	}
	G = y
	U = H
	V = 0
d:
	bI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aD
	if G == aD {
		goto y
	}
	jc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jc {
		goto y
	}
	ea = jc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ea
	if ea != 0 {
		je = ea
		goto eN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jd {
		goto y
	}
	je = jd
eN:
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jf
	if jf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	if U == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	if V == 0 {
		goto aq
	}
	ji = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ji {
		goto aq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jj
	if jj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	jk = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(jk)))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(jk))) = rn
	if aa == 0 {
		goto eO
	}
	ro = m.G5
	if aa != ro {
		goto eP
	}
eO:
	jl = 0
	if aa == jl {
		goto ar
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jm {
		goto ar
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jn
	if jn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	jq = 0
	aU = jq
	aV = jq
	ed = jl
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aV
	Fn2630(m, bI, b+172, b+176, b+180)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jr {
		goto bO
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = js
	if js != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bO:
	jt = *(*int32)(unsafe.Add(a, uint32(bI)+92))
	cR = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ed
	if cR == 0 {
		goto as
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ju {
		goto as
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jv
	if jv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
as:
	if aU == 0 {
		goto at
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jw {
		goto at
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jx
	if jx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
at:
	if aV == 0 {
		goto au
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jy {
		goto au
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jz
	if jz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
au:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cT == 0 {
		goto bP
	}
	rp = *(*int32)(unsafe.Add(a, uint32(cT)+20))
	if rp == aW {
		goto bP
	}
	rq = m.Env.PyException_SetTraceback(m, cT, aW)
	a = m.M
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(bI)+88))
	*(*int32)(unsafe.Add(a, uint32(bI)+88)) = cT
	if cU == 0 {
		goto av
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
av:
	if cS == 0 {
		goto aw
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jC {
		goto aw
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jD
	if jD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aw:
	if aW == 0 {
		goto ax
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jE {
		goto ax
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jF
	if jF != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ax:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(b)+216))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ru = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bK = rt
	au = rr + 2013
	av = 218
	aw = ru
	ax = rs
	goto j
eR:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hM
	hN = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[18])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[19])))
	qH = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, qG, dZ, qH)
	a = m.M
	if bE == hM {
		goto eS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hO {
		S = bE
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hO + 1
	S = bE
bQ:
	qL = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[10])))
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if hS == 0 {
		goto eT
	}
	qN = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, d, hR)
	a = m.M
	Z = qN
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Z
	d0 = 0
	d1 = 225
	if Z == d0 {
		az = d0
		bT = d1
		aA = S
		goto g
	}
	qP = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[16])))
	qQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if hU == 0 {
		goto eV
	}
	qR = m.T0[hU].(func(*base.Module, int32, int32) int32)(m, Z, hT)
	a = m.M
	aS = qR
eW:
	if aS == 0 {
		az = d0
		bT = d1
		aA = S
		goto g
	}
	hV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hV {
		goto bR
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hW
	if hW != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bR:
	hX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hX {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hX + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	qT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	qU = m.G28
	if qT == qU {
		goto eY
	}
	h2 = -2147483645
	h3 = 0
	bF = S
	h4 = b + 128 | 4
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h3
	qV = Fn2635(m, bF, h4, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qV
	cG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cG == 0 {
		goto ay
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h5 {
		goto ay
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = h6
	if h6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h7 {
		goto bS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h8
	if h8 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bS:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	h9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < h9 {
		goto bT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = ia
	if ia != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ib {
		goto bU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ic
	if ic != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bU:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cH != 0 {
		goto e0
	}
	bR = d1
	bS = 0
	goto h
e1:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto bV
	}
	qD = m.G15
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, hK, qE)
	a = m.M
	if qF != 0 {
		goto e2
	}
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hL
	bR = 223
	bS = hL
	goto h
e3:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dT
	cE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cE == dT {
		goto az
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hB {
		goto az
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hC
	if hC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	qr = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	qs = m.G54
	hE = 216
	if hD != 0 {
		goto e4
	}
	bK = bB
	au = qr + 2013
	av = hE
	aw = bC
	ax = aQ
	goto j
bW:
	if al == 0 {
		goto eR
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hy
	hz = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[18])))
	dS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[20])))
	qq = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, qp, dS, qq)
	a = m.M
	if bD == hy {
		goto e1
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hA + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bD
	ay = bD
	goto bI
t:
	bz = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	dP = qf
e6:
	aq = *(*int32)(unsafe.Add(a, uint32(dP)))
	if aq == 0 {
		goto e7
	}
	qg = m.G5
	if aq != qg {
		goto e8
	}
e7:
	hh = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if hh != 0 {
		dP = hh
		goto e6
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bA
	bB = bA
	bC = bA
	aQ = bA
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	dQ = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qi
	cA = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[22])))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[23])))
	if dR != qj {
		goto fa
	}
	hk = 24
fb:
	hl = *(*int32)(unsafe.Add(a, uint32(cA+hk)))
	if hl == 0 {
		goto bX
	}
	qm = m.T0[hl].(func(*base.Module, int32, int32, int32, int32) int32)(m, cA, gB, -2147483646, 0)
	a = m.M
	aR = qm
fc:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	qo = m.G1
	if aR == hm {
		goto e3
	}
	if j == 0 {
		goto aA
	}
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hn {
		goto aA
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ho
	if ho != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hp
	cB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cB == hp {
		goto aB
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hq {
		goto aB
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hr
	if hr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aB:
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hs
	cC = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cC == hs {
		goto aC
	}
	ht = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ht {
		goto aC
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hu
	if hu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aC:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hv
	cD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cD == hv {
		goto aD
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hw {
		goto aD
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = hx
	if hx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i = aR
	goto bW
dN:
	g4 = 0
	p3 = m.Env.PyObject_RichCompare(m, c, gY, int32(2))
	a = m.M
	g5 = Fn2693(m, p3)
	a = m.M
	p4 = m.G1
	if g4 <= g5 {
		goto fd
	}
	k = g4
	p = p4 + 2013
	q = 212
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
dP:
	if dO == 0 {
		goto fe
	}
	if bx&64 != 0 {
		goto ff
	}
	g2 = 28
fg:
	g3 = c + g2
fh:
	p2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	by = p2
	goto u
dQ:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(pZ))))
	by = p0
	goto u
dO:
	if dO == 0 {
		goto fi
	}
	if bx&64 != 0 {
		goto fj
	}
	g1 = 28
fk:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(c+g1))))
	by = pW
	goto u
dR:
	g0 = 20
	goto dS
fi:
	pX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	by = pY
	goto u
fj:
	g1 = 20
	goto fk
fe:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g3 = p1
	goto fh
ff:
	g2 = 20
	goto fg
fd:
	if g5 == 0 {
		goto t
	}
	goto bu
dT:
	p8 = m.Env.PyObject_GetAttr(m, d, g6)
	a = m.M
	Y = p8
	goto dU
dV:
	qa = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[16])))
	qb = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if hb == 0 {
		goto fl
	}
	qc = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, Y, ha)
	a = m.M
	cy = qc
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	qe = m.G1
	if cy != 0 {
		goto fn
	}
	k = g8
	p = qe + 2013
	q = g9
	r = e
	s = g
	t = h
	u = c
	v = f
	w = j
	x = l
	goto a
fl:
	qd = m.Env.PyObject_GetAttr(m, Y, ha)
	a = m.M
	cy = qd
	goto fm
fn:
	hc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hc {
		goto bY
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hd
	if hd != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bY:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = he
	if j == he {
		goto aE
	}
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hf {
		goto aE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	if hg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	i = cy
	goto bW
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aq
	hi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hi {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = hi + 1
fo:
	cz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz
	hj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hj {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hj + 1
fp:
	qh = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	bB = aq
	bC = cz
	aQ = qh
	goto e9
bX:
	qn = m.Env.PyObject_VectorcallDict(m, cA, gB, int32(-2147483646), int32(0))
	a = m.M
	aR = qn
	goto fc
fa:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+85)))
	if qk&8 == 0 {
		goto bX
	}
	ql = *(*int32)(unsafe.Add(a, uint32(dR)+28))
	hk = ql
	goto fb
e4:
	if aR != 0 {
		goto fq
	}
	ar = 216
fr:
	if aR != 0 {
		goto fs
	}
	as = qo + 2013
ft:
	aC = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	at = *(*int32)(unsafe.Add(a, uint32(qs)))
	if aC == at {
		goto x
	}
	qt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(qt)+84))
	if hF&67108864 == 0 {
		goto fu
	}
	qu = Fn2637(m, aC, at)
	a = m.M
	dX = qu
bZ:
	if dX != 0 {
		goto x
	}
	bK = bB
	au = as
	av = ar
	aw = bC
	ax = aQ
	goto j
fq:
	ar = bu
	goto fr
fs:
	as = bs
	goto ft
fu:
	qv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+84))
	if -1 < qw {
		goto z
	}
	if -1 < hF {
		goto z
	}
	qx = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	if qx&1073741824 == 0 {
		goto z
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if qy&64 == 0 {
		goto z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+172))
	if dU == 0 {
		goto fv
	}
	qz = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if 1 <= hG {
		goto fw
	}
	bK = bB
	au = qz + 2013
	av = hE
	aw = bC
	ax = aQ
	goto j
z:
	qC = m.Env.PyErr_GivenExceptionMatches(m, aC, at)
	a = m.M
	dX = qC
	goto bZ
fv:
	dW = aC
fx:
	if dW == 0 {
		goto fy
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dW)+128))
	if hJ == at {
		goto x
	}
	dW = hJ
	goto fx
fw:
	dV = dU + 16
	hH = hG
fz:
	qA = *(*int32)(unsafe.Add(a, uint32(dV)))
	if qA == at {
		goto x
	}
	hI = hH + -1
	if hI != 0 {
		dV = dV + 4
		hH = hI
		goto fz
	}
	bK = bB
	au = as
	av = ar
	aw = bC
	ax = aQ
	goto j
fy:
	qB = m.G18
	dX = base.B2i32(at == qB)
	goto bZ
bV:
	dY = Fn2643(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dY
	if dY != 0 {
		ay = dY
		goto bI
	}
	bR = 223
	bS = 0
	goto h
e2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
b0:
	bR = 225
	bS = 0
	goto h
eS:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto fA
	}
	qI = m.G15
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, hP, qJ)
	a = m.M
	if qK == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fA:
	hQ = Fn2643(m, dZ)
	a = m.M
	if hQ == 0 {
		goto b0
	}
	S = hQ
	goto bQ
eT:
	qO = m.Env.PyObject_GetAttr(m, d, hR)
	a = m.M
	Z = qO
	goto eU
eV:
	qS = m.Env.PyObject_GetAttr(m, Z, hT)
	a = m.M
	aS = qS
	goto eW
eY:
	cF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	d2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hY {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hY + 1
fB:
	hZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hZ {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hZ + 1
fC:
	h0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h0 {
		goto b1
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h1
	if h1 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b1:
	h2 = 4
	h3 = cF
	bF = d2
	h4 = b + 128
	goto eZ
e0:
	id = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < id {
		goto i
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ie
	if ie != 0 {
		goto i
	}
	j7 = cH
	goto bH
eI:
	q0 = m.Env.PyObject_GetAttr(m, d, ih)
	a = m.M
	y = q0
	goto eJ
bN:
	jb = 0
	G = y
	U = jb
	V = jb
	goto d
fD:
	iS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iS {
		goto b2
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iT
	if iT != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
b2:
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		goto b3
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b3:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	iW = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iW {
		goto b4
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iX
	if iX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iY {
		goto b5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iZ
	if iZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b5:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cM == i0 {
		goto aF
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < i1 {
		goto aF
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = i2
	if i2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aF:
	i3 = *(*int32)(unsafe.Add(a, uint32(bz)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(i3)))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(i3))) = rm
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i4
	cO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cN == i4 {
		goto aG
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i5 {
		goto aG
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i6
	if i6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aG:
	if cP == 0 {
		goto aH
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < i7 {
		goto aH
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = i8
	if i8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aH:
	cQ = 1
	if cO == 0 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < i9 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ja
	if ja != 0 {
		bs = as
		D = c
		bt = cQ
		F = X
		bu = ar
		goto c
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bs = as
	D = c
	bt = cQ
	F = X
	bu = ar
	goto c
b6:
	iQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iQ {
		G = y
		U = H
		V = T
		goto d
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iR
	if iR != 0 {
		G = y
		U = H
		V = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	G = y
	U = H
	V = T
	goto d
b7:
	rj = m.G1
	rk = m.G23
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+39618)
	a = m.M
	goto b6
bM:
	d8 = 0
	G = d8
	U = d8
	V = d8
	goto d
eM:
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[17])))
	q7 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	q8 = m.G10
	if q7 == q8 {
		T = cJ
		goto b8
	}
	il = Fn2724(m, cJ, q6)
	a = m.M
	if il != 0 {
		T = il
		goto b8
	}
	G = y
	U = H
	V = 0
	goto d
b8:
	d4 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q9
	ra = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	im = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	rb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	rc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	in = rb + rc + 16
	io = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ip = 25
	iq = 31
	ir = 2
	is = 7
	it = io<<(uint(ip)%32)>>(uint(iq)%32) + int32(uint32(io)>>(uint(ir)%32))&is | (im<<(uint(ip)%32)>>(uint(iq)%32) + int32(uint32(im)>>(uint(ir)%32))&is)
	iu = 4
	if it < iu {
		goto fE
	}
	d5 = iu
fF:
	rd = *(*int32)(unsafe.Add(a, uint32(d4+274416+d5<<2)))
	K = m.Env.PyUnicode_New(m, in, rd)
	a = m.M
	if K == 0 {
		G = y
		U = H
		V = T
		goto d
	}
	cK = d5 >> 1
	iv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if iv&32 == 0 {
		goto fG
	}
	if iv&64 != 0 {
		goto fH
	}
	iw = 28
fI:
	ix = K + iw
fJ:
	iy = int32(base.Ui32(int32(2147483647)) >> (uint(cK) % 32))
	if iy < in {
		goto b7
	}
	iz = 0
	aT = iz
	d6 = iz
fK:
	bG = *(*int32)(unsafe.Add(a, uint32(b+144+d6)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if bH == 0 {
		iE = aT
		goto fL
	}
	if iy-bH < aT {
		goto b7
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if d7&32 == 0 {
		goto fM
	}
	if d7&64 != 0 {
		goto fN
	}
	iA = 28
fO:
	iB = bG + iA
fP:
	if int32(uint32(d7)>>2)&7 != int32(1)<<(uint(cK)%32) {
		goto fQ
	}
	iC = bH << (uint(cK) % 32)
	if iC == 0 {
		goto b9
	}
	base.MemoryCopy(m, int32(int64(ix)+int64(aT<<(uint(cK)%32))), iB, iC)
b9:
	iE = bH + aT
fL:
	iF = d6 + 4
	if iF != 16 {
		aT = iE
		d6 = iF
		goto fK
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iG {
		goto ca
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iH
	if iH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	iI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iI {
		goto cb
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iJ
	if iJ != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	cL = m.Env.PyObject_VectorcallMethod(m, ri, b+128, int32(-2147483646), int32(0))
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iK {
		goto cc
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iL
	if iL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cc:
	iM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iM {
		goto cd
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iN
	if iN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cd:
	iO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iO {
		goto ce
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iP
	if iP != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ce:
	if cL != 0 {
		goto fD
	}
	goto bM
fE:
	d5 = it
	goto fF
fG:
	re = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ix = re
	goto fJ
fH:
	iw = 20
	goto fI
fM:
	rf = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	iB = rf
	goto fP
fN:
	iA = 20
	goto fO
fQ:
	iD = 0
	rg = m.Env.PyUnicode_CopyCharacters(m, K, aT, bG, iD, bH)
	a = m.M
	if rg < iD {
		goto b6
	}
	goto b9
eP:
	eb = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < jo {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = jo + 1
fR:
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bJ != 0 {
		goto fS
	}
	ec = 0
cf:
	aU = eb
	aV = ec
	ed = aa
	goto eQ
fS:
	jp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jp {
		ec = bJ
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jp + 1
	ec = bJ
	goto cf
eB:
	ry = m.Env.PyObject_GetAttr(m, d, jN)
	a = m.M
	ab = ry
	goto eC
eD:
	rC = m.Env.PyObject_GetAttr(m, ab, jP)
	a = m.M
	aY = rC
	goto eE
eF:
	cW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jT {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = jT + 1
fT:
	jU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jU {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = jU + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cX
	jV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jV {
		goto cg
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jW
	if jW != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cg:
	bM = cX
	aZ = cW
	jX = b + 128
	jY = 3
	goto eG
er:
	ke = 0
	rS = m.Env.PyObject_RichCompare(m, c, j8, int32(3))
	a = m.M
	kf = Fn2693(m, rS)
	a = m.M
	rT = m.G1
	if ke <= kf {
		goto fV
	}
	k = ke
	p = rT + 2013
	q = 227
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
et:
	if eg == 0 {
		goto fW
	}
	if bO&64 != 0 {
		goto fX
	}
	kc = 28
fY:
	kd = c + kc
fZ:
	rR = *(*int32)(unsafe.Add(a, uint32(kd)))
	bP = rR
	goto w
eu:
	rO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(rO))))
	bP = rP
	goto w
es:
	if eg == 0 {
		goto f0
	}
	if bO&64 != 0 {
		goto f1
	}
	kb = 28
f2:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(c+kb))))
	bP = rL
	goto w
ev:
	ka = 20
	goto ew
f0:
	rM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(rM))))
	bP = rN
	goto w
f1:
	kb = 20
	goto f2
fW:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kd = rQ
	goto fZ
fX:
	kc = 20
	goto fY
fV:
	if kf == 0 {
		D = c
		j = i
		F = X
		goto c
	}
	goto al
eA:
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kl {
		goto ch
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = km
	if km != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	D = c
	j = i
	F = X
	goto c
d4:
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kC {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = kC + 1
f3:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bU != 0 {
		goto f4
	}
	ej = 0
ci:
	ek = ei
	el = ej
	em = ac
	goto d5
f4:
	kD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kD {
		ej = bU
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD + 1
	ej = bU
	goto ci
bA:
	kX = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	c2 = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kW
	if c2 == 0 {
		goto aI
	}
	kY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kY {
		goto aI
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kZ
	if kZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aI:
	if bY == 0 {
		goto aJ
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < k0 {
		goto aJ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = k1
	if k1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aJ:
	if bZ == 0 {
		goto aK
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < k2 {
		goto aK
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = k3
	if k3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aK:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c4 == 0 {
		goto cj
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if sr == a1 {
		goto cj
	}
	ss = m.Env.PyException_SetTraceback(m, c4, a1)
	a = m.M
cj:
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)+88))
	*(*int32)(unsafe.Add(a, uint32(a0)+88)) = c4
	if c5 == 0 {
		goto aL
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < k4 {
		goto aL
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = k5
	if k5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	if c3 == 0 {
		goto aM
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k6 {
		goto aM
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k7
	if k7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	if a1 == 0 {
		goto aN
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k8 {
		goto aN
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k9
	if k9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aN:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aG
	st = m.G1
	k = aG
	p = st + 2013
	q = bT
	r = e
	s = g
	t = h
	u = c
	v = f
	w = i
	x = l
	goto a
bB:
	so = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bY = sp
	bZ = sq
	kW = so
	goto bA
ej:
	kU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kU {
		goto ck
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kV
	if kV != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	goto bB
d7:
	sd = m.Env.PyObject_RichCompare(m, c, kF, int32(3))
	a = m.M
	kM = Fn2693(m, sd)
	a = m.M
	if 0 <= kM {
		kN = kM
		goto ef
	}
	kT = 227
	goto ek
ea:
	if en == 0 {
		goto f5
	}
	if bV&64 != 0 {
		goto f6
	}
	kJ = 28
f7:
	kK = c + kJ
f8:
	sc = *(*int32)(unsafe.Add(a, uint32(kK)))
	bW = sc
	goto v
eb:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(r9))))
	bW = sa
	goto v
d9:
	if en == 0 {
		goto f9
	}
	if bV&64 != 0 {
		goto ga
	}
	kI = 28
gb:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+kI))))
	bW = r6
	goto v
ec:
	kH = 20
	goto ed
f9:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(r7))))
	bW = r8
	goto v
ga:
	kI = 20
	goto gb
f5:
	sb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kK = sb
	goto f8
f6:
	kJ = 20
	goto f7
cl:
	if lQ != 0 {
		goto gc
	}
	lS = al
gd:
	al = lS
	g = n
	h = a4
	R = a2
	am = lR
	goto f
A:
	tb = m.G1
	lM = 204
	ae = m.Env.PyObject_RichCompare(m, n, c7, int32(2))
	a = m.M
	if ae != 0 {
		goto ge
	}
	lT = tb + 2013
	lU = lM
	goto dl
cm:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s7 = m.G27
	if eB == s7 {
		c7 = aH
		c8 = aI
		goto A
	}
	s8 = m.G26
	if eB != s8 {
		goto gf
	}
	if n == aH {
		al = 1
		g = n
		h = a4
		R = a2
		am = aI
		goto f
	}
	c7 = aH
	c8 = aI
	goto A
aO:
	s5 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[27])))
	s6 = m.G5
	if lK != s6 {
		aH = lK
		aI = b2
		goto cm
	}
	lL = m.G5
	if n == lL {
		al = 1
		g = n
		h = a4
		R = a2
		am = b2
		goto f
	}
	c7 = lL
	c8 = b2
	goto A
cn:
	if lI != 0 {
		goto gg
	}
	lJ = am
gh:
	b2 = lJ
	goto aO
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lr
	ez = m.G1
	if a3 != 0 {
		goto gj
	}
	lD = 18628
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + lD
	sV = m.G38
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, ez+37992, b+64)
	a = m.M
	N = ew
	O = ez + 2013
	P = c6
	goto b
df:
	sF = m.G1
	c6 = 202
	L = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if L != 0 {
		goto gl
	}
	N = 0
	O = sF + 2013
	P = c6
	goto b
gm:
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = es
	lk = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lk {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lk + 1
gn:
	et = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = et
	ll = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ll {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = ll + 1
	goto bg
bf:
	if b0 < 3 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	lh = m.G1
	sx = m.G38
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, lh+88972, b+32)
	a = m.M
	lW = lh + 2013
	goto bo
de:
	lg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if lg == 2 {
		goto gm
	}
	b0 = lg
	goto bf
gp:
	sA = m.G1
	eq = 0
	li = 202
	if !(eq <= b0) {
		N = eq
		O = sA + 2013
		P = li
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	er = m.G1
	if b0 != 0 {
		goto gq
	}
	lj = 18628
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er + lj
	sB = m.G38
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_Format(m, sC, er+37992, b+48)
	a = m.M
	N = eq
	O = er + 2013
	P = li
	goto b
gq:
	lj = 89434
	goto gr
gl:
	lo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lo {
		goto co
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lp
	if lp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
co:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eu
	sG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(sG)+112))
	a3 = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a3
	if a3 == eu {
		lr = eu
		goto gs
	}
	lq = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lq
	if lq != 0 {
		goto gt
	}
	lr = 1
gs:
	ls = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ls {
		goto cp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lt
	if lt != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cp:
	sH = m.G1
	ew = 0
	sI = Fn2722(m)
	a = m.M
	if sI == ew {
		goto gi
	}
	N = ew
	O = sH + 2013
	P = c6
	goto b
gt:
	sJ = m.G1
	lu = 0
	sK = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	sL = Fn2723(m, sK)
	a = m.M
	if !(lu <= sL) {
		lX = L
		lY = sJ + 2013
		lZ = c6
		l0 = lu
		goto bn
	}
	lv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lv {
		n = a3
		goto Z
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lw
	if lw != 0 {
		n = a3
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = a3
	goto Z
dj:
	ey = 1
	sT = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[27])))
	sU = m.G5
	if lC == sU {
		al = ey
		g = n
		h = a4
		R = a2
		am = ey
		goto f
	}
	aH = lC
	aI = ey
	goto cm
di:
	ex = *(*int32)(unsafe.Add(a, uint32(n)+4))
	sP = m.G27
	if ex == sP {
		goto ac
	}
	sQ = m.G26
	if ex != sQ {
		goto gu
	}
	if n != b1 {
		goto ac
	}
	b2 = 1
	goto aO
gu:
	sR = m.G10
	if ex != sR {
		goto ac
	}
	if n == b1 {
		b2 = 1
		goto aO
	}
	sS = m.Env.PyUnicode_Equal(m, n, b1)
	a = m.M
	lI = base.B2i32(sS != 0)
	goto cn
gj:
	lD = 89434
	goto gk
dk:
	sZ = m.G11
	if ad == sZ {
		goto cq
	}
	s0 = m.G12
	if ad == s0 {
		goto cq
	}
	s1 = m.G5
	if ad != s1 {
		goto gv
	}
cq:
	s2 = m.G11
	eA = base.B2i32(ad == s2)
gw:
	lF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lF {
		goto cr
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lG
	if lG != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cr:
	s4 = m.G1
	lH = 0
	if lH <= eA {
		lI = eA
		goto cn
	}
	eD = lH
	eE = s4 + 2013
	eF = lE
	goto bi
gv:
	s3 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	eA = s3
	goto gw
gg:
	lJ = 1
	goto gh
gf:
	s9 = m.G10
	if eB != s9 {
		c7 = aH
		c8 = aI
		goto A
	}
	if n == aH {
		al = 1
		g = n
		h = a4
		R = a2
		am = aI
		goto f
	}
	ta = m.Env.PyUnicode_Equal(m, n, aH)
	a = m.M
	lQ = base.B2i32(ta != 0)
	lR = aI
	goto cl
ge:
	tc = m.G11
	if ae == tc {
		goto cs
	}
	td = m.G12
	if ae == td {
		goto cs
	}
	te = m.G5
	if ae != te {
		goto gx
	}
cs:
	tf = m.G11
	eC = base.B2i32(ae == tf)
gy:
	lN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lN {
		goto ct
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lO
	if lO != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ct:
	th = m.G1
	lP = 0
	if lP <= eC {
		lQ = eC
		lR = c8
		goto cl
	}
	eD = lP
	eE = th + 2013
	eF = lM
	goto bi
gx:
	tg = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	eC = tg
	goto gy
gc:
	lS = 1
	goto gd
cX:
	a6 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a6
	ma = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ma {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ma + 1
gz:
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a7
	if a7 == 0 {
		z = a6
		af = 0
		goto S
	}
	mb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < mb {
		z = a6
		af = a7
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = mb + 1
	z = a6
	af = a7
	goto S
cY:
	tl = m.Env.PyObject_GetAttr(m, e, mc)
	a = m.M
	A = tl
	goto cZ
c0:
	if z == A {
		dc = 1
		goto B
	}
	tm = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+84))
	if -1 < tn {
		goto aP
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if to&64 == 0 {
		goto aP
	}
	tp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	me = *(*int32)(unsafe.Add(a, uint32(tp)+84))
	if -1 < me {
		goto cu
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if tq&64 == 0 {
		goto cu
	}
	mf = 1
	if z == A {
		b3 = mf
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if eH == 0 {
		goto gA
	}
	mg = 0
	mh = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if mh < 1 {
		b3 = mg
		goto k
	}
	eI = eH + 16
	mi = mh
gB:
	tr = *(*int32)(unsafe.Add(a, uint32(eI)))
	if tr == A {
		goto gC
	}
	mj = mi + -1
	if mj == 0 {
		b3 = mg
		goto k
	}
	eI = eI + 4
	mi = mj
	goto gB
B:
	mt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mt {
		goto cv
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = mu
	if mu != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cv:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mv
	if aB == mv {
		goto cw
	}
	tA = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if tA == af {
		goto cw
	}
	tB = m.Env.PyException_SetTraceback(m, aB, af)
	a = m.M
cw:
	dd = *(*int32)(unsafe.Add(a, uint32(ai)+88))
	*(*int32)(unsafe.Add(a, uint32(ai)+88)) = aB
	if dd == 0 {
		goto aQ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aQ:
	if z == 0 {
		goto aR
	}
	my = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < my {
		goto aR
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mz
	if mz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aR:
	if af == 0 {
		goto aS
	}
	mA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mA {
		goto aS
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mB
	if mB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	if dc != 0 {
		goto gD
	}
	bd = 192
	goto a6
aP:
	tz = m.Env.PyErr_GivenExceptionMatches(m, z, A)
	a = m.M
	dc = tz
	goto B
cu:
	if me&67108864 == 0 {
		goto aP
	}
	eK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if 1 <= eK {
		goto gE
	}
	eQ = 0
cx:
	dc = eQ
	goto B
cy:
	dc = ml
	goto B
k:
	ml = b3
	goto cy
gA:
	eJ = z
gF:
	if eJ == 0 {
		goto gG
	}
	mk = *(*int32)(unsafe.Add(a, uint32(eJ)+128))
	if mk != A {
		eJ = mk
		goto gF
	}
	b3 = mf
	goto k
gC:
	ml = 1
	goto cy
gG:
	ts = m.G18
	b3 = base.B2i32(A == ts)
	goto k
gE:
	eL = A + 16
	mm = eK
gH:
	tt = *(*int32)(unsafe.Add(a, uint32(eL)))
	if z == tt {
		goto gI
	}
	mn = mm + -1
	if mn != 0 {
		eL = eL + 4
		mm = mn
		goto gH
	}
	eM = 0
gJ:
	a8 = *(*int32)(unsafe.Add(a, uint32(A+16+eM<<2)))
	tu = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+84))
	if -1 < tv {
		goto l
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if tw&64 == 0 {
		goto l
	}
	db = 1
	if z == a8 {
		b4 = db
		goto m
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)+172))
	if eN == 0 {
		goto gK
	}
	mo = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if mo < 1 {
		goto l
	}
	eO = eN + 16
	mp = mo
gL:
	tx = *(*int32)(unsafe.Add(a, uint32(eO)))
	if tx == a8 {
		b4 = db
		goto m
	}
	mq = mp + -1
	if mq == 0 {
		goto l
	}
	eO = eO + 4
	mp = mq
	goto gL
gI:
	eQ = 1
	goto cx
m:
	eQ = b4
	goto cx
gM:
	b4 = 0
	goto m
l:
	ms = eM + 1
	if ms != eK {
		eM = ms
		goto gJ
	}
	goto gM
gK:
	eP = z
gN:
	if eP == 0 {
		goto gO
	}
	mr = *(*int32)(unsafe.Add(a, uint32(eP)+128))
	if mr != a8 {
		eP = mr
		goto gN
	}
	b4 = db
	goto m
gO:
	ty = m.G18
	if a8 == ty {
		b4 = db
		goto m
	}
	goto l
gD:
	mC = m.G1
	Fn2629(m, mC+34930, 192, mC+2013)
	a = m.M
	Fn2630(m, ai, b+196, b+204, b+220)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mD {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mD + 1
gP:
	tC = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[7])))
	tD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(tD)+72))
	if mF == 0 {
		goto gQ
	}
	tE = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, d, mE)
	a = m.M
	ag = tE
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ag
	mG = 194
	if ag != 0 {
		goto gS
	}
	W = 0
	aJ = mG
e:
	ca = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aK
	if W == aK {
		goto aT
	}
	np = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < np {
		goto aT
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nq
	if nq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aT:
	nr = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(nr)))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(nr))) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dj
	if ah == dj {
		goto gT
	}
	tY = m.G5
	if ah != tY {
		goto gU
	}
gT:
	if ah == 0 {
		goto aU
	}
	ns = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ns {
		goto aU
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nt
	if nt != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	nw = 0
	a9 = nw
	ba = nw
	eV = dj
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	Fn2630(m, ca, b+192, b+188, b+184)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nx {
		goto cz
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ny
	if ny != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cz:
	nz = *(*int32)(unsafe.Add(a, uint32(ca)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = eV
	if dk == 0 {
		goto aV
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nA {
		goto aV
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nB
	if nB != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aV:
	if a9 == 0 {
		goto aW
	}
	nC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nC {
		goto aW
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = nD
	if nD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aW:
	if ba == 0 {
		goto aX
	}
	nE = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nE {
		goto aX
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nF
	if nF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aX:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dm == 0 {
		goto cA
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(dm)+20))
	if tZ == bb {
		goto cA
	}
	t0 = m.Env.PyException_SetTraceback(m, dm, bb)
	a = m.M
cA:
	dn = *(*int32)(unsafe.Add(a, uint32(ca)+88))
	*(*int32)(unsafe.Add(a, uint32(ca)+88)) = dm
	if dn == 0 {
		goto aY
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nG {
		goto aY
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nH
	if nH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aY:
	if dl == 0 {
		goto aZ
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nI {
		goto aZ
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nJ
	if nJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aZ:
	if bb == 0 {
		goto a0
	}
	nK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < nK {
		goto a0
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = nL
	if nL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a0:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	bd = aJ
	goto a6
gQ:
	tF = m.Env.PyObject_GetAttr(m, d, mE)
	a = m.M
	ag = tF
	goto gR
gS:
	tG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[10])))
	tH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(tH)+76))
	if mI == 0 {
		goto gW
	}
	tI = m.T0[mI].(func(*base.Module, int32, int32, int32) int32)(m, d, mH, ag)
	a = m.M
	mJ = tI
gX:
	if mJ < 0 {
		W = ag
		aJ = mG
		goto e
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mK {
		goto cB
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mL
	if mL != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	mM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mM
	tK = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[12])))
	b5 = Fn2635(m, tL, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	if b5 != 0 {
		goto gY
	}
	W = mM
	aJ = 195
	goto e
gW:
	tJ = m.Env.PyObject_SetAttr(m, d, mH, ag)
	a = m.M
	mJ = tJ
	goto gX
gY:
	mN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mN {
		goto cC
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = mO
	if mO != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cC:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mP
	mQ = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tM
	tN = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[12])))
	b6 = Fn2635(m, tN, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b6
	if b6 == 0 {
		W = mP
		aJ = 196
		goto e
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < mR {
		goto cD
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mS
	if mS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cD:
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mT
	mU = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[12])))
	b7 = Fn2635(m, tP, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b7
	if b7 == 0 {
		W = mT
		aJ = 197
		goto e
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < mV {
		goto cE
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = mW
	if mW != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cE:
	mX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mX
	mY = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[12])))
	b8 = Fn2635(m, tR, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b8
	if b8 == 0 {
		W = mX
		aJ = 198
		goto e
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mZ {
		goto cF
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = m0
	if m0 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cF:
	m1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m1 {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = m1 + 1
gZ:
	m2 = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	m3 = 0
	b9 = m.Env.PyObject_VectorcallMethod(m, tT, b+144, int32(-2147483646), m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b9
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m4 {
		goto cG
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m5
	if m5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cG:
	if b9 == 0 {
		W = m3
		aJ = 199
		goto e
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < m6 {
		goto cH
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = m7
	if m7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	m8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < m8 {
		goto cI
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = m9
	if m9 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cI:
	de = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if de == 0 {
		goto a1
	}
	na = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < na {
		goto a1
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nb
	if nb != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	nc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nc {
		goto cJ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nd
	if nd != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cJ:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ne
	df = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if df == ne {
		goto a2
	}
	nf = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nf {
		goto a2
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ng
	if ng != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a2:
	nh = *(*int32)(unsafe.Add(a, uint32(ai)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(nh)))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(nh))) = tU
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ni
	dh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	di = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dg == ni {
		goto a3
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nj {
		goto a3
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nk
	if nk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a3:
	if di == 0 {
		goto a4
	}
	nl = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nl {
		goto a4
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nm
	if nm != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
a4:
	if dh == 0 {
		goto a5
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nn {
		goto a5
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = no
	if no != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a5:
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS + 10723
	tV = m.G42
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_Format(m, tW, eS+6390, b)
	a = m.M
	cc = 0
	cd = eS + 2013
	ce = 202
	goto o
gU:
	eT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < nu {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = nu + 1
g0:
	cb = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if cb != 0 {
		goto g1
	}
	eU = 0
cK:
	a9 = eT
	ba = eU
	eV = ah
	goto gV
g1:
	nv = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nv {
		eU = cb
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = nv + 1
	eU = cb
	goto cK
c1:
	t3 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if !(nR <= 1073741823) {
		cc = dr
		cd = t3 + 2013
		ce = bd
		goto o
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nS
	t4 = m.G1
	if nS != 0 {
		cc = dr
		cd = t4 + 2013
		ce = bd
		goto o
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	t5 = m.G1
	cc = dr
	cd = t5 + 2013
	ce = bd
	goto o
}
func Fn2974(m *base.Module, l0 int32) int32 {
	a := m.M
	var f3, k, f4, by, f5, f6, f7, bz, bA, aD, aO, bB, bC, bD, bE, bF int32
	var bG, aP, f8, f9, ga, gb, aQ, bH, aR, bI, gc, bJ, aS, gd, bK, ge int32
	var bL, bM, bN, bO, bP, bQ, bR, aT, q, ac, bS, bT, aU, gf, gg, U int32
	var aE, L, gh, gi, bU, bV, gj, bW, bX, aV, ad, gk, gl, aW, aF, aX int32
	var aY, aG, aH, aZ, a0, aI, a1, gm, gn, bY, bZ, aJ, gp, aK, b0, b1 int32
	var gq, b2, b3, a2, aL, b4, b5, b6, a3, a4, b7, b8, b9, ca, cb, a5 int32
	var cc, gr, gs, gt, cd, r, gu, ce, t, gv, cf, gw, cg, gx, ch, gy int32
	var ci, gz, cj, gA, ck, gB, cl, gC, cm, gD, cn, ae, co, cp, cq, cr int32
	var gE, gF, cs, gG, gH, gI, ct, gJ, af, ag, cu, cv, cw, cx, cy, gK int32
	var cz, gL, gM, gN, gO, a6, gP, gQ, gR, gS, a7, gT, gU, cA, gV, gW int32
	var gX, gY, gZ, g0, g1, g2, a8, g3, g4, g5, cB, V, W, cC, cD, g6 int32
	var g7, g8, cE, cF, aM, g9, ha, X, cG, hb, hc, hd, cH, cI, cJ, he int32
	var hf, N, cK, hg, cL, Y, cM, hh, hi, hj, cN, cO, cP, cQ, cR, hk int32
	var hl, O, cS, hm, cT, Z, cU, hn, ho, hp, cV, cW, cX, cY, ah, hq int32
	var hr, hs, ht, w, hu, hv, a9, cZ, ba, c0, hw, hx, hy, c1, c2, c3 int32
	var hz, hA, b, s, j, c4, c5, hB, hC, hD, c6, c7, hE, hF, hG, c8 int32
	var hH, c9, hI, da, db, hJ, hK, hL, dc, dd, hM, hN, hO, de, df, hP int32
	var hQ, hR, dg, dh, hS, hT, hU, di, dj, hV, hW, hX, dk, dl, hY, hZ int32
	var h0, h1, h2, h3, dm, h4, h5, dn, do, dp, dq, p, i, dr, ds, h6 int32
	var h7, h8, dt, du, h9, ia, ib, dv, dw, ic, id, ie, dx, dy, ig, ih int32
	var ii, dz, dA, ij, ik, il, dB, dC, im, in, io, dD, dE, ip, iq, ir int32
	var dF, dG, is, it, iu, dH, dI, iv, iw, ix, dJ, dK, iy, iz, iA, dL int32
	var dM, iB, iC, iD, dN, dO, iE, iF, iG, dP, iH, iI, iJ, iK, bb, ai int32
	var iL, iM, iN, iO, u, iP, aj, iQ, iR, iS, dQ, iT, iU, dR, dS, dT int32
	var dU, dV, bc, ak, iV, iW, iX, iY, x, iZ, i0, i1, i2, dW, i3, i4 int32
	var dX, dY, dZ, d0, d1, bd, al, i5, i6, i7, i8, y, i9, ja, jb, jc int32
	var d2, jd, je, d3, d4, d5, d6, d7, be, am, jf, jg, jh, ji, z, jj int32
	var jk, jl, jm, d8, jn, jo, d9, ea, eb, ec, ed, bf, an, jp, jq, jr int32
	var js, v, jt, ju, bg, ee, jv, jw, jx, ef, jy, jz, eg, eh, ei, ej int32
	var ek, bh, ao, jA, jB, jC, jD, A, jE, jF, jG, jH, el, jI, jJ, em int32
	var en, eo, ep, eq, bi, ap, jK, jL, jM, jN, B, jO, jP, jQ, jR, er int32
	var jS, jT, es, et, eu, ev, ew, bj, aq, jU, jV, jW, jX, C, jY, jZ int32
	var j0, j1, ex, j2, j3, ey, ez, eA, eB, eC, bk, ar, j4, j5, j6, j7 int32
	var D, j8, j9, ka, kb, eD, kc, kd, eE, eF, eG, eH, eI, bl, as, ke int32
	var kf, kg, kh, E, ki, kj, kk, kl, eJ, km, kn, eK, eL, eM, eN, eO int32
	var bm, at, ko, kp, kq, kr, F, ks, kt, ku, kv, eP, kw, kx, eQ, eR int32
	var eS, eT, eU, bn, au, ky, kz, kA, kB, G, kC, kD, kE, kF, eV, kG int32
	var kH, eW, eX, eY, eZ, e0, bo, av, kI, kJ, kK, kL, H, kM, kN, kO int32
	var kP, e1, kQ, kR, e2, e3, e4, e5, e6, bp, aw, kS, kT, kU, kV, I int32
	var kW, kX, kY, kZ, e7, k0, k1, e8, e9, fa, fb, fc, bq, ax, k2, k3 int32
	var k4, k5, J, k6, k7, k8, k9, fd, la, lb, fe, ff, fg, fh, fi, fj int32
	var lc, ld, P, le, fk, fl, lf, lg, lh, fm, fn, fo, fp, fq, ay, li int32
	var lj, lk, ll, Q, lm, fr, ln, lo, lp, fs, ft, fu, lq, lr, az, aa int32
	var fv, fw, br, fx, ls, lt, lu, fy, fz, lv, lw, K, lx, fA, ly, fB int32
	var lz, lA, R, fC, fD, fE, fF, lB, lC, lD, fG, fH, ab, fI, fJ, lE int32
	var lF, lG, fK, fL, bs, bt, l, n, o, d, c, e, f, fM, fN, aA int32
	var aB, aC, fO, fP, S, T, fQ, fR, fS, lH, lI, lJ, bu, bv, fT, fU int32
	var fV, fW, fX, g, h, lK, fY, lL, lM, bw, fZ, aN, lN, f0, f1, lO int32
	var lP, lQ, lR, lS, lT, f2, bx int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gc, hu, iP, iZ, i9, jj, jt, jE, jO, jY, j8, ki, ks, kC, kM, kW
	_, _, _ = k6, le, lm
	f3 = m.G0
	k = f3 - 256
	m.G0 = k
	f4 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[31])))
	if by == 0 {
		goto Y
	}
	if by != l0 {
		goto Z
	}
	bx = 0
j:
	m.G0 = k + 256
	return bx
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bz {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bz + 1
aa:
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[31]))) = l0
	aD = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32]))) = aD
	aO = 0
	if aD != 0 {
		goto ab
	}
	g = aO
	h = 1
b:
	lK = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[31])))
	if fY == 0 {
		goto ac
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[32])))
	if g^1|base.B2i32(lM == 0) != 0 {
		aN = fY
		goto ad
	}
	bw = m.G1
	Fn2990(m, bw+58681, h, bw+2285)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[31])))
	if fZ == 0 {
		goto e
	}
	aN = fZ
ad:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[31]))) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f0 {
		goto e
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f1
	if f1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[31])))
	if lT != 0 {
		goto ae
	}
	f2 = -1
af:
	bx = f2
	goto j
Z:
	f5 = m.G1
	f6 = m.G6
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+88636)
	a = m.M
	bx = -1
	goto j
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB + 1
ag:
	bC = m.G1
	bD = m.Env.PyImport_AddModuleRef(m, bC+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[33]))) = bD
	if bD == 0 {
		g = aO
		h = 1
		goto b
	}
	bE = m.G1
	bF = m.Env.PyImport_AddModuleRef(m, bE+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[34]))) = bF
	if bF == 0 {
		g = aO
		h = 1
		goto b
	}
	bG = 0
	aP = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[33])))
	ga = m.Env.PyObject_SetAttrString(m, f8, aP+71284, f9)
	a = m.M
	if !(bG <= ga) {
		g = bG
		h = 1
		goto b
	}
	gb = m.G7
	aQ = *(*int32)(unsafe.Add(a, uint32(gb)))
	if aQ&-65536 == 51314688 {
		goto ah
	}
	bH = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aQ)>>(uint(bH)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aR + 58686
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aR + 38923
	bI = k + 48
	gc = m.Env.PyOS_snprintf(m, bI, int32(200), aR+58098, k+bH)
	a = m.M
	bJ = 1
	aS = 0
	gd = m.Env.PyErr_WarnEx(m, aS, bI, bJ)
	a = m.M
	if gd < aS {
		g = aS
		h = bJ
		goto b
	}
ah:
	bK = 0
	ge = m.G1
	bL = m.Env.PyTuple_New(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[35]))) = bL
	if bL == 0 {
		g = bK
		h = 1
		goto b
	}
	bM = 0
	bN = m.G1
	bO = m.Env.PyBytes_FromStringAndSize(m, bN+89434, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36]))) = bO
	if bO == 0 {
		g = bM
		h = 1
		goto b
	}
	bP = 0
	bQ = m.G1
	bR = m.Env.PyUnicode_FromStringAndSize(m, bQ+89434, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[37]))) = bR
	if bR == 0 {
		g = bP
		h = 1
		goto b
	}
	aT = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aT, int32(3174))
	a = m.M
	if q == aT {
		g = aT
		h = 1
		goto b
	}
	ac = q + 16
	bS = 0
	bT = bS
	aU = bS
ai:
	gf = m.G1
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(gf+292112+aU))))
	U = bT
	aE = gg | 65280
	L = aU + 1
aj:
	if aE&1 == 0 {
		goto ak
	}
	gh = m.G1
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh+292112+L))))
	*(*uint8)(unsafe.Add(a, uint32(ac+U))) = uint8(gi)
	bU = 1
	aG = U + bU
	aH = L + bU
al:
	if 3174 <= uint32(aG) {
		goto am
	}
	if aE&512 == 0 {
		bT = aG
		aU = aH
		goto ai
	}
	U = aG
	aE = int32(uint32(aE) >> 1)
	L = aH
	goto aj
am:
	if aH != 2292 {
		goto an
	}
	aZ = 0
	a0 = aZ
	aI = aZ
	a1 = aZ
ao:
	gm = m.G1
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm+291344+aI))))
	bY = gn & 63
	bZ = 0
	aJ = m.Env.PyUnicode_DecodeUTF8(m, ac+a0, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = aJ
	if aJ == bZ {
		aK = aJ
		goto k
	}
	if uint32(a1) < 38 {
		aK = aJ
		goto k
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(k)+48))
	aK = gp
k:
	if aK != 0 {
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b0 {
		goto l
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	if b1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	fX = 1
aq:
	g = 0
	h = fX
	goto b
ak:
	bV = L + 2
	gj = m.G1
	bW = gj + 292112 + L
	bX = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	aV = bX & 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bW+1))))
	if bX <= -1 {
		goto ar
	}
	aW = bV
	aF = ad
	aX = aV
m:
	aY = aF + 3
	if aY == 0 {
		goto as
	}
	base.MemoryCopy(m, ac+U, ac+(U-(aX+aF))+-3, aY)
as:
	aG = aY + U
	aH = aW
	goto al
ar:
	if !(base.I32_extend8_s(ad) < 0) {
		aW = bV
		aF = ad & 31
		aX = ad<<2&384 + aV
		goto m
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+292112+L+2))))
	aW = L + 3
	aF = gl
	aX = ad<<7&16256 + aV
	goto m
n:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = fV
	h = fW
	goto b
an:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+57320)
	a = m.M
	bu = 1
	bv = 0
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		g = bv
		h = bu
		goto b
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fU
	if fU != 0 {
		g = bv
		h = bu
		goto b
	}
	fV = bv
	fW = bu
	goto n
at:
	a2 = b2
	aL = -76
au:
	b4 = m.G1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4+292032+aL+76))))
	b6 = m.Env.PyBytes_FromStringAndSize(m, ac+a2, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4+781044+aL+940))) = b6
	if b6 != 0 {
		goto av
	}
	a3 = 1
	a4 = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		g = a4
		h = a3
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 == 0 {
		fV = a4
		fW = a3
		goto n
	}
	g = a4
	h = a3
	goto b
ap:
	gq = m.G1
	*(*int32)(unsafe.Add(a, uint32(gq+781044+aI+184))) = aK
	b2 = a0 + bY
	b3 = a1 + 1
	if b3 != 170 {
		a0 = b2
		aI = aI + 4
		a1 = b3
		goto ao
	}
	goto at
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a5 = 184
ax:
	cc = 1
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr+781044+a5)))
	gt = m.Env.PyObject_Hash(m, gs)
	a = m.M
	if gt == -1 {
		fX = cc
		goto aq
	}
	cd = a5 + 4
	if cd != 940 {
		a5 = cd
		goto ax
	}
	r = 0
	gu = m.G1
	ce = m.Env.PyLong_FromLong(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[38]))) = ce
	if ce == r {
		g = r
		h = cc
		goto b
	}
	t = 1
	gv = m.G1
	cf = m.Env.PyLong_FromLong(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[39]))) = cf
	if cf == 0 {
		g = r
		h = t
		goto b
	}
	gw = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[40]))) = cg
	if cg == 0 {
		g = r
		h = t
		goto b
	}
	gx = m.G1
	ch = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[41]))) = ch
	if ch == 0 {
		g = r
		h = t
		goto b
	}
	gy = m.G1
	ci = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[42]))) = ci
	if ci == 0 {
		g = r
		h = t
		goto b
	}
	gz = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[43]))) = cj
	if cj == 0 {
		g = r
		h = t
		goto b
	}
	gA = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[44]))) = ck
	if ck == 0 {
		g = r
		h = t
		goto b
	}
	gB = m.G1
	cl = m.Env.PyLong_FromLong(m, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[45]))) = cl
	if cl == 0 {
		g = r
		h = t
		goto b
	}
	gC = m.G1
	cm = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[46]))) = cm
	if cm == 0 {
		g = r
		h = t
		goto b
	}
	gD = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = gD
	cn = 1
	ae = m.Env.PyTuple_Pack(m, cn, k)
	a = m.M
	if ae == 0 {
		goto ay
	}
	co = m.G1
	cp = Fn2975(m, 0, co+638592, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[47]))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cq {
		cs = cp
		goto az
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cr
	if cr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[47])))
	cs = gF
az:
	if cs != 0 {
		goto p
	}
ay:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto p
	}
	g = cn
	h = 1
	goto b
av:
	b9 = aL + 4
	if b9 != 0 {
		a2 = a2 + b5
		aL = b9
		goto au
	}
	goto aw
p:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH != 0 {
		goto d
	}
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI != 0 {
		goto d
	}
	ct = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ct == 0 {
		goto f
	}
	gJ = m.G1
	af = m.Env.PyUnicode_FromStringAndSize(m, gJ+80167, int32(9))
	a = m.M
	if af == 0 {
		goto f
	}
	ag = m.Env.PyObject_GetItem(m, ct, af)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	if ag == 0 {
		goto f
	}
	cw = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto r
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if cw == -1 {
		goto f
	}
	gK = m.G1
	*(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[48]))) = cw
aB:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[49])))
	if gO == 0 {
		goto aC
	}
	a6 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[31])))
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[50])))
	gR = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[51])))
	gS = m.Env.PyObject_SetAttr(m, gP, gQ, gR)
	a = m.M
	if gS < 0 {
		goto d
	}
aC:
	a7 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a7 == 0 {
		goto d
	}
	gT = m.G1
	gU = m.Env.PyDict_GetItemString(m, a7, gT+58686)
	a = m.M
	if gU != 0 {
		goto aD
	}
	cA = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[31])))
	gW = m.Env.PyDict_SetItemString(m, a7, cA+58686, gV)
	a = m.M
	if gW < 0 {
		goto d
	}
aD:
	gX = Fn2976(m)
	a = m.M
	if gX < 0 {
		goto d
	}
	gY = Fn2977(m)
	a = m.M
	if gY < 0 {
		goto d
	}
	gZ = Fn2978(m)
	a = m.M
	if gZ < 0 {
		goto d
	}
	g0 = Fn2979(m)
	a = m.M
	if g0 < 0 {
		goto d
	}
	g1 = Fn2980(m)
	a = m.M
	if g1 < 0 {
		goto d
	}
	g2 = Fn2981(m)
	a = m.M
	if g2 < 0 {
		goto d
	}
	a8 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = g5
	cB = 3
	V = 1
	W = Fn2982(m, k+48, cB)
	a = m.M
	if W == 0 {
		g = V
		h = cB
		goto b
	}
	cC = 0
	cD = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[32])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[55])))
	g8 = m.Env.PyDict_SetItem(m, g6, g7, W)
	a = m.M
	if cC <= g8 {
		goto aE
	}
	l = 3
	n = W
	o = cC
c:
	d = l
	c = n
	e = o
	f = 0
a:
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto s
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fN
	if fN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e == 0 {
		S = d
		T = f
		goto g
	}
	aA = d
	aB = e
	aC = f
t:
	fO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fO {
		S = aA
		T = aC
		goto g
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fP
	if fP != 0 {
		S = aA
		T = aC
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	S = aA
	T = aC
g:
	if T == 0 {
		g = V
		h = S
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fQ {
		g = V
		h = S
		goto b
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fR
	if fR != 0 {
		g = V
		h = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	g = V
	h = S
	goto b
d:
	fS = 1
	g = fS
	h = fS
	goto b
f:
	cz = 1
	gL = m.G1
	*(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[48]))) = cz
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto aB
	}
	g = cz
	h = 1
	goto b
aE:
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	aM = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[56])))
	X = Fn2983(m, ha, aM, aM)
	a = m.M
	if X == 0 {
		g = V
		h = 5
		goto b
	}
	cG = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[32])))
	hc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[56])))
	hd = m.Env.PyDict_SetItem(m, hb, hc, X)
	a = m.M
	if !(0 <= hd) {
		l = 5
		n = X
		o = aM
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	cJ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[58])))
	N = Fn2983(m, hf, k+48, 1)
	a = m.M
	if N == 0 {
		g = 1
		h = 6
		goto b
	}
	cK = 6
	hg = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[57])))
	Y = Fn2984(m, N, cL)
	a = m.M
	if Y == 0 {
		l = cK
		n = N
		o = aM
		goto c
	}
	cM = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[32])))
	hj = m.Env.PyDict_SetItem(m, hi, cL, Y)
	a = m.M
	if !(cM <= hj) {
		d = cK
		c = N
		e = Y
		f = cM
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto x
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	cR = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[60])))
	O = Fn2983(m, hl, k+48, 1)
	a = m.M
	if O == 0 {
		g = 1
		h = 7
		goto b
	}
	cS = 7
	hm = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[59])))
	Z = Fn2984(m, O, cT)
	a = m.M
	if Z == 0 {
		bs = cS
		bt = O
		goto h
	}
	cU = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[32])))
	hp = m.Env.PyDict_SetItem(m, ho, cT, Z)
	a = m.M
	if hp < cU {
		d = cS
		c = O
		e = Z
		f = cU
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	ah = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[54])))
	hr = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[61])))
	hs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	ht = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[62])))
	w = Fn2985(m, ah+638320, hq, 0, hr, hs, ht)
	a = m.M
	if w != 0 {
		goto aF
	}
	g = 1
	h = 9
	goto b
h:
	l = bs
	n = bt
	o = 0
	goto c
aF:
	hu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	hv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = a9
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cZ + 1
aG:
	ba = 0
	c0 = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	hx = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[54])))
	hy = m.Env.PyDict_SetItem(m, hw, hx, w)
	a = m.M
	if !(ba <= hy) {
		l = 9
		n = w
		o = ba
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	c3 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[52])))
	hA = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[61])))
	b = Fn2986(m, hz, hA)
	a = m.M
	if b == 0 {
		g = 1
		h = 38
		goto b
	}
	s = 40
	j = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if j == 0 {
		l = s
		n = b
		o = ba
		goto c
	}
	c4 = 0
	c5 = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	hC = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[56])))
	hD = m.Env.PyDict_SetItem(m, j, hB, hC)
	a = m.M
	if !(c4 <= hD) {
		d = s
		c = b
		e = j
		f = c4
		goto a
	}
	c6 = 0
	c7 = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[65])))
	hF = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[56])))
	hG = m.Env.PyDict_SetItem(m, j, hE, hF)
	a = m.M
	if !(c6 <= hG) {
		d = s
		c = b
		e = j
		f = c6
		goto a
	}
	c8 = 0
	hH = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[66])))
	hI = m.Env.PyDict_SetItem(m, j, c9, c9)
	a = m.M
	if !(c8 <= hI) {
		d = s
		c = b
		e = j
		f = c8
		goto a
	}
	da = 0
	db = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[67])))
	hK = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[56])))
	hL = m.Env.PyDict_SetItem(m, j, hJ, hK)
	a = m.M
	if !(da <= hL) {
		d = s
		c = b
		e = j
		f = da
		goto a
	}
	dc = 0
	dd = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[68])))
	hN = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[56])))
	hO = m.Env.PyDict_SetItem(m, j, hM, hN)
	a = m.M
	if !(dc <= hO) {
		d = s
		c = b
		e = j
		f = dc
		goto a
	}
	de = 0
	df = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[69])))
	hQ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[70])))
	hR = m.Env.PyDict_SetItem(m, j, hP, hQ)
	a = m.M
	if !(de <= hR) {
		d = s
		c = b
		e = j
		f = de
		goto a
	}
	dg = 0
	dh = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[71])))
	hT = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[56])))
	hU = m.Env.PyDict_SetItem(m, j, hS, hT)
	a = m.M
	if !(dg <= hU) {
		d = s
		c = b
		e = j
		f = dg
		goto a
	}
	di = 0
	dj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[72])))
	hW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[56])))
	hX = m.Env.PyDict_SetItem(m, j, hV, hW)
	a = m.M
	if !(di <= hX) {
		d = s
		c = b
		e = j
		f = di
		goto a
	}
	dk = 0
	dl = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[73])))
	hZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[56])))
	h0 = m.Env.PyDict_SetItem(m, j, hY, hZ)
	a = m.M
	if !(dk <= h0) {
		d = s
		c = b
		e = j
		f = dk
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h2 = m.G9
	h3 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[74])))
	if h1 != h2 {
		goto aH
	}
	h4 = m.Env.PyDict_SetItem(m, b, dm, j)
	a = m.M
	dn = h4
aI:
	do = 0
	if do <= dn {
		goto aJ
	}
	d = 39
	c = b
	e = j
	f = do
	goto a
aH:
	h5 = m.Env.PyObject_SetItem(m, b, dm, j)
	a = m.M
	dn = h5
	goto aI
aJ:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto B
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = 51
	i = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if i == 0 {
		bs = p
		bt = b
		goto h
	}
	dr = 0
	ds = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[75])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[44])))
	h8 = m.Env.PyDict_SetItem(m, i, h6, h7)
	a = m.M
	if h8 < dr {
		d = p
		c = b
		e = i
		f = dr
		goto a
	}
	dt = 0
	du = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[76])))
	ia = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[44])))
	ib = m.Env.PyDict_SetItem(m, i, h9, ia)
	a = m.M
	if ib < dt {
		d = p
		c = b
		e = i
		f = dt
		goto a
	}
	dv = 0
	dw = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[77])))
	id = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[44])))
	ie = m.Env.PyDict_SetItem(m, i, ic, id)
	a = m.M
	if ie < dv {
		d = p
		c = b
		e = i
		f = dv
		goto a
	}
	dx = 0
	dy = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[78])))
	ih = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[43])))
	ii = m.Env.PyDict_SetItem(m, i, ig, ih)
	a = m.M
	if ii < dx {
		d = p
		c = b
		e = i
		f = dx
		goto a
	}
	dz = 0
	dA = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[79])))
	ik = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[42])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < dz {
		d = p
		c = b
		e = i
		f = dz
		goto a
	}
	dB = 0
	dC = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[80])))
	in = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[44])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < dB {
		d = p
		c = b
		e = i
		f = dB
		goto a
	}
	dD = 0
	dE = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[81])))
	iq = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[44])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < dD {
		d = p
		c = b
		e = i
		f = dD
		goto a
	}
	dF = 0
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[82])))
	it = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[44])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < dF {
		d = p
		c = b
		e = i
		f = dF
		goto a
	}
	dH = 0
	dI = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[83])))
	iw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[45])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < dH {
		d = p
		c = b
		e = i
		f = dH
		goto a
	}
	dJ = 0
	dK = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[84])))
	iz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[46])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < dJ {
		d = p
		c = b
		e = i
		f = dJ
		goto a
	}
	dL = 0
	dM = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[85])))
	iC = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[45])))
	iD = m.Env.PyDict_SetItem(m, i, iB, iC)
	a = m.M
	if iD < dL {
		d = p
		c = b
		e = i
		f = dL
		goto a
	}
	dN = 0
	dO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	iF = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[87])))
	iG = m.Env.PyDict_SetItem(m, i, iE, iF)
	a = m.M
	if iG < dN {
		d = p
		c = b
		e = i
		f = dN
		goto a
	}
	dP = 0
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[88])))
	iJ = m.G5
	iK = m.Env.PyDict_SetItem(m, i, iI, iJ)
	a = m.M
	if iK < dP {
		d = p
		c = b
		e = i
		f = dP
		goto a
	}
	bb = 0
	ai = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[89])))
	iM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[61])))
	iN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	iO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	u = Fn2985(m, ai+638336, iL, bb, iM, iN, iO)
	a = m.M
	if u == bb {
		d = p
		c = b
		e = i
		f = bb
		goto a
	}
	iP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj + 1
	if aj == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = m.G9
	iS = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[91])))
	if iQ != iR {
		goto aK
	}
	iT = m.Env.PyDict_SetItem(m, b, dQ, u)
	a = m.M
	dR = iT
aL:
	dS = 0
	if dS <= dR {
		goto aM
	}
	d = p
	c = b
	e = dS
	f = u
	goto a
aK:
	iU = m.Env.PyObject_SetItem(m, b, dQ, u)
	a = m.M
	dR = iU
	goto aL
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto C
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	dV = 70
	bc = 0
	ak = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92])))
	iW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	iX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	iY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[93])))
	x = Fn2985(m, ak+638352, iV, bc, iW, iX, iY)
	a = m.M
	if x == bc {
		l = dV
		n = b
		o = bc
		goto c
	}
	iZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i1 = m.G9
	i2 = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[53])))
	if i0 != i1 {
		goto aN
	}
	i3 = m.Env.PyDict_SetItem(m, b, dW, x)
	a = m.M
	dX = i3
aO:
	dY = 0
	if dX < dY {
		d = dV
		c = b
		e = dY
		f = x
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dZ {
		goto D
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d0
	if d0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	d1 = 73
	bd = 0
	al = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	i6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[61])))
	i7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	i8 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[95])))
	y = Fn2985(m, al+638368, i5, bd, i6, i7, i8)
	a = m.M
	if y == bd {
		l = d1
		n = b
		o = bd
		goto c
	}
	i9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jb = m.G9
	jc = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[96])))
	if ja != jb {
		goto aP
	}
	jd = m.Env.PyDict_SetItem(m, b, d2, y)
	a = m.M
	d3 = jd
aQ:
	d4 = 0
	if d3 < d4 {
		d = d1
		c = b
		e = d4
		f = y
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	d7 = 93
	be = 0
	am = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[97])))
	jg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[61])))
	jh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	ji = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[98])))
	z = Fn2985(m, am+638384, jf, be, jg, jh, ji)
	a = m.M
	if z == be {
		l = d7
		n = b
		o = be
		goto c
	}
	jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = m.G9
	jm = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[99])))
	if jk != jl {
		goto aR
	}
	jn = m.Env.PyDict_SetItem(m, b, d8, z)
	a = m.M
	d9 = jn
aS:
	ea = 0
	if d9 < ea {
		d = d7
		c = b
		e = ea
		f = z
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	ed = 113
	bf = 0
	an = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	jq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[61])))
	jr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	js = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[101])))
	v = Fn2985(m, an+638400, jp, bf, jq, jr, js)
	a = m.M
	if v == bf {
		l = ed
		n = b
		o = bf
		goto c
	}
	jt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	ju = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = bg
	ee = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ee {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ee + 1
aT:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jw = m.G9
	jx = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[103])))
	if jv != jw {
		goto aU
	}
	jy = m.Env.PyDict_SetItem(m, b, ef, v)
	a = m.M
	eg = jy
aV:
	eh = 0
	if eg < eh {
		d = ed
		c = b
		e = eh
		f = v
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	ek = 128
	bh = 0
	ao = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	jB = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[61])))
	jC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	jD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105])))
	A = Fn2985(m, ao+638416, jA, bh, jB, jC, jD)
	a = m.M
	if A == bh {
		l = ek
		n = b
		o = bh
		goto c
	}
	jE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jG = m.G9
	jH = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[106])))
	if jF != jG {
		goto aW
	}
	jI = m.Env.PyDict_SetItem(m, b, el, A)
	a = m.M
	em = jI
aX:
	en = 0
	if em < en {
		d = ek
		c = b
		e = en
		f = A
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eo {
		goto H
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ep
	if ep != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	eq = 131
	bi = 0
	ap = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[107])))
	jL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[61])))
	jM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	jN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[108])))
	B = Fn2985(m, ap+638432, jK, bi, jL, jM, jN)
	a = m.M
	if B == bi {
		l = eq
		n = b
		o = bi
		goto c
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G9
	jR = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[109])))
	if jP != jQ {
		goto aY
	}
	jS = m.Env.PyDict_SetItem(m, b, er, B)
	a = m.M
	es = jS
aZ:
	et = 0
	if es < et {
		d = eq
		c = b
		e = et
		f = B
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto I
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ew = 134
	bj = 0
	aq = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[110])))
	jV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	jW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	jX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[111])))
	C = Fn2985(m, aq+638448, jU, bj, jV, jW, jX)
	a = m.M
	if C == bj {
		l = ew
		n = b
		o = bj
		goto c
	}
	jY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j0 = m.G9
	j1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[112])))
	if jZ != j0 {
		goto a0
	}
	j2 = m.Env.PyDict_SetItem(m, b, ex, C)
	a = m.M
	ey = j2
a1:
	ez = 0
	if ey < ez {
		d = ew
		c = b
		e = ez
		f = C
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	eC = 140
	bk = 0
	ar = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[61])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[114])))
	D = Fn2985(m, ar+638464, j4, bk, j5, j6, j7)
	a = m.M
	if D == bk {
		l = eC
		n = b
		o = bk
		goto c
	}
	j8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ka = m.G9
	kb = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[115])))
	if j9 != ka {
		goto a2
	}
	kc = m.Env.PyDict_SetItem(m, b, eD, D)
	a = m.M
	eE = kc
a3:
	eF = 0
	if eE < eF {
		d = eC
		c = b
		e = eF
		f = D
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	eI = 146
	bl = 0
	as = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	kf = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	kg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	kh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[117])))
	E = Fn2985(m, as+638480, ke, bl, kf, kg, kh)
	a = m.M
	if E == bl {
		l = eI
		n = b
		o = bl
		goto c
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = m.G9
	kl = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[118])))
	if kj != kk {
		goto a4
	}
	km = m.Env.PyDict_SetItem(m, b, eJ, E)
	a = m.M
	eK = km
a5:
	eL = 0
	if eK < eL {
		d = eI
		c = b
		e = eL
		f = E
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto L
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	eO = 153
	bm = 0
	at = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	kp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[61])))
	kq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	kr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[120])))
	F = Fn2985(m, at+638496, ko, bm, kp, kq, kr)
	a = m.M
	if F == bm {
		l = eO
		n = b
		o = bm
		goto c
	}
	ks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ku = m.G9
	kv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[121])))
	if kt != ku {
		goto a6
	}
	kw = m.Env.PyDict_SetItem(m, b, eP, F)
	a = m.M
	eQ = kw
a7:
	eR = 0
	if eQ < eR {
		d = eO
		c = b
		e = eR
		f = F
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eS {
		goto M
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eT
	if eT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	eU = 156
	bn = 0
	au = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	kz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	kA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	kB = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	G = Fn2985(m, au+638512, ky, bn, kz, kA, kB)
	a = m.M
	if G == bn {
		l = eU
		n = b
		o = bn
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kE = m.G9
	kF = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[124])))
	if kD != kE {
		goto a8
	}
	kG = m.Env.PyDict_SetItem(m, b, eV, G)
	a = m.M
	eW = kG
a9:
	eX = 0
	if eW < eX {
		d = eU
		c = b
		e = eX
		f = G
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eY {
		goto N
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eZ
	if eZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	e0 = 174
	bo = 0
	av = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[125])))
	kJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[61])))
	kK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	kL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[126])))
	H = Fn2985(m, av+638528, kI, bo, kJ, kK, kL)
	a = m.M
	if H == bo {
		l = e0
		n = b
		o = bo
		goto c
	}
	kM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kO = m.G9
	kP = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[127])))
	if kN != kO {
		goto ba
	}
	kQ = m.Env.PyDict_SetItem(m, b, e1, H)
	a = m.M
	e2 = kQ
bb:
	e3 = 0
	if e2 < e3 {
		d = e0
		c = b
		e = e3
		f = H
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto O
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	e6 = 183
	bp = 0
	aw = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[128])))
	kT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[61])))
	kU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	kV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[129])))
	I = Fn2985(m, aw+638544, kS, bp, kT, kU, kV)
	a = m.M
	if I == bp {
		l = e6
		n = b
		o = bp
		goto c
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kY = m.G9
	kZ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[130])))
	if kX != kY {
		goto bc
	}
	k0 = m.Env.PyDict_SetItem(m, b, e7, I)
	a = m.M
	e8 = k0
bd:
	e9 = 0
	if e8 < e9 {
		d = e6
		c = b
		e = e9
		f = I
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	fc = 206
	bq = 0
	ax = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[131])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	k5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[132])))
	J = Fn2985(m, ax+638560, k2, bq, k3, k4, k5)
	a = m.M
	if J == bq {
		l = fc
		n = b
		o = bq
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G9
	k9 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[133])))
	if k7 != k8 {
		goto be
	}
	la = m.Env.PyDict_SetItem(m, b, fd, J)
	a = m.M
	fe = la
bf:
	ff = 0
	if fe < ff {
		d = fc
		c = b
		e = ff
		f = J
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fg {
		goto Q
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fh
	if fh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Q:
	fi = 38
	fj = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[52])))
	ld = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[35])))
	P = Fn2987(m, lc, ld, b)
	a = m.M
	if P == 0 {
		bs = fi
		bt = b
		goto h
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	fk = 0
	fl = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[32])))
	lg = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[52])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, P)
	a = m.M
	if lh < fk {
		d = fi
		c = b
		e = fk
		f = P
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fm {
		goto R
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fn
	if fn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	fo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fo {
		goto S
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	if fp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	fq = 0
	ay = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	lj = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[61])))
	lk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	ll = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[135])))
	Q = Fn2985(m, ay+638576, li, fq, lj, lk, ll)
	a = m.M
	if Q != 0 {
		goto bg
	}
	g = 1
	h = 220
	goto b
aN:
	i4 = m.Env.PyObject_SetItem(m, b, dW, x)
	a = m.M
	dX = i4
	goto aO
aP:
	je = m.Env.PyObject_SetItem(m, b, d2, y)
	a = m.M
	d3 = je
	goto aQ
aR:
	jo = m.Env.PyObject_SetItem(m, b, d8, z)
	a = m.M
	d9 = jo
	goto aS
aU:
	jz = m.Env.PyObject_SetItem(m, b, ef, v)
	a = m.M
	eg = jz
	goto aV
aW:
	jJ = m.Env.PyObject_SetItem(m, b, el, A)
	a = m.M
	em = jJ
	goto aX
aY:
	jT = m.Env.PyObject_SetItem(m, b, er, B)
	a = m.M
	es = jT
	goto aZ
a0:
	j3 = m.Env.PyObject_SetItem(m, b, ex, C)
	a = m.M
	ey = j3
	goto a1
a2:
	kd = m.Env.PyObject_SetItem(m, b, eD, D)
	a = m.M
	eE = kd
	goto a3
a4:
	kn = m.Env.PyObject_SetItem(m, b, eJ, E)
	a = m.M
	eK = kn
	goto a5
a6:
	kx = m.Env.PyObject_SetItem(m, b, eP, F)
	a = m.M
	eQ = kx
	goto a7
a8:
	kH = m.Env.PyObject_SetItem(m, b, eV, G)
	a = m.M
	eW = kH
	goto a9
ba:
	kR = m.Env.PyObject_SetItem(m, b, e1, H)
	a = m.M
	e2 = kR
	goto bb
bc:
	k1 = m.Env.PyObject_SetItem(m, b, e7, I)
	a = m.M
	e8 = k1
	goto bd
be:
	lb = m.Env.PyObject_SetItem(m, b, fd, J)
	a = m.M
	fe = lb
	goto bf
bg:
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fr = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[32])))
	lo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[134])))
	lp = m.Env.PyDict_SetItem(m, ln, lo, Q)
	a = m.M
	if !(0 <= lp) {
		l = 220
		n = Q
		o = fq
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		goto T
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	fu = 229
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[52])))
	az = Fn2988(m, lr)
	a = m.M
	if az == 0 {
		g = 1
		h = fu
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = 0
	aa = Fn2989(m, az, k+52, -2147483648)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
U:
	if aa == 0 {
		g = 1
		h = fu
		goto b
	}
	br = 0
	fx = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[32])))
	lt = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[136])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aa)
	a = m.M
	if !(br <= lu) {
		l = 229
		n = aa
		o = br
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[136])))
	K = Fn2988(m, lw)
	a = m.M
	if K == 0 {
		g = 1
		h = 230
		goto b
	}
	lx = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[53])))
	ly = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fB == 0 {
		goto bh
	}
	lz = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, K, fA)
	a = m.M
	R = lz
bi:
	if R != 0 {
		goto bj
	}
	l = 230
	n = K
	o = br
	goto c
bh:
	lA = m.Env.PyObject_GetAttr(m, K, fA)
	a = m.M
	R = lA
	goto bi
bj:
	fC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fC {
		goto W
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fD
	if fD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	fE = 0
	fF = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[32])))
	lC = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[53])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, R)
	a = m.M
	if !(fE <= lD) {
		aA = 230
		aB = R
		aC = fE
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		goto d
	}
	fI = 0
	fJ = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[32])))
	lF = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[137])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, ab)
	a = m.M
	if !(fI <= lG) {
		aA = 1
		aB = ab
		aC = fI
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto e
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto e
ac:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+58681)
	a = m.M
	goto e
ae:
	f2 = 0
	goto af
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bJ, qd, b, gi, cQ, gj, qe, gk, gl, b0, qf, qg, gm, gn, gp, gq int32
	var gr, gs, d, gt, gu, qh, qi, gv, qj, dW, qk, b1, gw, gx, ql, qm int32
	var qn, gy, dX, bb, qo, gz, qp, gA, qq, qr, Q, bc, gB, gC, gD, qs int32
	var qt, p, gE, dY, gF, gG, gH, cR, gI, qu, qv, gJ, gK, dZ, gL, qw int32
	var gM, cS, gN, gO, b2, qx, qy, qz, qA, d0, gP, gQ, qB, qC, qD, cT int32
	var gR, b3, gS, b4, b5, gT, gU, gV, gW, d1, gX, qE, d2, bK, qF, b6 int32
	var gY, d3, gZ, g0, cU, qG, g1, qH, qI, qJ, d4, g2, g3, g4, g5, g6 int32
	var qK, qL, qM, g7, g8, g9, ha, hb, hc, b7, e, c, hd, he, qN, qO int32
	var qP, qQ, hf, hg, hh, d5, d6, hi, qR, d7, qS, hj, hk, hl, qT, hm int32
	var qU, d8, qV, b8, hn, ho, qW, qX, qY, hp, qZ, d9, q0, bd, q1, hq int32
	var q2, hr, q3, q4, am, q5, ea, cV, hs, ht, q6, hu, q7, hv, q8, q9 int32
	var an, ra, hw, hx, rb, hy, rc, hz, rd, re, hA, rf, rg, rh, ri, hB int32
	var rj, eb, ec, rk, ed, hC, hD, rl, hE, rm, hF, rn, ro, b9, ee, rp int32
	var rq, aD, rr, hG, rs, hH, rt, ru, ef, hI, hJ, eg, rv, rw, bL, eh int32
	var hK, hL, ei, ej, ek, hM, hN, cW, ca, cX, rx, ry, rz, hO, hP, el int32
	var hQ, hR, em, rA, hS, rB, hT, rC, cY, rD, rE, rF, en, bM, rG, hU int32
	var rH, hV, rI, rJ, rK, rL, rM, eo, hW, rN, aE, rO, hX, rP, hY, rQ int32
	var rR, ep, hZ, h0, rS, h1, rT, h2, rU, rV, eq, rW, rX, rY, rZ, r0 int32
	var f, r1, r2, r3, r4, h3, h4, h5, h6, h7, h8, cZ, r5, c0, r6, r7 int32
	var r8, cb, h9, ia, r9, sa, sb, ib, er, es, aF, sc, ic, sd, id, se int32
	var sf, ao, ie, ig, sg, sh, et, eu, ih, ii, ij, ik, il, cc, im, si int32
	var ev, sj, sk, in, io, R, ip, iq, ir, is, sl, sm, cd, it, sn, iu int32
	var so, iv, sp, sq, bN, ew, iw, ix, ex, sr, ss, ce, iy, iz, iA, iB int32
	var be, st, iC, su, iD, sv, sw, ap, iE, iF, iG, sx, sy, ey, ez, iH int32
	var iI, iJ, iK, cf, iL, iM, sz, iN, sA, c1, iO, iP, iQ, iR, iS, h int32
	var iT, iU, cg, iV, bO, sB, sC, aG, sD, iW, sE, iX, sF, sG, S, iY int32
	var iZ, sH, sI, aH, sJ, i0, sK, i1, sL, sM, bP, i2, i3, sN, sO, c2 int32
	var eA, i4, i5, i6, i7, i8, ch, i9, ja, jb, sP, sQ, jc, jd, je, jf int32
	var jg, jh, ji, sR, sS, ci, eB, jj, jk, jl, jm, jn, aq, ar, as, jo int32
	var jp, jq, jr, js, jt, aa, ju, jv, J, sT, sU, aI, eC, bQ, sV, jw int32
	var sW, jx, sX, sY, bf, jy, jz, eD, sZ, s0, jA, jB, jC, eE, s1, s2 int32
	var aJ, s3, s4, eF, eG, jD, jE, jF, jG, eH, cj, jH, jI, jJ, ab, jK int32
	var jL, s5, s6, s7, s8, jM, jN, jO, jP, jQ, ck, jR, s9, ta, aK, tb int32
	var jS, tc, jT, td, te, aL, jU, jV, tf, tg, aM, th, jW, ti, jX, tj int32
	var tk, eI, jY, jZ, eJ, tl, tm, eK, cl, j0, j1, eL, eM, eN, j2, j3 int32
	var cm, c3, c4, tn, c5, eO, j4, j5, eP, j6, j7, aN, j8, to, j9, ka int32
	var tp, eQ, tq, c6, tr, T, kb, kc, eR, U, c7, i, H, kd, ts, eS int32
	var tt, cn, ke, kf, tu, tv, tw, kg, at, tx, kh, ty, ki, tz, tA, c8 int32
	var eT, kj, kk, tB, bg, tC, co, tD, tE, eU, tF, tG, tH, au, tI, tJ int32
	var tK, tL, tM, eV, kl, km, kn, tN, cp, eW, ko, kp, eX, kq, tO, eY int32
	var tP, cq, kr, ks, tQ, tR, tS, eZ, e0, kt, e1, ku, tT, kv, bh, tU int32
	var kw, tV, kx, tW, tX, av, cr, ky, kz, tY, tZ, e2, e3, kA, kB, kC int32
	var kD, kE, bR, cs, kF, t0, t1, kG, s, kH, kI, kJ, kK, c9, t2, t3 int32
	var t4, t5, kL, kM, kN, da, kO, kP, t6, e4, t7, ct, kQ, kR, kS, t8 int32
	var t9, ua, e5, ub, kT, kU, db, e6, bS, kV, kW, kX, g, kY, kZ, uc int32
	var e7, ud, cu, k0, k1, ue, uf, ug, k2, aw, uh, k3, ui, k4, uj, uk int32
	var bT, k5, k6, k7, ul, um, un, k8, k9, la, lb, V, lc, bi, ld, le int32
	var uo, up, lf, lg, lh, dc, dd, e8, uq, li, e9, de, K, ax, L, ur int32
	var us, lj, ut, fa, lk, fb, ll, lm, fc, fd, ln, lo, uu, uv, uw, lp int32
	var lq, lr, ls, W, lt, lu, df, lv, lw, lx, ux, uy, ly, lz, lA, dg int32
	var lB, uz, lC, fe, N, dh, bj, bk, uA, uB, lD, uC, ff, lE, fg, lF int32
	var lG, fh, fi, lH, lI, uD, uE, uF, lJ, lK, uG, lL, lM, lN, di, lO int32
	var lP, lQ, uH, fj, uI, cv, lR, lS, uJ, uK, uL, lT, fk, bl, uM, lU int32
	var uN, lV, uO, uP, ac, lW, lX, lY, uQ, uR, bU, cw, lZ, l3, fl, fm int32
	var l4, l5, bm, dj, aO, dk, l6, bn, l7, l8, l9, ma, fn, cx, uS, fo int32
	var uT, fp, mb, mc, dl, j, bV, md, me, uU, uV, mf, mg, mh, dm, dn int32
	var fq, uW, mi, do, fr, O, bo, bp, uX, uY, mj, uZ, fs, mk, ft, ml int32
	var fu, mm, fv, mn, mo, u0, u1, u2, mp, mq, X, mr, ms, mt, u3, u4 int32
	var u5, mu, dp, u6, u7, cy, bW, u8, mv, u9, mw, va, vb, bq, fw, mx int32
	var my, fx, mz, mA, mB, vc, bX, vd, ve, vf, mC, mD, vg, mE, dq, mF int32
	var mG, fy, fz, ad, fA, mH, mI, vh, vi, vj, vk, mJ, mK, mL, mM, mN int32
	var mO, vl, mP, mQ, dr, mR, mS, mT, fB, br, cz, vm, fC, vn, fD, mU int32
	var mV, ds, mW, cA, cB, cC, dt, mX, du, dv, dw, mY, mZ, m0, m1, m2 int32
	var bs, dx, q, m3, m4, vo, vp, vq, vr, m5, m6, m7, m8, m9, vs, vt int32
	var bt, na, nb, cD, vu, fE, vv, vw, nc, nd, I, ae, af, fF, Y, ne int32
	var vx, vy, nf, ng, nh, dy, ni, vz, nj, nk, nl, cE, fG, r, dz, dA int32
	var nm, nn, no, bu, bv, bw, aP, ay, vA, vB, np, vC, fH, nq, fI, nr int32
	var fJ, ns, dB, fK, nt, vD, vE, vF, fL, nu, nv, nw, nx, ny, aQ, fM int32
	var nz, nA, nB, nC, vG, fN, vH, cF, nD, nE, vI, vJ, vK, nF, fO, nG int32
	var bx, vL, nH, vM, nI, vN, vO, Z, fP, nJ, nK, nL, vP, vQ, nM, nN int32
	var fQ, nO, nP, nQ, vR, az, nR, nS, nT, nU, nV, nW, vS, nX, bY, fR int32
	var by, nY, nZ, cG, vT, vU, bz, n0, n1, n2, n3, vV, fS, vW, cH, n4 int32
	var n5, vX, vY, vZ, n6, fT, n7, n8, bA, v0, n9, v1, oa, v2, v3, P int32
	var ob, oc, od, oe, v4, v5, aR, of, fU, og, oh, oi, fV, dC, dD, oj int32
	var ok, ol, om, on, v6, fW, v7, cI, oo, op, v8, v9, wa, oq, aA, wb int32
	var wc, dE, fX, or, os, ot, ou, cJ, ov, ow, ox, oy, ag, dF, oz, oA int32
	var oB, oC, oD, oE, wd, we, wf, wg, oF, oG, oH, oI, oJ, oK, fY, oL int32
	var oM, oN, oO, fZ, f0, f1, oP, oQ, oR, f2, f3, f4, f5, f6, f7, oS int32
	var oT, oU, aS, aT, aU, aV, aW, oV, oW, oX, oY, oZ, o0, o1, o2, bZ int32
	var f8, cK, cL, cM, bB, o3, o4, o5, o6, o7, o8, o9, aX, dG, dH, pa int32
	var pb, pc, bC, bD, bE, pd, pe, pf, pg, aB, f9, ga, gb, cN, cO, ph int32
	var pi, pj, pk, pl, ah, pm, aY, pn, po, pp, wh, wi, wj, wk, pq, bF int32
	var bG, bH, gc, gd, ge, gf, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, aC, gg, pr, ai, aj, ak, gh, ps, pt, pu, pv, pw, px, al, k int32
	var l, t, u, n, v, w, x, y, z, A, B, o, C, D, E, F int32
	var G, dT, py, pz, dU, pA, pB, dV, pC, pD, pE, pF, pG, pH, pI, pJ int32
	var pK, pL, pM, bI, aZ, a0, a1, a2, a3, a4, a5, a6, cP, a7, a8, a9 int32
	var ba, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int32
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc int32
	_, _, _, _ = qf, qA, qD, qM
	bJ = 0
	qd = m.G0
	b = qd - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	gi = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[138])))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[139])))
	if gj < 1 {
		goto aw
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	if qe != 12 {
		goto aw
	}
	gk = m.G1
	gl = gj + -1
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[139]))) = gl
	b0 = *(*int32)(unsafe.Add(a, uint32(gk+784916+gl<<2)+3216))
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b0))) = 0
	qf = m.Env.PyObject_Init(m, b0, cQ)
	a = m.M
	m.Env.PyObject_GC_Track(m, b0)
	a = m.M
	d = b0
cF:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gt {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gt + 1
cG:
	gu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gu + 1
cH:
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+84))
	gv = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[140])))
	dW = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[141])))
	qk = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, qj, dW, qk)
	a = m.M
	if b1 == 0 {
		goto cI
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gw + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	bb = b1
cK:
	qo = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[142])))
	qp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(qp)+72))
	if gA == 0 {
		goto cL
	}
	qq = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, bb, gz)
	a = m.M
	Q = qq
cM:
	bc = 1586
	if Q != 0 {
		goto cN
	}
	ai = 0
	aj = d
	ak = bc
b:
	gh = 0
	ps = gh
	pt = ai
	pu = aj
	pv = ak
	pw = gh
	px = gh
cO:
	al = 0
	k = ps
	l = pt
	t = pu
	u = pv
	n = pw
	v = al
	w = l0
	x = al
	y = l2
	z = al
	A = al
	B = al
	o = px
	C = al
	D = al
	E = al
	F = al
	G = al
a:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dT == 0 {
		goto y
	}
	py = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < py {
		goto y
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pz
	if pz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
y:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == 0 {
		goto z
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pA {
		goto z
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = pB
	if pB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
z:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dV == 0 {
		goto A
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pC {
		goto A
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pD
	if pD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
A:
	if o == 0 {
		goto B
	}
	pE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pE {
		goto B
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = pF
	if pF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if n == 0 {
		goto C
	}
	pG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pG {
		goto C
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pH
	if pH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if k == 0 {
		goto D
	}
	pI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pI {
		goto D
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pJ
	if pJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pK {
		goto E
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pL
	if pL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	pM = m.G1
	Fn3477(m, pM+38972, u, pM+1979)
	a = m.M
	bI = t
	aZ = v
	a0 = w
	a1 = x
	a2 = y
	a3 = z
	a4 = A
	a5 = B
	a6 = C
	cP = 0
	a7 = D
	a8 = E
	a9 = F
	ba = G
j:
	if aZ == 0 {
		goto F
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pN {
		goto F
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pO
	if pO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if a3 == 0 {
		goto G
	}
	pP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pP {
		goto G
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pQ
	if pQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if ba == 0 {
		goto H
	}
	pR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pR {
		goto H
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pS
	if pS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
H:
	if a9 == 0 {
		goto I
	}
	pT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pT {
		goto I
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pU
	if pU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if a8 == 0 {
		goto J
	}
	pV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pV {
		goto J
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pW
	if pW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pX {
		goto K
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = pY
	if pY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	if a4 == 0 {
		goto L
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pZ {
		goto L
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = p0
	if p0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
L:
	if a5 == 0 {
		goto M
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < p1 {
		goto M
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = p2
	if p2 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < p3 {
		goto N
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = p4
	if p4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	if a6 == 0 {
		goto O
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p5 {
		goto O
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p6
	if p6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	if a0 == 0 {
		goto P
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < p7 {
		goto P
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = p8
	if p8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
P:
	if a2 == 0 {
		goto Q
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < p9 {
		goto Q
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = qa
	if qa != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Q:
	qb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < qb {
		goto ax
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = qc
	if qc != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ax:
	m.G0 = b + 80
	return cP
aw:
	qg = *(*int32)(unsafe.Add(a, uint32(cQ)+152))
	gm = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, cQ, 0)
	a = m.M
	if gm != 0 {
		d = gm
		goto cF
	}
	gn = 0
	gp = 1571
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		ai = gn
		aj = gq
		ak = gp
		goto b
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	ai = gn
	aj = gs
	ak = gp
	goto b
cI:
	gx = m.Env.PyErr_Occurred(m)
	a = m.M
	if gx == 0 {
		goto ay
	}
	ql = m.G15
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_GivenExceptionMatches(m, gx, qm)
	a = m.M
	if qn != 0 {
		goto cP
	}
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gy
	ai = gy
	aj = d
	ak = 1586
	goto b
ay:
	dX = Fn3501(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX
	if dX != 0 {
		bb = dX
		goto cK
	}
	ai = 0
	aj = d
	ak = 1586
	goto b
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cL:
	qr = m.Env.PyObject_GetAttr(m, bb, gz)
	a = m.M
	Q = qr
	goto cM
cN:
	gB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gD {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gD + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	p = m.Env.PyObject_VectorcallMethod(m, qt, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	gE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gE < 1073741824 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
R:
	cR = 0
	if p == cR {
		ai = cR
		aj = d
		ak = bc
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qu = m.G21
	if gI == qu {
		goto cS
	}
	qv = m.G20
	if gI != qv {
		goto cT
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gJ != 2 {
		b2 = gJ
		goto aA
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gL {
		gM = gK
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gL + 1
	qw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gM = qw
cU:
	cS = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gN {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = gN + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	b4 = dZ
	b5 = cS
aB:
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	if gT <= 1073741823 {
		goto cW
	}
	b7 = b + 76
	e = b4
	c = b5
k:
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hd {
		goto aC
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = he
	if he != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	qN = m.G11
	if e == qN {
		goto aD
	}
	qO = m.G12
	if e == qO {
		goto aD
	}
	qP = m.G5
	if e != qP {
		goto cX
	}
aD:
	qQ = m.G11
	hh = base.B2i32(e == qQ)
cY:
	d5 = int32(uint32(qi)>>27) & 1
	if hh == 0 {
		goto cZ
	}
	d6 = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	if d6 != 0 {
		goto c0
	}
	aq = l2
	ar = 0
	as = 1588
c:
	jo = 0
	jp = aq
	jq = jo
	jr = ar
	js = as
	jt = jo
c1:
	aa = 0
	k = jq
	l = jr
	t = d
	u = js
	n = jt
	v = e
	w = c
	x = aa
	y = jp
	z = aa
	A = aa
	B = aa
	o = aa
	C = aa
	D = aa
	E = aa
	F = aa
	G = aa
	goto a
cR:
	dY = gE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY == 0 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gG = dY
c3:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gH
	if gH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto R
c2:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gF {
		goto R
	}
	gG = gF
	goto c3
S:
	pr = 0
	ps = pr
	pt = gg
	pu = d
	pv = bc
	pw = pr
	px = bK
	goto cO
aE:
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
	b7 = g9
	e = hb
	c = hc
	goto k
cW:
	g7 = gT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g7
	g8 = b + 76
	if g7 != 0 {
		b7 = g8
		e = b4
		c = b5
		goto k
	}
	g9 = g8
	ha = p
	hb = b4
	hc = b5
	goto aE
cT:
	gU = m.Env.PyObject_GetIter(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	if gU == 0 {
		ai = cR
		aj = d
		ak = bc
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto aF
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aF:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qE = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(qE)+112))
	bK = m.T0[d2].(func(*base.Module, int32) int32)(m, gX)
	a = m.M
	if bK == d1 {
		gY = d1
		goto c4
	}
	qF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = m.T0[d2].(func(*base.Module, int32) int32)(m, qF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	if b6 != 0 {
		goto c5
	}
	gY = 1
c4:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gZ {
		goto aG
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = g0
	if g0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aG:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	qG = Fn3691(m)
	a = m.M
	if qG == cU {
		goto c6
	}
	gg = cU
	goto S
c7:
	cT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < gR {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = gR + 1
c8:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	gS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gS {
		b4 = cT
		b5 = b3
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gS + 1
	b4 = cT
	b5 = b3
	goto aB
aA:
	if b2 < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	qx = m.G1
	qy = m.G38
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_Format(m, qz, qx+88972, b)
	a = m.M
	ai = cR
	aj = d
	ak = bc
	goto b
cS:
	gO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gO == 2 {
		goto c7
	}
	b2 = gO
	goto aA
c9:
	d0 = 0
	if b2 < d0 {
		ai = d0
		aj = d
		ak = bc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	gP = m.G1
	if b2 == 1 {
		goto da
	}
	gQ = 18628
db:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + gQ
	qB = m.G38
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_Format(m, qC, gP+37992, b+16)
	a = m.M
	ai = d0
	aj = d
	ak = bc
	goto b
da:
	gQ = 89434
	goto db
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	g5 = m.G1
	if bK != 0 {
		goto dc
	}
	g6 = 18628
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	qK = m.G38
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, g5+37992, b+32)
	a = m.M
	gg = cU
	goto S
c5:
	g1 = 0
	qH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qI = m.T0[d2].(func(*base.Module, int32) int32)(m, qH)
	a = m.M
	qJ = Fn3690(m, qI, 2)
	a = m.M
	if qJ < g1 {
		gg = g1
		goto S
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if !(g2 <= 1073741823) {
		b7 = b + 68
		e = bK
		c = b6
		goto k
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = g3
	g4 = b + 68
	if g3 == 0 {
		g9 = g4
		ha = d4
		hb = bK
		hc = b6
		goto aE
	}
	b7 = g4
	e = bK
	c = b6
	goto k
dc:
	g6 = 89434
	goto dd
l:
	aC = 0
	k = dN
	l = dO
	t = d
	u = dP
	n = dQ
	v = e
	w = c
	x = aC
	y = dR
	z = aC
	A = aC
	B = aC
	o = dS
	C = aC
	D = aC
	E = aC
	F = aC
	G = aC
	goto a
m:
	dN = dI
	dO = dJ
	dP = dK
	dQ = dL
	dR = dM
	dS = 0
	goto l
T:
	dI = gc
	dJ = gd
	dK = ge
	dL = 0
	dM = gf
	goto m
e:
	gc = 0
	gd = bF
	ge = bG
	gf = bH
	goto T
aH:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	wj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3479(m, b9, wh, wi, wj)
	a = m.M
	wk = m.G5
	pq = 0
	dN = pq
	dO = 0
	dP = po
	dQ = pq
	dR = wk
	dS = pp
	goto l
aI:
	po = pn
	pp = 0
	goto aH
aJ:
	aY = 0
	bI = d
	aZ = e
	a0 = c
	a1 = aY
	a2 = f
	a3 = aY
	a4 = aY
	a5 = aY
	a6 = 0
	cP = pm
	a7 = aY
	a8 = aY
	a9 = aY
	ba = aY
	goto j
aK:
	ah = 0
	k = pi
	l = pj
	t = d
	u = pk
	n = pl
	v = e
	w = c
	x = ah
	y = J
	z = ah
	A = ah
	B = ah
	o = ah
	C = ah
	D = ah
	E = ah
	F = ah
	G = ah
	goto a
g:
	ph = 0
	pi = ph
	pj = cN
	pk = cO
	pl = ph
	goto aK
U:
	pi = 0
	pj = f9
	pk = ga
	pl = gb
	goto aK
aL:
	kd = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[140])))
	eS = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[144])))
	tt = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, ts, eS, tt)
	a = m.M
	if cn == 0 {
		goto de
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ke {
		at = cn
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ke + 1
	at = cn
aM:
	tx = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[145])))
	ty = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if ki == 0 {
		goto df
	}
	tz = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, at, kh)
	a = m.M
	c8 = tz
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	eT = 1619
	if c8 != 0 {
		goto dh
	}
	bC = at
	bD = 0
	bE = eT
f:
	pd = bC
	pe = bD
	pf = bE
	pg = 0
di:
	aB = 0
	k = pd
	l = pe
	t = d
	u = pf
	n = pg
	v = e
	w = c
	x = aB
	y = i
	z = H
	A = aB
	B = aB
	o = aB
	C = aB
	D = aB
	E = aB
	F = aB
	G = aB
	goto a
h:
	sT = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[144])))
	aI = Fn3481(m, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	eC = 0
	bQ = 1613
	if aI == eC {
		cN = eC
		cO = bQ
		goto g
	}
	sV = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[145])))
	sW = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if jx == 0 {
		goto dj
	}
	sX = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aI, jw)
	a = m.M
	bf = sX
dk:
	if bf == 0 {
		cN = eC
		cO = bQ
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jy {
		goto aN
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jz
	if jz != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aN:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[146])))
	jA = Fn3483(m, bf, s0)
	a = m.M
	if jA < eD {
		f9 = eD
		ga = bQ
		gb = bf
		goto U
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jB {
		goto aO
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jC
	if jC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aO:
	if jA == 0 {
		goto aP
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[147])))
	aJ = Fn3481(m, s2)
	a = m.M
	if aJ == eE {
		cN = eE
		cO = bQ
		goto g
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	s4 = m.G28
	if s3 == s4 {
		goto dl
	}
	eH = 0
	cj = aJ
	jH = b + 48
	jI = -2147483646
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eH
	jJ = 0
	ab = Fn3502(m, cj, jH, jI, jJ)
	a = m.M
	Fn3459(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < jK {
		goto aQ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jL
	if jL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aQ:
	if ab != 0 {
		goto dn
	}
	cN = 0
	cO = bQ
	goto g
aR:
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	J = ju
	goto h
cX:
	hf = 0
	hg = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hf <= hg {
		hh = hg
		goto cY
	}
	aq = l2
	ar = hf
	as = 1587
	goto c
cZ:
	qT = m.G5
	if l2 != qT {
		f = l2
		goto n
	}
	hm = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[140])))
	d8 = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[141])))
	qV = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, qU, d8, qV)
	a = m.M
	if b8 == 0 {
		goto do
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hn {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hn + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b8
	bd = b8
dq:
	q1 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[148])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if hr == 0 {
		goto dr
	}
	q3 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, bd, hq)
	a = m.M
	am = q3
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	q5 = m.G5
	ea = 0
	cV = 1591
	if am == ea {
		bF = ea
		bG = cV
		bH = q5
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hs {
		goto aS
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ht
	if ht != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aS:
	q6 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[149])))
	q7 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	if hv == 0 {
		goto dt
	}
	q8 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, am, hu)
	a = m.M
	an = q8
du:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	ra = m.G5
	if an == 0 {
		bF = ea
		bG = cV
		bH = ra
		goto e
	}
	hw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hw {
		goto aT
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hx
	if hx != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	rb = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[150])))
	rc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(rc)+64))
	if hz == 0 {
		goto dv
	}
	rd = m.G1
	re = m.Env.Py_EnterRecursiveCall(m, rd+9520)
	a = m.M
	if re != 0 {
		goto aU
	}
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, an, hy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hA != 0 {
		ed = hA
		goto aV
	}
	rf = m.Env.PyErr_Occurred(m)
	a = m.M
	if rf != 0 {
		goto aU
	}
	rg = m.G1
	rh = m.G16
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	m.Env.PyErr_SetString(m, ri, rg+36487)
	a = m.M
aU:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hB
	rj = m.G5
	bF = hB
	bG = cV
	bH = rj
	goto e
c0:
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hi {
		d7 = d6
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hi + 1
	qR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d7 = qR
dw:
	qS = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(qS))) = e
	hj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hj {
		goto aW
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hk
	if hk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aW:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hl
	i = d7
	H = hl
	goto aL
n:
	r1 = m.G11
	if f == r1 {
		goto aX
	}
	r2 = m.G12
	if f == r2 {
		goto aX
	}
	r3 = m.G5
	if f != r3 {
		goto dx
	}
aX:
	r4 = m.G11
	h5 = base.B2i32(f == r4)
dy:
	if h5 != 0 {
		goto dz
	}
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		pm = h6
		goto aJ
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	pm = h8
	goto aJ
do:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto aY
	}
	qW = m.G15
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	qY = m.Env.PyErr_GivenExceptionMatches(m, ho, qX)
	a = m.M
	if qY != 0 {
		goto dA
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hp
	qZ = m.G5
	bF = hp
	bG = 1591
	bH = qZ
	goto e
aY:
	d9 = Fn3501(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	q0 = m.G5
	if d9 != 0 {
		bd = d9
		goto dq
	}
	bF = 0
	bG = 1591
	bH = q0
	goto e
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dr:
	q4 = m.Env.PyObject_GetAttr(m, bd, hq)
	a = m.M
	am = q4
	goto ds
dt:
	q9 = m.Env.PyObject_GetAttr(m, am, hu)
	a = m.M
	an = q9
	goto du
aV:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto aZ
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rl = m.G5
	hE = *(*int32)(unsafe.Add(a, uint32(rl)))
	if 1073741823 < hE {
		goto a0
	}
	rm = m.G5
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = hF
	if hF != 0 {
		goto a0
	}
	rn = m.G5
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ro = m.G5
	if ed != ro {
		f = ed
		goto n
	}
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3475(m, b9, b+64, b+60, b+56)
	a = m.M
	ee = 0
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[141])))
	aD = Fn3481(m, rq)
	a = m.M
	if aD == ee {
		en = ee
		goto a1
	}
	rr = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[151])))
	rs = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(rs)+72))
	if hH == 0 {
		goto dB
	}
	rt = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	ef = rt
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ef
	if ef != 0 {
		goto dD
	}
	en = aD
a1:
	bM = 0
	Fn3459(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	Fn3459(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	rG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, rG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	Fn3459(m, en)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b9)+88))
	if hU == bM {
		hV = ee
		goto dE
	}
	rH = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = rH
dE:
	rI = m.G38
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.G4
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = Fn3532(m, hV, rL, rJ)
	a = m.M
	if rM != 0 {
		goto dF
	}
	pn = 1594
	goto aI
dv:
	eb = 0
	ec = m.Env.PyObject_Call(m, an, hy, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ec
	rk = m.G5
	if ec == eb {
		bF = eb
		bG = cV
		bH = rk
		goto e
	}
	ed = ec
	goto aV
dB:
	ru = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	ef = ru
	goto dC
dD:
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto a2
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a2:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	rv = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	rw = m.G28
	if rv == rw {
		goto dG
	}
	cW = b + 48
	ca = 0
	cX = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hO = 0
	hP = Fn3502(m, rz, cW, cX, hO)
	a = m.M
	Fn3459(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hO
	el = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hQ {
		goto a3
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hR
	if hR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
a3:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	if hP == em {
		en = em
		goto a1
	}
	rA = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 1073741823 < hS {
		goto a4
	}
	rB = m.G5
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = hT
	if hT != 0 {
		goto a4
	}
	rC = m.G5
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
a4:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	rD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3459(m, rD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	rE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3459(m, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	rF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3459(m, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	f = hP
	goto n
dG:
	bL = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dH:
	hL = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hL {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hL + 1
dI:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eh
	ej = 2
	ek = b + 44
	hM = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hM {
		cW = ek
		ca = bL
		cX = ej
		goto V
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = hN
	if hN != 0 {
		cW = ek
		ca = bL
		cX = ej
		goto V
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	cW = ek
	ca = bL
	cX = ej
	goto V
dF:
	eo = m.G1
	Fn3477(m, eo+38972, 1594, eo+1979)
	a = m.M
	Fn3478(m, b9, b+72, b+68, b+76)
	a = m.M
	hW = 1597
	rN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[141])))
	aE = Fn3481(m, rN)
	a = m.M
	if aE == 0 {
		pn = hW
		goto aI
	}
	rO = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[153])))
	rP = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(rP)+72))
	if hY == 0 {
		goto dJ
	}
	rQ = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, aE, hX)
	a = m.M
	ep = rQ
dK:
	if ep == 0 {
		po = hW
		pp = aE
		goto aH
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto a5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	rS = m.G5
	h1 = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < h1 {
		goto a6
	}
	rT = m.G5
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = h2
	if h2 != 0 {
		goto a6
	}
	rU = m.G5
	m.Env.X_Py_Dealloc(m, rU)
	a = m.M
a6:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, rV)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eq
	rW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, rW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eq
	rX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, rX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eq
	rY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3479(m, b9, rY, rZ, r0)
	a = m.M
	f = ep
	goto n
dJ:
	rR = m.Env.PyObject_GetAttr(m, aE, hX)
	a = m.M
	ep = rR
	goto dK
dx:
	h3 = 0
	h4 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if h3 <= h4 {
		h5 = h4
		goto dy
	}
	aq = f
	ar = h3
	as = 1603
	goto c
dz:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	r5 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[141])))
	if d5 == cZ {
		goto dL
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[140])))
	r8 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, r7, c0, r8)
	a = m.M
	if cb == 0 {
		goto dM
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h9 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = h9 + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	be = cb
dO:
	st = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[154])))
	su = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(su)+72))
	if iD == 0 {
		goto dP
	}
	sv = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, be, iC)
	a = m.M
	ap = sv
dQ:
	iE = 1607
	if ap != 0 {
		goto dR
	}
	aq = f
	ar = 0
	as = iE
	goto c
dL:
	es = 1610
	aF = Fn3481(m, c0)
	a = m.M
	if aF == 0 {
		aq = f
		ar = cZ
		as = es
		goto c
	}
	sc = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[155])))
	sd = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	id = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if id == 0 {
		goto dS
	}
	se = m.T0[id].(func(*base.Module, int32, int32) int32)(m, aF, ic)
	a = m.M
	ao = se
dT:
	if ao != 0 {
		goto dU
	}
	jp = f
	jq = 0
	jr = cZ
	js = es
	jt = aF
	goto c1
dM:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto a7
	}
	r9 = m.G15
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	sb = m.Env.PyErr_GivenExceptionMatches(m, ia, sa)
	a = m.M
	if sb != 0 {
		goto dV
	}
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ib
	aq = f
	ar = ib
	as = 1607
	goto c
a7:
	er = Fn3501(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = er
	if er != 0 {
		be = er
		goto dO
	}
	aq = f
	ar = 0
	as = 1607
	goto c
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
dS:
	sf = m.Env.PyObject_GetAttr(m, aF, ic)
	a = m.M
	ao = sf
	goto dT
dU:
	ie = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ie {
		goto a8
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ig
	if ig != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a8:
	sg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	sh = m.G28
	if sg == sh {
		goto dW
	}
	il = b + 48
	cc = ao
	im = -2147483647
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	si = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = si
	ev = 0
	sj = Fn3502(m, cc, il, im, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev
	in = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < in {
		goto a9
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = io
	if io != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a9:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		aq = f
		ar = ev
		as = es
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		goto ba
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	if iq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < is {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = is + 1
dY:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[141])))
	cd = Fn3481(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	it = 1611
	if cd == 0 {
		goto bb
	}
	sn = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[156])))
	so = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(so)+72))
	if iv == 0 {
		goto dZ
	}
	sp = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, cd, iu)
	a = m.M
	bN = sp
d0:
	if bN == 0 {
		goto bb
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iw = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iw {
		goto bc
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ix
	if ix != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
bc:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	ce = m.Env.PyObject_VectorcallMethod(m, ss, b+44, int32(-2147483646), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ce
	Fn3459(m, R)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iy {
		goto bd
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iz
	if iz != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bd:
	if ce != 0 {
		goto d1
	}
	gc = ex
	gd = 0
	ge = it
	gf = R
	goto T
dW:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ih {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = ih + 1
d2:
	ii = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ii {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = ii + 1
d3:
	ij = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ij {
		goto be
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ik
	if ik != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	il = b + 44
	cc = eu
	im = 2
	goto dX
bb:
	gc = R
	gd = ir
	ge = it
	gf = R
	goto T
dZ:
	sq = m.Env.PyObject_GetAttr(m, cd, iu)
	a = m.M
	bN = sq
	goto d0
d1:
	iA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iA {
		J = ce
		goto h
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iB
	if iB != 0 {
		J = ce
		goto h
	}
	ju = ce
	jv = R
	goto aR
dP:
	sw = m.Env.PyObject_GetAttr(m, be, iC)
	a = m.M
	ap = sw
	goto dQ
dR:
	iF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iF {
		goto bf
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iG
	if iG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	sx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sy = m.G28
	if sx == sy {
		goto d4
	}
	cf = ap
	iL = b + 48
	iM = -2147483647
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	sz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sz
	iN = 0
	sA = Fn3502(m, cf, iL, iM, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sA
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c1 == iN {
		goto W
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < iO {
		goto W
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = iP
	if iP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
W:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iR {
		goto bg
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iS
	if iS != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bg:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		aq = f
		ar = iQ
		as = iE
		goto c
	}
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		goto bh
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	iV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iV {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iV + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bO = 1608
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[141])))
	aG = Fn3481(m, sC)
	a = m.M
	if aG != 0 {
		goto d7
	}
	dI = 0
	dJ = cg
	dK = bO
	dL = h
	dM = h
	goto m
d4:
	ey = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iH {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iH + 1
d8:
	iI = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iI {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = iI + 1
d9:
	iJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bi:
	cf = ez
	iL = b + 44
	iM = 2
	goto d5
d7:
	sD = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[154])))
	sE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if iX == 0 {
		goto ea
	}
	sF = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, aG, iW)
	a = m.M
	S = sF
eb:
	if S != 0 {
		goto ec
	}
	dN = 0
	dO = cg
	dP = bO
	dQ = h
	dR = h
	dS = aG
	goto l
ea:
	sG = m.Env.PyObject_GetAttr(m, aG, iW)
	a = m.M
	S = sG
	goto eb
ec:
	iY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[141])))
	aH = Fn3481(m, sI)
	a = m.M
	if aH == 0 {
		dI = S
		dJ = cg
		dK = bO
		dL = h
		dM = h
		goto m
	}
	sJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[156])))
	sK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if i1 == 0 {
		goto ed
	}
	sL = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, aH, i0)
	a = m.M
	bP = sL
ee:
	if bP != 0 {
		goto ef
	}
	dN = S
	dO = cg
	dP = bO
	dQ = h
	dR = h
	dS = aH
	goto l
ed:
	sM = m.Env.PyObject_GetAttr(m, aH, i0)
	a = m.M
	bP = sM
	goto ee
ef:
	i2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i2 {
		goto bk
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i3
	if i3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	sN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	sO = m.G28
	if sN == sO {
		goto eg
	}
	i8 = -2147483647
	ch = S
	i9 = 0
	ja = b + 48
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	jb = 0
	sP = Fn3502(m, ch, ja, i8, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sP
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3459(m, sQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jc {
		goto bl
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jd
	if jd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bl:
	je = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < je {
		goto bm
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jf
	if jf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bm:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if jg != 0 {
		goto ei
	}
	jh = 0
	dI = jh
	dJ = jh
	dK = bO
	dL = h
	dM = h
	goto m
eg:
	c2 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c2
	eA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	i4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < i4 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = i4 + 1
ej:
	i5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i5 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i5 + 1
ek:
	i6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < i6 {
		goto bn
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = i7
	if i7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	i8 = 2
	ch = eA
	i9 = c2
	ja = b + 44
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	ji = 0
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[143])))
	ci = m.Env.PyObject_VectorcallMethod(m, sS, b+44, int32(-2147483646), ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	Fn3459(m, h)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jj {
		goto bo
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = jk
	if jk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bo:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	if ci == jl {
		bF = ji
		bG = bO
		bH = h
		goto e
	}
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		J = ci
		goto h
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jn
	if jn == 0 {
		ju = ci
		jv = h
		goto aR
	}
	J = ci
	goto h
dj:
	sY = m.Env.PyObject_GetAttr(m, aI, jw)
	a = m.M
	bf = sY
	goto dk
o:
	i = J
	H = c7
	goto aL
aP:
	c7 = 0
	goto o
dl:
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jD {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jD + 1
el:
	jE = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < jE {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = jE + 1
em:
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jF {
		goto bp
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jG
	if jG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bp:
	eH = eG
	cj = eF
	jH = b + 44
	jI = 3
	goto dm
dn:
	s5 = m.G11
	if ab == s5 {
		goto bq
	}
	s6 = m.G12
	if ab == s6 {
		goto bq
	}
	s7 = m.G5
	if ab != s7 {
		goto en
	}
bq:
	s8 = m.G11
	jO = base.B2i32(ab == s8)
eo:
	jP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jP {
		goto br
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jQ
	if jQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
br:
	if jO == 0 {
		goto aP
	}
	ck = 0
	jR = 1614
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[141])))
	aK = Fn3481(m, ta)
	a = m.M
	if aK == ck {
		cN = ck
		cO = jR
		goto g
	}
	tb = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[157])))
	tc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(tc)+72))
	if jT == 0 {
		goto ep
	}
	td = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aK, jS)
	a = m.M
	aL = td
eq:
	if aL == 0 {
		f9 = ck
		ga = jR
		gb = aK
		goto U
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jU {
		goto bs
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jV
	if jV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bs:
	if d5 != 0 {
		goto er
	}
	aN = aL
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	j8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j8 {
		j9 = J
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j8 + 1
	to = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j9 = to
es:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	ka = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tp
	eQ = 0
	tq = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[159])))
	c6 = m.Env.PyObject_VectorcallMethod(m, tq, b+44, int32(-2147483645), eQ)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	if c6 != 0 {
		goto et
	}
	T = 0
	k = T
	l = eQ
	t = d
	u = 1617
	n = T
	v = e
	w = c
	x = T
	y = J
	z = aN
	A = T
	B = T
	o = T
	C = T
	D = T
	E = T
	F = T
	G = T
	goto a
en:
	jM = 0
	jN = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if jN < jM {
		f9 = jM
		ga = bQ
		gb = ab
		goto U
	}
	jO = jN
	goto eo
ep:
	te = m.Env.PyObject_GetAttr(m, aK, jS)
	a = m.M
	aL = te
	goto eq
Y:
	U = 0
	k = U
	l = eR
	t = d
	u = 1616
	n = U
	v = e
	w = c
	x = U
	y = J
	z = aL
	A = U
	B = U
	o = U
	C = U
	D = U
	E = U
	F = U
	G = U
	goto a
er:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[141])))
	aM = Fn3481(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	if aM == 0 {
		eR = ck
		goto Y
	}
	th = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[154])))
	ti = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if jX == 0 {
		goto eu
	}
	tj = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, aM, jW)
	a = m.M
	eI = tj
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eI
	if eI == 0 {
		eR = ck
		goto Y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jY {
		goto bt
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jZ
	if jZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tl = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	tm = m.G28
	if tl == tm {
		goto ew
	}
	cm = 0
	c3 = b + 48
	c4 = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	tn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c5 = Fn3502(m, tn, c3, c4, 0)
	a = m.M
	Fn3459(m, cm)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	j4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < j4 {
		goto bu
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = j5
	if j5 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bu:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eP
	if c5 == eP {
		eR = eP
		goto Y
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j6 {
		aN = c5
		goto X
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j7
	if j7 != 0 {
		aN = c5
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aN = c5
	goto X
eu:
	tk = m.Env.PyObject_GetAttr(m, aM, jW)
	a = m.M
	eI = tk
	goto ev
ew:
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = j0 + 1
ex:
	j1 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < j1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = j1 + 1
ey:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK
	eM = 2
	eN = b + 44
	j2 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < j2 {
		cm = cl
		c3 = eN
		c4 = eM
		goto Z
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = j3
	if j3 != 0 {
		cm = cl
		c3 = eN
		c4 = eM
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	cm = cl
	c3 = eN
	c4 = eM
	goto Z
et:
	kb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kb {
		c7 = aN
		goto o
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kc
	if kc != 0 {
		c7 = aN
		goto o
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	c7 = aN
	goto o
bv:
	pc = 0
	bC = pc
	bD = pc
	bE = 1619
	goto f
de:
	kf = m.Env.PyErr_Occurred(m)
	a = m.M
	if kf == 0 {
		goto ez
	}
	tu = m.G15
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_GivenExceptionMatches(m, kf, tv)
	a = m.M
	if tw == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ez:
	kg = Fn3501(m, eS)
	a = m.M
	if kg == 0 {
		goto bv
	}
	at = kg
	goto aM
df:
	tA = m.Env.PyObject_GetAttr(m, at, kh)
	a = m.M
	c8 = tA
	goto dg
dh:
	kj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kj {
		bg = c8
		goto eA
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kk
	if kk != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
eB:
	tB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bg = tB
eA:
	tC = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[146])))
	tD = m.G5
	if co != tD {
		goto eC
	}
	tE = m.G5
	if bg != tE {
		goto p
	}
	cp = 1
q:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ko = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < ko {
		goto bw
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = kp
	if kp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bw:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	if cp == eX {
		goto eD
	}
	kq = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[140])))
	eY = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[141])))
	tP = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, tO, eY, tP)
	a = m.M
	if cq == 0 {
		goto eE
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kr {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kr + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	bh = cq
eG:
	tU = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[160])))
	tV = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(tV)+72))
	if kx == 0 {
		goto eH
	}
	tW = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, bh, kw)
	a = m.M
	av = tW
eI:
	cr = 1621
	if av == 0 {
		pa = cr
		goto bx
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ky {
		goto by
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kz
	if kz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	tY = *(*int32)(unsafe.Add(a, uint32(av)+4))
	tZ = m.G28
	if tY == tZ {
		goto eJ
	}
	kE = b + 48
	bR = 0
	cs = av
	kF = -2147483647
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t1
	kG = 0
	s = Fn3502(m, cs, kE, kF, kG)
	a = m.M
	if bR == kG {
		goto aa
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto aa
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aa:
	kJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kJ {
		goto bz
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kK
	if kK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bz:
	c9 = 0
	if s == c9 {
		dG = c9
		dH = cr
		goto r
	}
	t2 = m.G11
	if s == t2 {
		goto bA
	}
	t3 = m.G12
	if s == t3 {
		goto bA
	}
	t4 = m.G5
	if s != t4 {
		goto eL
	}
bA:
	t5 = m.G11
	kN = base.B2i32(s == t5)
eM:
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if kN != 0 {
		goto eN
	}
	if 1073741823 < da {
		goto bB
	}
	kO = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kO
	if kO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bB:
	kP = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[140])))
	e4 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[162])))
	t7 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, t6, e4, t7)
	a = m.M
	if ct == 0 {
		goto eO
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kQ {
		bS = ct
		goto bC
	}
	kR = kQ + 1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kR
	db = ct
	e6 = kR
eP:
	if 1073741823 < e6 {
		bS = db
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = e6 + 1
	bS = db
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	kV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kV {
		goto s
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kW
	if kW != 0 {
		goto s
	}
	kX = bS
eQ:
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kY {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kY + 1
eR:
	kZ = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[140])))
	e7 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[141])))
	ud = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, uc, e7, ud)
	a = m.M
	if cu == 0 {
		goto eS
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k0 {
		aw = cu
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = k0 + 1
	aw = cu
bD:
	uh = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[156])))
	ui = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(ui)+72))
	if k4 == 0 {
		goto eT
	}
	uj = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, aw, k3)
	a = m.M
	bT = uj
eU:
	k5 = 1622
	if bT != 0 {
		goto eV
	}
	o6 = g
	o7 = aw
	o8 = k5
	o9 = 0
eW:
	aX = 0
	k = o6
	l = o7
	t = d
	u = o8
	n = o9
	v = e
	w = c
	x = aX
	y = i
	z = H
	A = aX
	B = aX
	o = aX
	C = aX
	D = aX
	E = aX
	F = aX
	G = g
	goto a
bx:
	pb = 0
	bC = pb
	bD = pb
	bE = pa
	goto f
r:
	bC = 0
	bD = dG
	bE = dH
	goto f
eX:
	tN = m.Env.PyUnicode_Equal(m, bg, co)
	a = m.M
	cp = base.B2i32(tN != 0)
	goto q
p:
	au = m.Env.PyObject_RichCompare(m, bg, co, int32(2))
	a = m.M
	if au == 0 {
		pa = eT
		goto bx
	}
	tI = m.G11
	if au == tI {
		goto bE
	}
	tJ = m.G12
	if au == tJ {
		goto bE
	}
	tK = m.G5
	if au != tK {
		goto eY
	}
bE:
	tL = m.G11
	eV = base.B2i32(au == tL)
eZ:
	kl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kl {
		goto bF
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = km
	if km != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bF:
	kn = 0
	if kn <= eV {
		cp = eV
		goto q
	}
	dG = kn
	dH = eT
	goto r
eC:
	eU = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	tF = m.G27
	if eU == tF {
		goto p
	}
	tG = m.G26
	if eU != tG {
		goto e0
	}
	if bg != co {
		goto p
	}
	cp = 1
	goto q
e0:
	tH = m.G10
	if eU != tH {
		goto p
	}
	if bg != co {
		goto eX
	}
	cp = 1
	goto q
eY:
	tM = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	eV = tM
	goto eZ
bG:
	o6 = o3
	o7 = o4
	o8 = o5
	o9 = 0
	goto eW
bH:
	o3 = g
	o4 = 0
	o5 = 1622
	goto bG
i:
	Fn3459(m, cM)
	a = m.M
	bB = 0
	k = cK
	l = bi
	t = d
	u = 1623
	n = cL
	v = e
	w = c
	x = bB
	y = i
	z = H
	A = bB
	B = bB
	o = bB
	C = bB
	D = bB
	E = bB
	F = V
	G = g
	goto a
ab:
	cK = f8
	cL = K
	cM = q
	goto i
bI:
	bZ = 0
	k = oW
	l = oX
	t = d
	u = oY
	n = oZ
	v = e
	w = c
	x = bZ
	y = i
	z = H
	A = bZ
	B = bZ
	o = bZ
	C = bZ
	D = bZ
	E = o0
	F = o1
	G = o2
	goto a
d:
	oV = 0
	oW = oV
	oX = aS
	oY = aT
	oZ = oV
	o0 = aU
	o1 = aV
	o2 = aW
	goto bI
ac:
	fF = 0
	Y = m.Env.PySet_New(m, fF)
	a = m.M
	if Y != 0 {
		goto e1
	}
	aS = fF
	aT = 1642
	aU = I
	aV = ae
	aW = af
	goto d
eD:
	e1 = m.Env.PyList_New(m, int32(1))
	a = m.M
	if e1 != 0 {
		goto e2
	}
	bC = 0
	bD = eX
	bE = 1640
	goto f
eE:
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto bJ
	}
	tQ = m.G15
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)))
	tS = m.Env.PyErr_GivenExceptionMatches(m, ks, tR)
	a = m.M
	if tS != 0 {
		goto e3
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eZ
	bC = eZ
	bD = eZ
	bE = 1621
	goto f
bJ:
	e0 = Fn3501(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	if e0 != 0 {
		bh = e0
		goto eG
	}
	kt = 0
	bC = kt
	bD = kt
	bE = 1621
	goto f
e3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
e2:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ku {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ku + 1
e4:
	tT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(tT))) = c
	kv = 0
	I = e1
	ae = kv
	af = kv
	goto ac
eH:
	tX = m.Env.PyObject_GetAttr(m, bh, kw)
	a = m.M
	av = tX
	goto eI
eJ:
	e2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kA + 1
e5:
	kB = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kB {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = kB + 1
e6:
	kC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kC {
		goto bK
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kD
	if kD != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bK:
	kE = b + 44
	bR = e3
	cs = e2
	kF = 2
	goto eK
eL:
	kL = 0
	kM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if kL <= kM {
		kN = kM
		goto eM
	}
	pd = s
	pe = 0
	pf = cr
	pg = kL
	goto di
eN:
	if 1073741823 < da {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = da + 1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	kT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kT {
		goto s
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kU
	if kU != 0 {
		goto s
	}
	kX = s
	goto eQ
eO:
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS == 0 {
		goto e8
	}
	t8 = m.G15
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_GivenExceptionMatches(m, kS, t9)
	a = m.M
	if ua == 0 {
		dG = c9
		dH = cr
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	e5 = Fn3501(m, e4)
	a = m.M
	if e5 == 0 {
		dG = c9
		dH = cr
		goto r
	}
	ub = *(*int32)(unsafe.Add(a, uint32(e5)))
	db = e5
	e6 = ub
	goto eP
eS:
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto e9
	}
	ue = m.G15
	uf = *(*int32)(unsafe.Add(a, uint32(ue)))
	ug = m.Env.PyErr_GivenExceptionMatches(m, k1, uf)
	a = m.M
	if ug == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e9:
	k2 = Fn3501(m, e7)
	a = m.M
	if k2 == 0 {
		goto bH
	}
	aw = k2
	goto bD
eT:
	uk = m.Env.PyObject_GetAttr(m, aw, k3)
	a = m.M
	bT = uk
	goto eU
eV:
	k6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < k6 {
		goto bL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	ul = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	un = m.Env.PyObject_VectorcallMethod(m, um, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = un
	k8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k8 {
		goto bM
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k9
	if k9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bM:
	la = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < la {
		goto bN
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lb
	if lb != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bN:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		lc = 0
		o3 = lc
		o4 = lc
		o5 = k5
		goto bG
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	ld = m.Env.PyList_New(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ld
	if ld == bi {
		cK = bi
		cL = bi
		cM = bi
		goto i
	}
	le = *(*int32)(unsafe.Add(a, uint32(V)+4))
	uo = m.G20
	if le == uo {
		goto fa
	}
	up = m.G21
	if le != up {
		goto fb
	}
fa:
	lf = 0
	lg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lg {
		e9 = lf
		de = lf
		K = V
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = lg + 1
	lh = 0
	e9 = lh
	de = lh
	K = V
bO:
	ax = e9
	L = 0
ad:
	if de != 0 {
		goto fc
	}
	ur = *(*int32)(unsafe.Add(a, uint32(K)+4))
	us = m.G20
	lj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ur != us {
		goto fd
	}
	if lj <= ax {
		goto t
	}
	ut = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(ut+ax<<2)))
	lk = *(*int32)(unsafe.Add(a, uint32(fa)))
	if lk < 1073741824 {
		lm = lk
		fc = fa
		goto bP
	}
	fd = fa
bQ:
	dx = ax + 1
	q = fd
fe:
	if L == 0 {
		goto ae
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m3 {
		goto ae
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m4
	if m4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	vo = m.G11
	if q == vo {
		goto bR
	}
	vp = m.G12
	if q == vp {
		goto bR
	}
	vq = m.G5
	if q != vq {
		goto ff
	}
bR:
	vr = m.G11
	m7 = base.B2i32(q == vr)
fg:
	if m7 == 0 {
		ax = dx
		L = q
		goto ad
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < m8 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = m8 + 1
fh:
	m9 = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vs
	vt = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	bt = m.Env.PyObject_VectorcallMethod(m, vt, b+44, int32(-2147483646), int32(0))
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < na {
		goto bS
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nb
	if nb != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bS:
	if bt != 0 {
		goto fi
	}
	f8 = 0
	goto ab
fb:
	dc = 0
	dd = m.Env.PyObject_GetIter(m, V)
	a = m.M
	if dd == dc {
		cK = dc
		cL = dc
		cM = dc
		goto i
	}
	e8 = 0
	uq = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	li = *(*int32)(unsafe.Add(a, uint32(uq)+112))
	if li == e8 {
		cK = e8
		cL = dd
		cM = e8
		goto i
	}
	e9 = -1
	de = li
	K = dd
	goto bO
t:
	lp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lp {
		goto bT
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lq
	if lq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bT:
	if L == 0 {
		goto af
	}
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lr {
		goto af
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ls
	if ls != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lt {
		goto bU
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lu
	if lu != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bU:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	if d5 == df {
		j = W
		goto bV
	}
	lv = 0
	lw = m.Env.PyList_New(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lw
	if lw == lv {
		goto bW
	}
	lx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ux = m.G20
	if lx == ux {
		goto fj
	}
	uy = m.G21
	if lx != uy {
		goto fk
	}
fj:
	ly = 0
	lz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lz {
		fe = ly
		N = W
		dh = ly
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = lz + 1
	lA = 0
	fe = lA
	N = W
	dh = lA
bX:
	bj = fe
	bk = 0
fl:
	if dh != 0 {
		goto fm
	}
	uA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uB = m.G20
	lD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uA != uB {
		goto fn
	}
	if lD <= bj {
		goto u
	}
	uC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(uC+bj<<2)))
	lE = *(*int32)(unsafe.Add(a, uint32(ff)))
	if lE < 1073741824 {
		lG = lE
		fh = ff
		goto bY
	}
	fi = ff
bZ:
	lN = bj + 1
	di = fi
fo:
	if bk == 0 {
		goto ag
	}
	lO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lO {
		goto ag
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lP
	if lP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	lQ = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[140])))
	fj = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[141])))
	uI = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, uH, fj, uI)
	a = m.M
	if cv == 0 {
		goto fp
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lR {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lR + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	bl = cv
fr:
	uM = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[154])))
	uN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(uN)+72))
	if lV == 0 {
		goto fs
	}
	uO = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, bl, lU)
	a = m.M
	ac = uO
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	if ac == 0 {
		goto b0
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lW {
		goto b1
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lX
	if lX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b1:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lY
	uQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	uR = m.G28
	if uQ == uR {
		goto fu
	}
	bm = ac
	dj = b + 48
	aO = lY
	dk = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	l6 = 0
	bn = Fn3502(m, bm, dj, dk, l6)
	a = m.M
	if aO == l6 {
		goto ai
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l7 {
		goto ai
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l8
	if l8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	l9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < l9 {
		goto b2
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ma
	if ma != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b2:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	if bn == fn {
		dt = fn
		goto aj
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	uS = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	fo = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if uS <= fo {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = fo + 1
	uT = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	*(*int32)(unsafe.Add(a, uint32(uT+fo<<2))) = bn
	dl = 0
ak:
	if dl == 0 {
		bj = lN
		bk = di
		goto fl
	}
	dt = bn
aj:
	du = dt
	dv = di
	dw = N
al:
	Fn3459(m, dv)
	a = m.M
	mY = du
	mZ = 0
	m0 = 1626
	m1 = dw
	m2 = W
fw:
	bs = 0
	k = mY
	l = mZ
	t = d
	u = m0
	n = m1
	v = e
	w = c
	x = bs
	y = i
	z = H
	A = bs
	B = bs
	o = bs
	C = bs
	D = bs
	E = bs
	F = m2
	G = g
	goto a
fc:
	ln = m.T0[de].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ln != 0 {
		dx = ax
		q = ln
		goto fe
	}
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto t
	}
	uu = m.G37
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	uw = Fn3521(m, lo, uv)
	a = m.M
	if uw != 0 {
		goto fx
	}
	cK = 0
	cL = K
	cM = L
	goto i
bP:
	*(*int32)(unsafe.Add(a, uint32(fc))) = lm + 1
	fd = fc
	goto bQ
fd:
	if lj <= ax {
		goto t
	}
	fb = *(*int32)(unsafe.Add(a, uint32(K+16+ax<<2)))
	ll = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ll {
		fd = fb
		goto bQ
	}
	lm = ll
	fc = fb
	goto bP
fx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
bW:
	mX = 0
	du = df
	dv = mX
	dw = mX
	goto al
b0:
	dt = 0
	goto aj
bV:
	bV = 0
	md = m.Env.PyList_New(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = md
	if md == bV {
		cA = bV
		cB = bV
		cC = bV
		goto v
	}
	me = *(*int32)(unsafe.Add(a, uint32(j)+4))
	uU = m.G20
	if me == uU {
		goto fy
	}
	uV = m.G21
	if me != uV {
		goto fz
	}
fy:
	mf = 0
	mg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mg {
		do = mf
		fr = mf
		O = j
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = mg + 1
	mh = 0
	do = mh
	fr = mh
	O = j
b3:
	bo = 0
	bp = fr
fA:
	if do != 0 {
		goto fB
	}
	uX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	uY = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uX != uY {
		goto fC
	}
	if mj <= bp {
		goto w
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(uZ+bp<<2)))
	mk = *(*int32)(unsafe.Add(a, uint32(fs)))
	if mk < 1073741824 {
		fu = fs
		mm = mk
		goto b4
	}
	fv = fs
b5:
	dr = fv
	mR = bp + 1
fD:
	if bo == 0 {
		goto am
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mS {
		goto am
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mT
	if mT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
am:
	fB = 0
	br = Fn3640(m, c, dr, fB)
	a = m.M
	if br == fB {
		mW = fB
		goto fE
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vm = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if vm <= fC {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = fC + 1
	vn = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+fC<<2))) = br
	ds = 0
an:
	if ds == 0 {
		bo = dr
		bp = mR
		goto fA
	}
	mW = br
fE:
	cA = mW
	cB = O
	cC = dr
v:
	Fn3459(m, cC)
	a = m.M
	mY = cA
	mZ = bV
	m0 = 1628
	m1 = cB
	m2 = j
	goto fw
fk:
	dg = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if dg == 0 {
		goto bW
	}
	lB = 0
	uz = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(uz)+112))
	if lC == lB {
		du = df
		dv = lB
		dw = dg
		goto al
	}
	fe = -1
	N = dg
	dh = lC
	goto bX
u:
	lJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lJ {
		goto b6
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lK
	if lK != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b6:
	Fn3459(m, bk)
	a = m.M
	uG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lL {
		goto b7
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lM
	if lM != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j = uG
	goto bV
fm:
	lH = m.T0[dh].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if lH != 0 {
		lN = bj
		di = lH
		goto fo
	}
	lI = m.Env.PyErr_Occurred(m)
	a = m.M
	if lI == 0 {
		goto u
	}
	uD = m.G37
	uE = *(*int32)(unsafe.Add(a, uint32(uD)))
	uF = Fn3521(m, lI, uE)
	a = m.M
	if uF != 0 {
		goto fG
	}
	du = 0
	dv = bk
	dw = N
	goto al
bY:
	*(*int32)(unsafe.Add(a, uint32(fh))) = lG + 1
	fi = fh
	goto bZ
fn:
	if lD <= bj {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N+16+bj<<2)))
	lF = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < lF {
		fi = fg
		goto bZ
	}
	lG = lF
	fh = fg
	goto bY
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
fp:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto b8
	}
	uJ = m.G15
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)))
	uL = m.Env.PyErr_GivenExceptionMatches(m, lS, uK)
	a = m.M
	if uL != 0 {
		goto fH
	}
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lT
	dt = lT
	goto aj
b8:
	fk = Fn3501(m, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fk
	if fk == 0 {
		goto b0
	}
	bl = fk
	goto fr
fH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
fs:
	uP = m.Env.PyObject_GetAttr(m, bl, lU)
	a = m.M
	ac = uP
	goto ft
fu:
	bU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lZ {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = lZ + 1
fI:
	l3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < l3 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = l3 + 1
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	fl = 2
	fm = b + 44
	l4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l4 {
		bm = bU
		dj = fm
		aO = cw
		dk = fl
		goto ah
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = l5
	if l5 != 0 {
		bm = bU
		dj = fm
		aO = cw
		dk = fl
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	bm = bU
	dj = fm
	aO = cw
	dk = fl
	goto ah
fv:
	fp = m.Env.PyList_Append(m, cx, bn)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mb {
		dl = fp
		goto ak
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mc
	if mc != 0 {
		dl = fp
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	dl = fp
	goto ak
fz:
	dm = 0
	dn = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if dn == dm {
		cA = dm
		cB = dm
		cC = dm
		goto v
	}
	fq = 0
	uW = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(uW)+112))
	if mi == fq {
		cA = fq
		cB = dn
		cC = fq
		goto v
	}
	do = mi
	fr = -1
	O = dn
	goto b3
w:
	mp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mp {
		goto b9
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mq
	if mq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b9:
	Fn3459(m, bo)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ms {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ms + 1
fK:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[165])))
	u5 = m.Env.PyObject_VectorcallMethod(m, u4, b+44, int32(-2147483647), mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u5
	Fn3459(m, c)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if mu != 0 {
		goto fL
	}
	aS = mr
	aT = 1634
	aU = X
	aV = j
	aW = g
	goto d
fB:
	mn = m.T0[do].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if mn != 0 {
		dr = mn
		mR = bp
		goto fD
	}
	mo = m.Env.PyErr_Occurred(m)
	a = m.M
	if mo == 0 {
		goto w
	}
	u0 = m.G37
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = Fn3521(m, mo, u1)
	a = m.M
	if u2 != 0 {
		goto fM
	}
	cA = 0
	cB = O
	cC = bo
	goto v
b4:
	*(*int32)(unsafe.Add(a, uint32(fu))) = mm + 1
	fv = fu
	goto b5
fC:
	if mj <= bp {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(O+16+bp<<2)))
	ml = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ml {
		fv = ft
		goto b5
	}
	fu = ft
	mm = ml
	goto b4
fM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
fL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mu
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dp
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[141])))
	cy = Fn3481(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	bW = 1635
	if cy == dp {
		aS = dp
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	u8 = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[166])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if mw == 0 {
		goto fN
	}
	va = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, cy, mv)
	a = m.M
	bq = va
fO:
	if bq == 0 {
		aS = dp
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mx {
		goto ca
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = my
	if my != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ca:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fx
	mz = Fn3686(m, l1, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	if mz == fx {
		mP = fx
		mQ = bq
		goto cb
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mA {
		goto cc
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mB
	if mB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cc:
	vc = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if vc == bX {
		goto cd
	}
	vd = m.G12
	if bX == vd {
		goto cd
	}
	ve = m.G5
	if bX != ve {
		goto fP
	}
cd:
	vf = m.G11
	mE = base.B2i32(bX != vf)
	dq = bX
fQ:
	mF = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mF {
		goto ce
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mG
	if mG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ce:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fy
	if mE != 0 {
		goto fR
	}
	fz = Fn3755(m, d, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	if fz == 0 {
		aS = fy
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	ad = Fn3756(m, fz)
	a = m.M
	if ad == 0 {
		aS = fy
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mH = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mH {
		goto cf
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = mI
	if mI != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vh = m.G11
	if ad == vh {
		goto cg
	}
	vi = m.G12
	if ad == vi {
		goto cg
	}
	vj = m.G5
	if ad != vj {
		goto fS
	}
cg:
	vk = m.G11
	mL = base.B2i32(ad == vk)
fT:
	mM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mM {
		goto ch
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mN
	if mN != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ch:
	if mL == 0 {
		I = X
		ae = j
		af = g
		goto ac
	}
fR:
	mO = 0
	vl = m.Env.PyList_Insert(m, X, mO, c)
	a = m.M
	if vl != -1 {
		I = X
		ae = j
		af = g
		goto ac
	}
	aS = mO
	aT = 1636
	aU = X
	aV = j
	aW = g
	goto d
fN:
	vb = m.Env.PyObject_GetAttr(m, cy, mv)
	a = m.M
	bq = vb
	goto fO
cb:
	oW = 0
	oX = mP
	oY = bW
	oZ = mQ
	o0 = X
	o1 = j
	o2 = g
	goto bI
fP:
	mC = 0
	mD = m.Env.PyObject_IsTrue(m, bX)
	a = m.M
	if mD < mC {
		aS = mC
		aT = bW
		aU = X
		aV = j
		aW = g
		goto d
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mE = base.B2i32(mD == 0)
	dq = vg
	goto fQ
fS:
	mJ = 0
	mK = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if mK < mJ {
		mP = mJ
		mQ = ad
		goto cb
	}
	mL = mK
	goto fT
fF:
	fD = m.Env.PyList_Append(m, cz, br)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mU {
		ds = fD
		goto an
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mV
	if mV != 0 {
		ds = fD
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ds = fD
	goto an
ff:
	m5 = 0
	m6 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if m6 < m5 {
		f8 = m5
		goto ab
	}
	m7 = m6
	goto fg
fi:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vu = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if !(vu <= fE) {
		*(*int32)(unsafe.Add(a, uint32(cD)+8)) = fE + 1
		vv = *(*int32)(unsafe.Add(a, uint32(cD)+12))
		*(*int32)(unsafe.Add(a, uint32(vv+fE<<2))) = bt
		ax = dx
		L = q
		goto ad
	}
	vw = m.Env.PyList_Append(m, cD, bt)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nc {
		goto ci
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nd
	if nd != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ci:
	if vw == 0 {
		ax = dx
		L = q
		goto ad
	}
	f8 = bt
	goto ab
e1:
	ne = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vx = m.G20
	if ne == vx {
		goto fU
	}
	vy = m.G21
	if ne != vy {
		goto fV
	}
fU:
	nf = 0
	ng = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ng {
		fG = nf
		r = i
		dz = nf
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ng + 1
	nh = 0
	fG = nh
	r = i
	dz = nh
cj:
	dA = 0
	nm = dA
	nn = fG
	no = dA
	bu = dA
	bv = dA
fW:
	bw = nn
	aP = nm
	ay = no
fX:
	if dz != 0 {
		goto fY
	}
	vA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	vB = m.G20
	np = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if vA != vB {
		goto fZ
	}
	if np <= bw {
		goto x
	}
	vC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(vC+bw<<2)))
	nq = *(*int32)(unsafe.Add(a, uint32(fH)))
	if nq < 1073741824 {
		fJ = fH
		ns = nq
		goto ck
	}
	dB = fH
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	aQ = dB
	fM = bw + 1
f0:
	if aP == 0 {
		goto ao
	}
	nz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nz {
		goto ao
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nA
	if nA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nB
	nC = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[140])))
	fN = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[141])))
	vH = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, vG, fN, vH)
	a = m.M
	if cF == nB {
		goto f1
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < nD {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = nD + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	bx = cF
f3:
	vL = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[142])))
	vM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(vM)+72))
	if nI == 0 {
		goto f4
	}
	vN = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, bx, nH)
	a = m.M
	Z = vN
f5:
	fP = 0
	if Z == fP {
		goto cm
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nJ {
		goto cn
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nK
	if nK != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nL {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nL + 1
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	vP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	nM = m.Env.PyObject_VectorcallMethod(m, vQ, b+44, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nN {
		az = nM
		goto f7
	}
	fQ = nN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fQ
	if fQ != 0 {
		nP = fQ
		goto f8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nO {
		goto co
	}
	nP = nO
f8:
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nQ
	if nQ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
co:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	az = vR
f7:
	if az == 0 {
		goto cm
	}
	if ay == 0 {
		goto ap
	}
	nR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nR {
		goto ap
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nS
	if nS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nT = m.Env.PySet_Contains(m, Y, az)
	a = m.M
	if -1 < nT {
		nW = nT
		goto cp
	}
	nU = 0
	nV = Fn3757(m, Y, az)
	a = m.M
	if nU <= nV {
		nW = nV
		goto cp
	}
	oP = 0
	oQ = nU
	oR = 1645
f9:
	f2 = oP
	f3 = oQ
	f4 = oR
	f5 = 0
	f6 = bu
	f7 = bv
cq:
	k = f2
	l = f3
	t = d
	u = f4
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aQ
	B = az
	o = f5
	C = f6
	D = f7
	E = I
	F = ae
	G = af
	goto a
fV:
	dy = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if dy != 0 {
		goto ga
	}
	ni = 0
	nk = ni
	nl = ni
gb:
	cE = 0
	k = nk
	l = fF
	t = d
	u = 1643
	n = nl
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = cE
	B = cE
	o = cE
	C = cE
	D = cE
	E = I
	F = ae
	G = af
	goto a
ga:
	vz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	nj = *(*int32)(unsafe.Add(a, uint32(vz)+112))
	if nj != 0 {
		fG = -1
		r = dy
		dz = nj
		goto cj
	}
	nk = 0
	nl = dy
	goto gb
cr:
	k = oS
	l = oT
	t = d
	u = oU
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aQ
	B = ay
	o = 0
	C = bu
	D = bv
	E = I
	F = ae
	G = af
	goto a
cm:
	oS = fP
	oT = 0
	oU = 1644
	goto cr
aq:
	f2 = fZ
	f3 = f0
	f4 = f1
	f5 = 0
	f6 = aR
	f7 = bz
	goto cq
cs:
	fZ = 0
	f0 = fV
	f1 = 1649
	goto aq
gc:
	oK = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < oK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = oK + 1
gd:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oL = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < oL {
		goto ct
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = oM
	if oM != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oN {
		goto cu
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oO
	if oO != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cu:
	bI = d
	aZ = e
	a0 = c
	a1 = Y
	a2 = i
	a3 = H
	a4 = aQ
	a5 = az
	a6 = aR
	cP = aR
	a7 = bz
	a8 = I
	a9 = ae
	ba = af
	goto j
ge:
	vS = m.Env.PySet_Add(m, Y, az)
	a = m.M
	if vS != -1 {
		goto gf
	}
	oP = fP
	oQ = 0
	oR = 1646
	goto f9
x:
	nu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nu {
		goto cv
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nv
	if nv != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cv:
	nw = m.G5
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 1073741823 < nx {
		bI = d
		aZ = e
		a0 = c
		a1 = Y
		a2 = i
		a3 = H
		a4 = aP
		a5 = ay
		a6 = bu
		cP = nw
		a7 = bv
		a8 = I
		a9 = ae
		ba = af
		goto j
	}
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(ny))) = nx + 1
	bI = d
	aZ = e
	a0 = c
	a1 = Y
	a2 = i
	a3 = H
	a4 = aP
	a5 = ay
	a6 = bu
	cP = ny
	a7 = bv
	a8 = I
	a9 = ae
	ba = af
	goto j
fY:
	fK = m.T0[dz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fK
	if fK != 0 {
		aQ = fK
		fM = bw
		goto f0
	}
	nt = m.Env.PyErr_Occurred(m)
	a = m.M
	if nt == 0 {
		goto x
	}
	vD = m.G37
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = Fn3521(m, nt, vE)
	a = m.M
	if vF != 0 {
		goto gg
	}
	fL = 0
	k = fL
	l = fL
	t = d
	u = 1643
	n = r
	v = e
	w = c
	x = Y
	y = i
	z = H
	A = aP
	B = ay
	o = fL
	C = bu
	D = bv
	E = I
	F = ae
	G = af
	goto a
ck:
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ns + 1
	dB = fJ
	goto cl
fZ:
	if np <= bw {
		goto x
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r+16+bw<<2)))
	nr = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < nr {
		dB = fI
		goto cl
	}
	fJ = fI
	ns = nr
	goto ck
gg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
f1:
	nE = m.Env.PyErr_Occurred(m)
	a = m.M
	if nE == 0 {
		goto cw
	}
	vI = m.G15
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_GivenExceptionMatches(m, nE, vJ)
	a = m.M
	if vK != 0 {
		goto gh
	}
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	nG = nF
gi:
	oS = 0
	oT = nG
	oU = 1644
	goto cr
cw:
	fO = Fn3501(m, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fO
	if fO != 0 {
		bx = fO
		goto f3
	}
	nG = 0
	goto gi
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
f4:
	vO = m.Env.PyObject_GetAttr(m, bx, nH)
	a = m.M
	Z = vO
	goto f5
cp:
	if nW != 0 {
		bw = fM
		aP = aQ
		ay = az
		goto fX
	}
	goto ge
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	nX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nX {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = nX + 1
gj:
	bY = bv
	fR = 0
	by = bu
	nY = -1
gk:
	nZ = nY + 1
	cG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	vT = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if vT <= nZ {
		goto gl
	}
	vU = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(vU+fR)))
	n0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < n0 {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = n0 + 1
gm:
	if bY == 0 {
		goto ar
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < n1 {
		goto ar
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = n2
	if n2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ar:
	n3 = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[140])))
	fS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[141])))
	vW = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, vV, fS, vW)
	a = m.M
	if cH == 0 {
		goto gn
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n4 {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n4 + 1
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	bA = cH
gq:
	v0 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[142])))
	v1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	oa = *(*int32)(unsafe.Add(a, uint32(v1)+72))
	if oa == 0 {
		goto gr
	}
	v2 = m.T0[oa].(func(*base.Module, int32, int32) int32)(m, bA, n9)
	a = m.M
	P = v2
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	ob = 1648
	if P != 0 {
		goto gt
	}
	dC = 0
	dD = ob
as:
	oj = 0
	f2 = oj
	f3 = dC
	f4 = dD
	f5 = oj
	f6 = by
	f7 = bz
	goto cq
gu:
	if by == 0 {
		goto at
	}
	ok = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ok {
		goto at
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ol
	if ol != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = om
	on = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[140])))
	fW = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[168])))
	v7 = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, v6, fW, v7)
	a = m.M
	if cI == om {
		goto gv
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oo {
		aA = cI
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = oo + 1
	aA = cI
cx:
	wb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	wc = m.G28
	if wb == wc {
		goto gw
	}
	cJ = aA
	ov = 0
	ow = -2147483646
	ox = b + 48
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ov
	oy = 0
	ag = Fn3502(m, cJ, ox, ow, oy)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dF == oy {
		goto au
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oz {
		goto au
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oA
	if oA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	oB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oB {
		goto cy
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oC
	if oC != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cy:
	oD = 1649
	if ag != 0 {
		goto gy
	}
	oE = 0
	fZ = oE
	f0 = oE
	f1 = oD
	goto aq
gl:
	n7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n7 {
		goto cz
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = n8
	if n8 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nm = aQ
	nn = fM
	no = az
	bu = by
	bv = bY
	goto fW
gn:
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 == 0 {
		goto cA
	}
	vX = m.G15
	vY = *(*int32)(unsafe.Add(a, uint32(vX)))
	vZ = m.Env.PyErr_GivenExceptionMatches(m, n5, vY)
	a = m.M
	if vZ != 0 {
		goto gz
	}
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n6
	dC = n6
	dD = 1648
	goto as
cA:
	fT = Fn3501(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fT
	if fT != 0 {
		bA = fT
		goto gq
	}
	dC = 0
	dD = 1648
	goto as
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cA
gr:
	v3 = m.Env.PyObject_GetAttr(m, bA, n9)
	a = m.M
	P = v3
	goto gs
gt:
	oc = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oc {
		goto cB
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = od
	if od != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < oe {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = oe + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	aR = m.Env.PyObject_VectorcallMethod(m, v5, b+44, int32(-2147483645), int32(0))
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < of {
		goto av
	}
	fU = of + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fU
	if fU != 0 {
		oh = fU
		goto gB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < og {
		goto av
	}
	oh = og
gB:
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oi
	if oi != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fV
	if aR != 0 {
		goto gu
	}
	dC = fV
	dD = ob
	goto as
gv:
	op = m.Env.PyErr_Occurred(m)
	a = m.M
	if op == 0 {
		goto gC
	}
	v8 = m.G15
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, op, v9)
	a = m.M
	if wa == 0 {
		goto cs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gC:
	oq = Fn3501(m, fW)
	a = m.M
	if oq == 0 {
		goto cs
	}
	aA = oq
	goto cx
gw:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dE
	fX = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	or = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < or {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = or + 1
gD:
	os = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < os {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = os + 1
gE:
	ot = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ot {
		goto cC
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ou
	if ou != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cC:
	cJ = fX
	ov = dE
	ow = 3
	ox = b + 44
	goto gx
gy:
	wd = m.G11
	if ag == wd {
		goto cD
	}
	we = m.G12
	if ag == we {
		goto cD
	}
	wf = m.G5
	if ag != wf {
		goto gF
	}
cD:
	wg = m.G11
	oH = base.B2i32(ag == wg)
gG:
	oI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oI {
		goto cE
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = oJ
	if oJ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cE:
	if oH == 0 {
		bY = bz
		fR = fR + 4
		by = aR
		nY = nZ
		goto gk
	}
	goto gc
gF:
	oF = 0
	oG = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if oG < oF {
		fZ = oF
		f0 = ag
		f1 = oD
		goto aq
	}
	oH = oG
	goto gG
}
func Fn7008(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn7007(m, l0, l1, 0)
	return a
}
func Fn8271(m *base.Module, l0 int32) int32 {
	a := m.M
	var nJ, b, nK, eE, nL, nM, nN, eF, eG, c4, dp, eH, eI, eJ, eK, eL int32
	var eM, dq, nO, nP, nQ, nR, dr, eN, ds, eO, nS, eP, dt, nT, eQ, nU int32
	var eR, eS, eT, eU, eV, eW, eX, du, ab, ck, eY, eZ, dv, nV, nW, bF int32
	var c5, aY, nX, nY, e0, e1, nZ, e2, e3, dw, cl, n0, n1, dx, c6, dy int32
	var dz, c7, c8, dA, dB, c9, dC, n2, n3, e4, e5, da, n4, db, e6, e7 int32
	var n5, e8, e9, dD, dc, fa, n6, fb, fc, dE, dF, fd, fe, ff, fg, fh int32
	var dG, dH, dI, n7, n8, n9, fi, oa, fj, ob, fk, oc, fl, cm, fm, fn int32
	var fo, fp, od, oe, dJ, of, og, oh, fq, fr, fs, oi, oj, ok, ol, om int32
	var dK, on, oo, op, oq, dL, or, os, ft, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, bG, cn, oD, oE, bH, fu, oF, oG, oH, fv, fw, co, oI int32
	var oJ, bI, fx, oK, oL, oM, fy, fz, fA, oN, dM, oO, aZ, fB, oP, fC int32
	var bJ, fD, oQ, oR, oS, fE, fF, fG, fH, fI, oT, dN, oU, a0, fJ, oV int32
	var fK, bK, fL, oW, oX, oY, fM, fN, fO, fP, dd, oZ, o0, o1, dO, o2 int32
	var ac, dP, fQ, fR, bL, fS, bM, fT, o3, o4, o5, fU, fV, bN, fW, o6 int32
	var o7, o8, fX, fY, bO, fZ, o9, pa, pb, f0, f1, f2, f3, bP, pc, pd int32
	var pe, pf, pg, dQ, ph, s, cp, f4, f5, f6, f7, ak, f8, bQ, f9, pi int32
	var pj, pk, ga, gb, bR, gc, pl, pm, pn, gd, ge, bS, gf, po, pp, pq int32
	var gg, gh, bT, gi, pr, ps, pt, gj, gk, bU, gl, pu, pv, pw, gm, gn int32
	var gp, gq, de, px, py, pz, dR, pA, ad, dS, gr, gs, bV, gt, bW, gu int32
	var pB, pC, pD, gv, gw, bX, gx, pE, pF, pG, gy, gz, bY, gA, pH, pI int32
	var pJ, gB, gC, gD, gE, dT, pK, pL, gF, pM, a1, gG, pN, gH, bZ, gI int32
	var pO, pP, pQ, gJ, gK, gL, gM, dU, pR, pS, pT, pU, pV, pW, aE, pX int32
	var gN, pY, gO, pZ, p0, a2, gP, gQ, dV, p1, p2, p3, gR, gS, gT, u int32
	var gU, gV, p4, p5, p6, dW, gW, p7, p8, p9, cq, qa, qb, qc, qd, aF int32
	var qe, cr, gX, gY, qf, qg, qh, gZ, g0, g1, g2, qi, qj, qk, dX, g3 int32
	var ql, qm, qn, cs, qo, qp, qq, qr, aG, qs, ct, g4, g5, qt, qu, qv int32
	var g6, g7, g8, qw, qx, b0, qy, b1, g9, ha, qz, a3, hb, hc, qA, qB int32
	var b2, hd, aH, he, hf, hg, hh, qC, qD, aI, qE, hi, qF, hj, qG, qH int32
	var a4, dY, hk, hl, b3, hm, hn, ho, hp, hq, hr, qI, qJ, qK, hs, ht int32
	var ae, hu, dZ, hv, qL, qM, qN, d0, hw, qO, qP, qQ, cu, qR, qS, qT int32
	var qU, aJ, qV, cv, hx, hy, qW, qX, qY, hz, hA, af, hB, d1, hC, qZ int32
	var q0, q1, d2, hD, q2, q3, q4, cw, q5, q6, q7, q8, aK, q9, cx, hE int32
	var hF, ra, rb, rc, hG, hH, z, hI, aL, rd, re, rf, rg, d3, hJ, rh int32
	var ri, rj, I, hK, hL, rk, rl, rm, hM, hN, rn, ro, rp, hO, hP, rq int32
	var rr, rs, d4, hQ, rt, ru, rv, cy, rw, rx, ry, rz, ar, rA, hR, hS int32
	var hT, hU, hV, hW, d5, hX, rB, rC, rD, hY, hZ, rE, rF, b4, rG, rH int32
	var b5, h0, h1, h2, h3, rI, rJ, rK, h4, h5, rL, rM, b6, rN, rO, cz int32
	var b7, h6, h7, h8, h9, b8, ia, ib, ic, df, id, rP, rQ, rR, ie, ig int32
	var rS, rT, b9, ih, A, ii, ij, ik, f, d6, il, im, o, dg, d7, in int32
	var rU, rV, c, d8, io, rW, rX, ip, iq, ir, rY, rZ, cA, a5, is, it int32
	var r0, r1, r2, iu, r3, r4, iv, iw, ix, iy, iz, r5, r6, cB, a6, iA int32
	var iB, r7, r8, r9, iC, sa, sb, iD, iE, iF, iG, iH, sc, sd, cC, a7 int32
	var iI, iJ, se, sf, sg, iK, sh, si, iL, iM, iN, iO, iP, sj, sk, cD int32
	var a8, iQ, iR, sl, sm, sn, iS, so, sp, iT, iU, iV, iW, iX, sq, sr int32
	var cE, a9, iY, iZ, ss, st, su, i0, sv, sw, i1, i2, i3, i4, i5, sx int32
	var sy, cF, ba, i6, i7, sz, sA, sB, i8, sC, sD, i9, ja, jb, jc, jd int32
	var sE, sF, cG, bb, je, jf, sG, sH, sI, jg, sJ, sK, jh, ji, jj, jk int32
	var jl, sL, sM, cH, bc, jm, jn, sN, sO, sP, jo, sQ, sR, jp, jq, jr int32
	var js, as, jt, d9, ju, sS, sT, sU, cI, sV, sW, sX, sY, bd, sZ, cJ int32
	var jv, s0, s1, be, jw, jx, s2, s3, s4, jy, s5, s6, jz, jA, jB, jC int32
	var s7, s8, bf, s9, jD, jE, ta, tb, tc, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, td, te, B, jN, C, ea, jO, jP, X, ca, eb, jQ, tf, tg, t int32
	var jR, th, ti, jS, jT, at, jU, jV, tj, tk, tl, tm, tn, to, jW, tp int32
	var tq, jX, jY, jZ, j0, au, j1, j2, tr, ts, tt, ec, j3, tu, tv, tw int32
	var cK, tx, ty, tz, tA, av, tB, cL, tC, tD, tE, j4, tF, tG, j5, j6 int32
	var j7, j8, tH, tI, bg, tJ, j9, ka, tK, tL, tM, kb, kc, kd, ke, kf int32
	var kg, kh, ki, tN, tO, cb, D, kj, kk, kl, dh, q, ed, km, kn, r int32
	var ko, kp, kq, tP, p, kr, ks, tQ, tR, kt, ku, kv, ee, tS, tT, cM int32
	var bh, kw, kx, tU, tV, tW, ky, tX, tY, kz, kA, kB, kC, aw, ef, kD int32
	var kE, tZ, t0, t1, cN, t2, t3, t4, t5, ax, t6, cO, t7, t8, t9, kF int32
	var ua, ub, kG, kH, kI, kJ, eg, ay, eh, kK, uc, ud, ue, cP, uf, ug int32
	var uh, ui, az, uj, cQ, uk, ul, um, kL, un, uo, kM, kN, kO, kP, up int32
	var uq, bi, ur, kQ, kR, us, ut, uu, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var uv, uw, aM, ux, k0, uy, k1, uz, uA, bj, k2, k3, k4, ei, k5, uB int32
	var uC, uD, k6, k7, uE, uF, aN, uG, uH, aO, uI, k8, uJ, k9, uK, uL int32
	var bk, la, lb, cc, lc, ld, le, lf, di, lg, uM, uN, uO, lh, li, uP int32
	var uQ, cd, lj, E, lk, ll, lm, ag, ln, lo, aP, ej, ek, lp, uR, uS int32
	var al, lq, uT, uU, lr, ls, el, am, lt, lu, uV, uW, uX, lv, lw, uY int32
	var uZ, u0, lx, ly, u1, u2, u3, u4, u5, u6, lz, u7, u8, lA, lB, lC int32
	var lD, u9, va, bl, vb, lE, lF, vc, vd, ve, lG, lH, lI, lJ, lK, lL int32
	var lM, lN, R, em, lO, lP, vf, vg, vh, J, lQ, cR, lR, vi, vj, vk int32
	var lS, lT, vl, vm, vn, lU, lV, vo, vp, vq, en, lW, vr, vs, vt, cS int32
	var vu, vv, vw, vx, aA, vy, lX, lY, lZ, l1, l2, l3, l4, l5, vz, vA int32
	var vB, l6, l7, S, l8, cT, l9, vC, vD, vE, ma, mb, vF, vG, vH, mc int32
	var md, vI, vJ, vK, eo, me, vL, vM, vN, cU, vO, vP, vQ, vR, aQ, vS int32
	var cV, mf, mg, vT, vU, vV, mh, mi, Y, ep, mj, mk, vW, vX, vY, Z int32
	var ml, dj, mm, vZ, v0, v1, mn, mo, v2, v3, v4, eq, mp, v5, v6, v7 int32
	var cW, v8, v9, wa, wb, aB, wc, mq, mr, ms, mt, mu, mv, mw, mx, wd int32
	var we, wf, my, mz, aa, mA, cX, mB, wg, wh, wi, mC, mD, wj, wk, wl int32
	var mE, mF, wm, wn, wo, mG, mH, wp, wq, wr, mI, mJ, ws, wt, wu, mK int32
	var mL, mM, mN, mO, mP, mQ, ce, cf, cg, er, dk, mR, dl, dm, dn, mS int32
	var mT, bm, bn, bo, bp, bq, mU, es, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var et, eu, br, bs, bt, m3, m4, m5, m6, m7, T, U, V, W, ch, ci int32
	var cj, ah, ai, aj, m8, m9, ev, ew, ex, v, w, x, y, ey, aC, aD int32
	var an, ao, ap, aq, na, nb, nc, nd, ne, nf, F, G, H, ng, nh, ni int32
	var nj, nk, K, L, N, O, P, Q, g, h, i, j, k, l, n, nl int32
	var nm, ez, aR, aS, aT, aU, aV, aW, aX, nn, no, cY, cZ, c0, c1, c2 int32
	var c3, bu, bv, bw, bx, by, bz, np, nq, bA, bB, bC, bD, bE, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, wv, ww, wx, eA, eB, nA, nB, nC, nD int32
	var d, e, wy, nE, wz, wA, eC, nF, do, wB, nG, nH, wC, wD, wE, wF int32
	var wG, wH, nI, eD int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nS, qe, qs, qV, q9, rA, sZ, s9, tB, tJ, t6, uj, ur, vb, vy, vS
	_ = wc
	nJ = m.G0
	b = nJ - 256
	m.G0 = b
	nK = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[170])))
	if eE == 0 {
		goto b5
	}
	if eE != l0 {
		goto b6
	}
	eD = 0
M:
	m.G0 = b + 256
	return eD
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
b7:
	eG = m.G1
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[170]))) = l0
	c4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[171]))) = c4
	dp = 0
	if c4 != 0 {
		goto b8
	}
	d = dp
	e = 1
a:
	wy = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[170])))
	if nE == 0 {
		goto b9
	}
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[171])))
	if d^1|base.B2i32(wA == 0) != 0 {
		do = nE
		goto ca
	}
	eC = m.G1
	Fn8293(m, eC+33195, e, eC+1768)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[170])))
	if nF == 0 {
		goto k
	}
	do = nF
ca:
	wB = m.G1
	*(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[170]))) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nG {
		goto k
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nH
	if nH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
k:
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[170])))
	if wH != 0 {
		goto cb
	}
	nI = -1
cc:
	eD = nI
	goto M
b6:
	nL = m.G1
	nM = m.G6
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	m.Env.PyErr_SetString(m, nN, nL+86474)
	a = m.M
	eD = -1
	goto M
b8:
	eH = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eH {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eH + 1
cd:
	eI = m.G1
	eJ = m.Env.PyImport_AddModuleRef(m, eI+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[172]))) = eJ
	if eJ == 0 {
		d = dp
		e = 1
		goto a
	}
	eK = m.G1
	eL = m.Env.PyImport_AddModuleRef(m, eK+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[173]))) = eL
	if eL == 0 {
		d = dp
		e = 1
		goto a
	}
	eM = 0
	dq = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[170])))
	nP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[172])))
	nQ = m.Env.PyObject_SetAttrString(m, nO, dq+71284, nP)
	a = m.M
	if !(eM <= nQ) {
		d = eM
		e = 1
		goto a
	}
	nR = m.G7
	dr = *(*int32)(unsafe.Add(a, uint32(nR)))
	if dr&-65536 == 51314688 {
		goto ce
	}
	eN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dr) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dr)>>(uint(eN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ds = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ds + 33200
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds + 38923
	eO = b + 48
	nS = m.Env.PyOS_snprintf(m, eO, int32(200), ds+58098, b+eN)
	a = m.M
	eP = 1
	dt = 0
	nT = m.Env.PyErr_WarnEx(m, dt, eO, eP)
	a = m.M
	if nT < dt {
		d = dt
		e = eP
		goto a
	}
ce:
	eQ = 0
	nU = m.G1
	eR = m.Env.PyTuple_New(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[174]))) = eR
	if eR == 0 {
		d = eQ
		e = 1
		goto a
	}
	eS = 0
	eT = m.G1
	eU = m.Env.PyBytes_FromStringAndSize(m, eT+89434, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[175]))) = eU
	if eU == 0 {
		d = eS
		e = 1
		goto a
	}
	eV = 0
	eW = m.G1
	eX = m.Env.PyUnicode_FromStringAndSize(m, eW+89434, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[176]))) = eX
	if eX == 0 {
		d = eV
		e = 1
		goto a
	}
	du = 0
	ab = m.Env.PyBytes_FromStringAndSize(m, du, int32(9035))
	a = m.M
	if ab == du {
		d = du
		e = 1
		goto a
	}
	ck = ab + 16
	eY = 0
	eZ = eY
	dv = eY
cf:
	nV = m.G1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV+485680+dv))))
	bF = eZ
	c5 = nW | 65280
	aY = dv + 1
cg:
	if c5&1 == 0 {
		goto ch
	}
	nX = m.G1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX+485680+aY))))
	*(*uint8)(unsafe.Add(a, uint32(ck+bF))) = uint8(nY)
	e0 = 1
	c7 = bF + e0
	c8 = aY + e0
ci:
	if 9035 <= uint32(c7) {
		goto cj
	}
	if c5&512 == 0 {
		eZ = c7
		dv = c8
		goto cf
	}
	bF = c7
	c5 = int32(uint32(c5) >> 1)
	aY = c8
	goto cg
cj:
	if c8 != 4311 {
		goto ck
	}
	dA = 0
	dB = dA
	c9 = dA
	dC = dA
cl:
	n2 = m.G1
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(n2+484944+c9))))
	e4 = n3 & 4095
	e5 = 0
	da = m.Env.PyUnicode_DecodeUTF8(m, ck+dB, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	if da == e5 {
		db = da
		goto N
	}
	if uint32(dC) < 27 {
		db = da
		goto N
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	db = n4
N:
	if db != 0 {
		goto cm
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e6 {
		goto O
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e7
	if e7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
O:
	d = 0
	e = 1
	goto a
ch:
	e1 = aY + 2
	nZ = m.G1
	e2 = nZ + 485680 + aY
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(e2))))
	dw = e3 & 255
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if e3 <= -1 {
		goto cn
	}
	dx = e1
	c6 = cl
	dy = dw
P:
	dz = c6 + 3
	if dz == 0 {
		goto co
	}
	base.MemoryCopy(m, ck+bF, ck+(bF-(dy+c6))+-3, dz)
co:
	c7 = dz + bF
	c8 = dx
	goto ci
cn:
	if !(base.I32_extend8_s(cl) < 0) {
		dx = e1
		c6 = cl & 31
		dy = cl<<2&384 + dw
		goto P
	}
	n0 = m.G1
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0+485680+aY+2))))
	dx = aY + 3
	c6 = n1
	dy = cl<<7&16256 + dw
	goto P
Q:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = nC
	e = nD
	goto a
ck:
	wv = m.G1
	ww = m.G6
	wx = *(*int32)(unsafe.Add(a, uint32(ww)))
	m.Env.PyErr_SetString(m, wx, wv+57320)
	a = m.M
	eA = 1
	eB = 0
	nA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nA {
		d = eB
		e = eA
		goto a
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nB
	if nB != 0 {
		d = eB
		e = eA
		goto a
	}
	nC = eB
	nD = eA
	goto Q
cp:
	dD = e8
	dc = -56
cq:
	fa = m.G1
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(fa+485616+dc+56))))
	fb = n6 & 1023
	fc = m.Env.PyBytes_FromStringAndSize(m, ck+dD, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa+825380+dc+920))) = fc
	if fc != 0 {
		goto cr
	}
	dE = 1
	dF = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		d = dF
		e = dE
		goto a
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe == 0 {
		nC = dF
		nD = dE
		goto Q
	}
	d = dF
	e = dE
	goto a
cm:
	n5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n5+825380+c9+200))) = db
	e8 = dB + e4
	e9 = dC + 1
	if e9 != 166 {
		dB = e8
		c9 = c9 + 4
		dC = e9
		goto cl
	}
	goto cp
cs:
	fg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fg {
		goto R
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fh
	if fh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	dG = 200
ct:
	dH = 1
	dI = 0
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+825380+dG)))
	n9 = m.Env.PyObject_Hash(m, n8)
	a = m.M
	if n9 == -1 {
		d = dI
		e = dH
		goto a
	}
	fi = dG + 4
	if fi != 920 {
		dG = fi
		goto ct
	}
	oa = m.G1
	fj = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[177]))) = fj
	if fj == 0 {
		d = dI
		e = dH
		goto a
	}
	ob = m.G1
	fk = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[178]))) = fk
	if fk == 0 {
		d = dI
		e = dH
		goto a
	}
	oc = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oc
	fl = 1
	cm = m.Env.PyTuple_Pack(m, fl, b)
	a = m.M
	if cm == 0 {
		goto cu
	}
	fm = m.G1
	fn = Fn8272(m, 0, fm+719856, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[179]))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < fo {
		dJ = fn
		goto cv
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fp
	if fp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cw:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[179])))
	dJ = oe
cv:
	if dJ != 0 {
		fq = dJ
		goto S
	}
cu:
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		goto cx
	}
	d = fl
	e = 1
	goto a
cr:
	ff = dc + 4
	if ff != 0 {
		dD = dD + fb
		dc = ff
		goto cq
	}
	goto cs
S:
	fr = m.G1
	fs = Fn8272(m, fq, fr+719944, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[180]))) = fs
	if fs != 0 {
		goto cy
	}
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi != 0 {
		goto e
	}
cy:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj != 0 {
		goto e
	}
	ok = m.Env.PyErr_Occurred(m)
	a = m.M
	if ok != 0 {
		goto e
	}
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[181])))
	if om == 0 {
		goto cz
	}
	dK = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[170])))
	oo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[182])))
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[183])))
	oq = m.Env.PyObject_SetAttr(m, on, oo, op)
	a = m.M
	if oq < 0 {
		goto e
	}
cz:
	dL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dL == 0 {
		goto e
	}
	or = m.G1
	os = m.Env.PyDict_GetItemString(m, dL, or+33200)
	a = m.M
	if os != 0 {
		goto cA
	}
	ft = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[170])))
	ou = m.Env.PyDict_SetItemString(m, dL, ft+33200, ot)
	a = m.M
	if ou < 0 {
		goto e
	}
cA:
	ov = Fn8273(m)
	a = m.M
	if ov < 0 {
		goto e
	}
	ow = Fn8274(m)
	a = m.M
	if ow < 0 {
		goto e
	}
	ox = Fn8275(m)
	a = m.M
	if ox < 0 {
		goto e
	}
	oy = Fn8276(m)
	a = m.M
	if oy < 0 {
		goto e
	}
	oz = Fn8277(m)
	a = m.M
	if oz < 0 {
		goto e
	}
	oA = Fn8278(m)
	a = m.M
	if oA < 0 {
		goto e
	}
	oB = Fn8279(m)
	a = m.M
	if oB < 0 {
		goto e
	}
	oC = Fn8280(m)
	a = m.M
	if oC < 0 {
		goto e
	}
	bG = 1
	cn = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[184])))
	bH = Fn8281(m, oE, cn, cn, cn, cn)
	a = m.M
	if bH != 0 {
		goto cB
	}
	d = bG
	e = 5
	goto a
cx:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[179])))
	fq = oh
	goto S
e:
	nz = 1
	d = nz
	e = nz
	goto a
cB:
	fu = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[171])))
	oG = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[184])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, bH)
	a = m.M
	if 0 <= oH {
		goto cC
	}
	F = bH
	G = 5
	H = cn
d:
	ng = F
	nh = G
	ni = H
	nj = 0
cD:
	nk = 0
	K = ng
	L = nh
	N = ni
	O = nk
	P = nj
	Q = nk
f:
	g = K
	h = L
	i = N
	j = O
	k = 0
	l = P
	n = Q
b:
	nl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nl {
		goto T
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nm
	if nm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	ez = 0
	if k == ez {
		cY = h
		cZ = ez
		c0 = i
		c1 = j
		c2 = l
		c3 = n
		goto u
	}
	aR = h
	aS = ez
	aT = i
	aU = j
	aV = k
	aW = l
	aX = n
p:
	nn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nn {
		cY = aR
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aW
		c3 = aX
		goto u
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = no
	if no != 0 {
		cY = aR
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aW
		c3 = aX
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	cY = aR
	cZ = aS
	c0 = aT
	c1 = aU
	c2 = aW
	c3 = aX
u:
	if c3 == 0 {
		bA = cY
		bB = cZ
		bC = c0
		bD = c1
		bE = c2
		goto v
	}
	bu = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	bz = c3
r:
	np = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < np {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = by
		goto v
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nq
	if nq != 0 {
		bA = bu
		bB = bv
		bC = bw
		bD = bx
		bE = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	bA = bu
	bB = bv
	bC = bw
	bD = bx
	bE = by
v:
	if bD == 0 {
		goto w
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < nr {
		goto w
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ns
	if ns != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bB == 0 {
		goto x
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < nt {
		goto x
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = nu
	if nu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
x:
	if bE == 0 {
		goto y
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nv {
		goto y
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nw
	if nw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
y:
	if bC == 0 {
		d = bG
		e = bA
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nx {
		d = bG
		e = bA
		goto a
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ny
	if ny != 0 {
		d = bG
		e = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bG
	e = bA
	goto a
cC:
	fv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fw
	if fw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
U:
	co = 0
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[185])))
	bI = Fn8281(m, oJ, co, co, co, co)
	a = m.M
	if bI == 0 {
		d = bG
		e = 6
		goto a
	}
	fx = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[171])))
	oL = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[185])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, bI)
	a = m.M
	if !(0 <= oM) {
		F = bI
		G = 6
		H = co
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	fA = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oN
	dM = 0
	oO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[187])))
	aZ = Fn8281(m, oO, b+48, 1, dM, dM)
	a = m.M
	if aZ == 0 {
		d = 1
		e = 7
		goto a
	}
	fB = 7
	oP = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[186])))
	bJ = Fn8282(m, aZ, fC)
	a = m.M
	if bJ == 0 {
		F = aZ
		G = fB
		H = dM
		goto d
	}
	fD = 0
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[171])))
	oS = m.Env.PyDict_SetItem(m, oR, fC, bJ)
	a = m.M
	if oS < fD {
		T = aZ
		U = fB
		V = bJ
		W = fD
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fE {
		goto W
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fF
	if fF != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	fG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fG {
		goto X
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fH
	if fH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	fI = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oT
	dN = 0
	oU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[189])))
	a0 = Fn8281(m, oU, b+48, 1, dN, dN)
	a = m.M
	if a0 != 0 {
		goto cE
	}
	d = 1
	e = 8
	goto a
Y:
	nf = 0
	g = na
	h = nb
	i = nc
	j = nf
	k = nd
	l = ne
	n = nf
	goto b
i:
	na = an
	nb = ao
	nc = ap
	nd = aq
	ne = 0
	goto Y
j:
	F = aC
	G = aD
	H = 0
	goto d
c:
	ey = 0
	aR = v
	aS = ey
	aT = ey
	aU = w
	aV = x
	aW = ey
	aX = y
	goto p
z:
	v = 28
	w = ex
	x = u
	y = 0
	goto c
A:
	ew = 0
	K = u
	L = 62
	N = ev
	O = ew
	P = ew
	Q = ew
	goto f
Z:
	v = 94
	w = 0
	x = m8
	y = m9
	goto c
h:
	ng = ah
	nh = ai
	ni = 0
	nj = aj
	goto cD
m:
	v = ch
	w = 0
	x = ci
	y = cj
	goto c
g:
	na = T
	nb = U
	nc = 0
	nd = V
	ne = W
	goto Y
cE:
	fJ = 8
	oV = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[188])))
	bK = Fn8282(m, a0, fK)
	a = m.M
	if bK == 0 {
		F = a0
		G = fJ
		H = dN
		goto d
	}
	fL = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[171])))
	oY = m.Env.PyDict_SetItem(m, oX, fK, bK)
	a = m.M
	if oY < fL {
		T = a0
		U = fJ
		V = bK
		W = fL
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fM {
		goto aa
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fN
	if fN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aa:
	fO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fO {
		goto ab
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fP
	if fP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	dd = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	dO = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[193])))
	ac = Fn8281(m, o2, b+48, 3, dO, dO)
	a = m.M
	if ac == 0 {
		d = 1
		e = 9
		goto a
	}
	dP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[192])))
	fR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[191])))
	bL = 9
	fS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[190])))
	bM = Fn8282(m, ac, fS)
	a = m.M
	if bM == 0 {
		F = ac
		G = bL
		H = dO
		goto d
	}
	fT = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[171])))
	o5 = m.Env.PyDict_SetItem(m, o4, fS, bM)
	a = m.M
	if o5 < fT {
		an = ac
		ao = bL
		ap = fT
		aq = bM
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fU {
		goto ac
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fV
	if fV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ac:
	bN = Fn8282(m, ac, fR)
	a = m.M
	if bN == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fW = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[171])))
	o8 = m.Env.PyDict_SetItem(m, o7, fR, bN)
	a = m.M
	if o8 < fW {
		an = ac
		ao = bL
		ap = fW
		aq = bN
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fX {
		goto ad
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fY
	if fY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ad:
	bO = Fn8282(m, ac, fQ)
	a = m.M
	if bO == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fZ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[171])))
	pb = m.Env.PyDict_SetItem(m, pa, fQ, bO)
	a = m.M
	if pb < fZ {
		T = ac
		U = bL
		V = bO
		W = fZ
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < f0 {
		goto ae
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = f1
	if f1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ae:
	f2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	bP = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	dQ = 0
	ph = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[199])))
	s = Fn8281(m, ph, b+48, 5, dQ, dQ)
	a = m.M
	if s == 0 {
		d = 1
		e = 10
		goto a
	}
	cp = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[198])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[197])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[196])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[195])))
	ak = 10
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[194])))
	bQ = Fn8282(m, s, f8)
	a = m.M
	if bQ == 0 {
		F = s
		G = ak
		H = dQ
		goto d
	}
	f9 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[171])))
	pk = m.Env.PyDict_SetItem(m, pj, f8, bQ)
	a = m.M
	if pk < f9 {
		an = s
		ao = ak
		ap = f9
		aq = bQ
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ga {
		goto ag
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gb
	if gb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ag:
	bR = Fn8282(m, s, f7)
	a = m.M
	if bR == 0 {
		aC = s
		aD = ak
		goto j
	}
	gc = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[171])))
	pn = m.Env.PyDict_SetItem(m, pm, f7, bR)
	a = m.M
	if pn < gc {
		an = s
		ao = ak
		ap = gc
		aq = bR
		goto i
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gd {
		goto ah
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ge
	if ge != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ah:
	bS = Fn8282(m, s, f6)
	a = m.M
	if bS == 0 {
		aC = s
		aD = ak
		goto j
	}
	gf = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[171])))
	pq = m.Env.PyDict_SetItem(m, pp, f6, bS)
	a = m.M
	if pq < gf {
		an = s
		ao = ak
		ap = gf
		aq = bS
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gg {
		goto ai
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh
	if gh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ai:
	bT = Fn8282(m, s, f5)
	a = m.M
	if bT == 0 {
		aC = s
		aD = ak
		goto j
	}
	gi = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[171])))
	pt = m.Env.PyDict_SetItem(m, ps, f5, bT)
	a = m.M
	if pt < gi {
		an = s
		ao = ak
		ap = gi
		aq = bT
		goto i
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aj:
	bU = Fn8282(m, s, f4)
	a = m.M
	if bU == 0 {
		aC = s
		aD = ak
		goto j
	}
	gl = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[171])))
	pw = m.Env.PyDict_SetItem(m, pv, f4, bU)
	a = m.M
	if pw < gl {
		T = s
		U = ak
		V = bU
		W = gl
		goto g
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gm {
		goto ak
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gn
	if gn != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto al
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	de = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = px
	py = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pz
	dR = 0
	pA = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[203])))
	ad = Fn8281(m, pA, b+48, 3, dR, dR)
	a = m.M
	if ad == 0 {
		d = 1
		e = 12
		goto a
	}
	dS = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[202])))
	gs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[201])))
	bV = 12
	gt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[200])))
	bW = Fn8282(m, ad, gt)
	a = m.M
	if bW == 0 {
		F = ad
		G = bV
		H = dR
		goto d
	}
	gu = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[171])))
	pD = m.Env.PyDict_SetItem(m, pC, gt, bW)
	a = m.M
	if pD < gu {
		an = ad
		ao = bV
		ap = gu
		aq = bW
		goto i
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
am:
	bX = Fn8282(m, ad, gs)
	a = m.M
	if bX == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gx = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[171])))
	pG = m.Env.PyDict_SetItem(m, pF, gs, bX)
	a = m.M
	if pG < gx {
		an = ad
		ao = bV
		ap = gx
		aq = bX
		goto i
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
an:
	bY = Fn8282(m, ad, gr)
	a = m.M
	if bY == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gA = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[171])))
	pJ = m.Env.PyDict_SetItem(m, pI, gr, bY)
	a = m.M
	if pJ < gA {
		T = ad
		U = bV
		V = bY
		W = gA
		goto g
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gB {
		goto ao
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gC
	if gC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ao:
	gD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gD {
		goto ap
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gE
	if gE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	dT = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[205])))
	gF = 1
	pM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[206])))
	a1 = Fn8281(m, pL, b+48, gF, pM, gF)
	a = m.M
	if a1 == 0 {
		d = 1
		e = 14
		goto a
	}
	gG = 14
	pN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[204])))
	bZ = Fn8282(m, a1, gH)
	a = m.M
	if bZ == 0 {
		aC = a1
		aD = gG
		goto j
	}
	gI = 0
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[171])))
	pQ = m.Env.PyDict_SetItem(m, pP, gH, bZ)
	a = m.M
	if pQ < gI {
		T = a1
		U = gG
		V = bZ
		W = gI
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gJ {
		goto aq
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gK
	if gK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	gL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gL {
		goto ar
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gM
	if gM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	dU = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[171])))
	pS = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[207])))
	pT = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[208])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if !(0 <= pU) {
		d = 1
		e = 16
		goto a
	}
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[184])))
	aE = Fn8283(m, pW)
	a = m.M
	if aE == 0 {
		d = 1
		e = 26
		goto a
	}
	pX = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[209])))
	pY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(pY)+72))
	if gO == 0 {
		goto cF
	}
	pZ = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, aE, gN)
	a = m.M
	a2 = pZ
cG:
	if a2 != 0 {
		goto cH
	}
	F = aE
	G = 26
	H = 0
	goto d
cF:
	p0 = m.Env.PyObject_GetAttr(m, aE, gN)
	a = m.M
	a2 = p0
	goto cG
cH:
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto as
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
as:
	dV = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[210])))
	p3 = m.Env.PyObject_RichCompare(m, a2, p2, int32(5))
	a = m.M
	gR = Fn8284(m, p3)
	a = m.M
	if !(dV <= gR) {
		v = 26
		w = 0
		x = a2
		y = dV
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
at:
	u = m.Env.PyDict_New(m)
	a = m.M
	if gR == 0 {
		goto cI
	}
	if u != 0 {
		goto cJ
	}
	d = 1
	e = 28
	goto a
q:
	qw = m.G32
	qx = m.G26
	b0 = m.Env.PyNumber_Or(m, qx, qw)
	a = m.M
	if b0 != 0 {
		goto cK
	}
	d = 1
	e = 94
	goto a
au:
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
	goto q
cI:
	if u != 0 {
		goto cL
	}
	d = 1
	e = 62
	goto a
cJ:
	gU = 0
	gV = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[211])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[194])))
	p6 = m.Env.PyDict_SetItem(m, u, p4, p5)
	a = m.M
	if p6 < gU {
		ex = gU
		goto z
	}
	dW = 0
	gW = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[212])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[213])))
	p9 = m.Env.PyDict_SetItem(m, u, p7, p8)
	a = m.M
	if p9 < dW {
		ex = dW
		goto z
	}
	cq = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[214])))
	qb = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[215])))
	qc = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[171])))
	qd = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[216])))
	aF = Fn8285(m, cq+719664, qa, qb, qc, qd)
	a = m.M
	if aF == 0 {
		ex = dW
		goto z
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = u
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cr + 1
	if cr == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	gX = 0
	gY = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[171])))
	qg = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[214])))
	qh = m.Env.PyDict_SetItem(m, qf, qg, aF)
	a = m.M
	if !(gX <= qh) {
		F = aF
		G = 28
		H = gX
		goto d
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gZ {
		goto q
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g0
	if g0 == 0 {
		g8 = aF
		goto au
	}
	goto q
cL:
	g1 = 0
	g2 = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[211])))
	qj = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[194])))
	qk = m.Env.PyDict_SetItem(m, u, qi, qj)
	a = m.M
	if qk < g1 {
		ev = g1
		goto A
	}
	dX = 0
	g3 = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[212])))
	qm = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[213])))
	qn = m.Env.PyDict_SetItem(m, u, ql, qm)
	a = m.M
	if qn < dX {
		ev = dX
		goto A
	}
	cs = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[214])))
	qp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[215])))
	qq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[171])))
	qr = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[217])))
	aG = Fn8285(m, cs+719680, qo, qp, qq, qr)
	a = m.M
	if aG == 0 {
		ev = dX
		goto A
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+76)) = u
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ct {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ct + 1
	if ct == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	g4 = 0
	g5 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[171])))
	qu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[214])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, aG)
	a = m.M
	if !(g4 <= qv) {
		v = 62
		w = g4
		x = aG
		y = 0
		goto c
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto q
	}
	g8 = aG
	goto au
cK:
	qy = m.G10
	b1 = m.Env.PyNumber_Or(m, b0, qy)
	a = m.M
	if b1 == 0 {
		m8 = b0
		m9 = dV
		goto Z
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < g9 {
		goto av
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ha
	if ha != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
av:
	qz = m.G33
	a3 = m.Env.PyNumber_Or(m, b1, qz)
	a = m.M
	if a3 == 0 {
		F = b1
		G = 94
		H = 0
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hb {
		goto aw
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hc
	if hc != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aw:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[190])))
	b2 = Fn8283(m, qB)
	a = m.M
	if b2 == 0 {
		hd = 0
		v = 94
		w = hd
		x = a3
		y = hd
		goto c
	}
	aH = Fn8286(m, a3, b2)
	a = m.M
	if aH == 0 {
		an = b2
		ao = 94
		ap = 0
		aq = a3
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < he {
		goto ax
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hf
	if hf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ax:
	hg = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hg {
		goto ay
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hh
	if hh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ay:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[204])))
	aI = Fn8283(m, qD)
	a = m.M
	if aI != 0 {
		goto cM
	}
	br = 94
	bs = 0
	bt = aH
n:
	m3 = br
	m4 = bs
	m5 = 0
	m6 = bt
cN:
	m7 = 0
	bu = m3
	bv = m7
	bw = m4
	bx = m7
	by = m5
	bz = m6
	goto r
cM:
	qE = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[218])))
	qF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if hj == 0 {
		goto cO
	}
	qG = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, aI, hi)
	a = m.M
	a4 = qG
cP:
	if a4 != 0 {
		goto cQ
	}
	dY = 0
	K = aI
	L = 94
	N = dY
	O = dY
	P = dY
	Q = aH
	goto f
cO:
	qH = m.Env.PyObject_GetAttr(m, aI, hi)
	a = m.M
	a4 = qH
	goto cP
cQ:
	hk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hk {
		goto az
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hl
	if hl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	b3 = Fn8286(m, aH, a4)
	a = m.M
	if b3 == 0 {
		m8 = a4
		m9 = aH
		goto Z
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hm {
		goto aA
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hn
	if hn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aA:
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aB:
	hq = 0
	hr = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[171])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[219])))
	qK = m.Env.PyDict_SetItem(m, qI, qJ, b3)
	a = m.M
	if !(hq <= qK) {
		F = b3
		G = 94
		H = hq
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hs {
		goto aC
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ht
	if ht != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aC:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = 1
		e = 97
		goto a
	}
	hu = 0
	dZ = 97
	hv = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[220])))
	qM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[194])))
	qN = m.Env.PyDict_SetItem(m, ae, qL, qM)
	a = m.M
	if qN < hu {
		ah = ae
		ai = dZ
		aj = hu
		goto h
	}
	d0 = 0
	hw = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[212])))
	qP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[221])))
	qQ = m.Env.PyDict_SetItem(m, ae, qO, qP)
	a = m.M
	if qQ < d0 {
		ah = ae
		ai = dZ
		aj = d0
		goto h
	}
	cu = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[222])))
	qS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[215])))
	qT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[171])))
	qU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[223])))
	aJ = Fn8285(m, cu+719696, qR, qS, qT, qU)
	a = m.M
	if aJ == 0 {
		ah = ae
		ai = dZ
		aj = d0
		goto h
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = ae
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv + 1
	if cv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	hx = 0
	hy = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[171])))
	qX = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[222])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, aJ)
	a = m.M
	if !(hx <= qY) {
		v = 97
		w = 0
		x = aJ
		y = hx
		goto c
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aD:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = 1
		e = 103
		goto a
	}
	hB = 0
	d1 = 103
	hC = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[224])))
	q0 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[194])))
	q1 = m.Env.PyDict_SetItem(m, af, qZ, q0)
	a = m.M
	if q1 < hB {
		ch = d1
		ci = af
		cj = hB
		goto m
	}
	d2 = 0
	hD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[212])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[194])))
	q4 = m.Env.PyDict_SetItem(m, af, q2, q3)
	a = m.M
	if q4 < d2 {
		ch = d1
		ci = af
		cj = d2
		goto m
	}
	cw = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[225])))
	q6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[215])))
	q7 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[171])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[226])))
	aK = Fn8285(m, cw+719712, q5, q6, q7, q8)
	a = m.M
	if aK == 0 {
		ch = d1
		ci = af
		cj = d2
		goto m
	}
	q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = af
	cx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cx {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx + 1
	if cx == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
E:
	hE = 0
	hF = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[171])))
	rb = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[225])))
	rc = m.Env.PyDict_SetItem(m, ra, rb, aK)
	a = m.M
	if !(hE <= rc) {
		F = aK
		G = 103
		H = hE
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto aE
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aE:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		d = 1
		e = 108
		goto a
	}
	hI = 0
	aL = 108
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[227])))
	rf = m.G12
	rg = m.Env.PyDict_SetItem(m, z, re, rf)
	a = m.M
	if rg < hI {
		ah = z
		ai = aL
		aj = hI
		goto h
	}
	d3 = 0
	hJ = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[228])))
	ri = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[229])))
	rj = m.Env.PyDict_SetItem(m, z, rh, ri)
	a = m.M
	if rj < d3 {
		ah = z
		ai = aL
		aj = d3
		goto h
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		ah = z
		ai = aL
		aj = d3
		goto h
	}
	hK = 0
	hL = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[230])))
	rl = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[194])))
	rm = m.Env.PyDict_SetItem(m, I, rk, rl)
	a = m.M
	if rm < hK {
		T = z
		U = aL
		V = I
		W = hK
		goto g
	}
	hM = 0
	hN = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[227])))
	ro = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[213])))
	rp = m.Env.PyDict_SetItem(m, I, rn, ro)
	a = m.M
	if rp < hM {
		T = z
		U = aL
		V = I
		W = hM
		goto g
	}
	hO = 0
	hP = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[228])))
	rr = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[231])))
	rs = m.Env.PyDict_SetItem(m, I, rq, rr)
	a = m.M
	if rs < hO {
		T = z
		U = aL
		V = I
		W = hO
		goto g
	}
	d4 = 0
	hQ = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[212])))
	ru = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[232])))
	rv = m.Env.PyDict_SetItem(m, I, rt, ru)
	a = m.M
	if rv < d4 {
		T = z
		U = aL
		V = I
		W = d4
		goto g
	}
	cy = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[233])))
	rx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[215])))
	ry = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[171])))
	rz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[234])))
	ar = Fn8285(m, cy+719728, rw, rx, ry, rz)
	a = m.M
	if ar == 0 {
		T = z
		U = aL
		V = I
		W = d4
		goto g
	}
	rA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = z
	hR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hR {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hR + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = I
	hS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hS {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hS + 1
cS:
	hT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hT {
		goto aF
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hU
	if hU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	hV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hV {
		goto aG
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hW
	if hW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	d5 = 0
	hX = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[171])))
	rC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[233])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, ar)
	a = m.M
	if !(d5 <= rD) {
		br = 108
		bs = d5
		bt = ar
		goto n
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hY {
		goto aH
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hZ
	if hZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[195])))
	b4 = Fn8283(m, rF)
	a = m.M
	if b4 == 0 {
		d = 1
		e = 232
		goto a
	}
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[235])))
	b5 = Fn8287(m, b4, rH)
	a = m.M
	if b5 == 0 {
		br = 232
		bs = d5
		bt = b4
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h0 {
		goto aI
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = h1
	if h1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aI:
	h2 = 0
	h3 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[171])))
	rJ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[236])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, b5)
	a = m.M
	if !(h2 <= rK) {
		v = 232
		w = 0
		x = b5
		y = h2
		goto c
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h4 {
		goto aJ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h5
	if h5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aJ:
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[201])))
	b6 = Fn8283(m, rM)
	a = m.M
	if b6 == 0 {
		goto aK
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[236])))
	cz = Fn8283(m, rO)
	a = m.M
	if cz != 0 {
		goto cT
	}
	F = b6
	G = 235
	H = 0
	goto d
aK:
	d = 1
	e = 235
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	b7 = Fn8288(m, b6, b+52, -2147483647)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aL:
	h8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < h8 {
		goto aM
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = h9
	if h9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aM:
	if b7 == 0 {
		goto aK
	}
	b8 = m.Env.PySet_New(m, b7)
	a = m.M
	if b8 == 0 {
		ia = 0
		v = 235
		w = ia
		x = b7
		y = ia
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aN:
	df = 0
	id = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[171])))
	rQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[237])))
	rR = m.Env.PyDict_SetItem(m, rP, rQ, b8)
	a = m.M
	if !(df <= rR) {
		F = b8
		G = 235
		H = df
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aO:
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[191])))
	b9 = Fn8283(m, rT)
	a = m.M
	if b9 == 0 {
		d = 1
		e = 240
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	ih = 240
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		F = b9
		G = ih
		H = df
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ik {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ik + 1
cU:
	f = Fn8289(m, A)
	a = m.M
	if f == 0 {
		d6 = 0
		g = A
		h = ih
		i = df
		j = d6
		k = A
		l = d6
		n = d6
		goto b
	}
	il = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < il {
		goto aQ
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = im
	if im != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aQ:
	o = Fn8290(m, f)
	a = m.M
	if o == 0 {
		v = 240
		w = f
		x = A
		y = 0
		goto c
	}
	dg = 240
	d7 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[238])))
	rU = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[215])))
	rV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[239])))
	c = Fn8291(m, o, f, in, in, rU, rV)
	a = m.M
	if c == 0 {
		d8 = 0
		g = o
		h = dg
		i = d8
		j = f
		k = A
		l = d8
		n = d8
		goto b
	}
	if f == A {
		goto cV
	}
	io = 0
	rW = m.G1
	rX = m.Env.PyDict_SetItemString(m, c, rW+71720, A)
	a = m.M
	if !(io <= rX) {
		g = o
		h = dg
		i = 0
		j = f
		k = A
		l = io
		n = c
		goto b
	}
cV:
	ip = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	ir = 0
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[192])))
	cA = Fn8283(m, rZ)
	a = m.M
	if cA == ir {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a5 = Fn8288(m, cA, b+52, -2147483648)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < is {
		goto aT
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = it
	if it != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aT:
	if a5 == 0 {
		goto aS
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r1 = m.G9
	r2 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[240])))
	if r0 != r1 {
		goto cW
	}
	r3 = m.Env.PyDict_SetItem(m, c, iu, a5)
	a = m.M
	iv = r3
cX:
	iw = 0
	if iw <= iv {
		goto cY
	}
	g = o
	h = 249
	i = 0
	j = f
	k = a5
	l = iw
	n = c
	goto b
aS:
	K = o
	L = 249
	N = 0
	O = f
	P = ir
	Q = c
	goto f
cW:
	r4 = m.Env.PyObject_SetItem(m, c, iu, a5)
	a = m.M
	iv = r4
	goto cX
cY:
	ix = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ix {
		goto aU
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iy
	if iy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aU:
	iz = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[192])))
	cB = Fn8283(m, r6)
	a = m.M
	if cB == iz {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a6 = Fn8288(m, cB, b+52, -2147483648)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iA {
		goto aW
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iB
	if iB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aW:
	if a6 == 0 {
		goto aV
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r8 = m.G9
	r9 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[241])))
	if r7 != r8 {
		goto cZ
	}
	sa = m.Env.PyDict_SetItem(m, c, iC, a6)
	a = m.M
	iD = sa
c0:
	iE = 0
	if iE <= iD {
		goto c1
	}
	g = o
	h = 260
	i = 0
	j = f
	k = a6
	l = iE
	n = c
	goto b
aV:
	K = o
	L = 260
	N = 0
	O = f
	P = iz
	Q = c
	goto f
cZ:
	sb = m.Env.PyObject_SetItem(m, c, iC, a6)
	a = m.M
	iD = sb
	goto c0
c1:
	iF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iF {
		goto aX
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iG
	if iG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aX:
	iH = 0
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[192])))
	cC = Fn8283(m, sd)
	a = m.M
	if cC == iH {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a7 = Fn8288(m, cC, b+52, -2147483648)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iI {
		goto aZ
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iJ
	if iJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aZ:
	if a7 == 0 {
		goto aY
	}
	se = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sf = m.G9
	sg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[242])))
	if se != sf {
		goto c2
	}
	sh = m.Env.PyDict_SetItem(m, c, iK, a7)
	a = m.M
	iL = sh
c3:
	iM = 0
	if iM <= iL {
		goto c4
	}
	g = o
	h = 272
	i = 0
	j = f
	k = a7
	l = iM
	n = c
	goto b
aY:
	K = o
	L = 272
	N = 0
	O = f
	P = iH
	Q = c
	goto f
c2:
	si = m.Env.PyObject_SetItem(m, c, iK, a7)
	a = m.M
	iL = si
	goto c3
c4:
	iN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iN {
		goto a0
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iO
	if iO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a0:
	iP = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[192])))
	cD = Fn8283(m, sk)
	a = m.M
	if cD == iP {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a8 = Fn8288(m, cD, b+52, -2147483648)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iQ {
		goto a2
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iR
	if iR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a2:
	if a8 == 0 {
		goto a1
	}
	sl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sm = m.G9
	sn = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[243])))
	if sl != sm {
		goto c5
	}
	so = m.Env.PyDict_SetItem(m, c, iS, a8)
	a = m.M
	iT = so
c6:
	iU = 0
	if iU <= iT {
		goto c7
	}
	g = o
	h = 285
	i = 0
	j = f
	k = a8
	l = iU
	n = c
	goto b
a1:
	K = o
	L = 285
	N = 0
	O = f
	P = iP
	Q = c
	goto f
c5:
	sp = m.Env.PyObject_SetItem(m, c, iS, a8)
	a = m.M
	iT = sp
	goto c6
c7:
	iV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iV {
		goto a3
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iW
	if iW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a3:
	iX = 0
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[192])))
	cE = Fn8283(m, sr)
	a = m.M
	if cE == iX {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a9 = Fn8288(m, cE, b+52, -2147483648)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iY {
		goto a5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iZ
	if iZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a5:
	if a9 == 0 {
		goto a4
	}
	ss = *(*int32)(unsafe.Add(a, uint32(c)+4))
	st = m.G9
	su = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[244])))
	if ss != st {
		goto c8
	}
	sv = m.Env.PyDict_SetItem(m, c, i0, a9)
	a = m.M
	i1 = sv
c9:
	i2 = 0
	if i2 <= i1 {
		goto da
	}
	g = o
	h = 298
	i = 0
	j = f
	k = a9
	l = i2
	n = c
	goto b
a4:
	K = o
	L = 298
	N = 0
	O = f
	P = iX
	Q = c
	goto f
c8:
	sw = m.Env.PyObject_SetItem(m, c, i0, a9)
	a = m.M
	i1 = sw
	goto c9
da:
	i3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < i3 {
		goto a6
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = i4
	if i4 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a6:
	i5 = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[192])))
	cF = Fn8283(m, sy)
	a = m.M
	if cF == i5 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ba = Fn8288(m, cF, b+52, -2147483648)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i6 {
		goto a8
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i7
	if i7 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a8:
	if ba == 0 {
		goto a7
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sA = m.G9
	sB = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[245])))
	if sz != sA {
		goto db
	}
	sC = m.Env.PyDict_SetItem(m, c, i8, ba)
	a = m.M
	i9 = sC
dc:
	ja = 0
	if ja <= i9 {
		goto dd
	}
	g = o
	h = 310
	i = 0
	j = f
	k = ba
	l = ja
	n = c
	goto b
a7:
	K = o
	L = 310
	N = 0
	O = f
	P = i5
	Q = c
	goto f
db:
	sD = m.Env.PyObject_SetItem(m, c, i8, ba)
	a = m.M
	i9 = sD
	goto dc
dd:
	jb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jb {
		goto a9
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jc
	if jc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a9:
	jd = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[192])))
	cG = Fn8283(m, sF)
	a = m.M
	if cG == jd {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bb = Fn8288(m, cG, b+52, -2147483648)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < je {
		goto bb
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jf
	if jf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bb:
	if bb == 0 {
		goto ba
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sH = m.G9
	sI = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[246])))
	if sG != sH {
		goto de
	}
	sJ = m.Env.PyDict_SetItem(m, c, jg, bb)
	a = m.M
	jh = sJ
df:
	ji = 0
	if ji <= jh {
		goto dg
	}
	g = o
	h = 321
	i = 0
	j = f
	k = bb
	l = ji
	n = c
	goto b
ba:
	K = o
	L = 321
	N = 0
	O = f
	P = jd
	Q = c
	goto f
de:
	sK = m.Env.PyObject_SetItem(m, c, jg, bb)
	a = m.M
	jh = sK
	goto df
dg:
	jj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jj {
		goto bc
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jk
	if jk != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bc:
	jl = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[192])))
	cH = Fn8283(m, sM)
	a = m.M
	if cH == jl {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bc = Fn8288(m, cH, b+52, -2147483648)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jm {
		goto be
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jn
	if jn != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
be:
	if bc == 0 {
		goto bd
	}
	sN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sO = m.G9
	sP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[247])))
	if sN != sO {
		goto dh
	}
	sQ = m.Env.PyDict_SetItem(m, c, jo, bc)
	a = m.M
	jp = sQ
di:
	jq = 0
	if jq <= jp {
		goto dj
	}
	g = o
	h = 327
	i = 0
	j = f
	k = bc
	l = jq
	n = c
	goto b
bd:
	K = o
	L = 327
	N = 0
	O = f
	P = jl
	Q = c
	goto f
dh:
	sR = m.Env.PyObject_SetItem(m, c, jo, bc)
	a = m.M
	jp = sR
	goto di
dj:
	jr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jr {
		goto bf
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = js
	if js != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bf:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		jt = 0
		K = o
		L = 333
		N = jt
		O = f
		P = jt
		Q = c
		goto f
	}
	d9 = 0
	ju = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[212])))
	sT = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[248])))
	sU = m.Env.PyDict_SetItem(m, as, sS, sT)
	a = m.M
	if sU < d9 {
		et = d9
		eu = as
		goto F
	}
	cI = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[249])))
	sW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[215])))
	sX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[171])))
	sY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[250])))
	bd = Fn8285(m, cI+719744, sV, sW, sX, sY)
	a = m.M
	if bd == 0 {
		et = d9
		eu = as
		goto F
	}
	sZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = as
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	if cJ == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ
	if cJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jv
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn8288(m, s1, b+52, -2147483647)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jw {
		goto bg
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jx
	if jx != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bg:
	if be != 0 {
		goto dk
	}
	K = o
	L = 333
	N = 0
	O = f
	P = jv
	Q = c
	goto f
F:
	g = o
	h = 333
	i = 0
	j = f
	k = et
	l = eu
	n = c
	goto b
dk:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s3 = m.G9
	s4 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[252])))
	if s2 != s3 {
		goto dl
	}
	s5 = m.Env.PyDict_SetItem(m, c, jy, be)
	a = m.M
	jz = s5
dm:
	jA = 0
	if jz < jA {
		et = be
		eu = jA
		goto F
	}
	jB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jB {
		goto bh
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jC
	if jC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bh:
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[238])))
	bf = Fn8292(m, o, s8, f, c)
	a = m.M
	if bf == 0 {
		mY = o
		mZ = dg
		m0 = f
		m1 = c
		goto bi
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	jD = 0
	jE = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[171])))
	tb = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[238])))
	tc = m.Env.PyDict_SetItem(m, ta, tb, bf)
	a = m.M
	if jD <= tc {
		goto dn
	}
	g = o
	h = dg
	i = 0
	j = f
	k = bf
	l = jD
	n = c
	goto b
dl:
	s6 = m.Env.PyObject_SetItem(m, c, jy, be)
	a = m.M
	jz = s6
	goto dm
bi:
	m2 = 0
	K = mY
	L = mZ
	N = m2
	O = m0
	P = m2
	Q = m1
	goto f
dn:
	jF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jF {
		goto bj
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jG
	if jG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bj:
	jH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jH {
		goto bk
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jI
	if jI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bk:
	jJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jJ {
		goto bl
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jK
	if jK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	jL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jL {
		goto bm
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jM
	if jM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bm:
	td = m.G15
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = te
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		d = 1
		e = 353
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jN {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jN + 1
do:
	C = Fn8289(m, B)
	a = m.M
	if C == 0 {
		ea = 0
		K = B
		L = 353
		N = ea
		O = B
		P = ea
		Q = ea
		goto f
	}
	jO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jO {
		goto bn
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jP
	if jP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bn:
	X = Fn8290(m, C)
	a = m.M
	if X != 0 {
		goto dp
	}
	mK = 353
	mL = 0
	mM = B
	mN = C
dq:
	mO = 0
	bu = mK
	bv = mO
	bw = mL
	bx = mM
	by = mO
	bz = mN
	goto r
bo:
	mX = 0
	g = X
	h = mV
	i = mW
	j = mX
	k = t
	l = mX
	n = C
	goto b
bp:
	mV = ca
	mW = 0
	goto bo
H:
	g = X
	h = 359
	i = 0
	j = au
	k = t
	l = es
	n = C
	goto b
l:
	mU = 0
	aR = bm
	aS = mU
	aT = bn
	aU = bo
	aV = bp
	aW = mU
	aX = bq
	goto p
bq:
	v = 376
	w = 0
	x = mS
	y = mT
	goto c
s:
	g = al
	h = dl
	i = dm
	j = 0
	k = aP
	l = dn
	n = ag
	goto b
br:
	mR = 0
	dl = el
	dm = mR
	dn = mR
	goto s
t:
	dl = el
	dm = am
	dn = dk
	goto s
o:
	er = 0
	bu = ce
	bv = cf
	bw = er
	bx = er
	by = er
	bz = cg
	goto r
dr:
	mP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mP {
		goto k
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mQ
	if mQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto k
dp:
	ca = 353
	eb = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[253])))
	tf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[215])))
	tg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[254])))
	t = Fn8291(m, X, C, jQ, jQ, tf, tg)
	a = m.M
	if t == 0 {
		mY = X
		mZ = ca
		m0 = B
		m1 = C
		goto bi
	}
	if C == B {
		goto ds
	}
	jR = 0
	th = m.G1
	ti = m.Env.PyDict_SetItemString(m, t, th+71720, B)
	a = m.M
	if !(jR <= ti) {
		g = X
		h = ca
		i = 0
		j = B
		k = t
		l = jR
		n = C
		goto b
	}
ds:
	jS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jS {
		goto bs
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jT
	if jT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bs:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		goto bp
	}
	jU = 0
	jV = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[255])))
	tk = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[236])))
	tl = m.Env.PyDict_SetItem(m, at, tj, tk)
	a = m.M
	if !(jU <= tl) {
		g = X
		h = ca
		i = 0
		j = at
		k = t
		l = jU
		n = C
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tn = m.G9
	to = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[256])))
	if tm != tn {
		goto dt
	}
	tp = m.Env.PyDict_SetItem(m, t, jW, at)
	a = m.M
	jX = tp
du:
	jY = 0
	if jY <= jX {
		goto dv
	}
	g = X
	h = ca
	i = 0
	j = at
	k = t
	l = jY
	n = C
	goto b
dt:
	tq = m.Env.PyObject_SetItem(m, t, jW, at)
	a = m.M
	jX = tq
	goto du
dv:
	jZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jZ {
		goto bt
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j0
	if j0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bt:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		mV = 359
		mW = 0
		goto bo
	}
	j1 = 0
	j2 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[255])))
	ts = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[236])))
	tt = m.Env.PyDict_SetItem(m, au, tr, ts)
	a = m.M
	if tt < j1 {
		es = j1
		goto H
	}
	ec = 0
	j3 = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[212])))
	tv = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[221])))
	tw = m.Env.PyDict_SetItem(m, au, tu, tv)
	a = m.M
	if tw < ec {
		es = ec
		goto H
	}
	cK = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[257])))
	ty = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[215])))
	tz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[171])))
	tA = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[258])))
	av = Fn8285(m, cK+719760, tx, ty, tz, tA)
	a = m.M
	if av == 0 {
		es = ec
		goto H
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = au
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	if cL == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	tC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	tD = m.G9
	tE = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[259])))
	if tC != tD {
		goto dw
	}
	tF = m.Env.PyDict_SetItem(m, t, j4, av)
	a = m.M
	j5 = tF
dx:
	j6 = 0
	if j6 <= j5 {
		goto dy
	}
	g = X
	h = 359
	i = av
	j = 0
	k = t
	l = j6
	n = C
	goto b
dw:
	tG = m.Env.PyObject_SetItem(m, t, j4, av)
	a = m.M
	j5 = tG
	goto dx
dy:
	j7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < j7 {
		goto bu
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j8
	if j8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bu:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[253])))
	bg = Fn8292(m, X, tI, C, t)
	a = m.M
	if bg == 0 {
		goto bp
	}
	tJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	j9 = 0
	ka = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[171])))
	tL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[253])))
	tM = m.Env.PyDict_SetItem(m, tK, tL, bg)
	a = m.M
	if !(j9 <= tM) {
		g = X
		h = ca
		i = bg
		j = 0
		k = t
		l = j9
		n = C
		goto b
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kb {
		goto bv
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kc
	if kc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bv:
	kd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kd {
		goto bw
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ke
	if ke != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bw:
	kf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kf {
		goto bx
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kg
	if kg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bx:
	kh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kh {
		goto by
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ki
	if ki != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
by:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[190])))
	cb = Fn8283(m, tO)
	a = m.M
	if cb == 0 {
		d = 1
		e = 363
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		br = 363
		bs = 0
		bt = cb
		goto n
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kj {
		goto bz
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kk
	if kk != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bz:
	kl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kl {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kl + 1
dz:
	dh = 363
	q = Fn8289(m, D)
	a = m.M
	if q == 0 {
		ed = 0
		K = D
		L = dh
		N = ed
		O = ed
		P = ed
		Q = D
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < km {
		goto bA
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kn
	if kn != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bA:
	r = Fn8290(m, q)
	a = m.M
	if r == 0 {
		an = D
		ao = dh
		ap = 0
		aq = q
		goto i
	}
	ko = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[260])))
	tP = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[215])))
	p = Fn8291(m, r, q, kq, kq, tP, ko)
	a = m.M
	if p == 0 {
		kr = 0
		g = D
		h = dh
		i = kr
		j = kr
		k = q
		l = ko
		n = r
		goto b
	}
	if q == D {
		goto dA
	}
	ks = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, p, tQ+71720, D)
	a = m.M
	if !(ks <= tR) {
		g = D
		h = dh
		i = p
		j = 0
		k = q
		l = ks
		n = r
		goto b
	}
dA:
	kt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kt {
		goto bB
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ku
	if ku != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bB:
	kv = 364
	ee = 0
	tS = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[192])))
	cM = Fn8283(m, tT)
	a = m.M
	if cM == ee {
		bm = kv
		bn = p
		bo = ee
		bp = q
		bq = r
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bh = Fn8288(m, cM, b+52, -2147483648)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kw {
		goto bC
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kx
	if kx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bC:
	if bh == 0 {
		bm = kv
		bn = p
		bo = ee
		bp = q
		bq = r
		goto l
	}
	tU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	tV = m.G9
	tW = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[261])))
	if tU != tV {
		goto dB
	}
	tX = m.Env.PyDict_SetItem(m, p, ky, bh)
	a = m.M
	kz = tX
dC:
	kA = 0
	if kA <= kz {
		goto dD
	}
	g = bh
	h = 364
	i = p
	j = 0
	k = q
	l = kA
	n = r
	goto b
dB:
	tY = m.Env.PyObject_SetItem(m, p, ky, bh)
	a = m.M
	kz = tY
	goto dC
dD:
	kB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kB {
		goto bD
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kC
	if kC != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bD:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		bm = 366
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	ef = 0
	kD = 366
	kE = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[212])))
	t0 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[262])))
	t1 = m.Env.PyDict_SetItem(m, aw, tZ, t0)
	a = m.M
	if !(ef <= t1) {
		g = aw
		h = kD
		i = p
		j = 0
		k = q
		l = ef
		n = r
		goto b
	}
	cN = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[263])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[215])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[171])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[264])))
	ax = Fn8285(m, cN+719776, t2, t3, t4, t5)
	a = m.M
	if ax == 0 {
		g = aw
		h = kD
		i = p
		j = 0
		k = q
		l = ef
		n = r
		goto b
	}
	t6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = aw
	cO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cO + 1
	if cO == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cO
	if cO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
J:
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	t8 = m.G9
	t9 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[265])))
	if t7 != t8 {
		goto dE
	}
	ua = m.Env.PyDict_SetItem(m, p, kF, ax)
	a = m.M
	kG = ua
dF:
	kH = 0
	if kH <= kG {
		goto dG
	}
	aR = 366
	aS = ax
	aT = p
	aU = kH
	aV = q
	aW = 0
	aX = r
	goto p
dE:
	ub = m.Env.PyObject_SetItem(m, p, kF, ax)
	a = m.M
	kG = ub
	goto dF
dG:
	kI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kI {
		goto bE
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kJ
	if kJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bE:
	eg = 369
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		bm = eg
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	eh = 0
	kK = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[212])))
	ud = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[262])))
	ue = m.Env.PyDict_SetItem(m, ay, uc, ud)
	a = m.M
	if !(eh <= ue) {
		aR = eg
		aS = ay
		aT = p
		aU = eh
		aV = q
		aW = 0
		aX = r
		goto p
	}
	cP = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[266])))
	ug = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[215])))
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[171])))
	ui = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[267])))
	az = Fn8285(m, cP+719792, uf, ug, uh, ui)
	a = m.M
	if az == 0 {
		aR = eg
		aS = ay
		aT = p
		aU = eh
		aV = q
		aW = 0
		aX = r
		goto p
	}
	uj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ + 1
	if cQ == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	if cQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	uk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ul = m.G9
	um = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[268])))
	if uk != ul {
		goto dH
	}
	un = m.Env.PyDict_SetItem(m, p, kL, az)
	a = m.M
	kM = un
dI:
	kN = 0
	if kN <= kM {
		goto dJ
	}
	g = az
	h = 369
	i = p
	j = 0
	k = q
	l = kN
	n = r
	goto b
dH:
	uo = m.Env.PyObject_SetItem(m, p, kL, az)
	a = m.M
	kM = uo
	goto dI
dJ:
	kO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kO {
		goto bF
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kP
	if kP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bF:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[260])))
	bi = Fn8292(m, r, uq, q, p)
	a = m.M
	if bi == 0 {
		bm = 363
		bn = p
		bo = 0
		bp = q
		bq = r
		goto l
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	kQ = 0
	kR = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[171])))
	ut = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[260])))
	uu = m.Env.PyDict_SetItem(m, us, ut, bi)
	a = m.M
	if !(kQ <= uu) {
		g = bi
		h = 363
		i = p
		j = 0
		k = q
		l = kQ
		n = r
		goto b
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kS {
		goto bG
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kT
	if kT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kU {
		goto bH
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kV
	if kV != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bH:
	kW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kW {
		goto bI
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kX
	if kX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	kY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kY {
		goto bJ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kZ
	if kZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bJ:
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[260])))
	aM = Fn8283(m, uw)
	a = m.M
	if aM == 0 {
		d = 1
		e = 373
		goto a
	}
	ux = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[261])))
	uy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(uy)+72))
	if k1 == 0 {
		goto dK
	}
	uz = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, aM, k0)
	a = m.M
	bj = uz
dL:
	if bj != 0 {
		goto dM
	}
	k2 = 0
	v = 373
	w = k2
	x = aM
	y = k2
	goto c
dK:
	uA = m.Env.PyObject_GetAttr(m, aM, k0)
	a = m.M
	bj = uA
	goto dL
dM:
	k3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < k3 {
		goto bK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = k4
	if k4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bK:
	ei = 0
	k5 = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[171])))
	uC = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[261])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, bj)
	a = m.M
	if !(ei <= uD) {
		br = 373
		bs = ei
		bt = bj
		goto n
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k6 {
		goto bL
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bL:
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[195])))
	aN = Fn8283(m, uF)
	a = m.M
	if aN == 0 {
		d = 1
		e = 376
		goto a
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[260])))
	aO = Fn8283(m, uH)
	a = m.M
	if aO == 0 {
		br = 376
		bs = ei
		bt = aN
		goto n
	}
	uI = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[261])))
	uJ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(uJ)+72))
	if k9 == 0 {
		goto dN
	}
	uK = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, aO, k8)
	a = m.M
	bk = uK
dO:
	if bk == 0 {
		mS = aO
		mT = aN
		goto bq
	}
	la = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < la {
		goto bM
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lb
	if lb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	cc = Fn8287(m, aN, bk)
	a = m.M
	if cc != 0 {
		goto dP
	}
	m3 = 376
	m4 = bk
	m5 = 0
	m6 = aN
	goto cN
dN:
	uL = m.Env.PyObject_GetAttr(m, aO, k8)
	a = m.M
	bk = uL
	goto dO
dP:
	lc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lc {
		goto bN
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ld
	if ld != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bN:
	le = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bO:
	di = 0
	lg = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[171])))
	uN = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[269])))
	uO = m.Env.PyDict_SetItem(m, uM, uN, cc)
	a = m.M
	if uO < di {
		mS = cc
		mT = di
		goto bq
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lh {
		goto bP
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = li
	if li != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bP:
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[196])))
	cd = Fn8283(m, uQ)
	a = m.M
	if cd == 0 {
		d = 1
		e = 380
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	lj = 380
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == 0 {
		ch = lj
		ci = cd
		cj = di
		goto m
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < lk {
		goto bQ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ll
	if ll != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bQ:
	lm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lm {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = lm + 1
dQ:
	ag = Fn8289(m, E)
	a = m.M
	if ag == 0 {
		bm = lj
		bn = E
		bo = 0
		bp = E
		bq = di
		goto l
	}
	ln = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ln {
		goto bR
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lo
	if lo != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bR:
	aP = Fn8290(m, ag)
	a = m.M
	if aP == 0 {
		ej = 0
		bu = 380
		bv = ej
		bw = E
		bx = ej
		by = ej
		bz = ag
		goto r
	}
	ek = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[270])))
	uR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[215])))
	uS = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[271])))
	al = Fn8291(m, aP, ag, lp, lp, uR, uS)
	a = m.M
	if al == 0 {
		bm = 380
		bn = E
		bo = 0
		bp = aP
		bq = ag
		goto l
	}
	if ag == E {
		goto dR
	}
	lq = 0
	uT = m.G1
	uU = m.Env.PyDict_SetItemString(m, al, uT+71720, E)
	a = m.M
	if !(lq <= uU) {
		dl = 380
		dm = E
		dn = lq
		goto s
	}
dR:
	lr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lr {
		goto bS
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ls
	if ls != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bS:
	el = 380
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		goto br
	}
	lt = 0
	lu = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[272])))
	uW = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[273])))
	uX = m.Env.PyDict_SetItem(m, am, uV, uW)
	a = m.M
	if uX < lt {
		dk = lt
		goto t
	}
	lv = 0
	lw = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[274])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[248])))
	u0 = m.Env.PyDict_SetItem(m, am, uY, uZ)
	a = m.M
	if u0 < lv {
		dk = lv
		goto t
	}
	lx = 0
	ly = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[275])))
	u2 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[276])))
	u3 = m.Env.PyDict_SetItem(m, am, u1, u2)
	a = m.M
	if u3 < lx {
		dk = lx
		goto t
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u5 = m.G9
	u6 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[256])))
	if u4 != u5 {
		goto dS
	}
	u7 = m.Env.PyDict_SetItem(m, al, lz, am)
	a = m.M
	lA = u7
dT:
	lB = 0
	if lA < lB {
		dk = lB
		goto t
	}
	lC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lC {
		goto bT
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lD
	if lD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bT:
	u9 = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[270])))
	bl = Fn8292(m, aP, va, ag, al)
	a = m.M
	if bl == 0 {
		goto br
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lE = 0
	lF = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[171])))
	vd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[270])))
	ve = m.Env.PyDict_SetItem(m, vc, vd, bl)
	a = m.M
	if lE <= ve {
		goto dU
	}
	dl = el
	dm = bl
	dn = lE
	goto s
dS:
	u8 = m.Env.PyObject_SetItem(m, al, lz, am)
	a = m.M
	lA = u8
	goto dT
dU:
	lG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lG {
		goto bU
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lH
	if lH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	lI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lI {
		goto bV
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lJ
	if lJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bV:
	lK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bW:
	lM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < lM {
		goto bX
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lN
	if lN != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bX:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = 1
		e = 404
		goto a
	}
	em = 0
	lO = 404
	lP = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[228])))
	vg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[277])))
	vh = m.Env.PyDict_SetItem(m, R, vf, vg)
	a = m.M
	if vh < em {
		ce = lO
		cf = em
		cg = R
		goto o
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		ce = lO
		cf = em
		cg = R
		goto o
	}
	lQ = 0
	cR = 404
	lR = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[230])))
	vj = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[194])))
	vk = m.Env.PyDict_SetItem(m, J, vi, vj)
	a = m.M
	if vk < lQ {
		v = cR
		w = lQ
		x = J
		y = R
		goto c
	}
	lS = 0
	lT = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[278])))
	vm = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[238])))
	vn = m.Env.PyDict_SetItem(m, J, vl, vm)
	a = m.M
	if vn < lS {
		v = cR
		w = lS
		x = J
		y = R
		goto c
	}
	lU = 0
	lV = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[228])))
	vp = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[231])))
	vq = m.Env.PyDict_SetItem(m, J, vo, vp)
	a = m.M
	if vq < lU {
		v = cR
		w = lU
		x = J
		y = R
		goto c
	}
	en = 0
	lW = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[212])))
	vs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[270])))
	vt = m.Env.PyDict_SetItem(m, J, vr, vs)
	a = m.M
	if vt < en {
		v = cR
		w = en
		x = J
		y = R
		goto c
	}
	cS = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[279])))
	vv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[215])))
	vw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[171])))
	vx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[280])))
	aA = Fn8285(m, cS+719808, vu, vv, vw, vx)
	a = m.M
	if aA == 0 {
		v = cR
		w = en
		x = J
		y = R
		goto c
	}
	vy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+68)) = R
	lX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lX {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = lX + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = J
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = lY + 1
dW:
	lZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lZ {
		goto bY
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l1
	if l1 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bY:
	l2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < l2 {
		goto bZ
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = l3
	if l3 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bZ:
	l4 = 0
	l5 = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[171])))
	vA = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[279])))
	vB = m.Env.PyDict_SetItem(m, vz, vA, aA)
	a = m.M
	if !(l4 <= vB) {
		F = aA
		G = 404
		H = l4
		goto d
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < l6 {
		goto b0
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = l7
	if l7 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = 1
		e = 528
		goto a
	}
	l8 = 0
	cT = 528
	l9 = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[230])))
	vD = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[194])))
	vE = m.Env.PyDict_SetItem(m, S, vC, vD)
	a = m.M
	if vE < l8 {
		ah = S
		ai = cT
		aj = l8
		goto h
	}
	ma = 0
	mb = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[228])))
	vG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[281])))
	vH = m.Env.PyDict_SetItem(m, S, vF, vG)
	a = m.M
	if vH < ma {
		ah = S
		ai = cT
		aj = ma
		goto h
	}
	mc = 0
	md = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[282])))
	vJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[213])))
	vK = m.Env.PyDict_SetItem(m, S, vI, vJ)
	a = m.M
	if vK < mc {
		ah = S
		ai = cT
		aj = mc
		goto h
	}
	eo = 0
	me = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[212])))
	vM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[283])))
	vN = m.Env.PyDict_SetItem(m, S, vL, vM)
	a = m.M
	if vN < eo {
		ah = S
		ai = cT
		aj = eo
		goto h
	}
	cU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[284])))
	vP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[215])))
	vQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[171])))
	vR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[285])))
	aQ = Fn8285(m, cU+719824, vO, vP, vQ, vR)
	a = m.M
	if aQ == 0 {
		ah = S
		ai = cT
		aj = eo
		goto h
	}
	vS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = S
	cV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cV {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cV + 1
	if cV == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cV
	if cV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
L:
	mf = 0
	mg = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[171])))
	vU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[284])))
	vV = m.Env.PyDict_SetItem(m, vT, vU, aQ)
	a = m.M
	if !(mf <= vV) {
		v = 528
		w = 0
		x = aQ
		y = mf
		goto c
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mh {
		goto b1
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mi
	if mi != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b1:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		d = 1
		e = 595
		goto a
	}
	ep = 0
	mj = 595
	mk = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[228])))
	vX = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[229])))
	vY = m.Env.PyDict_SetItem(m, Y, vW, vX)
	a = m.M
	if vY < ep {
		ch = mj
		ci = Y
		cj = ep
		goto m
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ch = mj
		ci = Y
		cj = ep
		goto m
	}
	ml = 0
	dj = 595
	mm = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[230])))
	v0 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[194])))
	v1 = m.Env.PyDict_SetItem(m, Z, vZ, v0)
	a = m.M
	if v1 < ml {
		T = Z
		U = dj
		V = Y
		W = ml
		goto g
	}
	mn = 0
	mo = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[228])))
	v3 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[231])))
	v4 = m.Env.PyDict_SetItem(m, Z, v2, v3)
	a = m.M
	if v4 < mn {
		T = Z
		U = dj
		V = Y
		W = mn
		goto g
	}
	eq = 0
	mp = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[212])))
	v6 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[283])))
	v7 = m.Env.PyDict_SetItem(m, Z, v5, v6)
	a = m.M
	if v7 < eq {
		T = Z
		U = dj
		V = Y
		W = eq
		goto g
	}
	cW = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[286])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[215])))
	wa = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[171])))
	wb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[287])))
	aB = Fn8285(m, cW+719840, v8, v9, wa, wb)
	a = m.M
	if aB == 0 {
		T = Z
		U = dj
		V = Y
		W = eq
		goto g
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = Y
	mq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < mq {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = mq + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = Z
	mr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = mr + 1
dY:
	ms = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ms {
		goto b2
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = mt
	if mt != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
b2:
	mu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mu {
		goto b3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mv
	if mv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	mw = 0
	mx = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[171])))
	we = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[286])))
	wf = m.Env.PyDict_SetItem(m, wd, we, aB)
	a = m.M
	if !(mw <= wf) {
		br = 595
		bs = mw
		bt = aB
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < my {
		goto b4
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz
	if mz != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
b4:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	mA = 0
	cX = 1
	mB = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[288])))
	wh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[289])))
	wi = m.Env.PyDict_SetItem(m, aa, wg, wh)
	a = m.M
	if wi < mA {
		ce = cX
		cf = mA
		cg = aa
		goto o
	}
	mC = 0
	mD = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[290])))
	wk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[289])))
	wl = m.Env.PyDict_SetItem(m, aa, wj, wk)
	a = m.M
	if wl < mC {
		ce = cX
		cf = mC
		cg = aa
		goto o
	}
	mE = 0
	mF = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[291])))
	wn = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[292])))
	wo = m.Env.PyDict_SetItem(m, aa, wm, wn)
	a = m.M
	if wo < mE {
		ce = cX
		cf = mE
		cg = aa
		goto o
	}
	mG = 0
	mH = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[293])))
	wq = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[294])))
	wr = m.Env.PyDict_SetItem(m, aa, wp, wq)
	a = m.M
	if wr < mG {
		ce = cX
		cf = mG
		cg = aa
		goto o
	}
	mI = 0
	mJ = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[171])))
	wt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[295])))
	wu = m.Env.PyDict_SetItem(m, ws, wt, aa)
	a = m.M
	if mI <= wu {
		goto dr
	}
	mK = cX
	mL = 0
	mM = mI
	mN = aa
	goto dq
b9:
	wC = m.Env.PyErr_Occurred(m)
	a = m.M
	if wC != 0 {
		goto k
	}
	wD = m.G1
	wE = m.G3
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	m.Env.PyErr_SetString(m, wF, wD+33195)
	a = m.M
	goto k
cb:
	nI = 0
	goto cc
}
