//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p32"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G27
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G27
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn599(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, my, b, c, mz, mA, cI, eX, mB, mC, mD, cJ, mE, mF, mG, bH int32
	var bI, cK, eY, mH, mI, aj, eZ, e0, e1, aT, mJ, ak, e2, e3, e4, cL int32
	var e5, e6, e7, mK, mL, aB, mM, e8, e9, mN, bJ, mO, fa, fb, mP, mQ int32
	var fc, mR, fd, mS, mT, bK, cM, mU, mV, cN, fe, mW, ff, cO, fg, fh int32
	var fi, mX, mY, cP, fj, mZ, fk, cQ, fl, fm, cR, fn, fo, m0, m1, m2 int32
	var aU, m3, m4, cS, aV, fp, fq, cT, cU, cV, fr, fs, bL, aW, bM, m5 int32
	var m6, m7, cW, ft, fu, fv, al, m8, m9, na, nb, fw, fx, nc, fy, bN int32
	var fz, fA, cX, nd, ne, cY, fB, fC, nf, ng, nh, aC, fD, ni, fE, fF int32
	var fG, nj, nk, aX, bO, nl, fH, nm, fI, nn, no, cZ, c0, fJ, fK, np int32
	var bP, fL, fM, nq, nr, c1, fN, fO, ns, nt, nu, aD, fP, nv, fQ, fR int32
	var c2, nw, nx, aE, ny, fS, fT, fU, nz, nA, c3, fV, fW, nB, c4, nC int32
	var nD, Q, nE, nF, c5, c6, fX, fY, fZ, f0, f1, aY, f2, nG, nH, nI int32
	var nJ, f3, f4, f5, am, nK, nL, nM, nN, aF, f6, nO, f7, bQ, f8, f9 int32
	var ga, nP, nQ, c7, gb, gc, nR, nS, nT, aZ, nU, nV, c8, a0, gd, ge int32
	var c9, da, db, gf, gg, bR, a1, bS, nW, nX, nY, dc, gh, gi, gj, an int32
	var nZ, n0, n1, n2, gk, gl, n3, gm, bT, gn, gp, gq, gr, gs, n4, n5 int32
	var R, n6, n7, dd, de, gt, gu, gv, gw, gx, a2, gy, n8, n9, oa, ob int32
	var gz, gA, gB, a3, gC, gD, gE, oc, df, gF, od, a4, oe, of, dg, a5 int32
	var gG, gH, dh, di, dj, gI, gJ, bU, a6, bV, og, oh, oi, dk, gK, gL int32
	var gM, ao, oj, ok, ol, om, gN, gO, on, gP, bW, gQ, gR, gS, dl, gT int32
	var oo, S, op, oq, dm, dn, gU, gV, gW, gX, gY, a7, gZ, or, os, ot int32
	var ou, ov, g0, g1, g2, g3, g4, g5, do, g6, g7, g8, bX, dp, g9, ha int32
	var ow, ox, aG, oy, hb, hc, dq, oz, oA, dr, hd, he, oB, oC, oD, aH int32
	var oE, hf, hg, hh, oF, oG, ds, hi, hj, oH, oI, oJ, a8, oK, oL, dt int32
	var a9, hk, hl, du, dv, dw, hm, hn, bY, ba, bZ, oM, oN, oO, dx, ho int32
	var hp, hq, ap, oP, oQ, oR, oS, hr, hs, oT, ht, b0, hu, hv, hw, oU int32
	var oV, dy, hx, hy, oW, dz, oX, bb, hz, hA, oY, oZ, o0, hB, F, o1 int32
	var o2, dA, dB, hC, hD, hE, hF, hG, bc, hH, o3, o4, o5, o6, b1, hI int32
	var hJ, hK, hL, hM, hN, hO, b2, hP, hQ, hR, hS, o7, o8, o9, bd, pa int32
	var pb, dC, be, hT, hU, dD, dE, dF, hV, hW, b3, bf, b4, pc, pd, pe int32
	var dG, hX, hY, hZ, aq, pf, pg, ph, pi, h0, h1, pj, h2, b5, h3, h4 int32
	var h5, h6, h7, pk, pl, T, pm, pn, dH, dI, h8, h9, ia, ib, ic, bg int32
	var id, po, pp, pq, pr, ps, ie, ig, ih, bh, ii, ij, ik, pt, pu, pv int32
	var bi, pw, px, dJ, bj, il, im, dK, dL, dM, in, io, b6, bk, b7, py int32
	var pz, pA, dN, ip, iq, ir, dO, bl, pB, pC, pD, aI, pE, is, it, iu int32
	var pF, pG, pH, dP, iv, pI, pJ, U, pK, pL, dQ, dR, iw, ix, iy, iz int32
	var iA, bm, iB, pM, pN, pO, pP, iC, iD, iE, bn, iF, pQ, pR, dS, iG int32
	var iH, pS, pT, pU, ar, b8, iI, pV, pW, iJ, iK, b9, pX, iL, pY, iM int32
	var iN, pZ, p0, p1, p2, iO, iP, p3, p4, p5, iQ, iR, p6, iS, p7, p8 int32
	var p9, qa, g, aJ, iT, dT, iU, iV, qb, aK, as, qc, qd, iW, qe, dU int32
	var iX, dV, iY, dW, iZ, ca, dX, i0, qf, qg, qh, i1, i2, qi, i3, dY int32
	var qj, i4, qk, ql, x, dZ, i5, qm, qn, qo, qp, i6, i7, i8, i9, ja int32
	var d0, qq, qr, G, jb, qs, qt, d1, aL, jc, jd, d2, d3, je, jf, at int32
	var cb, cc, qu, qv, jg, qw, jh, ji, jj, aM, jk, qx, cd, qy, qz, qA int32
	var d4, qB, qC, jl, qD, jm, d5, qE, jn, qF, qG, z, d6, d7, d8, qH int32
	var jo, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, bo, V, d9 int32
	var jp, jq, jr, js, qU, qV, qW, jt, ju, ea, jv, jw, eb, qX, qY, qZ int32
	var aN, ec, jx, jy, ed, ee, ef, jz, jA, bp, ce, cf, q0, q1, q2, q3 int32
	var cg, eg, jB, jC, eh, jD, jE, ei, jF, jG, W, ej, q4, jH, q5, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, aO, ch, jI, rh, ri, jJ int32
	var rj, jK, aP, bq, ek, jL, jM, el, rk, rl, rm, br, rn, jN, jO, jP int32
	var bs, jQ, jR, jS, H, bt, jT, ro, rp, jU, jV, em, jW, rq, jX, en int32
	var jY, jZ, bu, rr, rs, rt, ru, eo, j0, j1, rv, rw, rx, ep, j2, eq int32
	var j3, er, j4, es, et, j5, j6, v, eu, j7, j8, ev, ry, ew, ex, bv int32
	var j9, ka, kb, kc, kd, rz, ke, kf, rA, rB, rC, rD, rE, kg, kh, ci int32
	var rF, rG, rH, rI, rJ, rK, ki, bw, kj, rL, rM, kk, kl, ey, km, ez int32
	var rN, kn, rO, cj, rP, rQ, ko, eA, ck, au, q, bx, by, rR, av, eB int32
	var bz, rS, rT, kp, rU, eC, kq, eD, kr, eE, ks, eF, cl, kt, rV, rW int32
	var rX, eG, ku, kv, cm, kw, kx, rY, ky, kz, kA, kB, kC, cn, rZ, co int32
	var cp, kD, kE, kF, kG, kH, kI, kJ, cq, kK, cr, kL, kM, kN, r0, eH int32
	var r1, bA, kO, kP, r2, r3, r4, eI, I, r5, kQ, kR, kS, aw, kT, r6 int32
	var kU, r7, r8, r9, kV, w, cs, kW, kX, sa, sb, sc, sd, kY, kZ, se int32
	var k0, sf, sg, sh, si, ct, k1, k2, k3, k4, k5, k6, k7, sj, k8, eJ int32
	var sk, k9, sl, sm, cu, sn, so, sp, sq, cv, la, lb, lc, ld, le, r int32
	var s, t, cw, lf, lg, lh, li, lj, ax, X, ay, cx, lk, ll, lm, ln int32
	var sr, Y, A, ss, lo, st, su, sv, sw, sx, lp, eK, lq, eL, eM, lr int32
	var ls, eN, lt, sy, bB, lu, sz, eO, eP, B, sA, cy, sB, sC, sD, lv int32
	var y, sE, sF, aQ, sG, cz, u, lw, lx, eQ, sH, ly, lz, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS, cA, sT, cB, eR, lA, C, eS, sU int32
	var sV, sW, lB, sX, sY, lC, lD, lE, lF, lG, bC, lH, lI, lJ, lK, lL int32
	var sZ, s0, bD, lM, lN, bE, lO, lP, Z, aa, lQ, ab, ac, ad, ae, lR int32
	var cC, s1, cD, cE, lS, lT, lU, lV, bF, lW, lX, az, aA, lY, lZ, l3 int32
	var l4, l5, l6, l7, s2, l8, aR, aS, eT, l9, ma, mb, D, E, eU, d int32
	var e, mc, md, me, eV, h, i, j, k, l, n, cF, mf, mg, mh, mi int32
	var J, K, L, N, O, cG, mj, mk, af, ag, bG, ah, ai, cH, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, s3, mv, f, eW, s4, o, p int32
	var mw, mx int64
	_, _, _ = ru, rx, rC
	P = 0
	my = m.G0
	b = my - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch mz {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	case 4:
		goto bQ
	case 5:
		goto bR
	case 6:
		goto bS
	case 7:
		goto bT
	case 8:
		goto bU
	case 9:
		goto bV
	case 10:
		goto bW
	case 11:
		goto bX
	case 12:
		goto bY
	case 13:
		goto bZ
	case 14:
		goto b0
	case 15:
		goto b1
	case 16:
		goto b2
	default:
		o = b
		p = P
	}
c:
	m.G0 = o + 112
	return p
aa:
	s4 = *(*int32)(unsafe.Add(a, uint32(eW)+108))
	o = eW
	p = s4
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1819(m, l0)
	a = m.M
	eW = f
	goto aa
k:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cH == 0 {
		goto t
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ml {
		goto t
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mm
	if mm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
t:
	if ai == 0 {
		goto u
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mn {
		goto u
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mo
	if mo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if af == 0 {
		goto v
	}
	mp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mp {
		goto v
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mq
	if mq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mr {
		goto w
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ms
	if ms != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mt {
		goto x
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mu
	if mu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if s3 == 0 {
		f = b
		goto b
	}
	mv = m.G1
	Fn2035(m)
	a = m.M
	Fn1806(m, mv+13836, bG, mv+1136)
	a = m.M
	f = b
	goto b
i:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cG == 0 {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	mj = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mj {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mk
	if mk != 0 {
		af = J
		ag = K
		bG = L
		ah = N
		ai = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	af = J
	ag = K
	bG = L
	ah = N
	ai = O
	goto k
d:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cF == 0 {
		goto y
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mf {
		goto y
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mg
	if mg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
y:
	if n == 0 {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	mh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mh {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mi
	if mi != 0 {
		J = h
		K = i
		L = j
		N = k
		O = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	J = h
	K = i
	L = j
	N = k
	O = l
	goto i
ab:
	eV = 0
	h = eV
	i = mc
	j = md
	k = me
	l = eV
	n = eV
	goto d
a:
	mc = d
	md = e
	me = 0
	goto ab
e:
	eU = 0
	J = eU
	K = D
	L = E
	N = eU
	O = eU
	goto i
ac:
	D = mb
	E = 707
	goto e
ad:
	d = ma
	e = 707
	goto a
ae:
	d = l9
	e = 710
	goto a
j:
	eT = 0
	af = eT
	ag = eT
	bG = aR
	ah = eT
	ai = aS
	goto k
af:
	d = 0
	e = 714
	goto a
ag:
	d = 0
	e = l8
	goto a
n:
	l6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < l7 {
		f = b
		goto b
	}
	s2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(s2))) = l7 + 1
	f = b
	goto b
ah:
	d = 0
	e = 732
	goto a
z:
	d = 0
	e = 736
	goto a
ai:
	l5 = 0
	h = l5
	i = lY
	j = lZ
	k = l3
	l = l5
	n = l4
	goto d
h:
	lY = az
	lZ = b8
	l3 = 0
	l4 = aA
	goto ai
l:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	cx = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cx == ay {
		goto A
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lk {
		goto A
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ll
	if ll != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
A:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	sr = m.G15
	if ln == lm {
		Z = ay
		aa = ax
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	A = *(*int32)(unsafe.Add(a, uint32(sr)))
	if Y == A {
		goto b3
	}
	ss = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(ss)+84))
	if lo&67108864 == 0 {
		goto b4
	}
	st = Fn1946(m, Y, A)
	a = m.M
	eO = st
aj:
	if eO == 0 {
		Z = ay
		aa = ax
		goto g
	}
b3:
	eP = m.G1
	Fn1806(m, eP+13813, ax, eP+1136)
	a = m.M
	Fn1943(m, l1, b+96, b+92, b+104)
	a = m.M
	B = 761
	sA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = m.Env.PyObject_Repr(m, sA)
	a = m.M
	if cy == 0 {
		Z = ay
		aa = B
		goto g
	}
	sB = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[0])))
	sC = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	sD = m.G14
	if sC == sD {
		y = cy
		goto b5
	}
	lv = Fn2043(m, cy, sB)
	a = m.M
	if lv == 0 {
		Z = ay
		aa = B
		goto g
	}
	y = lv
b5:
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[1])))
	aQ = Fn1799(m, sF)
	a = m.M
	if aQ != 0 {
		goto b6
	}
	ab = y
	ac = ay
	ad = B
	ae = 0
o:
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(lR)))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(lR))) = s1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cC == 0 {
		goto B
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lS {
		goto B
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lT
	if lT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
B:
	if cE == 0 {
		goto C
	}
	lU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lU {
		goto C
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lV
	if lV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
C:
	bF = 0
	if cD == bF {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	lW = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lW {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = lX
	if lX != 0 {
		h = ab
		i = ac
		j = ad
		k = ae
		l = bF
		n = X
		goto d
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	h = ab
	i = ac
	j = ad
	k = ae
	l = bF
	n = X
	goto d
f:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cw == 0 {
		goto D
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lf {
		goto D
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lg
	if lg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
D:
	lh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lh
	if s == lh {
		ax = r
		X = t
		goto l
	}
	li = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < li {
		ax = r
		X = t
		goto l
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lj
	if lj != 0 {
		ax = r
		X = t
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ax = r
	X = t
	goto l
ak:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = le
	r = lc
	s = le
	t = ld
	goto f
p:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	av = ck
	eB = rR
b7:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if au != 0 {
		goto b8
	}
	rS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	rT = m.G31
	kp = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if rS != rT {
		goto b9
	}
	if kp <= av {
		goto al
	}
	rU = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(rU+av<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(eC)))
	if kq < 1073741824 {
		eE = eC
		ks = kq
		goto am
	}
	eF = eC
an:
	kJ = eF
	cq = av + 1
	kK = eB
ca:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kJ
	if cr == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
E:
	kN = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[2])))
	eH = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[3])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eH, r1)
	a = m.M
	if bA == 0 {
		goto cb
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kO {
		I = bA
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = kO + 1
	I = bA
ao:
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kQ = m.Env.PyObject_IsInstance(m, r5, I)
	a = m.M
	if kQ != -1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	r = 754
	s = I
	t = q
	goto f
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	iU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iU {
		goto aq
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = iV
	if iV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	qb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = qb
	as = iT
cd:
	if aJ != 0 {
		goto ce
	}
	qc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qd = m.G31
	iW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qc != qd {
		goto cf
	}
	if iW <= as {
		goto ar
	}
	qe = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(qe+as<<2)))
	iX = *(*int32)(unsafe.Add(a, uint32(dU)))
	if iX < 1073741824 {
		dW = dU
		iZ = iX
		goto as
	}
	ca = dU
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ca
	H = ca
	bt = as + 1
cg:
	jT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ro = m.G32
	if jT == ro {
		goto ch
	}
	rp = m.G31
	if jT != rp {
		goto ci
	}
	jU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if jU != 2 {
		bu = jU
		goto au
	}
	jV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	em = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jW {
		jX = jV
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = jW + 1
	rq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jX = rq
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	en = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(en)))
	if jY <= 1073741823 {
		er = en
		j4 = jY
		goto av
	}
	es = en
aw:
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j5 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j5 {
		goto ax
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j6
	if j6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ci = es
F:
	rF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = rG
	Fn1782(m, rF)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn1782(m, rH)
	a = m.M
	Fn1945(m, l1, b+100, b+88, b+84)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	rK = m.Env.PyObject_IsSubclass(m, rI, rJ)
	a = m.M
	switch rK + 1 {
	case 0:
		goto ck
	case 1:
		goto cl
	default:
	}
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ki
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	rL = m.G31
	if kj == rL {
		goto cm
	}
	rM = m.G32
	if kj != rM {
		goto cn
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	kk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if kk <= 1073741823 {
		goto co
	}
	ck = 0
	au = ki
	q = g
	bx = aJ
	by = bt
	goto p
ay:
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	qa = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ck = p8
	au = p7
	q = iS
	bx = p9
	by = qa
	goto p
b2:
	if l2 != 0 {
		goto cp
	}
	d = 0
	e = 764
	goto a
b1:
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mx = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = mx
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p4
	if l2 != 0 {
		iS = iP
		goto ay
	}
	r = 758
	s = iO
	t = iP
	goto f
b0:
	pY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	mw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = mw
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pZ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0
	if l2 != 0 {
		iS = iN
		goto ay
	}
	r = 756
	s = iM
	t = iN
	goto f
cq:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[4])))
	ar = Fn1799(m, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	b8 = 750
	if ar == 0 {
		d = bl
		e = b8
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pV = m.G31
	if iI == pV {
		goto cr
	}
	pW = m.G32
	if iI != pW {
		goto cs
	}
cr:
	iJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iJ {
		iK = 0
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iJ + 1
	iK = 0
ct:
	g = ar
	aJ = iK
	iT = 0
	goto ap
az:
	iG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < iH {
		f = b
		goto b
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(pS))) = iH + 1
	f = b
	goto b
bZ:
	if l2 != 0 {
		goto az
	}
	d = 0
	e = 747
	goto a
aA:
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[5])))
	dS = Fn1799(m, pR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dS
	if dS != 0 {
		goto cu
	}
	d = iu
	e = 747
	goto a
bY:
	if l2 != 0 {
		goto az
	}
	d = 0
	e = 745
	goto a
cv:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[6])))
	bi = Fn1799(m, pv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	if bi != 0 {
		goto cw
	}
	D = 0
	E = 742
	goto e
bX:
	if l2 != 0 {
		goto cx
	}
	d = 0
	e = 739
	goto a
cy:
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[7])))
	bd = Fn1799(m, o9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	if bd != 0 {
		goto cz
	}
	D = 0
	E = 738
	goto e
bW:
	if l2 == 0 {
		goto z
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		f = b
		goto b
	}
	o7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(o7))) = hS + 1
	f = b
	goto b
bV:
	if l2 != 0 {
		goto cA
	}
	d = 0
	e = 735
	goto a
cB:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[8])))
	a8 = Fn1799(m, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	if a8 != 0 {
		goto cC
	}
	D = hh
	E = 734
	goto e
bU:
	if l2 == 0 {
		goto ah
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < hj {
		f = b
		goto b
	}
	oH = m.G5
	*(*int32)(unsafe.Add(a, uint32(oH))) = hj + 1
	f = b
	goto b
cD:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[9])))
	aH = Fn1799(m, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aH != 0 {
		goto cE
	}
	d = dq
	e = 731
	goto a
bT:
	if l2 != 0 {
		goto cF
	}
	d = 0
	e = 729
	goto a
cG:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[10])))
	aG = Fn1799(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aG != 0 {
		goto cH
	}
	d = gS
	e = 728
	goto a
bS:
	if l2 != 0 {
		goto n
	}
	d = 0
	e = 726
	goto a
cI:
	df = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gF = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gF {
		a4 = df
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gF + 1
	od = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = od
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	oe = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	of = m.G23
	if oe == of {
		goto cK
	}
	bU = b + 68
	a6 = 0
	bV = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	og = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oi = Fn1802(m, oh, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oi
	Fn1782(m, a6)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gK = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gK {
		goto aB
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = gL
	if gL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aB:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gM
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao != 0 {
		goto cL
	}
	aR = 725
	aS = gM
	goto j
bR:
	if l2 != 0 {
		goto cM
	}
	d = 0
	e = 723
	goto a
cN:
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[11])))
	aZ = Fn1799(m, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	if aZ != 0 {
		goto cO
	}
	D = 0
	E = 722
	goto e
bQ:
	if l2 != 0 {
		goto cP
	}
	d = 0
	e = 720
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c4 = 719
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[12])))
	Q = Fn1799(m, nD)
	a = m.M
	if Q != 0 {
		goto cR
	}
	mc = 0
	md = c4
	me = fU
	goto ab
bP:
	if l2 != 0 {
		goto cS
	}
	d = 0
	e = 717
	goto a
cT:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[13])))
	aD = Fn1799(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	fP = 716
	if aD == 0 {
		l8 = fP
		goto ag
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fQ {
		goto aC
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	if nv == aD {
		goto cU
	}
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[14])))
	aE = Fn1799(m, nx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	if aE == 0 {
		d = c2
		e = fP
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fU
	if ny != aE {
		goto cQ
	}
cU:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[15])))
	c3 = Fn1799(m, nA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c3
	if c3 != 0 {
		goto cV
	}
	d = c2
	e = 717
	goto a
bO:
	if l2 == 0 {
		goto af
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < fO {
		f = b
		goto b
	}
	ns = m.G5
	*(*int32)(unsafe.Add(a, uint32(ns))) = fO + 1
	f = b
	goto b
cW:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[16])))
	aC = Fn1799(m, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	fD = 713
	if aC == 0 {
		D = cX
		E = fD
		goto e
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto aE
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fG
	if ni == aC {
		goto aF
	}
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[17])))
	aX = Fn1799(m, nk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	bO = 0
	if aX == bO {
		J = bO
		K = fG
		L = fD
		N = bO
		O = bO
		goto i
	}
	nl = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[16])))
	nm = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if fI == 0 {
		goto cX
	}
	nn = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, aX, fH)
	a = m.M
	cZ = nn
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	if cZ != 0 {
		goto cZ
	}
	d = 0
	e = 713
	goto a
bN:
	if l2 != 0 {
		goto c0
	}
	d = 0
	e = 711
	goto a
bM:
	mA = m.G5
	if l2 == mA {
		goto c1
	}
	cI = 0
	eX = 699
	if l2 == cI {
		d = cI
		e = eX
		goto a
	}
	mB = m.G1
	mC = m.G15
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+25810)
	a = m.M
	d = cI
	e = eX
	goto a
c1:
	cJ = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20])))
	bH = Fn1797(m, mG, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	bI = 0
	cK = 702
	if bH == bI {
		d = bI
		e = cK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	eY = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[19])))
	mI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[18])))
	aj = Fn1798(m, bH, mI)
	a = m.M
	if aj == 0 {
		d = bI
		e = cK
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto aG
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e1
	if e1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	aT = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ak = Fn1798(m, mJ, mH)
	a = m.M
	if ak == aT {
		h = aT
		i = bI
		j = cK
		k = aT
		l = aT
		n = aT
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e5 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[21])))
	aB = Fn1799(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	if aB == 0 {
		D = e7
		E = 704
		goto e
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if mM == aB {
		goto c4
	}
	mN = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[22])))
	if bJ != mO {
		goto c5
	}
c4:
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < fb {
		goto c6
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = fb + 1
c6:
	Fn1782(m, 0)
	a = m.M
	f = b
	goto b
c5:
	mQ = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[23])))
	mR = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if fd == 0 {
		goto c7
	}
	mS = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, bJ, fc)
	a = m.M
	bK = mS
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	if bK != 0 {
		goto c9
	}
	D = 0
	E = 706
	goto e
c7:
	mT = m.Env.PyObject_GetAttr(m, bJ, fc)
	a = m.M
	bK = mT
	goto c8
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bK
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[24])))
	cN = Fn1799(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	if cN == cM {
		mb = cM
		goto ac
	}
	fe = 0
	mW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ff = Fn2038(m, mW, cN)
	a = m.M
	if ff < fe {
		ma = fe
		goto ad
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fg = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fg {
		goto aK
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = fh
	if fh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aK:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fi
	if ff != 0 {
		goto da
	}
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[25])))
	cP = Fn1799(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	if cP == 0 {
		mb = fi
		goto ac
	}
	fj = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fk = Fn2038(m, mZ, cP)
	a = m.M
	if fk < fj {
		ma = fj
		goto ad
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aL:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cR
	if fk == cR {
		goto db
	}
da:
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < fo {
		goto dc
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = fo + 1
dc:
	Fn1782(m, 0)
	a = m.M
	f = b
	goto b
db:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[26])))
	aU = Fn1799(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	if aU == 0 {
		l9 = cR
		goto ae
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m4 = m.G23
	if m3 == m4 {
		goto dd
	}
	bL = b + 68
	aW = 0
	bM = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m7 = Fn1802(m, m6, bL, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m7
	Fn1782(m, aW)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ft = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		goto de
	}
	aR = 710
	aS = fv
	goto j
dd:
	cS = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp + 1
df:
	fq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fq + 1
dg:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	cU = 2
	cV = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fr {
		bL = cV
		aW = aV
		bM = cU
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = fs
	if fs != 0 {
		bL = cV
		aW = aV
		bM = cU
		goto H
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	bL = cV
	aW = aV
	bM = cU
	goto H
de:
	m8 = m.G9
	if al == m8 {
		goto aN
	}
	m9 = m.G10
	if al == m9 {
		goto aN
	}
	na = m.G5
	if al != na {
		goto dh
	}
aN:
	nb = m.G9
	fy = base.B2i32(al != nb)
	bN = al
di:
	fz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fz {
		goto aO
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fA
	if fA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aO:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	if fy != 0 {
		goto cW
	}
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[27])))
	cY = Fn1799(m, ne)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	if cY != 0 {
		goto dj
	}
	D = cX
	E = 711
	goto e
dh:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if fx < fw {
		l9 = fw
		goto ae
	}
	nc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fy = base.B2i32(fx == 0)
	bN = nc
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	o = b
	p = cY
	goto c
c0:
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < fC {
		f = b
		goto b
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(nf))) = fC + 1
	f = b
	goto b
aF:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[28])))
	c1 = Fn1799(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
	if c1 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	o = b
	p = c1
	goto c
cX:
	no = m.Env.PyObject_GetAttr(m, aX, fH)
	a = m.M
	cZ = no
	goto cY
cZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fJ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fJ {
		goto aP
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = fK
	if fK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fL {
		goto aQ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fM
	if fM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if np != bP {
		goto cT
	}
	goto aF
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	o = b
	p = c3
	goto c
cS:
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < fW {
		f = b
		goto b
	}
	nB = m.G5
	*(*int32)(unsafe.Add(a, uint32(nB))) = fW + 1
	f = b
	goto b
cR:
	nE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nF = m.G23
	if nE == nF {
		goto dk
	}
	f1 = b + 68
	aY = Q
	f2 = -2147483647
dl:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nH
	nI = Fn1802(m, aY, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, nJ)
	a = m.M
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f4 {
		goto aR
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5
	if f5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	am = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if am == 0 {
		d = f3
		e = c4
		goto a
	}
	nK = m.G9
	if am == nK {
		goto aS
	}
	nL = m.G10
	if am == nL {
		goto aS
	}
	nM = m.G5
	if am != nM {
		goto dm
	}
aS:
	nN = m.G9
	f7 = base.B2i32(am != nN)
	bQ = am
dn:
	f8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < f8 {
		goto aT
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f9
	if f9 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aT:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ga
	if f7 != 0 {
		goto cN
	}
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[29])))
	c7 = Fn1799(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c7
	if c7 != 0 {
		goto do
	}
	d = ga
	e = 720
	goto a
dk:
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX + 1
dp:
	fY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fY {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fY + 1
dq:
	fZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fZ {
		goto aU
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f0
	if f0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	f1 = b + 64
	aY = c6
	f2 = 2
	goto dl
dm:
	aF = 0
	f6 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if f6 < aF {
		h = aF
		i = aF
		j = c4
		k = aF
		l = aF
		n = aF
		goto d
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f7 = base.B2i32(f6 == 0)
	bQ = nO
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	o = b
	p = c7
	goto c
cP:
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < gc {
		f = b
		goto b
	}
	nR = m.G5
	*(*int32)(unsafe.Add(a, uint32(nR))) = gc + 1
	f = b
	goto b
cO:
	nU = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	nV = m.G23
	if nU == nV {
		goto dr
	}
	bR = b + 68
	a1 = 0
	bS = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	nW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nY = Fn1802(m, nX, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nY
	Fn1782(m, a1)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gh = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aV:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gj
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an != 0 {
		goto ds
	}
	aR = 722
	aS = gj
	goto j
dr:
	c8 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gd {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gd + 1
dt:
	ge = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ge {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ge + 1
du:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	da = 2
	db = b + 64
	gf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gf {
		bR = db
		a1 = a0
		bS = da
		goto I
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = gg
	if gg != 0 {
		bR = db
		a1 = a0
		bS = da
		goto I
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	bR = db
	a1 = a0
	bS = da
	goto I
ds:
	nZ = m.G9
	if an == nZ {
		goto aW
	}
	n0 = m.G10
	if an == n0 {
		goto aW
	}
	n1 = m.G5
	if an != n1 {
		goto dv
	}
aW:
	n2 = m.G9
	gm = base.B2i32(an != n2)
	bT = an
dw:
	gn = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gn {
		goto aX
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gp
	if gp != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aX:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gq
	if gm != 0 {
		goto cI
	}
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gr
	gs = 723
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[30])))
	R = Fn1799(m, n5)
	a = m.M
	if R == gr {
		d = gq
		e = gs
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n7 = m.G23
	if n6 == n7 {
		goto dx
	}
	gx = b + 68
	a2 = R
	gy = -2147483647
dy:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n9
	oa = Fn1802(m, a2, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, ob)
	a = m.M
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gA {
		goto aY
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gB
	if gB != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aY:
	a3 = 0
	gC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if gC == a3 {
		h = a3
		i = gz
		j = gs
		k = a3
		l = a3
		n = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	o = b
	p = gC
	goto c
dv:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if !(gk <= gl) {
		d = gk
		e = 722
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gm = base.B2i32(gl == 0)
	bT = n3
	goto dw
dx:
	dd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gt {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gt + 1
dz:
	gu = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gu {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gu + 1
dA:
	gv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gv {
		goto aZ
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gw
	if gw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	gx = b + 64
	a2 = de
	gy = 2
	goto dy
cM:
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < gE {
		f = b
		goto b
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gE + 1
	f = b
	goto b
cK:
	dg = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gG {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gG + 1
dB:
	gH = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gH {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gH + 1
dC:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dg
	di = 2
	dj = b + 64
	gI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gI {
		bU = dj
		a6 = a5
		bV = di
		goto G
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = gJ
	if gJ != 0 {
		bU = dj
		a6 = a5
		bV = di
		goto G
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
	bU = dj
	a6 = a5
	bV = di
	goto G
cL:
	oj = m.G9
	if ao == oj {
		goto a0
	}
	ok = m.G10
	if ao == ok {
		goto a0
	}
	ol = m.G5
	if ao != ol {
		goto dD
	}
a0:
	om = m.G9
	gP = base.B2i32(ao != om)
	bW = ao
dE:
	gQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a1:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gS
	if gP != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gT {
		S = dl
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gT + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = oo
dF:
	op = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oq = m.G23
	if op == oq {
		goto dG
	}
	gY = b + 68
	a7 = S
	gZ = -2147483646
dH:
	or = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = or
	os = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ot
	ou = Fn1802(m, a7, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, ov)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g1 {
		goto a2
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g2
	if g2 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	g3 = 726
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g4 == 0 {
		d = g0
		e = g3
		goto a
	}
	g5 = Fn2039(m, l0, g4, b+108)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+96))
	g6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g6 {
		goto a3
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = g7
	if g7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
a3:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g8
	if g5 == 1 {
		goto dI
	}
	bX = 0
	if g5 != 0 {
		h = bX
		i = g8
		j = g3
		k = bX
		l = bX
		n = bX
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < g9 {
		goto n
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ha
	if ha != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto n
dD:
	gN = 0
	gO = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if !(gN <= gO) {
		d = gN
		e = 725
		goto a
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gP = base.B2i32(gO == 0)
	bW = on
	goto dE
dG:
	dm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gU + 1
dJ:
	gV = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gV {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gV + 1
dK:
	gW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gW {
		goto a4
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gX
	if gX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a4:
	gY = b + 64
	a7 = dn
	gZ = 3
	goto dH
dI:
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	eW = b
	goto aa
cH:
	oy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hb {
		goto a5
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hc
	if hc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a5:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dq
	if oy != aG {
		goto cD
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[31])))
	dr = Fn1799(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	if dr == 0 {
		d = dq
		e = 729
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	o = b
	p = dr
	goto c
cF:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < he {
		f = b
		goto b
	}
	oB = m.G5
	*(*int32)(unsafe.Add(a, uint32(oB))) = he + 1
	f = b
	goto b
cE:
	oE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hf {
		goto a6
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hg
	if hg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hh
	if oE != aH {
		goto cB
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[32])))
	ds = Fn1799(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	if ds == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	o = b
	p = ds
	goto c
cC:
	oK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oL = m.G23
	if oK == oL {
		goto dL
	}
	bY = b + 68
	ba = 0
	bZ = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	oM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	oO = Fn1802(m, oN, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oO
	Fn1782(m, ba)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ho = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ho {
		goto a7
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = hp
	if hp != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
a7:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hq
	ap = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ap != 0 {
		goto dM
	}
	aR = 734
	aS = hq
	goto j
dL:
	dt = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hk + 1
dN:
	hl = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hl {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hl + 1
dO:
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dt
	dv = 2
	dw = b + 64
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		bY = dw
		ba = a9
		bZ = dv
		goto J
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = hn
	if hn != 0 {
		bY = dw
		ba = a9
		bZ = dv
		goto J
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
	bY = dw
	ba = a9
	bZ = dv
	goto J
dM:
	oP = m.G9
	if ap == oP {
		goto a8
	}
	oQ = m.G10
	if ap == oQ {
		goto a8
	}
	oR = m.G5
	if ap != oR {
		goto dP
	}
a8:
	oS = m.G9
	ht = base.B2i32(ap != oS)
	b0 = ap
dQ:
	hu = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hu {
		goto a9
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hv
	if hv != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a9:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hw
	if ht != 0 {
		goto cy
	}
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[33])))
	dy = Fn1799(m, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dy
	if dy != 0 {
		goto dR
	}
	d = hw
	e = 735
	goto a
dP:
	hr = 0
	hs = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if !(hr <= hs) {
		d = hr
		e = 734
		goto a
	}
	oT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ht = base.B2i32(hs == 0)
	b0 = oT
	goto dQ
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	o = b
	p = dy
	goto c
cA:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hx
	hy = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[2])))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[34])))
	oX = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, oW, dz, oX)
	a = m.M
	if bb == hx {
		goto dS
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hz {
		F = bb
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hz + 1
	F = bb
ba:
	o1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o2 = m.G23
	if o1 == o2 {
		goto dT
	}
	hG = b + 68
	bc = F
	hH = -2147483646
dU:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o5
	o6 = Fn1802(m, bc, hG, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o6
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b1 == 0 {
		goto K
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hI {
		goto K
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hJ
	if hJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hL {
		goto bb
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hM
	if hM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bb:
	hN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hN != 0 {
		goto dV
	}
	d = hK
	e = 736
	goto a
dS:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto dW
	}
	oY = m.G18
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, hA, oZ)
	a = m.M
	if o0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	hB = Fn1809(m, dz)
	a = m.M
	if hB == 0 {
		goto z
	}
	F = hB
	goto ba
dT:
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hC {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hC + 1
dX:
	hD = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hD {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hD + 1
dY:
	hE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hE {
		goto bc
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hF
	if hF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bc:
	hG = b + 64
	bc = dB
	hH = 3
	goto dU
dV:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hO
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b2 == hO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hP {
		goto L
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hQ
	if hQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 10
	o = b
	p = hN
	goto c
cz:
	pa = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	pb = m.G23
	if pa == pb {
		goto dZ
	}
	b3 = b + 68
	bf = 0
	b4 = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	pc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pc
	pd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pe = Fn1802(m, pd, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pe
	Fn1782(m, bf)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hX {
		goto bd
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = hY
	if hY != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bd:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hZ
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq != 0 {
		goto d0
	}
	aR = 738
	aS = hZ
	goto j
dZ:
	dC = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hT {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hT + 1
d1:
	hU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hU {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hU + 1
d2:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dC
	dE = 2
	dF = b + 64
	hV = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hV {
		b3 = dF
		bf = be
		b4 = dE
		goto M
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = hW
	if hW != 0 {
		b3 = dF
		bf = be
		b4 = dE
		goto M
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	b3 = dF
	bf = be
	b4 = dE
	goto M
d0:
	pf = m.G9
	if aq == pf {
		goto be
	}
	pg = m.G10
	if aq == pg {
		goto be
	}
	ph = m.G5
	if aq != ph {
		goto d3
	}
be:
	pi = m.G9
	h2 = base.B2i32(aq != pi)
	b5 = aq
d4:
	h3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < h3 {
		goto bf
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = h4
	if h4 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bf:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h5
	if h2 != 0 {
		goto cv
	}
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h6
	h7 = 739
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[35])))
	T = Fn1799(m, pl)
	a = m.M
	if T == h6 {
		d = h5
		e = h7
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pn = m.G23
	if pm == pn {
		goto d5
	}
	ic = b + 68
	bg = T
	id = -2147483646
d6:
	po = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pq
	pr = Fn1802(m, bg, ic, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, ps)
	a = m.M
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bg:
	bh = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ii == bh {
		h = bh
		i = ie
		j = h7
		k = bh
		l = bh
		n = bh
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 11
	o = b
	p = ii
	goto c
d3:
	h0 = 0
	h1 = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if !(h0 <= h1) {
		d = h0
		e = 738
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h2 = base.B2i32(h1 == 0)
	b5 = pj
	goto d4
d5:
	dH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < h8 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = h8 + 1
d7:
	h9 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < h9 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = h9 + 1
d8:
	ia = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ia {
		goto bh
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ib
	if ib != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bh:
	ic = b + 64
	bg = dI
	id = 3
	goto d6
cx:
	ij = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < ik {
		f = b
		goto b
	}
	pt = m.G5
	*(*int32)(unsafe.Add(a, uint32(pt))) = ik + 1
	f = b
	goto b
cw:
	pw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	px = m.G23
	if pw == px {
		goto d9
	}
	b6 = b + 68
	bk = 0
	b7 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	py = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pA = Fn1802(m, pz, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pA
	Fn1782(m, bk)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ip = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ip {
		goto bi
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = iq
	if iq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
bi:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ir
	dO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dO != 0 {
		goto ea
	}
	aR = 742
	aS = ir
	goto j
d9:
	dJ = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	il = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < il {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = il + 1
eb:
	im = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < im {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = im + 1
ec:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	dL = 2
	dM = b + 64
	in = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < in {
		b6 = dM
		bk = bj
		b7 = dL
		goto N
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = io
	if io != 0 {
		b6 = dM
		bk = bj
		b7 = dL
		goto N
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	b6 = dM
	bk = bj
	b7 = dL
	goto N
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dO
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	pB = m.G5
	if dO == pB {
		goto cq
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[21])))
	aI = Fn1799(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	if aI == 0 {
		d = bl
		e = 744
		goto a
	}
	pE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	is = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < is {
		goto bj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = it
	if it != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bj:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iu
	if pE == aI {
		goto aA
	}
	pF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+84))
	if -1 < pH {
		goto aA
	}
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dP
	iv = 745
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[36])))
	U = Fn1799(m, pJ)
	a = m.M
	if U == dP {
		d = dP
		e = iv
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pL = m.G23
	if pK == pL {
		goto ed
	}
	iA = b + 68
	bm = U
	iB = -2147483647
ee:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pN
	pO = Fn1802(m, bm, iA, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, pP)
	a = m.M
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iD {
		goto bk
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iE
	if iE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bk:
	bn = 0
	iF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if iF == bn {
		h = bn
		i = iC
		j = iv
		k = bn
		l = bn
		n = bn
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 12
	o = b
	p = iF
	goto c
ed:
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iw {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iw + 1
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < ix {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = ix + 1
eg:
	iy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iy {
		goto bl
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iz
	if iz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bl:
	iA = b + 64
	bm = dR
	iB = 2
	goto ee
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn1830(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 13
	o = b
	p = dS
	goto c
cs:
	b9 = m.Env.PyObject_GetIter(m, ar)
	a = m.M
	if b9 == 0 {
		d = bl
		e = b8
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(pX)+112))
	if iL != 0 {
		g = b9
		aJ = iL
		iT = -1
		goto ap
	}
	az = bl
	aA = b9
	goto h
cp:
	iQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < iR {
		f = b
		goto b
	}
	p6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(p6))) = iR + 1
	f = b
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ko
	eA = 0
	h = eA
	i = eA
	j = b8
	k = eA
	l = v
	n = g
	goto d
ck:
	lc = 752
	ld = g
	goto ak
O:
	i1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i1 {
		goto bn
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i2
	if i2 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bn:
	qi = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[37])))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if i4 == 0 {
		goto eh
	}
	qk = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, dY, i3)
	a = m.M
	x = qk
ei:
	dZ = 0
	i5 = 763
	if x == dZ {
		d = dZ
		e = i5
		goto a
	}
	qm = m.G9
	if x == qm {
		goto bo
	}
	qn = m.G10
	if x == qn {
		goto bo
	}
	qo = m.G5
	if x != qo {
		goto ej
	}
bo:
	qp = m.G9
	i8 = base.B2i32(x == qp)
ek:
	i9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i9 {
		goto bp
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ja
	if ja != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bp:
	if i8 == 0 {
		goto el
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[38])))
	G = Fn1799(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	jb = 764
	if G == d0 {
		d = d0
		e = jb
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qt = m.G23
	if qs == qt {
		goto em
	}
	at = G
	cb = -2147483647
	cc = b + 68
P:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qv
	jg = Fn1802(m, at, cc, cb)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, qw)
	a = m.M
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ji {
		goto bq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jj
	if jj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bq:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	if jg == aM {
		h = aM
		i = jh
		j = jb
		k = aM
		l = aM
		n = aM
		goto d
	}
	jk = 16
	Fn1830(m, l0+jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = jk
	o = b
	p = jg
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	goto O
ce:
	dX = m.T0[aJ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dX
	if dX != 0 {
		H = dX
		bt = as
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto O
	}
	qf = m.G27
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn1832(m, i0, qg)
	a = m.M
	if qh != 0 {
		goto en
	}
	az = 0
	aA = g
	goto h
as:
	*(*int32)(unsafe.Add(a, uint32(dW))) = iZ + 1
	ca = dW
	goto at
cf:
	if iW <= as {
		goto ar
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g+16+as<<2)))
	iY = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iY {
		ca = dV
		goto at
	}
	dW = dV
	iZ = iY
	goto as
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
eh:
	ql = m.Env.PyObject_GetAttr(m, dY, i3)
	a = m.M
	x = ql
	goto ei
ej:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto ek
	}
	lY = 0
	lZ = i5
	l3 = i6
	l4 = x
	goto ai
el:
	qx = m.G1
	cd = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qz = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[39])))
	qA = m.Env.PyObject_HasAttrWithError(m, qy, qz)
	a = m.M
	switch qA + 1 {
	case 0:
		h = cd
		i = dZ
		j = 766
		k = cd
		l = cd
		n = cd
		goto d
	case 1:
		goto q
	default:
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d4
	qB = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[40])))
	jl = Fn1799(m, qC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jl
	if jl == d4 {
		jS = d4
		goto br
	}
	qD = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[41])))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qE = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(qE)+72))
	if jn == 0 {
		goto eo
	}
	qF = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, d5, jm)
	a = m.M
	z = qF
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	d6 = 0
	d7 = 767
	if z == d6 {
		d = d6
		e = d7
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	qH = m.G14
	if d8 != qH {
		goto eq
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jo {
		V = z
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = jo + 1
	qI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bo = qI
Q:
	if bo == 0 {
		d = d6
		e = d7
		goto a
	}
	V = bo
er:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jp = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jp {
		goto bs
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = jq
	if jq != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bs:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jr
	js = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	qW = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ju = Fn2040(m, b+64, 3, qW+59, jt<<25>>31+int32(uint32(jt)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ju
	if ju != 0 {
		goto es
	}
	ea = 0
	h = ea
	i = jr
	j = d7
	k = ea
	l = V
	n = ea
	goto d
em:
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	aL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jc {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jc + 1
et:
	jd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jd {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jd + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	d2 = 2
	d3 = b + 64
	je = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < je {
		at = aL
		cb = d2
		cc = d3
		goto P
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jf
	if jf != 0 {
		at = aL
		cb = d2
		cc = d3
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	at = aL
	cb = d2
	cc = d3
	goto P
br:
	D = jS
	E = 767
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(W)+4))
	q4 = m.G14
	if ej != q4 {
		goto ev
	}
	jH = *(*int32)(unsafe.Add(a, uint32(W)))
	if jH < 1073741824 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	ch = W
ex:
	jI = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ri
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	jJ = 64
	rj = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	aP = Fn2040(m, b+jJ, 3, rj+jJ, jK<<25>>31+int32(uint32(jK)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	bq = 768
	if aP == 0 {
		l8 = bq
		goto ag
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jL = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jL {
		goto bt
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jM
	if jM != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bt:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = el
	rk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	rl = m.G6
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	br = Fn1802(m, rm, b+56, -2147483647)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1782(m, rn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	jN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jN {
		goto bu
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jO
	if jO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bu:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jP
	if br == jP {
		d = el
		e = bq
		goto a
	}
	bs = 0
	Fn1843(m, br, bs, bs)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jQ {
		d = bs
		e = bq
		goto a
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jR
	if jR != 0 {
		d = bs
		e = bq
		goto a
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	d = bs
	e = bq
	goto a
eo:
	qG = m.Env.PyObject_GetAttr(m, d5, jm)
	a = m.M
	z = qG
	goto ep
eq:
	qJ = m.G12
	if d8 == qJ {
		qK = m.G12
		qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
		qM = m.T0[qL].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bo = qM
		goto Q
	}
	qN = m.G34
	if d8 == qN {
		qO = m.G34
		qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
		qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bo = qQ
		goto Q
	}
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[0])))
	qT = m.Env.PyObject_Format(m, z, qS)
	a = m.M
	bo = qT
	goto Q
es:
	jv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jv {
		goto bv
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jw
	if jw != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bv:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	qX = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	qY = m.G23
	if qX == qY {
		goto ey
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bp = qZ
	ce = -2147483646
	cf = b + 56
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q0
	q1 = m.G46
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = Fn1802(m, q3, cf, ce)
	a = m.M
	Fn1782(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jB = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jB {
		goto bw
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = jC
	if jC != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jD = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bx:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	if cg == ei {
		jS = ei
		goto br
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jF {
		goto q
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jG
	if jG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto q
ey:
	aN = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jx {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = jx + 1
ez:
	jy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jy {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jy + 1
eA:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec
	ee = 3
	ef = b + 52
	jz = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jz {
		bp = aN
		ce = ee
		cf = ef
		goto R
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = jA
	if jA != 0 {
		bp = aN
		ce = ee
		cf = ef
		goto R
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	bp = aN
	ce = ee
	cf = ef
	goto R
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	if aO != 0 {
		ch = aO
		goto ex
	}
	d = 0
	e = 768
	goto a
ev:
	q6 = m.G12
	if ej != q6 {
		goto eB
	}
	q7 = m.G12
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	aO = q9
	goto r
ew:
	*(*int32)(unsafe.Add(a, uint32(W))) = jH + 1
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = q5
	goto r
eB:
	ra = m.G34
	if ej == ra {
		rb = m.G34
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, W)
		a = m.M
		aO = rd
		goto r
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[0])))
	rg = m.Env.PyObject_Format(m, W, rf)
	a = m.M
	aO = rg
	goto r
ci:
	v = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if v == 0 {
		ko = aK
		goto bm
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < j7 {
		goto by
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = j8
	if j8 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
by:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	ry = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ry)+112))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if ex == ev {
		j9 = aK
		ka = ev
		goto eC
	}
	bv = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bv != 0 {
		goto eD
	}
	j9 = 0
	ka = 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j9
	kb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kb {
		goto bz
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kc
	if kc != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	kd = 0
	rz = Fn2041(m)
	a = m.M
	if rz != 0 {
		az = kd
		aA = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ka
	ke = m.G1
	if ex != 0 {
		goto eE
	}
	kf = 20997
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke + kf
	rA = m.G26
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = m.Env.PyErr_Format(m, rB, ke+42843, b+32)
	a = m.M
	az = kd
	aA = g
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(er))) = j4 + 1
	es = er
	goto aw
eG:
	ep = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ep
	j2 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < j2 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = j2 + 1
eH:
	eq = *(*int32)(unsafe.Add(a, uint32(H)+20))
	j3 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741824 <= j3 {
		es = eq
		goto aw
	}
	er = eq
	j4 = j3
	goto av
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	if bu < 3 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	rr = m.G1
	rs = m.G26
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, rr+99663, b)
	a = m.M
	az = 0
	aA = g
	goto h
ch:
	jZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if jZ == 2 {
		goto eG
	}
	bu = jZ
	goto au
eI:
	eo = 0
	if bu < eo {
		az = eo
		aA = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bu
	j0 = m.G1
	if bu != 0 {
		goto eJ
	}
	j1 = 20997
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j0 + j1
	rv = m.G26
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, j0+42843, b+16)
	a = m.M
	az = eo
	aA = g
	goto h
eJ:
	j1 = 100125
	goto eK
eD:
	rD = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rE = Fn2042(m, rD)
	a = m.M
	if rE < 0 {
		ko = bv
		goto bm
	}
	kg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kg {
		ci = bv
		goto F
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kh
	if kh != 0 {
		ci = bv
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ci = bv
	goto F
eE:
	kf = 100125
	goto eF
cl:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn1782(m, rO)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	rP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1782(m, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1782(m, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	aK = cj
	as = bt
	goto cd
cn:
	ey = m.Env.PyObject_GetIter(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey
	km = 753
	ez = 0
	if ey == ez {
		r = km
		s = ez
		t = g
		goto f
	}
	rN = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(rN)+112))
	if kn == 0 {
		r = km
		s = ez
		t = g
		goto f
	}
	ck = -1
	au = kn
	q = g
	bx = aJ
	by = bt
	goto p
co:
	*(*int32)(unsafe.Add(a, uint32(bw))) = kk + 1
	kl = 0
	ck = kl
	au = kl
	q = g
	bx = aJ
	by = bt
	goto p
eL:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k7
	sj = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[46])))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sk = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(sk)+72))
	if k9 == k7 {
		goto eM
	}
	sl = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, eJ, k8)
	a = m.M
	cu = sl
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cu
	if cu != 0 {
		goto eO
	}
	r = 756
	s = 0
	t = q
	goto f
S:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ku = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < ku {
		goto bA
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = kv
	if kv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < kx {
		goto eP
	}
	rY = m.G5
	*(*int32)(unsafe.Add(a, uint32(rY))) = kx + 1
eP:
	if cm == 0 {
		goto T
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ky {
		goto T
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kz
	if kz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
T:
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kA {
		goto bB
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kB
	if kB != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bB:
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(kC)))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(kC))) = rZ
	co = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cn == 0 {
		goto U
	}
	kD = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kD {
		goto U
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = kE
	if kE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
U:
	if cp == 0 {
		goto V
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kF {
		goto V
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kG
	if kG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
V:
	if co == 0 {
		f = b
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kH {
		f = b
		goto b
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kI
	if kI != 0 {
		f = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	f = b
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	goto S
b8:
	cl = m.T0[au].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	if cl == 0 {
		goto eQ
	}
	kJ = cl
	cq = av
	kK = cl
	goto ca
am:
	*(*int32)(unsafe.Add(a, uint32(eE))) = ks + 1
	eF = eE
	goto an
b9:
	if kp <= av {
		goto al
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bz+av<<2+16)))
	kr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kr {
		eF = eD
		goto an
	}
	eE = eD
	ks = kr
	goto am
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cl
	kt = m.Env.PyErr_Occurred(m)
	a = m.M
	if kt == 0 {
		goto S
	}
	rV = m.G27
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = Fn1832(m, kt, rW)
	a = m.M
	if rX == 0 {
		r = 753
		s = 0
		t = q
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
cb:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto eR
	}
	r2 = m.G18
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kP, r3)
	a = m.M
	if r4 == 0 {
		goto eS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	eI = Fn1809(m, eH)
	a = m.M
	if eI != 0 {
		I = eI
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eI
	r = 754
	s = 0
	t = q
	goto f
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kK
	lc = 754
	ld = q
	goto ak
cc:
	kR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kR {
		goto bC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kS
	if kS != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bC:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kQ == 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	kT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kT {
		kU = aw
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = kT + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	kU = r6
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kU
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r7
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[47])))
	kV = 0
	w = m.Env.PyObject_VectorcallMethod(m, r9, b+64, int32(-2147483646), kV)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cs == kV {
		goto W
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kW {
		goto W
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kX
	if kX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if w != 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	ax = 755
	X = q
	goto l
bD:
	k4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < k4 {
		goto bE
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = k5
	if k5 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bE:
	k6 = 0
	if k3 == k6 {
		av = cq
		eB = k6
		goto b7
	}
	goto eL
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	kZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kZ {
		k0 = aw
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = kZ + 1
	se = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k0 = se
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	sf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = sg
	sh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = si
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cq
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ct == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k1 {
		goto X
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = k2
	if k2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 15
	o = b
	p = k0
	goto c
eV:
	sa = m.G9
	if w == sa {
		goto bF
	}
	sb = m.G10
	if w == sb {
		goto bF
	}
	sc = m.G5
	if w != sc {
		goto eX
	}
bF:
	sd = m.G9
	k3 = base.B2i32(w == sd)
	goto bD
eX:
	kY = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= kY {
		k3 = kY
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	r = 755
	s = w
	t = q
	goto f
eM:
	sm = m.Env.PyObject_GetAttr(m, eJ, k8)
	a = m.M
	cu = sm
	goto eN
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	sn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = sq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cq
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	la = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < la {
		goto Y
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lb
	if lb != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 14
	o = b
	p = cu
	goto c
g:
	lQ = 0
	ab = lQ
	ac = Z
	ad = aa
	ae = lQ
	goto o
b4:
	su = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	sv = *(*int32)(unsafe.Add(a, uint32(su)+84))
	if -1 < sv {
		goto s
	}
	if -1 < lo {
		goto s
	}
	sw = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if sw&1073741824 == 0 {
		goto s
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if sx&64 == 0 {
		goto s
	}
	lp = 1
	if Y == A {
		bB = lp
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if eK == 0 {
		goto eY
	}
	lq = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if 1 <= lq {
		goto eZ
	}
	lu = 0
e0:
	eO = lu
	goto aj
s:
	sz = m.Env.PyErr_GivenExceptionMatches(m, Y, A)
	a = m.M
	eO = sz
	goto aj
m:
	lu = bB
	goto e0
eY:
	eN = Y
e1:
	if eN == 0 {
		goto e2
	}
	lt = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if lt != A {
		eN = lt
		goto e1
	}
	bB = lp
	goto m
eZ:
	eL = eK + 16
	eM = lq + -1
e3:
	lr = *(*int32)(unsafe.Add(a, uint32(eL)))
	ls = base.B2i32(lr == A)
	if lr == A {
		bB = ls
		goto m
	}
	if eM != 0 {
		eL = eL + 4
		eM = eM + -1
		goto e3
	}
	bB = ls
	goto m
e2:
	sy = m.G21
	bB = base.B2i32(A == sy)
	goto m
b6:
	sG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sG
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	u = Fn1802(m, aQ, b+68, -2147483647)
	a = m.M
	if u == cz {
		ab = y
		ac = cz
		ad = B
		ae = aQ
		goto o
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lw {
		goto bG
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lx
	if lx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	eQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	sH = m.G14
	if eQ != sH {
		goto e4
	}
	ly = *(*int32)(unsafe.Add(a, uint32(u)))
	if ly <= 1073741823 {
		goto e5
	}
	C = u
Z:
	eS = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	lB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	sX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	sY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lD = 25
	lE = 31
	lF = 2
	lG = 7
	bC = Fn2040(m, b+64, 5, sX+sY+39, lC<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lC)>>(uint(lF)%32))&lG|(lB<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lB)>>(uint(lF)%32))&lG))
	a = m.M
	if bC != 0 {
		goto e6
	}
	ab = y
	ac = cz
	ad = B
	ae = C
	goto o
bH:
	if 1073741823 < eR {
		C = cB
		goto Z
	}
	lA = eR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lA
	if lA != 0 {
		C = cB
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	C = cB
	goto Z
e4:
	sI = m.G12
	if eQ != sI {
		goto e7
	}
	sJ = m.G12
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+44))
	sL = m.T0[sK].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cA = sL
bI:
	if cA != 0 {
		goto e8
	}
	ab = y
	ac = u
	ad = B
	ae = 0
	goto o
e5:
	lz = ly + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = lz
	cB = u
	eR = lz
	goto bH
e7:
	sM = m.G34
	if eQ == sM {
		sN = m.G34
		sO = *(*int32)(unsafe.Add(a, uint32(sN)+44))
		sP = m.T0[sO].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cA = sP
		goto bI
	}
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[0])))
	sS = m.Env.PyObject_Format(m, u, sR)
	a = m.M
	cA = sS
	goto bI
e8:
	sT = *(*int32)(unsafe.Add(a, uint32(u)))
	cB = cA
	eR = sT
	goto bH
e6:
	lH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < lH {
		goto bJ
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lI
	if lI != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bJ:
	lJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lJ {
		goto bK
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lK
	if lK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bK:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	sZ = m.G6
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	bD = Fn1802(m, s0, b+56, -2147483647)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto bL
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lN
	if lN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bL:
	if bD == 0 {
		Z = lL
		aa = B
		goto g
	}
	bE = 0
	Fn1843(m, bD, bE, bE)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lO {
		Z = bE
		aa = B
		goto g
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = lP
	if lP != 0 {
		Z = bE
		aa = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	Z = bE
	aa = B
	goto g
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var cu, nm, b, eZ, nn, no, e0, c, np, nq, g, e1, e2, nr, dn, ns int32
	var bH, e3, e4, nt, nu, nv, e5, do, a4, nw, e6, nx, e7, ny, nz, v int32
	var e8, e9, fa, fb, nA, nB, fc, fd, dp, fe, ff, fg, nC, f, fh, cv int32
	var cw, an, nD, nE, nF, nG, fi, fj, fk, fl, nH, dq, nI, bI, fm, fn int32
	var nJ, nK, nL, fo, ao, nM, fp, nN, fq, nO, nP, w, dr, fr, fs, ft int32
	var nQ, nR, fu, fv, ds, fw, fx, fy, nS, ay, dt, nT, nU, nV, nW, fz int32
	var fA, nX, fB, cx, fC, fD, fE, nY, fF, fG, nZ, n0, fH, du, fI, fJ int32
	var n1, bo, fK, fL, n2, n3, n4, n5, fM, fN, fO, fP, fQ, n6, dv, n7 int32
	var bJ, fR, fS, n8, n9, oa, fT, dw, a5, ob, fU, oc, fV, od, oe, ap int32
	var fW, fX, fY, of, og, cy, dx, fZ, f0, f1, f2, bK, f3, f4, f5, f6 int32
	var oh, cz, f7, f8, f9, ga, gb, cA, gc, gd, oi, ge, gf, oj, ok, gg int32
	var dy, gh, gi, ol, bp, gj, gk, om, on, oo, op, gl, gm, gn, gp, a6 int32
	var gq, oq, gr, or, gs, os, ot, a7, gt, gu, ou, az, gv, ov, ow, ox int32
	var gw, gx, gy, gz, gA, gB, gC, dz, gD, oy, gE, gF, a8, oz, gG, gH int32
	var oA, oB, gI, t, gJ, oC, gK, gL, gM, a9, dA, gN, gO, dB, oD, dC int32
	var aA, oE, cB, dD, gP, gQ, gR, gS, gT, bL, gU, gV, dE, oF, cC, gW int32
	var gX, gY, gZ, d, dF, g0, g1, cD, oG, dG, ba, oH, g2, dH, g3, dI int32
	var g4, oI, cE, bb, bc, g5, oJ, dJ, oK, bM, g6, g7, oL, oM, oN, g8 int32
	var dK, oO, oP, dL, dM, g9, ha, bd, oQ, hb, oR, hc, oS, oT, ah, hd int32
	var he, hf, hg, oU, hh, oV, oW, hi, bq, cF, hj, hk, br, hl, hm, cG int32
	var cH, aq, oX, oY, oZ, bN, dN, o0, hn, o1, ho, o2, o3, ai, dO, hp int32
	var hq, hr, o4, o5, hs, cI, ht, hu, dP, hv, hw, aB, o6, o7, aC, o8 int32
	var hx, o9, hy, pa, pb, dQ, hz, hA, cJ, hB, pc, pd, hC, e, dR, hD int32
	var hE, bO, hF, hG, dS, pe, pf, aD, pg, hH, ph, hI, pi, pj, dT, hJ int32
	var hK, hL, pk, hM, dU, hN, hO, cK, hP, hQ, pl, pm, pn, cL, hR, hS int32
	var po, hT, hU, pp, hV, pq, pr, cM, hW, hX, ps, pt, aE, aF, pu, hY int32
	var pv, hZ, pw, px, aj, h0, h1, py, pz, bs, bP, h2, h3, dV, dW, h4 int32
	var h5, bQ, be, cN, cO, pA, h6, h7, bR, bt, h8, pB, pC, h9, ia, ib int32
	var dX, pD, ic, cP, dY, dZ, id, ie, bf, o, p, q, ar, as, at, au int32
	var bg, aG, pE, pF, ig, pG, d0, ih, d1, ii, d2, ij, cQ, d3, ik, pH int32
	var pI, pJ, il, im, d4, pK, pL, cR, in, io, ip, iq, G, ir, is, pM int32
	var pN, it, iu, cS, iv, pO, d5, d6, iw, pP, ix, d7, iy, iz, bS, pQ int32
	var pR, pS, pT, d8, iA, iB, pU, pV, pW, cT, iC, d9, iD, ea, iE, iF int32
	var iG, eb, ec, ed, ee, iH, iI, u, ef, iJ, iK, iL, pX, pY, cU, bu int32
	var iM, pZ, p0, bT, p1, p2, iN, iO, j, H, cV, iP, p3, p4, p5, aH int32
	var iQ, p6, iR, p7, iS, p8, p9, I, iT, iU, iV, qa, qb, iW, iX, eg int32
	var iY, iZ, i0, qc, eh, i1, i2, bv, ei, qd, qe, aI, qf, i3, qg, i4 int32
	var qh, qi, ak, i5, i6, i7, qj, qk, ql, i8, i9, ej, aJ, ja, jb, jc int32
	var ek, jd, el, qm, bw, je, em, jf, jg, qn, jh, ji, bh, bU, bx, en int32
	var jj, qo, x, jk, jl, jm, jn, jo, qp, eo, qq, bV, jp, jq, qr, qs int32
	var qt, jr, av, qu, js, qv, jt, qw, qx, J, ju, jv, jw, qy, qz, jx int32
	var jy, ep, jz, jA, jB, qA, al, bW, jC, jD, jE, jF, qB, eq, qC, bX int32
	var jG, jH, qD, qE, qF, jI, aw, qG, jJ, qH, jK, qI, qJ, K, jL, jM int32
	var jN, qK, qL, jO, jP, er, jQ, jR, jS, qM, bi, jT, jU, jV, qN, qO int32
	var jW, jX, jY, qP, bY, jZ, j0, qQ, j1, j2, qR, j3, qS, qT, cW, j4 int32
	var j5, j6, es, qU, et, cX, eu, ev, j7, j8, j9, qV, qW, ka, kb, kc int32
	var ew, qX, kd, ex, cY, ey, ez, eA, l, by, cZ, bj, aK, qY, qZ, ke int32
	var q0, eB, kf, eC, kg, kh, eD, c0, eE, ki, q1, q2, q3, kj, kk, k int32
	var c1, c2, q4, q5, aL, q6, kl, q7, km, q8, q9, L, kn, ko, kp, ra int32
	var rb, kq, kr, eF, ks, kt, ku, rc, bk, eG, rd, re, aM, rf, kv, rg int32
	var kw, rh, ri, N, kx, ky, kz, rj, rk, kA, kB, eH, kC, kD, kE, rl int32
	var n, kF, kG, bz, rm, rn, aN, ro, kH, rp, kI, rq, rr, O, kJ, kK int32
	var kL, rs, rt, kM, kN, eI, kO, kP, kQ, ru, aO, rv, rw, rx, ry, kR int32
	var kS, rz, c3, kT, kU, kV, rA, rB, aP, rC, kW, rD, kX, rE, rF, P int32
	var kY, kZ, k0, rG, rH, k1, k2, eJ, k3, k4, k5, rI, bl, k6, k7, k8 int32
	var k9, rJ, rK, rL, c4, la, lb, rM, lc, ld, rN, le, rO, rP, c5, lf int32
	var lg, lh, li, lj, lk, ll, lm, ln, lo, c6, c7, c8, c9, da, lp, lq int32
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, bA, bB, bC, bD, bE int32
	var bF, lC, lD, lE, lF, bZ, b0, b1, b2, b3, b4, b5, lG, lH, lI, lJ int32
	var lK, b6, b7, b8, b9, ca, cb, cc, cd, eK, eL, lL, lM, rQ, rR, rS int32
	var rT, rU, db, lN, dc, dd, de, eM, aQ, aR, aS, aT, lO, lP, lQ, lR int32
	var lS, lT, lU, lV, lW, bG, y, z, Q, A, B, C, D, E, F, R int32
	var aU, S, df, lX, lY, lZ, l5, l6, l7, l8, l9, ma, dg, mb, mc, dh int32
	var md, me, mf, eN, eO, rV, ce, ax, mg, mh, mi, mj, rW, rX, rY, rZ int32
	var r0, eP, mk, ml, r1, r2, eQ, mm, di, mn, mo, mp, mq, cf, dj, mr int32
	var ms, eR, r3, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r4, mt, r5, eS int32
	var r6, cg, mu, mv, r7, r8, r9, mw, eT, mx, bm, sa, my, sb, mz, sc int32
	var sd, T, mA, mB, mC, mD, se, sf, mE, mF, eU, mG, mH, mI, sg, eV int32
	var mJ, mK, ch, mL, h, i, eW, eX, eY, bn, mM, am, U, V, W, r int32
	var s, X, Y, Z, aa, ab, ac, ad, ae, af, ag, dk, mN, mO, mP, mQ int32
	var dl, mR, mS, dm, mT, mU, mV, ci, cj, ck, mW, mX, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	_, _, _ = pT, pW, rU
	cu = 0
	nm = m.G0
	b = nm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eZ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eZ + 1
b8:
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[51])))
	e0 = 0
	c = Fn4053(m, no, e0, e0)
	a = m.M
	if c != 0 {
		goto b9
	}
	mM = 1082
ca:
	am = 0
	U = am
	V = l1
	W = am
	r = b
	s = cu
	X = am
	Y = c
	Z = mM
	aa = am
	ab = am
	ac = am
	ad = am
	ae = am
	af = am
	ag = am
b:
	dk = *(*int32)(unsafe.Add(a, uint32(r)+76))
	if dk == 0 {
		goto o
	}
	mN = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mN {
		goto o
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = mO
	if mO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	mP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mP {
		goto p
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mQ
	if mQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	dl = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if dl == 0 {
		goto q
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < mR {
		goto q
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = mS
	if mS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
q:
	dm = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if dm == 0 {
		goto r
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mT {
		goto r
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mU
	if mU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
r:
	mV = m.G1
	Fn4056(m, mV+56733, Z, mV+2134)
	a = m.M
	ci = U
	cj = V
	ck = W
	mW = r
	mX = 0
	cl = X
	cm = Y
	cn = aa
	co = ab
	cp = ac
	cq = ad
	cr = ae
	cs = af
	ct = ag
cb:
	if cm == 0 {
		goto s
	}
	mY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mY {
		goto s
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mZ
	if mZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
s:
	if cn == 0 {
		goto t
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < m0 {
		goto t
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = m1
	if m1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
t:
	if cl == 0 {
		goto u
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < m2 {
		goto u
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = m3
	if m3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
u:
	if ck == 0 {
		goto v
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < m4 {
		goto v
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = m5
	if m5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
v:
	if co == 0 {
		goto w
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < m6 {
		goto w
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = m7
	if m7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
w:
	if ct == 0 {
		goto x
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m8 {
		goto x
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m9
	if m9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
x:
	if cs == 0 {
		goto y
	}
	na = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < na {
		goto y
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nb
	if nb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
y:
	if cr == 0 {
		goto z
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		goto z
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nd
	if nd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
z:
	if cq == 0 {
		goto A
	}
	ne = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ne {
		goto A
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nf
	if nf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
A:
	if cp == 0 {
		goto B
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ng {
		goto B
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nh
	if nh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
B:
	if ci == 0 {
		goto C
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ni {
		goto C
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = nj
	if nj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
C:
	if cj == 0 {
		goto D
	}
	nk = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < nk {
		goto D
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nl
	if nl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
D:
	m.G0 = mW + 80
	return mX
b9:
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[52])))
	g = m.Env.PyNumber_Add(m, l0, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		mM = 1084
		goto ca
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	e2 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[53])))
	dn = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[54])))
	ns = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dn, ns)
	a = m.M
	if bH == e1 {
		goto cc
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e3 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e3 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	a4 = bH
ce:
	nw = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[55])))
	nx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if e7 == 0 {
		goto cf
	}
	ny = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, a4, e6)
	a = m.M
	v = ny
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	e8 = 1085
	if v != 0 {
		goto ch
	}
	cv = 0
	cw = e8
E:
	an = 0
	U = an
	V = l1
	W = an
	r = b
	s = cv
	X = an
	Y = c
	Z = cw
	aa = g
	ab = an
	ac = an
	ad = an
	ae = an
	af = an
	ag = an
	goto b
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	nD = m.G9
	if f == nD {
		goto ae
	}
	nE = m.G10
	if f == nE {
		goto ae
	}
	nF = m.G5
	if f != nF {
		goto cj
	}
ae:
	nG = m.G9
	fk = base.B2i32(f == nG)
ck:
	if fk == 0 {
		goto g
	}
	fl = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[53])))
	dq = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[54])))
	nI = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, nH, dq, nI)
	a = m.M
	if bI == 0 {
		goto cl
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fm {
		ao = bI
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fm + 1
	ao = bI
af:
	nM = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[55])))
	nN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if fq == 0 {
		goto cm
	}
	nO = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, ao, fp)
	a = m.M
	w = nO
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	dr = 1087
	if w == 0 {
		h = ao
		i = dr
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fr {
		goto ag
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fs
	if fs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ft + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	fu = m.Env.PyObject_VectorcallMethod(m, nR, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(w)))
	if fv < 1073741824 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ay = fu
cq:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dt
	if ay == dt {
		h = dt
		i = dr
		goto a
	}
	nT = m.G9
	if ay == nT {
		goto ah
	}
	nU = m.G10
	if ay == nU {
		goto ah
	}
	nV = m.G5
	if ay != nV {
		goto cr
	}
ah:
	nW = m.G9
	fB = base.B2i32(ay != nW)
	cx = ay
cs:
	fC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ai:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	if fB == fE {
		goto g
	}
	nY = m.G5
	if l3 == nY {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	fF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fF {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fF + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	fG = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	fH = 0
	du = m.Env.PyObject_VectorcallMethod(m, n0, b+48, int32(-2147483645), fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = du
	fI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fI {
		bo = du
		goto ak
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fJ
	if fJ != 0 {
		bo = du
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bo = n1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bo != 0 {
		goto cu
	}
	h = fH
	i = 1089
a:
	eW = 0
	eX = h
	eY = i
al:
	bn = 0
	U = eW
	V = l1
	W = bn
	r = b
	s = eX
	X = f
	Y = c
	Z = eY
	aa = g
	ab = bn
	ac = bn
	ad = bn
	ae = bn
	af = bn
	ag = bn
	goto b
cc:
	e4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e4 == 0 {
		goto am
	}
	nt = m.G18
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, e4, nu)
	a = m.M
	if nv != 0 {
		goto cv
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	cv = e5
	cw = 1085
	goto E
am:
	do = Fn4080(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = do
	if do != 0 {
		a4 = do
		goto ce
	}
	cv = 0
	cw = 1085
	goto E
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
cf:
	nz = m.Env.PyObject_GetAttr(m, a4, e6)
	a = m.M
	v = nz
	goto cg
ch:
	e9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e9 {
		goto an
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fa
	if fa != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fb + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	fc = m.Env.PyObject_VectorcallMethod(m, nB, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fd {
		f = fc
		goto cx
	}
	dp = fd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		ff = dp
		goto cy
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto ao
	}
	ff = fe
cy:
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = nC
cx:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	if f != 0 {
		goto ci
	}
	cv = fh
	cw = e8
	goto E
cj:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fi <= fj {
		fk = fj
		goto ck
	}
	h = fi
	i = 1087
	goto a
ap:
	h = 0
	i = 1087
	goto a
g:
	oi = m.G5
	if l3 == oi {
		goto aq
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ge {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ge + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	gf = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	gg = 0
	dy = m.Env.PyObject_VectorcallMethod(m, ok, b+48, int32(-2147483644), gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	gh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gh {
		bp = dy
		goto ar
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = gi
	if gi != 0 {
		bp = dy
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bp = ol
ar:
	if bp != 0 {
		goto cA
	}
	h = gg
	i = 1094
	goto a
cl:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto cB
	}
	nJ = m.G18
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fn, nK)
	a = m.M
	if nL == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fo = Fn4080(m, dq)
	a = m.M
	if fo == 0 {
		goto ap
	}
	ao = fo
	goto af
cm:
	nP = m.Env.PyObject_GetAttr(m, ao, fp)
	a = m.M
	w = nP
	goto cn
cp:
	ds = fv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ds
	if ds == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fx = ds
cD:
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fy
	if fy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ay = nS
	goto cq
cC:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fw {
		goto as
	}
	fx = fw
	goto cD
cr:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if fA < fz {
		h = fz
		i = dr
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fB = base.B2i32(fA == 0)
	cx = nX
	goto cs
aj:
	n2 = m.G9
	if l2 == n2 {
		goto at
	}
	n3 = m.G10
	if l2 == n3 {
		goto at
	}
	n4 = m.G5
	if l2 != n4 {
		goto cE
	}
at:
	n5 = m.G9
	fO = base.B2i32(l2 == n5)
cF:
	if fO != 0 {
		goto g
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fP
	fQ = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[53])))
	dv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[54])))
	n7 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, n6, dv, n7)
	a = m.M
	if bJ == fP {
		goto cG
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fR {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fR + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	a5 = bJ
cI:
	ob = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[61])))
	oc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if fV == 0 {
		goto cJ
	}
	od = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, a5, fU)
	a = m.M
	ap = od
cK:
	fW = 1091
	if ap != 0 {
		goto cL
	}
	h = 0
	i = fW
	goto a
cu:
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto au
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto aj
cE:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if fM <= fN {
		fO = fN
		goto cF
	}
	h = fM
	i = 1090
	goto a
cG:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto av
	}
	n8 = m.G18
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, fS, n9)
	a = m.M
	if oa != 0 {
		goto cM
	}
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT
	h = fT
	i = 1091
	goto a
av:
	dw = Fn4080(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	if dw != 0 {
		a5 = dw
		goto cI
	}
	h = 0
	i = 1091
	goto a
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
cJ:
	oe = m.Env.PyObject_GetAttr(m, a5, fU)
	a = m.M
	ap = oe
	goto cK
cL:
	fX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fX {
		goto aw
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fY
	if fY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	of = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	og = m.G23
	if of == og {
		goto cN
	}
	bK = ap
	f3 = 0
	f4 = b + 52
	f5 = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f3
	f6 = 0
	oh = Fn4081(m, bK, f4, f5, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oh
	cz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cz == f6 {
		goto F
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f7 {
		goto F
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = f8
	if f8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
F:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ga {
		goto ax
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gb
	if gb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cA == 0 {
		h = f9
		i = fW
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gc {
		goto ay
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gd
	if gd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto g
cN:
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	dx = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fZ + 1
cP:
	f0 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < f0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = f0 + 1
cQ:
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	bK = dx
	f3 = cy
	f4 = b + 48
	f5 = 2
	goto cO
aq:
	om = m.G9
	if l2 == om {
		goto aA
	}
	on = m.G10
	if l2 == on {
		goto aA
	}
	oo = m.G5
	if l2 != oo {
		goto cR
	}
aA:
	op = m.G9
	gn = base.B2i32(l2 == op)
cS:
	gp = 0
	if gn == gp {
		goto cT
	}
	a6 = 0
	aV = gp
	aW = l1
	aX = a6
	aY = a6
	aZ = a6
	a0 = a6
	a1 = a6
	a2 = a6
	a3 = a6
h:
	r4 = m.G5
	if l4 != r4 {
		goto cU
	}
	ch = g
cV:
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = mL + 1
cW:
	ci = aV
	cj = aW
	ck = aX
	mW = b
	mX = ch
	cl = f
	cm = c
	cn = ch
	co = aY
	cp = aZ
	cq = a0
	cr = a1
	cs = a2
	ct = a3
	goto cb
cA:
	gj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gj {
		goto aB
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gk
	if gk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto aq
cR:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if gl <= gm {
		gn = gm
		goto cS
	}
	h = gl
	i = 1097
	goto a
cT:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gq + 1
cX:
	oq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[62])))
	or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gs == 0 {
		goto cY
	}
	os = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	a7 = os
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	gt = 0
	if a7 != 0 {
		goto c0
	}
	eW = gt
	eX = c
	eY = 1099
	goto al
cY:
	ot = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	a7 = ot
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	gu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ou
	az = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	if az == 0 {
		gD = c
		goto c1
	}
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gv + 1
c2:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[65])))
	ox = m.Env.PyObject_VectorcallMethod(m, ow, b+48, int32(-2147483645), az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ox
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto aD
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aD:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gB {
		goto aE
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gC
	if gC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dz != 0 {
		goto c3
	}
	gD = gA
c1:
	eW = gt
	eX = gD
	eY = 1098
	goto al
c3:
	oy = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[66])))
	a8 = m.Env.X_PyType_Lookup(m, gE, gF)
	a = m.M
	if a8 == 0 {
		goto c4
	}
	oz = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(oz)+136))
	if gG != 0 {
		goto c5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		t = a8
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gH + 1
	t = a8
aF:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gJ
	oC = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[67])))
	a9 = m.Env.X_PyType_Lookup(m, gL, gM)
	a = m.M
	if a9 == gJ {
		goto c6
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(dA)+136))
	if gN != 0 {
		goto c7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gO {
		dC = dA
		aA = a9
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gO + 1
	dC = dA
	aA = a9
aG:
	oE = m.G23
	if dC == oE {
		goto c8
	}
	gT = 0
	bL = aA
	gU = b + 52
	gV = -2147483648
c9:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	oF = Fn4081(m, bL, gU, gV, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cC == dE {
		goto G
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gW {
		goto G
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gX
	if gX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gY {
		goto aH
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gZ
	if gZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aH:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d == 0 {
		goto H
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g0 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < g0 {
		goto aI
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = g1
	if g1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	cD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(cD)+92))
	dG = oG
da:
	ba = *(*int32)(unsafe.Add(a, uint32(dG)))
	if ba == 0 {
		goto db
	}
	oH = m.G5
	if ba != oH {
		goto dc
	}
db:
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if g2 != 0 {
		dG = g2
		goto da
	}
	dH = 0
	cE = dH
	bb = dH
	bc = dH
dd:
	g5 = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[53])))
	dJ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[54])))
	oK = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, dJ, oK)
	a = m.M
	if bM == 0 {
		goto de
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	bd = bM
dg:
	oQ = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[55])))
	oR = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hc == 0 {
		goto dh
	}
	oS = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, bd, hb)
	a = m.M
	ah = oS
di:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	hd = 1100
	if ah != 0 {
		goto dj
	}
	cG = 0
	cH = hd
I:
	aq = 0
	y = aq
	z = l1
	Q = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	R = cG
	aU = cH
	S = aq
d:
	df = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if df == 0 {
		goto J
	}
	lX = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < lX {
		goto J
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lY
	if lY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
J:
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lZ
	if Q == lZ {
		goto K
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l5 {
		goto K
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l6
	if l6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	if R == 0 {
		goto L
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l7 {
		goto L
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l8
	if l8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	if S == 0 {
		goto M
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < l9 {
		goto M
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ma
	if ma != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
M:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dg == 0 {
		goto N
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mb {
		goto N
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mc
	if mc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
N:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dh == 0 {
		goto O
	}
	md = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < md {
		goto O
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = me
	if me != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
O:
	mf = m.G1
	Fn4056(m, mf+56733, aU, mf+2134)
	a = m.M
	Fn4057(m, cD, b+72, b+68, b+76)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	rV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rV
	ce = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if ce == 0 {
		goto P
	}
	ax = Fn4073(m, t, ce, 0)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < mg {
		goto aJ
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = mh
	if mh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aJ:
	mi = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mi {
		goto aK
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mj
	if mj != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aK:
	if ax == 0 {
		goto P
	}
	rW = m.G9
	if ax == rW {
		goto aL
	}
	rX = m.G10
	if ax == rX {
		goto aL
	}
	rY = m.G5
	if ax != rY {
		goto dk
	}
aL:
	rZ = m.G9
	eP = base.B2i32(ax == rZ)
dl:
	mk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mk {
		goto aM
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ml
	if ml != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if eP < 0 {
		goto P
	}
	if eP != 0 {
		goto dm
	}
	r1 = m.Env.PyThreadState_Get(m)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4101(m, r1, eN, eO, r2)
	a = m.M
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
P:
	mm = *(*int32)(unsafe.Add(a, uint32(cD)+92))
	di = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = cE
	if di == 0 {
		goto Q
	}
	mn = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mn {
		goto Q
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mo
	if mo != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
Q:
	if bb == 0 {
		goto R
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mp {
		goto R
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mq
	if mq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
R:
	cf = 0
	dj = 1098
	if bc == cf {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mr {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ms
	if ms != 0 {
		U = y
		V = z
		W = d
		r = b
		s = cf
		X = f
		Y = c
		Z = dj
		aa = g
		ab = A
		ac = B
		ad = C
		ae = D
		af = E
		ag = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	U = y
	V = z
	W = d
	r = b
	s = cf
	X = f
	Y = c
	Z = dj
	aa = g
	ab = A
	ac = B
	ad = C
	ae = D
	af = E
	ag = F
	goto b
aN:
	h = 0
	i = 1098
	goto a
c5:
	gI = m.T0[gG].(func(*base.Module, int32, int32, int32) int32)(m, a8, dz, gE)
	a = m.M
	if gI != 0 {
		t = gI
		goto aF
	}
	goto aN
c4:
	oA = m.G4
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	m.Env.PyErr_SetObject(m, oB, gF)
	a = m.M
	goto aN
dn:
	oX = m.G5
	if l4 != oX {
		goto do
	}
	aB = l1
S:
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[54])))
	aC = Fn4060(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	if aC == 0 {
		eM = br
		goto T
	}
	o8 = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[55])))
	o9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if hy == 0 {
		goto dp
	}
	pa = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, aC, hx)
	a = m.M
	dQ = pa
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dQ
	if dQ == 0 {
		eM = br
		goto T
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hz {
		goto aO
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hA
	if hA != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hB = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hB {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hB + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[68])))
	hC = 0
	e = m.Env.PyObject_VectorcallMethod(m, pd, b+48, int32(-2147483646), hC)
	a = m.M
	Fn4038(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hC
	dR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hD = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hD {
		goto aP
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = hE
	if hE != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aP:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	if e == bO {
		eM = bO
		goto T
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	dS = 1104
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[54])))
	aD = Fn4060(m, pf)
	a = m.M
	if aD == 0 {
		aR = e
		aS = bO
		aT = dS
		goto c
	}
	pg = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[69])))
	ph = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if hI == 0 {
		goto ds
	}
	pi = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, aD, hH)
	a = m.M
	dT = pi
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dT
	if dT != 0 {
		goto du
	}
	lS = e
	lT = 0
	lU = bO
	lV = dS
	lW = aD
dv:
	bG = 0
	y = bG
	z = lS
	Q = lT
	A = bq
	B = bG
	C = bG
	D = bG
	E = bG
	F = bG
	R = lU
	aU = lV
	S = lW
	goto d
H:
	dL = 0
	dM = 1098
	g9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g9 {
		h = dL
		i = dM
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ha
	if ha != 0 {
		h = dL
		i = dM
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = dL
	i = dM
	goto a
c6:
	oO = m.G4
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	m.Env.PyErr_SetObject(m, oP, gM)
	a = m.M
	goto H
c7:
	dB = m.T0[gN].(func(*base.Module, int32, int32, int32) int32)(m, a9, gK, gL)
	a = m.M
	if dB == 0 {
		goto H
	}
	oD = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	dC = oD
	aA = dB
	goto aG
c8:
	cB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	dD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gP {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gP + 1
dw:
	gQ = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < gQ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = gQ + 1
dx:
	gR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gR {
		goto aR
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gS
	if gS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aR:
	gT = cB
	bL = dD
	gU = b + 48
	gV = 1
	goto c9
dc:
	g3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = g3 + 1
dy:
	dI = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g4 + 1
dz:
	oI = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	cE = ba
	bb = dI
	bc = oI
	goto dd
de:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto aS
	}
	oL = m.G18
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, g7, oM)
	a = m.M
	if oN != 0 {
		goto dA
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g8
	cG = g8
	cH = 1100
	goto I
aS:
	dK = Fn4080(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK
	if dK != 0 {
		bd = dK
		goto dg
	}
	cG = 0
	cH = 1100
	goto I
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
dh:
	oT = m.Env.PyObject_GetAttr(m, bd, hb)
	a = m.M
	ah = oT
	goto di
dj:
	he = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < he {
		goto aT
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hf
	if hf != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	hg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hg {
		hh = ah
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hg + 1
	oU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hh = oU
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hh
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[68])))
	hi = 0
	bq = m.Env.PyObject_VectorcallMethod(m, oW, b+48, int32(-2147483646), hi)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cF == hi {
		goto U
	}
	hj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hj {
		goto U
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = hk
	if hk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
U:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	hl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hl {
		goto aU
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hm
	if hm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if bq != 0 {
		goto dn
	}
	cG = br
	cH = hd
	goto I
aV:
	lS = lO
	lT = lP
	lU = lQ
	lV = lR
	lW = 0
	goto dv
c:
	lO = aR
	lP = 0
	lQ = aS
	lR = aT
	goto aV
T:
	aQ = 0
	y = aQ
	z = aB
	Q = aQ
	A = bq
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = aQ
	R = eM
	aU = 1103
	S = aQ
	goto d
i:
	lO = dc
	lP = dd
	lQ = 0
	lR = de
	goto aV
do:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[54])))
	bN = Fn4060(m, oZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	dN = 1102
	if bN == 0 {
		aR = l1
		aS = br
		aT = dN
		goto c
	}
	o0 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[55])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if ho == 0 {
		goto dC
	}
	o2 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, bN, hn)
	a = m.M
	ai = o2
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai == 0 {
		aR = l1
		aS = br
		aT = dN
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hp = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hp {
		goto aW
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = hq
	if hq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hr {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[70])))
	hs = 0
	cI = m.Env.PyObject_VectorcallMethod(m, o5, b+48, int32(-2147483645), hs)
	a = m.M
	Fn4038(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ht {
		goto aX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hu
	if hu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aX:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dP
	if cI == dP {
		dc = l1
		dd = dP
		de = dN
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hv {
		aB = cI
		goto S
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hw
	if hw != 0 {
		aB = cI
		goto S
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aB = cI
	goto S
dC:
	o3 = m.Env.PyObject_GetAttr(m, bN, hn)
	a = m.M
	ai = o3
	goto dD
dp:
	pb = m.Env.PyObject_GetAttr(m, aC, hx)
	a = m.M
	dQ = pb
	goto dq
ds:
	pj = m.Env.PyObject_GetAttr(m, aD, hH)
	a = m.M
	dT = pj
	goto dt
du:
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hJ {
		goto aY
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hK
	if hK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aY:
	hL = 0
	pk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hM = Fn4240(m, bq, pk)
	a = m.M
	if hM < hL {
		dc = e
		dd = hL
		de = dS
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hN {
		goto aZ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = hO
	if hO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aZ:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	if hM == cK {
		goto V
	}
	hP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hP {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hP + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	hQ = 0
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[71])))
	pn = m.Env.PyObject_VectorcallMethod(m, pm, b+48, int32(-2147483645), hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pn
	Fn4038(m, d)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cL != 0 {
		goto dG
	}
	aR = e
	aS = hQ
	aT = 1105
	goto c
V:
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[54])))
	aE = Fn4060(m, pt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = 1108
	if aE == 0 {
		dc = e
		dd = cK
		de = aF
		goto i
	}
	pu = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[72])))
	pv = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if hZ == 0 {
		goto dH
	}
	pw = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, aE, hY)
	a = m.M
	aj = pw
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	if aj == 0 {
		dc = e
		dd = cK
		de = aF
		goto i
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	py = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	pz = m.G23
	if py == pz {
		goto dJ
	}
	bQ = 0
	be = aj
	cN = b + 52
	cO = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	pA = Fn4081(m, be, cN, cO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	Fn4038(m, bQ)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h6 {
		goto a1
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = h7
	if h7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bt == bR {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	pB = m.G31
	if h8 == pB {
		goto dK
	}
	pC = m.G32
	if h8 != pC {
		goto dL
	}
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	h9 = 0
	ia = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ia {
		cP = h9
		dY = h9
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ia + 1
	ib = 0
	cP = ib
	dY = ib
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	id = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < id {
		goto a3
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ie
	if ie != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a3:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	o = bf
	p = bq
	q = bf
	ar = bf
	as = bf
	at = bf
	au = bf
	bg = dY
dM:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP != 0 {
		goto dN
	}
	pE = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	pF = m.G31
	ig = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if pE != pF {
		goto dO
	}
	if ig <= bg {
		goto j
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(pG+bg<<2)))
	ih = *(*int32)(unsafe.Add(a, uint32(d0)))
	if ih < 1073741824 {
		d2 = d0
		ij = ih
		goto a4
	}
	cQ = d0
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cQ
	G = cQ
	ir = bg + 1
dP:
	is = *(*int32)(unsafe.Add(a, uint32(G)+4))
	pM = m.G32
	if is == pM {
		goto dQ
	}
	pN = m.G31
	if is != pN {
		goto dR
	}
	it = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if it != 3 {
		bS = it
		goto a6
	}
	iu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(iu)))
	iv = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iv {
		d5 = iu
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iv + 1
	pO = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d5 = pO
dS:
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < iw {
		ix = d5
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = iw + 1
	pP = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ix = pP
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(ix)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(d7)))
	if iy <= 1073741823 {
		iF = iy
		iG = cS
		eb = d7
		goto a7
	}
	ec = cS
	ed = d7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iH {
		goto a9
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = iI
	if iI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j = ec
	H = ed
X:
	Fn4038(m, au)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4038(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4038(m, as)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iP {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iP + 1
dU:
	Fn4038(m, ar)
	a = m.M
	p3 = m.G5
	if l4 == p3 {
		bv = j
		goto dV
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[54])))
	aH = Fn4060(m, p5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	iQ = 0
	if aH == iQ {
		goto Y
	}
	p6 = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[55])))
	p7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if iS == 0 {
		goto dW
	}
	p8 = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, aH, iR)
	a = m.M
	I = p8
dX:
	if I == 0 {
		goto Y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto ba
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iV {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = iV + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	iW = m.Env.PyObject_VectorcallMethod(m, qb, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iX {
		eh = iW
		goto dZ
	}
	eg = iX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		iZ = eg
		goto d0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		goto bb
	}
	iZ = iY
d0:
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i0
	if i0 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bb:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eh = qc
dZ:
	if eh == 0 {
		goto Y
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i1 {
		goto bc
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i2
	if i2 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bv = eh
dV:
	ei = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[54])))
	aI = Fn4060(m, qe)
	a = m.M
	if aI == ei {
		lG = ei
		goto bd
	}
	qf = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[55])))
	qg = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(qg)+72))
	if i4 == 0 {
		goto d1
	}
	qh = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, aI, i3)
	a = m.M
	ak = qh
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	if ak != 0 {
		goto d3
	}
	lH = aI
	lI = ei
	lJ = 1112
d4:
	b6 = o
	b7 = lH
	b8 = p
	b9 = q
	ca = bv
	cb = lI
	cc = lJ
	cd = 0
k:
	y = b6
	z = e
	Q = b7
	A = b8
	B = b9
	C = ca
	D = H
	E = cV
	F = j
	R = cb
	aU = cc
	S = cd
	goto d
dG:
	hR = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hR {
		goto be
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hS
	if hS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	po = m.G5
	if l3 == po {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < hT {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hT + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	hU = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pp
	hV = 0
	pq = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[58])))
	pr = m.Env.PyObject_VectorcallMethod(m, pq, b+48, int32(-2147483645), hV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pr
	Fn4038(m, l3)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cM == 0 {
		aR = e
		aS = hV
		aT = 1107
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hW {
		goto bf
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hX
	if hX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto V
dH:
	px = m.Env.PyObject_GetAttr(m, aE, hY)
	a = m.M
	aj = px
	goto dI
dJ:
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = h2 + 1
d6:
	h3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h3 + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	dV = 2
	dW = b + 48
	h4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h4 {
		bQ = bP
		be = bs
		cN = dW
		cO = dV
		goto W
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h5
	if h5 != 0 {
		bQ = bP
		be = bs
		cN = dW
		cO = dV
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	bQ = bP
	be = bs
	cN = dW
	cO = dV
	goto W
dL:
	dX = m.Env.PyObject_GetIter(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dX
	if dX == 0 {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	pD = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pD)+112))
	if ic == 0 {
		aR = e
		aS = bR
		aT = aF
		goto c
	}
	cP = ic
	dY = -1
	goto a2
l:
	lN = 0
	y = o
	z = e
	Q = lN
	A = p
	B = q
	C = ar
	D = as
	E = at
	F = au
	R = db
	aU = aF
	S = lN
	goto d
bg:
	db = 0
	goto l
Z:
	lL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < lL {
		goto bh
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lM
	if lM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bh:
	rQ = Fn4270(m)
	a = m.M
	if rQ != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eK
	rR = m.G1
	rS = m.G26
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, rR+42843, b+32)
	a = m.M
d8:
	y = o
	z = e
	Q = 0
	A = p
	B = q
	C = ar
	D = as
	E = at
	F = au
	R = 0
	aU = aF
	S = bu
	goto d
Y:
	lK = 0
	b6 = o
	b7 = lK
	b8 = p
	b9 = q
	ca = j
	cb = iQ
	cc = 1111
	cd = lK
	goto k
bd:
	lH = 0
	lI = lG
	lJ = 1112
	goto d4
f:
	b6 = bZ
	b7 = b0
	b8 = b1
	b9 = b2
	ca = aJ
	cb = b3
	cc = b4
	cd = b5
	goto k
bi:
	bZ = bx
	b0 = lD
	b1 = bh
	b2 = x
	b3 = lE
	b4 = lF
	b5 = 0
	goto f
bj:
	lD = 0
	lE = lC
	lF = 1114
	goto bi
bk:
	lC = 0
	goto bj
e:
	bZ = bA
	b0 = bB
	b1 = bC
	b2 = bD
	b3 = bE
	b4 = bF
	b5 = 0
	goto f
bl:
	bA = lx
	bB = 0
	bC = ly
	bD = lz
	bE = lA
	bF = lB
	goto e
aa:
	lx = al
	ly = bh
	lz = x
	lA = bW
	lB = 1115
	goto bl
bm:
	y = lq
	z = e
	Q = lr
	A = lw
	B = ls
	C = aJ
	D = H
	E = cV
	F = j
	R = lt
	aU = lu
	S = lv
	goto d
m:
	lp = 0
	lq = c6
	lr = lp
	ls = c7
	lt = c8
	lu = c9
	lv = lp
	lw = da
	goto bm
bn:
	lo = 0
	lq = et
	lr = lo
	ls = eu
	lt = lo
	lu = 1119
	lv = el
	lw = ev
	goto bm
bo:
	bA = by
	bB = c2
	bC = l
	bD = k
	bE = 0
	bF = 1120
	goto e
bp:
	ln = 0
	b6 = lj
	b7 = ln
	b8 = lk
	b9 = ll
	ca = aJ
	cb = ln
	cc = lm
	cd = el
	goto k
bq:
	bZ = bk
	b0 = lh
	b1 = l
	b2 = k
	b3 = eG
	b4 = li
	b5 = 0
	goto f
br:
	lh = 0
	li = 1121
	goto bq
bs:
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = 0
	bF = 1122
	goto e
d9:
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = 0
	bF = 1123
	goto e
j:
	il = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < il {
		goto bt
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = im
	if im != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bt:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d4
	Fn4038(m, bb)
	a = m.M
	Fn4038(m, cE)
	a = m.M
	Fn4038(m, bc)
	a = m.M
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[75])))
	cR = Fn4073(m, t, pL, d4)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < in {
		goto bu
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = io
	if io != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bu:
	if cR != 0 {
		goto ea
	}
	U = o
	V = e
	W = d
	r = b
	s = d4
	X = f
	Y = c
	Z = 1098
	aa = g
	ab = p
	ac = q
	ad = ar
	ae = as
	af = at
	ag = au
	goto b
dN:
	d3 = m.T0[cP].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	if d3 != 0 {
		G = d3
		ir = bg
		goto dP
	}
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto j
	}
	pH = m.G27
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = Fn4100(m, ik, pI)
	a = m.M
	if pJ == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
a4:
	*(*int32)(unsafe.Add(a, uint32(d2))) = ij + 1
	cQ = d2
	goto a5
dO:
	if ig <= bg {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aG+bg<<2+16)))
	ii = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ii {
		cQ = d1
		goto a5
	}
	d2 = d1
	ij = ii
	goto a4
ea:
	ip = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ip {
		aV = o
		aW = e
		aX = d
		aY = p
		aZ = q
		a0 = ar
		a1 = as
		a2 = at
		a3 = au
		goto h
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = iq
	if iq != 0 {
		aV = o
		aW = e
		aX = d
		aY = p
		aZ = q
		a0 = ar
		a1 = as
		a2 = at
		a3 = au
		goto h
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	aV = o
	aW = e
	aX = d
	aY = p
	aZ = q
	a0 = ar
	a1 = as
	a2 = at
	a3 = au
	goto h
dR:
	u = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if u == 0 {
		goto bg
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iJ {
		goto bv
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = iK
	if iK != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
bv:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iL
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(pY)+112))
	bu = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bu != 0 {
		goto eb
	}
	eK = pX + 20997
	eL = iL
	goto Z
a7:
	*(*int32)(unsafe.Add(a, uint32(eb))) = iF + 1
	ec = iG
	ed = eb
	goto a8
ec:
	cT = *(*int32)(unsafe.Add(a, uint32(G)+16))
	iC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iC {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = iC + 1
ed:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d9
	iD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iD {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iD + 1
ee:
	ea = *(*int32)(unsafe.Add(a, uint32(G)+24))
	iE = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= iE {
		ec = cT
		ed = ea
		goto a8
	}
	iF = iE
	iG = cT
	eb = ea
	goto a7
a6:
	if bS < 4 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	pQ = m.G1
	pR = m.G26
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, pQ+99663, b)
	a = m.M
	db = 0
	goto l
dQ:
	iz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if iz == 3 {
		goto ec
	}
	bS = iz
	goto a6
ef:
	d8 = 0
	if bS < d8 {
		db = d8
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS
	iA = m.G1
	if bS == 1 {
		goto eg
	}
	iB = 20997
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + iB
	pU = m.G26
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, iA+42843, b+16)
	a = m.M
	db = d8
	goto l
eg:
	iB = 100125
	goto eh
eb:
	iM = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	pZ = m.G1
	if iM == 0 {
		eK = pZ + 100125
		eL = 1
		goto Z
	}
	p0 = m.G1
	bT = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bT == 0 {
		eK = p0 + 20997
		eL = 2
		goto Z
	}
	p1 = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	p2 = Fn4269(m, p1, 3)
	a = m.M
	if !(0 <= p2) {
		y = o
		z = e
		Q = bT
		A = p
		B = q
		C = ar
		D = as
		E = at
		F = au
		R = u
		aU = aF
		S = bu
		goto d
	}
	iN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iN {
		j = bu
		H = bT
		goto X
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iO
	if iO != 0 {
		j = bu
		H = bT
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = bu
	H = bT
	goto X
dW:
	p9 = m.Env.PyObject_GetAttr(m, aH, iR)
	a = m.M
	I = p9
	goto dX
d1:
	qi = m.Env.PyObject_GetAttr(m, aI, i3)
	a = m.M
	ak = qi
	goto d2
d3:
	i5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i5 {
		goto bw
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i6
	if i6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bw:
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i7 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = i7 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[68])))
	ql = m.Env.PyObject_VectorcallMethod(m, qk, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ql
	Fn4038(m, ak)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i8 {
		goto bx
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i9
	if i9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bx:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ej
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aJ == ej {
		lG = ej
		goto bd
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ja {
		goto by
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = jb
	if jb != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
by:
	jc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jc
	ek = m.Env.PySequence_List(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ek
	if ek == 0 {
		jd = 0
		b6 = o
		b7 = jd
		b8 = p
		b9 = q
		ca = aJ
		cb = jc
		cc = 1113
		cd = jd
		goto k
	}
	el = 0
	qm = m.Env.PyList_Sort(m, ek)
	a = m.M
	if !(el <= qm) {
		lj = o
		lk = p
		ll = q
		lm = 1113
		goto bp
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	je = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < je {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = je + 1
	em = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < jf {
		goto ab
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = jg
	if jg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if 1 <= qn {
		goto ej
	}
	et = o
	cX = bw
	eu = q
	ev = p
ek:
	j7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < j7 {
		goto bz
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = j8
	if j8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	qV = m.G31
	if j9 == qV {
		goto el
	}
	qW = m.G32
	if j9 != qW {
		goto em
	}
el:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ka = 0
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		ex = ka
		cY = ka
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kb + 1
	kc = 0
	ex = kc
	cY = kc
bA:
	ey = et
	ez = eu
	eA = ex
	l = ev
bB:
	by = ey
	cZ = ez
	bj = eA
en:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cY != 0 {
		goto eo
	}
	qY = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qZ = m.G31
	ke = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if qY != qZ {
		goto ep
	}
	if ke <= bj {
		goto n
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(q0+bj<<2)))
	kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	if kf < 1073741824 {
		kh = kf
		eD = eB
		goto bC
	}
	c0 = eB
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c0
	k = c0
	c1 = bj + 1
eq:
	Fn4038(m, cZ)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[54])))
	aL = Fn4060(m, q5)
	a = m.M
	if aL == c2 {
		goto bo
	}
	q6 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[55])))
	q7 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	km = *(*int32)(unsafe.Add(a, uint32(q7)+72))
	if km == 0 {
		goto er
	}
	q8 = m.T0[km].(func(*base.Module, int32, int32) int32)(m, aL, kl)
	a = m.M
	L = q8
es:
	if L != 0 {
		goto et
	}
	bA = by
	bB = c2
	bC = l
	bD = k
	bE = aL
	bF = 1120
	goto e
ej:
	jh = 0
	ji = bw
	bh = p
	bU = q
	bx = o
	en = jh
	jj = jh
eu:
	qo = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	x = *(*int32)(unsafe.Add(a, uint32(qo+en)))
	jk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jk {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jk + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if bU == 0 {
		goto ac
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jl {
		goto ac
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jm
	if jm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ac:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jn
	jo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[53])))
	eo = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[54])))
	qq = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qp, eo, qq)
	a = m.M
	if bV == jn {
		goto ew
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jp {
		av = bV
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = jp + 1
	av = bV
bE:
	qu = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[55])))
	qv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if jt == 0 {
		goto ex
	}
	qw = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, av, js)
	a = m.M
	J = qw
ey:
	if J != 0 {
		goto ez
	}
	lD = av
	lE = 0
	lF = 1114
	goto bi
eA:
	et = al
	cX = es
	eu = x
	ev = bi
	goto ek
ew:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto eB
	}
	qr = m.G18
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_GivenExceptionMatches(m, jq, qs)
	a = m.M
	if qt == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	jr = Fn4080(m, eo)
	a = m.M
	if jr == 0 {
		goto bk
	}
	av = jr
	goto bE
ex:
	qx = m.Env.PyObject_GetAttr(m, av, js)
	a = m.M
	J = qx
	goto ey
ez:
	ju = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ju {
		goto bF
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jv
	if jv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bF:
	jw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jw {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = jw + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	jx = m.Env.PyObject_VectorcallMethod(m, qz, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jy {
		al = jx
		goto eD
	}
	ep = jy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ep
	if ep != 0 {
		jA = ep
		goto eE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jz {
		goto bG
	}
	jA = jz
eE:
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jB
	if jB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bG:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = qA
eD:
	bW = 0
	if al == bW {
		lC = bW
		goto bj
	}
	if bx == 0 {
		goto ad
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jC {
		goto ad
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jD
	if jD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jE
	jF = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[53])))
	eq = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[54])))
	qC = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, qB, eq, qC)
	a = m.M
	if bX == jE {
		goto eF
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jG {
		aw = bX
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jG + 1
	aw = bX
bH:
	qG = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[55])))
	qH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if jK == 0 {
		goto eG
	}
	qI = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, aw, jJ)
	a = m.M
	K = qI
eH:
	if K != 0 {
		goto eI
	}
	bZ = al
	b0 = 0
	b1 = bh
	b2 = x
	b3 = bW
	b4 = 1115
	b5 = aw
	goto f
eF:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto eJ
	}
	qD = m.G18
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, jH, qE)
	a = m.M
	if qF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	jI = Fn4080(m, eq)
	a = m.M
	if jI == 0 {
		goto aa
	}
	aw = jI
	goto bH
eG:
	qJ = m.Env.PyObject_GetAttr(m, aw, jJ)
	a = m.M
	K = qJ
	goto eH
eI:
	jL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jL {
		goto bI
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jM
	if jM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bI:
	jN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jN {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = jN + 1
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	jO = m.Env.PyObject_VectorcallMethod(m, qL, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jP {
		bi = jO
		goto eL
	}
	er = jP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = er
	if er != 0 {
		jR = er
		goto eM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jQ {
		goto bJ
	}
	jR = jQ
eM:
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jS
	if jS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bi = qM
eL:
	if bi == 0 {
		goto aa
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jT {
		goto bK
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jU
	if jU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jV + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	jW = m.Env.PyObject_VectorcallMethod(m, qO, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jX {
		bY = jW
		goto eO
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jY
	if jY != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eP:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bY = qP
eO:
	if bY == 0 {
		c6 = al
		c7 = x
		c8 = bW
		c9 = 1116
		da = bi
		goto m
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jZ {
		goto bL
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = j0
	if j0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qQ = m.G5
	if l3 == qQ {
		goto bM
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j1 {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j1 + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	j2 = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qR
	j3 = 0
	qS = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[58])))
	qT = m.Env.PyObject_VectorcallMethod(m, qS, b+48, int32(-2147483645), j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qT
	Fn4038(m, l3)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cW != 0 {
		goto eR
	}
	c6 = al
	c7 = x
	c8 = j3
	c9 = 1118
	da = bi
	goto m
bM:
	j6 = jj + 1
	es = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qU = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if j6 < qU {
		ji = es
		bh = bi
		bU = x
		bx = al
		en = en + 4
		jj = j6
		goto eu
	}
	goto eA
eR:
	j4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j4 {
		goto bN
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = j5
	if j5 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto bM
em:
	ew = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ew
	if ew == 0 {
		goto bn
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(qX)+112))
	if kd == 0 {
		goto bn
	}
	ex = -1
	cY = kd
	goto bA
eS:
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[54])))
	aP = Fn4060(m, rB)
	a = m.M
	if aP == 0 {
		goto bO
	}
	rC = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[55])))
	rD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(rD)+72))
	if kX == 0 {
		goto eT
	}
	rE = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, aP, kW)
	a = m.M
	P = rE
eU:
	if P != 0 {
		goto eV
	}
	bA = n
	bB = bz
	bC = l
	bD = k
	bE = aP
	bF = 1123
	goto e
n:
	kj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kj {
		goto bP
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kk
	if kk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o = by
	p = l
	q = cZ
	ar = aJ
	as = H
	at = cV
	au = j
	bg = ir
	goto dM
eo:
	eE = m.T0[cY].(func(*base.Module, int32) int32)(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eE
	if eE != 0 {
		k = eE
		c1 = bj
		goto eq
	}
	ki = m.Env.PyErr_Occurred(m)
	a = m.M
	if ki == 0 {
		goto n
	}
	q1 = m.G27
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = Fn4100(m, ki, q2)
	a = m.M
	if q3 != 0 {
		goto eW
	}
	lj = by
	lk = l
	ll = cZ
	lm = 1119
	goto bp
bC:
	*(*int32)(unsafe.Add(a, uint32(eD))) = kh + 1
	c0 = eD
	goto bD
ep:
	if ke <= bj {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aK+bj<<2+16)))
	kg = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kg {
		c0 = eC
		goto bD
	}
	kh = kg
	eD = eC
	goto bC
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
er:
	q9 = m.Env.PyObject_GetAttr(m, aL, kl)
	a = m.M
	L = q9
	goto es
et:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kn {
		goto bQ
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ko
	if ko != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	kp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kp {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = kp + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L
	kq = m.Env.PyObject_VectorcallMethod(m, rb, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kr {
		bk = kq
		goto eY
	}
	eF = kr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eF
	if eF != 0 {
		kt = eF
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ks {
		goto bR
	}
	kt = ks
eZ:
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ku
	if ku != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bR:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bk = rc
eY:
	if bk == 0 {
		goto bo
	}
	Fn4038(m, by)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[54])))
	aM = Fn4060(m, re)
	a = m.M
	if aM == eG {
		goto br
	}
	rf = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[55])))
	rg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(rg)+72))
	if kw == 0 {
		goto e0
	}
	rh = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, aM, kv)
	a = m.M
	N = rh
e1:
	if N != 0 {
		goto e2
	}
	lh = aM
	li = 1121
	goto bq
e0:
	ri = m.Env.PyObject_GetAttr(m, aM, kv)
	a = m.M
	N = ri
	goto e1
e2:
	kx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kx {
		goto bS
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ky
	if ky != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bS:
	kz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kz {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = kz + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bk
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	kA = m.Env.PyObject_VectorcallMethod(m, rk, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kB {
		n = kA
		goto e4
	}
	eH = kB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eH
	if eH != 0 {
		kD = eH
		goto e5
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kC {
		goto bT
	}
	kD = kC
e5:
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kE
	if kE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bT:
	rl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = rl
e4:
	if n == 0 {
		goto br
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto bU
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bU:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[54])))
	aN = Fn4060(m, rn)
	a = m.M
	if aN == bz {
		goto bs
	}
	ro = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[55])))
	rp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(rp)+72))
	if kI == 0 {
		goto e6
	}
	rq = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, aN, kH)
	a = m.M
	O = rq
e7:
	if O != 0 {
		goto e8
	}
	bZ = n
	b0 = bz
	b1 = l
	b2 = k
	b3 = 0
	b4 = 1122
	b5 = aN
	goto f
e6:
	rr = m.Env.PyObject_GetAttr(m, aN, kH)
	a = m.M
	O = rr
	goto e7
e8:
	kJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kJ {
		goto bV
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kK
	if kK != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bV:
	kL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kL {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = kL + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	kM = m.Env.PyObject_VectorcallMethod(m, rt, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kN {
		aO = kM
		goto fa
	}
	eI = kN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eI
	if eI != 0 {
		kP = eI
		goto fb
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kO {
		goto bW
	}
	kP = kO
fb:
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kQ
	if kQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bW:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aO = ru
fa:
	if aO == 0 {
		goto bs
	}
	rv = m.G9
	if aO == rv {
		goto bX
	}
	rw = m.G10
	if aO == rw {
		goto bX
	}
	rx = m.G5
	if aO != rx {
		goto fc
	}
bX:
	ry = m.G9
	c3 = aO
	kT = base.B2i32(aO != ry)
fd:
	kU = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < kU {
		goto bY
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kV
	if kV != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if kT != 0 {
		by = n
		cZ = k
		bj = c1
		goto en
	}
	goto eS
fc:
	kR = 0
	kS = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if !(kR <= kS) {
		lx = n
		ly = l
		lz = k
		lA = kR
		lB = 1122
		goto bl
	}
	rz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c3 = rz
	kT = base.B2i32(kS == 0)
	goto fd
bO:
	goto d9
eT:
	rF = m.Env.PyObject_GetAttr(m, aP, kW)
	a = m.M
	P = rF
	goto eU
eV:
	kY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < kY {
		goto bZ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kZ
	if kZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bZ:
	k0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = k0 + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	k1 = m.Env.PyObject_VectorcallMethod(m, rH, b+48, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k2 {
		bl = k1
		goto ff
	}
	eJ = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	if eJ != 0 {
		k4 = eJ
		goto fg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < k3 {
		goto b0
	}
	k4 = k3
fg:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = k5
	if k5 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b0:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bl = rI
ff:
	if bl == 0 {
		goto bO
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k6 {
		goto b1
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k7
	if k7 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k8 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k8 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	k9 = 0
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[71])))
	rL = m.Env.PyObject_VectorcallMethod(m, rK, b+48, int32(-2147483645), k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rL
	Fn4038(m, d)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c4 == 0 {
		c6 = n
		c7 = k
		c8 = k9
		c9 = 1124
		da = bl
		goto m
	}
	la = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < la {
		goto b2
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lb
	if lb != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rM = m.G5
	if l3 == rM {
		ey = n
		ez = k
		eA = c1
		l = bl
		goto bB
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < lc {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lc + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	ld = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rN
	le = 0
	rO = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[58])))
	rP = m.Env.PyObject_VectorcallMethod(m, rO, b+48, int32(-2147483645), le)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rP
	Fn4038(m, l3)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c5 == 0 {
		c6 = n
		c7 = k
		c8 = le
		c9 = 1126
		da = bl
		goto m
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lf {
		goto b3
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lg
	if lg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ey = n
	ez = k
	eA = c1
	l = bl
	goto bB
dm:
	Fn4038(m, eN)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	Fn4038(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4038(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	Fn4058(m, cD, bb, cE, bc)
	a = m.M
	aV = y
	aW = z
	aX = d
	aY = A
	aZ = B
	a0 = C
	a1 = D
	a2 = E
	a3 = F
	goto h
dk:
	r0 = m.Env.PyObject_IsTrue(m, ax)
	a = m.M
	eP = r0
	goto dl
cU:
	mt = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[53])))
	eS = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[54])))
	r6 = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, r5, eS, r6)
	a = m.M
	if cg == 0 {
		goto fj
	}
	mu = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mu {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = mu + 1
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	bm = cg
fl:
	sa = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[55])))
	sb = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if mz == 0 {
		goto fm
	}
	sc = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bm, my)
	a = m.M
	T = sc
fn:
	mA = 1129
	if T != 0 {
		goto fo
	}
	U = aV
	V = aW
	W = aX
	r = b
	s = 0
	X = f
	Y = c
	Z = mA
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
fj:
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto b4
	}
	r7 = m.G18
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	r9 = m.Env.PyErr_GivenExceptionMatches(m, mv, r8)
	a = m.M
	if r9 != 0 {
		goto fp
	}
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mw
	mx = mw
fq:
	U = aV
	V = aW
	W = aX
	r = b
	s = mx
	X = f
	Y = c
	Z = 1129
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
b4:
	eT = Fn4080(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	if eT != 0 {
		bm = eT
		goto fl
	}
	mx = 0
	goto fq
fp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
fm:
	sd = m.Env.PyObject_GetAttr(m, bm, my)
	a = m.M
	T = sd
	goto fn
fo:
	mB = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mB {
		goto b5
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mC
	if mC != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mD {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = mD + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	mE = m.Env.PyObject_VectorcallMethod(m, sf, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(T)))
	if mF < 1073741824 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eV = mE
ft:
	if eV != 0 {
		goto fu
	}
	U = aV
	V = aW
	W = aX
	r = b
	s = 0
	X = f
	Y = c
	Z = mA
	aa = g
	ab = aY
	ac = aZ
	ad = a0
	ae = a1
	af = a2
	ag = a3
	goto b
fs:
	eU = mF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU == 0 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mH = eU
fw:
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = mI
	if mI != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b6:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eV = sg
	goto ft
fv:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < mG {
		goto b6
	}
	mH = mG
	goto fw
fu:
	mJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ch = eV
	goto cV
}
func Fn5310(m *base.Module, l0 int32) int32 {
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
	dR = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78]))) = l0
	cl = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[79]))) = cl
	cE = 0
	if cl != 0 {
		goto bw
	}
	i = b
	j = cE
	k = 1
b:
	sd = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[78])))
	if kV == 0 {
		goto bx
	}
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[79])))
	if j^1|base.B2i32(sf == 0) != 0 {
		cD = kV
		goto by
	}
	dO = m.G1
	Fn5323(m, dO+13712, k, dO+1085)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[78])))
	if kW == 0 {
		ay = i
		goto e
	}
	cD = kW
by:
	sg = m.G1
	*(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[78]))) = 0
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
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[78])))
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
	m.Env.PyErr_SetString(m, k4, k2+95128)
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
	dW = m.Env.PyImport_AddModuleRef(m, dV+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[80]))) = dW
	if dW == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dX = m.G1
	dY = m.Env.PyImport_AddModuleRef(m, dX+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[81]))) = dY
	if dY == 0 {
		i = b
		j = cE
		k = 1
		goto b
	}
	dZ = 0
	cF = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[78])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[80])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, cF+80526, k6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cH + 13717
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cH + 43845
	d0 = b + 64
	k9 = m.Env.PyOS_snprintf(m, d0, int32(200), cH+65154, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[82]))) = d3
	if d3 == 0 {
		i = b
		j = d2
		k = 1
		goto b
	}
	d4 = 0
	d5 = m.G1
	d6 = m.Env.PyBytes_FromStringAndSize(m, d5+100125, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[83]))) = d6
	if d6 == 0 {
		i = b
		j = d4
		k = 1
		goto b
	}
	d7 = 0
	d8 = m.G1
	d9 = m.Env.PyUnicode_FromStringAndSize(m, d8+100125, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[84]))) = d9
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
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+406176+cK))))
	aU = eb
	cm = ld | 65280
	aH = cK + 1
bE:
	if cm&1 == 0 {
		goto bF
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+406176+aH))))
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
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+405776+cq))))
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
	ee = lg + 406176 + aH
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
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+406176+aH+2))))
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
	m.Env.PyErr_SetString(m, sc, sa+64376)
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
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(em+406128+ct+48))))
	en = ln & 127
	eo = m.Env.PyBytes_FromStringAndSize(m, bk+cS, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em+882884+ct+536))) = eo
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
	*(*int32)(unsafe.Add(a, uint32(lm+882884+cq+136))) = cs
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
	lp = *(*int32)(unsafe.Add(a, uint32(lo+882884+cV)))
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
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[85]))) = ew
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
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[86]))) = ex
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
	bm = m.Env.PyUnicode_FromStringAndSize(m, lt+90092, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[87]))) = eB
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
	eH = Fn5311(m, 0, eG+729616, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[88]))) = eH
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[87]))) = eE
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
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[89])))
	if lE == 0 {
		goto bW
	}
	cY = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[78])))
	lG = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[90])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[91])))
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
	lK = m.Env.PyDict_GetItemString(m, cZ, lJ+13717)
	a = m.M
	if lK != 0 {
		goto bX
	}
	eL = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[78])))
	lM = m.Env.PyDict_SetItemString(m, cZ, eL+13717, lL)
	a = m.M
	if lM < 0 {
		goto f
	}
bX:
	aj = m.G1
	c0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[93]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[94]))) = c0
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))) = aj + 883368
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[96]))) = aj + 883316
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[97]))) = aj + 883300
	lN = Fn5312(m)
	a = m.M
	if lN < 0 {
		goto f
	}
	lO = Fn5313(m)
	a = m.M
	if lO < 0 {
		goto f
	}
	ai = 1
	c1 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[98])))
	aV = Fn5314(m, lQ, c1, c1)
	a = m.M
	if aV == 0 {
		i = b
		j = ai
		k = 3
		goto b
	}
	eM = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[79])))
	lS = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[98])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[99])))
	aW = Fn5314(m, lV, c2, c2)
	a = m.M
	if aW == 0 {
		i = b
		j = ai
		k = 4
		goto b
	}
	eP = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[79])))
	lX = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[99])))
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
	lZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lZ
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
	ak = Fn5314(m, l4, b+64, 4)
	a = m.M
	if ak == 0 {
		i = b
		j = ai
		k = 5
		goto b
	}
	cu = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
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
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[105])))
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
	Fn5309(m, c7)
	a = m.M
	Fn5309(m, c9)
	a = m.M
	Fn5309(m, c8)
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
	ml = m.Env.PyErr_Format(m, mk, mi+91830, b)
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[103])))
	bs = Fn5315(m, mq)
	a = m.M
	if bs == 0 {
		i = b
		j = ai
		k = e1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	aY = Fn5316(m, bs, b+68, -2147483647)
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
	mt = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[79])))
	mu = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[106])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[79])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[102])))
	aI = Fn5315(m, mx)
	a = m.M
	if aI == 0 {
		i = b
		j = ai
		k = 10
		goto b
	}
	e7 = 10
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[106])))
	aZ = Fn5315(m, mz)
	a = m.M
	if aZ == 0 {
		aD = e7
		aE = aI
		aF = cx
		aG = 0
		goto g
	}
	a0 = Fn5317(m, aI, aZ)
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
	x = Fn5318(m, Q)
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
	z = Fn5319(m, x)
	a = m.M
	if z == db {
		dE = az
		dF = x
		dG = db
		dH = Q
		goto p
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[107])))
	mA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[108])))
	l = Fn5320(m, z, x, fj, fj, mA)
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
	mC = m.Env.PyDict_SetItemString(m, l, mB+80962, Q)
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
	mD = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[109])))
	mE = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[110])))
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
	mH = m.G11
	mI = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[111])))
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
	mM = m.G11
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[112])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[109])))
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
	mP = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[113])))
	mQ = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[114])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[115])))
	mT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[106])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[116])))
	mW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[108])))
	mX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	mY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[117])))
	am = Fn5321(m, bt+729408, mV, mW, mX, mY)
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
	m1 = m.G11
	m2 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[118])))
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
	m5 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[113])))
	m6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[106])))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[115])))
	m9 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[114])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[119])))
	nc = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[108])))
	nd = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	ne = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	an = Fn5321(m, bv+729424, nb, nc, nd, ne)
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
	nh = m.G11
	ni = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[121])))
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
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[107])))
	aJ = Fn5322(m, z, nm, x, l)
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
	no = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[79])))
	np = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[107])))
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[107])))
	a1 = Fn5315(m, ns)
	a = m.M
	if a1 == 0 {
		i = b
		j = 1
		k = 20
		goto b
	}
	nt = m.G14
	a2 = Fn5317(m, a1, nt)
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
	A = Fn5318(m, R)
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
	F = Fn5319(m, A)
	a = m.M
	if F == df {
		aD = cy
		aE = R
		aF = df
		aG = A
		goto g
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[122])))
	nu = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[108])))
	s = Fn5320(m, F, A, f8, f8, nu)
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
	nw = m.Env.PyDict_SetItemString(m, s, nv+80962, R)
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
	ny = m.G11
	gc = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[123])))
	ge = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[109])))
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
	nB = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[113])))
	nC = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[114])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[115])))
	nF = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[114])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[124])))
	nI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[108])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	nK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[125])))
	ao = Fn5321(m, bx+729440, nH, nI, nJ, nK)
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
	nN = m.G11
	nO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[118])))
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
	nR = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[113])))
	nS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[114])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[115])))
	nV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[114])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[126])))
	nY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[108])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[127])))
	ap = Fn5321(m, bz+729456, nX, nY, nZ, n0)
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
	n3 = m.G11
	n4 = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[121])))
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
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[122])))
	aK = Fn5322(m, F, n8, A, s)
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
	oa = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	ob = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[122])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[107])))
	a3 = Fn5315(m, oe)
	a = m.M
	if a3 == 0 {
		i = b
		j = 1
		k = 33
		goto b
	}
	of = m.G14
	a4 = Fn5317(m, a3, of)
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
	E = Fn5318(m, O)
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
	J = Fn5319(m, E)
	a = m.M
	if J == 0 {
		bg = 33
		bh = 0
		bi = E
		bj = O
		goto m
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[128])))
	og = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[108])))
	w = Fn5320(m, J, E, gO, gO, og)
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
	oi = m.Env.PyDict_SetItemString(m, w, oh+80962, O)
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
	ok = m.G11
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[129])))
	gU = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[109])))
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
	on = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[113])))
	oo = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[114])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[115])))
	or = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[114])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[130])))
	ou = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[108])))
	ov = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	ow = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[131])))
	aq = Fn5321(m, bC+729472, ot, ou, ov, ow)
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
	oz = m.G11
	oA = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[118])))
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
	oD = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[113])))
	oE = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[114])))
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
	oG = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[115])))
	oH = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[114])))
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
	oJ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	oK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[108])))
	oL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[133])))
	ar = Fn5321(m, bF+729488, oJ, oK, oL, oM)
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
	oP = m.G11
	oQ = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[121])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[128])))
	aL = Fn5322(m, J, oU, E, w)
	a = m.M
	if aL == 0 {
		ko = hc
		goto aE
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	hd = 0
	he = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[79])))
	oX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[128])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[107])))
	a5 = Fn5315(m, o0)
	a = m.M
	if a5 == 0 {
		i = b
		j = 1
		k = 43
		goto b
	}
	o1 = m.G12
	a6 = Fn5317(m, a5, o1)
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
	B = Fn5318(m, S)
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
	G = Fn5319(m, B)
	a = m.M
	if G == 0 {
		dE = 43
		dF = B
		dG = hw
		dH = S
		goto p
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[134])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[108])))
	t = Fn5320(m, G, B, hy, hy, o2)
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
	o4 = m.Env.PyDict_SetItemString(m, t, o3+80962, S)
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
	o6 = m.G11
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[135])))
	hE = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[109])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[113])))
	pa = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[114])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[115])))
	pd = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[136])))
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
	pf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[137])))
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[108])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[138])))
	as = Fn5321(m, bI+729504, pf, pg, ph, pi)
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
	pl = m.G11
	pm = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[118])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[113])))
	pq = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[136])))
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
	ps = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[115])))
	pt = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[114])))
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
	pv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[139])))
	pw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[108])))
	px = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	py = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[140])))
	at = Fn5321(m, bL+729520, pv, pw, px, py)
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
	pB = m.G11
	pC = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[121])))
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
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[134])))
	aM = Fn5322(m, G, pG, B, t)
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
	pI = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[79])))
	pJ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[134])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[107])))
	a7 = Fn5315(m, pM)
	a = m.M
	if a7 == 0 {
		i = b
		j = 1
		k = 55
		goto b
	}
	pN = m.G34
	a8 = Fn5317(m, a7, pN)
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
	C = Fn5318(m, T)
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
	H = Fn5319(m, C)
	a = m.M
	if H == dq {
		aD = cA
		aE = T
		aF = dq
		aG = C
		goto g
	}
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[141])))
	pO = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[108])))
	u = Fn5320(m, H, C, ih, ih, pO)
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
	pQ = m.Env.PyDict_SetItemString(m, u, pP+80962, T)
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
	pS = m.G11
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[142])))
	in = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[109])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[113])))
	pW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[114])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[115])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[143])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[144])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[108])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[145])))
	au = Fn5321(m, bN+729536, p1, p2, p3, p4)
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
	p7 = m.G11
	p8 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[118])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[113])))
	qc = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[143])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[115])))
	qf = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[114])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[146])))
	qi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[108])))
	qj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79])))
	qk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[147])))
	av = Fn5321(m, bP+729552, qh, qi, qj, qk)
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
	qn = m.G11
	qo = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[121])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[141])))
	aN = Fn5322(m, H, qs, C, u)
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
	qu = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[79])))
	qv = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[141])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[107])))
	aA = Fn5315(m, qy)
	a = m.M
	if aA == 0 {
		i = b
		j = 1
		k = 69
		goto b
	}
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[99])))
	aB = Fn5315(m, qA)
	a = m.M
	if aB == 0 {
		K = 69
		L = 0
		N = aA
		goto d
	}
	qB = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[148])))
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
	a9 = Fn5317(m, aA, aO)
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
	D = Fn5318(m, P)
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
	I = Fn5319(m, D)
	a = m.M
	if I == 0 {
		km = P
		kn = D
		goto a5
	}
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[149])))
	qF = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[108])))
	v = Fn5320(m, I, D, i2, i2, qF)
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
	qH = m.Env.PyDict_SetItemString(m, v, qG+80962, P)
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
	qJ = m.G11
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[150])))
	i8 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[109])))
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
	qM = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[113])))
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[114])))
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
	qP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[115])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[151])))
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
	qS = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[152])))
	qT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	qU = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[79])))
	qV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[153])))
	aw = Fn5321(m, bS+729568, qS, qT, qU, qV)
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
	qY = m.G11
	qZ = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[118])))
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
	q2 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[113])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[151])))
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
	q5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[115])))
	q6 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[114])))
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
	q8 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[154])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[108])))
	ra = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[79])))
	rb = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[155])))
	ax = Fn5321(m, bV+729584, q8, q9, ra, rb)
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
	re = m.G11
	rf = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[121])))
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
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[149])))
	aP = Fn5322(m, I, rj, D, v)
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
	rl = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[79])))
	rm = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[149])))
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
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[122])))
	bX = Fn5315(m, rp)
	a = m.M
	if bX == dx {
		K = jB
		L = dx
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ba = Fn5316(m, bX, b+68, -2147483648)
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
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[114])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[128])))
	bZ = Fn5315(m, ru)
	a = m.M
	if bZ == 0 {
		K = 81
		L = jH
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bb = Fn5316(m, bZ, b+68, -2147483648)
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
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[156])))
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
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[134])))
	b0 = Fn5315(m, rz)
	a = m.M
	if b0 == 0 {
		K = 82
		L = jN
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = Fn5316(m, b0, b+68, -2147483648)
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
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[136])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[141])))
	b1 = Fn5315(m, rE)
	a = m.M
	if b1 == 0 {
		K = 83
		L = jT
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bd = Fn5316(m, b1, b+68, -2147483648)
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
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[143])))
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
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[149])))
	b2 = Fn5315(m, rJ)
	a = m.M
	if b2 == 0 {
		K = 84
		L = jZ
		N = y
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	be = Fn5316(m, b2, b+68, -2147483648)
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
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[99])))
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
	rN = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[79])))
	rO = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[157])))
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
	rQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[158])))
	rR = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[114])))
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
	rT = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[159])))
	rU = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[160])))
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
	rW = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[115])))
	rX = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[161])))
	rY = m.Env.PyDict_SetItem(m, V, rW, rX)
	a = m.M
	if rY < dy {
		K = cC
		L = dy
		N = V
		goto d
	}
	b3 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[162])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[108])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[79])))
	r2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[163])))
	aC = Fn5321(m, b3+729600, rZ, r0, r1, r2)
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
	r4 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[79])))
	r5 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[162])))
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
	r7 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[79])))
	r8 = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[164])))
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
	m.Env.PyErr_SetString(m, sk, si+13712)
	a = m.M
	ay = i
	goto e
bz:
	kZ = 0
	goto bA
}
func Fn9061(m *base.Module, l0 int32) int32 {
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
	op = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[165])))
	dv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[166])))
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
	ov = m.G23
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
	j = Fn8911(m, bp, fd, fe)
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
	Fn8917(m, n7+29537, do, n7+2374)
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
	ox = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[165])))
	dA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[167])))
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
	oF = m.G23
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
	fx = Fn8911(m, br, fu, fv)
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
	or = m.G18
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
	dw = Fn8930(m, dv)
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
	oK = m.G31
	if fF == oK {
		goto c5
	}
	oL = m.G32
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
	oO = m.G31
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
	o7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[165])))
	dJ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[168])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[169])))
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
	oz = m.G18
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
	fo = Fn8930(m, dA)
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[170])))
	ai = Fn8909(m, oU)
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
	fT = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[171])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[172])))
	o0 = m.G5
	if dH == o0 {
		goto dk
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	o2 = m.G14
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
	oQ = m.G27
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = Fn8951(m, fQ, oR)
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
	o5 = m.G62
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	bt = Fn8911(m, o6, b+20, -2147483646)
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
	Fn8961(m, bt, bu, bu)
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
	o9 = m.G18
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, f9, pa)
	a = m.M
	if pb == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ga = Fn8930(m, dJ)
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
	gh = Fn9051(m, A, ci)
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
	pr = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[165])))
	dP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[173])))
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
	pw = m.G49
	ba = Fn8911(m, pw, a6, -2147483647)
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
	py = m.G27
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn8951(m, gM, pz)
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
	pg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[165])))
	dL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[168])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[174])))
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
	pi = m.G18
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, gm, pj)
	a = m.M
	if pk == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gn = Fn8930(m, dL)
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
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[175])))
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
	pt = m.G18
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = m.Env.PyErr_GivenExceptionMatches(m, gE, pu)
	a = m.M
	if pv == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	gF = Fn8930(m, dP)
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
	Fn9062(m)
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
	hk = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[176])))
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
	p3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[165])))
	dX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[177])))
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
	p9 = m.G23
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
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qb
	qc = Fn8911(m, bB, hz, hx)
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
	qd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[165])))
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[168])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[179])))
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
	qn = m.G23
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qp
	bE = Fn8911(m, aN, cm, cl)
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
	qq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[165])))
	d6 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[168])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[181])))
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
	qA = m.G23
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
	bH = Fn8911(m, bG, ih, ig)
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
	qB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[165])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[168])))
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
	is = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[182])))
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
	pY = m.Env.PyErr_Format(m, pX, pV+25645, b)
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
	pB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[165])))
	dQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[168])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[174])))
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
	pD = m.G18
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, gY, pE)
	a = m.M
	if pF == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	gZ = Fn8930(m, dQ)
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
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[183])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[165])))
	dV = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[168])))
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
	pR = m.G18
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
	dW = Fn8930(m, dV)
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
	p5 = m.G18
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
	dY = Fn8930(m, dX)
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
	Fn8918(m, bi, b+44, b+48, b+52)
	a = m.M
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kj
	kk = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[165])))
	el = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[168])))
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
	ko = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[182])))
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
	rh = m.G23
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
	bU = Fn8911(m, bT, kx, kw)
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
	Fn8918(m, bf, b+64, b+60, b+56)
	a = m.M
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ja
	jb = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[165])))
	ef = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[168])))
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
	je = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[181])))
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
	qX = m.G23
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
	qY = Fn8911(m, aS, cx, cw)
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
	qf = m.G18
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, hL, qg)
	a = m.M
	if qh != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto n
cc:
	d2 = Fn8930(m, d1)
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
	qs = m.G18
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, h4, qt)
	a = m.M
	if qu == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	h5 = Fn8930(m, d6)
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
	qD = m.G18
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
	d9 = Fn8930(m, d8)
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
	qL = m.G23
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
	bK = Fn8911(m, aP, cq, cp)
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
	qP = m.G18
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
	eg = Fn8930(m, ef)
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
	q9 = m.G18
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, km, ra)
	a = m.M
	if rb == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e1:
	kn = Fn8930(m, el)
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
	rm = Fn8935(m, aW, ao)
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
	rv = m.G66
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
	rx = Fn8935(m, aX, ap)
	a = m.M
	ey = rx
cu:
	if ey == 0 {
		goto aT
	}
aS:
	da = m.G1
	Fn8917(m, da+29537, y, da+2374)
	a = m.M
	Fn8918(m, s, b+76, b+72, b+68)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[165])))
	ez = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[168])))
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
	lv = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[184])))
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
	rt = m.G21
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
	sf = m.G54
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
	sh = Fn8935(m, aY, ar)
	a = m.M
	eH = sh
cF:
	if eH == 0 {
		R = y
		goto a
	}
a0:
	l1 = m.G1
	Fn8917(m, l1+29537, y, l1+2374)
	a = m.M
	Fn8918(m, s, b+68, b+72, b+76)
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
	rD = m.G21
	ey = base.B2i32(ap == rD)
	goto cu
e6:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto fj
	}
	rH = m.G18
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_GivenExceptionMatches(m, lt, rI)
	a = m.M
	if rJ == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	lu = Fn8930(m, ez)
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
	bY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[185])))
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
	r0 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[165])))
	eC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[168])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[174])))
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
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[186])))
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
	sb = m.G9
	if Q == sb {
		goto cM
	}
	sc = m.G10
	if Q == sc {
		goto cM
	}
	sd = m.G5
	if Q != sd {
		goto fq
	}
cM:
	se = m.G9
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
	rR = m.G34
	if eA == rR {
		goto r
	}
	rS = m.G12
	if eA != rS {
		goto ft
	}
	if z != bY {
		goto r
	}
	bZ = 1
	goto s
ft:
	rT = m.G14
	if eA != rT {
		goto r
	}
	if z != bY {
		goto fr
	}
	bZ = 1
	goto s
fs:
	rU = m.G9
	if ae == rU {
		goto cN
	}
	rV = m.G10
	if ae == rV {
		goto cN
	}
	rW = m.G5
	if ae != rW {
		goto fu
	}
cN:
	rX = m.G9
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
	r2 = m.G18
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
	lI = Fn8930(m, eC)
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
	sn = m.G21
	eH = base.B2i32(ar == sn)
	goto cF
}
