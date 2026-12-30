//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p20"
	"unsafe"
)

func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, an, ao, ap, c, B, aq, d, ar, as, at, au, C int32
	var av, D, p, E, q, r, F, G, s, H, aw, g, I, t, u, J int32
	var ax, K, v, f, ay, az, aA, k, w, L, x, N, aB, O, y, P int32
	var aC, Q, h, z, aD, A, aE, R, S, T, l, U, V, aF, aG, aH int32
	var W, aI, aJ, aK, i, X, Y, aL, Z, aa, n, ab, ac, j, ad, ae int32
	var aM, af, ag, ah, o, ai, aj, e int32
	_ = aK
	ak = m.G0
	b = ak - 32
	m.G0 = b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(am)
	if al == 0 {
		goto o
	}
	an = m.G1
	ao = m.G25
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.Env.PyErr_SetString(m, ap, an+62585)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
p:
	aq = m.G29
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l1 == d {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if -1 < as {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if at&64 == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if -1 < C {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if av&64 == 0 {
		goto i
	}
	D = 1
	if l1 == d {
		g = D
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= E {
		goto s
	}
	I = 0
t:
	A = I
j:
	if A == 0 {
		goto u
	}
q:
	aE = Fn971(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l == T {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if 0 <= aE {
		goto e
	}
v:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	ai = Fn954(m, l0, o, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o)
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai != 1 {
		goto w
	}
	e = aj
	goto a
e:
	Fn972(m, l1, l2, l3, 0)
	a = m.M
	goto v
u:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	if aG != aH {
		goto x
	}
	W = Fn968(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	j = W
h:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j == 0 {
		goto y
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aM)
	e = j
	goto a
f:
	aD = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aD
	goto j
i:
	if C&67108864 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto z
	}
	z = 0
m:
	A = z
	goto j
b:
	I = g
	goto t
r:
	s = l1
A:
	if s == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if H != d {
		s = H
		goto A
	}
	g = D
	goto b
s:
	q = p + 16
	r = E + -1
C:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		g = G
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto C
	}
	g = G
	goto b
B:
	aw = m.G14
	g = base.B2i32(d == aw)
	goto b
z:
	u = d + 16
	J = t
D:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == ax {
		goto E
	}
	K = J + -1
	if K != 0 {
		u = u + 4
		J = K
		goto D
	}
	v = 0
F:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+84))
	if -1 < az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aA&64 == 0 {
		goto c
	}
	k = 1
	if l1 == f {
		h = k
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if L < 1 {
		goto c
	}
	x = w + 16
	N = L
H:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if aB == f {
		h = k
		goto d
	}
	O = N + -1
	if O == 0 {
		goto c
	}
	x = x + 4
	N = O
	goto H
E:
	z = 1
	goto m
d:
	z = h
	goto m
I:
	h = 0
	goto d
c:
	Q = v + 1
	if Q != t {
		v = Q
		goto F
	}
	goto I
G:
	y = l1
J:
	if y == 0 {
		goto K
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if P != f {
		y = P
		goto J
	}
	h = k
	goto d
K:
	aC = m.G14
	if f == aC {
		h = k
		goto d
	}
	goto c
L:
	Fn959(m, l0)
	a = m.M
	goto e
x:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	aK = m.Env.PyObject_GetOptionalAttr(m, c, aJ, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto L
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	e = Z
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto N
	}
	aa = 1
O:
	n = Fn963(m, i, b|4, aa+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		j = n
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = n
	goto h
N:
	aa = 2
	goto O
y:
	af = 0
	ag = Fn953(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 1 {
		e = ah
		goto a
	}
	Fn955(m, ag, ah, 0)
	a = m.M
	e = af
	goto a
w:
	Fn955(m, ai, aj, 0)
	a = m.M
	e = o
	goto a
}
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, qT, b, c, qU, qV, fG, hV, qW, qX, qY, hW, qZ, q0, fH, q1 int32
	var q2, q3, q4, db, hX, hY, hZ, h0, h1, h2, q5, fI, q6, dc, h3, h4 int32
	var q7, q8, q9, h5, Z, h6, ra, fJ, rb, dd, h7, h8, rc, rd, re, h9 int32
	var ai, ia, rf, fK, rg, de, ib, ic, rh, ri, rj, id, aH, ie, ig, ih int32
	var ii, rk, rl, rm, rn, at, d9, ij, ik, il, im, in, io, ip, iq, ro int32
	var rp, rq, rr, aa, ir, is, it, iu, fL, rs, iv, fM, rt, ru, ea, fN int32
	var iw, ix, iy, iz, iA, df, iB, iC, rv, eb, iD, iE, fO, iF, iG, iH int32
	var iI, x, iJ, rw, rx, iK, iL, fP, iM, ry, iN, ec, iO, iP, dg, rz int32
	var rA, rB, rC, fQ, iQ, iR, iS, rD, rE, rF, iT, ed, iU, dh, iV, di int32
	var dj, iW, iX, ab, ee, fR, iY, iZ, fS, rG, fT, cH, fU, i0, i1, i2 int32
	var fV, rH, i3, i4, rI, rJ, rK, i5, rL, rM, i6, i7, ef, eg, eh, fW int32
	var aj, i8, dk, i9, rN, rO, rP, ja, jb, rQ, rR, rS, jc, jd, rT, rU int32
	var rV, fX, je, rW, rX, rY, dl, rZ, r0, r1, r2, ei, dm, ej, r3, r4 int32
	var r5, cI, fY, r6, r7, r8, bt, r9, sa, fZ, f0, jf, jg, jh, ji, dn int32
	var f1, jj, jk, jl, cJ, jm, jn, jo, jp, jq, jr, sb, sc, f2, js, jt int32
	var ju, f3, f4, ek, jv, N, jw, sd, f5, ce, se, jx, f6, jy, f7, jz int32
	var sf, ac, ad, ae, jA, sg, f8, sh, do, jB, jC, si, sj, sk, f9, bu int32
	var sl, sm, cK, dp, jD, jE, ga, gb, jF, jG, bv, cf, el, em, jH, sn int32
	var jI, jJ, jK, jL, jM, dq, so, jN, jO, cg, sp, jP, jQ, jR, bw, sq int32
	var jS, jT, ch, jU, jV, jW, en, sr, ci, jX, ss, eo, gc, jY, jZ, j0 int32
	var j1, dr, cL, j2, j3, j4, cM, j5, j6, j7, j8, j9, ka, kb, kc, st int32
	var su, sv, ep, kd, ke, sw, gd, ge, gf, gg, gh, gi, kf, gj, ds, au int32
	var av, aw, ax, ay, kg, kh, sx, gk, cj, sy, ki, gl, kj, gm, kk, sz int32
	var aI, aJ, aK, kl, sA, km, kn, ko, ck, sB, kp, kq, gn, gp, gq, gr int32
	var kr, gs, gt, gu, gv, gw, sC, ks, kt, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, aL, gG, gH, gI, sD, sE, sF, sG, ku, gJ, gK, gL, kv, gM int32
	var gN, gO, gP, gQ, sH, sI, kw, kx, bx, by, bz, bA, bB, bC, bD, bE int32
	var cl, cm, sJ, ky, gR, sK, kz, sL, sM, az, kA, gS, sN, sO, dt, kB int32
	var kC, kD, kE, kF, cn, sP, sQ, sR, sS, sT, sU, sV, kG, gT, sW, kH int32
	var sX, sY, af, kI, kJ, kK, sZ, s0, du, kL, gU, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, s1, s2, s3, s4, cN, s5, s6, s7 int32
	var s8, gV, s9, gW, gX, kZ, gY, gZ, dv, g0, g1, ta, k0, g2, g3, g4 int32
	var g5, k1, k2, tb, tc, co, cp, cq, cr, cs, k3, k4, td, te, tf, tg int32
	var k5, th, g6, g7, g8, k6, k7, k8, cO, g9, ha, k9, la, lb, ti, tj int32
	var lc, ld, tk, le, lf, lg, ct, lh, li, lj, eq, tl, cu, lk, tm, er int32
	var es, ll, lm, ln, lo, dw, cP, lp, lq, lr, cQ, ls, lt, lu, lv, lw int32
	var lx, ly, lz, hb, tn, et, lA, lB, to, hc, hd, eu, ev, ew, ex, ey int32
	var ez, eA, eB, lC, aM, aN, aO, aP, aQ, aR, aS, aT, lD, tp, he, cv int32
	var tq, lE, hf, lF, hg, lG, tr, lH, ts, hh, lI, tt, tu, lJ, cR, hi int32
	var lK, lL, tv, lM, hj, lN, hk, lO, eC, lP, lQ, O, lR, eD, lS, lT int32
	var lU, tw, tx, cS, hl, lV, lW, lX, ty, tz, tA, tB, tC, tD, tE, tF int32
	var lY, lZ, tG, cw, hm, l3, l4, l5, l6, tH, hn, tI, dx, l7, l8, tJ int32
	var tK, tL, l9, aU, tM, tN, ho, hp, ma, mb, mc, md, me, dy, cT, mf int32
	var tO, aA, mg, mh, mi, mj, dz, tP, tQ, tR, tS, mk, ml, mm, mn, mo int32
	var mp, tT, hq, tU, dA, mq, mr, tV, tW, tX, ms, aV, tY, tZ, hr, hs int32
	var mt, mu, mv, mw, dB, mx, cU, my, t0, mz, mA, mB, mC, mD, mE, mF int32
	var mG, ht, eE, mH, mI, bF, mJ, cV, mK, mL, t1, t2, cW, mM, mN, hu int32
	var t3, t4, t5, t6, t7, cx, mO, t8, t9, aW, mP, mQ, mR, mS, mT, mU int32
	var dC, mV, eF, mW, ua, ub, mX, mY, mZ, eG, uc, ud, hv, hw, m0, hx int32
	var m1, m2, eH, ue, uf, ug, uh, ui, uj, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, hy, m3, m4, dL, dM, dN, cX, cY, hz, eI, m5, m6, m7, eJ, m8 int32
	var m9, na, nb, nc, nd, ne, eK, nf, ng, nh, hA, hB, hC, cZ, c0, uk int32
	var ni, ul, um, un, nj, uo, up, uq, ur, bG, nk, nl, nm, nn, no, np int32
	var nq, us, nr, ns, ut, uu, uv, uw, aB, c1, cy, bH, bI, cz, bJ, bK int32
	var bL, bM, cA, bN, bO, ux, uy, uz, uA, uB, hD, nt, nu, nv, uC, hE int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, nw, eL, uD, eM, eN, nx, ny, nz int32
	var nA, eO, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, eP, uE, nM int32
	var eQ, eR, nN, nO, nP, nQ, nR, nS, ak, a5, a6, a7, a8, a9, ba, bb int32
	var bc, uF, nT, uG, nU, uH, uI, uJ, nV, uK, uL, uM, uN, bP, nW, nX int32
	var nY, nZ, n0, n1, n2, n3, uO, eS, n4, n5, uP, hF, hG, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, n6, dO, dP, dQ, dR, dS, dT, dU, dV, hH, n7 int32
	var uQ, dW, e1, n8, n9, uR, oa, ob, oc, od, uS, uT, oe, of, og, g int32
	var P, h, i, j, k, l, f, n, o, e2, oh, oi, e3, oj, ok, e4 int32
	var ol, om, on, uU, uV, uW, c2, uX, oo, uY, uZ, u0, op, u1, u2, u3 int32
	var u4, hI, oq, or, os, ot, dX, ou, ov, ow, u5, ox, u6, u7, oy, u8 int32
	var u9, bd, aC, bQ, dY, bR, bS, bT, c3, bU, bV, va, vb, vc, vd, ve int32
	var hJ, oz, oA, oB, vf, vg, vh, vi, hK, be, aD, bf, bg, bh, c4, bi int32
	var bj, bk, bl, bm, oC, e5, oD, oE, oF, oG, oH, oI, e6, oJ, oK, oL int32
	var e7, oM, oN, oO, e8, oP, oQ, oR, e9, oS, oT, oU, oV, oW, oX, oY int32
	var oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, Q, aE, y, z, al, am int32
	var an, ao, S, vj, o9, vk, pa, vl, vm, vn, pb, vo, vp, vq, vr, cB int32
	var pc, pd, pe, pf, pg, ph, vs, fa, pi, pj, vt, fb, fc, hL, dZ, fd int32
	var hM, fe, ff, fg, fh, pk, A, B, q, C, D, E, F, G, fi, pl int32
	var pm, ag, ap, d, H, aq, ah, ar, as, pn, fj, po, pp, pq, fk, pr int32
	var ps, pt, pu, vu, vv, vw, c5, vx, pv, vy, vz, vA, pw, vB, vC, vD int32
	var vE, cC, px, py, pz, pA, pB, pC, pD, vF, pE, vG, vH, pF, vI, vJ int32
	var bW, bn, aF, e, c6, d0, c7, bX, bY, vK, vL, vM, vN, vO, hN, pG int32
	var pH, vP, vQ, vR, vS, hO, bo, aG, bp, c8, bq, br, pI, fl, pJ, pK int32
	var pL, pM, d1, fm, pN, pO, pP, fn, pQ, pR, pS, fo, pT, pU, pV, fp int32
	var pW, pX, pY, fq, pZ, p0, p1, p2, p3, p4, p5, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, qh, R int32
	var b7, I, cD, T, vT, qi, vU, qj, vV, vW, vX, qk, vY, vZ, v0, v1 int32
	var cE, ql, qm, hP, qn, qo, qp, qq, qr, qs, v2, fr, qt, qu, v3, fs int32
	var hQ, ft, hR, qv, c9, cF, qw, qx, v4, fu, qy, qz, fv, fw, qA, d2 int32
	var d3, d4, qB, qC, hS, U, V, W, X, Y, qD, r, s, t, p, u int32
	var v, w, fx, qE, qF, b8, b9, ca, bs, cb, cc, cd, fy, qG, qH, qI int32
	var qJ, qK, qL, qM, qN, da, d5, cG, d6, fz, qO, qP, v5, qQ, d7, d8 int32
	var v6, J, K int32
	var hT, fA, fB, fC, fD, fE, hU, fF, v7, v8, qR, qS int64
	var v9 float64
	_, _, _ = rC, rF, rK
	L = 0
	qT = m.G0
	b = qT - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qU {
	case 0:
		goto cu
	case 1:
		goto cv
	case 2:
		goto cw
	case 3:
		goto cx
	case 4:
		goto cy
	case 5:
		goto cz
	case 6:
		goto cA
	case 7:
		goto cB
	case 8:
		goto cC
	case 9:
		goto cD
	case 10:
		goto cE
	default:
		J = b
		K = L
	}
a:
	m.G0 = J + 112
	return K
x:
	*(*int32)(unsafe.Add(a, uint32(d7)+56)) = -1
	Fn1649(m, d7)
	a = m.M
	v6 = *(*int32)(unsafe.Add(a, uint32(d8)+108))
	J = d8
	K = v6
	goto a
l:
	fz = *(*int32)(unsafe.Add(a, uint32(cG)+96))
	if fz == 0 {
		goto C
	}
	qO = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < qO {
		goto C
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = qP
	if qP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
C:
	v5 = *(*int32)(unsafe.Add(a, uint32(d5)+88))
	if v5 == 0 {
		d7 = da
		d8 = cG
		goto x
	}
	Fn1822(m, 1)
	a = m.M
	qQ = m.G1
	Fn1638(m, qQ+89314, d6, qQ+1586)
	a = m.M
	d7 = da
	d8 = cG
	goto x
m:
	fy = *(*int32)(unsafe.Add(a, uint32(bs)+100))
	if fy == 0 {
		goto D
	}
	qG = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < qG {
		goto D
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = qH
	if qH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
D:
	if cd == 0 {
		goto E
	}
	qI = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qI {
		goto E
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = qJ
	if qJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	qK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qK {
		goto F
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qL
	if qL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if cb == 0 {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qM {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qN
	if qN != 0 {
		da = b8
		d5 = b9
		cG = bs
		d6 = cc
		goto l
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	da = b8
	d5 = b9
	cG = bs
	d6 = cc
	goto l
c:
	fx = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if fx == 0 {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	qE = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < qE {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = qF
	if qF != 0 {
		b8 = r
		b9 = s
		ca = t
		bs = p
		cb = u
		cc = v
		cd = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	b8 = r
	b9 = s
	ca = t
	bs = p
	cb = u
	cc = v
	cd = w
	goto m
d:
	qD = 0
	r = U
	s = V
	t = qD
	p = W
	u = X
	v = Y
	w = qD
	goto c
G:
	hS = 0
	r = l0
	s = l1
	t = hS
	p = b
	u = hS
	v = 111
	w = hS
	goto c
aP:
	r = l0
	s = l1
	t = 0
	p = b
	u = qB
	v = qC
	w = Z
	goto c
aQ:
	qB = 0
	qC = 111
	goto aP
aR:
	r = l0
	s = l1
	t = ai
	p = b
	u = 0
	v = 111
	w = Z
	goto c
n:
	r = l0
	s = l1
	t = d2
	p = b
	u = d3
	v = d4
	w = 0
	goto c
y:
	qA = 0
	b8 = l0
	b9 = l1
	ca = qA
	bs = b
	cb = qA
	cc = fv
	cd = fw
	goto m
aS:
	qz = 0
	r = l0
	s = l1
	t = qz
	p = b
	u = qy
	v = 128
	w = qz
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = dW
	m.Env.PyObject_GC_Track(m, fu)
	a = m.M
	J = b
	K = fu
	goto a
o:
	qw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF)+108)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < qx {
		d7 = c9
		d8 = cF
		goto x
	}
	v4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(v4))) = qx + 1
	d7 = c9
	d8 = cF
	goto x
aU:
	if 1073741823 < hR {
		c9 = fs
		cF = ft
		goto o
	}
	qv = hR + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = qv
	if qv != 0 {
		c9 = fs
		cF = ft
		goto o
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	c9 = fs
	cF = ft
	goto o
f:
	if T == 0 {
		c9 = R
		cF = I
		goto o
	}
	vT = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[2])))
	vU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(vU)+64))
	if qj != 0 {
		goto cF
	}
	vV = m.Env.PyObject_Call(m, T, qi, int32(0))
	a = m.M
	cE = vV
aV:
	ql = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ql {
		goto aW
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qm
	if qm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	hP = 0
	qn = 128
	if cE == hP {
		U = R
		V = b7
		W = I
		X = hP
		Y = qn
		goto d
	}
	qo = Fn1836(m, R, cE, I+108)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qp {
		goto aX
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qq
	if qq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aX:
	if qo == 1 {
		goto cG
	}
	qr = 0
	if qo != 0 {
		r = R
		s = b7
		t = qr
		p = I
		u = hP
		v = qn
		w = qr
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(I)+108))
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = 0
	v2 = *(*int32)(unsafe.Add(a, uint32(qs)))
	fs = R
	hQ = qs
	ft = I
	hR = v2
	goto aU
aY:
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
	R = qc
	b7 = qd
	I = qe
	cD = qf
	T = qg
	goto f
p:
	if b5 == 0 {
		goto H
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < p6 {
		goto H
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = p7
	if p7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
H:
	if b3 == 0 {
		goto I
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < p8 {
		goto I
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = p9
	if p9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
I:
	if b6 == 0 {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qa = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < qa {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = qb
	if qb != 0 {
		R = bZ
		b7 = b0
		I = b1
		cD = b2
		T = b4
		goto f
	}
	qc = bZ
	qd = b0
	qe = b1
	qf = b2
	qg = b4
	qh = b6
	goto aY
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(e)+100))
	if fn == 0 {
		goto J
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < pQ {
		goto J
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = pR
	if pR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
J:
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = pS
	fo = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if fo == pS {
		goto K
	}
	pT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pT {
		goto K
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pU
	if pU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
K:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = pV
	fp = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if fp == pV {
		goto L
	}
	pW = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < pW {
		goto L
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = pX
	if pX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
L:
	pY = *(*int32)(unsafe.Add(a, uint32(bn)+92))
	fq = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = d0
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = pZ
	if fq == pZ {
		goto M
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < p0 {
		goto M
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = p1
	if p1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
M:
	if bX == 0 {
		goto N
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < p2 {
		goto N
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = p3
	if p3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	if bY == 0 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < p4 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = p5
	if p5 != 0 {
		R = bW
		b7 = bn
		I = e
		cD = c6
		T = c7
		goto f
	}
	qc = bW
	qd = bn
	qe = e
	qf = c6
	qg = c7
	qh = bY
	goto aY
i:
	pI = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	fl = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pI))) = c8
	if fl == 0 {
		goto O
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pJ {
		goto O
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pK
	if pK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
O:
	if bq == 0 {
		goto P
	}
	pL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pL {
		goto P
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pM
	if pM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
P:
	d1 = 0
	fm = 128
	if br == d1 {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	pN = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pN {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pO
	if pO != 0 {
		U = bo
		V = aG
		W = bp
		X = d1
		Y = fm
		goto d
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	pP = 0
	r = bo
	s = aG
	t = pP
	p = bp
	u = d1
	v = fm
	w = pP
	goto c
Q:
	vK = m.G31
	if aF == vK {
		goto aZ
	}
	vL = m.G30
	if aF == vL {
		goto aZ
	}
	vM = m.G5
	if aF != vM {
		goto cI
	}
aZ:
	vN = m.G31
	hN = base.B2i32(aF == vN)
cJ:
	pG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pG {
		goto a0
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pH
	if pH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a0:
	if hN < 0 {
		bo = bW
		aG = bn
		bp = e
		c8 = d0
		bq = bX
		br = bY
		goto i
	}
	if hN != 0 {
		goto cH
	}
	vP = m.Env.PyThreadState_Get(m)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+100))
	vR = *(*int32)(unsafe.Add(a, uint32(e)+104))
	vS = *(*int32)(unsafe.Add(a, uint32(e)+96))
	Fn1667(m, vP, vQ, vR, vS)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = hO
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = hO
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = hO
	bo = bW
	aG = bn
	bp = e
	c8 = d0
	bq = bX
	br = bY
	goto i
g:
	pn = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = pn
	fj = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if fj == pn {
		goto R
	}
	po = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < po {
		goto R
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = pp
	if pp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
R:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = pq
	fk = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if fk == pq {
		goto S
	}
	pr = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < pr {
		goto S
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ps
	if ps != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
S:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = pt
	pu = m.G1
	Fn1638(m, pu+89218, 128, pu+1586)
	a = m.M
	Fn1823(m, ap, d+100, d+104, d+96)
	a = m.M
	vu = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = vv
	vw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = vw
	c5 = m.Env.PyTuple_FromArray(m, d+48, int32(3))
	a = m.M
	if c5 == pt {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	vx = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(vx)+64))
	if pv != 0 {
		goto cK
	}
	vy = m.Env.PyObject_Call(m, ah, c5, int32(0))
	a = m.M
	cC = vy
a1:
	px = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < px {
		goto a2
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = py
	if py != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	pz = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < pz {
		goto a3
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = pA
	if pA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a3:
	if cC == 0 {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	pB = Fn1836(m, ag, cC, d+108)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pC {
		goto a4
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pD
	if pD != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
a4:
	if pB == 1 {
		goto cL
	}
	if pB != 0 {
		bo = ag
		aG = ap
		bp = d
		c8 = aq
		bq = ar
		br = as
		goto i
	}
	vF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = pE
	bW = ag
	bn = ap
	aF = vF
	e = d
	c6 = H
	d0 = aq
	c7 = pE
	bX = ar
	bY = as
	goto Q
e:
	fi = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if fi == 0 {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	pl = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < pl {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = pm
	if pm != 0 {
		ag = A
		ap = B
		d = q
		H = C
		aq = D
		ah = E
		ar = F
		as = G
		goto g
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	ag = A
	ap = B
	d = q
	H = C
	aq = D
	ah = E
	ar = F
	as = G
	goto g
a5:
	*(*int32)(unsafe.Add(a, uint32(dZ)+100)) = 0
	if 1073741823 < hM {
		bZ = fb
		b0 = fc
		b1 = dZ
		b2 = fd
		b3 = fe
		b4 = ff
		b5 = fg
		b6 = fh
		goto p
	}
	pk = hM + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = pk
	if pk != 0 {
		bZ = fb
		b0 = fc
		b1 = dZ
		b2 = fd
		b3 = fe
		b4 = ff
		b5 = fg
		b6 = fh
		goto p
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
	bZ = fb
	b0 = fc
	b1 = dZ
	b2 = fd
	b3 = fe
	b4 = ff
	b5 = fg
	b6 = fh
	goto p
h:
	if S == 0 {
		bZ = Q
		b0 = aE
		b1 = y
		b2 = z
		b3 = al
		b4 = am
		b5 = an
		b6 = ao
		goto p
	}
	vj = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[2])))
	vk = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(vk)+64))
	if pa != 0 {
		goto cM
	}
	vl = m.Env.PyObject_Call(m, S, o9, int32(0))
	a = m.M
	cB = vl
a6:
	pc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < pc {
		goto a7
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = pd
	if pd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	if cB == 0 {
		A = Q
		B = aE
		q = y
		C = z
		D = al
		E = am
		F = an
		G = ao
		goto e
	}
	pe = Fn1836(m, Q, cB, y+108)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < pf {
		goto a8
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pg
	if pg != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a8:
	if pe == 1 {
		goto cN
	}
	if pe != 0 {
		A = Q
		B = aE
		q = y
		C = z
		D = al
		E = am
		F = an
		G = ao
		goto e
	}
	ph = *(*int32)(unsafe.Add(a, uint32(y)+108))
	*(*int32)(unsafe.Add(a, uint32(y)+108)) = 0
	vs = *(*int32)(unsafe.Add(a, uint32(ph)))
	fb = Q
	fc = aE
	hL = ph
	dZ = y
	fd = z
	hM = vs
	fe = al
	ff = am
	fg = an
	fh = ao
	goto a5
a9:
	m.Env.X_Py_Dealloc(m, o8)
	a = m.M
	Q = oZ
	aE = o0
	y = o1
	z = o2
	al = o3
	am = o4
	an = o5
	ao = o6
	S = o7
	goto h
cO:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e6 == 0 {
		goto T
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < oJ {
		goto T
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = oK
	if oK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
T:
	oL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oL
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e7 == oL {
		goto U
	}
	oM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < oM {
		goto U
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = oN
	if oN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
U:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = oO
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e8 == oO {
		goto V
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < oP {
		goto V
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = oQ
	if oQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
V:
	oR = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	e9 = *(*int32)(unsafe.Add(a, uint32(oR)))
	*(*int32)(unsafe.Add(a, uint32(oR))) = dY
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oS
	if e9 == oS {
		goto W
	}
	oT = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < oT {
		goto W
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = oU
	if oU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
W:
	if bU == 0 {
		goto X
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < oV {
		goto X
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = oW
	if oW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	if bV == 0 {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < oX {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oY
	if oY != 0 {
		Q = l0
		aE = bd
		y = b
		z = c
		al = bQ
		am = bR
		an = bS
		ao = bT
		S = c3
		goto h
	}
	oZ = l0
	o0 = bd
	o1 = b
	o2 = c
	o3 = bQ
	o4 = bR
	o5 = bS
	o6 = bT
	o7 = c3
	o8 = bV
	goto a9
j:
	oC = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	e5 = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = c4
	if e5 == 0 {
		goto Y
	}
	oD = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < oD {
		goto Y
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = oE
	if oE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
Y:
	if bl == 0 {
		goto Z
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oF {
		goto Z
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oG
	if oG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Z:
	if bm == 0 {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oH {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oI
	if oI != 0 {
		A = be
		B = aD
		q = bf
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		goto e
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	A = be
	B = aD
	q = bf
	C = bg
	D = bh
	E = bi
	F = bj
	G = bk
	goto e
aa:
	va = m.G31
	if aC == va {
		goto ba
	}
	vb = m.G30
	if aC == vb {
		goto ba
	}
	vc = m.G5
	if aC != vc {
		goto cP
	}
ba:
	vd = m.G31
	hJ = base.B2i32(aC == vd)
cQ:
	oz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < oz {
		goto bb
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oA
	if oA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bb:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB
	if hJ < oB {
		be = l0
		aD = bd
		bf = b
		bg = c
		bh = bQ
		c4 = dY
		bi = bR
		bj = bS
		bk = bT
		bl = bU
		bm = bV
		goto j
	}
	if hJ != 0 {
		goto cO
	}
	vf = m.Env.PyThreadState_Get(m)
	a = m.M
	vg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	vh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	vi = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1667(m, vf, vg, vh, vi)
	a = m.M
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hK
	be = l0
	aD = bd
	bf = b
	bg = c
	bh = bQ
	c4 = dY
	bi = bR
	bj = bS
	bk = bT
	bl = bU
	bm = bV
	goto j
b:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if e2 == 0 {
		goto ab
	}
	oh = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < oh {
		goto ab
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = oi
	if oi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ab:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e3 == 0 {
		goto ac
	}
	oj = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < oj {
		goto ac
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = ok
	if ok != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ac:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e4 == 0 {
		goto ad
	}
	ol = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < ol {
		goto ad
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = om
	if om != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ad:
	on = m.G1
	Fn1638(m, on+89218, P, on+1586)
	a = m.M
	Fn1823(m, g, b+96, b+104, b+100)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uU
	uV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uW
	c2 = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if c2 == 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	uX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	oo = *(*int32)(unsafe.Add(a, uint32(uX)+64))
	if oo != 0 {
		goto cR
	}
	uY = m.Env.PyObject_Call(m, f, c2, int32(0))
	a = m.M
	hI = uY
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	oq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oq {
		goto bd
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = or
	if or != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	os = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < os {
		goto be
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ot
	if ot != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
be:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dX == 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	ou = Fn1836(m, l0, dX, b+108)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < ov {
		goto bf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ow
	if ow != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if ou == 1 {
		goto cS
	}
	if ou != 0 {
		be = l0
		aD = g
		bf = b
		bg = c
		bh = h
		c4 = i
		bi = j
		bj = k
		bk = l
		bl = n
		bm = o
		goto j
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ox
	bd = g
	aC = u5
	bQ = h
	dY = i
	bR = j
	bS = k
	bT = l
	c3 = ox
	bU = n
	bV = o
	goto aa
q:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n7 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < n7 {
		dW = hH
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = n7 + 1
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dW = uQ
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dQ
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e1 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < n8 {
		goto ae
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = n9
	if n9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	uR = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[3])))
	if oa == 0 {
		goto cU
	}
	ob = m.G1
	oc = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[3]))) = oc
	od = *(*int32)(unsafe.Add(a, uint32(ob+929412+oc<<2+1352)))
	m.Env.X_Py_NewReference(m, od)
	a = m.M
	fu = od
	goto aT
bg:
	if 1073741823 < hG {
		dO = eT
		dP = eU
		dQ = eV
		dR = eW
		dS = eX
		dT = eY
		dU = eZ
		dV = e0
		goto q
	}
	n6 = hG + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = n6
	if n6 != 0 {
		dO = eT
		dP = eU
		dQ = eV
		dR = eW
		dS = eX
		dT = eY
		dU = eZ
		dV = e0
		goto q
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	dO = eT
	dP = eU
	dQ = eV
	dR = eW
	dS = eX
	dT = eY
	dU = eZ
	dV = e0
	goto q
r:
	if ak == 0 {
		dO = a5
		dP = a6
		dQ = a7
		dR = a8
		dS = a9
		dT = ba
		dU = bb
		dV = bc
		goto q
	}
	uF = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[2])))
	uG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(uG)+64))
	if nU != 0 {
		goto cV
	}
	uH = m.Env.PyObject_Call(m, ak, nT, int32(0))
	a = m.M
	bP = uH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	nW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nW {
		goto bi
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nX
	if nX != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bi:
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nY
	nZ = 129
	if bP == nY {
		g = l1
		P = nZ
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		f = ba
		n = bb
		o = bc
		goto b
	}
	n0 = Fn1836(m, l0, bP, b+108)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < n1 {
		goto bj
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = n2
	if n2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if n0 == 1 {
		goto cW
	}
	if n0 != 0 {
		g = l1
		P = nZ
		h = a5
		i = a6
		j = a7
		k = a8
		l = a9
		f = ba
		n = bb
		o = bc
		goto b
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	uO = *(*int32)(unsafe.Add(a, uint32(n3)))
	hF = n3
	hG = uO
	eT = a5
	eU = a6
	eV = a7
	eW = a8
	eX = a9
	eY = ba
	eZ = bb
	e0 = bc
	goto bg
cX:
	if cy == 0 {
		goto af
	}
	nD = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nD {
		goto af
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nE
	if nE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
af:
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = nF
	if cz == nF {
		goto ag
	}
	nG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nG {
		goto ag
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nH
	if nH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ag:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nI
	if cA == nI {
		goto ah
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < nJ {
		goto ah
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = nK
	if nK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ah:
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eP = *(*int32)(unsafe.Add(a, uint32(nL)))
	uE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nL))) = uE
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nM
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eP == nM {
		goto ai
	}
	nN = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < nN {
		goto ai
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = nO
	if nO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ai:
	if eR == 0 {
		goto aj
	}
	nP = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nP {
		goto aj
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nQ
	if nQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
aj:
	if eQ == 0 {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	nR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < nR {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = nS
	if nS != 0 {
		ak = c1
		a5 = bH
		a6 = bI
		a7 = bJ
		a8 = bK
		a9 = bL
		ba = bM
		bb = bN
		bc = bO
		goto r
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	ak = c1
	a5 = bH
	a6 = bI
	a7 = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = bN
	bc = bO
	goto r
k:
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(nw)))
	uD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(nw))) = uD
	eM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eL == 0 {
		goto ak
	}
	nx = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < nx {
		goto ak
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = ny
	if ny != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ak:
	if eN == 0 {
		goto al
	}
	nz = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nz {
		goto al
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = nA
	if nA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
al:
	eO = 129
	if eM == 0 {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	nB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < nB {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = nC
	if nC != 0 {
		g = l1
		P = eO
		h = aX
		i = aY
		j = aZ
		k = a0
		l = a1
		f = a2
		n = a3
		o = a4
		goto b
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	g = l1
	P = eO
	h = aX
	i = aY
	j = aZ
	k = a0
	l = a1
	f = a2
	n = a3
	o = a4
	goto b
am:
	ux = m.G31
	if aB == ux {
		goto bk
	}
	uy = m.G30
	if aB == uy {
		goto bk
	}
	uz = m.G5
	if aB != uz {
		goto cY
	}
bk:
	uA = m.G31
	hD = base.B2i32(aB == uA)
cZ:
	nt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nt {
		goto bl
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nu
	if nu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	nv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nv
	if hD < nv {
		aX = bH
		aY = bI
		aZ = bJ
		a0 = bK
		a1 = bL
		a2 = bM
		a3 = bN
		a4 = bO
		goto k
	}
	if hD != 0 {
		goto cX
	}
	uC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn1667(m, uC, cy, cz, cA)
	a = m.M
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hE
	aX = bH
	aY = bI
	aZ = bJ
	a0 = bK
	a1 = bL
	a2 = bM
	a3 = bN
	a4 = bO
	goto k
an:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if eI == 0 {
		goto ao
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < m5 {
		goto ao
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = m6
	if m6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
ao:
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m7
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eJ == m7 {
		goto ap
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < m8 {
		goto ap
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = m9
	if m9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
ap:
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = na
	if cY == na {
		goto aq
	}
	nb = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nb {
		goto aq
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nc
	if nc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aq:
	if cX == 0 {
		goto ar
	}
	nd = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nd {
		goto ar
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ne
	if ne != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ar:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if eK == 0 {
		goto as
	}
	nf = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nf {
		goto as
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = ng
	if ng != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
as:
	nh = m.G1
	Fn1638(m, nh+89218, hz, nh+1586)
	a = m.M
	Fn1823(m, l1, b+100, b+104, b+96)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hC
	cZ = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if cZ == 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	uk = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(uk)+64))
	if ni != 0 {
		goto c0
	}
	ul = m.Env.PyObject_Call(m, c0, cZ, int32(0))
	a = m.M
	bG = ul
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	nk = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nk {
		goto bn
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nl
	if nl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nm {
		goto bo
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nn
	if nn != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bo:
	if bG == 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	no = Fn1836(m, l0, bG, b+108)
	a = m.M
	np = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < np {
		goto bp
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nq
	if nq != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if no == 1 {
		goto c1
	}
	if no != 0 {
		aX = aM
		aY = aN
		aZ = aO
		a0 = aP
		a1 = aQ
		a2 = aR
		a3 = aS
		a4 = aT
		goto k
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nr
	aB = us
	c1 = nr
	cy = hA
	bH = aM
	bI = aN
	cz = hB
	bJ = aO
	bK = aP
	bL = aQ
	bM = aR
	cA = hC
	bN = aS
	bO = aT
	goto am
s:
	cX = dM
	cY = 0
	hz = dN
	goto an
bq:
	dM = 0
	dN = 131
	goto s
t:
	dM = 0
	dN = dL
	goto s
u:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	m3 = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < m3 {
		goto br
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = m4
	if m4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = l1
	P = 129
	h = dD
	i = dE
	j = dF
	k = dG
	l = dH
	f = dI
	n = dJ
	o = dK
	goto b
c2:
	ui = m.G4
	uj = *(*int32)(unsafe.Add(a, uint32(ui)))
	m.Env.PyErr_SetObject(m, uj, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = au
	dE = aI
	dF = av
	dG = aw
	dH = ax
	dI = ay
	dJ = aJ
	dK = aK
	goto u
z:
	lD = b + 52
	tp = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	he = tp
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(he)))
	if cv == 0 {
		goto c4
	}
	tq = m.G5
	if cv != tq {
		goto c5
	}
c4:
	lE = *(*int32)(unsafe.Add(a, uint32(he)+4))
	if lE != 0 {
		he = lE
		goto c3
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hf
	lH = hf
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lH
	ts = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[4])))
	lI = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < lI {
		lJ = hh
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = lI + 1
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[4])))
	lJ = tu
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lJ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	hi = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hi {
		lL = hi
		goto c8
	}
	lK = hi + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = lK
	lL = lK
c8:
	tv = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if tv < 1 {
		hv = cR
		hw = lL
		goto bs
	}
	lM = cR
	hj = 16
	lN = 0
c9:
	hk = *(*int32)(unsafe.Add(a, uint32(lM+hj)))
	lO = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < lO {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hk))) = lO + 1
da:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hk
	if eC == 0 {
		goto at
	}
	lP = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lP {
		goto at
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lQ
	if lQ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lR {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = lR + 1
db:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if eD == 0 {
		goto au
	}
	lS = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lS {
		goto au
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = lT
	if lT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
au:
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	tw = m.G36
	tx = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[5])))
	if lU != tw {
		goto dc
	}
	hl = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if hl&1 == 0 {
		goto dd
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < lV {
		hm = cS
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = lV + 1
	hm = cS
bt:
	l3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l3 {
		goto bu
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = l4
	if l4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bu:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hm
	l6 = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[6])))
	hn = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[7])))
	tI = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	dx = m.Env.X_PyDict_GetItem_KnownHash(m, tH, hn, tI)
	a = m.M
	if dx == l5 {
		goto de
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < l7 {
		aU = dx
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = l7 + 1
	aU = dx
bv:
	tM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	tN = m.G43
	if tM == tN {
		goto df
	}
	me = -2147483647
	dy = aU
	cT = 0
	mf = lD
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cT
	tO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tO
	aA = Fn1636(m, dy, mf, me)
	a = m.M
	if cT == 0 {
		goto av
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mg {
		goto av
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mh
	if mh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
av:
	mi = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mi {
		goto bw
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = mj
	if mj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bw:
	dz = 131
	if aA == 0 {
		dL = dz
		goto t
	}
	tP = m.G31
	if aA == tP {
		goto bx
	}
	tQ = m.G30
	if aA == tQ {
		goto bx
	}
	tR = m.G5
	if aA != tR {
		goto dh
	}
bx:
	tS = m.G31
	mm = base.B2i32(aA == tS)
di:
	mn = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mn {
		goto by
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mo
	if mo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
by:
	if mm == 0 {
		goto dj
	}
	mp = m.G1
	tT = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[6])))
	hq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[8])))
	tU = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, tT, hq, tU)
	a = m.M
	if dA == 0 {
		goto dk
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mq {
		aV = dA
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = mq + 1
	aV = dA
bz:
	tY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	tZ = m.G43
	if tY == tZ {
		goto dl
	}
	dB = aV
	mx = -2147483647
	cU = 0
	my = lD
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t0
	mz = Fn1636(m, dB, my, mx)
	a = m.M
	if cU == 0 {
		goto aw
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mA {
		goto aw
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mB
	if mB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aw:
	mC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mC {
		goto bA
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mD
	if mD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bA:
	if mz != 0 {
		ht = mz
		goto ax
	}
	dL = dz
	goto t
bB:
	if 1073741823 < hd {
		aM = eu
		aN = ev
		aO = ew
		aP = ex
		aQ = ey
		aR = ez
		aS = eA
		aT = eB
		goto z
	}
	lC = hd + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = lC
	if lC != 0 {
		aM = eu
		aN = ev
		aO = ew
		aP = ex
		aQ = ey
		aR = ez
		aS = eA
		aT = eB
		goto z
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	aM = eu
	aN = ev
	aO = ew
	aP = ex
	aQ = ey
	aR = ez
	aS = eA
	aT = eB
	goto z
bC:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ld
	tk = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lf = *(*int32)(unsafe.Add(a, uint32(le)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[9])))
	ct = m.Env.X_PyType_Lookup(m, lf, lg)
	a = m.M
	if ct == ld {
		goto c2
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+136))
	if li != 0 {
		goto dn
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lj {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = lj + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	cu = ct
	lk = lh
dp:
	tm = m.G43
	if lk == tm {
		goto dq
	}
	dw = cu
	cP = 0
	lp = b + 52
	lq = -2147483648
dr:
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = Fn1636(m, dw, lp, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cQ
	if cP == lr {
		goto ay
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ls {
		goto ay
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = lt
	if lt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	lu = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lu {
		goto bD
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = lv
	if lv != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bD:
	lw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lw
	if cQ == lw {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	lx = Fn1836(m, l0, cQ, b+108)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ly {
		goto bE
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lz
	if lz != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if lx == 1 {
		goto ds
	}
	if lx != 0 {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	tn = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = hb
	hd = tn
	eu = au
	ev = aI
	ew = av
	ex = aw
	ey = ax
	ez = ay
	eA = aJ
	eB = aK
	goto bB
dt:
	ti = m.G4
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	m.Env.PyErr_SetObject(m, tj, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = l1
	P = 129
	h = au
	i = aI
	j = av
	k = aw
	l = ax
	f = ay
	n = aJ
	o = aK
	goto b
A:
	g9 = 0
	ha = 128
	k9 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < k9 {
		U = l0
		V = l1
		W = b
		X = g9
		Y = ha
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = la
	if la != 0 {
		U = l0
		V = l1
		W = b
		X = g9
		Y = ha
		goto d
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	lb = 0
	r = l0
	s = l1
	t = lb
	p = b
	u = g9
	v = ha
	w = lb
	goto c
cE:
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	if l2 != 0 {
		goto du
	}
	qy = 0
	goto aS
cD:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fF
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	th = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fF
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fF
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = tf
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = th
	if l2 == 0 {
		bo = l0
		aG = l1
		bp = b
		c8 = g6
		bq = g7
		br = g8
		goto i
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k6 {
		bW = l0
		bn = l1
		aF = l2
		e = b
		c6 = c
		d0 = g6
		c7 = k5
		bX = g7
		bY = g8
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k6 + 1
	bW = l0
	bn = l1
	aF = l2
	e = b
	c6 = c
	d0 = g6
	c7 = k5
	bX = g7
	bY = g8
	goto Q
dv:
	td = m.G4
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	m.Env.PyErr_SetObject(m, te, jO)
	a = m.M
	A = l0
	B = l1
	q = b
	C = c
	D = ac
	E = N
	F = ad
	G = ae
	goto e
v:
	k3 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k3 {
		A = l0
		B = l1
		q = b
		C = c
		D = co
		E = cp
		F = cq
		G = cr
		goto e
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k4
	if k4 != 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = co
		E = cp
		F = cq
		G = cr
		goto e
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	A = l0
	B = l1
	q = b
	C = c
	D = co
	E = cp
	F = cq
	G = cr
	goto e
dw:
	tb = m.G4
	tc = *(*int32)(unsafe.Add(a, uint32(tb)))
	m.Env.PyErr_SetObject(m, tc, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = ac
	cp = N
	cq = ad
	cr = ae
	cs = bw
	goto v
cC:
	hU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = hU
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = hU
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = hU
	if l2 == 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = g5
		E = g3
		F = g2
		G = g4
		goto e
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k1 < 1073741824 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bZ = l0
	b0 = l1
	b1 = b
	b2 = c
	b3 = g5
	b4 = g3
	b5 = g2
	b6 = g4
	goto p
cB:
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fE
	gV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fE
	gW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fE
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s9
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dv
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dv
	ta = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ta
	if l2 == dv {
		be = l0
		aD = l1
		bf = b
		bg = c
		bh = gW
		c4 = g0
		bi = gV
		bj = gX
		bk = gY
		bl = gZ
		bm = g1
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k0 {
		bd = l1
		aC = l2
		bQ = gW
		dY = g0
		bR = gV
		bS = gX
		bT = gY
		c3 = kZ
		bU = gZ
		bV = g1
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k0 + 1
	bd = l1
	aC = l2
	bQ = gW
	dY = g0
	bR = gV
	bS = gX
	bT = gY
	c3 = kZ
	bU = gZ
	bV = g1
	goto aa
cA:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	by = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fD
	bz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fD
	bB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fD
	bD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fD
	if l2 != 0 {
		goto dy
	}
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	Fn1613(m, cm)
	a = m.M
	Fn1613(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
	Fn1613(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	Fn1849(m, cl, b+88, b+76, b+72)
	a = m.M
	Fn1823(m, cl, b+92, b+80, b+84)
	a = m.M
	sJ = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[10])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sK = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if kz == cm {
		goto dz
	}
	sL = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, gR, ky)
	a = m.M
	az = sL
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	if az == 0 {
		goto bF
	}
	kA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kA {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = kA + 1
dB:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[11])))
	dt = m.Env.PyObject_VectorcallMethod(m, sO, b+48, int32(-2147483647), gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dt
	Fn1613(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gS
	kB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kB {
		goto bG
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kC
	if kC != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bG:
	kD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kD
	if dt == kD {
		goto bF
	}
	kE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < kE {
		goto bH
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = kF
	if kF != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bH:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cn
	sP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1842(m, cl, sP, sQ, sR)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1667(m, cl, sS, sT, sU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	g = cl
	P = 136
	h = bA
	i = bE
	j = by
	k = bx
	l = bz
	f = bC
	n = bB
	o = bD
	goto b
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fC
	gL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kv
	gM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fC
	gO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fC
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sI
	if l2 != 0 {
		goto dC
	}
	g = l1
	P = 129
	h = gL
	i = gO
	j = gK
	k = gJ
	l = gN
	f = gM
	n = gP
	o = gQ
	goto b
cy:
	gx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fB
	gz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = fB
	gB = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = fB
	gD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gA
	gF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aL
	gG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	gH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aL
	gI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	sD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sG
	if l2 == aL {
		aX = gB
		aY = gG
		aZ = gz
		a0 = gC
		a1 = gE
		a2 = gD
		a3 = gF
		a4 = gH
		goto k
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ku {
		aB = l2
		c1 = gI
		cy = gx
		bH = gB
		bI = gG
		cz = gy
		bJ = gz
		bK = gC
		bL = gE
		bM = gD
		cA = gA
		bN = gF
		bO = gH
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ku + 1
	aB = l2
	c1 = gI
	cy = gx
	bH = gB
	bI = gG
	cz = gy
	bJ = gz
	bK = gC
	bL = gE
	bM = gD
	cA = gA
	bN = gF
	bO = gH
	goto am
cx:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fA = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fA
	gr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kr
	gs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fA
	gu = *(*int32)(unsafe.Add(a, uint32(c)+68))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = fA
	gw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sC
	if l2 == kr {
		dD = gr
		dE = gu
		dF = gq
		dG = gp
		dH = gt
		dI = gs
		dJ = gv
		dK = gw
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	ks = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ks {
		aM = gr
		aN = gu
		aO = gq
		aP = gp
		aQ = gt
		aR = gs
		aS = gv
		aT = gw
		goto z
	}
	kt = ks + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kt
	hc = l2
	hd = kt
	eu = gr
	ev = gu
	ew = gq
	ex = gp
	ey = gt
	ez = gs
	eA = gv
	eB = gw
	goto bB
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < kg {
		goto bI
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = kh
	if kh != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gk = sx
dD:
	cj = *(*int32)(unsafe.Add(a, uint32(gk)))
	if cj == 0 {
		goto dE
	}
	sy = m.G5
	if cj != sy {
		goto dF
	}
dE:
	ki = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	if ki != 0 {
		gk = ki
		goto dD
	}
	gl = 0
	aI = gl
	aJ = gl
	aK = gl
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gj
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kl
	sA = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[12])))
	ck = m.Env.X_PyType_Lookup(m, kn, ko)
	a = m.M
	if ck == kl {
		goto dt
	}
	sB = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(sB)+136))
	if kp != 0 {
		goto dH
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kq {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kq + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	lc = ck
	goto bC
cw:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = hT
	gf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = hT
	gh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ge
	if l2 == 0 {
		co = gf
		cp = gd
		cq = gg
		cr = gi
		cs = gh
		goto v
	}
	kf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kf {
		gj = l2
		ds = ge
		au = gf
		av = gd
		aw = gg
		ax = gi
		ay = gh
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kf + 1
	gj = l2
	ds = ge
	au = gf
	av = gd
	aw = gg
	ax = gi
	ay = gh
	goto az
B:
	jw = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	f5 = sd
dJ:
	ce = *(*int32)(unsafe.Add(a, uint32(f5)))
	if ce == 0 {
		goto dK
	}
	se = m.G5
	if ce != se {
		goto dL
	}
dK:
	jx = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	if jx != 0 {
		f5 = jx
		goto dJ
	}
	f6 = 0
	ac = f6
	ad = f6
	ae = f6
dM:
	jA = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[6])))
	f8 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[13])))
	sh = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, sg, f8, sh)
	a = m.M
	if do == 0 {
		goto dN
	}
	jB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jB {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = jB + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	bu = do
dP:
	sl = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	sm = m.G43
	if sl == sm {
		goto dQ
	}
	bv = 0
	cf = bu
	el = jw
	em = -2147483648
aA:
	jH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	sn = Fn1636(m, cf, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sn
	if bv == jH {
		goto aB
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jI {
		goto aB
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jJ
	if jJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aB:
	jK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jK {
		goto bJ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jL
	if jL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bJ:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jM
	dq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dq == jM {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	so = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[12])))
	cg = m.Env.X_PyType_Lookup(m, jN, jO)
	a = m.M
	if cg == 0 {
		goto dv
	}
	sp = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(sp)+136))
	if jP != 0 {
		goto dR
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jQ {
		bw = cg
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = jQ + 1
	bw = cg
bK:
	sq = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[9])))
	ch = m.Env.X_PyType_Lookup(m, jS, jT)
	a = m.M
	if ch == 0 {
		goto dw
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+136))
	if jV != 0 {
		goto dS
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jW {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jW + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = ch
	jX = jU
dU:
	ss = m.G43
	if jX == ss {
		goto dV
	}
	dr = ci
	cL = 0
	j2 = jw
	j3 = -2147483648
dW:
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = Fn1636(m, dr, j2, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	if cL == j4 {
		goto aC
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j5 {
		goto aC
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j6
	if j6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aC:
	j7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < j7 {
		goto bL
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = j8
	if j8 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bL:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j9
	if cM == j9 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	ka = Fn1836(m, l0, cM, b+108)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kb {
		goto bM
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kc
	if kc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ka == 1 {
		goto dX
	}
	if ka != 0 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	st = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	su = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gj = st
	ds = su
	au = ac
	av = N
	aw = ad
	ax = ae
	ay = bw
	goto az
bN:
	if 1073741823 < f4 {
		N = ek
		goto B
	}
	jv = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = jv
	if jv != 0 {
		N = ek
		goto B
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
	N = ek
	goto B
cv:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	js = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = js
	if l2 == js {
		cO = f2
		goto A
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jt {
		N = f2
		goto B
	}
	ju = jt + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ju
	f3 = l2
	f4 = ju
	ek = f2
	goto bN
cu:
	qV = m.G5
	if l2 == qV {
		goto dY
	}
	fG = 0
	hV = 96
	if l2 == fG {
		U = l0
		V = l1
		W = b
		X = fG
		Y = hV
		goto d
	}
	qW = m.G1
	qX = m.G10
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	m.Env.PyErr_SetString(m, qY, qW+34790)
	a = m.M
	hW = 0
	r = l0
	s = l1
	t = hW
	p = b
	u = fG
	v = hV
	w = hW
	goto c
dY:
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+8))
	if q0 != 0 {
		goto dZ
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q2
	q3 = m.G25
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	db = Fn1636(m, q4, b+52, -2147483647)
	a = m.M
	Fn1613(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fH
	if db != 0 {
		goto d0
	}
	da = l0
	d5 = l1
	cG = b
	d6 = 109
	goto l
dZ:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h1
	h2 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[6])))
	fI = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[15])))
	q6 = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	dc = m.Env.X_PyDict_GetItem_KnownHash(m, q5, fI, q6)
	a = m.M
	if dc == h1 {
		goto d1
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < h3 {
		Z = dc
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = h3 + 1
	Z = dc
bO:
	h6 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[6])))
	fJ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[16])))
	rb = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	dd = m.Env.X_PyDict_GetItem_KnownHash(m, ra, fJ, rb)
	a = m.M
	if dd == 0 {
		goto d2
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < h7 {
		ai = dd
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = h7 + 1
	ai = dd
bP:
	ia = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[6])))
	fK = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[17])))
	rg = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, rf, fK, rg)
	a = m.M
	if de == 0 {
		goto d3
	}
	ib = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ib {
		aH = de
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ib + 1
	aH = de
bQ:
	ie = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(ie)+56))
	if ih == 0 {
		goto bR
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	if ii == 0 {
		goto bR
	}
	rk = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, ai, aH)
	a = m.M
	at = rk
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	d9 = 111
	if at == 0 {
		r = l0
		s = l1
		t = ai
		p = b
		u = aH
		v = d9
		w = Z
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ij {
		goto bT
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ik
	if ik != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bT:
	il = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < il {
		goto bU
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = im
	if im != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	in = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	io = *(*int32)(unsafe.Add(a, uint32(in)+52))
	ip = *(*int32)(unsafe.Add(a, uint32(in)+56))
	if ip == 0 {
		goto bV
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if iq == 0 {
		goto bV
	}
	ro = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, Z, at)
	a = m.M
	aa = ro
bW:
	if aa != 0 {
		goto d4
	}
	qB = 0
	qC = d9
	goto aP
d0:
	hX = 0
	Fn1672(m, db, hX, hX)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hY {
		goto bX
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = hZ
	if hZ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bX:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h0
	fv = 109
	fw = h0
	goto y
d1:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto d5
	}
	q7 = m.G11
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = m.Env.PyErr_GivenExceptionMatches(m, h4, q8)
	a = m.M
	if q9 == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	h5 = Fn1641(m, fI)
	a = m.M
	if h5 == 0 {
		goto G
	}
	Z = h5
	goto bO
d2:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto d6
	}
	rc = m.G11
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_GivenExceptionMatches(m, h8, rd)
	a = m.M
	if re == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	h9 = Fn1641(m, fJ)
	a = m.M
	if h9 == 0 {
		goto aQ
	}
	ai = h9
	goto bP
d3:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto d7
	}
	rh = m.G11
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.Env.PyErr_GivenExceptionMatches(m, ic, ri)
	a = m.M
	if rj == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	id = Fn1641(m, fK)
	a = m.M
	if id == 0 {
		goto aR
	}
	aH = id
	goto bQ
bR:
	if ig == 0 {
		goto d8
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ig)+12))
	if rl != 0 {
		rm = Fn1845(m, ai, aH)
		a = m.M
		at = rm
		goto bS
	}
d8:
	rn = Fn1846(m, ai, aH)
	a = m.M
	at = rn
	goto bS
bV:
	if io == 0 {
		goto d9
	}
	rp = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if rp != 0 {
		rq = Fn1845(m, Z, at)
		a = m.M
		aa = rq
		goto bW
	}
d9:
	rr = Fn1846(m, Z, at)
	a = m.M
	aa = rr
	goto bW
d4:
	ir = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ir {
		goto bY
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = is
	if is != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bY:
	it = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < it {
		goto bZ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iu
	if iu != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bZ:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fL
	rs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iv = *(*int32)(unsafe.Add(a, uint32(rs)+8))
	if iv == -1 {
		d2 = fL
		d3 = aa
		d4 = d9
		goto n
	}
	fM = m.Env.PyLong_FromSsize_t(m, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fM
	if fM == 0 {
		d2 = fL
		d3 = aa
		d4 = d9
		goto n
	}
	rt = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ru = m.G43
	if rt == ru {
		goto ea
	}
	iA = 0
	df = aa
	iB = -2147483647
	iC = b + 52
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iA
	rv = Fn1636(m, df, iC, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rv
	eb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eb == 0 {
		goto aD
	}
	iD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iD {
		goto aD
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = iE
	if iE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iF = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < iF {
		goto b0
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = iG
	if iG != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iH {
		goto b1
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = iI
	if iI != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b1:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x != 0 {
		goto ec
	}
	fv = 111
	fw = 0
	goto y
ea:
	ea = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ea
	fN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iw {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iw + 1
ed:
	ix = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < ix {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = ix + 1
ee:
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		goto b2
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b2:
	iA = ea
	df = fN
	iB = 2
	iC = b + 48
	goto eb
ec:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	rw = m.G21
	if iJ == rw {
		goto ef
	}
	rx = m.G20
	if iJ != rx {
		goto eg
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iK != 2 {
		dg = iK
		goto b3
	}
	iL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iM {
		iN = iL
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iM + 1
	ry = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iN = ry
eh:
	ec = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < iO {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = iO + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ec
	di = fP
	dj = ec
b4:
	iW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iW {
		ef = di
		eg = dj
		goto aE
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iX
	if iX != 0 {
		ef = di
		eg = dj
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ef = di
	eg = dj
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ef
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eh
	fW = m.Env.PyList_New(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fW
	if fW != 0 {
		goto ej
	}
	fv = 112
	fw = eh
	goto y
eg:
	ab = m.Env.PyObject_GetIter(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	ee = 111
	if ab != 0 {
		goto ek
	}
	fR = 0
	r = l0
	s = l1
	t = fR
	p = b
	u = fR
	v = ee
	w = fR
	goto c
el:
	ed = *(*int32)(unsafe.Add(a, uint32(x)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iU {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iU + 1
em:
	dh = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	iV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < iV {
		di = ed
		dj = dh
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = iV + 1
	di = ed
	dj = dh
	goto b4
b3:
	if dg < 3 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	rz = m.G1
	rA = m.G25
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = m.Env.PyErr_Format(m, rB, rz+124907, b)
	a = m.M
	goto G
ef:
	iP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iP == 2 {
		goto el
	}
	dg = iP
	goto b3
en:
	fQ = 0
	iQ = 111
	if dg < fQ {
		U = l0
		V = l1
		W = b
		X = fQ
		Y = iQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	iR = m.G1
	if dg != 0 {
		goto eo
	}
	iS = 30796
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iR + iS
	rD = m.G25
	rE = *(*int32)(unsafe.Add(a, uint32(rD)))
	rF = m.Env.PyErr_Format(m, rE, iR+60307, b+16)
	a = m.M
	iT = 0
	r = l0
	s = l1
	t = iT
	p = b
	u = fQ
	v = iQ
	w = iT
	goto c
eo:
	iS = 125401
	goto ep
ek:
	iY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iY {
		goto b5
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iZ
	if iZ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b5:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	rG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(rG)+112))
	cH = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if cH == fS {
		i0 = fS
		goto eq
	}
	fU = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fU
	if fU != 0 {
		goto er
	}
	i0 = 1
eq:
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i1 {
		goto b6
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i2
	if i2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fV
	rH = Fn1847(m)
	a = m.M
	if rH != 0 {
		d2 = fV
		d3 = cH
		d4 = ee
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i0
	i3 = m.G1
	if cH != 0 {
		goto es
	}
	i4 = 30796
et:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i3 + i4
	rI = m.G25
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, i3+60307, b+32)
	a = m.M
	d2 = fV
	d3 = cH
	d4 = ee
	goto n
er:
	i5 = 0
	rL = m.T0[fT].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	rM = Fn1848(m, rL)
	a = m.M
	if rM < i5 {
		d2 = i5
		d3 = cH
		d4 = ee
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < i6 {
		goto b7
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7
	if i7 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ef = cH
	eg = fU
	goto aE
es:
	i4 = 125401
	goto et
ej:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fW
	aj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	if aj == 0 {
		fv = 114
		fw = eh
		goto y
	}
	i8 = 0
	dk = 114
	i9 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[18])))
	rO = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[19])))
	rP = m.Env.PyDict_SetItem(m, aj, rN, rO)
	a = m.M
	if rP < i8 {
		U = l0
		V = l1
		W = b
		X = i8
		Y = dk
		goto d
	}
	ja = 0
	jb = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[20])))
	rR = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[21])))
	rS = m.Env.PyDict_SetItem(m, aj, rQ, rR)
	a = m.M
	if rS < ja {
		U = l0
		V = l1
		W = b
		X = ja
		Y = dk
		goto d
	}
	jc = 0
	jd = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[22])))
	rU = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[23])))
	rV = m.Env.PyDict_SetItem(m, aj, rT, rU)
	a = m.M
	if rV < jc {
		U = l0
		V = l1
		W = b
		X = jc
		Y = dk
		goto d
	}
	fX = 0
	je = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[24])))
	rX = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[17])))
	rY = m.Env.PyDict_SetItem(m, aj, rW, rX)
	a = m.M
	if rY < fX {
		U = l0
		V = l1
		W = b
		X = fX
		Y = dk
		goto d
	}
	dl = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[25])))
	r0 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[26])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[6])))
	r2 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[27])))
	ei = Fn1637(m, dl+681036, rZ, c, r0, r1, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	if ei == 0 {
		U = l0
		V = l1
		W = b
		X = fX
		Y = dk
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = aj
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dm {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm + 1
	if dm == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dm
	if dm != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ei
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r5 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[12])))
	cI = Fn1839(m, r4, r5)
	a = m.M
	if cI == ej {
		qy = ej
		goto aS
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fY
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	r8 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[9])))
	bt = Fn1839(m, r7, r8)
	a = m.M
	if bt == fY {
		cO = cI
		goto A
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	sa = m.G43
	if r9 == sa {
		goto eu
	}
	dn = bt
	f1 = fY
	jj = -2147483648
	jk = b + 52
ev:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	cJ = Fn1636(m, dn, jk, jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cJ
	Fn1613(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jm {
		goto b8
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = jn
	if jn != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b8:
	if cJ == 0 {
		cO = cI
		goto A
	}
	jo = Fn1836(m, l0, cJ, b+108)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto b9
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jq
	if jq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if jo == 1 {
		goto ew
	}
	if jo != 0 {
		cO = cI
		goto A
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	sb = *(*int32)(unsafe.Add(a, uint32(jr)))
	f3 = jr
	f4 = sb
	ek = cI
	goto bN
eu:
	fZ = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jf {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = jf + 1
ex:
	jg = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jg {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jg + 1
ey:
	jh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jh {
		goto ca
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ji
	if ji != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ca:
	dn = fZ
	f1 = f0
	jj = 1
	jk = b + 48
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cI
	Fn1660(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	sc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = sc
	goto a
dL:
	jy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jy {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jy + 1
ez:
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < jz {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = jz + 1
eA:
	sf = m.Env.PyException_GetTraceback(m, ce)
	a = m.M
	ac = ce
	ad = f7
	ae = sf
	goto dM
dN:
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC == 0 {
		goto eB
	}
	si = m.G11
	sj = *(*int32)(unsafe.Add(a, uint32(si)))
	sk = m.Env.PyErr_GivenExceptionMatches(m, jC, sj)
	a = m.M
	if sk == 0 {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	f9 = Fn1641(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f9
	if f9 == 0 {
		ag = l0
		ap = l1
		d = b
		H = c
		aq = ac
		ah = N
		ar = ad
		as = ae
		goto g
	}
	bu = f9
	goto dP
dQ:
	cK = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jD {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jD + 1
eC:
	jE = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK
	ga = 1
	gb = b + 48
	jF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jF {
		bv = dp
		cf = cK
		el = gb
		em = ga
		goto aA
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jG
	if jG != 0 {
		bv = dp
		cf = cK
		el = gb
		em = ga
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	bv = dp
	cf = cK
	el = gb
	em = ga
	goto aA
dR:
	jR = m.T0[jP].(func(*base.Module, int32, int32, int32) int32)(m, cg, dq, jN)
	a = m.M
	if jR == 0 {
		A = l0
		B = l1
		q = b
		C = c
		D = ac
		E = N
		F = ad
		G = ae
		goto e
	}
	bw = jR
	goto bK
dS:
	en = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, ch, dq, jS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = en
	if en == 0 {
		co = ac
		cp = N
		cq = ad
		cr = ae
		cs = bw
		goto v
	}
	sr = *(*int32)(unsafe.Add(a, uint32(en)+4))
	ci = en
	jX = sr
	goto dU
dV:
	eo = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	jY = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < jY {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = jY + 1
eE:
	jZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jZ {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jZ + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eo
	j0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j0 {
		goto cb
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j1
	if j1 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
cb:
	dr = eo
	cL = gc
	j2 = b + 48
	j3 = 1
	goto dW
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	sv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sv
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ep == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < kd {
		goto aG
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ke
	if ke != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	sw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = sw
	goto a
dF:
	kj = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kj {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = kj + 1
eG:
	gm = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < kk {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = kk + 1
eH:
	sz = m.Env.PyException_GetTraceback(m, cj)
	a = m.M
	aI = cj
	aJ = gm
	aK = sz
	goto dG
dH:
	gn = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, ck, km, kn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gn
	if gn != 0 {
		lc = gn
		goto bC
	}
	g = l1
	P = 129
	h = au
	i = aI
	j = av
	k = aw
	l = ax
	f = ay
	n = aJ
	o = aK
	goto b
dC:
	kw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kw {
		dO = gL
		dP = gO
		dQ = gK
		dR = gJ
		dS = gN
		dT = gM
		dU = gP
		dV = gQ
		goto q
	}
	kx = kw + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kx
	hF = l2
	hG = kx
	eT = gL
	eU = gO
	eV = gK
	eW = gJ
	eX = gN
	eY = gM
	eZ = gP
	e0 = gQ
	goto bg
bF:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1842(m, cl, s1, s2, s3)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1613(m, s4)
	a = m.M
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1613(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1613(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cN
	g = cl
	P = 138
	h = bA
	i = bE
	j = by
	k = bx
	l = bz
	f = bC
	n = bB
	o = bD
	goto b
dy:
	sV = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[10])))
	gT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	sW = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if kH == 0 {
		goto eI
	}
	sX = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, gT, kG)
	a = m.M
	af = sX
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	kI = 138
	if af == 0 {
		g = l1
		P = kI
		h = bA
		i = bE
		j = by
		k = bx
		l = bz
		f = bC
		n = bB
		o = bD
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kJ {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = kJ + 1
eK:
	kK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kK
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	du = m.Env.PyObject_VectorcallMethod(m, s0, b+48, int32(-2147483647), kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = du
	kL = *(*int32)(unsafe.Add(a, uint32(af)))
	if kL < 1073741824 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
aH:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kP
	if du == kP {
		g = l1
		P = kI
		h = bA
		i = bE
		j = by
		k = bx
		l = bz
		f = bC
		n = bB
		o = bD
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < kQ {
		goto cc
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = kR
	if kR != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cc:
	kS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kS
	if bB == kS {
		goto aI
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kT {
		goto aI
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kU
	if kU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	if bE == 0 {
		goto aJ
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kV {
		goto aJ
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = kW
	if kW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aJ:
	if bD == 0 {
		Q = l0
		aE = l1
		y = b
		z = c
		al = bA
		am = by
		an = bx
		ao = bz
		S = bC
		goto h
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kX {
		Q = l0
		aE = l1
		y = b
		z = c
		al = bA
		am = by
		an = bx
		ao = bz
		S = bC
		goto h
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kY
	if kY == 0 {
		oZ = l0
		o0 = l1
		o1 = b
		o2 = c
		o3 = bA
		o4 = by
		o5 = bx
		o6 = bz
		o7 = bC
		o8 = bD
		goto a9
	}
	Q = l0
	aE = l1
	y = b
	z = c
	al = bA
	am = by
	an = bx
	ao = bz
	S = bC
	goto h
dz:
	sM = m.Env.PyObject_GetAttr(m, gR, ky)
	a = m.M
	az = sM
	goto dA
eI:
	sY = m.Env.PyObject_GetAttr(m, gT, kG)
	a = m.M
	af = sY
	goto eJ
eL:
	gU = kL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gU
	if gU == 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kN = gU
eN:
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kO
	if kO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto aH
eM:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kM {
		goto aH
	}
	kN = kM
	goto eN
dx:
	k2 = k1 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k2
	fb = l0
	fc = l1
	hL = l2
	dZ = b
	fd = c
	hM = k2
	fe = g5
	ff = g3
	fg = g2
	fh = g4
	goto a5
du:
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k7 {
		c9 = l0
		cF = b
		goto o
	}
	k8 = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k8
	fs = l0
	hQ = l2
	ft = b
	hR = k8
	goto aU
dn:
	eq = m.T0[li].(func(*base.Module, int32, int32, int32) int32)(m, ct, le, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	if eq == 0 {
		dD = au
		dE = aI
		dF = av
		dG = aw
		dH = ax
		dI = ay
		dJ = aJ
		dK = aK
		goto u
	}
	tl = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	cu = eq
	lk = tl
	goto dp
dq:
	er = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ll {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ll + 1
eO:
	lm = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lm {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lm + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = es
	ln = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ln {
		goto cd
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lo
	if lo != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cd:
	dw = es
	cP = er
	lp = b + 48
	lq = 1
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lc
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	et = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if et == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < lA {
		goto aK
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = lB
	if lB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	to = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = to
	goto a
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	lF = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lF {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lF + 1
eQ:
	hg = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hg
	lG = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < lG {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = lG + 1
eR:
	tr = m.Env.PyException_GetTraceback(m, cv)
	a = m.M
	lH = tr
	goto c6
bs:
	if 1073741823 < hw {
		goto ce
	}
	m0 = hw + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	m1 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < m1 {
		goto cf
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = m2
	if m2 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
cf:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eH
	ue = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1613(m, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eH
	uf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1613(m, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH
	ug = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn1613(m, ug)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eH
	uh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ak = uh
	a5 = aM
	a6 = aN
	a7 = aO
	a8 = aP
	a9 = aQ
	ba = aR
	bb = aS
	bc = aT
	goto r
eS:
	ud = *(*int32)(unsafe.Add(a, uint32(eG)))
	hv = eG
	hw = ud
	goto bs
w:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cw
	if cw != 0 {
		hm = cw
		goto bt
	}
	dM = 0
	dN = 130
	goto s
eT:
	lY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if lW != 0 {
		goto eU
	}
	lZ = lY
eV:
	tG = m.Env.PyLong_FromLong(m, lZ+1)
	a = m.M
	cw = tG
	goto w
dc:
	tD = m.G35
	if lU != tD {
		goto eW
	}
	v9 = *(*float64)(unsafe.Add(a, uint32(O)+8))
	tE = m.Env.PyFloat_FromDouble(m, base.F64_add(v9, float64(1)))
	a = m.M
	cw = tE
	goto w
dd:
	lW = hl & 2
	lX = int32(uint32(hl) >> 3)
	if lX == 1 {
		goto eT
	}
	if lX != 2 {
		goto eX
	}
	v7 = int64(*(*uint32)(unsafe.Add(a, uint32(O)+16)))
	v8 = int64(*(*uint32)(unsafe.Add(a, uint32(O)+12)))
	qR = v7<<30 | v8
	if lW != 0 {
		goto eY
	}
	qS = qR
eZ:
	ty = m.Env.PyLong_FromLongLong(m, qS+1)
	a = m.M
	cw = ty
	goto w
eX:
	tz = m.G36
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+48))
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, O, cS)
	a = m.M
	cw = tC
	goto w
eY:
	qS = 0 - qR
	goto eZ
eW:
	tF = m.Env.PyNumber_Add(m, O, cS)
	a = m.M
	cw = tF
	goto w
eU:
	lZ = 0 - lY
	goto eV
de:
	l8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l8 == 0 {
		goto e0
	}
	tJ = m.G11
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = m.Env.PyErr_GivenExceptionMatches(m, l8, tK)
	a = m.M
	if tL == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e0:
	l9 = Fn1641(m, hn)
	a = m.M
	if l9 == 0 {
		goto bq
	}
	aU = l9
	goto bv
df:
	ho = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < ma {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = ma + 1
e1:
	mb = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < mb {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ho))) = mb + 1
e2:
	mc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mc {
		goto cg
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = md
	if md != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cg:
	me = 2
	dy = ho
	cT = hp
	mf = b + 48
	goto dg
dh:
	mk = 0
	ml = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if ml < mk {
		cX = aA
		cY = mk
		hz = dz
		goto an
	}
	mm = ml
	goto di
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ht
	if eE == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mJ {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = mJ + 1
e3:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mK = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mK {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = mK + 1
e4:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cV
	cW = m.Env.PyObject_VectorcallMethod(m, t2, b+48, int32(-2147483647), mL)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mM {
		goto ch
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mN
	if mN != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ch:
	hu = 133
	if cW == 0 {
		dM = bF
		dN = hu
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t5
	t7 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[29])))
	if cx == 0 {
		cX = bF
		cY = cW
		hz = hu
		goto an
	}
	mO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mO {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = mO + 1
e5:
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[30])))
	aW = m.Env.PyObject_VectorcallMethod(m, t9, b+48, int32(-2147483643), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	mP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mP {
		goto ci
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mQ
	if mQ != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ci:
	mR = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mR {
		goto cj
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mS
	if mS != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
cj:
	mT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mT {
		goto ck
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mU
	if mU != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ck:
	if aW == 0 {
		dL = hu
		goto t
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mV = *(*int32)(unsafe.Add(a, uint32(dC)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if mV <= eF {
		goto cl
	}
	if eF <= mV>>1 {
		goto cl
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mW {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = mW + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = eF + 1
	ua = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(ua+eF<<2))) = aW
e7:
	mX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mX {
		goto cm
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = mY
	if mY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	mZ = lN + 1
	eG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	uc = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if mZ < uc {
		lM = eG
		hj = hj + 4
		lN = mZ
		goto c9
	}
	goto eS
dj:
	mE = m.G5
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < mF {
		ht = mE
		goto ax
	}
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(mG))) = mF + 1
	ht = mG
	goto ax
dk:
	mr = m.Env.PyErr_Occurred(m)
	a = m.M
	if mr == 0 {
		goto e8
	}
	tV = m.G11
	tW = *(*int32)(unsafe.Add(a, uint32(tV)))
	tX = m.Env.PyErr_GivenExceptionMatches(m, mr, tW)
	a = m.M
	if tX == 0 {
		dL = dz
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	ms = Fn1641(m, hq)
	a = m.M
	if ms == 0 {
		dL = dz
		goto t
	}
	aV = ms
	goto bz
dl:
	hr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < mt {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = mt + 1
e9:
	mu = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < mu {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = mu + 1
fa:
	mv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < mv {
		goto cn
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = mw
	if mw != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	dB = hr
	mx = 2
	cU = hs
	my = b + 48
	goto dm
cl:
	ub = m.Env.PyList_Append(m, dC, aW)
	a = m.M
	if ub != -1 {
		goto e7
	}
	dM = 0
	dN = 132
	goto s
c0:
	um = m.G1
	un = m.Env.Py_EnterRecursiveCall(m, um+19531)
	a = m.M
	if un != 0 {
		goto co
	}
	nj = m.T0[ni].(func(*base.Module, int32, int32, int32) int32)(m, c0, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nj != 0 {
		bG = nj
		goto bm
	}
	uo = m.Env.PyErr_Occurred(m)
	a = m.M
	if uo != 0 {
		goto co
	}
	up = m.G1
	uq = m.G12
	ur = *(*int32)(unsafe.Add(a, uint32(uq)))
	m.Env.PyErr_SetString(m, ur, up+56327)
	a = m.M
co:
	bG = 0
	goto bm
c1:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ns
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hA
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hB
	ut = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = uu
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ns
	uv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = uv
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	uw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = uw
	goto a
cY:
	uB = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	hD = uB
	goto cZ
cV:
	uI = m.G1
	uJ = m.Env.Py_EnterRecursiveCall(m, uI+19531)
	a = m.M
	if uJ != 0 {
		goto cp
	}
	nV = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, ak, nT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nV != 0 {
		bP = nV
		goto bh
	}
	uK = m.Env.PyErr_Occurred(m)
	a = m.M
	if uK != 0 {
		goto cp
	}
	uL = m.G1
	uM = m.G12
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	m.Env.PyErr_SetString(m, uN, uL+56327)
	a = m.M
cp:
	bP = 0
	goto bh
cW:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a7
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if eS == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < n4 {
		goto aM
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = n5
	if n5 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	uP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = uP
	goto a
cU:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[31])))
	oe = m.Env.X_PyObject_GC_New(m, uT)
	a = m.M
	if oe != 0 {
		fu = oe
		goto aT
	}
	of = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < of {
		J = b
		K = L
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = og
	if og != 0 {
		J = b
		K = L
		goto a
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	J = b
	K = L
	goto a
cR:
	uZ = m.G1
	u0 = m.Env.Py_EnterRecursiveCall(m, uZ+19531)
	a = m.M
	if u0 != 0 {
		goto cq
	}
	op = m.T0[oo].(func(*base.Module, int32, int32, int32) int32)(m, f, c2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if op != 0 {
		hI = op
		goto bc
	}
	u1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if u1 != 0 {
		goto cq
	}
	u2 = m.G1
	u3 = m.G12
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	m.Env.PyErr_SetString(m, u4, u2+56327)
	a = m.M
cq:
	hI = 0
	goto bc
cS:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u6
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u7
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = oy
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = b
	K = u9
	goto a
cP:
	ve = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	hJ = ve
	goto cQ
cM:
	vm = m.G1
	vn = m.Env.Py_EnterRecursiveCall(m, vm+19531)
	a = m.M
	if vn != 0 {
		goto cr
	}
	pb = m.T0[pa].(func(*base.Module, int32, int32, int32) int32)(m, S, o9, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pb != 0 {
		cB = pb
		goto a6
	}
	vo = m.Env.PyErr_Occurred(m)
	a = m.M
	if vo != 0 {
		goto cr
	}
	vp = m.G1
	vq = m.G12
	vr = *(*int32)(unsafe.Add(a, uint32(vq)))
	m.Env.PyErr_SetString(m, vr, vp+56327)
	a = m.M
cr:
	cB = 0
	goto a6
cN:
	*(*int64)(unsafe.Add(a, uint32(z)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = am
	fa = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fa == 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 0
	pi = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < pi {
		goto aN
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = pj
	if pj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = 8
	vt = *(*int32)(unsafe.Add(a, uint32(y)+108))
	J = y
	K = vt
	goto a
cK:
	vz = m.G1
	vA = m.Env.Py_EnterRecursiveCall(m, vz+19531)
	a = m.M
	if vA != 0 {
		goto cs
	}
	pw = m.T0[pv].(func(*base.Module, int32, int32, int32) int32)(m, ah, c5, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if pw != 0 {
		cC = pw
		goto a1
	}
	vB = m.Env.PyErr_Occurred(m)
	a = m.M
	if vB != 0 {
		goto cs
	}
	vC = m.G1
	vD = m.G12
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	m.Env.PyErr_SetString(m, vE, vC+56327)
	a = m.M
cs:
	cC = 0
	goto a1
cL:
	vG = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(H)+48)) = vH
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = pF
	*(*int32)(unsafe.Add(a, uint32(H)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = pF
	vI = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = vI
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = 9
	vJ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	J = d
	K = vJ
	goto a
cI:
	vO = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	hN = vO
	goto cJ
cF:
	vW = m.G1
	vX = m.Env.Py_EnterRecursiveCall(m, vW+19531)
	a = m.M
	if vX != 0 {
		goto ct
	}
	qk = m.T0[qj].(func(*base.Module, int32, int32, int32) int32)(m, T, qi, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qk != 0 {
		cE = qk
		goto aV
	}
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY != 0 {
		goto ct
	}
	vZ = m.G1
	v0 = m.G12
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	m.Env.PyErr_SetString(m, v1, vZ+56327)
	a = m.M
ct:
	cE = 0
	goto aV
cG:
	*(*int64)(unsafe.Add(a, uint32(cD)+44)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fr == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qt {
		goto aO
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = qu
	if qu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(R)+56)) = 10
	v3 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	J = I
	K = v3
	goto a
}
func Fn13433(m *base.Module, l0 int32) int32 {
	a := m.M
	var oT, u, oU, ev, oV, oW, oX, ew, ex, cS, dg, ey, ez, eA, eB, eC int32
	var eD, dh, oY, oZ, o0, o1, di, eE, dj, eF, o2, eG, dk, o3, eH, o4 int32
	var eI, eJ, eK, eL, eM, eN, eO, dl, ae, bT, eP, eQ, dm, o5, o6, bv int32
	var cT, bf, o7, o8, eR, eS, o9, eT, eU, dn, bU, pa, pb, do, cU, dp int32
	var dq, cV, cW, dr, ds, cX, dt, pc, pd, eV, eW, cY, pe, cZ, eX, eY int32
	var pf, eZ, e0, du, c0, e1, e2, e3, dv, dw, e4, e5, e6, e7, e8, dx int32
	var e9, pg, ph, pi, fa, c1, pj, fb, fc, pk, fd, pl, pm, fe, bV, ff int32
	var fg, fh, fi, pn, po, dy, pp, pq, pr, fj, fk, fl, ps, pt, pu, pv int32
	var dz, pw, px, py, pz, dA, pA, pB, fm, pC, pD, pE, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, al, dB, pR, pS, pT, pU, dC, pV int32
	var pW, bw, fn, pX, pY, pZ, fo, fp, dD, p0, p1, bx, fq, p2, p3, p4 int32
	var fr, fs, dE, p5, p6, by, ft, p7, p8, p9, fu, fv, dF, qa, qb, bz int32
	var fw, qc, qd, qe, fx, fy, dG, qf, qg, bA, fz, qh, qi, qj, fA, fB int32
	var c2, qk, ql, bB, fC, qm, qn, qo, fD, fE, fF, qp, qq, bg, fG, qr int32
	var fH, bC, fI, qs, qt, qu, fJ, fK, fL, fM, fN, qv, fO, qw, fP, qx int32
	var fQ, qy, fR, qz, fS, qA, fT, qB, fU, qC, fV, qD, fW, qE, fX, qF int32
	var fY, qG, fZ, qH, f0, qI, f1, qJ, f2, qK, f3, qL, f4, qM, G, bD int32
	var qN, qO, bE, f5, f6, qP, qQ, qR, f7, f8, qS, qT, bF, f9, ga, qU int32
	var qV, qW, gb, gc, qX, qY, bG, gd, ge, qZ, q0, q1, gf, gg, q2, q3 int32
	var bH, gh, gi, q4, q5, q6, gj, gk, q7, q8, bI, gl, gm, q9, ra, rb int32
	var gn, gp, gq, gr, rc, rd, re, gs, gt, rf, rg, aF, rh, gu, ri, gv int32
	var rj, rk, bJ, gw, gx, gy, rl, rm, bK, gz, gA, bW, gB, rn, ro, rp int32
	var gC, gD, rq, rr, Y, gE, c3, aj, gF, gG, aq, dH, gH, rs, rt, aG int32
	var gI, ru, rv, gJ, gK, rw, rx, bh, ry, gL, gM, rz, rA, rB, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, rC, rD, bL, gY, dI, Z, gZ int32
	var g0, g1, af, g2, g3, am, dJ, g4, rE, rF, ar, g5, rG, rH, g6, g7 int32
	var g8, rI, rJ, bi, rK, g9, ha, rL, rM, rN, hb, hc, hd, he, hf, hg int32
	var hh, hi, rO, rP, bM, dK, hj, rQ, rR, rS, hk, hl, rT, rU, bN, U int32
	var hm, hn, ho, ag, hp, hq, hr, bX, dL, an, dM, hs, rV, rW, as, ht int32
	var rX, rY, hu, hv, rZ, r0, bj, r1, hw, hx, r2, r3, r4, hy, hz, hA int32
	var hB, hC, hD, hE, hF, r5, r6, H, bY, dN, S, dO, hG, r7, r8, v int32
	var r9, hH, hI, sa, sb, hJ, bZ, sc, sd, se, sf, aH, sg, sh, si, sj int32
	var hK, sk, sl, hL, hM, hN, hO, hP, b0, sm, sn, so, sp, aI, sq, sr int32
	var ss, st, hQ, su, sv, hR, hS, hT, hU, hV, b1, sw, sx, sy, sz, aJ int32
	var sA, sB, sC, sD, hW, sE, sF, hX, hY, hZ, h0, h1, b2, sG, sH, sI int32
	var sJ, aK, sK, sL, sM, sN, h2, sO, sP, h3, h4, h5, h6, sQ, sR, bk int32
	var sS, h7, h8, sT, sU, sV, h9, ia, ib, ic, id, ie, ig, ih, sW, sX int32
	var bO, ii, dP, V, ij, ik, il, I, im, in, io, T, c4, dQ, ip, sY int32
	var sZ, w, iq, s0, s1, ir, is, it, b3, s2, s3, s4, s5, aL, s6, s7 int32
	var s8, s9, iu, ta, tb, iv, iw, ix, iy, iz, b4, tc, td, te, tf, aM int32
	var tg, th, ti, tj, iA, tk, tl, iB, iC, iD, iE, iF, b5, tm, tn, to int32
	var tp, aN, tq, tr, ts, tt, iG, tu, tv, iH, iI, iJ, iK, iL, b6, tw int32
	var tx, ty, tz, aO, tA, tB, tC, tD, iM, tE, tF, iN, iO, iP, iQ, tG int32
	var tH, bl, iR, tI, iS, iT, tJ, tK, tL, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, tM, tN, bP, aa, i2, i3, i4, c5, P, i5, i6, i7, dR, W, dS int32
	var i8, tO, tP, z, i9, tQ, tR, ja, jb, jc, ad, jd, dT, b7, tS, tT int32
	var tU, tV, at, tW, tX, tY, tZ, t0, je, t1, t2, jf, jg, jh, ji, dU int32
	var b8, t3, t4, t5, t6, au, t7, t8, t9, ua, ub, jj, uc, ud, jk, jl int32
	var jm, jn, dV, b9, ue, uf, ug, uh, av, ui, uj, uk, ul, um, jo, un int32
	var uo, jp, jq, jr, up, uq, aP, ur, js, jt, ju, us, ut, uu, jv, jw int32
	var jx, jy, jz, jA, jB, jC, uv, uw, bQ, jD, dW, ab, jE, jF, jG, A int32
	var jH, jI, J, c6, dX, jJ, ux, uy, t, uz, uA, jK, jL, Q, ca, uB int32
	var uC, uD, uE, aw, uF, uG, uH, uI, uJ, jM, uK, uL, jN, jO, jP, cb int32
	var uM, uN, uO, uP, aQ, uQ, uR, uS, uT, jQ, uU, uV, jR, jS, jT, cc int32
	var uW, uX, uY, uZ, ax, u0, u1, u2, u3, u4, jU, u5, u6, jV, jW, jX int32
	var cd, u7, u8, u9, va, ay, vb, vc, vd, ve, vf, jY, vg, vh, jZ, j0 int32
	var j1, ce, vi, vj, vk, vl, az, vm, vn, vo, vp, vq, j2, vr, vs, j3 int32
	var j4, j5, vt, vu, aR, vv, j6, j7, j8, j9, vw, vx, vy, ka, kb, kc int32
	var kd, ke, kf, kg, kh, vz, vA, R, ac, ki, dY, dZ, kj, vB, vC, B int32
	var vD, kk, kl, vE, vF, km, cf, vG, vH, vI, vJ, aS, vK, vL, vM, vN int32
	var kn, vO, vP, ko, kp, kq, kr, ks, cg, vQ, vR, vS, vT, aT, vU, vV int32
	var vW, vX, kt, vY, vZ, ku, kv, kw, kx, ky, ch, v0, v1, v2, v3, aU int32
	var v4, v5, v6, v7, kz, v8, v9, kA, kB, kC, kD, wa, wb, bm, wc, kE int32
	var kF, wd, we, wf, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ci, wg, wh int32
	var wi, wj, bn, wk, kP, wl, wm, wn, kQ, kR, kS, cj, wo, wp, wq, wr int32
	var bo, ws, kT, wt, wu, wv, kU, kV, ck, ww, wx, wy, wz, aV, wA, wB int32
	var d0, kW, d1, kX, wC, wD, wE, kY, kZ, wF, wG, aW, wH, k0, wI, k1 int32
	var wJ, wK, bp, k2, k3, wL, wM, bR, k4, k5, k6, k7, wN, wO, wP, k8 int32
	var k9, d2, cl, wQ, wR, wS, wT, ak, wU, wV, wW, la, d3, wX, wY, lb int32
	var wZ, w0, lc, ld, w1, w2, w3, le, lf, cm, w4, w5, w6, w7, aX, w8 int32
	var w9, d4, lg, d5, lh, xa, xb, xc, li, lj, xd, xe, q, r, d6, d7 int32
	var lk, xf, xg, b, xh, ll, lm, xi, xj, ln, cn, xk, xl, xm, xn, aY int32
	var xo, xp, xq, xr, lo, xs, xt, lp, lq, lr, ls, lt, co, xu, xv, xw int32
	var xx, aZ, xy, xz, xA, xB, lu, xC, xD, lv, lw, lx, ly, lz, cp, xE int32
	var xF, xG, xH, a0, xI, xJ, xK, xL, lA, xM, xN, lB, lC, lD, lE, lF int32
	var cq, xO, xP, xQ, xR, a1, xS, xT, xU, xV, lG, xW, xX, lH, lI, lJ int32
	var lK, lL, cr, xY, xZ, x0, x1, a2, x2, x3, x4, x5, lM, x6, x7, lN int32
	var lO, lP, lQ, lR, cs, x8, x9, ya, yb, a3, yc, yd, ye, yf, lS, yg int32
	var yh, lT, lU, lV, lW, lX, ct, yi, yj, yk, yl, a4, ym, yn, yo, yp int32
	var lY, yq, yr, lZ, l1, l2, l3, l4, cu, ys, yt, yu, yv, a5, yw, yx int32
	var yy, yz, l5, yA, yB, l6, l7, l8, l9, ma, cv, yC, yD, yE, yF, a6 int32
	var yG, yH, yI, yJ, mb, yK, yL, mc, md, me, mf, mg, cw, yM, yN, yO int32
	var yP, aA, yQ, yR, d8, mh, yS, yT, yU, mi, yV, yW, mj, mk, ml, mm int32
	var mn, cx, yX, yY, yZ, y0, aB, y1, y2, d9, mo, y3, y4, y5, mp, y6 int32
	var y7, mq, mr, ms, mt, mu, cy, y8, y9, za, zb, a7, zc, zd, ze, zf int32
	var mv, zg, zh, mw, mx, my, mz, mA, cz, zi, zj, zk, zl, a8, zm, zn int32
	var zo, zp, mB, zq, zr, mC, mD, mE, mF, mG, cA, zs, zt, zu, zv, a9 int32
	var zw, zx, zy, zz, mH, zA, zB, mI, mJ, mK, mL, mM, cB, zC, zD, zE int32
	var zF, ba, zG, zH, zI, zJ, mN, zK, zL, mO, mP, mQ, mR, zM, zN, bb int32
	var zO, mS, zP, mT, zQ, zR, bq, mU, mV, br, mW, mX, zS, zT, zU, mY int32
	var zV, zW, mZ, m0, m1, m2, zX, zY, bs, zZ, m3, m4, z0, z1, z2, m5 int32
	var m6, m7, m8, m9, na, nb, nc, z3, z4, x, y, nd, ea, eb, ne, z5 int32
	var z6, s, z7, nf, ng, z8, z9, nh, cC, Aa, Ab, Ac, Ad, bc, Ae, Af int32
	var Ag, Ah, ni, Ai, Aj, nj, nk, nl, nm, ah, nn, Ak, Al, Am, An, no int32
	var np, Ao, Ap, Aq, nq, Ar, As, At, Au, cD, Av, Aw, Ax, Ay, aC, Az int32
	var cE, AA, AB, AC, nr, AD, AE, ns, nt, nu, aD, AF, AG, AH, AI, cF int32
	var AJ, AK, AL, AM, ao, AN, AO, ec, nv, cG, AP, AQ, AR, nw, AS, AT int32
	var nx, ny, nz, nA, nB, cH, AU, AV, AW, AX, bd, AY, AZ, A0, A1, nC int32
	var A2, A3, nD, nE, nF, nG, nH, cI, A4, A5, A6, A7, be, A8, A9, Ba int32
	var Bb, nI, Bc, Bd, nJ, nK, nL, nM, Be, Bf, bt, Bg, nN, nO, Bh, Bi int32
	var Bj, nP, nQ, nR, nS, nT, nU, nV, nW, Bk, Bl, X, nX, ai, nY, nZ int32
	var n0, ap, ed, n1, Bm, Bn, aE, n2, Bo, Bp, n3, n4, n5, Bq, Br, bu int32
	var ee, ef, eg, eh, n6, Bs, n7, n8, Bt, Bu, Bv, n9, oa, ob, oc, od int32
	var oe, of, og, bS, oh, Bw, Bx, By, oi, oj, ok, ol, c7, c8, c9, om int32
	var ei, ej, ek, el, em, en, eo, on, C, D, E, F, oo, op, ep, oq int32
	var or, os, ot, ou, ov, eq, ow, ox, d, c, e, f, g, h, oy, oz int32
	var k, l, n, o, p, oA, oB, cJ, cK, cL, cM, K, L, N, O, oC int32
	var oD, cN, cO, cP, da, db, dc, oE, oF, cQ, cR, dd, de, oG, oH, oI int32
	var Bz, BA, BB, er, es, oJ, oK, oL, oM, oN, i, j, BC, oO, BD, BE int32
	var et, oP, df, BF, oQ, oR, BG, BH, BI, BJ, BK, BL, oS, eu int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o2, ry, rK, r1, sg, sq, sA, sK, sS, s6, tg, tq, tA, tI, tW, tX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t7, t8, ui, uj, ur, uF, uG, uQ, u0, u1, vb, vc, vm, vn, vv, vK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wc, wk, ws, wA, wU, w8, xo, xy, xI, xS, x2, yc, ym, yw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yG, yQ, y1, zc, zm, zw, zG, zZ, Ae, Az, AN, AY, A8, Bg, Bs
	oT = m.G0
	u = oT - 256
	m.G0 = u
	oU = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[32])))
	if ev == 0 {
		goto bX
	}
	if ev != l0 {
		goto bY
	}
	eu = 0
q:
	m.G0 = u + 256
	return eu
bX:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ew {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
bZ:
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[32]))) = l0
	cS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[33]))) = cS
	dg = 0
	if cS != 0 {
		goto b0
	}
	i = dg
	j = 1
b:
	BC = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[32])))
	if oO == 0 {
		goto b1
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[33])))
	if i^1|base.B2i32(BE == 0) != 0 {
		df = oO
		goto b2
	}
	et = m.G1
	Fn13461(m, et+75763, j, et+2597)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[32])))
	if oP == 0 {
		goto g
	}
	df = oP
b2:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[32]))) = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oQ {
		goto g
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oR
	if oR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
g:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[32])))
	if BL != 0 {
		goto b3
	}
	oS = -1
b4:
	eu = oS
	goto q
bY:
	oV = m.G1
	oW = m.G6
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	m.Env.PyErr_SetString(m, oX, oV+123617)
	a = m.M
	eu = -1
	goto q
b0:
	ey = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ey {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ey + 1
b5:
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[34]))) = eA
	if eA == 0 {
		i = dg
		j = 1
		goto b
	}
	eB = m.G1
	eC = m.Env.PyImport_AddModuleRef(m, eB+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[35]))) = eC
	if eC == 0 {
		i = dg
		j = 1
		goto b
	}
	eD = 0
	dh = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[32])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[34])))
	o0 = m.Env.PyObject_SetAttrString(m, oY, dh+106005, oZ)
	a = m.M
	if !(eD <= o0) {
		i = eD
		j = 1
		goto b
	}
	o1 = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(o1)))
	if di&-65536 == 51314688 {
		goto b6
	}
	eE = 16
	*(*int32)(unsafe.Add(a, uint32(u+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(u+36))) = int32(uint32(di)>>(uint(eE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = dj + 75768
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dj + 61814
	eF = u + 48
	o2 = m.Env.PyOS_snprintf(m, eF, int32(200), dj+92658, u+eE)
	a = m.M
	eG = 1
	dk = 0
	o3 = m.Env.PyErr_WarnEx(m, dk, eF, eG)
	a = m.M
	if o3 < dk {
		i = dk
		j = eG
		goto b
	}
b6:
	eH = 0
	o4 = m.G1
	eI = m.Env.PyTuple_New(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[36]))) = eI
	if eI == 0 {
		i = eH
		j = 1
		goto b
	}
	eJ = 0
	eK = m.G1
	eL = m.Env.PyBytes_FromStringAndSize(m, eK+125401, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[37]))) = eL
	if eL == 0 {
		i = eJ
		j = 1
		goto b
	}
	eM = 0
	eN = m.G1
	eO = m.Env.PyUnicode_FromStringAndSize(m, eN+125401, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[38]))) = eO
	if eO == 0 {
		i = eM
		j = 1
		goto b
	}
	dl = 0
	ae = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5676))
	a = m.M
	if ae == dl {
		i = dl
		j = 1
		goto b
	}
	bT = ae + 16
	eP = 0
	eQ = eP
	dm = eP
b7:
	o5 = m.G1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5+612512+dm))))
	bv = eQ
	cT = o6 | 65280
	bf = dm + 1
b8:
	if cT&1 == 0 {
		goto b9
	}
	o7 = m.G1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7+612512+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bT+bv))) = uint8(o8)
	eR = 1
	cV = bv + eR
	cW = bf + eR
ca:
	if 5676 <= uint32(cV) {
		goto cb
	}
	if cT&512 == 0 {
		eQ = cV
		dm = cW
		goto b7
	}
	bv = cV
	cT = int32(uint32(cT) >> 1)
	bf = cW
	goto b8
cb:
	if cW != 3540 {
		goto cc
	}
	dr = 0
	ds = dr
	cX = dr
	dt = dr
cd:
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+611360+cX))))
	eV = pd & 127
	eW = 0
	cY = m.Env.PyUnicode_DecodeUTF8(m, bT+ds, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = cY
	if cY == eW {
		cZ = cY
		goto r
	}
	if uint32(dt) < 33 {
		cZ = cY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, u+48)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(u)+48))
	cZ = pe
r:
	if cZ != 0 {
		goto ce
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	oN = 1
cf:
	i = 0
	j = oN
	goto b
b9:
	eS = bf + 2
	o9 = m.G1
	eT = o9 + 612512 + bf
	eU = int32(*(*int8)(unsafe.Add(a, uint32(eT))))
	dn = eU & 255
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+1))))
	if eU <= -1 {
		goto cg
	}
	do = eS
	cU = bU
	dp = dn
t:
	dq = cU + 3
	if dq == 0 {
		goto ch
	}
	base.MemoryCopy(m, bT+bv, bT+(bv-(dp+cU))+-3, dq)
ch:
	cV = dq + bv
	cW = do
	goto ca
cg:
	if !(base.I32_extend8_s(bU) < 0) {
		do = eS
		cU = bU & 31
		dp = bU<<2&384 + dn
		goto t
	}
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+612512+bf+2))))
	do = bf + 3
	cU = pb
	dp = bU<<7&16256 + dn
	goto t
u:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = oL
	j = oM
	goto b
cc:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+90949)
	a = m.M
	er = 1
	es = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oJ {
		i = es
		j = er
		goto b
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = oK
	if oK != 0 {
		i = es
		j = er
		goto b
	}
	oL = es
	oM = er
	goto u
ci:
	du = eZ
	c0 = -176
cj:
	e1 = m.G1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+612336+c0+176))))
	e3 = m.Env.PyBytes_FromStringAndSize(m, bT+du, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1+1015044+c0+1604))) = e3
	if e3 != 0 {
		goto ck
	}
	dv = 1
	dw = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		i = dw
		j = dv
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 == 0 {
		oL = dw
		oM = dv
		goto u
	}
	i = dw
	j = dv
	goto b
ce:
	pf = m.G1
	*(*int32)(unsafe.Add(a, uint32(pf+1015044+cX+464))) = cZ
	eZ = ds + eV
	e0 = dt + 1
	if e0 != 241 {
		ds = eZ
		cX = cX + 4
		dt = e0
		goto cd
	}
	goto ci
cl:
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	dx = 464
cm:
	e9 = 1
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg+1015044+dx)))
	pi = m.Env.PyObject_Hash(m, ph)
	a = m.M
	if pi == -1 {
		oN = e9
		goto cf
	}
	fa = dx + 4
	if fa != 1604 {
		dx = fa
		goto cm
	}
	c1 = 0
	pj = m.G1
	fb = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[39]))) = fb
	if fb == c1 {
		i = c1
		j = e9
		goto b
	}
	fc = 1
	pk = m.G1
	fd = m.Env.PyLong_FromLong(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[40]))) = fd
	if fd == 0 {
		i = c1
		j = fc
		goto b
	}
	pl = m.Env.PyErr_Occurred(m)
	a = m.M
	if pl != 0 {
		goto e
	}
	pm = m.G8
	*(*int32)(unsafe.Add(a, uint32(u))) = pm
	fe = 1
	bV = m.Env.PyTuple_Pack(m, fe, u)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ff = m.G1
	fg = Fn13434(m, 0, ff+892448, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[41]))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fh {
		dy = fg
		goto co
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi
	if fi != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cp:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[41])))
	dy = po
co:
	if dy != 0 {
		fj = dy
		goto w
	}
cn:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto cq
	}
	i = fe
	j = 1
	goto b
ck:
	e6 = c0 + 4
	if e6 != 0 {
		du = du + e2
		c0 = e6
		goto cj
	}
	goto cl
e:
	oI = 1
	i = oI
	j = oI
	goto b
w:
	fk = m.G1
	fl = Fn13434(m, fj, fk+892536, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[42]))) = fl
	if fl != 0 {
		goto cr
	}
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps != 0 {
		goto e
	}
cr:
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[43])))
	if pv == 0 {
		goto cs
	}
	dz = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[32])))
	px = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[44])))
	py = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[45])))
	pz = m.Env.PyObject_SetAttr(m, pw, px, py)
	a = m.M
	if pz < 0 {
		goto e
	}
cs:
	dA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dA == 0 {
		goto e
	}
	pA = m.G1
	pB = m.Env.PyDict_GetItemString(m, dA, pA+75768)
	a = m.M
	if pB != 0 {
		goto ct
	}
	fm = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[32])))
	pD = m.Env.PyDict_SetItemString(m, dA, fm+75768, pC)
	a = m.M
	if pD < 0 {
		goto e
	}
ct:
	pE = Fn13435(m)
	a = m.M
	if pE < 0 {
		goto e
	}
	pF = Fn13436(m)
	a = m.M
	if pF < 0 {
		goto e
	}
	pG = Fn13437(m)
	a = m.M
	if pG < 0 {
		goto e
	}
	pH = Fn13438(m)
	a = m.M
	if pH < 0 {
		goto e
	}
	pI = Fn13439(m)
	a = m.M
	if pI < 0 {
		goto e
	}
	pJ = Fn13440(m)
	a = m.M
	if pJ < 0 {
		goto e
	}
	pK = Fn13441(m)
	a = m.M
	if pK < 0 {
		goto e
	}
	pL = Fn13442(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn13443(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn13444(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn13445(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn13446(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	pQ = Fn13447(m)
	a = m.M
	if pQ < 0 {
		goto e
	}
	al = 1
	dB = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[33])))
	pS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[46])))
	pT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[47])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if 0 <= pU {
		goto cu
	}
	i = al
	j = 4
	goto b
cq:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[41])))
	fj = pr
	goto w
cu:
	dC = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[48])))
	bw = Fn13448(m, pW, dC, dC)
	a = m.M
	if bw == 0 {
		i = al
		j = 6
		goto b
	}
	fn = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[33])))
	pY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[48])))
	pZ = m.Env.PyDict_SetItem(m, pX, pY, bw)
	a = m.M
	if 0 <= pZ {
		goto cv
	}
	C = 6
	D = bw
	E = dC
	F = 0
d:
	oo = 0
	d = C
	c = D
	e = E
	f = F
	g = oo
	h = oo
a:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto x
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		cJ = d
		cK = f
		cL = g
		cM = h
		goto i
	}
	k = d
	l = e
	n = f
	o = g
	p = h
c:
	oA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oA {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oB
	if oB != 0 {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cJ = k
	cK = n
	cL = o
	cM = p
i:
	if cK == 0 {
		cN = cJ
		cO = cL
		cP = cM
		goto j
	}
	K = cJ
	L = cK
	N = cL
	O = cM
f:
	oC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oC {
		cN = K
		cO = N
		cP = O
		goto j
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oD
	if oD != 0 {
		cN = K
		cO = N
		cP = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cN = K
	cO = N
	cP = O
j:
	if cO == 0 {
		cQ = cN
		cR = cP
		goto k
	}
	da = cN
	db = cO
	dc = cP
cw:
	oE = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oE {
		cQ = da
		cR = dc
		goto k
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = oF
	if oF != 0 {
		cQ = da
		cR = dc
		goto k
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cQ = da
	cR = dc
k:
	if cR == 0 {
		i = al
		j = cQ
		goto b
	}
	dd = cQ
	de = cR
cx:
	oG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oG {
		i = al
		j = dd
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oH
	if oH != 0 {
		i = al
		j = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	i = al
	j = dd
	goto b
y:
	i = 1
	j = 37
	goto b
z:
	d = ov
	c = eq
	e = ow
	f = ox
	g = eq
	h = 0
	goto a
A:
	ou = 0
	k = or
	l = os
	n = ou
	o = ou
	p = ot
	goto c
B:
	k = op
	l = ep
	n = 0
	o = ep
	p = oq
	goto c
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	dD = 0
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[49])))
	bx = Fn13448(m, p1, dD, dD)
	a = m.M
	if bx == 0 {
		i = al
		j = 7
		goto b
	}
	fq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[33])))
	p3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[49])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, bx)
	a = m.M
	if !(0 <= p4) {
		C = 7
		D = bx
		E = dD
		F = 0
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fr {
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fs
	if fs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	dE = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[50])))
	by = Fn13448(m, p6, dE, dE)
	a = m.M
	if by == 0 {
		i = al
		j = 8
		goto b
	}
	ft = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[33])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[50])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, by)
	a = m.M
	if !(0 <= p9) {
		C = 8
		D = by
		E = dE
		F = 0
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
E:
	dF = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[51])))
	bz = Fn13448(m, qb, dF, dF)
	a = m.M
	if bz == 0 {
		i = al
		j = 9
		goto b
	}
	fw = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[33])))
	qd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[51])))
	qe = m.Env.PyDict_SetItem(m, qc, qd, bz)
	a = m.M
	if !(0 <= qe) {
		C = 9
		D = bz
		E = dF
		F = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fx {
		goto F
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fy
	if fy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
F:
	dG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[52])))
	bA = Fn13448(m, qg, dG, dG)
	a = m.M
	if bA == 0 {
		i = al
		j = 10
		goto b
	}
	fz = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[33])))
	qi = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[52])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, bA)
	a = m.M
	if !(0 <= qj) {
		C = 10
		D = bA
		E = dG
		F = 0
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fA {
		goto G
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fB
	if fB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	c2 = 0
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[53])))
	bB = Fn13448(m, ql, c2, c2)
	a = m.M
	if bB == 0 {
		i = al
		j = 11
		goto b
	}
	fC = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[33])))
	qn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[53])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bB)
	a = m.M
	if !(0 <= qo) {
		C = 11
		D = bB
		E = c2
		F = 0
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	fF = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[55])))
	bg = Fn13448(m, qq, u+48, 1)
	a = m.M
	if bg == 0 {
		i = 1
		j = 12
		goto b
	}
	fG = 12
	qr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[54])))
	bC = Fn13449(m, bg, fH)
	a = m.M
	if bC == 0 {
		ei = fG
		ej = bg
		ek = c2
		goto l
	}
	fI = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[33])))
	qu = m.Env.PyDict_SetItem(m, qt, fH, bC)
	a = m.M
	if fI <= qu {
		goto cy
	}
	C = fG
	D = bg
	E = bC
	F = fI
	goto d
m:
	on = 0
	d = el
	c = em
	e = on
	f = en
	g = eo
	h = on
	goto a
l:
	C = ei
	D = ej
	E = ek
	F = 0
	goto d
cy:
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
I:
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto J
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	fN = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[33])))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[56])))
	qw = m.Env.PyDict_SetItem(m, qv, fO, fO)
	a = m.M
	if !(0 <= qw) {
		i = 1
		j = 14
		goto b
	}
	fP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[33])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[57])))
	qy = m.Env.PyDict_SetItem(m, qx, fQ, fQ)
	a = m.M
	if !(0 <= qy) {
		i = 1
		j = 15
		goto b
	}
	fR = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[33])))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[58])))
	qA = m.Env.PyDict_SetItem(m, qz, fS, fS)
	a = m.M
	if !(0 <= qA) {
		i = 1
		j = 16
		goto b
	}
	fT = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[33])))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[59])))
	qC = m.Env.PyDict_SetItem(m, qB, fU, fU)
	a = m.M
	if !(0 <= qC) {
		i = 1
		j = 17
		goto b
	}
	fV = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[33])))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[60])))
	qE = m.Env.PyDict_SetItem(m, qD, fW, fW)
	a = m.M
	if !(0 <= qE) {
		i = 1
		j = 20
		goto b
	}
	fX = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[33])))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[61])))
	qG = m.Env.PyDict_SetItem(m, qF, fY, fY)
	a = m.M
	if !(0 <= qG) {
		i = 1
		j = 21
		goto b
	}
	fZ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[33])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[62])))
	qI = m.Env.PyDict_SetItem(m, qH, f0, f0)
	a = m.M
	if !(0 <= qI) {
		i = 1
		j = 23
		goto b
	}
	f1 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[33])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[63])))
	qK = m.Env.PyDict_SetItem(m, qJ, f2, f2)
	a = m.M
	if !(0 <= qK) {
		i = 1
		j = 25
		goto b
	}
	f3 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[33])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[64])))
	qM = m.Env.PyDict_SetItem(m, qL, f4, f4)
	a = m.M
	if !(0 <= qM) {
		i = 1
		j = 26
		goto b
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		i = 1
		j = 29
		goto b
	}
	bD = 29
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[60])))
	bE = Fn13450(m, qO)
	a = m.M
	if bE == 0 {
		f5 = 0
		C = bD
		D = G
		E = f5
		F = f5
		goto d
	}
	f6 = 0
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[65])))
	qR = m.Env.PyDict_SetItem(m, G, bE, qQ)
	a = m.M
	if qR < f6 {
		C = bD
		D = G
		E = bE
		F = f6
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f7 {
		goto K
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f8
	if f8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
K:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[61])))
	bF = Fn13450(m, qT)
	a = m.M
	if bF == 0 {
		f9 = 0
		C = 30
		D = G
		E = f9
		F = f9
		goto d
	}
	ga = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[66])))
	qW = m.Env.PyDict_SetItem(m, G, bF, qV)
	a = m.M
	if qW < ga {
		C = bD
		D = G
		E = bF
		F = ga
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
L:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[62])))
	bG = Fn13450(m, qY)
	a = m.M
	if bG == 0 {
		gd = 0
		C = 31
		D = G
		E = gd
		F = gd
		goto d
	}
	ge = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[67])))
	q1 = m.Env.PyDict_SetItem(m, G, bG, q0)
	a = m.M
	if q1 < ge {
		C = bD
		D = G
		E = bG
		F = ge
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto M
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[63])))
	bH = Fn13450(m, q3)
	a = m.M
	if bH == 0 {
		gh = 0
		C = 32
		D = G
		E = gh
		F = gh
		goto d
	}
	gi = 0
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[67])))
	q6 = m.Env.PyDict_SetItem(m, G, bH, q5)
	a = m.M
	if q6 < gi {
		C = bD
		D = G
		E = bH
		F = gi
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
N:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[64])))
	bI = Fn13450(m, q8)
	a = m.M
	if bI == 0 {
		gl = 0
		C = 33
		D = G
		E = gl
		F = gl
		goto d
	}
	gm = 0
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[68])))
	rb = m.Env.PyDict_SetItem(m, G, bI, ra)
	a = m.M
	if rb < gm {
		C = bD
		D = G
		E = bI
		F = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gn {
		goto O
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
O:
	gq = 0
	gr = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[33])))
	rd = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[69])))
	re = m.Env.PyDict_SetItem(m, rc, rd, G)
	a = m.M
	if !(gq <= re) {
		C = 28
		D = G
		E = gq
		F = 0
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[49])))
	aF = Fn13450(m, rg)
	a = m.M
	if aF == 0 {
		goto y
	}
	rh = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[70])))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if gv == 0 {
		goto cz
	}
	rj = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, aF, gu)
	a = m.M
	bJ = rj
cA:
	if bJ != 0 {
		goto cB
	}
	gw = 0
	K = 37
	L = aF
	N = gw
	O = gw
	goto f
cz:
	rk = m.Env.PyObject_GetAttr(m, aF, gu)
	a = m.M
	bJ = rk
	goto cA
cB:
	gx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = rm
	bK = Fn13451(m, bJ, u+52, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if bK == 0 {
		goto y
	}
	bW = 0
	gB = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[33])))
	ro = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[72])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, bK)
	a = m.M
	if !(bW <= rp) {
		C = 37
		D = bK
		E = 0
		F = bW
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gC {
		goto S
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gD
	if gD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rr
	Y = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Y == 0 {
		i = 1
		j = 39
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gE + 1
cC:
	c3 = 39
	aj = Fn13452(m, Y)
	a = m.M
	if aj == 0 {
		ov = c3
		eq = Y
		ow = 0
		ox = bW
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	aq = Fn13453(m, aj)
	a = m.M
	if aq == 0 {
		C = c3
		D = Y
		E = aj
		F = bW
		goto d
	}
	dH = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[73])))
	rs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	rt = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[75])))
	aG = Fn13454(m, aq, aj, gH, gH, rs, rt)
	a = m.M
	if aG == 0 {
		d = c3
		c = Y
		e = aj
		f = bW
		g = aq
		h = 0
		goto a
	}
	if aj == Y {
		goto cD
	}
	gI = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, aG, ru+106098, Y)
	a = m.M
	if rv < gI {
		gN = c3
		gO = Y
		gP = gI
		goto U
	}
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[73])))
	bh = Fn13455(m, aq, rx, aj, aG)
	a = m.M
	if bh != 0 {
		goto cE
	}
	k = 39
	l = aj
	n = aG
	o = aq
	p = 0
	goto c
cF:
	gQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	gS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gS {
		goto X
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gT
	if gT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto Y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Y:
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto Z
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[73])))
	bL = Fn13450(m, rD)
	a = m.M
	if bL != 0 {
		goto cG
	}
	i = 1
	j = 43
	goto b
U:
	d = gN
	c = gO
	e = aj
	f = aG
	g = aq
	h = gP
	goto a
cE:
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	gL = 0
	gM = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[33])))
	rA = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[73])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, bh)
	a = m.M
	if gL <= rB {
		goto cF
	}
	gN = 39
	gO = bh
	gP = gL
	goto U
cG:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bL
	gY = 43
	dI = 0
	Z = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Z == dI {
		or = gY
		os = bL
		ot = dI
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gZ {
		goto aa
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g0
	if g0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aa:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1 + 1
cH:
	af = Fn13452(m, Z)
	a = m.M
	if af == 0 {
		op = gY
		ep = Z
		oq = dI
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g2 {
		goto ab
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g3
	if g3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	am = Fn13453(m, af)
	a = m.M
	if am == 0 {
		K = 43
		L = af
		N = Z
		O = 0
		goto f
	}
	dJ = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[76])))
	rE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[74])))
	rF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[77])))
	ar = Fn13454(m, am, af, g4, g4, rE, rF)
	a = m.M
	if ar == 0 {
		k = 43
		l = am
		n = af
		o = Z
		p = 0
		goto c
	}
	if af == Z {
		goto cI
	}
	g5 = 0
	rG = m.G1
	rH = m.Env.PyDict_SetItemString(m, ar, rG+106098, Z)
	a = m.M
	if !(g5 <= rH) {
		d = 43
		c = ar
		e = am
		f = af
		g = Z
		h = g5
		goto a
	}
cI:
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	g8 = 43
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[76])))
	bi = Fn13455(m, am, rJ, af, ar)
	a = m.M
	if bi == 0 {
		C = g8
		D = ar
		E = am
		F = af
		goto d
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	g9 = 0
	ha = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[33])))
	rM = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[76])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, bi)
	a = m.M
	if rN < g9 {
		d = g8
		c = ar
		e = am
		f = af
		g = bi
		h = g9
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	hd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hd {
		goto ae
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = he
	if he != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	hf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hf {
		goto af
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hg
	if hg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[78])))
	bM = Fn13450(m, rP)
	a = m.M
	if bM == 0 {
		i = 1
		j = 47
		goto b
	}
	dK = 0
	hj = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[33])))
	rR = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[78])))
	rS = m.Env.PyDict_SetItem(m, rQ, rR, bM)
	a = m.M
	if !(dK <= rS) {
		K = 47
		L = bM
		N = 0
		O = dK
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hk {
		goto ah
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hl
	if hl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[73])))
	bN = Fn13450(m, rU)
	a = m.M
	if bN == 0 {
		i = 1
		j = 49
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bN
	U = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if U == 0 {
		K = 49
		L = bN
		N = 0
		O = dK
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ai
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ai:
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ho + 1
cJ:
	ag = Fn13452(m, U)
	a = m.M
	if ag == 0 {
		hp = 0
		k = 49
		l = U
		n = U
		o = hp
		p = hp
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto aj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	bX = 49
	dL = 0
	an = Fn13453(m, ag)
	a = m.M
	if an == dL {
		ee = bX
		ef = ag
		eg = U
		eh = dL
		goto n
	}
	dM = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[79])))
	rV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
	rW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[80])))
	as = Fn13454(m, an, ag, hs, hs, rV, rW)
	a = m.M
	if as != 0 {
		goto cK
	}
	d = bX
	c = ag
	e = U
	f = an
	g = 0
	h = dL
	goto a
h:
	om = 0
	k = c7
	l = c8
	n = c9
	o = om
	p = om
	goto c
ak:
	K = 255
	L = ok
	N = 0
	O = ol
	goto f
cL:
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	n7 = 0
	n8 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[33])))
	Bu = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[81])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, bu)
	a = m.M
	if Bv < n7 {
		d = n5
		c = aE
		e = ap
		f = bu
		g = n7
		h = ai
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n9 {
		goto al
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oa
	if oa != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
al:
	ob = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ob {
		goto am
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oc
	if oc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	od = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oe
	if oe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	of = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < of {
		goto ao
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = og
	if og != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto e
	}
	oh = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[33])))
	Bx = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[82])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bS)
	a = m.M
	if 0 <= By {
		goto cM
	}
	dd = 1
	de = bS
	goto cx
n:
	n6 = 0
	d = ee
	c = ef
	e = eg
	f = n6
	g = n6
	h = eh
	goto a
cK:
	if ag == U {
		goto cN
	}
	ht = 0
	rX = m.G1
	rY = m.Env.PyDict_SetItemString(m, as, rX+106098, U)
	a = m.M
	if rY < ht {
		d = bX
		c = ag
		e = U
		f = an
		g = as
		h = ht
		goto a
	}
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[79])))
	bj = Fn13455(m, an, r0, ag, as)
	a = m.M
	if bj == 0 {
		el = bX
		em = ag
		en = an
		eo = as
		goto m
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	hw = 0
	hx = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[33])))
	r3 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[79])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, bj)
	a = m.M
	if r4 < hw {
		d = bX
		c = ag
		e = bj
		f = an
		g = as
		h = hw
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto aq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto ar
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto as
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	hE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hE {
		goto at
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hF
	if hF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[83])))
	H = Fn13452(m, r6)
	a = m.M
	if H == 0 {
		i = 1
		j = 53
		goto b
	}
	bY = 53
	dN = 0
	S = Fn13453(m, H)
	a = m.M
	if S == dN {
		ei = bY
		ej = H
		ek = dN
		goto l
	}
	dO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[84])))
	r7 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[74])))
	r8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[85])))
	v = Fn13454(m, S, H, hG, hG, r7, r8)
	a = m.M
	if v == 0 {
		C = bY
		D = H
		E = dN
		F = S
		goto d
	}
	r9 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[83])))
	if H == hH {
		goto cO
	}
	hI = 0
	sa = m.G1
	sb = m.Env.PyDict_SetItemString(m, v, sa+106098, hH)
	a = m.M
	if !(hI <= sb) {
		d = bY
		c = H
		e = hI
		f = S
		g = v
		h = 0
		goto a
	}
cO:
	hJ = 0
	bZ = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[86])))
	sd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[74])))
	se = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	sf = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[87])))
	aH = Fn13456(m, bZ+891744, sc, hJ, sd, se, sf)
	a = m.M
	if aH == 0 {
		d = 55
		c = H
		e = 0
		f = S
		g = v
		h = hJ
		goto a
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	si = m.G9
	sj = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[88])))
	if sh != si {
		goto cP
	}
	sk = m.Env.PyDict_SetItem(m, v, hK, aH)
	a = m.M
	hL = sk
cQ:
	hM = 0
	if hM <= hL {
		goto cR
	}
	d = 55
	c = H
	e = aH
	f = S
	g = v
	h = hM
	goto a
cP:
	sl = m.Env.PyObject_SetItem(m, v, hK, aH)
	a = m.M
	hL = sl
	goto cQ
cR:
	hN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hN {
		goto au
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hO
	if hO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
au:
	hP = 0
	b0 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[89])))
	sn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[74])))
	so = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[33])))
	sp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[90])))
	aI = Fn13456(m, b0+891760, sm, hP, sn, so, sp)
	a = m.M
	if aI == 0 {
		d = 59
		c = H
		e = 0
		f = S
		g = v
		h = hP
		goto a
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ss = m.G9
	st = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[91])))
	if sr != ss {
		goto cS
	}
	su = m.Env.PyDict_SetItem(m, v, hQ, aI)
	a = m.M
	hR = su
cT:
	hS = 0
	if hS <= hR {
		goto cU
	}
	d = 59
	c = H
	e = aI
	f = S
	g = v
	h = hS
	goto a
cS:
	sv = m.Env.PyObject_SetItem(m, v, hQ, aI)
	a = m.M
	hR = sv
	goto cT
cU:
	hT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hT {
		goto av
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU
	if hU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
av:
	hV = 0
	b1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[92])))
	sx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[74])))
	sy = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[33])))
	sz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[93])))
	aJ = Fn13456(m, b1+891776, sw, hV, sx, sy, sz)
	a = m.M
	if aJ == 0 {
		d = 62
		c = H
		e = 0
		f = S
		g = v
		h = hV
		goto a
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sC = m.G9
	sD = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[94])))
	if sB != sC {
		goto cV
	}
	sE = m.Env.PyDict_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sE
cW:
	hY = 0
	if hY <= hX {
		goto cX
	}
	d = 62
	c = H
	e = aJ
	f = S
	g = v
	h = hY
	goto a
cV:
	sF = m.Env.PyObject_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sF
	goto cW
cX:
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hZ {
		goto aw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h0
	if h0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	h1 = 0
	b2 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[95])))
	sH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[74])))
	sI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[33])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[96])))
	aK = Fn13456(m, b2+891792, sG, h1, sH, sI, sJ)
	a = m.M
	if aK == 0 {
		d = 65
		c = H
		e = 0
		f = S
		g = v
		h = h1
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sM = m.G9
	sN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[97])))
	if sL != sM {
		goto cY
	}
	sO = m.Env.PyDict_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sO
cZ:
	h4 = 0
	if h4 <= h3 {
		goto c0
	}
	d = 65
	c = H
	e = aK
	f = S
	g = v
	h = h4
	goto a
cY:
	sP = m.Env.PyObject_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sP
	goto cZ
c0:
	h5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h5 {
		goto ax
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h6
	if h6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ax:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[84])))
	bk = Fn13455(m, S, sR, H, v)
	a = m.M
	if bk == 0 {
		el = bY
		em = H
		en = S
		eo = v
		goto m
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	h7 = 0
	h8 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[33])))
	sU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[84])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bk)
	a = m.M
	if sV < h7 {
		d = bY
		c = H
		e = bk
		f = S
		g = v
		h = h7
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h9 {
		goto ay
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ia
	if ia != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ay:
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ib {
		goto az
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	if ic != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	id = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < id {
		goto aA
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ie
	if ie != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ig = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ig {
		goto aB
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ih
	if ih != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[84])))
	bO = Fn13450(m, sX)
	a = m.M
	if bO == 0 {
		i = 1
		j = 68
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bO
	ii = 68
	dP = 0
	V = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if V == dP {
		ei = ii
		ej = bO
		ek = dP
		goto l
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto aC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ik
	if ik != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aC:
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = il + 1
c1:
	I = Fn13452(m, V)
	a = m.M
	if I == 0 {
		im = 0
		d = ii
		c = V
		e = dP
		f = V
		g = im
		h = im
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aD
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	T = Fn13453(m, I)
	a = m.M
	if T == 0 {
		K = 68
		L = V
		N = I
		O = 0
		goto f
	}
	c4 = 68
	dQ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[98])))
	sY = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[74])))
	sZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[99])))
	w = Fn13454(m, T, I, ip, ip, sY, sZ)
	a = m.M
	if w == 0 {
		el = c4
		em = T
		en = V
		eo = I
		goto m
	}
	if I == V {
		goto c2
	}
	iq = 0
	s0 = m.G1
	s1 = m.Env.PyDict_SetItemString(m, w, s0+106098, V)
	a = m.M
	if s1 < iq {
		d = c4
		c = T
		e = w
		f = V
		g = I
		h = iq
		goto a
	}
c2:
	ir = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ir {
		goto aE
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = is
	if is != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	it = 0
	b3 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[100])))
	s3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[74])))
	s4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[33])))
	s5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[101])))
	aL = Fn13456(m, b3+891808, s2, it, s3, s4, s5)
	a = m.M
	if aL == 0 {
		d = 71
		c = T
		e = w
		f = it
		g = I
		h = 0
		goto a
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s8 = m.G9
	s9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[88])))
	if s7 != s8 {
		goto c3
	}
	ta = m.Env.PyDict_SetItem(m, w, iu, aL)
	a = m.M
	iv = ta
c4:
	iw = 0
	if iw <= iv {
		goto c5
	}
	d = 71
	c = T
	e = w
	f = aL
	g = I
	h = iw
	goto a
c3:
	tb = m.Env.PyObject_SetItem(m, w, iu, aL)
	a = m.M
	iv = tb
	goto c4
c5:
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto aF
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	iz = 0
	b4 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[102])))
	td = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	te = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	tf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[103])))
	aM = Fn13456(m, b4+891824, tc, iz, td, te, tf)
	a = m.M
	if aM == 0 {
		d = 75
		c = T
		e = w
		f = iz
		g = I
		h = 0
		goto a
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ti = m.G9
	tj = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[91])))
	if th != ti {
		goto c6
	}
	tk = m.Env.PyDict_SetItem(m, w, iA, aM)
	a = m.M
	iB = tk
c7:
	iC = 0
	if iC <= iB {
		goto c8
	}
	d = 75
	c = T
	e = w
	f = aM
	g = I
	h = iC
	goto a
c6:
	tl = m.Env.PyObject_SetItem(m, w, iA, aM)
	a = m.M
	iB = tl
	goto c7
c8:
	iD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iD {
		goto aG
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iE
	if iE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	iF = 0
	b5 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[104])))
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[74])))
	to = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[33])))
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105])))
	aN = Fn13456(m, b5+891840, tm, iF, tn, to, tp)
	a = m.M
	if aN == 0 {
		d = 80
		c = T
		e = w
		f = iF
		g = I
		h = 0
		goto a
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ts = m.G9
	tt = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[94])))
	if tr != ts {
		goto c9
	}
	tu = m.Env.PyDict_SetItem(m, w, iG, aN)
	a = m.M
	iH = tu
da:
	iI = 0
	if iI <= iH {
		goto db
	}
	d = 80
	c = T
	e = w
	f = aN
	g = I
	h = iI
	goto a
c9:
	tv = m.Env.PyObject_SetItem(m, w, iG, aN)
	a = m.M
	iH = tv
	goto da
db:
	iJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	iL = 0
	b6 = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[106])))
	tx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[74])))
	ty = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[33])))
	tz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[107])))
	aO = Fn13456(m, b6+891856, tw, iL, tx, ty, tz)
	a = m.M
	if aO == 0 {
		d = 85
		c = T
		e = w
		f = iL
		g = I
		h = 0
		goto a
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tC = m.G9
	tD = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[97])))
	if tB != tC {
		goto dc
	}
	tE = m.Env.PyDict_SetItem(m, w, iM, aO)
	a = m.M
	iN = tE
dd:
	iO = 0
	if iO <= iN {
		goto de
	}
	d = 85
	c = T
	e = w
	f = aO
	g = I
	h = iO
	goto a
dc:
	tF = m.Env.PyObject_SetItem(m, w, iM, aO)
	a = m.M
	iN = tF
	goto dd
de:
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iP {
		goto aI
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iQ
	if iQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aI:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[98])))
	bl = Fn13455(m, T, tH, I, w)
	a = m.M
	if bl == 0 {
		iR = 0
		d = c4
		c = T
		e = w
		f = iR
		g = I
		h = iR
		goto a
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	iS = 0
	iT = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[33])))
	tK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[98])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bl)
	a = m.M
	if tL < iS {
		d = c4
		c = T
		e = w
		f = bl
		g = I
		h = iS
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iU {
		goto aJ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iV
	if iV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iW {
		goto aK
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iX
	if iX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	iY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[84])))
	bP = Fn13450(m, tN)
	a = m.M
	if bP == 0 {
		i = 1
		j = 90
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bP
	aa = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if aa == 0 {
		da = 90
		db = bP
		dc = 0
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i2 {
		goto aN
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i3
	if i3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aN:
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = i4 + 1
df:
	c5 = 90
	P = Fn13452(m, aa)
	a = m.M
	if P == 0 {
		i5 = 0
		ov = c5
		eq = aa
		ow = i5
		ox = i5
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	dR = 0
	W = Fn13453(m, P)
	a = m.M
	if W == dR {
		ee = c5
		ef = aa
		eg = P
		eh = dR
		goto n
	}
	dS = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[108])))
	tO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[74])))
	tP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[109])))
	z = Fn13454(m, W, P, i8, i8, tO, tP)
	a = m.M
	if z == 0 {
		d = c5
		c = aa
		e = P
		f = 0
		g = W
		h = dR
		goto a
	}
	if P == aa {
		goto dg
	}
	i9 = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, z, tQ+106098, aa)
	a = m.M
	if tR < i9 {
		d = c5
		c = aa
		e = P
		f = z
		g = W
		h = i9
		goto a
	}
dg:
	ja = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ja {
		goto aP
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jb
	if jb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	jc = 0
	ad = m.Env.PyList_New(m, jc)
	a = m.M
	if ad == 0 {
		k = 90
		l = P
		n = z
		o = W
		p = jc
		goto c
	}
	jd = 93
	dT = 0
	b7 = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[110])))
	tT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[74])))
	tU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[33])))
	tV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[111])))
	at = Fn13456(m, b7+891872, tS, dT, tT, tU, tV)
	a = m.M
	if at == dT {
		d = jd
		c = ad
		e = P
		f = z
		g = W
		h = dT
		goto a
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tX = m.Env.PyList_Append(m, ad, at)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tZ = m.G9
	t0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[91])))
	if tY != tZ {
		goto dh
	}
	t1 = m.Env.PyDict_SetItem(m, z, je, at)
	a = m.M
	jf = t1
di:
	if 0 <= jf {
		goto dj
	}
	d = jd
	c = ad
	e = P
	f = z
	g = W
	h = at
	goto a
dh:
	t2 = m.Env.PyObject_SetItem(m, z, je, at)
	a = m.M
	jf = t2
	goto di
dj:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto aQ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aQ:
	ji = 97
	dU = 0
	b8 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[112])))
	t4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[74])))
	t5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[33])))
	t6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[113])))
	au = Fn13456(m, b8+891888, t3, dU, t4, t5, t6)
	a = m.M
	if au == dU {
		d = ji
		c = ad
		e = P
		f = z
		g = W
		h = dU
		goto a
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	t8 = m.Env.PyList_Append(m, ad, au)
	a = m.M
	t9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ua = m.G9
	ub = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[94])))
	if t9 != ua {
		goto dk
	}
	uc = m.Env.PyDict_SetItem(m, z, jj, au)
	a = m.M
	jk = uc
dl:
	if 0 <= jk {
		goto dm
	}
	d = ji
	c = ad
	e = P
	f = z
	g = W
	h = au
	goto a
dk:
	ud = m.Env.PyObject_SetItem(m, z, jj, au)
	a = m.M
	jk = ud
	goto dl
dm:
	jl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jl {
		goto aR
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jm
	if jm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aR:
	jn = 101
	dV = 0
	b9 = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[114])))
	uf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[74])))
	ug = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[33])))
	uh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[115])))
	av = Fn13456(m, b9+891904, ue, dV, uf, ug, uh)
	a = m.M
	if av == dV {
		d = jn
		c = ad
		e = P
		f = z
		g = W
		h = dV
		goto a
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	uj = m.Env.PyList_Append(m, ad, av)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ul = m.G9
	um = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[97])))
	if uk != ul {
		goto dn
	}
	un = m.Env.PyDict_SetItem(m, z, jo, av)
	a = m.M
	jp = un
do:
	if 0 <= jp {
		goto dp
	}
	d = jn
	c = ad
	e = P
	f = z
	g = W
	h = av
	goto a
dn:
	uo = m.Env.PyObject_SetItem(m, z, jo, av)
	a = m.M
	jp = uo
	goto do
dp:
	jq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jq {
		goto aS
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jr
	if jr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aS:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[108])))
	aP = Fn13455(m, W, uq, P, z)
	a = m.M
	if aP == 0 {
		d = 90
		c = ad
		e = P
		f = z
		g = W
		h = 0
		goto a
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fn13457(m, ad, aP)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ju = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[33])))
	ut = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[108])))
	uu = m.Env.PyDict_SetItem(m, us, ut, aP)
	a = m.M
	if !(0 <= uu) {
		k = 90
		l = P
		n = z
		o = W
		p = aP
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jv {
		goto aU
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jw
	if jw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	jx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jx {
		goto aV
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jy
	if jy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	jz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jz {
		goto aW
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jA
	if jA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	jB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jB {
		goto aX
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jC
	if jC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[84])))
	bQ = Fn13450(m, uw)
	a = m.M
	if bQ == 0 {
		i = 1
		j = 105
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bQ
	jD = 105
	dW = 0
	ab = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if ab == dW {
		or = jD
		os = bQ
		ot = dW
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jE {
		goto aY
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jF
	if jF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	jG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jG + 1
dq:
	A = Fn13452(m, ab)
	a = m.M
	if A == 0 {
		op = jD
		ep = ab
		oq = dW
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		goto aZ
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aZ:
	J = Fn13453(m, A)
	a = m.M
	if J == 0 {
		K = 105
		L = A
		N = ab
		O = 0
		goto f
	}
	c6 = 105
	dX = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[116])))
	ux = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[74])))
	uy = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[117])))
	t = Fn13454(m, J, A, jJ, jJ, ux, uy)
	a = m.M
	if t == 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = 0
		goto c
	}
	if A == ab {
		goto dr
	}
	uz = m.G1
	uA = m.Env.PyDict_SetItemString(m, t, uz+106098, ab)
	a = m.M
	if uA < 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = t
		goto c
	}
dr:
	jK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jK {
		goto a0
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jL
	if jL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	Q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if Q == 0 {
		k = c6
		l = J
		n = A
		o = 0
		p = t
		goto c
	}
	ca = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[118])))
	uC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[74])))
	uD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[33])))
	uE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[119])))
	aw = Fn13456(m, ca+891920, uB, 0, uC, uD, uE)
	a = m.M
	if aw == 0 {
		k = 108
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	uG = m.Env.PyList_Append(m, Q, aw)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uI = m.G9
	uJ = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[88])))
	if uH != uI {
		goto ds
	}
	uK = m.Env.PyDict_SetItem(m, t, jM, aw)
	a = m.M
	jN = uK
dt:
	if 0 <= jN {
		goto du
	}
	d = 108
	c = aw
	e = J
	f = A
	g = Q
	h = t
	goto a
ds:
	uL = m.Env.PyObject_SetItem(m, t, jM, aw)
	a = m.M
	jN = uL
	goto dt
du:
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	cb = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[120])))
	uN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[74])))
	uO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[33])))
	uP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[121])))
	aQ = Fn13456(m, cb+891936, uM, 0, uN, uO, uP)
	a = m.M
	if aQ == 0 {
		k = 114
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uS = m.G9
	uT = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[122])))
	if uR != uS {
		goto dv
	}
	uU = m.Env.PyDict_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uU
dw:
	if 0 <= jR {
		goto dx
	}
	d = 114
	c = aQ
	e = J
	f = A
	g = Q
	h = t
	goto a
dv:
	uV = m.Env.PyObject_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uV
	goto dw
dx:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto a2
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cc = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123])))
	uX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[74])))
	uY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[33])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[124])))
	ax = Fn13456(m, cc+891952, uW, 0, uX, uY, uZ)
	a = m.M
	if ax == 0 {
		k = 120
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	u1 = m.Env.PyList_Append(m, Q, ax)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u3 = m.G9
	u4 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[91])))
	if u2 != u3 {
		goto dy
	}
	u5 = m.Env.PyDict_SetItem(m, t, jU, ax)
	a = m.M
	jV = u5
dz:
	if 0 <= jV {
		goto dA
	}
	d = 120
	c = ax
	e = J
	f = A
	g = Q
	h = t
	goto a
dy:
	u6 = m.Env.PyObject_SetItem(m, t, jU, ax)
	a = m.M
	jV = u6
	goto dz
dA:
	jW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jW {
		goto a3
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jX
	if jX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	cd = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[125])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[33])))
	va = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
	ay = Fn13456(m, cd+891968, u7, 0, u8, u9, va)
	a = m.M
	if ay == 0 {
		k = 124
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	vc = m.Env.PyList_Append(m, Q, ay)
	a = m.M
	vd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ve = m.G9
	vf = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[94])))
	if vd != ve {
		goto dB
	}
	vg = m.Env.PyDict_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vg
dC:
	if 0 <= jZ {
		goto dD
	}
	d = 124
	c = ay
	e = J
	f = A
	g = Q
	h = t
	goto a
dB:
	vh = m.Env.PyObject_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vh
	goto dC
dD:
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j0 {
		goto a4
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j1
	if j1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	ce = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[127])))
	vj = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[74])))
	vk = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[33])))
	vl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[128])))
	az = Fn13456(m, ce+891984, vi, 0, vj, vk, vl)
	a = m.M
	if az == 0 {
		k = 131
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	vn = m.Env.PyList_Append(m, Q, az)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	vp = m.G9
	vq = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[97])))
	if vo != vp {
		goto dE
	}
	vr = m.Env.PyDict_SetItem(m, t, j2, az)
	a = m.M
	j3 = vr
dF:
	if 0 <= j3 {
		goto dG
	}
	d = 131
	c = az
	e = J
	f = A
	g = Q
	h = t
	goto a
dE:
	vs = m.Env.PyObject_SetItem(m, t, j2, az)
	a = m.M
	j3 = vs
	goto dF
dG:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a5
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[116])))
	aR = Fn13455(m, J, vu, A, t)
	a = m.M
	if aR == 0 {
		k = c6
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Fn13457(m, Q, aR)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j6 {
		goto a6
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j7
	if j7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	j8 = 0
	j9 = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[33])))
	vx = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[116])))
	vy = m.Env.PyDict_SetItem(m, vw, vx, aR)
	a = m.M
	if !(j8 <= vy) {
		d = 105
		c = aR
		e = J
		f = A
		g = j8
		h = t
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ka {
		goto a7
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kb
	if kb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	kc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kc {
		goto a8
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kd
	if kd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto a9
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	kg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kg {
		goto ba
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kh
	if kh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[129])))
	R = Fn13452(m, vA)
	a = m.M
	if R == 0 {
		i = 1
		j = 135
		goto b
	}
	ac = Fn13453(m, R)
	a = m.M
	if ac == 0 {
		ki = 0
		K = 135
		L = R
		N = ki
		O = ki
		goto f
	}
	dY = 135
	dZ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[130])))
	vB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
	vC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[131])))
	B = Fn13454(m, ac, R, kj, kj, vB, vC)
	a = m.M
	if B == 0 {
		c7 = dY
		c8 = ac
		c9 = R
		goto h
	}
	vD = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[129])))
	if R == kk {
		goto dH
	}
	kl = 0
	vE = m.G1
	vF = m.Env.PyDict_SetItemString(m, B, vE+106098, kk)
	a = m.M
	if vF < kl {
		k = dY
		l = ac
		n = R
		o = kl
		p = B
		goto c
	}
dH:
	km = 0
	cf = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[132])))
	vH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[74])))
	vI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[33])))
	vJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[133])))
	aS = Fn13456(m, cf+892000, vG, km, vH, vI, vJ)
	a = m.M
	if aS == 0 {
		k = 138
		l = ac
		n = R
		o = km
		p = B
		goto c
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vM = m.G9
	vN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[88])))
	if vL != vM {
		goto dI
	}
	vO = m.Env.PyDict_SetItem(m, B, kn, aS)
	a = m.M
	ko = vO
dJ:
	kp = 0
	if kp <= ko {
		goto dK
	}
	d = 138
	c = aS
	e = ac
	f = R
	g = kp
	h = B
	goto a
dI:
	vP = m.Env.PyObject_SetItem(m, B, kn, aS)
	a = m.M
	ko = vP
	goto dJ
dK:
	kq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kq {
		goto bb
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kr
	if kr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bb:
	ks = 0
	cg = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[134])))
	vR = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[74])))
	vS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	vT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[135])))
	aT = Fn13456(m, cg+892016, vQ, ks, vR, vS, vT)
	a = m.M
	if aT == 0 {
		k = 141
		l = ac
		n = R
		o = ks
		p = B
		goto c
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vW = m.G9
	vX = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[136])))
	if vV != vW {
		goto dL
	}
	vY = m.Env.PyDict_SetItem(m, B, kt, aT)
	a = m.M
	ku = vY
dM:
	kv = 0
	if kv <= ku {
		goto dN
	}
	d = 141
	c = aT
	e = ac
	f = R
	g = kv
	h = B
	goto a
dL:
	vZ = m.Env.PyObject_SetItem(m, B, kt, aT)
	a = m.M
	ku = vZ
	goto dM
dN:
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto bc
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	ky = 0
	ch = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[137])))
	v1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[74])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[33])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	aU = Fn13456(m, ch+892032, v0, ky, v1, v2, v3)
	a = m.M
	if aU == 0 {
		k = 145
		l = ac
		n = R
		o = ky
		p = B
		goto c
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	v6 = m.G9
	v7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[139])))
	if v5 != v6 {
		goto dO
	}
	v8 = m.Env.PyDict_SetItem(m, B, kz, aU)
	a = m.M
	kA = v8
dP:
	kB = 0
	if kB <= kA {
		goto dQ
	}
	d = 145
	c = aU
	e = ac
	f = R
	g = kB
	h = B
	goto a
dO:
	v9 = m.Env.PyObject_SetItem(m, B, kz, aU)
	a = m.M
	kA = v9
	goto dP
dQ:
	kC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kC {
		goto bd
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kD
	if kD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[130])))
	bm = Fn13455(m, ac, wb, R, B)
	a = m.M
	if bm == 0 {
		k = dY
		l = ac
		n = R
		o = 0
		p = B
		goto c
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	kE = 0
	kF = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[33])))
	we = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[130])))
	wf = m.Env.PyDict_SetItem(m, wd, we, bm)
	a = m.M
	if !(kE <= wf) {
		d = 135
		c = bm
		e = ac
		f = R
		g = kE
		h = B
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kG {
		goto be
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kH
	if kH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
be:
	kI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kI {
		goto bf
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kJ
	if kJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bf:
	kK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kK {
		goto bg
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kL
	if kL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kM {
		goto bh
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kN
	if kN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	kO = 0
	ci = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[140])))
	wh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[74])))
	wi = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33])))
	wj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[141])))
	bn = Fn13456(m, ci+892048, wg, kO, wh, wi, wj)
	a = m.M
	if bn == 0 {
		i = 1
		j = 149
		goto b
	}
	wk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	kP = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[33])))
	wm = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[140])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, bn)
	a = m.M
	if !(0 <= wn) {
		K = 149
		L = bn
		N = 0
		O = kO
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kQ {
		goto bi
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kR
	if kR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bi:
	kS = 0
	cj = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[142])))
	wp = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[74])))
	wq = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[33])))
	wr = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[143])))
	bo = Fn13456(m, cj+892064, wo, kS, wp, wq, wr)
	a = m.M
	if bo == 0 {
		i = 1
		j = 171
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	kT = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[33])))
	wu = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[142])))
	wv = m.Env.PyDict_SetItem(m, wt, wu, bo)
	a = m.M
	if !(0 <= wv) {
		K = 171
		L = bo
		N = 0
		O = kS
		goto f
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	ck = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[144])))
	wx = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[74])))
	wy = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[33])))
	wz = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[145])))
	aV = Fn13456(m, ck+892080, ww, 0, wx, wy, wz)
	a = m.M
	if aV == 0 {
		i = 1
		j = 193
		goto b
	}
	wA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	wB = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = d0
	kW = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < kW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = kW + 1
dR:
	d1 = 0
	kX = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[33])))
	wD = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[144])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, aV)
	a = m.M
	if !(d1 <= wE) {
		K = 193
		L = aV
		N = 0
		O = d1
		goto f
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kY {
		goto bk
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kZ
	if kZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[48])))
	aW = Fn13450(m, wG)
	a = m.M
	if aW == 0 {
		i = 1
		j = 255
		goto b
	}
	wH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[147])))
	wI = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if k1 == 0 {
		goto dS
	}
	wJ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, aW, k0)
	a = m.M
	bp = wJ
dT:
	if bp == 0 {
		ok = aW
		ol = d1
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k2 {
		goto bl
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k3
	if k3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bl:
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[148])))
	bR = Fn13458(m, bp, wM)
	a = m.M
	if bR != 0 {
		goto dU
	}
	c7 = 255
	c8 = bp
	c9 = 0
	goto h
dS:
	wK = m.Env.PyObject_GetAttr(m, aW, k0)
	a = m.M
	bp = wK
	goto dT
dU:
	k4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bm:
	k6 = 0
	k7 = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[33])))
	wO = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[149])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, bR)
	a = m.M
	if wP < k6 {
		ok = bR
		ol = k6
		goto ak
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bn:
	d2 = 0
	cl = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[150])))
	wR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	wS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[33])))
	wT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[151])))
	ak = Fn13456(m, cl+892096, wQ, d2, wR, wS, wT)
	a = m.M
	if ak == 0 {
		i = 1
		j = 257
		goto b
	}
	wU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[152])))
	la = m.Env.PyObject_CallObject(m, wW, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = la
	d3 = 257
	if la == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[58])))
	lb = Fn13450(m, wY)
	a = m.M
	if lb == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(wZ)+8)) = lb
	w0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = w0 + 8233
	lc = 0
	ld = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[33])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[150])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, ak)
	a = m.M
	if !(lc <= w3) {
		K = d3
		L = ak
		N = 0
		O = lc
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bo:
	cm = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[153])))
	w5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[74])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[33])))
	w7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[154])))
	aX = Fn13456(m, cm+892112, w4, 0, w5, w6, w7)
	a = m.M
	if aX == 0 {
		i = 1
		j = 309
		goto b
	}
	w8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	w9 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = d4
	lg = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lg {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = lg + 1
dV:
	d5 = 0
	lh = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[33])))
	xb = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[153])))
	xc = m.Env.PyDict_SetItem(m, xa, xb, aX)
	a = m.M
	if !(d5 <= xc) {
		K = 309
		L = aX
		N = 0
		O = d5
		goto f
	}
	li = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[155])))
	q = Fn13452(m, xe)
	a = m.M
	if q == 0 {
		i = 1
		j = 320
		goto b
	}
	r = Fn13453(m, q)
	a = m.M
	if r == 0 {
		K = 320
		L = q
		N = 0
		O = d5
		goto f
	}
	d6 = 320
	d7 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[156])))
	xf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[74])))
	xg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[157])))
	b = Fn13454(m, r, q, lk, lk, xf, xg)
	a = m.M
	if b == 0 {
		c7 = d6
		c8 = r
		c9 = q
		goto h
	}
	xh = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[155])))
	if q == ll {
		goto dW
	}
	lm = 0
	xi = m.G1
	xj = m.Env.PyDict_SetItemString(m, b, xi+106098, ll)
	a = m.M
	if xj < lm {
		k = d6
		l = r
		n = q
		o = lm
		p = b
		goto c
	}
dW:
	ln = 0
	cn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[158])))
	xl = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[74])))
	xm = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[33])))
	xn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[159])))
	aY = Fn13456(m, cn+892128, xk, ln, xl, xm, xn)
	a = m.M
	if aY == 0 {
		k = 323
		l = r
		n = q
		o = ln
		p = b
		goto c
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xq = m.G9
	xr = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[88])))
	if xp != xq {
		goto dX
	}
	xs = m.Env.PyDict_SetItem(m, b, lo, aY)
	a = m.M
	lp = xs
dY:
	lq = 0
	if lq <= lp {
		goto dZ
	}
	d = 323
	c = aY
	e = r
	f = q
	g = lq
	h = b
	goto a
dX:
	xt = m.Env.PyObject_SetItem(m, b, lo, aY)
	a = m.M
	lp = xt
	goto dY
dZ:
	lr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lr {
		goto bq
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ls
	if ls != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bq:
	lt = 0
	co = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[160])))
	xv = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[74])))
	xw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[33])))
	xx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[161])))
	aZ = Fn13456(m, co+892144, xu, lt, xv, xw, xx)
	a = m.M
	if aZ == 0 {
		k = 332
		l = r
		n = q
		o = lt
		p = b
		goto c
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	xz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xA = m.G9
	xB = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[162])))
	if xz != xA {
		goto d0
	}
	xC = m.Env.PyDict_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xC
d1:
	lw = 0
	if lw <= lv {
		goto d2
	}
	d = 332
	c = aZ
	e = r
	f = q
	g = lw
	h = b
	goto a
d0:
	xD = m.Env.PyObject_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xD
	goto d1
d2:
	lx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lx {
		goto br
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ly
	if ly != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	lz = 0
	cp = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[163])))
	xF = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[74])))
	xG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[33])))
	xH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[164])))
	a0 = Fn13456(m, cp+892160, xE, lz, xF, xG, xH)
	a = m.M
	if a0 == 0 {
		k = 339
		l = r
		n = q
		o = lz
		p = b
		goto c
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xK = m.G9
	xL = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[165])))
	if xJ != xK {
		goto d3
	}
	xM = m.Env.PyDict_SetItem(m, b, lA, a0)
	a = m.M
	lB = xM
d4:
	lC = 0
	if lC <= lB {
		goto d5
	}
	d = 339
	c = a0
	e = r
	f = q
	g = lC
	h = b
	goto a
d3:
	xN = m.Env.PyObject_SetItem(m, b, lA, a0)
	a = m.M
	lB = xN
	goto d4
d5:
	lD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lD {
		goto bs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lE
	if lE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bs:
	lF = 0
	cq = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[166])))
	xP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[74])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[33])))
	xR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[167])))
	a1 = Fn13456(m, cq+892176, xO, lF, xP, xQ, xR)
	a = m.M
	if a1 == 0 {
		k = 359
		l = r
		n = q
		o = lF
		p = b
		goto c
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G9
	xV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[168])))
	if xT != xU {
		goto d6
	}
	xW = m.Env.PyDict_SetItem(m, b, lG, a1)
	a = m.M
	lH = xW
d7:
	lI = 0
	if lI <= lH {
		goto d8
	}
	d = 359
	c = a1
	e = r
	f = q
	g = lI
	h = b
	goto a
d6:
	xX = m.Env.PyObject_SetItem(m, b, lG, a1)
	a = m.M
	lH = xX
	goto d7
d8:
	lJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lJ {
		goto bt
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lK
	if lK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bt:
	lL = 0
	cr = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[169])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[74])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[33])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[170])))
	a2 = Fn13456(m, cr+892192, xY, lL, xZ, x0, x1)
	a = m.M
	if a2 == 0 {
		k = 378
		l = r
		n = q
		o = lL
		p = b
		goto c
	}
	x2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x4 = m.G9
	x5 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[67])))
	if x3 != x4 {
		goto d9
	}
	x6 = m.Env.PyDict_SetItem(m, b, lM, a2)
	a = m.M
	lN = x6
ea:
	lO = 0
	if lO <= lN {
		goto eb
	}
	d = 378
	c = a2
	e = r
	f = q
	g = lO
	h = b
	goto a
d9:
	x7 = m.Env.PyObject_SetItem(m, b, lM, a2)
	a = m.M
	lN = x7
	goto ea
eb:
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		goto bu
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lQ
	if lQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bu:
	lR = 0
	cs = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[171])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[74])))
	ya = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[33])))
	yb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[172])))
	a3 = Fn13456(m, cs+892208, x8, lR, x9, ya, yb)
	a = m.M
	if a3 == 0 {
		k = 383
		l = r
		n = q
		o = lR
		p = b
		goto c
	}
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ye = m.G9
	yf = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[66])))
	if yd != ye {
		goto ec
	}
	yg = m.Env.PyDict_SetItem(m, b, lS, a3)
	a = m.M
	lT = yg
ed:
	lU = 0
	if lU <= lT {
		goto ee
	}
	d = 383
	c = a3
	e = r
	f = q
	g = lU
	h = b
	goto a
ec:
	yh = m.Env.PyObject_SetItem(m, b, lS, a3)
	a = m.M
	lT = yh
	goto ed
ee:
	lV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lV {
		goto bv
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lW
	if lW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bv:
	lX = 0
	ct = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[173])))
	yj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[74])))
	yk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[33])))
	yl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[174])))
	a4 = Fn13456(m, ct+892224, yi, lX, yj, yk, yl)
	a = m.M
	if a4 == 0 {
		k = 388
		l = r
		n = q
		o = lX
		p = b
		goto c
	}
	ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yo = m.G9
	yp = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[175])))
	if yn != yo {
		goto ef
	}
	yq = m.Env.PyDict_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yq
eg:
	l1 = 0
	if l1 <= lZ {
		goto eh
	}
	d = 388
	c = a4
	e = r
	f = q
	g = l1
	h = b
	goto a
ef:
	yr = m.Env.PyObject_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yr
	goto eg
eh:
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < l2 {
		goto bw
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = l3
	if l3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bw:
	l4 = 0
	cu = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[176])))
	yt = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[74])))
	yu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[33])))
	yv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[177])))
	a5 = Fn13456(m, cu+892240, ys, l4, yt, yu, yv)
	a = m.M
	if a5 == 0 {
		k = 393
		l = r
		n = q
		o = l4
		p = b
		goto c
	}
	yw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yy = m.G9
	yz = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[178])))
	if yx != yy {
		goto ei
	}
	yA = m.Env.PyDict_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yA
ej:
	l7 = 0
	if l7 <= l6 {
		goto ek
	}
	d = 393
	c = a5
	e = r
	f = q
	g = l7
	h = b
	goto a
ei:
	yB = m.Env.PyObject_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yB
	goto ej
ek:
	l8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < l8 {
		goto bx
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = l9
	if l9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	ma = 0
	cv = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[179])))
	yD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[74])))
	yE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[33])))
	yF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[180])))
	a6 = Fn13456(m, cv+892256, yC, ma, yD, yE, yF)
	a = m.M
	if a6 == 0 {
		k = 403
		l = r
		n = q
		o = ma
		p = b
		goto c
	}
	yG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yI = m.G9
	yJ = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[181])))
	if yH != yI {
		goto el
	}
	yK = m.Env.PyDict_SetItem(m, b, mb, a6)
	a = m.M
	mc = yK
em:
	md = 0
	if md <= mc {
		goto en
	}
	d = 403
	c = a6
	e = r
	f = q
	g = md
	h = b
	goto a
el:
	yL = m.Env.PyObject_SetItem(m, b, mb, a6)
	a = m.M
	mc = yL
	goto em
en:
	me = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	mg = 0
	cw = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[182])))
	yN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[74])))
	yO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[33])))
	yP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[183])))
	aA = Fn13456(m, cw+892272, yM, mg, yN, yO, yP)
	a = m.M
	if aA == 0 {
		k = 424
		l = r
		n = q
		o = mg
		p = b
		goto c
	}
	yQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yR = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = d8
	mh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < mh {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = mh + 1
eo:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yT = m.G9
	yU = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[184])))
	if yS != yT {
		goto ep
	}
	yV = m.Env.PyDict_SetItem(m, b, mi, aA)
	a = m.M
	mj = yV
eq:
	mk = 0
	if mk <= mj {
		goto er
	}
	d = 424
	c = aA
	e = r
	f = q
	g = mk
	h = b
	goto a
ep:
	yW = m.Env.PyObject_SetItem(m, b, mi, aA)
	a = m.M
	mj = yW
	goto eq
er:
	ml = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ml {
		goto bz
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mm
	if mm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	mn = 0
	cx = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[185])))
	yY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[74])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[33])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[186])))
	aB = Fn13456(m, cx+892288, yX, mn, yY, yZ, y0)
	a = m.M
	if aB == 0 {
		k = 461
		l = r
		n = q
		o = mn
		p = b
		goto c
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	y2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = d9
	mo = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mo {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mo + 1
es:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y4 = m.G9
	y5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[187])))
	if y3 != y4 {
		goto et
	}
	y6 = m.Env.PyDict_SetItem(m, b, mp, aB)
	a = m.M
	mq = y6
eu:
	mr = 0
	if mr <= mq {
		goto ev
	}
	d = 461
	c = aB
	e = r
	f = q
	g = mr
	h = b
	goto a
et:
	y7 = m.Env.PyObject_SetItem(m, b, mp, aB)
	a = m.M
	mq = y7
	goto eu
ev:
	ms = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ms {
		goto bA
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mt
	if mt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	mu = 0
	cy = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[188])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[74])))
	za = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[33])))
	zb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[189])))
	a7 = Fn13456(m, cy+892304, y8, mu, y9, za, zb)
	a = m.M
	if a7 == 0 {
		k = 495
		l = r
		n = q
		o = mu
		p = b
		goto c
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	zd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ze = m.G9
	zf = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[190])))
	if zd != ze {
		goto ew
	}
	zg = m.Env.PyDict_SetItem(m, b, mv, a7)
	a = m.M
	mw = zg
ex:
	mx = 0
	if mx <= mw {
		goto ey
	}
	d = 495
	c = a7
	e = r
	f = q
	g = mx
	h = b
	goto a
ew:
	zh = m.Env.PyObject_SetItem(m, b, mv, a7)
	a = m.M
	mw = zh
	goto ex
ey:
	my = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < my {
		goto bB
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mz
	if mz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bB:
	mA = 0
	cz = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[191])))
	zj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[74])))
	zk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[33])))
	zl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[192])))
	a8 = Fn13456(m, cz+892320, zi, mA, zj, zk, zl)
	a = m.M
	if a8 == 0 {
		k = 536
		l = r
		n = q
		o = mA
		p = b
		goto c
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	zn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zo = m.G9
	zp = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[193])))
	if zn != zo {
		goto ez
	}
	zq = m.Env.PyDict_SetItem(m, b, mB, a8)
	a = m.M
	mC = zq
eA:
	mD = 0
	if mD <= mC {
		goto eB
	}
	d = 536
	c = a8
	e = r
	f = q
	g = mD
	h = b
	goto a
ez:
	zr = m.Env.PyObject_SetItem(m, b, mB, a8)
	a = m.M
	mC = zr
	goto eA
eB:
	mE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mE {
		goto bC
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mF
	if mF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bC:
	mG = 0
	cA = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[194])))
	zt = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[74])))
	zu = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[33])))
	zv = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[195])))
	a9 = Fn13456(m, cA+892336, zs, mG, zt, zu, zv)
	a = m.M
	if a9 == 0 {
		k = 551
		l = r
		n = q
		o = mG
		p = b
		goto c
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	zx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zy = m.G9
	zz = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[196])))
	if zx != zy {
		goto eC
	}
	zA = m.Env.PyDict_SetItem(m, b, mH, a9)
	a = m.M
	mI = zA
eD:
	mJ = 0
	if mJ <= mI {
		goto eE
	}
	d = 551
	c = a9
	e = r
	f = q
	g = mJ
	h = b
	goto a
eC:
	zB = m.Env.PyObject_SetItem(m, b, mH, a9)
	a = m.M
	mI = zB
	goto eD
eE:
	mK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mK {
		goto bD
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mL
	if mL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bD:
	mM = 0
	cB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[197])))
	zD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[74])))
	zE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[33])))
	zF = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[198])))
	ba = Fn13456(m, cB+892352, zC, mM, zD, zE, zF)
	a = m.M
	if ba == 0 {
		k = 566
		l = r
		n = q
		o = mM
		p = b
		goto c
	}
	zG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	zH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zI = m.G9
	zJ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[199])))
	if zH != zI {
		goto eF
	}
	zK = m.Env.PyDict_SetItem(m, b, mN, ba)
	a = m.M
	mO = zK
eG:
	mP = 0
	if mP <= mO {
		goto eH
	}
	d = 566
	c = ba
	e = r
	f = q
	g = mP
	h = b
	goto a
eF:
	zL = m.Env.PyObject_SetItem(m, b, mN, ba)
	a = m.M
	mO = zL
	goto eG
eH:
	mQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mQ {
		goto bE
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mR
	if mR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bE:
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[52])))
	bb = Fn13450(m, zN)
	a = m.M
	if bb == 0 {
		k = 593
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zO = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[200])))
	zP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mT == 0 {
		goto eI
	}
	zQ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, bb, mS)
	a = m.M
	bq = zQ
eJ:
	if bq != 0 {
		goto eK
	}
	d = 593
	c = bb
	e = r
	f = q
	g = 0
	h = b
	goto a
eI:
	zR = m.Env.PyObject_GetAttr(m, bb, mS)
	a = m.M
	bq = zR
	goto eJ
eK:
	mU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mU {
		goto bF
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mV
	if mV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bF:
	br = Fn13460(m, bq)
	a = m.M
	if br == 0 {
		k = 593
		l = r
		n = q
		o = bq
		p = b
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mW {
		goto bG
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mX
	if mX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bG:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zT = m.G9
	zU = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[201])))
	if zS != zT {
		goto eL
	}
	zV = m.Env.PyDict_SetItem(m, b, mY, br)
	a = m.M
	mZ = zV
eM:
	m0 = 0
	if m0 <= mZ {
		goto eN
	}
	d = 593
	c = br
	e = r
	f = q
	g = m0
	h = b
	goto a
eL:
	zW = m.Env.PyObject_SetItem(m, b, mY, br)
	a = m.M
	mZ = zW
	goto eM
eN:
	m1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < m1 {
		goto bH
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = m2
	if m2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bH:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[156])))
	bs = Fn13455(m, r, zY, q, b)
	a = m.M
	if bs == 0 {
		k = d6
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	m3 = 0
	m4 = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[33])))
	z1 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[156])))
	z2 = m.Env.PyDict_SetItem(m, z0, z1, bs)
	a = m.M
	if !(m3 <= z2) {
		d = 320
		c = bs
		e = r
		f = q
		g = m3
		h = b
		goto a
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < m5 {
		goto bI
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = m6
	if m6 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bI:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < m7 {
		goto bJ
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = m8
	if m8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m9 {
		goto bK
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = na
	if na != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nb {
		goto bL
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nc
	if nc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[202])))
	x = Fn13452(m, z4)
	a = m.M
	if x == 0 {
		i = 1
		j = 595
		goto b
	}
	y = Fn13453(m, x)
	a = m.M
	if y == 0 {
		nd = 0
		K = 595
		L = x
		N = nd
		O = nd
		goto f
	}
	ea = 595
	eb = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[203])))
	z5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[74])))
	z6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[204])))
	s = Fn13454(m, y, x, ne, ne, z5, z6)
	a = m.M
	if s == 0 {
		c7 = ea
		c8 = y
		c9 = x
		goto h
	}
	z7 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[202])))
	if x == nf {
		goto eO
	}
	ng = 0
	z8 = m.G1
	z9 = m.Env.PyDict_SetItemString(m, s, z8+106098, nf)
	a = m.M
	if z9 < ng {
		k = ea
		l = y
		n = x
		o = ng
		p = s
		goto c
	}
eO:
	nh = 0
	cC = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[205])))
	Ab = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[74])))
	Ac = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[33])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[206])))
	bc = Fn13456(m, cC+892368, Aa, nh, Ab, Ac, Ad)
	a = m.M
	if bc == 0 {
		k = 598
		l = y
		n = x
		o = nh
		p = s
		goto c
	}
	Ae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ag = m.G9
	Ah = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[207])))
	if Af != Ag {
		goto eP
	}
	Ai = m.Env.PyDict_SetItem(m, s, ni, bc)
	a = m.M
	nj = Ai
eQ:
	nk = 0
	if nk <= nj {
		goto eR
	}
	d = 598
	c = bc
	e = y
	f = x
	g = nk
	h = s
	goto a
eP:
	Aj = m.Env.PyObject_SetItem(m, s, ni, bc)
	a = m.M
	nj = Aj
	goto eQ
eR:
	nl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bM:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		k = 610
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	nn = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[208])))
	Am = m.G5
	An = m.Env.PyDict_SetItem(m, ah, Al, Am)
	a = m.M
	if !(nn <= An) {
		d = 610
		c = ah
		e = y
		f = x
		g = nn
		h = s
		goto a
	}
	no = 0
	np = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[209])))
	Ap = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[40])))
	Aq = m.Env.PyDict_SetItem(m, ah, Ao, Ap)
	a = m.M
	if !(no <= Aq) {
		d = 610
		c = ah
		e = y
		f = x
		g = no
		h = s
		goto a
	}
	nq = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[210])))
	At = m.G5
	Au = m.Env.PyDict_SetItem(m, ah, As, At)
	a = m.M
	if !(nq <= Au) {
		d = 610
		c = ah
		e = y
		f = x
		g = nq
		h = s
		goto a
	}
	cD = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[211])))
	Aw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[74])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[33])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[212])))
	aC = Fn13456(m, cD+892384, Av, 0, Aw, Ax, Ay)
	a = m.M
	if aC == 0 {
		d = 610
		c = ah
		e = y
		f = x
		g = 0
		h = s
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ah
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE + 1
	if cE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	AA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AB = m.G9
	AC = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[213])))
	if AA != AB {
		goto eS
	}
	AD = m.Env.PyDict_SetItem(m, s, nr, aC)
	a = m.M
	ns = AD
eT:
	if 0 <= ns {
		goto eU
	}
	k = 610
	l = y
	n = x
	o = aC
	p = s
	goto c
eS:
	AE = m.Env.PyObject_SetItem(m, s, nr, aC)
	a = m.M
	ns = AE
	goto eT
eU:
	nt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nt {
		goto bN
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nu
	if nu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bN:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		k = 680
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[214])))
	AH = m.G30
	AI = m.Env.PyDict_SetItem(m, aD, AG, AH)
	a = m.M
	if !(0 <= AI) {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	cF = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[215])))
	AK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[74])))
	AL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[33])))
	AM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[216])))
	ao = Fn13456(m, cF+892400, AJ, 0, AK, AL, AM)
	a = m.M
	if ao == 0 {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	AO = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ec
	nv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nv {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = nv + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = aD
	cG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG + 1
	if cG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	AP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AQ = m.G9
	AR = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[218])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, s, nw, ao)
	a = m.M
	nx = AS
eX:
	ny = 0
	if ny <= nx {
		goto eY
	}
	d = 680
	c = ao
	e = y
	f = x
	g = ny
	h = s
	goto a
eW:
	AT = m.Env.PyObject_SetItem(m, s, nw, ao)
	a = m.M
	nx = AT
	goto eX
eY:
	nz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nz {
		goto bO
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nA
	if nA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bO:
	nB = 0
	cH = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[219])))
	AV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[74])))
	AW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	AX = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[220])))
	bd = Fn13456(m, cH+892416, AU, nB, AV, AW, AX)
	a = m.M
	if bd == 0 {
		k = 696
		l = y
		n = x
		o = nB
		p = s
		goto c
	}
	AY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	AZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A0 = m.G9
	A1 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[136])))
	if AZ != A0 {
		goto eZ
	}
	A2 = m.Env.PyDict_SetItem(m, s, nC, bd)
	a = m.M
	nD = A2
e0:
	nE = 0
	if nE <= nD {
		goto e1
	}
	d = 696
	c = bd
	e = y
	f = x
	g = nE
	h = s
	goto a
eZ:
	A3 = m.Env.PyObject_SetItem(m, s, nC, bd)
	a = m.M
	nD = A3
	goto e0
e1:
	nF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nF {
		goto bP
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nG
	if nG != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bP:
	nH = 0
	cI = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[221])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[74])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[33])))
	A7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[222])))
	be = Fn13456(m, cI+892432, A4, nH, A5, A6, A7)
	a = m.M
	if be == 0 {
		k = 699
		l = y
		n = x
		o = nH
		p = s
		goto c
	}
	A8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ba = m.G9
	Bb = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[139])))
	if A9 != Ba {
		goto e2
	}
	Bc = m.Env.PyDict_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bc
e3:
	nK = 0
	if nK <= nJ {
		goto e4
	}
	d = 699
	c = be
	e = y
	f = x
	g = nK
	h = s
	goto a
e2:
	Bd = m.Env.PyObject_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bd
	goto e3
e4:
	nL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bQ:
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[203])))
	bt = Fn13455(m, y, Bf, x, s)
	a = m.M
	if bt == 0 {
		k = ea
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	Bg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	nN = 0
	nO = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[33])))
	Bi = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[203])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bt)
	a = m.M
	if !(nN <= Bj) {
		d = 595
		c = bt
		e = y
		f = x
		g = nN
		h = s
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nP {
		goto bR
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nQ
	if nQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bR:
	nR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nR {
		goto bS
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nS
	if nS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bS:
	nT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nT {
		goto bT
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nU
	if nU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bT:
	nV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nV {
		goto bU
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nW
	if nW != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bU:
	Bk = m.G6
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = Bl
	X = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if X == 0 {
		i = 1
		j = 704
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nX {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = nX + 1
e5:
	ai = Fn13452(m, X)
	a = m.M
	if ai == 0 {
		nY = 0
		k = 704
		l = X
		n = X
		o = nY
		p = nY
		goto c
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nZ {
		goto bV
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n0
	if n0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bV:
	ap = Fn13453(m, ai)
	a = m.M
	if ap == 0 {
		K = 704
		L = X
		N = 0
		O = ai
		goto f
	}
	ed = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[81])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[74])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[223])))
	aE = Fn13454(m, ap, ai, n1, n1, Bm, Bn)
	a = m.M
	if aE == 0 {
		k = 704
		l = ap
		n = X
		o = 0
		p = ai
		goto c
	}
	if ai == X {
		goto e6
	}
	n2 = 0
	Bo = m.G1
	Bp = m.Env.PyDict_SetItemString(m, aE, Bo+106098, X)
	a = m.M
	if !(n2 <= Bp) {
		d = 704
		c = aE
		e = ap
		f = X
		g = n2
		h = ai
		goto a
	}
e6:
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto bW
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n4
	if n4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bW:
	n5 = 704
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[81])))
	bu = Fn13455(m, ap, Br, ai, aE)
	a = m.M
	if bu != 0 {
		goto cL
	}
	ee = n5
	ef = aE
	eg = ap
	eh = ai
	goto n
cM:
	oi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oi {
		goto g
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = oj
	if oj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto g
b1:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto g
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+75763)
	a = m.M
	goto g
b3:
	oS = 0
	goto b4
}
func Fn13635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, rn, b, c, de, ro, rp, fW, rq, rr, rs, rt, ru, fX, fY, rv int32
	var df, rw, aN, fZ, f0, rx, ry, rz, dg, U, rA, f1, rB, f2, rC, rD int32
	var dh, f3, f4, di, rE, rF, dj, dk, f5, f6, dl, dm, dn, f7, f8, ba int32
	var bb, f9, rG, rH, rI, bc, ga, gb, do, gc, gd, ge, rJ, gf, dp, gg int32
	var gh, rK, gi, rL, dq, dr, gj, gk, rM, gl, gm, gn, rN, ds, rO, aO int32
	var gp, gq, rP, rQ, rR, dt, bd, rS, rT, du, dv, gr, gs, dw, dx, dy int32
	var gt, gu, be, bf, rU, rV, rW, rX, bg, gv, gw, dz, gx, gy, gz, J int32
	var dA, rY, gA, gB, V, rZ, gC, gD, dB, bh, gE, r0, gF, gG, gH, W int32
	var gI, gJ, gK, bi, r1, X, gL, r2, dC, bj, gM, gN, gO, gP, aP, gQ int32
	var gR, gS, r3, r4, bk, gT, gU, gV, gW, gX, bl, gY, gZ, dD, g0, g1 int32
	var r5, dE, Y, r6, g2, dF, g3, dG, g4, r7, g5, Z, g6, bm, dH, g7 int32
	var r8, g8, g9, aQ, r9, sa, ha, hb, hc, hd, sb, sc, he, hf, sd, se int32
	var aa, hg, sf, aR, sg, sh, si, sj, sk, ar, hh, hi, sl, sm, hj, sn int32
	var so, sp, aS, bn, hk, dI, hl, hm, sq, sr, ss, hn, dJ, ho, hp, hq int32
	var hr, st, dK, dL, hs, su, dM, sv, aT, ht, hu, sw, sx, sy, dN, K int32
	var hv, sz, dO, sA, bo, hw, hx, sB, sC, sD, hy, sE, sF, dP, as, hz int32
	var hA, dQ, dR, hB, hC, ab, bp, bq, sG, sH, sI, sJ, br, hD, hE, dS int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, bs, hN, hO, hP, bt, hQ, hR, hS int32
	var ac, sK, hT, sL, hU, sM, sN, sO, hV, sP, sQ, sR, sS, at, hW, hX int32
	var hY, hZ, h0, aU, aV, L, bu, h1, h2, au, h3, bv, h4, h5, h6, bw int32
	var h7, h8, bx, h9, ia, ib, ic, sT, dT, sU, dU, by, E, id, ie, dV int32
	var ig, ih, ii, sV, sW, sX, sY, sZ, dW, ij, ik, s0, s1, s2, dX, s3 int32
	var s4, s5, dY, s6, s7, s8, il, im, s9, ta, tb, dZ, bz, in, io, d0 int32
	var ip, tc, d1, td, bA, iq, ir, te, tf, tg, is, it, th, iu, ti, tj int32
	var tk, d2, d3, iv, tl, tm, iw, ix, d4, tn, to, av, d5, iy, iz, d6 int32
	var d7, d8, iA, iB, N, bB, bC, tp, tq, tr, ts, ad, iC, tt, tu, iD int32
	var iE, d9, iF, iG, iH, iI, ea, iJ, iK, iL, iM, iN, eb, iO, iP, iQ int32
	var bD, iR, iS, bE, iT, iU, ec, ed, bF, bG, aw, iV, tv, tw, tx, ty int32
	var tz, tA, tB, iW, iX, iY, tC, tD, tE, iZ, tF, bH, tG, i0, i1, tH int32
	var i2, tI, tJ, tK, i3, i4, tL, ee, tM, aW, i5, i6, tN, tO, tP, i7 int32
	var F, tQ, i8, tR, i9, tS, tT, ef, eg, ja, jb, eh, tU, tV, ei, ej int32
	var jc, jd, ek, el, em, je, jf, bI, bJ, jg, tW, tX, tY, bK, jh, ji int32
	var en, jj, jk, bL, jl, tZ, jm, eo, jn, jo, bM, t0, ep, jp, jq, jr int32
	var t1, t2, t3, js, bN, jt, t4, t5, t6, ax, t7, t8, ju, eq, jv, jw int32
	var t9, ua, ub, jx, O, uc, ae, jy, ud, ue, uf, ug, ay, jz, jA, jB int32
	var jC, er, uh, ui, es, et, jD, jE, eu, ev, ew, jF, jG, bO, bP, uj int32
	var uk, ul, um, jH, jI, jJ, ex, jK, jL, jM, jN, ey, ez, jO, jP, un int32
	var jQ, uo, jR, up, uq, v, jS, jT, ur, jU, us, ut, uu, jV, uv, bQ int32
	var jW, jX, jY, jZ, eA, bR, j0, j1, j2, bS, j3, uw, ux, uy, uz, j4 int32
	var uA, j5, uB, uC, aX, eB, aY, uD, j6, j7, af, uE, j8, j9, eC, i int32
	var ka, uF, kb, kc, kd, ag, ke, kf, kg, bT, uG, eD, kh, uH, eE, eF int32
	var ki, kj, eG, eH, eI, kk, kl, bU, bV, km, uI, uJ, aZ, bW, kn, ko int32
	var eJ, kp, kq, kr, ks, kt, eK, ku, kv, uK, eL, P, uL, kw, a0, kx int32
	var bX, ky, uM, ah, w, x, bY, uN, kz, uO, kA, uP, uQ, bZ, eM, kB int32
	var kC, eN, b0, b1, uR, kD, uS, kE, uT, uU, kF, eO, kG, kH, kI, b2 int32
	var uV, kJ, uW, kK, uX, uY, y, kL, kM, uZ, u0, u1, kN, kO, eP, kP int32
	var kQ, kR, b3, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, u2, k3 int32
	var u3, k4, u4, eQ, k5, u5, u6, u7, ai, k6, b4, k7, k8, a1, k9, b5 int32
	var la, lb, lc, b6, ld, le, lf, b7, lg, lh, li, lj, u8, u9, az, b8 int32
	var va, lk, vb, vc, vd, ll, ve, vf, vg, vh, o, lm, ln, eR, lo, lp int32
	var lq, vi, vj, vk, vl, vm, eS, lr, ls, vn, vo, vp, eT, b9, lt, lu int32
	var lv, ca, lw, lx, ly, lz, lA, lB, cb, lC, lD, lE, lF, lG, lH, lI int32
	var vq, vr, lJ, vs, vt, vu, vv, aj, lK, lL, eU, lM, lN, lO, cc, lP int32
	var vw, lQ, cd, vx, vy, a2, ce, lR, lS, vz, vA, lT, lU, lV, lW, eV int32
	var lX, vB, eW, vC, cf, lY, lZ, vD, vE, vF, l3, l4, vG, l5, vH, vI int32
	var vJ, vK, l6, vL, vM, vN, eX, l7, eY, l8, vO, vP, eZ, l9, e0, ma int32
	var vQ, vR, mb, mc, e1, vS, vT, e2, e3, md, me, e4, e5, e6, mf, mg int32
	var cg, ch, vU, vV, vW, vX, vY, Q, mh, vZ, aA, ci, mi, mj, e7, mk int32
	var ml, mm, mn, e8, mo, mp, mq, mr, ms, mt, cj, mu, mv, a3, mw, mx int32
	var e9, aB, my, v0, v1, mz, mA, ck, mB, v2, mC, fa, mD, z, r, v3 int32
	var v4, v5, v6, fb, mE, v7, fc, mF, mG, fd, cl, fe, mH, v8, v9, wa int32
	var mI, mJ, mK, mL, wb, mM, aC, cm, mN, mO, mP, wc, mQ, ff, wd, mR int32
	var we, wf, a4, R, wg, mS, mT, ak, wh, mU, mV, fg, A, mW, wi, mX int32
	var mY, mZ, al, m0, m1, m2, cn, wj, m3, fh, wk, fi, fj, m4, m5, fk int32
	var fl, fm, m6, m7, co, cp, m8, wl, wm, a5, cq, m9, na, fn, nb, nc int32
	var nd, ne, nf, fo, ng, nh, wn, fp, S, wo, ni, cr, nj, fq, nk, wp int32
	var a6, aD, B, wq, nl, fr, wr, nm, ws, wt, C, nn, no, wu, wv, ww int32
	var np, nq, fs, nr, ns, nt, cs, nu, nv, nw, nx, ny, nz, nA, nB, nC int32
	var nD, wx, nE, wy, nF, wz, nG, wA, wB, wC, ct, nH, nI, nJ, cu, nK int32
	var nL, nM, cv, nN, nO, cw, nP, nQ, nR, nS, wD, wE, aE, cx, aF, wF int32
	var nT, wG, wH, wI, nU, wJ, wK, wL, wM, s, nV, nW, ft, nX, nY, nZ int32
	var wN, wO, wP, wQ, wR, fu, n0, n1, wS, wT, wU, fv, wV, wW, cy, n2 int32
	var n3, n4, cz, n5, n6, n7, n8, n9, oa, cA, wX, ob, cB, oc, od, oe int32
	var of, og, oh, wY, wZ, oi, w0, w1, w2, w3, aG, oj, ok, ol, om, on int32
	var w4, w5, oo, op, w6, w7, w8, w9, oq, cC, f, g, j, cD, or, os int32
	var cE, ot, ou, ov, cF, ow, ox, oy, cG, oz, oA, oB, cH, oC, oD, oE int32
	var cI, oF, oG, cJ, oH, G, xa, oI, oJ, fw, oK, a7, oL, fx, oM, H int32
	var I, fy, a8, oN, xb, xc, oO, oP, oQ, fz, oR, xd, oS, fA, cK, p int32
	var T, xe, xf, oT, xg, fB, oU, fC, oV, fD, oW, fE, fF, oX, xh, xi int32
	var xj, oY, oZ, o0, cL, o1, o2, o3, o4, o5, o6, o7, aH, cM, cN, xk int32
	var xl, cO, o8, o9, pa, pb, pc, pd, pe, am, cP, pf, pg, xm, ph, fG int32
	var xn, pi, xo, xp, D, t, xq, pj, pk, an, xr, pl, pm, pn, h, po int32
	var xs, pp, pq, ao, pr, ps, pt, cQ, xt, fH, pu, xu, fI, fJ, pv, pw int32
	var fK, fL, fM, px, py, cR, cS, pz, xv, xw, xx, cT, pA, pB, fN, pC int32
	var pD, pE, cU, pF, pG, pH, pI, xy, fO, ap, xz, pJ, fP, pK, fQ, pL int32
	var xA, aq, l, n, xB, pM, fR, xC, pN, xD, xE, aI, pO, pP, pQ, xF int32
	var xG, xH, xI, xJ, xK, pR, a9, cV, pS, pT, fS, pU, pV, pW, pX, pY int32
	var pZ, p0, p1, p2, p3, p4, p5, xL, p6, xM, p7, xN, xO, xP, p8, xQ int32
	var xR, xS, xT, aJ, p9, qa, qb, qc, xU, xV, qd, qe, xW, xX, cW, qf int32
	var qg, qh, cX, qi, qj, qk, cY, ql, qm, qn, qo, aK, xY, xZ, cZ, x0 int32
	var qp, x1, x2, x3, qq, x4, x5, x6, x7, u, qr, qs, fT, qt, qu, qv int32
	var x8, x9, ya, yb, yc, fU, qw, qx, yd, ye, yf, fV, qy, qz, qA, c0 int32
	var qB, qC, qD, c1, qE, qF, qG, qH, c2, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, c3, qQ, qR, qS, qT, qU, qV, k, qW, c4, qX, qY, qZ, q0, q1 int32
	var q2, c5, q3, q4, c6, q5, q6, c7, q7, q8, d, e, c8, q9, ra, aL int32
	var aM, c9, rb, rc, da, rd, re, db, rf, rg, dc, rh, ri, yg, rj, dd int32
	var yh, rk, rl int32
	var rm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r9, sr, tb, tk, tx, tK, t6, ub, uy, u7, vJ, vN, wC, xl, xH
	q = 0
	rn = m.G0
	b = rn - 256
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	de = b + 212
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ro {
	case 0:
		goto dc
	case 1:
		goto dd
	case 2:
		goto de
	default:
		rk = b
		rl = q
	}
df:
	m.G0 = rk + 256
	return rl
u:
	yh = *(*int32)(unsafe.Add(a, uint32(dd)+252))
	rk = dd
	rl = yh
	goto df
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn13472(m, l0)
	a = m.M
	dd = b
	goto u
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c9 == 0 {
		goto v
	}
	rb = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < rb {
		goto v
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = rc
	if rc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if da == 0 {
		goto w
	}
	rd = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rd {
		goto w
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = re
	if re != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
w:
	db = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if db == 0 {
		goto x
	}
	rf = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rf {
		goto x
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = rg
	if rg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
x:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dc == 0 {
		goto y
	}
	rh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < rh {
		goto y
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ri
	if ri != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
y:
	yg = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if yg == 0 {
		goto k
	}
	rj = m.G1
	Fn13618(m)
	a = m.M
	Fn13461(m, rj+89314, aM, rj+2597)
	a = m.M
	goto k
a:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c8 == 0 {
		aL = d
		aM = e
		goto d
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < q9 {
		aL = d
		aM = e
		goto d
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = ra
	if ra != 0 {
		aL = d
		aM = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	aL = d
	aM = e
	goto d
b:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
	if f == cD {
		goto z
	}
	or = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < or {
		goto z
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = os
	if os != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cE == 0 {
		goto A
	}
	ot = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ot {
		goto A
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ou
	if ou != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
A:
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ov
	cF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cF == ov {
		goto B
	}
	ow = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ow {
		goto B
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ox
	if ox != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
B:
	oy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oy
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG == oy {
		goto C
	}
	oz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < oz {
		goto C
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = oA
	if oA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
C:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = oB
	cH = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cH == oB {
		goto D
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < oC {
		goto D
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = oD
	if oD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
D:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oE
	cI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cI == oE {
		goto E
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oF {
		goto E
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oG
	if oG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
E:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cJ
	oH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = cJ
	if G == cJ {
		goto dg
	}
	xa = m.G5
	if G != xa {
		goto dh
	}
dg:
	if G == 0 {
		goto F
	}
	oI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oI {
		goto F
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oJ
	if oJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	oM = 0
	H = oM
	I = oM
	fy = cJ
di:
	Fn13593(m, j, b+232, b+224, b+228)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oN = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	xb = m.G20
	if oN == xb {
		goto dj
	}
	xc = m.G21
	if oN != xc {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a8
	oO = 0
	oP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < oP {
		fA = oO
		cK = oO
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = oP + 1
	oQ = 0
	fA = oQ
	cK = oQ
br:
	p = fA
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cK != 0 {
		goto dl
	}
	xe = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xf = m.G20
	oT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if xe != xf {
		goto dm
	}
	if oT <= p {
		goto l
	}
	xg = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(xg+p<<2)))
	oU = *(*int32)(unsafe.Add(a, uint32(fB)))
	if oU < 1073741824 {
		fD = fB
		oW = oU
		goto bs
	}
	fE = fB
bt:
	pe = fE
	am = p + 1
dn:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = pe
	if cP == 0 {
		goto G
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < pf {
		goto G
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = pg
	if pg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	xm = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[224])))
	fG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xn = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if pi == 0 {
		goto do
	}
	xo = m.T0[pi].(func(*base.Module, int32, int32) int32)(m, fG, ph)
	a = m.M
	D = xo
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = D
	t = 252
	if D == 0 {
		k = t
		goto c
	}
	xq = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[139])))
	an = m.Env.X_PyType_Lookup(m, pj, pk)
	a = m.M
	if an == 0 {
		goto dq
	}
	xr = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(xr)+136))
	if pl != 0 {
		goto dr
	}
	pm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < pm {
		h = an
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = pm + 1
	h = an
bu:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = po
	xs = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[136])))
	ao = m.Env.X_PyType_Lookup(m, pp, pq)
	a = m.M
	if ao == po {
		goto ds
	}
	pr = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+136))
	if ps != 0 {
		goto dt
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pt {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = pt + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ao
	fH = ao
	pu = pr
dv:
	xu = m.G43
	if pu == xu {
		goto dw
	}
	cR = -2147483648
	cS = b + 196
H:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pz
	xv = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xv
	xw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	xx = Fn13451(m, xw, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = xx
	cT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cT == pz {
		goto I
	}
	pA = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pA {
		goto I
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = pB
	if pB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pC = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < pC {
		goto bv
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = pD
	if pD != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
bv:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pE
	cU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cU == pE {
		goto J
	}
	pF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pF {
		goto bw
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = pG
	if pG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pH {
		goto bx
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pI
	if pI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	xy = *(*int32)(unsafe.Add(a, uint32(j)+92))
	fO = xy
dx:
	ap = *(*int32)(unsafe.Add(a, uint32(fO)))
	if ap == 0 {
		goto dy
	}
	xz = m.G5
	if ap != xz {
		goto dz
	}
dy:
	pJ = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	if pJ != 0 {
		fO = pJ
		goto dx
	}
	fP = 0
	aq = fP
	l = fP
	n = fP
dA:
	xB = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[225])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	xC = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(xC)+72))
	if pN == 0 {
		goto dB
	}
	xD = m.T0[pN].(func(*base.Module, int32, int32) int32)(m, fR, pM)
	a = m.M
	aI = xD
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aI
	if aI == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aI
	pO = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = pO + 1
dD:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if pP != 0 {
		goto dE
	}
	pQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pQ + 37895
	xF = m.G27
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_Format(m, xG, pQ+11197, b+16)
	a = m.M
by:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cW == 0 {
		goto K
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qf {
		goto K
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qg
	if qg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
K:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qh
	cX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cX == qh {
		goto L
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qi {
		goto L
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qj
	if qj != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
L:
	qk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qk
	cY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cY == qk {
		goto M
	}
	ql = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ql {
		goto M
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = qm
	if qm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
M:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qn
	qo = m.G1
	Fn13461(m, qo+89289, 253, qo+2597)
	a = m.M
	Fn13593(m, j, b+240, b+244, b+248)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	xY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xZ
	cZ = m.Env.PyTuple_FromArray(m, b+192, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cZ
	if cZ == qn {
		goto N
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(x0)+64))
	if qp != 0 {
		goto dF
	}
	x1 = m.Env.PyObject_Call(m, h, cZ, int32(0))
	a = m.M
	u = x1
bz:
	qr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qr {
		goto bA
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qs
	if qs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bA:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	qt = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < qt {
		goto bB
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = qu
	if qu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
bB:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qv
	if u == qv {
		goto N
	}
	x8 = m.G31
	if u == x8 {
		goto bC
	}
	x9 = m.G30
	if u == x9 {
		goto bC
	}
	ya = m.G5
	if u != ya {
		goto dG
	}
bC:
	yb = m.G31
	fU = base.B2i32(u == yb)
dH:
	qw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < qw {
		goto bD
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = qx
	if qx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bD:
	if fU < 0 {
		goto N
	}
	if fU != 0 {
		goto dI
	}
	yd = m.Env.PyThreadState_Get(m)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+244))
	yf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13485(m, yd, aK, ye, yf)
	a = m.M
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fV
N:
	qP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c3 = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = aq
	if c3 == 0 {
		goto O
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qQ {
		goto O
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qR
	if qR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	qS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qS {
		goto P
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qT
	if qT != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if l == 0 {
		k = t
		goto c
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qU {
		k = t
		goto c
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qV
	if qV != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	k = t
c:
	qW = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c4 = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qW))) = fy
	if c4 == 0 {
		goto Q
	}
	qX = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qX {
		goto Q
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qY
	if qY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qZ {
		goto R
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = q0
	if q0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if H == 0 {
		goto S
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < q1 {
		goto S
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = q2
	if q2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if c5 == 0 {
		goto T
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < q3 {
		goto T
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = q4
	if q4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
T:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if c6 == 0 {
		goto U
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q5 {
		goto U
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = q6
	if q6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
U:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c7 == 0 {
		goto V
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < q7 {
		goto V
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = q8
	if q8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
V:
	d = j
	e = k
	goto a
m:
	f = cC
	g = 224
	goto b
n:
	cC = 0
	goto m
W:
	f = 0
	g = 231
	goto b
o:
	oq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oq
	f = oq
	g = aY
	goto b
X:
	f = 0
	g = 246
	goto b
Y:
	bF = ec
	bG = ed
Z:
	switch bF {
	case 0:
		goto dJ
	case 1:
		goto dK
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aw != 0 {
		goto dL
	}
	iV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iV + 64632
	tv = m.G27
	tw = *(*int32)(unsafe.Add(a, uint32(tv)))
	tx = m.Env.PyErr_Format(m, tw, iV+11197, b+48)
	a = m.M
	f = 0
	g = 227
	goto b
bE:
	rL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dq = m.Env.PySet_New(m, rL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dq
	if dq != 0 {
		goto dM
	}
	d = l1
	e = 214
	goto a
bF:
	rA = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[226])))
	rB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if f2 == 0 {
		goto dN
	}
	rC = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, U, f1)
	a = m.M
	dh = rC
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dh
	if dh != 0 {
		goto dP
	}
	d = l1
	e = 212
	goto a
bG:
	ec = 2
	ed = q
	goto Y
de:
	if l2 == 0 {
		goto X
	}
	goto bG
dd:
	if l2 == 0 {
		goto n
	}
	goto bG
dc:
	rp = m.G5
	if l2 == rp {
		goto dQ
	}
	fW = 193
	if l2 == 0 {
		d = l1
		e = fW
		goto a
	}
	rq = m.G1
	rr = m.G10
	rs = *(*int32)(unsafe.Add(a, uint32(rr)))
	m.Env.PyErr_SetString(m, rs, rq+34698)
	a = m.M
	d = l1
	e = fW
	goto a
dQ:
	rt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ru = m.G5
	if rt == ru {
		goto bE
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fX
	fY = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[33])))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[51])))
	rw = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, rv, df, rw)
	a = m.M
	if aN == fX {
		goto dR
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fZ {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fZ + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aN
	U = aN
	goto bF
dR:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto bH
	}
	rx = m.G11
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, f0, ry)
	a = m.M
	if rz != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d = l1
	e = 212
	goto a
bH:
	dg = Fn13464(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dg
	if dg != 0 {
		U = dg
		goto bF
	}
	d = l1
	e = 212
	goto a
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bH
dN:
	rD = m.Env.PyObject_GetAttr(m, U, f1)
	a = m.M
	dh = rD
	goto dO
dP:
	f3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f3 {
		goto bI
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f4
	if f4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rE = *(*int32)(unsafe.Add(a, uint32(di)+4))
	rF = m.G43
	if rE == rF {
		goto dU
	}
	ba = -2147483648
	bb = b + 212
aa:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f9
	rG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	rI = Fn13451(m, rH, bb, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = rI
	bc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bc == f9 {
		goto ab
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ga {
		goto ab
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gb
	if gb != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	do = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gc = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gc {
		goto bJ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = gd
	if gd != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	ge = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ge != 0 {
		goto dV
	}
	aL = l1
	aM = 212
	goto d
dU:
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(di)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < f5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = f5 + 1
dW:
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < f6 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = f6 + 1
dX:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dk
	dm = 1
	dn = b + 208
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < f7 {
		ba = dm
		bb = dn
		goto aa
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = f8
	if f8 != 0 {
		ba = dm
		bb = dn
		goto aa
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	ba = dm
	bb = dn
	goto aa
dV:
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gf = Fn13636(m, rJ, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gf
	if gf == 0 {
		d = l1
		e = 212
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gg {
		goto bK
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = gh
	if gh != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bK:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = rK
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gi
	goto bE
dM:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq
	gj = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gj {
		goto bL
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gk
	if gk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	rM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = m.Env.PyObject_Size(m, rM)
	a = m.M
	if gl == -1 {
		d = l1
		e = 215
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gl
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[33])))
	ds = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[130])))
	rO = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, rN, ds, rO)
	a = m.M
	if aO == gm {
		goto dY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gp {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gp + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	bd = aO
d0:
	rS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	rT = m.G43
	if rS == rT {
		goto d1
	}
	be = -2147483647
	bf = b + 212
ac:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = rV
	rW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rX = Fn13451(m, rW, bf, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = rX
	bg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bg == 0 {
		goto ad
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gv {
		goto ad
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gw
	if gw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	gx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < gx {
		goto bM
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = gy
	if gy != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bM:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gz
	J = 216
	dA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dA == gz {
		d = l1
		e = J
		goto a
	}
	rY = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[139])))
	V = m.Env.X_PyType_Lookup(m, gA, gB)
	a = m.M
	if V == 0 {
		goto d2
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(rZ)+136))
	if gC != 0 {
		goto d3
	}
	gD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gD {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = gD + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = V
	bh = V
d5:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gE
	r0 = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[136])))
	W = m.Env.X_PyType_Lookup(m, gG, gH)
	a = m.M
	if W == gE {
		goto d6
	}
	gI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+136))
	if gJ != 0 {
		goto d7
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = W
	X = W
	gL = gI
d9:
	r2 = m.G43
	if gL == r2 {
		goto ea
	}
	aP = X
	gQ = b + 212
	gR = -2147483648
eb:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gS
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r3
	r4 = Fn13451(m, aP, gQ, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = r4
	bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bk == gS {
		goto ae
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gT {
		goto ae
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gU
	if gU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gV {
		goto bN
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gW
	if gW != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gX
	bl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bl == gX {
		goto af
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gY {
		goto bO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gZ
	if gZ != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	g0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < g0 {
		goto bP
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = g1
	if g1 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dE = r5
ec:
	Y = *(*int32)(unsafe.Add(a, uint32(dE)))
	if Y == 0 {
		goto ed
	}
	r6 = m.G5
	if Y != r6 {
		goto ee
	}
ed:
	g2 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if g2 != 0 {
		dE = g2
		goto ec
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dF
	g5 = dF
	Z = dF
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[227])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[228])))
	if g7 < 1 {
		goto bQ
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if r8 != 16 {
		goto bQ
	}
	g8 = m.G1
	g9 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[228]))) = g9
	aQ = *(*int32)(unsafe.Add(a, uint32(g8+1015044+g9<<2)+1732))
	rm = 0
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = rm
	*(*int64)(unsafe.Add(a, uint32(aQ))) = rm
	r9 = m.Env.PyObject_Init(m, aQ, bm)
	a = m.M
	m.Env.PyObject_GC_Track(m, aQ)
	a = m.M
	aa = aQ
eg:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = dH
	hg = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hg {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hg + 1
eh:
	sf = m.G2
	aR = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[42])))
	sh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[229])))
	si = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[230])))
	sj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[231])))
	sk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[74])))
	ar = Fn13611(m, sg, sf+8260, sh, aa, si, sj, sk)
	a = m.M
	if ar == 0 {
		aS = aa
		goto ag
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto bR
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ar
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+60)))
	sm = 1
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(sm)
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hj
	if sl == hj {
		goto ei
	}
	sn = m.G1
	so = m.G25
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	m.Env.PyErr_SetString(m, sp, sn+62585)
	a = m.M
	aU = 217
	aV = b + 244
p:
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	L = aU
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bu == 0 {
		au = L
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h1 {
		au = L
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h2
	if h2 != 0 {
		au = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = L
g:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = h3
	bv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bv == h3 {
		goto ah
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ah
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ah:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = h6
	bw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bw == h6 {
		goto ai
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < h7 {
		goto ai
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = h8
	if h8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bx == 0 {
		goto aj
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < h9 {
		goto aj
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ia
	if ia != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aj:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ib
	ic = m.G1
	Fn13461(m, ic+89289, au, ic+2597)
	a = m.M
	Fn13593(m, l1, b+244, b+240, b+248)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sT
	dT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dT
	sU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sU
	dU = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dU
	if dU == ib {
		goto ak
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+232))
	E = Fn13458(m, by, dU)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < id {
		goto bS
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ie
	if ie != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ig = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ig {
		goto bT
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = ih
	if ih != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bT:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ii
	if E == ii {
		goto ak
	}
	sV = m.G31
	if E == sV {
		goto bU
	}
	sW = m.G30
	if E == sW {
		goto bU
	}
	sX = m.G5
	if E != sX {
		goto ej
	}
bU:
	sY = m.G31
	dW = base.B2i32(E == sY)
ek:
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto bV
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bV:
	if dW < 0 {
		goto ak
	}
	if dW != 0 {
		goto el
	}
	s0 = m.Env.PyThreadState_Get(m)
	a = m.M
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13485(m, s0, s1, dT, s2)
	a = m.M
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dX
ak:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13594(m, l1, Z, s3, s4)
	a = m.M
	d = l1
	e = J
	goto a
dY:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bW
	}
	rP = m.G11
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_GivenExceptionMatches(m, gq, rQ)
	a = m.M
	if rR != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	d = l1
	e = 216
	goto a
bW:
	dt = Fn13464(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dt
	if dt != 0 {
		bd = dt
		goto d0
	}
	d = l1
	e = 216
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bW
d1:
	du = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < gr {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = gr + 1
en:
	gs = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gs {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gs + 1
eo:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dv
	dx = 2
	dy = b + 208
	gt = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gt {
		be = dx
		bf = dy
		goto ac
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = gu
	if gu != 0 {
		be = dx
		bf = dy
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	be = dx
	bf = dy
	goto ac
al:
	il = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if il != 0 {
		goto ep
	}
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = im + 91457
	s9 = m.G27
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_Format(m, ta, im+11197, b)
	a = m.M
	d = l1
	e = 222
	goto a
ei:
	sq = m.G5
	sr = Fn13477(m, ar, sq, b+208)
	a = m.M
	ss = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+60)) = uint8(ss)
	hn = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hn
	if hn != 0 {
		goto eq
	}
	L = 217
	goto q
ag:
	bn = 218
	hk = m.G1
	Fn13461(m, hk+33604, bn, hk+2597)
	a = m.M
	dI = b + 236
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		aU = bn
		aV = dI
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		aU = bn
		aV = dI
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aU = bn
	aV = dI
	goto p
d2:
	sd = m.G4
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	m.Env.PyErr_SetObject(m, se, gB)
	a = m.M
	d = l1
	e = J
	goto a
d3:
	dB = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, V, dA, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dB
	if dB == 0 {
		d = l1
		e = J
		goto a
	}
	bh = dB
	goto d5
af:
	he = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < he {
		d = l1
		e = J
		goto a
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hf
	if hf != 0 {
		d = l1
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = l1
	e = J
	goto a
d6:
	sb = m.G4
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	m.Env.PyErr_SetObject(m, sc, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	goto af
d7:
	bi = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, W, gF, gG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == 0 {
		goto af
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	X = bi
	gL = r1
	goto d9
ea:
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dC
	bj = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gM {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gM + 1
er:
	gN = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gN {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gN + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gO {
		goto bX
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	if gP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	aP = bj
	gQ = b + 208
	gR = 1
	goto eb
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Y
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = g3 + 1
et:
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < g4 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = g4 + 1
eu:
	r7 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	g5 = r7
	Z = dG
	goto ef
bQ:
	sa = *(*int32)(unsafe.Add(a, uint32(bm)+152))
	ha = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, bm, 0)
	a = m.M
	if ha != 0 {
		aa = ha
		goto eg
	}
	hb = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < hc {
		aS = hb
		goto ag
	}
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(hd))) = hc + 1
	aS = hd
	goto ag
eq:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ho = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ho {
		goto bY
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = hp
	if hp != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
bY:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hq
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hr
	st = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dK = m.Env.PyNumber_Subtract(m, st, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dK
	if dK == 0 {
		L = 220
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dK
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dL
	hs = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[33])))
	dM = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[140])))
	sv = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, su, dM, sv)
	a = m.M
	if aT == dL {
		goto ev
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ht + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aT
	K = aT
ex:
	hv = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[33])))
	dO = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[59])))
	sA = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, sz, dO, sA)
	a = m.M
	if bo == 0 {
		goto ey
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hw {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hw + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bo
eA:
	sE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	sF = m.G43
	if sE == sF {
		goto eB
	}
	ab = K
	bp = -2147483646
	bq = b + 212
am:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = sI
	sJ = Fn13451(m, ab, bq, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = sJ
	br = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if br == 0 {
		goto an
	}
	hD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hF = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hF {
		goto bZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = hG
	if hG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hH {
		goto b0
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hI
	if hI != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hJ != 0 {
		goto eC
	}
	L = 221
	goto q
ev:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto b1
	}
	sw = m.G11
	sx = *(*int32)(unsafe.Add(a, uint32(sw)))
	sy = m.Env.PyErr_GivenExceptionMatches(m, hu, sx)
	a = m.M
	if sy != 0 {
		goto eD
	}
	aU = 221
	aV = b + 240
	goto p
b1:
	dN = Fn13464(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dN
	if dN != 0 {
		K = dN
		goto ex
	}
	L = 221
	goto q
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
ey:
	hx = m.Env.PyErr_Occurred(m)
	a = m.M
	if hx == 0 {
		goto b2
	}
	sB = m.G11
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, hx, sC)
	a = m.M
	if sD != 0 {
		goto eE
	}
	au = 221
	goto g
b2:
	hy = Fn13464(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hy
	if hy != 0 {
		goto eA
	}
	au = 221
	goto g
eE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
eB:
	dP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dP
	as = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = hz + 1
eF:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hA + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	dQ = 3
	dR = b + 208
	hB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hB {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hC
	if hC != 0 {
		ab = as
		bp = dQ
		bq = dR
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ab = as
	bp = dQ
	bq = dR
	goto am
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hJ
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hK
	if Z == hK {
		goto ao
	}
	hL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hL {
		goto ao
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hM
	if hM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bs == 0 {
		goto ap
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hN {
		goto ap
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hO
	if hO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ap:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hP
	bt = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if bt == hP {
		goto aq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hQ {
		goto aq
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hR
	if hR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aq:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hS
	ac = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ac == hS {
		goto al
	}
	sK = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[232])))
	sL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hU = *(*int32)(unsafe.Add(a, uint32(sL)+64))
	if hU != 0 {
		goto eH
	}
	sM = m.Env.PyObject_Call(m, ac, hT, int32(0))
	a = m.M
	at = sM
b3:
	hW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hW {
		goto b4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hX
	if hX != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b4:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hY
	if at == hY {
		d = l1
		e = J
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hZ {
		goto b5
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = h0
	if h0 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	goto al
eH:
	sN = m.G1
	sO = m.Env.Py_EnterRecursiveCall(m, sN+19531)
	a = m.M
	if sO != 0 {
		goto b6
	}
	hV = m.T0[hU].(func(*base.Module, int32, int32, int32) int32)(m, ac, hT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hV != 0 {
		at = hV
		goto b3
	}
	sP = m.Env.PyErr_Occurred(m)
	a = m.M
	if sP != 0 {
		goto b6
	}
	sQ = m.G1
	sR = m.G12
	sS = *(*int32)(unsafe.Add(a, uint32(sR)))
	m.Env.PyErr_SetString(m, sS, sQ+56327)
	a = m.M
b6:
	at = 0
	goto b3
el:
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn13432(m, s5)
	a = m.M
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	Fn13432(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dY
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13432(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dY
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13594(m, l1, Z, s7, s8)
	a = m.M
	goto al
ej:
	sZ = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	dW = sZ
	goto ek
ep:
	dZ = m.Env.PySequence_List(m, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if dZ == 0 {
		aL = l1
		aM = 222
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dZ
	if bz == 0 {
		goto ar
	}
	in = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < in {
		goto ar
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = io
	if io != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ar:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d0
	ip = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[33])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[142])))
	td = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, tc, d1, td)
	a = m.M
	if bA == d0 {
		goto eI
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iq {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iq + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
eK:
	th = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if th != 0 {
		goto eL
	}
	iu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iu + 37895
	ti = m.G27
	tj = *(*int32)(unsafe.Add(a, uint32(ti)))
	tk = m.Env.PyErr_Format(m, tj, iu+11197, b+32)
	a = m.M
	cC = 0
	goto m
eI:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto b7
	}
	te = m.G11
	tf = *(*int32)(unsafe.Add(a, uint32(te)))
	tg = m.Env.PyErr_GivenExceptionMatches(m, ir, tf)
	a = m.M
	if tg != 0 {
		goto eM
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = is
	cC = is
	goto m
b7:
	it = Fn13464(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = it
	if it == 0 {
		goto n
	}
	goto eK
eM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
eL:
	d2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d2
	if d2 == 0 {
		f = 0
		g = 225
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iv {
		iw = d3
		ix = d2
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iv + 1
	tl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	tm = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iw = tl
	ix = tm
eN:
	*(*int32)(unsafe.Add(a, uint32(ix)+16)) = iw
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tn = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	to = m.G43
	if tn == to {
		goto eO
	}
	N = 0
	bB = -2147483646
	bC = b + 208 | 4
as:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	tp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = tr
	ts = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[233])))
	if ad == 0 {
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iC {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = iC + 1
eP:
	tt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	tu = m.Env.PyObject_Vectorcall(m, tt, bC, bB, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tu
	if N == 0 {
		goto at
	}
	iD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iD {
		goto at
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iE
	if iE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	iF = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iF {
		goto b8
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iG
	if iG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	iH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iH {
		goto b9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iI
	if iI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b9:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+244))
	iJ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iJ {
		goto ca
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iK
	if iK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ca:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iM == iL {
		goto n
	}
	iN = Fn13638(m, l0, iM, b+252)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+248))
	iO = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < iO {
		goto cb
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = iP
	if iP != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cb:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = iQ
	if iN == 1 {
		goto eQ
	}
	if iN != 0 {
		cC = iQ
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	iR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iR {
		goto cc
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iS
	if iS != 0 {
		goto cc
	}
	ec = 0
	ed = bD
	goto Y
eO:
	av = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = av
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iy {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iy + 1
eR:
	iz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iz {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iz + 1
eS:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d5
	d7 = 3
	d8 = b + 208
	iA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iA {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = iB
	if iB != 0 {
		N = av
		bB = d7
		bC = d8
		goto as
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	N = av
	bB = d7
	bC = d8
	goto as
cc:
	ec = 1
	ed = bD
	goto Y
eQ:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bE == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iT {
		goto au
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iU
	if iU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dd = b
	goto u
eT:
	w8 = m.G4
	w9 = *(*int32)(unsafe.Add(a, uint32(w8)))
	m.Env.PyErr_SetObject(m, w9, j7)
	a = m.M
	goto o
eU:
	bF = 0
	bG = a3
	goto Z
eV:
	bF = 2
	goto Z
eW:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	my = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	v0 = m.G20
	if my == v0 {
		goto eX
	}
	v1 = m.G21
	if my != v1 {
		goto eY
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	mz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < mz {
		mA = 0
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = mz + 1
	mA = 0
eZ:
	fa = mA
	mD = 0
	z = aB
e0:
	r = mD
h:
	if fa != 0 {
		goto e1
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	v4 = m.G20
	if v3 != v4 {
		goto e2
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v5 <= r {
		goto r
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(v6+r<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if mE < 1073741824 {
		mG = mE
		fd = fb
		goto cd
	}
	cl = fb
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	mM = cl
	aC = r + 1
e3:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mM
	if cm == 0 {
		goto av
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mN {
		goto av
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mO
	if mO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mP
	wc = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[224])))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wd = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if mR == mP {
		goto e4
	}
	we = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ff, mQ)
	a = m.M
	a4 = we
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a4
	R = 252
	if a4 == 0 {
		d = l1
		e = R
		goto a
	}
	wg = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[139])))
	ak = m.Env.X_PyType_Lookup(m, mS, mT)
	a = m.M
	if ak == 0 {
		goto e6
	}
	wh = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(wh)+136))
	if mU != 0 {
		goto e7
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mV {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = mV + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ak
	A = ak
e9:
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	wi = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[136])))
	al = m.Env.X_PyType_Lookup(m, mY, mZ)
	a = m.M
	if al == mW {
		goto fa
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+136))
	if m1 != 0 {
		goto fb
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < m2 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = m2 + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = al
	m3 = m0
	fh = al
fd:
	wk = m.G43
	if m3 == wk {
		goto fe
	}
	co = -2147483648
	cp = de
aw:
	m8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = m8
	wl = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	a5 = Fn13451(m, wm, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a5
	cq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cq == m8 {
		goto ax
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < m9 {
		goto ax
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = na
	if na != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	fn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nb {
		goto cf
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nc
	if nc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
cf:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nd
	if a5 == nd {
		goto ay
	}
	ne = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ne {
		goto cg
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = nf
	if nf != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ng = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ng {
		goto ch
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nh
	if nh != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	wn = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fp = wn
ff:
	S = *(*int32)(unsafe.Add(a, uint32(fp)))
	if S == 0 {
		goto fg
	}
	wo = m.G5
	if S != wo {
		goto fh
	}
fg:
	ni = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	if ni != 0 {
		fp = ni
		goto ff
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cr
	a6 = cr
	aD = cr
	B = cr
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aD
	wq = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[225])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wr = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(wr)+72))
	if nm == 0 {
		goto fj
	}
	ws = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, fr, nl)
	a = m.M
	C = ws
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = C
	if C == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = C
	nn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nn {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = nn + 1
fl:
	no = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if no == 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = no
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	ww = m.Env.PyObject_VectorcallMethod(m, wv, b+208, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ww
	np = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < np {
		goto ci
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nq
	if nq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	nr = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nr {
		goto cj
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ns
	if ns != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
cj:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nt
	cs = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cs == nt {
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nu {
		goto ck
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nv
	if nv != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ck:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nw
	if B == nw {
		goto az
	}
	nx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nx {
		goto az
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ny
	if ny != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	if a6 == 0 {
		goto aA
	}
	nz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < nz {
		goto aA
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = nA
	if nA != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aA:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nB
	if aD == nB {
		goto aB
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nC {
		goto aB
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nD
	if nD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	wx = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[232])))
	wy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(wy)+64))
	if nF != 0 {
		goto fn
	}
	wz = m.Env.PyObject_Call(m, A, nE, int32(0))
	a = m.M
	aG = wz
cl:
	oj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oj {
		goto cm
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ok
	if ok != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cm:
	ol = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ol
	if aG == ol {
		d = l1
		e = R
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < om {
		goto cn
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = on
	if on != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	r = aC
	goto h
aC:
	bF = 1
	bG = e9
	goto Z
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	goto eV
dJ:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	e9 = bG
	goto aC
dL:
	ty = m.G31
	if aw == ty {
		goto co
	}
	tz = m.G30
	if aw == tz {
		goto co
	}
	tA = m.G5
	if aw != tA {
		goto fo
	}
co:
	tB = m.G31
	iY = base.B2i32(aw == tB)
fp:
	if iY == 0 {
		goto eW
	}
	tC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tD = m.G5
	if tC != tD {
		goto fq
	}
	tE = m.G5
	iZ = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < iZ {
		goto fr
	}
	tF = m.G5
	*(*int32)(unsafe.Add(a, uint32(tF))) = iZ + 1
fr:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = tG
	if bH == 0 {
		goto s
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < i0 {
		goto s
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = i1
	if i1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
s:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bN == 0 {
		jt = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jt + 37895
		t4 = m.G27
		t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
		t6 = m.Env.PyErr_Format(m, t5, jt+11197, b+80)
		a = m.M
		f = 0
		g = 237
		goto b
	}
	un = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[235])))
	uo = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jR == 0 {
		goto fs
	}
	up = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, bN, jQ)
	a = m.M
	v = up
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	jS = 237
	if v != 0 {
		goto fu
	}
	f = 0
	g = jS
	goto b
fv:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[78])))
	ju = Fn13450(m, t8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ju
	eq = 233
	if ju == ax {
		f = ax
		g = eq
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jv != 0 {
		goto fw
	}
	jw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jw + 64632
	t9 = m.G27
	ua = *(*int32)(unsafe.Add(a, uint32(t9)))
	ub = m.Env.PyErr_Format(m, ua, jw+11197, b+176)
	a = m.M
	f = ax
	g = 235
	goto b
fq:
	tH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if tH != 0 {
		goto fx
	}
	i2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i2 + 79874
	tI = m.G27
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = m.Env.PyErr_Format(m, tJ, i2+11197, b+160)
	a = m.M
	goto W
fy:
	f = iW
	g = 227
	goto b
fo:
	iW = 0
	iX = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if iX < iW {
		goto fy
	}
	iY = iX
	goto fp
fx:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i3
	i4 = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[33])))
	ee = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[51])))
	tM = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, tL, ee, tM)
	a = m.M
	if aW == i3 {
		goto fz
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i5 {
		F = aW
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = i5 + 1
	F = aW
cp:
	tQ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[226])))
	tR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(tR)+72))
	if i9 == 0 {
		goto fA
	}
	tS = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, F, i8)
	a = m.M
	ef = tS
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ef
	eg = 231
	if ef == 0 {
		f = F
		g = eg
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ja {
		goto cq
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jb
	if jb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cq:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tU = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	tV = m.G43
	if tU != tV {
		bI = de
		bJ = -2147483648
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = jc + 1
fC:
	jd = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jd {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = jd + 1
fD:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ej
	el = 1
	em = b + 208
	je = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < je {
		bI = em
		bJ = el
		goto aD
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jf
	if jf != 0 {
		bI = em
		bJ = el
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	bI = em
	bJ = el
aD:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jg
	tW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	tY = Fn13451(m, tX, bI, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = tY
	bK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bK == jg {
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jh {
		goto aE
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ji
	if ji != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jj = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < jj {
		goto cr
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = jk
	if jk != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cr:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bL
	jl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jl == bL {
		f = bL
		g = eg
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jm = Fn13639(m, tZ, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jm
	if jm == 0 {
		f = bL
		g = eg
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jn = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jn {
		goto cs
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = jo
	if jo != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cs:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t0
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ep
	if bM == ep {
		goto aF
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jp {
		goto aF
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jq
	if jq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aF:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jr
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[39])))
	js = Fn13640(m, t2, t3)
	a = m.M
	if jr <= js {
		goto fE
	}
	f = ep
	g = 232
	goto b
fz:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto fF
	}
	tN = m.G11
	tO = *(*int32)(unsafe.Add(a, uint32(tN)))
	tP = m.Env.PyErr_GivenExceptionMatches(m, i6, tO)
	a = m.M
	if tP == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fF:
	i7 = Fn13464(m, ee)
	a = m.M
	if i7 == 0 {
		goto W
	}
	F = i7
	goto cp
fA:
	tT = m.Env.PyObject_GetAttr(m, F, i8)
	a = m.M
	ef = tT
	goto fB
fE:
	if js != 0 {
		goto fv
	}
	goto s
fw:
	jx = m.Env.PyObject_Size(m, jv)
	a = m.M
	if jx == -1 {
		f = ax
		g = 235
		goto b
	}
	O = Fn13641(m, jx)
	a = m.M
	if O == 0 {
		f = ax
		g = 235
		goto b
	}
	uc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = Fn13641(m, uc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ae
	if ae == 0 {
		f = O
		g = 235
		goto b
	}
	jy = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ae
	uf = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	ug = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ay = Fn13642(m, b+208, uf+ug+25)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ay
	if ay == 0 {
		f = O
		g = 234
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jz {
		goto ct
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jA
	if jA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ct:
	jB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jB {
		goto cu
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jC
	if jC != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+244))
	uh = *(*int32)(unsafe.Add(a, uint32(er)+4))
	ui = m.G43
	if uh != ui {
		bO = -2147483647
		bP = b + 196
		goto aG
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	et = *(*int32)(unsafe.Add(a, uint32(er)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jD {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jD + 1
fG:
	jE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < jE {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = jE + 1
fH:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = et
	ev = 2
	ew = b + 192
	jF = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jF {
		bO = ev
		bP = ew
		goto aG
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = jG
	if jG != 0 {
		bO = ev
		bP = ew
		goto aG
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	bO = ev
	bP = ew
aG:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uj
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ay
	uk = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ul = Fn13451(m, uk, bP, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13432(m, um)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	jH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jH {
		goto cv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jI
	if jI != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cv:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jJ
	ex = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jK {
		goto cw
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = jL
	if jL != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cw:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if jN == jM {
		f = jJ
		g = eq
		goto b
	}
	ey = 0
	Fn13495(m, jN, ey, ey)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jO = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jO {
		goto cx
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = jP
	if jP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	f = ey
	g = eq
	goto b
fs:
	uq = m.Env.PyObject_GetAttr(m, bN, jQ)
	a = m.M
	v = uq
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
	jT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jT {
		jU = v
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jT + 1
	ur = *(*int32)(unsafe.Add(a, uint32(b)+244))
	jU = ur
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jU
	us = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = us
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[150])))
	jV = 0
	uv = m.Env.PyObject_VectorcallMethod(m, uu, b+208, int32(-2147483646), jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = uv
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bQ == jV {
		goto aH
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jW {
		goto aH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jX
	if jX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jY {
		goto cy
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jZ
	if jZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cy:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eA
	bR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bR == eA {
		f = eA
		g = jS
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < j0 {
		goto cz
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = j1
	if j1 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cz:
	j2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j2
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bS == 0 {
		j3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = j3 + 37895
		uw = m.G27
		ux = *(*int32)(unsafe.Add(a, uint32(uw)))
		uy = m.Env.PyErr_Format(m, ux, j3+11197, b+96)
		a = m.M
		f = j2
		g = 239
		goto b
	}
	uz = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[238])))
	uA = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(uA)+72))
	if j5 == 0 {
		goto fJ
	}
	uB = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bS, j4)
	a = m.M
	aX = uB
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aX
	eB = 0
	aY = 239
	if aX == eB {
		f = eB
		g = aY
		goto b
	}
	uD = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[139])))
	af = m.Env.X_PyType_Lookup(m, j6, j7)
	a = m.M
	if af == 0 {
		goto eT
	}
	uE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(uE)+136))
	if j8 != 0 {
		goto fL
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j9 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = j9 + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = af
	i = af
fN:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ka
	uF = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[136])))
	ag = m.Env.X_PyType_Lookup(m, kc, kd)
	a = m.M
	if ag == ka {
		goto fO
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+136))
	if kf != 0 {
		goto fP
	}
	kg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kg {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = kg + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ag
	eD = ag
	kh = ke
fR:
	uH = m.G43
	if kh != uH {
		bU = -2147483648
		bV = de
		goto aI
	}
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ki {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ki + 1
fS:
	kj = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < kj {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = kj + 1
fT:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eF
	eH = 1
	eI = b + 208
	kk = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kk {
		bU = eH
		bV = eI
		goto aI
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kl
	if kl != 0 {
		bU = eH
		bV = eI
		goto aI
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	bU = eH
	bV = eI
aI:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = km
	uI = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aZ = Fn13451(m, uJ, bV, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	bW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bW == km {
		goto aJ
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kn {
		goto aJ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ko
	if ko != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kp {
		goto cA
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kq
	if kq != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cA:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kr
	if aZ == kr {
		goto aK
	}
	ks = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ks {
		goto cB
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kt
	if kt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	ku = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ku {
		goto cC
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = kv
	if kv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	uK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eL = uK
fU:
	P = *(*int32)(unsafe.Add(a, uint32(eL)))
	if P == 0 {
		goto fV
	}
	uL = m.G5
	if P != uL {
		goto fW
	}
fV:
	kw = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if kw != 0 {
		eL = kw
		goto fU
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	ah = a0
	w = a0
	x = a0
fX:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY == 0 {
		eQ = 240
		goto aL
	}
	uN = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[239])))
	uO = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(uO)+72))
	if kA == 0 {
		goto fY
	}
	uP = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, bY, kz)
	a = m.M
	bZ = uP
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bZ
	if bZ == 0 {
		ai = 240
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ
	kB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kB {
		goto cD
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = kC
	if kC != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cD:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eN
	b0 = m.Env.PyList_New(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b0
	if b0 == eN {
		ai = 241
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b1 == 0 {
		eQ = 241
		goto aL
	}
	uR = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[239])))
	uS = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(uS)+76))
	if kE == 0 {
		goto f0
	}
	uT = m.T0[kE].(func(*base.Module, int32, int32, int32) int32)(m, b1, kD, b0)
	a = m.M
	kF = uT
f1:
	if kF < 0 {
		ai = 241
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kG = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < kG {
		goto cE
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = kH
	if kH != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cE:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kI
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b2 == kI {
		eQ = 242
		goto aL
	}
	uV = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[235])))
	uW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(uW)+72))
	if kK == 0 {
		goto f2
	}
	uX = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, b2, kJ)
	a = m.M
	y = uX
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = y
	if y == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = y
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kL + 1
f4:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kM
	uZ = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = y
	u1 = m.Env.PyObject_VectorcallMethod(m, u0, b+208, int32(-2147483647), kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = u1
	kN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kN {
		goto cG
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kO
	if kO != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kP = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kP {
		goto cH
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = kQ
	if kQ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
cH:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = kR
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b3 == kR {
		goto cF
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kS {
		goto cI
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kT
	if kT != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cI:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = kU
	if x == kU {
		goto aM
	}
	kV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kV {
		goto aM
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kW
	if kW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = kX
	if ah == kX {
		goto aN
	}
	kY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kY {
		goto aN
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kZ
	if kZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k0
	if w == k0 {
		goto aO
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k1 {
		goto aO
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = k2
	if k2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	u2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[232])))
	u3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(u3)+64))
	if k4 != 0 {
		goto f5
	}
	u4 = m.Env.PyObject_Call(m, i, k3, int32(0))
	a = m.M
	aj = u4
aP:
	lK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lK {
		goto cJ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lL
	if lL != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cJ:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eU
	if aj == eU {
		f = eU
		g = aY
		goto b
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lM {
		goto i
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lN
	if lN != 0 {
		goto i
	}
	lO = aj
f6:
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
i:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cc
	lP = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < lP {
		lQ = cc
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = lP + 1
	vw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lQ = vw
f7:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = lQ
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[241])))
	a2 = m.Env.PyObject_VectorcallMethod(m, vy, b+208, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a2
	ce = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ce == cd {
		goto aQ
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < lR {
		goto aQ
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = lS
	if lS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if a2 != 0 {
		goto f8
	}
	f = cd
	g = 245
	goto b
fJ:
	uC = m.Env.PyObject_GetAttr(m, bS, j4)
	a = m.M
	aX = uC
	goto fK
fL:
	eC = m.T0[j8].(func(*base.Module, int32, int32, int32) int32)(m, af, aX, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eC
	if eC == 0 {
		f = eB
		g = aY
		goto b
	}
	i = eC
	goto fN
f8:
	lV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lV {
		goto cK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lW
	if lW != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cK:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eV
	lX = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[33])))
	eW = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[142])))
	vC = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, vB, eW, vC)
	a = m.M
	if cf == eV {
		goto f9
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lY {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = lY + 1
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cf
gb:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if vG != 0 {
		goto gc
	}
	l5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l5 + 37895
	vH = m.G27
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	vJ = m.Env.PyErr_Format(m, vI, l5+11197, b+112)
	a = m.M
	goto X
aK:
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lT {
		goto o
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lU
	if lU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto o
fO:
	vz = m.G4
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	m.Env.PyErr_SetObject(m, vA, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto aK
fP:
	bT = m.T0[kf].(func(*base.Module, int32, int32, int32) int32)(m, ag, kb, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bT
	if bT == 0 {
		goto aK
	}
	uG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eD = bT
	kh = uG
	goto fR
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = P
	kx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kx {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = kx + 1
gd:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	ky = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ky {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ky + 1
ge:
	uM = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	ah = P
	w = uM
	x = bX
	goto fX
f5:
	vq = m.G1
	vr = m.Env.Py_EnterRecursiveCall(m, vq+19531)
	a = m.M
	if vr != 0 {
		aj = 0
		goto aP
	}
	lJ = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, i, k3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if lJ != 0 {
		aj = lJ
		goto aP
	}
	vs = m.Env.PyErr_Occurred(m)
	a = m.M
	if vs != 0 {
		goto gf
	}
	vt = m.G1
	vu = m.G12
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	m.Env.PyErr_SetString(m, vv, vt+56327)
	a = m.M
gf:
	aj = 0
	goto aP
j:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k9
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b5 == k9 {
		goto aR
	}
	la = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < la {
		goto aR
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = lb
	if lb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aR:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lc
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if b6 == lc {
		goto aS
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ld {
		goto aS
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = le
	if le != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aS:
	lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lf
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b7 == lf {
		goto aT
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lg {
		goto aT
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lh
	if lh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aT:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = li
	lj = m.G1
	Fn13461(m, lj+89289, a1, lj+2597)
	a = m.M
	Fn13593(m, l1, b+236, b+248, b+204)
	a = m.M
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = u9
	az = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	b8 = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b8
	if b8 == li {
		goto aU
	}
	va = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(va)+64))
	if lk != 0 {
		goto gg
	}
	vb = m.Env.PyObject_Call(m, i, b8, int32(0))
	a = m.M
	o = vb
aV:
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lm {
		goto cL
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ln
	if ln != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lo = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lo {
		goto cM
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lp
	if lp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cM:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = lq
	if o == lq {
		goto aU
	}
	vi = m.G31
	if o == vi {
		goto cN
	}
	vj = m.G30
	if o == vj {
		goto cN
	}
	vk = m.G5
	if o != vk {
		goto gh
	}
cN:
	vl = m.G31
	eS = base.B2i32(o == vl)
gi:
	lr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lr {
		goto cO
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ls
	if ls != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
cO:
	if eS < 0 {
		goto aU
	}
	if eS != 0 {
		goto gj
	}
	vn = m.Env.PyThreadState_Get(m)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13485(m, vn, vo, vp, az)
	a = m.M
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
aU:
	Fn13594(m, l1, x, ah, w)
	a = m.M
	f = 0
	g = aY
	goto b
t:
	k6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k6
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b4 == k6 {
		a1 = ai
		goto j
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < k7 {
		a1 = ai
		goto j
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k8
	if k8 != 0 {
		a1 = ai
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	a1 = ai
	goto j
aL:
	k5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = k5 + 37895
	u5 = m.G27
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_Format(m, u6, k5+11197, b+144)
	a = m.M
	ai = eQ
	goto t
fY:
	uQ = m.Env.PyObject_GetAttr(m, bY, kz)
	a = m.M
	bZ = uQ
	goto fZ
f0:
	uU = m.Env.PyObject_SetAttr(m, b1, kD, b0)
	a = m.M
	kF = uU
	goto f1
f2:
	uY = m.Env.PyObject_GetAttr(m, b2, kJ)
	a = m.M
	y = uY
	goto f3
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	a1 = 242
	goto j
gj:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b9 == 0 {
		goto aW
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lt {
		goto aW
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lu
	if lu != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aW:
	lv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == lv {
		goto aX
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lw {
		goto aX
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lx
	if lx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aX:
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ly
	if az == ly {
		goto aY
	}
	lz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lz {
		goto aY
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lA
	if lA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aY:
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = ah
	lC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lC
	if cb == lC {
		goto aZ
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < lD {
		goto aZ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = lE
	if lE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aZ:
	if x == 0 {
		goto a0
	}
	lF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lF {
		goto a0
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lG
	if lG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a0:
	if w == 0 {
		goto i
	}
	lH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lH {
		goto i
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lI
	if lI == 0 {
		lO = w
		goto f6
	}
	goto i
gg:
	vc = m.G1
	vd = m.Env.Py_EnterRecursiveCall(m, vc+19531)
	a = m.M
	if vd != 0 {
		o = 0
		goto aV
	}
	ll = m.T0[lk].(func(*base.Module, int32, int32, int32) int32)(m, i, b8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ll != 0 {
		o = ll
		goto aV
	}
	ve = m.Env.PyErr_Occurred(m)
	a = m.M
	if ve != 0 {
		goto gk
	}
	vf = m.G1
	vg = m.G12
	vh = *(*int32)(unsafe.Add(a, uint32(vg)))
	m.Env.PyErr_SetString(m, vh, vf+56327)
	a = m.M
gk:
	o = 0
	goto aV
gh:
	vm = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	eS = vm
	goto gi
f9:
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto cP
	}
	vD = m.G11
	vE = *(*int32)(unsafe.Add(a, uint32(vD)))
	vF = m.Env.PyErr_GivenExceptionMatches(m, lZ, vE)
	a = m.M
	if vF != 0 {
		goto gl
	}
	l3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l3
	f = l3
	g = 246
	goto b
cP:
	l4 = Fn13464(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = l4
	if l4 == 0 {
		goto X
	}
	goto gb
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cP
gc:
	vK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if vK == 0 {
		l6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = l6 + 64632
		vL = m.G27
		vM = *(*int32)(unsafe.Add(a, uint32(vL)))
		vN = m.Env.PyErr_Format(m, vM, l6+11197, b+128)
		a = m.M
		f = 0
		g = 247
		goto b
	}
	eX = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eX
	l7 = 0
	if eX == 0 {
		f = l7
		g = 247
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < l8 {
		eZ = eX
		l9 = eY
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = l8 + 1
	vO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vP = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eZ = vP
	l9 = vO
gm:
	*(*int32)(unsafe.Add(a, uint32(eZ)+16)) = l9
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ma = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ma {
		mb = eZ
		mc = e0
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ma + 1
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	vR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mb = vR
	mc = vQ
gn:
	*(*int32)(unsafe.Add(a, uint32(mb)+20)) = mc
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	vS = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	vT = m.G43
	if vS != vT {
		cg = -2147483646
		ch = b + 208 | 4
		goto a1
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	md = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < md {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = md + 1
gp:
	me = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < me {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = me + 1
gq:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e3
	e5 = 3
	e6 = b + 208
	mf = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mf {
		cg = e5
		ch = e6
		goto a1
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = mg
	if mg != 0 {
		cg = e5
		ch = e6
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	cg = e5
	ch = e6
a1:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = vX
	vY = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = Q
	if Q == 0 {
		goto gr
	}
	mh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mh {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = mh + 1
gs:
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aA = m.Env.PyObject_Vectorcall(m, vZ, ch, cg, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	ci = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ci == 0 {
		goto a2
	}
	mi = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mi {
		goto a2
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = mj
	if mj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	mk = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mk {
		goto cQ
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = ml
	if ml != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mm {
		goto cR
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mn
	if mn != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mo = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mo {
		goto cS
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mp
	if mp != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if aA != 0 {
		goto gt
	}
gr:
	f = l7
	g = 246
	goto b
gt:
	mq = Fn13638(m, l0, aA, b+252)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < mr {
		goto cT
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ms
	if ms != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cT:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mt
	if mq == 1 {
		goto gu
	}
	if mq != 0 {
		f = mt
		g = 246
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	mw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mw {
		e9 = a3
		goto aC
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mx
	if mx == 0 {
		goto eU
	}
	e9 = a3
	goto aC
gu:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cj == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mu {
		goto a3
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mv
	if mv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dd = b
	goto u
eY:
	ck = m.Env.PyObject_GetIter(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ck
	mB = 251
	if ck == 0 {
		d = l1
		e = mB
		goto a
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(v2)+112))
	if mC == 0 {
		d = l1
		e = mB
		goto a
	}
	fa = mC
	mD = -1
	z = ck
	goto e0
e6:
	w6 = m.G4
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	m.Env.PyErr_SetObject(m, w7, mT)
	a = m.M
	d = l1
	e = R
	goto a
ay:
	oo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < oo {
		d = l1
		e = R
		goto a
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = op
	if op != 0 {
		d = l1
		e = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d = l1
	e = R
	goto a
fa:
	w4 = m.G4
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)))
	m.Env.PyErr_SetObject(m, w5, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto ay
r:
	mI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mI {
		goto cU
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mJ
	if mJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cU:
	mK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < mL {
		goto k
	}
	wb = m.G5
	*(*int32)(unsafe.Add(a, uint32(wb))) = mL + 1
	goto k
e1:
	fe = m.T0[fa].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fe
	if fe != 0 {
		mM = fe
		aC = r
		goto e3
	}
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto r
	}
	v8 = m.G22
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = Fn13484(m, mH, v9)
	a = m.M
	if wa != 0 {
		goto gv
	}
	d = l1
	e = 251
	goto a
cd:
	*(*int32)(unsafe.Add(a, uint32(fd))) = mG + 1
	cl = fd
	goto ce
e2:
	v7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if v7 <= r {
		goto r
	}
	fc = *(*int32)(unsafe.Add(a, uint32(z+16+r<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < mF {
		cl = fc
		goto ce
	}
	mG = mF
	fd = fc
	goto cd
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
e4:
	wf = m.Env.PyObject_GetAttr(m, ff, mQ)
	a = m.M
	a4 = wf
	goto e5
e7:
	fg = m.T0[mU].(func(*base.Module, int32, int32, int32) int32)(m, ak, a4, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fg
	if fg == 0 {
		d = l1
		e = R
		goto a
	}
	A = fg
	goto e9
fb:
	cn = m.T0[m1].(func(*base.Module, int32, int32, int32) int32)(m, al, mX, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cn
	if cn == 0 {
		goto ay
	}
	wj = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	m3 = wj
	fh = cn
	goto fd
fe:
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < m4 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = m4 + 1
gw:
	m5 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < m5 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = m5 + 1
gx:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fj
	fl = 1
	fm = b + 208
	m6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < m6 {
		co = fl
		cp = fm
		goto aw
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = m7
	if m7 != 0 {
		co = fl
		cp = fm
		goto aw
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	co = fl
	cp = fm
	goto aw
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = S
	nj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nj {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = nj + 1
gy:
	fq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nk {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nk + 1
gz:
	wp = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	a6 = S
	aD = wp
	B = fq
	goto fi
fj:
	wt = m.Env.PyObject_GetAttr(m, fr, nl)
	a = m.M
	C = wt
	goto fk
fn:
	wY = m.G1
	wZ = m.Env.Py_EnterRecursiveCall(m, wY+19531)
	a = m.M
	if wZ != 0 {
		goto cV
	}
	oi = m.T0[nF].(func(*base.Module, int32, int32, int32) int32)(m, A, nE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if oi != 0 {
		aG = oi
		goto cl
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto cV
	}
	w1 = m.G1
	w2 = m.G12
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	m.Env.PyErr_SetString(m, w3, w1+56327)
	a = m.M
cV:
	aG = 0
	goto cl
f:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nJ
	cu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cu == nJ {
		goto a4
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nK {
		goto a4
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nL
	if nL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a4:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nM
	cv = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cv == nM {
		goto a5
	}
	nN = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nN {
		goto a5
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nO
	if nO != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cw == 0 {
		goto a6
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nP {
		goto a6
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nQ
	if nQ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a6:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nR
	nS = m.G1
	Fn13461(m, nS+89289, 253, nS+2597)
	a = m.M
	Fn13593(m, l1, b+236, b+248, b+240)
	a = m.M
	wD = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = wE
	aE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	cx = m.Env.PyTuple_FromArray(m, b+208, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	if cx == nR {
		goto a7
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	wF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(wF)+64))
	if nT != 0 {
		goto gA
	}
	wG = m.Env.PyObject_Call(m, aF, cx, int32(0))
	a = m.M
	s = wG
cW:
	nV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < nV {
		goto cX
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = nW
	if nW != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	ft = *(*int32)(unsafe.Add(a, uint32(b)+244))
	nX = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < nX {
		goto cY
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = nY
	if nY != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cY:
	nZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nZ
	if s == nZ {
		goto a7
	}
	wN = m.G31
	if s == wN {
		goto cZ
	}
	wO = m.G30
	if s == wO {
		goto cZ
	}
	wP = m.G5
	if s != wP {
		goto gB
	}
cZ:
	wQ = m.G31
	fu = base.B2i32(s == wQ)
gC:
	n0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < n0 {
		goto c0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = n1
	if n1 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c0:
	if fu < 0 {
		goto a7
	}
	if fu != 0 {
		goto gD
	}
	wS = m.Env.PyThreadState_Get(m)
	a = m.M
	wT = *(*int32)(unsafe.Add(a, uint32(b)+236))
	wU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn13485(m, wS, wT, wU, aE)
	a = m.M
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fv
a7:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+228))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+224))
	Fn13594(m, l1, B, wV, wW)
	a = m.M
	d = l1
	e = R
	goto a
fm:
	nG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nG + 37895
	wA = m.G27
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, nG+11197, b+64)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ct == 0 {
		goto f
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nH {
		goto f
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nI
	if nI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	goto f
gD:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cy == 0 {
		goto a8
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < n2 {
		goto a8
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = n3
	if n3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = n4
	cz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cz == n4 {
		goto a9
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < n5 {
		goto a9
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = n6
	if n6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
a9:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = n7
	if aE == n7 {
		goto ba
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < n8 {
		goto ba
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = n9
	if n9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ba:
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(oa)))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(oa))) = wX
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ob
	cB = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cA == ob {
		goto bb
	}
	oc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oc {
		goto bb
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = od
	if od != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bb:
	if B == 0 {
		goto bc
	}
	oe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oe {
		goto bc
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = of
	if of != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bc:
	if cB == 0 {
		r = aC
		goto h
	}
	og = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < og {
		r = aC
		goto h
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = oh
	if oh != 0 {
		r = aC
		goto h
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	r = aC
	goto h
gA:
	wH = m.G1
	wI = m.Env.Py_EnterRecursiveCall(m, wH+19531)
	a = m.M
	if wI != 0 {
		goto c1
	}
	nU = m.T0[nT].(func(*base.Module, int32, int32, int32) int32)(m, aF, cx, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if nU != 0 {
		s = nU
		goto cW
	}
	wJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if wJ != 0 {
		goto c1
	}
	wK = m.G1
	wL = m.G12
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	m.Env.PyErr_SetString(m, wM, wK+56327)
	a = m.M
c1:
	s = 0
	goto cW
gB:
	wR = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	fu = wR
	goto gC
dh:
	fw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < oK {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = oK + 1
gE:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if a7 != 0 {
		goto gF
	}
	fx = 0
c2:
	H = fx
	I = fw
	fy = G
	goto di
gF:
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		fx = a7
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = oL + 1
	fx = a7
	goto c2
dk:
	fz = m.Env.PyObject_GetIter(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fz
	oR = 251
	if fz == 0 {
		k = oR
		goto c
	}
	xd = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(xd)+112))
	if oS == 0 {
		k = oR
		goto c
	}
	fA = -1
	cK = oS
	goto br
l:
	oY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < oY {
		goto c3
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = oZ
	if oZ != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
c3:
	o0 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = fy
	o1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o1
	if cL == o1 {
		goto bd
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < o2 {
		goto bd
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = o3
	if o3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bd:
	if I == 0 {
		goto be
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < o4 {
		goto be
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = o5
	if o5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	if H == 0 {
		goto bf
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < o6 {
		goto bf
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = o7
	if o7 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cN == 0 {
		goto c4
	}
	xk = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	if xk == aH {
		goto c4
	}
	xl = m.Env.PyException_SetTraceback(m, cN, aH)
	a = m.M
c4:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = cN
	if cO == 0 {
		goto bg
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < o8 {
		goto bg
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = o9
	if o9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	if cM == 0 {
		goto bh
	}
	pa = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pa {
		goto bh
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = pb
	if pb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bh:
	if aH == 0 {
		d = j
		e = g
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < pc {
		d = j
		e = g
		goto a
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pd
	if pd != 0 {
		d = j
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	d = j
	e = g
	goto a
dl:
	fF = m.T0[cK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fF
	if fF != 0 {
		pe = fF
		am = p
		goto dn
	}
	oX = m.Env.PyErr_Occurred(m)
	a = m.M
	if oX == 0 {
		goto l
	}
	xh = m.G22
	xi = *(*int32)(unsafe.Add(a, uint32(xh)))
	xj = Fn13484(m, oX, xi)
	a = m.M
	if xj != 0 {
		goto gG
	}
	k = 251
	goto c
bs:
	*(*int32)(unsafe.Add(a, uint32(fD))) = oW + 1
	fE = fD
	goto bt
dm:
	if oT <= p {
		goto l
	}
	fC = *(*int32)(unsafe.Add(a, uint32(T+p<<2+16)))
	oV = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < oV {
		fE = fC
		goto bt
	}
	fD = fC
	oW = oV
	goto bs
gG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
do:
	xp = m.Env.PyObject_GetAttr(m, fG, ph)
	a = m.M
	D = xp
	goto dp
c5:
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
	p = am
	goto e
dq:
	xW = m.G4
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	m.Env.PyErr_SetObject(m, xX, pk)
	a = m.M
	k = t
	goto c
dr:
	pn = m.T0[pl].(func(*base.Module, int32, int32, int32) int32)(m, an, D, pj)
	a = m.M
	if pn == 0 {
		k = t
		goto c
	}
	h = pn
	goto bu
J:
	qd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qd {
		k = t
		goto c
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qe
	if qe != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = t
	goto c
ds:
	xU = m.G4
	xV = *(*int32)(unsafe.Add(a, uint32(xU)))
	m.Env.PyErr_SetObject(m, xV, pq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto J
dt:
	cQ = m.T0[ps].(func(*base.Module, int32, int32, int32) int32)(m, ao, D, pp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cQ
	if cQ == 0 {
		goto J
	}
	xt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	fH = cQ
	pu = xt
	goto dv
dw:
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < pv {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = pv + 1
gH:
	pw = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < pw {
		goto gI
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = pw + 1
gI:
	fK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fJ
	fL = 1
	fM = b + 192
	px = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < px {
		cR = fL
		cS = fM
		goto H
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = py
	if py != 0 {
		cR = fL
		cS = fM
		goto H
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
	cR = fL
	cS = fM
	goto H
dz:
	pK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < pK {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = pK + 1
gJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < pL {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = pL + 1
gK:
	xA = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	l = xA
	n = fQ
	goto dA
dB:
	xE = m.Env.PyObject_GetAttr(m, fR, pM)
	a = m.M
	aI = xE
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pP
	xI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xI
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[234])))
	pR = 0
	a9 = m.Env.PyObject_VectorcallMethod(m, xK, b+192, int32(-2147483646), pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	cV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if cV == pR {
		goto bi
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < pS {
		goto bi
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = pT
	if pT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	pU = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < pU {
		goto c6
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = pV
	if pV != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
c6:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = pW
	if a9 == pW {
		goto by
	}
	pX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pX {
		goto c7
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pY
	if pY != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c7:
	pZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = pZ
	if n == pZ {
		goto bj
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p0 {
		goto bj
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p1
	if p1 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bj:
	if aq == 0 {
		goto bk
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p2 {
		goto bk
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p3
	if p3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bk:
	if l == 0 {
		goto bl
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p4 {
		goto bl
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = p5
	if p5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bl:
	xL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[232])))
	xM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(xM)+64))
	if p7 != 0 {
		goto gL
	}
	xN = m.Env.PyObject_Call(m, h, p6, int32(0))
	a = m.M
	aJ = xN
c8:
	p9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p9 {
		goto c9
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qa
	if qa != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c9:
	if aJ == 0 {
		k = t
		goto c
	}
	qb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qb {
		p = am
		goto e
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qc
	if qc != 0 {
		p = am
		goto e
	}
	qO = aJ
	goto c5
gL:
	xO = m.G1
	xP = m.Env.Py_EnterRecursiveCall(m, xO+19531)
	a = m.M
	if xP != 0 {
		goto da
	}
	p8 = m.T0[p7].(func(*base.Module, int32, int32, int32) int32)(m, h, p6, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if p8 != 0 {
		aJ = p8
		goto c8
	}
	xQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if xQ != 0 {
		goto da
	}
	xR = m.G1
	xS = m.G12
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	m.Env.PyErr_SetString(m, xT, xR+56327)
	a = m.M
da:
	aJ = 0
	goto c8
dF:
	x2 = m.G1
	x3 = m.Env.Py_EnterRecursiveCall(m, x2+19531)
	a = m.M
	if x3 != 0 {
		goto db
	}
	qq = m.T0[qp].(func(*base.Module, int32, int32, int32) int32)(m, h, cZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if qq != 0 {
		u = qq
		goto bz
	}
	x4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x4 != 0 {
		goto db
	}
	x5 = m.G1
	x6 = m.G12
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	m.Env.PyErr_SetString(m, x7, x5+56327)
	a = m.M
db:
	u = 0
	goto bz
dG:
	yc = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	fU = yc
	goto dH
dI:
	if aK == 0 {
		goto bm
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < qy {
		goto bm
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = qz
	if qz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = qA
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c0 == qA {
		goto bn
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < qB {
		goto bn
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = qC
	if qC != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	qD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = qD
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if c1 == qD {
		goto bo
	}
	qE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qE {
		goto bo
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qF
	if qF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bo:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(j)+92))
	c2 = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = aq
	if c2 == qG {
		goto bp
	}
	qI = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < qI {
		goto bp
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = qJ
	if qJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bp:
	if n == 0 {
		goto bq
	}
	qK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qK {
		goto bq
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qL
	if qL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bq:
	if l == 0 {
		p = am
		goto e
	}
	qM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < qM {
		p = am
		goto e
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = qN
	if qN != 0 {
		p = am
		goto e
	}
	qO = l
	goto c5
}
