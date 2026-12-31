//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p45"
	"unsafe"
)

func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, g, W, h, i, c, u, X, Y, Z, v, aa, ab, w, x, y int32
	var j, ac, z, o, b, k, d, ad, ae, A, af, p, B, q, C, r int32
	var D, s, E, F, ag, ah, ai, G, H, I, J, K, L, l, n, N int32
	var O, aj, t, ak, al, P, am, Q, an, R, ao, ap, f, S, aq, T int32
	var e, U int32
	_ = Z
	V = m.G0
	g = V - 16
	m.G0 = g
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if W != 0 {
		U = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 99089
	X = m.G43
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, u+10711, g)
	a = m.M
	f = 0
b:
	Fn236(m, f)
	a = m.M
	S = 0
	Fn236(m, S)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == S {
		e = h
		goto a
	}
	T = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, T+37302, 500, T+2009)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	U = e
i:
	m.G0 = g + 16
	return U
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = m.G11
	if v == aa {
		goto k
	}
	ab = m.G13
	if v != ab {
		goto l
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w <= 1073741823 {
		goto m
	}
	o = 0
	b = c
	k = 0
d:
	d = o
n:
	if k != 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != ae {
		goto p
	}
	if A <= d {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(af+d<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if B < 1073741824 {
		r = p
		D = B
		goto e
	}
	s = p
f:
	L = d + 1
	l = s
q:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	if n == 0 {
		t = l
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		t = l
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = aj
g:
	ak = m.G5
	if t == ak {
		d = L
		goto n
	}
	al = m.G14
	P = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < P {
		goto s
	}
	am = m.G14
	*(*int32)(unsafe.Add(a, uint32(am))) = P + 1
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G14
	if 1073741823 < Q {
		e = an
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	ao = m.G14
	if R != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G14
	e = ap
	goto a
l:
	y = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == y {
		f = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	if z == 0 {
		f = j
		goto b
	}
	o = -1
	b = j
	k = z
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
	x = 0
	o = x
	b = c
	k = x
	goto d
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		goto a
	}
	K = m.G26
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	goto a
o:
	E = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if E != 0 {
		L = d
		l = E
		goto q
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto c
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn276(m, F, ah)
	a = m.M
	if ai != 0 {
		goto t
	}
	f = b
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
	s = r
	goto f
p:
	if A <= d {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		s = q
		goto f
	}
	r = q
	D = C
	goto e
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, jw, b, dj, cc, cd, dk, ce, dl, cf, dm, cg, jx, jy, dn, jz int32
	var do, jA, dp, ch, dq, jB, dr, jC, ds, ci, jD, bv, jE, jF, jG, bw int32
	var dt, du, bx, dv, dw, by, dx, cj, ck, cl, dy, jH, dz, jI, dA, cm int32
	var jJ, dB, jK, dC, o, S, e, D, dD, dE, jL, jM, v, dF, dG, dH int32
	var dI, ax, jN, dJ, dK, dL, jO, jP, jQ, bz, dM, dN, bA, dO, dP, dQ int32
	var jR, jS, jT, jU, E, dR, dS, dT, dU, dV, jV, jW, jX, jY, dW, dX int32
	var jZ, j0, dY, j1, dZ, j2, j3, ay, d0, j4, j5, d1, d2, d3, j6, d4 int32
	var j7, d5, j8, j9, Y, d6, az, ka, cn, kb, co, d7, kc, kd, ke, kf int32
	var Z, d8, d9, cp, kg, kh, aS, ea, eb, ec, aT, ed, ee, ki, ef, kj int32
	var eg, kk, kl, d, eh, km, ei, kn, ej, ko, kp, w, kq, ek, kr, el int32
	var ks, kt, em, ku, kv, kw, kx, en, eo, cq, cr, cs, aU, j, ep, eq int32
	var F, ky, kz, kA, kB, er, kC, es, kD, kE, aA, et, eu, kF, kG, ct int32
	var ev, ew, bB, kH, aB, cu, ex, kI, kJ, kK, ey, ez, cv, eA, eB, bC int32
	var bD, q, eC, kL, kM, eD, kN, kO, kP, kQ, eE, bE, kR, kS, aa, eF int32
	var cw, eG, eH, eI, eJ, eK, kT, kU, eL, kV, kW, kX, kY, eM, eN, eO int32
	var f, kZ, k0, k1, k2, eP, eQ, eR, k3, k4, eS, eT, eU, eV, k5, cx int32
	var k6, aV, eW, eX, k7, k8, k9, eY, G, la, eZ, lb, e0, lc, ld, x int32
	var e1, e2, e3, le, lf, bF, bG, e4, e5, e6, e7, aC, e8, aW, e9, y int32
	var fa, fb, fc, fd, fe, ff, lg, lh, li, lj, fg, fh, fi, fj, fk, cy int32
	var aD, lk, fl, ll, fm, lm, ln, ab, fn, fo, bH, lo, lp, n, fp, fq int32
	var aX, fr, fs, ft, lq, lr, aY, fu, fv, fw, ls, lt, fx, fy, fz, fA int32
	var fB, cz, fC, fD, bI, lu, lv, lw, fE, aZ, lx, ly, lz, cA, fF, lA int32
	var fG, lB, lC, ac, fH, lD, lE, fI, fJ, fK, fL, fM, lF, cB, lG, lH int32
	var lI, lJ, lK, fN, lL, cC, lM, lN, a0, lO, cD, T, lP, fO, a1, fP int32
	var bJ, fQ, lQ, U, ad, ae, lR, fR, lS, fS, lT, lU, H, lV, fT, lW int32
	var fU, lX, lY, fV, lZ, l4, l5, l6, fW, fX, fY, fZ, f0, cE, f1, f2 int32
	var f3, f4, f5, f6, f7, f8, f9, bK, l7, l8, l9, ga, gb, gc, ma, mb int32
	var gd, ge, gf, gg, mc, cF, md, me, c, mf, a2, mg, mh, cG, mi, mj int32
	var mk, ml, gh, I, mm, mn, mo, mp, mq, cH, gi, gj, gk, gl, gm, gn int32
	var mr, cI, ms, a3, gp, gq, mt, mu, mv, gr, cJ, mw, a4, mx, my, cK int32
	var mz, mA, mB, mC, gs, J, mD, mE, mF, mG, mH, cL, gt, gu, gv, gw int32
	var mI, mJ, gx, t, gy, bL, mK, mL, gz, gA, gB, mM, aE, mN, mO, a5 int32
	var gC, gD, gE, af, mP, mQ, bM, cM, gF, gG, gH, gI, a6, gJ, cN, gK int32
	var k, gL, gM, gN, gO, a7, gP, mR, mS, gQ, gR, a8, gS, mT, gT, cO int32
	var gU, gV, a9, mU, mV, mW, mX, cP, gW, gX, mY, mZ, m0, ba, gY, cQ int32
	var gZ, g0, cR, g1, cS, cT, g2, g3, r, g4, g5, cU, m1, cV, aF, bb int32
	var g6, g7, g8, g9, m2, ha, hb, m3, m4, m5, hc, m6, m7, hd, he, s int32
	var z, hf, hg, m8, m9, hh, hi, cW, hj, na, hk, cX, bN, K, L, V int32
	var nb, nc, hl, nd, cY, hm, cZ, hn, c0, ho, c1, hp, hq, ne, nf, ng int32
	var hr, hs, ht, hu, bO, aG, hv, hw, nh, hx, ni, hy, nj, nk, u, hz int32
	var hA, nl, nm, bP, hB, c2, hC, hD, hE, hF, hG, hH, hI, bQ, nn, no int32
	var hJ, N, hK, np, nq, hL, hM, nr, ns, hN, hO, nt, nu, hP, hQ, hR int32
	var nv, nw, hS, hT, hU, hV, ag, nx, ny, W, nz, nA, c3, c4, hW, hX int32
	var hY, hZ, h0, c5, bc, h1, h2, h3, h4, h5, nB, nC, nD, nE, bd, nF int32
	var nG, nH, nI, bR, h6, h7, h8, h9, nJ, nK, nL, nM, nN, nO, ia, ib int32
	var c6, ic, id, ah, nP, ie, nQ, ig, nR, nS, O, ih, ii, ij, ik, nT int32
	var nU, bS, c7, il, im, in, io, ip, iq, ir, be, nV, bT, is, it, iu int32
	var iv, iw, ix, iy, iz, iA, iB, bU, c8, c9, nW, nX, nY, da, db, bV int32
	var nZ, bW, n0, n1, n2, n3, n4, bX, iC, iD, iE, n5, n6, n7, bf, ai int32
	var iF, bY, bZ, bg, iG, n8, n9, oa, g, h, i, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, bh, bi, bj, b0, bk, bl, bm, bn, bo, bp, bq, aH int32
	var aI, br, iQ, iR, iS, iT, ob, oc, b1, od, b2, oe, of, b3, iU, og int32
	var oh, A, iV, iW, b4, b5, iX, iY, iZ, i0, oi, oj, ok, ol, aJ, X int32
	var i1, i2, P, Q, R, aK, aj, B, ak, C, al, am, an, ao, ap, b6 int32
	var i3, i4, i5, i6, i7, i8, b7, i9, ja, b8, jb, jc, jd, dc, dd, de int32
	var df, dg, dh, di, aL, aM, aN, aO, aP, aQ, aR, je, jf, aq, ar, as int32
	var at, au, av, aw, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, p, l int32
	var b9, jq, jr, ca, js, jt, cb, ju, jv, bs, bt int32
	var om, on int64
	_, _, _, _, _, _, _, _ = jG, jN, jQ, kQ, kY, mX, m0, m5
	bu = 0
	jw = m.G0
	b = jw - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dj = m.G1
	om = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == bu {
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto v
	}
	if cc == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 79577
	jN = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bu
	}
	dJ = ax + 7868
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dJ
	if l2 < 1 {
		goto bw
	}
	dK = 3
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	if l2 < 1 {
		goto by
	}
	dL = ax + 29282
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dL
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, ax+107279, b)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bz == 0 {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dM {
		goto w
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dN
	if dN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
w:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bA == 0 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dO {
		goto x
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = dP
	if dP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
x:
	dQ = m.G1
	Fn2591(m, dQ+79555, 249, dQ+2886)
	a = m.M
	bs = 0
	bt = b
j:
	m.G0 = bt + 208
	return bs
b:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+160))
	if b9 == 0 {
		goto y
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jq {
		goto y
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jr
	if jr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
y:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if ca == 0 {
		goto z
	}
	js = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < js {
		goto z
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jt
	if jt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
z:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+168))
	if cb == 0 {
		bs = p
		bt = l
		goto j
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		bs = p
		bt = l
		goto j
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		bs = p
		bt = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bs = p
	bt = l
	goto j
k:
	if aq == 0 {
		goto A
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jg {
		goto A
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jh
	if jh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ji {
		goto B
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jj
	if jj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if av == 0 {
		goto C
	}
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto C
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jl
	if jl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
C:
	if au == 0 {
		goto D
	}
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jm {
		goto D
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jn
	if jn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
D:
	if at == 0 {
		p = ar
		l = as
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		p = ar
		l = as
		goto b
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		p = ar
		l = as
		goto b
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	p = ar
	l = as
	goto b
l:
	je = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < je {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jf
	if jf != 0 {
		aq = aL
		ar = aM
		as = b
		at = aN
		au = aO
		av = aP
		aw = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aq = aL
	ar = aM
	as = b
	at = aN
	au = aO
	av = aP
	aw = aQ
	goto k
ag:
	if di == 0 {
		aq = dc
		ar = dd
		as = b
		at = de
		au = df
		av = dg
		aw = dh
		goto k
	}
	aL = dc
	aM = dd
	aN = de
	aO = df
	aP = dg
	aQ = dh
	aR = di
	goto l
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		goto E
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i3 {
		goto E
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i4
	if i4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
E:
	if B == 0 {
		goto F
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i5 {
		goto F
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = i6
	if i6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i7 {
		goto G
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i8
	if i8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b7 == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i9 {
		goto H
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ja
	if ja != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b8 == 0 {
		goto I
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto I
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
I:
	jd = m.G1
	Fn2591(m, jd+79555, ak, jd+2886)
	a = m.M
	dc = aj
	dd = 0
	de = al
	df = am
	dg = an
	dh = ao
	di = ap
	goto ag
c:
	aK = 0
	aj = aK
	B = P
	ak = Q
	C = R
	al = aK
	am = aK
	an = aK
	ao = aK
	ap = aK
	goto d
bA:
	jR = m.G26
	if v == jR {
		goto ah
	}
	jS = m.G14
	if v == jS {
		goto ah
	}
	jT = m.G5
	if v != jT {
		goto bB
	}
ah:
	jU = m.G26
	dS = base.B2i32(v == jU)
bC:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto ai
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	if dS == dV {
		goto bD
	}
	jV = m.G26
	if o == jV {
		goto aj
	}
	jW = m.G14
	if o == jW {
		goto aj
	}
	jX = m.G5
	if o != jX {
		goto bE
	}
aj:
	jY = m.G26
	iQ = base.B2i32(o == jY)
bF:
	if iQ == 0 {
		goto bG
	}
	iR = m.G5
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < iS {
		p = iR
		l = b
		goto b
	}
	iT = m.G5
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS + 1
	p = iT
	l = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
bH:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	v = m.Env.PyObject_VectorcallMethod(m, jM, b+144, int32(-2147483647), dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = v
	dF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dF {
		goto ak
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dG
	if dG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ak:
	dH = 283
	if v != 0 {
		goto bA
	}
	dI = 0
	P = dI
	Q = dH
	R = dI
	goto c
ac:
	switch l2 + -1 {
	case 0:
		cj = bu
		ck = 0
		goto al
	case 1:
		dw = bu
		goto am
	case 2:
		goto bI
	default:
		goto bt
	}
v:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bw == 0 {
		goto i
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dt {
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = du
	if du != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto i
ad:
	cg = 0
	jx = m.G1
	jy = Fn2694(m, l3, l1+l2<<2, b+144, cg, b+160, l2, cc, jx+79577, cg)
	a = m.M
	if jy < cg {
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if dn != 0 {
		ch = dn
		goto bJ
	}
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bK
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bK:
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dp
	ch = dp
bJ:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dq != 0 {
		ci = dq
		goto bL
	}
	jB = m.G14
	dr = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dr {
		goto bM
	}
	jC = m.G14
	*(*int32)(unsafe.Add(a, uint32(jC))) = dr + 1
bM:
	ds = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds
	ci = ds
bL:
	if l2 != 0 {
		o = ci
		S = ch
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jD != 0 {
		o = ci
		S = ch
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv + 79577
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv + 107899
	jE = m.G16
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_Format(m, jF, bv+107279, b+112)
	a = m.M
	goto v
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dm = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dm {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dm + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cf
	goto ad
af:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dl {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dl + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ce
	goto ae
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dk {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dk + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cd
	goto af
al:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dy + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cl
	if ck != 0 {
		cm = ck
		goto bR
	}
	jH = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < dz {
		goto bS
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(jI))) = dz + 1
bS:
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	cm = dA
bR:
	if cj != 0 {
		o = cj
		S = cm
		goto m
	}
	jJ = m.G14
	dB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < dB {
		goto bT
	}
	jK = m.G14
	*(*int32)(unsafe.Add(a, uint32(jK))) = dB + 1
bT:
	dC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	o = dC
	S = cm
	goto m
am:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dx {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dx + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = by
	cj = dw
	ck = by
	goto al
bI:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dv + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bx
	dw = bx
	goto am
bu:
	dJ = ax + 8549
	goto bv
bw:
	dK = 1
	goto bx
by:
	dL = ax + 107899
	goto bz
bB:
	E = 0
	dR = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dR < E {
		aj = E
		B = E
		ak = dH
		C = E
		al = E
		am = E
		an = E
		ao = E
		ap = E
		goto d
	}
	dS = dR
	goto bC
bW:
	iX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+52))
	iZ = *(*int32)(unsafe.Add(a, uint32(iX)+56))
	if iZ == 0 {
		goto an
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+4))
	if i0 == 0 {
		goto an
	}
	oi = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, A, S)
	a = m.M
	aJ = oi
ao:
	X = 0
	if aJ == X {
		aj = X
		B = X
		ak = iW
		C = iV
		al = X
		am = X
		an = X
		ao = X
		ap = X
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i1 {
		p = aJ
		l = b
		goto b
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i2
	if i2 != 0 {
		p = aJ
		l = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = aJ
	l = b
	goto b
n:
	P = 0
	Q = b4
	R = b5
	goto c
bD:
	jZ = m.G5
	if S == jZ {
		goto ap
	}
	j0 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[3])))
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if dZ == 0 {
		goto bX
	}
	j2 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, e, dY)
	a = m.M
	ay = j2
bY:
	if ay != 0 {
		goto bZ
	}
	d0 = 0
	P = d0
	Q = 292
	R = d0
	goto c
bE:
	dW = 0
	dX = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dW <= dX {
		iQ = dX
		goto bF
	}
	P = 0
	Q = 284
	R = dW
	goto c
ap:
	ki = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[3])))
	kj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if eg == 0 {
		goto b0
	}
	kk = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, e, ef)
	a = m.M
	d = kk
b1:
	eh = 0
	if d != 0 {
		goto b2
	}
	P = 0
	Q = 294
	R = eh
	goto c
bX:
	j3 = m.Env.PyObject_GetAttr(m, e, dY)
	a = m.M
	ay = j3
	goto bY
bZ:
	j4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+84))
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if j5&33554432 != 0 {
		goto ap
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	j6 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[3])))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if d5 == d3 {
		goto b3
	}
	j8 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, e, d4)
	a = m.M
	Y = j8
b4:
	d6 = 0
	az = 293
	if Y != 0 {
		goto b5
	}
	P = d6
	Q = az
	R = 0
	goto c
b3:
	j9 = m.Env.PyObject_GetAttr(m, e, d4)
	a = m.M
	Y = j9
	goto b4
b5:
	ka = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[4])))
	kb = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if cn == kb {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(d7)+84))
	kd = m.G33
	if d7 == kd {
		goto ar
	}
	if kc&268435456 == 0 {
		goto ar
	}
b6:
	ke = m.Env.PyNumber_Remainder(m, cn, co)
	a = m.M
	Z = ke
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	if Z == 0 {
		P = d6
		Q = az
		R = Y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	aS = Fn2583(m, kh, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cp
	ea = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
at:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	if aS == ec {
		b4 = az
		b5 = cp
		goto n
	}
	aT = 0
	Fn2626(m, aS, aT, aT)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ed {
		b4 = az
		b5 = aT
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ee
	if ee != 0 {
		b4 = az
		b5 = aT
		goto n
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	P = 0
	Q = az
	R = aT
	goto c
ar:
	kf = m.Env.PyUnicode_Format(m, cn, co)
	a = m.M
	Z = kf
	goto b7
b0:
	kl = m.Env.PyObject_GetAttr(m, e, ef)
	a = m.M
	d = kl
	goto b1
b2:
	km = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[5])))
	kn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if ej == 0 {
		goto b8
	}
	ko = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, e, ei)
	a = m.M
	w = ko
b9:
	if w != 0 {
		goto ca
	}
	cr = 0
	cs = eh
au:
	aU = 0
	aj = aU
	B = cr
	ak = 295
	C = cs
	al = aU
	am = aU
	an = aU
	ao = aU
	ap = d
	goto d
b8:
	kp = m.Env.PyObject_GetAttr(m, e, ei)
	a = m.M
	w = kp
	goto b9
av:
	ep = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[6])))
	kA = m.Env.PyObject_HasAttrWithError(m, j, kz)
	a = m.M
	switch kA + 1 {
	case 0:
		aj = j
		B = F
		ak = 296
		C = F
		al = F
		am = F
		an = F
		ao = F
		ap = d
		goto d
	case 1:
		goto cb
	default:
	}
	kB = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[6])))
	kC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if es == 0 {
		goto cc
	}
	kD = m.T0[es].(func(*base.Module, int32, int32) int32)(m, j, er)
	a = m.M
	aA = kD
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aA
	if aA != 0 {
		goto ce
	}
	aH = 297
	aI = F
e:
	br = 0
	aj = j
	B = br
	ak = aH
	C = aI
	al = br
	am = br
	an = br
	ao = br
	ap = d
	goto d
ca:
	kq = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[7])))
	kr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kr)+64))
	if el == 0 {
		goto cf
	}
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+14230)
	a = m.M
	if kt != 0 {
		goto ax
	}
	em = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, w, ek, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if em != 0 {
		j = em
		goto av
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto ax
	}
	kv = m.G1
	kw = m.G24
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+53532)
	a = m.M
ax:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = en
	cr = w
	cs = en
	goto au
cf:
	eo = 0
	cq = m.Env.PyObject_Call(m, w, ek, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cq
	if cq != 0 {
		j = cq
		goto av
	}
	cr = w
	cs = eo
	goto au
f:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kZ = m.G26
	if o == kZ {
		goto ay
	}
	k0 = m.G14
	if o == k0 {
		goto ay
	}
	k1 = m.G5
	if o != k1 {
		goto cg
	}
ay:
	k2 = m.G26
	eR = base.B2i32(o == k2)
ch:
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+84))
	eS = k4 & 268435456
	if eR != 0 {
		goto ci
	}
	eT = 0
	if eS != 0 {
		goto cj
	}
	bf = 0
	ai = d
J:
	iF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iF {
		bY = eT
		bZ = bf
		bg = ai
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iF + 1
	bY = eT
	bZ = bf
	bg = ai
K:
	iG = 0
	aL = f
	aM = bg
	aN = iG
	aO = iG
	aP = bY
	aQ = bZ
	aR = bg
	goto l
az:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = eO
	goto f
cb:
	kF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kG = m.G33
	if kF != kG {
		goto ck
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ct {
		ew = ct
		goto cl
	}
	ev = ct + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ev
	ew = ev
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	aB = j
	cu = ew
cm:
	if 1073741823 < cu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cu + 1
cn:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aB
	kK = m.Env.PyObject_VectorcallMethod(m, kJ, b+144, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kK
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ey {
		goto aA
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ez
	if ez != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	eA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aB:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bC
	bD = 300
	q = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if q == bC {
		aH = bD
		aI = bC
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kL = m.G33
	if eC == kL {
		goto aC
	}
	kM = m.G5
	if q == kM {
		goto aC
	}
	eD = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eD + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = m.G16
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, eD+29047, b+96)
	a = m.M
	aH = bD
	aI = bC
	goto e
cc:
	kE = m.Env.PyObject_GetAttr(m, j, er)
	a = m.M
	aA = kE
	goto cd
ce:
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		f = aA
		goto f
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu == 0 {
		eO = aA
		goto az
	}
	f = aA
	goto f
ck:
	bB = m.Env.PyObject_Str(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bB
	if bB == 0 {
		aH = 300
		aI = F
		goto e
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bB)))
	aB = bB
	cu = kH
	goto cm
aC:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eE + 1
co:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	aa = m.Env.PyObject_VectorcallMethod(m, kS, b+144, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aa
	eF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eF {
		goto L
	}
	cw = eF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cw
	if cw != 0 {
		eH = cw
		goto cp
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG
cp:
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eJ
	if aa == eJ {
		aH = bD
		aI = bE
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kT = m.G33
	if eK == kT {
		goto cq
	}
	kU = m.G5
	if aa != kU {
		eL = m.G1
		kV = *(*int32)(unsafe.Add(a, uint32(eK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = eL + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = kV
		kW = m.G16
		kX = *(*int32)(unsafe.Add(a, uint32(kW)))
		kY = m.Env.PyErr_Format(m, kX, eL+29047, b+80)
		a = m.M
		aH = bD
		aI = bE
		goto e
	}
cq:
	eM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eM {
		f = aa
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eN
	if eN != 0 {
		f = aa
		goto f
	}
	eO = aa
	goto az
g:
	aj = f
	B = bk
	ak = bl
	C = bm
	al = bn
	am = bo
	an = bp
	ao = bq
	ap = d
	goto d
h:
	b0 = 0
	bk = bh
	bl = bi
	bm = bj
	bn = b0
	bo = b0
	bp = b0
	bq = b0
	goto g
cg:
	eP = 0
	eQ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eP <= eQ {
		eR = eQ
		goto ch
	}
	bh = 0
	bi = 302
	bj = eP
	goto h
aD:
	iP = 0
	bh = iP
	bi = 303
	bj = iP
	goto h
aE:
	bh = 0
	bi = e1
	bj = iO
	goto h
aF:
	iN = 0
	bk = iI
	bl = iJ
	bm = iK
	bn = iL
	bo = iN
	bp = iN
	bq = iM
	goto g
a:
	iH = 0
	iI = iH
	iJ = g
	iK = h
	iL = iH
	iM = i
	goto aF
cr:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n8, n9, oa)
	a = m.M
	g = da
	h = 0
	i = bV
	goto a
M:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nZ)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bW
	Fn2567(m, db)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, n0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bW
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, n1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	n2 = m.G51
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = Fn2713(m, aD, n3)
	a = m.M
	if n4 == bW {
		goto cr
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = iC
	if bX == iC {
		goto N
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto N
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
N:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, aD, n5, n6, n7)
	a = m.M
	bf = bV
	ai = d
	goto J
O:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, nW, nX, nY)
	a = m.M
	da = c8
	db = c9
	bV = n
	goto M
ci:
	if eS == 0 {
		goto cs
	}
	a0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	cD = lO
ct:
	T = *(*int32)(unsafe.Add(a, uint32(cD)))
	if T == 0 {
		goto cu
	}
	lP = m.G5
	if T != lP {
		goto cv
	}
cu:
	fO = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if fO != 0 {
		cD = fO
		goto ct
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a1
	U = a1
	ad = a1
	ae = a1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	lR = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[10])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fS == 0 {
		goto cx
	}
	lT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, d, fR)
	a = m.M
	H = lT
cy:
	if H == 0 {
		goto o
	}
	lV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[11])))
	lW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(lW)+64))
	if fU == 0 {
		goto cz
	}
	lX = m.G1
	lY = m.Env.Py_EnterRecursiveCall(m, lX+14230)
	a = m.M
	if lY != 0 {
		goto o
	}
	fV = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, H, fT, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fV != 0 {
		fY = fV
		goto aG
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ != 0 {
		goto o
	}
	l4 = m.G1
	l5 = m.G24
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetString(m, l6, l4+53532)
	a = m.M
o:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bK
	Fn2567(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bK
	l7 = m.G51
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = Fn2713(m, a0, l8)
	a = m.M
	if l9 != 0 {
		goto cA
	}
	gg = 315
cB:
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	bh = 0
	bi = gg
	bj = bK
	goto h
cj:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eU
	eV = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[12])))
	cx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[13])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, k5, cx, k6)
	a = m.M
	if aV == eU {
		goto cC
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		G = aV
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eW + 1
	G = aV
aH:
	la = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[14])))
	lb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e0 == 0 {
		goto cD
	}
	lc = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, G, eZ)
	a = m.M
	x = lc
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x
	e1 = 303
	if x != 0 {
		goto cF
	}
	bh = G
	bi = e1
	bj = 0
	goto h
cC:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cG
	}
	k7 = m.G20
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, eX, k8)
	a = m.M
	if k9 == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	eY = Fn2594(m, cx)
	a = m.M
	if eY == 0 {
		goto aD
	}
	G = eY
	goto aH
cD:
	ld = m.Env.PyObject_GetAttr(m, G, eZ)
	a = m.M
	x = ld
	goto cE
cF:
	e2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e2 {
		goto aI
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e3
	if e3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	le = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lf = m.G32
	if le == lf {
		goto cH
	}
	aC = 0
	e8 = b + 148
	aW = x
	e9 = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	y = Fn2583(m, aW, e8, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	if aC == 0 {
		goto P
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fa {
		goto P
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fb
	if fb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
P:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aJ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fe
	if fe != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aJ:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ff
	if y == ff {
		iO = fc
		goto aE
	}
	lg = m.G26
	if y == lg {
		goto aK
	}
	lh = m.G14
	if y == lh {
		goto aK
	}
	li = m.G5
	if y != li {
		goto cJ
	}
aK:
	lj = m.G26
	fi = base.B2i32(y == lj)
cK:
	fj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	if fi == cy {
		bf = cy
		ai = d
		goto J
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aD, b+192, b+188, b+184)
	a = m.M
	lk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[10])))
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fm == 0 {
		goto cL
	}
	lm = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, d, fl)
	a = m.M
	ab = lm
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	fn = 305
	if ab != 0 {
		goto cN
	}
	fo = 0
	da = fn
	db = fo
	bV = fo
	goto M
cH:
	bF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e4 + 1
cO:
	e5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e5 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bG
	e6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e6 {
		goto aM
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e7
	if e7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	aC = bF
	e8 = b + 144
	aW = bG
	e9 = 2
	goto cI
cJ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if fh < fg {
		iO = fg
		goto aE
	}
	fi = fh
	goto cK
cL:
	ln = m.Env.PyObject_GetAttr(m, d, fl)
	a = m.M
	ab = ln
	goto cM
cN:
	bH = 0
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[11])))
	n = Fn2627(m, ab, lp, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	if n == bH {
		da = fn
		db = bH
		bV = bH
		goto M
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fp {
		goto aN
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fq
	if fq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, aX, b+180, b+176, b+172)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fr {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fr + 1
cQ:
	fs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fs + 1
cR:
	ft = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	aY = m.Env.PyObject_VectorcallMethod(m, lr, b+144, int32(-2147483646), int32(0))
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aO:
	if aY == 0 {
		fE = n
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	fw = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	fx = m.Env.PyObject_VectorcallMethod(m, lt, b+144, int32(-2147483645), int32(0))
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto aQ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fz
	if fz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fA {
		goto aR
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fB
	if fB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	if fx == cz {
		fE = cz
		goto aP
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aS
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bI
	lu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2567(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bI
	lv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2567(m, lv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bI
	lw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2567(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bI
	fN = fx
cS:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2567(m, lL)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	lM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn2567(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	lN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2567(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	bf = n
	ai = fN
	goto J
aP:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aZ
	Fn2567(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	lx = m.G52
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = Fn2713(m, aX, ly)
	a = m.M
	if lz == 0 {
		c8 = 307
		c9 = aZ
		goto O
	}
	cA = m.G1
	Fn2591(m, cA+79555, 307, cA+2886)
	a = m.M
	Fn2705(m, aX, b+196, b+204, b+200)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[18])))
	lA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cT
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, n, fF)
	a = m.M
	ac = lB
cU:
	fH = 309
	if ac == 0 {
		c8 = fH
		c9 = aZ
		goto O
	}
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[19])))
	fI = Fn2627(m, ac, lE, 0)
	a = m.M
	if fI != 0 {
		goto cV
	}
	c8 = fH
	c9 = ac
	goto O
cT:
	lC = m.Env.PyObject_GetAttr(m, n, fF)
	a = m.M
	ac = lC
	goto cU
cV:
	fJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, lF)
	a = m.M
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cB
	lG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cB
	lH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	lI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2714(m, aX, lI, lJ, lK)
	a = m.M
	fN = fI
	goto cS
p:
	mf = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[20])))
	mg = m.G5
	if a2 != mg {
		goto cW
	}
	mh = m.G5
	if f != mh {
		goto q
	}
Q:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	gn = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[12])))
	cI = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[21])))
	ms = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, mr, cI, ms)
	a = m.M
	if a3 == gm {
		goto cX
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gp {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gp + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a3
	ah = a3
cZ:
	nP = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[22])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if ig == 0 {
		goto c0
	}
	nR = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, ah, ie)
	a = m.M
	O = nR
c1:
	ih = 325
	if O == 0 {
		bU = ih
		goto r
	}
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ii {
		goto aV
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ij
	if ij != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ik
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G32
	if nT == nU {
		goto c2
	}
	ip = -2147483647
	iq = ik
	ir = b + 148
	be = O
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iq
	nV = Fn2583(m, be, ir, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nV
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT == 0 {
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < is {
		goto R
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = it
	if it != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iv {
		goto aW
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iw
	if iw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ix == 0 {
		g = ih
		h = iu
		i = c
		goto a
	}
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iy
	iz = ix
	iA = iy
c4:
	iB = 0
	aL = f
	aM = iz
	aN = iB
	aO = iB
	aP = iA
	aQ = c
	aR = d
	goto l
cs:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		c = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f9 + 1
	c = d
	goto p
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = T
	fP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fP {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fP + 1
c5:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bJ
	fQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fQ {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fQ + 1
c6:
	lQ = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	U = lQ
	ad = T
	ae = bJ
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, d, fR)
	a = m.M
	H = lU
	goto cy
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fZ {
		goto aX
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f0
	if f0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cE
	if ae == cE {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f3
	if ad == f3 {
		goto T
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f4 {
		goto T
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f5
	if f5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f6
	if U == f6 {
		goto U
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f7 {
		goto U
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f8
	if f8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	c = fY
	goto p
cz:
	fW = 0
	fX = m.Env.PyObject_Call(m, H, fT, fW)
	a = m.M
	if fX == fW {
		goto o
	}
	fY = fX
	goto aG
c7:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, mc)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cF
	md = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cF
	me = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2567(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cF
	Fn2714(m, a0, ae, ad, U)
	a = m.M
	c = gd
	goto p
cA:
	ga = m.G1
	Fn2591(m, ga+79555, 315, ga+2886)
	a = m.M
	Fn2705(m, a0, b+204, b+200, b+196)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
c8:
	gc = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	gd = m.Env.PyObject_VectorcallMethod(m, mb, b+144, int32(-2147483646), int32(0))
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	if gd != 0 {
		goto c7
	}
	gg = 321
	goto cB
r:
	g = bU
	h = 0
	i = c
	goto a
c9:
	mw = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[24])))
	mx = m.G5
	if a4 != mx {
		goto da
	}
	my = m.G5
	if f != my {
		goto s
	}
V:
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[25])))
	gx = Fn2582(m, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gx
	t = 329
	if gx == 0 {
		bU = t
		goto r
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
db:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	gz = m.Env.PyObject_VectorcallMethod(m, mL, b+144, int32(-2147483647), bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gA {
		aE = gz
		goto dc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gB
	if gB != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dd:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aE = mM
dc:
	if aE == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[27])))
	a5 = m.Env.PyBytes_Join(m, mO, aE)
	a = m.M
	if a5 == 0 {
		g = t
		h = bL
		i = c
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gC {
		goto aZ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gD
	if gD != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aZ:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gE
	af = *(*int32)(unsafe.Add(a, uint32(b)+200))
	mP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mQ = m.G32
	if mP == mQ {
		goto de
	}
	a6 = af
	gJ = b + 148
	cN = gE
	gK = -2147483647
df:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	k = Fn2583(m, a6, gJ, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	Fn2567(m, cN)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gL {
		goto a0
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gM
	if gM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	gN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gN {
		goto a1
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gO
	if gO != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a7
	if k == a7 {
		g = t
		h = a7
		i = c
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mR = m.G13
	if gP == mR {
		goto dg
	}
	mS = m.G11
	if gP != mS {
		goto dh
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gQ != 2 {
		a9 = gQ
		goto a2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gS {
		gT = gR
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gS + 1
	mT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gT = mT
di:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a8
	cO = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gU <= 1073741823 {
		g0 = gU
		cR = cO
		g1 = a8
		goto a3
	}
	cS = cO
	cT = a8
a4:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	s = cS
	z = cT
W:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m8 = m.G11
	if hg == m8 {
		goto dj
	}
	m9 = m.G13
	if hg != m9 {
		goto dk
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = s
	hh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hh {
		cX = 0
		bN = hf
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hh + 1
	hi = 0
	cX = hi
	bN = hi
a6:
	K = cX
	L = 0
X:
	V = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if bN != 0 {
		goto dl
	}
	nb = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nc = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if nb != nc {
		goto dm
	}
	if hl <= K {
		goto t
	}
	nd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(nd+K<<2)))
	hm = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hm < 1073741824 {
		c0 = cY
		ho = hm
		goto a7
	}
	c1 = cY
a8:
	bO = K + 1
	aG = c1
dn:
	if L == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	nh = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[28])))
	ni = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(ni)+72))
	if hy == 0 {
		goto do
	}
	nj = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, e, hx)
	a = m.M
	u = nj
dp:
	hz = 0
	if u == hz {
		goto a9
	}
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hA + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	bP = m.Env.PyObject_VectorcallMethod(m, nm, b+144, int32(-2147483645), int32(0))
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(u)))
	if hB < 1073741824 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
Z:
	if bP == 0 {
		goto a9
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		K = bO
		L = aG
		goto X
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		K = bO
		L = aG
		goto X
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	K = bO
	L = aG
	goto X
ba:
	if gl == 0 {
		goto c9
	}
	goto Q
q:
	gh = 324
	I = m.Env.PyObject_RichCompare(m, f, a2, int32(2))
	a = m.M
	if I == 0 {
		bU = gh
		goto r
	}
	mm = m.G26
	if I == mm {
		goto bb
	}
	mn = m.G14
	if I == mn {
		goto bb
	}
	mo = m.G5
	if I != mo {
		goto ds
	}
bb:
	mp = m.G26
	cH = base.B2i32(I == mp)
dt:
	gi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	gk = 0
	if cH < gk {
		g = gh
		h = gk
		i = c
		goto a
	}
	gl = cH
	goto ba
cW:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mi = m.G25
	if cG == mi {
		goto q
	}
	mj = m.G27
	if cG != mj {
		goto du
	}
	if f == a2 {
		goto Q
	}
	goto q
du:
	mk = m.G33
	if cG != mk {
		goto q
	}
	if f == a2 {
		goto Q
	}
	ml = m.Env.PyUnicode_Equal(m, f, a2)
	a = m.M
	gl = base.B2i32(ml != 0)
	goto ba
ds:
	mq = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cH = mq
	goto dt
cX:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bd
	}
	mt = m.G20
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	mv = m.Env.PyErr_GivenExceptionMatches(m, gq, mu)
	a = m.M
	if mv != 0 {
		goto dv
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gr
	g = 325
	h = gr
	i = c
	goto a
bd:
	cJ = Fn2594(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
	if cJ != 0 {
		ah = cJ
		goto cZ
	}
	g = 325
	h = 0
	i = c
	goto a
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
be:
	id = 0
	bk = id
	bl = 330
	bm = hj
	bn = id
	bo = s
	bp = z
	bq = c
	goto g
a9:
	bk = 0
	bl = 331
	bm = hz
	bn = aG
	bo = s
	bp = z
	bq = c
	goto g
dw:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hH + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	hI = 0
	bQ = 333
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[30])))
	hJ = Fn2740(m, f, no)
	a = m.M
	if hJ < hI {
		g = bQ
		h = hI
		i = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if hJ != 0 {
		goto aa
	}
	hK = 0
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[31])))
	hL = Fn2740(m, N, nq)
	a = m.M
	if hL < hK {
		g = bQ
		h = hK
		i = c
		goto a
	}
	if hL != 0 {
		goto aa
	}
	hM = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[32])))
	hN = Fn2740(m, N, ns)
	a = m.M
	if hN < hM {
		g = bQ
		h = hM
		i = c
		goto a
	}
	if hN != 0 {
		goto aa
	}
	hO = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[33])))
	hP = Fn2740(m, N, nu)
	a = m.M
	if hP < hO {
		g = bQ
		h = hO
		i = c
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hQ {
		goto bf
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hR
	if hR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	if hP != 0 {
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(nv)+87)))
	if nw&16 == 0 {
		goto dy
	}
	hS = 0
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if hT <= 1073741823 {
		goto dz
	}
	c6 = hS
bg:
	ic = 0
	aL = f
	aM = c
	aN = ic
	aO = ic
	aP = c6
	aQ = c
	aR = d
	goto l
bh:
	if gw == 0 {
		goto dw
	}
	goto V
s:
	gs = 326
	J = m.Env.PyObject_RichCompare(m, f, a4, int32(2))
	a = m.M
	if J == 0 {
		bU = gs
		goto r
	}
	mD = m.G26
	if J == mD {
		goto bi
	}
	mE = m.G14
	if J == mE {
		goto bi
	}
	mF = m.G5
	if J != mF {
		goto dA
	}
bi:
	mG = m.G26
	cL = base.B2i32(J == mG)
dB:
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	gv = 0
	if cL < gv {
		g = gs
		h = gv
		i = c
		goto a
	}
	gw = cL
	goto bh
da:
	cK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mz = m.G25
	if cK == mz {
		goto s
	}
	mA = m.G27
	if cK != mA {
		goto dC
	}
	if f == a4 {
		goto V
	}
	goto s
dC:
	mB = m.G33
	if cK != mB {
		goto s
	}
	if f == a4 {
		goto V
	}
	mC = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gw = base.B2i32(mC != 0)
	goto bh
dA:
	mH = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cL = mH
	goto dB
de:
	bM = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gF {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gF + 1
dD:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gG {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gG + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bM
	gH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gH {
		goto bk
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gI
	if gI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	a6 = bM
	gJ = b + 144
	cN = cM
	gK = 2
	goto df
dh:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r == 0 {
		g = t
		h = a7
		i = c
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bl
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g5
	if g5 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bl:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
	m1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(m1)+112))
	aF = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	if aF == cU {
		g6 = cU
		goto dF
	}
	bb = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bb != 0 {
		goto dG
	}
	g6 = 1
dF:
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g7 {
		goto bm
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g8
	if g8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	g9 = 0
	m2 = Fn2729(m)
	a = m.M
	if m2 != 0 {
		g = t
		h = g9
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g6
	ha = m.G1
	if aF != 0 {
		goto dH
	}
	hb = 29282
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha + hb
	m3 = m.G34
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, ha+56102, b+64)
	a = m.M
	g = t
	h = g9
	i = c
	goto a
a3:
	*(*int32)(unsafe.Add(a, uint32(cR))) = g0 + 1
	cS = cR
	cT = g1
	goto a4
dJ:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	gY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gY {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gY + 1
dK:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= gZ {
		cS = cQ
		cT = ba
		goto a4
	}
	g0 = gZ
	cR = cQ
	g1 = ba
	goto a3
a2:
	if a9 < 3 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	mU = m.G1
	mV = m.G34
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_Format(m, mW, mU+107363, b+32)
	a = m.M
	g = t
	h = a7
	i = c
	goto a
dg:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gV == 2 {
		goto dJ
	}
	a9 = gV
	goto a2
dL:
	cP = 0
	if a9 < cP {
		g = t
		h = cP
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	gW = m.G1
	if a9 == 1 {
		goto dM
	}
	gX = 29282
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gW + gX
	mY = m.G34
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, gW+56102, b+48)
	a = m.M
	g = t
	h = cP
	i = c
	goto a
dM:
	gX = 107899
	goto dN
dG:
	hc = 0
	m6 = m.T0[cV].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	m7 = Fn2728(m, m6, 2)
	a = m.M
	if hc <= m7 {
		goto dO
	}
	iI = bb
	iJ = t
	iK = r
	iL = hc
	iM = c
	goto aF
dH:
	hb = 107899
	goto dI
dO:
	hd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hd {
		s = bb
		z = aF
		goto W
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = he
	if he != 0 {
		s = bb
		z = aF
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = bb
	z = aF
	goto W
dk:
	cW = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cW
	hj = 0
	if cW == hj {
		goto be
	}
	na = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(na)+112))
	if hk == 0 {
		goto be
	}
	cX = -1
	bN = hk
	goto a6
t:
	hs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hs {
		goto bn
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ht
	if ht != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hu {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hu + 1
dP:
	dc = f
	dd = z
	de = L
	df = s
	dg = z
	dh = c
	di = d
	goto ag
dl:
	hp = m.T0[bN].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hp != 0 {
		bO = K
		aG = hp
		goto dn
	}
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto t
	}
	ne = m.G15
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn2615(m, hq, nf)
	a = m.M
	if ng != 0 {
		goto dQ
	}
	hr = 0
	bk = hr
	bl = 330
	bm = hr
	bn = L
	bo = s
	bp = z
	bq = c
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(c0))) = ho + 1
	c1 = c0
	goto a8
dm:
	if hl <= K {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(V+K<<2+16)))
	hn = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hn {
		c1 = cZ
		goto a8
	}
	c0 = cZ
	ho = hn
	goto a7
dQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
do:
	nk = m.Env.PyObject_GetAttr(m, e, hx)
	a = m.M
	u = nk
	goto dp
dr:
	c2 = hB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 == 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hD = c2
dS:
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto Z
dR:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		goto Z
	}
	hD = hC
	goto dS
dy:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ib {
		bY = ia
		bZ = c
		bg = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ib + 1
	bY = ia
	bZ = c
	bg = d
	goto K
dz:
	*(*int32)(unsafe.Add(a, uint32(c))) = hT + 1
	c6 = hS
	goto bg
u:
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2712(m, ag, b+192, b+188, b+184)
	a = m.M
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[34])))
	W = Fn2582(m, ny)
	a = m.M
	if W == 0 {
		goto bo
	}
	nz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nA = m.G32
	if nz == nA {
		goto dT
	}
	h0 = b + 148
	c5 = 0
	bc = W
	h1 = -2147483647
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	h2 = Fn2583(m, bc, h0, h1)
	a = m.M
	Fn2567(m, c5)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h3 {
		goto bp
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = h4
	if h4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bp:
	if h2 == 0 {
		goto bo
	}
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h5
	nB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nB, nC, nD)
	a = m.M
	iz = h2
	iA = h5
	goto c4
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto u
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto u
bo:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2567(m, nE)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	nF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2567(m, nF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	nG = m.G34
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = Fn2713(m, ag, nH)
	a = m.M
	if nI == bd {
		goto dV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = h6
	if bR == h6 {
		goto ab
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h7 {
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h8
	if h8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dW:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nJ, nK, nL)
	a = m.M
	c6 = 0
	goto bg
dT:
	c3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < hW {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = hW + 1
dX:
	hX = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = hX + 1
dY:
	hY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hY {
		goto bq
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hZ
	if hZ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	h0 = b + 144
	c5 = c4
	bc = c3
	h1 = 2
	goto dU
dV:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2714(m, ag, nM, nN, nO)
	a = m.M
	g = 335
	h = bd
	i = c
	goto a
c0:
	nS = m.Env.PyObject_GetAttr(m, ah, ie)
	a = m.M
	O = nS
	goto c1
c2:
	bS = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bS
	c7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	il = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < il {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = il + 1
dZ:
	im = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < im {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = im + 1
d0:
	in = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < in {
		goto br
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = io
	if io != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
br:
	ip = 2
	iq = bS
	ir = b + 144
	be = c7
	goto c3
bG:
	ob = m.G5
	oc = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[3])))
	od = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if S != ob {
		goto d1
	}
	if b2 == 0 {
		goto d2
	}
	oe = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	b3 = oe
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b3
	if b3 != 0 {
		p = b3
		l = b
		goto b
	}
	iU = 0
	P = iU
	Q = 287
	R = iU
	goto c
d1:
	if b2 == 0 {
		goto d4
	}
	og = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	A = og
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	iV = 0
	iW = 289
	if A != 0 {
		goto bW
	}
	b4 = iW
	b5 = iV
	goto n
d2:
	of = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	b3 = of
	goto d3
d4:
	oh = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	A = oh
	goto d5
an:
	if iY == 0 {
		goto d6
	}
	oj = *(*int32)(unsafe.Add(a, uint32(iY)+12))
	if oj != 0 {
		ok = Fn2741(m, A, S)
		a = m.M
		aJ = ok
		goto ao
	}
d6:
	ol = Fn2742(m, A, S)
	a = m.M
	aJ = ol
	goto ao
}
func Fn6926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, jP, b, c, jQ, jR, cd, du, jS, jT, jU, dv, jV, ce, jW, aU int32
	var dw, dx, jX, jY, jZ, dy, cf, cg, ch, dz, ci, cj, ck, cl, dA, dB int32
	var dC, dD, dE, j0, j1, dF, j2, cm, cn, co, dG, dH, dI, W, j3, j4 int32
	var bu, cp, dJ, dK, dL, dM, dN, aV, ax, dO, j5, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, j6, cq, j7, aW, dY, dZ, j8, j9, ka, d0, ag, kb int32
	var d1, d2, d3, kc, d4, cr, kd, d5, ke, kf, ay, aX, kg, d6, d7, kh int32
	var d8, cs, ki, d9, kj, kk, ct, kl, ea, cu, km, eb, kn, ko, cv, kp int32
	var ec, cw, kq, ed, kr, ks, cx, kt, ee, cy, ku, ef, kv, kw, cz, kx int32
	var cA, eg, ky, kz, eh, kA, ei, cB, kB, ej, kC, kD, cC, cD, kE, ek int32
	var cE, kF, el, kG, kH, cF, kI, em, cG, kJ, en, kK, kL, cH, eo, ah int32
	var ep, kM, kN, kO, ai, eq, kP, kQ, j, er, es, et, eu, ev, kR, kS int32
	var ew, ex, cI, ey, kT, cJ, bv, ez, kU, eA, bw, eB, eC, aY, kV, kW int32
	var kX, kY, eD, eE, eF, kZ, k0, k1, bx, eG, aZ, eH, a0, eI, a1, a2 int32
	var a3, eJ, eK, r, eL, eM, k2, k3, by, aj, a4, k4, a5, k5, k6, k7 int32
	var eN, eO, eP, eQ, eR, eS, a6, a7, a8, bz, k8, k9, X, la, eT, lb int32
	var eU, lc, ld, ak, eV, eW, eX, le, eY, eZ, e0, e1, lf, lg, lh, li int32
	var H, e2, lj, lk, bA, a9, e3, e4, e5, e6, e7, ll, e8, cK, e9, lm int32
	var fa, fb, ln, lo, Y, lp, lq, cL, cM, fc, fd, fe, ff, cN, ba, fg int32
	var fh, lr, ls, fi, bb, fj, fk, fl, fm, fn, lt, lu, I, fo, bB, lv int32
	var lw, J, lx, fp, cO, ly, fq, lz, lA, az, lB, lC, cP, cQ, fr, fs int32
	var ft, fu, fv, bc, cR, fw, lD, K, fx, fy, fz, fA, fB, fC, lE, fD int32
	var lF, aA, fE, fF, cS, lG, lH, aB, fG, fH, lI, lJ, bC, cT, fI, fJ int32
	var fK, fL, fM, fN, bd, bD, lK, lL, al, fO, be, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, lM, lN, Z, lO, fZ, lP, f0, lQ, lR, am, f1 int32
	var f2, cU, f3, lS, f4, f5, f6, f7, bf, lT, lU, lV, lW, cV, f8, f9 int32
	var lX, ga, cW, lY, gb, lZ, l3, z, l4, l5, l6, l7, gc, gd, E, F int32
	var cX, ge, gf, gg, gh, gi, gj, bg, gk, l8, l9, ma, mb, mc, md, me int32
	var an, gl, mf, mg, ao, gm, gn, mh, mi, aC, gp, cY, mj, mk, L, ml int32
	var mm, bE, cZ, gq, gr, gs, gt, c0, bh, gu, gv, c1, bi, gw, gx, gy int32
	var gz, gA, gB, mn, c2, bj, ap, gC, gD, mo, c3, aq, mp, gE, c4, gF int32
	var c5, gG, mq, aD, aE, aF, gH, mr, gI, c6, ms, gJ, mt, mu, A, c7 int32
	var gK, mv, mw, mx, aG, gL, c8, gM, gN, gO, gP, gQ, gR, my, bF, gS int32
	var gT, aH, l, n, o, p, mz, gU, mA, gV, mB, mC, ar, gW, gX, mD int32
	var mE, gY, c9, mF, gZ, mG, mH, N, mI, g0, da, mJ, g1, mK, mL, g2 int32
	var g3, g4, mM, g5, db, mN, g6, mO, mP, O, bk, mQ, g7, mR, g8, mS int32
	var mT, q, g9, ha, hb, mU, hc, dc, mV, hd, mW, mX, P, dd, mY, he int32
	var mZ, hf, m0, m1, Q, hg, hh, m2, hi, m3, hj, m4, m5, as, aI, hk int32
	var hl, hm, hn, ho, hp, hq, hr, m6, m7, bl, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, de, df, hB, m8, R, m9, na, bG, bH, hC, hD, hE, hF int32
	var bm, aJ, hG, hH, nb, nc, nd, hI, aK, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, bI, hR, hS, dg, hT, hU, bn, bo, bp, bq, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, bJ, bK, h3, h4, h5, h6, g, h, f, i, k, bL, h7 int32
	var h8, bM, h9, ia, ib, ne, nf, ng, aL, nh, ic, ni, nj, nk, id, nl int32
	var nm, nn, no, at, ie, ig, ih, ii, ij, ik, il, np, im, nq, nr, in int32
	var ns, G, aa, br, aM, ab, nt, nu, nv, nw, nx, dh, io, ip, ny, nz int32
	var nA, nB, di, S, aN, T, iq, bN, ir, is, it, iu, bs, bO, iv, iw int32
	var bP, ix, iy, iz, bQ, iA, iB, iC, bR, iD, iE, iF, bS, iG, iH, iI int32
	var iJ, iK, iL, iM, aO, dj, dk, iN, iO, bT, iP, nC, nD, nE, dl, nF int32
	var nG, aP, iQ, iR, iS, iT, dm, iU, iV, iW, iX, nH, iY, iZ, s, nI int32
	var nJ, i0, nK, i1, nL, nM, nN, i2, nO, nP, nQ, nR, au, i3, i4, dn int32
	var i5, i6, i7, i8, i9, nS, bU, ja, jb, do, dp, dq, jc, ac, jd, je int32
	var nT, jf, jg, bt, av, jh, ji, jj, jk, aQ, jl, jm, jn, jo, bV, bW int32
	var jp, jq, jr, dr, ds, js, jt, ju, nU, nV, nW, nX, nY, bX, bY, bZ int32
	var b0, b1, b2, dt, jv, jw, d, e, B, C, D, jx, b3, b4, b5, b6 int32
	var b7, b8, b9, jy, jz, jA, jB, u, v, w, t, x, y, ca, jC, jD int32
	var jE, jF, aw, aR, ad, U, aS, cb, jG, jH, jI, jJ, nZ, jK, V, ae int32
	var af, n0, jL, jM int32
	var jN, jO, cc int64
	_, _, _ = kY, k1, nY
	aT = 0
	jP = m.G0
	b = jP - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch jQ {
	case 0:
		goto bp
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	case 4:
		goto bt
	case 5:
		goto bu
	case 6:
		goto bv
	default:
		jL = b
		jM = aT
	}
bw:
	m.G0 = jL + 96
	return jM
f:
	n0 = *(*int32)(unsafe.Add(a, uint32(af)+92))
	jL = af
	jM = n0
	goto bw
e:
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = -1
	Fn6268(m, V)
	a = m.M
	af = ae
	goto f
i:
	cb = *(*int32)(unsafe.Add(a, uint32(ad)+80))
	if cb == 0 {
		goto o
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jG {
		goto o
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jH
	if jH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		goto p
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	nZ = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if nZ == 0 {
		V = aw
		ae = ad
		goto e
	}
	Fn6696(m, 0)
	a = m.M
	jK = m.G1
	Fn6255(m, jK+71766, aS, jK+2714)
	a = m.M
	V = aw
	ae = ad
	goto e
d:
	ca = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if ca == 0 {
		goto q
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jC {
		goto q
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jD
	if jD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
q:
	if w == 0 {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	jE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jE {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jF
	if jF != 0 {
		aw = u
		aR = v
		ad = t
		U = x
		aS = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aw = u
	aR = v
	ad = t
	U = x
	aS = y
	goto i
P:
	jB = 0
	u = l0
	v = l1
	w = jB
	t = b
	x = jB
	y = jA
	goto d
Q:
	jy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jy {
		u = b3
		v = b4
		w = b5
		t = b6
		x = b8
		y = b9
		goto d
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jz
	if jz != 0 {
		u = b3
		v = b4
		w = b5
		t = b6
		x = b8
		y = b9
		goto d
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	u = b3
	v = b4
	w = b5
	t = b6
	x = b8
	y = b9
	goto d
c:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if jx == 0 {
		u = l0
		v = l1
		w = B
		t = b
		x = C
		y = D
		goto d
	}
	b3 = l0
	b4 = l1
	b5 = B
	b6 = b
	b7 = jx
	b8 = C
	b9 = D
	goto Q
a:
	B = 0
	C = d
	D = e
	goto c
R:
	d = 0
	e = 2550
	goto a
S:
	dt = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jv {
		B = b0
		C = dt
		D = b1
		goto c
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jw
	if jw != 0 {
		B = b0
		C = dt
		D = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	B = b0
	C = dt
	D = b1
	goto c
r:
	bZ = 0
	if bY == bZ {
		B = bZ
		C = bZ
		D = bX
		goto c
	}
	b0 = bZ
	b1 = bX
	b2 = bY
	goto S
s:
	js = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < js {
		goto T
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jt
	if jt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	ju = 2564
	nU = Fn6738(m)
	a = m.M
	if nU != 0 {
		bX = ju
		bY = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ds
	nV = m.G1
	nW = m.G34
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, nV+56102, b+32)
	a = m.M
	bX = ju
	bY = aj
	goto r
U:
	d = jr
	e = 2565
	goto a
V:
	jk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jk {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = jk + 1
bx:
	aQ = m.Env.PyObject_Vectorcall(m, bt, ji, jj, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	Fn6160(m, jh)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jl {
		goto W
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jm
	if jm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	jn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jn {
		goto X
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jo
	if jo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
X:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if aQ == bV {
		u = l0
		v = l1
		w = bV
		t = b
		x = bV
		y = e2
		goto d
	}
	bW = 0
	Fn6291(m, aQ, bW, bW, bW)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jp {
		goto Y
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jq
	if jq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = bW
	e = 2566
	goto a
Z:
	jA = 2572
	goto P
k:
	jd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < je {
		goto by
	}
	nT = m.G5
	*(*int32)(unsafe.Add(a, uint32(nT))) = je + 1
by:
	if ac == 0 {
		V = l0
		ae = b
		goto e
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jf {
		V = l0
		ae = b
		goto e
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jg
	if jg != 0 {
		V = l0
		ae = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	V = l0
	ae = b
	goto e
aa:
	dq = 0
	if 1073741823 < dp {
		ac = dq
		goto k
	}
	jc = dp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jc
	if jc != 0 {
		ac = dq
		goto k
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	ac = dq
	goto k
g:
	if s != 0 {
		goto bz
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = nI
	goto k
ab:
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
	s = iY
	goto g
l:
	iW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < iX {
		V = l0
		ae = b
		goto e
	}
	nH = m.G5
	*(*int32)(unsafe.Add(a, uint32(nH))) = iX + 1
	V = l0
	ae = b
	goto e
t:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = iP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	nC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nE
	dl = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[35])))
	aP = m.Env.PyObject_VectorcallMethod(m, nG, b+48, int32(-2147483644), dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	Fn6160(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dl
	if aP != 0 {
		goto bB
	}
	aw = l0
	aR = l1
	ad = b
	U = dl
	aS = 2587
	goto i
m:
	dj = 0
	dk = 2573
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		d = dj
		e = dk
		goto a
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		d = dj
		e = dk
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = dj
	e = dk
	goto a
bC:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP == 0 {
		goto u
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ix {
		goto u
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iy
	if iy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
u:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iz
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bQ == iz {
		goto v
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iA {
		goto v
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iB
	if iB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iC
	bR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bR == iC {
		goto w
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iD {
		goto w
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iE
	if iE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = br
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iG
	if bS == iG {
		goto x
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iH {
		goto x
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iI
	if iI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iJ {
		goto y
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iK
	if iK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ab == 0 {
		s = aM
		goto g
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iL {
		s = aM
		goto g
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iM
	if iM == 0 {
		iY = aM
		iZ = ab
		goto ab
	}
	s = aM
	goto g
j:
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = aN
	if bN == 0 {
		goto z
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ir {
		goto z
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = is
	if is != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	it = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < it {
		goto A
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iu
	if iu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	bs = 0
	bO = 2573
	if T == bs {
		d = bs
		e = bO
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iv {
		d = bs
		e = bO
		goto a
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iw
	if iw != 0 {
		d = bs
		e = bO
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = bs
	e = bO
	goto a
B:
	nt = m.G26
	if G == nt {
		goto ac
	}
	nu = m.G14
	if G == nu {
		goto ac
	}
	nv = m.G5
	if G != nv {
		goto bD
	}
ac:
	nw = m.G26
	dh = base.B2i32(G == nw)
bE:
	io = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < io {
		goto ad
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ip
	if ip != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if dh < 0 {
		S = aa
		aN = br
		T = ab
		goto j
	}
	if dh != 0 {
		goto bC
	}
	ny = m.Env.PyThreadState_Get(m)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6286(m, ny, nz, nA, nB)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = di
	S = aa
	aN = br
	T = ab
	goto j
b:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bL == 0 {
		goto C
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < h7 {
		goto C
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = h8
	if h8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bM == 0 {
		goto D
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h9 {
		goto D
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ia
	if ia != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
D:
	ib = m.G1
	Fn6255(m, ib+71660, k, ib+2714)
	a = m.M
	Fn6697(m, l1, b+80, b+88, b+84)
	a = m.M
	ne = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ng
	aL = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aL == 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	nh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nh)+64))
	if ic != 0 {
		goto bF
	}
	ni = m.Env.PyObject_Call(m, f, aL, int32(0))
	a = m.M
	at = ni
ae:
	ie = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ie {
		goto af
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ig
	if ig != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
af:
	ih = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ih {
		goto ag
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ii
	if ii != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	if at == 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	ij = Fn6701(m, l0, at, b+92)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ik {
		goto ah
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = il
	if il != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	if ij == 1 {
		goto bG
	}
	if ij != 0 {
		S = g
		aN = h
		T = i
		goto j
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+92))
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = im
	G = np
	aa = g
	br = h
	aM = im
	ab = i
	goto B
ai:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	g = l
	h = n
	f = o
	i = p
	k = h5
	goto b
aj:
	h3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h3 {
		g = l
		h = n
		f = o
		i = p
		k = bJ
		goto b
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = h4
	if h4 != 0 {
		g = l
		h = n
		f = o
		i = p
		k = bJ
		goto b
	}
	h5 = bJ
	h6 = bK
	goto ai
bH:
	h1 = 2585
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h2 == 0 {
		g = l
		h = n
		f = o
		i = p
		k = h1
		goto b
	}
	bJ = h1
	bK = h2
	goto aj
ak:
	if bn == 0 {
		goto E
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hV {
		goto E
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hW
	if hW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
E:
	if bo == 0 {
		goto F
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hX {
		goto F
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hY
	if hY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
F:
	if bq == 0 {
		s = bp
		goto g
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hZ {
		s = bp
		goto g
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h0
	if h0 != 0 {
		s = bp
		goto g
	}
	iY = bp
	iZ = bq
	goto ab
G:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	mz = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[36])))
	mA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gV == 0 {
		goto bI
	}
	mB = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, aH, gU)
	a = m.M
	ar = mB
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	if ar != 0 {
		goto bK
	}
	g = l
	h = n
	f = o
	i = p
	k = 2582
	goto b
H:
	gC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gC {
		goto al
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gD
	if gD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c3 = mo
bL:
	aq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if aq == 0 {
		goto bM
	}
	mp = m.G5
	if aq != mp {
		goto bN
	}
bM:
	gE = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if gE != 0 {
		c3 = gE
		goto bL
	}
	c4 = 0
	aD = c4
	aE = c4
	aF = c4
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c2
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gH
	mr = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[37])))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ms = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gJ == gH {
		goto bP
	}
	mt = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c6, gI)
	a = m.M
	A = mt
bQ:
	c7 = 2581
	if A == 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gK + 1
bR:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aG = m.Env.PyObject_VectorcallMethod(m, mx, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gL = *(*int32)(unsafe.Add(a, uint32(A)))
	if gL < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
I:
	if aG == 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	gP = Fn6701(m, l0, aG, b+92)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gQ {
		goto am
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gR
	if gR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gP == 1 {
		goto bT
	}
	if gP != 0 {
		g = aD
		h = aE
		f = ap
		i = aF
		k = c7
		goto b
	}
	my = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aH = my
	l = aD
	n = aE
	o = ap
	p = aF
	goto G
bU:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[39])))
	aC = Fn6705(m, ao, mi)
	a = m.M
	if aC != 0 {
		goto bV
	}
	gp = 0
	b3 = l0
	b4 = l1
	b5 = gp
	b6 = b
	b7 = ao
	b8 = gp
	b9 = 2573
	goto Q
J:
	d = 0
	e = 2573
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dQ
	dX = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[40])))
	cq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[41])))
	j7 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, j6, cq, j7)
	a = m.M
	if aW == 0 {
		goto bX
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dY {
		ag = aW
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dY + 1
	ag = aW
an:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d1 = m.Env.PyObject_IsInstance(m, kb, ag)
	a = m.M
	if d1 != -1 {
		goto bY
	}
	E = ag
	F = 2550
h:
	cX = 0
	ge = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ge {
		d = cX
		e = F
		goto a
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gf
	if gf != 0 {
		d = cX
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = cX
	e = F
	goto a
ao:
	u = l0
	v = l1
	w = dW
	t = b
	x = 0
	y = 2548
	goto d
ap:
	j3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j4 = m.G32
	if j3 == j4 {
		goto bZ
	}
	dN = b + 52
	aV = W
	ax = 0
	dO = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j5
	dP = 0
	dQ = Fn6235(m, aV, dN, dO, dP)
	a = m.M
	if ax == dP {
		goto K
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dR {
		goto K
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
K:
	dT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dV
	if dQ != 0 {
		goto bW
	}
	dW = dV
	goto ao
bv:
	if l2 != 0 {
		goto l
	}
	d = 0
	e = 2587
	goto a
bu:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	if l2 == 0 {
		goto J
	}
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dH {
		ac = 0
		goto k
	}
	dI = dH + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dI
	do = l2
	dp = dI
	goto aa
bt:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
	dF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cc
	cm = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cc
	co = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j2
	if l2 == 0 {
		S = cn
		aN = cm
		T = co
		goto j
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dG {
		G = l2
		aa = cn
		br = cm
		aM = dF
		ab = co
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dG + 1
	G = l2
	aa = cn
	br = cm
	aM = dF
	ab = co
	goto B
bs:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jO
	dD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jO
	if l2 != 0 {
		bn = dB
		bo = dE
		bp = dC
		bq = dD
		goto ak
	}
	g = dB
	h = dE
	f = dC
	i = dD
	k = 2585
	goto b
br:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+64))
	jN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jN
	ck = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jN
	if l2 != 0 {
		goto b1
	}
	g = ci
	h = cl
	f = cj
	i = ck
	k = 2581
	goto b
bq:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	if l2 == 0 {
		aO = cg
		goto m
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dz {
		c2 = l2
		bj = ch
		ap = cg
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dz + 1
	c2 = l2
	bj = ch
	ap = cg
	goto H
bp:
	jR = m.G5
	if l2 == jR {
		goto b2
	}
	cd = 0
	du = 2547
	if l2 == cd {
		d = cd
		e = du
		goto a
	}
	jS = m.G1
	jT = m.G16
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.Env.PyErr_SetString(m, jU, jS+68829)
	a = m.M
	d = cd
	e = du
	goto a
b2:
	dv = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[40])))
	ce = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[42])))
	jW = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jV, ce, jW)
	a = m.M
	if aU == 0 {
		goto b3
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dw + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	W = aU
	goto ap
b3:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx == 0 {
		goto ar
	}
	jX = m.G20
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = m.Env.PyErr_GivenExceptionMatches(m, dx, jY)
	a = m.M
	if jZ != 0 {
		goto b5
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dy
	dW = dy
	goto ao
ar:
	cf = Fn6258(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	if cf != 0 {
		W = cf
		goto ap
	}
	jA = 2548
	goto P
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
b1:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dA {
		aH = l2
		l = ci
		n = cl
		o = cj
		p = ck
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dA + 1
	aH = l2
	l = ci
	n = cl
	o = cj
	p = ck
	goto G
bZ:
	bu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
b6:
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dK + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	dL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	dN = b + 48
	aV = bu
	ax = cp
	dO = 2
	goto b0
bX:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b8
	}
	j8 = m.G20
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, dZ, j9)
	a = m.M
	if ka == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	d0 = Fn6258(m, cq)
	a = m.M
	if d0 == 0 {
		goto R
	}
	ag = d0
	goto an
at:
	gh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gh {
		goto au
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gi
	if gi != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gj
	if gg == gj {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	gk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gk {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk + 1
b9:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg
	ma = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc
	me = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[43])))
	if an == 0 {
		goto J
	}
	gl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = gl + 1
ca:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[44])))
	ao = m.Env.PyObject_VectorcallMethod(m, mg, b+48, int32(-2147483644), an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn6160(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gm {
		goto av
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gn
	if gn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	if ao != 0 {
		goto bU
	}
	goto J
bY:
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d2 {
		goto aw
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d3
	if d3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	if d1 == 0 {
		goto ax
	}
	kc = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[45])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kd = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if d5 == 0 {
		goto cb
	}
	ke = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, cr, d4)
	a = m.M
	ay = ke
cc:
	aX = 0
	if ay != 0 {
		goto cd
	}
	d = aX
	e = 2551
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eo
	ah = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	ep = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ep {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ep + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	kM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kN
	kO = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[46])))
	if ai == 0 {
		goto cf
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eq {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eq + 1
cg:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[47])))
	j = m.Env.PyObject_VectorcallMethod(m, kQ, b+48, int32(-2147483646), ai)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto aA
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aA:
	if j != 0 {
		goto ch
	}
cf:
	d = 0
	e = 2564
	goto a
ax:
	kx = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[48])))
	eg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eg {
		eh = cA
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eg + 1
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[48])))
	eh = kz
ci:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eh
	kA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[49])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kB = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if ej == 0 {
		goto cj
	}
	kC = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, cB, ei)
	a = m.M
	cC = kC
ck:
	cD = 0
	if cC != 0 {
		goto cl
	}
	d = cD
	e = 2561
	goto a
cb:
	kf = m.Env.PyObject_GetAttr(m, cr, d4)
	a = m.M
	ay = kf
	goto cc
cd:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if ay != kg {
		goto ax
	}
	kh = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[50])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ki = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if d9 == 0 {
		goto cm
	}
	kj = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, cs, d8)
	a = m.M
	ct = kj
cn:
	if ct != 0 {
		goto co
	}
	d = aX
	e = 2553
	goto a
cm:
	kk = m.Env.PyObject_GetAttr(m, cs, d8)
	a = m.M
	ct = kk
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ct
	kl = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[49])))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	km = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if eb == 0 {
		goto cp
	}
	kn = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, cu, ea)
	a = m.M
	cv = kn
cq:
	if cv != 0 {
		goto cr
	}
	d = aX
	e = 2554
	goto a
cp:
	ko = m.Env.PyObject_GetAttr(m, cu, ea)
	a = m.M
	cv = ko
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cv
	kp = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[51])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kq = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ed == 0 {
		goto cs
	}
	kr = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, cw, ec)
	a = m.M
	cx = kr
ct:
	if cx != 0 {
		goto cu
	}
	d = aX
	e = 2556
	goto a
cs:
	ks = m.Env.PyObject_GetAttr(m, cw, ec)
	a = m.M
	cx = ks
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cx
	kt = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[52])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ku = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ku)+72))
	if ef == 0 {
		goto cv
	}
	kv = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, cy, ee)
	a = m.M
	cz = kv
cw:
	if cz != 0 {
		eo = cz
		goto ay
	}
	d = aX
	e = 2558
	goto a
cv:
	kw = m.Env.PyObject_GetAttr(m, cy, ee)
	a = m.M
	cz = kw
	goto cw
cj:
	kD = m.Env.PyObject_GetAttr(m, cB, ei)
	a = m.M
	cC = kD
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cC
	kE = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[51])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kF = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kF)+72))
	if el == 0 {
		goto cx
	}
	kG = m.T0[el].(func(*base.Module, int32, int32) int32)(m, cE, ek)
	a = m.M
	cF = kG
cy:
	if cF != 0 {
		goto cz
	}
	d = cD
	e = 2562
	goto a
cx:
	kH = m.Env.PyObject_GetAttr(m, cE, ek)
	a = m.M
	cF = kH
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cF
	kI = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[52])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kJ = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	en = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if en == 0 {
		goto cA
	}
	kK = m.T0[en].(func(*base.Module, int32, int32) int32)(m, cG, em)
	a = m.M
	cH = kK
cB:
	if cH != 0 {
		eo = cH
		goto ay
	}
	d = cD
	e = 2563
	goto a
cA:
	kL = m.Env.PyObject_GetAttr(m, cG, em)
	a = m.M
	cH = kL
	goto cB
ch:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G13
	if ev == kR {
		goto cC
	}
	kS = m.G11
	if ev != kS {
		goto cD
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 3 {
		aY = ew
		goto aC
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ey {
		cJ = ex
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ey + 1
	kT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cJ = kT
cE:
	bv = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ez {
		eA = cJ
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ez + 1
	kU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eA = kU
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eB {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = eB + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	a1 = bv
	a2 = bw
	a3 = cI
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		a6 = a1
		a7 = a2
		a8 = a3
		goto n
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eP = a1
		eQ = j
		eR = a2
		eS = a3
		goto aE
	}
	a6 = a1
	a7 = a2
	a8 = a3
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a7
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[53])))
	X = Fn6228(m, k9)
	a = m.M
	if X == bz {
		jr = bz
		goto U
	}
	la = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[54])))
	lb = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eU == 0 {
		goto cH
	}
	lc = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, X, eT)
	a = m.M
	ak = lc
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	if ak != 0 {
		goto cJ
	}
	E = X
	F = 2565
	goto h
aE:
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
	a6 = eP
	a7 = eR
	a8 = eS
	goto n
cD:
	r = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if r != 0 {
		goto cK
	}
	E = j
	F = 2564
	goto h
cL:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eG {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eG + 1
cM:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eH {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eH + 1
cN:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	eI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eI {
		a1 = aZ
		a2 = a0
		a3 = bx
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI + 1
	a1 = aZ
	a2 = a0
	a3 = bx
	goto aD
aC:
	if aY < 4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	kV = m.G1
	kW = m.G34
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+107363, b)
	a = m.M
	E = j
	F = 2564
	goto h
cC:
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eC == 3 {
		goto cL
	}
	aY = eC
	goto aC
cO:
	eD = 2564
	if aY < 0 {
		E = j
		F = eD
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY
	eE = m.G1
	if aY == 1 {
		goto cP
	}
	eF = 29282
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eE + eF
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, eE+56102, b+16)
	a = m.M
	E = j
	F = eD
	goto h
cP:
	eF = 107899
	goto cQ
cK:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aF
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	by = *(*int32)(unsafe.Add(a, uint32(k3)+112))
	aj = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aj == 0 {
		dr = 0
		ds = k2 + 29282
		goto s
	}
	a4 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a4
	k4 = m.G1
	if a4 == 0 {
		dr = 1
		ds = k4 + 107899
		goto s
	}
	a5 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	k5 = m.G1
	if a5 == 0 {
		dr = 2
		ds = k5 + 29282
		goto s
	}
	k6 = m.T0[by].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	k7 = Fn6741(m, k6, 3)
	a = m.M
	if !(0 <= k7) {
		b0 = r
		b1 = 2564
		b2 = aj
		goto S
	}
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		a6 = a4
		a7 = a5
		a8 = aj
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eO
	if eO != 0 {
		a6 = a4
		a7 = a5
		a8 = aj
		goto n
	}
	eP = a4
	eQ = r
	eR = a5
	eS = aj
	goto aE
cH:
	ld = m.Env.PyObject_GetAttr(m, X, eT)
	a = m.M
	ak = ld
	goto cI
cJ:
	eV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eV {
		goto aG
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eW
	if eW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aG:
	eX = 0
	le = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eY = Fn6847(m, le, ak)
	a = m.M
	if eY < eX {
		jr = eX
		goto U
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto aH
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e1
	if eY != 0 {
		goto cR
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lg = m.G5
	if lf != lg {
		goto cS
	}
cR:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[55])))
	H = Fn6228(m, li)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	e2 = 2566
	if H != 0 {
		goto cT
	}
	u = l0
	v = l1
	w = e1
	t = b
	x = 0
	y = e2
	goto d
cU:
	E = a9
	F = 2566
	goto h
cS:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fb
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[56])))
	Y = Fn6228(m, lo)
	a = m.M
	if Y != 0 {
		goto cV
	}
	u = l0
	v = l1
	w = fb
	t = b
	x = 0
	y = 2567
	goto d
cT:
	lj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lk = m.G32
	if lj != lk {
		goto cW
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e3 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e3 + 1
cX:
	e4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < e4 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = e4 + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	e7 = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ll
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	if e8 == 0 {
		goto cU
	}
	bt = bA
	av = e8
	jh = a9
	ji = b + 48
	jj = 1
	goto V
cW:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	e9 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[58])))
	if fa != cK {
		bt = H
		av = fa
		jh = cK
		ji = b + 52
		jj = -2147483648
		goto V
	}
	d = 0
	e = 2566
	goto a
cV:
	lp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lq = m.G32
	if lp == lq {
		goto cZ
	}
	cN = 0
	ba = Y
	fg = b + 52
	fh = -2147483646
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	lr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ls
	fi = 0
	bb = Fn6235(m, ba, fg, fh, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	Fn6160(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fj {
		goto aJ
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fk
	if fk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aJ:
	if bb != 0 {
		goto c1
	}
	d = 0
	e = 2567
	goto a
cZ:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fc {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fc + 1
c2:
	fd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fd {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fd + 1
c3:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	cN = cM
	ba = cL
	fg = b + 48
	fh = 3
	goto c0
c1:
	fl = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aL:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fn
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[59])))
	I = Fn6228(m, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	if I == 0 {
		aw = l0
		aR = l1
		ad = b
		U = fn
		aS = 2568
		goto i
	}
	fo = 0
	bB = 2570
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[60])))
	J = Fn6228(m, lw)
	a = m.M
	if J == 0 {
		B = fo
		C = 0
		D = bB
		goto c
	}
	lx = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[61])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ly = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fq == 0 {
		goto c4
	}
	lz = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, cO, fp)
	a = m.M
	az = lz
c5:
	if az == 0 {
		B = fo
		C = J
		D = bB
		goto c
	}
	lB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lC = m.G32
	if lB == lC {
		goto c6
	}
	fv = b + 52
	bc = J
	cR = 0
	fw = -2147483646
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cR
	lD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	K = Fn6235(m, bc, fv, fw, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	Fn6160(m, cR)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fx {
		goto aM
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fy
	if fy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	fz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fz {
		goto aN
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fA
	if fA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aN:
	if K != 0 {
		goto c8
	}
	d = 0
	e = bB
	goto a
c4:
	lA = m.Env.PyObject_GetAttr(m, cO, fp)
	a = m.M
	az = lA
	goto c5
c6:
	cP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fr + 1
c9:
	fs = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fs {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fs + 1
da:
	ft = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ft {
		goto aO
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fu
	if fu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	fv = b + 48
	bc = cP
	cR = cQ
	fw = 3
	goto c7
c8:
	fB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fB {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fB + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	fC = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	fD = 0
	lF = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[63])))
	aA = m.Env.PyObject_VectorcallMethod(m, lF, b+48, int32(-2147483646), fD)
	a = m.M
	Fn6160(m, K)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fE {
		goto aP
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fF
	if fF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aP:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	if aA == cS {
		B = cS
		C = fD
		D = bB
		goto c
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[64])))
	aB = m.Env.PyNumber_Add(m, aA, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	if aB == 0 {
		E = aA
		F = 2570
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fG {
		goto aQ
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fH
	if fH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	lI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lJ = m.G32
	if lI == lJ {
		goto dc
	}
	fM = b + 52
	fN = -2147483648
	bd = I
	bD = 0
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	lK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	lL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[65])))
	if al == 0 {
		fW = bD
		goto de
	}
	fO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fO {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fO + 1
df:
	be = m.Env.PyObject_Vectorcall(m, bd, fM, fN, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	Fn6160(m, bD)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto aR
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto aS
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fT {
		goto aT
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fU
	if fU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fV
	if be != 0 {
		goto dg
	}
	fW = fV
de:
	bX = 2568
	bY = fW
	goto r
dc:
	bC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fI {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fI + 1
dh:
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fJ + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	fK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fK {
		goto aU
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fL
	if fL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aU:
	fM = b + 48
	fN = 1
	bd = bC
	bD = cT
	goto dd
dg:
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fX {
		goto aV
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fY
	if fY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aV:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[53])))
	Z = Fn6228(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z == 0 {
		d = 0
		e = 2572
		goto a
	}
	lO = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[66])))
	lP = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if f0 == 0 {
		goto dj
	}
	lQ = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, Z, fZ)
	a = m.M
	am = lQ
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	if am == 0 {
		goto Z
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f1 {
		goto aW
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f2
	if f2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aW:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	f3 = 2572
	lS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f4 = Fn6847(m, lS, am)
	a = m.M
	if f4 < cU {
		d = cU
		e = f3
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f7
	if f4 == f7 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lT = m.G26
	if bf == lT {
		goto aY
	}
	lU = m.G14
	if bf == lU {
		goto aY
	}
	lV = m.G5
	if bf != lV {
		goto dl
	}
aY:
	lW = m.G26
	f9 = base.B2i32(bf == lW)
dm:
	if f9 == 0 {
		goto t
	}
	lX = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[67])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if gb == 0 {
		goto dn
	}
	lZ = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, cW, ga)
	a = m.M
	z = lZ
do:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z == 0 {
		goto Z
	}
	l4 = m.G26
	if z == l4 {
		goto aZ
	}
	l5 = m.G14
	if z == l5 {
		goto aZ
	}
	l6 = m.G5
	if z != l6 {
		goto dp
	}
aZ:
	l7 = m.G26
	gg = base.B2i32(z == l7)
	goto at
dj:
	lR = m.Env.PyObject_GetAttr(m, Z, fZ)
	a = m.M
	am = lR
	goto dk
dl:
	cV = 0
	f8 = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	if f8 < cV {
		B = cV
		C = cV
		D = f3
		goto c
	}
	f9 = f8
	goto dm
dn:
	l3 = m.Env.PyObject_GetAttr(m, cW, ga)
	a = m.M
	z = l3
	goto do
dp:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if gc <= gd {
		gg = gd
		goto at
	}
	d = gc
	e = 2572
	goto a
bV:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[68])))
	L = Fn6705(m, ao, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if L == cY {
		aO = aC
		goto m
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mm = m.G32
	if ml == mm {
		goto dq
	}
	c0 = cY
	bh = L
	gu = b + 52
	gv = -2147483648
dr:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0
	bi = Fn6235(m, bh, gu, gv, c1)
	a = m.M
	Fn6160(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	gw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gw {
		goto a0
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gx
	if gx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a0:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gy
	if bi == gy {
		aO = aC
		goto m
	}
	gz = Fn6701(m, l0, bi, b+92)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gA {
		goto a1
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gB
	if gB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a1:
	if gz == 1 {
		goto ds
	}
	if gz != 0 {
		aO = aC
		goto m
	}
	mn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c2 = mn
	bj = ao
	ap = aC
	goto H
dq:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gq {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gq + 1
dt:
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gr + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	gs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gs {
		goto a2
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gt
	if gt != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a2:
	c0 = cZ
	bh = bE
	gu = b + 48
	gv = 1
	goto dr
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ao
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	af = b
	goto f
bN:
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = gF + 1
dv:
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gG {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = gG + 1
dw:
	mq = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aD = c5
	aE = aq
	aF = mq
	goto bO
bP:
	mu = m.Env.PyObject_GetAttr(m, c6, gI)
	a = m.M
	A = mu
	goto bQ
bS:
	c8 = gL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 == 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gN = c8
dy:
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gO
	if gO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto I
dx:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gM {
		goto I
	}
	gN = gM
	goto dy
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bF == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gS {
		goto L
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gT
	if gT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	af = b
	goto f
bI:
	mC = m.Env.PyObject_GetAttr(m, aH, gU)
	a = m.M
	ar = mC
	goto bJ
bK:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto a3
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	mD = m.G5
	if ar != mD {
		goto a4
	}
	mE = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[69])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mF = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if gZ == 0 {
		goto dz
	}
	mG = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c9, gY)
	a = m.M
	N = mG
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N != 0 {
		goto dB
	}
	g = l
	h = n
	f = o
	i = p
	k = 2583
	goto b
a4:
	mM = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[70])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mN = *(*int32)(unsafe.Add(a, uint32(db)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if g6 == 0 {
		goto dC
	}
	mO = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, db, g5)
	a = m.M
	O = mO
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	bk = 2584
	if O == 0 {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	mQ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[71])))
	mR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if g8 == 0 {
		goto dE
	}
	mS = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, O, g7)
	a = m.M
	q = mS
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q == 0 {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g9 {
		goto a5
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ha
	if ha != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	hb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hb {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hb + 1
dG:
	mU = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[72])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	mV = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if hd == 0 {
		goto dH
	}
	mW = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, dc, hc)
	a = m.M
	P = mW
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	dd = 0
	if P == dd {
		aI = dd
		goto a6
	}
	mY = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[70])))
	mZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if hf == 0 {
		goto dJ
	}
	m0 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, P, he)
	a = m.M
	Q = m0
dK:
	if Q == 0 {
		aI = dd
		goto a6
	}
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto a7
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a7:
	m2 = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[71])))
	m3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if hj == 0 {
		goto dL
	}
	m4 = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, Q, hi)
	a = m.M
	as = m4
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	if as != 0 {
		goto dN
	}
	aI = Q
a6:
	hk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hk {
		goto a8
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hl
	if hl != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a8:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hm
	if aI == hm {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hn {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ho
	hp = 2584
	if ho == 0 {
		h5 = hp
		h6 = aI
		goto ai
	}
	g = l
	h = n
	f = o
	i = p
	k = hp
	goto b
dz:
	mH = m.Env.PyObject_GetAttr(m, c9, gY)
	a = m.M
	N = mH
	goto dA
dB:
	mI = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[36])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mJ = *(*int32)(unsafe.Add(a, uint32(da)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(mJ)+76))
	if g1 == 0 {
		goto dO
	}
	mK = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, da, g0, N)
	a = m.M
	g2 = mK
dP:
	if 0 <= g2 {
		goto dQ
	}
	bJ = 2583
	bK = N
	goto aj
dO:
	mL = m.Env.PyObject_SetAttr(m, da, g0, N)
	a = m.M
	g2 = mL
	goto dP
dQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < g3 {
		goto a9
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = g4
	if g4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto a4
dC:
	mP = m.Env.PyObject_GetAttr(m, db, g5)
	a = m.M
	O = mP
	goto dD
dE:
	mT = m.Env.PyObject_GetAttr(m, O, g7)
	a = m.M
	q = mT
	goto dF
dH:
	mX = m.Env.PyObject_GetAttr(m, dc, hc)
	a = m.M
	P = mX
	goto dI
dN:
	hq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hq {
		goto ba
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hr
	if hr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	bl = m.Env.PyObject_VectorcallMethod(m, m7, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	hs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bb:
	hu = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hu {
		goto bc
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hv
	if hv != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	hw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hw {
		goto bd
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bd:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hy
	if bl == hy {
		g = l
		h = n
		f = o
		i = p
		k = bk
		goto b
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hz {
		goto be
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hA
	if hA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
be:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = de
	df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hB {
		R = df
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = hB + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	R = m8
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	m9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	na = m.G32
	if m9 == na {
		goto dS
	}
	bm = R
	aJ = de
	hG = b + 48 | 4
	hH = -2147483645
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	nb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nd
	hI = 0
	aK = Fn6235(m, bm, hG, hH, hI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	if aJ == hI {
		goto M
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hJ {
		goto M
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hK
	if hK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hL {
		goto bf
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hM
	if hM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hN
	if aK == hN {
		goto bH
	}
	hO = Fn6701(m, l0, aK, b+92)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hP {
		goto bg
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hQ
	if hQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if hO == 1 {
		goto dU
	}
	if hO == 0 {
		goto dV
	}
	g = l
	h = n
	f = o
	i = p
	k = 2585
	goto b
dJ:
	m1 = m.Env.PyObject_GetAttr(m, P, he)
	a = m.M
	Q = m1
	goto dK
dL:
	m5 = m.Env.PyObject_GetAttr(m, Q, hi)
	a = m.M
	as = m5
	goto dM
dS:
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hC {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = hC + 1
dW:
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = hD + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bH
	hE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	bm = bH
	aJ = bG
	hG = b + 48
	hH = 4
	goto dT
dV:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hT {
		goto bi
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hU
	if hU != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bn = l
	bo = n
	bp = o
	bq = p
	goto ak
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bI == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hR {
		goto N
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hS
	if hS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	af = b
	goto f
bF:
	nj = m.G1
	nk = m.Env.Py_EnterRecursiveCall(m, nj+14230)
	a = m.M
	if nk != 0 {
		goto bj
	}
	id = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, f, aL, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if id != 0 {
		at = id
		goto ae
	}
	nl = m.Env.PyErr_Occurred(m)
	a = m.M
	if nl != 0 {
		goto bj
	}
	nm = m.G1
	nn = m.G24
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+53532)
	a = m.M
bj:
	at = 0
	goto ae
bG:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nr
	in = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = in
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = in
	ns = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ns
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	af = b
	goto f
bD:
	nx = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	dh = nx
	goto bE
bB:
	iQ = Fn6701(m, l0, aP, b+92)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iR {
		goto bk
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iS
	if iS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iT
	if iQ == 1 {
		goto dY
	}
	if iQ != 0 {
		d = iT
		e = 2587
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iU {
		goto l
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = iV
	if iV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto l
dY:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	af = b
	goto f
bz:
	nJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[74])))
	nK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(nK)+64))
	if i1 != 0 {
		goto dZ
	}
	nL = m.Env.PyObject_Call(m, s, i0, int32(0))
	a = m.M
	au = nL
bl:
	i3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bm:
	dn = 0
	i5 = 2573
	if au == dn {
		d = dn
		e = i5
		goto a
	}
	i6 = Fn6701(m, l0, au, b+92)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i7 {
		goto bn
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i8
	if i8 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bn:
	if i6 == 1 {
		goto d0
	}
	if i6 != 0 {
		B = 0
		C = dn
		D = i5
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	nS = *(*int32)(unsafe.Add(a, uint32(i9)))
	do = i9
	dp = nS
	goto aa
dZ:
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+14230)
	a = m.M
	if nN != 0 {
		goto bo
	}
	i2 = m.T0[i1].(func(*base.Module, int32, int32, int32) int32)(m, s, i0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i2 != 0 {
		au = i2
		goto bl
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto bo
	}
	nP = m.G1
	nQ = m.G24
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+53532)
	a = m.M
bo:
	au = 0
	goto bl
d0:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ja {
		goto O
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jb
	if jb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	af = b
	goto f
}
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fi, lH, b, al, cH, dQ, dR, fj, dS, fk, dT, lI, lJ, lK, lL, dU int32
	var fl, lM, lN, fm, lO, lP, lQ, lR, fn, lS, lT, lU, dV, fo, lV, lW int32
	var fp, lX, lY, lZ, l4, fq, l5, l6, l7, l8, fr, l9, ma, mb, mc, fs int32
	var md, me, ft, cI, fu, cJ, fv, mf, fw, mg, fx, cK, fy, mh, fz, mi int32
	var fA, cL, mj, dW, mk, dX, fB, dY, fC, ml, mm, dZ, fD, mn, mo, fE int32
	var mp, mq, mr, ms, fF, mt, mu, mv, d0, fG, mw, mx, fH, my, mz, mA int32
	var mB, fI, mC, mD, mE, mF, fJ, mG, mH, mI, mJ, fK, mK, mL, fL, cM int32
	var fM, d1, fN, mM, fO, mN, fP, d2, fQ, mO, fR, mP, fS, cN, mQ, mR int32
	var mS, bB, bC, bD, mT, mU, mV, mW, mX, mY, mZ, m0, q, o, c, m1 int32
	var m2, m3, d3, m4, m5, fT, m6, m7, fU, O, fV, fW, fX, m8, m9, na int32
	var nb, fY, fZ, f0, f1, f2, nc, nd, d4, ne, nf, ng, nh, ni, nj, f3 int32
	var f4, f5, nk, nl, f6, f7, nm, nn, f8, P, f9, ga, gb, no, np, nq int32
	var nr, gc, gd, ge, ns, d5, nt, bE, gf, gg, nu, nv, nw, gh, Q, nx int32
	var gi, ny, gj, nz, nA, aW, cO, nB, nC, d6, d7, gk, gl, gm, gn, aX int32
	var bF, gp, gq, gr, J, gs, gt, gu, gv, gw, gx, gy, nD, nE, gz, gA int32
	var gB, gC, gD, cP, am, nF, gE, d8, nG, d9, cQ, cR, cS, gF, cT, j int32
	var bG, cU, u, ac, e, k, v, nH, nI, gG, nJ, ea, gH, eb, gI, gJ int32
	var ec, ed, gK, gL, nK, nL, nM, gM, gN, ee, r, gO, nN, nO, gP, gQ int32
	var cV, gR, nP, gS, ef, gT, gU, bH, nQ, nR, nS, nT, eg, gV, gW, gX int32
	var nU, nV, nW, cW, gY, eh, gZ, ei, g0, g1, bI, bJ, g2, g3, K, g4 int32
	var g5, nX, ej, an, bK, g6, nY, nZ, g7, g8, g9, ha, hb, hc, d, s int32
	var hd, he, hf, hg, n0, n1, n2, n3, n4, hh, n5, n6, hi, n7, n8, hj int32
	var n9, hk, oa, ob, aY, ek, hl, hm, oc, od, cX, oe, hn, of, og, ao int32
	var oh, oi, oj, ok, ho, ol, om, hp, hq, on, hr, oo, op, ap, hs, ht int32
	var oq, hu, or, hv, os, ot, aZ, hw, hx, aq, hy, hz, hA, hB, ou, hC int32
	var ov, hD, ow, ox, ar, hE, cY, oy, oz, hF, hG, bL, a0, hH, hI, hJ int32
	var hK, el, a1, hL, hM, hN, cZ, oA, oB, hO, hP, oC, a2, hQ, hR, em int32
	var en, n, p, oD, oE, oF, oG, hS, hT, hU, bM, c0, oH, oI, R, eo int32
	var oJ, hV, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, c1, U, hW int32
	var oV, oW, oX, hX, bN, hY, hZ, h0, oY, oZ, bO, bP, h1, h2, ep, eq int32
	var h3, h4, as, c2, bQ, c3, bR, h5, h6, h7, h8, bS, er, h9, ia, a3 int32
	var a4, ib, ic, id, o0, ie, ig, o1, o2, o3, ih, ii, ij, ik, il, im int32
	var in, io, ip, iq, ir, is, it, iu, iv, iw, ix, o4, o5, es, o6, o7 int32
	var o8, o9, iy, iz, pa, pb, iA, S, iB, iC, iD, pc, pd, pe, pf, iE int32
	var iF, iG, iH, iI, pg, ph, et, pi, pj, eu, ev, ew, at, V, W, bT int32
	var c4, f, g, h, i, iJ, pk, ex, pl, bU, iK, iL, pm, pn, po, iM int32
	var X, pp, iN, pq, iO, pr, ps, Y, c5, iP, iQ, pt, pu, ey, ez, iR int32
	var iS, iT, iU, iV, iW, au, a5, pv, av, iX, l, iY, iZ, i0, i1, i2 int32
	var i3, i4, i5, i6, eA, pw, i7, px, i8, py, pz, w, i9, pA, eB, pB int32
	var bV, ja, jb, pC, pD, pE, jc, Z, pF, pG, eC, eD, jd, je, jf, jg int32
	var jh, a6, ji, aw, pH, ax, jj, T, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, c6, c7, c8, c9, da, db, dc, dd, de, df, bW, pI, pJ, jt, dg int32
	var ju, pK, jv, pL, pM, pN, eE, dh, jw, jx, jy, jz, jA, jB, jC, di int32
	var pO, pP, dj, jD, jE, jF, jG, pQ, jH, pR, jI, pS, pT, x, jJ, pU int32
	var pV, jK, jL, jM, dk, pW, jN, pX, dl, dm, eF, dn, jO, do, y, bX int32
	var aa, L, pY, pZ, jP, p0, eG, jQ, eH, jR, eI, jS, eJ, jT, jU, p1 int32
	var p2, p3, jV, jW, p4, jX, p5, jY, p6, p7, z, jZ, p8, p9, j0, j1 int32
	var j2, j3, eK, dp, qa, j4, qb, dq, eL, dr, ds, j5, dt, A, bY, ab int32
	var t, qc, qd, j6, qe, eM, j7, eN, j8, j9, eO, eP, ka, kb, qf, qg int32
	var qh, kc, kd, ke, qi, eQ, qj, bZ, kf, kg, qk, ql, qm, kh, N, qn int32
	var ki, qo, kj, qp, qq, ay, kk, qr, kl, qs, km, qt, qu, a7, qv, qw int32
	var b0, b1, kn, ko, eR, eS, kp, kq, ad, du, dv, az, kr, aA, ks, kt int32
	var ku, kv, kw, kx, ky, kz, qx, kA, qy, kB, qz, qA, kC, kD, kE, kF int32
	var kG, kH, dw, a8, kI, kJ, kK, kL, qB, qC, dx, kM, kN, kO, kP, dy int32
	var a9, kQ, kR, kS, kT, qD, qE, dz, kU, kV, kW, kX, b2, b3, b4, b5 int32
	var b6, b7, b8, b9, ca, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, kY int32
	var kZ, k0, k1, k2, k3, k4, e3, e4, dA, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, k5, k6, fe, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, k7, k8, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, k9, ae int32
	var af, ag, ah, ai, aj, ak, la, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var lb, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, lc, ld, cn, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, le, lf, cy, cz, cA, cB, cC, cD, cE, cF, cG, aM int32
	var lg, lh, aN, aO, aP, aQ, aR, aS, aT, aU, aV, li, lj, B, C, D int32
	var E, F, G, H, I, lk, ff, bu, dM, bv, bw, bx, by, bz, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, fg, dN, lx, ly, lz, lA int32
	var dO, qF, qG, qH, fh, dP, lB, lC, lD, lE, lF, lG int32
	var bA, qI, qJ, qK, qL, qM, qN, qO int64
	_, _, _, _, _ = mS, nT, nW, o3, qH
	fi = 0
	lH = m.G0
	b = lH - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fi
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bA
	al = m.G1
	qI = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qO
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == fi {
		goto ac
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dQ < 0 {
		goto t
	}
	if dQ == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto ae
	case 2:
		goto bw
	default:
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN + 40692
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cN + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN + 29282
	mQ = m.G16
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = m.Env.PyErr_Format(m, mR, cN+107279, b+48)
	a = m.M
t:
	fh = 0
by:
	dP = *(*int32)(unsafe.Add(a, uint32(b+112+fh)))
	if dP == 0 {
		goto u
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
u:
	lD = fh + 4
	if lD != 52 {
		fh = lD
		goto by
	}
	lE = m.G1
	Fn6255(m, lE+40622, 3701, lE+2714)
	a = m.M
	lF = 0
	lG = b
bz:
	m.G0 = lG + 240
	return lF
af:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	dO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO + 40692
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dO + 29282
	qF = m.G16
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_Format(m, qG, dO+107279, b+80)
	a = m.M
	goto t
g:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	o = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	m1 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[82])))
	if m1 == 0 {
		goto ag
	}
	if c != o {
		goto bA
	}
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[83])))
	d3 = 0
	m4 = m.G12
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	Fn6291(m, m5, m3, d3, d3)
	a = m.M
	V = d3
	W = 3860
c:
	bT = 0
	B = V
	C = b
	D = bT
	E = W
	F = bT
	G = bT
	H = bT
	I = bT
a:
	lk = m.G1
	Fn6255(m, lk+40622, E, lk+2714)
	a = m.M
	ff = 0
	bu = B
	dM = C
	bv = D
	bw = F
	bx = G
	by = H
	bz = I
ah:
	if bw == 0 {
		goto v
	}
	ll = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ll {
		goto v
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lm
	if lm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
v:
	if bx == 0 {
		goto w
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ln {
		goto w
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lo
	if lo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
w:
	if bv == 0 {
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lp {
		goto x
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lq
	if lq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
x:
	if by == 0 {
		goto y
	}
	lr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lr {
		goto y
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ls
	if ls != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
y:
	if bz == 0 {
		goto z
	}
	lt = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lt {
		goto z
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lu
	if lu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
z:
	if bu == 0 {
		goto A
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lv {
		goto A
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lw
	if lw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
A:
	fg = 0
bB:
	dN = *(*int32)(unsafe.Add(a, uint32(dM+112+fg)))
	if dN == 0 {
		goto B
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < lx {
		goto B
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ly
	if ly != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
B:
	lz = fg + 4
	if lz != 52 {
		fg = lz
		goto bB
	}
	lF = ff
	lG = dM
	goto bz
ac:
	if l2 != 2 {
		goto bx
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fB {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fB + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fC {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fC + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dY
	ml = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ml != 0 {
		goto bE
	}
	mm = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[48])))
	fD = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fD + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dZ
bE:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if mn != 0 {
		goto bG
	}
	mo = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < fE {
		goto bH
	}
	mp = m.G5
	*(*int32)(unsafe.Add(a, uint32(mp))) = fE + 1
bH:
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mq
bG:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mr != 0 {
		goto bI
	}
	ms = m.G5
	fF = *(*int32)(unsafe.Add(a, uint32(ms)))
	if 1073741823 < fF {
		goto bJ
	}
	mt = m.G5
	*(*int32)(unsafe.Add(a, uint32(mt))) = fF + 1
bJ:
	mu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mu
bI:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if mv != 0 {
		goto bK
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fG + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d0
bK:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mw != 0 {
		goto bM
	}
	mx = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < fH {
		goto bN
	}
	my = m.G5
	*(*int32)(unsafe.Add(a, uint32(my))) = fH + 1
bN:
	mz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = mz
bM:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if mA != 0 {
		goto bO
	}
	mB = m.G5
	fI = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < fI {
		goto bP
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = fI + 1
bP:
	mD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = mD
bO:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if mE != 0 {
		goto bQ
	}
	mF = m.G5
	fJ = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < fJ {
		goto bR
	}
	mG = m.G5
	*(*int32)(unsafe.Add(a, uint32(mG))) = fJ + 1
bR:
	mH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mH
bQ:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mI != 0 {
		goto bS
	}
	mJ = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < fK {
		goto bT
	}
	mK = m.G26
	*(*int32)(unsafe.Add(a, uint32(mK))) = fK + 1
bT:
	mL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mL
bS:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fL != 0 {
		d1 = fL
		goto bU
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fM {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fM + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	d1 = cM
bU:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fN != 0 {
		d2 = fN
		goto bW
	}
	mM = m.G5
	fO = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < fO {
		goto bX
	}
	mN = m.G5
	*(*int32)(unsafe.Add(a, uint32(mN))) = fO + 1
bX:
	fP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fP
	d2 = fP
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fQ != 0 {
		bB = d1
		bC = d2
		bD = fQ
		goto g
	}
	mO = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < fR {
		goto bY
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = fR + 1
bY:
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fS
	bB = d1
	bC = d2
	bD = fS
	goto g
ad:
	dT = 0
	lI = m.G1
	lJ = Fn6687(m, l3, l1+l2<<2, b+176, dT, b+112, l2, dQ, lI+40692, dT)
	a = m.M
	if lJ < dT {
		goto t
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if lK != 0 {
		goto bZ
	}
	lL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[48])))
	fl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fl {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fl + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dU
bZ:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if lM != 0 {
		goto b1
	}
	lN = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fm {
		goto b2
	}
	lO = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO))) = fm + 1
b2:
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = lP
b1:
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lQ != 0 {
		goto b3
	}
	lR = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < fn {
		goto b4
	}
	lS = m.G5
	*(*int32)(unsafe.Add(a, uint32(lS))) = fn + 1
b4:
	lT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = lT
b3:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if lU != 0 {
		goto b5
	}
	dV = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fo {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = fo + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dV
b5:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if lV != 0 {
		goto b7
	}
	lW = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < fp {
		goto b8
	}
	lX = m.G5
	*(*int32)(unsafe.Add(a, uint32(lX))) = fp + 1
b8:
	lY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lY
b7:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if lZ != 0 {
		goto b9
	}
	l4 = m.G5
	fq = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < fq {
		goto ca
	}
	l5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l5))) = fq + 1
ca:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l6
b9:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l7 != 0 {
		goto cb
	}
	l8 = m.G5
	fr = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < fr {
		goto cc
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = fr + 1
cc:
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ma
cb:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if mb != 0 {
		goto cd
	}
	mc = m.G26
	fs = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < fs {
		goto ce
	}
	md = m.G26
	*(*int32)(unsafe.Add(a, uint32(md))) = fs + 1
ce:
	me = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ft != 0 {
		cJ = ft
		goto cf
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fu {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = fu + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = cI
cf:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fv != 0 {
		cK = fv
		goto ch
	}
	mf = m.G5
	fw = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < fw {
		goto ci
	}
	mg = m.G5
	*(*int32)(unsafe.Add(a, uint32(mg))) = fw + 1
ci:
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fx
	cK = fx
ch:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fy != 0 {
		cL = fy
		goto cj
	}
	mh = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < fz {
		goto ck
	}
	mi = m.G5
	*(*int32)(unsafe.Add(a, uint32(mi))) = fz + 1
ck:
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fA
	cL = fA
cj:
	if 1 < uint32(l2) {
		bB = cJ
		bC = cK
		bD = cL
		goto g
	}
	mj = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if mj == 0 {
		lA = l2
		goto af
	}
	dW = l2 + 1
	if dW == 2 {
		bB = cJ
		bC = cK
		bD = cL
		goto g
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b+112+dW<<2)))
	if mk == 0 {
		lA = dW
		goto af
	}
	bB = cJ
	bC = cK
	bD = cL
	goto g
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fk {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fk + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dS
	goto ad
bw:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < fj {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = fj + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dR
	goto ae
h:
	li = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < li {
		B = aN
		C = aO
		D = aP
		E = aR
		F = aS
		G = aT
		H = aU
		I = aV
		goto a
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lj
	if lj != 0 {
		B = aN
		C = aO
		D = aP
		E = aR
		F = aS
		G = aT
		H = aU
		I = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	B = aN
	C = aO
	D = aP
	E = aR
	F = aS
	G = aT
	H = aU
	I = aV
	goto a
l:
	if aM == 0 {
		goto C
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lg {
		goto C
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lh
	if lh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
C:
	if cB == 0 {
		B = cy
		C = cz
		D = cA
		E = cC
		F = cD
		G = cE
		H = cF
		I = cG
		goto a
	}
	aN = cy
	aO = cz
	aP = cA
	aQ = cB
	aR = cC
	aS = cD
	aT = cE
	aU = cF
	aV = cG
	goto h
ai:
	le = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < le {
		cy = dB
		cz = dC
		cA = dD
		cB = dE
		cC = dF
		cD = dG
		cE = dH
		cF = dI
		cG = dK
		aM = dL
		goto l
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lf
	if lf != 0 {
		cy = dB
		cz = dC
		cA = dD
		cB = dE
		cC = dF
		cD = dG
		cE = dH
		cF = dI
		cG = dK
		aM = dL
		goto l
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	cy = dB
	cz = dC
	cA = dD
	cB = dE
	cC = dF
	cD = dG
	cE = dH
	cF = dI
	cG = dK
	aM = dL
	goto l
m:
	if cv == 0 {
		cy = cn
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cw
		aM = cx
		goto l
	}
	dB = cn
	dC = co
	dD = cp
	dE = cq
	dF = cr
	dG = cs
	dH = ct
	dI = cu
	dJ = cv
	dK = cw
	dL = cx
	goto ai
i:
	lc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lc {
		cn = aB
		co = b
		cp = aD
		cq = aE
		cr = aF
		cs = aG
		ct = aH
		cu = aI
		cv = aJ
		cw = aK
		cx = aL
		goto m
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ld
	if ld != 0 {
		cn = aB
		co = b
		cp = aD
		cq = aE
		cr = aF
		cs = aG
		ct = aH
		cu = aI
		cv = aJ
		cw = aK
		cx = aL
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cn = aB
	co = b
	cp = aD
	cq = aE
	cr = aF
	cs = aG
	ct = aH
	cu = aI
	cv = aJ
	cw = aK
	cx = aL
	goto m
e:
	lb = 0
	aB = bl
	aC = bm
	aD = bn
	aE = lb
	aF = bo
	aG = bp
	aH = bq
	aI = br
	aJ = bs
	aK = bt
	aL = lb
	goto i
d:
	la = 0
	bl = la
	bm = ae
	bn = af
	bo = ag
	bp = ah
	bq = ai
	br = aj
	bs = la
	bt = ak
	goto e
aj:
	k9 = 0
	B = k9
	C = b
	D = f
	E = 3888
	F = g
	G = h
	H = i
	I = k9
	goto a
ak:
	ae = w
	af = f
	ag = 3904
	ah = g
	ai = h
	aj = i
	ak = l
	goto d
j:
	if bb == 0 {
		cn = ba
		co = b
		cp = bc
		cq = bd
		cr = be
		cs = bf
		ct = bg
		cu = bh
		cv = bi
		cw = bj
		cx = bk
		goto m
	}
	aB = ba
	aC = bb
	aD = bc
	aE = bd
	aF = be
	aG = bf
	aH = bg
	aI = bh
	aJ = bi
	aK = bj
	aL = bk
	goto i
D:
	k7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k7 {
		ba = cb
		bb = cc
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = ch
		bh = ci
		bi = cj
		bj = ck
		bk = cm
		goto j
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k8
	if k8 != 0 {
		ba = cb
		bb = cc
		bc = cd
		bd = ce
		be = cf
		bf = cg
		bg = ch
		bh = ci
		bi = cj
		bj = ck
		bk = cm
		goto j
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	ba = cb
	bb = cc
	bc = cd
	bd = ce
	be = cf
	bf = cg
	bg = ch
	bh = ci
	bi = cj
	bj = ck
	bk = cm
	goto j
al:
	k5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < k5 {
		goto am
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = k6
	if k6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
am:
	fe = 0
	if fd == fe {
		ba = e3
		bb = e4
		bc = e5
		bd = e6
		be = e7
		bf = e8
		bg = e9
		bh = fa
		bi = fb
		bj = fc
		bk = fe
		goto j
	}
	cb = e3
	cc = e4
	cd = e5
	ce = e6
	cf = e7
	cg = e8
	ch = e9
	ci = fa
	cj = fb
	ck = fc
	cl = fd
	cm = fe
	goto D
an:
	k4 = 0
	aB = k0
	aC = k1
	aD = f
	aE = k2
	aF = k3
	aG = g
	aH = h
	aI = i
	aJ = k4
	aK = l
	aL = k4
	goto i
ao:
	k0 = kZ
	k1 = w
	k2 = T
	k3 = 3903
	goto an
E:
	kY = 0
	e3 = eT
	e4 = eU
	dA = eV
	e5 = eW
	e6 = kY
	e7 = eX
	e8 = eY
	e9 = eZ
	fa = e0
	fb = kY
	fc = e1
	fd = e2
	goto al
k:
	eT = b2
	eU = b3
	eV = b4
	eW = b5
	eX = b6
	eY = b7
	eZ = b8
	e0 = b9
	e1 = ca
	e2 = 0
	goto E
cn:
	pI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pJ = m.G11
	if pI != pJ {
		goto co
	}
	jt = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if jt <= dg {
		goto ap
	}
	if dg <= jt>>1 {
		goto ap
	}
	ju = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ju {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ju + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dg + 1
	pK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(pK+dg<<2))) = T
n:
	jy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jy {
		goto aq
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jz
	if jz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	jA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jA {
		goto ar
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jB
	if jB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ar:
	jC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jC + 1
cq:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dj = m.Env.PyObject_VectorcallMethod(m, pP, b+176, int32(-2147483647), di)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jD {
		goto as
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jE
	if jE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if dj != 0 {
		goto cr
	}
	B = di
	C = b
	D = f
	E = 3906
	F = g
	G = h
	H = i
	I = l
	goto a
F:
	bW = 0
	if c7 == bW {
		ba = bW
		bb = c6
		bc = c8
		bd = c9
		be = da
		bf = db
		bg = dc
		bh = dd
		bi = de
		bj = df
		bk = bW
		goto j
	}
	e3 = bW
	e4 = c6
	dA = c7
	e5 = c8
	e6 = c9
	e7 = da
	e8 = db
	e9 = dc
	fa = dd
	fb = de
	fc = df
	fd = bW
	goto al
o:
	iJ = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[40])))
	ex = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[85])))
	pl = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, pk, ex, pl)
	a = m.M
	if bU == 0 {
		goto cs
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iK {
		X = bU
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK + 1
	X = bU
at:
	pp = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[86])))
	pq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if iO == 0 {
		goto ct
	}
	pr = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, X, iN)
	a = m.M
	Y = pr
cu:
	if Y != 0 {
		goto cv
	}
	c5 = 0
	dB = c5
	dC = b
	dD = f
	dE = c5
	dF = 3888
	dG = g
	dH = h
	dI = i
	dJ = X
	dK = c5
	dL = c5
	goto ai
G:
	c4 = 0
	f = c4
	g = c4
	h = c4
	i = c4
	goto o
H:
	at = 0
	c6 = at
	c7 = eu
	c8 = at
	c9 = ev
	da = ew
	db = at
	dc = at
	dd = at
	de = at
	df = at
	goto F
ag:
	ng = m.G26
	if q == ng {
		goto au
	}
	nh = m.G14
	if q == nh {
		goto au
	}
	ni = m.G5
	if q != ni {
		goto cw
	}
au:
	nj = m.G26
	f5 = base.B2i32(q == nj)
cx:
	if f5 == 0 {
		goto cy
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[82])))
	if nl == 0 {
		goto G
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f6 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f6 + 1
cz:
	f7 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	f8 = 0
	P = m.Env.PyObject_VectorcallMethod(m, nn, b+176, int32(-2147483646), f8)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	gb = 3869
	if P == 0 {
		V = f8
		W = gb
		goto c
	}
	no = m.G26
	if P == no {
		goto aw
	}
	np = m.G14
	if P == np {
		goto aw
	}
	nq = m.G5
	if P != nq {
		goto cA
	}
aw:
	nr = m.G26
	iv = base.B2i32(P == nr)
cB:
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto ax
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if iv != 0 {
		goto cC
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[88])))
	es = 0
	o6 = m.G12
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	Fn6291(m, o7, o5, es, es)
	a = m.M
	V = es
	W = gb
	goto c
bA:
	fT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fT {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fT + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = o
	fU = 0
	O = m.Env.PyObject_VectorcallMethod(m, m7, b+176, int32(-2147483646), fU)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fV {
		goto ay
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	if fW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	fX = 3864
	if O == 0 {
		V = fU
		W = fX
		goto c
	}
	m8 = m.G26
	if O == m8 {
		goto az
	}
	m9 = m.G14
	if O == m9 {
		goto az
	}
	na = m.G5
	if O != na {
		goto cE
	}
az:
	nb = m.G26
	f0 = base.B2i32(O == nb)
cF:
	f1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f1 {
		goto aA
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f2
	if f2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aA:
	if f0 == 0 {
		goto ag
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[90])))
	d4 = 0
	ne = m.G12
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	Fn6291(m, nf, nd, d4, d4)
	a = m.M
	V = d4
	W = fX
	goto c
cE:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fY <= fZ {
		f0 = fZ
		goto cF
	}
	eu = O
	ev = fY
	ew = 3864
	goto H
cw:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto cx
	}
	V = f3
	W = 3868
	goto c
cy:
	ge = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[40])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[91])))
	nt = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, ns, d5, nt)
	a = m.M
	if bE == 0 {
		goto cG
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		Q = bE
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gf + 1
	Q = bE
aB:
	nx = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[92])))
	ny = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gj == 0 {
		goto cH
	}
	nz = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, o, gi)
	a = m.M
	aW = nz
cI:
	if aW != 0 {
		goto cJ
	}
	cO = 0
	ip = Q
	iq = cO
	ir = 3874
	is = cO
	it = cO
	iu = cO
cK:
	ae = ip
	af = iq
	ag = ir
	ah = is
	ai = it
	aj = iu
	ak = 0
	goto d
cA:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if gc <= gd {
		iv = gd
		goto cB
	}
	eu = P
	ev = gc
	ew = 3869
	goto H
I:
	V = 0
	W = 3874
	goto c
cG:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto cL
	}
	nu = m.G20
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, gg, nv)
	a = m.M
	if nw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	gh = Fn6258(m, d5)
	a = m.M
	if gh == 0 {
		goto I
	}
	Q = gh
	goto aB
cH:
	nA = m.Env.PyObject_GetAttr(m, o, gi)
	a = m.M
	aW = nA
	goto cI
cJ:
	nB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nC = m.G32
	if nB == nC {
		goto cM
	}
	aX = 0
	bF = Q
	gp = b + 180
	gq = -2147483647
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aX
	gr = 0
	J = Fn6235(m, bF, gp, gq, gr)
	a = m.M
	if aX == gr {
		goto J
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gs {
		goto J
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gt
	if gt != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
J:
	gu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gu {
		goto aC
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gv
	if gv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aC:
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gw {
		goto aD
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx
	if gx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aD:
	if J == 0 {
		goto I
	}
	gy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nD = m.G11
	if gy == nD {
		goto cO
	}
	nE = m.G13
	if gy != nE {
		goto cP
	}
cO:
	gz = *(*int32)(unsafe.Add(a, uint32(J)))
	if gz <= 1073741823 {
		goto cQ
	}
	cT = 0
	j = J
	bG = 0
K:
	cU = 0
	u = cU
	ac = cT
	e = cU
	k = cU
	v = cU
aE:
	if bG != 0 {
		goto cR
	}
	nH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nI = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if nH != nI {
		goto cS
	}
	if gG <= ac {
		goto p
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(nJ+ac<<2)))
	gH = *(*int32)(unsafe.Add(a, uint32(ea)))
	if gH < 1073741824 {
		gJ = gH
		ec = ea
		goto aF
	}
	ed = ea
aG:
	ee = ac + 1
	r = ed
cT:
	gO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nN = m.G13
	if gO == nN {
		goto cU
	}
	nO = m.G11
	if gO != nO {
		goto cV
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gP != 2 {
		bH = gP
		goto aH
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gR {
		gS = gQ
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gR + 1
	nP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gS = nP
cW:
	ef = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ef)))
	if gT <= 1073741823 {
		ei = ef
		g0 = gT
		g1 = cV
		goto aI
	}
	bI = ef
	bJ = cV
aJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g2 {
		d = bI
		s = bJ
		goto q
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g3
	if g3 == 0 {
		ha = bI
		hb = r
		hc = bJ
		goto aK
	}
	d = bI
	s = bJ
q:
	if v == 0 {
		goto L
	}
	hd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hd {
		goto L
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = he
	if he != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	if u == 0 {
		goto M
	}
	hf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hf {
		goto M
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hg
	if hg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	n0 = m.G5
	if d != n0 {
		goto cX
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[61])))
	n3 = m.Env.PyObject_GetOptionalAttr(m, s, n2, b+176)
	a = m.M
	if n3 != 0 {
		goto cY
	}
	n4 = m.G5
	hh = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < hh {
		goto cZ
	}
	n5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(n5))) = hh + 1
cZ:
	n6 = m.G5
	a1 = n6
c0:
	if k == 0 {
		goto N
	}
	hL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hL {
		goto N
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hM
	if hM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	hN = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[93])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[94])))
	oB = m.Env.PyObject_GetOptionalAttr(m, s, oA, b+176)
	a = m.M
	if oB != 0 {
		goto c1
	}
	hO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hO {
		a2 = cZ
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hO + 1
	a2 = cZ
aL:
	if e != 0 {
		goto c2
	}
	n = a2
	p = a1
b:
	oD = m.G5
	if p == oD {
		u = d
		ac = ee
		e = n
		k = p
		v = s
		goto aE
	}
	oE = m.G26
	if p == oE {
		goto c3
	}
	oF = m.G14
	if p != oF {
		goto c4
	}
c3:
	oG = m.G26
	hU = base.B2i32(p == oG)
c5:
	if hU != 0 {
		u = d
		ac = ee
		e = n
		k = p
		v = s
		goto aE
	}
	bM = 3885
	c0 = 0
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[95])))
	R = Fn6228(m, oI)
	a = m.M
	if R == c0 {
		a3 = bM
		a4 = c0
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oJ = m.G33
	if eo != oJ {
		goto c6
	}
	hV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hV {
		U = n
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hV + 1
	U = n
aM:
	hW = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = U
	oX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(U)+16))
	bN = Fn6750(m, b+176, 3, oX+55, hX<<25>>31+int32(uint32(hX)>>2)&7)
	a = m.M
	if bN != 0 {
		goto c7
	}
	hY = 0
	aB = hY
	aC = j
	aD = p
	aE = hY
	aF = 3886
	aG = s
	aH = d
	aI = n
	aJ = R
	aK = c0
	aL = U
	goto i
cM:
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gk {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gk + 1
c8:
	gl = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gl {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gl + 1
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gm {
		goto aN
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gn
	if gn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aN:
	aX = d7
	bF = d6
	gp = b + 176
	gq = 2
	goto cN
aO:
	io = 0
	b2 = io
	b3 = ih
	b4 = ii
	b5 = ij
	b6 = ik
	b7 = il
	b8 = im
	b9 = in
	ca = io
	goto k
aP:
	if 1073741823 < d9 {
		cT = cQ
		j = cR
		bG = cS
		goto K
	}
	gF = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	if gF != 0 {
		cT = cQ
		j = cR
		bG = cS
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	cT = cQ
	j = cR
	bG = cS
	goto K
cP:
	gC = 3874
	gD = 0
	cP = m.Env.PyObject_GetIter(m, J)
	a = m.M
	if cP != 0 {
		goto da
	}
	am = 0
	eT = am
	eU = am
	eV = J
	eW = am
	eX = gC
	eY = gD
	eZ = am
	e0 = am
	e1 = am
	e2 = am
	goto E
cQ:
	gA = gz + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = gA
	gB = 0
	d9 = gA
	cQ = gB
	cR = J
	cS = gB
	goto aP
da:
	nF = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nF)+112))
	if gE == 0 {
		d8 = 0
		ih = cP
		ii = J
		ij = d8
		ik = gC
		il = gD
		im = d8
		in = d8
		goto aO
	}
	nG = *(*int32)(unsafe.Add(a, uint32(J)))
	d9 = nG
	cQ = -1
	cR = cP
	cS = gE
	goto aP
aQ:
	ic = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aR:
	o0 = Fn6738(m)
	a = m.M
	if o0 != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ib
	ie = m.G1
	if an != 0 {
		goto dc
	}
	ig = 29282
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie + ig
	o1 = m.G34
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, ie+56102, b+32)
	a = m.M
db:
	bl = 0
	bm = j
	bn = k
	bo = 3874
	bp = v
	bq = u
	br = e
	bs = an
	bt = 0
	goto e
f:
	ae = j
	af = p
	ag = a3
	ah = s
	ai = d
	aj = n
	ak = a4
	goto d
p:
	gM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gM {
		f = k
		g = v
		h = u
		i = e
		goto o
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gN
	if gN != 0 {
		f = k
		g = v
		h = u
		i = e
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	g = v
	h = u
	i = e
	goto o
cR:
	gK = m.T0[bG].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if gK != 0 {
		ee = ac
		r = gK
		goto cT
	}
	gL = m.Env.PyErr_Occurred(m)
	a = m.M
	if gL == 0 {
		goto p
	}
	nK = m.G15
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = Fn6292(m, gL, nL)
	a = m.M
	if nM != 0 {
		goto de
	}
	ip = j
	iq = k
	ir = 3874
	is = v
	it = u
	iu = e
	goto cK
aF:
	*(*int32)(unsafe.Add(a, uint32(ec))) = gJ + 1
	ed = ec
	goto aG
cS:
	if gG <= ac {
		goto p
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j+16+ac<<2)))
	gI = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gI {
		ed = eb
		goto aG
	}
	gJ = gI
	ec = eb
	goto aF
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
aK:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	d = ha
	s = hc
	goto q
df:
	g4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g4 {
		goto aS
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g5
	if g5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	nX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(nX)+112))
	an = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if an != 0 {
		goto dg
	}
	ib = 0
	goto aQ
aT:
	ih = j
	ii = r
	ij = k
	ik = 3874
	il = v
	im = u
	in = e
	goto aO
cV:
	K = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if K != 0 {
		goto df
	}
	goto aT
aI:
	*(*int32)(unsafe.Add(a, uint32(ei))) = g0 + 1
	bI = ei
	bJ = g1
	goto aJ
dh:
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
di:
	eh = *(*int32)(unsafe.Add(a, uint32(r)+20))
	gZ = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741824 <= gZ {
		bI = eh
		bJ = cW
		goto aJ
	}
	ei = eh
	g0 = gZ
	g1 = cW
	goto aI
aH:
	if bH < 3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nQ = m.G1
	nR = m.G34
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_Format(m, nS, nQ+107363, b)
	a = m.M
	goto aT
cU:
	gU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU == 2 {
		goto dh
	}
	bH = gU
	goto aH
dj:
	eg = 0
	gV = 3874
	if !(eg <= bH) {
		b2 = 0
		b3 = j
		b4 = r
		b5 = k
		b6 = gV
		b7 = v
		b8 = u
		b9 = e
		ca = eg
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	gW = m.G1
	if bH == 1 {
		goto dk
	}
	gX = 29282
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gW + gX
	nU = m.G34
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, gW+56102, b+16)
	a = m.M
	b2 = 0
	b3 = j
	b4 = r
	b5 = k
	b6 = gV
	b7 = v
	b8 = u
	b9 = e
	ca = eg
	goto k
dk:
	gX = 107899
	goto dl
dg:
	bK = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if bK == 0 {
		ib = 1
		goto aQ
	}
	g6 = 0
	nY = m.T0[ej].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	nZ = Fn6741(m, nY, 2)
	a = m.M
	if !(g6 <= nZ) {
		g7 = 0
		cb = g7
		cc = j
		cd = k
		ce = g6
		cf = 3874
		cg = v
		ch = u
		ci = e
		cj = an
		ck = g7
		cl = bK
		cm = K
		goto D
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g8 {
		d = bK
		s = an
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g9
	if g9 != 0 {
		d = bK
		s = an
		goto q
	}
	ha = bK
	hb = K
	hc = an
	goto aK
O:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = em
	p = en
	goto b
cX:
	n8 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[98])))
	n9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if hk == 0 {
		goto dm
	}
	oa = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, d, hj)
	a = m.M
	aY = oa
dn:
	ek = 0
	if aY != 0 {
		goto do
	}
	el = 3878
aU:
	ae = j
	af = k
	ag = el
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
cY:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+176))
	n7 = m.G5
	if hi != 0 {
		a1 = hi
		goto c0
	}
	ae = j
	af = k
	ag = 3876
	ah = s
	ai = n7
	aj = e
	ak = 0
	goto d
dm:
	ob = m.Env.PyObject_GetAttr(m, d, hj)
	a = m.M
	aY = ob
	goto dn
do:
	hl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hl {
		goto aV
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hm
	if hm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	oc = m.G5
	od = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if aY == oc {
		goto dp
	}
	oe = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[98])))
	if cX == 0 {
		goto dq
	}
	of = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, hn)
	a = m.M
	ao = of
dr:
	if ao != 0 {
		goto ds
	}
	el = 3879
	goto aU
aW:
	hy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hy {
		goto aX
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hz
	if hz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	if k == 0 {
		goto P
	}
	hA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hA {
		goto P
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hB
	if hB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ou = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[98])))
	ov = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if hD == 0 {
		goto dt
	}
	ow = m.T0[hD].(func(*base.Module, int32, int32) int32)(m, d, hC)
	a = m.M
	ar = ow
du:
	if ar != 0 {
		goto dv
	}
	ae = j
	af = aq
	ag = 3880
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
dp:
	on = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[61])))
	if cX == 0 {
		goto dw
	}
	oo = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, d, hr)
	a = m.M
	ap = oo
dx:
	if ap != 0 {
		goto dy
	}
	el = 3882
	goto aU
dq:
	og = m.Env.PyObject_GetAttr(m, d, hn)
	a = m.M
	ao = og
	goto dr
ds:
	oh = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[61])))
	oj = m.Env.PyObject_GetOptionalAttr(m, ao, oi, b+176)
	a = m.M
	if oj != 0 {
		goto dz
	}
	ok = m.G5
	ho = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < ho {
		goto dA
	}
	ol = m.G5
	*(*int32)(unsafe.Add(a, uint32(ol))) = ho + 1
dA:
	om = m.G5
	aq = om
	goto aW
dz:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hp != 0 {
		aq = hp
		goto aW
	}
	hq = 0
	b2 = hq
	b3 = j
	b4 = ao
	b5 = k
	b6 = 3879
	b7 = s
	b8 = d
	b9 = e
	ca = hq
	goto k
dw:
	op = m.Env.PyObject_GetAttr(m, d, hr)
	a = m.M
	ap = op
	goto dx
dy:
	if k == 0 {
		goto Q
	}
	hs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hs {
		goto Q
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ht
	if ht != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	oq = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[94])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hv == 0 {
		goto dB
	}
	os = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, d, hu)
	a = m.M
	aZ = os
dC:
	if aZ != 0 {
		goto dD
	}
	ae = j
	af = ap
	ag = 3883
	ah = s
	ai = d
	aj = e
	ak = ek
	goto d
dB:
	ot = m.Env.PyObject_GetAttr(m, d, hu)
	a = m.M
	aZ = ot
	goto dC
dD:
	if e == 0 {
		n = aZ
		p = ap
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hw <= 1073741823) {
		n = aZ
		p = ap
		goto b
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hx
	if hx != 0 {
		n = aZ
		p = ap
		goto b
	}
	em = aZ
	en = ap
	goto O
dt:
	ox = m.Env.PyObject_GetAttr(m, d, hC)
	a = m.M
	ar = ox
	goto du
dv:
	hE = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[93])))
	oy = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[94])))
	oz = m.Env.PyObject_GetOptionalAttr(m, ar, oy, b+176)
	a = m.M
	if oz != 0 {
		goto dE
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hF {
		a0 = cY
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hF + 1
	a0 = cY
aY:
	hH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hH {
		goto aZ
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hI
	if hI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aZ:
	if e != 0 {
		goto dF
	}
	n = a0
	p = aq
	goto b
dE:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if hG != 0 {
		a0 = hG
		goto aY
	}
	bL = 0
	cb = bL
	cc = j
	cd = aq
	ce = bL
	cf = 3880
	cg = s
	ch = d
	ci = e
	cj = bL
	ck = bL
	cl = ar
	cm = bL
	goto D
dF:
	hJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hJ <= 1073741823) {
		n = a0
		p = aq
		goto b
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hK
	if hK == 0 {
		em = a0
		en = aq
		goto O
	}
	n = a0
	p = aq
	goto b
c1:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	oC = m.G5
	if hP != 0 {
		a2 = hP
		goto aL
	}
	ae = j
	af = a1
	ag = 3877
	ah = s
	ai = oC
	aj = e
	ak = 0
	goto d
c2:
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(hQ <= 1073741823) {
		n = a2
		p = a1
		goto b
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hR
	if hR != 0 {
		n = a2
		p = a1
		goto b
	}
	em = a2
	en = a1
	goto O
c4:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if hS <= hT {
		hU = hT
		goto c5
	}
	a3 = 3884
	a4 = hS
	goto f
c6:
	oK = m.G27
	if eo != oK {
		goto dG
	}
	oL = m.G27
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+44))
	oN = m.T0[oM].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	c1 = oN
a0:
	if c1 != 0 {
		U = c1
		goto aM
	}
	bl = 0
	bm = j
	bn = p
	bo = 3886
	bp = s
	bq = d
	br = n
	bs = R
	bt = c0
	goto e
dG:
	oO = m.G25
	if eo == oO {
		oP = m.G25
		oQ = *(*int32)(unsafe.Add(a, uint32(oP)+44))
		oR = m.T0[oQ].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		c1 = oR
		goto a0
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[99])))
	oU = m.Env.PyObject_Format(m, n, oT)
	a = m.M
	c1 = oU
	goto a0
c7:
	hZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hZ {
		goto a1
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = h0
	if h0 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	oY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oZ = m.G32
	if oY == oZ {
		goto dH
	}
	as = R
	c2 = -2147483647
	bQ = 0
	c3 = b + 236
R:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bN
	bR = Fn6235(m, as, c3, c2, 0)
	a = m.M
	Fn6160(m, bQ)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < h5 {
		goto a2
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = h6
	if h6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a2:
	h7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h7 {
		goto a3
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h8
	if h8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a3:
	bS = 0
	if bR == bS {
		a3 = bM
		a4 = bS
		goto f
	}
	er = 0
	Fn6291(m, bR, er, er, er)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h9 {
		a3 = bM
		a4 = bS
		goto f
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ia
	if ia != 0 {
		a3 = bM
		a4 = bS
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a3 = bM
	a4 = bS
	goto f
dH:
	bO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h1 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h1 + 1
dI:
	h2 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < h2 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = h2 + 1
dJ:
	ep = 2
	eq = b + 232
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		as = bO
		c2 = ep
		bQ = bP
		c3 = eq
		goto R
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		as = bO
		c2 = ep
		bQ = bP
		c3 = eq
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	as = bO
	c2 = ep
	bQ = bP
	c3 = eq
	goto R
dc:
	ig = 107899
	goto dd
cC:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[82])))
	if o9 == 0 {
		goto G
	}
	iy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iy {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = iy + 1
dK:
	iz = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = q
	iA = 0
	S = m.Env.PyObject_VectorcallMethod(m, pb, b+176, int32(-2147483646), iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iB {
		goto a4
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iC
	if iC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	iD = 3870
	if S == 0 {
		V = iA
		W = iD
		goto c
	}
	pc = m.G26
	if S == pc {
		goto a5
	}
	pd = m.G14
	if S == pd {
		goto a5
	}
	pe = m.G5
	if S != pe {
		goto dL
	}
a5:
	pf = m.G26
	iG = base.B2i32(S == pf)
dM:
	iH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iH {
		goto a6
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iI
	if iI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a6:
	if iG == 0 {
		goto G
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[101])))
	et = 0
	pi = m.G12
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	Fn6291(m, pj, ph, et, et)
	a = m.M
	V = et
	W = iD
	goto c
dL:
	iE = 0
	iF = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if iE <= iF {
		iG = iF
		goto dM
	}
	eu = S
	ev = iE
	ew = 3870
	goto H
cs:
	iL = m.Env.PyErr_Occurred(m)
	a = m.M
	if iL == 0 {
		goto dN
	}
	pm = m.G20
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, iL, pn)
	a = m.M
	if po == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	iM = Fn6258(m, ex)
	a = m.M
	if iM == 0 {
		goto aj
	}
	X = iM
	goto at
ct:
	ps = m.Env.PyObject_GetAttr(m, X, iN)
	a = m.M
	Y = ps
	goto cu
cv:
	iP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iP {
		goto a7
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iQ
	if iQ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a7:
	pt = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pu = m.G32
	if pt == pu {
		goto dO
	}
	iV = -2147483648
	iW = b + 176 | 4
	au = 0
	a5 = Y
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mV
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mW
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = m0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	pv = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[102])))
	if av == 0 {
		i5 = au
		i6 = a5
		goto dQ
	}
	iX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iX {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = iX + 1
dR:
	l = m.Env.PyObject_Vectorcall(m, a5, iW, iV, av)
	a = m.M
	if au == 0 {
		goto S
	}
	iY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iY {
		goto S
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iZ
	if iZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	i0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i0 {
		goto a8
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i1
	if i1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	i2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i2 {
		goto a9
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i3
	if i3 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a9:
	if l != 0 {
		goto dS
	}
	i4 = 0
	i5 = i4
	i6 = i4
dQ:
	eA = 0
	c6 = eA
	c7 = i5
	c8 = f
	c9 = i6
	da = 3888
	db = g
	dc = h
	dd = i
	de = eA
	df = eA
	goto F
dO:
	ey = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < iR {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = iR + 1
dT:
	iS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iS {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iS + 1
dU:
	iT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iT {
		goto ba
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iU
	if iU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	iV = 1
	iW = b + 176
	au = ez
	a5 = ey
	goto dP
dS:
	pw = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[92])))
	px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(px)+72))
	if i8 == 0 {
		goto dV
	}
	py = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, c, i7)
	a = m.M
	w = py
dW:
	if w != 0 {
		goto dX
	}
	B = 0
	C = b
	D = f
	E = 3903
	F = g
	G = h
	H = i
	I = l
	goto a
dV:
	pz = m.Env.PyObject_GetAttr(m, c, i7)
	a = m.M
	w = pz
	goto dW
dX:
	i9 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[40])))
	eB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[103])))
	pB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, pA, eB, pB)
	a = m.M
	if bV == 0 {
		goto dY
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ja {
		Z = bV
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = ja + 1
	Z = bV
bb:
	pF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	pG = m.G32
	if pF == pG {
		goto dZ
	}
	jh = b + 180
	a6 = Z
	ji = -2147483648
	aw = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aw
	pH = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[104])))
	if ax == 0 {
		jr = a6
		js = aw
		goto d1
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jj {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = jj + 1
d2:
	T = m.Env.PyObject_Vectorcall(m, a6, jh, ji, ax)
	a = m.M
	if aw == 0 {
		goto T
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jk {
		goto T
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jl
	if jl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	jm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jm {
		goto bc
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jn
	if jn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	jo = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jo {
		goto bd
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jp
	if jp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bd:
	if T != 0 {
		goto cn
	}
	jq = 0
	jr = jq
	js = jq
d1:
	c6 = w
	c7 = jr
	c8 = f
	c9 = 0
	da = 3904
	db = g
	dc = h
	dd = i
	de = js
	df = l
	goto F
dY:
	jb = m.Env.PyErr_Occurred(m)
	a = m.M
	if jb == 0 {
		goto d3
	}
	pC = m.G20
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_GivenExceptionMatches(m, jb, pD)
	a = m.M
	if pE == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jc = Fn6258(m, eB)
	a = m.M
	if jc == 0 {
		goto ak
	}
	Z = jc
	goto bb
dZ:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jd {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jd + 1
d4:
	je = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < je {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = je + 1
d5:
	jf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jf {
		goto be
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jg
	if jg != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
be:
	jh = b + 176
	a6 = eC
	ji = 1
	aw = eD
	goto d0
co:
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	eE = 0
	dh = m.Env.PyObject_VectorcallMethod(m, pN, b+176, int32(-2147483646), eE)
	a = m.M
	if dh == eE {
		kZ = eE
		goto ao
	}
	jw = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < jw {
		goto n
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = jx
	if jx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	goto n
ap:
	jv = 0
	pL = m.Env.PyList_Append(m, w, T)
	a = m.M
	if jv <= pL {
		goto n
	}
	kZ = jv
	goto ao
cr:
	jF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jF {
		goto bf
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jG
	if jG != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bf:
	pQ = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[106])))
	pR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if jI == 0 {
		goto d6
	}
	pS = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, o, jH)
	a = m.M
	x = pS
d7:
	if x != 0 {
		goto d8
	}
	B = di
	C = b
	D = f
	E = 3907
	F = g
	G = h
	H = i
	I = l
	goto a
d6:
	pT = m.Env.PyObject_GetAttr(m, o, jH)
	a = m.M
	x = pT
	goto d7
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pU = m.G11
	if jJ == pU {
		goto d9
	}
	pV = m.G13
	if jJ != pV {
		goto ea
	}
d9:
	jK = *(*int32)(unsafe.Add(a, uint32(x)))
	if jK <= 1073741823 {
		goto eb
	}
	do = 0
	y = x
	bX = 0
U:
	aa = do
	L = 0
V:
	if bX != 0 {
		goto ec
	}
	pY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pZ = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if pY != pZ {
		goto ed
	}
	if jP <= aa {
		goto r
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(p0+aa<<2)))
	jQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if jQ < 1073741824 {
		eI = eG
		jS = jQ
		goto bg
	}
	eJ = eG
bh:
	dy = aa + 1
	a9 = eJ
ee:
	if L == 0 {
		goto W
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kQ {
		goto W
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kR
	if kR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	kS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kS {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kS + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a9
	kT = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dz = m.Env.PyObject_VectorcallMethod(m, qE, b+176, int32(-2147483645), int32(0))
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kU {
		goto bi
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kV
	if kV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	if dz != 0 {
		goto eg
	}
	bl = a9
	bm = y
	bn = f
	bo = 3908
	bp = g
	bq = h
	br = i
	bs = 0
	bt = l
	goto e
bj:
	if 1073741823 < eF {
		do = dl
		y = dm
		bX = dn
		goto U
	}
	jO = eF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jO
	if jO != 0 {
		do = dl
		y = dm
		bX = dn
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	do = dl
	y = dm
	bX = dn
	goto U
ea:
	dk = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if dk != 0 {
		goto eh
	}
	aN = 0
	aO = b
	aP = f
	aQ = x
	aR = 3907
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
eb:
	jL = jK + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = jL
	jM = 0
	dl = jM
	dm = x
	eF = jL
	dn = jM
	goto bj
eh:
	pW = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(pW)+112))
	if jN == 0 {
		k0 = 0
		k1 = dk
		k2 = x
		k3 = 3907
		goto an
	}
	pX = *(*int32)(unsafe.Add(a, uint32(x)))
	dl = -1
	dm = dk
	eF = pX
	dn = jN
	goto bj
r:
	jV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jV {
		goto bk
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jW
	if jW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	p4 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[109])))
	p5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(p5)+72))
	if jY == 0 {
		goto ei
	}
	p6 = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, o, jX)
	a = m.M
	z = p6
ej:
	if z != 0 {
		goto ek
	}
	B = L
	C = b
	D = f
	E = 3909
	F = g
	G = h
	H = i
	I = l
	goto a
ec:
	jT = m.T0[bX].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if jT != 0 {
		dy = aa
		a9 = jT
		goto ee
	}
	jU = m.Env.PyErr_Occurred(m)
	a = m.M
	if jU == 0 {
		goto r
	}
	p1 = m.G15
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = Fn6292(m, jU, p2)
	a = m.M
	if p3 != 0 {
		goto el
	}
	bl = L
	bm = y
	bn = f
	bo = 3907
	bp = g
	bq = h
	br = i
	bs = 0
	bt = l
	goto e
bg:
	*(*int32)(unsafe.Add(a, uint32(eI))) = jS + 1
	eJ = eI
	goto bh
ed:
	if jP <= aa {
		goto r
	}
	eH = *(*int32)(unsafe.Add(a, uint32(y+16+aa<<2)))
	jR = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jR {
		eJ = eH
		goto bh
	}
	eI = eH
	jS = jR
	goto bg
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
ei:
	p7 = m.Env.PyObject_GetAttr(m, o, jX)
	a = m.M
	z = p7
	goto ej
ek:
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	p8 = m.G11
	if jZ == p8 {
		goto em
	}
	p9 = m.G13
	if jZ != p9 {
		goto en
	}
em:
	j0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if j0 <= 1073741823 {
		goto eo
	}
	dt = 0
	A = z
	bY = 0
X:
	ab = dt
	t = L
Y:
	if bY != 0 {
		goto ep
	}
	qc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qd = m.G11
	j6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if qc != qd {
		goto eq
	}
	if j6 <= ab {
		goto s
	}
	qe = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(qe+ab<<2)))
	j7 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if j7 < 1073741824 {
		j9 = j7
		eO = eM
		goto bl
	}
	eP = eM
bm:
	dw = ab + 1
	a8 = eP
er:
	if t == 0 {
		goto Z
	}
	kI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kI {
		goto Z
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kJ
	if kJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kK {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kK + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a8
	kL = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	dx = m.Env.PyObject_VectorcallMethod(m, qC, b+176, int32(-2147483645), int32(0))
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kM {
		goto bn
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kN
	if kN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	if dx != 0 {
		goto et
	}
	aN = a8
	aO = b
	aP = f
	aQ = A
	aR = 3910
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
bo:
	if 1073741823 < eL {
		dt = dq
		A = dr
		bY = ds
		goto X
	}
	j5 = eL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j5
	if j5 != 0 {
		dt = dq
		A = dr
		bY = ds
		goto X
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	dt = dq
	A = dr
	bY = ds
	goto X
en:
	j3 = 3909
	eK = 0
	dp = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if dp == eK {
		bl = L
		bm = z
		bn = f
		bo = j3
		bp = g
		bq = h
		br = i
		bs = eK
		bt = l
		goto e
	}
	qa = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qa)+112))
	if j4 != 0 {
		goto eu
	}
	aB = L
	aC = z
	aD = f
	aE = dp
	aF = j3
	aG = g
	aH = h
	aI = i
	aJ = eK
	aK = l
	aL = 0
	goto i
eo:
	j1 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = j1
	j2 = 0
	dq = j2
	eL = j1
	dr = z
	ds = j2
	goto bo
eu:
	qb = *(*int32)(unsafe.Add(a, uint32(z)))
	dq = -1
	eL = qb
	dr = dp
	ds = j4
	goto bo
s:
	kc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kc {
		goto bp
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kd
	if kd != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bp:
	ke = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[40])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[111])))
	qj = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, qi, eQ, qj)
	a = m.M
	if bZ == 0 {
		goto ev
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kf {
		N = bZ
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kf + 1
	N = bZ
bq:
	qn = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[112])))
	qo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if kj == 0 {
		goto ew
	}
	qp = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, c, ki)
	a = m.M
	ay = qp
ex:
	kk = 0
	if ay != 0 {
		goto ey
	}
	b2 = t
	b3 = kk
	b4 = N
	b5 = f
	b6 = 3912
	b7 = g
	b8 = h
	b9 = i
	ca = l
	goto k
ep:
	ka = m.T0[bY].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ka != 0 {
		dw = ab
		a8 = ka
		goto er
	}
	kb = m.Env.PyErr_Occurred(m)
	a = m.M
	if kb == 0 {
		goto s
	}
	qf = m.G15
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn6292(m, kb, qg)
	a = m.M
	if qh != 0 {
		goto ez
	}
	aN = t
	aO = b
	aP = f
	aQ = A
	aR = 3909
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
bl:
	*(*int32)(unsafe.Add(a, uint32(eO))) = j9 + 1
	eP = eO
	goto bm
eq:
	if j6 <= ab {
		goto s
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A+16+ab<<2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < j8 {
		eP = eN
		goto bm
	}
	j9 = j8
	eO = eN
	goto bl
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
ev:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto br
	}
	qk = m.G20
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, kg, ql)
	a = m.M
	if qm != 0 {
		goto eA
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
br:
	kh = Fn6258(m, eQ)
	a = m.M
	if kh != 0 {
		N = kh
		goto bq
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
eA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
ew:
	qq = m.Env.PyObject_GetAttr(m, c, ki)
	a = m.M
	ay = qq
	goto ex
ey:
	qr = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[112])))
	qs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	km = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if km == 0 {
		goto eB
	}
	qt = m.T0[km].(func(*base.Module, int32, int32) int32)(m, o, kl)
	a = m.M
	a7 = qt
eC:
	if a7 != 0 {
		goto eD
	}
	eT = t
	eU = kk
	eV = N
	eW = f
	eX = 3913
	eY = g
	eZ = h
	e0 = i
	e1 = l
	e2 = ay
	goto E
eB:
	qu = m.Env.PyObject_GetAttr(m, o, kl)
	a = m.M
	a7 = qu
	goto eC
eD:
	qv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qw = m.G32
	if qv == qw {
		goto eE
	}
	ad = 0
	du = -2147483646
	dv = b + 180
	az = N
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ad
	kr = 0
	aA = Fn6235(m, az, dv, du, kr)
	a = m.M
	if ad == kr {
		goto ab
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ks {
		goto ab
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kt
	if kt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ab:
	ku = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ku {
		goto bs
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kv
	if kv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	kw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kw {
		goto bt
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bt:
	ky = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ky {
		goto bu
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kz
	if kz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	if aA != 0 {
		goto eF
	}
	B = t
	C = b
	D = f
	E = 3911
	F = g
	G = h
	H = i
	I = l
	goto a
eE:
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kn {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = kn + 1
eG:
	ko = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ko {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ko + 1
eH:
	eR = 3
	eS = b + 176
	kp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kp {
		ad = b1
		du = eR
		dv = eS
		az = b0
		goto aa
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kq
	if kq != 0 {
		ad = b1
		du = eR
		dv = eS
		az = b0
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ad = b1
	du = eR
	dv = eS
	az = b0
	goto aa
eF:
	qx = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[112])))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(qy)+76))
	if kB == 0 {
		goto eI
	}
	qz = m.T0[kB].(func(*base.Module, int32, int32, int32) int32)(m, c, kA, aA)
	a = m.M
	kC = qz
eJ:
	if 0 <= kC {
		goto eK
	}
	aN = t
	aO = b
	aP = f
	aQ = aA
	aR = 3911
	aS = g
	aT = h
	aU = i
	aV = l
	goto h
eI:
	qA = m.Env.PyObject_SetAttr(m, c, kA, aA)
	a = m.M
	kC = qA
	goto eJ
eK:
	kD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kD {
		goto bv
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kE
	if kE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bv:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		ff = kF
		bu = t
		dM = b
		bv = f
		bw = g
		bx = h
		by = i
		bz = l
		goto ah
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	ff = kH
	bu = t
	dM = b
	bv = f
	bw = g
	bx = h
	by = i
	bz = l
	goto ah
et:
	kO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kO {
		ab = dw
		t = a8
		goto Y
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kP
	if kP != 0 {
		ab = dw
		t = a8
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	ab = dw
	t = a8
	goto Y
eg:
	kW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kW {
		aa = dy
		L = a9
		goto V
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = kX
	if kX != 0 {
		aa = dy
		L = a9
		goto V
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	aa = dy
	L = a9
	goto V
}
func Fn8447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, jr, b, c, js, jt, bV, dH, ju, jv, jw, dI, jx, bW, jy, ap int32
	var dJ, dK, jz, jA, jB, dL, A, jC, dM, jD, dN, jE, jF, bX, dO, dP int32
	var dQ, bY, jG, jH, bZ, aq, dR, dS, b0, b1, b2, dT, dU, bc, F, bd int32
	var jI, jJ, dV, ar, dW, dX, b3, dY, dZ, b4, d0, d1, as, at, jK, jL int32
	var jM, jN, b5, au, jO, jP, jQ, jR, b6, b7, d2, jS, jT, d3, jU, jV int32
	var jW, be, p, b8, d4, jX, jY, jZ, b9, ca, d5, d6, j0, j1, j2, d7 int32
	var d8, j3, j4, j5, j6, d9, j7, j8, j9, ka, cb, ea, eb, cc, ec, kb int32
	var kc, ed, kd, ke, kf, bf, ee, kg, kh, ki, cd, ef, eg, ce, eh, kj int32
	var kk, ei, kl, km, kn, bg, ej, ko, kp, kq, cf, ek, el, cg, em, kr int32
	var ks, en, kt, ku, kv, bh, eo, kw, kx, ky, ch, ep, eq, bi, kz, kA int32
	var kB, kC, ci, er, kD, kE, es, kF, kG, kH, q, et, eu, ev, kI, kJ int32
	var ew, ex, ey, cj, ez, eA, eB, kK, ck, eC, kL, kM, kN, cl, eD, eE int32
	var cm, eF, kO, kP, eG, kQ, kR, kS, r, eH, eI, eJ, kT, kU, eK, eL int32
	var eM, cn, eN, eO, eP, kV, co, eQ, kW, kX, kY, cp, eR, eS, cq, eT int32
	var kZ, k0, k1, aa, eU, s, cr, eV, k2, k3, eW, k4, k5, k6, i, eX int32
	var k7, k8, eY, eZ, e0, bj, e1, k9, e2, la, bk, cs, bl, bm, e3, g int32
	var bn, av, U, lb, lc, e4, ld, ct, e5, cu, e6, e7, cv, cw, e8, e9 int32
	var le, lf, lg, fa, fb, lh, fc, ab, li, lj, lk, cx, cy, fd, fe, cz int32
	var ff, ll, lm, fg, ln, lo, lp, bo, fh, lq, lr, ls, cA, fi, fj, cB int32
	var fk, lt, lu, fl, lv, lw, lx, bp, fm, ly, lz, lA, cC, fn, fo, fp int32
	var lB, fq, cD, lC, fr, lD, lE, j, fs, ft, cE, lF, lG, fu, fv, cF int32
	var fw, fx, fy, lH, cG, fz, fA, lI, lJ, lK, cH, fB, fC, fD, bq, fE int32
	var lL, fF, lM, lN, lO, lP, lQ, cI, aw, lR, fG, fH, fI, cJ, fJ, fK int32
	var lS, lT, lU, lV, h, fL, fM, lW, lX, fN, fO, cK, fP, lY, fQ, cL int32
	var fR, fS, ax, lZ, l3, l4, l5, cM, fT, fU, l6, l7, l8, cN, fV, cO int32
	var fW, cP, fX, ay, fY, fZ, k, f0, f1, l9, cQ, cR, az, f2, ma, mb int32
	var f3, f4, f5, f6, aA, mc, md, me, br, f7, f8, mf, cS, mg, bs, bt int32
	var f9, ga, mh, aB, mi, cT, aC, mj, mk, gb, ml, mm, l, mn, bu, ac int32
	var gc, ad, gd, bv, aD, mo, mp, aE, mq, ge, gf, mr, ae, bw, gg, gh int32
	var gi, ms, mt, mu, cU, cV, mv, G, mw, gj, mx, gk, my, mz, B, gl int32
	var gm, mA, mB, cW, cX, gn, gp, gq, gr, cY, aF, gs, gt, gu, bx, gv int32
	var gw, gx, gy, mC, cZ, mD, mE, mF, mG, mH, aG, aH, mI, mJ, mK, V int32
	var af, mL, mM, mN, mO, by, mP, mQ, C, bz, W, mR, mS, mT, H, gz int32
	var mU, mV, mW, gA, gB, mX, mY, c0, bA, gC, gD, gE, gF, aI, gG, gH int32
	var mZ, m0, m1, m2, gI, aJ, m3, gJ, gK, gL, gM, bB, gN, gO, m4, m5 int32
	var ag, gP, c1, m6, gQ, gR, gS, c2, gT, c3, m7, m8, I, m9, gU, na int32
	var gV, nb, nc, c4, gW, gX, c5, nd, ne, ah, c6, gY, gZ, c7, c8, c9 int32
	var g0, g1, bC, aK, bD, nf, ng, g2, aL, da, g3, g4, bE, g5, g6, bF int32
	var nh, ni, D, g7, nj, nk, db, bG, g8, g9, ha, hb, hc, aM, hd, nl int32
	var nm, nn, no, dc, aN, np, he, hf, dd, hg, hh, nq, hi, de, nr, hj int32
	var ns, nt, X, hk, hl, aO, aP, hm, nu, nv, df, nw, nx, aQ, dg, hn int32
	var ho, dh, hp, hq, J, ny, nz, nA, nB, nC, nD, K, L, N, nE, nF int32
	var nG, nH, Y, nI, nJ, aR, hr, hs, ht, bH, hu, hv, hw, bI, hx, hy int32
	var nK, hz, hA, nL, di, nM, aS, hB, hC, nN, nO, nP, hD, dj, O, dk int32
	var Z, nQ, nR, nS, P, hE, hF, nT, nU, nV, hG, hH, nW, nX, dl, bJ int32
	var hI, hJ, hK, hL, hM, hN, aT, nY, nZ, n0, n1, hO, aU, bK, hP, hQ int32
	var hR, hS, hT, hU, dm, hV, hW, hX, n2, dn, n3, aV, hY, hZ, n4, n5 int32
	var n6, h0, do, h1, h2, h3, h4, h5, ai, aj, aW, h6, n7, h7, h8, h9 int32
	var ia, ib, n8, dp, n9, aX, ic, id, oa, ob, oc, ie, E, od, ig, oe int32
	var ih, of, og, dq, ii, ij, ik, dr, oh, oi, ak, ds, il, im, dt, du int32
	var dv, in, io, bL, Q, bM, oj, ok, ip, aY, iq, ir, is, dw, it, iu int32
	var iv, iw, ix, dx, iy, ol, dy, om, aZ, iz, iA, on, oo, op, iB, dz int32
	var R, oq, or, dA, bN, iC, iD, iE, iF, iG, a0, iH, os, ot, ou, ov int32
	var iI, a1, bO, iJ, iK, iL, iM, iN, iO, iP, ow, iQ, dB, ox, iR, oy int32
	var oz, t, iS, iT, oA, oB, oC, oD, a2, iU, iV, dC, iW, iX, al, iY int32
	var iZ, i0, i1, oE, i2, i3, i4, dD, oF, i5, i6, i7, i8, oG, oH, oI int32
	var i9, am, an, ao, bP, n, bQ, bR, dE, d, e, f, dF, u, v, w int32
	var x, y, z, oJ, a3, a4, a5, a6, a7, a8, a9, ja, jb, jc, jd, je int32
	var jf, ba, S, T, bb, bS, jg, jh, bT, ji, jj, jk, jl, jm, jn, oK int32
	var jo, bU, dG, oL, jp, jq int32
	_, _, _ = l5, l8, oI
	o = 0
	jr = m.G0
	b = jr - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	js = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch js {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		jp = b
		jq = o
	}
ba:
	m.G0 = jp + 112
	return jq
K:
	oL = *(*int32)(unsafe.Add(a, uint32(dG)+108))
	jp = dG
	jq = oL
	goto ba
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8178(m, l0)
	a = m.M
	dG = bU
	goto K
g:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS == 0 {
		goto p
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jg {
		goto p
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jh
	if jh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
p:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bT == 0 {
		goto q
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ji {
		goto q
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jj
	if jj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
q:
	if S == 0 {
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jk {
		goto r
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jl
	if jl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	if T == 0 {
		goto s
	}
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto s
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	oK = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	if oK == 0 {
		bU = b
		goto h
	}
	Fn8430(m, 0)
	a = m.M
	jo = m.G1
	Fn8167(m, jo+71766, bb, jo+1010)
	a = m.M
	bU = b
	goto h
L:
	if a9 == 0 {
		goto t
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ja {
		goto t
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jb
	if jb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	if a8 == 0 {
		goto u
	}
	jc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jc {
		goto u
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jd
	if jd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	if a5 == 0 {
		ba = a3
		S = a4
		T = a6
		bb = a7
		goto g
	}
	je = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < je {
		ba = a3
		S = a4
		T = a6
		bb = a7
		goto g
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jf
	if jf != 0 {
		ba = a3
		S = a4
		T = a6
		bb = a7
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	ba = a3
	S = a4
	T = a6
	bb = a7
	goto g
c:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a3 = u
	a4 = v
	a5 = w
	a6 = x
	a7 = y
	a8 = z
	a9 = oJ
	goto L
a:
	dF = 0
	u = d
	v = dF
	w = dF
	x = e
	y = f
	z = dF
	goto c
M:
	d = l1
	e = 0
	f = 156
	goto a
i:
	dE = 0
	u = l1
	v = dE
	w = bQ
	x = dE
	y = bR
	z = dE
	goto c
b:
	d = l1
	e = n
	f = 185
	goto a
j:
	d = l1
	e = 0
	f = bP
	goto a
e:
	u = l1
	v = 0
	w = am
	x = an
	y = s
	z = ao
	goto c
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i2
	i7 = m.G1
	if cR != 0 {
		goto bc
	}
	i8 = 29282
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i7 + i8
	oG = m.G34
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, i7+56102, b+32)
	a = m.M
	i9 = 0
	u = l1
	v = i9
	w = g
	x = dD
	y = s
	z = i9
	goto c
N:
	i6 = 0
	u = l1
	v = i6
	w = g
	x = i5
	y = s
	z = i6
	goto c
O:
	i3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i3 {
		goto P
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i4
	if i4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	dD = 0
	oF = Fn8439(m)
	a = m.M
	if oF == dD {
		goto bb
	}
	i5 = dD
	goto N
Q:
	h6 = 0
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h7 = m.Env.PySequence_Contains(m, aW, n7)
	a = m.M
	if h6 <= h7 {
		goto be
	}
	d = l1
	e = h6
	f = 208
	goto a
f:
	ba = l1
	S = ai
	T = 0
	bb = aj
	goto g
R:
	u = h1
	v = h2
	w = h3
	x = h4
	y = h5
	z = 0
	goto c
S:
	nK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if nK != 0 {
		goto v
	}
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hz
	hA = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[113])))
	di = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[114])))
	nM = *(*int32)(unsafe.Add(a, uint32(di)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, nL, di, nM)
	a = m.M
	if aS == hz {
		goto bf
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hB {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hB + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	O = aS
bh:
	dk = 207
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		bP = dk
		goto j
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	nR = m.G14
	nS = m.G26
	if nQ != 0 {
		goto bi
	}
	P = nR
bj:
	hE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hE + 1
bk:
	hF = 0
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[115])))
	nV = m.Env.PyDict_SetItem(m, Z, nU, P)
	a = m.M
	if nV < hF {
		h1 = l1
		h2 = hF
		h3 = Z
		h4 = P
		h5 = dk
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hG {
		goto T
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hH
	if hH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
T:
	nW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nX = m.G32
	if nW == nX {
		goto bl
	}
	hM = -2147483645
	hN = b + 48 | 4
	aT = O
bm:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nZ
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n1
	hO = 0
	aU = Fn8160(m, aT, hN, hM, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bK == hO {
		goto w
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hP {
		goto w
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hQ
	if hQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hR {
		goto U
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hS
	if hS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	hT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hT {
		goto V
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hU
	if hU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dm
	if aU == dm {
		d = l1
		e = dm
		f = dk
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hV {
		goto v
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hW
	if hW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	hX = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[113])))
	dn = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[117])))
	n3 = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, n2, dn, n3)
	a = m.M
	if aV == 0 {
		goto bn
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = hY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = aV
	goto Q
W:
	if aR == 0 {
		goto x
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hr {
		goto x
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hs
	if hs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ht
	bH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bH == ht {
		goto y
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hu {
		goto y
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hv
	if hv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
y:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hw
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bI == hw {
		goto z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hx {
		goto z
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hy
	if hy != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto S
A:
	l = 0
	Fn8127(m, l)
	a = m.M
	Fn8127(m, l)
	a = m.M
	Fn8127(m, l)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	Fn8127(m, l)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	if bu == l {
		bv = l
		aD = l
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	gc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gc {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gc + 1
bp:
	ad = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if ad != 0 {
		goto bq
	}
	bv = 0
	aD = ac
B:
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[118])))
	aE = Fn8159(m, mp)
	a = m.M
	if aE != 0 {
		goto br
	}
	aG = l
	aH = 201
k:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8418(m, l1, mI, mJ, mK)
	a = m.M
	V = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	mL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	Fn8127(m, af)
	a = m.M
	Fn8127(m, aG)
	a = m.M
	Fn8127(m, af)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, mM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	mN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8127(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	Fn8424(m, V, b+80, b+76, b+72)
	a = m.M
	Fn8415(m, V, b+84, b+88, b+92)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if mO != 0 {
		goto C
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[114])))
	C = Fn8159(m, mQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	bz = 207
	if C == by {
		aO = by
		aP = bz
		goto l
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		aO = by
		aP = bz
		goto l
	}
	mR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	mS = m.G14
	mT = m.G26
	if mR != 0 {
		goto bs
	}
	H = mS
bt:
	gz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gz + 1
bu:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[115])))
	mW = m.Env.PyDict_SetItem(m, W, mV, H)
	a = m.M
	if mW < 0 {
		K = W
		L = H
		N = bz
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gA {
		goto X
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gB
	if gB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	mX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mY = m.G32
	if mX == mY {
		goto bv
	}
	aI = C
	gG = b + 48 | 4
	gH = -2147483645
bw:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	gI = 0
	aJ = Fn8160(m, aI, gG, gH, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aJ
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gJ {
		goto Y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gK
	if gK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	gL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gL {
		goto Z
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gM
	if gM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	if aJ == bB {
		K = bB
		L = bB
		N = bz
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gN {
		goto C
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gO
	if gO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[117])))
	ag = Fn8159(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	gP = 208
	if ag == 0 {
		hl = gP
		goto bx
	}
	c1 = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	gQ = m.Env.PySequence_Contains(m, ag, m6)
	a = m.M
	if gQ < c1 {
		K = c1
		L = c1
		N = gP
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gR {
		goto aa
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gS
	if gS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aa:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	if gQ != 1 {
		goto by
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gT
	c3 = 209
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[117])))
	I = Fn8159(m, m8)
	a = m.M
	if I == gT {
		aO = c2
		aP = c3
		goto l
	}
	m9 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[119])))
	na = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if gV == 0 {
		goto bz
	}
	nb = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, I, gU)
	a = m.M
	c4 = nb
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	if c4 == 0 {
		K = I
		L = c2
		N = c3
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gW {
		goto ab
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gX
	if gX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	nd = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	ne = m.G32
	if nd == ne {
		goto bB
	}
	bC = -2147483647
	aK = 0
	bD = b + 52
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	nf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g2 = 0
	aL = Fn8160(m, ng, bD, bC, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	Fn8127(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g2
	da = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g3 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < g3 {
		goto ac
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = g4
	if g4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ac:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	if aL == bE {
		K = bE
		L = bE
		N = c3
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g5 {
		goto ad
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g6
	if g6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[114])))
	D = Fn8159(m, ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	g7 = 210
	if D == bF {
		aO = bF
		aP = g7
		goto l
	}
	nj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nk = m.G32
	if nj == nk {
		goto bC
	}
	hc = b + 52
	aM = D
	hd = -2147483646
bD:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nm
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = no
	dc = 0
	aN = Fn8160(m, aM, hc, hd, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	np = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dc
	he = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < he {
		goto ae
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hf
	if hf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ae:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dd
	if aN == dd {
		K = dd
		L = dc
		N = g7
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hg {
		goto af
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hh
	if hh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
by:
	nq = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[121])))
	de = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nr = *(*int32)(unsafe.Add(a, uint32(de)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if hj == 0 {
		goto bE
	}
	ns = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, de, hi)
	a = m.M
	X = ns
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	hk = 211
	if X != 0 {
		goto bG
	}
	hl = hk
bx:
	aO = 0
	aP = hl
l:
	K = 0
	L = aO
	N = aP
d:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8418(m, V, nE, nF, nG)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8127(m, nH)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	nI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn8127(m, nI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8127(m, nJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	h1 = V
	h2 = Y
	h3 = K
	h4 = L
	h5 = N
	goto R
a9:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	ml = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ml
	if l2 != 0 {
		aR = gb
		goto W
	}
	goto A
a8:
	jt = m.G5
	if l2 == jt {
		goto bH
	}
	bV = 0
	dH = 155
	if l2 == bV {
		d = l1
		e = bV
		f = dH
		goto a
	}
	ju = m.G1
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.Env.PyErr_SetString(m, jw, ju+68829)
	a = m.M
	d = l1
	e = bV
	f = dH
	goto a
bH:
	dI = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[113])))
	bW = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[122])))
	jy = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, jx, bW, jy)
	a = m.M
	if ap == 0 {
		goto bI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dJ {
		A = ap
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ + 1
	A = ap
ag:
	jC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[123])))
	jD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dN == 0 {
		goto bJ
	}
	jE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, A, dM)
	a = m.M
	bX = jE
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bX
	dO = 156
	if bX == 0 {
		bQ = A
		bR = dO
		goto i
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ah:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	jG = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	jH = m.G32
	if jG == jH {
		goto bL
	}
	bc = -2147483647
	F = 0
	bd = b + 52
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	jI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dV = 0
	ar = Fn8160(m, jJ, bd, bc, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if F == dV {
		goto F
	}
	dW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dW {
		goto F
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dX
	if dX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dY {
		goto ai
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = dZ
	if dZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ai:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	if ar == b4 {
		d = l1
		e = b4
		f = dO
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	at = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[124])))
	jL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[125])))
	jM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[113])))
	jN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[126])))
	b5 = Fn8161(m, at+849156, 8, jK, c, jL, jM, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5
	if b5 != 0 {
		goto bM
	}
	ai = as
	aj = 160
	goto f
bI:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto bN
	}
	jz = m.G20
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_GivenExceptionMatches(m, dK, jA)
	a = m.M
	if jB == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	dL = Fn8170(m, bW)
	a = m.M
	if dL == 0 {
		goto M
	}
	A = dL
	goto ag
bJ:
	jF = m.Env.PyObject_GetAttr(m, A, dM)
	a = m.M
	bX = jF
	goto bK
bL:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dR {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dR + 1
bO:
	dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dS {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dS + 1
bP:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b1 = 2
	b2 = b + 48
	dT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dT {
		bc = b1
		F = aq
		bd = b2
		goto E
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = dU
	if dU != 0 {
		bc = b1
		F = aq
		bd = b2
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bc = b1
	F = aq
	bd = b2
	goto E
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	au = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[127])))
	jP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[125])))
	jQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[113])))
	jR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[128])))
	b6 = Fn8161(m, au+849172, 8, jO, c, jP, jQ, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	if b6 == 0 {
		ai = as
		aj = 170
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	jS = m.G9
	jT = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[129])))
	if d2 == jS {
		goto bQ
	}
	jU = m.G10
	if d2 != jU {
		goto bR
	}
bQ:
	jV = Fn8438(m, b7, d3)
	a = m.M
	be = jV
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	if be != 0 {
		goto bT
	}
	ai = as
	aj = 183
	goto f
bR:
	jW = m.Env.PyObject_GetItem(m, b7, d3)
	a = m.M
	be = jW
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = be
	p = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	if p == 0 {
		ai = as
		aj = 185
		goto f
	}
	b8 = 0
	d4 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[130])))
	jY = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[131])))
	jZ = m.Env.PyDict_SetItem(m, p, jX, jY)
	a = m.M
	if jZ < b8 {
		n = b8
		goto b
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = 186
	if b9 == 0 {
		d = l1
		e = b8
		f = ca
		goto a
	}
	d5 = 0
	d6 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[132])))
	j1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[133])))
	j2 = m.Env.PyDict_SetItem(m, b9, j0, j1)
	a = m.M
	if j2 < d5 {
		d = l1
		e = d5
		f = ca
		goto a
	}
	d7 = m.G1
	d8 = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j4 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[134])))
	j5 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[135])))
	j6 = m.Env.PyDict_SetItem(m, j3, j4, j5)
	a = m.M
	if j6 < d8 {
		d = l1
		e = d8
		f = ca
		goto a
	}
	d9 = 0
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[136])))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ka = m.Env.PyDict_SetItem(m, p, j8, j9)
	a = m.M
	if ka < d9 {
		n = d9
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ea = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ea {
		goto ak
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = eb
	if eb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	kb = m.G9
	kc = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[137])))
	if ec == kb {
		goto bU
	}
	kd = m.G10
	if ec != kd {
		goto bV
	}
bU:
	ke = Fn8438(m, cc, ed)
	a = m.M
	bf = ke
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	if bf != 0 {
		goto bX
	}
	d = l1
	e = 0
	f = 187
	goto a
bV:
	kf = m.Env.PyObject_GetItem(m, cc, ed)
	a = m.M
	bf = kf
	goto bW
bX:
	ee = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[137])))
	ki = m.Env.PyDict_SetItem(m, p, kh, bf)
	a = m.M
	if ki < ee {
		n = ee
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ef = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ef {
		goto al
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = eg
	if eg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	kj = m.G9
	kk = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[138])))
	if eh == kj {
		goto bY
	}
	kl = m.G10
	if eh != kl {
		goto bZ
	}
bY:
	km = Fn8438(m, ce, ei)
	a = m.M
	bg = km
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	if bg != 0 {
		goto b1
	}
	d = l1
	e = 0
	f = 188
	goto a
bZ:
	kn = m.Env.PyObject_GetItem(m, ce, ei)
	a = m.M
	bg = kn
	goto b0
b1:
	ej = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[138])))
	kq = m.Env.PyDict_SetItem(m, p, kp, bg)
	a = m.M
	if kq < ej {
		n = ej
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ek = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ek {
		goto am
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = el
	if el != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	em = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	kr = m.G9
	ks = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[139])))
	if em == kr {
		goto b2
	}
	kt = m.G10
	if em != kt {
		goto b3
	}
b2:
	ku = Fn8438(m, cg, en)
	a = m.M
	bh = ku
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bh
	if bh != 0 {
		goto b5
	}
	d = l1
	e = 0
	f = 189
	goto a
b3:
	kv = m.Env.PyObject_GetItem(m, cg, en)
	a = m.M
	bh = kv
	goto b4
b5:
	eo = 0
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[139])))
	ky = m.Env.PyDict_SetItem(m, p, kx, bh)
	a = m.M
	if ky < eo {
		n = eo
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ep = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ep {
		goto an
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eq
	if eq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
an:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[129])))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kC = m.Env.PyDict_SetItem(m, p, kA, kB)
	a = m.M
	if kC < bi {
		n = bi
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	er = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	kD = m.G9
	kE = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[140])))
	if er == kD {
		goto b6
	}
	kF = m.G10
	if er != kF {
		goto b7
	}
b6:
	kG = Fn8438(m, ci, es)
	a = m.M
	q = kG
b8:
	et = 191
	if q == 0 {
		d = l1
		e = bi
		f = et
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eu + 1
b9:
	ev = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	ew = 0
	ex = m.Env.PyObject_VectorcallMethod(m, kJ, b+48, int32(-2147483646), ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		ck = ex
		goto ca
	}
	cj = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		eA = cj
		goto cb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ez {
		goto ao
	}
	eA = ez
cb:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ao:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ck = kK
ca:
	if ck == 0 {
		d = l1
		e = ew
		f = et
		goto a
	}
	eC = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[140])))
	kN = m.Env.PyDict_SetItem(m, p, kM, ck)
	a = m.M
	if kN < eC {
		n = eC
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eD = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eD {
		goto ap
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eE
	if eE != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	kO = m.G9
	kP = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[143])))
	if eF == kO {
		goto cc
	}
	kQ = m.G10
	if eF != kQ {
		goto cd
	}
cc:
	kR = Fn8438(m, cm, eG)
	a = m.M
	r = kR
ce:
	eH = 192
	if r == 0 {
		bP = eH
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eI {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eI + 1
cf:
	eJ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	eK = 0
	eL = m.Env.PyObject_VectorcallMethod(m, kU, b+48, int32(-2147483646), eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eM {
		co = eL
		goto cg
	}
	cn = eM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	if cn != 0 {
		eO = cn
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN
ch:
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eP
	if eP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aq:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	co = kV
cg:
	if co == 0 {
		d = l1
		e = eK
		f = eH
		goto a
	}
	eQ = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[144])))
	kY = m.Env.PyDict_SetItem(m, p, kX, co)
	a = m.M
	if kY < eQ {
		n = eQ
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eR {
		goto ar
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = eS
	if eS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ar:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	eT = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[145])))
	k0 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[146])))
	k1 = m.Env.PyDict_SetItem(m, p, kZ, k0)
	a = m.M
	if k1 < cq {
		n = cq
		goto b
	}
	aa = 0
	eU = m.Env.PyList_New(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eU
	s = 194
	if eU == aa {
		d = l1
		e = aa
		f = s
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	k2 = m.G9
	k3 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[147])))
	if eV == k2 {
		goto ci
	}
	k4 = m.G10
	if eV != k4 {
		goto cj
	}
ci:
	k5 = Fn8438(m, cr, eW)
	a = m.M
	i = k5
ck:
	if i == 0 {
		d = l1
		e = aa
		f = s
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k7 = m.G11
	if eX == k7 {
		goto cl
	}
	k8 = m.G13
	if eX != k8 {
		goto cm
	}
cl:
	eY = *(*int32)(unsafe.Add(a, uint32(i)))
	if eY <= 1073741823 {
		goto cn
	}
	g = i
	bn = 0
	av = 0
G:
	U = bn
co:
	if av != 0 {
		goto cp
	}
	lb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lc = m.G11
	e4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lb != lc {
		goto cq
	}
	if e4 <= U {
		goto m
	}
	ld = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ld+U<<2)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if e5 < 1073741824 {
		e7 = e5
		cv = ct
		goto as
	}
	cw = ct
at:
	h = cw
	fL = U + 1
cr:
	fM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lW = m.G13
	if fM == lW {
		goto cs
	}
	lX = m.G11
	if fM != lX {
		goto ct
	}
	fN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fN != 2 {
		ax = fN
		goto au
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fP {
		fQ = fO
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fP + 1
	lY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fQ = lY
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if fR <= 1073741823 {
		cP = cL
		fX = fR
		goto av
	}
	ay = cL
aw:
	fY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fY {
		aA = ay
		goto n
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fZ
	if fZ == 0 {
		f5 = ay
		f6 = h
		goto ax
	}
	aA = ay
n:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	md = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = md
	Fn8127(m, mc)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn8127(m, me)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = f7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	f8 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	cS = 0
	mg = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[142])))
	bs = m.Env.PyObject_VectorcallMethod(m, mg, b+48, int32(-2147483646), cS)
	a = m.M
	Fn8127(m, br)
	a = m.M
	if bs == cS {
		i5 = cS
		goto N
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f9 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = f9 + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	ga = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mh
	aB = 0
	mi = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[142])))
	cT = m.Env.PyObject_VectorcallMethod(m, mi, b+48, int32(-2147483646), aB)
	a = m.M
	Fn8127(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	if cT == aB {
		am = g
		an = aB
		ao = bs
		goto e
	}
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	if aC == 0 {
		u = l1
		v = cT
		w = g
		x = aB
		y = s
		z = bs
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = cT
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = bs
	mj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mk = Fn8448(m, mj, aC)
	a = m.M
	if mk != 0 {
		bQ = g
		bR = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	U = fL
	goto co
b7:
	kH = m.Env.PyObject_GetItem(m, ci, es)
	a = m.M
	q = kH
	goto b8
cd:
	kS = m.Env.PyObject_GetItem(m, cm, eG)
	a = m.M
	r = kS
	goto ce
cj:
	k6 = m.Env.PyObject_GetItem(m, cr, eW)
	a = m.M
	i = k6
	goto ck
ay:
	if 1073741823 < cs {
		g = bk
		bn = bl
		av = bm
		goto G
	}
	e3 = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e3
	if e3 != 0 {
		g = bk
		bn = bl
		av = bm
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = bk
	bn = bl
	av = bm
	goto G
cm:
	bj = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if bj != 0 {
		goto cx
	}
	e1 = 0
	u = l1
	v = e1
	w = e1
	x = aa
	y = s
	z = i
	goto c
cn:
	eZ = eY + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eZ
	e0 = 0
	bk = i
	cs = eZ
	bl = e0
	bm = e0
	goto ay
cx:
	k9 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(k9)+112))
	if e2 == 0 {
		am = bj
		an = aa
		ao = i
		goto e
	}
	la = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = bj
	cs = la
	bl = -1
	bm = e2
	goto ay
m:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		goto az
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
az:
	lh = m.G1
	fc = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[147])))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lk = m.Env.PyDict_SetItem(m, ab, li, lj)
	a = m.M
	if fc <= lk {
		goto cy
	}
	cx = 0
	a3 = l1
	a4 = cx
	a5 = cx
	a6 = fc
	a7 = 185
	a8 = cx
	a9 = ab
	goto L
cp:
	e8 = m.T0[av].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if e8 != 0 {
		h = e8
		fL = U
		goto cr
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto m
	}
	le = m.G15
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn8202(m, e9, lf)
	a = m.M
	if lg == 0 {
		bQ = g
		bR = s
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
as:
	*(*int32)(unsafe.Add(a, uint32(cv))) = e7 + 1
	cw = cv
	goto at
cq:
	if e4 <= U {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+16+U<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < e6 {
		cw = cu
		goto at
	}
	e7 = e6
	cv = cu
	goto as
cy:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fd {
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fe
	if fe != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ff = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	ll = m.G9
	lm = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[148])))
	if ff == ll {
		goto cz
	}
	ln = m.G10
	if ff != ln {
		goto cA
	}
cz:
	lo = Fn8438(m, cz, fg)
	a = m.M
	bo = lo
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	if bo != 0 {
		goto cC
	}
	d = l1
	e = 0
	f = 195
	goto a
cA:
	lp = m.Env.PyObject_GetItem(m, cz, fg)
	a = m.M
	bo = lp
	goto cB
cC:
	fh = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[148])))
	ls = m.Env.PyDict_SetItem(m, ab, lr, bo)
	a = m.M
	if ls < fh {
		n = fh
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fi = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	lt = m.G9
	lu = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[149])))
	if fk == lt {
		goto cD
	}
	lv = m.G10
	if fk != lv {
		goto cE
	}
cD:
	lw = Fn8438(m, cB, fl)
	a = m.M
	bp = lw
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if bp != 0 {
		goto cG
	}
	d = l1
	e = 0
	f = 196
	goto a
cE:
	lx = m.Env.PyObject_GetItem(m, cB, fl)
	a = m.M
	bp = lx
	goto cF
cG:
	fm = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[149])))
	lA = m.Env.PyDict_SetItem(m, ab, lz, bp)
	a = m.M
	if lA < fm {
		n = fm
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fn = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aC:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fp
	lB = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[150])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lC = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if fr == fp {
		goto cH
	}
	lD = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, cD, fq)
	a = m.M
	j = lD
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	fs = 197
	if j == 0 {
		bP = fs
		goto j
	}
	ft = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ft {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ft + 1
cJ:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	fu = m.Env.PyObject_VectorcallMethod(m, lG, b+48, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fv {
		cG = fu
		goto cK
	}
	cF = fv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cF
	if cF != 0 {
		fx = cF
		goto cL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw
cL:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fy
	if fy != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cG = lH
cK:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fz
	if cG == fz {
		d = l1
		e = cE
		f = fs
		goto a
	}
	fA = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[150])))
	lK = m.Env.PyDict_SetItem(m, ab, lJ, cG)
	a = m.M
	if lK < fA {
		n = fA
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fB = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fB {
		goto aE
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fD
	Fn8416(m, l1, b+92, b+88, b+84)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bq
	fE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fE {
		fF = bq
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fE + 1
	lL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fF = lL
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fF
	lM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lO
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[152])))
	cI = 0
	aw = m.Env.PyObject_VectorcallMethod(m, lQ, b+48, int32(-2147483644), cI)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cI
	if aw == cI {
		goto A
	}
	fG = Fn8429(m, l0, aw, b+108)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fH {
		goto aF
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fI
	if fI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if fG == 1 {
		goto cN
	}
	if fG != 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fJ {
		goto aG
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fK
	if fK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	lS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aR = lS
	goto W
cH:
	lE = m.Env.PyObject_GetAttr(m, cD, fq)
	a = m.M
	j = lE
	goto cI
cN:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lV
	Fn8189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dG = b
	goto K
ax:
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	aA = f5
	goto n
ct:
	k = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if k != 0 {
		goto cO
	}
	am = g
	an = 0
	ao = h
	goto e
av:
	*(*int32)(unsafe.Add(a, uint32(cP))) = fX + 1
	ay = cP
	goto aw
cP:
	cN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	fV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < fV {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = fV + 1
cQ:
	cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741824 <= fW {
		ay = cO
		goto aw
	}
	cP = cO
	fX = fW
	goto av
au:
	if ax < 3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	lZ = m.G1
	l3 = m.G34
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_Format(m, l4, lZ+107363, b)
	a = m.M
	am = g
	an = 0
	ao = h
	goto e
cs:
	fS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fS == 2 {
		goto cP
	}
	ax = fS
	goto au
cR:
	cM = 0
	if ax < cM {
		am = g
		an = cM
		ao = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	fT = m.G1
	if ax == 1 {
		goto cS
	}
	fU = 29282
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fT + fU
	l6 = m.G34
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_Format(m, l7, fT+56102, b+16)
	a = m.M
	am = g
	an = cM
	ao = h
	goto e
cS:
	fU = 107899
	goto cT
cO:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	l9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l9)+112))
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	if cR == 0 {
		i2 = 0
		goto O
	}
	az = m.T0[cQ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if az == 0 {
		i2 = 1
		goto O
	}
	f2 = 0
	ma = m.T0[cQ].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	mb = Fn8436(m, ma, 2)
	a = m.M
	if mb < f2 {
		u = l1
		v = az
		w = g
		x = k
		y = s
		z = f2
		goto c
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f3 {
		aA = az
		goto n
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f4
	if f4 != 0 {
		aA = az
		goto n
	}
	f5 = az
	f6 = k
	goto ax
bq:
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		bv = ad
		aD = ac
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gd + 1
	bv = ad
	aD = ac
	goto B
br:
	mq = Fn8202(m, aD, aE)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ge {
		goto aI
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gf
	if gf != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8196(m, l1, aD, mr, bv)
	a = m.M
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if mq == ae {
		goto cU
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gg
	if bw == gg {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gh {
		goto o
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gi
	if gi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
o:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn8418(m, l1, mF, mG, mH)
	a = m.M
	goto S
cU:
	ms = m.G20
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = Fn8417(m, l1, mt)
	a = m.M
	if mu == 0 {
		aG = ae
		aH = 200
		goto k
	}
	cU = m.G1
	Fn8167(m, cU+71558, 200, cU+1010)
	a = m.M
	Fn8415(m, l1, b+96, b+100, b+104)
	a = m.M
	cV = 204
	mv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[153])))
	G = Fn8159(m, mv)
	a = m.M
	if G == 0 {
		aG = ae
		aH = cV
		goto k
	}
	mw = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[154])))
	mx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if gk == 0 {
		goto cV
	}
	my = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, G, gj)
	a = m.M
	B = my
cW:
	if B != 0 {
		goto cX
	}
	aG = G
	aH = cV
	goto k
cV:
	mz = m.Env.PyObject_GetAttr(m, G, gj)
	a = m.M
	B = mz
	goto cW
cX:
	gl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gl {
		goto aJ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gm
	if gm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	mA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mB = m.G32
	if mA == mB {
		goto cY
	}
	cY = 0
	aF = B
	gs = b + 52
	gt = -2147483648
cZ:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cY
	bx = Fn8160(m, aF, gs, gt, gu)
	a = m.M
	Fn8127(m, cY)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aK:
	if bx != 0 {
		goto c0
	}
	aG = 0
	aH = cV
	goto k
cY:
	cW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gn {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = gn + 1
c1:
	gp = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gp {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gp + 1
c2:
	gq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gq {
		goto aL
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gr
	if gr != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aL:
	cY = cX
	aF = cW
	gs = b + 48
	gt = 1
	goto cZ
c0:
	gx = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gx {
		goto aM
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gy
	if gy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aM:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn8127(m, mC)
	a = m.M
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	mD = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn8127(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	mE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8127(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	goto o
bG:
	hm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hm {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hm + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	nu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nv
	df = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[155])))
	aQ = m.Env.PyObject_VectorcallMethod(m, nx, b+48, int32(-2147483645), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn8127(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hn = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hn {
		goto aN
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = ho
	if ho != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aN:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dh
	if aQ == dh {
		K = dh
		L = df
		N = hk
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hp {
		goto aO
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hq
	if hq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aO:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	ny = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn8418(m, V, ny, nz, nA)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn8196(m, V, nB, nC, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	d = V
	e = J
	f = aH
	goto a
bs:
	H = mT
	goto bt
bv:
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c0
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < gC {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = gC + 1
c4:
	gD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gD {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gD + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto aP
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aP:
	aI = bA
	gG = b + 48
	gH = 4
	goto bw
bz:
	nc = m.Env.PyObject_GetAttr(m, I, gU)
	a = m.M
	c4 = nc
	goto bA
bB:
	ah = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gY {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gY + 1
c6:
	gZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gZ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gZ + 1
c7:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	c8 = 2
	c9 = b + 48
	g0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < g0 {
		bC = c8
		aK = ah
		bD = c9
		goto D
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = g1
	if g1 != 0 {
		bC = c8
		aK = ah
		bD = c9
		goto D
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	bC = c8
	aK = ah
	bD = c9
	goto D
bC:
	db = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = db
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	g8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < g8 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = g8 + 1
c8:
	g9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g9 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9 + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	ha = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ha {
		goto aQ
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hb
	if hb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	hc = b + 48
	aM = bG
	hd = 3
	goto bD
bE:
	nt = m.Env.PyObject_GetAttr(m, de, hi)
	a = m.M
	X = nt
	goto bF
bf:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto aR
	}
	nN = m.G20
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = m.Env.PyErr_GivenExceptionMatches(m, hC, nO)
	a = m.M
	if nP != 0 {
		goto da
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hD
	d = l1
	e = hD
	f = 207
	goto a
aR:
	dj = Fn8170(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dj
	if dj != 0 {
		O = dj
		goto bh
	}
	d = l1
	e = 0
	f = 207
	goto a
da:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
bi:
	P = nS
	goto bj
bl:
	dl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hI {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hI + 1
db:
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hJ + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bJ
	hK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hK {
		goto aS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aS:
	hM = 4
	hN = b + 48
	aT = bJ
	goto bm
bn:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto aT
	}
	n4 = m.G20
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, hZ, n5)
	a = m.M
	if n6 != 0 {
		goto dd
	}
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h0
	ai = h0
	aj = 208
	goto f
aT:
	do = Fn8170(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	if do != 0 {
		aW = do
		goto Q
	}
	ai = 0
	aj = 208
	goto f
dd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
be:
	h8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h8 {
		goto aU
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h9
	if h9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if h7 != 1 {
		goto aV
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ia
	ib = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[113])))
	dp = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[117])))
	n9 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, n8, dp, n9)
	a = m.M
	if aX == ia {
		goto de
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ic {
		E = aX
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ic + 1
	E = aX
aW:
	od = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[119])))
	oe = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if ih == 0 {
		goto df
	}
	of = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, E, ig)
	a = m.M
	dq = of
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	ii = 209
	if dq == 0 {
		bQ = E
		bR = ii
		goto i
	}
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto aX
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ik
	if ik != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+100))
	oh = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	oi = m.G32
	if oh == oi {
		goto dh
	}
	bL = -2147483647
	Q = 0
	bM = b + 52
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	oj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ip = 0
	aY = Fn8160(m, ok, bM, bL, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	if Q == ip {
		goto I
	}
	iq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iq {
		goto I
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ir
	if ir != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = is
	dw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	it = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < it {
		goto aY
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iu
	if iu != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aY:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iv
	if aY == iv {
		d = l1
		e = is
		f = ii
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iw {
		goto aZ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ix
	if ix != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	iy = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[113])))
	dy = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[114])))
	om = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, ol, dy, om)
	a = m.M
	if aZ == dx {
		goto di
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iz {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iz + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	R = aZ
dk:
	oq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	or = m.G32
	if oq == or {
		goto dl
	}
	iG = -2147483646
	a0 = R
	iH = b + 52
dm:
	os = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ot
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ov
	iI = 0
	a1 = Fn8160(m, a0, iH, iG, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bO == iI {
		goto J
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iJ {
		goto J
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iK
	if iK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iL {
		goto a0
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iM
	if iM != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iN
	if a1 != 0 {
		goto dn
	}
	d = l1
	e = iN
	f = 210
	goto a
a1:
	d = l1
	e = 0
	f = 209
	goto a
aV:
	ow = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[121])))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ox = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if iR == 0 {
		goto do
	}
	oy = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, dB, iQ)
	a = m.M
	t = oy
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	iS = 211
	if t == 0 {
		bP = iS
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	iT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iT {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iT + 1
dq:
	oA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oB
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	a2 = m.Env.PyObject_VectorcallMethod(m, oD, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	iU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iU {
		goto a2
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iV
	if iV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iW {
		goto a3
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = iX
	if iX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
a3:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	if a2 == al {
		u = l1
		v = al
		w = al
		x = al
		y = iS
		z = al
		goto c
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iY {
		goto a4
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iZ
	if iZ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a4:
	i0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < i1 {
		bU = b
		goto h
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = i1 + 1
	bU = b
	goto h
de:
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto dr
	}
	oa = m.G20
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, id, ob)
	a = m.M
	if oc == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	ie = Fn8170(m, dp)
	a = m.M
	if ie == 0 {
		goto a1
	}
	E = ie
	goto aW
df:
	og = m.Env.PyObject_GetAttr(m, E, ig)
	a = m.M
	dq = og
	goto dg
dh:
	ak = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	il = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < il {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = il + 1
ds:
	im = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < im {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = im + 1
dt:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ds
	du = 2
	dv = b + 48
	in = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < in {
		bL = du
		Q = ak
		bM = dv
		goto H
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = io
	if io != 0 {
		bL = du
		Q = ak
		bM = dv
		goto H
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	bL = du
	Q = ak
	bM = dv
	goto H
di:
	iA = m.Env.PyErr_Occurred(m)
	a = m.M
	if iA == 0 {
		goto a5
	}
	on = m.G20
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, iA, oo)
	a = m.M
	if op != 0 {
		goto du
	}
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iB
	d = l1
	e = iB
	f = 210
	goto a
a5:
	dz = Fn8170(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	if dz != 0 {
		R = dz
		goto dk
	}
	d = l1
	e = 0
	f = 210
	goto a
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dl:
	dA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dA
	bN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iC {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = iC + 1
dv:
	iD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iD {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = iD + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	iE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iE {
		goto a6
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iF
	if iF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a6:
	iG = 3
	a0 = bN
	iH = b + 48
	goto dm
dn:
	iO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iO {
		goto a7
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iP
	if iP != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aV
do:
	oz = m.Env.PyObject_GetAttr(m, dB, iQ)
	a = m.M
	t = oz
	goto dp
bc:
	i8 = 107899
	goto bd
}
func Fn9495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fw, m4, m5, m6, m7, fx, fy, m8, m9, fz, fA int64
	var na, b, eh, nb, ei, ej, fB, nc, nd, fC, ne, fD, nf, fE, ek, fF int32
	var ng, fG, nh, fH, el, fI, ni, fJ, nj, fK, em, nk, do, nl, nm, nn int32
	var dp, fL, fM, en, fN, no, dq, np, fO, nq, nr, ns, fP, nt, fQ, fR int32
	var bp, al, k, nu, fS, nv, nw, nx, ny, dr, nz, nA, nB, ds, fT, fU int32
	var dt, fV, fW, du, fX, fY, fZ, f0, f1, f2, f3, nC, eo, nD, ci, f4 int32
	var f5, nE, nF, nG, f6, am, nH, f7, nI, f8, nJ, nK, an, f9, ga, nL int32
	var gb, nM, gc, nN, nO, Z, gd, ge, nP, nQ, nR, nS, gf, gg, gh, gi int32
	var gj, gk, nT, dv, nU, ac, gl, gm, nV, nW, nX, gn, ao, nY, gp, nZ int32
	var gq, n0, n1, ap, gr, gs, n2, gt, n3, gu, n4, n5, aK, gv, gw, gx int32
	var n6, ep, n7, cj, gy, gz, n8, n9, oa, gA, aq, ob, gB, oc, gC, od int32
	var oe, ar, gD, gE, gF, of, gG, og, gH, oh, oi, dw, z, gI, gJ, bq int32
	var gK, gL, gM, gN, oj, ok, ol, gO, as, om, gP, on, gQ, oo, op, at int32
	var gR, gS, oq, gT, or, gU, os, ot, ck, gV, gW, gX, gY, gZ, h, g0 int32
	var ou, eq, ov, cl, g1, g2, ow, ox, oy, g3, au, oz, g4, oA, g5, oB int32
	var oC, br, g6, g7, g8, g9, dx, er, oD, oE, oF, ha, hb, oG, oH, aL int32
	var hc, hd, oI, oJ, g, he, hf, hg, aa, oK, oL, oM, ad, hh, hi, oN int32
	var oO, oP, hj, hk, dy, hl, hm, hn, f, oQ, oR, oS, ae, ho, hp, oT int32
	var oU, hq, oV, hr, i, W, hs, ht, oW, oX, oY, hu, oZ, hv, hw, hx int32
	var o0, o1, bs, hy, hz, aG, o2, o3, o4, aH, hA, dz, X, hB, hC, o5 int32
	var o6, o7, af, hD, hE, o8, o9, pa, hF, hG, es, av, hH, hI, pb, et int32
	var hJ, pc, pd, pe, pf, pg, ag, hK, eu, ph, pi, pj, hL, hM, pk, pl int32
	var hN, hO, hP, hQ, hR, aw, T, hS, hT, pm, pn, po, aI, hU, aM, ah int32
	var hV, hW, hX, pp, pq, hY, pr, hZ, bt, bu, h0, ps, pt, h1, pu, pv int32
	var h2, h3, h4, h5, h6, h7, cm, o, p, l, n, dA, d, dB, h8, pw int32
	var ev, px, cn, h9, ia, py, pz, pA, ib, ax, pB, ic, pC, id, pD, pE int32
	var ay, ie, ig, pF, pG, ew, ex, ih, ii, ij, ik, il, im, bv, co, j int32
	var in, io, ip, iq, ey, ir, is, pH, ez, it, pI, pJ, dC, iu, pK, pL int32
	var iv, iw, ix, dD, bw, pM, iy, u, eA, dE, eB, pN, pO, iz, iA, iB int32
	var c, q, A, r, v, s, w, t, pP, pQ, iC, pR, eC, iD, eD, iE int32
	var iF, eE, eF, iG, iH, pS, pT, pU, iI, iJ, iK, iL, pV, pW, cp, pX int32
	var pY, pZ, ai, iM, iN, p0, p1, p2, iO, iP, iQ, dF, iR, iS, e, az int32
	var iT, iU, iV, iW, iX, iY, p3, p4, bx, eG, iZ, i0, i1, p5, p6, p7 int32
	var p8, p9, qa, qb, qc, i2, i3, qd, by, i4, i5, i6, i7, eH, y, i8 int32
	var i9, qe, ja, qf, qg, qh, qi, cq, eI, jb, jc, qj, jd, qk, ql, qm int32
	var qn, qo, je, qp, jf, qq, cr, jg, qr, jh, eJ, bz, ji, jj, jk, jl int32
	var eK, eL, eM, jm, jn, aA, dG, jo, dH, qs, qt, jp, jq, jr, js, jt int32
	var qu, cs, qv, qw, eN, qx, qy, qz, qA, ju, aB, qB, qC, qD, qE, qF int32
	var eO, jv, jw, jx, jy, qG, qH, qI, qJ, jz, jA, jB, jC, jD, jE, dI int32
	var jF, aN, qK, jG, jH, jI, jJ, jK, jL, jM, dJ, qL, dK, jN, qM, qN int32
	var jO, qO, eP, qP, ct, jP, jQ, qQ, qR, qS, jR, aC, qT, jS, qU, jT int32
	var qV, qW, aj, dL, jU, jV, qX, qY, cu, qZ, q0, eQ, eR, jW, jX, jY int32
	var jZ, bA, cv, j0, j1, bB, j2, j3, j4, j5, j6, j7, eS, bC, j8, j9 int32
	var ka, q1, kb, kc, kd, bD, ke, kf, kg, kh, ki, dM, kj, q2, q3, kk int32
	var eT, eU, eV, kl, bE, eW, km, kn, ko, kp, q4, q5, bF, eX, kq, kr int32
	var ks, q6, q7, q8, q9, ra, rb, rc, rd, kt, dN, ku, re, rf, kv, kw int32
	var rg, bG, aD, kx, ky, kz, kA, rh, ri, rj, rk, B, eY, kB, kC, rl int32
	var cw, rm, rn, eZ, ro, rp, rq, aE, rr, rs, rt, ru, rv, e0, kD, kE int32
	var kF, dO, dP, dQ, kG, rw, cx, kH, kI, kJ, dR, kK, rx, ry, e1, e2 int32
	var e3, kL, cy, U, V, e4, e5, Y, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, aO, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, bH, k7 int32
	var ak, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, e6, e7, e8, x, lV, lW, e9, fa, fb, fc, C, lX, lY, lZ int32
	var l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, bI int32
	var aJ, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, mj, mk, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, ft, fu, fv, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, ml, mm, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var mn, mo, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, mp, mq, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, mr, ms, mt, mu, ea, eb, ab int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, mv int32
	var c9, aF, da, ec, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, mw int32
	var mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, ed, mW, mX, ee, mY, mZ, ef int32
	var m0, m1, eg, m2, m3, dm, dn int32
	var rz, rA float64
	_, _ = nn, nB
	fw = 0
	na = m.G0
	b = na - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fw
	eh = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb
	m4 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m5
	if l3 == 0 {
		goto ai
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ei < 0 {
		goto v
	}
	if ei == 0 {
		goto ai
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto bM
	default:
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	dr = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr + 64085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dr + 107899
	nz = m.G16
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, dr+107279, b)
	a = m.M
k:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ds == 0 {
		goto w
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fT {
		goto w
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = fU
	if fU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dt == 0 {
		goto x
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fV {
		goto x
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = fW
	if fW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
x:
	du = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if du == 0 {
		goto y
	}
	fX = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < fX {
		goto y
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = fY
	if fY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
y:
	fZ = m.G1
	Fn9297(m, fZ+64080, 279, fZ+3054)
	a = m.M
	dm = 0
	dn = b
l:
	m.G0 = dn + 144
	return dm
ak:
	if db == 0 {
		goto z
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto z
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
z:
	if dc == 0 {
		goto A
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto A
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
A:
	if dd == 0 {
		goto B
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto B
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
B:
	if de == 0 {
		goto C
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto C
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
C:
	if df == 0 {
		goto D
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto D
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
D:
	if dg == 0 {
		goto E
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto E
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
E:
	if dh == 0 {
		goto F
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto F
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
F:
	if di == 0 {
		goto G
	}
	mK = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mK {
		goto G
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mL
	if mL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
G:
	if dj == 0 {
		goto H
	}
	mM = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mM {
		goto H
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = mN
	if mN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
H:
	if dk == 0 {
		goto I
	}
	mO = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mO {
		goto I
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mP
	if mP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
I:
	if dl == 0 {
		goto J
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mQ {
		goto J
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mR
	if mR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
J:
	if da == 0 {
		goto K
	}
	mS = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mS {
		goto K
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mT
	if mT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
K:
	mU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mU {
		goto al
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mV
	if mV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
al:
	ed = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if ed == 0 {
		goto L
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mW {
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mX
	if mX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
L:
	ee = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if ee == 0 {
		goto M
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mY {
		goto M
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = mZ
	if mZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
M:
	ef = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if ef == 0 {
		goto N
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < m0 {
		goto N
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = m1
	if m1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
N:
	eg = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if eg == 0 {
		dm = c9
		dn = aF
		goto l
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < m2 {
		dm = c9
		dn = aF
		goto l
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = m3
	if m3 != 0 {
		dm = c9
		dn = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
	dm = c9
	dn = aF
	goto l
a:
	mv = m.G1
	Fn9297(m, mv+64080, G, mv+3054)
	a = m.M
	c9 = 0
	aF = D
	da = E
	ec = F
	db = H
	dc = I
	dd = J
	de = K
	df = L
	dg = N
	dh = O
	di = P
	dj = Q
	dk = R
	dl = S
	goto ak
m:
	ab = 0
	D = b
	E = ea
	F = k
	G = eb
	H = ab
	I = ab
	J = ab
	K = ab
	L = ab
	N = ab
	O = ab
	P = ab
	Q = ab
	R = ab
	S = ab
	goto a
am:
	if f2 == 0 {
		goto bO
	}
	h = k
d:
	g0 = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[159])))
	eq = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[160])))
	ov = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, ou, eq, ov)
	a = m.M
	if cl == 0 {
		goto bP
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < g1 {
		au = cl
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = g1 + 1
	au = cl
an:
	oz = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[161])))
	oA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if g5 == 0 {
		goto bQ
	}
	oB = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, au, g4)
	a = m.M
	br = oB
bR:
	if br != 0 {
		goto bS
	}
	e9 = au
	fa = h
	fb = 297
	fc = 0
ao:
	C = 0
	lX = e9
	lY = C
	lZ = C
	l4 = fa
	l5 = fb
	l6 = fc
	l7 = C
	l8 = C
	l9 = C
	ma = C
	mb = C
	mc = C
	md = C
	me = C
	mf = C
	mg = C
	mh = C
	mi = C
bT:
	bI = 0
	aJ = lX
	bJ = lY
	bK = lZ
	bL = l4
	bM = l5
	bN = l6
	bO = l7
	bP = l8
	bQ = l9
	bR = ma
	bS = mb
	bT = mc
	bU = md
	bV = me
	bW = mf
	bX = mg
	bY = mh
	bZ = mi
e:
	mj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mj {
		goto ap
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mk
	if mk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ap:
	fd = bI
	fe = bO
	ff = bJ
	fg = bK
	fh = bL
	fi = bM
	fj = bN
	fk = bP
	fl = bQ
	fm = bR
	fn = bS
	fo = bT
	fp = bU
	fq = bV
	fr = bW
	fs = bX
	ft = bY
	fu = bZ
bU:
	fv = 0
	if fd == fv {
		cz = fe
		cA = fv
		cB = ff
		cC = fg
		cD = fh
		cE = fi
		cF = fj
		cG = fk
		cH = fl
		cI = fm
		cJ = fn
		cK = fo
		cL = fp
		cM = fq
		cN = fr
		cO = fs
		cP = ft
		cQ = fu
		goto O
	}
	aP = fd
	aQ = fe
	aR = fv
	aS = ff
	aT = fg
	aU = fh
	aV = fi
	aW = fj
	aX = fk
	aY = fl
	aZ = fm
	a0 = fn
	a1 = fo
	a2 = fp
	a3 = fq
	a4 = fr
	a5 = fs
	a6 = ft
	a7 = fu
n:
	ml = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ml {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mm
	if mm != 0 {
		cz = aQ
		cA = aR
		cB = aS
		cC = aT
		cD = aU
		cE = aV
		cF = aW
		cG = aX
		cH = aY
		cI = aZ
		cJ = a0
		cK = a1
		cL = a2
		cM = a3
		cN = a4
		cO = a5
		cP = a6
		cQ = a7
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	cz = aQ
	cA = aR
	cB = aS
	cC = aT
	cD = aU
	cE = aV
	cF = aW
	cG = aX
	cH = aY
	cI = aZ
	cJ = a0
	cK = a1
	cL = a2
	cM = a3
	cN = a4
	cO = a5
	cP = a6
	cQ = a7
O:
	if cz == 0 {
		cR = b
		cS = cA
		cT = cB
		cU = cC
		cV = cD
		cW = cE
		cX = cF
		cY = cG
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = cM
		c5 = cN
		c6 = cO
		c7 = cP
		c8 = cQ
		goto P
	}
	dS = cz
	dT = cA
	dU = cB
	dV = cC
	dW = cD
	dX = cE
	dY = cF
	dZ = cG
	d0 = cH
	d1 = cI
	d2 = cJ
	d3 = cK
	d4 = cL
	d5 = cM
	d6 = cN
	d7 = cO
	d8 = cP
	d9 = cQ
bV:
	mn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mn {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mo
	if mo != 0 {
		cR = b
		cS = dT
		cT = dU
		cU = dV
		cV = dW
		cW = dX
		cX = dY
		cY = dZ
		cZ = d0
		c0 = d1
		c1 = d2
		c2 = d3
		c3 = d4
		c4 = d5
		c5 = d6
		c6 = d7
		c7 = d8
		c8 = d9
		goto P
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	cR = b
	cS = dT
	cT = dU
	cU = dV
	cV = dW
	cW = dX
	cX = dY
	cY = dZ
	cZ = d0
	c0 = d1
	c1 = d2
	c2 = d3
	c3 = d4
	c4 = d5
	c5 = d6
	c6 = d7
	c7 = d8
	c8 = d9
P:
	if cT == 0 {
		a8 = cR
		a9 = cS
		ba = cU
		bb = cV
		bc = cW
		bd = cX
		be = cY
		bf = cZ
		bg = c0
		bh = c1
		bi = c2
		bj = c3
		bk = c4
		bl = c5
		bm = c6
		bn = c7
		bo = c8
		goto Q
	}
	b0 = cR
	b1 = cS
	b2 = cT
	b3 = cU
	b4 = cV
	b5 = cW
	b6 = cX
	b7 = cY
	b8 = cZ
	b9 = c0
	ca = c1
	cb = c2
	cc = c3
	cd = c4
	ce = c5
	cf = c6
	cg = c7
	ch = c8
R:
	mp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mp {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mq
	if mq != 0 {
		a8 = b0
		a9 = b1
		ba = b3
		bb = b4
		bc = b5
		bd = b6
		be = b7
		bf = b8
		bg = b9
		bh = ca
		bi = cb
		bj = cc
		bk = cd
		bl = ce
		bm = cf
		bn = cg
		bo = ch
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	a8 = b0
	a9 = b1
	ba = b3
	bb = b4
	bc = b5
	bd = b6
	be = b7
	bf = b8
	bg = b9
	bh = ca
	bi = cb
	bj = cc
	bk = cd
	bl = ce
	bm = cf
	bn = cg
	bo = ch
Q:
	if bo == 0 {
		goto S
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mr {
		goto S
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ms
	if ms != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
S:
	if ba == 0 {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mt {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mu
	if mu != 0 {
		D = a8
		E = a9
		F = bb
		G = bc
		H = bd
		I = be
		J = bf
		K = bg
		L = bh
		N = bi
		O = bj
		P = bk
		Q = bl
		R = bm
		S = bn
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	D = a8
	E = a9
	F = bb
	G = bc
	H = bd
	I = be
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	P = bk
	Q = bl
	R = bm
	S = bn
	goto a
bW:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto am
	}
	ea = f0
	eb = 292
	goto m
T:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fS + 1
bX:
	nv = m.G26
	if k == nv {
		goto aq
	}
	nw = m.G14
	if k == nw {
		goto aq
	}
	nx = m.G5
	if k != nx {
		goto bW
	}
aq:
	ny = m.G26
	f2 = base.B2i32(k == ny)
	goto am
ai:
	if l2 != 1 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	fN = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < fN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = fN + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en
	no = m.G14
	dq = *(*int32)(unsafe.Add(a, uint32(no)))
	if dq < 1073741824 {
		goto bZ
	}
	np = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = np
ar:
	nr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nr
	ns = m.G5
	fP = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < fP {
		goto b0
	}
	nt = m.G5
	*(*int32)(unsafe.Add(a, uint32(nt))) = fP + 1
b0:
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	fR = m.G14
	bp = fR
	al = fR
	k = fQ
	goto T
v:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dp == 0 {
		goto k
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fL {
		goto k
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = fM
	if fM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto k
aj:
	nc = m.G1
	nd = Fn9448(m, l3, l1+l2<<2, b+112, b+64, l2, ei, nc+64085)
	a = m.M
	if nd < 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fC != 0 {
		ek = fC
		goto b1
	}
	ne = m.G14
	fD = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fD {
		goto b2
	}
	nf = m.G14
	*(*int32)(unsafe.Add(a, uint32(nf))) = fD + 1
b2:
	fE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fE
	ek = fE
b1:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fF != 0 {
		el = fF
		goto b3
	}
	ng = m.G14
	fG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < fG {
		goto b4
	}
	nh = m.G14
	*(*int32)(unsafe.Add(a, uint32(nh))) = fG + 1
b4:
	fH = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fH
	el = fH
b3:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fI != 0 {
		em = fI
		goto b5
	}
	ni = m.G5
	fJ = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < fJ {
		goto b6
	}
	nj = m.G5
	*(*int32)(unsafe.Add(a, uint32(nj))) = fJ + 1
b6:
	fK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fK
	em = fK
b5:
	if l2 != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if nk != 0 {
		bp = ek
		al = el
		k = em
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + 64085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do + 107899
	nl = m.G16
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_Format(m, nm, do+107279, b+32)
	a = m.M
	goto v
bM:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fB + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	goto aj
bZ:
	fO = m.G14
	*(*int32)(unsafe.Add(a, uint32(fO))) = dq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	if dq == 1073741823 {
		goto ar
	}
	nq = m.G14
	*(*int32)(unsafe.Add(a, uint32(nq))) = dq + 2
	goto ar
as:
	ea = 0
	eb = 293
	goto m
at:
	e9 = lV
	fa = k
	fb = lW
	fc = 0
	goto ao
U:
	x = 0
	aP = e7
	aQ = x
	aR = x
	aS = x
	aT = x
	aU = k
	aV = e8
	aW = x
	aX = x
	aY = x
	aZ = x
	a0 = x
	a1 = x
	a2 = x
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	a7 = x
	goto n
au:
	ea = 0
	eb = 294
	goto m
V:
	lV = e6
	lW = 294
	goto at
av:
	lU = 0
	bI = lD
	aJ = lE
	bJ = lU
	bK = lF
	bL = lG
	bM = lH
	bN = lI
	bO = lU
	bP = lJ
	bQ = lK
	bR = lL
	bS = lM
	bT = lN
	bU = lO
	bV = lP
	bW = lQ
	bX = lR
	bY = lS
	bZ = lT
	goto e
aw:
	lD = ln
	lE = lo
	lF = lp
	lG = lq
	lH = lr
	lI = ls
	lJ = lt
	lK = lu
	lL = lv
	lM = lw
	lN = lx
	lO = ly
	lP = lz
	lQ = lA
	lR = lB
	lS = lC
	lT = 0
	goto av
ax:
	lm = 0
	ln = k8
	lo = k9
	lp = lm
	lq = la
	lr = lb
	ls = lc
	lt = ld
	lu = le
	lv = lf
	lw = lg
	lx = lh
	ly = li
	lz = lj
	lA = lk
	lB = ll
	lC = lm
	goto aw
ay:
	ak = 0
	k8 = k7
	k9 = aK
	la = k
	lb = gD
	lc = ak
	ld = ak
	le = ak
	lf = ak
	lg = ak
	lh = ak
	li = ak
	lj = ak
	lk = ak
	ll = ak
	goto ax
az:
	ea = 0
	eb = 296
	goto m
aA:
	bH = 0
	dS = kV
	dT = bH
	dU = bH
	dV = bH
	dW = kW
	dX = kX
	dY = kY
	dZ = kZ
	d0 = k0
	d1 = k1
	d2 = k2
	d3 = k3
	d4 = k4
	d5 = k5
	d6 = k6
	d7 = bH
	d8 = bH
	d9 = bH
	goto bV
aB:
	aO = 0
	kV = kQ
	kW = kR
	kX = kS
	kY = kT
	kZ = kU
	k0 = aO
	k1 = aO
	k2 = aO
	k3 = aO
	k4 = aO
	k5 = aO
	k6 = aO
	goto aA
aC:
	kQ = kM
	kR = kN
	kS = kO
	kT = kP
	kU = 0
	goto aB
bO:
	f3 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[159])))
	eo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[162])))
	nD = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	ci = m.Env.X_PyDict_GetItem_KnownHash(m, nC, eo, nD)
	a = m.M
	if ci == 0 {
		goto b8
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < f4 {
		am = ci
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = f4 + 1
	am = ci
aD:
	nH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[163])))
	nI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if f8 == 0 {
		goto b9
	}
	nJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, am, f7)
	a = m.M
	an = nJ
ca:
	if an != 0 {
		goto cb
	}
	lV = am
	lW = 293
	goto at
b8:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cc
	}
	nE = m.G20
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_GivenExceptionMatches(m, f5, nF)
	a = m.M
	if nG == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	f6 = Fn9304(m, eo)
	a = m.M
	if f6 == 0 {
		goto as
	}
	am = f6
	goto aD
b9:
	nK = m.Env.PyObject_GetAttr(m, am, f7)
	a = m.M
	an = nK
	goto ca
cb:
	f9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < f9 {
		goto aE
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ga
	if ga != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aE:
	nL = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[164])))
	nM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gc == 0 {
		goto cd
	}
	nN = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, an, gb)
	a = m.M
	Z = nN
ce:
	if Z != 0 {
		goto cf
	}
	e7 = an
	e8 = 293
	goto U
cd:
	nO = m.Env.PyObject_GetAttr(m, an, gb)
	a = m.M
	Z = nO
	goto ce
cf:
	gd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gd {
		goto aF
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ge
	if ge != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	nP = m.G26
	if Z == nP {
		goto aG
	}
	nQ = m.G14
	if Z == nQ {
		goto aG
	}
	nR = m.G5
	if Z != nR {
		goto cg
	}
aG:
	nS = m.G26
	gh = base.B2i32(Z == nS)
ch:
	gi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gi {
		goto aH
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gj
	if gj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	gk = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[159])))
	dv = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[162])))
	nU = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dv, nU)
	a = m.M
	if gh == 0 {
		goto ci
	}
	if ac == 0 {
		goto cj
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gl {
		ao = ac
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl + 1
	ao = ac
aI:
	nY = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[163])))
	nZ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if gq == 0 {
		goto ck
	}
	n0 = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, ao, gp)
	a = m.M
	ap = n0
cl:
	if ap == 0 {
		e6 = ao
		goto V
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gr {
		goto aJ
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gs
	if gs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aJ:
	n2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[165])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if gu == 0 {
		goto cm
	}
	n4 = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, ap, gt)
	a = m.M
	aK = n4
cn:
	if aK != 0 {
		goto co
	}
	e7 = ap
	e8 = 294
	goto U
cg:
	gf = 0
	gg = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if gf <= gg {
		gh = gg
		goto ch
	}
	e9 = Z
	fa = k
	fb = 293
	fc = gf
	goto ao
aK:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = gZ
	goto d
ci:
	if ac == 0 {
		goto cp
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gM {
		as = ac
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM + 1
	as = ac
aL:
	om = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[163])))
	on = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gQ == 0 {
		goto cq
	}
	oo = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, gP)
	a = m.M
	at = oo
cr:
	if at != 0 {
		goto cs
	}
	kM = as
	kN = k
	kO = 296
	kP = 0
	goto aC
cj:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto ct
	}
	nV = m.G20
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, gm, nW)
	a = m.M
	if nX == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	gn = Fn9304(m, dv)
	a = m.M
	if gn == 0 {
		goto au
	}
	ao = gn
	goto aI
ck:
	n1 = m.Env.PyObject_GetAttr(m, ao, gp)
	a = m.M
	ap = n1
	goto cl
cm:
	n5 = m.Env.PyObject_GetAttr(m, ap, gt)
	a = m.M
	aK = n5
	goto cn
co:
	gv = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gv {
		goto aM
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gw
	if gw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	gx = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[159])))
	ep = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[162])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, n6, ep, n7)
	a = m.M
	if cj == 0 {
		goto cu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gy {
		aq = cj
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gy + 1
	aq = cj
aN:
	ob = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[163])))
	oc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if gC == 0 {
		goto cv
	}
	od = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, aq, gB)
	a = m.M
	ar = od
cw:
	gD = 294
	if ar == 0 {
		k7 = aq
		goto ay
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gE {
		goto aO
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gF
	if gF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aO:
	of = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[164])))
	og = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gH == 0 {
		goto cx
	}
	oh = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ar, gG)
	a = m.M
	dw = oh
cy:
	if dw != 0 {
		goto cz
	}
	z = 0
	lX = aK
	lY = z
	lZ = z
	l4 = k
	l5 = gD
	l6 = z
	l7 = ar
	l8 = z
	l9 = z
	ma = z
	mb = z
	mc = z
	md = z
	me = z
	mf = z
	mg = z
	mh = z
	mi = z
	goto bT
cu:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cA
	}
	n8 = m.G20
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gz, n9)
	a = m.M
	if oa == 0 {
		e6 = aK
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	gA = Fn9304(m, ep)
	a = m.M
	if gA == 0 {
		e6 = aK
		goto V
	}
	aq = gA
	goto aN
cv:
	oe = m.Env.PyObject_GetAttr(m, aq, gB)
	a = m.M
	ar = oe
	goto cw
cx:
	oi = m.Env.PyObject_GetAttr(m, ar, gG)
	a = m.M
	dw = oi
	goto cy
cz:
	gI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gI {
		goto aP
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gJ
	if gJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	bq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bq == 0 {
		k7 = dw
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = dw
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = aK
	gK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gK {
		h = bq
		goto d
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gL
	if gL == 0 {
		gZ = bq
		goto aK
	}
	h = bq
	goto d
cp:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto cB
	}
	oj = m.G20
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, gN, ok)
	a = m.M
	if ol == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	gO = Fn9304(m, dv)
	a = m.M
	if gO == 0 {
		goto az
	}
	as = gO
	goto aL
cq:
	op = m.Env.PyObject_GetAttr(m, as, gP)
	a = m.M
	at = op
	goto cr
cs:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto aQ
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aQ:
	oq = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[165])))
	or = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gU == 0 {
		goto cC
	}
	os = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, at, gT)
	a = m.M
	ck = os
cD:
	if ck != 0 {
		goto cE
	}
	e7 = at
	e8 = 296
	goto U
cC:
	ot = m.Env.PyObject_GetAttr(m, at, gT)
	a = m.M
	ck = ot
	goto cD
cE:
	gV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gV {
		goto aR
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gW
	if gW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gX {
		h = ck
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gY
	if gY != 0 {
		h = ck
		goto d
	}
	gZ = ck
	goto aK
W:
	Y = 0
	D = b
	E = Y
	F = h
	G = 297
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = Y
	R = Y
	S = Y
	goto a
bP:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cF
	}
	ow = m.G20
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, g2, ox)
	a = m.M
	if oy == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	g3 = Fn9304(m, eq)
	a = m.M
	if g3 == 0 {
		goto W
	}
	au = g3
	goto an
bQ:
	oC = m.Env.PyObject_GetAttr(m, au, g4)
	a = m.M
	br = oC
	goto bR
bS:
	g6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < g6 {
		goto aS
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g7
	if g7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	g8 = b + 116
	g9 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[166])))
	er = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[167])))
	if er != oD {
		goto cG
	}
	ha = 24
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(dx+ha)))
	if hb == 0 {
		goto aT
	}
	oG = m.T0[hb].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, g8, -2147483646, 0)
	a = m.M
	aL = oG
cI:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aU
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aU:
	if aL == 0 {
		goto W
	}
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[168])))
	g = m.Env.PyUnicode_Join(m, oJ, aL)
	a = m.M
	if g != 0 {
		goto cJ
	}
	kM = aL
	kN = h
	kO = 297
	kP = 0
	goto aC
aT:
	oH = m.Env.PyObject_VectorcallDict(m, dx, g8, int32(-2147483646), int32(0))
	a = m.M
	aL = oH
	goto cI
cG:
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(er)+85)))
	if oE&8 == 0 {
		goto aT
	}
	oF = *(*int32)(unsafe.Add(a, uint32(er)+28))
	ha = oF
	goto cH
cJ:
	he = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < he {
		goto aV
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hf
	if hf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	hg = m.Env.PyObject_Size(m, h)
	a = m.M
	if hg == -1 {
		aa = 0
		D = b
		E = aa
		F = h
		G = 298
		H = g
		I = aa
		J = aa
		K = aa
		L = aa
		N = aa
		O = aa
		P = aa
		Q = aa
		R = aa
		S = aa
		goto a
	}
	if hg < 2 {
		goto cK
	}
	oK = m.G5
	if g != oK {
		ad = g
		goto cL
	}
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[169])))
	ad = oM
cL:
	hh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hh + 1
cM:
	hi = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	oP = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hj = 2
	hk = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dy = Fn9496(m, b+132, 3, oP+hj, hk<<25>>31+int32(uint32(hk)>>(uint(hj)%32))&7)
	a = m.M
	if dy != 0 {
		goto cN
	}
	kQ = ad
	kR = h
	kS = 298
	kT = g
	kU = 0
	goto aB
f:
	oQ = m.G5
	if g != oQ {
		ae = g
		goto cO
	}
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[169])))
	ae = oS
cO:
	ho = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ho {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ho + 1
cP:
	hp = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oU
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae
	hq = 3
	oV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	i = Fn9496(m, b+132, hq, oV+hq, hr<<25>>31+int32(uint32(hr)>>2)&7)
	a = m.M
	if i != 0 {
		goto cQ
	}
	W = 0
	b0 = b
	b1 = W
	b2 = ae
	b3 = W
	b4 = h
	b5 = 299
	b6 = g
	b7 = f
	b8 = W
	b9 = W
	ca = W
	cb = W
	cc = W
	cd = W
	ce = W
	cf = W
	cg = W
	ch = W
	goto R
cK:
	hn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hn {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hn + 1
	f = g
	goto f
cN:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		f = dy
		goto f
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		f = dy
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = dy
	goto f
cQ:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto aW
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	oW = m.G5
	oX = m.G14
	oY = m.G26
	hu = base.B2i32(al == oY) | (base.B2i32(al == oX) | base.B2i32(al == oW))
	if hu != 1 {
		goto cR
	}
	oZ = m.G26
	hx = base.B2i32(al == oZ)
cS:
	if hx == 0 {
		goto cT
	}
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[173])))
	bs = m.Env.PyUnicode_Concat(m, i, o1)
	a = m.M
	if bs != 0 {
		goto cU
	}
	hy = 0
	hz = 301
cV:
	aG = 0
	D = b
	E = hy
	F = h
	G = hz
	H = g
	I = f
	J = i
	K = aG
	L = aG
	N = aG
	O = aG
	P = aG
	Q = aG
	R = aG
	S = aG
	goto a
X:
	dA = 0
	d = m.Env.PyList_New(m, dA)
	a = m.M
	if d != 0 {
		goto cW
	}
	dB = 0
	D = b
	E = dA
	F = h
	G = 311
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = dB
	Q = dB
	R = dB
	S = dB
	goto a
cT:
	pe = m.G5
	if g != pe {
		ag = g
		goto cX
	}
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[169])))
	ag = pg
cX:
	hK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hK {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = hK + 1
cY:
	eu = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	hL = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	hM = 5
	pk = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	pl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	aw = Fn9496(m, b+112, hM, pk+pl+hM, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hL<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hL)>>(uint(hQ)%32))&hR))
	a = m.M
	if aw != 0 {
		goto cZ
	}
	T = 0
	aP = ag
	aQ = T
	aR = T
	aS = T
	aT = T
	aU = h
	aV = 306
	aW = g
	aX = f
	aY = i
	aZ = T
	a0 = T
	a1 = T
	a2 = T
	a3 = T
	a4 = T
	a5 = T
	a6 = T
	a7 = T
	goto n
cU:
	o2 = m.G5
	if f != o2 {
		aH = f
		goto c0
	}
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[169])))
	aH = o4
c0:
	hA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hA {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = hA + 1
c1:
	dz = m.Env.PyUnicode_Concat(m, bs, aH)
	a = m.M
	if dz != 0 {
		goto c2
	}
	X = 0
	aP = aH
	aQ = X
	aR = X
	aS = X
	aT = X
	aU = h
	aV = 302
	aW = g
	aX = f
	aY = i
	aZ = bs
	a0 = X
	a1 = X
	a2 = X
	a3 = X
	a4 = X
	a5 = X
	a6 = X
	a7 = X
	goto n
cR:
	hv = 0
	hw = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if hv <= hw {
		hx = hw
		goto cS
	}
	hy = hv
	hz = 300
	goto cV
c2:
	hB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hB {
		goto aX
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hC
	if hC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	o5 = m.G5
	if f != o5 {
		af = f
		goto c3
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[169])))
	af = o7
c3:
	hD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hD {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hD + 1
c4:
	hE = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	pa = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = 7
	hG = *(*int32)(unsafe.Add(a, uint32(af)+16))
	es = Fn9496(m, b+132, 3, pa+hF, hG<<25>>31+int32(uint32(hG)>>2)&hF)
	a = m.M
	if es == 0 {
		av = 0
		b0 = b
		b1 = av
		b2 = af
		b3 = av
		b4 = h
		b5 = 303
		b6 = g
		b7 = f
		b8 = i
		b9 = bs
		ca = dz
		cb = av
		cc = av
		cd = av
		ce = av
		cf = av
		cg = av
		ch = av
		goto R
	}
	hH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hH {
		goto aY
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hI
	if hI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	pb = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[178])))
	hJ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hJ {
		o = bs
		p = dz
		l = es
		n = et
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hJ + 1
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[178])))
	o = bs
	p = dz
	l = es
	n = pd
	goto X
cZ:
	hS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hS {
		goto aZ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hT
	if hT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aZ:
	pm = m.G5
	if f != pm {
		aI = f
		goto c5
	}
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[169])))
	aI = po
c5:
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU + 1
c6:
	aM = m.Env.PyUnicode_Concat(m, aw, aI)
	a = m.M
	if aM == 0 {
		ah = 0
		b0 = b
		b1 = ah
		b2 = aI
		b3 = ah
		b4 = h
		b5 = 307
		b6 = g
		b7 = f
		b8 = i
		b9 = aw
		ca = ah
		cb = ah
		cc = ah
		cd = ah
		ce = ah
		cf = ah
		cg = ah
		ch = ah
		goto R
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hV {
		goto a0
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hW
	if hW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a0:
	hX = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	hY = 0
	pr = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	bt = Fn9496(m, b+132, 3, pr+5, hZ<<25>>31+int32(uint32(hZ)>>2)&7)
	a = m.M
	if bt == 0 {
		bu = 0
		D = b
		E = hY
		F = h
		G = 308
		H = g
		I = f
		J = i
		K = aw
		L = aM
		N = bu
		O = bu
		P = bu
		Q = bu
		R = bu
		S = bu
		goto a
	}
	h0 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = pt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	h1 = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	pu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	pv = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	h3 = 25
	h4 = 31
	h5 = 2
	h6 = 7
	h7 = Fn9496(m, b+96, 4, pu+pv+5, h2<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h2)>>(uint(h5)%32))&h6|(h1<<(uint(h3)%32)>>(uint(h4)%32)+int32(uint32(h1)>>(uint(h5)%32))&h6))
	a = m.M
	if h7 != 0 {
		o = aw
		p = aM
		l = bt
		n = h7
		goto X
	}
	cm = 0
	D = b
	E = hY
	F = h
	G = 309
	H = g
	I = f
	J = i
	K = aw
	L = aM
	N = bt
	O = cm
	P = cm
	Q = cm
	R = cm
	S = cm
	goto a
cW:
	h8 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[159])))
	ev = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[160])))
	px = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, pw, ev, px)
	a = m.M
	if cn == 0 {
		goto c7
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h9 {
		ax = cn
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h9 + 1
	ax = cn
a1:
	pB = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[181])))
	pC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	id = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if id == 0 {
		goto c8
	}
	pD = m.T0[id].(func(*base.Module, int32, int32) int32)(m, ax, ic)
	a = m.M
	ay = pD
c9:
	if ay != 0 {
		goto da
	}
	kV = ax
	kW = h
	kX = 312
	kY = g
	kZ = f
	k0 = i
	k1 = o
	k2 = p
	k3 = l
	k4 = n
	k5 = d
	k6 = 0
	goto aA
Y:
	e5 = 0
	D = b
	E = e4
	F = h
	G = 312
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = e5
	R = e5
	S = e5
	goto a
c7:
	ia = m.Env.PyErr_Occurred(m)
	a = m.M
	if ia == 0 {
		goto db
	}
	py = m.G20
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, ia, pz)
	a = m.M
	if pA == 0 {
		e4 = dA
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	ib = Fn9304(m, ev)
	a = m.M
	if ib == 0 {
		e4 = dA
		goto Y
	}
	ax = ib
	goto a1
c8:
	pE = m.Env.PyObject_GetAttr(m, ax, ic)
	a = m.M
	ay = pE
	goto c9
da:
	ie = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ie {
		goto a2
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ig
	if ig != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a2:
	pF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	pG = m.G32
	if pF == pG {
		goto dc
	}
	il = -2147483646
	im = b + 84
	bv = 0
	co = ay
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bv
	j = Fn9290(m, co, im, il)
	a = m.M
	if bv == 0 {
		goto Z
	}
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto Z
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
Z:
	ip = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ip {
		goto a3
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iq
	if iq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	ey = 0
	if j == ey {
		e4 = ey
		goto Y
	}
	ir = m.Env.PyObject_Size(m, j)
	a = m.M
	if ir != -1 {
		goto de
	}
	is = 0
	D = b
	E = ey
	F = h
	G = 313
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = is
	S = is
	goto a
dc:
	ew = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < ih {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = ih + 1
df:
	ii = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ii {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = ii + 1
dg:
	ij = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ij {
		goto a4
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ik
	if ik != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	il = 3
	im = b + 80
	bv = ex
	co = ew
	goto dd
de:
	pH = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[182])))
	it = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < it {
		dC = ez
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = it + 1
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[182])))
	dC = pJ
dh:
	iu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pK = m.G11
	if iu == pK {
		goto di
	}
	pL = m.G13
	if iu != pL {
		goto dj
	}
di:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		u = j
		eA = iv
		dE = iv
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iw + 1
	ix = 0
	u = j
	eA = ix
	dE = ix
a5:
	eB = ir + -1
	pN = m.G5
	pO = m.G14
	iz = m.G26
	iA = base.B2i32(bp == iz)
	iB = 0
	q = dC
	r = eA
	s = iB
	t = iB
	c = q
	A = r
	v = s
	w = t
c:
	if dE != 0 {
		goto dk
	}
	pP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pQ = m.G11
	iC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if pP != pQ {
		goto dl
	}
	if iC <= A {
		goto o
	}
	pR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(pR+A<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if iD < 1073741824 {
		iF = iD
		eE = eC
		goto a6
	}
	eF = eC
a7:
	e = eF
	az = A + 1
dm:
	if w == 0 {
		goto aa
	}
	iT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iT {
		goto aa
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iU
	if iU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iV + 1
dn:
	if v == 0 {
		goto ab
	}
	iW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iW {
		goto ab
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iX
	if iX != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ab:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p3 = m.G27
	p4 = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[183])))
	if iY != p3 {
		goto do
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eG&1 == 0 {
		goto dp
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iZ {
		y = bx
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iZ + 1
	y = bx
a8:
	i8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i8 {
		goto a9
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i9
	if i9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a9:
	qe = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[175])))
	if e == ja {
		goto ba
	}
	qf = m.G5
	if e == qf {
		goto p
	}
	qg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qh = m.G33
	if qg != qh {
		goto dq
	}
	qi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qi != 1 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eI = cq & 32
	jb = int32(uint32(cq)>>2) & 7
	if jb == 1 {
		goto dr
	}
	if jb != 2 {
		goto ds
	}
	if eI == 0 {
		goto dt
	}
	if cq&64 != 0 {
		goto du
	}
	jc = 28
dv:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(e+jc))))
	cr = qj
q:
	if cr != 42 {
		goto p
	}
ba:
	eJ = 316
	bz = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bz == 0 {
		cy = eJ
		goto g
	}
	ji = 0
	jj = Fn9497(m, c, bz)
	a = m.M
	if jj < ji {
		dO = ji
		dP = eJ
		dQ = bz
		goto r
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jk {
		goto bb
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jl
	if jl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bb:
	if jj == 0 {
		goto dw
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	if eK < 1073741824 {
		eM = p
		jm = eK
		goto bc
	}
	aA = p
	dG = eK
bd:
	jo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jo <= dH {
		goto be
	}
	if dH <= jo>>1 {
		goto be
	}
	if 1073741823 < dG {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dG + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dH + 1
	qs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+dH<<2))) = aA
dy:
	jp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jp {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jq
	if jq != 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ac:
	q = y
	r = az
	s = c
	t = e
	c = q
	A = r
	v = s
	w = t
	goto c
dj:
	dD = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if dD == 0 {
		bw = 0
		fd = dC
		fe = bw
		ff = bw
		fg = bw
		fh = h
		fi = 314
		fj = g
		fk = f
		fl = i
		fm = o
		fn = p
		fo = l
		fp = n
		fq = d
		fr = j
		fs = bw
		ft = bw
		fu = bw
		goto bU
	}
	pM = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pM)+112))
	if iy != 0 {
		u = dD
		eA = -1
		dE = iy
		goto a5
	}
	k8 = dC
	k9 = dD
	la = h
	lb = 314
	lc = g
	ld = f
	le = i
	lf = o
	lg = p
	lh = l
	li = n
	lj = d
	lk = j
	ll = 0
	goto ax
b:
	ln = y
	lo = u
	lp = U
	lq = h
	lr = V
	ls = g
	lt = f
	lu = i
	lv = o
	lw = p
	lx = l
	ly = n
	lz = d
	lA = j
	lB = c
	lC = e
	goto aw
g:
	U = 0
	V = cy
	goto b
ad:
	kL = 0
	bI = y
	aJ = u
	bJ = e1
	bK = e2
	bL = h
	bM = e3
	bN = g
	bO = kL
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kL
	goto e
dz:
	U = 0
	V = 320
	goto b
bf:
	eH = 0
	bI = c
	aJ = u
	bJ = eH
	bK = i4
	bL = h
	bM = i5
	bN = g
	bO = eH
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = i6
	bY = i7
	bZ = eH
	goto e
o:
	iI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iI {
		goto bg
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iJ
	if iJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bg:
	iK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iK {
		goto bh
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iL
	if iL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bh:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[168])))
	cp = m.Env.PyUnicode_Join(m, pW, d)
	a = m.M
	if cp != 0 {
		goto dA
	}
	D = b
	E = 0
	F = h
	G = 330
	H = g
	I = f
	J = i
	K = o
	L = p
	N = l
	O = n
	P = d
	Q = j
	R = v
	S = w
	goto a
dk:
	iG = m.T0[dE].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if iG != 0 {
		e = iG
		az = A
		goto dm
	}
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto o
	}
	pS = m.G15
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = Fn9321(m, iH, pT)
	a = m.M
	if pU != 0 {
		goto dB
	}
	i4 = 0
	i5 = 314
	i6 = v
	i7 = w
	goto bf
a6:
	*(*int32)(unsafe.Add(a, uint32(eE))) = iF + 1
	eF = eE
	goto a7
dl:
	if iC <= A {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(u+16+A<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iE {
		eF = eD
		goto a7
	}
	iF = iE
	eE = eD
	goto a6
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
dA:
	pX = m.G5
	if cp != pX {
		ai = cp
		goto dC
	}
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[169])))
	ai = pZ
dC:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = iM + 1
dD:
	iN = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	p2 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iO = 7
	iP = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	iQ = Fn9496(m, b+132, 3, p2+iO, iP<<25>>31+int32(uint32(iP)>>2)&iO)
	a = m.M
	if iQ == 0 {
		dF = 0
		aP = ai
		aQ = dF
		aR = cp
		aS = dF
		aT = dF
		aU = h
		aV = 331
		aW = g
		aX = f
		aY = i
		aZ = o
		a0 = p
		a1 = l
		a2 = n
		a3 = d
		a4 = j
		a5 = v
		a6 = w
		a7 = dF
		goto n
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iR {
		goto bi
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iS
	if iS != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	c9 = iQ
	aF = b
	da = cp
	ec = h
	db = g
	dc = f
	dd = i
	de = o
	df = p
	dg = l
	dh = n
	di = d
	dj = j
	dk = v
	dl = w
	goto ak
h:
	if by != 0 {
		y = by
		goto a8
	}
	i4 = 0
	i5 = 314
	i6 = c
	i7 = e
	goto bf
dE:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i0 != 0 {
		goto dF
	}
	i3 = i2
dG:
	qd = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	by = qd
	goto h
do:
	qa = m.G25
	if iY != qa {
		goto dH
	}
	rz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	qb = m.Env.PyFloat_FromDouble(m, base.F64_add(rz, float64(1)))
	a = m.M
	by = qb
	goto h
dp:
	i0 = eG & 2
	i1 = int32(uint32(eG) >> 3)
	if i1 == 1 {
		goto dE
	}
	if i1 != 2 {
		goto dI
	}
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fx = m6<<30 | m7
	if i0 != 0 {
		goto dJ
	}
	fy = fx
dK:
	p5 = m.Env.PyLong_FromLongLong(m, fy+1)
	a = m.M
	by = p5
	goto h
dI:
	p6 = m.G27
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+48))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	p9 = m.T0[p8].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	by = p9
	goto h
dJ:
	fy = 0 - fx
	goto dK
dH:
	qc = m.Env.PyNumber_Add(m, c, bx)
	a = m.M
	by = qc
	goto h
dF:
	i3 = 0 - i2
	goto dG
bj:
	ry = m.Env.PyList_Append(m, d, l)
	a = m.M
	if ry != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	goto dz
i:
	kH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kH {
		goto bk
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kI
	if kI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bk:
	if cx == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kJ <= dR {
		goto bj
	}
	if dR <= kJ>>1 {
		goto bj
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dR + 1
	rx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rx+dR<<2))) = l
	goto ac
dM:
	rw = m.Env.PyUnicode_Equal(m, B, cw)
	a = m.M
	cx = base.B2i32(rw == 0)
	goto i
r:
	kG = 0
	bI = y
	aJ = u
	bJ = kG
	bK = dO
	bL = h
	bM = dP
	bN = g
	bO = dQ
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = kG
	goto e
p:
	if iA|(base.B2i32(bp == pO)|base.B2i32(bp == pN)) != 0 {
		jt = iA
		goto bl
	}
	jr = 0
	js = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if jr <= js {
		jt = js
		goto bl
	}
	U = jr
	V = 317
	goto b
dq:
	jg = 0
	qr = m.Env.PyObject_RichCompare(m, e, ja, int32(2))
	a = m.M
	jh = Fn9472(m, qr)
	a = m.M
	if jg <= jh {
		goto dN
	}
	U = jg
	V = 315
	goto b
ds:
	if eI == 0 {
		goto dO
	}
	if cq&64 != 0 {
		goto dP
	}
	je = 28
dQ:
	jf = e + je
dR:
	qq = *(*int32)(unsafe.Add(a, uint32(jf)))
	cr = qq
	goto q
dt:
	qn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(qn))))
	cr = qo
	goto q
dr:
	if eI == 0 {
		goto dS
	}
	if cq&64 != 0 {
		goto dT
	}
	jd = 28
dU:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(e+jd))))
	cr = qk
	goto q
du:
	jc = 20
	goto dv
dS:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+28))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql))))
	cr = qm
	goto q
dT:
	jd = 20
	goto dU
dO:
	qp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jf = qp
	goto dR
dP:
	je = 20
	goto dQ
dN:
	if jh == 0 {
		goto p
	}
	goto ba
bc:
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = jn
	aA = eM
	dG = jn
	goto bd
dw:
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eL {
		aA = o
		dG = eL
		goto bd
	}
	eM = o
	jm = eL
	goto bc
be:
	qt = m.Env.PyList_Append(m, d, aA)
	a = m.M
	if qt != -1 {
		goto dy
	}
	e1 = aA
	e2 = 0
	e3 = eJ
	goto ad
bl:
	if jt == 0 {
		goto bm
	}
	qu = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[186])))
	qv = m.G5
	if cs != qv {
		goto dV
	}
	qw = m.G5
	if e != qw {
		goto s
	}
ae:
	kl = 318
	bE = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bE == 0 {
		cy = kl
		goto g
	}
	eW = 0
	km = Fn9497(m, c, bE)
	a = m.M
	if km < eW {
		e1 = bE
		e2 = eW
		e3 = kl
		goto ad
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < kn {
		goto bn
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ko
	if ko != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bn:
	if km == 0 {
		goto dW
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q4 = m.G27
	q5 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[183])))
	if kp != q4 {
		goto dX
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eX&1 == 0 {
		goto dY
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kq {
		aD = bF
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = kq + 1
	aD = bF
bo:
	kx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+52))
	kz = *(*int32)(unsafe.Add(a, uint32(kx)+56))
	if kz == 0 {
		goto bp
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if kA == 0 {
		goto bp
	}
	rh = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, j, aD)
	a = m.M
	B = rh
bq:
	eY = 319
	if B == 0 {
		e1 = aD
		e2 = eW
		e3 = eY
		goto ad
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kB {
		goto br
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kC
	if kC != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
br:
	rl = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[186])))
	rm = m.G5
	if cw != rm {
		goto dZ
	}
	rn = m.G5
	if B != rn {
		goto t
	}
	cx = 0
	goto i
bm:
	qG = m.G26
	if e == qG {
		goto bs
	}
	qH = m.G14
	if e == qH {
		goto bs
	}
	qI = m.G5
	if e != qI {
		goto d0
	}
bs:
	qJ = m.G26
	jB = base.B2i32(e == qJ)
d1:
	if jB == 0 {
		goto u
	}
	if hu != 0 {
		jE = base.B2i32(al == iz)
		goto bt
	}
	jC = 0
	jD = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if jC <= jD {
		jE = jD
		goto bt
	}
	U = jC
	V = 325
	goto b
bu:
	if jy != 0 {
		goto ae
	}
	goto bm
s:
	ju = 317
	aB = m.Env.PyObject_RichCompare(m, e, cs, int32(2))
	a = m.M
	if aB == 0 {
		cy = ju
		goto g
	}
	qB = m.G26
	if aB == qB {
		goto bv
	}
	qC = m.G14
	if aB == qC {
		goto bv
	}
	qD = m.G5
	if aB != qD {
		goto d2
	}
bv:
	qE = m.G26
	eO = base.B2i32(aB == qE)
d3:
	jv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	jx = 0
	if eO < jx {
		U = jx
		V = ju
		goto b
	}
	jy = eO
	goto bu
dV:
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qx = m.G25
	if eN == qx {
		goto s
	}
	qy = m.G27
	if eN != qy {
		goto d4
	}
	if e == cs {
		goto ae
	}
	goto s
d4:
	qz = m.G33
	if eN != qz {
		goto s
	}
	if e == cs {
		goto ae
	}
	qA = m.Env.PyUnicode_Equal(m, e, cs)
	a = m.M
	jy = base.B2i32(qA != 0)
	goto bu
d2:
	qF = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	eO = qF
	goto d3
d0:
	jz = 0
	jA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jz <= jA {
		jB = jA
		goto d1
	}
	U = jz
	V = 324
	goto b
bx:
	U = 0
	V = 327
	goto b
af:
	lD = y
	lE = u
	lF = eT
	lG = h
	lH = eU
	lI = g
	lJ = f
	lK = i
	lL = o
	lM = p
	lN = l
	lO = n
	lP = d
	lQ = j
	lR = c
	lS = e
	lT = eV
	goto av
by:
	eT = kk
	eU = dL
	eV = 0
	goto af
u:
	kd = 328
	bD = m.Env.PyLong_FromSsize_t(m, eB)
	a = m.M
	if bD == 0 {
		cy = kd
		goto g
	}
	ke = 0
	kf = Fn9497(m, c, bD)
	a = m.M
	if kf < ke {
		eT = bD
		eU = kd
		eV = ke
		goto af
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kg {
		goto bz
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kh
	if kh != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bz:
	if kf == 0 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ki <= dM {
		goto bA
	}
	if dM <= ki>>1 {
		goto bA
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = kj + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dM + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q2+dM<<2))) = f
	goto ac
bt:
	if jE != 0 {
		goto ag
	}
	dI = 0
	jF = 325
	aN = Fn9488(m, e, dI, dI)
	a = m.M
	if aN == dI {
		U = dI
		V = jF
		goto b
	}
	qK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[187])))
	if aN != jG {
		goto d6
	}
	jJ = 0
d7:
	jK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jK {
		goto bB
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jL
	if jL != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bB:
	if jJ != 0 {
		goto ag
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qL = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[188])))
	if jM <= dJ {
		goto bC
	}
	if dJ <= jM>>1 {
		goto bC
	}
	jN = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jN {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jN + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dJ + 1
	qM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qM+dJ<<2))) = dK
ag:
	jO = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[159])))
	eP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[189])))
	qP = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qO, eP, qP)
	a = m.M
	if ct == 0 {
		goto d9
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jP {
		aC = ct
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = jP + 1
	aC = ct
bD:
	qT = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[190])))
	qU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qU)+72))
	if jT == 0 {
		goto ea
	}
	qV = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, aC, jS)
	a = m.M
	aj = qV
eb:
	dL = 327
	if aj != 0 {
		goto ec
	}
	eT = 0
	eU = dL
	eV = aC
	goto af
d6:
	jH = 0
	jI = m.Env.PyUnicode_Contains(m, jG, aN)
	a = m.M
	if jI < jH {
		dO = jH
		dP = jF
		dQ = aN
		goto r
	}
	jJ = base.B2i32(jI != 1)
	goto d7
bC:
	qN = m.Env.PyList_Append(m, d, dK)
	a = m.M
	if qN != -1 {
		goto ag
	}
	U = 0
	V = 326
	goto b
d9:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto ed
	}
	qQ = m.G20
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = m.Env.PyErr_GivenExceptionMatches(m, jQ, qR)
	a = m.M
	if qS == 0 {
		goto bx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ed:
	jR = Fn9304(m, eP)
	a = m.M
	if jR == 0 {
		goto bx
	}
	aC = jR
	goto bD
ea:
	qW = m.Env.PyObject_GetAttr(m, aC, jS)
	a = m.M
	aj = qW
	goto eb
ec:
	jU = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jU {
		goto bE
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jV
	if jV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bE:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[175])))
	cu = m.Env.PyUnicode_Concat(m, i, qY)
	a = m.M
	if cu == 0 {
		kk = aj
		goto by
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	q0 = m.G32
	if qZ == q0 {
		goto ee
	}
	bA = 0
	cv = aj
	j0 = b + 80 | 4
	j1 = -2147483645
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = Fn9290(m, cv, j0, j1)
	a = m.M
	if bA == 0 {
		goto ah
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j2 {
		goto ah
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j3
	if j3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ah:
	j4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < j4 {
		goto bF
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = j5
	if j5 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bF:
	j6 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < j6 {
		goto bG
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = j7
	if j7 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bG:
	if bB == 0 {
		cy = dL
		goto g
	}
	eS = 0
	bC = Fn9488(m, bB, eS, eS)
	a = m.M
	if bC != 0 {
		goto eg
	}
	j8 = 0
	bI = y
	aJ = u
	bJ = j8
	bK = j8
	bL = h
	bM = dL
	bN = g
	bO = bB
	bP = f
	bQ = i
	bR = o
	bS = p
	bT = l
	bU = n
	bV = d
	bW = j
	bX = c
	bY = e
	bZ = eS
	goto e
ee:
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jW {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jW + 1
eh:
	jX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jX {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jX + 1
ei:
	jY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jY {
		goto bH
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jZ
	if jZ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	bA = eR
	cv = eQ
	j0 = b + 80
	j1 = 4
	goto ef
eg:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto bI
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bI:
	q1 = m.Env.PyList_Extend(m, d, bC)
	a = m.M
	if q1 == -1 {
		kk = bC
		goto by
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kb {
		goto u
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kc
	if kc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto u
bA:
	q3 = m.Env.PyList_Append(m, d, f)
	a = m.M
	if q3 != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 329
	goto b
j:
	if bG != 0 {
		aD = bG
		goto bo
	}
	U = 0
	V = 319
	goto b
ej:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if kr != 0 {
		goto ek
	}
	kw = kv
el:
	rg = m.Env.PyLong_FromLong(m, kw+1)
	a = m.M
	bG = rg
	goto j
dW:
	kt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if kt <= dN {
		goto bJ
	}
	if dN <= kt>>1 {
		goto bJ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ku {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ku + 1
em:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dN + 1
	re = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(re+dN<<2))) = n
	goto ac
dX:
	rb = m.G25
	if kp != rb {
		goto en
	}
	rA = *(*float64)(unsafe.Add(a, uint32(c)+8))
	rc = m.Env.PyFloat_FromDouble(m, base.F64_add(rA, float64(1)))
	a = m.M
	bG = rc
	goto j
dY:
	kr = eX & 2
	ks = int32(uint32(eX) >> 3)
	if ks == 1 {
		goto ej
	}
	if ks != 2 {
		goto eo
	}
	m8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	m9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fz = m8<<30 | m9
	if kr != 0 {
		goto ep
	}
	fA = fz
eq:
	q6 = m.Env.PyLong_FromLongLong(m, fA+1)
	a = m.M
	bG = q6
	goto j
eo:
	q7 = m.G27
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+48))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.T0[q9].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	bG = ra
	goto j
ep:
	fA = 0 - fz
	goto eq
en:
	rd = m.Env.PyNumber_Add(m, c, bF)
	a = m.M
	bG = rd
	goto j
bJ:
	rf = m.Env.PyList_Append(m, d, n)
	a = m.M
	if rf != -1 {
		q = y
		r = az
		s = c
		t = e
		c = q
		A = r
		v = s
		w = t
		goto c
	}
	U = 0
	V = 322
	goto b
ek:
	kw = 0 - kv
	goto el
bp:
	if ky == 0 {
		goto er
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	if ri != 0 {
		rj = Fn9498(m, j, aD)
		a = m.M
		B = rj
		goto bq
	}
er:
	rk = Fn9499(m, j, aD)
	a = m.M
	B = rk
	goto bq
t:
	aE = m.Env.PyObject_RichCompare(m, B, cw, int32(3))
	a = m.M
	if aE != 0 {
		goto es
	}
	dO = 0
	dP = eY
	dQ = B
	goto r
dZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ro = m.G25
	if eZ == ro {
		goto t
	}
	rp = m.G27
	if eZ != rp {
		goto et
	}
	if B != cw {
		goto t
	}
	cx = 0
	goto i
et:
	rq = m.G33
	if eZ != rq {
		goto t
	}
	if B != cw {
		goto dM
	}
	cx = 0
	goto i
es:
	rr = m.G26
	if aE == rr {
		goto bK
	}
	rs = m.G14
	if aE == rs {
		goto bK
	}
	rt = m.G5
	if aE != rt {
		goto eu
	}
bK:
	ru = m.G26
	e0 = base.B2i32(aE == ru)
ev:
	kD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kD {
		goto bL
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kE
	if kE != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bL:
	kF = 0
	if kF <= e0 {
		cx = e0
		goto i
	}
	dO = kF
	dP = eY
	dQ = B
	goto r
eu:
	rv = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	e0 = rv
	goto ev
}
