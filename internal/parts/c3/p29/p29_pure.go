//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p28"
	"unsafe"
)

func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3300(m *base.Module) int32 {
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
	d = Fn3205(m, oo, C, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	if d != 0 {
		goto cL
	}
	nT = C
	nU = eW + 2168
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
	Fn3208(m, t6+39196, q, p)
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
	e = Fn3205(m, op, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	if e == 0 {
		nT = cm
		nU = eX + 2168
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
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+58385, b+16)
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
	cd = t2 + 2168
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
	oG = m.G32
	if fg == oG {
		goto c4
	}
	oH = m.G31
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
	oX = m.G31
	if fQ == oX {
		goto c9
	}
	oY = m.G32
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
	o3 = m.G31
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
	su = m.G32
	if la == su {
		goto de
	}
	sv = m.G31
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
	lT = sY + 2168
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
	oW = Fn3302(m, oV)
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
	oR = Fn3301(m)
	a = m.M
	if oR != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	fx = m.G1
	if aO != 0 {
		goto dp
	}
	fy = 20997
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fx + fy
	oS = m.G26
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_Format(m, oT, fx+42843, b+112)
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
	oK = m.G26
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, oJ+99663, b+80)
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
	fo = 20997
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fn + fo
	oN = m.G26
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, fn+42843, b+96)
	a = m.M
	goto r
du:
	fo = 100125
	goto dv
dp:
	fy = 100125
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
	fV = oZ + 2168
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
	fV = o0 + 2168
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
	O = pd + 2168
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
	o6 = m.G27
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = Fn3262(m, f0, o7)
	a = m.M
	if o8 != 0 {
		goto dB
	}
	lW = o5 + 2168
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
	po = m.G9
	if B == po {
		goto bq
	}
	pp = m.G10
	if B == pp {
		goto bq
	}
	pq = m.G5
	if B != pq {
		goto dC
	}
bq:
	pr = m.G9
	gp = base.B2i32(B == pr)
dD:
	if gp == 0 {
		goto dE
	}
	l = B
dF:
	gu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	py = m.G31
	if gu == py {
		goto dG
	}
	pz = m.G32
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
	pD = m.G10
	pE = m.G9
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
	pG = m.G31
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
	pT = m.G14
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
	p = p9 + 2168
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
	O = pi + 2168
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
	bo = Fn3214(m, pk, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	if bo == 0 {
		N = dF
		O = dG + 2168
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
		O = pn + 2168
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
	O = ps + 2168
	P = 209
	goto b
dE:
	cv = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cv
	pt = m.G1
	if cv == 0 {
		N = 0
		O = pt + 2168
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
	gz = pA + 2168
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
	gz = pB + 2168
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
	Fn3209(m, a0, b+216, b+212, b+208)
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
	r3 = m.G14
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
	Fn3210(m, a0, sh, si, sj)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn3195(m, sk)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	sl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn3195(m, sl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aF
	sm = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn3195(m, sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aF
	sn = m.G1
	k = aF
	p = sn + 2168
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
	gV = pM + 2168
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
	pJ = m.G27
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	pL = Fn3262(m, gG, pK)
	a = m.M
	if pL != 0 {
		goto ep
	}
	k = 0
	p = pI + 2168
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
		gV = pP + 2168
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
	rI = m.G14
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
	p = rX + 2168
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
	rE = m.G23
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
	bN = Fn3214(m, bM, jX, jY)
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
	Fn3208(m, qW+39196, ar, as)
	a = m.M
	Fn3209(m, bz, b+200, b+204, b+196)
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
	q4 = m.G14
	if q3 == q4 {
		H = cI
		goto eL
	}
	ik = Fn3303(m, cI, q2)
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
	Fn3209(m, bI, b+172, b+176, b+180)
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
	au = rr + 2168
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
	qU = m.G23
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
	qV = Fn3214(m, bF, h4, h2)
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
	qD = m.G18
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
	au = qr + 2168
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
	g5 = Fn3272(m, p3)
	a = m.M
	p4 = m.G1
	if g4 <= g5 {
		goto fd
	}
	k = g4
	p = p4 + 2168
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
	p = qe + 2168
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
	as = qo + 2168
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
	qu = Fn3216(m, aC, at)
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
	au = qz + 2168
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
	qB = m.G21
	dX = base.B2i32(at == qB)
	goto bZ
bV:
	dY = Fn3222(m, dS)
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
	qI = m.G18
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_GivenExceptionMatches(m, hP, qJ)
	a = m.M
	if qK == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fA:
	hQ = Fn3222(m, dZ)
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
	rk = m.G24
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	m.Env.PyErr_SetString(m, rl, rj+44540)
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
	q8 = m.G14
	if q7 == q8 {
		T = cJ
		goto b8
	}
	il = Fn3303(m, cJ, q6)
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
	rd = *(*int32)(unsafe.Add(a, uint32(d4+313648+d5<<2)))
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
	kf = Fn3272(m, rS)
	a = m.M
	rT = m.G1
	if ke <= kf {
		goto fV
	}
	k = ke
	p = rT + 2168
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
	p = st + 2168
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
	kM = Fn3272(m, sd)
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
	lT = tb + 2168
	lU = lM
	goto dl
cm:
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s7 = m.G34
	if eB == s7 {
		c7 = aH
		c8 = aI
		goto A
	}
	s8 = m.G12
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
	lD = 20997
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ez + lD
	sV = m.G26
	sW = *(*int32)(unsafe.Add(a, uint32(sV)))
	sX = m.Env.PyErr_Format(m, sW, ez+42843, b+64)
	a = m.M
	N = ew
	O = ez + 2168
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
	O = sF + 2168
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
	sx = m.G26
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	sz = m.Env.PyErr_Format(m, sy, lh+99663, b+32)
	a = m.M
	lW = lh + 2168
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
		O = sA + 2168
		P = li
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	er = m.G1
	if b0 != 0 {
		goto gq
	}
	lj = 20997
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = er + lj
	sB = m.G26
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_Format(m, sC, er+42843, b+48)
	a = m.M
	N = eq
	O = er + 2168
	P = li
	goto b
gq:
	lj = 100125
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
	sI = Fn3301(m)
	a = m.M
	if sI == ew {
		goto gi
	}
	N = ew
	O = sH + 2168
	P = c6
	goto b
gt:
	sJ = m.G1
	lu = 0
	sK = m.T0[ev].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	sL = Fn3302(m, sK)
	a = m.M
	if !(lu <= sL) {
		lX = L
		lY = sJ + 2168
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
	sP = m.G34
	if ex == sP {
		goto ac
	}
	sQ = m.G12
	if ex != sQ {
		goto gu
	}
	if n != b1 {
		goto ac
	}
	b2 = 1
	goto aO
gu:
	sR = m.G14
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
	lD = 100125
	goto gk
dk:
	sZ = m.G9
	if ad == sZ {
		goto cq
	}
	s0 = m.G10
	if ad == s0 {
		goto cq
	}
	s1 = m.G5
	if ad != s1 {
		goto gv
	}
cq:
	s2 = m.G9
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
	eE = s4 + 2168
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
	s9 = m.G14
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
	tc = m.G9
	if ae == tc {
		goto cs
	}
	td = m.G10
	if ae == td {
		goto cs
	}
	te = m.G5
	if ae != te {
		goto gx
	}
cs:
	tf = m.G9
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
	eE = th + 2168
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
	ts = m.G21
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
	ty = m.G21
	if a8 == ty {
		b4 = db
		goto m
	}
	goto l
gD:
	mC = m.G1
	Fn3208(m, mC+39196, 192, mC+2168)
	a = m.M
	Fn3209(m, ai, b+196, b+204, b+220)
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
	Fn3209(m, ca, b+192, b+188, b+184)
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
	b5 = Fn3214(m, tL, b+148, -2147483647)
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
	b6 = Fn3214(m, tN, b+148, -2147483647)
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
	b7 = Fn3214(m, tP, b+148, -2147483647)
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
	b8 = Fn3214(m, tR, b+148, -2147483647)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = eS + 12034
	tV = m.G39
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_Format(m, tW, eS+7102, b)
	a = m.M
	cc = 0
	cd = eS + 2168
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
		cd = t3 + 2168
		ce = bd
		goto o
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nS
	t4 = m.G1
	if nS != 0 {
		cc = dr
		cd = t4 + 2168
		ce = bd
		goto o
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	t5 = m.G1
	cc = dr
	cd = t5 + 2168
	ce = bd
	goto o
}
func Fn8244(m *base.Module, l0 int32) int32 {
	a := m.M
	var dz, d, dA, bM, dB, dC, dD, bN, bO, J, U, bP, bQ, bR, bS, bT int32
	var bU, V, dE, dF, dG, dH, W, bV, X, bW, dI, bX, Y, dJ, bY, dK int32
	var bZ, b0, b1, b2, b3, b4, b5, Z, j, C, b6, b7, aa, dL, dM, u int32
	var K, q, dN, dO, b8, b9, dP, ca, cb, ab, D, dQ, dR, ac, L, ad int32
	var ae, N, O, af, P, ag, ah, dS, dT, cc, cd, Q, dU, R, ce, cf int32
	var dV, cg, ch, dW, ci, cj, dX, ck, cl, cm, ai, r, s, dY, dZ, d0 int32
	var cn, d1, co, d2, cp, d3, cq, d4, cr, d5, cs, d6, aj, ak, d7, d8 int32
	var ct, cu, d9, ea, cv, E, cw, cx, cy, cz, eb, ec, cA, ed, ee, ef int32
	var eg, al, eh, ei, ej, ek, am, el, em, cB, en, eo, l, an, ep, eq int32
	var v, er, es, et, cC, w, ao, cD, eu, ev, ew, cE, cF, cG, ex, ey int32
	var t, cH, ez, cI, x, eA, eB, eC, cJ, cK, cL, cM, e, eD, eE, eF int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, y, cN, cO, ff, fg, fh, cP, cQ, ap, fi, fj, fk, fl int32
	var aq, fm, fn, fo, fp, ar, fq, fr, fs, ft, as, fu, fv, fw, fx, at int32
	var fy, fz, fA, fB, au, fC, fD, fE, fF, av, fG, fH, fI, fJ, aw, fK int32
	var fL, fM, fN, ax, fO, fP, fQ, fR, ay, fS, fT, fU, fV, az, fW, fX int32
	var fY, fZ, aA, f0, f1, f2, f3, aB, f4, f5, f6, f7, aC, f8, f9, ga int32
	var gb, aD, gc, gd, ge, gf, aE, gg, gh, gi, gj, aF, gk, gl, gm, gn int32
	var aG, gp, gq, gr, gs, aH, gt, gu, gv, gw, aI, gx, gy, gz, gA, aJ int32
	var gB, gC, gD, gE, aK, gF, gG, gH, gI, aL, gJ, gK, gL, gM, aM, gN int32
	var gO, gP, gQ, aN, gR, gS, gT, gU, aO, gV, gW, gX, gY, aP, gZ, g0 int32
	var g1, g2, aQ, g3, g4, g5, g6, aR, g7, g8, g9, ha, aS, hb, hc, hd int32
	var he, aT, hf, hg, hh, hi, aU, hj, hk, hl, hm, aV, hn, ho, hp, hq int32
	var aW, hr, hs, ht, hu, aX, hv, hw, hx, hy, aY, hz, hA, hB, hC, aZ int32
	var hD, hE, hF, hG, a0, hH, hI, hJ, hK, a1, hL, hM, hN, hO, a2, hP int32
	var hQ, hR, hS, a3, hT, hU, hV, hW, a4, hX, hY, hZ, h0, a5, h1, h2 int32
	var h3, h4, a6, h5, h6, h7, h8, a7, h9, ia, ib, ic, a8, id, ie, ig int32
	var ih, a9, ii, ij, ik, il, ba, im, in, io, ip, bb, iq, ir, is, it int32
	var bc, iu, iv, iw, ix, bd, iy, iz, iA, iB, be, iC, iD, iE, iF, bf int32
	var iG, iH, iI, iJ, bg, iK, iL, iM, iN, bh, iO, iP, iQ, iR, bi, iS int32
	var iT, iU, iV, bj, iW, iX, iY, iZ, bk, i0, i1, i2, i3, bl, i4, i5 int32
	var i6, i7, bm, i8, i9, ja, jb, bn, jc, jd, je, jf, bo, jg, jh, ji int32
	var jj, bp, jk, jl, jm, jn, bq, jo, jp, jq, jr, br, js, jt, ju, jv int32
	var bs, jw, jx, jy, jz, bt, jA, jB, jC, jD, bu, jE, jF, jG, jH, bv int32
	var jI, jJ, jK, jL, bw, jM, jN, jO, jP, bx, jQ, jR, jS, jT, by, jU int32
	var jV, jW, jX, bz, jY, jZ, j0, j1, bA, j2, j3, j4, j5, bB, j6, j7 int32
	var j8, j9, bC, ka, kb, kc, kd, bD, ke, kf, kg, kh, bE, ki, kj, kk int32
	var kl, i, cR, S, cS, km, kn, ko, cT, cU, kp, kq, kr, cV, cW, ks int32
	var kt, ku, cX, cY, kv, kw, kx, cZ, c0, ky, kz, kA, c1, c2, k, c3 int32
	var bF, c4, kB, kC, kD, c5, kE, kF, kG, F, kH, kI, kJ, kK, o, kL int32
	var G, c6, kM, kN, kO, c7, c8, n, c9, da, kP, kQ, kR, H, kS, kT int32
	var kU, kV, p, kW, I, db, dc, kX, kY, kZ, dd, de, z, df, dg, k0 int32
	var k1, k2, dh, di, f, g, h, dj, dk, A, B, dl, dm, dn, bG, bH int32
	var do, dp, k3, k4, k5, bI, bJ, dq, dr, ds, dt, b, c, k6, du, k7 int32
	var k8, bK, dv, T, k9, dw, dx, la, lb, lc, ld, le, lf, dy, bL int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv int64
	var lw, lx, ly, lz int64
	_, _, _ = dI, kL, kW
	dz = m.G0
	d = dz - 368
	m.G0 = d
	dA = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[31])))
	if bM == 0 {
		goto x
	}
	if bM != l0 {
		goto y
	}
	bL = 0
h:
	m.G0 = d + 368
	return bL
x:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
z:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[31]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32]))) = J
	U = 0
	if J != 0 {
		goto A
	}
	b = U
	c = 1
a:
	k6 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[31])))
	if du == 0 {
		goto B
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[32])))
	if b^1|base.B2i32(k8 == 0) != 0 {
		T = du
		goto C
	}
	bK = m.G1
	Fn8253(m, bK+11402, c, bK+937)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	if dv == 0 {
		goto c
	}
	T = dv
C:
	k9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[31]))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dx
	if dx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[31])))
	if lf != 0 {
		goto D
	}
	dy = -1
E:
	bL = dy
	goto h
y:
	dB = m.G1
	dC = m.G6
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+94718)
	a = m.M
	bL = -1
	goto h
A:
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bP + 1
F:
	bQ = m.G1
	bR = m.Env.PyImport_AddModuleRef(m, bQ+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33]))) = bR
	if bR == 0 {
		b = U
		c = 1
		goto a
	}
	bS = m.G1
	bT = m.Env.PyImport_AddModuleRef(m, bS+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[34]))) = bT
	if bT == 0 {
		b = U
		c = 1
		goto a
	}
	bU = 0
	V = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	dF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	dG = m.Env.PyObject_SetAttrString(m, dE, V+80526, dF)
	a = m.M
	if !(bU <= dG) {
		b = bU
		c = 1
		goto a
	}
	dH = m.G7
	W = *(*int32)(unsafe.Add(a, uint32(dH)))
	if W&-65536 == 51314688 {
		goto G
	}
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(W) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(W)>>(uint(bV)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X + 11407
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X + 43845
	bW = d + 48
	dI = m.Env.PyOS_snprintf(m, bW, int32(200), X+65154, d+bV)
	a = m.M
	bX = 1
	Y = 0
	dJ = m.Env.PyErr_WarnEx(m, Y, bW, bX)
	a = m.M
	if dJ < Y {
		b = Y
		c = bX
		goto a
	}
G:
	bY = 0
	dK = m.G1
	bZ = m.Env.PyTuple_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[35]))) = bZ
	if bZ == 0 {
		b = bY
		c = 1
		goto a
	}
	b0 = 0
	b1 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, b1+100125, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[36]))) = b2
	if b2 == 0 {
		b = b0
		c = 1
		goto a
	}
	b3 = 0
	b4 = m.G1
	b5 = m.Env.PyUnicode_FromStringAndSize(m, b4+100125, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37]))) = b5
	if b5 == 0 {
		b = b3
		c = 1
		goto a
	}
	Z = 0
	j = m.Env.PyBytes_FromStringAndSize(m, Z, int32(2577))
	a = m.M
	if j == Z {
		b = Z
		c = 1
		goto a
	}
	C = j + 16
	b6 = 0
	b7 = b6
	aa = b6
H:
	dL = m.G1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL+463488+aa))))
	u = b7
	K = dM | 65280
	q = aa + 1
I:
	if K&1 == 0 {
		goto J
	}
	dN = m.G1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN+463488+q))))
	*(*uint8)(unsafe.Add(a, uint32(C+u))) = uint8(dO)
	b8 = 1
	N = u + b8
	O = q + b8
K:
	if 2577 <= uint32(N) {
		goto L
	}
	if K&512 == 0 {
		b7 = N
		aa = O
		goto H
	}
	u = N
	K = int32(uint32(K) >> 1)
	q = O
	goto I
L:
	if O != 1767 {
		goto M
	}
	af = 0
	P = af
	ag = af
	ah = af
N:
	dS = m.G1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+462992+P))))
	cc = dT & 63
	cd = 0
	Q = m.Env.PyUnicode_DecodeUTF8(m, C+ah, cc, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	if Q == cd {
		R = Q
		goto i
	}
	if uint32(ag) < 8 {
		R = Q
		goto i
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = dU
i:
	if R != 0 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	b = 0
	c = 1
	goto a
J:
	b9 = q + 2
	dP = m.G1
	ca = dP + 463488 + q
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	ab = cb & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ca+1))))
	if cb <= -1 {
		goto P
	}
	ac = b9
	L = D
	ad = ab
k:
	ae = L + 3
	if ae == 0 {
		goto Q
	}
	base.MemoryCopy(m, C+u, C+(u-(ad+L))+-3, ae)
Q:
	N = ae + u
	O = ac
	goto K
P:
	if !(base.I32_extend8_s(D) < 0) {
		ac = b9
		L = D & 31
		ad = D<<2&384 + ab
		goto k
	}
	dQ = m.G1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+463488+q+2))))
	ac = q + 3
	L = dR
	ad = D<<7&16256 + ab
	goto k
l:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	b = ds
	c = dt
	goto a
M:
	k3 = m.G1
	k4 = m.G6
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	m.Env.PyErr_SetString(m, k5, k3+64376)
	a = m.M
	bI = 0
	bJ = 1
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dq {
		b = bI
		c = bJ
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dr
	if dr != 0 {
		b = bI
		c = bJ
		goto a
	}
	ds = bI
	dt = bJ
	goto l
R:
	dW = m.G1
	ci = C + cg
	cj = m.Env.PyBytes_FromStringAndSize(m, ci, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[38]))) = cj
	if cj == 0 {
		goto m
	}
	dX = m.G1
	ck = m.Env.PyBytes_FromStringAndSize(m, ci+28, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[39]))) = ck
	if ck == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cl {
		goto n
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cm
	if cm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = 96
S:
	r = 0
	s = 1
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+905636+ai)))
	d0 = m.Env.PyObject_Hash(m, dZ)
	a = m.M
	if d0 == -1 {
		b = r
		c = s
		goto a
	}
	cn = ai + 4
	if cn != 600 {
		ai = cn
		goto S
	}
	d1 = m.G1
	co = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[40]))) = co
	if co == 0 {
		b = r
		c = s
		goto a
	}
	d2 = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[41]))) = cp
	if cp == 0 {
		b = r
		c = s
		goto a
	}
	d3 = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[42]))) = cq
	if cq == 0 {
		b = r
		c = s
		goto a
	}
	d4 = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[43]))) = cr
	if cr == 0 {
		b = r
		c = s
		goto a
	}
	d5 = m.G1
	cs = m.Env.PyLong_FromLong(m, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[44]))) = cs
	if cs == 0 {
		b = r
		c = s
		goto a
	}
	d6 = m.G1
	aj = d6 + 906256
	ak = -148
T:
	d7 = m.G1
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(d7+465264+ak+148))))
	ct = m.Env.PyLong_FromLong(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = ct
	if ct == 0 {
		b = r
		c = s
		goto a
	}
	cu = ak + 2
	if cu != 0 {
		aj = aj + 4
		ak = cu
		goto T
	}
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 != 0 {
		goto d
	}
	ea = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ea
	cv = 1
	E = m.Env.PyTuple_Pack(m, cv, d)
	a = m.M
	if E == 0 {
		goto U
	}
	cw = m.G1
	cx = Fn8245(m, 0, cw+779008, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[45]))) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		cA = cx
		goto V
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	eb = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[45])))
	cA = ec
V:
	if cA != 0 {
		goto o
	}
U:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto o
	}
	b = 1
	c = cv
	goto a
O:
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(dV+905636+P+96))) = R
	cg = ah + cc
	ch = ag + 1
	if ch != 124 {
		P = P + 4
		ag = ch
		ah = cg
		goto N
	}
	goto R
m:
	bG = 0
	bH = 1
	do = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < do {
		b = bG
		c = bH
		goto a
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp == 0 {
		ds = bG
		dt = bH
		goto l
	}
	b = bG
	c = bH
	goto a
d:
	dn = 1
	b = dn
	c = dn
	goto a
o:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee != 0 {
		goto d
	}
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[46])))
	if eg == 0 {
		goto X
	}
	al = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	ei = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	ej = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[48])))
	ek = m.Env.PyObject_SetAttr(m, eh, ei, ej)
	a = m.M
	if ek < 0 {
		goto d
	}
X:
	am = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if am == 0 {
		goto d
	}
	el = m.G1
	em = m.Env.PyDict_GetItemString(m, am, el+11407)
	a = m.M
	if em != 0 {
		goto Y
	}
	cB = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[31])))
	eo = m.Env.PyDict_SetItemString(m, am, cB+11407, en)
	a = m.M
	if eo < 0 {
		goto d
	}
Y:
	l = m.G1
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = an
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52]))) = l + 906216
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[53]))) = l + 906188
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54]))) = l + 906176
	ep = Fn8246(m)
	a = m.M
	if ep < 0 {
		goto d
	}
	eq = Fn8247(m)
	a = m.M
	if eq < 0 {
		goto d
	}
	v = 1
	er = Fn8248(m)
	a = m.M
	if !(0 <= er) {
		b = v
		c = 1
		goto a
	}
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[55])))
	cC = 0
	w = Fn8249(m, et, cC, cC)
	a = m.M
	if w == 0 {
		b = v
		c = 11
		goto a
	}
	ao = 0
	cD = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[32])))
	ev = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[55])))
	ew = m.Env.PyDict_SetItem(m, eu, ev, w)
	a = m.M
	if ao <= ew {
		goto Z
	}
	f = w
	g = ao
	h = 11
b:
	dj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dj {
		goto p
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dk
	if dk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		b = v
		c = h
		goto a
	}
	A = g
	B = h
e:
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dl {
		b = v
		c = B
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dm
	if dm != 0 {
		b = v
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	b = v
	c = B
	goto a
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	cG = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[57])))
	t = Fn8249(m, ey, d+48, 1)
	a = m.M
	if t == 0 {
		b = 1
		c = 13
		goto a
	}
	cH = 13
	ez = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[56])))
	x = Fn8250(m, t, cI)
	a = m.M
	if x == 0 {
		f = t
		g = ao
		h = cH
		goto b
	}
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[32])))
	eC = m.Env.PyDict_SetItem(m, eB, cI, x)
	a = m.M
	if !(0 <= eC) {
		f = t
		g = x
		h = cH
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		goto r
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		goto s
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	e = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eD
	lg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = lm
	eE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eF
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(d)+116)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(d)+140)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(d)+164)) = lt
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = eH
	lu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(d)+180)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = lv
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = eI
	lw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(d)+200)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = lz
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(d)+260)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = fe
	y = Fn8251(m, d+48, 78)
	a = m.M
	if y == 0 {
		b = 1
		c = 15
		goto a
	}
	cN = 0
	cO = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[116])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, y)
	a = m.M
	if !(cN <= fh) {
		f = y
		g = cN
		h = 15
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
t:
	ap = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	fj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	fk = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[41])))
	fl = m.Env.PyDict_SetItem(m, fi, fj, fk)
	a = m.M
	if !(0 <= fl) {
		b = 1
		c = 96
		goto a
	}
	aq = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[32])))
	fn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[59])))
	fo = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[42])))
	fp = m.Env.PyDict_SetItem(m, fm, fn, fo)
	a = m.M
	if !(0 <= fp) {
		b = 1
		c = 97
		goto a
	}
	ar = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	fr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[117])))
	fs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[43])))
	ft = m.Env.PyDict_SetItem(m, fq, fr, fs)
	a = m.M
	if !(0 <= ft) {
		b = 1
		c = 98
		goto a
	}
	as = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	fw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[44])))
	fx = m.Env.PyDict_SetItem(m, fu, fv, fw)
	a = m.M
	if !(0 <= fx) {
		b = 1
		c = 99
		goto a
	}
	at = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	fz = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	fA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	fB = m.Env.PyDict_SetItem(m, fy, fz, fA)
	a = m.M
	if !(0 <= fB) {
		b = 1
		c = 100
		goto a
	}
	au = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	fD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	fE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[120])))
	fF = m.Env.PyDict_SetItem(m, fC, fD, fE)
	a = m.M
	if !(0 <= fF) {
		b = 1
		c = 101
		goto a
	}
	av = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	fH = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[121])))
	fI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122])))
	fJ = m.Env.PyDict_SetItem(m, fG, fH, fI)
	a = m.M
	if !(0 <= fJ) {
		b = 1
		c = 102
		goto a
	}
	aw = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[32])))
	fL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[62])))
	fM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	fN = m.Env.PyDict_SetItem(m, fK, fL, fM)
	a = m.M
	if !(0 <= fN) {
		b = 1
		c = 103
		goto a
	}
	ax = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[32])))
	fP = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[124])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[125])))
	fR = m.Env.PyDict_SetItem(m, fO, fP, fQ)
	a = m.M
	if !(0 <= fR) {
		b = 1
		c = 104
		goto a
	}
	ay = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[32])))
	fT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[63])))
	fU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[126])))
	fV = m.Env.PyDict_SetItem(m, fS, fT, fU)
	a = m.M
	if !(0 <= fV) {
		b = 1
		c = 105
		goto a
	}
	az = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	fX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[127])))
	fY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[128])))
	fZ = m.Env.PyDict_SetItem(m, fW, fX, fY)
	a = m.M
	if !(0 <= fZ) {
		b = 1
		c = 106
		goto a
	}
	aA = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[64])))
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[129])))
	f3 = m.Env.PyDict_SetItem(m, f0, f1, f2)
	a = m.M
	if !(0 <= f3) {
		b = 1
		c = 107
		goto a
	}
	aB = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[32])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[131])))
	f7 = m.Env.PyDict_SetItem(m, f4, f5, f6)
	a = m.M
	if !(0 <= f7) {
		b = 1
		c = 108
		goto a
	}
	aC = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[65])))
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[132])))
	gb = m.Env.PyDict_SetItem(m, f8, f9, ga)
	a = m.M
	if !(0 <= gb) {
		b = 1
		c = 109
		goto a
	}
	aD = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[32])))
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[133])))
	ge = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[134])))
	gf = m.Env.PyDict_SetItem(m, gc, gd, ge)
	a = m.M
	if !(0 <= gf) {
		b = 1
		c = 110
		goto a
	}
	aE = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[32])))
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66])))
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[135])))
	gj = m.Env.PyDict_SetItem(m, gg, gh, gi)
	a = m.M
	if !(0 <= gj) {
		b = 1
		c = 111
		goto a
	}
	aF = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[32])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[67])))
	gm = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[136])))
	gn = m.Env.PyDict_SetItem(m, gk, gl, gm)
	a = m.M
	if !(0 <= gn) {
		b = 1
		c = 112
		goto a
	}
	aG = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	gq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[68])))
	gr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[137])))
	gs = m.Env.PyDict_SetItem(m, gp, gq, gr)
	a = m.M
	if !(0 <= gs) {
		b = 1
		c = 113
		goto a
	}
	aH = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[32])))
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[138])))
	gv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[139])))
	gw = m.Env.PyDict_SetItem(m, gt, gu, gv)
	a = m.M
	if !(0 <= gw) {
		b = 1
		c = 114
		goto a
	}
	aI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[32])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[69])))
	gz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	gA = m.Env.PyDict_SetItem(m, gx, gy, gz)
	a = m.M
	if !(0 <= gA) {
		b = 1
		c = 115
		goto a
	}
	aJ = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[141])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[142])))
	gE = m.Env.PyDict_SetItem(m, gB, gC, gD)
	a = m.M
	if !(0 <= gE) {
		b = 1
		c = 116
		goto a
	}
	aK = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[32])))
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[143])))
	gI = m.Env.PyDict_SetItem(m, gF, gG, gH)
	a = m.M
	if !(0 <= gI) {
		b = 1
		c = 117
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[32])))
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[144])))
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[145])))
	gM = m.Env.PyDict_SetItem(m, gJ, gK, gL)
	a = m.M
	if !(0 <= gM) {
		b = 1
		c = 118
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[32])))
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[146])))
	gQ = m.Env.PyDict_SetItem(m, gN, gO, gP)
	a = m.M
	if !(0 <= gQ) {
		b = 1
		c = 119
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[32])))
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[147])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[148])))
	gU = m.Env.PyDict_SetItem(m, gR, gS, gT)
	a = m.M
	if !(0 <= gU) {
		b = 1
		c = 120
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[32])))
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[72])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[149])))
	gY = m.Env.PyDict_SetItem(m, gV, gW, gX)
	a = m.M
	if !(0 <= gY) {
		b = 1
		c = 121
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[32])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[150])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[151])))
	g2 = m.Env.PyDict_SetItem(m, gZ, g0, g1)
	a = m.M
	if !(0 <= g2) {
		b = 1
		c = 122
		goto a
	}
	aQ = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	g4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[152])))
	g6 = m.Env.PyDict_SetItem(m, g3, g4, g5)
	a = m.M
	if !(0 <= g6) {
		b = 1
		c = 123
		goto a
	}
	aR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[32])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[153])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	ha = m.Env.PyDict_SetItem(m, g7, g8, g9)
	a = m.M
	if !(0 <= ha) {
		b = 1
		c = 124
		goto a
	}
	aS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[32])))
	hc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[74])))
	hd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[155])))
	he = m.Env.PyDict_SetItem(m, hb, hc, hd)
	a = m.M
	if !(0 <= he) {
		b = 1
		c = 125
		goto a
	}
	aT = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[32])))
	hg = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[156])))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[157])))
	hi = m.Env.PyDict_SetItem(m, hf, hg, hh)
	a = m.M
	if !(0 <= hi) {
		b = 1
		c = 126
		goto a
	}
	aU = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[32])))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[75])))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[158])))
	hm = m.Env.PyDict_SetItem(m, hj, hk, hl)
	a = m.M
	if !(0 <= hm) {
		b = 1
		c = 127
		goto a
	}
	aV = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[32])))
	ho = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[76])))
	hp = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[159])))
	hq = m.Env.PyDict_SetItem(m, hn, ho, hp)
	a = m.M
	if !(0 <= hq) {
		b = 1
		c = 128
		goto a
	}
	aW = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	hs = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[77])))
	ht = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[160])))
	hu = m.Env.PyDict_SetItem(m, hr, hs, ht)
	a = m.M
	if !(0 <= hu) {
		b = 1
		c = 129
		goto a
	}
	aX = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
	hw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[161])))
	hx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[162])))
	hy = m.Env.PyDict_SetItem(m, hv, hw, hx)
	a = m.M
	if !(0 <= hy) {
		b = 1
		c = 130
		goto a
	}
	aY = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[32])))
	hA = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[78])))
	hB = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[163])))
	hC = m.Env.PyDict_SetItem(m, hz, hA, hB)
	a = m.M
	if !(0 <= hC) {
		b = 1
		c = 131
		goto a
	}
	aZ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[32])))
	hE = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[164])))
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[165])))
	hG = m.Env.PyDict_SetItem(m, hD, hE, hF)
	a = m.M
	if !(0 <= hG) {
		b = 1
		c = 132
		goto a
	}
	a0 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[32])))
	hI = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[79])))
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[166])))
	hK = m.Env.PyDict_SetItem(m, hH, hI, hJ)
	a = m.M
	if !(0 <= hK) {
		b = 1
		c = 133
		goto a
	}
	a1 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[32])))
	hM = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[80])))
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[167])))
	hO = m.Env.PyDict_SetItem(m, hL, hM, hN)
	a = m.M
	if !(0 <= hO) {
		b = 1
		c = 134
		goto a
	}
	a2 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[32])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[168])))
	hR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[169])))
	hS = m.Env.PyDict_SetItem(m, hP, hQ, hR)
	a = m.M
	if !(0 <= hS) {
		b = 1
		c = 135
		goto a
	}
	a3 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[32])))
	hU = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[81])))
	hV = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[170])))
	hW = m.Env.PyDict_SetItem(m, hT, hU, hV)
	a = m.M
	if !(0 <= hW) {
		b = 1
		c = 136
		goto a
	}
	a4 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[32])))
	hY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[171])))
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[172])))
	h0 = m.Env.PyDict_SetItem(m, hX, hY, hZ)
	a = m.M
	if !(0 <= h0) {
		b = 1
		c = 137
		goto a
	}
	a5 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[32])))
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[173])))
	h4 = m.Env.PyDict_SetItem(m, h1, h2, h3)
	a = m.M
	if !(0 <= h4) {
		b = 1
		c = 138
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[32])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[174])))
	h7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[175])))
	h8 = m.Env.PyDict_SetItem(m, h5, h6, h7)
	a = m.M
	if !(0 <= h8) {
		b = 1
		c = 139
		goto a
	}
	a7 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[32])))
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[83])))
	ib = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[176])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		b = 1
		c = 140
		goto a
	}
	a8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[32])))
	ie = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[177])))
	ig = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[178])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		b = 1
		c = 141
		goto a
	}
	a9 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[32])))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[84])))
	ik = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[179])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		b = 1
		c = 142
		goto a
	}
	ba = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[32])))
	in = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	io = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	ip = m.Env.PyDict_SetItem(m, im, in, io)
	a = m.M
	if !(0 <= ip) {
		b = 1
		c = 143
		goto a
	}
	bb = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[32])))
	ir = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[86])))
	is = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[181])))
	it = m.Env.PyDict_SetItem(m, iq, ir, is)
	a = m.M
	if !(0 <= it) {
		b = 1
		c = 144
		goto a
	}
	bc = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	iv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[87])))
	iw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[182])))
	ix = m.Env.PyDict_SetItem(m, iu, iv, iw)
	a = m.M
	if !(0 <= ix) {
		b = 1
		c = 145
		goto a
	}
	bd = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[32])))
	iz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	iA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[183])))
	iB = m.Env.PyDict_SetItem(m, iy, iz, iA)
	a = m.M
	if !(0 <= iB) {
		b = 1
		c = 146
		goto a
	}
	be = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
	iD = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[89])))
	iE = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[184])))
	iF = m.Env.PyDict_SetItem(m, iC, iD, iE)
	a = m.M
	if !(0 <= iF) {
		b = 1
		c = 147
		goto a
	}
	bf = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[32])))
	iH = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[90])))
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[185])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		b = 1
		c = 148
		goto a
	}
	bg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[32])))
	iL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[91])))
	iM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[186])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		b = 1
		c = 149
		goto a
	}
	bh = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[32])))
	iP = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[92])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[187])))
	iR = m.Env.PyDict_SetItem(m, iO, iP, iQ)
	a = m.M
	if !(0 <= iR) {
		b = 1
		c = 150
		goto a
	}
	bi = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[32])))
	iT = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	iU = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[188])))
	iV = m.Env.PyDict_SetItem(m, iS, iT, iU)
	a = m.M
	if !(0 <= iV) {
		b = 1
		c = 151
		goto a
	}
	bj = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[32])))
	iX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[94])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[189])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if !(0 <= iZ) {
		b = 1
		c = 152
		goto a
	}
	bk = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[32])))
	i1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[95])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[190])))
	i3 = m.Env.PyDict_SetItem(m, i0, i1, i2)
	a = m.M
	if !(0 <= i3) {
		b = 1
		c = 153
		goto a
	}
	bl = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[32])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[96])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[191])))
	i7 = m.Env.PyDict_SetItem(m, i4, i5, i6)
	a = m.M
	if !(0 <= i7) {
		b = 1
		c = 154
		goto a
	}
	bm = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[32])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	ja = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[192])))
	jb = m.Env.PyDict_SetItem(m, i8, i9, ja)
	a = m.M
	if !(0 <= jb) {
		b = 1
		c = 155
		goto a
	}
	bn = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
	jd = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[98])))
	je = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[193])))
	jf = m.Env.PyDict_SetItem(m, jc, jd, je)
	a = m.M
	if !(0 <= jf) {
		b = 1
		c = 156
		goto a
	}
	bo = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[32])))
	jh = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	ji = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[194])))
	jj = m.Env.PyDict_SetItem(m, jg, jh, ji)
	a = m.M
	if !(0 <= jj) {
		b = 1
		c = 157
		goto a
	}
	bp = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[32])))
	jl = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	jm = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[195])))
	jn = m.Env.PyDict_SetItem(m, jk, jl, jm)
	a = m.M
	if !(0 <= jn) {
		b = 1
		c = 158
		goto a
	}
	bq = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	jp = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[101])))
	jq = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[196])))
	jr = m.Env.PyDict_SetItem(m, jo, jp, jq)
	a = m.M
	if !(0 <= jr) {
		b = 1
		c = 166
		goto a
	}
	br = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[32])))
	jt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[102])))
	ju = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[197])))
	jv = m.Env.PyDict_SetItem(m, js, jt, ju)
	a = m.M
	if !(0 <= jv) {
		b = 1
		c = 167
		goto a
	}
	bs = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[32])))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[198])))
	jz = m.Env.PyDict_SetItem(m, jw, jx, jy)
	a = m.M
	if !(0 <= jz) {
		b = 1
		c = 168
		goto a
	}
	bt = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[32])))
	jB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[104])))
	jC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[199])))
	jD = m.Env.PyDict_SetItem(m, jA, jB, jC)
	a = m.M
	if !(0 <= jD) {
		b = 1
		c = 169
		goto a
	}
	bu = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[32])))
	jF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[105])))
	jG = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[200])))
	jH = m.Env.PyDict_SetItem(m, jE, jF, jG)
	a = m.M
	if !(0 <= jH) {
		b = 1
		c = 170
		goto a
	}
	bv = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[32])))
	jJ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[106])))
	jK = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[201])))
	jL = m.Env.PyDict_SetItem(m, jI, jJ, jK)
	a = m.M
	if !(0 <= jL) {
		b = 1
		c = 171
		goto a
	}
	bw = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[32])))
	jN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[107])))
	jO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[202])))
	jP = m.Env.PyDict_SetItem(m, jM, jN, jO)
	a = m.M
	if !(0 <= jP) {
		b = 1
		c = 172
		goto a
	}
	bx = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	jR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[108])))
	jS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[203])))
	jT = m.Env.PyDict_SetItem(m, jQ, jR, jS)
	a = m.M
	if !(0 <= jT) {
		b = 1
		c = 173
		goto a
	}
	by = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[32])))
	jV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[109])))
	jW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[204])))
	jX = m.Env.PyDict_SetItem(m, jU, jV, jW)
	a = m.M
	if !(0 <= jX) {
		b = 1
		c = 174
		goto a
	}
	bz = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[110])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[205])))
	j1 = m.Env.PyDict_SetItem(m, jY, jZ, j0)
	a = m.M
	if !(0 <= j1) {
		b = 1
		c = 175
		goto a
	}
	bA = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[32])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[111])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[206])))
	j5 = m.Env.PyDict_SetItem(m, j2, j3, j4)
	a = m.M
	if !(0 <= j5) {
		b = 1
		c = 176
		goto a
	}
	bB = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[32])))
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[112])))
	j8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[207])))
	j9 = m.Env.PyDict_SetItem(m, j6, j7, j8)
	a = m.M
	if !(0 <= j9) {
		b = 1
		c = 177
		goto a
	}
	bC = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[32])))
	kb = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[113])))
	kc = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
	kd = m.Env.PyDict_SetItem(m, ka, kb, kc)
	a = m.M
	if !(0 <= kd) {
		b = 1
		c = 178
		goto a
	}
	bD = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	kg = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[209])))
	kh = m.Env.PyDict_SetItem(m, ke, kf, kg)
	a = m.M
	if !(0 <= kh) {
		b = 1
		c = 179
		goto a
	}
	bE = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[32])))
	kj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[115])))
	kk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[210])))
	kl = m.Env.PyDict_SetItem(m, ki, kj, kk)
	a = m.M
	if !(0 <= kl) {
		b = 1
		c = 180
		goto a
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		b = 1
		c = 183
		goto a
	}
	cR = 0
	S = 183
	cS = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[211])))
	kn = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[165])))
	ko = m.Env.PyDict_SetItem(m, i, km, kn)
	a = m.M
	if ko < cR {
		f = i
		g = cR
		h = S
		goto b
	}
	cT = 0
	cU = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[212])))
	kq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[166])))
	kr = m.Env.PyDict_SetItem(m, i, kp, kq)
	a = m.M
	if kr < cT {
		f = i
		g = cT
		h = S
		goto b
	}
	cV = 0
	cW = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[213])))
	kt = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[169])))
	ku = m.Env.PyDict_SetItem(m, i, ks, kt)
	a = m.M
	if ku < cV {
		f = i
		g = cV
		h = S
		goto b
	}
	cX = 0
	cY = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[214])))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[175])))
	kx = m.Env.PyDict_SetItem(m, i, kv, kw)
	a = m.M
	if kx < cX {
		f = i
		g = cX
		h = S
		goto b
	}
	cZ = 0
	c0 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[32])))
	kz = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[215])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, i)
	a = m.M
	if !(cZ <= kA) {
		f = i
		g = cZ
		h = 182
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c1 {
		goto u
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c2
	if c2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = 1
		c = 190
		goto a
	}
	c3 = 0
	bF = 190
	c4 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[216])))
	kC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[217])))
	kD = m.Env.PyDict_SetItem(m, k, kB, kC)
	a = m.M
	if kD < c3 {
		f = k
		g = c3
		h = bF
		goto b
	}
	c5 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[218])))
	kF = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[219])))
	kG = m.Env.PyDict_SetItem(m, k, kE, kF)
	a = m.M
	if !(0 <= kG) {
		f = k
		g = 0
		h = bF
		goto b
	}
	F = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[220])))
	kI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[221])))
	kJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	kK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[222])))
	o = Fn8252(m, F+778976, kH, kI, kJ, kK)
	a = m.M
	if o == 0 {
		f = k
		g = 0
		h = bF
		goto b
	}
	kL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = k
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
	if G == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	c6 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[32])))
	kN = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[220])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, o)
	a = m.M
	if !(0 <= kO) {
		A = o
		B = 190
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 210
		goto a
	}
	c9 = 210
	da = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[218])))
	kQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[223])))
	kR = m.Env.PyDict_SetItem(m, n, kP, kQ)
	a = m.M
	if kR < 0 {
		A = n
		B = c9
		goto e
	}
	H = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[224])))
	kT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[221])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[32])))
	kV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[225])))
	p = Fn8252(m, H+778992, kS, kT, kU, kV)
	a = m.M
	if p == 0 {
		A = n
		B = c9
		goto e
	}
	kW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = n
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	if I == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	db = 0
	dc = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[32])))
	kY = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[224])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, p)
	a = m.M
	if !(db <= kZ) {
		f = p
		g = db
		h = 210
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto w
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto d
	}
	df = 0
	dg = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	k1 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[226])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, z)
	a = m.M
	if !(df <= k2) {
		f = z
		g = df
		h = 1
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = di
	if di != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
B:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto c
	}
	lb = m.G1
	lc = m.G3
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	m.Env.PyErr_SetString(m, ld, lb+11402)
	a = m.M
	goto c
D:
	dy = 0
	goto E
}
func Fn8883(m *base.Module) int32 {
	a := m.M
	var us, b, jU, ut, hu, uu, dA, jV, jW, uv, uw, ux, jX, ay, uy, jY int32
	var uz, jZ, uA, uB, N, j0, j1, j2, uC, dB, uD, uE, hv, uF, uG, uH int32
	var j3, az, uI, uJ, uK, uL, uM, hw, j4, j5, j6, uN, dC, j7, j8, hx int32
	var uO, uP, ae, j9, ka, uQ, uR, O, kb, kc, uS, uT, uU, uV, kd, ke int32
	var uW, hy, uX, dD, kf, kg, uY, uZ, u0, kh, aA, u1, ki, u2, kj, u3 int32
	var u4, P, kk, kl, u5, dE, u6, u7, hz, u8, u9, va, km, aB, vb, vc int32
	var vd, ve, vf, hA, kn, ko, kp, vg, dF, kq, kr, ks, vh, hB, vi, dG int32
	var kt, ku, vj, vk, vl, kv, br, vm, vn, kw, kx, ky, kz, vo, hC, vp int32
	var dH, kA, kB, vq, vr, vs, kC, aC, vt, kD, vu, kE, vv, vw, dI, kF int32
	var kG, kH, vx, hD, vy, dJ, kI, kJ, vz, vA, vB, kK, aD, vC, kL, vD int32
	var kM, vE, vF, bs, kN, kO, kP, vG, vH, kQ, kR, kS, kT, vI, fk, vJ int32
	var am, kU, kV, vK, vL, vM, kW, aE, vN, kX, vO, kY, vP, vQ, aF, af int32
	var kZ, k0, k1, vR, vS, k2, vT, vU, vV, ag, an, k3, k4, k5, k6, vW int32
	var vX, k7, j, k8, hE, k9, la, lb, lc, vY, vZ, ld, le, fl, lf, v0 int32
	var hF, fm, lg, v1, lh, hG, li, lj, dK, v2, v3, v4, v5, hH, lk, ll int32
	var lm, v6, v7, v8, fn, ln, fo, lo, hI, lp, lq, lr, ls, hJ, dL, dM int32
	var dN, lt, lu, Q, lv, lw, v9, wa, fp, cw, lx, wb, cx, wc, dO, ly int32
	var wd, we, aQ, lz, lA, lB, lC, lD, lE, dP, dQ, dR, lF, lG, lH, lI int32
	var lJ, wf, wg, wh, lK, aG, wi, lL, wj, lM, wk, wl, aH, ao, lN, lO int32
	var wm, wn, hK, hL, lP, lQ, lR, lS, lT, dS, cy, lU, lV, i, lW, lX int32
	var lY, lZ, l0, wo, wp, l1, l2, fq, l3, wq, hM, fr, l4, wr, hN, fs int32
	var l5, ws, hO, ft, l6, wt, l7, hP, l8, l9, dT, wu, wv, ww, wx, hQ int32
	var ma, mb, mc, wy, wz, wA, fu, md, fv, me, fw, mf, fx, mg, hR, mh int32
	var mi, mj, mk, ml, mm, hS, dU, dV, dW, dX, dY, mn, mo, B, mp, mq int32
	var wB, wC, cz, bt, fy, wD, hT, aR, mr, wE, bu, wF, cA, wG, dZ, ms int32
	var wH, wI, cB, mt, mu, mv, mw, mx, my, mz, mA, ap, I, aq, ar, J int32
	var mB, hU, wJ, wK, aS, wL, mC, wM, mD, wN, wO, bv, bw, mE, mF, mG int32
	var wP, wQ, cC, cD, mH, mI, mJ, mK, wR, mL, wS, mM, wT, wU, bx, mN int32
	var wV, wW, aI, cE, mO, mP, mQ, mR, wX, mS, wY, mT, wZ, w0, by, mU int32
	var w1, w2, mV, cF, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, cG int32
	var cH, d0, d1, cI, m7, m8, m9, w3, w4, w5, w6, w7, na, d, f, c int32
	var e, g, h, fz, w8, w9, nb, xa, xb, aT, xc, nc, xd, nd, xe, xf int32
	var bz, ne, nf, ng, nh, xg, xh, ni, nj, nk, xi, hV, nl, xj, xk, K int32
	var nm, nn, no, xl, xm, aU, xn, xo, hW, hX, np, nq, nr, ns, d2, hY int32
	var nt, nu, xp, xq, W, nv, nw, nx, ny, nz, v, nA, cJ, nB, xr, xs int32
	var xt, nC, nD, xu, xv, xw, nE, nF, xx, xy, xz, nG, nH, xA, xB, xC int32
	var nI, nJ, xD, xE, xF, hZ, xG, nK, xH, fA, nL, nM, nN, nO, ah, d3 int32
	var xI, xJ, nP, cK, xK, nQ, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int32
	var xV, fB, nR, nS, nT, xW, xX, cL, nU, xY, xZ, nV, nW, nX, h0, cM int32
	var nY, x0, x1, nZ, n0, n1, x2, h1, n2, x3, x4, L, n3, n4, h2, ai int32
	var x5, x6, n5, n6, n7, x7, h3, fC, n8, aV, n9, x8, x9, R, oa, ob int32
	var h4, ya, oc, od, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, fD int32
	var ym, h5, fE, oe, S, of, og, oh, yn, yo, yp, yq, yr, ys, yt, T int32
	var h6, yu, oi, oj, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, fF int32
	var yG, fG, h7, ok, as, yH, yI, ol, yJ, yK, om, on, oo, op, oq, at int32
	var h8, or, os, ot, ou, ov, ow, X, ox, oy, yL, yM, yN, oz, oA, yO int32
	var yP, yQ, yR, yS, aW, yT, oB, yU, oC, yV, yW, bA, oD, oE, oF, oG int32
	var U, oH, oI, oJ, h9, yX, oK, oL, yY, yZ, y0, y1, y2, y3, y4, y5 int32
	var y6, y7, y8, fH, y9, fI, ia, oM, aX, za, zb, cN, oN, oO, oP, fJ int32
	var oQ, oR, oS, fK, oT, aJ, oU, ib, oV, oW, zc, zd, cO, oX, ze, zf int32
	var oY, oZ, o0, o1, zg, zh, cP, zi, zj, z, d4, o2, o3, o4, zk, zl int32
	var d5, d6, o5, o6, ic, id, o7, o8, bB, d7, fL, fM, o9, pa, pb, pc int32
	var pd, ie, pe, pf, zm, zn, cQ, pg, zo, zp, ph, pi, pj, zq, ig, pk int32
	var zr, zs, aK, pl, pm, ih, zt, zu, Y, pn, po, zv, pp, zw, aj, pq int32
	var pr, zx, zy, C, zz, zA, zB, zC, ps, pt, pu, ii, pv, pw, zD, zE int32
	var cR, px, zF, zG, py, pz, pA, zH, zI, aY, zJ, pB, zK, pC, zL, zM int32
	var bC, pD, pE, pF, zN, zO, pG, pH, pI, zP, zQ, aZ, zR, zS, ij, ik int32
	var pJ, pK, pL, pM, d8, il, pN, pO, a0, pP, pQ, zT, pR, zU, pS, zV int32
	var zW, bD, pT, pU, pV, zX, zY, aL, pW, pX, pY, pZ, zZ, z0, a1, z1 int32
	var p0, z2, p1, z3, z4, a2, cS, p2, p3, p4, p5, z5, z6, a3, z7, p6 int32
	var z8, p7, z9, Aa, aM, p8, p9, Ab, qa, Ac, qb, Ad, Ae, d9, qc, qd int32
	var qe, qf, ak, im, Af, Ag, A, qg, Ah, Ai, a4, Aj, Ak, in, io, qh int32
	var qi, qj, qk, ea, ql, qm, ip, eb, qn, qo, Al, Am, qp, k, qq, qr int32
	var fN, qs, An, Ao, qt, qu, fO, qv, Ap, iq, fP, qw, Aq, qx, ir, qy int32
	var qz, ec, Ar, As, At, Au, is, qA, qB, qC, Av, Aw, Ax, fQ, qD, fR int32
	var qE, it, qF, qG, qH, iu, qI, ed, ee, ef, qJ, qK, V, qL, qM, Ay int32
	var Az, fS, cT, qN, AA, cU, AB, eg, qO, AC, AD, qP, qQ, qR, qS, qT int32
	var qU, bE, bF, bG, qV, qW, qX, qY, qZ, fT, q0, a5, a6, a7, AE, AF int32
	var AG, AH, AI, iv, iw, ix, q1, q2, AJ, AK, AL, AM, AN, bH, bI, bJ int32
	var bK, fU, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var rh, ri, rj, iy, AO, AP, fV, rk, rl, rm, fW, eh, ei, ej, ek, el int32
	var em, en, eo, ep, rn, ro, rp, rq, rr, iz, eq, rs, rt, ru, rv, rw int32
	var rx, er, iA, es, ry, rz, rA, rB, rC, rD, fX, et, au, iB, AQ, rE int32
	var AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, fY, iC, iD, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, aN, A2, A3, rN, A4, A5, rO, rP, rQ, rR int32
	var rS, iE, iF, rT, rU, rV, rW, bL, rX, rY, rZ, r0, fZ, r1, r2, r3 int32
	var eu, w, x, D, E, F, G, H, y, a8, r4, r5, r6, A6, iG, A7 int32
	var A8, ev, r7, r8, A9, iH, Ba, Bb, cV, r9, sa, Bc, Bd, iI, sb, sc int32
	var iJ, sd, se, sf, sg, sh, si, sj, sk, sl, sm, a9, ba, bb, bc, bd int32
	var ew, iK, iL, iM, iN, iO, iP, iQ, sn, so, sp, sq, f0, iR, iS, iT int32
	var iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, f1, f2, f3, f4, f5 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, sr, i5, i6, i7, ss, st, Be int32
	var Bf, Bg, Bh, Bi, gf, gg, gh, gi, gj, l, su, sv, sw, Bj, i8, Bk int32
	var ex, sx, sy, Bl, Bm, Bn, sz, aO, Bo, sA, Bp, sB, Bq, Br, i9, Z int32
	var sC, sD, av, aw, gk, sE, aa, sF, sG, ab, ac, ad, al, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sH, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, sI, sJ, ja, jb int32
	var jc, jd, aP, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW int32
	var ey, b0, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, sX, sY int32
	var je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, gC, gD, gE int32
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, sZ, s0, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, s1, s2, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, s3, eX int32
	var s4, ax, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti int32
	var tj, tk, tl, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, tm, tn, eY, eZ, e0, hh, e1, e2, e3, e4, e5, e6, ch int32
	var e7, e8, e9, fa, to, tp, tq, jr, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, tr, ts, ci, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, tt, tu, tv, dl, js, jt, dm, n, o, p, q int32
	var r, s, t, u, fb, fc, fd, fe, ff, fg, fh, fi, fj, tw, tx, ty int32
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, t3, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, jS, jT, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, t4, t5, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh int32
	var ui, uj, uk, ul, um, un, uo, up, uq, ur, cv int32
	_, _, _, _, _, _, _, _, _, _, _ = v5, v8, wx, wA, w7, yr, Au, Ax, AI, AN, Bi
	us = m.G0
	b = us - 224
	m.G0 = b
	jU = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[227])))
	hu = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[228])))
	uu = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, ut, hu, uu)
	a = m.M
	if dA == 0 {
		goto cJ
	}
	jV = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jV {
		ay = dA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jV + 1
	ay = dA
ap:
	uy = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[229])))
	uz = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jZ == 0 {
		goto cK
	}
	uA = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, ay, jY)
	a = m.M
	N = uA
cL:
	j0 = 0
	if N != 0 {
		goto cM
	}
	jb = ay
	jc = j0
	jd = 671
aq:
	aP = 0
	sK = aP
	sL = jb
	sM = aP
	sN = jc
	sO = jd
	sP = aP
	sQ = aP
	sR = aP
	sS = aP
	sT = aP
	sU = aP
	sV = aP
cN:
	sW = 0
	ey = sK
	b0 = sL
	ez = sM
	eA = sN
	eB = sO
	eC = sW
	eD = sW
	eE = sP
	eF = sQ
	eG = sR
	eH = sS
	eI = sT
	eJ = sU
	eK = sV
o:
	sX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sX {
		goto ar
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sY
	if sY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ar:
	je = ey
	jf = eA
	jg = eB
	jh = eC
	ji = eK
	jj = eD
	jk = ez
	jl = eE
	jm = eF
	jn = eG
	jo = eH
	jp = eI
	jq = eJ
cO:
	if jh == 0 {
		eL = je
		eM = jf
		eN = jg
		eO = ji
		eP = jj
		eQ = jk
		eR = jl
		eS = jm
		eT = jn
		eU = jo
		eV = jp
		eW = jq
		goto A
	}
	gC = je
	gD = jf
	gE = jg
	gF = jh
	gG = ji
	gH = jj
	gI = jk
	gJ = jl
	gK = jm
	gL = jn
	gM = jo
	gN = jp
	gO = jq
cP:
	sZ = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sZ {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = s0
	if s0 != 0 {
		eL = gC
		eM = gD
		eN = gE
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gO
		goto A
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
	eL = gC
	eM = gD
	eN = gE
	eO = gG
	eP = gH
	eQ = gI
	eR = gJ
	eS = gK
	eT = gL
	eU = gM
	eV = gN
	eW = gO
A:
	if eP == 0 {
		cW = eL
		cX = eM
		cY = eN
		cZ = eO
		c0 = eQ
		c1 = eR
		c2 = eS
		c3 = eT
		c4 = eU
		c5 = eV
		c6 = eW
		goto p
	}
	gP = eL
	gQ = eM
	gR = eN
	gS = eO
	gT = eP
	gU = eQ
	gV = eR
	gW = eS
	gX = eT
	gY = eU
	gZ = eV
	g0 = eW
cQ:
	s1 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < s1 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = s2
	if s2 != 0 {
		cW = gP
		cX = gQ
		cY = gR
		cZ = gS
		c0 = gU
		c1 = gV
		c2 = gW
		c3 = gX
		c4 = gY
		c5 = gZ
		c6 = g0
		goto p
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	cW = gP
	cX = gQ
	cY = gR
	cZ = gS
	c0 = gU
	c1 = gV
	c2 = gW
	c3 = gX
	c4 = gY
	c5 = gZ
	c6 = g0
p:
	be = 0
	if cW == be {
		b1 = be
		b2 = be
		b3 = cX
		b4 = cY
		b5 = cZ
		b6 = c0
		b7 = c1
		b8 = c2
		b9 = c3
		ca = c4
		cb = c5
		cc = c6
		cd = be
		ce = be
		cf = be
		cg = be
		goto j
	}
	bf = cW
	bg = cX
	bh = cY
	bi = cZ
	bj = c0
	bk = c1
	bl = c2
	bm = c3
	bn = c4
	bo = c5
	bp = c6
	bq = be
k:
	s3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if s3 <= 1073741823 {
		goto cR
	}
	eX = 0
	b1 = eX
	b2 = eX
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = eX
	ce = eX
	cf = eX
	cg = bq
j:
	if b5 == 0 {
		eY = b1
		eZ = b2
		e0 = b3
		hh = b4
		e1 = b6
		e2 = b7
		e3 = b8
		e4 = b9
		e5 = ca
		e6 = cb
		ch = cc
		e7 = cd
		e8 = ce
		e9 = cf
		fa = cg
		goto B
	}
	g1 = b1
	g2 = b2
	g3 = b3
	g4 = b4
	g5 = b5
	g6 = b6
	g7 = b7
	g8 = b8
	g9 = b9
	ha = ca
	hb = cb
	hc = cc
	hd = cd
	he = ce
	hf = cf
	hg = cg
cS:
	tm = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < tm {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = tn
	if tn != 0 {
		eY = g1
		eZ = g2
		e0 = g3
		hh = g4
		e1 = g6
		e2 = g7
		e3 = g8
		e4 = g9
		e5 = ha
		e6 = hb
		ch = hc
		e7 = hd
		e8 = he
		e9 = hf
		fa = hg
		goto B
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	eY = g1
	eZ = g2
	e0 = g3
	hh = g4
	e1 = g6
	e2 = g7
	e3 = g8
	e4 = g9
	e5 = ha
	e6 = hb
	ch = hc
	e7 = hd
	e8 = he
	e9 = hf
	fa = hg
B:
	if ch == 0 {
		goto C
	}
	to = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < to {
		goto C
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = tp
	if tp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
C:
	tq = m.G1
	Fn8768(m, tq+39629, hh, tq+2674)
	a = m.M
	jr = 0
	if eZ == jr {
		ci = eY
		hi = e0
		hj = jr
		hk = e1
		hl = e2
		hm = e3
		hn = e4
		ho = e5
		hp = e6
		hq = e7
		hr = e8
		hs = e9
		ht = fa
		goto D
	}
	c7 = eY
	c8 = eZ
	c9 = e0
	da = jr
	db = e1
	dc = e2
	dd = e3
	de = e4
	df = e5
	dg = e6
	dh = e7
	di = e8
	dj = e9
	dk = fa
E:
	tr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < tr {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ts
	if ts != 0 {
		ci = c7
		hi = c9
		hj = da
		hk = db
		hl = dc
		hm = dd
		hn = de
		ho = df
		hp = dg
		hq = dh
		hr = di
		hs = dj
		ht = dk
		goto D
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	ci = c7
	hi = c9
	hj = da
	hk = db
	hl = dc
	hm = dd
	hn = de
	ho = df
	hp = dg
	hq = dh
	hr = di
	hs = dj
	ht = dk
D:
	tt = 0
	if ci == tt {
		goto F
	}
	tu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tu {
		goto F
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = tv
	if tv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
F:
	jH = tt
	jI = hi
	jJ = hj
	jK = hk
	jL = hl
	jM = hm
	jN = hn
	jO = ho
	jP = hp
	jQ = hq
	jR = hr
	jS = hs
	jT = ht
cT:
	if jI == 0 {
		cj = jH
		ck = jJ
		cl = jK
		cm = jL
		cn = jM
		co = jN
		cp = jO
		cq = jP
		cr = jQ
		cs = jR
		ct = jS
		cu = jT
		goto G
	}
	dn = jH
	do = jI
	dp = jJ
	dq = jK
	dr = jL
	ds = jM
	dt = jN
	du = jO
	dv = jP
	dw = jQ
	dx = jR
	dy = jS
	dz = jT
H:
	t4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < t4 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = t5
	if t5 != 0 {
		cj = dn
		ck = dp
		cl = dq
		cm = dr
		cn = ds
		co = dt
		cp = du
		cq = dv
		cr = dw
		cs = dx
		ct = dy
		cu = dz
		goto G
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	cj = dn
	ck = dp
	cl = dq
	cm = dr
	cn = ds
	co = dt
	cp = du
	cq = dv
	cr = dw
	cs = dx
	ct = dy
	cu = dz
G:
	if cl == 0 {
		goto I
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < t6 {
		goto I
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = t7
	if t7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
I:
	if cm == 0 {
		goto J
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < t8 {
		goto J
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = t9
	if t9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
J:
	if cn == 0 {
		goto K
	}
	ua = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ua {
		goto K
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ub
	if ub != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	uc = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < uc {
		goto L
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ud
	if ud != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cp == 0 {
		goto M
	}
	ue = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ue {
		goto M
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uf
	if uf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
M:
	if cu == 0 {
		goto N
	}
	ug = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ug {
		goto N
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uh
	if uh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
N:
	if cj == 0 {
		goto O
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto O
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	if cs == 0 {
		goto P
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uk {
		goto P
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ul
	if ul != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	um = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < um {
		goto Q
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = un
	if un != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if ct == 0 {
		goto R
	}
	uo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uo {
		goto R
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = up
	if up != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
R:
	if cq == 0 {
		cv = ck
		goto g
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uq {
		cv = ck
		goto g
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ur
	if ur != 0 {
		cv = ck
		goto g
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	cv = ck
g:
	m.G0 = b + 224
	return cv
S:
	t3 = m.G1
	Fn8768(m, t3+39629, jv, t3+2674)
	a = m.M
	jH = ju
	jI = jw
	jJ = 0
	jK = jx
	jL = jy
	jM = jz
	jN = jA
	jO = jB
	jP = jC
	jQ = jD
	jR = jE
	jS = jF
	jT = jG
	goto cT
as:
	ju = tR
	jv = tS
	jw = tT
	jx = tU
	jy = tV
	jz = tW
	jA = tX
	jB = tY
	jC = 0
	jD = tZ
	jE = t0
	jF = t1
	jG = t2
	goto S
at:
	tR = tG
	tS = tH
	tT = tI
	tU = tJ
	tV = tK
	tW = tL
	tX = tM
	tY = tN
	tZ = tO
	t0 = tP
	t1 = 0
	t2 = tQ
	goto as
au:
	tG = tw
	tH = tx
	tI = ty
	tJ = tz
	tK = tA
	tL = tB
	tM = tC
	tN = tD
	tO = 0
	tP = tE
	tQ = tF
	goto at
l:
	tw = fb
	tx = fc
	ty = fd
	tz = fe
	tA = ff
	tB = fg
	tC = fh
	tD = fi
	tE = 0
	tF = fj
	goto au
a:
	fb = 0
	fc = n
	fd = o
	fe = p
	ff = q
	fg = r
	fh = s
	fi = t
	fj = u
	goto l
T:
	dm = 0
	n = js
	o = jt
	p = dm
	q = dm
	r = dm
	s = dm
	t = dm
	u = dm
	goto a
h:
	js = dl
	jt = 0
	goto T
av:
	dl = 671
	goto h
cJ:
	jW = m.Env.PyErr_Occurred(m)
	a = m.M
	if jW == 0 {
		goto cU
	}
	uv = m.G18
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	ux = m.Env.PyErr_GivenExceptionMatches(m, jW, uw)
	a = m.M
	if ux == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	jX = Fn8770(m, hu)
	a = m.M
	if jX == 0 {
		goto av
	}
	ay = jX
	goto ap
cK:
	uB = m.Env.PyObject_GetAttr(m, ay, jY)
	a = m.M
	N = uB
	goto cL
aw:
	m.Env.X_Py_Dealloc(m, s5)
	a = m.M
	b1 = s6
	b2 = s7
	b3 = s8
	b4 = s9
	b5 = ta
	b6 = tb
	b7 = tc
	b8 = td
	b9 = te
	ca = tf
	cb = tg
	cc = th
	cd = ti
	ce = tj
	cf = tk
	cg = tl
	goto j
cM:
	j1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j1 {
		goto ax
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j2
	if j2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ax:
	uC = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[230])))
	uD = m.G5
	if dB != uD {
		goto cV
	}
	uE = m.G5
	if N != uE {
		goto q
	}
	dC = 1
r:
	j7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < j7 {
		goto ay
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = j8
	if j8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if dC == 0 {
		goto cW
	}
	hx = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[231])))
	ae = Fn8753(m, uP, hx, hx)
	a = m.M
	if ae != 0 {
		goto cX
	}
	js = 672
	jt = hx
	goto T
az:
	sI = *(*int32)(unsafe.Add(a, uint32(gl)))
	if sI <= 1073741823 {
		goto cY
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = 0
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
f:
	sH = 0
	gl = bM
	gm = sH
	gn = sH
	gp = bN
	gq = bO
	gr = bP
	gs = bQ
	gt = bR
	gu = bS
	gv = bT
	gw = bU
	gx = bV
	gy = bW
	gz = bX
	gA = bY
	gB = bZ
	goto az
b:
	al = 0
	bM = ab
	bN = al
	bO = ac
	bP = ad
	bQ = al
	bR = al
	bS = al
	bT = al
	bU = al
	bV = al
	bW = al
	bX = al
	bY = al
	bZ = al
	goto f
aA:
	ab = sF
	ac = sG
	ad = 0
	goto b
cZ:
	uN = m.Env.PyUnicode_Equal(m, N, dB)
	a = m.M
	dC = base.B2i32(uN != 0)
	goto r
q:
	j3 = 671
	az = m.Env.PyObject_RichCompare(m, N, dB, int32(2))
	a = m.M
	if az == 0 {
		sF = N
		sG = j3
		goto aA
	}
	uI = m.G9
	if az == uI {
		goto aB
	}
	uJ = m.G10
	if az == uJ {
		goto aB
	}
	uK = m.G5
	if az != uK {
		goto c0
	}
aB:
	uL = m.G9
	hw = base.B2i32(az == uL)
c1:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto aC
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aC:
	j6 = 0
	if j6 <= hw {
		dC = hw
		goto r
	}
	ab = N
	ac = j3
	ad = j6
	goto b
cV:
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	uF = m.G34
	if hv == uF {
		goto q
	}
	uG = m.G12
	if hv != uG {
		goto c2
	}
	if N != dB {
		goto q
	}
	dC = 1
	goto r
c2:
	uH = m.G14
	if hv != uH {
		goto q
	}
	if N != dB {
		goto cZ
	}
	dC = 1
	goto r
c0:
	uM = m.Env.PyObject_IsTrue(m, az)
	a = m.M
	hw = uM
	goto c1
s:
	sE = m.G1
	Fn8768(m, sE+39629, gk, sE+2674)
	a = m.M
	aa = 0
	c7 = O
	c8 = ae
	c9 = aa
	da = aa
	db = aa
	dc = aa
	dd = aa
	de = aa
	df = aa
	dg = aa
	dh = aa
	di = aa
	dj = aa
	dk = aa
	goto E
aD:
	if su == 0 {
		goto c3
	}
	sv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sv {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = sv + 1
c4:
	aw = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = O
	db = aw
	dc = aw
	dd = aw
	de = aw
	df = aw
	dg = aw
	dh = aw
	di = aw
	dj = aw
	dk = aw
	goto E
cW:
	ke = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[227])))
	hy = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[228])))
	uX = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	dD = m.Env.X_PyDict_GetItem_KnownHash(m, uW, hy, uX)
	a = m.M
	if dD == 0 {
		goto c5
	}
	kf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kf {
		aA = dD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = kf + 1
	aA = dD
aE:
	u1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[229])))
	u2 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kj == 0 {
		goto c6
	}
	u3 = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, aA, ki)
	a = m.M
	P = u3
c7:
	if P != 0 {
		goto c8
	}
	jb = aA
	jc = j0
	jd = 678
	goto aq
cX:
	j9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j9 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = j9 + 1
c9:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ka
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	O = m.Env.PyObject_VectorcallMethod(m, uR, b+192, int32(-2147483647), ka)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kb {
		goto aF
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kc
	if kc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	if O == 0 {
		gk = 673
		goto s
	}
	uS = m.G9
	if O == uS {
		goto aG
	}
	uT = m.G10
	if O == uT {
		goto aG
	}
	uU = m.G5
	if O != uU {
		goto da
	}
aG:
	uV = m.G9
	su = base.B2i32(O == uV)
	goto aD
da:
	kd = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= kd {
		su = kd
		goto aD
	}
	gk = 674
	goto s
t:
	dl = 678
	goto h
c5:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto db
	}
	uY = m.G18
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = m.Env.PyErr_GivenExceptionMatches(m, kg, uZ)
	a = m.M
	if u0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	kh = Fn8770(m, hy)
	a = m.M
	if kh == 0 {
		goto t
	}
	aA = kh
	goto aE
c6:
	u4 = m.Env.PyObject_GetAttr(m, aA, ki)
	a = m.M
	P = u4
	goto c7
c8:
	kk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kk {
		goto aH
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kl
	if kl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aH:
	u5 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[233])))
	u6 = m.G5
	if dE != u6 {
		goto dc
	}
	u7 = m.G5
	if P != u7 {
		goto u
	}
	dF = 0
v:
	kq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kq {
		goto aI
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kr
	if kr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	if dF != 0 {
		goto aJ
	}
	ks = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[227])))
	hB = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[228])))
	vi = *(*int32)(unsafe.Add(a, uint32(hB)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, vh, hB, vi)
	a = m.M
	if dG == 0 {
		goto dd
	}
	kt = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kt {
		br = dG
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kt + 1
	br = dG
aK:
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[234])))
	kw = m.Env.PyObject_HasAttrWithError(m, br, vn)
	a = m.M
	if kw != -1 {
		goto de
	}
	ab = br
	ac = 678
	ad = 0
	goto b
df:
	vg = m.Env.PyUnicode_Equal(m, P, dE)
	a = m.M
	dF = base.B2i32(vg == 0)
	goto v
u:
	km = 678
	aB = m.Env.PyObject_RichCompare(m, P, dE, int32(3))
	a = m.M
	if aB == 0 {
		sF = P
		sG = km
		goto aA
	}
	vb = m.G9
	if aB == vb {
		goto aL
	}
	vc = m.G10
	if aB == vc {
		goto aL
	}
	vd = m.G5
	if aB != vd {
		goto dg
	}
aL:
	ve = m.G9
	hA = base.B2i32(aB == ve)
dh:
	kn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kn {
		goto aM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ko
	if ko != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	kp = 0
	if kp <= hA {
		dF = hA
		goto v
	}
	ab = P
	ac = km
	ad = kp
	goto b
dc:
	hz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	u8 = m.G34
	if hz == u8 {
		goto u
	}
	u9 = m.G12
	if hz != u9 {
		goto di
	}
	if P != dE {
		goto u
	}
	dF = 0
	goto v
di:
	va = m.G14
	if hz != va {
		goto u
	}
	if P != dE {
		goto df
	}
	dF = 0
	goto v
dg:
	vf = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	hA = vf
	goto dh
aN:
	dl = 680
	goto h
dj:
	kH = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[227])))
	hD = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[228])))
	vy = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, vx, hD, vy)
	a = m.M
	if dJ == 0 {
		goto dk
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kI {
		aD = dJ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kI + 1
	aD = dJ
aO:
	vC = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[235])))
	vD = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if kM == 0 {
		goto dl
	}
	vE = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aD, kL)
	a = m.M
	bs = vE
dm:
	if bs != 0 {
		goto dn
	}
	jb = aD
	jc = 0
	jd = 683
	goto aq
aJ:
	kz = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[227])))
	hC = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[236])))
	vp = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	dH = m.Env.X_PyDict_GetItem_KnownHash(m, vo, hC, vp)
	a = m.M
	if dH == 0 {
		goto do
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < kA {
		aC = dH
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = kA + 1
	aC = dH
aP:
	vt = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[237])))
	vu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if kE == 0 {
		goto dp
	}
	vv = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, aC, kD)
	a = m.M
	dI = vv
dq:
	if dI != 0 {
		goto dr
	}
	ab = aC
	ac = 680
	ad = 0
	goto b
dd:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto ds
	}
	vj = m.G18
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_GivenExceptionMatches(m, ku, vk)
	a = m.M
	if vl == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	kv = Fn8770(m, hB)
	a = m.M
	if kv == 0 {
		goto t
	}
	br = kv
	goto aK
de:
	kx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kx {
		goto aQ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ky
	if ky != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aQ:
	if kw != 0 {
		goto dj
	}
	goto aJ
do:
	kB = m.Env.PyErr_Occurred(m)
	a = m.M
	if kB == 0 {
		goto dt
	}
	vq = m.G18
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	vs = m.Env.PyErr_GivenExceptionMatches(m, kB, vr)
	a = m.M
	if vs == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	kC = Fn8770(m, hC)
	a = m.M
	if kC == 0 {
		goto aN
	}
	aC = kC
	goto aP
dp:
	vw = m.Env.PyObject_GetAttr(m, aC, kD)
	a = m.M
	dI = vw
	goto dq
dr:
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		cv = dI
		goto g
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		cv = dI
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cv = dI
	goto g
aR:
	dl = 683
	goto h
dk:
	kJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kJ == 0 {
		goto du
	}
	vz = m.G18
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = m.Env.PyErr_GivenExceptionMatches(m, kJ, vA)
	a = m.M
	if vB == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	kK = Fn8770(m, hD)
	a = m.M
	if kK == 0 {
		goto aR
	}
	aD = kK
	goto aO
dl:
	vF = m.Env.PyObject_GetAttr(m, aD, kL)
	a = m.M
	bs = vF
	goto dm
dn:
	kN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kN {
		goto aS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kO
	if kO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aS:
	kP = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[238])))
	kQ = m.Env.PySequence_Contains(m, bs, vH)
	a = m.M
	if !(kP <= kQ) {
		ab = bs
		ac = 683
		ad = kP
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kR {
		goto aT
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kS
	if kS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aT:
	kT = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[227])))
	fk = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[228])))
	vJ = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, vI, fk, vJ)
	a = m.M
	if kQ != 1 {
		goto dv
	}
	if am == 0 {
		goto dw
	}
	kU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kU {
		aE = am
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = kU + 1
	aE = am
aU:
	vN = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[235])))
	vO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if kY == 0 {
		goto dx
	}
	vP = m.T0[kY].(func(*base.Module, int32, int32) int32)(m, aE, kX)
	a = m.M
	aF = vP
dy:
	if aF != 0 {
		goto dz
	}
	af = 0
	gC = af
	gD = af
	gE = 684
	gF = aE
	gG = af
	gH = af
	gI = af
	gJ = af
	gK = af
	gL = af
	gM = af
	gN = af
	gO = af
	goto cP
aV:
	dl = 684
	goto h
U:
	l = 0
	if gg == l {
		je = gf
		jf = l
		jg = gh
		jh = gi
		ji = l
		jj = gj
		jk = l
		jl = l
		jm = l
		jn = l
		jo = l
		jp = l
		jq = l
		goto cO
	}
	ey = gf
	b0 = gg
	ez = l
	eA = l
	eB = gh
	eC = gi
	eD = gj
	eE = l
	eF = l
	eG = l
	eH = l
	eI = l
	eJ = l
	eK = l
	goto o
V:
	ss = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ss {
		goto aW
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = st
	if st != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aW:
	Be = Fn8845(m)
	a = m.M
	if Be != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i6
	Bf = m.G1
	Bg = m.G26
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)))
	Bi = m.Env.PyErr_Format(m, Bh, Bf+42843, b+112)
	a = m.M
dA:
	gf = 0
	gg = i5
	gh = 684
	gi = cw
	gj = 0
	goto U
aX:
	fb = fz
	fc = 696
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
w:
	sr = 0
	g1 = sr
	g2 = sr
	g3 = f1
	g4 = f2
	g5 = f3
	g6 = f4
	g7 = f5
	g8 = f6
	g9 = f7
	ha = f8
	hb = f9
	hc = ga
	hd = gb
	he = gc
	hf = gd
	hg = ge
	goto cS
W:
	f1 = iS
	f2 = iR
	f3 = iT
	f4 = iU
	f5 = iV
	f6 = iW
	f7 = iX
	f8 = iY
	f9 = iZ
	ga = i0
	gb = i1
	gc = i2
	gd = i3
	ge = i4
	goto w
aY:
	f0 = 0
	iR = sn
	iS = d
	iT = so
	iU = f
	iV = c
	iW = e
	iX = g
	iY = h
	iZ = sp
	i0 = sq
	i1 = f0
	i2 = f0
	i3 = f0
	i4 = f0
	goto W
X:
	sn = iO
	so = iP
	sp = 0
	sq = iQ
	goto aY
Y:
	n = iL
	o = iK
	p = f
	q = c
	r = iN
	s = g
	t = h
	u = iM
	goto a
d:
	ew = 0
	f1 = a9
	f2 = ba
	f3 = bb
	f4 = f
	f5 = c
	f6 = bd
	f7 = g
	f8 = h
	f9 = ew
	ga = bc
	gb = ew
	gc = ew
	gd = ew
	ge = ew
	goto w
aZ:
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
	dn = 0
	do = se
	dp = sf
	dq = f
	dr = sg
	ds = sh
	dt = g
	du = h
	dv = si
	dw = sj
	dx = sk
	dy = sl
	dz = sm
	goto H
c:
	a8 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a8 == 0 {
		iJ = fz
		goto Z
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = w
	r5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < r5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = r5 + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = y
	r6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < r6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = r6 + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(a8)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	A6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A6
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iG
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[239])))
	ev = Fn8760(m, A8, b+184, -2147483646)
	a = m.M
	Fn8745(m, iG)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < r7 {
		goto a0
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = r8
	if r8 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a0:
	if ev == 0 {
		iJ = iG
		goto Z
	}
	A9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = A9
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iH
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ev
	cV = Fn8760(m, Bb, b+184, -2147483646)
	a = m.M
	Fn8745(m, iH)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < r9 {
		goto a1
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sa
	if sa != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
a1:
	if cV == 0 {
		iJ = iH
		goto Z
	}
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[241])))
	iI = m.Env.PyUnicode_Join(m, Bd, cV)
	a = m.M
	if iI != 0 {
		goto dE
	}
	bM = cV
	bN = w
	bO = 751
	bP = 0
	bQ = f
	bR = x
	bS = y
	bT = g
	bU = h
	bV = D
	bW = E
	bX = F
	bY = G
	bZ = H
	goto f
a2:
	eu = 0
	w = r1
	x = r2
	D = eu
	E = eu
	F = eu
	G = eu
	H = eu
	y = r3
	goto c
a3:
	fZ = 0
	dn = rY
	do = d
	dp = rZ
	dq = f
	dr = c
	ds = e
	dt = g
	du = h
	dv = fZ
	dw = fZ
	dx = fZ
	dy = fZ
	dz = r0
	goto H
aa:
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = A3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = au
	rN = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
	A4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	A5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	rP = 25
	rQ = 31
	rR = 2
	rS = 7
	iE = Fn8762(m, b+192, 3, A4+A5+1, rO<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rO)>>(uint(rR)%32))&rS|(rN<<(uint(rP)%32)>>(uint(rQ)%32)+int32(uint32(rN)>>(uint(rR)%32))&rS))
	a = m.M
	if iE != 0 {
		goto dF
	}
	iF = 0
	bf = au
	bg = d
	bh = 719
	bi = aN
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = iF
	bp = iF
	bq = iF
	goto k
a4:
	rM = 0
	bf = rI
	bg = d
	bh = rJ
	bi = rM
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = rK
	bp = rM
	bq = rL
	goto k
a5:
	rI = rF
	rJ = rG
	rK = 0
	rL = rH
	goto a4
ab:
	rF = iC
	rG = iD
	rH = 0
	goto a5
ac:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G14
	if iB != AQ {
		goto dG
	}
	rE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rE {
		aN = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rE + 1
	aN = c
	goto aa
a6:
	et = 0
	w = d
	x = c
	D = et
	E = et
	F = et
	G = et
	H = et
	y = e
	goto c
a7:
	fX = 0
	bM = rA
	bN = L
	bO = rB
	bP = rC
	bQ = f
	bR = c
	bS = e
	bT = g
	bU = h
	bV = rD
	bW = fX
	bX = fX
	bY = fX
	bZ = fX
	goto f
a8:
	rz = 0
	rA = ry
	rB = 723
	rC = rz
	rD = rz
	goto a7
ad:
	es = 0
	f1 = L
	f2 = 723
	f3 = iA
	f4 = f
	f5 = c
	f6 = e
	f7 = g
	f8 = h
	f9 = es
	ga = n9
	gb = es
	gc = es
	gd = es
	ge = es
	goto w
a9:
	er = 0
	bM = rt
	bN = ru
	bO = rv
	bP = rw
	bQ = f
	bR = c
	bS = rx
	bT = g
	bU = h
	bV = er
	bW = er
	bX = er
	bY = er
	bZ = er
	goto f
ba:
	rt = X
	ru = L
	rv = 727
	rw = rs
	rx = at
	goto a9
ae:
	eq = 0
	bM = iz
	bN = L
	bO = 728
	bP = eq
	bQ = f
	bR = c
	bS = at
	bT = g
	bU = h
	bV = eq
	bW = eq
	bX = eq
	bY = eq
	bZ = X
	goto f
bb:
	rI = rp
	rJ = rq
	rK = rr
	rL = 0
	goto a4
bc:
	tR = 0
	tS = rn
	tT = aK
	tU = f
	tV = c
	tW = e
	tX = g
	tY = h
	tZ = aj
	t0 = Y
	t1 = C
	t2 = ro
	goto as
m:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	w = eh
	x = ei
	D = ek
	E = el
	F = em
	G = en
	H = eo
	y = ep
	goto c
bd:
	if rh != 0 {
		goto dH
	}
	ri = 0
	w = aK
	x = c
	D = ri
	E = aj
	F = Y
	G = C
	H = ri
	y = e
	goto c
be:
	n = 742
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
bf:
	sn = 748
	so = A
	sp = A
	sq = 0
	goto aY
bg:
	bM = q3
	bN = q5
	bO = q4
	bP = q6
	bQ = q7
	bR = q8
	bS = q9
	bT = ra
	bU = rb
	bV = rc
	bW = rd
	bX = re
	bY = rf
	bZ = rg
	goto f
bh:
	fz = 0
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[242])))
	nb = Fn8757(m, d, w9)
	a = m.M
	if nb < fz {
		goto aX
	}
	if nb != 0 {
		goto bi
	}
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[236])))
	aT = Fn8756(m, xb)
	a = m.M
	if aT == 0 {
		goto aX
	}
	xc = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[237])))
	xd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(xd)+72))
	if nd == 0 {
		goto dI
	}
	xe = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, aT, nc)
	a = m.M
	bz = xe
dJ:
	if bz != 0 {
		goto dK
	}
	ne = 0
	bH = aT
	bI = 696
	bJ = ne
	bK = ne
i:
	fU = 0
	q3 = bH
	q4 = bI
	q5 = d
	q6 = bJ
	q7 = f
	q8 = c
	q9 = e
	ra = g
	rb = h
	rc = bK
	rd = fU
	re = fU
	rf = fU
	rg = fU
	goto bg
bj:
	d = dQ
	f = dP
	c = dR
	e = na
	g = 0
	h = 0
	goto bh
dv:
	if am == 0 {
		goto dL
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lI {
		aG = am
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = lI + 1
	aG = am
bk:
	wi = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[234])))
	wj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wj)+72))
	if lM == 0 {
		goto dM
	}
	wk = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, aG, lL)
	a = m.M
	aH = wk
dN:
	if aH != 0 {
		goto dO
	}
	ao = 0
	sK = ao
	sL = aG
	sM = ao
	sN = ao
	sO = 688
	sP = ao
	sQ = ao
	sR = ao
	sS = ao
	sT = ao
	sU = ao
	sV = ao
	goto cN
dw:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto dP
	}
	vK = m.G18
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_GivenExceptionMatches(m, kV, vL)
	a = m.M
	if vM == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	kW = Fn8770(m, fk)
	a = m.M
	if kW == 0 {
		goto aV
	}
	aE = kW
	goto aU
dx:
	vQ = m.Env.PyObject_GetAttr(m, aE, kX)
	a = m.M
	aF = vQ
	goto dy
dz:
	kZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kZ {
		goto bl
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0
	if k0 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	vR = m.G11
	vS = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[238])))
	if k1 == vR {
		goto dQ
	}
	vT = m.G33
	if k1 != vT {
		goto dR
	}
dQ:
	vU = Fn8758(m, aF, k2)
	a = m.M
	ag = vU
dS:
	if ag != 0 {
		goto dT
	}
	an = 0
	gP = an
	gQ = an
	gR = 684
	gS = an
	gT = aF
	gU = an
	gV = an
	gW = an
	gX = an
	gY = an
	gZ = an
	g0 = an
	goto cQ
dR:
	vV = m.Env.PyObject_GetItem(m, aF, k2)
	a = m.M
	ag = vV
	goto dS
dT:
	k3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k3 {
		goto bm
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k4
	if k4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	k5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k5 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = k5 + 1
dU:
	k6 = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	k7 = 0
	j = m.Env.PyObject_VectorcallMethod(m, vX, b+192, int32(-2147483646), k7)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k8 {
		goto af
	}
	hE = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hE
	if hE != 0 {
		la = hE
		goto dV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k9 {
		goto af
	}
	la = k9
dV:
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
af:
	if j == 0 {
		js = 684
		jt = k7
		goto T
	}
	lc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	vY = m.G32
	if lc == vY {
		goto dW
	}
	vZ = m.G31
	if lc != vZ {
		goto dX
	}
	ld = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ld != 3 {
		dK = ld
		goto bn
	}
	le = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lf {
		hF = le
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lf + 1
	v0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hF = v0
dY:
	fm = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lg {
		lh = hF
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = lg + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lh = v1
dZ:
	hG = *(*int32)(unsafe.Add(a, uint32(lh)+8))
	li = *(*int32)(unsafe.Add(a, uint32(hG)))
	if li <= 1073741823 {
		lq = fm
		lr = li
		ls = fl
		hJ = hG
		goto bo
	}
	dL = fm
	dM = fl
	dN = hG
bp:
	lt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lt {
		dP = dL
		dQ = dM
		dR = dN
		goto x
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lu
	if lu == 0 {
		lB = j
		lC = dL
		lD = dM
		lE = dN
		goto bq
	}
	dP = dL
	dQ = dM
	dR = dN
x:
	lF = m.G5
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < lG {
		na = lF
		goto bj
	}
	lH = m.G5
	*(*int32)(unsafe.Add(a, uint32(lH))) = lG + 1
	na = lH
	goto bj
bq:
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
	dP = lC
	dQ = lD
	dR = lE
	goto x
d0:
	lv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lv {
		goto br
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lw
	if lw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
br:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(wa)+112))
	cw = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cw != 0 {
		goto d1
	}
	lx = 0
	i5 = lx
	i6 = v9 + 20997
	i7 = lx
	goto V
bs:
	ab = j
	ac = 684
	ad = 0
	goto b
dX:
	Q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if Q != 0 {
		goto d0
	}
	goto bs
bo:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = lr + 1
	dL = lq
	dM = ls
	dN = hJ
	goto bp
d2:
	fn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < ln {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = ln + 1
d3:
	fo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < lo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = lo + 1
d4:
	hI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lp = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= lp {
		dL = fo
		dM = fn
		dN = hI
		goto bp
	}
	lq = fo
	lr = lp
	ls = fn
	hJ = hI
	goto bo
bn:
	if dK < 4 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	v2 = m.G1
	v3 = m.G26
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+99663, b+80)
	a = m.M
	goto bs
dW:
	lj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lj == 3 {
		goto d2
	}
	dK = lj
	goto bn
d5:
	hH = 0
	lk = 684
	if dK < hH {
		ab = j
		ac = lk
		ad = hH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dK
	ll = m.G1
	if dK == 1 {
		goto d6
	}
	lm = 20997
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ll + lm
	v6 = m.G26
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, ll+42843, b+96)
	a = m.M
	ab = j
	ac = lk
	ad = hH
	goto b
d6:
	lm = 100125
	goto d7
d1:
	wb = m.G1
	cx = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if cx == 0 {
		i5 = 0
		i6 = wb + 100125
		i7 = 1
		goto V
	}
	wc = m.G1
	dO = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if dO == 0 {
		i5 = cx
		i6 = wc + 20997
		i7 = 2
		goto V
	}
	ly = 0
	wd = m.T0[fp].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	we = Fn8848(m, wd, 3)
	a = m.M
	if !(ly <= we) {
		aQ = 0
		ey = Q
		b0 = cx
		ez = aQ
		eA = ly
		eB = 684
		eC = cw
		eD = dO
		eE = aQ
		eF = aQ
		eG = aQ
		eH = aQ
		eI = aQ
		eJ = aQ
		eK = aQ
		goto o
	}
	lz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lz {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lA
	if lA != 0 {
		dP = cx
		dQ = cw
		dR = dO
		goto x
	}
	lB = Q
	lC = cx
	lD = cw
	lE = dO
	goto bq
ag:
	dl = 688
	goto h
dL:
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ == 0 {
		goto d8
	}
	wf = m.G18
	wg = *(*int32)(unsafe.Add(a, uint32(wf)))
	wh = m.Env.PyErr_GivenExceptionMatches(m, lJ, wg)
	a = m.M
	if wh == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	lK = Fn8770(m, fk)
	a = m.M
	if lK == 0 {
		goto ag
	}
	aG = lK
	goto bk
dM:
	wl = m.Env.PyObject_GetAttr(m, aG, lL)
	a = m.M
	aH = wl
	goto dN
dO:
	lN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lN {
		goto bt
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lO
	if lO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	wm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	wn = m.G23
	if wm == wn {
		goto d9
	}
	lT = b + 196
	dS = aH
	cy = 0
	lU = -2147483648
ea:
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	i = Fn8760(m, dS, lT, lU)
	a = m.M
	if cy == lV {
		goto ah
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lW {
		goto ah
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lX
	if lX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ah:
	lY = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lY {
		goto bu
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lZ
	if lZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bu:
	if i == 0 {
		goto ag
	}
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	wo = m.G32
	if l0 == wo {
		goto eb
	}
	wp = m.G31
	if l0 != wp {
		goto ec
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l1 != 5 {
		dT = l1
		goto bv
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < l3 {
		hM = l2
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = l3 + 1
	wq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hM = wq
ed:
	fr = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < l4 {
		hN = hM
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = l4 + 1
	wr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hN = wr
ee:
	fs = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l5 {
		hO = hN
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = l5 + 1
	ws = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hO = ws
ef:
	ft = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < l6 {
		l7 = hO
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = l6 + 1
	wt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l7 = wt
eg:
	hP = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	l8 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if l8 <= 1073741823 {
		mi = fs
		mj = l8
		mk = fq
		ml = fr
		mm = ft
		hS = hP
		goto bw
	}
	dU = fs
	dV = fq
	dW = fr
	dX = ft
	dY = hP
bx:
	mn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mn {
		ap = dU
		I = dV
		aq = dW
		ar = dX
		J = dY
		goto y
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mo
	if mo == 0 {
		mv = i
		mw = dU
		mx = dV
		my = dW
		mz = dX
		mA = dY
		goto by
	}
	ap = dU
	I = dV
	aq = dW
	ar = dX
	J = dY
y:
	mB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mB + 1
eh:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[244])))
	aS = m.Env.PyObject_VectorcallMethod(m, wK, b+192, int32(-2147483647), hU)
	a = m.M
	Fn8745(m, I)
	a = m.M
	if aS != 0 {
		goto ei
	}
	m0 = 692
	m1 = I
	m2 = hU
ej:
	m3 = m0
	m4 = m1
	m5 = m2
	m6 = J
ek:
	n = m3
	o = m4
	p = m5
	q = m6
	r = ap
	s = aq
	t = ar
	u = 0
	goto a
d9:
	hK = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < lP {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = lP + 1
el:
	lQ = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < lQ {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = lQ + 1
em:
	lR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lR {
		goto bz
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lS
	if lS != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bz:
	lT = b + 192
	dS = hK
	cy = hL
	lU = 1
	goto ea
n:
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto bA
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = m8
	if m8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	m9 = 688
	w3 = Fn8845(m)
	a = m.M
	if w3 != 0 {
		gf = cG
		gg = cH
		gh = m9
		gi = bt
		gj = cI
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d1
	w4 = m.G1
	w5 = m.G26
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)))
	w7 = m.Env.PyErr_Format(m, w6, w4+42843, b+160)
	a = m.M
	gf = cG
	gg = cH
	gh = m9
	gi = bt
	gj = cI
	goto U
by:
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
	ap = mw
	I = mx
	aq = my
	ar = mz
	J = mA
	goto y
en:
	mp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mp {
		goto bB
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mq
	if mq != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	wB = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(wC)+112))
	bt = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bt != 0 {
		goto eo
	}
	fy = 0
	cG = fy
	cH = fy
	d0 = fy
	d1 = wB + 20997
	cI = fy
	goto n
bC:
	ab = i
	ac = 688
	ad = 0
	goto b
ec:
	B = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if B != 0 {
		goto en
	}
	goto bC
bw:
	*(*int32)(unsafe.Add(a, uint32(hS))) = mj + 1
	dU = mi
	dV = mk
	dW = ml
	dX = mm
	dY = hS
	goto bx
ep:
	fu = *(*int32)(unsafe.Add(a, uint32(i)+16))
	md = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < md {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = md + 1
eq:
	fv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	me = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < me {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = me + 1
er:
	fw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	mf = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < mf {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = mf + 1
es:
	fx = *(*int32)(unsafe.Add(a, uint32(i)+28))
	mg = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mg {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = mg + 1
et:
	hR = *(*int32)(unsafe.Add(a, uint32(i)+32))
	mh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= mh {
		dU = fw
		dV = fu
		dW = fv
		dX = fx
		dY = hR
		goto bx
	}
	mi = fw
	mj = mh
	mk = fu
	ml = fv
	mm = fx
	hS = hR
	goto bw
bv:
	if dT < 6 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 5
	wu = m.G1
	wv = m.G26
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+99663, b+128)
	a = m.M
	goto bC
eb:
	l9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l9 == 5 {
		goto ep
	}
	dT = l9
	goto bv
eu:
	hQ = 0
	ma = 688
	if dT < hQ {
		ab = i
		ac = ma
		ad = hQ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dT
	mb = m.G1
	if dT == 1 {
		goto ev
	}
	mc = 20997
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mb + mc
	wy = m.G26
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mb+42843, b+144)
	a = m.M
	ab = i
	ac = ma
	ad = hQ
	goto b
ev:
	mc = 100125
	goto ew
eo:
	wD = m.G1
	hT = 0
	aR = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if aR == 0 {
		mr = 0
		cG = hT
		cH = mr
		d0 = 1
		d1 = wD + 100125
		cI = mr
		goto n
	}
	wE = m.G1
	bu = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bu == 0 {
		cG = hT
		cH = 0
		d0 = 2
		d1 = wE + 20997
		cI = aR
		goto n
	}
	wF = m.G1
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cA == 0 {
		cG = hT
		cH = bu
		d0 = 3
		d1 = wF + 20997
		cI = aR
		goto n
	}
	wG = m.G1
	dZ = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if dZ == 0 {
		cG = cA
		cH = bu
		d0 = 4
		d1 = wG + 20997
		cI = aR
		goto n
	}
	ms = 0
	wH = m.T0[cz].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	wI = Fn8848(m, wH, 5)
	a = m.M
	if !(ms <= wI) {
		cB = 0
		ey = cA
		b0 = bu
		ez = cB
		eA = ms
		eB = 688
		eC = bt
		eD = aR
		eE = cB
		eF = cB
		eG = cB
		eH = cB
		eI = cB
		eJ = B
		eK = dZ
		goto o
	}
	mt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mt {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mu
	if mu != 0 {
		ap = bu
		I = bt
		aq = aR
		ar = cA
		J = dZ
		goto y
	}
	mv = B
	mw = bu
	mx = bt
	my = aR
	mz = cA
	mA = dZ
	goto by
ei:
	wL = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[245])))
	wM = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(wM)+72))
	if mD == 0 {
		goto ex
	}
	wN = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, aS, mC)
	a = m.M
	bv = wN
ey:
	if bv != 0 {
		goto ez
	}
	bw = 0
	q3 = aS
	q4 = 692
	q5 = I
	q6 = bw
	q7 = bw
	q8 = J
	q9 = ap
	ra = aq
	rb = ar
	rc = bw
	rd = bw
	re = bw
	rf = bw
	rg = bw
	goto bg
ex:
	wO = m.Env.PyObject_GetAttr(m, aS, mC)
	a = m.M
	bv = wO
	goto ey
ez:
	mE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mE {
		goto bD
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mF
	if mF != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bD:
	mG = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[246])))
	cC = Fn8820(m, bv, wQ, mG)
	a = m.M
	if cC == 0 {
		cD = 0
		iR = 692
		iS = I
		iT = bv
		iU = cD
		iV = J
		iW = ap
		iX = aq
		iY = ar
		iZ = cD
		i0 = mG
		i1 = cD
		i2 = cD
		i3 = cD
		i4 = cD
		goto W
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mH {
		goto bE
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mI
	if mI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bE:
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto bF
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mK
	if mK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bF:
	wR = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[245])))
	wS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if mM == 0 {
		goto eA
	}
	wT = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, J, mL)
	a = m.M
	bx = wT
eB:
	if bx != 0 {
		goto eC
	}
	m0 = 693
	m1 = cC
	m2 = 0
	goto ej
eA:
	wU = m.Env.PyObject_GetAttr(m, J, mL)
	a = m.M
	bx = wU
	goto eB
eC:
	mN = 0
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[247])))
	aI = Fn8820(m, bx, wW, mN)
	a = m.M
	if aI == 0 {
		cE = 0
		bM = bx
		bN = cC
		bO = 693
		bP = mN
		bQ = cE
		bR = J
		bS = ap
		bT = aq
		bU = ar
		bV = cE
		bW = cE
		bX = cE
		bY = cE
		bZ = cE
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mO {
		goto bG
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mP
	if mP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	mQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mQ {
		goto bH
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mR
	if mR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	wX = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[245])))
	wY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wY)+72))
	if mT == 0 {
		goto eD
	}
	wZ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, aI, mS)
	a = m.M
	by = wZ
eE:
	if by != 0 {
		goto eF
	}
	m3 = 694
	m4 = cC
	m5 = 0
	m6 = aI
	goto ek
eD:
	w0 = m.Env.PyObject_GetAttr(m, aI, mS)
	a = m.M
	by = w0
	goto eE
eF:
	mU = 0
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[248])))
	mV = Fn8820(m, by, w2, mU)
	a = m.M
	if mV == 0 {
		cF = 0
		f1 = cC
		f2 = 694
		f3 = by
		f4 = cF
		f5 = aI
		f6 = ap
		f7 = aq
		f8 = ar
		f9 = cF
		ga = mU
		gb = cF
		gc = cF
		gd = cF
		ge = cF
		goto w
	}
	mW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mW {
		goto bI
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mX
	if mX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bI:
	mY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mY {
		goto bJ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mZ
	if mZ != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bJ:
	d = cC
	f = 0
	c = mV
	e = ap
	g = aq
	h = ar
	goto bh
eG:
	d3 = 0
	xI = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)+uint32(_consts[249])))
	nP = Fn8757(m, d, xJ)
	a = m.M
	if d3 <= nP {
		goto eH
	}
	n = 715
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
bi:
	xi = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[242])))
	nl = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < nl {
		K = hV
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = nl + 1
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[242])))
	K = xk
eI:
	nm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nm {
		goto bK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nn
	if nn != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bK:
	no = 698
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[250])))
	aU = Fn8756(m, xm)
	a = m.M
	if aU != 0 {
		goto eJ
	}
	fb = fz
	fc = no
	fd = K
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = 0
	goto l
dI:
	xf = m.Env.PyObject_GetAttr(m, aT, nc)
	a = m.M
	bz = xf
	goto dJ
dK:
	nf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nf {
		goto bL
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ng
	if ng != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bL:
	nh = 0
	xg = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[242])))
	ni = Fn8757(m, bz, xh)
	a = m.M
	if !(nh <= ni) {
		iO = 696
		iP = bz
		iQ = nh
		goto X
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nj {
		goto bM
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nk
	if nk != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bM:
	if ni == 0 {
		goto eG
	}
	goto bi
eJ:
	xn = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	xo = m.G23
	if xn == xo {
		goto eK
	}
	d2 = aU
	hY = 0
	nt = b + 196
	nu = -2147483647
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hY
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xq
	W = Fn8760(m, d2, nt, nu)
	a = m.M
	Fn8745(m, hY)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nv {
		goto bN
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nw
	if nw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
bN:
	nx = 0
	if W != 0 {
		goto eM
	}
	n = no
	o = K
	p = f
	q = c
	r = e
	s = g
	t = h
	u = nx
	goto a
eK:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	np = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < np {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = np + 1
eN:
	nq = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < nq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = nq + 1
eO:
	nr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nr {
		goto bO
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ns
	if ns != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bO:
	d2 = hW
	hY = hX
	nt = b + 192
	nu = 2
	goto eL
eM:
	ny = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ny {
		goto bP
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nz
	if nz != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bP:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		iK = K
		iL = 708
		iM = nx
		iN = W
		goto Y
	}
	nA = 0
	cJ = 708
	nB = m.G1
	xr = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[252])))
	xs = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[253])))
	xt = m.Env.PyDict_SetItem(m, v, xr, xs)
	a = m.M
	if xt < nA {
		a9 = K
		ba = cJ
		bb = v
		bc = nA
		bd = W
		goto d
	}
	nC = 0
	nD = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[254])))
	xv = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[255])))
	xw = m.Env.PyDict_SetItem(m, v, xu, xv)
	a = m.M
	if xw < nC {
		a9 = K
		ba = cJ
		bb = v
		bc = nC
		bd = W
		goto d
	}
	nE = 0
	nF = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[256])))
	xy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[255])))
	xz = m.Env.PyDict_SetItem(m, v, xx, xy)
	a = m.M
	if xz < nE {
		a9 = K
		ba = cJ
		bb = v
		bc = nE
		bd = W
		goto d
	}
	nG = 0
	nH = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[257])))
	xB = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[255])))
	xC = m.Env.PyDict_SetItem(m, v, xA, xB)
	a = m.M
	if xC < nG {
		a9 = K
		ba = cJ
		bb = v
		bc = nG
		bd = W
		goto d
	}
	nI = 0
	nJ = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[258])))
	xE = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[259])))
	xF = m.Env.PyDict_SetItem(m, v, xD, xE)
	a = m.M
	if xF < nI {
		a9 = K
		ba = cJ
		bb = v
		bc = nI
		bd = W
		goto d
	}
	hZ = 0
	xG = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[260])))
	xH = m.Env.PyDict_SetItem(m, v, nK, nK)
	a = m.M
	if xH < hZ {
		a9 = K
		ba = cJ
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	fA = Fn8758(m, v, c)
	a = m.M
	if fA == 0 {
		a9 = K
		ba = 714
		bb = v
		bc = hZ
		bd = W
		goto d
	}
	nL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bQ:
	nN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nN {
		r1 = K
		r2 = fA
		r3 = W
		goto a2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nO
	ah = 0
	if nO == ah {
		eh = K
		ei = fA
		ej = c
		ek = ah
		el = ah
		em = ah
		en = ah
		eo = ah
		ep = W
		goto m
	}
	w = K
	x = fA
	D = ah
	E = ah
	F = ah
	G = ah
	H = ah
	y = W
	goto c
eH:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nP == 0 {
		goto eP
	}
	xK = m.G14
	if cK != xK {
		goto eQ
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nQ {
		au = d
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = nQ + 1
	au = d
	goto ac
eP:
	nR = 720
	nS = *(*int32)(unsafe.Add(a, uint32(cK)+56))
	if nS == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	if nT == 0 {
		a6 = cK
		a7 = nR
		goto e
	}
	xW = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[261])))
	cL = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, d, xX)
	a = m.M
	if cL != 0 {
		goto eR
	}
	n = 720
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eQ:
	xL = m.G12
	if cK != xL {
		goto eS
	}
	xM = m.G12
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+44))
	xO = m.T0[xN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	fB = xO
bR:
	if fB != 0 {
		au = fB
		goto ac
	}
	n = 719
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eS:
	xP = m.G34
	if cK == xP {
		xQ = m.G34
		xR = *(*int32)(unsafe.Add(a, uint32(xQ)+44))
		xS = m.T0[xR].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		fB = xS
		goto bR
	}
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[262])))
	xV = m.Env.PyObject_Format(m, d, xU)
	a = m.M
	fB = xV
	goto bR
ai:
	q1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < q1 {
		goto bS
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = q2
	if q2 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bS:
	AJ = Fn8845(m)
	a = m.M
	if AJ != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iv
	AK = m.G1
	AL = m.G26
	AM = *(*int32)(unsafe.Add(a, uint32(AL)))
	AN = m.Env.PyErr_Format(m, AM, AK+42843, b+48)
	a = m.M
eT:
	cW = cT
	cX = d
	cY = 747
	cZ = ix
	c0 = f
	c1 = c
	c2 = e
	c3 = g
	c4 = h
	c5 = A
	c6 = 0
	goto p
e:
	AE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = AE
	AF = m.G1
	AG = m.G15
	AH = *(*int32)(unsafe.Add(a, uint32(AG)))
	AI = m.Env.PyErr_Format(m, AH, AF+58385, b)
	a = m.M
	n = a7
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = d3
	goto a
eR:
	nU = 0
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[263])))
	nV = Fn8757(m, cL, xZ)
	a = m.M
	if !(nU <= nV) {
		bH = cL
		bI = 720
		bJ = nU
		bK = 0
		goto i
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nW {
		goto bT
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nX
	if nX != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bT:
	if nV == 0 {
		goto eU
	}
	h0 = 0
	cM = Fn8761(m, e, h0, h0)
	a = m.M
	if cM != 0 {
		goto eV
	}
	n = 721
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = h0
	goto a
eU:
	oU = 730
	ib = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(ib)+56))
	if oV == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	if oW == 0 {
		a6 = ib
		a7 = oU
		goto e
	}
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[264])))
	cO = m.T0[oW].(func(*base.Module, int32, int32) int32)(m, d, zd)
	a = m.M
	if cO != 0 {
		goto eW
	}
	n = 730
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
eV:
	nY = 0
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[265])))
	nZ = Fn8884(m, cM, x1)
	a = m.M
	if !(nY <= nZ) {
		bH = cM
		bI = 721
		bJ = nY
		bK = 0
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bU:
	if nZ == 0 {
		goto a6
	}
	x2 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[266])))
	n2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < n2 {
		L = h1
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(h1))) = n2 + 1
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[266])))
	L = x4
eX:
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n3 {
		goto bV
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n4
	if n4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bV:
	h2 = 0
	ai = Fn8761(m, e, h2, h2)
	a = m.M
	if ai == 0 {
		n = 723
		o = L
		p = f
		q = c
		r = e
		s = g
		t = h
		u = h2
		goto a
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x6 = m.G12
	if x5 != x6 {
		goto eY
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if n5 <= 1073741823 {
		goto eZ
	}
	aV = ai
aj:
	n9 = 0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[267])))
	R = Fn8885(m, aV, x9)
	a = m.M
	if R == n9 {
		iA = aV
		goto ad
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bW:
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ya = m.G14
	if h4 != ya {
		goto e0
	}
	oc = *(*int32)(unsafe.Add(a, uint32(R)))
	if oc <= 1073741823 {
		goto e1
	}
	S = R
ak:
	of = *(*int32)(unsafe.Add(a, uint32(e)+4))
	og = *(*int32)(unsafe.Add(a, uint32(of)+56))
	if og == 0 {
		goto e2
	}
	oh = *(*int32)(unsafe.Add(a, uint32(og)+4))
	if oh != 0 {
		goto e3
	}
e2:
	yn = *(*int32)(unsafe.Add(a, uint32(of)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yn
	yo = m.G1
	yp = m.G15
	yq = *(*int32)(unsafe.Add(a, uint32(yp)))
	yr = m.Env.PyErr_Format(m, yq, yo+58385, b+64)
	a = m.M
	iA = S
	goto ad
bX:
	if 1073741823 < h3 {
		aV = fC
		goto aj
	}
	n8 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n8
	if n8 != 0 {
		aV = fC
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aV = fC
	goto aj
eY:
	n7 = m.Env.PyNumber_Long(m, ai)
	a = m.M
	if n7 == 0 {
		ry = ai
		goto a8
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	h3 = x7
	fC = n7
	goto bX
eZ:
	n6 = n5 + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = n6
	h3 = n6
	fC = ai
	goto bX
bY:
	if 1073741823 < h5 {
		S = fE
		goto ak
	}
	oe = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = oe
	if oe != 0 {
		S = fE
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	S = fE
	goto ak
e0:
	yb = m.G12
	if h4 != yb {
		goto e4
	}
	yc = m.G12
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+44))
	ye = m.T0[yd].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	fD = ye
bZ:
	if fD == 0 {
		ry = R
		goto a8
	}
	ym = *(*int32)(unsafe.Add(a, uint32(R)))
	h5 = ym
	fE = fD
	goto bY
e1:
	od = oc + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = od
	h5 = od
	fE = R
	goto bY
e4:
	yf = m.G34
	if h4 == yf {
		yg = m.G34
		yh = *(*int32)(unsafe.Add(a, uint32(yg)+44))
		yi = m.T0[yh].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		fD = yi
		goto bZ
	}
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[262])))
	yl = m.Env.PyObject_Format(m, R, yk)
	a = m.M
	fD = yl
	goto bZ
e3:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[268])))
	T = m.T0[oh].(func(*base.Module, int32, int32) int32)(m, e, yt)
	a = m.M
	if T == 0 {
		iA = S
		goto ad
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	yu = m.G14
	if h6 != yu {
		goto e5
	}
	oi = *(*int32)(unsafe.Add(a, uint32(T)))
	if oi <= 1073741823 {
		goto e6
	}
	as = T
al:
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = S
	ol = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = as
	yJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	om = *(*int32)(unsafe.Add(a, uint32(as)+16))
	on = 25
	oo = 31
	op = 2
	oq = 7
	at = Fn8762(m, b+192, 3, yJ+yK+1, om<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(om)>>(uint(op)%32))&oq|(ol<<(uint(on)%32)>>(uint(oo)%32)+int32(uint32(ol)>>(uint(op)%32))&oq))
	a = m.M
	if at != 0 {
		goto e7
	}
	h8 = 0
	bf = as
	bg = L
	bh = 723
	bi = S
	bj = f
	bk = c
	bl = e
	bm = g
	bn = h
	bo = h8
	bp = h8
	bq = h8
	goto k
b0:
	if 1073741823 < h7 {
		as = fG
		goto al
	}
	ok = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ok
	if ok != 0 {
		as = fG
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	as = fG
	goto al
e5:
	yv = m.G12
	if h6 != yv {
		goto e8
	}
	yw = m.G12
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+44))
	yy = m.T0[yx].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	fF = yy
b1:
	if fF != 0 {
		goto e9
	}
	rA = T
	rB = 723
	rC = S
	rD = 0
	goto a7
e6:
	oj = oi + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = oj
	fG = T
	h7 = oj
	goto b0
e8:
	yz = m.G34
	if h6 == yz {
		yA = m.G34
		yB = *(*int32)(unsafe.Add(a, uint32(yA)+44))
		yC = m.T0[yB].(func(*base.Module, int32) int32)(m, T)
		a = m.M
		fF = yC
		goto b1
	}
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[262])))
	yF = m.Env.PyObject_Format(m, T, yE)
	a = m.M
	fF = yF
	goto b1
e9:
	yG = *(*int32)(unsafe.Add(a, uint32(T)))
	fG = fF
	h7 = yG
	goto b0
e7:
	or = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < or {
		goto b2
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = os
	if os != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b2:
	ot = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ot {
		goto b3
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ou
	if ou != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b3:
	ov = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ov {
		goto b4
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ow
	if ow != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b4:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		iK = L
		iL = 727
		iM = 0
		iN = at
		goto Y
	}
	ox = 0
	oy = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[270])))
	yM = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[271])))
	yN = m.Env.PyDict_SetItem(m, X, yL, yM)
	a = m.M
	if yN < ox {
		rs = ox
		goto ba
	}
	oz = 0
	oA = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[272])))
	yP = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[273])))
	yQ = m.Env.PyDict_SetItem(m, X, yO, yP)
	a = m.M
	if yQ < oz {
		rs = oz
		goto ba
	}
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[236])))
	aW = Fn8756(m, yS)
	a = m.M
	if aW == 0 {
		fb = 0
		fc = 728
		fd = L
		fe = f
		ff = c
		fg = at
		fh = g
		fi = h
		fj = X
		goto l
	}
	yT = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[274])))
	yU = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(yU)+72))
	if oC == 0 {
		goto fa
	}
	yV = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, aW, oB)
	a = m.M
	bA = yV
fb:
	if bA == 0 {
		iz = aW
		goto ae
	}
	oD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oD {
		goto b5
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = oE
	if oE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b5:
	oF = 728
	oG = 0
	U = Fn8758(m, X, bA)
	a = m.M
	if U != 0 {
		goto fc
	}
	oH = 0
	bf = bA
	bg = L
	bh = oF
	bi = oH
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oH
	bq = X
	goto k
fa:
	yW = m.Env.PyObject_GetAttr(m, aW, oB)
	a = m.M
	bA = yW
	goto fb
fc:
	oI = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < oI {
		goto b6
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = oJ
	if oJ != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b6:
	h9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yX = m.G14
	if h9 != yX {
		goto fd
	}
	oK = *(*int32)(unsafe.Add(a, uint32(U)))
	if oK <= 1073741823 {
		goto fe
	}
	aX = U
am:
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[269])))
	cN = m.Env.PyUnicode_Concat(m, zb, aX)
	a = m.M
	if cN != 0 {
		goto ff
	}
	oN = 0
	bf = aX
	bg = L
	bh = oF
	bi = oN
	bj = f
	bk = c
	bl = at
	bm = g
	bn = h
	bo = oG
	bp = oN
	bq = X
	goto k
b7:
	if 1073741823 < ia {
		aX = fI
		goto am
	}
	oM = ia + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oM
	if oM != 0 {
		aX = fI
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aX = fI
	goto am
fd:
	yY = m.G12
	if h9 != yY {
		goto fg
	}
	yZ = m.G12
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+44))
	y1 = m.T0[y0].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	fH = y1
b8:
	if fH == 0 {
		iz = U
		goto ae
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(U)))
	fI = fH
	ia = y9
	goto b7
fe:
	oL = oK + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = oL
	fI = U
	ia = oL
	goto b7
fg:
	y2 = m.G34
	if h9 == y2 {
		y3 = m.G34
		y4 = *(*int32)(unsafe.Add(a, uint32(y3)+44))
		y5 = m.T0[y4].(func(*base.Module, int32) int32)(m, U)
		a = m.M
		fH = y5
		goto b8
	}
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[262])))
	y8 = m.Env.PyObject_Format(m, U, y7)
	a = m.M
	fH = y8
	goto b8
ff:
	oO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oO {
		goto b9
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oP
	if oP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b9:
	fJ = m.Env.PyNumber_InPlaceAdd(m, c, cN)
	a = m.M
	if fJ == 0 {
		iz = cN
		goto ae
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < oQ {
		goto ca
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = oR
	if oR != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ca:
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(oS <= 1073741823) {
		fK = 0
		w = L
		x = fJ
		D = fK
		E = fK
		F = fK
		G = fK
		H = X
		y = at
		goto c
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oT
	aJ = 0
	if oT == aJ {
		eh = L
		ei = fJ
		ej = c
		ek = aJ
		el = aJ
		em = aJ
		en = aJ
		eo = X
		ep = at
		goto m
	}
	w = L
	x = fJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = X
	y = at
	goto c
eW:
	oX = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[275])))
	oY = Fn8757(m, cO, zf)
	a = m.M
	if !(oX <= oY) {
		rp = cO
		rq = 730
		rr = oX
		goto bb
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < oZ {
		goto cb
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o0
	if o0 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cb:
	if oY == 0 {
		goto fh
	}
	o1 = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[277])))
	cP = Fn8753(m, zh, b+192, 1)
	a = m.M
	if cP != 0 {
		goto fi
	}
	n = 731
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fh:
	pd = 733
	ie = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(ie)+56))
	if pe == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+4))
	if pf == 0 {
		a6 = ie
		a7 = pd
		goto e
	}
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[278])))
	cQ = m.T0[pf].(func(*base.Module, int32, int32) int32)(m, d, zn)
	a = m.M
	if cQ != 0 {
		goto fj
	}
	n = 733
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fi:
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[276])))
	z = Fn8754(m, cP, zj)
	a = m.M
	if z == 0 {
		iC = cP
		iD = 731
		goto ab
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4 + 1
	if d4 == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	o2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < o2 {
		goto cc
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = o3
	if o3 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	o4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o4 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = o4 + 1
fk:
	zk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	zl = m.G23
	if zk == zl {
		goto fl
	}
	bB = z
	d7 = 0
	fL = -2147483648
	fM = b + 196
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	o9 = Fn8760(m, bB, fM, fL)
	a = m.M
	Fn8745(m, d7)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < pa {
		goto cd
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = pb
	if pb != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cd:
	pc = 0
	if o9 != 0 {
		rY = z
		rZ = o9
		r0 = pc
		goto a3
	}
	fb = z
	fc = 732
	fd = d
	fe = f
	ff = c
	fg = e
	fh = g
	fi = h
	fj = pc
	goto l
fl:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	o5 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < o5 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = o5 + 1
fm:
	o6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < o6 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = o6 + 1
fn:
	ic = 1
	id = b + 192
	o7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o7 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o8
	if o8 != 0 {
		bB = d5
		d7 = d6
		fL = ic
		fM = id
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bB = d5
	d7 = d6
	fL = ic
	fM = id
	goto ao
fj:
	pg = 0
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[279])))
	ph = Fn8757(m, cQ, zp)
	a = m.M
	if !(pg <= ph) {
		rp = cQ
		rq = 733
		rr = pg
		goto bb
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < pi {
		goto ce
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = pj
	if pj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ce:
	if ph == 0 {
		goto fo
	}
	zq = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[279])))
	pk = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < pk {
		aK = ig
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = pk + 1
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[279])))
	aK = zs
fp:
	pl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < pl {
		goto cf
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = pm
	if pm != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cf:
	ih = 0
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[280])))
	Y = Fn8753(m, zu, ih, ih)
	a = m.M
	if Y != 0 {
		goto fq
	}
	n = 735
	o = aK
	p = f
	q = c
	r = e
	s = g
	t = h
	u = ih
	goto a
fo:
	pu = 740
	ii = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(ii)+56))
	if pv == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	if pw == 0 {
		a6 = ii
		a7 = pu
		goto e
	}
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[278])))
	cR = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, d, zE)
	a = m.M
	if cR != 0 {
		goto fr
	}
	n = 740
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = 0
	goto a
fq:
	pn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pn {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Y
	po = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = zv
	pp = 0
	zw = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[282])))
	aj = m.Env.PyObject_VectorcallMethod(m, zw, b+192, int32(-2147483646), pp)
	a = m.M
	Fn8745(m, Y)
	a = m.M
	if aj == 0 {
		tw = 0
		tx = 736
		ty = aK
		tz = f
		tA = c
		tB = e
		tC = g
		tD = h
		tE = Y
		tF = pp
		goto au
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < pq {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = pq + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aj
	pr = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[283])))
	C = m.Env.PyObject_VectorcallMethod(m, zy, b+192, int32(-2147483646), pr)
	a = m.M
	Fn8745(m, aj)
	a = m.M
	if C == 0 {
		tG = 0
		tH = 737
		tI = aK
		tJ = f
		tK = c
		tL = e
		tM = g
		tN = h
		tO = aj
		tP = Y
		tQ = pr
		goto at
	}
	zz = m.G9
	if C == zz {
		goto cg
	}
	zA = m.G10
	if C == zA {
		goto cg
	}
	zB = m.G5
	if C != zB {
		goto fu
	}
cg:
	zC = m.G9
	rh = base.B2i32(C == zC)
	goto bd
fu:
	ps = 0
	pt = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ps <= pt {
		rh = pt
		goto bd
	}
	rn = 738
	ro = ps
	goto bc
fr:
	px = 0
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[284])))
	py = Fn8757(m, cR, zG)
	a = m.M
	if !(px <= py) {
		rF = cR
		rG = 740
		rH = px
		goto a5
	}
	pz = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < pz {
		goto ch
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = pA
	if pA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ch:
	if py == 0 {
		goto a6
	}
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[236])))
	aY = Fn8756(m, zI)
	a = m.M
	if aY == 0 {
		n = 741
		o = d
		p = f
		q = c
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	zJ = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[237])))
	zK = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(zK)+72))
	if pC == 0 {
		goto fv
	}
	zL = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, aY, pB)
	a = m.M
	bC = zL
fw:
	if bC != 0 {
		goto fx
	}
	iC = aY
	iD = 741
	goto ab
fv:
	zM = m.Env.PyObject_GetAttr(m, aY, pB)
	a = m.M
	bC = zM
	goto fw
fx:
	pD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pD {
		goto ci
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pE
	if pE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ci:
	pF = 0
	zN = m.G1
	zO = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[285])))
	pG = Fn8757(m, bC, zO)
	a = m.M
	if !(pF <= pG) {
		iO = 741
		iP = bC
		iQ = pF
		goto X
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < pH {
		goto cj
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = pI
	if pI != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cj:
	if pG == 0 {
		goto fy
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[286])))
	aZ = Fn8756(m, zQ)
	a = m.M
	if aZ == 0 {
		goto be
	}
	zR = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	zS = m.G23
	if zR == zS {
		goto fz
	}
	d8 = aZ
	il = 0
	pN = -2147483648
	pO = b + 196
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = il
	a0 = Fn8760(m, d8, pO, pN)
	a = m.M
	Fn8745(m, il)
	a = m.M
	pP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < pP {
		goto ck
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = pQ
	if pQ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ck:
	if a0 == 0 {
		goto be
	}
	zT = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[287])))
	zU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	pS = *(*int32)(unsafe.Add(a, uint32(zU)+72))
	if pS == 0 {
		goto fB
	}
	zV = m.T0[pS].(func(*base.Module, int32, int32) int32)(m, a0, pR)
	a = m.M
	bD = zV
fC:
	if bD != 0 {
		goto fD
	}
	iO = 742
	iP = a0
	iQ = 0
	goto X
fy:
	im = 0
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[288])))
	A = Fn8753(m, Ag, im, im)
	a = m.M
	if A != 0 {
		goto fE
	}
	n = 746
	o = d
	p = f
	q = c
	r = e
	s = g
	t = h
	u = im
	goto a
fz:
	ij = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < pJ {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(ik))) = pJ + 1
fF:
	pK = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = pK + 1
fG:
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pL {
		goto cl
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pM
	if pM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cl:
	d8 = ij
	il = ik
	pN = 1
	pO = b + 192
	goto fA
fB:
	zW = m.Env.PyObject_GetAttr(m, a0, pR)
	a = m.M
	bD = zW
	goto fC
fD:
	pT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cm:
	pV = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[289])))
	aL = Fn8820(m, bD, zY, pV)
	a = m.M
	if aL == 0 {
		bH = bD
		bI = 742
		bJ = pV
		bK = 0
		goto i
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < pW {
		goto cn
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = pX
	if pX != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cn:
	pY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pY {
		goto co
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pZ
	if pZ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
co:
	zZ = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+uint32(_consts[236])))
	a1 = Fn8756(m, z0)
	a = m.M
	if a1 == 0 {
		n = 743
		o = d
		p = f
		q = c
		r = aL
		s = g
		t = h
		u = 0
		goto a
	}
	z1 = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[237])))
	z2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(z2)+72))
	if p1 == 0 {
		goto fH
	}
	z3 = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, a1, p0)
	a = m.M
	a2 = z3
fI:
	if a2 != 0 {
		goto fJ
	}
	cS = 0
	iR = 743
	iS = d
	iT = a1
	iU = f
	iV = c
	iW = aL
	iX = g
	iY = h
	iZ = cS
	i0 = cS
	i1 = cS
	i2 = cS
	i3 = cS
	i4 = cS
	goto W
fH:
	z4 = m.Env.PyObject_GetAttr(m, a1, p0)
	a = m.M
	a2 = z4
	goto fI
fJ:
	p2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < p2 {
		goto cp
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = p3
	if p3 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cp:
	p4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p4 {
		goto cq
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p5
	if p5 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cq:
	z5 = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[236])))
	a3 = Fn8756(m, z6)
	a = m.M
	if a3 == 0 {
		iK = a2
		iL = 744
		iM = 0
		iN = aL
		goto Y
	}
	z7 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[290])))
	z8 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(z8)+72))
	if p7 == 0 {
		goto fK
	}
	z9 = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, a3, p6)
	a = m.M
	aM = z9
fL:
	if aM != 0 {
		goto fM
	}
	rt = a3
	ru = a2
	rv = 744
	rw = 0
	rx = aL
	goto a9
fK:
	Aa = m.Env.PyObject_GetAttr(m, a3, p6)
	a = m.M
	aM = Aa
	goto fL
fM:
	p8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < p8 {
		goto cr
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = p9
	if p9 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cr:
	Ab = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(Ab)+uint32(_consts[291])))
	Ac = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(Ac)+72))
	if qb == 0 {
		goto fN
	}
	Ad = m.T0[qb].(func(*base.Module, int32, int32) int32)(m, aM, qa)
	a = m.M
	d9 = Ad
fO:
	if d9 != 0 {
		goto fP
	}
	a9 = a2
	ba = 744
	bb = aM
	bc = 0
	bd = aL
	goto d
fN:
	Ae = m.Env.PyObject_GetAttr(m, aM, qa)
	a = m.M
	d9 = Ae
	goto fO
fP:
	qc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < qc {
		goto cs
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = qd
	if qd != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cs:
	qe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < qe {
		r1 = a2
		r2 = d9
		r3 = aL
		goto a2
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = qf
	ak = 0
	if qf == ak {
		eh = a2
		ei = d9
		ej = c
		ek = ak
		el = ak
		em = ak
		en = ak
		eo = ak
		ep = aL
		goto m
	}
	w = a2
	x = d9
	D = ak
	E = ak
	F = ak
	G = ak
	H = ak
	y = aL
	goto c
fE:
	qg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = qg + 1
fQ:
	Ah = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[286])))
	a4 = Fn8756(m, Ai)
	a = m.M
	if a4 == 0 {
		goto bf
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Ak = m.G23
	if Aj == Ak {
		goto fR
	}
	ea = a4
	ql = b + 196
	qm = -2147483648
	ip = 0
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ip
	eb = Fn8760(m, ea, ql, qm)
	a = m.M
	Fn8745(m, ip)
	a = m.M
	qn = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qn {
		goto ct
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qo
	if qo != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ct:
	if eb == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	qp = 0
	k = m.Env.PyObject_VectorcallMethod(m, Am, b+192, int32(-2147483643), qp)
	a = m.M
	Fn8745(m, A)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qq {
		goto cu
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qr
	if qr != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cu:
	if k != 0 {
		goto fT
	}
	fN = 0
	ju = fN
	jv = 747
	jw = d
	jx = f
	jy = c
	jz = e
	jA = g
	jB = h
	jC = A
	jD = fN
	jE = fN
	jF = fN
	jG = qp
	goto S
fR:
	in = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	io = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	qh = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qh {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qh + 1
fU:
	qi = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qi {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qi + 1
fV:
	qj = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < qj {
		goto cv
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = qk
	if qk != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cv:
	ea = in
	ql = b + 192
	qm = 1
	ip = io
	goto fS
fT:
	qs = *(*int32)(unsafe.Add(a, uint32(k)+4))
	An = m.G32
	if qs == An {
		goto fW
	}
	Ao = m.G31
	if qs != Ao {
		goto fX
	}
	qt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qt != 3 {
		ec = qt
		goto cw
	}
	qu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(qu)))
	qv = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < qv {
		iq = qu
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = qv + 1
	Ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	iq = Ap
fY:
	fP = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qw {
		qx = iq
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qw + 1
	Aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	qx = Aq
fZ:
	ir = *(*int32)(unsafe.Add(a, uint32(qx)+8))
	qy = *(*int32)(unsafe.Add(a, uint32(ir)))
	if qy <= 1073741823 {
		qG = qy
		qH = fO
		iu = ir
		qI = fP
		goto cx
	}
	ed = fO
	ee = ir
	ef = fP
cy:
	qJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qJ {
		bE = ed
		bF = ee
		bG = ef
		goto z
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qK
	if qK == 0 {
		qR = k
		qS = ed
		qT = ee
		qU = ef
		goto cz
	}
	bE = ed
	bF = ee
	bG = ef
z:
	qV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qV {
		goto cA
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qW
	if qW != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cA:
	qX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qX {
		goto cB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = qY
	if qY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cB:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if qZ <= 1073741823 {
		goto f0
	}
	fT = 0
	w = bE
	x = bF
	D = A
	E = fT
	F = fT
	G = fT
	H = fT
	y = bG
	goto c
cz:
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
	bE = qS
	bF = qT
	bG = qU
	goto z
f1:
	qL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qL {
		goto cC
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qM
	if qM != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cC:
	Ay = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(Az)+112))
	cT = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cT != 0 {
		goto f2
	}
	qN = 0
	iv = Ay + 20997
	iw = qN
	ix = qN
	goto ai
cD:
	bH = k
	bI = 747
	bJ = 0
	bK = A
	goto i
fX:
	V = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if V != 0 {
		goto f1
	}
	goto cD
cx:
	*(*int32)(unsafe.Add(a, uint32(iu))) = qG + 1
	ed = qH
	ee = iu
	ef = qI
	goto cy
f3:
	fQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	qD = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < qD {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = qD + 1
f4:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	qE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < qE {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = qE + 1
f5:
	it = *(*int32)(unsafe.Add(a, uint32(k)+24))
	qF = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741824 <= qF {
		ed = fQ
		ee = it
		ef = fR
		goto cy
	}
	qG = qF
	qH = fQ
	iu = it
	qI = fR
	goto cx
cw:
	if ec < 4 {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	Ar = m.G1
	As = m.G26
	At = *(*int32)(unsafe.Add(a, uint32(As)))
	Au = m.Env.PyErr_Format(m, At, Ar+99663, b+16)
	a = m.M
	goto cD
fW:
	qz = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if qz == 3 {
		goto f3
	}
	ec = qz
	goto cw
f6:
	is = 0
	qA = 747
	if ec < is {
		bH = k
		bI = qA
		bJ = is
		bK = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	qB = m.G1
	if ec == 1 {
		goto f7
	}
	qC = 20997
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = qB + qC
	Av = m.G26
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)))
	Ax = m.Env.PyErr_Format(m, Aw, qB+42843, b+32)
	a = m.M
	bH = k
	bI = qA
	bJ = is
	bK = A
	goto i
f7:
	qC = 100125
	goto f8
f2:
	AA = m.G1
	cU = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if cU == 0 {
		iv = AA + 100125
		iw = 1
		ix = 0
		goto ai
	}
	AB = m.G1
	eg = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if eg == 0 {
		iv = AB + 20997
		iw = 2
		ix = cU
		goto ai
	}
	qO = 0
	AC = m.T0[fS].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	AD = Fn8848(m, AC, 3)
	a = m.M
	if !(qO <= AD) {
		ey = cT
		b0 = V
		ez = f
		eA = d
		eB = 747
		eC = 0
		eD = eg
		eE = c
		eF = e
		eG = g
		eH = h
		eI = A
		eJ = qO
		eK = cU
		goto o
	}
	qP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < qP {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = qQ
	if qQ != 0 {
		bE = cT
		bF = eg
		bG = cU
		goto z
	}
	qR = V
	qS = cT
	qT = eg
	qU = cU
	goto cz
f0:
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q0
	a5 = 0
	if q0 != 0 {
		w = bE
		x = bF
		D = A
		E = a5
		F = a5
		G = a5
		H = a5
		y = bG
		goto c
	}
	eh = bE
	ei = bF
	ej = c
	ek = A
	el = a5
	em = a5
	en = a5
	eo = a5
	ep = bG
	goto m
dH:
	rj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < rj {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = rj + 1
f9:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[293])))
	fV = m.Env.PyObject_VectorcallMethod(m, AP, b+192, int32(-2147483647), iy)
	a = m.M
	Fn8745(m, C)
	a = m.M
	if fV == 0 {
		rn = 739
		ro = iy
		goto bc
	}
	rk = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(rk <= 1073741823) {
		rl = 0
		w = aK
		x = c
		D = rl
		E = aj
		F = Y
		G = C
		H = rl
		y = fV
		goto c
	}
	rm = rk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = rm
	fW = 0
	if rm != 0 {
		w = aK
		x = c
		D = fW
		E = aj
		F = Y
		G = C
		H = fW
		y = fV
		goto c
	}
	eh = aK
	ei = c
	ej = e
	ek = fW
	el = aj
	em = Y
	en = C
	eo = fW
	ep = fV
	goto m
dG:
	AR = m.G12
	if iB != AR {
		goto ga
	}
	AS = m.G12
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+44))
	AU = m.T0[AT].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	fY = AU
cE:
	if fY != 0 {
		aN = fY
		goto aa
	}
	iC = au
	iD = 719
	goto ab
ga:
	AV = m.G34
	if iB == AV {
		AW = m.G34
		AX = *(*int32)(unsafe.Add(a, uint32(AW)+44))
		AY = m.T0[AX].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		fY = AY
		goto cE
	}
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[262])))
	A1 = m.Env.PyObject_Format(m, c, A0)
	a = m.M
	fY = A1
	goto cE
dF:
	rT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < rT {
		goto cF
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = rU
	if rU != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cF:
	rV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < rV {
		rX = 0
		goto gb
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = rW
	bL = 0
	if rW == bL {
		sd = aN
		se = d
		sf = iE
		sg = c
		sh = e
		si = bL
		sj = bL
		sk = bL
		sl = bL
		sm = bL
		goto aZ
	}
	rX = bL
gb:
	rY = 0
	rZ = iE
	r0 = rX
	goto a3
Z:
	ju = iJ
	jv = 751
	jw = w
	jx = f
	jy = x
	jz = y
	jA = g
	jB = h
	jC = D
	jD = E
	jE = F
	jF = G
	jG = H
	goto S
dE:
	sb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sb {
		goto gc
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = sc
	if sc == 0 {
		sd = cV
		se = w
		sf = iI
		sg = x
		sh = y
		si = D
		sj = E
		sk = F
		sl = G
		sm = H
		goto aZ
	}
gc:
	dn = 0
	do = w
	dp = iI
	dq = f
	dr = x
	ds = y
	dt = g
	du = h
	dv = D
	dw = E
	dx = F
	dy = G
	dz = H
	goto H
c3:
	sw = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[227])))
	i8 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[236])))
	Bk = *(*int32)(unsafe.Add(a, uint32(i8)+12))
	ex = m.Env.X_PyDict_GetItem_KnownHash(m, Bj, i8, Bk)
	a = m.M
	if ex == 0 {
		goto gd
	}
	sx = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < sx {
		aO = ex
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = sx + 1
	aO = ex
cG:
	Bo = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[237])))
	Bp = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(Bp)+72))
	if sB == 0 {
		goto ge
	}
	Bq = m.T0[sB].(func(*base.Module, int32, int32) int32)(m, aO, sA)
	a = m.M
	i9 = Bq
gf:
	if i9 != 0 {
		goto gg
	}
	Z = 0
	gl = aO
	gm = O
	gn = ae
	gp = Z
	gq = 676
	gr = Z
	gs = Z
	gt = Z
	gu = Z
	gv = Z
	gw = Z
	gx = Z
	gy = Z
	gz = Z
	gA = Z
	gB = Z
	goto az
gd:
	sy = m.Env.PyErr_Occurred(m)
	a = m.M
	if sy == 0 {
		goto cH
	}
	Bl = m.G18
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bn = m.Env.PyErr_GivenExceptionMatches(m, sy, Bm)
	a = m.M
	if Bn != 0 {
		goto gh
	}
	gk = 676
	goto s
cH:
	sz = Fn8770(m, i8)
	a = m.M
	if sz != 0 {
		aO = sz
		goto cG
	}
	gk = 676
	goto s
gh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cH
ge:
	Br = m.Env.PyObject_GetAttr(m, aO, sA)
	a = m.M
	i9 = Br
	goto gf
gg:
	sC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sC {
		goto cI
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sD
	if sD != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cI:
	av = 0
	c7 = O
	c8 = ae
	c9 = 0
	da = i9
	db = av
	dc = av
	dd = av
	de = av
	df = av
	dg = av
	dh = av
	di = av
	dj = av
	dk = av
	goto E
cY:
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = sJ
	ja = 0
	if sJ == ja {
		s5 = gl
		s6 = gm
		s7 = gn
		s8 = gp
		s9 = gq
		ta = gr
		tb = gs
		tc = gt
		td = gu
		te = gv
		tf = gw
		tg = gx
		th = ja
		ti = gy
		tj = gz
		tk = gA
		tl = gB
		goto aw
	}
	b1 = gm
	b2 = gn
	b3 = gp
	b4 = gq
	b5 = gr
	b6 = gs
	b7 = gt
	b8 = gu
	b9 = gv
	ca = gw
	cb = gx
	cc = ja
	cd = gy
	ce = gz
	cf = gA
	cg = gB
	goto j
cR:
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = s4
	ax = 0
	if s4 != 0 {
		b1 = ax
		b2 = ax
		b3 = bg
		b4 = bh
		b5 = bi
		b6 = bj
		b7 = bk
		b8 = bl
		b9 = bm
		ca = bn
		cb = bo
		cc = bp
		cd = ax
		ce = ax
		cf = ax
		cg = bq
		goto j
	}
	s5 = bf
	s6 = ax
	s7 = ax
	s8 = bg
	s9 = bh
	ta = bi
	tb = bj
	tc = bk
	td = bl
	te = bm
	tf = bn
	tg = bo
	th = bp
	ti = ax
	tj = ax
	tk = ax
	tl = bq
	goto aw
}
func Fn9689(m *base.Module, l0 int32) int32 {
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
	eE = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[294])))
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
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[294]))) = l0
	c4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[295]))) = c4
	dp = 0
	if c4 != 0 {
		goto b8
	}
	d = dp
	e = 1
a:
	wy = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[294])))
	if nE == 0 {
		goto b9
	}
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[295])))
	if d^1|base.B2i32(wA == 0) != 0 {
		do = nE
		goto ca
	}
	eC = m.G1
	Fn9711(m, eC+37419, e, eC+1923)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[294])))
	if nF == 0 {
		goto k
	}
	do = nF
ca:
	wB = m.G1
	*(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[294]))) = 0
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
	wH = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[294])))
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
	m.Env.PyErr_SetString(m, nN, nL+97086)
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
	eJ = m.Env.PyImport_AddModuleRef(m, eI+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[296]))) = eJ
	if eJ == 0 {
		d = dp
		e = 1
		goto a
	}
	eK = m.G1
	eL = m.Env.PyImport_AddModuleRef(m, eK+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[297]))) = eL
	if eL == 0 {
		d = dp
		e = 1
		goto a
	}
	eM = 0
	dq = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[294])))
	nP = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[296])))
	nQ = m.Env.PyObject_SetAttrString(m, nO, dq+80526, nP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ds + 37424
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds + 43845
	eO = b + 48
	nS = m.Env.PyOS_snprintf(m, eO, int32(200), ds+65154, b+eN)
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
	*(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[298]))) = eR
	if eR == 0 {
		d = eQ
		e = 1
		goto a
	}
	eS = 0
	eT = m.G1
	eU = m.Env.PyBytes_FromStringAndSize(m, eT+100125, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[299]))) = eU
	if eU == 0 {
		d = eS
		e = 1
		goto a
	}
	eV = 0
	eW = m.G1
	eX = m.Env.PyUnicode_FromStringAndSize(m, eW+100125, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[300]))) = eX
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
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(nV+541664+dv))))
	bF = eZ
	c5 = nW | 65280
	aY = dv + 1
cg:
	if c5&1 == 0 {
		goto ch
	}
	nX = m.G1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(nX+541664+aY))))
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
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(n2+540928+c9))))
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
	e2 = nZ + 541664 + aY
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
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0+541664+aY+2))))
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
	m.Env.PyErr_SetString(m, wx, wv+64376)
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
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(fa+541600+dc+56))))
	fb = n6 & 1023
	fc = m.Env.PyBytes_FromStringAndSize(m, ck+dD, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa+920356+dc+920))) = fc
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
	*(*int32)(unsafe.Add(a, uint32(n5+920356+c9+200))) = db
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
	n8 = *(*int32)(unsafe.Add(a, uint32(n7+920356+dG)))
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
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[301]))) = fj
	if fj == 0 {
		d = dI
		e = dH
		goto a
	}
	ob = m.G1
	fk = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[302]))) = fk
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
	fn = Fn9690(m, 0, fm+801216, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[303]))) = fn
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[303])))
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
	fs = Fn9690(m, fq, fr+801304, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[304]))) = fs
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
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[305])))
	if om == 0 {
		goto cz
	}
	dK = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[294])))
	oo = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[306])))
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[307])))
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
	os = m.Env.PyDict_GetItemString(m, dL, or+37424)
	a = m.M
	if os != 0 {
		goto cA
	}
	ft = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[294])))
	ou = m.Env.PyDict_SetItemString(m, dL, ft+37424, ot)
	a = m.M
	if ou < 0 {
		goto e
	}
cA:
	ov = Fn9691(m)
	a = m.M
	if ov < 0 {
		goto e
	}
	ow = Fn9692(m)
	a = m.M
	if ow < 0 {
		goto e
	}
	ox = Fn9693(m)
	a = m.M
	if ox < 0 {
		goto e
	}
	oy = Fn9694(m)
	a = m.M
	if oy < 0 {
		goto e
	}
	oz = Fn9695(m)
	a = m.M
	if oz < 0 {
		goto e
	}
	oA = Fn9696(m)
	a = m.M
	if oA < 0 {
		goto e
	}
	oB = Fn9697(m)
	a = m.M
	if oB < 0 {
		goto e
	}
	oC = Fn9698(m)
	a = m.M
	if oC < 0 {
		goto e
	}
	bG = 1
	cn = 0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[308])))
	bH = Fn9699(m, oE, cn, cn, cn, cn)
	a = m.M
	if bH != 0 {
		goto cB
	}
	d = bG
	e = 5
	goto a
cx:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[303])))
	fq = oh
	goto S
e:
	nz = 1
	d = nz
	e = nz
	goto a
cB:
	fu = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[295])))
	oG = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[308])))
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
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[309])))
	bI = Fn9699(m, oJ, co, co, co, co)
	a = m.M
	if bI == 0 {
		d = bG
		e = 6
		goto a
	}
	fx = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[295])))
	oL = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[309])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oN
	dM = 0
	oO = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[311])))
	aZ = Fn9699(m, oO, b+48, 1, dM, dM)
	a = m.M
	if aZ == 0 {
		d = 1
		e = 7
		goto a
	}
	fB = 7
	oP = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[310])))
	bJ = Fn9700(m, aZ, fC)
	a = m.M
	if bJ == 0 {
		F = aZ
		G = fB
		H = dM
		goto d
	}
	fD = 0
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[295])))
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
	oT = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oT
	dN = 0
	oU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[313])))
	a0 = Fn9699(m, oU, b+48, 1, dN, dN)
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
	fK = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[312])))
	bK = Fn9700(m, a0, fK)
	a = m.M
	if bK == 0 {
		F = a0
		G = fJ
		H = dN
		goto d
	}
	fL = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[295])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o0
	o1 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o1
	dO = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[317])))
	ac = Fn9699(m, o2, b+48, 3, dO, dO)
	a = m.M
	if ac == 0 {
		d = 1
		e = 9
		goto a
	}
	dP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[316])))
	fR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[315])))
	bL = 9
	fS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[314])))
	bM = Fn9700(m, ac, fS)
	a = m.M
	if bM == 0 {
		F = ac
		G = bL
		H = dO
		goto d
	}
	fT = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[295])))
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
	bN = Fn9700(m, ac, fR)
	a = m.M
	if bN == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fW = 0
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[295])))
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
	bO = Fn9700(m, ac, fQ)
	a = m.M
	if bO == 0 {
		aC = ac
		aD = bL
		goto j
	}
	fZ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[295])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	dQ = 0
	ph = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[323])))
	s = Fn9699(m, ph, b+48, 5, dQ, dQ)
	a = m.M
	if s == 0 {
		d = 1
		e = 10
		goto a
	}
	cp = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[322])))
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[321])))
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[320])))
	f7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[319])))
	ak = 10
	f8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[318])))
	bQ = Fn9700(m, s, f8)
	a = m.M
	if bQ == 0 {
		F = s
		G = ak
		H = dQ
		goto d
	}
	f9 = 0
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[295])))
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
	bR = Fn9700(m, s, f7)
	a = m.M
	if bR == 0 {
		aC = s
		aD = ak
		goto j
	}
	gc = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[295])))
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
	bS = Fn9700(m, s, f6)
	a = m.M
	if bS == 0 {
		aC = s
		aD = ak
		goto j
	}
	gf = 0
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[295])))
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
	bT = Fn9700(m, s, f5)
	a = m.M
	if bT == 0 {
		aC = s
		aD = ak
		goto j
	}
	gi = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[295])))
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
	bU = Fn9700(m, s, f4)
	a = m.M
	if bU == 0 {
		aC = s
		aD = ak
		goto j
	}
	gl = 0
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[295])))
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
	px = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = px
	py = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pz
	dR = 0
	pA = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[327])))
	ad = Fn9699(m, pA, b+48, 3, dR, dR)
	a = m.M
	if ad == 0 {
		d = 1
		e = 12
		goto a
	}
	dS = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[326])))
	gs = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[325])))
	bV = 12
	gt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[324])))
	bW = Fn9700(m, ad, gt)
	a = m.M
	if bW == 0 {
		F = ad
		G = bV
		H = dR
		goto d
	}
	gu = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[295])))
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
	bX = Fn9700(m, ad, gs)
	a = m.M
	if bX == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gx = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[295])))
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
	bY = Fn9700(m, ad, gr)
	a = m.M
	if bY == 0 {
		aC = ad
		aD = bV
		goto j
	}
	gA = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[295])))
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
	pK = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[329])))
	gF = 1
	pM = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[330])))
	a1 = Fn9699(m, pL, b+48, gF, pM, gF)
	a = m.M
	if a1 == 0 {
		d = 1
		e = 14
		goto a
	}
	gG = 14
	pN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[328])))
	bZ = Fn9700(m, a1, gH)
	a = m.M
	if bZ == 0 {
		aC = a1
		aD = gG
		goto j
	}
	gI = 0
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[295])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[295])))
	pS = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[331])))
	pT = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[332])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if !(0 <= pU) {
		d = 1
		e = 16
		goto a
	}
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[308])))
	aE = Fn9701(m, pW)
	a = m.M
	if aE == 0 {
		d = 1
		e = 26
		goto a
	}
	pX = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[333])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[334])))
	p3 = m.Env.PyObject_RichCompare(m, a2, p2, int32(5))
	a = m.M
	gR = Fn9702(m, p3)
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
	qw = m.G13
	qx = m.G12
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
	p4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[335])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[318])))
	p6 = m.Env.PyDict_SetItem(m, u, p4, p5)
	a = m.M
	if p6 < gU {
		ex = gU
		goto z
	}
	dW = 0
	gW = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[336])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[337])))
	p9 = m.Env.PyDict_SetItem(m, u, p7, p8)
	a = m.M
	if p9 < dW {
		ex = dW
		goto z
	}
	cq = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[338])))
	qb = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[339])))
	qc = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[295])))
	qd = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[340])))
	aF = Fn9703(m, cq+801024, qa, qb, qc, qd)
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
	qf = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[295])))
	qg = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[338])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[335])))
	qj = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[318])))
	qk = m.Env.PyDict_SetItem(m, u, qi, qj)
	a = m.M
	if qk < g1 {
		ev = g1
		goto A
	}
	dX = 0
	g3 = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[336])))
	qm = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[337])))
	qn = m.Env.PyDict_SetItem(m, u, ql, qm)
	a = m.M
	if qn < dX {
		ev = dX
		goto A
	}
	cs = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[338])))
	qp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[339])))
	qq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[295])))
	qr = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[341])))
	aG = Fn9703(m, cs+801040, qo, qp, qq, qr)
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
	qt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[295])))
	qu = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[338])))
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
	qy = m.G14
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
	qz = m.G43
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
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[314])))
	b2 = Fn9701(m, qB)
	a = m.M
	if b2 == 0 {
		hd = 0
		v = 94
		w = hd
		x = a3
		y = hd
		goto c
	}
	aH = Fn9704(m, a3, b2)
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
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[328])))
	aI = Fn9701(m, qD)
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
	hi = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[342])))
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
	b3 = Fn9704(m, aH, a4)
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
	qI = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[295])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[343])))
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
	qL = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[344])))
	qM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[318])))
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
	qO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[336])))
	qP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[345])))
	qQ = m.Env.PyDict_SetItem(m, ae, qO, qP)
	a = m.M
	if qQ < d0 {
		ah = ae
		ai = dZ
		aj = d0
		goto h
	}
	cu = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[346])))
	qS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[339])))
	qT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[295])))
	qU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[347])))
	aJ = Fn9703(m, cu+801056, qR, qS, qT, qU)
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
	qW = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[295])))
	qX = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[346])))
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
	qZ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[348])))
	q0 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[318])))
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
	q2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[336])))
	q3 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[318])))
	q4 = m.Env.PyDict_SetItem(m, af, q2, q3)
	a = m.M
	if q4 < d2 {
		ch = d1
		ci = af
		cj = d2
		goto m
	}
	cw = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[349])))
	q6 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[339])))
	q7 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[295])))
	q8 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[350])))
	aK = Fn9703(m, cw+801072, q5, q6, q7, q8)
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
	ra = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[295])))
	rb = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[349])))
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
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[351])))
	rf = m.G10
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
	rh = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[352])))
	ri = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[353])))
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
	rk = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[354])))
	rl = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[318])))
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
	rn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[351])))
	ro = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[337])))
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
	rq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[352])))
	rr = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[355])))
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
	rt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[336])))
	ru = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[356])))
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
	rw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[357])))
	rx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[339])))
	ry = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[295])))
	rz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[358])))
	ar = Fn9703(m, cy+801088, rw, rx, ry, rz)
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
	rB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[295])))
	rC = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[357])))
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
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[319])))
	b4 = Fn9701(m, rF)
	a = m.M
	if b4 == 0 {
		d = 1
		e = 232
		goto a
	}
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[359])))
	b5 = Fn9705(m, b4, rH)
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
	rI = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[295])))
	rJ = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[360])))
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
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[325])))
	b6 = Fn9701(m, rM)
	a = m.M
	if b6 == 0 {
		goto aK
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[360])))
	cz = Fn9701(m, rO)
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
	b7 = Fn9706(m, b6, b+52, -2147483647)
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
	rP = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[295])))
	rQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[361])))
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
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[315])))
	b9 = Fn9701(m, rT)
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
	f = Fn9707(m, A)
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
	o = Fn9708(m, f)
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
	in = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[362])))
	rU = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[339])))
	rV = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[363])))
	c = Fn9709(m, o, f, in, in, rU, rV)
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
	rX = m.Env.PyDict_SetItemString(m, c, rW+80962, A)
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
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[316])))
	cA = Fn9701(m, rZ)
	a = m.M
	if cA == ir {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a5 = Fn9706(m, cA, b+52, -2147483648)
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
	r1 = m.G11
	r2 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[364])))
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
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[316])))
	cB = Fn9701(m, r6)
	a = m.M
	if cB == iz {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a6 = Fn9706(m, cB, b+52, -2147483648)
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
	r8 = m.G11
	r9 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[365])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[316])))
	cC = Fn9701(m, sd)
	a = m.M
	if cC == iH {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a7 = Fn9706(m, cC, b+52, -2147483648)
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
	sf = m.G11
	sg = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[366])))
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
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[316])))
	cD = Fn9701(m, sk)
	a = m.M
	if cD == iP {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a8 = Fn9706(m, cD, b+52, -2147483648)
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
	sm = m.G11
	sn = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[367])))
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
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[316])))
	cE = Fn9701(m, sr)
	a = m.M
	if cE == iX {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	a9 = Fn9706(m, cE, b+52, -2147483648)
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
	st = m.G11
	su = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[368])))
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
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[316])))
	cF = Fn9701(m, sy)
	a = m.M
	if cF == i5 {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ba = Fn9706(m, cF, b+52, -2147483648)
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
	sA = m.G11
	sB = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[369])))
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
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[316])))
	cG = Fn9701(m, sF)
	a = m.M
	if cG == jd {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bb = Fn9706(m, cG, b+52, -2147483648)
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
	sH = m.G11
	sI = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[370])))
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
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[316])))
	cH = Fn9701(m, sM)
	a = m.M
	if cH == jl {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	bc = Fn9706(m, cH, b+52, -2147483648)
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
	sO = m.G11
	sP = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[371])))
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
	sS = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[336])))
	sT = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[372])))
	sU = m.Env.PyDict_SetItem(m, as, sS, sT)
	a = m.M
	if sU < d9 {
		et = d9
		eu = as
		goto F
	}
	cI = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[373])))
	sW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[339])))
	sX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[295])))
	sY = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[374])))
	bd = Fn9703(m, cI+801104, sV, sW, sX, sY)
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
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn9706(m, s1, b+52, -2147483647)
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
	s3 = m.G11
	s4 = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[376])))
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
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[362])))
	bf = Fn9710(m, o, s8, f, c)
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
	ta = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[295])))
	tb = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[362])))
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
	td = m.G18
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
	C = Fn9707(m, B)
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
	X = Fn9708(m, C)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[377])))
	tf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[339])))
	tg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[378])))
	t = Fn9709(m, X, C, jQ, jQ, tf, tg)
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
	ti = m.Env.PyDict_SetItemString(m, t, th+80962, B)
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
	tj = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[379])))
	tk = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[360])))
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
	tn = m.G11
	to = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[380])))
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
	tr = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[379])))
	ts = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[360])))
	tt = m.Env.PyDict_SetItem(m, au, tr, ts)
	a = m.M
	if tt < j1 {
		es = j1
		goto H
	}
	ec = 0
	j3 = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[336])))
	tv = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[345])))
	tw = m.Env.PyDict_SetItem(m, au, tu, tv)
	a = m.M
	if tw < ec {
		es = ec
		goto H
	}
	cK = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[381])))
	ty = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[339])))
	tz = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[295])))
	tA = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[382])))
	av = Fn9703(m, cK+801120, tx, ty, tz, tA)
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
	tD = m.G11
	tE = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[383])))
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
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[377])))
	bg = Fn9710(m, X, tI, C, t)
	a = m.M
	if bg == 0 {
		goto bp
	}
	tJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	j9 = 0
	ka = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[295])))
	tL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[377])))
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
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[314])))
	cb = Fn9701(m, tO)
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
	q = Fn9707(m, D)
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
	r = Fn9708(m, q)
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
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[384])))
	tP = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[339])))
	p = Fn9709(m, r, q, kq, kq, tP, ko)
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
	tR = m.Env.PyDict_SetItemString(m, p, tQ+80962, D)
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
	tT = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[316])))
	cM = Fn9701(m, tT)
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
	bh = Fn9706(m, cM, b+52, -2147483648)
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
	tV = m.G11
	tW = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[385])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[336])))
	t0 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[386])))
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
	t2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[387])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[339])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[295])))
	t5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[388])))
	ax = Fn9703(m, cN+801136, t2, t3, t4, t5)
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
	t8 = m.G11
	t9 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[389])))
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
	uc = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[336])))
	ud = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[386])))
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
	uf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[390])))
	ug = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[339])))
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[295])))
	ui = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[391])))
	az = Fn9703(m, cP+801152, uf, ug, uh, ui)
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
	ul = m.G11
	um = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[392])))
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
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[384])))
	bi = Fn9710(m, r, uq, q, p)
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
	us = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[295])))
	ut = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[384])))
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
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[384])))
	aM = Fn9701(m, uw)
	a = m.M
	if aM == 0 {
		d = 1
		e = 373
		goto a
	}
	ux = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[385])))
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
	uB = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[295])))
	uC = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[385])))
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
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[319])))
	aN = Fn9701(m, uF)
	a = m.M
	if aN == 0 {
		d = 1
		e = 376
		goto a
	}
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[384])))
	aO = Fn9701(m, uH)
	a = m.M
	if aO == 0 {
		br = 376
		bs = ei
		bt = aN
		goto n
	}
	uI = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[385])))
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
	cc = Fn9705(m, aN, bk)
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
	uM = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[295])))
	uN = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[393])))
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
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[320])))
	cd = Fn9701(m, uQ)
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
	ag = Fn9707(m, E)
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
	aP = Fn9708(m, ag)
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
	lp = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[394])))
	uR = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[339])))
	uS = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[395])))
	al = Fn9709(m, aP, ag, lp, lp, uR, uS)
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
	uU = m.Env.PyDict_SetItemString(m, al, uT+80962, E)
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
	uV = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[396])))
	uW = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[397])))
	uX = m.Env.PyDict_SetItem(m, am, uV, uW)
	a = m.M
	if uX < lt {
		dk = lt
		goto t
	}
	lv = 0
	lw = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[398])))
	uZ = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[372])))
	u0 = m.Env.PyDict_SetItem(m, am, uY, uZ)
	a = m.M
	if u0 < lv {
		dk = lv
		goto t
	}
	lx = 0
	ly = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[399])))
	u2 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[400])))
	u3 = m.Env.PyDict_SetItem(m, am, u1, u2)
	a = m.M
	if u3 < lx {
		dk = lx
		goto t
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	u5 = m.G11
	u6 = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[380])))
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
	va = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[394])))
	bl = Fn9710(m, aP, va, ag, al)
	a = m.M
	if bl == 0 {
		goto br
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	lE = 0
	lF = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[295])))
	vd = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[394])))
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
	vf = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[352])))
	vg = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[401])))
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
	vi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[354])))
	vj = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[318])))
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
	vl = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[402])))
	vm = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[362])))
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
	vo = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[352])))
	vp = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[355])))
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
	vr = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[336])))
	vs = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[394])))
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
	vu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[403])))
	vv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[339])))
	vw = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[295])))
	vx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[404])))
	aA = Fn9703(m, cS+801168, vu, vv, vw, vx)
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
	vz = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[295])))
	vA = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[403])))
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
	vC = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[354])))
	vD = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[318])))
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
	vF = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[352])))
	vG = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[405])))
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
	vI = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[406])))
	vJ = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[337])))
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
	vL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[336])))
	vM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[407])))
	vN = m.Env.PyDict_SetItem(m, S, vL, vM)
	a = m.M
	if vN < eo {
		ah = S
		ai = cT
		aj = eo
		goto h
	}
	cU = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[408])))
	vP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[339])))
	vQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[295])))
	vR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[409])))
	aQ = Fn9703(m, cU+801184, vO, vP, vQ, vR)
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
	vT = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[295])))
	vU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[408])))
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
	vW = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[352])))
	vX = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[353])))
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
	vZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[354])))
	v0 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[318])))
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
	v2 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[352])))
	v3 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[355])))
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
	v5 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[336])))
	v6 = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[407])))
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
	v8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[410])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[339])))
	wa = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[295])))
	wb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[411])))
	aB = Fn9703(m, cW+801200, v8, v9, wa, wb)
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
	wd = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[295])))
	we = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[410])))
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
	wg = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[412])))
	wh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[413])))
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
	wj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[414])))
	wk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[413])))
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
	wm = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[415])))
	wn = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[416])))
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
	wp = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[417])))
	wq = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[418])))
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
	ws = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[295])))
	wt = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[419])))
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
	m.Env.PyErr_SetString(m, wF, wD+37419)
	a = m.M
	goto k
cb:
	nI = 0
	goto cc
}
