//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p5"
	"unsafe"
)

func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, pb, b, c, L, pc, pd, pe, f2, f3, f4, pf, pg, ph, pi, f5 int32
	var pj, d7, pk, bX, f6, f7, pl, pm, pn, f8, po, d8, pp, pq, f9, ga int32
	var gb, d9, ea, cJ, eb, ec, pr, cK, ed, gc, ps, pt, pu, gd, ge, gf int32
	var gg, pv, pw, px, gh, gi, py, pz, pA, pB, gj, pC, au, pD, pE, cL int32
	var ee, gk, gl, gm, gn, bF, bY, gp, gq, gr, ef, gs, gt, gu, gv, gw int32
	var pF, eg, gx, gy, bZ, pG, eh, aT, pH, gz, ei, gA, ej, gB, pI, aU int32
	var bG, gC, gD, pJ, ek, pK, b0, gE, gF, pL, pM, pN, gG, U, pO, gH int32
	var pP, gI, pQ, pR, X, gJ, gK, pS, pT, bH, bI, gL, gM, el, em, gN int32
	var gO, av, aV, cM, cN, gP, en, gQ, gR, gS, gT, gU, gV, cO, gW, gX int32
	var gY, gZ, g0, g1, g2, cP, g3, g4, g5, g6, cQ, g7, g8, aw, cR, g9 int32
	var ha, hb, hc, pU, cS, aW, ax, pV, hd, pW, pX, pY, pZ, p0, eo, he int32
	var ep, hf, p1, hg, eq, hh, p2, p3, er, cT, p4, es, p5, b1, hi, hj int32
	var p6, p7, p8, hk, ah, p9, qa, b2, b3, hl, hm, et, eu, hn, ho, ay int32
	var aX, cU, cV, hp, hq, hr, hs, ht, hu, cW, qb, ev, qc, qd, az, qe int32
	var hv, qf, hw, qg, qh, ai, hx, hy, qi, qj, ew, ex, hz, hA, hB, hC int32
	var hD, ey, b4, hE, qk, cX, hF, hG, ez, hH, hI, cY, ql, qm, aA, qn int32
	var hJ, qo, hK, qp, qq, Y, hL, hM, qr, qs, b5, qt, qu, eA, eB, hN int32
	var hO, hP, hQ, eC, hR, b6, hS, qv, cZ, hT, hU, hV, hW, hX, hY, qw int32
	var eD, qx, qy, qz, qA, eE, aY, aZ, aj, ak, al, hZ, c0, c1, c2, h0 int32
	var h1, h2, h3, qB, c3, qC, h4, h5, qD, qE, qF, h6, h7, h8, a0, qG int32
	var h9, ia, eF, qH, ib, qI, qJ, ic, qK, id, ie, qL, ig, ih, ii, a1 int32
	var ij, ik, il, c4, qM, im, a2, qN, c5, c6, in, io, ip, iq, bJ, b7 int32
	var ir, is, it, bK, iu, iv, iw, ix, iy, iz, iA, iB, iC, qO, c7, iD int32
	var iE, eG, eH, iF, iG, eI, aB, qP, iH, c8, iI, eJ, iJ, qQ, qR, iK int32
	var Z, aa, V, eK, a3, qS, iL, eL, iM, eM, iN, qT, a4, a5, a6, a7 int32
	var qU, qV, iO, qW, iP, qX, qY, qZ, q0, c9, b8, q1, q2, q3, q4, iQ int32
	var iR, iS, iT, iU, iV, iW, eN, iX, q5, aC, q6, q7, b9, ca, iY, iZ int32
	var eO, eP, i0, i1, a8, da, cb, db, i2, i3, i4, q8, q9, eQ, ra, rb int32
	var i5, i6, i7, i8, i9, ja, jb, rc, rd, eR, jc, jd, je, re, eS, eT int32
	var rf, rg, rh, jf, eU, eV, eW, cc, dc, cd, jg, jh, ji, jj, jk, jl int32
	var jm, ri, jn, ab, a9, aD, ba, ce, bb, aE, rj, rk, rl, rm, rn, eX int32
	var jo, jp, ro, eY, am, bL, an, jq, dd, jr, js, jt, ju, rp, de, df int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, dg, jE, jF, jG, jH, jI, jJ int32
	var jK, rq, jL, jM, rr, rs, bc, rt, jN, ru, jO, rv, rw, rx, jP, ry int32
	var rz, rA, rB, aF, jQ, jR, jS, rC, jT, jU, jV, jW, jX, rD, dh, jY int32
	var jZ, j0, rE, di, dj, eZ, cf, dk, e0, dl, dm, j1, dn, do, cg, dp int32
	var dq, dr, E, j2, f, F, ao, ap, j3, j4, rF, e1, rG, ch, j5, j6 int32
	var rH, rI, rJ, j7, e2, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int32
	var bd, rK, kj, rL, kk, rM, rN, W, ds, kl, km, dt, kn, rO, rP, rQ int32
	var rR, ko, rS, kp, rT, rU, du, rV, rW, dv, e3, kq, kr, ks, kt, bM int32
	var ku, kv, kw, rX, rY, rZ, r0, be, kx, r1, dw, ky, kz, e4, kA, kB int32
	var kC, kD, kE, kF, ci, kG, kH, kI, kJ, r2, dx, kK, kL, bN, bO, e5 int32
	var y, dy, e6, kM, r3, e7, r4, cj, kN, kO, r5, r6, r7, kP, r8, e8 int32
	var r9, aG, sa, sb, dz, e9, kQ, kR, kS, kT, ck, kU, kV, bP, kW, kX int32
	var kY, kZ, k0, k1, k2, sc, p, v, e, ac, fa, k3, cl, sd, se, sf int32
	var sg, sh, k4, k5, k6, si, cm, cn, sj, aH, sk, k7, sl, k8, sm, sn int32
	var bf, so, k9, la, sp, sq, aI, lb, lc, ld, sr, fb, ss, co, le, lf int32
	var st, su, sv, fc, sw, fd, sx, cp, sy, lg, lh, li, lj, lk, ll, lm int32
	var sz, fe, sA, cq, ln, lo, sB, sC, sD, sE, sF, lp, lq, dA, lr, sG int32
	var aJ, sH, sI, cr, cs, ls, lt, ff, fg, lu, lv, bg, dB, ct, dC, lw int32
	var bh, lx, ly, sJ, lz, dD, fh, sK, sL, sM, sN, lA, sO, lB, sP, sQ int32
	var lC, sR, lD, lE, lF, fi, lG, fj, sS, sT, sU, sV, sW, sX, lH, aq int32
	var sY, lI, sZ, lJ, s0, s1, ad, s2, cu, lK, lL, lM, bi, lN, lO, s3 int32
	var s4, aK, lP, lQ, fk, s5, s6, lR, s7, lS, s8, s9, bj, ta, lT, lU int32
	var tb, tc, dE, fl, lV, lW, lX, lY, bk, lZ, cv, l3, td, te, bl, l4 int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, tf, dF, mg, mh, mi int32
	var mj, tg, dG, mk, ml, fm, mm, mn, mo, mp, aL, ae, n, aM, bm, bn int32
	var bo, dH, dI, dJ, mq, mr, ms, mt, mu, dK, mv, mw, mx, dL, my, mz int32
	var mA, ar, fn, th, mB, mC, mD, fo, mE, cw, mF, fp, mG, fq, fr, fs int32
	var mH, ti, ft, tj, cx, mI, mJ, tk, tl, tm, mK, as, tn, to, fu, fv int32
	var mL, mM, mN, mO, bQ, cy, mP, mQ, mR, tp, mS, mT, mU, mV, mW, tq int32
	var mX, q, r, d, w, mY, mZ, m0, fw, m1, fx, s, t, u, m2, fy int32
	var m3, cz, tr, ts, tt, tu, m4, m5, m6, bp, tv, aN, bR, tw, m7, tx int32
	var m8, ty, tz, bq, m9, na, tA, bS, nb, nc, nd, tB, fz, tC, cA, ne int32
	var nf, tD, tE, tF, ng, br, nh, ni, nj, nk, nl, nm, fA, dM, tG, tH int32
	var aO, tI, tJ, nn, no, tK, fB, tL, cB, np, nq, tM, tN, tO, nr, at int32
	var tP, ns, tQ, nt, tR, tS, af, dN, nu, nv, bs, nw, dO, tT, tU, aP int32
	var nx, ny, nz, tV, nA, tW, nB, tX, tY, bt, nC, nD, tZ, t0, bT, bU int32
	var nE, nF, fC, fD, nG, nH, dP, aQ, bu, dQ, t1, t2, bv, nI, cC, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, fE, nV, nW, t3, t4 int32
	var t5, dR, nX, nY, cD, cE, nZ, n0, fF, fG, n1, n2, bw, dS, cF, dT int32
	var n3, aR, n4, n5, n6, dU, n7, t6, t7, t8, t9, n8, ua, n9, ub, uc int32
	var oa, ob, oc, od, oe, of, ud, ue, uf, ug, uh, ui, uj, uk, dV, fH int32
	var fI, fJ, fK, fL, fM, bx, by, bz, bA, bB, bC, bD, bE, N, H, O int32
	var x, P, Q, C, R, D, og, dW, oh, oi, oj, ok, ol, om, dX, on int32
	var oo, op, dY, oq, or, os, dZ, ot, ou, ov, ul, g, h, i, j, k int32
	var l, ow, G, I, z, o, A, J, K, B, d0, ox, oy, oz, oA, d1 int32
	var oB, oC, d2, oD, oE, oF, oG, oH, oI, um, oJ, oK, un, S, uo, T int32
	var up, uq, ur, us, oL, ut, oM, fN, oN, fO, fP, oO, oP, fQ, oQ, uu int32
	var cG, oR, fR, fS, oS, uv, oT, fT, bV, uw, ux, uy, d3, fU, oU, fV int32
	var oV, uz, oW, fW, oX, uA, oY, cH, fX, uB, fY, d4, oZ, o0, d5, o1 int32
	var o2, o3, uC, uD, bW, cI, o4, o5, uE, uF, o6, o7, o8, uG, d6, fZ int32
	var aS, uH, o9, pa int32
	var f0, f1 int64
	_, _, _, _, _ = rQ, sM, sU, t8, uf
	ag = 0
	pb = m.G0
	b = pb - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	L = b + 100
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch pc {
	case 0:
		goto ct
	case 1:
		goto cu
	case 2:
		goto cv
	case 3:
		goto cw
	case 4:
		goto cx
	case 5:
		goto cy
	case 6:
		goto cz
	default:
		o9 = b
		pa = ag
	}
cA:
	m.G0 = o9 + 160
	return pa
d:
	uH = *(*int32)(unsafe.Add(a, uint32(aS)+148))
	o9 = aS
	pa = uH
	goto cA
w:
	*(*int32)(unsafe.Add(a, uint32(d6)+56)) = -1
	Fn8209(m, d6)
	a = m.M
	aS = fZ
	goto d
b:
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+144))
	if d0 == 0 {
		goto x
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ox {
		goto x
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oy
	if oy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	oz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oz {
		goto y
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oA
	if oA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if d1 == 0 {
		goto z
	}
	oB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oB {
		goto z
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oC
	if oC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
z:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if d2 == 0 {
		goto A
	}
	oD = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oD {
		goto A
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oE
	if oE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
A:
	if B == 0 {
		goto B
	}
	oF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oF {
		goto B
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oG
	if oG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if A == 0 {
		goto C
	}
	oH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oH {
		goto C
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = oI
	if oI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	um = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if um == 0 {
		d6 = G
		fZ = o
		goto w
	}
	oJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+88))
	if oK != 0 {
		goto cB
	}
	S = 0
cC:
	uo = m.G22
	T = *(*int32)(unsafe.Add(a, uint32(uo)))
	if S == T {
		goto cD
	}
	up = *(*int32)(unsafe.Add(a, uint32(S)+4))
	uq = *(*int32)(unsafe.Add(a, uint32(up)+84))
	if -1 < uq {
		goto D
	}
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if ur&64 == 0 {
		goto D
	}
	us = *(*int32)(unsafe.Add(a, uint32(T)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(us)+84))
	if -1 < oL {
		goto aN
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if ut&64 == 0 {
		goto aN
	}
	oM = 1
	if S == T {
		cG = oM
		goto j
	}
	fN = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if fN == 0 {
		goto cE
	}
	oN = *(*int32)(unsafe.Add(a, uint32(fN)+8))
	if 1 <= oN {
		goto cF
	}
	oR = 0
cG:
	fY = oR
aO:
	if fY == 0 {
		goto h
	}
cD:
	Fn8289(m, oJ, o+96, o+156, o+152)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if d4 == 0 {
		goto E
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < oZ {
		goto E
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = o0
	if o0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
E:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	if d5 == 0 {
		goto F
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < o1 {
		goto F
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = o2
	if o2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
F:
	o3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o))) = o3 + 50681
	uC = m.G6
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	bW = m.Env.PyObject_CallFunction(m, uD, o3+30434, o)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(o)+156))
	if bW != 0 {
		goto cH
	}
	if cI == 0 {
		goto h
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < o4 {
		goto h
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = o5
	if o5 == 0 {
		o8 = cI
		goto aP
	}
h:
	uG = m.G1
	Fn8197(m, uG+92153, J, K)
	a = m.M
	d6 = G
	fZ = o
	goto w
a:
	ow = 0
	G = g
	I = h
	z = ow
	o = i
	A = j
	J = k
	K = l
	B = ow
	goto b
c:
	og = *(*int32)(unsafe.Add(a, uint32(H)+92))
	dW = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(og))) = R
	if dW == 0 {
		goto G
	}
	oh = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < oh {
		goto G
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = oi
	if oi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	oj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oj {
		goto H
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ok
	if ok != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if D == 0 {
		goto I
	}
	ol = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ol {
		goto I
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = om
	if om != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	dX = *(*int32)(unsafe.Add(a, uint32(x)+132))
	if dX == 0 {
		goto J
	}
	on = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < on {
		goto J
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = oo
	if oo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
J:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(x)+132)) = op
	dY = *(*int32)(unsafe.Add(a, uint32(x)+124))
	if dY == op {
		goto K
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < oq {
		goto K
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = or
	if or != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
K:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(x)+124)) = os
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+136))
	if dZ == os {
		goto L
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ot {
		goto L
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ou
	if ou != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
L:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(x)+136)) = ov
	ul = m.G1
	G = N
	I = H
	z = O
	o = x
	A = P
	J = Q
	K = ul + 2113
	B = ov
	goto b
e:
	N = bx
	H = by
	O = 0
	x = bz
	P = bA
	Q = bB
	C = bC
	R = bD
	D = bE
	goto c
M:
	bx = aL
	by = dH
	bz = n
	bA = 0
	bB = 220
	bC = fq
	bD = fr
	bE = fs
	goto e
N:
	bx = fH
	by = fI
	bz = fJ
	bA = 0
	bB = 225
	bC = fK
	bD = fL
	bE = fM
	goto e
aQ:
	fy = mY
	m3 = m1
aR:
	switch fy {
	case 0:
		goto cI
	default:
	}
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	tr = m.G31
	if cz == tr {
		goto aS
	}
	ts = m.G30
	if cz == ts {
		goto aS
	}
	tt = m.G5
	if cz != tt {
		goto cJ
	}
aS:
	tu = m.G31
	m6 = base.B2i32(cz == tu)
cK:
	if m6 == 0 {
		goto aT
	}
	bp = 0
	tv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aN = Fn8312(m, tv, bp, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = aN
	bR = 222
	if aN != 0 {
		goto cL
	}
	N = q
	H = r
	O = bp
	x = d
	P = 0
	Q = bR
	C = s
	R = t
	D = u
	goto c
f:
	dH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+124)) = dI
	*(*int32)(unsafe.Add(a, uint32(n)+132)) = dI
	*(*int32)(unsafe.Add(a, uint32(n)+136)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+144))
	if dJ == dI {
		goto O
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < mq {
		goto O
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = mr
	if mr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
O:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(n)+144)) = ms
	if ae == ms {
		goto P
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mt {
		goto P
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mu
	if mu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
P:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+140))
	if dK == 0 {
		goto Q
	}
	mv = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < mv {
		goto Q
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = mw
	if mw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
Q:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(n)+140)) = mx
	dL = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if dL == mx {
		goto R
	}
	my = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < my {
		goto R
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = mz
	if mz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
R:
	mA = *(*int32)(unsafe.Add(a, uint32(dH)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(mA)))
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(mA))) = fn
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = fn
	if ar == fn {
		goto cM
	}
	th = m.G5
	if ar != th {
		goto cN
	}
cM:
	mB = 0
	if ar == mB {
		goto S
	}
	mC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mC {
		goto S
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mD
	if mD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
S:
	mG = 0
	fq = mG
	fr = mB
	fs = mG
cO:
	Fn8289(m, dH, n+132, n+124, n+136)
	a = m.M
	mH = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[0])))
	ft = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	tj = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cx = m.Env.X_PyDict_GetItem_KnownHash(m, ti, ft, tj)
	a = m.M
	if cx == 0 {
		goto cP
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mI {
		as = cx
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = mI + 1
	as = cx
aU:
	tn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	to = m.G43
	if tn == to {
		goto cQ
	}
	bQ = 0
	cy = as
	mP = -2147483648
	mQ = n + 100
cR:
	mR = 0
	*(*int32)(unsafe.Add(a, uint32(n)+100)) = mR
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = bQ
	tp = Fn8195(m, cy, mQ, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+140)) = tp
	if bQ == mR {
		goto T
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mS {
		goto T
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mT
	if mT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
T:
	mU = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mU {
		goto aV
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mV
	if mV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aV:
	mW = *(*int32)(unsafe.Add(a, uint32(n)+140))
	if mW == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+24)) = mW
	tq = m.G1
	mX = 0
	q = aL
	r = dH
	d = n
	w = aM
	mY = mX
	mZ = bm
	m0 = bn
	fw = tq + 2113
	m1 = n + 140
	fx = bo
	s = fq
	t = fr
	u = fs
	m2 = mX
	goto aQ
aW:
	k3 = e + 100
cS:
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	sd = m.G31
	if cl == sd {
		goto aX
	}
	se = m.G30
	if cl == se {
		goto aX
	}
	sf = m.G5
	if cl != sf {
		goto cT
	}
aX:
	sg = m.G31
	k6 = base.B2i32(cl == sg)
cU:
	if k6 == 0 {
		goto aY
	}
	si = m.G1
	cm = 0
	cn = 222
	sj = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	aH = Fn8312(m, sj, cm, cm)
	a = m.M
	if aH != 0 {
		goto cV
	}
	mo = si + 2113
cW:
	mp = 0
	G = p
	I = v
	z = mp
	o = e
	A = mp
	J = cn
	K = mo
	B = cm
	goto b
U:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+148)) = e6
	*(*int32)(unsafe.Add(a, uint32(y)+140)) = e6
	kM = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[0])))
	e7 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	r4 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, r3, e7, r4)
	a = m.M
	if cj == e6 {
		goto cX
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kN + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = cj
	aG = cj
cZ:
	sa = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	sb = m.G43
	if sa == sb {
		goto c0
	}
	ck = aG
	kU = -2147483648
	kV = y + 100
	bP = 0
c1:
	kW = 0
	*(*int32)(unsafe.Add(a, uint32(y)+100)) = kW
	*(*int32)(unsafe.Add(a, uint32(y)+96)) = bP
	kX = Fn8195(m, ck, kV, kU)
	a = m.M
	if bP == kW {
		goto V
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kY {
		goto V
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kZ
	if kZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
V:
	k0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k0 {
		goto aZ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k1
	if k1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aZ:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = k2
	sc = m.G1
	if kX != 0 {
		goto c2
	}
	g = bN
	h = bO
	i = y
	j = k2
	k = 220
	l = sc + 2113
	goto a
a0:
	rK = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[2])))
	rL = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(rL)+72))
	if kk == 0 {
		goto c3
	}
	rM = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, bd, kj)
	a = m.M
	W = rM
c4:
	ds = 212
	if W != 0 {
		goto c5
	}
	aL = E
	ae = 0
	n = f
	aM = F
	bm = ao
	bn = ap
	bo = ds
	goto f
a1:
	aL = kd
	ae = ke
	n = kf
	aM = kg
	bm = kh
	bn = ki
	bo = 212
	goto f
a2:
	kd = j8
	ke = 0
	kf = j9
	kg = ka
	kh = kb
	ki = kc
	goto a1
a3:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = j3
	j4 = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[0])))
	e1 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[3])))
	rG = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, rF, e1, rG)
	a = m.M
	if ch == j3 {
		goto c6
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j5 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = j5 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = ch
	bd = ch
	goto a0
r:
	*(*int32)(unsafe.Add(a, uint32(cg)+124)) = 0
	E = dn
	j2 = do
	f = cg
	F = dp
	ao = dq
	ap = dr
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(cf)+140)) = 0
	if 1073741823 < e0 {
		dn = di
		do = dj
		cg = cf
		dp = dk
		dq = dl
		dr = dm
		goto r
	}
	j1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = j1
	if j1 != 0 {
		dn = di
		do = dj
		cg = cf
		dp = dk
		dq = dl
		dr = dm
		goto r
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	dn = di
	do = dj
	cg = cf
	dp = dk
	dq = dl
	dr = dm
	goto r
k:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		E = l0
		j2 = l1
		f = b
		F = c
		ao = L
		ap = L
		goto a3
	}
	rt = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[4])))
	ru = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(ru)+64))
	if jO != 0 {
		goto c8
	}
	rv = m.Env.PyObject_Call(m, bc, jN, int32(0))
	a = m.M
	aF = rv
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	jQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jQ {
		goto a6
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jR
	if jR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jS
	rC = m.G1
	jT = 205
	if aF != 0 {
		goto c9
	}
	g = l0
	h = l1
	i = b
	j = jS
	k = jT
	l = rC + 2113
	goto a
da:
	rq = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(an)))
	if jL <= 1073741823 {
		goto db
	}
	g = l0
	h = l1
	i = b
	j = de
	k = df
	l = rq + 2113
	goto a
dc:
	if a9 == 0 {
		goto W
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jv {
		goto W
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jw
	if jw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
W:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jx
	if ba == jx {
		goto X
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jy {
		goto X
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jz
	if jz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
X:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jA
	if bb == jA {
		goto Y
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jB {
		goto Y
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jC
	if jC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Y:
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = ce
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jE
	if dg == jE {
		goto Z
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jF {
		goto Z
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = jG
	if jG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
Z:
	if aD == 0 {
		goto aa
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jH {
		goto aa
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jI
	if jI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aa:
	if aE == 0 {
		goto k
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jJ {
		goto k
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jK
	if jK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto k
i:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = bL
	if dd == 0 {
		goto ab
	}
	jr = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jr {
		goto ab
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = js
	if js != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ab:
	if am == 0 {
		goto ac
	}
	jt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jt {
		goto ac
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ju
	if ju != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	rp = m.G1
	de = 0
	df = 205
	if an != 0 {
		goto da
	}
	g = l0
	h = l1
	i = b
	j = de
	k = df
	l = rp + 2113
	goto a
ad:
	rj = m.G31
	if ab == rj {
		goto a7
	}
	rk = m.G30
	if ab == rk {
		goto a7
	}
	rl = m.G5
	if ab != rl {
		goto dd
	}
a7:
	rm = m.G31
	eX = base.B2i32(ab == rm)
de:
	jo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jo {
		goto a8
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jp
	if jp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	if eX < 0 {
		am = aD
		bL = ce
		an = aE
		goto i
	}
	if eX != 0 {
		goto dc
	}
	ro = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8225(m, ro, a9, ba, bb)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eY
	am = aD
	bL = ce
	an = aE
	goto i
ae:
	Fn8287(m, l1, a5, a4, a6)
	a = m.M
	eT = 0
	Fn8179(m, eT)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8179(m, rf)
	a = m.M
	Fn8179(m, eT)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8179(m, rg)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8179(m, rh)
	a = m.M
	jf = m.G1
	Fn8197(m, jf+92080, eS, jf+2113)
	a = m.M
	Fn8289(m, l1, b+128, b+144, b+140)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eW
	cc = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if cc == eT {
		am = Z
		bL = aa
		an = V
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cd = Fn8194(m, dc, cc)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < jg {
		goto a9
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = jh
	if jh != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ji {
		goto ba
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jj
	if jj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ba:
	if cd == 0 {
		am = Z
		bL = aa
		an = V
		goto i
	}
	jk = Fn8319(m, l0, cd, b+148)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jl {
		goto bb
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jm
	if jm != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bb:
	if jk == 1 {
		goto df
	}
	if jk != 0 {
		am = Z
		bL = aa
		an = V
		goto i
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ab = ri
	a9 = eU
	aD = Z
	ba = eV
	ce = aa
	bb = eW
	aE = V
	goto ad
l:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jc = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jc {
		goto bc
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jd
	if jd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bc:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = je
	re = m.G1
	g = l0
	h = l1
	i = b
	j = je
	k = 205
	l = re + 2113
	goto a
dg:
	rc = m.G4
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	m.Env.PyErr_SetObject(m, rd, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto l
s:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eI = iG
dh:
	aB = *(*int32)(unsafe.Add(a, uint32(eI)))
	if aB == 0 {
		goto di
	}
	qP = m.G5
	if aB != qP {
		goto dj
	}
di:
	iH = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	if iH != 0 {
		eI = iH
		goto dh
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c8
	iK = iG
	Z = c8
	aa = c8
	V = c8
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	eK = iK
dl:
	a3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if a3 == 0 {
		goto dm
	}
	qS = m.G5
	if a3 != qS {
		goto dn
	}
dm:
	iL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if iL != 0 {
		eK = iL
		goto dl
	}
	eL = 0
	a4 = eL
	a5 = eL
	a6 = eL
do:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qV = m.G20
	if qU != qV {
		goto dp
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if iO <= qW>>1 {
		goto dq
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = iP
	qX = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	qY = *(*int32)(unsafe.Add(a, uint32(qX+iP<<2)))
	c9 = qY
bd:
	if c9 != 0 {
		goto dr
	}
	b8 = 0
	Fn8179(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	Fn8179(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8179(m, q1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	q2 = m.G45
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = Fn8288(m, l1, q3)
	a = m.M
	if q4 != 0 {
		goto ds
	}
	eS = 207
	goto ae
be:
	if 1073741823 < eH {
		goto s
	}
	iF = eH + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = iF
	if iF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	goto s
bf:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ie
	qL = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[5])))
	a1 = m.Env.X_PyType_Lookup(m, ih, ii)
	a = m.M
	if a1 == ie {
		goto dg
	}
	ij = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+136))
	if ik != 0 {
		goto dt
	}
	il = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < il {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = il + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	im = ij
	a2 = a1
dv:
	qN = m.G43
	if im == qN {
		goto dw
	}
	bJ = 0
	b7 = a2
	ir = bZ
	is = -2147483648
dx:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	bK = Fn8195(m, b7, ir, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	if bJ == it {
		goto af
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iu {
		goto af
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iv
	if iv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iw {
		goto bg
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ix
	if ix != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bg:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iy
	if bK == iy {
		goto l
	}
	iz = Fn8319(m, l0, bK, b+148)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iA {
		goto bh
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iB
	if iB != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if iz == 1 {
		goto dy
	}
	if iz != 0 {
		goto l
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qO = *(*int32)(unsafe.Add(a, uint32(iC)))
	eG = iC
	eH = qO
	goto be
dz:
	qI = m.G4
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	m.Env.PyErr_SetObject(m, qJ, h8)
	a = m.M
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ic
	qK = m.G1
	g = l0
	h = l1
	i = b
	j = ic
	k = 205
	l = qK + 2113
	goto a
bi:
	g = l0
	h = l1
	i = b
	j = 0
	k = 205
	l = ib
	goto a
bj:
	bZ = b + 100
	pG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eh = pG
dA:
	aT = *(*int32)(unsafe.Add(a, uint32(eh)))
	if aT == 0 {
		goto dB
	}
	pH = m.G5
	if aT != pH {
		goto dC
	}
dB:
	gz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if gz != 0 {
		eh = gz
		goto dA
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ei
	aU = ei
	bG = ei
dD:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	gD = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[6])))
	pK = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pJ, ek, pK)
	a = m.M
	if b0 == gC {
		goto dE
	}
	gE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gE {
		U = b0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gE + 1
	U = b0
bk:
	pO = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[7])))
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if gI == 0 {
		goto dF
	}
	pQ = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, U, gH)
	a = m.M
	X = pQ
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	if X == 0 {
		goto dH
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gJ {
		goto bl
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gK
	if gK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	pS = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pT = m.G43
	if pS == pT {
		goto dI
	}
	av = 0
	aV = X
	cM = bZ
	cN = -2147483648
ag:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = av
	en = Fn8195(m, aV, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = en
	if av == gP {
		goto ah
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gQ {
		goto ah
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gR
	if gR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gS {
		goto bm
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gT
	if gT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bm:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gU
	if en == gU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = en
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gV
	cO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cO == gV {
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gW {
		goto ai
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gX
	if gX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ai:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gY
	if aU == gY {
		goto aj
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aj:
	if bG == 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g1 {
		goto t
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g2
	if g2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
t:
	qF = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[8])))
	a0 = m.Env.X_PyType_Lookup(m, h7, h8)
	a = m.M
	if a0 == 0 {
		goto dz
	}
	qG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(qG)+136))
	if h9 != 0 {
		goto dK
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ia {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ia + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	id = a0
	goto bf
bn:
	pD = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pE = m.G43
	if pD == pE {
		goto dM
	}
	bF = 0
	bY = au
	gp = -2147483648
	gq = b + 100
dN:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	ef = Fn8195(m, bY, gq, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ef
	if bF == gr {
		goto ak
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gs {
		goto ak
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gt
	if gt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	gu = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gu {
		goto bo
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gv
	if gv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bo:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gw
	pF = m.G1
	if ef != 0 {
		goto dO
	}
	g = l0
	h = l1
	i = b
	j = gw
	k = 196
	l = pF + 2113
	goto a
dP:
	q = l0
	r = l1
	d = b
	w = c
	mY = 1
	mZ = L
	m0 = L
	fw = py
	m1 = ag
	fx = pA
	s = gg
	t = gh
	u = gi
	m2 = pz
	goto aQ
cz:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gj
	pC = m.G1
	if l2 != 0 {
		p = l0
		v = l1
		e = b
		ac = c
		fa = pB
		goto aW
	}
	g = l0
	h = l1
	i = b
	j = gj
	k = 225
	l = pC + 2113
	goto a
cy:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f1
	pw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	px = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f1
	gh = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pw
	if l2 == 0 {
		fH = l0
		fI = l1
		fJ = b
		fK = gg
		fL = gh
		fM = gi
		goto N
	}
	py = *(*int32)(unsafe.Add(a, uint32(c)+72))
	pz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	goto dP
cx:
	if l2 == 0 {
		j8 = l0
		j9 = b
		ka = c
		kb = L
		kc = L
		goto a2
	}
	gf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gf {
		bN = l0
		bO = l1
		e5 = l2
		y = b
		dy = c
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gf + 1
	bN = l0
	bO = l1
	e5 = l2
	y = b
	dy = c
	goto U
cw:
	ps = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ps
	pu = m.G1
	if l2 != 0 {
		goto dQ
	}
	ib = pu + 2113
	goto bi
cv:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ea
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = f0
	ec = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = f0
	cK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = f0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ea
	if l2 == ea {
		am = ec
		bL = cJ
		an = cK
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gc {
		ab = l2
		a9 = ed
		aD = ec
		ba = d9
		ce = cJ
		bb = eb
		aE = cK
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc + 1
	ab = l2
	a9 = ed
	aD = ec
	ba = d9
	ce = cJ
	bb = eb
	aE = cK
	goto ad
cu:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pq
	if l2 == f9 {
		goto l
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ga {
		goto s
	}
	gb = ga + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gb
	eG = l2
	eH = gb
	goto be
ct:
	pd = m.G5
	if l2 == pd {
		goto dR
	}
	pe = m.G1
	f2 = 0
	f3 = 174
	if l2 != 0 {
		goto dS
	}
	g = l0
	h = l1
	i = b
	j = f2
	k = f3
	l = pe + 2113
	goto a
dR:
	ph = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pi = m.G5
	if ph != pi {
		goto bj
	}
	f5 = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[0])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[9])))
	pk = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, pj, d7, pk)
	a = m.M
	if bX == 0 {
		goto dT
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < f6 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = f6 + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	au = bX
	goto bn
dS:
	f4 = m.G1
	pf = m.G10
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	m.Env.PyErr_SetString(m, pg, f4+78268)
	a = m.M
	g = l0
	h = l1
	i = b
	j = f2
	k = f3
	l = f4 + 2113
	goto a
dT:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto bp
	}
	pl = m.G11
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	pn = m.Env.PyErr_GivenExceptionMatches(m, f7, pm)
	a = m.M
	if pn != 0 {
		goto dV
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f8
	po = m.G1
	g = l0
	h = l1
	i = b
	j = f8
	k = 196
	l = po + 2113
	goto a
bp:
	d8 = Fn8199(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d8
	pp = m.G1
	if d8 != 0 {
		au = d8
		goto bn
	}
	g = l0
	h = l1
	i = b
	j = 0
	k = 196
	l = pp + 2113
	goto a
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dQ:
	gd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(gd < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
		dn = l0
		do = l1
		cg = b
		dp = c
		dq = L
		dr = L
		goto r
	}
	ge = gd + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ge
	di = l0
	dj = l1
	eZ = l2
	cf = b
	dk = c
	e0 = ge
	dl = L
	dm = L
	goto a4
dM:
	cL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gk {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gk + 1
dW:
	gl = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gl {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gl + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
	gm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gm {
		goto bq
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gn
	if gn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bq:
	bF = ee
	bY = cL
	gp = 1
	gq = b + 96
	goto dN
dO:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ef
	gx = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gx {
		goto br
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = gy
	if gy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto bj
dC:
	gA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gA + 1
dY:
	ej = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	gB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < gB {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = gB + 1
dZ:
	pI = m.Env.PyException_GetTraceback(m, aT)
	a = m.M
	aU = aT
	bG = pI
	goto dD
m:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cQ == 0 {
		goto al
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < g7 {
		goto al
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = g8
	if g8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
al:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cR == aw {
		goto am
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
am:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	pU = m.G48
	cS = 199
	if hc == hb {
		aY = aw
		aZ = cS
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(pU)))
	if aW == ax {
		goto an
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(pV)+84))
	if hd&67108864 == 0 {
		goto d0
	}
	pW = Fn8295(m, aW, ax)
	a = m.M
	er = pW
bs:
	if er == 0 {
		aY = aw
		aZ = cS
		goto g
	}
an:
	cT = m.G1
	Fn8197(m, cT+92080, 199, cT+2113)
	a = m.M
	Fn8289(m, l1, b+144, b+128, b+140)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[0])))
	es = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[10])))
	p5 = *(*int32)(unsafe.Add(a, uint32(es)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, p4, es, p5)
	a = m.M
	if b1 == 0 {
		goto d1
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hi {
		ah = b1
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hi + 1
	ah = b1
bt:
	p9 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qa = m.G43
	if p9 == qa {
		goto d2
	}
	ay = 0
	aX = ah
	cU = -2147483648
	cV = bZ
ao:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	hq = Fn8195(m, aX, cV, cU)
	a = m.M
	if ay == hp {
		goto ap
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hr {
		goto ap
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hs
	if hs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ap:
	ht = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ht {
		goto bu
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hu
	if hu != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bu:
	cW = 0
	if hq == cW {
		eE = cW
		goto aq
	}
	qb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	Fn8179(m, qb)
	a = m.M
	ev = 202
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[6])))
	az = Fn8189(m, qd)
	a = m.M
	if az == 0 {
		aY = cW
		aZ = ev
		goto g
	}
	qe = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[11])))
	qf = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if hw == 0 {
		goto d3
	}
	qg = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, az, hv)
	a = m.M
	ai = qg
d4:
	if ai == 0 {
		aj = cW
		ak = ev
		al = az
		goto n
	}
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hx {
		goto bv
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hy
	if hy != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bv:
	qi = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	qj = m.G43
	if qi == qj {
		goto d5
	}
	hD = -2147483647
	ey = 0
	b4 = ai
	hE = bZ
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	qk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = qk
	cX = Fn8195(m, b4, hE, hD)
	a = m.M
	Fn8179(m, ey)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hF {
		goto bw
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hG
	if hG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bw:
	ez = 0
	if cX != 0 {
		goto d7
	}
	aj = 0
	ak = ev
	al = ez
n:
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = aU
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c0 == 0 {
		goto ar
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < h0 {
		goto ar
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = h1
	if h1 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ar:
	if c2 == 0 {
		goto as
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < h2 {
		goto as
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = h3
	if h3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
as:
	qB = m.G1
	c3 = 0
	if c1 != 0 {
		goto d8
	}
	G = l0
	I = l1
	z = c3
	o = b
	A = aj
	J = ak
	K = qB + 2113
	B = al
	goto b
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < g5 {
		goto m
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = g6
	if g6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto m
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto m
dE:
	gF = m.Env.PyErr_Occurred(m)
	a = m.M
	if gF == 0 {
		goto d9
	}
	pL = m.G11
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.Env.PyErr_GivenExceptionMatches(m, gF, pM)
	a = m.M
	if pN == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d9:
	gG = Fn8199(m, ek)
	a = m.M
	if gG == 0 {
		goto bx
	}
	U = gG
	goto bk
dF:
	pR = m.Env.PyObject_GetAttr(m, U, gH)
	a = m.M
	X = pR
	goto dG
dI:
	bH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gL + 1
ea:
	gM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gM + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	el = 1
	em = b + 96
	gN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gN {
		av = bH
		aV = bI
		cM = em
		cN = el
		goto ag
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gO
	if gO != 0 {
		av = bH
		aV = bI
		cM = em
		cN = el
		goto ag
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	av = bH
	aV = bI
	cM = em
	cN = el
	goto ag
dJ:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cP == 0 {
		goto at
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto m
g:
	aj = aY
	ak = aZ
	al = 0
	goto n
d0:
	pX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+84))
	if -1 < pY {
		goto u
	}
	if -1 < hd {
		goto u
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if pZ&1073741824 == 0 {
		goto u
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if p0&64 == 0 {
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if eo == 0 {
		goto ec
	}
	he = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if he < 1 {
		aY = aw
		aZ = cS
		goto g
	}
	ep = eo + 16
	hf = he
ed:
	p1 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if p1 == ax {
		goto an
	}
	hg = hf + -1
	if hg == 0 {
		aY = aw
		aZ = cS
		goto g
	}
	ep = ep + 4
	hf = hg
	goto ed
u:
	p3 = m.Env.PyErr_GivenExceptionMatches(m, aW, ax)
	a = m.M
	er = p3
	goto bs
ec:
	eq = aW
ee:
	if eq == 0 {
		goto ef
	}
	hh = *(*int32)(unsafe.Add(a, uint32(eq)+128))
	if hh != ax {
		eq = hh
		goto ee
	}
	goto an
ef:
	p2 = m.G14
	er = base.B2i32(ax == p2)
	goto bs
aq:
	aY = eE
	aZ = 201
	goto g
d1:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto eg
	}
	p6 = m.G11
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = m.Env.PyErr_GivenExceptionMatches(m, hj, p7)
	a = m.M
	if p8 == 0 {
		eE = aw
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	hk = Fn8199(m, es)
	a = m.M
	if hk == 0 {
		eE = aw
		goto aq
	}
	ah = hk
	goto bt
d2:
	b2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hl {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hl + 1
eh:
	hm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hm {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = hm + 1
ei:
	et = 1
	eu = b + 96
	hn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hn {
		ay = b3
		aX = b2
		cU = et
		cV = eu
		goto ao
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ho
	if ho != 0 {
		ay = b3
		aX = b2
		cU = et
		cV = eu
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ay = b3
	aX = b2
	cU = et
	cV = eu
	goto ao
d3:
	qh = m.Env.PyObject_GetAttr(m, az, hv)
	a = m.M
	ai = qh
	goto d4
d5:
	ew = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < hz {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = hz + 1
ej:
	hA = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hA {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = hA + 1
ek:
	hB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hB {
		goto by
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hC
	if hC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	hD = 2
	ey = ex
	b4 = ew
	hE = b + 96
	goto d6
d7:
	hH = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hH {
		goto bz
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hI
	if hI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bz:
	cY = 203
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[12])))
	aA = Fn8189(m, qm)
	a = m.M
	if aA == 0 {
		aj = 0
		ak = cY
		al = ez
		goto n
	}
	qn = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[13])))
	qo = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if hK == 0 {
		goto el
	}
	qp = m.T0[hK].(func(*base.Module, int32, int32) int32)(m, aA, hJ)
	a = m.M
	Y = qp
em:
	if Y == 0 {
		aj = aA
		ak = cY
		al = ez
		goto n
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hL {
		goto bA
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hM
	if hM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bA:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[14])))
	b5 = Fn8189(m, qs)
	a = m.M
	if b5 != 0 {
		goto en
	}
	aj = 0
	ak = cY
	al = Y
	goto n
el:
	qq = m.Env.PyObject_GetAttr(m, aA, hJ)
	a = m.M
	Y = qq
	goto em
en:
	qt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qu = m.G43
	if qt == qu {
		goto eo
	}
	eC = 0
	hR = -2147483646
	b6 = Y
	hS = bZ
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eC
	qv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	cZ = Fn8195(m, b6, hS, hR)
	a = m.M
	Fn8179(m, eC)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hT {
		goto bB
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hU
	if hU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bB:
	hV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hV {
		goto bC
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hW
	if hW != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bC:
	if cZ != 0 {
		goto eq
	}
	aY = 0
	aZ = cY
	goto g
eo:
	eA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hN {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = hN + 1
er:
	hO = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hO {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = hO + 1
es:
	hP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hP {
		goto bD
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hQ
	if hQ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bD:
	eC = eB
	hR = 3
	b6 = eA
	hS = b + 96
	goto ep
eq:
	hX = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hX {
		goto bE
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hY
	if hY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bE:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8179(m, qw)
	a = m.M
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eD
	qx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8179(m, qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eD
	qy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8179(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	qz = *(*int32)(unsafe.Add(a, uint32(b)+136))
	qA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8287(m, l1, qz, aU, qA)
	a = m.M
	goto t
d8:
	qC = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if !(h4 <= 1073741823) {
		G = l0
		I = l1
		z = c3
		o = b
		A = aj
		J = ak
		K = qC + 2113
		B = al
		goto b
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = h5
	qD = m.G1
	if h5 != 0 {
		G = l0
		I = l1
		z = c3
		o = b
		A = aj
		J = ak
		K = qD + 2113
		B = al
		goto b
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	qE = m.G1
	G = l0
	I = l1
	z = c3
	o = b
	A = aj
	J = ak
	K = qE + 2113
	B = al
	goto b
dK:
	eF = m.T0[h9].(func(*base.Module, int32, int32, int32) int32)(m, a0, h6, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eF
	qH = m.G1
	if eF != 0 {
		id = eF
		goto bf
	}
	ib = qH + 2113
	goto bi
dt:
	c4 = m.T0[ik].(func(*base.Module, int32, int32, int32) int32)(m, a1, ig, ih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c4
	if c4 == 0 {
		goto l
	}
	qM = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	im = qM
	a2 = c4
	goto dv
dw:
	c5 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	in = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < in {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = in + 1
et:
	io = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < io {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = io + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c6
	ip = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ip {
		goto bF
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iq
	if iq != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bF:
	bJ = c5
	b7 = c6
	ir = b + 96
	is = 1
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = id
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c7 == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iD = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iD {
		goto au
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = iE
	if iE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aS = b
	goto d
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = iI + 1
ev:
	eJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < iJ {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = iJ + 1
ew:
	qQ = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	iK = qR
	Z = eJ
	aa = aB
	V = qQ
	goto dk
dn:
	iM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iM {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = iM + 1
ex:
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iN {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iN + 1
ey:
	qT = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	a4 = a3
	a5 = eM
	a6 = qT
	goto do
dp:
	q0 = Fn8321(m, a7)
	a = m.M
	c9 = q0
	goto bd
dq:
	qZ = Fn8320(m, a7)
	a = m.M
	c9 = qZ
	goto bd
o:
	if Z == 0 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i5 {
		goto av
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = i6
	if i6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
av:
	if aa == 0 {
		goto aw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i7 {
		goto aw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i8
	if i8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i9
	if V == i9 {
		goto ax
	}
	ja = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ja {
		goto ax
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jb
	if jb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto k
ds:
	eN = m.G1
	Fn8197(m, eN+92080, 207, eN+2113)
	a = m.M
	Fn8289(m, l1, b+140, b+144, b+128)
	a = m.M
	iX = 209
	q5 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[15])))
	aC = Fn8189(m, q5)
	a = m.M
	if aC == 0 {
		eS = iX
		goto ae
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	q7 = m.G43
	if q6 == q7 {
		goto ez
	}
	a8 = aC
	da = -2147483648
	cb = 0
	db = b + 100
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	i2 = Fn8195(m, a8, db, da)
	a = m.M
	Fn8179(m, cb)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < i3 {
		goto bG
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = i4
	if i4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bG:
	if i2 == 0 {
		eS = iX
		goto ae
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i2
	Fn8179(m, q8)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8179(m, q9)
	a = m.M
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eQ
	ra = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn8179(m, ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eQ
	rb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8179(m, rb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eQ
	Fn8287(m, l1, a5, a4, a6)
	a = m.M
	goto o
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c9
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iQ
	if a5 == iQ {
		goto az
	}
	iR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iR {
		goto az
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iS
	if iS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
az:
	if a4 == 0 {
		goto aA
	}
	iT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iT {
		goto aA
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iU
	if iU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	if a6 == 0 {
		goto o
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iV {
		goto o
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iW
	if iW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto o
ez:
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iY {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iY + 1
eA:
	iZ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iZ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = iZ + 1
eB:
	eO = 1
	eP = b + 96
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i0 {
		a8 = b9
		da = eO
		cb = ca
		db = eP
		goto ay
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i1
	if i1 != 0 {
		a8 = b9
		da = eO
		cb = ca
		db = eP
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	a8 = b9
	da = eO
	cb = ca
	db = eP
	goto ay
df:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jn
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jn
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aS = b
	goto d
dd:
	rn = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	eX = rn
	goto de
db:
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jM
	rr = m.G1
	if jM != 0 {
		g = l0
		h = l1
		i = b
		j = de
		k = df
		l = rr + 2113
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	rs = m.G1
	g = l0
	h = l1
	i = b
	j = de
	k = df
	l = rs + 2113
	goto a
c8:
	rw = m.G1
	rx = m.Env.Py_EnterRecursiveCall(m, rw+19374)
	a = m.M
	if rx != 0 {
		goto bH
	}
	jP = m.T0[jO].(func(*base.Module, int32, int32, int32) int32)(m, bc, jN, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jP != 0 {
		aF = jP
		goto a5
	}
	ry = m.Env.PyErr_Occurred(m)
	a = m.M
	if ry != 0 {
		goto bH
	}
	rz = m.G1
	rA = m.G12
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	m.Env.PyErr_SetString(m, rB, rz+55649)
	a = m.M
bH:
	aF = 0
	goto a5
c9:
	jU = Fn8319(m, l0, aF, b+148)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jV {
		goto bI
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jW
	if jW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bI:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jX
	rD = m.G1
	if jU == 1 {
		goto eC
	}
	if jU != 0 {
		g = l0
		h = l1
		i = b
		j = jX
		k = jT
		l = rD + 2113
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	rE = *(*int32)(unsafe.Add(a, uint32(j0)))
	di = l0
	dj = l1
	eZ = j0
	cf = b
	dk = c
	e0 = rE
	dl = L
	dm = L
	goto a4
eC:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dh == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jY {
		goto aB
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jZ
	if jZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aS = b
	goto d
c6:
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 == 0 {
		goto bJ
	}
	rH = m.G11
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_GivenExceptionMatches(m, j6, rI)
	a = m.M
	if rJ != 0 {
		goto eD
	}
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = j7
	kd = E
	ke = j7
	kf = f
	kg = F
	kh = ao
	ki = ap
	goto a1
bJ:
	e2 = Fn8199(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = e2
	if e2 != 0 {
		bd = e2
		goto a0
	}
	j8 = E
	j9 = f
	ka = F
	kb = ao
	kc = ap
	goto a2
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
c3:
	rN = m.Env.PyObject_GetAttr(m, bd, kj)
	a = m.M
	W = rN
	goto c4
c5:
	kl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kl {
		goto bK
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = km
	if km != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if dt == 0 {
		kn = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+48)) = kn + 40123
		rO = m.G27
		rP = *(*int32)(unsafe.Add(a, uint32(rO)))
		rQ = m.Env.PyErr_Format(m, rP, kn+11168, f+48)
		a = m.M
		aL = E
		ae = W
		n = f
		aM = F
		bm = ao
		bn = ap
		bo = 213
		goto f
	}
	rR = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[16])))
	rS = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if kp == 0 {
		goto eE
	}
	rT = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, dt, ko)
	a = m.M
	du = rT
eF:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = du
	if du != 0 {
		goto eG
	}
	aL = E
	ae = W
	n = f
	aM = F
	bm = ao
	bn = ap
	bo = 213
	goto f
eE:
	rU = m.Env.PyObject_GetAttr(m, dt, ko)
	a = m.M
	du = rU
	goto eF
eG:
	rV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rW = m.G43
	if rV == rW {
		goto eH
	}
	bM = W
	ku = f + 96 | 4
	kv = 0
	kw = -2147483645
eI:
	rX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = rX
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = du
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = kv
	rY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = rZ
	r0 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[17])))
	if be == 0 {
		aL = E
		ae = bM
		n = f
		aM = F
		bm = ao
		bn = ap
		bo = ds
		goto f
	}
	kx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kx {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = kx + 1
eJ:
	r1 = m.Env.PyObject_Vectorcall(m, bM, ku, kw, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = r1
	dw = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if dw == 0 {
		goto aC
	}
	ky = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ky {
		goto aC
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = kz
	if kz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+128))
	kA = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kA {
		goto bL
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = kB
	if kB != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kC {
		goto bM
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kD
	if kD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bM:
	kE = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kE {
		goto bN
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kF
	if kF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bN:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+140))
	if ci != 0 {
		goto eK
	}
	aL = E
	ae = 0
	n = f
	aM = F
	bm = ao
	bn = ap
	bo = ds
	goto f
eH:
	dv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = dv
	e3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < kq {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = kq + 1
eL:
	kr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kr {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kr + 1
eM:
	ks = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ks {
		goto bO
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kt
	if kt != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bO:
	bM = e3
	ku = f + 96
	kv = dv
	kw = 4
	goto eI
eK:
	kG = Fn8319(m, E, ci, f+148)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kH {
		goto bP
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kI
	if kI != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bP:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = kJ
	if kG == 1 {
		goto eN
	}
	if kG != 0 {
		aL = E
		ae = kJ
		n = f
		aM = F
		bm = ao
		bn = ap
		bo = ds
		goto f
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(f)+148))
	bN = E
	bO = j2
	e5 = r2
	y = f
	dy = F
	goto U
eN:
	dx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if dx == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kK {
		goto aD
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kL
	if kL != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = 4
	aS = f
	goto d
cX:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto bQ
	}
	r5 = m.G11
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)))
	r7 = m.Env.PyErr_GivenExceptionMatches(m, kO, r6)
	a = m.M
	if r7 != 0 {
		goto eO
	}
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = kP
	r8 = m.G1
	g = bN
	h = bO
	i = y
	j = kP
	k = 220
	l = r8 + 2113
	goto a
bQ:
	e8 = Fn8199(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = e8
	r9 = m.G1
	if e8 != 0 {
		aG = e8
		goto cZ
	}
	g = bN
	h = bO
	i = y
	j = 0
	k = 220
	l = r9 + 2113
	goto a
eO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
c0:
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < kQ {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = kQ + 1
eP:
	kR = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kR {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kR + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = dz
	kS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kS {
		goto bR
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kT
	if kT != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bR:
	ck = dz
	kU = 1
	kV = y + 96
	bP = e9
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(dy)+24)) = kX
	p = bN
	v = bO
	e = y
	ac = dy
	fa = e5
	goto aW
cT:
	sh = m.G1
	k4 = 0
	k5 = m.Env.PyObject_IsTrue(m, cl)
	a = m.M
	if k4 <= k5 {
		k6 = k5
		goto cU
	}
	g = p
	h = v
	i = e
	j = k4
	k = 221
	l = sh + 2113
	goto a
aE:
	sY = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[2])))
	sZ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(sZ)+72))
	if lJ == 0 {
		goto eR
	}
	s0 = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, aq, lI)
	a = m.M
	ad = s0
eS:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ad
	s2 = m.G1
	cu = 225
	if ad != 0 {
		goto eT
	}
	lK = 0
	G = p
	I = v
	z = aq
	o = e
	A = lK
	J = cu
	K = s2 + 2113
	B = lK
	goto b
bS:
	g = p
	h = v
	i = e
	j = 0
	k = 225
	l = lH
	goto a
aY:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = lq
	dA = 227
	lr = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[1])))
	aJ = Fn8189(m, sG)
	a = m.M
	if aJ != 0 {
		goto eU
	}
	g = p
	h = v
	i = e
	j = lq
	k = dA
	l = lr + 2113
	goto a
cV:
	sk = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[18])))
	sl = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(sl)+72))
	if k8 == 0 {
		goto eV
	}
	sm = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, aH, k7)
	a = m.M
	bf = sm
eW:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bf
	so = m.G1
	if bf != 0 {
		goto eX
	}
	G = p
	I = v
	z = 0
	o = e
	A = aH
	J = cn
	K = so + 2113
	B = cm
	goto b
eV:
	sn = m.Env.PyObject_GetAttr(m, aH, k7)
	a = m.M
	bf = sn
	goto eW
eX:
	k9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < k9 {
		goto bT
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = la
	if la != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bT:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	aI = Fn8322(m, sq, bf)
	a = m.M
	if aI == 0 {
		mo = sp + 2113
		goto cW
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lb {
		goto bU
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lc
	if lc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bU:
	ld = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[0])))
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[19])))
	ss = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, sr, fb, ss)
	a = m.M
	if co == 0 {
		goto eY
	}
	le = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < le {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = le + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = co
	cp = co
e0:
	sy = m.G1
	lg = 0
	lh = Fn8323(m, aI, cp)
	a = m.M
	if lg <= lh {
		goto e1
	}
	G = p
	I = v
	z = 0
	o = e
	A = aI
	J = cn
	K = sy + 2113
	B = lg
	goto b
eY:
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == 0 {
		goto bV
	}
	st = m.G11
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_GivenExceptionMatches(m, lf, su)
	a = m.M
	if sv != 0 {
		goto e2
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = fc
	sw = m.G1
	G = p
	I = v
	z = fc
	o = e
	A = aI
	J = cn
	K = sw + 2113
	B = fc
	goto b
bV:
	fd = Fn8199(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = fd
	sx = m.G1
	if fd != 0 {
		cp = fd
		goto e0
	}
	G = p
	I = v
	z = 0
	o = e
	A = aI
	J = cn
	K = sx + 2113
	B = cm
	goto b
e2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
e1:
	li = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < li {
		goto bW
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lj
	if lj != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bW:
	lk = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lk {
		goto bX
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ll
	if ll != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = 0
	if lh != 0 {
		goto aY
	}
	lm = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[0])))
	fe = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[3])))
	sA = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, sz, fe, sA)
	a = m.M
	if cq == 0 {
		goto e3
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ln {
		aq = cq
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = ln + 1
	aq = cq
	goto aE
e3:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto bY
	}
	sB = m.G1
	sC = m.G11
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, lo, sD)
	a = m.M
	if sE != 0 {
		goto e4
	}
	lH = sB + 2113
	goto bS
bY:
	sF = m.G1
	lp = Fn8199(m, fe)
	a = m.M
	if lp != 0 {
		aq = lp
		goto aE
	}
	lH = sF + 2113
	goto bS
e4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
eU:
	sH = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sI = m.G43
	if sH == sI {
		goto e5
	}
	bg = aJ
	dB = -2147483648
	ct = 0
	dC = k3
aF:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = lw
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ct
	bh = Fn8195(m, bg, dC, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bh
	Fn8179(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lx {
		goto bZ
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ly
	if ly != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bZ:
	sJ = m.G1
	lz = 0
	if bh != 0 {
		goto e6
	}
	g = p
	h = v
	i = e
	j = lz
	k = dA
	l = sJ + 2113
	goto a
e5:
	cr = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ls {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ls + 1
e7:
	lt = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lt {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = lt + 1
e8:
	ff = 1
	fg = e + 96
	lu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lu {
		bg = cr
		dB = ff
		ct = cs
		dC = fg
		goto aF
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lv
	if lv != 0 {
		bg = cr
		dB = ff
		ct = cs
		dC = fg
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	bg = cr
	dB = ff
	ct = cs
	dC = fg
	goto aF
e6:
	dD = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if dD == 0 {
		fh = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = fh + 40123
		sK = m.G27
		sL = *(*int32)(unsafe.Add(a, uint32(sK)))
		sM = m.Env.PyErr_Format(m, sL, fh+11168, e+64)
		a = m.M
		g = p
		h = v
		i = e
		j = lz
		k = dA
		l = fh + 2113
		goto a
	}
	sN = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[18])))
	sO = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(sO)+76))
	if lB == 0 {
		goto e9
	}
	sP = m.T0[lB].(func(*base.Module, int32, int32, int32) int32)(m, dD, lA, bh)
	a = m.M
	lC = sP
fa:
	sR = m.G1
	lD = 0
	if lD <= lC {
		goto fb
	}
	g = p
	h = v
	i = e
	j = lD
	k = dA
	l = sR + 2113
	goto a
e9:
	sQ = m.Env.PyObject_SetAttr(m, dD, lA, bh)
	a = m.M
	lC = sQ
	goto fa
fb:
	lE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lE {
		goto b0
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lF
	if lF != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
b0:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = fi
	lG = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if lG == 0 {
		fj = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+80)) = fj + 40123
		sS = m.G27
		sT = *(*int32)(unsafe.Add(a, uint32(sS)))
		sU = m.Env.PyErr_Format(m, sT, fj+11168, e+80)
		a = m.M
		g = p
		h = v
		i = e
		j = fi
		k = 228
		l = fj + 2113
		goto a
	}
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	sX = Fn8324(m, sW, lG)
	a = m.M
	if sX == -1 {
		g = p
		h = v
		i = e
		j = fi
		k = 228
		l = sV + 2113
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = fa
	d6 = p
	fZ = e
	goto w
eR:
	s1 = m.Env.PyObject_GetAttr(m, aq, lI)
	a = m.M
	ad = s1
	goto eS
eT:
	lL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lL {
		goto b1
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lM
	if lM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b1:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bi
	lN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lN {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = lN + 1
fc:
	lO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = lO
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bi
	aK = m.Env.PyObject_VectorcallMethod(m, s4, e+96, int32(-2147483647), lO)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lP {
		goto b2
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lQ
	if lQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
b2:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = fk
	s5 = m.G1
	if aK == 0 {
		g = p
		h = v
		i = e
		j = fk
		k = cu
		l = s5 + 2113
		goto a
	}
	s6 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[21])))
	s7 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if lS == 0 {
		goto fd
	}
	s8 = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, aK, lR)
	a = m.M
	bj = s8
fe:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = bj
	ta = m.G1
	if bj != 0 {
		goto ff
	}
	G = p
	I = v
	z = aK
	o = e
	A = fk
	J = cu
	K = ta + 2113
	B = 0
	goto b
fd:
	s9 = m.Env.PyObject_GetAttr(m, aK, lR)
	a = m.M
	bj = s9
	goto fe
ff:
	lT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lT {
		goto b3
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lU
	if lU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
b3:
	tb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	tc = m.G43
	if tb == tc {
		goto fg
	}
	bk = 0
	lZ = -2147483647
	cv = ad
	l3 = k3
fh:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = bj
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = bk
	td = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = td
	te = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[17])))
	if bl == 0 {
		mf = bk
		goto fi
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < l4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = l4 + 1
fj:
	l5 = m.Env.PyObject_Vectorcall(m, cv, l3, lZ, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = l5
	if bk == 0 {
		goto aG
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < l6 {
		goto aG
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = l7
	if l7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aG:
	l8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < l8 {
		goto b4
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = l9
	if l9 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 0
	ma = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ma {
		goto b5
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mb
	if mb != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b5:
	mc = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mc {
		goto b6
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = md
	if md != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
b6:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = me
	if l5 != 0 {
		goto fk
	}
	mf = me
fi:
	tf = m.G1
	g = p
	h = v
	i = e
	j = mf
	k = cu
	l = tf + 2113
	goto a
fg:
	dE = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = lV + 1
fl:
	lW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < lW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = lW + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = dE
	lX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lX {
		goto b7
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lY
	if lY != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b7:
	bk = fl
	lZ = 2
	cv = dE
	l3 = e + 96
	goto fh
fk:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+128))
	mg = Fn8319(m, p, dF, e+148)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mh {
		goto b8
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = mi
	if mi != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
b8:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = mj
	tg = m.G1
	if mg == 1 {
		goto fn
	}
	if mg != 0 {
		g = p
		h = v
		i = e
		j = mj
		k = cu
		l = tg + 2113
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+148))
	mm = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < mm {
		goto b9
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = mn
	if mn != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 0
	goto cS
fn:
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = fa
	dG = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if dG == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mk {
		goto aH
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ml
	if ml != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = 6
	aS = e
	goto d
cN:
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mE {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mE + 1
fo:
	cw = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if cw != 0 {
		goto fp
	}
	fp = 0
ca:
	fq = fo
	fr = ar
	fs = fp
	goto cO
fp:
	mF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mF {
		fp = cw
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = mF + 1
	fp = cw
	goto ca
cP:
	mJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mJ == 0 {
		goto fq
	}
	tk = m.G11
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	tm = m.Env.PyErr_GivenExceptionMatches(m, mJ, tl)
	a = m.M
	if tm == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fq:
	mK = Fn8199(m, ft)
	a = m.M
	if mK == 0 {
		goto M
	}
	as = mK
	goto aU
cQ:
	fu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < mL {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = mL + 1
fr:
	mM = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mM {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = mM + 1
fs:
	mN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mN {
		goto cb
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = mO
	if mO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cb:
	bQ = fv
	cy = fu
	mP = 1
	mQ = n + 96
	goto cR
ft:
	bx = q
	by = r
	bz = d
	bA = 0
	bB = dN
	bC = s
	bD = t
	bE = u
	goto e
cI:
	*(*int32)(unsafe.Add(a, uint32(m3))) = 0
	fy = 1
	goto aR
aI:
	goto ft
aJ:
	fy = 0
	m3 = d + 148
	goto aR
v:
	n3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = n3
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = cF
	aR = Fn8195(m, bw, dT, dS)
	a = m.M
	Fn8179(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < n4 {
		goto cc
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = n5
	if n5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cc:
	n6 = 0
	if aR != 0 {
		goto fu
	}
	N = q
	H = r
	O = n6
	x = d
	P = 0
	Q = dM
	C = s
	R = t
	D = u
	goto c
fv:
	cD = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < nZ {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = nZ + 1
fw:
	n0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < n0 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = n0 + 1
fx:
	fF = 1
	fG = d + 96
	n1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < n1 {
		bw = cD
		dS = fF
		cF = cE
		dT = fG
		goto v
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = n2
	if n2 != 0 {
		bw = cD
		dS = fF
		cF = cE
		dT = fG
		goto v
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	bw = cD
	dS = fF
	cF = cE
	dT = fG
	goto v
fy:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = nn
	no = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[0])))
	fB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[3])))
	tL = *(*int32)(unsafe.Add(a, uint32(fB)+12))
	cB = m.Env.X_PyDict_GetItem_KnownHash(m, tK, fB, tL)
	a = m.M
	if cB == nn {
		goto fz
	}
	np = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < np {
		at = cB
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = np + 1
	at = cB
cd:
	tP = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[2])))
	tQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if nt == 0 {
		goto fA
	}
	tR = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, at, ns)
	a = m.M
	af = tR
fB:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = af
	dN = 225
	if af != 0 {
		goto fC
	}
	N = q
	H = r
	O = at
	x = d
	P = 0
	Q = dN
	C = s
	R = t
	D = u
	goto c
fD:
	N = q
	H = r
	O = bp
	x = d
	P = 0
	Q = bR
	C = s
	R = t
	D = u
	goto c
aT:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = fA
	dM = 227
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	aO = Fn8189(m, tH)
	a = m.M
	if aO == fA {
		bx = q
		by = r
		bz = d
		bA = fA
		bB = dM
		bC = s
		bD = t
		bE = u
		goto e
	}
	tI = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	tJ = m.G43
	if tI == tJ {
		goto fv
	}
	bw = aO
	dS = -2147483648
	cF = 0
	dT = m0
	goto v
cL:
	tw = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[18])))
	tx = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(tx)+72))
	if m8 == 0 {
		goto fE
	}
	ty = m.T0[m8].(func(*base.Module, int32, int32) int32)(m, aN, m7)
	a = m.M
	bq = ty
fF:
	if bq != 0 {
		goto fG
	}
	N = q
	H = r
	O = bp
	x = d
	P = 0
	Q = bR
	C = s
	R = t
	D = u
	goto c
fH:
	bx = q
	by = r
	bz = d
	bA = m4
	bB = 221
	bC = s
	bD = t
	bE = u
	goto e
cJ:
	m4 = 0
	m5 = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	if m5 < m4 {
		goto fH
	}
	m6 = m5
	goto cK
fE:
	tz = m.Env.PyObject_GetAttr(m, aN, m7)
	a = m.M
	bq = tz
	goto fF
fG:
	m9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < m9 {
		goto ce
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = na
	if na != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ce:
	tA = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bS = Fn8322(m, tA, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bS
	if bS == 0 {
		N = q
		H = r
		O = bp
		x = d
		P = bq
		Q = bR
		C = s
		R = t
		D = u
		goto c
	}
	nb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nb {
		goto cf
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nc
	if nc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cf:
	nd = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[0])))
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[19])))
	tC = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, tB, fz, tC)
	a = m.M
	if cA == 0 {
		goto fI
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ne {
		br = cA
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ne + 1
	br = cA
cg:
	nh = 0
	ni = Fn8323(m, bS, br)
	a = m.M
	if ni < nh {
		N = q
		H = r
		O = nh
		x = d
		P = br
		Q = bR
		C = s
		R = t
		D = u
		goto c
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nj {
		goto ch
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nk
	if nk != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nl {
		goto ci
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nm
	if nm != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ci:
	if ni == 0 {
		goto fy
	}
	goto aT
fI:
	nf = m.Env.PyErr_Occurred(m)
	a = m.M
	if nf == 0 {
		goto cj
	}
	tD = m.G11
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_GivenExceptionMatches(m, nf, tE)
	a = m.M
	if tF != 0 {
		goto fJ
	}
	N = q
	H = r
	O = bp
	x = d
	P = 0
	Q = bR
	C = s
	R = t
	D = u
	goto c
cj:
	ng = Fn8199(m, fz)
	a = m.M
	if ng == 0 {
		goto fD
	}
	br = ng
	goto cg
fJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
fz:
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq == 0 {
		goto fK
	}
	tM = m.G11
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, nq, tN)
	a = m.M
	if tO == 0 {
		fH = q
		fI = r
		fJ = d
		fK = s
		fL = t
		fM = u
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fK:
	nr = Fn8199(m, fB)
	a = m.M
	if nr == 0 {
		fH = q
		fI = r
		fJ = d
		fK = s
		fL = t
		fM = u
		goto N
	}
	at = nr
	goto cd
fA:
	tS = m.Env.PyObject_GetAttr(m, at, ns)
	a = m.M
	af = tS
	goto fB
fC:
	nu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nu {
		goto ck
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nv
	if nv != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ck:
	bs = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bs
	nw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nw {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = nw + 1
fL:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = dO
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = bs
	aP = m.Env.PyObject_VectorcallMethod(m, tU, d+96, int32(-2147483647), dO)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nx {
		goto cl
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ny
	if ny != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cl:
	nz = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = nz
	if aP == nz {
		bx = q
		by = r
		bz = d
		bA = dO
		bB = dN
		bC = s
		bD = t
		bE = u
		goto e
	}
	tV = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[21])))
	tW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if nB == 0 {
		goto fM
	}
	tX = m.T0[nB].(func(*base.Module, int32, int32) int32)(m, aP, nA)
	a = m.M
	bt = tX
fN:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = bt
	if bt == 0 {
		N = q
		H = r
		O = aP
		x = d
		P = dO
		Q = dN
		C = s
		R = t
		D = u
		goto c
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nC {
		goto cm
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nD
	if nD != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cm:
	tZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t0 = m.G43
	if tZ == t0 {
		goto fO
	}
	dP = -2147483647
	aQ = 0
	bu = af
	dQ = mZ
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aQ
	t1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = t1
	t2 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[17])))
	if bv == 0 {
		goto aI
	}
	nI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nI {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = nI + 1
fP:
	cC = m.Env.PyObject_Vectorcall(m, bu, dQ, dP, bv)
	a = m.M
	if aQ == 0 {
		goto aL
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nJ {
		goto aL
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nK
	if nK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	nL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nL {
		goto cn
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nM
	if nM != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 0
	nN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nN {
		goto co
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nO
	if nO != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
co:
	nP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nP {
		goto cp
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nQ
	if nQ != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cp:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = nR
	if cC == nR {
		goto aI
	}
	nS = Fn8319(m, q, cC, d+148)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < nT {
		goto cq
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nU
	if nU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cq:
	if nS == 1 {
		goto fQ
	}
	if nS != 0 {
		goto aI
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d)+148))
	nV = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < nV {
		goto aJ
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = nW
	if nW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	goto aJ
fM:
	tY = m.Env.PyObject_GetAttr(m, aP, nA)
	a = m.M
	bt = tY
	goto fN
fO:
	bT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nE {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = nE + 1
fR:
	nF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nF {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = nF + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bU
	fC = 2
	fD = d + 96
	nG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nG {
		dP = fC
		aQ = bT
		bu = bU
		dQ = fD
		goto aK
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nH
	if nH != 0 {
		dP = fC
		aQ = bT
		bu = bU
		dQ = fD
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	dP = fC
	aQ = bT
	bu = bU
	dQ = fD
	goto aK
fQ:
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = u
	t3 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = t3
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = s
	t4 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = t5
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = fx
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = fw
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = m2
	dR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dR == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	nX = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nX {
		goto aM
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nY
	if nY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 5
	aS = d
	goto d
fu:
	dU = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if dU == 0 {
		n7 = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = n7 + 40123
		t6 = m.G27
		t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
		t8 = m.Env.PyErr_Format(m, t7, n7+11168, d+16)
		a = m.M
		N = q
		H = r
		O = n6
		x = d
		P = aR
		Q = dM
		C = s
		R = t
		D = u
		goto c
	}
	t9 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[18])))
	ua = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(ua)+76))
	if n9 == 0 {
		goto fT
	}
	ub = m.T0[n9].(func(*base.Module, int32, int32, int32) int32)(m, dU, n8, aR)
	a = m.M
	oa = ub
fU:
	ob = 0
	if oa < ob {
		N = q
		H = r
		O = ob
		x = d
		P = aR
		Q = dM
		C = s
		R = t
		D = u
		goto c
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < oc {
		goto cr
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = od
	if od != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cr:
	oe = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if oe != 0 {
		goto fV
	}
	of = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = of + 40123
	ud = m.G27
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_Format(m, ue, of+11168, d+32)
	a = m.M
fW:
	bx = q
	by = r
	bz = d
	bA = 0
	bB = 228
	bC = s
	bD = t
	bE = u
	goto e
fT:
	uc = m.Env.PyObject_SetAttr(m, dU, n8, aR)
	a = m.M
	oa = uc
	goto fU
fX:
	Fn8287(m, r, s, t, u)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(d)+132))
	uj = *(*int32)(unsafe.Add(a, uint32(d)+124))
	uk = *(*int32)(unsafe.Add(a, uint32(d)+136))
	Fn8225(m, r, ui, uj, uk)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = dV
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = dV
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = dV
	g = q
	h = r
	i = d
	j = dV
	k = fx
	l = fw
	goto a
fV:
	ug = *(*int32)(unsafe.Add(a, uint32(w)+16))
	uh = Fn8324(m, ug, oe)
	a = m.M
	if uh != -1 {
		goto fX
	}
	goto fW
cB:
	un = *(*int32)(unsafe.Add(a, uint32(oK)+4))
	S = un
	goto cC
D:
	uB = m.Env.PyErr_GivenExceptionMatches(m, S, T)
	a = m.M
	fY = uB
	goto aO
aN:
	if oL&67108864 == 0 {
		goto D
	}
	fR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= fR {
		goto fY
	}
	fX = 0
cs:
	fY = fX
	goto aO
j:
	oR = cG
	goto cG
cE:
	fQ = S
fZ:
	if fQ == 0 {
		goto f0
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(fQ)+128))
	if oQ != T {
		fQ = oQ
		goto fZ
	}
	cG = oM
	goto j
cF:
	fO = fN + 16
	fP = oN + -1
f1:
	oO = *(*int32)(unsafe.Add(a, uint32(fO)))
	oP = base.B2i32(oO == T)
	if oO == T {
		cG = oP
		goto j
	}
	if fP != 0 {
		fO = fO + 4
		fP = fP + -1
		goto f1
	}
	cG = oP
	goto j
f0:
	uu = m.G14
	cG = base.B2i32(T == uu)
	goto j
fY:
	fS = T + 16
	oS = fR
f2:
	uv = *(*int32)(unsafe.Add(a, uint32(fS)))
	if S == uv {
		goto f3
	}
	oT = oS + -1
	if oT != 0 {
		fS = fS + 4
		oS = oT
		goto f2
	}
	fT = 0
f4:
	bV = *(*int32)(unsafe.Add(a, uint32(T+16+fT<<2)))
	uw = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(uw)+84))
	if -1 < ux {
		goto p
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if uy&64 == 0 {
		goto p
	}
	d3 = 1
	if S == bV {
		cH = d3
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if fU == 0 {
		goto f5
	}
	oU = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	if oU < 1 {
		goto p
	}
	fV = fU + 16
	oV = oU
f6:
	uz = *(*int32)(unsafe.Add(a, uint32(fV)))
	if uz == bV {
		cH = d3
		goto q
	}
	oW = oV + -1
	if oW == 0 {
		goto p
	}
	fV = fV + 4
	oV = oW
	goto f6
f3:
	fX = 1
	goto cs
q:
	fX = cH
	goto cs
f7:
	cH = 0
	goto q
p:
	oY = fT + 1
	if oY != fR {
		fT = oY
		goto f4
	}
	goto f7
f5:
	fW = S
f8:
	if fW == 0 {
		goto f9
	}
	oX = *(*int32)(unsafe.Add(a, uint32(fW)+128))
	if oX != bV {
		fW = oX
		goto f8
	}
	cH = d3
	goto q
f9:
	uA = m.G14
	if bV == uA {
		cH = d3
		goto q
	}
	goto p
aP:
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
	goto h
cH:
	m.Env.PyException_SetCause(m, bW, cI)
	a = m.M
	uE = m.G6
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	m.Env.PyErr_SetObject(m, uF, bW)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < o6 {
		goto h
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = o7
	if o7 != 0 {
		goto h
	}
	o8 = bW
	goto aP
}
func Fn8900(m *base.Module, l0 int32) int32 {
	a := m.M
	var bA, Gu, b, Gv, nV, Gw, Gx, Gy, nW, nX, eS, au, nY, nZ, n0, n1 int32
	var n2, n3, gt, Gz, GA, GB, GC, gu, n4, gv, n5, GD, gw, GE, gx, gy int32
	var GF, n6, gz, n7, n8, gA, n9, oa, gB, N, cb, ob, oc, gC, GG, GH int32
	var bK, eT, bB, GI, GJ, od, oe, GK, of, og, gD, cc, GL, GM, gE, eU int32
	var gF, gG, eV, eW, gH, gI, eX, gJ, GN, GO, oh, oi, eY, GP, eZ, oj int32
	var ok, GQ, ol, om, gK, e0, on, GR, oo, op, gL, oq, or, os, ot, ou int32
	var gM, cd, GS, GT, GU, ov, GV, ow, GW, ox, GX, oy, gN, GY, oz, bL int32
	var GZ, oA, G4, oB, Ha, oC, Hb, oD, Hc, oE, oF, Hd, He, oG, ce, oH int32
	var oI, oJ, oK, Hf, Hg, gO, Hh, Hi, Hj, oL, gP, oM, oN, oO, oP, oQ int32
	var Hk, gQ, Hl, oR, Hm, cf, cg, oS, oT, oU, oV, oW, Hn, oX, Ho, Hp int32
	var Hq, gR, oY, Hr, oZ, Hs, Ht, Hu, o0, gS, Hv, Hw, Hx, Hy, gT, Hz int32
	var HA, o1, o2, HB, HC, o3, HD, o4, HE, o5, HF, o6, HG, o7, HH, o8 int32
	var HI, o9, HJ, pa, HK, pb, HL, pc, HM, pd, HN, pe, HO, pf, HP, pg int32
	var HQ, ph, HR, pi, HS, pj, HT, pk, HU, pl, HV, pm, HW, pn, HX, po int32
	var HY, pp, HZ, pq, H0, pr, H1, ps, H2, pt, H3, pu, H4, pv, H5, pw int32
	var H6, px, H7, py, H8, pz, H9, pA, Ia, pB, Ib, pC, Ic, pD, Id, pE int32
	var Ie, pF, If, pG, Ig, pH, Ih, pI, o, Ii, pJ, Ij, Ik, ch, e1, pK int32
	var Il, Im, In, gU, pL, pM, bM, Io, Ip, e2, pN, Iq, Ir, Is, gV, pO int32
	var pP, bN, It, Iu, e3, pQ, Iv, Iw, Ix, gW, pR, pS, bO, Iy, Iz, e4 int32
	var pT, IA, IB, IC, gX, pU, pV, bP, ID, IE, e5, pW, IF, IG, IH, gY int32
	var pX, pY, ci, II, IJ, e6, gZ, pZ, IK, IL, IM, g0, g1, p0, p1, cj int32
	var IN, IO, e7, g2, p2, IP, IQ, IR, g3, g4, p3, p4, ck, IS, IT, e8 int32
	var g5, p5, IU, IV, IW, g6, g7, p6, p7, cl, IX, IY, e9, g8, p8, IZ int32
	var I0, I1, g9, ha, p9, qa, cm, I2, I3, fa, hb, qb, I4, I5, I6, hc int32
	var hd, qc, qd, cn, I7, I8, fb, he, qe, I9, Ja, Jb, hf, hg, qf, qg int32
	var co, Jc, Jd, fc, hh, qh, Je, Jf, Jg, hi, hj, qi, qj, cp, Jh, Ji int32
	var fd, hk, qk, Jj, Jk, Jl, hl, hm, ql, qm, cq, Jm, Jn, fe, hn, qn int32
	var Jo, Jp, Jq, ho, hp, qo, qp, cr, Jr, Js, ff, hq, qq, Jt, Ju, Jv int32
	var hr, hs, qr, qs, cs, Jw, Jx, fg, ht, qt, Jy, Jz, JA, hu, hv, qu int32
	var qv, ct, JB, JC, fh, hw, qw, JD, JE, JF, hx, hy, qx, qy, cu, JG int32
	var JH, fi, hz, qz, JI, JJ, JK, hA, hB, qA, qB, bQ, cv, JL, JM, hC int32
	var qC, JN, JO, JP, hD, qD, qE, hE, JQ, JR, JS, JT, JU, JV, JW, fj int32
	var JX, JY, JZ, J0, qF, J1, J2, J3, hF, J4, hG, J5, J6, J7, J8, J9 int32
	var hH, Ka, cw, Kb, Kc, fk, hI, hJ, Kd, qG, bR, fl, Ke, Kf, Kg, qH int32
	var qI, hK, hL, qJ, qK, qL, hM, Kh, cx, Ki, Kj, fm, hN, Kk, qM, bS int32
	var fn, Kl, Km, Kn, qN, qO, hO, hP, qP, qQ, qR, hQ, Ko, cy, Kp, Kq int32
	var fo, hR, Kr, qS, bT, fp, Ks, Kt, Ku, qT, qU, hS, hT, qV, qW, qX int32
	var hU, Kv, cz, Kw, Kx, fq, hV, Ky, qY, bU, fr, Kz, KA, KB, qZ, q0 int32
	var hW, hX, q1, q2, q3, hY, KC, cA, KD, KE, fs, hZ, KF, q4, bV, ft int32
	var KG, KH, KI, q5, q6, h0, h1, q7, q8, q9, h2, KJ, cB, KK, KL, fu int32
	var h3, KM, ra, bW, fv, KN, KO, KP, rb, rc, h4, h5, rd, re, rf, h6 int32
	var KQ, cC, KR, KS, fw, h7, KT, rg, bX, fx, KU, KV, KW, rh, ri, h8 int32
	var h9, rj, rk, rl, ia, KX, cD, KY, KZ, fy, ib, K0, rm, bY, fz, K1 int32
	var K2, K3, rn, ro, ic, id, rp, rq, rr, ie, K4, cE, K5, K6, fA, ig int32
	var K7, rs, bZ, fB, K8, K9, La, rt, ru, ih, ii, rv, rw, rx, ij, Lb int32
	var cF, Lc, Ld, fC, ik, Le, ry, b0, fD, Lf, Lg, Lh, rz, rA, il, im int32
	var rB, rC, rD, in, Li, cG, Lj, Lk, fE, io, Ll, rE, b1, fF, Lm, Ln int32
	var Lo, rF, rG, ip, iq, rH, rI, rJ, ir, Lp, cH, Lq, Lr, fG, is, Ls int32
	var rK, b2, fH, Lt, Lu, Lv, rL, rM, it, iu, rN, rO, rP, iv, Lw, p int32
	var Lx, Ly, fI, iw, Lz, rQ, b3, LA, LB, LC, rR, rS, rT, ix, rU, rV int32
	var rW, iy, LD, LE, LF, LG, rX, iz, LH, LI, LJ, LK, fJ, iA, LL, LM int32
	var LN, LO, LP, LQ, iB, iC, LR, LS, rY, iD, rZ, r0, LT, LU, cI, r1 int32
	var r2, LV, LW, LX, iE, r3, r4, iF, iG, LY, LZ, L0, L3, cJ, r5, L4 int32
	var L6, Ma, Mb, iH, iI, Mc, r6, Md, Me, Mf, Mg, iJ, iK, r7, r8, iL int32
	var cK, Mh, Mi, Mj, Mk, iM, iN, Ml, r9, Mm, Mn, Mo, Mp, iO, iP, sa int32
	var sb, iQ, cL, Mq, Mr, Ms, Mt, iR, iS, Mu, sc, Mv, Mw, Mx, My, iT int32
	var iU, sd, se, iV, cM, Mz, MA, MB, MC, iW, iX, MD, ME, sf, iY, sg int32
	var MF, sh, si, MG, MH, MI, iZ, i0, sj, sk, i1, cN, MJ, MK, ML, MM int32
	var i2, i3, MN, MO, sl, i4, sm, MP, sn, so, MQ, MR, MS, i5, i6, sp int32
	var sq, i7, cO, MT, MU, MV, MW, i8, i9, MX, sr, MY, MZ, M0, M1, ja int32
	var jb, ss, st, fK, M2, M3, jc, su, M4, M5, sv, sw, jd, sx, sy, sz int32
	var je, sA, sB, sC, sD, sE, M6, jf, jg, M7, sF, M8, M9, Na, Nb, jh int32
	var ji, sG, sH, sI, sJ, Nc, jj, jk, Nd, sK, Ne, Nf, Ng, Nh, jl, jm int32
	var sL, sM, sN, jn, cP, Ni, Nj, Nk, Nl, jo, jp, Nm, sO, Nn, No, Np int32
	var Nq, jq, jr, sP, sQ, fL, Nr, Ns, cQ, js, Nt, sR, Nu, sS, Nv, Nw int32
	var bC, jt, sT, sU, cR, sV, sW, sX, sY, bD, sZ, s0, s1, s2, Nx, bE int32
	var J, fM, ju, s3, Ny, s4, Nz, k, NA, jv, s5, NB, NC, ND, fN, s6 int32
	var s7, cS, cT, NE, NF, NG, NH, jw, NI, NJ, NK, NL, s8, s9, NM, NN int32
	var ta, tb, jx, tc, td, fO, cU, NO, NP, NQ, NR, jy, NS, NT, NU, NV int32
	var te, tf, NW, NX, tg, th, jz, ti, tj, cV, cW, NY, NZ, N0, N1, jA int32
	var N2, N3, N4, N5, tk, tl, N6, N7, tm, tn, jB, to, tp, fP, cX, N8 int32
	var N9, Oa, Ob, jC, Oc, Od, Oe, Of, tq, tr, Og, Oh, ts, tt, jD, tu int32
	var tv, cY, cZ, Oi, Oj, Ok, Ol, jE, Om, On, Oo, Op, tw, tx, Oq, Or int32
	var ty, tz, jF, tA, tB, c0, c1, Os, Ot, Ou, Ov, jG, Ow, Ox, Oy, Oz int32
	var tC, tD, OA, OB, tE, tF, jH, tG, tH, c2, c3, OC, OD, OE, OF, jI int32
	var OG, OH, OI, OJ, tI, tJ, OK, OL, tK, tL, jJ, tM, tN, c4, c5, OM int32
	var ON, OO, OP, jK, OQ, OR, OS, OT, tO, tP, OU, OV, tQ, tR, jL, tS int32
	var tT, fQ, c6, OW, OX, OY, OZ, jM, O0, O1, O2, O3, tU, tV, O4, O5 int32
	var tW, tX, jN, tY, tZ, jO, O6, O7, O8, jP, O9, t0, t1, Pa, Pb, Pc int32
	var Pd, jQ, t2, t3, t4, t5, t6, t7, t8, jR, t9, ua, Pe, Pf, c7, ub int32
	var uc, Pg, ud, Ph, ue, Pi, Pj, bF, jS, uf, ug, uh, ui, uj, uk, ul int32
	var bG, um, fR, fS, jT, l, un, uo, up, bH, uq, ur, Pk, jU, jV, us int32
	var Pl, Pm, Pn, fT, ut, uu, fU, c8, Po, Pp, Pq, Pr, jW, Ps, Pt, Pu int32
	var jX, uv, jY, Pv, Pw, Px, uw, ux, Py, Pz, uy, uz, jZ, uA, uB, fV int32
	var c9, PA, PB, PC, PD, j0, PE, j1, PF, PG, PH, uC, uD, PI, PJ, uE int32
	var uF, j2, uG, uH, fW, da, PK, PL, PM, PN, j3, PO, j4, PP, PQ, PR int32
	var uI, uJ, PS, PT, uK, uL, j5, uM, uN, fX, db, PU, PV, PW, PX, j6 int32
	var PY, j7, PZ, P0, P1, uO, uP, P2, P3, uQ, uR, j8, uS, uT, fY, dc int32
	var P4, P5, P6, P7, j9, P8, ka, P9, Qa, Qb, uU, uV, Qc, Qd, uW, uX int32
	var kb, uY, uZ, fZ, dd, Qe, Qf, Qg, Qh, kc, Qi, kd, Qj, Qk, Ql, u0 int32
	var u1, Qm, Qn, u2, u3, ke, u4, u5, f0, de, Qo, Qp, Qq, Qr, kf, Qs int32
	var kg, Qt, Qu, Qv, u6, u7, Qw, Qx, u8, u9, kh, va, vb, f1, df, Qy int32
	var Qz, QA, QB, ki, QC, kj, QD, QE, QF, vc, vd, QG, QH, ve, vf, f2 int32
	var kk, vg, vh, dg, kl, dh, QI, QJ, QK, QL, b4, QM, km, QN, QO, vi int32
	var vj, vk, QP, f3, kn, QQ, QR, QS, vl, QT, QU, vm, vn, ko, vo, vp int32
	var f4, di, QV, QW, QX, QY, kp, QZ, kq, Q0, Q1, Q2, vq, vr, Q3, Q4 int32
	var vs, vt, kr, vu, vv, f5, dj, Q5, Q6, Q7, Q8, ks, Q9, kt, Ra, Rb int32
	var Rc, vw, vx, Rd, Re, vy, vz, ku, vA, vB, f6, dk, Rf, Rg, Rh, Ri int32
	var kv, Rj, kw, Rk, Rl, Rm, vC, vD, Rn, Ro, vE, vF, kx, vG, vH, ky int32
	var dl, Rp, Rq, Rr, Rs, kz, Rt, kA, Ru, Rv, Rw, vI, vJ, Rx, Ry, vK int32
	var vL, kB, vM, vN, kC, dm, Rz, RA, RB, RC, kD, RD, kE, RE, RF, RG int32
	var vO, vP, RH, RI, vQ, vR, kF, vS, vT, kG, dn, RJ, RK, RL, RM, kH int32
	var RN, kI, RO, RP, RQ, vU, vV, RR, RS, vW, vX, kJ, vY, vZ, v0, RT int32
	var RU, RV, kK, RW, v1, kL, v2, RX, RY, RZ, R0, kM, v3, v4, kN, v5 int32
	var v6, v7, v8, do, v9, wa, f7, R1, R2, av, R3, wb, R4, wc, R5, R6 int32
	var bI, wd, we, f8, u, wf, wg, wh, wi, wj, wk, R7, kO, wl, R8, wm int32
	var R9, kP, Sa, wn, Sb, Sc, wo, wp, h, wq, dp, kQ, Sd, Se, Sf, Sg int32
	var aw, Sh, kR, Si, Sj, Sk, wr, Sl, Sm, ws, wt, wu, wv, ww, dq, kS int32
	var Sn, So, Sp, Sq, ax, Sr, kT, Ss, St, Su, wx, Sv, Sw, wy, wz, wA int32
	var wB, wC, dr, kU, Sx, Sy, Sz, SA, ay, SB, kV, SC, SD, SE, wD, SF int32
	var SG, wE, wF, wG, wH, wI, ds, kW, SH, SI, SJ, SK, az, SL, kX, SM int32
	var SN, SO, wJ, SP, SQ, wK, wL, wM, wN, wO, dt, kY, SR, SS, ST, SU int32
	var aA, SV, kZ, SW, SX, SY, wP, SZ, S0, wQ, wR, wS, wT, wU, du, k0 int32
	var S1, S2, S3, S4, aB, S5, k1, S6, S7, S8, wV, S9, Ta, wW, wX, wY int32
	var wZ, k2, ac, w0, Tb, Tc, Td, Te, w1, Tf, Tg, Th, Ti, f9, dv, Tj int32
	var Tk, Tl, Tm, U, Tn, To, k3, w2, dw, k4, Tp, Tq, Tr, w3, Ts, Tt int32
	var w4, w5, w6, w7, k5, H, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD int32
	var TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT int32
	var TU, TV, TW, TX, TY, TZ, dx, k6, T1, T2, T3, T4, V, T5, T6, k7 int32
	var w8, dy, k8, T7, T8, T9, w9, Ua, Ub, xa, xb, xc, xd, xe, dz, k9 int32
	var Uc, Ud, Ue, Uf, ad, Ug, Uh, la, xf, lb, Ui, Uj, Uk, xg, Ul, Um int32
	var xh, xi, xj, xk, xl, dA, lc, Un, Uo, Up, Uq, ae, Ur, Us, ld, xm int32
	var le, Ut, Uu, Uv, xn, Uw, Ux, xo, xp, xq, xr, xs, dB, lf, Uy, Uz int32
	var UA, UB, af, UC, UD, lg, xt, lh, UE, UF, UG, xu, UH, UI, xv, xw int32
	var xx, xy, xz, dC, UJ, xA, UK, UL, UM, ag, UN, UO, li, xB, lj, UP int32
	var UQ, UR, xC, US, UT, xD, xE, xF, xG, xH, dD, lk, UU, UV, UW, UX int32
	var aC, UY, ll, UZ, U0, U1, xI, U2, U3, xJ, xK, xL, xM, xN, dE, lm int32
	var U4, U5, U6, U7, aD, U8, ln, U9, Va, Vb, xO, Vc, Vd, xP, xQ, xR int32
	var xS, xT, dF, lo, Ve, Vf, Vg, Vh, aE, Vi, lp, Vj, Vk, Vl, xU, Vm int32
	var Vn, xV, xW, xX, xY, xZ, dG, lq, Vo, Vp, Vq, Vr, aF, Vs, lr, Vt int32
	var Vu, Vv, x0, Vw, Vx, x1, x2, x3, x4, x5, dH, ls, Vy, Vz, VA, VB int32
	var aG, VC, lt, VD, VE, VF, x6, VG, VH, x7, x8, x9, ya, yb, dI, lu int32
	var VI, VJ, VK, VL, aH, VM, lv, VN, VO, VP, yc, VQ, VR, yd, ye, yf int32
	var yg, yh, dJ, VS, yi, VT, VU, VV, aI, VW, lw, VX, VY, VZ, yj, V0 int32
	var V1, yk, yl, ym, yn, yo, dK, V2, yp, V3, V4, V5, ah, V6, V7, lx int32
	var yq, ly, V8, V9, Wa, yr, Wb, Wc, ys, yt, yu, yv, yw, dL, lz, Wd int32
	var We, Wf, Wg, aJ, Wh, lA, Wi, Wj, Wk, yx, Wl, Wm, yy, yz, yA, yB int32
	var yC, dM, lB, Wn, Wo, Wp, Wq, aK, Wr, lC, Ws, Wt, Wu, yD, Wv, Ww int32
	var yE, yF, yG, yH, yI, dN, lD, Wx, Wy, Wz, WA, aL, WB, lE, WC, WD int32
	var WE, yJ, WF, WG, yK, yL, yM, yN, yO, dO, lF, WH, WI, WJ, WK, aM int32
	var WL, lG, WM, WN, WO, yP, WP, WQ, yQ, yR, yS, yT, yU, dP, lH, WR int32
	var WS, WT, WU, aN, WV, lI, WW, WX, WY, yV, WZ, W0, yW, yX, yY, yZ int32
	var y0, dQ, lJ, W1, W2, W3, W4, aO, W5, lK, W6, W7, W8, y1, W9, Xa int32
	var y2, y3, y4, y5, y6, dR, lL, Xb, Xc, Xd, Xe, aP, Xf, lM, Xg, Xh int32
	var Xi, y7, Xj, Xk, y8, y9, za, zb, zc, dS, lN, Xl, Xm, Xn, Xo, aQ int32
	var Xp, lO, Xq, Xr, Xs, zd, Xt, Xu, ze, zf, zg, zh, zi, dT, lP, Xv int32
	var Xw, Xx, Xy, aR, Xz, lQ, XA, XB, XC, zj, XD, XE, zk, zl, zm, zn int32
	var lR, dU, lS, XF, XG, XH, XI, P, XJ, ga, XK, XL, zo, XM, XN, aS int32
	var XO, zp, XP, zq, XQ, XR, lT, zr, zs, XS, XT, lU, XU, XV, XW, zt int32
	var XX, XY, zu, zv, zw, zx, zy, dV, lV, XZ, X0, X1, X2, aT, X3, lW int32
	var X4, X5, X6, zz, X7, X8, zA, zB, zC, zD, zE, dW, lX, X9, Ya, Yb int32
	var Yc, aU, Yd, lY, Ye, Yf, Yg, zF, Yh, Yi, zG, zH, zI, zJ, lZ, aV int32
	var zK, Yj, Yk, Yl, Ym, gb, dX, Yn, Yo, Yp, Yq, ai, Yr, dY, l1, Ys int32
	var Yt, Yu, zL, Yv, Yw, zM, zN, zO, zP, l2, aW, Yx, Yy, Yz, YA, dZ int32
	var l3, YB, YC, YD, YE, aj, YF, d0, l4, YG, YH, YI, zQ, YJ, YK, zR int32
	var zS, zT, zU, l5, aX, zV, YL, YM, YN, YO, gc, d1, YP, YQ, YR, YS int32
	var ak, YT, d2, l6, YU, YV, YW, zW, YX, YY, zX, zY, zZ, z0, z1, d3 int32
	var l7, YZ, Y0, Y1, Y2, aY, Y3, l8, Y4, Y5, Y6, z2, Y7, Y8, z3, z4 int32
	var z5, z6, z7, d4, l9, Y9, Za, Zb, Zc, aZ, Zd, ma, Ze, Zf, Zg, z8 int32
	var Zh, Zi, z9, Aa, Ab, Ac, Ad, d5, mb, Zj, Zk, Zl, Zm, a0, Zn, mc int32
	var Zo, Zp, Zq, Ae, Zr, Zs, Af, Ag, Ah, Ai, md, a1, Zt, Zu, Zv, Zw int32
	var d6, me, Zx, Zy, Zz, ZA, al, ZB, d7, mf, ZC, ZD, ZE, Aj, ZF, ZG int32
	var Ak, Al, Am, An, Ao, d8, mg, ZH, ZI, ZJ, ZK, a2, ZL, mh, ZM, ZN int32
	var ZO, Ap, ZP, ZQ, Aq, Ar, As, At, Au, d9, mi, ZR, ZS, ZT, ZU, a3 int32
	var ZV, mj, ZW, ZX, ZY, Av, ZZ, Z0, Aw, Ax, Ay, Az, AA, ea, mk, Z1 int32
	var Z2, Z3, Z4, a4, Z5, ml, Z6, Z7, Z8, AB, Z9, aaa, AC, AD, AE, AF int32
	var mm, S, AG, AH, aab, aac, aad, AI, AJ, aae, aaf, aag, AK, AL, aah, aai int32
	var aaj, AM, AN, aak, aal, aam, mn, eb, aan, aao, aap, aaq, am, aar, ec, mo int32
	var aas, aat, aau, AO, aav, aaw, AP, AQ, AR, AS, ed, aax, aay, aaz, aaA, an int32
	var mp, aaB, aaC, mq, AT, mr, aaD, aaE, aaF, AU, aaG, aaH, AV, AW, AX, AY int32
	var ms, a5, aaI, aaJ, aaK, aaL, ee, aaM, AZ, aaN, aaO, aaP, W, aaQ, aaR, mt int32
	var A0, ef, mu, aaS, aaT, aaU, A1, aaV, aaW, A2, A3, A4, A5, A6, eg, aaX int32
	var A7, aaY, aaZ, aa0, a6, aa1, mv, aa2, aa3, aa4, A8, aa5, aa6, A9, Ba, Bb int32
	var Bc, Bd, eh, aa7, Be, aa8, aa9, aba, a7, abb, mw, abc, abd, abe, Bf, abf int32
	var abg, Bg, Bh, Bi, Bj, Bk, ei, mx, abh, abi, abj, abk, a8, abl, my, abm int32
	var abn, abo, Bl, abp, abq, Bm, Bn, Bo, Bp, Bq, ej, abr, Br, abs, abt, abu int32
	var ao, abv, abw, mz, Bs, mA, abx, aby, abz, Bt, abA, abB, Bu, Bv, Bw, Bx int32
	var mB, t, By, abC, abD, abE, abF, Bz, BA, abG, abH, abI, BB, BC, abJ, abK int32
	var abL, BD, BE, abM, abN, abO, BF, abP, abQ, abR, abS, BG, abT, abU, abV, abW int32
	var BH, abX, abY, abZ, ab0, BI, ab1, ab2, ab3, ab4, BJ, ab5, ab6, ab7, ab8, BK int32
	var ab9, aca, acb, acc, BL, acd, ace, acf, acg, BM, ach, aci, acj, ack, mC, ek int32
	var acl, acm, acn, aco, X, acp, acq, mD, BN, el, mE, acr, acs, act, BO, acu int32
	var acv, BP, BQ, BR, BS, em, acw, acx, acy, acz, ap, mF, acA, acB, mG, BT int32
	var mH, acC, acD, acE, BU, acF, acG, BV, BW, BX, BY, mI, a9, acH, acI, acJ int32
	var acK, en, acL, BZ, acM, acN, acO, Y, acP, acQ, mJ, B0, eo, mK, acR, acS int32
	var acT, B1, acU, acV, B2, B3, B4, B5, B6, ep, acW, B7, acX, acY, acZ, ba int32
	var ac0, mL, ac1, ac2, ac3, B8, ac4, ac5, B9, Ca, Cb, Cc, Cd, eq, ac6, Ce int32
	var ac7, ac8, ac9, bb, ada, mM, adb, adc, add, Cf, ade, adf, Cg, Ch, Ci, Cj int32
	var mN, T, Ck, adg, adh, adi, adj, Cl, adk, adl, adm, adn, Cm, ado, adp, adq int32
	var adr, Cn, ads, adt, adu, adv, mO, er, adw, adx, ady, adz, aq, adA, es, mP int32
	var adB, adC, adD, Co, adE, adF, Cp, Cq, Cr, Cs, gd, K, Ct, adG, adH, adI int32
	var Cu, Cv, adJ, adK, adL, Cw, adM, adN, adO, adP, adQ, adR, adS, adT, adU, adV int32
	var adW, adX, adY, adZ, ad0, et, ad1, Cx, ad2, ad3, ad4, Z, ad5, ad6, mQ, Cy int32
	var eu, mR, ad7, ad8, ad9, Cz, aea, aeb, CA, CB, CC, CD, ev, aec, CE, aed int32
	var aee, aef, Q, aeg, aeh, aei, CF, CG, aej, aek, bc, ael, CH, aem, CI, aen int32
	var aeo, mS, CJ, CK, aep, aeq, mT, aer, aes, aet, CL, aeu, aev, CM, CN, CO int32
	var CP, ew, aew, CQ, aex, aey, aez, bd, aeA, mU, aeB, aeC, aeD, CR, aeE, aeF int32
	var CS, CT, CU, CV, ex, aeG, CW, aeH, aeI, aeJ, I, aeK, aeL, aeM, CX, CY int32
	var aeN, aeO, be, CZ, aeP, C0, aeQ, C1, aeR, aeS, mV, C2, C3, aeT, aeU, aeV int32
	var bf, aeW, C4, aeX, C5, aeY, aeZ, mW, C6, C7, ae0, ae1, mX, ae2, ae3, ae4 int32
	var C8, ae5, ae6, C9, Da, Db, mY, aa, ae7, ae8, ae9, afa, afb, afc, afd, afe int32
	var aff, afg, afh, afi, ey, afj, Dc, afk, afl, afm, ar, afn, ez, mZ, afo, afp int32
	var afq, Dd, afr, afs, De, Df, Dg, Dh, eA, aft, afu, afv, afw, bg, m0, afx int32
	var m1, afy, afz, afA, Di, afB, afC, Dj, Dk, Dl, Dm, eB, afD, afE, afF, afG int32
	var bh, m2, afH, m3, afI, afJ, afK, Dn, afL, afM, Do, Dp, Dq, Dr, eC, Ds int32
	var afN, afO, afP, afQ, bi, m4, afR, m5, afS, afT, afU, Dt, afV, afW, Du, Dv int32
	var Dw, Dx, m6, eD, afX, Dy, afY, afZ, af0, v, af1, af2, af3, Dz, DA, af4 int32
	var af5, bj, af6, DB, af7, DC, af8, af9, m7, DD, DE, aga, agb, agc, bk, DF int32
	var agd, DG, age, DH, agf, agg, m8, DI, DJ, agh, agi, agj, bl, agk, DK, agl int32
	var DL, agm, agn, m9, DM, DN, ago, agp, na, agq, agr, ags, DO, agt, agu, DP int32
	var DQ, DR, DS, nb, eE, agv, DT, agw, agx, agy, w, agz, agA, agB, DU, DV int32
	var agC, agD, bm, agE, DW, agF, DX, agG, agH, nc, DY, DZ, agI, agJ, agK, bn int32
	var agL, D0, agM, D1, agN, agO, nd, D2, D3, agP, agQ, agR, bo, D4, agS, D5 int32
	var agT, D6, agU, agV, ne, D7, D8, agW, agX, nf, agY, agZ, ag0, D9, ag1, ag2 int32
	var Ea, Eb, Ec, Ed, eF, Ee, ag3, ag4, ag5, ag6, bp, ng, ag7, nh, ag8, ag9 int32
	var aha, Ef, ahb, ahc, Eg, Eh, Ei, Ej, eG, Ek, ahd, ahe, ahf, ahg, bq, ni int32
	var ahh, nj, ahi, ahj, ahk, El, ahl, ahm, Em, En, Eo, Ep, eH, Eq, ahn, aho int32
	var ahp, ahq, br, nk, ahr, nl, ahs, aht, ahu, Er, ahv, ahw, Es, Et, Eu, Ev int32
	var eI, Ew, ahx, ahy, ahz, ahA, bs, nm, ahB, nn, ahC, ahD, ahE, Ex, ahF, ahG int32
	var Ey, Ez, EA, EB, eJ, EC, ahH, ahI, ahJ, ahK, bt, no, ahL, np, ahM, ahN int32
	var ahO, ED, ahP, ahQ, EE, EF, EG, EH, eK, EI, ahR, ahS, ahT, ahU, bu, nq int32
	var ahV, nr, ahW, ahX, ahY, EJ, ahZ, ah0, EK, EL, EM, EN, eL, EO, ah1, ah2 int32
	var ah3, ah4, bv, ns, ah5, nt, ah6, ah7, ah8, EP, ah9, aia, EQ, ER, ES, ET int32
	var eM, EU, aib, aic, aid, aie, bw, nu, aif, nv, aig, aih, aii, EV, aij, aik int32
	var EW, EX, EY, EZ, eN, E0, ail, aim, ain, aio, bx, nw, aip, nx, aiq, air int32
	var ais, E1, ait, aiu, E2, E3, E4, E5, eO, E6, aiv, aiw, aix, aiy, by, ny int32
	var aiz, nz, aiA, aiB, aiC, E7, aiD, aiE, E8, E9, Fa, Fb, eP, Fc, aiF, aiG int32
	var aiH, aiI, bz, nA, aiJ, nB, aiK, aiL, aiM, Fd, aiN, aiO, Fe, Ff, Fg, Fh int32
	var aiP, Fi, ge, aiQ, aiR, aiS, bJ, aiT, Fj, aiU, aiV, aiW, Fk, Fl, Fm, nC int32
	var Fn, Fo, Fp, Fq, nD, Fr, Fs, nE, nF, Ft, Fu, aiX, aiY, aiZ, nG, Fv int32
	var Fw, Fx, Fy, Fz, FA, FB, FC, FD, FE, FF, FG, eQ, FH, O, FI, eR int32
	var FJ, FK, FL, FM, nH, FN, nI, L, FO, FP, gf, gg, gh, gi, x, y int32
	var z, A, B, C, D, gj, gk, gl, FQ, FR, FS, FT, FU, FV, FW, FX int32
	var FY, FZ, F0, F1, F2, F3, b5, b6, b7, F4, E, F, G, F5, q, r int32
	var s, F6, nJ, nK, nL, nM, nN, ab, n, gm, gn, F7, F8, F9, ai0, ai1 int32
	var ai2, nO, Ga, Gb, Gc, i, j, nP, R, as, at, nQ, c, d, e, f int32
	var g, gp, Gd, Ge, b8, nR, b9, ca, nS, gq, Gf, Gg, gr, Gh, Gi, Gj int32
	var Gk, Gl, Gm, Gn, Go, ai3, Gp, ai4, ai5, nT, Gq, gs, ai6, Gr, Gs, ai7 int32
	var ai8, ai9, aja, ajb, ajc, Gt, nU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GD, Mc, Ml, Mu, MD, MN, MX, M7, Nd, Nm, NI, NS, N2, Oc, Om, Ow
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = OG, OQ, O0, O9, Ps, PE, PO, PY, P8, Qi, Qs, QC, QM, QZ, Q9, Rj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Rt, RD, RN, RW, Sh, Sr, SB, SL, SV, S5, Tn, T5, Ug, Ur, UC, UN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = UY, U8, Vi, Vs, VC, VM, VW, V6, Wh, Wr, WB, WL, WV, W5, Xf, Xp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Xz, XJ, X3, Yd, Yr, YF, YT, Y3, Zd, Zn, ZB, ZL, ZV, Z5, aar, aaB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaQ, aa1, abb, abl, abv, acp, acA, acP, ac0, ada, adA, ad5, aeg, aeA, aeK, afn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afx, afH, afR, af1, agz, ag7, ahh, ahr, ahB, ahL, ahV, ah5, aif, aip, aiz, aiJ
	_ = aiT
	bA = 0
	Gu = m.G0
	b = Gu - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	Gv = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[22])))
	if nV == bA {
		goto dJ
	}
	if nV == l0 {
		nU = bA
		goto T
	}
	Gw = m.G1
	Gx = m.G6
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	m.Env.PyErr_SetString(m, Gy, Gw+118029)
	a = m.M
	nU = -1
T:
	m.G0 = b + 272
	return nU
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	nW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nW {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nW + 1
dK:
	nX = m.G1
	*(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[22]))) = l0
	eS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[23]))) = eS
	au = 1
	if eS == 0 {
		R = au
		goto j
	}
	nY = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < nY {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = nY + 1
dL:
	nZ = m.G1
	n0 = m.Env.PyImport_AddModuleRef(m, nZ+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[24]))) = n0
	if n0 == 0 {
		R = au
		goto j
	}
	n1 = m.G1
	n2 = m.Env.PyImport_AddModuleRef(m, n1+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[25]))) = n2
	if n2 == 0 {
		R = au
		goto j
	}
	n3 = 0
	gt = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[22])))
	GA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[24])))
	GB = m.Env.PyObject_SetAttrString(m, Gz, gt+104650, GA)
	a = m.M
	if GB < n3 {
		as = n3
		at = au
		goto l
	}
	GC = m.G7
	gu = *(*int32)(unsafe.Add(a, uint32(GC)))
	if gu&-65536 == 51314688 {
		goto U
	}
	n4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gu) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gu)>>(uint(n4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gv + 20861
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gv + 61061
	n5 = b + 64
	GD = m.Env.PyOS_snprintf(m, n5, int32(200), gv+91543, b+n4)
	a = m.M
	gw = 0
	GE = m.Env.PyErr_WarnEx(m, gw, n5, int32(1))
	a = m.M
	if gw <= GE {
		goto U
	}
	gx = 0
	c = gw
	d = 1
	e = gx
	f = gx
	g = gx
a:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gp == 0 {
		goto x
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < Gd {
		goto x
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = Ge
	if Ge != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
x:
	b8 = c
	nR = d
	b9 = e
	ca = f
	nS = g
V:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if gq == 0 {
		goto y
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Gf {
		goto y
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Gg
	if Gg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
y:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if gr == 0 {
		goto z
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Gh {
		goto z
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Gi
	if Gi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
z:
	if b8 == 0 {
		goto A
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Gj {
		goto A
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Gk
	if Gk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
A:
	if b9 == 0 {
		goto B
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Gl {
		goto B
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Gm
	if Gm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	if ca == 0 {
		goto C
	}
	Gn = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Gn {
		goto C
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Go
	if Go != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
C:
	ai3 = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[22])))
	if Gp == 0 {
		goto dM
	}
	ai4 = m.G1
	ai5 = *(*int32)(unsafe.Add(a, uint32(ai4)+uint32(_consts[23])))
	if nS^1|base.B2i32(ai5 == 0) != 0 {
		gs = Gp
		goto dN
	}
	nT = m.G1
	Fn8947(m, nT+20856, nR, nT+967)
	a = m.M
	Gq = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[22])))
	if Gq == 0 {
		goto n
	}
	gs = Gq
dN:
	ai6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[22]))) = 0
	Gr = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Gr {
		goto n
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Gs
	if Gs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
n:
	ajb = m.G1
	ajc = *(*int32)(unsafe.Add(a, uint32(ajb)+uint32(_consts[22])))
	if ajc != 0 {
		goto dO
	}
	Gt = -1
dP:
	nU = Gt
	goto T
l:
	nQ = 0
	c = as
	d = at
	e = nQ
	f = nQ
	g = nQ
	goto a
j:
	as = 0
	at = R
	goto l
U:
	gy = 0
	GF = m.G1
	n6 = m.Env.PyTuple_New(m, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[26]))) = n6
	if n6 == gy {
		as = gy
		at = au
		goto l
	}
	gz = 0
	n7 = m.G1
	n8 = m.Env.PyBytes_FromStringAndSize(m, n7+123923, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[27]))) = n8
	if n8 == gz {
		as = gz
		at = au
		goto l
	}
	gA = 0
	n9 = m.G1
	oa = m.Env.PyUnicode_FromStringAndSize(m, n9+123923, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[28]))) = oa
	if oa == gA {
		as = gA
		at = au
		goto l
	}
	gB = 0
	N = m.Env.PyBytes_FromStringAndSize(m, gB, int32(18278))
	a = m.M
	if N == gB {
		as = gB
		at = au
		goto l
	}
	cb = N + 16
	ob = 0
	oc = ob
	gC = ob
dQ:
	GG = m.G1
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(GG+447568+gC))))
	bK = oc
	eT = GH | 65280
	bB = gC + 1
dR:
	if eT&1 == 0 {
		goto dS
	}
	GI = m.G1
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(GI+447568+bB))))
	*(*uint8)(unsafe.Add(a, uint32(cb+bK))) = uint8(GJ)
	od = 1
	eV = bK + od
	eW = bB + od
dT:
	if 18278 <= uint32(eV) {
		goto dU
	}
	if eT&512 == 0 {
		oc = eV
		gC = eW
		goto dQ
	}
	bK = eV
	eT = int32(uint32(eT) >> 1)
	bB = eW
	goto dR
dU:
	if eW != 10488 {
		goto dV
	}
	gH = 0
	gI = gH
	eX = gH
	gJ = gH
dW:
	GN = m.G1
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(GN+443984+eX))))
	oh = GO & 127
	oi = 0
	eY = m.Env.PyUnicode_DecodeUTF8(m, cb+gI, oh, oi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eY
	if eY == oi {
		eZ = eY
		goto W
	}
	if uint32(gJ) < 143 {
		eZ = eY
		goto W
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	GP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eZ = GP
W:
	if eZ != 0 {
		goto dX
	}
	oj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oj {
		goto X
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ok
	if ok != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	as = 0
	at = 1
	goto l
dS:
	oe = bB + 2
	GK = m.G1
	of = GK + 447568 + bB
	og = int32(*(*int8)(unsafe.Add(a, uint32(of))))
	gD = og & 255
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(of+1))))
	if og <= -1 {
		goto dY
	}
	gE = oe
	eU = cc
	gF = gD
Y:
	gG = eU + 3
	if gG == 0 {
		goto dZ
	}
	base.MemoryCopy(m, cb+bK, cb+(bK-(gF+eU))+-3, gG)
dZ:
	eV = gG + bK
	eW = gE
	goto dT
dY:
	if !(base.I32_extend8_s(cc) < 0) {
		gE = oe
		eU = cc & 31
		gF = cc<<2&384 + gD
		goto Y
	}
	GL = m.G1
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(GL+447568+bB+2))))
	gE = bB + 3
	eU = GM
	gF = cc<<7&16256 + gD
	goto Y
b:
	nP = 0
	c = nP
	d = i
	e = nP
	f = nP
	g = j
	goto a
Z:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	as = 0
	at = Gc
	goto l
dV:
	ai0 = m.G1
	ai1 = m.G6
	ai2 = *(*int32)(unsafe.Add(a, uint32(ai1)))
	m.Env.PyErr_SetString(m, ai2, ai0+89834)
	a = m.M
	nO = 1
	Ga = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Ga {
		i = nO
		j = 0
		goto b
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Gb
	if Gb != 0 {
		i = nO
		j = 0
		goto b
	}
	Gc = nO
	goto Z
d0:
	gK = ol
	e0 = -392
d1:
	on = m.G1
	GR = int32(*(*uint16)(unsafe.Add(a, uint32(on+447168+e0+392))))
	oo = GR & 511
	op = m.Env.PyBytes_FromStringAndSize(m, cb+gK, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(on+963908+e0)+uint32(_consts[29]))) = op
	if op != 0 {
		goto d2
	}
	gL = 1
	oq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oq {
		i = gL
		j = 0
		goto b
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = or
	if or != 0 {
		i = gL
		j = 0
		goto b
	}
	Gc = gL
	goto Z
dX:
	GQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(GQ+963908+eX+1008))) = eZ
	ol = gI + oh
	om = gJ + 1
	if om != 796 {
		gI = ol
		eX = eX + 4
		gJ = om
		goto dW
	}
	goto d0
d3:
	ot = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ot {
		goto aa
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ou
	if ou != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	gM = 1008
d4:
	cd = 1
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS+963908+gM)))
	GU = m.Env.PyObject_Hash(m, GT)
	a = m.M
	if GU == -1 {
		R = cd
		goto j
	}
	ov = gM + 4
	if ov != 4584 {
		gM = ov
		goto d4
	}
	GV = m.G1
	ow = m.Env.PyFloat_FromDouble(m, float64(0.1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[30]))) = ow
	if ow == 0 {
		R = cd
		goto j
	}
	GW = m.G1
	ox = m.Env.PyFloat_FromDouble(m, float64(0.5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[31]))) = ox
	if ox == 0 {
		R = cd
		goto j
	}
	GX = m.G1
	oy = m.Env.PyFloat_FromDouble(m, float64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[32]))) = oy
	if oy == 0 {
		R = cd
		goto j
	}
	gN = 0
	GY = m.G1
	oz = m.Env.PyLong_FromLong(m, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[33]))) = oz
	if oz == gN {
		as = gN
		at = cd
		goto l
	}
	bL = 1
	GZ = m.G1
	oA = m.Env.PyLong_FromLong(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[34]))) = oA
	if oA == 0 {
		R = bL
		goto j
	}
	G4 = m.G1
	oB = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[35]))) = oB
	if oB == 0 {
		R = bL
		goto j
	}
	Ha = m.G1
	oC = m.Env.PyLong_FromLong(m, int32(100))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[36]))) = oC
	if oC == 0 {
		R = bL
		goto j
	}
	Hb = m.G1
	oD = m.Env.PyLong_FromLong(m, int32(16384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[37]))) = oD
	if oD == 0 {
		R = bL
		goto j
	}
	Hc = m.G1
	oE = m.Env.PyLong_FromLong(m, int32(86400))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[38]))) = oE
	if oE == 0 {
		R = bL
		goto j
	}
	oF = 0
	Hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hd != 0 {
		n = oF
		goto c
	}
	He = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = He
	oG = 1
	ce = m.Env.PyTuple_Pack(m, oG, b)
	a = m.M
	if ce == 0 {
		goto d5
	}
	oH = m.G1
	oI = Fn8901(m, 0, oH+806224, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[39]))) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oJ {
		gO = oI
		goto d6
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = oK
	if oK != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
d7:
	Hf = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[39])))
	gO = Hg
d6:
	if gO != 0 {
		oL = gO
		goto d8
	}
d5:
	Hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hh != 0 {
		gm = oF
		gn = oG
		goto D
	}
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[39])))
	oL = Hj
d8:
	gP = 0
	oM = m.G1
	oN = Fn8901(m, oL, oM+806312, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[40]))) = oN
	if oN == gP {
		goto d9
	}
	oO = m.G1
	oP = 0
	oQ = Fn8901(m, oP, oO+806332, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[41]))) = oQ
	if oQ != 0 {
		goto ea
	}
d9:
	Hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hk != 0 {
		n = gP
		goto c
	}
ea:
	gQ = 0
	Hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hl != 0 {
		n = gQ
		goto c
	}
	oR = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if oR == 0 {
		goto t
	}
	Hm = m.G1
	cf = m.Env.PyUnicode_FromStringAndSize(m, Hm+112791, int32(9))
	a = m.M
	if cf == 0 {
		goto t
	}
	cg = m.Env.PyObject_GetItem(m, oR, cf)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < oS {
		goto ab
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = oT
	if oT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	if cg == 0 {
		goto t
	}
	oU = m.Env.PyObject_IsTrue(m, cg)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < oV {
		goto ac
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = oW
	if oW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ac:
	if oU == -1 {
		goto t
	}
	Hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[42]))) = oU
eb:
	Hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hq != 0 {
		n = gQ
		goto c
	}
	gR = m.G1
	oY = 0
	Hr = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[39])))
	oZ = Fn8901(m, Hr, gR+806896, oY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[43]))) = oZ
	if oZ != 0 {
		goto ec
	}
	Hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hs != 0 {
		n = oY
		goto c
	}
ec:
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[44])))
	if Hu == 0 {
		goto ed
	}
	o0 = 0
	gS = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[22])))
	Hw = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[45])))
	Hx = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[46])))
	Hy = m.Env.PyObject_SetAttr(m, Hv, Hw, Hx)
	a = m.M
	if Hy < o0 {
		n = o0
		goto c
	}
ed:
	gT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if gT != 0 {
		goto ee
	}
	gm = 0
	gn = 1
D:
	F7 = gm
	F8 = gn
	F9 = 0
ef:
	c = F7
	d = F8
	e = F9
	f = 0
	g = 1
	goto a
d2:
	os = e0 + 4
	if os != 0 {
		gK = gK + oo
		e0 = os
		goto d1
	}
	goto d3
c:
	gm = n
	gn = 1
	goto D
t:
	oX = 1
	Ho = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[42]))) = oX
	Hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hp != 0 {
		gm = gQ
		gn = oX
		goto D
	}
	goto eb
ee:
	Hz = m.G1
	HA = m.Env.PyDict_GetItemString(m, gT, Hz+20861)
	a = m.M
	if HA != 0 {
		goto eg
	}
	o1 = 0
	o2 = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[22])))
	HC = m.Env.PyDict_SetItemString(m, gT, o2+20861, HB)
	a = m.M
	if HC < o1 {
		n = o1
		goto c
	}
eg:
	o3 = 0
	HD = Fn8902(m)
	a = m.M
	if HD < o3 {
		n = o3
		goto c
	}
	o4 = 0
	HE = Fn8903(m)
	a = m.M
	if HE < o4 {
		n = o4
		goto c
	}
	o5 = 0
	HF = Fn8904(m)
	a = m.M
	if HF < o5 {
		n = o5
		goto c
	}
	o6 = 0
	HG = Fn8905(m)
	a = m.M
	if HG < o6 {
		n = o6
		goto c
	}
	o7 = 0
	HH = Fn8906(m)
	a = m.M
	if HH < o7 {
		n = o7
		goto c
	}
	o8 = 0
	HI = Fn8907(m)
	a = m.M
	if HI < o8 {
		n = o8
		goto c
	}
	o9 = 0
	HJ = Fn8908(m)
	a = m.M
	if HJ < o9 {
		n = o9
		goto c
	}
	pa = 0
	HK = Fn8909(m)
	a = m.M
	if HK < pa {
		n = pa
		goto c
	}
	pb = 0
	HL = Fn8910(m)
	a = m.M
	if HL < pb {
		n = pb
		goto c
	}
	pc = 0
	HM = Fn8911(m)
	a = m.M
	if HM < pc {
		n = pc
		goto c
	}
	pd = 0
	HN = Fn8912(m)
	a = m.M
	if HN < pd {
		n = pd
		goto c
	}
	pe = 0
	HO = Fn8913(m)
	a = m.M
	if HO < pe {
		n = pe
		goto c
	}
	pf = 0
	HP = Fn8914(m)
	a = m.M
	if HP < pf {
		n = pf
		goto c
	}
	pg = 0
	HQ = Fn8915(m)
	a = m.M
	if HQ < pg {
		n = pg
		goto c
	}
	ph = 0
	HR = Fn8916(m)
	a = m.M
	if HR < ph {
		n = ph
		goto c
	}
	pi = 0
	HS = Fn8917(m)
	a = m.M
	if HS < pi {
		n = pi
		goto c
	}
	pj = 0
	HT = Fn8918(m)
	a = m.M
	if HT < pj {
		n = pj
		goto c
	}
	pk = 0
	HU = Fn8919(m)
	a = m.M
	if HU < pk {
		n = pk
		goto c
	}
	pl = 0
	HV = Fn8920(m)
	a = m.M
	if HV < pl {
		n = pl
		goto c
	}
	pm = 0
	HW = Fn8921(m)
	a = m.M
	if HW < pm {
		n = pm
		goto c
	}
	pn = 0
	HX = Fn8922(m)
	a = m.M
	if HX < pn {
		n = pn
		goto c
	}
	po = 0
	HY = Fn8923(m)
	a = m.M
	if HY < po {
		n = po
		goto c
	}
	pp = 0
	HZ = Fn8924(m)
	a = m.M
	if HZ < pp {
		n = pp
		goto c
	}
	pq = 0
	H0 = Fn8925(m)
	a = m.M
	if H0 < pq {
		n = pq
		goto c
	}
	pr = 0
	H1 = Fn8926(m)
	a = m.M
	if H1 < pr {
		n = pr
		goto c
	}
	ps = 0
	H2 = Fn8927(m)
	a = m.M
	if H2 < ps {
		n = ps
		goto c
	}
	pt = 0
	H3 = Fn8928(m)
	a = m.M
	if H3 < pt {
		n = pt
		goto c
	}
	pu = 0
	H4 = Fn8929(m)
	a = m.M
	if H4 < pu {
		n = pu
		goto c
	}
	pv = 0
	H5 = Fn8930(m)
	a = m.M
	if H5 < pv {
		n = pv
		goto c
	}
	pw = 0
	H6 = Fn8931(m)
	a = m.M
	if H6 < pw {
		n = pw
		goto c
	}
	px = 0
	H7 = Fn8932(m)
	a = m.M
	if H7 < px {
		n = px
		goto c
	}
	py = 0
	H8 = Fn8933(m)
	a = m.M
	if H8 < py {
		n = py
		goto c
	}
	pz = 0
	H9 = Fn8934(m)
	a = m.M
	if H9 < pz {
		n = pz
		goto c
	}
	pA = 0
	Ia = Fn8935(m)
	a = m.M
	if Ia < pA {
		ab = pA
		goto k
	}
	pB = 0
	Ib = Fn8936(m)
	a = m.M
	if Ib < pB {
		ab = pB
		goto k
	}
	pC = 0
	Ic = Fn8937(m)
	a = m.M
	if Ic < pC {
		ab = pC
		goto k
	}
	pD = 0
	Id = Fn8938(m)
	a = m.M
	if Id < pD {
		ab = pD
		goto k
	}
	pE = 0
	Ie = Fn8939(m)
	a = m.M
	if Ie < pE {
		ab = pE
		goto k
	}
	pF = 0
	If = Fn8940(m)
	a = m.M
	if If < pF {
		ab = pF
		goto k
	}
	pG = 0
	Ig = Fn8941(m)
	a = m.M
	if Ig < pG {
		ab = pG
		goto k
	}
	pH = 0
	Ih = Fn8942(m)
	a = m.M
	if Ih < pH {
		ab = pH
		goto k
	}
	pI = 0
	o = 1
	Ii = Fn8943(m)
	a = m.M
	if pI <= Ii {
		goto eh
	}
	pJ = 0
	c = pJ
	d = 1
	e = pI
	f = pJ
	g = o
	goto a
k:
	F7 = 0
	F8 = 1
	F9 = ab
	goto ef
eh:
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[47])))
	ch = 0
	e1 = Fn8944(m, Ik, ch, ch, ch, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e1
	if e1 == ch {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e1
	pK = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[23])))
	Im = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[47])))
	In = m.Env.PyDict_SetItem(m, Il, Im, e1)
	a = m.M
	if In < 0 {
		goto ad
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pL = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < pL {
		goto ae
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = pM
	if pM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
ae:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[48])))
	e2 = Fn8944(m, Ip, bM, bM, bM, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e2
	if e2 == bM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	pN = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[23])))
	Ir = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[48])))
	Is = m.Env.PyDict_SetItem(m, Iq, Ir, e2)
	a = m.M
	if Is < 0 {
		goto af
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pO = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < pO {
		goto ag
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = pP
	if pP != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ag:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	It = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[49])))
	e3 = Fn8944(m, Iu, bN, bN, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e3
	if e3 == bN {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e3
	pQ = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[23])))
	Iw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[47])))
	Ix = m.Env.PyDict_SetItem(m, Iv, Iw, e3)
	a = m.M
	if Ix < 0 {
		goto ah
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pR = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < pR {
		goto ai
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = pS
	if pS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
ai:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[50])))
	e4 = Fn8944(m, Iz, bO, bO, bO, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e4
	if e4 == bO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e4
	pT = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[23])))
	IB = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[51])))
	IC = m.Env.PyDict_SetItem(m, IA, IB, e4)
	a = m.M
	if IC < 0 {
		goto aj
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pU = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pU {
		goto ak
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = pV
	if pV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
ak:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[52])))
	e5 = Fn8944(m, IE, bP, bP, bP, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e5
	if e5 == bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e5
	pW = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[23])))
	IG = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[52])))
	IH = m.Env.PyDict_SetItem(m, IF, IG, e5)
	a = m.M
	if IH < 0 {
		goto al
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pX = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pX {
		goto am
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = pY
	if pY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
am:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ci
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[53])))
	e6 = Fn8944(m, IJ, ci, ci, ci, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e6
	if e6 != 0 {
		goto ei
	}
	gZ = 0
	c = gZ
	d = 21
	e = gZ
	f = gZ
	g = o
	goto a
ad:
	nN = 0
	c = nN
	d = 16
	e = nN
	f = nN
	g = o
	goto a
af:
	nM = 0
	c = nM
	d = 17
	e = nM
	f = nM
	g = o
	goto a
ah:
	nL = 0
	c = nL
	d = 18
	e = nL
	f = nL
	g = o
	goto a
aj:
	nK = 0
	c = nK
	d = 19
	e = nK
	f = nK
	g = o
	goto a
al:
	nJ = 0
	c = nJ
	d = 20
	e = nJ
	f = nJ
	g = o
	goto a
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e6
	pZ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[23])))
	IL = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[53])))
	IM = m.Env.PyDict_SetItem(m, IK, IL, e6)
	a = m.M
	if !(0 <= IM) {
		g0 = 0
		c = g0
		d = 21
		e = g0
		f = g0
		g = o
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p0 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < p0 {
		goto an
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = p1
	if p1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
an:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[54])))
	e7 = Fn8944(m, IO, cj, cj, cj, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e7
	if e7 == 0 {
		g2 = 0
		c = g2
		d = 22
		e = g2
		f = g2
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e7
	p2 = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[23])))
	IQ = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[54])))
	IR = m.Env.PyDict_SetItem(m, IP, IQ, e7)
	a = m.M
	if !(0 <= IR) {
		g3 = 0
		c = g3
		d = 22
		e = g3
		f = g3
		g = o
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p3 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < p3 {
		goto ao
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = p4
	if p4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
ao:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[55])))
	e8 = Fn8944(m, IT, ck, ck, ck, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	if e8 == 0 {
		g5 = 0
		c = g5
		d = 23
		e = g5
		f = g5
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e8
	p5 = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[23])))
	IV = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[55])))
	IW = m.Env.PyDict_SetItem(m, IU, IV, e8)
	a = m.M
	if !(0 <= IW) {
		g6 = 0
		c = g6
		d = 23
		e = g6
		f = g6
		g = o
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p6 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < p6 {
		goto ap
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = p7
	if p7 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
ap:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cl
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[56])))
	e9 = Fn8944(m, IY, cl, cl, cl, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e9
	if e9 == 0 {
		g8 = 0
		c = g8
		d = 24
		e = g8
		f = g8
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	p8 = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[23])))
	I0 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[56])))
	I1 = m.Env.PyDict_SetItem(m, IZ, I0, e9)
	a = m.M
	if !(0 <= I1) {
		g9 = 0
		c = g9
		d = 24
		e = g9
		f = g9
		g = o
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < p9 {
		goto aq
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = qa
	if qa != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
aq:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[57])))
	fa = Fn8944(m, I3, cm, cm, cm, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fa
	if fa == 0 {
		hb = 0
		c = hb
		d = 25
		e = hb
		f = hb
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	qb = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[23])))
	I5 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[57])))
	I6 = m.Env.PyDict_SetItem(m, I4, I5, fa)
	a = m.M
	if !(0 <= I6) {
		hc = 0
		c = hc
		d = 25
		e = hc
		f = hc
		g = o
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qc = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < qc {
		goto ar
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = qd
	if qd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ar:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[58])))
	fb = Fn8944(m, I8, cn, cn, cn, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	if fb == 0 {
		he = 0
		c = he
		d = 26
		e = he
		f = he
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fb
	qe = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[23])))
	Ja = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[58])))
	Jb = m.Env.PyDict_SetItem(m, I9, Ja, fb)
	a = m.M
	if !(0 <= Jb) {
		hf = 0
		c = hf
		d = 26
		e = hf
		f = hf
		g = o
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qf = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < qf {
		goto as
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = qg
	if qg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
as:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[59])))
	fc = Fn8944(m, Jd, co, co, co, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fc
	if fc == 0 {
		hh = 0
		c = hh
		d = 27
		e = hh
		f = hh
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	qh = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[23])))
	Jf = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[59])))
	Jg = m.Env.PyDict_SetItem(m, Je, Jf, fc)
	a = m.M
	if !(0 <= Jg) {
		hi = 0
		c = hi
		d = 27
		e = hi
		f = hi
		g = o
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qi = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < qi {
		goto at
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = qj
	if qj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
at:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[60])))
	fd = Fn8944(m, Ji, cp, cp, cp, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fd
	if fd == 0 {
		hk = 0
		c = hk
		d = 28
		e = hk
		f = hk
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fd
	qk = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[23])))
	Jk = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[60])))
	Jl = m.Env.PyDict_SetItem(m, Jj, Jk, fd)
	a = m.M
	if !(0 <= Jl) {
		hl = 0
		c = hl
		d = 28
		e = hl
		f = hl
		g = o
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ql = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < ql {
		goto au
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = qm
	if qm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
au:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	Jm = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[61])))
	fe = Fn8944(m, Jn, cq, cq, cq, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	if fe == 0 {
		hn = 0
		c = hn
		d = 29
		e = hn
		f = hn
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	qn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[23])))
	Jp = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[61])))
	Jq = m.Env.PyDict_SetItem(m, Jo, Jp, fe)
	a = m.M
	if !(0 <= Jq) {
		ho = 0
		c = ho
		d = 29
		e = ho
		f = ho
		g = o
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qo = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < qo {
		goto av
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = qp
	if qp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
av:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[62])))
	ff = Fn8944(m, Js, cr, cr, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	if ff == 0 {
		hq = 0
		c = hq
		d = 30
		e = hq
		f = hq
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ff
	qq = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[23])))
	Ju = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[62])))
	Jv = m.Env.PyDict_SetItem(m, Jt, Ju, ff)
	a = m.M
	if !(0 <= Jv) {
		hr = 0
		c = hr
		d = 30
		e = hr
		f = hr
		g = o
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qr = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qr {
		goto aw
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = qs
	if qs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
aw:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cs
	Jw = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[63])))
	fg = Fn8944(m, Jx, cs, cs, cs, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fg
	if fg == 0 {
		ht = 0
		c = ht
		d = 31
		e = ht
		f = ht
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fg
	qt = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[23])))
	Jz = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[63])))
	JA = m.Env.PyDict_SetItem(m, Jy, Jz, fg)
	a = m.M
	if !(0 <= JA) {
		hu = 0
		c = hu
		d = 31
		e = hu
		f = hu
		g = o
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qu = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qu {
		goto ax
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = qv
	if qv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ax:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	JB = m.G1
	JC = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[64])))
	fh = Fn8944(m, JC, ct, ct, ct, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fh
	if fh == 0 {
		hw = 0
		c = hw
		d = 32
		e = hw
		f = hw
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fh
	qw = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[23])))
	JE = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[64])))
	JF = m.Env.PyDict_SetItem(m, JD, JE, fh)
	a = m.M
	if !(0 <= JF) {
		hx = 0
		c = hx
		d = 32
		e = hx
		f = hx
		g = o
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qx = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qx {
		goto ay
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qy
	if qy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
ay:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	JG = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[65])))
	fi = Fn8944(m, JH, cu, cu, cu, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if fi == 0 {
		hz = 0
		c = hz
		d = 33
		e = hz
		f = hz
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fi
	qz = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[23])))
	JJ = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[65])))
	JK = m.Env.PyDict_SetItem(m, JI, JJ, fi)
	a = m.M
	if !(0 <= JK) {
		hA = 0
		c = hA
		d = 33
		e = hA
		f = hA
		g = o
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qA = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qA {
		goto az
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qB
	if qB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
az:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bQ
	cv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8945(m, cv, b+60, b+52, b+48)
	a = m.M
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[66])))
	hC = Fn8944(m, JM, bQ, bQ, bQ, bQ)
	a = m.M
	if hC == bQ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	qC = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[23])))
	JO = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[66])))
	JP = m.Env.PyDict_SetItem(m, JN, JO, hC)
	a = m.M
	if JP < 0 {
		goto aA
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qD = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < qD {
		goto aB
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = qE
	if qE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
aB:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn8899(m, JQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hE
	JR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn8899(m, JR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hE
	JS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8899(m, JS)
	a = m.M
ej:
	hH = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ka
	cw = 1
	Kb = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[68])))
	Kc = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[69])))
	fk = Fn8944(m, Kb, b+64, cw, Kc, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fk
	hI = 40
	hJ = 0
	if fk == hJ {
		q = hI
		r = hJ
		s = cw
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fk
	Kd = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[67])))
	bR = Fn8950(m, fk, qG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	if bR == 0 {
		E = hI
		F = hJ
		G = cw
		goto e
	}
	fl = 0
	Ke = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[23])))
	Kg = m.Env.PyDict_SetItem(m, Kf, qG, bR)
	a = m.M
	if Kg < fl {
		c = fl
		d = hI
		e = fl
		f = fl
		g = cw
		goto a
	}
	qH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qH {
		goto aC
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qI
	if qI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qJ = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < qJ {
		goto aD
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = qK
	if qK != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
aD:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qL
	hM = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kh
	cx = 1
	Ki = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[68])))
	Kj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[69])))
	fm = Fn8944(m, Ki, b+64, cx, Kj, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fm
	hN = 41
	if fm == qL {
		q = hN
		r = hK
		s = cx
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fm
	Kk = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[70])))
	bS = Fn8950(m, fm, qM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bS
	if bS == 0 {
		E = hN
		F = hK
		G = cx
		goto e
	}
	fn = 0
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[23])))
	Kn = m.Env.PyDict_SetItem(m, Km, qM, bS)
	a = m.M
	if Kn < fn {
		c = fn
		d = hN
		e = fn
		f = fn
		g = cx
		goto a
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qN {
		goto aE
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qO
	if qO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aE:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qP = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < qP {
		goto aF
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = qQ
	if qQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
aF:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qR
	hQ = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ko
	cy = 1
	Kp = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[68])))
	Kq = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[69])))
	fo = Fn8944(m, Kp, b+64, cy, Kq, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo
	hR = 42
	if fo == qR {
		q = hR
		r = hO
		s = cy
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fo
	Kr = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[71])))
	bT = Fn8950(m, fo, qS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	if bT == 0 {
		E = hR
		F = hO
		G = cy
		goto e
	}
	fp = 0
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[23])))
	Ku = m.Env.PyDict_SetItem(m, Kt, qS, bT)
	a = m.M
	if Ku < fp {
		c = fp
		d = hR
		e = fp
		f = fp
		g = cy
		goto a
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qT {
		goto aG
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qU
	if qU != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aG:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qV = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < qV {
		goto aH
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = qW
	if qW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
aH:
	qX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qX
	hU = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Kv
	cz = 1
	Kw = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[68])))
	Kx = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[69])))
	fq = Fn8944(m, Kw, b+64, cz, Kx, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fq
	hV = 43
	if fq == qX {
		q = hV
		r = hS
		s = cz
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fq
	Ky = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[72])))
	bU = Fn8950(m, fq, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	if bU == 0 {
		E = hV
		F = hS
		G = cz
		goto e
	}
	fr = 0
	Kz = m.G1
	KA = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[23])))
	KB = m.Env.PyDict_SetItem(m, KA, qY, bU)
	a = m.M
	if KB < fr {
		c = fr
		d = hV
		e = fr
		f = fr
		g = cz
		goto a
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qZ {
		goto aI
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = q0
	if q0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aI:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q1 = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < q1 {
		goto aJ
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = q2
	if q2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
aJ:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q3
	hY = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KC
	cA = 1
	KD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[68])))
	KE = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[69])))
	fs = Fn8944(m, KD, b+64, cA, KE, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	hZ = 44
	if fs == q3 {
		q = hZ
		r = hW
		s = cA
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fs
	KF = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[73])))
	bV = Fn8950(m, fs, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	if bV == 0 {
		E = hZ
		F = hW
		G = cA
		goto e
	}
	ft = 0
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[23])))
	KI = m.Env.PyDict_SetItem(m, KH, q4, bV)
	a = m.M
	if KI < ft {
		c = ft
		d = hZ
		e = ft
		f = ft
		g = cA
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < q5 {
		goto aK
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = q6
	if q6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aK:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q7 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < q7 {
		goto aL
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = q8
	if q8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
aL:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q9
	h2 = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KJ
	cB = 1
	KK = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[68])))
	KL = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[69])))
	fu = Fn8944(m, KK, b+64, cB, KL, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fu
	h3 = 45
	if fu == q9 {
		q = h3
		r = h0
		s = cB
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fu
	KM = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[74])))
	bW = Fn8950(m, fu, ra)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bW
	if bW == 0 {
		E = h3
		F = h0
		G = cB
		goto e
	}
	fv = 0
	KN = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[23])))
	KP = m.Env.PyDict_SetItem(m, KO, ra, bW)
	a = m.M
	if KP < fv {
		c = fv
		d = h3
		e = fv
		f = fv
		g = cB
		goto a
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < rb {
		goto aM
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = rc
	if rc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aM:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rd = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < rd {
		goto aN
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = re
	if re != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
aN:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rf
	h6 = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KQ
	cC = 1
	KR = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[68])))
	KS = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[69])))
	fw = Fn8944(m, KR, b+64, cC, KS, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fw
	h7 = 46
	if fw == rf {
		q = h7
		r = h4
		s = cC
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fw
	KT = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[75])))
	bX = Fn8950(m, fw, rg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bX
	if bX == 0 {
		E = h7
		F = h4
		G = cC
		goto e
	}
	fx = 0
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[23])))
	KW = m.Env.PyDict_SetItem(m, KV, rg, bX)
	a = m.M
	if KW < fx {
		c = fx
		d = h7
		e = fx
		f = fx
		g = cC
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rh {
		goto aO
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ri
	if ri != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aO:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rj = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < rj {
		goto aP
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = rk
	if rk != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
aP:
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rl
	ia = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = KX
	cD = 1
	KY = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[68])))
	KZ = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[69])))
	fy = Fn8944(m, KY, b+64, cD, KZ, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fy
	ib = 47
	if fy == rl {
		q = ib
		r = h8
		s = cD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fy
	K0 = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[76])))
	bY = Fn8950(m, fy, rm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if bY == 0 {
		E = ib
		F = h8
		G = cD
		goto e
	}
	fz = 0
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[23])))
	K3 = m.Env.PyDict_SetItem(m, K2, rm, bY)
	a = m.M
	if K3 < fz {
		c = fz
		d = ib
		e = fz
		f = fz
		g = cD
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rn {
		goto aQ
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ro
	if ro != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aQ:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rp = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < rp {
		goto aR
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = rq
	if rq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
aR:
	rr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rr
	ie = m.G1
	K4 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K4
	cE = 1
	K5 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[68])))
	K6 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[69])))
	fA = Fn8944(m, K5, b+64, cE, K6, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fA
	ig = 48
	if fA == rr {
		q = ig
		r = ic
		s = cE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fA
	K7 = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[77])))
	bZ = Fn8950(m, fA, rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bZ
	if bZ == 0 {
		E = ig
		F = ic
		G = cE
		goto e
	}
	fB = 0
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[23])))
	La = m.Env.PyDict_SetItem(m, K9, rs, bZ)
	a = m.M
	if La < fB {
		c = fB
		d = ig
		e = fB
		f = fB
		g = cE
		goto a
	}
	rt = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rt {
		goto aS
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ru
	if ru != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < rv {
		goto aT
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = rw
	if rw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
aT:
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rx
	ij = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lb
	cF = 1
	Lc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[68])))
	Ld = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[69])))
	fC = Fn8944(m, Lc, b+64, cF, Ld, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fC
	ik = 49
	if fC == rx {
		q = ik
		r = ih
		s = cF
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fC
	Le = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[78])))
	b0 = Fn8950(m, fC, ry)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	if b0 == 0 {
		E = ik
		F = ih
		G = cF
		goto e
	}
	fD = 0
	Lf = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[23])))
	Lh = m.Env.PyDict_SetItem(m, Lg, ry, b0)
	a = m.M
	if Lh < fD {
		c = fD
		d = ik
		e = fD
		f = fD
		g = cF
		goto a
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rz {
		goto aU
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rA
	if rA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aU:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = il
	im = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rB = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < rB {
		goto aV
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = rC
	if rC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
aV:
	rD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rD
	in = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Li
	cG = 1
	Lj = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[68])))
	Lk = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[69])))
	fE = Fn8944(m, Lj, b+64, cG, Lk, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	io = 50
	if fE == rD {
		q = io
		r = il
		s = cG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fE
	Ll = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[79])))
	b1 = Fn8950(m, fE, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b1
	if b1 == 0 {
		E = io
		F = il
		G = cG
		goto e
	}
	fF = 0
	Lm = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[23])))
	Lo = m.Env.PyDict_SetItem(m, Ln, rE, b1)
	a = m.M
	if Lo < fF {
		c = fF
		d = io
		e = fF
		f = fF
		g = cG
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < rF {
		goto aW
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = rG
	if rG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aW:
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rH = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < rH {
		goto aX
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = rI
	if rI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
aX:
	rJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rJ
	ir = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lp
	cH = 1
	Lq = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[68])))
	Lr = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[69])))
	fG = Fn8944(m, Lq, b+64, cH, Lr, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	is = 51
	if fG == rJ {
		q = is
		r = ip
		s = cH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fG
	Ls = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[80])))
	b2 = Fn8950(m, fG, rK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b2
	if b2 == 0 {
		E = is
		F = ip
		G = cH
		goto e
	}
	fH = 0
	Lt = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[23])))
	Lv = m.Env.PyDict_SetItem(m, Lu, rK, b2)
	a = m.M
	if Lv < fH {
		c = fH
		d = is
		e = fH
		f = fH
		g = cH
		goto a
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < rL {
		goto aY
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = rM
	if rM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aY:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rN = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rN {
		goto aZ
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = rO
	if rO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
aZ:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rP
	iv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Lw
	p = 1
	Lx = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[82])))
	Ly = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[83])))
	fI = Fn8944(m, Lx, b+64, p, Ly, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fI
	iw = 52
	if fI == rP {
		q = iw
		r = it
		s = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fI
	Lz = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Lz)+uint32(_consts[81])))
	b3 = Fn8950(m, fI, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	if b3 == 0 {
		E = iw
		F = it
		G = p
		goto e
	}
	LA = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[23])))
	LC = m.Env.PyDict_SetItem(m, LB, rQ, b3)
	a = m.M
	if LC < 0 {
		F3 = iw
		goto a0
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rR {
		goto a1
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = rS
	if rS != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
a1:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rT
	ix = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rU = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < rU {
		goto a2
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = rV
	if rV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
a2:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rW
	iy = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[23])))
	LE = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[84])))
	LF = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[85])))
	LG = m.Env.PyDict_SetItem(m, LD, LE, LF)
	a = m.M
	if rW <= LG {
		goto ek
	}
	q = 55
	r = rT
	s = p
d:
	F6 = 0
	c = F6
	d = q
	e = r
	f = F6
	g = s
	goto a
aA:
	JT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8899(m, JT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	JU = m.G3
	JV = *(*int32)(unsafe.Add(a, uint32(JU)))
	JW = Fn8946(m, cv, JV)
	a = m.M
	if JW != 0 {
		goto el
	}
	qF = 36
em:
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8949(m, cv, J1, J2, J3)
	a = m.M
	hF = 0
	c = hF
	d = qF
	e = hF
	f = hF
	g = o
	goto a
en:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn8899(m, J4)
	a = m.M
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8899(m, J5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hG
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn8899(m, J6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	J7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8949(m, cv, J7, J8, J9)
	a = m.M
	goto ej
el:
	fj = m.G1
	Fn8947(m, fj+20861, 36, fj+967)
	a = m.M
	Fn8948(m, cv, b+56, b+44, b+40)
	a = m.M
	JX = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[23])))
	JY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[66])))
	JZ = m.G5
	J0 = m.Env.PyDict_SetItem(m, JX, JY, JZ)
	a = m.M
	if 0 <= J0 {
		goto en
	}
	qF = 38
	goto em
e:
	F5 = 0
	c = F5
	d = E
	e = F
	f = F5
	g = G
	goto a
o:
	F4 = 0
	c = b5
	d = b6
	e = F4
	f = F4
	g = b7
	goto a
a0:
	b5 = 0
	b6 = F3
	b7 = p
	goto o
ek:
	rX = 0
	iz = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[23])))
	LI = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[86])))
	LJ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[36])))
	LK = m.Env.PyDict_SetItem(m, LH, LI, LJ)
	a = m.M
	if !(rX <= LK) {
		q = 60
		r = rX
		s = p
		goto d
	}
	fJ = 0
	iA = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[23])))
	LM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[87])))
	LN = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[31])))
	LO = m.Env.PyDict_SetItem(m, LL, LM, LN)
	a = m.M
	if !(fJ <= LO) {
		q = 64
		r = fJ
		s = p
		goto d
	}
	LP = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[57])))
	iB = Fn8951(m, LQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iB
	iC = 67
	if iB == 0 {
		q = iC
		r = fJ
		s = p
		goto d
	}
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[88])))
	rY = m.Env.PyObject_HasAttrWithError(m, iB, LS)
	a = m.M
	if rY == -1 {
		E = iC
		F = fJ
		G = p
		goto e
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rZ = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < rZ {
		goto a3
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = r0
	if r0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
a3:
	LT = m.G30
	LU = m.G31
	if rY != 0 {
		goto eo
	}
	cI = LT
ep:
	r1 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < r1 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = r1 + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cI
	r2 = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[23])))
	LW = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[89])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, cI)
	a = m.M
	if LX < 0 {
		F3 = iC
		goto a0
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r3 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < r3 {
		goto a4
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = r4
	if r4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
a4:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iF
	iG = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[23])))
	LZ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[90])))
	L0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[38])))
	L3 = m.Env.PyDict_SetItem(m, LY, LZ, L0)
	a = m.M
	if iF <= L3 {
		goto er
	}
	q = 70
	r = iF
	s = p
	goto d
eo:
	cI = LU
	goto ep
er:
	cJ = m.G1
	r5 = 0
	L4 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[91])))
	L6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[92])))
	Ma = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
	Mb = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[93])))
	iH = Fn8952(m, cJ+804480, r5, L4, r5, L6, Ma, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iH
	if iH == 0 {
		iI = 0
		c = iI
		d = 73
		e = iI
		f = iI
		g = p
		goto a
	}
	Mc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iH)
	a = m.M
	r6 = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[23])))
	Me = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[91])))
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mg = m.Env.PyDict_SetItem(m, Md, Me, Mf)
	a = m.M
	if !(0 <= Mg) {
		iJ = 0
		c = iJ
		d = 73
		e = iJ
		f = iJ
		g = p
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r7 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < r7 {
		goto a5
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = r8
	if r8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
a5:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iL
	cK = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[94])))
	Mi = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[92])))
	Mj = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[23])))
	Mk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[95])))
	iM = Fn8952(m, cK+804496, iL, Mh, iL, Mi, Mj, Mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iM
	if iM == 0 {
		iN = 0
		c = iN
		d = 82
		e = iN
		f = iN
		g = p
		goto a
	}
	Ml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iM)
	a = m.M
	r9 = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[23])))
	Mn = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[94])))
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Mp = m.Env.PyDict_SetItem(m, Mm, Mn, Mo)
	a = m.M
	if !(0 <= Mp) {
		iO = 0
		c = iO
		d = 82
		e = iO
		f = iO
		g = p
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sa = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < sa {
		goto a6
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = sb
	if sb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
a6:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iQ
	cL = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[96])))
	Mr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[92])))
	Ms = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[23])))
	Mt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[97])))
	iR = Fn8952(m, cL+804512, iQ, Mq, iQ, Mr, Ms, Mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iR
	if iR == 0 {
		iS = 0
		c = iS
		d = 91
		e = iS
		f = iS
		g = p
		goto a
	}
	Mu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iR)
	a = m.M
	sc = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[23])))
	Mw = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[96])))
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	My = m.Env.PyDict_SetItem(m, Mv, Mw, Mx)
	a = m.M
	if !(0 <= My) {
		iT = 0
		c = iT
		d = 91
		e = iT
		f = iT
		g = p
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sd = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < sd {
		goto a7
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = se
	if se != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
a7:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iV
	cM = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[98])))
	MA = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[92])))
	MB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[23])))
	MC = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[99])))
	iW = Fn8952(m, cM+804528, iV, Mz, iV, MA, MB, MC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iW
	if iW == 0 {
		iX = 0
		c = iX
		d = 102
		e = iX
		f = iX
		g = p
		goto a
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	ME = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(sf)+64)) = iY
	sg = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < sg {
		sh = sf
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = sg + 1
	MF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sh = MF
es:
	si = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[23])))
	MH = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[98])))
	MI = m.Env.PyDict_SetItem(m, MG, MH, sh)
	a = m.M
	if !(0 <= MI) {
		iZ = 0
		c = iZ
		d = 102
		e = iZ
		f = iZ
		g = p
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sj = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < sj {
		goto a8
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = sk
	if sk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
a8:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i1
	cN = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[101])))
	MK = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[92])))
	ML = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[23])))
	MM = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[102])))
	i2 = Fn8952(m, cN+804544, i1, MJ, i1, MK, ML, MM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i2
	if i2 == 0 {
		i3 = 0
		c = i3
		d = 161
		e = i3
		f = i3
		g = p
		goto a
	}
	MN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	MO = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i4 = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(sl)+64)) = i4
	sm = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < sm {
		sn = sl
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = sm + 1
	MP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sn = MP
et:
	so = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[23])))
	MR = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[101])))
	MS = m.Env.PyDict_SetItem(m, MQ, MR, sn)
	a = m.M
	if !(0 <= MS) {
		i5 = 0
		c = i5
		d = 161
		e = i5
		f = i5
		g = p
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sp = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < sp {
		goto a9
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = sq
	if sq != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
a9:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i7
	cO = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[104])))
	MU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[92])))
	MV = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[23])))
	MW = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[105])))
	i8 = Fn8952(m, cO+804560, i7, MT, i7, MU, MV, MW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i8
	if i8 == 0 {
		i9 = 0
		c = i9
		d = 183
		e = i9
		f = i9
		g = p
		goto a
	}
	MX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i8)
	a = m.M
	sr = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[23])))
	MZ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[104])))
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	M1 = m.Env.PyDict_SetItem(m, MY, MZ, M0)
	a = m.M
	if !(0 <= M1) {
		ja = 0
		c = ja
		d = 183
		e = ja
		f = ja
		g = p
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ss = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < ss {
		goto ba
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = st
	if st != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
ba:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fK
	M2 = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[57])))
	jc = Fn8951(m, M3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jc
	su = 193
	if jc == fK {
		q = su
		r = fK
		s = p
		goto d
	}
	M4 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[106])))
	sv = m.Env.PyObject_HasAttrWithError(m, jc, M5)
	a = m.M
	if sv == -1 {
		sw = 0
		c = sw
		d = su
		e = fK
		f = sw
		g = p
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sx = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < sx {
		goto bb
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = sy
	if sy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
bb:
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sz
	je = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[23])))
	sB = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[92])))
	sC = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[107])))
	if sv == sz {
		goto eu
	}
	sD = m.G1
	sE = 0
	M6 = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[108])))
	jf = Fn8952(m, sD+804576, sE, sC, sE, sB, sA, M6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if jf != 0 {
		goto ev
	}
	jg = 0
	c = jg
	d = 194
	e = jg
	f = jg
	g = p
	goto a
q:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jn
	cP = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[109])))
	Nj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[92])))
	Nk = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[23])))
	Nl = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[110])))
	jo = Fn8952(m, cP+804608, jn, Ni, jn, Nj, Nk, Nl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	if jo != 0 {
		goto ew
	}
	jp = 0
	c = jp
	d = 204
	e = jp
	f = jp
	g = p
	goto a
bc:
	m.Env.X_Py_Dealloc(m, sN)
	a = m.M
	goto q
eu:
	sI = m.G1
	sJ = 0
	Nc = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[111])))
	jj = Fn8952(m, sI+804592, sJ, sC, sJ, sB, sA, Nc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jj
	if jj != 0 {
		goto ex
	}
	jk = 0
	c = jk
	d = 200
	e = jk
	f = jk
	g = p
	goto a
ev:
	M7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jf)
	a = m.M
	sF = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[23])))
	M9 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[107])))
	Na = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nb = m.Env.PyDict_SetItem(m, M8, M9, Na)
	a = m.M
	if !(0 <= Nb) {
		jh = 0
		c = jh
		d = 194
		e = jh
		f = jh
		g = p
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sG = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < sG {
		goto q
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = sH
	if sH == 0 {
		sN = ji
		goto bc
	}
	goto q
ex:
	Nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jj)
	a = m.M
	sK = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[23])))
	Nf = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[107])))
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nh = m.Env.PyDict_SetItem(m, Ne, Nf, Ng)
	a = m.M
	if !(0 <= Nh) {
		jl = 0
		c = jl
		d = 200
		e = jl
		f = jl
		g = p
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < sL {
		goto q
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = sM
	if sM != 0 {
		goto q
	}
	sN = jm
	goto bc
ew:
	Nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	sO = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[23])))
	No = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[109])))
	Np = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Nq = m.Env.PyDict_SetItem(m, Nn, No, Np)
	a = m.M
	if !(0 <= Nq) {
		jq = 0
		c = jq
		d = 204
		e = jq
		f = jq
		g = p
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sP = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < sP {
		goto bd
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = sQ
	if sQ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
bd:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fL
	Nr = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[74])))
	cQ = Fn8951(m, Ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	js = 209
	if cQ == fL {
		q = js
		r = fL
		s = p
		goto d
	}
	Nt = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(Nt)+uint32(_consts[112])))
	Nu = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(Nu)+72))
	if sS == 0 {
		goto ey
	}
	Nv = m.T0[sS].(func(*base.Module, int32, int32) int32)(m, cQ, sR)
	a = m.M
	bC = Nv
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	if bC == 0 {
		E = js
		F = fL
		G = p
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sT = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < sT {
		goto be
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = sU
	if sU != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
be:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	sV = 1
	sW = m.Env.PyTuple_FromArray(m, b+64, sV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sW
	if sW == cR {
		c = cR
		d = js
		e = cR
		f = cR
		g = sV
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < sX {
		goto bf
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = sY
	if sY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bf:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bD
	sZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sZ {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = sZ + 1
eA:
	s0 = Fn8953(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	if s0 != 0 {
		goto eB
	}
	ub = 209
	uc = 0
eC:
	FQ = ub
	FR = uc
	FS = 1
eD:
	FT = 0
	b8 = FT
	nR = FQ
	b9 = FT
	ca = FR
	nS = FS
	goto V
ey:
	Nw = m.Env.PyObject_GetAttr(m, cQ, sR)
	a = m.M
	bC = Nw
	goto ez
bg:
	c = k
	d = 210
	e = F2
	f = 0
	g = J
	goto a
bh:
	c = k
	d = 224
	e = F1
	f = 0
	g = J
	goto a
bi:
	c = k
	d = 232
	e = F0
	f = 0
	g = J
	goto a
bj:
	c = k
	d = 247
	e = FZ
	f = 0
	g = J
	goto a
bk:
	c = k
	d = 252
	e = FY
	f = 0
	g = J
	goto a
bl:
	c = k
	d = 258
	e = FX
	f = 0
	g = J
	goto a
bm:
	c = k
	d = 261
	e = FW
	f = 0
	g = J
	goto a
bn:
	c = k
	d = 264
	e = FV
	f = 0
	g = J
	goto a
bo:
	c = k
	d = fM
	e = FU
	f = 0
	g = J
	goto a
eE:
	Pg = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[113])))
	Ph = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ue = *(*int32)(unsafe.Add(a, uint32(Ph)+72))
	if ue == 0 {
		goto eF
	}
	Pi = m.T0[ue].(func(*base.Module, int32, int32) int32)(m, c7, ud)
	a = m.M
	bF = Pi
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
	if bF != 0 {
		goto eH
	}
	q = 277
	r = 0
	s = 1
	goto d
eB:
	s1 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < s1 {
		goto bp
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = s2
	if s2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bp:
	Nx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = Fn8954(m, Nx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	J = 1
	fM = 209
	ju = 0
	if bE == ju {
		q = fM
		r = ju
		s = J
		goto d
	}
	s3 = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[114])))
	Nz = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[92])))
	k = Fn8955(m, bE, Ny, s4, s4, Nz)
	a = m.M
	if k == 0 {
		E = fM
		F = ju
		G = J
		goto e
	}
	NA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NA == jv {
		fN = jv
		goto bq
	}
	s5 = 0
	NB = m.G1
	NC = m.Env.PyDict_SetItemString(m, k, NB+104743, jv)
	a = m.M
	if s5 <= NC {
		goto eI
	}
	c = k
	d = fM
	e = s5
	f = 0
	g = J
	goto a
bq:
	s6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < s6 {
		goto br
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = s7
	if s7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
br:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	cT = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[115])))
	NF = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[92])))
	NG = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[23])))
	NH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[116])))
	jw = Fn8952(m, cT+804624, cS, NE, cS, NF, NG, NH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jw
	if jw == cS {
		F2 = cS
		goto bg
	}
	NI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jw)
	a = m.M
	NJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	NK = m.G9
	NL = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[117])))
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NJ != NK {
		goto eJ
	}
	NM = m.Env.PyDict_SetItem(m, k, s8, s9)
	a = m.M
	ta = NM
eK:
	tb = 0
	if ta < tb {
		F2 = tb
		goto bg
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tc = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < tc {
		goto bs
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = td
	if td != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
bs:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fO
	cU = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[118])))
	NP = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[92])))
	NQ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
	NR = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[119])))
	jy = Fn8952(m, cU+804640, 8, NO, fO, NP, NQ, NR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jy
	if jy == fO {
		F1 = fO
		goto bh
	}
	NS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jy)
	a = m.M
	NT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	NU = m.G9
	NV = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(NV)+uint32(_consts[120])))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if NT != NU {
		goto eL
	}
	NW = m.Env.PyDict_SetItem(m, k, te, tf)
	a = m.M
	tg = NW
eM:
	th = 0
	if tg < th {
		F1 = th
		goto bh
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ti = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < ti {
		goto bt
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = tj
	if tj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
bt:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	cW = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	NZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[92])))
	N0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[23])))
	N1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[122])))
	jA = Fn8952(m, cW+804656, cV, NY, cV, NZ, N0, N1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jA
	if jA == cV {
		F0 = cV
		goto bi
	}
	N2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jA)
	a = m.M
	N3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N4 = m.G9
	N5 = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[123])))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N3 != N4 {
		goto eN
	}
	N6 = m.Env.PyDict_SetItem(m, k, tk, tl)
	a = m.M
	tm = N6
eO:
	tn = 0
	if tm < tn {
		F0 = tn
		goto bi
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	to = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < to {
		goto bu
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = tp
	if tp != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
bu:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fP
	cX = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[124])))
	N9 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[92])))
	Oa = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[23])))
	Ob = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[125])))
	jC = Fn8952(m, cX+804672, fP, N8, fP, N9, Oa, Ob)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jC
	if jC != 0 {
		goto eP
	}
	c = k
	d = 236
	e = fP
	f = 0
	g = J
	goto a
eI:
	ND = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fN = ND
	goto bq
eJ:
	NN = m.Env.PyObject_SetItem(m, k, s8, s9)
	a = m.M
	ta = NN
	goto eK
eL:
	NX = m.Env.PyObject_SetItem(m, k, te, tf)
	a = m.M
	tg = NX
	goto eM
eN:
	N7 = m.Env.PyObject_SetItem(m, k, tk, tl)
	a = m.M
	tm = N7
	goto eO
eP:
	Oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jC)
	a = m.M
	Od = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oe = m.G9
	Of = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[126])))
	tr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Od != Oe {
		goto eQ
	}
	Og = m.Env.PyDict_SetItem(m, k, tq, tr)
	a = m.M
	ts = Og
eR:
	tt = 0
	if tt <= ts {
		goto eS
	}
	c = k
	d = 236
	e = tt
	f = 0
	g = J
	goto a
eQ:
	Oh = m.Env.PyObject_SetItem(m, k, tq, tr)
	a = m.M
	ts = Oh
	goto eR
eS:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tu = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < tu {
		goto bv
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = tv
	if tv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
bv:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cY
	cZ = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[127])))
	Oj = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[92])))
	Ok = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[23])))
	Ol = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[128])))
	jE = Fn8952(m, cZ+804688, cY, Oi, cY, Oj, Ok, Ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jE
	if jE == cY {
		FZ = cY
		goto bj
	}
	Om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	On = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oo = m.G9
	Op = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[129])))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if On != Oo {
		goto eT
	}
	Oq = m.Env.PyDict_SetItem(m, k, tw, tx)
	a = m.M
	ty = Oq
eU:
	tz = 0
	if ty < tz {
		FZ = tz
		goto bj
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tA = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < tA {
		goto bw
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = tB
	if tB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
bw:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c0
	c1 = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[130])))
	Ot = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[92])))
	Ou = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[23])))
	Ov = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[131])))
	jG = Fn8952(m, c1+804704, c0, Os, c0, Ot, Ou, Ov)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jG
	if jG == c0 {
		FY = c0
		goto bk
	}
	Ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jG)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Oy = m.G9
	Oz = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[132])))
	tD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Ox != Oy {
		goto eV
	}
	OA = m.Env.PyDict_SetItem(m, k, tC, tD)
	a = m.M
	tE = OA
eW:
	tF = 0
	if tE < tF {
		FY = tF
		goto bk
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tG = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < tG {
		goto bx
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = tH
	if tH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
bx:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c2
	c3 = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[133])))
	OD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[92])))
	OE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[23])))
	OF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[134])))
	jI = Fn8952(m, c3+804720, c2, OC, c2, OD, OE, OF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jI
	if jI == c2 {
		FX = c2
		goto bl
	}
	OG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jI)
	a = m.M
	OH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	OI = m.G9
	OJ = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[135])))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if OH != OI {
		goto eX
	}
	OK = m.Env.PyDict_SetItem(m, k, tI, tJ)
	a = m.M
	tK = OK
eY:
	tL = 0
	if tK < tL {
		FX = tL
		goto bl
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tM = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < tM {
		goto by
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = tN
	if tN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
by:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[136])))
	ON = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[92])))
	OO = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[23])))
	OP = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[137])))
	jK = Fn8952(m, c5+804736, c4, OM, c4, ON, OO, OP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jK
	if jK == c4 {
		FW = c4
		goto bm
	}
	OQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jK)
	a = m.M
	OR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	OS = m.G9
	OT = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[138])))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if OR != OS {
		goto eZ
	}
	OU = m.Env.PyDict_SetItem(m, k, tO, tP)
	a = m.M
	tQ = OU
e0:
	tR = 0
	if tQ < tR {
		FW = tR
		goto bm
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tS = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < tS {
		goto bz
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = tT
	if tT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
bz:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fQ
	c6 = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[139])))
	OX = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[92])))
	OY = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[23])))
	OZ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[140])))
	jM = Fn8952(m, c6+804752, 8, OW, fQ, OX, OY, OZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jM
	if jM == fQ {
		FV = fQ
		goto bn
	}
	O0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jM)
	a = m.M
	O1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O2 = m.G9
	O3 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[141])))
	tV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if O1 != O2 {
		goto e1
	}
	O4 = m.Env.PyDict_SetItem(m, k, tU, tV)
	a = m.M
	tW = O4
e2:
	tX = 0
	if tW < tX {
		FV = tX
		goto bn
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tY = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < tY {
		goto bA
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = tZ
	if tZ != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
bA:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jO
	O6 = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[114])))
	O8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jP = Fn8956(m, bE, O7, O8, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jP
	if jP == jO {
		FU = jO
		goto bo
	}
	O9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jP)
	a = m.M
	t0 = 0
	t1 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[23])))
	Pb = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[114])))
	Pc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pd = m.Env.PyDict_SetItem(m, Pa, Pb, Pc)
	a = m.M
	if Pd < t0 {
		FU = t0
		goto bo
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t2 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < t2 {
		goto bB
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = t3
	if t3 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, jQ)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t4 {
		goto bC
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t5
	if t5 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bC:
	t6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < t6 {
		goto bD
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = t7
	if t7 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bD:
	t8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t8
	jR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t9 = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < t9 {
		goto bE
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = ua
	if ua != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Pe = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[71])))
	c7 = Fn8951(m, Pf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	if c7 != 0 {
		goto eE
	}
	ub = 277
	uc = t8
	goto eC
eT:
	Or = m.Env.PyObject_SetItem(m, k, tw, tx)
	a = m.M
	ty = Or
	goto eU
eV:
	OB = m.Env.PyObject_SetItem(m, k, tC, tD)
	a = m.M
	tE = OB
	goto eW
eX:
	OL = m.Env.PyObject_SetItem(m, k, tI, tJ)
	a = m.M
	tK = OL
	goto eY
eZ:
	OV = m.Env.PyObject_SetItem(m, k, tO, tP)
	a = m.M
	tQ = OV
	goto e0
e1:
	O5 = m.Env.PyObject_SetItem(m, k, tU, tV)
	a = m.M
	tW = O5
	goto e2
eF:
	Pj = m.Env.PyObject_GetAttr(m, c7, ud)
	a = m.M
	bF = Pj
	goto eG
eH:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uf = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < uf {
		goto bF
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = ug
	if ug != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
bF:
	uh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	ui = 1
	uj = m.Env.PyTuple_FromArray(m, b+64, ui)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uj
	if uj == 0 {
		FQ = 277
		FR = uh
		FS = ui
		goto eD
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < uk {
		goto bG
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ul
	if ul != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bG:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	um = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < um {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = um + 1
e3:
	fR = 1
	fS = 277
	jT = 0
	l = Fn8953(m, bG)
	a = m.M
	if l == 0 {
		un = 0
		c = un
		d = fS
		e = jT
		f = un
		g = fR
		goto a
	}
	uo = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < uo {
		goto bH
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = up
	if up != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bH:
	bH = Fn8954(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	if bH == 0 {
		gj = fS
		gk = jT
		gl = fR
		goto u
	}
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[142])))
	Pk = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[92])))
	jU = Fn8955(m, bH, l, ur, ur, Pk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jU
	if jU == 0 {
		gj = fS
		gk = jT
		gl = fR
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == jV {
		fT = jV
		goto e4
	}
	us = 0
	Pl = m.G1
	Pm = m.Env.PyDict_SetItemString(m, jU, Pl+104743, jV)
	a = m.M
	if Pm < us {
		gj = fS
		gk = us
		gl = fR
		goto u
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fT = Pn
e4:
	ut = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < ut {
		goto bI
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = uu
	if uu != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bI:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fU
	c8 = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[143])))
	Pp = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[92])))
	Pq = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[23])))
	Pr = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[144])))
	jW = Fn8952(m, c8+804768, fU, Po, fU, Pp, Pq, Pr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	if jW != 0 {
		goto e5
	}
	B = l
	C = 279
	D = fU
f:
	b8 = B
	nR = C
	b9 = 0
	ca = D
	nS = 1
	goto V
u:
	c = l
	d = gj
	e = gk
	f = 0
	g = gl
	goto a
e5:
	Ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jW)
	a = m.M
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jX = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(Pu)+64)) = jX
	uv = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < uv {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = uv + 1
e6:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pv = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	Pw = m.G9
	Px = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(Px)+uint32(_consts[117])))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Pv != Pw {
		goto e7
	}
	Py = m.Env.PyDict_SetItem(m, jY, uw, ux)
	a = m.M
	uy = Py
e8:
	uz = 0
	if uz <= uy {
		goto e9
	}
	x = l
	y = 279
	z = uz
	A = 1
g:
	c = x
	d = y
	e = z
	f = 0
	g = A
	goto a
e7:
	Pz = m.Env.PyObject_SetItem(m, jY, uw, ux)
	a = m.M
	uy = Pz
	goto e8
e9:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uA = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < uA {
		goto bJ
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = uB
	if uB != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
bJ:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fV
	c9 = m.G1
	PA = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[146])))
	PB = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	PC = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[23])))
	PD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[147])))
	j0 = Fn8952(m, c9+804784, fV, PA, fV, PB, PC, PD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j0
	if j0 == 0 {
		B = l
		C = 296
		D = fV
		goto f
	}
	PE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j0)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PF = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	PG = m.G9
	PH = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[148])))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PF != PG {
		goto fa
	}
	PI = m.Env.PyDict_SetItem(m, j1, uC, uD)
	a = m.M
	uE = PI
fb:
	uF = 0
	if uF <= uE {
		goto fc
	}
	x = l
	y = 296
	z = uF
	A = 1
	goto g
fa:
	PJ = m.Env.PyObject_SetItem(m, j1, uC, uD)
	a = m.M
	uE = PJ
	goto fb
fc:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uG = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < uG {
		goto bK
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = uH
	if uH != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
bK:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fW
	da = m.G1
	PK = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[149])))
	PL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
	PM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[23])))
	PN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[150])))
	j3 = Fn8952(m, da+804800, fW, PK, fW, PL, PM, PN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j3
	if j3 == 0 {
		B = l
		C = 299
		D = fW
		goto f
	}
	PO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j3)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PP = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	PQ = m.G9
	PR = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[151])))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PP != PQ {
		goto fd
	}
	PS = m.Env.PyDict_SetItem(m, j4, uI, uJ)
	a = m.M
	uK = PS
fe:
	uL = 0
	if uL <= uK {
		goto ff
	}
	x = l
	y = 299
	z = uL
	A = 1
	goto g
fd:
	PT = m.Env.PyObject_SetItem(m, j4, uI, uJ)
	a = m.M
	uK = PT
	goto fe
ff:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uM = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < uM {
		goto bL
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = uN
	if uN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
bL:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fX
	db = m.G1
	PU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[152])))
	PV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[92])))
	PW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	PX = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[153])))
	j6 = Fn8952(m, db+804816, fX, PU, fX, PV, PW, PX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j6
	if j6 == 0 {
		B = l
		C = 303
		D = fX
		goto f
	}
	PY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PZ = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	P0 = m.G9
	P1 = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[154])))
	uP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if PZ != P0 {
		goto fg
	}
	P2 = m.Env.PyDict_SetItem(m, j7, uO, uP)
	a = m.M
	uQ = P2
fh:
	uR = 0
	if uR <= uQ {
		goto fi
	}
	x = l
	y = 303
	z = uR
	A = 1
	goto g
fg:
	P3 = m.Env.PyObject_SetItem(m, j7, uO, uP)
	a = m.M
	uQ = P3
	goto fh
fi:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uS = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < uS {
		goto bM
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = uT
	if uT != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, j8)
	a = m.M
bM:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	dc = m.G1
	P4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[155])))
	P5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[92])))
	P6 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[23])))
	P7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[156])))
	j9 = Fn8952(m, dc+804832, fY, P4, fY, P5, P6, P7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j9
	if j9 == 0 {
		B = l
		C = 308
		D = fY
		goto f
	}
	P8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j9)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P9 = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	Qa = m.G9
	Qb = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[157])))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P9 != Qa {
		goto fj
	}
	Qc = m.Env.PyDict_SetItem(m, ka, uU, uV)
	a = m.M
	uW = Qc
fk:
	uX = 0
	if uX <= uW {
		goto fl
	}
	x = l
	y = 308
	z = uX
	A = 1
	goto g
fj:
	Qd = m.Env.PyObject_SetItem(m, ka, uU, uV)
	a = m.M
	uW = Qd
	goto fk
fl:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uY = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < uY {
		goto bN
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = uZ
	if uZ != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
bN:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fZ
	dd = m.G1
	Qe = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[158])))
	Qf = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[92])))
	Qg = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[23])))
	Qh = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[159])))
	kc = Fn8952(m, dd+804848, fZ, Qe, fZ, Qf, Qg, Qh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kc
	if kc == 0 {
		B = l
		C = 315
		D = fZ
		goto f
	}
	Qi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kc)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qj = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	Qk = m.G9
	Ql = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[160])))
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qj != Qk {
		goto fm
	}
	Qm = m.Env.PyDict_SetItem(m, kd, u0, u1)
	a = m.M
	u2 = Qm
fn:
	u3 = 0
	if u3 <= u2 {
		goto fo
	}
	x = l
	y = 315
	z = u3
	A = 1
	goto g
fm:
	Qn = m.Env.PyObject_SetItem(m, kd, u0, u1)
	a = m.M
	u2 = Qn
	goto fn
fo:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u4 = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < u4 {
		goto bO
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = u5
	if u5 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
bO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f0
	de = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[161])))
	Qp = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[92])))
	Qq = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[23])))
	Qr = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[162])))
	kf = Fn8952(m, de+804864, f0, Qo, f0, Qp, Qq, Qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kf
	if kf == 0 {
		B = l
		C = 326
		D = f0
		goto f
	}
	Qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kf)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qt = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	Qu = m.G9
	Qv = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(Qv)+uint32(_consts[163])))
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Qt != Qu {
		goto fp
	}
	Qw = m.Env.PyDict_SetItem(m, kg, u6, u7)
	a = m.M
	u8 = Qw
fq:
	u9 = 0
	if u9 <= u8 {
		goto fr
	}
	x = l
	y = 326
	z = u9
	A = 1
	goto g
fp:
	Qx = m.Env.PyObject_SetItem(m, kg, u6, u7)
	a = m.M
	u8 = Qx
	goto fq
fr:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	va = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < va {
		goto bP
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = vb
	if vb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
bP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	df = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[164])))
	Qz = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[92])))
	QA = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[23])))
	QB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[165])))
	ki = Fn8952(m, df+804880, f1, Qy, f1, Qz, QA, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	if ki == 0 {
		B = l
		C = 329
		D = f1
		goto f
	}
	QC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ki)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QD = *(*int32)(unsafe.Add(a, uint32(kj)+4))
	QE = m.G9
	QF = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[166])))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if QD != QE {
		goto fs
	}
	QG = m.Env.PyDict_SetItem(m, kj, vc, vd)
	a = m.M
	ve = QG
ft:
	vf = 0
	f2 = 1
	if vf <= ve {
		goto fu
	}
	x = l
	y = 329
	z = vf
	A = f2
	goto g
fs:
	QH = m.Env.PyObject_SetItem(m, kj, vc, vd)
	a = m.M
	ve = QH
	goto ft
fu:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vg = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < vg {
		goto bQ
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = vh
	if vh != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
bQ:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	kl = 332
	dh = m.G1
	QI = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[167])))
	QJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[92])))
	QK = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	QL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[168])))
	b4 = Fn8952(m, dh+804896, dg, QI, dg, QJ, QK, QL)
	a = m.M
	if b4 == dg {
		gj = kl
		gk = dg
		gl = f2
		goto u
	}
	QM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = km
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[169])))
	vi = Fn8957(m, QO, b+68, -2147483647, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vi
	vj = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < vj {
		f3 = vi
		goto fv
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = vk
	if vk != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fw:
	QP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f3 = QP
fv:
	if f3 == 0 {
		gf = l
		gg = kl
		gh = km
		gi = f2
		goto v
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QQ = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	QR = m.G9
	QS = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[170])))
	if QQ != QR {
		goto fx
	}
	QT = m.Env.PyDict_SetItem(m, kn, vl, f3)
	a = m.M
	vm = QT
fy:
	vn = 0
	if vm < vn {
		gf = l
		gg = kl
		gh = vn
		gi = f2
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vo = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < vo {
		goto bR
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = vp
	if vp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
bR:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f4
	di = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[171])))
	QW = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[92])))
	QX = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[23])))
	QY = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[172])))
	kp = Fn8952(m, di+804912, f4, QV, f4, QW, QX, QY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kp
	if kp != 0 {
		goto fz
	}
	B = l
	C = 338
	D = f4
	goto f
v:
	c = gf
	d = gg
	e = 0
	f = gh
	g = gi
	goto a
fx:
	QU = m.Env.PyObject_SetItem(m, kn, vl, f3)
	a = m.M
	vm = QU
	goto fy
fz:
	QZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q0 = *(*int32)(unsafe.Add(a, uint32(kq)+4))
	Q1 = m.G9
	Q2 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[173])))
	vr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Q0 != Q1 {
		goto fA
	}
	Q3 = m.Env.PyDict_SetItem(m, kq, vq, vr)
	a = m.M
	vs = Q3
fB:
	vt = 0
	if vt <= vs {
		goto fC
	}
	x = l
	y = 338
	z = vt
	A = 1
	goto g
fA:
	Q4 = m.Env.PyObject_SetItem(m, kq, vq, vr)
	a = m.M
	vs = Q4
	goto fB
fC:
	kr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vu = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < vu {
		goto bS
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = vv
	if vv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
bS:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f5
	dj = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[174])))
	Q6 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[92])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[23])))
	Q8 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[175])))
	ks = Fn8952(m, dj+804928, f5, Q5, f5, Q6, Q7, Q8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ks
	if ks == 0 {
		B = l
		C = 357
		D = f5
		goto f
	}
	Q9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ra = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	Rb = m.G9
	Rc = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[176])))
	vx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ra != Rb {
		goto fD
	}
	Rd = m.Env.PyDict_SetItem(m, kt, vw, vx)
	a = m.M
	vy = Rd
fE:
	vz = 0
	if vz <= vy {
		goto fF
	}
	x = l
	y = 357
	z = vz
	A = 1
	goto g
fD:
	Re = m.Env.PyObject_SetItem(m, kt, vw, vx)
	a = m.M
	vy = Re
	goto fE
fF:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vA = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < vA {
		goto bT
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = vB
	if vB != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
bT:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f6
	dk = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[177])))
	Rg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[92])))
	Rh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[23])))
	Ri = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[178])))
	kv = Fn8952(m, dk+804944, f6, Rf, f6, Rg, Rh, Ri)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kv
	if kv == 0 {
		B = l
		C = 361
		D = f6
		goto f
	}
	Rj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kv)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rk = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	Rl = m.G9
	Rm = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[179])))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Rk != Rl {
		goto fG
	}
	Rn = m.Env.PyDict_SetItem(m, kw, vC, vD)
	a = m.M
	vE = Rn
fH:
	vF = 0
	if vF <= vE {
		goto fI
	}
	x = l
	y = 361
	z = vF
	A = 1
	goto g
fG:
	Ro = m.Env.PyObject_SetItem(m, kw, vC, vD)
	a = m.M
	vE = Ro
	goto fH
fI:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vG = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < vG {
		goto bU
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = vH
	if vH != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
bU:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ky
	dl = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[180])))
	Rq = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[92])))
	Rr = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[23])))
	Rs = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[181])))
	kz = Fn8952(m, dl+804960, 8, Rp, ky, Rq, Rr, Rs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kz
	if kz == 0 {
		B = l
		C = 365
		D = ky
		goto f
	}
	Rt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kz)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ru = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	Rv = m.G9
	Rw = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[182])))
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Ru != Rv {
		goto fJ
	}
	Rx = m.Env.PyDict_SetItem(m, kA, vI, vJ)
	a = m.M
	vK = Rx
fK:
	vL = 0
	if vL <= vK {
		goto fL
	}
	x = l
	y = 365
	z = vL
	A = 1
	goto g
fJ:
	Ry = m.Env.PyObject_SetItem(m, kA, vI, vJ)
	a = m.M
	vK = Ry
	goto fK
fL:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vM = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < vM {
		goto bV
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = vN
	if vN != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
bV:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	dm = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[183])))
	RA = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[92])))
	RB = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[23])))
	RC = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[184])))
	kD = Fn8952(m, dm+804976, 8, Rz, kC, RA, RB, RC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kD
	if kD == 0 {
		B = l
		C = 371
		D = kC
		goto f
	}
	RD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RE = *(*int32)(unsafe.Add(a, uint32(kE)+4))
	RF = m.G9
	RG = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[185])))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RE != RF {
		goto fM
	}
	RH = m.Env.PyDict_SetItem(m, kE, vO, vP)
	a = m.M
	vQ = RH
fN:
	vR = 0
	if vR <= vQ {
		goto fO
	}
	x = l
	y = 371
	z = vR
	A = 1
	goto g
fM:
	RI = m.Env.PyObject_SetItem(m, kE, vO, vP)
	a = m.M
	vQ = RI
	goto fN
fO:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vS = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < vS {
		goto bW
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = vT
	if vT != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
bW:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kG
	dn = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[186])))
	RK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[92])))
	RL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[23])))
	RM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[187])))
	kH = Fn8952(m, dn+804992, 8, RJ, kG, RK, RL, RM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kH
	if kH == 0 {
		B = l
		C = 393
		D = kG
		goto f
	}
	RN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	RO = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	RP = m.G9
	RQ = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[188])))
	vV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if RO != RP {
		goto fP
	}
	RR = m.Env.PyDict_SetItem(m, kI, vU, vV)
	a = m.M
	vW = RR
fQ:
	vX = 0
	if vX <= vW {
		goto fR
	}
	x = l
	y = 393
	z = vX
	A = 1
	goto g
fP:
	RS = m.Env.PyObject_SetItem(m, kI, vU, vV)
	a = m.M
	vW = RS
	goto fQ
fR:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vY = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < vY {
		goto bX
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = vZ
	if vZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
bX:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v0
	RT = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[142])))
	RV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kK = Fn8956(m, bH, RU, l, RV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kK
	if kK == 0 {
		B = l
		C = 277
		D = v0
		goto f
	}
	RW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	v1 = 0
	kL = 1
	v2 = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[23])))
	RY = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[142])))
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R0 = m.Env.PyDict_SetItem(m, RX, RY, RZ)
	a = m.M
	if !(v1 <= R0) {
		x = l
		y = 277
		z = v1
		A = kL
		goto g
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v3 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < v3 {
		goto bY
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = v4
	if v4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v5 = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < v5 {
		goto bZ
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = v6
	if v6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < v7 {
		goto b0
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = v8
	if v8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
b0:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do
	v9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v9 {
		goto b1
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = wa
	if wa != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b1:
	f7 = 421
	R1 = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[71])))
	av = Fn8951(m, R2)
	a = m.M
	if av == 0 {
		FO = kL
		goto b2
	}
	R3 = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[189])))
	R4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(R4)+72))
	if wc == 0 {
		goto fS
	}
	R5 = m.T0[wc].(func(*base.Module, int32, int32) int32)(m, av, wb)
	a = m.M
	bI = R5
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if bI != 0 {
		goto fU
	}
	c = av
	d = f7
	e = 0
	f = do
	g = kL
	goto a
b2:
	FP = 0
	c = FP
	d = f7
	e = FP
	f = do
	g = FO
	goto a
fS:
	R6 = m.Env.PyObject_GetAttr(m, av, wb)
	a = m.M
	bI = R6
	goto fT
fU:
	wd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < wd {
		goto b3
	}
	we = wd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = we
	if we != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	f8 = 1
	u = m.Env.PyTuple_FromArray(m, b+64, f8)
	a = m.M
	if u == 0 {
		FO = f8
		goto b2
	}
	wf = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < wf {
		goto b4
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = wg
	if wg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	wh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wh {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = wh + 1
fV:
	wi = Fn8953(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wi
	if wi == 0 {
		gf = u
		gg = f7
		gh = do
		gi = f8
		goto v
	}
	wj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wj {
		goto b5
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wk
	if wk != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b5:
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kO = Fn8954(m, R7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kO
	if kO == 0 {
		gf = u
		gg = f7
		gh = do
		gi = f8
		goto v
	}
	wl = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[190])))
	R9 = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[92])))
	kP = Fn8955(m, kO, R8, wm, wm, R9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kP
	if kP == 0 {
		B = u
		C = 421
		D = 0
		goto f
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Sa == u {
		goto fW
	}
	wn = 0
	Sb = m.G1
	Sc = m.Env.PyDict_SetItemString(m, kP, Sb+104743, u)
	a = m.M
	if !(wn <= Sc) {
		x = u
		y = 421
		z = wn
		A = 1
		goto g
	}
fW:
	wo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < wo {
		goto b6
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = wp
	if wp != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
b6:
	h = 1
	wq = 423
	dp = m.G1
	kQ = 0
	Sd = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[191])))
	Se = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[92])))
	Sf = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[23])))
	Sg = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[192])))
	aw = Fn8952(m, dp+805008, kQ, Sd, kQ, Se, Sf, Sg)
	a = m.M
	if aw == kQ {
		i = wq
		j = h
		goto b
	}
	Sh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Si = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	Sj = m.G9
	Sk = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[117])))
	if Si != Sj {
		goto fX
	}
	Sl = m.Env.PyDict_SetItem(m, kR, wr, aw)
	a = m.M
	ws = Sl
fY:
	wt = 0
	if wt <= ws {
		goto fZ
	}
	c = aw
	d = wq
	e = 0
	f = wt
	g = h
	goto a
fX:
	Sm = m.Env.PyObject_SetItem(m, kR, wr, aw)
	a = m.M
	ws = Sm
	goto fY
fZ:
	wu = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < wu {
		goto b7
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = wv
	if wv != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b7:
	ww = 455
	dq = m.G1
	kS = 0
	Sn = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[193])))
	So = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[92])))
	Sp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[23])))
	Sq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[194])))
	ax = Fn8952(m, dq+805024, kS, Sn, kS, So, Sp, Sq)
	a = m.M
	if ax == kS {
		i = ww
		j = h
		goto b
	}
	Sr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ss = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	St = m.G9
	Su = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[148])))
	if Ss != St {
		goto f0
	}
	Sv = m.Env.PyDict_SetItem(m, kT, wx, ax)
	a = m.M
	wy = Sv
f1:
	wz = 0
	if wz <= wy {
		goto f2
	}
	c = ax
	d = ww
	e = 0
	f = wz
	g = h
	goto a
f0:
	Sw = m.Env.PyObject_SetItem(m, kT, wx, ax)
	a = m.M
	wy = Sw
	goto f1
f2:
	wA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < wA {
		goto b8
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = wB
	if wB != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b8:
	wC = 461
	dr = m.G1
	kU = 0
	Sx = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[195])))
	Sy = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[92])))
	Sz = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[23])))
	SA = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[196])))
	ay = Fn8952(m, dr+805040, kU, Sx, kU, Sy, Sz, SA)
	a = m.M
	if ay == kU {
		i = wC
		j = h
		goto b
	}
	SB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SC = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	SD = m.G9
	SE = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[197])))
	if SC != SD {
		goto f3
	}
	SF = m.Env.PyDict_SetItem(m, kV, wD, ay)
	a = m.M
	wE = SF
f4:
	wF = 0
	if wF <= wE {
		goto f5
	}
	c = ay
	d = wC
	e = 0
	f = wF
	g = h
	goto a
f3:
	SG = m.Env.PyObject_SetItem(m, kV, wD, ay)
	a = m.M
	wE = SG
	goto f4
f5:
	wG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < wG {
		goto b9
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = wH
	if wH != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b9:
	wI = 465
	ds = m.G1
	kW = 0
	SH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[198])))
	SI = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[92])))
	SJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[23])))
	SK = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[199])))
	az = Fn8952(m, ds+805056, kW, SH, kW, SI, SJ, SK)
	a = m.M
	if az == kW {
		i = wI
		j = h
		goto b
	}
	SL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SM = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	SN = m.G9
	SO = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(SO)+uint32(_consts[200])))
	if SM != SN {
		goto f6
	}
	SP = m.Env.PyDict_SetItem(m, kX, wJ, az)
	a = m.M
	wK = SP
f7:
	wL = 0
	if wL <= wK {
		goto f8
	}
	c = az
	d = wI
	e = 0
	f = wL
	g = h
	goto a
f6:
	SQ = m.Env.PyObject_SetItem(m, kX, wJ, az)
	a = m.M
	wK = SQ
	goto f7
f8:
	wM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < wM {
		goto ca
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = wN
	if wN != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ca:
	wO = 484
	dt = m.G1
	kY = 0
	SR = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[201])))
	SS = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[92])))
	ST = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[23])))
	SU = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[202])))
	aA = Fn8952(m, dt+805072, kY, SR, kY, SS, ST, SU)
	a = m.M
	if aA == kY {
		i = wO
		j = h
		goto b
	}
	SV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	SW = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	SX = m.G9
	SY = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[203])))
	if SW != SX {
		goto f9
	}
	SZ = m.Env.PyDict_SetItem(m, kZ, wP, aA)
	a = m.M
	wQ = SZ
ga:
	wR = 0
	if wR <= wQ {
		goto gb
	}
	c = aA
	d = wO
	e = 0
	f = wR
	g = h
	goto a
f9:
	S0 = m.Env.PyObject_SetItem(m, kZ, wP, aA)
	a = m.M
	wQ = S0
	goto ga
gb:
	wS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < wS {
		goto cb
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = wT
	if wT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cb:
	wU = 499
	du = m.G1
	k0 = 0
	S1 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[204])))
	S2 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[92])))
	S3 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[23])))
	S4 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[205])))
	aB = Fn8952(m, du+805088, k0, S1, k0, S2, S3, S4)
	a = m.M
	if aB == k0 {
		i = wU
		j = h
		goto b
	}
	S5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S6 = *(*int32)(unsafe.Add(a, uint32(k1)+4))
	S7 = m.G9
	S8 = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(S8)+uint32(_consts[206])))
	if S6 != S7 {
		goto gc
	}
	S9 = m.Env.PyDict_SetItem(m, k1, wV, aB)
	a = m.M
	wW = S9
gd:
	wX = 0
	if wX <= wW {
		goto ge
	}
	c = aB
	d = wU
	e = 0
	f = wX
	g = h
	goto a
gc:
	Ta = m.Env.PyObject_SetItem(m, k1, wV, aB)
	a = m.M
	wW = Ta
	goto gd
ge:
	wY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wY {
		goto cc
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wZ
	if wZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cc:
	k2 = 503
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		L = k2
		goto h
	}
	w0 = 0
	Tb = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[207])))
	Td = m.G5
	Te = m.Env.PyDict_SetItem(m, ac, Tc, Td)
	a = m.M
	if Te < w0 {
		nI = w0
		goto E
	}
	w1 = 0
	Tf = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[208])))
	Th = m.G5
	Ti = m.Env.PyDict_SetItem(m, ac, Tg, Th)
	a = m.M
	if Ti < w1 {
		nI = w1
		goto E
	}
	f9 = 0
	dv = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[209])))
	Tk = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[92])))
	Tl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[23])))
	Tm = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[210])))
	U = Fn8952(m, dv+805104, f9, Tj, f9, Tk, Tl, Tm)
	a = m.M
	if U == f9 {
		nI = f9
		goto E
	}
	Tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	To = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = k3
	w2 = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < w2 {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(k3))) = w2 + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(U)+68)) = ac
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dw {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw + 1
	if dw == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dw
	if dw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tp = *(*int32)(unsafe.Add(a, uint32(k4)+4))
	Tq = m.G9
	Tr = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[211])))
	if Tp != Tq {
		goto gg
	}
	Ts = m.Env.PyDict_SetItem(m, k4, w3, U)
	a = m.M
	w4 = Ts
gh:
	if 0 <= w4 {
		goto gi
	}
	w5 = 0
	c = w5
	d = k2
	e = w5
	f = U
	g = h
	goto a
h:
	q = L
	r = 0
	s = h
	goto d
E:
	c = ac
	d = k2
	e = 0
	f = nI
	g = h
	goto a
gg:
	Tt = m.Env.PyObject_SetItem(m, k4, w3, U)
	a = m.M
	w4 = Tt
	goto gh
gi:
	w6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < w6 {
		goto cd
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = w7
	if w7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cd:
	k5 = 508
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		L = k5
		goto h
	}
	Tu = m.G1
	Tv = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[212])))
	Tw = m.G30
	Tx = m.Env.PyDict_SetItem(m, H, Tv, Tw)
	a = m.M
	if Tx < 0 {
		goto m
	}
	Ty = m.G1
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[213])))
	TA = m.G5
	TB = m.Env.PyDict_SetItem(m, H, Tz, TA)
	a = m.M
	if TB < 0 {
		goto m
	}
	TC = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[207])))
	TE = m.G5
	TF = m.Env.PyDict_SetItem(m, H, TD, TE)
	a = m.M
	if TF < 0 {
		goto m
	}
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[208])))
	TI = m.G5
	TJ = m.Env.PyDict_SetItem(m, H, TH, TI)
	a = m.M
	if TJ < 0 {
		goto m
	}
	TK = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[214])))
	TM = m.G5
	TN = m.Env.PyDict_SetItem(m, H, TL, TM)
	a = m.M
	if TN < 0 {
		goto m
	}
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[215])))
	TQ = m.G5
	TR = m.Env.PyDict_SetItem(m, H, TP, TQ)
	a = m.M
	if TR < 0 {
		goto m
	}
	TS = m.G1
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[216])))
	TU = m.G31
	TV = m.Env.PyDict_SetItem(m, H, TT, TU)
	a = m.M
	if TV < 0 {
		goto m
	}
	TW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[217])))
	TY = m.G5
	TZ = m.Env.PyDict_SetItem(m, H, TX, TY)
	a = m.M
	if TZ < 0 {
		goto m
	}
	dx = m.G1
	k6 = 0
	T1 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[218])))
	T2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[92])))
	T3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[23])))
	T4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[219])))
	V = Fn8952(m, dx+805120, k6, T1, k6, T2, T3, T4)
	a = m.M
	if V == k6 {
		goto m
	}
	T5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	T6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(V)+64)) = k7
	w8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < w8 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k7))) = w8 + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(V)+68)) = H
	dy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dy {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy + 1
	if dy == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T7 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	T8 = m.G9
	T9 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[220])))
	if T7 != T8 {
		goto gk
	}
	Ua = m.Env.PyDict_SetItem(m, k8, w9, V)
	a = m.M
	xa = Ua
gl:
	xb = 0
	if xb <= xa {
		goto gm
	}
	c = V
	d = k5
	e = 0
	f = xb
	g = h
	goto a
m:
	FN = 0
	c = FN
	d = k5
	e = FN
	f = H
	g = h
	goto a
gk:
	Ub = m.Env.PyObject_SetItem(m, k8, w9, V)
	a = m.M
	xa = Ub
	goto gl
gm:
	xc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < xc {
		goto ce
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = xd
	if xd != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ce:
	xe = 519
	dz = m.G1
	k9 = 0
	Uc = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[221])))
	Ud = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[92])))
	Ue = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[23])))
	Uf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[222])))
	ad = Fn8952(m, dz+805136, k9, Uc, k9, Ud, Ue, Uf)
	a = m.M
	if ad == k9 {
		i = xe
		j = h
		goto b
	}
	Ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Uh = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = la
	xf = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < xf {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = xf + 1
gn:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ui = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	Uj = m.G9
	Uk = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[224])))
	if Ui != Uj {
		goto gp
	}
	Ul = m.Env.PyDict_SetItem(m, lb, xg, ad)
	a = m.M
	xh = Ul
gq:
	xi = 0
	if xi <= xh {
		goto gr
	}
	c = ad
	d = xe
	e = 0
	f = xi
	g = h
	goto a
gp:
	Um = m.Env.PyObject_SetItem(m, lb, xg, ad)
	a = m.M
	xh = Um
	goto gq
gr:
	xj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < xj {
		goto cf
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = xk
	if xk != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cf:
	xl = 524
	dA = m.G1
	lc = 0
	Un = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[225])))
	Uo = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[92])))
	Up = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[23])))
	Uq = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[226])))
	ae = Fn8952(m, dA+805152, lc, Un, lc, Uo, Up, Uq)
	a = m.M
	if ae == lc {
		i = xl
		j = h
		goto b
	}
	Ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	Us = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = ld
	xm = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < xm {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(ld))) = xm + 1
gs:
	le = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ut = *(*int32)(unsafe.Add(a, uint32(le)+4))
	Uu = m.G9
	Uv = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[228])))
	if Ut != Uu {
		goto gt
	}
	Uw = m.Env.PyDict_SetItem(m, le, xn, ae)
	a = m.M
	xo = Uw
gu:
	xp = 0
	if xp <= xo {
		goto gv
	}
	c = ae
	d = xl
	e = 0
	f = xp
	g = h
	goto a
gt:
	Ux = m.Env.PyObject_SetItem(m, le, xn, ae)
	a = m.M
	xo = Ux
	goto gu
gv:
	xq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < xq {
		goto cg
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = xr
	if xr != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cg:
	xs = 529
	dB = m.G1
	lf = 0
	Uy = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[229])))
	Uz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[92])))
	UA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[23])))
	UB = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[230])))
	af = Fn8952(m, dB+805168, lf, Uy, lf, Uz, UA, UB)
	a = m.M
	if af == lf {
		i = xs
		j = h
		goto b
	}
	UC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	UD = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = lg
	xt = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < xt {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(lg))) = xt + 1
gw:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UE = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	UF = m.G9
	UG = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[231])))
	if UE != UF {
		goto gx
	}
	UH = m.Env.PyDict_SetItem(m, lh, xu, af)
	a = m.M
	xv = UH
gy:
	xw = 0
	if xw <= xv {
		goto gz
	}
	c = af
	d = xs
	e = 0
	f = xw
	g = h
	goto a
gx:
	UI = m.Env.PyObject_SetItem(m, lh, xu, af)
	a = m.M
	xv = UI
	goto gy
gz:
	xx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < xx {
		goto ch
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = xy
	if xy != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ch:
	xz = 534
	dC = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[232])))
	xA = 0
	UK = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[92])))
	UL = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[23])))
	UM = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[233])))
	ag = Fn8952(m, dC+805184, 8, UJ, xA, UK, UL, UM)
	a = m.M
	if ag == xA {
		i = xz
		j = h
		goto b
	}
	UN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	UO = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = li
	xB = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < xB {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(li))) = xB + 1
gA:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UP = *(*int32)(unsafe.Add(a, uint32(lj)+4))
	UQ = m.G9
	UR = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[234])))
	if UP != UQ {
		goto gB
	}
	US = m.Env.PyDict_SetItem(m, lj, xC, ag)
	a = m.M
	xD = US
gC:
	xE = 0
	if xE <= xD {
		goto gD
	}
	c = ag
	d = xz
	e = 0
	f = xE
	g = h
	goto a
gB:
	UT = m.Env.PyObject_SetItem(m, lj, xC, ag)
	a = m.M
	xD = UT
	goto gC
gD:
	xF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < xF {
		goto ci
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = xG
	if xG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ci:
	xH = 540
	dD = m.G1
	lk = 0
	UU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[235])))
	UV = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[92])))
	UW = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[23])))
	UX = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[236])))
	aC = Fn8952(m, dD+805200, lk, UU, lk, UV, UW, UX)
	a = m.M
	if aC == lk {
		i = xH
		j = h
		goto b
	}
	UY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UZ = *(*int32)(unsafe.Add(a, uint32(ll)+4))
	U0 = m.G9
	U1 = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[237])))
	if UZ != U0 {
		goto gE
	}
	U2 = m.Env.PyDict_SetItem(m, ll, xI, aC)
	a = m.M
	xJ = U2
gF:
	xK = 0
	if xK <= xJ {
		goto gG
	}
	c = aC
	d = xH
	e = 0
	f = xK
	g = h
	goto a
gE:
	U3 = m.Env.PyObject_SetItem(m, ll, xI, aC)
	a = m.M
	xJ = U3
	goto gF
gG:
	xL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < xL {
		goto cj
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = xM
	if xM != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cj:
	xN = 549
	dE = m.G1
	lm = 0
	U4 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[238])))
	U5 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[92])))
	U6 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[23])))
	U7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[239])))
	aD = Fn8952(m, dE+805216, lm, U4, lm, U5, U6, U7)
	a = m.M
	if aD == lm {
		i = xN
		j = h
		goto b
	}
	U8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U9 = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	Va = m.G9
	Vb = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(Vb)+uint32(_consts[240])))
	if U9 != Va {
		goto gH
	}
	Vc = m.Env.PyDict_SetItem(m, ln, xO, aD)
	a = m.M
	xP = Vc
gI:
	xQ = 0
	if xQ <= xP {
		goto gJ
	}
	c = aD
	d = xN
	e = 0
	f = xQ
	g = h
	goto a
gH:
	Vd = m.Env.PyObject_SetItem(m, ln, xO, aD)
	a = m.M
	xP = Vd
	goto gI
gJ:
	xR = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xR {
		goto ck
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = xS
	if xS != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ck:
	xT = 553
	dF = m.G1
	lo = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[241])))
	Vf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[92])))
	Vg = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[23])))
	Vh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[242])))
	aE = Fn8952(m, dF+805232, lo, Ve, lo, Vf, Vg, Vh)
	a = m.M
	if aE == lo {
		i = xT
		j = h
		goto b
	}
	Vi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vj = *(*int32)(unsafe.Add(a, uint32(lp)+4))
	Vk = m.G9
	Vl = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[243])))
	if Vj != Vk {
		goto gK
	}
	Vm = m.Env.PyDict_SetItem(m, lp, xU, aE)
	a = m.M
	xV = Vm
gL:
	xW = 0
	if xW <= xV {
		goto gM
	}
	c = aE
	d = xT
	e = 0
	f = xW
	g = h
	goto a
gK:
	Vn = m.Env.PyObject_SetItem(m, lp, xU, aE)
	a = m.M
	xV = Vn
	goto gL
gM:
	xX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < xX {
		goto cl
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = xY
	if xY != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cl:
	xZ = 557
	dG = m.G1
	lq = 0
	Vo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[244])))
	Vp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[92])))
	Vq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[23])))
	Vr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[245])))
	aF = Fn8952(m, dG+805248, lq, Vo, lq, Vp, Vq, Vr)
	a = m.M
	if aF == lq {
		i = xZ
		j = h
		goto b
	}
	Vs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vt = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	Vu = m.G9
	Vv = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[246])))
	if Vt != Vu {
		goto gN
	}
	Vw = m.Env.PyDict_SetItem(m, lr, x0, aF)
	a = m.M
	x1 = Vw
gO:
	x2 = 0
	if x2 <= x1 {
		goto gP
	}
	c = aF
	d = xZ
	e = 0
	f = x2
	g = h
	goto a
gN:
	Vx = m.Env.PyObject_SetItem(m, lr, x0, aF)
	a = m.M
	x1 = Vx
	goto gO
gP:
	x3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < x3 {
		goto cm
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = x4
	if x4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cm:
	x5 = 561
	dH = m.G1
	ls = 0
	Vy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[247])))
	Vz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[92])))
	VA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[23])))
	VB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[248])))
	aG = Fn8952(m, dH+805264, ls, Vy, ls, Vz, VA, VB)
	a = m.M
	if aG == ls {
		i = x5
		j = h
		goto b
	}
	VC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VD = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	VE = m.G9
	VF = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[249])))
	if VD != VE {
		goto gQ
	}
	VG = m.Env.PyDict_SetItem(m, lt, x6, aG)
	a = m.M
	x7 = VG
gR:
	x8 = 0
	if x8 <= x7 {
		goto gS
	}
	c = aG
	d = x5
	e = 0
	f = x8
	g = h
	goto a
gQ:
	VH = m.Env.PyObject_SetItem(m, lt, x6, aG)
	a = m.M
	x7 = VH
	goto gR
gS:
	x9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x9 {
		goto cn
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ya
	if ya != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	yb = 566
	dI = m.G1
	lu = 0
	VI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[250])))
	VJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[92])))
	VK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[23])))
	VL = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[251])))
	aH = Fn8952(m, dI+805280, lu, VI, lu, VJ, VK, VL)
	a = m.M
	if aH == lu {
		i = yb
		j = h
		goto b
	}
	VM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VN = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	VO = m.G9
	VP = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[252])))
	if VN != VO {
		goto gT
	}
	VQ = m.Env.PyDict_SetItem(m, lv, yc, aH)
	a = m.M
	yd = VQ
gU:
	ye = 0
	if ye <= yd {
		goto gV
	}
	c = aH
	d = yb
	e = 0
	f = ye
	g = h
	goto a
gT:
	VR = m.Env.PyObject_SetItem(m, lv, yc, aH)
	a = m.M
	yd = VR
	goto gU
gV:
	yf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yf {
		goto co
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yg
	if yg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
co:
	yh = 575
	dJ = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[253])))
	yi = 0
	VT = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[92])))
	VU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23])))
	VV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[254])))
	aI = Fn8952(m, dJ+805296, 8, VS, yi, VT, VU, VV)
	a = m.M
	if aI == yi {
		i = yh
		j = h
		goto b
	}
	VW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VX = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	VY = m.G9
	VZ = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(VZ)+uint32(_consts[255])))
	if VX != VY {
		goto gW
	}
	V0 = m.Env.PyDict_SetItem(m, lw, yj, aI)
	a = m.M
	yk = V0
gX:
	yl = 0
	if yl <= yk {
		goto gY
	}
	c = aI
	d = yh
	e = 0
	f = yl
	g = h
	goto a
gW:
	V1 = m.Env.PyObject_SetItem(m, lw, yj, aI)
	a = m.M
	yk = V1
	goto gX
gY:
	ym = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ym {
		goto cp
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = yn
	if yn != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cp:
	yo = 600
	dK = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[256])))
	yp = 0
	V3 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[92])))
	V4 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[23])))
	V5 = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[257])))
	ah = Fn8952(m, dK+805312, 8, V2, yp, V3, V4, V5)
	a = m.M
	if ah == yp {
		i = yo
		j = h
		goto b
	}
	V6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	V7 = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = lx
	yq = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < yq {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(lx))) = yq + 1
gZ:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V8 = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	V9 = m.G9
	Wa = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[258])))
	if V8 != V9 {
		goto g0
	}
	Wb = m.Env.PyDict_SetItem(m, ly, yr, ah)
	a = m.M
	ys = Wb
g1:
	yt = 0
	if yt <= ys {
		goto g2
	}
	c = ah
	d = yo
	e = 0
	f = yt
	g = h
	goto a
g0:
	Wc = m.Env.PyObject_SetItem(m, ly, yr, ah)
	a = m.M
	ys = Wc
	goto g1
g2:
	yu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < yu {
		goto cq
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = yv
	if yv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cq:
	yw = 624
	dL = m.G1
	lz = 0
	Wd = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[259])))
	We = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[92])))
	Wf = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[23])))
	Wg = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[260])))
	aJ = Fn8952(m, dL+805328, lz, Wd, lz, We, Wf, Wg)
	a = m.M
	if aJ == lz {
		i = yw
		j = h
		goto b
	}
	Wh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	lA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wi = *(*int32)(unsafe.Add(a, uint32(lA)+4))
	Wj = m.G9
	Wk = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(Wk)+uint32(_consts[261])))
	if Wi != Wj {
		goto g3
	}
	Wl = m.Env.PyDict_SetItem(m, lA, yx, aJ)
	a = m.M
	yy = Wl
g4:
	yz = 0
	if yz <= yy {
		goto g5
	}
	c = aJ
	d = yw
	e = 0
	f = yz
	g = h
	goto a
g3:
	Wm = m.Env.PyObject_SetItem(m, lA, yx, aJ)
	a = m.M
	yy = Wm
	goto g4
g5:
	yA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < yA {
		goto cr
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = yB
	if yB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cr:
	yC = 634
	dM = m.G1
	lB = 0
	Wn = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[262])))
	Wo = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[92])))
	Wp = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	Wq = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[263])))
	aK = Fn8952(m, dM+805344, lB, Wn, lB, Wo, Wp, Wq)
	a = m.M
	if aK == lB {
		i = yC
		j = h
		goto b
	}
	Wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ws = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	Wt = m.G9
	Wu = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[264])))
	if Ws != Wt {
		goto g6
	}
	Wv = m.Env.PyDict_SetItem(m, lC, yD, aK)
	a = m.M
	yE = Wv
g7:
	yF = 0
	if yF <= yE {
		goto g8
	}
	c = aK
	d = yC
	e = 0
	f = yF
	g = h
	goto a
g6:
	Ww = m.Env.PyObject_SetItem(m, lC, yD, aK)
	a = m.M
	yE = Ww
	goto g7
g8:
	yG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < yG {
		goto cs
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = yH
	if yH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cs:
	yI = 641
	dN = m.G1
	lD = 0
	Wx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[265])))
	Wy = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[92])))
	Wz = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[23])))
	WA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[266])))
	aL = Fn8952(m, dN+805360, lD, Wx, lD, Wy, Wz, WA)
	a = m.M
	if aL == lD {
		i = yI
		j = h
		goto b
	}
	WB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WC = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	WD = m.G9
	WE = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[267])))
	if WC != WD {
		goto g9
	}
	WF = m.Env.PyDict_SetItem(m, lE, yJ, aL)
	a = m.M
	yK = WF
ha:
	yL = 0
	if yL <= yK {
		goto hb
	}
	c = aL
	d = yI
	e = 0
	f = yL
	g = h
	goto a
g9:
	WG = m.Env.PyObject_SetItem(m, lE, yJ, aL)
	a = m.M
	yK = WG
	goto ha
hb:
	yM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < yM {
		goto ct
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = yN
	if yN != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ct:
	yO = 661
	dO = m.G1
	lF = 0
	WH = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[268])))
	WI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[92])))
	WJ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[23])))
	WK = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[269])))
	aM = Fn8952(m, dO+805376, lF, WH, lF, WI, WJ, WK)
	a = m.M
	if aM == lF {
		i = yO
		j = h
		goto b
	}
	WL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WM = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	WN = m.G9
	WO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[270])))
	if WM != WN {
		goto hc
	}
	WP = m.Env.PyDict_SetItem(m, lG, yP, aM)
	a = m.M
	yQ = WP
hd:
	yR = 0
	if yR <= yQ {
		goto he
	}
	c = aM
	d = yO
	e = 0
	f = yR
	g = h
	goto a
hc:
	WQ = m.Env.PyObject_SetItem(m, lG, yP, aM)
	a = m.M
	yQ = WQ
	goto hd
he:
	yS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < yS {
		goto cu
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = yT
	if yT != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cu:
	yU = 677
	dP = m.G1
	lH = 0
	WR = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[271])))
	WS = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[92])))
	WT = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[23])))
	WU = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[272])))
	aN = Fn8952(m, dP+805392, lH, WR, lH, WS, WT, WU)
	a = m.M
	if aN == lH {
		i = yU
		j = h
		goto b
	}
	WV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WW = *(*int32)(unsafe.Add(a, uint32(lI)+4))
	WX = m.G9
	WY = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[273])))
	if WW != WX {
		goto hf
	}
	WZ = m.Env.PyDict_SetItem(m, lI, yV, aN)
	a = m.M
	yW = WZ
hg:
	yX = 0
	if yX <= yW {
		goto hh
	}
	c = aN
	d = yU
	e = 0
	f = yX
	g = h
	goto a
hf:
	W0 = m.Env.PyObject_SetItem(m, lI, yV, aN)
	a = m.M
	yW = W0
	goto hg
hh:
	yY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < yY {
		goto cv
	}
	yZ = yY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = yZ
	if yZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cv:
	y0 = 688
	dQ = m.G1
	lJ = 0
	W1 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[274])))
	W2 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[92])))
	W3 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[23])))
	W4 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[275])))
	aO = Fn8952(m, dQ+805408, lJ, W1, lJ, W2, W3, W4)
	a = m.M
	if aO == lJ {
		i = y0
		j = h
		goto b
	}
	W5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W6 = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	W7 = m.G9
	W8 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(W8)+uint32(_consts[276])))
	if W6 != W7 {
		goto hi
	}
	W9 = m.Env.PyDict_SetItem(m, lK, y1, aO)
	a = m.M
	y2 = W9
hj:
	y3 = 0
	if y3 <= y2 {
		goto hk
	}
	c = aO
	d = y0
	e = 0
	f = y3
	g = h
	goto a
hi:
	Xa = m.Env.PyObject_SetItem(m, lK, y1, aO)
	a = m.M
	y2 = Xa
	goto hj
hk:
	y4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < y4 {
		goto cw
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = y5
	if y5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cw:
	y6 = 726
	dR = m.G1
	lL = 0
	Xb = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[277])))
	Xc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[92])))
	Xd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[23])))
	Xe = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[278])))
	aP = Fn8952(m, dR+805424, lL, Xb, lL, Xc, Xd, Xe)
	a = m.M
	if aP == lL {
		i = y6
		j = h
		goto b
	}
	Xf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xg = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	Xh = m.G9
	Xi = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[279])))
	if Xg != Xh {
		goto hl
	}
	Xj = m.Env.PyDict_SetItem(m, lM, y7, aP)
	a = m.M
	y8 = Xj
hm:
	y9 = 0
	if y9 <= y8 {
		goto hn
	}
	c = aP
	d = y6
	e = 0
	f = y9
	g = h
	goto a
hl:
	Xk = m.Env.PyObject_SetItem(m, lM, y7, aP)
	a = m.M
	y8 = Xk
	goto hm
hn:
	za = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < za {
		goto cx
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = zb
	if zb != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cx:
	zc = 734
	dS = m.G1
	lN = 0
	Xl = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[280])))
	Xm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[92])))
	Xn = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[23])))
	Xo = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[281])))
	aQ = Fn8952(m, dS+805440, lN, Xl, lN, Xm, Xn, Xo)
	a = m.M
	if aQ == lN {
		i = zc
		j = h
		goto b
	}
	Xp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xq = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	Xr = m.G9
	Xs = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[173])))
	if Xq != Xr {
		goto ho
	}
	Xt = m.Env.PyDict_SetItem(m, lO, zd, aQ)
	a = m.M
	ze = Xt
hp:
	zf = 0
	if zf <= ze {
		goto hq
	}
	c = aQ
	d = zc
	e = 0
	f = zf
	g = h
	goto a
ho:
	Xu = m.Env.PyObject_SetItem(m, lO, zd, aQ)
	a = m.M
	ze = Xu
	goto hp
hq:
	zg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < zg {
		goto cy
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = zh
	if zh != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cy:
	zi = 757
	dT = m.G1
	lP = 0
	Xv = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[282])))
	Xw = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[92])))
	Xx = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[23])))
	Xy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[283])))
	aR = Fn8952(m, dT+805456, lP, Xv, lP, Xw, Xx, Xy)
	a = m.M
	if aR == lP {
		i = zi
		j = h
		goto b
	}
	Xz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XA = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	XB = m.G9
	XC = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[284])))
	if XA != XB {
		goto hr
	}
	XD = m.Env.PyDict_SetItem(m, lQ, zj, aR)
	a = m.M
	zk = XD
hs:
	zl = 0
	if zl <= zk {
		goto ht
	}
	c = aR
	d = zi
	e = 0
	f = zl
	g = h
	goto a
hr:
	XE = m.Env.PyObject_SetItem(m, lQ, zj, aR)
	a = m.M
	zk = XE
	goto hs
ht:
	zm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < zm {
		goto cz
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = zn
	if zn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cz:
	lR = 761
	dU = m.G1
	lS = 0
	XF = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[285])))
	XG = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[92])))
	XH = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[23])))
	XI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[286])))
	P = Fn8952(m, dU+805472, lS, XF, lS, XG, XH, XI)
	a = m.M
	if P == lS {
		i = lR
		j = h
		goto b
	}
	XJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ga = 0
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[287])))
	zo = m.Env.PyObject_CallObject(m, XL, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = zo
	if zo == ga {
		nH = ga
		goto H
	}
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[64])))
	aS = Fn8951(m, XN)
	a = m.M
	if aS == 0 {
		nH = ga
		goto H
	}
	XO = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[288])))
	XP = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	zq = *(*int32)(unsafe.Add(a, uint32(XP)+72))
	if zq == 0 {
		goto hu
	}
	XQ = m.T0[zq].(func(*base.Module, int32, int32) int32)(m, aS, zp)
	a = m.M
	lT = XQ
hv:
	if lT != 0 {
		goto hw
	}
	c = P
	d = lR
	e = 0
	f = aS
	g = h
	goto a
H:
	c = P
	d = lR
	e = 0
	f = nH
	g = h
	goto a
hu:
	XR = m.Env.PyObject_GetAttr(m, aS, zp)
	a = m.M
	lT = XR
	goto hv
hw:
	zr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < zr {
		goto cA
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = zs
	if zs != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cA:
	XS = *(*int32)(unsafe.Add(a, uint32(P)+56))
	*(*int32)(unsafe.Add(a, uint32(XS)+8)) = lT
	XT = m.G2
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = XT + 5518
	lU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XU = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	XV = m.G9
	XW = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[289])))
	if XU != XV {
		goto hx
	}
	XX = m.Env.PyDict_SetItem(m, lU, zt, P)
	a = m.M
	zu = XX
hy:
	zv = 0
	if zu < zv {
		nH = zv
		goto H
	}
	zw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < zw {
		goto cB
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = zx
	if zx != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cB:
	zy = 767
	dV = m.G1
	lV = 0
	XZ = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[290])))
	X0 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[92])))
	X1 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[23])))
	X2 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[291])))
	aT = Fn8952(m, dV+805488, lV, XZ, lV, X0, X1, X2)
	a = m.M
	if aT == lV {
		i = zy
		j = h
		goto b
	}
	X3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X4 = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	X5 = m.G9
	X6 = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[292])))
	if X4 != X5 {
		goto hz
	}
	X7 = m.Env.PyDict_SetItem(m, lW, zz, aT)
	a = m.M
	zA = X7
hA:
	zB = 0
	if zB <= zA {
		goto hB
	}
	c = aT
	d = zy
	e = 0
	f = zB
	g = h
	goto a
hx:
	XY = m.Env.PyObject_SetItem(m, lU, zt, P)
	a = m.M
	zu = XY
	goto hy
hz:
	X8 = m.Env.PyObject_SetItem(m, lW, zz, aT)
	a = m.M
	zA = X8
	goto hA
hB:
	zC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < zC {
		goto cC
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = zD
	if zD != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cC:
	zE = 771
	dW = m.G1
	lX = 0
	X9 = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[293])))
	Ya = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[92])))
	Yb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[23])))
	Yc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[294])))
	aU = Fn8952(m, dW+805504, lX, X9, lX, Ya, Yb, Yc)
	a = m.M
	if aU == lX {
		i = zE
		j = h
		goto b
	}
	Yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ye = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	Yf = m.G9
	Yg = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[62])))
	if Ye != Yf {
		goto hC
	}
	Yh = m.Env.PyDict_SetItem(m, lY, zF, aU)
	a = m.M
	zG = Yh
hD:
	zH = 0
	if zH <= zG {
		goto hE
	}
	c = aU
	d = zE
	e = 0
	f = zH
	g = h
	goto a
hC:
	Yi = m.Env.PyObject_SetItem(m, lY, zF, aU)
	a = m.M
	zG = Yi
	goto hD
hE:
	zI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < zI {
		goto cD
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = zJ
	if zJ != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cD:
	lZ = 780
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		L = lZ
		goto h
	}
	zK = 0
	Yj = m.G1
	Yk = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[217])))
	Yl = m.G5
	Ym = m.Env.PyDict_SetItem(m, aV, Yk, Yl)
	a = m.M
	if Ym < zK {
		FM = zK
		goto cE
	}
	gb = 0
	dX = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[295])))
	Yo = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[92])))
	Yp = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[23])))
	Yq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[296])))
	ai = Fn8952(m, dX+805520, gb, Yn, gb, Yo, Yp, Yq)
	a = m.M
	if ai == gb {
		FM = gb
		goto cE
	}
	Yr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+68)) = aV
	dY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dY {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dY + 1
	if dY == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
I:
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ys = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Yt = m.G9
	Yu = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[297])))
	if Ys != Yt {
		goto hF
	}
	Yv = m.Env.PyDict_SetItem(m, l1, zL, ai)
	a = m.M
	zM = Yv
hG:
	if 0 <= zM {
		goto hH
	}
	zN = 0
	c = zN
	d = lZ
	e = ai
	f = zN
	g = h
	goto a
cE:
	c = aV
	d = lZ
	e = 0
	f = FM
	g = h
	goto a
hF:
	Yw = m.Env.PyObject_SetItem(m, l1, zL, ai)
	a = m.M
	zM = Yw
	goto hG
hH:
	zO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < zO {
		goto cF
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = zP
	if zP != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cF:
	l2 = 804
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		L = l2
		goto h
	}
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[217])))
	Yz = m.G5
	YA = m.Env.PyDict_SetItem(m, aW, Yy, Yz)
	a = m.M
	if YA < 0 {
		goto cG
	}
	dZ = m.G1
	l3 = 0
	YB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[298])))
	YC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[92])))
	YD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[23])))
	YE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[299])))
	aj = Fn8952(m, dZ+805536, l3, YB, l3, YC, YD, YE)
	a = m.M
	if aj == l3 {
		goto cG
	}
	YF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = aW
	d0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0 + 1
	if d0 == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
J:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YG = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	YH = m.G9
	YI = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[300])))
	if YG != YH {
		goto hI
	}
	YJ = m.Env.PyDict_SetItem(m, l4, zQ, aj)
	a = m.M
	zR = YJ
hJ:
	zS = 0
	if zS <= zR {
		goto hK
	}
	c = aj
	d = l2
	e = 0
	f = zS
	g = h
	goto a
cG:
	FL = 0
	c = FL
	d = l2
	e = aW
	f = FL
	g = h
	goto a
hI:
	YK = m.Env.PyObject_SetItem(m, l4, zQ, aj)
	a = m.M
	zR = YK
	goto hJ
hK:
	zT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < zT {
		goto cH
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = zU
	if zU != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cH:
	l5 = 822
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		L = l5
		goto h
	}
	zV = 0
	YL = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[217])))
	YN = m.G5
	YO = m.Env.PyDict_SetItem(m, aX, YM, YN)
	a = m.M
	if YO < zV {
		FK = zV
		goto cI
	}
	gc = 0
	d1 = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[301])))
	YQ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[92])))
	YR = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[23])))
	YS = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[302])))
	ak = Fn8952(m, d1+805552, gc, YP, gc, YQ, YR, YS)
	a = m.M
	if ak == gc {
		FK = gc
		goto cI
	}
	YT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = aX
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d2 + 1
	if d2 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d2
	if d2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YU = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	YV = m.G9
	YW = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[303])))
	if YU != YV {
		goto hL
	}
	YX = m.Env.PyDict_SetItem(m, l6, zW, ak)
	a = m.M
	zX = YX
hM:
	if 0 <= zX {
		goto hN
	}
	zY = 0
	c = zY
	d = l5
	e = ak
	f = zY
	g = h
	goto a
cI:
	c = aX
	d = l5
	e = 0
	f = FK
	g = h
	goto a
hL:
	YY = m.Env.PyObject_SetItem(m, l6, zW, ak)
	a = m.M
	zX = YY
	goto hM
hN:
	zZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < zZ {
		goto cJ
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = z0
	if z0 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	z1 = 841
	d3 = m.G1
	l7 = 0
	YZ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[304])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[92])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[23])))
	Y2 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[305])))
	aY = Fn8952(m, d3+805568, l7, YZ, l7, Y0, Y1, Y2)
	a = m.M
	if aY == l7 {
		i = z1
		j = h
		goto b
	}
	Y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y4 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	Y5 = m.G9
	Y6 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[306])))
	if Y4 != Y5 {
		goto hO
	}
	Y7 = m.Env.PyDict_SetItem(m, l8, z2, aY)
	a = m.M
	z3 = Y7
hP:
	if 0 <= z3 {
		goto hQ
	}
	z4 = 0
	c = z4
	d = z1
	e = aY
	f = z4
	g = h
	goto a
hO:
	Y8 = m.Env.PyObject_SetItem(m, l8, z2, aY)
	a = m.M
	z3 = Y8
	goto hP
hQ:
	z5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < z5 {
		goto cK
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = z6
	if z6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cK:
	z7 = 851
	d4 = m.G1
	l9 = 0
	Y9 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[307])))
	Za = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[92])))
	Zb = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[23])))
	Zc = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[308])))
	aZ = Fn8952(m, d4+805584, l9, Y9, l9, Za, Zb, Zc)
	a = m.M
	if aZ == l9 {
		i = z7
		j = h
		goto b
	}
	Zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ze = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	Zf = m.G9
	Zg = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[309])))
	if Ze != Zf {
		goto hR
	}
	Zh = m.Env.PyDict_SetItem(m, ma, z8, aZ)
	a = m.M
	z9 = Zh
hS:
	if 0 <= z9 {
		goto hT
	}
	Aa = 0
	c = Aa
	d = z7
	e = aZ
	f = Aa
	g = h
	goto a
hR:
	Zi = m.Env.PyObject_SetItem(m, ma, z8, aZ)
	a = m.M
	z9 = Zi
	goto hS
hT:
	Ab = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Ab {
		goto cL
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Ac
	if Ac != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cL:
	Ad = 858
	d5 = m.G1
	mb = 0
	Zj = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[310])))
	Zk = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[92])))
	Zl = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[23])))
	Zm = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[311])))
	a0 = Fn8952(m, d5+805600, mb, Zj, mb, Zk, Zl, Zm)
	a = m.M
	if a0 == mb {
		i = Ad
		j = h
		goto b
	}
	Zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zo = *(*int32)(unsafe.Add(a, uint32(mc)+4))
	Zp = m.G9
	Zq = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Zq)+uint32(_consts[312])))
	if Zo != Zp {
		goto hU
	}
	Zr = m.Env.PyDict_SetItem(m, mc, Ae, a0)
	a = m.M
	Af = Zr
hV:
	if 0 <= Af {
		goto hW
	}
	Ag = 0
	c = Ag
	d = Ad
	e = a0
	f = Ag
	g = h
	goto a
hU:
	Zs = m.Env.PyObject_SetItem(m, mc, Ae, a0)
	a = m.M
	Af = Zs
	goto hV
hW:
	Ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Ah {
		goto cM
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Ai
	if Ai != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cM:
	md = 875
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		L = md
		goto h
	}
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[217])))
	Zv = m.G5
	Zw = m.Env.PyDict_SetItem(m, a1, Zu, Zv)
	a = m.M
	if Zw < 0 {
		goto cN
	}
	d6 = m.G1
	me = 0
	Zx = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[313])))
	Zy = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[92])))
	Zz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[23])))
	ZA = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[314])))
	al = Fn8952(m, d6+805616, me, Zx, me, Zy, Zz, ZA)
	a = m.M
	if al == me {
		goto cN
	}
	ZB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = a1
	d7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d7 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = d7 + 1
	if d7 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = d7
	if d7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
L:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZC = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	ZD = m.G9
	ZE = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[315])))
	if ZC != ZD {
		goto hX
	}
	ZF = m.Env.PyDict_SetItem(m, mf, Aj, al)
	a = m.M
	Ak = ZF
hY:
	Al = 0
	if Al <= Ak {
		goto hZ
	}
	c = al
	d = md
	e = 0
	f = Al
	g = h
	goto a
cN:
	FJ = 0
	c = FJ
	d = md
	e = a1
	f = FJ
	g = h
	goto a
hX:
	ZG = m.Env.PyObject_SetItem(m, mf, Aj, al)
	a = m.M
	Ak = ZG
	goto hY
hZ:
	Am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Am {
		goto cO
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = An
	if An != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cO:
	Ao = 889
	d8 = m.G1
	mg = 0
	ZH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[316])))
	ZI = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[92])))
	ZJ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[23])))
	ZK = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[317])))
	a2 = Fn8952(m, d8+805632, mg, ZH, mg, ZI, ZJ, ZK)
	a = m.M
	if a2 == mg {
		i = Ao
		j = h
		goto b
	}
	ZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZM = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	ZN = m.G9
	ZO = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[318])))
	if ZM != ZN {
		goto h0
	}
	ZP = m.Env.PyDict_SetItem(m, mh, Ap, a2)
	a = m.M
	Aq = ZP
h1:
	Ar = 0
	if Ar <= Aq {
		goto h2
	}
	c = a2
	d = Ao
	e = 0
	f = Ar
	g = h
	goto a
h0:
	ZQ = m.Env.PyObject_SetItem(m, mh, Ap, a2)
	a = m.M
	Aq = ZQ
	goto h1
h2:
	As = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < As {
		goto cP
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = At
	if At != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cP:
	Au = 905
	d9 = m.G1
	mi = 0
	ZR = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[319])))
	ZS = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[92])))
	ZT = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[23])))
	ZU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[320])))
	a3 = Fn8952(m, d9+805648, mi, ZR, mi, ZS, ZT, ZU)
	a = m.M
	if a3 == mi {
		i = Au
		j = h
		goto b
	}
	ZV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZW = *(*int32)(unsafe.Add(a, uint32(mj)+4))
	ZX = m.G9
	ZY = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[321])))
	if ZW != ZX {
		goto h3
	}
	ZZ = m.Env.PyDict_SetItem(m, mj, Av, a3)
	a = m.M
	Aw = ZZ
h4:
	Ax = 0
	if Ax <= Aw {
		goto h5
	}
	c = a3
	d = Au
	e = 0
	f = Ax
	g = h
	goto a
h3:
	Z0 = m.Env.PyObject_SetItem(m, mj, Av, a3)
	a = m.M
	Aw = Z0
	goto h4
h5:
	Ay = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ay {
		goto cQ
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Az
	if Az != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cQ:
	AA = 910
	ea = m.G1
	mk = 0
	Z1 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[322])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[92])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[23])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[323])))
	a4 = Fn8952(m, ea+805664, mk, Z1, mk, Z2, Z3, Z4)
	a = m.M
	if a4 == mk {
		i = AA
		j = h
		goto b
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z6 = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	Z7 = m.G9
	Z8 = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[324])))
	if Z6 != Z7 {
		goto h6
	}
	Z9 = m.Env.PyDict_SetItem(m, ml, AB, a4)
	a = m.M
	AC = Z9
h7:
	AD = 0
	if AD <= AC {
		goto h8
	}
	c = a4
	d = AA
	e = 0
	f = AD
	g = h
	goto a
h6:
	aaa = m.Env.PyObject_SetItem(m, ml, AB, a4)
	a = m.M
	AC = aaa
	goto h7
h8:
	AE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < AE {
		goto cR
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = AF
	if AF != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cR:
	mm = 934
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		L = mm
		goto h
	}
	AG = 0
	AH = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[325])))
	aac = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[33])))
	aad = m.Env.PyDict_SetItem(m, S, aab, aac)
	a = m.M
	if aad < AG {
		eR = AG
		goto r
	}
	AI = 0
	AJ = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[326])))
	aaf = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[33])))
	aag = m.Env.PyDict_SetItem(m, S, aae, aaf)
	a = m.M
	if aag < AI {
		eR = AI
		goto r
	}
	AK = 0
	AL = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[327])))
	aai = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[33])))
	aaj = m.Env.PyDict_SetItem(m, S, aah, aai)
	a = m.M
	if aaj < AK {
		eR = AK
		goto r
	}
	AM = 0
	AN = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[328])))
	aal = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[33])))
	aam = m.Env.PyDict_SetItem(m, S, aak, aal)
	a = m.M
	if aam < AM {
		eR = AM
		goto r
	}
	mn = 0
	eb = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[329])))
	aao = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[92])))
	aap = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[23])))
	aaq = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[330])))
	am = Fn8952(m, eb+805680, 8, aan, mn, aao, aap, aaq)
	a = m.M
	if am == mn {
		eR = mn
		goto r
	}
	aar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = S
	ec = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ec {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec + 1
	if ec == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ec
	if ec != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aas = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	aat = m.G9
	aau = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[331])))
	if aas != aat {
		goto h9
	}
	aav = m.Env.PyDict_SetItem(m, mo, AO, am)
	a = m.M
	AP = aav
ia:
	if 0 <= AP {
		goto ib
	}
	AQ = 0
	c = AQ
	d = mm
	e = am
	f = AQ
	g = h
	goto a
r:
	c = S
	d = mm
	e = 0
	f = eR
	g = h
	goto a
h9:
	aaw = m.Env.PyObject_SetItem(m, mo, AO, am)
	a = m.M
	AP = aaw
	goto ia
ib:
	AR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < AR {
		goto cS
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = AS
	if AS != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cS:
	ed = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[332])))
	aay = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[92])))
	aaz = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[23])))
	aaA = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[333])))
	an = Fn8952(m, ed+805696, 8, aax, 0, aay, aaz, aaA)
	a = m.M
	if an == 0 {
		mp = 0
		c = mp
		d = 944
		e = mp
		f = mp
		g = h
		goto a
	}
	aaB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	aaC = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = mq
	AT = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < AT {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(mq))) = AT + 1
ic:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaD = *(*int32)(unsafe.Add(a, uint32(mr)+4))
	aaE = m.G9
	aaF = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[335])))
	if aaD != aaE {
		goto id
	}
	aaG = m.Env.PyDict_SetItem(m, mr, AU, an)
	a = m.M
	AV = aaG
ie:
	if 0 <= AV {
		goto ig
	}
	AW = 0
	c = AW
	d = 944
	e = an
	f = AW
	g = h
	goto a
id:
	aaH = m.Env.PyObject_SetItem(m, mr, AU, an)
	a = m.M
	AV = aaH
	goto ie
ig:
	AX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < AX {
		goto cT
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = AY
	if AY != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cT:
	ms = 948
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		L = ms
		goto h
	}
	aaI = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[336])))
	aaK = m.G31
	aaL = m.Env.PyDict_SetItem(m, a5, aaJ, aaK)
	a = m.M
	if aaL < 0 {
		goto cU
	}
	ee = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[337])))
	AZ = 0
	aaN = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[92])))
	aaO = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[23])))
	aaP = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[338])))
	W = Fn8952(m, ee+805712, 8, aaM, AZ, aaN, aaO, aaP)
	a = m.M
	if W == AZ {
		goto cU
	}
	aaQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	aaR = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(aaR)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = mt
	A0 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < A0 {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(mt))) = A0 + 1
ih:
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = a5
	ef = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ef {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef + 1
	if ef == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
N:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaS = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	aaT = m.G9
	aaU = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[340])))
	if aaS != aaT {
		goto ii
	}
	aaV = m.Env.PyDict_SetItem(m, mu, A1, W)
	a = m.M
	A2 = aaV
ij:
	A3 = 0
	if A3 <= A2 {
		goto ik
	}
	c = W
	d = ms
	e = 0
	f = A3
	g = h
	goto a
cU:
	FI = 0
	c = FI
	d = ms
	e = a5
	f = FI
	g = h
	goto a
ii:
	aaW = m.Env.PyObject_SetItem(m, mu, A1, W)
	a = m.M
	A2 = aaW
	goto ij
ik:
	A4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < A4 {
		goto cV
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = A5
	if A5 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cV:
	A6 = 963
	eg = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[341])))
	A7 = 0
	aaY = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[92])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[23])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[342])))
	a6 = Fn8952(m, eg+805728, 8, aaX, A7, aaY, aaZ, aa0)
	a = m.M
	if a6 == A7 {
		i = A6
		j = h
		goto b
	}
	aa1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	mv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa2 = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	aa3 = m.G9
	aa4 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[343])))
	if aa2 != aa3 {
		goto il
	}
	aa5 = m.Env.PyDict_SetItem(m, mv, A8, a6)
	a = m.M
	A9 = aa5
im:
	Ba = 0
	if Ba <= A9 {
		goto in
	}
	c = a6
	d = A6
	e = 0
	f = Ba
	g = h
	goto a
il:
	aa6 = m.Env.PyObject_SetItem(m, mv, A8, a6)
	a = m.M
	A9 = aa6
	goto im
in:
	Bb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Bb {
		goto cW
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Bc
	if Bc != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cW:
	Bd = 970
	eh = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[344])))
	Be = 0
	aa8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[92])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[23])))
	aba = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[345])))
	a7 = Fn8952(m, eh+805744, 8, aa7, Be, aa8, aa9, aba)
	a = m.M
	if a7 == Be {
		i = Bd
		j = h
		goto b
	}
	abb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abc = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	abd = m.G9
	abe = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[346])))
	if abc != abd {
		goto io
	}
	abf = m.Env.PyDict_SetItem(m, mw, Bf, a7)
	a = m.M
	Bg = abf
ip:
	Bh = 0
	if Bh <= Bg {
		goto iq
	}
	c = a7
	d = Bd
	e = 0
	f = Bh
	g = h
	goto a
io:
	abg = m.Env.PyObject_SetItem(m, mw, Bf, a7)
	a = m.M
	Bg = abg
	goto ip
iq:
	Bi = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Bi {
		goto cX
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Bj
	if Bj != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cX:
	Bk = 996
	ei = m.G1
	mx = 0
	abh = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[347])))
	abi = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[92])))
	abj = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[23])))
	abk = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[348])))
	a8 = Fn8952(m, ei+805760, mx, abh, mx, abi, abj, abk)
	a = m.M
	if a8 == mx {
		i = Bk
		j = h
		goto b
	}
	abl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abm = *(*int32)(unsafe.Add(a, uint32(my)+4))
	abn = m.G9
	abo = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[349])))
	if abm != abn {
		goto ir
	}
	abp = m.Env.PyDict_SetItem(m, my, Bl, a8)
	a = m.M
	Bm = abp
is:
	Bn = 0
	if Bn <= Bm {
		goto it
	}
	c = a8
	d = Bk
	e = 0
	f = Bn
	g = h
	goto a
ir:
	abq = m.Env.PyObject_SetItem(m, my, Bl, a8)
	a = m.M
	Bm = abq
	goto is
it:
	Bo = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Bo {
		goto cY
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Bp
	if Bp != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cY:
	Bq = 1017
	ej = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[350])))
	Br = 0
	abs = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[92])))
	abt = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[23])))
	abu = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[351])))
	ao = Fn8952(m, ej+805776, 8, abr, Br, abs, abt, abu)
	a = m.M
	if ao == Br {
		i = Bq
		j = h
		goto b
	}
	abv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	abw = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = mz
	Bs = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < Bs {
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(mz))) = Bs + 1
iu:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abx = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	aby = m.G9
	abz = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[352])))
	if abx != aby {
		goto iv
	}
	abA = m.Env.PyDict_SetItem(m, mA, Bt, ao)
	a = m.M
	Bu = abA
iw:
	Bv = 0
	if Bv <= Bu {
		goto ix
	}
	c = ao
	d = Bq
	e = 0
	f = Bv
	g = h
	goto a
iv:
	abB = m.Env.PyObject_SetItem(m, mA, Bt, ao)
	a = m.M
	Bu = abB
	goto iw
ix:
	Bw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Bw {
		goto cZ
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Bx
	if Bx != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cZ:
	mB = 1065
	t = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if t == 0 {
		L = mB
		goto h
	}
	By = 0
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[66])))
	abE = m.G5
	abF = m.Env.PyDict_SetItem(m, t, abD, abE)
	a = m.M
	if abF < By {
		O = By
		goto i
	}
	Bz = 0
	BA = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[325])))
	abH = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[33])))
	abI = m.Env.PyDict_SetItem(m, t, abG, abH)
	a = m.M
	if abI < Bz {
		O = Bz
		goto i
	}
	BB = 0
	BC = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[327])))
	abK = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[33])))
	abL = m.Env.PyDict_SetItem(m, t, abJ, abK)
	a = m.M
	if abL < BB {
		O = BB
		goto i
	}
	BD = 0
	BE = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[328])))
	abN = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[33])))
	abO = m.Env.PyDict_SetItem(m, t, abM, abN)
	a = m.M
	if abO < BD {
		O = BD
		goto i
	}
	BF = 0
	abP = m.G1
	abQ = *(*int32)(unsafe.Add(a, uint32(abP)+uint32(_consts[353])))
	abR = m.G5
	abS = m.Env.PyDict_SetItem(m, t, abQ, abR)
	a = m.M
	if abS < BF {
		O = BF
		goto i
	}
	BG = 0
	abT = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[354])))
	abV = m.G5
	abW = m.Env.PyDict_SetItem(m, t, abU, abV)
	a = m.M
	if abW < BG {
		O = BG
		goto i
	}
	BH = 0
	abX = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[213])))
	abZ = m.G5
	ab0 = m.Env.PyDict_SetItem(m, t, abY, abZ)
	a = m.M
	if ab0 < BH {
		O = BH
		goto i
	}
	BI = 0
	ab1 = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(ab1)+uint32(_consts[214])))
	ab3 = m.G5
	ab4 = m.Env.PyDict_SetItem(m, t, ab2, ab3)
	a = m.M
	if ab4 < BI {
		O = BI
		goto i
	}
	BJ = 0
	ab5 = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[215])))
	ab7 = m.G5
	ab8 = m.Env.PyDict_SetItem(m, t, ab6, ab7)
	a = m.M
	if ab8 < BJ {
		O = BJ
		goto i
	}
	BK = 0
	ab9 = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[355])))
	acb = m.G5
	acc = m.Env.PyDict_SetItem(m, t, aca, acb)
	a = m.M
	if acc < BK {
		O = BK
		goto i
	}
	BL = 0
	acd = m.G1
	ace = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[356])))
	acf = m.G5
	acg = m.Env.PyDict_SetItem(m, t, ace, acf)
	a = m.M
	if acg < BL {
		O = BL
		goto i
	}
	BM = 0
	ach = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[357])))
	acj = m.G30
	ack = m.Env.PyDict_SetItem(m, t, aci, acj)
	a = m.M
	if ack < BM {
		O = BM
		goto i
	}
	mC = 0
	ek = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[358])))
	acm = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[92])))
	acn = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[23])))
	aco = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[359])))
	X = Fn8952(m, ek+805792, 8, acl, mC, acm, acn, aco)
	a = m.M
	if X == mC {
		O = mC
		goto i
	}
	acp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	acq = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = mD
	BN = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < BN {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = BN + 1
iy:
	*(*int32)(unsafe.Add(a, uint32(X)+68)) = t
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = el + 1
	if el == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acr = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	acs = m.G9
	act = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[360])))
	if acr != acs {
		goto iz
	}
	acu = m.Env.PyDict_SetItem(m, mE, BO, X)
	a = m.M
	BP = acu
iA:
	if 0 <= BP {
		goto iB
	}
	BQ = 0
	c = BQ
	d = mB
	e = X
	f = BQ
	g = h
	goto a
i:
	c = t
	d = mB
	e = 0
	f = O
	g = h
	goto a
iz:
	acv = m.Env.PyObject_SetItem(m, mE, BO, X)
	a = m.M
	BP = acv
	goto iA
iB:
	BR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < BR {
		goto c0
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = BS
	if BS != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
c0:
	em = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[361])))
	acx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[92])))
	acy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[23])))
	acz = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[362])))
	ap = Fn8952(m, em+805808, 8, acw, 0, acx, acy, acz)
	a = m.M
	if ap == 0 {
		mF = 0
		c = mF
		d = 1215
		e = mF
		f = mF
		g = h
		goto a
	}
	acA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	acB = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(ap)+64)) = mG
	BT = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < BT {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(mG))) = BT + 1
iC:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acC = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	acD = m.G9
	acE = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[364])))
	if acC != acD {
		goto iD
	}
	acF = m.Env.PyDict_SetItem(m, mH, BU, ap)
	a = m.M
	BV = acF
iE:
	if 0 <= BV {
		goto iF
	}
	BW = 0
	c = BW
	d = 1215
	e = ap
	f = BW
	g = h
	goto a
iD:
	acG = m.Env.PyObject_SetItem(m, mH, BU, ap)
	a = m.M
	BV = acG
	goto iE
iF:
	BX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < BX {
		goto c1
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = BY
	if BY != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c1:
	mI = 1251
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		L = mI
		goto h
	}
	acH = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[336])))
	acJ = m.G31
	acK = m.Env.PyDict_SetItem(m, a9, acI, acJ)
	a = m.M
	if acK < 0 {
		goto c2
	}
	en = m.G1
	acL = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[365])))
	BZ = 0
	acM = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[92])))
	acN = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[23])))
	acO = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[366])))
	Y = Fn8952(m, en+805824, 8, acL, BZ, acM, acN, acO)
	a = m.M
	if Y == BZ {
		goto c2
	}
	acP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	acQ = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = mJ
	B0 = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < B0 {
		goto iG
	}
	*(*int32)(unsafe.Add(a, uint32(mJ))) = B0 + 1
iG:
	*(*int32)(unsafe.Add(a, uint32(Y)+68)) = a9
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo + 1
	if eo == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo
	if eo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
P:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acR = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	acS = m.G9
	acT = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(acT)+uint32(_consts[367])))
	if acR != acS {
		goto iH
	}
	acU = m.Env.PyDict_SetItem(m, mK, B1, Y)
	a = m.M
	B2 = acU
iI:
	B3 = 0
	if B3 <= B2 {
		goto iJ
	}
	c = Y
	d = mI
	e = 0
	f = B3
	g = h
	goto a
c2:
	FH = 0
	c = FH
	d = mI
	e = a9
	f = FH
	g = h
	goto a
iH:
	acV = m.Env.PyObject_SetItem(m, mK, B1, Y)
	a = m.M
	B2 = acV
	goto iI
iJ:
	B4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < B4 {
		goto c3
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = B5
	if B5 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
c3:
	B6 = 1297
	ep = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[368])))
	B7 = 0
	acX = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[92])))
	acY = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[23])))
	acZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[369])))
	ba = Fn8952(m, ep+805840, 8, acW, B7, acX, acY, acZ)
	a = m.M
	if ba == B7 {
		i = B6
		j = h
		goto b
	}
	ac0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac1 = *(*int32)(unsafe.Add(a, uint32(mL)+4))
	ac2 = m.G9
	ac3 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[370])))
	if ac1 != ac2 {
		goto iK
	}
	ac4 = m.Env.PyDict_SetItem(m, mL, B8, ba)
	a = m.M
	B9 = ac4
iL:
	Ca = 0
	if Ca <= B9 {
		goto iM
	}
	c = ba
	d = B6
	e = 0
	f = Ca
	g = h
	goto a
iK:
	ac5 = m.Env.PyObject_SetItem(m, mL, B8, ba)
	a = m.M
	B9 = ac5
	goto iL
iM:
	Cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Cb {
		goto c4
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = Cc
	if Cc != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
c4:
	Cd = 1301
	eq = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[371])))
	Ce = 0
	ac7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[92])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[23])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[372])))
	bb = Fn8952(m, eq+805856, 8, ac6, Ce, ac7, ac8, ac9)
	a = m.M
	if bb == Ce {
		i = Cd
		j = h
		goto b
	}
	ada = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adb = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	adc = m.G9
	add = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[373])))
	if adb != adc {
		goto iN
	}
	ade = m.Env.PyDict_SetItem(m, mM, Cf, bb)
	a = m.M
	Cg = ade
iO:
	Ch = 0
	if Ch <= Cg {
		goto iP
	}
	c = bb
	d = Cd
	e = 0
	f = Ch
	g = h
	goto a
iN:
	adf = m.Env.PyObject_SetItem(m, mM, Cf, bb)
	a = m.M
	Cg = adf
	goto iO
iP:
	Ci = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Ci {
		goto c5
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = Cj
	if Cj != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
c5:
	mN = 1326
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		L = mN
		goto h
	}
	Ck = 0
	adg = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(adg)+uint32(_consts[212])))
	adi = m.G30
	adj = m.Env.PyDict_SetItem(m, T, adh, adi)
	a = m.M
	if adj < Ck {
		eQ = Ck
		goto s
	}
	Cl = 0
	adk = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[213])))
	adm = m.G5
	adn = m.Env.PyDict_SetItem(m, T, adl, adm)
	a = m.M
	if adn < Cl {
		eQ = Cl
		goto s
	}
	Cm = 0
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[214])))
	adq = m.G5
	adr = m.Env.PyDict_SetItem(m, T, adp, adq)
	a = m.M
	if adr < Cm {
		eQ = Cm
		goto s
	}
	Cn = 0
	ads = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[215])))
	adu = m.G5
	adv = m.Env.PyDict_SetItem(m, T, adt, adu)
	a = m.M
	if adv < Cn {
		eQ = Cn
		goto s
	}
	mO = 0
	er = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[374])))
	adx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[92])))
	ady = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[23])))
	adz = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[375])))
	aq = Fn8952(m, er+805872, 8, adw, mO, adx, ady, adz)
	a = m.M
	if aq == mO {
		eQ = mO
		goto s
	}
	adA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+68)) = T
	es = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < es {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = es + 1
	if es == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adB = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	adC = m.G9
	adD = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[376])))
	if adB != adC {
		goto iQ
	}
	adE = m.Env.PyDict_SetItem(m, mP, Co, aq)
	a = m.M
	Cp = adE
iR:
	if 0 <= Cp {
		goto iS
	}
	Cq = 0
	c = Cq
	d = mN
	e = aq
	f = Cq
	g = h
	goto a
s:
	c = T
	d = mN
	e = 0
	f = eQ
	g = h
	goto a
iQ:
	adF = m.Env.PyObject_SetItem(m, mP, Co, aq)
	a = m.M
	Cp = adF
	goto iR
iS:
	Cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Cr {
		goto c6
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Cs
	if Cs != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
c6:
	gd = 1386
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		L = gd
		goto h
	}
	Ct = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[325])))
	adH = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[33])))
	adI = m.Env.PyDict_SetItem(m, K, adG, adH)
	a = m.M
	if !(0 <= adI) {
		Cu = 0
		c = Cu
		d = gd
		e = K
		f = Cu
		g = h
		goto a
	}
	Cv = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[327])))
	adK = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[33])))
	adL = m.Env.PyDict_SetItem(m, K, adJ, adK)
	a = m.M
	if adL < 0 {
		goto p
	}
	Cw = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[328])))
	adN = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[33])))
	adO = m.Env.PyDict_SetItem(m, K, adM, adN)
	a = m.M
	if adO < 0 {
		goto p
	}
	adP = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[377])))
	adR = m.G5
	adS = m.Env.PyDict_SetItem(m, K, adQ, adR)
	a = m.M
	if adS < 0 {
		goto p
	}
	adT = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[378])))
	adV = m.G5
	adW = m.Env.PyDict_SetItem(m, K, adU, adV)
	a = m.M
	if adW < 0 {
		goto p
	}
	adX = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[353])))
	adZ = m.G5
	ad0 = m.Env.PyDict_SetItem(m, K, adY, adZ)
	a = m.M
	if ad0 < 0 {
		goto p
	}
	et = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[379])))
	Cx = 0
	ad2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[92])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[23])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[380])))
	Z = Fn8952(m, et+805888, 8, ad1, Cx, ad2, ad3, ad4)
	a = m.M
	if Z == Cx {
		goto p
	}
	ad5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	ad6 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ad6)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = mQ
	Cy = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < Cy {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Cy + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = K
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eu + 1
	if eu == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad7 = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	ad8 = m.G9
	ad9 = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[381])))
	if ad7 != ad8 {
		goto iU
	}
	aea = m.Env.PyDict_SetItem(m, mR, Cz, Z)
	a = m.M
	CA = aea
iV:
	if 0 <= CA {
		goto iW
	}
	b5 = Z
	b6 = gd
	b7 = h
	goto o
p:
	FG = 0
	c = FG
	d = gd
	e = K
	f = FG
	g = h
	goto a
iU:
	aeb = m.Env.PyObject_SetItem(m, mR, Cz, Z)
	a = m.M
	CA = aeb
	goto iV
iW:
	CB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < CB {
		goto c7
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = CC
	if CC != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
c7:
	CD = 1520
	ev = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[382])))
	CE = 0
	aed = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[92])))
	aee = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[23])))
	aef = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[383])))
	Q = Fn8952(m, ev+805904, 8, aec, CE, aed, aee, aef)
	a = m.M
	if Q == CE {
		i = CD
		j = h
		goto b
	}
	aeg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	aeh = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[287])))
	CF = 0
	CG = m.Env.PyObject_CallObject(m, aei, CF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = CG
	if CG == CF {
		goto c8
	}
	aej = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[57])))
	bc = Fn8951(m, aek)
	a = m.M
	if bc != 0 {
		goto iX
	}
	FF = 0
iY:
	c = Q
	d = 1521
	e = FF
	f = 0
	g = h
	goto a
c8:
	b5 = Q
	b6 = CD
	b7 = h
	goto o
iX:
	ael = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[384])))
	aem = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	CI = *(*int32)(unsafe.Add(a, uint32(aem)+72))
	if CI == 0 {
		goto iZ
	}
	aen = m.T0[CI].(func(*base.Module, int32, int32) int32)(m, bc, CH)
	a = m.M
	mS = aen
i0:
	if mS != 0 {
		goto i1
	}
	FF = bc
	goto iY
iZ:
	aeo = m.Env.PyObject_GetAttr(m, bc, CH)
	a = m.M
	mS = aeo
	goto i0
i1:
	CJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < CJ {
		goto c9
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = CK
	if CK != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
c9:
	aep = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	*(*int32)(unsafe.Add(a, uint32(aep)+8)) = mS
	aeq = m.G2
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = aeq + 5519
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aer = *(*int32)(unsafe.Add(a, uint32(mT)+4))
	aes = m.G9
	aet = m.G1
	CL = *(*int32)(unsafe.Add(a, uint32(aet)+uint32(_consts[385])))
	if aer != aes {
		goto i2
	}
	aeu = m.Env.PyDict_SetItem(m, mT, CL, Q)
	a = m.M
	CM = aeu
i3:
	if CM < 0 {
		goto c8
	}
	CN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < CN {
		goto da
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = CO
	if CO != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
da:
	CP = 1532
	ew = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[386])))
	CQ = 0
	aex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[92])))
	aey = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[23])))
	aez = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[387])))
	bd = Fn8952(m, ew+805920, 8, aew, CQ, aex, aey, aez)
	a = m.M
	if bd == CQ {
		i = CP
		j = h
		goto b
	}
	aeA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeB = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	aeC = m.G9
	aeD = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[388])))
	if aeB != aeC {
		goto i4
	}
	aeE = m.Env.PyDict_SetItem(m, mU, CR, bd)
	a = m.M
	CS = aeE
i5:
	if 0 <= CS {
		goto i6
	}
	b5 = bd
	b6 = CP
	b7 = h
	goto o
i2:
	aev = m.Env.PyObject_SetItem(m, mT, CL, Q)
	a = m.M
	CM = aev
	goto i3
i4:
	aeF = m.Env.PyObject_SetItem(m, mU, CR, bd)
	a = m.M
	CS = aeF
	goto i5
i6:
	CT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < CT {
		goto db
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = CU
	if CU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
db:
	CV = 1540
	ex = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[389])))
	CW = 0
	aeH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[92])))
	aeI = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[23])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[390])))
	I = Fn8952(m, ex+805936, 8, aeG, CW, aeH, aeI, aeJ)
	a = m.M
	if I == CW {
		i = CV
		j = h
		goto b
	}
	aeK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	aeL = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[391])))
	CX = 0
	CY = m.Env.PyObject_CallObject(m, aeM, CX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = CY
	if CY == CX {
		goto dc
	}
	aeN = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[57])))
	be = Fn8951(m, aeO)
	a = m.M
	if be != 0 {
		goto i7
	}
	CZ = 0
	c = I
	d = 1543
	e = CZ
	f = CZ
	g = h
	goto a
dc:
	b5 = I
	b6 = CV
	b7 = h
	goto o
i7:
	aeP = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(aeP)+uint32(_consts[392])))
	aeQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	C1 = *(*int32)(unsafe.Add(a, uint32(aeQ)+72))
	if C1 == 0 {
		goto i8
	}
	aeR = m.T0[C1].(func(*base.Module, int32, int32) int32)(m, be, C0)
	a = m.M
	mV = aeR
i9:
	if mV != 0 {
		goto ja
	}
	c = I
	d = 1543
	e = 0
	f = be
	g = h
	goto a
i8:
	aeS = m.Env.PyObject_GetAttr(m, be, C0)
	a = m.M
	mV = aeS
	goto i9
ja:
	C2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < C2 {
		goto dd
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = C3
	if C3 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dd:
	aeT = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(aeT)+8)) = mV
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[57])))
	bf = Fn8951(m, aeV)
	a = m.M
	if bf != 0 {
		goto jb
	}
	FE = 0
jc:
	c = I
	d = 1544
	e = FE
	f = 0
	g = h
	goto a
jb:
	aeW = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[393])))
	aeX = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	C5 = *(*int32)(unsafe.Add(a, uint32(aeX)+72))
	if C5 == 0 {
		goto jd
	}
	aeY = m.T0[C5].(func(*base.Module, int32, int32) int32)(m, bf, C4)
	a = m.M
	mW = aeY
je:
	if mW != 0 {
		goto jf
	}
	FE = bf
	goto jc
jd:
	aeZ = m.Env.PyObject_GetAttr(m, bf, C4)
	a = m.M
	mW = aeZ
	goto je
jf:
	C6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < C6 {
		goto de
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = C7
	if C7 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
de:
	ae0 = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(ae0)+12)) = mW
	ae1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = ae1 + 5520
	mX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae2 = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	ae3 = m.G9
	ae4 = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[394])))
	if ae2 != ae3 {
		goto jg
	}
	ae5 = m.Env.PyDict_SetItem(m, mX, C8, I)
	a = m.M
	C9 = ae5
jh:
	if C9 < 0 {
		goto dc
	}
	Da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Da {
		goto df
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Db
	if Db != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
df:
	mY = 1685
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		L = mY
		goto h
	}
	ae7 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[66])))
	ae9 = m.G5
	afa = m.Env.PyDict_SetItem(m, aa, ae8, ae9)
	a = m.M
	if afa < 0 {
		goto w
	}
	afb = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[214])))
	afd = m.G5
	afe = m.Env.PyDict_SetItem(m, aa, afc, afd)
	a = m.M
	if afe < 0 {
		goto w
	}
	aff = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[215])))
	afh = m.G5
	afi = m.Env.PyDict_SetItem(m, aa, afg, afh)
	a = m.M
	if afi < 0 {
		goto w
	}
	ey = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[395])))
	Dc = 0
	afk = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[92])))
	afl = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[23])))
	afm = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[396])))
	ar = Fn8952(m, ey+805952, 8, afj, Dc, afk, afl, afm)
	a = m.M
	if ar == Dc {
		goto w
	}
	afn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = aa
	ez = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ez {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ez + 1
	if ez == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ez
	if ez != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afo = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	afp = m.G9
	afq = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[397])))
	if afo != afp {
		goto ji
	}
	afr = m.Env.PyDict_SetItem(m, mZ, Dd, ar)
	a = m.M
	De = afr
jj:
	if 0 <= De {
		goto jk
	}
	Df = 0
	c = Df
	d = mY
	e = Df
	f = ar
	g = h
	goto a
jg:
	ae6 = m.Env.PyObject_SetItem(m, mX, C8, I)
	a = m.M
	C9 = ae6
	goto jh
w:
	b5 = aa
	b6 = mY
	b7 = h
	goto o
ji:
	afs = m.Env.PyObject_SetItem(m, mZ, Dd, ar)
	a = m.M
	De = afs
	goto jj
jk:
	Dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Dg {
		goto dg
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Dh
	if Dh != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
dg:
	eA = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[398])))
	afu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[92])))
	afv = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[23])))
	afw = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[399])))
	bg = Fn8952(m, eA+805968, 8, aft, 0, afu, afv, afw)
	a = m.M
	if bg == 0 {
		m0 = 0
		c = m0
		d = 1714
		e = m0
		f = m0
		g = h
		goto a
	}
	afx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afy = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	afz = m.G9
	afA = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[400])))
	if afy != afz {
		goto jl
	}
	afB = m.Env.PyDict_SetItem(m, m1, Di, bg)
	a = m.M
	Dj = afB
jm:
	if 0 <= Dj {
		goto jn
	}
	Dk = 0
	c = Dk
	d = 1714
	e = Dk
	f = bg
	g = h
	goto a
jl:
	afC = m.Env.PyObject_SetItem(m, m1, Di, bg)
	a = m.M
	Dj = afC
	goto jm
jn:
	Dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Dl {
		goto dh
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Dm
	if Dm != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dh:
	eB = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[401])))
	afE = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[92])))
	afF = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[23])))
	afG = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[402])))
	bh = Fn8952(m, eB+805984, 8, afD, 0, afE, afF, afG)
	a = m.M
	if bh == 0 {
		m2 = 0
		c = m2
		d = 1730
		e = m2
		f = m2
		g = h
		goto a
	}
	afH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afI = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	afJ = m.G9
	afK = m.G1
	Dn = *(*int32)(unsafe.Add(a, uint32(afK)+uint32(_consts[403])))
	if afI != afJ {
		goto jo
	}
	afL = m.Env.PyDict_SetItem(m, m3, Dn, bh)
	a = m.M
	Do = afL
jp:
	if 0 <= Do {
		goto jq
	}
	Dp = 0
	c = Dp
	d = 1730
	e = Dp
	f = bh
	g = h
	goto a
jo:
	afM = m.Env.PyObject_SetItem(m, m3, Dn, bh)
	a = m.M
	Do = afM
	goto jp
jq:
	Dq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Dq {
		goto di
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Dr
	if Dr != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
di:
	eC = m.G1
	Ds = 0
	afN = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[404])))
	afO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[92])))
	afP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[23])))
	afQ = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[405])))
	bi = Fn8952(m, eC+806000, Ds, afN, Ds, afO, afP, afQ)
	a = m.M
	if bi == 0 {
		m4 = 0
		c = m4
		d = 1746
		e = m4
		f = m4
		g = h
		goto a
	}
	afR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afS = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	afT = m.G9
	afU = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[406])))
	if afS != afT {
		goto jr
	}
	afV = m.Env.PyDict_SetItem(m, m5, Dt, bi)
	a = m.M
	Du = afV
js:
	if 0 <= Du {
		goto jt
	}
	Dv = 0
	c = Dv
	d = 1746
	e = Dv
	f = bi
	g = h
	goto a
jr:
	afW = m.Env.PyObject_SetItem(m, m5, Dt, bi)
	a = m.M
	Du = afW
	goto js
jt:
	Dw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Dw {
		goto dj
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Dx
	if Dx != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dj:
	m6 = 1759
	eD = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[407])))
	Dy = 0
	afY = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[92])))
	afZ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[23])))
	af0 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[408])))
	v = Fn8952(m, eD+806016, 8, afX, Dy, afY, afZ, af0)
	a = m.M
	if v == Dy {
		i = m6
		j = h
		goto b
	}
	af1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	af2 = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[409])))
	Dz = m.Env.PyObject_CallObject(m, af3, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = Dz
	if Dz == 0 {
		DA = 0
		c = DA
		d = m6
		e = DA
		f = v
		g = h
		goto a
	}
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[59])))
	bj = Fn8951(m, af5)
	a = m.M
	if bj != 0 {
		goto ju
	}
	FD = 0
jv:
	c = FD
	d = 1760
	e = 0
	f = v
	g = h
	goto a
ju:
	af6 = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[410])))
	af7 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	DC = *(*int32)(unsafe.Add(a, uint32(af7)+72))
	if DC == 0 {
		goto jw
	}
	af8 = m.T0[DC].(func(*base.Module, int32, int32) int32)(m, bj, DB)
	a = m.M
	m7 = af8
jx:
	if m7 != 0 {
		goto jy
	}
	FD = bj
	goto jv
jw:
	af9 = m.Env.PyObject_GetAttr(m, bj, DB)
	a = m.M
	m7 = af9
	goto jx
jy:
	DD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < DD {
		goto dk
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = DE
	if DE != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
dk:
	aga = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(aga)+8)) = m7
	agb = m.G1
	agc = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[59])))
	bk = Fn8951(m, agc)
	a = m.M
	if bk != 0 {
		goto jz
	}
	DF = 0
	FB = DF
	FC = DF
jA:
	c = FB
	d = 1761
	e = FC
	f = v
	g = h
	goto a
jz:
	agd = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[410])))
	age = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	DH = *(*int32)(unsafe.Add(a, uint32(age)+72))
	if DH == 0 {
		goto jB
	}
	agf = m.T0[DH].(func(*base.Module, int32, int32) int32)(m, bk, DG)
	a = m.M
	m8 = agf
jC:
	if m8 != 0 {
		goto jD
	}
	FB = 0
	FC = bk
	goto jA
jB:
	agg = m.Env.PyObject_GetAttr(m, bk, DG)
	a = m.M
	m8 = agg
	goto jC
jD:
	DI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < DI {
		goto dl
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = DJ
	if DJ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dl:
	agh = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(agh)+12)) = m8
	agi = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[59])))
	bl = Fn8951(m, agj)
	a = m.M
	if bl != 0 {
		goto jE
	}
	FA = 0
jF:
	c = FA
	d = 1762
	e = 0
	f = v
	g = h
	goto a
jE:
	agk = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[410])))
	agl = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(agl)+72))
	if DL == 0 {
		goto jG
	}
	agm = m.T0[DL].(func(*base.Module, int32, int32) int32)(m, bl, DK)
	a = m.M
	m9 = agm
jH:
	if m9 != 0 {
		goto jI
	}
	FA = bl
	goto jF
jG:
	agn = m.Env.PyObject_GetAttr(m, bl, DK)
	a = m.M
	m9 = agn
	goto jH
jI:
	DM = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < DM {
		goto dm
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = DN
	if DN != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
dm:
	ago = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(ago)+16)) = m9
	agp = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = agp + 5521
	na = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agq = *(*int32)(unsafe.Add(a, uint32(na)+4))
	agr = m.G9
	ags = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[411])))
	if agq != agr {
		goto jJ
	}
	agt = m.Env.PyDict_SetItem(m, na, DO, v)
	a = m.M
	DP = agt
jK:
	if 0 <= DP {
		goto jL
	}
	DQ = 0
	c = DQ
	d = m6
	e = DQ
	f = v
	g = h
	goto a
jJ:
	agu = m.Env.PyObject_SetItem(m, na, DO, v)
	a = m.M
	DP = agu
	goto jK
jL:
	DR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < DR {
		goto dn
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = DS
	if DS != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
dn:
	nb = 1795
	eE = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[412])))
	DT = 0
	agw = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[92])))
	agx = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[23])))
	agy = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[413])))
	w = Fn8952(m, eE+806032, 8, agv, DT, agw, agx, agy)
	a = m.M
	if w == DT {
		i = nb
		j = h
		goto b
	}
	agz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	agA = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[409])))
	DU = m.Env.PyObject_CallObject(m, agB, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = DU
	if DU == 0 {
		DV = 0
		c = DV
		d = nb
		e = DV
		f = w
		g = h
		goto a
	}
	agC = m.G1
	agD = *(*int32)(unsafe.Add(a, uint32(agC)+uint32(_consts[59])))
	bm = Fn8951(m, agD)
	a = m.M
	if bm == 0 {
		goto do
	}
	agE = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[410])))
	agF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	DX = *(*int32)(unsafe.Add(a, uint32(agF)+72))
	if DX == 0 {
		goto jM
	}
	agG = m.T0[DX].(func(*base.Module, int32, int32) int32)(m, bm, DW)
	a = m.M
	nc = agG
jN:
	if nc != 0 {
		goto jO
	}
	Fy = 0
	Fz = bm
jP:
	c = Fy
	d = 1796
	e = Fz
	f = w
	g = h
	goto a
dp:
	Fy = Fx
	Fz = 0
	goto jP
do:
	Fx = 0
	goto dp
jM:
	agH = m.Env.PyObject_GetAttr(m, bm, DW)
	a = m.M
	nc = agH
	goto jN
jO:
	DY = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < DY {
		goto dq
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = DZ
	if DZ != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
dq:
	agI = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agI)+8)) = nc
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[59])))
	bn = Fn8951(m, agK)
	a = m.M
	if bn == 0 {
		goto do
	}
	agL = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[410])))
	agM = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	D1 = *(*int32)(unsafe.Add(a, uint32(agM)+72))
	if D1 == 0 {
		goto jQ
	}
	agN = m.T0[D1].(func(*base.Module, int32, int32) int32)(m, bn, D0)
	a = m.M
	nd = agN
jR:
	if nd != 0 {
		goto jS
	}
	Fx = bn
	goto dp
jQ:
	agO = m.Env.PyObject_GetAttr(m, bn, D0)
	a = m.M
	nd = agO
	goto jR
jS:
	D2 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < D2 {
		goto dr
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = D3
	if D3 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dr:
	agP = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agP)+12)) = nd
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[59])))
	bo = Fn8951(m, agR)
	a = m.M
	if bo == 0 {
		D4 = 0
		c = D4
		d = 1797
		e = D4
		f = w
		g = h
		goto a
	}
	agS = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[410])))
	agT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	D6 = *(*int32)(unsafe.Add(a, uint32(agT)+72))
	if D6 == 0 {
		goto jT
	}
	agU = m.T0[D6].(func(*base.Module, int32, int32) int32)(m, bo, D5)
	a = m.M
	ne = agU
jU:
	if ne != 0 {
		goto jV
	}
	c = 0
	d = 1797
	e = bo
	f = w
	g = h
	goto a
jT:
	agV = m.Env.PyObject_GetAttr(m, bo, D5)
	a = m.M
	ne = agV
	goto jU
jV:
	D7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < D7 {
		goto ds
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = D8
	if D8 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ds:
	agW = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(agW)+16)) = ne
	agX = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = agX + 5522
	nf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agY = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	agZ = m.G9
	ag0 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[414])))
	if agY != agZ {
		goto jW
	}
	ag1 = m.Env.PyDict_SetItem(m, nf, D9, w)
	a = m.M
	Ea = ag1
jX:
	if 0 <= Ea {
		goto jY
	}
	Eb = 0
	c = Eb
	d = nb
	e = Eb
	f = w
	g = h
	goto a
jW:
	ag2 = m.Env.PyObject_SetItem(m, nf, D9, w)
	a = m.M
	Ea = ag2
	goto jX
jY:
	Ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Ec {
		goto dt
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Ed
	if Ed != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
dt:
	eF = m.G1
	Ee = 0
	ag3 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[415])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[92])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[23])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[416])))
	bp = Fn8952(m, eF+806048, Ee, ag3, Ee, ag4, ag5, ag6)
	a = m.M
	if bp == 0 {
		ng = 0
		c = ng
		d = 1829
		e = ng
		f = ng
		g = h
		goto a
	}
	ag7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag8 = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ag9 = m.G9
	aha = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[417])))
	if ag8 != ag9 {
		goto jZ
	}
	ahb = m.Env.PyDict_SetItem(m, nh, Ef, bp)
	a = m.M
	Eg = ahb
j0:
	if 0 <= Eg {
		goto j1
	}
	Eh = 0
	c = Eh
	d = 1829
	e = Eh
	f = bp
	g = h
	goto a
jZ:
	ahc = m.Env.PyObject_SetItem(m, nh, Ef, bp)
	a = m.M
	Eg = ahc
	goto j0
j1:
	Ei = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Ei {
		goto du
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Ej
	if Ej != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
du:
	eG = m.G1
	Ek = 0
	ahd = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[418])))
	ahe = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[92])))
	ahf = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[23])))
	ahg = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[419])))
	bq = Fn8952(m, eG+806064, Ek, ahd, Ek, ahe, ahf, ahg)
	a = m.M
	if bq == 0 {
		ni = 0
		c = ni
		d = 1834
		e = ni
		f = ni
		g = h
		goto a
	}
	ahh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahi = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	ahj = m.G9
	ahk = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[420])))
	if ahi != ahj {
		goto j2
	}
	ahl = m.Env.PyDict_SetItem(m, nj, El, bq)
	a = m.M
	Em = ahl
j3:
	if 0 <= Em {
		goto j4
	}
	En = 0
	c = En
	d = 1834
	e = En
	f = bq
	g = h
	goto a
j2:
	ahm = m.Env.PyObject_SetItem(m, nj, El, bq)
	a = m.M
	Em = ahm
	goto j3
j4:
	Eo = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Eo {
		goto dv
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ep
	if Ep != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
dv:
	eH = m.G1
	Eq = 0
	ahn = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[421])))
	aho = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[92])))
	ahp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[23])))
	ahq = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[422])))
	br = Fn8952(m, eH+806080, Eq, ahn, Eq, aho, ahp, ahq)
	a = m.M
	if br == 0 {
		nk = 0
		c = nk
		d = 1851
		e = nk
		f = nk
		g = h
		goto a
	}
	ahr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahs = *(*int32)(unsafe.Add(a, uint32(nl)+4))
	aht = m.G9
	ahu = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[423])))
	if ahs != aht {
		goto j5
	}
	ahv = m.Env.PyDict_SetItem(m, nl, Er, br)
	a = m.M
	Es = ahv
j6:
	if 0 <= Es {
		goto j7
	}
	Et = 0
	c = Et
	d = 1851
	e = Et
	f = br
	g = h
	goto a
j5:
	ahw = m.Env.PyObject_SetItem(m, nl, Er, br)
	a = m.M
	Es = ahw
	goto j6
j7:
	Eu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Eu {
		goto dw
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Ev
	if Ev != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
dw:
	eI = m.G1
	Ew = 0
	ahx = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[424])))
	ahy = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[92])))
	ahz = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[23])))
	ahA = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[425])))
	bs = Fn8952(m, eI+806096, Ew, ahx, Ew, ahy, ahz, ahA)
	a = m.M
	if bs == 0 {
		nm = 0
		c = nm
		d = 1901
		e = nm
		f = nm
		g = h
		goto a
	}
	ahB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahC = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	ahD = m.G9
	ahE = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[426])))
	if ahC != ahD {
		goto j8
	}
	ahF = m.Env.PyDict_SetItem(m, nn, Ex, bs)
	a = m.M
	Ey = ahF
j9:
	if 0 <= Ey {
		goto ka
	}
	Ez = 0
	c = Ez
	d = 1901
	e = Ez
	f = bs
	g = h
	goto a
j8:
	ahG = m.Env.PyObject_SetItem(m, nn, Ex, bs)
	a = m.M
	Ey = ahG
	goto j9
ka:
	EA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < EA {
		goto dx
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = EB
	if EB != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
dx:
	eJ = m.G1
	EC = 0
	ahH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[427])))
	ahI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[92])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[23])))
	ahK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[428])))
	bt = Fn8952(m, eJ+806112, EC, ahH, EC, ahI, ahJ, ahK)
	a = m.M
	if bt == 0 {
		no = 0
		c = no
		d = 1975
		e = no
		f = no
		g = h
		goto a
	}
	ahL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahM = *(*int32)(unsafe.Add(a, uint32(np)+4))
	ahN = m.G9
	ahO = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[429])))
	if ahM != ahN {
		goto kb
	}
	ahP = m.Env.PyDict_SetItem(m, np, ED, bt)
	a = m.M
	EE = ahP
kc:
	if 0 <= EE {
		goto kd
	}
	EF = 0
	c = EF
	d = 1975
	e = EF
	f = bt
	g = h
	goto a
kb:
	ahQ = m.Env.PyObject_SetItem(m, np, ED, bt)
	a = m.M
	EE = ahQ
	goto kc
kd:
	EG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < EG {
		goto dy
	}
	EH = EG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = EH
	if EH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dy:
	eK = m.G1
	EI = 0
	ahR = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[430])))
	ahS = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[92])))
	ahT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[23])))
	ahU = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[431])))
	bu = Fn8952(m, eK+806128, EI, ahR, EI, ahS, ahT, ahU)
	a = m.M
	if bu == 0 {
		nq = 0
		c = nq
		d = 1980
		e = nq
		f = nq
		g = h
		goto a
	}
	ahV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahW = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	ahX = m.G9
	ahY = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[432])))
	if ahW != ahX {
		goto ke
	}
	ahZ = m.Env.PyDict_SetItem(m, nr, EJ, bu)
	a = m.M
	EK = ahZ
kf:
	if 0 <= EK {
		goto kg
	}
	EL = 0
	c = EL
	d = 1980
	e = EL
	f = bu
	g = h
	goto a
ke:
	ah0 = m.Env.PyObject_SetItem(m, nr, EJ, bu)
	a = m.M
	EK = ah0
	goto kf
kg:
	EM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < EM {
		goto dz
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = EN
	if EN != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dz:
	eL = m.G1
	EO = 0
	ah1 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[433])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[92])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[23])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[434])))
	bv = Fn8952(m, eL+806144, EO, ah1, EO, ah2, ah3, ah4)
	a = m.M
	if bv == 0 {
		ns = 0
		c = ns
		d = 1985
		e = ns
		f = ns
		g = h
		goto a
	}
	ah5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah6 = *(*int32)(unsafe.Add(a, uint32(nt)+4))
	ah7 = m.G9
	ah8 = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[435])))
	if ah6 != ah7 {
		goto kh
	}
	ah9 = m.Env.PyDict_SetItem(m, nt, EP, bv)
	a = m.M
	EQ = ah9
ki:
	if 0 <= EQ {
		goto kj
	}
	ER = 0
	c = ER
	d = 1985
	e = ER
	f = bv
	g = h
	goto a
kh:
	aia = m.Env.PyObject_SetItem(m, nt, EP, bv)
	a = m.M
	EQ = aia
	goto ki
kj:
	ES = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ES {
		goto dA
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ET
	if ET != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dA:
	eM = m.G1
	EU = 0
	aib = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[436])))
	aic = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[92])))
	aid = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[23])))
	aie = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[437])))
	bw = Fn8952(m, eM+806160, EU, aib, EU, aic, aid, aie)
	a = m.M
	if bw == 0 {
		nu = 0
		c = nu
		d = 1990
		e = nu
		f = nu
		g = h
		goto a
	}
	aif = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aig = *(*int32)(unsafe.Add(a, uint32(nv)+4))
	aih = m.G9
	aii = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[438])))
	if aig != aih {
		goto kk
	}
	aij = m.Env.PyDict_SetItem(m, nv, EV, bw)
	a = m.M
	EW = aij
kl:
	if 0 <= EW {
		goto km
	}
	EX = 0
	c = EX
	d = 1990
	e = EX
	f = bw
	g = h
	goto a
kk:
	aik = m.Env.PyObject_SetItem(m, nv, EV, bw)
	a = m.M
	EW = aik
	goto kl
km:
	EY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < EY {
		goto dB
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = EZ
	if EZ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dB:
	eN = m.G1
	E0 = 0
	ail = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[439])))
	aim = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[92])))
	ain = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[23])))
	aio = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[440])))
	bx = Fn8952(m, eN+806176, E0, ail, E0, aim, ain, aio)
	a = m.M
	if bx == 0 {
		nw = 0
		c = nw
		d = 2076
		e = nw
		f = nw
		g = h
		goto a
	}
	aip = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiq = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	air = m.G9
	ais = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(ais)+uint32(_consts[441])))
	if aiq != air {
		goto kn
	}
	ait = m.Env.PyDict_SetItem(m, nx, E1, bx)
	a = m.M
	E2 = ait
ko:
	if 0 <= E2 {
		goto kp
	}
	E3 = 0
	c = E3
	d = 2076
	e = E3
	f = bx
	g = h
	goto a
kn:
	aiu = m.Env.PyObject_SetItem(m, nx, E1, bx)
	a = m.M
	E2 = aiu
	goto ko
kp:
	E4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < E4 {
		goto dC
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = E5
	if E5 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dC:
	eO = m.G1
	E6 = 0
	aiv = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[442])))
	aiw = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[92])))
	aix = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[23])))
	aiy = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[443])))
	by = Fn8952(m, eO+806192, E6, aiv, E6, aiw, aix, aiy)
	a = m.M
	if by == 0 {
		ny = 0
		c = ny
		d = 2091
		e = ny
		f = ny
		g = h
		goto a
	}
	aiz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiA = *(*int32)(unsafe.Add(a, uint32(nz)+4))
	aiB = m.G9
	aiC = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[444])))
	if aiA != aiB {
		goto kq
	}
	aiD = m.Env.PyDict_SetItem(m, nz, E7, by)
	a = m.M
	E8 = aiD
kr:
	if 0 <= E8 {
		goto ks
	}
	E9 = 0
	c = E9
	d = 2091
	e = E9
	f = by
	g = h
	goto a
kq:
	aiE = m.Env.PyObject_SetItem(m, nz, E7, by)
	a = m.M
	E8 = aiE
	goto kr
ks:
	Fa = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Fa {
		goto dD
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Fb
	if Fb != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dD:
	eP = m.G1
	Fc = 0
	aiF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[445])))
	aiG = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[92])))
	aiH = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	aiI = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[446])))
	bz = Fn8952(m, eP+806208, Fc, aiF, Fc, aiG, aiH, aiI)
	a = m.M
	if bz == 0 {
		nA = 0
		c = nA
		d = 2094
		e = nA
		f = nA
		g = h
		goto a
	}
	aiJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiK = *(*int32)(unsafe.Add(a, uint32(nB)+4))
	aiL = m.G9
	aiM = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(aiM)+uint32(_consts[447])))
	if aiK != aiL {
		goto kt
	}
	aiN = m.Env.PyDict_SetItem(m, nB, Fd, bz)
	a = m.M
	Fe = aiN
ku:
	if 0 <= Fe {
		goto kv
	}
	Ff = 0
	c = Ff
	d = 2094
	e = Ff
	f = bz
	g = h
	goto a
kt:
	aiO = m.Env.PyObject_SetItem(m, nB, Fd, bz)
	a = m.M
	Fe = aiO
	goto ku
kv:
	Fg = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Fg {
		goto dE
	}
	Fh = Fg + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Fh
	if Fh != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dE:
	aiP = m.G1
	Fi = 421
	ge = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aiQ = *(*int32)(unsafe.Add(a, uint32(aiP)+uint32(_consts[190])))
	aiR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aiS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bJ = Fn8956(m, ge, aiQ, aiR, aiS)
	a = m.M
	if bJ == 0 {
		L = Fi
		goto h
	}
	aiT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	Fj = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[23])))
	aiV = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[190])))
	aiW = m.Env.PyDict_SetItem(m, aiU, aiV, bJ)
	a = m.M
	if !(0 <= aiW) {
		Fk = 0
		c = Fk
		d = Fi
		e = Fk
		f = bJ
		g = h
		goto a
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Fl {
		goto dF
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Fm
	if Fm != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dF:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < Fn {
		goto dG
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(nC))) = Fo
	if Fo != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, nC)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fp = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Fp {
		goto dH
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Fq
	if Fq != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fr = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < Fr {
		goto dI
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = Fs
	if Fs != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
dI:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nE
	nF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nF
	if nF == nE {
		ab = nE
		goto k
	}
	Ft = 0
	Fu = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[23])))
	aiY = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[448])))
	aiZ = m.Env.PyDict_SetItem(m, aiX, aiY, nF)
	a = m.M
	if aiZ < Ft {
		ab = Ft
		goto k
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fv = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Fv {
		goto n
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Fw
	if Fw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
	goto n
dM:
	ai7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai7 != 0 {
		goto n
	}
	ai8 = m.G1
	ai9 = m.G3
	aja = *(*int32)(unsafe.Add(a, uint32(ai9)))
	m.Env.PyErr_SetString(m, aja, ai8+20856)
	a = m.M
	goto n
dO:
	Gt = 0
	goto dP
}
func Fn9417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, i, N, j, k, p, b, u, c, v, O, P, Q, w, q, x int32
	var y, R, S, r, z, l, A, B, e, T, U, C, D, E, d, V int32
	var s, W, t, F, G, n, H, I, f, g, h, X, J, o, K int32
	_ = Q
	L = m.G0
	i = L - 16
	m.G0 = i
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if N != 0 {
		K = 0
		goto f
	}
	j = 0
	if l2 == j {
		f = j
		g = j
		h = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 0
	b = m.Env.PyList_New(m, p)
	a = m.M
	if b != 0 {
		goto g
	}
	u = 0
	f = u
	g = p
	h = u
a:
	Fn8899(m, f)
	a = m.M
	Fn8899(m, h)
	a = m.M
	Fn8899(m, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if X == 0 {
		goto h
	}
	J = m.G1
	Fn9279(m)
	a = m.M
	Fn8947(m, J+33520, 1182, J+967)
	a = m.M
h:
	o = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8975(m, l0)
	a = m.M
	K = o
f:
	m.G0 = i + 16
	return K
g:
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = v + 116176
		O = m.G27
		P = *(*int32)(unsafe.Add(a, uint32(O)))
		Q = m.Env.PyErr_Format(m, P, v+11168, i)
		a = m.M
		f = b
		g = p
		h = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
i:
	q = 0
	x = -1
j:
	y = x + 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R <= y {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(S+q)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
l:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	if l == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(k)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = m.G17
	if T != U {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	d = e
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V <= s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(W+s<<2))) = d
	n = 0
d:
	if n == 0 {
		q = q + 4
		x = y
		goto j
	}
	f = b
	g = d
	h = c
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		o = b
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		o = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = b
	goto b
m:
	D = 0
	E = m.Env.PyObject_Str(m, e)
	a = m.M
	if E == D {
		f = b
		g = D
		h = c
		goto a
	}
	d = E
	goto e
n:
	t = m.Env.PyList_Append(m, b, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		n = t
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		n = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = t
	goto d
}
