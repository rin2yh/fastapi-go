//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p28"
	"unsafe"
)

func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, V, b, W, o, p, w, q, X, Y, d, j, Z, aa, ab, k int32
	var x, r, y, ac, s, ad, f, z, l, ae, af, ag, A, B, C, ah int32
	var ai, aj, D, c, ak, al, t, u, E, F, G, H, e, g, I, J int32
	var K, L, N, O, P, Q, R, h, n, S, T, U, i int32
	var am int64
	_, _ = ab, ag
	v = 0
	V = m.G0
	b = V - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	W = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == v {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 26755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+122245, b)
	a = m.M
a:
	U = m.G1
	Fn2452(m, U+26746, 79, U+2445)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		i = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
c:
	R = m.G1
	Fn2452(m, R+26746, 81, R+2445)
	a = m.M
	h = 0
	goto i
d:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = m.G27
	if ak == al {
		goto n
	}
	e = 0
	g = c
	I = b + 60
	J = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = 0
	L = Fn2479(m, g, I, J, K)
	a = m.M
	if e == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if L != 0 {
		h = L
		goto i
	}
	goto c
p:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto q
	}
	ah = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, C, ai)
	a = m.M
	if aj == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	D = Fn2459(m, s)
	a = m.M
	if D == 0 {
		goto c
	}
	c = D
	goto d
r:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
f:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ac, s, ad)
	a = m.M
	if f == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	c = f
	goto d
g:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	r = k
	goto f
h:
	q = 0
	X = m.G1
	Y = Fn2566(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, X+26755, q)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Y < q {
		goto r
	}
	if l2 != 0 {
		r = d
		goto f
	}
	if d != 0 {
		r = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 26755
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, j+122245, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	e = u
	g = t
	I = b + 56
	J = 2
	goto o
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, rf, b, rg, gS, rh, gT, ri, rj, c, gU, rk, gV, rl, gW, rm int32
	var rn, d, ro, gX, rp, gY, rq, rr, F, rs, rt, ru, rv, gZ, g0, g1 int32
	var g2, g3, g4, rw, rx, g5, g6, g7, eA, ry, g8, g9, ha, rz, eB, rA int32
	var bZ, hb, hc, rB, rC, rD, hd, eC, Z, rE, he, rF, hf, rG, rH, aD int32
	var eD, rI, rJ, cQ, cR, hg, hh, hi, hj, b0, hk, hl, hm, K, cS, hn int32
	var ho, hp, hq, hr, hs, b1, ht, rK, rL, hu, hv, hw, hx, eE, rM, hy int32
	var rN, eF, cT, cU, hz, cV, b2, aE, cW, k, l, O, P, aa, rO, rP int32
	var hA, rQ, eG, hB, eH, hC, hD, eI, cX, eJ, hE, rR, rS, rT, hF, hG int32
	var hH, hI, hJ, hK, cY, e, hL, hM, eK, rU, hN, hO, rV, eL, rW, b3 int32
	var hP, hQ, rX, rY, rZ, hR, eM, eN, q, hS, r0, r1, hT, hU, cZ, hV int32
	var r2, hW, eO, hX, hY, b4, r3, r4, r5, r6, eP, hZ, h0, h1, r7, r8 int32
	var r9, b5, h2, eQ, h3, b6, h4, y, c0, h5, h6, eR, sa, eS, be, h7 int32
	var h8, h9, ia, eT, sb, ib, ic, sc, sd, se, id, sf, sg, ie, ig, ih int32
	var ii, ij, ik, il, im, b7, G, in, io, ip, iq, bf, ir, is, it, sh int32
	var si, bg, bh, iu, iv, eU, eV, iw, ix, aF, c1, ab, c2, b8, iy, iz int32
	var iA, iB, iC, iD, iE, c3, sj, eW, aG, sk, iF, eX, iG, eY, iH, sl int32
	var bi, Q, R, iI, sm, sn, bj, bk, iJ, iK, eZ, e0, iL, iM, aH, c4 int32
	var ac, c5, b9, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int32
	var i0, i1, so, e1, sp, ca, i2, e2, c6, i3, i4, i5, c7, i6, i7, i8 int32
	var i9, sq, c8, aI, ad, sr, ja, ss, st, su, sv, sw, e3, jb, e4, jc int32
	var sx, jd, e5, je, sy, sz, e6, jf, p, c9, jg, sA, e7, sB, cb, jh int32
	var ji, sC, sD, sE, jj, aJ, jk, da, u, jl, jm, e8, sF, jn, jo, sG int32
	var sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, db, sR, dc, e9, jp, z int32
	var sS, dd, sT, sU, sV, jq, ae, jr, sW, sX, js, sY, sZ, jt, ju, jv int32
	var jw, jx, cc, jy, jz, jA, jB, s0, s1, cd, jC, jD, jE, jF, jG, jH int32
	var jI, de, s2, bl, s3, df, jJ, jK, jL, jM, jN, jO, dg, jP, jQ, jR int32
	var s4, s5, s6, jS, fa, fb, fc, fd, fe, bm, ff, bn, bo, ce, aK, jT int32
	var jU, jV, jW, jX, jY, dh, jZ, j0, j1, S, s7, fg, s8, j2, j3, fh int32
	var j4, cf, j5, fi, j6, bp, fj, bq, j7, j8, j9, di, ka, kb, kc, kd int32
	var ke, kf, br, dj, dk, s9, ta, dl, kg, kh, ki, kj, kk, kl, bs, af int32
	var km, dm, kn, ko, kp, kq, cg, kr, ks, aL, aM, ch, tb, tc, bt, bu int32
	var kt, ku, fk, fl, kv, kw, dn, aN, ag, do, ci, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, cj, td, te, bv, bw, kH, kI, fm, fn, kJ, kK int32
	var dp, ah, dq, dr, ck, kL, kM, kN, kO, fo, kP, kQ, bx, kR, kS, kT int32
	var tf, tg, kU, kV, kW, fp, th, kX, fq, ds, n, o, L, ai, ti, tj int32
	var kY, tk, fr, kZ, fs, k0, ft, k1, dt, fu, k2, tl, tm, tn, k3, k4 int32
	var k5, k6, k7, to, fv, tp, cl, k8, k9, tq, tr, ts, la, fw, cm, tt int32
	var tu, by, bz, lb, lc, fx, fy, ld, le, du, aO, aj, dv, cn, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, A, co, lp, tv, tw, lq, lr, fz int32
	var ls, tx, lt, fA, lu, lv, cp, ty, tz, tA, tB, fB, lw, lx, ly, tC int32
	var tD, tE, fC, lz, fD, lA, lB, lC, tF, dw, B, fE, lD, lE, fF, tG int32
	var fG, bA, lF, lG, lH, lI, lJ, tH, lK, lL, tI, tJ, tK, tL, tM, lM int32
	var lN, N, lO, lP, lQ, bB, lR, lS, lT, tN, tO, bC, bD, lU, lV, fH int32
	var fI, lW, lX, aP, ak, dx, dy, tP, lY, lZ, l3, l4, dz, l5, l6, dA int32
	var tQ, fJ, aQ, tR, l7, fK, l8, fL, l9, tS, bE, T, U, ma, tT, tU int32
	var bF, bG, mb, mc, fM, fN, md, me, aR, al, dB, dC, cq, mf, mg, mh int32
	var mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, dD, mt, mu, mv, dE int32
	var mw, mx, fO, my, tV, dF, aS, am, tW, mz, tX, tY, tZ, t0, t1, fP int32
	var mA, fQ, mB, t2, mC, fR, mD, t3, t4, fS, mE, r, dG, mF, t5, fT int32
	var t6, cr, mG, mH, t7, t8, t9, mI, aT, mJ, bH, v, mK, mL, fU, ua int32
	var mM, mN, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, dH, um, dI int32
	var fV, mO, C, un, dJ, uo, up, uq, mP, an, mQ, ur, us, mR, ut, uu int32
	var mS, mT, mU, mV, mW, cs, mX, mY, mZ, m0, uv, uw, dK, m1, m2, m3 int32
	var m4, m5, m6, m7, dL, ux, bI, uy, dM, m8, m9, na, nb, nc, nd, dN int32
	var ne, nf, ng, nh, ni, nj, nk, fW, fX, fY, dO, dP, aU, dQ, aV, aW int32
	var ct, aX, nl, nm, nn, no, np, nq, nr, V, uz, uA, ns, nt, nu, fZ int32
	var nv, cu, nw, f0, nx, bJ, bK, f1, ny, nz, nA, dR, nB, nC, nD, nE int32
	var nF, nG, bL, dS, dT, uB, uC, dU, nH, nI, nJ, nK, nL, nM, bM, ao int32
	var nN, dV, nO, nP, nQ, nR, cv, nS, nT, cw, cx, aY, aZ, f2, f3, dW int32
	var f4, nU, H, I, a0, ap, uD, uE, nV, uF, f5, nW, f6, nX, f7, nY int32
	var dX, f8, nZ, uG, uH, uI, n0, n1, f9, n2, n3, n4, t, n5, n6, uJ int32
	var uK, n7, n8, ga, n9, uL, oa, gb, ob, oc, cy, uM, uN, uO, uP, gc int32
	var od, oe, of, uQ, uR, uS, gd, og, ge, oh, oi, oj, uT, D, dY, ok int32
	var ol, om, gf, uU, gg, dZ, on, oo, op, oq, gh, uV, or, os, uW, uX int32
	var uY, ot, uZ, u0, ou, ov, cz, ow, ox, gi, oy, oz, oA, u1, u2, bN int32
	var bO, oB, oC, gj, gk, oD, oE, aq, d0, d1, d2, cA, oF, oG, gl, oH int32
	var oI, oJ, oK, oL, d3, u3, gm, a1, u4, oM, gn, oN, gp, oO, u5, bP int32
	var W, X, oP, u6, u7, bQ, bR, oQ, oR, gq, gr, oS, oT, a2, d4, ar int32
	var d5, cB, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, u8, gs, u9, cC, o9, pa, d6, pb, pc, gt, d7, pd, pe, pf, pg int32
	var va, d8, a3, as, vb, ph, vc, vd, ve, vf, vg, gu, pi, gv, pj, vh int32
	var pk, gw, pl, vi, vj, gx, pm, s, d9, pn, vk, gy, vl, cD, po, pp int32
	var vm, vn, vo, pq, a4, pr, ea, w, ps, pt, gz, vp, pu, pv, vq, vr int32
	var vs, vt, vu, vv, vw, vx, vy, vz, vA, eb, vB, gA, ec, pw, E, vC int32
	var ed, vD, vE, vF, px, at, py, vG, vH, pz, vI, vJ, pA, pB, pC, pD int32
	var pE, cE, pF, pG, pH, pI, vK, vL, cF, pJ, pK, pL, pM, pN, pO, pP int32
	var ee, vM, bS, vN, ef, pQ, pR, pS, pT, pU, pV, eg, pW, pX, pY, pZ int32
	var vO, vP, vQ, p0, gB, gC, p1, p2, a5, eh, a6, a7, cG, a8, p3, p4 int32
	var p5, p6, p7, p8, ei, p9, qa, qb, Y, vR, gD, vS, qc, qd, gE, qe int32
	var cH, qf, gF, qg, bT, bU, gG, qh, qi, qj, ej, qk, ql, qm, qn, qo int32
	var qp, bV, ek, el, vT, vU, em, qq, qr, qs, qt, qu, qv, bW, au, qw int32
	var en, qx, qy, qz, qA, cI, qB, qC, cJ, vV, vW, bX, bY, qD, qE, gH int32
	var gI, qF, qG, eo, a9, av, ep, vX, qH, qI, qJ, qK, qL, qM, qN, eq int32
	var qO, qP, aw, ax, er, es, qQ, f, g, h, i, j, et, qR, qS, qT int32
	var gJ, gK, gL, gM, ay, az, aA, aB, J, aC, eu, qU, qV, ev, qW, qX int32
	var ew, qY, qZ, ex, q0, q1, q2, q3, q4, gN, gO, gP, gQ, gR, cK, cL int32
	var cM, cN, cO, cP, q5, q6, ey, ez, ba, bb, bc, bd, q7, q8, q9, ra int32
	var rb, rc, rd, re int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r6, r9, se, s3, ta, tB, tE, tK, uy, uC, uP, uS, uY, vN, vU
	x = 0
	rf = m.G0
	b = rf - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	rg = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[3])))
	rh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(rh)+72))
	if gT == x {
		goto dh
	}
	ri = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l0, gS)
	a = m.M
	c = ri
di:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	gU = 0
	if c != 0 {
		goto dj
	}
	qT = 1080
dk:
	gJ = gU
	gK = qT
	gL = 0
bu:
	gM = 0
	ay = gJ
	az = gK
	aA = gL
	aB = gM
	J = gM
	aC = gM
b:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if eu == 0 {
		goto v
	}
	qU = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < qU {
		goto v
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = qV
	if qV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
v:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ev == 0 {
		goto w
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < qW {
		goto w
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = qX
	if qX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
w:
	ew = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ew == 0 {
		goto x
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < qY {
		goto x
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = qZ
	if qZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
x:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ex == 0 {
		goto y
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < q0 {
		goto y
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = q1
	if q1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < q2 {
		goto z
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = q3
	if q3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	q4 = m.G1
	Fn3370(m, q4+19570, az, q4+3301)
	a = m.M
	gN = 0
	gO = ay
	gP = aA
	gQ = aB
	gR = aC
dl:
	if c == 0 {
		ey = gN
		ez = b
		ba = gO
		bb = gP
		bc = gQ
		bd = gR
		goto A
	}
	cK = gN
	cL = b
	cM = gO
	cN = gP
	cO = gQ
	cP = gR
bv:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q5 {
		ey = cK
		ez = cL
		ba = cM
		bb = cN
		bc = cO
		bd = cP
		goto A
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q6
	if q6 != 0 {
		ey = cK
		ez = cL
		ba = cM
		bb = cN
		bc = cO
		bd = cP
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ey = cK
	ez = cL
	ba = cM
	bb = cN
	bc = cO
	bd = cP
A:
	if bb == 0 {
		goto B
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < q7 {
		goto B
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = q8
	if q8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if ba == 0 {
		goto C
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < q9 {
		goto C
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ra
	if ra != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	if bc == 0 {
		goto D
	}
	rb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < rb {
		goto D
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rc
	if rc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	if bd == 0 {
		goto E
	}
	rd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < rd {
		goto E
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = re
	if re != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	m.G0 = ez + 224
	return ey
dh:
	rj = m.Env.PyObject_GetAttr(m, l0, gS)
	a = m.M
	c = rj
	goto di
dj:
	rk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[4])))
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(rl)+72))
	if gW == 0 {
		goto dm
	}
	rm = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l0, gV)
	a = m.M
	d = rm
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	if d != 0 {
		goto do
	}
	qT = 1081
	goto dk
dm:
	rn = m.Env.PyObject_GetAttr(m, l0, gV)
	a = m.M
	d = rn
	goto dn
do:
	ro = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[5])))
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if gY == 0 {
		goto dp
	}
	rq = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	F = rq
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = F
	if F != 0 {
		goto dr
	}
	gJ = gU
	gK = 1083
	gL = d
	goto bu
dp:
	rr = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	F = rr
	goto dq
dr:
	rs = m.G22
	if F == rs {
		goto bw
	}
	rt = m.G21
	if F == rt {
		goto bw
	}
	ru = m.G5
	if F != ru {
		goto ds
	}
bw:
	rv = m.G22
	g1 = base.B2i32(F == rv)
dt:
	g2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g2 {
		goto bx
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g3
	if g3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if g1 != 0 {
		goto du
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rw = m.G28
	if g4 == rw {
		goto dv
	}
	rx = m.G29
	if g4 != rx {
		goto dw
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l1
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g6 {
		f3 = g5
		dW = g5
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g6 + 1
	g7 = 0
	f3 = g7
	dW = g7
by:
	f4 = b + 180
	nU = 0
	H = nU
	I = nU
	a0 = f3
dx:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dW != 0 {
		goto dy
	}
	uD = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	uE = m.G28
	nV = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uD != uE {
		goto dz
	}
	if nV <= a0 {
		goto j
	}
	uF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(uF+a0<<2)))
	nW = *(*int32)(unsafe.Add(a, uint32(f5)))
	if nW < 1073741824 {
		f7 = f5
		nY = nW
		goto bz
	}
	dX = f5
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dX
	t = dX
	n5 = a0 + 1
dA:
	n6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uJ = m.G29
	if n6 == uJ {
		goto dB
	}
	uK = m.G28
	if n6 != uK {
		goto dC
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if n7 != 2 {
		cy = n7
		goto bB
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(n8)))
	n9 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < n9 {
		oa = n8
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = n9 + 1
	uL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	oa = uL
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(oa)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < ob {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = ob + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gb
bC:
	oi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < oi {
		goto bD
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = oj
	if oj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cz = uT
dF:
	if H == 0 {
		goto F
	}
	ow = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ow {
		goto F
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ox
	if ox != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if I == 0 {
		goto G
	}
	oy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < oy {
		goto G
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = oz
	if oz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	oA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oA {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oA + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u2 = m.G27
	if u1 == u2 {
		goto dH
	}
	aq = 0
	d0 = f4
	d1 = c
	d2 = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	cA = Fn3379(m, d1, d0, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cA
	if aq == 0 {
		goto I
	}
	oF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < oF {
		goto I
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oG
	if oG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	oH = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < oH {
		goto bE
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = oI
	if oI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bE:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oJ
	if cA != 0 {
		goto dI
	}
	aw = 1085
	ax = oJ
c:
	f = cz
	g = aw
	h = gi
	i = ax
	j = 0
a:
	et = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if et == 0 {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	qR = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < qR {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = qS
	if qS != 0 {
		ay = f
		az = g
		aA = d
		aB = h
		J = i
		aC = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
	ay = f
	az = g
	aA = d
	aB = h
	J = i
	aC = j
	goto b
d:
	f2 = 0
	f = f2
	g = aY
	h = f2
	i = aZ
	j = f2
	goto a
ds:
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gZ <= g0 {
		g1 = g0
		goto dt
	}
	aY = 1083
	aZ = gZ
	goto d
du:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g9
	ha = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[6])))
	eB = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[7])))
	rA = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, rz, eB, rA)
	a = m.M
	if bZ == g9 {
		goto dJ
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hb {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hb + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	Z = bZ
dL:
	rE = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[8])))
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if hf == 0 {
		goto dM
	}
	rG = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l0, he)
	a = m.M
	aD = rG
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aD
	eD = 1094
	if aD == 0 {
		goto bF
	}
	rI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	rJ = m.G27
	if rI == rJ {
		goto dO
	}
	b0 = Z
	hk = 0
	hl = b + 180
	hm = -2147483646
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hk
	K = Fn3379(m, b0, hl, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = K
	cS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cS == 0 {
		goto J
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hn {
		goto J
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ho
	if ho != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hp {
		goto bG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hq
	if hq != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hr {
		goto bH
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hs
	if hs != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bH:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	if K == b1 {
		aY = eD
		aZ = b1
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rK = m.G28
	if ht == rK {
		goto dQ
	}
	rL = m.G29
	if ht != rL {
		goto dR
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = K
	hu = 0
	hv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hv {
		cV = hu
		b2 = hu
		goto K
	}
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = hw
	hx = 0
	eF = hw
	cT = hx
	cU = hx
dS:
	if 1073741823 < eF {
		cV = cT
		b2 = cU
		goto K
	}
	hz = eF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hz
	if hz != 0 {
		cV = cT
		b2 = cU
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cV = cT
	b2 = cU
K:
	aE = b + 180
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cW
	k = cW
	l = cW
	O = cV
	P = cW
L:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if b2 != 0 {
		goto dT
	}
	rO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	rP = m.G28
	hA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if rO != rP {
		goto dU
	}
	if hA <= O {
		goto k
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(rQ+O<<2)))
	hB = *(*int32)(unsafe.Add(a, uint32(eG)))
	if hB < 1073741824 {
		hD = hB
		eI = eG
		goto bI
	}
	cX = eG
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cX
	cY = O + 1
	e = cX
dV:
	if P == 0 {
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hL {
		goto M
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hM
	if hM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eK
	rU = m.Env.PyObject_Size(m, e)
	a = m.M
	switch rU + 1 {
	case 0:
		f = k
		g = 1095
		h = l
		i = eK
		j = e
		goto a
	default:
	case 2:
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hN {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hN + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	hO = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[6])))
	eL = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[9])))
	rW = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rV, eL, rW)
	a = m.M
	if b3 == 0 {
		goto dY
	}
	hP = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hP {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hP + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b3
	cj = b3
d0:
	td = *(*int32)(unsafe.Add(a, uint32(d)+4))
	te = m.G27
	if td == te {
		goto d1
	}
	dp = d
	ah = 0
	dq = -2147483647
	dr = aE
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	ck = Fn3379(m, dp, dr, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ck
	if ah == 0 {
		goto O
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kL {
		goto O
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kM
	if kM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kN {
		goto bK
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kO
	if kO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kP = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < kP {
		goto bL
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = kQ
	if kQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bL:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bx
	if ck != 0 {
		goto d2
	}
	f = k
	g = 1096
	h = l
	i = bx
	j = e
	goto a
dw:
	eA = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eA
	if eA == 0 {
		gJ = 0
		gK = 1084
		gL = d
		goto bu
	}
	ry = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	if g8 != 0 {
		f3 = -1
		dW = g8
		goto by
	}
	aY = 1084
	aZ = 0
	goto d
bF:
	aY = 1094
	aZ = 0
	goto d
dJ:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto bM
	}
	rB = m.G13
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, hc, rC)
	a = m.M
	if rD != 0 {
		goto d3
	}
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hd
	aY = 1094
	aZ = hd
	goto d
bM:
	eC = Fn3383(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eC
	if eC == 0 {
		goto bF
	}
	Z = eC
	goto dL
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
dM:
	rH = m.Env.PyObject_GetAttr(m, l0, he)
	a = m.M
	aD = rH
	goto dN
dO:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hg {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hg + 1
d4:
	hh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hh {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hh + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cR
	hi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hi {
		goto bN
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hj
	if hj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	b0 = cR
	hk = cQ
	hl = b + 176
	hm = 3
	goto dP
dR:
	eE = m.Env.PyObject_GetIter(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eE
	if eE == 0 {
		aY = eD
		aZ = b1
		goto d
	}
	rM = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(rM)+112))
	if hy == 0 {
		aY = eD
		aZ = b1
		goto d
	}
	rN = *(*int32)(unsafe.Add(a, uint32(K)))
	eF = rN
	cT = -1
	cU = hy
	goto dS
f:
	f = N
	g = cw
	h = bB
	i = cx
	j = e
	goto a
g:
	nN = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	dV = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(nN))) = bE
	if dV == 0 {
		goto P
	}
	nO = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < nO {
		goto P
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = nP
	if nP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
P:
	if T == 0 {
		goto Q
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nQ {
		goto Q
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = nR
	if nR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cv = 0
	if U == cv {
		cw = ao
		cx = cv
		goto f
	}
	nS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nS {
		cw = ao
		cx = cv
		goto f
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nT
	if nT != 0 {
		cw = ao
		cx = cv
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cw = ao
	cx = cv
	goto f
l:
	ct = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aW == aX {
		goto R
	}
	nl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nl {
		goto R
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nm
	if nm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	if aU == 0 {
		goto S
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nn {
		goto S
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = no
	if no != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
S:
	if aV == 0 {
		goto T
	}
	np = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < np {
		goto T
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nq
	if nq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	nr = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	V = *(*int32)(unsafe.Add(a, uint32(nr)))
	uz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(nr))) = uz
	if V == 0 {
		goto d6
	}
	uA = m.G5
	if V != uA {
		goto d7
	}
d6:
	ns = 0
	if V == ns {
		goto U
	}
	nt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nt {
		goto U
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nu
	if nu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	nx = 0
	bJ = nx
	bK = nx
	f1 = ns
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bJ
	Fn3371(m, ct, b+152, b+156, b+160)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ny {
		goto bO
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nz
	if nz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bO:
	nA = *(*int32)(unsafe.Add(a, uint32(ct)+92))
	dR = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = f1
	if dR == 0 {
		goto V
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nB {
		goto V
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nC
	if nC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
V:
	if bK == 0 {
		goto W
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nD {
		goto W
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nE
	if nE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
W:
	if bJ == 0 {
		goto X
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nF {
		goto X
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nG
	if nG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dT == 0 {
		goto bP
	}
	uB = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	if uB == bL {
		goto bP
	}
	uC = m.Env.PyException_SetTraceback(m, dT, bL)
	a = m.M
bP:
	dU = *(*int32)(unsafe.Add(a, uint32(ct)+88))
	*(*int32)(unsafe.Add(a, uint32(ct)+88)) = dT
	if dU == 0 {
		goto Y
	}
	nH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nH {
		goto Y
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nI
	if nI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
Y:
	if dS == 0 {
		goto Z
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nJ {
		goto Z
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nK
	if nK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
Z:
	if bL == 0 {
		goto aa
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nL {
		goto aa
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = nM
	if nM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aa:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bM
	ao = dQ
	goto g
m:
	aU = 0
	dQ = dO
	aV = dP
	aW = r
	goto l
d9:
	dO = 1102
	dP = 0
	goto m
k:
	hF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hF {
		goto bQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hG
	if hG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	hH = m.G5
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < hI {
		hK = hH
		goto ea
	}
	hJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hI + 1
	hK = hJ
ea:
	gN = hK
	gO = k
	gP = d
	gQ = l
	gR = P
	goto dl
dT:
	eJ = m.T0[b2].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eJ
	if eJ != 0 {
		cY = O
		e = eJ
		goto dV
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto k
	}
	rR = m.G18
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = Fn3408(m, hE, rS)
	a = m.M
	if rT != 0 {
		goto eb
	}
	f = k
	g = 1094
	h = l
	i = 0
	j = P
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(eI))) = hD + 1
	cX = eI
	goto bJ
dU:
	if hA <= O {
		goto k
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aa+O<<2+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hC {
		cX = eH
		goto bJ
	}
	hD = hC
	eI = eH
	goto bI
eb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bR:
	goto d9
ab:
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	k = fX
	l = fY
	O = cY
	P = e
	goto L
bS:
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
	fW = nh
	fX = nj
	fY = nk
	goto ab
dW:
	eN = 0
	q = Fn3380(m, e, eN, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = q
	if q != 0 {
		goto ec
	}
	ay = k
	az = 1106
	aA = d
	aB = l
	J = eN
	aC = e
	goto b
dY:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto bT
	}
	rX = m.G13
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_GivenExceptionMatches(m, hQ, rY)
	a = m.M
	if rZ != 0 {
		goto ed
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hR
	f = k
	g = 1096
	h = l
	i = hR
	j = e
	goto a
bT:
	eM = Fn3383(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eM
	if eM != 0 {
		cj = eM
		goto d0
	}
	f = k
	g = 1096
	h = l
	i = eK
	j = e
	goto a
ed:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
ec:
	hS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r0 = m.G29
	if hS == r0 {
		goto ee
	}
	r1 = m.G28
	if hS != r1 {
		goto ef
	}
	hT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hT != 2 {
		b4 = hT
		goto bU
	}
	hU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hV {
		hW = hU
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hV + 1
	r2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	hW = r2
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cZ
	eO = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < hX {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = hX + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eO
	b6 = cZ
bV:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if h4 <= 1073741823 {
		goto ei
	}
	b7 = b + 220
	G = b6
n:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b7))) = in
	if k == in {
		goto ac
	}
	io = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < io {
		goto ac
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ip
	if ip != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iq
	bf = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if l == iq {
		goto ad
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ir {
		goto ad
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = is
	if is != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = it + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	sh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	si = m.G27
	if sh == si {
		goto ek
	}
	aF = c
	c1 = aE
	ab = 0
	c2 = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ab
	b8 = Fn3379(m, aF, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b8
	if ab == 0 {
		goto af
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iy {
		goto af
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iz
	if iz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iA {
		goto bW
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iB
	if iB != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bW:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iC
	if b8 != 0 {
		goto el
	}
	aL = 1107
	aM = iC
e:
	f = G
	g = aL
	h = bf
	i = aM
	j = e
	goto a
bX:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	b7 = il
	G = im
	goto n
ei:
	ii = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ii
	ij = b + 220
	if ii != 0 {
		b7 = ij
		G = b6
		goto n
	}
	ik = q
	il = ij
	im = b6
	goto bX
ef:
	y = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	c0 = 1106
	if y != 0 {
		goto em
	}
	f = k
	g = c0
	h = l
	i = 0
	j = e
	goto a
en:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b5
	h2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h2 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = h2 + 1
eo:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eQ
	h3 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < h3 {
		b6 = b5
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = h3 + 1
	b6 = b5
	goto bV
bU:
	if b4 < 3 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	r3 = m.G1
	r4 = m.G17
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	r6 = m.Env.PyErr_Format(m, r5, r3+122329, b+96)
	a = m.M
	f = k
	g = 1106
	h = l
	i = 0
	j = e
	goto a
ee:
	hY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hY == 2 {
		goto en
	}
	b4 = hY
	goto bU
ep:
	eP = 0
	hZ = 1106
	if b4 < eP {
		f = k
		g = hZ
		h = l
		i = eP
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b4
	h0 = m.G1
	if b4 == 1 {
		goto eq
	}
	h1 = 27185
er:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h0 + h1
	r7 = m.G17
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_Format(m, r8, h0+52540, b+112)
	a = m.M
	f = k
	g = hZ
	h = l
	i = eP
	j = e
	goto a
eq:
	h1 = 122704
	goto er
em:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h5 {
		goto bY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h6
	if h6 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bY:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eR
	sa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(sa)+112))
	be = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = be
	if be == eR {
		h8 = eR
		goto es
	}
	h7 = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h7
	if h7 != 0 {
		goto et
	}
	h8 = 1
es:
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto bZ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ia
	if ia != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bZ:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eT
	sb = Fn3511(m)
	a = m.M
	if sb != 0 {
		f = k
		g = c0
		h = l
		i = eT
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h8
	ib = m.G1
	if be != 0 {
		goto eu
	}
	ic = 27185
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ib + ic
	sc = m.G17
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = m.Env.PyErr_Format(m, sd, ib+52540, b+128)
	a = m.M
	f = k
	g = c0
	h = l
	i = eT
	j = e
	goto a
et:
	id = 0
	sf = m.T0[eS].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	sg = Fn3516(m, sf, 2)
	a = m.M
	if sg < id {
		f = k
		g = c0
		h = l
		i = id
		j = e
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(y)))
	if ie <= 1073741823 {
		goto ew
	}
	b7 = b + 208
	G = be
	goto n
eu:
	ic = 122704
	goto ev
ew:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ig
	ih = b + 208
	if ig == 0 {
		ik = y
		il = ih
		im = be
		goto bX
	}
	b7 = ih
	G = be
	goto n
ek:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iu {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iu + 1
ex:
	iv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iv {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iv + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bh
	eU = 2
	eV = b + 176
	iw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iw {
		aF = bh
		c1 = eV
		ab = bg
		c2 = eU
		goto ae
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ix
	if ix != 0 {
		aF = bh
		c1 = eV
		ab = bg
		c2 = eU
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = bh
	c1 = eV
	ab = bg
	c2 = eU
	goto ae
b0:
	tb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tc = m.G27
	if tb == tc {
		goto ez
	}
	dn = -2147483647
	aN = d
	ag = 0
	do = aE
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ag
	ci = Fn3379(m, aN, do, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	if ag == 0 {
		goto ah
	}
	kx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kx {
		goto ah
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ky
	if ky != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kz {
		goto b1
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kA
	if kA != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kB {
		goto b2
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kC
	if kC != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b2:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kD
	if ci != 0 {
		goto eA
	}
	ay = G
	az = 1113
	aA = d
	aB = bf
	J = kD
	aC = e
	goto b
el:
	iD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iD {
		goto b3
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iE
	if iE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	eW = sj
eB:
	aG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if aG == 0 {
		goto eC
	}
	sk = m.G5
	if aG != sk {
		goto eD
	}
eC:
	iF = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if iF != 0 {
		eW = iF
		goto eB
	}
	eX = 0
	bi = eX
	Q = eX
	R = eX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iI {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iI + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	sm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sn = m.G27
	if sm == sn {
		goto eG
	}
	aH = c
	c4 = -2147483647
	ac = 0
	c5 = aE
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	b9 = Fn3379(m, aH, c5, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b9
	if ac == 0 {
		goto aj
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iN {
		goto aj
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iO
	if iO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	iP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iP {
		goto b4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iQ
	if iQ != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b4:
	if b9 == 0 {
		goto eH
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iR {
		goto b5
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iS
	if iS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
b5:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iT
	if Q == iT {
		goto ak
	}
	iU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iU {
		goto ak
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iV
	if iV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if bi == 0 {
		goto al
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iW {
		goto al
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iX
	if iX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
al:
	if R == 0 {
		goto am
	}
	iY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iY {
		goto am
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iZ
	if iZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i0 + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	i1 = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[6])))
	e1 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[10])))
	sp = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, so, e1, sp)
	a = m.M
	if ca == 0 {
		goto eJ
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < i2 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = i2 + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ca
	ch = ca
	goto b0
eD:
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = iG + 1
eL:
	eY = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iH {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iH + 1
eM:
	sl = m.Env.PyException_GetTraceback(m, aG)
	a = m.M
	bi = aG
	Q = eY
	R = sl
	goto eE
eG:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iJ {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iJ + 1
eN:
	iK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iK {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iK + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	eZ = 2
	e0 = b + 176
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iL {
		aH = bk
		c4 = eZ
		ac = bj
		c5 = e0
		goto ai
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iM
	if iM != 0 {
		aH = bk
		c4 = eZ
		ac = bj
		c5 = e0
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aH = bk
	c4 = eZ
	ac = bj
	c5 = e0
	goto ai
h:
	km = *(*int32)(unsafe.Add(a, uint32(c3)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(km))) = bi
	if dm == 0 {
		goto an
	}
	kn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kn {
		goto an
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ko
	if ko != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	kp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kp {
		goto ao
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kq
	if kq != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	cg = 0
	if R == cg {
		aL = af
		aM = cg
		goto e
	}
	kr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kr {
		aL = af
		aM = cg
		goto e
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ks
	if ks != 0 {
		aL = af
		aM = cg
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aL = af
	aM = cg
	goto e
ap:
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if bm == aK {
		goto aq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jT {
		goto aq
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU
	if jU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	if bo == 0 {
		goto ar
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jV {
		goto ar
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jW
	if jW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ar:
	if bn == 0 {
		goto as
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jX {
		goto as
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jY
	if jY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dh == 0 {
		goto at
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jZ {
		goto at
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = j0
	if j0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
at:
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	S = *(*int32)(unsafe.Add(a, uint32(j1)))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(j1))) = s7
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fg
	if S == fg {
		goto eP
	}
	s8 = m.G5
	if S != s8 {
		goto eQ
	}
eP:
	if S == 0 {
		goto au
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < j2 {
		goto au
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = j3
	if j3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	j6 = 0
	bp = j6
	fj = fg
	bq = j6
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	Fn3371(m, ce, b+172, b+168, b+164)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j7 {
		goto b6
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j8
	if j8 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b6:
	j9 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	di = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = fj
	if di == 0 {
		goto av
	}
	ka = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ka {
		goto av
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kb
	if kb != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
av:
	if bq == 0 {
		goto aw
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kc {
		goto aw
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kd
	if kd != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aw:
	if bp == 0 {
		goto ax
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ke {
		goto ax
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kf
	if kf != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ax:
	br = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dk == 0 {
		goto b7
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(dk)+20))
	if s9 == br {
		goto b7
	}
	ta = m.Env.PyException_SetTraceback(m, dk, br)
	a = m.M
b7:
	dl = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	*(*int32)(unsafe.Add(a, uint32(ce)+88)) = dk
	if dl == 0 {
		goto ay
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < kg {
		goto ay
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = kh
	if kh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ay:
	if dj == 0 {
		goto az
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ki {
		goto az
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = kj
	if kj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
az:
	if br == 0 {
		goto aA
	}
	kk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kk {
		goto aA
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kl
	if kl != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aA:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	af = ff
	goto h
aB:
	bm = 0
	ff = fc
	bn = fd
	bo = fe
	goto ap
b8:
	fc = 1111
	fd = 0
	fe = p
	goto aB
aC:
	fc = da
	fd = fb
	fe = p
	goto aB
eJ:
	jR = m.Env.PyErr_Occurred(m)
	a = m.M
	if jR == 0 {
		goto b9
	}
	s4 = m.G13
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	s6 = m.Env.PyErr_GivenExceptionMatches(m, jR, s5)
	a = m.M
	if s6 != 0 {
		goto eS
	}
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jS
	aL = 1113
	aM = jS
	goto e
eH:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e2
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c6 == e2 {
		goto aD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < i3 {
		goto aD
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = i4
	if i4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aD:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i5
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c7 == i5 {
		goto aE
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < i6 {
		goto aE
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = i7
	if i7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aE:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	sq = m.G56
	c8 = 1109
	if i9 == i8 {
		af = c8
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i9)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(sq)))
	if aI == ad {
		goto aF
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(sr)+84))
	if ja&67108864 == 0 {
		goto eT
	}
	ss = Fn3384(m, aI, ad)
	a = m.M
	e6 = ss
ca:
	if e6 == 0 {
		af = c8
		goto h
	}
aF:
	jf = m.G1
	Fn3370(m, jf+19570, 1109, jf+3301)
	a = m.M
	Fn3371(m, c3, b+220, b+212, b+204)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 1
	if c9 == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = c9 + 2
cb:
	jg = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[6])))
	e7 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[11])))
	sB = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, sA, e7, sB)
	a = m.M
	if cb == 0 {
		goto eU
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jh {
		aJ = cb
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jh + 1
	aJ = cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jk
	da = 1111
	u = Fn3379(m, aJ, b+180, -2147483647)
	a = m.M
	if u == jk {
		fb = aJ
		goto aC
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jl {
		goto cd
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jm
	if jm != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cd:
	e8 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sF = m.G26
	if e8 != sF {
		goto eV
	}
	jn = *(*int32)(unsafe.Add(a, uint32(u)))
	if jn <= 1073741823 {
		goto eW
	}
	z = u
aG:
	sS = m.G1
	dd = m.Env.PyObject_Repr(m, G)
	a = m.M
	if dd == 0 {
		fb = z
		goto aC
	}
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[12])))
	sU = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	sV = m.G26
	if sU == sV {
		ae = dd
		goto eX
	}
	jq = Fn3505(m, dd, sT)
	a = m.M
	if jq == 0 {
		fb = z
		goto aC
	}
	ae = jq
eX:
	jr = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	js = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ae
	sY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	sZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ju = 25
	jv = 31
	jw = 2
	jx = 7
	cc = Fn3509(m, b+176, 4, sY+sZ+23, jt<<(uint(ju)%32)>>(uint(jv)%32)+int32(uint32(jt)>>(uint(jw)%32))&jx|(js<<(uint(ju)%32)>>(uint(jv)%32)+int32(uint32(js)>>(uint(jw)%32))&jx))
	a = m.M
	if cc != 0 {
		goto eY
	}
	bm = ae
	ff = da
	bn = z
	bo = p
	goto ap
eT:
	st = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	su = *(*int32)(unsafe.Add(a, uint32(st)+84))
	if -1 < su {
		goto o
	}
	if -1 < ja {
		goto o
	}
	sv = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if sv&1073741824 == 0 {
		goto o
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if sw&64 == 0 {
		goto o
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if e3 == 0 {
		goto eZ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e3)+8))
	if jb < 1 {
		af = c8
		goto h
	}
	e4 = e3 + 16
	jc = jb
e0:
	sx = *(*int32)(unsafe.Add(a, uint32(e4)))
	if sx == ad {
		goto aF
	}
	jd = jc + -1
	if jd == 0 {
		af = c8
		goto h
	}
	e4 = e4 + 4
	jc = jd
	goto e0
o:
	sz = m.Env.PyErr_GivenExceptionMatches(m, aI, ad)
	a = m.M
	e6 = sz
	goto ca
eZ:
	e5 = aI
e1:
	if e5 == 0 {
		goto e2
	}
	je = *(*int32)(unsafe.Add(a, uint32(e5)+128))
	if je != ad {
		e5 = je
		goto e1
	}
	goto aF
e2:
	sy = m.G15
	e6 = base.B2i32(ad == sy)
	goto ca
eU:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto e3
	}
	sC = m.G13
	sD = *(*int32)(unsafe.Add(a, uint32(sC)))
	sE = m.Env.PyErr_GivenExceptionMatches(m, ji, sD)
	a = m.M
	if sE == 0 {
		goto b8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e3:
	jj = Fn3383(m, e7)
	a = m.M
	if jj == 0 {
		goto b8
	}
	aJ = jj
	goto cc
ce:
	if 1073741823 < e9 {
		z = dc
		goto aG
	}
	jp = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jp
	if jp != 0 {
		z = dc
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = dc
	goto aG
eV:
	sG = m.G24
	if e8 != sG {
		goto e4
	}
	sH = m.G24
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+44))
	sJ = m.T0[sI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	db = sJ
cf:
	if db != 0 {
		goto e5
	}
	bm = u
	ff = da
	bn = 0
	bo = p
	goto ap
eW:
	jo = jn + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = jo
	dc = u
	e9 = jo
	goto ce
e4:
	sK = m.G25
	if e8 == sK {
		sL = m.G25
		sM = *(*int32)(unsafe.Add(a, uint32(sL)+44))
		sN = m.T0[sM].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		db = sN
		goto cf
	}
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[12])))
	sQ = m.Env.PyObject_Format(m, u, sP)
	a = m.M
	db = sQ
	goto cf
e5:
	sR = *(*int32)(unsafe.Add(a, uint32(u)))
	dc = db
	e9 = sR
	goto ce
eY:
	jy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jy {
		goto cg
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jz
	if jz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cg:
	jA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jA {
		goto ch
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jB
	if jB != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	cd = m.Env.PyObject_VectorcallMethod(m, s1, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cd
	jC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jC {
		goto ci
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jD
	if jD != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ci:
	jE = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jE {
		goto cj
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jF
	if jF != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cj:
	if cd != 0 {
		goto e6
	}
	jP = da
	jQ = 0
e7:
	fc = jP
	fd = jQ
	fe = 0
	goto aB
e6:
	jG = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jG {
		goto ck
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jH
	if jH != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	jI = m.Env.PyThreadState_Get(m)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(b)+220))
	s2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if s2 == bl {
		goto e8
	}
	s3 = m.Env.PyException_SetTraceback(m, p, bl)
	a = m.M
e8:
	df = *(*int32)(unsafe.Add(a, uint32(jI)+88))
	*(*int32)(unsafe.Add(a, uint32(jI)+88)) = p
	if df == 0 {
		goto aH
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < jJ {
		goto aH
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = jK
	if jK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aH:
	if de == 0 {
		goto aI
	}
	jL = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < jL {
		goto aI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = jM
	if jM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aI:
	if bl == 0 {
		goto aJ
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jN {
		goto aJ
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jO
	if jO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aJ:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dg
	jP = 1112
	jQ = dg
	goto e7
b9:
	fa = Fn3383(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fa
	if fa != 0 {
		ch = fa
		goto b0
	}
	aL = 1113
	aM = 0
	goto e
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b9
eQ:
	fh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < j4 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = j4 + 1
e9:
	cf = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if cf != 0 {
		goto fa
	}
	fi = 0
cl:
	bp = fi
	fj = S
	bq = fh
	goto eR
fa:
	j5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j5 {
		fi = cf
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j5 + 1
	fi = cf
	goto cl
ez:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kt {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kt + 1
fb:
	ku = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ku {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ku + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bu
	fk = 2
	fl = b + 176
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		dn = fk
		aN = bu
		ag = bt
		do = fl
		goto ag
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kw
	if kw != 0 {
		dn = fk
		aN = bu
		ag = bt
		do = fl
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dn = fk
	aN = bu
	ag = bt
	do = fl
	goto ag
eA:
	kE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if !(kE <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+204))) = 0
		k = G
		l = bf
		O = cY
		P = e
		goto L
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kF
	kG = b + 204
	if kF != 0 {
		fW = kG
		fX = G
		fY = bf
		goto ab
	}
	nh = kG
	ni = ci
	nj = G
	nk = bf
	goto bS
d1:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kH {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kH + 1
fd:
	kI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kI {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = kI + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	fm = 2
	fn = b + 176
	kJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kJ {
		dp = bw
		ah = bv
		dq = fm
		dr = fn
		goto N
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kK
	if kK != 0 {
		dp = bw
		ah = bv
		dq = fm
		dr = fn
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dp = bw
	ah = bv
	dq = fm
	dr = fn
	goto N
d2:
	kR = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kR {
		goto cm
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kS
	if kS != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tf = m.G28
	if kT == tf {
		goto ff
	}
	tg = m.G29
	if kT != tg {
		goto fg
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	kU = 0
	kV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kV {
		fq = kU
		ds = kU
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = kV + 1
	kW = 0
	fq = kW
	ds = kW
cn:
	n = k
	o = l
	L = fq
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ds != 0 {
		goto fh
	}
	ti = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	tj = m.G28
	kY = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ti != tj {
		goto fi
	}
	if kY <= L {
		goto q
	}
	tk = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(tk+L<<2)))
	kZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	if kZ < 1073741824 {
		ft = fr
		k1 = kZ
		goto co
	}
	dt = fr
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dt
	A = dt
	co = L + 1
fj:
	lp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	tv = m.G29
	if lp == tv {
		goto fk
	}
	tw = m.G28
	if lp != tw {
		goto fl
	}
	lq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lq != 2 {
		cp = lq
		goto cq
	}
	lr = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < ls {
		lt = lr
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = ls + 1
	tx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lt = tx
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < lu {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = lu + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fA
cr:
	lB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lB {
		goto cs
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lC
	if lC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	tF = *(*int32)(unsafe.Add(a, uint32(b)+208))
	N = tF
aK:
	if n == 0 {
		goto aL
	}
	lO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lO {
		goto aL
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lP
	if lP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aL:
	lQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lQ
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if o == lQ {
		goto aM
	}
	lR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lR {
		goto aM
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lS
	if lS != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lT {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lT + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	tN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tO = m.G27
	if tN == tO {
		goto fp
	}
	aP = c
	ak = 0
	dx = -2147483647
	dy = aE
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ak
	tP = Fn3379(m, aP, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tP
	if ak == 0 {
		goto aO
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lY {
		goto aO
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lZ
	if lZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l3 {
		goto ct
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l4
	if l4 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dz != 0 {
		goto fq
	}
	cw = 1098
	cx = 0
	goto f
fg:
	fp = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fp
	if fp == 0 {
		ay = k
		az = 1097
		aA = d
		aB = l
		J = 0
		aC = e
		goto b
	}
	th = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(th)+112))
	if kX != 0 {
		fq = -1
		ds = kX
		goto cn
	}
	f = k
	g = 1097
	h = l
	i = 0
	j = e
	goto a
fr:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if dD == 0 {
		goto aP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mt {
		goto aP
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mu
	if mu != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aP:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mv
	dE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dE == mv {
		goto aQ
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mw {
		goto aQ
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mx
	if mx != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aQ:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fO
	my = *(*int32)(unsafe.Add(a, uint32(dA)+88))
	tV = m.G56
	dF = 1100
	if my == fO {
		ao = dF
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(my)+4))
	am = *(*int32)(unsafe.Add(a, uint32(tV)))
	if aS == am {
		goto aR
	}
	tW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(tW)+84))
	if mz&67108864 == 0 {
		goto fs
	}
	tX = Fn3384(m, aS, am)
	a = m.M
	fS = tX
cu:
	if fS == 0 {
		ao = dF
		goto g
	}
aR:
	mE = m.G1
	Fn3370(m, mE+19570, 1100, mE+3301)
	a = m.M
	Fn3371(m, dA, b+212, b+204, b+208)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dG {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dG + 1
	if dG == 1073741823 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dG + 2
cv:
	mF = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[6])))
	fT = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[11])))
	t6 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, t5, fT, t6)
	a = m.M
	if cr == 0 {
		goto ft
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mG {
		aT = cr
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = mG + 1
	aT = cr
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mJ
	bH = 1102
	v = Fn3379(m, aT, b+180, -2147483647)
	a = m.M
	if v == mJ {
		dO = bH
		dP = aT
		goto m
	}
	mK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mK {
		goto cx
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mL
	if mL != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cx:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ua = m.G26
	if fU != ua {
		goto fu
	}
	mM = *(*int32)(unsafe.Add(a, uint32(v)))
	if mM <= 1073741823 {
		goto fv
	}
	C = v
aS:
	un = m.G1
	dJ = m.Env.PyObject_Repr(m, N)
	a = m.M
	if dJ == 0 {
		dO = bH
		dP = C
		goto m
	}
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[12])))
	up = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	uq = m.G26
	if up == uq {
		an = dJ
		goto fw
	}
	mP = Fn3505(m, dJ, uo)
	a = m.M
	if mP == 0 {
		dO = bH
		dP = C
		goto m
	}
	an = mP
fw:
	mQ = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = us
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	mR = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ut = *(*int32)(unsafe.Add(a, uint32(C)+8))
	uu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	mS = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mT = 25
	mU = 31
	mV = 2
	mW = 7
	cs = Fn3509(m, b+176, 4, ut+uu+23, mS<<(uint(mT)%32)>>(uint(mU)%32)+int32(uint32(mS)>>(uint(mV)%32))&mW|(mR<<(uint(mT)%32)>>(uint(mU)%32)+int32(uint32(mR)>>(uint(mV)%32))&mW))
	a = m.M
	if cs != 0 {
		goto fx
	}
	aU = an
	dQ = bH
	aV = C
	aW = r
	goto l
q:
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < k3 {
		goto cy
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k4
	if k4 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cy:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k6 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k6 + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	k7 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[6])))
	fv = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[16])))
	tp = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, to, fv, tp)
	a = m.M
	if cl == 0 {
		goto fz
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k8 {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k8 + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cl
	cm = cl
fB:
	tt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tu = m.G27
	if tt == tu {
		goto fC
	}
	du = -2147483647
	aO = d
	aj = 0
	dv = aE
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	cn = Fn3379(m, aO, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cn
	if aj == 0 {
		goto aU
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lf {
		goto aU
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lg
	if lg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lh {
		goto cz
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = li
	if li != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lj {
		goto cA
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lk
	if lk != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cA:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ll
	if cn != 0 {
		goto fD
	}
	f = n
	g = 1104
	h = o
	i = ll
	j = e
	goto a
fh:
	fu = m.T0[ds].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fu
	if fu != 0 {
		A = fu
		co = L
		goto fj
	}
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto q
	}
	tl = m.G18
	tm = *(*int32)(unsafe.Add(a, uint32(tl)))
	tn = Fn3408(m, k2, tm)
	a = m.M
	if tn != 0 {
		goto fE
	}
	f = n
	g = 1097
	h = o
	i = bx
	j = e
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(ft))) = k1 + 1
	dt = ft
	goto cp
fi:
	if kY <= L {
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ai+L<<2+16)))
	k0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < k0 {
		dt = fs
		goto cp
	}
	ft = fs
	k1 = k0
	goto co
fE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
fz:
	k9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k9 == 0 {
		goto cB
	}
	tq = m.G13
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_GivenExceptionMatches(m, k9, tr)
	a = m.M
	if ts != 0 {
		goto fF
	}
	la = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = la
	f = n
	g = 1104
	h = o
	i = la
	j = e
	goto a
cB:
	fw = Fn3383(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fw
	if fw != 0 {
		cm = fw
		goto fB
	}
	f = n
	g = 1104
	h = o
	i = bx
	j = e
	goto a
fF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cB
fC:
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lb {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lb + 1
fG:
	lc = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lc {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lc + 1
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bz
	fx = 2
	fy = b + 176
	ld = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ld {
		du = fx
		aO = bz
		aj = by
		dv = fy
		goto aT
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = le
	if le != 0 {
		du = fx
		aO = bz
		aj = by
		dv = fy
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	du = fx
	aO = bz
	aj = by
	dv = fy
	goto aT
fD:
	lm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if !(lm <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+220))) = 0
		k = n
		l = o
		O = cY
		P = e
		goto L
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ln
	lo = b + 220
	if ln == 0 {
		nh = lo
		ni = cn
		nj = n
		nk = o
		goto bS
	}
	fW = lo
	fX = n
	fY = o
	goto ab
fl:
	dw = 1097
	B = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if B == 0 {
		f = n
		g = dw
		h = o
		i = bx
		j = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	lD = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lD {
		goto cC
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = lE
	if lE != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cC:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fF
	tG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(tG)+112))
	bA = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bA
	if bA == fF {
		lG = fF
		goto fI
	}
	lF = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lF
	if lF != 0 {
		goto fJ
	}
	lG = 1
fI:
	lH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lH {
		goto cD
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lI
	if lI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cD:
	lJ = 0
	tH = Fn3511(m)
	a = m.M
	if tH != 0 {
		f = n
		g = dw
		h = o
		i = lJ
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lG
	lK = m.G1
	if bA != 0 {
		goto fK
	}
	lL = 27185
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lK + lL
	tI = m.G17
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, lK+52540, b+80)
	a = m.M
	f = n
	g = dw
	h = o
	i = lJ
	j = e
	goto a
fM:
	fC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fC
	lz = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lz {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lz + 1
fN:
	fD = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fD
	lA = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lA {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lA + 1
	goto cr
cq:
	if cp < 3 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ty = m.G1
	tz = m.G17
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_Format(m, tA, ty+122329, b+48)
	a = m.M
	f = n
	g = 1097
	h = o
	i = bx
	j = e
	goto a
fk:
	lv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if lv == 2 {
		goto fM
	}
	cp = lv
	goto cq
fO:
	fB = 0
	lw = 1097
	if cp < fB {
		f = n
		g = lw
		h = o
		i = fB
		j = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	lx = m.G1
	if cp == 1 {
		goto fP
	}
	ly = 27185
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lx + ly
	tC = m.G17
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_Format(m, tD, lx+52540, b+64)
	a = m.M
	f = n
	g = lw
	h = o
	i = fB
	j = e
	goto a
fP:
	ly = 122704
	goto fQ
fJ:
	tL = m.T0[fG].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	tM = Fn3516(m, tL, 2)
	a = m.M
	if 0 <= tM {
		goto fR
	}
	f = n
	g = dw
	h = o
	i = B
	j = e
	goto a
fK:
	lL = 122704
	goto fL
fR:
	lM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lM {
		N = bA
		goto aK
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lN
	if lN != 0 {
		N = bA
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	N = bA
	goto aK
fp:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lU + 1
fS:
	lV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lV {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lV + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bD
	fH = 2
	fI = b + 176
	lW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lW {
		aP = bD
		ak = bC
		dx = fH
		dy = fI
		goto aN
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lX
	if lX != 0 {
		aP = bD
		ak = bC
		dx = fH
		dy = fI
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aP = bD
	ak = bC
	dx = fH
	dy = fI
	goto aN
fq:
	l5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < l5 {
		goto cE
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = l6
	if l6 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(dA)+92))
	fJ = tQ
fU:
	aQ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if aQ == 0 {
		goto fV
	}
	tR = m.G5
	if aQ != tR {
		goto fW
	}
fV:
	l7 = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	if l7 != 0 {
		fJ = l7
		goto fU
	}
	fK = 0
	bE = fK
	T = fK
	U = fK
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	ma = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ma {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ma + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	tT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tU = m.G27
	if tT == tU {
		goto fZ
	}
	aR = c
	al = 0
	dB = aE
	dC = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	cq = Fn3379(m, aR, dB, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cq
	if al == 0 {
		goto aW
	}
	mf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mf {
		goto aW
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mg
	if mg != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mh {
		goto cF
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mi
	if mi != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cF:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mj
	if cq == mj {
		goto fr
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mk {
		goto cG
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ml
	if ml != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cG:
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mm
	if T == mm {
		goto aX
	}
	mn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mn {
		goto aX
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mo
	if mo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	if bE == 0 {
		goto aY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mp {
		goto aY
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mq
	if mq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aY:
	if U == 0 {
		n = N
		o = bB
		L = co
		goto p
	}
	mr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mr {
		n = N
		o = bB
		L = co
		goto p
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ms
	if ms != 0 {
		n = N
		o = bB
		L = co
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = N
	o = bB
	L = co
	goto p
fW:
	l8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l8 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l8 + 1
f0:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < l9 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = l9 + 1
f1:
	tS = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	bE = aQ
	T = fL
	U = tS
	goto fX
fZ:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mb {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = mb + 1
f2:
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = mc + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bG
	fM = 2
	fN = b + 176
	md = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < md {
		aR = bG
		al = bF
		dB = fN
		dC = fM
		goto aV
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = me
	if me != 0 {
		aR = bG
		al = bF
		dB = fN
		dC = fM
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aR = bG
	al = bF
	dB = fN
	dC = fM
	goto aV
fs:
	tY = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+84))
	if -1 < tZ {
		goto r
	}
	if -1 < mz {
		goto r
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if t0&1073741824 == 0 {
		goto r
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if t1&64 == 0 {
		goto r
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if fP == 0 {
		goto f4
	}
	mA = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	if mA < 1 {
		ao = dF
		goto g
	}
	fQ = fP + 16
	mB = mA
f5:
	t2 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if t2 == am {
		goto aR
	}
	mC = mB + -1
	if mC == 0 {
		ao = dF
		goto g
	}
	fQ = fQ + 4
	mB = mC
	goto f5
r:
	t4 = m.Env.PyErr_GivenExceptionMatches(m, aS, am)
	a = m.M
	fS = t4
	goto cu
f4:
	fR = aS
f6:
	if fR == 0 {
		goto f7
	}
	mD = *(*int32)(unsafe.Add(a, uint32(fR)+128))
	if mD != am {
		fR = mD
		goto f6
	}
	goto aR
f7:
	t3 = m.G15
	fS = base.B2i32(am == t3)
	goto cu
ft:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto f8
	}
	t7 = m.G13
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_GivenExceptionMatches(m, mH, t8)
	a = m.M
	if t9 == 0 {
		goto bR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f8:
	mI = Fn3383(m, fT)
	a = m.M
	if mI == 0 {
		goto bR
	}
	aT = mI
	goto cw
cH:
	if 1073741823 < fV {
		C = dI
		goto aS
	}
	mO = fV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mO
	if mO != 0 {
		C = dI
		goto aS
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = dI
	goto aS
fu:
	ub = m.G24
	if fU != ub {
		goto f9
	}
	uc = m.G24
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+44))
	ue = m.T0[ud].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	dH = ue
cI:
	if dH != 0 {
		goto ga
	}
	aU = v
	dQ = bH
	aV = 0
	aW = r
	goto l
fv:
	mN = mM + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = mN
	dI = v
	fV = mN
	goto cH
f9:
	uf = m.G25
	if fU == uf {
		ug = m.G25
		uh = *(*int32)(unsafe.Add(a, uint32(ug)+44))
		ui = m.T0[uh].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		dH = ui
		goto cI
	}
	uj = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[12])))
	ul = m.Env.PyObject_Format(m, v, uk)
	a = m.M
	dH = ul
	goto cI
ga:
	um = *(*int32)(unsafe.Add(a, uint32(v)))
	dI = dH
	fV = um
	goto cH
fx:
	mX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mX {
		goto cJ
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = mY
	if mY != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cJ:
	mZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mZ {
		goto cK
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = m0
	if m0 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = r
	dK = m.Env.PyObject_VectorcallMethod(m, uw, b+144, int32(-2147483646), int32(0))
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m1 {
		goto cL
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = m2
	if m2 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cL:
	m3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m3 {
		goto cM
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = m4
	if m4 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cM:
	if dK != 0 {
		goto gb
	}
	ne = bH
	nf = 0
gc:
	ng = 0
	aU = ng
	dQ = ne
	aV = nf
	aW = ng
	goto l
gb:
	m5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < m5 {
		goto cN
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = m6
	if m6 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cN:
	m7 = m.Env.PyThreadState_Get(m)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ux = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ux == bI {
		goto gd
	}
	uy = m.Env.PyException_SetTraceback(m, r, bI)
	a = m.M
gd:
	dM = *(*int32)(unsafe.Add(a, uint32(m7)+88))
	*(*int32)(unsafe.Add(a, uint32(m7)+88)) = r
	if dM == 0 {
		goto aZ
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < m8 {
		goto aZ
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = m9
	if m9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aZ:
	if dL == 0 {
		goto a0
	}
	na = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < na {
		goto a0
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nb
	if nb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
a0:
	if bI == 0 {
		goto a1
	}
	nc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < nc {
		goto a1
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = nd
	if nd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
a1:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dN
	ne = 1103
	nf = dN
	goto gc
d7:
	fZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nv = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < nv {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = nv + 1
ge:
	cu = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if cu != 0 {
		goto gf
	}
	f0 = 0
cO:
	bJ = f0
	bK = fZ
	f1 = V
	goto d8
gf:
	nw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nw {
		f0 = cu
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = nw + 1
	f0 = cu
	goto cO
cP:
	qQ = 0
	f = H
	g = 1084
	h = I
	i = qQ
	j = qQ
	goto a
s:
	f = H
	g = er
	h = I
	i = es
	j = 0
	goto a
j:
	n0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cQ:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f9
	n2 = m.G5
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < n3 {
		cK = n2
		cL = b
		cM = H
		cN = d
		cO = I
		cP = f9
		goto bv
	}
	n4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n4))) = n3 + 1
	cK = n4
	cL = b
	cM = H
	cN = d
	cO = I
	cP = f9
	goto bv
dy:
	f8 = m.T0[dW].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f8
	if f8 != 0 {
		t = f8
		n5 = a0
		goto dA
	}
	nZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if nZ == 0 {
		goto j
	}
	uG = m.G18
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = Fn3408(m, nZ, uH)
	a = m.M
	if uI == 0 {
		goto cP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	*(*int32)(unsafe.Add(a, uint32(f7))) = nY + 1
	dX = f7
	goto bA
dz:
	if nV <= a0 {
		goto j
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ap+a0<<2+16)))
	nX = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nX {
		dX = f6
		goto bA
	}
	f7 = f6
	nY = nX
	goto bz
dC:
	D = m.Env.PyObject_GetIter(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	dY = 1084
	if D != 0 {
		goto gg
	}
	ok = 0
	f = H
	g = dY
	h = I
	i = ok
	j = ok
	goto a
gh:
	gd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gd
	og = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < og {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = og + 1
gi:
	ge = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ge
	oh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < oh {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = oh + 1
	goto bC
bB:
	if cy < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uM = m.G1
	uN = m.G17
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_Format(m, uO, uM+122329, b)
	a = m.M
	goto cP
dB:
	oc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if oc == 2 {
		goto gh
	}
	cy = oc
	goto bB
gj:
	gc = 0
	od = 1084
	if cy < gc {
		er = od
		es = gc
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	oe = m.G1
	if cy == 1 {
		goto gk
	}
	of = 27185
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oe + of
	uQ = m.G17
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	uS = m.Env.PyErr_Format(m, uR, oe+52540, b+16)
	a = m.M
	er = od
	es = gc
	goto s
gk:
	of = 122704
	goto gl
gg:
	ol = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ol {
		goto cR
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = om
	if om != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
cR:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gf
	uU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(uU)+112))
	dZ = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dZ
	if dZ == gf {
		oo = gf
		goto gm
	}
	on = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = on
	if on != 0 {
		goto gn
	}
	oo = 1
gm:
	op = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < op {
		goto cS
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = oq
	if oq != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cS:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	uV = Fn3511(m)
	a = m.M
	if uV != 0 {
		er = dY
		es = gh
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oo
	or = m.G1
	if dZ != 0 {
		goto gp
	}
	os = 27185
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = or + os
	uW = m.G17
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_Format(m, uX, or+52540, b+32)
	a = m.M
	f = H
	g = dY
	h = I
	i = gh
	j = 0
	goto a
gn:
	ot = 0
	uZ = m.T0[gg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	u0 = Fn3516(m, uZ, 2)
	a = m.M
	if u0 < ot {
		er = dY
		es = ot
		goto s
	}
	ou = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ou {
		goto cT
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ov
	if ov != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	cz = dZ
	goto dF
gp:
	os = 122704
	goto gq
dH:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oB {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = oB + 1
gr:
	oC = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < oC {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = oC + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO
	gj = 2
	gk = b + 176
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oD {
		aq = bN
		d0 = gk
		d1 = bO
		d2 = gj
		goto H
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oE
	if oE != 0 {
		aq = bN
		d0 = gk
		d1 = bO
		d2 = gj
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bN
	d0 = gk
	d1 = bO
	d2 = gj
	goto H
dI:
	oK = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oK {
		goto cU
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = oL
	if oL != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	d3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(d3)+92))
	gm = u3
gt:
	a1 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if a1 == 0 {
		goto gu
	}
	u4 = m.G5
	if a1 != u4 {
		goto gv
	}
gu:
	oM = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if oM != 0 {
		gm = oM
		goto gt
	}
	gn = 0
	bP = gn
	W = gn
	X = gn
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oP {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oP + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u7 = m.G27
	if u6 == u7 {
		goto gy
	}
	a2 = c
	d4 = -2147483647
	ar = 0
	d5 = f4
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	cB = Fn3379(m, a2, d5, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cB
	if ar == 0 {
		goto a3
	}
	oU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < oU {
		goto a3
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = oV
	if oV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	oW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oW {
		goto cV
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oX
	if oX != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cV:
	if cB == 0 {
		goto gz
	}
	oY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oY {
		goto cW
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oZ
	if oZ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o0
	if W == o0 {
		goto a4
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < o1 {
		goto a4
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = o2
	if o2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	if bP == 0 {
		goto a5
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < o3 {
		goto a5
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = o4
	if o4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a5:
	if X == 0 {
		goto a6
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < o5 {
		goto a6
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = o6
	if o6 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o7 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o7 + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	o8 = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[6])))
	gs = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[10])))
	u9 = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, u8, gs, u9)
	a = m.M
	if cC == 0 {
		goto gB
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < o9 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = o9 + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cC
	cJ = cC
gD:
	vV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vW = m.G27
	if vV == vW {
		goto gE
	}
	eo = -2147483647
	a9 = d
	av = 0
	ep = f4
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = av
	vX = Fn3379(m, a9, ep, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vX
	if av == 0 {
		goto a8
	}
	qH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < qH {
		goto a8
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = qI
	if qI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qJ {
		goto cX
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qK
	if qK != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	qL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < qL {
		goto cY
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = qM
	if qM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cY:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = qN
	eq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if eq != 0 {
		goto gF
	}
	aw = 1091
	ax = qN
	goto c
gv:
	oN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oN {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = oN + 1
gG:
	gp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < oO {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = oO + 1
gH:
	u5 = m.Env.PyException_GetTraceback(m, a1)
	a = m.M
	bP = a1
	W = gp
	X = u5
	goto gw
gy:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < oQ {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = oQ + 1
gI:
	oR = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oR {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = oR + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bR
	gq = 2
	gr = b + 176
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oS {
		a2 = bR
		d4 = gq
		ar = bQ
		d5 = gr
		goto a2
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oT
	if oT != 0 {
		a2 = bR
		d4 = gq
		ar = bQ
		d5 = gr
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = bR
	d4 = gq
	ar = bQ
	d5 = gr
	goto a2
i:
	qw = *(*int32)(unsafe.Add(a, uint32(d3)+92))
	en = *(*int32)(unsafe.Add(a, uint32(qw)))
	*(*int32)(unsafe.Add(a, uint32(qw))) = bP
	if en == 0 {
		goto a9
	}
	qx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qx {
		goto a9
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qy
	if qy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
a9:
	if W == 0 {
		goto ba
	}
	qz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < qz {
		goto ba
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = qA
	if qA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	cI = 0
	if X == cI {
		aw = au
		ax = cI
		goto c
	}
	qB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qB {
		aw = au
		ax = cI
		goto c
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qC
	if qC != 0 {
		aw = au
		ax = cI
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aw = au
	ax = cI
	goto c
t:
	cG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	if a7 == a8 {
		goto bb
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < p3 {
		goto bb
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = p4
	if p4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	if a6 == 0 {
		goto bc
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < p5 {
		goto bc
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = p6
	if p6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bc:
	if a5 == 0 {
		goto bd
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < p7 {
		goto bd
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = p8
	if p8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bd:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ei == 0 {
		goto be
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < p9 {
		goto be
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qa
	if qa != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
be:
	qb = *(*int32)(unsafe.Add(a, uint32(cG)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(qb)))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(qb))) = vR
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gD
	if Y == gD {
		goto gK
	}
	vS = m.G5
	if Y != vS {
		goto gL
	}
gK:
	if Y == 0 {
		goto bf
	}
	qc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qc {
		goto bf
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qd
	if qd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bf:
	qg = 0
	bT = qg
	bU = qg
	gG = gD
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	Fn3371(m, cG, b+172, b+168, b+164)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qh {
		goto cZ
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qi
	if qi != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cZ:
	qj = *(*int32)(unsafe.Add(a, uint32(cG)+92))
	ej = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = gG
	if ej == 0 {
		goto bg
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qk {
		goto bg
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ql
	if ql != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bg:
	if bU == 0 {
		goto bh
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < qm {
		goto bh
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = qn
	if qn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bh:
	if bT == 0 {
		goto bi
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qo {
		goto bi
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qp
	if qp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bi:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if el == 0 {
		goto c0
	}
	vT = *(*int32)(unsafe.Add(a, uint32(el)+20))
	if vT == bV {
		goto c0
	}
	vU = m.Env.PyException_SetTraceback(m, el, bV)
	a = m.M
c0:
	em = *(*int32)(unsafe.Add(a, uint32(cG)+88))
	*(*int32)(unsafe.Add(a, uint32(cG)+88)) = el
	if em == 0 {
		goto bj
	}
	qq = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < qq {
		goto bj
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = qr
	if qr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
bj:
	if ek == 0 {
		goto bk
	}
	qs = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < qs {
		goto bk
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = qt
	if qt != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bk:
	if bV == 0 {
		goto bl
	}
	qu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qu {
		goto bl
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qv
	if qv != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bl:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	au = eh
	goto i
c1:
	a5 = p1
	eh = p2
	a6 = 0
	a7 = s
	goto t
c2:
	p1 = 0
	p2 = 1089
	goto c1
bm:
	a5 = 0
	eh = ea
	a6 = gC
	a7 = s
	goto t
gB:
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ == 0 {
		goto c3
	}
	vO = m.G13
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, pZ, vP)
	a = m.M
	if vQ != 0 {
		goto gN
	}
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = p0
	aw = 1091
	ax = p0
	goto c
gz:
	pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pa
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if d6 == pa {
		goto bn
	}
	pb = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pb {
		goto bn
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pc
	if pc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bn:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gt
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d7 == gt {
		goto bo
	}
	pd = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < pd {
		goto bo
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = pe
	if pe != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bo:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(d3)+88))
	va = m.G56
	d8 = 1087
	if pg == pf {
		au = d8
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	as = *(*int32)(unsafe.Add(a, uint32(va)))
	if a3 == as {
		goto bp
	}
	vb = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(vb)+84))
	if ph&67108864 == 0 {
		goto gO
	}
	vc = Fn3384(m, a3, as)
	a = m.M
	gx = vc
c4:
	if gx == 0 {
		au = d8
		goto i
	}
bp:
	pm = m.G1
	Fn3370(m, pm+19570, 1087, pm+3301)
	a = m.M
	Fn3371(m, d3, b+216, b+208, b+212)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d9 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d9 + 1
	if d9 == 1073741823 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d9 + 2
c5:
	pn = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[6])))
	gy = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[11])))
	vl = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, vk, gy, vl)
	a = m.M
	if cD == 0 {
		goto gP
	}
	po = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < po {
		a4 = cD
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = po + 1
	a4 = cD
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pr
	ea = 1089
	w = Fn3379(m, a4, b+180, -2147483647)
	a = m.M
	if w == pr {
		gC = a4
		goto bm
	}
	ps = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ps {
		goto c7
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pt
	if pt != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c7:
	gz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	vp = m.G26
	if gz != vp {
		goto gQ
	}
	pu = *(*int32)(unsafe.Add(a, uint32(w)))
	if pu <= 1073741823 {
		goto gR
	}
	E = w
bq:
	vC = m.G1
	ed = m.Env.PyObject_Repr(m, cz)
	a = m.M
	if ed == 0 {
		gC = E
		goto bm
	}
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[12])))
	vE = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	vF = m.G26
	if vE == vF {
		at = ed
		goto gS
	}
	px = Fn3505(m, ed, vD)
	a = m.M
	if px == 0 {
		gC = E
		goto bm
	}
	at = px
gS:
	py = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = vH
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = E
	pz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	vI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	vJ = *(*int32)(unsafe.Add(a, uint32(at)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(at)+16))
	pB = 25
	pC = 31
	pD = 2
	pE = 7
	cE = Fn3509(m, b+176, 4, vI+vJ+23, pA<<(uint(pB)%32)>>(uint(pC)%32)+int32(uint32(pA)>>(uint(pD)%32))&pE|(pz<<(uint(pB)%32)>>(uint(pC)%32)+int32(uint32(pz)>>(uint(pD)%32))&pE))
	a = m.M
	if cE != 0 {
		goto gT
	}
	a5 = at
	eh = ea
	a6 = E
	a7 = s
	goto t
gO:
	vd = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ve = *(*int32)(unsafe.Add(a, uint32(vd)+84))
	if -1 < ve {
		goto u
	}
	if -1 < ph {
		goto u
	}
	vf = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if vf&1073741824 == 0 {
		goto u
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if vg&64 == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(a3)+172))
	if gu == 0 {
		goto gU
	}
	pi = *(*int32)(unsafe.Add(a, uint32(gu)+8))
	if pi < 1 {
		au = d8
		goto i
	}
	gv = gu + 16
	pj = pi
gV:
	vh = *(*int32)(unsafe.Add(a, uint32(gv)))
	if vh == as {
		goto bp
	}
	pk = pj + -1
	if pk == 0 {
		au = d8
		goto i
	}
	gv = gv + 4
	pj = pk
	goto gV
u:
	vj = m.Env.PyErr_GivenExceptionMatches(m, a3, as)
	a = m.M
	gx = vj
	goto c4
gU:
	gw = a3
gW:
	if gw == 0 {
		goto gX
	}
	pl = *(*int32)(unsafe.Add(a, uint32(gw)+128))
	if pl != as {
		gw = pl
		goto gW
	}
	goto bp
gX:
	vi = m.G15
	gx = base.B2i32(as == vi)
	goto c4
gP:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto gY
	}
	vm = m.G13
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, pp, vn)
	a = m.M
	if vo == 0 {
		goto c2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gY:
	pq = Fn3383(m, gy)
	a = m.M
	if pq == 0 {
		goto c2
	}
	a4 = pq
	goto c6
c8:
	if 1073741823 < gA {
		E = ec
		goto bq
	}
	pw = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	if pw != 0 {
		E = ec
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	E = ec
	goto bq
gQ:
	vq = m.G24
	if gz != vq {
		goto gZ
	}
	vr = m.G24
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+44))
	vt = m.T0[vs].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	eb = vt
c9:
	if eb == 0 {
		p1 = w
		p2 = ea
		goto c1
	}
	vB = *(*int32)(unsafe.Add(a, uint32(w)))
	gA = vB
	ec = eb
	goto c8
gR:
	pv = pu + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pv
	gA = pv
	ec = w
	goto c8
gZ:
	vu = m.G25
	if gz == vu {
		vv = m.G25
		vw = *(*int32)(unsafe.Add(a, uint32(vv)+44))
		vx = m.T0[vw].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		eb = vx
		goto c9
	}
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[12])))
	vA = m.Env.PyObject_Format(m, w, vz)
	a = m.M
	eb = vA
	goto c9
gT:
	pF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pF {
		goto da
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pG
	if pG != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
da:
	pH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pH {
		goto db
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pI
	if pI != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	cF = m.Env.PyObject_VectorcallMethod(m, vL, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	pJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pJ {
		goto dc
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = pK
	if pK != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
dc:
	pL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pL {
		goto dd
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pM
	if pM != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dd:
	if cF != 0 {
		goto g0
	}
	pW = 0
	pX = ea
g1:
	pY = 0
	a5 = pW
	eh = pX
	a6 = pY
	a7 = pY
	goto t
g0:
	pN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pN {
		goto de
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pO
	if pO != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pP = m.Env.PyThreadState_Get(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+216))
	vM = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if vM == bS {
		goto g2
	}
	vN = m.Env.PyException_SetTraceback(m, s, bS)
	a = m.M
g2:
	ef = *(*int32)(unsafe.Add(a, uint32(pP)+88))
	*(*int32)(unsafe.Add(a, uint32(pP)+88)) = s
	if ef == 0 {
		goto br
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < pQ {
		goto br
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pR
	if pR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
br:
	if ee == 0 {
		goto bs
	}
	pS = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pS {
		goto bs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = pT
	if pT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
bs:
	if bS == 0 {
		goto bt
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pU {
		goto bt
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pV
	if pV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bt:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eg
	pW = eg
	pX = 1090
	goto g1
c3:
	gB = Fn3383(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gB
	if gB != 0 {
		cJ = gB
		goto gD
	}
	aw = 1091
	ax = 0
	goto c
gN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c3
gL:
	gE = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < qe {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = qe + 1
g3:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if cH != 0 {
		goto g4
	}
	gF = 0
df:
	bT = gF
	bU = gE
	gG = Y
	goto gM
g4:
	qf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < qf {
		gF = cH
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = qf + 1
	gF = cH
	goto df
gE:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < qD {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = qD + 1
g5:
	qE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < qE {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = qE + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bY
	gH = 2
	gI = b + 176
	qF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qF {
		eo = gH
		a9 = bY
		av = bX
		ep = gI
		goto a7
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qG
	if qG != 0 {
		eo = gH
		a9 = bY
		av = bX
		ep = gI
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	eo = gH
	a9 = bY
	av = bX
	ep = gI
	goto a7
gF:
	qO = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < qO {
		goto dg
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = qP
	if qP != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	H = cz
	I = gi
	a0 = n5
	goto dx
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Q, rp, b, fT, rq, eg, rr, b4, fU, fV, rs, rt, ru, fW, eh, at int32
	var rv, rw, cU, cV, fX, fY, fZ, f0, b5, bF, f1, f2, f3, d, f4, f5 int32
	var ei, f6, f7, ej, R, rx, f8, ry, f9, rz, rA, S, rB, rC, rD, rE int32
	var ga, gb, gc, gd, ge, gf, gg, b6, rF, ek, aR, rG, gh, el, gi, em int32
	var gj, rH, cW, ab, ac, gk, gl, rI, en, rJ, b7, gm, gn, rK, rL, rM int32
	var eo, au, rN, rO, cX, cY, gp, gq, gr, gs, gt, bG, gu, gv, rP, av int32
	var gw, h, gx, gy, gz, gA, ep, gB, gC, gD, gE, rQ, rR, gF, gG, cZ int32
	var gH, rS, gI, eq, gJ, gK, b8, rT, rU, rV, rW, gL, gM, rX, rY, rZ int32
	var b9, gN, er, gO, ca, gP, B, gQ, gR, es, r0, et, bH, gS, gT, gU int32
	var gV, r1, gW, gX, r2, r3, r4, r5, r6, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, bI, cb, g6, r7, g7, r8, g8, r9, sa, g9, eu, ha, hb, hc, sb int32
	var hd, cc, sc, he, sd, se, hf, hg, hh, hi, c0, hj, hk, hl, c1, hm int32
	var hn, ho, c2, hp, hq, hr, c3, hs, ht, hu, hv, sf, aS, aw, sg, hw int32
	var sh, si, sj, sk, sl, ev, hx, ew, hy, sm, hz, ex, hA, sn, so, c4 int32
	var hB, ad, hC, hD, sp, ey, sq, cd, hE, hF, sr, ss, st, hG, aj, su int32
	var hH, sv, hI, sw, sx, ak, hJ, hK, hL, hM, sy, sz, ce, cf, hN, hO int32
	var ez, eA, hP, hQ, ax, aT, c5, c6, hR, sA, hS, hT, hU, hV, j, hW int32
	var hX, sB, eB, sC, cg, hY, hZ, sD, sE, sF, h0, T, sG, h1, sH, h2 int32
	var sI, sJ, bJ, eC, eD, h3, h4, sK, sL, h5, sM, h6, sN, sO, t, eE int32
	var sP, h7, h8, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, c7, s1 int32
	var c8, eF, h9, ae, s2, ia, s3, ib, ic, id, ie, c9, ig, ih, ii, ij int32
	var ik, ay, s4, s5, ch, ci, il, im, eG, eH, in, io, az, aU, da, db int32
	var ip, s6, iq, ir, is, it, iu, iv, dc, iw, ix, s7, s8, s9, ta, iy int32
	var iz, iA, eI, iB, iC, dd, iD, iE, iF, de, iG, iH, iI, df, iJ, iK int32
	var iL, dg, iM, iN, iO, iP, iQ, iR, iS, iT, dh, di, eJ, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, aV, aW, dj, cj, aX, aY, ck, aZ, i2, i3, i4 int32
	var i5, i6, i7, i8, i9, dk, ja, jb, jc, al, tb, eK, tc, jd, je, eL int32
	var jf, cl, jg, eM, jh, eN, bK, bL, ji, jj, jk, dl, jl, jm, jn, jo int32
	var jp, jq, bM, dm, dn, td, te, do, jr, js, jt, ju, jv, jw, bN, C int32
	var tf, tg, th, ti, jx, jy, jz, tj, jA, tk, jB, tl, tm, U, jC, tn int32
	var to, tp, tq, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, tr, ts int32
	var tt, jO, tu, jP, tv, tw, V, eO, tx, ty, tz, tA, jQ, jR, jS, jT int32
	var jU, jV, tB, tC, eP, e, jW, jX, tD, eQ, tE, cm, jY, jZ, tF, tG int32
	var tH, j0, eR, aA, tI, tJ, dp, dq, j1, j2, j3, j4, cn, bO, j5, j6 int32
	var j7, c, j8, j9, ka, kb, kc, dr, eS, aB, tK, eT, a0, tL, kd, eU int32
	var ke, eV, kf, tM, x, y, a1, kg, tN, tO, aC, kh, ki, kj, kk, kl int32
	var km, kn, ko, kp, kq, tP, kr, tQ, ks, tR, ds, kt, ku, aD, eW, kv int32
	var bP, kw, bQ, kx, f, am, ky, tS, eX, tT, co, kz, kA, tU, tV, tW int32
	var eY, tX, a2, kB, tY, aE, kC, tZ, t0, z, kD, kE, kF, kG, kH, kI int32
	var a3, a4, t1, eZ, a5, t2, kJ, e0, kK, e1, kL, t3, a6, a7, a8, kM int32
	var t4, t5, D, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, aF, e2 int32
	var a9, cp, kY, bR, kZ, bS, k0, cq, dt, t6, t7, bT, k1, k2, k3, du int32
	var e3, k4, t8, aG, t9, ua, cr, cs, k5, k6, e4, e5, k7, k8, dv, ba int32
	var ct, dw, cu, k9, la, lb, lc, ub, ld, uc, e6, le, lf, e7, lg, lh int32
	var e8, li, lj, ud, lk, ue, ll, uf, lm, ug, uh, an, ln, ui, lo, uj int32
	var lp, uk, ul, aH, lq, lr, ls, e9, um, lt, un, uo, up, fa, uq, ur int32
	var bb, lu, lv, cv, us, ut, bc, bd, uu, fb, lw, lx, ly, cw, lz, lA int32
	var uv, lB, uw, lC, ux, uy, be, uz, lD, lE, lF, lG, lH, uA, lI, uB int32
	var lJ, uC, uD, lK, lL, lM, lN, dx, uE, uF, ao, lO, uG, uH, bU, cx int32
	var lP, lQ, fc, fd, lR, lS, cy, bf, dy, dz, lT, cz, lU, lV, fe, lW int32
	var lX, lY, uI, lZ, uJ, l7, uK, uL, l8, l9, cA, uM, uN, ap, ff, uO int32
	var uP, uQ, ma, uR, mb, mc, md, me, uS, mf, uT, mg, uU, uV, E, cB int32
	var aI, uW, mh, uX, mi, uY, uZ, af, u0, mj, mk, fg, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, fh, u1, mx, bg, u2, my, u3, u4 int32
	var aJ, dA, u5, u6, u7, mz, u8, mA, mB, mC, u9, va, aK, mD, vb, vc int32
	var dB, dC, mE, mF, mG, mH, fi, cC, mI, mJ, vd, bh, mK, mL, mM, mN int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, cD, m0, m1, m2 int32
	var m3, fj, ve, m4, cE, vf, m5, vg, vh, m6, m7, m8, m9, dD, dE, vi int32
	var vj, aq, vk, na, nb, nc, vl, vm, aL, nd, vn, vo, dF, fk, ne, nf int32
	var ng, nh, ni, fl, bV, nj, vp, bi, nk, bj, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, vq, nv, vr, nw, vs, vt, nx, ny, nz, nA, fm, vu int32
	var vv, i, bk, fn, vw, vx, A, cF, vy, vz, ag, dG, vA, nB, vB, nC int32
	var vC, vD, bl, vE, nD, vF, nE, vG, vH, bm, vI, nF, vJ, nG, vK, vL int32
	var aM, vM, nH, vN, nI, vO, vP, bn, vQ, vR, dH, fo, nJ, nK, nL, nM int32
	var fp, bW, nN, nO, vS, bo, nP, cG, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, dI, bp, bq, br, bs, bt, bu, n4, vT, vU int32
	var cH, cI, n5, n6, fq, fr, n7, n8, cJ, bv, dJ, dK, vV, vW, bw, n9 int32
	var oa, ob, oc, vX, od, vY, oe, vZ, v0, of, og, oh, oi, oj, v1, ok int32
	var v2, ol, v3, v4, v5, v6, om, on, v7, v8, v9, wa, oo, op, oq, or int32
	var fs, wb, wc, cK, os, ot, wd, ou, we, wf, ov, dL, bx, by, bz, u int32
	var v, dM, dN, dO, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH int32
	var oI, oJ, oK, oL, g, wg, wh, wi, wj, oM, wk, oN, ft, oO, fu, fv int32
	var oP, oQ, fw, oR, wl, cL, oS, fx, fy, oT, wm, oU, fz, bX, wn, wo int32
	var wp, dP, fA, oV, fB, oW, wq, oX, fC, oY, wr, oZ, cM, fD, ws, dQ int32
	var o0, o1, o2, wt, wu, dR, o3, o4, o5, o6, o7, o8, fE, o9, k, pa int32
	var wv, ww, wx, wy, pb, pc, pd, wz, wA, wB, dS, pe, wC, fF, wD, cN int32
	var pf, pg, wE, wF, wG, ph, F, wH, pi, wI, pj, wJ, wK, bY, fG, dT int32
	var pk, pl, wL, wM, pm, wN, pn, wO, wP, w, fH, wQ, po, pp, wR, wS int32
	var wT, wU, wV, wW, wX, wY, wZ, w0, w1, dU, w2, dV, fI, pq, ah, w3 int32
	var pr, w4, ps, pt, pu, dW, pv, pw, px, py, pz, aN, w5, w6, cO, cP int32
	var pA, pB, fJ, fK, pC, pD, bA, dX, aO, dY, pE, w7, pF, pG, pH, pI int32
	var pJ, pK, dZ, pL, pM, w8, pN, w9, fL, pO, pP, fM, pQ, pR, fN, pS int32
	var pT, pU, pV, pW, d0, pX, pY, pZ, p0, p1, d1, xa, p2, xb, p3, xc int32
	var xd, d2, d3, p4, bB, bC, d4, bD, cQ, bE, p5, p6, p7, p8, p9, qa int32
	var d5, qb, qc, qd, ar, xe, fO, xf, qe, qf, fP, qg, cR, qh, fQ, qi int32
	var fR, bZ, b0, qj, qk, ql, d6, qm, qn, qo, qp, qq, qr, b1, d7, d8 int32
	var xg, xh, d9, qs, qt, qu, qv, qw, qx, cS, qy, qz, fS, qA, ea, qB int32
	var qC, qD, qE, qF, qG, qH, aP, qI, qJ, b2, b3, qK, eb, qL, qM, qN int32
	var qO, cT, qP, qQ, G, H, I, as, qR, ai, l, n, o, J, p, K int32
	var L, N, O, P, q, r, s, ec, qS, qT, ed, qU, qV, ee, qW, qX int32
	var ef, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc int32
	var rd, re, W, aQ, X, Y, Z, aa, rf, rg, rh, ri, rj, rk, rl, rm int32
	var rn, ro int32
	_, _, _, _, _, _, _ = rW, rZ, r4, te, up, wu, xh
	Q = 0
	rp = m.G0
	b = rp - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	fT = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[17])))
	eg = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[18])))
	rr = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, rq, eg, rr)
	a = m.M
	if b4 == Q {
		goto da
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fU + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	at = b4
dc:
	rv = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rw = m.G27
	if rv == rw {
		goto dd
	}
	b5 = at
	bF = 0
	f1 = b + 68
	f2 = -2147483647
de:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	f3 = 0
	d = Fn5779(m, b5, f1, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if bF == f3 {
		goto r
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f4 {
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f5
	if f5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
r:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	f6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f6 {
		goto a9
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f7
	if f7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if d != 0 {
		goto df
	}
	ej = ei
ba:
	R = 0
	l = R
	n = R
	o = R
	J = R
	p = ej
	K = R
	L = R
	N = R
	O = R
	P = 593
	q = R
	r = R
	s = R
d:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ec == 0 {
		goto s
	}
	qS = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < qS {
		goto s
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = qT
	if qT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
s:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ed == 0 {
		goto t
	}
	qU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qU {
		goto t
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qV
	if qV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
t:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ee == 0 {
		goto u
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qW {
		goto u
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = qX
	if qX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
u:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ef == 0 {
		goto v
	}
	qY = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < qY {
		goto v
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = qZ
	if qZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q0 {
		goto w
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = q1
	if q1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if s == 0 {
		goto x
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < q2 {
		goto x
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = q3
	if q3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q4 {
		goto y
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = q5
	if q5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q6 {
		goto z
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = q7
	if q7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if r == 0 {
		goto A
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < q8 {
		goto A
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = q9
	if q9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ra {
		goto B
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rb
	if rb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	rc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < rc {
		goto C
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = rd
	if rd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	re = m.G1
	Fn5788(m, re+16550, P, re+2753)
	a = m.M
	W = J
	aQ = 0
	X = K
	Y = L
	Z = N
	aa = O
e:
	if Y == 0 {
		goto D
	}
	rf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < rf {
		goto D
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = rg
	if rg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	rh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < rh {
		goto E
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ri
	if ri != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	if X == 0 {
		goto F
	}
	rj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < rj {
		goto F
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = rk
	if rk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	if W == 0 {
		goto G
	}
	rl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < rl {
		goto G
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = rm
	if rm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	if aa == 0 {
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < rn {
		goto H
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ro
	if ro != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	m.G0 = b + 176
	return aQ
df:
	rx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[19])))
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ry)+72))
	if f9 == 0 {
		goto dg
	}
	rz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, l0, f8)
	a = m.M
	S = rz
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
	if S == 0 {
		qR = ei
		goto bb
	}
	rB = m.G22
	if S == rB {
		goto bc
	}
	rC = m.G21
	if S == rC {
		goto bc
	}
	rD = m.G5
	if S != rD {
		goto di
	}
bc:
	rE = m.G22
	gc = base.B2i32(S == rE)
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gd {
		goto bd
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ge
	if ge != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bd:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	if gc != 0 {
		e = gf
		goto I
	}
	gg = b + 68
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	ek = rF
dk:
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	if aR == 0 {
		goto dl
	}
	rG = m.G5
	if aR != rG {
		goto dm
	}
dl:
	gh = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	if gh != 0 {
		ek = gh
		goto dk
	}
	el = 0
	cW = el
	ab = el
	ac = el
dn:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gk
	gl = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[17])))
	en = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[20])))
	rJ = *(*int32)(unsafe.Add(a, uint32(en)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rI, en, rJ)
	a = m.M
	if b7 == gk {
		goto do
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gm {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gm + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b7
	au = b7
dq:
	rN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	rO = m.G27
	if rN == rO {
		goto dr
	}
	gt = au
	bG = 0
	gu = b + 64 | 4
	gv = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	rP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = av
	if av == 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gw {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = gw + 1
dt:
	h = m.Env.PyObject_Vectorcall(m, gt, gu, gv, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	if bG == 0 {
		goto J
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gx {
		goto J
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gy
	if gy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gz {
		goto be
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gA
	if gA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gB = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < gB {
		goto bf
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = gC
	if gC != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bf:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	if h == gD {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	rQ = m.G29
	if gE == rQ {
		goto du
	}
	rR = m.G28
	if gE != rR {
		goto dv
	}
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gF != 2 {
		b8 = gF
		goto bg
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gH {
		gI = gG
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gH + 1
	rS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gI = rS
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	eq = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < gJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = gJ + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eq
	ca = cZ
bh:
	gP = *(*int32)(unsafe.Add(a, uint32(h)))
	if gP <= 1073741823 {
		goto dy
	}
	bI = ca
	cb = b + 172
k:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = g6
	r7 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[22])))
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(r8)+76))
	if g8 == g6 {
		goto dz
	}
	r9 = m.T0[g8].(func(*base.Module, int32, int32, int32) int32)(m, l0, g7, bI)
	a = m.M
	g9 = r9
dA:
	if g9 < 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ha = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < ha {
		goto bi
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = hb
	if hb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bi:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hc
	sb = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[23])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	he = *(*int32)(unsafe.Add(a, uint32(sc)+76))
	if he == hc {
		goto dB
	}
	sd = m.T0[he].(func(*base.Module, int32, int32, int32) int32)(m, l0, hd, cc)
	a = m.M
	hf = sd
dC:
	if hf < 0 {
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hg {
		goto bj
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hh
	if hh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bj:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hi
	Fn5764(m, ab)
	a = m.M
	Fn5764(m, cW)
	a = m.M
	Fn5764(m, ac)
	a = m.M
	C = hi
l:
	tf = m.G22
	if l3 == tf {
		goto bk
	}
	tg = m.G21
	if l3 == tg {
		goto bk
	}
	th = m.G5
	if l3 != th {
		goto dD
	}
bk:
	ti = m.G22
	jz = base.B2i32(l3 == ti)
dE:
	if jz != 0 {
		goto bl
	}
	tj = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[19])))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(tk)+72))
	if jB == 0 {
		goto dF
	}
	tl = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, l0, jA)
	a = m.M
	U = tl
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = U
	jC = 615
	if U == 0 {
		qI = jC
		goto bm
	}
	tn = m.G22
	if U == tn {
		goto bn
	}
	to = m.G21
	if U == to {
		goto bn
	}
	tp = m.G5
	if U != tp {
		goto dH
	}
bn:
	tq = m.G22
	jF = base.B2i32(U == tq)
dI:
	jG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jG {
		goto bo
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jH
	if jH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bo:
	jI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jI
	if jF != 0 {
		goto bl
	}
	jJ = m.G21
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < jK {
		jM = jJ
		goto dJ
	}
	jL = m.G21
	*(*int32)(unsafe.Add(a, uint32(jL))) = jK + 1
	jM = jL
dJ:
	jN = 0
	W = jN
	aQ = jM
	X = jN
	Y = d
	Z = C
	aa = jI
	goto e
da:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto bp
	}
	rs = m.G13
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_GivenExceptionMatches(m, fV, rt)
	a = m.M
	if ru != 0 {
		goto dK
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fW
	ej = fW
	goto ba
bp:
	eh = Fn5791(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	if eh != 0 {
		at = eh
		goto dc
	}
	ej = 0
	goto ba
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
dd:
	cU = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fX {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fX + 1
dL:
	fY = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fY {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fY + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	fZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fZ {
		goto bq
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f0
	if f0 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	b5 = cV
	bF = cU
	f1 = b + 64
	f2 = 2
	goto de
dg:
	rA = m.Env.PyObject_GetAttr(m, l0, f8)
	a = m.M
	S = rA
	goto dh
bb:
	ai = 0
	l = ai
	n = ai
	o = ai
	J = ai
	p = qR
	K = ai
	L = d
	N = ai
	O = ai
	P = 595
	q = ai
	r = ai
	s = ai
	goto d
di:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if gb < ga {
		qR = ga
		goto bb
	}
	gc = gb
	goto dj
c:
	as = 0
	l = as
	n = as
	o = as
	J = as
	p = G
	K = as
	L = d
	N = H
	O = as
	P = I
	q = as
	r = as
	s = as
	goto d
K:
	qK = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	eb = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qK))) = cW
	if eb == 0 {
		goto L
	}
	qL = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < qL {
		goto L
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = qM
	if qM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
L:
	if ab == 0 {
		goto M
	}
	qN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qN {
		goto M
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qO
	if qO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
M:
	cT = 0
	if ac == cT {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qP {
		G = cT
		H = b2
		I = b3
		goto c
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qQ
	if qQ != 0 {
		G = cT
		H = b2
		I = b3
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	G = cT
	H = b2
	I = b3
	goto c
N:
	qJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = qJ
	b2 = qJ
	b3 = 603
	goto K
bm:
	G = 0
	H = C
	I = qI
	goto c
I:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[17])))
	eQ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[24])))
	tE = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, tD, eQ, tE)
	a = m.M
	if cm == jW {
		goto dN
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cm
	aA = cm
dP:
	tI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	tJ = m.G27
	if tI == tJ {
		goto dQ
	}
	cn = aA
	bO = 0
	j5 = b + 64 | 4
	j6 = -2147483645
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	j7 = 0
	c = Fn5779(m, cn, j5, j6, j7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if bO == j7 {
		goto O
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j8 {
		goto O
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = j9
	if j9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kb {
		goto br
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kc
	if kc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto dS
	}
	G = ka
	H = e
	I = 621
	goto c
dm:
	gi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gi {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = gi + 1
dT:
	em = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < gj {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = gj + 1
dU:
	rH = m.Env.PyException_GetTraceback(m, aR)
	a = m.M
	cW = aR
	ab = em
	ac = rH
	goto dn
a:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c0 == 0 {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hj {
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hl
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c1 == hl {
		goto Q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hm {
		goto Q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hn
	if hn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
Q:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ho
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c2 == ho {
		goto R
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hp {
		goto R
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hq
	if hq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
R:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hr
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if c3 == hr {
		goto S
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hs {
		goto S
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ht
	if ht != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
S:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	sf = m.G11
	if hv == hu {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(sf)))
	if aS == aw {
		goto T
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(sg)+84))
	if hw&67108864 == 0 {
		goto dV
	}
	sh = Fn5955(m, aS, aw)
	a = m.M
	c4 = sh
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	if c4 != 0 {
		goto bt
	}
	b2 = 0
	b3 = 603
	goto K
do:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto bu
	}
	rK = m.G13
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = m.Env.PyErr_GivenExceptionMatches(m, gn, rL)
	a = m.M
	if rM != 0 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto a
bu:
	eo = Fn5791(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eo
	if eo == 0 {
		goto a
	}
	au = eo
	goto dq
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dr:
	cX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gp {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gp + 1
dX:
	gq = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gq {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gq + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	gr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gr {
		goto bv
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gs
	if gs != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bv:
	gt = cY
	bG = cX
	gu = b + 64
	gv = 2
	goto ds
bw:
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	bI = g4
	cb = g5
	goto k
dy:
	g1 = gP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g1
	g2 = b + 172
	if g1 != 0 {
		bI = ca
		cb = g2
		goto k
	}
	g3 = h
	g4 = ca
	g5 = g2
	goto bw
dv:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	if B == 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gQ {
		goto bx
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gR
	if gR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bx:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	r0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	et = *(*int32)(unsafe.Add(a, uint32(r0)+112))
	bH = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
	if bH == es {
		gT = es
		goto dZ
	}
	gS = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gS
	if gS != 0 {
		goto d0
	}
	gT = 1
dZ:
	gU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gU {
		goto by
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gV
	if gV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	r1 = Fn5909(m)
	a = m.M
	if r1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	gW = m.G1
	if bH != 0 {
		goto d1
	}
	gX = 27185
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	r2 = m.G17
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_Format(m, r3, gW+52540, b+48)
	a = m.M
	goto a
d3:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	gN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gN {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = gN + 1
d4:
	er = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = er
	gO = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < gO {
		ca = b9
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = gO + 1
	ca = b9
	goto bh
bg:
	if b8 < 3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	rT = m.G1
	rU = m.G17
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, rT+122329, b+16)
	a = m.M
	goto a
du:
	gK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gK == 2 {
		goto d3
	}
	b8 = gK
	goto bg
d5:
	if b8 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	gL = m.G1
	if b8 == 1 {
		goto d6
	}
	gM = 27185
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gL + gM
	rX = m.G17
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, gL+52540, b+32)
	a = m.M
	goto a
d6:
	gM = 122704
	goto d7
d0:
	r5 = m.T0[et].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	r6 = Fn5899(m, r5, 2)
	a = m.M
	if r6 < 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(B)))
	if gY <= 1073741823 {
		goto d8
	}
	bI = bH
	cb = b + 164
	goto k
d1:
	gX = 122704
	goto d2
d8:
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gZ
	g0 = b + 164
	if gZ == 0 {
		g3 = B
		g4 = bH
		g5 = g0
		goto bw
	}
	bI = bH
	cb = g0
	goto k
dz:
	sa = m.Env.PyObject_SetAttr(m, l0, g7, bI)
	a = m.M
	g9 = sa
	goto dA
dB:
	se = m.Env.PyObject_SetAttr(m, l0, hd, cc)
	a = m.M
	hf = se
	goto dC
bt:
	hB = m.G1
	Fn5788(m, hB+16550, 603, hB+2753)
	a = m.M
	Fn5920(m, b6, b+172, b+160, b+168)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hC {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC + 1
d9:
	hD = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[17])))
	ey = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[25])))
	sq = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, sp, ey, sq)
	a = m.M
	if cd == 0 {
		goto ea
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		aj = cd
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hE + 1
	aj = cd
bz:
	su = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[26])))
	sv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if hI == 0 {
		goto eb
	}
	sw = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, aj, hH)
	a = m.M
	ak = sw
ec:
	hJ = 610
	if ak != 0 {
		goto ed
	}
	hK = 0
	iX = aj
	iY = hJ
	iZ = hK
	i0 = hK
ee:
	i1 = 0
	aV = iX
	aW = i1
	dj = i1
	cj = iY
	aX = iZ
	aY = i0
U:
	ck = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	if aW == aZ {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
V:
	if aV == 0 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	if aY == 0 {
		goto X
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < i6 {
		goto X
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = i7
	if i7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	if aX == 0 {
		goto Y
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i8 {
		goto Y
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i9
	if i9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dk == 0 {
		goto Z
	}
	ja = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ja {
		goto Z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jb
	if jb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Z:
	jc = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	al = *(*int32)(unsafe.Add(a, uint32(jc)))
	tb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(jc))) = tb
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if al == eK {
		goto ef
	}
	tc = m.G5
	if al != tc {
		goto eg
	}
ef:
	if al == 0 {
		goto aa
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aa
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	jh = 0
	eN = eK
	bK = jh
	bL = jh
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	Fn5920(m, ck, b+136, b+132, b+128)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	ji = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ji {
		goto bA
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jj
	if jj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bA:
	jk = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = eN
	if dl == 0 {
		goto ab
	}
	jl = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < jl {
		goto ab
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = jm
	if jm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ab:
	if bK == 0 {
		goto ac
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jn {
		goto ac
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jo
	if jo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if bL == 0 {
		goto ad
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jp {
		goto ad
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jq
	if jq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if dn == 0 {
		goto bB
	}
	td = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	if td == bM {
		goto bB
	}
	te = m.Env.PyException_SetTraceback(m, dn, bM)
	a = m.M
bB:
	do = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	*(*int32)(unsafe.Add(a, uint32(ck)+88)) = dn
	if do == 0 {
		goto ae
	}
	jr = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jr {
		goto ae
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = js
	if js != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ae:
	if dm == 0 {
		goto af
	}
	jt = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jt {
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ju
	if ju != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
af:
	if bM == 0 {
		goto ag
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jv {
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jw
	if jw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ag:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	b2 = dj
	b3 = cj
	goto K
T:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	goto bt
dV:
	si = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+84))
	if -1 < sj {
		goto m
	}
	if -1 < hw {
		goto m
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if sk&1073741824 == 0 {
		goto m
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if sl&64 == 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aS)+172))
	if ev == 0 {
		goto ei
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if hx < 1 {
		goto N
	}
	ew = ev + 16
	hy = hx
ej:
	sm = *(*int32)(unsafe.Add(a, uint32(ew)))
	if sm == aw {
		goto T
	}
	hz = hy + -1
	if hz == 0 {
		goto N
	}
	ew = ew + 4
	hy = hz
	goto ej
ek:
	so = m.G15
	c4 = base.B2i32(aw == so)
	goto bs
m:
	sn = m.Env.PyErr_GivenExceptionMatches(m, aS, aw)
	a = m.M
	c4 = sn
	goto bs
ei:
	ex = aS
el:
	if ex == 0 {
		goto ek
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if hA == aw {
		goto T
	}
	ex = hA
	goto el
bC:
	iW = 0
	iX = iW
	iY = iU
	iZ = iV
	i0 = iW
	goto ee
bD:
	iU = 610
	iV = 0
	goto bC
ea:
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF == 0 {
		goto em
	}
	sr = m.G13
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, hF, ss)
	a = m.M
	if st == 0 {
		goto bD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	hG = Fn5791(m, ey)
	a = m.M
	if hG == 0 {
		goto bD
	}
	aj = hG
	goto bz
eb:
	sx = m.Env.PyObject_GetAttr(m, aj, hH)
	a = m.M
	ak = sx
	goto ec
ed:
	hL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hL {
		goto bE
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hM
	if hM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bE:
	sy = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	sz = m.G27
	if sy == sz {
		goto en
	}
	ax = 0
	aT = ak
	c5 = -2147483647
	c6 = gg
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	hR = 0
	sA = Fn5779(m, aT, c6, c5, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sA
	if ax == hR {
		goto ai
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hS {
		goto ai
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hT
	if hT != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ai:
	hU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hU {
		goto bF
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hV
	if hV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bF:
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j != 0 {
		goto eo
	}
	iU = hJ
	iV = 0
	goto bC
en:
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = hN + 1
ep:
	hO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hO {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hO + 1
eq:
	ez = 2
	eA = b + 64
	hP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hP {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hQ
	if hQ != 0 {
		ax = cf
		aT = ce
		c5 = ez
		c6 = eA
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ax = cf
	aT = ce
	c5 = ez
	c6 = eA
	goto ah
eo:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hW
	hX = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[17])))
	eB = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[27])))
	sC = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, sB, eB, sC)
	a = m.M
	if cg == hW {
		goto er
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hY {
		T = cg
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hY + 1
	T = cg
bG:
	sG = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[28])))
	sH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if h2 == 0 {
		goto es
	}
	sI = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, j, h1)
	a = m.M
	bJ = sI
et:
	eC = 0
	eD = 611
	if bJ == eC {
		goto bH
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < h3 {
		goto bI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h4
	if h4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bI:
	sK = m.G5
	if bJ == sK {
		goto eu
	}
	sL = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[28])))
	sM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(sM)+72))
	if h6 == 0 {
		goto ev
	}
	sN = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, j, h5)
	a = m.M
	t = sN
ew:
	if t == 0 {
		goto bH
	}
	eE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	sP = m.G26
	if eE != sP {
		goto ex
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if h7 <= 1073741823 {
		goto ey
	}
	ae = t
aj:
	s2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	s3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ib = 2
	ic = s3 + ib
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	ie = id<<25>>31 + int32(uint32(id)>>(uint(ib)%32))&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ie
	c9 = Fn5890(m, b+144, 3, ic, ie)
	a = m.M
	if c9 == 0 {
		iT = ae
		goto bJ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ig {
		ay = c9
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ih
	if ih != 0 {
		ay = c9
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ay = c9
n:
	s4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	s5 = m.G27
	if s4 == s5 {
		goto ez
	}
	az = 0
	aU = T
	da = gg
	db = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	ip = 0
	s6 = Fn5779(m, aU, da, db, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s6
	if az == ip {
		goto al
	}
	iq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iq {
		goto al
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ir
	if ir != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
al:
	is = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < is {
		goto bK
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = it
	if it != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bK:
	iu = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iu {
		goto bL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iv
	if iv != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bL:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dc != 0 {
		goto eA
	}
	dh = eD
	di = 0
am:
	eJ = 0
	aV = eJ
	aW = eJ
	dj = j
	cj = dh
	aX = di
	aY = eJ
	goto U
bM:
	dh = 611
	di = 0
	goto am
er:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto eB
	}
	sD = m.G13
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, hZ, sE)
	a = m.M
	if sF == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	h0 = Fn5791(m, eB)
	a = m.M
	if h0 == 0 {
		goto bM
	}
	T = h0
	goto bG
es:
	sJ = m.Env.PyObject_GetAttr(m, j, h1)
	a = m.M
	bJ = sJ
	goto et
bJ:
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = iT
	aY = 0
	goto U
bH:
	iT = 0
	goto bJ
eu:
	ii = m.G5
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < ij {
		ay = ii
		goto n
	}
	ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(ik))) = ij + 1
	ay = ik
	goto n
ev:
	sO = m.Env.PyObject_GetAttr(m, j, h5)
	a = m.M
	t = sO
	goto ew
bN:
	if 1073741823 < eF {
		ae = c8
		goto aj
	}
	h9 = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h9
	if h9 != 0 {
		ae = c8
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ae = c8
	goto aj
ex:
	sQ = m.G24
	if eE != sQ {
		goto eC
	}
	sR = m.G24
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+44))
	sT = m.T0[sS].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	c7 = sT
bO:
	if c7 != 0 {
		goto eD
	}
	aV = eC
	aW = T
	dj = j
	cj = eD
	aX = 0
	aY = t
	goto U
ey:
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = h8
	c8 = t
	eF = h8
	goto bN
eC:
	sU = m.G25
	if eE == sU {
		sV = m.G25
		sW = *(*int32)(unsafe.Add(a, uint32(sV)+44))
		sX = m.T0[sW].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		c7 = sX
		goto bO
	}
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[30])))
	s0 = m.Env.PyObject_Format(m, t, sZ)
	a = m.M
	c7 = s0
	goto bO
eD:
	s1 = *(*int32)(unsafe.Add(a, uint32(t)))
	c8 = c7
	eF = s1
	goto bN
ez:
	ch = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(T)+12))
	il = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < il {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = il + 1
eE:
	im = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < im {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = im + 1
eF:
	eG = 3
	eH = b + 64
	in = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < in {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = io
	if io != 0 {
		az = ci
		aU = ch
		da = eH
		db = eG
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	az = ci
	aU = ch
	da = eH
	db = eG
	goto ak
eA:
	iw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iw {
		goto bP
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ix
	if ix != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	s7 = m.G22
	if l3 == s7 {
		goto bQ
	}
	s8 = m.G21
	if l3 == s8 {
		goto bQ
	}
	s9 = m.G5
	if l3 != s9 {
		goto eG
	}
bQ:
	ta = m.G22
	iA = base.B2i32(l3 == ta)
eH:
	if iA == 0 {
		goto eI
	}
	eI = 0
	Fn5821(m, j, eI, eI, ad)
	a = m.M
	dh = 613
	di = eI
	goto am
eG:
	iy = 0
	iz = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if iy <= iz {
		iA = iz
		goto eH
	}
	dh = 612
	di = iy
	goto am
eI:
	iB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iB {
		goto bR
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC
	if iC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bR:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dd == 0 {
		goto an
	}
	iD = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iD {
		goto an
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = iE
	if iE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
an:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == iF {
		goto ao
	}
	iG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < iG {
		goto ao
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = iH
	if iH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ao:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iI
	df = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if df == iI {
		goto ap
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iJ {
		goto ap
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iK
	if iK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ap:
	iL = *(*int32)(unsafe.Add(a, uint32(b6)+92))
	dg = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = cW
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iM
	if dg == iM {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aq:
	if ab == 0 {
		goto ar
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iP {
		goto ar
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iQ
	if iQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ar:
	if ac == 0 {
		C = j
		goto l
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iR {
		C = j
		goto l
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iS
	if iS != 0 {
		C = j
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	C = j
	goto l
eg:
	eL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jf {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jf + 1
eJ:
	cl = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if cl != 0 {
		goto eK
	}
	eM = 0
bS:
	eN = al
	bK = eL
	bL = eM
	goto eh
eK:
	jg = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jg {
		eM = cl
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jg + 1
	eM = cl
	goto bS
dD:
	jx = 0
	jy = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if jx <= jy {
		jz = jy
		goto dE
	}
	G = jx
	H = C
	I = 615
	goto c
bl:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[31])))
	if ts == 0 {
		e = C
		goto I
	}
	tt = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[19])))
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if jP == 0 {
		goto eL
	}
	tv = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l0, jO)
	a = m.M
	V = tv
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	eO = 619
	if V == 0 {
		qI = eO
		goto bm
	}
	tx = m.G22
	if V == tx {
		goto bT
	}
	ty = m.G21
	if V == ty {
		goto bT
	}
	tz = m.G5
	if V != tz {
		goto eN
	}
bT:
	tA = m.G22
	jS = base.B2i32(V == tA)
eO:
	jT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jT {
		goto bU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jU
	if jU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bU:
	jV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jV
	if jS != 0 {
		e = C
		goto I
	}
	tB = m.G55
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	eP = 0
	Fn5821(m, tC, eP, eP, eP)
	a = m.M
	G = jV
	H = C
	I = eO
	goto c
dF:
	tm = m.Env.PyObject_GetAttr(m, l0, jA)
	a = m.M
	U = tm
	goto dG
dH:
	jD = 0
	jE = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if jE < jD {
		G = jD
		H = C
		I = jC
		goto c
	}
	jF = jE
	goto dI
eL:
	tw = m.Env.PyObject_GetAttr(m, l0, jO)
	a = m.M
	V = tw
	goto eM
eN:
	jQ = 0
	jR = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if jR < jQ {
		G = jQ
		H = C
		I = eO
		goto c
	}
	jS = jR
	goto eO
dN:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto bV
	}
	tF = m.G13
	tG = *(*int32)(unsafe.Add(a, uint32(tF)))
	tH = m.Env.PyErr_GivenExceptionMatches(m, jZ, tG)
	a = m.M
	if tH != 0 {
		goto eP
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j0
	G = j0
	H = e
	I = 621
	goto c
bV:
	eR = Fn5791(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eR
	if eR != 0 {
		aA = eR
		goto dP
	}
	G = 0
	H = e
	I = 621
	goto c
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
dQ:
	dp = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = j1 + 1
eQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < j2 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = j2 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	j3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < j3 {
		goto bW
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = j4
	if j4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bW:
	cn = dq
	bO = dp
	j5 = b + 64
	j6 = 4
	goto dR
dS:
	dr = b + 68
	eS = b + 64 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	tK = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	eT = tK
eS:
	a0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if a0 == 0 {
		goto eT
	}
	tL = m.G5
	if a0 != tL {
		goto eU
	}
eT:
	kd = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if kd != 0 {
		eT = kd
		goto eS
	}
	eU = 0
	x = eU
	y = eU
	a1 = eU
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kg {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kg + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, tO, b+64, int32(-2147483646), int32(0))
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto bX
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bX:
	if aC == 0 {
		goto eX
	}
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kj
	if y == kj {
		goto as
	}
	kk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kk {
		goto as
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kl
	if kl != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	if a1 == 0 {
		goto at
	}
	km = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < km {
		goto at
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kn
	if kn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
at:
	if x == 0 {
		goto au
	}
	ko = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ko {
		goto au
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kp
	if kp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l1
	kq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kq {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kq + 1
eY:
	tP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[33])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if ks == 0 {
		goto eZ
	}
	tR = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, l0, kr)
	a = m.M
	a2 = tR
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a2
	kB = 0
	if a2 == kB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	tY = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	if aE == 0 {
		goto bY
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kC {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = kC + 1
e1:
	tZ = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[35])))
	z = m.Env.PyObject_VectorcallMethod(m, t0, b+64, int32(-2147483647), aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = z
	kD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kD {
		goto bZ
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kE
	if kE != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kF {
		goto b0
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kG
	if kG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kH {
		goto b1
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kI
	if kI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if z != 0 {
		goto e2
	}
bY:
	a3 = 0
	l = a3
	n = a3
	o = a3
	J = aC
	p = kB
	K = c
	L = d
	N = e
	O = a3
	P = 635
	q = a3
	r = a3
	s = a3
	goto d
eU:
	ke = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ke {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ke + 1
e3:
	eV = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kf {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = kf + 1
e4:
	tM = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	x = tM
	y = eV
	a1 = a0
	goto eV
av:
	qA = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(qA)))
	*(*int32)(unsafe.Add(a, uint32(qA))) = a1
	if ea == 0 {
		goto aw
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < qB {
		goto aw
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = qC
	if qC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aw:
	if y == 0 {
		goto ax
	}
	qD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < qD {
		goto ax
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = qE
	if qE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	qF = 0
	if x == qF {
		goto ay
	}
	qG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qG {
		goto ay
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qH
	if qH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ay:
	aP = 0
	l = aP
	n = aP
	o = aP
	J = aP
	p = qF
	K = c
	L = d
	N = e
	O = aP
	P = fS
	q = aP
	r = aP
	s = aP
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(qy))) = 0
	fS = qz
	goto av
az:
	if f == g {
		dQ = 1
		goto aA
	}
	wg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+84))
	if -1 < wh {
		goto aB
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if wi&64 == 0 {
		goto aB
	}
	wj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oM = *(*int32)(unsafe.Add(a, uint32(wj)+84))
	if -1 < oM {
		goto b3
	}
	wk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if wk&64 == 0 {
		goto b3
	}
	oN = 1
	if f == g {
		cL = oN
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if ft == 0 {
		goto e5
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if 1 <= oO {
		goto e6
	}
	oS = 0
e7:
	dQ = oS
aA:
	o0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o0 {
		goto b4
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o1
	if o1 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b4:
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o2
	if aD == o2 {
		goto b5
	}
	wt = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if wt == am {
		goto b5
	}
	wu = m.Env.PyException_SetTraceback(m, aD, am)
	a = m.M
b5:
	dR = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = aD
	if dR == 0 {
		goto aC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o3 {
		goto aC
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = o4
	if o4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aC:
	if f == 0 {
		goto aD
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o5 {
		goto aD
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o6
	if o6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	if am == 0 {
		goto aE
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < o7 {
		goto aE
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = o8
	if o8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fE
	if dQ != 0 {
		goto e8
	}
	fS = 628
	goto av
eZ:
	tX = m.Env.PyObject_GetAttr(m, l0, kr)
	a = m.M
	a2 = tX
	goto e0
eX:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ds == 0 {
		goto aF
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kt {
		goto aF
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ku
	if ku != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aF:
	aD = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	if aD != 0 {
		goto e9
	}
	kv = 0
	f = kv
	am = kv
aG:
	ky = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[17])))
	eX = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[25])))
	tT = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, tS, eX, tT)
	a = m.M
	if co == 0 {
		goto fa
	}
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kz {
		g = co
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = kz + 1
	g = co
	goto az
e9:
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bP
	kw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kw {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kw + 1
fb:
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	if bQ == 0 {
		f = bP
		am = 0
		goto aG
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kx {
		f = bP
		am = bQ
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kx + 1
	f = bP
	am = bQ
	goto aG
fa:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto b6
	}
	tU = m.G13
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_GivenExceptionMatches(m, kA, tV)
	a = m.M
	if tW != 0 {
		goto fc
	}
	qy = b + 164
	qz = 629
	goto b2
b6:
	eY = Fn5791(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eY
	if eY != 0 {
		g = eY
		goto az
	}
	fS = 629
	goto av
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	t1 = *(*int32)(unsafe.Add(a, uint32(a4)+92))
	eZ = t1
fd:
	a5 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if a5 == 0 {
		goto fe
	}
	t2 = m.G5
	if a5 != t2 {
		goto ff
	}
fe:
	kJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	if kJ != 0 {
		eZ = kJ
		goto fd
	}
	e0 = 0
	a6 = e0
	a7 = e0
	a8 = e0
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kM {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kM + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, t5, b+64, int32(-2147483646), int32(0))
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kN {
		goto b7
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kO
	if kO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b7:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kP
	if D == kP {
		goto fi
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kQ {
		goto b8
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kR
	if kR != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b8:
	if a6 == 0 {
		goto aH
	}
	kS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kS {
		goto aH
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kT
	if kT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aH:
	if a7 == 0 {
		goto aI
	}
	kU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kU {
		goto aI
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kV
	if kV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aI:
	if a8 == 0 {
		goto aJ
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kW {
		goto aJ
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kX
	if kX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aJ:
	aF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	e2 = 0
	if aF != 0 {
		goto fj
	}
	by = e2
	bz = e2
g:
	Fn5764(m, by)
	a = m.M
	Fn5764(m, bz)
	a = m.M
	u = e2
	v = 645
b:
	dM = u
	dN = v
	dO = 0
aK:
	ow = dM
	ox = dN
	oy = dO
	oz = 0
fk:
	oA = 0
	oB = ow
	oC = ox
	oD = oy
	oE = oz
fl:
	oF = 0
	oG = oA
	oH = oB
	oI = oC
	oJ = oD
	oK = oE
fm:
	oL = 0
	l = oF
	n = oG
	o = oL
	J = D
	p = oH
	K = c
	L = d
	N = e
	O = z
	P = oI
	q = oJ
	r = oK
	s = oL
	goto d
ff:
	kK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = kK + 1
fn:
	e1 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kL {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kL + 1
fo:
	t3 = m.Env.PyException_GetTraceback(m, a5)
	a = m.M
	a6 = e1
	a7 = a5
	a8 = t3
	goto fg
o:
	Fn5956(m, a4, a6, a7, a8)
	a = m.M
	bx = 0
	l = bx
	n = bx
	o = bx
	J = aC
	p = bx
	K = c
	L = d
	N = e
	O = z
	P = dL
	q = bx
	r = bx
	s = bx
	goto d
fj:
	lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lk
	ue = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[37])))
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = *(*int32)(unsafe.Add(a, uint32(uf)+72))
	if lm == lk {
		goto fp
	}
	ug = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, l0, ll)
	a = m.M
	an = ug
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = an
	ln = 0
	if an != 0 {
		goto fr
	}
	by = 0
	bz = ln
	goto g
fi:
	a9 = 0
	Fn5764(m, a9)
	a = m.M
	Fn5764(m, a9)
	a = m.M
	Fn5764(m, a9)
	a = m.M
	Fn5764(m, a9)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	*(*int32)(unsafe.Add(a, uint32(a4)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cp
	if cp != 0 {
		goto fs
	}
	kY = 0
	cq = kY
	dt = kY
aL:
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[38])))
	bT = Fn5778(m, t7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if bT != 0 {
		goto ft
	}
	dL = 639
	goto o
fs:
	bR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	kZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kZ {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kZ + 1
fu:
	bS = *(*int32)(unsafe.Add(a, uint32(cp)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bS
	if bS == 0 {
		cq = bR
		dt = 0
		goto aL
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k0 {
		cq = bR
		dt = bS
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k0 + 1
	cq = bR
	dt = bS
	goto aL
ft:
	k1 = Fn5810(m, cq, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < k2 {
		goto b9
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = k3
	if k3 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b9:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = du
	Fn5811(m, a4, cq, cp, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = du
	if k1 == 0 {
		dL = 638
		goto o
	}
	e3 = m.G1
	Fn5788(m, e3+16550, 638, e3+2753)
	a = m.M
	Fn5920(m, a4, b+160, b+164, b+168)
	a = m.M
	k4 = 640
	t8 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[27])))
	aG = Fn5778(m, t8)
	a = m.M
	if aG == 0 {
		dL = k4
		goto o
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ua = m.G27
	if t9 == ua {
		goto fv
	}
	dv = -2147483647
	ba = aG
	ct = 0
	dw = dr
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = Fn5779(m, ba, dw, dv, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	Fn5764(m, ct)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k9 {
		goto ca
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = la
	if la != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ca:
	if cu == 0 {
		dL = k4
		goto o
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lb {
		goto cb
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lc
	if lc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ub = m.G21
	ld = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < ld {
		goto fw
	}
	uc = m.G21
	*(*int32)(unsafe.Add(a, uint32(uc))) = ld + 1
fw:
	Fn5764(m, 0)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	le = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < le {
		goto cc
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lf
	if lf != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lg = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lg {
		goto cd
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = lh
	if lh != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	li = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < li {
		goto ce
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = lj
	if lj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn5956(m, a4, a6, a7, a8)
	a = m.M
	ud = m.G21
	W = aC
	aQ = ud
	X = c
	Y = d
	Z = e
	aa = z
	goto e
fv:
	cr = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = k5 + 1
fx:
	k6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k6 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k6 + 1
fy:
	e4 = 2
	e5 = b + 64
	k7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k7 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k8
	if k8 != 0 {
		dv = e4
		ba = cr
		ct = cs
		dw = e5
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dv = e4
	ba = cr
	ct = cs
	dw = e5
	goto aM
fp:
	uh = m.Env.PyObject_GetAttr(m, l0, ll)
	a = m.M
	an = uh
	goto fq
fr:
	ui = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[39])))
	uj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(uj)+72))
	if lp == 0 {
		goto fz
	}
	uk = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, an, lo)
	a = m.M
	aH = uk
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	lq = 0
	if aH == lq {
		by = lq
		bz = ln
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lr {
		goto cf
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ls
	if ls != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cf:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e9
	um = m.G5
	if aH != um {
		goto fB
	}
	lt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = lt + 19817
	un = m.G4
	uo = *(*int32)(unsafe.Add(a, uint32(un)))
	up = m.Env.PyErr_Format(m, uo, lt+122409, b)
	a = m.M
	by = 0
	bz = e9
	goto g
fz:
	ul = m.Env.PyObject_GetAttr(m, an, lo)
	a = m.M
	aH = ul
	goto fA
fB:
	fa = 0
	uq = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[40])))
	bb = Fn5905(m, aH, fa, ur, b+112, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	if bb == fa {
		by = fa
		bz = e9
		goto g
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lu {
		goto cg
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lv
	if lv != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cg:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	Fn5764(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	us = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bc = cv
	bd = cv
fC:
	uu = Fn5906(m, bb, ut, b+140, b+160, b+172, us)
	a = m.M
	switch uu + 1 {
	case 0:
		by = bc
		bz = bd
		goto g
	case 1:
		goto fD
	default:
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bc == 0 {
		goto aN
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lw {
		goto aN
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lx
	if lx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ly
	cw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bd == ly {
		goto aO
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lz {
		goto aO
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lA
	if lA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aO:
	uv = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[41])))
	uw = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(uw)+72))
	if lC == 0 {
		goto fE
	}
	ux = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, cw, lB)
	a = m.M
	be = ux
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	if be == 0 {
		goto ch
	}
	uz = m.Env.PyDict_SetItem(m, aF, fb, be)
	a = m.M
	if uz != 0 {
		goto ch
	}
	lD = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lD {
		goto ci
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lE
	if lE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bc = fb
	bd = cw
	goto fC
ch:
	by = fb
	bz = cw
	goto g
fD:
	lF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lF {
		goto cj
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lG
	if lG != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cj:
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lH
	Fn5764(m, bc)
	a = m.M
	Fn5764(m, bd)
	a = m.M
	uA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[42])))
	uB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(uB)+76))
	if lJ == lH {
		goto fG
	}
	uC = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, lI, aF)
	a = m.M
	lK = uC
fH:
	lL = 0
	if lL <= lK {
		goto fI
	}
	u = lL
	v = 645
	goto b
fE:
	uy = m.Env.PyObject_GetAttr(m, cw, lB)
	a = m.M
	be = uy
	goto fF
fG:
	uD = m.Env.PyObject_SetAttr(m, l0, lI, aF)
	a = m.M
	lK = uD
	goto fH
fI:
	lM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lM {
		goto ck
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lN
	if lN != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ck:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[43])))
	ao = Fn5778(m, uF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ao
	lO = 647
	if ao == dx {
		u = dx
		v = lO
		goto b
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	uH = m.G27
	if uG == uH {
		goto fJ
	}
	cy = 0
	bf = ao
	dy = -2147483647
	dz = dr
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cy
	lT = 0
	cz = Fn5779(m, bf, dz, dy, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cz
	Fn5764(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cl:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	if cz == fe {
		u = fe
		v = lO
		goto b
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cm:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lY
	uI = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[44])))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(uJ)+76))
	if l7 == lY {
		goto fK
	}
	uK = m.T0[l7].(func(*base.Module, int32, int32, int32) int32)(m, l0, lZ, D)
	a = m.M
	l8 = uK
fL:
	l9 = 0
	if l9 <= l8 {
		goto fM
	}
	u = l9
	v = 649
	goto b
fJ:
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lP {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = lP + 1
fN:
	lQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lQ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = lQ + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	fc = 2
	fd = b + 64
	lR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < lR {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = lS
	if lS != 0 {
		cy = cx
		bf = bU
		dy = fc
		dz = fd
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	cy = cx
	bf = bU
	dy = fc
	dz = fd
	goto aP
fK:
	uL = m.Env.PyObject_SetAttr(m, l0, lZ, D)
	a = m.M
	l8 = uL
	goto fL
fM:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[45])))
	ap = Fn5778(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	ff = 651
	if ap == 0 {
		dM = 0
		dN = ff
		dO = cA
		goto aK
	}
	uO = m.G5
	uP = m.G21
	uQ = m.G22
	ma = base.B2i32(l5 == uQ) | (base.B2i32(l5 == uP) | base.B2i32(l5 == uO))
	if ma != 1 {
		goto fP
	}
	uR = m.G22
	md = base.B2i32(l5 == uR)
fQ:
	if md == 0 {
		goto fR
	}
	me = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < me {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = me + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l5
	aI = l5
p:
	uW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[46])))
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if mi == 0 {
		goto fT
	}
	uY = m.T0[mi].(func(*base.Module, int32, int32) int32)(m, l0, mh)
	a = m.M
	af = uY
fU:
	if af != 0 {
		goto fV
	}
	dM = 0
	dN = 655
	dO = cA
	goto aK
fP:
	mb = 0
	mc = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mb <= mc {
		md = mc
		goto fQ
	}
	u = mb
	v = 654
	goto b
fR:
	uS = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[47])))
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if mg == 0 {
		goto fW
	}
	uU = m.T0[mg].(func(*base.Module, int32, int32) int32)(m, l0, mf)
	a = m.M
	E = uU
fX:
	if E != 0 {
		goto fY
	}
	dM = 0
	dN = 654
	dO = cA
	goto aK
fW:
	uV = m.Env.PyObject_GetAttr(m, l0, mf)
	a = m.M
	E = uV
	goto fX
fY:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(cB < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	if cB == 1073741823 {
		aI = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		aI = E
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aI = E
	goto p
fT:
	uZ = m.Env.PyObject_GetAttr(m, l0, mh)
	a = m.M
	af = uZ
	goto fU
fV:
	if ma == 0 {
		goto fZ
	}
	u0 = m.G22
	ml = base.B2i32(l5 == u0)
f0:
	if ml == 0 {
		goto f1
	}
	mm = m.G1
	mn = mm + 952800
	mo = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[48])))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if mp < 1073741824 {
		mu = mo
		mv = mp
		mw = mn
		goto cn
	}
	fh = mn
co:
	u1 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[49])))
	bg = *(*int32)(unsafe.Add(a, uint32(fh)))
	u2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	my = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if my == 0 {
		goto f2
	}
	u3 = m.T0[my].(func(*base.Module, int32, int32) int32)(m, l1, mx)
	a = m.M
	aJ = u3
f3:
	if aJ != 0 {
		goto f4
	}
	dA = 0
	l = af
	n = dA
	o = dA
	J = D
	p = dA
	K = c
	L = d
	N = e
	O = z
	P = 658
	q = cA
	r = dA
	s = bg
	goto d
fZ:
	mj = 0
	mk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if mj <= mk {
		ml = mk
		goto f0
	}
	fg = 0
	oF = af
	oG = fg
	oH = mj
	oI = 656
	oJ = fg
	oK = fg
	goto fm
cn:
	*(*int32)(unsafe.Add(a, uint32(mu))) = mv + 1
	fh = mw
	goto co
f1:
	mq = m.G1
	mr = mq + 952072
	ms = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[50])))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < mt {
		fh = mr
		goto co
	}
	mu = ms
	mv = mt
	mw = mr
	goto cn
f2:
	u4 = m.Env.PyObject_GetAttr(m, l1, mx)
	a = m.M
	aJ = u4
	goto f3
f4:
	u5 = m.G5
	u6 = m.G21
	u7 = m.G22
	mz = base.B2i32(l6 == u7) | (base.B2i32(l6 == u6) | base.B2i32(l6 == u5))
	if mz != 1 {
		goto f5
	}
	u8 = m.G22
	mC = base.B2i32(l6 == u8)
f6:
	u9 = m.G22
	va = m.G21
	if mC != 0 {
		goto f7
	}
	aK = u9
f8:
	mD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mD {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = mD + 1
f9:
	vb = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	vc = m.G27
	if vb == vc {
		goto ga
	}
	fi = 0
	cC = ap
	mI = -2147483641
	mJ = eS
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fi
	vd = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[51])))
	if bh == 0 {
		m0 = af
		m1 = aK
		m2 = aJ
		m3 = bg
		goto gc
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mK {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = mK + 1
gd:
	mL = m.Env.PyObject_Vectorcall(m, cC, mJ, mI, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = mL
	Fn5764(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mM {
		goto cp
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mN
	if mN != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mO {
		goto cq
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mP
	if mP != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cq:
	mQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mQ {
		goto cr
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mR
	if mR != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cr:
	mS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mS {
		goto cs
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mT
	if mT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cs:
	mU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mU {
		goto ct
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mV
	if mV != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ct:
	mW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mW {
		goto cu
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mX
	if mX != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cu:
	mY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mY {
		goto cv
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mZ
	if mZ != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cv:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	if mL != 0 {
		goto ge
	}
	m0 = cD
	m1 = cD
	m2 = cD
	m3 = cD
gc:
	fj = 0
	l = m0
	n = m1
	o = m2
	J = D
	p = fj
	K = c
	L = d
	N = e
	O = z
	P = ff
	q = fj
	r = fj
	s = m3
	goto d
cw:
	u = ov
	v = 666
	goto b
gf:
	vT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	vU = m.G27
	if vT == vU {
		goto gg
	}
	cJ = 0
	bv = i
	dJ = -2147483646
	dK = dr
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cG
	bw = Fn5779(m, bv, dK, dJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bw
	Fn5764(m, cJ)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < n9 {
		goto cx
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oa
	if oa != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cx:
	ob = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ob {
		goto cy
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = oc
	if oc != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cy:
	if bw != 0 {
		goto gh
	}
	u = 0
	v = 666
	goto b
f:
	n4 = 0
	l = bp
	n = n4
	o = bq
	J = D
	p = br
	K = c
	L = d
	N = e
	O = z
	P = bs
	q = bt
	r = n4
	s = bu
	goto d
f5:
	mA = 0
	mB = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mA <= mB {
		mC = mB
		goto f6
	}
	bp = af
	bq = aJ
	br = mA
	bs = 659
	bt = 0
	bu = bg
	goto f
f7:
	aK = va
	goto f8
ga:
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mE {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = mE + 1
gi:
	mF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < mF {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = mF + 1
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	mG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mG {
		goto cz
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = mH
	if mH != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cz:
	fi = dB
	cC = dC
	mI = 8
	mJ = b + 64
	goto gb
ge:
	ve = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[53])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(vf)+76))
	if m5 == 0 {
		goto gk
	}
	vg = m.T0[m5].(func(*base.Module, int32, int32, int32) int32)(m, l0, m4, cE)
	a = m.M
	m6 = vg
gl:
	m7 = 0
	if m6 < m7 {
		u = m7
		v = ff
		goto b
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < m8 {
		goto cA
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = m9
	if m9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cA:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = 661
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[54])))
	aq = Fn5778(m, vj)
	a = m.M
	if aq == dD {
		u = dD
		v = dE
		goto b
	}
	if mz == 0 {
		goto gm
	}
	vk = m.G22
	nc = base.B2i32(l6 == vk)
gn:
	vl = m.G22
	vm = m.G21
	if nc != 0 {
		goto gp
	}
	aL = vl
gq:
	nd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nd {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nd + 1
gr:
	vn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	vo = m.G27
	if vn == vo {
		goto gs
	}
	ni = -2147483646
	fl = 0
	bV = aq
	nj = eS
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	vp = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[51])))
	if bi == 0 {
		ns = aL
		nt = bV
		goto gu
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nk {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = nk + 1
gv:
	bj = m.Env.PyObject_Vectorcall(m, bV, nj, ni, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	Fn5764(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nl {
		goto cB
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nm
	if nm != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cB:
	nn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nn {
		goto cC
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = no
	if no != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cC:
	np = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < np {
		goto cD
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = nq
	if nq != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cD:
	if bj != 0 {
		goto gw
	}
	nr = 0
	ns = nr
	nt = nr
gu:
	nu = 0
	oA = ns
	oB = nu
	oC = dE
	oD = nu
	oE = nt
	goto fl
gk:
	vh = m.Env.PyObject_SetAttr(m, l0, m4, cE)
	a = m.M
	m6 = vh
	goto gl
gm:
	na = 0
	nb = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if na <= nb {
		nc = nb
		goto gn
	}
	ow = na
	ox = dE
	oy = 0
	oz = aq
	goto fk
gp:
	aL = vm
	goto gq
gs:
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dF
	fk = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ne {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = ne + 1
gx:
	nf = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < nf {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = nf + 1
gy:
	ng = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ng {
		goto cE
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = nh
	if nh != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cE:
	ni = 3
	fl = dF
	bV = fk
	nj = b + 64
	goto gt
gw:
	vq = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[55])))
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(vr)+76))
	if nw == 0 {
		goto gz
	}
	vs = m.T0[nw].(func(*base.Module, int32, int32, int32) int32)(m, l0, nv, bj)
	a = m.M
	nx = vs
gA:
	ny = 0
	if nx < ny {
		u = ny
		v = dE
		goto b
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nz {
		goto cF
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nA
	if nA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cF:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fm
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[56])))
	i = Fn5778(m, vv)
	a = m.M
	if i == fm {
		ov = fm
		goto cw
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bk
	fn = 668
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[57])))
	A = Fn5778(m, vx)
	a = m.M
	if A != 0 {
		goto gB
	}
	cF = 0
	l = cF
	n = cF
	o = i
	J = D
	p = bk
	K = c
	L = d
	N = e
	O = z
	P = fn
	q = cF
	r = cF
	s = cF
	goto d
gz:
	vt = m.Env.PyObject_SetAttr(m, l0, nv, bj)
	a = m.M
	nx = vt
	goto gA
gB:
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[58])))
	ag = Fn5778(m, vz)
	a = m.M
	if ag == 0 {
		dG = 0
		l = dG
		n = dG
		o = i
		J = D
		p = bk
		K = c
		L = d
		N = e
		O = z
		P = 669
		q = dG
		r = dG
		s = A
		goto d
	}
	vA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[59])))
	vB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if nC == 0 {
		goto gC
	}
	vC = m.T0[nC].(func(*base.Module, int32, int32) int32)(m, l0, nB)
	a = m.M
	bl = vC
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bl
	if bl != 0 {
		goto gE
	}
	bp = ag
	bq = i
	br = bk
	bs = 670
	bt = 0
	bu = A
	goto f
gC:
	vD = m.Env.PyObject_GetAttr(m, l0, nB)
	a = m.M
	bl = vD
	goto gD
gE:
	vE = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[22])))
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(vF)+72))
	if nE == 0 {
		goto gF
	}
	vG = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, l0, nD)
	a = m.M
	bm = vG
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bm
	if bm != 0 {
		goto gH
	}
	bp = ag
	bq = i
	br = bk
	bs = 671
	bt = 0
	bu = A
	goto f
gF:
	vH = m.Env.PyObject_GetAttr(m, l0, nD)
	a = m.M
	bm = vH
	goto gG
gH:
	vI = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[60])))
	vJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(vJ)+72))
	if nG == 0 {
		goto gI
	}
	vK = m.T0[nG].(func(*base.Module, int32, int32) int32)(m, l1, nF)
	a = m.M
	aM = vK
gJ:
	if aM != 0 {
		goto gK
	}
	bp = ag
	bq = i
	br = bk
	bs = 672
	bt = 0
	bu = A
	goto f
gI:
	vL = m.Env.PyObject_GetAttr(m, l1, nF)
	a = m.M
	aM = vL
	goto gJ
gK:
	vM = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[61])))
	vN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(vN)+72))
	if nI == 0 {
		goto gL
	}
	vO = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, l1, nH)
	a = m.M
	bn = vO
gM:
	if bn != 0 {
		goto gN
	}
	bp = ag
	bq = i
	br = bk
	bs = 673
	bt = aM
	bu = A
	goto f
gL:
	vP = m.Env.PyObject_GetAttr(m, l1, nH)
	a = m.M
	bn = vP
	goto gM
gN:
	vQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	vR = m.G27
	if vQ == vR {
		goto gO
	}
	fp = 0
	bW = A
	nN = -2147483647
	nO = eS
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	vS = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[62])))
	if bo != 0 {
		goto gQ
	}
	bp = ag
	bq = i
	br = bn
	bs = fn
	bt = aM
	bu = bW
	goto f
gO:
	dH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dH
	fo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < nJ {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = nJ + 1
gR:
	nK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nK {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nK + 1
gS:
	nL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nL {
		goto cG
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nM
	if nM != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cG:
	fp = dH
	bW = fo
	nN = 2
	nO = b + 64
	goto gP
gQ:
	nP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nP {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = nP + 1
gT:
	cG = m.Env.PyObject_Vectorcall(m, bW, nO, nN, bo)
	a = m.M
	Fn5764(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nQ {
		goto cH
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nR
	if nR != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cH:
	nS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nS {
		goto cI
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nT
	if nT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nU {
		goto cJ
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nV
	if nV != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	nW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nW {
		goto cK
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nX
	if nX != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cK:
	nY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nY {
		goto cL
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nZ
	if nZ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cL:
	n0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < n0 {
		goto cM
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = n1
	if n1 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cM:
	n2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n2 {
		goto cN
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n3
	if n3 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cN:
	if cG != 0 {
		goto gf
	}
	dI = 0
	bp = dI
	bq = i
	br = dI
	bs = fn
	bt = dI
	bu = dI
	goto f
gg:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < n5 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = n5 + 1
gU:
	n6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < n6 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = n6 + 1
gV:
	fq = 3
	fr = b + 64
	n7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n7 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = n8
	if n8 != 0 {
		cJ = cI
		bv = cH
		dJ = fq
		dK = fr
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cJ = cI
	bv = cH
	dJ = fq
	dK = fr
	goto aQ
gh:
	vX = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[52])))
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(vY)+76))
	if oe == 0 {
		goto gW
	}
	vZ = m.T0[oe].(func(*base.Module, int32, int32, int32) int32)(m, l0, od, bw)
	a = m.M
	of = vZ
gX:
	og = 0
	if of < og {
		ov = og
		goto cw
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oh {
		goto cO
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = oi
	if oi != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cO:
	oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oj
	v1 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[63])))
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(v2)+76))
	if ol == oj {
		goto gY
	}
	v3 = m.G22
	v4 = m.T0[ol].(func(*base.Module, int32, int32, int32) int32)(m, l0, ok, v3)
	a = m.M
	om = v4
gZ:
	on = 0
	if on <= om {
		goto g0
	}
	u = on
	v = 677
	goto b
gW:
	v0 = m.Env.PyObject_SetAttr(m, l0, od, bw)
	a = m.M
	of = v0
	goto gX
gY:
	v5 = m.G22
	v6 = m.Env.PyObject_SetAttr(m, l0, ok, v5)
	a = m.M
	om = v6
	goto gZ
g0:
	v7 = m.G22
	if l4 == v7 {
		goto cP
	}
	v8 = m.G21
	if l4 == v8 {
		goto cP
	}
	v9 = m.G5
	if l4 != v9 {
		goto g1
	}
cP:
	wa = m.G22
	oq = base.B2i32(l4 == wa)
g2:
	if oq == 0 {
		goto cQ
	}
	or = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < or {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = or + 1
g3:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[64])))
	cK = m.Env.PyObject_VectorcallMethod(m, wc, b+64, int32(-2147483647), fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	Fn5764(m, l0)
	a = m.M
	if cK != 0 {
		goto g4
	}
	u = fs
	v = 680
	goto b
g1:
	oo = 0
	op = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if oo <= op {
		oq = op
		goto g2
	}
	u = oo
	v = 679
	goto b
cQ:
	wd = m.G22
	ou = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < ou {
		goto g5
	}
	we = m.G22
	*(*int32)(unsafe.Add(a, uint32(we))) = ou + 1
g5:
	Fn5764(m, 0)
	a = m.M
	wf = m.G22
	W = D
	aQ = wf
	X = c
	Y = d
	Z = e
	aa = z
	goto e
g4:
	os = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < os {
		goto cR
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ot
	if ot != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto cQ
aB:
	ws = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	dQ = ws
	goto aA
b3:
	if oM&67108864 == 0 {
		goto aB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= fx {
		goto g6
	}
	fD = 0
cS:
	dQ = fD
	goto aA
h:
	oS = cL
	goto e7
e5:
	fw = f
g7:
	if fw == 0 {
		goto g8
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fw)+128))
	if oR != g {
		fw = oR
		goto g7
	}
	cL = oN
	goto h
e6:
	fu = ft + 16
	fv = oO + -1
g9:
	oP = *(*int32)(unsafe.Add(a, uint32(fu)))
	oQ = base.B2i32(oP == g)
	if oP == g {
		cL = oQ
		goto h
	}
	if fv != 0 {
		fu = fu + 4
		fv = fv + -1
		goto g9
	}
	cL = oQ
	goto h
g8:
	wl = m.G15
	cL = base.B2i32(g == wl)
	goto h
g6:
	fy = g + 16
	oT = fx
ha:
	wm = *(*int32)(unsafe.Add(a, uint32(fy)))
	if f == wm {
		goto hb
	}
	oU = oT + -1
	if oU != 0 {
		fy = fy + 4
		oT = oU
		goto ha
	}
	fz = 0
hc:
	bX = *(*int32)(unsafe.Add(a, uint32(g+16+fz<<2)))
	wn = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+84))
	if -1 < wo {
		goto i
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+87)))
	if wp&64 == 0 {
		goto i
	}
	dP = 1
	if f == bX {
		cM = dP
		goto j
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if fA == 0 {
		goto hd
	}
	oV = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if oV < 1 {
		goto i
	}
	fB = fA + 16
	oW = oV
he:
	wq = *(*int32)(unsafe.Add(a, uint32(fB)))
	if wq == bX {
		cM = dP
		goto j
	}
	oX = oW + -1
	if oX == 0 {
		goto i
	}
	fB = fB + 4
	oW = oX
	goto he
hb:
	fD = 1
	goto cS
j:
	fD = cM
	goto cS
hf:
	cM = 0
	goto j
i:
	oZ = fz + 1
	if oZ != fx {
		fz = oZ
		goto hc
	}
	goto hf
hd:
	fC = f
hg:
	if fC == 0 {
		goto hh
	}
	oY = *(*int32)(unsafe.Add(a, uint32(fC)+128))
	if oY != bX {
		fC = oY
		goto hg
	}
	cM = dP
	goto j
hh:
	wr = m.G15
	if bX == wr {
		cM = dP
		goto j
	}
	goto i
e8:
	o9 = m.G1
	Fn5788(m, o9+16550, 628, o9+2753)
	a = m.M
	Fn5920(m, aB, b+160, b+172, b+168)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pa {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pa + 1
hi:
	wv = m.G22
	if l3 == wv {
		goto cT
	}
	ww = m.G21
	if l3 == ww {
		goto cT
	}
	wx = m.G5
	if l3 != wx {
		goto hj
	}
cT:
	wy = m.G22
	pd = base.B2i32(l3 == wy)
hk:
	if pd == 0 {
		goto hl
	}
	wz = m.Env.PyThreadState_Get(m)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5811(m, wz, wA, k, wB)
	a = m.M
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dS
	d2 = 631
	d3 = dS
aR:
	p4 = 0
	bB = p4
	bC = p4
	d4 = d2
	bD = d3
aS:
	cQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	if bC == bE {
		goto aT
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < p5 {
		goto aT
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = p6
	if p6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aT:
	if bB == 0 {
		goto aU
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p7 {
		goto aU
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p8
	if p8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aU:
	if bD == 0 {
		goto aV
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < p9 {
		goto aV
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qa
	if qa != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d5 == 0 {
		goto aW
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qb {
		goto aW
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qc
	if qc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aW:
	qd = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(qd)))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(qd))) = xe
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fO
	if ar == fO {
		goto hm
	}
	xf = m.G5
	if ar != xf {
		goto hn
	}
hm:
	if ar == 0 {
		goto aX
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qe {
		goto aX
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qf
	if qf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aX:
	qi = 0
	fR = fO
	bZ = qi
	b0 = qi
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn5920(m, cQ, b+116, b+120, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	qj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qj {
		goto cU
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qk
	if qk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
cU:
	ql = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	d6 = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(ql))) = fR
	if d6 == 0 {
		goto aY
	}
	qm = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qm {
		goto aY
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qn
	if qn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aY:
	if bZ == 0 {
		goto aZ
	}
	qo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < qo {
		goto aZ
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = qp
	if qp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	if b0 == 0 {
		goto a0
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qq {
		goto a0
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qr
	if qr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a0:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if d8 == 0 {
		goto cV
	}
	xg = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	if xg == b1 {
		goto cV
	}
	xh = m.Env.PyException_SetTraceback(m, d8, b1)
	a = m.M
cV:
	d9 = *(*int32)(unsafe.Add(a, uint32(cQ)+88))
	*(*int32)(unsafe.Add(a, uint32(cQ)+88)) = d8
	if d9 == 0 {
		goto a1
	}
	qs = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < qs {
		goto a1
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = qt
	if qt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
a1:
	if d7 == 0 {
		goto a2
	}
	qu = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < qu {
		goto a2
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = qv
	if qv != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
a2:
	if b1 == 0 {
		goto a3
	}
	qw = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qw {
		goto a3
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qx
	if qx != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS
	qy = b + 136
	qz = d4
	goto b2
hj:
	pb = 0
	pc = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if pb <= pc {
		pd = pc
		goto hk
	}
	d2 = 630
	d3 = pb
	goto aR
hl:
	pe = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[17])))
	fF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[27])))
	wD = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, wC, fF, wD)
	a = m.M
	if cN == 0 {
		goto hp
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pf {
		F = cN
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pf + 1
	F = cN
cW:
	wH = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[28])))
	wI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if pj == 0 {
		goto hq
	}
	wJ = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, k, pi)
	a = m.M
	bY = wJ
hr:
	fG = 0
	dT = 632
	if bY == fG {
		goto cX
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < pk {
		goto cY
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = pl
	if pl != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cY:
	wL = m.G5
	if bY == wL {
		goto hs
	}
	wM = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[28])))
	wN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(wN)+72))
	if pn == 0 {
		goto ht
	}
	wO = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, k, pm)
	a = m.M
	w = wO
hu:
	if w == 0 {
		goto cX
	}
	fH = *(*int32)(unsafe.Add(a, uint32(w)+4))
	wQ = m.G26
	if fH != wQ {
		goto hv
	}
	po = *(*int32)(unsafe.Add(a, uint32(w)))
	if po <= 1073741823 {
		goto hw
	}
	ah = w
a4:
	w3 = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ah
	w4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ps = 2
	pt = w4 + ps
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	dW = Fn5890(m, b+144, 3, pt, pu<<25>>31+int32(uint32(pu)>>(uint(ps)%32))&7)
	a = m.M
	if dW == 0 {
		bB = fG
		bC = F
		d4 = dT
		bD = ah
		goto aS
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < pv {
		aN = dW
		goto q
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = pw
	if pw != 0 {
		aN = dW
		goto q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aN = dW
q:
	w5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w6 = m.G27
	if w5 == w6 {
		goto hx
	}
	bA = F
	dX = dr
	aO = 0
	dY = -2147483646
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	pE = 0
	w7 = Fn5779(m, bA, dX, dY, pE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w7
	if aO == pE {
		goto a6
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < pF {
		goto a6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = pG
	if pG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a6:
	pH = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < pH {
		goto cZ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = pI
	if pI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cZ:
	pJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pJ {
		goto c0
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pK
	if pK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c0:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dZ != 0 {
		goto hy
	}
	d2 = dT
	d3 = 0
	goto aR
c1:
	d2 = 632
	d3 = 0
	goto aR
hp:
	pg = m.Env.PyErr_Occurred(m)
	a = m.M
	if pg == 0 {
		goto hz
	}
	wE = m.G13
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, pg, wF)
	a = m.M
	if wG == 0 {
		goto c1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hz:
	ph = Fn5791(m, fF)
	a = m.M
	if ph == 0 {
		goto c1
	}
	F = ph
	goto cW
hq:
	wK = m.Env.PyObject_GetAttr(m, k, pi)
	a = m.M
	bY = wK
	goto hr
cX:
	bB = fG
	bC = F
	d4 = dT
	bD = 0
	goto aS
hs:
	px = m.G5
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < py {
		aN = px
		goto q
	}
	pz = m.G5
	*(*int32)(unsafe.Add(a, uint32(pz))) = py + 1
	aN = pz
	goto q
ht:
	wP = m.Env.PyObject_GetAttr(m, k, pm)
	a = m.M
	w = wP
	goto hu
c2:
	if 1073741823 < fI {
		ah = dV
		goto a4
	}
	pq = fI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pq
	if pq != 0 {
		ah = dV
		goto a4
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ah = dV
	goto a4
hv:
	wR = m.G24
	if fH != wR {
		goto hA
	}
	wS = m.G24
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+44))
	wU = m.T0[wT].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	dU = wU
c3:
	if dU != 0 {
		goto hB
	}
	bB = w
	bC = F
	d4 = dT
	bD = 0
	goto aS
hw:
	pp = po + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = pp
	dV = w
	fI = pp
	goto c2
hA:
	wV = m.G25
	if fH == wV {
		wW = m.G25
		wX = *(*int32)(unsafe.Add(a, uint32(wW)+44))
		wY = m.T0[wX].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		dU = wY
		goto c3
	}
	wZ = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[30])))
	w1 = m.Env.PyObject_Format(m, w, w0)
	a = m.M
	dU = w1
	goto c3
hB:
	w2 = *(*int32)(unsafe.Add(a, uint32(w)))
	dV = dU
	fI = w2
	goto c2
hx:
	cO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pA {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = pA + 1
hC:
	pB = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pB {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pB + 1
hD:
	fJ = 3
	fK = b + 64
	pC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < pC {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = pD
	if pD != 0 {
		bA = cO
		dX = fK
		aO = cP
		dY = fJ
		goto a5
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bA = cO
	dX = fK
	aO = cP
	dY = fJ
	goto a5
hy:
	pL = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pL {
		goto c4
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pM
	if pM != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w8 = m.G21
	pN = *(*int32)(unsafe.Add(a, uint32(w8)))
	if 1073741823 < pN {
		goto hE
	}
	w9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(w9))) = pN + 1
hE:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pO = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < pO {
		goto c5
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = pP
	if pP != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < pQ {
		goto c6
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = pR
	if pR != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	pS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pS {
		goto c7
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pT
	if pT != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	pU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pU {
		goto c8
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pV
	if pV != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c8:
	pW = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = a1
	pX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pX
	if d0 == pX {
		goto a7
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < pY {
		goto a7
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = pZ
	if pZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
a7:
	if y == 0 {
		goto a8
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < p0 {
		goto a8
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = p1
	if p1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	d1 = 0
	xa = m.G21
	if x == 0 {
		W = 0
		aQ = xa
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(x)))
	xb = m.G21
	if !(p2 <= 1073741823) {
		W = 0
		aQ = xb
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = p3
	xc = m.G21
	if p3 != 0 {
		W = 0
		aQ = xc
		X = c
		Y = d
		Z = e
		aa = d1
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	xd = m.G21
	W = 0
	aQ = xd
	X = c
	Y = d
	Z = e
	aa = d1
	goto e
hn:
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < qg {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = qg + 1
hF:
	cR = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if cR != 0 {
		goto hG
	}
	fQ = 0
c9:
	fR = ar
	bZ = fP
	b0 = fQ
	goto ho
hG:
	qh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qh {
		fQ = cR
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = qh + 1
	fQ = cR
	goto c9
}
func Fn10254(m *base.Module, l0 int32) int32 {
	a := m.M
	var qo, b, qp, ge, qq, qr, qs, gf, gg, dU, ez, gh, gi, gj, gk, gl int32
	var gm, eA, qt, qu, qv, qw, eB, gn, eC, gp, qx, gq, eD, qy, gr, qz int32
	var gs, gt, gu, gv, gw, gx, gy, eE, ai, cQ, gz, gA, eF, qA, qB, cb int32
	var dV, bx, qC, qD, gB, gC, qE, gD, gE, eG, cR, qF, qG, eH, dW, eI int32
	var eJ, dX, dY, eK, eL, dZ, eM, qH, gF, gG, d0, qI, d1, gH, gI, qJ int32
	var gJ, gK, eN, d2, gL, qK, gM, gN, eO, eP, gO, gP, gQ, gR, gS, eQ int32
	var eR, qL, qM, qN, gT, d3, qO, gU, qP, gV, qQ, qR, gW, cS, gX, gY int32
	var gZ, g0, qS, qT, g1, qU, qV, eS, qW, g2, qX, qY, qZ, eT, q0, q1 int32
	var q2, q3, eU, q4, q5, g3, q6, q7, q8, q9, ra, rb, rc, rd, re, rf int32
	var rg, rh, ri, eV, cc, g4, g5, rj, rk, rl, g6, g7, d4, rm, rn, cd int32
	var g8, ro, rp, rq, g9, ha, hb, rr, d5, rs, by, hc, rt, hd, ce, he int32
	var ru, rv, rw, hf, hg, hh, hi, bd, rx, ry, rz, rA, cf, bz, rB, rC int32
	var rD, eW, hj, cg, rE, rF, rG, hk, hl, hm, hn, ho, eX, rH, rI, rJ int32
	var aJ, hp, hq, d6, hr, ch, hs, rK, rL, rM, ht, hu, ci, hv, rN, rO int32
	var rP, hw, hx, hy, hz, hA, rQ, hB, rR, bA, hC, rS, hD, cj, hE, rT int32
	var rU, rV, hF, hG, hH, hI, hJ, rW, hK, rX, bB, hL, rY, hM, ck, hN int32
	var rZ, r0, r1, hO, hP, hQ, hR, hS, r2, cl, r3, bC, hT, r4, hU, cm int32
	var hV, r5, r6, r7, hW, hX, hY, hZ, cT, r8, r9, sa, sb, sc, aa, d7 int32
	var h0, h1, h2, be, h3, cn, h4, sd, se, sf, h5, h6, co, h7, sg, sh int32
	var si, h8, h9, cp, ia, sj, sk, sl, ib, ic, cq, id, sm, sn, so, ie int32
	var ig, ih, ii, cU, sp, sq, sr, ss, st, ab, d8, ij, ik, il, bf, im int32
	var cr, in, su, sv, sw, io, ip, cs, iq, sx, sy, sz, ir, is, ct, it int32
	var sA, sB, sC, iu, iv, cu, iw, sD, sE, sF, ix, iy, iz, iA, sG, sH int32
	var ax, sI, sJ, iB, iC, iD, sK, eY, d9, iE, bg, eZ, iF, sL, sM, sN int32
	var iG, iH, sO, sP, as, sQ, sR, aK, cv, cV, sS, sT, bh, sU, sV, cw int32
	var ea, sW, cx, e0, iI, iJ, cy, e1, iK, iL, iM, iN, cz, e2, iO, iP int32
	var iQ, iR, cA, iS, iT, iU, iV, eb, iW, sX, sY, sZ, iX, iY, s0, s1 int32
	var ad, iZ, s2, s3, aj, s4, s5, bD, s6, s7, cB, e3, aL, e4, i0, i1 int32
	var i2, i3, s8, s9, bi, ec, e5, e6, ta, tb, cC, e7, tc, cD, i4, i5 int32
	var i6, cE, i7, i8, i9, ja, jb, cF, jc, jd, je, jf, jg, jh, ji, cG int32
	var jj, jk, jl, jm, ed, jn, td, te, tf, jo, jp, tg, th, e8, X, jq int32
	var ee, ak, e9, jr, js, aM, jt, ju, jv, ti, aQ, jw, jx, tj, tk, jy int32
	var jz, tl, tm, bE, tn, jA, jB, to, tp, tq, jC, jD, jE, jF, jG, jH int32
	var jI, jJ, tr, ts, cH, jK, jL, Y, jM, jN, jO, e, jP, jQ, jR, jS int32
	var f, jT, fa, jU, tt, tu, d, jV, tv, tw, jW, jX, fb, g, bj, jY int32
	var jZ, tx, ty, tz, tA, tB, tC, j0, tD, tE, j1, j2, j3, j4, bk, O int32
	var j5, j6, tF, tG, tH, j7, j8, tI, tJ, tK, j9, ka, tL, tM, tN, kb int32
	var kc, tO, tP, tQ, kd, ke, tR, tS, tT, kf, kg, tU, tV, tW, fc, cW int32
	var tX, tY, tZ, t0, ae, t1, t2, fd, t3, t4, kh, ki, t5, t6, kj, t7 int32
	var t8, cX, t9, ua, ub, kk, uc, ud, kl, km, kn, ko, W, kp, cI, kq int32
	var ue, uf, ug, kr, ks, uh, ui, uj, kt, ku, uk, ul, um, kv, kw, un int32
	var uo, up, kx, ky, uq, ur, us, kz, kA, ut, uu, uv, fe, cY, uw, ux int32
	var uy, uz, aN, uA, uB, ff, kB, cZ, uC, uD, uE, kC, uF, uG, kD, kE int32
	var kF, kG, kH, kI, uH, uI, cJ, Z, kJ, kK, kL, ef, i, kM, kN, kO int32
	var j, bF, bG, bH, kP, fg, uJ, uK, uL, c, uM, uN, kQ, kR, N, aO int32
	var kS, uO, uP, uQ, kT, uR, uS, uT, kU, uU, uV, uW, kV, uX, uY, uZ int32
	var kW, u0, u1, u2, kX, u3, u4, u5, kY, u6, u7, u8, kZ, u9, va, vb int32
	var k0, vc, vd, ve, vf, vg, vh, k1, vi, vj, k2, k3, k4, vk, vl, k5 int32
	var k6, k7, vm, vn, k8, k9, vo, vp, vq, la, vr, vs, vt, vu, lb, lc int32
	var vv, vw, vx, ld, vy, vz, vA, vB, le, lf, vC, vD, vE, lg, vF, vG int32
	var vH, vI, lh, li, vJ, vK, vL, lj, vM, vN, vO, vP, lk, ll, vQ, vR int32
	var vS, lm, vT, vU, vV, vW, ln, fh, vX, vY, bl, vZ, lo, v0, lp, v1 int32
	var v2, bm, lq, lr, v3, v4, v5, ls, v6, v7, lt, lu, lv, v8, v9, wa int32
	var lw, wb, wc, wd, we, lx, ly, wf, wg, wh, lz, wi, wj, wk, wl, lA int32
	var fi, eg, ay, lB, wm, wn, wo, lC, wp, wq, wr, c0, ws, wt, wu, wv int32
	var bn, ww, c1, bI, lD, lE, wx, wy, wz, lF, wA, wB, lG, lH, lI, cK int32
	var af, lJ, wC, wD, wE, lK, wF, wG, wH, lL, wI, wJ, wK, lM, wL, wM int32
	var wN, c2, wO, wP, wQ, wR, bo, wS, c3, bJ, lN, lO, wT, wU, wV, lP int32
	var wW, wX, lQ, lR, lS, c4, al, lT, wY, wZ, w0, lU, w1, w2, w3, lV int32
	var w4, w5, w6, c5, w7, w8, w9, xa, bp, xb, c6, bK, lW, lX, xc, xd int32
	var xe, lY, xf, xg, lZ, l1, l2, l3, xh, xi, bq, xj, xk, xl, xm, l4 int32
	var xn, xo, l5, l6, l7, l8, l9, ma, mb, mc, md, xp, xq, br, xr, me int32
	var mf, mg, mh, xs, xt, xu, mi, mj, mk, ml, mm, mn, mo, mp, c7, mq int32
	var fj, xv, mr, xw, x, xx, xy, ms, mt, mu, xz, xA, mv, fk, fl, aR int32
	var mw, mx, xB, xC, xD, fm, c8, xE, xF, xG, xH, aS, xI, c9, xJ, xK int32
	var xL, my, xM, xN, mz, mA, mB, mC, az, mD, fn, mE, xO, xP, xQ, mF int32
	var mG, xR, xS, xT, fo, da, xU, xV, xW, xX, aT, xY, db, xZ, x0, x1 int32
	var mH, x2, x3, mI, mJ, mK, mL, fp, aU, mM, mN, x4, x5, x6, fq, dc int32
	var x7, x8, x9, ya, aV, yb, dd, yc, yd, ye, mO, yf, yg, mP, mQ, mR int32
	var mS, mT, yh, yi, yj, bL, yk, mU, mV, yl, ym, yn, mW, mX, mY, mZ int32
	var m0, fr, yo, m1, yp, h, yq, yr, m2, m3, m4, ys, yt, m5, fs, ag int32
	var m6, de, m7, yu, yv, yw, m8, m9, yx, yy, yz, na, nb, yA, yB, yC int32
	var nc, nd, yD, yE, yF, ft, df, yG, yH, yI, yJ, aP, yK, yL, fu, ne int32
	var dg, yM, yN, yO, nf, yP, yQ, ng, nh, ni, nj, eh, aA, nk, nl, yR int32
	var yS, yT, nm, nn, yU, yV, yW, fv, dh, yX, yY, yZ, y0, aW, y1, di int32
	var y2, y3, y4, no, y5, y6, np, nq, nr, ns, aB, nt, fw, nu, y7, y8 int32
	var y9, nv, nw, za, zb, zc, fx, dj, zd, ze, zf, zg, aX, zh, dk, zi int32
	var zj, zk, nx, zl, zm, ny, nz, nA, nB, ei, aC, nC, nD, zn, zo, zp int32
	var nE, nF, zq, zr, zs, fy, dl, zt, zu, zv, zw, aY, zx, dm, zy, zz int32
	var zA, nG, zB, zC, nH, nI, nJ, nK, am, nL, ej, nM, zD, zE, zF, nN int32
	var nO, zG, zH, zI, nP, nQ, zJ, zK, zL, fz, dn, zM, zN, zO, zP, aZ int32
	var zQ, do, zR, zS, zT, nR, zU, zV, nS, nT, nU, nV, fA, a0, nW, nX int32
	var zW, zX, zY, fB, dp, zZ, z0, z1, z2, a1, z3, dq, z4, z5, z6, nY int32
	var z7, z8, nZ, n0, n1, n2, n3, z9, Aa, Ab, bM, Ac, n4, n5, Ad, Ae int32
	var Af, n6, n7, n8, n9, oa, fC, Ag, ob, Ah, y, Ai, Aj, oc, od, oe int32
	var Ak, Al, of, fD, a2, og, oh, oi, Am, An, Ao, fE, dr, Ap, Aq, Ar int32
	var As, a3, At, ds, Au, Av, Aw, oj, Ax, Ay, ok, ol, om, on, ek, aD int32
	var oo, op, Az, AA, AB, oq, or, AC, AD, AE, fF, dt, AF, AG, AH, AI int32
	var a4, AJ, du, AK, AL, AM, os, AN, AO, ot, ou, ov, ow, a5, ox, oy int32
	var oz, AP, AQ, AR, fG, dv, AS, AT, AU, AV, a6, AW, dw, AX, AY, AZ int32
	var oA, A0, A1, oB, oC, oD, oE, oF, A2, A3, oG, A4, bN, A5, oH, oI int32
	var A6, A7, A8, oJ, oK, oL, oM, ah, oN, cL, A9, Ba, Bb, Bc, fH, Bd int32
	var Be, Bf, Bg, ac, oO, oP, Bh, Bi, Bj, oQ, oR, Bk, Bl, Bm, oS, oT int32
	var Bn, Bo, Bp, oU, oV, Bq, Br, Bs, fI, dx, Bt, Bu, Bv, Bw, a7, Bx int32
	var oW, oX, oY, oZ, o0, o1, o2, o3, By, Bz, BA, o4, o5, aE, o6, o7 int32
	var BB, BC, BD, o8, o9, BE, BF, BG, pa, pb, BH, BI, BJ, pc, pd, BK int32
	var BL, BM, fJ, dy, BN, BO, BP, BQ, bs, BR, dz, pe, pf, BS, BT, BU int32
	var pg, ph, cM, pi, pj, BV, BW, BX, pk, pl, dA, fK, pm, el, em, en int32
	var eo, aF, aG, aH, aI, pn, cN, cO, bO, bP, bQ, bR, fL, at, au, av int32
	var aw, po, pp, pq, pr, ps, pt, pu, pv, an, ao, ap, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, fM, fN int32
	var fO, fP, fQ, pO, fR, fS, fT, fU, fV, fW, I, J, K, L, fX, P int32
	var Q, R, S, T, U, V, pP, bt, bu, bv, bw, fY, a8, a9, ba, bb int32
	var aq, ar, bS, bT, bU, bV, pQ, pR, pS, pT, pU, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, f7, dB, dC, dD, cP, A, z, B, C, D, E, F, G int32
	var H, pV, pW, f8, o, p, q, r, s, t, u, v, w, pX, pY, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, bW, bX, bY, bZ, b0, b1, b2, b3, pZ int32
	var p0, dM, dN, dO, dP, dQ, dR, dS, dT, ep, eq, er, es, et, eu, ev int32
	var ew, p1, p2, b4, b5, b6, b7, b8, b9, ca, p3, p4, p5, p6, p7, p8 int32
	var p9, qa, ex, qb, qc, qd, BY, BZ, B0, f9, ga, qe, qf, qg, qh, qi int32
	var l, k, n, B1, qj, B2, B3, gb, qk, ey, B4, ql, qm, B5, B6, B7 int32
	var B8, bc, B9, Ca, qn, gc, gd int32
	var Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qx, tn, t1, t2, uA, ww, wS, xb, xj, xr, xI, xY, yb, yk, yK, y1
	_, _, _, _, _, _, _, _, _, _, _ = zh, zx, zQ, z3, Ac, At, AJ, AW, A5, Bx, BR
	qo = m.G0
	b = qo - 256
	m.G0 = b
	qp = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[65])))
	if ge == 0 {
		goto b3
	}
	if ge != l0 {
		goto b4
	}
	gc = 0
	gd = b
aa:
	m.G0 = gd + 256
	return gc
b3:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gf {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gf + 1
b5:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[65]))) = l0
	dU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[66]))) = dU
	ez = 0
	if dU != 0 {
		goto b6
	}
	l = ez
	k = b
	n = 1
a:
	B1 = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[65])))
	if qj == 0 {
		goto b7
	}
	B2 = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[66])))
	if l^1|base.B2i32(B3 == 0) != 0 {
		ey = qj
		goto b8
	}
	gb = m.G1
	Fn10279(m, gb+21603, n, gb+1946)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[65])))
	if qk == 0 {
		bc = k
		goto l
	}
	ey = qk
b8:
	B4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[65]))) = 0
	ql = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ql {
		bc = k
		goto l
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = qm
	if qm != 0 {
		bc = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	bc = k
l:
	B9 = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[65])))
	if Ca != 0 {
		goto b9
	}
	qn = -1
ca:
	gc = qn
	gd = bc
	goto aa
b4:
	qq = m.G1
	qr = m.G6
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	m.Env.PyErr_SetString(m, qs, qq+117949)
	a = m.M
	gc = -1
	gd = b
	goto aa
b6:
	gh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gh + 1
cb:
	gi = m.G1
	gj = m.Env.PyImport_AddModuleRef(m, gi+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[67]))) = gj
	if gj == 0 {
		l = ez
		k = b
		n = 1
		goto a
	}
	gk = m.G1
	gl = m.Env.PyImport_AddModuleRef(m, gk+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[68]))) = gl
	if gl == 0 {
		l = ez
		k = b
		n = 1
		goto a
	}
	gm = 0
	eA = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[65])))
	qu = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[67])))
	qv = m.Env.PyObject_SetAttrString(m, qt, eA+93996, qu)
	a = m.M
	if !(gm <= qv) {
		l = gm
		k = b
		n = 1
		goto a
	}
	qw = m.G7
	eB = *(*int32)(unsafe.Add(a, uint32(qw)))
	if eB&-65536 == 51314688 {
		goto cc
	}
	gn = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(eB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(eB)>>(uint(gn)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eC + 21608
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eC + 53884
	gp = b + 48
	qx = m.Env.PyOS_snprintf(m, gp, int32(200), eC+71310, b+gn)
	a = m.M
	gq = 1
	eD = 0
	qy = m.Env.PyErr_WarnEx(m, eD, gp, gq)
	a = m.M
	if qy < eD {
		l = eD
		k = b
		n = gq
		goto a
	}
cc:
	gr = 0
	qz = m.G1
	gs = m.Env.PyTuple_New(m, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[69]))) = gs
	if gs == 0 {
		l = gr
		k = b
		n = 1
		goto a
	}
	gt = 0
	gu = m.G1
	gv = m.Env.PyBytes_FromStringAndSize(m, gu+122704, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[70]))) = gv
	if gv == 0 {
		l = gt
		k = b
		n = 1
		goto a
	}
	gw = 0
	gx = m.G1
	gy = m.Env.PyUnicode_FromStringAndSize(m, gx+122704, gw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[71]))) = gy
	if gy == 0 {
		l = gw
		k = b
		n = 1
		goto a
	}
	eE = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, eE, int32(5426))
	a = m.M
	if ai == eE {
		l = eE
		k = b
		n = 1
		goto a
	}
	cQ = ai + 16
	gz = 0
	gA = gz
	eF = gz
cd:
	qA = m.G1
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(qA+684400+eF))))
	cb = gA
	dV = qB | 65280
	bx = eF + 1
ce:
	if dV&1 == 0 {
		goto cf
	}
	qC = m.G1
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(qC+684400+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cQ+cb))) = uint8(qD)
	gB = 1
	dX = cb + gB
	dY = bx + gB
cg:
	if 5426 <= uint32(dX) {
		goto ch
	}
	if dV&512 == 0 {
		gA = dX
		eF = dY
		goto cd
	}
	cb = dX
	dV = int32(uint32(dV) >> 1)
	bx = dY
	goto ce
ch:
	if dY != 3838 {
		goto ci
	}
	eK = 0
	eL = eK
	dZ = eK
	eM = eK
cj:
	qH = m.G1
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(qH+683312+dZ))))
	gG = 0
	d0 = m.Env.PyUnicode_DecodeUTF8(m, cQ+eL, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d0
	if d0 == gG {
		d1 = d0
		goto ab
	}
	if uint32(eM) < 38 {
		d1 = d0
		goto ab
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d1 = qI
ab:
	if d1 != 0 {
		goto ck
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gH {
		goto ac
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gI
	if gI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ac:
	qi = 1
cl:
	l = 0
	k = b
	n = qi
	goto a
cf:
	gC = bx + 2
	qE = m.G1
	gD = qE + 684400 + bx
	gE = int32(*(*int8)(unsafe.Add(a, uint32(gD))))
	eG = gE & 255
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(gD+1))))
	if gE <= -1 {
		goto cm
	}
	eH = gC
	dW = cR
	eI = eG
ad:
	eJ = dW + 3
	if eJ == 0 {
		goto cn
	}
	base.MemoryCopy(m, cQ+cb, cQ+(cb-(eI+dW))+-3, eJ)
cn:
	dX = eJ + cb
	dY = eH
	goto cg
cm:
	if !(base.I32_extend8_s(cR) < 0) {
		eH = gC
		dW = cR & 31
		eI = cR<<2&384 + eG
		goto ad
	}
	qF = m.G1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(qF+684400+bx+2))))
	eH = bx + 3
	dW = qG
	eI = cR<<7&16256 + eG
	goto ad
ae:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = qg
	k = b
	n = qh
	goto a
ci:
	BY = m.G1
	BZ = m.G6
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	m.Env.PyErr_SetString(m, B0, BY+70322)
	a = m.M
	f9 = 1
	ga = 0
	qe = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < qe {
		l = ga
		k = b
		n = f9
		goto a
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = qf
	if qf != 0 {
		l = ga
		k = b
		n = f9
		goto a
	}
	qg = ga
	qh = f9
	goto ae
co:
	eN = gJ
	d2 = -88
cp:
	gL = m.G1
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(gL+684304+d2+88))))
	gM = qK & 511
	gN = m.Env.PyBytes_FromStringAndSize(m, cQ+eN, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL+999316+d2+1352))) = gN
	if gN != 0 {
		goto cq
	}
	eO = 1
	eP = 0
	gO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gO {
		l = eP
		k = b
		n = eO
		goto a
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gP
	if gP == 0 {
		qg = eP
		qh = eO
		goto ae
	}
	l = eP
	k = b
	n = eO
	goto a
ck:
	qJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(qJ+999316+dZ+276))) = d1
	gJ = eL + gF
	gK = eM + 1
	if gK != 247 {
		eL = gJ
		dZ = dZ + 4
		eM = gK
		goto cj
	}
	goto co
cr:
	gR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gR {
		goto af
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gS
	if gS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	eQ = 276
cs:
	eR = 1
	qL = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(qL+999316+eQ)))
	qN = m.Env.PyObject_Hash(m, qM)
	a = m.M
	if qN == -1 {
		qi = eR
		goto cl
	}
	gT = eQ + 4
	if gT != 1352 {
		eQ = gT
		goto cs
	}
	d3 = 0
	qO = m.G1
	gU = m.Env.PyLong_FromLong(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[72]))) = gU
	if gU == d3 {
		l = d3
		k = b
		n = eR
		goto a
	}
	qP = m.G1
	gV = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[73]))) = gV
	if gV == 0 {
		l = d3
		k = b
		n = eR
		goto a
	}
	qQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if qQ != 0 {
		goto f
	}
	qR = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = qR
	gW = 1
	cS = m.Env.PyTuple_Pack(m, gW, b)
	a = m.M
	if cS == 0 {
		goto ct
	}
	gX = m.G1
	gY = Fn10255(m, 0, gX+882736, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[74]))) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < gZ {
		g1 = gY
		goto cu
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = g0
	if g0 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cv:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[74])))
	g1 = qT
cu:
	if g1 != 0 {
		goto ag
	}
ct:
	qU = m.Env.PyErr_Occurred(m)
	a = m.M
	if qU == 0 {
		goto ag
	}
	l = gW
	k = b
	n = 1
	goto a
cq:
	gQ = d2 + 4
	if gQ != 0 {
		eN = eN + gM
		d2 = gQ
		goto cp
	}
	goto cr
f:
	qd = 1
	l = qd
	k = b
	n = qd
	goto a
ag:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV != 0 {
		goto f
	}
	eS = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[74])))
	g2 = Fn10255(m, qW, eS+882824, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[75]))) = g2
	if g2 != 0 {
		goto cw
	}
	qX = m.Env.PyErr_Occurred(m)
	a = m.M
	if qX != 0 {
		goto f
	}
cw:
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[76])))
	if qZ == 0 {
		goto cx
	}
	eT = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[65])))
	q1 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[77])))
	q2 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[78])))
	q3 = m.Env.PyObject_SetAttr(m, q0, q1, q2)
	a = m.M
	if q3 < 0 {
		goto f
	}
cx:
	eU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eU == 0 {
		goto f
	}
	q4 = m.G1
	q5 = m.Env.PyDict_GetItemString(m, eU, q4+21608)
	a = m.M
	if q5 != 0 {
		goto cy
	}
	g3 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[65])))
	q7 = m.Env.PyDict_SetItemString(m, eU, g3+21608, q6)
	a = m.M
	if q7 < 0 {
		goto f
	}
cy:
	q8 = Fn10256(m)
	a = m.M
	if q8 < 0 {
		goto f
	}
	q9 = Fn10257(m)
	a = m.M
	if q9 < 0 {
		goto f
	}
	ra = Fn10258(m)
	a = m.M
	if ra < 0 {
		goto f
	}
	rb = Fn10259(m)
	a = m.M
	if rb < 0 {
		goto f
	}
	rc = Fn10260(m)
	a = m.M
	if rc < 0 {
		goto f
	}
	rd = Fn10261(m)
	a = m.M
	if rd < 0 {
		goto f
	}
	re = Fn10262(m)
	a = m.M
	if re < 0 {
		goto f
	}
	rf = Fn10263(m)
	a = m.M
	if rf < 0 {
		goto f
	}
	rg = Fn10264(m)
	a = m.M
	if rg < 0 {
		goto f
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[79])))
	eV = 0
	cc = Fn10265(m, ri, eV, eV)
	a = m.M
	if cc == eV {
		goto f
	}
	g4 = 0
	g5 = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[66])))
	rk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[79])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, cc)
	a = m.M
	if g4 <= rl {
		goto cz
	}
	dB = 1
	dC = cc
	dD = g4
s:
	cP = 0
	A = dB
	z = dC
	B = cP
	C = cP
	D = cP
	E = dD
	F = cP
	G = cP
	H = cP
c:
	pV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pV {
		goto ah
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pW
	if pW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	f8 = 0
	if C == f8 {
		dE = A
		dF = B
		dG = D
		dH = E
		dI = F
		dJ = G
		dK = H
		dL = f8
		goto v
	}
	o = A
	p = B
	q = C
	r = D
	s = E
	t = F
	u = G
	v = H
	w = f8
b:
	pX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < pX {
		dE = o
		dF = p
		dG = r
		dH = s
		dI = t
		dJ = u
		dK = v
		dL = w
		goto v
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pY
	if pY != 0 {
		dE = o
		dF = p
		dG = r
		dH = s
		dI = t
		dJ = u
		dK = v
		dL = w
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	dE = o
	dF = p
	dG = r
	dH = s
	dI = t
	dJ = u
	dK = v
	dL = w
v:
	if dF == 0 {
		dM = b
		dN = dE
		dO = dG
		dP = dH
		dQ = dI
		dR = dJ
		dS = dK
		dT = dL
		goto w
	}
	bW = dE
	bX = dF
	bY = dG
	bZ = dH
	b0 = dI
	b1 = dJ
	b2 = dK
	b3 = dL
t:
	pZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pZ {
		dM = b
		dN = bW
		dO = bY
		dP = bZ
		dQ = b0
		dR = b1
		dS = b2
		dT = b3
		goto w
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = p0
	if p0 != 0 {
		dM = b
		dN = bW
		dO = bY
		dP = bZ
		dQ = b0
		dR = b1
		dS = b2
		dT = b3
		goto w
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	dM = b
	dN = bW
	dO = bY
	dP = bZ
	dQ = b0
	dR = b1
	dS = b2
	dT = b3
w:
	if dR == 0 {
		b4 = dM
		b5 = dN
		b6 = dO
		b7 = dP
		b8 = dQ
		b9 = dS
		ca = dT
		goto x
	}
	ep = dM
	eq = dN
	er = dO
	es = dP
	et = dQ
	eu = dR
	ev = dS
	ew = dT
cA:
	p1 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < p1 {
		b4 = ep
		b5 = eq
		b6 = er
		b7 = es
		b8 = et
		b9 = ev
		ca = ew
		goto x
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = p2
	if p2 != 0 {
		b4 = ep
		b5 = eq
		b6 = er
		b7 = es
		b8 = et
		b9 = ev
		ca = ew
		goto x
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	b4 = ep
	b5 = eq
	b6 = er
	b7 = es
	b8 = et
	b9 = ev
	ca = ew
x:
	if b6 == 0 {
		goto y
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < p3 {
		goto y
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = p4
	if p4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
y:
	if b9 == 0 {
		goto z
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < p5 {
		goto z
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = p6
	if p6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
z:
	if b8 == 0 {
		goto A
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p7 {
		goto A
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = p8
	if p8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
A:
	if b7 == 0 {
		goto B
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < p9 {
		goto B
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = qa
	if qa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	ex = 1
	if ca == 0 {
		l = ex
		k = b4
		n = b5
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qb {
		l = ex
		k = b4
		n = b5
		goto a
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qc
	if qc != 0 {
		l = ex
		k = b4
		n = b5
		goto a
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	l = ex
	k = b4
	n = b5
	goto a
cz:
	g6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g6 {
		goto ai
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g7
	if g7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ai:
	d4 = 0
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[80])))
	cd = Fn10265(m, rn, d4, d4)
	a = m.M
	if cd == 0 {
		l = 1
		k = b
		n = 2
		goto a
	}
	g8 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[66])))
	rp = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[80])))
	rq = m.Env.PyDict_SetItem(m, ro, rp, cd)
	a = m.M
	if !(0 <= rq) {
		dB = 2
		dC = cd
		dD = d4
		goto s
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < g9 {
		goto aj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ha
	if ha != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aj:
	hb = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rr
	d5 = 1
	rs = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[82])))
	by = Fn10265(m, rs, b+48, d5)
	a = m.M
	if by == 0 {
		l = d5
		k = b
		n = 3
		goto a
	}
	hc = 3
	rt = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[81])))
	ce = Fn10266(m, by, hd)
	a = m.M
	if ce == 0 {
		dB = hc
		dC = by
		dD = d4
		goto s
	}
	he = 0
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[66])))
	rw = m.Env.PyDict_SetItem(m, rv, hd, ce)
	a = m.M
	if rw < he {
		bS = hc
		bT = by
		bU = ce
		bV = he
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hf {
		goto ak
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hg
	if hg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hh {
		goto al
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hi
	if hi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	bd = m.G1
	Cb = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Cb
	Cc = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Cc
	rx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rx
	Cd = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Cd
	ry = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ry
	Ce = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ce
	rz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[90])))
	cf = Fn10265(m, rA, b+48, 11)
	a = m.M
	if cf != 0 {
		goto cB
	}
	l = d5
	k = b
	n = 4
	goto a
C:
	A = f0
	z = f1
	B = 0
	C = f2
	D = f3
	E = f4
	F = f5
	G = f6
	H = f7
	goto c
am:
	fZ = 0
	f0 = pQ
	f1 = pR
	f2 = pS
	f3 = fZ
	f4 = pT
	f5 = pU
	f6 = fZ
	f7 = fZ
	goto C
n:
	pQ = bS
	pR = bT
	pS = bU
	pT = 0
	pU = bV
	goto am
cB:
	bz = m.G1
	Cf = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Cf
	Cg = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Cg
	rB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rB
	Ch = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = Ch
	rC = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rC
	Ci = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ci
	rD = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rD
	eW = 0
cC:
	hj = *(*int32)(unsafe.Add(a, uint32(b+48+eW)))
	cg = Fn10266(m, cf, hj)
	a = m.M
	if cg == 0 {
		goto an
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[66])))
	rG = m.Env.PyDict_SetItem(m, rF, hj, cg)
	a = m.M
	if rG < 0 {
		goto an
	}
	hk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hk {
		goto ao
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hl
	if hl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ao:
	hm = eW + 4
	if hm != 44 {
		eW = hm
		goto cC
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hn {
		goto ap
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ho
	if ho != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ap:
	eX = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[93])))
	aJ = Fn10265(m, rJ, b+48, 2)
	a = m.M
	if aJ != 0 {
		goto cD
	}
	l = d5
	k = b
	n = 6
	goto a
g:
	dB = aq
	dC = ar
	dD = 0
	goto s
k:
	pQ = a8
	pR = a9
	pS = ba
	pT = bb
	pU = 0
	goto am
m:
	fY = 0
	ep = b
	eq = bt
	er = bu
	es = fY
	et = fY
	eu = bv
	ev = bw
	ew = fY
	goto cA
e:
	pP = 0
	o = P
	p = Q
	q = R
	r = S
	s = pP
	t = T
	u = U
	v = V
	w = pP
	goto b
d:
	fX = 0
	P = I
	Q = J
	R = K
	S = fX
	T = fX
	U = L
	V = fX
	goto e
D:
	fW = 0
	bW = fR
	bX = fS
	bY = fW
	bZ = fW
	b0 = fW
	b1 = fT
	b2 = fU
	b3 = fV
	goto t
E:
	pO = 0
	o = 23
	p = e
	q = d
	r = fO
	s = pO
	t = fP
	u = f
	v = fQ
	w = pO
	goto b
F:
	fO = fM
	fP = 0
	fQ = fN
	goto E
aq:
	fO = bj
	fP = pN
	fQ = g
	goto E
ar:
	pM = 0
	P = pL
	Q = e
	R = d
	S = pM
	T = pM
	U = f
	V = g
	goto e
as:
	pK = 0
	A = cI
	z = W
	B = e
	C = d
	D = pK
	E = pJ
	F = pK
	G = f
	H = g
	goto c
at:
	pI = 0
	bW = pC
	bX = pD
	bY = pI
	bZ = pE
	b0 = pF
	b1 = pI
	b2 = pG
	b3 = pH
	goto t
au:
	pC = px
	pD = py
	pE = pz
	pF = pA
	pG = 0
	pH = pB
	goto at
h:
	pw = 0
	px = an
	py = ao
	pz = pw
	pA = pw
	pB = ap
	goto au
av:
	pv = 0
	bW = pp
	bX = pq
	bY = pv
	bZ = pr
	b0 = ps
	b1 = pt
	b2 = pv
	b3 = pu
	goto t
i:
	po = 0
	pp = at
	pq = au
	pr = po
	ps = po
	pt = av
	pu = aw
	goto av
o:
	fL = 0
	P = bO
	Q = bP
	R = bQ
	S = bR
	T = fL
	U = fL
	V = fL
	goto e
q:
	an = cN
	ao = cO
	ap = 0
	goto h
j:
	pn = 0
	pp = aF
	pq = aG
	pr = pn
	ps = aH
	pt = aI
	pu = pn
	goto av
u:
	fR = el
	fS = em
	fT = en
	fU = eo
	fV = 0
	goto D
G:
	pm = 0
	px = cL
	py = ah
	pz = pm
	pA = fK
	pB = pm
	goto au
r:
	I = 341
	J = dA
	K = aE
	L = 0
	goto d
an:
	a8 = 4
	a9 = cf
	ba = cg
	bb = 0
	goto k
cD:
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[92])))
	d6 = 6
	hr = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[91])))
	ch = Fn10266(m, aJ, hr)
	a = m.M
	if ch == 0 {
		aq = d6
		ar = aJ
		goto g
	}
	hs = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[66])))
	rM = m.Env.PyDict_SetItem(m, rL, hr, ch)
	a = m.M
	if rM < hs {
		a8 = d6
		a9 = aJ
		ba = ch
		bb = hs
		goto k
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ht {
		goto aw
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hu
	if hu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aw:
	ci = Fn10266(m, aJ, hq)
	a = m.M
	if ci == 0 {
		aq = d6
		ar = aJ
		goto g
	}
	hv = 0
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[66])))
	rP = m.Env.PyDict_SetItem(m, rO, hq, ci)
	a = m.M
	if rP < hv {
		bS = d6
		bT = aJ
		bU = ci
		bV = hv
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hw {
		goto ax
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hx
	if hx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ax:
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hy {
		goto ay
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hz
	if hz != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	hA = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rQ
	hB = 1
	rR = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[95])))
	bA = Fn10265(m, rR, b+48, hB)
	a = m.M
	if bA == 0 {
		l = hB
		k = b
		n = 7
		goto a
	}
	hC = 7
	rS = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[94])))
	cj = Fn10266(m, bA, hD)
	a = m.M
	if cj == 0 {
		aq = hC
		ar = bA
		goto g
	}
	hE = 0
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[66])))
	rV = m.Env.PyDict_SetItem(m, rU, hD, cj)
	a = m.M
	if rV < hE {
		bS = hC
		bT = bA
		bU = cj
		bV = hE
		goto n
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hF {
		goto az
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hG
	if hG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
az:
	hH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hH {
		goto aA
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hI
	if hI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aA:
	hJ = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	hK = 1
	rX = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[97])))
	bB = Fn10265(m, rX, b+48, hK)
	a = m.M
	if bB == 0 {
		l = hK
		k = b
		n = 8
		goto a
	}
	hL = 8
	rY = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[96])))
	ck = Fn10266(m, bB, hM)
	a = m.M
	if ck == 0 {
		aq = hL
		ar = bB
		goto g
	}
	hN = 0
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[66])))
	r1 = m.Env.PyDict_SetItem(m, r0, hM, ck)
	a = m.M
	if r1 < hN {
		bS = hL
		bT = bB
		bU = ck
		bV = hN
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hQ {
		goto aC
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hR
	if hR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aC:
	hS = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r2
	cl = 1
	r3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[99])))
	bC = Fn10265(m, r3, b+48, cl)
	a = m.M
	if bC == 0 {
		l = cl
		k = b
		n = 9
		goto a
	}
	hT = 9
	r4 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[98])))
	cm = Fn10266(m, bC, hU)
	a = m.M
	if cm == 0 {
		aq = hT
		ar = bC
		goto g
	}
	hV = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[66])))
	r7 = m.Env.PyDict_SetItem(m, r6, hU, cm)
	a = m.M
	if r7 < hV {
		bS = hT
		bT = bC
		bU = cm
		bV = hV
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aD:
	hY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hY {
		goto aE
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hZ
	if hZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aE:
	cT = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[104])))
	aa = Fn10265(m, sc, b+48, 4)
	a = m.M
	if aa == 0 {
		l = cl
		k = b
		n = 10
		goto a
	}
	d7 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[103])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[102])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[101])))
	be = 10
	h3 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[100])))
	cn = Fn10266(m, aa, h3)
	a = m.M
	if cn == 0 {
		aq = be
		ar = aa
		goto g
	}
	h4 = 0
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[66])))
	sf = m.Env.PyDict_SetItem(m, se, h3, cn)
	a = m.M
	if sf < h4 {
		a8 = be
		a9 = aa
		ba = cn
		bb = h4
		goto k
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h5 {
		goto aF
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = h6
	if h6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aF:
	co = Fn10266(m, aa, h2)
	a = m.M
	if co == 0 {
		aq = be
		ar = aa
		goto g
	}
	h7 = 0
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[66])))
	si = m.Env.PyDict_SetItem(m, sh, h2, co)
	a = m.M
	if si < h7 {
		a8 = be
		a9 = aa
		ba = co
		bb = h7
		goto k
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h8 {
		goto aG
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h9
	if h9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aG:
	cp = Fn10266(m, aa, h1)
	a = m.M
	if cp == 0 {
		aq = be
		ar = aa
		goto g
	}
	ia = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[66])))
	sl = m.Env.PyDict_SetItem(m, sk, h1, cp)
	a = m.M
	if sl < ia {
		a8 = be
		a9 = aa
		ba = cp
		bb = ia
		goto k
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ib {
		goto aH
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ic
	if ic != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aH:
	cq = Fn10266(m, aa, h0)
	a = m.M
	if cq == 0 {
		aq = be
		ar = aa
		goto g
	}
	id = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[66])))
	so = m.Env.PyDict_SetItem(m, sn, h0, cq)
	a = m.M
	if so < id {
		bS = be
		bT = aa
		bU = cq
		bV = id
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ie {
		goto aI
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ig
	if ig != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aI:
	ih = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ih {
		goto aJ
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ii
	if ii != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	cU = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[109])))
	ab = Fn10265(m, st, b+48, 4)
	a = m.M
	if ab == 0 {
		l = cl
		k = b
		n = 11
		goto a
	}
	d8 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[108])))
	ik = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[107])))
	il = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[106])))
	bf = 11
	im = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[105])))
	cr = Fn10266(m, ab, im)
	a = m.M
	if cr == 0 {
		aq = bf
		ar = ab
		goto g
	}
	in = 0
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[66])))
	sw = m.Env.PyDict_SetItem(m, sv, im, cr)
	a = m.M
	if sw < in {
		a8 = bf
		a9 = ab
		ba = cr
		bb = in
		goto k
	}
	io = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < io {
		goto aK
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ip
	if ip != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aK:
	cs = Fn10266(m, ab, il)
	a = m.M
	if cs == 0 {
		aq = bf
		ar = ab
		goto g
	}
	iq = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[66])))
	sz = m.Env.PyDict_SetItem(m, sy, il, cs)
	a = m.M
	if sz < iq {
		a8 = bf
		a9 = ab
		ba = cs
		bb = iq
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ir {
		goto aL
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = is
	if is != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aL:
	ct = Fn10266(m, ab, ik)
	a = m.M
	if ct == 0 {
		aq = bf
		ar = ab
		goto g
	}
	it = 0
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[66])))
	sC = m.Env.PyDict_SetItem(m, sB, ik, ct)
	a = m.M
	if sC < it {
		a8 = bf
		a9 = ab
		ba = ct
		bb = it
		goto k
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iu {
		goto aM
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iv
	if iv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aM:
	cu = Fn10266(m, ab, ij)
	a = m.M
	if cu == 0 {
		aq = bf
		ar = ab
		goto g
	}
	iw = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[66])))
	sF = m.Env.PyDict_SetItem(m, sE, ij, cu)
	a = m.M
	if sF < iw {
		bS = bf
		bT = ab
		bU = cu
		bV = iw
		goto n
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ix {
		goto aN
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iy
	if iy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aN:
	iz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iz {
		goto aO
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iA
	if iA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[110])))
	ax = Fn10267(m, sH, b+52, -2147483648)
	a = m.M
	if ax == 0 {
		l = cl
		k = b
		n = 13
		goto a
	}
	sI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	sJ = m.G26
	if sI != sJ {
		goto cE
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if iB <= 1073741823 {
		goto cF
	}
	bg = ax
H:
	eZ = 0
	iF = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[66])))
	sM = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[111])))
	sN = m.Env.PyDict_SetItem(m, sL, sM, bg)
	a = m.M
	if eZ <= sN {
		goto cG
	}
	I = 13
	J = eZ
	K = bg
	L = 0
	goto d
aP:
	if 1073741823 < eY {
		bg = d9
		goto H
	}
	iE = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iE
	if iE != 0 {
		bg = d9
		goto H
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	bg = d9
	goto H
cE:
	iD = m.Env.PyObject_Str(m, ax)
	a = m.M
	if iD != 0 {
		goto cH
	}
	dB = 13
	dC = ax
	dD = 0
	goto s
cF:
	iC = iB + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iC
	eY = iC
	d9 = ax
	goto aP
cH:
	sK = *(*int32)(unsafe.Add(a, uint32(ax)))
	eY = sK
	d9 = iD
	goto aP
cG:
	iG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iG {
		goto aQ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iH
	if iH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aQ:
	sO = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[84])))
	as = Fn10268(m, sP)
	a = m.M
	if as == 0 {
		l = cl
		k = b
		n = 15
		goto a
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sR
	aK = Fn10269(m, b+48, 1)
	a = m.M
	if aK == 0 {
		I = 15
		J = eZ
		K = as
		L = 0
		goto d
	}
	cv = 0
	cV = 15
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[85])))
	bh = Fn10268(m, sT)
	a = m.M
	if bh == cv {
		a8 = cV
		a9 = aK
		ba = as
		bb = cv
		goto k
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[113])))
	cw = Fn10268(m, sV)
	a = m.M
	if cw == 0 {
		ea = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = ea
		E = cv
		F = ea
		G = ea
		H = ea
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	sW = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sW
	cx = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cx == 0 {
		e0 = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = e0
		E = cv
		F = e0
		G = cw
		H = e0
		goto c
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iI {
		goto aR
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iJ
	if iJ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aR:
	cy = Fn10270(m, bh, cx)
	a = m.M
	if cy == 0 {
		e1 = 0
		A = cV
		z = aK
		B = bh
		C = as
		D = cx
		E = cv
		F = e1
		G = e1
		H = e1
		goto c
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iK {
		goto aS
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iL
	if iL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	iM = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iM {
		goto aT
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iN
	if iN != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	cz = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cz == 0 {
		e2 = 0
		f0 = cV
		f1 = aK
		f2 = as
		f3 = e2
		f4 = cv
		f5 = e2
		f6 = cy
		f7 = e2
		goto C
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iO {
		goto aU
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iP
	if iP != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	iQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iQ {
		goto aV
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iR
	if iR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aV:
	cA = Fn10270(m, as, cz)
	a = m.M
	if cA == 0 {
		bO = 15
		bP = 0
		bQ = as
		bR = cz
		goto o
	}
	iS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iS {
		goto aW
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iT
	if iT != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aW:
	iU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iU {
		goto aX
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iV
	if iV != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aX:
	eb = 0
	iW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[66])))
	sY = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[114])))
	sZ = m.Env.PyDict_SetItem(m, sX, sY, cA)
	a = m.M
	if !(eb <= sZ) {
		bt = 15
		bu = 0
		bv = cA
		bw = eb
		goto m
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iX {
		goto aY
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iY
	if iY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aY:
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[89])))
	ad = Fn10268(m, s1)
	a = m.M
	if ad == 0 {
		l = 1
		k = b
		n = 16
		goto a
	}
	iZ = 16
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[100])))
	aj = Fn10268(m, s3)
	a = m.M
	if aj == 0 {
		bt = iZ
		bu = 0
		bv = ad
		bw = eb
		goto m
	}
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[86])))
	bD = Fn10268(m, s5)
	a = m.M
	if bD == 0 {
		bt = iZ
		bu = aj
		bv = ad
		bw = eb
		goto m
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[100])))
	cB = Fn10268(m, s7)
	a = m.M
	if cB == 0 {
		e3 = 0
		P = 16
		Q = e3
		R = bD
		S = aj
		T = e3
		U = ad
		V = e3
		goto e
	}
	aL = Fn10270(m, bD, cB)
	a = m.M
	if aL == 0 {
		e4 = 0
		f0 = 16
		f1 = cB
		f2 = bD
		f3 = aj
		f4 = e4
		f5 = e4
		f6 = ad
		f7 = e4
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i0 {
		goto aZ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i1
	if i1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aZ:
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto a0
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a0:
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[88])))
	bi = Fn10268(m, s9)
	a = m.M
	if bi == 0 {
		ec = 0
		bW = 16
		bX = aL
		bY = aj
		bZ = ec
		b0 = ec
		b1 = ad
		b2 = ec
		b3 = ec
		goto t
	}
	e5 = 0
	e6 = 16
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[100])))
	cC = Fn10268(m, tb)
	a = m.M
	if cC == 0 {
		e7 = 0
		A = e6
		z = bi
		B = aL
		C = e7
		D = aj
		E = e5
		F = e7
		G = ad
		H = e7
		goto c
	}
	tc = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if cD == 0 {
		i4 = 0
		A = e6
		z = bi
		B = aL
		C = cC
		D = aj
		E = e5
		F = i4
		G = ad
		H = i4
		goto c
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto a1
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a1:
	cE = Fn10270(m, bi, cD)
	a = m.M
	if cE == 0 {
		i7 = 0
		A = e6
		z = bi
		B = aL
		C = i7
		D = aj
		E = e5
		F = i7
		G = ad
		H = cD
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i8 {
		goto a2
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i9
	if i9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a2:
	ja = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ja {
		goto a3
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jb
	if jb != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	cF = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cF == 0 {
		jc = 0
		P = 16
		Q = aL
		R = cE
		S = aj
		T = jc
		U = ad
		V = jc
		goto e
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jd {
		goto a4
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = je
	if je != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	jf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jf {
		goto a5
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jg
	if jg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	jh = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jh {
		goto a6
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ji
	if ji != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a6:
	cG = Fn10270(m, ad, cF)
	a = m.M
	if cG == 0 {
		bt = 16
		bu = 0
		bv = ad
		bw = cF
		goto m
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jj {
		goto a7
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jk
	if jk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	jl = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jl {
		goto a8
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jm
	if jm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a8:
	ed = 0
	jn = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[66])))
	te = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[115])))
	tf = m.Env.PyDict_SetItem(m, td, te, cG)
	a = m.M
	if !(ed <= tf) {
		I = 16
		J = ed
		K = cG
		L = 0
		goto d
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jo {
		goto a9
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jp
	if jp != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a9:
	tg = m.G17
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = th
	e8 = 1
	X = m.Env.PyTuple_FromArray(m, b+48, e8)
	a = m.M
	if X == 0 {
		l = e8
		k = b
		n = 19
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jq {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = jq + 1
cI:
	ee = 19
	ak = Fn10271(m, X)
	a = m.M
	if ak == 0 {
		e9 = 0
		P = ee
		Q = ed
		R = X
		S = e9
		T = e9
		U = e9
		V = X
		goto e
	}
	jr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jr {
		goto ba
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = js
	if js != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ba:
	aM = Fn10272(m, ak)
	a = m.M
	if aM == 0 {
		I = ee
		J = ed
		K = X
		L = ak
		goto d
	}
	jt = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[116])))
	ti = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[117])))
	aQ = Fn10273(m, aM, ak, jv, jv, ti, jt)
	a = m.M
	if aQ == 0 {
		jw = 0
		P = ee
		Q = jw
		R = X
		S = jt
		T = jw
		U = ak
		V = aM
		goto e
	}
	if ak == X {
		goto cJ
	}
	jx = 0
	tj = m.G1
	tk = m.Env.PyDict_SetItemString(m, aQ, tj+95045, X)
	a = m.M
	if !(jx <= tk) {
		P = ee
		Q = aQ
		R = X
		S = jx
		T = 0
		U = ak
		V = aM
		goto e
	}
cJ:
	jy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jy {
		goto bb
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jz
	if jz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bb:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[116])))
	bE = Fn10274(m, aM, tm, ak, aQ)
	a = m.M
	if bE == 0 {
		fR = 19
		fS = aQ
		fT = ak
		fU = aM
		fV = 0
		goto D
	}
	tn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	jA = 0
	jB = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[66])))
	tp = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[116])))
	tq = m.Env.PyDict_SetItem(m, to, tp, bE)
	a = m.M
	if !(jA <= tq) {
		P = 19
		Q = aQ
		R = bE
		S = jA
		T = 0
		U = ak
		V = aM
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jC {
		goto bc
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jD
	if jD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bc:
	jE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jE {
		goto bd
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jF
	if jF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bd:
	jG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jG {
		goto be
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jH
	if jH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	jI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jI {
		goto bf
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jJ
	if jJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[96])))
	cH = Fn10268(m, ts)
	a = m.M
	if cH == 0 {
		l = e8
		k = b
		n = 23
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cH
	jK = 23
	jL = 0
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		bt = jK
		bu = jL
		bv = cH
		bw = 0
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jM {
		goto bg
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jN
	if jN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bg:
	jO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jO {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = jO + 1
cK:
	e = Fn10271(m, Y)
	a = m.M
	if e == 0 {
		bt = jK
		bu = jL
		bv = Y
		bw = Y
		goto m
	}
	jP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jP {
		goto bh
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jQ
	if jQ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bh:
	jR = 0
	jS = 23
	f = Fn10272(m, e)
	a = m.M
	if f == 0 {
		jT = 0
		pC = jS
		pD = e
		pE = jT
		pF = jT
		pG = Y
		pH = jR
		goto at
	}
	fa = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[112])))
	tt = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[117])))
	tu = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[118])))
	d = Fn10273(m, f, e, jU, jU, tt, tu)
	a = m.M
	if d == 0 {
		fR = jS
		fS = e
		fT = f
		fU = Y
		fV = jR
		goto D
	}
	if e == Y {
		goto cL
	}
	jV = 0
	tv = m.G1
	tw = m.Env.PyDict_SetItemString(m, d, tv+95045, Y)
	a = m.M
	if !(jV <= tw) {
		P = 23
		Q = e
		R = d
		S = jV
		T = 0
		U = f
		V = Y
		goto e
	}
cL:
	jW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jW {
		goto bi
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jX
	if jX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bi:
	fb = 0
	g = m.Env.PyList_New(m, fb)
	a = m.M
	if g == 0 {
		fM = fb
		fN = 0
		goto F
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		fM = fb
		fN = g
		goto F
	}
	jY = 0
	jZ = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[119])))
	ty = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[120])))
	tz = m.Env.PyDict_SetItem(m, bj, tx, ty)
	a = m.M
	if tz < jY {
		pN = jY
		goto aq
	}
	tA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tB = m.G9
	tC = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[121])))
	if tA != tB {
		goto cM
	}
	tD = m.Env.PyDict_SetItem(m, d, j0, bj)
	a = m.M
	j1 = tD
cN:
	j2 = 0
	if j1 < j2 {
		pN = j2
		goto aq
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j3 {
		goto bj
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4
	if j4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bj:
	bk = 31
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		pL = bk
		goto ar
	}
	j5 = 0
	j6 = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[122])))
	tG = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[123])))
	tH = m.Env.PyDict_SetItem(m, O, tF, tG)
	a = m.M
	if tH < j5 {
		P = bk
		Q = e
		R = d
		S = O
		T = j5
		U = f
		V = g
		goto e
	}
	j7 = 0
	j8 = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[124])))
	tJ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[125])))
	tK = m.Env.PyDict_SetItem(m, O, tI, tJ)
	a = m.M
	if tK < j7 {
		P = bk
		Q = e
		R = d
		S = O
		T = j7
		U = f
		V = g
		goto e
	}
	j9 = 0
	ka = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[126])))
	tM = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[125])))
	tN = m.Env.PyDict_SetItem(m, O, tL, tM)
	a = m.M
	if tN < j9 {
		P = bk
		Q = e
		R = d
		S = O
		T = j9
		U = f
		V = g
		goto e
	}
	kb = 0
	kc = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[127])))
	tP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[128])))
	tQ = m.Env.PyDict_SetItem(m, O, tO, tP)
	a = m.M
	if tQ < kb {
		P = bk
		Q = e
		R = d
		S = O
		T = kb
		U = f
		V = g
		goto e
	}
	kd = 0
	ke = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[129])))
	tS = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[113])))
	tT = m.Env.PyDict_SetItem(m, O, tR, tS)
	a = m.M
	if tT < kd {
		P = bk
		Q = e
		R = d
		S = O
		T = kd
		U = f
		V = g
		goto e
	}
	kf = 0
	kg = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[130])))
	tV = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[131])))
	tW = m.Env.PyDict_SetItem(m, O, tU, tV)
	a = m.M
	if tW < kf {
		P = bk
		Q = e
		R = d
		S = O
		T = kf
		U = f
		V = g
		goto e
	}
	fc = 0
	cW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[132])))
	tY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[117])))
	tZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[66])))
	t0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[133])))
	ae = Fn10275(m, cW+882432, fc, tX, tY, tZ, t0)
	a = m.M
	if ae == fc {
		P = bk
		Q = e
		R = d
		S = O
		T = fc
		U = f
		V = g
		goto e
	}
	t1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	t2 = m.Env.PyList_Append(m, g, ae)
	a = m.M
	fd = 0
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[134])))
	kh = m.Env.PyObject_CallObject(m, t4, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = kh
	ki = 31
	if kh != 0 {
		goto cO
	}
	A = ki
	z = ae
	B = e
	C = d
	D = O
	E = fd
	F = 0
	G = f
	H = g
	goto c
cM:
	tE = m.Env.PyObject_SetItem(m, d, j0, bj)
	a = m.M
	j1 = tE
	goto cN
cO:
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[111])))
	kj = Fn10268(m, t6)
	a = m.M
	if kj == 0 {
		A = 33
		z = ae
		B = e
		C = d
		D = O
		E = fd
		F = 0
		G = f
		H = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = O
	t7 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(t7)+8)) = kj
	t8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = t8 + 5634
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cX {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX + 1
	if cX == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	t9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ua = m.G9
	ub = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[135])))
	if t9 != ua {
		goto cP
	}
	uc = m.Env.PyDict_SetItem(m, d, kk, ae)
	a = m.M
	kl = uc
cQ:
	km = 0
	if kl < km {
		bF = ki
		bG = ae
		bH = km
		goto p
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kn {
		goto bk
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ko
	if ko != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cR
	}
	pL = 50
	goto ar
cP:
	ud = m.Env.PyObject_SetItem(m, d, kk, ae)
	a = m.M
	kl = ud
	goto cQ
cS:
	fg = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[136])))
	uK = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[137])))
	uL = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[117])))
	c = Fn10273(m, j, i, uJ, uK, uL, 0)
	a = m.M
	if c != 0 {
		goto cT
	}
	A = ef
	z = Z
	B = e
	C = d
	D = j
	E = 0
	F = i
	G = f
	H = g
	goto c
p:
	kP = 0
	A = bF
	z = bG
	B = e
	C = d
	D = kP
	E = kP
	F = bH
	G = f
	H = g
	goto c
cR:
	kp = 0
	cI = 50
	kq = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[138])))
	uf = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[139])))
	ug = m.Env.PyDict_SetItem(m, W, ue, uf)
	a = m.M
	if ug < kp {
		pJ = kp
		goto as
	}
	kr = 0
	ks = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[122])))
	ui = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[123])))
	uj = m.Env.PyDict_SetItem(m, W, uh, ui)
	a = m.M
	if uj < kr {
		pJ = kr
		goto as
	}
	kt = 0
	ku = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[124])))
	ul = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[125])))
	um = m.Env.PyDict_SetItem(m, W, uk, ul)
	a = m.M
	if um < kt {
		bF = cI
		bG = W
		bH = kt
		goto p
	}
	kv = 0
	kw = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[126])))
	uo = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[125])))
	up = m.Env.PyDict_SetItem(m, W, un, uo)
	a = m.M
	if up < kv {
		bF = cI
		bG = W
		bH = kv
		goto p
	}
	kx = 0
	ky = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[127])))
	ur = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[128])))
	us = m.Env.PyDict_SetItem(m, W, uq, ur)
	a = m.M
	if us < kx {
		bF = cI
		bG = W
		bH = kx
		goto p
	}
	kz = 0
	kA = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[130])))
	uu = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[139])))
	uv = m.Env.PyDict_SetItem(m, W, ut, uu)
	a = m.M
	if uv < kz {
		bF = cI
		bG = W
		bH = kz
		goto p
	}
	fe = 0
	cY = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[140])))
	ux = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[117])))
	uy = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[66])))
	uz = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141])))
	aN = Fn10275(m, cY+882448, fe, uw, ux, uy, uz)
	a = m.M
	if aN == fe {
		bF = cI
		bG = W
		bH = fe
		goto p
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	uB = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = ff
	kB = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < kB {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = kB + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = W
	cZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cZ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ + 1
	if cZ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cZ
	if cZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
J:
	uC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uD = m.G9
	uE = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[143])))
	if uC != uD {
		goto cV
	}
	uF = m.Env.PyDict_SetItem(m, d, kC, aN)
	a = m.M
	kD = uF
cW:
	kE = 0
	if kE <= kD {
		goto cX
	}
	P = 50
	Q = e
	R = d
	S = aN
	T = kE
	U = f
	V = g
	goto e
cV:
	uG = m.Env.PyObject_SetItem(m, d, kC, aN)
	a = m.M
	kD = uG
	goto cW
cX:
	kF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kF {
		goto bl
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kG
	if kG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bl:
	kH = 82
	kI = 0
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[91])))
	cJ = Fn10268(m, uI)
	a = m.M
	if cJ == 0 {
		P = kH
		Q = e
		R = d
		S = 0
		T = kI
		U = f
		V = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		P = kH
		Q = e
		R = d
		S = cJ
		T = kI
		U = f
		V = g
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kJ {
		goto bm
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kK
	if kK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bm:
	kL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kL {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = kL + 1
cY:
	ef = 82
	i = Fn10271(m, Z)
	a = m.M
	if i == 0 {
		kM = 0
		A = ef
		z = Z
		B = e
		C = d
		D = Z
		E = kM
		F = kM
		G = f
		H = g
		goto c
	}
	kN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bn:
	j = Fn10272(m, i)
	a = m.M
	if j != 0 {
		goto cS
	}
	bF = ef
	bG = Z
	bH = i
	goto p
cT:
	if i == Z {
		goto cZ
	}
	uM = m.G1
	uN = m.Env.PyDict_SetItemString(m, c, uM+95045, Z)
	a = m.M
	if uN < 0 {
		A = ef
		z = Z
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
cZ:
	kQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kQ {
		goto bo
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kR
	if kR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bo:
	N = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if N == 0 {
		o = 82
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	aO = 82
	kS = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[144])))
	uP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[145])))
	uQ = m.Env.PyDict_SetItem(m, N, uO, uP)
	a = m.M
	if uQ < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kT = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[146])))
	uS = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[123])))
	uT = m.Env.PyDict_SetItem(m, N, uR, uS)
	a = m.M
	if uT < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kU = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[147])))
	uV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[125])))
	uW = m.Env.PyDict_SetItem(m, N, uU, uV)
	a = m.M
	if uW < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kV = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[148])))
	uY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[125])))
	uZ = m.Env.PyDict_SetItem(m, N, uX, uY)
	a = m.M
	if uZ < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kW = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[149])))
	u1 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[128])))
	u2 = m.Env.PyDict_SetItem(m, N, u0, u1)
	a = m.M
	if u2 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kX = m.G1
	u3 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[150])))
	u4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[151])))
	u5 = m.Env.PyDict_SetItem(m, N, u3, u4)
	a = m.M
	if u5 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kY = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[152])))
	u7 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[92])))
	u8 = m.Env.PyDict_SetItem(m, N, u6, u7)
	a = m.M
	if u8 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	kZ = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[153])))
	va = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[151])))
	vb = m.Env.PyDict_SetItem(m, N, u9, va)
	a = m.M
	if vb < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	k0 = m.G1
	vc = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[154])))
	vd = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[151])))
	ve = m.Env.PyDict_SetItem(m, N, vc, vd)
	a = m.M
	if ve < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vg = m.G9
	vh = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[121])))
	if vf != vg {
		goto c0
	}
	vi = m.Env.PyDict_SetItem(m, c, k1, N)
	a = m.M
	k2 = vi
c1:
	if k2 < 0 {
		A = aO
		z = N
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k3 {
		goto bp
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k4
	if k4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bp:
	vk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vl = m.G9
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[155])))
	k7 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[144])))
	if vk != vl {
		goto c2
	}
	vm = m.Env.PyDict_SetItem(m, c, k7, k6)
	a = m.M
	k8 = vm
c3:
	k9 = 0
	if k9 <= k8 {
		goto c4
	}
	o = 83
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = k9
	goto b
c0:
	vj = m.Env.PyObject_SetItem(m, c, k1, N)
	a = m.M
	k2 = vj
	goto c1
c2:
	vn = m.Env.PyObject_SetItem(m, c, k7, k6)
	a = m.M
	k8 = vn
	goto c3
c4:
	vo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vp = m.G9
	vq = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[146])))
	if vo != vp {
		goto c5
	}
	vr = m.G5
	vs = m.Env.PyDict_SetItem(m, c, la, vr)
	a = m.M
	lb = vs
c6:
	lc = 0
	if lc <= lb {
		goto c7
	}
	o = 84
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = lc
	goto b
c5:
	vt = m.G5
	vu = m.Env.PyObject_SetItem(m, c, la, vt)
	a = m.M
	lb = vu
	goto c6
c7:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vw = m.G9
	vx = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[147])))
	if vv != vw {
		goto c8
	}
	vy = m.G5
	vz = m.Env.PyDict_SetItem(m, c, ld, vy)
	a = m.M
	le = vz
c9:
	lf = 0
	if lf <= le {
		goto da
	}
	o = 85
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = lf
	goto b
c8:
	vA = m.G5
	vB = m.Env.PyObject_SetItem(m, c, ld, vA)
	a = m.M
	le = vB
	goto c9
da:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vD = m.G9
	vE = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[148])))
	if vC != vD {
		goto db
	}
	vF = m.G5
	vG = m.Env.PyDict_SetItem(m, c, lg, vF)
	a = m.M
	lh = vG
dc:
	li = 0
	if li <= lh {
		goto dd
	}
	o = 86
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = li
	goto b
db:
	vH = m.G5
	vI = m.Env.PyObject_SetItem(m, c, lg, vH)
	a = m.M
	lh = vI
	goto dc
dd:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vK = m.G9
	vL = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[149])))
	if vJ != vK {
		goto de
	}
	vM = m.G5
	vN = m.Env.PyDict_SetItem(m, c, lj, vM)
	a = m.M
	lk = vN
df:
	ll = 0
	if ll <= lk {
		goto dg
	}
	o = 87
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = ll
	goto b
de:
	vO = m.G5
	vP = m.Env.PyObject_SetItem(m, c, lj, vO)
	a = m.M
	lk = vP
	goto df
dg:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vR = m.G9
	vS = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[150])))
	if vQ != vR {
		goto dh
	}
	vT = m.G22
	vU = m.Env.PyDict_SetItem(m, c, lm, vT)
	a = m.M
	ln = vU
di:
	fh = 0
	if fh <= ln {
		goto dj
	}
	o = 88
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = fh
	goto b
dh:
	vV = m.G22
	vW = m.Env.PyObject_SetItem(m, c, lm, vV)
	a = m.M
	ln = vW
	goto di
dj:
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[92])))
	bl = Fn10268(m, vY)
	a = m.M
	if bl == 0 {
		o = 89
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = fh
		goto b
	}
	vZ = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[156])))
	v0 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(v0)+72))
	if lp == 0 {
		goto dk
	}
	v1 = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, bl, lo)
	a = m.M
	bm = v1
dl:
	if bm != 0 {
		goto dm
	}
	A = 89
	z = bl
	B = e
	C = d
	D = j
	E = c
	F = i
	G = f
	H = g
	goto c
dk:
	v2 = m.Env.PyObject_GetAttr(m, bl, lo)
	a = m.M
	bm = v2
	goto dl
dm:
	lq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lq {
		goto bq
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = lr
	if lr != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bq:
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v4 = m.G9
	v5 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[152])))
	if v3 != v4 {
		goto dn
	}
	v6 = m.Env.PyDict_SetItem(m, c, ls, bm)
	a = m.M
	lt = v6
do:
	if 0 <= lt {
		goto dp
	}
	o = 89
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bm
	goto b
dn:
	v7 = m.Env.PyObject_SetItem(m, c, ls, bm)
	a = m.M
	lt = v7
	goto do
dp:
	lu = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lu {
		goto br
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lv
	if lv != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
br:
	v8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v9 = m.G9
	wa = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[153])))
	if v8 != v9 {
		goto dq
	}
	wb = m.G22
	wc = m.Env.PyDict_SetItem(m, c, lw, wb)
	a = m.M
	lx = wc
dr:
	ly = 0
	if ly <= lx {
		goto ds
	}
	o = 90
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = ly
	goto b
dq:
	wd = m.G22
	we = m.Env.PyObject_SetItem(m, c, lw, wd)
	a = m.M
	lx = we
	goto dr
ds:
	wf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wg = m.G9
	wh = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[154])))
	if wf != wg {
		goto dt
	}
	wi = m.G21
	wj = m.Env.PyDict_SetItem(m, c, lz, wi)
	a = m.M
	lA = wj
du:
	fi = 0
	if fi <= lA {
		goto dv
	}
	o = 91
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = fi
	goto b
dt:
	wk = m.G21
	wl = m.Env.PyObject_SetItem(m, c, lz, wk)
	a = m.M
	lA = wl
	goto du
dv:
	eg = 93
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = fi
		goto b
	}
	lB = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[157])))
	wn = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[94])))
	wo = m.Env.PyDict_SetItem(m, ay, wm, wn)
	a = m.M
	if !(0 <= wo) {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	lC = m.G1
	wp = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[130])))
	wq = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[131])))
	wr = m.Env.PyDict_SetItem(m, ay, wp, wq)
	a = m.M
	if !(0 <= wr) {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	c0 = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[158])))
	wt = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[117])))
	wu = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[66])))
	wv = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[159])))
	bn = Fn10275(m, c0+882464, 2, ws, wt, wu, wv)
	a = m.M
	if bn == 0 {
		o = eg
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = ay
		goto b
	}
	ww = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = ay
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c1 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1 + 1
	if c1 == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c1
	if c1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	bI = Fn10277(m, bn)
	a = m.M
	if bI == 0 {
		A = 93
		z = bn
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lD {
		goto bs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = lE
	if lE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bs:
	wx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wy = m.G9
	wz = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[160])))
	if wx != wy {
		goto dw
	}
	wA = m.Env.PyDict_SetItem(m, c, lF, bI)
	a = m.M
	lG = wA
dx:
	if 0 <= lG {
		goto dy
	}
	o = 93
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bI
	goto b
dw:
	wB = m.Env.PyObject_SetItem(m, c, lF, bI)
	a = m.M
	lG = wB
	goto dx
dy:
	lH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < lH {
		goto bt
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = lI
	if lI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bt:
	cK = 121
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	lJ = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[161])))
	wD = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[114])))
	wE = m.Env.PyDict_SetItem(m, af, wC, wD)
	a = m.M
	if wE < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lK = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[162])))
	wG = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[114])))
	wH = m.Env.PyDict_SetItem(m, af, wF, wG)
	a = m.M
	if wH < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lL = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[163])))
	wJ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[114])))
	wK = m.Env.PyDict_SetItem(m, af, wI, wJ)
	a = m.M
	if wK < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	lM = m.G1
	wL = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[130])))
	wM = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[164])))
	wN = m.Env.PyDict_SetItem(m, af, wL, wM)
	a = m.M
	if wN < 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	c2 = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[165])))
	wP = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[117])))
	wQ = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[66])))
	wR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[166])))
	bo = Fn10275(m, c2+882480, 2, wO, wP, wQ, wR)
	a = m.M
	if bo == 0 {
		o = cK
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = af
		goto b
	}
	wS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = af
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c3 + 1
	if c3 == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c3
	if c3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	bJ = Fn10277(m, bo)
	a = m.M
	if bJ == 0 {
		A = 121
		z = bo
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lN {
		goto bu
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lO
	if lO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bu:
	wT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	wU = m.G9
	wV = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[167])))
	if wT != wU {
		goto dz
	}
	wW = m.Env.PyDict_SetItem(m, c, lP, bJ)
	a = m.M
	lQ = wW
dA:
	if 0 <= lQ {
		goto dB
	}
	o = 121
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bJ
	goto b
dz:
	wX = m.Env.PyObject_SetItem(m, c, lP, bJ)
	a = m.M
	lQ = wX
	goto dA
dB:
	lR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lR {
		goto bv
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lS
	if lS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bv:
	c4 = 130
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	lT = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[168])))
	wZ = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[145])))
	w0 = m.Env.PyDict_SetItem(m, al, wY, wZ)
	a = m.M
	if w0 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	lU = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[169])))
	w2 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[145])))
	w3 = m.Env.PyDict_SetItem(m, al, w1, w2)
	a = m.M
	if w3 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	lV = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[130])))
	w5 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[113])))
	w6 = m.Env.PyDict_SetItem(m, al, w4, w5)
	a = m.M
	if w6 < 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	c5 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[170])))
	w8 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[117])))
	w9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[66])))
	xa = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[171])))
	bp = Fn10275(m, c5+882496, 2, w7, w8, w9, xa)
	a = m.M
	if bp == 0 {
		o = c4
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = al
		goto b
	}
	xb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = al
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
	if c6 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
M:
	bK = Fn10277(m, bp)
	a = m.M
	if bK == 0 {
		A = 130
		z = bp
		B = e
		C = d
		D = j
		E = c
		F = i
		G = f
		H = g
		goto c
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lW {
		goto bw
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lX
	if lX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bw:
	xc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xd = m.G9
	xe = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[172])))
	if xc != xd {
		goto dC
	}
	xf = m.Env.PyDict_SetItem(m, c, lY, bK)
	a = m.M
	lZ = xf
dD:
	if 0 <= lZ {
		goto dE
	}
	o = 130
	p = e
	q = d
	r = j
	s = c
	t = i
	u = f
	v = g
	w = bK
	goto b
dC:
	xg = m.Env.PyObject_SetItem(m, c, lY, bK)
	a = m.M
	lZ = xg
	goto dD
dE:
	l1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < l1 {
		goto bx
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = l2
	if l2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bx:
	l3 = 82
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[136])))
	bq = Fn10274(m, j, xi, i, c)
	a = m.M
	if bq == 0 {
		o = l3
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = 0
		goto b
	}
	xj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	xk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	xl = m.G9
	xm = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[136])))
	if xk != xl {
		goto dF
	}
	xn = m.Env.PyDict_SetItem(m, d, l4, bq)
	a = m.M
	l5 = xn
dG:
	if l5 < 0 {
		o = l3
		p = e
		q = d
		r = j
		s = c
		t = i
		u = f
		v = g
		w = bq
		goto b
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < l6 {
		goto by
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = l7
	if l7 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l8 {
		goto bz
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l9
	if l9 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bz:
	ma = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ma {
		goto bA
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mb
	if mb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bA:
	mc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mc {
		goto bB
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = md
	if md != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[112])))
	br = Fn10274(m, f, xq, e, d)
	a = m.M
	if br != 0 {
		goto dH
	}
	fM = 0
	fN = g
	goto F
dF:
	xo = m.Env.PyObject_SetItem(m, d, l4, bq)
	a = m.M
	l5 = xo
	goto dG
dH:
	xr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Fn10278(m, g, br)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < me {
		goto bC
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mf
	if mf != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bC:
	mg = 0
	mh = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[66])))
	xt = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[112])))
	xu = m.Env.PyDict_SetItem(m, xs, xt, br)
	a = m.M
	if !(mg <= xu) {
		fO = mg
		fP = br
		fQ = 0
		goto E
	}
	mi = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < mi {
		goto bD
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = mj
	if mj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bD:
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mk {
		goto bE
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ml
	if ml != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bE:
	mm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mm {
		goto bF
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mn
	if mn != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bF:
	mo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mo {
		goto bG
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mp
	if mp != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bG:
	c7 = 1
	mq = 0
	fj = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[69])))
	mr = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[173])))
	xw = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[117])))
	x = Fn10273(m, mq, xv, mr, mr, xw, mq)
	a = m.M
	if x == 0 {
		l = c7
		k = b
		n = 138
		goto a
	}
	xx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xy = m.G9
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[174])))
	mu = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[175])))
	if xx != xy {
		goto dI
	}
	xz = m.Env.PyDict_SetItem(m, x, mu, mt)
	a = m.M
	mv = xz
dJ:
	fk = 0
	if fk <= mv {
		goto dK
	}
	an = 139
	ao = x
	ap = fk
	goto h
dI:
	xA = m.Env.PyObject_SetItem(m, x, mu, mt)
	a = m.M
	mv = xA
	goto dJ
dK:
	fl = 141
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		an = fl
		ao = x
		ap = fk
		goto h
	}
	mw = 0
	mx = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[138])))
	xC = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[139])))
	xD = m.Env.PyDict_SetItem(m, aR, xB, xC)
	a = m.M
	if xD < mw {
		at = fl
		au = x
		av = aR
		aw = mw
		goto i
	}
	fm = 0
	c8 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[176])))
	xF = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[117])))
	xG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[66])))
	xH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[177])))
	aS = Fn10275(m, c8+882512, fm, xE, xF, xG, xH)
	a = m.M
	if aS == fm {
		aF = fl
		aG = x
		aH = fm
		aI = aR
		goto j
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = aR
	c9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c9 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9 + 1
	if c9 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = c9
	if c9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	xJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	xK = m.G9
	xL = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[135])))
	if xJ != xK {
		goto dL
	}
	xM = m.Env.PyDict_SetItem(m, x, my, aS)
	a = m.M
	mz = xM
dM:
	mA = 0
	if mA <= mz {
		goto dN
	}
	I = 141
	J = x
	K = aS
	L = mA
	goto d
dL:
	xN = m.Env.PyObject_SetItem(m, x, my, aS)
	a = m.M
	mz = xN
	goto dM
dN:
	mB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mB {
		goto bH
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mC
	if mC != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bH:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		an = 144
		ao = x
		ap = 0
		goto h
	}
	mD = 0
	fn = 144
	mE = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[178])))
	xP = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[112])))
	xQ = m.Env.PyDict_SetItem(m, az, xO, xP)
	a = m.M
	if xQ < mD {
		I = fn
		J = x
		K = az
		L = mD
		goto d
	}
	mF = 0
	mG = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[130])))
	xS = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[139])))
	xT = m.Env.PyDict_SetItem(m, az, xR, xS)
	a = m.M
	if xT < mF {
		I = fn
		J = x
		K = az
		L = mF
		goto d
	}
	fo = 0
	da = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[179])))
	xV = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[117])))
	xW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[66])))
	xX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[180])))
	aT = Fn10275(m, da+882528, fo, xU, xV, xW, xX)
	a = m.M
	if aT == fo {
		bO = fn
		bP = x
		bQ = az
		bR = fo
		goto o
	}
	xY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = az
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
	if db == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	xZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	x0 = m.G9
	x1 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[181])))
	if xZ != x0 {
		goto dO
	}
	x2 = m.Env.PyDict_SetItem(m, x, mH, aT)
	a = m.M
	mI = x2
dP:
	mJ = 0
	if mJ <= mI {
		goto dQ
	}
	at = 144
	au = x
	av = aT
	aw = mJ
	goto i
dO:
	x3 = m.Env.PyObject_SetItem(m, x, mH, aT)
	a = m.M
	mI = x3
	goto dP
dQ:
	mK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mK {
		goto bI
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mL
	if mL != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bI:
	fp = 147
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		cN = fp
		cO = x
		goto q
	}
	mM = 0
	mN = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[130])))
	x5 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[145])))
	x6 = m.Env.PyDict_SetItem(m, aU, x4, x5)
	a = m.M
	if x6 < mM {
		at = fp
		au = x
		av = aU
		aw = mM
		goto i
	}
	fq = 0
	dc = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[182])))
	x8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[117])))
	x9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[66])))
	ya = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[183])))
	aV = Fn10275(m, dc+882544, fq, x7, x8, x9, ya)
	a = m.M
	if aV == fq {
		aF = fp
		aG = x
		aH = fq
		aI = aU
		goto j
	}
	yb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = aU
	dd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dd {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dd + 1
	if dd == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dd
	if dd != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	yc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	yd = m.G9
	ye = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[184])))
	if yc != yd {
		goto dR
	}
	yf = m.Env.PyDict_SetItem(m, x, mO, aV)
	a = m.M
	mP = yf
dS:
	mQ = 0
	if mQ <= mP {
		goto dT
	}
	I = 147
	J = x
	K = aV
	L = mQ
	goto d
dR:
	yg = m.Env.PyObject_SetItem(m, x, mO, aV)
	a = m.M
	mP = yg
	goto dS
dT:
	mR = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mR {
		goto bJ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mS
	if mS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	mT = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[69])))
	yi = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[173])))
	yj = m.G8
	bL = Fn10274(m, yj, yi, yh, x)
	a = m.M
	if bL == 0 {
		an = 138
		ao = x
		ap = 0
		goto h
	}
	yk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	mU = 0
	mV = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[66])))
	ym = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[173])))
	yn = m.Env.PyDict_SetItem(m, yl, ym, bL)
	a = m.M
	if !(mU <= yn) {
		I = 138
		J = x
		K = bL
		L = mU
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mW {
		goto bK
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mX
	if mX != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bK:
	mY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mY {
		goto bL
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mZ
	if mZ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bL:
	m0 = 0
	fr = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[69])))
	m1 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[185])))
	yp = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[117])))
	h = Fn10273(m, m0, yo, m1, m1, yp, m0)
	a = m.M
	if h == 0 {
		l = c7
		k = b
		n = 151
		goto a
	}
	yq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yr = m.G9
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[186])))
	m4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[175])))
	if yq != yr {
		goto dU
	}
	ys = m.Env.PyDict_SetItem(m, h, m4, m3)
	a = m.M
	m5 = ys
dV:
	fs = 0
	if fs <= m5 {
		goto dW
	}
	an = 152
	ao = h
	ap = fs
	goto h
dU:
	yt = m.Env.PyObject_SetItem(m, h, m4, m3)
	a = m.M
	m5 = yt
	goto dV
dW:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		an = 154
		ao = h
		ap = fs
		goto h
	}
	m6 = 0
	de = 154
	m7 = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[146])))
	yv = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[123])))
	yw = m.Env.PyDict_SetItem(m, ag, yu, yv)
	a = m.M
	if yw < m6 {
		I = de
		J = h
		K = ag
		L = m6
		goto d
	}
	m8 = 0
	m9 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[147])))
	yy = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[125])))
	yz = m.Env.PyDict_SetItem(m, ag, yx, yy)
	a = m.M
	if yz < m8 {
		I = de
		J = h
		K = ag
		L = m8
		goto d
	}
	na = 0
	nb = m.G1
	yA = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[148])))
	yB = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[125])))
	yC = m.Env.PyDict_SetItem(m, ag, yA, yB)
	a = m.M
	if yC < na {
		I = de
		J = h
		K = ag
		L = na
		goto d
	}
	nc = 0
	nd = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[187])))
	yE = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[188])))
	yF = m.Env.PyDict_SetItem(m, ag, yD, yE)
	a = m.M
	if yF < nc {
		I = de
		J = h
		K = ag
		L = nc
		goto d
	}
	ft = 0
	df = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[189])))
	yH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[117])))
	yI = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[66])))
	yJ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[190])))
	aP = Fn10275(m, df+882560, ft, yG, yH, yI, yJ)
	a = m.M
	if aP == ft {
		bO = de
		bP = h
		bQ = ag
		bR = ft
		goto o
	}
	yK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	yL = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = fu
	ne = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < ne {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = ne + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = ag
	dg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dg {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg + 1
	if dg == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dg
	if dg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	yM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	yN = m.G9
	yO = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[135])))
	if yM != yN {
		goto dY
	}
	yP = m.Env.PyDict_SetItem(m, h, nf, aP)
	a = m.M
	ng = yP
dZ:
	nh = 0
	if nh <= ng {
		goto d0
	}
	at = 154
	au = h
	av = aP
	aw = nh
	goto i
dY:
	yQ = m.Env.PyObject_SetItem(m, h, nf, aP)
	a = m.M
	ng = yQ
	goto dZ
d0:
	ni = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ni {
		goto bM
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nj
	if nj != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bM:
	eh = 166
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		cN = eh
		cO = h
		goto q
	}
	nk = 0
	nl = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[178])))
	yS = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[112])))
	yT = m.Env.PyDict_SetItem(m, aA, yR, yS)
	a = m.M
	if yT < nk {
		at = eh
		au = h
		av = aA
		aw = nk
		goto i
	}
	nm = 0
	nn = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[130])))
	yV = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[139])))
	yW = m.Env.PyDict_SetItem(m, aA, yU, yV)
	a = m.M
	if yW < nm {
		at = eh
		au = h
		av = aA
		aw = nm
		goto i
	}
	fv = 0
	dh = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[192])))
	yY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[117])))
	yZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[66])))
	y0 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[193])))
	aW = Fn10275(m, dh+882576, fv, yX, yY, yZ, y0)
	a = m.M
	if aW == fv {
		aF = eh
		aG = h
		aH = fv
		aI = aA
		goto j
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = aA
	di = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < di {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = di + 1
	if di == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	y2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y3 = m.G9
	y4 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[181])))
	if y2 != y3 {
		goto d1
	}
	y5 = m.Env.PyDict_SetItem(m, h, no, aW)
	a = m.M
	np = y5
d2:
	nq = 0
	if nq <= np {
		goto d3
	}
	I = 166
	J = h
	K = aW
	L = nq
	goto d
d1:
	y6 = m.Env.PyObject_SetItem(m, h, no, aW)
	a = m.M
	np = y6
	goto d2
d3:
	nr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nr {
		goto bN
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ns
	if ns != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bN:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		an = 213
		ao = h
		ap = 0
		goto h
	}
	nt = 0
	fw = 213
	nu = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[154])))
	y8 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[151])))
	y9 = m.Env.PyDict_SetItem(m, aB, y7, y8)
	a = m.M
	if y9 < nt {
		I = fw
		J = h
		K = aB
		L = nt
		goto d
	}
	nv = 0
	nw = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[130])))
	zb = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[194])))
	zc = m.Env.PyDict_SetItem(m, aB, za, zb)
	a = m.M
	if zc < nv {
		I = fw
		J = h
		K = aB
		L = nv
		goto d
	}
	fx = 0
	dj = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[195])))
	ze = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[117])))
	zf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[66])))
	zg = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[196])))
	aX = Fn10275(m, dj+882592, fx, zd, ze, zf, zg)
	a = m.M
	if aX == fx {
		bO = fw
		bP = h
		bQ = aB
		bR = fx
		goto o
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+76)) = aB
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dk {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk + 1
	if dk == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dk
	if dk != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	zi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zj = m.G9
	zk = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[197])))
	if zi != zj {
		goto d4
	}
	zl = m.Env.PyDict_SetItem(m, h, nx, aX)
	a = m.M
	ny = zl
d5:
	nz = 0
	if nz <= ny {
		goto d6
	}
	at = 213
	au = h
	av = aX
	aw = nz
	goto i
d4:
	zm = m.Env.PyObject_SetItem(m, h, nx, aX)
	a = m.M
	ny = zm
	goto d5
d6:
	nA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nA {
		goto bO
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nB
	if nB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bO:
	ei = 231
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		cN = ei
		cO = h
		goto q
	}
	nC = 0
	nD = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[157])))
	zo = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[94])))
	zp = m.Env.PyDict_SetItem(m, aC, zn, zo)
	a = m.M
	if zp < nC {
		at = ei
		au = h
		av = aC
		aw = nC
		goto i
	}
	nE = 0
	nF = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[130])))
	zr = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[198])))
	zs = m.Env.PyDict_SetItem(m, aC, zq, zr)
	a = m.M
	if zs < nE {
		at = ei
		au = h
		av = aC
		aw = nE
		goto i
	}
	fy = 0
	dl = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[199])))
	zu = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[117])))
	zv = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[66])))
	zw = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[200])))
	aY = Fn10275(m, dl+882608, fy, zt, zu, zv, zw)
	a = m.M
	if aY == fy {
		aF = ei
		aG = h
		aH = fy
		aI = aC
		goto j
	}
	zx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = aC
	dm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dm {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm + 1
	if dm == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	zy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zz = m.G9
	zA = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[201])))
	if zy != zz {
		goto d7
	}
	zB = m.Env.PyDict_SetItem(m, h, nG, aY)
	a = m.M
	nH = zB
d8:
	nI = 0
	if nI <= nH {
		goto d9
	}
	I = 231
	J = h
	K = aY
	L = nI
	goto d
d7:
	zC = m.Env.PyObject_SetItem(m, h, nG, aY)
	a = m.M
	nH = zC
	goto d8
d9:
	nJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < nJ {
		goto bP
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = nK
	if nK != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bP:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		an = 247
		ao = h
		ap = 0
		goto h
	}
	nL = 0
	ej = 247
	nM = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[157])))
	zE = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[94])))
	zF = m.Env.PyDict_SetItem(m, am, zD, zE)
	a = m.M
	if zF < nL {
		I = ej
		J = h
		K = am
		L = nL
		goto d
	}
	nN = 0
	nO = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[202])))
	zH = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[203])))
	zI = m.Env.PyDict_SetItem(m, am, zG, zH)
	a = m.M
	if zI < nN {
		I = ej
		J = h
		K = am
		L = nN
		goto d
	}
	nP = 0
	nQ = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[130])))
	zK = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[139])))
	zL = m.Env.PyDict_SetItem(m, am, zJ, zK)
	a = m.M
	if zL < nP {
		I = ej
		J = h
		K = am
		L = nP
		goto d
	}
	fz = 0
	dn = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[204])))
	zN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[117])))
	zO = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[66])))
	zP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[205])))
	aZ = Fn10275(m, dn+882624, fz, zM, zN, zO, zP)
	a = m.M
	if aZ == fz {
		bO = ej
		bP = h
		bQ = am
		bR = fz
		goto o
	}
	zQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+76)) = am
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
	if do == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do
	if do != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
U:
	zR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	zS = m.G9
	zT = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[206])))
	if zR != zS {
		goto ea
	}
	zU = m.Env.PyDict_SetItem(m, h, nR, aZ)
	a = m.M
	nS = zU
eb:
	nT = 0
	if nT <= nS {
		goto ec
	}
	at = 247
	au = h
	av = aZ
	aw = nT
	goto i
ea:
	zV = m.Env.PyObject_SetItem(m, h, nR, aZ)
	a = m.M
	nS = zV
	goto eb
ec:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nU {
		goto bQ
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV
	if nV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bQ:
	fA = 268
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		cN = fA
		cO = h
		goto q
	}
	nW = 0
	nX = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[130])))
	zX = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[145])))
	zY = m.Env.PyDict_SetItem(m, a0, zW, zX)
	a = m.M
	if zY < nW {
		aF = fA
		aG = h
		aH = nW
		aI = a0
		goto j
	}
	fB = 0
	dp = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[207])))
	z0 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[117])))
	z1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[66])))
	z2 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[208])))
	a1 = Fn10275(m, dp+882640, fB, zZ, z0, z1, z2)
	a = m.M
	if a1 == fB {
		el = fA
		em = h
		en = a0
		eo = fB
		goto u
	}
	z3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = a0
	dq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq + 1
	if dq == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dq
	if dq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	z4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z5 = m.G9
	z6 = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[184])))
	if z4 != z5 {
		goto ed
	}
	z7 = m.Env.PyDict_SetItem(m, h, nY, a1)
	a = m.M
	nZ = z7
ee:
	n0 = 0
	if n0 <= nZ {
		goto ef
	}
	I = 268
	J = h
	K = a1
	L = n0
	goto d
ed:
	z8 = m.Env.PyObject_SetItem(m, h, nY, a1)
	a = m.M
	nZ = z8
	goto ee
ef:
	n1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n1 {
		goto bR
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n2
	if n2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bR:
	n3 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[69])))
	Aa = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[185])))
	Ab = m.G8
	bM = Fn10274(m, Ab, Aa, z9, h)
	a = m.M
	if bM == 0 {
		an = 151
		ao = h
		ap = 0
		goto h
	}
	Ac = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	n4 = 0
	n5 = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[66])))
	Ae = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[185])))
	Af = m.Env.PyDict_SetItem(m, Ad, Ae, bM)
	a = m.M
	if !(n4 <= Af) {
		I = 151
		J = h
		K = bM
		L = n4
		goto d
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < n6 {
		goto bS
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = n7
	if n7 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bS:
	n8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n8 {
		goto bT
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = n9
	if n9 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bT:
	oa = 0
	fC = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[69])))
	ob = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[209])))
	Ah = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[117])))
	y = Fn10273(m, oa, Ag, ob, ob, Ah, oa)
	a = m.M
	if y == 0 {
		l = c7
		k = b
		n = 275
		goto a
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Aj = m.G9
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[210])))
	oe = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[175])))
	if Ai != Aj {
		goto eg
	}
	Ak = m.Env.PyDict_SetItem(m, y, oe, od)
	a = m.M
	of = Ak
eh:
	fD = 0
	if fD <= of {
		goto ei
	}
	an = 276
	ao = y
	ap = fD
	goto h
eg:
	Al = m.Env.PyObject_SetItem(m, y, oe, od)
	a = m.M
	of = Al
	goto eh
ei:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		an = 278
		ao = y
		ap = fD
		goto h
	}
	og = 0
	oh = 278
	oi = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[149])))
	An = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[128])))
	Ao = m.Env.PyDict_SetItem(m, a2, Am, An)
	a = m.M
	if Ao < og {
		I = oh
		J = y
		K = a2
		L = og
		goto d
	}
	fE = 0
	dr = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[211])))
	Aq = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[117])))
	Ar = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[66])))
	As = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[212])))
	a3 = Fn10275(m, dr+882656, fE, Ap, Aq, Ar, As)
	a = m.M
	if a3 == fE {
		bO = oh
		bP = y
		bQ = a2
		bR = fE
		goto o
	}
	At = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+76)) = a2
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ds {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds + 1
	if ds == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
W:
	Au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Av = m.G9
	Aw = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[135])))
	if Au != Av {
		goto ej
	}
	Ax = m.Env.PyDict_SetItem(m, y, oj, a3)
	a = m.M
	ok = Ax
ek:
	ol = 0
	if ol <= ok {
		goto el
	}
	at = 278
	au = y
	av = a3
	aw = ol
	goto i
ej:
	Ay = m.Env.PyObject_SetItem(m, y, oj, a3)
	a = m.M
	ok = Ay
	goto ek
el:
	om = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < om {
		goto bU
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = on
	if on != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bU:
	ek = 281
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		cN = ek
		cO = y
		goto q
	}
	oo = 0
	op = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[178])))
	AA = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[112])))
	AB = m.Env.PyDict_SetItem(m, aD, Az, AA)
	a = m.M
	if AB < oo {
		aF = ek
		aG = y
		aH = oo
		aI = aD
		goto j
	}
	oq = 0
	or = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[130])))
	AD = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[139])))
	AE = m.Env.PyDict_SetItem(m, aD, AC, AD)
	a = m.M
	if AE < oq {
		aF = ek
		aG = y
		aH = oq
		aI = aD
		goto j
	}
	fF = 0
	dt = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[213])))
	AG = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[117])))
	AH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[66])))
	AI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[214])))
	a4 = Fn10275(m, dt+882672, fF, AF, AG, AH, AI)
	a = m.M
	if a4 == fF {
		el = ek
		em = y
		en = aD
		eo = fF
		goto u
	}
	AJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aD
	du = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < du {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = du + 1
	if du == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = du
	if du != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
X:
	AK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	AL = m.G9
	AM = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[181])))
	if AK != AL {
		goto em
	}
	AN = m.Env.PyDict_SetItem(m, y, os, a4)
	a = m.M
	ot = AN
en:
	ou = 0
	if ou <= ot {
		goto eo
	}
	I = 281
	J = y
	K = a4
	L = ou
	goto d
em:
	AO = m.Env.PyObject_SetItem(m, y, os, a4)
	a = m.M
	ot = AO
	goto en
eo:
	ov = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ov {
		goto bV
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ow
	if ow != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bV:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		an = 322
		ao = y
		ap = 0
		goto h
	}
	ox = 0
	oy = 322
	oz = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[130])))
	AQ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[145])))
	AR = m.Env.PyDict_SetItem(m, a5, AP, AQ)
	a = m.M
	if AR < ox {
		I = oy
		J = y
		K = a5
		L = ox
		goto d
	}
	fG = 0
	dv = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[215])))
	AT = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[117])))
	AU = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[66])))
	AV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[216])))
	a6 = Fn10275(m, dv+882688, fG, AS, AT, AU, AV)
	a = m.M
	if a6 == fG {
		bO = oy
		bP = y
		bQ = a5
		bR = fG
		goto o
	}
	AW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = a5
	dw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw + 1
	if dw == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dw
	if dw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	AX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	AY = m.G9
	AZ = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[184])))
	if AX != AY {
		goto ep
	}
	A0 = m.Env.PyDict_SetItem(m, y, oA, a6)
	a = m.M
	oB = A0
eq:
	oC = 0
	if oC <= oB {
		goto er
	}
	at = 322
	au = y
	av = a6
	aw = oC
	goto i
ep:
	A1 = m.Env.PyObject_SetItem(m, y, oA, a6)
	a = m.M
	oB = A1
	goto eq
er:
	oD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oD {
		goto bW
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oE
	if oE != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bW:
	oF = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[69])))
	A3 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[209])))
	oG = 275
	A4 = m.G8
	bN = Fn10274(m, A4, A3, A2, y)
	a = m.M
	if bN == 0 {
		cN = oG
		cO = y
		goto q
	}
	A5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	oH = 0
	oI = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[66])))
	A7 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[209])))
	A8 = m.Env.PyDict_SetItem(m, A6, A7, bN)
	a = m.M
	if A8 < oH {
		el = oG
		em = y
		en = bN
		eo = oH
		goto u
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oJ {
		goto bX
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = oK
	if oK != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bX:
	oL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oL {
		goto bY
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oM
	if oM != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bY:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		l = c7
		k = b
		n = 326
		goto a
	}
	oN = 0
	cL = 326
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[217])))
	Bb = m.G5
	Bc = m.Env.PyDict_SetItem(m, ah, Ba, Bb)
	a = m.M
	if Bc < oN {
		fK = oN
		goto G
	}
	fH = 0
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[154])))
	Bf = m.G21
	Bg = m.Env.PyDict_SetItem(m, ah, Be, Bf)
	a = m.M
	if Bg < fH {
		fK = fH
		goto G
	}
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		fK = fH
		goto G
	}
	oO = 0
	oP = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[218])))
	Bi = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[100])))
	Bj = m.Env.PyDict_SetItem(m, ac, Bh, Bi)
	a = m.M
	if Bj < oO {
		aF = cL
		aG = ah
		aH = oO
		aI = ac
		goto j
	}
	oQ = 0
	oR = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[217])))
	Bl = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[145])))
	Bm = m.Env.PyDict_SetItem(m, ac, Bk, Bl)
	a = m.M
	if Bm < oQ {
		aF = cL
		aG = ah
		aH = oQ
		aI = ac
		goto j
	}
	oS = 0
	oT = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[154])))
	Bo = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[151])))
	Bp = m.Env.PyDict_SetItem(m, ac, Bn, Bo)
	a = m.M
	if Bp < oS {
		aF = cL
		aG = ah
		aH = oS
		aI = ac
		goto j
	}
	oU = 0
	oV = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[130])))
	Br = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[194])))
	Bs = m.Env.PyDict_SetItem(m, ac, Bq, Br)
	a = m.M
	if Bs < oU {
		aF = cL
		aG = ah
		aH = oU
		aI = ac
		goto j
	}
	fI = 0
	dx = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[219])))
	Bu = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[117])))
	Bv = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[66])))
	Bw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[220])))
	a7 = Fn10275(m, dx+882704, fI, Bt, Bu, Bv, Bw)
	a = m.M
	if a7 == fI {
		el = cL
		em = ah
		en = ac
		eo = fI
		goto u
	}
	Bx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+68)) = ah
	oW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oW {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oW + 1
es:
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = ac
	oX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < oX {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = oX + 1
et:
	oY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oY {
		goto bZ
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oZ
	if oZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bZ:
	o0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < o0 {
		goto b0
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = o1
	if o1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b0:
	o2 = 0
	o3 = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[66])))
	Bz = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[219])))
	BA = m.Env.PyDict_SetItem(m, By, Bz, a7)
	a = m.M
	if !(o2 <= BA) {
		I = 326
		J = o2
		K = a7
		L = 0
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < o4 {
		goto b1
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = o5
	if o5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b1:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		l = c7
		k = b
		n = 341
		goto a
	}
	o6 = 0
	o7 = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[221])))
	BC = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[81])))
	BD = m.Env.PyDict_SetItem(m, aE, BB, BC)
	a = m.M
	if BD < o6 {
		dA = o6
		goto r
	}
	o8 = 0
	o9 = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[222])))
	BF = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[145])))
	BG = m.Env.PyDict_SetItem(m, aE, BE, BF)
	a = m.M
	if BG < o8 {
		dA = o8
		goto r
	}
	pa = 0
	pb = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[154])))
	BI = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[151])))
	BJ = m.Env.PyDict_SetItem(m, aE, BH, BI)
	a = m.M
	if BJ < pa {
		dA = pa
		goto r
	}
	pc = 0
	pd = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[130])))
	BL = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[223])))
	BM = m.Env.PyDict_SetItem(m, aE, BK, BL)
	a = m.M
	if BM < pc {
		dA = pc
		goto r
	}
	fJ = 0
	dy = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[224])))
	BO = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[117])))
	BP = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[66])))
	BQ = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[225])))
	bs = Fn10275(m, dy+882720, fJ, BN, BO, BP, BQ)
	a = m.M
	if bs == fJ {
		dA = fJ
		goto r
	}
	BR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aE
	dz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dz {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz + 1
	if dz == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Z:
	pe = 0
	pf = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[66])))
	BT = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[224])))
	BU = m.Env.PyDict_SetItem(m, BS, BT, bs)
	a = m.M
	if !(pe <= BU) {
		bt = 341
		bu = pe
		bv = bs
		bw = 0
		goto m
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < pg {
		goto b2
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ph
	if ph != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b2:
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		goto f
	}
	pi = 0
	pj = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[66])))
	BW = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[226])))
	BX = m.Env.PyDict_SetItem(m, BV, BW, cM)
	a = m.M
	if !(pi <= BX) {
		bt = 1
		bu = pi
		bv = cM
		bw = 0
		goto m
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pk {
		bc = b
		goto l
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pl
	if pl != 0 {
		bc = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	bc = b
	goto l
b7:
	B5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B5 != 0 {
		bc = k
		goto l
	}
	B6 = m.G1
	B7 = m.G3
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)))
	m.Env.PyErr_SetString(m, B8, B6+21603)
	a = m.M
	bc = k
	goto l
b9:
	qn = 0
	goto ca
}
