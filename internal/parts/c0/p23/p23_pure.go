//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p22"
	"unsafe"
)

func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn1712(m, l0, l1, 0)
	return a
}
func Fn3686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, qa, b, c, qb, qc, gm, dJ, qd, qe, qf, gn, gp, qg, dK, qh int32
	var bj, gq, gr, qi, qj, qk, gs, J, ql, qm, b7, dL, gt, gu, gv, gw int32
	var gx, bk, gy, gz, gA, qn, b8, gB, gC, gD, gE, gF, gG, gH, dM, gI int32
	var qo, gJ, aN, dN, gK, qp, gL, gM, gN, dO, dP, qq, dQ, gO, gP, b9 int32
	var ca, gQ, gR, ag, bl, dR, qr, gS, gT, at, qs, qt, qu, gU, qv, cb int32
	var qw, dS, gV, dT, cc, bm, gW, gX, gY, dU, dV, au, qx, qy, qz, qA int32
	var d, gZ, g0, qB, qC, qD, g1, g2, qE, qF, qG, g3, g4, qH, qI, qJ int32
	var g5, g6, qK, qL, qM, dW, bn, qN, qO, qP, qQ, bo, dX, g7, g8, dY int32
	var g9, ha, hb, hc, hd, qR, qS, he, qT, qU, ah, bp, dZ, qV, hf, qW int32
	var hg, qX, qY, av, hh, hi, d0, qZ, q0, hj, hk, hl, hm, d1, q1, q2 int32
	var ai, q3, hn, q4, ho, q5, q6, aO, hp, hq, hr, q7, d2, hs, q8, q9 int32
	var o, ra, rb, aj, aP, bq, rc, ht, rd, hu, re, rf, K, hv, hw, rg int32
	var rh, ak, ri, hx, rj, hy, rk, rl, aw, hz, hA, aQ, hB, hC, hD, hE int32
	var d3, rm, rn, d4, br, hF, hG, d5, d6, d7, hH, hI, aR, cd, ce, ro int32
	var rp, ax, hJ, rq, hK, hL, hM, hN, hO, hP, hQ, d8, hR, hS, d9, hT int32
	var hU, cf, hV, hW, hX, hY, hZ, rr, ea, eb, ay, cg, bs, h0, rs, rt int32
	var h1, h2, h3, ec, ru, h4, rv, rw, h5, rx, ry, rz, rA, rB, ed, rC int32
	var ee, ch, h6, al, bt, rD, rE, h7, rF, ef, h8, eg, h9, ia, eh, ei int32
	var ib, ej, ic, rG, rH, rI, ek, id, ie, ig, ih, ii, ij, el, rJ, rK int32
	var rL, em, rM, rN, ik, rO, en, rP, bu, il, im, rQ, rR, rS, in, eo int32
	var ci, rT, io, rU, ip, rV, rW, az, iq, ep, ir, is, eq, rX, it, iu int32
	var iv, iw, ix, iy, rY, er, rZ, bv, iz, iA, r0, r1, r2, iB, L, r3 int32
	var iC, r4, iD, r5, r6, N, es, iE, iF, r7, r8, et, bw, iG, iH, eu int32
	var ev, iI, iJ, cj, aA, ck, iK, r9, sa, cl, iL, iM, iN, iO, O, sb int32
	var sc, sd, se, iP, iQ, iR, iS, iT, iU, iV, cm, ew, iW, sf, iX, iY int32
	var aS, sg, sh, iZ, i0, i1, i2, aB, i3, si, bx, sj, sk, sl, sm, sn int32
	var B, i4, i5, so, sp, ex, i6, sq, sr, ss, st, i7, by, i8, i9, ja int32
	var jb, ey, cn, su, sv, jc, C, jd, je, sw, sx, sy, sz, jf, jg, jh int32
	var ji, jj, ez, jk, sA, eA, sB, bz, jl, jm, sC, sD, sE, jn, P, sF int32
	var jo, sG, jp, sH, sI, co, cp, jq, jr, bA, sJ, eB, js, sK, sL, jt int32
	var eC, ju, sM, jv, cq, eD, eE, D, eF, sN, sO, sP, sQ, jw, eG, sR int32
	var jx, sS, sT, eH, sU, sV, sW, sX, jy, eI, jz, eJ, eK, jA, jB, jC int32
	var jD, aT, jE, sY, jF, sZ, s0, jG, eL, jH, jI, jJ, jK, s1, eM, s2 int32
	var cr, jL, jM, s3, s4, s5, jN, jO, aU, eN, jP, s6, jQ, s7, eO, s8 int32
	var s9, eP, bB, jR, jS, eQ, eR, eS, jT, jU, am, cs, ct, ta, eT, jV int32
	var jW, jX, jY, eU, jZ, j0, j1, cu, j2, j3, eV, j4, cv, j5, j6, eW int32
	var tb, Q, j7, tc, eX, td, bC, j8, j9, te, tf, tg, ka, kb, kc, R int32
	var th, kd, ti, ke, tj, tk, aC, kf, kg, kh, ki, kj, kk, kl, km, tl int32
	var tm, eY, cw, cx, cy, kn, ko, kp, kq, eZ, bD, E, cz, e0, cA, kr int32
	var ks, e1, cB, kt, ku, e2, kv, tn, kw, cC, kx, ky, to, e3, aD, tp int32
	var kz, e4, kA, e5, kB, tq, kC, aV, e6, kD, kE, kF, tr, kG, kH, e7 int32
	var e8, kI, ts, cD, kJ, s, e9, kK, kL, kM, tt, tu, cE, aW, kN, kO int32
	var fa, kP, kQ, fb, tv, tw, tx, cF, kR, kS, kT, kU, kV, ty, tz, tA int32
	var kW, kX, bE, kY, kZ, tB, tC, tD, tE, tF, cG, k0, k1, fc, k2, k3 int32
	var cH, k4, k5, cI, aX, tG, fd, cJ, k6, fe, k7, tH, tI, k8, k9, la int32
	var lb, lc, ld, tJ, tK, tL, tM, tN, le, tO, tP, aY, lf, tQ, tR, lg int32
	var lh, tS, ff, fg, li, lj, fh, lk, ll, lm, fi, fj, ln, tT, tU, fk int32
	var lo, fl, lp, tV, tW, cK, lq, fm, tX, lr, tY, tZ, ls, t0, t1, t2 int32
	var t3, lt, cL, cM, lu, lv, lw, fn, lx, ly, cN, lz, lA, lB, t4, bF int32
	var lC, lD, t5, t6, t7, lE, t8, lF, fo, t9, lG, cO, lH, ua, lI, fp int32
	var ub, uc, aZ, cP, lJ, lK, lL, lM, lN, lO, lP, lQ, fq, ud, lR, lS int32
	var a0, lT, ue, uf, ug, lU, lV, lW, uh, a1, lX, fr, bG, lY, cQ, lZ int32
	var ui, l3, uj, fs, l4, l5, l6, l7, cR, uk, ul, ft, fu, l8, l9, ma int32
	var cS, mb, mc, md, cT, me, mf, mg, cU, mh, mi, fv, mj, um, fw, un int32
	var bH, mk, ml, uo, up, uq, fx, fy, ur, mm, cV, mn, us, ut, uu, mo int32
	var bI, fz, mp, mq, cW, uv, uw, a2, mr, ms, fA, ux, uy, bJ, mt, uz int32
	var uA, fB, bK, mu, mv, fC, fD, fE, mw, mx, bL, cX, cY, uB, uC, uD int32
	var uE, bM, fF, my, mz, mA, mB, mC, mD, mE, mF, fG, bN, uF, uG, fH int32
	var mG, cZ, mH, mI, a3, mJ, mK, uH, uI, bO, mL, mM, mN, fI, mO, mP int32
	var mQ, fJ, mR, mS, uJ, uK, uL, uM, uN, uO, mT, mU, uP, fK, c0, c1 int32
	var fL, fM, mV, mW, fN, mX, uQ, mY, uR, uS, mZ, m0, uT, uU, t, bP int32
	var c2, m1, m2, uV, fO, uW, bQ, m3, m4, uX, uY, uZ, m5, S, u0, m6 int32
	var u1, m7, u2, u3, aE, m8, m9, na, nb, nc, nd, ne, nf, u4, bR, ng int32
	var nh, u5, u6, u7, ni, u8, nj, fP, bS, u9, va, vb, vc, nk, nl, nm int32
	var c3, bT, nn, c4, no, vd, ve, a4, vf, vg, np, c5, fQ, nq, nr, vh int32
	var ns, bU, vi, vj, fR, nt, nu, vk, vl, vm, p, nv, fS, bV, nw, c6 int32
	var nx, vn, vo, ny, nz, fT, nA, nB, fU, nC, nD, fV, nE, nF, nG, c7 int32
	var nH, nI, nJ, c8, vp, nK, c9, da, nL, nM, nN, nO, nP, nQ, nR, a5 int32
	var db, dc, vq, vr, dd, nS, nT, nU, nV, nW, nX, de, a6, a7, an, vs int32
	var vt, fW, a8, nY, nZ, fX, fY, n0, n1, df, dg, aF, vu, vv, fZ, dh int32
	var n2, n3, n4, n5, di, n6, n7, f0, n8, n9, oa, f1, f2, a9, ba, ob int32
	var oc, od, oe, of, og, oh, oi, bb, T, bc, dj, oj, ok, ol, om, on int32
	var bd, bW, dk, oo, op, oq, or, os, dl, ot, ou, ov, ow, vw, aG, ao int32
	var vx, ox, vy, vz, vA, vB, vC, f3, oy, f4, oz, vD, oA, f5, oB, vE int32
	var vF, f6, oC, f7, oD, vG, oE, f8, oF, dm, dn, do, F, aH, G, H int32
	var be, dp, oG, oH, oI, oJ, oK, oL, oM, U, f9, vH, oN, oO, ga, oP int32
	var bX, oQ, gb, oR, bY, bZ, oS, gc, oT, oU, oV, oW, dq, oX, oY, oZ int32
	var o0, o1, o2, bf, dr, ds, vI, vJ, dt, o3, o4, o5, o6, o7, o8, gd int32
	var b0, ap, o9, du, vK, dv, dw, pa, pb, pc, pd, pe, pf, k, bg, dx int32
	var dy, pg, ph, pi, dz, pj, pk, pl, dA, pm, pn, po, V, ge, vL, pp int32
	var pq, pr, gf, ps, b1, pt, gg, pu, b2, b3, pv, gh, pw, px, py, pz int32
	var dB, pA, pB, pC, pD, pE, pF, bh, dC, dD, vM, vN, dE, pG, pH, pI int32
	var pJ, pK, pL, b4, gi, gj, l, n, aI, aJ, aK, pM, pN, pO, pP, W int32
	var X, gk, Y, pQ, e, f, g, h, i, j, pR, u, v, r, w, x int32
	var y, z, A, dF, pS, pT, Z, aa, I, ab, ac, ad, ae, af, dG, pU int32
	var pV, pW, pX, pY, pZ, bi, b5, aL, b6, aq, ar, dH, p0, p1, p2, p3 int32
	var p4, p5, vO, p6, as, aM, dI, vP, p7, p8 int32
	var vQ, gl, p9 int64
	var vR, vS float64
	_, _, _, _, _, _, _, _ = sg, sv, tA, tD, tN, vr, vJ, vN
	q = 0
	qa = m.G0
	b = qa - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qb {
	case 0:
		goto cO
	case 1:
		goto cP
	case 2:
		goto cQ
	default:
		p7 = b
		p8 = q
	}
cR:
	m.G0 = p7 + 112
	return p8
x:
	vP = *(*int32)(unsafe.Add(a, uint32(dI)+108))
	p7 = dI
	p8 = vP
	goto cR
g:
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = -1
	Fn3462(m, as)
	a = m.M
	dI = aM
	goto x
o:
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	if dH == 0 {
		goto y
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < p0 {
		goto y
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = p1
	if p1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
y:
	if ar == 0 {
		goto z
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < p2 {
		goto z
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = p3
	if p3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
z:
	if aq == 0 {
		goto A
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p4 {
		goto A
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p5
	if p5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	vO = *(*int32)(unsafe.Add(a, uint32(b5)+88))
	if vO == 0 {
		as = bi
		aM = aL
		goto g
	}
	p6 = m.G1
	Fn3657(m)
	a = m.M
	Fn3449(m, p6+40081, b6, p6+1025)
	a = m.M
	as = bi
	aM = aL
	goto g
j:
	dG = *(*int32)(unsafe.Add(a, uint32(I)+100))
	if dG == 0 {
		goto B
	}
	pU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < pU {
		goto B
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = pV
	if pV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
B:
	if ab == 0 {
		goto C
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pW {
		goto C
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = pX
	if pX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
C:
	if ad == 0 {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pY {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pZ
	if pZ != 0 {
		bi = Z
		b5 = aa
		aL = I
		b6 = ac
		aq = ae
		ar = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bi = Z
	b5 = aa
	aL = I
	b6 = ac
	aq = ae
	ar = af
	goto o
f:
	dF = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if dF == 0 {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < pS {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = pT
	if pT != 0 {
		Z = u
		aa = v
		I = r
		ab = w
		ac = x
		ad = y
		ae = z
		af = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	Z = u
	aa = v
	I = r
	ab = w
	ac = x
	ad = y
	ae = z
	af = A
	goto j
a:
	pR = 0
	u = e
	v = f
	r = g
	w = pR
	x = h
	y = i
	z = j
	A = pR
	goto f
d:
	pQ = 0
	e = l0
	f = l1
	g = b
	h = Y
	i = pQ
	j = pQ
	goto a
aW:
	Y = 336
	goto d
e:
	gk = 0
	Z = l0
	aa = l1
	I = b
	ab = gk
	ac = W
	ad = X
	ae = gk
	af = gk
	goto j
aX:
	u = l0
	v = l1
	r = b
	w = pM
	x = pN
	y = pO
	z = pP
	A = 0
	goto f
h:
	pM = aI
	pN = aJ
	pO = aK
	pP = 0
	goto aX
b:
	e = l0
	f = l1
	g = b
	h = l
	i = n
	j = 0
	goto a
D:
	e = l0
	f = l1
	g = b
	h = gi
	i = 0
	j = gj
	goto a
c:
	bg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dy == dx {
		goto E
	}
	pg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < pg {
		goto E
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ph
	if ph != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
E:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pi
	dz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dz == pi {
		goto F
	}
	pj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pj {
		goto F
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pk
	if pk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
F:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pl
	dA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dA == pl {
		goto G
	}
	pm = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pm {
		goto G
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pn
	if pn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	po = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	V = *(*int32)(unsafe.Add(a, uint32(po)))
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(po))) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ge
	if V == ge {
		goto cS
	}
	vL = m.G5
	if V != vL {
		goto cT
	}
cS:
	pp = 0
	if V == pp {
		goto H
	}
	pq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pq {
		goto H
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pr
	if pr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	pu = 0
	b2 = pu
	b3 = pu
	pv = pp
cU:
	Fn3647(m, bg, b+84, b+88, b+92)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pw = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pw {
		goto aY
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = px
	if px != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aY:
	py = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	dB = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pv
	if dB == py {
		goto I
	}
	pA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pA {
		goto I
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = pB
	if pB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
I:
	if b2 == 0 {
		goto J
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pC {
		goto J
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pD
	if pD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
J:
	if b3 == 0 {
		goto K
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < pE {
		goto K
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = pF
	if pF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
K:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dD == 0 {
		goto aZ
	}
	vM = *(*int32)(unsafe.Add(a, uint32(dD)+20))
	if vM == bh {
		goto aZ
	}
	vN = m.Env.PyException_SetTraceback(m, dD, bh)
	a = m.M
aZ:
	dE = *(*int32)(unsafe.Add(a, uint32(bg)+88))
	*(*int32)(unsafe.Add(a, uint32(bg)+88)) = dD
	if dE == 0 {
		goto L
	}
	pG = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < pG {
		goto L
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = pH
	if pH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
L:
	if dC == 0 {
		goto M
	}
	pI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < pI {
		goto M
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = pJ
	if pJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
M:
	if bh == 0 {
		goto N
	}
	pK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pK {
		goto N
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pL
	if pL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
N:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	e = l0
	f = bg
	g = b
	h = k
	i = b4
	j = b4
	goto a
p:
	o9 = *(*int32)(unsafe.Add(a, uint32(b0)+92))
	du = *(*int32)(unsafe.Add(a, uint32(o9)))
	vK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(o9))) = vK
	dv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if du == 0 {
		goto O
	}
	pa = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < pa {
		goto O
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = pb
	if pb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
O:
	if dw == 0 {
		goto P
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < pc {
		goto P
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = pd
	if pd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
P:
	if dv == 0 {
		k = ap
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < pe {
		k = ap
		goto c
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = pf
	if pf != 0 {
		k = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	k = ap
	goto c
i:
	be = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	if H == dp {
		goto Q
	}
	oG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < oG {
		goto Q
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = oH
	if oH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if F == 0 {
		goto R
	}
	oI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oI {
		goto R
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oJ
	if oJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	if G == 0 {
		goto S
	}
	oK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oK {
		goto S
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oL
	if oL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	oM = *(*int32)(unsafe.Add(a, uint32(be)+92))
	U = *(*int32)(unsafe.Add(a, uint32(oM)))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(oM))) = f9
	if U == f9 {
		goto cV
	}
	vH = m.G5
	if U != vH {
		goto cW
	}
cV:
	if U == 0 {
		goto T
	}
	oN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oN {
		goto T
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oO
	if oO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
T:
	oR = 0
	bY = oR
	bZ = oR
	oS = f9
cX:
	Fn3647(m, be, b+80, b+76, b+72)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oT {
		goto a0
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = oU
	if oU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
a0:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(be)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oS
	if dq == oV {
		goto U
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oX {
		goto U
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oY
	if oY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
U:
	if bY == 0 {
		goto V
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oZ {
		goto V
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = o0
	if o0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
V:
	if bZ == 0 {
		goto W
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < o1 {
		goto W
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o2
	if o2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
W:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ds == 0 {
		goto a1
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	if vI == bf {
		goto a1
	}
	vJ = m.Env.PyException_SetTraceback(m, ds, bf)
	a = m.M
a1:
	dt = *(*int32)(unsafe.Add(a, uint32(be)+88))
	*(*int32)(unsafe.Add(a, uint32(be)+88)) = ds
	if dt == 0 {
		goto X
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < o3 {
		goto X
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = o4
	if o4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
X:
	if dr == 0 {
		goto Y
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < o5 {
		goto Y
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = o6
	if o6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
Y:
	if bf == 0 {
		goto Z
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < o7 {
		goto Z
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = o8
	if o8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
Z:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gd
	b0 = be
	ap = aH
	goto p
t:
	F = 0
	aH = dm
	G = dn
	H = do
	goto i
a2:
	eZ = kn
	bD = ko
	E = kp
	cz = kq
a3:
	switch eZ {
	case 0:
		goto cY
	default:
	}
	fG = cz << 2
	bN = cz
cZ:
	uF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uF <= bN {
		goto c0
	}
	uG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(uG+fG)))
	mG = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < mG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = mG + 1
c1:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fH
	if cZ == 0 {
		goto aa
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mH {
		goto aa
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mI
	if mI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mJ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = mJ + 1
c2:
	mK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mK
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	bO = m.Env.PyObject_VectorcallMethod(m, uI, b+48, int32(-2147483647), mK)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mL {
		goto a4
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mM
	if mM != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a4:
	mN = 423
	fI = 0
	if bO == fI {
		dm = mN
		dn = fI
		do = E
		goto t
	}
	mO = Fn3668(m, l0, bO, b+108)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mP {
		goto a5
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mQ
	if mQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
a5:
	if mO == 1 {
		goto c3
	}
	if mO != 0 {
		dm = mN
		dn = fI
		do = E
		goto t
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mR = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < mR {
		goto a6
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = mS
	if mS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fG = fG + 4
	bN = bN + 1
	goto cZ
ab:
	h6 = b + 52
	al = ee
a7:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ch != 0 {
		goto c4
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	rE = m.G20
	h7 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if rD != rE {
		goto c5
	}
	if h7 <= al {
		goto a8
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(rF+al<<2)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if h8 < 1073741824 {
		ia = h8
		eh = ef
		goto a9
	}
	ei = ef
ba:
	eV = al + 1
	j4 = ei
c6:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j4
	if cv == 0 {
		goto ac
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j5 {
		goto ac
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j6
	if j6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ac:
	eW = 0
	tb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	Q = Fn3640(m, tb, 1, eW)
	a = m.M
	if Q == eW {
		goto bb
	}
	j7 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	eX = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[2])))
	td = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, tc, eX, td)
	a = m.M
	if bC == 0 {
		goto c7
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < j8 {
		R = bC
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = j8 + 1
	R = bC
bc:
	th = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[3])))
	ti = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if ke == 0 {
		goto c8
	}
	tj = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, R, kd)
	a = m.M
	aC = tj
c9:
	if aC != 0 {
		goto da
	}
	cw = R
	cx = 0
	cy = Q
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	u = l0
	v = l1
	r = b
	w = 0
	x = cg
	y = cx
	z = cy
	A = eW
	goto f
cQ:
	rv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gl
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	rx = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gl
	ry = *(*int32)(unsafe.Add(a, uint32(c)+112))
	rz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rx
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = rz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ry
	rA = *(*int32)(unsafe.Add(a, uint32(c)+104))
	rB = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rB
	if l2 == ed {
		goto db
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+120))
	kn = 1
	ko = rA
	kp = h5
	kq = rC
	goto a2
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ea
	eb = 0
	ay = m.Env.PySet_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	cg = 390
	if ay == eb {
		l = cg
		n = eb
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h0 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	rs = m.G20
	if h0 == rs {
		goto dc
	}
	rt = m.G21
	if h0 != rt {
		goto dd
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bs
	h1 = 0
	h2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h2 {
		ee = h1
		ch = h1
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h2 + 1
	h3 = 0
	ee = h3
	ch = h3
	goto ab
de:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ea = rr
	goto ae
cP:
	if l2 != 0 {
		goto df
	}
	Y = 380
	goto d
cO:
	qc = m.G5
	if l2 == qc {
		goto dg
	}
	gm = 311
	dJ = 0
	if l2 == dJ {
		l = gm
		n = dJ
		goto b
	}
	qd = m.G1
	qe = m.G10
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	m.Env.PyErr_SetString(m, qf, qd+79133)
	a = m.M
	e = l0
	f = l1
	g = b
	h = gm
	i = dJ
	j = 0
	goto a
dg:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gn
	gp = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[1])))
	dK = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[4])))
	qh = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, qg, dK, qh)
	a = m.M
	if bj == gn {
		goto dh
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gq {
		J = bj
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gq + 1
	J = bj
bd:
	ql = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qm = m.G43
	if ql == qm {
		goto di
	}
	gx = b + 52
	bk = J
	gy = 0
	gz = -2147483648
dj:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gy
	qn = Fn3439(m, bk, gx, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qn
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b8 == gA {
		goto af
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gB {
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gC
	if gC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
af:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gE {
		goto be
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gF
	if gF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
be:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gG != 0 {
		goto dk
	}
	W = 336
	X = gD
	goto e
dh:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto dl
	}
	qi = m.G11
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	qk = m.Env.PyErr_GivenExceptionMatches(m, gr, qj)
	a = m.M
	if qk == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dl:
	gs = Fn3452(m, dK)
	a = m.M
	if gs == 0 {
		goto aW
	}
	J = gs
	goto bd
di:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b7
	dL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gt {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gt + 1
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gu {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gu + 1
dn:
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	gx = b + 48
	bk = dL
	gy = b7
	gz = 1
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gG
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gH
	dM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < gI {
		gJ = dM
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = gI + 1
	qo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gJ = qo
do:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gJ
	aN = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aN
	dN = 337
	if aN == 0 {
		l = dN
		n = gH
		goto b
	}
	gK = 0
	qp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gL = Fn3687(m, aN, qp)
	a = m.M
	if gL < gK {
		l = dN
		n = gK
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gM {
		goto bg
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gN
	if gN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bg:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if gL == dO {
		goto dp
	}
	dP = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	if dP == 0 {
		l = dN
		n = dO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	qq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = dP
	ca = qq
dq:
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		ag = b9
		goto ag
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		ag = b9
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	ag = b9
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bl {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + 1
	if bl == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl
	if bl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = qr
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto bh
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = gT
	if gT != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	qs = m.G5
	if at == qs {
		goto dr
	}
	qt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qu = m.G17
	if qt != qu {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gU {
		cb = at
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gU + 1
	cb = at
bi:
	if cb != 0 {
		goto dt
	}
	Y = 338
	goto d
dp:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gO {
		ag = dQ
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gO + 1
	gP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b9 = gP
	ca = gP
	goto dq
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	gW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gW {
		goto bj
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gX
	if gX != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gY
	dU = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dU
	if dU != 0 {
		goto du
	}
	W = 340
	X = gY
	goto e
dr:
	dS = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gV {
		cc = dS
		bm = dS
		goto ai
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = gV + 1
	cc = dT
	bm = dT
	goto ai
ds:
	qv = m.Env.PyObject_Str(m, at)
	a = m.M
	cb = qv
	goto bi
dt:
	qw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cc = cb
	bm = qw
	goto ai
du:
	dV = 0
	au = 340
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[5])))
	qz = m.G31
	qA = m.Env.PyDict_SetItem(m, dU, qy, qz)
	a = m.M
	if qA < dV {
		l = au
		n = dV
		goto b
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = au
		n = dV
		goto b
	}
	gZ = 0
	g0 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[6])))
	qC = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[7])))
	qD = m.Env.PyDict_SetItem(m, d, qB, qC)
	a = m.M
	if qD < gZ {
		aI = d
		aJ = au
		aK = gZ
		goto h
	}
	g1 = 0
	g2 = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[8])))
	qF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[9])))
	qG = m.Env.PyDict_SetItem(m, d, qE, qF)
	a = m.M
	if qG < g1 {
		aI = d
		aJ = au
		aK = g1
		goto h
	}
	g3 = 0
	g4 = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[5])))
	qI = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[10])))
	qJ = m.Env.PyDict_SetItem(m, d, qH, qI)
	a = m.M
	if qJ < g3 {
		aI = d
		aJ = au
		aK = g3
		goto h
	}
	g5 = 0
	g6 = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[11])))
	qL = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[12])))
	qM = m.Env.PyDict_SetItem(m, d, qK, qL)
	a = m.M
	if qM < g5 {
		aI = d
		aJ = au
		aK = g5
		goto h
	}
	dW = 0
	bn = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	qO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[14])))
	qP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	qQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[15])))
	bo = Fn3438(m, bn+720680, dW, qN, c, qO, qP, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	if bo == dW {
		aI = d
		aJ = au
		aK = dW
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bo)+68)) = dX
	g7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < g7 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = g7 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = d
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g8 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g8 + 1
dw:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g9 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < g9 {
		goto bk
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ha
	if ha != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bk:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hc {
		goto bl
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hd
	if hd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[16])))
	he = Fn3434(m, qS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = he
	if he == 0 {
		bi = l0
		b5 = l1
		aL = b
		b6 = 380
		aq = hb
		ar = 0
		goto o
	}
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[17])))
	ah = Fn3434(m, qU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	bp = 384
	dZ = 0
	if ah == dZ {
		l = bp
		n = dZ
		goto b
	}
	qV = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[18])))
	qW = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(qW)+72))
	if hg == 0 {
		goto dx
	}
	qX = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ah, hf)
	a = m.M
	av = qX
dy:
	if av == 0 {
		l = bp
		n = dZ
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hh {
		goto bm
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hi
	if hi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[19])))
	hj = Fn3688(m, av, q0)
	a = m.M
	if d0 <= hj {
		goto dz
	}
	hk = 0
	u = l0
	v = l1
	r = b
	w = hk
	x = bp
	y = d0
	z = hk
	A = av
	goto f
dx:
	qY = m.Env.PyObject_GetAttr(m, ah, hf)
	a = m.M
	av = qY
	goto dy
dz:
	hl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hl {
		goto bn
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hm
	if hm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bn:
	if hj == 0 {
		goto dA
	}
	d1 = 0
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[20])))
	ai = Fn3434(m, q2)
	a = m.M
	if ai == d1 {
		gi = bp
		gj = d1
		goto D
	}
	q3 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[3])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(q4)+72))
	if ho == 0 {
		goto dB
	}
	q5 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ai, hn)
	a = m.M
	aO = q5
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	if aO != 0 {
		goto dD
	}
	hp = 0
	u = l0
	v = l1
	r = b
	w = hp
	x = bp
	y = hp
	z = d1
	A = ai
	goto f
q:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[20])))
	aj = Fn3434(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	aP = 0
	bq = 385
	if aj == aP {
		aI = aP
		aJ = bq
		aK = o
		goto h
	}
	rc = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[21])))
	rd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if hu == 0 {
		goto dE
	}
	re = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, aj, ht)
	a = m.M
	K = re
dF:
	if K == 0 {
		aI = aP
		aJ = bq
		aK = o
		goto h
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hv {
		goto bo
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hw
	if hw != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bo:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[20])))
	ak = Fn3434(m, rh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	if ak != 0 {
		goto dG
	}
	u = l0
	v = l1
	r = b
	w = aP
	x = bq
	y = o
	z = 0
	A = K
	goto f
dA:
	q7 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[22])))
	hs = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < hs {
		o = d2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = hs + 1
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[22])))
	o = q9
	goto q
dB:
	q6 = m.Env.PyObject_GetAttr(m, ai, hn)
	a = m.M
	aO = q6
	goto dC
dD:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hq {
		o = aO
		goto q
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr
	if hr != 0 {
		o = aO
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	o = aO
	goto q
dE:
	rf = m.Env.PyObject_GetAttr(m, aj, ht)
	a = m.M
	K = rf
	goto dF
dG:
	ri = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[23])))
	rj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(rj)+72))
	if hy == 0 {
		goto dH
	}
	rk = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, ak, hx)
	a = m.M
	aw = rk
dI:
	if aw != 0 {
		goto dJ
	}
	u = l0
	v = l1
	r = b
	w = aP
	x = bq
	y = o
	z = 0
	A = K
	goto f
dH:
	rl = m.Env.PyObject_GetAttr(m, ak, hx)
	a = m.M
	aw = rl
	goto dI
dJ:
	hz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hz {
		goto bp
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hA
	if hA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bp:
	aQ = Fn3689(m, K, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	if aQ == 0 {
		u = l0
		v = l1
		r = b
		w = aP
		x = bq
		y = o
		z = aw
		A = K
		goto f
	}
	hB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hB {
		goto bq
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	if hC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto br
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rm = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	rn = m.G43
	if rm == rn {
		goto dK
	}
	aR = 0
	cd = b + 48 | 4
	ce = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	vQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = vQ
	ro = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ro
	rp = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[24])))
	if ax == 0 {
		hT = aR
		hU = o
		goto dL
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hJ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ + 1
dM:
	rq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hK = m.Env.PyObject_Vectorcall(m, rq, cd, ce, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	Fn3405(m, aR)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hL {
		goto bs
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hM
	if hM != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bs:
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hN {
		goto bt
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hO
	if hO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hP {
		goto bu
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hQ
	if hQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hR = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hR {
		goto bv
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hS
	if hS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bv:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d9
	if hK != 0 {
		goto dN
	}
	hT = d9
	hU = d9
dL:
	pM = hT
	pN = 380
	pO = hU
	pP = 0
	goto aX
dK:
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hF {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hF + 1
dO:
	hG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hG {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hG + 1
dP:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d4
	d6 = 3
	d7 = b + 48
	hH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < hH {
		aR = br
		cd = d7
		ce = d6
		goto aj
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = hI
	if hI != 0 {
		aR = br
		cd = d7
		ce = d6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	aR = br
	cd = d7
	ce = d6
	goto aj
dN:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hV = Fn3668(m, l0, cf, b+108)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hW {
		goto bw
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hX
	if hX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bw:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hY
	if hV == 1 {
		goto dQ
	}
	if hV == 0 {
		goto de
	}
	e = l0
	f = l1
	g = b
	h = 380
	i = hY
	j = 0
	goto a
dQ:
	Fn3472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dI = b
	goto x
df:
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hZ {
		ea = l2
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hZ + 1
	ea = l2
	goto ae
dd:
	ec = m.Env.PyObject_GetIter(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	if ec == 0 {
		W = 390
		X = 0
		goto e
	}
	ru = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(ru)+112))
	if h4 != 0 {
		ee = -1
		ch = h4
		goto ab
	}
	Y = 390
	goto d
db:
	dm = 423
	dn = ed
	do = h5
	goto t
dR:
	eY = 0
	cw = eY
	cx = eY
	cy = eY
	goto ad
ak:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	id = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < id {
		goto bx
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ie
	if ie != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bx:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ig
	ih = m.Env.PySequence_List(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ih
	if ih != 0 {
		goto dS
	}
	W = 390
	X = ig
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto ak
c4:
	ib = m.T0[ch].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	if ib != 0 {
		eV = al
		j4 = ib
		goto c6
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == ej {
		goto ak
	}
	rG = m.G22
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = Fn3485(m, ic, rH)
	a = m.M
	if rI == 0 {
		l = cg
		n = ej
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
a9:
	*(*int32)(unsafe.Add(a, uint32(eh))) = ia + 1
	ei = eh
	goto ba
c5:
	if h7 <= al {
		goto a8
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bt+al<<2+16)))
	h9 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < h9 {
		ei = eg
		goto ba
	}
	ia = h9
	eh = eg
	goto a9
dS:
	ii = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ij
	if ij != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
by:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = el
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	rK = m.Env.PyList_Sort(m, rJ)
	a = m.M
	if !(el <= rK) {
		e = l0
		f = l1
		g = b
		h = 390
		i = el
		j = 0
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rL
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	rM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	rN = m.G5
	if rM != rN {
		goto u
	}
	ik = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	en = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[7])))
	rP = *(*int32)(unsafe.Add(a, uint32(en)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, rO, en, rP)
	a = m.M
	if bu == 0 {
		goto dT
	}
	il = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < il {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = il + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	ci = bu
dV:
	rT = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[25])))
	rU = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if ip == 0 {
		goto dW
	}
	rV = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, ci, io)
	a = m.M
	az = rV
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	iq = 395
	if az == 0 {
		gi = iq
		gj = em
		goto D
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ir = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ir {
		goto bz
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = is
	if is != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bz:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	rX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	it = Fn3669(m, rX, az)
	a = m.M
	if it < eq {
		l = iq
		n = eq
		goto b
	}
	iu = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iu {
		goto bA
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iv
	if iv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bA:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iw
	if it == iw {
		goto u
	}
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ix
	iy = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	er = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[20])))
	rZ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, rY, er, rZ)
	a = m.M
	if bv == ix {
		goto dY
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iz {
		L = bv
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iz + 1
	L = bv
bB:
	r3 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[26])))
	r4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(r4)+72))
	if iD == 0 {
		goto dZ
	}
	r5 = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, L, iC)
	a = m.M
	N = r5
d0:
	es = 396
	if N == 0 {
		l = es
		n = L
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iE {
		goto bC
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iF
	if iF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bC:
	r7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	r8 = m.G43
	if r7 == r8 {
		goto d1
	}
	cj = -2147483648
	aA = N
	ck = h6
al:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iK
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r9
	sa = Fn3439(m, aA, ck, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sa
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cl == iK {
		goto am
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iL {
		goto am
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iM
	if iM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iN {
		goto bD
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iO
	if iO != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bD:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		Y = es
		goto d
	}
	sb = m.G31
	if O == sb {
		goto bE
	}
	sc = m.G30
	if O == sc {
		goto bE
	}
	sd = m.G5
	if O != sd {
		goto d2
	}
bE:
	se = m.G31
	iR = base.B2i32(O == se)
d3:
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto bF
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iT
	if iT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bF:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iU
	if iR == iU {
		goto u
	}
	iV = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[27])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[28])))
	if iW < 1 {
		goto bG
	}
	sf = *(*int32)(unsafe.Add(a, uint32(cm)+16))
	if sf != 20 {
		goto bG
	}
	iX = m.G1
	iY = iW + -1
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[28]))) = iY
	aS = *(*int32)(unsafe.Add(a, uint32(iX+942068+iY<<2)+2204))
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 0
	p9 = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = p9
	*(*int64)(unsafe.Add(a, uint32(aS))) = p9
	sg = m.Env.PyObject_Init(m, aS, cm)
	a = m.M
	m.Env.PyObject_GC_Track(m, aS)
	a = m.M
	aB = aS
d4:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ew
	i3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < i3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = i3 + 1
d5:
	si = m.G2
	bx = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[29])))
	sk = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[30])))
	sl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[31])))
	sm = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[32])))
	sn = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
	B = Fn3656(m, sj, si+2116, sk, aB, sl, sm, sn)
	a = m.M
	if B == 0 {
		by = aB
		goto an
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i4 {
		goto bH
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = i5
	if i5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	so = int32(*(*uint8)(unsafe.Add(a, uint32(B)+60)))
	sp = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+60)) = uint8(sp)
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ex
	if so == ex {
		goto d6
	}
	i6 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[33])))
	sr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ss = m.G25
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	if sr == sq {
		goto d7
	}
	i7 = 62585
d8:
	m.Env.PyErr_SetString(m, st, i6+i7)
	a = m.M
	e = l0
	f = l1
	g = b
	h = 397
	i = ex
	j = 0
	goto a
bI:
	Y = 396
	goto d
bJ:
	Y = 400
	goto d
bK:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jA = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jA {
		goto bL
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = jB
	if jB != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jC {
		goto bM
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jD
	if jD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eJ
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jE {
		jF = eJ
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = jE + 1
	sY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jF = sY
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jF
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	jG = 0
	eL = m.Env.PyObject_VectorcallMethod(m, s0, b+48, int32(-2147483646), jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eL
	jH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jH {
		goto bN
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jI
	if jI != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bN:
	if eL != 0 {
		goto ea
	}
	e = l0
	f = l1
	g = b
	h = 402
	i = jG
	j = 0
	goto a
eb:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ez
	jz = 0
	kn = jz
	ko = jz
	kp = q
	kq = q
	goto a2
ec:
	jk = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	eA = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[7])))
	sB = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, sA, eA, sB)
	a = m.M
	if bz == 0 {
		goto ed
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jl {
		P = bz
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jl + 1
	P = bz
bO:
	sF = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[35])))
	sG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(sG)+72))
	if jp == 0 {
		goto ee
	}
	sH = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, P, jo)
	a = m.M
	co = sH
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = co
	cp = 400
	if co == 0 {
		gi = cp
		gj = P
		goto D
	}
	jq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jq {
		goto bP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jr
	if jr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bP:
	bA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bA == 0 {
		Y = cp
		goto d
	}
	sJ = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[36])))
	js = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < js {
		jt = eB
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = js + 1
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[36])))
	jt = sL
eg:
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = jt
	eC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ju = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < ju {
		jv = eC
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = ju + 1
	sM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jv = sM
eh:
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = jv
	cq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	if cq != 0 {
		goto ei
	}
	eD = 0
	Z = l0
	aa = l1
	I = b
	ab = eD
	ac = 399
	ad = eD
	ae = bA
	af = eD
	goto j
u:
	ez = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	if ez != 0 {
		goto eb
	}
	e = l0
	f = l1
	g = b
	h = 405
	i = 0
	j = em
	goto a
dT:
	im = m.Env.PyErr_Occurred(m)
	a = m.M
	if im == 0 {
		goto bQ
	}
	rQ = m.G11
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_GivenExceptionMatches(m, im, rR)
	a = m.M
	if rS != 0 {
		goto ej
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = in
	W = 395
	X = in
	goto e
bQ:
	eo = Fn3452(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eo
	if eo != 0 {
		ci = eo
		goto dV
	}
	W = 395
	X = 0
	goto e
ej:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
dW:
	rW = m.Env.PyObject_GetAttr(m, ci, io)
	a = m.M
	az = rW
	goto dX
dY:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto ek
	}
	r0 = m.G11
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = m.Env.PyErr_GivenExceptionMatches(m, iA, r1)
	a = m.M
	if r2 == 0 {
		goto bI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	iB = Fn3452(m, er)
	a = m.M
	if iB == 0 {
		goto bI
	}
	L = iB
	goto bB
dZ:
	r6 = m.Env.PyObject_GetAttr(m, L, iC)
	a = m.M
	N = r6
	goto d0
d1:
	et = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	bw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iG {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iG + 1
el:
	iH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iH {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iH + 1
em:
	eu = 1
	ev = b + 48
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iI {
		cj = eu
		aA = bw
		ck = ev
		goto al
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iJ
	if iJ != 0 {
		cj = eu
		aA = bw
		ck = ev
		goto al
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cj = eu
	aA = bw
	ck = ev
	goto al
d2:
	iP = 0
	iQ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if iQ < iP {
		l = es
		n = iP
		goto b
	}
	iR = iQ
	goto d3
d6:
	cn = 0
	su = m.G5
	sv = Fn3470(m, B, su, b+48, cn)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(B)+60)) = uint8(cn)
	jc = 397
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == cn {
		l = jc
		n = cn
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jd {
		goto bR
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = je
	if je != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	sw = m.G31
	if C == sw {
		goto bS
	}
	sx = m.G30
	if C == sx {
		goto bS
	}
	sy = m.G5
	if C != sy {
		goto en
	}
bS:
	sz = m.G31
	jh = base.B2i32(C == sz)
eo:
	ji = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ji {
		goto bT
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jj
	if jj != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	if jh != 0 {
		goto ec
	}
	goto u
an:
	i8 = 397
	i9 = m.G1
	Fn3449(m, i9+33096, i8, i9+1025)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ja {
		goto bU
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jb
	if jb != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bU:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	e = l0
	f = l1
	g = b
	h = i8
	i = ey
	j = ey
	goto a
bG:
	sh = *(*int32)(unsafe.Add(a, uint32(cm)+152))
	iZ = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, cm, 0)
	a = m.M
	if iZ != 0 {
		aB = iZ
		goto d4
	}
	i0 = m.G5
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < i1 {
		by = i0
		goto an
	}
	i2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1 + 1
	by = i2
	goto an
d7:
	i7 = 62613
	goto d8
en:
	jf = 0
	jg = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if jf <= jg {
		jh = jg
		goto eo
	}
	e = l0
	f = l1
	g = b
	h = jc
	i = jf
	j = C
	goto a
ed:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto ep
	}
	sC = m.G11
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, jm, sD)
	a = m.M
	if sE == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	jn = Fn3452(m, eA)
	a = m.M
	if jn == 0 {
		goto bJ
	}
	P = jn
	goto bO
ee:
	sI = m.Env.PyObject_GetAttr(m, P, jo)
	a = m.M
	co = sI
	goto ef
ei:
	*(*int32)(unsafe.Add(a, uint32(cq)+20)) = bA
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = co
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == eE {
		l = cp
		n = eE
		goto b
	}
	eF = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[5])))
	sP = m.G30
	sQ = m.Env.PyDict_SetItem(m, D, sO, sP)
	a = m.M
	if sQ < eF {
		e = l0
		f = l1
		g = b
		h = cp
		i = eF
		j = D
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	sR = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(sR)+64))
	if jx == 0 {
		goto eq
	}
	sS = m.G1
	sT = m.Env.Py_EnterRecursiveCall(m, sS+19531)
	a = m.M
	if sT != 0 {
		goto ao
	}
	eH = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, eG, jw, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH == 0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	eJ = eH
	goto bK
eq:
	eI = m.Env.PyObject_Call(m, eG, jw, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eI
	if eI != 0 {
		eJ = eI
		goto bK
	}
	e = l0
	f = l1
	g = b
	h = 399
	i = eF
	j = D
	goto a
ao:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jy
	e = l0
	f = l1
	g = b
	h = 399
	i = jy
	j = D
	goto a
er:
	sU = m.Env.PyErr_Occurred(m)
	a = m.M
	if sU != 0 {
		goto ao
	}
	sV = m.G1
	sW = m.G12
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	m.Env.PyErr_SetString(m, sX, sV+56327)
	a = m.M
	goto ao
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eL
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jJ
	jK = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	eM = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[37])))
	s2 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, s1, eM, s2)
	a = m.M
	if cr == jJ {
		goto es
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jL {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jL + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
eu:
	aU = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aU != 0 {
		goto ev
	}
	Y = 403
	goto d
es:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM == 0 {
		goto bV
	}
	s3 = m.G11
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_GivenExceptionMatches(m, jM, s4)
	a = m.M
	if s5 != 0 {
		goto ew
	}
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jN
	W = 403
	X = jN
	goto e
bV:
	jO = Fn3452(m, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jO
	if jO != 0 {
		goto eu
	}
	W = 403
	X = 0
	goto e
ew:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
ev:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jP = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < jP {
		jQ = eN
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = jP + 1
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jQ = s6
ex:
	s7 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(s7))) = jQ
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	s8 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	s9 = m.G43
	if s8 == s9 {
		goto ey
	}
	am = 0
	cs = -2147483647
	ct = h6
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	ta = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = Fn3439(m, ta, ct, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	if am == 0 {
		goto aq
	}
	jV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jV {
		goto aq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jW
	if jW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aq:
	jX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jX {
		goto bW
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jY
	if jY != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bW:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jZ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jZ {
		goto bX
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = j0
	if j0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bX:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j1
	if eT != 0 {
		goto ez
	}
	W = 403
	X = j1
	goto e
ey:
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jR {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jR + 1
eA:
	jS = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jS {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jS + 1
eB:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eP
	eR = 2
	eS = b + 48
	jT = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jT {
		am = bB
		cs = eR
		ct = eS
		goto ap
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jU
	if jU != 0 {
		am = bB
		cs = eR
		ct = eS
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	am = bB
	cs = eR
	ct = eS
	goto ap
ez:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eT
	if cu == 0 {
		as = l0
		aM = b
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j2 {
		as = l0
		aM = b
		goto g
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = j3
	if j3 != 0 {
		as = l0
		aM = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	as = l0
	aM = b
	goto g
bb:
	goto dR
c7:
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 == 0 {
		goto bY
	}
	te = m.G11
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, j9, tf)
	a = m.M
	if tg != 0 {
		goto eC
	}
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ka
	e = l0
	f = l1
	g = b
	h = cg
	i = ka
	j = Q
	goto a
bY:
	kb = Fn3452(m, eX)
	a = m.M
	if kb != 0 {
		R = kb
		goto bc
	}
	kc = 0
	cw = kc
	cx = kc
	cy = Q
	goto ad
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
c8:
	tk = m.Env.PyObject_GetAttr(m, R, kd)
	a = m.M
	aC = tk
	goto c9
da:
	kf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kf {
		goto bZ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kg
	if kg != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bZ:
	kh = 0
	ki = Fn3669(m, Q, aC)
	a = m.M
	if ki < kh {
		cw = kh
		cx = aC
		cy = Q
		goto ad
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kj {
		goto b0
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kk
	if kk != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b0:
	kl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kl {
		goto b1
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = km
	if km != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b1:
	if ki == 0 {
		al = eV
		goto a7
	}
	tl = *(*int32)(unsafe.Add(a, uint32(c)+68))
	tm = m.Env.PySet_Add(m, ay, tl)
	a = m.M
	if tm == 0 {
		al = eV
		goto a7
	}
	goto bb
b2:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dk == 0 {
		goto ar
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oo {
		goto ar
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = op
	if op != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ar:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oq
	if bW == oq {
		goto as
	}
	or = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < or {
		goto as
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = os
	if os != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
as:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dl == 0 {
		goto at
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ot {
		goto at
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ou
	if ou != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
at:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	vw = m.G70
	if ow == ov {
		b0 = l1
		ap = bd
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ow)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(vw)))
	if aG == ao {
		goto au
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(vx)+84))
	if ox&67108864 == 0 {
		goto eD
	}
	vy = Fn3646(m, aG, ao)
	a = m.M
	f6 = vy
b3:
	if f6 == 0 {
		b0 = l1
		ap = bd
		goto p
	}
au:
	oC = m.G1
	Fn3449(m, oC+40006, bd, oC+1025)
	a = m.M
	Fn3647(m, l1, b+100, b+104, b+96)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oD = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < oD {
		oE = f7
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = oD + 1
	vG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oE = vG
eE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oE
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	oF = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < oF {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = oF + 1
eF:
	eZ = 1
	E = f8
	cz = 0
	goto a3
k:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dj == 0 {
		goto av
	}
	oj = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oj {
		goto av
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = ok
	if ok != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
av:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ol
	if T == ol {
		goto aw
	}
	om = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < om {
		goto aw
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = on
	if on != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	bd = bc
	bW = bb
	goto b2
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oi
	bb = of
	T = og
	bc = oh
	goto k
b5:
	of = oc
	og = od
	oh = oe
	oi = 0
	goto b4
l:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ob
	bb = a9
	T = ob
	bc = ba
	goto k
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f2
	bd = f1
	bW = 0
	goto b2
b6:
	f1 = oa
	f2 = 0
	goto ax
b7:
	vs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	vt = m.G43
	if vs == vt {
		goto eG
	}
	df = -2147483647
	dg = b + 52
	aF = an
ay:
	vu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vv
	fZ = Fn3439(m, aF, dg, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fZ
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dh == 0 {
		goto az
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < n2 {
		goto az
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = n3
	if n3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < n4 {
		goto b8
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = n5
	if n5 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if fZ != 0 {
		goto eH
	}
	k = 439
	goto c
cY:
	if 9 < bD {
		goto eI
	}
	e0 = m.Env.PyLong_FromSsize_t(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e0
	if e0 != 0 {
		goto eJ
	}
	k = 407
	goto c
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fy = 442
	ur = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mm = *(*int32)(unsafe.Add(a, uint32(ur)+8))
	if mm == -1 {
		k = fy
		goto c
	}
	cV = Fn3691(m, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	if cV == 0 {
		k = fy
		goto c
	}
	mn = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = us
	ut = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ut
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	uu = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	mo = 0
	bI = Fn3692(m, b+48, 3, uu+50, mo)
	a = m.M
	if bI == mo {
		k = fy
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mp = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < mp {
		goto b9
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = mq
	if mq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
b9:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	uv = m.G67
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	a2 = Fn3439(m, uw, b+40, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a2
	Fn3405(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	mr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mr {
		goto ca
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ms
	if ms != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ca:
	if a2 == 0 {
		goto aA
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fA
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[40])))
	bJ = Fn3434(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	mt = 443
	if bJ == fA {
		k = mt
		goto c
	}
	uz = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	uA = m.G43
	if uz != uA {
		bL = fA
		cX = b + 40
		cY = -2147483646
		goto aB
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mu {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = mu + 1
eK:
	mv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mv {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mv + 1
eL:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fB
	fD = 3
	fE = b + 36
	mw = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < mw {
		bL = bK
		cX = fE
		cY = fD
		goto aB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = mx
	if mx != 0 {
		bL = bK
		cX = fE
		cY = fD
		goto aB
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
	bL = bK
	cX = fE
	cY = fD
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	uB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uB
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bM = Fn3439(m, uE, cX, cY)
	a = m.M
	Fn3405(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	my = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < my {
		goto cb
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mz
	if mz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
cb:
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mA
	if bM == mA {
		k = mt
		goto c
	}
	mB = 0
	Fn3484(m, a2, mB, mB, bM)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mC {
		goto cc
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mD
	if mD != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mE {
		goto aA
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mF
	if mF != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aA:
	k = 441
	goto c
eJ:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e0
	if cA == 0 {
		goto aC
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kr {
		goto aC
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ks
	if ks != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aC:
	e1 = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e1
	if e1 == 0 {
		k = 408
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e1
	if cB == 0 {
		goto aD
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kt {
		goto aD
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ku
	if ku != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kv = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < kv {
		kw = e2
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = kv + 1
	tn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kw = tn
eM:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kw
	if cC == 0 {
		goto aE
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kx {
		goto aE
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ky
	if ky != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aE:
	to = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	e3 = to
eN:
	aD = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aD == 0 {
		goto eO
	}
	tp = m.G5
	if aD != tp {
		goto eP
	}
eO:
	kz = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if kz != 0 {
		e3 = kz
		goto eN
	}
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e4
	kC = e4
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kC
	aV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		kE = e6
		goto eR
	}
	kD = e6 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kD
	kE = kD
eR:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	tr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if tr < 1 {
		ft = aV
		fu = kE
		l8 = kF
		goto cd
	}
	kG = 0
	kH = aV
	e7 = kF
	e8 = kG
	kI = kG
eS:
	ts = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(ts+e8)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kJ {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kJ + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	s = m.Env.PyObject_GetIter(m, cD)
	a = m.M
	if s == 0 {
		goto eU
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kK = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kK {
		goto ce
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = kL
	if kL != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
ce:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kM
	tt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+112))
	cE = m.T0[tu].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if cE == kM {
		goto eV
	}
	aW = m.Env.PySequence_List(m, s)
	a = m.M
	if aW != 0 {
		goto eW
	}
	oc = cE
	od = s
	oe = 411
	goto b5
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	kA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kA {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kA + 1
eX:
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e5
	kB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kB {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = kB + 1
eY:
	tq = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	kC = tq
	goto eQ
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l8
	if 1073741823 < fu {
		goto cf
	}
	l9 = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = l9
	if l9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cf:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ma
	cS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cS == ma {
		goto aF
	}
	mb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mb {
		goto aF
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mc
	if mc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aF:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = md
	cT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cT == md {
		goto aG
	}
	me = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < me {
		goto aG
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mf
	if mf != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
aG:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mg
	cU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cU == mg {
		goto aH
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mh {
		goto aH
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mi
	if mi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fv
	mj = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	fw = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[37])))
	un = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, um, fw, un)
	a = m.M
	if bH == fv {
		goto eZ
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mk {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = mk + 1
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	an = bH
	goto b7
e1:
	ul = *(*int32)(unsafe.Add(a, uint32(cR)))
	ft = cR
	fu = ul
	l8 = 0
	goto cd
cg:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lx = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < lx {
		goto ch
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = ly
	if ly != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ch:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lw
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lz
	if cN == lz {
		goto aI
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lA {
		goto aI
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lB
	if lB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aI:
	t4 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	lC = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[22])))
	if bF == lC {
		goto e2
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	t5 = m.G36
	if lD != t5 {
		goto e3
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	fo = t6 & 1
ci:
	if fo == 0 {
		goto aJ
	}
e2:
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lG = m.Env.PyObject_Size(m, t9)
	a = m.M
	if lG != -1 {
		goto e4
	}
	a9 = 0
	ba = 417
	goto l
e5:
	lu = 0
	lv = m.Env.PyObject_Call(m, fm, cK, lu)
	a = m.M
	if lv != 0 {
		lw = lv
		goto cg
	}
	a9 = lu
	ba = 413
	goto l
v:
	bb = cL
	T = 0
	bc = cM
	goto k
eW:
	kW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kW {
		goto cj
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kX
	if kX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cj:
	bE = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if 0 < bE {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE + 1
	kY = m.G1
	if bE != 0 {
		goto e7
	}
	kZ = 125401
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kY + kZ
	tB = m.G25
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_Format(m, tC, kY+60307, b+16)
	a = m.M
	bb = cE
	T = 0
	bc = 411
	goto k
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	cL = 0
	cM = 411
	goto v
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e7
	kN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kN {
		goto ck
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kO
	if kO != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ck:
	fa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	if kP == 0 {
		goto r
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	if kQ == 0 {
		goto r
	}
	fb = 0
	tv = m.G22
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = Fn3485(m, kQ, tw)
	a = m.M
	if tx == fb {
		bb = fb
		T = fb
		bc = 411
		goto k
	}
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+88))
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(fa)+88)) = kR
	if cF == kR {
		goto r
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kS {
		goto r
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kT
	if kT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
r:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = kU
	kV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kV + 30796
	ty = m.G25
	tz = *(*int32)(unsafe.Add(a, uint32(ty)))
	tA = m.Env.PyErr_Format(m, tz, kV+60307, b)
	a = m.M
	cL = kU
	cM = 411
	goto v
e6:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bE + -1
	tE = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	tF = *(*int32)(unsafe.Add(a, uint32(tE+bE<<2+-4)))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cE
	if cG == 0 {
		goto aK
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < k0 {
		goto aK
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = k1
	if k1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aK:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	k2 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < k2 {
		goto cl
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = k3
	if k3 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
cl:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = tF
	if cH == 0 {
		goto aL
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k4 {
		goto aL
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k5
	if k5 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aL:
	cI = 412
	aX = 0
	tG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fd = Fn3640(m, tG, aX, aX)
	a = m.M
	if fd == aX {
		a9 = aX
		ba = cI
		goto l
	}
	cJ = m.Env.PyList_New(m, int32(2))
	a = m.M
	if cJ == 0 {
		oc = aX
		od = fd
		oe = cI
		goto b5
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	*(*int32)(unsafe.Add(a, uint32(k6))) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k7 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < k7 {
		k8 = fe
		k9 = k6
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = k7 + 1
	tH = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	tI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k8 = tI
	k9 = tH
e9:
	*(*int32)(unsafe.Add(a, uint32(k9)+4)) = k8
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	la = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+56))
	if lc == 0 {
		goto fa
	}
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+4))
	if ld != 0 {
		goto fb
	}
fa:
	tJ = *(*int32)(unsafe.Add(a, uint32(lb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = tJ
	tK = m.G1
	tL = m.G10
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	tN = m.Env.PyErr_Format(m, tM, tK+82676, b+32)
	a = m.M
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = le
	cL = le
	cM = 412
	goto v
e7:
	kZ = 30796
	goto e8
fb:
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[42])))
	aY = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, la, tP)
	a = m.M
	if aY == 0 {
		a9 = aX
		ba = cI
		goto l
	}
	lf = 0
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	tR = m.Env.PyList_Extend(m, tQ, aY)
	a = m.M
	if !(lf <= tR) {
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = aY
		bb = lf
		T = 0
		bc = cI
		goto k
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lg {
		goto cm
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh
	if lh != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cm:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ff = m.Env.PyList_AsTuple(m, tS)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	li = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ff
	if ff == 0 {
		oa = 412
		goto b6
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ff
	lk = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < lk {
		goto co
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = ll
	if ll != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
co:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lm
	fi = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fi
	if fi == 0 {
		f1 = 413
		f2 = lm
		goto ax
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ln = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ln {
		fk = fi
		lo = fj
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = ln + 1
	tT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fk = tU
	lo = tT
fc:
	*(*int32)(unsafe.Add(a, uint32(fk)+16)) = lo
	fl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	lp = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lp {
		cK = fk
		lq = fl
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lp + 1
	tV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = tW
	lq = tV
fd:
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = lq
	fm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	tX = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(tX)+64))
	if lr == 0 {
		goto e5
	}
	tY = m.G1
	tZ = m.Env.Py_EnterRecursiveCall(m, tY+19531)
	a = m.M
	if tZ != 0 {
		goto cp
	}
	ls = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, fm, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ls != 0 {
		lw = ls
		goto cg
	}
	t0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if t0 != 0 {
		goto cp
	}
	t1 = m.G1
	t2 = m.G12
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)))
	m.Env.PyErr_SetString(m, t3, t1+56327)
	a = m.M
cp:
	lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lt
	cL = lt
	cM = 413
	goto v
aJ:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lT {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = lT + 1
fe:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ue
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	lU = m.Env.PyObject_VectorcallMethod(m, ug, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lV {
		a1 = lU
		goto ff
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lW
	if lW != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
fg:
	uh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a1 = uh
ff:
	lX = 420
	fr = 0
	if a1 == fr {
		a9 = fr
		ba = lX
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lY = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if lY <= cQ {
		goto cq
	}
	if cQ <= lY>>1 {
		goto cq
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lZ {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = lZ + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cQ + 1
	ui = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	*(*int32)(unsafe.Add(a, uint32(ui+cQ<<2))) = a1
fi:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < l4 {
		goto cr
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = l5
	if l5 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cr:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l6
	l7 = kI + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	uk = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if l7 < uk {
		kH = cR
		e7 = l6
		e8 = e8 + 4
		kI = l7
		goto eS
	}
	goto e1
e3:
	t7 = m.G35
	if lD == t7 {
		vR = *(*float64)(unsafe.Add(a, uint32(bF)+8))
		fo = base.F64_eq(vR, float64(0))
		goto ci
	}
	lE = 0
	t8 = m.Env.PyObject_RichCompare(m, bF, lC, int32(2))
	a = m.M
	lF = Fn3435(m, t8)
	a = m.M
	if lE <= lF {
		fo = lF
		goto ci
	}
	a9 = lE
	ba = 417
	goto l
e4:
	if lG < 2 {
		goto aJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cO
	lH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lH {
		lI = cO
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = lH + 1
	ua = *(*int32)(unsafe.Add(a, uint32(b)+104))
	lI = ua
fj:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lI
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[43])))
	aZ = m.Env.PyObject_VectorcallMethod(m, uc, b+48, int32(-2147483647), fp)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cP == fp {
		goto aM
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lJ {
		goto aM
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lK
	if lK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aM:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lL
	lM = 418
	if aZ == lL {
		oa = lM
		goto b6
	}
	lN = 0
	lO = Fn3640(m, aZ, 1, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lO
	if lO == lN {
		f1 = lM
		f2 = aZ
		goto ax
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lP {
		goto cs
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lQ
	if lQ != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ud
	lR = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lR {
		goto ct
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = lS
	if lS != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aJ
cq:
	l3 = 0
	uj = m.Env.PyList_Append(m, bG, a1)
	a = m.M
	if uj == -1 {
		of = fr
		og = l3
		oh = lX
		oi = l3
		goto b4
	}
	goto fi
eZ:
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml == 0 {
		goto cu
	}
	uo = m.G11
	up = *(*int32)(unsafe.Add(a, uint32(uo)))
	uq = m.Env.PyErr_GivenExceptionMatches(m, ml, up)
	a = m.M
	if uq != 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	k = 439
	goto c
cu:
	fx = Fn3452(m, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx
	if fx != 0 {
		an = fx
		goto b7
	}
	k = 439
	goto c
fk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
c0:
	mT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mT {
		goto cv
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mU
	if mU != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	uP = m.G67
	fK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(uP)))
	if c0 == c1 {
		goto aN
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c0)+172))
	if fL != 0 {
		goto fl
	}
	fM = c0
fm:
	if fM == 0 {
		goto fn
	}
	mV = *(*int32)(unsafe.Add(a, uint32(fM)+128))
	if mV != c1 {
		fM = mV
		goto fm
	}
aN:
	uS = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[44])))
	m0 = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if m0 == 0 {
		goto fo
	}
	uT = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, fK, mZ)
	a = m.M
	t = uT
fp:
	bP = 429
	c2 = 0
	if t != 0 {
		goto fq
	}
	m1 = 0
	F = c2
	aH = bP
	G = m1
	H = m1
	goto i
c3:
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = uK
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = E
	uL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = uM
	uN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uO
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bN + 1
	dI = b
	goto x
fr:
	eZ = 0
	bD = bD + 1
	E = t
	cz = bN
	goto a3
m:
	dm = a6
	dn = a7
	do = 0
	goto t
n:
	nR = m.Env.PyThreadState_Get(m)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	db = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dc == 0 {
		goto cw
	}
	vq = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	if vq == a5 {
		goto cw
	}
	vr = m.Env.PyException_SetTraceback(m, dc, a5)
	a = m.M
cw:
	dd = *(*int32)(unsafe.Add(a, uint32(nR)+88))
	*(*int32)(unsafe.Add(a, uint32(nR)+88)) = dc
	if dd == 0 {
		goto aO
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nS {
		goto aO
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nT
	if nT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aO:
	if db == 0 {
		goto aP
	}
	nU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nU {
		goto aP
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nV
	if nV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aP:
	if a5 == 0 {
		goto aQ
	}
	nW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < nW {
		goto aQ
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nX
	if nX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aQ:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = de
	a6 = 437
	a7 = de
	goto m
fn:
	uR = m.G14
	if c1 != uR {
		goto n
	}
	goto aN
fl:
	mW = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if mW < 1 {
		goto n
	}
	fN = fL + 16
	mX = mW
fs:
	uQ = *(*int32)(unsafe.Add(a, uint32(fN)))
	if uQ == c1 {
		goto aN
	}
	mY = mX + -1
	if mY == 0 {
		goto n
	}
	fN = fN + 4
	mX = mY
	goto fs
fo:
	uU = m.Env.PyObject_GetAttr(m, fK, mZ)
	a = m.M
	t = uU
	goto fp
fq:
	m2 = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	fO = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[44])))
	uW = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, uV, fO, uW)
	a = m.M
	if bQ == 0 {
		goto ft
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < m3 {
		S = bQ
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m3 + 1
	S = bQ
cx:
	u0 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[45])))
	u1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	m7 = *(*int32)(unsafe.Add(a, uint32(u1)+72))
	if m7 == 0 {
		goto fu
	}
	u2 = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, S, m6)
	a = m.M
	aE = u2
fv:
	if aE == 0 {
		F = c2
		aH = bP
		G = S
		H = t
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < m8 {
		goto cy
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m9
	if m9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cy:
	na = 0
	nb = Fn3669(m, t, aE)
	a = m.M
	if na <= nb {
		goto fw
	}
	F = aE
	aH = bP
	G = na
	H = t
	goto i
fu:
	u3 = m.Env.PyObject_GetAttr(m, S, m6)
	a = m.M
	aE = u3
	goto fv
fx:
	F = c2
	aH = bP
	G = 0
	H = t
	goto i
ft:
	m4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m4 == 0 {
		goto cz
	}
	uX = m.G11
	uY = *(*int32)(unsafe.Add(a, uint32(uX)))
	uZ = m.Env.PyErr_GivenExceptionMatches(m, m4, uY)
	a = m.M
	if uZ != 0 {
		goto fy
	}
	F = c2
	aH = bP
	G = 0
	H = t
	goto i
cz:
	m5 = Fn3452(m, fO)
	a = m.M
	if m5 == 0 {
		goto fx
	}
	S = m5
	goto cx
fy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cz
fw:
	nc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nc {
		goto cA
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nd
	if nd != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cA:
	ne = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ne {
		goto cB
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nf
	if nf != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cB:
	if nb == 0 {
		goto n
	}
	u4 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ng = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[22])))
	if bR == ng {
		goto fz
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	u5 = m.G36
	if nh != u5 {
		goto fA
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	fP = u6 & 1
cC:
	if fP == 0 {
		goto n
	}
fz:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u9 = m.G31
	if bS == u9 {
		goto cD
	}
	va = m.G30
	if bS == va {
		goto cD
	}
	vb = m.G5
	if bS != vb {
		goto fB
	}
cD:
	vc = m.G31
	nm = base.B2i32(bS == vc)
fC:
	if nm == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nn = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if nn <= c4 {
		goto cE
	}
	if c4 <= nn>>1 {
		goto cE
	}
	no = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < no {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = no + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = c4 + 1
	vd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(vd+c4<<2))) = c3
fE:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	vf = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	vg = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[22])))
	c5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if c5 == 0 {
		goto cF
	}
	if c5 <= vf>>1 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = c5 + -1
	fQ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	nr = c5<<2 + -4
	if nr == 0 {
		p = nq
		goto s
	}
	base.MemoryCopy(m, fQ, fQ+4, nr)
	p = nq
s:
	nv = 434
	fS = 0
	if p == fS {
		a6 = nv
		a7 = fS
		goto m
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	nw = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if nw <= c6 {
		goto cG
	}
	if c6 <= nw>>1 {
		goto cG
	}
	nx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nx {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = nx + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c6 + 1
	vn = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(vn+c6<<2))) = p
fG:
	ny = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ny {
		goto cH
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nz
	if nz != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cH:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nA = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < nA {
		goto cI
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = nB
	if nB != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nC = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < nC {
		goto cJ
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = nD
	if nD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nE = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < nE {
		goto cK
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = nF
	if nF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cK:
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nG
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c7 == nG {
		goto aR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nH {
		goto aR
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nI
	if nI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aR:
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c8 = *(*int32)(unsafe.Add(a, uint32(nJ)))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = vp
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nK
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	da = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c8 == nK {
		goto aS
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nL {
		goto aS
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = nM
	if nM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aS:
	if da == 0 {
		goto aT
	}
	nN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nN {
		goto aT
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nO
	if nO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aT:
	if c9 == 0 {
		goto aU
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nP {
		goto aU
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = nQ
	if nQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aU:
	goto fr
cF:
	vh = m.G5
	if np != vh {
		goto fH
	}
	ns = 0
	bU = m.Env.PyLong_FromSsize_t(m, ns)
	a = m.M
	if bU != 0 {
		goto fI
	}
	a6 = 434
	a7 = ns
	goto m
fJ:
	a6 = 433
	a7 = 0
	goto m
cE:
	ve = m.Env.PyList_Append(m, bT, c3)
	a = m.M
	if ve == -1 {
		goto fJ
	}
	goto fE
fK:
	a6 = 431
	a7 = nk
	goto m
fB:
	nk = 0
	nl = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	if nl < nk {
		goto fK
	}
	nm = nl
	goto fC
fL:
	a6 = 430
	a7 = ni
	goto m
fA:
	u7 = m.G35
	if nh == u7 {
		vS = *(*float64)(unsafe.Add(a, uint32(bR)+8))
		fP = base.F64_eq(vS, float64(0))
		goto cC
	}
	ni = 0
	u8 = m.Env.PyObject_RichCompare(m, bR, ng, int32(2))
	a = m.M
	nj = Fn3435(m, u8)
	a = m.M
	if nj < ni {
		goto fL
	}
	fP = nj
	goto cC
fH:
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = np
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	vm = m.Env.PyObject_VectorcallMethod(m, vl, b+48, int32(-2147483646), int32(0))
	a = m.M
	p = vm
	goto s
fI:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	fR = m.Env.PyObject_VectorcallMethod(m, vj, b+48, int32(-2147483646), int32(0))
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nt {
		p = fR
		goto s
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nu
	if nu != 0 {
		p = fR
		goto s
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	p = fR
	goto s
fM:
	F = p
	aH = nv
	G = fS
	H = 0
	goto i
cG:
	vo = m.Env.PyList_Append(m, bV, p)
	a = m.M
	if vo == -1 {
		goto fM
	}
	goto fG
eG:
	fW = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	a8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	nY = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < nY {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = nY + 1
fN:
	nZ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nZ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nZ + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	fX = 2
	fY = b + 48
	n0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < n0 {
		df = fX
		dg = fY
		aF = a8
		goto ay
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = n1
	if n1 != 0 {
		df = fX
		dg = fY
		aF = a8
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	df = fX
	dg = fY
	aF = a8
	goto ay
eH:
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if di == 0 {
		goto aV
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < n6 {
		goto aV
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = n7
	if n7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aV:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n8 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < n8 {
		goto cL
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = n9
	if n9 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fZ
	as = l0
	aM = b
	goto g
eD:
	vz = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+84))
	if -1 < vA {
		goto w
	}
	if -1 < ox {
		goto w
	}
	vB = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if vB&1073741824 == 0 {
		goto w
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if vC&64 == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if f3 == 0 {
		goto fP
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	if oy < 1 {
		b0 = l1
		ap = bd
		goto p
	}
	f4 = f3 + 16
	oz = oy
fQ:
	vD = *(*int32)(unsafe.Add(a, uint32(f4)))
	if vD == ao {
		goto au
	}
	oA = oz + -1
	if oA == 0 {
		b0 = l1
		ap = bd
		goto p
	}
	f4 = f4 + 4
	oz = oA
	goto fQ
w:
	vF = m.Env.PyErr_GivenExceptionMatches(m, aG, ao)
	a = m.M
	f6 = vF
	goto b3
fP:
	f5 = aG
fR:
	if f5 == 0 {
		goto fS
	}
	oB = *(*int32)(unsafe.Add(a, uint32(f5)+128))
	if oB != ao {
		f5 = oB
		goto fR
	}
	goto au
fS:
	vE = m.G14
	f6 = base.B2i32(ao == vE)
	goto b3
cW:
	ga = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < oP {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = oP + 1
fT:
	bX = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if bX != 0 {
		goto fU
	}
	gb = 0
cM:
	bY = ga
	bZ = gb
	oS = U
	goto cX
fU:
	oQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oQ {
		gb = bX
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oQ + 1
	gb = bX
	goto cM
cT:
	gf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < ps {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = ps + 1
fV:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if b1 != 0 {
		goto fW
	}
	gg = 0
cN:
	b2 = gf
	b3 = gg
	pv = V
	goto cU
fW:
	pt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pt {
		gg = b1
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pt + 1
	gg = b1
	goto cN
}
func Fn6286(m *base.Module, l0 int32) int32 {
	a := m.M
	var nI, b, nJ, e2, nK, nL, nM, e3, e4, c4, dI, e5, e6, e7, e8, e9 int32
	var fa, dJ, nN, nO, nP, nQ, dK, fb, dL, fc, nR, fd, dM, nS, fe, nT int32
	var ff, fg, fh, fi, fj, fk, fl, dN, H, cs, fm, fn, dO, nU, nV, bG int32
	var c5, a1, nW, nX, fo, fp, nY, fq, fr, dP, ct, nZ, n0, dQ, c6, dR int32
	var dS, c7, c8, dT, dU, c9, dV, n1, n2, fs, ft, da, n3, db, fu, fv int32
	var n4, fw, fx, dW, dc, fy, n5, fz, fA, dX, dY, fB, fC, fD, fE, fF int32
	var dZ, dd, de, n6, n7, n8, fG, n9, fH, oa, fI, ob, fJ, oc, od, fK int32
	var cu, fL, fM, fN, fO, oe, of, fP, og, oh, d0, oi, fQ, fR, fS, fT int32
	var fU, oj, ok, ol, d1, om, on, oo, op, d2, oq, or, fV, os, ot, ay int32
	var d3, ou, ov, ow, ox, oy, oz, oA, oB, a2, cv, oC, oD, bH, fW, oE int32
	var oF, oG, fX, fY, d4, oH, oI, d5, oJ, am, fZ, f0, df, f1, bI, f2 int32
	var oK, oL, oM, f3, f4, bJ, f5, oN, oO, oP, f6, f7, f8, f9, d6, oQ int32
	var oR, d7, oS, an, ga, gb, dg, gc, bK, gd, oT, oU, oV, ge, gf, bL int32
	var gg, oW, oX, oY, gh, gi, gj, gk, gl, oZ, d8, o0, a3, gm, o1, gn int32
	var bM, gp, o2, o3, o4, gq, gr, gs, gt, gu, o5, d9, o6, a4, gv, o7 int32
	var gw, bN, gx, o8, o9, pa, gy, gz, gA, gB, a5, pb, pc, pd, pe, pf int32
	var pg, ph, gC, bO, bP, pi, pj, pk, pl, pm, pn, ea, gD, bQ, po, pp int32
	var pq, gE, gF, gG, gH, gI, pr, ps, aS, pt, gJ, pu, gK, pv, pw, a6 int32
	var gL, gM, eb, px, py, pz, gN, gO, gP, gQ, pA, ec, pB, a7, pC, gR int32
	var bR, gS, pD, pE, pF, gT, gU, gV, gW, gX, pG, ed, pH, a8, pI, gY int32
	var bS, gZ, pJ, pK, pL, g0, g1, g2, g3, g4, pM, pN, aT, pO, g5, pP int32
	var g6, pQ, pR, a9, g7, g8, ee, pS, pT, pU, g9, ha, hb, hc, ef, pV int32
	var ao, hd, he, dh, hf, bT, hg, pW, pX, pY, hh, hi, bU, hj, pZ, p0 int32
	var p1, hk, hl, hm, hn, ho, eg, p2, ap, hp, hq, di, hr, bV, hs, p3 int32
	var p4, p5, ht, hu, bW, hv, p6, p7, p8, hw, hx, hy, hz, hA, p9, qa int32
	var aq, qb, qc, qd, qe, hB, hC, hD, hE, hF, dj, qf, qg, qh, hG, qi int32
	var ar, hH, hI, dk, hJ, bX, hK, qj, qk, ql, hL, hM, bY, hN, qm, qn int32
	var qo, hO, hP, hQ, hR, qp, qq, bZ, eh, qr, hS, qs, ba, hT, b0, hU int32
	var hV, hW, hX, hY, cw, hZ, h0, qt, qu, qv, h1, h2, qw, qx, b1, ei int32
	var qy, qz, h3, qA, bb, h4, b2, h5, h6, h7, h8, h9, dl, ia, ib, qB int32
	var qC, qD, ic, id, ie, qE, qF, cx, ig, qG, qH, b3, ih, ii, ij, ik int32
	var qI, qJ, qK, il, im, J, in, dm, io, qL, qM, qN, ip, iq, qO, qP int32
	var qQ, ir, is, qR, qS, qT, ej, cy, qU, qV, qW, qX, az, qY, qZ, ek int32
	var it, cz, iu, iv, q0, q1, q2, iw, ix, as, iy, iz, q3, q4, q5, iA int32
	var iB, q6, q7, q8, iC, iD, q9, ra, rb, el, cA, rc, rd, re, rf, aA int32
	var rg, rh, em, iE, cB, iF, iG, ri, rj, rk, iH, iI, G, iJ, cC, iK int32
	var rl, rm, rn, iL, iM, ro, rp, rq, iN, iO, rr, rs, rt, iP, iQ, ru int32
	var rv, rw, en, cD, rx, ry, rz, rA, aU, rB, cE, eo, iR, rC, rD, rE int32
	var iS, iT, rF, rG, bc, rH, rI, b4, b5, iU, iV, iW, iX, F, cF, iY int32
	var iZ, i0, dn, j, i1, i2, i3, i4, k, i5, i6, ep, rJ, i, rK, rL int32
	var i7, i8, b6, eq, rM, rN, aB, af, i9, ja, rO, rP, rQ, jb, jc, rR int32
	var rS, rT, er, cG, rU, rV, rW, rX, bd, rY, cH, jd, be, je, jf, jg int32
	var jh, rZ, r0, r1, ji, r2, r3, jj, jk, jl, do, es, r4, r5, bf, aC int32
	var jm, jn, r6, r7, r8, jo, jp, r9, sa, sb, et, cI, sc, sd, se, sf int32
	var bg, sg, cJ, jq, bh, jr, js, jt, ju, sh, si, sj, jv, sk, sl, jw int32
	var jx, jy, ag, eu, jz, sm, sn, so, jA, sp, sq, sr, cK, jB, ss, st int32
	var su, sv, at, sw, sx, ev, jC, cL, sy, sz, sA, jD, sB, sC, jE, jF int32
	var jG, jH, jI, dp, sD, sE, bi, sF, jJ, jK, sG, sH, sI, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, d, cM, ew, sJ, sK, e, dq, dr, sL, jT, sM int32
	var sN, c, ex, aD, jU, jV, sO, sP, sQ, sR, sS, sT, jW, sU, sV, jX int32
	var jY, jZ, j0, ds, ah, j1, j2, sW, sX, sY, j3, j4, sZ, s0, s1, ey int32
	var cN, s2, s3, s4, s5, au, s6, s7, ez, j5, cO, s8, s9, ta, j6, tb int32
	var tc, j7, j8, j9, bj, eA, td, te, av, K, ka, tf, tg, th, ti, eB int32
	var tj, tk, tl, tm, V, kb, kc, tn, to, tp, kd, ke, tq, tr, ts, kf int32
	var kg, tt, tu, tv, kh, ki, tw, tx, ty, eC, cP, tz, tA, tB, tC, aV int32
	var tD, kj, kk, kl, km, kn, ko, kp, bk, kq, kr, ks, kt, tE, tF, tG int32
	var ku, tH, tI, kv, kw, kx, b7, eD, tJ, tK, aE, ai, eE, tL, tM, tN int32
	var tO, W, ky, kz, tP, tQ, tR, kA, kB, tS, tT, tU, kC, kD, tV, tW int32
	var tX, kE, kF, tY, tZ, t0, eF, cQ, t1, t2, t3, t4, aW, t5, kG, kH int32
	var kI, kJ, kK, kL, kM, bl, kN, kO, kP, kQ, t6, t7, t8, kR, t9, ua int32
	var kS, kT, kU, bm, eG, ub, uc, aw, L, kV, ud, ue, uf, ug, eH, uh int32
	var ui, uj, uk, N, kW, kX, ul, um, un, kY, kZ, uo, up, uq, k0, k1 int32
	var ur, us, ut, k2, k3, uu, uv, uw, eI, k4, ux, uy, uz, cR, uA, uB int32
	var uC, uD, aX, uE, k5, k6, k7, k8, k9, la, lb, bn, lc, ld, le, lf int32
	var uF, uG, uH, lg, uI, uJ, lh, li, lj, b8, eJ, uK, uL, aF, aj, eK int32
	var uM, uN, uO, uP, O, lk, ll, uQ, uR, uS, lm, ln, uT, uU, uV, lo int32
	var lp, uW, uX, uY, lq, lr, uZ, u0, u1, eL, ls, u2, u3, u4, cS, u5 int32
	var u6, u7, u8, aY, u9, lt, lu, lv, lw, lx, ly, lz, bo, lA, lB, lC int32
	var lD, va, vb, vc, lE, vd, ve, lF, lG, lH, bp, eM, vf, vg, ax, P int32
	var lI, vh, vi, vj, vk, eN, vl, vm, vn, vo, Q, lJ, lK, vp, vq, vr int32
	var lL, lM, vs, vt, vu, lN, lO, vv, vw, vx, lP, lQ, vy, vz, vA, eO int32
	var lR, vB, vC, vD, cT, vE, vF, vG, vH, aZ, vI, lS, lT, lU, lV, lW int32
	var lX, lY, bq, lZ, l1, l2, l3, vJ, vK, vL, l4, vM, vN, l5, l6, l7 int32
	var dt, eP, vO, vP, br, a0, l8, l9, vQ, vR, vS, cU, vT, vU, vV, vW int32
	var bs, vX, cV, ma, bt, mb, mc, md, me, vY, vZ, v0, mf, v1, v2, mg int32
	var mh, mi, du, eQ, v3, v4, bu, ak, mj, mk, v5, v6, v7, ml, mm, v8 int32
	var v9, wa, mn, mo, wb, wc, wd, eR, mp, we, wf, wg, cW, wh, wi, wj int32
	var wk, bv, wl, cX, mq, bw, mr, ms, mt, mu, wm, wn, wo, mv, wp, wq int32
	var mw, mx, my, mz, wr, ws, bx, cY, wt, mA, wu, wv, ww, mB, mC, mD int32
	var mE, mF, mG, mH, mI, b9, mJ, mK, wx, wy, wz, mL, mM, R, S, T int32
	var U, cZ, mN, mO, mP, mQ, ca, cb, cc, c0, dv, dw, dx, dy, mR, mS int32
	var mT, mU, mV, mW, c1, mX, mY, mZ, eS, aG, aH, aI, aJ, aK, aL, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, aM, aN, aO int32
	var aP, aQ, ne, dz, B, C, D, E, eT, u, v, w, x, y, z, A int32
	var nf, eU, eV, eW, ng, c2, c3, r, s, t, nh, l, n, o, p, q int32
	var ni, nj, al, X, Y, I, Z, aa, ab, ac, ad, ae, nk, nl, cd, ce int32
	var cf, cg, ch, ci, cj, ck, nm, nn, cl, cm, cn, co, cp, cq, cr, dA int32
	var dB, dC, dD, dE, dF, dG, no, np, by, bz, bA, bB, bC, bD, bE, bF int32
	var nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, wA, wB, wC, eX, eY int32
	var nB, nC, f, g, h, wD, nD, wE, wF, eZ, nE, dH, wG, nF, nG, wH int32
	var wI, wJ, wK, aR, wL, wM, nH, e0, e1 int32
	var wN, wO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nR, qY, rg, rB, rY, sg, sw, sF, s6, tD, t5, uE, u9, vI, vX, wl
	_ = wt
	nI = m.G0
	b = nI - 256
	m.G0 = b
	nJ = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[47])))
	if e2 == 0 {
		goto bK
	}
	if e2 != l0 {
		goto bL
	}
	e0 = 0
	e1 = b
O:
	m.G0 = e1 + 256
	return e0
bK:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e3 + 1
bM:
	e4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[47]))) = l0
	c4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[48]))) = c4
	dI = 0
	if c4 != 0 {
		goto bN
	}
	f = b
	g = dI
	h = 1
a:
	wD = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[47])))
	if nD == 0 {
		goto bO
	}
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[48])))
	if g^1|base.B2i32(wF == 0) != 0 {
		dH = nD
		goto bP
	}
	eZ = m.G1
	Fn6307(m, eZ+26552, h, eZ+1716)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[47])))
	if nE == 0 {
		aR = f
		goto k
	}
	dH = nE
bP:
	wG = m.G1
	*(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[47]))) = 0
	nF = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nF {
		aR = f
		goto k
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = nG
	if nG != 0 {
		aR = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	aR = f
k:
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[47])))
	if wM != 0 {
		goto bQ
	}
	nH = -1
bR:
	e0 = nH
	e1 = aR
	goto O
bL:
	nK = m.G1
	nL = m.G6
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	m.Env.PyErr_SetString(m, nM, nK+121333)
	a = m.M
	e0 = -1
	e1 = b
	goto O
bN:
	e5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < e5 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = e5 + 1
bS:
	e6 = m.G1
	e7 = m.Env.PyImport_AddModuleRef(m, e6+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[49]))) = e7
	if e7 == 0 {
		f = b
		g = dI
		h = 1
		goto a
	}
	e8 = m.G1
	e9 = m.Env.PyImport_AddModuleRef(m, e8+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[50]))) = e9
	if e9 == 0 {
		f = b
		g = dI
		h = 1
		goto a
	}
	fa = 0
	dJ = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[47])))
	nO = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	nP = m.Env.PyObject_SetAttrString(m, nN, dJ+106005, nO)
	a = m.M
	if !(fa <= nP) {
		f = b
		g = fa
		h = 1
		goto a
	}
	nQ = m.G7
	dK = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if dK&-65536 == 51314688 {
		goto bT
	}
	fb = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dK) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dK)>>(uint(fb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dL + 26557
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dL + 61814
	fc = b + 48
	nR = m.Env.PyOS_snprintf(m, fc, int32(200), dL+92658, b+fb)
	a = m.M
	fd = 1
	dM = 0
	nS = m.Env.PyErr_WarnEx(m, dM, fc, fd)
	a = m.M
	if nS < dM {
		f = b
		g = dM
		h = fd
		goto a
	}
bT:
	fe = 0
	nT = m.G1
	ff = m.Env.PyTuple_New(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[51]))) = ff
	if ff == 0 {
		f = b
		g = fe
		h = 1
		goto a
	}
	fg = 0
	fh = m.G1
	fi = m.Env.PyBytes_FromStringAndSize(m, fh+125401, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[52]))) = fi
	if fi == 0 {
		f = b
		g = fg
		h = 1
		goto a
	}
	fj = 0
	fk = m.G1
	fl = m.Env.PyUnicode_FromStringAndSize(m, fk+125401, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[53]))) = fl
	if fl == 0 {
		f = b
		g = fj
		h = 1
		goto a
	}
	dN = 0
	H = m.Env.PyBytes_FromStringAndSize(m, dN, int32(2495))
	a = m.M
	if H == dN {
		f = b
		g = dN
		h = 1
		goto a
	}
	cs = H + 16
	fm = 0
	fn = fm
	dO = fm
bU:
	nU = m.G1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(nU+383680+dO))))
	bG = fn
	c5 = nV | 65280
	a1 = dO + 1
bV:
	if c5&1 == 0 {
		goto bW
	}
	nW = m.G1
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(nW+383680+a1))))
	*(*uint8)(unsafe.Add(a, uint32(cs+bG))) = uint8(nX)
	fo = 1
	c7 = bG + fo
	c8 = a1 + fo
bX:
	if 2495 <= uint32(c7) {
		goto bY
	}
	if c5&512 == 0 {
		fn = c7
		dO = c8
		goto bU
	}
	bG = c7
	c5 = int32(uint32(c5) >> 1)
	a1 = c8
	goto bV
bY:
	if c8 != 1745 {
		goto bZ
	}
	dT = 0
	dU = dT
	c9 = dT
	dV = dT
b0:
	n1 = m.G1
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(n1+383072+c9))))
	fs = n2 & 1023
	ft = 0
	da = m.Env.PyUnicode_DecodeUTF8(m, cs+dU, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = da
	if da == ft {
		db = da
		goto P
	}
	if uint32(dV) < 32 {
		db = da
		goto P
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	db = n3
P:
	if db != 0 {
		goto b1
	}
	fu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fu {
		goto Q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fv
	if fv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	f = b
	g = 0
	h = 1
	goto a
bW:
	fp = a1 + 2
	nY = m.G1
	fq = nY + 383680 + a1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(fq))))
	dP = fr & 255
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(fq+1))))
	if fr <= -1 {
		goto b2
	}
	dQ = fp
	c6 = ct
	dR = dP
R:
	dS = c6 + 3
	if dS == 0 {
		goto b3
	}
	base.MemoryCopy(m, cs+bG, cs+(bG-(dR+c6))+-3, dS)
b3:
	c7 = dS + bG
	c8 = dQ
	goto bX
b2:
	if !(base.I32_extend8_s(ct) < 0) {
		dQ = fp
		c6 = ct & 31
		dR = ct<<2&384 + dP
		goto R
	}
	nZ = m.G1
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ+383680+a1+2))))
	dQ = a1 + 3
	c6 = n0
	dR = ct<<7&16256 + dP
	goto R
bZ:
	wA = m.G1
	wB = m.G6
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	m.Env.PyErr_SetString(m, wC, wA+90949)
	a = m.M
	eX = 1
	eY = 0
	nB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nB {
		f = b
		g = eY
		h = eX
		goto a
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nC
	if nC != 0 {
		f = b
		g = eY
		h = eX
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = b
	g = eY
	h = eX
	goto a
b4:
	dW = fw
	dc = -52
b5:
	fy = m.G1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(fy+383616+dc+52))))
	fz = n5 & 127
	fA = m.Env.PyBytes_FromStringAndSize(m, cs+dW, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy+961236+dc+800))) = fA
	if fA != 0 {
		goto b6
	}
	dX = 1
	dY = 0
	fB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fB {
		f = b
		g = dY
		h = dX
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fC
	if fC != 0 {
		f = b
		g = dY
		h = dX
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = b
	g = dY
	h = dX
	goto a
b1:
	n4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n4+961236+c9+204))) = db
	fw = dU + fs
	fx = dV + 1
	if fx != 136 {
		dU = fw
		c9 = c9 + 4
		dV = fx
		goto b0
	}
	goto b4
b7:
	fE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fE {
		goto S
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fF
	if fF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	dZ = 204
b8:
	dd = 1
	de = 0
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6+961236+dZ)))
	n8 = m.Env.PyObject_Hash(m, n7)
	a = m.M
	if n8 == -1 {
		f = b
		g = de
		h = dd
		goto a
	}
	fG = dZ + 4
	if fG != 800 {
		dZ = fG
		goto b8
	}
	n9 = m.G1
	fH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[54]))) = fH
	if fH == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	oa = m.G1
	fI = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[55]))) = fI
	if fI == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	ob = m.G1
	fJ = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[56]))) = fJ
	if fJ == 0 {
		f = b
		g = de
		h = dd
		goto a
	}
	oc = m.Env.PyErr_Occurred(m)
	a = m.M
	if oc != 0 {
		goto f
	}
	od = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = od
	fK = 1
	cu = m.Env.PyTuple_Pack(m, fK, b)
	a = m.M
	if cu == 0 {
		goto b9
	}
	fL = m.G1
	fM = Fn6287(m, 0, fL+770672, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[57]))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fN {
		fP = fM
		goto ca
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fO
	if fO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cb:
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[57])))
	fP = of
ca:
	if fP != 0 {
		goto T
	}
b9:
	og = m.Env.PyErr_Occurred(m)
	a = m.M
	if og == 0 {
		goto T
	}
	f = b
	g = fK
	h = 1
	goto a
b6:
	fD = dc + 4
	if fD != 0 {
		dW = dW + fz
		dc = fD
		goto b5
	}
	goto b7
f:
	nA = 1
	f = b
	g = nA
	h = nA
	goto a
T:
	oh = m.Env.PyErr_Occurred(m)
	a = m.M
	if oh != 0 {
		goto f
	}
	d0 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[57])))
	fQ = 0
	fR = Fn6287(m, oi, d0+770760, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[58]))) = fR
	if fR == fQ {
		goto cc
	}
	fS = m.G1
	fT = 0
	fU = Fn6287(m, fT, fS+770780, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[59]))) = fU
	if fU != 0 {
		goto cd
	}
cc:
	oj = m.Env.PyErr_Occurred(m)
	a = m.M
	if oj != 0 {
		goto f
	}
cd:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[60])))
	if ol == 0 {
		goto ce
	}
	d1 = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	on = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[61])))
	oo = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[62])))
	op = m.Env.PyObject_SetAttr(m, om, on, oo)
	a = m.M
	if op < 0 {
		goto f
	}
ce:
	d2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d2 == 0 {
		goto f
	}
	oq = m.G1
	or = m.Env.PyDict_GetItemString(m, d2, oq+26557)
	a = m.M
	if or != 0 {
		goto cf
	}
	fV = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[47])))
	ot = m.Env.PyDict_SetItemString(m, d2, fV+26557, os)
	a = m.M
	if ot < 0 {
		goto f
	}
cf:
	ay = m.G1
	d3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[63]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[64]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65]))) = d3
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[66]))) = ay + 961972
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67]))) = ay + 961896
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[68]))) = ay + 961864
	ou = Fn6288(m)
	a = m.M
	if ou < 0 {
		goto f
	}
	ov = Fn6289(m)
	a = m.M
	if ov < 0 {
		goto f
	}
	ow = Fn6290(m)
	a = m.M
	if ow < 0 {
		goto f
	}
	ox = Fn6291(m)
	a = m.M
	if ox < 0 {
		goto f
	}
	oy = Fn6292(m)
	a = m.M
	if oy < 0 {
		goto f
	}
	oz = Fn6293(m)
	a = m.M
	if oz < 0 {
		goto f
	}
	oA = Fn6294(m)
	a = m.M
	if oA < 0 {
		goto f
	}
	oB = Fn6295(m)
	a = m.M
	if oB < 0 {
		goto f
	}
	a2 = 1
	cv = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[69])))
	bH = Fn6296(m, oD, cv, cv, cv, cv)
	a = m.M
	if bH == 0 {
		f = b
		g = a2
		h = 3
		goto a
	}
	fW = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[48])))
	oF = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[69])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, bH)
	a = m.M
	if 0 <= oG {
		goto cg
	}
	r = bH
	s = 3
	t = cv
c:
	nh = 0
	l = r
	n = s
	o = nh
	p = nh
	q = t
b:
	ni = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ni {
		goto U
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nj
	if nj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	al = 0
	if p == al {
		cd = al
		ce = n
		cf = o
		cg = al
		ch = q
		ci = al
		cj = al
		ck = al
		goto V
	}
	X = n
	Y = o
	I = p
	Z = q
	aa = al
	ab = al
	ac = al
	ad = al
	ae = al
h:
	nk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nk {
		goto W
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nl
	if nl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	cd = ab
	ce = X
	cf = Y
	cg = ad
	ch = Z
	ci = ae
	cj = ac
	ck = aa
V:
	if cf == 0 {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nm {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nn
	if nn != 0 {
		cl = cd
		cm = ce
		cn = cg
		co = ch
		cp = ci
		cq = cj
		cr = ck
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	cl = cd
	cm = ce
	cn = cg
	co = ch
	cp = ci
	cq = cj
	cr = ck
u:
	if co == 0 {
		by = cl
		bz = b
		bA = a2
		bB = cm
		bC = cn
		bD = cp
		bE = cq
		bF = cr
		goto y
	}
	dA = cl
	dB = cm
	dC = cn
	dD = co
	dE = cp
	dF = cq
	dG = cr
ch:
	no = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < no {
		by = dA
		bz = b
		bA = a2
		bB = dB
		bC = dC
		bD = dE
		bE = dF
		bF = dG
		goto y
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = np
	if np != 0 {
		by = dA
		bz = b
		bA = a2
		bB = dB
		bC = dC
		bD = dE
		bE = dF
		bF = dG
		goto y
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	by = dA
	bz = b
	bA = a2
	bB = dB
	bC = dC
	bD = dE
	bE = dF
	bF = dG
y:
	if bF == 0 {
		goto z
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nq {
		goto z
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nr
	if nr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
z:
	if by == 0 {
		goto A
	}
	ns = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ns {
		goto A
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nt
	if nt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
A:
	if bE == 0 {
		goto B
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nu {
		goto B
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nv
	if nv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if bC == 0 {
		goto C
	}
	nw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < nw {
		goto C
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = nx
	if nx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
C:
	if bD == 0 {
		f = bz
		g = bA
		h = bB
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ny {
		f = bz
		g = bA
		h = bB
		goto a
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = nz
	if nz != 0 {
		f = bz
		g = bA
		h = bB
		goto a
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	f = bz
	g = bA
	h = bB
	goto a
cg:
	fX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fX {
		goto X
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fY
	if fY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
X:
	d4 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oI
	d5 = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[72])))
	am = Fn6296(m, oJ, b+48, 2, d5, d5)
	a = m.M
	if am == 0 {
		f = b
		g = a2
		h = 4
		goto a
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[71])))
	df = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[70])))
	bI = Fn6297(m, am, f1)
	a = m.M
	if bI == 0 {
		r = am
		s = df
		t = d5
		goto c
	}
	f2 = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[48])))
	oM = m.Env.PyDict_SetItem(m, oL, f1, bI)
	a = m.M
	if oM < f2 {
		R = am
		S = df
		T = bI
		U = f2
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f3 {
		goto Y
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f4
	if f4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
Y:
	bJ = Fn6297(m, am, f0)
	a = m.M
	if bJ == 0 {
		c2 = am
		c3 = df
		goto o
	}
	f5 = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[48])))
	oP = m.Env.PyDict_SetItem(m, oO, f0, bJ)
	a = m.M
	if oP < f5 {
		R = am
		S = df
		T = bJ
		U = f5
		goto g
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f6 {
		goto Z
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f7
	if f7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
Z:
	f8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	d6 = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oR
	d7 = 0
	oS = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[75])))
	an = Fn6296(m, oS, b+48, 2, d7, d7)
	a = m.M
	if an != 0 {
		goto ci
	}
	f = b
	g = a2
	h = 5
	goto a
o:
	r = c2
	s = c3
	t = 0
	goto c
D:
	ng = 0
	l = eU
	n = eV
	o = eW
	p = ng
	q = ng
	goto b
d:
	nf = 0
	X = u
	Y = v
	I = w
	Z = x
	aa = y
	ab = z
	ac = A
	ad = nf
	ae = nf
	goto h
e:
	eT = 0
	u = B
	v = C
	w = D
	x = E
	y = eT
	z = eT
	A = eT
	goto d
v:
	B = 42
	C = dz
	D = as
	E = 0
	goto e
i:
	ne = 0
	u = aM
	v = aN
	w = aO
	x = aP
	y = aQ
	z = ne
	A = ne
	goto d
ab:
	u = m8
	v = m9
	w = na
	x = nb
	y = nc
	z = nd
	A = 0
	goto d
ac:
	m7 = 0
	X = m0
	Y = m1
	I = m2
	Z = m3
	aa = m4
	ab = m5
	ac = m7
	ad = m6
	ae = m7
	goto h
j:
	m0 = aG
	m1 = aH
	m2 = aI
	m3 = aJ
	m4 = aK
	m5 = 0
	m6 = aL
	goto ac
E:
	m0 = do
	m1 = i
	m2 = j
	m3 = k
	m4 = aC
	m5 = eS
	m6 = bf
	goto ac
ad:
	u = mX
	v = c
	w = d
	x = e
	y = mY
	z = 0
	A = mZ
	goto d
p:
	X = bj
	Y = c
	I = d
	Z = e
	aa = V
	ab = K
	ac = av
	ad = c1
	ae = 0
	goto h
ae:
	mW = 0
	X = mS
	Y = c
	I = d
	Z = e
	aa = mT
	ab = mU
	ac = mW
	ad = mW
	ae = mV
	goto h
w:
	mR = 0
	X = dv
	Y = c
	I = d
	Z = e
	aa = dw
	ab = mR
	ac = mR
	ad = dx
	ae = dy
	goto h
q:
	X = b7
	Y = c
	I = d
	Z = e
	aa = W
	ab = c0
	ac = 0
	ad = ai
	ae = aE
	goto h
l:
	X = bm
	Y = c
	I = d
	Z = e
	aa = N
	ab = aw
	ac = L
	ad = cc
	ae = 0
	goto h
m:
	X = b8
	Y = c
	I = d
	Z = e
	aa = O
	ab = cb
	ac = 0
	ad = aF
	ae = aj
	goto h
n:
	X = bp
	Y = c
	I = d
	Z = e
	aa = Q
	ab = P
	ac = ax
	ad = ca
	ae = 0
	goto h
af:
	mQ = 0
	u = mO
	v = c
	w = d
	x = e
	y = mQ
	z = mP
	A = mQ
	goto d
ag:
	mN = 0
	X = dt
	Y = c
	I = d
	Z = e
	aa = mN
	ab = l8
	ac = mN
	ad = a0
	ae = br
	goto h
r:
	u = du
	v = c
	w = d
	x = e
	y = bu
	z = cZ
	A = ak
	goto d
g:
	l = R
	n = S
	o = 0
	p = T
	q = U
	goto b
ci:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[74])))
	dg = 5
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[73])))
	bK = Fn6297(m, an, gc)
	a = m.M
	if bK == 0 {
		r = an
		s = dg
		t = d7
		goto c
	}
	gd = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[48])))
	oV = m.Env.PyDict_SetItem(m, oU, gc, bK)
	a = m.M
	if oV < gd {
		R = an
		S = dg
		T = bK
		U = gd
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ge {
		goto ah
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gf
	if gf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ah:
	bL = Fn6297(m, an, gb)
	a = m.M
	if bL == 0 {
		c2 = an
		c3 = dg
		goto o
	}
	gg = 0
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[48])))
	oY = m.Env.PyDict_SetItem(m, oX, gb, bL)
	a = m.M
	if oY < gg {
		R = an
		S = dg
		T = bL
		U = gg
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	gj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gj {
		goto aj
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gk
	if gk != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	gl = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oZ
	d8 = 0
	o0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[77])))
	a3 = Fn6296(m, o0, b+48, 1, d8, d8)
	a = m.M
	if a3 == 0 {
		f = b
		g = 1
		h = 6
		goto a
	}
	gm = 6
	o1 = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[76])))
	bM = Fn6297(m, a3, gn)
	a = m.M
	if bM == 0 {
		r = a3
		s = gm
		t = d8
		goto c
	}
	gp = 0
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[48])))
	o4 = m.Env.PyDict_SetItem(m, o3, gn, bM)
	a = m.M
	if o4 < gp {
		R = a3
		S = gm
		T = bM
		U = gp
		goto g
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gq {
		goto ak
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gr
	if gr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ak:
	gs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gs {
		goto al
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gt
	if gt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	gu = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o5
	d9 = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[79])))
	a4 = Fn6296(m, o6, b+48, 1, d9, d9)
	a = m.M
	if a4 == 0 {
		f = b
		g = 1
		h = 7
		goto a
	}
	gv = 7
	o7 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[78])))
	bN = Fn6297(m, a4, gw)
	a = m.M
	if bN == 0 {
		r = a4
		s = gv
		t = d9
		goto c
	}
	gx = 0
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[48])))
	pa = m.Env.PyDict_SetItem(m, o9, gw, bN)
	a = m.M
	if pa < gx {
		R = a4
		S = gv
		T = bN
		U = gx
		goto g
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gy {
		goto am
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gz
	if gz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
am:
	gA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gA {
		goto an
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gB
	if gB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	a5 = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pg
	ph = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[86])))
	gC = 0
	bO = Fn6296(m, ph, b+48, 6, gC, gC)
	a = m.M
	if bO == 0 {
		f = b
		g = 1
		h = 8
		goto a
	}
	bP = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pn
	ea = 0
cj:
	gD = *(*int32)(unsafe.Add(a, uint32(b+48+ea)))
	bQ = Fn6297(m, bO, gD)
	a = m.M
	if bQ == 0 {
		goto ao
	}
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[48])))
	pq = m.Env.PyDict_SetItem(m, pp, gD, bQ)
	a = m.M
	if pq < 0 {
		goto ao
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gE {
		goto ap
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gF
	if gF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ap:
	gG = ea + 4
	if gG != 24 {
		ea = gG
		goto cj
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gH {
		goto aq
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gI
	if gI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aq:
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[69])))
	aS = Fn6298(m, ps)
	a = m.M
	if aS != 0 {
		goto ck
	}
	f = b
	g = 1
	h = 10
	goto a
ar:
	hE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hE {
		goto as
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hF
	if hF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	if hD == 0 {
		goto x
	}
	dj = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[89])))
	hG = 2
	qi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[90])))
	ar = Fn6296(m, qh, b+48, hG, qi, hG)
	a = m.M
	if ar != 0 {
		goto cl
	}
	f = b
	g = 1
	h = 21
	goto a
ao:
	R = bO
	S = 8
	T = bQ
	U = 0
	goto g
ck:
	pt = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[91])))
	pu = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if gK == 0 {
		goto cm
	}
	pv = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, aS, gJ)
	a = m.M
	a6 = pv
cn:
	if a6 != 0 {
		goto co
	}
	r = aS
	s = 10
	t = 0
	goto c
cm:
	pw = m.Env.PyObject_GetAttr(m, aS, gJ)
	a = m.M
	a6 = pw
	goto cn
co:
	gL = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gL {
		goto at
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gM
	if gM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	eb = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[92])))
	pz = m.Env.PyObject_RichCompare(m, a6, py, int32(5))
	a = m.M
	gN = Fn6299(m, pz)
	a = m.M
	if !(eb <= gN) {
		B = 10
		C = eb
		D = a6
		E = 0
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gO {
		goto au
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gP
	if gP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
au:
	if gN == 0 {
		goto cp
	}
	gQ = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	ec = 0
	pB = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[86])))
	a7 = Fn6296(m, pB, b+48, 1, ec, ec)
	a = m.M
	if a7 != 0 {
		goto cq
	}
	f = b
	g = 1
	h = 11
	goto a
s:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[69])))
	aT = Fn6298(m, pN)
	a = m.M
	if aT != 0 {
		goto cr
	}
	f = b
	g = 1
	h = 15
	goto a
av:
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto s
cp:
	gX = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pG
	ed = 0
	pH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[94])))
	a8 = Fn6296(m, pH, b+48, 1, ed, ed)
	a = m.M
	if a8 != 0 {
		goto cs
	}
	f = b
	g = 1
	h = 13
	goto a
cq:
	pC = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[93])))
	bR = Fn6297(m, a7, gR)
	a = m.M
	if bR == 0 {
		B = 11
		C = 0
		D = a7
		E = ec
		goto e
	}
	gS = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[48])))
	pF = m.Env.PyDict_SetItem(m, pE, gR, bR)
	a = m.M
	if !(gS <= pF) {
		R = bR
		S = 11
		T = a7
		U = gS
		goto g
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gT {
		goto aw
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gU
	if gU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aw:
	gV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gV {
		goto s
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gW
	if gW == 0 {
		g4 = a7
		goto av
	}
	goto s
cs:
	pI = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[93])))
	bS = Fn6297(m, a8, gY)
	a = m.M
	if bS == 0 {
		B = 13
		C = 0
		D = a8
		E = ed
		goto e
	}
	gZ = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[48])))
	pL = m.Env.PyDict_SetItem(m, pK, gY, bS)
	a = m.M
	if !(gZ <= pL) {
		R = bS
		S = 13
		T = a8
		U = gZ
		goto g
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g0 {
		goto ax
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g1
	if g1 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ax:
	g2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g2 {
		goto s
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g3
	if g3 != 0 {
		goto s
	}
	g4 = a8
	goto av
cr:
	pO = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[91])))
	pP = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if g6 == 0 {
		goto ct
	}
	pQ = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aT, g5)
	a = m.M
	a9 = pQ
cu:
	if a9 != 0 {
		goto cv
	}
	B = 15
	C = eb
	D = aT
	E = 0
	goto e
ct:
	pR = m.Env.PyObject_GetAttr(m, aT, g5)
	a = m.M
	a9 = pR
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		goto ay
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g8
	if g8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ay:
	ee = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[95])))
	pU = m.Env.PyObject_RichCompare(m, a9, pT, int32(5))
	a = m.M
	g9 = Fn6299(m, pU)
	a = m.M
	if !(ee <= g9) {
		r = a9
		s = 15
		t = ee
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ha {
		goto az
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hb
	if hb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
az:
	if g9 == 0 {
		goto cw
	}
	hc = m.G1
	wN = *(*int64)(unsafe.Add(a, uint32(hc)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wN
	ef = 0
	pV = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[86])))
	ao = Fn6296(m, pV, b+48, 2, ef, ef)
	a = m.M
	if ao != 0 {
		goto cx
	}
	f = b
	g = 1
	h = 16
	goto a
t:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[80])))
	aq = Fn6298(m, qa)
	a = m.M
	if aq != 0 {
		goto cy
	}
	f = b
	g = 1
	h = 20
	goto a
aA:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	goto t
cw:
	ho = m.G1
	wO = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wO
	eg = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[94])))
	ap = Fn6296(m, p2, b+48, 2, eg, eg)
	a = m.M
	if ap != 0 {
		goto cz
	}
	f = b
	g = 1
	h = 18
	goto a
cx:
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[97])))
	dh = 16
	hf = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[96])))
	bT = Fn6297(m, ao, hf)
	a = m.M
	if bT == 0 {
		eU = ao
		eV = dh
		eW = ef
		goto D
	}
	hg = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[48])))
	pY = m.Env.PyDict_SetItem(m, pX, hf, bT)
	a = m.M
	if !(hg <= pY) {
		l = ao
		n = dh
		o = hg
		p = bT
		q = 0
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hh {
		goto aB
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hi
	if hi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aB:
	bU = Fn6297(m, ao, he)
	a = m.M
	if bU == 0 {
		c2 = ao
		c3 = dh
		goto o
	}
	hj = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[48])))
	p1 = m.Env.PyDict_SetItem(m, p0, he, bU)
	a = m.M
	if !(hj <= p1) {
		l = ao
		n = dh
		o = hj
		p = bU
		q = 0
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hk {
		goto aC
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hl
	if hl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aC:
	hm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hm {
		goto t
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hn
	if hn == 0 {
		hA = ao
		goto aA
	}
	goto t
cz:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[97])))
	di = 18
	hr = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[96])))
	bV = Fn6297(m, ap, hr)
	a = m.M
	if bV == 0 {
		eU = ap
		eV = di
		eW = eg
		goto D
	}
	hs = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[48])))
	p5 = m.Env.PyDict_SetItem(m, p4, hr, bV)
	a = m.M
	if !(hs <= p5) {
		l = ap
		n = di
		o = hs
		p = bV
		q = 0
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ht {
		goto aD
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hu
	if hu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aD:
	bW = Fn6297(m, ap, hq)
	a = m.M
	if bW == 0 {
		c2 = ap
		c3 = di
		goto o
	}
	hv = 0
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[48])))
	p8 = m.Env.PyDict_SetItem(m, p7, hq, bW)
	a = m.M
	if !(hv <= p8) {
		l = ap
		n = di
		o = hv
		p = bW
		q = 0
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aE:
	hy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hy {
		goto t
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hz
	if hz != 0 {
		goto t
	}
	hA = ap
	goto aA
cy:
	qb = m.G31
	if aq == qb {
		goto aF
	}
	qc = m.G30
	if aq == qc {
		goto aF
	}
	qd = m.G5
	if aq != qd {
		goto cA
	}
aF:
	qe = m.G31
	hD = base.B2i32(aq == qe)
	goto ar
cA:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if hB <= hC {
		hD = hC
		goto ar
	}
	eU = aq
	eV = 20
	eW = hB
	goto D
x:
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[93])))
	bZ = Fn6298(m, qq)
	a = m.M
	if bZ != 0 {
		goto cB
	}
	f = b
	g = 1
	h = 23
	goto a
cl:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[88])))
	dk = 21
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[87])))
	bX = Fn6297(m, ar, hJ)
	a = m.M
	if bX == 0 {
		r = ar
		s = dk
		t = ee
		goto c
	}
	hK = 0
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[48])))
	ql = m.Env.PyDict_SetItem(m, qk, hJ, bX)
	a = m.M
	if ql < hK {
		R = ar
		S = dk
		T = bX
		U = hK
		goto g
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aG:
	bY = Fn6297(m, ar, hI)
	a = m.M
	if bY == 0 {
		c2 = ar
		c3 = dk
		goto o
	}
	hN = 0
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[48])))
	qo = m.Env.PyDict_SetItem(m, qn, hI, bY)
	a = m.M
	if qo < hN {
		R = ar
		S = dk
		T = bY
		U = hN
		goto g
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hO {
		goto aH
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hP
	if hP != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aH:
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hQ {
		goto x
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hR
	if hR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto x
cB:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eh
	qr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qr
	hS = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qs
	ba = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[99])))
	if ba == eh {
		hY = bZ
		goto cC
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hT + 1
cD:
	b0 = m.Env.PyObject_Vectorcall(m, bZ, b+52, int32(-2147483647), ba)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hU {
		goto aI
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hV
	if hV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aJ:
	if b0 != 0 {
		goto cE
	}
	hY = 0
cC:
	cw = 0
	cd = cw
	ce = 23
	cf = hY
	cg = cw
	ch = eh
	ci = cw
	cj = cw
	ck = cw
	goto V
cE:
	hZ = 0
	h0 = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[48])))
	qu = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[98])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, b0)
	a = m.M
	if !(hZ <= qv) {
		r = b0
		s = 23
		t = hZ
		goto c
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		goto aK
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aK:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[93])))
	b1 = Fn6298(m, qx)
	a = m.M
	if b1 == 0 {
		f = b
		g = 1
		h = 24
		goto a
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ei
	qy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = qy
	qz = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qz
	h3 = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	bb = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[101])))
	if bb == ei {
		h9 = b1
		goto cF
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h4 + 1
cG:
	b2 = m.Env.PyObject_Vectorcall(m, b1, b+48|4, int32(-2147483647), bb)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h5 {
		goto aL
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = h6
	if h6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aL:
	h7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aM:
	if b2 != 0 {
		goto cH
	}
	h9 = 0
cF:
	dl = 0
	cl = dl
	cm = 24
	cn = dl
	co = h9
	cp = ei
	cq = dl
	cr = dl
	goto u
cH:
	ia = 0
	ib = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[48])))
	qC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[100])))
	qD = m.Env.PyDict_SetItem(m, qB, qC, b2)
	a = m.M
	if !(ia <= qD) {
		r = b2
		s = 24
		t = ia
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ic {
		goto aN
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = id
	if id != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aN:
	ie = 25
	qE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[96])))
	cx = Fn6298(m, qF)
	a = m.M
	if cx == 0 {
		f = b
		g = 1
		h = ie
		goto a
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qH
	b3 = Fn6300(m, cx, b+52, -2147483647, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ih {
		goto aO
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ii
	if ii != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aO:
	if b3 == 0 {
		f = b
		g = 1
		h = ie
		goto a
	}
	ij = 0
	ik = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[48])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[102])))
	qK = m.Env.PyDict_SetItem(m, qI, qJ, b3)
	a = m.M
	if !(ij <= qK) {
		r = b3
		s = 25
		t = ij
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < il {
		goto aP
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = im
	if im != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aP:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		f = b
		g = 1
		h = 28
		goto a
	}
	in = 0
	dm = 28
	io = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[103])))
	qM = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[104])))
	qN = m.Env.PyDict_SetItem(m, J, qL, qM)
	a = m.M
	if qN < in {
		r = J
		s = dm
		t = in
		goto c
	}
	ip = 0
	iq = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[105])))
	qP = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[106])))
	qQ = m.Env.PyDict_SetItem(m, J, qO, qP)
	a = m.M
	if qQ < ip {
		r = J
		s = dm
		t = ip
		goto c
	}
	ir = 0
	is = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[107])))
	qS = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[108])))
	qT = m.Env.PyDict_SetItem(m, J, qR, qS)
	a = m.M
	if qT < ir {
		r = J
		s = dm
		t = ir
		goto c
	}
	ej = 0
	cy = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[109])))
	qV = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	qW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[48])))
	qX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[111])))
	az = Fn6301(m, cy+770448, ej, qU, qV, qW, qX)
	a = m.M
	if az == ej {
		r = J
		s = dm
		t = ej
		goto c
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	qZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = ek
	it = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < it {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = it + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = J
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cz + 1
	if cz == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	iu = 0
	iv = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[48])))
	q1 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[109])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, az)
	a = m.M
	if !(iu <= q2) {
		B = 28
		C = iu
		D = az
		E = 0
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aQ:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		f = b
		g = 1
		h = 42
		goto a
	}
	iy = 0
	iz = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[113])))
	q4 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[73])))
	q5 = m.Env.PyDict_SetItem(m, as, q3, q4)
	a = m.M
	if q5 < iy {
		dz = iy
		goto v
	}
	iA = 0
	iB = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[105])))
	q7 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[106])))
	q8 = m.Env.PyDict_SetItem(m, as, q6, q7)
	a = m.M
	if q8 < iA {
		dz = iA
		goto v
	}
	iC = 0
	iD = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[107])))
	ra = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[108])))
	rb = m.Env.PyDict_SetItem(m, as, q9, ra)
	a = m.M
	if rb < iC {
		dz = iC
		goto v
	}
	el = 0
	cA = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[114])))
	rd = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[110])))
	re = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[48])))
	rf = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[115])))
	aA = Fn6301(m, cA+770464, el, rc, rd, re, rf)
	a = m.M
	if aA == el {
		dz = el
		goto v
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	rh = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = em
	iE = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iE {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iE + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = as
	cB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cB {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cB + 1
	if cB == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cB
	if cB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	iF = 0
	iG = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[48])))
	rj = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[114])))
	rk = m.Env.PyDict_SetItem(m, ri, rj, aA)
	a = m.M
	if !(iF <= rk) {
		r = aA
		s = 42
		t = iF
		goto c
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iH {
		goto aR
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iI
	if iI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = b
		g = 1
		h = 51
		goto a
	}
	iJ = 0
	cC = 51
	iK = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[113])))
	rm = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[116])))
	rn = m.Env.PyDict_SetItem(m, G, rl, rm)
	a = m.M
	if rn < iJ {
		r = G
		s = cC
		t = iJ
		goto c
	}
	iL = 0
	iM = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[117])))
	rp = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[118])))
	rq = m.Env.PyDict_SetItem(m, G, ro, rp)
	a = m.M
	if rq < iL {
		r = G
		s = cC
		t = iL
		goto c
	}
	iN = 0
	iO = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[119])))
	rs = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[81])))
	rt = m.Env.PyDict_SetItem(m, G, rr, rs)
	a = m.M
	if rt < iN {
		r = G
		s = cC
		t = iN
		goto c
	}
	iP = 0
	iQ = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[107])))
	rv = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[120])))
	rw = m.Env.PyDict_SetItem(m, G, ru, rv)
	a = m.M
	if rw < iP {
		r = G
		s = cC
		t = iP
		goto c
	}
	en = 0
	cD = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[121])))
	ry = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[110])))
	rz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[48])))
	rA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[122])))
	aU = Fn6301(m, cD+770480, en, rx, ry, rz, rA)
	a = m.M
	if aU == en {
		r = G
		s = cC
		t = en
		goto c
	}
	rB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = G
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cE {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cE + 1
	if cE == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	eo = 0
	iR = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[48])))
	rD = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[121])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, aU)
	a = m.M
	if !(eo <= rE) {
		B = 51
		C = eo
		D = aU
		E = 0
		goto e
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iS {
		goto aS
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iT
	if iT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[83])))
	bc = Fn6298(m, rG)
	a = m.M
	if bc == 0 {
		f = b
		g = 1
		h = 74
		goto a
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[100])))
	b4 = Fn6298(m, rI)
	a = m.M
	if b4 == 0 {
		B = 74
		C = eo
		D = bc
		E = 0
		goto e
	}
	b5 = Fn6302(m, bc, b4)
	a = m.M
	if b5 == 0 {
		R = b4
		S = 74
		T = bc
		U = 0
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iU {
		goto aT
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iV
	if iV != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aT:
	iW = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iW {
		goto aU
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iX
	if iX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		cF = 0
		dA = cF
		dB = 74
		dC = cF
		dD = b5
		dE = cF
		dF = cF
		dG = cF
		goto ch
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iY {
		goto aV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iZ
	if iZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aV:
	i0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = i0 + 1
cK:
	dn = 74
	j = Fn6303(m, F)
	a = m.M
	if j == 0 {
		i1 = 0
		l = F
		n = dn
		o = i1
		p = i1
		q = F
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i2 {
		goto aW
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i3
	if i3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	i4 = 0
	k = Fn6304(m, i4, j)
	a = m.M
	if k == 0 {
		l = F
		n = dn
		o = i4
		p = j
		q = 0
		goto b
	}
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[123])))
	ep = 0
	rJ = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[110])))
	i = Fn6305(m, k, j, i6, i6, ep, rJ, ep)
	a = m.M
	if i == ep {
		R = F
		S = dn
		T = j
		U = k
		goto g
	}
	if j == F {
		goto cL
	}
	rK = m.G1
	rL = m.Env.PyDict_SetItemString(m, i, rK+106098, F)
	a = m.M
	if rL < 0 {
		l = F
		n = dn
		o = i
		p = j
		q = k
		goto b
	}
cL:
	i7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i7 {
		goto aX
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i8
	if i8 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	b6 = 75
	eq = 0
	rM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[85])))
	aB = Fn6298(m, rN)
	a = m.M
	if aB == eq {
		aM = b6
		aN = i
		aO = j
		aP = k
		aQ = eq
		goto i
	}
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		m8 = b6
		m9 = i
		na = j
		nb = k
		nc = eq
		nd = aB
		goto ab
	}
	i9 = 0
	ja = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[124])))
	rP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[125])))
	rQ = m.Env.PyDict_SetItem(m, af, rO, rP)
	a = m.M
	if rQ < i9 {
		u = b6
		v = i
		w = j
		x = k
		y = i9
		z = aB
		A = af
		goto d
	}
	jb = 0
	jc = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[107])))
	rS = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[126])))
	rT = m.Env.PyDict_SetItem(m, af, rR, rS)
	a = m.M
	if rT < jb {
		u = b6
		v = i
		w = j
		x = k
		y = jb
		z = aB
		A = af
		goto d
	}
	er = 0
	cG = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[127])))
	rV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[110])))
	rW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[48])))
	rX = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[128])))
	bd = Fn6301(m, cG+770496, er, rU, rV, rW, rX)
	a = m.M
	if bd == er {
		u = b6
		v = i
		w = j
		x = k
		y = er
		z = aB
		A = af
		goto d
	}
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = af
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cH + 1
	if cH == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cH
	if cH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jd
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	be = Fn6300(m, aB, b+52, -2147483647, jd)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < je {
		goto aY
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jf
	if jf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aY:
	jg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jg {
		goto aZ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jh
	if jh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if be == 0 {
		B = b6
		C = i
		D = j
		E = k
		goto e
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r0 = m.G9
	r1 = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[129])))
	if rZ != r0 {
		goto cM
	}
	r2 = m.Env.PyDict_SetItem(m, i, ji, be)
	a = m.M
	jj = r2
cN:
	if 0 <= jj {
		goto cO
	}
	l = be
	n = 75
	o = i
	p = j
	q = k
	goto b
cM:
	r3 = m.Env.PyObject_SetItem(m, i, ji, be)
	a = m.M
	jj = r3
	goto cN
cO:
	jk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jk {
		goto a0
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jl
	if jl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a0:
	do = 78
	es = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[85])))
	bf = Fn6298(m, r5)
	a = m.M
	if bf == es {
		aM = do
		aN = i
		aO = j
		aP = k
		aQ = es
		goto i
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		aG = do
		aH = i
		aI = j
		aJ = k
		aK = es
		aL = bf
		goto j
	}
	jm = 0
	jn = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[130])))
	r7 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[100])))
	r8 = m.Env.PyDict_SetItem(m, aC, r6, r7)
	a = m.M
	if r8 < jm {
		eS = jm
		goto E
	}
	jo = 0
	jp = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[107])))
	sa = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[126])))
	sb = m.Env.PyDict_SetItem(m, aC, r9, sa)
	a = m.M
	if sb < jo {
		eS = jo
		goto E
	}
	et = 0
	cI = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[127])))
	sd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[110])))
	se = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	sf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[131])))
	bg = Fn6301(m, cI+770512, et, sc, sd, se, sf)
	a = m.M
	if bg == et {
		eS = et
		goto E
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = aC
	cJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ + 1
	if cJ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cJ
	if cJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
J:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = Fn6300(m, bf, b+52, -2147483647, jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	if bh == 0 {
		B = do
		C = i
		D = j
		E = k
		goto e
	}
	sh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	si = m.G9
	sj = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[129])))
	if sh != si {
		goto cP
	}
	sk = m.Env.PyDict_SetItem(m, i, jv, bh)
	a = m.M
	jw = sk
cQ:
	if 0 <= jw {
		goto cR
	}
	l = bh
	n = 78
	o = i
	p = j
	q = k
	goto b
cP:
	sl = m.Env.PyObject_SetItem(m, i, jv, bh)
	a = m.M
	jw = sl
	goto cQ
cR:
	jx = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jx {
		goto a3
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jy
	if jy != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		B = 81
		C = i
		D = j
		E = k
		goto e
	}
	eu = 81
	jz = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[130])))
	sn = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[132])))
	so = m.Env.PyDict_SetItem(m, ag, sm, sn)
	a = m.M
	if so < 0 {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	jA = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[107])))
	sq = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[126])))
	sr = m.Env.PyDict_SetItem(m, ag, sp, sq)
	a = m.M
	if sr < 0 {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	cK = m.G1
	jB = 0
	ss = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[127])))
	st = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	su = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	sv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[133])))
	at = Fn6301(m, cK+770528, jB, ss, st, su, sv)
	a = m.M
	if at == jB {
		l = ag
		n = eu
		o = i
		p = j
		q = k
		goto b
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	sx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(at)+64)) = ev
	jC = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jC + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ag
	cL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL + 1
	if cL == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	sy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	sz = m.G9
	sA = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[129])))
	if sy != sz {
		goto cT
	}
	sB = m.Env.PyDict_SetItem(m, i, jD, at)
	a = m.M
	jE = sB
cU:
	jF = 0
	if jF <= jE {
		goto cV
	}
	aG = 81
	aH = i
	aI = j
	aJ = k
	aK = jF
	aL = at
	goto j
cT:
	sC = m.Env.PyObject_SetItem(m, i, jD, at)
	a = m.M
	jE = sC
	goto cU
cV:
	jG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jG {
		goto a4
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jH
	if jH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a4:
	jI = 74
	dp = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[123])))
	bi = Fn6306(m, k, sE, j, i, dp, dp)
	a = m.M
	if bi == dp {
		aM = jI
		aN = i
		aO = j
		aP = k
		aQ = dp
		goto i
	}
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	jJ = 0
	jK = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[48])))
	sH = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[123])))
	sI = m.Env.PyDict_SetItem(m, sG, sH, bi)
	a = m.M
	if sI < jJ {
		aG = jI
		aH = i
		aI = j
		aJ = k
		aK = jJ
		aL = bi
		goto j
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jL {
		goto a5
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jM
	if jM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a5:
	jN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jN {
		goto a6
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jO
	if jO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a6:
	jP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jP {
		goto a7
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jQ
	if jQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a7:
	jR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jR {
		goto a8
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jS
	if jS != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a8:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = b
		g = 1
		h = 89
		goto a
	}
	cM = 89
	ew = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[70])))
	e = Fn6298(m, sK)
	a = m.M
	if e == 0 {
		dq = 0
		u = cM
		v = dq
		w = d
		x = dq
		y = ew
		z = dq
		A = dq
		goto d
	}
	dr = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[51])))
	jT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[134])))
	sM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[110])))
	sN = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[135])))
	c = Fn6305(m, e, sL, jT, jT, d, sM, sN)
	a = m.M
	if c == 0 {
		ex = 0
		u = cM
		v = ex
		w = d
		x = e
		y = ew
		z = ex
		A = ex
		goto d
	}
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		aM = cM
		aN = c
		aO = d
		aP = e
		aQ = ew
		goto i
	}
	jU = 0
	jV = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[136])))
	sP = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[87])))
	sQ = m.Env.PyDict_SetItem(m, aD, sO, sP)
	a = m.M
	if sQ < jU {
		aG = cM
		aH = c
		aI = d
		aJ = e
		aK = jU
		aL = aD
		goto j
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sS = m.G9
	sT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[137])))
	if sR != sS {
		goto cW
	}
	sU = m.Env.PyDict_SetItem(m, c, jW, aD)
	a = m.M
	jX = sU
cX:
	jY = 0
	if jX < jY {
		aG = cM
		aH = c
		aI = d
		aJ = e
		aK = jY
		aL = aD
		goto j
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jZ {
		goto a9
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j0
	if j0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a9:
	ds = 105
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = ds
		C = c
		D = d
		E = e
		goto e
	}
	j1 = 0
	j2 = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[138])))
	sX = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[139])))
	sY = m.Env.PyDict_SetItem(m, ah, sW, sX)
	a = m.M
	if sY < j1 {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = j1
		aL = ah
		goto j
	}
	j3 = 0
	j4 = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[107])))
	s0 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[126])))
	s1 = m.Env.PyDict_SetItem(m, ah, sZ, s0)
	a = m.M
	if s1 < j3 {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = j3
		aL = ah
		goto j
	}
	ey = 0
	cN = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[140])))
	s3 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[110])))
	s4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[48])))
	s5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[141])))
	au = Fn6301(m, cN+770544, ey, s2, s3, s4, s5)
	a = m.M
	if au == ey {
		aG = ds
		aH = c
		aI = d
		aJ = e
		aK = ey
		aL = ah
		goto j
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	s7 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(au)+64)) = ez
	j5 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < j5 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = j5 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ah
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO + 1
	if cO == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cO
	if cO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
L:
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s9 = m.G9
	ta = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[142])))
	if s8 != s9 {
		goto cZ
	}
	tb = m.Env.PyDict_SetItem(m, c, j6, au)
	a = m.M
	j7 = tb
c0:
	if 0 <= j7 {
		goto c1
	}
	l = au
	n = 105
	o = c
	p = d
	q = e
	goto b
cW:
	sV = m.Env.PyObject_SetItem(m, c, jW, aD)
	a = m.M
	jX = sV
	goto cX
cZ:
	tc = m.Env.PyObject_SetItem(m, c, j6, au)
	a = m.M
	j7 = tc
	goto c0
c1:
	j8 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j8 {
		goto ba
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j9
	if j9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ba:
	bj = 118
	eA = 0
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[71])))
	av = Fn6298(m, te)
	a = m.M
	if av == eA {
		aM = bj
		aN = c
		aO = d
		aP = e
		aQ = eA
		goto i
	}
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		mX = bj
		mY = eA
		mZ = av
		goto ad
	}
	ka = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[143])))
	th = m.G5
	ti = m.Env.PyDict_SetItem(m, K, tg, th)
	a = m.M
	if ti < ka {
		u = bj
		v = c
		w = d
		x = e
		y = ka
		z = K
		A = av
		goto d
	}
	eB = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[144])))
	tl = m.G5
	tm = m.Env.PyDict_SetItem(m, K, tk, tl)
	a = m.M
	if tm < eB {
		u = bj
		v = c
		w = d
		x = e
		y = eB
		z = K
		A = av
		goto d
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		u = bj
		v = c
		w = d
		x = e
		y = eB
		z = K
		A = av
		goto d
	}
	kb = 0
	kc = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[103])))
	to = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[120])))
	tp = m.Env.PyDict_SetItem(m, V, tn, to)
	a = m.M
	if tp < kb {
		c1 = kb
		goto p
	}
	kd = 0
	ke = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[143])))
	tr = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[106])))
	ts = m.Env.PyDict_SetItem(m, V, tq, tr)
	a = m.M
	if ts < kd {
		c1 = kd
		goto p
	}
	kf = 0
	kg = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[144])))
	tu = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[145])))
	tv = m.Env.PyDict_SetItem(m, V, tt, tu)
	a = m.M
	if tv < kf {
		c1 = kf
		goto p
	}
	kh = 0
	ki = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[107])))
	tx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[146])))
	ty = m.Env.PyDict_SetItem(m, V, tw, tx)
	a = m.M
	if ty < kh {
		c1 = kh
		goto p
	}
	eC = 0
	cP = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[147])))
	tA = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[110])))
	tB = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[48])))
	tC = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[148])))
	aV = Fn6301(m, cP+770560, eC, tz, tA, tB, tC)
	a = m.M
	if aV == eC {
		c1 = eC
		goto p
	}
	tD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = K
	kj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kj {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = kj + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = V
	kk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kk + 1
c3:
	kl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kl {
		goto bb
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = km
	if km != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	kn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kn {
		goto bc
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ko
	if ko != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bc:
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	bk = Fn6300(m, av, b+52, -2147483647, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kq {
		goto bd
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kr
	if kr != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bd:
	ks = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ks {
		goto be
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kt
	if kt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	if bk == 0 {
		B = bj
		C = c
		D = d
		E = e
		goto e
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tF = m.G9
	tG = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[149])))
	if tE != tF {
		goto c4
	}
	tH = m.Env.PyDict_SetItem(m, c, ku, bk)
	a = m.M
	kv = tH
c5:
	if 0 <= kv {
		goto c6
	}
	l = bk
	n = 118
	o = c
	p = d
	q = e
	goto b
c4:
	tI = m.Env.PyObject_SetItem(m, c, ku, bk)
	a = m.M
	kv = tI
	goto c5
c6:
	kw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bf:
	b7 = 137
	eD = 0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[84])))
	aE = Fn6298(m, tK)
	a = m.M
	if aE == eD {
		aM = b7
		aN = c
		aO = d
		aP = e
		aQ = eD
		goto i
	}
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		mS = b7
		mT = eD
		mU = 0
		mV = aE
		goto ae
	}
	eE = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[143])))
	tN = m.G5
	tO = m.Env.PyDict_SetItem(m, ai, tM, tN)
	a = m.M
	if tO < eE {
		dv = b7
		dw = eE
		dx = ai
		dy = aE
		goto w
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		dv = b7
		dw = eE
		dx = ai
		dy = aE
		goto w
	}
	ky = 0
	kz = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[113])))
	tQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[116])))
	tR = m.Env.PyDict_SetItem(m, W, tP, tQ)
	a = m.M
	if tR < ky {
		c0 = ky
		goto q
	}
	kA = 0
	kB = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[143])))
	tT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[106])))
	tU = m.Env.PyDict_SetItem(m, W, tS, tT)
	a = m.M
	if tU < kA {
		c0 = kA
		goto q
	}
	kC = 0
	kD = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[117])))
	tW = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[150])))
	tX = m.Env.PyDict_SetItem(m, W, tV, tW)
	a = m.M
	if tX < kC {
		c0 = kC
		goto q
	}
	kE = 0
	kF = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[107])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[146])))
	t0 = m.Env.PyDict_SetItem(m, W, tY, tZ)
	a = m.M
	if t0 < kE {
		c0 = kE
		goto q
	}
	eF = 0
	cQ = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[151])))
	t2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[110])))
	t3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[48])))
	t4 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[152])))
	aW = Fn6301(m, cQ+770576, eF, t1, t2, t3, t4)
	a = m.M
	if aW == eF {
		c0 = eF
		goto q
	}
	t5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = ai
	kG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kG {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = kG + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = W
	kH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kH + 1
c8:
	kI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kI {
		goto bg
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kJ
	if kJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bg:
	kK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kK {
		goto bh
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kL
	if kL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	bl = Fn6300(m, aE, b+52, -2147483647, kM)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kN {
		goto bi
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kO
	if kO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bi:
	kP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kP {
		goto bj
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kQ
	if kQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bj:
	if bl == 0 {
		B = b7
		C = c
		D = d
		E = e
		goto e
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t7 = m.G9
	t8 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[153])))
	if t6 != t7 {
		goto c9
	}
	t9 = m.Env.PyDict_SetItem(m, c, kR, bl)
	a = m.M
	kS = t9
da:
	if 0 <= kS {
		goto db
	}
	l = bl
	n = 137
	o = c
	p = d
	q = e
	goto b
c9:
	ua = m.Env.PyObject_SetItem(m, c, kR, bl)
	a = m.M
	kS = ua
	goto da
db:
	kT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kT {
		goto bk
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kU
	if kU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bk:
	bm = 160
	eG = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[85])))
	aw = Fn6298(m, uc)
	a = m.M
	if aw == eG {
		aM = bm
		aN = c
		aO = d
		aP = e
		aQ = eG
		goto i
	}
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		m8 = bm
		m9 = c
		na = d
		nb = e
		nc = eG
		nd = aw
		goto ab
	}
	kV = 0
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[143])))
	uf = m.G5
	ug = m.Env.PyDict_SetItem(m, L, ue, uf)
	a = m.M
	if ug < kV {
		u = bm
		v = c
		w = d
		x = e
		y = kV
		z = aw
		A = L
		goto d
	}
	eH = 0
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[154])))
	uj = m.G61
	uk = m.Env.PyDict_SetItem(m, L, ui, uj)
	a = m.M
	if uk < eH {
		u = bm
		v = c
		w = d
		x = e
		y = eH
		z = aw
		A = L
		goto d
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		u = bm
		v = c
		w = d
		x = e
		y = eH
		z = aw
		A = L
		goto d
	}
	kW = 0
	kX = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[113])))
	um = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[155])))
	un = m.Env.PyDict_SetItem(m, N, ul, um)
	a = m.M
	if un < kW {
		cc = kW
		goto l
	}
	kY = 0
	kZ = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[143])))
	up = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[106])))
	uq = m.Env.PyDict_SetItem(m, N, uo, up)
	a = m.M
	if uq < kY {
		cc = kY
		goto l
	}
	k0 = 0
	k1 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[154])))
	us = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[156])))
	ut = m.Env.PyDict_SetItem(m, N, ur, us)
	a = m.M
	if ut < k0 {
		cc = k0
		goto l
	}
	k2 = 0
	k3 = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[117])))
	uv = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[106])))
	uw = m.Env.PyDict_SetItem(m, N, uu, uv)
	a = m.M
	if uw < k2 {
		cc = k2
		goto l
	}
	eI = 0
	k4 = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[107])))
	uy = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[81])))
	uz = m.Env.PyDict_SetItem(m, N, ux, uy)
	a = m.M
	if uz < eI {
		cc = eI
		goto l
	}
	cR = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[157])))
	uB = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[110])))
	uC = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[48])))
	uD = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[158])))
	aX = Fn6301(m, cR+770592, 8, uA, uB, uC, uD)
	a = m.M
	if aX == 0 {
		cc = eI
		goto l
	}
	uE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+68)) = L
	k5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k5 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = k5 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = N
	k6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k6 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = k6 + 1
dd:
	k7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < k7 {
		goto bl
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k8
	if k8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	k9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k9 {
		goto bm
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = la
	if la != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	bn = Fn6300(m, aw, b+52, -2147483647, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lc {
		goto bn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ld
	if ld != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bn:
	le = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bo:
	if bn == 0 {
		B = bm
		C = c
		D = d
		E = e
		goto e
	}
	uF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uG = m.G9
	uH = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[159])))
	if uF != uG {
		goto de
	}
	uI = m.Env.PyDict_SetItem(m, c, lg, bn)
	a = m.M
	lh = uI
df:
	if 0 <= lh {
		goto dg
	}
	l = bn
	n = 160
	o = c
	p = d
	q = e
	goto b
de:
	uJ = m.Env.PyObject_SetItem(m, c, lg, bn)
	a = m.M
	lh = uJ
	goto df
dg:
	li = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bp:
	b8 = 169
	eJ = 0
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[85])))
	aF = Fn6298(m, uL)
	a = m.M
	if aF == eJ {
		aM = b8
		aN = c
		aO = d
		aP = e
		aQ = eJ
		goto i
	}
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		aG = b8
		aH = c
		aI = d
		aJ = e
		aK = eJ
		aL = aF
		goto j
	}
	eK = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[143])))
	uO = m.G5
	uP = m.Env.PyDict_SetItem(m, aj, uN, uO)
	a = m.M
	if uP < eK {
		dv = b8
		dw = eK
		dx = aF
		dy = aj
		goto w
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		dv = b8
		dw = eK
		dx = aF
		dy = aj
		goto w
	}
	lk = 0
	ll = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[113])))
	uR = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[155])))
	uS = m.Env.PyDict_SetItem(m, O, uQ, uR)
	a = m.M
	if uS < lk {
		cb = lk
		goto m
	}
	lm = 0
	ln = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[143])))
	uU = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[106])))
	uV = m.Env.PyDict_SetItem(m, O, uT, uU)
	a = m.M
	if uV < lm {
		cb = lm
		goto m
	}
	lo = 0
	lp = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[154])))
	uX = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[160])))
	uY = m.Env.PyDict_SetItem(m, O, uW, uX)
	a = m.M
	if uY < lo {
		cb = lo
		goto m
	}
	lq = 0
	lr = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[117])))
	u0 = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[106])))
	u1 = m.Env.PyDict_SetItem(m, O, uZ, u0)
	a = m.M
	if u1 < lq {
		cb = lq
		goto m
	}
	eL = 0
	ls = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[107])))
	u3 = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[161])))
	u4 = m.Env.PyDict_SetItem(m, O, u2, u3)
	a = m.M
	if u4 < eL {
		cb = eL
		goto m
	}
	cS = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[157])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[110])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[48])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[162])))
	aY = Fn6301(m, cS+770608, 8, u5, u6, u7, u8)
	a = m.M
	if aY == 0 {
		cb = eL
		goto m
	}
	u9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = aj
	lt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lt {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = lt + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = O
	lu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lu {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lu + 1
di:
	lv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lv {
		goto bq
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lw
	if lw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bq:
	lx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lx {
		goto br
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ly
	if ly != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	lz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	bo = Fn6300(m, aF, b+52, -2147483647, lz)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lA {
		goto bs
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bs:
	lC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lC {
		goto bt
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lD
	if lD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bt:
	if bo == 0 {
		B = b8
		C = c
		D = d
		E = e
		goto e
	}
	va = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vb = m.G9
	vc = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[159])))
	if va != vb {
		goto dj
	}
	vd = m.Env.PyDict_SetItem(m, c, lE, bo)
	a = m.M
	lF = vd
dk:
	if 0 <= lF {
		goto dl
	}
	l = bo
	n = 169
	o = c
	p = d
	q = e
	goto b
dj:
	ve = m.Env.PyObject_SetItem(m, c, lE, bo)
	a = m.M
	lF = ve
	goto dk
dl:
	lG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lG {
		goto bu
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lH
	if lH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bu:
	bp = 178
	eM = 0
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[71])))
	ax = Fn6298(m, vg)
	a = m.M
	if ax == eM {
		aM = bp
		aN = c
		aO = d
		aP = e
		aQ = eM
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		mX = bp
		mY = eM
		mZ = ax
		goto ad
	}
	lI = 0
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[143])))
	vj = m.G5
	vk = m.Env.PyDict_SetItem(m, P, vi, vj)
	a = m.M
	if vk < lI {
		u = bp
		v = c
		w = d
		x = e
		y = lI
		z = P
		A = ax
		goto d
	}
	eN = 0
	vl = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[154])))
	vn = m.G30
	vo = m.Env.PyDict_SetItem(m, P, vm, vn)
	a = m.M
	if vo < eN {
		u = bp
		v = c
		w = d
		x = e
		y = eN
		z = P
		A = ax
		goto d
	}
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		u = bp
		v = c
		w = d
		x = e
		y = eN
		z = P
		A = ax
		goto d
	}
	lJ = 0
	lK = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[113])))
	vq = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[155])))
	vr = m.Env.PyDict_SetItem(m, Q, vp, vq)
	a = m.M
	if vr < lJ {
		ca = lJ
		goto n
	}
	lL = 0
	lM = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[143])))
	vt = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[106])))
	vu = m.Env.PyDict_SetItem(m, Q, vs, vt)
	a = m.M
	if vu < lL {
		ca = lL
		goto n
	}
	lN = 0
	lO = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[154])))
	vw = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[163])))
	vx = m.Env.PyDict_SetItem(m, Q, vv, vw)
	a = m.M
	if vx < lN {
		ca = lN
		goto n
	}
	lP = 0
	lQ = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[117])))
	vz = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[106])))
	vA = m.Env.PyDict_SetItem(m, Q, vy, vz)
	a = m.M
	if vA < lP {
		ca = lP
		goto n
	}
	eO = 0
	lR = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[107])))
	vC = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[81])))
	vD = m.Env.PyDict_SetItem(m, Q, vB, vC)
	a = m.M
	if vD < eO {
		ca = eO
		goto n
	}
	cT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[157])))
	vF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[110])))
	vG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
	vH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[164])))
	aZ = Fn6301(m, cT+770624, 8, vE, vF, vG, vH)
	a = m.M
	if aZ == 0 {
		ca = eO
		goto n
	}
	vI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+68)) = P
	lS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lS {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lS + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = Q
	lT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lT {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = lT + 1
dn:
	lU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lU {
		goto bv
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lV
	if lV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bv:
	lW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lW {
		goto bw
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lX
	if lX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	bq = Fn6300(m, ax, b+52, -2147483647, lY)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lZ {
		goto bx
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l1
	if l1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bx:
	l2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < l2 {
		goto by
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = l3
	if l3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
by:
	if bq == 0 {
		B = bp
		C = c
		D = d
		E = e
		goto e
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vK = m.G9
	vL = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[159])))
	if vJ != vK {
		goto do
	}
	vM = m.Env.PyDict_SetItem(m, c, l4, bq)
	a = m.M
	l5 = vM
dp:
	if 0 <= l5 {
		goto dq
	}
	l = bq
	n = 178
	o = c
	p = d
	q = e
	goto b
do:
	vN = m.Env.PyObject_SetItem(m, c, l4, bq)
	a = m.M
	l5 = vN
	goto dp
dq:
	l6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l6 {
		goto bz
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l7
	if l7 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bz:
	dt = 212
	eP = 0
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[71])))
	br = Fn6298(m, vP)
	a = m.M
	if br == eP {
		mO = dt
		mP = eP
		goto af
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		mS = dt
		mT = 0
		mU = eP
		mV = br
		goto ae
	}
	l8 = 0
	l9 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[107])))
	vR = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[134])))
	vS = m.Env.PyDict_SetItem(m, a0, vQ, vR)
	a = m.M
	if vS < l8 {
		goto ag
	}
	cU = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[165])))
	vU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[110])))
	vV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[48])))
	vW = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[166])))
	bs = Fn6301(m, cU+770640, 8, vT, vU, vV, vW)
	a = m.M
	if bs == 0 {
		goto ag
	}
	vX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = a0
	cV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cV {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV + 1
	if cV == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	ma = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ma
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	bt = Fn6300(m, br, b+52, -2147483647, ma)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mb {
		goto bA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mc
	if mc != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bA:
	md = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < md {
		goto bB
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = me
	if me != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bB:
	if bt == 0 {
		B = dt
		C = c
		D = d
		E = e
		goto e
	}
	vY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vZ = m.G9
	v0 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[167])))
	if vY != vZ {
		goto dr
	}
	v1 = m.Env.PyDict_SetItem(m, c, mf, bt)
	a = m.M
	mg = v1
ds:
	if 0 <= mg {
		goto dt
	}
	l = bt
	n = 212
	o = c
	p = d
	q = e
	goto b
dr:
	v2 = m.Env.PyObject_SetItem(m, c, mf, bt)
	a = m.M
	mg = v2
	goto ds
dt:
	mh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mh {
		goto bC
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mi
	if mi != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bC:
	du = 216
	eQ = 0
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[71])))
	bu = Fn6298(m, v4)
	a = m.M
	if bu == eQ {
		mO = du
		mP = eQ
		goto af
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		u = du
		v = c
		w = d
		x = e
		y = bu
		z = eQ
		A = 0
		goto d
	}
	mj = 0
	mk = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[168])))
	v6 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[169])))
	v7 = m.Env.PyDict_SetItem(m, ak, v5, v6)
	a = m.M
	if v7 < mj {
		cZ = mj
		goto r
	}
	ml = 0
	mm = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[170])))
	v9 = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[171])))
	wa = m.Env.PyDict_SetItem(m, ak, v8, v9)
	a = m.M
	if wa < ml {
		cZ = ml
		goto r
	}
	mn = 0
	mo = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[172])))
	wc = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[173])))
	wd = m.Env.PyDict_SetItem(m, ak, wb, wc)
	a = m.M
	if wd < mn {
		cZ = mn
		goto r
	}
	eR = 0
	mp = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[107])))
	wf = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[174])))
	wg = m.Env.PyDict_SetItem(m, ak, we, wf)
	a = m.M
	if wg < eR {
		cZ = eR
		goto r
	}
	cW = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[175])))
	wi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[110])))
	wj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[48])))
	wk = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[176])))
	bv = Fn6301(m, cW+770656, 8, wh, wi, wj, wk)
	a = m.M
	if bv == 0 {
		cZ = eR
		goto r
	}
	wl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = ak
	cX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cX {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX + 1
	if cX == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cX
	if cX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	bw = Fn6300(m, bu, b+52, -2147483647, mq)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mr {
		goto bD
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ms
	if ms != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bD:
	mt = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mt {
		goto bE
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mu
	if mu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bE:
	if bw == 0 {
		B = du
		C = c
		D = d
		E = e
		goto e
	}
	wm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wn = m.G9
	wo = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[177])))
	if wm != wn {
		goto du
	}
	wp = m.Env.PyDict_SetItem(m, c, mv, bw)
	a = m.M
	mw = wp
dv:
	if 0 <= mw {
		goto dw
	}
	l = bw
	n = 216
	o = c
	p = d
	q = e
	goto b
du:
	wq = m.Env.PyObject_SetItem(m, c, mv, bw)
	a = m.M
	mw = wq
	goto dv
dw:
	mx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mx {
		goto bF
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = my
	if my != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bF:
	mz = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[134])))
	ws = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[51])))
	bx = Fn6306(m, e, wr, ws, c, d, 1)
	a = m.M
	if bx == 0 {
		cY = 0
		X = 89
		Y = c
		I = d
		Z = e
		aa = cY
		ab = cY
		ac = cY
		ad = cY
		ae = cY
		goto h
	}
	wt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	mA = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[48])))
	wv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[134])))
	ww = m.Env.PyDict_SetItem(m, wu, wv, bx)
	a = m.M
	if !(0 <= ww) {
		l = bx
		n = 89
		o = c
		p = d
		q = e
		goto b
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mB {
		goto bG
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mC
	if mC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bG:
	mD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mD {
		goto bH
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mE
	if mE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bH:
	mF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mF {
		goto bI
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mG
	if mG != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bI:
	mH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mH {
		goto bJ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mI
	if mI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bJ:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		goto f
	}
	mJ = 0
	mK = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[48])))
	wy = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[178])))
	wz = m.Env.PyDict_SetItem(m, wx, wy, b9)
	a = m.M
	if !(mJ <= wz) {
		B = 1
		C = mJ
		D = b9
		E = 0
		goto e
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mL {
		aR = b
		goto k
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mM
	if mM != 0 {
		aR = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aR = b
	goto k
bO:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		aR = f
		goto k
	}
	wI = m.G1
	wJ = m.G3
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	m.Env.PyErr_SetString(m, wK, wI+26552)
	a = m.M
	aR = f
	goto k
bQ:
	nH = 0
	goto bR
}
func Fn9661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9221(m, aw)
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
	Fn9526(m)
	a = m.M
	Fn9193(m, oE+51260, n, oE+967)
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
	Fn9194(m, aZ, b+100, b+104, b+108)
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
	t3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[179])))
	bJ = Fn9197(m, t3)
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
	tY = Fn9576(m)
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
	mt = 30796
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ms + mt
	tZ = m.G25
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t1 = m.Env.PyErr_Format(m, t0, ms+60307, b+32)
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
	tC = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[181])))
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
	lz = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[182])))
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
	bz = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[183])))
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
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[184])))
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
	k9 = Fn9534(m, l0, bA, b+124)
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
	sv = m.G67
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
	sx = Fn9211(m, ap, X)
	a = m.M
	eo = sx
aP:
	if eo == 0 {
		goto q
	}
T:
	jP = m.G1
	Fn9193(m, jP+51226, 1148, jP+967)
	a = m.M
	Fn9194(m, l1, b+120, b+112, b+116)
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
	i4 = Fn9519(m, V, cj, cj)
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
	rD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[185])))
	dQ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[186])))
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
	h8 = Fn9203(m, rK, cc, cd, h7)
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
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rw
	rx = m.G67
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	bl = Fn9203(m, ry, b+68, -2147483647, aE)
	a = m.M
	Fn9145(m, aE)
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
	Fn9242(m, bl, aF, aF, aF)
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
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q0
	q1 = m.G67
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	bi = Fn9203(m, q2, b+68, -2147483647, aC)
	a = m.M
	Fn9145(m, aC)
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
	Fn9242(m, bi, aD, aD, aD)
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	pq = m.G25
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	a8 = Fn9203(m, pr, b+68, -2147483647, ae)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, ps)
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
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pd
	pe = m.G25
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	a6 = Fn9203(m, pf, b+68, -2147483647, ad)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, pg)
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
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oY
	oZ = m.G25
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	a3 = Fn9203(m, o0, b+68, -2147483647, ac)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, o1)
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
	m.Env.PyErr_SetString(m, oO, oM+79133)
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
	Fn9242(m, a3, dk, dk, dk)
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
	Fn9242(m, a6, dm, dm, dm)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pA
	pB = m.G25
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	ba = Fn9203(m, pC, b+68, -2147483647, af)
	a = m.M
	pD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, pD)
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
	Fn9242(m, a8, dq, dq, dq)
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
	pG = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[185])))
	du = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[192])))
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
	bZ = Fn9203(m, bc, gi, gj, gk)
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
	dx = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[193])))
	gs = *(*int32)(unsafe.Add(a, uint32(dx)))
	pU = m.G5
	if 1073741823 < gs {
		b1 = pU
		gt = dx
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gs + 1
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[193])))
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
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p5
	b3 = 1121
	p6 = m.G25
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	be = Fn9203(m, p7, b+68, -2147483647, b2)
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
	Fn9242(m, be, ay, ay, ay)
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
	Fn9242(m, ba, ds, ds, ds)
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
	gd = Fn9213(m, du)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[195])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qj
	qk = m.G25
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	dF = Fn9203(m, ql, b+68, -2147483647, dE)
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
	Fn9242(m, dF, dG, dG, dG)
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
	qc = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[185])))
	dC = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[180])))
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
	dD = Fn9213(m, dC)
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
	gL = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[197])))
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
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[180])))
	N = Fn9197(m, qr)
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
	gN = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[195])))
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
	gR = Fn9508(m, qw, ag)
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
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[198])))
	qA = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	qB = m.G17
	if qA == qB {
		az = b5
		goto dQ
	}
	gX = Fn9546(m, b5, qz)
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
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[199])))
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
	bg = Fn9203(m, qG, b+68, -2147483647, dK)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, qH)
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
	Fn9242(m, bg, aB, aB, aB)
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
	O = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[200])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[201])))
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
	hk = Fn9534(m, l0, bh, b+124)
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
	q5 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[185])))
	dM = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[180])))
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
	hA = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[195])))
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
	dN = Fn9213(m, dM)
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
	Q = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[200])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[201])))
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
	hM = Fn9534(m, l0, bk, b+124)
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
	dR = Fn9213(m, dQ)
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
	rQ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[185])))
	dZ = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[202])))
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
	iq = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[203])))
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
	d0 = Fn9213(m, dZ)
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
	cf = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[204])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[205])))
	if iv < 1 {
		goto by
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if rZ != 32 {
		goto by
	}
	iw = m.G1
	ix = iv + -1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[205]))) = ix
	am = *(*int32)(unsafe.Add(a, uint32(iw+981428+ix<<2)+uint32(_consts[206])))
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
	r3 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[207])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[208])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[209])))
	r6 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[210])))
	r7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[211])))
	aH = Fn9518(m, r3, r2+5781, r4, T, r5, r6, r7)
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
	an = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[212])))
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
	iZ = Fn9534(m, l0, bs, b+124)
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
	Fn9193(m, iH+33356, iG, iH+967)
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
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[213])))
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
	jA = Fn9534(m, l0, ei, b+124)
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
	sn = Fn9243(m, jq, sm)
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
	Fn9195(m, l1, aK, eb, aJ)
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
	sZ = Fn9243(m, kQ, sY)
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
	tm = m.Env.PyErr_Format(m, tl, tj+124907, b)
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
	ln = 30796
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lm + ln
	tn = m.G25
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, lm+60307, b+16)
	a = m.M
	e = l0
	f = l1
	d = b
	g = ll
	h = j
	goto a
fb:
	ln = 125401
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
	ts = Fn9579(m, tr, 2)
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
	tE = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[185])))
	e6 = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[214])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[215])))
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
	e7 = Fn9213(m, e6)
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
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tV
	ma = 0
	cG = Fn9203(m, bH, l7, l8, ma)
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
	mt = 125401
	goto cC
b4:
	cZ = 0
	Fn9242(m, nR, cZ, cZ, cZ)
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
	Fn9242(m, nO, cY, cY, cY)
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
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t6
	mv = Fn9203(m, bJ, b+68, -2147483646, fc)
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
	Fn9242(m, fd, aO, aO, aO)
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
	cP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[218])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[219])))
	if mP < 1 {
		goto cb
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if uh != 20 {
		goto cb
	}
	mQ = m.G1
	mR = mP + -1
	*(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[219]))) = mR
	aQ = *(*int32)(unsafe.Add(a, uint32(mQ+981428+mR<<2)+uint32(_consts[220])))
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
	ul = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[207])))
	um = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[221])))
	un = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[209])))
	uo = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[210])))
	up = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[211])))
	D = Fn9518(m, ul, uk+5782, um, aa, un, uo, up)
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
	us = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[222])))
	ut = *(*int32)(unsafe.Add(a, uint32(D)+4))
	uu = m.G25
	uv = *(*int32)(unsafe.Add(a, uint32(uu)))
	if ut == us {
		goto fF
	}
	m1 = 62585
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
	ff = Fn9516(m, cL, mG)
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
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ue
	uf = m.G71
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	fg = Fn9203(m, ug, b+68, -2147483647, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fg
	cO = 1185
	if fg == cN {
		o = cN
		p = cO
		goto c
	}
	aP = 0
	Fn9242(m, fg, aP, aP, aP)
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
	ux = Fn9229(m, D, uw, b+64, cR)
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
	Fn9193(m, m2+33356, cQ, m2+967)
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
	m1 = 62613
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
	au = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	nf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nf {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = nf + 1
fM:
	ng = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[224])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[225])))
	if nh < 1 {
		goto cg
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if uG != 16 {
		goto cg
	}
	ni = m.G1
	nj = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[225]))) = nj
	bN = *(*int32)(unsafe.Add(a, uint32(ni+981428+nj<<2)+uint32(_consts[226])))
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
	uK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[207])))
	uL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[227])))
	uM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[209])))
	uN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[210])))
	uO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[211])))
	F = Fn9518(m, uK, uJ+5783, uL, av, uM, uN, uO)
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
	uR = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[222])))
	uS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uT = m.G25
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	if uS == uR {
		goto fQ
	}
	ns = 62585
fR:
	m.Env.PyErr_SetString(m, uU, nr+ns)
	a = m.M
	o = fq
	p = 1182
	goto c
fK:
	ne = 0
	fo = Fn9516(m, fn, ne)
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
	uW = Fn9229(m, F, uV, b+64, cW)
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
	Fn9193(m, nu+33356, nt, nu+967)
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
	ns = 62613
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
	uY = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[228])))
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
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[229])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = nI + 30862
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = u3
		u4 = m.G10
		u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
		u6 = m.Env.PyErr_Format(m, u5, nI+30561, b+48)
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
	u7 = m.G67
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	nJ = Fn9203(m, u8, b+68, -2147483647, fr)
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
	Fn9242(m, fs, aV, aV, aV)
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
func Fn14016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hi, b, bw, hj, cv, bx, by, cw, bz, cx, bA, cy, hk, hl, cz, hm int32
	var cA, hn, cB, bB, cC, ho, cD, hp, cE, bC, cF, aJ, cG, bD, hq, aK int32
	var hr, hs, ht, aL, cH, cI, bE, aM, cJ, cK, aN, cL, bF, bG, bH, cM int32
	var hu, cN, hv, cO, cP, hw, cQ, hx, cR, cS, aO, cT, c, E, bI, s int32
	var bJ, cU, hy, hz, hA, hB, R, hC, cV, cW, cX, hD, hE, hF, aP, cY int32
	var cZ, aQ, c0, c1, aR, c2, c3, c4, c5, c6, c7, c8, bK, hG, hH, c9 int32
	var da, db, dc, dd, hI, hJ, de, df, dg, hK, bL, aS, dh, e, di, hL int32
	var hM, dj, aT, hN, hO, hP, hQ, al, aU, aV, dk, dl, dm, dn, hR, bM int32
	var hS, am, do, dp, hT, hU, hV, dq, bN, F, hW, dr, hX, ds, hY, hZ int32
	var t, dt, du, dv, h0, h1, aW, aX, dw, dx, dy, dz, dA, S, an, dB int32
	var dC, T, dD, dE, dF, dG, dH, bO, bP, bQ, dI, dJ, l, n, aY, v int32
	var h2, bR, G, h3, dK, bS, dL, bT, dM, h4, aZ, i, j, dN, h5, bU int32
	var h6, ao, dO, dP, h7, h8, h9, bV, H, ia, dQ, ib, dR, ic, id, u int32
	var dS, dT, ie, dU, ig, dV, ih, ii, I, ij, ik, a0, bW, dW, dX, dY int32
	var dZ, ap, d0, d1, U, f, d2, d3, d4, d5, d6, d7, d8, d9, il, im int32
	var ea, eb, a1, ec, in, ed, a2, ee, ef, aq, io, ip, iq, ir, eg, eh int32
	var is, it, iu, ar, ei, as, ej, bX, bY, ek, el, k, em, en, bZ, iv int32
	var b0, V, at, eo, ep, eq, iw, er, es, ix, iy, iz, iA, iB, a3, et int32
	var o, h, eu, a4, b1, ev, ew, ex, ey, ez, eA, iC, iD, iE, iF, W int32
	var eB, eC, a5, eD, eE, a6, eF, eG, a7, eH, eI, B, b2, eJ, X, eK int32
	var Y, eL, w, d, eM, iG, b3, iH, au, eN, eO, iI, iJ, iK, eP, g int32
	var iL, iM, iN, iO, eQ, iP, eR, b4, eS, eT, b5, eU, iQ, eV, b6, eW int32
	var iR, av, eX, b7, b8, eY, iS, eZ, b9, Z, iT, iU, iV, a8, ca, e0 int32
	var cb, e1, iW, e2, cc, e3, iX, e4, aw, cd, iY, a9, e5, e6, iZ, i0 int32
	var ba, e7, e8, e9, fa, fb, fc, ax, fd, i1, fe, i2, ce, i3, ay, ff int32
	var fg, i4, i5, i6, fh, x, i7, fi, i8, fj, i9, ja, y, cf, fk, fl int32
	var jb, jc, cg, ch, fm, fn, fo, fp, aa, az, fq, fr, fs, ab, ft, fu int32
	var fv, fw, ci, fx, jd, je, jf, fy, fz, fA, fB, fC, jg, jh, ji, jj int32
	var bb, fD, jk, cj, jl, aA, fE, fF, jm, jn, jo, fG, z, jp, fH, jq int32
	var fI, jr, js, A, fJ, fK, fL, jt, ju, ck, cl, fM, fN, fO, fP, aB int32
	var ac, fQ, fR, bc, fS, fT, fU, fV, fW, fX, bd, fY, fZ, f0, be, f1 int32
	var f2, f3, bf, f4, f5, f6, bg, f7, f8, f9, ga, gb, gc, gd, jv, jw int32
	var ge, gf, gg, gh, gi, jx, cm, jy, aC, gj, gk, jz, jA, jB, gl, cn int32
	var gm, jC, jD, gn, C, jE, jF, bh, bi, gp, gq, gr, gs, ad, gt, aD int32
	var gu, co, gv, gw, gx, gy, gz, bj, bk, bl, bm, gA, aE, aF, aG, aH int32
	var gB, bn, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bo, gL, gM, gN, gO int32
	var gP, p, q, r, cp, J, K, L, N, O, P, cq, ae, cr, af, cs int32
	var ct, cu, bp, gQ, gR, bq, gS, gT, br, gU, gV, gW, gX, gY, gZ, g0 int32
	var ag, ah, ai, aj, ak, g1, g2, g3, g4, g5, g6, D, Q, g7, g8, bs int32
	var g9, ha, bt, hb, hc, bu, hd, he, bv, hf, hg, aI int32
	var hh, jG, jH int64
	_, _, _, _, _, _, _, _ = ht, hC, hF, ir, iu, iz, i0, jf
	hi = m.G0
	b = hi - 192
	m.G0 = b
	hh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hh
	bw = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hj
	jG = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jH
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto p
	}
	if bx == 0 {
		goto af
	}
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 18358
	hC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a9
	}
	cV = R + 6360
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 1 {
		goto bb
	}
	cW = 3
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	if l2 < 1 {
		goto bd
	}
	cX = R + 30796
be:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	hD = m.G10
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, R+124823, b)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aP == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aQ == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aR == 0 {
		goto s
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c2 {
		goto s
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = c3
	if c3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	c4 = m.G1
	Fn13916(m, c4+18295, 241, c4+1791)
	a = m.M
	aI = 0
j:
	m.G0 = b + 192
	return aI
e:
	g7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g7 {
		goto aj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g8
	if g8 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < g9 {
		goto t
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ha
	if ha != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bt == 0 {
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hb {
		goto u
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hc
	if hc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
u:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bu == 0 {
		goto v
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hd {
		goto v
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = he
	if he != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bv == 0 {
		aI = D
		goto j
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hf {
		aI = D
		goto j
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hg
	if hg != 0 {
		aI = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aI = D
	goto j
w:
	if ag == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g1 {
		goto x
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g2
	if g2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ak == 0 {
		goto y
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g3 {
		goto y
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g4
	if g4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	if ai == 0 {
		D = ah
		Q = aj
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g5 {
		D = ah
		Q = aj
		goto e
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g6
	if g6 != 0 {
		D = ah
		Q = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	D = ah
	Q = aj
	goto e
z:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bp == 0 {
		goto A
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gQ {
		goto A
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gR
	if gR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
A:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto B
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gS {
		goto B
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gT
	if gT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
B:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto C
	}
	gU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gU {
		goto C
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gV
	if gV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	if af == 0 {
		goto D
	}
	gW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gW {
		goto D
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gX
	if gX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	if ae == 0 {
		goto E
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gY {
		goto E
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gZ
	if gZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	g0 = m.G1
	Fn13916(m, g0+18295, ct, g0+1791)
	a = m.M
	ag = cq
	ah = 0
	ai = cr
	aj = cs
	ak = cu
	goto w
c:
	cq = J
	ae = 0
	cr = K
	af = L
	cs = N
	ct = O
	cu = P
	goto z
a:
	cp = 0
	J = p
	K = cp
	L = cp
	N = q
	O = r
	P = cp
	goto c
ak:
	if c7 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
bg:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	c9 = m.Env.PyObject_VectorcallMethod(m, hH, b+128, int32(-2147483647), bK)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto al
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = db
	if db != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dc
	if c9 == dc {
		goto bh
	}
	D = c9
	Q = c
	goto e
bi:
	c5 = 0
	c6 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if c5 <= c6 {
		c7 = c6
		goto ak
	}
	p = c5
	q = c
	r = 252
	goto a
F:
	s = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bJ
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
bj:
	hy = m.G31
	if E == hy {
		goto am
	}
	hz = m.G30
	if E == hz {
		goto am
	}
	hA = m.G5
	if E != hA {
		goto bi
	}
am:
	hB = m.G31
	c7 = base.B2i32(E == hB)
	goto ak
af:
	bE = 0
	switch l2 + -1 {
	case 0:
		bF = bE
		bG = bE
		goto an
	case 1:
		cK = bE
		goto ao
	case 2:
		goto bk
	default:
		goto a8
	}
p:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cH {
		goto i
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cI
	if cI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto i
ag:
	hk = m.G1
	hl = Fn13962(m, l3, l1+l2<<2, b+128, b+160, l2, bx, hk+18358)
	a = m.M
	if hl < 0 {
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cz != 0 {
		bB = cz
		goto bl
	}
	hm = m.G31
	cA = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < cA {
		goto bm
	}
	hn = m.G31
	*(*int32)(unsafe.Add(a, uint32(hn))) = cA + 1
bm:
	cB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	bB = cB
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cC != 0 {
		bC = cC
		goto bn
	}
	ho = m.G5
	cD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < cD {
		goto bo
	}
	hp = m.G5
	*(*int32)(unsafe.Add(a, uint32(hp))) = cD + 1
bo:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	bC = cE
bn:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cF != 0 {
		bD = cF
		goto bp
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cG + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aJ
	bD = aJ
bp:
	if l2 != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if hq != 0 {
		c = bC
		E = bB
		bI = bD
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK + 18358
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK + 125401
	hr = m.G10
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aK+124823, b+96)
	a = m.M
	goto p
ah:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	goto ag
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bz
	goto ah
a7:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = by
	goto ai
an:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cM {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cM + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH
	if bG != 0 {
		cP = bG
		goto bv
	}
	hu = m.G31
	cN = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < cN {
		goto bw
	}
	hv = m.G31
	*(*int32)(unsafe.Add(a, uint32(hv))) = cN + 1
bw:
	cO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	cP = cO
bv:
	if bF != 0 {
		cS = bF
		goto bx
	}
	hw = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < cQ {
		goto by
	}
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = cQ + 1
by:
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	cS = cR
bx:
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	c = cS
	E = cP
	bI = aO
	goto F
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cL {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cL + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	bF = cK
	bG = aN
	goto an
bk:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cJ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	cK = aM
	goto ao
a9:
	cV = R + 7330
	goto ba
bb:
	cW = 1
	goto bc
bd:
	cX = R + 125401
	goto be
bf:
	dd = m.G5
	if c == dd {
		l = 0
		n = dd
		goto ap
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = m.G36
	if hI != hJ {
		goto bC
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bD
	}
	e = c
G:
	di = 0
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[234])))
	dj = Fn14008(m, e, hM)
	a = m.M
	if di <= dj {
		goto bE
	}
	p = di
	q = e
	r = 256
	goto a
bh:
	p = bK
	q = c
	r = 253
	goto a
aq:
	gO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gO {
		goto ar
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gP
	if gP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ar:
	cq = gJ
	ae = gK
	cr = 0
	af = gL
	cs = gM
	ct = gN
	cu = 0
	goto z
ap:
	aY = b + 132
k:
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bR = h2
bF:
	G = *(*int32)(unsafe.Add(a, uint32(bR)))
	if G == 0 {
		goto bG
	}
	h3 = m.G5
	if G != h3 {
		goto bH
	}
bG:
	dK = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dK != 0 {
		bR = dK
		goto bF
	}
	bS = 0
	aZ = bS
	i = bS
	j = bS
bI:
	dN = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[235])))
	bU = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[236])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, h5, bU, h6)
	a = m.M
	if ao == 0 {
		goto bJ
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ao
	H = ao
bL:
	ia = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[237])))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dR == 0 {
		goto bM
	}
	ic = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, H, dQ)
	a = m.M
	u = ic
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	if u == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	ie = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[238])))
	ig = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if dV == 0 {
		goto bO
	}
	ih = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, s, dU)
	a = m.M
	I = ih
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		goto d
	}
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ik = m.G43
	if ij == ik {
		goto bQ
	}
	ap = u
	d0 = -2147483647
	d1 = aY
	U = 0
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	f = Fn13911(m, ap, d1, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	if U == 0 {
		goto H
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto H
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	d4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d4 {
		goto at
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d5
	if d5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d8
	if f == d8 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	il = m.G21
	if d9 == il {
		goto bS
	}
	im = m.G20
	if d9 != im {
		goto bT
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ea != 2 {
		aq = ea
		goto av
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ec {
		ed = eb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ec + 1
	in = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ed = in
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ee {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ee + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a2
	bX = a2
	bY = a1
aw:
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ek {
		goto ax
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = el
	if el != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	o = bX
	h = bY
I:
	eu = *(*int32)(unsafe.Add(a, uint32(v)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = aZ
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1
	if a4 == b1 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ex {
		goto K
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ey
	if ey != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ez {
		goto L
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eA
	if eA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	iC = m.G5
	if o == iC {
		goto bW
	}
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[239])))
	if iE == 0 {
		goto ay
	}
	iF = m.G5
	if h == iF {
		goto ay
	}
	W = m.Env.PyObject_Repr(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	eB = 269
	if W != 0 {
		goto bX
	}
	J = l
	K = o
	L = 0
	N = n
	O = eB
	P = h
	goto c
az:
	if 1073741823 < bL {
		e = aS
		goto G
	}
	dh = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	if dh != 0 {
		e = aS
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = aS
	goto G
bC:
	dg = m.Env.PyNumber_Long(m, c)
	a = m.M
	if dg != 0 {
		goto bY
	}
	p = 0
	q = c
	r = 255
	goto a
bD:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = df
	bL = df
	aS = c
	goto az
bY:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = hK
	aS = dg
	goto az
bE:
	if dj == 0 {
		goto bZ
	}
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hO
	hP = m.G25
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	al = Fn13911(m, hQ, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aT
	aU = 257
	if al == aT {
		p = aT
		q = e
		r = aU
		goto a
	}
	aV = 0
	Fn13978(m, al, aV)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dk {
		p = aV
		q = e
		r = aU
		goto a
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dl
	if dl != 0 {
		p = aV
		q = e
		r = aU
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	p = aV
	q = e
	r = aU
	goto a
bZ:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dm
	dn = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[235])))
	bM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[241])))
	hS = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bM, hS)
	a = m.M
	if am == dm {
		goto b0
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	F = am
b2:
	hW = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[242])))
	hX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if ds == 0 {
		goto b3
	}
	hY = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, F, dr)
	a = m.M
	t = hY
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	dt = 258
	if t != 0 {
		goto b5
	}
	p = 0
	q = e
	r = dt
	goto a
b0:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aA
	}
	hT = m.G11
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dp, hU)
	a = m.M
	if hV != 0 {
		goto b6
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	p = dq
	q = e
	r = 258
	goto a
aA:
	bN = Fn13918(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	if bN != 0 {
		F = bN
		goto b2
	}
	p = 0
	q = e
	r = 258
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
b3:
	hZ = m.Env.PyObject_GetAttr(m, F, dr)
	a = m.M
	t = hZ
	goto b4
b5:
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto aB
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dv
	if dv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h1 = m.G43
	if h0 == h1 {
		goto b7
	}
	dA = -2147483648
	S = 0
	an = t
	dB = b + 132
b8:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	T = Fn13911(m, an, dB, dA)
	a = m.M
	if S == dC {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dG {
		goto aC
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dH
	if dH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if T != 0 {
		goto b9
	}
	bO = 0
	J = bO
	K = bO
	L = bO
	N = e
	O = dt
	P = dF
	goto c
b7:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dw {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dw + 1
ca:
	dx = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dx {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dx + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aX
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dy {
		goto aD
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	if dz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	dA = 1
	S = aW
	an = aX
	dB = b + 128
	goto b8
b9:
	bP = Fn14009(m, T, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bP
	if bP == 0 {
		bQ = 0
		gJ = bQ
		gK = bQ
		bo = T
		gL = bQ
		gM = e
		gN = 258
		goto aq
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dI {
		goto aE
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ
	if dJ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l = bP
	n = e
	goto ap
l:
	gB = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bn = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = aZ
	if bn == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
N:
	if i == 0 {
		goto O
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto O
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gF
	if gF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if j == 0 {
		goto P
	}
	gG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if aF != 0 {
		gJ = l
		gK = aE
		bo = aF
		gL = aG
		gM = n
		gN = aH
		goto aq
	}
	gI = 0
	cq = l
	ae = aE
	cr = gI
	af = aG
	cs = n
	ct = aH
	cu = gI
	goto z
m:
	gA = 0
	aE = bl
	aF = gA
	aG = gA
	aH = bm
	goto l
aF:
	bl = 0
	bm = 262
	goto m
n:
	aE = bj
	aF = ax
	aG = 0
	aH = bk
	goto l
aG:
	bj = 0
	bk = 263
	goto n
aH:
	bj = 0
	bk = 265
	goto n
aI:
	jE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	jF = m.G43
	if jE == jF {
		goto cc
	}
	ad = 0
	gt = -2147483647
	aD = C
	gu = aY
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	co = Fn13911(m, aD, gu, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = co
	if ad == 0 {
		goto Q
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gv {
		goto Q
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gw
	if gw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Q:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if co != 0 {
		goto ce
	}
	J = l
	K = o
	L = gx
	N = n
	O = 270
	P = h
	goto c
bW:
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	jC = m.G5
	if 1073741823 < gm {
		gn = jC
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gm + 1
	jD = m.G5
	gn = jD
cf:
	ag = l
	ah = h
	ai = gn
	aj = n
	ak = h
	goto w
ay:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	gi = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[235])))
	cm = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[243])))
	jy = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jx, cm, jy)
	a = m.M
	if aC == gh {
		goto cg
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gj {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gj + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	C = aC
	goto aI
bX:
	jv = m.G23
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn13978(m, jw, W)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ge {
		goto aK
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gf
	if gf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aK:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gg
	J = l
	K = o
	L = gg
	N = n
	O = eB
	P = h
	goto c
bH:
	dL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dL + 1
ci:
	bT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dM + 1
cj:
	h4 = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	aZ = G
	i = bT
	j = h4
	goto bI
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if a6 == 0 {
		goto R
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto R
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a7 == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eH {
		goto S
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eI
	if eI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
S:
	B = *(*int32)(unsafe.Add(a, uint32(v)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	if B != 0 {
		goto ck
	}
	eJ = 0
	w = eJ
	d = eJ
T:
	eM = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[235])))
	b3 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[244])))
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b3, iH)
	a = m.M
	if au == 0 {
		goto cl
	}
	eN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eN {
		g = au
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = eN + 1
	g = au
aL:
	if d == g {
		a9 = 1
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto U
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if iN&64 == 0 {
		goto U
	}
	iO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(iO)+84))
	if -1 < eQ {
		goto aM
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iP&64 == 0 {
		goto aM
	}
	eR = 1
	if d == g {
		av = eR
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if b4 == 0 {
		goto cm
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if eT < 1 {
		av = eS
		goto f
	}
	b5 = b4 + 16
	eU = eT
cn:
	iQ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iQ == g {
		goto co
	}
	eV = eU + -1
	if eV == 0 {
		av = eS
		goto f
	}
	b5 = b5 + 4
	eU = eV
	goto cn
bJ:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cp
	}
	h7 = m.G11
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_GivenExceptionMatches(m, dP, h8)
	a = m.M
	if h9 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	bV = Fn13918(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bV
	if bV == 0 {
		goto d
	}
	H = bV
	goto bL
bM:
	id = m.Env.PyObject_GetAttr(m, H, dQ)
	a = m.M
	u = id
	goto bN
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if a5 == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eE
	if eE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto d
bO:
	ii = m.Env.PyObject_GetAttr(m, s, dU)
	a = m.M
	I = ii
	goto bP
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dW {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dW + 1
cq:
	dX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dX + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a0
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto aN
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	ap = a0
	d0 = 2
	d1 = b + 128
	U = bW
	goto bR
cs:
	if 1073741823 < a3 {
		goto b
	}
	eC = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eC
	if eC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
bT:
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	iv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	V = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == bZ {
		eo = bZ
		goto ct
	}
	at = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	if at != 0 {
		goto cu
	}
	eo = 1
ct:
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ep {
		goto aP
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	iw = Fn13970(m)
	a = m.M
	if iw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eo
	er = m.G1
	if V != 0 {
		goto cv
	}
	es = 30796
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er + es
	ix = m.G25
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, er+60307, b+80)
	a = m.M
	goto b
cx:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ar
	ei = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ei {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ei + 1
cy:
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	ej = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ej {
		bX = as
		bY = ar
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ej + 1
	bX = as
	bY = ar
	goto aw
av:
	if aq < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	io = m.G1
	ip = m.G25
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_Format(m, iq, io+124907, b+48)
	a = m.M
	goto b
bS:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ef == 2 {
		goto cx
	}
	aq = ef
	goto av
cz:
	if aq < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	eg = m.G1
	if aq == 1 {
		goto cA
	}
	eh = 30796
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg + eh
	is = m.G25
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_Format(m, it, eg+60307, b+64)
	a = m.M
	goto b
cA:
	eh = 125401
	goto cB
cu:
	iA = m.T0[b0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	iB = Fn13969(m, iA, 2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if iB < 0 {
		goto cs
	}
	if 1073741823 < a3 {
		o = at
		h = V
		goto I
	}
	et = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = et
	if et != 0 {
		o = at
		h = V
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = at
	h = V
	goto I
cv:
	es = 125401
	goto cw
ck:
	X = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eK + 1
cC:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Y
	if Y == 0 {
		w = 0
		d = X
		goto T
	}
	eL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eL {
		w = Y
		d = X
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eL + 1
	w = Y
	d = X
	goto T
cl:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto cD
	}
	iI = m.G11
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, eO, iJ)
	a = m.M
	if iK == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eP = Fn13918(m, b3)
	a = m.M
	if eP == 0 {
		goto aF
	}
	g = eP
	goto aL
o:
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	if B == 0 {
		goto aR
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if iZ == w {
		goto aR
	}
	i0 = m.Env.PyException_SetTraceback(m, B, w)
	a = m.M
aR:
	ba = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = B
	if ba == 0 {
		goto V
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e7 {
		goto V
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8
	if e8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e9 {
		goto W
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fa
	if fa != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	if w == 0 {
		goto X
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto X
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fc
	if fc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	if a9 != 0 {
		goto cE
	}
	bj = 0
	bk = 261
	goto n
U:
	iY = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	a9 = iY
	goto o
aM:
	if eQ&67108864 == 0 {
		goto U
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= b7 {
		goto cF
	}
	cd = 0
aS:
	a9 = cd
	goto o
aT:
	a9 = eX
	goto o
f:
	eX = av
	goto aT
cm:
	b6 = d
cG:
	if b6 == 0 {
		goto cH
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+128))
	if eW != g {
		b6 = eW
		goto cG
	}
	av = eR
	goto f
co:
	eX = 1
	goto aT
cH:
	iR = m.G14
	av = base.B2i32(g == iR)
	goto f
cF:
	b8 = g + 16
	eY = b7
cI:
	iS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if d == iS {
		goto cJ
	}
	eZ = eY + -1
	if eZ != 0 {
		b8 = b8 + 4
		eY = eZ
		goto cI
	}
	b9 = 0
cK:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+b9<<2)))
	iT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+84))
	if -1 < iU {
		goto g
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if iV&64 == 0 {
		goto g
	}
	a8 = 1
	if d == Z {
		aw = a8
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ca == 0 {
		goto cL
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if e0 < 1 {
		goto g
	}
	cb = ca + 16
	e1 = e0
cM:
	iW = *(*int32)(unsafe.Add(a, uint32(cb)))
	if iW == Z {
		aw = a8
		goto h
	}
	e2 = e1 + -1
	if e2 == 0 {
		goto g
	}
	cb = cb + 4
	e1 = e2
	goto cM
cJ:
	cd = 1
	goto aS
h:
	cd = aw
	goto aS
cN:
	aw = 0
	goto h
g:
	e4 = b9 + 1
	if e4 != b7 {
		b9 = e4
		goto cK
	}
	goto cN
cL:
	cc = d
cO:
	if cc == 0 {
		goto cP
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if e3 != Z {
		cc = e3
		goto cO
	}
	aw = a8
	goto h
cP:
	iX = m.G14
	if Z == iX {
		aw = a8
		goto h
	}
	goto g
cE:
	fd = m.G1
	Fn13916(m, fd+18295, 261, fd+1791)
	a = m.M
	Fn13992(m, v, b+184, b+188, b+180)
	a = m.M
	i1 = m.G5
	if n == i1 {
		goto aU
	}
	fe = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[235])))
	ce = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[241])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, i2, ce, i3)
	a = m.M
	if ay == 0 {
		goto cQ
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		x = ay
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ff + 1
	x = ay
aV:
	i7 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[242])))
	i8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fj == 0 {
		goto cR
	}
	i9 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, x, fi)
	a = m.M
	y = i9
cS:
	cf = 263
	if y == 0 {
		bj = x
		bk = cf
		goto n
	}
	fk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fk {
		goto aW
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fl
	if fl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aW:
	jb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jc = m.G43
	if jb == jc {
		goto cT
	}
	aa = 0
	az = y
	fq = -2147483648
	fr = aY
cU:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = Fn13911(m, az, fr, fq)
	a = m.M
	if aa == fs {
		goto Y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ft {
		goto Y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fu
	if fu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	fv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fv {
		goto aX
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fw
	if fw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	ci = 0
	if ab == ci {
		bl = ci
		bm = cf
		goto m
	}
	if l != 0 {
		goto cV
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 87191
	jd = m.G27
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fx+11197, b+32)
	a = m.M
	fA = ci
cW:
	aE = fA
	aF = ab
	aG = 0
	aH = cf
	goto l
aU:
	fD = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[235])))
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[241])))
	jl = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jk, cj, jl)
	a = m.M
	if aA == 0 {
		goto cX
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fE {
		z = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fE + 1
	z = aA
aY:
	jp = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[245])))
	jq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if fI == 0 {
		goto cY
	}
	jr = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, z, fH)
	a = m.M
	A = jr
cZ:
	fJ = 265
	if A != 0 {
		goto c0
	}
	aE = 0
	aF = ax
	aG = z
	aH = fJ
	goto l
cQ:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto c1
	}
	i4 = m.G11
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_GivenExceptionMatches(m, fg, i5)
	a = m.M
	if i6 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	fh = Fn13918(m, ce)
	a = m.M
	if fh == 0 {
		goto aG
	}
	x = fh
	goto aV
cR:
	ja = m.Env.PyObject_GetAttr(m, x, fi)
	a = m.M
	y = ja
	goto cS
cT:
	cg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fm {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = fm + 1
c2:
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fn {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fn + 1
c3:
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto aZ
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aZ:
	aa = ch
	az = cg
	fq = 1
	fr = b + 128
	goto cU
c4:
	fB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fB {
		goto a0
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fC
	if fC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	if fz == 0 {
		goto aU
	}
	jg = m.Env.PyThreadState_Get(m)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn13974(m, jg, jh, ji, jj)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	bl = bb
	bm = 264
	goto m
cV:
	fy = 0
	fz = Fn14010(m, ab, l)
	a = m.M
	if fy <= fz {
		goto c4
	}
	fA = fy
	goto cW
cX:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto c5
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, fF, jn)
	a = m.M
	if jo == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fG = Fn13918(m, cj)
	a = m.M
	if fG == 0 {
		goto aH
	}
	z = fG
	goto aY
cY:
	js = m.Env.PyObject_GetAttr(m, z, fH)
	a = m.M
	A = js
	goto cZ
c0:
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fK {
		goto a1
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fL
	if fL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ju = m.G43
	if jt == ju {
		goto c6
	}
	aB = A
	ac = 0
	fQ = -2147483647
	fR = aY
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac
	bc = Fn13911(m, aB, fR, fQ)
	a = m.M
	if ac == 0 {
		goto Z
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fS {
		goto Z
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fT
	if fT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Z:
	fU = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fU {
		goto a2
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fV
	if fV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a2:
	if bc != 0 {
		goto c8
	}
	bl = 0
	bm = fJ
	goto m
c6:
	ck = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < fM {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = fM + 1
c9:
	fN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < fN {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = fN + 1
da:
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fO {
		goto a3
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fP
	if fP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	aB = ck
	ac = cl
	fQ = 2
	fR = b + 128
	goto c7
c8:
	fW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fW {
		goto a4
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fX
	if fX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a4:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bd == 0 {
		goto aa
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		goto aa
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fZ
	if fZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f0
	be = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if be == f0 {
		goto ab
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f1 {
		goto ab
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f2
	if f2 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ab:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f3
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == f3 {
		goto ac
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f4 {
		goto ac
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f5
	if f5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ac:
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	bg = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = aZ
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f7
	if bg == f7 {
		goto ad
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f8 {
		goto ad
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f9
	if f9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	if i == 0 {
		goto ae
	}
	ga = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ga {
		goto ae
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gb
	if gb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if j == 0 {
		goto k
	}
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto k
cg:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto a5
	}
	jz = m.G11
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, gk, jA)
	a = m.M
	if jB != 0 {
		goto db
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gl
	J = l
	K = o
	L = gl
	N = n
	O = 270
	P = h
	goto c
a5:
	cn = Fn13918(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cn
	if cn != 0 {
		C = cn
		goto aI
	}
	J = l
	K = o
	L = 0
	N = n
	O = 270
	P = h
	goto c
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cc:
	bh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gp {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gp + 1
dc:
	gq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gq {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = gq + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	gr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gr {
		goto a6
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gs
	if gs != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	ad = bh
	gt = 2
	aD = bi
	gu = b + 128
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ag = l
	ah = co
	ai = o
	aj = n
	ak = h
	goto w
}
