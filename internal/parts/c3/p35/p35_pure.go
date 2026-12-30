//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p34"
	"unsafe"
)

func Fn290(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2102(m, l0)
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
	Fn2319(m)
	a = m.M
	Fn2089(m, mv+14590, bG, mv+1200)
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
	sr = m.G12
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
	st = Fn2230(m, Y, A)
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
	Fn2089(m, eP+14567, ax, eP+1200)
	a = m.M
	Fn2227(m, l1, b+96, b+92, b+104)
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
	sD = m.G27
	if sC == sD {
		y = cy
		goto b5
	}
	lv = Fn2327(m, cy, sB)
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
	aQ = Fn2082(m, sF)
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
	rT = m.G32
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
	qd = m.G32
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
	ro = m.G31
	if jT == ro {
		goto ch
	}
	rp = m.G32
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
	Fn2065(m, rF)
	a = m.M
	rH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn2065(m, rH)
	a = m.M
	Fn2229(m, l1, b+100, b+88, b+84)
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
	rL = m.G32
	if kj == rL {
		goto cm
	}
	rM = m.G31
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
	ar = Fn2082(m, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	b8 = 750
	if ar == 0 {
		d = bl
		e = b8
		goto a
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pV = m.G32
	if iI == pV {
		goto cr
	}
	pW = m.G31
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
	dS = Fn2082(m, pR)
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
	bi = Fn2082(m, pv)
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
	bd = Fn2082(m, o9)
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
	a8 = Fn2082(m, oJ)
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
	aH = Fn2082(m, oD)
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
	aG = Fn2082(m, ox)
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
	of = m.G21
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
	oi = Fn2085(m, oh, bU, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oi
	Fn2065(m, a6)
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
	aZ = Fn2082(m, nT)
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
	Q = Fn2082(m, nD)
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
	aD = Fn2082(m, nu)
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
	aE = Fn2082(m, nx)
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
	c3 = Fn2082(m, nA)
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
	aC = Fn2082(m, nh)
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
	aX = Fn2082(m, nk)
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
	mC = m.G12
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+27013)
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
	bH = Fn2080(m, mG, b+64, 2)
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
	aj = Fn2081(m, bH, mI)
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
	ak = Fn2081(m, mJ, mH)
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
	aB = Fn2082(m, mL)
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
	Fn2065(m, 0)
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
	cN = Fn2082(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	if cN == cM {
		mb = cM
		goto ac
	}
	fe = 0
	mW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ff = Fn2322(m, mW, cN)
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
	cP = Fn2082(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cP
	if cP == 0 {
		mb = fi
		goto ac
	}
	fj = 0
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fk = Fn2322(m, mZ, cP)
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
	Fn2065(m, 0)
	a = m.M
	f = b
	goto b
db:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[26])))
	aU = Fn2082(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	if aU == 0 {
		l9 = cR
		goto ae
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	m4 = m.G21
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
	m7 = Fn2085(m, m6, bL, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m7
	Fn2065(m, aW)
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
	cY = Fn2082(m, ne)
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
	Fn2113(m, l0+16)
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
	c1 = Fn2082(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c1
	if c1 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn2113(m, l0+16)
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
	Fn2113(m, l0+16)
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
	nF = m.G21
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
	nI = Fn2085(m, aY, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, nJ)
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
	c7 = Fn2082(m, nQ)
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
	Fn2113(m, l0+16)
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
	nV = m.G21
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
	nY = Fn2085(m, nX, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nY
	Fn2065(m, a1)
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
	R = Fn2082(m, n5)
	a = m.M
	if R == gr {
		d = gq
		e = gs
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n7 = m.G21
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
	oa = Fn2085(m, a2, gx, gy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, ob)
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
	Fn2113(m, l0+16)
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
	oq = m.G21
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
	ou = Fn2085(m, a7, gY, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, ov)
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
	g5 = Fn2323(m, l0, g4, b+108)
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
	Fn2113(m, l0+16)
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
	dr = Fn2082(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	if dr == 0 {
		d = dq
		e = 729
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn2113(m, l0+16)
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
	ds = Fn2082(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	if ds == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn2113(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	o = b
	p = ds
	goto c
cC:
	oK = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	oL = m.G21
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
	oO = Fn2085(m, oN, bY, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oO
	Fn2065(m, ba)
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
	dy = Fn2082(m, oV)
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
	Fn2113(m, l0+16)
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
	o2 = m.G21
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
	o6 = Fn2085(m, bc, hG, hH)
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
	oY = m.G16
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, hA, oZ)
	a = m.M
	if o0 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	hB = Fn2092(m, dz)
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
	pb = m.G21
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
	pe = Fn2085(m, pd, b3, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pe
	Fn2065(m, bf)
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
	T = Fn2082(m, pl)
	a = m.M
	if T == h6 {
		d = h5
		e = h7
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pn = m.G21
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
	pr = Fn2085(m, bg, ic, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, ps)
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
	Fn2113(m, l0+16)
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
	px = m.G21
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
	pA = Fn2085(m, pz, b6, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pA
	Fn2065(m, bk)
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
	aI = Fn2082(m, pD)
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
	U = Fn2082(m, pJ)
	a = m.M
	if U == dP {
		d = dP
		e = iv
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pL = m.G21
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
	pO = Fn2085(m, bm, iA, iB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, pP)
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
	Fn2113(m, l0+16)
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
	Fn2113(m, l0+16)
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
	G = Fn2082(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	jb = 764
	if G == d0 {
		d = d0
		e = jb
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qt = m.G21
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
	jg = Fn2085(m, at, cc, cb)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, qw)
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
	Fn2113(m, l0+jk)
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
	qf = m.G23
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn2115(m, i0, qg)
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
	jl = Fn2082(m, qC)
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
	qH = m.G27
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
	ju = Fn2324(m, b+64, 3, qW+59, jt<<25>>31+int32(uint32(jt)>>2)&7)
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
	q4 = m.G27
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
	aP = Fn2324(m, b+jJ, 3, rj+jJ, jK<<25>>31+int32(uint32(jK)>>2)&7)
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
	br = Fn2085(m, rm, b+56, -2147483647)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2065(m, rn)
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
	Fn2126(m, br, bs, bs)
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
	qJ = m.G28
	if d8 == qJ {
		qK = m.G28
		qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
		qM = m.T0[qL].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		bo = qM
		goto Q
	}
	qN = m.G29
	if d8 == qN {
		qO = m.G29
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
	qY = m.G21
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
	q1 = m.G48
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cg = Fn2085(m, q3, cf, ce)
	a = m.M
	Fn2065(m, bp)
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
	q6 = m.G28
	if ej != q6 {
		goto eB
	}
	q7 = m.G28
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
	ra = m.G29
	if ej == ra {
		rb = m.G29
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
	rz = Fn2325(m)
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
	kf = 21920
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ke + kf
	rA = m.G22
	rB = *(*int32)(unsafe.Add(a, uint32(rA)))
	rC = m.Env.PyErr_Format(m, rB, ke+45284, b+32)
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
	rs = m.G22
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, rr+104371, b)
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
	j1 = 21920
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j0 + j1
	rv = m.G22
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_Format(m, rw, j0+45284, b+16)
	a = m.M
	az = eo
	aA = g
	goto h
eJ:
	j1 = 104833
	goto eK
eD:
	rD = m.T0[ew].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	rE = Fn2326(m, rD)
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
	kf = 104833
	goto eF
cl:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2065(m, rO)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	rP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2065(m, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cj
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2065(m, rQ)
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
	rV = m.G23
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = Fn2115(m, kt, rW)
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
	r2 = m.G16
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, kP, r3)
	a = m.M
	if r4 == 0 {
		goto eS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	eI = Fn2092(m, eH)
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
	sy = m.G18
	bB = base.B2i32(A == sy)
	goto m
b6:
	sG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sG
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	u = Fn2085(m, aQ, b+68, -2147483647)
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
	sH = m.G27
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
	bC = Fn2324(m, b+64, 5, sX+sY+39, lC<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lC)>>(uint(lF)%32))&lG|(lB<<(uint(lD)%32)>>(uint(lE)%32)+int32(uint32(lB)>>(uint(lF)%32))&lG))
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
	sI = m.G28
	if eQ != sI {
		goto e7
	}
	sJ = m.G28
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
	sM = m.G29
	if eQ == sM {
		sN = m.G29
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
	bD = Fn2085(m, s0, b+56, -2147483647)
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
	Fn2126(m, bD, bE, bE)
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
func Fn4590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn4343(m, no, e0, e0)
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
	Fn4346(m, mV+59803, Z, mV+2225)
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
	nt = m.G16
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
	do = Fn4370(m, dn)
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
	nJ = m.G16
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fn, nK)
	a = m.M
	if nL == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fo = Fn4370(m, dq)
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
	n8 = m.G16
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
	dw = Fn4370(m, dv)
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
	og = m.G21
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
	oh = Fn4371(m, bK, f4, f5, f6)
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
	oE = m.G21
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
	oF = Fn4371(m, bL, gU, gV, dE)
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
	Fn4346(m, mf+59803, aU, mf+2225)
	a = m.M
	Fn4347(m, cD, b+72, b+68, b+76)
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
	ax = Fn4363(m, t, ce, 0)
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
	Fn4391(m, r1, eN, eO, r2)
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
	aC = Fn4350(m, o7)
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
	Fn4328(m, cJ)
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
	aD = Fn4350(m, pf)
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
	oL = m.G16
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
	dK = Fn4370(m, dJ)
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
	bN = Fn4350(m, oZ)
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
	Fn4328(m, ai)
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
	hM = Fn4531(m, bq, pk)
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
	Fn4328(m, d)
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
	aE = Fn4350(m, pt)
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
	pz = m.G21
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
	pA = Fn4371(m, be, cN, cO, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = pA
	Fn4328(m, bQ)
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
	pB = m.G32
	if h8 == pB {
		goto dK
	}
	pC = m.G31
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
	pF = m.G32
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
	pM = m.G31
	if is == pM {
		goto dQ
	}
	pN = m.G32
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
	Fn4328(m, au)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4328(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4328(m, as)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iP {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iP + 1
dU:
	Fn4328(m, ar)
	a = m.M
	p3 = m.G5
	if l4 == p3 {
		bv = j
		goto dV
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[54])))
	aH = Fn4350(m, p5)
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
	aI = Fn4350(m, qe)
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
	Fn4328(m, l3)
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
	rQ = Fn4561(m)
	a = m.M
	if rQ != 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eK
	rR = m.G1
	rS = m.G22
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, rR+45284, b+32)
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
	Fn4328(m, bb)
	a = m.M
	Fn4328(m, cE)
	a = m.M
	Fn4328(m, bc)
	a = m.M
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[75])))
	cR = Fn4363(m, t, pL, d4)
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
	pH = m.G23
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = Fn4390(m, ik, pI)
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
	eK = pX + 21920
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
	pR = m.G22
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_Format(m, pS, pQ+104371, b)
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
	iB = 21920
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + iB
	pU = m.G22
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, iA+45284, b+16)
	a = m.M
	db = d8
	goto l
eg:
	iB = 104833
	goto eh
eb:
	iM = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iM
	pZ = m.G1
	if iM == 0 {
		eK = pZ + 104833
		eL = 1
		goto Z
	}
	p0 = m.G1
	bT = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if bT == 0 {
		eK = p0 + 21920
		eL = 2
		goto Z
	}
	p1 = m.T0[cU].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	p2 = Fn4560(m, p1, 3)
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
	Fn4328(m, ak)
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
	qV = m.G32
	if j9 == qV {
		goto el
	}
	qW = m.G31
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
	qZ = m.G32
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
	Fn4328(m, cZ)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c2
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[54])))
	aL = Fn4350(m, q5)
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
	qr = m.G16
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	qt = m.Env.PyErr_GivenExceptionMatches(m, jq, qs)
	a = m.M
	if qt == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eB:
	jr = Fn4370(m, eo)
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
	qD = m.G16
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, jH, qE)
	a = m.M
	if qF == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	jI = Fn4370(m, eq)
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
	Fn4328(m, l3)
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
	aP = Fn4350(m, rB)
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
	q1 = m.G23
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)))
	q3 = Fn4390(m, ki, q2)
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
	Fn4328(m, by)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[54])))
	aM = Fn4350(m, re)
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
	aN = Fn4350(m, rn)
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
	Fn4328(m, d)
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
	Fn4328(m, l3)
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
	Fn4328(m, eN)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	Fn4328(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4328(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eR
	Fn4348(m, cD, bb, cE, bc)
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
	r7 = m.G16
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
	eT = Fn4370(m, eS)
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
func Fn10351(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, k0, b, k1, d0, k2, k3, k4, d1, d2, Z, s, d3, d4, d5, d6 int32
	var d7, d8, at, k5, k6, k7, k8, au, av, d9, k9, aw, la, ea, lb, eb int32
	var ec, ed, ee, ef, eg, eh, ei, l, K, ej, ek, ax, lc, ld, G, aa int32
	var C, le, lf, el, em, lg, en, eo, ay, L, lh, li, az, ab, aA, aB int32
	var ac, ad, aC, ae, aD, aE, lj, lk, ep, eq, af, ll, ag, er, es, lm int32
	var et, eu, ln, aF, ev, lo, ew, lp, ex, ey, ez, aG, lq, lr, ls, eA int32
	var lt, ah, aH, lu, lv, eB, eC, eD, ai, lw, lx, eE, N, eF, eG, eH int32
	var eI, ly, lz, eJ, lA, lB, lC, lD, aI, lE, lF, lG, lH, aJ, lI, lJ int32
	var eK, eL, lK, lL, q, aK, eM, lM, lN, eN, aj, lO, lP, lQ, eO, lR int32
	var aL, j, lS, O, lT, lU, lV, lW, lX, H, eP, eQ, lY, lZ, l1, eR int32
	var eS, eT, aM, l2, l3, l4, l5, eU, aN, l6, l7, l8, l9, eV, aO, ma int32
	var mb, mc, md, eW, aP, me, mf, mg, mh, eX, aQ, mi, mj, mk, ml, eY int32
	var aR, mm, mn, mo, mp, eZ, aS, mq, mr, ms, mt, e0, aT, mu, mv, mw int32
	var mx, e1, aU, my, mz, mA, mB, e2, aV, mC, mD, mE, mF, e3, aW, mG int32
	var mH, mI, mJ, e4, aX, mK, mL, mM, mN, e5, aY, mO, mP, mQ, mR, e6 int32
	var aZ, mS, mT, mU, mV, e7, a0, mW, mX, mY, mZ, e8, a1, m0, m1, m2 int32
	var m3, e9, a2, m4, m5, m6, m7, fa, a3, m8, m9, na, nb, fb, a4, nc int32
	var nd, ne, nf, fc, a5, ng, nh, ni, nj, fd, a6, nk, nl, nm, nn, fe int32
	var a7, no, np, nq, nr, ff, a8, ns, nt, nu, nv, fg, a9, nw, nx, ny int32
	var nz, fh, ba, nA, nB, nC, nD, fi, bb, nE, nF, nG, nH, fj, bc, nI int32
	var nJ, nK, nL, fk, bd, nM, nN, nO, nP, fl, be, nQ, nR, nS, nT, fm int32
	var bf, nU, nV, nW, nX, fn, bg, nY, nZ, n0, n1, fo, bh, n2, n3, n4 int32
	var n5, fp, bi, n6, n7, n8, n9, fq, bj, oa, ob, oc, od, fr, bk, oe int32
	var of, og, oh, fs, bl, oi, oj, ok, ol, ft, bm, om, on, oo, op, fu int32
	var bn, oq, or, os, ot, fv, bo, ou, ov, ow, ox, fw, bp, oy, oz, oA int32
	var oB, fx, bq, oC, oD, oE, oF, fy, br, oG, oH, oI, oJ, fz, bs, oK int32
	var oL, oM, oN, fA, bt, oO, oP, oQ, oR, fB, bu, oS, oT, oU, oV, fC int32
	var bv, oW, oX, oY, oZ, fD, bw, o0, o1, o2, o3, fE, bx, o4, o5, o6 int32
	var o7, fF, by, o8, o9, pa, pb, fG, bz, pc, pd, pe, pf, fH, bA, pg int32
	var ph, pi, pj, fI, bB, pk, pl, pm, pn, fJ, bC, po, pp, pq, pr, fK int32
	var bD, ps, pt, pu, pv, fL, bE, pw, px, py, pz, fM, bF, pA, pB, pC int32
	var pD, fN, bG, pE, pF, pG, pH, fO, bH, pI, pJ, pK, pL, fP, bI, pM int32
	var pN, pO, pP, fQ, bJ, pQ, pR, pS, pT, fR, bK, pU, pV, pW, pX, fS int32
	var bL, pY, pZ, p0, p1, fT, bM, p2, p3, p4, p5, fU, bN, p6, p7, p8 int32
	var p9, fV, bO, qa, qb, qc, qd, fW, bP, qe, qf, qg, qh, fX, bQ, qi int32
	var qj, qk, ql, fY, bR, qm, qn, qo, qp, fZ, bS, qq, qr, qs, qt, f0 int32
	var bT, qu, qv, qw, qx, f1, bU, qy, qz, qA, qB, r, qC, t, f2, qD int32
	var f3, qE, qF, qG, qH, qI, f4, f5, f6, f7, f8, u, qJ, qK, qL, f9 int32
	var bV, qM, ga, gb, gc, bW, bX, gd, ge, qN, qO, v, P, qP, qQ, qR int32
	var bY, ak, gf, qS, al, gg, qT, gh, gi, qU, qV, gj, p, qW, qX, qY int32
	var qZ, q0, gk, gl, gm, gn, bZ, q1, gp, gq, gr, b0, q2, gs, gt, gu int32
	var gv, q3, q4, q5, gw, gx, q6, q7, w, q8, gy, q9, gz, ra, rb, b1 int32
	var gA, gB, gC, rc, rd, x, gD, re, gE, rf, gF, rg, rh, I, b2, gG int32
	var gH, J, gI, gJ, ri, am, gK, gL, b3, gM, gN, b4, gO, gP, c, rj int32
	var rk, b5, k, gQ, rl, rm, rn, b6, gR, gS, gT, ro, rp, b7, gU, rq int32
	var rr, rs, b8, gV, gW, gX, rt, ru, b9, gY, rv, rw, rx, ca, gZ, g0 int32
	var g1, ry, rz, cb, g2, rA, rB, rC, cc, g3, g4, g5, rD, rE, cd, g6 int32
	var rF, rG, rH, ce, g7, g8, g9, rI, rJ, cf, ha, rK, rL, rM, cg, hb int32
	var hc, hd, rN, rO, ch, he, rP, rQ, rR, ci, hf, hg, hh, rS, rT, cj int32
	var hi, rU, rV, rW, ck, hj, hk, hl, rX, rY, cl, hm, rZ, r0, r1, cm int32
	var hn, ho, hp, r2, r3, cn, hq, r4, r5, r6, co, hr, hs, ht, r7, r8 int32
	var cp, hu, r9, sa, sb, cq, hv, hw, hx, sc, sd, cr, hy, se, sf, sg int32
	var cs, hz, hA, hB, sh, si, ct, hC, sj, sk, sl, cu, hD, hE, hF, sm int32
	var sn, cv, hG, so, sp, sq, cw, hH, hI, hJ, sr, ss, cx, hK, st, su int32
	var sv, cy, hL, hM, hN, sw, sx, cz, hO, sy, sz, sA, cA, hP, hQ, hR int32
	var sB, sC, cB, hS, sD, sE, sF, cC, hT, hU, hV, sG, sH, cD, hW, sI int32
	var sJ, sK, cE, hX, hY, hZ, sL, sM, cF, h0, sN, sO, sP, cG, h1, h2 int32
	var h3, sQ, sR, cH, h4, sS, sT, sU, cI, h5, h6, h7, sV, sW, cJ, h8 int32
	var sX, sY, sZ, cK, h9, ia, ib, s0, s1, cL, ic, s2, s3, s4, cM, id int32
	var ie, ig, s5, s6, cN, ih, s7, s8, s9, cO, ii, ij, ik, ta, tb, cP int32
	var il, tc, td, te, cQ, im, in, io, tf, tg, cR, ip, th, ti, tj, cS int32
	var iq, ir, is, tk, tl, cT, it, tm, tn, to, cU, iu, iv, iw, tp, tq int32
	var cV, ix, tr, ts, tt, cW, iy, iz, iA, tu, tv, cX, iB, tw, tx, ty int32
	var cY, iC, iD, iE, tz, tA, cZ, iF, tB, tC, tD, c0, iG, iH, iI, tE int32
	var tF, c1, iJ, tG, tH, tI, c2, iK, iL, iM, tJ, tK, c3, iN, tL, tM int32
	var tN, c4, iO, iP, iQ, tO, tP, c5, iR, tQ, tR, tS, c6, iS, iT, iU int32
	var tT, tU, c7, iV, tV, tW, tX, c8, iW, iX, iY, tY, tZ, c9, iZ, t0 int32
	var t1, t2, da, i0, i1, i2, t3, t4, db, i3, t5, t6, t7, dc, i4, i5 int32
	var i6, t8, t9, dd, i7, ua, ub, uc, de, i8, i9, ja, ud, ue, df, jb int32
	var uf, ug, uh, dg, jc, jd, je, ui, uj, dh, jf, uk, ul, um, di, jg int32
	var jh, ji, un, uo, dj, jj, up, uq, ur, dk, jk, jl, jm, us, ut, dl int32
	var jn, uu, uv, uw, dm, jo, jp, jq, ux, uy, dn, jr, uz, uA, uB, do int32
	var js, jt, ju, uC, uD, dp, jv, uE, uF, uG, dq, jw, jx, jy, uH, uI int32
	var dr, jz, uJ, uK, uL, ds, jA, jB, jC, uM, uN, dt, jD, uO, uP, uQ int32
	var du, jE, jF, jG, uR, uS, dv, jH, uT, uU, uV, dw, jI, jJ, jK, uW int32
	var uX, dx, jL, uY, uZ, u0, dy, jM, jN, jO, u1, u2, dz, jP, u3, u4 int32
	var u5, dA, jQ, jR, jS, u6, u7, dB, jT, u8, u9, va, dC, jU, jV, dD int32
	var jW, vb, vc, vd, jX, jY, n, jZ, dE, j0, ve, vf, vg, dF, j1, vh int32
	var vi, vj, Q, vk, vl, vm, vn, dG, vo, vp, R, j2, j3, vq, vr, vs int32
	var vt, dH, j4, j5, j6, dI, an, j7, j8, vu, vv, vw, j9, dJ, vx, vy int32
	var vz, vA, S, vB, vC, vD, vE, y, vF, dK, ka, dL, kb, kc, dM, kd int32
	var vG, vH, vI, ke, kf, o, kg, dN, kh, vJ, vK, vL, dO, ki, vM, vN int32
	var vO, T, vP, vQ, vR, vS, dP, vT, vU, U, kj, kk, vV, vW, vX, vY int32
	var dQ, kl, km, dR, dS, kn, ko, vZ, v0, v1, dT, kp, kq, kr, ks, kt int32
	var ku, v2, v3, v4, ao, z, A, kv, dU, v5, kw, kx, ky, dV, v6, kz int32
	var kA, d, e, f, kB, kC, D, E, V, kD, kE, F, kF, dW, kG, kH int32
	var kI, v7, v8, v9, dX, kJ, kK, kL, kM, kN, ap, kO, g, h, i, aq int32
	var kP, kQ, B, W, X, ar, kR, kS, kT, kU, wa, kV, wb, wc, dY, kW int32
	var as, wd, kX, kY, we, wf, wg, wh, wi, wj, kZ, dZ int32
	_, _, _, _, _ = k9, qG, vo, vF, vT
	Y = 0
	k0 = m.G0
	b = k0 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	k1 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[78])))
	if d0 == Y {
		goto aU
	}
	if d0 == l0 {
		dZ = Y
		goto s
	}
	k2 = m.G1
	k3 = m.G6
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	m.Env.PyErr_SetString(m, k4, k2+101964)
	a = m.M
	dZ = -1
s:
	m.G0 = b + 288
	return dZ
aU:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d1 + 1
aV:
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[78]))) = l0
	Z = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[79]))) = Z
	s = 1
	if Z == 0 {
		ap = s
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3 + 1
aW:
	d4 = m.G1
	d5 = m.Env.PyImport_AddModuleRef(m, d4+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[80]))) = d5
	if d5 == 0 {
		ap = s
		goto f
	}
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[81]))) = d7
	if d7 == 0 {
		ap = s
		goto f
	}
	d8 = 0
	at = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[78])))
	k6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[80])))
	k7 = m.Env.PyObject_SetAttrString(m, k5, at+84169, k6)
	a = m.M
	if d8 <= k7 {
		goto aX
	}
	g = d8
	h = s
	i = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aq == 0 {
		B = g
		W = h
		X = i
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kP {
		B = g
		W = h
		X = i
		goto g
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kQ
	if kQ != 0 {
		B = g
		W = h
		X = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	B = g
	W = h
	X = i
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto j
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kR {
		goto j
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kS
	if kS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	kT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kT {
		goto k
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kU
	if kU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	wa = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[78])))
	if kV == 0 {
		goto aY
	}
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[79])))
	if X^1|base.B2i32(wc == 0) != 0 {
		as = kV
		goto aZ
	}
	dY = m.G1
	Fn10361(m, dY+41443, W, dY+2178)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[78])))
	if kW == 0 {
		goto c
	}
	as = kW
aZ:
	wd = m.G1
	*(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[78]))) = 0
	kX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kX {
		goto c
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kY
	if kY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
c:
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[78])))
	if wj != 0 {
		goto a0
	}
	kZ = -1
a1:
	dZ = kZ
	goto s
f:
	kO = 0
	g = kO
	h = ap
	i = kO
	goto b
aX:
	k8 = m.G7
	au = *(*int32)(unsafe.Add(a, uint32(k8)))
	if au&-65536 == 51314688 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(au) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(au)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av + 41448
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 46433
	d9 = b + 80
	k9 = m.Env.PyOS_snprintf(m, d9, int32(200), av+68343, b+32)
	a = m.M
	aw = 0
	la = m.Env.PyErr_WarnEx(m, aw, d9, int32(1))
	a = m.M
	if la < aw {
		kN = aw
		goto t
	}
a2:
	ea = 0
	lb = m.G1
	eb = m.Env.PyTuple_New(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[82]))) = eb
	if eb != 0 {
		goto a3
	}
	g = ea
	h = s
	i = 0
	goto b
t:
	g = kN
	h = 1
	i = 0
	goto b
a3:
	ec = 0
	ed = m.G1
	ee = m.Env.PyBytes_FromStringAndSize(m, ed+104833, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[83]))) = ee
	if ee == 0 {
		g = ec
		h = s
		i = 0
		goto b
	}
	ef = 0
	eg = m.G1
	eh = m.Env.PyUnicode_FromStringAndSize(m, eg+104833, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[84]))) = eh
	if eh == 0 {
		g = ef
		h = s
		i = 0
		goto b
	}
	ei = 0
	l = m.Env.PyBytes_FromStringAndSize(m, ei, int32(968))
	a = m.M
	if l == 0 {
		g = ei
		h = s
		i = 0
		goto b
	}
	K = l + 16
	ej = 0
	ek = ej
	ax = ej
a4:
	lc = m.G1
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(lc+564448+ax))))
	G = ek
	aa = ld | 65280
	C = ax + 1
a5:
	if aa&1 == 0 {
		goto a6
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+564448+C))))
	*(*uint8)(unsafe.Add(a, uint32(K+G))) = uint8(lf)
	el = 1
	ac = G + el
	ad = C + el
a7:
	if 968 <= uint32(ac) {
		goto a8
	}
	if aa&512 == 0 {
		ek = ac
		ax = ad
		goto a4
	}
	G = ac
	aa = int32(uint32(aa) >> 1)
	C = ad
	goto a5
a8:
	if ad != 763 {
		goto a9
	}
	aC = 0
	ae = aC
	aD = aC
	aE = aC
ba:
	lj = m.G1
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj+563840+ae))))
	ep = lk & 31
	eq = 0
	af = m.Env.PyUnicode_DecodeUTF8(m, K+aD, ep, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if af == eq {
		ag = af
		goto u
	}
	if uint32(aE) < 50 {
		ag = af
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = ll
u:
	if ag != 0 {
		goto bb
	}
	er = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < er {
		goto h
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	if es != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	kN = 0
	goto t
a6:
	em = C + 2
	lg = m.G1
	en = lg + 564448 + C
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	ay = eo & 255
	L = int32(*(*uint8)(unsafe.Add(a, uint32(en+1))))
	if eo <= -1 {
		goto bc
	}
	az = em
	ab = L
	aA = ay
v:
	aB = ab + 3
	if aB == 0 {
		goto bd
	}
	base.MemoryCopy(m, K+G, K+(G-(aA+ab))+-3, aB)
bd:
	ac = aB + G
	ad = az
	goto a7
bc:
	if !(base.I32_extend8_s(L) < 0) {
		az = em
		ab = L & 31
		aA = L<<2&384 + ay
		goto v
	}
	lh = m.G1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(lh+564448+C+2))))
	az = C + 3
	ab = li
	aA = L<<7&16256 + ay
	goto v
w:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ap = kM
	goto f
a9:
	v7 = m.G1
	v8 = m.G6
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	m.Env.PyErr_SetString(m, v9, v7+67512)
	a = m.M
	dX = 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if kJ <= 1073741823 {
		goto be
	}
	g = 0
	h = dX
	i = 0
	goto b
bf:
	ln = m.G1
	aF = K + et
	ev = m.Env.PyBytes_FromStringAndSize(m, aF, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[85]))) = ev
	if ev == 0 {
		goto l
	}
	lo = m.G1
	ew = m.Env.PyBytes_FromStringAndSize(m, aF+15, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[86]))) = ew
	if ew == 0 {
		goto l
	}
	lp = m.G1
	ex = m.Env.PyBytes_FromStringAndSize(m, aF+31, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[87]))) = ex
	if ex == 0 {
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ey {
		goto x
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	aG = 96
bg:
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq+963796+aG)))
	ls = m.Env.PyObject_Hash(m, lr)
	a = m.M
	if ls == -1 {
		goto h
	}
	eA = aG + 4
	if eA != 708 {
		aG = eA
		goto bg
	}
	lt = m.G1
	ah = -71
	aH = lt + 964504
bh:
	if ah != -1 {
		goto bi
	}
	eB = 256
bj:
	eC = m.Env.PyLong_FromLong(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH))) = eC
	if eC == 0 {
		goto h
	}
	eD = ah + 1
	if eD != 0 {
		ah = eD
		aH = aH + 4
		goto bh
	}
	ai = 0
	lw = m.Env.PyErr_Occurred(m)
	a = m.M
	if lw != 0 {
		F = ai
		goto d
	}
	lx = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lx
	eE = 1
	N = m.Env.PyTuple_Pack(m, eE, b+16)
	a = m.M
	if N == 0 {
		goto bk
	}
	eF = m.G1
	eG = Fn10352(m, 0, eF+837888, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[88]))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eH {
		eJ = eG
		goto bl
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eI
	if eI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bm:
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[88])))
	eJ = lz
bl:
	if eJ != 0 {
		goto y
	}
bk:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto y
	}
	g = ai
	h = eE
	i = 1
	goto b
bb:
	lm = m.G1
	*(*int32)(unsafe.Add(a, uint32(lm+963796+ae+96))) = ag
	et = aD + ep
	eu = aE + 1
	if eu != 150 {
		ae = ae + 4
		aD = et
		aE = eu
		goto ba
	}
	goto bf
l:
	dW = 1
	kG = *(*int32)(unsafe.Add(a, uint32(l)))
	if kG <= 1073741823 {
		goto bn
	}
	g = 0
	h = dW
	i = 0
	goto b
bi:
	lu = m.G1
	lv = int32(*(*int8)(unsafe.Add(a, uint32(lu+565216+ah+71))))
	eB = lv
	goto bj
d:
	kF = 1
	g = F
	h = kF
	i = kF
	goto b
y:
	lB = m.Env.PyErr_Occurred(m)
	a = m.M
	if lB != 0 {
		F = ai
		goto d
	}
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[89])))
	if lD == 0 {
		goto z
	}
	aI = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[78])))
	lF = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90])))
	lG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[91])))
	lH = m.Env.PyObject_SetAttr(m, lE, lF, lG)
	a = m.M
	if 0 <= lH {
		goto z
	}
	ao = 1
m:
	g = 0
	h = ao
	i = 1
	goto b
i:
	V = 0
	if E == V {
		g = V
		h = D
		i = j
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kD {
		g = V
		h = D
		i = j
		goto b
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kE
	if kE != 0 {
		g = V
		h = D
		i = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = V
	h = D
	i = j
	goto b
a:
	kB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kB {
		D = e
		E = f
		goto i
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kC
	if kC != 0 {
		D = e
		E = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = e
	E = f
	goto i
e:
	kv = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[92])))
	v5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[92]))) = v5
	kw = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kw {
		goto A
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = kx
	if kx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
A:
	ky = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[93])))
	v6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[93]))) = v6
	kz = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kz {
		goto B
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = kA
	if kA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
B:
	if r == 0 {
		D = z
		E = A
		goto i
	}
	d = r
	e = z
	f = A
	goto a
z:
	aJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aJ == 0 {
		F = ai
		goto d
	}
	lI = m.G1
	lJ = m.Env.PyDict_GetItemString(m, aJ, lI+41448)
	a = m.M
	if lJ != 0 {
		goto bo
	}
	eK = 0
	eL = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[78])))
	lL = m.Env.PyDict_SetItemString(m, aJ, eL+41448, lK)
	a = m.M
	if lL < eK {
		F = eK
		goto d
	}
bo:
	q = m.G1
	aK = m.G11
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96]))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97]))) = q + 964484
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98]))) = q + 964460
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99]))) = q + 964456
	eM = 0
	lM = Fn10353(m)
	a = m.M
	if lM < eM {
		F = eM
		goto d
	}
	lN = m.G1
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[92]))) = eN
	aj = *(*int32)(unsafe.Add(a, uint32(eN)))
	if aj < 1073741824 {
		goto bp
	}
	lO = m.G1
	lP = m.G5
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[93]))) = lP
C:
	aL = 0
	j = 1
	lS = Fn10354(m)
	a = m.M
	if aL <= lS {
		goto bq
	}
	g = aL
	h = 1
	i = j
	goto b
bp:
	lQ = m.G1
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[93]))) = eO
	*(*int32)(unsafe.Add(a, uint32(eO))) = aj + 1
	if aj == 1073741823 {
		goto C
	}
	lR = m.G5
	*(*int32)(unsafe.Add(a, uint32(lR))) = aj + 2
	goto C
bq:
	O = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lX
	H = Fn10355(m, b+80)
	a = m.M
	if H == 0 {
		g = aL
		h = 4
		i = j
		goto b
	}
	eP = 0
	eQ = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[79])))
	lZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[105])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, H)
	a = m.M
	if !(eP <= l1) {
		d = H
		e = 4
		f = eP
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eR {
		goto D
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eS
	if eS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	eT = 0
	aM = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[79])))
	l3 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[106])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[107])))
	l5 = m.Env.PyDict_SetItem(m, l2, l3, l4)
	a = m.M
	if !(eT <= l5) {
		g = eT
		h = 7
		i = j
		goto b
	}
	eU = 0
	aN = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[79])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[108])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109])))
	l9 = m.Env.PyDict_SetItem(m, l6, l7, l8)
	a = m.M
	if !(eU <= l9) {
		g = eU
		h = 8
		i = j
		goto b
	}
	eV = 0
	aO = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
	mb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[110])))
	mc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	md = m.Env.PyDict_SetItem(m, ma, mb, mc)
	a = m.M
	if !(eV <= md) {
		g = eV
		h = 9
		i = j
		goto b
	}
	eW = 0
	aP = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[79])))
	mf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[112])))
	mg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[113])))
	mh = m.Env.PyDict_SetItem(m, me, mf, mg)
	a = m.M
	if !(eW <= mh) {
		g = eW
		h = 10
		i = j
		goto b
	}
	eX = 0
	aQ = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[79])))
	mj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[114])))
	mk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[115])))
	ml = m.Env.PyDict_SetItem(m, mi, mj, mk)
	a = m.M
	if !(eX <= ml) {
		g = eX
		h = 11
		i = j
		goto b
	}
	eY = 0
	aR = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[79])))
	mn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	mo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[117])))
	mp = m.Env.PyDict_SetItem(m, mm, mn, mo)
	a = m.M
	if !(eY <= mp) {
		g = eY
		h = 12
		i = j
		goto b
	}
	eZ = 0
	aS = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	mr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[118])))
	ms = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[119])))
	mt = m.Env.PyDict_SetItem(m, mq, mr, ms)
	a = m.M
	if !(eZ <= mt) {
		g = eZ
		h = 13
		i = j
		goto b
	}
	e0 = 0
	aT = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[79])))
	mv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[120])))
	mw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[121])))
	mx = m.Env.PyDict_SetItem(m, mu, mv, mw)
	a = m.M
	if !(e0 <= mx) {
		g = e0
		h = 14
		i = j
		goto b
	}
	e1 = 0
	aU = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	mz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[122])))
	mA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[123])))
	mB = m.Env.PyDict_SetItem(m, my, mz, mA)
	a = m.M
	if !(e1 <= mB) {
		g = e1
		h = 15
		i = j
		goto b
	}
	e2 = 0
	aV = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[79])))
	mD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[124])))
	mE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[125])))
	mF = m.Env.PyDict_SetItem(m, mC, mD, mE)
	a = m.M
	if !(e2 <= mF) {
		g = e2
		h = 16
		i = j
		goto b
	}
	e3 = 0
	aW = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[79])))
	mH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[126])))
	mI = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[127])))
	mJ = m.Env.PyDict_SetItem(m, mG, mH, mI)
	a = m.M
	if !(e3 <= mJ) {
		g = e3
		h = 17
		i = j
		goto b
	}
	e4 = 0
	aX = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[79])))
	mL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[128])))
	mM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[129])))
	mN = m.Env.PyDict_SetItem(m, mK, mL, mM)
	a = m.M
	if !(e4 <= mN) {
		g = e4
		h = 18
		i = j
		goto b
	}
	e5 = 0
	aY = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[79])))
	mP = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	mQ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[131])))
	mR = m.Env.PyDict_SetItem(m, mO, mP, mQ)
	a = m.M
	if !(e5 <= mR) {
		g = e5
		h = 19
		i = j
		goto b
	}
	e6 = 0
	aZ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[79])))
	mT = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[132])))
	mU = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[133])))
	mV = m.Env.PyDict_SetItem(m, mS, mT, mU)
	a = m.M
	if !(e6 <= mV) {
		g = e6
		h = 20
		i = j
		goto b
	}
	e7 = 0
	a0 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[79])))
	mX = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	mY = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	mZ = m.Env.PyDict_SetItem(m, mW, mX, mY)
	a = m.M
	if !(e7 <= mZ) {
		g = e7
		h = 21
		i = j
		goto b
	}
	e8 = 0
	a1 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	m1 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[136])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[137])))
	m3 = m.Env.PyDict_SetItem(m, m0, m1, m2)
	a = m.M
	if !(e8 <= m3) {
		g = e8
		h = 22
		i = j
		goto b
	}
	e9 = 0
	a2 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[79])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[138])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[139])))
	m7 = m.Env.PyDict_SetItem(m, m4, m5, m6)
	a = m.M
	if !(e9 <= m7) {
		g = e9
		h = 23
		i = j
		goto b
	}
	fa = 0
	a3 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	na = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[141])))
	nb = m.Env.PyDict_SetItem(m, m8, m9, na)
	a = m.M
	if !(fa <= nb) {
		g = fa
		h = 24
		i = j
		goto b
	}
	fb = 0
	a4 = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[79])))
	nd = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[142])))
	ne = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[143])))
	nf = m.Env.PyDict_SetItem(m, nc, nd, ne)
	a = m.M
	if !(fb <= nf) {
		g = fb
		h = 25
		i = j
		goto b
	}
	fc = 0
	a5 = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[79])))
	nh = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[144])))
	ni = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
	nj = m.Env.PyDict_SetItem(m, ng, nh, ni)
	a = m.M
	if !(fc <= nj) {
		g = fc
		h = 26
		i = j
		goto b
	}
	fd = 0
	a6 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[79])))
	nl = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[146])))
	nm = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[147])))
	nn = m.Env.PyDict_SetItem(m, nk, nl, nm)
	a = m.M
	if !(fd <= nn) {
		g = fd
		h = 27
		i = j
		goto b
	}
	fe = 0
	a7 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[79])))
	np = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[148])))
	nq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[149])))
	nr = m.Env.PyDict_SetItem(m, no, np, nq)
	a = m.M
	if !(fe <= nr) {
		g = fe
		h = 28
		i = j
		goto b
	}
	ff = 0
	a8 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[79])))
	nt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[150])))
	nu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[151])))
	nv = m.Env.PyDict_SetItem(m, ns, nt, nu)
	a = m.M
	if !(ff <= nv) {
		g = ff
		h = 29
		i = j
		goto b
	}
	fg = 0
	a9 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[79])))
	nx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[152])))
	ny = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[153])))
	nz = m.Env.PyDict_SetItem(m, nw, nx, ny)
	a = m.M
	if !(fg <= nz) {
		g = fg
		h = 30
		i = j
		goto b
	}
	fh = 0
	ba = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
	nB = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[154])))
	nC = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[155])))
	nD = m.Env.PyDict_SetItem(m, nA, nB, nC)
	a = m.M
	if !(fh <= nD) {
		g = fh
		h = 31
		i = j
		goto b
	}
	fi = 0
	bb = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
	nF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[156])))
	nG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[157])))
	nH = m.Env.PyDict_SetItem(m, nE, nF, nG)
	a = m.M
	if !(fi <= nH) {
		g = fi
		h = 32
		i = j
		goto b
	}
	fj = 0
	bc = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[79])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[158])))
	nK = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[159])))
	nL = m.Env.PyDict_SetItem(m, nI, nJ, nK)
	a = m.M
	if !(fj <= nL) {
		g = fj
		h = 33
		i = j
		goto b
	}
	fk = 0
	bd = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[79])))
	nN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[160])))
	nO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[161])))
	nP = m.Env.PyDict_SetItem(m, nM, nN, nO)
	a = m.M
	if !(fk <= nP) {
		g = fk
		h = 34
		i = j
		goto b
	}
	fl = 0
	be = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	nR = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[162])))
	nS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[163])))
	nT = m.Env.PyDict_SetItem(m, nQ, nR, nS)
	a = m.M
	if !(fl <= nT) {
		g = fl
		h = 35
		i = j
		goto b
	}
	fm = 0
	bf = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[79])))
	nV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[164])))
	nW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[165])))
	nX = m.Env.PyDict_SetItem(m, nU, nV, nW)
	a = m.M
	if !(fm <= nX) {
		g = fm
		h = 36
		i = j
		goto b
	}
	fn = 0
	bg = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[79])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[166])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[167])))
	n1 = m.Env.PyDict_SetItem(m, nY, nZ, n0)
	a = m.M
	if !(fn <= n1) {
		g = fn
		h = 37
		i = j
		goto b
	}
	fo = 0
	bh = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[79])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[168])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(fo <= n5) {
		g = fo
		h = 38
		i = j
		goto b
	}
	fp = 0
	bi = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[79])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[170])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[171])))
	n9 = m.Env.PyDict_SetItem(m, n6, n7, n8)
	a = m.M
	if !(fp <= n9) {
		g = fp
		h = 39
		i = j
		goto b
	}
	fq = 0
	bj = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[79])))
	ob = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[172])))
	oc = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[173])))
	od = m.Env.PyDict_SetItem(m, oa, ob, oc)
	a = m.M
	if !(fq <= od) {
		g = fq
		h = 40
		i = j
		goto b
	}
	fr = 0
	bk = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[79])))
	of = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[174])))
	og = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[175])))
	oh = m.Env.PyDict_SetItem(m, oe, of, og)
	a = m.M
	if !(fr <= oh) {
		g = fr
		h = 41
		i = j
		goto b
	}
	fs = 0
	bl = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[79])))
	oj = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[176])))
	ok = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[177])))
	ol = m.Env.PyDict_SetItem(m, oi, oj, ok)
	a = m.M
	if !(fs <= ol) {
		g = fs
		h = 42
		i = j
		goto b
	}
	ft = 0
	bm = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	on = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[178])))
	oo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[179])))
	op = m.Env.PyDict_SetItem(m, om, on, oo)
	a = m.M
	if !(ft <= op) {
		g = ft
		h = 43
		i = j
		goto b
	}
	fu = 0
	bn = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[79])))
	or = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[180])))
	os = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[181])))
	ot = m.Env.PyDict_SetItem(m, oq, or, os)
	a = m.M
	if !(fu <= ot) {
		g = fu
		h = 44
		i = j
		goto b
	}
	fv = 0
	bo = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[79])))
	ov = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[182])))
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[183])))
	ox = m.Env.PyDict_SetItem(m, ou, ov, ow)
	a = m.M
	if !(fv <= ox) {
		g = fv
		h = 45
		i = j
		goto b
	}
	fw = 0
	bp = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[79])))
	oz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[184])))
	oA = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[185])))
	oB = m.Env.PyDict_SetItem(m, oy, oz, oA)
	a = m.M
	if !(fw <= oB) {
		g = fw
		h = 46
		i = j
		goto b
	}
	fx = 0
	bq = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[79])))
	oD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[186])))
	oE = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[187])))
	oF = m.Env.PyDict_SetItem(m, oC, oD, oE)
	a = m.M
	if !(fx <= oF) {
		g = fx
		h = 47
		i = j
		goto b
	}
	fy = 0
	br = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79])))
	oH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[188])))
	oI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[189])))
	oJ = m.Env.PyDict_SetItem(m, oG, oH, oI)
	a = m.M
	if !(fy <= oJ) {
		g = fy
		h = 48
		i = j
		goto b
	}
	fz = 0
	bs = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	oL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[190])))
	oM = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[191])))
	oN = m.Env.PyDict_SetItem(m, oK, oL, oM)
	a = m.M
	if !(fz <= oN) {
		g = fz
		h = 49
		i = j
		goto b
	}
	fA = 0
	bt = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[79])))
	oP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[192])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[193])))
	oR = m.Env.PyDict_SetItem(m, oO, oP, oQ)
	a = m.M
	if !(fA <= oR) {
		g = fA
		h = 50
		i = j
		goto b
	}
	fB = 0
	bu = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[79])))
	oT = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[194])))
	oU = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[195])))
	oV = m.Env.PyDict_SetItem(m, oS, oT, oU)
	a = m.M
	if !(fB <= oV) {
		g = fB
		h = 51
		i = j
		goto b
	}
	fC = 0
	bv = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[79])))
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[196])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[197])))
	oZ = m.Env.PyDict_SetItem(m, oW, oX, oY)
	a = m.M
	if !(fC <= oZ) {
		g = fC
		h = 52
		i = j
		goto b
	}
	fD = 0
	bw = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[79])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[198])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	o3 = m.Env.PyDict_SetItem(m, o0, o1, o2)
	a = m.M
	if !(fD <= o3) {
		g = fD
		h = 53
		i = j
		goto b
	}
	fE = 0
	bx = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[79])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[200])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[201])))
	o7 = m.Env.PyDict_SetItem(m, o4, o5, o6)
	a = m.M
	if !(fE <= o7) {
		g = fE
		h = 54
		i = j
		goto b
	}
	fF = 0
	by = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[79])))
	o9 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[202])))
	pa = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[203])))
	pb = m.Env.PyDict_SetItem(m, o8, o9, pa)
	a = m.M
	if !(fF <= pb) {
		g = fF
		h = 55
		i = j
		goto b
	}
	fG = 0
	bz = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[79])))
	pd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[204])))
	pe = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[205])))
	pf = m.Env.PyDict_SetItem(m, pc, pd, pe)
	a = m.M
	if !(fG <= pf) {
		g = fG
		h = 56
		i = j
		goto b
	}
	fH = 0
	bA = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
	ph = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[206])))
	pi = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[207])))
	pj = m.Env.PyDict_SetItem(m, pg, ph, pi)
	a = m.M
	if !(fH <= pj) {
		g = fH
		h = 57
		i = j
		goto b
	}
	fI = 0
	bB = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	pl = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[208])))
	pm = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[209])))
	pn = m.Env.PyDict_SetItem(m, pk, pl, pm)
	a = m.M
	if !(fI <= pn) {
		g = fI
		h = 58
		i = j
		goto b
	}
	fJ = 0
	bC = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[79])))
	pp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[210])))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[211])))
	pr = m.Env.PyDict_SetItem(m, po, pp, pq)
	a = m.M
	if !(fJ <= pr) {
		g = fJ
		h = 59
		i = j
		goto b
	}
	fK = 0
	bD = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[79])))
	pt = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[212])))
	pu = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[213])))
	pv = m.Env.PyDict_SetItem(m, ps, pt, pu)
	a = m.M
	if !(fK <= pv) {
		g = fK
		h = 60
		i = j
		goto b
	}
	fL = 0
	bE = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	px = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[214])))
	py = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[215])))
	pz = m.Env.PyDict_SetItem(m, pw, px, py)
	a = m.M
	if !(fL <= pz) {
		g = fL
		h = 61
		i = j
		goto b
	}
	fM = 0
	bF = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[79])))
	pB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[216])))
	pC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[217])))
	pD = m.Env.PyDict_SetItem(m, pA, pB, pC)
	a = m.M
	if !(fM <= pD) {
		g = fM
		h = 62
		i = j
		goto b
	}
	fN = 0
	bG = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[79])))
	pF = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[218])))
	pG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[219])))
	pH = m.Env.PyDict_SetItem(m, pE, pF, pG)
	a = m.M
	if !(fN <= pH) {
		g = fN
		h = 63
		i = j
		goto b
	}
	fO = 0
	bH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[79])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[220])))
	pK = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[221])))
	pL = m.Env.PyDict_SetItem(m, pI, pJ, pK)
	a = m.M
	if !(fO <= pL) {
		g = fO
		h = 64
		i = j
		goto b
	}
	fP = 0
	bI = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[79])))
	pN = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[222])))
	pO = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[223])))
	pP = m.Env.PyDict_SetItem(m, pM, pN, pO)
	a = m.M
	if !(fP <= pP) {
		g = fP
		h = 65
		i = j
		goto b
	}
	fQ = 0
	bJ = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[79])))
	pR = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[224])))
	pS = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[225])))
	pT = m.Env.PyDict_SetItem(m, pQ, pR, pS)
	a = m.M
	if !(fQ <= pT) {
		g = fQ
		h = 66
		i = j
		goto b
	}
	fR = 0
	bK = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[79])))
	pV = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[226])))
	pW = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[227])))
	pX = m.Env.PyDict_SetItem(m, pU, pV, pW)
	a = m.M
	if !(fR <= pX) {
		g = fR
		h = 67
		i = j
		goto b
	}
	fS = 0
	bL = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[79])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[228])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[229])))
	p1 = m.Env.PyDict_SetItem(m, pY, pZ, p0)
	a = m.M
	if !(fS <= p1) {
		g = fS
		h = 68
		i = j
		goto b
	}
	fT = 0
	bM = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[79])))
	p3 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[230])))
	p4 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[231])))
	p5 = m.Env.PyDict_SetItem(m, p2, p3, p4)
	a = m.M
	if !(fT <= p5) {
		g = fT
		h = 69
		i = j
		goto b
	}
	fU = 0
	bN = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[79])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[232])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[233])))
	p9 = m.Env.PyDict_SetItem(m, p6, p7, p8)
	a = m.M
	if !(fU <= p9) {
		g = fU
		h = 70
		i = j
		goto b
	}
	fV = 0
	bO = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[79])))
	qb = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[234])))
	qc = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[235])))
	qd = m.Env.PyDict_SetItem(m, qa, qb, qc)
	a = m.M
	if !(fV <= qd) {
		g = fV
		h = 71
		i = j
		goto b
	}
	fW = 0
	bP = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79])))
	qf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[236])))
	qg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[237])))
	qh = m.Env.PyDict_SetItem(m, qe, qf, qg)
	a = m.M
	if !(fW <= qh) {
		g = fW
		h = 72
		i = j
		goto b
	}
	fX = 0
	bQ = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[79])))
	qj = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[238])))
	qk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[239])))
	ql = m.Env.PyDict_SetItem(m, qi, qj, qk)
	a = m.M
	if !(fX <= ql) {
		g = fX
		h = 73
		i = j
		goto b
	}
	fY = 0
	bR = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[79])))
	qn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[240])))
	qo = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[241])))
	qp = m.Env.PyDict_SetItem(m, qm, qn, qo)
	a = m.M
	if !(fY <= qp) {
		g = fY
		h = 75
		i = j
		goto b
	}
	fZ = 0
	bS = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[79])))
	qr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[242])))
	qs = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[243])))
	qt = m.Env.PyDict_SetItem(m, qq, qr, qs)
	a = m.M
	if !(fZ <= qt) {
		g = fZ
		h = 76
		i = j
		goto b
	}
	f0 = 0
	bT = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[79])))
	qv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[244])))
	qw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[245])))
	qx = m.Env.PyDict_SetItem(m, qu, qv, qw)
	a = m.M
	if !(f0 <= qx) {
		g = f0
		h = 77
		i = j
		goto b
	}
	f1 = 0
	bU = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[79])))
	qz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[246])))
	qA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[247])))
	qB = m.Env.PyDict_SetItem(m, qy, qz, qA)
	a = m.M
	if !(f1 <= qB) {
		g = f1
		h = 79
		i = j
		goto b
	}
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		z = 81
		A = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qC = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[79])))
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = f2 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	qD = m.G5
	if t == qD {
		f3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = f3 + 16426
		qE = m.G4
		qF = *(*int32)(unsafe.Add(a, uint32(qE)))
		qG = m.Env.PyErr_Format(m, qF, f3+104538, b)
		a = m.M
		z = 82
		A = 0
		goto e
	}
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[248])))
	f4 = Fn10356(m, t, qI, b+72, b+68)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f4
	f5 = 82
	if f4 == 0 {
		z = f5
		A = 0
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f8
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f8
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+72))
n:
	qL = Fn10357(m, u, qK, b+76, b+60, b+64, qJ)
	a = m.M
	switch qL + 1 {
	case 0:
		z = f5
		A = u
		goto e
	case 1:
		goto bs
	default:
	}
	f9 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[92])))
	qM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[92]))) = qM
	ga = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ga {
		goto F
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gb
	if gb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	gc = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[93])))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[93]))) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gd {
		v = bX
		goto G
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ge
	if ge != 0 {
		v = bX
		goto G
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[93])))
	v = qO
G:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P < 1073741824 {
		goto bt
	}
	qP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+84))
	ak = qQ
o:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	if ak&16777216 == gf {
		goto n
	}
	qS = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		gh = al
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gg + 1
	qT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gh = qT
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gh
	gi = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[250])))
	gj = 0
	p = m.Env.PyObject_VectorcallMethod(m, qV, b+80, int32(-2147483646), gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	qW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn10350(m, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gj
	if p != 0 {
		goto bv
	}
	z = 83
	A = u
	goto e
bw:
	z = 81
	A = u
	goto e
H:
	ks = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ks {
		goto I
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kt
	if kt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if kr != 0 {
		goto n
	}
	ku = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[93])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[92])))
	v4 = m.Env.PyDict_SetItem(m, r, v2, v3)
	a = m.M
	if v4 == 0 {
		goto n
	}
	goto bw
bs:
	gl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gl {
		goto J
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gm
	if gm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	gn = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[92])))
	q1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[92]))) = q1
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		goto K
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	if gq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
K:
	gr = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[93])))
	q2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[93]))) = q2
	gs = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gs {
		goto L
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gt
	if gt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
L:
	gu = 0
	gv = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[79])))
	q4 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[100])))
	q5 = m.Env.PyDict_SetItem(m, q3, q4, r)
	a = m.M
	if gu <= q5 {
		goto bx
	}
	d = r
	e = 81
	f = gu
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
	qR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(qR)+84))
	if P == 1073741823 {
		ak = bY
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P != 0 {
		ak = bY
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ak = bY
	goto o
bv:
	qX = m.G9
	if p == qX {
		goto M
	}
	qY = m.G10
	if p == qY {
		goto M
	}
	qZ = m.G5
	if p != qZ {
		goto by
	}
M:
	q0 = m.G9
	kr = base.B2i32(p == q0)
	goto H
by:
	gk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= gk {
		kr = gk
		goto H
	}
	z = 83
	A = u
	goto e
bx:
	gw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gw {
		goto N
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gx
	if gx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[105])))
	w = Fn10358(m, q7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if w != 0 {
		goto bz
	}
	gD = 0
bA:
	B = gD
	W = 84
	X = 1
	goto g
bB:
	re = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[251])))
	rf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(rf)+72))
	if gF == 0 {
		goto bC
	}
	rg = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, x, gE)
	a = m.M
	I = rg
bD:
	b2 = 84
	if I != 0 {
		goto bE
	}
	g = x
	h = b2
	i = 1
	goto b
bz:
	q8 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[252])))
	q9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if gz == 0 {
		goto bF
	}
	ra = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, w, gy)
	a = m.M
	b1 = ra
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	if b1 != 0 {
		goto bH
	}
	g = 0
	h = 84
	i = 1
	goto b
bF:
	rb = m.Env.PyObject_GetAttr(m, w, gy)
	a = m.M
	b1 = rb
	goto bG
bH:
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto O
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gC
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[100])))
	x = Fn10358(m, rd)
	a = m.M
	if x != 0 {
		goto bB
	}
	gD = gC
	goto bA
bC:
	rh = m.Env.PyObject_GetAttr(m, x, gE)
	a = m.M
	I = rh
	goto bD
bE:
	gG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gG {
		goto P
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gH
	if gH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = Fn10359(m, I, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	gI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gI {
		goto Q
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gJ
	if gJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if J == 0 {
		ao = b2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	ri = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = Fn10359(m, ri, b+84, -2147483647)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gK {
		goto R
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gL
	if gL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gM {
		goto S
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gN
	if gN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
S:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	if am == 0 {
		g = b4
		h = b2
		i = 1
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto T
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
T:
	c = m.Env.X_PyDict_NewPresized(m, int32(48))
	a = m.M
	if c == 0 {
		g = b4
		h = 87
		i = 1
		goto b
	}
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[214])))
	b5 = Fn10358(m, rk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b5
	k = 87
	if b5 == 0 {
		d = c
		e = k
		f = 0
		goto a
	}
	gQ = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[253])))
	rn = m.Env.PyDict_SetItem(m, c, rm, b5)
	a = m.M
	if rn < gQ {
		d = c
		e = k
		f = gQ
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gR {
		goto U
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gS
	if gS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
U:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gT
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[162])))
	b7 = Fn10358(m, rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	if b7 == 0 {
		d = c
		e = 88
		f = gT
		goto a
	}
	gU = 0
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[254])))
	rs = m.Env.PyDict_SetItem(m, c, rr, b7)
	a = m.M
	if rs < gU {
		d = c
		e = k
		f = gU
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gV {
		goto V
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gW
	if gW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
V:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gX
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[154])))
	b9 = Fn10358(m, ru)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	if b9 == 0 {
		d = c
		e = 89
		f = gX
		goto a
	}
	gY = 0
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[255])))
	rx = m.Env.PyDict_SetItem(m, c, rw, b9)
	a = m.M
	if rx < gY {
		d = c
		e = k
		f = gY
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gZ {
		goto W
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = g0
	if g0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
W:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g1
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[186])))
	cb = Fn10358(m, rz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	if cb == 0 {
		d = c
		e = 90
		f = g1
		goto a
	}
	g2 = 0
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[256])))
	rC = m.Env.PyDict_SetItem(m, c, rB, cb)
	a = m.M
	if rC < g2 {
		d = c
		e = k
		f = g2
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g3 {
		goto X
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4
	if g4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
X:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g5
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[144])))
	cd = Fn10358(m, rE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	if cd == 0 {
		d = c
		e = 91
		f = g5
		goto a
	}
	g6 = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[257])))
	rH = m.Env.PyDict_SetItem(m, c, rG, cd)
	a = m.M
	if rH < g6 {
		d = c
		e = k
		f = g6
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < g7 {
		goto Y
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = g8
	if g8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
Y:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g9
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[188])))
	cf = Fn10358(m, rJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	if cf == 0 {
		d = c
		e = 92
		f = g9
		goto a
	}
	ha = 0
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[258])))
	rM = m.Env.PyDict_SetItem(m, c, rL, cf)
	a = m.M
	if rM < ha {
		d = c
		e = k
		f = ha
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hb = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hb {
		goto Z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hc
	if hc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Z:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hd
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[120])))
	ch = Fn10358(m, rO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	if ch == 0 {
		d = c
		e = 93
		f = hd
		goto a
	}
	he = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[259])))
	rR = m.Env.PyDict_SetItem(m, c, rQ, ch)
	a = m.M
	if rR < he {
		d = c
		e = k
		f = he
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hf = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hf {
		goto aa
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hg
	if hg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aa:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hh
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[122])))
	cj = Fn10358(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	if cj == 0 {
		d = c
		e = 94
		f = hh
		goto a
	}
	hi = 0
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[260])))
	rW = m.Env.PyDict_SetItem(m, c, rV, cj)
	a = m.M
	if rW < hi {
		d = c
		e = k
		f = hi
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hj {
		goto ab
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hk
	if hk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ab:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hl
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[138])))
	cl = Fn10358(m, rY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	if cl == 0 {
		d = c
		e = 95
		f = hl
		goto a
	}
	hm = 0
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[261])))
	r1 = m.Env.PyDict_SetItem(m, c, r0, cl)
	a = m.M
	if r1 < hm {
		d = c
		e = k
		f = hm
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hn = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hn {
		goto ac
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ho
	if ho != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ac:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[176])))
	cn = Fn10358(m, r3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	if cn == 0 {
		d = c
		e = 96
		f = hp
		goto a
	}
	hq = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[262])))
	r6 = m.Env.PyDict_SetItem(m, c, r5, cn)
	a = m.M
	if r6 < hq {
		d = c
		e = k
		f = hq
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hr = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hr {
		goto ad
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hs
	if hs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ad:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ht
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[198])))
	cp = Fn10358(m, r8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cp
	if cp == 0 {
		d = c
		e = 97
		f = ht
		goto a
	}
	hu = 0
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[263])))
	sb = m.Env.PyDict_SetItem(m, c, sa, cp)
	a = m.M
	if sb < hu {
		d = c
		e = k
		f = hu
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hv = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hv {
		goto ae
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hw
	if hw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ae:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hx
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[182])))
	cr = Fn10358(m, sd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	if cr == 0 {
		d = c
		e = 98
		f = hx
		goto a
	}
	hy = 0
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[264])))
	sg = m.Env.PyDict_SetItem(m, c, sf, cr)
	a = m.M
	if sg < hy {
		d = c
		e = k
		f = hy
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hz {
		goto af
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hA
	if hA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
af:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hB
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[134])))
	ct = Fn10358(m, si)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	if ct == 0 {
		d = c
		e = 99
		f = hB
		goto a
	}
	hC = 0
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[265])))
	sl = m.Env.PyDict_SetItem(m, c, sk, ct)
	a = m.M
	if sl < hC {
		d = c
		e = k
		f = hC
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hD = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hD {
		goto ag
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hE
	if hE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ag:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hF
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[178])))
	cv = Fn10358(m, sn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	if cv == 0 {
		d = c
		e = 100
		f = hF
		goto a
	}
	hG = 0
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[266])))
	sq = m.Env.PyDict_SetItem(m, c, sp, cv)
	a = m.M
	if sq < hG {
		d = c
		e = k
		f = hG
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hH {
		goto ah
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hI
	if hI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ah:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hJ
	sr = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[130])))
	cx = Fn10358(m, ss)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	if cx == 0 {
		d = c
		e = 101
		f = hJ
		goto a
	}
	hK = 0
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[267])))
	sv = m.Env.PyDict_SetItem(m, c, su, cx)
	a = m.M
	if sv < hK {
		d = c
		e = k
		f = hK
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hL = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hL {
		goto ai
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hM
	if hM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ai:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hN
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[136])))
	cz = Fn10358(m, sx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cz
	if cz == 0 {
		d = c
		e = 102
		f = hN
		goto a
	}
	hO = 0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[268])))
	sA = m.Env.PyDict_SetItem(m, c, sz, cz)
	a = m.M
	if sA < hO {
		d = c
		e = k
		f = hO
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hP = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hP {
		goto aj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hQ
	if hQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aj:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hR
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[180])))
	cB = Fn10358(m, sC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	if cB == 0 {
		d = c
		e = 103
		f = hR
		goto a
	}
	hS = 0
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[269])))
	sF = m.Env.PyDict_SetItem(m, c, sE, cB)
	a = m.M
	if sF < hS {
		d = c
		e = k
		f = hS
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hT = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hT {
		goto ak
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hU
	if hU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ak:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[208])))
	cD = Fn10358(m, sH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cD
	if cD == 0 {
		d = c
		e = 104
		f = hV
		goto a
	}
	hW = 0
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[270])))
	sK = m.Env.PyDict_SetItem(m, c, sJ, cD)
	a = m.M
	if sK < hW {
		d = c
		e = k
		f = hW
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hX {
		goto al
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hY
	if hY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
al:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hZ
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[152])))
	cF = Fn10358(m, sM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if cF == 0 {
		d = c
		e = 105
		f = hZ
		goto a
	}
	h0 = 0
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[271])))
	sP = m.Env.PyDict_SetItem(m, c, sO, cF)
	a = m.M
	if sP < h0 {
		d = c
		e = k
		f = h0
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto am
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = h2
	if h2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
am:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h3
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[210])))
	cH = Fn10358(m, sR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cH
	if cH == 0 {
		d = c
		e = 106
		f = h3
		goto a
	}
	h4 = 0
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[272])))
	sU = m.Env.PyDict_SetItem(m, c, sT, cH)
	a = m.M
	if sU < h4 {
		d = c
		e = k
		f = h4
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < h5 {
		goto an
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = h6
	if h6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
an:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h7
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[140])))
	cJ = Fn10358(m, sW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cJ
	if cJ == 0 {
		d = c
		e = 107
		f = h7
		goto a
	}
	h8 = 0
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[273])))
	sZ = m.Env.PyDict_SetItem(m, c, sY, cJ)
	a = m.M
	if sZ < h8 {
		d = c
		e = k
		f = h8
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < h9 {
		goto ao
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ia
	if ia != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ao:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ib
	s0 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[200])))
	cL = Fn10358(m, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	if cL == 0 {
		d = c
		e = 108
		f = ib
		goto a
	}
	ic = 0
	s2 = m.G1
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[274])))
	s4 = m.Env.PyDict_SetItem(m, c, s3, cL)
	a = m.M
	if s4 < ic {
		d = c
		e = k
		f = ic
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	id = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < id {
		goto ap
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ie
	if ie != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ap:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ig
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[202])))
	cN = Fn10358(m, s6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN
	if cN == 0 {
		d = c
		e = 109
		f = ig
		goto a
	}
	ih = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[275])))
	s9 = m.Env.PyDict_SetItem(m, c, s8, cN)
	a = m.M
	if s9 < ih {
		d = c
		e = k
		f = ih
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ii = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ii {
		goto aq
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = ij
	if ij != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aq:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ik
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[184])))
	cP = Fn10358(m, tb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	if cP == 0 {
		d = c
		e = 110
		f = ik
		goto a
	}
	il = 0
	tc = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[276])))
	te = m.Env.PyDict_SetItem(m, c, td, cP)
	a = m.M
	if te < il {
		d = c
		e = k
		f = il
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	im = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ar:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = io
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[128])))
	cR = Fn10358(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cR
	if cR == 0 {
		d = c
		e = 111
		f = io
		goto a
	}
	ip = 0
	th = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[277])))
	tj = m.Env.PyDict_SetItem(m, c, ti, cR)
	a = m.M
	if tj < ip {
		d = c
		e = k
		f = ip
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iq = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iq {
		goto as
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = ir
	if ir != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
as:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = is
	tk = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[212])))
	cT = Fn10358(m, tl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	if cT == 0 {
		d = c
		e = 112
		f = is
		goto a
	}
	it = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[278])))
	to = m.Env.PyDict_SetItem(m, c, tn, cT)
	a = m.M
	if to < it {
		d = c
		e = k
		f = it
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iu = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iu {
		goto at
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = iv
	if iv != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
at:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iw
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[132])))
	cV = Fn10358(m, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	if cV == 0 {
		d = c
		e = 113
		f = iw
		goto a
	}
	ix = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[279])))
	tt = m.Env.PyDict_SetItem(m, c, ts, cV)
	a = m.M
	if tt < ix {
		d = c
		e = k
		f = ix
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iy = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iy {
		goto au
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iz
	if iz != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
au:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iA
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[146])))
	cX = Fn10358(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cX
	if cX == 0 {
		d = c
		e = 114
		f = iA
		goto a
	}
	iB = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[280])))
	ty = m.Env.PyDict_SetItem(m, c, tx, cX)
	a = m.M
	if ty < iB {
		d = c
		e = k
		f = iB
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iC = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iC {
		goto av
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iD
	if iD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
av:
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iE
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[172])))
	cZ = Fn10358(m, tA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	if cZ == 0 {
		d = c
		e = 115
		f = iE
		goto a
	}
	iF = 0
	tB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[281])))
	tD = m.Env.PyDict_SetItem(m, c, tC, cZ)
	a = m.M
	if tD < iF {
		d = c
		e = k
		f = iF
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iG = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iG {
		goto aw
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = iH
	if iH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aw:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iI
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[194])))
	c1 = Fn10358(m, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if c1 == 0 {
		d = c
		e = 116
		f = iI
		goto a
	}
	iJ = 0
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[282])))
	tI = m.Env.PyDict_SetItem(m, c, tH, c1)
	a = m.M
	if tI < iJ {
		d = c
		e = k
		f = iJ
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < iK {
		goto ax
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = iL
	if iL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ax:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iM
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[164])))
	c3 = Fn10358(m, tK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c3
	if c3 == 0 {
		d = c
		e = 117
		f = iM
		goto a
	}
	iN = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[283])))
	tN = m.Env.PyDict_SetItem(m, c, tM, c3)
	a = m.M
	if tN < iN {
		d = c
		e = k
		f = iN
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iO {
		goto ay
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = iP
	if iP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
ay:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iQ
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[150])))
	c5 = Fn10358(m, tP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	if c5 == 0 {
		d = c
		e = 118
		f = iQ
		goto a
	}
	iR = 0
	tQ = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[284])))
	tS = m.Env.PyDict_SetItem(m, c, tR, c5)
	a = m.M
	if tS < iR {
		d = c
		e = k
		f = iR
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iS = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iS {
		goto az
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = iT
	if iT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
az:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iU
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[160])))
	c7 = Fn10358(m, tU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	if c7 == 0 {
		d = c
		e = 119
		f = iU
		goto a
	}
	iV = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[285])))
	tX = m.Env.PyDict_SetItem(m, c, tW, c7)
	a = m.M
	if tX < iV {
		d = c
		e = k
		f = iV
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < iW {
		goto aA
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = iX
	if iX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iY
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[148])))
	c9 = Fn10358(m, tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c9
	if c9 == 0 {
		d = c
		e = 120
		f = iY
		goto a
	}
	iZ = 0
	t0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[286])))
	t2 = m.Env.PyDict_SetItem(m, c, t1, c9)
	a = m.M
	if t2 < iZ {
		d = c
		e = k
		f = iZ
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < i0 {
		goto aB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = i1
	if i1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aB:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i2
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[166])))
	db = Fn10358(m, t4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = db
	if db == 0 {
		d = c
		e = 121
		f = i2
		goto a
	}
	i3 = 0
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[287])))
	t7 = m.Env.PyDict_SetItem(m, c, t6, db)
	a = m.M
	if t7 < i3 {
		d = c
		e = k
		f = i3
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < i4 {
		goto aC
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = i5
	if i5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aC:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i6
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[174])))
	dd = Fn10358(m, t9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dd
	if dd == 0 {
		d = c
		e = 122
		f = i6
		goto a
	}
	i7 = 0
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[288])))
	uc = m.Env.PyDict_SetItem(m, c, ub, dd)
	a = m.M
	if uc < i7 {
		d = c
		e = k
		f = i7
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i8 {
		goto aD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = i9
	if i9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aD:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ja
	ud = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[196])))
	df = Fn10358(m, ue)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = df
	if df == 0 {
		d = c
		e = 123
		f = ja
		goto a
	}
	jb = 0
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[289])))
	uh = m.Env.PyDict_SetItem(m, c, ug, df)
	a = m.M
	if uh < jb {
		d = c
		e = k
		f = jb
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jc {
		goto aE
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = jd
	if jd != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aE:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = je
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[204])))
	dh = Fn10358(m, uj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh
	if dh == 0 {
		d = c
		e = 124
		f = je
		goto a
	}
	jf = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[290])))
	um = m.Env.PyDict_SetItem(m, c, ul, dh)
	a = m.M
	if um < jf {
		d = c
		e = k
		f = jf
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jg = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < jg {
		goto aF
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = jh
	if jh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aF:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ji
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[206])))
	dj = Fn10358(m, uo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dj
	if dj == 0 {
		d = c
		e = 125
		f = ji
		goto a
	}
	jj = 0
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[291])))
	ur = m.Env.PyDict_SetItem(m, c, uq, dj)
	a = m.M
	if ur < jj {
		d = c
		e = k
		f = jj
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jk {
		goto aG
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = jl
	if jl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aG:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jm
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[124])))
	dl = Fn10358(m, ut)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	if dl == 0 {
		d = c
		e = 126
		f = jm
		goto a
	}
	jn = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[292])))
	uw = m.Env.PyDict_SetItem(m, c, uv, dl)
	a = m.M
	if uw < jn {
		d = c
		e = k
		f = jn
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < jo {
		goto aH
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = jp
	if jp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aH:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jq
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[126])))
	dn = Fn10358(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	if dn == 0 {
		d = c
		e = 127
		f = jq
		goto a
	}
	jr = 0
	uz = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[293])))
	uB = m.Env.PyDict_SetItem(m, c, uA, dn)
	a = m.M
	if uB < jr {
		d = c
		e = k
		f = jr
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+60))
	js = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < js {
		goto aI
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = jt
	if jt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
aI:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ju
	uC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[170])))
	dp = Fn10358(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	if dp == 0 {
		d = c
		e = 128
		f = ju
		goto a
	}
	jv = 0
	uE = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[294])))
	uG = m.Env.PyDict_SetItem(m, c, uF, dp)
	a = m.M
	if uG < jv {
		d = c
		e = k
		f = jv
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < jw {
		goto aJ
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = jx
	if jx != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
aJ:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jy
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[192])))
	dr = Fn10358(m, uI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dr
	if dr == 0 {
		d = c
		e = 129
		f = jy
		goto a
	}
	jz = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[295])))
	uL = m.Env.PyDict_SetItem(m, c, uK, dr)
	a = m.M
	if uL < jz {
		d = c
		e = k
		f = jz
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < jA {
		goto aK
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = jB
	if jB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aK:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jC
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[156])))
	dt = Fn10358(m, uN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dt
	if dt == 0 {
		d = c
		e = 130
		f = jC
		goto a
	}
	jD = 0
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[296])))
	uQ = m.Env.PyDict_SetItem(m, c, uP, dt)
	a = m.M
	if uQ < jD {
		d = c
		e = k
		f = jD
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jE = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jE {
		goto aL
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = jF
	if jF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
aL:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jG
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[142])))
	dv = Fn10358(m, uS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dv
	if dv == 0 {
		d = c
		e = 131
		f = jG
		goto a
	}
	jH = 0
	uT = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[297])))
	uV = m.Env.PyDict_SetItem(m, c, uU, dv)
	a = m.M
	if uV < jH {
		d = c
		e = k
		f = jH
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jI {
		goto aM
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = jJ
	if jJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aM:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jK
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[190])))
	dx = Fn10358(m, uX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dx
	if dx == 0 {
		d = c
		e = 132
		f = jK
		goto a
	}
	jL = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[298])))
	u0 = m.Env.PyDict_SetItem(m, c, uZ, dx)
	a = m.M
	if u0 < jL {
		d = c
		e = k
		f = jL
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jM = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < jM {
		goto aN
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = jN
	if jN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
aN:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jO
	u1 = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[158])))
	dz = Fn10358(m, u2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dz
	if dz == 0 {
		d = c
		e = 133
		f = jO
		goto a
	}
	jP = 0
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[299])))
	u5 = m.Env.PyDict_SetItem(m, c, u4, dz)
	a = m.M
	if u5 < jP {
		d = c
		e = k
		f = jP
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jQ {
		goto aO
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = jR
	if jR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aO:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jS
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[168])))
	dB = Fn10358(m, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	if dB == 0 {
		d = c
		e = 134
		f = jS
		goto a
	}
	jT = 0
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[300])))
	va = m.Env.PyDict_SetItem(m, c, u9, dB)
	a = m.M
	if va < jT {
		d = c
		e = k
		f = jT
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jU = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jU {
		goto aP
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jV
	if jV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aP:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	jW = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[79])))
	vc = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[104])))
	vd = m.Env.PyDict_SetItem(m, vb, vc, c)
	a = m.M
	if !(dD <= vd) {
		d = c
		e = 86
		f = dD
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jX {
		goto aQ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jY
	if jY != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		ao = 137
		goto m
	}
	jZ = 0
	dE = 137
	j0 = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[301])))
	vf = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[302])))
	vg = m.Env.PyDict_SetItem(m, n, ve, vf)
	a = m.M
	if vg < jZ {
		d = n
		e = dE
		f = jZ
		goto a
	}
	dF = 0
	j1 = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[303])))
	vi = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[304])))
	vj = m.Env.PyDict_SetItem(m, n, vh, vi)
	a = m.M
	if vj < dF {
		d = n
		e = dE
		f = dF
		goto a
	}
	Q = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[101])))
	vl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[305])))
	vm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	vn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[306])))
	dG = Fn10360(m, Q+837840, vk, vl, vm, vn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dG
	if dG == 0 {
		d = n
		e = dE
		f = dF
		goto a
	}
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	vp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(vp)+76)) = n
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
	if R == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	j2 = 0
	j3 = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[79])))
	vr = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[101])))
	vs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vt = m.Env.PyDict_SetItem(m, vq, vr, vs)
	a = m.M
	if !(j2 <= vt) {
		g = j2
		h = 137
		i = 1
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j4 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < j4 {
		goto aR
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = j5
	if j5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
aR:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j6
	dI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dI
	an = 140
	if dI == 0 {
		g = j6
		h = an
		i = 1
		goto b
	}
	j7 = 0
	j8 = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[301])))
	vv = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[302])))
	vw = m.Env.PyDict_SetItem(m, dI, vu, vv)
	a = m.M
	if !(j7 <= vw) {
		g = j7
		h = an
		i = 1
		goto b
	}
	j9 = m.G1
	dJ = 0
	vx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vy = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[303])))
	vz = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[304])))
	vA = m.Env.PyDict_SetItem(m, vx, vy, vz)
	a = m.M
	if !(dJ <= vA) {
		g = dJ
		h = an
		i = 1
		goto b
	}
	S = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[102])))
	vC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[305])))
	vD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[79])))
	vE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[307])))
	y = Fn10360(m, S+837856, vB, vC, vD, vE)
	a = m.M
	if y == 0 {
		g = dJ
		h = an
		i = 1
		goto b
	}
	vF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = dK
	ka = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ka {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ka + 1
	dL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kb {
		goto q
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kc
	if kc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
q:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dM
	kd = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[79])))
	vH = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[102])))
	vI = m.Env.PyDict_SetItem(m, vG, vH, y)
	a = m.M
	if !(dM <= vI) {
		d = y
		e = 140
		f = dM
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ke {
		goto aS
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kf
	if kf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aS:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		ao = 143
		goto m
	}
	kg = 0
	dN = 143
	kh = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[301])))
	vK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[302])))
	vL = m.Env.PyDict_SetItem(m, o, vJ, vK)
	a = m.M
	if vL < kg {
		d = o
		e = dN
		f = kg
		goto a
	}
	dO = 0
	ki = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[303])))
	vN = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[304])))
	vO = m.Env.PyDict_SetItem(m, o, vM, vN)
	a = m.M
	if vO < dO {
		d = o
		e = dN
		f = dO
		goto a
	}
	T = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	vQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[305])))
	vR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	vS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	dP = Fn10360(m, T+837872, vP, vQ, vR, vS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dP
	if dP == 0 {
		d = o
		e = dN
		f = dO
		goto a
	}
	vT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	vU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(vU)+76)) = o
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
	if U == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	kj = 0
	kk = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[79])))
	vW = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[103])))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	vY = m.Env.PyDict_SetItem(m, vV, vW, vX)
	a = m.M
	if !(kj <= vY) {
		g = kj
		h = 143
		i = 1
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kl {
		goto aT
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = km
	if km != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aT:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dR
	dS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dS
	if dS == dR {
		F = dR
		goto d
	}
	kn = 0
	ko = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[79])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[309])))
	v1 = m.Env.PyDict_SetItem(m, vZ, v0, dS)
	a = m.M
	if v1 < kn {
		F = kn
		goto d
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kp = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < kp {
		goto c
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = kq
	if kq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	goto c
bn:
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kH
	kI = 0
	if kH == kI {
		kM = dW
		goto w
	}
	g = kI
	h = dW
	i = 0
	goto b
be:
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kK
	kL = 0
	if kK == kL {
		kM = dX
		goto w
	}
	g = kL
	h = dX
	i = 0
	goto b
aY:
	we = m.Env.PyErr_Occurred(m)
	a = m.M
	if we != 0 {
		goto c
	}
	wf = m.G1
	wg = m.G3
	wh = *(*int32)(unsafe.Add(a, uint32(wg)))
	m.Env.PyErr_SetString(m, wh, wf+41443)
	a = m.M
	goto c
a0:
	kZ = 0
	goto a1
}
func Fn10552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, lA, b, c, lB, lC, cD, eb, lD, lE, lF, lG, aH, lH, ap, lI int32
	var cE, lJ, lK, lL, lM, ec, ed, lN, lO, ee, ef, lP, lQ, lR, eg, lS int32
	var lT, eh, ei, lU, lV, lW, lX, ej, z, lY, lZ, l3, l4, l5, cF, ek int32
	var el, em, en, eo, l6, ep, cG, l7, eq, l8, l9, p, er, ma, mb, es int32
	var et, eu, ev, bs, mc, ew, md, bt, bu, bv, cH, ex, bw, bx, by, ey int32
	var ez, eA, me, eB, cI, mf, eC, mg, mh, n, bz, eD, mi, mj, eE, eF int32
	var eG, bA, mk, eH, ml, cJ, bB, bC, bD, eI, bE, J, aI, eJ, aq, X int32
	var mm, mn, eK, mo, cK, eL, cL, eM, eN, cM, cN, eO, aJ, eP, mp, mq int32
	var mr, cO, cP, eQ, eR, aK, ms, mt, mu, mv, eS, eT, eU, mw, eV, cQ int32
	var mx, eW, my, mz, q, cR, eX, eY, mA, mB, eZ, e0, e1, e2, cS, mC int32
	var e3, mD, cT, bF, bG, e4, bH, aL, A, K, mE, mF, e5, mG, cU, e6 int32
	var cV, e7, cW, e8, cX, cY, e9, mH, mI, mJ, fa, fb, fc, bI, bJ, fd int32
	var fe, cZ, ff, mK, c0, mL, aM, fg, fh, mM, mN, mO, fi, B, mP, mQ int32
	var bK, c1, fj, fk, fl, fm, fn, aN, fo, fp, mR, mS, bL, fq, fr, fs int32
	var ft, bM, fu, fv, mT, fw, c2, mU, fx, mV, mW, ar, fy, fz, fA, fB int32
	var c3, fC, fD, fE, fF, bN, fG, fH, fI, mX, c4, mY, aO, fJ, fK, mZ int32
	var m0, m1, fL, C, m2, fM, m3, fN, m4, m5, as, fO, fP, m6, fQ, fR int32
	var fS, m7, c5, m8, aP, fT, fU, m9, na, nb, fV, D, nc, fW, nd, fX int32
	var ne, nf, E, fY, fZ, ng, nh, c6, c7, f0, f1, f2, f3, aQ, f4, at int32
	var f5, ni, v, f6, f7, f8, f9, nj, nk, nl, nm, ga, gb, gc, gd, ge int32
	var gf, c8, gg, gh, gi, gj, nn, gk, c9, no, gl, np, nq, r, gm, nr int32
	var ns, gn, gp, gq, gr, da, db, gs, nt, gt, nu, bO, dc, bP, gu, bQ int32
	var aR, o, L, nv, nw, gv, nx, dd, gw, de, gx, gy, df, dg, dh, gz int32
	var ny, nz, nA, gA, gB, nB, gC, nC, gD, nD, nE, nF, di, bR, au, gE int32
	var gF, gG, gH, dj, gI, gJ, nG, nH, nI, nJ, N, nK, nL, nM, nN, gK int32
	var nO, av, gL, gM, gN, gO, dk, gP, gQ, nP, nQ, nR, nS, nT, nU, nV int32
	var O, gR, dl, gS, gT, gU, gV, nW, dm, nX, aS, gW, gX, nY, nZ, n0 int32
	var gY, dn, Y, n1, gZ, n2, g0, n3, n4, w, g1, g2, g3, n5, n6, aw int32
	var aT, g4, g5, do, g6, g7, P, Z, bS, bT, n7, n8, g8, g9, ha, hb int32
	var F, n9, oa, ob, oc, hc, hd, he, hf, hg, hh, od, dp, aa, oe, hi int32
	var dq, hj, dr, hk, of, hl, hm, hn, og, ds, oh, aU, ho, hp, oi, oj int32
	var ok, hq, G, ol, om, bU, dt, hr, hs, ht, hu, aV, hv, hw, hx, on int32
	var oo, bV, hy, hz, hA, hB, hC, bW, hD, hE, hF, hG, op, du, oq, aW int32
	var hH, hI, or, os, ot, hJ, dv, bX, hK, hL, dw, bY, hM, hN, hO, hP int32
	var ou, bZ, ab, Q, ov, hQ, ow, ox, oy, oz, oA, dx, hR, dy, hS, oB int32
	var hT, dz, hU, oC, oD, dA, dB, aX, oE, ax, oF, dC, oG, oH, oI, oJ int32
	var aY, oK, oL, oM, oN, hV, hW, hX, hY, hZ, oO, dD, oP, aZ, h0, h1 int32
	var oQ, oR, oS, dE, R, oT, oU, b0, b1, h2, h3, h4, h5, h6, ay, h7 int32
	var h8, oV, a0, h9, ia, dF, ib, ic, id, ie, ig, oW, dG, oX, a1, ih int32
	var ii, oY, oZ, o0, ij, dH, ac, o1, ik, o2, il, o3, o4, az, im, in int32
	var o5, io, ip, iq, o6, dI, o7, a2, ir, is, o8, o9, pa, dJ, s, dK int32
	var it, pb, iu, pc, dL, iv, pd, pe, iw, a3, ix, b2, iy, pf, pg, iz int32
	var iA, ad, ph, iB, pi, iC, pj, pk, b3, iD, iE, iF, t, pl, iG, pm int32
	var pn, a4, iH, b4, iI, po, pp, iJ, iK, iL, H, pq, pr, ps, pt, pu int32
	var dM, iM, iN, iO, iP, pv, pw, px, py, b5, a5, pz, pA, pB, pC, iQ int32
	var iR, iS, iT, pD, dN, pE, a6, iU, iV, pF, pG, pH, iW, I, pI, pJ int32
	var dO, dP, iX, iY, iZ, i0, a7, aA, i1, i2, pK, b6, i3, i4, i5, i6 int32
	var i7, i8, i9, u, dQ, ja, pL, jb, pM, dR, jc, pN, pO, jd, a8, je int32
	var b7, jf, pP, pQ, jg, jh, b8, ji, jj, jk, b9, jl, jm, jn, ca, jo int32
	var jp, jq, cb, pR, jr, cc, cd, js, jt, ju, jv, jw, jx, S, pS, pT int32
	var ce, dS, jy, jz, jA, jB, a9, ae, jC, jD, pU, pV, T, jE, pW, jF int32
	var jG, jH, jI, jJ, jK, dT, jL, cf, jM, jN, jO, cg, dU, jP, pX, jQ int32
	var jR, af, pY, pZ, jS, jT, jU, jV, ag, jW, p0, ba, p1, p2, p3, p4 int32
	var p5, aB, jX, jY, p6, p7, bb, jZ, j0, j1, j2, j3, j4, j5, j6, ch int32
	var j7, j8, j9, ci, ka, kb, kc, cj, kd, ke, kf, kg, j, bc, ah, dV int32
	var p8, p9, kh, qa, dW, ki, dX, kj, kk, dY, dZ, d0, ck, kl, cl, km int32
	var kn, bd, qb, qc, qd, qe, ko, qf, qg, qh, kp, kq, kr, ks, qi, d1 int32
	var qj, be, kt, ku, qk, ql, qm, d2, U, qn, qo, aC, aD, kv, kw, d3 int32
	var kx, ky, V, ai, cm, cn, qp, bf, kz, kA, kB, kC, kD, kE, qq, qr int32
	var kF, qs, d4, qt, bg, kG, kH, qu, qv, qw, kI, d5, aj, qx, kJ, qy int32
	var kK, qz, qA, ak, kL, kM, qB, kN, kO, qC, qD, kP, qE, co, kQ, kR int32
	var qF, d6, kS, qG, kT, cp, kU, kV, kW, kX, d7, al, qH, qI, qJ, bh int32
	var kY, kZ, cq, k0, k1, cr, k2, k3, k4, cs, qK, ct, cu, k5, k6, k7 int32
	var k8, k9, la, bi, lb, lc, cv, ld, le, cw, lf, lg, d8, lh, li, qL int32
	var cx, k, l, qM, qN, qO, d, e, qP, lj, lk, qQ, ll, d9, lm, ln int32
	var bj, bk, bl, lo, lp, aE, aF, bm, bn, bo, bp, bq, lq, lr, g, h int32
	var f, i, cy, ls, lt, W, am, x, an, cz, lu, lv, cA, lw, lx, qR int32
	var ly, ao, aG, br, qS, cB, cC int32
	var lz, qT, ea int64
	_ = pY
	y = 0
	lA = m.G0
	b = lA - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lB {
	case 0:
		goto b2
	case 1:
		goto b3
	case 2:
		goto b4
	case 3:
		goto b5
	case 4:
		goto b6
	case 5:
		goto b7
	default:
		cB = b
		cC = y
	}
x:
	m.G0 = cB + 48
	return cC
j:
	qS = *(*int32)(unsafe.Add(a, uint32(br)+44))
	cB = br
	cC = qS
	goto x
h:
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = -1
	Fn10461(m, ao)
	a = m.M
	br = aG
	goto j
e:
	cz = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if cz == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
y:
	cA = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if cA == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
z:
	qR = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if qR == 0 {
		ao = W
		aG = x
		goto h
	}
	ly = m.G1
	Fn10567(m)
	a = m.M
	Fn10448(m, ly+18492, an, ly+1987)
	a = m.M
	ao = W
	aG = x
	goto h
b:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cy == 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ls {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lt
	if lt != 0 {
		W = g
		am = h
		x = f
		an = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	W = g
	am = h
	x = f
	an = i
	goto e
A:
	lq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lq {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lr
	if lr != 0 {
		g = bm
		h = bn
		f = bo
		i = bq
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	g = bm
	h = bn
	f = bo
	i = bq
	goto b
i:
	if aE == 0 {
		g = l0
		h = l1
		f = b
		i = aF
		goto b
	}
	bm = l0
	bn = l1
	bo = b
	bp = aE
	bq = aF
	goto A
aw:
	if bj == 0 {
		aE = bk
		aF = bl
		goto i
	}
	lo = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lo {
		aE = bk
		aF = bl
		goto i
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lp
	if lp != 0 {
		aE = bk
		aF = bl
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aE = bk
	aF = bl
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d9
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ln
	bj = d9
	bk = ln
	bl = 181
	goto aw
ay:
	d9 = 0
	lm = ll
	goto ax
B:
	ll = 0
	goto ay
k:
	lj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < lk {
		ao = l0
		aG = b
		goto h
	}
	qQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(qQ))) = lk + 1
	ao = l0
	aG = b
	goto h
a:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = qP
	bk = d
	bl = e
	goto aw
az:
	d = 0
	e = 200
	goto a
c:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	qN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10566(m, l1, qM, qN, qO)
	a = m.M
	d = k
	e = l
	goto a
l:
	k = cx
	l = 211
	goto c
d:
	lh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < li {
		ao = l0
		aG = b
		goto h
	}
	qL = m.G5
	*(*int32)(unsafe.Add(a, uint32(qL))) = li + 1
	ao = l0
	aG = b
	goto h
C:
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto d
aA:
	if bi == 0 {
		goto D
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lb {
		goto D
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lc
	if lc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cv == 0 {
		goto E
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ld {
		goto E
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = le
	if le != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cw == 0 {
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lf {
		goto d
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lg
	if lg != 0 {
		goto d
	}
	d8 = cw
	goto C
aB:
	if bh == 0 {
		goto F
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kY {
		goto F
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kZ
	if kZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cq == 0 {
		goto G
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k0 {
		goto G
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k1
	if k1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
G:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cr == 0 {
		goto H
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k2 {
		goto H
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k3
	if k3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(k4)))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(k4))) = qK
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cs == 0 {
		goto I
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto I
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
I:
	if cu == 0 {
		goto J
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k7 {
		goto J
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = k8
	if k8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
J:
	if ct == 0 {
		goto d
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < k9 {
		goto d
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = la
	if la == 0 {
		d8 = ct
		goto C
	}
	goto d
f:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10566(m, l1, qH, qI, qJ)
	a = m.M
	d = 0
	e = al
	goto a
b8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d7
	bm = l0
	bn = l1
	bo = b
	bp = C
	bq = 181
	goto A
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
aC:
	ah = kf
	dV = kg
aD:
	switch dV {
	case 0:
		goto ca
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	dV = 0
	goto aD
cb:
	me = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[310])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if eC == 0 {
		goto cc
	}
	mg = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, cI, eB)
	a = m.M
	n = mg
cd:
	bz = 180
	if n != 0 {
		goto ce
	}
	d = 0
	e = bz
	goto a
aE:
	kf = ey
	kg = 0
	j = ez
	bc = eA
	goto aC
m:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eo
	l6 = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[310])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l7 = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if eq == eo {
		goto cf
	}
	l8 = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, cG, ep)
	a = m.M
	p = l8
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p != 0 {
		goto ch
	}
	g = l0
	h = l1
	f = b
	i = 170
	goto b
aF:
	if en == 0 {
		goto cb
	}
	goto m
n:
	ej = 166
	z = m.Env.PyObject_RichCompare(m, ap, aH, int32(2))
	a = m.M
	if z != 0 {
		goto ci
	}
	d = 0
	e = ej
	goto a
cj:
	d = ec
	e = 175
	goto a
b7:
	lT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	lU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lz
	lW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lW
	if l2 != 0 {
		bh = ei
		goto aB
	}
	al = 227
	goto f
b6:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(c)+64))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eg
	if l2 != 0 {
		bi = eg
		goto aA
	}
	al = 229
	goto f
b5:
	if l2 != 0 {
		goto k
	}
	d = 0
	e = 189
	goto a
b4:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ef
	if l2 == ef {
		goto ck
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ey = lQ
	ez = ee
	eA = lP
	goto aE
b3:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ed
	if l2 == ed {
		goto cj
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kf = lO
	kg = 1
	j = ec
	bc = lN
	goto aC
b2:
	lC = m.G5
	if l2 == lC {
		goto cl
	}
	cD = 0
	eb = 108
	if l2 == cD {
		d = cD
		e = eb
		goto a
	}
	lD = m.G1
	lE = m.G12
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	m.Env.PyErr_SetString(m, lF, lD+27013)
	a = m.M
	d = cD
	e = eb
	goto a
cl:
	lG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[311])))
	lH = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aH != lH {
		goto cm
	}
	lI = m.G5
	if ap != lI {
		goto n
	}
	goto m
cm:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lJ = m.G29
	if cE == lJ {
		goto n
	}
	lK = m.G28
	if cE != lK {
		goto cn
	}
	if ap == aH {
		goto m
	}
	goto n
cn:
	lL = m.G27
	if cE != lL {
		goto n
	}
	if ap == aH {
		goto m
	}
	lM = m.Env.PyUnicode_Equal(m, ap, aH)
	a = m.M
	en = base.B2i32(lM != 0)
	goto aF
ck:
	d = ee
	e = 178
	goto a
ci:
	lY = m.G9
	if z == lY {
		goto aG
	}
	lZ = m.G10
	if z == lZ {
		goto aG
	}
	l3 = m.G5
	if z != l3 {
		goto co
	}
aG:
	l4 = m.G9
	cF = base.B2i32(z == l4)
cp:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aH
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aH:
	em = 0
	if cF < em {
		d = em
		e = ej
		goto a
	}
	en = cF
	goto aF
co:
	l5 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cF = l5
	goto cp
cf:
	l9 = m.Env.PyObject_GetAttr(m, cG, ep)
	a = m.M
	p = l9
	goto cg
ch:
	er = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ma = m.G32
	if er == ma {
		goto cq
	}
	mb = m.G31
	if er != mb {
		goto cr
	}
cq:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if es <= 1073741823 {
		goto cs
	}
	bw = 0
	bx = p
	by = 0
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ey = bw
	ez = bx
	eA = by
	goto aE
aI:
	if 1073741823 < cH {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	ex = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ex
	if ex != 0 {
		bw = bt
		bx = bu
		by = bv
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bw = bt
	bx = bu
	by = bv
	goto K
cr:
	ev = 170
	bs = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bs != 0 {
		goto ct
	}
	d = 0
	e = ev
	goto a
cs:
	et = es + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = et
	eu = 0
	bt = eu
	bu = p
	bv = eu
	cH = et
	goto aI
ct:
	mc = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(mc)+112))
	if ew == 0 {
		d = bs
		e = ev
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = -1
	bu = bs
	bv = ew
	cH = md
	goto aI
cc:
	mh = m.Env.PyObject_GetAttr(m, cI, eB)
	a = m.M
	n = mh
	goto cd
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mi = m.G32
	if eD == mi {
		goto cu
	}
	mj = m.G31
	if eD != mj {
		goto cv
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	eE = *(*int32)(unsafe.Add(a, uint32(n)))
	if eE <= 1073741823 {
		goto cw
	}
	bE = 0
	J = n
	aI = 0
L:
	eJ = 4
	aq = b + eJ
	X = bE
cx:
	if aI != 0 {
		goto cy
	}
	mm = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mn = m.G32
	eK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mm != mn {
		goto cz
	}
	if eK <= X {
		goto aJ
	}
	mo = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(mo+X<<2)))
	eL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if eL < 1073741824 {
		eN = eL
		cM = cK
		goto aK
	}
	cN = cK
aL:
	fE = cN
	fF = X + 1
cA:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fE
	if bN == 0 {
		goto M
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fG {
		goto M
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fH
	if fH != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
M:
	fI = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[312])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[313])))
	mY = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, mX, c4, mY)
	a = m.M
	if aO == 0 {
		goto cB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		C = aO
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	C = aO
aM:
	m2 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[314])))
	m3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if fN == 0 {
		goto cC
	}
	m4 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, C, fM)
	a = m.M
	as = m4
cD:
	if as == 0 {
		goto b8
	}
	fO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aN:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fQ {
		goto aO
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fR
	if fR != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aO:
	if m6 == as {
		goto cE
	}
	fS = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[312])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[313])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c5, m8)
	a = m.M
	if aP == 0 {
		goto cF
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fT {
		D = aP
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fT + 1
	D = aP
aP:
	nc = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[315])))
	nd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fX == 0 {
		goto cG
	}
	ne = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, D, fW)
	a = m.M
	E = ne
cH:
	if E == 0 {
		ll = D
		goto ay
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	ng = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nh = m.G21
	if ng == nh {
		goto cI
	}
	aQ = E
	f4 = -2147483647
	at = 0
	f5 = aq
cJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	ni = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ni
	v = Fn10443(m, aQ, f5, f4)
	a = m.M
	if at == 0 {
		goto N
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f7
	if f7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	f8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f8 {
		goto aR
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f9
	if f9 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	if v == 0 {
		goto b9
	}
	nj = m.G9
	if v == nj {
		goto aS
	}
	nk = m.G10
	if v == nk {
		goto aS
	}
	nl = m.G5
	if v != nl {
		goto cK
	}
aS:
	nm = m.G9
	gc = base.B2i32(v == nm)
cL:
	gd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gd {
		goto aT
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ge
	if ge != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aT:
	if gc == 0 {
		X = fF
		goto cx
	}
cE:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gg = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gg {
		goto aU
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = gh
	if gh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aU:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	gj = m.Env.PyList_New(m, gi)
	a = m.M
	if gj != 0 {
		goto cM
	}
	g = l0
	h = l1
	f = b
	i = 193
	goto b
aV:
	if 1073741823 < cJ {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	eI = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		bE = bB
		J = bC
		aI = bD
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bE = bB
	J = bC
	aI = bD
	goto L
cv:
	bA = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA
	if bA == 0 {
		d = n
		e = bz
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(mk)+112))
	if eH == 0 {
		d = n
		e = bz
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(n)))
	cJ = ml
	bB = -1
	bC = bA
	bD = eH
	goto aV
cw:
	eF = eE + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eF
	eG = 0
	cJ = eF
	bB = eG
	bC = n
	bD = eG
	goto aV
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eQ {
		goto aW
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = eR
	if eR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ms = m.G9
	if aK == ms {
		goto aX
	}
	mt = m.G10
	if aK == mt {
		goto aX
	}
	mu = m.G5
	if aK != mu {
		goto cN
	}
aX:
	mv = m.G9
	eU = base.B2i32(aK == mv)
cO:
	if eU == 0 {
		goto o
	}
	mw = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[310])))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mx = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if eW == 0 {
		goto cP
	}
	my = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, cQ, eV)
	a = m.M
	q = my
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	cR = 0
	eX = 187
	if q == cR {
		d = cR
		e = eX
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mA = m.G32
	if eY == mA {
		goto cR
	}
	mB = m.G31
	if eY != mB {
		goto cS
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		bH = eZ
		aL = eZ
		goto P
	}
	e1 = e0 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	e2 = 0
	cT = e1
	bF = e2
	bG = e2
cT:
	if 1073741823 < cT {
		bH = bF
		aL = bG
		goto P
	}
	e4 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		bH = bF
		aL = bG
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bH = bF
	aL = bG
P:
	A = bH
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aL != 0 {
		goto cU
	}
	mE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mF = m.G32
	e5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if mE != mF {
		goto cV
	}
	if e5 <= A {
		goto p
	}
	mG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mG+A<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if e6 < 1073741824 {
		cW = cU
		e8 = e6
		goto aY
	}
	cX = cU
aZ:
	fc = cX
	bI = A + 1
cW:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fc
	if bJ == 0 {
		goto R
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto R
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fe
	if fe != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ
	ff = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[312])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[316])))
	mL = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mK, c0, mL)
	a = m.M
	if aM == cZ {
		goto cX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fg {
		B = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg + 1
	B = aM
a0:
	mP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mQ = m.G21
	if mP == mQ {
		goto cY
	}
	fn = 0
	aN = B
	fo = -2147483647
	fp = aq
cZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	mR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mR
	mS = Fn10443(m, aN, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mS
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bL == 0 {
		goto S
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fs {
		goto a1
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ft
	if ft != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a1:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bM == 0 {
		goto T
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fu {
		A = bI
		goto Q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv
	if fv != 0 {
		A = bI
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	A = bI
	goto Q
aJ:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	goto O
cy:
	eO = m.T0[aI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if eO != 0 {
		fE = eO
		fF = X
		goto cA
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == aJ {
		goto O
	}
	mp = m.G23
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn10474(m, eP, mq)
	a = m.M
	if mr == 0 {
		d = aJ
		e = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
aK:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eN + 1
	cN = cM
	goto aL
cz:
	if eK <= X {
		goto aJ
	}
	cL = *(*int32)(unsafe.Add(a, uint32(J+16+X<<2)))
	eM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eM {
		cN = cL
		goto aL
	}
	eN = eM
	cM = cL
	goto aK
cN:
	eS = 0
	eT = m.Env.PyObject_IsTrue(m, aK)
	a = m.M
	if eS <= eT {
		eU = eT
		goto cO
	}
	d = eS
	e = 186
	goto a
T:
	d = 0
	e = 188
	goto a
o:
	mT = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[310])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mU = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fx == 0 {
		goto c0
	}
	mV = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c2, fw)
	a = m.M
	ar = mV
c1:
	fy = 189
	if ar == 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	fz = Fn10558(m, l0, ar, b+44)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fA {
		goto a2
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fB
	if fB != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a2:
	if fz == 1 {
		goto c2
	}
	if fz != 0 {
		g = l0
		h = l1
		f = b
		i = fy
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fC = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto k
cP:
	mz = m.Env.PyObject_GetAttr(m, cQ, eV)
	a = m.M
	q = mz
	goto cQ
cS:
	cS = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cS
	if cS == 0 {
		g = l0
		h = l1
		f = b
		i = 187
		goto b
	}
	mC = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(mC)+112))
	if e3 == 0 {
		d = cR
		e = 187
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(q)))
	cT = mD
	bF = -1
	bG = e3
	goto cT
p:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto o
cU:
	cY = m.T0[aL].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY
	if cY != 0 {
		fc = cY
		bI = A
		goto cW
	}
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto p
	}
	mH = m.G23
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn10474(m, e9, mI)
	a = m.M
	if mJ != 0 {
		goto c3
	}
	d = 0
	e = eX
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cW))) = e8 + 1
	cX = cW
	goto aZ
cV:
	if e5 <= A {
		goto p
	}
	cV = *(*int32)(unsafe.Add(a, uint32(K+A<<2+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e7 {
		cX = cV
		goto aZ
	}
	cW = cV
	e8 = e7
	goto aY
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cX:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto c4
	}
	mM = m.G16
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fh, mN)
	a = m.M
	if mO == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fi = Fn10451(m, c0)
	a = m.M
	if fi == 0 {
		goto T
	}
	B = fi
	goto a0
cY:
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fj {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj + 1
c5:
	fk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fk + 1
c6:
	fl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fl {
		goto a3
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fm
	if fm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a3:
	fn = bK
	aN = c1
	fo = 2
	fp = b
	goto cZ
c0:
	mW = m.Env.PyObject_GetAttr(m, c2, fw)
	a = m.M
	ar = mW
	goto c1
c2:
	Fn10472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	br = b
	goto j
cB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto c7
	}
	mZ = m.G16
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = m.Env.PyErr_GivenExceptionMatches(m, fK, m0)
	a = m.M
	if m1 == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c7:
	fL = Fn10451(m, c4)
	a = m.M
	if fL == 0 {
		goto B
	}
	C = fL
	goto aM
cC:
	m5 = m.Env.PyObject_GetAttr(m, C, fM)
	a = m.M
	as = m5
	goto cD
cF:
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU == 0 {
		goto a4
	}
	m9 = m.G16
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, fU, na)
	a = m.M
	if nb != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	W = l0
	am = l1
	x = b
	an = 181
	goto e
a4:
	fV = Fn10451(m, c5)
	a = m.M
	if fV == 0 {
		goto B
	}
	D = fV
	goto aP
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cG:
	nf = m.Env.PyObject_GetAttr(m, D, fW)
	a = m.M
	E = nf
	goto cH
cI:
	c6 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < f0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = f0 + 1
c9:
	f1 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f1 + 1
da:
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto a5
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	aQ = c6
	f4 = 2
	at = c7
	f5 = b
	goto cJ
cK:
	ga = 0
	gb = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if gb < ga {
		d9 = v
		lm = ga
		goto ax
	}
	gc = gb
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = gj
	nn = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[310])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if gl == 0 {
		goto db
	}
	np = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, c9, gk)
	a = m.M
	r = np
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		goto dd
	}
	g = l0
	h = l1
	f = b
	i = 195
	goto b
db:
	nq = m.Env.PyObject_GetAttr(m, c9, gk)
	a = m.M
	r = nq
	goto dc
dd:
	gm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nr = m.G32
	if gm == nr {
		goto de
	}
	ns = m.G31
	if gm != ns {
		goto df
	}
de:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	gn = 0
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		bQ = gn
		aR = gn
		goto U
	}
	gq = gp + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	gr = 0
	bO = gr
	dc = gq
	bP = gr
dg:
	if 1073741823 < dc {
		bQ = bO
		aR = bP
		goto U
	}
	gu = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		bQ = bO
		aR = bP
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bQ = bO
	aR = bP
U:
	o = bQ
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aR != 0 {
		goto dh
	}
	nv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nw = m.G32
	gv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if nv != nw {
		goto di
	}
	if gv <= o {
		goto q
	}
	nx = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(nx+o<<2)))
	gw = *(*int32)(unsafe.Add(a, uint32(dd)))
	if gw < 1073741824 {
		gy = gw
		df = dd
		goto a6
	}
	dg = dd
a7:
	O = o + 1
	gR = dg
dj:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gS {
		goto a8
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = gT
	if gT != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a8:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	gV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[312])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[313])))
	nX = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dm, nX)
	a = m.M
	if aS == gU {
		goto dk
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gW {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gW + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	Y = aS
dm:
	n1 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[315])))
	n2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if g0 == 0 {
		goto dn
	}
	n3 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, Y, gZ)
	a = m.M
	w = n3
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w == 0 {
		goto az
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g1 {
		goto a9
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g2
	if g2 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a9:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g3
	n5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n6 = m.G21
	if n5 == n6 {
		goto dp
	}
	P = g3
	Z = w
	bS = -2147483647
	bT = aq
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n7
	n8 = Fn10443(m, Z, bT, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n8
	if P == 0 {
		goto W
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto W
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g9
	if g9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	ha = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ha {
		goto ba
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hb
	if hb != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if F != 0 {
		goto dq
	}
	W = l0
	am = l1
	x = b
	an = 200
	goto e
df:
	da = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = da
	db = 0
	gs = 195
	if da == db {
		d = db
		e = gs
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(da)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(nt)+112))
	if gt == 0 {
		d = db
		e = gs
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(r)))
	bO = -1
	dc = nu
	bP = gt
	goto dg
q:
	gA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gA {
		goto bb
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gB
	if gB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bb:
	Fn10559(m, l1, b+16, b+20, b+24)
	a = m.M
	nB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < gC {
		goto dr
	}
	nC = m.G11
	*(*int32)(unsafe.Add(a, uint32(nC))) = gC + 1
dr:
	gD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	nD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nD
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[317])))
	di = 0
	bR = m.Env.PyObject_VectorcallMethod(m, nF, b, int32(-2147483646), di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	Fn10425(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = di
	if bR == di {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bR
	au = Fn10560(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = au
	gE = 229
	if au == 0 {
		al = gE
		goto f
	}
	gF = Fn10558(m, l0, au, b+44)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if gF == 1 {
		goto dt
	}
	if gF != 0 {
		al = gE
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = nG
	goto aA
dh:
	dh = m.T0[aR].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dh
	if dh != 0 {
		O = o
		gR = dh
		goto dj
	}
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto q
	}
	ny = m.G23
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = Fn10474(m, gz, nz)
	a = m.M
	if nA != 0 {
		goto du
	}
	d = 0
	e = 195
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(df))) = gy + 1
	dg = df
	goto a7
di:
	if gv <= o {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(L+o<<2+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gx {
		dg = de
		goto a7
	}
	gy = gx
	df = de
	goto a6
du:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
ds:
	N = 0
	Fn10425(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	Fn10425(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10425(m, N)
	a = m.M
	Fn10425(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	nK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10425(m, nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	nL = m.G12
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = Fn10561(m, l1, nM)
	a = m.M
	if nN != 0 {
		goto dv
	}
	al = 224
	goto f
dt:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nJ
	Fn10472(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	br = b
	goto j
dv:
	gK = m.G1
	Fn10448(m, gK+18460, 224, gK+1987)
	a = m.M
	Fn10562(m, l1, b+32, b+40, b+28)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	av = Fn10563(m, nO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	gL = 227
	if av == 0 {
		al = gL
		goto f
	}
	gM = Fn10558(m, l0, av, b+44)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gN {
		goto be
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gO
	if gO != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if gM == 1 {
		goto dw
	}
	if gM != 0 {
		al = gL
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gP {
		goto bf
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = gQ
	if gQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = nP
	goto aB
dw:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nV
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	br = b
	goto j
dk:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto bg
	}
	nY = m.G16
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gX, nZ)
	a = m.M
	if n0 != 0 {
		goto dx
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gY
	d = gY
	e = 200
	goto a
bg:
	dn = Fn10451(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
	if dn == 0 {
		goto az
	}
	Y = dn
	goto dm
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dn:
	n4 = m.Env.PyObject_GetAttr(m, Y, gZ)
	a = m.M
	w = n4
	goto do
dp:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = g4 + 1
dy:
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = g5 + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	do = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g6 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g7
	if g7 != 0 {
		P = aT
		Z = aw
		bS = do
		bT = b
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	P = aT
	Z = aw
	bS = do
	bT = b
	goto V
dq:
	n9 = m.G9
	if F == n9 {
		goto bh
	}
	oa = m.G10
	if F == oa {
		goto bh
	}
	ob = m.G5
	if F != ob {
		goto dA
	}
bh:
	oc = m.G9
	he = base.B2i32(F == oc)
dB:
	hf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hf {
		goto bi
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hg
	if hg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	if he == hh {
		goto dC
	}
	od = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dp = od
dD:
	aa = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aa == 0 {
		goto dE
	}
	oe = m.G5
	if aa != oe {
		goto dF
	}
dE:
	hi = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hi != 0 {
		dp = hi
		goto dD
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dq
	hl = dq
dG:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hl
	hn = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[312])))
	ds = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[318])))
	oh = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, og, ds, oh)
	a = m.M
	if aU == hm {
		goto dH
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		G = aU
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ho + 1
	G = aU
bj:
	ol = *(*int32)(unsafe.Add(a, uint32(G)+4))
	om = m.G21
	if ol == om {
		goto dI
	}
	aV = G
	hv = 0
	hw = -2147483647
	hx = aq
dJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	on = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = on
	oo = Fn10443(m, aV, hx, hw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oo
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bV == 0 {
		goto X
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hy {
		goto X
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hz
	if hz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hA {
		goto bk
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hB
	if hB != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if hC == 0 {
		goto Y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hC
	if bW == 0 {
		goto Z
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto Z
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hE
	if hE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
Z:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hF
	hG = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[312])))
	du = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[319])))
	oq = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, op, du, oq)
	a = m.M
	if aW == hF {
		goto dK
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hH {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hH + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	S = aW
dM:
	pS = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pT = m.G21
	if pS == pT {
		goto dN
	}
	a9 = S
	ae = 0
	jC = -2147483647
	jD = b | eJ
dO:
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	pU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pU
	qT = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = qT
	pV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	if T == 0 {
		cx = ae
		goto l
	}
	jE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jE {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jE + 1
dP:
	pW = m.Env.PyObject_Vectorcall(m, a9, jD, jC, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pW
	if ae == 0 {
		goto aa
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jF {
		goto aa
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jG
	if jG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	jH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jH {
		goto bl
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jI
	if jI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jJ {
		goto bm
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jK
	if jK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bm:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT
	jL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if jL == dT {
		cx = dT
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	if cf == 0 {
		goto ab
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jM {
		goto ab
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jN
	if jN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	jO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[321])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[322])))
	if jP < 1 {
		goto bn
	}
	pX = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	if pX != 28 {
		goto bn
	}
	jQ = m.G1
	jR = jP + -1
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[322]))) = jR
	af = *(*int32)(unsafe.Add(a, uint32(jQ+964852+jR<<2)+972))
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 0
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = ea
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(af))) = ea
	pY = m.Env.PyObject_Init(m, af, cg)
	a = m.M
	m.Env.PyObject_GC_Track(m, af)
	a = m.M
	ag = af
dQ:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dU
	jW = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < jW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = jW + 1
dR:
	p0 = m.G2
	ba = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[323])))
	p2 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[324])))
	p3 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[325])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[326])))
	p5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[327])))
	aB = Fn10553(m, p1, p0+5865, p2, ag, p3, p4, p5)
	a = m.M
	if aB == 0 {
		bb = ag
		goto ac
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto bo
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	p7 = m.Env.PyList_Extend(m, p6, aB)
	a = m.M
	if p7 != -1 {
		goto dS
	}
	k = 0
	l = 214
	goto c
dA:
	hc = 0
	hd = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if hc <= hd {
		he = hd
		goto dB
	}
	d = hc
	e = 200
	goto a
dT:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	pz = m.G9
	if a5 == pz {
		goto bp
	}
	pA = m.G10
	if a5 == pA {
		goto bp
	}
	pB = m.G5
	if a5 != pB {
		goto dU
	}
bp:
	pC = m.G9
	iS = base.B2i32(a5 == pC)
dV:
	if iS == 0 {
		goto r
	}
	iT = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[312])))
	dN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[316])))
	pE = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, pD, dN, pE)
	a = m.M
	if a6 == 0 {
		goto dW
	}
	iU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iU {
		I = a6
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iU + 1
	I = a6
bq:
	pI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pJ = m.G21
	if pI == pJ {
		goto dX
	}
	a7 = I
	aA = 0
	i1 = -2147483647
	i2 = aq
dY:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	pK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pK
	b6 = Fn10443(m, a7, i2, i1)
	a = m.M
	if aA == 0 {
		goto ad
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto ad
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	i5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < i5 {
		goto br
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = i6
	if i6 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
br:
	if b6 != 0 {
		goto dZ
	}
	k = 0
	l = 208
	goto c
s:
	pv = m.Env.PyThreadState_Get(m)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	px = *(*int32)(unsafe.Add(a, uint32(b)+36))
	py = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10475(m, pv, pw, px, py)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5
	k = b5
	l = 205
	goto c
bs:
	if iP == 0 {
		goto dT
	}
	goto s
t:
	iL = 204
	H = m.Env.PyObject_RichCompare(m, ax, aX, int32(2))
	a = m.M
	if H != 0 {
		goto d0
	}
	k = 0
	l = iL
	goto c
dC:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	oK = m.G9
	if aY == oK {
		goto bt
	}
	oL = m.G10
	if aY == oL {
		goto bt
	}
	oM = m.G5
	if aY != oM {
		goto d1
	}
bt:
	oN = m.G9
	hX = base.B2i32(aY == oN)
d2:
	if hX == 0 {
		goto u
	}
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hY
	hZ = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[312])))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[316])))
	oP = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, oO, dD, oP)
	a = m.M
	if aZ == hY {
		goto d3
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = h0 + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	R = aZ
d5:
	oT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	oU = m.G21
	if oT == oU {
		goto d6
	}
	h6 = R
	ay = 0
	h7 = -2147483647
	h8 = aq
d7:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	oV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oV
	a0 = Fn10443(m, h6, h8, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	if ay == 0 {
		goto ae
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h9 {
		goto ae
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ia
	if ia != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ib = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ib {
		goto bu
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ic
	if ic != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if a0 != 0 {
		goto d8
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hj + 1
d9:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dr
	hk = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hk {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hk + 1
ea:
	of = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	hl = of
	goto dG
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bX == 0 {
		goto af
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hK {
		goto af
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hL
	if hL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
af:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dw
	bY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bY == dw {
		goto ag
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hM {
		goto ag
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hN
	if hN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ou = m.G13
	bZ = 202
	if hP != 0 {
		goto eb
	}
	k = 0
	l = bZ
	goto c
dH:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto ec
	}
	oi = m.G16
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.Env.PyErr_GivenExceptionMatches(m, hp, oj)
	a = m.M
	if ok == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hq = Fn10451(m, ds)
	a = m.M
	if hq == 0 {
		goto Y
	}
	G = hq
	goto bj
dI:
	bU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	dt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hr {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hr + 1
ed:
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hs {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hs + 1
ee:
	ht = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ht {
		goto bv
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hu
	if hu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bv:
	aV = dt
	hv = bU
	hw = 2
	hx = b
	goto dJ
dK:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto bw
	}
	or = m.G16
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, hI, os)
	a = m.M
	if ot != 0 {
		goto ef
	}
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hJ
	cx = hJ
	goto l
bw:
	dv = Fn10451(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv
	if dv != 0 {
		S = dv
		goto dM
	}
	cx = 0
	goto l
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
eb:
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ab == Q {
		goto ah
	}
	ov = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if hQ&67108864 == 0 {
		goto eg
	}
	ow = Fn10564(m, ab, Q)
	a = m.M
	dA = ow
bx:
	if dA == 0 {
		k = hO
		l = bZ
		goto c
	}
ah:
	dB = m.G1
	Fn10448(m, dB+18460, 202, dB+1987)
	a = m.M
	Fn10562(m, l1, b+40, b+36, b+28)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[328])))
	oE = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX != oE {
		goto eh
	}
	oF = m.G5
	if ax != oF {
		goto t
	}
	goto s
eg:
	ox = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+84))
	if -1 < oy {
		goto v
	}
	if -1 < hQ {
		goto v
	}
	oz = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if oz&1073741824 == 0 {
		goto v
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if oA&64 == 0 {
		goto v
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if dx == 0 {
		goto ei
	}
	hR = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if 1 <= hR {
		goto ej
	}
	k = 0
	l = bZ
	goto c
v:
	oD = m.Env.PyErr_GivenExceptionMatches(m, ab, Q)
	a = m.M
	dA = oD
	goto bx
ei:
	dz = ab
ek:
	if dz == 0 {
		goto el
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if hU != Q {
		dz = hU
		goto ek
	}
	goto ah
ej:
	dy = dx + 16
	hS = hR
em:
	oB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if oB == Q {
		goto ah
	}
	hT = hS + -1
	if hT != 0 {
		dy = dy + 4
		hS = hT
		goto em
	}
	k = 0
	l = bZ
	goto c
el:
	oC = m.G18
	dA = base.B2i32(Q == oC)
	goto bx
eh:
	dC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	oG = m.G29
	if dC == oG {
		goto t
	}
	oH = m.G28
	if dC != oH {
		goto en
	}
	if ax == aX {
		goto s
	}
	goto t
en:
	oI = m.G27
	if dC != oI {
		goto t
	}
	if ax == aX {
		goto s
	}
	oJ = m.Env.PyUnicode_Equal(m, ax, aX)
	a = m.M
	iP = base.B2i32(oJ != 0)
	goto bs
d1:
	hV = 0
	hW = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if hV <= hW {
		hX = hW
		goto d2
	}
	d = hV
	e = 216
	goto a
u:
	ig = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[312])))
	dG = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[313])))
	oX = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, oW, dG, oX)
	a = m.M
	if a1 == 0 {
		goto eo
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ih {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = ih + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1
	ac = a1
eq:
	o1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[314])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	il = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if il == 0 {
		goto er
	}
	o3 = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ac, ik)
	a = m.M
	az = o3
es:
	if az != 0 {
		goto et
	}
	g = l0
	h = l1
	f = b
	i = 218
	goto b
d3:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto by
	}
	oQ = m.G16
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, h1, oR)
	a = m.M
	if oS != 0 {
		goto eu
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
by:
	dE = Fn10451(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dE
	if dE != 0 {
		R = dE
		goto d5
	}
	g = l0
	h = l1
	f = b
	i = 217
	goto b
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
d6:
	b0 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h2 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2 + 1
ev:
	h3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h3 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = h3 + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b1
	h4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h4 {
		goto bz
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h5
	if h5 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bz:
	h6 = b1
	ay = b0
	h7 = 2
	h8 = b
	goto d7
d8:
	id = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < id {
		goto u
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ie
	if ie != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto u
eo:
	ii = m.Env.PyErr_Occurred(m)
	a = m.M
	if ii == 0 {
		goto bA
	}
	oY = m.G16
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_GivenExceptionMatches(m, ii, oZ)
	a = m.M
	if o0 != 0 {
		goto ex
	}
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ij
	d = ij
	e = 218
	goto a
bA:
	dH = Fn10451(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dH
	if dH != 0 {
		ac = dH
		goto eq
	}
	d = 0
	e = 218
	goto a
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
er:
	o4 = m.Env.PyObject_GetAttr(m, ac, ik)
	a = m.M
	az = o4
	goto es
et:
	im = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < im {
		goto bB
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = in
	if in != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	io = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < io {
		goto bC
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ip
	if ip != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bC:
	if o5 != az {
		goto ey
	}
	iq = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[312])))
	dI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[313])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, o6, dI, o7)
	a = m.M
	if a2 == 0 {
		goto ez
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ir {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ir + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	ad = a2
eB:
	ph = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[314])))
	pi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if iC == 0 {
		goto eC
	}
	pj = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, ad, iB)
	a = m.M
	b3 = pj
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	iD = 0
	if b3 != 0 {
		goto eE
	}
	d = iD
	e = 219
	goto a
ey:
	s = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s != 0 {
		goto eF
	}
	g = l0
	h = l1
	f = b
	i = 221
	goto b
ez:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is == 0 {
		goto bD
	}
	o8 = m.G16
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, is, o9)
	a = m.M
	if pa != 0 {
		goto eG
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
bD:
	dJ = Fn10451(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dJ != 0 {
		ad = dJ
		goto eB
	}
	g = l0
	h = l1
	f = b
	i = 219
	goto b
eG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
eF:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	it = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < it {
		iu = dK
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = it + 1
	pb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = pb
eH:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = iu
	pc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < iv {
		iw = dL
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = iv + 1
	pd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+4))
	iw = pe
eI:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = iw
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ix = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if ix <= b2 {
		goto bE
	}
	if b2 <= ix>>1 {
		goto bE
	}
	iy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iy {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = iy + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = b2 + 1
	pf = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(pf+b2<<2))) = s
eK:
	iz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iz {
		goto bF
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iA
	if iA != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bE:
	pg = m.Env.PyList_Append(m, a3, s)
	a = m.M
	if pg != -1 {
		goto eK
	}
	d = 0
	e = 221
	goto a
eC:
	pk = m.Env.PyObject_GetAttr(m, ad, iB)
	a = m.M
	b3 = pk
	goto eD
eE:
	iE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iE {
		goto bG
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iF
	if iF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bG:
	t = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == 0 {
		g = l0
		h = l1
		f = b
		i = 219
		goto b
	}
	pl = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < iG {
		goto eL
	}
	pm = m.G5
	*(*int32)(unsafe.Add(a, uint32(pm))) = iG + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b3
	pn = m.G5
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iH = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if iH <= b4 {
		goto bH
	}
	if b4 <= iH>>1 {
		goto bH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iI + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = b4 + 1
	po = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(po+b4<<2))) = t
eN:
	iJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iJ {
		goto bI
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iK
	if iK != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = O
	goto g
bH:
	pp = m.Env.PyList_Append(m, a4, t)
	a = m.M
	if pp != -1 {
		goto eN
	}
	d = iD
	e = 219
	goto a
d0:
	pq = m.G9
	if H == pq {
		goto bJ
	}
	pr = m.G10
	if H == pr {
		goto bJ
	}
	ps = m.G5
	if H != ps {
		goto eO
	}
bJ:
	pt = m.G9
	dM = base.B2i32(H == pt)
eP:
	iM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bK:
	iO = 0
	if dM < iO {
		k = iO
		l = iL
		goto c
	}
	iP = dM
	goto bs
eO:
	pu = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	dM = pu
	goto eP
dU:
	iQ = 0
	iR = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if iQ <= iR {
		iS = iR
		goto dV
	}
	k = iQ
	l = 207
	goto c
bL:
	k = 0
	l = 208
	goto c
r:
	i9 = 209
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto eQ
	}
	k = 0
	l = i9
	goto c
dW:
	iV = m.Env.PyErr_Occurred(m)
	a = m.M
	if iV == 0 {
		goto eR
	}
	pF = m.G16
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, iV, pG)
	a = m.M
	if pH == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	iW = Fn10451(m, dN)
	a = m.M
	if iW == 0 {
		goto bL
	}
	I = iW
	goto bq
dX:
	dO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < iX {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = iX + 1
eS:
	iY = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iY {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = iY + 1
eT:
	iZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iZ {
		goto bM
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i0
	if i0 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	a7 = dO
	aA = dP
	i1 = 2
	i2 = b
	goto dY
dZ:
	i7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < i7 {
		goto r
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = i8
	if i8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto r
eQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ja {
		jb = dQ
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ja + 1
	pL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jb = pL
eU:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = jb
	pM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jc {
		jd = dR
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jc + 1
	pN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	jd = pO
eV:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = jd
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	je = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if je <= b7 {
		goto bN
	}
	if b7 <= je>>1 {
		goto bN
	}
	jf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jf {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jf + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = b7 + 1
	pP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+b7<<2))) = u
eX:
	jg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jg {
		goto bO
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jh
	if jh != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bO:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 == 0 {
		goto ai
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ji {
		goto ai
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jj
	if jj != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ai:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jk
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b9 == jk {
		goto aj
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jl {
		goto aj
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jm
	if jm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aj:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jn
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ca == jn {
		goto ak
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jo {
		goto ak
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jp
	if jp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
ak:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cb = *(*int32)(unsafe.Add(a, uint32(jq)))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(jq))) = pR
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jr
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cb == jr {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
al:
	if cd == 0 {
		goto am
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ju {
		goto am
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jv
	if jv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
am:
	if cc == 0 {
		o = O
		goto g
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jw {
		o = O
		goto g
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx
	if jx != 0 {
		o = O
		goto g
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	o = O
	goto g
bN:
	pQ = m.Env.PyList_Append(m, a8, u)
	a = m.M
	if pQ == -1 {
		k = u
		l = i9
		goto c
	}
	goto eX
dN:
	ce = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(S)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jy {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = jy + 1
eY:
	jz = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jz {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = jz + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ce
	jA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jA {
		goto bP
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jB
	if jB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bP:
	a9 = ce
	ae = dS
	jC = 2
	jD = b
	goto dO
dS:
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j4 {
		goto bQ
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j5
	if j5 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bQ:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ch == j6 {
		goto an
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j7 {
		goto an
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j8
	if j8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
an:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j9
	ci = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ci == j9 {
		goto ao
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ka {
		goto ao
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb
	if kb != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ao:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kc
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cj == kc {
		goto ap
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kd {
		goto ap
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ke
	if ke != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	o = O
	goto g
ac:
	jZ = 214
	j0 = m.G1
	Fn10448(m, j0+24774, jZ, j0+1987)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j1 {
		goto bR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j2
	if j2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bR:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j3
	k = j3
	l = jZ
	goto c
bn:
	pZ = *(*int32)(unsafe.Add(a, uint32(cg)+152))
	jS = m.T0[pZ].(func(*base.Module, int32, int32) int32)(m, cg, 0)
	a = m.M
	if jS != 0 {
		ag = jS
		goto dQ
	}
	jT = m.G5
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < jU {
		bb = jT
		goto ac
	}
	jV = m.G5
	*(*int32)(unsafe.Add(a, uint32(jV))) = jU + 1
	bb = jV
	goto ac
e0:
	ah = ck
	dV = 1
	goto aD
w:
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kW {
		goto d
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kX
	if kX == 0 {
		d8 = j
		goto C
	}
	goto d
e1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
e2:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kS = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < kS {
		kT = d6
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = kS + 1
	qG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kT = qG
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cp == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kU {
		goto aq
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kV
	if kV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cB = b
	cC = kT
	goto x
ca:
	if bc != 0 {
		goto e4
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p9 = m.G32
	kh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if p8 != p9 {
		goto e5
	}
	if kh <= ah {
		goto w
	}
	qa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(qa+ah<<2)))
	ki = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ki < 1073741824 {
		kk = ki
		dY = dW
		goto bS
	}
	dZ = dW
bT:
	ck = ah + 1
	kl = dZ
e6:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kl
	if cl == 0 {
		goto ar
	}
	km = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < km {
		goto ar
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kn
	if kn != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	qb = m.G9
	if bd == qb {
		goto bU
	}
	qc = m.G10
	if bd == qc {
		goto bU
	}
	qd = m.G5
	if bd != qd {
		goto e7
	}
bU:
	qe = m.G9
	kq = base.B2i32(bd == qe)
e8:
	if kq == 0 {
		goto bV
	}
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kr
	ks = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[312])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[316])))
	qj = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, qi, d1, qj)
	a = m.M
	if be == kr {
		goto e9
	}
	kt = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kt {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = kt + 1
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be
	U = be
fb:
	qn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qo = m.G21
	if qn == qo {
		goto fc
	}
	V = 0
	ai = U
	cm = -2147483647
	cn = b + 4
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	qp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qp
	bf = Fn10443(m, ai, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	if V == 0 {
		goto at
	}
	kz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kz {
		goto at
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kA
	if kA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	kB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kB {
		goto bW
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kC
	if kC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if bf != 0 {
		goto fd
	}
	d = j
	e = 172
	goto a
bV:
	qq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qr = m.G5
	if qq == qr {
		goto au
	}
	kF = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[312])))
	d4 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[313])))
	qt = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, qs, d4, qt)
	a = m.M
	if bg == 0 {
		goto fe
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kG {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = kG + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bg
	aj = bg
fg:
	qx = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[314])))
	qy = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if kK == 0 {
		goto fh
	}
	qz = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, aj, kJ)
	a = m.M
	ak = qz
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	if ak != 0 {
		goto fj
	}
	d = j
	e = 173
	goto a
fc:
	aC = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(U)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kv {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = kv + 1
fk:
	kw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kw {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = kw + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	d3 = 2
	kx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kx {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ky
	if ky != 0 {
		V = aC
		ai = aD
		cm = d3
		cn = b
		goto as
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	V = aC
	ai = aD
	cm = d3
	cn = b
	goto as
fm:
	d = j
	e = 172
	goto a
e9:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto bX
	}
	qk = m.G16
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, ku, ql)
	a = m.M
	if qm != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d = j
	e = 172
	goto a
fo:
	d = j
	e = 171
	goto a
e7:
	kp = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if kp < 0 {
		goto fo
	}
	kq = kp
	goto e8
fp:
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko == 0 {
		goto w
	}
	qf = m.G23
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = Fn10474(m, ko, qg)
	a = m.M
	if qh != 0 {
		goto e1
	}
	d = j
	e = 170
	goto a
e4:
	d0 = m.T0[bc].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	if d0 == 0 {
		goto fp
	}
	ck = ah
	kl = d0
	goto e6
bS:
	*(*int32)(unsafe.Add(a, uint32(dY))) = kk + 1
	dZ = dY
	goto bT
e5:
	if kh <= ah {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(j+ah<<2+16)))
	kj = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kj {
		dZ = dX
		goto bT
	}
	kk = kj
	dY = dX
	goto bS
bX:
	d2 = Fn10451(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	if d2 == 0 {
		goto fm
	}
	U = d2
	goto fb
fn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bX
fd:
	kD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kD {
		goto bY
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kE
	if kE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto bV
au:
	qC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qC != 0 {
		goto e0
	}
	qD = m.G5
	kP = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < kP {
		goto fq
	}
	qE = m.G5
	*(*int32)(unsafe.Add(a, uint32(qE))) = kP + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if co == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kQ {
		goto av
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kR
	if kR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	qF = m.G5
	cB = b
	cC = qF
	goto x
fe:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto bZ
	}
	qu = m.G16
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	qw = m.Env.PyErr_GivenExceptionMatches(m, kH, qv)
	a = m.M
	if qw != 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kI = 173
	if j != 0 {
		bm = l0
		bn = l1
		bo = b
		bp = j
		bq = kI
		goto A
	}
	g = l0
	h = l1
	f = b
	i = kI
	goto b
bZ:
	d5 = Fn10451(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d5
	if d5 == 0 {
		aE = j
		aF = 173
		goto i
	}
	aj = d5
	goto fg
fr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bZ
fh:
	qA = m.Env.PyObject_GetAttr(m, aj, kJ)
	a = m.M
	ak = qA
	goto fi
fj:
	kL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kL {
		goto b0
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kM
	if kM != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kN {
		goto b1
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kO
	if kO != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if qB != ak {
		goto e2
	}
	goto au
	goto au
}
