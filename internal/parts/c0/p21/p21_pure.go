//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p20"
	"unsafe"
)

func Fn2425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1986(m, aw)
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
	Fn2290(m)
	a = m.M
	Fn1958(m, oE+42017, n, oE+1003)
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
	Fn1959(m, aZ, b+100, b+104, b+108)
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
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[0])))
	bJ = Fn1962(m, t3)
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
	tY = Fn2340(m)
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
	mt = 24710
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ms + mt
	tZ = m.G25
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, ms+49421, b+32)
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
	tC = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[2])))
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
	lz = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[3])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[4])))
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
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[5])))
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
	k9 = Fn2298(m, l0, bA, b+124)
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
	sv = m.G63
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
	sx = Fn1976(m, ap, X)
	a = m.M
	eo = sx
aP:
	if eo == 0 {
		goto q
	}
T:
	jP = m.G1
	Fn1958(m, jP+41983, 1148, jP+1003)
	a = m.M
	Fn1959(m, l1, b+120, b+112, b+116)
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
	i4 = Fn2283(m, V, cj, cj)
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
	rD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[6])))
	dQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[7])))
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
	h8 = Fn1968(m, rK, cc, cd, h7)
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
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rw
	rx = m.G63
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	bl = Fn1968(m, ry, b+68, -2147483647, aE)
	a = m.M
	Fn1910(m, aE)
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
	Fn2007(m, bl, aF, aF, aF)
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
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q0
	q1 = m.G63
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	bi = Fn1968(m, q2, b+68, -2147483647, aC)
	a = m.M
	Fn1910(m, aC)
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
	Fn2007(m, bi, aD, aD, aD)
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	pq = m.G25
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	a8 = Fn1968(m, pr, b+68, -2147483647, ae)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, ps)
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
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pd
	pe = m.G25
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	a6 = Fn1968(m, pf, b+68, -2147483647, ad)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, pg)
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
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oY
	oZ = m.G25
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	a3 = Fn1968(m, o0, b+68, -2147483647, ac)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, o1)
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
	m.Env.PyErr_SetString(m, oO, oM+64609)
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
	Fn2007(m, a3, dk, dk, dk)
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
	Fn2007(m, a6, dm, dm, dm)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pA
	pB = m.G25
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	ba = Fn1968(m, pC, b+68, -2147483647, af)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, pD)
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
	Fn2007(m, a8, dq, dq, dq)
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
	pG = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[6])))
	du = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[13])))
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
	bZ = Fn1968(m, bc, gi, gj, gk)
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
	dx = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[14])))
	gs = *(*int32)(unsafe.Add(a, uint32(dx)))
	pU = m.G5
	if 1073741823 < gs {
		b1 = pU
		gt = dx
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gs + 1
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[14])))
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
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p5
	b3 = 1121
	p6 = m.G25
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	be = Fn1968(m, p7, b+68, -2147483647, b2)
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
	Fn2007(m, be, ay, ay, ay)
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
	Fn2007(m, ba, ds, ds, ds)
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
	gd = Fn1978(m, du)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[16])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	qk = m.G25
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	dF = Fn1968(m, ql, b+68, -2147483647, dE)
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
	Fn2007(m, dF, dG, dG, dG)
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
	qc = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[6])))
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[1])))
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
	dD = Fn1978(m, dC)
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
	gL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[18])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[1])))
	N = Fn1962(m, qr)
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
	gN = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[16])))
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
	gR = Fn2272(m, qw, ag)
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
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[19])))
	qA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qB = m.G17
	if qA == qB {
		az = b5
		goto dQ
	}
	gX = Fn2310(m, b5, qz)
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
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[20])))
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
	bg = Fn1968(m, qG, b+68, -2147483647, dK)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn1910(m, qH)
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
	Fn2007(m, bg, aB, aB, aB)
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
	O = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[21])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[22])))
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
	hk = Fn2298(m, l0, bh, b+124)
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
	q5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[6])))
	dM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[1])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[16])))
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
	dN = Fn1978(m, dM)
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
	Q = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[21])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[22])))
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
	hM = Fn2298(m, l0, bk, b+124)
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
	dR = Fn1978(m, dQ)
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
	rQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[6])))
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[23])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[24])))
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
	d0 = Fn1978(m, dZ)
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
	cf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[25])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[26])))
	if iv < 1 {
		goto by
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if rZ != 32 {
		goto by
	}
	iw = m.G1
	ix = iv + -1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[26]))) = ix
	am = *(*int32)(unsafe.Add(a, uint32(iw+787972+ix<<2)+uint32(_consts[27])))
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
	r3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	aH = Fn2282(m, r3, r2+1072, r4, T, r5, r6, r7)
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
	an = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[33])))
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
	iZ = Fn2298(m, l0, bs, b+124)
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
	Fn1958(m, iH+28463, iG, iH+1003)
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
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[34])))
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
	jA = Fn2298(m, l0, ei, b+124)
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
	sn = Fn2008(m, jq, sm)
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
	Fn1960(m, l1, aK, eb, aJ)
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
	sZ = Fn2008(m, kQ, sY)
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
	tm = m.Env.PyErr_Format(m, tl, tj+98363, b)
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
	ln = 24710
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lm + ln
	tn = m.G25
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, lm+49421, b+16)
	a = m.M
	e = l0
	f = l1
	d = b
	g = ll
	h = j
	goto a
fb:
	ln = 98896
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
	ts = Fn2343(m, tr, 2)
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
	tE = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[6])))
	e6 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[35])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[36])))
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
	e7 = Fn1978(m, e6)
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tV
	ma = 0
	cG = Fn1968(m, bH, l7, l8, ma)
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
	mt = 98896
	goto cC
b4:
	cZ = 0
	Fn2007(m, nR, cZ, cZ, cZ)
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
	Fn2007(m, nO, cY, cY, cY)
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
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t6
	mv = Fn1968(m, bJ, b+68, -2147483646, fc)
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
	Fn2007(m, fd, aO, aO, aO)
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
	cP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[39])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[40])))
	if mP < 1 {
		goto cb
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if uh != 20 {
		goto cb
	}
	mQ = m.G1
	mR = mP + -1
	*(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[40]))) = mR
	aQ = *(*int32)(unsafe.Add(a, uint32(mQ+787972+mR<<2)+uint32(_consts[41])))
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
	ul = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	um = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[42])))
	un = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[30])))
	uo = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	up = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[32])))
	D = Fn2282(m, ul, uk+1073, um, aa, un, uo, up)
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
	us = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[43])))
	ut = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uu = m.G25
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	if ut == us {
		goto fF
	}
	m1 = 51657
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
	ff = Fn2280(m, cL, mG)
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
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ue
	uf = m.G70
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	fg = Fn1968(m, ug, b+68, -2147483647, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	cO = 1185
	if fg == cN {
		o = cN
		p = cO
		goto c
	}
	aP = 0
	Fn2007(m, fg, aP, aP, aP)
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
	ux = Fn1994(m, D, uw, b+64, cR)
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
	Fn1958(m, m2+28463, cQ, m2+1003)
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
	m1 = 51685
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
	au = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	nf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nf {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = nf + 1
fM:
	ng = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[45])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[46])))
	if nh < 1 {
		goto cg
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if uG != 16 {
		goto cg
	}
	ni = m.G1
	nj = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[46]))) = nj
	bN = *(*int32)(unsafe.Add(a, uint32(ni+787972+nj<<2)+uint32(_consts[47])))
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
	uK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[28])))
	uL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[48])))
	uM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[30])))
	uN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[31])))
	uO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[32])))
	F = Fn2282(m, uK, uJ+1074, uL, av, uM, uN, uO)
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
	uR = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[43])))
	uS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uT = m.G25
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	if uS == uR {
		goto fQ
	}
	ns = 51657
fR:
	m.Env.PyErr_SetString(m, uU, nr+ns)
	a = m.M
	o = fq
	p = 1182
	goto c
fK:
	ne = 0
	fo = Fn2280(m, fn, ne)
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
	uW = Fn1994(m, F, uV, b+64, cW)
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
	Fn1958(m, nu+28463, nt, nu+1003)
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
	ns = 51685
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
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[49])))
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[50])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = u3
		u4 = m.G10
		u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
		u6 = m.Env.PyErr_Format(m, u5, nI+24481, b+48)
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
	u7 = m.G63
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	nJ = Fn1968(m, u8, b+68, -2147483647, fr)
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
	Fn2007(m, fs, aV, aV, aV)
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
func Fn6890(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6889(m, l0, l1, 0)
	return a
}
func Fn8258(m *base.Module, l0 int32, l1 int32) int32 {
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
	pZ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[51])))
	eb = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[52])))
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
	p5 = m.G43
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
	p6 = Fn7958(m, gJ, gK, gL)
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
	Fn7966(m, px+69707, bF, px+1698)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[54])))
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
	qa = m.G31
	if R == qa {
		goto ay
	}
	qb = m.G30
	if R == qb {
		goto ay
	}
	qc = m.G5
	if R != qc {
		goto cs
	}
ay:
	qd = m.G31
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
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[55])))
	ao = Fn7955(m, qg)
	a = m.M
	if ao == g5 {
		cP = cU
		cQ = cV
		goto o
	}
	qh = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[56])))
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
	p1 = m.G11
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
	ec = Fn7969(m, eb)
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
	qA = m.G10
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.Env.PyErr_Format(m, qB, qz+67404, b+16)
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
	cW = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[57])))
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
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[58])))
	ap = m.Env.PyObject_VectorcallMethod(m, qn, b+248, int32(-2147483646), cX)
	a = m.M
	Fn7932(m, cW)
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
	qo = m.G17
	if hb == qo {
		goto cE
	}
	qp = m.G5
	if ap != qp {
		hc = m.G1
		qq = *(*int32)(unsafe.Add(a, uint32(hb)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hc + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = qq
		qr = m.G10
		qs = *(*int32)(unsafe.Add(a, uint32(qr)))
		qt = m.Env.PyErr_Format(m, qs, hc+24481, b)
		a = m.M
		aR = cX
		aS = x
		aT = ap
		aU = 1087
		goto h
	}
cE:
	qu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qv = m.G43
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
	qw = Fn7958(m, bH, hi, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn7932(m, qx)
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
	Fn8001(m, ho, ei, ei)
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
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[59])))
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
	hv = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[60])))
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
	hz = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[61])))
	qK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(qK)+64))
	if hA == em {
		goto cL
	}
	qL = m.G1
	qM = m.Env.Py_EnterRecursiveCall(m, qL+15237)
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
	qP = m.G12
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	m.Env.PyErr_SetString(m, qQ, qO+46857)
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
	q2 = m.G10
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, q1+67404, b+48)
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
	qU = m.G22
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = Fn7990(m, hM, qV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hR + 24710
	qX = m.G25
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, hR+49421, b+32)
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[59])))
	f = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, l0, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f
	hX = 1089
	hY = 0
	if f == hY {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q7 = m.G35
	if bJ != q7 {
		goto cT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q8 = m.G35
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
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[55])))
	as = Fn7955(m, rI)
	a = m.M
	if as == il {
		gv = bL
		gw = c3
		goto ab
	}
	rJ = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[56])))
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
	rA = m.G31
	if T == rA {
		goto aP
	}
	rB = m.G30
	if T == rB {
		goto aP
	}
	rC = m.G5
	if T != rC {
		goto c0
	}
aP:
	rD = m.G31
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
	rg = m.G36
	if bJ != rg {
		goto c2
	}
	if c == f {
		h = 1
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rh = m.G36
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
	q9 = m.G36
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
	rb = m.G31
	if S == rb {
		goto aQ
	}
	rc = m.G30
	if S == rc {
		goto aQ
	}
	rd = m.G5
	if S != rd {
		goto db
	}
aQ:
	re = m.G31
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
	rm = m.G17
	if bJ != rm {
		goto dd
	}
	if c != f {
		goto de
	}
	h = 1
	goto a
c3:
	rk = m.G35
	if h4 != rk {
		goto i
	}
	rl = Fn8259(m, c, f)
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
	rq = m.G37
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
	ro = m.G17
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
	rr = m.G37
	if id == rr {
		rs = Fn8260(m, c, f)
		a = m.M
		h = rs
		goto a
	}
	rt = m.G38
	if id != rt {
		goto i
	}
	ru = Fn8261(m, c, f)
	a = m.M
	h = ru
	goto a
dh:
	ie = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rw = m.G38
	if ie == rw {
		rx = Fn8262(m, c, f)
		a = m.M
		h = rx
		goto a
	}
	ry = m.G37
	if ie != ry {
		goto i
	}
	rz = Fn8263(m, c, f)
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
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[62])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[57])))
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
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[58])))
	at = m.Env.PyObject_VectorcallMethod(m, rP, b+248, int32(-2147483646), c5)
	a = m.M
	Fn7932(m, c4)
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
	rQ = m.G17
	if ir == rQ {
		goto dk
	}
	rR = m.G5
	if at != rR {
		is = m.G1
		rS = *(*int32)(unsafe.Add(a, uint32(ir)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = is + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = rS
		rT = m.G10
		rU = *(*int32)(unsafe.Add(a, uint32(rT)))
		rV = m.Env.PyErr_Format(m, rU, is+24481, b+240)
		a = m.M
		cL = c5
		cM = at
		cN = z
		cO = 1091
		goto v
	}
dk:
	rW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rX = m.G43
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
	rY = Fn7958(m, bM, iy, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	Fn7932(m, rZ)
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
	Fn8001(m, iE, ey, ey)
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
	r4 = m.G10
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	m.Env.PyErr_SetString(m, r5, r3+98451)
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
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[60])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[63])))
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
	s9 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[51])))
	eS = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[55])))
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
	j9 = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[64])))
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
	se = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[51])))
	eB = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[65])))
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
	sg = m.G11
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
	iT = Fn7969(m, eB)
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
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jK + 24710
	sX = m.G25
	sY = *(*int32)(unsafe.Add(a, uint32(sX)))
	sZ = m.Env.PyErr_Format(m, sY, jK+49421, b+192)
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
	sv = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[51])))
	eG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[65])))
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
	sq = m.G45
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	m.Env.PyErr_SetString(m, sr, sp+67658)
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
	sA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[68])))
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
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[69])))
	jq = Fn8264(m, eJ, sE)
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
	sx = m.G11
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
	eH = Fn7969(m, eG)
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
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[66])))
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
	sH = m.G20
	if ju != sH {
		jv = m.G1
		sI = *(*int32)(unsafe.Add(a, uint32(ju)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = jv + 6782
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = sI
		sJ = m.G10
		sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
		sL = m.Env.PyErr_Format(m, sK, jv+24481, b+224)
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
	sO = m.G17
	if jz == sO {
		goto bc
	}
	sP = m.G5
	if au == sP {
		goto bc
	}
	jA = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jA + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sQ
	sR = m.G10
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	sT = m.Env.PyErr_Format(m, sS, jA+24481, b+208)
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
	sU = m.G22
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = Fn7990(m, jE, sV)
	a = m.M
	if sW != 0 {
		goto dY
	}
	eN = bl
	goto a6
aZ:
	to = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[70])))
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
	tb = m.G11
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
	j8 = Fn7969(m, eS)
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
	tj = m.G43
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
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tl
	tm = Fn7958(m, ki, kh, kj)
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
	tn = Fn8211(m, dg, ko)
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
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[62])))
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
	tx = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[51])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[72])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[73])))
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
	vM = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(vM)))
	vN = m.G54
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
	tz = m.G11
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
	e1 = Fn7969(m, e0)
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
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[53])))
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
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[66])))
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
	tL = m.G43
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
	tM = Fn7958(m, aF, di, dj)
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
	tN = m.G21
	if kZ == tN {
		goto eN
	}
	tO = m.G20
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
	Fn7932(m, bq)
	a = m.M
	Fn7932(m, eZ)
	a = m.M
	Fn7932(m, bp)
	a = m.M
	t6 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[74])))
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
	vG = Fn8220(m)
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
	vI = m.G25
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	vK = m.Env.PyErr_Format(m, vJ, vH+49421, b+176)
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
	dH = tZ + 24710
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
	tT = m.G25
	tU = *(*int32)(unsafe.Add(a, uint32(tT)))
	tV = m.Env.PyErr_Format(m, tU, tS+98363, b+144)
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
	k9 = 24710
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k8 + k9
	tW = m.G25
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.Env.PyErr_Format(m, tX, k8+49421, b+160)
	a = m.M
	cs = e9
	goto s
e3:
	k9 = 98896
	goto e4
eX:
	t1 = m.G1
	aH = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if aH == 0 {
		dG = 1
		dH = t1 + 98896
		cr = 0
		goto A
	}
	t2 = m.G1
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b4 == 0 {
		dG = 2
		dH = t2 + 24710
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b4
	t3 = m.G1
	b5 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if b5 == 0 {
		dG = 3
		dH = t3 + 24710
		cr = aH
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b5
	t4 = m.T0[b3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	t5 = Fn8223(m, t4, 4)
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
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[75])))
	b7 = m.Env.PyObject_VectorcallMethod(m, uj, b+248, int32(-2147483646), fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	Fn7932(m, aI)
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
	lp = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[76])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[63])))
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
	uk = m.G31
	if i == uk {
		goto bF
	}
	ul = m.G30
	if i == ul {
		goto bF
	}
	um = m.G5
	if i != um {
		goto ff
	}
bF:
	un = m.G31
	lG = base.B2i32(i == un)
fg:
	if lG == 0 {
		goto fh
	}
	b9 = 0
	bv = Fn8133(m, i, b9, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	dr = 1114
	if bv == b9 {
		D = b9
		E = dr
		goto d
	}
	lH = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[51])))
	fm = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[77])))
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
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[78])))
	W = Fn7955(m, uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = W
	X = 1115
	if W == 0 {
		D = ds
		E = X
		goto d
	}
	uv = *(*int32)(unsafe.Add(a, uint32(W)+4))
	uw = m.G43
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
	ux = Fn7958(m, cb, lX, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ux
	Fn7932(m, fq)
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
	uy = m.G21
	if l2 == uy {
		goto fo
	}
	uz = m.G20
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
	Fn7932(m, bu)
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
	uP = Fn8211(m, e, bx)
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
	vg = m.G31
	if p == vg {
		goto bQ
	}
	vh = m.G30
	if p == vh {
		goto bQ
	}
	vi = m.G5
	if p != vi {
		goto fs
	}
bQ:
	vj = m.G31
	nf = base.B2i32(p == vj)
ft:
	if nf == 0 {
		goto at
	}
	ck = 0
	ng = Fn8133(m, p, ck, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ng
	fL = 1124
	if ng == ck {
		D = ck
		E = fL
		goto d
	}
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[77])))
	bA = Fn7955(m, vl)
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
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[79])))
	Z = Fn7955(m, uR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Z
	by = 1118
	if Z == 0 {
		D = ds
		E = by
		goto d
	}
	uS = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	uT = m.G43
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
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = uV
	uW = Fn7958(m, cf, mA, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = uW
	Fn7932(m, fA)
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
	Fn7932(m, b8)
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[81])))
	aa = Fn7955(m, u0)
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
	uq = m.G11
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
	fn = Fn7969(m, fm)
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
	uJ = Fn8220(m)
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
	mn = 24710
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mm + mn
	uK = m.G25
	uL = *(*int32)(unsafe.Add(a, uint32(uK)))
	uM = m.Env.PyErr_Format(m, uL, mm+49421, b+112)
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
	uC = m.G25
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.Env.PyErr_Format(m, uD, uB+98363, b+80)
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
	ma = 24710
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l9 + ma
	uF = m.G25
	uG = *(*int32)(unsafe.Add(a, uint32(uF)))
	uH = m.Env.PyErr_Format(m, uG, l9+49421, b+96)
	a = m.M
	r = fs
	s = X
	goto b
fJ:
	ma = 98896
	goto fK
fD:
	mo = 0
	uN = m.T0[fy].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	uO = Fn8223(m, uN, 2)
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
	mn = 98896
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
	u6 = m.G43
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
	u7 = Fn7958(m, ch, mW, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = u7
	Fn7932(m, fD)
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
	Fn7932(m, bt)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fF
	mZ = 1120
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[82])))
	av = Fn7955(m, u9)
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
	u1 = Fn8220(m)
	a = m.M
	if u1 != 0 {
		D = mO
		E = by
		goto d
	}
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mP
	mQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = mQ + 24710
	u2 = m.G25
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = m.Env.PyErr_Format(m, u3, mQ+49421, b+128)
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
	vb = m.G43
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
	vc = Fn7958(m, cj, m6, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vc
	Fn7932(m, fI)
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
	vd = Fn8211(m, e, ci)
	a = m.M
	if vd == -1 {
		fU = fJ
		fV = 1121
		goto as
	}
	ve = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[62])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[63])))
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
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[55])))
	aw = Fn7955(m, vs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aw
	if aw == dA {
		dE = dA
		goto B
	}
	vt = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[64])))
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
	vy = m.G43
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
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = vA
	vB = Fn7958(m, aL, dD, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn7932(m, vC)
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
	vD = Fn8211(m, aK, nA)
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
	Fn7966(m, f7+69707, 1106, f7+1698)
	a = m.M
	Fn8126(m, dh, b+268, b+260, b+264)
	a = m.M
	ov = 0
	vW = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[84])))
	G = Fn7955(m, vW)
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
	vR = m.G14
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
	vS = m.G14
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
	vT = m.G14
	w = base.B2i32(F == vT)
	goto c
f9:
	vX = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[85])))
	ow = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ow {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ow + 1
gi:
	vY = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[70])))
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
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	f9 = 0
	ay = m.Env.PyObject_VectorcallMethod(m, v3, b+248, int32(-2147483646), f9)
	a = m.M
	Fn7932(m, cu)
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
	v4 = m.G17
	if oB == v4 {
		goto gm
	}
	v5 = m.G5
	if ay != v5 {
		oC = m.G1
		v6 = *(*int32)(unsafe.Add(a, uint32(oB)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = oC + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = v6
		v7 = m.G10
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
		v9 = m.Env.PyErr_Format(m, v8, oC+24481, b+64)
		a = m.M
		dM = ay
		dN = f9
		dO = f8
		dP = G
		goto ak
	}
gm:
	wa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	wb = m.G43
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
	cw = Fn7958(m, cv, oI, oH)
	a = m.M
	Fn7932(m, gc)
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
	Fn8001(m, cw, oO, oO)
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
func Fn8306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, h6, b, h7, bQ, bR, cU, bS, h8, h9, N, aZ, ia, ib, ic, a0 int32
	var cV, i, a1, cW, cX, cY, id, bT, ie, at, cZ, a2, ig, ih, ii, c0 int32
	var c1, c2, ij, ik, il, c3, bU, c4, B, im, in, a3, a4, c5, c6, c7 int32
	var c8, c9, ad, au, da, db, j, dc, dd, de, df, dg, bV, a5, bW, C int32
	var io, bX, O, ip, dh, bY, di, bZ, dj, iq, P, k, o, dk, dl, ir int32
	var b0, is, av, dm, dn, it, iu, iv, do, b1, dp, D, iw, ix, a6, a7 int32
	var dq, dr, ds, dt, ae, aw, du, dv, g, dw, dx, a8, dy, dz, dA, iy int32
	var iz, dB, dC, a9, dD, iA, dE, ba, dF, dG, ax, iB, iC, iD, iE, b2 int32
	var dH, dI, iF, iG, iH, ay, dJ, az, dK, aA, aB, dL, p, dM, dN, b3 int32
	var iI, b4, E, aC, dO, dP, dQ, iJ, dR, dS, iK, iL, iM, iN, iO, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, F, G, aD, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, l, bb, ec, ed, ee, ef, bc, eg, eh, bd, ei int32
	var ej, H, b5, ek, af, el, ag, em, v, c, en, iP, b6, iQ, aE, eo int32
	var ep, iR, iS, iT, eq, b7, Q, iU, er, iV, es, iW, iX, d, et, eu int32
	var iY, iZ, i0, i1, ev, i2, ew, b8, ex, b9, ca, ey, ez, cb, eA, i3 int32
	var aF, eB, cc, cd, eC, i4, eD, ce, ah, i5, i6, i7, be, cf, eE, cg int32
	var eF, i8, eG, ch, eH, i9, eI, aG, ci, ja, bf, eJ, eK, eL, jb, jc int32
	var bg, eM, eN, eO, eP, eQ, eR, bh, eS, R, jd, cj, S, je, eT, ck int32
	var eU, cl, eV, jf, ai, w, x, eW, eX, jg, cm, jh, aH, eY, eZ, ji int32
	var jj, jk, cn, co, cp, I, jl, jm, bi, bj, e0, e1, e2, e3, aj, aI int32
	var e4, e5, h, e6, e7, bk, e8, e9, fa, jn, jo, fb, fc, bl, fd, jp int32
	var fe, bm, ff, fg, aJ, jq, jr, js, jt, cq, fh, fi, ju, jv, jw, cr int32
	var aK, fj, aL, fk, cs, ct, fl, fm, fn, q, fo, fp, cu, jx, cv, J int32
	var aM, fq, fr, fs, ft, jy, fu, fv, jz, jA, jB, jC, jD, fw, fx, T int32
	var U, fy, fz, fA, fB, fC, fD, fE, fF, fG, bn, fH, fI, fJ, bo, fK int32
	var fL, fM, bp, fN, fO, fP, bq, fQ, fR, fS, fT, fU, fV, fW, r, s int32
	var br, fX, fY, fZ, f0, f1, f2, bs, f3, f4, K, cw, f5, ak, f6, al int32
	var f7, y, e, f8, jE, cx, jF, aN, f9, ga, jG, jH, jI, gb, z, jJ int32
	var gc, jK, gd, jL, jM, f, ge, gf, gg, jN, jO, jP, jQ, gh, jR, gi int32
	var cy, gj, cz, cA, gk, gl, cB, gm, jS, aO, gn, cC, cD, gp, jT, gq int32
	var cE, am, jU, jV, jW, bt, cF, gr, cG, gs, jX, gt, cH, gu, jY, gv int32
	var aP, cI, jZ, bu, gw, gx, j0, j1, bv, gy, gz, gA, gB, gC, gD, V int32
	var bw, j2, cJ, j3, aQ, gE, gF, j4, j5, j6, gG, A, j7, gH, j8, gI int32
	var j9, ka, t, gJ, gK, kb, an, gL, kc, kd, cK, L, gM, gN, gO, gP int32
	var ke, kf, gQ, kg, kh, ki, kj, kk, kl, cL, cM, gR, gS, gT, gU, aR int32
	var ao, gV, gW, aS, gX, gY, gZ, g0, g1, g2, aT, g3, g4, g5, ap, cN int32
	var cO, g6, g7, g8, W, X, Y, Z, g9, bx, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, aU, aV, aW, aX, hk, by, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, n, u, km, kn, hu, bz, hv, ko, hw, kp, kq, kr, cP int32
	var bA, hx, hy, bB, hz, hA, ks, cQ, hB, hC, hD, hE, bC, bD, bE, aq int32
	var cR, ar, as, bF, hF, hG, bG, hH, hI, bH, hJ, hK, bI, hL, hM, bJ int32
	var hN, hO, bK, hP, hQ, hR, hS, hT, hU, hV, hW, hX, cS, bL, bM, bN int32
	var bO, hY, hZ, aa, ab, ac, h0, h1, h2, h3, bP, h4, h5, aY int32
	var kt int64
	_, _, _, _, _, _, _, _, _, _, _ = ic, ii, iE, iH, iM, jc, jt, jw, jB, j1, kj
	cT = 0
	h6 = m.G0
	b = h6 - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
	h7 = m.G1
	kt = *(*int64)(unsafe.Add(a, uint32(h7)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kt
	if l3 == cT {
		goto av
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto c
	}
	if bQ == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2 + 19252
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2 + 98896
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, a2+98279, b+112)
	a = m.M
c:
	c4 = m.G1
	Fn7966(m, c4+19225, 2005, c4+1698)
	a = m.M
	aY = 0
l:
	m.G0 = b + 208
	return aY
m:
	if ab == 0 {
		goto q
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h0 {
		goto q
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h1
	if h1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if ac == 0 {
		goto r
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h2 {
		goto r
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h3
	if h3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bP == 0 {
		aY = aa
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h4 {
		aY = aa
		goto l
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h5
	if h5 != 0 {
		aY = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aY = aa
	goto l
ax:
	hY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hY {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hZ
	if hZ != 0 {
		aa = bM
		ab = bN
		ac = bO
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	aa = bM
	ab = bN
	ac = bO
	goto m
s:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bF == 0 {
		goto t
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hF {
		goto t
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hG
	if hG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
t:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bG == 0 {
		goto u
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hH {
		goto u
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hI
	if hI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
u:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bH == 0 {
		goto v
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hJ {
		goto v
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hK
	if hK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
v:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bI == 0 {
		goto w
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hL {
		goto w
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hM
	if hM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == 0 {
		goto x
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hN {
		goto x
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hO
	if hO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
x:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bK == 0 {
		goto y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hP {
		goto y
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hQ
	if hQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hR {
		goto z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hS
	if hS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if ar == 0 {
		goto A
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto A
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	if aq == 0 {
		goto B
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto B
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
B:
	hX = m.G1
	Fn7966(m, hX+19225, cR, hX+1698)
	a = m.M
	cS = 0
	if bC == cS {
		aa = cS
		ab = bD
		ac = bE
		goto m
	}
	bL = bC
	bM = cS
	bN = bD
	bO = bE
	goto ax
bk:
	bW = b + 204
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bX = io
bl:
	O = *(*int32)(unsafe.Add(a, uint32(bX)))
	if O == 0 {
		goto bm
	}
	ip = m.G5
	if O != ip {
		goto bn
	}
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if dh != 0 {
		bX = dh
		goto bl
	}
	bY = 0
	P = bY
	k = bY
	o = bY
bo:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dk
	dl = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[51])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[87])))
	is = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, ir, b0, is)
	a = m.M
	if av == dk {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dm + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = av
	D = av
br:
	iw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ix = m.G43
	if iw == ix {
		goto bs
	}
	ae = 0
	aw = D
	du = bW
	dv = -2147483647
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	g = Fn7958(m, aw, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	if ae == 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dw {
		goto C
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dx
	if dx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a8
	dy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dy {
		goto ay
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dz
	if dz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if g == 0 {
		l = a8
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iy = m.G21
	if dA == iy {
		goto bu
	}
	iz = m.G20
	if dA != iz {
		goto bv
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dB != 2 {
		ax = dB
		goto az
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dD {
		dE = dC
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dD + 1
	iA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dE = iA
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dF {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dF + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	aA = a9
	aB = ba
aA:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if dL <= 1073741823 {
		goto by
	}
	F = aA
	G = aB
	aD = b + 196
n:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(aD))) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto aB
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d4
	if d4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	if k == d5 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	if o == 0 {
		n = F
		u = G
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		n = F
		u = G
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eb
	if eb != 0 {
		n = F
		u = G
		goto d
	}
	hs = F
	ht = G
bz:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = hs
	u = ht
d:
	km = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kn = m.G20
	if km != kn {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hu <= bz {
		goto aC
	}
	if bz <= hu>>1 {
		goto aC
	}
	hv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hv + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bz + 1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(ko+bz<<2))) = n
o:
	bB = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB != 0 {
		goto bC
	}
	hC = 0
	hD = 2032
bD:
	hE = 0
	bC = j
	bD = n
	bE = u
	aq = hC
	cR = hD
	ar = hE
	as = hE
	goto s
F:
	a5 = 0
	bC = a5
	bD = a5
	bE = i
	aq = bV
	cR = 2022
	ar = a5
	as = a5
	goto s
aD:
	im = *(*int32)(unsafe.Add(a, uint32(B)+4))
	in = m.G43
	if im == in {
		goto bE
	}
	c9 = b + 204
	ad = 0
	au = B
	da = -2147483648
bF:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
	j = Fn7958(m, au, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	if ad == db {
		goto G
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dc {
		goto G
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dd
	if dd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
G:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	df = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < df {
		goto aE
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dg
	if dg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if j != 0 {
		goto bk
	}
	bV = de
	goto F
bG:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto aF
	}
	ij = m.G11
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_GivenExceptionMatches(m, c2, ik)
	a = m.M
	if il != 0 {
		goto bH
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c3
	bV = c3
	goto F
bI:
	if N == 0 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c1
	if c1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
H:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cW + 1
bJ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[51])))
	bT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[88])))
	ie = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, id, bT, ie)
	a = m.M
	if at == cX {
		goto bG
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	B = at
	goto aD
av:
	if l2 != 1 {
		goto bj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cV {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	i = a0
	goto H
aw:
	bS = 0
	h8 = m.G1
	h9 = Fn8112(m, l3, l1+l2<<2, b+200, bS, b+172, l2, bQ, h8+19252, bS)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h9 < bS {
		goto bI
	}
	if l2 != 0 {
		i = N
		goto H
	}
	if N != 0 {
		i = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ + 19252
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ + 98896
	ia = m.G10
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, aZ+98279, b+144)
	a = m.M
	goto c
bi:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bR
	goto aw
aF:
	bU = Fn7969(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bU != 0 {
		B = bU
		goto aD
	}
	bV = 0
	goto F
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bE:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c5 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 + 1
bN:
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < c6 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = c6 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	c7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c7 {
		goto aG
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c8
	if c8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	c9 = b + 200
	ad = a3
	au = a4
	da = 1
	goto bF
bn:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bP:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dj + 1
bQ:
	iq = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	k = bZ
	o = iq
	goto bo
a:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bb == 0 {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto I
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ed
	if ed != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto J
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bc == 0 {
		goto K
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eg {
		goto K
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eh
	if eh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto L
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ei {
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ej
	if ej != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	H = *(*int32)(unsafe.Add(a, uint32(C)+88))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = H
	if H != 0 {
		goto bR
	}
	ek = 0
	v = ek
	c = ek
M:
	en = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[51])))
	b6 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[55])))
	iQ = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iP, b6, iQ)
	a = m.M
	if aE == 0 {
		goto bS
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	Q = aE
bU:
	iU = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[56])))
	iV = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	es = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	if es == 0 {
		goto bV
	}
	iW = m.T0[es].(func(*base.Module, int32, int32) int32)(m, Q, er)
	a = m.M
	d = iW
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	if d == 0 {
		goto aH
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if c == d {
		bf = 1
		goto N
	}
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+84))
	if -1 < iZ {
		goto O
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i0&64 == 0 {
		goto O
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < ev {
		goto aJ
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i2&64 == 0 {
		goto aJ
	}
	ew = 1
	if c == d {
		aF = ew
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if b8 == 0 {
		goto bX
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if 1 <= ex {
		goto bY
	}
	eB = 0
bZ:
	bf = eB
N:
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aK
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	if H == eL {
		goto aL
	}
	jb = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if jb == v {
		goto aL
	}
	jc = m.Env.PyException_SetTraceback(m, H, v)
	a = m.M
aL:
	bg = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = H
	if bg == 0 {
		goto P
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
P:
	if c == 0 {
		goto Q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	if v == 0 {
		goto R
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eQ {
		goto R
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eR
	if eR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	if bf != 0 {
		goto b0
	}
	hh = bh
	hi = 2024
b1:
	hj = 0
	aU = hh
	aV = hi
	aW = hj
	aX = hj
p:
	hk = *(*int32)(unsafe.Add(a, uint32(C)+92))
	by = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = P
	if by == 0 {
		goto S
	}
	hl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hl {
		goto S
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hm
	if hm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
S:
	if k == 0 {
		goto T
	}
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hn {
		goto T
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ho
	if ho != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	hp = 0
	if o == hp {
		goto U
	}
	hq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hq {
		goto U
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hr
	if hr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	bC = j
	bD = hp
	bE = i
	aq = aU
	cR = aV
	ar = aW
	as = aX
	goto s
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto aM
	}
	it = m.G11
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dn, iu)
	a = m.M
	if iv != 0 {
		goto b2
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = do
	l = do
	goto a
aM:
	b1 = Fn7969(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	dp = 0
	if b1 == dp {
		l = dp
		goto a
	}
	D = b1
	goto br
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
bs:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dq {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dq + 1
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dr {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dr + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a7
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		goto aN
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	ae = a6
	aw = a7
	du = b + 200
	dv = 2
	goto bt
aO:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	F = dY
	G = dZ
	aD = d1
	goto n
by:
	dW = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	dX = b + 196
	if dW != 0 {
		F = aA
		G = aB
		aD = dX
		goto n
	}
	dY = aA
	dZ = aB
	d0 = g
	d1 = dX
	goto aO
bv:
	p = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p == 0 {
		l = a8
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto aP
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dN
	if dN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b3
	iI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(iI)+112))
	E = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if E == b3 {
		dO = b3
		goto b5
	}
	aC = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aC
	if aC != 0 {
		goto b6
	}
	dO = 1
b5:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto aQ
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iJ = Fn8220(m)
	a = m.M
	if iJ != 0 {
		l = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dO
	dR = m.G1
	if E != 0 {
		goto b7
	}
	dS = 24710
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR + dS
	iK = m.G25
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_Format(m, iL, dR+49421, b+96)
	a = m.M
	l = E
	goto a
b9:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dJ {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dJ + 1
ca:
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = az
	dK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dK {
		aA = ay
		aB = az
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dK + 1
	aA = ay
	aB = az
	goto aA
az:
	if ax < 3 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	iB = m.G1
	iC = m.G25
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+98363, b+64)
	a = m.M
	l = a8
	goto a
bu:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dG == 2 {
		goto b9
	}
	ax = dG
	goto az
cb:
	b2 = 0
	if ax < b2 {
		l = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	dH = m.G1
	if ax == 1 {
		goto cc
	}
	dI = 24710
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH + dI
	iF = m.G25
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_Format(m, iG, dH+49421, b+80)
	a = m.M
	l = b2
	goto a
cc:
	dI = 98896
	goto cd
b6:
	iN = m.T0[b4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	iO = Fn8223(m, iN, 2)
	a = m.M
	if iO < 0 {
		l = E
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if dT <= 1073741823 {
		goto ce
	}
	F = E
	G = aC
	aD = b + 184
	goto n
b7:
	dS = 98896
	goto b8
ce:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	dV = b + 184
	if dU == 0 {
		dY = E
		dZ = aC
		d0 = p
		d1 = dV
		goto aO
	}
	F = E
	G = aC
	aD = dV
	goto n
bR:
	af = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = af
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = el + 1
cf:
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ag
	if ag == 0 {
		v = 0
		c = af
		goto M
	}
	em = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < em {
		v = ag
		c = af
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = em + 1
	v = ag
	c = af
	goto M
aR:
	hh = hg
	hi = 2025
	goto b1
aH:
	hg = 0
	goto aR
bS:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aS
	}
	iR = m.G11
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, ep, iS)
	a = m.M
	if iT != 0 {
		goto cg
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eq
	hg = eq
	goto aR
aS:
	b7 = Fn7969(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b7
	if b7 == 0 {
		goto aH
	}
	Q = b7
	goto bU
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
bV:
	iX = m.Env.PyObject_GetAttr(m, Q, er)
	a = m.M
	d = iX
	goto bW
O:
	ja = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	bf = ja
	goto N
aJ:
	if ev&67108864 == 0 {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= cc {
		goto ch
	}
	ci = 0
aT:
	bf = ci
	goto N
f:
	eB = aF
	goto bZ
bX:
	cb = c
ci:
	if cb == 0 {
		goto cj
	}
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if eA != d {
		cb = eA
		goto ci
	}
	aF = ew
	goto f
bY:
	b9 = b8 + 16
	ca = ex + -1
ck:
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ez = base.B2i32(ey == d)
	if ey == d {
		aF = ez
		goto f
	}
	if ca != 0 {
		b9 = b9 + 4
		ca = ca + -1
		goto ck
	}
	aF = ez
	goto f
cj:
	i3 = m.G14
	aF = base.B2i32(d == i3)
	goto f
ch:
	cd = d + 16
	eC = cc
cl:
	i4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if c == i4 {
		goto cm
	}
	eD = eC + -1
	if eD != 0 {
		cd = cd + 4
		eC = eD
		goto cl
	}
	ce = 0
cn:
	ah = *(*int32)(unsafe.Add(a, uint32(d+16+ce<<2)))
	i5 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+84))
	if -1 < i6 {
		goto g
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if i7&64 == 0 {
		goto g
	}
	be = 1
	if c == ah {
		aG = be
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if cf == 0 {
		goto co
	}
	eE = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if eE < 1 {
		goto g
	}
	cg = cf + 16
	eF = eE
cp:
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if i8 == ah {
		aG = be
		goto h
	}
	eG = eF + -1
	if eG == 0 {
		goto g
	}
	cg = cg + 4
	eF = eG
	goto cp
cm:
	ci = 1
	goto aT
h:
	ci = aG
	goto aT
cq:
	aG = 0
	goto h
g:
	eI = ce + 1
	if eI != cc {
		ce = eI
		goto cn
	}
	goto cq
co:
	ch = c
cr:
	if ch == 0 {
		goto cs
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if eH != ah {
		ch = eH
		goto cr
	}
	aG = be
	goto h
cs:
	i9 = m.G14
	if ah == i9 {
		aG = be
		goto h
	}
	goto g
b0:
	eS = m.G1
	Fn7966(m, eS+19225, 2024, eS+1698)
	a = m.M
	Fn8126(m, C, b+192, b+188, b+196)
	a = m.M
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(R)+92))
	cj = jd
ct:
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	if S == 0 {
		goto cu
	}
	je = m.G5
	if S != je {
		goto cv
	}
cu:
	eT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if eT != 0 {
		cj = eT
		goto ct
	}
	ck = 0
	ai = ck
	w = ck
	x = ck
cw:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eW
	eX = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[51])))
	cm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[89])))
	jh = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jg, cm, jh)
	a = m.M
	if aH == eW {
		goto cx
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eY {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eY + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aH
	I = aH
cz:
	jl = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jm = m.G43
	if jl == jm {
		goto cA
	}
	aj = 0
	aI = I
	e4 = -2147483647
	e5 = bW
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aj
	h = Fn7958(m, aI, e5, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if aj == 0 {
		goto V
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bk
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	if h == 0 {
		cr = bk
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jn = m.G21
	if fa == jn {
		goto cC
	}
	jo = m.G20
	if fa != jo {
		goto cD
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		aJ = fb
		goto aV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fd {
		fe = fc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fd + 1
	jp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jp
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ff {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ff + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bm
	cs = bl
	ct = bm
aW:
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto aX
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	T = cs
	U = ct
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto aY
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aY:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fA
	if w == fA {
		goto Y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fB {
		goto Y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fC
	if fC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	if ai == 0 {
		goto Z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fD {
		goto Z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	if x == 0 {
		goto aa
	}
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		goto aa
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bn == 0 {
		goto ab
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fH {
		goto ab
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fI
	if fI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	bo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bo == fJ {
		goto ac
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto ac
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ac:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bp == fM {
		goto ad
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fN {
		goto ad
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fO
	if fO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	fP = *(*int32)(unsafe.Add(a, uint32(C)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = P
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fQ
	if bq == fQ {
		goto ae
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fR {
		goto ae
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fS
	if fS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ae:
	if k == 0 {
		goto af
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto af
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	if o == 0 {
		n = T
		u = U
		goto d
	}
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		n = T
		u = U
		goto d
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW == 0 {
		hs = T
		ht = U
		goto bz
	}
	n = T
	u = U
	goto d
cv:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eU + 1
cG:
	cl = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eV {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV + 1
cH:
	jf = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	ai = S
	w = cl
	x = jf
	goto cw
b:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto ag
	}
	fX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fX {
		goto ag
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fY
	if fY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	if r == 0 {
		goto ah
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fZ {
		goto ah
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f0
	if f0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if s == 0 {
		goto ai
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f1 {
		goto ai
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f2
	if f2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bs == 0 {
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f3 {
		goto aj
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f4
	if f4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	K = *(*int32)(unsafe.Add(a, uint32(R)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = K
	if K != 0 {
		goto cI
	}
	f5 = 0
	y = f5
	e = f5
ak:
	f8 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[51])))
	cx = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[55])))
	jF = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cx, jF)
	a = m.M
	if aN == 0 {
		goto cJ
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f9 {
		z = aN
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = f9 + 1
	z = aN
aZ:
	jJ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[56])))
	jK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if gd == 0 {
		goto cK
	}
	jL = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, z, gc)
	a = m.M
	f = jL
cL:
	if f != 0 {
		goto cM
	}
	ge = 0
	W = ge
	X = 2028
	Y = ge
	Z = z
al:
	g9 = *(*int32)(unsafe.Add(a, uint32(R)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ai
	if bx == 0 {
		goto am
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ha {
		goto am
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hb
	if hb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
am:
	if w == 0 {
		goto an
	}
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	if x == 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	he = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < he {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hf
	if hf != 0 {
		aU = W
		aV = X
		aW = Y
		aX = Z
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	aU = W
	aV = X
	aW = Y
	aX = Z
	goto p
cx:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto a0
	}
	ji = m.G11
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = m.Env.PyErr_GivenExceptionMatches(m, eZ, jj)
	a = m.M
	if jk != 0 {
		goto cN
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	r = cn
	s = cn
	goto b
a0:
	co = Fn7969(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = co
	cp = 0
	if co == cp {
		r = cp
		s = cp
		goto b
	}
	I = co
	goto cz
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cA:
	bi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e0 + 1
cO:
	e1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = e1 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bj
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e2 {
		goto a1
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e3
	if e3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a1:
	aj = bi
	aI = bj
	e4 = 2
	e5 = b + 200
	goto cB
cD:
	fn = 0
	q = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if q == fn {
		r = bk
		s = fn
		goto b
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		goto a2
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a2:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(jx)+112))
	J = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if J == cu {
		fq = cu
		goto cQ
	}
	aM = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	if aM != 0 {
		goto cR
	}
	fq = 1
cQ:
	fr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fr {
		goto a3
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fs
	if fs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a3:
	ft = 0
	jy = Fn8220(m)
	a = m.M
	if jy != 0 {
		r = J
		s = ft
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	fu = m.G1
	if J != 0 {
		goto cS
	}
	fv = 24710
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fu + fv
	jz = m.G25
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, fu+49421, b+48)
	a = m.M
	r = J
	s = ft
	goto b
cU:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aK
	fj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fj {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fj + 1
cV:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	fk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fk {
		cs = aK
		ct = aL
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fk + 1
	cs = aK
	ct = aL
	goto aW
W:
	r = cr
	s = 0
	goto b
aV:
	if aJ < 3 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	jq = m.G1
	jr = m.G25
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_Format(m, js, jq+98363, b+16)
	a = m.M
	r = bk
	s = 0
	goto b
cC:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cU
	}
	aJ = fg
	goto aV
cW:
	cq = 0
	if aJ < cq {
		cr = cq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	fh = m.G1
	if aJ == 1 {
		goto cX
	}
	fi = 24710
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fh + fi
	ju = m.G25
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = m.Env.PyErr_Format(m, jv, fh+49421, b+32)
	a = m.M
	cr = cq
	goto W
cX:
	fi = 98896
	goto cY
cR:
	jC = m.T0[cv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	jD = Fn8223(m, jC, 2)
	a = m.M
	if 0 <= jD {
		goto cZ
	}
	r = J
	s = q
	goto b
cS:
	fv = 98896
	goto cT
cZ:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		T = J
		U = aM
		goto X
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		T = J
		U = aM
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	T = J
	U = aM
	goto X
cI:
	ak = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	f6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f6 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6 + 1
c0:
	al = *(*int32)(unsafe.Add(a, uint32(K)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	if al == 0 {
		y = 0
		e = ak
		goto ak
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < f7 {
		y = al
		e = ak
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = f7 + 1
	y = al
	e = ak
	goto ak
a4:
	W = g6
	X = g7
	Y = g8
	Z = 0
	goto al
ao:
	g6 = cN
	g7 = cO
	g8 = 0
	goto a4
a5:
	cN = 0
	cO = 2028
	goto ao
cJ:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto c1
	}
	jG = m.G11
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ga, jH)
	a = m.M
	if jI == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	gb = Fn7969(m, cx)
	a = m.M
	if gb == 0 {
		goto a5
	}
	z = gb
	goto aZ
cK:
	jM = m.Env.PyObject_GetAttr(m, z, gc)
	a = m.M
	f = jM
	goto cL
cM:
	gf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a6:
	if e == f {
		bu = 1
		goto ap
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+84))
	if -1 < jO {
		goto aq
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if jP&64 == 0 {
		goto aq
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(jQ)+84))
	if -1 < gh {
		goto a7
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if jR&64 == 0 {
		goto a7
	}
	gi = 1
	if e == f {
		aO = gi
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cy == 0 {
		goto c2
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= gj {
		goto c3
	}
	gn = 0
c4:
	bu = gn
ap:
	gw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gw {
		goto a8
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gx
	if gx != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	if K == 0 {
		goto a9
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if j0 == y {
		goto a9
	}
	j1 = m.Env.PyException_SetTraceback(m, K, y)
	a = m.M
a9:
	bv = *(*int32)(unsafe.Add(a, uint32(R)+88))
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = K
	if bv == 0 {
		goto ar
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gy {
		goto ar
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gz
	if gz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	if e == 0 {
		goto as
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gA {
		goto as
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gB
	if gB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	if y == 0 {
		goto at
	}
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gC {
		goto at
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gD
	if gD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	if bu != 0 {
		goto c5
	}
	cN = V
	cO = 2027
	goto ao
aq:
	jZ = m.Env.PyErr_GivenExceptionMatches(m, e, f)
	a = m.M
	bu = jZ
	goto ap
a7:
	if gh&67108864 == 0 {
		goto aq
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= cC {
		goto c6
	}
	cI = 0
ba:
	bu = cI
	goto ap
i:
	gn = aO
	goto c4
c2:
	cB = e
c7:
	if cB == 0 {
		goto c8
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if gm != f {
		cB = gm
		goto c7
	}
	aO = gi
	goto i
c3:
	cz = cy + 16
	cA = gj + -1
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	gl = base.B2i32(gk == f)
	if gk == f {
		aO = gl
		goto i
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto c9
	}
	aO = gl
	goto i
c8:
	jS = m.G14
	aO = base.B2i32(f == jS)
	goto i
c6:
	cD = f + 16
	gp = cC
da:
	jT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if e == jT {
		goto db
	}
	gq = gp + -1
	if gq != 0 {
		cD = cD + 4
		gp = gq
		goto da
	}
	cE = 0
dc:
	am = *(*int32)(unsafe.Add(a, uint32(f+16+cE<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+84))
	if -1 < jV {
		goto j
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if jW&64 == 0 {
		goto j
	}
	bt = 1
	if e == am {
		aP = bt
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if cF == 0 {
		goto dd
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if gr < 1 {
		goto j
	}
	cG = cF + 16
	gs = gr
de:
	jX = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jX == am {
		aP = bt
		goto k
	}
	gt = gs + -1
	if gt == 0 {
		goto j
	}
	cG = cG + 4
	gs = gt
	goto de
db:
	cI = 1
	goto ba
k:
	cI = aP
	goto ba
df:
	aP = 0
	goto k
j:
	gv = cE + 1
	if gv != cC {
		cE = gv
		goto dc
	}
	goto df
dd:
	cH = e
dg:
	if cH == 0 {
		goto dh
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if gu != am {
		cH = gu
		goto dg
	}
	aP = bt
	goto k
dh:
	jY = m.G14
	if am == jY {
		aP = bt
		goto k
	}
	goto j
c5:
	bw = m.G1
	Fn7966(m, bw+19225, 2027, bw+1698)
	a = m.M
	Fn8126(m, R, b+176, b+184, b+180)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
	cJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[55])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cJ, j3)
	a = m.M
	if aQ == 0 {
		goto di
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gE {
		A = aQ
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE + 1
	A = aQ
bb:
	j7 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[56])))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gI == 0 {
		goto dj
	}
	j9 = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, A, gH)
	a = m.M
	t = j9
dk:
	if t != 0 {
		goto dl
	}
	g6 = V
	g7 = 2029
	g8 = A
	goto a4
e:
	cN = ap
	cO = 2029
	goto ao
di:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto dm
	}
	j4 = m.G11
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, gF, j5)
	a = m.M
	if j6 == 0 {
		ap = V
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	gG = Fn7969(m, cJ)
	a = m.M
	if gG == 0 {
		ap = V
		goto e
	}
	A = gG
	goto bb
dj:
	ka = m.Env.PyObject_GetAttr(m, A, gH)
	a = m.M
	t = ka
	goto dk
dl:
	gJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bc:
	kb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[90])))
	gL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gL {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gL + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = an
	cK = 0
	L = m.Env.PyObject_VectorcallMethod(m, kd, b+200, int32(-2147483646), cK)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gM {
		goto bd
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gN
	if gN != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bd:
	gO = 2030
	if L == 0 {
		W = t
		X = gO
		Y = 0
		Z = cK
		goto al
	}
	gP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ke = m.G17
	if gP == ke {
		goto do
	}
	kf = m.G5
	if L != kf {
		gQ = m.G1
		kg = *(*int32)(unsafe.Add(a, uint32(gP)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = gQ + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
		kh = m.G10
		ki = *(*int32)(unsafe.Add(a, uint32(kh)))
		kj = m.Env.PyErr_Format(m, ki, gQ+24481, b)
		a = m.M
		W = t
		X = gO
		Y = L
		Z = cK
		goto al
	}
do:
	kk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	kl = m.G43
	if kk == kl {
		goto dp
	}
	aR = t
	ao = 0
	gV = -2147483647
	gW = bW
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ao
	aS = Fn7958(m, aR, gW, gV)
	a = m.M
	if ao == 0 {
		goto au
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gX {
		goto au
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY
	if gY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto be
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	g1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g1 {
		goto bf
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g2
	if g2 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bf:
	aT = 0
	if aS == aT {
		ap = aT
		goto e
	}
	g3 = 0
	Fn8001(m, aS, g3, g3)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		ap = aT
		goto e
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		ap = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ap = aT
	goto e
dp:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gR {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gR + 1
dr:
	gS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gS + 1
ds:
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		goto bg
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bg:
	aR = cL
	ao = cM
	gV = 2
	gW = b + 200
	goto dq
bh:
	hC = hB
	hD = 2031
	goto bD
bA:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	cP = 0
	bA = m.Env.PyObject_VectorcallMethod(m, kr, b+200, int32(-2147483646), cP)
	a = m.M
	if bA == cP {
		hB = cP
		goto bh
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hx {
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hy
	if hy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto o
aC:
	hw = 0
	kp = m.Env.PyList_Append(m, j, n)
	a = m.M
	if hw <= kp {
		goto o
	}
	hB = hw
	goto bh
bC:
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hz {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hz + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(bB)+16)) = j
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		cQ = bB
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
	ks = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cQ = ks
du:
	*(*int32)(unsafe.Add(a, uint32(cQ)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	bL = j
	bM = cQ
	bN = n
	bO = u
	goto ax
}
func Fn8333(m *base.Module, l0 int32) int32 {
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
	os = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[51])))
	du = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[92])))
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
	oy = m.G43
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
	c = Fn7958(m, fn, fo, fp)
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
	Fn7966(m, oi+35756, av, oi+1698)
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
	oz = m.G31
	if l0 == oz {
		goto av
	}
	oA = m.G30
	if l0 == oA {
		goto av
	}
	oB = m.G5
	if l0 != oB {
		goto cu
	}
av:
	oC = m.G31
	fy = base.B2i32(l0 == oC)
cv:
	if fy != 0 {
		goto cw
	}
	oD = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[63])))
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
	oH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[51])))
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[55])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[93])))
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
	ou = m.G11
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
	dv = Fn7969(m, du)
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
	s8 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[51])))
	eM = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[55])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[56])))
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
	o4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[51])))
	dH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[94])))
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
	pa = m.G43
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
	p = Fn7958(m, br, gh, gg)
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
	pb = m.G21
	if gm == pb {
		goto cU
	}
	pc = m.G20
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
	pt = m.G20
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
	pz = m.G30
	pA = m.G31
	g1 = base.B2i32(d == pA) | (base.B2i32(d == pz) | base.B2i32(d == py))
	if g1 != 1 {
		goto c0
	}
	pB = m.G31
	g4 = base.B2i32(d == pB)
c1:
	if g4 == 0 {
		goto c2
	}
	cr = 0
	j = Fn8133(m, d, cr, cr)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[95])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[63])))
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
	oJ = m.G11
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
	fE = Fn7969(m, dz)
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
	oR = m.G43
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oT
	oU = Fn7958(m, bp, fN, fO)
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
	oW = m.G20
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[91])))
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
	o6 = m.G11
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
	dJ = Fn7969(m, dH)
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
	pm = Fn8220(m)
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
	gI = 24710
do:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gH + gI
	pn = m.G25
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_Format(m, po, gH+49421, b+160)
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
	pf = m.G25
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+98363, b+128)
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
	gv = 24710
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	pi = m.G25
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_Format(m, pj, gu+49421, b+144)
	a = m.M
	dM = dL
	goto S
ds:
	gv = 98896
	goto dt
dm:
	pq = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pr = Fn8223(m, pq, 2)
	a = m.M
	if 0 <= pr {
		goto du
	}
	z = aj
	A = s
	goto d
dn:
	gI = 98896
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
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[91])))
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
	s1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[51])))
	eG = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[97])))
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
	s7 = m.G43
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
	b0 = Fn7958(m, bZ, lI, lG)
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
	hR = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[98])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[99])))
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
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[100])))
	aA = m.Env.PyObject_VectorcallMethod(m, ql, b+168, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	Fn7932(m, V)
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
	h3 = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[101])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[81])))
	aN = Fn7955(m, qr)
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
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[102])))
	aO = Fn7965(m, aN, qt, d0)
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
	qu = Fn8211(m, c, aO)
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
	qx = m.G10
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+67404, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = d1
	g = 2733
	goto a
c3:
	pE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pF = m.G17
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
	he = Fn8148(m, pP)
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
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[51])))
	dU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[55])))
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
	hp = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[64])))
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
	pW = m.G11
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
	ho = Fn7969(m, dU)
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
	p4 = m.G43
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
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p6
	I = Fn7958(m, bA, hy, hx)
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
	p8 = m.G20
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
	qd = m.G31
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
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[91])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[104])))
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
	Fn8229(m, aB, b+184, b+188, b+192)
	a = m.M
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[94])))
	W = Fn7955(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	if W == cy {
		aZ = cy
		a0 = cy
		goto h
	}
	qE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qF = m.G43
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
	q = Fn7958(m, bB, io, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	Fn7932(m, d2)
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
	qG = m.G21
	if ir == qG {
		goto ef
	}
	qH = m.G20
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
	Fn7932(m, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	qY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn7932(m, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn7932(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	q0 = Fn8211(m, c, X)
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
	Fn7932(m, aZ)
	a = m.M
	a1 = 0
	Fn7932(m, a1)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn7932(m, sm)
	a = m.M
	Fn7932(m, a0)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn7932(m, sn)
	a = m.M
	Fn7932(m, a1)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn7932(m, so)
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
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[55])))
	an = Fn7955(m, sq)
	a = m.M
	if an == kD {
		lj = kE
		goto bi
	}
	sr = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[56])))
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
	Fn8225(m, aB, sY, sZ, s0)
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
	qR = Fn8220(m)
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
	iM = 24710
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iL + iM
	qS = m.G25
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, iL+49421, b+112)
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
	qK = m.G25
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, qJ+98363, b+80)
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
	iz = 24710
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	qN = m.G25
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_Format(m, qO, iy+49421, b+96)
	a = m.M
	cT = d4
	goto u
ey:
	iz = 98896
	goto ez
es:
	qV = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	qW = Fn8223(m, qV, 2)
	a = m.M
	if 0 <= qW {
		goto eA
	}
	aZ = d9
	a0 = t
	goto h
et:
	iM = 98896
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
	iT = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[98])))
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[99])))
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
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[100])))
	aC = m.Env.PyObject_VectorcallMethod(m, q8, b+168, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn7932(m, Y)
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
	i4 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[105])))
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
	rd = m.G31
	if u == rd {
		goto bo
	}
	re = m.G30
	if u == re {
		goto bo
	}
	rf = m.G5
	if u != rf {
		goto eI
	}
bo:
	rg = m.G31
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
	Fn7932(m, 0)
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
	k = Fn8133(m, u, cF, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	je = 2745
	if k == cF {
		l = cF
		n = je
		goto b
	}
	rh = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[106])))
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
	jq = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[63])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[55])))
	ak = Fn7955(m, rA)
	a = m.M
	if ak == cH {
		l = cH
		n = bH
		goto b
	}
	rB = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[64])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[107])))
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
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[58])))
	al = m.Env.PyObject_VectorcallMethod(m, rH, b+168, int32(-2147483646), cJ)
	a = m.M
	Fn7932(m, cI)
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
	rk = m.G17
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
	jn = Fn8148(m, ru)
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
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[81])))
	aR = Fn7955(m, r6)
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[108])))
	aS = Fn7965(m, aR, r8, en)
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
	r9 = Fn8211(m, c, aS)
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
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[109])))
	Z = Fn7955(m, sb)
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
	se = m.G10
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, sd+67404, b+48)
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
	rI = m.G17
	if jx == rI {
		goto fc
	}
	rJ = m.G5
	if al != rJ {
		jy = m.G1
		rK = *(*int32)(unsafe.Add(a, uint32(jx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = rK
		rL = m.G10
		rM = *(*int32)(unsafe.Add(a, uint32(rL)))
		rN = m.Env.PyErr_Format(m, rM, jy+24481, b+64)
		a = m.M
		ko = cJ
		kp = y
		kq = al
		kr = 2748
		goto eU
	}
fc:
	rO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rP = m.G43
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
	rQ = Fn7958(m, aD, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn7932(m, rR)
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
	rS = Fn8211(m, cN, bJ)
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
	jM = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[101])))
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
	jR = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[105])))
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
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[97])))
	am = Fn7955(m, r2)
	a = m.M
	if am == ej {
		l = ej
		n = jV
		goto b
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r4 = m.G43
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
	bN = Fn7958(m, aE, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	Fn7932(m, bM)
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
	Fn7932(m, 0)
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
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[104])))
	bQ = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, u, si)
	a = m.M
	if bQ == 0 {
		l = bO
		n = bP
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	sk = m.G43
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
	aV = Fn7958(m, aF, cR, cQ)
	a = m.M
	Fn7932(m, bR)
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
	sl = Fn8211(m, c, aV)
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
	Fn7932(m, 0)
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
	Fn7932(m, 0)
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
	Fn8225(m, aB, sV, sW, sX)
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
	sv = Fn7990(m, bT, aG)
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
	Fn7991(m, aB, bT, bS, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	if sv == 0 {
		lu = 2735
		goto bF
	}
	et = m.G1
	Fn7966(m, et+35756, 2735, et+1698)
	a = m.M
	Fn8126(m, aB, b+180, b+204, b+200)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[63])))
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
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[55])))
	ao = Fn7955(m, sA)
	a = m.M
	if ao == 0 {
		goto bG
	}
	sB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[64])))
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
	cV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[110])))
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
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[58])))
	ap = m.Env.PyObject_VectorcallMethod(m, sH, b+168, int32(-2147483646), kT)
	a = m.M
	Fn7932(m, cV)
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
	sP = m.G43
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
	a5 = Fn7958(m, bU, k2, k1)
	a = m.M
	Fn7932(m, ex)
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
	sI = m.G17
	if kU == sI {
		goto bO
	}
	sJ = m.G5
	if ap == sJ {
		goto bO
	}
	kV = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kV + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sK
	sL = m.G10
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, kV+24481, b+32)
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
	sQ = Fn8211(m, cW, a5)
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
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[97])))
	aq = Fn7955(m, sS)
	a = m.M
	if aq == ey {
		eE = ey
		eF = lc
		goto ai
	}
	sT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sU = m.G43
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
	cZ = Fn7958(m, aH, cY, cX)
	a = m.M
	Fn7932(m, bX)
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
	s3 = m.G11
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
	eH = Fn7969(m, eG)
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
	ta = m.G11
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, ma, tb)
	a = m.M
	if tc == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	mb = Fn7969(m, eM)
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
	tm = m.G14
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
	ts = m.G14
	if bc == ts {
		b3 = c6
		goto m
	}
	goto l
fU:
	eY = m.G1
	Fn7966(m, eY+35756, 2716, eY+1698)
	a = m.M
	Fn8126(m, ah, b+196, b+204, b+200)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[63])))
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
	tz = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[51])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[55])))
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
	mJ = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[64])))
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
	tB = m.G11
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tC)
	a = m.M
	if tD == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ge:
	mI = Fn7969(m, eZ)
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
	be = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[111])))
	mN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mN {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = mN + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[58])))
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
	tL = m.G17
	if mR == tL {
		goto gg
	}
	tM = m.G5
	if at != tM {
		mS = m.G1
		tN = *(*int32)(unsafe.Add(a, uint32(mR)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = mS + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = tN
		tO = m.G10
		tP = *(*int32)(unsafe.Add(a, uint32(tO)))
		tQ = m.Env.PyErr_Format(m, tP, mS+24481, b)
		a = m.M
		O = at
		P = e0
		Q = h
		R = mQ
		goto c
	}
gg:
	tR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	tS = m.G43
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
	B = Fn7958(m, b5, mY, mX)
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
	tU = m.G20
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
	tZ = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[51])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[97])))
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
	t5 = m.G43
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
	dd = Fn7958(m, b7, np, no)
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
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[91])))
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
	t1 = m.G11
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
	e3 = Fn7969(m, e2)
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
