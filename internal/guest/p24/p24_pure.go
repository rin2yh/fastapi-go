//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p23"
	"unsafe"
)

func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, bR, b, qF, n, ho, qG, cu, hp, hq, cv, hr, dj, dk, qH, qI int32
	var hs, aq, ht, hu, hv, qJ, hw, hx, hy, hz, hA, e0, hB, qK, hC, qL int32
	var o, hD, hE, dl, bi, dm, hF, a2, qM, bS, hG, bj, hH, hI, bT, e1 int32
	var dn, hJ, a3, qN, bU, hK, bk, hL, e2, bV, qO, hM, qP, hN, aL, hO int32
	var hP, hQ, hR, qQ, qR, qS, a4, qT, hS, hT, qU, qV, aD, hU, hV, qW int32
	var hW, T, qX, qY, qZ, hX, q0, hY, e3, q1, q2, e4, do, hZ, h0, h1 int32
	var dp, bl, cw, Z, h2, a5, q3, bW, h3, bm, h4, h5, h6, h7, h8, h9 int32
	var q4, q5, q6, a6, q7, ia, ib, q8, q9, aE, ic, id, ra, ie, U, rb int32
	var rc, rd, ig, re, ih, e5, rf, rg, e6, dq, ii, ij, bn, e7, dr, x int32
	var rh, ik, il, h, e8, im, ds, dt, ri, rj, in, aF, io, ip, iq, rk int32
	var ir, is, it, iu, iv, e9, iw, rl, ix, rm, du, iy, rn, iz, ro, l int32
	var iA, rp, fa, d, iB, c, aM, rq, rr, rs, rt, ru, iC, iD, cx, iE int32
	var dv, dw, rv, rw, iF, ar, iG, iH, iI, rx, iJ, iK, iL, iM, iN, fb int32
	var iO, ry, iP, rz, p, iQ, dx, fc, dy, cy, bX, bY, rA, iR, fd, iS int32
	var iT, iU, bo, iV, rB, rC, rD, a7, rE, iW, iX, rF, rG, aG, iY, iZ int32
	var rH, i0, V, rI, rJ, rK, i1, rL, i2, fe, rM, rN, ff, dz, i3, i4 int32
	var i5, i6, dA, fg, dB, bZ, a8, rO, i7, rP, i8, aN, i9, ja, jb, jc int32
	var rQ, rR, rS, a9, rT, jd, je, rU, rV, aH, jf, jg, rW, jh, W, rX int32
	var rY, rZ, ji, r0, jj, fh, r1, r2, fi, dC, jk, jl, fj, r3, r4, r5 int32
	var jm, jn, cz, jo, dD, dE, r6, r7, jp, as, jq, jr, js, r8, jt, ju int32
	var jv, jw, jx, fk, jy, r9, jz, sa, q, jA, dF, cA, fl, cB, b0, fm int32
	var dG, sb, jB, aa, sc, sd, se, jC, sf, jD, fn, sg, sh, fo, dH, jE int32
	var jF, jG, jH, jI, fp, dI, dJ, b1, ba, si, jJ, sj, ab, sk, sl, sm int32
	var jK, sn, jL, fq, so, sp, fr, dK, jM, jN, fs, jO, jP, cC, jQ, dL int32
	var dM, sq, sr, jR, at, jS, jT, jU, ss, jV, jW, jX, jY, jZ, ft, j0 int32
	var st, j1, su, r, fu, b2, cD, fv, j2, fw, ac, sv, sw, sx, j3, sy int32
	var j4, fx, sz, sA, fy, dN, j5, j6, j7, j8, j9, sB, ka, sC, dO, cE int32
	var ad, sD, sE, sF, kb, sG, kc, fz, sH, sI, fA, dP, kd, ke, kf, kg int32
	var fB, kh, ki, kj, fC, kk, kl, sJ, sK, sL, km, kn, cF, ko, dQ, dR int32
	var sM, sN, kp, au, kq, kr, ks, sO, kt, ku, kv, kw, kx, fD, ky, sP int32
	var kz, sQ, s, kA, dS, cG, fE, cH, b3, fF, dT, sR, kB, ae, sS, sT int32
	var sU, kC, sV, kD, fG, sW, sX, fH, dU, kE, kF, kG, kH, kI, fI, dV int32
	var dW, b4, bb, sY, kJ, sZ, af, s0, s1, s2, kK, s3, kL, fJ, s4, s5 int32
	var fK, dX, kM, kN, fL, kO, kP, cI, kQ, dY, dZ, s6, s7, kR, av, kS int32
	var kT, kU, s8, kV, kW, kX, kY, kZ, fM, k0, s9, k1, ta, t, fN, b5 int32
	var cJ, fO, k2, k3, fP, ag, tb, tc, td, k4, te, k5, fQ, tf, tg, fR int32
	var d0, k6, k7, k8, k9, la, th, lb, ti, d1, cK, ah, tj, tk, tl, lc int32
	var tm, ld, fS, tn, to, fT, d2, le, lf, lg, lh, fU, li, lj, lk, fV int32
	var ll, lm, tp, tq, tr, ln, lo, cL, lp, d3, d4, ts, tt, lq, aw, lr int32
	var ls, lt, tu, lu, lv, lw, lx, ly, fW, lz, tv, lA, tw, i, lB, fX int32
	var d5, fY, cM, b6, cN, d6, tx, fZ, ai, lC, lD, lE, cO, lF, cP, lG int32
	var ty, f0, tz, bp, lH, f1, lI, lJ, lK, f2, cQ, d7, d8, d9, b7, tA int32
	var tB, tC, A, tD, lL, lM, tE, tF, f3, tG, tH, tI, tJ, B, lN, lO int32
	var tK, lP, C, tL, tM, tN, lQ, tO, lR, f4, tP, tQ, f5, ea, lS, lT int32
	var lU, lV, lW, f6, eb, ec, b8, bc, tR, lX, tS, f7, aj, lY, lZ, l3 int32
	var f8, cR, l4, cS, l5, tT, f9, tU, bq, l6, ga, l7, l8, l9, gb, cT int32
	var ed, ee, ef, b9, tV, tW, tX, D, tY, ma, mb, tZ, t0, gc, t1, t2 int32
	var t3, t4, E, mc, md, t5, me, F, t6, t7, t8, mf, t9, mg, gd, ua int32
	var ub, ge, eg, mh, mi, gf, mj, mk, cU, ml, eh, ei, uc, ud, mm, ax int32
	var mn, mo, mp, ue, mq, mr, ms, mt, mu, gg, mv, uf, mw, ug, j, mx int32
	var ca, cb, cV, y, my, mz, mA, gh, cW, mB, cX, mC, uh, gi, ui, br int32
	var mD, gj, mE, mF, mG, gk, cY, ej, ek, el, cc, uj, uk, ul, G, um int32
	var mH, mI, un, uo, gl, up, uq, ur, us, H, mJ, mK, ut, mL, I, uu int32
	var uv, uw, mM, ux, mN, gm, uy, uz, gn, em, mO, mP, mQ, mR, mS, uA int32
	var mT, uB, en, cZ, gp, ak, mU, mV, mW, gq, c0, mX, c1, mY, uC, gr int32
	var uD, bs, mZ, gs, m0, m1, m2, gt, c2, eo, ep, eq, cd, uE, uF, uG int32
	var J, uH, m3, m4, uI, uJ, gu, uK, uL, uM, uN, K, m5, m6, uO, m7 int32
	var L, uP, uQ, uR, m8, uS, m9, gv, uT, uU, gw, er, na, nb, nc, nd int32
	var ne, gx, nf, ng, nh, ni, aO, aP, aQ, gy, nj, nk, nl, nm, nn, no int32
	var aR, aS, aT, gz, np, nq, nr, ns, c3, nt, es, et, uV, uW, nu, ay int32
	var nv, nw, nx, uX, ny, nz, nA, nB, nC, gA, nD, uY, nE, uZ, u, gB int32
	var ce, gC, c4, gD, az, nF, nG, nH, nI, u0, u1, u2, bd, u3, nJ, nK int32
	var u4, u5, aI, nL, nM, u6, nN, X, u7, u8, u9, nO, va, nP, gE, vb int32
	var vc, gF, eu, nQ, nR, nS, nT, nU, vd, nV, ve, ev, c5, nW, aU, nX int32
	var nY, nZ, n0, vf, vg, vh, be, vi, n1, n2, vj, vk, aJ, n3, n4, vl int32
	var n5, Y, vm, vn, vo, n6, vp, n7, gG, vq, vr, gH, ew, n8, n9, oa int32
	var ob, gI, oc, od, oe, gJ, of, og, e, f, g, oh, vs, c6, oi, oj int32
	var c7, ok, ex, ey, vt, vu, ol, aA, om, on, oo, vv, op, oq, or, os int32
	var ot, gK, ou, vw, ov, vx, v, ow, ox, c8, bt, gL, gM, aV, vy, cf int32
	var oy, bu, oz, oA, bv, gN, gO, gP, aW, vz, cg, oB, bw, oC, gQ, ch int32
	var vA, oD, vB, al, vC, vD, vE, oE, vF, oF, gR, vG, vH, gS, ez, oG int32
	var oH, oI, eA, bx, eB, eC, aX, vI, ci, oJ, by, oK, oL, am, vJ, vK int32
	var vL, oM, vM, oN, gT, vN, vO, gU, eD, oO, oP, bz, oQ, oR, oS, oT int32
	var vP, c9, oU, oV, da, oW, eE, eF, vQ, vR, oX, aB, oY, oZ, o0, vS int32
	var o1, o2, o3, o4, o5, gV, o6, vT, o7, vU, w, o8, o9, db, bA, gW int32
	var gX, aY, vV, cj, pa, bB, pb, pc, bC, gY, gZ, g0, aZ, vW, ck, pd int32
	var bD, pe, g1, cl, vX, pf, vY, an, vZ, v0, v1, pg, v2, ph, g2, v3 int32
	var v4, g3, eG, pi, pj, pk, eH, bE, eI, eJ, a0, v5, cm, pl, bF, pm int32
	var pn, ao, v6, v7, v8, po, v9, pp, g4, wa, wb, g5, eK, pq, pr, bG int32
	var ps, pt, pu, pv, wc, bH, pw, px, dc, py, eL, eM, wd, we, pz, aC int32
	var pA, pB, pC, wf, pD, pE, pF, pG, pH, g6, pI, wg, pJ, wh, k, pK int32
	var pL, eN, bI, eO, pM, bf, wi, cn, pN, bJ, pO, pP, co, g7, eP, pQ int32
	var bg, wj, cp, pR, bK, pS, g8, bL, wk, pT, wl, g9, ap, pU, pV, pW int32
	var ha, dd, pX, de, pY, wm, hb, wn, bM, pZ, hc, p0, p1, p2, hd, df int32
	var eQ, eR, eS, cq, wo, wp, wq, N, wr, p3, p4, ws, wt, he, wu, wv int32
	var ww, wx, O, p5, p6, wy, p7, P, wz, wA, wB, p8, wC, p9, hf, wD int32
	var wE, hg, eT, qa, qb, qc, eU, bN, cr, z, qd, bh, wF, cs, qe, bO int32
	var qf, qg, qh, qi, qj, hh, dg, qk, dh, ql, wG, hi, wH, bP, qm, hj int32
	var qn, qo, qp, hk, di, eV, eW, eX, ct, wI, wJ, wK, Q, wL, qq, qr int32
	var wM, wN, hl, wO, wP, wQ, wR, R, qs, qt, wS, qu, S, wT, wU, wV int32
	var qv, wW, qw, hm, wX, wY, hn, eY, qx, qy, bQ, qz, a1, qA, qB, qC int32
	var qD, qE, eZ int32
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bR = int32(uint32(aK)>>2) & 7
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto di
	}
	if -1 < l2 {
		n = l2
		goto dj
	}
	qF = base.I32_div_s(b+-1, int32(2))
	n = qF + 1
dj:
	switch bR + -1 {
	default:
	case 1:
		goto dk
	case 2:
		goto dl
	case 3:
		goto dm
	}
	ho = aK & 32
	if aK&64 == 0 {
		goto dn
	}
	if ho == 0 {
		goto do
	}
	cu = l0 + 20
dp:
	hp = 11
	if n < hp {
		goto dq
	}
	hq = hp
dr:
	cv = hq + 1
	if -1 < cv {
		goto ds
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	o = 0
aU:
	if o != 0 {
		goto dt
	}
	return 0
J:
	Fn2144(m, eZ)
	a = m.M
	return 0
h:
	qD = *(*int32)(unsafe.Add(a, uint32(o)))
	if qD <= 1073741823 {
		goto du
	}
	return 0
aV:
	Fn2144(m, qC)
	a = m.M
	goto h
dn:
	pv = l0 + 28
	if ho != 0 {
		bH = pv
		goto dv
	}
	wc = *(*int32)(unsafe.Add(a, uint32(pv)))
	bH = wc
dv:
	pw = 11
	if n < pw {
		goto dw
	}
	px = pw
dx:
	dc = px + 1
	if -1 < dc {
		goto dy
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	k = 0
aW:
	if k != 0 {
		goto dz
	}
	return 0
dk:
	if aK&32 == 0 {
		goto dA
	}
	if aK&64 != 0 {
		goto dB
	}
	oT = 28
dC:
	c9 = l0 + oT
dD:
	oU = 11
	if n < oU {
		goto dE
	}
	oV = oU
dF:
	da = oV + 1
	if -1 < da {
		goto dG
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	w = 0
aX:
	if w != 0 {
		goto dH
	}
	return 0
dm:
	if aK&32 == 0 {
		goto dI
	}
	if aK&64 != 0 {
		goto dJ
	}
	oh = 28
dK:
	c6 = l0 + oh
dL:
	oi = 11
	if n < oi {
		goto dM
	}
	oj = oi
dN:
	c7 = oj + 1
	if -1 < c7 {
		goto dO
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	v = 0
aY:
	if v != 0 {
		goto dP
	}
	return 0
dl:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	e7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	dr = int32(uint32(e7)>>2) & 7
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if -1 < l2 {
		h = l2
		goto aZ
	}
	if x != 0 {
		goto dQ
	}
	h = 0
aZ:
	if uint32(bR) < uint32(dr) {
		goto dR
	}
	if x <= b {
		goto dS
	}
dR:
	e8 = 1
	im = 0
	ds = *(*int32)(unsafe.Add(a, _consts[0]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	if dt == im {
		goto dT
	}
	ri = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1]))) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[2]))) = rj + -1
	Fn2197(m, dt)
	a = m.M
	aF = dt
dU:
	io = Fn2363(m, e8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF+12))) = io
	if io != 0 {
		goto dV
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ip {
		goto a0
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iq
	if iq != 0 {
		goto a0
	}
	Fn2144(m, aF)
	a = m.M
a0:
	rk = Fn4137(m)
	a = m.M
	ir = rk
dW:
	du = ir
dX:
	if du != 0 {
		goto dY
	}
	return 0
do:
	qG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cu = qG
	goto dp
dt:
	if 1 <= n {
		goto dZ
	}
	hD = 0
	dp = hD
	bl = hD
d0:
	if dp < b {
		goto d1
	}
	bn = bl
t:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bn
	return o
dq:
	hq = n
	goto dr
ds:
	hr = 0
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	if dk == hr {
		goto d2
	}
	qH = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1]))) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2]))) = qI + -1
	Fn2197(m, dk)
	a = m.M
	aq = dk
d3:
	if cv != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 0
d5:
	hx = *(*int32)(unsafe.Add(a, _consts[0]))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+3836)))
	hz = hy + 4
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	e0 = aq + -8
	*(*int32)(unsafe.Add(a, uint32(hA))) = e0
	hB = aq + -4
	qK = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hA | qK&3
	*(*int32)(unsafe.Add(a, uint32(aq+16))) = cv
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = cv
	hC = hx + 3824
	qL = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = qL + 1
	*(*int32)(unsafe.Add(a, uint32(e0))) = hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = e0
	o = aq
	goto aU
a1:
	o = hw
	goto aU
d2:
	hs = Fn4220(m, 20187664)
	a = m.M
	if hs == 0 {
		hw = hr
		goto a1
	}
	aq = hs
	goto d3
d4:
	ht = Fn2363(m, cv, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = ht
	if ht != 0 {
		goto d5
	}
	hu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hu {
		goto a2
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hv
	if hv != 0 {
		goto a2
	}
	Fn2144(m, aq)
	a = m.M
a2:
	qJ = Fn4137(m)
	a = m.M
	hw = qJ
	goto a1
dZ:
	hE = 0
	dl = hE
	bi = hE
d6:
	if b <= dl {
		bT = dl
		goto a3
	}
	dm = dl
d7:
	hF = int32(*(*int8)(unsafe.Add(a, uint32(cu+dm))))
	a2 = hF & 255
	if hF < 0 {
		goto d8
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))))
	hH = qM
d9:
	if hH == 0 {
		bT = dm
		goto a3
	}
	hI = dm + 1
	if b != hI {
		dm = hI
		goto d7
	}
	bn = bi
	goto t
ea:
	dp = bV
	bl = n
	goto d0
a3:
	if bT == b {
		bn = bi
		goto t
	}
	e1 = bT + 1
	if b <= e1 {
		bV = e1
		goto a4
	}
	dn = e1
eb:
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(cu+dn))))
	a3 = hJ & 255
	if hJ < 0 {
		goto ec
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[3]))))
	hL = qN
ed:
	if hL != 0 {
		bV = dn
		goto a4
	}
	e2 = dn + 1
	if e2 < b {
		dn = e2
		goto eb
	}
	bV = e2
a4:
	if bT != 0 {
		goto Q
	}
	if bV != b {
		goto Q
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if qO != 20225472 {
		goto Q
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hM {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hM + 1
ee:
	qP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = l0
	bn = bi + 1
	goto t
d8:
	bS = 1
	if 5759 < a2 {
		goto ef
	}
	hG = a2 + -9
	if 23 < uint32(hG) {
		goto a5
	}
	if int32(1)<<(uint(hG)%32)&16252959 == 0 {
		goto a5
	}
	bj = bS
u:
	hH = bj
	goto d9
R:
	bj = 0
	goto u
a5:
	if a2 == 133 {
		bj = bS
		goto u
	}
	if a2 == 160 {
		bj = bS
		goto u
	}
	goto R
ef:
	switch a2 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bj = bS
		goto u
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto R
	default:
	}
	if a2 == 5760 {
		bj = bS
		goto u
	}
	if a2 == 12288 {
		bj = bS
		goto u
	}
	goto R
ec:
	bU = 1
	if 5759 < a3 {
		goto eg
	}
	hK = a3 + -9
	if 23 < uint32(hK) {
		goto a6
	}
	if int32(1)<<(uint(hK)%32)&16252959 == 0 {
		goto a6
	}
	bk = bU
v:
	hL = bk
	goto ed
S:
	bk = 0
	goto v
a6:
	if a3 == 133 {
		bk = bU
		goto v
	}
	if a3 == 160 {
		bk = bU
		goto v
	}
	goto S
eg:
	switch a3 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bk = bU
		goto v
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto S
	default:
	}
	if a3 == 5760 {
		bk = bU
		goto v
	}
	if a3 == 12288 {
		bk = bU
		goto v
	}
	goto S
Q:
	hN = cu + bT
	aL = bV - bT
	if aL != 1 {
		goto eh
	}
	hO = int32(*(*int8)(unsafe.Add(a, uint32(hN))))
	hP = hO & 255
	if hO < 0 {
		goto ei
	}
	hQ = hP*24 + 20302276
ej:
	T = hQ
a7:
	if 11 < uint32(bi) {
		goto ek
	}
	qX = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(qX+bi<<2))) = T
T:
	h1 = bi + 1
	if h1 != n {
		dl = bV
		bi = h1
		goto d6
	}
	goto ea
eh:
	if aL != 0 {
		goto el
	}
	aD = 20275416
K:
	if aD == 0 {
		goto h
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	if hU&32 == 0 {
		goto em
	}
	if hU&64 != 0 {
		goto en
	}
	hV = 28
eo:
	hW = aD + hV
ep:
	if aL == 0 {
		T = aD
		goto a7
	}
	base.MemoryCopy(m, hW, hN, aL)
	T = aD
	goto a7
ei:
	hQ = hP<<5 + 20301252
	goto ej
el:
	hR = 1
	if !(-1 < aL) {
		qQ = 0
		qR = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, qR, 16786371)
		a = m.M
		aD = qQ
		goto K
	}
	if !(uint32(aL) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(hR))%32)))) {
		qS = Fn4137(m)
		a = m.M
		aD = qS
		goto K
	}
	a4 = Fn2372(m, 20+hR*(aL+1))
	a = m.M
	if a4 == 0 {
		qT = Fn4137(m)
		a = m.M
		aD = qT
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a4+4))) = 20225472
	hS = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < hS {
		goto eq
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = hS + 1
eq:
	Fn2197(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a4+8))) = aL
	hT = a4 + 16
	qU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = qU&-256 | 4 | 64 | 32
	qV = 0
	*(*uint8)(unsafe.Add(a, uint32(a4+20+aL))) = uint8(qV)
	aD = a4
	goto K
em:
	qW = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	hW = qW
	goto ep
en:
	hV = 20
	goto eo
ek:
	if T == 0 {
		goto a8
	}
	qY = *(*int32)(unsafe.Add(a, uint32(o+4)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY+84)))
	if qZ&33554432 == 0 {
		goto a8
	}
	hX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hX {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = hX + 1
er:
	q0 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	hY = o + 8
	e3 = *(*int32)(unsafe.Add(a, uint32(hY)))
	if q0 <= e3 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = e3 + 1
	q1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(q1+e3<<2))) = T
	e4 = 0
a9:
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if e4 == 0 {
		goto et
	}
	if 1073741823 < do {
		goto h
	}
	hZ = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hZ
	if hZ != 0 {
		goto h
	}
	qC = T
	goto aV
a8:
	Fn4147(m, 16960581, 569)
	a = m.M
	e4 = -1
	goto a9
es:
	q2 = Fn1566(m, o, T)
	a = m.M
	e4 = q2
	goto a9
et:
	if 1073741823 < do {
		goto T
	}
	h0 = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h0
	if h0 != 0 {
		goto T
	}
	Fn2144(m, T)
	a = m.M
	goto T
d1:
	cw = cu + dp
	Z = b - dp
eu:
	h2 = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	a5 = h2 & 255
	if h2 < 0 {
		goto ev
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))))
	h4 = q3
ew:
	if h4 == 0 {
		goto ex
	}
	h5 = Z + -1
	if h5 != 0 {
		cw = cw + 1
		Z = h5
		goto eu
	}
	bn = bl
	goto t
ex:
	if Z != 0 {
		goto ey
	}
	bn = bl
	goto t
ev:
	bW = 1
	if 5759 < a5 {
		goto ez
	}
	h3 = a5 + -9
	if 23 < uint32(h3) {
		goto ba
	}
	if int32(1)<<(uint(h3)%32)&16252959 == 0 {
		goto ba
	}
	bm = bW
w:
	h4 = bm
	goto ew
U:
	bm = 0
	goto w
ba:
	if a5 == 133 {
		bm = bW
		goto w
	}
	if a5 == 160 {
		bm = bW
		goto w
	}
	goto U
ez:
	switch a5 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bm = bW
		goto w
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto U
	default:
	}
	if a5 == 5760 {
		bm = bW
		goto w
	}
	if a5 == 12288 {
		bm = bW
		goto w
	}
	goto U
ey:
	if Z != 1 {
		goto eA
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	h7 = h6 & 255
	if h6 < 0 {
		goto eB
	}
	h8 = h7*24 + 20302276
eC:
	U = h8
bb:
	if 11 < bl {
		goto eD
	}
	rb = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(rb+bl<<2))) = U
V:
	bn = bl + 1
	goto t
eA:
	if Z != 0 {
		goto eE
	}
	aE = 20275416
L:
	if aE == 0 {
		goto h
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if ic&32 == 0 {
		goto eF
	}
	if ic&64 != 0 {
		goto eG
	}
	id = 28
eH:
	ie = aE + id
eI:
	if Z == 0 {
		U = aE
		goto bb
	}
	base.MemoryCopy(m, ie, cw, Z)
	U = aE
	goto bb
eB:
	h8 = h7<<5 + 20301252
	goto eC
eE:
	h9 = 1
	if !(-1 < Z) {
		q4 = 0
		q5 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, q5, 16786371)
		a = m.M
		aE = q4
		goto L
	}
	if !(uint32(Z) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(h9))%32)))) {
		q6 = Fn4137(m)
		a = m.M
		aE = q6
		goto L
	}
	a6 = Fn2372(m, 20+h9*(Z+1))
	a = m.M
	if a6 == 0 {
		q7 = Fn4137(m)
		a = m.M
		aE = q7
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = 20225472
	ia = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < ia {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = ia + 1
eJ:
	Fn2197(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = Z
	ib = a6 + 16
	q8 = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = q8&-256 | 4 | 64 | 32
	q9 = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+20+Z))) = uint8(q9)
	aE = a6
	goto L
eF:
	ra = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	ie = ra
	goto eI
eG:
	id = 20
	goto eH
eD:
	if U == 0 {
		goto bc
	}
	rc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	rd = *(*int32)(unsafe.Add(a, uint32(rc+84)))
	if rd&33554432 == 0 {
		goto bc
	}
	ig = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ig {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ig + 1
eK:
	re = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ih = o + 8
	e5 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if re <= e5 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = e5 + 1
	rf = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(rf+e5<<2))) = U
	e6 = 0
bd:
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if e6 == 0 {
		goto eM
	}
	if 1073741823 < dq {
		goto h
	}
	ii = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ii
	if ii == 0 {
		qC = U
		goto aV
	}
	goto h
bc:
	Fn4147(m, 16960581, 569)
	a = m.M
	e6 = -1
	goto bd
eL:
	rg = Fn1566(m, o, U)
	a = m.M
	e6 = rg
	goto bd
eM:
	if 1073741823 < dq {
		goto V
	}
	ij = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ij
	if ij != 0 {
		goto V
	}
	Fn2144(m, U)
	a = m.M
	goto V
dQ:
	rh = base.I32_div_s(b, x)
	ik = rh + 1
	if ik < 0 {
		goto eN
	}
	il = ik
eO:
	h = il
	goto aZ
eN:
	il = b
	goto eO
dS:
	if aK&32 == 0 {
		goto eP
	}
	if aK&64 != 0 {
		goto eQ
	}
	iz = 28
eR:
	l = l0 + iz
eS:
	if e7&32 == 0 {
		goto eT
	}
	if e7&64 != 0 {
		goto eU
	}
	iA = 28
eV:
	fa = l1 + iA
eW:
	d = base.B2i32(dr == bR)
	if dr == bR {
		c = fa
		goto be
	}
	iB = Fn3152(m, dr, fa, x, bR)
	a = m.M
	if iB != 0 {
		c = iB
		goto be
	}
	return 0
dY:
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iy {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iy + 1
eX:
	rn = *(*int32)(unsafe.Add(a, uint32(du+12)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = l0
	return du
dV:
	is = *(*int32)(unsafe.Add(a, _consts[0]))
	it = *(*int32)(unsafe.Add(a, uint32(is+3836)))
	iu = it + 4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	e9 = aF + -8
	*(*int32)(unsafe.Add(a, uint32(iv))) = e9
	iw = aF + -4
	rl = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv | rl&3
	*(*int32)(unsafe.Add(a, uint32(aF+16))) = e8
	*(*int32)(unsafe.Add(a, uint32(aF+8))) = e8
	ix = is + 3824
	rm = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = rm + 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = it
	*(*int32)(unsafe.Add(a, uint32(iu))) = e9
	du = aF
	goto dX
dT:
	in = Fn4220(m, 20187664)
	a = m.M
	if in == 0 {
		ir = im
		goto dW
	}
	aF = in
	goto dU
eP:
	ro = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = ro
	goto eS
eQ:
	iz = 20
	goto eR
eT:
	rp = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fa = rp
	goto eW
eU:
	iA = 20
	goto eV
be:
	aM = 0
	switch bR + -1 {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
		e = c
		f = aM
		g = d
	case 3:
		goto e0
	}
a:
	if g != 0 {
		goto e1
	}
	Fn2365(m, e)
	a = m.M
e1:
	return f
i:
	gJ = 0
	of = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < of {
		e = c
		f = gJ
		g = d
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = og
	if og != 0 {
		e = c
		f = gJ
		g = d
		goto a
	}
	Fn2144(m, p)
	a = m.M
	e = c
	f = gJ
	g = d
	goto a
bf:
	Fn2144(m, oe)
	a = m.M
	goto i
e2:
	nr = 11
	if h < nr {
		goto e3
	}
	ns = nr
e4:
	c3 = ns + 1
	if -1 < c3 {
		goto e5
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	u = 0
bg:
	if u == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if h < 1 {
		nU = 0
		goto bh
	}
	gB = 0
	ce = gB
	gC = gB
	c4 = gB
e6:
	gD = l + ce
	az = Fn3158(m, gD, b-ce, c, x, 1)
	a = m.M
	if az < 0 {
		goto e7
	}
	if az != 1 {
		goto e8
	}
	nF = int32(*(*int8)(unsafe.Add(a, uint32(gD))))
	nG = nF & 255
	if nF < 0 {
		goto e9
	}
	nH = nG*24 + 20302276
fa:
	X = nH
bi:
	if 11 < uint32(c4) {
		goto fb
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(u7+gC))) = X
W:
	nS = ce + x + az
	nT = c4 + 1
	if h != nT {
		ce = nS
		gC = gC + 4
		c4 = nT
		goto e6
	}
	ev = nS
	c5 = h
bj:
	nW = l + ev
	aU = b - ev
	if aU != 1 {
		goto fc
	}
	nX = int32(*(*int8)(unsafe.Add(a, uint32(nW))))
	nY = nX & 255
	if nX < 0 {
		goto fd
	}
	nZ = nY*24 + 20302276
fe:
	Y = nZ
bk:
	if 11 < c5 {
		goto ff
	}
	vm = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(vm+c5<<2))) = Y
X:
	oa = c5 + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = oa
	e = c
	f = u
	g = d
	goto a
bl:
	switch x {
	case 0:
		goto fh
	case 1:
		goto fi
	default:
	}
	mj = 11
	if h < mj {
		goto fj
	}
	mk = mj
fk:
	cU = mk + 1
	if -1 < cU {
		goto fl
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	j = 0
bm:
	if j == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if h < 1 {
		mS = 0
		goto bn
	}
	mx = 0
	ca = mx
	cb = mx
fm:
	cV = l + ca
	y = Fn3155(m, cV, b-ca, c, x, -1, 1)
	a = m.M
	if y < 0 {
		goto fn
	}
	switch y {
	case 0:
		I = 20275416
		goto Y
	case 1:
		goto fo
	default:
	}
	gh = cV + y
	cW = cV
fp:
	mB = 127
	if uint32(gh) <= uint32(cW) {
		br = mB
		goto bo
	}
	if cW&3 == 0 {
		goto fq
	}
	gi = cW
fr:
	ui = int32(*(*int8)(unsafe.Add(a, uint32(gi))))
	if -1 < ui {
		cW = gi + 1
		goto fp
	}
fs:
	br = 255
bo:
	if y != 0 {
		goto ft
	}
	H = 20275416
b:
	if H == 0 {
		aO = c
		aP = d
		aQ = j
		goto j
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if mJ&32 == 0 {
		goto fu
	}
	if mJ&64 != 0 {
		goto fv
	}
	mK = 28
fw:
	mL = H + mK
fx:
	if y == 0 {
		I = H
		goto Y
	}
	base.MemoryCopy(m, mL, cV, y)
	I = H
Y:
	if 11 < uint32(cb) {
		goto fy
	}
	uu = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uu+cb<<2))) = I
Z:
	mQ = ca + x + y
	mR = cb + 1
	if mR != h {
		ca = mQ
		cb = mR
		goto fm
	}
	en = mQ
	cZ = h
bp:
	gp = l + en
	ak = b - en
	switch ak {
	case 0:
		L = 20275416
		goto aa
	case 1:
		goto fz
	default:
	}
	gq = l + b
	c0 = gp
fA:
	mX = 127
	if uint32(gq) <= uint32(c0) {
		bs = mX
		goto bq
	}
	if c0&3 == 0 {
		goto fB
	}
	gr = c0
fC:
	uD = int32(*(*int8)(unsafe.Add(a, uint32(gr))))
	if -1 < uD {
		c0 = gr + 1
		goto fA
	}
fD:
	bs = 255
bq:
	if ak != 0 {
		goto fE
	}
	K = 20275416
c:
	if K == 0 {
		aO = c
		aP = d
		aQ = j
		goto j
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if m5&32 == 0 {
		goto fF
	}
	if m5&64 != 0 {
		goto fG
	}
	m6 = 28
fH:
	m7 = K + m6
fI:
	if ak == 0 {
		L = K
		goto aa
	}
	base.MemoryCopy(m, m7, gp, ak)
	L = K
aa:
	if 11 < cZ {
		goto fJ
	}
	uP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uP+cZ<<2))) = L
ab:
	nc = c
	nd = cZ + 1
	ne = d
	gx = j
fK:
	*(*int32)(unsafe.Add(a, uint32(gx+8))) = nd
	e = nc
	f = gx
	g = ne
	goto a
eZ:
	switch x {
	case 0:
		goto fL
	case 1:
		goto fM
	default:
	}
	kO = 11
	if h < kO {
		goto fN
	}
	kP = kO
fO:
	cI = kP + 1
	if -1 < cI {
		goto fP
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	t = 0
br:
	if t == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if h < 1 {
		la = 0
		goto bs
	}
	fN = 0
	b5 = fN
	cJ = fN
	fO = fN
fQ:
	k2 = 1
	k3 = l + b5<<(uint(k2)%32)
	fP = Fn3153(m, k3, b-b5, c, x, -1, k2)
	a = m.M
	if fP < 0 {
		goto fR
	}
	ag = Fn3057(m, k3, fP)
	a = m.M
	if ag == 0 {
		goto k
	}
	if 11 < uint32(cJ) {
		goto fS
	}
	tb = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(tb+fO))) = ag
ac:
	k8 = b5 + x + fP
	k9 = cJ + 1
	if h != k9 {
		b5 = k8
		cJ = k9
		fO = fO + 4
		goto fQ
	}
	d1 = k8
	cK = h
bt:
	ah = Fn3057(m, l+d1<<1, b-d1)
	a = m.M
	if ah == 0 {
		goto k
	}
	if 11 < cK {
		goto fT
	}
	tj = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(tj+cK<<2))) = ah
ad:
	lg = cK + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = lg
	e = c
	f = t
	g = d
	goto a
e0:
	switch x {
	case 0:
		goto fV
	case 1:
		goto fW
	default:
	}
	jO = 11
	if h < jO {
		goto fX
	}
	jP = jO
fY:
	cC = jP + 1
	if -1 < cC {
		goto fZ
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	r = 0
bu:
	if r == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if h < 1 {
		j9 = 0
		goto bv
	}
	fu = 0
	b2 = fu
	cD = fu
	fv = fu
f0:
	j2 = l + b2<<2
	fw = Fn3154(m, j2, b-b2, c, x, -1, 1)
	a = m.M
	if fw < 0 {
		goto f1
	}
	ac = Fn3058(m, j2, fw)
	a = m.M
	if ac == 0 {
		goto l
	}
	if 11 < uint32(cD) {
		goto f2
	}
	sv = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(sv+fv))) = ac
ae:
	j7 = b2 + x + fw
	j8 = cD + 1
	if h != j8 {
		b2 = j7
		cD = j8
		fv = fv + 4
		goto f0
	}
	dO = j7
	cE = h
bw:
	ad = Fn3058(m, l+dO<<2, b-dO)
	a = m.M
	if ad == 0 {
		goto l
	}
	if 11 < cE {
		goto f3
	}
	sD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(sD+cE<<2))) = ad
af:
	kf = cE + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = kf
	e = c
	f = r
	g = d
	goto a
eY:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if rq&64 == 0 {
		goto bl
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if rr&64 == 0 {
		goto bl
	}
	switch x {
	case 0:
		goto f5
	case 1:
	default:
		goto e2
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	iC = 11
	if h < iC {
		goto f6
	}
	iD = iC
f7:
	cx = iD + 1
	if -1 < cx {
		goto f8
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	p = 0
bx:
	if p == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if 1 <= h {
		goto f9
	}
	iQ = 0
	bZ = iQ
	a8 = iQ
ag:
	if a8 != 0 {
		goto by
	}
	rO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if rO != 20225472 {
		goto by
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i7 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i7 + 1
ga:
	rP = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(rP))) = l0
	fj = 1
bz:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = fj
	e = c
	f = p
	g = d
	goto a
f5:
	rs = 0
	rt = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, rt, 16862115)
	a = m.M
	e = c
	f = rs
	g = d
	goto a
f6:
	iD = h
	goto f7
f8:
	iE = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	if dw == iE {
		goto gb
	}
	rv = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1]))) = rv
	rw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2]))) = rw + -1
	Fn2197(m, dw)
	a = m.M
	ar = dw
gc:
	if cx != 0 {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
ge:
	iK = *(*int32)(unsafe.Add(a, _consts[0]))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+3836)))
	iM = iL + 4
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	fb = ar + -8
	*(*int32)(unsafe.Add(a, uint32(iN))) = fb
	iO = ar + -4
	ry = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iN | ry&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = cx
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = cx
	iP = iK + 3824
	rz = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = rz + 1
	*(*int32)(unsafe.Add(a, uint32(fb))) = iL
	*(*int32)(unsafe.Add(a, uint32(iM))) = fb
	p = ar
	goto bx
bA:
	p = iJ
	goto bx
gb:
	iF = Fn4220(m, 20187664)
	a = m.M
	if iF == 0 {
		iJ = iE
		goto bA
	}
	ar = iF
	goto gc
gd:
	iG = Fn2363(m, cx, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = iG
	if iG != 0 {
		goto ge
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iH {
		goto bB
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iI
	if iI != 0 {
		goto bB
	}
	Fn2144(m, ar)
	a = m.M
bB:
	rx = Fn4137(m)
	a = m.M
	iJ = rx
	goto bA
f9:
	dx = 0
	fc = h
	dy = dx
	cy = dx
	bX = dx
gf:
	if dy < b {
		goto gg
	}
	dA = cy
	fg = dy
	dB = bX
gh:
	if b <= fg {
		bZ = dA
		a8 = dB
		goto ag
	}
	if base.B2i32(fc < 2) == 0 {
		fc = fc + -1
		dy = fg
		cy = dA
		bX = dB
		goto gf
	}
	bZ = dA
	a8 = dB
	goto ag
gg:
	bY = dy + 1
gi:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(l+bY+-1))))
	if rA != ru&255 {
		goto gj
	}
	iR = l + cy
	fd = bY - cy
	if fd != 2 {
		goto gk
	}
	iS = int32(*(*int8)(unsafe.Add(a, uint32(iR))))
	iT = iS & 255
	if iS < 0 {
		goto gl
	}
	iU = iT*24 + 20302276
gm:
	V = iU
bC:
	if 11 < bX {
		goto gn
	}
	rI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(rI+bX<<2))) = V
ah:
	dA = bY
	fg = bY
	dB = bX + 1
	goto gh
gp:
	bZ = cy
	a8 = bX
	goto ag
gj:
	i5 = 1
	i6 = bY + i5
	if dx-b+i6 != i5 {
		bY = i6
		goto gi
	}
	goto gp
gk:
	bo = fd + -1
	if bo != 0 {
		goto gq
	}
	aG = 20275416
M:
	if aG == 0 {
		goto i
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if iY&32 == 0 {
		goto gr
	}
	if iY&64 != 0 {
		goto gs
	}
	iZ = 28
gt:
	i0 = aG + iZ
gu:
	if bo == 0 {
		V = aG
		goto bC
	}
	base.MemoryCopy(m, i0, iR, bo)
	V = aG
	goto bC
gl:
	iU = iT<<5 + 20301252
	goto gm
gq:
	iV = 1
	if !(-1 < bo) {
		rB = 0
		rC = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, rC, 16786371)
		a = m.M
		aG = rB
		goto M
	}
	if !(uint32(bo) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(iV))%32)))) {
		rD = Fn4137(m)
		a = m.M
		aG = rD
		goto M
	}
	a7 = Fn2372(m, 20+iV*(fd+0))
	a = m.M
	if a7 == 0 {
		rE = Fn4137(m)
		a = m.M
		aG = rE
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(a7+4))) = 20225472
	iW = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < iW {
		goto gv
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = iW + 1
gv:
	Fn2197(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = bo
	iX = a7 + 16
	rF = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = rF&-256 | 4 | 64 | 32
	rG = 0
	*(*uint8)(unsafe.Add(a, uint32(a7+20+bo))) = uint8(rG)
	aG = a7
	goto M
gr:
	rH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	i0 = rH
	goto gu
gs:
	iZ = 20
	goto gt
gn:
	if V == 0 {
		goto bD
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ+84)))
	if rK&33554432 == 0 {
		goto bD
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i1 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = i1 + 1
gw:
	rL = *(*int32)(unsafe.Add(a, uint32(p+16)))
	i2 = p + 8
	fe = *(*int32)(unsafe.Add(a, uint32(i2)))
	if rL <= fe {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = fe + 1
	rM = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(rM+fe<<2))) = V
	ff = 0
bE:
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	if ff == 0 {
		goto gy
	}
	if 1073741823 < dz {
		goto i
	}
	i3 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i3
	if i3 != 0 {
		goto i
	}
	oe = V
	goto bf
bD:
	Fn4147(m, 16960581, 569)
	a = m.M
	ff = -1
	goto bE
gx:
	rN = Fn1566(m, p, V)
	a = m.M
	ff = rN
	goto bE
gy:
	if 1073741823 < dz {
		goto ah
	}
	i4 = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i4
	if i4 != 0 {
		goto ah
	}
	Fn2144(m, V)
	a = m.M
	goto ah
by:
	if b < bZ {
		fj = a8
		goto bz
	}
	i8 = l + bZ
	aN = b - bZ
	if aN != 1 {
		goto gz
	}
	i9 = int32(*(*int8)(unsafe.Add(a, uint32(i8))))
	ja = i9 & 255
	if i9 < 0 {
		goto gA
	}
	jb = ja*24 + 20302276
gB:
	W = jb
bF:
	if 11 < a8 {
		goto gC
	}
	rX = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(rX+a8<<2))) = W
ai:
	fj = a8 + 1
	goto bz
gz:
	if aN != 0 {
		goto gD
	}
	aH = 20275416
N:
	if aH == 0 {
		goto i
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if jf&32 == 0 {
		goto gE
	}
	if jf&64 != 0 {
		goto gF
	}
	jg = 28
gG:
	jh = aH + jg
gH:
	if aN == 0 {
		W = aH
		goto bF
	}
	base.MemoryCopy(m, jh, i8, aN)
	W = aH
	goto bF
gA:
	jb = ja<<5 + 20301252
	goto gB
gD:
	jc = 1
	if !(-1 < aN) {
		rQ = 0
		rR = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, rR, 16786371)
		a = m.M
		aH = rQ
		goto N
	}
	if !(uint32(aN) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(jc))%32)))) {
		rS = Fn4137(m)
		a = m.M
		aH = rS
		goto N
	}
	a9 = Fn2372(m, 20+jc*(aN+1))
	a = m.M
	if a9 == 0 {
		rT = Fn4137(m)
		a = m.M
		aH = rT
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a9+4))) = 20225472
	jd = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < jd {
		goto gI
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = jd + 1
gI:
	Fn2197(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a9+8))) = aN
	je = a9 + 16
	rU = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(je))) = rU&-256 | 4 | 64 | 32
	rV = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+20+aN))) = uint8(rV)
	aH = a9
	goto N
gE:
	rW = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	jh = rW
	goto gH
gF:
	jg = 20
	goto gG
gC:
	if W == 0 {
		goto bG
	}
	rY = *(*int32)(unsafe.Add(a, uint32(p+4)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY+84)))
	if rZ&33554432 == 0 {
		goto bG
	}
	ji = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ji {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ji + 1
gJ:
	r0 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	jj = p + 8
	fh = *(*int32)(unsafe.Add(a, uint32(jj)))
	if r0 <= fh {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(jj))) = fh + 1
	r1 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(r1+fh<<2))) = W
	fi = 0
bH:
	dC = *(*int32)(unsafe.Add(a, uint32(W)))
	if fi == 0 {
		goto gL
	}
	if 1073741823 < dC {
		goto i
	}
	jk = dC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jk
	if jk == 0 {
		oe = W
		goto bf
	}
	goto i
bG:
	Fn4147(m, 16960581, 569)
	a = m.M
	fi = -1
	goto bH
gK:
	r2 = Fn1566(m, p, W)
	a = m.M
	fi = r2
	goto bH
gL:
	if 1073741823 < dC {
		goto ai
	}
	jl = dC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jl
	if jl != 0 {
		goto ai
	}
	Fn2144(m, W)
	a = m.M
	goto ai
m:
	fC = 0
	kk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kk {
		e = c
		f = fC
		g = d
		goto a
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kl
	if kl != 0 {
		e = c
		f = fC
		g = d
		goto a
	}
	Fn2144(m, q)
	a = m.M
	e = c
	f = fC
	g = d
	goto a
bI:
	Fn2144(m, kj)
	a = m.M
	goto m
fW:
	r5 = *(*int32)(unsafe.Add(a, uint32(c)))
	jm = 11
	if h < jm {
		goto gM
	}
	jn = jm
gN:
	cz = jn + 1
	if -1 < cz {
		goto gO
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	q = 0
bJ:
	if q == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if 1 <= h {
		goto gP
	}
	jA = 0
	b1 = jA
	ba = jA
aj:
	if ba != 0 {
		goto bK
	}
	si = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if si != 20225472 {
		goto bK
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jJ {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ + 1
gQ:
	sj = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = l0
	fs = 1
bL:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = fs
	e = c
	f = q
	g = d
	goto a
fV:
	r3 = 0
	r4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, r4, 16862115)
	a = m.M
	e = c
	f = r3
	g = d
	goto a
gM:
	jn = h
	goto gN
gO:
	jo = 0
	dD = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	if dE == jo {
		goto gR
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1]))) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[2]))) = r7 + -1
	Fn2197(m, dE)
	a = m.M
	as = dE
gS:
	if cz != 0 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
gU:
	ju = *(*int32)(unsafe.Add(a, _consts[0]))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+3836)))
	jw = jv + 4
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	fk = as + -8
	*(*int32)(unsafe.Add(a, uint32(jx))) = fk
	jy = as + -4
	r9 = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jx | r9&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = cz
	*(*int32)(unsafe.Add(a, uint32(as+8))) = cz
	jz = ju + 3824
	sa = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = sa + 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = jv
	*(*int32)(unsafe.Add(a, uint32(jw))) = fk
	q = as
	goto bJ
bM:
	q = jt
	goto bJ
gR:
	jp = Fn4220(m, 20187664)
	a = m.M
	if jp == 0 {
		jt = jo
		goto bM
	}
	as = jp
	goto gS
gT:
	jq = Fn2363(m, cz, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jq
	if jq != 0 {
		goto gU
	}
	jr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jr {
		goto bN
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = js
	if js != 0 {
		goto bN
	}
	Fn2144(m, as)
	a = m.M
bN:
	r8 = Fn4137(m)
	a = m.M
	jt = r8
	goto bM
gP:
	dF = 0
	cA = dF
	fl = h
	cB = dF
	b0 = dF
gV:
	if b <= cA {
		fp = cA
		dI = cB
		dJ = b0
		goto gW
	}
	fm = l + cA<<2
	dG = 0 - cA
gX:
	sb = *(*int32)(unsafe.Add(a, uint32(fm)))
	if sb != r5 {
		goto gY
	}
	jB = 0
	aa = Fn3058(m, l+cB<<2, jB-(cB+dG))
	a = m.M
	if aa == jB {
		goto m
	}
	if 11 < b0 {
		goto gZ
	}
	sc = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(sc+b0<<2))) = aa
ak:
	jG = 1
	jH = jG - dG
	fp = jH
	dI = jH
	dJ = b0 + jG
gW:
	if b <= fp {
		b1 = dI
		ba = dJ
		goto aj
	}
	if base.B2i32(fl < 2) == 0 {
		cA = fp
		fl = fl + -1
		cB = dI
		b0 = dJ
		goto gV
	}
	b1 = dI
	ba = dJ
	goto aj
gY:
	jI = dG + -1
	if dF-b != jI {
		fm = fm + 4
		dG = jI
		goto gX
	}
	b1 = cB
	ba = b0
	goto aj
gZ:
	if aa == 0 {
		goto bO
	}
	sd = *(*int32)(unsafe.Add(a, uint32(q+4)))
	se = *(*int32)(unsafe.Add(a, uint32(sd+84)))
	if se&33554432 == 0 {
		goto bO
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jC {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = jC + 1
g0:
	sf = *(*int32)(unsafe.Add(a, uint32(q+16)))
	jD = q + 8
	fn = *(*int32)(unsafe.Add(a, uint32(jD)))
	if sf <= fn {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = fn + 1
	sg = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(sg+fn<<2))) = aa
	fo = 0
bP:
	dH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fo == 0 {
		goto g2
	}
	if 1073741823 < dH {
		goto m
	}
	jE = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jE
	if jE != 0 {
		goto m
	}
	kj = aa
	goto bI
bO:
	Fn4147(m, 16960581, 569)
	a = m.M
	fo = -1
	goto bP
g1:
	sh = Fn1566(m, q, aa)
	a = m.M
	fo = sh
	goto bP
g2:
	if 1073741823 < dH {
		goto ak
	}
	jF = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jF
	if jF != 0 {
		goto ak
	}
	Fn2144(m, aa)
	a = m.M
	goto ak
bK:
	if b < b1 {
		fs = ba
		goto bL
	}
	ab = Fn3058(m, l+b1<<2, b-b1)
	a = m.M
	if ab == 0 {
		goto m
	}
	if 11 < ba {
		goto g3
	}
	sk = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(sk+ba<<2))) = ab
al:
	fs = ba + 1
	goto bL
g3:
	if ab == 0 {
		goto bQ
	}
	sl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	sm = *(*int32)(unsafe.Add(a, uint32(sl+84)))
	if sm&33554432 == 0 {
		goto bQ
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jK {
		goto g4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jK + 1
g4:
	sn = *(*int32)(unsafe.Add(a, uint32(q+16)))
	jL = q + 8
	fq = *(*int32)(unsafe.Add(a, uint32(jL)))
	if sn <= fq {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = fq + 1
	so = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(so+fq<<2))) = ab
	fr = 0
bR:
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fr == 0 {
		goto g6
	}
	if 1073741823 < dK {
		goto m
	}
	jM = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jM
	if jM == 0 {
		kj = ab
		goto bI
	}
	goto m
bQ:
	Fn4147(m, 16960581, 569)
	a = m.M
	fr = -1
	goto bR
g5:
	sp = Fn1566(m, q, ab)
	a = m.M
	fr = sp
	goto bR
g6:
	if 1073741823 < dK {
		goto al
	}
	jN = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jN
	if jN != 0 {
		goto al
	}
	Fn2144(m, ab)
	a = m.M
	goto al
fX:
	jP = h
	goto fY
fZ:
	jQ = 0
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	if dM == jQ {
		goto g7
	}
	sq = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1]))) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[2]))) = sr + -1
	Fn2197(m, dM)
	a = m.M
	at = dM
g8:
	if cC != 0 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(at+12))) = 0
ha:
	jW = *(*int32)(unsafe.Add(a, _consts[0]))
	jX = *(*int32)(unsafe.Add(a, uint32(jW+3836)))
	jY = jX + 4
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	ft = at + -8
	*(*int32)(unsafe.Add(a, uint32(jZ))) = ft
	j0 = at + -4
	st = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = jZ | st&3
	*(*int32)(unsafe.Add(a, uint32(at+16))) = cC
	*(*int32)(unsafe.Add(a, uint32(at+8))) = cC
	j1 = jW + 3824
	su = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j1))) = su + 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = jX
	*(*int32)(unsafe.Add(a, uint32(jY))) = ft
	r = at
	goto bu
bS:
	r = jV
	goto bu
g7:
	jR = Fn4220(m, 20187664)
	a = m.M
	if jR == 0 {
		jV = jQ
		goto bS
	}
	at = jR
	goto g8
g9:
	jS = Fn2363(m, cC, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+12))) = jS
	if jS != 0 {
		goto ha
	}
	jT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jT {
		goto bT
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jU
	if jU != 0 {
		goto bT
	}
	Fn2144(m, at)
	a = m.M
bT:
	ss = Fn4137(m)
	a = m.M
	jV = ss
	goto bS
l:
	fB = 0
	kh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kh {
		e = c
		f = fB
		g = d
		goto a
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ki
	if ki != 0 {
		e = c
		f = fB
		g = d
		goto a
	}
	Fn2144(m, r)
	a = m.M
	e = c
	f = fB
	g = d
	goto a
bU:
	Fn2144(m, kg)
	a = m.M
	goto l
bv:
	sB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if sB != 20225472 {
		dO = j9
		cE = 0
		goto bw
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ka {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ka + 1
hb:
	sC = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = l0
	kf = 1
	goto f4
f1:
	if cD != 0 {
		dO = b2
		cE = cD
		goto bw
	}
	j9 = b2
	goto bv
f2:
	if ac == 0 {
		goto bV
	}
	sw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	sx = *(*int32)(unsafe.Add(a, uint32(sw+84)))
	if sx&33554432 == 0 {
		goto bV
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < j3 {
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = j3 + 1
hc:
	sy = *(*int32)(unsafe.Add(a, uint32(r+16)))
	j4 = r + 8
	fx = *(*int32)(unsafe.Add(a, uint32(j4)))
	if sy <= fx {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = fx + 1
	sz = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(sz+fx<<2))) = ac
	fy = 0
bW:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fy == 0 {
		goto he
	}
	if 1073741823 < dN {
		goto l
	}
	j5 = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = j5
	if j5 != 0 {
		goto l
	}
	kg = ac
	goto bU
bV:
	Fn4147(m, 16960581, 569)
	a = m.M
	fy = -1
	goto bW
hd:
	sA = Fn1566(m, r, ac)
	a = m.M
	fy = sA
	goto bW
he:
	if 1073741823 < dN {
		goto ae
	}
	j6 = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = j6
	if j6 != 0 {
		goto ae
	}
	Fn2144(m, ac)
	a = m.M
	goto ae
f3:
	if ad == 0 {
		goto bX
	}
	sE = *(*int32)(unsafe.Add(a, uint32(r+4)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE+84)))
	if sF&33554432 == 0 {
		goto bX
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kb {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = kb + 1
hf:
	sG = *(*int32)(unsafe.Add(a, uint32(r+16)))
	kc = r + 8
	fz = *(*int32)(unsafe.Add(a, uint32(kc)))
	if sG <= fz {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(kc))) = fz + 1
	sH = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(sH+fz<<2))) = ad
	fA = 0
bY:
	dP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fA == 0 {
		goto hh
	}
	if 1073741823 < dP {
		goto l
	}
	kd = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kd
	if kd == 0 {
		kg = ad
		goto bU
	}
	goto l
bX:
	Fn4147(m, 16960581, 569)
	a = m.M
	fA = -1
	goto bY
hg:
	sI = Fn1566(m, r, ad)
	a = m.M
	fA = sI
	goto bY
hh:
	if 1073741823 < dP {
		goto af
	}
	ke = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ke
	if ke != 0 {
		goto af
	}
	Fn2144(m, ad)
	a = m.M
	goto af
n:
	fV = 0
	ll = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ll {
		e = c
		f = fV
		g = d
		goto a
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lm
	if lm != 0 {
		e = c
		f = fV
		g = d
		goto a
	}
	Fn2144(m, s)
	a = m.M
	e = c
	f = fV
	g = d
	goto a
bZ:
	Fn2144(m, lk)
	a = m.M
	goto n
fM:
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	km = 11
	if h < km {
		goto hi
	}
	kn = km
hj:
	cF = kn + 1
	if -1 < cF {
		goto hk
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	s = 0
b0:
	if s == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if 1 <= h {
		goto hl
	}
	kA = 0
	b4 = kA
	bb = kA
am:
	if bb != 0 {
		goto b1
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if sY != 20225472 {
		goto b1
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kJ {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kJ + 1
hm:
	sZ = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(sZ))) = l0
	fL = 1
b2:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = fL
	e = c
	f = s
	g = d
	goto a
fL:
	sJ = 0
	sK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, sK, 16862115)
	a = m.M
	e = c
	f = sJ
	g = d
	goto a
hi:
	kn = h
	goto hj
hk:
	ko = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	if dR == ko {
		goto hn
	}
	sM = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1]))) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[2]))) = sN + -1
	Fn2197(m, dR)
	a = m.M
	au = dR
ho:
	if cF != 0 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(au+12))) = 0
hq:
	ku = *(*int32)(unsafe.Add(a, _consts[0]))
	kv = *(*int32)(unsafe.Add(a, uint32(ku+3836)))
	kw = kv + 4
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	fD = au + -8
	*(*int32)(unsafe.Add(a, uint32(kx))) = fD
	ky = au + -4
	sP = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kx | sP&3
	*(*int32)(unsafe.Add(a, uint32(au+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(au+8))) = cF
	kz = ku + 3824
	sQ = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = sQ + 1
	*(*int32)(unsafe.Add(a, uint32(fD))) = kv
	*(*int32)(unsafe.Add(a, uint32(kw))) = fD
	s = au
	goto b0
b3:
	s = kt
	goto b0
hn:
	kp = Fn4220(m, 20187664)
	a = m.M
	if kp == 0 {
		kt = ko
		goto b3
	}
	au = kp
	goto ho
hp:
	kq = Fn2363(m, cF, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au+12))) = kq
	if kq != 0 {
		goto hq
	}
	kr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kr {
		goto b4
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ks
	if ks != 0 {
		goto b4
	}
	Fn2144(m, au)
	a = m.M
b4:
	sO = Fn4137(m)
	a = m.M
	kt = sO
	goto b3
hl:
	dS = 0
	cG = dS
	fE = h
	cH = dS
	b3 = dS
hr:
	if b <= cG {
		fI = cG
		dV = cH
		dW = b3
		goto hs
	}
	fF = l + cG<<1
	dT = 0 - cG
ht:
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if sR != sL&65535 {
		goto hu
	}
	kB = 0
	ae = Fn3057(m, l+cH<<1, kB-(cH+dT))
	a = m.M
	if ae == kB {
		goto n
	}
	if 11 < b3 {
		goto hv
	}
	sS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(sS+b3<<2))) = ae
an:
	kG = 1
	kH = kG - dT
	fI = kH
	dV = kH
	dW = b3 + kG
hs:
	if b <= fI {
		b4 = dV
		bb = dW
		goto am
	}
	if base.B2i32(fE < 2) == 0 {
		cG = fI
		fE = fE + -1
		cH = dV
		b3 = dW
		goto hr
	}
	b4 = dV
	bb = dW
	goto am
hu:
	kI = dT + -1
	if dS-b != kI {
		fF = fF + 2
		dT = kI
		goto ht
	}
	b4 = cH
	bb = b3
	goto am
hv:
	if ae == 0 {
		goto b5
	}
	sT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	sU = *(*int32)(unsafe.Add(a, uint32(sT+84)))
	if sU&33554432 == 0 {
		goto b5
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kC {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = kC + 1
hw:
	sV = *(*int32)(unsafe.Add(a, uint32(s+16)))
	kD = s + 8
	fG = *(*int32)(unsafe.Add(a, uint32(kD)))
	if sV <= fG {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = fG + 1
	sW = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(sW+fG<<2))) = ae
	fH = 0
b6:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fH == 0 {
		goto hy
	}
	if 1073741823 < dU {
		goto n
	}
	kE = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kE
	if kE != 0 {
		goto n
	}
	lk = ae
	goto bZ
b5:
	Fn4147(m, 16960581, 569)
	a = m.M
	fH = -1
	goto b6
hx:
	sX = Fn1566(m, s, ae)
	a = m.M
	fH = sX
	goto b6
hy:
	if 1073741823 < dU {
		goto an
	}
	kF = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kF
	if kF != 0 {
		goto an
	}
	Fn2144(m, ae)
	a = m.M
	goto an
b1:
	if b < b4 {
		fL = bb
		goto b2
	}
	af = Fn3057(m, l+b4<<1, b-b4)
	a = m.M
	if af == 0 {
		goto n
	}
	if 11 < bb {
		goto hz
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(s0+bb<<2))) = af
ao:
	fL = bb + 1
	goto b2
hz:
	if af == 0 {
		goto b7
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1+84)))
	if s2&33554432 == 0 {
		goto b7
	}
	kK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kK {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = kK + 1
hA:
	s3 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	kL = s + 8
	fJ = *(*int32)(unsafe.Add(a, uint32(kL)))
	if s3 <= fJ {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = fJ + 1
	s4 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(s4+fJ<<2))) = af
	fK = 0
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if fK == 0 {
		goto hC
	}
	if 1073741823 < dX {
		goto n
	}
	kM = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kM
	if kM == 0 {
		lk = af
		goto bZ
	}
	goto n
b7:
	Fn4147(m, 16960581, 569)
	a = m.M
	fK = -1
	goto b8
hB:
	s5 = Fn1566(m, s, af)
	a = m.M
	fK = s5
	goto b8
hC:
	if 1073741823 < dX {
		goto ao
	}
	kN = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kN
	if kN != 0 {
		goto ao
	}
	Fn2144(m, af)
	a = m.M
	goto ao
fN:
	kP = h
	goto fO
fP:
	kQ = 0
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	if dZ == kQ {
		goto hD
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1]))) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[2]))) = s7 + -1
	Fn2197(m, dZ)
	a = m.M
	av = dZ
hE:
	if cI != 0 {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(av+12))) = 0
hG:
	kW = *(*int32)(unsafe.Add(a, _consts[0]))
	kX = *(*int32)(unsafe.Add(a, uint32(kW+3836)))
	kY = kX + 4
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	fM = av + -8
	*(*int32)(unsafe.Add(a, uint32(kZ))) = fM
	k0 = av + -4
	s9 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = kZ | s9&3
	*(*int32)(unsafe.Add(a, uint32(av+16))) = cI
	*(*int32)(unsafe.Add(a, uint32(av+8))) = cI
	k1 = kW + 3824
	ta = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = ta + 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = kX
	*(*int32)(unsafe.Add(a, uint32(kY))) = fM
	t = av
	goto br
b9:
	t = kV
	goto br
hD:
	kR = Fn4220(m, 20187664)
	a = m.M
	if kR == 0 {
		kV = kQ
		goto b9
	}
	av = kR
	goto hE
hF:
	kS = Fn2363(m, cI, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av+12))) = kS
	if kS != 0 {
		goto hG
	}
	kT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kT {
		goto ca
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kU
	if kU != 0 {
		goto ca
	}
	Fn2144(m, av)
	a = m.M
ca:
	s8 = Fn4137(m)
	a = m.M
	kV = s8
	goto b9
k:
	fU = 0
	li = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < li {
		e = c
		f = fU
		g = d
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = lj
	if lj != 0 {
		e = c
		f = fU
		g = d
		goto a
	}
	Fn2144(m, t)
	a = m.M
	e = c
	f = fU
	g = d
	goto a
cb:
	Fn2144(m, lh)
	a = m.M
	goto k
bs:
	th = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if th != 20225472 {
		d1 = la
		cK = 0
		goto bt
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lb {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lb + 1
hH:
	ti = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(ti))) = l0
	lg = 1
	goto fU
fR:
	if cJ != 0 {
		d1 = b5
		cK = cJ
		goto bt
	}
	la = b5
	goto bs
fS:
	if ag == 0 {
		goto cc
	}
	tc = *(*int32)(unsafe.Add(a, uint32(t+4)))
	td = *(*int32)(unsafe.Add(a, uint32(tc+84)))
	if td&33554432 == 0 {
		goto cc
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k4 {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = k4 + 1
hI:
	te = *(*int32)(unsafe.Add(a, uint32(t+16)))
	k5 = t + 8
	fQ = *(*int32)(unsafe.Add(a, uint32(k5)))
	if te <= fQ {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = fQ + 1
	tf = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(tf+fQ<<2))) = ag
	fR = 0
cd:
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fR == 0 {
		goto hK
	}
	if 1073741823 < d0 {
		goto k
	}
	k6 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k6
	if k6 != 0 {
		goto k
	}
	lh = ag
	goto cb
cc:
	Fn4147(m, 16960581, 569)
	a = m.M
	fR = -1
	goto cd
hJ:
	tg = Fn1566(m, t, ag)
	a = m.M
	fR = tg
	goto cd
hK:
	if 1073741823 < d0 {
		goto ac
	}
	k7 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k7
	if k7 != 0 {
		goto ac
	}
	Fn2144(m, ag)
	a = m.M
	goto ac
fT:
	if ah == 0 {
		goto ce
	}
	tk = *(*int32)(unsafe.Add(a, uint32(t+4)))
	tl = *(*int32)(unsafe.Add(a, uint32(tk+84)))
	if tl&33554432 == 0 {
		goto ce
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lc {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = lc + 1
hL:
	tm = *(*int32)(unsafe.Add(a, uint32(t+16)))
	ld = t + 8
	fS = *(*int32)(unsafe.Add(a, uint32(ld)))
	if tm <= fS {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = fS + 1
	tn = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(tn+fS<<2))) = ah
	fT = 0
cf:
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if fT == 0 {
		goto hN
	}
	if 1073741823 < d2 {
		goto k
	}
	le = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = le
	if le == 0 {
		lh = ah
		goto cb
	}
	goto k
ce:
	Fn4147(m, 16960581, 569)
	a = m.M
	fT = -1
	goto cf
hM:
	to = Fn1566(m, t, ah)
	a = m.M
	fT = to
	goto cf
hN:
	if 1073741823 < d2 {
		goto ad
	}
	lf = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lf
	if lf != 0 {
		goto ad
	}
	Fn2144(m, ah)
	a = m.M
	goto ad
o:
	gz = 0
	np = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < np {
		e = aR
		f = gz
		g = aS
		goto a
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nq
	if nq != 0 {
		e = aR
		f = gz
		g = aS
		goto a
	}
	Fn2144(m, aT)
	a = m.M
	e = aR
	f = gz
	g = aS
	goto a
cg:
	Fn2144(m, nn)
	a = m.M
	aR = nl
	aS = nm
	aT = no
	goto o
fi:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ln = 11
	if h < ln {
		goto hO
	}
	lo = ln
hP:
	cL = lo + 1
	if -1 < cL {
		goto hQ
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	i = 0
ch:
	if i == 0 {
		e = c
		f = aM
		g = d
		goto a
	}
	if 1 <= h {
		goto hR
	}
	lB = 0
	b8 = lB
	bc = lB
ap:
	if bc != 0 {
		goto ci
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if tR != 20225472 {
		goto ci
	}
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lX {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lX + 1
hS:
	tS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = l0
	gf = 1
cj:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = gf
	e = c
	f = i
	g = d
	goto a
fh:
	tp = 0
	tq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, tq, 16862115)
	a = m.M
	e = c
	f = tp
	g = d
	goto a
hO:
	lo = h
	goto hP
hQ:
	lp = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1])))
	if d4 == lp {
		goto hT
	}
	ts = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[1]))) = ts
	tt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2]))) = tt + -1
	Fn2197(m, d4)
	a = m.M
	aw = d4
hU:
	if cL != 0 {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = 0
hW:
	lv = *(*int32)(unsafe.Add(a, _consts[0]))
	lw = *(*int32)(unsafe.Add(a, uint32(lv+3836)))
	lx = lw + 4
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	fW = aw + -8
	*(*int32)(unsafe.Add(a, uint32(ly))) = fW
	lz = aw + -4
	tv = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = ly | tv&3
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = cL
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = cL
	lA = lv + 3824
	tw = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = tw + 1
	*(*int32)(unsafe.Add(a, uint32(fW))) = lw
	*(*int32)(unsafe.Add(a, uint32(lx))) = fW
	i = aw
	goto ch
ck:
	i = lu
	goto ch
hT:
	lq = Fn4220(m, 20187664)
	a = m.M
	if lq == 0 {
		lu = lp
		goto ck
	}
	aw = lq
	goto hU
hV:
	lr = Fn2363(m, cL, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = lr
	if lr != 0 {
		goto hW
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ls {
		goto cl
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lt
	if lt != 0 {
		goto cl
	}
	Fn2144(m, aw)
	a = m.M
cl:
	tu = Fn4137(m)
	a = m.M
	lu = tu
	goto ck
hR:
	fX = 0
	d5 = fX
	fY = h
	cM = fX
	b6 = fX
hX:
	if b <= d5 {
		f6 = d5
		eb = cM
		ec = b6
		goto hY
	}
	cN = d5
hZ:
	d6 = l + cN
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if tx != tr&255 {
		goto h0
	}
	fZ = l + cM
	ai = cN - cM
	switch ai {
	case 0:
		C = 20275416
		goto aq
	case 1:
		goto h1
	default:
	}
	cO = fZ
h2:
	lF = 127
	if uint32(d6) <= uint32(cO) {
		bp = lF
		goto cm
	}
	if cO&3 == 0 {
		goto h3
	}
	f0 = cO
h4:
	tz = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	if -1 < tz {
		cO = f0 + 1
		goto h2
	}
h5:
	bp = 255
cm:
	if ai != 0 {
		goto h6
	}
	B = 20275416
d:
	if B == 0 {
		aR = c
		aS = d
		aT = i
		goto o
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if lN&32 == 0 {
		goto h7
	}
	if lN&64 != 0 {
		goto h8
	}
	lO = 28
h9:
	lP = B + lO
ia:
	if ai == 0 {
		C = B
		goto aq
	}
	base.MemoryCopy(m, lP, fZ, ai)
	C = B
aq:
	if 11 < b6 {
		goto ib
	}
	tL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(tL+b6<<2))) = C
ar:
	lU = 1
	lV = cN + lU
	f6 = lV
	eb = lV
	ec = b6 + lU
hY:
	if b <= f6 {
		b8 = eb
		bc = ec
		goto ap
	}
	if base.B2i32(fY < 2) == 0 {
		d5 = f6
		fY = fY + -1
		cM = eb
		b6 = ec
		goto hX
	}
	b8 = eb
	bc = ec
	goto ap
h0:
	lW = cN + 1
	if b != lW {
		cN = lW
		goto hZ
	}
	b8 = cM
	bc = b6
	goto ap
h1:
	lC = int32(*(*int8)(unsafe.Add(a, uint32(fZ))))
	lD = lC & 255
	if lC < 0 {
		goto ic
	}
	lE = lD*24 + 20302276
id:
	C = lE
	goto aq
ic:
	lE = lD<<5 + 20301252
	goto id
h3:
	cP = cO
ie:
	lG = cP + 4
	if uint32(d6) < uint32(lG) {
		goto ig
	}
	ty = *(*int32)(unsafe.Add(a, uint32(cP)))
	if ty&-2139062144 == 0 {
		cP = lG
		goto ie
	}
	goto h5
ig:
	if cP == d6 {
		bp = lF
		goto cm
	}
	f0 = cP
	goto h4
h6:
	if 128 <= uint32(bp) {
		goto ih
	}
	lH = 1
	cQ = 20
	d7 = lH
	d8 = 0
	d9 = 64
	b7 = lH
as:
	if -1 < ai {
		goto ii
	}
	tA = 0
	tB = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, tB, 16786371)
	a = m.M
	B = tA
	goto d
ij:
	tI = 0
	tJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, tJ, 16786321)
	a = m.M
	B = tI
	goto d
ih:
	f1 = 28
	if !(256 <= uint32(bp)) {
		lI = 1
		lJ = 0
		cQ = f1
		d7 = lI
		d8 = lJ
		d9 = lJ
		b7 = lI
		goto as
	}
	if !(65536 <= uint32(bp)) {
		lK = 0
		cQ = f1
		d7 = lK
		d8 = 1
		d9 = lK
		b7 = 2
		goto as
	}
	if 1114112 <= uint32(bp) {
		goto ij
	}
	f2 = 0
	cQ = f1
	d7 = f2
	d8 = f2
	d9 = f2
	b7 = 4
	goto as
ii:
	if !(uint32(ai) < uint32(int32(uint32(cQ^2147483647)>>(uint(base.I32_ctz(b7))%32)))) {
		tC = Fn4137(m)
		a = m.M
		B = tC
		goto d
	}
	A = Fn2372(m, cQ+b7*(ai+1))
	a = m.M
	if A == 0 {
		tD = Fn4137(m)
		a = m.M
		B = tD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(A+4))) = 20225472
	lL = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < lL {
		goto ik
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = lL + 1
ik:
	Fn2197(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(A+8))) = ai
	lM = A + 16
	tE = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = tE&-256 | b7<<2 | d9 | 32
	if !(127 < uint32(bp)) {
		tF = 0
		*(*uint8)(unsafe.Add(a, uint32(A+20+ai))) = uint8(tF)
		B = A
		goto d
	}
	f3 = A + 28
	if d7 != 0 {
		tG = 0
		*(*uint8)(unsafe.Add(a, uint32(f3+ai))) = uint8(tG)
		*(*int64)(unsafe.Add(a, uint32(A+20))) = 0
		B = A
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(A+20))) = 0
	if d8 != 0 {
		tH = 0
		*(*uint16)(unsafe.Add(a, uint32(f3+ai<<1))) = uint16(tH)
		B = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f3+ai<<2))) = 0
	B = A
	goto d
h7:
	tK = *(*int32)(unsafe.Add(a, uint32(B+28)))
	lP = tK
	goto ia
h8:
	lO = 20
	goto h9
ib:
	if C == 0 {
		goto cn
	}
	tM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	tN = *(*int32)(unsafe.Add(a, uint32(tM+84)))
	if tN&33554432 == 0 {
		goto cn
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lQ {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lQ + 1
il:
	tO = *(*int32)(unsafe.Add(a, uint32(i+16)))
	lR = i + 8
	f4 = *(*int32)(unsafe.Add(a, uint32(lR)))
	if tO <= f4 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(lR))) = f4 + 1
	tP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(tP+f4<<2))) = C
	f5 = 0
co:
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if f5 == 0 {
		goto in
	}
	if 1073741823 < ea {
		aR = c
		aS = d
		aT = i
		goto o
	}
	lS = ea + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lS
	if lS != 0 {
		aR = c
		aS = d
		aT = i
		goto o
	}
	nl = c
	nm = d
	nn = C
	no = i
	goto cg
cn:
	Fn4147(m, 16960581, 569)
	a = m.M
	f5 = -1
	goto co
im:
	tQ = Fn1566(m, i, C)
	a = m.M
	f5 = tQ
	goto co
in:
	if 1073741823 < ea {
		goto ar
	}
	lT = ea + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lT
	if lT != 0 {
		goto ar
	}
	Fn2144(m, C)
	a = m.M
	goto ar
ci:
	if b < b8 {
		gf = bc
		goto cj
	}
	f7 = l + b8
	aj = b - b8
	switch aj {
	case 0:
		F = 20275416
		goto at
	case 1:
		goto io
	default:
	}
	f8 = l + b
	cR = f7
ip:
	l4 = 127
	if uint32(f8) <= uint32(cR) {
		bq = l4
		goto cp
	}
	if cR&3 == 0 {
		goto iq
	}
	f9 = cR
ir:
	tU = int32(*(*int8)(unsafe.Add(a, uint32(f9))))
	if -1 < tU {
		cR = f9 + 1
		goto ip
	}
is:
	bq = 255
cp:
	if aj != 0 {
		goto it
	}
	E = 20275416
e:
	if E == 0 {
		aR = c
		aS = d
		aT = i
		goto o
	}
	mc = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if mc&32 == 0 {
		goto iu
	}
	if mc&64 != 0 {
		goto iv
	}
	md = 28
iw:
	me = E + md
ix:
	if aj == 0 {
		F = E
		goto at
	}
	base.MemoryCopy(m, me, f7, aj)
	F = E
at:
	if 11 < bc {
		goto iy
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(t6+bc<<2))) = F
au:
	gf = bc + 1
	goto cj
io:
	lY = int32(*(*int8)(unsafe.Add(a, uint32(f7))))
	lZ = lY & 255
	if lY < 0 {
		goto iz
	}
	l3 = lZ*24 + 20302276
iA:
	F = l3
	goto at
iz:
	l3 = lZ<<5 + 20301252
	goto iA
iq:
	cS = cR
iB:
	l5 = cS + 4
	if uint32(f8) < uint32(l5) {
		goto iC
	}
	tT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if tT&-2139062144 == 0 {
		cS = l5
		goto iB
	}
	goto is
iC:
	if cS == f8 {
		bq = l4
		goto cp
	}
	f9 = cS
	goto ir
it:
	if 128 <= uint32(bq) {
		goto iD
	}
	l6 = 1
	cT = 20
	ed = l6
	ee = 0
	ef = 64
	b9 = l6
av:
	if -1 < aj {
		goto iE
	}
	tV = 0
	tW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, tW, 16786371)
	a = m.M
	E = tV
	goto e
iF:
	t3 = 0
	t4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, t4, 16786321)
	a = m.M
	E = t3
	goto e
iD:
	ga = 28
	if !(256 <= uint32(bq)) {
		l7 = 1
		l8 = 0
		cT = ga
		ed = l7
		ee = l8
		ef = l8
		b9 = l7
		goto av
	}
	if !(65536 <= uint32(bq)) {
		l9 = 0
		cT = ga
		ed = l9
		ee = 1
		ef = l9
		b9 = 2
		goto av
	}
	if 1114112 <= uint32(bq) {
		goto iF
	}
	gb = 0
	cT = ga
	ed = gb
	ee = gb
	ef = gb
	b9 = 4
	goto av
iE:
	if !(uint32(aj) < uint32(int32(uint32(cT^2147483647)>>(uint(base.I32_ctz(b9))%32)))) {
		tX = Fn4137(m)
		a = m.M
		E = tX
		goto e
	}
	D = Fn2372(m, cT+b9*(aj+1))
	a = m.M
	if D == 0 {
		tY = Fn4137(m)
		a = m.M
		E = tY
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20225472
	ma = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < ma {
		goto iG
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = ma + 1
iG:
	Fn2197(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = aj
	mb = D + 16
	tZ = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = tZ&-256 | b9<<2 | ef | 32
	if !(127 < uint32(bq)) {
		t0 = 0
		*(*uint8)(unsafe.Add(a, uint32(D+20+aj))) = uint8(t0)
		E = D
		goto e
	}
	gc = D + 28
	if ed != 0 {
		t1 = 0
		*(*uint8)(unsafe.Add(a, uint32(gc+aj))) = uint8(t1)
		*(*int64)(unsafe.Add(a, uint32(D+20))) = 0
		E = D
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(D+20))) = 0
	if ee != 0 {
		t2 = 0
		*(*uint16)(unsafe.Add(a, uint32(gc+aj<<1))) = uint16(t2)
		E = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(gc+aj<<2))) = 0
	E = D
	goto e
iu:
	t5 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	me = t5
	goto ix
iv:
	md = 20
	goto iw
iy:
	if F == 0 {
		goto cq
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7+84)))
	if t8&33554432 == 0 {
		goto cq
	}
	mf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mf {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mf + 1
iH:
	t9 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	mg = i + 8
	gd = *(*int32)(unsafe.Add(a, uint32(mg)))
	if t9 <= gd {
		goto iI
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = gd + 1
	ua = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(ua+gd<<2))) = F
	ge = 0
cr:
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if ge == 0 {
		goto iJ
	}
	if 1073741823 < eg {
		aR = c
		aS = d
		aT = i
		goto o
	}
	mh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mh
	if mh == 0 {
		nl = c
		nm = d
		nn = F
		no = i
		goto cg
	}
	aR = c
	aS = d
	aT = i
	goto o
cq:
	Fn4147(m, 16960581, 569)
	a = m.M
	ge = -1
	goto cr
iI:
	ub = Fn1566(m, i, F)
	a = m.M
	ge = ub
	goto cr
iJ:
	if 1073741823 < eg {
		goto au
	}
	mi = eg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mi
	if mi != 0 {
		goto au
	}
	Fn2144(m, F)
	a = m.M
	goto au
fj:
	mk = h
	goto fk
fl:
	ml = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	if ei == ml {
		goto iK
	}
	uc = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1]))) = uc
	ud = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[2]))) = ud + -1
	Fn2197(m, ei)
	a = m.M
	ax = ei
iL:
	if cU != 0 {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = 0
iN:
	mr = *(*int32)(unsafe.Add(a, _consts[0]))
	ms = *(*int32)(unsafe.Add(a, uint32(mr+3836)))
	mt = ms + 4
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	gg = ax + -8
	*(*int32)(unsafe.Add(a, uint32(mu))) = gg
	mv = ax + -4
	uf = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mu | uf&3
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = cU
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = cU
	mw = mr + 3824
	ug = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = ug + 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = ms
	*(*int32)(unsafe.Add(a, uint32(mt))) = gg
	j = ax
	goto bm
cs:
	j = mq
	goto bm
iK:
	mm = Fn4220(m, 20187664)
	a = m.M
	if mm == 0 {
		mq = ml
		goto cs
	}
	ax = mm
	goto iL
iM:
	mn = Fn2363(m, cU, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = mn
	if mn != 0 {
		goto iN
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mo {
		goto ct
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mp
	if mp != 0 {
		goto ct
	}
	Fn2144(m, ax)
	a = m.M
ct:
	ue = Fn4137(m)
	a = m.M
	mq = ue
	goto cs
j:
	gy = 0
	nj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nj {
		e = aO
		f = gy
		g = aP
		goto a
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nk
	if nk != 0 {
		e = aO
		f = gy
		g = aP
		goto a
	}
	Fn2144(m, aQ)
	a = m.M
	e = aO
	f = gy
	g = aP
	goto a
cu:
	Fn2144(m, nf)
	a = m.M
	aO = ng
	aP = nh
	aQ = ni
	goto j
bn:
	uA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uA != 20225472 {
		en = mS
		cZ = 0
		goto bp
	}
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
iO:
	uB = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uB))) = l0
	nc = c
	nd = 1
	ne = d
	gx = j
	goto fK
fn:
	if cb != 0 {
		en = ca
		cZ = cb
		goto bp
	}
	mS = ca
	goto bn
fo:
	my = int32(*(*int8)(unsafe.Add(a, uint32(cV))))
	mz = my & 255
	if my < 0 {
		goto iP
	}
	mA = mz*24 + 20302276
iQ:
	I = mA
	goto Y
iP:
	mA = mz<<5 + 20301252
	goto iQ
fq:
	cX = cW
iR:
	mC = cX + 4
	if uint32(gh) < uint32(mC) {
		goto iS
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if uh&-2139062144 == 0 {
		cX = mC
		goto iR
	}
	goto fs
iS:
	if cX == gh {
		br = mB
		goto bo
	}
	gi = cX
	goto fr
ft:
	if 128 <= uint32(br) {
		goto iT
	}
	mD = 1
	cY = 20
	ej = mD
	ek = 0
	el = 64
	cc = mD
aw:
	if -1 < y {
		goto iU
	}
	uj = 0
	uk = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, uk, 16786371)
	a = m.M
	H = uj
	goto b
iV:
	ur = 0
	us = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, us, 16786321)
	a = m.M
	H = ur
	goto b
iT:
	gj = 28
	if !(256 <= uint32(br)) {
		mE = 1
		mF = 0
		cY = gj
		ej = mE
		ek = mF
		el = mF
		cc = mE
		goto aw
	}
	if !(65536 <= uint32(br)) {
		mG = 0
		cY = gj
		ej = mG
		ek = 1
		el = mG
		cc = 2
		goto aw
	}
	if 1114112 <= uint32(br) {
		goto iV
	}
	gk = 0
	cY = gj
	ej = gk
	ek = gk
	el = gk
	cc = 4
	goto aw
iU:
	if !(uint32(y) < uint32(int32(uint32(cY^2147483647)>>(uint(base.I32_ctz(cc))%32)))) {
		ul = Fn4137(m)
		a = m.M
		H = ul
		goto b
	}
	G = Fn2372(m, cY+cc*(y+1))
	a = m.M
	if G == 0 {
		um = Fn4137(m)
		a = m.M
		H = um
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20225472
	mH = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < mH {
		goto iW
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = mH + 1
iW:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = y
	mI = G + 16
	un = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mI))) = un&-256 | cc<<2 | el | 32
	if !(127 < uint32(br)) {
		uo = 0
		*(*uint8)(unsafe.Add(a, uint32(G+20+y))) = uint8(uo)
		H = G
		goto b
	}
	gl = G + 28
	if ej != 0 {
		up = 0
		*(*uint8)(unsafe.Add(a, uint32(gl+y))) = uint8(up)
		*(*int64)(unsafe.Add(a, uint32(G+20))) = 0
		H = G
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(G+20))) = 0
	if ek != 0 {
		uq = 0
		*(*uint16)(unsafe.Add(a, uint32(gl+y<<1))) = uint16(uq)
		H = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gl+y<<2))) = 0
	H = G
	goto b
fu:
	ut = *(*int32)(unsafe.Add(a, uint32(H+28)))
	mL = ut
	goto fx
fv:
	mK = 20
	goto fw
fy:
	if I == 0 {
		goto cv
	}
	uv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	uw = *(*int32)(unsafe.Add(a, uint32(uv+84)))
	if uw&33554432 == 0 {
		goto cv
	}
	mM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mM {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mM + 1
iX:
	ux = *(*int32)(unsafe.Add(a, uint32(j+16)))
	mN = j + 8
	gm = *(*int32)(unsafe.Add(a, uint32(mN)))
	if ux <= gm {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(mN))) = gm + 1
	uy = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uy+gm<<2))) = I
	gn = 0
cw:
	em = *(*int32)(unsafe.Add(a, uint32(I)))
	if gn == 0 {
		goto iZ
	}
	if 1073741823 < em {
		aO = c
		aP = d
		aQ = j
		goto j
	}
	mO = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mO
	if mO != 0 {
		aO = c
		aP = d
		aQ = j
		goto j
	}
	nf = I
	ng = c
	nh = d
	ni = j
	goto cu
cv:
	Fn4147(m, 16960581, 569)
	a = m.M
	gn = -1
	goto cw
iY:
	uz = Fn1566(m, j, I)
	a = m.M
	gn = uz
	goto cw
iZ:
	if 1073741823 < em {
		goto Z
	}
	mP = em + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mP
	if mP != 0 {
		goto Z
	}
	Fn2144(m, I)
	a = m.M
	goto Z
fz:
	mU = int32(*(*int8)(unsafe.Add(a, uint32(gp))))
	mV = mU & 255
	if mU < 0 {
		goto i0
	}
	mW = mV*24 + 20302276
i1:
	L = mW
	goto aa
i0:
	mW = mV<<5 + 20301252
	goto i1
fB:
	c1 = c0
i2:
	mY = c1 + 4
	if uint32(gq) < uint32(mY) {
		goto i3
	}
	uC = *(*int32)(unsafe.Add(a, uint32(c1)))
	if uC&-2139062144 == 0 {
		c1 = mY
		goto i2
	}
	goto fD
i3:
	if c1 == gq {
		bs = mX
		goto bq
	}
	gr = c1
	goto fC
fE:
	if 128 <= uint32(bs) {
		goto i4
	}
	mZ = 1
	c2 = 20
	eo = mZ
	ep = 0
	eq = 64
	cd = mZ
ax:
	if -1 < ak {
		goto i5
	}
	uE = 0
	uF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, uF, 16786371)
	a = m.M
	K = uE
	goto c
i6:
	uM = 0
	uN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, uN, 16786321)
	a = m.M
	K = uM
	goto c
i4:
	gs = 28
	if !(256 <= uint32(bs)) {
		m0 = 1
		m1 = 0
		c2 = gs
		eo = m0
		ep = m1
		eq = m1
		cd = m0
		goto ax
	}
	if !(65536 <= uint32(bs)) {
		m2 = 0
		c2 = gs
		eo = m2
		ep = 1
		eq = m2
		cd = 2
		goto ax
	}
	if 1114112 <= uint32(bs) {
		goto i6
	}
	gt = 0
	c2 = gs
	eo = gt
	ep = gt
	eq = gt
	cd = 4
	goto ax
i5:
	if !(uint32(ak) < uint32(int32(uint32(c2^2147483647)>>(uint(base.I32_ctz(cd))%32)))) {
		uG = Fn4137(m)
		a = m.M
		K = uG
		goto c
	}
	J = Fn2372(m, c2+cd*(ak+1))
	a = m.M
	if J == 0 {
		uH = Fn4137(m)
		a = m.M
		K = uH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20225472
	m3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < m3 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = m3 + 1
i7:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = ak
	m4 = J + 16
	uI = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = uI&-256 | cd<<2 | eq | 32
	if !(127 < uint32(bs)) {
		uJ = 0
		*(*uint8)(unsafe.Add(a, uint32(J+20+ak))) = uint8(uJ)
		K = J
		goto c
	}
	gu = J + 28
	if eo != 0 {
		uK = 0
		*(*uint8)(unsafe.Add(a, uint32(gu+ak))) = uint8(uK)
		*(*int64)(unsafe.Add(a, uint32(J+20))) = 0
		K = J
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(J+20))) = 0
	if ep != 0 {
		uL = 0
		*(*uint16)(unsafe.Add(a, uint32(gu+ak<<1))) = uint16(uL)
		K = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(gu+ak<<2))) = 0
	K = J
	goto c
fF:
	uO = *(*int32)(unsafe.Add(a, uint32(K+28)))
	m7 = uO
	goto fI
fG:
	m6 = 20
	goto fH
fJ:
	if L == 0 {
		goto cx
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ+84)))
	if uR&33554432 == 0 {
		goto cx
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m8 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = m8 + 1
i8:
	uS = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m9 = j + 8
	gv = *(*int32)(unsafe.Add(a, uint32(m9)))
	if uS <= gv {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(m9))) = gv + 1
	uT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uT+gv<<2))) = L
	gw = 0
cy:
	er = *(*int32)(unsafe.Add(a, uint32(L)))
	if gw == 0 {
		goto ja
	}
	if 1073741823 < er {
		aO = c
		aP = d
		aQ = j
		goto j
	}
	na = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = na
	if na == 0 {
		nf = L
		ng = c
		nh = d
		ni = j
		goto cu
	}
	aO = c
	aP = d
	aQ = j
	goto j
cx:
	Fn4147(m, 16960581, 569)
	a = m.M
	gw = -1
	goto cy
i9:
	uU = Fn1566(m, j, L)
	a = m.M
	gw = uU
	goto cy
ja:
	if 1073741823 < er {
		goto ab
	}
	nb = er + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nb
	if nb != 0 {
		goto ab
	}
	Fn2144(m, L)
	a = m.M
	goto ab
e3:
	ns = h
	goto e4
e5:
	nt = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	if et == nt {
		goto jb
	}
	uV = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1]))) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2]))) = uW + -1
	Fn2197(m, et)
	a = m.M
	ay = et
jc:
	if c3 != 0 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = 0
je:
	nz = *(*int32)(unsafe.Add(a, _consts[0]))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+3836)))
	nB = nA + 4
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	gA = ay + -8
	*(*int32)(unsafe.Add(a, uint32(nC))) = gA
	nD = ay + -4
	uY = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nC | uY&3
	*(*int32)(unsafe.Add(a, uint32(ay+16))) = c3
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = c3
	nE = nz + 3824
	uZ = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = uZ + 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = nA
	*(*int32)(unsafe.Add(a, uint32(nB))) = gA
	u = ay
	goto bg
cz:
	u = ny
	goto bg
jb:
	nu = Fn4220(m, 20187664)
	a = m.M
	if nu == 0 {
		ny = nt
		goto cz
	}
	ay = nu
	goto jc
jd:
	nv = Fn2363(m, c3, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = nv
	if nv != 0 {
		goto je
	}
	nw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nw {
		goto cA
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nx
	if nx != 0 {
		goto cA
	}
	Fn2144(m, ay)
	a = m.M
cA:
	uX = Fn4137(m)
	a = m.M
	ny = uX
	goto cz
p:
	gI = 0
	oc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < oc {
		e = c
		f = gI
		g = d
		goto a
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = od
	if od != 0 {
		e = c
		f = gI
		g = d
		goto a
	}
	Fn2144(m, u)
	a = m.M
	e = c
	f = gI
	g = d
	goto a
cB:
	Fn2144(m, ob)
	a = m.M
	goto p
bh:
	vd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vd != 20225472 {
		ev = nU
		c5 = 0
		goto bj
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nV {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nV + 1
jf:
	ve = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(ve))) = l0
	oa = 1
	goto fg
e7:
	if c4 != 0 {
		ev = ce
		c5 = c4
		goto bj
	}
	nU = ce
	goto bh
e8:
	if az != 0 {
		goto jg
	}
	aI = 20275416
O:
	if aI == 0 {
		goto p
	}
	nL = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	if nL&32 == 0 {
		goto jh
	}
	if nL&64 != 0 {
		goto ji
	}
	nM = 28
jj:
	nN = aI + nM
jk:
	if az == 0 {
		X = aI
		goto bi
	}
	base.MemoryCopy(m, nN, gD, az)
	X = aI
	goto bi
e9:
	nH = nG<<5 + 20301252
	goto fa
jg:
	nI = 1
	if !(-1 < az) {
		u0 = 0
		u1 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, u1, 16786371)
		a = m.M
		aI = u0
		goto O
	}
	if !(uint32(az) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(nI))%32)))) {
		u2 = Fn4137(m)
		a = m.M
		aI = u2
		goto O
	}
	bd = Fn2372(m, 20+nI*(az+1))
	a = m.M
	if bd == 0 {
		u3 = Fn4137(m)
		a = m.M
		aI = u3
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = 20225472
	nJ = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < nJ {
		goto jl
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = nJ + 1
jl:
	Fn2197(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(bd+8))) = az
	nK = bd + 16
	u4 = *(*int32)(unsafe.Add(a, uint32(nK)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = u4&-256 | 4 | 64 | 32
	u5 = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+20+az))) = uint8(u5)
	aI = bd
	goto O
jh:
	u6 = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	nN = u6
	goto jk
ji:
	nM = 20
	goto jj
fb:
	if X == 0 {
		goto cC
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8+84)))
	if u9&33554432 == 0 {
		goto cC
	}
	nO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nO {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = nO + 1
jm:
	va = *(*int32)(unsafe.Add(a, uint32(u+16)))
	nP = u + 8
	gE = *(*int32)(unsafe.Add(a, uint32(nP)))
	if va <= gE {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(nP))) = gE + 1
	vb = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(vb+gE<<2))) = X
	gF = 0
cD:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if gF == 0 {
		goto jo
	}
	if 1073741823 < eu {
		goto p
	}
	nQ = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nQ
	if nQ != 0 {
		goto p
	}
	ob = X
	goto cB
cC:
	Fn4147(m, 16960581, 569)
	a = m.M
	gF = -1
	goto cD
jn:
	vc = Fn1566(m, u, X)
	a = m.M
	gF = vc
	goto cD
jo:
	if 1073741823 < eu {
		goto W
	}
	nR = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nR
	if nR != 0 {
		goto W
	}
	Fn2144(m, X)
	a = m.M
	goto W
fc:
	if aU != 0 {
		goto jp
	}
	aJ = 20275416
P:
	if aJ == 0 {
		goto p
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	if n3&32 == 0 {
		goto jq
	}
	if n3&64 != 0 {
		goto jr
	}
	n4 = 28
js:
	n5 = aJ + n4
jt:
	if aU == 0 {
		Y = aJ
		goto bk
	}
	base.MemoryCopy(m, n5, nW, aU)
	Y = aJ
	goto bk
fd:
	nZ = nY<<5 + 20301252
	goto fe
jp:
	n0 = 1
	if !(-1 < aU) {
		vf = 0
		vg = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, vg, 16786371)
		a = m.M
		aJ = vf
		goto P
	}
	if !(uint32(aU) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(n0))%32)))) {
		vh = Fn4137(m)
		a = m.M
		aJ = vh
		goto P
	}
	be = Fn2372(m, 20+n0*(aU+1))
	a = m.M
	if be == 0 {
		vi = Fn4137(m)
		a = m.M
		aJ = vi
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(be+4))) = 20225472
	n1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < n1 {
		goto ju
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = n1 + 1
ju:
	Fn2197(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(be+8))) = aU
	n2 = be + 16
	vj = *(*int32)(unsafe.Add(a, uint32(n2)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = vj&-256 | 4 | 64 | 32
	vk = 0
	*(*uint8)(unsafe.Add(a, uint32(be+20+aU))) = uint8(vk)
	aJ = be
	goto P
jq:
	vl = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	n5 = vl
	goto jt
jr:
	n4 = 20
	goto js
ff:
	if Y == 0 {
		goto cE
	}
	vn = *(*int32)(unsafe.Add(a, uint32(u+4)))
	vo = *(*int32)(unsafe.Add(a, uint32(vn+84)))
	if vo&33554432 == 0 {
		goto cE
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < n6 {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = n6 + 1
jv:
	vp = *(*int32)(unsafe.Add(a, uint32(u+16)))
	n7 = u + 8
	gG = *(*int32)(unsafe.Add(a, uint32(n7)))
	if vp <= gG {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = gG + 1
	vq = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(vq+gG<<2))) = Y
	gH = 0
cF:
	ew = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gH == 0 {
		goto jx
	}
	if 1073741823 < ew {
		goto p
	}
	n8 = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = n8
	if n8 == 0 {
		ob = Y
		goto cB
	}
	goto p
cE:
	Fn4147(m, 16960581, 569)
	a = m.M
	gH = -1
	goto cF
jw:
	vr = Fn1566(m, u, Y)
	a = m.M
	gH = vr
	goto cF
jx:
	if 1073741823 < ew {
		goto X
	}
	n9 = ew + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = n9
	if n9 != 0 {
		goto X
	}
	Fn2144(m, Y)
	a = m.M
	goto X
dI:
	vs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c6 = vs
	goto dL
dJ:
	oh = 20
	goto dK
dP:
	if 1 <= n {
		goto jy
	}
	ow = 0
	eA = ow
	bx = ow
jz:
	if eA < b {
		goto jA
	}
	bz = bx
x:
	*(*int32)(unsafe.Add(a, uint32(v+8))) = bz
	return v
dM:
	oj = n
	goto dN
dO:
	ok = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	if ey == ok {
		goto jB
	}
	vt = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1]))) = vt
	vu = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[2]))) = vu + -1
	Fn2197(m, ey)
	a = m.M
	aA = ey
jC:
	if c7 != 0 {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = 0
jE:
	oq = *(*int32)(unsafe.Add(a, _consts[0]))
	or = *(*int32)(unsafe.Add(a, uint32(oq+3836)))
	os = or + 4
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	gK = aA + -8
	*(*int32)(unsafe.Add(a, uint32(ot))) = gK
	ou = aA + -4
	vw = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = ot | vw&3
	*(*int32)(unsafe.Add(a, uint32(aA+16))) = c7
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = c7
	ov = oq + 3824
	vx = *(*int32)(unsafe.Add(a, uint32(ov)))
	*(*int32)(unsafe.Add(a, uint32(ov))) = vx + 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = or
	*(*int32)(unsafe.Add(a, uint32(os))) = gK
	v = aA
	goto aY
cG:
	v = op
	goto aY
jB:
	ol = Fn4220(m, 20187664)
	a = m.M
	if ol == 0 {
		op = ok
		goto cG
	}
	aA = ol
	goto jC
jD:
	om = Fn2363(m, c7, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = om
	if om != 0 {
		goto jE
	}
	on = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < on {
		goto cH
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oo
	if oo != 0 {
		goto cH
	}
	Fn2144(m, aA)
	a = m.M
cH:
	vv = Fn4137(m)
	a = m.M
	op = vv
	goto cG
q:
	oR = *(*int32)(unsafe.Add(a, uint32(v)))
	if oR <= 1073741823 {
		goto jF
	}
	return 0
cI:
	Fn2144(m, oQ)
	a = m.M
	goto q
jy:
	ox = 0
	c8 = ox
	bt = ox
jG:
	if b <= c8 {
		bv = c8
		goto cJ
	}
	gL = c8
	gM = c6 + c8<<2
jH:
	aV = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 127 < uint32(aV) {
		goto jI
	}
	vy = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[3]))))
	oz = vy
jJ:
	if oz == 0 {
		bv = gL
		goto cJ
	}
	oA = gL + 1
	if b != oA {
		gL = oA
		gM = gM + 4
		goto jH
	}
	bz = bt
	goto x
jK:
	eA = ch
	bx = n
	goto jz
cJ:
	if bv == b {
		bz = bt
		goto x
	}
	gN = bv + 1
	if b <= gN {
		ch = gN
		goto cK
	}
	gO = gN
	gP = c6 + 4 + bv<<2
jL:
	aW = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 127 < uint32(aW) {
		goto jM
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[3]))))
	oC = vz
jN:
	if oC != 0 {
		ch = gO
		goto cK
	}
	gQ = gO + 1
	if gQ < b {
		gO = gQ
		gP = gP + 4
		goto jL
	}
	ch = gQ
cK:
	if bv != 0 {
		goto ay
	}
	if ch != b {
		goto ay
	}
	vA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vA != 20225472 {
		goto ay
	}
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oD {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oD + 1
jO:
	vB = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = l0
	bz = bt + 1
	goto x
jI:
	cf = 1
	if 5759 < aV {
		goto jP
	}
	oy = aV + -9
	if 23 < uint32(oy) {
		goto cL
	}
	if int32(1)<<(uint(oy)%32)&16252959 == 0 {
		goto cL
	}
	bu = cf
y:
	oz = bu
	goto jJ
az:
	bu = 0
	goto y
cL:
	if aV == 133 {
		bu = cf
		goto y
	}
	if aV == 160 {
		bu = cf
		goto y
	}
	goto az
jP:
	switch aV + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bu = cf
		goto y
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto az
	default:
	}
	if aV == 5760 {
		bu = cf
		goto y
	}
	if aV == 12288 {
		bu = cf
		goto y
	}
	goto az
jM:
	cg = 1
	if 5759 < aW {
		goto jQ
	}
	oB = aW + -9
	if 23 < uint32(oB) {
		goto cM
	}
	if int32(1)<<(uint(oB)%32)&16252959 == 0 {
		goto cM
	}
	bw = cg
z:
	oC = bw
	goto jN
aA:
	bw = 0
	goto z
cM:
	if aW == 133 {
		bw = cg
		goto z
	}
	if aW == 160 {
		bw = cg
		goto z
	}
	goto aA
jQ:
	switch aW + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bw = cg
		goto z
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aA
	default:
	}
	if aW == 5760 {
		bw = cg
		goto z
	}
	if aW == 12288 {
		bw = cg
		goto z
	}
	goto aA
ay:
	al = Fn3058(m, c6+bv<<2, ch-bv)
	a = m.M
	if al == 0 {
		goto q
	}
	if 11 < uint32(bt) {
		goto jR
	}
	vC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(vC+bt<<2))) = al
aB:
	oI = bt + 1
	if oI != n {
		c8 = ch
		bt = oI
		goto jG
	}
	goto jK
jR:
	if al == 0 {
		goto cN
	}
	vD = *(*int32)(unsafe.Add(a, uint32(v+4)))
	vE = *(*int32)(unsafe.Add(a, uint32(vD+84)))
	if vE&33554432 == 0 {
		goto cN
	}
	oE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oE {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = oE + 1
jS:
	vF = *(*int32)(unsafe.Add(a, uint32(v+16)))
	oF = v + 8
	gR = *(*int32)(unsafe.Add(a, uint32(oF)))
	if vF <= gR {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = gR + 1
	vG = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(vG+gR<<2))) = al
	gS = 0
cO:
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if gS == 0 {
		goto jU
	}
	if 1073741823 < ez {
		goto q
	}
	oG = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oG
	if oG != 0 {
		goto q
	}
	oQ = al
	goto cI
cN:
	Fn4147(m, 16960581, 569)
	a = m.M
	gS = -1
	goto cO
jT:
	vH = Fn1566(m, v, al)
	a = m.M
	gS = vH
	goto cO
jU:
	if 1073741823 < ez {
		goto aB
	}
	oH = ez + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oH
	if oH != 0 {
		goto aB
	}
	Fn2144(m, al)
	a = m.M
	goto aB
jA:
	eB = b - eA
	eC = c6 + eA<<2
jV:
	aX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 127 < uint32(aX) {
		goto jW
	}
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[3]))))
	oK = vI
jX:
	if oK == 0 {
		goto jY
	}
	oL = eB + -1
	if oL != 0 {
		eB = oL
		eC = eC + 4
		goto jV
	}
	bz = bx
	goto x
jY:
	if eB != 0 {
		goto jZ
	}
	bz = bx
	goto x
jW:
	ci = 1
	if 5759 < aX {
		goto j0
	}
	oJ = aX + -9
	if 23 < uint32(oJ) {
		goto cP
	}
	if int32(1)<<(uint(oJ)%32)&16252959 == 0 {
		goto cP
	}
	by = ci
A:
	oK = by
	goto jX
aC:
	by = 0
	goto A
cP:
	if aX == 133 {
		by = ci
		goto A
	}
	if aX == 160 {
		by = ci
		goto A
	}
	goto aC
j0:
	switch aX + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		by = ci
		goto A
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aC
	default:
	}
	if aX == 5760 {
		by = ci
		goto A
	}
	if aX == 12288 {
		by = ci
		goto A
	}
	goto aC
jZ:
	am = Fn3058(m, eC, eB)
	a = m.M
	if am == 0 {
		goto q
	}
	if 11 < bx {
		goto j1
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(vJ+bx<<2))) = am
aD:
	bz = bx + 1
	goto x
j1:
	if am == 0 {
		goto cQ
	}
	vK = *(*int32)(unsafe.Add(a, uint32(v+4)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK+84)))
	if vL&33554432 == 0 {
		goto cQ
	}
	oM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oM {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = oM + 1
j2:
	vM = *(*int32)(unsafe.Add(a, uint32(v+16)))
	oN = v + 8
	gT = *(*int32)(unsafe.Add(a, uint32(oN)))
	if vM <= gT {
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(oN))) = gT + 1
	vN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(vN+gT<<2))) = am
	gU = 0
cR:
	eD = *(*int32)(unsafe.Add(a, uint32(am)))
	if gU == 0 {
		goto j4
	}
	if 1073741823 < eD {
		goto q
	}
	oO = eD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oO
	if oO == 0 {
		oQ = am
		goto cI
	}
	goto q
cQ:
	Fn4147(m, 16960581, 569)
	a = m.M
	gU = -1
	goto cR
j3:
	vO = Fn1566(m, v, am)
	a = m.M
	gU = vO
	goto cR
j4:
	if 1073741823 < eD {
		goto aD
	}
	oP = eD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oP
	if oP != 0 {
		goto aD
	}
	Fn2144(m, am)
	a = m.M
	goto aD
jF:
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = oS
	if oS == 0 {
		eZ = v
		goto J
	}
	return 0
dA:
	vP = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c9 = vP
	goto dD
dB:
	oT = 20
	goto dC
dH:
	if 1 <= n {
		goto j5
	}
	o8 = 0
	eH = o8
	bE = o8
j6:
	if eH < b {
		goto j7
	}
	bG = bE
B:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = bG
	return w
dE:
	oV = n
	goto dF
dG:
	oW = 0
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	if eF == oW {
		goto j8
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1]))) = vQ
	vR = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[2]))) = vR + -1
	Fn2197(m, eF)
	a = m.M
	aB = eF
j9:
	if da != 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = 0
kb:
	o2 = *(*int32)(unsafe.Add(a, _consts[0]))
	o3 = *(*int32)(unsafe.Add(a, uint32(o2+3836)))
	o4 = o3 + 4
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	gV = aB + -8
	*(*int32)(unsafe.Add(a, uint32(o5))) = gV
	o6 = aB + -4
	vT = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o6))) = o5 | vT&3
	*(*int32)(unsafe.Add(a, uint32(aB+16))) = da
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = da
	o7 = o2 + 3824
	vU = *(*int32)(unsafe.Add(a, uint32(o7)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = vU + 1
	*(*int32)(unsafe.Add(a, uint32(gV))) = o3
	*(*int32)(unsafe.Add(a, uint32(o4))) = gV
	w = aB
	goto aX
cS:
	w = o1
	goto aX
j8:
	oX = Fn4220(m, 20187664)
	a = m.M
	if oX == 0 {
		o1 = oW
		goto cS
	}
	aB = oX
	goto j9
ka:
	oY = Fn2363(m, da, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = oY
	if oY != 0 {
		goto kb
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < oZ {
		goto cT
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = o0
	if o0 != 0 {
		goto cT
	}
	Fn2144(m, aB)
	a = m.M
cT:
	vS = Fn4137(m)
	a = m.M
	o1 = vS
	goto cS
r:
	pt = *(*int32)(unsafe.Add(a, uint32(w)))
	if pt <= 1073741823 {
		goto kc
	}
	return 0
cU:
	Fn2144(m, ps)
	a = m.M
	goto r
j5:
	o9 = 0
	db = o9
	bA = o9
kd:
	if b <= db {
		bC = db
		goto cV
	}
	gW = db
	gX = c9 + db<<1
ke:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(gX))))
	if 127 < uint32(aY) {
		goto kf
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[3]))))
	pb = vV
kg:
	if pb == 0 {
		bC = gW
		goto cV
	}
	pc = gW + 1
	if b != pc {
		gW = pc
		gX = gX + 2
		goto ke
	}
	bG = bA
	goto B
kh:
	eH = cl
	bE = n
	goto j6
cV:
	if bC == b {
		bG = bA
		goto B
	}
	gY = bC + 1
	if b <= gY {
		cl = gY
		goto cW
	}
	gZ = gY
	g0 = c9 + 2 + bC<<1
ki:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g0))))
	if 127 < uint32(aZ) {
		goto kj
	}
	vW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3]))))
	pe = vW
kk:
	if pe != 0 {
		cl = gZ
		goto cW
	}
	g1 = gZ + 1
	if g1 < b {
		gZ = g1
		g0 = g0 + 2
		goto ki
	}
	cl = g1
cW:
	if bC != 0 {
		goto aE
	}
	if cl != b {
		goto aE
	}
	vX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vX != 20225472 {
		goto aE
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pf {
		goto kl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pf + 1
kl:
	vY = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(vY))) = l0
	bG = bA + 1
	goto B
kf:
	cj = 1
	if 5759 < aY {
		goto km
	}
	pa = aY + -9
	if 23 < uint32(pa) {
		goto cX
	}
	if int32(1)<<(uint(pa)%32)&16252959 == 0 {
		goto cX
	}
	bB = cj
C:
	pb = bB
	goto kg
aF:
	bB = 0
	goto C
cX:
	if aY == 133 {
		bB = cj
		goto C
	}
	if aY == 160 {
		bB = cj
		goto C
	}
	goto aF
km:
	switch aY + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bB = cj
		goto C
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aF
	default:
	}
	if aY == 5760 {
		bB = cj
		goto C
	}
	if aY == 12288 {
		bB = cj
		goto C
	}
	goto aF
kj:
	ck = 1
	if 5759 < aZ {
		goto kn
	}
	pd = aZ + -9
	if 23 < uint32(pd) {
		goto cY
	}
	if int32(1)<<(uint(pd)%32)&16252959 == 0 {
		goto cY
	}
	bD = ck
D:
	pe = bD
	goto kk
aG:
	bD = 0
	goto D
cY:
	if aZ == 133 {
		bD = ck
		goto D
	}
	if aZ == 160 {
		bD = ck
		goto D
	}
	goto aG
kn:
	switch aZ + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bD = ck
		goto D
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aG
	default:
	}
	if aZ == 5760 {
		bD = ck
		goto D
	}
	if aZ == 12288 {
		bD = ck
		goto D
	}
	goto aG
aE:
	an = Fn3057(m, c9+bC<<1, cl-bC)
	a = m.M
	if an == 0 {
		goto r
	}
	if 11 < uint32(bA) {
		goto ko
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(vZ+bA<<2))) = an
aH:
	pk = bA + 1
	if pk != n {
		db = cl
		bA = pk
		goto kd
	}
	goto kh
ko:
	if an == 0 {
		goto cZ
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	v1 = *(*int32)(unsafe.Add(a, uint32(v0+84)))
	if v1&33554432 == 0 {
		goto cZ
	}
	pg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pg {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = pg + 1
kp:
	v2 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ph = w + 8
	g2 = *(*int32)(unsafe.Add(a, uint32(ph)))
	if v2 <= g2 {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(ph))) = g2 + 1
	v3 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(v3+g2<<2))) = an
	g3 = 0
c0:
	eG = *(*int32)(unsafe.Add(a, uint32(an)))
	if g3 == 0 {
		goto kr
	}
	if 1073741823 < eG {
		goto r
	}
	pi = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pi
	if pi != 0 {
		goto r
	}
	ps = an
	goto cU
cZ:
	Fn4147(m, 16960581, 569)
	a = m.M
	g3 = -1
	goto c0
kq:
	v4 = Fn1566(m, w, an)
	a = m.M
	g3 = v4
	goto c0
kr:
	if 1073741823 < eG {
		goto aH
	}
	pj = eG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = pj
	if pj != 0 {
		goto aH
	}
	Fn2144(m, an)
	a = m.M
	goto aH
j7:
	eI = b - eH
	eJ = c9 + eH<<1
ks:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	if 127 < uint32(a0) {
		goto kt
	}
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[3]))))
	pm = v5
ku:
	if pm == 0 {
		goto kv
	}
	pn = eI + -1
	if pn != 0 {
		eI = pn
		eJ = eJ + 2
		goto ks
	}
	bG = bE
	goto B
kv:
	if eI != 0 {
		goto kw
	}
	bG = bE
	goto B
kt:
	cm = 1
	if 5759 < a0 {
		goto kx
	}
	pl = a0 + -9
	if 23 < uint32(pl) {
		goto c1
	}
	if int32(1)<<(uint(pl)%32)&16252959 == 0 {
		goto c1
	}
	bF = cm
E:
	pm = bF
	goto ku
aI:
	bF = 0
	goto E
c1:
	if a0 == 133 {
		bF = cm
		goto E
	}
	if a0 == 160 {
		bF = cm
		goto E
	}
	goto aI
kx:
	switch a0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bF = cm
		goto E
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aI
	default:
	}
	if a0 == 5760 {
		bF = cm
		goto E
	}
	if a0 == 12288 {
		bF = cm
		goto E
	}
	goto aI
kw:
	ao = Fn3057(m, eJ, eI)
	a = m.M
	if ao == 0 {
		goto r
	}
	if 11 < bE {
		goto ky
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(v6+bE<<2))) = ao
aJ:
	bG = bE + 1
	goto B
ky:
	if ao == 0 {
		goto c2
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	v8 = *(*int32)(unsafe.Add(a, uint32(v7+84)))
	if v8&33554432 == 0 {
		goto c2
	}
	po = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < po {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = po + 1
kz:
	v9 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	pp = w + 8
	g4 = *(*int32)(unsafe.Add(a, uint32(pp)))
	if v9 <= g4 {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(pp))) = g4 + 1
	wa = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(wa+g4<<2))) = ao
	g5 = 0
c3:
	eK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if g5 == 0 {
		goto kB
	}
	if 1073741823 < eK {
		goto r
	}
	pq = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pq
	if pq == 0 {
		ps = ao
		goto cU
	}
	goto r
c2:
	Fn4147(m, 16960581, 569)
	a = m.M
	g5 = -1
	goto c3
kA:
	wb = Fn1566(m, w, ao)
	a = m.M
	g5 = wb
	goto c3
kB:
	if 1073741823 < eK {
		goto aJ
	}
	pr = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pr
	if pr != 0 {
		goto aJ
	}
	Fn2144(m, ao)
	a = m.M
	goto aJ
kc:
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pu
	if pu == 0 {
		eZ = w
		goto J
	}
	return 0
dz:
	if 1 <= n {
		goto kC
	}
	pK = 0
	eU = pK
	bN = pK
kD:
	if eU < b {
		goto kE
	}
	bQ = bN
F:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bQ
	return k
dw:
	px = n
	goto dx
dy:
	py = 0
	eL = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	if eM == py {
		goto kF
	}
	wd = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1]))) = wd
	we = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[2]))) = we + -1
	Fn2197(m, eM)
	a = m.M
	aC = eM
kG:
	if dc != 0 {
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = 0
kI:
	pE = *(*int32)(unsafe.Add(a, _consts[0]))
	pF = *(*int32)(unsafe.Add(a, uint32(pE+3836)))
	pG = pF + 4
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	g6 = aC + -8
	*(*int32)(unsafe.Add(a, uint32(pH))) = g6
	pI = aC + -4
	wg = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = pH | wg&3
	*(*int32)(unsafe.Add(a, uint32(aC+16))) = dc
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = dc
	pJ = pE + 3824
	wh = *(*int32)(unsafe.Add(a, uint32(pJ)))
	*(*int32)(unsafe.Add(a, uint32(pJ))) = wh + 1
	*(*int32)(unsafe.Add(a, uint32(g6))) = pF
	*(*int32)(unsafe.Add(a, uint32(pG))) = g6
	k = aC
	goto aW
c4:
	k = pD
	goto aW
kF:
	pz = Fn4220(m, 20187664)
	a = m.M
	if pz == 0 {
		pD = py
		goto c4
	}
	aC = pz
	goto kG
kH:
	pA = Fn2363(m, dc, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = pA
	if pA != 0 {
		goto kI
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pB {
		goto c5
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pC
	if pC != 0 {
		goto c5
	}
	Fn2144(m, aC)
	a = m.M
c5:
	wf = Fn4137(m)
	a = m.M
	pD = wf
	goto c4
s:
	qA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if qA <= 1073741823 {
		goto kJ
	}
	return 0
c6:
	Fn2144(m, qz)
	a = m.M
	a1 = k
	goto s
kC:
	pL = 0
	eN = pL
	bI = pL
kK:
	if b <= eN {
		co = eN
		goto c7
	}
	eO = eN
kL:
	pM = int32(*(*int8)(unsafe.Add(a, uint32(bH+eO))))
	bf = pM & 255
	if pM < 0 {
		goto kM
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[3]))))
	pO = wi
kN:
	if pO == 0 {
		co = eO
		goto c7
	}
	pP = eO + 1
	if b != pP {
		eO = pP
		goto kL
	}
	bQ = bI
	goto F
kO:
	eU = bL
	bN = n
	goto kD
c7:
	if co == b {
		bQ = bI
		goto F
	}
	g7 = co + 1
	if b <= g7 {
		bL = g7
		goto c8
	}
	eP = g7
kP:
	pQ = int32(*(*int8)(unsafe.Add(a, uint32(bH+eP))))
	bg = pQ & 255
	if pQ < 0 {
		goto kQ
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[3]))))
	pS = wj
kR:
	if pS != 0 {
		bL = eP
		goto c8
	}
	g8 = eP + 1
	if g8 < b {
		eP = g8
		goto kP
	}
	bL = g8
c8:
	if co != 0 {
		goto aK
	}
	if bL != b {
		goto aK
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if wk != 20225472 {
		goto aK
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pT {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pT + 1
kS:
	wl = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(wl))) = l0
	bQ = bI + 1
	goto F
kM:
	cn = 1
	if 5759 < bf {
		goto kT
	}
	pN = bf + -9
	if 23 < uint32(pN) {
		goto c9
	}
	if int32(1)<<(uint(pN)%32)&16252959 == 0 {
		goto c9
	}
	bJ = cn
G:
	pO = bJ
	goto kN
aL:
	bJ = 0
	goto G
c9:
	if bf == 133 {
		bJ = cn
		goto G
	}
	if bf == 160 {
		bJ = cn
		goto G
	}
	goto aL
kT:
	switch bf + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bJ = cn
		goto G
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aL
	default:
	}
	if bf == 5760 {
		bJ = cn
		goto G
	}
	if bf == 12288 {
		bJ = cn
		goto G
	}
	goto aL
kQ:
	cp = 1
	if 5759 < bg {
		goto kU
	}
	pR = bg + -9
	if 23 < uint32(pR) {
		goto da
	}
	if int32(1)<<(uint(pR)%32)&16252959 == 0 {
		goto da
	}
	bK = cp
H:
	pS = bK
	goto kR
aM:
	bK = 0
	goto H
da:
	if bg == 133 {
		bK = cp
		goto H
	}
	if bg == 160 {
		bK = cp
		goto H
	}
	goto aM
kU:
	switch bg + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bK = cp
		goto H
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aM
	default:
	}
	if bg == 5760 {
		bK = cp
		goto H
	}
	if bg == 12288 {
		bK = cp
		goto H
	}
	goto aM
aK:
	g9 = bH + co
	ap = bL - co
	switch ap {
	case 0:
		P = 20275416
		goto aN
	case 1:
		goto kV
	default:
	}
	ha = bH + bL
	dd = g9
kW:
	pX = 127
	if uint32(ha) <= uint32(dd) {
		bM = pX
		goto db
	}
	if dd&3 == 0 {
		goto kX
	}
	hb = dd
kY:
	wn = int32(*(*int8)(unsafe.Add(a, uint32(hb))))
	if -1 < wn {
		dd = hb + 1
		goto kW
	}
kZ:
	bM = 255
db:
	if ap != 0 {
		goto k0
	}
	O = 20275416
f:
	if O == 0 {
		a1 = k
		goto s
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if p5&32 == 0 {
		goto k1
	}
	if p5&64 != 0 {
		goto k2
	}
	p6 = 28
k3:
	p7 = O + p6
k4:
	if ap == 0 {
		P = O
		goto aN
	}
	base.MemoryCopy(m, p7, g9, ap)
	P = O
aN:
	if 11 < uint32(bI) {
		goto k5
	}
	wz = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(wz+bI<<2))) = P
aO:
	qc = bI + 1
	if qc != n {
		eN = bL
		bI = qc
		goto kK
	}
	goto kO
kV:
	pU = int32(*(*int8)(unsafe.Add(a, uint32(g9))))
	pV = pU & 255
	if pU < 0 {
		goto k6
	}
	pW = pV*24 + 20302276
k7:
	P = pW
	goto aN
k6:
	pW = pV<<5 + 20301252
	goto k7
kX:
	de = dd
k8:
	pY = de + 4
	if uint32(ha) < uint32(pY) {
		goto k9
	}
	wm = *(*int32)(unsafe.Add(a, uint32(de)))
	if wm&-2139062144 == 0 {
		de = pY
		goto k8
	}
	goto kZ
k9:
	if de == ha {
		bM = pX
		goto db
	}
	hb = de
	goto kY
k0:
	if 128 <= uint32(bM) {
		goto la
	}
	pZ = 1
	df = 20
	eQ = pZ
	eR = 0
	eS = 64
	cq = pZ
aP:
	if -1 < ap {
		goto lb
	}
	wo = 0
	wp = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wp, 16786371)
	a = m.M
	O = wo
	goto f
lc:
	ww = 0
	wx = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wx, 16786321)
	a = m.M
	O = ww
	goto f
la:
	hc = 28
	if !(256 <= uint32(bM)) {
		p0 = 1
		p1 = 0
		df = hc
		eQ = p0
		eR = p1
		eS = p1
		cq = p0
		goto aP
	}
	if !(65536 <= uint32(bM)) {
		p2 = 0
		df = hc
		eQ = p2
		eR = 1
		eS = p2
		cq = 2
		goto aP
	}
	if 1114112 <= uint32(bM) {
		goto lc
	}
	hd = 0
	df = hc
	eQ = hd
	eR = hd
	eS = hd
	cq = 4
	goto aP
lb:
	if !(uint32(ap) < uint32(int32(uint32(df^2147483647)>>(uint(base.I32_ctz(cq))%32)))) {
		wq = Fn4137(m)
		a = m.M
		O = wq
		goto f
	}
	N = Fn2372(m, df+cq*(ap+1))
	a = m.M
	if N == 0 {
		wr = Fn4137(m)
		a = m.M
		O = wr
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = 20225472
	p3 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < p3 {
		goto ld
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = p3 + 1
ld:
	Fn2197(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(N+8))) = ap
	p4 = N + 16
	ws = *(*int32)(unsafe.Add(a, uint32(p4)))
	*(*int32)(unsafe.Add(a, uint32(p4))) = ws&-256 | cq<<2 | eS | 32
	if !(127 < uint32(bM)) {
		wt = 0
		*(*uint8)(unsafe.Add(a, uint32(N+20+ap))) = uint8(wt)
		O = N
		goto f
	}
	he = N + 28
	if eQ != 0 {
		wu = 0
		*(*uint8)(unsafe.Add(a, uint32(he+ap))) = uint8(wu)
		*(*int64)(unsafe.Add(a, uint32(N+20))) = 0
		O = N
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(N+20))) = 0
	if eR != 0 {
		wv = 0
		*(*uint16)(unsafe.Add(a, uint32(he+ap<<1))) = uint16(wv)
		O = N
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(he+ap<<2))) = 0
	O = N
	goto f
k1:
	wy = *(*int32)(unsafe.Add(a, uint32(O+28)))
	p7 = wy
	goto k4
k2:
	p6 = 20
	goto k3
k5:
	if P == 0 {
		goto dc
	}
	wA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	wB = *(*int32)(unsafe.Add(a, uint32(wA+84)))
	if wB&33554432 == 0 {
		goto dc
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < p8 {
		goto le
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = p8 + 1
le:
	wC = *(*int32)(unsafe.Add(a, uint32(k+16)))
	p9 = k + 8
	hf = *(*int32)(unsafe.Add(a, uint32(p9)))
	if wC <= hf {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(p9))) = hf + 1
	wD = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(wD+hf<<2))) = P
	hg = 0
dd:
	eT = *(*int32)(unsafe.Add(a, uint32(P)))
	if hg == 0 {
		goto lg
	}
	if 1073741823 < eT {
		a1 = k
		goto s
	}
	qa = eT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qa
	if qa != 0 {
		a1 = k
		goto s
	}
	qz = P
	goto c6
dc:
	Fn4147(m, 16960581, 569)
	a = m.M
	hg = -1
	goto dd
lf:
	wE = Fn1566(m, k, P)
	a = m.M
	hg = wE
	goto dd
lg:
	if 1073741823 < eT {
		goto aO
	}
	qb = eT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qb
	if qb != 0 {
		goto aO
	}
	Fn2144(m, P)
	a = m.M
	goto aO
kE:
	cr = bH + eU
	z = b - eU
lh:
	qd = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	bh = qd & 255
	if qd < 0 {
		goto li
	}
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[3]))))
	qf = wF
lj:
	if qf == 0 {
		goto lk
	}
	qg = z + -1
	if qg != 0 {
		cr = cr + 1
		z = qg
		goto lh
	}
	bQ = bN
	goto F
lk:
	if z != 0 {
		goto ll
	}
	bQ = bN
	goto F
li:
	cs = 1
	if 5759 < bh {
		goto lm
	}
	qe = bh + -9
	if 23 < uint32(qe) {
		goto de
	}
	if int32(1)<<(uint(qe)%32)&16252959 == 0 {
		goto de
	}
	bO = cs
I:
	qf = bO
	goto lj
aQ:
	bO = 0
	goto I
de:
	if bh == 133 {
		bO = cs
		goto I
	}
	if bh == 160 {
		bO = cs
		goto I
	}
	goto aQ
lm:
	switch bh + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bO = cs
		goto I
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aQ
	default:
	}
	if bh == 5760 {
		bO = cs
		goto I
	}
	if bh == 12288 {
		bO = cs
		goto I
	}
	goto aQ
ll:
	switch z {
	case 0:
		S = 20275416
		goto aR
	case 1:
		goto ln
	default:
	}
	hh = bH + b
	dg = cr
lo:
	qk = 127
	if uint32(hh) <= uint32(dg) {
		bP = qk
		goto df
	}
	if dg&3 == 0 {
		goto lp
	}
	hi = dg
lq:
	wH = int32(*(*int8)(unsafe.Add(a, uint32(hi))))
	if -1 < wH {
		dg = hi + 1
		goto lo
	}
lr:
	bP = 255
df:
	if z != 0 {
		goto ls
	}
	R = 20275416
g:
	if R == 0 {
		a1 = k
		goto s
	}
	qs = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if qs&32 == 0 {
		goto lt
	}
	if qs&64 != 0 {
		goto lu
	}
	qt = 28
lv:
	qu = R + qt
lw:
	if z == 0 {
		S = R
		goto aR
	}
	base.MemoryCopy(m, qu, cr, z)
	S = R
aR:
	if 11 < bN {
		goto lx
	}
	wT = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(wT+bN<<2))) = S
aS:
	bQ = bN + 1
	goto F
ln:
	qh = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	qi = qh & 255
	if qh < 0 {
		goto ly
	}
	qj = qi*24 + 20302276
lz:
	S = qj
	goto aR
ly:
	qj = qi<<5 + 20301252
	goto lz
lp:
	dh = dg
lA:
	ql = dh + 4
	if uint32(hh) < uint32(ql) {
		goto lB
	}
	wG = *(*int32)(unsafe.Add(a, uint32(dh)))
	if wG&-2139062144 == 0 {
		dh = ql
		goto lA
	}
	goto lr
lB:
	if dh == hh {
		bP = qk
		goto df
	}
	hi = dh
	goto lq
ls:
	if 128 <= uint32(bP) {
		goto lC
	}
	qm = 1
	di = 20
	eV = qm
	eW = 0
	eX = 64
	ct = qm
aT:
	if -1 < z {
		goto lD
	}
	wI = 0
	wJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wJ, 16786371)
	a = m.M
	R = wI
	goto g
lE:
	wQ = 0
	wR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wR, 16786321)
	a = m.M
	R = wQ
	goto g
lC:
	hj = 28
	if !(256 <= uint32(bP)) {
		qn = 1
		qo = 0
		di = hj
		eV = qn
		eW = qo
		eX = qo
		ct = qn
		goto aT
	}
	if !(65536 <= uint32(bP)) {
		qp = 0
		di = hj
		eV = qp
		eW = 1
		eX = qp
		ct = 2
		goto aT
	}
	if 1114112 <= uint32(bP) {
		goto lE
	}
	hk = 0
	di = hj
	eV = hk
	eW = hk
	eX = hk
	ct = 4
	goto aT
lD:
	if !(uint32(z) < uint32(int32(uint32(di^2147483647)>>(uint(base.I32_ctz(ct))%32)))) {
		wK = Fn4137(m)
		a = m.M
		R = wK
		goto g
	}
	Q = Fn2372(m, di+ct*(z+1))
	a = m.M
	if Q == 0 {
		wL = Fn4137(m)
		a = m.M
		R = wL
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 20225472
	qq = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < qq {
		goto lF
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = qq + 1
lF:
	Fn2197(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = z
	qr = Q + 16
	wM = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qr))) = wM&-256 | ct<<2 | eX | 32
	if !(127 < uint32(bP)) {
		wN = 0
		*(*uint8)(unsafe.Add(a, uint32(Q+20+z))) = uint8(wN)
		R = Q
		goto g
	}
	hl = Q + 28
	if eV != 0 {
		wO = 0
		*(*uint8)(unsafe.Add(a, uint32(hl+z))) = uint8(wO)
		*(*int64)(unsafe.Add(a, uint32(Q+20))) = 0
		R = Q
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(Q+20))) = 0
	if eW != 0 {
		wP = 0
		*(*uint16)(unsafe.Add(a, uint32(hl+z<<1))) = uint16(wP)
		R = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(hl+z<<2))) = 0
	R = Q
	goto g
lt:
	wS = *(*int32)(unsafe.Add(a, uint32(R+28)))
	qu = wS
	goto lw
lu:
	qt = 20
	goto lv
lx:
	if S == 0 {
		goto dg
	}
	wU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	wV = *(*int32)(unsafe.Add(a, uint32(wU+84)))
	if wV&33554432 == 0 {
		goto dg
	}
	qv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qv {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = qv + 1
lG:
	wW = *(*int32)(unsafe.Add(a, uint32(k+16)))
	qw = k + 8
	hm = *(*int32)(unsafe.Add(a, uint32(qw)))
	if wW <= hm {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(qw))) = hm + 1
	wX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(wX+hm<<2))) = S
	hn = 0
dh:
	eY = *(*int32)(unsafe.Add(a, uint32(S)))
	if hn == 0 {
		goto lI
	}
	if 1073741823 < eY {
		a1 = k
		goto s
	}
	qx = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qx
	if qx == 0 {
		qz = S
		goto c6
	}
	a1 = k
	goto s
dg:
	Fn4147(m, 16960581, 569)
	a = m.M
	hn = -1
	goto dh
lH:
	wY = Fn1566(m, k, S)
	a = m.M
	hn = wY
	goto dh
lI:
	if 1073741823 < eY {
		goto aS
	}
	qy = eY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qy
	if qy != 0 {
		goto aS
	}
	Fn2144(m, S)
	a = m.M
	goto aS
kJ:
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = qB
	if qB == 0 {
		eZ = a1
		goto J
	}
	return 0
du:
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qE
	if qE == 0 {
		eZ = o
		goto J
	}
	return 0
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, bM, v, sn, w, h2, so, bl, h3, h4, cr, h5, df, dg, sp, sq int32
	var h6, aq, h7, h8, h9, sr, ia, ib, ic, id, ie, fz, ig, ss, ih, st int32
	var k, fA, bm, fB, aU, ii, a4, su, bN, ij, bn, ik, cs, il, a5, sv int32
	var bO, im, bo, fC, fD, in, sw, io, sx, dh, di, ip, fE, iq, ir, is int32
	var bp, it, sy, sz, sA, a6, sB, iu, iv, sC, sD, aE, iw, ix, sE, iy int32
	var U, sF, sG, sH, iz, sI, iA, fF, sJ, sK, fG, dj, iB, iC, iD, bP int32
	var fH, bq, iE, a7, sL, bQ, iF, br, iG, iH, iI, iJ, bs, iK, sM, sN int32
	var sO, a8, sP, iL, iM, sQ, sR, aF, iN, iO, sS, iP, V, sT, sU, sV int32
	var iQ, sW, iR, fI, sX, sY, fJ, dk, iS, iT, bR, sZ, s0, iU, fK, iV int32
	var dl, dm, s1, s2, iW, iX, iY, fL, dn, y, s3, iZ, i0, g, fM, i1 int32
	var do, dp, s4, s5, i2, aG, i3, i4, i5, s6, i6, i7, i8, i9, ja, fN int32
	var jb, s7, jc, s8, dq, jd, s9, je, ta, h, jf, tb, fO, c, jg, b int32
	var i, tc, td, te, tf, tg, jh, ji, ct, jj, dr, ds, th, ti, jk, ar int32
	var jl, jm, jn, tj, jo, jp, jq, jr, js, fP, jt, tk, ju, tl, l, dt int32
	var du, cu, cv, bS, tm, cw, jv, jw, jx, jy, a9, jz, tn, to, tp, ba int32
	var tq, jA, jB, tr, ts, aH, jC, jD, tt, jE, W, tu, tv, tw, jF, tx int32
	var jG, fQ, ty, tz, fR, dv, jH, jI, fS, jJ, dw, dx, jK, tA, jL, tB int32
	var jM, jN, cx, jO, dy, dz, tC, tD, jP, as, jQ, jR, jS, tE, jT, jU int32
	var jV, jW, jX, fT, jY, tF, jZ, tG, n, j0, cy, cz, fU, dA, j1, j2 int32
	var aV, j3, j4, j5, j6, tH, tI, tJ, bb, tK, j7, j8, tL, tM, aI, j9 int32
	var ka, tN, kb, X, tO, tP, tQ, kc, tR, kd, fV, tS, tT, fW, dB, ke int32
	var kf, kg, kh, tU, ki, tV, tW, tX, tY, kj, kk, cA, kl, dC, dD, tZ int32
	var t0, km, at, kn, ko, kp, t1, kq, kr, ks, kt, ku, fX, kv, t2, kw int32
	var t3, x, dE, dF, cB, cC, fY, dG, kx, t4, dH, Y, ky, kz, kA, fZ int32
	var cD, kB, cE, kC, t5, f0, t6, bt, kD, f1, kE, kF, kG, f2, cF, dI int32
	var dJ, dK, bT, t7, t8, t9, B, ua, kH, kI, ub, uc, f3, ud, ue, uf int32
	var ug, C, kJ, kK, uh, kL, D, ui, uj, uk, kM, ul, kN, f4, um, un int32
	var f5, dL, kO, kP, f6, dM, kQ, kR, dN, dO, kS, uo, kT, up, kU, kV int32
	var cG, kW, dP, dQ, uq, ur, kX, au, kY, kZ, k0, us, k1, k2, k3, k4 int32
	var k5, f7, k6, ut, k7, uu, j, bU, bV, dR, k8, f8, ac, k9, la, lb int32
	var f9, cH, lc, cI, ld, uv, ga, uw, bu, le, gb, lf, lg, lh, gc, cJ int32
	var dS, dT, dU, bW, ux, uy, uz, E, uA, li, lj, uB, uC, gd, uD, uE int32
	var uF, uG, F, lk, ll, uH, lm, G, uI, uJ, uK, ln, uL, lo, ge, uM int32
	var uN, gf, dV, lp, lq, lr, ls, uO, lt, uP, uQ, uR, uS, lu, lv, cK int32
	var lw, dW, dX, uT, uU, lx, av, ly, lz, lA, uV, lB, lC, lD, lE, lF int32
	var gg, lG, uW, lH, uX, o, dY, dZ, cL, cM, d0, d1, uY, lI, ad, uZ int32
	var u0, u1, lJ, u2, lK, gh, u3, u4, gi, d2, lL, lM, gj, d3, lN, d4 int32
	var d5, lO, u5, lP, u6, lQ, lR, cN, lS, d6, d7, u7, u8, lT, aw, lU int32
	var lV, lW, u9, lX, lY, lZ, l3, l4, gk, l5, va, l6, vb, p, l7, cO int32
	var cP, gl, d8, l8, ae, vc, vd, ve, l9, vf, ma, gm, vg, vh, gn, d9 int32
	var mb, mc, md, me, vi, mf, vj, mg, mh, vk, vl, vm, mi, mj, cQ, mk int32
	var ea, eb, vn, vo, ml, ax, mm, mn, mo, vp, mp, mq, mr, ms, mt, gp int32
	var mu, vq, mv, vr, q, ec, ed, cR, cS, ee, ef, vs, mw, af, vt, vu int32
	var vv, mx, vw, my, gq, vx, vy, gr, eg, mz, mA, gs, eh, mB, ei, ej int32
	var mC, vz, mD, vA, mE, mF, cT, mG, ek, el, vB, vC, mH, ay, mI, mJ int32
	var mK, vD, mL, mM, mN, mO, mP, gt, mQ, vE, mR, vF, r, mS, cU, cV int32
	var gu, em, mT, ag, vG, vH, vI, mU, vJ, mV, gv, vK, vL, gw, en, mW int32
	var mX, mY, mZ, vM, m0, vN, m1, m2, bX, m3, ah, vO, vP, m4, vQ, m5 int32
	var gx, vR, vS, gy, eo, m6, gz, m7, vT, m8, ep, m9, vU, vV, na, gA int32
	var nb, eq, er, vW, vX, nc, nd, ne, nf, ng, nh, es, bY, ai, vY, vZ int32
	var v0, ni, v1, nj, gB, v2, v3, gC, et, nk, nl, gD, v4, v5, nm, gE int32
	var nn, eu, ev, v6, v7, no, np, nq, nr, gF, ns, nt, bZ, nu, aj, v8 int32
	var v9, nv, wa, nw, gG, wb, wc, gH, ew, nx, gI, ny, wd, nz, ex, nA int32
	var we, wf, nB, gJ, nC, ey, ez, wg, wh, nD, nE, nF, nG, nH, nI, eA int32
	var b0, ak, wi, wj, wk, nJ, wl, nK, gK, wm, wn, gL, eB, nL, nM, gM int32
	var wo, wp, nN, gN, nO, eC, eD, wq, wr, nP, nQ, nR, nS, gO, nT, nU int32
	var z, cW, nV, nW, nX, gP, cX, nY, cY, nZ, ws, gQ, wt, bv, n0, gR int32
	var n1, n2, n3, gS, cZ, eE, eF, eG, b1, wu, wv, ww, H, wx, n4, n5 int32
	var wy, wz, gT, wA, wB, wC, wD, I, n6, n7, wE, n8, J, wF, wG, wH int32
	var n9, wI, oa, gU, wJ, wK, gV, eH, ob, oc, od, gW, gX, oe, bc, wL int32
	var wM, of, gY, og, eI, eJ, wN, wO, oh, oi, oj, ok, ol, om, on, oo int32
	var aJ, aK, aL, aM, op, oq, c0, bd, K, be, b2, al, or, os, ot, gZ int32
	var c1, ou, c2, ov, wP, g0, wQ, bw, ow, g1, ox, oy, oz, g2, c3, eK int32
	var eL, eM, b3, wR, wS, wT, L, wU, oA, oB, wV, wW, g3, wX, wY, wZ int32
	var w0, N, oC, oD, w1, oE, O, w2, w3, w4, oF, w5, oG, g4, w6, w7 int32
	var g5, eN, oH, oI, eO, aW, eP, g6, w8, w9, oJ, g7, oK, eQ, eR, xa int32
	var xb, oL, oM, oN, oO, oP, oQ, oR, aN, aO, aP, g8, oS, oT, c4, az int32
	var oU, oV, oW, oX, xc, xd, xe, bf, xf, oY, oZ, xg, xh, aQ, o0, o1 int32
	var xi, o2, Z, xj, xk, xl, o3, xm, o4, g9, xn, xo, ha, eS, o5, o6 int32
	var o7, xp, xq, o8, hb, o9, eT, eU, xr, xs, pa, pb, pc, pd, pe, pf int32
	var b4, b5, pg, ph, pi, bx, pj, xt, xu, xv, bg, xw, pk, pl, xx, xy int32
	var aR, pm, pn, xz, po, aa, xA, xB, xC, pp, xD, pq, hc, xE, xF, hd int32
	var eV, pr, ps, he, xG, xH, pt, hf, pu, eW, eX, xI, xJ, pv, pw, px int32
	var py, hg, pz, pA, e, f, d, pB, xK, b6, pC, pD, c5, pE, eY, eZ int32
	var xL, xM, pF, aA, pG, pH, pI, xN, pJ, pK, pL, pM, pN, hh, pO, xO int32
	var pP, xP, s, pQ, e0, by, pR, hi, hj, b7, aX, xQ, b8, pS, bz, pT int32
	var pU, pV, pW, e1, hk, aY, xR, b9, pX, bA, hl, hm, pY, xS, pZ, xT int32
	var e2, e3, am, xU, xV, xW, p0, xX, p1, hn, xY, xZ, ho, e4, p2, p3 int32
	var p4, ca, e5, hp, hq, aZ, x0, cb, p5, bB, p6, p7, an, x1, x2, x3 int32
	var p8, x4, p9, hr, x5, x6, hs, e6, qa, qb, cc, x7, x8, qc, ht, qd int32
	var e7, e8, x9, ya, qe, qf, qg, qh, qi, qj, qk, ql, yb, cd, qm, qn int32
	var c6, qo, e9, fa, yc, yd, qp, aB, qq, qr, qs, ye, qt, qu, qv, qw int32
	var qx, hu, qy, yf, qz, yg, t, qA, fb, bC, qB, qC, hv, hw, ce, a0 int32
	var yh, cf, qD, bD, qE, qF, qG, qH, fc, hx, a1, yi, cg, qI, bE, hy int32
	var hz, qJ, yj, qK, yk, fd, fe, ao, yl, ym, yn, qL, yo, qM, hA, yp int32
	var yq, hB, ff, qN, qO, qP, ch, fg, qQ, hC, hD, a2, yr, ci, qR, bF int32
	var qS, qT, ap, ys, yt, yu, qU, yv, qV, hE, yw, yx, hF, fh, qW, qX int32
	var cj, yy, yz, qY, hG, qZ, fi, fj, yA, yB, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, yC, bh, q8, q9, c7, ra, fk, fl, yD, yE, rb, aC, rc, rd int32
	var re, yF, rf, rg, rh, ri, rj, hH, rk, yG, rl, yH, u, hI, bG, hJ int32
	var a3, rm, rn, bi, yI, ck, ro, bH, rp, c8, rq, bj, yJ, cl, rr, bI int32
	var hK, hL, rs, yK, rt, yL, fm, fn, hM, ru, aD, rv, rw, rx, hN, c9 int32
	var ry, da, rz, yM, hO, yN, bJ, rA, hP, rB, rC, rD, hQ, db, fo, fp int32
	var fq, cm, yO, yP, yQ, P, yR, rE, rF, yS, yT, hR, yU, yV, yW, yX int32
	var Q, rG, rH, yY, rI, R, yZ, y0, y1, rJ, y2, rK, hS, y3, y4, hT int32
	var fr, rL, rM, rN, cn, hU, A, fs, rO, bk, y5, co, rP, bK, rQ, rR int32
	var rS, rT, rU, dc, rV, dd, rW, y6, hV, y7, bL, rX, hW, rY, rZ, r0 int32
	var hX, de, ft, fu, fv, cp, y8, y9, za, S, zb, r1, r2, zc, zd, hY int32
	var ze, zf, zg, zh, T, r3, r4, zi, r5, ab, zj, zk, zl, r6, zm, r7 int32
	var hZ, zn, zo, h0, fw, r8, r9, cq, zp, zq, sa, h1, sb, fx, fy, zr int32
	var zs, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm, aS int32
	aT = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bM = int32(uint32(aT)>>2) & 7
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != 0 {
		goto dv
	}
	if -1 < l2 {
		w = l2
		goto dw
	}
	sn = base.I32_div_s(v+-1, int32(2))
	w = sn + 1
dw:
	switch bM + -1 {
	default:
	case 1:
		goto dx
	case 2:
		goto dy
	case 3:
		goto dz
	}
	h2 = aT & 32
	if aT&64 == 0 {
		goto dA
	}
	if h2 == 0 {
		goto dB
	}
	bl = l0 + 20
dC:
	h3 = 11
	if w < h3 {
		goto dD
	}
	h4 = h3
dE:
	cr = h4 + 1
	if -1 < cr {
		goto dF
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	k = 0
a3:
	if k != 0 {
		goto dG
	}
	return 0
b:
	return aS
e:
	sk = 0
	sl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < sl {
		aS = sk
		goto b
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = sm
	if sm != 0 {
		aS = sk
		goto b
	}
	Fn2144(m, k)
	a = m.M
	return 0
a4:
	Fn2144(m, sj)
	a = m.M
	goto e
dA:
	q7 = l0 + 28
	if h2 != 0 {
		bh = q7
		goto dH
	}
	yC = *(*int32)(unsafe.Add(a, uint32(q7)))
	bh = yC
dH:
	q8 = 11
	if w < q8 {
		goto dI
	}
	q9 = q8
dJ:
	c7 = q9 + 1
	if -1 < c7 {
		goto dK
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	u = 0
a5:
	if u != 0 {
		goto dL
	}
	return 0
dx:
	if aT&32 == 0 {
		goto dM
	}
	if aT&64 != 0 {
		goto dN
	}
	ql = 28
dO:
	cd = l0 + ql
dP:
	qm = 11
	if w < qm {
		goto dQ
	}
	qn = qm
dR:
	c6 = qn + 1
	if -1 < c6 {
		goto dS
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	t = 0
a6:
	if t != 0 {
		goto dT
	}
	return 0
dz:
	if aT&32 == 0 {
		goto dU
	}
	if aT&64 != 0 {
		goto dV
	}
	pB = 28
dW:
	b6 = l0 + pB
dX:
	pC = 11
	if w < pC {
		goto dY
	}
	pD = pC
dZ:
	c5 = pD + 1
	if -1 < c5 {
		goto d0
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	s = 0
a7:
	if s != 0 {
		goto d1
	}
	return 0
dy:
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	fL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	dn = int32(uint32(fL)>>2) & 7
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if -1 < l2 {
		g = l2
		goto a8
	}
	if y != 0 {
		goto d2
	}
	g = 0
a8:
	if uint32(bM) < uint32(dn) {
		goto d3
	}
	if y <= v {
		goto d4
	}
d3:
	fM = 1
	i1 = 0
	do = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	if dp == i1 {
		goto d5
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1]))) = s4
	s5 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[2]))) = s5 + -1
	Fn2197(m, dp)
	a = m.M
	aG = dp
d6:
	i3 = Fn2363(m, fM, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = i3
	if i3 != 0 {
		goto d7
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i4 {
		goto a9
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i5
	if i5 != 0 {
		goto a9
	}
	Fn2144(m, aG)
	a = m.M
a9:
	s6 = Fn4137(m)
	a = m.M
	i6 = s6
d8:
	dq = i6
d9:
	if dq != 0 {
		goto ea
	}
	return 0
dB:
	so = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bl = so
	goto dC
dG:
	fA = v + -1
	if 1 <= w {
		goto eb
	}
	bP = 0
	fH = fA
ec:
	if 0 <= fH {
		goto ed
	}
	bR = bP
G:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bR
	if k == 0 {
		goto ee
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(sZ+87))))
	if s0&2 != 0 {
		goto ef
	}
ee:
	Fn4147(m, 16960581, 3269)
	a = m.M
	iY = -1
eg:
	if iY < 0 {
		goto e
	}
	return k
dD:
	h4 = w
	goto dE
dF:
	h5 = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	if dg == h5 {
		goto eh
	}
	sp = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1]))) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[2]))) = sq + -1
	Fn2197(m, dg)
	a = m.M
	aq = dg
ei:
	if cr != 0 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = 0
ek:
	ib = *(*int32)(unsafe.Add(a, _consts[0]))
	ic = *(*int32)(unsafe.Add(a, uint32(ib+3836)))
	id = ic + 4
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	fz = aq + -8
	*(*int32)(unsafe.Add(a, uint32(ie))) = fz
	ig = aq + -4
	ss = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ie | ss&3
	*(*int32)(unsafe.Add(a, uint32(aq+16))) = cr
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = cr
	ih = ib + 3824
	st = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = st + 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = ic
	*(*int32)(unsafe.Add(a, uint32(id))) = fz
	k = aq
	goto a3
ba:
	k = ia
	goto a3
eh:
	h6 = Fn4220(m, 20187664)
	a = m.M
	if h6 == 0 {
		ia = h5
		goto ba
	}
	aq = h6
	goto ei
ej:
	h7 = Fn2363(m, cr, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = h7
	if h7 != 0 {
		goto ek
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h8 {
		goto bb
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h9
	if h9 != 0 {
		goto bb
	}
	Fn2144(m, aq)
	a = m.M
bb:
	sr = Fn4137(m)
	a = m.M
	ia = sr
	goto ba
eb:
	bm = 0
	fB = fA
el:
	if fB < 0 {
		bR = bm
		goto G
	}
	aU = fB
em:
	ii = int32(*(*int8)(unsafe.Add(a, uint32(bl+aU))))
	a4 = ii & 255
	if ii < 0 {
		goto en
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[3]))))
	ik = su
eo:
	if ik != 0 {
		goto ep
	}
	if aU != 0 {
		goto eq
	}
	fD = aU
er:
	in = -1
	if fA != aU {
		dh = fD
		di = in
		goto S
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if sw != 20225472 {
		dh = fD
		di = in
		goto S
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
es:
	sx = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(sx))) = l0
	bR = bm + 1
	goto G
et:
	bP = w
	fH = di
	goto ec
S:
	ip = bl + dh
	fE = aU - dh
	if fE != 0 {
		goto eu
	}
	iq = int32(*(*int8)(unsafe.Add(a, uint32(ip))))
	ir = iq & 255
	if iq < 0 {
		goto ev
	}
	is = ir*24 + 20302276
ew:
	U = is
bc:
	if 11 < uint32(bm) {
		goto ex
	}
	sF = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(sF+bm<<2))) = U
T:
	iD = bm + 1
	if iD != w {
		bm = iD
		fB = di
		goto el
	}
	goto et
eq:
	cs = aU
ey:
	il = int32(*(*int8)(unsafe.Add(a, uint32(bl+-1+cs))))
	a5 = il & 255
	if il < 0 {
		goto ez
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))))
	if sv == 0 {
		goto bd
	}
eA:
	dh = cs
	di = cs + -1
	goto S
en:
	bN = 1
	if 5759 < a4 {
		goto eB
	}
	ij = a4 + -9
	if 23 < uint32(ij) {
		goto be
	}
	if int32(1)<<(uint(ij)%32)&16252959 == 0 {
		goto be
	}
	bn = bN
u:
	ik = bn
	goto eo
U:
	bn = 0
	goto u
be:
	if a4 == 133 {
		bn = bN
		goto u
	}
	if a4 == 160 {
		bn = bN
		goto u
	}
	goto U
eB:
	switch a4 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bn = bN
		goto u
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto U
	default:
	}
	if a4 == 5760 {
		bn = bN
		goto u
	}
	if a4 == 12288 {
		bn = bN
		goto u
	}
	goto U
ep:
	if 0 < aU {
		aU = aU + -1
		goto em
	}
	bR = bm
	goto G
bd:
	fC = cs + -1
	if fC == 0 {
		fD = fC
		goto er
	}
	cs = fC
	goto ey
ez:
	bO = 1
	if 5759 < a5 {
		goto eC
	}
	im = a5 + -9
	if 23 < uint32(im) {
		goto bf
	}
	if int32(1)<<(uint(im)%32)&16252959 == 0 {
		goto bf
	}
	bo = bO
v:
	if bo != 0 {
		goto eA
	}
	goto bd
V:
	bo = 0
	goto v
bf:
	if a5 == 133 {
		bo = bO
		goto v
	}
	if a5 == 160 {
		bo = bO
		goto v
	}
	goto V
eC:
	switch a5 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bo = bO
		goto v
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto V
	default:
	}
	if a5 == 5760 {
		bo = bO
		goto v
	}
	if a5 == 12288 {
		bo = bO
		goto v
	}
	goto V
eu:
	bp = fE + 1
	if bp != 0 {
		goto eD
	}
	aE = 20275416
K:
	if aE == 0 {
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	if iw&32 == 0 {
		goto eE
	}
	if iw&64 != 0 {
		goto eF
	}
	ix = 28
eG:
	iy = aE + ix
eH:
	if bp == 0 {
		U = aE
		goto bc
	}
	base.MemoryCopy(m, iy, ip, bp)
	U = aE
	goto bc
ev:
	is = ir<<5 + 20301252
	goto ew
eD:
	it = 1
	if !(-1 < bp) {
		sy = 0
		sz = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, sz, 16786371)
		a = m.M
		aE = sy
		goto K
	}
	if !(uint32(bp) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(it))%32)))) {
		sA = Fn4137(m)
		a = m.M
		aE = sA
		goto K
	}
	a6 = Fn2372(m, 20+it*(fE+2))
	a = m.M
	if a6 == 0 {
		sB = Fn4137(m)
		a = m.M
		aE = sB
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a6+4))) = 20225472
	iu = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < iu {
		goto eI
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = iu + 1
eI:
	Fn2197(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a6+8))) = bp
	iv = a6 + 16
	sC = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = sC&-256 | 4 | 64 | 32
	sD = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+20+bp))) = uint8(sD)
	aE = a6
	goto K
eE:
	sE = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	iy = sE
	goto eH
eF:
	ix = 20
	goto eG
ex:
	if U == 0 {
		goto bg
	}
	sG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG+84)))
	if sH&33554432 == 0 {
		goto bg
	}
	iz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iz {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = iz + 1
eJ:
	sI = *(*int32)(unsafe.Add(a, uint32(k+16)))
	iA = k + 8
	fF = *(*int32)(unsafe.Add(a, uint32(iA)))
	if sI <= fF {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = fF + 1
	sJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(sJ+fF<<2))) = U
	fG = 0
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(U)))
	if fG == 0 {
		goto eL
	}
	if 1073741823 < dj {
		goto e
	}
	iB = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iB
	if iB != 0 {
		goto e
	}
	sj = U
	goto a4
bg:
	Fn4147(m, 16960581, 569)
	a = m.M
	fG = -1
	goto bh
eK:
	sK = Fn1566(m, k, U)
	a = m.M
	fG = sK
	goto bh
eL:
	if 1073741823 < dj {
		goto T
	}
	iC = dj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iC
	if iC != 0 {
		goto T
	}
	Fn2144(m, U)
	a = m.M
	goto T
ed:
	bq = fH
eM:
	iE = int32(*(*int8)(unsafe.Add(a, uint32(bl+bq))))
	a7 = iE & 255
	if iE < 0 {
		goto eN
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[3]))))
	iG = sL
eO:
	if iG == 0 {
		goto eP
	}
	if 0 < bq {
		bq = bq + -1
		goto eM
	}
	bR = bP
	goto G
eP:
	if bq != 0 {
		goto eQ
	}
	iH = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	iI = iH & 255
	if iH < 0 {
		goto eR
	}
	iJ = iI*24 + 20302276
eS:
	V = iJ
bi:
	if 11 < bP {
		goto eT
	}
	sT = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(sT+bP<<2))) = V
W:
	bR = bP + 1
	goto G
eN:
	bQ = 1
	if 5759 < a7 {
		goto eU
	}
	iF = a7 + -9
	if 23 < uint32(iF) {
		goto bj
	}
	if int32(1)<<(uint(iF)%32)&16252959 == 0 {
		goto bj
	}
	br = bQ
w:
	iG = br
	goto eO
X:
	br = 0
	goto w
bj:
	if a7 == 133 {
		br = bQ
		goto w
	}
	if a7 == 160 {
		br = bQ
		goto w
	}
	goto X
eU:
	switch a7 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		br = bQ
		goto w
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto X
	default:
	}
	if a7 == 5760 {
		br = bQ
		goto w
	}
	if a7 == 12288 {
		br = bQ
		goto w
	}
	goto X
eQ:
	bs = bq + 1
	if bs != 0 {
		goto eV
	}
	aF = 20275416
L:
	if aF == 0 {
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	if iN&32 == 0 {
		goto eW
	}
	if iN&64 != 0 {
		goto eX
	}
	iO = 28
eY:
	iP = aF + iO
eZ:
	if bs == 0 {
		V = aF
		goto bi
	}
	base.MemoryCopy(m, iP, bl, bs)
	V = aF
	goto bi
eR:
	iJ = iI<<5 + 20301252
	goto eS
eV:
	iK = 1
	if !(-1 < bs) {
		sM = 0
		sN = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, sN, 16786371)
		a = m.M
		aF = sM
		goto L
	}
	if !(uint32(bs) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(iK))%32)))) {
		sO = Fn4137(m)
		a = m.M
		aF = sO
		goto L
	}
	a8 = Fn2372(m, 20+iK*(bq+2))
	a = m.M
	if a8 == 0 {
		sP = Fn4137(m)
		a = m.M
		aF = sP
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = 20225472
	iL = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < iL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = iL + 1
e0:
	Fn2197(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = bs
	iM = a8 + 16
	sQ = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = sQ&-256 | 4 | 64 | 32
	sR = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+20+bs))) = uint8(sR)
	aF = a8
	goto L
eW:
	sS = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	iP = sS
	goto eZ
eX:
	iO = 20
	goto eY
eT:
	if V == 0 {
		goto bk
	}
	sU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU+84)))
	if sV&33554432 == 0 {
		goto bk
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iQ {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ + 1
e1:
	sW = *(*int32)(unsafe.Add(a, uint32(k+16)))
	iR = k + 8
	fI = *(*int32)(unsafe.Add(a, uint32(iR)))
	if sW <= fI {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = fI + 1
	sX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(sX+fI<<2))) = V
	fJ = 0
bl:
	dk = *(*int32)(unsafe.Add(a, uint32(V)))
	if fJ == 0 {
		goto e3
	}
	if 1073741823 < dk {
		goto e
	}
	iS = dk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iS
	if iS == 0 {
		sj = V
		goto a4
	}
	goto e
bk:
	Fn4147(m, 16960581, 569)
	a = m.M
	fJ = -1
	goto bl
e2:
	sY = Fn1566(m, k, V)
	a = m.M
	fJ = sY
	goto bl
e3:
	if 1073741823 < dk {
		goto W
	}
	iT = dk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iT
	if iT != 0 {
		goto W
	}
	Fn2144(m, V)
	a = m.M
	goto W
ef:
	iU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if iU < 2 {
		goto bm
	}
	fK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	iV = fK + iU<<2 + -4
	if uint32(iV) <= uint32(fK) {
		goto bm
	}
	dl = fK
	dm = iV
e4:
	s1 = *(*int32)(unsafe.Add(a, uint32(dl)))
	s2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = s2
	*(*int32)(unsafe.Add(a, uint32(dm))) = s1
	iW = dl + 4
	iX = dm + -4
	if uint32(iW) < uint32(iX) {
		dl = iW
		dm = iX
		goto e4
	}
bm:
	iY = 0
	goto eg
d2:
	s3 = base.I32_div_s(v, y)
	iZ = s3 + 1
	if iZ < 0 {
		goto e5
	}
	i0 = iZ
e6:
	g = i0
	goto a8
e5:
	i0 = v
	goto e6
d4:
	if aT&32 == 0 {
		goto e7
	}
	if aT&64 != 0 {
		goto e8
	}
	je = 28
e9:
	h = l0 + je
fa:
	if fL&32 == 0 {
		goto fb
	}
	if fL&64 != 0 {
		goto fc
	}
	jf = 28
fd:
	fO = l1 + jf
fe:
	c = base.B2i32(dn == bM)
	if dn == bM {
		b = fO
		goto bn
	}
	jg = Fn3152(m, dn, fO, y, bM)
	a = m.M
	if jg != 0 {
		b = jg
		goto bn
	}
	return 0
ea:
	jd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jd {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jd + 1
ff:
	s9 = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = l0
	return dq
d7:
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+3836)))
	i9 = i8 + 4
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	fN = aG + -8
	*(*int32)(unsafe.Add(a, uint32(ja))) = fN
	jb = aG + -4
	s7 = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = ja | s7&3
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = fM
	*(*int32)(unsafe.Add(a, uint32(aG+8))) = fM
	jc = i7 + 3824
	s8 = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = s8 + 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = i8
	*(*int32)(unsafe.Add(a, uint32(i9))) = fN
	dq = aG
	goto d9
d5:
	i2 = Fn4220(m, 20187664)
	a = m.M
	if i2 == 0 {
		i6 = i1
		goto d8
	}
	aG = i2
	goto d6
e7:
	ta = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = ta
	goto fa
e8:
	je = 20
	goto e9
fb:
	tb = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fO = tb
	goto fe
fc:
	jf = 20
	goto fd
bn:
	i = 0
	switch bM + -1 {
	case 0:
		goto fg
	case 1:
		goto fh
	default:
		e = b
		f = c
		d = i
	case 3:
		goto fi
	}
a:
	if f != 0 {
		aS = d
		goto b
	}
	Fn2365(m, e)
	a = m.M
	aS = d
	goto b
f:
	hg = 0
	pz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pz {
		e = b
		f = c
		d = hg
		goto a
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = pA
	if pA != 0 {
		e = b
		f = c
		d = hg
		goto a
	}
	Fn2144(m, l)
	a = m.M
	e = b
	f = c
	d = hg
	goto a
bo:
	Fn2144(m, py)
	a = m.M
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = he
	if l == 0 {
		goto fj
	}
	xG = *(*int32)(unsafe.Add(a, uint32(l+4)))
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(xG+87))))
	if xH&2 != 0 {
		goto fk
	}
fj:
	Fn4147(m, 16960581, 3269)
	a = m.M
	px = -1
fl:
	if px < 0 {
		goto f
	}
	e = b
	f = c
	d = l
	goto a
Z:
	if b4 < -1 {
		he = b5
		goto Y
	}
	if b4 != 0 {
		goto fm
	}
	pg = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ph = pg & 255
	if pg < 0 {
		goto fn
	}
	pi = ph*24 + 20302276
fo:
	aa = pi
bp:
	if 11 < b5 {
		goto fp
	}
	xA = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(xA+b5<<2))) = aa
aa:
	he = b5 + 1
	goto Y
g:
	pe = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pe {
		e = b
		f = c
		d = i
		goto a
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pf
	if pf != 0 {
		e = b
		f = c
		d = i
		goto a
	}
	Fn2144(m, n)
	a = m.M
	e = b
	f = c
	d = i
	goto a
bq:
	Fn2144(m, pd)
	a = m.M
	goto g
br:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = o7
	if n == 0 {
		goto fq
	}
	xp = *(*int32)(unsafe.Add(a, uint32(n+4)))
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(xp+87))))
	if xq&2 != 0 {
		goto fr
	}
fq:
	Fn4147(m, 16960581, 3269)
	a = m.M
	pc = -1
fs:
	if pc < 0 {
		goto g
	}
	e = b
	f = c
	d = n
	goto a
ab:
	if az != 1 {
		goto ft
	}
	oU = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	oV = oU & 255
	if oU < 0 {
		goto fu
	}
	oW = oV*24 + 20302276
fv:
	Z = oW
bs:
	if 11 < c4 {
		goto fw
	}
	xj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(xj+c4<<2))) = Z
ac:
	o7 = c4 + 1
	goto br
h:
	g8 = 0
	oS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oS {
		e = aN
		f = aP
		d = g8
		goto a
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oT
	if oT != 0 {
		e = aN
		f = aP
		d = g8
		goto a
	}
	Fn2144(m, aO)
	a = m.M
	e = aN
	f = aP
	d = g8
	goto a
bt:
	Fn2144(m, oO)
	a = m.M
	aN = oP
	aO = oQ
	aP = oR
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(aW+8))) = g6
	if aW == 0 {
		goto fx
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(w8+87))))
	if w9&2 != 0 {
		goto fy
	}
fx:
	Fn4147(m, 16960581, 3269)
	a = m.M
	oN = -1
fz:
	if oN < 0 {
		aN = eO
		aO = aW
		aP = eP
		goto h
	}
	e = eO
	f = eP
	d = aW
	goto a
ae:
	if c0 < -1 {
		eO = bd
		aW = K
		eP = be
		g6 = b2
		goto ad
	}
	al = c0 + 1
	switch al {
	case 0:
		O = 20275416
		goto af
	case 1:
		goto fA
	default:
	}
	gZ = h + al
	c1 = h
fB:
	ou = 127
	if uint32(gZ) <= uint32(c1) {
		bw = ou
		goto bu
	}
	if c1&3 == 0 {
		goto fC
	}
	g0 = c1
fD:
	wQ = int32(*(*int8)(unsafe.Add(a, uint32(g0))))
	if -1 < wQ {
		c1 = g0 + 1
		goto fB
	}
fE:
	bw = 255
bu:
	if al != 0 {
		goto fF
	}
	N = 20275416
i:
	if N == 0 {
		aN = bd
		aO = K
		aP = be
		goto h
	}
	oC = *(*int32)(unsafe.Add(a, uint32(N+16)))
	if oC&32 == 0 {
		goto fG
	}
	if oC&64 != 0 {
		goto fH
	}
	oD = 28
fI:
	oE = N + oD
fJ:
	if al == 0 {
		O = N
		goto af
	}
	base.MemoryCopy(m, oE, h, al)
	O = N
af:
	if 11 < b2 {
		goto fK
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(w2+b2<<2))) = O
ag:
	eO = bd
	aW = K
	eP = be
	g6 = b2 + 1
	goto ad
j:
	op = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < op {
		e = aJ
		f = aK
		d = aL
		goto a
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = oq
	if oq != 0 {
		e = aJ
		f = aK
		d = aL
		goto a
	}
	Fn2144(m, aM)
	a = m.M
	e = aJ
	f = aK
	d = aL
	goto a
bv:
	Fn2144(m, ok)
	a = m.M
	aJ = ol
	aK = om
	aL = on
	aM = oo
	goto j
bw:
	*(*int32)(unsafe.Add(a, uint32(bc+8))) = od
	if bc == 0 {
		goto fL
	}
	wL = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(wL+87))))
	if wM&2 != 0 {
		goto fM
	}
fL:
	Fn4147(m, 16960581, 3269)
	a = m.M
	oj = -1
fN:
	if oj < 0 {
		aJ = gW
		aK = gX
		aL = oe
		aM = bc
		goto j
	}
	e = gW
	f = gX
	d = bc
	goto a
ah:
	switch z {
	case 0:
		J = 20275416
		goto ai
	case 1:
		goto fO
	default:
	}
	gP = h + z
	cX = h
fP:
	nY = 127
	if uint32(gP) <= uint32(cX) {
		bv = nY
		goto bx
	}
	if cX&3 == 0 {
		goto fQ
	}
	gQ = cX
fR:
	wt = int32(*(*int8)(unsafe.Add(a, uint32(gQ))))
	if -1 < wt {
		cX = gQ + 1
		goto fP
	}
fS:
	bv = 255
bx:
	if z != 0 {
		goto fT
	}
	I = 20275416
k:
	if I == 0 {
		aJ = b
		aK = c
		aL = i
		aM = j
		goto j
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if n6&32 == 0 {
		goto fU
	}
	if n6&64 != 0 {
		goto fV
	}
	n7 = 28
fW:
	n8 = I + n7
fX:
	if z == 0 {
		J = I
		goto ai
	}
	base.MemoryCopy(m, n8, h, z)
	J = I
ai:
	if 11 < cW {
		goto fY
	}
	wF = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(wF+cW<<2))) = J
aj:
	od = cW + 1
	gW = b
	gX = c
	oe = i
	bc = j
	goto bw
l:
	gO = 0
	nT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < nT {
		e = b
		f = c
		d = gO
		goto a
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = nU
	if nU != 0 {
		e = b
		f = c
		d = gO
		goto a
	}
	Fn2144(m, o)
	a = m.M
	e = b
	f = c
	d = gO
	goto a
by:
	Fn2144(m, nS)
	a = m.M
	goto l
ak:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = gM
	if o == 0 {
		goto fZ
	}
	wo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(wo+87))))
	if wp&2 != 0 {
		goto f0
	}
fZ:
	Fn4147(m, 16960581, 3269)
	a = m.M
	nR = -1
f1:
	if nR < 0 {
		goto l
	}
	e = b
	f = c
	d = o
	goto a
al:
	if eA < -1 {
		gM = b0
		goto ak
	}
	ak = Fn3057(m, h, eA+1)
	a = m.M
	if ak == 0 {
		goto l
	}
	if 11 < b0 {
		goto f2
	}
	wi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(wi+b0<<2))) = ak
am:
	gM = b0 + 1
	goto ak
c:
	nH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nH {
		e = b
		f = c
		d = i
		goto a
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nI
	if nI != 0 {
		e = b
		f = c
		d = i
		goto a
	}
	Fn2144(m, p)
	a = m.M
	e = b
	f = c
	d = i
	goto a
bz:
	Fn2144(m, nG)
	a = m.M
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = nA
	if p == 0 {
		goto f3
	}
	we = *(*int32)(unsafe.Add(a, uint32(p+4)))
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(we+87))))
	if wf&2 != 0 {
		goto f4
	}
f3:
	Fn4147(m, 16960581, 3269)
	a = m.M
	nF = -1
f5:
	if nF < 0 {
		goto c
	}
	e = b
	f = c
	d = p
	goto a
M:
	nA = ex + 1
	goto bA
f6:
	if 1073741823 < ew {
		ex = bZ
		goto M
	}
	nz = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nz
	if nz != 0 {
		ex = bZ
		goto M
	}
	Fn2144(m, aj)
	a = m.M
	ex = bZ
	goto M
bB:
	wd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(wd+gI<<2))) = ny
	ex = gI
	goto M
bC:
	aj = Fn3057(m, h, nu)
	a = m.M
	if aj == 0 {
		goto c
	}
	if bZ <= 11 {
		gI = bZ
		ny = aj
		goto bB
	}
	if aj == 0 {
		goto bD
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	v9 = *(*int32)(unsafe.Add(a, uint32(v8+84)))
	if v9&33554432 == 0 {
		goto bD
	}
	nv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nv {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = nv + 1
f7:
	wa = *(*int32)(unsafe.Add(a, uint32(p+16)))
	nw = p + 8
	gG = *(*int32)(unsafe.Add(a, uint32(nw)))
	if wa <= gG {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(nw))) = gG + 1
	wb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(wb+gG<<2))) = aj
	gH = 0
bE:
	ew = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gH == 0 {
		goto f6
	}
	if 1073741823 < ew {
		goto c
	}
	nx = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nx
	if nx == 0 {
		nG = aj
		goto bz
	}
	goto c
fi:
	switch y {
	case 0:
		goto f9
	case 1:
		goto ga
	default:
	}
	mE = 11
	if g < mE {
		goto gb
	}
	mF = mE
gc:
	cT = mF + 1
	if -1 < cT {
		goto gd
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	r = 0
bF:
	if r == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	if 1 <= g {
		goto ge
	}
	mZ = v
gf:
	vM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vM != 20225472 {
		goto gg
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m0 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m0 + 1
gh:
	vN = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(vN))) = l0
	m9 = 1
gi:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = m9
	if r == 0 {
		goto gj
	}
	vU = *(*int32)(unsafe.Add(a, uint32(r+4)))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(vU+87))))
	if vV&2 != 0 {
		goto gk
	}
gj:
	Fn4147(m, 16960581, 3269)
	a = m.M
	ne = -1
gl:
	if ne < 0 {
		goto d
	}
	e = b
	f = c
	d = r
	goto a
fh:
	switch y {
	case 0:
		goto gm
	case 1:
		goto gn
	default:
	}
	lQ = 11
	if g < lQ {
		goto gp
	}
	lR = lQ
gq:
	cN = lR + 1
	if -1 < cN {
		goto gr
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	p = 0
bG:
	if p == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	if 1 <= g {
		goto gs
	}
	me = v
gt:
	vi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vi != 20225472 {
		goto gu
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mf {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mf + 1
gv:
	vj = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(vj))) = l0
	nA = 1
	goto bA
fg:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if tc&64 == 0 {
		goto bH
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if td&64 == 0 {
		goto bH
	}
	switch y {
	case 0:
		goto gw
	case 1:
		goto gx
	default:
	}
	jM = 11
	if g < jM {
		goto gy
	}
	jN = jM
gz:
	cx = jN + 1
	if -1 < cx {
		goto gA
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	n = 0
bI:
	if n == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	if 1 <= g {
		goto gB
	}
	kh = v
gC:
	tU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if tU != 20225472 {
		c4 = 0
		az = kh
		goto ab
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ki {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ki + 1
gD:
	tV = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(tV))) = l0
	o7 = 1
	goto br
bH:
	switch y {
	case 0:
		goto gE
	case 1:
		goto gF
	default:
	}
	kU = 11
	if g < kU {
		goto gG
	}
	kV = kU
gH:
	cG = kV + 1
	if -1 < cG {
		goto gI
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	j = 0
bJ:
	if j == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	if 1 <= g {
		goto gJ
	}
	ls = v
gK:
	uO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uO != 20225472 {
		z = ls
		cW = 0
		goto ah
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lt {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lt + 1
gL:
	uP = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uP))) = l0
	od = 1
	gW = b
	gX = c
	oe = i
	bc = j
	goto bw
gx:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jh = 11
	if g < jh {
		goto gM
	}
	ji = jh
gN:
	ct = ji + 1
	if -1 < ct {
		goto gO
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	l = 0
bK:
	if l == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	dt = v + -1
	if dt < 0 {
		jK = dt
		goto bL
	}
	du = g & (g>>31 ^ -1)
	if du == 0 {
		dw = dt
		dx = du
		goto an
	}
	cu = dt
	cv = 0
gP:
	bS = 0
gQ:
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(h+cu+bS))))
	if tm != tg&255 {
		goto gR
	}
	cw = cu + bS
	jv = cw + h + 1
	if bS != -1 {
		goto gS
	}
	jw = int32(*(*int8)(unsafe.Add(a, uint32(jv))))
	jx = jw & 255
	if jw < 0 {
		goto gT
	}
	jy = jx*24 + 20302276
gU:
	W = jy
bM:
	if 11 < uint32(cv) {
		goto gV
	}
	tu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(tu+cv<<2))) = W
ao:
	fS = cv + 1
	if cw <= 0 {
		goto gW
	}
	if fS == du {
		goto gX
	}
	cu = cw + -1
	cv = fS
	goto gP
gw:
	te = 0
	tf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, tf, 16862115)
	a = m.M
	e = b
	f = c
	d = te
	goto a
gM:
	ji = g
	goto gN
gO:
	jj = 0
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	if ds == jj {
		goto gY
	}
	th = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1]))) = th
	ti = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[2]))) = ti + -1
	Fn2197(m, ds)
	a = m.M
	ar = ds
gZ:
	if ct != 0 {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = 0
g1:
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	jq = *(*int32)(unsafe.Add(a, uint32(jp+3836)))
	jr = jq + 4
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	fP = ar + -8
	*(*int32)(unsafe.Add(a, uint32(js))) = fP
	jt = ar + -4
	tk = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = js | tk&3
	*(*int32)(unsafe.Add(a, uint32(ar+16))) = ct
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = ct
	ju = jp + 3824
	tl = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = tl + 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = jq
	*(*int32)(unsafe.Add(a, uint32(jr))) = fP
	l = ar
	goto bK
bN:
	l = jo
	goto bK
gY:
	jk = Fn4220(m, 20187664)
	a = m.M
	if jk == 0 {
		jo = jj
		goto bN
	}
	ar = jk
	goto gZ
g0:
	jl = Fn2363(m, ct, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = jl
	if jl != 0 {
		goto g1
	}
	jm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jm {
		goto bO
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jn
	if jn != 0 {
		goto bO
	}
	Fn2144(m, ar)
	a = m.M
bO:
	tj = Fn4137(m)
	a = m.M
	jo = tj
	goto bN
bL:
	tA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if tA != 20225472 {
		b4 = jK
		b5 = 0
		goto Z
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jL {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL + 1
g2:
	tB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(tB))) = l0
	he = 1
	goto Y
an:
	if dx != 0 {
		b4 = dw
		b5 = dx
		goto Z
	}
	jK = dw
	goto bL
gX:
	dw = cw + -1
	dx = du
	goto an
g3:
	dw = cu
	dx = cv
	goto an
gR:
	jJ = bS + -1
	if 0 < cu+jJ+1 {
		bS = jJ
		goto gQ
	}
	goto g3
gS:
	a9 = 0 - bS
	if a9 != 0 {
		goto g4
	}
	aH = 20275416
N:
	if aH == 0 {
		goto f
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	if jC&32 == 0 {
		goto g5
	}
	if jC&64 != 0 {
		goto g6
	}
	jD = 28
g7:
	jE = aH + jD
g8:
	if a9 == 0 {
		W = aH
		goto bM
	}
	base.MemoryCopy(m, jE, jv, a9)
	W = aH
	goto bM
gT:
	jy = jx<<5 + 20301252
	goto gU
g4:
	jz = 1
	if !(-1 < a9) {
		tn = 0
		to = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, to, 16786371)
		a = m.M
		aH = tn
		goto N
	}
	if !(uint32(a9) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(jz))%32)))) {
		tp = Fn4137(m)
		a = m.M
		aH = tp
		goto N
	}
	ba = Fn2372(m, 20+jz*(a9+1))
	a = m.M
	if ba == 0 {
		tq = Fn4137(m)
		a = m.M
		aH = tq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ba+4))) = 20225472
	jA = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < jA {
		goto g9
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = jA + 1
g9:
	Fn2197(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = a9
	jB = ba + 16
	tr = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = tr&-256 | 4 | 64 | 32
	ts = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+20+a9))) = uint8(ts)
	aH = ba
	goto N
g5:
	tt = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	jE = tt
	goto g8
g6:
	jD = 20
	goto g7
gV:
	if W == 0 {
		goto bP
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv+84)))
	if tw&33554432 == 0 {
		goto bP
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jF + 1
ha:
	tx = *(*int32)(unsafe.Add(a, uint32(l+16)))
	jG = l + 8
	fQ = *(*int32)(unsafe.Add(a, uint32(jG)))
	if tx <= fQ {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = fQ + 1
	ty = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(ty+fQ<<2))) = W
	fR = 0
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if fR == 0 {
		goto hc
	}
	if 1073741823 < dv {
		goto f
	}
	jH = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	if jH != 0 {
		goto f
	}
	py = W
	goto bo
bP:
	Fn4147(m, 16960581, 569)
	a = m.M
	fR = -1
	goto bQ
hb:
	tz = Fn1566(m, l, W)
	a = m.M
	fR = tz
	goto bQ
hc:
	if 1073741823 < dv {
		goto ao
	}
	jI = dv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jI
	if jI != 0 {
		goto ao
	}
	Fn2144(m, W)
	a = m.M
	goto ao
gW:
	b4 = cw + -1
	b5 = fS
	goto Z
gy:
	jN = g
	goto gz
gA:
	jO = 0
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	if dz == jO {
		goto hd
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1]))) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2]))) = tD + -1
	Fn2197(m, dz)
	a = m.M
	as = dz
he:
	if cx != 0 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(as+12))) = 0
hg:
	jU = *(*int32)(unsafe.Add(a, _consts[0]))
	jV = *(*int32)(unsafe.Add(a, uint32(jU+3836)))
	jW = jV + 4
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	fT = as + -8
	*(*int32)(unsafe.Add(a, uint32(jX))) = fT
	jY = as + -4
	tF = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = jX | tF&3
	*(*int32)(unsafe.Add(a, uint32(as+16))) = cx
	*(*int32)(unsafe.Add(a, uint32(as+8))) = cx
	jZ = jU + 3824
	tG = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = tG + 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = jV
	*(*int32)(unsafe.Add(a, uint32(jW))) = fT
	n = as
	goto bI
bR:
	n = jT
	goto bI
hd:
	jP = Fn4220(m, 20187664)
	a = m.M
	if jP == 0 {
		jT = jO
		goto bR
	}
	as = jP
	goto he
hf:
	jQ = Fn2363(m, cx, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as+12))) = jQ
	if jQ != 0 {
		goto hg
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jR {
		goto bS
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jS
	if jS != 0 {
		goto bS
	}
	Fn2144(m, as)
	a = m.M
bS:
	tE = Fn4137(m)
	a = m.M
	jT = tE
	goto bR
gB:
	j0 = 0
	cy = j0
	cz = v
	fU = j0
hh:
	dA = Fn3158(m, h, cz, b, y, 2)
	a = m.M
	if dA < 0 {
		goto hi
	}
	j1 = dA + y
	j2 = h + j1
	aV = cz - j1
	if aV != 1 {
		goto hj
	}
	j3 = int32(*(*int8)(unsafe.Add(a, uint32(j2))))
	j4 = j3 & 255
	if j3 < 0 {
		goto hk
	}
	j5 = j4*24 + 20302276
hl:
	X = j5
bT:
	if 11 < uint32(cy) {
		goto hm
	}
	tO = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(tO+fU))) = X
ap:
	kg = cy + 1
	if g != kg {
		cy = kg
		cz = dA
		fU = fU + 4
		goto hh
	}
	c4 = g
	az = dA
	goto ab
hi:
	if cy != 0 {
		c4 = cy
		az = cz
		goto ab
	}
	kh = cz
	goto gC
hj:
	if aV != 0 {
		goto hn
	}
	aI = 20275416
O:
	if aI == 0 {
		goto g
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	if j9&32 == 0 {
		goto ho
	}
	if j9&64 != 0 {
		goto hp
	}
	ka = 28
hq:
	kb = aI + ka
hr:
	if aV == 0 {
		X = aI
		goto bT
	}
	base.MemoryCopy(m, kb, j2, aV)
	X = aI
	goto bT
hk:
	j5 = j4<<5 + 20301252
	goto hl
hn:
	j6 = 1
	if !(-1 < aV) {
		tH = 0
		tI = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, tI, 16786371)
		a = m.M
		aI = tH
		goto O
	}
	if !(uint32(aV) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(j6))%32)))) {
		tJ = Fn4137(m)
		a = m.M
		aI = tJ
		goto O
	}
	bb = Fn2372(m, 20+j6*(aV+1))
	a = m.M
	if bb == 0 {
		tK = Fn4137(m)
		a = m.M
		aI = tK
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bb+4))) = 20225472
	j7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < j7 {
		goto hs
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = j7 + 1
hs:
	Fn2197(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(bb+8))) = aV
	j8 = bb + 16
	tL = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = tL&-256 | 4 | 64 | 32
	tM = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+20+aV))) = uint8(tM)
	aI = bb
	goto O
ho:
	tN = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	kb = tN
	goto hr
hp:
	ka = 20
	goto hq
hm:
	if X == 0 {
		goto bU
	}
	tP = *(*int32)(unsafe.Add(a, uint32(n+4)))
	tQ = *(*int32)(unsafe.Add(a, uint32(tP+84)))
	if tQ&33554432 == 0 {
		goto bU
	}
	kc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kc {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = kc + 1
ht:
	tR = *(*int32)(unsafe.Add(a, uint32(n+16)))
	kd = n + 8
	fV = *(*int32)(unsafe.Add(a, uint32(kd)))
	if tR <= fV {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(kd))) = fV + 1
	tS = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(tS+fV<<2))) = X
	fW = 0
bV:
	dB = *(*int32)(unsafe.Add(a, uint32(X)))
	if fW == 0 {
		goto hv
	}
	if 1073741823 < dB {
		goto g
	}
	ke = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ke
	if ke != 0 {
		goto g
	}
	pd = X
	goto bq
bU:
	Fn4147(m, 16960581, 569)
	a = m.M
	fW = -1
	goto bV
hu:
	tT = Fn1566(m, n, X)
	a = m.M
	fW = tT
	goto bV
hv:
	if 1073741823 < dB {
		goto ap
	}
	kf = dB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kf
	if kf != 0 {
		goto ap
	}
	Fn2144(m, X)
	a = m.M
	goto ap
gF:
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kj = 11
	if g < kj {
		goto hw
	}
	kk = kj
hx:
	cA = kk + 1
	if -1 < cA {
		goto hy
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	x = 0
bW:
	if x == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	dE = v + -1
	if dE < 0 {
		kS = dE
		goto bX
	}
	dF = g & (g>>31 ^ -1)
	if dF == 0 {
		dN = dE
		dO = dF
		goto aq
	}
	cB = dE
	cC = 0
hz:
	fY = h
	dG = 0
hA:
	kx = fY + cB
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if t4 != tY&255 {
		goto hB
	}
	dH = kx + 1
	Y = 0 - dG
	switch Y {
	case 0:
		D = 20275416
		goto ar
	case 1:
		goto hC
	default:
	}
	fZ = dH + Y
	cD = dH
hD:
	kB = 127
	if uint32(fZ) <= uint32(cD) {
		bt = kB
		goto bY
	}
	if cD&3 == 0 {
		goto hE
	}
	f0 = cD
hF:
	t6 = int32(*(*int8)(unsafe.Add(a, uint32(f0))))
	if -1 < t6 {
		cD = f0 + 1
		goto hD
	}
hG:
	bt = 255
bY:
	if Y != 0 {
		goto hH
	}
	C = 20275416
m:
	if C == 0 {
		aN = b
		aO = x
		aP = c
		goto h
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if kJ&32 == 0 {
		goto hI
	}
	if kJ&64 != 0 {
		goto hJ
	}
	kK = 28
hK:
	kL = C + kK
hL:
	if Y == 0 {
		D = C
		goto ar
	}
	base.MemoryCopy(m, kL, dH, Y)
	D = C
ar:
	if 11 < uint32(cC) {
		goto hM
	}
	ui = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(ui+cC<<2))) = D
as:
	f6 = cC + 1
	dM = cB + dG
	if dM <= 0 {
		goto hN
	}
	if f6 == dF {
		goto hO
	}
	cB = dM + -1
	cC = f6
	goto hz
gE:
	tW = 0
	tX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, tX, 16862115)
	a = m.M
	e = b
	f = c
	d = tW
	goto a
hw:
	kk = g
	goto hx
hy:
	kl = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1])))
	if dD == kl {
		goto hP
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[1]))) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[2]))) = t0 + -1
	Fn2197(m, dD)
	a = m.M
	at = dD
hQ:
	if cA != 0 {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(at+12))) = 0
hS:
	kr = *(*int32)(unsafe.Add(a, _consts[0]))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+3836)))
	kt = ks + 4
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	fX = at + -8
	*(*int32)(unsafe.Add(a, uint32(ku))) = fX
	kv = at + -4
	t2 = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kv))) = ku | t2&3
	*(*int32)(unsafe.Add(a, uint32(at+16))) = cA
	*(*int32)(unsafe.Add(a, uint32(at+8))) = cA
	kw = kr + 3824
	t3 = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = t3 + 1
	*(*int32)(unsafe.Add(a, uint32(fX))) = ks
	*(*int32)(unsafe.Add(a, uint32(kt))) = fX
	x = at
	goto bW
bZ:
	x = kq
	goto bW
hP:
	km = Fn4220(m, 20187664)
	a = m.M
	if km == 0 {
		kq = kl
		goto bZ
	}
	at = km
	goto hQ
hR:
	kn = Fn2363(m, cA, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at+12))) = kn
	if kn != 0 {
		goto hS
	}
	ko = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ko {
		goto b0
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kp
	if kp != 0 {
		goto b0
	}
	Fn2144(m, at)
	a = m.M
b0:
	t1 = Fn4137(m)
	a = m.M
	kq = t1
	goto bZ
bX:
	uo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uo != 20225472 {
		c0 = kS
		bd = b
		K = x
		be = c
		b2 = 0
		goto ae
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kT {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kT + 1
hT:
	up = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(up))) = l0
	eO = b
	aW = x
	eP = c
	g6 = 1
	goto ad
aq:
	if dO != 0 {
		c0 = dN
		bd = b
		K = x
		be = c
		b2 = dO
		goto ae
	}
	kS = dN
	goto bX
hO:
	dN = dM + -1
	dO = dF
	goto aq
hU:
	dN = cB
	dO = cC
	goto aq
hB:
	kQ = -1
	kR = dG + kQ
	if 0 < cB+kR+1 {
		fY = fY + kQ
		dG = kR
		goto hA
	}
	goto hU
hC:
	ky = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	kz = ky & 255
	if ky < 0 {
		goto hV
	}
	kA = kz*24 + 20302276
hW:
	D = kA
	goto ar
hV:
	kA = kz<<5 + 20301252
	goto hW
hE:
	cE = cD
hX:
	kC = cE + 4
	if uint32(fZ) < uint32(kC) {
		goto hY
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if t5&-2139062144 == 0 {
		cE = kC
		goto hX
	}
	goto hG
hY:
	if cE == fZ {
		bt = kB
		goto bY
	}
	f0 = cE
	goto hF
hH:
	if 128 <= uint32(bt) {
		goto hZ
	}
	kD = 1
	cF = 20
	dI = kD
	dJ = 0
	dK = 64
	bT = kD
at:
	if -1 < Y {
		goto h0
	}
	t7 = 0
	t8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, t8, 16786371)
	a = m.M
	C = t7
	goto m
h1:
	uf = 0
	ug = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ug, 16786321)
	a = m.M
	C = uf
	goto m
hZ:
	f1 = 28
	if !(256 <= uint32(bt)) {
		kE = 1
		kF = 0
		cF = f1
		dI = kE
		dJ = kF
		dK = kF
		bT = kE
		goto at
	}
	if !(65536 <= uint32(bt)) {
		kG = 0
		cF = f1
		dI = kG
		dJ = 1
		dK = kG
		bT = 2
		goto at
	}
	if 1114112 <= uint32(bt) {
		goto h1
	}
	f2 = 0
	cF = f1
	dI = f2
	dJ = f2
	dK = f2
	bT = 4
	goto at
h0:
	if !(uint32(Y) < uint32(int32(uint32(cF^2147483647)>>(uint(base.I32_ctz(bT))%32)))) {
		t9 = Fn4137(m)
		a = m.M
		C = t9
		goto m
	}
	B = Fn2372(m, cF+bT*(Y+1))
	a = m.M
	if B == 0 {
		ua = Fn4137(m)
		a = m.M
		C = ua
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20225472
	kH = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < kH {
		goto h2
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = kH + 1
h2:
	Fn2197(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(B+8))) = Y
	kI = B + 16
	ub = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = ub&-256 | bT<<2 | dK | 32
	if !(127 < uint32(bt)) {
		uc = 0
		*(*uint8)(unsafe.Add(a, uint32(B+20+Y))) = uint8(uc)
		C = B
		goto m
	}
	f3 = B + 28
	if dI != 0 {
		ud = 0
		*(*uint8)(unsafe.Add(a, uint32(f3+Y))) = uint8(ud)
		*(*int64)(unsafe.Add(a, uint32(B+20))) = 0
		C = B
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(B+20))) = 0
	if dJ != 0 {
		ue = 0
		*(*uint16)(unsafe.Add(a, uint32(f3+Y<<1))) = uint16(ue)
		C = B
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f3+Y<<2))) = 0
	C = B
	goto m
hI:
	uh = *(*int32)(unsafe.Add(a, uint32(C+28)))
	kL = uh
	goto hL
hJ:
	kK = 20
	goto hK
hM:
	if D == 0 {
		goto b1
	}
	uj = *(*int32)(unsafe.Add(a, uint32(x+4)))
	uk = *(*int32)(unsafe.Add(a, uint32(uj+84)))
	if uk&33554432 == 0 {
		goto b1
	}
	kM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kM {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kM + 1
h3:
	ul = *(*int32)(unsafe.Add(a, uint32(x+16)))
	kN = x + 8
	f4 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if ul <= f4 {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(kN))) = f4 + 1
	um = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(um+f4<<2))) = D
	f5 = 0
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(D)))
	if f5 == 0 {
		goto h5
	}
	if 1073741823 < dL {
		aN = b
		aO = x
		aP = c
		goto h
	}
	kO = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kO
	if kO != 0 {
		aN = b
		aO = x
		aP = c
		goto h
	}
	oO = D
	oP = b
	oQ = x
	oR = c
	goto bt
b1:
	Fn4147(m, 16960581, 569)
	a = m.M
	f5 = -1
	goto b2
h4:
	un = Fn1566(m, x, D)
	a = m.M
	f5 = un
	goto b2
h5:
	if 1073741823 < dL {
		goto as
	}
	kP = dL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto as
	}
	Fn2144(m, D)
	a = m.M
	goto as
hN:
	c0 = dM + -1
	bd = b
	K = x
	be = c
	b2 = f6
	goto ae
gG:
	kV = g
	goto gH
gI:
	kW = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1])))
	if dQ == kW {
		goto h6
	}
	uq = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[1]))) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[2]))) = ur + -1
	Fn2197(m, dQ)
	a = m.M
	au = dQ
h7:
	if cG != 0 {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(au+12))) = 0
h9:
	k2 = *(*int32)(unsafe.Add(a, _consts[0]))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2+3836)))
	k4 = k3 + 4
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	f7 = au + -8
	*(*int32)(unsafe.Add(a, uint32(k5))) = f7
	k6 = au + -4
	ut = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k5 | ut&3
	*(*int32)(unsafe.Add(a, uint32(au+16))) = cG
	*(*int32)(unsafe.Add(a, uint32(au+8))) = cG
	k7 = k2 + 3824
	uu = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = uu + 1
	*(*int32)(unsafe.Add(a, uint32(f7))) = k3
	*(*int32)(unsafe.Add(a, uint32(k4))) = f7
	j = au
	goto bJ
b3:
	j = k1
	goto bJ
h6:
	kX = Fn4220(m, 20187664)
	a = m.M
	if kX == 0 {
		k1 = kW
		goto b3
	}
	au = kX
	goto h7
h8:
	kY = Fn2363(m, cG, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au+12))) = kY
	if kY != 0 {
		goto h9
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kZ {
		goto b4
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = k0
	if k0 != 0 {
		goto b4
	}
	Fn2144(m, au)
	a = m.M
b4:
	us = Fn4137(m)
	a = m.M
	k1 = us
	goto b3
gJ:
	bU = v
	bV = 0
ia:
	dR = Fn3155(m, h, bU, b, y, -1, 2)
	a = m.M
	if dR < 0 {
		goto ib
	}
	k8 = dR + y
	f8 = h + k8
	ac = bU - k8
	switch ac {
	case 0:
		G = 20275416
		goto au
	case 1:
		goto ic
	default:
	}
	f9 = h + bU
	cH = f8
id:
	lc = 127
	if uint32(f9) <= uint32(cH) {
		bu = lc
		goto b5
	}
	if cH&3 == 0 {
		goto ie
	}
	ga = cH
ig:
	uw = int32(*(*int8)(unsafe.Add(a, uint32(ga))))
	if -1 < uw {
		cH = ga + 1
		goto id
	}
ih:
	bu = 255
b5:
	if ac != 0 {
		goto ii
	}
	F = 20275416
n:
	if F == 0 {
		aJ = b
		aK = c
		aL = i
		aM = j
		goto j
	}
	lk = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if lk&32 == 0 {
		goto ij
	}
	if lk&64 != 0 {
		goto ik
	}
	ll = 28
il:
	lm = F + ll
im:
	if ac == 0 {
		G = F
		goto au
	}
	base.MemoryCopy(m, lm, f8, ac)
	G = F
au:
	if 11 < uint32(bV) {
		goto in
	}
	uI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uI+bV<<2))) = G
av:
	lr = bV + 1
	if lr != g {
		bU = dR
		bV = lr
		goto ia
	}
	z = dR
	cW = g
	goto ah
ib:
	if bV != 0 {
		z = bU
		cW = bV
		goto ah
	}
	ls = bU
	goto gK
ic:
	k9 = int32(*(*int8)(unsafe.Add(a, uint32(f8))))
	la = k9 & 255
	if k9 < 0 {
		goto io
	}
	lb = la*24 + 20302276
ip:
	G = lb
	goto au
io:
	lb = la<<5 + 20301252
	goto ip
ie:
	cI = cH
iq:
	ld = cI + 4
	if uint32(f9) < uint32(ld) {
		goto ir
	}
	uv = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uv&-2139062144 == 0 {
		cI = ld
		goto iq
	}
	goto ih
ir:
	if cI == f9 {
		bu = lc
		goto b5
	}
	ga = cI
	goto ig
ii:
	if 128 <= uint32(bu) {
		goto is
	}
	le = 1
	cJ = 20
	dS = le
	dT = 0
	dU = 64
	bW = le
aw:
	if -1 < ac {
		goto it
	}
	ux = 0
	uy = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, uy, 16786371)
	a = m.M
	F = ux
	goto n
iu:
	uF = 0
	uG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, uG, 16786321)
	a = m.M
	F = uF
	goto n
is:
	gb = 28
	if !(256 <= uint32(bu)) {
		lf = 1
		lg = 0
		cJ = gb
		dS = lf
		dT = lg
		dU = lg
		bW = lf
		goto aw
	}
	if !(65536 <= uint32(bu)) {
		lh = 0
		cJ = gb
		dS = lh
		dT = 1
		dU = lh
		bW = 2
		goto aw
	}
	if 1114112 <= uint32(bu) {
		goto iu
	}
	gc = 0
	cJ = gb
	dS = gc
	dT = gc
	dU = gc
	bW = 4
	goto aw
it:
	if !(uint32(ac) < uint32(int32(uint32(cJ^2147483647)>>(uint(base.I32_ctz(bW))%32)))) {
		uz = Fn4137(m)
		a = m.M
		F = uz
		goto n
	}
	E = Fn2372(m, cJ+bW*(ac+1))
	a = m.M
	if E == 0 {
		uA = Fn4137(m)
		a = m.M
		F = uA
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20225472
	li = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < li {
		goto iv
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = li + 1
iv:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+8))) = ac
	lj = E + 16
	uB = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = uB&-256 | bW<<2 | dU | 32
	if !(127 < uint32(bu)) {
		uC = 0
		*(*uint8)(unsafe.Add(a, uint32(E+20+ac))) = uint8(uC)
		F = E
		goto n
	}
	gd = E + 28
	if dS != 0 {
		uD = 0
		*(*uint8)(unsafe.Add(a, uint32(gd+ac))) = uint8(uD)
		*(*int64)(unsafe.Add(a, uint32(E+20))) = 0
		F = E
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(E+20))) = 0
	if dT != 0 {
		uE = 0
		*(*uint16)(unsafe.Add(a, uint32(gd+ac<<1))) = uint16(uE)
		F = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(gd+ac<<2))) = 0
	F = E
	goto n
ij:
	uH = *(*int32)(unsafe.Add(a, uint32(F+28)))
	lm = uH
	goto im
ik:
	ll = 20
	goto il
in:
	if G == 0 {
		goto b6
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	uK = *(*int32)(unsafe.Add(a, uint32(uJ+84)))
	if uK&33554432 == 0 {
		goto b6
	}
	ln = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ln {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ln + 1
iw:
	uL = *(*int32)(unsafe.Add(a, uint32(j+16)))
	lo = j + 8
	ge = *(*int32)(unsafe.Add(a, uint32(lo)))
	if uL <= ge {
		goto ix
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = ge + 1
	uM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(uM+ge<<2))) = G
	gf = 0
b7:
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if gf == 0 {
		goto iy
	}
	if 1073741823 < dV {
		aJ = b
		aK = c
		aL = i
		aM = j
		goto j
	}
	lp = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lp
	if lp != 0 {
		aJ = b
		aK = c
		aL = i
		aM = j
		goto j
	}
	ok = G
	ol = b
	om = c
	on = i
	oo = j
	goto bv
b6:
	Fn4147(m, 16960581, 569)
	a = m.M
	gf = -1
	goto b7
ix:
	uN = Fn1566(m, j, G)
	a = m.M
	gf = uN
	goto b7
iy:
	if 1073741823 < dV {
		goto av
	}
	lq = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lq
	if lq != 0 {
		goto av
	}
	Fn2144(m, G)
	a = m.M
	goto av
gn:
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	lu = 11
	if g < lu {
		goto iz
	}
	lv = lu
iA:
	cK = lv + 1
	if -1 < cK {
		goto iB
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	o = 0
b8:
	if o == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	dY = v + -1
	if dY < 0 {
		lO = dY
		goto b9
	}
	dZ = g & (g>>31 ^ -1)
	if dZ == 0 {
		d4 = dY
		d5 = dZ
		goto ax
	}
	cL = dY
	cM = 0
iC:
	d0 = 0
	d1 = h + cL<<1
iD:
	uY = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if uY != uS&65535 {
		goto iE
	}
	lI = 0
	ad = Fn3057(m, d1+2, lI-d0)
	a = m.M
	if ad == lI {
		goto l
	}
	if 11 < uint32(cM) {
		goto iF
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(uZ+cM<<2))) = ad
ay:
	gj = cM + 1
	d3 = cL + d0
	if d3 <= 0 {
		goto iG
	}
	if gj == dZ {
		goto iH
	}
	cL = d3 + -1
	cM = gj
	goto iC
gm:
	uQ = 0
	uR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, uR, 16862115)
	a = m.M
	e = b
	f = c
	d = uQ
	goto a
iz:
	lv = g
	goto iA
iB:
	lw = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1])))
	if dX == lw {
		goto iI
	}
	uT = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[1]))) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2]))) = uU + -1
	Fn2197(m, dX)
	a = m.M
	av = dX
iJ:
	if cK != 0 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(av+12))) = 0
iL:
	lC = *(*int32)(unsafe.Add(a, _consts[0]))
	lD = *(*int32)(unsafe.Add(a, uint32(lC+3836)))
	lE = lD + 4
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	gg = av + -8
	*(*int32)(unsafe.Add(a, uint32(lF))) = gg
	lG = av + -4
	uW = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lF | uW&3
	*(*int32)(unsafe.Add(a, uint32(av+16))) = cK
	*(*int32)(unsafe.Add(a, uint32(av+8))) = cK
	lH = lC + 3824
	uX = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = uX + 1
	*(*int32)(unsafe.Add(a, uint32(gg))) = lD
	*(*int32)(unsafe.Add(a, uint32(lE))) = gg
	o = av
	goto b8
ca:
	o = lB
	goto b8
iI:
	lx = Fn4220(m, 20187664)
	a = m.M
	if lx == 0 {
		lB = lw
		goto ca
	}
	av = lx
	goto iJ
iK:
	ly = Fn2363(m, cK, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av+12))) = ly
	if ly != 0 {
		goto iL
	}
	lz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lz {
		goto cb
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lA
	if lA != 0 {
		goto cb
	}
	Fn2144(m, av)
	a = m.M
cb:
	uV = Fn4137(m)
	a = m.M
	lB = uV
	goto ca
b9:
	u5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if u5 != 20225472 {
		eA = lO
		b0 = 0
		goto al
	}
	lP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lP {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lP + 1
iM:
	u6 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(u6))) = l0
	gM = 1
	goto ak
ax:
	if d5 != 0 {
		eA = d4
		b0 = d5
		goto al
	}
	lO = d4
	goto b9
iH:
	d4 = d3 + -1
	d5 = dZ
	goto ax
iN:
	d4 = cL
	d5 = cM
	goto ax
iE:
	lN = d0 + -1
	if 0 < cL+lN+1 {
		d0 = lN
		d1 = d1 + -2
		goto iD
	}
	goto iN
iF:
	if ad == 0 {
		goto cc
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	u1 = *(*int32)(unsafe.Add(a, uint32(u0+84)))
	if u1&33554432 == 0 {
		goto cc
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lJ {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = lJ + 1
iO:
	u2 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	lK = o + 8
	gh = *(*int32)(unsafe.Add(a, uint32(lK)))
	if u2 <= gh {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = gh + 1
	u3 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(u3+gh<<2))) = ad
	gi = 0
cd:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gi == 0 {
		goto iQ
	}
	if 1073741823 < d2 {
		goto l
	}
	lL = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lL
	if lL != 0 {
		goto l
	}
	nS = ad
	goto by
cc:
	Fn4147(m, 16960581, 569)
	a = m.M
	gi = -1
	goto cd
iP:
	u4 = Fn1566(m, o, ad)
	a = m.M
	gi = u4
	goto cd
iQ:
	if 1073741823 < d2 {
		goto ay
	}
	lM = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lM
	if lM != 0 {
		goto ay
	}
	Fn2144(m, ad)
	a = m.M
	goto ay
iG:
	eA = d3 + -1
	b0 = gj
	goto al
gp:
	lR = g
	goto gq
gr:
	lS = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	if d7 == lS {
		goto iR
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1]))) = u7
	u8 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[2]))) = u8 + -1
	Fn2197(m, d7)
	a = m.M
	aw = d7
iS:
	if cN != 0 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = 0
iU:
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+3836)))
	l3 = lZ + 4
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gk = aw + -8
	*(*int32)(unsafe.Add(a, uint32(l4))) = gk
	l5 = aw + -4
	va = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = l4 | va&3
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = cN
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = cN
	l6 = lY + 3824
	vb = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = vb + 1
	*(*int32)(unsafe.Add(a, uint32(gk))) = lZ
	*(*int32)(unsafe.Add(a, uint32(l3))) = gk
	p = aw
	goto bG
ce:
	p = lX
	goto bG
iR:
	lT = Fn4220(m, 20187664)
	a = m.M
	if lT == 0 {
		lX = lS
		goto ce
	}
	aw = lT
	goto iS
iT:
	lU = Fn2363(m, cN, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = lU
	if lU != 0 {
		goto iU
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lV {
		goto cf
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lW
	if lW != 0 {
		goto cf
	}
	Fn2144(m, aw)
	a = m.M
cf:
	u9 = Fn4137(m)
	a = m.M
	lX = u9
	goto ce
gs:
	l7 = 0
	cO = l7
	cP = v
	gl = l7
iV:
	d8 = Fn3153(m, h, cP, b, y, -1, 2)
	a = m.M
	if d8 < 0 {
		goto iW
	}
	l8 = d8 + y
	ae = Fn3057(m, h+l8<<1, cP-l8)
	a = m.M
	if ae == 0 {
		goto c
	}
	if 11 < uint32(cO) {
		goto iX
	}
	vc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(vc+gl))) = ae
az:
	md = cO + 1
	if g != md {
		cO = md
		cP = d8
		gl = gl + 4
		goto iV
	}
	bZ = g
	nu = d8
	goto bC
iW:
	if cO != 0 {
		bZ = cO
		nu = cP
		goto bC
	}
	me = cP
	goto gt
iX:
	if ae == 0 {
		goto cg
	}
	vd = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ve = *(*int32)(unsafe.Add(a, uint32(vd+84)))
	if ve&33554432 == 0 {
		goto cg
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < l9 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = l9 + 1
iY:
	vf = *(*int32)(unsafe.Add(a, uint32(p+16)))
	ma = p + 8
	gm = *(*int32)(unsafe.Add(a, uint32(ma)))
	if vf <= gm {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = gm + 1
	vg = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(vg+gm<<2))) = ae
	gn = 0
ch:
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gn == 0 {
		goto i0
	}
	if 1073741823 < d9 {
		goto c
	}
	mb = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mb
	if mb != 0 {
		goto c
	}
	nG = ae
	goto bz
cg:
	Fn4147(m, 16960581, 569)
	a = m.M
	gn = -1
	goto ch
iZ:
	vh = Fn1566(m, p, ae)
	a = m.M
	gn = vh
	goto ch
i0:
	if 1073741823 < d9 {
		goto az
	}
	mc = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mc
	if mc != 0 {
		goto az
	}
	Fn2144(m, ae)
	a = m.M
	goto az
gu:
	mg = 0
	mh = Fn3057(m, h, me)
	a = m.M
	if mh == mg {
		goto c
	}
	gI = mg
	ny = mh
	goto bB
o:
	gF = 0
	ns = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ns {
		e = b
		f = c
		d = gF
		goto a
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nt
	if nt != 0 {
		e = b
		f = c
		d = gF
		goto a
	}
	Fn2144(m, q)
	a = m.M
	e = b
	f = c
	d = gF
	goto a
ci:
	Fn2144(m, nr)
	a = m.M
	goto o
aA:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = gD
	if q == 0 {
		goto i1
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(v4+87))))
	if v5&2 != 0 {
		goto i2
	}
i1:
	Fn4147(m, 16960581, 3269)
	a = m.M
	nq = -1
i3:
	if nq < 0 {
		goto o
	}
	e = b
	f = c
	d = q
	goto a
aB:
	if es < -1 {
		gD = bY
		goto aA
	}
	ai = Fn3058(m, h, es+1)
	a = m.M
	if ai == 0 {
		goto o
	}
	if 11 < bY {
		goto i4
	}
	vY = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(vY+bY<<2))) = ai
aC:
	gD = bY + 1
	goto aA
ga:
	vm = *(*int32)(unsafe.Add(a, uint32(b)))
	mi = 11
	if g < mi {
		goto i5
	}
	mj = mi
i6:
	cQ = mj + 1
	if -1 < cQ {
		goto i7
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	q = 0
cj:
	if q == 0 {
		e = b
		f = c
		d = i
		goto a
	}
	ec = v + -1
	if ec < 0 {
		mC = ec
		goto ck
	}
	ed = g & (g>>31 ^ -1)
	if ed == 0 {
		ei = ec
		ej = ed
		goto aD
	}
	cR = ec
	cS = 0
i8:
	ee = 0
	ef = h + cR<<2
i9:
	vs = *(*int32)(unsafe.Add(a, uint32(ef)))
	if vs != vm {
		goto ja
	}
	mw = 0
	af = Fn3058(m, ef+4, mw-ee)
	a = m.M
	if af == mw {
		goto o
	}
	if 11 < uint32(cS) {
		goto jb
	}
	vt = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(vt+cS<<2))) = af
aE:
	gs = cS + 1
	eh = cR + ee
	if eh <= 0 {
		goto jc
	}
	if gs == ed {
		goto jd
	}
	cR = eh + -1
	cS = gs
	goto i8
f9:
	vk = 0
	vl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, vl, 16862115)
	a = m.M
	e = b
	f = c
	d = vk
	goto a
i5:
	mj = g
	goto i6
i7:
	mk = 0
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	if eb == mk {
		goto je
	}
	vn = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1]))) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[2]))) = vo + -1
	Fn2197(m, eb)
	a = m.M
	ax = eb
jf:
	if cQ != 0 {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = 0
jh:
	mq = *(*int32)(unsafe.Add(a, _consts[0]))
	mr = *(*int32)(unsafe.Add(a, uint32(mq+3836)))
	ms = mr + 4
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	gp = ax + -8
	*(*int32)(unsafe.Add(a, uint32(mt))) = gp
	mu = ax + -4
	vq = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mt | vq&3
	*(*int32)(unsafe.Add(a, uint32(ax+16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(ax+8))) = cQ
	mv = mq + 3824
	vr = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = vr + 1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mr
	*(*int32)(unsafe.Add(a, uint32(ms))) = gp
	q = ax
	goto cj
cl:
	q = mp
	goto cj
je:
	ml = Fn4220(m, 20187664)
	a = m.M
	if ml == 0 {
		mp = mk
		goto cl
	}
	ax = ml
	goto jf
jg:
	mm = Fn2363(m, cQ, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = mm
	if mm != 0 {
		goto jh
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mn {
		goto cm
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mo
	if mo != 0 {
		goto cm
	}
	Fn2144(m, ax)
	a = m.M
cm:
	vp = Fn4137(m)
	a = m.M
	mp = vp
	goto cl
ck:
	vz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if vz != 20225472 {
		es = mC
		bY = 0
		goto aB
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mD {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mD + 1
ji:
	vA = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(vA))) = l0
	gD = 1
	goto aA
aD:
	if ej != 0 {
		es = ei
		bY = ej
		goto aB
	}
	mC = ei
	goto ck
jd:
	ei = eh + -1
	ej = ed
	goto aD
jj:
	ei = cR
	ej = cS
	goto aD
ja:
	mB = ee + -1
	if 0 < cR+mB+1 {
		ee = mB
		ef = ef + -4
		goto i9
	}
	goto jj
jb:
	if af == 0 {
		goto cn
	}
	vu = *(*int32)(unsafe.Add(a, uint32(q+4)))
	vv = *(*int32)(unsafe.Add(a, uint32(vu+84)))
	if vv&33554432 == 0 {
		goto cn
	}
	mx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mx {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = mx + 1
jk:
	vw = *(*int32)(unsafe.Add(a, uint32(q+16)))
	my = q + 8
	gq = *(*int32)(unsafe.Add(a, uint32(my)))
	if vw <= gq {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(my))) = gq + 1
	vx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(vx+gq<<2))) = af
	gr = 0
co:
	eg = *(*int32)(unsafe.Add(a, uint32(af)))
	if gr == 0 {
		goto jm
	}
	if 1073741823 < eg {
		goto o
	}
	mz = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mz
	if mz != 0 {
		goto o
	}
	nr = af
	goto ci
cn:
	Fn4147(m, 16960581, 569)
	a = m.M
	gr = -1
	goto co
jl:
	vy = Fn1566(m, q, af)
	a = m.M
	gr = vy
	goto co
jm:
	if 1073741823 < eg {
		goto aE
	}
	mA = eg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mA
	if mA != 0 {
		goto aE
	}
	Fn2144(m, af)
	a = m.M
	goto aE
jc:
	es = eh + -1
	bY = gs
	goto aB
gb:
	mF = g
	goto gc
gd:
	mG = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	if el == mG {
		goto jn
	}
	vB = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1]))) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[2]))) = vC + -1
	Fn2197(m, el)
	a = m.M
	ay = el
jo:
	if cT != 0 {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = 0
jq:
	mM = *(*int32)(unsafe.Add(a, _consts[0]))
	mN = *(*int32)(unsafe.Add(a, uint32(mM+3836)))
	mO = mN + 4
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	gt = ay + -8
	*(*int32)(unsafe.Add(a, uint32(mP))) = gt
	mQ = ay + -4
	vE = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mP | vE&3
	*(*int32)(unsafe.Add(a, uint32(ay+16))) = cT
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = cT
	mR = mM + 3824
	vF = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = vF + 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = mN
	*(*int32)(unsafe.Add(a, uint32(mO))) = gt
	r = ay
	goto bF
cp:
	r = mL
	goto bF
jn:
	mH = Fn4220(m, 20187664)
	a = m.M
	if mH == 0 {
		mL = mG
		goto cp
	}
	ay = mH
	goto jo
jp:
	mI = Fn2363(m, cT, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = mI
	if mI != 0 {
		goto jq
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mJ {
		goto cq
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mK
	if mK != 0 {
		goto cq
	}
	Fn2144(m, ay)
	a = m.M
cq:
	vD = Fn4137(m)
	a = m.M
	mL = vD
	goto cp
d:
	ng = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ng {
		e = b
		f = c
		d = i
		goto a
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nh
	if nh != 0 {
		e = b
		f = c
		d = i
		goto a
	}
	Fn2144(m, r)
	a = m.M
	e = b
	f = c
	d = i
	goto a
cr:
	Fn2144(m, nf)
	a = m.M
	goto d
P:
	m9 = ep + 1
	goto gi
jr:
	if 1073741823 < eo {
		ep = bX
		goto P
	}
	m8 = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = m8
	if m8 != 0 {
		ep = bX
		goto P
	}
	Fn2144(m, ah)
	a = m.M
	ep = bX
	goto P
cs:
	vT = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(vT+gz<<2))) = m7
	ep = gz
	goto P
ct:
	ah = Fn3058(m, h, m3)
	a = m.M
	if ah == 0 {
		goto d
	}
	if bX <= 11 {
		gz = bX
		m7 = ah
		goto cs
	}
	if ah == 0 {
		goto cu
	}
	vO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	vP = *(*int32)(unsafe.Add(a, uint32(vO+84)))
	if vP&33554432 == 0 {
		goto cu
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < m4 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = m4 + 1
js:
	vQ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	m5 = r + 8
	gx = *(*int32)(unsafe.Add(a, uint32(m5)))
	if vQ <= gx {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = gx + 1
	vR = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(vR+gx<<2))) = ah
	gy = 0
cv:
	eo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gy == 0 {
		goto jr
	}
	if 1073741823 < eo {
		goto d
	}
	m6 = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = m6
	if m6 == 0 {
		nf = ah
		goto cr
	}
	goto d
ge:
	mS = 0
	cU = mS
	cV = v
	gu = mS
ju:
	em = Fn3154(m, h, cV, b, y, -1, 2)
	a = m.M
	if em < 0 {
		goto jv
	}
	mT = em + y
	ag = Fn3058(m, h+mT<<2, cV-mT)
	a = m.M
	if ag == 0 {
		goto d
	}
	if 11 < uint32(cU) {
		goto jw
	}
	vG = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(vG+gu))) = ag
aF:
	mY = cU + 1
	if g != mY {
		cU = mY
		cV = em
		gu = gu + 4
		goto ju
	}
	bX = g
	m3 = em
	goto ct
jv:
	if cU != 0 {
		bX = cU
		m3 = cV
		goto ct
	}
	mZ = cV
	goto gf
jw:
	if ag == 0 {
		goto cw
	}
	vH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	vI = *(*int32)(unsafe.Add(a, uint32(vH+84)))
	if vI&33554432 == 0 {
		goto cw
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mU {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = mU + 1
jx:
	vJ = *(*int32)(unsafe.Add(a, uint32(r+16)))
	mV = r + 8
	gv = *(*int32)(unsafe.Add(a, uint32(mV)))
	if vJ <= gv {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = gv + 1
	vK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(vK+gv<<2))) = ag
	gw = 0
cx:
	en = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gw == 0 {
		goto jz
	}
	if 1073741823 < en {
		goto d
	}
	mW = en + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mW
	if mW != 0 {
		goto d
	}
	nf = ag
	goto cr
cw:
	Fn4147(m, 16960581, 569)
	a = m.M
	gw = -1
	goto cx
jy:
	vL = Fn1566(m, r, ag)
	a = m.M
	gw = vL
	goto cx
jz:
	if 1073741823 < en {
		goto aF
	}
	mX = en + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mX
	if mX != 0 {
		goto aF
	}
	Fn2144(m, ag)
	a = m.M
	goto aF
gg:
	m1 = 0
	m2 = Fn3058(m, h, mZ)
	a = m.M
	if m2 == m1 {
		goto d
	}
	gz = m1
	m7 = m2
	goto cs
cu:
	Fn4147(m, 16960581, 569)
	a = m.M
	gy = -1
	goto cv
jt:
	vS = Fn1566(m, r, ah)
	a = m.M
	gy = vS
	goto cv
gk:
	na = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if na < 2 {
		goto cy
	}
	gA = *(*int32)(unsafe.Add(a, uint32(r+12)))
	nb = gA + na<<2 + -4
	if uint32(nb) <= uint32(gA) {
		goto cy
	}
	eq = gA
	er = nb
jA:
	vW = *(*int32)(unsafe.Add(a, uint32(eq)))
	vX = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = vX
	*(*int32)(unsafe.Add(a, uint32(er))) = vW
	nc = eq + 4
	nd = er + -4
	if uint32(nc) < uint32(nd) {
		eq = nc
		er = nd
		goto jA
	}
cy:
	ne = 0
	goto gl
i4:
	if ai == 0 {
		goto cz
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ+84)))
	if v0&33554432 == 0 {
		goto cz
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ni {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ni + 1
jB:
	v1 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	nj = q + 8
	gB = *(*int32)(unsafe.Add(a, uint32(nj)))
	if v1 <= gB {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(nj))) = gB + 1
	v2 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int32)(unsafe.Add(a, uint32(v2+gB<<2))) = ai
	gC = 0
cA:
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if gC == 0 {
		goto jD
	}
	if 1073741823 < et {
		goto o
	}
	nk = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nk
	if nk == 0 {
		nr = ai
		goto ci
	}
	goto o
cz:
	Fn4147(m, 16960581, 569)
	a = m.M
	gC = -1
	goto cA
jC:
	v3 = Fn1566(m, q, ai)
	a = m.M
	gC = v3
	goto cA
jD:
	if 1073741823 < et {
		goto aC
	}
	nl = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nl
	if nl != 0 {
		goto aC
	}
	Fn2144(m, ai)
	a = m.M
	goto aC
i2:
	nm = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if nm < 2 {
		goto cB
	}
	gE = *(*int32)(unsafe.Add(a, uint32(q+12)))
	nn = gE + nm<<2 + -4
	if uint32(nn) <= uint32(gE) {
		goto cB
	}
	eu = gE
	ev = nn
jE:
	v6 = *(*int32)(unsafe.Add(a, uint32(eu)))
	v7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = v7
	*(*int32)(unsafe.Add(a, uint32(ev))) = v6
	no = eu + 4
	np = ev + -4
	if uint32(no) < uint32(np) {
		eu = no
		ev = np
		goto jE
	}
cB:
	nq = 0
	goto i3
bD:
	Fn4147(m, 16960581, 569)
	a = m.M
	gH = -1
	goto bE
f8:
	wc = Fn1566(m, p, aj)
	a = m.M
	gH = wc
	goto bE
f4:
	nB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if nB < 2 {
		goto cC
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	nC = gJ + nB<<2 + -4
	if uint32(nC) <= uint32(gJ) {
		goto cC
	}
	ey = gJ
	ez = nC
jF:
	wg = *(*int32)(unsafe.Add(a, uint32(ey)))
	wh = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = wh
	*(*int32)(unsafe.Add(a, uint32(ez))) = wg
	nD = ey + 4
	nE = ez + -4
	if uint32(nD) < uint32(nE) {
		ey = nD
		ez = nE
		goto jF
	}
cC:
	nF = 0
	goto f5
f2:
	if ak == 0 {
		goto cD
	}
	wj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	wk = *(*int32)(unsafe.Add(a, uint32(wj+84)))
	if wk&33554432 == 0 {
		goto cD
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nJ {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = nJ + 1
jG:
	wl = *(*int32)(unsafe.Add(a, uint32(o+16)))
	nK = o + 8
	gK = *(*int32)(unsafe.Add(a, uint32(nK)))
	if wl <= gK {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(nK))) = gK + 1
	wm = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(wm+gK<<2))) = ak
	gL = 0
cE:
	eB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gL == 0 {
		goto jI
	}
	if 1073741823 < eB {
		goto l
	}
	nL = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nL
	if nL == 0 {
		nS = ak
		goto by
	}
	goto l
cD:
	Fn4147(m, 16960581, 569)
	a = m.M
	gL = -1
	goto cE
jH:
	wn = Fn1566(m, o, ak)
	a = m.M
	gL = wn
	goto cE
jI:
	if 1073741823 < eB {
		goto am
	}
	nM = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nM
	if nM != 0 {
		goto am
	}
	Fn2144(m, ak)
	a = m.M
	goto am
f0:
	nN = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if nN < 2 {
		goto cF
	}
	gN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	nO = gN + nN<<2 + -4
	if uint32(nO) <= uint32(gN) {
		goto cF
	}
	eC = gN
	eD = nO
jJ:
	wq = *(*int32)(unsafe.Add(a, uint32(eC)))
	wr = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = wr
	*(*int32)(unsafe.Add(a, uint32(eD))) = wq
	nP = eC + 4
	nQ = eD + -4
	if uint32(nP) < uint32(nQ) {
		eC = nP
		eD = nQ
		goto jJ
	}
cF:
	nR = 0
	goto f1
fO:
	nV = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	nW = nV & 255
	if nV < 0 {
		goto jK
	}
	nX = nW*24 + 20302276
jL:
	J = nX
	goto ai
jK:
	nX = nW<<5 + 20301252
	goto jL
fQ:
	cY = cX
jM:
	nZ = cY + 4
	if uint32(gP) < uint32(nZ) {
		goto jN
	}
	ws = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ws&-2139062144 == 0 {
		cY = nZ
		goto jM
	}
	goto fS
jN:
	if cY == gP {
		bv = nY
		goto bx
	}
	gQ = cY
	goto fR
fT:
	if 128 <= uint32(bv) {
		goto jO
	}
	n0 = 1
	cZ = 20
	eE = n0
	eF = 0
	eG = 64
	b1 = n0
aG:
	if -1 < z {
		goto jP
	}
	wu = 0
	wv = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wv, 16786371)
	a = m.M
	I = wu
	goto k
jQ:
	wC = 0
	wD = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wD, 16786321)
	a = m.M
	I = wC
	goto k
jO:
	gR = 28
	if !(256 <= uint32(bv)) {
		n1 = 1
		n2 = 0
		cZ = gR
		eE = n1
		eF = n2
		eG = n2
		b1 = n1
		goto aG
	}
	if !(65536 <= uint32(bv)) {
		n3 = 0
		cZ = gR
		eE = n3
		eF = 1
		eG = n3
		b1 = 2
		goto aG
	}
	if 1114112 <= uint32(bv) {
		goto jQ
	}
	gS = 0
	cZ = gR
	eE = gS
	eF = gS
	eG = gS
	b1 = 4
	goto aG
jP:
	if !(uint32(z) < uint32(int32(uint32(cZ^2147483647)>>(uint(base.I32_ctz(b1))%32)))) {
		ww = Fn4137(m)
		a = m.M
		I = ww
		goto k
	}
	H = Fn2372(m, cZ+b1*(z+1))
	a = m.M
	if H == 0 {
		wx = Fn4137(m)
		a = m.M
		I = wx
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20225472
	n4 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < n4 {
		goto jR
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = n4 + 1
jR:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = z
	n5 = H + 16
	wy = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = wy&-256 | b1<<2 | eG | 32
	if !(127 < uint32(bv)) {
		wz = 0
		*(*uint8)(unsafe.Add(a, uint32(H+20+z))) = uint8(wz)
		I = H
		goto k
	}
	gT = H + 28
	if eE != 0 {
		wA = 0
		*(*uint8)(unsafe.Add(a, uint32(gT+z))) = uint8(wA)
		*(*int64)(unsafe.Add(a, uint32(H+20))) = 0
		I = H
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(H+20))) = 0
	if eF != 0 {
		wB = 0
		*(*uint16)(unsafe.Add(a, uint32(gT+z<<1))) = uint16(wB)
		I = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(gT+z<<2))) = 0
	I = H
	goto k
fU:
	wE = *(*int32)(unsafe.Add(a, uint32(I+28)))
	n8 = wE
	goto fX
fV:
	n7 = 20
	goto fW
fY:
	if J == 0 {
		goto cG
	}
	wG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	wH = *(*int32)(unsafe.Add(a, uint32(wG+84)))
	if wH&33554432 == 0 {
		goto cG
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < n9 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = n9 + 1
jS:
	wI = *(*int32)(unsafe.Add(a, uint32(j+16)))
	oa = j + 8
	gU = *(*int32)(unsafe.Add(a, uint32(oa)))
	if wI <= gU {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(oa))) = gU + 1
	wJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(wJ+gU<<2))) = J
	gV = 0
cH:
	eH = *(*int32)(unsafe.Add(a, uint32(J)))
	if gV == 0 {
		goto jU
	}
	if 1073741823 < eH {
		aJ = b
		aK = c
		aL = i
		aM = j
		goto j
	}
	ob = eH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ob
	if ob == 0 {
		ok = J
		ol = b
		om = c
		on = i
		oo = j
		goto bv
	}
	aJ = b
	aK = c
	aL = i
	aM = j
	goto j
cG:
	Fn4147(m, 16960581, 569)
	a = m.M
	gV = -1
	goto cH
jT:
	wK = Fn1566(m, j, J)
	a = m.M
	gV = wK
	goto cH
jU:
	if 1073741823 < eH {
		goto aj
	}
	oc = eH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oc
	if oc != 0 {
		goto aj
	}
	Fn2144(m, J)
	a = m.M
	goto aj
fM:
	of = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if of < 2 {
		goto cI
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	og = gY + of<<2 + -4
	if uint32(og) <= uint32(gY) {
		goto cI
	}
	eI = gY
	eJ = og
jV:
	wN = *(*int32)(unsafe.Add(a, uint32(eI)))
	wO = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = wO
	*(*int32)(unsafe.Add(a, uint32(eJ))) = wN
	oh = eI + 4
	oi = eJ + -4
	if uint32(oh) < uint32(oi) {
		eI = oh
		eJ = oi
		goto jV
	}
cI:
	oj = 0
	goto fN
fA:
	or = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	os = or & 255
	if or < 0 {
		goto jW
	}
	ot = os*24 + 20302276
jX:
	O = ot
	goto af
jW:
	ot = os<<5 + 20301252
	goto jX
fC:
	c2 = c1
jY:
	ov = c2 + 4
	if uint32(gZ) < uint32(ov) {
		goto jZ
	}
	wP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if wP&-2139062144 == 0 {
		c2 = ov
		goto jY
	}
	goto fE
jZ:
	if c2 == gZ {
		bw = ou
		goto bu
	}
	g0 = c2
	goto fD
fF:
	if 128 <= uint32(bw) {
		goto j0
	}
	ow = 1
	c3 = 20
	eK = ow
	eL = 0
	eM = 64
	b3 = ow
aH:
	if -1 < al {
		goto j1
	}
	wR = 0
	wS = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, wS, 16786371)
	a = m.M
	N = wR
	goto i
j2:
	wZ = 0
	w0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, w0, 16786321)
	a = m.M
	N = wZ
	goto i
j0:
	g1 = 28
	if !(256 <= uint32(bw)) {
		ox = 1
		oy = 0
		c3 = g1
		eK = ox
		eL = oy
		eM = oy
		b3 = ox
		goto aH
	}
	if !(65536 <= uint32(bw)) {
		oz = 0
		c3 = g1
		eK = oz
		eL = 1
		eM = oz
		b3 = 2
		goto aH
	}
	if 1114112 <= uint32(bw) {
		goto j2
	}
	g2 = 0
	c3 = g1
	eK = g2
	eL = g2
	eM = g2
	b3 = 4
	goto aH
j1:
	if !(uint32(al) < uint32(int32(uint32(c3^2147483647)>>(uint(base.I32_ctz(b3))%32)))) {
		wT = Fn4137(m)
		a = m.M
		N = wT
		goto i
	}
	L = Fn2372(m, c3+b3*(c0+2))
	a = m.M
	if L == 0 {
		wU = Fn4137(m)
		a = m.M
		N = wU
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20225472
	oA = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < oA {
		goto j3
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = oA + 1
j3:
	Fn2197(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = al
	oB = L + 16
	wV = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = wV&-256 | b3<<2 | eM | 32
	if !(127 < uint32(bw)) {
		wW = 0
		*(*uint8)(unsafe.Add(a, uint32(L+20+al))) = uint8(wW)
		N = L
		goto i
	}
	g3 = L + 28
	if eK != 0 {
		wX = 0
		*(*uint8)(unsafe.Add(a, uint32(g3+al))) = uint8(wX)
		*(*int64)(unsafe.Add(a, uint32(L+20))) = 0
		N = L
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(L+20))) = 0
	if eL != 0 {
		wY = 0
		*(*uint16)(unsafe.Add(a, uint32(g3+al<<1))) = uint16(wY)
		N = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g3+al<<2))) = 0
	N = L
	goto i
fG:
	w1 = *(*int32)(unsafe.Add(a, uint32(N+28)))
	oE = w1
	goto fJ
fH:
	oD = 20
	goto fI
fK:
	if O == 0 {
		goto cJ
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	w4 = *(*int32)(unsafe.Add(a, uint32(w3+84)))
	if w4&33554432 == 0 {
		goto cJ
	}
	oF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < oF {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = oF + 1
j4:
	w5 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	oG = K + 8
	g4 = *(*int32)(unsafe.Add(a, uint32(oG)))
	if w5 <= g4 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(oG))) = g4 + 1
	w6 = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(w6+g4<<2))) = O
	g5 = 0
cK:
	eN = *(*int32)(unsafe.Add(a, uint32(O)))
	if g5 == 0 {
		goto j6
	}
	if 1073741823 < eN {
		aN = bd
		aO = K
		aP = be
		goto h
	}
	oH = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = oH
	if oH == 0 {
		oO = O
		oP = bd
		oQ = K
		oR = be
		goto bt
	}
	aN = bd
	aO = K
	aP = be
	goto h
cJ:
	Fn4147(m, 16960581, 569)
	a = m.M
	g5 = -1
	goto cK
j5:
	w7 = Fn1566(m, K, O)
	a = m.M
	g5 = w7
	goto cK
j6:
	if 1073741823 < eN {
		goto ag
	}
	oI = eN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = oI
	if oI != 0 {
		goto ag
	}
	Fn2144(m, O)
	a = m.M
	goto ag
fy:
	oJ = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	if oJ < 2 {
		goto cL
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	oK = g7 + oJ<<2 + -4
	if uint32(oK) <= uint32(g7) {
		goto cL
	}
	eQ = g7
	eR = oK
j7:
	xa = *(*int32)(unsafe.Add(a, uint32(eQ)))
	xb = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = xb
	*(*int32)(unsafe.Add(a, uint32(eR))) = xa
	oL = eQ + 4
	oM = eR + -4
	if uint32(oL) < uint32(oM) {
		eQ = oL
		eR = oM
		goto j7
	}
cL:
	oN = 0
	goto fz
ft:
	if az != 0 {
		goto j8
	}
	aQ = 20275416
Q:
	if aQ == 0 {
		goto g
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	if o0&32 == 0 {
		goto j9
	}
	if o0&64 != 0 {
		goto ka
	}
	o1 = 28
kb:
	o2 = aQ + o1
kc:
	if az == 0 {
		Z = aQ
		goto bs
	}
	base.MemoryCopy(m, o2, h, az)
	Z = aQ
	goto bs
fu:
	oW = oV<<5 + 20301252
	goto fv
j8:
	oX = 1
	if !(-1 < az) {
		xc = 0
		xd = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, xd, 16786371)
		a = m.M
		aQ = xc
		goto Q
	}
	if !(uint32(az) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(oX))%32)))) {
		xe = Fn4137(m)
		a = m.M
		aQ = xe
		goto Q
	}
	bf = Fn2372(m, 20+oX*(az+1))
	a = m.M
	if bf == 0 {
		xf = Fn4137(m)
		a = m.M
		aQ = xf
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bf+4))) = 20225472
	oY = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < oY {
		goto kd
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = oY + 1
kd:
	Fn2197(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = az
	oZ = bf + 16
	xg = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = xg&-256 | 4 | 64 | 32
	xh = 0
	*(*uint8)(unsafe.Add(a, uint32(bf+20+az))) = uint8(xh)
	aQ = bf
	goto Q
j9:
	xi = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	o2 = xi
	goto kc
ka:
	o1 = 20
	goto kb
fw:
	if Z == 0 {
		goto cM
	}
	xk = *(*int32)(unsafe.Add(a, uint32(n+4)))
	xl = *(*int32)(unsafe.Add(a, uint32(xk+84)))
	if xl&33554432 == 0 {
		goto cM
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < o3 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = o3 + 1
ke:
	xm = *(*int32)(unsafe.Add(a, uint32(n+16)))
	o4 = n + 8
	g9 = *(*int32)(unsafe.Add(a, uint32(o4)))
	if xm <= g9 {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(o4))) = g9 + 1
	xn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(xn+g9<<2))) = Z
	ha = 0
cN:
	eS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ha == 0 {
		goto kg
	}
	if 1073741823 < eS {
		goto g
	}
	o5 = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = o5
	if o5 == 0 {
		pd = Z
		goto bq
	}
	goto g
cM:
	Fn4147(m, 16960581, 569)
	a = m.M
	ha = -1
	goto cN
kf:
	xo = Fn1566(m, n, Z)
	a = m.M
	ha = xo
	goto cN
kg:
	if 1073741823 < eS {
		goto ac
	}
	o6 = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = o6
	if o6 != 0 {
		goto ac
	}
	Fn2144(m, Z)
	a = m.M
	goto ac
fr:
	o8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o8 < 2 {
		goto cO
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o9 = hb + o8<<2 + -4
	if uint32(o9) <= uint32(hb) {
		goto cO
	}
	eT = hb
	eU = o9
kh:
	xr = *(*int32)(unsafe.Add(a, uint32(eT)))
	xs = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = xs
	*(*int32)(unsafe.Add(a, uint32(eU))) = xr
	pa = eT + 4
	pb = eU + -4
	if uint32(pa) < uint32(pb) {
		eT = pa
		eU = pb
		goto kh
	}
cO:
	pc = 0
	goto fs
fm:
	bx = b4 + 1
	if bx != 0 {
		goto ki
	}
	aR = 20275416
R:
	if aR == 0 {
		goto f
	}
	pm = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if pm&32 == 0 {
		goto kj
	}
	if pm&64 != 0 {
		goto kk
	}
	pn = 28
kl:
	po = aR + pn
km:
	if bx == 0 {
		aa = aR
		goto bp
	}
	base.MemoryCopy(m, po, h, bx)
	aa = aR
	goto bp
fn:
	pi = ph<<5 + 20301252
	goto fo
ki:
	pj = 1
	if !(-1 < bx) {
		xt = 0
		xu = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, xu, 16786371)
		a = m.M
		aR = xt
		goto R
	}
	if !(uint32(bx) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(pj))%32)))) {
		xv = Fn4137(m)
		a = m.M
		aR = xv
		goto R
	}
	bg = Fn2372(m, 20+pj*(b4+2))
	a = m.M
	if bg == 0 {
		xw = Fn4137(m)
		a = m.M
		aR = xw
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bg+4))) = 20225472
	pk = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < pk {
		goto kn
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = pk + 1
kn:
	Fn2197(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(bg+8))) = bx
	pl = bg + 16
	xx = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pl))) = xx&-256 | 4 | 64 | 32
	xy = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+20+bx))) = uint8(xy)
	aR = bg
	goto R
kj:
	xz = *(*int32)(unsafe.Add(a, uint32(aR+28)))
	po = xz
	goto km
kk:
	pn = 20
	goto kl
fp:
	if aa == 0 {
		goto cP
	}
	xB = *(*int32)(unsafe.Add(a, uint32(l+4)))
	xC = *(*int32)(unsafe.Add(a, uint32(xB+84)))
	if xC&33554432 == 0 {
		goto cP
	}
	pp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pp {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = pp + 1
ko:
	xD = *(*int32)(unsafe.Add(a, uint32(l+16)))
	pq = l + 8
	hc = *(*int32)(unsafe.Add(a, uint32(pq)))
	if xD <= hc {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(pq))) = hc + 1
	xE = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(xE+hc<<2))) = aa
	hd = 0
cQ:
	eV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if hd == 0 {
		goto kq
	}
	if 1073741823 < eV {
		goto f
	}
	pr = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pr
	if pr == 0 {
		py = aa
		goto bo
	}
	goto f
cP:
	Fn4147(m, 16960581, 569)
	a = m.M
	hd = -1
	goto cQ
kp:
	xF = Fn1566(m, l, aa)
	a = m.M
	hd = xF
	goto cQ
kq:
	if 1073741823 < eV {
		goto aa
	}
	ps = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ps
	if ps != 0 {
		goto aa
	}
	Fn2144(m, aa)
	a = m.M
	goto aa
fk:
	pt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if pt < 2 {
		goto cR
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	pu = hf + pt<<2 + -4
	if uint32(pu) <= uint32(hf) {
		goto cR
	}
	eW = hf
	eX = pu
kr:
	xI = *(*int32)(unsafe.Add(a, uint32(eW)))
	xJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = xJ
	*(*int32)(unsafe.Add(a, uint32(eX))) = xI
	pv = eW + 4
	pw = eX + -4
	if uint32(pv) < uint32(pw) {
		eW = pv
		eX = pw
		goto kr
	}
cR:
	px = 0
	goto fl
dU:
	xK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b6 = xK
	goto dX
dV:
	pB = 20
	goto dW
d1:
	pQ = v + -1
	if 1 <= w {
		goto ks
	}
	ca = 0
	e5 = pQ
kt:
	if 0 <= e5 {
		goto ku
	}
	cc = ca
H:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = cc
	if s == 0 {
		goto kv
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(x7+87))))
	if x8&2 != 0 {
		goto kw
	}
kv:
	Fn4147(m, 16960581, 3269)
	a = m.M
	qg = -1
kx:
	if qg < 0 {
		goto p
	}
	return s
dY:
	pD = w
	goto dZ
d0:
	pE = 0
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	if eZ == pE {
		goto ky
	}
	xL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1]))) = xL
	xM = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2]))) = xM + -1
	Fn2197(m, eZ)
	a = m.M
	aA = eZ
kz:
	if c5 != 0 {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = 0
kB:
	pK = *(*int32)(unsafe.Add(a, _consts[0]))
	pL = *(*int32)(unsafe.Add(a, uint32(pK+3836)))
	pM = pL + 4
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	hh = aA + -8
	*(*int32)(unsafe.Add(a, uint32(pN))) = hh
	pO = aA + -4
	xO = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pO))) = pN | xO&3
	*(*int32)(unsafe.Add(a, uint32(aA+16))) = c5
	*(*int32)(unsafe.Add(a, uint32(aA+8))) = c5
	pP = pK + 3824
	xP = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = xP + 1
	*(*int32)(unsafe.Add(a, uint32(hh))) = pL
	*(*int32)(unsafe.Add(a, uint32(pM))) = hh
	s = aA
	goto a7
cS:
	s = pJ
	goto a7
ky:
	pF = Fn4220(m, 20187664)
	a = m.M
	if pF == 0 {
		pJ = pE
		goto cS
	}
	aA = pF
	goto kz
kA:
	pG = Fn2363(m, c5, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA+12))) = pG
	if pG != 0 {
		goto kB
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < pH {
		goto cT
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = pI
	if pI != 0 {
		goto cT
	}
	Fn2144(m, aA)
	a = m.M
cT:
	xN = Fn4137(m)
	a = m.M
	pJ = xN
	goto cS
p:
	qi = 0
	qj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qj {
		aS = qi
		goto b
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qk
	if qk != 0 {
		aS = qi
		goto b
	}
	Fn2144(m, s)
	a = m.M
	return 0
cU:
	Fn2144(m, qh)
	a = m.M
	goto p
ks:
	e0 = pQ
	by = 0
kC:
	if e0 < 0 {
		cc = by
		goto H
	}
	pR = e0 << 2
	hi = b6 + pR
	hj = b6 + -4 + pR
	b7 = e0 + 1
kD:
	aX = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 127 < uint32(aX) {
		goto kE
	}
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[3]))))
	pT = xQ
kF:
	if pT != 0 {
		goto kG
	}
	pU = b7 + -1
	if b7 != 1 {
		goto kH
	}
	hm = pU
kI:
	pY = -1
	if v != b7 {
		e2 = hm
		e3 = pY
		goto aI
	}
	xS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if xS != 20225472 {
		e2 = hm
		e3 = pY
		goto aI
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pZ {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pZ + 1
kJ:
	xT = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(xT))) = l0
	cc = by + 1
	goto H
kK:
	ca = w
	e5 = e3
	goto kt
aI:
	am = Fn3058(m, b6+e2<<2, b7-e2)
	a = m.M
	if am == 0 {
		goto p
	}
	if 11 < uint32(by) {
		goto kL
	}
	xU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(xU+by<<2))) = am
aJ:
	p4 = by + 1
	if p4 != w {
		e0 = e3
		by = p4
		goto kC
	}
	goto kK
kH:
	e1 = pU
	hk = hj
kM:
	aY = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 127 < uint32(aY) {
		goto kN
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[3]))))
	if xR == 0 {
		goto cV
	}
kO:
	e2 = e1
	e3 = e1 + -1
	goto aI
kE:
	b8 = 1
	if 5759 < aX {
		goto kP
	}
	pS = aX + -9
	if 23 < uint32(pS) {
		goto cW
	}
	if int32(1)<<(uint(pS)%32)&16252959 == 0 {
		goto cW
	}
	bz = b8
x:
	pT = bz
	goto kF
aK:
	bz = 0
	goto x
cW:
	if aX == 133 {
		bz = b8
		goto x
	}
	if aX == 160 {
		bz = b8
		goto x
	}
	goto aK
kP:
	switch aX + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bz = b8
		goto x
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aK
	default:
	}
	if aX == 5760 {
		bz = b8
		goto x
	}
	if aX == 12288 {
		bz = b8
		goto x
	}
	goto aK
kG:
	pV = -4
	pW = b7 + -1
	if 0 < pW {
		hi = hi + pV
		hj = hj + pV
		b7 = pW
		goto kD
	}
	cc = by
	goto H
cV:
	hl = e1 + -1
	if hl == 0 {
		hm = hl
		goto kI
	}
	e1 = hl
	hk = hk + -4
	goto kM
kN:
	b9 = 1
	if 5759 < aY {
		goto kQ
	}
	pX = aY + -9
	if 23 < uint32(pX) {
		goto cX
	}
	if int32(1)<<(uint(pX)%32)&16252959 == 0 {
		goto cX
	}
	bA = b9
y:
	if bA != 0 {
		goto kO
	}
	goto cV
aL:
	bA = 0
	goto y
cX:
	if aY == 133 {
		bA = b9
		goto y
	}
	if aY == 160 {
		bA = b9
		goto y
	}
	goto aL
kQ:
	switch aY + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bA = b9
		goto y
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aL
	default:
	}
	if aY == 5760 {
		bA = b9
		goto y
	}
	if aY == 12288 {
		bA = b9
		goto y
	}
	goto aL
kL:
	if am == 0 {
		goto cY
	}
	xV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	xW = *(*int32)(unsafe.Add(a, uint32(xV+84)))
	if xW&33554432 == 0 {
		goto cY
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < p0 {
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = p0 + 1
kR:
	xX = *(*int32)(unsafe.Add(a, uint32(s+16)))
	p1 = s + 8
	hn = *(*int32)(unsafe.Add(a, uint32(p1)))
	if xX <= hn {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(p1))) = hn + 1
	xY = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(xY+hn<<2))) = am
	ho = 0
cZ:
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if ho == 0 {
		goto kT
	}
	if 1073741823 < e4 {
		goto p
	}
	p2 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = p2
	if p2 != 0 {
		goto p
	}
	qh = am
	goto cU
cY:
	Fn4147(m, 16960581, 569)
	a = m.M
	ho = -1
	goto cZ
kS:
	xZ = Fn1566(m, s, am)
	a = m.M
	ho = xZ
	goto cZ
kT:
	if 1073741823 < e4 {
		goto aJ
	}
	p3 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = p3
	if p3 != 0 {
		goto aJ
	}
	Fn2144(m, am)
	a = m.M
	goto aJ
ku:
	hp = b6 + e5<<2
	hq = e5 + 1
kU:
	aZ = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 127 < uint32(aZ) {
		goto kV
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3]))))
	p6 = x0
kW:
	if p6 == 0 {
		goto kX
	}
	p7 = hq + -1
	if 0 < p7 {
		hp = hp + -4
		hq = p7
		goto kU
	}
	cc = ca
	goto H
kX:
	an = Fn3058(m, b6, hq)
	a = m.M
	if an == 0 {
		goto p
	}
	if 11 < ca {
		goto kY
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(x1+ca<<2))) = an
aM:
	cc = ca + 1
	goto H
kV:
	cb = 1
	if 5759 < aZ {
		goto kZ
	}
	p5 = aZ + -9
	if 23 < uint32(p5) {
		goto c0
	}
	if int32(1)<<(uint(p5)%32)&16252959 == 0 {
		goto c0
	}
	bB = cb
z:
	p6 = bB
	goto kW
aN:
	bB = 0
	goto z
c0:
	if aZ == 133 {
		bB = cb
		goto z
	}
	if aZ == 160 {
		bB = cb
		goto z
	}
	goto aN
kZ:
	switch aZ + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bB = cb
		goto z
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aN
	default:
	}
	if aZ == 5760 {
		bB = cb
		goto z
	}
	if aZ == 12288 {
		bB = cb
		goto z
	}
	goto aN
kY:
	if an == 0 {
		goto c1
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2+84)))
	if x3&33554432 == 0 {
		goto c1
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < p8 {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = p8 + 1
k0:
	x4 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	p9 = s + 8
	hr = *(*int32)(unsafe.Add(a, uint32(p9)))
	if x4 <= hr {
		goto k1
	}
	*(*int32)(unsafe.Add(a, uint32(p9))) = hr + 1
	x5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(x5+hr<<2))) = an
	hs = 0
c2:
	e6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if hs == 0 {
		goto k2
	}
	if 1073741823 < e6 {
		goto p
	}
	qa = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qa
	if qa == 0 {
		qh = an
		goto cU
	}
	goto p
c1:
	Fn4147(m, 16960581, 569)
	a = m.M
	hs = -1
	goto c2
k1:
	x6 = Fn1566(m, s, an)
	a = m.M
	hs = x6
	goto c2
k2:
	if 1073741823 < e6 {
		goto aM
	}
	qb = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qb
	if qb != 0 {
		goto aM
	}
	Fn2144(m, an)
	a = m.M
	goto aM
kw:
	qc = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if qc < 2 {
		goto c3
	}
	ht = *(*int32)(unsafe.Add(a, uint32(s+12)))
	qd = ht + qc<<2 + -4
	if uint32(qd) <= uint32(ht) {
		goto c3
	}
	e7 = ht
	e8 = qd
k3:
	x9 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ya = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ya
	*(*int32)(unsafe.Add(a, uint32(e8))) = x9
	qe = e7 + 4
	qf = e8 + -4
	if uint32(qe) < uint32(qf) {
		e7 = qe
		e8 = qf
		goto k3
	}
c3:
	qg = 0
	goto kx
dM:
	yb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cd = yb
	goto dP
dN:
	ql = 20
	goto dO
dT:
	qA = v + -1
	if 1 <= w {
		goto k4
	}
	ch = 0
	fg = qA
k5:
	if 0 <= fg {
		goto k6
	}
	cj = ch
I:
	*(*int32)(unsafe.Add(a, uint32(t+8))) = cj
	if t == 0 {
		goto k7
	}
	yy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(yy+87))))
	if yz&2 != 0 {
		goto k8
	}
k7:
	Fn4147(m, 16960581, 3269)
	a = m.M
	q2 = -1
k9:
	if q2 < 0 {
		goto q
	}
	return t
dQ:
	qn = w
	goto dR
dS:
	qo = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	if fa == qo {
		goto la
	}
	yc = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1]))) = yc
	yd = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[2]))) = yd + -1
	Fn2197(m, fa)
	a = m.M
	aB = fa
lb:
	if c6 != 0 {
		goto lc
	}
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = 0
ld:
	qu = *(*int32)(unsafe.Add(a, _consts[0]))
	qv = *(*int32)(unsafe.Add(a, uint32(qu+3836)))
	qw = qv + 4
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	hu = aB + -8
	*(*int32)(unsafe.Add(a, uint32(qx))) = hu
	qy = aB + -4
	yf = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qx | yf&3
	*(*int32)(unsafe.Add(a, uint32(aB+16))) = c6
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = c6
	qz = qu + 3824
	yg = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = yg + 1
	*(*int32)(unsafe.Add(a, uint32(hu))) = qv
	*(*int32)(unsafe.Add(a, uint32(qw))) = hu
	t = aB
	goto a6
c4:
	t = qt
	goto a6
la:
	qp = Fn4220(m, 20187664)
	a = m.M
	if qp == 0 {
		qt = qo
		goto c4
	}
	aB = qp
	goto lb
lc:
	qq = Fn2363(m, c6, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB+12))) = qq
	if qq != 0 {
		goto ld
	}
	qr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < qr {
		goto c5
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = qs
	if qs != 0 {
		goto c5
	}
	Fn2144(m, aB)
	a = m.M
c5:
	ye = Fn4137(m)
	a = m.M
	qt = ye
	goto c4
q:
	q4 = 0
	q5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < q5 {
		aS = q4
		goto b
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = q6
	if q6 != 0 {
		aS = q4
		goto b
	}
	Fn2144(m, t)
	a = m.M
	return 0
c6:
	Fn2144(m, q3)
	a = m.M
	goto q
k4:
	fb = qA
	bC = 0
le:
	if fb < 0 {
		cj = bC
		goto I
	}
	qB = 1
	qC = fb << (uint(qB) % 32)
	hv = cd + qC
	hw = cd + -2 + qC
	ce = fb + qB
lf:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	if 127 < uint32(a0) {
		goto lg
	}
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[3]))))
	qE = yh
lh:
	if qE != 0 {
		goto li
	}
	qF = ce + -1
	if ce != 1 {
		goto lj
	}
	hz = qF
lk:
	qJ = -1
	if v != ce {
		fd = hz
		fe = qJ
		goto aO
	}
	yj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if yj != 20225472 {
		fd = hz
		fe = qJ
		goto aO
	}
	qK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qK {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qK + 1
ll:
	yk = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(yk))) = l0
	cj = bC + 1
	goto I
lm:
	ch = w
	fg = fe
	goto k5
aO:
	ao = Fn3057(m, cd+fd<<1, ce-fd)
	a = m.M
	if ao == 0 {
		goto q
	}
	if 11 < uint32(bC) {
		goto ln
	}
	yl = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(yl+bC<<2))) = ao
aP:
	qP = bC + 1
	if qP != w {
		fb = fe
		bC = qP
		goto le
	}
	goto lm
lj:
	fc = qF
	hx = hw
lo:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	if 127 < uint32(a1) {
		goto lp
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[3]))))
	if yi == 0 {
		goto c7
	}
lq:
	fd = fc
	fe = fc + -1
	goto aO
lg:
	cf = 1
	if 5759 < a0 {
		goto lr
	}
	qD = a0 + -9
	if 23 < uint32(qD) {
		goto c8
	}
	if int32(1)<<(uint(qD)%32)&16252959 == 0 {
		goto c8
	}
	bD = cf
A:
	qE = bD
	goto lh
aQ:
	bD = 0
	goto A
c8:
	if a0 == 133 {
		bD = cf
		goto A
	}
	if a0 == 160 {
		bD = cf
		goto A
	}
	goto aQ
lr:
	switch a0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bD = cf
		goto A
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aQ
	default:
	}
	if a0 == 5760 {
		bD = cf
		goto A
	}
	if a0 == 12288 {
		bD = cf
		goto A
	}
	goto aQ
li:
	qG = -2
	qH = ce + -1
	if 0 < qH {
		hv = hv + qG
		hw = hw + qG
		ce = qH
		goto lf
	}
	cj = bC
	goto I
c7:
	hy = fc + -1
	if hy == 0 {
		hz = hy
		goto lk
	}
	fc = hy
	hx = hx + -2
	goto lo
lp:
	cg = 1
	if 5759 < a1 {
		goto ls
	}
	qI = a1 + -9
	if 23 < uint32(qI) {
		goto c9
	}
	if int32(1)<<(uint(qI)%32)&16252959 == 0 {
		goto c9
	}
	bE = cg
B:
	if bE != 0 {
		goto lq
	}
	goto c7
aR:
	bE = 0
	goto B
c9:
	if a1 == 133 {
		bE = cg
		goto B
	}
	if a1 == 160 {
		bE = cg
		goto B
	}
	goto aR
ls:
	switch a1 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bE = cg
		goto B
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aR
	default:
	}
	if a1 == 5760 {
		bE = cg
		goto B
	}
	if a1 == 12288 {
		bE = cg
		goto B
	}
	goto aR
ln:
	if ao == 0 {
		goto da
	}
	ym = *(*int32)(unsafe.Add(a, uint32(t+4)))
	yn = *(*int32)(unsafe.Add(a, uint32(ym+84)))
	if yn&33554432 == 0 {
		goto da
	}
	qL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qL {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qL + 1
lt:
	yo = *(*int32)(unsafe.Add(a, uint32(t+16)))
	qM = t + 8
	hA = *(*int32)(unsafe.Add(a, uint32(qM)))
	if yo <= hA {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(qM))) = hA + 1
	yp = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(yp+hA<<2))) = ao
	hB = 0
db:
	ff = *(*int32)(unsafe.Add(a, uint32(ao)))
	if hB == 0 {
		goto lv
	}
	if 1073741823 < ff {
		goto q
	}
	qN = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qN
	if qN != 0 {
		goto q
	}
	q3 = ao
	goto c6
da:
	Fn4147(m, 16960581, 569)
	a = m.M
	hB = -1
	goto db
lu:
	yq = Fn1566(m, t, ao)
	a = m.M
	hB = yq
	goto db
lv:
	if 1073741823 < ff {
		goto aP
	}
	qO = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qO
	if qO != 0 {
		goto aP
	}
	Fn2144(m, ao)
	a = m.M
	goto aP
k6:
	qQ = 1
	hC = cd + fg<<(uint(qQ)%32)
	hD = fg + qQ
lw:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	if 127 < uint32(a2) {
		goto lx
	}
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))))
	qS = yr
ly:
	if qS == 0 {
		goto lz
	}
	qT = hD + -1
	if 0 < qT {
		hC = hC + -2
		hD = qT
		goto lw
	}
	cj = ch
	goto I
lz:
	ap = Fn3057(m, cd, hD)
	a = m.M
	if ap == 0 {
		goto q
	}
	if 11 < ch {
		goto lA
	}
	ys = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(ys+ch<<2))) = ap
aS:
	cj = ch + 1
	goto I
lx:
	ci = 1
	if 5759 < a2 {
		goto lB
	}
	qR = a2 + -9
	if 23 < uint32(qR) {
		goto dc
	}
	if int32(1)<<(uint(qR)%32)&16252959 == 0 {
		goto dc
	}
	bF = ci
C:
	qS = bF
	goto ly
aT:
	bF = 0
	goto C
dc:
	if a2 == 133 {
		bF = ci
		goto C
	}
	if a2 == 160 {
		bF = ci
		goto C
	}
	goto aT
lB:
	switch a2 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bF = ci
		goto C
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aT
	default:
	}
	if a2 == 5760 {
		bF = ci
		goto C
	}
	if a2 == 12288 {
		bF = ci
		goto C
	}
	goto aT
lA:
	if ap == 0 {
		goto dd
	}
	yt = *(*int32)(unsafe.Add(a, uint32(t+4)))
	yu = *(*int32)(unsafe.Add(a, uint32(yt+84)))
	if yu&33554432 == 0 {
		goto dd
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < qU {
		goto lC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = qU + 1
lC:
	yv = *(*int32)(unsafe.Add(a, uint32(t+16)))
	qV = t + 8
	hE = *(*int32)(unsafe.Add(a, uint32(qV)))
	if yv <= hE {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(qV))) = hE + 1
	yw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(yw+hE<<2))) = ap
	hF = 0
de:
	fh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hF == 0 {
		goto lE
	}
	if 1073741823 < fh {
		goto q
	}
	qW = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qW
	if qW == 0 {
		q3 = ap
		goto c6
	}
	goto q
dd:
	Fn4147(m, 16960581, 569)
	a = m.M
	hF = -1
	goto de
lD:
	yx = Fn1566(m, t, ap)
	a = m.M
	hF = yx
	goto de
lE:
	if 1073741823 < fh {
		goto aS
	}
	qX = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qX
	if qX != 0 {
		goto aS
	}
	Fn2144(m, ap)
	a = m.M
	goto aS
k8:
	qY = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if qY < 2 {
		goto df
	}
	hG = *(*int32)(unsafe.Add(a, uint32(t+12)))
	qZ = hG + qY<<2 + -4
	if uint32(qZ) <= uint32(hG) {
		goto df
	}
	fi = hG
	fj = qZ
lF:
	yA = *(*int32)(unsafe.Add(a, uint32(fi)))
	yB = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = yB
	*(*int32)(unsafe.Add(a, uint32(fj))) = yA
	q0 = fi + 4
	q1 = fj + -4
	if uint32(q0) < uint32(q1) {
		fi = q0
		fj = q1
		goto lF
	}
df:
	q2 = 0
	goto k9
dL:
	hI = v + -1
	if 1 <= w {
		goto lG
	}
	cn = 0
	hU = hI
lH:
	if 0 <= hU {
		goto lI
	}
	cq = cn
J:
	*(*int32)(unsafe.Add(a, uint32(u+8))) = cq
	if u == 0 {
		goto lJ
	}
	zp = *(*int32)(unsafe.Add(a, uint32(u+4)))
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(zp+87))))
	if zq&2 != 0 {
		goto lK
	}
lJ:
	Fn4147(m, 16960581, 3269)
	a = m.M
	se = -1
lL:
	if se < 0 {
		goto r
	}
	return u
dI:
	q9 = w
	goto dJ
dK:
	ra = 0
	fk = *(*int32)(unsafe.Add(a, _consts[0]))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1])))
	if fl == ra {
		goto lM
	}
	yD = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[1]))) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[2]))) = yE + -1
	Fn2197(m, fl)
	a = m.M
	aC = fl
lN:
	if c7 != 0 {
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = 0
lP:
	rg = *(*int32)(unsafe.Add(a, _consts[0]))
	rh = *(*int32)(unsafe.Add(a, uint32(rg+3836)))
	ri = rh + 4
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	hH = aC + -8
	*(*int32)(unsafe.Add(a, uint32(rj))) = hH
	rk = aC + -4
	yG = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rk))) = rj | yG&3
	*(*int32)(unsafe.Add(a, uint32(aC+16))) = c7
	*(*int32)(unsafe.Add(a, uint32(aC+8))) = c7
	rl = rg + 3824
	yH = *(*int32)(unsafe.Add(a, uint32(rl)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = yH + 1
	*(*int32)(unsafe.Add(a, uint32(hH))) = rh
	*(*int32)(unsafe.Add(a, uint32(ri))) = hH
	u = aC
	goto a5
dg:
	u = rf
	goto a5
lM:
	rb = Fn4220(m, 20187664)
	a = m.M
	if rb == 0 {
		rf = ra
		goto dg
	}
	aC = rb
	goto lN
lO:
	rc = Fn2363(m, c7, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC+12))) = rc
	if rc != 0 {
		goto lP
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < rd {
		goto dh
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = re
	if re != 0 {
		goto dh
	}
	Fn2144(m, aC)
	a = m.M
dh:
	yF = Fn4137(m)
	a = m.M
	rf = yF
	goto dg
r:
	sg = 0
	sh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < sh {
		aS = sg
		goto b
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = si
	if si != 0 {
		aS = sg
		goto b
	}
	Fn2144(m, u)
	a = m.M
	return 0
di:
	Fn2144(m, sf)
	a = m.M
	goto r
lG:
	bG = 0
	hJ = hI
lQ:
	if hJ < 0 {
		cq = bG
		goto J
	}
	a3 = hJ
lR:
	rm = bh + a3
	rn = int32(*(*int8)(unsafe.Add(a, uint32(rm))))
	bi = rn & 255
	if rn < 0 {
		goto lS
	}
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[3]))))
	rp = yI
lT:
	if rp != 0 {
		goto lU
	}
	if a3 != 0 {
		goto lV
	}
	hL = a3
lW:
	rs = -1
	if hI != a3 {
		fm = hL
		fn = rs
		goto aU
	}
	yK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if yK != 20225472 {
		fm = hL
		fn = rs
		goto aU
	}
	rt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rt {
		goto lX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rt + 1
lX:
	yL = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(yL))) = l0
	cq = bG + 1
	goto J
lY:
	cn = w
	hU = fn
	goto lH
aU:
	hM = bh + fm
	ru = a3 - fm
	aD = ru + 1
	switch aD {
	case 0:
		R = 20275416
		goto aV
	case 1:
		goto lZ
	default:
	}
	hN = rm + 1
	c9 = hM
l0:
	ry = 127
	if uint32(hN) <= uint32(c9) {
		bJ = ry
		goto dj
	}
	if c9&3 == 0 {
		goto l1
	}
	hO = c9
l2:
	yN = int32(*(*int8)(unsafe.Add(a, uint32(hO))))
	if -1 < yN {
		c9 = hO + 1
		goto l0
	}
l3:
	bJ = 255
dj:
	if aD != 0 {
		goto l4
	}
	Q = 20275416
s:
	if Q == 0 {
		goto r
	}
	rG = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	if rG&32 == 0 {
		goto l5
	}
	if rG&64 != 0 {
		goto l6
	}
	rH = 28
l7:
	rI = Q + rH
l8:
	if aD == 0 {
		R = Q
		goto aV
	}
	base.MemoryCopy(m, rI, hM, aD)
	R = Q
aV:
	if 11 < uint32(bG) {
		goto l9
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(yZ+bG<<2))) = R
aW:
	rN = bG + 1
	if rN != w {
		bG = rN
		hJ = fn
		goto lQ
	}
	goto lY
lV:
	c8 = a3
ma:
	rq = int32(*(*int8)(unsafe.Add(a, uint32(bh+-1+c8))))
	bj = rq & 255
	if rq < 0 {
		goto mb
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[3]))))
	if yJ == 0 {
		goto dk
	}
mc:
	fm = c8
	fn = c8 + -1
	goto aU
lS:
	ck = 1
	if 5759 < bi {
		goto md
	}
	ro = bi + -9
	if 23 < uint32(ro) {
		goto dl
	}
	if int32(1)<<(uint(ro)%32)&16252959 == 0 {
		goto dl
	}
	bH = ck
D:
	rp = bH
	goto lT
aX:
	bH = 0
	goto D
dl:
	if bi == 133 {
		bH = ck
		goto D
	}
	if bi == 160 {
		bH = ck
		goto D
	}
	goto aX
md:
	switch bi + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bH = ck
		goto D
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aX
	default:
	}
	if bi == 5760 {
		bH = ck
		goto D
	}
	if bi == 12288 {
		bH = ck
		goto D
	}
	goto aX
lU:
	if 0 < a3 {
		a3 = a3 + -1
		goto lR
	}
	cq = bG
	goto J
dk:
	hK = c8 + -1
	if hK == 0 {
		hL = hK
		goto lW
	}
	c8 = hK
	goto ma
mb:
	cl = 1
	if 5759 < bj {
		goto me
	}
	rr = bj + -9
	if 23 < uint32(rr) {
		goto dm
	}
	if int32(1)<<(uint(rr)%32)&16252959 == 0 {
		goto dm
	}
	bI = cl
E:
	if bI != 0 {
		goto mc
	}
	goto dk
aY:
	bI = 0
	goto E
dm:
	if bj == 133 {
		bI = cl
		goto E
	}
	if bj == 160 {
		bI = cl
		goto E
	}
	goto aY
me:
	switch bj + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bI = cl
		goto E
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aY
	default:
	}
	if bj == 5760 {
		bI = cl
		goto E
	}
	if bj == 12288 {
		bI = cl
		goto E
	}
	goto aY
lZ:
	rv = int32(*(*int8)(unsafe.Add(a, uint32(hM))))
	rw = rv & 255
	if rv < 0 {
		goto mf
	}
	rx = rw*24 + 20302276
mg:
	R = rx
	goto aV
mf:
	rx = rw<<5 + 20301252
	goto mg
l1:
	da = c9
mh:
	rz = da + 4
	if uint32(hN) < uint32(rz) {
		goto mi
	}
	yM = *(*int32)(unsafe.Add(a, uint32(da)))
	if yM&-2139062144 == 0 {
		da = rz
		goto mh
	}
	goto l3
mi:
	if da == hN {
		bJ = ry
		goto dj
	}
	hO = da
	goto l2
l4:
	if 128 <= uint32(bJ) {
		goto mj
	}
	rA = 1
	db = 20
	fo = rA
	fp = 0
	fq = 64
	cm = rA
aZ:
	if -1 < aD {
		goto mk
	}
	yO = 0
	yP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, yP, 16786371)
	a = m.M
	Q = yO
	goto s
ml:
	yW = 0
	yX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, yX, 16786321)
	a = m.M
	Q = yW
	goto s
mj:
	hP = 28
	if !(256 <= uint32(bJ)) {
		rB = 1
		rC = 0
		db = hP
		fo = rB
		fp = rC
		fq = rC
		cm = rB
		goto aZ
	}
	if !(65536 <= uint32(bJ)) {
		rD = 0
		db = hP
		fo = rD
		fp = 1
		fq = rD
		cm = 2
		goto aZ
	}
	if 1114112 <= uint32(bJ) {
		goto ml
	}
	hQ = 0
	db = hP
	fo = hQ
	fp = hQ
	fq = hQ
	cm = 4
	goto aZ
mk:
	if !(uint32(aD) < uint32(int32(uint32(db^2147483647)>>(uint(base.I32_ctz(cm))%32)))) {
		yQ = Fn4137(m)
		a = m.M
		Q = yQ
		goto s
	}
	P = Fn2372(m, db+cm*(ru+2))
	a = m.M
	if P == 0 {
		yR = Fn4137(m)
		a = m.M
		Q = yR
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(P+4))) = 20225472
	rE = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < rE {
		goto mm
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = rE + 1
mm:
	Fn2197(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(P+8))) = aD
	rF = P + 16
	yS = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = yS&-256 | cm<<2 | fq | 32
	if !(127 < uint32(bJ)) {
		yT = 0
		*(*uint8)(unsafe.Add(a, uint32(P+20+aD))) = uint8(yT)
		Q = P
		goto s
	}
	hR = P + 28
	if fo != 0 {
		yU = 0
		*(*uint8)(unsafe.Add(a, uint32(hR+aD))) = uint8(yU)
		*(*int64)(unsafe.Add(a, uint32(P+20))) = 0
		Q = P
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(P+20))) = 0
	if fp != 0 {
		yV = 0
		*(*uint16)(unsafe.Add(a, uint32(hR+aD<<1))) = uint16(yV)
		Q = P
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(hR+aD<<2))) = 0
	Q = P
	goto s
l5:
	yY = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	rI = yY
	goto l8
l6:
	rH = 20
	goto l7
l9:
	if R == 0 {
		goto dn
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	y1 = *(*int32)(unsafe.Add(a, uint32(y0+84)))
	if y1&33554432 == 0 {
		goto dn
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < rJ {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = rJ + 1
mn:
	y2 = *(*int32)(unsafe.Add(a, uint32(u+16)))
	rK = u + 8
	hS = *(*int32)(unsafe.Add(a, uint32(rK)))
	if y2 <= hS {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(rK))) = hS + 1
	y3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(y3+hS<<2))) = R
	hT = 0
do:
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if hT == 0 {
		goto mp
	}
	if 1073741823 < fr {
		goto r
	}
	rL = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rL
	if rL != 0 {
		goto r
	}
	sf = R
	goto di
dn:
	Fn4147(m, 16960581, 569)
	a = m.M
	hT = -1
	goto do
mo:
	y4 = Fn1566(m, u, R)
	a = m.M
	hT = y4
	goto do
mp:
	if 1073741823 < fr {
		goto aW
	}
	rM = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = rM
	if rM != 0 {
		goto aW
	}
	Fn2144(m, R)
	a = m.M
	goto aW
lI:
	A = hU + 1
mq:
	fs = bh + A
	rO = int32(*(*int8)(unsafe.Add(a, uint32(fs+-1))))
	bk = rO & 255
	if rO < 0 {
		goto mr
	}
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[3]))))
	rQ = y5
ms:
	if rQ == 0 {
		goto mt
	}
	rR = A + -1
	if 0 < rR {
		A = rR
		goto mq
	}
	cq = cn
	goto J
mt:
	if A != 1 {
		goto mu
	}
	rS = int32(*(*int8)(unsafe.Add(a, uint32(bh))))
	rT = rS & 255
	if rS < 0 {
		goto mv
	}
	rU = rT*24 + 20302276
mw:
	ab = rU
dp:
	if 11 < cn {
		goto mx
	}
	zj = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(zj+cn<<2))) = ab
a0:
	cq = cn + 1
	goto J
mr:
	co = 1
	if 5759 < bk {
		goto my
	}
	rP = bk + -9
	if 23 < uint32(rP) {
		goto dq
	}
	if int32(1)<<(uint(rP)%32)&16252959 == 0 {
		goto dq
	}
	bK = co
F:
	rQ = bK
	goto ms
a1:
	bK = 0
	goto F
dq:
	if bk == 133 {
		bK = co
		goto F
	}
	if bk == 160 {
		bK = co
		goto F
	}
	goto a1
my:
	switch bk + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		bK = co
		goto F
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a1
	default:
	}
	if bk == 5760 {
		bK = co
		goto F
	}
	if bk == 12288 {
		bK = co
		goto F
	}
	goto a1
mu:
	dc = bh
mz:
	rV = 127
	if uint32(fs) <= uint32(dc) {
		bL = rV
		goto dr
	}
	if dc&3 == 0 {
		goto mA
	}
	hV = dc
mB:
	y7 = int32(*(*int8)(unsafe.Add(a, uint32(hV))))
	if -1 < y7 {
		dc = hV + 1
		goto mz
	}
mC:
	bL = 255
dr:
	if A != 0 {
		goto mD
	}
	T = 20275416
t:
	if T == 0 {
		goto r
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if r3&32 == 0 {
		goto mE
	}
	if r3&64 != 0 {
		goto mF
	}
	r4 = 28
mG:
	r5 = T + r4
mH:
	if A == 0 {
		ab = T
		goto dp
	}
	base.MemoryCopy(m, r5, bh, A)
	ab = T
	goto dp
mv:
	rU = rT<<5 + 20301252
	goto mw
mA:
	dd = dc
mI:
	rW = dd + 4
	if uint32(fs) < uint32(rW) {
		goto mJ
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if y6&-2139062144 == 0 {
		dd = rW
		goto mI
	}
	goto mC
mJ:
	if fs == dd {
		bL = rV
		goto dr
	}
	hV = dd
	goto mB
mD:
	if 128 <= uint32(bL) {
		goto mK
	}
	rX = 1
	de = 20
	ft = rX
	fu = 0
	fv = 64
	cp = rX
a2:
	if -1 < A {
		goto mL
	}
	y8 = 0
	y9 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, y9, 16786371)
	a = m.M
	T = y8
	goto t
mM:
	zg = 0
	zh = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, zh, 16786321)
	a = m.M
	T = zg
	goto t
mK:
	hW = 28
	if !(256 <= uint32(bL)) {
		rY = 1
		rZ = 0
		de = hW
		ft = rY
		fu = rZ
		fv = rZ
		cp = rY
		goto a2
	}
	if !(65536 <= uint32(bL)) {
		r0 = 0
		de = hW
		ft = r0
		fu = 1
		fv = r0
		cp = 2
		goto a2
	}
	if 1114112 <= uint32(bL) {
		goto mM
	}
	hX = 0
	de = hW
	ft = hX
	fu = hX
	fv = hX
	cp = 4
	goto a2
mL:
	if !(uint32(A) < uint32(int32(uint32(de^2147483647)>>(uint(base.I32_ctz(cp))%32)))) {
		za = Fn4137(m)
		a = m.M
		T = za
		goto t
	}
	S = Fn2372(m, de+cp*(A+1))
	a = m.M
	if S == 0 {
		zb = Fn4137(m)
		a = m.M
		T = zb
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(S+4))) = 20225472
	r1 = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < r1 {
		goto mN
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = r1 + 1
mN:
	Fn2197(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(S+8))) = A
	r2 = S + 16
	zc = *(*int32)(unsafe.Add(a, uint32(r2)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = zc&-256 | cp<<2 | fv | 32
	if !(127 < uint32(bL)) {
		zd = 0
		*(*uint8)(unsafe.Add(a, uint32(S+20+A))) = uint8(zd)
		T = S
		goto t
	}
	hY = S + 28
	if ft != 0 {
		ze = 0
		*(*uint8)(unsafe.Add(a, uint32(hY+A))) = uint8(ze)
		*(*int64)(unsafe.Add(a, uint32(S+20))) = 0
		T = S
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(S+20))) = 0
	if fu != 0 {
		zf = 0
		*(*uint16)(unsafe.Add(a, uint32(hY+A<<1))) = uint16(zf)
		T = S
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(hY+A<<2))) = 0
	T = S
	goto t
mE:
	zi = *(*int32)(unsafe.Add(a, uint32(T+28)))
	r5 = zi
	goto mH
mF:
	r4 = 20
	goto mG
mx:
	if ab == 0 {
		goto ds
	}
	zk = *(*int32)(unsafe.Add(a, uint32(u+4)))
	zl = *(*int32)(unsafe.Add(a, uint32(zk+84)))
	if zl&33554432 == 0 {
		goto ds
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < r6 {
		goto mO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = r6 + 1
mO:
	zm = *(*int32)(unsafe.Add(a, uint32(u+16)))
	r7 = u + 8
	hZ = *(*int32)(unsafe.Add(a, uint32(r7)))
	if zm <= hZ {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = hZ + 1
	zn = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(zn+hZ<<2))) = ab
	h0 = 0
dt:
	fw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if h0 == 0 {
		goto mQ
	}
	if 1073741823 < fw {
		goto r
	}
	r8 = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = r8
	if r8 == 0 {
		sf = ab
		goto di
	}
	goto r
ds:
	Fn4147(m, 16960581, 569)
	a = m.M
	h0 = -1
	goto dt
mP:
	zo = Fn1566(m, u, ab)
	a = m.M
	h0 = zo
	goto dt
mQ:
	if 1073741823 < fw {
		goto a0
	}
	r9 = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = r9
	if r9 != 0 {
		goto a0
	}
	Fn2144(m, ab)
	a = m.M
	goto a0
lK:
	sa = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if sa < 2 {
		goto du
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	sb = h1 + sa<<2 + -4
	if uint32(sb) <= uint32(h1) {
		goto du
	}
	fx = h1
	fy = sb
mR:
	zr = *(*int32)(unsafe.Add(a, uint32(fx)))
	zs = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = zs
	*(*int32)(unsafe.Add(a, uint32(fy))) = zr
	sc = fx + 4
	sd = fy + -4
	if uint32(sc) < uint32(sd) {
		fx = sc
		fy = sd
		goto mR
	}
du:
	se = 0
	goto lL
}
func Fn10027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, jc, b, jd, je, e7, jf, jg, be, e8, e9, jh, ji, jj, jk, fa int32
	var jl, jm, v, fb, fc, bO, fd, ci, cj, fe, ff, dx, dy, fg, fh, fi int32
	var fj, dz, bP, fk, fl, jn, ck, fm, fn, jo, bf, dA, fo, dB, fp, jp int32
	var fq, dC, dD, jq, jr, js, jt, ju, dE, fr, dF, fs, ft, jv, jw, E int32
	var F, bg, jx, jy, dG, fu, dH, fv, fw, fx, jz, jA, dI, dJ, jB, dK int32
	var fy, dL, fz, fA, fB, jC, fC, fD, cl, fE, jD, dM, jE, jF, fF, jG int32
	var bh, jH, jI, jJ, fG, jK, dN, jL, jM, fH, jN, bi, jO, jP, jQ, cm int32
	var cn, jR, jS, fI, au, fJ, fK, fL, fM, fN, dO, fO, jT, fP, jU, x int32
	var fQ, co, cp, jV, jW, fR, av, fS, fT, fU, fV, fW, dP, fX, jX, fY int32
	var jY, w, fZ, f0, f1, f2, r, cq, f3, bQ, dQ, V, dR, dS, W, f4 int32
	var dT, dU, dV, dW, dX, dY, bt, bu, bv, bw, bj, bk, bl, aw, ax, ay int32
	var az, jZ, bR, cr, D, j0, cs, j1, bm, dZ, f5, j2, f6, d0, f7, j3 int32
	var j4, j5, j6, j7, f8, j8, j9, ct, d1, ka, cu, cv, kb, kc, bS, kd int32
	var f9, cw, ga, gb, d2, d3, G, d4, ke, kf, kg, gc, gd, kh, bT, ki int32
	var kj, kk, ge, cx, kl, km, kn, ko, bx, gf, gg, kp, kq, kr, ks, gh int32
	var kt, gi, y, ku, by, cy, gj, kv, kw, kx, ky, d5, d6, d7, d8, gk int32
	var gl, gm, gn, gp, gq, d9, ea, gr, gs, gt, gu, eb, ec, u, gv, bU int32
	var H, gw, kz, gx, ed, kA, cz, cA, kB, kC, bV, kD, gy, cB, gz, gA int32
	var ee, ef, I, gB, aA, gC, gD, kE, bW, kF, kG, gE, gF, bn, gG, kH int32
	var gH, eg, kI, gI, gJ, gK, kJ, kK, gL, cC, kL, kM, kN, kO, bz, gM int32
	var gN, kP, kQ, kR, kS, kT, bA, gO, eh, kU, bX, cD, cE, kV, gP, gQ int32
	var gR, kW, kX, kY, kZ, cF, ei, ej, k0, cG, cH, k1, k2, bY, k3, gS int32
	var cI, gT, gU, ek, el, J, em, k4, k5, k6, gV, gW, k7, cJ, k8, k9 int32
	var gX, cK, la, lb, lc, ld, bB, gY, gZ, le, lf, lg, lh, g0, li, g1 int32
	var z, lj, bC, cL, g2, lk, ll, lm, ln, bZ, b0, b1, b2, g3, g4, g5 int32
	var g6, cM, cN, cO, cP, g7, g8, en, lo, lp, lq, g9, ha, lr, b3, ls int32
	var lt, lu, hb, cQ, lv, lw, lx, ly, bD, hc, hd, lz, lA, lB, lC, he int32
	var lD, hf, A, lE, bE, cR, hg, lF, lG, lH, cS, bF, X, hh, hi, hj int32
	var lI, lJ, lK, hk, hl, eo, hm, lL, hn, ep, lM, cT, lN, bo, eq, ho int32
	var lO, hp, er, lP, lQ, lR, lS, hq, hr, hs, ht, lT, hu, B, lU, lV int32
	var bG, es, hv, lW, lX, lY, hw, hx, b4, cU, lZ, bH, b5, l2, cV, l3 int32
	var l4, l5, cW, hy, hz, hA, hB, l6, l7, l8, l9, ma, et, mb, cX, cY int32
	var mc, md, b6, me, hC, cZ, hD, hE, eu, ev, K, ew, mf, mg, mh, hF int32
	var hG, mi, b7, mj, mk, ml, hH, c0, mm, mn, mo, mp, bI, hI, hJ, mq int32
	var mr, ms, mt, hK, mu, hL, C, mv, bJ, c1, hM, mw, mx, my, mz, ex int32
	var ey, ez, eA, hN, hO, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, eB, hP, hQ, b8, c2, c3, c4, c5, c6, c7, c8, b9, c9, da int32
	var db, dc, hR, hS, hT, bp, bq, br, bs, eC, hU, hV, dd, de, df, dg int32
	var hW, hX, hY, hZ, h0, eD, dh, mA, mB, h1, h2, h3, mC, h4, h5, eE int32
	var h6, di, mD, mE, h7, h8, h9, mF, ia, ib, eF, ic, eG, eH, eI, id int32
	var eJ, ie, ig, ih, ii, eK, ij, mG, mH, ik, il, mI, eL, im, mJ, eM int32
	var in, io, ip, eN, eO, iq, ir, is, mK, it, eP, dj, iu, iv, eQ, iw int32
	var ix, eR, dk, iy, mL, eS, iz, dl, dm, iA, iB, eT, iC, dn, mM, eU int32
	var eV, mN, ca, mO, iD, iE, cb, iF, iG, eW, iH, do, mP, mQ, iI, iJ int32
	var iK, iL, mR, cc, mS, iM, iN, cd, mT, s, eX, mU, L, iO, eY, iP int32
	var eZ, iQ, iR, iS, iT, iU int32
	var mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na int64
	var nb, nc, nd, ne, nf, ng, nh, ni, nj, ce, cf, c, d, e, f, g int64
	var h, i, Y, aO, Z, dp, iV, aa, aP, iW, ab, aQ, N, ac, dq, aR int64
	var dr, iX, ad, aS, iY, ae, aT, O, aU, af, aV, ag, aW, P, aX, ah int64
	var aY, ai, aZ, Q, a0, nk, nl, cg, ch, j, k, l, n, o, p, q int64
	var aj, a1, ak, ds, iZ, al, a2, i0, am, a3, R, an, dt, a4, du, i1 int64
	var ao, a5, i2, ap, a6, S, a7, aq, a8, ar, a9, T, ba, as, bb, at int64
	var bc, U, bd, bK, e0, i3, nm, nn, no, np, nq, nr, ns, nt, nu, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, bL, e1, i4 int64
	var nJ, i5, dv, nK, nL, nM, nN, nO, nP, bM, e2, i6, nQ, nR, nS, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9 int64
	var oa, ob, oc, od, oe, of, og, oh, i7, oi, oj, bN, e3, i8, ok, ol int64
	var om, on, oo, op, oq, or, os, ot, ou, ov, ow, e4, ox, i9, ja, dw int64
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, e5, e6, jb, oJ, oK int64
	var oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	_, _, _, _, _, _, _, _, _ = jJ, kd, ki, kz, kD, k3, ls, me, mj
	t = 0
	jc = m.G0
	b = jc - 448
	m.G0 = b
	mV = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = mV
	jd = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 447
	if jd == 2 {
		fa = 20512204
		goto aj
	}
	je = 20512200
	e7 = b + 144
	jf = 0
	jg = m.G0
	be = jg - 32
	m.G0 = be
	e8 = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = jf
	e9 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = e9
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = e8
	jh = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = jh
	mW = *(*int64)(unsafe.Add(a, uint32(e7)))
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = mW
	ji = *(*int32)(unsafe.Add(a, _consts[8]))
	if ji != 2 {
		goto ak
	}
	Fn4273(m, e9)
	a = m.M
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = e8
	jk = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jk == jj {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = be + 32
	fa = 20512204
aj:
	jl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+392, jl, fa)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if jm != 1 {
		goto al
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 448
	return
ak:
	Fn8670(m, je, be+8)
	a = m.M
	goto w
al:
	v = *(*int32)(unsafe.Add(a, uint32(b)+396))
	fb = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if fb == 0 {
		goto am
	}
	fc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= fc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fc + 1
an:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 392
	fd = Fn10107(m, b+96)
	a = m.M
	if fd == bO {
		goto ao
	}
	ci = Fn12723(m, 16)
	a = m.M
	if ci != 0 {
		goto ap
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iT {
		goto a
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iU
	if iU != 0 {
		goto a
	}
	Fn2144(m, v)
	a = m.M
	goto a
x:
	iw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iw {
		goto y
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ix
	if ix != 0 {
		goto y
	}
	Fn2144(m, v)
	a = m.M
y:
	if dj == 1 {
		eR = dj
		goto z
	}
	if eP == 1 {
		eR = dj
		goto z
	}
	eR = 2
z:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if mL != 0 {
		goto aq
	}
	eS = 0
	if dk != 0 {
		goto ar
	}
	dl = eS
p:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if iB != 0 {
		goto as
	}
	eT = 0
	if dm == eT {
		goto A
	}
	iC = dm << 4
	if iC+dm == -25 {
		goto A
	}
	Fn12726(m, iA-iC+-16)
	a = m.M
	eU = eT
	eV = eQ
B:
	mN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if mN == 0 {
		goto at
	}
	cb = x
g:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	iF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if it == 0 {
		goto au
	}
	iL = iF
	jb = e5
av:
	mR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if mR == 0 {
		goto aw
	}
	cd = w
h:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mT
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oO
	s = Fn12723(m, 144)
	a = m.M
	if s == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = dk
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = iv
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = iu
	*(*int32)(unsafe.Add(a, uint32(s))) = eR
	oP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = oQ
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = iB
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = eV
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = dm
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = eU
	eX = b + 72
	oR = *(*int64)(unsafe.Add(a, uint32(eX)))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(eX)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(eX)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = oT
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = iL
	*(*int64)(unsafe.Add(a, uint32(s)+128)) = jb
	*(*int32)(unsafe.Add(a, uint32(s)+136)) = cb
	*(*int32)(unsafe.Add(a, uint32(s)+140)) = cd
	oU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(s)+88)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(s)+80)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = oY
	mU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(s)+120)) = mU
	L = Fn12723(m, 112)
	a = m.M
	if L == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = jC
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = fC
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = fD
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = jA
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dJ
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 35
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = iO
	if E == iO {
		goto az
	}
	eY = F
	iP = E
aA:
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	iQ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = iR
	if iR != 0 {
		goto C
	}
	Fn2144(m, eZ)
	a = m.M
C:
	iS = iP + -1
	if iS != 0 {
		eY = eY + 4
		iP = iS
		goto aA
	}
az:
	if bg == 0 {
		goto a
	}
	Fn12726(m, F)
	a = m.M
	goto a
i:
	hW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hW {
		goto D
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hX
	if hX != 0 {
		goto D
	}
	Fn2144(m, v)
	a = m.M
D:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if hZ == 0 {
		goto aB
	}
	h0 = hZ
	eD = hY
aC:
	dh = *(*int32)(unsafe.Add(a, uint32(eD)))
	mA = 0
	mB = *(*int32)(unsafe.Add(a, _consts[9]))
	if mA < mB {
		goto aD
	}
	Fn8601(m, dh)
	a = m.M
q:
	h3 = h0 + -1
	if h3 != 0 {
		h0 = h3
		eD = eD + 4
		goto aC
	}
aB:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if mC != 0 {
		Fn12726(m, hY)
		a = m.M
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h4 {
		goto E
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h5
	if h5 != 0 {
		goto E
	}
	Fn2144(m, w)
	a = m.M
E:
	if V == 0 {
		goto aE
	}
	eE = W
	h6 = V
aF:
	di = *(*int32)(unsafe.Add(a, uint32(eE)))
	mD = 0
	mE = *(*int32)(unsafe.Add(a, _consts[9]))
	if mD < mE {
		goto aG
	}
	Fn8601(m, di)
	a = m.M
r:
	h9 = h6 + -1
	if h9 != 0 {
		eE = eE + 8
		h6 = h9
		goto aF
	}
aE:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if mF != 0 {
		Fn12726(m, W)
		a = m.M
	}
	ia = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ia {
		goto F
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ib
	if ib != 0 {
		goto F
	}
	Fn2144(m, x)
	a = m.M
F:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eF == 0 {
		goto aH
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ic == 0 {
		goto aI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ow = *(*int64)(unsafe.Add(a, uint32(eG)))
	eH = eG + 8
	eI = eG
	id = ic
	e4 = (ow ^ -1) & -9187201950435737472
aJ:
	if e4 != 0 {
		ii = eH
		eK = eI
		dw = e4
		goto aK
	}
	eJ = eH
	ie = eI
aL:
	ig = eJ + 8
	ih = ie + -128
	ox = *(*int64)(unsafe.Add(a, uint32(eJ)))
	i9 = -9187201950435737472
	ja = ox & i9
	if ja == i9 {
		eJ = ig
		ie = ih
		goto aL
	}
	ii = ig
	eK = ih
	dw = ja ^ -9187201950435737472
aK:
	ij = eK - base.I32_wrap_i64(base.I64_ctz(dw))<<1&240
	mG = *(*int32)(unsafe.Add(a, uint32(ij+-16)))
	if mG != 0 {
		mH = *(*int32)(unsafe.Add(a, uint32(ij+-12)))
		Fn12726(m, mH)
		a = m.M
	}
	ik = id + -1
	if ik != 0 {
		eH = ii
		eI = eK
		id = ik
		e4 = (dw + -1) & dw
		goto aJ
	}
aI:
	il = eF << 4
	if il+eF != -25 {
		mI = *(*int32)(unsafe.Add(a, uint32(b)+144))
		Fn12726(m, mI-il+-16)
		a = m.M
	}
aH:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eL == 0 {
		goto aM
	}
	im = eL << 4
	if im+eL != -25 {
		mJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
		Fn12726(m, mJ-im+-16)
		a = m.M
	}
aM:
	oy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oz
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if fD != 0 {
		Fn12726(m, fC)
		a = m.M
	}
	if dJ != 0 {
		Fn12726(m, dI)
		a = m.M
	}
	eM = b + 4
	in = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	io = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	if io == 0 {
		goto aN
	}
	ip = io
	eN = in
aO:
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	iq = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iq {
		goto G
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = ir
	if ir != 0 {
		goto G
	}
	Fn2144(m, eO)
	a = m.M
G:
	is = ip + -1
	if is != 0 {
		ip = is
		eN = eN + 4
		goto aO
	}
aN:
	mK = *(*int32)(unsafe.Add(a, uint32(eM)))
	if mK == 0 {
		goto aP
	}
	Fn12725(m, in)
	a = m.M
aP:
	goto a
c:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hU = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < hU {
		dd = bp
		de = bq
		df = br
		dg = bs
		goto i
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = hV
	if hV != 0 {
		dd = bp
		de = bq
		df = br
		dg = bs
		goto i
	}
	Fn2144(m, eC)
	a = m.M
	dd = bp
	de = bq
	df = br
	dg = bs
	goto i
aQ:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if m3 != 1 {
		goto aR
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m6
	jx = *(*int32)(unsafe.Add(a, uint32(b)+404))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if E == 0 {
		goto aS
	}
	dG = F
	fu = E
aT:
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	fv = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < fv {
		goto H
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = fw
	if fw != 0 {
		goto H
	}
	Fn2144(m, dH)
	a = m.M
H:
	fx = fu + -1
	if fx != 0 {
		dG = dG + 4
		fu = fx
		goto aT
	}
aS:
	if bg != 0 {
		Fn12726(m, F)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jy
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(ci))) = fd
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ci
	fj = 4
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fj
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m2
	dz = fj
	bP = fi
	fk = ci
aU:
	fl = Fn10107(m, b+144)
	a = m.M
	if fl == 0 {
		goto aV
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bP != jn {
		dE = fk
		goto I
	}
	ck = b + 352
	fm = 1
	fn = 4
	jo = m.G0
	bf = jo - 16
	m.G0 = bf
	dA = fm + bP
	if uint32(fm) <= uint32(dA) {
		goto aW
	}
	fo = 0
	Fn8633(m, fo, fo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	dx = 4
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fg = *(*int32)(unsafe.Add(a, uint32(dy)))
	if fg <= 1073741823 {
		goto aX
	}
	E = bO
	F = dx
	bg = 0
	goto j
am:
	cj = Fn12723(m, 8)
	a = m.M
	if cj == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(cj))) = 19608968
	fe = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cj
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ff
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff
	goto f
aX:
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = fh
	if fh != 0 {
		E = bO
		F = dx
		bg = 0
		goto j
	}
	Fn2144(m, dy)
	a = m.M
	E = bO
	F = dx
	bg = 0
	goto j
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fs = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < fs {
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ft
	if ft != 0 {
		goto J
	}
	Fn2144(m, dF)
	a = m.M
J:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+352))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+356))
	E = bP
	F = jw
	bg = jv
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(dE+dz))) = fl
	fr = bP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fr
	dz = dz + 4
	bP = fr
	fk = dE
	goto aU
aY:
	ju = *(*int32)(unsafe.Add(a, uint32(b)+356))
	dE = ju
	goto I
aW:
	dB = 4
	fp = *(*int32)(unsafe.Add(a, uint32(ck)))
	jp = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fq = fp << 1
	if uint32(dA) < uint32(fq) {
		goto aZ
	}
	dC = dA
a0:
	if uint32(dC) < uint32(dB) {
		goto a1
	}
	dD = dC
a2:
	Fn8635(m, bf+dB, fp, jp, dD, fn, fn)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if jq != 1 {
		goto a3
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	js = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, jr, js)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dC = fq
	goto a0
a1:
	dD = dB
	goto a2
a3:
	jt = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(ck))) = dD
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = jt
	m.G0 = bf + 16
	goto aY
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	Fn10108(m, b+392, F, E)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if jz != 1 {
		goto a4
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nd
K:
	if E == 0 {
		goto a5
	}
	dK = F
	fy = E
a6:
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	fz = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fz {
		goto L
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = fA
	if fA != 0 {
		goto L
	}
	Fn2144(m, dL)
	a = m.M
L:
	fB = fy + -1
	if fB != 0 {
		dK = dK + 4
		fy = fB
		goto a6
	}
a5:
	if bg == 0 {
		goto f
	}
	Fn12726(m, F)
	a = m.M
	goto f
a7:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+404))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+400))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	if fE != 0 {
		dM = fE
		goto a8
	}
	jD = Fn8643(m)
	a = m.M
	dM = jD
a8:
	jE = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(dM)))
	fF = *(*int32)(unsafe.Add(a, _consts[12]))
	if fF != 0 {
		bh = fF
		goto a9
	}
	jG = Fn8644(m)
	a = m.M
	bh = jG
a9:
	jH = *(*int32)(unsafe.Add(a, uint32(jE)+12))
	jI = m.T0[jH].(func(*base.Module, int32) int32)(m, jF)
	a = m.M
	jJ = 0
	ni = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ni
	nj = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nj
	ce = *(*int64)(unsafe.Add(a, uint32(bh+8)))
	cf = ce ^ base.I64_extend_i32_u(jI)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	Y = -6364136223846793006
	aO = (cf<<(uint(c)%64) | cf&d<<(uint(e)%64) | (cf&f<<(uint(g)%64) | cf&h<<(uint(i)%64)) | (int64(uint64(ce)>>(uint(i)%64))&h | int64(uint64(ce)>>(uint(g)%64))&f | (int64(uint64(ce)>>(uint(e)%64))&d | int64(uint64(ce)>>(uint(c)%64))))) * Y
	Z = 3278503208170049880
	dp = aO<<(uint(c)%64) | aO&d<<(uint(e)%64) | (aO&f<<(uint(g)%64) | aO&h<<(uint(i)%64)) | (int64(uint64(aO)>>(uint(i)%64))&h | int64(uint64(aO)>>(uint(g)%64))&f | (int64(uint64(aO)>>(uint(e)%64))&d | int64(uint64(aO)>>(uint(c)%64)))) ^ cf*Z
	iV = *(*int64)(unsafe.Add(a, uint32(bh)+56))
	aa = dp ^ iV
	aP = (aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))) * Y
	iW = *(*int64)(unsafe.Add(a, uint32(bh)+32))
	ab = aa*Z ^ (aP<<(uint(c)%64) | aP&d<<(uint(e)%64) | (aP&f<<(uint(g)%64) | aP&h<<(uint(i)%64)) | (int64(uint64(aP)>>(uint(i)%64))&h | int64(uint64(aP)>>(uint(g)%64))&f | (int64(uint64(aP)>>(uint(e)%64))&d | int64(uint64(aP)>>(uint(c)%64))))) ^ iW
	aQ = (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * Y
	N = aQ<<(uint(c)%64) | aQ&d<<(uint(e)%64) | (aQ&f<<(uint(g)%64) | aQ&h<<(uint(i)%64)) | (int64(uint64(aQ)>>(uint(i)%64))&h | int64(uint64(aQ)>>(uint(g)%64))&f | (int64(uint64(aQ)>>(uint(e)%64))&d | int64(uint64(aQ)>>(uint(c)%64)))) ^ ab*Z
	ac = *(*int64)(unsafe.Add(a, uint32(bh)))
	dq = ac ^ -1
	aR = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * dq
	dr = ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_rotl(aR<<(uint(c)%64)|aR&d<<(uint(e)%64)|(aR&f<<(uint(g)%64)|aR&h<<(uint(i)%64))|(int64(uint64(aR)>>(uint(i)%64))&h|int64(uint64(aR)>>(uint(g)%64))&f|(int64(uint64(aR)>>(uint(e)%64))&d|int64(uint64(aR)>>(uint(c)%64))))^N*dr, N)
	iX = *(*int64)(unsafe.Add(a, uint32(bh)+48))
	ad = dp ^ iX
	aS = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * Y
	iY = *(*int64)(unsafe.Add(a, uint32(bh)+40))
	ae = ad*Z ^ (aS<<(uint(c)%64) | aS&d<<(uint(e)%64) | (aS&f<<(uint(g)%64) | aS&h<<(uint(i)%64)) | (int64(uint64(aS)>>(uint(i)%64))&h | int64(uint64(aS)>>(uint(g)%64))&f | (int64(uint64(aS)>>(uint(e)%64))&d | int64(uint64(aS)>>(uint(c)%64))))) ^ iY
	aT = (ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64))))) * Y
	O = aT<<(uint(c)%64) | aT&d<<(uint(e)%64) | (aT&f<<(uint(g)%64) | aT&h<<(uint(i)%64)) | (int64(uint64(aT)>>(uint(i)%64))&h | int64(uint64(aT)>>(uint(g)%64))&f | (int64(uint64(aT)>>(uint(e)%64))&d | int64(uint64(aT)>>(uint(c)%64)))) ^ ae*Z
	aU = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_rotl(aU<<(uint(c)%64)|aU&d<<(uint(e)%64)|(aU&f<<(uint(g)%64)|aU&h<<(uint(i)%64))|(int64(uint64(aU)>>(uint(i)%64))&h|int64(uint64(aU)>>(uint(g)%64))&f|(int64(uint64(aU)>>(uint(e)%64))&d|int64(uint64(aU)>>(uint(c)%64))))^O*dr, O)
	af = dp ^ iY
	aV = (af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))) * Y
	ag = iV ^ (af*Z ^ (aV<<(uint(c)%64) | aV&d<<(uint(e)%64) | (aV&f<<(uint(g)%64) | aV&h<<(uint(i)%64)) | (int64(uint64(aV)>>(uint(i)%64))&h | int64(uint64(aV)>>(uint(g)%64))&f | (int64(uint64(aV)>>(uint(e)%64))&d | int64(uint64(aV)>>(uint(c)%64))))))
	aW = (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))) * Y
	P = aW<<(uint(c)%64) | aW&d<<(uint(e)%64) | (aW&f<<(uint(g)%64) | aW&h<<(uint(i)%64)) | (int64(uint64(aW)>>(uint(i)%64))&h | int64(uint64(aW)>>(uint(g)%64))&f | (int64(uint64(aW)>>(uint(e)%64))&d | int64(uint64(aW)>>(uint(c)%64)))) ^ ag*Z
	aX = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_rotl(aX<<(uint(c)%64)|aX&d<<(uint(e)%64)|(aX&f<<(uint(g)%64)|aX&h<<(uint(i)%64))|(int64(uint64(aX)>>(uint(i)%64))&h|int64(uint64(aX)>>(uint(g)%64))&f|(int64(uint64(aX)>>(uint(e)%64))&d|int64(uint64(aX)>>(uint(c)%64))))^P*dr, P)
	ah = dp ^ iW
	aY = (ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) * Y
	ai = iX ^ (ah*Z ^ (aY<<(uint(c)%64) | aY&d<<(uint(e)%64) | (aY&f<<(uint(g)%64) | aY&h<<(uint(i)%64)) | (int64(uint64(aY)>>(uint(i)%64))&h | int64(uint64(aY)>>(uint(g)%64))&f | (int64(uint64(aY)>>(uint(e)%64))&d | int64(uint64(aY)>>(uint(c)%64))))))
	aZ = (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) * Y
	Q = aZ<<(uint(c)%64) | aZ&d<<(uint(e)%64) | (aZ&f<<(uint(g)%64) | aZ&h<<(uint(i)%64)) | (int64(uint64(aZ)>>(uint(i)%64))&h | int64(uint64(aZ)>>(uint(g)%64))&f | (int64(uint64(aZ)>>(uint(e)%64))&d | int64(uint64(aZ)>>(uint(c)%64)))) ^ ai*Z
	a0 = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * dq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(a0<<(uint(c)%64)|a0&d<<(uint(e)%64)|(a0&f<<(uint(g)%64)|a0&h<<(uint(i)%64))|(int64(uint64(a0)>>(uint(i)%64))&h|int64(uint64(a0)>>(uint(g)%64))&f|(int64(uint64(a0)>>(uint(e)%64))&d|int64(uint64(a0)>>(uint(c)%64))))^Q*dr, Q)
	fG = *(*int32)(unsafe.Add(a, _consts[11]))
	if fG != 0 {
		dN = fG
		goto ba
	}
	jK = Fn8643(m)
	a = m.M
	dN = jK
ba:
	jL = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(dN)))
	fH = *(*int32)(unsafe.Add(a, _consts[12]))
	if fH != 0 {
		bi = fH
		goto bb
	}
	jN = Fn8644(m)
	a = m.M
	bi = jN
bb:
	jO = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	jP = m.T0[jO].(func(*base.Module, int32) int32)(m, jM)
	a = m.M
	jQ = 0
	nk = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nk
	nl = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nl
	cg = *(*int64)(unsafe.Add(a, uint32(bi+8)))
	ch = cg ^ base.I64_extend_i32_u(jP)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	aj = -6364136223846793006
	a1 = (ch<<(uint(j)%64) | ch&k<<(uint(l)%64) | (ch&n<<(uint(o)%64) | ch&p<<(uint(q)%64)) | (int64(uint64(cg)>>(uint(q)%64))&p | int64(uint64(cg)>>(uint(o)%64))&n | (int64(uint64(cg)>>(uint(l)%64))&k | int64(uint64(cg)>>(uint(j)%64))))) * aj
	ak = 3278503208170049880
	ds = a1<<(uint(j)%64) | a1&k<<(uint(l)%64) | (a1&n<<(uint(o)%64) | a1&p<<(uint(q)%64)) | (int64(uint64(a1)>>(uint(q)%64))&p | int64(uint64(a1)>>(uint(o)%64))&n | (int64(uint64(a1)>>(uint(l)%64))&k | int64(uint64(a1)>>(uint(j)%64)))) ^ ch*ak
	iZ = *(*int64)(unsafe.Add(a, uint32(bi)+56))
	al = ds ^ iZ
	a2 = (al<<(uint(j)%64) | al&k<<(uint(l)%64) | (al&n<<(uint(o)%64) | al&p<<(uint(q)%64)) | (int64(uint64(al)>>(uint(q)%64))&p | int64(uint64(al)>>(uint(o)%64))&n | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))))) * aj
	i0 = *(*int64)(unsafe.Add(a, uint32(bi)+32))
	am = al*ak ^ (a2<<(uint(j)%64) | a2&k<<(uint(l)%64) | (a2&n<<(uint(o)%64) | a2&p<<(uint(q)%64)) | (int64(uint64(a2)>>(uint(q)%64))&p | int64(uint64(a2)>>(uint(o)%64))&n | (int64(uint64(a2)>>(uint(l)%64))&k | int64(uint64(a2)>>(uint(j)%64))))) ^ i0
	a3 = (am<<(uint(j)%64) | am&k<<(uint(l)%64) | (am&n<<(uint(o)%64) | am&p<<(uint(q)%64)) | (int64(uint64(am)>>(uint(q)%64))&p | int64(uint64(am)>>(uint(o)%64))&n | (int64(uint64(am)>>(uint(l)%64))&k | int64(uint64(am)>>(uint(j)%64))))) * aj
	R = a3<<(uint(j)%64) | a3&k<<(uint(l)%64) | (a3&n<<(uint(o)%64) | a3&p<<(uint(q)%64)) | (int64(uint64(a3)>>(uint(q)%64))&p | int64(uint64(a3)>>(uint(o)%64))&n | (int64(uint64(a3)>>(uint(l)%64))&k | int64(uint64(a3)>>(uint(j)%64)))) ^ am*ak
	an = *(*int64)(unsafe.Add(a, uint32(bi)))
	dt = an ^ -1
	a4 = (R<<(uint(j)%64) | R&k<<(uint(l)%64) | (R&n<<(uint(o)%64) | R&p<<(uint(q)%64)) | (int64(uint64(R)>>(uint(q)%64))&p | int64(uint64(R)>>(uint(o)%64))&n | (int64(uint64(R)>>(uint(l)%64))&k | int64(uint64(R)>>(uint(j)%64))))) * dt
	du = an<<(uint(j)%64) | an&k<<(uint(l)%64) | (an&n<<(uint(o)%64) | an&p<<(uint(q)%64)) | (int64(uint64(an)>>(uint(q)%64))&p | int64(uint64(an)>>(uint(o)%64))&n | (int64(uint64(an)>>(uint(l)%64))&k | int64(uint64(an)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_rotl(a4<<(uint(j)%64)|a4&k<<(uint(l)%64)|(a4&n<<(uint(o)%64)|a4&p<<(uint(q)%64))|(int64(uint64(a4)>>(uint(q)%64))&p|int64(uint64(a4)>>(uint(o)%64))&n|(int64(uint64(a4)>>(uint(l)%64))&k|int64(uint64(a4)>>(uint(j)%64))))^R*du, R)
	i1 = *(*int64)(unsafe.Add(a, uint32(bi)+48))
	ao = ds ^ i1
	a5 = (ao<<(uint(j)%64) | ao&k<<(uint(l)%64) | (ao&n<<(uint(o)%64) | ao&p<<(uint(q)%64)) | (int64(uint64(ao)>>(uint(q)%64))&p | int64(uint64(ao)>>(uint(o)%64))&n | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))))) * aj
	i2 = *(*int64)(unsafe.Add(a, uint32(bi)+40))
	ap = ao*ak ^ (a5<<(uint(j)%64) | a5&k<<(uint(l)%64) | (a5&n<<(uint(o)%64) | a5&p<<(uint(q)%64)) | (int64(uint64(a5)>>(uint(q)%64))&p | int64(uint64(a5)>>(uint(o)%64))&n | (int64(uint64(a5)>>(uint(l)%64))&k | int64(uint64(a5)>>(uint(j)%64))))) ^ i2
	a6 = (ap<<(uint(j)%64) | ap&k<<(uint(l)%64) | (ap&n<<(uint(o)%64) | ap&p<<(uint(q)%64)) | (int64(uint64(ap)>>(uint(q)%64))&p | int64(uint64(ap)>>(uint(o)%64))&n | (int64(uint64(ap)>>(uint(l)%64))&k | int64(uint64(ap)>>(uint(j)%64))))) * aj
	S = a6<<(uint(j)%64) | a6&k<<(uint(l)%64) | (a6&n<<(uint(o)%64) | a6&p<<(uint(q)%64)) | (int64(uint64(a6)>>(uint(q)%64))&p | int64(uint64(a6)>>(uint(o)%64))&n | (int64(uint64(a6)>>(uint(l)%64))&k | int64(uint64(a6)>>(uint(j)%64)))) ^ ap*ak
	a7 = (S<<(uint(j)%64) | S&k<<(uint(l)%64) | (S&n<<(uint(o)%64) | S&p<<(uint(q)%64)) | (int64(uint64(S)>>(uint(q)%64))&p | int64(uint64(S)>>(uint(o)%64))&n | (int64(uint64(S)>>(uint(l)%64))&k | int64(uint64(S)>>(uint(j)%64))))) * dt
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = base.I64_rotl(a7<<(uint(j)%64)|a7&k<<(uint(l)%64)|(a7&n<<(uint(o)%64)|a7&p<<(uint(q)%64))|(int64(uint64(a7)>>(uint(q)%64))&p|int64(uint64(a7)>>(uint(o)%64))&n|(int64(uint64(a7)>>(uint(l)%64))&k|int64(uint64(a7)>>(uint(j)%64))))^S*du, S)
	aq = ds ^ i2
	a8 = (aq<<(uint(j)%64) | aq&k<<(uint(l)%64) | (aq&n<<(uint(o)%64) | aq&p<<(uint(q)%64)) | (int64(uint64(aq)>>(uint(q)%64))&p | int64(uint64(aq)>>(uint(o)%64))&n | (int64(uint64(aq)>>(uint(l)%64))&k | int64(uint64(aq)>>(uint(j)%64))))) * aj
	ar = iZ ^ (aq*ak ^ (a8<<(uint(j)%64) | a8&k<<(uint(l)%64) | (a8&n<<(uint(o)%64) | a8&p<<(uint(q)%64)) | (int64(uint64(a8)>>(uint(q)%64))&p | int64(uint64(a8)>>(uint(o)%64))&n | (int64(uint64(a8)>>(uint(l)%64))&k | int64(uint64(a8)>>(uint(j)%64))))))
	a9 = (ar<<(uint(j)%64) | ar&k<<(uint(l)%64) | (ar&n<<(uint(o)%64) | ar&p<<(uint(q)%64)) | (int64(uint64(ar)>>(uint(q)%64))&p | int64(uint64(ar)>>(uint(o)%64))&n | (int64(uint64(ar)>>(uint(l)%64))&k | int64(uint64(ar)>>(uint(j)%64))))) * aj
	T = a9<<(uint(j)%64) | a9&k<<(uint(l)%64) | (a9&n<<(uint(o)%64) | a9&p<<(uint(q)%64)) | (int64(uint64(a9)>>(uint(q)%64))&p | int64(uint64(a9)>>(uint(o)%64))&n | (int64(uint64(a9)>>(uint(l)%64))&k | int64(uint64(a9)>>(uint(j)%64)))) ^ ar*ak
	ba = (T<<(uint(j)%64) | T&k<<(uint(l)%64) | (T&n<<(uint(o)%64) | T&p<<(uint(q)%64)) | (int64(uint64(T)>>(uint(q)%64))&p | int64(uint64(T)>>(uint(o)%64))&n | (int64(uint64(T)>>(uint(l)%64))&k | int64(uint64(T)>>(uint(j)%64))))) * dt
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_rotl(ba<<(uint(j)%64)|ba&k<<(uint(l)%64)|(ba&n<<(uint(o)%64)|ba&p<<(uint(q)%64))|(int64(uint64(ba)>>(uint(q)%64))&p|int64(uint64(ba)>>(uint(o)%64))&n|(int64(uint64(ba)>>(uint(l)%64))&k|int64(uint64(ba)>>(uint(j)%64))))^T*du, T)
	as = ds ^ i0
	bb = (as<<(uint(j)%64) | as&k<<(uint(l)%64) | (as&n<<(uint(o)%64) | as&p<<(uint(q)%64)) | (int64(uint64(as)>>(uint(q)%64))&p | int64(uint64(as)>>(uint(o)%64))&n | (int64(uint64(as)>>(uint(l)%64))&k | int64(uint64(as)>>(uint(j)%64))))) * aj
	at = i1 ^ (as*ak ^ (bb<<(uint(j)%64) | bb&k<<(uint(l)%64) | (bb&n<<(uint(o)%64) | bb&p<<(uint(q)%64)) | (int64(uint64(bb)>>(uint(q)%64))&p | int64(uint64(bb)>>(uint(o)%64))&n | (int64(uint64(bb)>>(uint(l)%64))&k | int64(uint64(bb)>>(uint(j)%64))))))
	bc = (at<<(uint(j)%64) | at&k<<(uint(l)%64) | (at&n<<(uint(o)%64) | at&p<<(uint(q)%64)) | (int64(uint64(at)>>(uint(q)%64))&p | int64(uint64(at)>>(uint(o)%64))&n | (int64(uint64(at)>>(uint(l)%64))&k | int64(uint64(at)>>(uint(j)%64))))) * aj
	U = bc<<(uint(j)%64) | bc&k<<(uint(l)%64) | (bc&n<<(uint(o)%64) | bc&p<<(uint(q)%64)) | (int64(uint64(bc)>>(uint(q)%64))&p | int64(uint64(bc)>>(uint(o)%64))&n | (int64(uint64(bc)>>(uint(l)%64))&k | int64(uint64(bc)>>(uint(j)%64)))) ^ at*ak
	bd = (U<<(uint(j)%64) | U&k<<(uint(l)%64) | (U&n<<(uint(o)%64) | U&p<<(uint(q)%64)) | (int64(uint64(U)>>(uint(q)%64))&p | int64(uint64(U)>>(uint(o)%64))&n | (int64(uint64(U)>>(uint(l)%64))&k | int64(uint64(U)>>(uint(j)%64))))) * dt
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = base.I64_rotl(bd<<(uint(j)%64)|bd&k<<(uint(l)%64)|(bd&n<<(uint(o)%64)|bd&p<<(uint(q)%64))|(int64(uint64(bd)>>(uint(q)%64))&p|int64(uint64(bd)>>(uint(o)%64))&n|(int64(uint64(bd)>>(uint(l)%64))&k|int64(uint64(bd)>>(uint(j)%64))))^U*du, U)
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15])))
	if cn == jQ {
		goto bc
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[15]))) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[16]))) = jS + -1
	Fn2197(m, cn)
	a = m.M
	au = cn
bd:
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+3836)))
	fM = fL + 4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	dO = au + -8
	*(*int32)(unsafe.Add(a, uint32(fN))) = dO
	fO = au + -4
	jT = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fN | jT&3
	*(*int32)(unsafe.Add(a, uint32(au+28))) = fJ
	*(*int32)(unsafe.Add(a, uint32(au+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(au+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(au+8))) = fJ
	fP = fK + 3824
	jU = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = jU + 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = fL
	*(*int32)(unsafe.Add(a, uint32(fM))) = dO
	x = au
be:
	if x == 0 {
		goto bf
	}
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 17179869184
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[15])))
	if cp == fQ {
		goto bg
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[15]))) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[16]))) = jW + -1
	Fn2197(m, cp)
	a = m.M
	av = cp
bh:
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[0]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+3836)))
	fV = fU + 4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	dP = av + -8
	*(*int32)(unsafe.Add(a, uint32(fW))) = dP
	fX = av + -4
	jX = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fW | jX&3
	*(*int32)(unsafe.Add(a, uint32(av+28))) = fS
	*(*int32)(unsafe.Add(a, uint32(av+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(av+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(av+8))) = fS
	fY = fT + 3824
	jY = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = jY + 1
	*(*int32)(unsafe.Add(a, uint32(dP))) = fU
	*(*int32)(unsafe.Add(a, uint32(fV))) = dP
	w = av
bi:
	if w == 0 {
		goto bj
	}
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 17179869184
	f0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(cl) < uint32(f0) {
		goto bk
	}
	f1 = f0
bl:
	if f1 != 0 {
		goto bm
	}
	f2 = 0
	it = fZ
	eP = f2
	dj = f2
	iu = t
	iv = t
	eQ = t
	goto x
a4:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+404))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	Fn10109(m, b+392, F, E, 19775499, 7)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if jB != 1 {
		goto a7
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nh
	if dJ == 0 {
		goto K
	}
	Fn12726(m, dI)
	a = m.M
	goto K
bf:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	fI = Fn4220(m, 20190240)
	a = m.M
	if fI != 0 {
		au = fI
		goto bd
	}
	Fn1777(m, 20193444)
	a = m.M
	x = 0
	goto be
bj:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	fR = Fn4220(m, 20190240)
	a = m.M
	if fR != 0 {
		av = fR
		goto bh
	}
	Fn1777(m, 20193444)
	a = m.M
	w = 0
	goto bi
bm:
	r = b + 400
	cq = b + 368
	f3 = b + 240
	bQ = 0
	dQ = bQ
	V = bQ
	dR = bQ
	dS = bQ
	W = 4
	f4 = bQ
	dT = t
	dU = t
	dV = t
	dW = t
	dX = t
	dY = t
	bt = t
	bu = t
	bv = t
	bw = t
	bj = t
	bk = t
	bl = t
	aw = t
	ax = t
	ay = t
	az = t
bn:
	jZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(jZ+dQ)))
	cr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cr {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cr + 1
	if cr == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cr + 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bR
	D = *(*int32)(unsafe.Add(a, uint32(b)+216))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if D != j0 {
		goto N
	}
	cs = b + 208
	j1 = m.G0
	bm = j1 - 16
	m.G0 = bm
	dZ = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	j2 = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	f6 = f5 << 1
	if uint32(dZ) < uint32(f6) {
		goto bo
	}
	d0 = dZ
bp:
	f7 = 4
	Fn11412(m, bm+dZ, f5, j2, d0, f7, f7)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if j3 != 1 {
		goto bq
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn8633(m, j4, j5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	f1 = cl
	goto bl
N:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(j7+D<<2))) = bR
	f8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D + f8
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn10073(m, b+352, j8, f8)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if j9 != -1 {
		goto br
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bK = base.I64_extend_i32_u(D)
	if 1024 < uint64(bK) {
		goto bs
	}
	G = base.I32_wrap_i64(bK)<<4 + 20252432
k:
	if G == 0 {
		goto bt
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(d4+87))))
	if ke&32 != 0 {
		goto bu
	}
	if d4 == 20193232 {
		goto bv
	}
	kf = Fn2627(m, d4, 20193232)
	a = m.M
	if kf == 0 {
		goto bw
	}
bv:
	kg = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, kg, 16792923)
	a = m.M
	bT = -1
O:
	ki = base.B2i32(-1 < bT)
	if -1 < bT {
		d5 = dT
		d6 = dU
		d7 = dV
		d8 = dW
		goto bx
	}
	kj = 0
	kk = *(*int32)(unsafe.Add(a, _consts[18]))
	ge = kk + 88
	cx = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = kj
	if cx == 0 {
		goto by
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	km = *(*int32)(unsafe.Add(a, _consts[19]))
	if km == 2 {
		goto bz
	}
	kn = 0
	ko = m.G0
	bx = ko - 16
	m.G0 = bx
	gf = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = kn
	gg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = b + 447
	kp = *(*int32)(unsafe.Add(a, _consts[19]))
	if kp != 2 {
		goto bA
	}
	Fn4273(m, gg)
	a = m.M
	kq = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gf
	kr = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if kr == kq {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = bx + 16
bz:
	ks = *(*int32)(unsafe.Add(a, _consts[20]))
	if kl == ks {
		goto bB
	}
	gh = 0
	kt = m.G0
	gi = 48
	y = kt - gi
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = cx
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(gh)
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(gh)
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+47)) = uint8(ku)
	Fn11411(m, y+36, y+47)
	a = m.M
	nm = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = no
	np = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = np
	m.G0 = y + gi
	nq = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nt
bC:
	nu = *(*int64)(unsafe.Add(a, uint32(f3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(f3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nv
	kv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+236))
	d5 = kv
	d6 = kw
	d7 = kx
	d8 = ky
bx:
	gk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gk {
		goto Q
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gl
	if gl != 0 {
		goto Q
	}
	Fn2144(m, G)
	a = m.M
Q:
	if -1 < bT {
		goto bD
	}
	nw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nx
	bp = d5
	bq = d6
	br = d7
	bs = d8
	goto c
bo:
	d0 = f6
	goto bp
bq:
	j6 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(cs))) = d0
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = j6
	m.G0 = bm + 16
	goto N
R:
	u = *(*int32)(unsafe.Add(a, uint32(b)+220))
	gv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if gv == 20189268 {
		goto bE
	}
	if gv == 20225472 {
		goto bF
	}
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < bU {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bU + 1
	if bU == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bU
	if bU != 0 {
		goto s
	}
	Fn2144(m, 20225472)
	a = m.M
s:
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto bG
	}
	gw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gw + 1
bH:
	kz = 0
	ny = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(r))) = ny
	nz = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = nz
	nA = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = nA
	nB = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nB
	nC = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = nC
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = u
	gx = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	nD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = nI
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4294967296
	Fn9637(m, b+224)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bL = base.I64_extend_i32_u(D)
	if 1024 < uint64(bL) {
		goto bI
	}
	I = base.I32_wrap_i64(bL)<<4 + 20252432
l:
	if I != 0 {
		goto bJ
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn9637(m, b+352)
	a = m.M
	d9 = dR
	ea = dS
	gr = dT
	gs = dU
	gt = dV
	gu = dW
	eb = dX
	ec = dY
	goto R
bB:
	Fn8570(m, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	if 1073741823 < uint64(bK) {
		goto bK
	}
	ka = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[26])))
	if cv == ka {
		goto bL
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[26]))) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[27]))) = kc + -1
	Fn2197(m, cv)
	a = m.M
	cw = cv
bM:
	*(*int32)(unsafe.Add(a, uint32(cw+12))) = base.I32_wrap_i64(bK)
	ga = 8
	*(*int32)(unsafe.Add(a, uint32(cw+ga))) = ga
	G = cw
	goto k
bK:
	if uint64(bK) < 1152921504606846976 {
		goto bN
	}
	gb = 3
bO:
	d2 = Fn1646(m, gb)
	a = m.M
	if d2 != 0 {
		goto bP
	}
	G = 0
	goto k
bL:
	bS = Fn2372(m, 16)
	a = m.M
	if bS == 0 {
		kd = Fn4137(m)
		a = m.M
		G = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bS+4))) = 20189268
	f9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < f9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f9 + 1
bQ:
	Fn2197(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS+8))) = 1
	cw = bS
	goto bM
bP:
	e0 = bK
	d3 = d2 + 12
bR:
	*(*int32)(unsafe.Add(a, uint32(d3))) = base.I32_wrap_i64(e0) & 1073741823
	i3 = int64(uint64(e0) >> 30)
	if i3 != 0 {
		e0 = i3
		d3 = d3 + 4
		goto bR
	}
	G = d2
	goto k
bN:
	gb = 2
	goto bO
bu:
	gc = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gc {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gc + 1
bS:
	gd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gd + 1
bT:
	kh = Fn1792(m, w, d1, G)
	a = m.M
	bT = kh
	goto O
bw:
	Fn4147(m, 16960634, 2799)
	a = m.M
	bT = -1
	goto O
by:
	by = b + 224
	cy = Fn12722(m, 8)
	a = m.M
	if cy != 0 {
		goto bU
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn11406(m, bx+4)
	a = m.M
	goto P
bU:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cy))) = 19765396
	gj = 0
	*(*uint8)(unsafe.Add(a, uint32(by)+28)) = uint8(gj)
	*(*int32)(unsafe.Add(a, uint32(by)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(by)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(gj)
	goto bC
bD:
	if ct != 0 {
		goto bV
	}
	gm = dS
bW:
	if ct != 0 {
		goto bX
	}
	gn = dX
bY:
	if ct != 0 {
		goto bZ
	}
	gp = 1
b0:
	if ct != 0 {
		goto b1
	}
	gq = D
b2:
	d9 = gp
	ea = gm
	gr = d5
	gs = d6
	gt = d7
	gu = d8
	eb = gn
	ec = gq
	goto R
bV:
	gm = 1
	goto bW
bX:
	gn = D
	goto bY
bZ:
	gp = dR
	goto b0
b1:
	gq = dY
	goto b2
m:
	hR = f4 + 1
	hS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(cl) < uint32(hS) {
		goto b3
	}
	hT = hS
b4:
	if uint32(hT) <= uint32(hR) {
		it = b8
		eP = d9
		dj = ea
		iu = eb
		iv = ec
		eQ = b9
		goto x
	}
	dQ = dQ + 4
	V = b8
	dR = d9
	dS = ea
	W = c2
	f4 = hR
	dT = gr
	dU = gs
	dV = gt
	dW = gu
	dX = eb
	dY = ec
	bt = c3
	bu = c4
	bv = c5
	bw = c6
	bj = c7
	bk = c8
	bl = b9
	aw = c9
	ax = da
	ay = db
	az = dc
	goto bn
b:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hP = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hP {
		b8 = aB
		c2 = aC
		c3 = aD
		c4 = aE
		c5 = aF
		c6 = aG
		c7 = aH
		c8 = aI
		b9 = aJ
		c9 = aK
		da = aL
		db = aM
		dc = aN
		goto m
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = hQ
	if hQ != 0 {
		b8 = aB
		c2 = aC
		c3 = aD
		c4 = aE
		c5 = aF
		c6 = aG
		c7 = aH
		c8 = aI
		b9 = aJ
		c9 = aK
		da = aL
		db = aM
		dc = aN
		goto m
	}
	Fn2144(m, eB)
	a = m.M
	b8 = aB
	c2 = aC
	c3 = aD
	c4 = aE
	c5 = aF
	c6 = aG
	c7 = aH
	c8 = aI
	b9 = aJ
	c9 = aK
	da = aL
	db = aM
	dc = aN
	goto m
b5:
	Fn8570(m, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn8570(m, cQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8570(m, cK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	Fn8571(m, 1, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn10078(m, b+96, dv, D)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bN = base.I64_extend_i32_u(D)
	if 1024 < uint64(bN) {
		goto cb
	}
	K = base.I32_wrap_i64(bN)<<4 + 20252432
n:
	if K == 0 {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w+4)))
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(ew+87))))
	if mf&32 != 0 {
		goto cc
	}
	if ew == 20193232 {
		goto cd
	}
	mg = Fn2627(m, ew, 20193232)
	a = m.M
	if mg == 0 {
		goto ce
	}
cd:
	mh = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, mh, 16792923)
	a = m.M
	b7 = -1
T:
	mj = base.B2i32(-1 < b7)
	if -1 < b7 {
		ex = aw
		ey = ax
		ez = ay
		eA = az
		goto cf
	}
	mk = 0
	ml = *(*int32)(unsafe.Add(a, _consts[18]))
	hH = ml + 88
	c0 = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = mk
	if c0 == 0 {
		goto cg
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	mn = *(*int32)(unsafe.Add(a, _consts[19]))
	if mn == 2 {
		goto ch
	}
	mo = 0
	mp = m.G0
	bI = mp - 16
	m.G0 = bI
	hI = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = mo
	hJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = hI
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = b + 447
	mq = *(*int32)(unsafe.Add(a, _consts[19]))
	if mq != 2 {
		goto ci
	}
	Fn4273(m, hJ)
	a = m.M
	mr = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hI
	ms = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if ms == mr {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	m.G0 = bI + 16
ch:
	mt = *(*int32)(unsafe.Add(a, _consts[20]))
	if mm == mt {
		goto b5
	}
	hK = 0
	mu = m.G0
	hL = 48
	C = mu - hL
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(hK)
	mv = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(mv)
	Fn11411(m, C+36, C+47)
	a = m.M
	ok = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = om
	on = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = on
	m.G0 = C + hL
	oo = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = or
cj:
	os = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ot
	mw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+356))
	my = *(*int32)(unsafe.Add(a, uint32(b)+360))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	ex = mw
	ey = mx
	ez = my
	eA = mz
cf:
	hN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hN {
		goto V
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hO
	if hO != 0 {
		goto V
	}
	Fn2144(m, K)
	a = m.M
V:
	if -1 < b7 {
		aB = V
		aC = W
		aD = bt
		aE = bu
		aF = bv
		aG = bw
		aH = bj
		aI = bk
		aJ = bl
		aK = ex
		aL = ey
		aM = ez
		aN = eA
		goto b
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ov
	bp = ex
	bq = ey
	br = ez
	bs = eA
	goto c
ck:
	ht = 0
	lT = m.G0
	hu = 48
	B = lT - hu
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = cC
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(ht)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(ht)
	lU = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(lU)
	Fn11411(m, B+36, B+47)
	a = m.M
	oa = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = od
	m.G0 = B + hu
	lV = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if lV == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	es = *(*int32)(unsafe.Add(a, uint32(b)+420))
	if es == 0 {
		goto cl
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bG)))
	if hv == 0 {
		goto cm
	}
	m.T0[hv].(func(*base.Module, int32))(m, es)
	a = m.M
cm:
	lW = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if lW != 0 {
		Fn12726(m, es)
		a = m.M
	}
d:
	b4 = b + 392
	cU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	lZ = m.G0
	bH = lZ - 48
	m.G0 = bH
	b5 = Fn1650(m, base.I64_extend_i32_u(D))
	a = m.M
	if b5 == 0 {
		goto cn
	}
	l2 = Fn1807(m, x, cU, b5)
	a = m.M
	if -1 < l2 {
		i7 = 0
		goto co
	}
	cV = Fn4125(m)
	a = m.M
	if cV == 0 {
		goto cp
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	l4 = *(*int32)(unsafe.Add(a, _consts[19]))
	if l4 == 2 {
		goto cq
	}
	Fn8564(m, bH+47)
	a = m.M
cq:
	l5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if l3 == l5 {
		goto cr
	}
	Fn8565(m, bH+8, cV)
	a = m.M
cs:
	cW = bH + 8
	oe = *(*int64)(unsafe.Add(a, uint32(cW)+24))
	*(*int64)(unsafe.Add(a, uint32(b4)+32)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	*(*int64)(unsafe.Add(a, uint32(b4)+24)) = of
	og = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(b4)+16)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = oh
	i7 = 1
co:
	*(*int64)(unsafe.Add(a, uint32(b4))) = i7
	hy = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hy {
		goto W
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hz
	if hz != 0 {
		goto W
	}
	Fn2144(m, b5)
	a = m.M
W:
	hA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hA {
		goto X
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = hB
	if hB != 0 {
		goto X
	}
	Fn2144(m, cU)
	a = m.M
X:
	m.G0 = bH + 48
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if l6 == 0 {
		b8 = V
		c2 = W
		c3 = bt
		c4 = bu
		c5 = bv
		c6 = bw
		c7 = bj
		c8 = bk
		b9 = bl
		c9 = aw
		da = ax
		db = ay
		dc = az
		goto m
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oj
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+400))
	dd = ma
	de = l9
	df = l8
	dg = l7
	goto i
bJ:
	en = *(*int32)(unsafe.Add(a, uint32(x+4)))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(en+87))))
	if lo&32 != 0 {
		goto ct
	}
	if en == 20193232 {
		goto cu
	}
	lp = Fn2627(m, en, 20193232)
	a = m.M
	if lp == 0 {
		goto cv
	}
cu:
	lq = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, lq, 16792923)
	a = m.M
	b3 = -1
Y:
	ls = base.B2i32(-1 < b3)
	if -1 < b3 {
		cS = bj
		bF = bk
		X = bl
		goto cw
	}
	lt = 0
	lu = *(*int32)(unsafe.Add(a, _consts[18]))
	hb = lu + 88
	cQ = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = lt
	if cQ == 0 {
		goto cx
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	lw = *(*int32)(unsafe.Add(a, _consts[19]))
	if lw == 2 {
		goto cy
	}
	lx = 0
	ly = m.G0
	bD = ly - 16
	m.G0 = bD
	hc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = lx
	hd = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = hc
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = b + 447
	lz = *(*int32)(unsafe.Add(a, _consts[19]))
	if lz != 2 {
		goto cz
	}
	Fn4273(m, hd)
	a = m.M
	lA = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = hc
	lB = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if lB == lA {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	m.G0 = bD + 16
cy:
	lC = *(*int32)(unsafe.Add(a, _consts[20]))
	if lv == lC {
		goto b7
	}
	he = 0
	lD = m.G0
	hf = 48
	A = lD - hf
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = cQ
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(he)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(he)
	lE = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(lE)
	Fn11411(m, A+36, A+47)
	a = m.M
	n2 = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = n5
	m.G0 = A + hf
	n6 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = n9
cA:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+368))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+372))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+376))
	cS = lF
	bF = lG
	X = lH
cw:
	hh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hh {
		goto aa
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hi
	if hi != 0 {
		goto aa
	}
	Fn2144(m, I)
	a = m.M
aa:
	if -1 < b3 {
		aB = V
		aC = W
		aD = bt
		aE = bu
		aF = bv
		aG = bw
		aH = cS
		aI = bF
		aJ = X
		aK = aw
		aL = ax
		aM = ay
		aN = az
		goto b
	}
	if cS == 0 {
		goto e
	}
	if bF == 0 {
		goto cB
	}
	hj = *(*int32)(unsafe.Add(a, uint32(X)))
	if hj == 0 {
		goto cC
	}
	m.T0[hj].(func(*base.Module, int32))(m, bF)
	a = m.M
cC:
	lI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if lI != 0 {
		Fn12726(m, bF)
		a = m.M
	}
e:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hm = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hm {
		hn = eo
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hm + 1
	lL = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hn = lL
cD:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ep != lM {
		goto ab
	}
	cT = b + 196
	lN = m.G0
	bo = lN - 16
	m.G0 = bo
	eq = 4
	ho = *(*int32)(unsafe.Add(a, uint32(cT)))
	lO = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	hp = ho << 1
	if uint32(eq) < uint32(hp) {
		goto cE
	}
	er = eq
cF:
	Fn8635(m, bo+eq, ho, lO, er, 4, 8)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if lP != 1 {
		goto cG
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn8633(m, lQ, lR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g7 {
		bp = cM
		bq = cN
		br = cO
		bs = cP
		goto c
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g8
	if g8 != 0 {
		bp = cM
		bq = cN
		br = cO
		bs = cP
		goto c
	}
	Fn2144(m, u)
	a = m.M
	bp = cM
	bq = cN
	br = cO
	bs = cP
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aA
	Fn10075(m, b+144, b+392, D)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bM = base.I64_extend_i32_u(D)
	if 1024 < uint64(bM) {
		goto cH
	}
	J = base.I32_wrap_i64(bM)<<4 + 20252432
o:
	if J == 0 {
		goto b9
	}
	em = *(*int32)(unsafe.Add(a, uint32(w+4)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if k4&32 != 0 {
		goto cI
	}
	if em == 20193232 {
		goto cJ
	}
	k5 = Fn2627(m, em, 20193232)
	a = m.M
	if k5 == 0 {
		goto cK
	}
cJ:
	k6 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4116(m, k6, 16792923)
	a = m.M
	cJ = -1
ad:
	if -1 < cJ {
		bZ = bt
		b0 = bu
		b1 = bv
		b2 = bw
		goto cL
	}
	k8 = 0
	k9 = *(*int32)(unsafe.Add(a, _consts[18]))
	gX = k9 + 88
	cK = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = k8
	if cK == 0 {
		goto cM
	}
	la = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	lb = *(*int32)(unsafe.Add(a, _consts[19]))
	if lb == 2 {
		goto cN
	}
	lc = 0
	ld = m.G0
	bB = ld - 16
	m.G0 = bB
	gY = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = lc
	gZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = gZ
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = b + 447
	le = *(*int32)(unsafe.Add(a, _consts[19]))
	if le != 2 {
		goto cO
	}
	Fn4273(m, gZ)
	a = m.M
	lf = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gY
	lg = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if lg == lf {
		goto ae
	}
	Fn8563(m)
	a = m.M
ae:
	m.G0 = bB + 16
cN:
	lh = *(*int32)(unsafe.Add(a, _consts[20]))
	if la == lh {
		goto b8
	}
	g0 = 0
	li = m.G0
	g1 = 48
	z = li - g1
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(z)+36)) = uint8(g0)
	lj = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+47)) = uint8(lj)
	Fn11411(m, z+36, z+47)
	a = m.M
	nQ = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = nT
	m.G0 = z + g1
	nU = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = nX
cP:
	nY = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nZ
	lk = *(*int32)(unsafe.Add(a, uint32(b)+352))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+356))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+360))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+364))
	bZ = lk
	b0 = ll
	b1 = lm
	b2 = ln
cL:
	g3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g3 {
		goto af
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g4
	if g4 != 0 {
		goto af
	}
	Fn2144(m, J)
	a = m.M
af:
	if cJ < 0 {
		goto cQ
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g5 {
		aB = V
		aC = W
		aD = bZ
		aE = b0
		aF = b1
		aG = b2
		aH = bj
		aI = bk
		aJ = bl
		aK = aw
		aL = ax
		aM = ay
		aN = az
		goto b
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g6
	if g6 != 0 {
		aB = V
		aC = W
		aD = bZ
		aE = b0
		aF = b1
		aG = b2
		aH = bj
		aI = bk
		aJ = bl
		aK = aw
		aL = ax
		aM = ay
		aN = az
		goto b
	}
	Fn2144(m, u)
	a = m.M
	aB = V
	aC = W
	aD = bZ
	aE = b0
	aF = b1
	aG = b2
	aH = bj
	aI = bk
	aJ = bl
	aK = aw
	aL = ax
	aM = ay
	aN = az
	goto b
cR:
	cF = Fn12723(m, aA)
	a = m.M
	if cF == 0 {
		goto ca
	}
	if aA == 0 {
		ei = cF
		goto t
	}
	base.MemoryCopy(m, cF, gC, aA)
	ei = cF
	goto t
cS:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+404))
	nK = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nM
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(int32(4889))<<32 | base.I64_extend_i32_u(b+220)
	bA = b + 392
	gO = 16778347
	eh = b + 264
	kU = m.G0
	bX = kU - 16
	m.G0 = bX
	if eh&1 == 0 {
		goto cT
	}
	cD = Fn12722(m, 8)
	a = m.M
	if cD == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gO
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = int32(uint32(eh) >> 1)
	gP = 19578008
	gQ = cD
cV:
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(bA)+28)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(bA)+24)) = gP
	*(*int32)(unsafe.Add(a, uint32(bA)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(gR)
	m.G0 = bX + 16
	Fn9637(m, b+352)
	a = m.M
	nO = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nP
	kW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	kY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cM = kW
	cN = kX
	cO = kY
	cP = kZ
	goto ac
bE:
	kE = m.G0
	bW = kE - 16
	m.G0 = bW
	if u != 0 {
		goto cW
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	dv = -1
ag:
	m.G0 = bW + 16
	if dv != -1 {
		goto S
	}
	kJ = 0
	kK = *(*int32)(unsafe.Add(a, _consts[18]))
	gL = kK + 88
	cC = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = kJ
	if cC == 0 {
		goto S
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	kM = *(*int32)(unsafe.Add(a, _consts[19]))
	if kM == 2 {
		goto cX
	}
	kN = 0
	kO = m.G0
	bz = kO - 16
	m.G0 = bz
	gM = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = kN
	gN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = gM
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = b + 447
	kP = *(*int32)(unsafe.Add(a, _consts[19]))
	if kP != 2 {
		goto cY
	}
	Fn4273(m, gN)
	a = m.M
	kQ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = gM
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if kR == kQ {
		goto ah
	}
	Fn8563(m)
	a = m.M
ah:
	m.G0 = bz + 16
cX:
	kS = *(*int32)(unsafe.Add(a, _consts[20]))
	if kL != kS {
		goto ck
	}
	Fn8570(m, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	gB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gB + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = -4294967297
	Fn9641(m, b+392, u)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+396))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gD != -1 {
		goto cS
	}
	if aA != 0 {
		goto cR
	}
	ei = 1
	goto t
bI:
	if 1073741823 < uint64(bL) {
		goto c0
	}
	kA = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[26])))
	if cA == kA {
		goto c1
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[26]))) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[27]))) = kC + -1
	Fn2197(m, cA)
	a = m.M
	cB = cA
c2:
	*(*int32)(unsafe.Add(a, uint32(cB+12))) = base.I32_wrap_i64(bL)
	gz = 8
	*(*int32)(unsafe.Add(a, uint32(cB+gz))) = gz
	I = cB
	goto l
c0:
	if uint64(bL) < 1152921504606846976 {
		goto c3
	}
	gA = 3
c4:
	ee = Fn1646(m, gA)
	a = m.M
	if ee != 0 {
		goto c5
	}
	I = 0
	goto l
c1:
	bV = Fn2372(m, 16)
	a = m.M
	if bV == 0 {
		kD = Fn4137(m)
		a = m.M
		I = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bV+4))) = 20189268
	gy = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < gy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = gy + 1
c6:
	Fn2197(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV+8))) = 1
	cB = bV
	goto c2
c5:
	e1 = bL
	ef = ee + 12
c7:
	*(*int32)(unsafe.Add(a, uint32(ef))) = base.I32_wrap_i64(e1) & 1073741823
	i4 = int64(uint64(e1) >> 30)
	if i4 != 0 {
		e1 = i4
		ef = ef + 4
		goto c7
	}
	I = ee
	goto l
c3:
	gA = 2
	goto c4
cW:
	kF = *(*int32)(unsafe.Add(a, uint32(u+4)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF+84)))
	gE = kG & 16777216
	if gE != 0 {
		bn = u
		goto ai
	}
	gF = Fn507(m, u)
	a = m.M
	if gF != 0 {
		bn = gF
		goto ai
	}
	dv = -1
	goto ag
ai:
	gG = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if 15 < uint32(gG) {
		goto c8
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = base.I64_extend_i32_s(kH * (1 - gG&3))
	gI = 0
c9:
	if gE != 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gK
	if gK != 0 {
		goto u
	}
	Fn2144(m, bn)
	a = m.M
u:
	nJ = *(*int64)(unsafe.Add(a, uint32(bW)+8))
	if gI != 0 {
		goto da
	}
	i5 = nJ
db:
	dv = i5
	goto ag
c8:
	gH = 8
	eg = 1
	kI = Fn1664(m, bn, bW+gH, gH, eg, eg, eg)
	a = m.M
	gI = int32(uint32(kI) >> 31)
	goto c9
da:
	i5 = -1
	goto db
cY:
	Fn11406(m, bz+4)
	a = m.M
	goto ah
dc:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	Fn8591(m, bX+4, gO, eh)
	a = m.M
	cE = Fn12722(m, 12)
	a = m.M
	if cE == 0 {
		goto dc
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = kV
	nN = *(*int64)(unsafe.Add(a, uint32(bX)+4))
	*(*int64)(unsafe.Add(a, uint32(cE))) = nN
	gP = 19578024
	gQ = cE
	goto cV
cH:
	if 1073741823 < uint64(bM) {
		goto dd
	}
	k0 = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[26])))
	if cH == k0 {
		goto de
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[26]))) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[27]))) = k2 + -1
	Fn2197(m, cH)
	a = m.M
	cI = cH
df:
	*(*int32)(unsafe.Add(a, uint32(cI+12))) = base.I32_wrap_i64(bM)
	gT = 8
	*(*int32)(unsafe.Add(a, uint32(cI+gT))) = gT
	J = cI
	goto o
dd:
	if uint64(bM) < 1152921504606846976 {
		goto dg
	}
	gU = 3
dh:
	ek = Fn1646(m, gU)
	a = m.M
	if ek != 0 {
		goto di
	}
	J = 0
	goto o
de:
	bY = Fn2372(m, 16)
	a = m.M
	if bY == 0 {
		k3 = Fn4137(m)
		a = m.M
		J = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = 20189268
	gS = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < gS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = gS + 1
dj:
	Fn2197(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY+8))) = 1
	cI = bY
	goto df
di:
	e2 = bM
	el = ek + 12
dk:
	*(*int32)(unsafe.Add(a, uint32(el))) = base.I32_wrap_i64(e2) & 1073741823
	i6 = int64(uint64(e2) >> 30)
	if i6 != 0 {
		e2 = i6
		el = el + 4
		goto dk
	}
	J = ek
	goto o
dg:
	gU = 2
	goto dh
cI:
	gV = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < gV {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = gV + 1
dl:
	gW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gW {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = gW + 1
dm:
	k7 = Fn1792(m, w, ej, J)
	a = m.M
	cJ = k7
	goto ad
cK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	cJ = -1
	goto ad
cM:
	bC = b + 352
	cL = Fn12722(m, 8)
	a = m.M
	if cL != 0 {
		goto dn
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn11406(m, bB+4)
	a = m.M
	goto ae
dn:
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cL))) = 19765396
	g2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bC)+28)) = uint8(g2)
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bC)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bC)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(g2)
	goto cP
cQ:
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n1
	cM = bZ
	cN = b0
	cO = b1
	cP = b2
	goto ac
ct:
	g9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < g9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = g9 + 1
do:
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ha + 1
dp:
	lr = Fn1792(m, x, ed, I)
	a = m.M
	b3 = lr
	goto Y
cv:
	Fn4147(m, 16960634, 2799)
	a = m.M
	b3 = -1
	goto Y
cx:
	bE = b + 352
	cR = Fn12722(m, 8)
	a = m.M
	if cR != 0 {
		goto dq
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn11406(m, bD+4)
	a = m.M
	goto Z
dq:
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(cR))) = 19765396
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(bE)+28)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = cR
	*(*int32)(unsafe.Add(a, uint32(bE)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(hg)
	goto cA
cB:
	lJ = 0
	lK = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(lJ < lK) {
		Fn8601(m, X)
		a = m.M
		goto e
	}
	hk = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hk {
		goto e
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hl
	if hl != 0 {
		goto e
	}
	Fn2144(m, X)
	a = m.M
	goto e
ab:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	hr = hq + ep<<3
	*(*int32)(unsafe.Add(a, uint32(hr)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(hr))) = hn
	hs = ep + 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hs
	aB = hs
	aC = hq
	aD = bt
	aE = bu
	aF = bv
	aG = bw
	aH = cS
	aI = bF
	aJ = X
	aK = aw
	aL = ax
	aM = ay
	aN = az
	goto b
cE:
	er = hp
	goto cF
cG:
	lS = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = er
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = lS
	m.G0 = bo + 16
	goto ab
cl:
	lX = 0
	lY = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(lX < lY) {
		Fn8601(m, bG)
		a = m.M
		goto d
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto d
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto d
	}
	Fn2144(m, bG)
	a = m.M
	goto d
cr:
	Fn8570(m, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn8566(m, bH+8)
	a = m.M
	goto cs
cb:
	if 1073741823 < uint64(bN) {
		goto dr
	}
	mb = 0
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[26])))
	if cY == mb {
		goto ds
	}
	mc = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[26]))) = mc
	md = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27]))) = md + -1
	Fn2197(m, cY)
	a = m.M
	cZ = cY
dt:
	*(*int32)(unsafe.Add(a, uint32(cZ+12))) = base.I32_wrap_i64(bN)
	hD = 8
	*(*int32)(unsafe.Add(a, uint32(cZ+hD))) = hD
	K = cZ
	goto n
dr:
	if uint64(bN) < 1152921504606846976 {
		goto du
	}
	hE = 3
dv:
	eu = Fn1646(m, hE)
	a = m.M
	if eu != 0 {
		goto dw
	}
	K = 0
	goto n
ds:
	b6 = Fn2372(m, 16)
	a = m.M
	if b6 == 0 {
		me = Fn4137(m)
		a = m.M
		K = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = 20189268
	hC = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < hC {
		goto dx
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = hC + 1
dx:
	Fn2197(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6+8))) = 1
	cZ = b6
	goto dt
dw:
	e3 = bN
	ev = eu + 12
dy:
	*(*int32)(unsafe.Add(a, uint32(ev))) = base.I32_wrap_i64(e3) & 1073741823
	i8 = int64(uint64(e3) >> 30)
	if i8 != 0 {
		e3 = i8
		ev = ev + 4
		goto dy
	}
	K = eu
	goto n
du:
	hE = 2
	goto dv
cc:
	hF = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hF {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hF + 1
dz:
	hG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hG {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = hG + 1
dA:
	mi = Fn1792(m, w, et, K)
	a = m.M
	b7 = mi
	goto T
ce:
	Fn4147(m, 16960634, 2799)
	a = m.M
	b7 = -1
	goto T
cg:
	bJ = b + 352
	c1 = Fn12722(m, 8)
	a = m.M
	if c1 != 0 {
		goto dB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn11406(m, bI+4)
	a = m.M
	goto U
dB:
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c1))) = 19765396
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ)+28)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bJ)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(hM)
	goto cj
b3:
	hT = cl
	goto b4
aD:
	h1 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < h1 {
		goto q
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = h2
	if h2 != 0 {
		goto q
	}
	Fn2144(m, dh)
	a = m.M
	goto q
aG:
	h7 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < h7 {
		goto r
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = h8
	if h8 != 0 {
		goto r
	}
	Fn2144(m, di)
	a = m.M
	goto r
aq:
	oA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oE
	dl = iy
	goto p
ar:
	iz = dk << 4
	if iz+dk == -25 {
		dl = eS
		goto p
	}
	Fn12726(m, iy-iz+-16)
	a = m.M
	dl = eS
	goto p
A:
	eU = eT
	eV = eQ
	goto B
as:
	dn = b + 160
	oF = *(*int64)(unsafe.Add(a, uint32(dn)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(dn)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(dn)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = oI
	mM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eU = iA
	eV = mM
	goto B
at:
	ca = 0
	mO = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(ca < mO) {
		Fn8601(m, x)
		a = m.M
		cb = ca
		goto g
	}
	iD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iD {
		cb = ca
		goto g
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iE
	if iE != 0 {
		cb = ca
		goto g
	}
	Fn2144(m, x)
	a = m.M
	cb = ca
	goto g
au:
	iG = base.I32_wrap_i64(e5)
	e6 = int64(uint64(e5) >> 32)
	if e6 == 0 {
		goto dC
	}
	eW = iG
	iH = base.I32_wrap_i64(e6)
dD:
	do = *(*int32)(unsafe.Add(a, uint32(eW)))
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if mP < mQ {
		goto dE
	}
	Fn8601(m, do)
	a = m.M
v:
	iK = iH + -1
	if iK != 0 {
		eW = eW + 8
		iH = iK
		goto dD
	}
dC:
	if iF != 0 {
		Fn12726(m, iG)
		a = m.M
	}
	iL = -1
	jb = e6
	goto av
dE:
	iI = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < iI {
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = iJ
	if iJ != 0 {
		goto v
	}
	Fn2144(m, do)
	a = m.M
	goto v
aw:
	cc = 0
	mS = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(cc < mS) {
		Fn8601(m, w)
		a = m.M
		cd = cc
		goto h
	}
	iM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iM {
		cd = cc
		goto h
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iN
	if iN != 0 {
		cd = cc
		goto h
	}
	Fn2144(m, w)
	a = m.M
	cd = cc
	goto h
ay:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn11121(m, 144, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var oI, b, oJ, gH, gI, oK, dY, oL, oM, oN, gJ, bm, oO, dZ, d0, bn int32
	var d1, bo, d2, gK, d3, gL, oP, d4, gM, gN, cc, cd, oQ, oR, gO, al int32
	var gP, gQ, gR, gS, gT, d5, gU, oS, gV, oT, q, gW, aH, gX, gY, oU int32
	var k, d6, oV, oW, gZ, oX, d7, oY, ce, g0, cf, g1, d8, d9, ea, eb int32
	var g2, ec, am, g3, g4, w, x, ac, G, an, i, oZ, j, o0, ed, o1 int32
	var o2, g5, g6, ee, o3, cg, g7, ch, g8, ef, eg, eh, g9, o4, o5, ha int32
	var hb, o6, o7, hc, ei, o8, l, c, o9, pa, hd, he, ci, pb, hf, hg int32
	var cj, ej, hh, ek, ck, y, cl, pc, bv, pd, pe, pf, el, cm, pg, aI int32
	var em, hi, ph, hj, en, pi, pj, pk, pl, pm, eo, bw, hk, hl, hm, hn int32
	var ho, ep, pn, aJ, eq, hp, po, hq, er, pp, pq, pr, ps, pt, hr, cn int32
	var hs, pu, co, pv, aK, es, ht, pw, hu, et, px, py, pz, pA, hv, eu int32
	var cp, hw, bx, hx, pB, by, ev, hy, hz, hA, ew, ex, hB, hC, hD, hE int32
	var hF, ey, hG, hH, hI, aL, hJ, pC, pD, cq, pE, pF, hK, hL, hM, pG int32
	var cr, pH, pI, ez, H, hN, hO, pJ, pK, pL, eA, eB, eC, eD, eE, cs int32
	var hP, eF, pM, aM, hQ, hR, pN, pO, ct, pP, pQ, hS, hT, hU, pR, pS int32
	var ad, r, bp, eG, f, eH, hV, hW, pT, pU, hX, hY, hZ, h0, h1, h2 int32
	var bz, eI, h3, h4, h5, eJ, eK, h6, h7, h8, h9, cu, ia, eL, eM, ib int32
	var ic, id, ie, cv, ao, bA, pV, bq, pW, cw, pX, pY, pZ, cx, ig, ih int32
	var ii, ij, p0, p1, p2, p3, p4, ik, il, p5, cy, p6, p7, eN, I, im int32
	var in, io, ip, iq, ir, aN, eO, is, p8, bB, p9, cz, qa, aO, eP, it int32
	var eQ, iu, qb, iv, eR, eS, qc, qd, qe, qf, qg, qh, eT, eU, iw, eV int32
	var eW, ix, iy, iz, iA, iB, iC, eX, qi, aP, eY, iD, qj, iE, eZ, qk int32
	var ql, qm, qn, qo, iF, cA, iG, cB, iH, iI, iJ, e0, cC, iK, iL, iM int32
	var aQ, iN, qp, qq, cD, qr, qs, iO, iP, iQ, qt, qu, bC, bD, qv, qw int32
	var iR, iS, aR, aS, aT, aU, qx, qy, iT, iU, ap, aq, ar, as, iV, iW int32
	var iX, iY, J, K, L, iZ, i0, i1, i2, i3, i4, i5, i6, at, i7, qz int32
	var z, cE, au, cF, qA, qB, qC, ae, i8, i9, qD, bE, qE, e1, cG, ja int32
	var jb, jc, qF, qG, cH, cI, qH, qI, jd, av, je, jf, jg, jh, ji, e2 int32
	var jj, qJ, jk, qK, s, cJ, jl, e3, jm, e4, aw, A, B, N, qL, d int32
	var e5, n, qM, qN, qO, qP, qQ, qR, jn, jo, cK, qS, jp, jq, cL, e6 int32
	var jr, cM, C, cN, qT, bF, qU, qV, qW, e7, cO, qX, aV, e8, js, qY int32
	var jt, e9, qZ, q0, q1, q2, q3, fa, bG, ju, jv, jw, jx, jy, fb, q4 int32
	var aW, fc, jz, q5, jA, fd, q6, q7, q8, q9, ra, jB, cP, jC, rb, cQ int32
	var rc, aX, fe, jD, rd, jE, ff, re, rf, rg, rh, ri, cR, jF, bH, jG int32
	var rj, bI, fg, jH, jI, jJ, fh, fi, jK, jL, jM, jN, jO, fj, jP, jQ int32
	var jR, aY, jS, rk, rl, cS, rm, rn, jT, jU, jV, ro, cT, rp, rq, fk int32
	var O, jW, jX, rr, rs, rt, fl, fm, fn, fo, cU, jY, fp, ru, aZ, jZ int32
	var j0, rv, rw, cV, rx, ry, j1, j2, j3, rz, rA, af, t, g, fq, j4 int32
	var fr, j5, j6, rB, rC, j7, j8, j9, ka, kb, kc, bJ, fs, kd, ke, kf int32
	var ft, fu, kg, kh, ki, kj, kk, kl, rD, km, kn, ko, kp, cW, ax, bK int32
	var rE, br, rF, cX, rG, rH, rI, cY, kq, kr, ks, kt, rJ, rK, rL, rM int32
	var rN, ku, kv, rO, cZ, rP, rQ, fv, P, kw, kx, ky, kz, kA, kB, a0 int32
	var fw, kC, rR, bL, rS, c0, rT, a1, fx, kD, fy, kE, rU, kF, fz, fA int32
	var rV, rW, rX, rY, rZ, r0, fB, fC, kG, fD, fE, kH, kI, kJ, kK, kL int32
	var kM, fF, r1, a2, fG, kN, r2, kO, fH, r3, r4, r5, r6, r7, kP, c1 int32
	var kQ, c2, kR, kS, kT, kU, c3, kV, kW, kX, a3, kY, r8, r9, c4, sa int32
	var sb, kZ, k0, k1, sc, sd, bM, bN, se, sf, k2, k3, a4, a5, a6, sg int32
	var sh, k4, k5, ay, az, aA, k6, k7, k8, k9, Q, R, S, la, lb, lc int32
	var ld, le, lf, lg, c5, c6, c7, bO, fI, lh, li, lj, fJ, fK, lk, ll int32
	var lm, ln, c8, c9, da, fL, lo, lp, lq, a7, lr, si, sj, db, sk, sl int32
	var ls, lt, lu, sm, lv, lw, bP, bQ, bR, sn, so, fM, sp, sq, lx, dc int32
	var ly, sr, ss, st, bs, lz, lA, su, sv, sw, sx, dd, lB, sy, lC, o int32
	var sz, bt, de, lD, lE, fN, sA, sB, sC, lF, lG, lH, lI, sD, sE, fO int32
	var lJ, lK, df, lL, lM, sF, sG, dg, dh, sH, sI, lN, aB, lO, lP, lQ int32
	var lR, lS, fP, lT, sJ, lU, sK, u, bS, lV, fQ, lW, fR, aC, D, E int32
	var T, sL, e, fS, p, sM, sN, sO, sP, sQ, sR, lX, lY, di, sS, lZ int32
	var l4, dj, fT, l5, dk, F, dl, sT, bT, sU, sV, sW, fU, dm, sX, a8 int32
	var fV, l6, sY, l7, fW, sZ, s0, s1, s2, s3, fX, bU, l8, l9, ma, mb int32
	var mc, fY, s4, a9, fZ, md, s5, me, f0, s6, s7, s8, s9, ta, mf, dn int32
	var mg, tb, do, tc, ba, f1, mh, td, mi, f2, te, tf, tg, th, ti, dp int32
	var mj, bV, mk, tj, bW, f3, ml, mm, mn, f4, f5, mo, mp, mq, mr, ms int32
	var f6, mt, mu, mv, bb, mw, tk, tl, dq, tm, tn, mx, my, mz, to, dr int32
	var tp, tq, f7, U, mA, mB, tr, ts, tt, f8, f9, ga, gb, ds, mC, gc int32
	var tu, bc, mD, mE, tv, tw, dt, tx, ty, mF, mG, mH, tz, tA, ag, v int32
	var h, gd, mI, ge, mJ, mK, tB, tC, mL, mM, mN, mO, mP, mQ, bX, gf int32
	var mR, mS, mT, gg, gh, mU, mV, mW, mX, mY, mZ, tD, m0, m1, m2, m3 int32
	var du, aD, bY, tE, bu, tF, dv, tG, tH, tI, dw, m4, m5, m6, m7, tJ int32
	var tK, tL, tM, tN, m8, m9, tO, dx, tP, tQ, gi, V, na, nb, nc, nd int32
	var ne, nf, bd, gj, ng, tR, bZ, tS, dy, tT, be, gk, nh, gl, ni, tU int32
	var nj, gm, gn, tV, tW, tX, tY, tZ, t0, gp, gq, nk, gr, gs, nl, nm int32
	var nn, no, np, nq, gt, t1, bf, gu, nr, t2, ns, gv, t3, t4, t5, t6 int32
	var t7, nt, dz, nu, dA, nv, nw, nx, ny, dB, nz, nA, nB, bg, nC, t8 int32
	var t9, dC, ua, ub, nD, nE, nF, uc, ud, b0, b1, ue, uf, nG, nH, bh int32
	var bi, bj, ug, uh, nI, nJ, aE, aF, aG, nK, nL, nM, nN, W, X, Y int32
	var nO, nP, nQ, nR, nS, nT, nU, dD, dE, dF, b2, gw, nV, nW, nX, gx int32
	var gy, nY, nZ, n0, n1, dG, dH, dI, gz, n2, n3, n4, bk, n5, ui, uj int32
	var dJ, uk, ul, n6, n7, n8, um, n9, oa, b3, b4, b5, un, dK, dL, dM int32
	var b6, gA, ob, oc, od, gB, gC, oe, of, og, oh, dN, dO, dP, gD, oi int32
	var oj, ok, bl, ol, uo, up, dQ, uq, ur, om, on, oo, us, op, oq, ah int32
	var ai, aj, ut, uu, gE, or, os, dR, ot, ou int32
	var uv, uw, ux, uy, uz, ov, ow, ox, uA, uB, uC, uD, uE, uF, uG, uH int64
	var uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX int64
	var uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, gF, vb, vc int64
	var vd, ve, oy, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, b7, Z, vp int64
	var gG, vq, vr, oz, oA, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, oB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR int64
	var vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, oC, v3, v4, v5, v6 int64
	var v7, v8, v9, wa, wb, wc, b8, aa, dS, dT, b9, wd, we, wf, wg, wh int64
	var wi, wj, wk, wl, oD, wm, wn, oE, oF, wo, wp, wq, wr, ws, wt, wu int64
	var wv, ww, wx, oG, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ int64
	var wK, wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, oH int64
	var wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, ca, ab, dU, dV, cb, w9 int64
	var xa, dW, dX, ak, xb, xc int64
	_, _, _, _, _, _, _, _, _ = pd, pH, p6, qU, rp, rP, sU, tp, tP
	oI = m.G0
	b = oI - 608
	m.G0 = b
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if gH == 2 {
		goto bG
	}
	gI = gH
bH:
	if gI&1 != 0 {
		goto bI
	}
	Fn10331(m, b+488, l2)
	a = m.M
bJ:
	uv = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = uv
	oK = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = oK
	dY = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if dY == -1 {
		goto bK
	}
	uw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uy
	oL = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = oL
	uz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uz
	*(*int32)(unsafe.Add(a, uint32(l0))) = dY
a:
	m.G0 = b + 608
	return
bI:
	Fn10332(m, b+488, l2)
	a = m.M
	goto bJ
bG:
	gI = oJ
	goto bH
bK:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ov
	oM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	gJ = 8
	bm = oN + gJ
	oO = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dZ = oO + gJ
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(ov) {
	default:
	case 1:
		goto bL
	case 2:
		goto bM
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741824 <= gL {
		d4 = d3
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = gL + 1
	oP = *(*int32)(unsafe.Add(a, uint32(gK)))
	d4 = oP
bN:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	gN = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gN
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[15])))
	if cd == gM {
		goto bO
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[15]))) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[16]))) = oR + -1
	Fn2197(m, cd)
	a = m.M
	al = cd
bP:
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[0]))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+3836)))
	gS = gR + 4
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	d5 = al + -8
	*(*int32)(unsafe.Add(a, uint32(gT))) = d5
	gU = al + -4
	oS = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gT | oS&3
	*(*int32)(unsafe.Add(a, uint32(al+28))) = gP
	*(*int32)(unsafe.Add(a, uint32(al+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(al+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(al+8))) = gP
	gV = gQ + 3824
	oT = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = oT + 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gR
	*(*int32)(unsafe.Add(a, uint32(gS))) = d5
	q = al
bQ:
	if q == 0 {
		goto bR
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 34359738368
	aH = b + 120
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	gY = b + 48
	oU = m.G0
	k = oU - 32
	m.G0 = k
	ow = *(*int64)(unsafe.Add(a, uint32(gY)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ox
	d6 = base.I32_wrap_i64(ox)
	oV = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if base.I32_wrap_i64(ow) != oV {
		goto bS
	}
	oW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if oW == -1 {
		goto bT
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = gZ
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = gZ
	oX = Fn1786(m, d6, k+8|4, k+24, k+28)
	a = m.M
	if oX != 0 {
		goto bU
	}
	d8 = d6
	d9 = -2
	ea = gW
Y:
	uA = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(aH)+48)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(aH)+40)) = uB
	*(*int32)(unsafe.Add(a, uint32(aH)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aH)+60)) = uint8(gX)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(aH))) = d9
	m.G0 = k + 32
	uC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = uJ
	eb = b + 344 | 4
	g2 = b + 404
	ec = b + 276
	am = b + 544
	g3 = 8
	g4 = 0
	w = g3
	x = g4
	ac = g3
	G = g4
l:
	an = b + 248
	i = b + 184
	oZ = m.G0
	j = oZ - 48
	m.G0 = j
	o0 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(i)+40))
	o1 = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if o0 != o1 {
		goto bV
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if o2 == -1 {
		goto bW
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = g5
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = g5
	g6 = Fn1786(m, ed, b+228, j+40, j+44)
	a = m.M
	if g6 != 0 {
		goto bX
	}
	ef = ed
	eg = -2
	eh = 0
Z:
	uK = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = eh
	g9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	*(*int64)(unsafe.Add(a, uint32(j))) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(i)+28))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = uN
	o4 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = o4
	if g9 == -2 {
		goto bY
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(an)+44)) = o5
	uO = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+36)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+28)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+20)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = uR
	ha = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(an))) = ha
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ha + 1
	hb = 0
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+60)))
	o7 = base.B2i32(g6 == hb) & base.B2i32(o6 != hb)
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(o7)
	hc = g9
bZ:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = hc
	m.G0 = j + 48
	ei = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if ei == -2 {
		goto b0
	}
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(o8)
	l = *(*int32)(unsafe.Add(a, uint32(b)+264))
	c = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ei == -1 {
		goto b1
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+268))
	o9 = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o9
	uT = *(*int64)(unsafe.Add(a, uint32(ec)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = uU
	dK = ei
	dL = c
	dM = l
	dW = uS
P:
	b6 = b + 184
	gA = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	ob = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < ob {
		goto aa
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oc
	if oc != 0 {
		goto aa
	}
	Fn2144(m, gA)
	a = m.M
aa:
	od = *(*int32)(unsafe.Add(a, uint32(b6)))
	if od == -2 {
		goto p
	}
	if od != -1 {
		goto b2
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < oe {
		goto ab
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = of
	if of != 0 {
		goto ab
	}
	Fn2144(m, gC)
	a = m.M
ab:
	og = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < og {
		goto p
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = oh
	if oh != 0 {
		goto p
	}
	Fn2144(m, gB)
	a = m.M
b3:
	dN = dK
	dO = dL
	dP = dM
	dX = dW
b4:
	gD = b + 104
	oi = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	if oj == 0 {
		goto b5
	}
	ok = oj
	bl = oi
b6:
	Fn9357(m, bl+16)
	a = m.M
	ol = bl + 56
	uo = *(*int32)(unsafe.Add(a, uint32(ol)))
	if uo == -1 {
		goto b7
	}
	Fn9358(m, ol)
	a = m.M
b7:
	up = *(*int32)(unsafe.Add(a, uint32(bl)))
	if up != -1 {
		goto b8
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	uq = 0
	ur = *(*int32)(unsafe.Add(a, _consts[9]))
	if uq < ur {
		goto b9
	}
	Fn8601(m, dQ)
	a = m.M
q:
	oo = ok + -1
	if oo != 0 {
		ok = oo
		bl = bl + 72
		goto b6
	}
b5:
	us = *(*int32)(unsafe.Add(a, uint32(gD)))
	if us == 0 {
		goto ca
	}
	Fn12725(m, oi)
	a = m.M
ca:
	op = *(*int32)(unsafe.Add(a, uint32(q)))
	if op <= 1073741823 {
		goto cb
	}
	ah = dN
	ai = dO
	aj = dP
	ak = dX
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	xb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = xc
	ut = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(uu) < 2 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	or = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < or {
		goto ac
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = os
	if os != 0 {
		goto ac
	}
	Fn2144(m, gE)
	a = m.M
ac:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dR == 0 {
		goto a
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ot {
		goto a
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = ou
	if ou != 0 {
		goto a
	}
	Fn2144(m, dR)
	a = m.M
	goto a
m:
	w9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = xa
	un = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = un
	ah = b3
	ai = b4
	aj = b5
	ak = cb
	goto b
ad:
	gz = b + 68
	n2 = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	n3 = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	if n3 == 0 {
		goto cc
	}
	n4 = n3
	bk = n2
cd:
	Fn9357(m, bk+16)
	a = m.M
	n5 = bk + 56
	ui = *(*int32)(unsafe.Add(a, uint32(n5)))
	if ui == -1 {
		goto ce
	}
	Fn9358(m, n5)
	a = m.M
ce:
	uj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uj != -1 {
		goto cf
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	uk = 0
	ul = *(*int32)(unsafe.Add(a, _consts[9]))
	if uk < ul {
		goto cg
	}
	Fn8601(m, dJ)
	a = m.M
r:
	n8 = n4 + -1
	if n8 != 0 {
		n4 = n8
		bk = bk + 72
		goto cd
	}
cc:
	um = *(*int32)(unsafe.Add(a, uint32(gz)))
	if um == 0 {
		goto ch
	}
	Fn12725(m, n2)
	a = m.M
ch:
	n9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if n9 <= 1073741823 {
		goto ci
	}
	b3 = dG
	b4 = dH
	b5 = dI
	cb = dV
	goto m
s:
	b2 = b + 184
	gw = *(*int32)(unsafe.Add(a, uint32(b2)+40))
	nV = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < nV {
		goto ae
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = nW
	if nW != 0 {
		goto ae
	}
	Fn2144(m, gw)
	a = m.M
ae:
	nX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if nX == -2 {
		goto t
	}
	if nX != -1 {
		goto cj
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < nY {
		goto af
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = nZ
	if nZ != 0 {
		goto af
	}
	Fn2144(m, gy)
	a = m.M
af:
	n0 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < n0 {
		goto t
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = n1
	if n1 != 0 {
		goto t
	}
	Fn2144(m, gx)
	a = m.M
ck:
	dG = dD
	dH = dE
	dI = dF
	dV = dU
	goto ad
cl:
	Fn8570(m, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	sF = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	sG = 0
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[15])))
	if dh == sG {
		goto cn
	}
	sH = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[15]))) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[16]))) = sI + -1
	Fn2197(m, dh)
	a = m.M
	aB = dh
co:
	lO = 0
	lP = *(*int32)(unsafe.Add(a, _consts[0]))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP+3836)))
	lR = lQ + 4
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	fP = aB + -8
	*(*int32)(unsafe.Add(a, uint32(lS))) = fP
	lT = aB + -4
	sJ = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lS | sJ&3
	*(*int32)(unsafe.Add(a, uint32(aB+28))) = lO
	*(*int32)(unsafe.Add(a, uint32(aB+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(aB+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = lO
	lU = lP + 3824
	sK = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = sK + 1
	*(*int32)(unsafe.Add(a, uint32(fP))) = lQ
	*(*int32)(unsafe.Add(a, uint32(lR))) = fP
	u = aB
cp:
	if u == 0 {
		goto cq
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 34359738368
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = sF
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fM
	Fn10351(m, b+120, b+488)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bS
	oE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oF
	wo = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = wo
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oF
	wp = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wr
	ws = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wt
	fQ = b + 344 | 4
	lW = b + 404
	fR = b + 204
	aC = b + 544
	D = 8
	E = bS
	T = bS
n:
	Fn10351(m, b+488, b+224)
	a = m.M
	wu = *(*int64)(unsafe.Add(a, uint32(fR)+8))
	wv = *(*int64)(unsafe.Add(a, uint32(fR)))
	ww = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ww
	sL = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	wx = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = wx
	oG = *(*int64)(unsafe.Add(a, uint32(b)+196))
	wy = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = wy
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wu
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = sL
	e = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	wz = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = wz
	p = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = wA
	if fS == -2 {
		goto cr
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sM
	wB = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = wC
	sN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(sN)
	sO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = sO + 1
	if fS == -1 {
		goto cs
	}
	sP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sP
	wD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wE
	dD = fS
	dE = e
	dF = p
	dU = oG
	goto s
ag:
	sD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sD
	wm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = wn
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lG
	*(*int32)(unsafe.Add(a, uint32(l0))) = lH
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = oD<<32 | base.I64_extend_i32_u(lI)
	sE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(sE) < 2 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lJ = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < lJ {
		goto ah
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = lK
	if lK != 0 {
		goto ah
	}
	Fn2144(m, fO)
	a = m.M
ah:
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if df == 0 {
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lL {
		goto a
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lM
	if lM != 0 {
		goto a
	}
	Fn2144(m, df)
	a = m.M
	goto a
bM:
	so = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fM = Fn2185(m, so)
	a = m.M
	if fM != 0 {
		goto cm
	}
	sp = 0
	sq = *(*int32)(unsafe.Add(a, _consts[18]))
	lx = sq + 88
	dc = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = sp
	if dc == 0 {
		goto ct
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	sr = *(*int32)(unsafe.Add(a, _consts[19]))
	if sr == 2 {
		goto cu
	}
	ss = 0
	st = m.G0
	bs = st - 16
	m.G0 = bs
	lz = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = ss
	lA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = lA
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = lz
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = b + 607
	su = *(*int32)(unsafe.Add(a, _consts[19]))
	if su != 2 {
		goto cv
	}
	Fn4273(m, lA)
	a = m.M
	sv = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = lz
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if sw == sv {
		goto ai
	}
	Fn8563(m)
	a = m.M
ai:
	m.G0 = bs + 16
cu:
	sx = *(*int32)(unsafe.Add(a, _consts[20]))
	if ly == sx {
		goto cl
	}
	dd = b + 568
	lB = 0
	sy = m.G0
	lC = 48
	o = sy - lC
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = dc
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(lB)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(lB)
	sz = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(sz)
	Fn11411(m, o+36, o+47)
	a = m.M
	wf = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(dd)+24)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(dd))) = wi
	m.G0 = o + lC
	lE = ly
cw:
	fN = b + 580
	wj = *(*int64)(unsafe.Add(a, uint32(fN)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(fN)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = wk
	sA = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sA
	wl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+576)))
	sB = *(*int32)(unsafe.Add(a, uint32(b)+572))
	sC = *(*int32)(unsafe.Add(a, uint32(b)+568))
	lF = sC
	lG = lE
	lH = 1
	lI = sB
	oD = wl
	goto ag
bL:
	at = b + 488
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qz = m.G0
	z = qz - 64
	m.G0 = z
	cE = *(*int32)(unsafe.Add(a, uint32(i7)))
	au = Fn584(m, cE)
	a = m.M
	if au != 0 {
		goto cx
	}
	cF = Fn4125(m)
	a = m.M
	if cF == 0 {
		goto cy
	}
	qA = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	qB = *(*int32)(unsafe.Add(a, _consts[19]))
	if qB == 2 {
		goto cz
	}
	Fn8564(m, z+63)
	a = m.M
cz:
	qC = *(*int32)(unsafe.Add(a, _consts[20]))
	if qA == qC {
		goto cA
	}
	Fn8565(m, z+16, cF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 1
cB:
	Fn10400(m, z+48, z+16)
	a = m.M
	ae = Fn12722(m, 72)
	a = m.M
	if ae == 0 {
		goto cC
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i8 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = i8 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = -2147483608
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cE
	i9 = -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i9
	vp = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(ae)+20)) = vp
	qD = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(ae)+28)) = qD
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = i9
	*(*int32)(unsafe.Add(a, uint32(ae)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967296
cE:
	m.G0 = z + 64
	gG = *(*int64)(unsafe.Add(a, uint32(b)+500))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+496))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+492))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if jc == -1 {
		goto cF
	}
	qF = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qF
	vq = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vr
	lF = ja
	lG = jb
	lH = jc
	lI = base.I32_wrap_i64(gG)
	oD = int64(uint64(gG) >> 32)
	goto ag
bR:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	gO = Fn4220(m, 20190240)
	a = m.M
	if gO != 0 {
		al = gO
		goto bP
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto bQ
bT:
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	d7 = -1
	oY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = oY + d7
	ce = *(*int32)(unsafe.Add(a, uint32(k)+24))
	g0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = g0 + 1
cG:
	cf = *(*int32)(unsafe.Add(a, uint32(k)+28))
	g1 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < g1 {
		d8 = cf
		d9 = d7
		ea = ce
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = g1 + 1
	d8 = cf
	d9 = d7
	ea = ce
	goto Y
bW:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ee = -1
	o3 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = o3 + ee
	cg = *(*int32)(unsafe.Add(a, uint32(j)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = g7 + 1
cH:
	ch = *(*int32)(unsafe.Add(a, uint32(j)+44))
	g8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g8 {
		ef = ch
		eg = ee
		eh = cg
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = g8 + 1
	ef = ch
	eg = ee
	eh = cg
	goto Z
bY:
	hc = -2
	goto bZ
aj:
	Fn2144(m, c)
	a = m.M
	w = i3
	x = i4
	ac = i5
	G = i6
	goto l
c:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iZ {
		goto ak
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i0
	if i0 != 0 {
		goto ak
	}
	Fn2144(m, l)
	a = m.M
ak:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i1 {
		dK = J
		dL = K
		dM = L
		dW = Z
		goto P
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i2
	if i2 != 0 {
		dK = J
		dL = K
		dM = L
		dW = Z
		goto P
	}
	Fn2144(m, c)
	a = m.M
	dK = J
	dL = K
	dM = L
	dW = Z
	goto P
f:
	iV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iV {
		goto al
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iW
	if iW != 0 {
		goto al
	}
	Fn2144(m, l)
	a = m.M
al:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		w = ap
		x = aq
		ac = ar
		G = as
		goto l
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iY
	if iY != 0 {
		w = ap
		x = aq
		ac = ar
		G = as
		goto l
	}
	i3 = ap
	i4 = aq
	i5 = ar
	i6 = as
	goto aj
am:
	switch aN {
	case 0:
		goto cI
	default:
	case 2:
		goto cJ
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vo
	qu = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qu
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+356))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if f == 0 {
		J = aN
		K = bD
		L = bC
		Z = b7
		goto c
	}
	qv = 0
	qw = *(*int32)(unsafe.Add(a, _consts[9]))
	if qv < qw {
		goto cK
	}
	Fn8601(m, f)
	a = m.M
	J = aN
	K = bD
	L = bC
	Z = b7
	goto c
an:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if f == 0 {
		goto cL
	}
	bA = b + 488
	pV = m.G0
	bq = pV - 48
	m.G0 = bq
	pW = Fn1807(m, q, f, ao)
	a = m.M
	if -1 < pW {
		oy = 0
		goto cM
	}
	cw = Fn4125(m)
	a = m.M
	if cw == 0 {
		goto cN
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	pY = *(*int32)(unsafe.Add(a, _consts[19]))
	if pY == 2 {
		goto cO
	}
	Fn8564(m, bq+47)
	a = m.M
cO:
	pZ = *(*int32)(unsafe.Add(a, _consts[20]))
	if pX == pZ {
		goto cP
	}
	Fn8565(m, bq+8, cw)
	a = m.M
cQ:
	cx = bq + 8
	vb = *(*int64)(unsafe.Add(a, uint32(cx)+24))
	*(*int64)(unsafe.Add(a, uint32(bA)+32)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(cx)))
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = ve
	oy = 1
cM:
	*(*int64)(unsafe.Add(a, uint32(bA))) = oy
	ig = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ig {
		goto ao
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ih
	if ih != 0 {
		goto ao
	}
	Fn2144(m, ao)
	a = m.M
ao:
	ii = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ii {
		goto ap
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ij
	if ij != 0 {
		goto ap
	}
	Fn2144(m, f)
	a = m.M
ap:
	m.G0 = bq + 48
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if p0 == 0 {
		goto cR
	}
	vf = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vg
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p1
	vh = *(*int64)(unsafe.Add(a, uint32(b)+500))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	J = 1
	K = eH
	L = p2
	Z = vh
	goto c
cS:
	Fn10267(m, b+344, bm, b+68, l3)
	a = m.M
	id = 0
	ie = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if ie != -1 {
		aN = ie
		eO = id
		goto am
	}
	cv = id
	goto an
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = base.I64_extend_i32_u(ia)
	eM = 0
	ib = *(*int32)(unsafe.Add(a, uint32(q)))
	if ib <= 1073741823 {
		goto cT
	}
	ah = eM
	ai = eL
	aj = cu
	ak = gF
	goto b
ar:
	eH = pa & 1
	if eH != 0 {
		goto cU
	}
	hV = 0
cV:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(hV)
	if d0&1 != 0 {
		goto cW
	}
	Fn10267(m, b+344, bm, b+68, l3)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if hW == -1 {
		cv = eG
		goto an
	}
	aN = hW
	eO = eG
	goto am
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eE
	cs = b + 80
	hP = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	pM = base.I32_div_u_s(hP-eF, int32(72))
	if hP == eF {
		goto cX
	}
	aM = eF
	hQ = pM
cY:
	Fn9357(m, aM+16)
	a = m.M
	hR = aM + 56
	pN = *(*int32)(unsafe.Add(a, uint32(hR)))
	if pN == -1 {
		goto cZ
	}
	Fn9358(m, hR)
	a = m.M
cZ:
	pO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if pO != -1 {
		goto c0
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	pP = 0
	pQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if pP < pQ {
		goto c1
	}
	Fn8601(m, ct)
	a = m.M
u:
	hU = hQ + -1
	if hU != 0 {
		aM = aM + 72
		hQ = hU
		goto cY
	}
cX:
	pR = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if pR == 0 {
		goto c2
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn12725(m, pS)
	a = m.M
c2:
	ad = eA
	r = eB
	bp = eC
	eG = eD
	f = 0
	goto ar
c3:
	eA = ej
	eB = hh
	eC = ek
	eD = ck
	eE = y + 72
	goto Q
c4:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn9637(m, b+304)
	a = m.M
	ap = w
	aq = x
	ar = ac
	as = G
	goto f
da:
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u9
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pJ
	va = *(*int64)(unsafe.Add(a, uint32(b)+316))
	pK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	pL = *(*int32)(unsafe.Add(a, uint32(b)+308))
	J = hd
	K = pL
	L = pK
	Z = va
	goto c
b0:
	by = b + 184
	ev = *(*int32)(unsafe.Add(a, uint32(by)+40))
	hy = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < hy {
		goto as
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = hz
	if hz != 0 {
		goto as
	}
	Fn2144(m, ev)
	a = m.M
as:
	hA = *(*int32)(unsafe.Add(a, uint32(by)))
	if hA == -2 {
		goto v
	}
	if hA != -1 {
		goto db
	}
	ew = *(*int32)(unsafe.Add(a, uint32(by)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(by)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hB {
		goto at
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = hC
	if hC != 0 {
		goto at
	}
	Fn2144(m, ex)
	a = m.M
at:
	hD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hD {
		goto v
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = hE
	if hE != 0 {
		goto v
	}
	Fn2144(m, ew)
	a = m.M
dc:
	if x != 0 {
		cu = w
		ia = x
		goto aq
	}
	if d2 == 0 {
		goto dd
	}
	hF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(hF) < uint32(bo) {
		goto de
	}
dd:
	ey = b + 104
	hG = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hH == 0 {
		goto df
	}
	hI = hH
	aL = hG
dg:
	Fn9357(m, aL+16)
	a = m.M
	hJ = aL + 56
	pC = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if pC == -1 {
		goto dh
	}
	Fn9358(m, hJ)
	a = m.M
dh:
	pD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if pD != -1 {
		goto di
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	pE = 0
	pF = *(*int32)(unsafe.Add(a, _consts[9]))
	if pE < pF {
		goto dj
	}
	Fn8601(m, cq)
	a = m.M
w:
	hM = hI + -1
	if hM != 0 {
		hI = hM
		aL = aL + 72
		goto dg
	}
df:
	pG = *(*int32)(unsafe.Add(a, uint32(ey)))
	if pG == 0 {
		goto dk
	}
	Fn12725(m, hG)
	a = m.M
dk:
	ah = -1
	ai = q
	aj = w
	ak = 0
	goto b
b1:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	Fn10267(m, b+304, dZ, b+300, l3)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch hd + 1 {
	case 0:
	case 1:
		goto dl
	default:
		goto da
	case 3:
		goto c9
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ad = w
	r = x
	bp = ac
	eG = G
	f = pB
	goto ar
dl:
	he = *(*int32)(unsafe.Add(a, uint32(b)+316))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+312))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = pb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	hf = he * 72
	hg = ci + hf
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hg
	if he == 0 {
		eA = w
		eB = x
		eC = ac
		eD = G
		eE = ci
		goto Q
	}
	cj = 0
	ej = w
	hh = x
	ek = ac
	ck = G
dm:
	y = ci + cj
	cl = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if cl == -2 {
		goto c3
	}
	uV = *(*int64)(unsafe.Add(a, uint32(y+60)))
	*(*int64)(unsafe.Add(a, uint32(g2))) = uV
	pc = *(*int32)(unsafe.Add(a, uint32(y+68)))
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = pc
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cl
	uW = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u2
	bv = Fn12723(m, 5)
	a = m.M
	if bv == 0 {
		goto c8
	}
	pd = 0
	pe = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(pe)
	pf = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bv))) = pf
	if cl == -1 {
		goto dn
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if el != cl {
		goto au
	}
	cm = b + 400
	pg = m.G0
	aI = pg - 16
	m.G0 = aI
	em = 4
	hi = *(*int32)(unsafe.Add(a, uint32(cm)))
	ph = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hj = hi << 1
	if uint32(em) < uint32(hj) {
		goto do
	}
	en = em
dp:
	Fn8635(m, aI+em, hi, ph, en, 8, 16)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if pi != 1 {
		goto dq
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	pk = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn8633(m, pj, pk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	eA = eu
	eB = bx
	eC = cp
	eD = bx
	eE = hg
	goto Q
av:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hk
	base.MemoryCopy(m, b+488, b+344, int32(72))
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hl + 1
ds:
	Fn9690(m, b+416, c)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto aw
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto aw
	}
	Fn2144(m, c)
	a = m.M
aw:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if ho == -1 {
		goto dt
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if ep != ho {
		goto ax
	}
	pn = m.G0
	aJ = pn - 16
	m.G0 = aJ
	eq = 4
	hp = *(*int32)(unsafe.Add(a, uint32(am)))
	po = *(*int32)(unsafe.Add(a, uint32(am)+4))
	hq = hp << 1
	if uint32(eq) < uint32(hq) {
		goto du
	}
	er = eq
dv:
	Fn8635(m, aJ+eq, hp, po, er, 8, 16)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if pp != 1 {
		goto dw
	}
	pq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn8633(m, pq, pr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	bw = Fn12723(m, 48)
	a = m.M
	if bw == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(bw))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	hk = 1
	goto av
au:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+404))
	eo = pm + el<<4
	*(*int32)(unsafe.Add(a, uint32(eo)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(eo))) = 21474836480
	hk = el + 1
	goto av
do:
	en = hj
	goto dp
dq:
	pl = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = en
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = pl
	m.G0 = aI + 16
	goto au
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hs
	base.MemoryCopy(m, b+416, b+488, int32(72))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ck != pu {
		eu = ej
		cp = ek
		goto az
	}
	co = b + 104
	pv = m.G0
	aK = pv - 16
	m.G0 = aK
	es = 4
	ht = *(*int32)(unsafe.Add(a, uint32(co)))
	pw = *(*int32)(unsafe.Add(a, uint32(co)+4))
	hu = ht << 1
	if uint32(es) < uint32(hu) {
		goto dx
	}
	et = es
dy:
	Fn8635(m, aK+es, ht, pw, et, 8, 72)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if px != 1 {
		goto dz
	}
	py = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn8633(m, py, pz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	cn = Fn12723(m, 48)
	a = m.M
	if cn == 0 {
		goto c6
	}
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(cn)+8)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(cn))) = u6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	hs = 1
	goto ay
ax:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+548))
	hr = pt + ep<<4
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(hr))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(hr)+8)) = u4
	hs = ep + 1
	goto ay
du:
	er = hq
	goto dv
dw:
	ps = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = er
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ps
	m.G0 = aJ + 16
	goto ax
az:
	hw = 72
	base.MemoryCopy(m, cp+G*72+cj, b+416, hw)
	bx = ck + 1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	hx = cj + hw
	if hf != hx {
		cj = hx
		ej = eu
		hh = bx
		ek = cp
		ck = bx
		goto dm
	}
	goto dr
dA:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eu = hv
	cp = hv
	goto az
dx:
	et = hu
	goto dy
dz:
	pA = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = et
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = pA
	m.G0 = aK + 16
	goto dA
v:
	goto dc
db:
	Fn9637(m, by)
	a = m.M
	goto v
de:
	cr = Fn12723(m, 10)
	a = m.M
	if cr == 0 {
		goto c5
	}
	pH = 0
	pI = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(cr)+8)) = uint16(pI)
	u7 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(cr))) = u7
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = Fn12723(m, 72)
	a = m.M
	if H == 0 {
		goto c4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hN {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = hN + 1
dB:
	hO = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = hO
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = hF
	*(*int32)(unsafe.Add(a, uint32(H)+36)) = bo
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = cr
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(H))) = hO
	dN = 0
	dO = 1
	dP = H
	dX = 1
	goto b4
di:
	Fn9645(m, aL)
	a = m.M
	goto w
dj:
	hK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hK {
		goto w
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hL
	if hL != 0 {
		goto w
	}
	Fn2144(m, cq)
	a = m.M
	goto w
c0:
	Fn9645(m, aM)
	a = m.M
	goto u
c1:
	hS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hS {
		goto u
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hT
	if hT != 0 {
		goto u
	}
	Fn2144(m, ct)
	a = m.M
	goto u
cU:
	hV = gX
	goto cV
cW:
	if r == 0 {
		goto cS
	}
	if f == 0 {
		goto x
	}
	pT = 0
	pU = *(*int32)(unsafe.Add(a, _consts[9]))
	if pT < pU {
		goto dC
	}
	Fn8601(m, f)
	a = m.M
x:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	if h0 != 0 {
		goto aA
	}
	Fn2144(m, l)
	a = m.M
aA:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h1 {
		goto aB
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h2
	if h2 != 0 {
		goto aB
	}
	Fn2144(m, c)
	a = m.M
aB:
	bz = b + 184
	eI = *(*int32)(unsafe.Add(a, uint32(bz)+40))
	h3 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = h4
	if h4 != 0 {
		goto aC
	}
	Fn2144(m, eI)
	a = m.M
aC:
	h5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if h5 == -2 {
		goto y
	}
	if h5 != -1 {
		goto dD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = h7
	if h7 != 0 {
		goto aD
	}
	Fn2144(m, eK)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < h8 {
		goto y
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h9
	if h9 != 0 {
		goto y
	}
	Fn2144(m, eJ)
	a = m.M
dE:
	cu = ad
	ia = r
	goto aq
dC:
	hX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hX {
		goto x
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hY
	if hY != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
	goto x
y:
	goto dE
dD:
	Fn9637(m, bz)
	a = m.M
	goto y
cT:
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ic
	if ic != 0 {
		ah = eM
		ai = eL
		aj = cu
		ak = gF
		goto b
	}
	Fn2144(m, q)
	a = m.M
	ah = eM
	ai = eL
	aj = cu
	ak = gF
	goto b
g:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto aE
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto aE
	}
	Fn2144(m, l)
	a = m.M
aE:
	iq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iq {
		w = ad
		x = r
		ac = bp
		G = cv
		goto l
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ir
	if ir != 0 {
		w = ad
		x = r
		ac = bp
		G = cv
		goto l
	}
	i3 = ad
	i4 = r
	i5 = bp
	i6 = cv
	goto aj
cR:
	if d1 == 0 {
		goto g
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(p5) <= uint32(bn) {
		goto g
	}
	cy = Fn12723(m, 10)
	a = m.M
	if cy == 0 {
		goto dF
	}
	p6 = 0
	p7 = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(cy)+8)) = uint16(p7)
	vi = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(cy))) = vi
	eN = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = Fn12723(m, 72)
	a = m.M
	if I == 0 {
		goto dG
	}
	im = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < im {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = im + 1
dH:
	in = -1
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = in
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = bn
	*(*int64)(unsafe.Add(a, uint32(I)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = cy
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(I))) = in
	J = 0
	K = 1
	L = I
	Z = 1
	goto c
cL:
	p3 = 0
	p4 = *(*int32)(unsafe.Add(a, _consts[9]))
	if p3 < p4 {
		goto dI
	}
	Fn8601(m, ao)
	a = m.M
	goto g
cP:
	Fn8570(m, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn8566(m, bq+8)
	a = m.M
	goto cQ
dI:
	ik = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ik {
		goto g
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = il
	if il != 0 {
		goto g
	}
	Fn2144(m, ao)
	a = m.M
	goto g
dG:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if f == 0 {
		ap = aR
		aq = aS
		ar = aT
		as = aU
		goto f
	}
	qx = 0
	qy = *(*int32)(unsafe.Add(a, _consts[9]))
	if qx < qy {
		goto dJ
	}
	Fn8601(m, f)
	a = m.M
	ap = aR
	aq = aS
	ar = aT
	as = aU
	goto f
cJ:
	Fn9637(m, b+344)
	a = m.M
	aR = ad
	aS = r
	aT = bp
	aU = eO
	goto R
dK:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	if eH != 0 {
		goto dL
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+352))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(bB) <= uint32(p9-r) {
		goto dM
	}
	cz = b + 104
	qa = m.G0
	aO = qa - 16
	m.G0 = aO
	eP = bB + r
	if uint32(bB) <= uint32(eP) {
		goto dN
	}
	it = 0
	Fn8633(m, it, it)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	iK = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if iL == 0 {
		goto dO
	}
	iM = iL
	aQ = iK
dP:
	Fn9357(m, aQ+16)
	a = m.M
	iN = aQ + 56
	qp = *(*int32)(unsafe.Add(a, uint32(iN)))
	if qp == -1 {
		goto dQ
	}
	Fn9358(m, iN)
	a = m.M
dQ:
	qq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if qq != -1 {
		goto dR
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	qr = 0
	qs = *(*int32)(unsafe.Add(a, _consts[9]))
	if qr < qs {
		goto dS
	}
	Fn8601(m, cD)
	a = m.M
z:
	iQ = iM + -1
	if iQ != 0 {
		iM = iQ
		aQ = aQ + 72
		goto dP
	}
dO:
	qt = *(*int32)(unsafe.Add(a, uint32(eb)))
	if qt == 0 {
		goto dT
	}
	Fn12725(m, iK)
	a = m.M
dT:
	aR = ad
	aS = r
	aT = bp
	aU = eO
	goto R
aF:
	if p8 != 0 {
		Fn12726(m, is)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	aR = e0
	aS = cC
	aT = e0
	aU = cC
	goto R
aG:
	iw = 72
	eV = is
	eW = eT + eU*iw
	ix = eU
	iy = bB * iw
dU:
	base.MemoryCopy(m, b+488, eV, int32(72))
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iz {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iz + 1
dV:
	Fn9690(m, b+416, c)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto aH
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iB
	if iB != 0 {
		goto aH
	}
	Fn2144(m, c)
	a = m.M
aH:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if iC == -1 {
		goto dW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if eX != iC {
		goto aI
	}
	qi = m.G0
	aP = qi - 16
	m.G0 = aP
	eY = 4
	iD = *(*int32)(unsafe.Add(a, uint32(am)))
	qj = *(*int32)(unsafe.Add(a, uint32(am)+4))
	iE = iD << 1
	if uint32(eY) < uint32(iE) {
		goto dX
	}
	eZ = eY
dY:
	Fn8635(m, aP+eY, iD, qj, eZ, 8, 16)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if qk != 1 {
		goto dZ
	}
	ql = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	qm = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Fn8633(m, ql, qm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	if bB == 0 {
		e0 = ad
		cC = r
		goto aF
	}
	eT = ad
	eU = r
	goto aG
d0:
	qg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	qh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eT = qg
	eU = qh
	goto aG
dN:
	eQ = 4
	iu = *(*int32)(unsafe.Add(a, uint32(cz)))
	qb = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	iv = iu << 1
	if uint32(eP) < uint32(iv) {
		goto d1
	}
	eR = eP
d2:
	if uint32(eR) < uint32(eQ) {
		goto d3
	}
	eS = eR
d4:
	Fn8635(m, aO+eQ, iu, qb, eS, 8, 72)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if qc != 1 {
		goto d5
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn8633(m, qd, qe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	eR = iv
	goto d2
d3:
	eS = eQ
	goto d4
d5:
	qf = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(cz))) = eS
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = qf
	m.G0 = aO + 16
	goto d0
d6:
	e0 = eT
	cC = iI
	goto aF
aJ:
	cB = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iG
	iH = b + 416
	base.MemoryCopy(m, iH, b+488, cB)
	base.MemoryCopy(m, eW, iH, cB)
	iI = ix + 1
	iJ = iy + -72
	if iJ != 0 {
		eV = eV + cB
		eW = eW + cB
		ix = iI
		iy = iJ
		goto dU
	}
	goto d6
dW:
	cA = Fn12723(m, 48)
	a = m.M
	if cA == 0 {
		goto dK
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(cA)+8)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(cA))) = vm
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	iG = 1
	goto aJ
aI:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+548))
	iF = qo + eX<<4
	vj = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(iF))) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(iF)+8)) = vk
	iG = eX + 1
	goto aJ
dX:
	eZ = iE
	goto dY
dZ:
	qn = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = eZ
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = qn
	m.G0 = aP + 16
	goto aI
dR:
	Fn9645(m, aQ)
	a = m.M
	goto z
dS:
	iO = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iO {
		goto z
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iP
	if iP != 0 {
		goto z
	}
	Fn2144(m, cD)
	a = m.M
	goto z
cK:
	iR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iR {
		J = aN
		K = bD
		L = bC
		Z = b7
		goto c
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iS
	if iS != 0 {
		J = aN
		K = bD
		L = bC
		Z = b7
		goto c
	}
	Fn2144(m, f)
	a = m.M
	J = aN
	K = bD
	L = bC
	Z = b7
	goto c
dJ:
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iT {
		ap = aR
		aq = aS
		ar = aT
		as = aU
		goto f
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iU
	if iU != 0 {
		ap = aR
		aq = aS
		ar = aT
		as = aU
		goto f
	}
	Fn2144(m, f)
	a = m.M
	ap = aR
	aq = aS
	ar = aT
	as = aU
	goto f
cC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	Fn8570(m, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	if bE < 1073741824 {
		goto d7
	}
	qE = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cG = qE
S:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = i7
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = -1
	goto cE
cy:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	Fn8566(m, z+16)
	a = m.M
	goto cB
d7:
	*(*int32)(unsafe.Add(a, uint32(au))) = bE + 1
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if bE == 1073741823 {
		cG = e1
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bE
	if bE != 0 {
		cG = e1
		goto S
	}
	Fn2144(m, au)
	a = m.M
	cG = e1
	goto S
cF:
	qG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[15])))
	if cI == qG {
		goto d8
	}
	qH = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[15]))) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[16]))) = qI + -1
	Fn2197(m, cI)
	a = m.M
	av = cI
d9:
	je = 0
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	jg = *(*int32)(unsafe.Add(a, uint32(jf+3836)))
	jh = jg + 4
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	e2 = av + -8
	*(*int32)(unsafe.Add(a, uint32(ji))) = e2
	jj = av + -4
	qJ = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ji | qJ&3
	*(*int32)(unsafe.Add(a, uint32(av+28))) = je
	*(*int32)(unsafe.Add(a, uint32(av+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(av+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(av+8))) = je
	jk = jf + 3824
	qK = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = qK + 1
	*(*int32)(unsafe.Add(a, uint32(e2))) = jg
	*(*int32)(unsafe.Add(a, uint32(jh))) = e2
	s = av
ea:
	if s == 0 {
		goto eb
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 34359738368
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ja
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = jb
	Fn10376(m, b+120, b+488)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(jl)
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cJ
	oz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oA
	vs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = vs
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oA
	vt = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vx
	e3 = b + 344 | 4
	jm = b + 404
	e4 = b + 204
	aw = b + 544
	A = 8
	B = cJ
	N = cJ
o:
	Fn10376(m, b+488, b+224)
	a = m.M
	vy = *(*int64)(unsafe.Add(a, uint32(e4)+8))
	vz = *(*int64)(unsafe.Add(a, uint32(e4)))
	vA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vA
	qL = *(*int32)(unsafe.Add(a, uint32(e4)+16))
	vB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vB
	oB = *(*int64)(unsafe.Add(a, uint32(b)+196))
	vC = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = vz
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = vy
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = qL
	d = *(*int32)(unsafe.Add(a, uint32(b)+188))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	vD = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vD
	n = *(*int32)(unsafe.Add(a, uint32(b)+192))
	vE = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vE
	if e5 == -2 {
		goto ec
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qM
	vF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vG
	qN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(qN)
	qO = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qO + 1
	if e5 == -1 {
		goto ed
	}
	qP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qP
	vH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vI
	c5 = e5
	c6 = d
	c7 = n
	dS = oB
T:
	bO = b + 184
	fI = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	lh = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < lh {
		goto aK
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = li
	if li != 0 {
		goto aK
	}
	Fn2144(m, fI)
	a = m.M
aK:
	lj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if lj == -2 {
		goto A
	}
	if lj != -1 {
		goto ee
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < lk {
		goto aL
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = ll
	if ll != 0 {
		goto aL
	}
	Fn2144(m, fK)
	a = m.M
aL:
	lm = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < lm {
		goto A
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ln
	if ln != 0 {
		goto A
	}
	Fn2144(m, fJ)
	a = m.M
ef:
	c8 = c5
	c9 = c6
	da = c7
	dT = dS
eg:
	fL = b + 68
	lo = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	if lp == 0 {
		goto eh
	}
	lq = lp
	a7 = lo
ei:
	Fn9357(m, a7+16)
	a = m.M
	lr = a7 + 56
	si = *(*int32)(unsafe.Add(a, uint32(lr)))
	if si == -1 {
		goto ej
	}
	Fn9358(m, lr)
	a = m.M
ej:
	sj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if sj != -1 {
		goto ek
	}
	db = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	sk = 0
	sl = *(*int32)(unsafe.Add(a, _consts[9]))
	if sk < sl {
		goto el
	}
	Fn8601(m, db)
	a = m.M
B:
	lu = lq + -1
	if lu != 0 {
		lq = lu
		a7 = a7 + 72
		goto ei
	}
eh:
	sm = *(*int32)(unsafe.Add(a, uint32(fL)))
	if sm == 0 {
		goto em
	}
	Fn12725(m, lo)
	a = m.M
em:
	lv = *(*int32)(unsafe.Add(a, uint32(s)))
	if lv <= 1073741823 {
		goto en
	}
	bP = c8
	bQ = c9
	bR = da
	b9 = dT
C:
	wd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = we
	sn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sn
	ah = bP
	ai = bQ
	aj = bR
	ak = b9
	goto b
eb:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	jd = Fn4220(m, 20190240)
	a = m.M
	if jd != 0 {
		av = jd
		goto d9
	}
	Fn1777(m, 20193444)
	a = m.M
	s = 0
	goto ea
aM:
	Fn2144(m, d)
	a = m.M
	A = le
	B = lf
	N = lg
	goto o
d:
	la = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < la {
		goto aN
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lb
	if lb != 0 {
		goto aN
	}
	Fn2144(m, n)
	a = m.M
aN:
	lc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lc {
		c5 = Q
		c6 = R
		c7 = S
		dS = aa
		goto T
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ld
	if ld != 0 {
		c5 = Q
		c6 = R
		c7 = S
		dS = aa
		goto T
	}
	Fn2144(m, d)
	a = m.M
	c5 = Q
	c6 = R
	c7 = S
	dS = aa
	goto T
h:
	k6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k6 {
		goto aO
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = k7
	if k7 != 0 {
		goto aO
	}
	Fn2144(m, n)
	a = m.M
aO:
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		A = ay
		B = az
		N = aA
		goto o
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k9
	if k9 != 0 {
		A = ay
		B = az
		N = aA
		goto o
	}
	le = ay
	lf = az
	lg = aA
	goto aM
aP:
	switch a0 {
	case 0:
		goto eo
	default:
	case 2:
		goto ep
	}
	wb = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wc
	sd = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sd
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+356))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+352))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if g == 0 {
		Q = a0
		R = bN
		S = bM
		aa = b8
		goto d
	}
	se = 0
	sf = *(*int32)(unsafe.Add(a, _consts[9]))
	if se < sf {
		goto eq
	}
	Fn8601(m, g)
	a = m.M
	Q = a0
	R = bN
	S = bM
	aa = b8
	goto d
aQ:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if g == 0 {
		goto er
	}
	bK = b + 488
	rE = m.G0
	br = rE - 48
	m.G0 = br
	rF = Fn1807(m, s, g, ax)
	a = m.M
	if -1 < rF {
		oC = 0
		goto es
	}
	cX = Fn4125(m)
	a = m.M
	if cX == 0 {
		goto et
	}
	rG = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	rH = *(*int32)(unsafe.Add(a, _consts[19]))
	if rH == 2 {
		goto eu
	}
	Fn8564(m, br+47)
	a = m.M
eu:
	rI = *(*int32)(unsafe.Add(a, _consts[20]))
	if rG == rI {
		goto ev
	}
	Fn8565(m, br+8, cX)
	a = m.M
ew:
	cY = br + 8
	vZ = *(*int64)(unsafe.Add(a, uint32(cY)+24))
	*(*int64)(unsafe.Add(a, uint32(bK)+32)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(cY)+16))
	*(*int64)(unsafe.Add(a, uint32(bK)+24)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(cY)+8))
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(bK)+8)) = v2
	oC = 1
es:
	*(*int64)(unsafe.Add(a, uint32(bK))) = oC
	kq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kq {
		goto aR
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kr
	if kr != 0 {
		goto aR
	}
	Fn2144(m, ax)
	a = m.M
aR:
	ks = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ks {
		goto aS
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kt
	if kt != 0 {
		goto aS
	}
	Fn2144(m, g)
	a = m.M
aS:
	m.G0 = br + 48
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if rJ == 0 {
		goto ex
	}
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v4
	rK = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rK
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+500))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+496))
	Q = 1
	R = fr
	S = rL
	aa = v5
	goto d
ey:
	Fn10267(m, b+344, bm, b+300, l3)
	a = m.M
	ko = 0
	kp = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if kp != -1 {
		a0 = kp
		fw = ko
		goto aP
	}
	cW = ko
	goto aQ
aT:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	km = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < km {
		goto aU
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kn
	if kn != 0 {
		goto aU
	}
	Fn2144(m, s)
	a = m.M
aU:
	bP = 0
	bQ = rD
	bR = kk
	b9 = base.I64_extend_i32_u(kl)
	goto C
aV:
	j4 = 0
	fr = base.B2i32(qQ != j4) & base.B2i32(qR == -2)
	if fr != 0 {
		goto ez
	}
	j5 = j4
eA:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(j5)
	if d0&1 != 0 {
		goto eB
	}
	Fn10267(m, b+344, bm, b+300, l3)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if j6 == -1 {
		cW = fq
		goto aQ
	}
	a0 = j6
	fw = fq
	goto aP
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fo
	cU = b + 104
	jY = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ru = base.I32_div_u_s(jY-fp, int32(72))
	if jY == fp {
		goto eC
	}
	aZ = fp
	jZ = ru
eD:
	Fn9357(m, aZ+16)
	a = m.M
	j0 = aZ + 56
	rv = *(*int32)(unsafe.Add(a, uint32(j0)))
	if rv == -1 {
		goto eE
	}
	Fn9358(m, j0)
	a = m.M
eE:
	rw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if rw != -1 {
		goto eF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	rx = 0
	ry = *(*int32)(unsafe.Add(a, _consts[9]))
	if rx < ry {
		goto eG
	}
	Fn8601(m, cV)
	a = m.M
D:
	j3 = jZ + -1
	if j3 != 0 {
		aZ = aZ + 72
		jZ = j3
		goto eD
	}
eC:
	rz = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if rz == 0 {
		goto eH
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cU)))
	Fn12725(m, rA)
	a = m.M
eH:
	af = fl
	t = fm
	g = 0
	fq = fn
	goto aV
eI:
	fl = e6
	fm = jr
	fn = cM
	fo = C + 72
	goto U
eJ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eL:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	Fn9637(m, b+304)
	a = m.M
	ay = A
	az = B
	aA = N
	goto h
eP:
	vW = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vX
	rr = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rr
	vY = *(*int64)(unsafe.Add(a, uint32(b)+316))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Q = jn
	R = rt
	S = rs
	aa = vY
	goto d
ec:
	bI = b + 184
	fg = *(*int32)(unsafe.Add(a, uint32(bI)+40))
	jH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < jH {
		goto aW
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = jI
	if jI != 0 {
		goto aW
	}
	Fn2144(m, fg)
	a = m.M
aW:
	jJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if jJ == -2 {
		goto E
	}
	if jJ != -1 {
		goto eQ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < jK {
		goto aX
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = jL
	if jL != 0 {
		goto aX
	}
	Fn2144(m, fi)
	a = m.M
aX:
	jM = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < jM {
		goto E
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = jN
	if jN != 0 {
		goto E
	}
	Fn2144(m, fh)
	a = m.M
eR:
	if B != 0 {
		kk = A
		kl = B
		goto aT
	}
	if d2 == 0 {
		goto eS
	}
	jO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(jO) < uint32(bo) {
		goto eT
	}
eS:
	fj = b + 68
	jP = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(fj)+8))
	if jQ == 0 {
		goto eU
	}
	jR = jQ
	aY = jP
eV:
	Fn9357(m, aY+16)
	a = m.M
	jS = aY + 56
	rk = *(*int32)(unsafe.Add(a, uint32(jS)))
	if rk == -1 {
		goto eW
	}
	Fn9358(m, jS)
	a = m.M
eW:
	rl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if rl != -1 {
		goto eX
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	rm = 0
	rn = *(*int32)(unsafe.Add(a, _consts[9]))
	if rm < rn {
		goto eY
	}
	Fn8601(m, cS)
	a = m.M
F:
	jV = jR + -1
	if jV != 0 {
		jR = jV
		aY = aY + 72
		goto eV
	}
eU:
	ro = *(*int32)(unsafe.Add(a, uint32(fj)))
	if ro == 0 {
		goto eZ
	}
	Fn12725(m, jP)
	a = m.M
eZ:
	bP = -1
	bQ = s
	bR = A
	b9 = oB
	goto C
ed:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	qR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = n
	Fn10267(m, b+304, dZ, b+100, l3)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch jn + 1 {
	case 0:
	case 1:
		goto e0
	default:
		goto eP
	case 3:
		goto eO
	}
	rj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	af = A
	t = B
	g = rj
	fq = N
	goto aV
e0:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+316))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	qS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	jp = jo * 72
	jq = cK + jp
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jq
	if jo == 0 {
		fl = A
		fm = B
		fn = N
		fo = cK
		goto U
	}
	cL = 0
	e6 = A
	jr = B
	cM = N
e1:
	C = cK + cL
	cN = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if cN == -2 {
		goto eI
	}
	vJ = *(*int64)(unsafe.Add(a, uint32(C+60)))
	*(*int64)(unsafe.Add(a, uint32(jm))) = vJ
	qT = *(*int32)(unsafe.Add(a, uint32(C+68)))
	*(*int32)(unsafe.Add(a, uint32(jm)+8)) = qT
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = cN
	vK = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = vQ
	bF = Fn12723(m, 5)
	a = m.M
	if bF == 0 {
		goto eN
	}
	qU = 0
	qV = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(bF)+4)) = uint8(qV)
	qW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bF))) = qW
	if cN == -1 {
		goto e2
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if e7 != cN {
		goto aY
	}
	cO = b + 400
	qX = m.G0
	aV = qX - 16
	m.G0 = aV
	e8 = 4
	js = *(*int32)(unsafe.Add(a, uint32(cO)))
	qY = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	jt = js << 1
	if uint32(e8) < uint32(jt) {
		goto e3
	}
	e9 = e8
e4:
	Fn8635(m, aV+e8, js, qY, e9, 8, 16)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if qZ != 1 {
		goto e5
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	q1 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn8633(m, q0, q1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	fl = cR
	fm = bH
	fn = bH
	fo = jq
	goto U
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ju
	base.MemoryCopy(m, b+488, b+344, int32(72))
	jv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jv {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jv + 1
e7:
	Fn9690(m, b+416, d)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jw {
		goto a0
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jx
	if jx != 0 {
		goto a0
	}
	Fn2144(m, d)
	a = m.M
a0:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if jy == -1 {
		goto e8
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if fb != jy {
		goto a1
	}
	q4 = m.G0
	aW = q4 - 16
	m.G0 = aW
	fc = 4
	jz = *(*int32)(unsafe.Add(a, uint32(aw)))
	q5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jA = jz << 1
	if uint32(fc) < uint32(jA) {
		goto e9
	}
	fd = fc
fa:
	Fn8635(m, aW+fc, jz, q5, fd, 8, 16)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if q6 != 1 {
		goto fb
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn8633(m, q7, q8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	bG = Fn12723(m, 48)
	a = m.M
	if bG == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(bG))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	ju = 1
	goto aZ
aY:
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	fa = q3 + e7<<4
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(fa))) = 21474836480
	ju = e7 + 1
	goto aZ
e3:
	e9 = jt
	goto e4
e5:
	q2 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(cO))) = e9
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = q2
	m.G0 = aV + 16
	goto aY
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jC
	base.MemoryCopy(m, b+416, b+488, int32(72))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cM != rb {
		cR = e6
		goto a3
	}
	cQ = b + 68
	rc = m.G0
	aX = rc - 16
	m.G0 = aX
	fe = 4
	jD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	rd = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	jE = jD << 1
	if uint32(fe) < uint32(jE) {
		goto fc
	}
	ff = fe
fd:
	Fn8635(m, aX+fe, jD, rd, ff, 8, 72)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if re != 1 {
		goto fe
	}
	rf = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	rg = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn8633(m, rf, rg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e8:
	cP = Fn12723(m, 48)
	a = m.M
	if cP == 0 {
		goto eL
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(cP))) = vU
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	jC = 1
	goto a2
a1:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+548))
	jB = ra + fb<<4
	vR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(jB))) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(jB)+8)) = vS
	jC = fb + 1
	goto a2
e9:
	fd = jA
	goto fa
fb:
	q9 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fd
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = q9
	m.G0 = aW + 16
	goto a1
a3:
	jF = 72
	base.MemoryCopy(m, cR+N*72+cL, b+416, jF)
	bH = cM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	jG = cL + jF
	if jp != jG {
		cL = jG
		e6 = cR
		jr = bH
		cM = bH
		goto e1
	}
	goto e6
ff:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cR = ri
	goto a3
fc:
	ff = jE
	goto fd
fe:
	rh = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ff
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = rh
	m.G0 = aX + 16
	goto ff
E:
	goto eR
eQ:
	Fn9637(m, bI)
	a = m.M
	goto E
eT:
	cT = Fn12723(m, 10)
	a = m.M
	if cT == 0 {
		goto eK
	}
	rp = 0
	rq = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(cT)+8)) = uint16(rq)
	vV = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(cT))) = vV
	fk = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = Fn12723(m, 72)
	a = m.M
	if O == 0 {
		goto eJ
	}
	jW = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jW {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jW + 1
fg:
	jX = -1
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = jX
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = jO
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = bo
	*(*int64)(unsafe.Add(a, uint32(O)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(O))) = jX
	c8 = 0
	c9 = 1
	da = O
	dT = 1
	goto eg
eX:
	Fn9645(m, aY)
	a = m.M
	goto F
eY:
	jT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jT {
		goto F
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jU
	if jU != 0 {
		goto F
	}
	Fn2144(m, cS)
	a = m.M
	goto F
eF:
	Fn9645(m, aZ)
	a = m.M
	goto D
eG:
	j1 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j1 {
		goto D
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j2
	if j2 != 0 {
		goto D
	}
	Fn2144(m, cV)
	a = m.M
	goto D
ez:
	j5 = jl
	goto eA
eB:
	if t == 0 {
		goto ey
	}
	if g == 0 {
		goto G
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[9]))
	if rB < rC {
		goto fh
	}
	Fn8601(m, g)
	a = m.M
G:
	j9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j9 {
		goto a4
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ka
	if ka != 0 {
		goto a4
	}
	Fn2144(m, n)
	a = m.M
a4:
	kb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kb {
		goto a5
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kc
	if kc != 0 {
		goto a5
	}
	Fn2144(m, d)
	a = m.M
a5:
	bJ = b + 184
	fs = *(*int32)(unsafe.Add(a, uint32(bJ)+40))
	kd = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < kd {
		goto a6
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ke
	if ke != 0 {
		goto a6
	}
	Fn2144(m, fs)
	a = m.M
a6:
	kf = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if kf == -2 {
		goto H
	}
	if kf != -1 {
		goto fi
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < kg {
		goto a7
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = kh
	if kh != 0 {
		goto a7
	}
	Fn2144(m, fu)
	a = m.M
a7:
	ki = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < ki {
		goto H
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = kj
	if kj != 0 {
		goto H
	}
	Fn2144(m, ft)
	a = m.M
fj:
	kk = af
	kl = t
	goto aT
fh:
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j7 {
		goto G
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j8
	if j8 != 0 {
		goto G
	}
	Fn2144(m, g)
	a = m.M
	goto G
H:
	goto fj
fi:
	Fn9637(m, bJ)
	a = m.M
	goto H
i:
	ky = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ky {
		goto a8
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kz
	if kz != 0 {
		goto a8
	}
	Fn2144(m, n)
	a = m.M
a8:
	kA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kA {
		A = af
		B = t
		N = cW
		goto o
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kB
	if kB != 0 {
		A = af
		B = t
		N = cW
		goto o
	}
	le = af
	lf = t
	lg = cW
	goto aM
ex:
	if d1 == 0 {
		goto i
	}
	rO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(rO) <= uint32(bn) {
		goto i
	}
	cZ = Fn12723(m, 10)
	a = m.M
	if cZ == 0 {
		goto fk
	}
	rP = 0
	rQ = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(cZ)+8)) = uint16(rQ)
	v6 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = v6
	fv = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = Fn12723(m, 72)
	a = m.M
	if P == 0 {
		goto fl
	}
	kw = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < kw {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = kw + 1
fm:
	kx = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = kx
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = bn
	*(*int64)(unsafe.Add(a, uint32(P)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = cZ
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(P))) = kx
	Q = 0
	R = 1
	S = P
	aa = 1
	goto d
er:
	rM = 0
	rN = *(*int32)(unsafe.Add(a, _consts[9]))
	if rM < rN {
		goto fn
	}
	Fn8601(m, ax)
	a = m.M
	goto i
ev:
	Fn8570(m, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn8566(m, br+8)
	a = m.M
	goto ew
fn:
	ku = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ku {
		goto i
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kv
	if kv != 0 {
		goto i
	}
	Fn2144(m, ax)
	a = m.M
	goto i
fl:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fk:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if g == 0 {
		ay = a4
		az = a5
		aA = a6
		goto h
	}
	sg = 0
	sh = *(*int32)(unsafe.Add(a, _consts[9]))
	if sg < sh {
		goto fo
	}
	Fn8601(m, g)
	a = m.M
	ay = a4
	az = a5
	aA = a6
	goto h
ep:
	Fn9637(m, b+344)
	a = m.M
	a4 = af
	a5 = t
	a6 = fw
	goto V
fp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	if fr != 0 {
		goto fq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+352))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+356))
	rS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(bL) <= uint32(rS-t) {
		goto fr
	}
	c0 = b + 68
	rT = m.G0
	a1 = rT - 16
	m.G0 = a1
	fx = bL + t
	if uint32(bL) <= uint32(fx) {
		goto fs
	}
	kD = 0
	Fn8633(m, kD, kD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fq:
	kV = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if kW == 0 {
		goto ft
	}
	kX = kW
	a3 = kV
fu:
	Fn9357(m, a3+16)
	a = m.M
	kY = a3 + 56
	r8 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if r8 == -1 {
		goto fv
	}
	Fn9358(m, kY)
	a = m.M
fv:
	r9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if r9 != -1 {
		goto fw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	sa = 0
	sb = *(*int32)(unsafe.Add(a, _consts[9]))
	if sa < sb {
		goto fx
	}
	Fn8601(m, c4)
	a = m.M
I:
	k1 = kX + -1
	if k1 != 0 {
		kX = k1
		a3 = a3 + 72
		goto fu
	}
ft:
	sc = *(*int32)(unsafe.Add(a, uint32(e3)))
	if sc == 0 {
		goto fy
	}
	Fn12725(m, kV)
	a = m.M
fy:
	a4 = af
	a5 = t
	a6 = fw
	goto V
a9:
	if rR != 0 {
		Fn12726(m, kC)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	a4 = kU
	a5 = c3
	a6 = c3
	goto V
ba:
	kG = 72
	fD = kC
	fE = fB + fC*kG
	kH = fC
	kI = bL * kG
fz:
	base.MemoryCopy(m, b+488, fD, int32(72))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kJ {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kJ + 1
fA:
	Fn9690(m, b+416, d)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kK {
		goto bb
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kL
	if kL != 0 {
		goto bb
	}
	Fn2144(m, d)
	a = m.M
bb:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if kM == -1 {
		goto fB
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if fF != kM {
		goto bc
	}
	r1 = m.G0
	a2 = r1 - 16
	m.G0 = a2
	fG = 4
	kN = *(*int32)(unsafe.Add(a, uint32(aw)))
	r2 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kO = kN << 1
	if uint32(fG) < uint32(kO) {
		goto fC
	}
	fH = fG
fD:
	Fn8635(m, a2+fG, kN, r2, fH, 8, 16)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if r3 != 1 {
		goto fE
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	r5 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn8633(m, r4, r5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fr:
	if bL == 0 {
		kU = af
		c3 = t
		goto a9
	}
	fB = af
	fC = t
	goto ba
fF:
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = rZ
	fC = r0
	goto ba
fs:
	fy = 4
	kE = *(*int32)(unsafe.Add(a, uint32(c0)))
	rU = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	kF = kE << 1
	if uint32(fx) < uint32(kF) {
		goto fG
	}
	fz = fx
fH:
	if uint32(fz) < uint32(fy) {
		goto fI
	}
	fA = fz
fJ:
	Fn8635(m, a1+fy, kE, rU, fA, 8, 72)
	a = m.M
	rV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if rV != 1 {
		goto fK
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn8633(m, rW, rX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fG:
	fz = kF
	goto fH
fI:
	fA = fy
	goto fJ
fK:
	rY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(c0))) = fA
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = rY
	m.G0 = a1 + 16
	goto fF
fL:
	kU = fB
	c3 = kS
	goto a9
bd:
	c2 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kQ
	kR = b + 416
	base.MemoryCopy(m, kR, b+488, c2)
	base.MemoryCopy(m, fE, kR, c2)
	kS = kH + 1
	kT = kI + -72
	if kT != 0 {
		fD = fD + c2
		fE = fE + c2
		kH = kS
		kI = kT
		goto fz
	}
	goto fL
fB:
	c1 = Fn12723(m, 48)
	a = m.M
	if c1 == 0 {
		goto fp
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(c1))) = wa
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	kQ = 1
	goto bd
bc:
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+548))
	kP = r7 + fF<<4
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(kP))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(kP)+8)) = v8
	kQ = fF + 1
	goto bd
fC:
	fH = kO
	goto fD
fE:
	r6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fH
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = r6
	m.G0 = a2 + 16
	goto bc
fw:
	Fn9645(m, a3)
	a = m.M
	goto I
fx:
	kZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kZ {
		goto I
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k0
	if k0 != 0 {
		goto I
	}
	Fn2144(m, c4)
	a = m.M
	goto I
eq:
	k2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k2 {
		Q = a0
		R = bN
		S = bM
		aa = b8
		goto d
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k3
	if k3 != 0 {
		Q = a0
		R = bN
		S = bM
		aa = b8
		goto d
	}
	Fn2144(m, g)
	a = m.M
	Q = a0
	R = bN
	S = bM
	aa = b8
	goto d
fo:
	k4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k4 {
		ay = a4
		az = a5
		aA = a6
		goto h
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k5
	if k5 != 0 {
		ay = a4
		az = a5
		aA = a6
		goto h
	}
	Fn2144(m, g)
	a = m.M
	ay = a4
	az = a5
	aA = a6
	goto h
A:
	goto ef
ee:
	Fn9637(m, bO)
	a = m.M
	goto A
ek:
	Fn9645(m, a7)
	a = m.M
	goto B
el:
	ls = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ls {
		goto B
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lt
	if lt != 0 {
		goto B
	}
	Fn2144(m, db)
	a = m.M
	goto B
en:
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lw
	if lw != 0 {
		bP = c8
		bQ = c9
		bR = da
		b9 = dT
		goto C
	}
	Fn2144(m, s)
	a = m.M
	bP = c8
	bQ = c9
	bR = da
	b9 = dT
	goto C
ct:
	bt = b + 568
	de = Fn12722(m, 8)
	a = m.M
	if de != 0 {
		goto fM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	Fn11406(m, bs+4)
	a = m.M
	goto ai
fN:
	lE = dY
	goto cw
fM:
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(de))) = 19765396
	lD = 0
	*(*uint8)(unsafe.Add(a, uint32(bt)+28)) = uint8(lD)
	*(*int32)(unsafe.Add(a, uint32(bt)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(lD)
	goto fN
cq:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	lN = Fn4220(m, 20190240)
	a = m.M
	if lN != 0 {
		aB = lN
		goto co
	}
	Fn1777(m, 20193444)
	a = m.M
	u = 0
	goto cp
be:
	Fn2144(m, e)
	a = m.M
	D = nS
	E = nT
	T = nU
	goto n
e:
	nO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nO {
		goto bf
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nP
	if nP != 0 {
		goto bf
	}
	Fn2144(m, p)
	a = m.M
bf:
	nQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nQ {
		dD = W
		dE = X
		dF = Y
		dU = ab
		goto s
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nR
	if nR != 0 {
		dD = W
		dE = X
		dF = Y
		dU = ab
		goto s
	}
	Fn2144(m, e)
	a = m.M
	dD = W
	dE = X
	dF = Y
	dU = ab
	goto s
j:
	nK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nK {
		goto bg
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nL
	if nL != 0 {
		goto bg
	}
	Fn2144(m, p)
	a = m.M
bg:
	nM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nM {
		D = aE
		E = aF
		T = aG
		goto n
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nN
	if nN != 0 {
		D = aE
		E = aF
		T = aG
		goto n
	}
	nS = aE
	nT = aF
	nU = aG
	goto be
bh:
	switch bd {
	case 0:
		goto fO
	default:
	case 2:
		goto fP
	}
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+372))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w8
	ud = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ud
	ca = *(*int64)(unsafe.Add(a, uint32(b)+356))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if h == 0 {
		W = bd
		X = b1
		Y = b0
		ab = ca
		goto e
	}
	ue = 0
	uf = *(*int32)(unsafe.Add(a, _consts[9]))
	if ue < uf {
		goto fQ
	}
	Fn8601(m, h)
	a = m.M
	W = bd
	X = b1
	Y = b0
	ab = ca
	goto e
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if h == 0 {
		goto fR
	}
	bY = b + 488
	tE = m.G0
	bu = tE - 48
	m.G0 = bu
	tF = Fn1807(m, u, h, aD)
	a = m.M
	if -1 < tF {
		oH = 0
		goto fS
	}
	dv = Fn4125(m)
	a = m.M
	if dv == 0 {
		goto fT
	}
	tG = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	tH = *(*int32)(unsafe.Add(a, _consts[19]))
	if tH == 2 {
		goto fU
	}
	Fn8564(m, bu+47)
	a = m.M
fU:
	tI = *(*int32)(unsafe.Add(a, _consts[20]))
	if tG == tI {
		goto fV
	}
	Fn8565(m, bu+8, dv)
	a = m.M
fW:
	dw = bu + 8
	wV = *(*int64)(unsafe.Add(a, uint32(dw)+24))
	*(*int64)(unsafe.Add(a, uint32(bY)+32)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(dw)+16))
	*(*int64)(unsafe.Add(a, uint32(bY)+24)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = wX
	wY = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = wY
	oH = 1
fS:
	*(*int64)(unsafe.Add(a, uint32(bY))) = oH
	m4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < m4 {
		goto bj
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = m5
	if m5 != 0 {
		goto bj
	}
	Fn2144(m, aD)
	a = m.M
bj:
	m6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < m6 {
		goto bk
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = m7
	if m7 != 0 {
		goto bk
	}
	Fn2144(m, h)
	a = m.M
bk:
	m.G0 = bu + 48
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if tJ == 0 {
		goto fX
	}
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w0
	tK = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tK
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+500))
	tL = *(*int32)(unsafe.Add(a, uint32(b)+496))
	W = 1
	X = ge
	Y = tL
	ab = w1
	goto e
fY:
	Fn10267(m, b+344, bm, b+300, l3)
	a = m.M
	m2 = 0
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if m3 != -1 {
		bd = m3
		gj = m2
		goto bh
	}
	du = m2
	goto bi
bl:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m0 {
		goto bm
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = m1
	if m1 != 0 {
		goto bm
	}
	Fn2144(m, u)
	a = m.M
bm:
	b3 = 0
	b4 = tD
	b5 = mY
	cb = base.I64_extend_i32_u(mZ)
	goto m
bn:
	mI = 0
	ge = base.B2i32(sQ != mI) & base.B2i32(sR == -2)
	if ge != 0 {
		goto fZ
	}
	mJ = mI
f0:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(mJ)
	if d0&1 != 0 {
		goto f1
	}
	Fn10267(m, b+344, bm, b+300, l3)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if mK == -1 {
		du = gd
		goto bi
	}
	bd = mK
	gj = gd
	goto bh
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	ds = b + 104
	mC = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	tu = base.I32_div_u_s(mC-gc, int32(72))
	if mC == gc {
		goto f2
	}
	bc = gc
	mD = tu
f3:
	Fn9357(m, bc+16)
	a = m.M
	mE = bc + 56
	tv = *(*int32)(unsafe.Add(a, uint32(mE)))
	if tv == -1 {
		goto f4
	}
	Fn9358(m, mE)
	a = m.M
f4:
	tw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if tw != -1 {
		goto f5
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	tx = 0
	ty = *(*int32)(unsafe.Add(a, _consts[9]))
	if tx < ty {
		goto f6
	}
	Fn8601(m, dt)
	a = m.M
J:
	mH = mD + -1
	if mH != 0 {
		bc = bc + 72
		mD = mH
		goto f3
	}
f2:
	tz = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if tz == 0 {
		goto f7
	}
	tA = *(*int32)(unsafe.Add(a, uint32(ds)))
	Fn12725(m, tA)
	a = m.M
f7:
	ag = f8
	v = f9
	h = 0
	gd = ga
	goto bn
f8:
	f8 = fT
	f9 = l5
	ga = dk
	gb = F + 72
	goto W
f9:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gb:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gd:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	Fn9637(m, b+304)
	a = m.M
	aE = D
	aF = E
	aG = T
	goto j
gf:
	wS = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = wT
	tr = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tr
	wU = *(*int64)(unsafe.Add(a, uint32(b)+316))
	ts = *(*int32)(unsafe.Add(a, uint32(b)+312))
	tt = *(*int32)(unsafe.Add(a, uint32(b)+308))
	W = lX
	X = tt
	Y = ts
	ab = wU
	goto e
cr:
	bW = b + 184
	f3 = *(*int32)(unsafe.Add(a, uint32(bW)+40))
	ml = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < ml {
		goto bo
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = mm
	if mm != 0 {
		goto bo
	}
	Fn2144(m, f3)
	a = m.M
bo:
	mn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if mn == -2 {
		goto K
	}
	if mn != -1 {
		goto gg
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < mo {
		goto bp
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = mp
	if mp != 0 {
		goto bp
	}
	Fn2144(m, f5)
	a = m.M
bp:
	mq = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < mq {
		goto K
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = mr
	if mr != 0 {
		goto K
	}
	Fn2144(m, f4)
	a = m.M
gh:
	if E != 0 {
		mY = D
		mZ = E
		goto bl
	}
	if d2 == 0 {
		goto gi
	}
	ms = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(ms) < uint32(bo) {
		goto gj
	}
gi:
	f6 = b + 68
	mt = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	mu = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if mu == 0 {
		goto gk
	}
	mv = mu
	bb = mt
gl:
	Fn9357(m, bb+16)
	a = m.M
	mw = bb + 56
	tk = *(*int32)(unsafe.Add(a, uint32(mw)))
	if tk == -1 {
		goto gm
	}
	Fn9358(m, mw)
	a = m.M
gm:
	tl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if tl != -1 {
		goto gn
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	tm = 0
	tn = *(*int32)(unsafe.Add(a, _consts[9]))
	if tm < tn {
		goto gp
	}
	Fn8601(m, dq)
	a = m.M
L:
	mz = mv + -1
	if mz != 0 {
		mv = mz
		bb = bb + 72
		goto gl
	}
gk:
	to = *(*int32)(unsafe.Add(a, uint32(f6)))
	if to == 0 {
		goto gq
	}
	Fn12725(m, mt)
	a = m.M
gq:
	b3 = -1
	b4 = u
	b5 = D
	cb = oG
	goto m
cs:
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+244)))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = p
	Fn10267(m, b+304, dZ, b+100, l3)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch lX + 1 {
	case 0:
	case 1:
		goto gr
	default:
		goto gf
	case 3:
		goto ge
	}
	tj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ag = D
	v = E
	h = tj
	gd = T
	goto bn
gr:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+316))
	di = *(*int32)(unsafe.Add(a, uint32(b)+312))
	sS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	lZ = lY * 72
	l4 = di + lZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	if lY == 0 {
		f8 = D
		f9 = E
		ga = T
		gb = di
		goto W
	}
	dj = 0
	fT = D
	l5 = E
	dk = T
gs:
	F = di + dj
	dl = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if dl == -2 {
		goto f8
	}
	wF = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(lW))) = wF
	sT = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(lW)+8)) = sT
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dl
	wG = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wM
	bT = Fn12723(m, 5)
	a = m.M
	if bT == 0 {
		goto gd
	}
	sU = 0
	sV = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(bT)+4)) = uint8(sV)
	sW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(bT))) = sW
	if dl == -1 {
		goto gt
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if fU != dl {
		goto bq
	}
	dm = b + 400
	sX = m.G0
	a8 = sX - 16
	m.G0 = a8
	fV = 4
	l6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	sY = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	l7 = l6 << 1
	if uint32(fV) < uint32(l7) {
		goto gu
	}
	fW = fV
gv:
	Fn8635(m, a8+fV, l6, sY, fW, 8, 16)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if sZ != 1 {
		goto gw
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	s1 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn8633(m, s0, s1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gx:
	f8 = dp
	f9 = bV
	ga = bV
	gb = l4
	goto W
br:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = l8
	base.MemoryCopy(m, b+488, b+344, int32(72))
	l9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l9 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l9 + 1
gy:
	Fn9690(m, b+416, e)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto bs
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto bs
	}
	Fn2144(m, e)
	a = m.M
bs:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if mc == -1 {
		goto gz
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if fY != mc {
		goto bt
	}
	s4 = m.G0
	a9 = s4 - 16
	m.G0 = a9
	fZ = 4
	md = *(*int32)(unsafe.Add(a, uint32(aC)))
	s5 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	me = md << 1
	if uint32(fZ) < uint32(me) {
		goto gA
	}
	f0 = fZ
gB:
	Fn8635(m, a9+fZ, md, s5, f0, 8, 16)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if s6 != 1 {
		goto gC
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	s8 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn8633(m, s7, s8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gt:
	bU = Fn12723(m, 48)
	a = m.M
	if bU == 0 {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(bU))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	l8 = 1
	goto br
bq:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	fX = s3 + fU<<4
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(fX)+8)) = bT
	*(*int64)(unsafe.Add(a, uint32(fX))) = 21474836480
	l8 = fU + 1
	goto br
gu:
	fW = l7
	goto gv
gw:
	s2 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(dm))) = fW
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = s2
	m.G0 = a8 + 16
	goto bq
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = mg
	base.MemoryCopy(m, b+416, b+488, int32(72))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dk != tb {
		dp = fT
		goto bv
	}
	do = b + 68
	tc = m.G0
	ba = tc - 16
	m.G0 = ba
	f1 = 4
	mh = *(*int32)(unsafe.Add(a, uint32(do)))
	td = *(*int32)(unsafe.Add(a, uint32(do)+4))
	mi = mh << 1
	if uint32(f1) < uint32(mi) {
		goto gD
	}
	f2 = f1
gE:
	Fn8635(m, ba+f1, mh, td, f2, 8, 72)
	a = m.M
	te = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if te != 1 {
		goto gF
	}
	tf = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	tg = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn8633(m, tf, tg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gz:
	dn = Fn12723(m, 48)
	a = m.M
	if dn == 0 {
		goto gb
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(dn)+8)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(dn))) = wQ
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	mg = 1
	goto bu
bt:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+548))
	mf = ta + fY<<4
	wN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(mf))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(mf)+8)) = wO
	mg = fY + 1
	goto bu
gA:
	f0 = me
	goto gB
gC:
	s9 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f0
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = s9
	m.G0 = a9 + 16
	goto bt
bv:
	mj = 72
	base.MemoryCopy(m, dp+T*72+dj, b+416, mj)
	bV = dk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	mk = dj + mj
	if lZ != mk {
		dj = mk
		fT = dp
		l5 = bV
		dk = bV
		goto gs
	}
	goto gx
gG:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dp = ti
	goto bv
gD:
	f2 = mi
	goto gE
gF:
	th = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(do))) = f2
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = th
	m.G0 = ba + 16
	goto gG
K:
	goto gh
gg:
	Fn9637(m, bW)
	a = m.M
	goto K
gj:
	dr = Fn12723(m, 10)
	a = m.M
	if dr == 0 {
		goto ga
	}
	tp = 0
	tq = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(dr)+8)) = uint16(tq)
	wR = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(dr))) = wR
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = Fn12723(m, 72)
	a = m.M
	if U == 0 {
		goto f9
	}
	mA = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < mA {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = mA + 1
gH:
	mB = -1
	*(*int32)(unsafe.Add(a, uint32(U)+56)) = mB
	*(*int32)(unsafe.Add(a, uint32(U)+40)) = ms
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = bo
	*(*int64)(unsafe.Add(a, uint32(U)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = dr
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f7
	*(*int32)(unsafe.Add(a, uint32(U))) = mB
	dG = 0
	dH = 1
	dI = U
	dV = 1
	goto ad
gn:
	Fn9645(m, bb)
	a = m.M
	goto L
gp:
	mx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mx {
		goto L
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = my
	if my != 0 {
		goto L
	}
	Fn2144(m, dq)
	a = m.M
	goto L
f5:
	Fn9645(m, bc)
	a = m.M
	goto J
f6:
	mF = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mF {
		goto J
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mG
	if mG != 0 {
		goto J
	}
	Fn2144(m, dt)
	a = m.M
	goto J
fZ:
	mJ = lV
	goto f0
f1:
	if v == 0 {
		goto fY
	}
	if h == 0 {
		goto M
	}
	tB = 0
	tC = *(*int32)(unsafe.Add(a, _consts[9]))
	if tB < tC {
		goto gI
	}
	Fn8601(m, h)
	a = m.M
M:
	mN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < mN {
		goto bw
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = mO
	if mO != 0 {
		goto bw
	}
	Fn2144(m, p)
	a = m.M
bw:
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		goto bx
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mQ
	if mQ != 0 {
		goto bx
	}
	Fn2144(m, e)
	a = m.M
bx:
	bX = b + 184
	gf = *(*int32)(unsafe.Add(a, uint32(bX)+40))
	mR = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < mR {
		goto by
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = mS
	if mS != 0 {
		goto by
	}
	Fn2144(m, gf)
	a = m.M
by:
	mT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if mT == -2 {
		goto N
	}
	if mT != -1 {
		goto gJ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < mU {
		goto bz
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = mV
	if mV != 0 {
		goto bz
	}
	Fn2144(m, gh)
	a = m.M
bz:
	mW = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < mW {
		goto N
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = mX
	if mX != 0 {
		goto N
	}
	Fn2144(m, gg)
	a = m.M
gK:
	mY = ag
	mZ = v
	goto bl
gI:
	mL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mL {
		goto M
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mM
	if mM != 0 {
		goto M
	}
	Fn2144(m, h)
	a = m.M
	goto M
N:
	goto gK
gJ:
	Fn9637(m, bX)
	a = m.M
	goto N
k:
	nc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nc {
		goto bA
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nd
	if nd != 0 {
		goto bA
	}
	Fn2144(m, p)
	a = m.M
bA:
	ne = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ne {
		D = ag
		E = v
		T = du
		goto n
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nf
	if nf != 0 {
		D = ag
		E = v
		T = du
		goto n
	}
	nS = ag
	nT = v
	nU = du
	goto be
fX:
	if d1 == 0 {
		goto k
	}
	tO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(tO) <= uint32(bn) {
		goto k
	}
	dx = Fn12723(m, 10)
	a = m.M
	if dx == 0 {
		goto gL
	}
	tP = 0
	tQ = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
	*(*uint16)(unsafe.Add(a, uint32(dx)+8)) = uint16(tQ)
	w2 = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(dx))) = w2
	gi = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = Fn12723(m, 72)
	a = m.M
	if V == 0 {
		goto gM
	}
	na = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < na {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = na + 1
gN:
	nb = -1
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = nb
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = bn
	*(*int64)(unsafe.Add(a, uint32(V)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(V)+32)) = dx
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(V))) = nb
	W = 0
	X = 1
	Y = V
	ab = 1
	goto e
fR:
	tM = 0
	tN = *(*int32)(unsafe.Add(a, _consts[9]))
	if tM < tN {
		goto gO
	}
	Fn8601(m, aD)
	a = m.M
	goto k
fV:
	Fn8570(m, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	Fn8566(m, bu+8)
	a = m.M
	goto fW
gO:
	m8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < m8 {
		goto k
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = m9
	if m9 != 0 {
		goto k
	}
	Fn2144(m, aD)
	a = m.M
	goto k
gM:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if h == 0 {
		aE = bh
		aF = bi
		aG = bj
		goto j
	}
	ug = 0
	uh = *(*int32)(unsafe.Add(a, _consts[9]))
	if ug < uh {
		goto gP
	}
	Fn8601(m, h)
	a = m.M
	aE = bh
	aF = bi
	aG = bj
	goto j
fP:
	Fn9637(m, b+344)
	a = m.M
	bh = ag
	bi = v
	bj = gj
	goto X
gQ:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	if ge != 0 {
		goto gR
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+352))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+348))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	tS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(bZ) <= uint32(tS-v) {
		goto gS
	}
	dy = b + 68
	tT = m.G0
	be = tT - 16
	m.G0 = be
	gk = bZ + v
	if uint32(bZ) <= uint32(gk) {
		goto gT
	}
	nh = 0
	Fn8633(m, nh, nh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gR:
	nz = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if nA == 0 {
		goto gU
	}
	nB = nA
	bg = nz
gV:
	Fn9357(m, bg+16)
	a = m.M
	nC = bg + 56
	t8 = *(*int32)(unsafe.Add(a, uint32(nC)))
	if t8 == -1 {
		goto gW
	}
	Fn9358(m, nC)
	a = m.M
gW:
	t9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if t9 != -1 {
		goto gX
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bg+4)))
	ua = 0
	ub = *(*int32)(unsafe.Add(a, _consts[9]))
	if ua < ub {
		goto gY
	}
	Fn8601(m, dC)
	a = m.M
O:
	nF = nB + -1
	if nF != 0 {
		nB = nF
		bg = bg + 72
		goto gV
	}
gU:
	uc = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if uc == 0 {
		goto gZ
	}
	Fn12725(m, nz)
	a = m.M
gZ:
	bh = ag
	bi = v
	bj = gj
	goto X
bB:
	if tR != 0 {
		Fn12726(m, ng)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dB
	bh = ny
	bi = dB
	bj = dB
	goto X
bC:
	nk = 72
	gr = ng
	gs = gp + gq*nk
	nl = gq
	nm = bZ * nk
g0:
	base.MemoryCopy(m, b+488, gr, int32(72))
	nn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nn {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nn + 1
g1:
	Fn9690(m, b+416, e)
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < no {
		goto bD
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = np
	if np != 0 {
		goto bD
	}
	Fn2144(m, e)
	a = m.M
bD:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if nq == -1 {
		goto g2
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if gt != nq {
		goto bE
	}
	t1 = m.G0
	bf = t1 - 16
	m.G0 = bf
	gu = 4
	nr = *(*int32)(unsafe.Add(a, uint32(aC)))
	t2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ns = nr << 1
	if uint32(gu) < uint32(ns) {
		goto g3
	}
	gv = gu
g4:
	Fn8635(m, bf+gu, nr, t2, gv, 8, 16)
	a = m.M
	t3 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if t3 != 1 {
		goto g5
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	t5 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn8633(m, t4, t5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gS:
	if bZ == 0 {
		ny = ag
		dB = v
		goto bB
	}
	gp = ag
	gq = v
	goto bC
g6:
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gp = tZ
	gq = t0
	goto bC
gT:
	gl = 4
	ni = *(*int32)(unsafe.Add(a, uint32(dy)))
	tU = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	nj = ni << 1
	if uint32(gk) < uint32(nj) {
		goto g7
	}
	gm = gk
g8:
	if uint32(gm) < uint32(gl) {
		goto g9
	}
	gn = gm
ha:
	Fn8635(m, be+gl, ni, tU, gn, 8, 72)
	a = m.M
	tV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if tV != 1 {
		goto hb
	}
	tW = *(*int32)(unsafe.Add(a, uint32(be)+8))
	tX = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn8633(m, tW, tX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g7:
	gm = nj
	goto g8
g9:
	gn = gl
	goto ha
hb:
	tY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = gn
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = tY
	m.G0 = be + 16
	goto g6
hc:
	ny = gp
	dB = nw
	goto bB
bF:
	dA = 72
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = nu
	nv = b + 416
	base.MemoryCopy(m, nv, b+488, dA)
	base.MemoryCopy(m, gs, nv, dA)
	nw = nl + 1
	nx = nm + -72
	if nx != 0 {
		gr = gr + dA
		gs = gs + dA
		nl = nw
		nm = nx
		goto g0
	}
	goto hc
g2:
	dz = Fn12723(m, 48)
	a = m.M
	if dz == 0 {
		goto gQ
	}
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(dz)+8)) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(dz))) = w6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 3
	nu = 1
	goto bF
bE:
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+548))
	nt = t7 + gt<<4
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(nt))) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(nt)+8)) = w4
	nu = gt + 1
	goto bF
g3:
	gv = ns
	goto g4
g5:
	t6 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = gv
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = t6
	m.G0 = bf + 16
	goto bE
gX:
	Fn9645(m, bg)
	a = m.M
	goto O
gY:
	nD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nD {
		goto O
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nE
	if nE != 0 {
		goto O
	}
	Fn2144(m, dC)
	a = m.M
	goto O
fQ:
	nG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nG {
		W = bd
		X = b1
		Y = b0
		ab = ca
		goto e
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nH
	if nH != 0 {
		W = bd
		X = b1
		Y = b0
		ab = ca
		goto e
	}
	Fn2144(m, h)
	a = m.M
	W = bd
	X = b1
	Y = b0
	ab = ca
	goto e
gP:
	nI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nI {
		aE = bh
		aF = bi
		aG = bj
		goto j
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nJ
	if nJ != 0 {
		aE = bh
		aF = bi
		aG = bj
		goto j
	}
	Fn2144(m, h)
	a = m.M
	aE = bh
	aF = bi
	aG = bj
	goto j
t:
	goto ck
cj:
	Fn9637(m, b2)
	a = m.M
	goto t
cf:
	Fn9645(m, bk)
	a = m.M
	goto r
cg:
	n6 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < n6 {
		goto r
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = n7
	if n7 != 0 {
		goto r
	}
	Fn2144(m, dJ)
	a = m.M
	goto r
ci:
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = oa
	if oa != 0 {
		b3 = dG
		b4 = dH
		b5 = dI
		cb = dV
		goto m
	}
	Fn2144(m, u)
	a = m.M
	b3 = dG
	b4 = dH
	b5 = dI
	cb = dV
	goto m
p:
	goto b3
b2:
	Fn9637(m, b6)
	a = m.M
	goto p
b8:
	Fn9645(m, bl)
	a = m.M
	goto q
b9:
	om = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < om {
		goto q
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = on
	if on != 0 {
		goto q
	}
	Fn2144(m, dQ)
	a = m.M
	goto q
cb:
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = oq
	if oq != 0 {
		ah = dN
		ai = dO
		aj = dP
		ak = dX
		goto b
	}
	Fn2144(m, q)
	a = m.M
	ah = dN
	ai = dO
	aj = dP
	ak = dX
	goto b
}
func Fn11534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var L, l8, b, d, c, br, l9, aQ, ma, mb, ec, gF, mc, md, me, cI int32
	var mf, ed, gG, mg, mh, mi, cJ, mj, mk, cK, gH, gI, ml, mm, mn, cL int32
	var mo, bs, gJ, gK, mp, mq, mr, cM, ms, gL, gM, bt, mt, ee, cN, gN int32
	var ef, mu, N, mv, gO, mw, mx, gP, my, gQ, mz, gR, B, r, gS, mA int32
	var aI, gT, eg, mB, v, gU, bu, gV, mC, mD, mE, mF, cO, mG, mH, gW int32
	var gX, bv, mI, bw, eh, ei, ej, mJ, mK, gY, mL, cP, gZ, bx, g0, mM int32
	var O, mN, g1, mO, mP, by, mQ, mR, ek, el, g2, bz, em, mS, g3, aR int32
	var w, cQ, en, aJ, cR, mT, mU, cS, g4, mV, mW, cT, g5, mX, mY, cU int32
	var mZ, m0, cV, eo, m1, m2, aS, m3, P, g6, m4, ep, g7, m5, g8, m6 int32
	var m7, g9, ha, cW, m8, m9, Q, bA, bB, R, na, hb, nb, nc, S, hc int32
	var nd, eq, hd, ne, he, hf, nf, ng, hg, hh, nh, cX, ni, nj, s, j int32
	var nk, nl, er, hi, nm, bC, nn, no, T, np, nq, aT, nr, ns, hj, es int32
	var hk, bD, hl, nt, hm, et, hn, nu, ho, nv, nw, aU, nx, U, ny, nz int32
	var eu, hp, nA, aV, hq, ev, nB, x, hr, bE, hs, nC, nD, nE, nF, cY int32
	var nG, nH, nI, aW, nJ, V, nK, nL, aX, ht, hu, bF, nM, ew, ex, bG int32
	var ey, nN, nO, cZ, hv, bH, hw, nP, W, nQ, hx, nR, nS, ez, eA, hy int32
	var hz, c0, nT, nU, bI, nV, nW, bJ, nX, eB, eC, nY, hA, eD, nZ, hB int32
	var c1, c2, aY, aZ, a0, hC, n0, X, n1, hD, eE, hE, n2, hF, n3, n4 int32
	var hG, hH, n5, c3, n6, hI, hJ, hK, n7, Y, hL, n8, eF, hM, n9, hN int32
	var hO, oa, ob, hP, hQ, oc, eG, hR, hS, hT, od, oe, of, hU, eH, hV int32
	var bK, hW, og, hX, eI, hY, oh, hZ, bL, oi, c4, oj, eJ, h0, h1, h2 int32
	var ok, eK, ol, h3, om, a1, eL, eM, h4, h5, c5, on, oo, bM, op, oq int32
	var bN, or, eN, h6, eO, eP, h7, h8, c6, os, ot, bO, ou, ov, bP, ow int32
	var eQ, h9, ia, bQ, ox, eR, c7, ib, eS, oy, Z, oz, ic, oA, oB, id int32
	var oC, ie, oD, ig, C, o, ih, oE, aK, ii, eT, oF, y, ij, bR, ik int32
	var oG, oH, oI, oJ, c8, oK, oL, il, im, bS, oM, bT, eU, eV, eW, oN int32
	var oO, in, oP, c9, io, bU, ip, oQ, aa, oR, iq, oS, oT, bV, oU, oV int32
	var eX, eY, ir, a2, oW, is, t, aL, aM, D, E, it, bW, aN, eZ, da int32
	var oX, oY, db, iu, oZ, o0, dc, iv, o1, o2, dd, o3, o4, de, e0, o5 int32
	var o6, a3, o7, ab, iw, o8, e1, ix, o9, iy, pa, pb, iz, iA, df, pc int32
	var pd, ac, bX, bY, ad, pe, iB, pf, e2, iC, pg, ph, iD, iE, dg, pi int32
	var pj, a4, pk, ae, n, g, pl, af, pm, dh, iF, pn, e3, iG, po, iH int32
	var p, iI, pp, iJ, pq, ag, a5, pr, di, dj, ps, e, pt, ah, pu, pv int32
	var e4, iK, pw, bZ, px, py, ai, pz, pA, a6, pB, F, G, H, aj, I int32
	var J, iL, pC, e5, pD, iM, pE, a7, iN, dk, iO, e6, e7, pF, h, pG int32
	var a8, pH, ak, pI, iP, iQ, b0, pJ, e8, iR, e9, pK, al, pL, iS, pM int32
	var pN, dl, iT, fa, fb, iU, iV, dm, pO, pP, b1, pQ, pR, b2, pS, fc int32
	var fd, pT, iW, a9, dn, do, dp, iX, pU, am, pV, iY, fe, iZ, pW, i0 int32
	var pX, pY, i1, i2, pZ, dq, p0, i3, i4, p1, an, i5, p2, ff, i6, p3 int32
	var i7, i8, p4, p5, i9, ja, p6, fg, b3, p7, dr, p8, fh, jb, jc, jd int32
	var je, p9, qa, qb, jf, fi, jg, b4, jh, qc, ji, fj, jj, qd, jk, fk int32
	var fl, fm, qe, fn, qf, jl, qg, ba, fo, fp, jm, jn, ds, qh, qi, b5 int32
	var qj, qk, b6, ql, fq, jo, fr, fs, jp, jq, dt, qm, qn, b7, qo, qp int32
	var b8, qq, ft, jr, js, b9, qr, ca, fu, fv, qs, qt, jt, qu, du, ju int32
	var cb, jv, qv, ao, qw, jw, qx, qy, dv, qz, qA, fw, fx, jx, qB, bb int32
	var cc, dw, z, bc, jy, cd, aO, fy, dx, qC, qD, dy, jz, qE, qF, dz int32
	var jA, qG, qH, dA, qI, qJ, dB, fz, qK, qL, bd, qM, ap, jB, qN, fA int32
	var jC, qO, jD, qP, qQ, jE, jF, dC, qR, qS, aq, ce, cf, ar, qT, jG int32
	var qU, fB, jH, qV, qW, jI, jJ, dD, qX, qY, be, qZ, as, K, k, q0 int32
	var q1, fC, jK, q2, cg, q3, q4, at, q5, q6, bf, q7, q8, q9, jL, fD int32
	var jM, ch, jN, ra, jO, fE, jP, rb, jQ, rc, rd, bg, re, au, rf, rg int32
	var bh, fF, rh, jR, fG, ri, jS, fH, dE, jT, ci, cj, rj, fI, fJ, jU int32
	var rk, jV, rl, rm, fK, jW, dF, rn, ro, dG, rp, fL, jX, rq, jY, rr int32
	var rs, dH, jZ, dI, rt, ck, ru, j0, j1, j2, rv, rw, rx, j3, fM, j4 int32
	var cl, j5, ry, j6, fN, j7, rz, j8, rA, av, rB, aw, j9, ka, kb, kc int32
	var kd, rC, fO, rD, ke, rE, bi, fP, fQ, fR, kf, kg, dJ, rF, rG, cm int32
	var rH, rI, cn, rJ, fS, kh, ki, co, rK, cp, fT, fU, rL, rM, kj, rN int32
	var dK, kk, cq, kl, rO, ax, rP, km, rQ, rR, dL, rS, rT, fV, fW, kn int32
	var rU, bj, rV, cr, dM, A, bk, cs, ct, cu, ko, cv, aP, fX, dN, rW int32
	var rX, dO, kp, rY, rZ, dP, kq, r0, r1, dQ, r2, r3, dR, fY, r4, r5 int32
	var bl, r6, ay, kr, r7, fZ, ks, r8, kt, r9, sa, ku, kv, dS, sb, sc int32
	var az, cw, cx, aA, sd, kw, se, f0, kx, sf, sg, ky, kz, dT, sh, si int32
	var bm, sj, aB, u, l, sk, aC, sl, kA, kB, sm, f1, kC, sn, kD, q int32
	var kE, so, bn, sp, dU, dV, sq, f, sr, aD, ss, st, f2, kF, su, cy int32
	var sv, sw, aE, sx, sy, bo, kG, sz, aF, kH, f3, f4, sA, i, sB, bp int32
	var f5, sC, kI, f6, kJ, kK, cz, cA, cB, cC, dW, kL, cD, f7, f8, dX int32
	var f9, sD, kM, ga, kN, sE, kO, sF, sG, gb, kP, dY, sH, sI, gc, sJ int32
	var gd, kQ, sK, kR, sL, sM, dZ, kS, d0, sN, cE, sO, kT, kU, kV, sP int32
	var sQ, sR, kW, ge, kX, cF, kY, sS, kZ, gf, k0, sT, k1, gg, gh, gi int32
	var sU, gj, sV, k2, sW, bq, sX, aG, sY, aH, gk, gl, gm, k3, k4, d1 int32
	var sZ, s0, cG, s1, s2, cH, s3, gn int32
	var s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int64
	var k5, d2, k6, gp, gq, tk, k7, k8, tl, tm, tn, to, k9, d3, la, gr int64
	var gs, tp, lb, lc, ld, le, lf, tq, tr, ts, tt, lg, d4, lh, gt, gu int64
	var tu, li, tv, tw, tx, lj, d5, lk, gv, gw, ty, ll, lm, tz, tA, tB int64
	var tC, ln, d6, lo, gx, gy, tD, lp, lq, lr, ls, lt, d7, lu, lv, lw int64
	var lx, tE, tF, tG, tH, ly, lz, lA, lB, lC, d8, lD, gz, gA, tI, lE int64
	var tJ, tK, tL, lF, d9, lG, gB, gC, tM, lH, lI, lJ, lK, lL, lM, lN int64
	var tN, lO, ea, lP, gD, gE, tO, lQ, lR, lS, lT, eb, lU, lV, lW, lX int64
	var lY, lZ, l4, l5, l6, l7, tP int64
	L = 0
	l8 = m.G0
	b = l8 - 320
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(d) {
		goto aH
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)))
	if br != 0 {
		goto aI
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if l9 == 255 {
		goto aJ
	}
	aQ = l1 + 48
aK:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+12)))
	if ma != 2 {
		goto aL
	}
aI:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if mb != 0 {
		goto aM
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	if d == 0 {
		goto aN
	}
	gF = d + -1
	mc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(gF) < uint32(mc) {
		goto aO
	}
aN:
	md = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cp = md
	fT = 2
aP:
	fU = fT & 255
	switch br {
	default:
		cq = fU
	case 1:
		goto aQ
	case 2:
		goto aR
	}
E:
	kl = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(cq) < uint32(kl) {
		goto aS
	}
	rO = m.G0
	ax = rO - 32
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = kl
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = cq
	lQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = lQ | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = lQ | base.I64_extend_i32_u(ax+12)
	Fn8594(m, 16778292, ax+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 320
	return
k:
	tP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tP
	gl = b + 272
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	k3 = 2
	if uint32(k3) < uint32(gm) {
		goto aT
	}
	k4 = k3
aU:
	switch k4 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	}
	d1 = Fn12722(m, 12)
	a = m.M
	if d1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = d
	sZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(sZ)
	gn = d1
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gn
	goto a
G:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cI)+96)))
	cp = mf
	fT = rK
	goto aP
aY:
	kh = b + 80
	ki = l1 + 608 + int32(uint32(cI)>>3)&16
	lO = *(*int64)(unsafe.Add(a, uint32(ki)))
	ea = *(*int64)(unsafe.Add(a, uint32(ki+8)))
	co = cI & 127
	if co&64 == 0 {
		goto aZ
	}
	gD = int64(uint64(ea) >> (uint(base.I64_extend_i32_u(co+-64)) % 64))
	gE = 0
H:
	*(*int64)(unsafe.Add(a, uint32(kh))) = gD
	*(*int64)(unsafe.Add(a, uint32(kh)+8)) = gE
	tO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if tO&1 == 0 {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto k
l:
	tN = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tN
	fQ = b + 272
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	kf = 2
	if uint32(kf) < uint32(fR) {
		goto a0
	}
	kg = kf
a1:
	switch kg {
	default:
	case 1:
		goto a2
	case 2:
		goto a3
	}
	dJ = Fn12722(m, 12)
	a = m.M
	if dJ == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = d
	rF = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(rF)
	fS = dJ
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fS
	goto a
J:
	fv = fu & 255
	switch br {
	default:
		cb = fv
	case 1:
		goto a5
	case 2:
		goto a6
	}
K:
	jv = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(cb) < uint32(jv) {
		goto a7
	}
	qv = m.G0
	ao = qv - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = jv
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cb
	lH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = lH | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = lH | base.I64_extend_i32_u(ao+12)
	Fn8594(m, 16778292, ao+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cJ)+96)))
	ca = mj
	fu = qr
	goto J
a8:
	jr = b + 32
	js = l1 + 608 + int32(uint32(cJ)>>3)&16
	lF = *(*int64)(unsafe.Add(a, uint32(js)))
	d9 = *(*int64)(unsafe.Add(a, uint32(js+8)))
	b9 = cJ & 127
	if b9&64 == 0 {
		goto a9
	}
	gB = int64(uint64(d9) >> (uint(base.I64_extend_i32_u(b9+-64)) % 64))
	gC = 0
M:
	*(*int64)(unsafe.Add(a, uint32(jr))) = gB
	*(*int64)(unsafe.Add(a, uint32(jr)+8)) = gC
	tM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if tM&1 == 0 {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto l
N:
	tL = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tL
	fr = b + 272
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	jp = 2
	if uint32(jp) < uint32(fs) {
		goto ba
	}
	jq = jp
bb:
	switch jq {
	default:
	case 1:
		goto bc
	case 2:
		goto bd
	}
	dt = Fn12722(m, 12)
	a = m.M
	if dt == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+4)) = d
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(qm)
	ft = dt
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ft
	goto a
P:
	ib = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	eS = eR & 255
	if uint32(eS) < uint32(ib) {
		goto bf
	}
	oy = m.G0
	Z = oy - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ib
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eS
	ll = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = ll | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = ll | base.I64_extend_i32_u(Z+12)
	Fn8594(m, 16778292, Z+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cL)+96)))
	eR = ox
	c7 = mo
	goto P
bg:
	h9 = b + 240
	ia = l1 + 608 + int32(uint32(cL)>>3)&16
	lj = *(*int64)(unsafe.Add(a, uint32(ia)))
	d5 = *(*int64)(unsafe.Add(a, uint32(ia+8)))
	bQ = cL & 127
	if bQ&64 == 0 {
		goto bh
	}
	gv = int64(uint64(d5) >> (uint(base.I64_extend_i32_u(bQ+-64)) % 64))
	gw = 0
R:
	*(*int64)(unsafe.Add(a, uint32(h9))) = gv
	*(*int64)(unsafe.Add(a, uint32(h9)+8)) = gw
	ty = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if ty&1 == 0 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto N
S:
	tx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tx
	eO = b + 272
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	h7 = 2
	if uint32(h7) < uint32(eP) {
		goto bi
	}
	h8 = h7
bj:
	switch h8 {
	default:
	case 1:
		goto bk
	case 2:
		goto bl
	}
	c6 = Fn12722(m, 12)
	a = m.M
	if c6 == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = d
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(os)
	eQ = c6
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eQ
	goto a
U:
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	ef = ee & 255
	if uint32(ef) < uint32(gN) {
		goto bn
	}
	mu = m.G0
	N = mu - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ef
	k7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = k7 | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = k7 | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cM)+96)))
	ee = mt
	cN = ms
	goto U
bo:
	gL = b + 160
	gM = l1 + 608 + int32(uint32(cM)>>3)&16
	k5 = *(*int64)(unsafe.Add(a, uint32(gM)))
	d2 = *(*int64)(unsafe.Add(a, uint32(gM+8)))
	bt = cM & 127
	if bt&64 == 0 {
		goto bp
	}
	gp = int64(uint64(d2) >> (uint(base.I64_extend_i32_u(bt+-64)) % 64))
	gq = 0
W:
	*(*int64)(unsafe.Add(a, uint32(gL))) = gp
	*(*int64)(unsafe.Add(a, uint32(gL)+8)) = gq
	tk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if tk&1 == 0 {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 4
	goto S
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aL:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if mk != 0 {
		goto bq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	gH = *(*int32)(unsafe.Add(a, uint32(cK)+316))
	if d == 0 {
		goto br
	}
	gI = d + -1
	ml = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(gI) < uint32(ml) {
		goto bs
	}
br:
	mm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eR = 2
	c7 = mm
	goto P
aJ:
	aQ = 19770560
	goto aK
aM:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	if d == 0 {
		goto bt
	}
	gG = d + -1
	mg = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(gG) < uint32(mg) {
		goto bu
	}
bt:
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ca = mh
	fu = 2
	goto J
aO:
	me = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(me+gF))))
	mf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s4 = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	s5 = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	s6 = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	s7 = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(s4|s5|(s6|s7) == 0) == 0 {
		goto aY
	}
	goto G
bu:
	mi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(mi+gG))))
	mj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	s8 = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	s9 = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	ta = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tb = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(s8|s9|(ta|tb) == 0) == 0 {
		goto a8
	}
	goto L
bq:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	gJ = *(*int32)(unsafe.Add(a, uint32(bs)+316))
	if d == 0 {
		goto bv
	}
	gK = d + -1
	mp = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(gK) < uint32(mp) {
		goto bw
	}
bv:
	mq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ee = 2
	cN = mq
	goto U
bs:
	mn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(mn+gI))))
	mo = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	tc = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	td = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	te = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tf = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(tc|td|(te|tf) == 0) == 0 {
		goto bg
	}
	goto Q
bw:
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(mr+gK))))
	ms = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	tg = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	th = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	ti = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tj = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(tg|th|(ti|tj) == 0) == 0 {
		goto bo
	}
	goto V
bp:
	if bt == 0 {
		gp = k5
		gq = d2
		goto W
	}
	k6 = base.I64_extend_i32_u(bt)
	gp = d2<<(uint(base.I64_extend_i32_u(64-bt))%64) | int64(uint64(k5)>>(uint(k6)%64))
	gq = int64(uint64(d2) >> (uint(k6) % 64))
	goto W
bn:
	mv = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	gO = *(*int32)(unsafe.Add(a, uint32(mv+ef<<2)))
	if -1 < gO {
		gP = gO
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11535(m, b+256, b+272, 0, cN, ee)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if mw != -1 {
		goto S
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+260))
	gP = mx
bx:
	my = *(*int32)(unsafe.Add(a, uint32(aQ)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(gQ)+8))
	gR = my + (mz+-1)&-8 + 8
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	m.T0[gS].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, gR, B, r, d, c)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if mA != 1 {
		h6 = 0
		goto X
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if gJ == 0 {
		by = gP
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(gT)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	eg = b + 272
	mB = m.G0
	v = mB - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aI
	gU = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	if uint32(c+gT) < uint32(aI) {
		goto by
	}
	if uint32(c) <= uint32(gU) {
		goto bz
	}
by:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = gU
	k8 = 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(k8)%64) | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(k8)%64) | base.I64_extend_i32_u(v+4)
	Fn8594(m, 16778523, v+16, 19766456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h6
	goto a
m:
	tw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tw
	eL = b + 312
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	h4 = 2
	if uint32(h4) < uint32(eM) {
		goto bA
	}
	h5 = h4
bB:
	switch h5 {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	}
	c5 = Fn12722(m, 12)
	a = m.M
	if c5 == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = bu
	on = 1
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(on)
	eN = c5
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eN
	h6 = 2
	goto X
c:
	mQ = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if mQ&1 == 0 {
		goto bF
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	el = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(el) < uint32(ek) {
		goto bG
	}
	g2 = el - ek
bH:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = mR + g2
bF:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aI
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = aI
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(c) <= uint32(aI) {
		a0 = by
		goto bI
	}
	bz = l1 + 352
	em = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	g3 = l1 + 608
	aR = by
	w = aI
bJ:
	if 134217727 < uint32(aR) {
		goto bK
	}
	if uint32(c) <= uint32(w) {
		c1 = aR
		c2 = w
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	en = aR
	aJ = w
bL:
	cR = B + aJ
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(bz+mT))))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+(en+mU)<<2)))
	g4 = aJ + 3
	if uint32(c) <= uint32(g4) {
		goto Z
	}
	if 134217728 <= uint32(cS) {
		goto Z
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(cR+1))))
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(bz+mV))))
	cT = *(*int32)(unsafe.Add(a, uint32(cQ+(cS+mW)<<2)))
	if 134217727 < uint32(cT) {
		goto bM
	}
	g5 = 2
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(cR+g5))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(bz+mX))))
	cU = *(*int32)(unsafe.Add(a, uint32(cQ+(cT+mY)<<(uint(g5)%32))))
	if 134217727 < uint32(cU) {
		goto bN
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(cR+3))))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+mZ))))
	cV = *(*int32)(unsafe.Add(a, uint32(cQ+(cU+m0)<<2)))
	if 134217727 < uint32(cV) {
		goto bO
	}
	eo = aJ + 4
	if uint32(eo) < uint32(c) {
		en = cV
		aJ = eo
		goto bL
	}
	c1 = cV
	c2 = eo
n:
	aY = c1
	aZ = c2 + 1
d:
	if uint32(aZ) < uint32(c) {
		aR = aY
		w = aZ
		goto bJ
	}
	a0 = aY
bI:
	if uint32(c) < uint32(r) {
		goto bP
	}
	hC = b + 104
	n0 = m.G0
	X = n0 - 16
	m.G0 = X
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	hD = n1 + 1
	eE = hD + a0&134217727
	hE = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(hE) <= uint32(eE) {
		goto bQ
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(n2+eE<<2)))
	if hF <= -1 {
		goto bR
	}
	hG = 0
	hH = hF
bS:
	*(*int32)(unsafe.Add(a, uint32(hC))) = hG
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = hH
	m.G0 = X + 16
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n5&1 == 0 {
		goto bT
	}
	c3 = Fn12722(m, 12)
	a = m.M
	if c3 != 0 {
		goto bU
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bu == 0 {
		goto bW
	}
	gV = bu + -1
	mC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(gV) < uint32(mC) {
		goto bX
	}
bW:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bw = mD
	eh = mE
	ei = 2
bY:
	ej = ei & 255
	switch eh {
	default:
		bx = ej
	case 1:
		goto bZ
	case 2:
		goto b0
	}
aa:
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bx) < uint32(g0) {
		goto b1
	}
	mM = m.G0
	O = mM - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = g0
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bx
	lb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = lb | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = lb | base.I64_extend_i32_u(O+12)
	Fn8594(m, 16778292, O+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(eg)+16)) = aI
	m.G0 = v + 32
	goto bV
bX:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(mF+gV))))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+276))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	tl = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	tm = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	tn = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	to = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if tl|tm|(tn|to) == 0 {
		goto b2
	}
	gW = b + 144
	gX = l1 + 608 + int32(uint32(cO)>>3)&16
	k9 = *(*int64)(unsafe.Add(a, uint32(gX)))
	d3 = *(*int64)(unsafe.Add(a, uint32(gX+8)))
	bv = cO & 127
	if bv&64 == 0 {
		goto b3
	}
	gr = int64(uint64(d3) >> (uint(base.I64_extend_i32_u(bv+-64)) % 64))
	gs = 0
ab:
	*(*int64)(unsafe.Add(a, uint32(gW))) = gr
	*(*int64)(unsafe.Add(a, uint32(gW)+8)) = gs
	tp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if tp&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(cO)
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
		goto m
	}
b2:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cO)+96)))
	bw = mG
	eh = mH
	ei = mI
	goto bY
b3:
	if bv == 0 {
		gr = k9
		gs = d3
		goto ab
	}
	la = base.I64_extend_i32_u(bv)
	gr = d3<<(uint(base.I64_extend_i32_u(64-bv))%64) | int64(uint64(k9)>>(uint(la)%64))
	gs = int64(uint64(d3) >> (uint(la) % 64))
	goto ab
b0:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if mJ == 1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto m
bZ:
	bx = ej + 6
	goto aa
b4:
	mK = *(*int32)(unsafe.Add(a, uint32(bs)+348))
	if !(uint32(mK) <= uint32(bw)) {
		bx = bw*6 + ej + 12
		goto aa
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	mL = m.G0
	cP = mL - 16
	m.G0 = cP
	gZ = int32(1) << (uint(gY) % 32)
	if !(26 < uint32(gY&31)) {
		m.G0 = cP + 16
		by = int32(int64(gZ) | int64(int32(1073741824)))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = base.I64_extend_i32_u(gZ)
	Fn8600(m, 20105300, 43, cP+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	mN = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	g1 = *(*int32)(unsafe.Add(a, uint32(mN+bx<<2)))
	if -1 < g1 {
		by = g1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn11535(m, b+304, b+312, eh, bw, ei)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if mO != -1 {
		goto m
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	by = mP
	goto c
bG:
	g2 = ek - el
	goto bH
b5:
	eD = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(j) < uint32(eD) {
		goto b6
	}
	hB = j - eD
b7:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nZ + hB
	goto a
b8:
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ho
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nY = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(j) < uint32(eC) {
		goto b9
	}
	hA = j - eC
ca:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nY + hA
	goto a
o:
	tv = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tv
	ez = b + 312
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	hy = 2
	if uint32(hy) < uint32(eA) {
		goto cb
	}
	hz = hy
cc:
	switch hz {
	default:
	case 1:
		goto cd
	case 2:
		goto ce
	}
	c0 = Fn12722(m, 12)
	a = m.M
	if c0 == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bE
	nT = 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(nT)
	eB = c0
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
ad:
	ey = ex & 255
	switch ew {
	default:
		bH = ey
	case 1:
		goto cg
	case 2:
		goto ch
	}
ae:
	hw = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bH) < uint32(hw) {
		goto ci
	}
	nP = m.G0
	W = nP - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = hw
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bH
	li = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = li | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = li | base.I64_extend_i32_u(W+12)
	Fn8594(m, 16778292, W+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+96+cY))))
	ew = nH
	ex = nM
	bG = nG
	goto ad
cj:
	ht = b + 112
	hu = g3 + int32(uint32(cY)>>3)&16
	lg = *(*int64)(unsafe.Add(a, uint32(hu)))
	d4 = *(*int64)(unsafe.Add(a, uint32(hu+8)))
	bF = cY & 127
	if bF&64 == 0 {
		goto ck
	}
	gt = int64(uint64(d4) >> (uint(base.I64_extend_i32_u(bF+-64)) % 64))
	gu = 0
ag:
	*(*int64)(unsafe.Add(a, uint32(ht))) = gt
	*(*int64)(unsafe.Add(a, uint32(ht)+8)) = gu
	tu = *(*int64)(unsafe.Add(a, uint32(b)+112))
	if tu&1 == 0 {
		goto af
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
	goto o
cl:
	nL = m.G0
	aX = nL - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aX))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aX)
	Fn8594(m, 16780778, aX+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	nJ = m.G0
	V = nJ - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 19774604
	nK = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+28)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = 19774672
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = V + 12
	Fn11145(m, V+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	nI = m.G0
	aW = nI - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aW))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aW)
	Fn8594(m, 16780778, aW+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if 134217727 < uint32(s) {
		goto co
	}
	c1 = s
	c2 = j
	goto n
e:
	if bB <= -1 {
		goto cp
	}
	s = bB
	j = R
	goto p
Z:
	bA = en
	bB = cS
	R = aJ
	goto e
bN:
	bA = cT
	bB = cU
	R = aJ + 2
	goto e
bM:
	bA = cS
	bB = cT
	R = aJ + 1
	goto e
bO:
	bA = cU
	bB = cV
	R = g4
	goto e
bK:
	m1 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if m1 != 0 {
		goto cq
	}
	m2 = m.G0
	aS = m2 - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aS))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aS)
	Fn8594(m, 16780778, aS+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = w
	if uint32(w) < uint32(r) {
		goto cr
	}
	m3 = m.G0
	P = m3 - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = w
	lc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = lc | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = lc | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19774588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+w))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+g6))))
	ep = aR&134217727 + m4
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(g7) <= uint32(ep) {
		goto cs
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	g8 = *(*int32)(unsafe.Add(a, uint32(m5+ep<<2)))
	if g8 <= -1 {
		goto ct
	}
	g9 = 0
	ha = g8
cu:
	if g9&1 == 0 {
		goto cv
	}
	cW = Fn12722(m, 12)
	a = m.M
	if cW != 0 {
		goto cw
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m9 = m.G0
	Q = m9 - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = g7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ep
	ld = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = ld | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = ld | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+128, b+272, aR, g6<<8)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g9 = m7
	ha = m6
	goto cu
cv:
	s = ha
	j = w
	goto p
cx:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cW
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = w
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(m8)
	goto cx
cp:
	na = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if na != 1 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = R
	hb = b + 136
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(B+R))))
	nc = m.G0
	S = nc - 16
	m.G0 = S
	hc = nb & 255
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+hc)+352)))
	eq = bA&134217727 + nd
	hd = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(hd) <= uint32(eq) {
		goto cy
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	he = *(*int32)(unsafe.Add(a, uint32(ne+eq<<2)))
	if he <= -1 {
		goto cz
	}
	hg = 0
	hh = he
cA:
	*(*int32)(unsafe.Add(a, uint32(hb))) = hg
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = hh
	m.G0 = S + 16
	nh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nh&1 == 0 {
		goto cB
	}
	cX = Fn12722(m, 12)
	a = m.M
	if cX != 0 {
		goto cC
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn8611(m, eq, hd, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l1
	hf = 8
	Fn11538(m, S, S+hf, bA, hc<<(uint(hf)%32))
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(S)))
	hg = ng
	hh = nf
	goto cA
cB:
	nj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	s = nj
	j = R
	goto p
cD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cX
	goto a
cC:
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = R
	ni = 1
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(ni)
	goto cD
co:
	if s&268435456 != 0 {
		goto cE
	}
	if s&134217728 != 0 {
		goto cF
	}
	if s&1073741824 != 0 {
		goto cG
	}
	if s&536870912 == 0 {
		goto cm
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if nk != 1 {
		goto cl
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	er = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(j) < uint32(er) {
		goto cH
	}
	hi = j - er
cI:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nl + hi
	if uint32(r) <= uint32(j) {
		goto cJ
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(B+j))))
	bC = Fn12722(m, 12)
	a = m.M
	if bC != 0 {
		goto cK
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	m.T0[gS].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, gR, B, r, j, c)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if nx != 1 {
		goto cL
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if uint32(j) < uint32(U) {
		goto cM
	}
	c1 = s
	c2 = j
	goto n
cF:
	nr = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	ns = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	hj = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if nr == 1 {
		goto cN
	}
	es = int32(uint32(s&134217727) >> (uint(em) % 32))
	if uint32(hj) <= uint32(es) {
		goto cO
	}
	hk = ns + es<<3
	bD = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if bD == 0 {
		goto cP
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(hl+8))))
	if nt&2 != 0 {
		goto cQ
	}
cN:
	ho = 0
cR:
	nv = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if nv&1 != 0 {
		goto b8
	}
	nw = m.G0
	aU = nw - 16
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aU))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aU)
	Fn8594(m, 16780778, aU+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	np = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if np&1 != 0 {
		goto b5
	}
	nq = m.G0
	aT = nq - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aT))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aT)
	Fn8594(m, 16780778, aT+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	hi = er - j
	goto cI
cJ:
	no = m.G0
	T = no - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	le = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = le | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = le | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19774688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC
	goto a
cK:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = j
	*(*uint8)(unsafe.Add(a, uint32(bC)+1)) = uint8(nm)
	nn = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(nn)
	goto cS
cT:
	Fn8618(m, 0, 4, hn, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn8611(m, es, hj, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	et = 13
	if uint32(bD) < uint32(et) {
		goto cU
	}
	hn = bD - et
	if uint32(hn) <= 3 {
		goto cT
	}
	nu = *(*int32)(unsafe.Add(a, uint32(hl+21)))
	ho = nu
	goto cR
cP:
	hm = 0
	Fn8611(m, hm, hm, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	Fn8618(m, et, bD, bD, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if gJ == 0 {
		aY = s
		aZ = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = B
	hq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(hq)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ev = b + 272
	nB = m.G0
	x = nB - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	hr = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	if uint32(c+hq) < uint32(U) {
		goto cV
	}
	if uint32(c) <= uint32(hr) {
		goto cW
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = hr
	lf = 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(lf)%64) | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(lf)%64) | base.I64_extend_i32_u(x+4)
	Fn8594(m, 16778523, x+16, 19766456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	ny = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ny != 1 {
		goto cX
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(c) < uint32(eu) {
		goto cY
	}
	hp = c - eu
cZ:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = nz + hp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cX:
	nA = m.G0
	aV = nA - 16
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(aV))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aV)
	Fn8594(m, 16780778, aV+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	hp = eu - c
	goto cZ
c0:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bE == 0 {
		goto c1
	}
	hs = bE + -1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(hs) < uint32(nC) {
		goto c2
	}
c1:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+276))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ew = nE
	ex = 2
	bG = nD
	goto ad
cW:
	*(*int32)(unsafe.Add(a, uint32(ev)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(ev)+16)) = U
	m.G0 = x + 32
	goto c0
c2:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+280))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(nF+hs))))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+276))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	tq = *(*int64)(unsafe.Add(a, uint32(g3)))
	tr = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	ts = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tt = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(tq|tr|(ts|tt) == 0) == 0 {
		goto cj
	}
	goto af
ck:
	if bF == 0 {
		gt = lg
		gu = d4
		goto ag
	}
	lh = base.I64_extend_i32_u(bF)
	gt = d4<<(uint(base.I64_extend_i32_u(64-bF))%64) | int64(uint64(lg)>>(uint(lh)%64))
	gu = int64(uint64(d4) >> (uint(lh) % 64))
	goto ag
ch:
	if mS&255 == 1 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto o
cg:
	bH = ey + 6
	goto ae
c3:
	nN = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	if !(uint32(nN) <= uint32(bG)) {
		bH = bG*6 + ey + 12
		goto ae
	}
	nO = m.G0
	cZ = nO - 16
	m.G0 = cZ
	hv = int32(1) << (uint(em) % 32)
	if !(26 < uint32(em&31)) {
		m.G0 = cZ + 16
		aY = int32(int64(hv) | int64(int32(1073741824)))
		aZ = U
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = base.I64_extend_i32_u(hv)
	Fn8600(m, 20105300, 43, cZ+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	nQ = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	hx = *(*int32)(unsafe.Add(a, uint32(nQ+bH<<2)))
	if -1 < hx {
		aY = hx
		aZ = U
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn11535(m, b+304, b+312, ew, bG, ex)
	a = m.M
	nR = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if nR != -1 {
		goto o
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aY = nS
	aZ = U
	goto d
c4:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if bE == 0 {
		goto c6
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+4)))
	bJ = Fn12722(m, 12)
	a = m.M
	if bJ == 0 {
		goto c4
	}
	*(*uint8)(unsafe.Add(a, uint32(bJ)+1)) = uint8(nW)
	nX = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(nX)
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bE + -1
	eB = bJ
	goto ac
ce:
	nU = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	bI = Fn12722(m, 12)
	a = m.M
	if bI == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = nU
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = eA
	nV = 3
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(nV)
	eB = bI
	goto ac
cb:
	hz = eA + -3
	goto cc
c6:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	hA = eC - j
	goto ca
b6:
	hB = eD - j
	goto b7
ah:
	ok = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ok != 1 {
		goto c7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h1
	ol = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(eK) {
		goto c8
	}
	h3 = c - eK
c9:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = ol + h3
	goto a
ai:
	h0 = a0
	h1 = 0
	h2 = r
	goto ah
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eJ
	goto a
da:
	c4 = Fn12722(m, 12)
	a = m.M
	if c4 != 0 {
		goto db
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	if eG&536870912 == 0 {
		goto ai
	}
	bL = Fn12722(m, 12)
	a = m.M
	if bL != 0 {
		goto dd
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	hT = 1
	od = *(*int32)(unsafe.Add(a, uint32(bs+348)))
	oe = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	of = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	hU = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if od == hT {
		goto de
	}
	eH = int32(uint32(hR&134217727) >> (uint(oe) % 32))
	if uint32(hU) <= uint32(eH) {
		goto df
	}
	hV = of + eH<<3
	bK = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	if bK == 0 {
		goto dg
	}
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(hW+8))))
	if og&2 != 0 {
		goto dh
	}
de:
	hZ = 0
di:
	h0 = hZ
	h1 = hT
	h2 = hS
	goto ah
bP:
	hJ = b + 96
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(B+c))))
	n7 = m.G0
	Y = n7 - 16
	m.G0 = Y
	hL = hK & 255
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+hL)+352)))
	eF = a0&134217727 + n8
	hM = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(hM) <= uint32(eF) {
		goto dj
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	hN = *(*int32)(unsafe.Add(a, uint32(n9+eF<<2)))
	if hN <= -1 {
		goto dk
	}
	hP = 0
	hQ = hN
dl:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hP
	*(*int32)(unsafe.Add(a, uint32(hJ)+4)) = hQ
	m.G0 = Y + 16
	oc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if oc&1 != 0 {
		goto da
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eG&134217728 == 0 {
		goto dc
	}
	hR = eG
	hS = c
	goto aj
bQ:
	Fn8611(m, eE, hE, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l1
	Fn11538(m, X, X+8, a0, hD<<16|1)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(X)))
	hG = n4
	hH = n3
	goto bS
bT:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hI&134217728 != 0 {
		hR = hI
		hS = r
		goto aj
	}
	goto ai
dm:
	eJ = c3
	goto q
bU:
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = r
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(n6)
	goto dm
dj:
	Fn8611(m, eF, hM, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l1
	hO = 8
	Fn11538(m, Y, Y+hO, a0, hL<<(uint(hO)%32))
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(Y)))
	hP = ob
	hQ = oa
	goto dl
dn:
	Fn8618(m, 0, 4, hY, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn8611(m, eH, hU, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	eI = 13
	if uint32(bK) < uint32(eI) {
		goto do
	}
	hY = bK - eI
	if uint32(hY) <= 3 {
		goto dn
	}
	oh = *(*int32)(unsafe.Add(a, uint32(hW+21)))
	hZ = oh
	goto di
dg:
	hX = 0
	Fn8611(m, hX, hX, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn8618(m, eI, bK, bK, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	eJ = bL
	goto q
dd:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(bL)+1)) = uint8(hK)
	oi = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(oi)
	goto dp
dq:
	eJ = c4
	goto q
db:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = c
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(oj)
	goto dq
c7:
	om = m.G0
	a1 = om - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a1))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a1)
	Fn8594(m, 16780778, a1+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	h3 = eK - c
	goto c9
dr:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if bu == 0 {
		goto dt
	}
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+4)))
	bN = Fn12722(m, 12)
	a = m.M
	if bN == 0 {
		goto dr
	}
	*(*uint8)(unsafe.Add(a, uint32(bN)+1)) = uint8(oq)
	or = 0
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(or)
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bu + -1
	eN = bN
	goto Y
bD:
	oo = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	bM = Fn12722(m, 12)
	a = m.M
	if bM == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = oo
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = eM
	op = 3
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(op)
	eN = bM
	goto Y
bA:
	h5 = eM + -3
	goto bB
dt:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if d == 0 {
		goto dw
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+4)))
	bP = Fn12722(m, 12)
	a = m.M
	if bP == 0 {
		goto du
	}
	*(*uint8)(unsafe.Add(a, uint32(bP)+1)) = uint8(ov)
	ow = 0
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(ow)
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = d + -1
	eQ = bP
	goto T
bl:
	ot = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	bO = Fn12722(m, 12)
	a = m.M
	if bO == 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = ot
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = eP
	ou = 3
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(ou)
	eQ = bO
	goto T
bi:
	h8 = eP + -3
	goto bj
dw:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if bQ == 0 {
		gv = lj
		gw = d5
		goto R
	}
	lk = base.I64_extend_i32_u(bQ)
	gv = d5<<(uint(base.I64_extend_i32_u(64-bQ))%64) | int64(uint64(lj)>>(uint(lk)%64))
	gw = int64(uint64(d5) >> (uint(lk) % 64))
	goto R
bf:
	oz = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	ic = *(*int32)(unsafe.Add(a, uint32(oz+eS<<2)))
	if -1 < ic {
		id = ic
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11535(m, b+256, b+272, 0, c7, eR)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if oA != -1 {
		goto N
	}
	oB = *(*int32)(unsafe.Add(a, uint32(b)+260))
	id = oB
dx:
	oC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ie = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ig = oC + (oD+-1)&-8 + 8
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	m.T0[ih].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, ig, C, o, d, c)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if oE != 1 {
		jo = 0
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if gH == 0 {
		bV = id
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = C
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(ii)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ii
	eT = b + 272
	oF = m.G0
	y = oF - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aK
	ij = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if uint32(c+1) < uint32(aK) {
		goto dy
	}
	if uint32(c) <= uint32(ij) {
		goto dz
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ij
	lm = 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(lm)%64) | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(lm)%64) | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778523, y+16, 19766456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jo
	goto a
r:
	tK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = tK
	fo = b + 312
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	jm = 2
	if uint32(jm) < uint32(fp) {
		goto dA
	}
	jn = jm
dB:
	switch jn {
	default:
	case 1:
		goto dC
	case 2:
		goto dD
	}
	ds = Fn12722(m, 12)
	a = m.M
	if ds == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = bR
	qh = 1
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(qh)
	fq = ds
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fq
	jo = 2
	goto ak
f:
	oU = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if oU&1 == 0 {
		goto dF
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	eX = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(eY) < uint32(eX) {
		goto dG
	}
	ir = eY - eX
dH:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = oV + ir
dF:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aK
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = aK
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(aK) < uint32(c) {
		goto dI
	}
	a9 = bV
	dn = 0
	do = L
	dp = L
am:
	if uint32(c) < uint32(o) {
		goto dJ
	}
	iX = b + 184
	pU = m.G0
	am = pU - 16
	m.G0 = am
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	iY = pV + 1
	fe = iY + a9&134217727
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(iZ) <= uint32(fe) {
		goto dK
	}
	pW = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	i0 = *(*int32)(unsafe.Add(a, uint32(pW+fe<<2)))
	if i0 <= -1 {
		goto dL
	}
	i1 = 0
	i2 = i0
dM:
	*(*int32)(unsafe.Add(a, uint32(iX))) = i1
	*(*int32)(unsafe.Add(a, uint32(iX)+4)) = i2
	m.G0 = am + 16
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if pZ&1 == 0 {
		goto dN
	}
	dq = Fn12722(m, 12)
	a = m.M
	if dq != 0 {
		goto dO
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bR == 0 {
		goto dQ
	}
	ik = bR + -1
	oG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if uint32(ik) < uint32(oG) {
		goto dR
	}
dQ:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	bT = oH
	eU = oI
	eV = 2
dS:
	eW = eV & 255
	switch eU {
	default:
		bU = eW
	case 1:
		goto dT
	case 2:
		goto dU
	}
an:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bU) < uint32(ip) {
		goto dV
	}
	oQ = m.G0
	aa = oQ - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ip
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bU
	lp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = lp | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = lp | base.I64_extend_i32_u(aa+12)
	Fn8594(m, 16778292, aa+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(eT)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(eT)+16)) = aK
	m.G0 = y + 32
	goto dP
dR:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(oJ+ik))))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+276))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	tz = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	tA = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	tB = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tC = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if tz|tA|(tB|tC) == 0 {
		goto dW
	}
	il = b + 224
	im = l1 + 608 + int32(uint32(c8)>>3)&16
	ln = *(*int64)(unsafe.Add(a, uint32(im)))
	d6 = *(*int64)(unsafe.Add(a, uint32(im+8)))
	bS = c8 & 127
	if bS&64 == 0 {
		goto dX
	}
	gx = int64(uint64(d6) >> (uint(base.I64_extend_i32_u(bS+-64)) % 64))
	gy = 0
ao:
	*(*int64)(unsafe.Add(a, uint32(il))) = gx
	*(*int64)(unsafe.Add(a, uint32(il)+8)) = gy
	tD = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if tD&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(c8)
		*(*int32)(unsafe.Add(a, uint32(b)+304)) = 4
		goto r
	}
dW:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c8)+96)))
	bT = oK
	eU = oL
	eV = oM
	goto dS
dX:
	if bS == 0 {
		gx = ln
		gy = d6
		goto ao
	}
	lo = base.I64_extend_i32_u(bS)
	gx = d6<<(uint(base.I64_extend_i32_u(64-bS))%64) | int64(uint64(ln)>>(uint(lo)%64))
	gy = int64(uint64(d6) >> (uint(lo) % 64))
	goto ao
dU:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if oN == 1 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 2
	goto r
dT:
	bU = eW + 6
	goto an
dY:
	oO = *(*int32)(unsafe.Add(a, uint32(cK)+348))
	if !(uint32(oO) <= uint32(bT)) {
		bU = bT*6 + eW + 12
		goto an
	}
	in = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	oP = m.G0
	c9 = oP - 16
	m.G0 = c9
	io = int32(1) << (uint(in) % 32)
	if !(26 < uint32(in&31)) {
		m.G0 = c9 + 16
		bV = int32(int64(io) | int64(int32(1073741824)))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(io)
	Fn8600(m, 20105300, 43, c9+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	oR = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	iq = *(*int32)(unsafe.Add(a, uint32(oR+bU<<2)))
	if -1 < iq {
		bV = iq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l1
	Fn11535(m, b+304, b+312, eU, bT, eV)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if oS != -1 {
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bV = oT
	goto f
dG:
	ir = eX - eY
	goto dH
dI:
	a2 = l1 + 352
	oW = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	is = l1 + 608
	t = aK
	aL = bV
	aM = 0
	D = L
	E = L
ap:
	if 134217727 < uint32(aL) {
		goto dZ
	}
	if uint32(t) < uint32(c) {
		goto d0
	}
	G = aL
	H = aM
	aj = t
	I = D
	J = E
b:
	iL = aj + 1
	if uint32(c) <= uint32(iL) {
		a9 = G
		dn = H
		do = I
		dp = J
		goto am
	}
	t = iL
	aL = G
	aM = H
	D = I
	E = J
	goto ap
d1:
	fd = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM
	pT = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(g) < uint32(fd) {
		goto d2
	}
	iW = g - fd
d3:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = pT + iW
	goto a
aq:
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = tJ
	fa = b + 272
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	iU = 2
	if uint32(iU) < uint32(fb) {
		goto d4
	}
	iV = iU
d5:
	switch iV {
	default:
	case 1:
		goto d6
	case 2:
		goto d7
	}
	dm = Fn12722(m, 12)
	a = m.M
	if dm == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = F
	pO = 1
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(pO)
	fc = dm
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fc
	goto a
s:
	iT = 0
	if uint32(c) <= uint32(F) {
		a9 = dl
		dn = iT
		do = D
		dp = E
		goto am
	}
	t = F
	aL = dl
	aM = iT
	goto ap
as:
	iR = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	e9 = e8 & 255
	if uint32(e9) < uint32(iR) {
		goto d9
	}
	pK = m.G0
	al = pK - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = iR
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = e9
	lE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = lE | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = lE | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19771548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+96+dk))))
	e8 = pJ
	goto as
ea:
	iP = b + 192
	iQ = is + int32(uint32(dk)>>3)&16
	lC = *(*int64)(unsafe.Add(a, uint32(iQ)))
	d8 = *(*int64)(unsafe.Add(a, uint32(iQ+8)))
	b0 = dk & 127
	if b0&64 == 0 {
		goto eb
	}
	gz = int64(uint64(d8) >> (uint(base.I64_extend_i32_u(b0+-64)) % 64))
	gA = 0
au:
	*(*int64)(unsafe.Add(a, uint32(iP))) = gz
	*(*int64)(unsafe.Add(a, uint32(iP)+8)) = gA
	tI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if tI&1 == 0 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 4
	goto aq
av:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = o
	lB = 32
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(int32(4630))<<(uint(lB)%64) | base.I64_extend_i32_u(b+304)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(int32(4956))<<(uint(lB)%64) | base.I64_extend_i32_u(b+312)
	pH = m.G0
	ak = pH - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = b + 272
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 16778523
	pI = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(pI)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn11145(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	pG = m.G0
	a8 = pG - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a8))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a8)
	Fn8594(m, 16780778, a8+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	iO = 0
	e6 = 4
	e7 = 19774476
	pF = m.G0
	h = pF - 32
	m.G0 = h
	if uint32(a5) < uint32(iO) {
		goto ee
	}
	if uint32(a5) < uint32(e6) {
		goto ef
	}
	ly = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ly | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ly | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	if gH == 0 {
		dl = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	if uint32(c+1) < uint32(F) {
		goto av
	}
	if uint32(o) < uint32(c) {
		goto av
	}
	iN = F + -1
	if uint32(iN) < uint32(o) {
		goto eh
	}
	e8 = 2
	goto as
ei:
	pC = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if pC != 1 {
		goto ej
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	pD = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(e5) {
		goto ek
	}
	iM = c - e5
el:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = pD + iM
	goto a
t:
	if uint32(n) <= 134217727 {
		G = n
		H = aM
		aj = g
		I = D
		J = E
		goto b
	}
	if n&268435456 != 0 {
		goto em
	}
	if n&134217728 != 0 {
		goto en
	}
	if n&1073741824 != 0 {
		goto eo
	}
	if n&536870912 != 0 {
		goto ep
	}
	pl = m.G0
	af = pl - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 19774604
	pm = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+28)) = uint16(pm)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 19774672
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = af + 12
	Fn11145(m, af+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if bY <= -1 {
		goto eq
	}
	n = bY
	g = ad
	goto t
aw:
	bX = eZ
	bY = db
	ad = aN
	goto g
er:
	bX = dc
	bY = dd
	ad = aN + 2
	goto g
es:
	bX = db
	bY = dc
	ad = aN + 1
	goto g
et:
	bX = dd
	bY = de
	ad = iu
	goto g
dZ:
	o5 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if o5 != 0 {
		goto eu
	}
	o6 = m.G0
	a3 = o6 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a3))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a3)
	Fn8594(m, 16780778, a3+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	it = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aN = t
	eZ = aL
ev:
	da = C + aN
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oX))))
	db = *(*int32)(unsafe.Add(a, uint32(bW+(eZ+oY)<<2)))
	iu = aN + 3
	if uint32(c) <= uint32(iu) {
		goto aw
	}
	if 134217728 <= uint32(db) {
		goto aw
	}
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+oZ))))
	dc = *(*int32)(unsafe.Add(a, uint32(bW+(db+o0)<<2)))
	if 134217727 < uint32(dc) {
		goto es
	}
	iv = 2
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(da+iv))))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+o1))))
	dd = *(*int32)(unsafe.Add(a, uint32(bW+(dc+o2)<<(uint(iv)%32))))
	if 134217727 < uint32(dd) {
		goto er
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(da+3))))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+o3))))
	de = *(*int32)(unsafe.Add(a, uint32(bW+(dd+o4)<<2)))
	if 134217727 < uint32(de) {
		goto et
	}
	e0 = aN + 4
	if uint32(e0) < uint32(c) {
		aN = e0
		eZ = de
		goto ev
	}
	G = de
	H = aM
	aj = e0
	I = D
	J = E
	goto b
eu:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = t
	if uint32(t) < uint32(o) {
		goto ew
	}
	o7 = m.G0
	ab = o7 - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = t
	lq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = lq | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = lq | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19774588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(C+t))))
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+iw))))
	e1 = aL&134217727 + o8
	ix = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(ix) <= uint32(e1) {
		goto ex
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	iy = *(*int32)(unsafe.Add(a, uint32(o9+e1<<2)))
	if iy <= -1 {
		goto ey
	}
	iz = 0
	iA = iy
ez:
	if iz&1 == 0 {
		goto eA
	}
	df = Fn12722(m, 12)
	a = m.M
	if df != 0 {
		goto eB
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ex:
	pd = m.G0
	ac = pd - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ix
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = e1
	lr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = lr | base.I64_extend_i32_u(ac+8)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = lr | base.I64_extend_i32_u(ac+12)
	Fn8594(m, 16778292, ac+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+208, b+272, aL, iw<<8)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+208))
	iz = pb
	iA = pa
	goto ez
eA:
	n = iA
	g = t
	goto t
eC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = df
	goto a
eB:
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = t
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(pc)
	goto eC
eq:
	pe = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if pe != 1 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = ad
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(C+ad))))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(a2+iB))))
	e2 = bX + pf
	if uint32(it) <= uint32(e2) {
		goto eE
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bW+e2<<2)))
	if iC <= -1 {
		goto eF
	}
	iD = 0
	iE = iC
eG:
	if iD != 1 {
		n = iE
		g = ad
		goto t
	}
	dg = Fn12722(m, 12)
	a = m.M
	if dg != 0 {
		goto eH
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	pk = m.G0
	ae = pk - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = e2
	ls = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = ls | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = ls | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	pj = m.G0
	a4 = pj - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a4)
	Fn8594(m, 16780778, a4+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+216, b+272, bX, iB<<8)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+216))
	iD = ph
	iE = pg
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dg
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = ad
	pi = 1
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(pi)
	goto eI
eJ:
	m.T0[ih].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+256, ig, C, o, g, c)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if pB != 1 {
		goto ei
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if uint32(g) < uint32(F) {
		goto eg
	}
	G = n
	H = 0
	aj = g
	I = D
	J = E
	goto b
eo:
	pz = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if pz&1 != 0 {
		goto d1
	}
	pA = m.G0
	a6 = pA - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a6))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a6)
	Fn8594(m, 16780778, a6+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	pu = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if pu != 1 {
		goto ec
	}
	pv = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(g) < uint32(e4) {
		goto eK
	}
	iK = g - e4
eL:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = pv + iK
	if uint32(o) <= uint32(g) {
		goto eM
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(C+g))))
	bZ = Fn12722(m, 12)
	a = m.M
	if bZ != 0 {
		goto eN
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
en:
	dh = 1
	iF = 0
	pn = *(*int32)(unsafe.Add(a, uint32(cK)+348))
	if pn != dh {
		goto eO
	}
	G = n
	H = dh
	aj = g
	I = iF
	J = g
	goto b
em:
	if aM == 0 {
		goto eJ
	}
	G = n
	H = 1
	aj = g
	I = D
	J = E
	goto b
eO:
	e3 = int32(uint32(n&134217727) >> (uint(oW&31) % 32))
	iG = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(iG) <= uint32(e3) {
		goto eP
	}
	po = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	iH = po + e3<<3
	p = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if p == 0 {
		goto eQ
	}
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(iI)+8)))
	if pp&2 != 0 {
		goto eR
	}
	G = n
	H = dh
	aj = g
	I = iF
	J = g
	goto b
eP:
	pt = m.G0
	ah = pt - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = iG
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = e3
	lw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = lw | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = lw | base.I64_extend_i32_u(ah+12)
	Fn8594(m, 16778292, ah+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eR:
	if uint32(p) < 13 {
		goto eS
	}
	a5 = p + -13
	if uint32(a5) <= 3 {
		goto ed
	}
	pr = *(*int32)(unsafe.Add(a, uint32(iI)+21))
	G = n
	H = dh
	aj = g
	I = pr
	J = g
	goto b
eQ:
	iJ = 0
	pq = m.G0
	ag = pq - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = iJ
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = iJ
	lt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = lt | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = lt | base.I64_extend_i32_u(ag+12)
	Fn8594(m, 16778292, ag+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eS:
	di = 13
	dj = 19772416
	ps = m.G0
	e = ps - 32
	m.G0 = e
	if uint32(p) < uint32(di) {
		goto eT
	}
	if uint32(p) < uint32(p) {
		goto eU
	}
	d7 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(di) <= uint32(p) {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d7 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d7 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d7 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	lv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lv | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lv | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	lu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lu | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lu | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, dj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	iK = e4 - g
	goto eL
eM:
	py = m.G0
	ai = py - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = g
	lx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = lx | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = lx | base.I64_extend_i32_u(ai+12)
	Fn8594(m, 16778292, ai+16, 19774688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bZ
	goto a
eN:
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = g
	*(*uint8)(unsafe.Add(a, uint32(bZ)+1)) = uint8(pw)
	px = 0
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(px)
	goto eW
ej:
	pE = m.G0
	a7 = pE - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(a7))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(a7)
	Fn8594(m, 16780778, a7+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	iM = e5 - c
	goto el
eh:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(C+iN))))
	tE = *(*int64)(unsafe.Add(a, uint32(is)))
	tF = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	tG = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	tH = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if base.B2i32(tE|tF|(tG|tH) == 0) == 0 {
		goto ea
	}
	goto at
ef:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	lA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = lA | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lA | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = iO
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	lz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = lz | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lz | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, e7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	if b0 == 0 {
		gz = lC
		gA = d8
		goto au
	}
	lD = base.I64_extend_i32_u(b0)
	gz = d8<<(uint(base.I64_extend_i32_u(64-b0))%64) | int64(uint64(lC)>>(uint(lD)%64))
	gA = int64(uint64(d8) >> (uint(lD) % 64))
	goto au
d9:
	pL = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	iS = *(*int32)(unsafe.Add(a, uint32(pL+e9<<2)))
	if -1 < iS {
		dl = iS
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11535(m, b+312, b+272, 0, c7, e8)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if pM != -1 {
		goto aq
	}
	pN = *(*int32)(unsafe.Add(a, uint32(b)+316))
	dl = pN
	goto s
eX:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	if F == 0 {
		goto eZ
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+4)))
	b2 = Fn12722(m, 12)
	a = m.M
	if b2 == 0 {
		goto eX
	}
	*(*uint8)(unsafe.Add(a, uint32(b2)+1)) = uint8(pR)
	pS = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(pS)
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = F + -1
	fc = b2
	goto ar
d7:
	pP = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	b1 = Fn12722(m, 12)
	a = m.M
	if b1 == 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = pP
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fb
	pQ = 3
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(pQ)
	fc = b1
	goto ar
d4:
	iV = fb + -3
	goto d5
eZ:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	iW = fd - g
	goto d3
u:
	qe = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if qe != 1 {
		goto e0
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	qf = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(fn) {
		goto e1
	}
	jl = c - fn
e2:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = qf + jl
	goto a
ax:
	je = 1
	p9 = *(*int32)(unsafe.Add(a, uint32(cK+348)))
	qa = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	qb = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	jf = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if p9 == je {
		goto e3
	}
	fi = int32(uint32(jc&134217727) >> (uint(qa) % 32))
	if uint32(jf) <= uint32(fi) {
		goto e4
	}
	jg = qb + fi<<3
	b4 = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	if b4 == 0 {
		goto e5
	}
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(jh+8))))
	if qc&2 != 0 {
		goto e6
	}
e3:
	jk = 0
e7:
	fk = je
	fl = jk
	fm = jd
	goto u
dN:
	jb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if jb&134217728 == 0 {
		fk = dn
		fl = do
		fm = dp
		goto u
	}
	jc = jb
	jd = o
	goto ax
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fh
	goto a
dJ:
	i3 = b + 176
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(C+c))))
	p1 = m.G0
	an = p1 - 16
	m.G0 = an
	i5 = i4 & 255
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i5)+352)))
	ff = a9&134217727 + p2
	i6 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(i6) <= uint32(ff) {
		goto e8
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	i7 = *(*int32)(unsafe.Add(a, uint32(p3+ff<<2)))
	if i7 <= -1 {
		goto e9
	}
	i9 = 0
	ja = i7
fa:
	*(*int32)(unsafe.Add(a, uint32(i3))) = i9
	*(*int32)(unsafe.Add(a, uint32(i3)+4)) = ja
	m.G0 = an + 16
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if p6&1 != 0 {
		goto fb
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fg&134217728 == 0 {
		goto fc
	}
	jc = fg
	jd = c
	goto ax
dK:
	Fn8611(m, fe, iZ, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l1
	Fn11538(m, am, am+8, a9, iY<<16|1)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(am)))
	i1 = pY
	i2 = pX
	goto dM
fd:
	fh = dq
	goto v
dO:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = o
	p0 = 1
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(p0)
	goto fd
e8:
	Fn8611(m, ff, i6, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = l1
	i8 = 8
	Fn11538(m, an, an+i8, a9, i5<<(uint(i8)%32))
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(an)))
	i9 = p5
	ja = p4
	goto fa
fb:
	dr = Fn12722(m, 12)
	a = m.M
	if dr != 0 {
		goto fe
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	if fg&536870912 == 0 {
		fk = dn
		fl = do
		fm = dp
		goto u
	}
	b3 = Fn12722(m, 12)
	a = m.M
	if b3 != 0 {
		goto ff
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	fh = b3
	goto v
ff:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(i4)
	p7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(p7)
	goto fg
fh:
	fh = dr
	goto v
fe:
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = c
	p8 = 1
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(p8)
	goto fh
fi:
	Fn8618(m, 0, 4, jj, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	Fn8611(m, fi, jf, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	fj = 13
	if uint32(b4) < uint32(fj) {
		goto fj
	}
	jj = b4 - fj
	if uint32(jj) <= 3 {
		goto fi
	}
	qd = *(*int32)(unsafe.Add(a, uint32(jh+21)))
	jk = qd
	goto e7
e5:
	ji = 0
	Fn8611(m, ji, ji, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fj:
	Fn8618(m, fj, b4, b4, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	qg = m.G0
	ba = qg - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(ba))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(ba)
	Fn8594(m, 16780778, ba+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	jl = fn - c
	goto e2
fk:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fl:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	if bR == 0 {
		goto fm
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+4)))
	b6 = Fn12722(m, 12)
	a = m.M
	if b6 == 0 {
		goto fk
	}
	*(*uint8)(unsafe.Add(a, uint32(b6)+1)) = uint8(qk)
	ql = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(ql)
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bR + -1
	fq = b6
	goto al
dD:
	qi = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	b5 = Fn12722(m, 12)
	a = m.M
	if b5 == 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = qi
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = fp
	qj = 3
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(qj)
	fq = b5
	goto al
dA:
	jn = fp + -3
	goto dB
fm:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fn:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	if d == 0 {
		goto fp
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	b8 = Fn12722(m, 12)
	a = m.M
	if b8 == 0 {
		goto fn
	}
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(qp)
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(qq)
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = d + -1
	ft = b8
	goto O
bd:
	qn = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	b7 = Fn12722(m, 12)
	a = m.M
	if b7 == 0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = qn
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = fs
	qo = 3
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(qo)
	ft = b7
	goto O
ba:
	jq = fs + -3
	goto bb
fp:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if b9 == 0 {
		gB = lF
		gC = d9
		goto M
	}
	lG = base.I64_extend_i32_u(b9)
	gB = d9<<(uint(base.I64_extend_i32_u(64-b9))%64) | int64(uint64(lF)>>(uint(lG)%64))
	gC = int64(uint64(d9) >> (uint(lG) % 64))
	goto M
w:
	qz = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if qz != 1 {
		goto fq
	}
	qA = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	fw = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(fx) < uint32(fw) {
		goto fr
	}
	jx = fx - fw
fs:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = qA + jx
fq:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(d) < uint32(c) {
		goto ft
	}
	qB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ci = dv
	cj = qB
fu:
	if uint32(c) < uint32(cj) {
		goto fv
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	fI = rj + 1
	fJ = fI + ci&134217727
	jU = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(jU) <= uint32(fJ) {
		goto fw
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	jV = *(*int32)(unsafe.Add(a, uint32(rk+fJ<<2)))
	if jV <= -1 {
		goto fx
	}
	fK = jV
	jW = 0
fy:
	if jW&1 == 0 {
		goto fz
	}
	dF = Fn12722(m, 12)
	a = m.M
	if dF != 0 {
		goto fA
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if qs == 1 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	goto l
a5:
	cb = fv + 6
	goto K
fB:
	qt = *(*int32)(unsafe.Add(a, uint32(ed)+348))
	if !(uint32(qt) <= uint32(ca)) {
		cb = ca*6 + fv + 12
		goto K
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	qu = m.G0
	du = qu - 16
	m.G0 = du
	ju = int32(1) << (uint(jt) % 32)
	if !(26 < uint32(jt&31)) {
		m.G0 = du + 16
		dv = int32(int64(ju) | int64(int32(1073741824)))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = base.I64_extend_i32_u(ju)
	Fn8600(m, 20105300, 43, du+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	qw = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	jw = *(*int32)(unsafe.Add(a, uint32(qw+cb<<2)))
	if -1 < jw {
		dv = jw
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11535(m, b+256, b+272, br, ca, fu)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if qx != -1 {
		goto l
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dv = qy
	goto w
fr:
	jx = fw - fx
	goto fs
ft:
	bb = l1 + 352
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = d
	bc = dv
fC:
	if 134217727 < uint32(bc) {
		goto fD
	}
	if uint32(c) <= uint32(z) {
		fH = z
		dE = bc
		goto ay
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aO = z
	fy = bc
fE:
	dx = dw + aO
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(bb+qC))))
	dy = *(*int32)(unsafe.Add(a, uint32(cd+(fy+qD)<<2)))
	jz = aO + 3
	if uint32(c) <= uint32(jz) {
		goto az
	}
	if 134217728 <= uint32(dy) {
		goto az
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(dx+1))))
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(bb+qE))))
	dz = *(*int32)(unsafe.Add(a, uint32(cd+(dy+qF)<<2)))
	if 134217727 < uint32(dz) {
		goto fF
	}
	jA = 2
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(dx+jA))))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(bb+qG))))
	dA = *(*int32)(unsafe.Add(a, uint32(cd+(dz+qH)<<(uint(jA)%32))))
	if 134217727 < uint32(dA) {
		goto fG
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(dx+3))))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb+qI))))
	dB = *(*int32)(unsafe.Add(a, uint32(cd+(dA+qJ)<<2)))
	if 134217727 < uint32(dB) {
		goto fH
	}
	fz = aO + 4
	if uint32(fz) < uint32(c) {
		aO = fz
		fy = dB
		goto fE
	}
	fH = fz
	dE = dB
ay:
	jT = fH + 1
	if uint32(jT) < uint32(c) {
		z = jT
		bc = dE
		goto fC
	}
	ci = dE
	cj = cc
	goto fu
x:
	if uint32(K) < 134217728 {
		goto aA
	}
	if K&268435456 != 0 {
		goto aA
	}
	if K&134217728 != 0 {
		goto fI
	}
	if K&1073741824 != 0 {
		goto fJ
	}
	if K&536870912 == 0 {
		goto fK
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if q0 != 1 {
		goto fL
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	fC = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(k) < uint32(fC) {
		goto fM
	}
	jK = k - fC
fN:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = q1 + jK
	if uint32(cc) <= uint32(k) {
		goto fO
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(dw+k))))
	cg = Fn12722(m, 12)
	a = m.M
	if cg != 0 {
		goto fP
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if -1 < cf {
		K = cf
		k = ar
		goto x
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if qT == 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = ar
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(dw+ar))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(bb+jG))))
	fB = ce + qU
	if uint32(jy) <= uint32(fB) {
		goto fR
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cd+fB<<2)))
	if jH <= -1 {
		goto fS
	}
	jI = 0
	jJ = jH
fT:
	if jI != 1 {
		K = jJ
		k = ar
		goto x
	}
	dD = Fn12722(m, 12)
	a = m.M
	if dD != 0 {
		goto fU
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ce = fy
	cf = dy
	ar = aO
	goto h
fG:
	ce = dz
	cf = dA
	ar = aO + 2
	goto h
fF:
	ce = dy
	cf = dz
	ar = aO + 1
	goto h
fH:
	ce = dA
	cf = dB
	ar = jz
	goto h
fD:
	qK = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if qK != 0 {
		goto fV
	}
	qL = m.G0
	bd = qL - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bd))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bd)
	Fn8594(m, 16780778, bd+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = z
	if uint32(z) < uint32(cc) {
		goto fW
	}
	qM = m.G0
	ap = qM - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = z
	lI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = lI | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = lI | base.I64_extend_i32_u(ap+12)
	Fn8594(m, 16778292, ap+16, 19774588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(dw+z))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(bb+jB))))
	fA = bc&134217727 + qN
	jC = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(jC) <= uint32(fA) {
		goto fX
	}
	qO = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	jD = *(*int32)(unsafe.Add(a, uint32(qO+fA<<2)))
	if jD <= -1 {
		goto fY
	}
	jE = 0
	jF = jD
fZ:
	if jE&1 != 0 {
		goto f0
	}
	K = jF
	k = z
	goto x
f1:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	qS = m.G0
	aq = qS - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = jC
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = fA
	lJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = lJ | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = lJ | base.I64_extend_i32_u(aq+12)
	Fn8594(m, 16778292, aq+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+16, b+272, bc, jB<<8)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jE = qQ
	jF = qP
	goto fZ
f0:
	dC = Fn12723(m, 12)
	a = m.M
	if dC == 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = z
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(qR)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
fR:
	qZ = m.G0
	as = qZ - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = jy
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = fB
	lK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = lK | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = lK | base.I64_extend_i32_u(as+12)
	Fn8594(m, 16778292, as+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fQ:
	qY = m.G0
	be = qY - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(be))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(be)
	Fn8594(m, 16780778, be+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+24, b+272, ce, jG<<8)
	a = m.M
	qV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jI = qW
	jJ = qV
	goto fT
f2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD
	goto a
fU:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = ar
	qX = 1
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(qX)
	goto f2
aA:
	fH = k
	dE = K
	goto ay
f3:
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ri = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(k) < uint32(fG) {
		goto f4
	}
	jS = k - fG
f5:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = ri + jS
	goto a
f6:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rh = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(k) < uint32(fF) {
		goto f7
	}
	jR = k - fF
f8:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = rh + jR
	goto a
fL:
	rg = m.G0
	bh = rg - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bh))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bh)
	Fn8594(m, 16780778, bh+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fK:
	re = m.G0
	au = re - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = 19774604
	rf = 1
	*(*uint16)(unsafe.Add(a, uint32(au)+28)) = uint16(rf)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = 19774672
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 12
	Fn11145(m, au+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	q7 = *(*int32)(unsafe.Add(a, uint32(ed+348)))
	q8 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	q9 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	jL = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if q7 == 1 {
		goto f9
	}
	fD = int32(uint32(K&134217727) >> (uint(q8) % 32))
	if uint32(jL) <= uint32(fD) {
		goto ga
	}
	jM = q9 + fD<<3
	ch = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	if ch == 0 {
		goto gb
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(jN+8))))
	if ra&2 != 0 {
		goto gc
	}
f9:
	jQ = 0
gd:
	rc = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if rc&1 != 0 {
		goto f6
	}
	rd = m.G0
	bg = rd - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bg))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bg)
	Fn8594(m, 16780778, bg+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	q5 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if q5&1 != 0 {
		goto f3
	}
	q6 = m.G0
	bf = q6 - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bf))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bf)
	Fn8594(m, 16780778, bf+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	jK = fC - k
	goto fN
fO:
	q4 = m.G0
	at = q4 - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = k
	lL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = lL | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = lL | base.I64_extend_i32_u(at+12)
	Fn8594(m, 16778292, at+16, 19774688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ge:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cg
	goto a
fP:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = k
	*(*uint8)(unsafe.Add(a, uint32(cg)+1)) = uint8(q2)
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(q3)
	goto ge
gf:
	Fn8618(m, 0, 4, jP, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	Fn8611(m, fD, jL, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	fE = 13
	if uint32(ch) < uint32(fE) {
		goto gg
	}
	jP = ch - fE
	if uint32(jP) <= 3 {
		goto gf
	}
	rb = *(*int32)(unsafe.Add(a, uint32(jN+21)))
	jQ = rb
	goto gd
gb:
	jO = 0
	Fn8611(m, jO, jO, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	Fn8618(m, fE, ch, ch, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f7:
	jR = fF - k
	goto f8
f4:
	jS = fG - k
	goto f5
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fP
	goto a
aB:
	rC = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if rC != 1 {
		goto gh
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(l0))) = kc
	rD = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(fO) {
		goto gi
	}
	ke = c - fO
gj:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = rD + ke
	goto a
aC:
	kb = j9
	kc = 0
	kd = ka
	goto aB
gk:
	rB = m.G0
	aw = rB - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = jX
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = fL
	lN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = lN | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = lN | base.I64_extend_i32_u(aw+12)
	Fn8594(m, 16778292, aw+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fw:
	rA = m.G0
	av = rA - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = jU
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = fJ
	lM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = lM | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = lM | base.I64_extend_i32_u(av+12)
	Fn8594(m, 16778292, av+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	j2 = 1
	rv = *(*int32)(unsafe.Add(a, uint32(ed+348)))
	rw = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	rx = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	j3 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if rv == j2 {
		goto gl
	}
	fM = int32(uint32(j0&134217727) >> (uint(rw) % 32))
	if uint32(j3) <= uint32(fM) {
		goto gm
	}
	j4 = rx + fM<<3
	cl = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if cl == 0 {
		goto gn
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(j5+8))))
	if ry&2 != 0 {
		goto gp
	}
gl:
	j8 = 0
gq:
	kb = j8
	kc = j2
	kd = j1
	goto aB
gr:
	if dH&134217728 != 0 {
		j0 = dH
		j1 = c
		goto aD
	}
	if dH&536870912 == 0 {
		j9 = dG
		ka = c
		goto aC
	}
	ck = Fn12722(m, 12)
	a = m.M
	if ck != 0 {
		goto gs
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fz:
	if fK&134217728 != 0 {
		j0 = fK
		j1 = cj
		goto aD
	}
	j9 = fI
	ka = cj
	goto aC
fv:
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ro+c))))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+dG)+352)))
	fL = ci&134217727 + rp
	jX = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(jX) <= uint32(fL) {
		goto gk
	}
	rq = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	jY = *(*int32)(unsafe.Add(a, uint32(rq+fL<<2)))
	if jY <= -1 {
		goto gt
	}
	dH = jY
	jZ = 0
gu:
	if jZ&1 == 0 {
		goto gr
	}
	dI = Fn12722(m, 12)
	a = m.M
	if dI != 0 {
		goto gv
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+8, b+272, ci, fI<<16|1)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fK = rl
	jW = rm
	goto fy
gw:
	fP = dF
	goto y
fA:
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = cj
	rn = 1
	*(*uint8)(unsafe.Add(a, uint32(dF))) = uint8(rn)
	goto gw
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b, b+272, ci, dG<<8)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rs = *(*int32)(unsafe.Add(a, uint32(b)))
	dH = rr
	jZ = rs
	goto gu
gx:
	fP = dI
	goto y
gv:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = c
	rt = 1
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(rt)
	goto gx
gy:
	fP = ck
	goto y
gs:
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(ck)+1)) = uint8(dG)
	ru = 0
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(ru)
	goto gy
gz:
	Fn8618(m, 0, 4, j7, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	Fn8611(m, fM, j3, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gp:
	fN = 13
	if uint32(cl) < uint32(fN) {
		goto gA
	}
	j7 = cl - fN
	if uint32(j7) <= 3 {
		goto gz
	}
	rz = *(*int32)(unsafe.Add(a, uint32(j5+21)))
	j8 = rz
	goto gq
gn:
	j6 = 0
	Fn8611(m, j6, j6, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gA:
	Fn8618(m, fN, cl, cl, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gh:
	rE = m.G0
	bi = rE - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bi))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bi)
	Fn8594(m, 16780778, bi+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gi:
	ke = fO - c
	goto gj
gB:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if d == 0 {
		goto gD
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+4)))
	cn = Fn12722(m, 12)
	a = m.M
	if cn == 0 {
		goto gB
	}
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(rI)
	rJ = 0
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(rJ)
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = d + -1
	fS = cn
	goto I
a3:
	rG = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	cm = Fn12722(m, 12)
	a = m.M
	if cm == 0 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = rG
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = fR
	rH = 3
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(rH)
	fS = cm
	goto I
a0:
	kg = fR + -3
	goto a1
gD:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if co == 0 {
		gD = lO
		gE = ea
		goto H
	}
	lP = base.I64_extend_i32_u(co)
	gD = ea<<(uint(base.I64_extend_i32_u(64-co))%64) | int64(uint64(lO)>>(uint(lP)%64))
	gE = int64(uint64(ea) >> (uint(lP) % 64))
	goto H
z:
	rS = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if rS != 1 {
		goto gE
	}
	rT = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	fV = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	fW = *(*int32)(unsafe.Add(a, uint32(l2)+184))
	if uint32(fW) < uint32(fV) {
		goto gF
	}
	kn = fW - fV
gG:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = rT + kn
gE:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 1
	if uint32(d) < uint32(c) {
		goto gH
	}
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cD = dL
	f7 = L
	f8 = L
	dX = rU
	f9 = 0
gI:
	if uint32(c) < uint32(dX) {
		goto gJ
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	kM = sD + 1
	ga = kM + cD&134217727
	kN = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(kN) <= uint32(ga) {
		goto gK
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	kO = *(*int32)(unsafe.Add(a, uint32(sE+ga<<2)))
	if kO <= -1 {
		goto gL
	}
	gb = kO
	kP = 0
gM:
	if kP&1 == 0 {
		goto gN
	}
	dY = Fn12722(m, 12)
	a = m.M
	if dY != 0 {
		goto gO
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if rL == 1 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	goto k
aQ:
	cq = fU + 6
	goto E
gP:
	rM = *(*int32)(unsafe.Add(a, uint32(ec)+348))
	if !(uint32(rM) <= uint32(cp)) {
		cq = cp*6 + fU + 12
		goto E
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	rN = m.G0
	dK = rN - 16
	m.G0 = dK
	kk = int32(1) << (uint(kj) % 32)
	if !(26 < uint32(kj&31)) {
		m.G0 = dK + 16
		dL = int32(int64(kk) | int64(int32(1073741824)))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(dK)+8)) = base.I64_extend_i32_u(kk)
	Fn8600(m, 20105300, 43, dK+8, 19770980, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	rP = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	km = *(*int32)(unsafe.Add(a, uint32(rP+cq<<2)))
	if -1 < km {
		dL = km
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11535(m, b+256, b+272, br, cp, fT)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if rQ != -1 {
		goto k
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dL = rR
	goto z
gF:
	kn = fV - fW
	goto gG
gH:
	bj = l1 + 352
	rV = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	cr = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = d
	bk = dL
	cs = L
	ct = L
	cu = 0
gQ:
	if 134217727 < uint32(bk) {
		goto gR
	}
	if uint32(c) <= uint32(A) {
		kJ = A
		kK = bk
		goto aE
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	aP = A
	fX = bk
gS:
	dN = dM + aP
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(bj+rW))))
	dO = *(*int32)(unsafe.Add(a, uint32(cv+(fX+rX)<<2)))
	kp = aP + 3
	if uint32(c) <= uint32(kp) {
		goto aF
	}
	if 134217728 <= uint32(dO) {
		goto aF
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(dN+1))))
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj+rY))))
	dP = *(*int32)(unsafe.Add(a, uint32(cv+(dO+rZ)<<2)))
	if 134217727 < uint32(dP) {
		goto gT
	}
	kq = 2
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(dN+kq))))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+r0))))
	dQ = *(*int32)(unsafe.Add(a, uint32(cv+(dP+r1)<<(uint(kq)%32))))
	if 134217727 < uint32(dQ) {
		goto gU
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(dN+3))))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+r2))))
	dR = *(*int32)(unsafe.Add(a, uint32(cv+(dQ+r3)<<2)))
	if 134217727 < uint32(dR) {
		goto gV
	}
	fY = aP + 4
	if uint32(c) <= uint32(fY) {
		kJ = fY
		kK = dR
		goto aE
	}
	aP = fY
	fX = dR
	goto gS
gW:
	cD = cz
	f7 = cA
	f8 = cB
	dX = cr
	f9 = cC
	goto gI
i:
	kL = dW + 1
	if uint32(kL) < uint32(c) {
		A = kL
		bk = cz
		cs = cA
		ct = cB
		cu = cC
		goto gQ
	}
	goto gW
aE:
	cz = kK
	cA = cs
	cB = ct
	cC = cu
	dW = kJ
	goto i
A:
	if 134217728 <= uint32(u) {
		goto gX
	}
	cz = u
	cA = cs
	cB = ct
	cC = cu
	dW = l
	goto i
j:
	if -1 < cx {
		u = cx
		l = aA
		goto A
	}
	sd = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if sd == 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = aA
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(dM+aA))))
	se = int32(*(*uint8)(unsafe.Add(a, uint32(bj+kw))))
	f0 = cw + se
	if uint32(ko) <= uint32(f0) {
		goto gZ
	}
	kx = *(*int32)(unsafe.Add(a, uint32(cv+f0<<2)))
	if kx <= -1 {
		goto g0
	}
	ky = 0
	kz = kx
g1:
	if ky != 1 {
		u = kz
		l = aA
		goto A
	}
	dT = Fn12722(m, 12)
	a = m.M
	if dT != 0 {
		goto g2
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cw = fX
	cx = dO
	aA = aP
	goto j
gU:
	cw = dP
	cx = dQ
	aA = aP + 2
	goto j
gT:
	cw = dO
	cx = dP
	aA = aP + 1
	goto j
gV:
	cw = dQ
	cx = dR
	aA = kp
	goto j
gR:
	r4 = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	if r4 != 0 {
		goto g3
	}
	r5 = m.G0
	bl = r5 - 16
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bl))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bl)
	Fn8594(m, 16780778, bl+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g3:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = A
	if uint32(A) < uint32(cr) {
		goto g4
	}
	r6 = m.G0
	ay = r6 - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = A
	lR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = lR | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = lR | base.I64_extend_i32_u(ay+12)
	Fn8594(m, 16778292, ay+16, 19774588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g4:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(dM+A))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+kr))))
	fZ = bk&134217727 + r7
	ks = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(ks) <= uint32(fZ) {
		goto g5
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	kt = *(*int32)(unsafe.Add(a, uint32(r8+fZ<<2)))
	if kt <= -1 {
		goto g6
	}
	ku = 0
	kv = kt
g7:
	if ku&1 != 0 {
		goto g8
	}
	u = kv
	l = A
	goto A
g9:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g5:
	sc = m.G0
	az = sc - 32
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = ks
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = fZ
	lS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = lS | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = lS | base.I64_extend_i32_u(az+12)
	Fn8594(m, 16778292, az+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+64, b+272, bk, kr<<8)
	a = m.M
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	sa = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ku = sa
	kv = r9
	goto g7
g8:
	dS = Fn12723(m, 12)
	a = m.M
	if dS == 0 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = A
	sb = 1
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(sb)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
gZ:
	sj = m.G0
	aB = sj - 32
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = ko
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = f0
	lT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = lT | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = lT | base.I64_extend_i32_u(aB+12)
	Fn8594(m, 16778292, aB+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gY:
	si = m.G0
	bm = si - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bm))) = 19774540
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bm)
	Fn8594(m, 16780778, bm+8, 19774572)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+72, b+272, cw, kw<<8)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ky = sg
	kz = sf
	goto g1
ha:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dT
	goto a
g2:
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = aA
	sh = 1
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(sh)
	goto ha
gX:
	if u&268435456 != 0 {
		cz = u
		cA = cs
		cB = ct
		cC = cu
		dW = l
		goto i
	}
	if u&134217728 != 0 {
		goto hb
	}
	if u&1073741824 != 0 {
		goto hc
	}
	if u&536870912 != 0 {
		goto hd
	}
	sk = m.G0
	aC = sk - 32
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 137
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = 19774604
	sl = 1
	*(*uint16)(unsafe.Add(a, uint32(aC)+28)) = uint16(sl)
	*(*int32)(unsafe.Add(a, uint32(aC)+24)) = 19774672
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = aC + 12
	Fn11145(m, aC+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cz = u
	cA = f6
	cB = l
	cC = kA
	dW = l
	goto i
he:
	f5 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = cu
	sC = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(l) < uint32(f5) {
		goto hf
	}
	kI = l - f5
hg:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = sC + kI
	goto a
hh:
	sB = m.G0
	bp = sB - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bp))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bp)
	Fn8594(m, 16780778, bp+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hi:
	kH = 0
	f3 = 4
	f4 = 19774476
	sA = m.G0
	i = sA - 32
	m.G0 = i
	if uint32(bn) < uint32(kH) {
		goto hj
	}
	if uint32(bn) < uint32(f3) {
		goto hk
	}
	lZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = lZ | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = lZ | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hl:
	kG = 0
	sz = m.G0
	aF = sz - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = kG
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = kG
	lY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = lY | base.I64_extend_i32_u(aF+8)
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = lY | base.I64_extend_i32_u(aF+12)
	Fn8594(m, 16778292, aF+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hc:
	sx = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if sx&1 != 0 {
		goto he
	}
	sy = m.G0
	bo = sy - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bo))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bo)
	Fn8594(m, 16780778, bo+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hd:
	ss = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if ss != 1 {
		goto hh
	}
	st = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	f2 = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	if uint32(l) < uint32(f2) {
		goto hm
	}
	kF = l - f2
hn:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = st + kF
	if uint32(cr) <= uint32(l) {
		goto ho
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(dM+l))))
	cy = Fn12722(m, 12)
	a = m.M
	if cy != 0 {
		goto hp
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hb:
	kA = 1
	kB = 0
	sm = *(*int32)(unsafe.Add(a, uint32(ec)+348))
	if sm == kA {
		f6 = kB
		goto B
	}
	f1 = int32(uint32(u&134217727) >> (uint(rV&31) % 32))
	kC = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(kC) <= uint32(f1) {
		goto hq
	}
	sn = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	kD = sn + f1<<3
	q = *(*int32)(unsafe.Add(a, uint32(kD)+4))
	if q == 0 {
		goto hl
	}
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	so = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+8)))
	if so&2 == 0 {
		f6 = kB
		goto B
	}
	if uint32(q) < 13 {
		goto hr
	}
	bn = q + -13
	if uint32(bn) <= 3 {
		goto hi
	}
	sp = *(*int32)(unsafe.Add(a, uint32(kE)+21))
	f6 = sp
	goto B
hq:
	sr = m.G0
	aD = sr - 32
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = kC
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = f1
	lW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = lW | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = lW | base.I64_extend_i32_u(aD+12)
	Fn8594(m, 16778292, aD+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hr:
	dU = 13
	dV = 19772416
	sq = m.G0
	f = sq - 32
	m.G0 = f
	if uint32(q) < uint32(dU) {
		goto hs
	}
	if uint32(q) < uint32(q) {
		goto ht
	}
	eb = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(dU) <= uint32(q) {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eb | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eb | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hu:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eb | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eb | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	lV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = lV | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lV | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	lU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = lU | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = lU | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hm:
	kF = f2 - l
	goto hn
ho:
	sw = m.G0
	aE = sw - 32
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cr
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = l
	lX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = lX | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = lX | base.I64_extend_i32_u(aE+12)
	Fn8594(m, 16778292, aE+16, 19774688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cy
	goto a
hp:
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(su)
	sv = 0
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(sv)
	goto hv
hk:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	l5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l5 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l5 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hj:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = kH
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bn
	l4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l4 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l4 | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, f4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hf:
	kI = f5 - l
	goto hg
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gk
	goto a
hw:
	sY = m.G0
	aH = sY - 32
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = kQ
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = gd
	l7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = l7 | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = l7 | base.I64_extend_i32_u(aH+12)
	Fn8594(m, 16778292, aH+16, 19768960)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	sX = m.G0
	aG = sX - 32
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = kN
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ga
	l6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = l6 | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = l6 | base.I64_extend_i32_u(aG+12)
	Fn8594(m, 16778292, aG+16, 19768992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	sU = *(*int32)(unsafe.Add(a, uint32(l2)+176))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = 0
	if sU != 1 {
		goto hx
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gh
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(l0))) = gi
	sV = *(*int32)(unsafe.Add(a, uint32(l2)+112))
	if uint32(c) < uint32(gj) {
		goto hy
	}
	k2 = c - gj
hz:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = sV + k2
	goto a
aG:
	kV = 1
	sP = *(*int32)(unsafe.Add(a, uint32(ec+348)))
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	sR = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	kW = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if sP == kV {
		goto hA
	}
	ge = int32(uint32(kT&134217727) >> (uint(sQ) % 32))
	if uint32(kW) <= uint32(ge) {
		goto hB
	}
	kX = sR + ge<<3
	cF = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	if cF == 0 {
		goto hC
	}
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(kY+8))))
	if sS&2 != 0 {
		goto hD
	}
hA:
	k1 = 0
hE:
	gg = k1
	gh = kU
	gi = kV
	goto D
gN:
	if gb&134217728 == 0 {
		gg = f7
		gh = f8
		gi = f9
		goto D
	}
	kT = gb
	kU = dX
	goto aG
gJ:
	sI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(sI+c))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+gc)+352)))
	gd = cD&134217727 + sJ
	kQ = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(kQ) <= uint32(gd) {
		goto hw
	}
	sK = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	kR = *(*int32)(unsafe.Add(a, uint32(sK+gd<<2)))
	if kR <= -1 {
		goto hF
	}
	dZ = kR
	kS = 0
hG:
	if kS&1 == 0 {
		goto hH
	}
	d0 = Fn12722(m, 12)
	a = m.M
	if d0 != 0 {
		goto hI
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+56, b+272, cD, kM<<16|1)
	a = m.M
	sF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gb = sF
	kP = sG
	goto gM
hJ:
	gk = dY
	goto C
gO:
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = dX
	sH = 1
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(sH)
	goto hJ
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l1
	Fn11538(m, b+48, b+272, cD, gc<<8)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	sM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dZ = sL
	kS = sM
	goto hG
hH:
	if dZ&134217728 != 0 {
		kT = dZ
		kU = c
		goto aG
	}
	if dZ&536870912 == 0 {
		gg = f7
		gh = f8
		gi = f9
		goto D
	}
	cE = Fn12722(m, 12)
	a = m.M
	if cE != 0 {
		goto hK
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hL:
	gk = d0
	goto C
hI:
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = c
	sN = 1
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(sN)
	goto hL
hM:
	gk = cE
	goto C
hK:
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = c
	*(*uint8)(unsafe.Add(a, uint32(cE)+1)) = uint8(gc)
	sO = 0
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(sO)
	goto hM
hN:
	Fn8618(m, 0, 4, k0, 19774476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	Fn8611(m, ge, kW, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hD:
	gf = 13
	if uint32(cF) < uint32(gf) {
		goto hO
	}
	k0 = cF - gf
	if uint32(k0) <= 3 {
		goto hN
	}
	sT = *(*int32)(unsafe.Add(a, uint32(kY+21)))
	k1 = sT
	goto hE
hC:
	kZ = 0
	Fn8611(m, kZ, kZ, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	Fn8618(m, gf, cF, cF, 19772416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hx:
	sW = m.G0
	bq = sW - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(bq))) = 19774492
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(bq)
	Fn8594(m, 16780778, bq+8, 19774524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hy:
	k2 = gj - c
	goto hz
hP:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
hQ:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	if d == 0 {
		goto hR
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+4)))
	cH = Fn12722(m, 12)
	a = m.M
	if cH == 0 {
		goto hP
	}
	*(*uint8)(unsafe.Add(a, uint32(cH)+1)) = uint8(s2)
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(s3)
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = d + -1
	gn = cH
	goto F
aW:
	s0 = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	cG = Fn12722(m, 12)
	a = m.M
	if cG == 0 {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = s0
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = gm
	s1 = 3
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(s1)
	gn = cG
	goto F
aT:
	k4 = gm + -3
	goto aU
hR:
	Fn8568(m, 19767452, 36, 19767488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cc, fU, fV, cd, fW, a3, ce, fX, a4, fY, cf, fZ, f0, f1, f2 int64
	var f3, b, e, cg, P, a5, g, f4, ah, Q, h, f5, s, f6, f7, a6 int32
	var ch, ai, ci, f8, cj, A, f9, ga, gb, ck, a7, cl, cm, cn, co, a8 int32
	var cp, gc, cq, cr, cs, j, t, ct, H, aj, gd, cu, ge, gf, gg, cv int32
	var cw, cx, ak, cy, gh, gi, cz, gj, B, f, gk, a9, cA, I, gl, gm int32
	var cB, R, S, al, cC, cD, ba, bb, gn, cE, bc, cF, am, T, an, cG int32
	var C, gp, ao, bd, ap, gq, cH, cI, be, gr, cJ, cK, cL, cM, cN, cO int32
	var cP, aq, cQ, gs, gt, cR, cS, gu, cT, cU, cV, J, gv, gw, cW, U int32
	var V, ar, cX, cY, bf, bg, gx, cZ, bh, c0, as, W, at, c1, D, gy int32
	var au, bi, av, gz, c2, c3, bj, gA, c4, c5, c6, c7, c8, c9, da, aw int32
	var db, gB, gC, dc, gD, dd, de, df, gE, gF, bk, gG, dg, gH, dh, di int32
	var dj, ax, dk, gI, gJ, dl, dm, ay, K, gK, dn, do, az, bl, dp, gL int32
	var gM, dq, dr, ds, dt, bm, bn, bo, aA, du, dv, i, u, aB, aC, bp int32
	var dw, gN, dx, dy, gO, gP, gQ, aD, gR, aE, bq, dz, dA, aF, br, gS int32
	var gT, gU, bs, bt, bu, dB, dC, dD, dE, dF, bv, aG, gV, E, bw, dG int32
	var gW, dH, bx, gX, gY, gZ, g0, g1, aH, aI, dI, dJ, X, Y, Z, dK int32
	var by, g2, k, aJ, bz, bA, dL, aK, aL, g3, aa, bB, dM, bC, g4, dN int32
	var g5, g6, bD, bE, g7, dO, g8, dP, dQ, dR, aM, dS, g9, ha, dT, ab int32
	var bF, dU, dV, hb, bG, hc, hd, bH, bI, he, dW, hf, dX, dY, dZ, aN int32
	var d0, hg, hh, d1, d2, ac, c, hi, hj, l, d3, d4, aO, d5, bJ, d6 int32
	var d7, v, bK, d8, bL, d9, bM, ea, bN, eb, ec, ed, ee, aP, ef, hk int32
	var eg, eh, ei, ej, n, ek, hl, el, em, hm, en, eo, hn, ep, eq, ho int32
	var er, es, hp, bO, et, eu, ev, ew, ex, aQ, ey, hq, hr, ez, eA, eB int32
	var o, eC, hs, ht, eD, hu, hv, eE, hw, hx, eF, hy, hz, eG, hA, eH int32
	var eI, aR, bP, eJ, eK, eL, eM, eN, eO, eP, bQ, bR, bS, aS, eQ, eR int32
	var ad, F, bT, bU, aT, eS, bV, hB, hC, hD, hE, aU, hF, G, bW, eT int32
	var hG, eU, bX, hH, hI, hJ, hK, hL, aV, aW, aX, eV, eW, bY, bZ, b0 int32
	var b1, eX, eY, eZ, e0, ae, d, hM, hN, p, e1, e2, aY, e3, b2, e4 int32
	var e5, w, b3, e6, b4, e7, b5, e8, b6, e9, fa, fb, fc, aZ, fd, hO int32
	var fe, ff, fg, fh, q, fi, hP, fj, fk, hQ, fl, fm, hR, fn, fo, hS int32
	var fp, fq, hT, b7, fr, fs, ft, fu, fv, a0, fw, hU, hV, fx, fy, fz int32
	var r, fA, hW, hX, fB, hY, hZ, fC, h0, h1, fD, h2, h3, fE, h4, af int32
	var ag, a1, fF, b8, fG, fH, b9, h5, fI, L, N, O, fJ, ca, fK, fL int32
	var cb, h6, fM, fN, fO, x, y, z, fP, fQ, fR, a2, fS, h7, h8, fT int32
	cc = 0
	f3 = m.G0
	b = f3 - 64
	m.G0 = b
	e = l2
H:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if cg == 5 {
		goto I
	}
	switch cg {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	case 7:
		goto O
	}
	P = Fn12723(m, 16)
	a = m.M
	if P == 0 {
		goto P
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+12)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5
a:
	m.G0 = b + 64
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if fP == -1 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fR == 0 {
		goto Q
	}
	a2 = fQ
	fS = fR
R:
	h7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if h7 != 0 {
		h8 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
		Fn12726(m, h8)
		a = m.M
	}
	fT = fS + -1
	if fT != 0 {
		a2 = a2 + 16
		fS = fT
		goto R
	}
Q:
	if fP == 0 {
		goto a
	}
	Fn12726(m, fQ)
	a = m.M
	goto a
l:
	x = fN
	y = 0
	z = fO
	goto d
m:
	cb = ca
S:
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(cb+12))) = uint8(h6)
	fM = cb + 16
	if fM != fJ {
		cb = fM
		goto S
	}
	x = ca
	y = fK
	z = fL
	goto d
n:
	if uint32(A) <= uint32(B) {
		x = L
		y = N
		z = O
		goto d
	}
	if O == -1 {
		x = L
		y = N
		z = O
		goto d
	}
	if N == 0 {
		fN = L
		fO = O
		goto l
	}
	fJ = L + N<<4
	ca = L
	fK = N
	fL = O
	goto m
o:
	b9 = b8
T:
	h5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+12))) = uint8(h5)
	fI = b9 + 16
	if fI != fF {
		b9 = fI
		goto T
	}
	x = b8
	y = fG
	z = fH
	goto d
p:
	if a1 != -1 {
		goto U
	}
	x = af
	y = ag
	z = -1
	goto d
V:
	if ay == 0 {
		goto W
	}
	eH = ay << 1
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = K
	bP = 0
	eJ = eH
X:
	if uint32(eI) < uint32(bP) {
		goto q
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if uint32(eK) < uint32(eL) {
		goto Y
	}
	eM = bP + (eK-eL)&255 + 1
	eN = eJ + -2
	if eN != 0 {
		aR = aR + 2
		bP = eM
		eJ = eN
		goto X
	}
	if uint32(eI) < uint32(eM) {
		goto q
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	eP = 4
	bQ = eO
	bR = eP
	bS = eP
	aS = K
Z:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if uint32(eR) < uint32(eQ) {
		b1 = bQ
		eX = bR
		eY = bS
		goto r
	}
	ad = eQ
	F = bQ
	bT = bR
	bU = bS
aa:
	aT = Fn12723(m, 1)
	a = m.M
	if aT == 0 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(ad)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if eS == -1 {
		goto s
	}
	if F == 0 {
		goto g
	}
	bV = bT + F<<4
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bV+-4))))
	if hB == 0 {
		goto g
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bV+-8)))
	if hC != 1 {
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bV+-12)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD))))
	if hE == ad&255 {
		goto s
	}
g:
	if F != eS {
		aV = bU
		goto t
	}
	aU = b + 32
	hF = m.G0
	G = hF - 16
	m.G0 = G
	bW = 4
	eT = *(*int32)(unsafe.Add(a, uint32(aU)))
	hG = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eU = eT << 1
	if uint32(bW) < uint32(eU) {
		goto ac
	}
	bX = bW
ad:
	Fn12063(m, G+bW, eT, hG, bX, 4, 16)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if hH != 1 {
		goto ae
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, hI, hJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if hi != 1 {
		goto af
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hj == -1 {
		goto b
	}
	if ac == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d3 = ac << 4
	d4 = l + d3
	aO = d3 + -16
	if c == 0 {
		goto ag
	}
	if aO&16 != 0 {
		d7 = l
		goto ah
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(d5) <= uint32(c) {
		goto ai
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(bJ)
	if c == bJ {
		goto aj
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, d6, d6+(d5-c), c)
aj:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
ai:
	if aO == 0 {
		goto b
	}
	d7 = l + 16
ah:
	v = d7
ak:
	bK = v + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(d8) <= uint32(c) {
		goto al
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	*(*uint8)(unsafe.Add(a, uint32(v+12))) = uint8(bL)
	if c == bL {
		goto am
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	base.MemoryCopy(m, d9, d9+(d8-c), c)
am:
	*(*int32)(unsafe.Add(a, uint32(bK))) = c
al:
	bM = v + 24
	ea = *(*int32)(unsafe.Add(a, uint32(bM)))
	if uint32(ea) <= uint32(c) {
		goto an
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	*(*uint8)(unsafe.Add(a, uint32(v+28))) = uint8(bN)
	if c == bN {
		goto ao
	}
	eb = *(*int32)(unsafe.Add(a, uint32(v+20)))
	base.MemoryCopy(m, eb, eb+(ea-c), c)
ao:
	*(*int32)(unsafe.Add(a, uint32(bM))) = c
an:
	ec = v + 32
	if ec != d4 {
		v = ec
		goto ak
	}
b:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hA
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f1
	goto a
ap:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17179869184
	ac = d2
	goto u
N:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if g3 != 0 {
		goto aq
	}
	aa = Fn12723(m, 16)
	a = m.M
	if aa == 0 {
		goto ar
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+12)) = uint8(bB)
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dM
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = bB
	if aK == dM {
		goto a
	}
	bC = aL
as:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g4 == -1 {
		goto a
	}
	dN = bC + 28
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = g5 << 4
	bE = g6
at:
	if bD == 0 {
		goto a
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+12))))
	if g7 != 1 {
		bD = bD + -16
		bE = bE + 16
		goto at
	}
	dO = b + 32
	Fn11605(m, dO, l1, bC)
	a = m.M
	Fn12066(m, b+48, l1, l0, dO)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g8
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fZ
	dP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dP == -1 {
		goto au
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dR == 0 {
		goto av
	}
	aM = dQ
	dS = dR
aw:
	g9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if g9 != 0 {
		ha = *(*int32)(unsafe.Add(a, uint32(aM+4)))
		Fn12726(m, ha)
		a = m.M
	}
	dT = dS + -1
	if dT != 0 {
		aM = aM + 16
		dS = dT
		goto aw
	}
av:
	if dP != 0 {
		Fn12726(m, dQ)
		a = m.M
	}
au:
	if dN == aL+aK*28 {
		goto a
	}
	bC = dN
	goto as
P:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if gK != 0 {
		goto V
	}
	if ay == 0 {
		goto ap
	}
	dn = ay << 3
	do = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = K
	bl = 0
	dp = dn
aC:
	if uint32(do) < uint32(bl) {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(az+4)))
	gM = *(*int32)(unsafe.Add(a, uint32(az)))
	dq = bl + gL - gM + 1
	dr = dp + -8
	if dr != 0 {
		az = az + 8
		bl = dq
		dp = dr
		goto aC
	}
	if uint32(do) < uint32(dq) {
		goto v
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17179869184
	dt = 4
	bm = ds
	bn = dt
	bo = dt
	aA = K
aD:
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	dv = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if uint32(dv) < uint32(du) {
		aJ = bm
		bz = bn
		bA = bo
		goto h
	}
	i = du
	u = bm
	aB = bn
	aC = bo
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if uint32(i) < 128 {
		goto aF
	}
	bp = i&63 | -128
	dw = int32(uint32(i) >> 6)
	if 2048 <= uint32(i) {
		goto aG
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(bp)
	gN = dw | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gN)
	aD = 2
i:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 20089820
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	gR = Fn8815(m, b+32, b+8, aD)
	a = m.M
	if gR != 0 {
		goto aH
	}
	if i == 55295 {
		goto aI
	}
	aE = i + 1
aJ:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dA == -1 {
		goto aK
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto e
	}
	br = aC + u<<4
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(br+-4))))
	if gS == 0 {
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(br+-8)))
	if gT != aF {
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(br+-12)))
	bs = 0
	if aF == bs {
		bv = bs
		goto w
	}
	bt = gU
	bu = bq
	dB = aF
aL:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dC != dD {
		goto aM
	}
	dE = 1
	dF = dB + -1
	if dF != 0 {
		bt = bt + dE
		bu = bu + dE
		dB = dF
		goto aL
	}
	bv = bs
w:
	if bv != 0 {
		goto e
	}
aK:
	if dz == 0 {
		X = u
		Y = aB
		Z = aC
		goto x
	}
	Fn12726(m, bq)
	a = m.M
	X = u
	Y = aB
	Z = aC
x:
	if 1114111 < uint32(aE) {
		aJ = X
		bz = Y
		bA = Z
		goto h
	}
	dK = 1114111
	if uint32(aE) < uint32(dK) {
		goto aN
	}
	by = dK
aO:
	if uint32(dv) < uint32(by) {
		aJ = X
		bz = Y
		bA = Z
		goto h
	}
	i = by
	u = X
	aB = Y
	aC = Z
	goto aE
O:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if de == dd {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bk = df
aP:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gG == -1 {
		goto a
	}
	dg = b + 32
	Fn11605(m, dg, l1, bk)
	a = m.M
	Fn12064(m, b+48, gF, gE, l0, dg)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gH
	fY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fY
	dh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dh == -1 {
		goto aQ
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dj == 0 {
		goto aR
	}
	ax = di
	dk = dj
aS:
	gI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gI != 0 {
		gJ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
		Fn12726(m, gJ)
		a = m.M
	}
	dl = dk + -1
	if dl != 0 {
		ax = ax + 16
		dk = dl
		goto aS
	}
aR:
	if dh != 0 {
		Fn12726(m, di)
		a = m.M
	}
aQ:
	dm = bk + 28
	if dm != df+de*28 {
		bk = dm
		goto aP
	}
	goto a
I:
	gD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e = gD
	goto H
L:
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn11605(m, b+8, l1, f8)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 0 {
		goto aT
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if cj == 0 {
		goto aU
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga == 1 {
		goto f
	}
aU:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gb == -1 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ck == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = 4
	cm = ck << (uint(cl) % 32)
	cn = cm + -16
	co = (int32(uint32(cn)>>(uint(cl)%32)) + 1) & 7
	if co == 0 {
		cs = a7
		goto aV
	}
	a8 = a7
	cp = co << 4
aW:
	gc = 0
	*(*uint8)(unsafe.Add(a, uint32(a8+12))) = uint8(gc)
	cq = a8 + 16
	cr = cp + -16
	if cr != 0 {
		a8 = cq
		cp = cr
		goto aW
	}
	cs = cq
aV:
	if uint32(cn) < 112 {
		goto f
	}
	j = cs
aX:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(j+124))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+108))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+92))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+76))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+60))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+44))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+28))) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(t)
	ct = j + 128
	if ct != a7+cm {
		j = ct
		goto aX
	}
f:
	H = Fn12723(m, 16)
	a = m.M
	if H == 0 {
		goto az
	}
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	if f9&aj != 0 {
		goto aY
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gd
	cu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cu
	fU = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = fU
aY:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ge
	fV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fV
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	Fn12064(m, l0, gf, gg, b+32, b+48)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cv == -1 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cx == 0 {
		goto aZ
	}
	ak = cw
	cy = cx
a0:
	gh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gh != 0 {
		gi = *(*int32)(unsafe.Add(a, uint32(ak+4)))
		Fn12726(m, gi)
		a = m.M
	}
	cz = cy + -1
	if cz != 0 {
		ak = ak + 16
		cy = cz
		goto a0
	}
aZ:
	if cv == 0 {
		goto a
	}
	Fn12726(m, cw)
	a = m.M
	goto a
J:
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g != 0 {
		goto a1
	}
	Q = 1
y:
	h = Fn12723(m, 16)
	a = m.M
	if h == 0 {
		goto ay
	}
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if f6 != 0 {
		goto a2
	}
	if uint32(g) <= uint32(s) {
		goto j
	}
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(f7)
	ai = s
k:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
j:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = ci
	goto a
M:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = Fn12723(m, g)
	a = m.M
	if ah == 0 {
		goto ax
	}
	if g == 0 {
		Q = ah
		goto y
	}
	base.MemoryCopy(m, ah, f4, g)
	Q = ah
	goto y
a2:
	if s == 0 {
		goto a3
	}
	if uint32(g) <= uint32(s) {
		goto j
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a6
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(a6)
	if s == a6 {
		ai = s
		goto k
	}
	base.MemoryCopy(m, Q, Q+(g-s), s)
	ai = s
	goto k
a3:
	if g == 0 {
		goto j
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ch)
	ai = ch
	goto k
aT:
	gj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn12723(m, 16)
	a = m.M
	if cj == 0 {
		goto z
	}
	if A != gj {
		goto z
	}
	if f == 0 {
		goto aA
	}
	gk = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gk)
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	if B == a9 {
		goto a4
	}
	if uint32(A) < uint32(B) {
		goto a5
	}
	cA = B
a6:
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cB = 1
	R = f
	S = cB
	al = cB
	cd = cc
	cC = a9
a7:
	if al != -1 {
		goto a8
	}
	x = R
	y = S
	z = -1
	goto d
z:
	if f == 0 {
		goto aB
	}
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(gu)
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	if B != 0 {
		goto a9
	}
	cU = 1
	fF = f + 16
	b8 = f
	fG = cU
	fH = cU
	goto o
a4:
	cS = 1
	fJ = f + 16
	ca = f
	fK = cS
	fL = cS
	goto m
a5:
	cA = A
	goto a6
a8:
	cD = cC + 1
	ba = S << 4
	bb = R
ba:
	if ba == 0 {
		L = R
		N = S
		O = al
		goto n
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bb+12))))
	if gn != 1 {
		ba = ba + -16
		bb = bb + 16
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	cE = -1
	if gm == cE {
		cJ = cE
		a3 = cd
		goto bb
	}
	bc = b + 32
	if I == 0 {
		be = 4
		goto A
	}
	cF = I << 4
	am = Fn12722(m, cF)
	a = m.M
	if am == 0 {
		goto bc
	}
	T = gl
	an = 0
	cG = I
bd:
	if I<<4 == an {
		be = am
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if C != 0 {
		goto be
	}
	bd = 1
B:
	ap = am + an
	*(*int32)(unsafe.Add(a, uint32(ap))) = C
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(T)+12)))
	*(*uint8)(unsafe.Add(a, uint32(ap+12))) = uint8(gq)
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = C
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = bd
	cH = 16
	cI = cG + -1
	if cI != 0 {
		T = T + cH
		an = an + cH
		cG = cI
		goto bd
	}
	be = am
A:
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	fW = *(*int64)(unsafe.Add(a, uint32(b)+36))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cJ = gr
	a3 = fW
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	Fn12066(m, b+20, l1, b+48, b+32)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cN == -1 {
		goto bf
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cP == 0 {
		goto bg
	}
	aq = cO
	cQ = cP
bh:
	gs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gs != 0 {
		gt = *(*int32)(unsafe.Add(a, uint32(aq+4)))
		Fn12726(m, gt)
		a = m.M
	}
	cR = cQ + -1
	if cR != 0 {
		aq = aq + 16
		cQ = cR
		goto bh
	}
bg:
	if cN != 0 {
		Fn12726(m, cO)
		a = m.M
	}
bf:
	if cD != cA {
		R = cL
		S = cM
		al = cK
		cd = a3
		cC = cD
		goto a7
	}
	L = cL
	N = cM
	O = cK
	goto n
bi:
	Fn8633(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8633(m, 4, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	gp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ao = Fn12722(m, C)
	a = m.M
	if ao == 0 {
		goto bi
	}
	if C == 0 {
		bd = ao
		goto B
	}
	base.MemoryCopy(m, ao, gp, C)
	bd = ao
	goto B
a9:
	if uint32(A) < uint32(B) {
		goto bj
	}
	cV = B
bk:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cW = 1
	U = f
	V = cW
	ar = cW
	ce = cc
	cX = cT
bl:
	if ar != -1 {
		goto bm
	}
	x = U
	y = V
	z = -1
	goto d
bj:
	cV = A
	goto bk
bm:
	cY = cX + 1
	bf = V << 4
	bg = U
bn:
	if bf == 0 {
		af = U
		ag = V
		a1 = ar
		goto p
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bg+12))))
	if gx != 1 {
		bf = bf + -16
		bg = bg + 16
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	cZ = -1
	if gw == cZ {
		c4 = cZ
		a4 = ce
		goto bo
	}
	bh = b + 32
	if J == 0 {
		bj = 4
		goto C
	}
	c0 = J << 4
	as = Fn12722(m, c0)
	a = m.M
	if as == 0 {
		goto bp
	}
	W = gv
	at = 0
	c1 = J
bq:
	if J<<4 == at {
		bj = as
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if D != 0 {
		goto br
	}
	bi = 1
D:
	av = as + at
	*(*int32)(unsafe.Add(a, uint32(av))) = D
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(W)+12)))
	*(*uint8)(unsafe.Add(a, uint32(av+12))) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(av+8))) = D
	*(*int32)(unsafe.Add(a, uint32(av+4))) = bi
	c2 = 16
	c3 = c1 + -1
	if c3 != 0 {
		W = W + c2
		at = at + c2
		c1 = c3
		goto bq
	}
	bj = as
C:
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	fX = *(*int64)(unsafe.Add(a, uint32(b)+36))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c4 = gA
	a4 = fX
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4
	Fn12066(m, b+20, l1, b+48, b+32)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c8 == -1 {
		goto bs
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if da == 0 {
		goto bt
	}
	aw = c9
	db = da
bu:
	gB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gB != 0 {
		gC = *(*int32)(unsafe.Add(a, uint32(aw+4)))
		Fn12726(m, gC)
		a = m.M
	}
	dc = db + -1
	if dc != 0 {
		aw = aw + 16
		db = dc
		goto bu
	}
bt:
	if c8 != 0 {
		Fn12726(m, c9)
		a = m.M
	}
bs:
	if cY != cV {
		U = c6
		V = c7
		ar = c5
		ce = a4
		cX = cY
		goto bl
	}
	af = c6
	ag = c7
	a1 = c5
	goto p
bv:
	Fn8633(m, 1, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8633(m, 4, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	au = Fn12722(m, D)
	a = m.M
	if au == 0 {
		goto bv
	}
	if D == 0 {
		bi = au
		goto D
	}
	base.MemoryCopy(m, au, gy, D)
	bi = au
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	dL = aA + 8
	if dL == K+dn {
		ac = aJ
		goto u
	}
	bm = aJ
	bn = bz
	bo = bA
	aA = dL
	goto aD
aH:
	g2 = m.G0
	k = g2 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 20089844
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 63
	cf = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cf)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cf)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	aD = 1
	goto i
aG:
	dx = int32(uint32(i) >> 12)
	dy = dw&63 | -128
	if !(65535 < uint32(i)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bp)
		*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(dy)
		gO = dx | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gO)
		aD = 3
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dy)
	gP = dx&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(gP)
	gQ = int32(uint32(i)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(gQ)
	aD = 4
	goto i
aI:
	aE = 57344
	goto aJ
e:
	if u != dA {
		aH = aB
		goto E
	}
	aG = b + 20
	gV = m.G0
	E = gV - 16
	m.G0 = E
	bw = 4
	dG = *(*int32)(unsafe.Add(a, uint32(aG)))
	gW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dH = dG << 1
	if uint32(bw) < uint32(dH) {
		goto bw
	}
	bx = bw
bx:
	Fn12063(m, E+bw, dG, gW, bx, 4, 16)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gX != 1 {
		goto by
	}
	gY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, gY, gZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bv = dC - dD
	goto w
E:
	aI = aH + u<<4
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(aI)+12)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aI))) = dz
	dJ = u + dI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dJ
	X = dJ
	Y = aH
	Z = aH
	goto x
bz:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aH = g1
	goto E
bw:
	bx = dH
	goto bx
by:
	g0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bx
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = g0
	m.G0 = E + 16
	goto bz
aN:
	by = aE
	goto aO
aq:
	ab = Fn12723(m, 16)
	a = m.M
	if ab == 0 {
		goto bA
	}
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+12)) = uint8(bF)
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dU
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0))) = bF
	if aK == dU {
		goto a
	}
	dV = aL + aK*28
bB:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hb == -1 {
		goto a
	}
	bG = dV + -28
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = hc << 4
	bI = hd
bC:
	if bH == 0 {
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bI+12))))
	if he != 1 {
		bH = bH + -16
		bI = bI + 16
		goto bC
	}
	dW = b + 32
	Fn11605(m, dW, l1, bG)
	a = m.M
	Fn12066(m, b+48, l1, l0, dW)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hf
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f0
	dX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dX == -1 {
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dZ == 0 {
		goto bE
	}
	aN = dY
	d0 = dZ
bF:
	hg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if hg != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(aN+4)))
		Fn12726(m, hh)
		a = m.M
	}
	d1 = d0 + -1
	if d1 != 0 {
		aN = aN + 16
		d0 = d1
		goto bF
	}
bE:
	if dX != 0 {
		Fn12726(m, dY)
		a = m.M
	}
bD:
	if aL == bG {
		goto a
	}
	dV = bG
	goto bB
ar:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn11121(m, 16, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hp == -1 {
		goto b
	}
	if ac == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	et = 4
	eu = ac << (uint(et) % 32)
	ev = eu + -16
	ew = (int32(uint32(ev)>>(uint(et)%32)) + 1) & 3
	if ew == 0 {
		eB = bO
		goto bG
	}
	ex = ew << 4
	aQ = bO
bH:
	ey = aQ + 8
	hq = *(*int32)(unsafe.Add(a, uint32(ey)))
	if uint32(hq) <= uint32(c) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = c
	hr = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+12))) = uint8(hr)
bI:
	ez = aQ + 16
	eA = ex + -16
	if eA != 0 {
		ex = eA
		aQ = ez
		goto bH
	}
	eB = ez
bG:
	if uint32(ev) < 48 {
		goto b
	}
	o = eB
bJ:
	eC = o + 8
	hs = *(*int32)(unsafe.Add(a, uint32(eC)))
	if uint32(hs) <= uint32(c) {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = c
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(o+12))) = uint8(ht)
bK:
	eD = o + 24
	hu = *(*int32)(unsafe.Add(a, uint32(eD)))
	if uint32(hu) <= uint32(c) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = c
	hv = 0
	*(*uint8)(unsafe.Add(a, uint32(o+28))) = uint8(hv)
bL:
	eE = o + 40
	hw = *(*int32)(unsafe.Add(a, uint32(eE)))
	if uint32(hw) <= uint32(c) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = c
	hx = 0
	*(*uint8)(unsafe.Add(a, uint32(o+44))) = uint8(hx)
bM:
	eF = o + 56
	hy = *(*int32)(unsafe.Add(a, uint32(eF)))
	if uint32(hy) <= uint32(c) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = c
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(o+60))) = uint8(hz)
bN:
	eG = o + 64
	if eG != bO+eu {
		o = eG
		goto bJ
	}
	goto b
ag:
	ed = (int32(uint32(aO)>>4) + 1) & 3
	if ed == 0 {
		ej = l
		goto bO
	}
	ee = ed << 4
	aP = l
bP:
	ef = aP + 8
	hk = *(*int32)(unsafe.Add(a, uint32(ef)))
	if hk == 0 {
		goto bQ
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg
	*(*uint8)(unsafe.Add(a, uint32(aP+12))) = uint8(eg)
bQ:
	eh = aP + 16
	ei = ee + -16
	if ei != 0 {
		ee = ei
		aP = eh
		goto bP
	}
	ej = eh
bO:
	if uint32(aO) < 48 {
		goto b
	}
	n = ej
bR:
	ek = n + 8
	hl = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hl == 0 {
		goto bS
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(ek))) = el
	*(*uint8)(unsafe.Add(a, uint32(n+12))) = uint8(el)
bS:
	em = n + 24
	hm = *(*int32)(unsafe.Add(a, uint32(em)))
	if hm == 0 {
		goto bT
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(em))) = en
	*(*uint8)(unsafe.Add(a, uint32(n+28))) = uint8(en)
bT:
	eo = n + 40
	hn = *(*int32)(unsafe.Add(a, uint32(eo)))
	if hn == 0 {
		goto bU
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	*(*uint8)(unsafe.Add(a, uint32(n+44))) = uint8(ep)
bU:
	eq = n + 56
	ho = *(*int32)(unsafe.Add(a, uint32(eq)))
	if ho == 0 {
		goto bV
	}
	er = 0
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	*(*uint8)(unsafe.Add(a, uint32(n+60))) = uint8(er)
bV:
	es = n + 64
	if es != d4 {
		n = es
		goto bR
	}
	goto b
F:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if hM != 1 {
		goto bW
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if hN == -1 {
		goto c
	}
	if ae == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e1 = ae << 4
	e2 = p + e1
	aY = e1 + -16
	if d == 0 {
		goto bX
	}
	if aY&16 != 0 {
		e5 = p
		goto bY
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(e3) <= uint32(d) {
		goto bZ
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b2
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(b2)
	if d == b2 {
		goto b0
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryCopy(m, e4, e4+(e3-d), d)
b0:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
bZ:
	if aY == 0 {
		goto c
	}
	e5 = p + 16
bY:
	w = e5
b1:
	b3 = w + 8
	e6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(e6) <= uint32(d) {
		goto b2
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	*(*uint8)(unsafe.Add(a, uint32(w+12))) = uint8(b4)
	if d == b4 {
		goto b3
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	base.MemoryCopy(m, e7, e7+(e6-d), d)
b3:
	*(*int32)(unsafe.Add(a, uint32(b3))) = d
b2:
	b5 = w + 24
	e8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(e8) <= uint32(d) {
		goto b4
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	*(*uint8)(unsafe.Add(a, uint32(w+28))) = uint8(b6)
	if d == b6 {
		goto b5
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	base.MemoryCopy(m, e9, e9+(e8-d), d)
b5:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d
b4:
	fa = w + 32
	if fa != e2 {
		w = fa
		goto b1
	}
c:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h4
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f2
	goto a
W:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 17179869184
	ae = e0
	goto F
Y:
	Fn8672(m, 19631636, 43, 19830744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
r:
	eZ = aS + 2
	if eZ == K+eH {
		ae = b1
		goto F
	}
	bQ = b1
	bR = eX
	bS = eY
	aS = eZ
	goto Z
b6:
	b1 = bY
	eX = bZ
	eY = b0
	goto r
G:
	if uint32(ad&255) < uint32(eR) {
		ad = ad + 1
		F = bY
		bT = bZ
		bU = b0
		goto aa
	}
	goto b6
s:
	Fn12726(m, aT)
	a = m.M
	bY = F
	bZ = bT
	b0 = bU
	goto G
ab:
	eW = 1
	Fn11121(m, eW, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aW = aV + F<<4
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+12)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	eV = F + aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eV
	bY = eV
	bZ = aV
	b0 = aV
	goto G
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aV = hL
	goto t
ac:
	bX = eU
	goto ad
ae:
	hK = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = hK
	m.G0 = G + 16
	goto b7
bW:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if hT == -1 {
		goto c
	}
	if ae == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fr = 4
	fs = ae << (uint(fr) % 32)
	ft = fs + -16
	fu = (int32(uint32(ft)>>(uint(fr)%32)) + 1) & 3
	if fu == 0 {
		fz = b7
		goto b8
	}
	fv = fu << 4
	a0 = b7
b9:
	fw = a0 + 8
	hU = *(*int32)(unsafe.Add(a, uint32(fw)))
	if uint32(hU) <= uint32(d) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = d
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(a0+12))) = uint8(hV)
ca:
	fx = a0 + 16
	fy = fv + -16
	if fy != 0 {
		fv = fy
		a0 = fx
		goto b9
	}
	fz = fx
b8:
	if uint32(ft) < 48 {
		goto c
	}
	r = fz
cb:
	fA = r + 8
	hW = *(*int32)(unsafe.Add(a, uint32(fA)))
	if uint32(hW) <= uint32(d) {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = d
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(r+12))) = uint8(hX)
cc:
	fB = r + 24
	hY = *(*int32)(unsafe.Add(a, uint32(fB)))
	if uint32(hY) <= uint32(d) {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = d
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r+28))) = uint8(hZ)
cd:
	fC = r + 40
	h0 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if uint32(h0) <= uint32(d) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = d
	h1 = 0
	*(*uint8)(unsafe.Add(a, uint32(r+44))) = uint8(h1)
ce:
	fD = r + 56
	h2 = *(*int32)(unsafe.Add(a, uint32(fD)))
	if uint32(h2) <= uint32(d) {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = d
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(r+60))) = uint8(h3)
cf:
	fE = r + 64
	if fE != b7+fs {
		r = fE
		goto cb
	}
	goto c
bX:
	fb = (int32(uint32(aY)>>4) + 1) & 3
	if fb == 0 {
		fh = p
		goto cg
	}
	fc = fb << 4
	aZ = p
ch:
	fd = aZ + 8
	hO = *(*int32)(unsafe.Add(a, uint32(fd)))
	if hO == 0 {
		goto ci
	}
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	*(*uint8)(unsafe.Add(a, uint32(aZ+12))) = uint8(fe)
ci:
	ff = aZ + 16
	fg = fc + -16
	if fg != 0 {
		fc = fg
		aZ = ff
		goto ch
	}
	fh = ff
cg:
	if uint32(aY) < 48 {
		goto c
	}
	q = fh
cj:
	fi = q + 8
	hP = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hP == 0 {
		goto ck
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	*(*uint8)(unsafe.Add(a, uint32(q+12))) = uint8(fj)
ck:
	fk = q + 24
	hQ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if hQ == 0 {
		goto cl
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl
	*(*uint8)(unsafe.Add(a, uint32(q+28))) = uint8(fl)
cl:
	fm = q + 40
	hR = *(*int32)(unsafe.Add(a, uint32(fm)))
	if hR == 0 {
		goto cm
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	*(*uint8)(unsafe.Add(a, uint32(q+44))) = uint8(fn)
cm:
	fo = q + 56
	hS = *(*int32)(unsafe.Add(a, uint32(fo)))
	if hS == 0 {
		goto cn
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	*(*uint8)(unsafe.Add(a, uint32(q+60))) = uint8(fp)
cn:
	fq = q + 64
	if fq != e2 {
		q = fq
		goto cj
	}
	goto c
U:
	if ag == 0 {
		fN = af
		fO = a1
		goto l
	}
	fF = af + ag<<4
	b8 = af
	fG = ag
	fH = a1
	goto o
}
func Fn12712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if 1 < uint32(l2) {
		a = -28
	} else {
		a = 0
	}
	return a
}
