//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p35"
	"unsafe"
)

func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, ae, l, D, af, i, s int32
	var E, t, F, G, H, I, j, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, n, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, o, V, W, aI, aJ, k, X, p, e, aK int32
	var aL, aM, aN, aO, q, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G22
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G22
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ge(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return int32(uint32(p^-1) >> 31)
e:
	if k != 0 {
		goto m
	}
	return 1
b:
	return 0
n:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if d != 0 {
		goto o
	}
	return -1
j:
	ae = m.G25
	if h != ae {
		goto p
	}
	l = 1
	if l0 == l1 {
		b = l
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G25
	if D != af {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto r
	}
	j = int32(uint32(i) >> 3)
s:
	if j == 0 {
		b = l
		goto a
	}
	if j == 1 {
		goto n
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
t:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto t
	}
	k = x
	goto e
k:
	ac = m.G25
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto u
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
u:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto v
	}
	if base.F64_ge(f, float64(0)) == 0 {
		goto b
	}
	return 1
v:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
w:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
p:
	ap = m.G11
	if h != ap {
		goto x
	}
	if l0 != l1 {
		goto y
	}
	return 1
q:
	ai = m.G22
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto z
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_le(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
r:
	E = 3
	t = i & E
	F = s & E
	if !(uint32(t) <= uint32(F)) {
		p = -1
		goto d
	}
	if !(uint32(F) <= uint32(t)) {
		p = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(s)>>(uint(G)%32))) * (1 - t)
	if I != 0 {
		p = I
		goto d
	}
	j = H
	goto s
z:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto A
	}
	if base.F64_le(g, float64(0)) == 0 {
		goto b
	}
	b = l
	goto a
A:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
C:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if c != 0 {
		goto D
	}
	return -1
B:
	if N == 0 {
		b = l
		goto a
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto C
D:
	ak = m.G23
	if c == ak {
		goto g
	}
	al = m.G24
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto E
	}
g:
	an = m.G23
	n = base.B2i32(c == an)
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return n
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	n = ao
	goto F
x:
	at = m.G10
	if h != at {
		goto G
	}
	if l0 != l1 {
		goto H
	}
	return 1
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G11
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto I
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
I:
	return int32(uint32(S^-1) >> 31)
G:
	ay = m.G26
	if h != ay {
		goto c
	}
	if l0 != l1 {
		goto J
	}
	return 1
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G10
	if T == au {
		av = Fn3528(m, l0, l1)
		a = m.M
		return av
	}
	aw = m.G26
	if T != aw {
		goto c
	}
	ax = Fn3529(m, l0, l1)
	a = m.M
	return ax
J:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G26
	if U == az {
		aA = Fn3530(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G10
	if U != aB {
		goto c
	}
	aC = Fn3531(m, l0, l1)
	a = m.M
	return aC
o:
	aD = m.G23
	if d == aD {
		goto h
	}
	aE = m.G24
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G23
	o = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = aH
	goto L
m:
	if i&2 != 0 {
		goto M
	}
	X = k
N:
	p = X
	goto d
M:
	X = 0 - k
	goto N
l:
	aK = m.G23
	if e == aK {
		goto i
	}
	aL = m.G24
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto O
	}
i:
	aN = m.G23
	q = base.B2i32(e == aN)
P:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = q
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return q
O:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	q = aO
	goto P
}
func Fn4656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dP, nQ, b, fo, nR, dQ, nS, bG, fp, fq, nT, nU, nV, fr, dR, fs int32
	var aF, nW, ft, nX, fu, nY, nZ, C, fv, fw, fx, n0, n1, cK, dS, fy int32
	var fz, fA, fB, a6, bH, fC, fD, n2, n3, fE, bI, fF, fG, fH, fI, D int32
	var fJ, fK, fL, fM, n4, dT, n5, bJ, fN, fO, n6, n7, n8, fP, Y, n9 int32
	var fQ, oa, fR, ob, oc, o, dU, fS, fT, fU, od, oe, E, fV, dV, fW int32
	var fX, fY, dW, of, og, oh, oi, fZ, f0, f1, f2, f3, f4, f5, f6, oj int32
	var dX, ok, bK, f7, f8, ol, om, on, f9, dY, am, oo, op, cL, cM, ga int32
	var gb, gc, gd, bL, ge, a7, gf, gg, F, gh, gi, gj, gk, gl, gm, aG int32
	var oq, or, os, ot, gn, gp, gq, gr, gs, gt, gu, ou, dZ, ov, bM, gv int32
	var gw, ow, ox, oy, gx, d0, aH, oz, gy, oA, gz, oB, oC, w, gA, gB int32
	var gC, oD, oE, G, gD, d1, gE, gF, gG, oF, oG, oH, oI, gH, gI, gJ int32
	var gK, gL, gM, oJ, d2, oK, bN, gN, gO, oL, oM, oN, gP, d3, gQ, oO int32
	var d4, oP, bO, gR, gS, oQ, oR, oS, gT, Z, oT, gU, oU, gV, oV, oW int32
	var a8, bP, gW, gX, gY, gZ, oX, d5, oY, bQ, g0, g1, oZ, o0, o1, g2 int32
	var aa, o2, o3, d6, d7, g3, g4, g5, g6, bR, a9, g7, g8, g9, bS, ha int32
	var hb, hc, hd, bT, o4, o5, he, ab, hf, hg, hh, hi, d8, hj, hk, d9 int32
	var hl, hm, hn, ho, o6, ea, o7, bU, hp, hq, o8, o9, pa, hr, ac, pb int32
	var hs, pc, ht, pd, pe, p, eb, ba, hu, hv, hw, pf, pg, H, hx, ec int32
	var hy, hz, hA, ed, ph, pi, pj, pk, hB, hC, hD, hE, hF, cN, hG, pl int32
	var pm, ad, cO, pn, ee, po, hH, pp, pq, pr, ps, bb, pt, pu, cP, cQ int32
	var hI, hJ, hK, hL, hM, bV, ef, hN, hO, bc, hP, hQ, hR, hS, eg, cR int32
	var hT, hU, h, x, bW, pv, eh, aI, pw, hV, ei, hW, ej, hX, px, aJ int32
	var I, J, hY, hZ, py, ek, pz, bX, h0, h1, pA, pB, pC, h2, y, pD int32
	var h3, pE, h4, pF, pG, K, h5, h6, pH, pI, bd, be, h7, h8, el, em int32
	var h9, ia, an, aK, cS, cT, ib, bY, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, bZ, ip, iq, cU, ir, is, it, iu, cV, iv, iw, ao int32
	var cW, ix, iy, iz, iA, pJ, cX, aL, ap, pK, iB, pL, pM, pN, pO, pP int32
	var en, iC, eo, iD, pQ, iE, ep, iF, pR, pS, eq, cY, pT, er, pU, b0 int32
	var iG, iH, pV, pW, pX, iI, ae, pY, iJ, pZ, iK, p0, p1, z, es, iL int32
	var iM, iN, p2, p3, b1, L, iO, et, iP, iQ, iR, p4, p5, p6, p7, iS int32
	var iT, iU, iV, iW, p8, p9, e, eu, qa, iX, qb, iY, qc, qd, af, iZ int32
	var i0, qe, qf, b2, b3, i1, i2, ev, ew, i3, i4, aM, b4, cZ, c0, aN int32
	var i5, i6, c1, ex, qg, qh, aq, qi, i7, qj, i8, qk, ql, ag, i9, ja int32
	var qm, qn, b5, b6, jb, jc, ey, ez, jd, je, aO, b7, c2, c3, c4, jf int32
	var jg, c5, jh, ji, eA, qo, qp, ar, qq, jj, qr, jk, qs, qt, ah, c6 int32
	var jl, jm, qu, qv, b8, b9, jn, jo, eB, eC, jp, jq, aP, ca, c7, c8 int32
	var c9, jr, js, jt, ju, da, qw, jv, qx, jw, qy, qz, A, jx, jy, jz int32
	var qA, qB, eD, N, jA, eE, jB, jC, jD, qC, qD, qE, qF, jE, jF, jG int32
	var jH, jI, eF, qG, qH, as, qI, qJ, cb, cc, jJ, jK, eG, eH, jL, jM int32
	var aQ, cd, db, dc, O, jN, jO, bf, qK, qL, qM, qN, jP, jQ, jR, jS int32
	var jT, bg, qO, qP, P, qQ, dd, qR, qS, qT, jU, at, qU, de, qV, qW int32
	var qX, jV, au, eI, qY, qZ, q0, jW, q1, q2, jX, jY, jZ, j0, j1, ce int32
	var j2, j3, j4, j5, q3, q4, cf, cg, j6, j7, eJ, eK, j8, j9, aR, ch int32
	var df, dg, ci, ka, kb, kc, kd, bh, ke, kf, kg, eL, q5, q6, av, q7 int32
	var q8, cj, ck, kh, ki, eM, eN, kj, kk, aS, cl, dh, di, Q, kl, km int32
	var ai, q9, ra, rb, rc, kn, ko, kp, kq, kr, R, rd, re, aw, rf, ks int32
	var rg, kt, rh, ri, B, ku, kv, rj, rk, ax, rl, kw, rm, kx, rn, ro int32
	var bi, ky, kz, rp, rq, cm, cn, kA, kB, eO, eP, kC, kD, dj, aT, co int32
	var dk, S, kE, kF, kG, kH, eQ, rr, rs, rt, ru, kI, kJ, kK, rv, rw int32
	var cp, cq, kL, kM, eR, eS, kN, kO, dl, aU, cr, dm, dn, kP, kQ, eT int32
	var kR, kS, kT, eU, rx, ry, ay, rz, kU, rA, kV, rB, rC, aj, kW, kX int32
	var rD, rE, cs, ct, kY, kZ, eV, eW, k0, k1, aV, cu, do, dp, dq, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, rF, rG, az, rH, la, rI, lb, rJ, rK int32
	var ak, lc, ld, rL, rM, cv, cw, le, lf, eX, eY, lg, lh, aW, cx, dr int32
	var ds, T, li, lj, eZ, rN, rO, rP, rQ, lk, ll, dt, lm, ln, lo, e0 int32
	var rR, rS, aA, rT, lp, rU, lq, rV, rW, aX, lr, ls, lt, rX, rY, lu int32
	var lv, lw, rZ, du, dv, r0, r1, r2, lx, U, r3, dw, r4, r5, r6, ly int32
	var aB, e1, r7, r8, r9, lz, cy, sa, sb, lA, lB, lC, lD, lE, cz, lF int32
	var lG, lH, lI, e2, sc, sd, cA, lJ, lK, bj, lL, lM, lN, lO, se, sf int32
	var aC, sg, sh, e3, e4, lP, lQ, lR, lS, bk, lT, dx, lU, si, sj, aY int32
	var lV, dy, lW, lX, lY, lZ, l3, l4, l5, dz, l6, l7, l8, sk, sl, aD int32
	var sm, sn, cB, cC, l9, ma, e5, e6, mb, mc, aZ, cD, dA, dB, dC, md int32
	var me, mf, mg, mh, e7, e8, a0, so, e9, sp, sq, bl, mi, mj, mk, ml int32
	var bm, bn, bo, dD, fa, mm, fb, fc, dE, fd, mn, mo, mp, dF, dG, mq int32
	var mr, ms, mt, mu, fe, mv, mw, ff, fg, fh, mx, my, mz, mA, mB, mC int32
	var mD, mE, c, d, mF, i, j, k, l, mG, mH, mI, mJ, mK, mL, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, mM, dH int32
	var mN, mO, mP, mQ, mR, mS, a1, a2, bE, a3, sr, mT, ss, mU, st, su int32
	var V, mV, mW, mX, sv, sw, dI, fi, mY, mZ, m0, m1, bF, cE, m2, m3 int32
	var m4, cF, m5, m6, m7, m8, fj, m9, na, nb, nc, nd, ne, nf, a4, ng int32
	var nh, cG, f, g, cH, ni, nj, nk, nl, nm, nn, no, np, nq, a5, n int32
	var q, r, al, W, X, s, t, u, v, dJ, nr, ns, nt, nu, dK, nv int32
	var nw, dL, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, fk int32
	var nK, nL, fl, nM, sx, dM, dN, fm, fn, dO, nN, cI, cJ, aE, nO, nP int32
	dP = 0
	nQ = m.G0
	b = nQ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP
	fo = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[0])))
	dQ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	nS = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, nR, dQ, nS)
	a = m.M
	if bG == dP {
		goto b8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fp {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fp + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	aF = bG
ca:
	nW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[2])))
	nX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if fu == 0 {
		goto cb
	}
	nY = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, aF, ft)
	a = m.M
	C = nY
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	fv = 913
	if C != 0 {
		goto cd
	}
	np = 0
	nq = fv
ce:
	a5 = 0
	n = b
	q = a5
	r = np
	al = nq
	W = a5
	X = a5
	s = a5
	t = a5
	u = a5
	v = a5
d:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if dJ == 0 {
		goto p
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nr {
		goto p
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ns
	if ns != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nt {
		goto q
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nu
	if nu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if dK == 0 {
		goto r
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nv {
		goto r
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nw
	if nw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
r:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if dL == 0 {
		goto s
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nx {
		goto s
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ny
	if ny != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	nz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nz {
		goto t
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nA
	if nA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	nB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nB {
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nC
	if nC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nD {
		goto v
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nE
	if nE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	nF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nF {
		goto w
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nG
	if nG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	nH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nH {
		goto x
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nI
	if nI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	nJ = m.G1
	Fn4423(m, nJ+47647, al, nJ+2220)
	a = m.M
	fk = 0
	if W == fk {
		cI = n
		cJ = fk
		aE = X
		goto k
	}
	nK = n
	nL = fk
	fl = W
	nM = X
cf:
	sx = *(*int32)(unsafe.Add(a, uint32(fl)))
	dM = nK
	dN = nL
	fm = sx
	fn = fl
	dO = nM
cg:
	if 1073741823 < fm {
		cI = dM
		cJ = dN
		aE = dO
		goto k
	}
	nN = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nN
	if nN != 0 {
		cI = dM
		cJ = dN
		aE = dO
		goto k
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	cI = dM
	cJ = dN
	aE = dO
k:
	if aE == 0 {
		goto y
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nO {
		goto y
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nP
	if nP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	m.G0 = cI + 48
	return cJ
b8:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto ak
	}
	nT = m.G17
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, fq, nU)
	a = m.M
	if nV != 0 {
		goto ch
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	fs = fr
ci:
	np = fs
	nq = 913
	goto ce
ak:
	dR = Fn4447(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
	if dR != 0 {
		aF = dR
		goto ca
	}
	fs = 0
	goto ci
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
cb:
	nZ = m.Env.PyObject_GetAttr(m, aF, ft)
	a = m.M
	C = nZ
	goto cc
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n1 = m.G28
	if n0 == n1 {
		goto cj
	}
	a6 = 0
	bH = C
	fC = b + 16 | 4
	fD = -2147483645
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n3
	fE = 0
	bI = Fn4448(m, bH, fC, fD, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if a6 == fE {
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fF {
		goto z
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fG
	if fG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	fH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fH {
		goto am
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fI
	if fI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
am:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if bI == D {
		n = b
		q = D
		r = D
		al = fv
		W = D
		X = D
		s = D
		t = D
		u = D
		v = D
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fJ {
		goto an
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fK
	if fK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fL + 1
cl:
	fM = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[0])))
	dT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, n4, dT, n5)
	a = m.M
	if bJ == 0 {
		goto cm
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fN {
		Y = bJ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fN + 1
	Y = bJ
ao:
	n9 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[5])))
	oa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if fR == 0 {
		goto cn
	}
	ob = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, Y, fQ)
	a = m.M
	o = ob
co:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dU = 915
	if o == 0 {
		ng = Y
		nh = dU
		goto ap
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fS {
		goto aq
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	if fT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fU {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fU + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	E = m.Env.PyObject_VectorcallMethod(m, oe, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if fV < 1073741824 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
A:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	if E == dW {
		f = dW
		g = dU
		goto b
	}
	of = m.G23
	if E == of {
		goto ar
	}
	og = m.G24
	if E == og {
		goto ar
	}
	oh = m.G5
	if E != oh {
		goto cr
	}
ar:
	oi = m.G23
	f1 = base.B2i32(E == oi)
cs:
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto as
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f4
	if f1 == f4 {
		h = l1
		goto at
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	f6 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[0])))
	dX = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[7])))
	ok = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oj, dX, ok)
	a = m.M
	if bK == f5 {
		goto ct
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	am = bK
cv:
	oo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	op = m.G28
	if oo == op {
		goto cw
	}
	bL = am
	ge = b + 20
	a7 = 0
	gf = -2147483646
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	gg = 0
	F = Fn4448(m, bL, ge, gf, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if a7 == gg {
		goto B
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gh {
		goto B
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gi
	if gi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gk {
		goto au
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gl
	if gl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
au:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gm
	aG = 916
	if F == gm {
		f = gj
		g = aG
		goto b
	}
	oq = m.G23
	if F == oq {
		goto av
	}
	or = m.G24
	if F == or {
		goto av
	}
	os = m.G5
	if F != os {
		goto cy
	}
av:
	ot = m.G23
	gq = base.B2i32(F == ot)
cz:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aw
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gt
	if gq == gt {
		goto ax
	}
	gu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[0])))
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[4])))
	ov = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dZ, ov)
	a = m.M
	if bM == 0 {
		goto cA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gv {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gv + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	aH = bM
cC:
	oz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[5])))
	oA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gz == 0 {
		goto cD
	}
	oB = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aH, gy)
	a = m.M
	w = oB
cE:
	if w == 0 {
		a4 = aG
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto ay
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gC + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	G = m.Env.PyObject_VectorcallMethod(m, oE, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	gD = *(*int32)(unsafe.Add(a, uint32(w)))
	if gD < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
C:
	if G == 0 {
		a4 = aG
		goto e
	}
	oF = m.G23
	if G == oF {
		goto az
	}
	oG = m.G24
	if G == oG {
		goto az
	}
	oH = m.G5
	if G != oH {
		goto cH
	}
az:
	oI = m.G23
	gJ = base.B2i32(G == oI)
cI:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto aA
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if gJ != 0 {
		goto ax
	}
	gM = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[0])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[4])))
	oK = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, d2, oK)
	a = m.M
	if bN == 0 {
		goto cJ
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gN + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	a3 = bN
cL:
	sr = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[9])))
	ss = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if mU == 0 {
		goto cM
	}
	st = m.T0[mU].(func(*base.Module, int32, int32) int32)(m, a3, mT)
	a = m.M
	V = st
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	mV = 919
	if V == 0 {
		a4 = mV
		goto e
	}
	mW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mW {
		goto aB
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mX
	if mX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	sv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sw = m.G28
	if sv == sw {
		goto cO
	}
	bF = 0
	cE = V
	m2 = b + 20
	m3 = -2147483646
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	m4 = 0
	cF = Fn4448(m, cE, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF
	if bF == m4 {
		goto D
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < m5 {
		goto D
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = m6
	if m6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
D:
	m7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < m7 {
		goto aC
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = m8
	if m8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aC:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fj
	if cF == fj {
		f = fj
		g = mV
		goto b
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m9 {
		goto aD
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = na
	if na != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aD:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nb
	nc = m.G5
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < nd {
		nf = nc
		goto cQ
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = nd + 1
	nf = ne
cQ:
	nK = b
	nL = nf
	fl = l1
	nM = nb
	goto cf
cj:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fy + 1
cR:
	fz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fz {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fz + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK
	fA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fA {
		goto aE
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	a6 = dS
	bH = cK
	fC = b + 16
	fD = 4
	goto ck
aF:
	n = b
	q = ni
	r = nj
	al = nk
	W = l1
	X = 0
	s = nl
	t = nm
	u = nn
	v = no
	goto d
b:
	cH = 0
	ni = cH
	nj = f
	nk = g
	nl = cH
	nm = cH
	nn = cH
	no = cH
	goto aF
aG:
	f = 0
	g = 915
	goto b
cm:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cT
	}
	n6 = m.G17
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, fO, n7)
	a = m.M
	if n8 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fP = Fn4447(m, dT)
	a = m.M
	if fP == 0 {
		goto aG
	}
	Y = fP
	goto ao
cn:
	oc = m.Env.PyObject_GetAttr(m, Y, fQ)
	a = m.M
	o = oc
	goto co
ap:
	cG = 0
	ni = ng
	nj = cG
	nk = nh
	nl = cG
	nm = cG
	nn = cG
	no = cG
	goto aF
cq:
	dV = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fX = dV
cV:
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto A
cU:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		goto A
	}
	fX = fW
	goto cV
cr:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f0 < fZ {
		f = fZ
		g = dU
		goto b
	}
	f1 = f0
	goto cs
e:
	f = 0
	g = a4
	goto b
aH:
	f = 0
	g = 924
	goto b
f:
	bE = 0
	n = b
	q = bE
	r = a1
	al = a2
	W = ab
	X = bE
	s = bE
	t = bE
	u = bE
	v = bE
	goto d
aI:
	a1 = 0
	a2 = 926
	goto f
at:
	x = b + 20
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	eh = pv
cW:
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	if aI == 0 {
		goto cX
	}
	pw = m.G5
	if aI != pw {
		goto cY
	}
cX:
	hV = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if hV != 0 {
		eh = hV
		goto cW
	}
	ei = 0
	aJ = ei
	I = ei
	J = ei
cZ:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hY
	hZ = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[4])))
	pz = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, py, ek, pz)
	a = m.M
	if bX == hY {
		goto c0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h0 {
		y = bX
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = h0 + 1
	y = bX
aJ:
	pD = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[9])))
	pE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if h4 == 0 {
		goto c1
	}
	pF = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, y, h3)
	a = m.M
	K = pF
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto c3
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h5 {
		goto aK
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h6
	if h6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	pH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pI = m.G28
	if pH == pI {
		goto c4
	}
	an = 0
	aK = K
	cS = x
	cT = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ib = 0
	bY = Fn4448(m, aK, cS, cT, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if an == ib {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ie {
		goto aL
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ig
	if ig != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ih
	if bY == ih {
		goto c5
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aM:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ik
	if I == ik {
		goto G
	}
	il = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < il {
		goto G
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = im
	if im != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if aJ == 0 {
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < in {
		goto H
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = io
	if io != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	bZ = 0
	if J == bZ {
		bl = bZ
		goto l
	}
	ip = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ip {
		bl = bZ
		goto l
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iq
	if iq != 0 {
		bl = bZ
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bl = bZ
l:
	mi = *(*int32)(unsafe.Add(a, uint32(h)))
	if mi <= 1073741823 {
		goto c6
	}
	cI = b
	cJ = h
	aE = bl
	goto k
ct:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto aN
	}
	ol = m.G17
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f8, om)
	a = m.M
	if on != 0 {
		goto c7
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9
	f = f9
	g = 916
	goto b
aN:
	dY = Fn4447(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dY
	if dY != 0 {
		am = dY
		goto cv
	}
	f = 0
	g = 916
	goto b
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cw:
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gb {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gb + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	gc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gc {
		goto aO
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gd
	if gd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aO:
	bL = cM
	ge = b + 16
	a7 = cL
	gf = 3
	goto cx
cy:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gp < gn {
		f = gn
		g = aG
		goto b
	}
	gq = gp
	goto cz
ax:
	gQ = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	d4 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[4])))
	oP = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, oO, d4, oP)
	a = m.M
	if bO == 0 {
		goto da
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		Z = bO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gR + 1
	Z = bO
aP:
	oT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[5])))
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if gV == 0 {
		goto db
	}
	oV = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, Z, gU)
	a = m.M
	a8 = oV
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	bP = 924
	if a8 == 0 {
		ng = Z
		nh = bP
		goto ap
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	gY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gY + 1
dd:
	gZ = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	d5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[10])))
	oY = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, oX, d5, oY)
	a = m.M
	if bQ == 0 {
		goto de
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g0 {
		aa = bQ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g0 + 1
	aa = bQ
aR:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o3 = m.G28
	if o2 == o3 {
		goto df
	}
	bR = aa
	a9 = 0
	g7 = b + 20
	g8 = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	g9 = 0
	bS = Fn4448(m, bR, g7, g8, g9)
	a = m.M
	if a9 == g9 {
		goto I
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ha {
		goto I
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hb
	if hb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	hc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hc {
		goto aS
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hd
	if hd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aS:
	if bS == 0 {
		a4 = bP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[11])))
	he = 0
	ab = m.Env.PyObject_VectorcallMethod(m, o5, b+16, int32(-2147483645), he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	if bT == he {
		goto J
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hf {
		goto J
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hg
	if hg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hh {
		goto aT
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hi
	if hi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aT:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hj {
		goto aU
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hk
	if hk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aU:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if ab == d9 {
		f = d9
		g = bP
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hl {
		goto aV
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hm
	if hm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aV:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hn
	ho = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[0])))
	ea = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[4])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, o6, ea, o7)
	a = m.M
	if bU == hn {
		goto dh
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hp {
		ac = bU
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hp + 1
	ac = bU
aW:
	pb = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[5])))
	pc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if ht == 0 {
		goto di
	}
	pd = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, ac, hs)
	a = m.M
	p = pd
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	eb = 926
	if p != 0 {
		goto dk
	}
	ba = 0
	n = b
	q = ac
	r = ba
	al = eb
	W = ab
	X = ba
	s = ba
	t = ba
	u = ba
	v = ba
	goto d
cA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto aX
	}
	ow = m.G17
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gw, ox)
	a = m.M
	if oy != 0 {
		goto dl
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	f = gx
	g = aG
	goto b
aX:
	d0 = Fn4447(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	if d0 == 0 {
		a4 = aG
		goto e
	}
	aH = d0
	goto cC
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cD:
	oC = m.Env.PyObject_GetAttr(m, aH, gy)
	a = m.M
	w = oC
	goto cE
cG:
	d1 = gD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 == 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gF = d1
dn:
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gG
	if gG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto C
dm:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gE {
		goto C
	}
	gF = gE
	goto dn
cH:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gI < gH {
		f = gH
		g = aG
		goto b
	}
	gJ = gI
	goto cI
cJ:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto aY
	}
	oL = m.G17
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, gO, oM)
	a = m.M
	if oN != 0 {
		goto do
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gP
	f = gP
	g = 919
	goto b
aY:
	d3 = Fn4447(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d3
	if d3 != 0 {
		a3 = d3
		goto cL
	}
	f = 0
	g = 919
	goto b
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
da:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dp
	}
	oQ = m.G17
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, gS, oR)
	a = m.M
	if oS == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	gT = Fn4447(m, d4)
	a = m.M
	if gT == 0 {
		goto aH
	}
	Z = gT
	goto aP
db:
	oW = m.Env.PyObject_GetAttr(m, Z, gU)
	a = m.M
	a8 = oW
	goto dc
de:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dq
	}
	oZ = m.G17
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, g1, o0)
	a = m.M
	if o1 == 0 {
		a4 = bP
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	g2 = Fn4447(m, d5)
	a = m.M
	if g2 == 0 {
		a4 = bP
		goto e
	}
	aa = g2
	goto aR
df:
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
dr:
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < g4 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = g4 + 1
ds:
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aZ:
	bR = d6
	a9 = d7
	g7 = b + 16
	g8 = 2
	goto dg
dh:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto dt
	}
	o8 = m.G17
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, hq, o9)
	a = m.M
	if pa == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	hr = Fn4447(m, ea)
	a = m.M
	if hr == 0 {
		goto aI
	}
	ac = hr
	goto aW
di:
	pe = m.Env.PyObject_GetAttr(m, ac, hs)
	a = m.M
	p = pe
	goto dj
dk:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hu {
		goto a0
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hv
	if hv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hw {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hw + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	H = m.Env.PyObject_VectorcallMethod(m, pg, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	if hx < 1073741824 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
K:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ed
	if H == ed {
		a1 = ed
		a2 = eb
		goto f
	}
	ph = m.G23
	if H == ph {
		goto a1
	}
	pi = m.G24
	if H == pi {
		goto a1
	}
	pj = m.G5
	if H != pj {
		goto dw
	}
a1:
	pk = m.G23
	hD = base.B2i32(H == pk)
dx:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cN
	if hD == cN {
		h = ab
		goto at
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[13])))
	ad = Fn4427(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	cO = 927
	if ad == hG {
		a1 = cN
		a2 = cO
		goto f
	}
	pn = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[14])))
	po = m.G5
	if ee == po {
		goto dy
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(hH)+84))
	pq = m.G11
	if hH == pq {
		goto a3
	}
	if pp&268435456 == 0 {
		goto a3
	}
dy:
	pr = m.Env.PyNumber_Remainder(m, ee, ab)
	a = m.M
	bb = pr
dz:
	if bb == 0 {
		a1 = cN
		a2 = cO
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	pu = m.G28
	if pt == pu {
		goto dA
	}
	hM = b + 20
	bV = ad
	ef = 0
	hN = -2147483647
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	hO = 0
	bc = Fn4448(m, bV, hM, hN, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	Fn4405(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hP {
		goto a4
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hQ
	if hQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	hR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hR {
		goto a5
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hS
	if hS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a5:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eg
	if bc == eg {
		a1 = eg
		a2 = cO
		goto f
	}
	cR = 0
	Fn4477(m, bc, cR, cR, cR)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto a6
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a1 = cR
	a2 = cO
	goto f
dv:
	ec = hx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ec
	if ec == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hz = ec
dD:
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hA
	if hA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto K
dC:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hy {
		goto K
	}
	hz = hy
	goto dD
dw:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if hC < hB {
		a1 = hB
		a2 = eb
		goto f
	}
	hD = hC
	goto dx
a3:
	ps = m.Env.PyUnicode_Format(m, ee, ab)
	a = m.M
	bb = ps
	goto dz
dA:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hI {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hI + 1
dE:
	hJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hJ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto a7
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	hM = b + 16
	bV = cQ
	ef = cP
	hN = 2
	goto dB
cY:
	hW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hW {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hW + 1
dG:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hX {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hX + 1
dH:
	px = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	I = ej
	J = px
	goto cZ
L:
	mM = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = aJ
	if dH == 0 {
		goto M
	}
	mN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mN {
		goto M
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mO
	if mO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	mP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mP {
		goto N
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mQ
	if mQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if J == 0 {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	mR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mR {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mS
	if mS != 0 {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = b
	q = bw
	r = bx
	al = by
	W = h
	X = bz
	s = bA
	t = bB
	u = bC
	v = bD
	goto d
h:
	bw = bp
	bx = bq
	by = br
	bz = 0
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	goto L
a8:
	mL = 0
	bp = mL
	bq = mG
	br = mH
	bs = mL
	bt = mI
	bu = mJ
	bv = mK
	goto h
c:
	mG = i
	mH = j
	mI = k
	mJ = l
	mK = 0
	goto a8
a:
	mF = 0
	i = c
	j = d
	k = mF
	l = mF
	goto c
a9:
	mE = 0
	i = ao
	j = 931
	k = mE
	l = mE
	goto c
ba:
	mD = 0
	bp = mD
	bq = my
	br = mz
	bs = mA
	bt = mB
	bu = mC
	bv = mD
	goto h
O:
	mx = 0
	my = ff
	mz = fg
	mA = fh
	mB = mx
	mC = mx
	goto ba
bb:
	mw = 0
	mG = b1
	mH = mv
	mI = mw
	mJ = mw
	mK = e
	goto a8
bc:
	fe = 0
	bw = fe
	bx = mr
	by = ms
	bz = aN
	bA = fe
	bB = mt
	bC = mu
	bD = fe
	goto L
m:
	mq = 0
	mr = dF
	ms = dG
	mt = mq
	mu = mq
	goto bc
bd:
	ff = bf
	fg = 938
	fh = P
	goto O
be:
	mp = 0
	bp = mp
	bq = bf
	br = mn
	bs = P
	bt = mo
	bu = mp
	bv = at
	goto h
bf:
	mn = 938
	mo = 0
	goto be
n:
	fd = 0
	i = fd
	j = dE
	k = fd
	l = fd
	goto c
P:
	i = ai
	j = fb
	k = 0
	l = fc
	goto c
Q:
	mm = 0
	i = mm
	j = fa
	k = mm
	l = eQ
	goto c
i:
	dD = 0
	bp = bm
	bq = dD
	br = bn
	bs = dD
	bt = bo
	bu = dD
	bv = dD
	goto h
bg:
	ml = 0
	i = ml
	j = mk
	k = eZ
	l = ml
	goto c
j:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cV == 0 {
		goto R
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iv {
		goto R
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iw
	if iw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
R:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	cW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cW == ao {
		goto S
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ix {
		goto S
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iy
	if iy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
S:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	pJ = m.G55
	cX = 929
	if iA == iz {
		c = ao
		d = cX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if aL == ap {
		goto T
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(pK)+84))
	if iB&67108864 == 0 {
		goto dI
	}
	pL = Fn4445(m, aL, ap)
	a = m.M
	eq = pL
bh:
	if eq == 0 {
		c = ao
		d = cX
		goto a
	}
T:
	cY = m.G1
	Fn4423(m, cY+47647, 929, cY+2220)
	a = m.M
	Fn4424(m, bW, b+44, b+40, b+36)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[4])))
	pU = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pT, er, pU)
	a = m.M
	if b0 == 0 {
		goto dJ
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iG {
		ae = b0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iG + 1
	ae = b0
bi:
	pY = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[5])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(pZ)+72))
	if iK == 0 {
		goto dK
	}
	p0 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, ae, iJ)
	a = m.M
	z = p0
dL:
	es = 931
	if z == 0 {
		ff = ao
		fg = es
		fh = ae
		goto O
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iL {
		goto bj
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iM
	if iM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bj:
	iN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iN {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iN + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	b1 = 0
	L = m.Env.PyObject_VectorcallMethod(m, p3, b+16, int32(-2147483646), b1)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto U
	}
	et = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = et
	if et != 0 {
		iQ = et
		goto dN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iP {
		goto U
	}
	iQ = iP
dN:
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iR
	if iR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if L == 0 {
		c = b1
		d = es
		goto a
	}
	p4 = m.G23
	if L == p4 {
		goto bk
	}
	p5 = m.G24
	if L == p5 {
		goto bk
	}
	p6 = m.G5
	if L != p6 {
		goto dO
	}
bk:
	p7 = m.G23
	iU = base.B2i32(L == p7)
dP:
	iV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iV {
		goto bl
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iW
	if iW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[4])))
	e = Fn4427(m, p9)
	a = m.M
	if iU == 0 {
		goto dQ
	}
	eu = 932
	if e == 0 {
		c = b1
		d = eu
		goto a
	}
	qa = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[15])))
	qb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if iY == 0 {
		goto dR
	}
	qc = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, e, iX)
	a = m.M
	af = qc
dS:
	if af == 0 {
		mv = eu
		goto bb
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bm:
	qe = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qf = m.G28
	if qe == qf {
		goto dT
	}
	aM = af
	b4 = 0
	cZ = -2147483647
	c0 = x
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	aN = Fn4448(m, aM, c0, cZ, 0)
	a = m.M
	Fn4405(m, b4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bn:
	c1 = 0
	if aN == c1 {
		c = c1
		d = eu
		goto a
	}
	ex = 933
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[4])))
	aq = Fn4427(m, qh)
	a = m.M
	if aq == 0 {
		dF = c1
		dG = ex
		goto m
	}
	qi = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[16])))
	qj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if i8 == 0 {
		goto dU
	}
	qk = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aq, i7)
	a = m.M
	ag = qk
dV:
	if ag != 0 {
		goto dW
	}
	mr = c1
	ms = ex
	mt = 0
	mu = aq
	goto bc
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < it {
		goto j
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iu
	if iu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto j
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto j
c0:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto dX
	}
	pA = m.G17
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_GivenExceptionMatches(m, h1, pB)
	a = m.M
	if pC == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	h2 = Fn4447(m, ek)
	a = m.M
	if h2 == 0 {
		goto bo
	}
	y = h2
	goto aJ
c1:
	pG = m.Env.PyObject_GetAttr(m, y, h3)
	a = m.M
	K = pG
	goto c2
c4:
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h7 + 1
dY:
	h8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = h8 + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	el = 3
	em = b + 16
	h9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h9 {
		an = bd
		aK = be
		cS = em
		cT = el
		goto E
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ia
	if ia != 0 {
		an = bd
		aK = be
		cS = em
		cT = el
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	an = bd
	aK = be
	cS = em
	cT = el
	goto E
c5:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cU == 0 {
		goto W
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ir {
		goto W
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = is
	if is != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto j
dI:
	pM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+84))
	if -1 < pN {
		goto o
	}
	if -1 < iB {
		goto o
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if pO&1073741824 == 0 {
		goto o
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if pP&64 == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)+172))
	if en == 0 {
		goto d0
	}
	iC = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if iC < 1 {
		c = ao
		d = cX
		goto a
	}
	eo = en + 16
	iD = iC
d1:
	pQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if pQ == ap {
		goto T
	}
	iE = iD + -1
	if iE == 0 {
		c = ao
		d = cX
		goto a
	}
	eo = eo + 4
	iD = iE
	goto d1
o:
	pS = m.Env.PyErr_GivenExceptionMatches(m, aL, ap)
	a = m.M
	eq = pS
	goto bh
d0:
	ep = aL
d2:
	if ep == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if iF != ap {
		ep = iF
		goto d2
	}
	goto T
d3:
	pR = m.G20
	eq = base.B2i32(ap == pR)
	goto bh
dJ:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto d4
	}
	pV = m.G17
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_GivenExceptionMatches(m, iH, pW)
	a = m.M
	if pX == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iI = Fn4447(m, er)
	a = m.M
	if iI == 0 {
		goto a9
	}
	ae = iI
	goto bi
dK:
	p1 = m.Env.PyObject_GetAttr(m, ae, iJ)
	a = m.M
	z = p1
	goto dL
dO:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if iT < iS {
		bm = L
		bn = es
		bo = iS
		goto i
	}
	iU = iT
	goto dP
g:
	so = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn4405(m, so)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e9
	sp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4405(m, sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e9
	sq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4405(m, sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e9
	Fn4425(m, bW, I, aJ, J)
	a = m.M
	bl = a0
	goto l
X:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	a0 = e8
	goto g
dQ:
	da = 935
	if e == 0 {
		c = b1
		d = da
		goto a
	}
	qw = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[5])))
	qx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if jw == 0 {
		goto d5
	}
	qy = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, e, jv)
	a = m.M
	A = qy
d6:
	if A == 0 {
		mv = da
		goto bb
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jx {
		goto bp
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jy
	if jy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bp:
	jz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jz + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	eD = 0
	N = m.Env.PyObject_VectorcallMethod(m, qB, b+16, int32(-2147483646), eD)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto Y
	}
	eE = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	if eE != 0 {
		jC = eE
		goto d8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jB {
		goto Y
	}
	jC = jB
d8:
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jD
	if jD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if N == 0 {
		c = eD
		d = da
		goto a
	}
	qC = m.G23
	if N == qC {
		goto bq
	}
	qD = m.G24
	if N == qD {
		goto bq
	}
	qE = m.G5
	if N != qE {
		goto d9
	}
bq:
	qF = m.G23
	jG = base.B2i32(N == qF)
ea:
	jH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
br:
	if jG == 0 {
		goto eb
	}
	eF = 936
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[17])))
	as = Fn4427(m, qH)
	a = m.M
	if as == 0 {
		c = eD
		d = eF
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qJ = m.G28
	if qI == qJ {
		goto ec
	}
	aQ = as
	cd = 0
	db = -2147483646
	dc = x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	O = Fn4448(m, aQ, dc, db, 0)
	a = m.M
	Fn4405(m, cd)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bs
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bs:
	bf = 0
	if O == bf {
		c = bf
		d = eF
		goto a
	}
	qK = m.G23
	if O == qK {
		goto bt
	}
	qL = m.G24
	if O == qL {
		goto bt
	}
	qM = m.G5
	if O != qM {
		goto ed
	}
bt:
	qN = m.G23
	jR = base.B2i32(O == qN)
ee:
	jS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jS {
		goto bu
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jT
	if jT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bu:
	if jR == 0 {
		goto ef
	}
	bg = 937
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[13])))
	P = Fn4427(m, qP)
	a = m.M
	if P == 0 {
		c = bf
		d = bg
		goto a
	}
	qQ = m.G1
	dd = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dd == 0 {
		goto bd
	}
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[18])))
	qS = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	qT = m.G11
	if qS == qT {
		at = dd
		goto eg
	}
	jU = Fn4657(m, dd, qR)
	a = m.M
	if jU == 0 {
		goto bd
	}
	at = jU
eg:
	qU = m.G1
	de = m.Env.PyObject_Str(m, l1)
	a = m.M
	if de == 0 {
		goto bf
	}
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[18])))
	qW = *(*int32)(unsafe.Add(a, uint32(de)+4))
	qX = m.G11
	if qW == qX {
		au = de
		goto eh
	}
	jV = Fn4657(m, de, qV)
	a = m.M
	if jV == 0 {
		goto bf
	}
	au = jV
eh:
	eI = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	jW = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	q1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	q2 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jY = 25
	jZ = 31
	j0 = 2
	j1 = 7
	ce = Fn4658(m, b+16, 5, q1+q2+42, jX<<(uint(jY)%32)>>(uint(jZ)%32)+int32(uint32(jX)>>(uint(j0)%32))&j1|(jW<<(uint(jY)%32)>>(uint(jZ)%32)+int32(uint32(jW)>>(uint(j0)%32))&j1))
	a = m.M
	if ce == 0 {
		mn = bg
		mo = au
		goto be
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < j2 {
		goto bv
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j3
	if j3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bv:
	j4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j4 {
		goto bw
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j5
	if j5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bw:
	q3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	q4 = m.G28
	if q3 == q4 {
		goto ei
	}
	aR = P
	ch = 0
	df = -2147483647
	dg = b + 12
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	ci = Fn4448(m, aR, dg, df, 0)
	a = m.M
	Fn4405(m, ch)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ka {
		goto bx
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kb
	if kb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bx:
	kc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kc {
		goto by
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kd
	if kd != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
by:
	if ci == 0 {
		dE = bg
		goto n
	}
	bh = 0
	Fn4477(m, ci, bh, bh, bh)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ke {
		c = bh
		d = bg
		goto a
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kf
	if kf != 0 {
		c = bh
		d = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	kg = 0
	i = bh
	j = bg
	k = kg
	l = kg
	goto c
dR:
	qd = m.Env.PyObject_GetAttr(m, e, iX)
	a = m.M
	af = qd
	goto dS
dT:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i1 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1 + 1
ej:
	i2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = i2 + 1
ek:
	ev = 2
	ew = b + 16
	i3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i3 {
		aM = b2
		b4 = b3
		cZ = ev
		c0 = ew
		goto V
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i4
	if i4 != 0 {
		aM = b2
		b4 = b3
		cZ = ev
		c0 = ew
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aM = b2
	b4 = b3
	cZ = ev
	c0 = ew
	goto V
dU:
	ql = m.Env.PyObject_GetAttr(m, aq, i7)
	a = m.M
	ag = ql
	goto dV
dW:
	i9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i9 {
		goto bz
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ja
	if ja != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bz:
	qm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qn = m.G28
	if qm == qn {
		goto el
	}
	aO = ag
	b7 = 0
	c2 = -2147483646
	c3 = x
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	c4 = Fn4448(m, aO, c3, c2, 0)
	a = m.M
	Fn4405(m, b7)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jf {
		goto bA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jg
	if jg != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bA:
	c5 = 0
	if c4 == c5 {
		dF = c5
		dG = ex
		goto m
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jh {
		goto bB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ji
	if ji != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bB:
	eA = 934
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[4])))
	ar = Fn4427(m, qp)
	a = m.M
	if ar == 0 {
		dF = c5
		dG = eA
		goto m
	}
	qq = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[22])))
	qr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if jk == 0 {
		goto em
	}
	qs = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, ar, jj)
	a = m.M
	ah = qs
en:
	if ah != 0 {
		goto eo
	}
	c6 = 0
	bw = c6
	bx = c5
	by = eA
	bz = aN
	bA = ar
	bB = c6
	bC = c6
	bD = c6
	goto L
el:
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jb {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb + 1
ep:
	jc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jc {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jc + 1
eq:
	ey = 3
	ez = b + 16
	jd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jd {
		aO = b5
		b7 = b6
		c2 = ey
		c3 = ez
		goto ab
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = je
	if je != 0 {
		aO = b5
		b7 = b6
		c2 = ey
		c3 = ez
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aO = b5
	b7 = b6
	c2 = ey
	c3 = ez
	goto ab
em:
	qt = m.Env.PyObject_GetAttr(m, ar, jj)
	a = m.M
	ah = qt
	goto en
eo:
	jl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jl {
		goto bC
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jm
	if jm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bC:
	qu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qv = m.G28
	if qu == qv {
		goto er
	}
	aP = ah
	ca = 0
	c7 = -2147483647
	c8 = x
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	c9 = Fn4448(m, aP, c8, c7, 0)
	a = m.M
	Fn4405(m, ca)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jr {
		goto bD
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = js
	if js != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bD:
	if c9 != 0 {
		goto es
	}
	dF = 0
	dG = eA
	goto m
er:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jn + 1
et:
	jo = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jo {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo + 1
eu:
	eB = 2
	eC = b + 16
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		aP = b8
		ca = b9
		c7 = eB
		c8 = eC
		goto ac
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jq
	if jq != 0 {
		aP = b8
		ca = b9
		c7 = eB
		c8 = eC
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aP = b8
	ca = b9
	c7 = eB
	c8 = eC
	goto ac
es:
	jt = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < jt {
		a0 = aN
		goto g
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ju
	if ju == 0 {
		e7 = c9
		e8 = aN
		goto X
	}
	a0 = aN
	goto g
d5:
	qz = m.Env.PyObject_GetAttr(m, e, jv)
	a = m.M
	A = qz
	goto d6
d9:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if jF < jE {
		bm = N
		bn = da
		bo = jE
		goto i
	}
	jG = jF
	goto ea
ad:
	lO = 945
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[23])))
	aC = Fn4427(m, sf)
	a = m.M
	if aC == 0 {
		fa = lO
		goto Q
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	sh = m.G28
	if sg == sh {
		goto ev
	}
	bk = aC
	lT = -2147483646
	dx = 0
	lU = b + 16 | 4
ew:
	si = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	sj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[24])))
	if aY == 0 {
		l4 = bk
		l5 = dx
		goto ex
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lV {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = lV + 1
ey:
	dy = m.Env.PyObject_Vectorcall(m, bk, lU, lT, aY)
	a = m.M
	Fn4405(m, dx)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lW {
		goto bE
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lX
	if lX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bE:
	lY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lY {
		goto bF
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lZ
	if lZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	if dy != 0 {
		goto ez
	}
	l3 = 0
	l4 = l3
	l5 = l3
ex:
	dz = 0
	bp = l4
	bq = dz
	br = lO
	bs = l5
	bt = dz
	bu = dz
	bv = dz
	goto h
bG:
	rZ = m.G1
	du = 944
	dv = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dv == 0 {
		c = ai
		d = du
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[18])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	r2 = m.G11
	if r1 == r2 {
		U = dv
		goto eA
	}
	lx = Fn4657(m, dv, r0)
	a = m.M
	if lx == 0 {
		c = ai
		d = du
		goto a
	}
	U = lx
eA:
	r3 = m.G1
	dw = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dw == 0 {
		fb = du
		fc = U
		goto P
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[18])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	r6 = m.G11
	if r5 == r6 {
		aB = dw
		goto eB
	}
	ly = Fn4657(m, dw, r4)
	a = m.M
	if ly == 0 {
		fb = du
		fc = U
		goto P
	}
	aB = ly
eB:
	e1 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	lz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	cy = 942
	sa = *(*int32)(unsafe.Add(a, uint32(U)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	lB = 25
	lC = 31
	lD = 2
	lE = 7
	cz = Fn4658(m, b+16, 5, sa+sb+71, lA<<(uint(lB)%32)>>(uint(lC)%32)+int32(uint32(lA)>>(uint(lD)%32))&lE|(lz<<(uint(lB)%32)>>(uint(lC)%32)+int32(uint32(lz)>>(uint(lD)%32))&lE))
	a = m.M
	if cz == 0 {
		i = ai
		j = cy
		k = aB
		l = U
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto bH
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bH:
	lH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lH {
		goto bI
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lI
	if lI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bI:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	sc = m.G67
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	cA = Fn4448(m, sd, b+12, -2147483647, e2)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lJ {
		goto bJ
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lK
	if lK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bJ:
	if cA == 0 {
		c = e2
		d = cy
		goto a
	}
	bj = 0
	Fn4477(m, cA, bj, bj, bj)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lL {
		c = bj
		d = cy
		goto a
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lM
	if lM != 0 {
		c = bj
		d = cy
		goto a
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	lN = 0
	i = bj
	j = cy
	k = lN
	l = lN
	goto c
bK:
	k8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < k8 {
		goto bL
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k9
	if k9 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bL:
	if k7 != 0 {
		goto ad
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[4])))
	az = Fn4427(m, rG)
	a = m.M
	if az == 0 {
		fa = R
		goto Q
	}
	rH = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[27])))
	rI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if lb == 0 {
		goto eC
	}
	rJ = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, az, la)
	a = m.M
	ak = rJ
eD:
	if ak != 0 {
		goto eE
	}
	i = 0
	j = R
	k = az
	l = eQ
	goto c
eb:
	kK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kK {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kK + 1
eF:
	rv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	rw = m.G28
	if rv == rw {
		goto eG
	}
	dl = -2147483646
	aU = l2
	cr = 0
	dm = x
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	dn = Fn4448(m, aU, dm, dl, 0)
	a = m.M
	Fn4405(m, cr)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kQ
	if kQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	eT = 0
	if dn != 0 {
		goto eH
	}
	kR = 0
	i = eT
	j = 949
	k = kR
	l = kR
	goto c
ec:
	cb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jJ {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jJ + 1
eI:
	jK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jK {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jK + 1
eJ:
	eG = 3
	eH = b + 16
	jL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jL {
		aQ = cb
		cd = cc
		db = eG
		dc = eH
		goto Z
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jM
	if jM != 0 {
		aQ = cb
		cd = cc
		db = eG
		dc = eH
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aQ = cb
	cd = cc
	db = eG
	dc = eH
	goto Z
ed:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if jQ < jP {
		bm = O
		bn = eF
		bo = jP
		goto i
	}
	jR = jQ
	goto ee
ef:
	eL = 939
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[28])))
	av = Fn4427(m, q6)
	a = m.M
	if av == 0 {
		c = bf
		d = eL
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q8 = m.G28
	if q7 == q8 {
		goto eK
	}
	aS = av
	cl = 0
	dh = -2147483647
	di = x
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cl
	Q = Fn4448(m, aS, di, dh, 0)
	a = m.M
	Fn4405(m, cl)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kl {
		goto bN
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = km
	if km != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bN:
	ai = 0
	if Q == ai {
		c = ai
		d = eL
		goto a
	}
	q9 = m.G23
	if Q == q9 {
		goto bO
	}
	ra = m.G24
	if Q == ra {
		goto bO
	}
	rb = m.G5
	if Q != rb {
		goto eL
	}
bO:
	rc = m.G23
	kp = base.B2i32(Q == rc)
eM:
	kq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kq {
		goto bP
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kr
	if kr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bP:
	if kp != 0 {
		goto bG
	}
	R = 940
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[4])))
	aw = Fn4427(m, re)
	a = m.M
	if aw == 0 {
		c = ai
		d = R
		goto a
	}
	rf = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[29])))
	rg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(rg)+72))
	if kt == 0 {
		goto eN
	}
	rh = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aw, ks)
	a = m.M
	B = rh
eO:
	if B == 0 {
		ff = ai
		fg = R
		fh = aw
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ku {
		goto bQ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kv
	if kv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bQ:
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[4])))
	ax = Fn4427(m, rk)
	a = m.M
	if ax == 0 {
		fb = R
		fc = B
		goto P
	}
	rl = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[30])))
	rm = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if kx == 0 {
		goto eP
	}
	rn = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, ax, kw)
	a = m.M
	bi = rn
eQ:
	if bi != 0 {
		goto eR
	}
	my = ai
	mz = R
	mA = ax
	mB = 0
	mC = B
	goto ba
ei:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j6 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = j6 + 1
eS:
	j7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j7 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j7 + 1
eT:
	eJ = 2
	eK = b + 8
	j8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j8 {
		aR = cf
		ch = cg
		df = eJ
		dg = eK
		goto aa
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j9
	if j9 != 0 {
		aR = cf
		ch = cg
		df = eJ
		dg = eK
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aR = cf
	ch = cg
	df = eJ
	dg = eK
	goto aa
eK:
	cj = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kh {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kh + 1
eU:
	ki = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ki {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ki + 1
eV:
	eM = 2
	eN = b + 16
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kj {
		aS = cj
		cl = ck
		dh = eM
		di = eN
		goto af
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kk
	if kk != 0 {
		aS = cj
		cl = ck
		dh = eM
		di = eN
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aS = cj
	cl = ck
	dh = eM
	di = eN
	goto af
eL:
	kn = 0
	ko = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if ko < kn {
		bm = Q
		bn = eL
		bo = kn
		goto i
	}
	kp = ko
	goto eM
eN:
	ri = m.Env.PyObject_GetAttr(m, aw, ks)
	a = m.M
	B = ri
	goto eO
eP:
	ro = m.Env.PyObject_GetAttr(m, ax, kw)
	a = m.M
	bi = ro
	goto eQ
eR:
	ky = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ky {
		goto bR
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kz
	if kz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bR:
	rp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rq = m.G28
	if rp == rq {
		goto eW
	}
	dj = -2147483646
	aT = B
	co = 0
	dk = x
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	S = Fn4448(m, aT, dk, dj, 0)
	a = m.M
	Fn4405(m, co)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kE {
		goto bS
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kF
	if kF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bS:
	kG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kG {
		goto bT
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kH
	if kH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bT:
	eQ = 0
	if S == eQ {
		fa = R
		goto Q
	}
	rr = m.G23
	if S == rr {
		goto bU
	}
	rs = m.G24
	if S == rs {
		goto bU
	}
	rt = m.G5
	if S != rt {
		goto eX
	}
bU:
	ru = m.G23
	k7 = base.B2i32(S == ru)
	goto bK
eW:
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kA {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = kA + 1
eY:
	kB = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kB {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = kB + 1
eZ:
	eO = 3
	eP = b + 16
	kC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kC {
		dj = eO
		aT = cm
		co = cn
		dk = eP
		goto ag
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kD
	if kD != 0 {
		dj = eO
		aT = cm
		co = cn
		dk = eP
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dj = eO
	aT = cm
	co = cn
	dk = eP
	goto ag
eX:
	kI = 0
	kJ = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if kI <= kJ {
		k7 = kJ
		goto bK
	}
	bm = S
	bn = R
	bo = kI
	goto i
eG:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kL + 1
e0:
	kM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kM {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = kM + 1
e1:
	eR = 3
	eS = b + 16
	kN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kN {
		dl = eR
		aU = cp
		cr = cq
		dm = eS
		goto ae
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kO
	if kO != 0 {
		dl = eR
		aU = cp
		cr = cq
		dm = eS
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	dl = eR
	aU = cp
	cr = cq
	dm = eS
	goto ae
eH:
	kS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kS {
		goto bV
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kT
	if kT != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bV:
	eU = 950
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[4])))
	ay = Fn4427(m, ry)
	a = m.M
	if ay == 0 {
		c = eT
		d = eU
		goto a
	}
	rz = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[22])))
	rA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if kV == 0 {
		goto e2
	}
	rB = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, ay, kU)
	a = m.M
	aj = rB
e3:
	if aj != 0 {
		goto e4
	}
	i = eT
	j = eU
	k = ay
	l = 0
	goto c
e2:
	rC = m.Env.PyObject_GetAttr(m, ay, kU)
	a = m.M
	aj = rC
	goto e3
e4:
	kW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bW:
	rD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rE = m.G28
	if rD == rE {
		goto e5
	}
	aV = aj
	cu = 0
	do = -2147483647
	dp = x
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	dq = Fn4448(m, aV, dp, do, 0)
	a = m.M
	Fn4405(m, cu)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k2 {
		goto bX
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k3
	if k3 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bX:
	if dq == 0 {
		dE = eU
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if k4 <= 1073741823 {
		goto e6
	}
	a0 = 0
	goto g
e5:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kY {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kY + 1
e7:
	kZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kZ {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kZ + 1
e8:
	eV = 2
	eW = b + 16
	k0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < k0 {
		aV = cs
		cu = ct
		do = eV
		dp = eW
		goto ah
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = k1
	if k1 != 0 {
		aV = cs
		cu = ct
		do = eV
		dp = eW
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aV = cs
	cu = ct
	do = eV
	dp = eW
	goto ah
e6:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = k5
	k6 = 0
	if k5 != 0 {
		a0 = k6
		goto g
	}
	e7 = dq
	e8 = k6
	goto X
eC:
	rK = m.Env.PyObject_GetAttr(m, az, la)
	a = m.M
	ak = rK
	goto eD
eE:
	lc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lc {
		goto bY
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ld
	if ld != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bY:
	rL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rM = m.G28
	if rL == rM {
		goto e9
	}
	aW = ak
	cx = 0
	dr = -2147483647
	ds = x
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	T = Fn4448(m, aW, ds, dr, 0)
	a = m.M
	Fn4405(m, cx)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < li {
		goto bZ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lj
	if lj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bZ:
	eZ = 0
	if T == eZ {
		mk = R
		goto bg
	}
	rN = m.G23
	if T == rN {
		goto b0
	}
	rO = m.G24
	if T == rO {
		goto b0
	}
	rP = m.G5
	if T != rP {
		goto fa
	}
b0:
	rQ = m.G23
	lm = base.B2i32(T == rQ)
fb:
	ln = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ln {
		goto b1
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lo
	if lo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b1:
	if lm == 0 {
		goto ad
	}
	e0 = 941
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[1])))
	aA = Fn4427(m, rS)
	a = m.M
	if aA == 0 {
		mk = e0
		goto bg
	}
	rT = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[31])))
	rU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if lq == 0 {
		goto fc
	}
	rV = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, aA, lp)
	a = m.M
	aX = rV
fd:
	if aX == 0 {
		bm = aA
		bn = e0
		bo = eZ
		goto i
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lr {
		goto b2
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ls
	if ls != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b2:
	lt = 0
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[32])))
	lu = Fn4429(m, aX, rY)
	a = m.M
	if lt <= lu {
		goto fe
	}
	i = aX
	j = e0
	k = lt
	l = 0
	goto c
e9:
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	le = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < le {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = le + 1
ff:
	lf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lf {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lf + 1
fg:
	eX = 2
	eY = b + 16
	lg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lg {
		aW = cv
		cx = cw
		dr = eX
		ds = eY
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lh
	if lh != 0 {
		aW = cv
		cx = cw
		dr = eX
		ds = eY
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aW = cv
	cx = cw
	dr = eX
	ds = eY
	goto ai
fa:
	lk = 0
	ll = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if lk <= ll {
		lm = ll
		goto fb
	}
	dt = 0
	bp = T
	bq = dt
	br = R
	bs = dt
	bt = dt
	bu = dt
	bv = lk
	goto h
fc:
	rW = m.Env.PyObject_GetAttr(m, aA, lp)
	a = m.M
	aX = rW
	goto fd
fe:
	lv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lv {
		goto b3
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lw
	if lw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b3:
	if lu == 0 {
		goto ad
	}
	goto bG
ev:
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lP {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = lP + 1
fh:
	lQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lQ {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = lQ + 1
fi:
	lR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lR {
		goto b4
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lS
	if lS != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b4:
	bk = e3
	lT = 3
	dx = e4
	lU = b + 16
	goto ew
ez:
	l6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < l6 {
		goto b5
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = l7
	if l7 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
b5:
	l8 = 947
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[33])))
	aD = Fn4427(m, sl)
	a = m.M
	if aD == 0 {
		dE = l8
		goto n
	}
	sm = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	sn = m.G28
	if sm == sn {
		goto fj
	}
	aZ = aD
	cD = 0
	dA = -2147483647
	dB = x
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	dC = Fn4448(m, aZ, dB, dA, 0)
	a = m.M
	Fn4405(m, cD)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < md {
		goto b6
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = me
	if me != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b6:
	if dC == 0 {
		dE = l8
		goto n
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if mf <= 1073741823 {
		goto fk
	}
	a0 = 0
	goto g
fj:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < l9 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = l9 + 1
fl:
	ma = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ma {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ma + 1
fm:
	e5 = 2
	e6 = b + 16
	mb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mb {
		aZ = cB
		cD = cC
		dA = e5
		dB = e6
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mc
	if mc != 0 {
		aZ = cB
		cD = cC
		dA = e5
		dB = e6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aZ = cB
	cD = cC
	dA = e5
	dB = e6
	goto aj
fk:
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = mg
	mh = 0
	if mg != 0 {
		a0 = mh
		goto g
	}
	e7 = dC
	e8 = mh
	goto X
c6:
	mj = mi + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = mj
	dM = b
	dN = h
	fm = mj
	fn = h
	dO = bl
	goto cg
cM:
	su = m.Env.PyObject_GetAttr(m, a3, mT)
	a = m.M
	V = su
	goto cN
cO:
	dI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mY {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = mY + 1
fn:
	mZ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mZ {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = mZ + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dI
	m0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < m0 {
		goto b7
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = m1
	if m1 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	bF = fi
	cE = dI
	m2 = b + 16
	m3 = 3
	goto cP
}
func Fn5677(m *base.Module, l0 int32) int32 {
	a := m.M
	var k0, b, k1, dR, k2, k3, k4, dS, dT, cl, cE, dU, dV, dW, dX, dY int32
	var dZ, cF, k5, k6, k7, k8, cG, cH, d0, k9, d1, cI, la, d2, lb, d3 int32
	var d4, d5, d6, d7, d8, d9, cJ, U, bk, ea, eb, cK, lc, ld, aU, cm int32
	var aH, le, lf, ec, ed, lg, ee, ef, cL, bl, lh, li, cM, cn, cN, cO int32
	var co, cp, cP, cQ, cq, cR, lj, lk, eg, eh, cr, ll, cs, ei, ej, lm int32
	var ek, el, cS, ct, em, ln, en, eo, cT, cU, ep, eq, er, es, et, cV int32
	var cW, eu, lo, lp, lq, ev, lr, ew, cX, ls, ex, ey, lt, bm, bn, ez int32
	var eA, eB, eC, eD, lu, eE, lv, lw, lx, ly, eF, bo, eG, eH, eI, eJ int32
	var lz, lA, eK, lB, lC, lD, lE, cY, lF, lG, lH, lI, cZ, lJ, lK, eL int32
	var lL, lM, aj, c0, lN, lO, ai, c1, lP, lQ, aV, eM, lR, lS, lT, eN int32
	var eO, c2, lU, lV, aW, eP, lW, lX, lY, eQ, eR, bp, lZ, l1, l2, l3 int32
	var l4, ak, cu, l5, l6, l7, l8, c3, bq, l9, eS, ma, mb, c4, mc, md int32
	var me, c5, eT, br, mf, mg, cv, c6, mh, eU, eV, cw, c7, c8, c9, mi int32
	var mj, mk, ml, aX, mm, mn, mo, eW, eX, eY, eZ, e0, e1, mp, mq, bs int32
	var mr, ms, aY, e2, e3, cx, e4, mt, mu, mv, e5, e6, mw, mx, aI, e7 int32
	var my, mz, aZ, a0, e8, e9, fa, fb, fc, da, Q, fd, fe, ff, x, fg int32
	var fh, db, az, z, fi, fj, mA, l, fk, mB, mC, fl, fm, al, fn, fo int32
	var mD, mE, mF, mG, mH, mI, fp, mJ, mK, fq, fr, fs, ft, mL, mM, fu int32
	var fv, fw, mN, mO, fx, dc, W, fy, fz, mP, mQ, mR, dd, fA, mS, mT int32
	var mU, bt, mV, mW, mX, mY, am, mZ, bu, m0, m1, m2, fB, m3, m4, fC int32
	var fD, fE, fF, X, fG, fH, fI, m5, m6, m7, de, fJ, m8, m9, na, bv int32
	var nb, nc, nd, ne, an, nf, bw, ng, nh, ni, fK, nj, nk, fL, fM, fN int32
	var fO, nl, nm, aJ, nn, fP, fQ, no, np, nq, fR, fS, fT, fU, fV, fW int32
	var fX, fY, nr, ns, a1, nt, a2, fZ, f0, f1, R, f2, f3, f4, cy, A int32
	var f5, f6, df, F, f7, f8, nu, s, f9, nv, nw, ga, gb, nx, ny, gc int32
	var gd, ge, nz, nA, gf, dg, Y, gg, dh, gh, nB, nC, nD, gi, nE, nF int32
	var nG, bx, nH, nI, nJ, nK, ao, nL, by, nM, nN, nO, gj, nP, nQ, gk int32
	var gl, gm, cz, Z, gn, nR, nS, nT, gp, nU, nV, nW, bz, nX, nY, nZ int32
	var n0, ap, n1, bA, n2, n3, n4, gq, n5, n6, gr, gs, gt, gu, n7, n8 int32
	var aK, n9, gv, gw, oa, ob, oc, gx, gy, gz, gA, gB, gC, gD, gE, od int32
	var oe, a3, of, a4, gF, gG, gH, di, O, gI, gJ, gK, E, gL, gM, J int32
	var gN, gO, og, w, gP, oh, oi, gQ, gR, oj, ok, gS, gT, gU, ol, om int32
	var gV, dj, bB, aa, gW, gX, on, oo, op, dk, gY, oq, or, os, bC, ot int32
	var ou, ov, ow, aq, ox, bD, oy, oz, oA, gZ, oB, oC, g0, g1, g2, g3 int32
	var bE, ab, g4, g5, oD, oE, oF, dl, g6, oG, oH, oI, bF, oJ, oK, oL int32
	var oM, ar, oN, bG, oO, oP, oQ, g7, oR, oS, g8, g9, ha, hb, hc, oT int32
	var oU, aL, oV, hd, he, oW, oX, oY, hf, hg, hh, hi, hj, hk, hl, hm int32
	var oZ, o0, a5, o1, a6, hn, ho, hp, hq, dm, S, hr, hs, ht, B, hu int32
	var hv, hw, G, hx, hy, o2, t, hz, o3, o4, hA, hB, o5, o6, hC, hD int32
	var hE, o7, o8, hF, dn, bH, ac, hG, hH, o9, pa, pb, do, hI, pc, pd int32
	var pe, bI, pf, pg, ph, pi, as, pj, bJ, pk, pl, pm, hJ, pn, po, hK int32
	var hL, hM, hN, bK, ad, hO, hP, pp, pq, pr, dp, hQ, ps, pt, pu, bL int32
	var pv, pw, px, py, at, pz, bM, pA, pB, pC, hR, pD, pE, hS, hT, hU int32
	var hV, pF, pG, aM, hW, pH, hX, hY, pI, pJ, pK, hZ, h0, h1, h2, h3 int32
	var h4, h5, h6, pL, pM, a7, pN, a8, h7, h8, h9, T, ia, ib, ic, cA int32
	var C, id, ie, dq, H, ig, ih, pO, u, ii, pP, pQ, ij, ik, pR, pS int32
	var il, im, in, pT, pU, io, dr, ae, ip, ds, iq, pV, pW, pX, ir, pY int32
	var pZ, p0, bN, p1, p2, p3, p4, au, p5, bO, p6, p7, p8, is, p9, qa int32
	var it, iu, iv, cB, af, iw, qb, qc, qd, ix, qe, qf, qg, bP, qh, qi int32
	var qj, qk, av, ql, bQ, qm, qn, qo, iy, qp, qq, iz, iA, iB, iC, qr int32
	var qs, aN, qt, iD, iE, qu, qv, qw, iF, iG, iH, iI, iJ, iK, iL, iM int32
	var qx, qy, aA, qz, qA, aB, qB, iN, qC, iO, qD, qE, aO, iP, iQ, a9 int32
	var iR, iS, iT, iU, iV, dt, P, iW, iX, iY, D, iZ, i0, I, i1, i2 int32
	var qF, v, i3, qG, qH, i4, i5, qI, qJ, i6, i7, i8, qK, qL, i9, du int32
	var bR, ag, ja, jb, qM, qN, qO, dv, jc, qP, qQ, qR, bS, qS, qT, qU int32
	var qV, aw, qW, bT, qX, qY, qZ, jd, q0, q1, je, jf, jg, jh, bU, ah int32
	var ji, jj, q2, q3, q4, dw, jk, q5, q6, q7, bV, q8, q9, ra, rb, ax int32
	var rc, bW, rd, re, rf, jl, rg, rh, jm, jn, jo, jp, jq, ri, rj, aP int32
	var rk, jr, js, rl, rm, rn, jt, ju, jv, jw, jx, jy, jz, jA, y, jB int32
	var dx, ro, rp, bX, ba, jC, jD, jE, bY, rq, rr, rs, jF, jG, jH, rt int32
	var ru, bZ, bb, jI, jJ, jK, rv, rw, rx, jL, jM, jN, ry, rz, b0, bc int32
	var jO, jP, jQ, rA, rB, rC, jR, jS, jT, rD, rE, b1, bd, jU, jV, jW int32
	var rF, rG, rH, jX, jY, jZ, rI, rJ, b2, be, j0, j1, j2, rK, rL, rM int32
	var j3, j4, j5, j6, rN, rO, rP, j7, j8, V, j9, cC, ka, rQ, rR, rS int32
	var kb, kc, rT, rU, rV, dy, kd, rW, rX, rY, b3, rZ, r0, r1, r2, aC int32
	var r3, b4, ke, kf, r4, r5, r6, kg, kh, bf, ki, kj, r7, r8, r9, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, aD, aE, aF, aG, ku, kv, dz int32
	var dA, kw, kx, dB, dC, dD, ky, b5, b6, b7, b8, kz, dE, dF, dG, dH int32
	var kA, kB, dI, kC, dJ, dK, dL, kD, kE, kF, b9, ca, cb, cc, cd, d int32
	var e, c, f, g, h, kG, kH, n, o, p, q, r, kI, kJ, ce, cf int32
	var cg, ch, bg, bh, bi, bj, kK, kL, ci, cj, ck, K, L, N, kM, kN int32
	var aQ, aR, aS, aT, kO, kP, kQ, sa, sb, sc, dM, dN, kR, kS, kT, kU int32
	var i, j, k, sd, kV, se, sf, dO, kW, cD, sg, kX, kY, sh, si, sj int32
	var sk, ay, sl, sm, kZ, dP, dQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k9, ml, mZ, nf, nn, nL, n1, n9, ox, oN, oV, pj, pz, pH, p5, ql
	_, _, _, _, _ = qt, qW, rc, rk, r3
	k0 = m.G0
	b = k0 - 272
	m.G0 = b
	k1 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[34])))
	if dR == 0 {
		goto bt
	}
	if dR != l0 {
		goto bu
	}
	dP = 0
	dQ = b
E:
	m.G0 = dQ + 272
	return dP
bt:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dS {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dS + 1
bv:
	dT = m.G1
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[34]))) = l0
	cl = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[35]))) = cl
	cE = 0
	if cl != 0 {
		goto bw
	}
	i = b
	j = cE
	k = 1
b:
	sd = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[34])))
	if kV == 0 {
		goto bx
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[35])))
	if j^1|base.B2i32(sf == 0) != 0 {
		cD = kV
		goto by
	}
	dO = m.G1
	Fn5690(m, dO+14144, k, dO+1117)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
	if kW == 0 {
		ay = i
		goto e
	}
	cD = kW
by:
	sg = m.G1
	*(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[34]))) = 0
	kX = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kX {
		ay = i
		goto e
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kY
	if kY != 0 {
		ay = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	ay = i
e:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[34])))
	if sm != 0 {
		goto bz
	}
	kZ = -1
bA:
	dP = kZ
	dQ = ay
	goto E
bu:
	k2 = m.G1
	k3 = m.G6
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetString(m, k4, k2+97793)
	a = m.M
	dP = -1
	dQ = b
	goto E
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dU + 1
bB:
	dV = m.G1
	dW = m.Env.PyImport_AddModuleRef(m, dV+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[36]))) = dW
	if dW == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dX = m.G1
	dY = m.Env.PyImport_AddModuleRef(m, dX+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[37]))) = dY
	if dY == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dZ = 0
	cF = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[34])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[36])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, cF+82552, k6)
	a = m.M
	if !(dZ <= k7) {
		i = b
		j = dZ
		k = 1
		goto b
	}
	k8 = m.G7
	cG = *(*int32)(unsafe.Add(a, uint32(k8)))
	if cG&-65536 == 51314688 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(cG) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(cG)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH + 14149
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH + 45249
	d0 = b + 64
	k9 = m.Env.PyOS_snprintf(m, d0, int32(200), cH+66868, b+32)
	a = m.M
	d1 = 1
	cI = 0
	la = m.Env.PyErr_WarnEx(m, cI, d0, d1)
	a = m.M
	if la < cI {
		i = b
		j = cI
		k = d1
		goto b
	}
bC:
	d2 = 0
	lb = m.G1
	d3 = m.Env.PyTuple_New(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[38]))) = d3
	if d3 == 0 {
		i = b
		j = d2
		k = 1
		goto b
	}
	d4 = 0
	d5 = m.G1
	d6 = m.Env.PyBytes_FromStringAndSize(m, d5+102944, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[39]))) = d6
	if d6 == 0 {
		i = b
		j = d4
		k = 1
		goto b
	}
	d7 = 0
	d8 = m.G1
	d9 = m.Env.PyUnicode_FromStringAndSize(m, d8+102944, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[40]))) = d9
	if d9 == 0 {
		i = b
		j = d7
		k = 1
		goto b
	}
	cJ = 0
	U = m.Env.PyBytes_FromStringAndSize(m, cJ, int32(1428))
	a = m.M
	if U == cJ {
		i = b
		j = cJ
		k = 1
		goto b
	}
	bk = U + 16
	ea = 0
	eb = ea
	cK = ea
bD:
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+426208+cK))))
	aU = eb
	cm = ld | 65280
	aH = cK + 1
bE:
	if cm&1 == 0 {
		goto bF
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+426208+aH))))
	*(*uint8)(unsafe.Add(a, uint32(bk+aU))) = uint8(lf)
	ec = 1
	co = aU + ec
	cp = aH + ec
bG:
	if 1428 <= uint32(co) {
		goto bH
	}
	if cm&512 == 0 {
		eb = co
		cK = cp
		goto bD
	}
	aU = co
	cm = int32(uint32(cm) >> 1)
	aH = cp
	goto bE
bH:
	if cp != 869 {
		goto bI
	}
	cP = 0
	cQ = cP
	cq = cP
	cR = cP
bJ:
	lj = m.G1
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+425808+cq))))
	eg = lk & 127
	eh = 0
	cr = m.Env.PyUnicode_DecodeUTF8(m, bk+cQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	if cr == eh {
		cs = cr
		goto F
	}
	if uint32(cR) < 21 {
		cs = cr
		goto F
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cs = ll
F:
	if cs != 0 {
		goto bK
	}
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	i = b
	j = 0
	k = 1
	goto b
bF:
	ed = aH + 2
	lg = m.G1
	ee = lg + 426208 + aH
	ef = int32(*(*int8)(unsafe.Add(a, uint32(ee))))
	cL = ef & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ee+1))))
	if ef <= -1 {
		goto bL
	}
	cM = ed
	cn = bl
	cN = cL
H:
	cO = cn + 3
	if cO == 0 {
		goto bM
	}
	base.MemoryCopy(m, bk+aU, bk+(aU-(cN+cn))+-3, cO)
bM:
	co = cO + aU
	cp = cM
	goto bG
bL:
	if !(base.I32_extend8_s(bl) < 0) {
		cM = ed
		cn = bl & 31
		cN = bl<<2&384 + cL
		goto H
	}
	lh = m.G1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+426208+aH+2))))
	cM = aH + 3
	cn = li
	cN = bl<<7&16256 + cL
	goto H
I:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	i = b
	j = kT
	k = kU
	goto b
bI:
	sa = m.G1
	sb = m.G6
	sc = *(*int32)(unsafe.Add(a, uint32(sb)))
	m.Env.PyErr_SetString(m, sc, sa+66037)
	a = m.M
	dM = 1
	dN = 0
	kR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kR {
		i = b
		j = dN
		k = dM
		goto b
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kS
	if kS != 0 {
		i = b
		j = dN
		k = dM
		goto b
	}
	kT = dN
	kU = dM
	goto I
bN:
	cS = ek
	ct = -48
bO:
	em = m.G1
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(em+426160+ct+48))))
	en = ln & 127
	eo = m.Env.PyBytes_FromStringAndSize(m, bk+cS, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em+912500+ct+536))) = eo
	if eo != 0 {
		goto bP
	}
	cT = 1
	cU = 0
	ep = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ep {
		i = b
		j = cU
		k = cT
		goto b
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eq
	if eq == 0 {
		kT = cU
		kU = cT
		goto I
	}
	i = b
	j = cU
	k = cT
	goto b
bK:
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(lm+912500+cq+136))) = cs
	ek = cQ + eg
	el = cR + 1
	if el != 88 {
		cQ = ek
		cq = cq + 4
		cR = el
		goto bJ
	}
	goto bN
bQ:
	es = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < es {
		goto J
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = et
	if et != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	cV = 136
bR:
	cW = 1
	eu = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo+912500+cV)))
	lq = m.Env.PyObject_Hash(m, lp)
	a = m.M
	if lq == -1 {
		i = b
		j = eu
		k = cW
		goto b
	}
	ev = cV + 4
	if ev != 536 {
		cV = ev
		goto bR
	}
	lr = m.G1
	ew = m.Env.PyFloat_FromDouble(m, float64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[41]))) = ew
	if ew == 0 {
		i = b
		j = eu
		k = cW
		goto b
	}
	cX = 0
	ls = m.G1
	ex = m.Env.PyLong_FromLong(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[42]))) = ex
	if ex == cX {
		i = b
		j = cX
		k = cW
		goto b
	}
	ey = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if ey == 0 {
		goto j
	}
	lt = m.G1
	bm = m.Env.PyUnicode_FromStringAndSize(m, lt+92420, int32(9))
	a = m.M
	if bm == 0 {
		goto j
	}
	bn = m.Env.PyObject_GetItem(m, ey, bm)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eA
	if eA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	if bn == 0 {
		goto j
	}
	eB = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eC {
		goto L
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eD
	if eD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	if eB == -1 {
		goto j
	}
	lu = m.G1
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[43]))) = eB
bS:
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx != 0 {
		goto f
	}
	ly = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ly
	eF = 1
	bo = m.Env.PyTuple_Pack(m, eF, b+16)
	a = m.M
	if bo == 0 {
		goto bT
	}
	eG = m.G1
	eH = Fn5678(m, 0, eG+755360, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[44]))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eI {
		eK = eH
		goto bU
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eJ
	if eJ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bV:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[44])))
	eK = lA
bU:
	if eK != 0 {
		goto M
	}
bT:
	lB = m.Env.PyErr_Occurred(m)
	a = m.M
	if lB == 0 {
		goto M
	}
	i = b
	j = eF
	k = 1
	goto b
bP:
	er = ct + 4
	if er != 0 {
		cS = cS + en
		ct = er
		goto bO
	}
	goto bQ
j:
	eE = 1
	lv = m.G1
	*(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[43]))) = eE
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw == 0 {
		goto bS
	}
	i = b
	j = eE
	k = 1
	goto b
f:
	kQ = 1
	i = b
	j = kQ
	k = kQ
	goto b
M:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC != 0 {
		goto f
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[45])))
	if lE == 0 {
		goto bW
	}
	cY = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34])))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[46])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[47])))
	lI = m.Env.PyObject_SetAttr(m, lF, lG, lH)
	a = m.M
	if lI < 0 {
		goto f
	}
bW:
	cZ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cZ == 0 {
		goto f
	}
	lJ = m.G1
	lK = m.Env.PyDict_GetItemString(m, cZ, lJ+14149)
	a = m.M
	if lK != 0 {
		goto bX
	}
	eL = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[34])))
	lM = m.Env.PyDict_SetItemString(m, cZ, eL+14149, lL)
	a = m.M
	if lM < 0 {
		goto f
	}
bX:
	aj = m.G1
	c0 = m.G9
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[50]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[51]))) = aj + 912984
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[52]))) = aj + 912932
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[53]))) = aj + 912916
	lN = Fn5679(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn5680(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	ai = 1
	c1 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[54])))
	aV = Fn5681(m, lQ, c1, c1)
	a = m.M
	if aV == 0 {
		i = b
		j = ai
		k = 3
		goto b
	}
	eM = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[35])))
	lS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[54])))
	lT = m.Env.PyDict_SetItem(m, lR, lS, aV)
	a = m.M
	if 0 <= lT {
		goto bY
	}
	aD = 3
	aE = aV
	aF = c1
	aG = 0
g:
	ku = 0
	d = ku
	e = aD
	c = aE
	f = aF
	g = ku
	h = aG
a:
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kG {
		goto N
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kH
	if kH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if d == 0 {
		ce = e
		cf = f
		cg = g
		ch = h
		goto k
	}
	n = d
	o = e
	p = f
	q = g
	r = h
c:
	kI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kI {
		ce = o
		cf = p
		cg = q
		ch = r
		goto k
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kJ
	if kJ != 0 {
		ce = o
		cf = p
		cg = q
		ch = r
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ce = o
	cf = p
	cg = q
	ch = r
k:
	if cg == 0 {
		ci = ce
		cj = cf
		ck = ch
		goto l
	}
	bg = ce
	bh = cf
	bi = cg
	bj = ch
m:
	kK = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kK {
		ci = bg
		cj = bh
		ck = bj
		goto l
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kL
	if kL != 0 {
		ci = bg
		cj = bh
		ck = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	ci = bg
	cj = bh
	ck = bj
l:
	if ck == 0 {
		aQ = b
		aR = ai
		aS = ci
		aT = cj
		goto n
	}
	K = ci
	L = cj
	N = ck
d:
	kM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kM {
		aQ = b
		aR = ai
		aS = K
		aT = L
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kN
	if kN != 0 {
		aQ = b
		aR = ai
		aS = K
		aT = L
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aQ = b
	aR = ai
	aS = K
	aT = L
n:
	if aT == 0 {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kO {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kP
	if kP != 0 {
		i = aQ
		j = aR
		k = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	i = aQ
	j = aR
	k = aS
	goto b
h:
	d = b9
	e = ca
	c = cb
	f = cc
	g = 0
	h = cd
	goto a
O:
	kF = 0
	b9 = kE
	ca = 5
	cb = ak
	cc = kF
	cd = kF
	goto h
o:
	kD = 0
	n = dJ
	o = dK
	p = kD
	q = kD
	r = dL
	goto c
P:
	n = dI
	o = kB
	p = 0
	q = dI
	r = kC
	goto c
p:
	kA = 0
	d = kA
	e = dE
	c = dF
	f = dG
	g = dH
	h = kA
	goto a
i:
	kz = 0
	d = b5
	e = b6
	c = b7
	f = kz
	g = kz
	h = b8
	goto a
q:
	ky = 0
	n = dB
	o = dC
	p = ky
	q = dD
	r = ky
	goto c
Q:
	dB = kw
	dC = kx
	dD = 0
	goto q
R:
	dA = 0
	d = dz
	e = kv
	c = dz
	f = dA
	g = dA
	h = dA
	goto a
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eN {
		goto S
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eO
	if eO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
S:
	c2 = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[55])))
	aW = Fn5681(m, lV, c2, c2)
	a = m.M
	if aW == 0 {
		i = b
		j = ai
		k = 4
		goto b
	}
	eP = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[35])))
	lX = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[55])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, aW)
	a = m.M
	if !(0 <= lY) {
		aD = 4
		aE = aW
		aF = c2
		aG = 0
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eQ {
		goto T
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eR
	if eR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
T:
	bp = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[60])))
	ak = Fn5681(m, l4, b+64, 4)
	a = m.M
	if ak == 0 {
		i = b
		j = ai
		k = 5
		goto b
	}
	cu = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l8
	c3 = 0
bZ:
	bq = *(*int32)(unsafe.Add(a, uint32(b+64+c3)))
	l9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if eS == 0 {
		goto b0
	}
	ma = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, ak, bq)
	a = m.M
	c4 = ma
b1:
	if c4 != 0 {
		aX = c4
		goto U
	}
	mc = m.G4
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_ExceptionMatches(m, md)
	a = m.M
	if me == 0 {
		goto b2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	c5 = 0
	eT = m.Env.PyModule_GetName(m, ak)
	a = m.M
	if eT == c5 {
		goto V
	}
	br = m.Env.PyUnicode_FromString(m, eT)
	a = m.M
	if br == 0 {
		goto V
	}
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[61])))
	cv = m.Env.PyUnicode_Concat(m, br, mg)
	a = m.M
	if cv == 0 {
		eU = br
		goto W
	}
	c6 = m.Env.PyUnicode_Concat(m, cv, bq)
	a = m.M
	if c6 != 0 {
		goto b3
	}
	cw = c5
	c7 = 0
	c8 = br
	c9 = cv
X:
	Fn5676(m, c7)
	a = m.M
	Fn5676(m, c9)
	a = m.M
	Fn5676(m, c8)
	a = m.M
	if cw != 0 {
		aX = cw
		goto U
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	mi = m.G1
	mj = m.G3
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_Format(m, mk, mi+94289, b)
	a = m.M
	kE = 0
	goto O
b4:
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto Y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	e1 = 7
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[59])))
	bs = Fn5682(m, mq)
	a = m.M
	if bs == 0 {
		i = b
		j = ai
		k = e1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	aY = Fn5683(m, bs, b+68, -2147483647)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Z:
	if aY == 0 {
		i = b
		j = ai
		k = e1
		goto b
	}
	cx = 0
	e4 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[35])))
	mu = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[62])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, aY)
	a = m.M
	if cx <= mv {
		goto b5
	}
	aD = 7
	aE = aY
	aF = cx
	aG = 0
	goto g
b0:
	mb = m.Env.PyObject_GetAttr(m, ak, bq)
	a = m.M
	c4 = mb
	goto b1
U:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[35])))
	mo = m.Env.PyDict_SetItem(m, mn, bq, aX)
	a = m.M
	if mo < 0 {
		kE = aX
		goto O
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eW {
		goto aa
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eX
	if eX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	eY = c3 + 4
	if eY != 16 {
		c3 = eY
		goto bZ
	}
	goto b4
W:
	eV = 0
	cw = c5
	c7 = eV
	c8 = eU
	c9 = eV
	goto X
V:
	eU = 0
	goto W
b3:
	mh = m.Env.PyImport_GetModule(m, c6)
	a = m.M
	cw = mh
	c7 = c6
	c8 = br
	c9 = cv
	goto X
b5:
	e5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[58])))
	aI = Fn5682(m, mx)
	a = m.M
	if aI == 0 {
		i = b
		j = ai
		k = 10
		goto b
	}
	e7 = 10
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[62])))
	aZ = Fn5682(m, mz)
	a = m.M
	if aZ == 0 {
		aD = e7
		aE = aI
		aF = cx
		aG = 0
		goto g
	}
	a0 = Fn5684(m, aI, aZ)
	a = m.M
	if a0 == 0 {
		dE = e7
		dF = aI
		dG = cx
		dH = aZ
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e8 {
		goto ac
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e9
	if e9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ac:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto ad
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	fc = 10
	da = 0
	Q = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if Q == da {
		dJ = a0
		dK = fc
		dL = da
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto ae
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ff {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff + 1
b6:
	x = Fn5685(m, Q)
	a = m.M
	if x == 0 {
		kB = fc
		dI = Q
		kC = da
		goto P
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	db = 0
	az = 10
	z = Fn5686(m, x)
	a = m.M
	if z == db {
		dE = az
		dF = x
		dG = db
		dH = Q
		goto p
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[63])))
	mA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[64])))
	l = Fn5687(m, z, x, fj, fj, mA)
	a = m.M
	if l == 0 {
		d = z
		e = az
		c = x
		f = db
		g = Q
		h = 0
		goto a
	}
	if x == Q {
		goto b7
	}
	fk = 0
	mB = m.G1
	mC = m.Env.PyDict_SetItemString(m, l, mB+83084, Q)
	a = m.M
	if mC < fk {
		d = z
		e = az
		c = x
		f = fk
		g = Q
		h = l
		goto a
	}
b7:
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fl {
		goto ag
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fm
	if fm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ag:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		b5 = z
		b6 = az
		b7 = x
		b8 = l
		goto i
	}
	fn = 0
	fo = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[65])))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[66])))
	mF = m.Env.PyDict_SetItem(m, al, mD, mE)
	a = m.M
	if mF < fn {
		d = z
		e = az
		c = x
		f = fn
		g = al
		h = l
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mH = m.G9
	mI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[67])))
	if mG != mH {
		goto b8
	}
	mJ = m.Env.PyDict_SetItem(m, l, fp, al)
	a = m.M
	fq = mJ
b9:
	fr = 0
	if fq < fr {
		d = z
		e = az
		c = x
		f = fr
		g = al
		h = l
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	mL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mM = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[68])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[65])))
	if mL != mM {
		goto ca
	}
	mN = m.Env.PyDict_SetItem(m, l, fw, fv)
	a = m.M
	fx = mN
cb:
	dc = 0
	if dc <= fx {
		goto cc
	}
	d = z
	e = 11
	c = x
	f = dc
	g = 0
	h = l
	goto a
b8:
	mK = m.Env.PyObject_SetItem(m, l, fp, al)
	a = m.M
	fq = mK
	goto b9
ca:
	mO = m.Env.PyObject_SetItem(m, l, fw, fv)
	a = m.M
	fx = mO
	goto cb
cc:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		d = z
		e = 13
		c = x
		f = dc
		g = 0
		h = l
		goto a
	}
	fy = 0
	fz = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[69])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[70])))
	mR = m.Env.PyDict_SetItem(m, W, mP, mQ)
	a = m.M
	if !(fy <= mR) {
		d = z
		e = 13
		c = x
		f = fy
		g = W
		h = l
		goto a
	}
	dd = 0
	fA = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[71])))
	mT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[62])))
	mU = m.Env.PyDict_SetItem(m, W, mS, mT)
	a = m.M
	if !(dd <= mU) {
		d = z
		e = 13
		c = x
		f = dd
		g = W
		h = l
		goto a
	}
	bt = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[72])))
	mW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[64])))
	mX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	mY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73])))
	am = Fn5688(m, bt+755152, mV, mW, mX, mY)
	a = m.M
	if am == 0 {
		d = z
		e = 13
		c = x
		f = dd
		g = W
		h = l
		goto a
	}
	mZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
r:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m1 = m.G9
	m2 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[74])))
	if m0 != m1 {
		goto cd
	}
	m3 = m.Env.PyDict_SetItem(m, l, fB, am)
	a = m.M
	fC = m3
ce:
	fD = 0
	if fD <= fC {
		goto cf
	}
	d = z
	e = 13
	c = x
	f = am
	g = fD
	h = l
	goto a
cd:
	m4 = m.Env.PyObject_SetItem(m, l, fB, am)
	a = m.M
	fC = m4
	goto ce
cf:
	fE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fE {
		goto ai
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fF
	if fF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		fG = 0
		d = z
		e = 16
		c = x
		f = fG
		g = fG
		h = l
		goto a
	}
	fH = 0
	fI = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[69])))
	m6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[62])))
	m7 = m.Env.PyDict_SetItem(m, X, m5, m6)
	a = m.M
	if !(fH <= m7) {
		d = z
		e = 16
		c = x
		f = X
		g = fH
		h = l
		goto a
	}
	de = 0
	fJ = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[71])))
	m9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[70])))
	na = m.Env.PyDict_SetItem(m, X, m8, m9)
	a = m.M
	if !(de <= na) {
		d = z
		e = 16
		c = x
		f = X
		g = de
		h = l
		goto a
	}
	bv = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[75])))
	nc = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[64])))
	nd = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[35])))
	ne = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[76])))
	an = Fn5688(m, bv+755168, nb, nc, nd, ne)
	a = m.M
	if an == 0 {
		d = z
		e = 16
		c = x
		f = X
		g = de
		h = l
		goto a
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+76)) = X
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bw {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw + 1
	if bw == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	ng = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nh = m.G9
	ni = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[77])))
	if ng != nh {
		goto cg
	}
	nj = m.Env.PyDict_SetItem(m, l, fK, an)
	a = m.M
	fL = nj
ch:
	fM = 0
	if fM <= fL {
		goto ci
	}
	d = z
	e = 16
	c = x
	f = fM
	g = an
	h = l
	goto a
cg:
	nk = m.Env.PyObject_SetItem(m, l, fK, an)
	a = m.M
	fL = nk
	goto ch
ci:
	fN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fN {
		goto aj
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fO
	if fO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[63])))
	aJ = Fn5689(m, z, nm, x, l)
	a = m.M
	if aJ == 0 {
		b5 = z
		b6 = az
		b7 = x
		b8 = l
		goto i
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	fP = 0
	fQ = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[35])))
	np = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[63])))
	nq = m.Env.PyDict_SetItem(m, no, np, aJ)
	a = m.M
	if nq < fP {
		d = z
		e = az
		c = x
		f = fP
		g = aJ
		h = l
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fR {
		goto ak
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fS
	if fS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	fT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fT {
		goto al
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fU
	if fU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	fV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	fX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[63])))
	a1 = Fn5682(m, ns)
	a = m.M
	if a1 == 0 {
		i = b
		j = 1
		k = 20
		goto b
	}
	nt = m.G11
	a2 = Fn5684(m, a1, nt)
	a = m.M
	if a2 == 0 {
		fZ = 0
		aD = 20
		aE = a1
		aF = fZ
		aG = fZ
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	R = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if R == 0 {
		kw = a2
		kx = 20
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto ap
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	f4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f4 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = f4 + 1
cj:
	cy = 20
	A = Fn5685(m, R)
	a = m.M
	if A == 0 {
		kv = cy
		dz = R
		goto R
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	df = 0
	F = Fn5686(m, A)
	a = m.M
	if F == df {
		aD = cy
		aE = R
		aF = df
		aG = A
		goto g
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[78])))
	nu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[64])))
	s = Fn5687(m, F, A, f8, f8, nu)
	a = m.M
	if s == 0 {
		b9 = F
		ca = cy
		cb = R
		cc = df
		cd = A
		goto h
	}
	if A == R {
		goto ck
	}
	f9 = 0
	nv = m.G1
	nw = m.Env.PyDict_SetItemString(m, s, nv+83084, R)
	a = m.M
	if nw < f9 {
		d = F
		e = cy
		c = R
		f = f9
		g = s
		h = A
		goto a
	}
ck:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto ar
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	nx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ny = m.G9
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[79])))
	ge = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[65])))
	if nx != ny {
		goto cl
	}
	nz = m.Env.PyDict_SetItem(m, s, ge, gd)
	a = m.M
	gf = nz
cm:
	dg = 0
	if dg <= gf {
		goto cn
	}
	n = F
	o = 21
	p = dg
	q = s
	r = A
	goto c
cl:
	nA = m.Env.PyObject_SetItem(m, s, ge, gd)
	a = m.M
	gf = nA
	goto cm
cn:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		n = F
		o = 23
		p = dg
		q = s
		r = A
		goto c
	}
	gg = 0
	dh = 23
	gh = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[69])))
	nC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[70])))
	nD = m.Env.PyDict_SetItem(m, Y, nB, nC)
	a = m.M
	if nD < gg {
		d = F
		e = dh
		c = Y
		f = gg
		g = s
		h = A
		goto a
	}
	gi = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[71])))
	nF = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[70])))
	nG = m.Env.PyDict_SetItem(m, Y, nE, nF)
	a = m.M
	if !(0 <= nG) {
		d = F
		e = dh
		c = Y
		f = 0
		g = s
		h = A
		goto a
	}
	bx = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[80])))
	nI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[35])))
	nK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[81])))
	ao = Fn5688(m, bx+755184, nH, nI, nJ, nK)
	a = m.M
	if ao == 0 {
		d = F
		e = dh
		c = Y
		f = 0
		g = s
		h = A
		goto a
	}
	nL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = Y
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by + 1
	if by == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	nM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	nN = m.G9
	nO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[74])))
	if nM != nN {
		goto co
	}
	nP = m.Env.PyDict_SetItem(m, s, gj, ao)
	a = m.M
	gk = nP
cp:
	if 0 <= gk {
		goto cq
	}
	n = F
	o = 23
	p = ao
	q = s
	r = A
	goto c
co:
	nQ = m.Env.PyObject_SetItem(m, s, gj, ao)
	a = m.M
	gk = nQ
	goto cp
cq:
	gl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gl {
		goto as
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gm
	if gm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	cz = 26
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		n = F
		o = cz
		p = 0
		q = s
		r = A
		goto c
	}
	gn = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[69])))
	nS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[70])))
	nT = m.Env.PyDict_SetItem(m, Z, nR, nS)
	a = m.M
	if nT < 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	gp = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[71])))
	nV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[70])))
	nW = m.Env.PyDict_SetItem(m, Z, nU, nV)
	a = m.M
	if nW < 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	bz = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[82])))
	nY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[64])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[35])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[83])))
	ap = Fn5688(m, bz+755200, nX, nY, nZ, n0)
	a = m.M
	if ap == 0 {
		n = F
		o = cz
		p = Z
		q = s
		r = A
		goto c
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = Z
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA + 1
	if bA == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bA
	if bA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	n2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n3 = m.G9
	n4 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[77])))
	if n2 != n3 {
		goto cr
	}
	n5 = m.Env.PyDict_SetItem(m, s, gq, ap)
	a = m.M
	gr = n5
cs:
	gs = 0
	if gs <= gr {
		goto ct
	}
	d = F
	e = 26
	c = ap
	f = gs
	g = s
	h = A
	goto a
cr:
	n6 = m.Env.PyObject_SetItem(m, s, gq, ap)
	a = m.M
	gr = n6
	goto cs
ct:
	gt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
at:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[78])))
	aK = Fn5689(m, F, n8, A, s)
	a = m.M
	if aK == 0 {
		n = F
		o = 20
		p = 0
		q = s
		r = A
		goto c
	}
	n9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	gv = 0
	gw = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[35])))
	ob = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[78])))
	oc = m.Env.PyDict_SetItem(m, oa, ob, aK)
	a = m.M
	if !(gv <= oc) {
		d = F
		e = 20
		c = aK
		f = gv
		g = s
		h = A
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gx {
		goto au
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gy
	if gy != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
au:
	gz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gz {
		goto av
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gA
	if gA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		goto aw
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gC
	if gC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto ax
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gE
	if gE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[63])))
	a3 = Fn5682(m, oe)
	a = m.M
	if a3 == 0 {
		i = b
		j = 1
		k = 33
		goto b
	}
	of = m.G11
	a4 = Fn5684(m, a3, of)
	a = m.M
	if a4 == 0 {
		K = 33
		L = 0
		N = a3
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gF {
		goto ay
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gG
	if gG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	gH = 33
	di = 0
	O = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if O == di {
		kq = a4
		kr = gH
		ks = di
		goto az
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gI {
		goto aA
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gJ
	if gJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aA:
	gK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gK + 1
cu:
	E = Fn5685(m, O)
	a = m.M
	if E != 0 {
		goto cv
	}
	n = O
	o = gH
	p = di
	q = 0
	r = O
	goto c
az:
	kt = 0
	n = kq
	o = kr
	p = ks
	q = kt
	r = kt
	goto c
cv:
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto aB
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gM
	if gM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	J = Fn5686(m, E)
	a = m.M
	if J == 0 {
		bg = 33
		bh = 0
		bi = E
		bj = O
		goto m
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[84])))
	og = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[64])))
	w = Fn5687(m, J, E, gO, gO, og)
	a = m.M
	if w == 0 {
		n = J
		o = 33
		p = 0
		q = E
		r = O
		goto c
	}
	if E == O {
		goto cw
	}
	gP = 0
	oh = m.G1
	oi = m.Env.PyDict_SetItemString(m, w, oh+83084, O)
	a = m.M
	if !(gP <= oi) {
		d = J
		e = 33
		c = w
		f = gP
		g = E
		h = O
		goto a
	}
cw:
	gQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gQ {
		goto aC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gR
	if gR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	oj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ok = m.G9
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[85])))
	gU = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[65])))
	if oj != ok {
		goto cx
	}
	ol = m.Env.PyDict_SetItem(m, w, gU, gT)
	a = m.M
	gV = ol
cy:
	dj = 0
	if dj <= gV {
		goto cz
	}
	d = J
	e = 34
	c = w
	f = dj
	g = E
	h = 0
	goto a
cx:
	om = m.Env.PyObject_SetItem(m, w, gU, gT)
	a = m.M
	gV = om
	goto cy
cz:
	bB = 36
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = J
		e = bB
		c = w
		f = dj
		g = E
		h = 0
		goto a
	}
	gW = 0
	gX = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[69])))
	oo = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[70])))
	op = m.Env.PyDict_SetItem(m, aa, on, oo)
	a = m.M
	if op < gW {
		d = J
		e = bB
		c = w
		f = gW
		g = E
		h = aa
		goto a
	}
	dk = 0
	gY = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[71])))
	or = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[70])))
	os = m.Env.PyDict_SetItem(m, aa, oq, or)
	a = m.M
	if os < dk {
		d = J
		e = bB
		c = w
		f = dk
		g = E
		h = aa
		goto a
	}
	bC = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[86])))
	ou = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[64])))
	ov = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[35])))
	ow = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[87])))
	aq = Fn5688(m, bC+755216, ot, ou, ov, ow)
	a = m.M
	if aq == 0 {
		d = J
		e = bB
		c = w
		f = dk
		g = E
		h = aa
		goto a
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = aa
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	oy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oz = m.G9
	oA = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[74])))
	if oy != oz {
		goto cA
	}
	oB = m.Env.PyDict_SetItem(m, w, gZ, aq)
	a = m.M
	g0 = oB
cB:
	g1 = 0
	if g1 <= g0 {
		goto cC
	}
	d = J
	e = bB
	c = w
	f = aq
	g = E
	h = g1
	goto a
cA:
	oC = m.Env.PyObject_SetItem(m, w, gZ, aq)
	a = m.M
	g0 = oC
	goto cB
cC:
	g2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < g2 {
		goto aD
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = g3
	if g3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aD:
	bE = 39
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		ko = bE
		goto aE
	}
	g4 = 0
	g5 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[69])))
	oE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[70])))
	oF = m.Env.PyDict_SetItem(m, ab, oD, oE)
	a = m.M
	if oF < g4 {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = g4
		goto a
	}
	dl = 0
	g6 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[71])))
	oH = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[70])))
	oI = m.Env.PyDict_SetItem(m, ab, oG, oH)
	a = m.M
	if oI < dl {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = dl
		goto a
	}
	bF = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	oK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
	oL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[35])))
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[89])))
	ar = Fn5688(m, bF+755232, oJ, oK, oL, oM)
	a = m.M
	if ar == 0 {
		d = J
		e = bE
		c = w
		f = ab
		g = E
		h = dl
		goto a
	}
	oN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = ab
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG + 1
	if bG == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bG
	if bG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	oO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oP = m.G9
	oQ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[77])))
	if oO != oP {
		goto cD
	}
	oR = m.Env.PyDict_SetItem(m, w, g7, ar)
	a = m.M
	g8 = oR
cE:
	g9 = 0
	if g9 <= g8 {
		goto cF
	}
	d = J
	e = bE
	c = w
	f = g9
	g = E
	h = ar
	goto a
aE:
	kp = 0
	d = J
	e = ko
	c = w
	f = kp
	g = E
	h = kp
	goto a
cD:
	oS = m.Env.PyObject_SetItem(m, w, g7, ar)
	a = m.M
	g8 = oS
	goto cE
cF:
	ha = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ha {
		goto aF
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hb
	if hb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aF:
	hc = 33
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[84])))
	aL = Fn5689(m, J, oU, E, w)
	a = m.M
	if aL == 0 {
		ko = hc
		goto aE
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	hd = 0
	he = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[35])))
	oX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[84])))
	oY = m.Env.PyDict_SetItem(m, oW, oX, aL)
	a = m.M
	if oY < hd {
		d = J
		e = hc
		c = w
		f = hd
		g = E
		h = aL
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hf {
		goto aG
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg
	if hg != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aG:
	hh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hh {
		goto aH
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hi
	if hi != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hl {
		goto aJ
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hm
	if hm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[63])))
	a5 = Fn5682(m, o0)
	a = m.M
	if a5 == 0 {
		i = b
		j = 1
		k = 43
		goto b
	}
	o1 = m.G25
	a6 = Fn5684(m, a5, o1)
	a = m.M
	if a6 == 0 {
		hn = 0
		bg = 43
		bh = hn
		bi = a5
		bj = hn
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	hq = 43
	dm = 0
	S = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if S == dm {
		dJ = a6
		dK = hq
		dL = dm
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	ht = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ht {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ht + 1
cG:
	B = Fn5685(m, S)
	a = m.M
	if B == 0 {
		kB = hq
		dI = S
		kC = dm
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hu {
		goto aM
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hv
	if hv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	hw = 0
	G = Fn5686(m, B)
	a = m.M
	if G == 0 {
		dE = 43
		dF = B
		dG = hw
		dH = S
		goto p
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[90])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[64])))
	t = Fn5687(m, G, B, hy, hy, o2)
	a = m.M
	if t == 0 {
		d = G
		e = 43
		c = B
		f = hw
		g = S
		h = 0
		goto a
	}
	if B == S {
		goto cH
	}
	hz = 0
	o3 = m.G1
	o4 = m.Env.PyDict_SetItemString(m, t, o3+83084, S)
	a = m.M
	if !(hz <= o4) {
		d = G
		e = 43
		c = B
		f = hz
		g = S
		h = t
		goto a
	}
cH:
	hA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hA {
		goto aN
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hB
	if hB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	o5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	o6 = m.G9
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[91])))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[65])))
	if o5 != o6 {
		goto cI
	}
	o7 = m.Env.PyDict_SetItem(m, t, hE, hD)
	a = m.M
	hF = o7
cJ:
	dn = 0
	if dn <= hF {
		goto cK
	}
	d = G
	e = 44
	c = B
	f = dn
	g = 0
	h = t
	goto a
cI:
	o8 = m.Env.PyObject_SetItem(m, t, hE, hD)
	a = m.M
	hF = o8
	goto cJ
cK:
	bH = 46
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		b9 = G
		ca = bH
		cb = B
		cc = dn
		cd = t
		goto h
	}
	hG = 0
	hH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[69])))
	pa = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[70])))
	pb = m.Env.PyDict_SetItem(m, ac, o9, pa)
	a = m.M
	if pb < hG {
		d = G
		e = bH
		c = B
		f = hG
		g = ac
		h = t
		goto a
	}
	do = 0
	hI = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[71])))
	pd = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[92])))
	pe = m.Env.PyDict_SetItem(m, ac, pc, pd)
	a = m.M
	if pe < do {
		d = G
		e = bH
		c = B
		f = do
		g = ac
		h = t
		goto a
	}
	bI = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[93])))
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[64])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[94])))
	as = Fn5688(m, bI+755248, pf, pg, ph, pi)
	a = m.M
	if as == 0 {
		d = G
		e = bH
		c = B
		f = do
		g = ac
		h = t
		goto a
	}
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ac
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bJ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ + 1
	if bJ == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bJ
	if bJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	pk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pl = m.G9
	pm = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[74])))
	if pk != pl {
		goto cL
	}
	pn = m.Env.PyDict_SetItem(m, t, hJ, as)
	a = m.M
	hK = pn
cM:
	hL = 0
	if hL <= hK {
		goto cN
	}
	d = G
	e = bH
	c = B
	f = as
	g = hL
	h = t
	goto a
cL:
	po = m.Env.PyObject_SetItem(m, t, hJ, as)
	a = m.M
	hK = po
	goto cM
cN:
	hM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hM {
		goto aO
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hN
	if hN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	bK = 49
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		b5 = G
		b6 = bK
		b7 = B
		b8 = t
		goto i
	}
	hO = 0
	hP = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[69])))
	pq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[92])))
	pr = m.Env.PyDict_SetItem(m, ad, pp, pq)
	a = m.M
	if pr < hO {
		d = G
		e = bK
		c = B
		f = ad
		g = hO
		h = t
		goto a
	}
	dp = 0
	hQ = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[71])))
	pt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[70])))
	pu = m.Env.PyDict_SetItem(m, ad, ps, pt)
	a = m.M
	if pu < dp {
		d = G
		e = bK
		c = B
		f = ad
		g = dp
		h = t
		goto a
	}
	bL = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[95])))
	pw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[64])))
	px = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[35])))
	py = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	at = Fn5688(m, bL+755264, pv, pw, px, py)
	a = m.M
	if at == 0 {
		d = G
		e = bK
		c = B
		f = ad
		g = dp
		h = t
		goto a
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ad
	bM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bM {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM + 1
	if bM == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	pA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	pB = m.G9
	pC = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[77])))
	if pA != pB {
		goto cO
	}
	pD = m.Env.PyDict_SetItem(m, t, hR, at)
	a = m.M
	hS = pD
cP:
	hT = 0
	if hT <= hS {
		goto cQ
	}
	d = G
	e = bK
	c = B
	f = hT
	g = at
	h = t
	goto a
cO:
	pE = m.Env.PyObject_SetItem(m, t, hR, at)
	a = m.M
	hS = pE
	goto cP
cQ:
	hU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hU {
		goto aP
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hV
	if hV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[90])))
	aM = Fn5689(m, G, pG, B, t)
	a = m.M
	if aM == 0 {
		hW = 0
		d = G
		e = 43
		c = B
		f = hW
		g = hW
		h = t
		goto a
	}
	pH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	hX = 0
	hY = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[35])))
	pJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[90])))
	pK = m.Env.PyDict_SetItem(m, pI, pJ, aM)
	a = m.M
	if !(hX <= pK) {
		d = G
		e = 43
		c = B
		f = hX
		g = aM
		h = t
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto aR
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aR:
	h3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h3 {
		goto aS
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h4
	if h4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	h5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[63])))
	a7 = Fn5682(m, pM)
	a = m.M
	if a7 == 0 {
		i = b
		j = 1
		k = 55
		goto b
	}
	pN = m.G22
	a8 = Fn5684(m, a7, pN)
	a = m.M
	if a8 == 0 {
		h7 = 0
		aD = 55
		aE = a7
		aF = h7
		aG = h7
		goto g
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h8 {
		goto aU
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = h9
	if h9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	T = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if T == 0 {
		kw = a8
		kx = 55
		goto Q
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ia {
		goto aV
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = ib
	if ib != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aV:
	ic = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ic {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ic + 1
cR:
	cA = 55
	C = Fn5685(m, T)
	a = m.M
	if C == 0 {
		kv = cA
		dz = T
		goto R
	}
	id = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < id {
		goto aW
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ie
	if ie != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	dq = 0
	H = Fn5686(m, C)
	a = m.M
	if H == dq {
		aD = cA
		aE = T
		aF = dq
		aG = C
		goto g
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[97])))
	pO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[64])))
	u = Fn5687(m, H, C, ih, ih, pO)
	a = m.M
	if u == 0 {
		b9 = H
		ca = cA
		cb = T
		cc = dq
		cd = C
		goto h
	}
	if C == T {
		goto cS
	}
	ii = 0
	pP = m.G1
	pQ = m.Env.PyDict_SetItemString(m, u, pP+83084, T)
	a = m.M
	if pQ < ii {
		d = H
		e = cA
		c = T
		f = ii
		g = u
		h = C
		goto a
	}
cS:
	ij = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ij {
		goto aX
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	if ik != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	pR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pS = m.G9
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[98])))
	in = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[65])))
	if pR != pS {
		goto cT
	}
	pT = m.Env.PyDict_SetItem(m, u, in, im)
	a = m.M
	io = pT
cU:
	dr = 0
	if dr <= io {
		goto cV
	}
	n = H
	o = 56
	p = dr
	q = u
	r = C
	goto c
cT:
	pU = m.Env.PyObject_SetItem(m, u, in, im)
	a = m.M
	io = pU
	goto cU
cV:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		n = H
		o = 58
		p = dr
		q = u
		r = C
		goto c
	}
	ip = 0
	ds = 58
	iq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[69])))
	pW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[70])))
	pX = m.Env.PyDict_SetItem(m, ae, pV, pW)
	a = m.M
	if pX < ip {
		d = H
		e = ds
		c = ae
		f = ip
		g = u
		h = C
		goto a
	}
	ir = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[71])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[99])))
	p0 = m.Env.PyDict_SetItem(m, ae, pY, pZ)
	a = m.M
	if !(0 <= p0) {
		d = H
		e = ds
		c = ae
		f = 0
		g = u
		h = C
		goto a
	}
	bN = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[100])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[64])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[35])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[101])))
	au = Fn5688(m, bN+755280, p1, p2, p3, p4)
	a = m.M
	if au == 0 {
		d = H
		e = ds
		c = ae
		f = 0
		g = u
		h = C
		goto a
	}
	p5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ae
	bO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bO {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO + 1
	if bO == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	p6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p7 = m.G9
	p8 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[74])))
	if p6 != p7 {
		goto cW
	}
	p9 = m.Env.PyDict_SetItem(m, u, is, au)
	a = m.M
	it = p9
cX:
	if 0 <= it {
		goto cY
	}
	n = H
	o = 58
	p = au
	q = u
	r = C
	goto c
cW:
	qa = m.Env.PyObject_SetItem(m, u, is, au)
	a = m.M
	it = qa
	goto cX
cY:
	iu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iu {
		goto aY
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iv
	if iv != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	cB = 61
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		n = H
		o = cB
		p = 0
		q = u
		r = C
		goto c
	}
	iw = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[69])))
	qc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[99])))
	qd = m.Env.PyDict_SetItem(m, af, qb, qc)
	a = m.M
	if qd < 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	ix = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[71])))
	qf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[70])))
	qg = m.Env.PyDict_SetItem(m, af, qe, qf)
	a = m.M
	if qg < 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	bP = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[102])))
	qi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[64])))
	qj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[35])))
	qk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	av = Fn5688(m, bP+755296, qh, qi, qj, qk)
	a = m.M
	if av == 0 {
		n = H
		o = cB
		p = af
		q = u
		r = C
		goto c
	}
	ql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = af
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bQ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ + 1
	if bQ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bQ
	if bQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	qm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	qn = m.G9
	qo = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[77])))
	if qm != qn {
		goto cZ
	}
	qp = m.Env.PyDict_SetItem(m, u, iy, av)
	a = m.M
	iz = qp
c0:
	iA = 0
	if iA <= iz {
		goto c1
	}
	d = H
	e = 61
	c = av
	f = iA
	g = u
	h = C
	goto a
cZ:
	qq = m.Env.PyObject_SetItem(m, u, iy, av)
	a = m.M
	iz = qq
	goto c0
c1:
	iB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iB {
		goto aZ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iC
	if iC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aZ:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[97])))
	aN = Fn5689(m, H, qs, C, u)
	a = m.M
	if aN == 0 {
		n = H
		o = 55
		p = 0
		q = u
		r = C
		goto c
	}
	qt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	iD = 0
	iE = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[35])))
	qv = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[97])))
	qw = m.Env.PyDict_SetItem(m, qu, qv, aN)
	a = m.M
	if !(iD <= qw) {
		d = H
		e = 55
		c = aN
		f = iD
		g = u
		h = C
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iF {
		goto a0
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iG
	if iG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a0:
	iH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iH {
		goto a1
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iI
	if iI != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a1:
	iJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iJ {
		goto a2
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iK
	if iK != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	iL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iL {
		goto a3
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iM
	if iM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a3:
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[63])))
	aA = Fn5682(m, qy)
	a = m.M
	if aA == 0 {
		i = b
		j = 1
		k = 69
		goto b
	}
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[55])))
	aB = Fn5682(m, qA)
	a = m.M
	if aB == 0 {
		K = 69
		L = 0
		N = aA
		goto d
	}
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[104])))
	qC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(qC)+72))
	if iO == 0 {
		goto c2
	}
	qD = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, aB, iN)
	a = m.M
	aO = qD
c3:
	if aO != 0 {
		goto c4
	}
	dJ = aB
	dK = 69
	dL = aA
	goto o
c2:
	qE = m.Env.PyObject_GetAttr(m, aB, iN)
	a = m.M
	aO = qE
	goto c3
c4:
	iP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iP {
		goto a4
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iQ
	if iQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a4:
	a9 = Fn5684(m, aA, aO)
	a = m.M
	if a9 == 0 {
		km = aO
		kn = aA
		goto a5
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iR {
		goto a6
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iS
	if iS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a6:
	iT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iT {
		goto a7
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iU
	if iU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	iV = 69
	dt = 0
	P = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if P == dt {
		kq = a9
		kr = iV
		ks = dt
		goto az
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a8:
	iY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iY {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iY + 1
c5:
	D = Fn5685(m, P)
	a = m.M
	if D != 0 {
		goto c6
	}
	n = P
	o = iV
	p = dt
	q = P
	r = 0
	goto c
a5:
	bg = 69
	bh = 0
	bi = km
	bj = kn
	goto m
c6:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto a9
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	I = Fn5686(m, D)
	a = m.M
	if I == 0 {
		km = P
		kn = D
		goto a5
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[105])))
	qF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[64])))
	v = Fn5687(m, I, D, i2, i2, qF)
	a = m.M
	if v == 0 {
		n = I
		o = 69
		p = 0
		q = P
		r = D
		goto c
	}
	if D == P {
		goto c7
	}
	i3 = 0
	qG = m.G1
	qH = m.Env.PyDict_SetItemString(m, v, qG+83084, P)
	a = m.M
	if !(i3 <= qH) {
		d = I
		e = 69
		c = v
		f = i3
		g = P
		h = D
		goto a
	}
c7:
	i4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i4 {
		goto ba
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i5
	if i5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ba:
	qI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qJ = m.G9
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[106])))
	i8 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[65])))
	if qI != qJ {
		goto c8
	}
	qK = m.Env.PyDict_SetItem(m, v, i8, i7)
	a = m.M
	i9 = qK
c9:
	du = 0
	if du <= i9 {
		goto da
	}
	d = I
	e = 70
	c = v
	f = du
	g = 0
	h = D
	goto a
c8:
	qL = m.Env.PyObject_SetItem(m, v, i8, i7)
	a = m.M
	i9 = qL
	goto c9
da:
	bR = 72
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		b9 = I
		ca = bR
		cb = v
		cc = du
		cd = D
		goto h
	}
	ja = 0
	jb = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[69])))
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[70])))
	qO = m.Env.PyDict_SetItem(m, ag, qM, qN)
	a = m.M
	if qO < ja {
		d = I
		e = bR
		c = v
		f = ja
		g = ag
		h = D
		goto a
	}
	dv = 0
	jc = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[71])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[107])))
	qR = m.Env.PyDict_SetItem(m, ag, qP, qQ)
	a = m.M
	if qR < dv {
		d = I
		e = bR
		c = v
		f = dv
		g = ag
		h = D
		goto a
	}
	bS = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	qT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[64])))
	qU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[35])))
	qV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[109])))
	aw = Fn5688(m, bS+755312, qS, qT, qU, qV)
	a = m.M
	if aw == 0 {
		d = I
		e = bR
		c = v
		f = dv
		g = ag
		h = D
		goto a
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = ag
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT + 1
	if bT == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	qX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qY = m.G9
	qZ = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[74])))
	if qX != qY {
		goto db
	}
	q0 = m.Env.PyDict_SetItem(m, v, jd, aw)
	a = m.M
	je = q0
dc:
	jf = 0
	if jf <= je {
		goto dd
	}
	d = I
	e = bR
	c = v
	f = aw
	g = jf
	h = D
	goto a
db:
	q1 = m.Env.PyObject_SetItem(m, v, jd, aw)
	a = m.M
	je = q1
	goto dc
dd:
	jg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jg {
		goto bb
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jh
	if jh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bb:
	bU = 75
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		b5 = I
		b6 = bU
		b7 = v
		b8 = D
		goto i
	}
	ji = 0
	jj = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[69])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[107])))
	q4 = m.Env.PyDict_SetItem(m, ah, q2, q3)
	a = m.M
	if q4 < ji {
		d = I
		e = bU
		c = v
		f = ah
		g = ji
		h = D
		goto a
	}
	dw = 0
	jk = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[71])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[70])))
	q7 = m.Env.PyDict_SetItem(m, ah, q5, q6)
	a = m.M
	if q7 < dw {
		d = I
		e = bU
		c = v
		f = ah
		g = dw
		h = D
		goto a
	}
	bV = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[110])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[64])))
	ra = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[35])))
	rb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[111])))
	ax = Fn5688(m, bV+755328, q8, q9, ra, rb)
	a = m.M
	if ax == 0 {
		d = I
		e = bU
		c = v
		f = ah
		g = dw
		h = D
		goto a
	}
	rc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = ah
	bW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bW {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW + 1
	if bW == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bW
	if bW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	rd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	re = m.G9
	rf = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[77])))
	if rd != re {
		goto de
	}
	rg = m.Env.PyDict_SetItem(m, v, jl, ax)
	a = m.M
	jm = rg
df:
	jn = 0
	if jn <= jm {
		goto dg
	}
	d = I
	e = bU
	c = v
	f = jn
	g = ax
	h = D
	goto a
de:
	rh = m.Env.PyObject_SetItem(m, v, jl, ax)
	a = m.M
	jm = rh
	goto df
dg:
	jo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jo {
		goto bc
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jp
	if jp != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	jq = 69
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[105])))
	aP = Fn5689(m, I, rj, D, v)
	a = m.M
	if aP == 0 {
		b5 = I
		b6 = jq
		b7 = v
		b8 = D
		goto i
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	jr = 0
	js = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[35])))
	rm = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[105])))
	rn = m.Env.PyDict_SetItem(m, rl, rm, aP)
	a = m.M
	if rn < jr {
		d = I
		e = jq
		c = v
		f = jr
		g = aP
		h = D
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jt {
		goto bd
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ju
	if ju != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bd:
	jv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jv {
		goto be
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jw
	if jw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
be:
	jx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jx {
		goto bf
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jy
	if jy != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bf:
	jz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jz {
		goto bg
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jA
	if jA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		i = b
		j = 1
		k = 80
		goto b
	}
	jB = 80
	dx = 0
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[78])))
	bX = Fn5682(m, rp)
	a = m.M
	if bX == dx {
		K = jB
		L = dx
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ba = Fn5683(m, bX, b+68, -2147483648)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jC {
		goto bh
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jD
	if jD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bh:
	if ba == 0 {
		K = jB
		L = dx
		N = y
		goto d
	}
	jE = 0
	bY = 80
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[70])))
	rs = m.Env.PyDict_SetItem(m, y, rr, ba)
	a = m.M
	if !(jE <= rs) {
		n = ba
		o = bY
		p = 0
		q = jE
		r = y
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bi
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bi:
	jH = 0
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[84])))
	bZ = Fn5682(m, ru)
	a = m.M
	if bZ == 0 {
		K = 81
		L = jH
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = Fn5683(m, bZ, b+68, -2147483648)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jI {
		goto bj
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jJ
	if jJ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bj:
	if bb == 0 {
		K = 81
		L = jH
		N = y
		goto d
	}
	jK = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[112])))
	rx = m.Env.PyDict_SetItem(m, y, rw, bb)
	a = m.M
	if !(jK <= rx) {
		n = bb
		o = bY
		p = 0
		q = jK
		r = y
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jL {
		goto bk
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jM
	if jM != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bk:
	jN = 0
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[90])))
	b0 = Fn5682(m, rz)
	a = m.M
	if b0 == 0 {
		K = 82
		L = jN
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = Fn5683(m, b0, b+68, -2147483648)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jO {
		goto bl
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jP
	if jP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bl:
	if bc == 0 {
		K = 82
		L = jN
		N = y
		goto d
	}
	jQ = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[92])))
	rC = m.Env.PyDict_SetItem(m, y, rB, bc)
	a = m.M
	if !(jQ <= rC) {
		n = bc
		o = bY
		p = 0
		q = jQ
		r = y
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jR {
		goto bm
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jS
	if jS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bm:
	jT = 0
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[97])))
	b1 = Fn5682(m, rE)
	a = m.M
	if b1 == 0 {
		K = 83
		L = jT
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bd = Fn5683(m, b1, b+68, -2147483648)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jU {
		goto bn
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jV
	if jV != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bn:
	if bd == 0 {
		K = 83
		L = jT
		N = y
		goto d
	}
	jW = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[99])))
	rH = m.Env.PyDict_SetItem(m, y, rG, bd)
	a = m.M
	if !(jW <= rH) {
		n = bd
		o = bY
		p = 0
		q = jW
		r = y
		goto c
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jX {
		goto bo
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jY
	if jY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bo:
	jZ = 0
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[105])))
	b2 = Fn5682(m, rJ)
	a = m.M
	if b2 == 0 {
		K = 84
		L = jZ
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = Fn5683(m, b2, b+68, -2147483648)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < j0 {
		goto bp
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = j1
	if j1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bp:
	if be == 0 {
		K = 84
		L = jZ
		N = y
		goto d
	}
	j2 = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[55])))
	rM = m.Env.PyDict_SetItem(m, y, rL, be)
	a = m.M
	if !(j2 <= rM) {
		n = be
		o = bY
		p = 0
		q = j2
		r = y
		goto c
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j3 {
		goto bq
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j4
	if j4 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bq:
	j5 = 0
	j6 = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[35])))
	rO = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[113])))
	rP = m.Env.PyDict_SetItem(m, rN, rO, y)
	a = m.M
	if !(j5 <= rP) {
		K = 79
		L = j5
		N = y
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < j7 {
		goto br
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = j8
	if j8 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
br:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		i = b
		j = 1
		k = 88
		goto b
	}
	j9 = 0
	cC = 88
	ka = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[114])))
	rR = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[70])))
	rS = m.Env.PyDict_SetItem(m, V, rQ, rR)
	a = m.M
	if rS < j9 {
		K = cC
		L = j9
		N = V
		goto d
	}
	kb = 0
	kc = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[115])))
	rU = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[116])))
	rV = m.Env.PyDict_SetItem(m, V, rT, rU)
	a = m.M
	if rV < kb {
		K = cC
		L = kb
		N = V
		goto d
	}
	dy = 0
	kd = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[71])))
	rX = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[117])))
	rY = m.Env.PyDict_SetItem(m, V, rW, rX)
	a = m.M
	if rY < dy {
		K = cC
		L = dy
		N = V
		goto d
	}
	b3 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[118])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[64])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[35])))
	r2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[119])))
	aC = Fn5688(m, b3+755344, rZ, r0, r1, r2)
	a = m.M
	if aC == 0 {
		K = cC
		L = dy
		N = V
		goto d
	}
	r3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = V
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4 + 1
	if b4 == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ke = 0
	kf = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[35])))
	r5 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[118])))
	r6 = m.Env.PyDict_SetItem(m, r4, r5, aC)
	a = m.M
	if !(ke <= r6) {
		dB = aC
		dC = 88
		dD = ke
		goto q
	}
	kg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kg {
		goto bs
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kh
	if kh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bs:
	bf = m.Env.PyDict_New(m)
	a = m.M
	if bf == 0 {
		goto f
	}
	ki = 0
	kj = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[35])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[120])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bf)
	a = m.M
	if !(ki <= r9) {
		dB = bf
		dC = 1
		dD = ki
		goto q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kk {
		ay = b
		goto e
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kl
	if kl != 0 {
		ay = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	ay = b
	goto e
bx:
	sh = m.Env.PyErr_Occurred(m)
	a = m.M
	if sh != 0 {
		ay = i
		goto e
	}
	si = m.G1
	sj = m.G3
	sk = *(*int32)(unsafe.Add(a, uint32(sj)))
	m.Env.PyErr_SetString(m, sk, si+14144)
	a = m.M
	ay = i
	goto e
bz:
	kZ = 0
	goto bA
}
func Fn9428(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, oo, b, e4, e5, op, dv, oq, bo, e6, e7, or, os, ot, e8, dw int32
	var ag, ou, ov, cc, dx, e9, fa, fb, fc, bp, a4, fd, fe, ff, j, fg int32
	var fh, fi, fj, dy, dz, ah, ow, fk, fl, ox, dA, oy, bq, fm, fn, oz int32
	var oA, oB, oC, oD, fo, T, oE, oF, cd, dB, fp, fq, fr, fs, br, ft int32
	var fu, fv, fw, fx, ce, fy, fz, fA, fB, fC, oG, oH, fD, oI, fE, oJ int32
	var c, fF, oK, oL, fG, fH, fI, cf, oM, fJ, a5, cg, dC, d, fK, a6 int32
	var bs, t, u, v, D, E, w, oN, oO, fL, oP, dD, fM, dE, fN, fO int32
	var dF, dG, fP, fQ, oQ, oR, oS, fR, fS, oT, oU, ai, ch, a7, oV, fT int32
	var oW, fU, oX, oY, aF, fV, fW, oZ, dH, o0, fX, o1, o2, o3, o4, aG int32
	var o5, o6, bt, fY, fZ, f0, f1, dI, bu, f2, f3, aH, aI, f4, A, a8 int32
	var f5, f6, f7, o7, dJ, o8, bv, f8, f9, o9, pa, pb, ga, U, pc, gb int32
	var pd, gc, pe, pf, ci, gd, ge, gf, gg, aJ, gh, dK, gi, gj, gk, pg int32
	var dL, ph, bw, gl, gm, pi, pj, pk, gn, V, pl, gp, pm, gq, pn, po int32
	var B, gr, gs, gt, gu, pp, pq, dM, gv, dN, gw, gx, gy, dO, gz, gA int32
	var g, gB, gC, pr, dP, ps, bx, gD, gE, pt, pu, pv, gF, a9, gG, pw int32
	var ba, gH, gI, n, px, gJ, gK, gL, i, p, r, e, k, gM, py, pz int32
	var pA, gN, gO, gP, gQ, gR, gS, l, gT, gU, gV, gW, pB, dQ, pC, by int32
	var gX, gY, pD, pE, pF, gZ, W, pG, g0, pH, g1, pI, pJ, C, g2, g3 int32
	var g4, g5, pK, pL, o, g6, dR, g7, g8, g9, ha, hb, hc, s, pM, dS int32
	var aK, pN, hd, dT, he, dU, hf, pO, bb, f, h, hg, hh, pP, dV, pQ int32
	var bz, hi, hj, pR, pS, pT, dW, pU, pV, pW, pX, pY, aL, pZ, hk, p0 int32
	var hl, p1, p2, F, hm, hn, ho, hp, p3, dX, p4, bA, hq, hr, p5, p6 int32
	var p7, dY, hs, p8, p9, cj, dZ, ht, hu, hv, hw, bB, hx, hy, hz, qa int32
	var qb, qc, ck, hA, hB, d0, hC, hD, hE, hF, H, hG, hH, hI, hJ, qd int32
	var d1, qe, bC, hK, hL, qf, qg, qh, d2, aM, qi, hM, qj, hN, qk, ql int32
	var I, hO, hP, hQ, qm, qn, bc, bD, hR, hS, d3, d4, hT, hU, aj, aN int32
	var cl, cm, qo, qp, bE, hV, hW, hX, hY, hZ, h0, h1, d5, h2, qq, d6 int32
	var qr, bF, h3, h4, qs, qt, qu, h5, X, qv, h6, qw, h7, qx, qy, J int32
	var h8, h9, ia, qz, qA, cn, co, ib, ic, id, ie, bd, ig, bG, ih, bH int32
	var ii, ij, ik, il, d7, im, in, io, ip, qB, d8, qC, bI, iq, ir, qD int32
	var qE, qF, d9, aO, qG, is, qH, it, qI, qJ, K, iu, iv, iw, ix, qK int32
	var qL, be, bJ, iy, iz, ea, eb, iA, iB, ak, aP, cp, cq, bK, iC, iD int32
	var iE, iF, ec, iG, iH, iI, iJ, iK, iL, iM, iN, cr, iO, iP, iQ, iR int32
	var iS, iT, bf, aQ, cs, iU, iV, iW, ct, iX, iY, iZ, cu, i0, i1, i2 int32
	var Y, i3, qM, i4, i5, i6, ed, i7, bL, i8, ee, i9, bM, bN, bO, ja int32
	var jb, qN, ef, qO, bP, jc, jd, qP, qQ, qR, eg, aR, qS, je, qT, jf int32
	var qU, qV, Z, jg, jh, ji, qW, qX, bg, bQ, jj, jk, eh, ei, jl, jm int32
	var aS, cv, cw, cx, qY, cy, jn, jo, jp, jq, cz, qZ, q0, q1, jr, js int32
	var jt, cA, q2, ju, cB, cC, jv, jw, jx, jy, jz, jA, bh, cD, cE, q3 int32
	var q4, cF, jB, jC, jD, jE, cG, jF, jG, jH, jI, aT, aU, cH, jJ, cI int32
	var jK, jL, jM, jN, jO, jP, cJ, jQ, jR, jS, cK, jT, jU, cL, jV, cM int32
	var jW, jX, jY, jZ, j0, x, L, bi, aV, cN, j1, j2, j3, cO, j4, j5 int32
	var j6, j7, j8, cP, j9, ka, kb, aa, q5, kc, q6, kd, ke, kf, ej, kg int32
	var bR, kh, ek, ki, N, O, cQ, kj, kk, q7, el, q8, bS, kl, km, q9 int32
	var ra, rb, kn, ab, rc, ko, rd, kp, re, rf, P, kq, kr, rg, rh, cR int32
	var cS, ks, kt, ku, kv, bj, bT, kw, kx, bU, ky, kz, kA, kB, em, kC int32
	var kD, kE, cT, kF, kG, kH, kI, kJ, kK, kL, bk, cU, cV, ri, rj, cW int32
	var kM, kN, kO, kP, kQ, kR, en, bl, kS, cX, kT, kU, kV, kW, kX, kY int32
	var cY, kZ, k0, k1, cZ, k2, k3, k4, c0, c1, k5, k6, bV, bW, eo, c2 int32
	var c3, c4, c5, al, am, an, c6, k7, k8, ac, q, y, k9, c7, la, lb int32
	var lc, ld, le, c8, lf, lg, c9, ep, rk, aW, ao, rl, lh, rm, rn, ro int32
	var rp, rq, eq, li, er, lj, rr, lk, es, ll, rs, rt, et, lm, ru, eu int32
	var rv, aX, ap, rw, ln, rx, ry, rz, rA, rB, ev, lo, ew, lp, rC, lq int32
	var ex, lr, rD, rE, ey, da, rF, ez, rG, bX, ls, lt, rH, rI, rJ, lu int32
	var ad, rK, lv, rL, lw, rM, rN, z, aq, lx, ly, lz, rO, bY, rP, rQ int32
	var eA, rR, rS, rT, ae, rU, rV, rW, rX, rY, eB, lA, lB, lC, rZ, bZ int32
	var lD, lE, lF, r0, eC, r1, b0, lG, lH, r2, r3, r4, lI, af, r5, lJ int32
	var r6, lK, r7, r8, G, lL, lM, lN, r9, sa, Q, lO, eD, lP, lQ, lR int32
	var sb, sc, sd, se, lS, lT, sf, lU, aY, ar, sg, lV, sh, si, sj, sk int32
	var sl, eE, lW, eF, lX, sm, lY, eG, lZ, sn, so, eH, l1, eI, l2, l3 int32
	var eJ, l4, l5, l6, l7, db, l8, l9, ma, mb, mc, md, eK, me, mf, eL int32
	var mg, mh, mi, dc, mj, mk, ml, dd, mm, mn, mo, mp, mq, mr, ms, eM int32
	var mt, mu, eN, mv, mw, mx, my, de, mz, mA, mB, mC, mD, aZ, mE, mF int32
	var df, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, sp, eO, mS int32
	var dg, mT, mU, mV, dh, mW, mX, mY, mZ, m0, m1, R, m2, m3, b1, b2 int32
	var b3, b4, m4, di, m5, m6, m7, m8, m9, na, eP, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, eQ, eR, nr, ns, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, b5, e2, e3, bm, nJ, nK, nL, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, bn, dj, a0, dk, a1, dl, a2, dm, dn, do int32
	var a3, dp, dq, dr, nV, nW, nX, nY, ds, nZ, n0, dt, n1, n2, n3, n4 int32
	var n5, n6, n7, du, n8, b6, b7, b8, b9, ca, cb, n9, oa, ob, oc, od int32
	var oe, of, og, oh, oi, oj, ok, ol, om, on int32
	_, _, _ = pY, q4, rj
	S = 0
	oo = m.G0
	b = oo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4 + 1
cP:
	e5 = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[121])))
	dv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[122])))
	oq = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, op, dv, oq)
	a = m.M
	if bo == 0 {
		goto cQ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = e6 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	ag = bo
cS:
	ou = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ov = m.G28
	if ou == ov {
		goto cT
	}
	bp = ag
	a4 = 0
	fd = b + 20
	fe = -2147483648
cU:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	j = Fn9278(m, bp, fd, fe)
	a = m.M
	if a4 == ff {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	fi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a2:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	if j != 0 {
		goto cV
	}
	dz = dy
a3:
	ah = 0
	dj = l0
	a0 = b
	dk = ah
	a1 = dz
	dl = ah
	a2 = ah
	dm = ah
	dn = ah
	do = 194
	a3 = ah
	dp = ah
	dq = ah
v:
	dr = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if dr == 0 {
		goto w
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < nV {
		goto w
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = nW
	if nW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	nX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nX {
		goto x
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nY
	if nY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	ds = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ds == 0 {
		goto y
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nZ {
		goto y
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = n0
	if n0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
y:
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	if dt == 0 {
		goto z
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < n1 {
		goto z
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = n2
	if n2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
z:
	if a3 == 0 {
		goto A
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < n3 {
		goto A
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = n4
	if n4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n5 {
		goto B
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n6
	if n6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	n7 = m.G1
	Fn9284(m, n7+30412, do, n7+2460)
	a = m.M
	du = dj
	n8 = a0
	b6 = dk
	b7 = dl
	b8 = dm
	b9 = dn
	ca = dp
	cb = dq
	n9 = 0
cW:
	if b9 == 0 {
		goto C
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < oa {
		goto C
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ob
	if ob != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
C:
	if b6 == 0 {
		goto D
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < oc {
		goto D
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = od
	if od != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < oe {
		goto E
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = of
	if of != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	og = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < og {
		goto F
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oh
	if oh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if b8 == 0 {
		goto G
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < oi {
		goto G
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = oj
	if oj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
G:
	if b7 == 0 {
		goto H
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ok {
		goto H
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ol
	if ol != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	om = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < om {
		goto a4
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = on
	if on != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a4:
	m.G0 = n8 + 80
	return n9
cV:
	ow = m.G5
	if l0 != ow {
		c = l0
		goto a5
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fk
	fl = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[121])))
	dA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[123])))
	oy = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dA, oy)
	a = m.M
	if bq == fk {
		goto cX
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		T = bq
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fm + 1
	T = bq
a6:
	oE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	oF = m.G28
	if oE == oF {
		goto cY
	}
	br = T
	ft = 0
	fu = b + 20
	fv = -2147483648
cZ:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ft
	fx = Fn9278(m, br, fu, fv)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ce == fw {
		goto I
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fy {
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fz
	if fz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
I:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fB {
		goto a7
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fC
	if fC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a7:
	oG = m.G5
	if fx != 0 {
		goto c0
	}
	nR = oG
	nS = 0
	nT = 196
	nU = fA
c1:
	bn = 0
	dj = nR
	a0 = b
	dk = bn
	a1 = nS
	dl = bn
	a2 = bn
	dm = bn
	dn = j
	do = nT
	a3 = nU
	dp = bn
	dq = bn
	goto v
cQ:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto a8
	}
	or = m.G17
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, e7, os)
	a = m.M
	if ot != 0 {
		goto c2
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e8
	dz = e8
	goto a3
a8:
	dw = Fn9297(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dw
	if dw != 0 {
		ag = dw
		goto cS
	}
	dz = 0
	goto a3
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cT:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = e9 + 1
c3:
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	fb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fb {
		goto a9
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fc
	if fc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	bp = cc
	a4 = dx
	fd = b + 16
	fe = 1
	goto cU
ba:
	nR = nO
	nS = nP
	nT = nQ
	nU = 0
	goto c1
bb:
	nO = nN
	nP = 0
	nQ = 196
	goto ba
a5:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oK = m.G12
	if fF == oK {
		goto c5
	}
	oL = m.G29
	if fF != oL {
		goto c6
	}
c5:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		cg = fG
		dC = fG
		d = c
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fH + 1
	fI = 0
	cg = fI
	dC = fI
	d = c
bc:
	fK = 16
	a6 = b + 20
	bs = 0
	t = bs
	u = bs
	v = bs
	D = dC
	E = bs
	w = bs
h:
	if cg != 0 {
		goto c7
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oO = m.G12
	fL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oN != oO {
		goto c8
	}
	if fL <= D {
		goto k
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(oP+D<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(dD)))
	if fM < 1073741824 {
		fO = fM
		dF = dD
		goto bd
	}
	dG = dD
be:
	A = dG
	a8 = D + 1
c9:
	if E == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	f7 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[121])))
	dJ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[124])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, o7, dJ, o8)
	a = m.M
	if bv == 0 {
		goto da
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		U = bv
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8 + 1
	U = bv
bf:
	pc = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[125])))
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	if gc == 0 {
		goto db
	}
	pe = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, U, gb)
	a = m.M
	ci = pe
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	gd = 199
	if ci != 0 {
		goto dd
	}
	ge = 0
	as = c
	at = b
	au = u
	av = t
	aw = ge
	ax = j
	ay = gd
	az = ge
	aA = v
	aB = d
	aC = A
	aD = w
	aE = U
c:
	eS = as
	eT = at
	eU = au
	eV = av
	eW = 0
	eX = aw
	eY = ax
	eZ = ay
	e0 = az
	e1 = aA
	b5 = aB
	e2 = aC
	e3 = aD
	bm = aE
bg:
	nJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nJ {
		goto bh
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nK
	if nK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bh:
	if bm == 0 {
		goto K
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto K
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nM
	if nM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	dj = eS
	a0 = eT
	dk = e2
	a1 = eW
	dl = e3
	a2 = eX
	dm = eV
	dn = eY
	do = eZ
	a3 = e0
	dp = eU
	dq = e1
	goto v
cX:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto de
	}
	oz = m.G17
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.G5
	oC = m.Env.PyErr_GivenExceptionMatches(m, fn, oA)
	a = m.M
	if oC == 0 {
		nN = oB
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	oD = m.G5
	fo = Fn9297(m, dA)
	a = m.M
	if fo == 0 {
		nN = oD
		goto bb
	}
	T = fo
	goto a6
cY:
	cd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fp + 1
df:
	fq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fq + 1
dg:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto bi
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	br = dB
	ft = cd
	fu = b + 16
	fv = 1
	goto cZ
c0:
	oH = m.G5
	fD = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < fD {
		goto bj
	}
	oI = m.G5
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = fE
	if fE != 0 {
		goto bj
	}
	oJ = m.G5
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
bj:
	c = fx
	goto a5
bk:
	nI = 0
	as = nx
	at = ny
	au = nz
	av = nA
	aw = nI
	ax = nB
	ay = nC
	az = nI
	aA = nD
	aB = nE
	aC = nF
	aD = nG
	aE = nH
	goto c
c6:
	cf = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cf == 0 {
		nO = c
		nP = dy
		nQ = 198
		goto ba
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	if fJ != 0 {
		cg = fJ
		dC = -1
		d = cf
		goto bc
	}
	a5 = 0
	nx = c
	ny = b
	nz = a5
	nA = a5
	nB = j
	nC = 198
	nD = a5
	nE = cf
	nF = a5
	nG = a5
	nH = a5
	goto bk
bl:
	nx = c
	ny = b
	nz = u
	nA = t
	nB = j
	nC = nu
	nD = v
	nE = d
	nF = nv
	nG = w
	nH = nw
	goto bk
bm:
	nu = ns
	nv = A
	nw = nt
	goto bl
bn:
	ns = 199
	nt = 0
	goto bm
L:
	nr = 0
	as = c
	at = b
	au = u
	av = t
	aw = nr
	ax = j
	ay = eQ
	az = aJ
	aA = v
	aB = d
	aC = eR
	aD = w
	aE = nr
	goto c
bo:
	eQ = 200
	eR = A
	goto L
bp:
	eQ = 201
	eR = g
	goto L
bq:
	nq = 0
	eS = nf
	eT = ng
	eU = nh
	eV = ni
	eW = nq
	eX = nq
	eY = nj
	eZ = 201
	e0 = nk
	e1 = nl
	b5 = nm
	e2 = nn
	e3 = no
	bm = np
	goto bg
br:
	nf = c
	ng = b
	nh = u
	ni = t
	nj = j
	nk = aJ
	nl = v
	nm = d
	nn = g
	no = w
	np = 0
	goto bq
bs:
	nf = c
	ng = b
	nh = nc
	ni = nb
	nj = j
	nk = aJ
	nl = nd
	nm = d
	nn = g
	no = ne
	np = n
	goto bq
bt:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	as = c
	at = b
	au = p
	av = i
	aw = eP
	ax = j
	ay = 202
	az = eP
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
bu:
	as = c
	at = b
	au = l
	av = i
	aw = 0
	ax = j
	ay = 203
	az = aJ
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
i:
	m4 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	di = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = bb
	if di == 0 {
		goto M
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m5 {
		goto M
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m6
	if m6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m7 {
		goto N
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m8
	if m8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < m9 {
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = na
	if na != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eS = c
	eT = b
	eU = l
	eV = o
	eW = b1
	eX = b2
	eY = j
	eZ = b3
	e0 = b4
	e1 = k
	b5 = d
	e2 = g
	e3 = q
	bm = n
	goto bg
bv:
	b1 = m2
	b2 = c9
	b3 = m3
	b4 = 0
	goto i
dh:
	m2 = 0
	m3 = R
	goto bv
k:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto bw
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bw:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[126])))
	ai = Fn9276(m, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	ch = 0
	a7 = 223
	if ai == ch {
		aH = ch
		aI = a7
		goto f
	}
	oV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[127])))
	oW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if fU == 0 {
		goto di
	}
	oX = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ai, fT)
	a = m.M
	aF = oX
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	if aF == 0 {
		aH = ch
		aI = a7
		goto f
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fV {
		goto bx
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fW
	if fW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	oZ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[128])))
	o0 = m.G5
	if dH == o0 {
		goto dk
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	o2 = m.G11
	if fX == o2 {
		goto by
	}
	if o1&268435456 == 0 {
		goto by
	}
dk:
	o3 = m.Env.PyNumber_Remainder(m, dH, c)
	a = m.M
	aG = o3
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	if aG != 0 {
		goto dm
	}
	aH = ch
	aI = 224
f:
	f4 = 0
	dj = c
	a0 = b
	dk = E
	a1 = aH
	dl = w
	a2 = f4
	dm = t
	dn = j
	do = aI
	a3 = f4
	dp = u
	dq = v
	goto v
c7:
	fP = m.T0[cg].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if fP != 0 {
		A = fP
		a8 = D
		goto c9
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto k
	}
	oQ = m.G30
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = Fn9318(m, fQ, oR)
	a = m.M
	if oS != 0 {
		goto dn
	}
	nu = 198
	nv = E
	nw = 0
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(dF))) = fO + 1
	dG = dF
	goto be
c8:
	if fL <= D {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d+fK+D<<2)))
	fN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fN {
		dG = dE
		goto be
	}
	fO = fN
	dF = dE
	goto bd
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
di:
	oY = m.Env.PyObject_GetAttr(m, ai, fT)
	a = m.M
	aF = oY
	goto dj
by:
	o4 = m.Env.PyUnicode_Format(m, dH, c)
	a = m.M
	aG = o4
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	o5 = m.G63
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	bt = Fn9278(m, o6, b+20, -2147483646)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto bz
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fZ
	if fZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f0 {
		goto bA
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f1
	if f1 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bA:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	if bt == dI {
		aH = dI
		aI = a7
		goto f
	}
	bu = 0
	Fn9328(m, bt, bu, bu)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		aH = bu
		aI = a7
		goto f
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f3
	if f3 != 0 {
		aH = bu
		aI = a7
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aH = bu
	aI = a7
	goto f
da:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto do
	}
	o9 = m.G17
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, f9, pa)
	a = m.M
	if pb == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ga = Fn9297(m, dJ)
	a = m.M
	if ga == 0 {
		goto bn
	}
	U = ga
	goto bf
db:
	pf = m.Env.PyObject_GetAttr(m, U, gb)
	a = m.M
	ci = pf
	goto dc
dd:
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gf {
		goto bB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gg
	if gg != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bB:
	aJ = 0
	gh = Fn9418(m, A, ci)
	a = m.M
	if !(aJ <= gh) {
		eQ = gd
		eR = A
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gi = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < gi {
		goto bC
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = gj
	if gj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if gh != 0 {
		goto dp
	}
	g = A
dq:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	gC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[121])))
	dP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[129])))
	ps = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pr, dP, ps)
	a = m.M
	if bx == gB {
		goto dr
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gD {
		a9 = bx
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gD + 1
	a9 = bx
bD:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	pw = m.G51
	ba = Fn9278(m, pw, a6, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gH {
		goto bE
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gI
	if gI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bE:
	if ba == 0 {
		goto br
	}
	n = m.Env.PyObject_GetIter(m, ba)
	a = m.M
	if n == 0 {
		goto br
	}
	px = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(px)+112))
	if gJ == 0 {
		nb = t
		nc = u
		nd = v
		ne = w
		goto bs
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gK {
		goto bF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gL
	if gL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bF:
	i = t
	p = u
	r = v
	e = w
d:
	k = m.T0[gJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if k != 0 {
		goto ds
	}
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto dt
	}
	py = m.G30
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn9318(m, gM, pz)
	a = m.M
	if pA == 0 {
		nb = i
		nc = p
		nd = r
		ne = e
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		t = i
		u = p
		v = r
		D = a8
		E = g
		w = e
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gO
	if gO != 0 {
		t = i
		u = p
		v = r
		D = a8
		E = g
		w = e
		goto h
	}
	mO = i
	mP = p
	mQ = r
	mR = e
du:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = mO
	u = mP
	v = mQ
	D = a8
	E = g
	w = mR
	goto h
dp:
	gk = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[121])))
	dL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[124])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bw == 0 {
		goto dv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		V = bw
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gl + 1
	V = bw
bG:
	pl = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[130])))
	pm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gq == 0 {
		goto dw
	}
	pn = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, V, gp)
	a = m.M
	B = pn
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	gr = 200
	if B != 0 {
		goto dy
	}
	as = c
	at = b
	au = u
	av = t
	aw = V
	ax = j
	ay = gr
	az = aJ
	aA = v
	aB = d
	aC = A
	aD = w
	aE = 0
	goto c
dv:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dz
	}
	pi = m.G17
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, gm, pj)
	a = m.M
	if pk == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gn = Fn9297(m, dL)
	a = m.M
	if gn == 0 {
		goto bo
	}
	V = gn
	goto bG
dw:
	po = m.Env.PyObject_GetAttr(m, V, gp)
	a = m.M
	B = po
	goto dx
dy:
	gs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gs {
		goto bH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gt
	if gt != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bH:
	gu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gu {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gu + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	dM = m.Env.PyObject_VectorcallMethod(m, pq, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dM
	gv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gv {
		goto P
	}
	dN = gv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		gx = dN
		goto dB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gw {
		goto P
	}
	gx = gw
dB:
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	if dM == dO {
		ns = gr
		nt = dO
		goto bm
	}
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto bI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	g = dM
	goto dq
dr:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dC
	}
	pt = m.G17
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = m.Env.PyErr_GivenExceptionMatches(m, gE, pu)
	a = m.M
	if pv == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	gF = Fn9297(m, dP)
	a = m.M
	if gF == 0 {
		goto bp
	}
	a9 = gF
	goto bD
a:
	goto dh
bJ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = o
	p = l
	r = k
	e = q
	goto d
l:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dh = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = bb
	if dh == 0 {
		goto Q
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mW {
		goto Q
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mX
	if mX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		goto R
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mZ
	if mZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if h == 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < m0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = m1
	if m1 != 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	goto bJ
bK:
	mT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mT {
		goto l
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mU
	if mU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto l
bL:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = mS
	if eO == mS {
		goto l
	}
	dg = eO
	goto bK
bM:
	sp = *(*int32)(unsafe.Add(a, uint32(s)+88))
	eO = sp
	goto bL
bN:
	R = 218
	goto a
ds:
	if r == 0 {
		goto S
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gP {
		goto S
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gQ
	if gQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	gR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	if gS == 0 {
		goto dD
	}
	l = m.T0[gS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if l != 0 {
		goto dE
	}
	Fn9429(m)
	a = m.M
	goto bt
g:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c7 == k9 {
		goto T
	}
	la = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < la {
		goto T
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lb
	if lb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
T:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lc
	if ac == lc {
		goto U
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ld {
		goto U
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = le
	if le != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c8 == 0 {
		goto V
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lf {
		goto V
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lg
	if lg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
V:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	ep = *(*int32)(unsafe.Add(a, uint32(s)+88))
	rk = m.G78
	if ep == c9 {
		R = y
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(rk)))
	if aW != ao {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	dg = ep
	goto bK
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c6 == 0 {
		ac = al
		q = am
		y = an
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k7 {
		ac = al
		q = am
		y = an
		goto g
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k8
	if k8 != 0 {
		ac = al
		q = am
		y = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	ac = al
	q = am
	y = an
	goto g
bO:
	al = 0
	am = e
	an = hm
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	al = c2
	am = c3
	an = c5
	goto j
bP:
	pZ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[132])))
	p0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hl == 0 {
		goto dG
	}
	p1 = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, aL, hk)
	a = m.M
	F = p1
dH:
	hm = 205
	if F == 0 {
		goto bO
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hn {
		goto bQ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ho
	if ho != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	hp = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[121])))
	dX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[133])))
	p4 = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, p3, dX, p4)
	a = m.M
	if bA == 0 {
		goto dI
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	hs = bA
dK:
	p8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p9 = m.G28
	if p8 == p9 {
		goto dL
	}
	bB = F
	hx = -2147483645
	hy = 0
	hz = b + fK | 4
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hy
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qb
	qc = Fn9278(m, bB, hz, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qc
	ck = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ck == 0 {
		goto W
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hA {
		goto W
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hB
	if hB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hC {
		goto bR
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = hD
	if hD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hE {
		goto bS
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hF
	if hF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bS:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto bO
	}
	if e == 0 {
		goto X
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto X
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hI
	hJ = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[121])))
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[124])))
	qe = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, qd, d1, qe)
	a = m.M
	if bC == hI {
		goto dN
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hK {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hK + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	aM = bC
dP:
	qi = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[135])))
	qj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if hN == 0 {
		goto dQ
	}
	qk = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, aM, hM)
	a = m.M
	I = qk
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hO {
		goto bT
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hP
	if hP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bT:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hQ
	qm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qn = m.G28
	if qm == qn {
		goto dS
	}
	aj = hQ
	aN = I
	cl = -2147483646
	cm = a6
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qp
	bE = Fn9278(m, aN, cm, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	if aj == 0 {
		goto Z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hV {
		goto Z
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hW
	if hW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	hX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hX {
		goto bU
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hY
	if hY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bU:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ
	if bE == hZ {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h0 {
		goto bV
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h1
	if h1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bV:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	h2 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[121])))
	d6 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[124])))
	qr = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qq, d6, qr)
	a = m.M
	if bF == d5 {
		goto dT
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h3 {
		X = bF
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = h3 + 1
	X = bF
bW:
	qv = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[137])))
	qw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if h7 == 0 {
		goto dU
	}
	qx = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, X, h6)
	a = m.M
	J = qx
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	h8 = 210
	if J == 0 {
		x = X
		L = h8
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h9 {
		goto bX
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ia
	if ia != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	qz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qA = m.G28
	if qz == qA {
		goto dW
	}
	bd = 0
	ig = -2147483647
	bG = J
	ih = a6
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	bH = Fn9278(m, bG, ih, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	if bd == 0 {
		goto aa
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ii {
		goto aa
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ij
	if ij != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ik {
		goto bY
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = il
	if il != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bY:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	if bH == d7 {
		x = d7
		L = h8
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < im {
		goto bZ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = in
	if in != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bZ:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = io
	ip = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[121])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[124])))
	qC = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qB, d8, qC)
	a = m.M
	if bI == io {
		goto dY
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iq + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	aO = bI
d0:
	qG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[138])))
	qH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	it = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if it == 0 {
		goto d1
	}
	qI = m.T0[it].(func(*base.Module, int32, int32) int32)(m, aO, is)
	a = m.M
	K = qI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	iu = 212
	if K != 0 {
		goto d3
	}
	ac = 0
	q = H
	y = iu
	goto g
dD:
	pU = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pU
	pV = m.G1
	pW = m.G15
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, pV+26520, b)
	a = m.M
	goto bt
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if p == 0 {
		goto ab
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gT {
		goto ab
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gU
	if gU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gV
	gW = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[121])))
	dQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[124])))
	pC = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, pB, dQ, pC)
	a = m.M
	if by == gV {
		goto d4
	}
	gX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gX {
		W = by
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gX + 1
	W = by
b0:
	pG = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[130])))
	pH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if g1 == 0 {
		goto d5
	}
	pI = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, W, g0)
	a = m.M
	C = pI
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	g2 = 203
	if C != 0 {
		goto d7
	}
	as = c
	at = b
	au = l
	av = i
	aw = W
	ax = j
	ay = g2
	az = aJ
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
d4:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto d8
	}
	pD = m.G17
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, gY, pE)
	a = m.M
	if pF == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	gZ = Fn9297(m, dQ)
	a = m.M
	if gZ == 0 {
		goto bu
	}
	W = gZ
	goto b0
d5:
	pJ = m.Env.PyObject_GetAttr(m, W, g0)
	a = m.M
	C = pJ
	goto d6
d7:
	g3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g3 {
		goto b1
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g4
	if g4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b1:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g5 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = g5 + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	o = m.Env.PyObject_VectorcallMethod(m, pL, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g6 < 1073741824 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
ac:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha
	if o != 0 {
		goto eb
	}
	as = c
	at = b
	au = l
	av = i
	aw = ha
	ax = j
	ay = g2
	az = 0
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
ea:
	dR = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dR
	if dR == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g8 = dR
ed:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g9
	if g9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto ac
ec:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		goto ac
	}
	g8 = g7
	goto ed
eb:
	if i == 0 {
		goto ad
	}
	hb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dS = pM
ee:
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	if aK == 0 {
		goto ef
	}
	pN = m.G5
	if aK != pN {
		goto eg
	}
ef:
	hd = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if hd != 0 {
		dS = hd
		goto ee
	}
	dT = 0
	bb = dT
	f = dT
	h = dT
eh:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[121])))
	dV = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[124])))
	pQ = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, pP, dV, pQ)
	a = m.M
	if bz == hg {
		goto ei
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hi {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hi + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	aL = bz
	goto bP
eg:
	he = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < he {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = he + 1
ek:
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hf {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hf + 1
el:
	pO = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	bb = aK
	f = dU
	h = pO
	goto eh
ei:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto b2
	}
	pR = m.G17
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_GivenExceptionMatches(m, hj, pS)
	a = m.M
	if pT != 0 {
		goto em
	}
	c2 = 0
	c3 = e
	c4 = b + 72
	c5 = 205
	goto m
b2:
	dW = Fn9297(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	if dW != 0 {
		aL = dW
		goto bP
	}
	al = 0
	am = e
	an = 205
	goto j
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
dG:
	p2 = m.Env.PyObject_GetAttr(m, aL, hk)
	a = m.M
	F = p2
	goto dH
dI:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto b3
	}
	p5 = m.G17
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_GivenExceptionMatches(m, hr, p6)
	a = m.M
	if p7 != 0 {
		goto en
	}
	c2 = F
	c3 = e
	c4 = b + 72
	c5 = 205
	goto m
b3:
	dY = Fn9297(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if dY != 0 {
		hs = dY
		goto dK
	}
	al = F
	am = e
	an = hm
	goto j
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
dL:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	dZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ht {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ht + 1
eo:
	hu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hu {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hu + 1
ep:
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto b4
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b4:
	bB = dZ
	hx = 4
	hy = cj
	hz = b + 16
	goto dM
b:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cN == aV {
		goto ae
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto ae
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ae:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j3
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO == j3 {
		goto af
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < j4 {
		goto af
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = j5
	if j5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
af:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	if x == j6 {
		goto ag
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < j7 {
		goto ag
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = j8
	if j8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP == 0 {
		goto ah
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j9 {
		goto ah
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ka
	if ka != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ah:
	kb = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(kb)))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(kb))) = q5
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kc
	if aa == kc {
		goto eq
	}
	q6 = m.G5
	if aa != q6 {
		goto er
	}
eq:
	kd = 0
	if aa == kd {
		goto ai
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ke {
		goto ai
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kf
	if kf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	ki = 0
	N = ki
	O = ki
	cQ = kd
es:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	Fn9285(m, bi, b+44, b+48, b+52)
	a = m.M
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kj
	kk = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[121])))
	el = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[124])))
	q8 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, q7, el, q8)
	a = m.M
	if bS == kj {
		goto et
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kl {
		ab = bS
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kl + 1
	ab = bS
b5:
	rc = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[138])))
	rd = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if kp == 0 {
		goto eu
	}
	re = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, ab, ko)
	a = m.M
	P = re
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if P == 0 {
		bl = ab
		goto aj
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kq {
		goto b6
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kr
	if kr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	rg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	rh = m.G28
	if rg == rh {
		goto ew
	}
	bj = 0
	bT = P
	kw = -2147483647
	kx = a6
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bU = Fn9278(m, bT, kx, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	if bj == 0 {
		goto ak
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ky {
		goto ak
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kz
	if kz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto b7
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b7:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	if bU == em {
		bl = em
		goto aj
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto b8
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b8:
	kE = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = cQ
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kF
	if cT == kF {
		goto al
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kG {
		goto al
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kH
	if kH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
al:
	if O == 0 {
		goto am
	}
	kI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kI {
		goto am
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kJ
	if kJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if N == 0 {
		goto an
	}
	kK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kK {
		goto an
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kL
	if kL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cV == 0 {
		goto b9
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	if ri == bk {
		goto b9
	}
	rj = m.Env.PyException_SetTraceback(m, cV, bk)
	a = m.M
b9:
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = cV
	if cW == 0 {
		goto ao
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kM {
		goto ao
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kN
	if kN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ao:
	if cU == 0 {
		goto ap
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ap:
	if bk == 0 {
		goto aq
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kQ {
		goto aq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kR
	if kR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aq:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = en
	bV = en
	bW = L
o:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eo
	c2 = bV
	c3 = H
	c4 = b + 64
	c5 = bW
	goto m
n:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == aQ {
		goto ar
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iU {
		goto ar
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iV
	if iV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ar:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iW
	ct = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ct == iW {
		goto as
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iX {
		goto as
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iY
	if iY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
as:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iZ
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cu == iZ {
		goto at
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i0 {
		goto at
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i1
	if i1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
at:
	i2 = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3
	if Y == i3 {
		goto ey
	}
	qM = m.G5
	if Y != qM {
		goto ez
	}
ey:
	i4 = 0
	if Y == i4 {
		goto au
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i5 {
		goto au
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i6
	if i6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	i9 = 0
	bM = i9
	bN = i9
	bO = i4
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	Fn9285(m, bf, b+64, b+60, b+56)
	a = m.M
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ja
	jb = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[121])))
	ef = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[124])))
	qO = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qN, ef, qO)
	a = m.M
	if bP == ja {
		goto eB
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jc {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jc + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	aR = bP
eD:
	qS = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[137])))
	qT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if jf == 0 {
		goto eE
	}
	qU = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aR, je)
	a = m.M
	Z = qU
eF:
	if Z == 0 {
		aT = bM
		aU = bN
		cH = bO
		goto av
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jg {
		goto ca
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jh
	if jh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ji
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qX = m.G28
	if qW == qX {
		goto eG
	}
	aS = Z
	cv = ji
	cw = -2147483647
	cx = a6
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	qY = Fn9278(m, aS, cx, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qY
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy == 0 {
		goto ax
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jn {
		goto ax
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jo
	if jo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jp {
		goto cb
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jq
	if jq != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cb:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cz != 0 {
		goto eH
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT = qZ
	aU = q1
	cH = q0
av:
	jJ = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = cH
	if cI == 0 {
		goto ay
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jK {
		goto ay
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jL
	if jL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ay:
	if aU == 0 {
		goto az
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto az
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jN
	if jN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	if aT == 0 {
		goto aA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jO {
		goto aA
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jP
	if jP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ == 0 {
		goto aB
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jQ {
		goto aB
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jR
	if jR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aB:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jS
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cK == jS {
		goto aC
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jT {
		goto aC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jU
	if jU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aC:
	cL = 0
	jV = 210
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cM == cL {
		x = cL
		L = jV
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jW {
		x = cL
		L = jV
		goto b
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jX
	jY = 210
	if jX != 0 {
		x = cL
		L = jY
		goto b
	}
	jZ = cM
	j0 = jY
eI:
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
	x = 0
	L = j0
	goto b
dN:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto cc
	}
	qf = m.G17
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, hL, qg)
	a = m.M
	if qh != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto n
cc:
	d2 = Fn9297(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	if d2 == 0 {
		goto n
	}
	aM = d2
	goto dP
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
dQ:
	ql = m.Env.PyObject_GetAttr(m, aM, hM)
	a = m.M
	I = ql
	goto dR
dS:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hR {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hR + 1
eK:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hS {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hS + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	d3 = 3
	d4 = b + 16
	hT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hT {
		aj = bD
		aN = bc
		cl = d3
		cm = d4
		goto Y
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hU
	if hU != 0 {
		aj = bD
		aN = bc
		cl = d3
		cm = d4
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aj = bD
	aN = bc
	cl = d3
	cm = d4
	goto Y
cd:
	x = 0
	L = 210
	goto b
dT:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto eM
	}
	qs = m.G17
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, h4, qt)
	a = m.M
	if qu == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	h5 = Fn9297(m, d6)
	a = m.M
	if h5 == 0 {
		goto cd
	}
	X = h5
	goto bW
dU:
	qy = m.Env.PyObject_GetAttr(m, X, h6)
	a = m.M
	J = qy
	goto dV
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ib {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ib + 1
eN:
	ic = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ic {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ic + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	id = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < id {
		goto ce
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ie
	if ie != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ce:
	bd = cn
	ig = 2
	bG = co
	ih = b + 16
	goto dX
dY:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto cf
	}
	qD = m.G17
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, ir, qE)
	a = m.M
	if qF != 0 {
		goto eP
	}
	c2 = 0
	c3 = H
	c4 = b + 72
	c5 = 212
	goto m
cf:
	d9 = Fn9297(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
	if d9 != 0 {
		aO = d9
		goto d0
	}
	al = 0
	am = H
	an = 212
	goto j
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cf
d1:
	qJ = m.Env.PyObject_GetAttr(m, aO, is)
	a = m.M
	K = qJ
	goto d2
d3:
	iv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iv {
		goto cg
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iw
	if iw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cg:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ix
	qK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qL = m.G28
	if qK == qL {
		goto eQ
	}
	ak = ix
	aP = K
	cp = -2147483647
	cq = a6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	bK = Fn9278(m, aP, cq, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	if ak == 0 {
		goto aE
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iC {
		goto aE
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iD
	if iD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto ch
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ch:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	if bK == ec {
		ac = ec
		q = H
		y = iu
		goto g
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iG {
		goto ci
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iH
	if iH != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iI {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iI + 1
eR:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto cj
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	if iK != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cj:
	iL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iL {
		goto ck
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iM
	if iM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ck:
	iN = *(*int32)(unsafe.Add(a, uint32(s)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bb
	if cr == 0 {
		goto aF
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iO {
		goto aF
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iP
	if iP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aF:
	if f == 0 {
		goto aG
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iQ {
		goto aG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iR
	if iR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if h == 0 {
		goto aH
	}
	iS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	du = c
	n8 = b
	b6 = g
	b7 = H
	b8 = o
	b9 = j
	ca = l
	cb = k
	n9 = g
	goto cW
eQ:
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iy {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iy + 1
eS:
	iz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iz {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iz + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ea = 2
	eb = b + 16
	iA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iA {
		ak = bJ
		aP = be
		cp = ea
		cq = eb
		goto aD
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iB
	if iB != 0 {
		ak = bJ
		aP = be
		cp = ea
		cq = eb
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ak = bJ
	aP = be
	cp = ea
	cq = eb
	goto aD
ez:
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i7 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = i7 + 1
eU:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bL != 0 {
		goto eV
	}
	ee = 0
cl:
	bM = ee
	bN = ed
	bO = Y
	goto eA
eV:
	i8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i8 {
		ee = bL
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = i8 + 1
	ee = bL
	goto cl
eB:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto cm
	}
	qP = m.G17
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_GivenExceptionMatches(m, jd, qQ)
	a = m.M
	if qR != 0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aT = bM
	aU = bN
	cH = bO
	goto av
cm:
	eg = Fn9297(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	if eg == 0 {
		aT = bM
		aU = bN
		cH = bO
		goto av
	}
	aR = eg
	goto eD
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cm
eE:
	qV = m.Env.PyObject_GetAttr(m, aR, je)
	a = m.M
	Z = qV
	goto eF
eG:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jj {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = jj + 1
eX:
	jk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jk {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jk + 1
eY:
	eh = 2
	ei = b + 16
	jl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jl {
		aS = bQ
		cv = bg
		cw = eh
		cx = ei
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jm
	if jm != 0 {
		aS = bQ
		cv = bg
		cw = eh
		cx = ei
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aS = bQ
	cv = bg
	cw = eh
	cx = ei
	goto aw
eH:
	jr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jr {
		goto cn
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = js
	if js != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cn:
	jt = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jt)))
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(jt))) = q2
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ju
	cB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == ju {
		goto aI
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jv {
		goto aI
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jw
	if jw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aI:
	if cC == 0 {
		goto aJ
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jx {
		goto aJ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jy
	if jy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aJ:
	if cB == 0 {
		goto aK
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jz {
		goto aK
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jA
	if jA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE == 0 {
		goto co
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	if q3 == bh {
		goto co
	}
	q4 = m.Env.PyException_SetTraceback(m, cE, bh)
	a = m.M
co:
	cF = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = cE
	if cF == 0 {
		goto aL
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jB {
		goto aL
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jC
	if jC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aL:
	if cD == 0 {
		goto aM
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jD {
		goto aM
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jE
	if jE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aM:
	cG = 0
	jF = 208
	if bh == cG {
		x = cG
		L = jF
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jG {
		x = cG
		L = jF
		goto b
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jH
	jI = 208
	if jH != 0 {
		x = cG
		L = jI
		goto b
	}
	jZ = bh
	j0 = jI
	goto eI
er:
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < kg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = kg + 1
eZ:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bR != 0 {
		goto e0
	}
	ek = 0
cp:
	N = ek
	O = ej
	cQ = aa
	goto es
e0:
	kh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kh {
		ek = bR
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kh + 1
	ek = bR
	goto cp
aj:
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = cQ
	if cX == 0 {
		goto aN
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kT {
		goto aN
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kU
	if kU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aN:
	if O == 0 {
		goto aO
	}
	kV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kV {
		goto aO
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kW
	if kW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	if N == 0 {
		goto aP
	}
	kX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kX {
		goto aP
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kY
	if kY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aP:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cY == 0 {
		goto aQ
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kZ {
		goto aQ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = k0
	if k0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aQ:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cZ == k1 {
		goto aR
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < k2 {
		goto aR
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k3
	if k3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aR:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k4
	c0 = 212
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c1 == k4 {
		bV = bl
		bW = c0
		goto o
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k5 {
		bV = bl
		bW = c0
		goto o
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k6
	if k6 != 0 {
		bV = bl
		bW = c0
		goto o
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	bV = bl
	bW = c0
	goto o
cq:
	bl = 0
	goto aj
et:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km == 0 {
		goto e1
	}
	q9 = m.G17
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, km, ra)
	a = m.M
	if rb == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e1:
	kn = Fn9297(m, el)
	a = m.M
	if kn == 0 {
		goto cq
	}
	ab = kn
	goto b5
eu:
	rf = m.Env.PyObject_GetAttr(m, ab, ko)
	a = m.M
	P = rf
	goto ev
ew:
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ks {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ks + 1
e2:
	kt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kt {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kt + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	ku = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ku {
		goto cr
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kv
	if kv != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cr:
	bj = cR
	bT = cS
	kw = 2
	kx = b + 16
	goto ex
dF:
	rl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(rl)+84))
	if lh&67108864 == 0 {
		goto e4
	}
	rm = Fn9302(m, aW, ao)
	a = m.M
	et = rm
cs:
	lm = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if et == 0 {
		eu = lm
		goto ct
	}
	eO = lm
	goto bL
ct:
	rv = m.G67
	if eu == 0 {
		R = y
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(rv)))
	if aX == ap {
		goto aS
	}
	rw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(rw)+84))
	if ln&67108864 == 0 {
		goto e5
	}
	rx = Fn9302(m, aX, ap)
	a = m.M
	ey = rx
cu:
	if ey == 0 {
		goto aT
	}
aS:
	da = m.G1
	Fn9284(m, da+30412, y, da+2460)
	a = m.M
	Fn9285(m, s, b+76, b+72, b+68)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[121])))
	ez = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[124])))
	rG = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, rF, ez, rG)
	a = m.M
	if bX == 0 {
		goto e6
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ls {
		ad = bX
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ls + 1
	ad = bX
cv:
	rK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[140])))
	rL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(rL)+72))
	if lw == 0 {
		goto e7
	}
	rM = m.T0[lw].(func(*base.Module, int32, int32) int32)(m, ad, lv)
	a = m.M
	z = rM
e8:
	aq = 218
	if z != 0 {
		goto e9
	}
	lx = 0
	b1 = lx
	b2 = ad
	b3 = aq
	b4 = lx
	goto i
cw:
	ru = *(*int32)(unsafe.Add(a, uint32(s)+88))
	eu = ru
	goto ct
e4:
	rn = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto p
	}
	if -1 < lh {
		goto p
	}
	rp = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if rp&1073741824 == 0 {
		goto p
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if rq&64 == 0 {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if eq == 0 {
		goto fa
	}
	li = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	if li < 1 {
		goto cw
	}
	er = eq + 16
	lj = li
fb:
	rr = *(*int32)(unsafe.Add(a, uint32(er)))
	if rr == ao {
		goto bM
	}
	lk = lj + -1
	if lk == 0 {
		goto cw
	}
	er = er + 4
	lj = lk
	goto fb
fc:
	rt = m.G20
	et = base.B2i32(ao == rt)
	goto cs
p:
	rs = m.Env.PyErr_GivenExceptionMatches(m, aW, ao)
	a = m.M
	et = rs
	goto cs
fa:
	es = aW
fd:
	if es == 0 {
		goto fc
	}
	ll = *(*int32)(unsafe.Add(a, uint32(es)+128))
	if ll == ao {
		goto bM
	}
	es = ll
	goto fd
e:
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(s)+92))
	df = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = bb
	if df == mE {
		goto aU
	}
	mG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mG {
		goto aU
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mH
	if mH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aU:
	if f == 0 {
		goto aV
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mI {
		goto aV
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mJ
	if mJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	if h == 0 {
		goto aW
	}
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mK {
		goto aW
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mL
	if mL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	mM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mM {
		t = o
		u = l
		v = k
		D = a8
		E = g
		w = q
		goto h
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mN
	if mN != 0 {
		t = o
		u = l
		v = k
		D = a8
		E = g
		w = q
		goto h
	}
	mO = o
	mP = l
	mQ = k
	mR = q
	goto du
cx:
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
	aZ = mC
	goto e
cy:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mt = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < mt {
		goto cz
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = mu
	if mu != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mv = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < mv {
		goto cA
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = mw
	if mw != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cA:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mx
	my = b + 68
	de = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if de == mx {
		aZ = my
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mz {
		aZ = my
		goto e
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mA
	mB = b + 68
	if mA != 0 {
		aZ = mB
		goto e
	}
	mC = mB
	mD = de
	goto cx
cB:
	mc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mc {
		goto cC
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = md
	if md != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cC:
	if mb == 0 {
		goto cy
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	me = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < me {
		goto cD
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = mf
	if mf != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mg {
		goto cE
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mh
	if mh != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cE:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mi
	dc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc == mi {
		goto aX
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mj {
		goto aX
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mk
	if mk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aX:
	ml = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = bb
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	if dd == mm {
		goto aY
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mn {
		goto aY
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mo
	if mo != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aY:
	if f == 0 {
		goto aZ
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mp {
		goto aZ
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mq
	if mq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	if h == 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	mr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mr {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ms
	if ms != 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	goto bJ
aT:
	sf = m.G55
	lU = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if lU == 0 {
		R = y
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(sf)))
	if aY == ar {
		goto a0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(sg)+84))
	if lV&67108864 == 0 {
		goto fe
	}
	sh = Fn9302(m, aY, ar)
	a = m.M
	eH = sh
cF:
	if eH == 0 {
		R = y
		goto a
	}
a0:
	l1 = m.G1
	Fn9284(m, l1+30412, y, l1+2460)
	a = m.M
	Fn9285(m, s, b+68, b+72, b+76)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < l2 {
		goto cG
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = l3
	if l3 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < l4 {
		goto cH
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l5
	if l5 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cH:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	l7 = b + 76
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if db == l6 {
		aZ = l7
		goto e
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < l8 {
		aZ = l7
		goto e
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = l9
	ma = b + 76
	if l9 != 0 {
		aZ = ma
		goto e
	}
	mC = ma
	mD = db
	goto cx
e5:
	ry = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto q
	}
	if -1 < ln {
		goto q
	}
	rA = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if rA&1073741824 == 0 {
		goto q
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if rB&64 == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if ev == 0 {
		goto ff
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if lo < 1 {
		goto aT
	}
	ew = ev + 16
	lp = lo
fg:
	rC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if rC == ap {
		goto aS
	}
	lq = lp + -1
	if lq == 0 {
		goto aT
	}
	ew = ew + 4
	lp = lq
	goto fg
q:
	rE = m.Env.PyErr_GivenExceptionMatches(m, aX, ap)
	a = m.M
	ey = rE
	goto cu
ff:
	ex = aX
fh:
	if ex == 0 {
		goto fi
	}
	lr = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if lr != ap {
		ex = lr
		goto fh
	}
	goto aS
fi:
	rD = m.G20
	ey = base.B2i32(ap == rD)
	goto cu
e6:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto fj
	}
	rH = m.G17
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_GivenExceptionMatches(m, lt, rI)
	a = m.M
	if rJ == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	lu = Fn9297(m, ez)
	a = m.M
	if lu == 0 {
		goto bN
	}
	ad = lu
	goto cv
e7:
	rN = m.Env.PyObject_GetAttr(m, ad, lv)
	a = m.M
	z = rN
	goto e8
e9:
	ly = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ly {
		goto cI
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lz
	if lz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cI:
	rO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[141])))
	rP = m.G5
	if bY != rP {
		goto fk
	}
	rQ = m.G5
	if z != rQ {
		goto r
	}
	bZ = 1
s:
	lD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lD {
		goto cJ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lE
	if lE != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cJ:
	if bZ == 0 {
		goto cy
	}
	lF = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[121])))
	eC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[124])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eC, r1)
	a = m.M
	if b0 == 0 {
		goto fl
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lG {
		af = b0
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lG + 1
	af = b0
cK:
	r5 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[130])))
	r6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if lK == 0 {
		goto fm
	}
	r7 = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, af, lJ)
	a = m.M
	G = r7
fn:
	if G == 0 {
		m2 = af
		m3 = aq
		goto bv
	}
	lL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lL {
		goto cL
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lM
	if lM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cL:
	lN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lN {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = lN + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Q = m.Env.PyObject_VectorcallMethod(m, sa, b+16, int32(-2147483646), int32(0))
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lO {
		goto a1
	}
	eD = lO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		lQ = eD
		goto fp
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lP {
		goto a1
	}
	lQ = lP
fp:
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lR
	if lR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a1:
	if Q == 0 {
		R = aq
		goto a
	}
	sb = m.G23
	if Q == sb {
		goto cM
	}
	sc = m.G24
	if Q == sc {
		goto cM
	}
	sd = m.G5
	if Q != sd {
		goto fq
	}
cM:
	se = m.G23
	mb = base.B2i32(Q == se)
	goto cB
fr:
	rZ = m.Env.PyUnicode_Equal(m, z, bY)
	a = m.M
	bZ = base.B2i32(rZ != 0)
	goto s
r:
	ae = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	if ae != 0 {
		goto fs
	}
	b1 = 0
	b2 = c9
	b3 = aq
	b4 = z
	goto i
fk:
	eA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rR = m.G22
	if eA == rR {
		goto r
	}
	rS = m.G25
	if eA != rS {
		goto ft
	}
	if z != bY {
		goto r
	}
	bZ = 1
	goto s
ft:
	rT = m.G11
	if eA != rT {
		goto r
	}
	if z != bY {
		goto fr
	}
	bZ = 1
	goto s
fs:
	rU = m.G23
	if ae == rU {
		goto cN
	}
	rV = m.G24
	if ae == rV {
		goto cN
	}
	rW = m.G5
	if ae != rW {
		goto fu
	}
cN:
	rX = m.G23
	eB = base.B2i32(ae == rX)
fv:
	lA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lA {
		goto cO
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lB
	if lB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cO:
	lC = 0
	if lC <= eB {
		bZ = eB
		goto s
	}
	b1 = lC
	b2 = 0
	b3 = aq
	b4 = z
	goto i
fu:
	rY = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	eB = rY
	goto fv
fl:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto fw
	}
	r2 = m.G17
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, lH, r3)
	a = m.M
	if r4 == 0 {
		R = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fw:
	lI = Fn9297(m, eC)
	a = m.M
	if lI == 0 {
		R = aq
		goto a
	}
	af = lI
	goto cK
fm:
	r8 = m.Env.PyObject_GetAttr(m, af, lJ)
	a = m.M
	G = r8
	goto fn
fq:
	lS = 0
	lT = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if lS <= lT {
		mb = lT
		goto cB
	}
	b1 = lS
	b2 = 0
	b3 = aq
	b4 = Q
	goto i
fe:
	si = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+84))
	if -1 < sj {
		goto t
	}
	if -1 < lV {
		goto t
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if sk&1073741824 == 0 {
		goto t
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if sl&64 == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aY)+172))
	if eE == 0 {
		goto fx
	}
	lW = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if lW < 1 {
		R = y
		goto a
	}
	eF = eE + 16
	lX = lW
fy:
	sm = *(*int32)(unsafe.Add(a, uint32(eF)))
	if sm == ar {
		goto a0
	}
	lY = lX + -1
	if lY == 0 {
		R = y
		goto a
	}
	eF = eF + 4
	lX = lY
	goto fy
t:
	so = m.Env.PyErr_GivenExceptionMatches(m, aY, ar)
	a = m.M
	eH = so
	goto cF
fx:
	eG = aY
fz:
	if eG == 0 {
		goto fA
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if lZ != ar {
		eG = lZ
		goto fz
	}
	goto a0
fA:
	sn = m.G20
	eH = base.B2i32(ar == sn)
	goto cF
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l7, c, d1, l8, d2, l9, d3, ma, mb, v, d4, d5, h, d6, d7, cA int32
	var cB, cC, d8, t, d9, g, j, i, k, ea, mc, cD, md, aZ, eb, ec int32
	var me, mf, mg, ed, x, mh, mi, cb, a0, ee, ef, eg, eh, mj, ei, cE int32
	var mk, ej, ek, el, aj, a1, a2, em, u, en, eo, ep, eq, er, es, et int32
	var ml, mm, eu, ev, cc, ew, mn, ex, cF, ey, ez, a3, mo, mp, mq, mr int32
	var cG, eA, eB, eC, ms, mt, mu, cd, eD, cH, eE, eF, cI, eG, a4, a5 int32
	var eH, eI, w, eJ, eK, mv, cJ, Y, a6, mw, mx, eL, eM, eN, eO, eP int32
	var b, d, eQ, eR, eS, eT, my, mz, mA, mB, eU, eV, eW, mC, ce, mD int32
	var mE, mF, eX, mG, eY, eZ, mH, mI, mJ, mK, e0, e1, mL, e2, e3, mM int32
	var e4, mN, e5, mO, e6, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cK int32
	var mZ, e7, m0, e8, e9, fa, m1, fb, fc, m2, m3, fd, m4, fe, ff, m5 int32
	var m6, fg, m7, fh, fi, m8, m9, fj, fk, na, fl, nb, fm, nc, fn, nd int32
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, y, fo, nn, cL, no, a7, fp int32
	var fq, np, nq, nr, fr, J, ns, nt, cM, cN, fs, ft, fu, fv, a8, aG int32
	var fw, fx, l, fy, fz, fA, fB, fC, fD, nu, nv, fE, nw, cO, nx, a9 int32
	var fF, fG, ny, nz, nA, fH, K, nB, fI, nC, fJ, nD, nE, L, fK, fL int32
	var nF, nG, cP, cQ, fM, fN, fO, fP, fQ, ba, aH, fR, z, fS, fT, fU int32
	var fV, nH, nI, nJ, nK, fW, fX, nL, cR, nM, bb, fY, fZ, nN, nO, nP int32
	var nQ, nR, f0, ak, f1, nS, f2, f3, nT, nU, f4, nV, nW, nX, bc, nY int32
	var Z, nZ, n0, cS, cT, f5, f6, f7, f8, bd, f9, ga, cU, n1, n2, be int32
	var gb, gc, n3, gd, ge, n4, gf, n5, n6, n7, n8, n9, oa, gg, ob, cV int32
	var oc, bf, gh, gi, od, oe, of, og, oh, gj, A, gk, oi, cW, oj, bg int32
	var gl, gm, ok, ol, om, on, oo, gn, al, op, gp, oq, gq, or, os, aI int32
	var ot, ou, ov, cX, cY, gr, gs, gt, gu, bh, gv, aJ, gw, cf, gx, gy int32
	var gz, gA, gB, gC, gD, gE, ow, gF, ox, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, oy, oz, gP, bi, oA, oB, aa, oC, oD, cZ, c0, gQ, gR, gS int32
	var gT, bj, gU, gV, c1, oE, oF, bk, gW, gX, gY, gZ, g0, oG, oH, oI int32
	var oJ, g1, oK, g2, oL, oM, am, c2, cg, g3, g4, g5, g6, g7, oN, c3 int32
	var oO, bl, g8, g9, oP, oQ, oR, ha, N, oS, hb, oT, hc, oU, oV, O int32
	var hd, he, oW, oX, c4, c5, hf, hg, hh, hi, hj, bm, aK, hk, B, hl int32
	var hm, hn, ho, oY, oZ, o0, o1, hp, hq, hr, hs, ht, o2, o3, hu, bn int32
	var o4, o5, ab, o6, o7, c6, c7, hv, hw, hx, hy, bo, hz, hA, c8, o8 int32
	var o9, bp, hB, hC, hD, hE, hF, pa, pb, pc, pd, hG, pe, hH, pf, pg int32
	var an, c9, ch, hI, hJ, hK, hL, hM, ph, da, pi, bq, hN, hO, pj, pk int32
	var pl, hP, P, pm, hQ, pn, hR, po, pp, Q, hS, hT, pq, pr, db, dc int32
	var hU, hV, hW, hX, hY, br, aL, hZ, C, h0, h1, h2, h3, ps, pt, pu int32
	var pv, h4, h5, h6, h7, h8, pw, px, h9, bs, py, pz, ac, pA, pB, dd int32
	var de, ia, ib, ic, id, bt, ie, ig, df, pC, pD, bu, ih, ii, ij, ik int32
	var il, pE, pF, pG, pH, im, pI, in, pJ, pK, ao, dg, ci, io, ip, iq int32
	var ir, is, pL, dh, pM, bv, it, iu, pN, pO, pP, iv, R, pQ, iw, pR int32
	var ix, pS, pT, S, iy, iz, pU, pV, di, dj, iA, iB, iC, iD, iE, bw int32
	var aM, iF, D, iG, iH, iI, iJ, pW, pX, pY, pZ, iK, iL, iM, iN, iO int32
	var p0, p1, iP, bx, p2, p3, ad, p4, p5, dk, dl, iQ, iR, iS, iT, by int32
	var iU, iV, dm, p6, p7, bz, iW, iX, iY, iZ, i0, p8, p9, qa, qb, i1 int32
	var qc, i2, qd, qe, ap, dn, cj, i3, i4, i5, i6, i7, qf, do, qg, bA int32
	var i8, i9, qh, qi, qj, ja, T, qk, jb, ql, jc, qm, qn, U, jd, je int32
	var qo, qp, dp, dq, jf, jg, jh, ji, jj, bB, aN, jk, E, jl, jm, jn int32
	var jo, qq, qr, qs, qt, jp, jq, jr, js, jt, qu, qv, ju, bC, qw, qx int32
	var ae, qy, qz, dr, ds, jv, jw, jx, jy, bD, jz, jA, dt, qA, qB, bE int32
	var jB, jC, jD, jE, jF, qC, qD, qE, qF, jG, qG, jH, qH, qI, aq, du int32
	var ck, jI, jJ, jK, jL, jM, qJ, dv, qK, bF, jN, jO, qL, qM, qN, jP int32
	var F, qO, jQ, qP, jR, qQ, qR, V, cl, jS, qS, qT, dw, dx, jT, jU int32
	var jV, jW, jX, bG, jY, aO, G, jZ, j0, j1, j2, qU, qV, qW, qX, j3 int32
	var j4, dy, j5, j6, j7, j8, qY, qZ, j9, bH, q0, q1, af, q2, q3, dz int32
	var dA, ka, kb, kc, kd, bI, ke, kf, dB, q4, q5, bJ, kg, kh, ki, kj int32
	var kk, q6, q7, q8, q9, ra, cm, kl, km, rb, rc, ag, rd, kn, re, ko int32
	var rf, rg, W, kp, kq, rh, ri, dC, dD, kr, ks, kt, ku, kv, bK, kw int32
	var dE, H, kx, ky, rj, rk, rl, rm, kz, kA, kB, kC, kD, rn, ro, kE int32
	var bL, rp, rq, ah, rr, rs, dF, dG, kF, kG, kH, kI, bM, kJ, kK, dH int32
	var rt, ru, bN, kL, kM, kN, kO, kP, rv, rw, rx, ry, rz, cn, kQ, kR int32
	var rA, rB, bO, kS, kT, rC, rD, kU, bP, rE, rF, ai, rG, rH, dI, dJ int32
	var kV, kW, kX, kY, bQ, kZ, k0, dK, rI, rJ, bR, k1, k2, k3, k4, k5 int32
	var rK, rL, rM, rN, rO, co, k6, k7, dL, I, k8, rP, dM, rQ, bS, k9 int32
	var la, rR, rS, rT, lb, X, rU, rV, dN, dO, lc, ld, le, lf, aP, bT int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, lp, cp, cq, cr, lq, lr, ls int32
	var dP, dQ, dR, dS, dT, bU, dU, lt, lu, aQ, aR, aS, cs, ct, e, f int32
	var dV, bV, rW, dW, cu, dX, lv, ar, as, at, au, lw, lx, ly, dY, lz int32
	var rX, lA, lB, rY, rZ, r0, bW, bX, bY, bZ, b0, b1, aT, aU, aV, aW int32
	var aX, aY, lC, lD, av, aw, ax, ay, az, aA, lE, lF, lG, lH, lI, lJ int32
	var lK, lL, aB, aC, aD, aE, aF, cv, cw, cx, cy, cz, lM, lN, b2, b3 int32
	var b4, b5, n, o, p, q, r, s, lO, b6, b7, lP, b8, b9, ca, lQ int32
	var lR, lS, lT, lU, lV, lW, lX, lY, lZ, l3, l4 int32
	var r1, r2, l5, dZ, r3, l6, d0, r4 float64
	_, _, _, _, _ = mr, mu, mX, nl, r0
	l7 = m.G0
	c = l7 - 96
	m.G0 = c
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1 + 1
bU:
	l8 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[143])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if d3 == 0 {
		goto bV
	}
	ma = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, l1, d2)
	a = m.M
	v = ma
bW:
	if v != 0 {
		goto bX
	}
	d4 = 0
	cA = 460
	cB = d4
	cC = d4
Z:
	d8 = 0
	n = l0
	o = cA
	p = d8
	q = cB
	r = cC
	s = d8
b:
	lO = m.G1
	Fn10078(m, lO+38798, o, lO+1982)
	a = m.M
	b6 = n
	b7 = p
	lP = 0
	b8 = q
	b9 = r
	ca = s
bY:
	if v == 0 {
		goto s
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < lQ {
		goto s
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lR
	if lR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if b8 == 0 {
		goto t
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lS {
		goto t
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lT
	if lT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
t:
	if b9 == 0 {
		goto u
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lU {
		goto u
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lV
	if lV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
u:
	if b7 == 0 {
		goto v
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lW {
		goto v
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lX
	if lX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
v:
	if ca == 0 {
		goto w
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lY {
		goto w
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lZ
	if lZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
w:
	if b6 == 0 {
		goto x
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < l3 {
		goto x
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = l4
	if l4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
x:
	m.G0 = c + 96
	return lP
bV:
	mb = m.Env.PyObject_GetAttr(m, l1, d2)
	a = m.M
	v = mb
	goto bW
bZ:
	t = c + 84
	d9 = 0
	g = d7
	j = l0
	i = d9
	k = d9
c:
	ea = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[144])))
	cD = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[145])))
	md = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mc, cD, md)
	a = m.M
	if aZ == 0 {
		goto b0
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		x = aZ
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
	x = aZ
aa:
	mh = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mi = m.G28
	if mh != mi {
		goto b1
	}
	cb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ee + 1
b2:
	ef = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ef + 1
b3:
	eg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eg {
		goto ab
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eh
	if eh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a0
	mj = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[146])))
	if ei == 0 {
		goto b4
	}
	ek = 2
	el = c + 80
	aj = ei
	a1 = cb
	a2 = a0
b5:
	em = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = em + 1
b6:
	u = m.Env.PyObject_Vectorcall(m, a1, el, ek, aj)
	a = m.M
	if a2 == 0 {
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < en {
		goto y
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eo
	if eo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	er = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < er {
		goto ad
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = es
	if es != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ad:
	if u == 0 {
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ml = m.G29
	if et == ml {
		goto b7
	}
	mm = m.G12
	if et != mm {
		goto b8
	}
	eu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if eu != 2 {
		a3 = eu
		goto ae
	}
	ev = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ew {
		ex = ev
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = ew + 1
	mn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ex = mn
b9:
	cF = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ey <= 1073741823 {
		eF = cc
		cI = cF
		eG = ey
		goto af
	}
	a4 = cc
	a5 = cF
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		b = a4
		d = a5
		goto l
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI == 0 {
		eN = a4
		eO = u
		eP = a5
		goto ah
	}
	b = a4
	d = a5
l:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto ai
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	if k == 0 {
		goto A
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	if eT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	my = m.G23
	if d == my {
		goto aj
	}
	mz = m.G24
	if d == mz {
		goto aj
	}
	mA = m.G5
	if d != mA {
		goto ca
	}
aj:
	mB = m.G23
	eV = base.B2i32(d == mB)
cb:
	if eV == 0 {
		goto cc
	}
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mC = m.G22
	if eW != mC {
		goto cd
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mD = m.G22
	if ce != mD {
		goto ce
	}
	r1 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	r2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mE = m.Env.PyFloat_FromDouble(m, base.F64_add(r1, r2))
	a = m.M
	y = mE
d:
	if y != 0 {
		bV = y
		goto i
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
bX:
	d5 = 0
	h = m.Env.PySet_New(m, d5)
	a = m.M
	if h == 0 {
		cA = 461
		cB = 0
		cC = d5
		goto Z
	}
	d6 = 0
	d7 = m.Env.PyList_New(m, d6)
	a = m.M
	if d7 != 0 {
		goto bZ
	}
	cA = 462
	cB = h
	cC = d6
	goto Z
j:
	n = b3
	o = b2
	p = b5
	q = h
	r = g
	s = b4
	goto b
z:
	b2 = 465
	b3 = j
	b4 = i
	b5 = k
	goto j
ak:
	lM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lM {
		b2 = cv
		b3 = cw
		b4 = cx
		b5 = cy
		goto j
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lN
	if lN != 0 {
		b2 = cv
		b3 = cw
		b4 = cx
		b5 = cy
		goto j
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	b2 = cv
	b3 = cw
	b4 = cx
	b5 = cy
	goto j
g:
	if aF == 0 {
		b2 = aB
		b3 = aC
		b4 = aD
		b5 = aE
		goto j
	}
	cv = aB
	cw = aC
	cx = aD
	cy = aE
	cz = aF
	goto ak
al:
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
	aB = lH
	aC = lI
	aD = lJ
	aE = lK
	aF = lL
	goto g
k:
	lE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lE {
		aB = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		goto g
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lF
	if lF != 0 {
		aB = aw
		aC = ax
		aD = ay
		aE = az
		aF = aA
		goto g
	}
	lG = av
	lH = aw
	lI = ax
	lJ = ay
	lK = az
	lL = aA
	goto al
m:
	lC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lC {
		aB = aU
		aC = aV
		aD = aW
		aE = aX
		aF = aY
		goto g
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lD
	if lD != 0 {
		aB = aU
		aC = aV
		aD = aW
		aE = aX
		aF = aY
		goto g
	}
	lG = aT
	lH = aU
	lI = aV
	lJ = aW
	lK = aX
	lL = aY
	goto al
n:
	if bW == 0 {
		aB = bX
		aC = bY
		aD = bZ
		aE = b0
		aF = b1
		goto g
	}
	aT = bW
	aU = bX
	aV = bY
	aW = bZ
	aX = b0
	aY = b1
	goto m
cf:
	lx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lx {
		goto am
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ly
	if ly != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dY = 0
	lz = 465
	rX = Fn10202(m)
	a = m.M
	if rX == dY {
		goto cg
	}
	bW = Y
	bX = lz
	bY = j
	bZ = i
	b0 = k
	b1 = dY
	goto n
b0:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto ch
	}
	me = m.G17
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, ec, mf)
	a = m.M
	if mg == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	ed = Fn10081(m, cD)
	a = m.M
	if ed == 0 {
		goto z
	}
	x = ed
	goto aa
an:
	goto cf
f:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	g = ar
	j = as
	i = au
	k = d
	goto c
ao:
	if 1073741823 < dX {
		g = cu
		j = b
		k = d
		goto c
	}
	lv = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lv
	if lv != 0 {
		g = cu
		j = b
		k = d
		goto c
	}
	ar = cu
	as = b
	at = g
	au = i
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	cu = g
	dX = dW
	goto ao
i:
	rW = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = bV
	dX = rW
	goto ao
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
	bV = d
	goto i
a:
	n = e
	o = f
	p = d
	q = h
	r = g
	s = l
	goto b
C:
	e = b
	f = 472
	goto a
o:
	cv = cs
	cw = b
	cx = l
	cy = d
	cz = ct
	goto ak
h:
	av = aQ
	aw = aR
	ax = b
	ay = l
	az = d
	aA = aS
	goto k
D:
	e = b
	f = 477
	goto a
E:
	lt = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lt {
		goto aq
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lu
	if lu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aq:
	bW = dT
	bX = dP
	bY = dQ
	bZ = dR
	b0 = dS
	b1 = dU
	goto n
ci:
	aT = x
	aU = 465
	aV = j
	aW = i
	aX = k
	aY = 0
	goto m
b4:
	dP = 465
	dQ = j
	dR = i
	dS = k
	dT = cb
	bU = a0
	dU = 0
	goto E
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = j
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cE
	mk = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[146])))
	if ej == cE {
		goto ci
	}
	ek = -2147483647
	el = t
	aj = ej
	a1 = x
	a2 = cE
	goto b5
ah:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	b = eN
	d = eP
	goto l
cj:
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto ar
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	mv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(mv)+112))
	Y = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if Y != 0 {
		goto ck
	}
	lw = 0
	goto an
as:
	av = u
	aw = 465
	ax = j
	ay = i
	az = k
	aA = 0
	goto k
b8:
	w = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if w != 0 {
		goto cj
	}
	goto as
af:
	*(*int32)(unsafe.Add(a, uint32(cI))) = eG + 1
	a4 = eF
	a5 = cI
	goto ag
cl:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eD {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eD + 1
cm:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741824 <= eE {
		a4 = cd
		a5 = cH
		goto ag
	}
	eF = cd
	cI = cH
	eG = eE
	goto af
ae:
	if a3 < 3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	mo = m.G1
	mp = m.G35
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+102482, c+32)
	a = m.M
	goto as
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ez == 2 {
		goto cl
	}
	a3 = ez
	goto ae
cn:
	cG = 0
	eA = 465
	if a3 < cG {
		av = u
		aw = eA
		ax = j
		ay = i
		az = k
		aA = cG
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	eB = m.G1
	if a3 != 0 {
		goto co
	}
	eC = 21592
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eB + eC
	ms = m.G35
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, eB+44210, c+48)
	a = m.M
	av = u
	aw = eA
	ax = j
	ay = i
	az = k
	aA = cG
	goto k
co:
	eC = 102944
	goto cp
ck:
	a6 = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if a6 == 0 {
		lw = 1
		goto an
	}
	mw = m.T0[cJ].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mx = Fn10201(m, mw)
	a = m.M
	if !(0 <= mx) {
		dP = 465
		dQ = j
		dR = i
		dS = k
		dT = Y
		bU = w
		dU = a6
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		b = Y
		d = a6
		goto l
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eM
	if eM != 0 {
		b = Y
		d = a6
		goto l
	}
	eN = Y
	eO = w
	eP = a6
	goto ah
ca:
	eU = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= eU {
		eV = eU
		goto cb
	}
	n = b
	o = 466
	p = d
	q = h
	r = g
	s = i
	goto b
cc:
	fo = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[144])))
	cL = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[147])))
	no = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nn, cL, no)
	a = m.M
	if a7 == 0 {
		goto cq
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fp {
		J = a7
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fp + 1
	J = a7
at:
	ns = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nt = m.G28
	if ns == nt {
		goto cr
	}
	a8 = J
	aG = 0
	fw = -2147483647
	fx = t
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aG
	l = Fn10073(m, a8, fx, fw)
	a = m.M
	if aG == 0 {
		goto F
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fy {
		goto F
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fz
	if fz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	fA = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fA {
		goto au
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fB
	if fB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	if l != 0 {
		goto ct
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
cd:
	mY = m.G25
	if eW != mY {
		goto cu
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mZ = m.G25
	if cK != mZ {
		goto cv
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(e7) {
		goto cw
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e8 = m0 * (1 - e7&3)
	if e8 != 0 {
		goto cx
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e9 {
		j = b
		k = d
		goto c
	}
	dW = e9 + 1
	goto ap
ce:
	mF = m.G25
	if ce != mF {
		goto cy
	}
	eX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(eX) {
		goto cz
	}
	mG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eY = mG * (1 - eX&3)
	if eY != 0 {
		goto cA
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eZ < 1073741824 {
		dV = eZ
		goto B
	}
	bV = d
	goto i
cy:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+87)))
	if mJ&1 == 0 {
		goto G
	}
	mK = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(mK)+48))
	if e0 == 0 {
		goto G
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if e1 == 0 {
		goto G
	}
	mL = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	y = mL
	goto d
H:
	r3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mI = m.Env.PyFloat_FromDouble(m, base.F64_add(dZ, r3))
	a = m.M
	y = mI
	goto d
cA:
	dZ = base.F64_convert_i32_s(eY)
	goto H
cz:
	l5 = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(l5, float64(-1)) != 0 {
		dZ = l5
		goto H
	}
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		dZ = float64(-1)
		goto H
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
G:
	e2 = *(*int32)(unsafe.Add(a, uint32(ce)+48))
	if e2 == 0 {
		goto p
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if e3 == 0 {
		goto p
	}
	mM = m.G42
	e4 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	if mM != e4 {
		y = e4
		goto d
	}
	mN = m.G42
	e5 = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < e5 {
		goto p
	}
	mO = m.G42
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = e6
	if e6 != 0 {
		goto p
	}
	mP = m.G42
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 43
	mQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = mR
	mU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 80
	mV = m.G15
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+102789, c)
	a = m.M
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cu:
	nm = m.Env.PyNumber_Add(m, d, g)
	a = m.M
	y = nm
	goto d
I:
	fj = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	if fj == 0 {
		goto q
	}
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if fk == 0 {
		goto q
	}
	na = m.G42
	fl = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	if na != fl {
		y = fl
		goto d
	}
	nb = m.G42
	fm = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < fm {
		goto q
	}
	nc = m.G42
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = fn
	if fn != 0 {
		goto q
	}
	nd = m.G42
	m.Env.X_Py_Dealloc(m, nd)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 43
	ne = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+12))
	ng = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = nh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nf
	ni = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 80
	nj = m.G15
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, ni+102789, c+16)
	a = m.M
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cv:
	m6 = m.G22
	if cK != m6 {
		goto I
	}
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(fg) {
		goto cB
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fh = m7 * (1 - fg&3)
	if fh != 0 {
		goto cC
	}
	fi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fi {
		j = b
		k = d
		goto c
	}
	dW = fi + 1
	goto ap
av:
	m4 = m.G25
	fe = *(*int32)(unsafe.Add(a, uint32(m4)+48))
	if fe == 0 {
		goto I
	}
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ff == 0 {
		goto I
	}
	m5 = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	y = m5
	goto d
cw:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if m3&1 == 0 {
		goto av
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if fd < 1073741824 {
		dV = fd
		goto B
	}
	bV = d
	goto i
cx:
	fa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fa) {
		goto av
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fb = m1 * (1 - fa&3)
	if fb != 0 {
		goto cD
	}
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= fc {
		bV = d
		goto i
	}
	dV = fc
	goto B
cD:
	m2 = m.Env.PyLong_FromSsize_t(m, fb+e8)
	a = m.M
	y = m2
	goto d
J:
	r4 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	m9 = m.Env.PyFloat_FromDouble(m, base.F64_add(d0, r4))
	a = m.M
	y = m9
	goto d
cC:
	d0 = base.F64_convert_i32_s(fh)
	goto J
cB:
	l6 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(l6, float64(-1)) != 0 {
		d0 = l6
		goto J
	}
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		d0 = float64(-1)
		goto J
	}
	n = b
	o = 467
	p = d
	q = h
	r = g
	s = i
	goto b
cq:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aw
	}
	np = m.G17
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_GivenExceptionMatches(m, fq, nq)
	a = m.M
	if nr != 0 {
		goto cE
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
aw:
	fr = Fn10081(m, cL)
	a = m.M
	if fr != 0 {
		J = fr
		goto at
	}
	n = b
	o = 470
	p = d
	q = h
	r = g
	s = i
	goto b
cE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
cr:
	cM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fs {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fs + 1
cF:
	ft = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ft {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ft + 1
cG:
	fu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fu {
		goto ax
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fv
	if fv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	a8 = cM
	aG = cN
	fw = 2
	fx = c + 80
	goto cs
ct:
	if i == 0 {
		goto K
	}
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fC {
		goto K
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fD
	if fD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	nu = m.G5
	nv = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[144])))
	if l == nu {
		goto cH
	}
	nw = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[148])))
	nx = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, fE, cO, nx)
	a = m.M
	if a9 == 0 {
		goto cI
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fF {
		K = a9
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fF + 1
	K = a9
ay:
	nB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[149])))
	nC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if fJ == 0 {
		goto cJ
	}
	nD = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	L = nD
cK:
	if L != 0 {
		goto cL
	}
	cs = 472
	ct = K
	goto o
az:
	dP = lq
	dQ = b
	dR = l
	dS = d
	dT = 0
	bU = lr
	dU = ls
	goto E
r:
	bW = cp
	bX = cq
	bY = b
	bZ = l
	b0 = d
	b1 = cr
	goto n
aA:
	aT = ln
	aU = lo
	aV = b
	aW = l
	aX = d
	aY = lp
	goto m
L:
	e = b
	f = 482
	goto a
M:
	e = b
	f = 487
	goto a
N:
	e = b
	f = 492
	goto a
aB:
	jM = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[144])))
	dv = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[148])))
	qK = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, dv, qK)
	a = m.M
	if bF == 0 {
		goto cM
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jN {
		F = bF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jN + 1
	F = bF
aC:
	qO = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[150])))
	qP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if jR == 0 {
		goto cN
	}
	qQ = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, F, jQ)
	a = m.M
	V = qQ
cO:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if V == 0 {
		goto cP
	}
	if 1073741823 < cl {
		goto aD
	}
	jS = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jS
	if jS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	qS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qT = m.G28
	if qS == qT {
		goto cQ
	}
	jX = -2147483647
	bG = V
	jY = t
	aO = 0
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aO
	G = Fn10073(m, bG, jY, jX)
	a = m.M
	if aO == 0 {
		goto O
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jZ {
		goto O
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j0
	if j0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	j1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j1 {
		goto aE
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = j2
	if j2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aE:
	if G == 0 {
		goto P
	}
	qU = m.G23
	if G == qU {
		goto aF
	}
	qV = m.G24
	if G == qV {
		goto aF
	}
	qW = m.G5
	if G != qW {
		goto cS
	}
aF:
	qX = m.G23
	j6 = base.B2i32(G == qX)
cT:
	j7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j7 {
		goto aG
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = j8
	if j8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aG:
	if j6 == 0 {
		goto cU
	}
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[151])))
	j9 = m.Env.PySequence_Contains(m, v, qZ)
	a = m.M
	if 0 <= j9 {
		goto cV
	}
	e = b
	f = 510
	goto a
aH:
	gN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gN {
		goto aI
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gO
	if gO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if gM == 0 {
		goto cW
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[152])))
	gP = m.Env.PySequence_Contains(m, v, oz)
	a = m.M
	if 0 <= gP {
		goto cX
	}
	e = b
	f = 473
	goto a
cH:
	nL = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[153])))
	nM = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, fE, cR, nM)
	a = m.M
	if bb == 0 {
		goto cY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		ak = bb
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fY + 1
	ak = bb
aJ:
	f1 = m.Env.PyObject_IsInstance(m, b, ak)
	a = m.M
	nS = m.G5
	if f1 != -1 {
		goto cZ
	}
	aT = ak
	aU = 500
	aV = b
	aW = nS
	aX = d
	aY = 0
	goto m
cI:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	ny = m.G17
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, fG, nz)
	a = m.M
	if nA == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn10081(m, cO)
	a = m.M
	if fH == 0 {
		goto C
	}
	K = fH
	goto ay
cJ:
	nE = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	L = nE
	goto cK
cL:
	fK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fK {
		goto aK
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fL
	if fL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nG = m.G28
	if nF == nG {
		goto c1
	}
	fQ = -2147483647
	ba = L
	aH = 0
	fR = t
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aH
	z = Fn10073(m, ba, fR, fQ)
	a = m.M
	if aH == 0 {
		goto Q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fS {
		goto Q
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fT
	if fT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	fU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	if z == 0 {
		goto C
	}
	nH = m.G23
	if z == nH {
		goto aM
	}
	nI = m.G24
	if z == nI {
		goto aM
	}
	nJ = m.G5
	if z != nJ {
		goto c3
	}
aM:
	nK = m.G23
	gM = base.B2i32(z == nK)
	goto aH
c1:
	cP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fM {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fM + 1
c4:
	fN = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fN {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fN + 1
c5:
	fO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	fQ = 2
	ba = cP
	aH = cQ
	fR = c + 80
	goto c2
c3:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fW <= fX {
		gM = fX
		goto aH
	}
	aQ = z
	aR = 472
	aS = fW
	goto h
cY:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aO
	}
	nN = m.G17
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.G5
	nQ = m.Env.PyErr_GivenExceptionMatches(m, fZ, nO)
	a = m.M
	if nQ != 0 {
		goto c6
	}
	n = b
	o = 500
	p = d
	q = h
	r = g
	s = nP
	goto b
aO:
	nR = m.G5
	f0 = Fn10081(m, cR)
	a = m.M
	if f0 != 0 {
		ak = f0
		goto aJ
	}
	n = b
	o = 500
	p = d
	q = h
	r = g
	s = nR
	goto b
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f2 {
		goto aP
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f3
	if f3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	if f1 == 0 {
		goto aB
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[154])))
	f4 = m.Env.PySequence_Contains(m, v, nU)
	a = m.M
	nV = m.G5
	if !(0 <= f4) {
		n = b
		o = 501
		p = d
		q = h
		r = g
		s = nV
		goto b
	}
	if f4 != 0 {
		goto c7
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[155])))
	bc = 502
	nY = m.G5
	Z = Fn10068(m, nX)
	a = m.M
	if Z == 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = nY
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n0 = m.G28
	if nZ == n0 {
		goto c8
	}
	bd = Z
	f9 = -2147483647
	ga = t
	cU = 0
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cU
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n2
	be = Fn10073(m, bd, ga, f9)
	a = m.M
	Fn10055(m, cU)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aQ:
	n3 = m.G5
	if be == 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n3
		goto b
	}
	gd = 0
	Fn10115(m, be, gd, gd)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(be)))
	n4 = m.G5
	if 1073741823 < ge {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n4
		goto b
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gf
	n5 = m.G5
	if gf != 0 {
		n = b
		o = bc
		p = d
		q = h
		r = g
		s = n5
		goto b
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	n6 = m.G5
	n = b
	o = bc
	p = d
	q = h
	r = g
	s = n6
	goto b
c7:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[154])))
	n9 = m.Env.PySet_Add(m, h, n8)
	a = m.M
	oa = m.G5
	if n9 != -1 {
		goto da
	}
	n = b
	o = 503
	p = d
	q = h
	r = g
	s = oa
	goto b
c8:
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < f5 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = f5 + 1
db:
	f6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < f6 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = f6 + 1
dc:
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aR:
	bd = cS
	f9 = 2
	ga = c + 80
	cU = cT
	goto c9
da:
	gg = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[144])))
	cV = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[156])))
	oc = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, ob, cV, oc)
	a = m.M
	if bf == 0 {
		goto dd
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gh {
		A = bf
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh + 1
	A = bf
aS:
	gk = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[144])))
	cW = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[157])))
	oj = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, oi, cW, oj)
	a = m.M
	if bg == 0 {
		goto de
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		al = bg
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gl + 1
	al = bg
aT:
	op = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[158])))
	oq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if gq == 0 {
		goto df
	}
	or = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, b, gp)
	a = m.M
	aI = or
dg:
	ot = m.G5
	if aI != 0 {
		goto dh
	}
	gJ = 504
	gK = ot
	gL = al
di:
	av = A
	aw = gJ
	ax = b
	ay = gK
	az = d
	aA = gL
	goto k
dd:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto aU
	}
	od = m.G17
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.G5
	og = m.Env.PyErr_GivenExceptionMatches(m, gi, oe)
	a = m.M
	if og != 0 {
		goto dj
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = of
	goto b
aU:
	oh = m.G5
	gj = Fn10081(m, cV)
	a = m.M
	if gj != 0 {
		A = gj
		goto aS
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = oh
	goto b
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aU
aV:
	gJ = 504
	gK = gI
	gL = 0
	goto di
de:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dk
	}
	ok = m.G17
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.G5
	on = m.Env.PyErr_GivenExceptionMatches(m, gm, ol)
	a = m.M
	if on == 0 {
		gI = om
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	oo = m.G5
	gn = Fn10081(m, cW)
	a = m.M
	if gn == 0 {
		gI = oo
		goto aV
	}
	al = gn
	goto aT
df:
	os = m.Env.PyObject_GetAttr(m, b, gp)
	a = m.M
	aI = os
	goto dg
dh:
	ou = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ov = m.G28
	if ou == ov {
		goto dl
	}
	bh = A
	gv = -2147483646
	aJ = 0
	gw = t
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aJ
	cf = Fn10073(m, bh, gw, gv)
	a = m.M
	if aJ == 0 {
		goto R
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gx {
		goto R
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gy
	if gy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		goto aW
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	gB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gB {
		goto aX
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gC
	if gC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	gD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gD {
		goto aY
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gE
	if gE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aY:
	ow = m.G5
	if cf != 0 {
		goto dn
	}
	n = b
	o = 504
	p = d
	q = h
	r = g
	s = ow
	goto b
dl:
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = gr + 1
do:
	gs = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gs {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gs + 1
dp:
	gt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gt {
		goto aZ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gu
	if gu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	bh = cX
	gv = 3
	aJ = cY
	gw = c + 80
	goto dm
dn:
	gF = *(*int32)(unsafe.Add(a, uint32(b)))
	ox = m.G5
	if 1073741823 < gF {
		j = cf
		i = ox
		k = d
		goto c
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = m.G5
	if gG != 0 {
		j = cf
		i = gH
		k = d
		goto c
	}
	ar = g
	as = cf
	at = b
	au = gH
	goto f
cW:
	g7 = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[144])))
	c3 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[148])))
	oO = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, oN, c3, oO)
	a = m.M
	if bl == 0 {
		goto dq
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < g8 {
		N = bl
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = g8 + 1
	N = bl
a0:
	oS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[150])))
	oT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if hc == 0 {
		goto dr
	}
	oU = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, N, hb)
	a = m.M
	O = oU
ds:
	if O != 0 {
		goto dt
	}
	lq = 477
	lr = N
	ls = 0
	goto az
cX:
	if gP != 0 {
		goto du
	}
	bi = 474
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[155])))
	aa = Fn10068(m, oB)
	a = m.M
	if aa == 0 {
		e = b
		f = bi
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oD = m.G28
	if oC == oD {
		goto dv
	}
	bj = aa
	gU = -2147483647
	gV = t
	c1 = 0
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c1
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = oF
	bk = Fn10073(m, bj, gV, gU)
	a = m.M
	Fn10055(m, c1)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gW {
		goto a1
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gX
	if gX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a1:
	if bk == 0 {
		e = b
		f = bi
		goto a
	}
	gY = 0
	Fn10115(m, bk, gY, gY)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gZ {
		e = b
		f = bi
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g0
	if g0 != 0 {
		e = b
		f = bi
		goto a
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	e = b
	f = bi
	goto a
du:
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[152])))
	oI = m.Env.PySet_Add(m, h, oH)
	a = m.M
	if oI != -1 {
		goto dx
	}
	e = b
	f = 475
	goto a
dv:
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gQ + 1
dy:
	gR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gR {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gR + 1
dz:
	gS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gS {
		goto a2
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gT
	if gT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a2:
	bj = cZ
	gU = 2
	gV = c + 80
	c1 = c0
	goto dw
dx:
	oJ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[159])))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if g2 == 0 {
		goto dA
	}
	oL = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, b, g1)
	a = m.M
	am = oL
dB:
	if am != 0 {
		goto dC
	}
	e = b
	f = 476
	goto a
dA:
	oM = m.Env.PyObject_GetAttr(m, b, g1)
	a = m.M
	am = oM
	goto dB
dC:
	c2 = 0
	cg = Fn10204(m, am, c2, c2)
	a = m.M
	if cg == 0 {
		aQ = am
		aR = 476
		aS = c2
		goto h
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto a3
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		j = cg
		i = l
		k = d
		goto c
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		j = cg
		i = l
		k = d
		goto c
	}
	ar = g
	as = cg
	at = b
	au = l
	goto f
dq:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto dD
	}
	oP = m.G17
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, g9, oQ)
	a = m.M
	if oR == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ha = Fn10081(m, c3)
	a = m.M
	if ha == 0 {
		goto D
	}
	N = ha
	goto a0
dr:
	oV = m.Env.PyObject_GetAttr(m, N, hb)
	a = m.M
	O = oV
	goto ds
dt:
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hd {
		goto a4
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = he
	if he != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	oW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oX = m.G28
	if oW == oX {
		goto dE
	}
	hj = -2147483647
	bm = O
	aK = 0
	hk = t
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aK
	B = Fn10073(m, bm, hk, hj)
	a = m.M
	if aK == 0 {
		goto S
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hl {
		goto S
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hm
	if hm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	hn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hn {
		goto a5
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ho
	if ho != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a5:
	if B == 0 {
		goto D
	}
	oY = m.G23
	if B == oY {
		goto a6
	}
	oZ = m.G24
	if B == oZ {
		goto a6
	}
	o0 = m.G5
	if B != o0 {
		goto dG
	}
a6:
	o1 = m.G23
	hr = base.B2i32(B == o1)
dH:
	hs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hs {
		goto a7
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ht
	if ht != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a7:
	if hr == 0 {
		goto dI
	}
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[151])))
	hu = m.Env.PySequence_Contains(m, v, o3)
	a = m.M
	if 0 <= hu {
		goto dJ
	}
	e = b
	f = 478
	goto a
dE:
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hf {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hf + 1
dK:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hg {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hg + 1
dL:
	hh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hh {
		goto a8
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hi
	if hi != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a8:
	hj = 2
	bm = c4
	aK = c5
	hk = c + 80
	goto dF
dG:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if hp <= hq {
		hr = hq
		goto dH
	}
	cp = B
	cq = 477
	cr = hp
	goto r
dI:
	hM = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[144])))
	da = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[148])))
	pi = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ph, da, pi)
	a = m.M
	if bq == 0 {
		goto dM
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hN {
		P = bq
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hN + 1
	P = bq
a9:
	pm = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[160])))
	pn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if hR == 0 {
		goto dN
	}
	po = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, P, hQ)
	a = m.M
	Q = po
dO:
	if Q != 0 {
		goto dP
	}
	cs = 482
	ct = P
	goto o
dJ:
	if hu != 0 {
		goto dQ
	}
	bn = 479
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[155])))
	ab = Fn10068(m, o5)
	a = m.M
	if ab == 0 {
		e = b
		f = bn
		goto a
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	o7 = m.G28
	if o6 == o7 {
		goto dR
	}
	bo = ab
	hz = -2147483647
	hA = t
	c8 = 0
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c8
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o9
	bp = Fn10073(m, bo, hA, hz)
	a = m.M
	Fn10055(m, c8)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hB {
		goto ba
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hC
	if hC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ba:
	if bp == 0 {
		e = b
		f = bn
		goto a
	}
	hD = 0
	Fn10115(m, bp, hD, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hE {
		e = b
		f = bn
		goto a
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hF
	if hF != 0 {
		e = b
		f = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	e = b
	f = bn
	goto a
dQ:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[151])))
	pc = m.Env.PySet_Add(m, h, pb)
	a = m.M
	if pc != -1 {
		goto dT
	}
	e = b
	f = 480
	goto a
dR:
	c6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hv {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hv + 1
dU:
	hw = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hw {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = hw + 1
dV:
	hx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hx {
		goto bb
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hy
	if hy != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bb:
	bo = c6
	hz = 2
	hA = c + 80
	c8 = c7
	goto dS
dT:
	pd = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[159])))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if hH == 0 {
		goto dW
	}
	pf = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, b, hG)
	a = m.M
	an = pf
dX:
	if an != 0 {
		goto dY
	}
	e = b
	f = 481
	goto a
dW:
	pg = m.Env.PyObject_GetAttr(m, b, hG)
	a = m.M
	an = pg
	goto dX
dY:
	c9 = 0
	ch = Fn10204(m, an, c9, c9)
	a = m.M
	if ch == 0 {
		ln = an
		lo = 481
		lp = c9
		goto aA
	}
	hI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hI {
		goto bc
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hJ
	if hJ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bc:
	hK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hK {
		j = ch
		i = l
		k = d
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	if hL != 0 {
		j = ch
		i = l
		k = d
		goto c
	}
	ar = g
	as = ch
	at = b
	au = l
	goto f
dM:
	hO = m.Env.PyErr_Occurred(m)
	a = m.M
	if hO == 0 {
		goto dZ
	}
	pj = m.G17
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_GivenExceptionMatches(m, hO, pk)
	a = m.M
	if pl == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hP = Fn10081(m, da)
	a = m.M
	if hP == 0 {
		goto L
	}
	P = hP
	goto a9
dN:
	pp = m.Env.PyObject_GetAttr(m, P, hQ)
	a = m.M
	Q = pp
	goto dO
dP:
	hS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hS {
		goto bd
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hT
	if hT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	pq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pr = m.G28
	if pq == pr {
		goto d0
	}
	hY = -2147483647
	br = Q
	aL = 0
	hZ = t
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aL
	C = Fn10073(m, br, hZ, hY)
	a = m.M
	if aL == 0 {
		goto T
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h0 {
		goto T
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h1
	if h1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	h2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h2 {
		goto be
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h3
	if h3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
be:
	if C == 0 {
		goto L
	}
	ps = m.G23
	if C == ps {
		goto bf
	}
	pt = m.G24
	if C == pt {
		goto bf
	}
	pu = m.G5
	if C != pu {
		goto d2
	}
bf:
	pv = m.G23
	h6 = base.B2i32(C == pv)
d3:
	h7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h7 {
		goto bg
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h8
	if h8 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bg:
	if h6 == 0 {
		goto d4
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[161])))
	h9 = m.Env.PySequence_Contains(m, v, px)
	a = m.M
	if 0 <= h9 {
		goto d5
	}
	e = b
	f = 483
	goto a
d0:
	db = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hU {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hU + 1
d6:
	hV = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hV {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hV + 1
d7:
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hW {
		goto bh
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	if hX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hY = 2
	br = db
	aL = dc
	hZ = c + 80
	goto d1
d2:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto d3
	}
	aQ = C
	aR = 482
	aS = h4
	goto h
d4:
	is = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[144])))
	dh = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[148])))
	pM = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, pL, dh, pM)
	a = m.M
	if bv == 0 {
		goto d8
	}
	it = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < it {
		R = bv
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = it + 1
	R = bv
bi:
	pQ = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[162])))
	pR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if ix == 0 {
		goto d9
	}
	pS = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, R, iw)
	a = m.M
	S = pS
ea:
	if S != 0 {
		goto eb
	}
	lq = 487
	lr = R
	ls = 0
	goto az
d5:
	if h9 != 0 {
		goto ec
	}
	bs = 484
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[155])))
	ac = Fn10068(m, pz)
	a = m.M
	if ac == 0 {
		e = b
		f = bs
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pB = m.G28
	if pA == pB {
		goto ed
	}
	bt = ac
	ie = -2147483647
	ig = t
	df = 0
ee:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = df
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = pD
	bu = Fn10073(m, bt, ig, ie)
	a = m.M
	Fn10055(m, df)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ih {
		goto bj
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ii
	if ii != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	if bu == 0 {
		e = b
		f = bs
		goto a
	}
	ij = 0
	Fn10115(m, bu, ij, ij)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		e = b
		f = bs
		goto a
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		e = b
		f = bs
		goto a
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	e = b
	f = bs
	goto a
ec:
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[161])))
	pG = m.Env.PySet_Add(m, h, pF)
	a = m.M
	if pG != -1 {
		goto ef
	}
	e = b
	f = 485
	goto a
ed:
	dd = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ia {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ia + 1
eg:
	ib = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < ib {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = ib + 1
eh:
	ic = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ic {
		goto bk
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = id
	if id != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bk:
	bt = dd
	ie = 2
	ig = c + 80
	df = de
	goto ee
ef:
	pH = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[159])))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	in = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if in == 0 {
		goto ei
	}
	pJ = m.T0[in].(func(*base.Module, int32, int32) int32)(m, b, im)
	a = m.M
	ao = pJ
ej:
	if ao != 0 {
		goto ek
	}
	e = b
	f = 486
	goto a
ei:
	pK = m.Env.PyObject_GetAttr(m, b, im)
	a = m.M
	ao = pK
	goto ej
ek:
	dg = 0
	ci = Fn10204(m, ao, dg, dg)
	a = m.M
	if ci == 0 {
		aQ = ao
		aR = 486
		aS = dg
		goto h
	}
	io = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bl:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iq {
		j = ci
		i = l
		k = d
		goto c
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	if ir != 0 {
		j = ci
		i = l
		k = d
		goto c
	}
	ar = g
	as = ci
	at = b
	au = l
	goto f
d8:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto el
	}
	pN = m.G17
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_GivenExceptionMatches(m, iu, pO)
	a = m.M
	if pP == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	iv = Fn10081(m, dh)
	a = m.M
	if iv == 0 {
		goto M
	}
	R = iv
	goto bi
d9:
	pT = m.Env.PyObject_GetAttr(m, R, iw)
	a = m.M
	S = pT
	goto ea
eb:
	iy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iy {
		goto bm
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iz
	if iz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bm:
	pU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pV = m.G28
	if pU == pV {
		goto em
	}
	iE = -2147483647
	bw = S
	aM = 0
	iF = t
en:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aM
	D = Fn10073(m, bw, iF, iE)
	a = m.M
	if aM == 0 {
		goto U
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iG {
		goto U
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iH
	if iH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	iI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iI {
		goto bn
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iJ
	if iJ != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bn:
	if D == 0 {
		goto M
	}
	pW = m.G23
	if D == pW {
		goto bo
	}
	pX = m.G24
	if D == pX {
		goto bo
	}
	pY = m.G5
	if D != pY {
		goto eo
	}
bo:
	pZ = m.G23
	iM = base.B2i32(D == pZ)
ep:
	iN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iN {
		goto bp
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iO
	if iO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	if iM == 0 {
		goto eq
	}
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[163])))
	iP = m.Env.PySequence_Contains(m, v, p1)
	a = m.M
	if 0 <= iP {
		goto er
	}
	e = b
	f = 488
	goto a
em:
	di = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iA {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = iA + 1
es:
	iB = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iB {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = iB + 1
et:
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iC {
		goto bq
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iD
	if iD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bq:
	iE = 2
	bw = di
	aM = dj
	iF = c + 80
	goto en
eo:
	iK = 0
	iL = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if iK <= iL {
		iM = iL
		goto ep
	}
	cp = D
	cq = 487
	cr = iK
	goto r
eq:
	i7 = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[144])))
	do = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[148])))
	qg = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, qf, do, qg)
	a = m.M
	if bA == 0 {
		goto eu
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < i8 {
		T = bA
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = i8 + 1
	T = bA
br:
	qk = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[164])))
	ql = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(ql)+72))
	if jc == 0 {
		goto ev
	}
	qm = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, T, jb)
	a = m.M
	U = qm
ew:
	if U != 0 {
		goto ex
	}
	cs = 492
	ct = T
	goto o
er:
	if iP != 0 {
		goto ey
	}
	bx = 489
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[155])))
	ad = Fn10068(m, p3)
	a = m.M
	if ad == 0 {
		e = b
		f = bx
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p5 = m.G28
	if p4 == p5 {
		goto ez
	}
	by = ad
	iU = -2147483647
	iV = t
	dm = 0
eA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dm
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p7
	bz = Fn10073(m, by, iV, iU)
	a = m.M
	Fn10055(m, dm)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iW {
		goto bs
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iX
	if iX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bs:
	if bz == 0 {
		e = b
		f = bx
		goto a
	}
	iY = 0
	Fn10115(m, bz, iY, iY)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iZ {
		e = b
		f = bx
		goto a
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i0
	if i0 != 0 {
		e = b
		f = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	e = b
	f = bx
	goto a
ey:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[163])))
	qa = m.Env.PySet_Add(m, h, p9)
	a = m.M
	if qa != -1 {
		goto eB
	}
	e = b
	f = 490
	goto a
ez:
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = iQ + 1
eC:
	iR = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iR {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = iR + 1
eD:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto bt
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bt:
	by = dk
	iU = 2
	iV = c + 80
	dm = dl
	goto eA
eB:
	qb = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[159])))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if i2 == 0 {
		goto eE
	}
	qd = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, b, i1)
	a = m.M
	ap = qd
eF:
	if ap != 0 {
		goto eG
	}
	e = b
	f = 491
	goto a
eE:
	qe = m.Env.PyObject_GetAttr(m, b, i1)
	a = m.M
	ap = qe
	goto eF
eG:
	dn = 0
	cj = Fn10204(m, ap, dn, dn)
	a = m.M
	if cj == 0 {
		ln = ap
		lo = 491
		lp = dn
		goto aA
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < i3 {
		goto bu
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = i4
	if i4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bu:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i5 {
		j = cj
		i = l
		k = d
		goto c
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	if i6 != 0 {
		j = cj
		i = l
		k = d
		goto c
	}
	ar = g
	as = cj
	at = b
	au = l
	goto f
eu:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto eH
	}
	qh = m.G17
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, i9, qi)
	a = m.M
	if qj == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eH:
	ja = Fn10081(m, do)
	a = m.M
	if ja == 0 {
		goto N
	}
	T = ja
	goto br
ev:
	qn = m.Env.PyObject_GetAttr(m, T, jb)
	a = m.M
	U = qn
	goto ew
ex:
	jd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jd {
		goto bv
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = je
	if je != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bv:
	qo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qp = m.G28
	if qo == qp {
		goto eI
	}
	jj = -2147483647
	bB = U
	aN = 0
	jk = t
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aN
	E = Fn10073(m, bB, jk, jj)
	a = m.M
	if aN == 0 {
		goto V
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jl {
		goto V
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jm
	if jm != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	jn = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jn {
		goto bw
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jo
	if jo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bw:
	if E == 0 {
		goto N
	}
	qq = m.G23
	if E == qq {
		goto bx
	}
	qr = m.G24
	if E == qr {
		goto bx
	}
	qs = m.G5
	if E != qs {
		goto eK
	}
bx:
	qt = m.G23
	jr = base.B2i32(E == qt)
eL:
	js = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < js {
		goto by
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jt
	if jt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
by:
	if jr == 0 {
		goto aB
	}
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[165])))
	ju = m.Env.PySequence_Contains(m, v, qv)
	a = m.M
	if 0 <= ju {
		goto eM
	}
	e = b
	f = 493
	goto a
eI:
	dp = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(U)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jf {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = jf + 1
eN:
	jg = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < jg {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = jg + 1
eO:
	jh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jh {
		goto bz
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ji
	if ji != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bz:
	jj = 2
	bB = dp
	aN = dq
	jk = c + 80
	goto eJ
eK:
	jp = 0
	jq = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if jp <= jq {
		jr = jq
		goto eL
	}
	aQ = E
	aR = 492
	aS = jp
	goto h
eM:
	if ju != 0 {
		goto eP
	}
	bC = 494
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[155])))
	ae = Fn10068(m, qx)
	a = m.M
	if ae == 0 {
		e = b
		f = bC
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	qz = m.G28
	if qy == qz {
		goto eQ
	}
	bD = ae
	jz = -2147483647
	jA = t
	dt = 0
eR:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dt
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = qB
	bE = Fn10073(m, bD, jA, jz)
	a = m.M
	Fn10055(m, dt)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jB {
		goto bA
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jC
	if jC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bA:
	if bE == 0 {
		e = b
		f = bC
		goto a
	}
	jD = 0
	Fn10115(m, bE, jD, jD)
	a = m.M
	jE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jE {
		e = b
		f = bC
		goto a
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jF
	if jF != 0 {
		e = b
		f = bC
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	e = b
	f = bC
	goto a
eP:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[165])))
	qE = m.Env.PySet_Add(m, h, qD)
	a = m.M
	if qE != -1 {
		goto eS
	}
	e = b
	f = 495
	goto a
eQ:
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jv {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = jv + 1
eT:
	jw = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jw {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jw + 1
eU:
	jx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jx {
		goto bB
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jy
	if jy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bB:
	bD = dr
	jz = 2
	jA = c + 80
	dt = ds
	goto eR
eS:
	qF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[159])))
	qG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if jH == 0 {
		goto eV
	}
	qH = m.T0[jH].(func(*base.Module, int32, int32) int32)(m, b, jG)
	a = m.M
	aq = qH
eW:
	if aq != 0 {
		goto eX
	}
	e = b
	f = 496
	goto a
eV:
	qI = m.Env.PyObject_GetAttr(m, b, jG)
	a = m.M
	aq = qI
	goto eW
eX:
	du = 0
	ck = Fn10204(m, aq, du, du)
	a = m.M
	if ck == 0 {
		aQ = aq
		aR = 496
		aS = du
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jI {
		goto bC
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jJ
	if jJ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bC:
	jK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jK {
		j = ck
		i = l
		k = d
		goto c
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jL
	if jL != 0 {
		j = ck
		i = l
		k = d
		goto c
	}
	ar = g
	as = ck
	at = b
	au = l
	goto f
P:
	e = b
	f = 509
	goto a
cM:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO == 0 {
		goto eY
	}
	qL = m.G17
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, jO, qM)
	a = m.M
	if qN == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	jP = Fn10081(m, dv)
	a = m.M
	if jP == 0 {
		goto P
	}
	F = jP
	goto aC
cN:
	qR = m.Env.PyObject_GetAttr(m, F, jQ)
	a = m.M
	V = qR
	goto cO
cP:
	dy = 509
	if 1073741823 < cl {
		e = b
		f = dy
		goto a
	}
	j5 = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		e = b
		f = dy
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = b
	f = dy
	goto a
cQ:
	dw = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jT {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jT + 1
eZ:
	jU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jU {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = jU + 1
e0:
	jV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jV {
		goto bD
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jW
	if jW != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bD:
	jX = 2
	bG = dw
	jY = c + 80
	aO = dx
	goto cR
cS:
	j3 = 0
	j4 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if j3 <= j4 {
		j6 = j4
		goto cT
	}
	cp = G
	cq = 509
	cr = j3
	goto r
bE:
	e = b
	f = 514
	goto a
e:
	k8 = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[144])))
	dM = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[166])))
	rQ = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, rP, dM, rQ)
	a = m.M
	if bS == 0 {
		goto e1
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k9 {
		X = bS
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k9 + 1
	X = bS
bF:
	rU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	rV = m.G28
	if rU == rV {
		goto e2
	}
	aP = 0
	bT = X
	lg = c + 80 | 4
	lh = -2147483645
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aP
	li = Fn10073(m, bT, lg, lh)
	a = m.M
	if aP == 0 {
		goto W
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lj {
		goto W
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lk
	if lk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	ll = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ll {
		goto bG
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lm
	if lm != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bG:
	if li == 0 {
		goto X
	}
	b6 = I
	b7 = d
	lP = li
	b8 = h
	b9 = g
	ca = l
	goto bY
Y:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	I = dL
	goto e
cU:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[148])))
	ag = Fn10068(m, rc)
	a = m.M
	if ag == 0 {
		goto bE
	}
	rd = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[149])))
	re = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if ko == 0 {
		goto e4
	}
	rf = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, ag, kn)
	a = m.M
	W = rf
e5:
	if W != 0 {
		goto e6
	}
	cs = 514
	ct = ag
	goto o
cV:
	if j9 != 0 {
		goto e7
	}
	bH = 511
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[155])))
	af = Fn10068(m, q1)
	a = m.M
	if af == 0 {
		e = b
		f = bH
		goto a
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	q3 = m.G28
	if q2 == q3 {
		goto e8
	}
	bI = af
	ke = -2147483647
	kf = t
	dB = 0
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dB
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q5
	bJ = Fn10073(m, bI, kf, ke)
	a = m.M
	Fn10055(m, dB)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kg {
		goto bH
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kh
	if kh != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bH:
	if bJ == 0 {
		e = b
		f = bH
		goto a
	}
	ki = 0
	Fn10115(m, bJ, ki, ki)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kj {
		e = b
		f = bH
		goto a
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kk
	if kk != 0 {
		e = b
		f = bH
		goto a
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	e = b
	f = bH
	goto a
e7:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[151])))
	q8 = m.Env.PySet_Add(m, h, q7)
	a = m.M
	if q8 != -1 {
		goto fa
	}
	e = b
	f = 512
	goto a
e8:
	dz = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ka {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = ka + 1
fb:
	kb = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kb {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kb + 1
fc:
	kc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kc {
		goto bI
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kd
	if kd != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bI:
	bI = dz
	ke = 2
	kf = c + 80
	dB = dA
	goto e9
fa:
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[167])))
	cm = Fn10068(m, ra)
	a = m.M
	if cm == 0 {
		e = b
		f = 513
		goto a
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kl {
		I = cm
		goto e
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = km
	if km == 0 {
		dL = cm
		goto Y
	}
	I = cm
	goto e
e4:
	rg = m.Env.PyObject_GetAttr(m, ag, kn)
	a = m.M
	W = rg
	goto e5
e6:
	kp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kp {
		goto bJ
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kq
	if kq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bJ:
	rh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ri = m.G28
	if rh == ri {
		goto fd
	}
	kv = -2147483647
	bK = W
	kw = t
	dE = 0
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dE
	H = Fn10073(m, bK, kw, kv)
	a = m.M
	Fn10055(m, dE)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kx {
		goto bK
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ky
	if ky != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bK:
	if H == 0 {
		goto bE
	}
	rj = m.G23
	if H == rj {
		goto bL
	}
	rk = m.G24
	if H == rk {
		goto bL
	}
	rl = m.G5
	if H != rl {
		goto ff
	}
bL:
	rm = m.G23
	kB = base.B2i32(H == rm)
fg:
	kC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kC {
		goto bM
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kD
	if kD != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bM:
	if kB == 0 {
		goto fh
	}
	rn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[152])))
	kE = m.Env.PySequence_Contains(m, v, ro)
	a = m.M
	if 0 <= kE {
		goto fi
	}
	e = b
	f = 515
	goto a
fd:
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < kr {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = kr + 1
fj:
	ks = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ks {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ks + 1
fk:
	kt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kt {
		goto bN
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ku
	if ku != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bN:
	kv = 2
	bK = dC
	kw = c + 80
	dE = dD
	goto fe
ff:
	kz = 0
	kA = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if kz <= kA {
		kB = kA
		goto fg
	}
	cp = H
	cq = 514
	cr = kz
	goto r
fh:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[153])))
	bO = Fn10068(m, rB)
	a = m.M
	if bO != 0 {
		goto fl
	}
	e = b
	f = 519
	goto a
fi:
	if kE != 0 {
		goto fm
	}
	bL = 516
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[155])))
	ah = Fn10068(m, rq)
	a = m.M
	if ah == 0 {
		e = b
		f = bL
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rs = m.G28
	if rr == rs {
		goto fn
	}
	bM = ah
	kJ = -2147483647
	kK = t
	dH = 0
fo:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dH
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ru
	bN = Fn10073(m, bM, kK, kJ)
	a = m.M
	Fn10055(m, dH)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kL {
		goto bO
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kM
	if kM != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bO:
	if bN == 0 {
		e = b
		f = bL
		goto a
	}
	kN = 0
	Fn10115(m, bN, kN, kN)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kO {
		e = b
		f = bL
		goto a
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kP
	if kP != 0 {
		e = b
		f = bL
		goto a
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	e = b
	f = bL
	goto a
fm:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[152])))
	rx = m.Env.PySet_Add(m, h, rw)
	a = m.M
	if rx != -1 {
		goto fp
	}
	e = b
	f = 517
	goto a
fn:
	dF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < kF {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = kF + 1
fq:
	kG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kG {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kG + 1
fr:
	kH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kH {
		goto bP
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kI
	if kI != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bP:
	bM = dF
	kJ = 2
	kK = c + 80
	dH = dG
	goto fo
fp:
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[167])))
	cn = Fn10068(m, rz)
	a = m.M
	if cn == 0 {
		e = b
		f = 518
		goto a
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kQ {
		I = cn
		goto e
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kR
	if kR == 0 {
		dL = cn
		goto Y
	}
	I = cn
	goto e
fl:
	kS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kS {
		goto bQ
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kT
	if kT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bQ:
	if b != bO {
		I = b
		goto e
	}
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[154])))
	kU = m.Env.PySequence_Contains(m, v, rD)
	a = m.M
	if !(0 <= kU) {
		e = b
		f = 520
		goto a
	}
	if kU != 0 {
		goto fs
	}
	bP = 521
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[155])))
	ai = Fn10068(m, rF)
	a = m.M
	if ai == 0 {
		e = b
		f = bP
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	rH = m.G28
	if rG == rH {
		goto ft
	}
	bQ = ai
	kZ = -2147483647
	k0 = t
	dK = 0
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dK
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = rJ
	bR = Fn10073(m, bQ, k0, kZ)
	a = m.M
	Fn10055(m, dK)
	a = m.M
	k1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < k1 {
		goto bR
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = k2
	if k2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bR:
	if bR == 0 {
		e = b
		f = bP
		goto a
	}
	k3 = 0
	Fn10115(m, bR, k3, k3)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k4 {
		e = b
		f = bP
		goto a
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = k5
	if k5 != 0 {
		e = b
		f = bP
		goto a
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = b
	f = bP
	goto a
fs:
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[154])))
	rM = m.Env.PySet_Add(m, h, rL)
	a = m.M
	if rM != -1 {
		goto fv
	}
	e = b
	f = 522
	goto a
ft:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	kV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < kV {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = kV + 1
fw:
	kW = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < kW {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = kW + 1
fx:
	kX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kX {
		goto bS
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kY
	if kY != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bS:
	bQ = dI
	kZ = 2
	k0 = c + 80
	dK = dJ
	goto fu
fv:
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[167])))
	co = Fn10068(m, rO)
	a = m.M
	if co == 0 {
		e = b
		f = 523
		goto a
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k6 {
		I = co
		goto e
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	if k7 != 0 {
		I = co
		goto e
	}
	dL = co
	goto Y
X:
	e = I
	f = 525
	goto a
e1:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto fy
	}
	rR = m.G17
	rS = *(*int32)(unsafe.Add(a, uint32(rR)))
	rT = m.Env.PyErr_GivenExceptionMatches(m, la, rS)
	a = m.M
	if rT == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fy:
	lb = Fn10081(m, dM)
	a = m.M
	if lb == 0 {
		goto X
	}
	X = lb
	goto bF
e2:
	dN = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lc {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = lc + 1
fz:
	ld = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ld {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ld + 1
fA:
	le = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < le {
		goto bT
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lf
	if lf != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bT:
	aP = dO
	bT = dN
	lg = c + 80
	lh = 4
	goto e3
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lw
	lA = m.G1
	if Y != 0 {
		goto fB
	}
	lB = 21592
fC:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lA + lB
	rY = m.G35
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, lA+44210, c+64)
	a = m.M
	bW = Y
	bX = lz
	bY = j
	bZ = i
	b0 = k
	b1 = dY
	goto n
fB:
	lB = 102944
	goto fC
}
