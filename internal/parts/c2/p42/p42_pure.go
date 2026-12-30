//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p41"
	"unsafe"
)

func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn6470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, lL, b, es, lM, et, lN, aW, s, j, lO, lP, aC, cK, lQ, eu int32
	var cL, b5, ev, d, ew, ex, ey, ez, lR, cM, lS, a9, eA, eB, lT, lU int32
	var lV, eC, Z, lW, lX, cN, cO, eD, eE, eF, eG, ba, aX, eH, eI, lY int32
	var eJ, eK, eL, eM, cP, cQ, aD, lZ, eN, l4, eO, l5, l6, O, eP, eQ int32
	var eR, eS, l7, l8, h, eT, cR, eU, eV, eW, cS, e, H, l9, eX, ma int32
	var eY, mb, mc, bb, bc, eZ, e0, cT, cU, e1, e2, am, aE, b6, b7, md int32
	var me, mf, mg, e3, e4, e5, e6, aa, mh, e7, e8, mi, mj, e9, fa, mk int32
	var b8, ml, fb, mm, b9, I, cV, fc, fd, fe, cW, ff, mn, ca, c, t int32
	var mo, mp, fg, cb, mq, cX, fh, cY, fi, cZ, fj, cc, mr, c0, fk, ms int32
	var mt, mu, cd, fl, fm, mv, mw, mx, fn, my, fo, fp, fq, bd, c1, mz int32
	var fr, mA, mB, mC, mD, mE, an, fs, c2, c3, be, aY, ft, ao, fu, fv int32
	var fw, fx, bf, fy, fz, P, R, S, ab, mF, mG, mH, aF, fA, fB, i int32
	var fC, fD, c4, fE, mI, c5, mJ, bg, fF, fG, mK, mL, mM, fH, ac, mN int32
	var mO, ce, c6, fI, fJ, fK, fL, fM, fN, bh, fO, mP, cf, fP, fQ, fR int32
	var fS, T, fT, fU, c7, fV, c8, fW, fX, mQ, c9, mR, bi, fY, fZ, mS int32
	var mT, mU, f0, da, f1, f2, ap, mV, mW, cg, db, f3, f4, f5, f6, aZ int32
	var f7, bj, f8, U, f9, ga, gb, gc, dc, mX, mY, mZ, m0, gd, ge, gf int32
	var gg, gh, gi, gj, aq, m1, m2, V, m3, m4, m5, m6, gk, gl, gm, gn int32
	var gp, gq, m7, m8, ar, m9, gr, na, gs, nb, nc, ch, gt, gu, nd, gv int32
	var ne, gw, nf, ng, aG, gx, gy, nh, ni, nj, dd, nk, gz, nl, gA, nm int32
	var nn, ci, bk, bl, no, np, W, nq, nr, as, ns, gB, nt, gC, nu, nv int32
	var at, gD, gE, gF, de, nw, nx, a0, gG, gH, gI, gJ, ny, nz, cj, df int32
	var gK, gL, gM, gN, dg, a1, gO, gP, nA, aH, gQ, a2, gR, gS, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, nB, g9 int32
	var ha, ad, ae, af, ag, ck, nC, nD, hb, nE, hc, hd, he, hf, hg, bm int32
	var dh, nF, nG, au, nH, hh, nI, hi, nJ, nK, cl, hj, hk, av, nL, di int32
	var hl, nM, nN, hm, nO, nP, aw, dj, nQ, hn, nR, ho, nS, nT, cm, hp int32
	var hq, bn, dk, nU, dl, hr, nV, nW, hs, X, ht, ax, J, hu, nX, nY int32
	var hv, hw, dm, bo, bp, nZ, hx, dn, aI, ay, n0, n1, hy, bq, n2, do int32
	var hz, dp, hA, dq, hB, dr, hC, hD, n3, n4, n5, ds, hE, hF, dt, n6 int32
	var hG, cn, hH, hI, n7, du, hJ, n8, n9, oa, hK, ob, hL, oc, od, dv int32
	var a3, br, dw, hM, K, hN, oe, of, co, hO, hP, hQ, hR, hS, og, dx int32
	var oh, aJ, hT, oi, oj, a4, hU, hV, hW, ok, cp, hX, hY, hZ, bs, h0 int32
	var h1, h2, cq, Q, h3, h4, ol, h5, om, h6, on, oo, cr, h7, h8, op int32
	var h9, oq, ia, or, os, cs, ah, ib, ot, dy, ou, dz, ic, id, ct, ie int32
	var aK, aL, aM, aN, dA, dB, dC, dD, dE, dF, dG, bt, bu, ig, cu, cv int32
	var cw, cx, cy, bv, dH, dI, dJ, dK, dL, dM, dN, ih, ii, ij, ik, dO int32
	var dP, dQ, dR, dS, dT, dU, il, cz, im, aO, aP, in, io, ip, bw, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, dV, a5, iz, iA, iB, iC, iD, iE int32
	var iF, iG, iH, iI, f, iJ, iK, iL, ov, iM, ow, iN, ox, oy, aQ, dW int32
	var cA, oz, oA, Y, iO, iP, iQ, iR, ai, oB, oC, oD, oE, iS, iT, iU int32
	var iV, iW, oF, iX, oG, iY, oH, oI, aj, dX, iZ, i0, i1, i2, oJ, oK int32
	var oL, oM, az, i3, i4, oN, oO, oP, oQ, i5, oR, oS, dY, bx, i6, i7 int32
	var i8, i9, oT, ja, jb, oU, dZ, oV, by, jc, jd, oW, oX, oY, je, L int32
	var oZ, jf, o0, jg, o1, o2, aA, bz, cB, o3, jh, o4, ji, o5, o6, ak int32
	var d0, jj, jk, jl, jm, o7, o8, o9, pa, aR, jn, jo, jp, pb, pc, d1 int32
	var d2, jq, jr, js, jt, ju, bA, jv, a6, a7, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, cC, bB, pd, aS, jH, pe, pf, d3, jI, jJ, jK int32
	var jL, jM, jN, jO, d4, d5, d6, d7, d8, d9, ea, jP, jQ, r, pg, jR int32
	var ph, jS, pi, pj, N, jT, pk, bC, pl, pm, eb, pn, po, pp, al, pq int32
	var pr, ps, pt, pu, ec, jU, jV, jW, bD, pv, bE, jX, jY, jZ, j0, pw int32
	var ed, px, bF, j1, j2, py, pz, pA, j3, aT, pB, aB, j4, pC, pD, j5 int32
	var j6, j7, j8, j9, ka, kb, ee, kc, kd, ef, pE, ke, kf, g, pF, kg int32
	var pG, kh, pH, pI, eg, ki, pJ, kj, pK, kk, pL, pM, aU, cD, kl, km int32
	var kn, ko, kp, kq, kr, pN, ks, pO, kt, pP, pQ, cE, ku, kv, pR, eh int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, ei, kK int32
	var kL, ej, bG, kM, kN, kO, kP, kQ, kR, kS, kT, kU, bH, ek, cF, kV int32
	var kW, kX, kY, kZ, el, em, en, eo, ep, eq, er, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, k0, bT, k1, k2, k3, k4, k5, k6, aV, cG int32
	var cH, u, k, v, w, l, n, o, p, q, x, y, z, A, B, C int32
	var D, E, F, G, cI, k7, k8, k9, la, cJ, lb, lc, ld, le, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, bU, lo, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, lJ, lK int32
	_ = mC
	a8 = 0
	lL = m.G0
	b = lL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	es = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lM
	et = 94
	lN = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	aW = Fn6413(m, lN, b+16, 1, a8, a8)
	a = m.M
	if aW != 0 {
		goto bL
	}
	s = 0
	k = a8
	v = s
	w = et
	l = s
	n = s
	o = s
	p = s
	q = s
	x = s
	y = s
	z = s
	A = s
	B = s
	C = s
	D = s
	E = s
	F = s
	G = s
a:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == 0 {
		goto n
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < k7 {
		goto n
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = k8
	if k8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < k9 {
		goto o
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = la
	if la != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cJ == 0 {
		goto p
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lb {
		goto p
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lc
	if lc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
p:
	if p == 0 {
		goto q
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ld {
		goto q
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = le
	if le != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	lf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lf {
		goto r
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lg
	if lg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if n == 0 {
		goto s
	}
	lh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lh {
		goto s
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = li
	if li != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lj {
		goto t
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lk
	if lk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	ll = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ll {
		goto u
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lm
	if lm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	ln = m.G1
	Fn6420(m, ln+18206, w, ln+3261)
	a = m.M
	bU = v
	lo = 0
	bV = x
	bW = y
	bX = z
	bY = A
	bZ = B
	b0 = C
	b1 = D
	b2 = E
	b3 = F
	b4 = G
bM:
	if b4 == 0 {
		goto v
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lp {
		goto v
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = lq
	if lq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
v:
	if b3 == 0 {
		goto w
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < lr {
		goto w
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ls
	if ls != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
w:
	if b2 == 0 {
		goto x
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < lt {
		goto x
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = lu
	if lu != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
x:
	if b1 == 0 {
		goto y
	}
	lv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lv {
		goto y
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lw
	if lw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	if bU == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	if b0 == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
A:
	if bZ == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	m.G0 = b + 64
	return lo
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[0])))
	aC = Fn6414(m, aW, lP)
	a = m.M
	if aC == j {
		k = j
		v = j
		w = et
		l = j
		n = j
		o = j
		p = j
		q = j
		x = j
		y = j
		z = j
		A = j
		B = j
		C = j
		D = j
		E = j
		F = j
		G = j
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lQ != 0 {
		cL = cK
		b5 = 0
		goto ad
	}
	if cK <= 1073741823 {
		goto bN
	}
	d = aC
G:
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ae:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	ez = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[2])))
	cM = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[3])))
	lS = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, cM, lS)
	a = m.M
	if a9 == ey {
		goto bO
	}
	eA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eA {
		Z = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eA + 1
	Z = a9
af:
	lW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lX = m.G27
	if lW == lX {
		goto bP
	}
	ba = Z
	aX = 0
	eH = -2147483647
	eI = b + 20
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	lY = Fn6419(m, ba, eI, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lY
	if aX == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
H:
	eL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eL {
		goto ag
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eM
	if eM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ag:
	cP = 0
	cQ = 96
	aD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD == cP {
		cG = cP
		cH = cQ
		goto e
	}
	lZ = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[4])))
	l4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if eO == 0 {
		goto bR
	}
	l5 = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, aD, eN)
	a = m.M
	O = l5
bS:
	if O == 0 {
		cG = cP
		cH = cQ
		goto e
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eP {
		goto ah
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eQ
	if eQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eR {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = eR + 1
bT:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	h = m.Env.PyObject_VectorcallMethod(m, l8, b+16, int32(-2147483647), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto I
	}
	cR = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cR
	if cR != 0 {
		eV = cR
		goto bU
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU
bU:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eW
	if eW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	cS = 0
	if h == cS {
		cG = cS
		cH = cQ
		goto e
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e != 0 {
		goto bV
	}
	H = 0
	k = cS
	v = H
	w = 97
	l = H
	n = H
	o = H
	p = H
	q = H
	x = H
	y = H
	z = H
	A = H
	B = H
	C = H
	D = H
	E = H
	F = h
	G = d
	goto a
ad:
	if 1073741823 < cL {
		d = b5
		goto G
	}
	ev = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ev
	if ev != 0 {
		d = b5
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = b5
	goto G
bN:
	eu = cK + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eu
	cL = eu
	b5 = aC
	goto ad
e:
	u = 0
	k = cG
	v = u
	w = cH
	l = u
	n = u
	o = u
	p = u
	q = u
	x = u
	y = u
	z = u
	A = u
	B = u
	C = u
	D = u
	E = u
	F = u
	G = d
	goto a
ai:
	cG = 0
	cH = 96
	goto e
bO:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bW
	}
	lT = m.G13
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_GivenExceptionMatches(m, eB, lU)
	a = m.M
	if lV == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eC = Fn6422(m, cM)
	a = m.M
	if eC == 0 {
		goto ai
	}
	Z = eC
	goto af
bP:
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eD {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eD + 1
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < eE {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = eE + 1
bY:
	eF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eF {
		goto aj
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eG
	if eG != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	ba = cN
	aX = cO
	eH = 2
	eI = b + 16
	goto bQ
bR:
	l6 = m.Env.PyObject_GetAttr(m, aD, eN)
	a = m.M
	O = l6
	goto bS
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	l9 = m.G5
	eX = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < eX {
		goto bZ
	}
	ma = m.G5
	*(*int32)(unsafe.Add(a, uint32(ma))) = eX + 1
bZ:
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eY {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eY + 1
b0:
	mb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mc = m.G27
	if mb == mc {
		goto b1
	}
	am = 0
	aE = d
	b6 = -2147483645
	b7 = b + 16 | 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	md = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = md
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mf
	mg = Fn6419(m, aE, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mg
	if am == 0 {
		goto K
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e3 {
		goto K
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e4
	if e4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	e5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e5 {
		goto ak
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e6
	if e6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mh = m.G5
	e7 = 0
	if aa == e7 {
		k0 = mh
		goto al
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	mi = m.G28
	if e8 == mi {
		goto b2
	}
	mj = m.G29
	if e8 != mj {
		goto b3
	}
b2:
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e9 + 1
b4:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fa
	I = aa
	cV = fa
b5:
	fc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fc {
		goto am
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fd
	if fd != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
am:
	fe = 16
	cW = b + fe | 4
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ff
	mn = m.G5
	ca = ff
	c = mn
L:
	t = ca
an:
	if cV != 0 {
		goto b6
	}
	mo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mp = m.G28
	fg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if mo != mp {
		goto b7
	}
	if fg <= cb {
		goto f
	}
	mq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(mq+cb<<2)))
	fh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if fh < 1073741824 {
		cZ = cX
		fj = fh
		goto ao
	}
	cc = cX
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc
	mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mr + 1
	f = cc
b8:
	if t == 0 {
		goto M
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iJ {
		goto M
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iK
	if iK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	iL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iL {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iL + 1
b9:
	ov = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[7])))
	ow = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iN == 0 {
		goto ca
	}
	ox = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, f, iM)
	a = m.M
	aQ = ox
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	dW = 104
	if aQ != 0 {
		goto cc
	}
	cA = 0
	d5 = cA
	d6 = dW
	d7 = cA
	d8 = cA
	d9 = cA
	ea = l1
aq:
	bL = d5
	bM = d6
	bN = d7
	bO = d8
	bP = d9
	bQ = ea
	bR = 0
g:
	bS = 0
	k = bL
	v = f
	w = bM
	l = bN
	n = bO
	o = bP
	p = bQ
	q = I
	x = bR
	y = bS
	z = bS
	A = bS
	B = bS
	C = bS
	D = c
	E = e
	F = h
	G = d
	goto a
b1:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eZ + 1
cd:
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0 + 1
ce:
	cT = 4
	cU = b + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e1 {
		am = bc
		aE = bb
		b6 = cT
		b7 = cU
		goto J
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e2
	if e2 != 0 {
		am = bc
		aE = bb
		b6 = cT
		b7 = cU
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	am = bc
	aE = bb
	b6 = cT
	b7 = cU
	goto J
ar:
	aV = 0
	k = e7
	v = aV
	w = 101
	l = k1
	n = k2
	o = k3
	p = k4
	q = k5
	x = aV
	y = aV
	z = aV
	A = aV
	B = aV
	C = aV
	D = k6
	E = e
	F = h
	G = d
	goto a
al:
	bT = 0
	k1 = bT
	k2 = bT
	k3 = bT
	k4 = bT
	k5 = bT
	k6 = k0
	goto ar
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	mk = m.G5
	b8 = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	if b8 == 0 {
		k0 = mk
		goto al
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(ml)+112))
	mm = m.G5
	if fb != 0 {
		I = b8
		cV = fb
		goto b5
	}
	b9 = 0
	k1 = b9
	k2 = b9
	k3 = b9
	k4 = b9
	k5 = b8
	k6 = mm
	goto ar
d:
	bK = 0
	bL = bK
	bM = bJ
	bN = bK
	bO = bK
	bP = bK
	bQ = bK
	bR = ai
	goto g
as:
	bJ = 108
	goto d
N:
	bI = 0
	k = el
	v = r
	w = em
	l = en
	n = eo
	o = ep
	p = eq
	q = I
	x = er
	y = bI
	z = bI
	A = bI
	B = bI
	C = bI
	D = c
	E = e
	F = h
	G = d
	goto a
at:
	el = kV
	em = kW
	en = kX
	eo = kY
	ep = kZ
	eq = 0
	er = ai
	goto N
au:
	cF = 0
	kV = cF
	kW = jT
	kX = cF
	kY = cF
	kZ = cF
	goto at
av:
	ek = 0
	kV = ek
	kW = 110
	kX = ek
	kY = ek
	kZ = r
	goto at
aw:
	bH = 0
	k = kM
	v = kN
	w = kO
	l = kP
	n = kQ
	o = kR
	p = kS
	q = kT
	x = kU
	y = bH
	z = bH
	A = bH
	B = bH
	C = bH
	D = c
	E = e
	F = h
	G = d
	goto a
cf:
	bG = 0
	kM = bG
	kN = g
	kO = ej
	kP = bG
	kQ = bG
	kR = bG
	kS = bG
	kT = I
	kU = ai
	goto aw
O:
	goto cf
cg:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kK = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < kK {
		goto ax
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = kL
	if kL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	t = g
	goto an
ay:
	kM = kC
	kN = kD
	kO = kE
	kP = kF
	kQ = kG
	kR = kH
	kS = kI
	kT = kJ
	kU = 0
	goto aw
az:
	kC = kw
	kD = kx
	kE = ky
	kF = kz
	kG = kA
	kH = kB
	kI = 0
	kJ = I
	goto ay
f:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	mv = m.G5
	mw = m.G21
	mx = m.G22
	fn = base.B2i32(c == mx) | (base.B2i32(c == mw) | base.B2i32(c == mv))
	if fn != 1 {
		goto ch
	}
	my = m.G22
	fq = base.B2i32(c == my)
ci:
	if fq != 0 {
		goto cj
	}
	bd = 0
	ad = bd
	ae = bd
	af = bd
	ag = bd
	ck = bd
P:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[8])))
	hb = Fn6467(m, l2, nD)
	a = m.M
	if 0 <= hb {
		goto ck
	}
	cx = 0
	cy = 143
Q:
	bv = 0
	dH = cx
	dI = cy
	dJ = bv
	dK = bv
	dL = bv
	dM = bv
	dN = bv
aB:
	ih = 0
	k = dH
	v = t
	w = dI
	l = dJ
	n = dK
	o = dL
	p = dM
	q = dN
	x = ih
	y = ih
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
b6:
	c0 = m.T0[cV].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	if c0 != 0 {
		f = c0
		goto b8
	}
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto f
	}
	ms = m.G18
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = Fn6471(m, fk, mt)
	a = m.M
	if mu != 0 {
		goto cl
	}
	cd = 0
	kw = cd
	kx = t
	ky = 101
	kz = cd
	kA = cd
	kB = cd
	goto az
ao:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fj + 1
	cc = cZ
	goto ap
b7:
	if fg <= cb {
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I+fe+cb<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fi {
		cc = cY
		goto ap
	}
	cZ = cY
	fj = fi
	goto ao
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aC:
	k = iz
	v = t
	w = iA
	l = iB
	n = iC
	o = iD
	p = iE
	q = an
	x = iF
	y = iG
	z = iH
	A = iI
	B = i
	C = aF
	D = c
	E = e
	F = h
	G = d
	goto a
R:
	a5 = 0
	iz = dV
	iA = 119
	iB = a5
	iC = a5
	iD = a5
	iE = a5
	iF = a5
	iG = a5
	iH = ao
	iI = P
	goto aC
aD:
	iz = iq
	iA = ir
	iB = is
	iC = it
	iD = iu
	iE = iv
	iF = iw
	iG = ix
	iH = iy
	iI = T
	goto aC
aE:
	bw = 0
	iq = in
	ir = io
	is = ip
	it = bw
	iu = bw
	iv = bw
	iw = bw
	ix = bw
	iy = ao
	goto aD
b:
	in = aO
	io = aP
	ip = 0
	goto aE
aF:
	aO = im
	aP = 121
	goto b
h:
	aO = cz
	aP = 124
	goto b
aG:
	aO = aq
	aP = 130
	goto b
S:
	il = 0
	iq = dP
	ir = dQ
	is = dR
	it = dS
	iu = dT
	iv = dU
	iw = il
	ix = il
	iy = bk
	goto aD
aH:
	dO = 0
	dP = ii
	dQ = ij
	dR = ik
	dS = dO
	dT = dO
	dU = dO
	goto S
cm:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	ft = aY
	ao = aY
	fu = aY
	fv = aY
	fw = aY
cn:
	fx = ft
	bf = fv
	fy = fu
	fz = fw
co:
	P = fz
	R = fy
	S = fx
aI:
	ab = 0
	mF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mH = Fn6473(m, an, mF, b+56, b+52, b+60, mG)
	a = m.M
	switch mH + 1 {
	case 0:
		k = ab
		v = t
		w = fs
		l = ab
		n = ab
		o = ab
		p = ab
		q = an
		x = ab
		y = ab
		z = ao
		A = P
		B = R
		C = S
		D = c
		E = e
		F = h
		G = d
		goto a
	case 1:
		goto cp
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		goto T
	}
	fA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fA {
		goto T
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fB
	if fB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	fE = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[2])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[9])))
	mJ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mI, c5, mJ)
	a = m.M
	if bg == c4 {
		goto cq
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fF {
		ac = bg
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fF + 1
	ac = bg
aJ:
	mN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mO = m.G27
	if mN == mO {
		goto cr
	}
	fM = -2147483645
	fN = 0
	bh = ac
	fO = cW
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fN
	mP = Fn6419(m, bh, fO, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mP
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cf == 0 {
		goto V
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fP {
		goto V
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fQ
	if fQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fR {
		goto aK
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fS
	if fS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aK:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		goto ct
	}
	dV = 0
	goto R
W:
	be = 0
	kC = c2
	kD = t
	kE = c3
	kF = be
	kG = be
	kH = be
	kI = be
	kJ = be
	goto ay
ch:
	fo = 0
	fp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fo <= fp {
		fq = fp
		goto ci
	}
	c2 = fo
	c3 = 116
	goto W
cj:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	mz = m.G5
	if l1 == mz {
		fr = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = fr + 19817
		mA = m.G4
		mB = *(*int32)(unsafe.Add(a, uint32(mA)))
		mC = m.Env.PyErr_Format(m, mB, fr+122409, b)
		a = m.M
		c2 = c1
		c3 = 117
		goto W
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[10])))
	an = Fn6472(m, l1, mE, b+48, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fs = 117
	if an != 0 {
		goto cm
	}
	c2 = c1
	c3 = fs
	goto W
cu:
	gj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gj {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gj + 1
cv:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[11])))
	V = m.Env.PyObject_VectorcallMethod(m, m2, b+16, int32(-2147483647), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	Fn6407(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	if V != 0 {
		goto cw
	}
	aO = aq
	aP = 129
	goto b
aL:
	mV = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mW = m.G27
	if mV == mW {
		goto cx
	}
	aZ = 0
	f7 = -2147483647
	bj = ap
	f8 = b + 20
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	U = Fn6419(m, bj, f8, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	if aZ == 0 {
		goto X
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto X
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ga
	if ga != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	gb = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gb {
		goto aM
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gc
	if gc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aM:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	if U == dc {
		cz = dc
		goto h
	}
	mX = m.G22
	if U == mX {
		goto aN
	}
	mY = m.G21
	if U == mY {
		goto aN
	}
	mZ = m.G5
	if U != mZ {
		goto cz
	}
aN:
	m0 = m.G22
	gf = base.B2i32(U == m0)
cA:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gg {
		goto aO
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gh
	if gh != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gi
	if gf == gi {
		fx = aF
		bf = 1
		fy = i
		fz = T
		goto co
	}
	goto cu
cp:
	f1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f1 {
		ad = ao
		ae = P
		af = R
		ag = S
		ck = bf
		goto P
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f2
	if f2 != 0 {
		ad = ao
		ae = P
		af = R
		ag = S
		ck = bf
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ad = ao
	ae = P
	af = R
	ag = S
	ck = bf
	goto P
cB:
	fX = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[2])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[12])))
	mR = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, c9, mR)
	a = m.M
	if bi == 0 {
		goto cC
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fY {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fY + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	ap = bi
	goto aL
cq:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cE
	}
	mK = m.G13
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, fG, mL)
	a = m.M
	if mM == 0 {
		dV = ab
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	fH = Fn6422(m, c5)
	a = m.M
	if fH == 0 {
		dV = ab
		goto R
	}
	ac = fH
	goto aJ
cr:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ce
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fI {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fI + 1
cF:
	fJ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fJ {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
cG:
	fK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	fM = 4
	fN = ce
	bh = c6
	fO = b + 16
	goto cs
ct:
	if P == 0 {
		goto Y
	}
	fT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fT {
		goto Y
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fU
	if fU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c7
	fV = m.Env.PyDict_Contains(m, e, aF)
	a = m.M
	if fV < c7 {
		im = c7
		goto aF
	}
	if fV == 1 {
		P = T
		R = i
		S = aF
		goto aI
	}
	c8 = 0
	fW = m.Env.PyDict_Contains(m, e, T)
	a = m.M
	if fW < c8 {
		im = c8
		goto aF
	}
	if fW == 1 {
		P = T
		R = i
		S = aF
		goto aI
	}
	goto cB
cC:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto aQ
	}
	mS = m.G13
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, fZ, mT)
	a = m.M
	if mU != 0 {
		goto cH
	}
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f0
	cz = f0
	goto h
aQ:
	da = Fn6422(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = da
	if da != 0 {
		ap = da
		goto aL
	}
	cz = c8
	goto h
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cx:
	cg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	db = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < f3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = f3 + 1
cI:
	f4 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < f4 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = f4 + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	f5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	aZ = db
	f7 = 2
	bj = cg
	f8 = b + 16
	goto cy
cz:
	gd = 0
	ge = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if ge < gd {
		cz = gd
		goto h
	}
	gf = ge
	goto cA
cw:
	m3 = m.G22
	if V == m3 {
		goto aS
	}
	m4 = m.G21
	if V == m4 {
		goto aS
	}
	m5 = m.G5
	if V != m5 {
		goto cK
	}
aS:
	m6 = m.G22
	gm = base.B2i32(V == m6)
cL:
	gn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gn {
		goto aT
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gp
	if gp != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gq
	if gm == gq {
		goto cM
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[13])))
	ar = Fn6415(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	if ar == 0 {
		goto aG
	}
	m9 = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[14])))
	na = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if gs == 0 {
		goto cN
	}
	nb = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ar, gr)
	a = m.M
	ch = nb
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	if ch == 0 {
		goto aG
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gt {
		goto aU
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gu
	if gu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bk = ch
aV:
	Fn6407(m, ao)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bl
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[13])))
	W = Fn6415(m, np)
	a = m.M
	if W != 0 {
		goto cP
	}
	ii = 0
	ij = 136
	ik = bl
	goto aH
cK:
	gk = 0
	gl = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if gk <= gl {
		gm = gl
		goto cL
	}
	in = 0
	io = 129
	ip = gk
	goto aE
cM:
	nd = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[15])))
	ne = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if gw == 0 {
		goto cQ
	}
	nf = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, i, gv)
	a = m.M
	aG = nf
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if aG != 0 {
		goto cS
	}
	aO = aq
	aP = 131
	goto b
cN:
	nc = m.Env.PyObject_GetAttr(m, ar, gr)
	a = m.M
	ch = nc
	goto cO
cQ:
	ng = m.Env.PyObject_GetAttr(m, i, gv)
	a = m.M
	aG = ng
	goto cR
cS:
	gx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gx {
		goto aW
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gy
	if gy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	nh = m.G5
	if aG == nh {
		goto cT
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[16])))
	dd = Fn6415(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dd
	if dd != 0 {
		bk = dd
		goto aV
	}
	aO = aq
	aP = 133
	goto b
cT:
	nk = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[17])))
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gA == 0 {
		goto cU
	}
	nm = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, i, gz)
	a = m.M
	ci = nm
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	if ci != 0 {
		bk = ci
		goto aV
	}
	aO = aq
	aP = 135
	goto b
cU:
	nn = m.Env.PyObject_GetAttr(m, i, gz)
	a = m.M
	ci = nn
	goto cV
cP:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[13])))
	as = Fn6415(m, nr)
	a = m.M
	if as != 0 {
		goto cW
	}
	gG = 0
	gH = 138
	gI = bl
cX:
	gJ = 0
	dP = gG
	dQ = gH
	dR = gI
	dS = gJ
	dT = gJ
	dU = W
	goto S
cY:
	nB = m.Env.PyDict_SetItem(m, e, T, a2)
	a = m.M
	if 0 <= nB {
		goto cZ
	}
	ii = gZ
	ij = 136
	ik = 0
	goto aH
aX:
	dP = g4
	dQ = g5
	dR = g6
	dS = 0
	dT = g7
	dU = g8
	goto S
c0:
	ny = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nz = m.G27
	if ny == nz {
		goto c1
	}
	dg = 0
	a1 = W
	gO = -2147483646
	gP = cW
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dg
	nA = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[18])))
	if aH == 0 {
		g1 = at
		g2 = a0
		g3 = a1
		goto c3
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gQ + 1
c4:
	a2 = m.Env.PyObject_Vectorcall(m, a1, gP, gO, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	Fn6407(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gR {
		goto aY
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gS
	if gS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aY:
	gT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gT {
		goto aZ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gU
	if gU != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aZ:
	gV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	gX = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gX {
		goto a1
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gY
	if gY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a1:
	gZ = 0
	if a2 != 0 {
		goto cY
	}
	g0 = 0
	g1 = gZ
	g2 = g0
	g3 = g0
c3:
	g4 = g1
	g5 = 136
	g6 = 0
	g7 = g2
	g8 = g3
	goto aX
cW:
	ns = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[19])))
	nt = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nt)+72))
	if gC == 0 {
		goto c5
	}
	nu = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, as, gB)
	a = m.M
	at = nu
c6:
	if at != 0 {
		goto c7
	}
	g4 = 0
	g5 = 138
	g6 = bl
	g7 = as
	g8 = W
	goto aX
c5:
	nv = m.Env.PyObject_GetAttr(m, as, gB)
	a = m.M
	at = nv
	goto c6
c7:
	gD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gD {
		goto a2
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gE
	if gE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a2:
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gF + 1
c8:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[20])))
	a0 = m.Env.PyObject_VectorcallMethod(m, nx, b+16, int32(-2147483647), de)
	a = m.M
	Fn6407(m, i)
	a = m.M
	if a0 != 0 {
		goto c0
	}
	gG = at
	gH = 139
	gI = de
	goto cX
c1:
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cj
	df = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gK {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gK + 1
c9:
	gL = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gL {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gL + 1
da:
	gM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gM {
		goto a3
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gN
	if gN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a3:
	dg = cj
	a1 = df
	gO = 3
	gP = b + 16
	goto c2
cZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g9 {
		goto a4
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ha
	if ha != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ft = aF
	ao = bk
	fu = i
	fv = bf
	fw = T
	goto cn
ck:
	if fn == 0 {
		goto db
	}
	nE = m.G22
	he = base.B2i32(c == nE)
dc:
	hf = 0
	if he != 0 {
		goto dd
	}
	bt = hf
	bu = 0
i:
	ig = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ig {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ig + 1
de:
	bU = t
	lo = e
	bV = bt
	bW = bu
	bX = ad
	bY = ae
	bZ = af
	b0 = ag
	b1 = c
	b2 = e
	b3 = h
	b4 = d
	goto bM
db:
	hc = 0
	hd = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hc <= hd {
		he = hd
		goto dc
	}
	cx = hc
	cy = 146
	goto Q
j:
	cw = 0
	dH = bm
	dI = cu
	dJ = cw
	dK = cw
	dL = cw
	dM = cw
	dN = cv
	goto aB
dd:
	hg = 0
	if hb|ck == hg {
		bt = hf
		bu = hg
		goto i
	}
	bm = 0
	dh = 150
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[13])))
	au = Fn6415(m, nG)
	a = m.M
	if au == bm {
		cx = bm
		cy = dh
		goto Q
	}
	nH = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[21])))
	nI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nI)+72))
	if hi == 0 {
		goto df
	}
	nJ = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, au, hh)
	a = m.M
	cl = nJ
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	if cl == 0 {
		cu = dh
		cv = au
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hj {
		goto a5
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hk
	if hk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a5:
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av == 0 {
		cx = bm
		cy = dh
		goto Q
	}
	nL = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[22])))
	hl = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hl {
		hm = di
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hl + 1
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[22])))
	hm = nN
dh:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = hm
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[13])))
	aw = Fn6415(m, nP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	dj = 151
	if aw == 0 {
		cu = dj
		cv = av
		goto j
	}
	nQ = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[23])))
	nR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if ho == 0 {
		goto di
	}
	nS = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, aw, hn)
	a = m.M
	cm = nS
dj:
	if cm == 0 {
		cu = dj
		cv = av
		goto j
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hp {
		goto a6
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hq
	if hq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	if bn != 0 {
		goto dk
	}
	dk = 0
	dH = bm
	dI = dj
	dJ = dk
	dK = dk
	dL = dk
	dM = cm
	dN = av
	goto aB
df:
	nK = m.Env.PyObject_GetAttr(m, au, hh)
	a = m.M
	cl = nK
	goto dg
di:
	nT = m.Env.PyObject_GetAttr(m, aw, hn)
	a = m.M
	cm = nT
	goto dj
dk:
	nU = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[24])))
	hr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hr {
		hs = dl
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hr + 1
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[24])))
	hs = nW
dl:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = hs
	X = m.Env.PyList_New(m, int32(2))
	a = m.M
	if X == 0 {
		cu = 149
		cv = av
		goto j
	}
	ht = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(ht)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ht))) = av
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	J = m.Env.PyList_New(m, ax)
	a = m.M
	if J == ax {
		aK = ax
		aL = ax
		aM = ax
		aN = ax
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nX = m.G28
	if hu == nX {
		goto dm
	}
	nY = m.G29
	if hu != nY {
		goto dn
	}
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	hv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hv {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hv + 1
do:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hw
	dn = hw
dp:
	aI = 0
dq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dn != 0 {
		goto dr
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n1 = m.G28
	hy = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if n0 != n1 {
		goto ds
	}
	if hy <= bq {
		goto k
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	do = *(*int32)(unsafe.Add(a, uint32(n2+bq<<2)))
	hz = *(*int32)(unsafe.Add(a, uint32(do)))
	if hz < 1073741824 {
		dq = do
		hB = hz
		goto a7
	}
	dr = do
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 1
	Q = dr
dt:
	if aI == 0 {
		goto Z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h3 {
		goto Z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h4
	if h4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	ol = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[7])))
	om = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if h6 == 0 {
		goto du
	}
	on = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, Q, h5)
	a = m.M
	cr = on
dv:
	h7 = 0
	if cr != 0 {
		goto dw
	}
	h8 = 0
	aK = Q
	aL = h8
	aM = h8
	aN = h7
c:
	Fn6407(m, aK)
	a = m.M
	dA = ax
	dB = 153
	dC = 0
	dD = aL
	dE = aM
	dF = J
	dG = aN
a9:
	k = dA
	v = t
	w = dB
	l = dC
	n = dD
	o = dE
	p = dF
	q = dG
	x = 0
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	dm = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dm
	bo = 0
	if dm == bo {
		aK = bo
		aL = bo
		aM = bo
		aN = bo
		goto c
	}
	bp = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	if hx == bp {
		aK = bp
		aL = bp
		aM = bp
		aN = bp
		goto c
	}
	dn = hx
	goto dp
dx:
	aK = Q
	aL = ie
	aM = ah
	aN = h7
	goto c
k:
	hE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hE {
		goto ba
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hF
	if hF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ba:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dt
	Fn6407(m, aI)
	a = m.M
	n6 = m.Env.PyObject_RichCompare(m, J, X, int32(2))
	a = m.M
	hG = Fn6468(m, n6)
	a = m.M
	if dt <= hG {
		goto dy
	}
	cn = 0
	dA = dt
	dB = 153
	dC = cn
	dD = cn
	dE = cn
	dF = J
	dG = cn
	goto a9
dr:
	hC = m.T0[dn].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if hC != 0 {
		Q = hC
		goto dt
	}
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto k
	}
	n3 = m.G18
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn6471(m, hD, n4)
	a = m.M
	if n5 != 0 {
		goto dz
	}
	ds = 0
	aK = aI
	aL = ds
	aM = ds
	aN = ds
	goto c
a7:
	*(*int32)(unsafe.Add(a, uint32(dq))) = hB + 1
	dr = dq
	goto a8
ds:
	if hy <= bq {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ay+bq<<2+16)))
	hA = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hA {
		dr = dp
		goto a8
	}
	dq = dp
	hB = hA
	goto a7
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
dy:
	hH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hH {
		goto bb
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hI
	if hI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bb:
	if hG == 0 {
		goto dA
	}
	n7 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[25])))
	hJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hJ {
		br = du
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hJ + 1
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[25])))
	br = n9
bc:
	dw = 0
	hM = m.Env.PySequence_Contains(m, l1, br)
	a = m.M
	if dw <= hM {
		goto dB
	}
	h0 = dw
	h1 = br
	h2 = 0
dC:
	cq = 0
	k = h0
	v = t
	w = 161
	l = h2
	n = cq
	o = cq
	p = cq
	q = cq
	x = h1
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dA:
	oa = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[7])))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hL == 0 {
		goto dD
	}
	oc = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, c, hK)
	a = m.M
	dv = oc
dE:
	if dv != 0 {
		br = dv
		goto bc
	}
	a3 = 0
	dA = a3
	dB = 158
	dC = a3
	dD = a3
	dE = a3
	dF = a3
	dG = a3
	goto a9
dD:
	od = m.Env.PyObject_GetAttr(m, c, hK)
	a = m.M
	dv = od
	goto dE
dB:
	K = br
	hN = hM
dF:
	if hN != 1 {
		goto dG
	}
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[26])))
	co = m.Env.PyNumber_InPlaceAdd(m, K, of)
	a = m.M
	if co != 0 {
		goto dH
	}
	hZ = 162
dI:
	bs = 0
	k = dw
	v = t
	w = hZ
	l = bs
	n = bs
	o = bs
	p = bs
	q = bs
	x = K
	y = X
	z = ad
	A = ae
	B = af
	C = ag
	D = c
	E = e
	F = h
	G = d
	goto a
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hS {
		dx = c
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hS + 1
	og = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dx = og
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	oh = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[27])))
	if aJ == 0 {
		goto dK
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hT {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hT + 1
dL:
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[28])))
	a4 = m.Env.PyObject_VectorcallMethod(m, oj, b+16, int32(-2147483647), aJ)
	a = m.M
	Fn6407(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bd:
	if a4 != 0 {
		goto dM
	}
dK:
	hZ = 163
	goto dI
dN:
	h0 = 0
	h1 = co
	h2 = hQ
	goto dC
dH:
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hO {
		goto be
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hP
	if hP != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	hQ = 0
	hR = m.Env.PySequence_Contains(m, l1, co)
	a = m.M
	if hQ <= hR {
		K = co
		hN = hR
		goto dF
	}
	goto dN
dM:
	hW = 0
	ok = m.Env.PyDict_SetItem(m, e, K, a4)
	a = m.M
	if !(hW <= ok) {
		cp = 0
		k = hW
		v = t
		w = 163
		l = cp
		n = cp
		o = cp
		p = a4
		q = cp
		x = K
		y = X
		z = ad
		A = ae
		B = af
		C = ag
		D = c
		E = e
		F = h
		G = d
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hX {
		bt = K
		bu = X
		goto i
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hY
	if hY != 0 {
		bt = K
		bu = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bt = K
	bu = X
	goto i
du:
	oo = m.Env.PyObject_GetAttr(m, Q, h5)
	a = m.M
	cr = oo
	goto dv
dw:
	op = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[29])))
	oq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if ia == 0 {
		goto dO
	}
	or = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, Q, h9)
	a = m.M
	cs = or
dP:
	if cs != 0 {
		goto dQ
	}
	ib = 0
dR:
	aK = Q
	aL = ib
	aM = 0
	aN = cr
	goto c
dO:
	os = m.Env.PyObject_GetAttr(m, Q, h9)
	a = m.M
	cs = os
	goto dP
dS:
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cr
	ot = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ot <= dy {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = dy + 1
	ou = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(ou+dy<<2))) = ah
	ct = 0
aa:
	ie = 0
	if ct == ie {
		aI = Q
		goto dq
	}
	goto dx
dQ:
	ah = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ah != 0 {
		goto dS
	}
	ib = cs
	goto dR
dT:
	dz = m.Env.PyList_Append(m, J, ah)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ic {
		ct = dz
		goto aa
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = id
	if id != 0 {
		ct = dz
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	ct = dz
	goto aa
ca:
	oy = m.Env.PyObject_GetAttr(m, f, iM)
	a = m.M
	aQ = oy
	goto cb
bf:
	pg = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[30])))
	ph = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if jS == 0 {
		goto dU
	}
	pi = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, r, jR)
	a = m.M
	N = pi
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	jT = 109
	if N == 0 {
		goto au
	}
	pk = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[31])))
	pl = m.G5
	if bC != pl {
		goto dW
	}
	pm = m.G5
	if N != pm {
		goto l
	}
	bE = 1
m:
	jX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jX {
		goto bg
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jY
	if jY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if bE != 0 {
		goto dX
	}
	g = r
dY:
	pF = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[29])))
	pG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if kh == 0 {
		goto dZ
	}
	pH = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, g, kg)
	a = m.M
	eg = pH
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eg
	ki = 111
	if eg == 0 {
		ej = ki
		goto O
	}
	pJ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[23])))
	pK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kk = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if kk == 0 {
		goto d1
	}
	pL = m.T0[kk].(func(*base.Module, int32, int32) int32)(m, g, kj)
	a = m.M
	aU = pL
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	if aU == 0 {
		ej = ki
		goto O
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kl = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kl {
		goto bh
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = km
	if km != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kn {
		goto bi
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ko
	if ko != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	if cD != aU {
		goto d3
	}
	kp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kp + 1
d4:
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kq {
		ca = g
		c = g
		goto L
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kr
	if kr != 0 {
		ca = g
		c = g
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ca = g
	c = g
	goto L
d5:
	jP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jP {
		goto bj
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jQ
	if jQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = d3
	goto bf
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Y = m.Env.PyObject_VectorcallMethod(m, oA, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	iO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bk:
	iQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iQ {
		goto bl
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iR
	if iR != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if Y == ai {
		bJ = dW
		goto d
	}
	oB = m.G22
	if Y == oB {
		goto bm
	}
	oC = m.G21
	if Y == oC {
		goto bm
	}
	oD = m.G5
	if Y != oD {
		goto d6
	}
bm:
	oE = m.G22
	iU = base.B2i32(Y == oE)
d7:
	iV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iV {
		goto bn
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iW
	if iW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if iU != 0 {
		goto d8
	}
	r = f
	goto bf
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	bB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	pd = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[27])))
	if aS == 0 {
		jO = a7
		goto ea
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jH + 1
eb:
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[28])))
	d3 = m.Env.PyObject_VectorcallMethod(m, pf, b+16, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d3
	if bB == 0 {
		goto ab
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jI {
		goto ab
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = jJ
	if jJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jK {
		goto bo
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jL
	if jL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bo:
	jM = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jM {
		goto bp
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jN
	if jN != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bp:
	if d3 != 0 {
		goto d5
	}
	jO = 0
ea:
	d4 = 0
	d5 = jE
	d6 = bz
	d7 = d4
	d8 = d4
	d9 = d4
	ea = jO
	goto aq
bq:
	cC = 0
	d5 = jF
	d6 = jG
	d7 = cC
	d8 = cC
	d9 = cC
	ea = cC
	goto aq
d6:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if iT < iS {
		jF = iS
		jG = dW
		goto bq
	}
	iU = iT
	goto d7
d8:
	oF = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[7])))
	oG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if iY == 0 {
		goto ec
	}
	oH = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, f, iX)
	a = m.M
	aj = oH
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dX = 106
	if aj == 0 {
		bJ = dX
		goto d
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+52))
	i1 = *(*int32)(unsafe.Add(a, uint32(iZ)+56))
	if i1 == 0 {
		goto br
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	if i2 == 0 {
		goto br
	}
	oJ = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, l1, aj)
	a = m.M
	az = oJ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	if az == 0 {
		bJ = dX
		goto d
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < i3 {
		goto bt
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = i4
	if i4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bt:
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[33])))
	oP = m.Env.PyObject_GetOptionalAttr(m, az, oO, b+16)
	a = m.M
	if oP != 0 {
		goto ee
	}
	oQ = m.G22
	i5 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < i5 {
		goto ef
	}
	oR = m.G22
	*(*int32)(unsafe.Add(a, uint32(oR))) = i5 + 1
ef:
	oS = m.G22
	bx = oS
eg:
	i6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i6 {
		goto bu
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i7
	if i7 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < i8 {
		goto bv
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = i9
	if i9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	oT = m.G21
	if bx == oT {
		t = f
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ja {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ja + 1
eh:
	jb = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[2])))
	dZ = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[9])))
	oV = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, oU, dZ, oV)
	a = m.M
	if by == 0 {
		goto ei
	}
	jc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jc {
		L = by
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jc + 1
	L = by
bw:
	oZ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[7])))
	o0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o0)+72))
	if jg == 0 {
		goto ej
	}
	o1 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, f, jf)
	a = m.M
	aA = o1
ek:
	bz = 108
	if aA != 0 {
		goto el
	}
	cB = 0
	bL = cB
	bM = bz
	bN = cB
	bO = cB
	bP = L
	bQ = cB
	bR = ai
	goto g
ec:
	oI = m.Env.PyObject_GetAttr(m, f, iX)
	a = m.M
	aj = oI
	goto ed
br:
	if i0 == 0 {
		goto em
	}
	oK = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	if oK != 0 {
		oL = Fn6474(m, l1, aj)
		a = m.M
		az = oL
		goto bs
	}
em:
	oM = Fn6475(m, l1, aj)
	a = m.M
	az = oM
	goto bs
ee:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	if dY == 0 {
		bJ = dX
		goto d
	}
	bx = dY
	goto eg
ei:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto en
	}
	oW = m.G13
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, jd, oX)
	a = m.M
	if oY == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	je = Fn6422(m, dZ)
	a = m.M
	if je == 0 {
		goto as
	}
	L = je
	goto bw
ej:
	o2 = m.Env.PyObject_GetAttr(m, f, jf)
	a = m.M
	aA = o2
	goto ek
el:
	o3 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[7])))
	o4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if ji == 0 {
		goto eo
	}
	o5 = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, f, jh)
	a = m.M
	ak = o5
ep:
	if ak != 0 {
		goto eq
	}
	d0 = 0
	bL = d0
	bM = bz
	bN = d0
	bO = aA
	bP = L
	bQ = d0
	bR = ai
	goto g
eo:
	o6 = m.Env.PyObject_GetAttr(m, f, jh)
	a = m.M
	ak = o6
	goto ep
eq:
	jj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+52))
	jl = *(*int32)(unsafe.Add(a, uint32(jj)+56))
	if jl == 0 {
		goto bx
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	if jm == 0 {
		goto bx
	}
	o7 = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, l1, ak)
	a = m.M
	aR = o7
by:
	if aR != 0 {
		goto er
	}
	jn = 0
	bL = jn
	bM = bz
	bN = ak
	bO = aA
	bP = L
	bQ = jn
	bR = ai
	goto g
bx:
	if jk == 0 {
		goto es
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	if o8 != 0 {
		o9 = Fn6474(m, l1, ak)
		a = m.M
		aR = o9
		goto by
	}
es:
	pa = Fn6475(m, l1, ak)
	a = m.M
	aR = pa
	goto by
er:
	jo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jo {
		goto bz
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jp
	if jp != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bz:
	pb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pc = m.G27
	if pb == pc {
		goto et
	}
	ju = cW
	bA = L
	jv = -2147483645
	a6 = 0
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	a7 = Fn6419(m, bA, ju, jv)
	a = m.M
	if a6 == 0 {
		goto ac
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jw {
		goto ac
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jx
	if jx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ac:
	jy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jy {
		goto bA
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jz
	if jz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bA:
	jA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jA {
		goto bB
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jB
	if jB != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bB:
	jC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jC {
		goto bC
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = jD
	if jD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bC:
	jE = 0
	if a7 != 0 {
		goto d9
	}
	jF = jE
	jG = bz
	goto bq
et:
	d1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jq {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jq + 1
ev:
	jr = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jr {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jr + 1
ew:
	js = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < js {
		goto bD
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = jt
	if jt != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bD:
	ju = b + 16
	bA = d1
	jv = 4
	a6 = d2
	goto eu
dU:
	pj = m.Env.PyObject_GetAttr(m, r, jR)
	a = m.M
	N = pj
	goto dV
ex:
	pv = m.Env.PyUnicode_Equal(m, N, bC)
	a = m.M
	bE = base.B2i32(pv != 0)
	goto m
l:
	al = m.Env.PyObject_RichCompare(m, N, bC, int32(2))
	a = m.M
	if al == 0 {
		goto au
	}
	pq = m.G22
	if al == pq {
		goto bE
	}
	pr = m.G21
	if al == pr {
		goto bE
	}
	ps = m.G5
	if al != ps {
		goto ey
	}
bE:
	pt = m.G22
	ec = base.B2i32(al == pt)
ez:
	jU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jU {
		goto bF
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jV
	if jV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	jW = 0
	if jW <= ec {
		bE = ec
		goto m
	}
	bD = 0
	el = jW
	em = jT
	en = bD
	eo = bD
	ep = bD
	eq = bD
	er = bD
	goto N
dW:
	eb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pn = m.G25
	if eb == pn {
		goto l
	}
	po = m.G24
	if eb != po {
		goto eA
	}
	if N != bC {
		goto l
	}
	bE = 1
	goto m
eA:
	pp = m.G26
	if eb != pp {
		goto l
	}
	if N != bC {
		goto ex
	}
	bE = 1
	goto m
ey:
	pu = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	ec = pu
	goto ez
dX:
	jZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jZ {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jZ + 1
eB:
	j0 = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[2])))
	ed = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[31])))
	px = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, pw, ed, px)
	a = m.M
	if bF == 0 {
		goto eC
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j1 {
		aT = bF
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j1 + 1
	aT = bF
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	pB = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB != 0 {
		goto eD
	}
	kc = r
	kd = aT
eE:
	ef = 0
	el = ef
	em = 110
	en = ef
	eo = ef
	ep = kc
	eq = kd
	er = ai
	goto N
eC:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto eF
	}
	py = m.G13
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, j2, pz)
	a = m.M
	if pA == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eF:
	j3 = Fn6422(m, ed)
	a = m.M
	if j3 == 0 {
		goto av
	}
	aT = j3
	goto bG
eG:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ke {
		goto bH
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kf
	if kf != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	g = pE
	goto dY
eD:
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j4 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = j4 + 1
eH:
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[28])))
	j5 = m.Env.PyObject_VectorcallMethod(m, pD, b+16, int32(-2147483647), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j6 {
		goto bI
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j7
	if j7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	j8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < j8 {
		goto bJ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = j9
	if j9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bJ:
	ka = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ka {
		goto bK
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kb
	if kb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ee
	if j5 != 0 {
		goto eG
	}
	kc = ee
	kd = ee
	goto eE
dZ:
	pI = m.Env.PyObject_GetAttr(m, g, kg)
	a = m.M
	eg = pI
	goto d0
d1:
	pM = m.Env.PyObject_GetAttr(m, g, kj)
	a = m.M
	aU = pM
	goto d2
d3:
	pN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[7])))
	pO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kt == 0 {
		goto eI
	}
	pP = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, g, ks)
	a = m.M
	cE = pP
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	ku = 114
	if cE == 0 {
		ej = ku
		goto O
	}
	kv = 0
	pR = m.Env.PyDict_SetItem(m, e, cE, g)
	a = m.M
	if kv <= pR {
		goto cg
	}
	eh = 0
	kw = eh
	kx = g
	ky = ku
	kz = eh
	kA = eh
	kB = kv
	goto az
eI:
	pQ = m.Env.PyObject_GetAttr(m, g, ks)
	a = m.M
	cE = pQ
	goto eJ
}
func Fn8307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n0, b, gJ, n1, n2, gK, gL, dv, gM, n3, gN, dw, gO, gP, bF, n4 int32
	var n5, n6, n7, el, gQ, gR, gS, n8, n9, oa, dx, gT, dy, gU, L, ob int32
	var em, bG, en, gV, oc, od, S, gW, gX, gY, gZ, g0, oe, g1, g2, of int32
	var og, oh, aP, eo, ep, I, g, e, g3, oi, eq, oj, bH, g4, g5, ok int32
	var ol, om, g6, aj, on, g7, oo, g8, op, oq, ak, aQ, g9, ha, or, os int32
	var er, es, hb, hc, hd, he, bI, a5, hf, hg, ot, ou, T, hh, hi, hj int32
	var hk, aR, p, hl, ov, ow, hm, hn, ho, bJ, dz, dA, ox, hp, et, dB int32
	var J, eu, dC, ac, aS, oy, oz, hq, oA, ev, hr, ew, hs, ht, ex, ey int32
	var hu, hv, oB, oC, oD, hw, hx, hy, hz, hA, hB, hC, oE, oF, h, U int32
	var hD, f, al, hE, oG, oH, hF, hG, hH, hI, hJ, dD, hK, oI, hL, ez int32
	var dE, N, aT, V, oJ, oK, hM, oL, eA, hN, eB, hO, hP, eC, eD, hQ int32
	var hR, oM, oN, oO, hS, hT, hU, hV, hW, hX, hY, oP, oQ, i, am, hZ int32
	var h0, oR, eE, oS, bK, h1, h2, oT, oU, oV, h3, ad, h4, h5, h6, h7 int32
	var oW, oX, oY, oZ, d, W, h8, h9, ia, o0, eF, o1, bL, ib, ic, o2 int32
	var o3, o4, id, ae, ie, o5, o6, ig, bM, ih, ii, eG, o7, o8, eH, eI int32
	var ij, ik, il, im, bN, in, a6, io, j, ip, iq, ir, is, it, iu, dF int32
	var iv, o9, eJ, pa, bO, iw, ix, pb, pc, pd, iy, X, iz, pe, pf, iA int32
	var a7, iB, iC, a8, eK, pg, iD, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, dG, aU, iE, ps, pt, a9, iF, iG, iH, bP, iI, iJ, iK, iL int32
	var iM, iN, iO, pu, pv, eL, eM, iP, iQ, iR, iS, ba, iT, iU, bQ, l int32
	var iV, iW, iX, iY, iZ, i0, eN, pw, px, an, i1, i2, py, pz, bR, pA int32
	var pB, eO, eP, i3, i4, i5, i6, eQ, bS, i7, i8, c, i9, ja, jb, jc int32
	var eR, pC, pD, Y, eS, pE, jd, pF, pG, pH, pI, pJ, pK, pL, pM, pN int32
	var pO, pP, dH, af, eT, pQ, je, pR, pS, pT, pU, pV, pW, pX, pY, pZ int32
	var p0, p1, dI, aV, ao, p2, p3, jf, p4, p5, jg, jh, ji, jj, jk, bT int32
	var bb, jl, jm, jn, jo, p6, p7, eU, eV, jp, jq, jr, js, bU, eW, jt int32
	var ju, k, jv, jw, jx, jy, eX, p8, p9, ap, jz, jA, qa, qb, bV, bW int32
	var qc, qd, eY, eZ, jB, jC, jD, jE, e0, bX, jF, jG, o, jH, jI, jJ int32
	var jK, e1, qe, jL, qf, jM, qg, qh, Z, jN, qi, qj, dJ, e2, jO, e3 int32
	var jP, jQ, jR, qk, ql, jS, qm, jT, qn, qo, ag, qp, jU, qq, bc, jV int32
	var qr, qs, qt, bd, jW, jX, jY, jZ, qu, qv, j0, j1, j2, j3, j4, j5 int32
	var qw, j6, qx, j7, qy, qz, aW, qA, j8, qB, H, dK, j9, ka, kb, qC int32
	var kc, qD, kd, qE, qF, ke, qG, kf, qH, qI, aX, kg, kh, qJ, ki, kj int32
	var kk, kl, n, qK, qL, aa, e4, qM, km, qN, qO, qP, qQ, qR, qS, qT int32
	var qU, qV, qW, qX, dL, ah, e5, qY, kn, qZ, q0, q1, q2, q3, q4, q5 int32
	var q6, q7, q8, q9, dM, ko, aq, ra, rb, kp, rc, rd, e6, kq, kr, ks int32
	var kt, bY, e7, ku, kv, kw, kx, re, rf, e8, e9, ky, kz, kA, kB, bZ int32
	var kC, fa, kD, O, kE, kF, kG, kH, fb, rg, rh, ab, fc, ri, kI, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, dN, ai, fd, ru, kJ, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, dO, kK, ar, rG, rH, kL int32
	var rI, rJ, fe, kM, kN, kO, kP, b0, kQ, kR, kS, kT, rK, rL, ff, fg int32
	var kU, kV, kW, kX, kY, fh, kZ, b1, P, k0, k1, k2, k3, K, k4, k5 int32
	var k6, rM, fi, k7, rN, fj, k8, rO, fk, k9, rP, fl, la, rQ, lb, rR int32
	var lc, rS, ld, rT, rU, aY, le, lf, rV, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, lp, fm, lq, dP, lr, b2, ls, lt, lu, lv, b3, fn, be, lw int32
	var lx, ly, lz, lA, lB, fo, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL int32
	var aZ, av, lM, aw, lN, lO, lP, rW, fp, rX, b4, lQ, lR, rY, rZ, r0 int32
	var lS, as, r1, lT, r2, lU, r3, r4, at, lV, lW, r5, r6, fq, fr, lX int32
	var lY, lZ, l2, l3, b5, bf, l4, l5, r7, r8, a0, l6, l7, l8, l9, ma int32
	var r9, fs, sa, ft, mb, mc, dQ, fu, md, dR, dS, bg, me, mf, mg, mh int32
	var mi, mj, mk, ml, mm, au, a1, mn, mo, mp, sb, mq, sc, mr, sd, se int32
	var Q, dT, sf, ms, sg, mt, sh, si, mu, sj, sk, sl, sm, fv, mv, bh int32
	var mw, mx, my, a2, mz, mA, sn, fw, so, fx, mB, mC, dU, mD, mE, mF int32
	var mG, mH, mI, mJ, mK, mL, dV, mM, mN, mO, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, mZ, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int32
	var nc, nd, ne, nf, ng, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, nh, b6, b7, ni, bi, bj, bk, bl, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, G, b8, a3, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, nj, nk, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, nl, nm, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, f7, f8, f9, ga, gb, cI, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, nn, no, gq, gr, gs, gt, gu int32
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, np, nq, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, a4, cT, cU int32
	var cV, cW, cX, cY, cZ, nr, ns, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, nt, nu, R, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, nv, nw, nx, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, ny, nz, nA, nB int32
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int32
	var nS, nT, nU, nV, nW, nX, nY, nZ int32
	_, _, _ = n7, oa, oh
	n0 = m.G0
	b = n0 - 64
	m.G0 = b
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n1 = m.G29
	if gJ == n1 {
		goto bM
	}
	n2 = m.G28
	if gJ != n2 {
		goto bN
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gK != 2 {
		bF = gK
		goto U
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < gM {
		gN = gL
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = gM + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gN = n3
bO:
	dw = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gO {
		g = dv
		e = dw
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gO + 1
	g = dv
	e = dw
f:
	g3 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[35])))
	eq = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[36])))
	oj = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oi, eq, oj)
	a = m.M
	if bH == 0 {
		goto bP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < g4 {
		aj = bH
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = g4 + 1
	aj = bH
V:
	on = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[37])))
	oo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if g8 == 0 {
		goto bQ
	}
	op = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, aj, g7)
	a = m.M
	ak = op
bR:
	if ak != 0 {
		goto bS
	}
	aQ = 0
	mD = aQ
	mE = 2437
	mF = aj
	mG = aQ
	mH = aQ
	mI = aQ
	mJ = aQ
	mK = aQ
	mL = aQ
bT:
	dV = 0
	mM = mD
	mN = mE
	mO = mF
	mP = dV
	mQ = mG
	mR = mH
	mS = mI
	mT = dV
	mU = dV
	mV = dV
	mW = mJ
	mX = mK
	mY = mL
bU:
	mZ = 0
	dW = mZ
	dX = mM
	dY = mN
	dZ = mO
	d0 = mP
	d1 = mQ
	d2 = mR
	d3 = mS
	d4 = mZ
	d5 = mT
	d6 = mU
	d7 = mV
	d8 = mW
	d9 = mX
	ea = mY
k:
	m0 = 0
	f7 = dW
	f8 = dX
	f9 = g
	ga = e
	gb = dY
	cI = dZ
	gc = d0
	gd = d1
	ge = d2
	gf = d3
	gg = m0
	gh = d4
	gi = d5
	gj = d6
	gk = d7
	gl = d8
	gm = d9
	gn = ea
	gp = m0
W:
	nn = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nn {
		goto X
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = no
	if no != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
X:
	gq = b
	gr = f7
	gs = f8
	gt = f9
	gu = ga
	gv = gb
	gw = gc
	gx = gd
	gy = ge
	gz = gf
	gA = gg
	gB = gh
	gC = gi
	gD = gj
	gE = gk
	gF = gl
	gG = gm
	gH = gn
	gI = gp
bV:
	if gB == 0 {
		cJ = gq
		cK = gr
		cL = gs
		cM = gt
		cN = gu
		cO = gv
		cP = gw
		cQ = gx
		cR = gy
		cS = gz
		a4 = gA
		cT = gC
		cU = gD
		cV = gE
		cW = gF
		cX = gG
		cY = gH
		cZ = gI
		goto l
	}
	bm = gq
	bn = gr
	bo = gs
	bp = gt
	bq = gu
	br = gv
	bs = gw
	bt = gx
	bu = gy
	bv = gz
	bw = gA
	bx = gB
	by = gC
	bz = gD
	bA = gE
	bB = gF
	bC = gG
	bD = gH
	bE = gI
m:
	np = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < np {
		cJ = bm
		cK = bn
		cL = bo
		cM = bp
		cN = bq
		cO = br
		cP = bs
		cQ = bt
		cR = bu
		cS = bv
		a4 = bw
		cT = by
		cU = bz
		cV = bA
		cW = bB
		cX = bC
		cY = bD
		cZ = bE
		goto l
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = nq
	if nq != 0 {
		cJ = bm
		cK = bn
		cL = bo
		cM = bp
		cN = bq
		cO = br
		cP = bs
		cQ = bt
		cR = bu
		cS = bv
		a4 = bw
		cT = by
		cU = bz
		cV = bA
		cW = bB
		cX = bC
		cY = bD
		cZ = bE
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	cJ = bm
	cK = bn
	cL = bo
	cM = bp
	cN = bq
	cO = br
	cP = bs
	cQ = bt
	cR = bu
	cS = bv
	a4 = bw
	cT = by
	cU = bz
	cV = bA
	cW = bB
	cX = bC
	cY = bD
	cZ = bE
l:
	if a4 == 0 {
		goto n
	}
	nr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < nr {
		goto n
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ns
	if ns != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if cZ == 0 {
		q = cJ
		r = cK
		s = cL
		t = cM
		u = cN
		v = cO
		w = cP
		x = cQ
		y = cR
		z = cS
		A = cT
		B = cU
		C = cV
		D = cW
		E = cX
		F = cY
		goto a
	}
	c0 = cJ
	c1 = cK
	c2 = cL
	c3 = cM
	c4 = cN
	c5 = cO
	c6 = cP
	c7 = cQ
	c8 = cR
	c9 = cS
	da = cT
	db = cU
	dc = cV
	dd = cW
	de = cX
	df = cY
	dg = cZ
Y:
	nt = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nt {
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nu
	if nu != 0 {
		q = c0
		r = c1
		s = c2
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = da
		B = db
		C = dc
		D = dd
		E = de
		F = df
		goto a
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	q = c0
	r = c1
	s = c2
	t = c3
	u = c4
	v = c5
	w = c6
	x = c7
	y = c8
	z = c9
	A = da
	B = db
	C = dc
	D = dd
	E = de
	F = df
a:
	nv = m.G1
	Fn8000(m, nv+56538, v, nv+3548)
	a = m.M
	nw = 0
	nx = q
	dh = r
	di = s
	dj = t
	dk = u
	dl = w
	dm = x
	dn = y
	do = z
	dp = A
	dq = B
	dr = C
	ds = D
	dt = E
	du = F
bW:
	if dj == 0 {
		goto o
	}
	ny = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ny {
		goto o
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nz
	if nz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
o:
	if dk == 0 {
		goto p
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nA {
		goto p
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nB
	if nB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
p:
	if dm == 0 {
		goto q
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nC {
		goto q
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nD
	if nD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
q:
	if dn == 0 {
		goto r
	}
	nE = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nE {
		goto r
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nF
	if nF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
r:
	if do == 0 {
		goto s
	}
	nG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nG {
		goto s
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = nH
	if nH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
s:
	if di == 0 {
		goto t
	}
	nI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nI {
		goto t
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nJ
	if nJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
t:
	if du == 0 {
		goto u
	}
	nK = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nK {
		goto u
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nL
	if nL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
u:
	if dt == 0 {
		goto v
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nM {
		goto v
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nN
	if nN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
v:
	if ds == 0 {
		goto w
	}
	nO = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nO {
		goto w
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = nP
	if nP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
w:
	if dr == 0 {
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < nQ {
		goto x
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = nR
	if nR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
x:
	if dq == 0 {
		goto y
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < nS {
		goto y
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = nT
	if nT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
y:
	if dp == 0 {
		goto z
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < nU {
		goto z
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = nV
	if nV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
z:
	if dl == 0 {
		goto A
	}
	nW = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nW {
		goto A
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nX
	if nX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	if dh == 0 {
		goto B
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nY {
		goto B
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nZ
	if nZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
B:
	m.G0 = nx + 64
	return nw
C:
	R = 0
	q = b
	r = R
	s = R
	t = g
	u = e
	v = 2437
	w = R
	x = R
	y = R
	z = R
	A = R
	B = R
	C = R
	D = R
	E = R
	F = R
	goto a
g:
	cH = 0
	if cu == cH {
		gq = b
		gr = cH
		gs = cq
		gt = cr
		gu = cs
		gv = ct
		gw = cH
		gx = cv
		gy = cw
		gz = cx
		gA = cy
		gB = cz
		gC = cA
		gD = cB
		gE = cC
		gF = cD
		gG = cE
		gH = cF
		gI = cG
		goto bV
	}
	f7 = cH
	f8 = cq
	f9 = cr
	ga = cs
	gb = ct
	cI = cu
	gc = cH
	gd = cv
	ge = cw
	gf = cx
	gg = cy
	gh = cz
	gi = cA
	gj = cB
	gk = cC
	gl = cD
	gm = cE
	gn = cF
	gp = cG
	goto W
b:
	nl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nl {
		cq = ax
		cr = ay
		cs = az
		ct = aA
		cu = aB
		cv = aD
		cw = aE
		cx = aF
		cy = aG
		cz = aH
		cA = aI
		cB = aJ
		cC = aK
		cD = aL
		cE = aM
		cF = aN
		cG = aO
		goto g
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nm
	if nm != 0 {
		cq = ax
		cr = ay
		cs = az
		ct = aA
		cu = aB
		cv = aD
		cw = aE
		cx = aF
		cy = aG
		cz = aH
		cA = aI
		cB = aJ
		cC = aK
		cD = aL
		cE = aM
		cF = aN
		cG = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	cq = ax
	cr = ay
	cs = az
	ct = aA
	cu = aB
	cv = aD
	cw = aE
	cx = aF
	cy = aG
	cz = aH
	cA = aI
	cB = aJ
	cC = aK
	cD = aL
	cE = aM
	cF = aN
	cG = aO
	goto g
Z:
	if fU == 0 {
		cq = fP
		cr = fQ
		cs = fR
		ct = fS
		cu = fT
		cv = fV
		cw = fW
		cx = fX
		cy = fY
		cz = fZ
		cA = f0
		cB = f1
		cC = f2
		cD = f3
		cE = f4
		cF = f5
		cG = f6
		goto g
	}
	ax = fP
	ay = fQ
	az = fR
	aA = fS
	aB = fT
	aC = fU
	aD = fV
	aE = fW
	aF = fX
	aG = fY
	aH = fZ
	aI = f0
	aJ = f1
	aK = f2
	aL = f3
	aM = f4
	aN = f5
	aO = f6
	goto b
d:
	nj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nj {
		goto aa
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nk
	if nk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	fP = b8
	fQ = ca
	fR = cb
	fS = cc
	fT = cd
	fU = ce
	fV = cf
	fW = cg
	fX = ch
	fY = co
	fZ = cp
	f0 = cn
	f1 = cm
	f2 = cl
	f3 = ck
	f4 = cj
	f5 = ci
	f6 = b9
	goto Z
D:
	G = 0
	if eb == G {
		fP = G
		fQ = ec
		fR = ed
		fS = ee
		fT = ef
		fU = eg
		fV = eh
		fW = ei
		fX = G
		fY = ej
		fZ = ek
		f0 = G
		f1 = G
		f2 = G
		f3 = G
		f4 = G
		f5 = G
		f6 = G
		goto Z
	}
	b8 = G
	a3 = eb
	b9 = G
	ca = ec
	cb = ed
	cc = ee
	cd = ef
	ce = eg
	cf = eh
	cg = ei
	ch = G
	ci = G
	cj = G
	ck = G
	cl = G
	cm = G
	cn = G
	co = ej
	cp = ek
	goto d
c:
	Fn7968(m, bj)
	a = m.M
	eb = bi
	ec = g
	ed = e
	ee = 2439
	ef = bk
	eg = p
	eh = T
	ei = 0
	ej = aR
	ek = bl
	goto D
ab:
	bi = 0
	bj = a1
	bk = ni
	bl = J
	goto c
e:
	bi = b6
	bj = a1
	bk = b7
	bl = J
	goto c
E:
	nh = 0
	b8 = fy
	a3 = fz
	b9 = nh
	ca = fA
	cb = fB
	cc = fC
	cd = fD
	ce = fE
	cf = fF
	cg = fG
	ch = fH
	ci = fI
	cj = fJ
	ck = fK
	cl = fL
	cm = fM
	cn = fN
	co = nh
	cp = fO
	goto d
ac:
	fy = m1
	fz = m2
	fA = m3
	fB = m4
	fC = m5
	fD = m6
	fE = m7
	fF = m8
	fG = m9
	fH = na
	fI = nb
	fJ = nc
	fK = nd
	fL = ne
	fM = nf
	fN = ng
	fO = 0
	goto E
F:
	I = 0
	q = b
	r = eo
	s = I
	t = I
	u = I
	v = ep
	w = I
	x = I
	y = I
	z = I
	A = I
	B = I
	C = I
	D = I
	E = I
	F = I
	goto a
bX:
	ob = *(*int32)(unsafe.Add(a, uint32(L)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	bG = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bG != 0 {
		goto bY
	}
	gY = 0
bZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gZ {
		goto ad
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g0
	if g0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	oe = Fn8160(m)
	a = m.M
	if oe != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	g1 = m.G1
	if bG != 0 {
		goto b1
	}
	g2 = 27185
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g1 + g2
	of = m.G17
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = m.Env.PyErr_Format(m, og, g1+52540, b+32)
	a = m.M
b0:
	aP = 0
	eb = bG
	ec = aP
	ed = aP
	ee = 2436
	ef = aP
	eg = aP
	eh = aP
	ei = aP
	ej = 0
	ek = aP
	goto D
ae:
	eo = 0
	ep = 2436
	goto F
bN:
	L = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if L != 0 {
		goto bX
	}
	goto ae
b3:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gT {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gT + 1
b4:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < gU {
		g = dx
		e = dy
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = gU + 1
	g = dx
	e = dy
	goto f
U:
	if bF < 3 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n4 = m.G1
	n5 = m.G17
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, n4+122329, b)
	a = m.M
	goto ae
bM:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gP == 2 {
		goto b3
	}
	bF = gP
	goto U
b5:
	el = 0
	gQ = 2436
	if bF < el {
		eo = el
		ep = gQ
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	gR = m.G1
	if bF == 1 {
		goto b6
	}
	gS = 27185
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gR + gS
	n8 = m.G17
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, gR+52540, b+16)
	a = m.M
	eo = el
	ep = gQ
	goto F
b6:
	gS = 122704
	goto b7
bY:
	en = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if en == 0 {
		gY = 1
		goto bZ
	}
	gV = 0
	oc = m.T0[em].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	od = Fn8164(m, oc, 2)
	a = m.M
	if !(gV <= od) {
		S = 0
		m1 = S
		m2 = bG
		m3 = gV
		m4 = S
		m5 = 2436
		m6 = L
		m7 = en
		m8 = S
		m9 = S
		na = S
		nb = S
		nc = S
		nd = S
		ne = S
		nf = S
		ng = S
		goto ac
	}
	gW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gW {
		goto af
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gX
	if gX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	g = bG
	e = en
	goto f
b1:
	g2 = 122704
	goto b2
bP:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto b8
	}
	ok = m.G13
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, g5, ol)
	a = m.M
	if om == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	g6 = Fn8003(m, eq)
	a = m.M
	if g6 == 0 {
		goto C
	}
	aj = g6
	goto V
bQ:
	oq = m.Env.PyObject_GetAttr(m, aj, g7)
	a = m.M
	ak = oq
	goto bR
bS:
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g9 {
		goto ag
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ha
	if ha != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	or = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	os = m.G27
	if or == os {
		goto b9
	}
	bI = ak
	a5 = 0
	hf = b + 52
	hg = -2147483646
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ou
	T = Fn7993(m, bI, hf, hg)
	a = m.M
	if a5 == 0 {
		goto G
	}
	hh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hh {
		goto G
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hi
	if hi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
G:
	hj = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hj {
		goto ah
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hk
	if hk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ah:
	if T == 0 {
		goto C
	}
	aR = 0
	p = m.Env.PyList_New(m, aR)
	a = m.M
	if p == aR {
		bi = aR
		bj = aR
		bk = aR
		bl = aR
		goto c
	}
	hl = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ov = m.G28
	if hl == ov {
		goto cb
	}
	ow = m.G29
	if hl != ow {
		goto cc
	}
cb:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		et = hm
		dB = hm
		J = T
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = hn + 1
	ho = 0
	et = ho
	dB = ho
	J = T
ai:
	eu = b + 52
	dC = b + 44
	ac = 0
	aS = et
cd:
	if dB != 0 {
		goto ce
	}
	oy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oz = m.G28
	hq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if oy != oz {
		goto cf
	}
	if hq <= aS {
		goto h
	}
	oA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(oA+aS<<2)))
	hr = *(*int32)(unsafe.Add(a, uint32(ev)))
	if hr < 1073741824 {
		ht = hr
		ex = ev
		goto aj
	}
	ey = ev
ak:
	a1 = ey
	mn = aS + 1
cg:
	if ac == 0 {
		goto H
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mo {
		goto H
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mp
	if mp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	sb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[39])))
	sc = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(sc)+72))
	if mr == 0 {
		goto ch
	}
	sd = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, a1, mq)
	a = m.M
	Q = sd
ci:
	dT = 0
	if Q != 0 {
		goto cj
	}
	ni = dT
	goto ab
b9:
	er = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < hb {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = hb + 1
ck:
	hc = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < hc {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hc + 1
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto al
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = he
	if he != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	bI = er
	a5 = es
	hf = b + 48
	hg = 3
	goto ca
cc:
	bJ = 0
	dz = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if dz == bJ {
		bi = bJ
		bj = bJ
		bk = bJ
		bl = bJ
		goto c
	}
	dA = 0
	ox = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ox)+112))
	if hp == dA {
		bi = dA
		bj = dA
		bk = dA
		bl = dz
		goto c
	}
	et = -1
	dB = hp
	J = dz
	goto ai
cm:
	b6 = a2
	b7 = 0
	goto e
h:
	hx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hx {
		goto am
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hy
	if hy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if ac == 0 {
		goto I
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hz {
		goto I
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hA
	if hA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	hB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hB {
		goto an
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hC
	if hC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[40])))
	h = m.Env.PyUnicode_Join(m, oF, p)
	a = m.M
	if h != 0 {
		goto cn
	}
	U = 0
	q = b
	r = U
	s = U
	t = g
	u = e
	v = 2440
	w = U
	x = p
	y = U
	z = U
	A = U
	B = U
	C = U
	D = U
	E = U
	F = U
	goto a
ce:
	hu = m.T0[dB].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if hu != 0 {
		a1 = hu
		mn = aS
		goto cg
	}
	hv = m.Env.PyErr_Occurred(m)
	a = m.M
	if hv == 0 {
		goto h
	}
	oB = m.G18
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	oD = Fn8024(m, hv, oC)
	a = m.M
	if oD != 0 {
		goto co
	}
	hw = 0
	bi = hw
	bj = ac
	bk = hw
	bl = J
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(ex))) = ht + 1
	ey = ex
	goto ak
cf:
	if hq <= aS {
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(J+16+aS<<2)))
	hs = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hs {
		ey = ew
		goto ak
	}
	ht = hs
	ex = ew
	goto aj
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
cn:
	hD = 0
	f = m.Env.PyList_New(m, hD)
	a = m.M
	if f == 0 {
		al = 0
		q = b
		r = hD
		s = al
		t = g
		u = e
		v = 2442
		w = al
		x = p
		y = h
		z = al
		A = al
		B = al
		C = al
		D = al
		E = al
		F = al
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oG = m.G28
	if hE == oG {
		goto cp
	}
	oH = m.G29
	if hE != oH {
		goto cq
	}
cp:
	hF = 0
	hG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hG {
		ez = hF
		dE = hF
		N = p
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hG + 1
	hH = 0
	ez = hH
	dE = hH
	N = p
ao:
	aT = ez
	V = 0
cr:
	if dE != 0 {
		goto cs
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oK = m.G28
	hM = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if oJ != oK {
		goto ct
	}
	if hM <= aT {
		goto i
	}
	oL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(oL+aT<<2)))
	hN = *(*int32)(unsafe.Add(a, uint32(eA)))
	if hN < 1073741824 {
		hP = hN
		eC = eA
		goto ap
	}
	eD = eA
aq:
	lM = aT + 1
	aw = eD
cu:
	if V == 0 {
		goto J
	}
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lN {
		goto J
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lO
	if lO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
J:
	lP = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[35])))
	fp = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[36])))
	rX = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, rW, fp, rX)
	a = m.M
	if b4 == 0 {
		goto cv
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < lQ {
		as = b4
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = lQ + 1
	as = b4
ar:
	r1 = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[41])))
	r2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(r2)+72))
	if lU == 0 {
		goto cw
	}
	r3 = m.T0[lU].(func(*base.Module, int32, int32) int32)(m, as, lT)
	a = m.M
	at = r3
cx:
	if at != 0 {
		goto cy
	}
	dR = 0
	dS = as
	bg = aw
K:
	me = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < me {
		goto as
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mf
	if mf != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
as:
	eb = dR
	ec = g
	ed = e
	ee = 2442
	ef = 0
	eg = f
	eh = p
	ei = h
	ej = dS
	ek = N
	goto D
at:
	au = 0
	ax = au
	ay = g
	az = e
	aA = mj
	aB = au
	aC = f
	aD = p
	aE = h
	aF = au
	aG = mk
	aH = ml
	aI = au
	aJ = au
	aK = au
	aL = au
	aM = au
	aN = au
	aO = mm
	goto b
au:
	mj = mg
	mk = 0
	ml = mh
	mm = mi
	goto at
cq:
	hI = 0
	hJ = 2442
	dD = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if dD == 0 {
		hK = 0
		mj = hJ
		mk = hK
		ml = hK
		mm = hI
		goto at
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	if hL == 0 {
		mg = hJ
		mh = dD
		mi = hI
		goto au
	}
	ez = -1
	dE = hL
	N = dD
	goto ao
L:
	md = 0
	dR = md
	dS = md
	bg = fu
	goto K
cz:
	h0 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[35])))
	eE = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[42])))
	oS = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oR, eE, oS)
	a = m.M
	if bK == 0 {
		goto cA
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < h1 {
		ad = bK
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = h1 + 1
	ad = bK
av:
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+52))
	h6 = *(*int32)(unsafe.Add(a, uint32(h4)+56))
	if h6 == 0 {
		goto aw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	if h7 == 0 {
		goto aw
	}
	oW = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ad, e)
	a = m.M
	d = oW
ax:
	if d != 0 {
		goto cB
	}
	W = 0
	ax = W
	ay = g
	az = e
	aA = 2445
	aB = W
	aC = ad
	aD = f
	aE = h
	aF = i
	aG = W
	aH = W
	aI = W
	aJ = W
	aK = W
	aL = W
	aM = W
	aN = W
	aO = W
	goto b
cC:
	hZ = 0
	if V == hZ {
		goto cD
	}
	fu = V
	goto L
i:
	hS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	if V == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	hW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	hY = 0
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[40])))
	i = m.Env.PyUnicode_Join(m, oQ, f)
	a = m.M
	if i != 0 {
		goto cz
	}
	am = 0
	q = b
	r = hY
	s = am
	t = g
	u = e
	v = 2443
	w = am
	x = f
	y = h
	z = am
	A = am
	B = am
	C = am
	D = am
	E = am
	F = am
	goto a
cs:
	hQ = m.T0[dE].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if hQ != 0 {
		lM = aT
		aw = hQ
		goto cu
	}
	hR = m.Env.PyErr_Occurred(m)
	a = m.M
	if hR == 0 {
		goto i
	}
	oM = m.G18
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	oO = Fn8024(m, hR, oN)
	a = m.M
	if oO == 0 {
		goto cC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ap:
	*(*int32)(unsafe.Add(a, uint32(eC))) = hP + 1
	eD = eC
	goto aq
ct:
	if hM <= aT {
		goto i
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N+16+aT<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < hO {
		eD = eB
		goto aq
	}
	hP = hO
	eC = eB
	goto ap
cD:
	mg = 2442
	mh = N
	mi = hZ
	goto au
aA:
	av = 0
	q = b
	r = hY
	s = av
	t = g
	u = e
	v = 2445
	w = av
	x = f
	y = h
	z = i
	A = av
	B = av
	C = av
	D = av
	E = av
	F = av
	goto a
cA:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 == 0 {
		goto cE
	}
	oT = m.G13
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_GivenExceptionMatches(m, h2, oU)
	a = m.M
	if oV == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	h3 = Fn8003(m, eE)
	a = m.M
	if h3 == 0 {
		goto aA
	}
	ad = h3
	goto av
aw:
	if h5 == 0 {
		goto cF
	}
	oX = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	if oX != 0 {
		oY = Fn8004(m, ad, e)
		a = m.M
		d = oY
		goto ax
	}
cF:
	oZ = Fn8005(m, ad, e)
	a = m.M
	d = oZ
	goto ax
cB:
	h8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < h8 {
		goto aB
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = h9
	if h9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	ia = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[35])))
	eF = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[43])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eF, o1)
	a = m.M
	if bL == 0 {
		goto cG
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ib {
		ae = bL
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ib + 1
	ae = bL
aC:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ie {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ie + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ig = 0
	bM = m.Env.PyObject_VectorcallMethod(m, o6, b+48, int32(-2147483646), ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ih {
		goto aD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ii
	if ii != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aD:
	if bM != 0 {
		goto cI
	}
	eG = 0
	lw = ae
	lx = 2450
	ly = ig
	lz = eG
	lA = eG
	lB = eG
cJ:
	fo = 0
	lC = lw
	lD = lx
	lE = fo
	lF = ly
	lG = lz
	lH = lA
	lI = lB
	lJ = fo
	lK = fo
cK:
	m1 = d
	m2 = lC
	m3 = g
	m4 = e
	m5 = lD
	m6 = 0
	m7 = lE
	m8 = f
	m9 = h
	na = i
	nb = lF
	nc = lG
	nd = lH
	ne = lI
	nf = lJ
	ng = lK
	goto ac
aE:
	aZ = 0
	q = b
	r = lL
	s = d
	t = g
	u = e
	v = 2450
	w = aZ
	x = f
	y = h
	z = i
	A = aZ
	B = aZ
	C = aZ
	D = aZ
	E = aZ
	F = aZ
	goto a
aF:
	lL = 0
	goto aE
cG:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto cL
	}
	o2 = m.G13
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, ic, o3)
	a = m.M
	if o4 == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	id = Fn8003(m, eF)
	a = m.M
	if id == 0 {
		goto aF
	}
	ae = id
	goto aC
cI:
	o7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	o8 = m.G27
	if o7 == o8 {
		goto cM
	}
	bN = ae
	in = -2147483647
	a6 = 0
	io = eu
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	j = Fn7993(m, bN, io, in)
	a = m.M
	if a6 == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ip {
		goto N
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iq
	if iq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
N:
	ir = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ir {
		goto aG
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = is
	if is != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aG:
	it = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < it {
		goto aH
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iu
	if iu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aH:
	dF = 0
	if j == dF {
		lL = dF
		goto aE
	}
	iv = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[35])))
	eJ = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[43])))
	pa = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, o9, eJ, pa)
	a = m.M
	if bO == 0 {
		goto cO
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iw {
		X = bO
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = iw + 1
	X = bO
aI:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iz {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iz + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	iA = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, pf, b+48, int32(-2147483646), iA)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iB {
		goto aJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iC
	if iC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aJ:
	if a7 != 0 {
		goto cQ
	}
	a8 = 0
	c0 = b
	c1 = iA
	c2 = d
	c3 = g
	c4 = e
	c5 = 2451
	c6 = a8
	c7 = f
	c8 = h
	c9 = i
	da = a8
	db = a8
	dc = a8
	dd = a8
	de = a8
	df = j
	dg = X
	goto Y
cM:
	eH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < ij {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = ij + 1
cR:
	ik = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ik {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ik + 1
cS:
	il = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aK:
	bN = eH
	in = 2
	a6 = eI
	io = b + 48
	goto cN
O:
	be = 0
	q = b
	r = fn
	s = d
	t = g
	u = e
	v = 2451
	w = be
	x = f
	y = h
	z = i
	A = be
	B = be
	C = be
	D = be
	E = be
	F = j
	goto a
cO:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto cT
	}
	pb = m.G13
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, ix, pc)
	a = m.M
	if pd == 0 {
		fn = dF
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	iy = Fn8003(m, eJ)
	a = m.M
	if iy == 0 {
		fn = dF
		goto O
	}
	X = iy
	goto aI
cQ:
	eK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pg = m.G26
	if eK != pg {
		goto cU
	}
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iD {
		aU = d
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iD + 1
	aU = d
aL:
	iE = 2451
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[45])))
	a9 = m.Env.PyUnicode_Concat(m, pt, aU)
	a = m.M
	if a9 != 0 {
		goto cV
	}
	iF = 0
	ls = iE
	lt = aU
	lu = iF
	lv = iF
cW:
	b3 = 0
	ax = d
	ay = g
	az = e
	aA = ls
	aB = lt
	aC = a7
	aD = f
	aE = h
	aF = i
	aG = lu
	aH = lv
	aI = b3
	aJ = b3
	aK = b3
	aL = b3
	aM = b3
	aN = j
	aO = X
	goto b
cX:
	iL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iL {
		goto aM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iM
	if iM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iN {
		goto aN
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iO
	if iO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aN:
	pu = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pv = m.G27
	if pu == pv {
		goto cY
	}
	ba = 0
	iT = -2147483647
	iU = eu
	bQ = X
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	l = Fn7993(m, bQ, iU, iT)
	a = m.M
	if ba == 0 {
		goto P
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iV {
		goto P
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iW
	if iW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
P:
	iX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iX {
		goto aO
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iY
	if iY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aO:
	iZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iZ {
		goto aP
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = i0
	if i0 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	eN = 0
	if l == eN {
		fn = eN
		goto O
	}
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[43])))
	an = Fn7987(m, px)
	a = m.M
	if an == 0 {
		lr = eN
		goto aQ
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i1 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i1 + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	i2 = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[44])))
	bR = m.Env.PyObject_VectorcallMethod(m, pz, b+48, int32(-2147483646), i2)
	a = m.M
	Fn7968(m, l0)
	a = m.M
	if bR != 0 {
		goto c1
	}
	mD = d
	mE = 2452
	mF = an
	mG = f
	mH = h
	mI = i
	mJ = i2
	mK = l
	mL = j
	goto bT
aR:
	iK = 0
	ls = iI
	lt = iK
	lu = iJ
	lv = iK
	goto cW
cU:
	ph = m.G24
	if eK != ph {
		goto c2
	}
	pi = m.G24
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+44))
	pk = m.T0[pj].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dG = pk
aS:
	if dG != 0 {
		aU = dG
		goto aL
	}
	iI = 2451
	iJ = 0
	goto aR
c2:
	pl = m.G25
	if eK == pl {
		pm = m.G25
		pn = *(*int32)(unsafe.Add(a, uint32(pm)+44))
		po = m.T0[pn].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dG = po
		goto aS
	}
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[46])))
	pr = m.Env.PyObject_Format(m, d, pq)
	a = m.M
	dG = pr
	goto aS
cV:
	iG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iG {
		goto aT
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iH
	if iH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aT:
	bP = m.Env.PyNumber_Add(m, a7, a9)
	a = m.M
	if bP != 0 {
		goto cX
	}
	iI = iE
	iJ = a9
	goto aR
cY:
	eL = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iP {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = iP + 1
c3:
	iQ = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < iQ {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = iQ + 1
c4:
	iR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iR {
		goto aU
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iS
	if iS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aU:
	ba = eM
	iT = 2
	iU = b + 48
	bQ = eL
	goto cZ
aQ:
	b2 = 0
	q = b
	r = lr
	s = d
	t = g
	u = e
	v = 2452
	w = b2
	x = f
	y = h
	z = i
	A = b2
	B = b2
	C = b2
	D = b2
	E = l
	F = j
	goto a
c1:
	pA = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pB = m.G27
	if pA == pB {
		goto c5
	}
	eQ = 0
	bS = an
	i7 = -2147483647
	i8 = eu
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	c = Fn7993(m, bS, i8, i7)
	a = m.M
	Fn7968(m, eQ)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < i9 {
		goto aV
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ja
	if ja != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aV:
	jb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jb {
		goto aW
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jc
	if jc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aW:
	eR = 0
	if c == eR {
		lr = eR
		goto aQ
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[43])))
	Y = Fn7987(m, pD)
	a = m.M
	if Y == 0 {
		lq = eR
		goto aX
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pE = m.G26
	if eS != pE {
		goto c7
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		af = c
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
	af = c
aY:
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pQ = m.G26
	if eT != pQ {
		goto c8
	}
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < je {
		ao = d
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = je + 1
	ao = d
aZ:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	jf = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	p4 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	p5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	jh = 25
	ji = 31
	jj = 2
	jk = 7
	bT = Fn8172(m, b+48, 3, p4+p5+1, jg<<(uint(jh)%32)>>(uint(ji)%32)+int32(uint32(jg)>>(uint(jj)%32))&jk|(jf<<(uint(jh)%32)>>(uint(ji)%32)+int32(uint32(jf)>>(uint(jj)%32))&jk))
	a = m.M
	if bT != 0 {
		goto c9
	}
	bb = 0
	b8 = d
	a3 = Y
	b9 = af
	ca = g
	cb = e
	cc = 2453
	cd = bb
	ce = bb
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = bb
	cm = bb
	cn = bb
	co = ao
	cp = bb
	goto d
c5:
	eO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(an)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < i3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = i3 + 1
da:
	i4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < i4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = i4 + 1
db:
	i5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i5 {
		goto a0
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i6
	if i6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a0:
	eQ = eP
	bS = eO
	i7 = 2
	i8 = b + 48
	goto c6
aX:
	dP = 0
	q = b
	r = lq
	s = d
	t = g
	u = e
	v = 2453
	w = dP
	x = f
	y = h
	z = i
	A = dP
	B = dP
	C = dP
	D = c
	E = l
	F = j
	goto a
c7:
	pF = m.G24
	if eS != pF {
		goto dc
	}
	pG = m.G24
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+44))
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dH = pI
a1:
	if dH != 0 {
		af = dH
		goto aY
	}
	lw = Y
	lx = 2453
	ly = j
	lz = l
	lA = c
	lB = 0
	goto cJ
dc:
	pJ = m.G25
	if eS == pJ {
		pK = m.G25
		pL = *(*int32)(unsafe.Add(a, uint32(pK)+44))
		pM = m.T0[pL].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dH = pM
		goto a1
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[46])))
	pP = m.Env.PyObject_Format(m, c, pO)
	a = m.M
	dH = pP
	goto a1
c8:
	pR = m.G24
	if eT != pR {
		goto dd
	}
	pS = m.G24
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+44))
	pU = m.T0[pT].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dI = pU
a2:
	if dI != 0 {
		ao = dI
		goto aZ
	}
	aV = 0
	b8 = d
	a3 = Y
	b9 = af
	ca = g
	cb = e
	cc = 2453
	cd = aV
	ce = aV
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = aV
	cm = aV
	cn = aV
	co = aV
	cp = aV
	goto d
dd:
	pV = m.G25
	if eT == pV {
		pW = m.G25
		pX = *(*int32)(unsafe.Add(a, uint32(pW)+44))
		pY = m.T0[pX].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		dI = pY
		goto a2
	}
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[46])))
	p1 = m.Env.PyObject_Format(m, d, p0)
	a = m.M
	dI = p1
	goto a2
c9:
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto a3
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	jn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jn {
		goto a4
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jo
	if jo != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	p6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p7 = m.G27
	if p6 == p7 {
		goto de
	}
	bU = Y
	eW = 0
	jt = -2147483647
	ju = dC
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	k = Fn7993(m, bU, ju, jt)
	a = m.M
	Fn7968(m, eW)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jv {
		goto a5
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jw
	if jw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
a5:
	jx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < jx {
		goto a6
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = jy
	if jy != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a6:
	eX = 0
	if k == eX {
		lq = eX
		goto aX
	}
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[43])))
	ap = Fn7987(m, p9)
	a = m.M
	if ap == 0 {
		lp = eX
		goto a7
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jz {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jz + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	jA = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[44])))
	bV = m.Env.PyObject_VectorcallMethod(m, qb, b+40, int32(-2147483646), jA)
	a = m.M
	Fn7968(m, l0)
	a = m.M
	if bV != 0 {
		goto dh
	}
	bW = 0
	ax = d
	ay = g
	az = e
	aA = 2454
	aB = bW
	aC = ap
	aD = f
	aE = h
	aF = i
	aG = bW
	aH = bW
	aI = bW
	aJ = bW
	aK = k
	aL = c
	aM = l
	aN = j
	aO = jA
	goto b
de:
	eU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < jp {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = jp + 1
di:
	jq = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jq {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jq + 1
dj:
	jr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jr {
		goto a8
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = js
	if js != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a8:
	bU = eU
	eW = eV
	jt = 2
	ju = b + 40
	goto df
a7:
	fm = 0
	q = b
	r = lp
	s = d
	t = g
	u = e
	v = 2454
	w = fm
	x = f
	y = h
	z = i
	A = fm
	B = fm
	C = k
	D = c
	E = l
	F = j
	goto a
dh:
	qc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qd = m.G27
	if qc == qd {
		goto dk
	}
	e0 = 0
	bX = ap
	jF = -2147483647
	jG = dC
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	o = Fn7993(m, bX, jG, jF)
	a = m.M
	Fn7968(m, e0)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jH {
		goto a9
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = jI
	if jI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a9:
	jJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jJ {
		goto ba
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jK
	if jK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ba:
	e1 = 0
	if o == e1 {
		lp = e1
		goto a7
	}
	qe = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[47])))
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if jM == 0 {
		goto dm
	}
	qg = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l0, jL)
	a = m.M
	Z = qg
dn:
	if Z == 0 {
		ln = e1
		goto bb
	}
	jN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jN {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jN + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	dJ = 0
	e2 = m.Env.PyObject_VectorcallMethod(m, qj, b+40, int32(-2147483646), dJ)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jO {
		goto Q
	}
	e3 = jO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e3
	if e3 != 0 {
		jQ = e3
		goto dp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jP {
		goto Q
	}
	jQ = jP
dp:
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jR
	if jR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	if e2 == 0 {
		ln = dJ
		goto bb
	}
	qk = m.G5
	if e2 != qk {
		n = e2
		goto j
	}
	ql = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[49])))
	qm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if jT == 0 {
		goto dq
	}
	qn = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l0, jS)
	a = m.M
	ag = qn
dr:
	qp = m.G5
	if ag != 0 {
		goto ds
	}
	q = b
	r = dJ
	s = d
	t = g
	u = e
	v = 2457
	w = 0
	x = f
	y = h
	z = i
	A = qp
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dk:
	eY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jB {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jB + 1
dt:
	jC = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < jC {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = jC + 1
du:
	jD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jD {
		goto bc
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jE
	if jE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bc:
	e0 = eZ
	bX = eY
	jF = 2
	jG = b + 40
	goto dl
dm:
	qh = m.Env.PyObject_GetAttr(m, l0, jL)
	a = m.M
	Z = qh
	goto dn
bb:
	lo = 0
	q = b
	r = ln
	s = d
	t = g
	u = e
	v = 2455
	w = lo
	x = f
	y = h
	z = i
	A = lo
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
j:
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[43])))
	aa = Fn7987(m, qL)
	a = m.M
	if aa == 0 {
		lm = dJ
		goto bd
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qM = m.G26
	if e4 != qM {
		goto dv
	}
	km = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < km {
		ah = c
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = km + 1
	ah = c
be:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qY = m.G26
	if e5 != qY {
		goto dw
	}
	kn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kn {
		aq = n
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = kn + 1
	aq = n
bf:
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	kp = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	rc = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	rd = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	e6 = 2
	kq = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	kr = 25
	ks = 31
	kt = 7
	bY = Fn8172(m, b+48, 3, rc+rd+e6, kq<<(uint(kr)%32)>>(uint(ks)%32)+int32(uint32(kq)>>(uint(e6)%32))&kt|(kp<<(uint(kr)%32)>>(uint(ks)%32)+int32(uint32(kp)>>(uint(e6)%32))&kt))
	a = m.M
	if bY != 0 {
		goto dx
	}
	e7 = 0
	b8 = d
	a3 = aa
	b9 = e7
	ca = g
	cb = e
	cc = 2460
	cd = e7
	ce = ah
	cf = f
	cg = h
	ch = i
	ci = j
	cj = l
	ck = c
	cl = k
	cm = o
	cn = n
	co = aq
	cp = e7
	goto d
dq:
	qo = m.Env.PyObject_GetAttr(m, l0, jS)
	a = m.M
	ag = qo
	goto dr
ds:
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jU + 1
dy:
	qq = m.G5
	bc = Fn7988(m, ag, c)
	a = m.M
	if bc == 0 {
		jV = 0
		dW = jV
		dX = d
		dY = 2457
		dZ = c
		d0 = jV
		d1 = f
		d2 = h
		d3 = i
		d4 = ag
		d5 = qq
		d6 = o
		d7 = k
		d8 = c
		d9 = l
		ea = j
		goto k
	}
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[51])))
	qt = m.G5
	bd = Fn8237(m, bc, qs, 1)
	a = m.M
	if bd == 0 {
		jW = 0
		ax = d
		ay = g
		az = e
		aA = 2457
		aB = c
		aC = bc
		aD = f
		aE = h
		aF = i
		aG = jW
		aH = ag
		aI = qt
		aJ = o
		aK = k
		aL = c
		aM = l
		aN = j
		aO = jW
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jX {
		goto bg
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = jY
	if jY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bg:
	jZ = 0
	qu = m.Env.PyObject_SetItem(m, ag, c, bd)
	a = m.M
	qv = m.G5
	if !(jZ <= qu) {
		fy = d
		fz = bd
		fA = g
		fB = e
		fC = 2457
		fD = c
		fE = jZ
		fF = f
		fG = h
		fH = i
		fI = j
		fJ = l
		fK = c
		fL = k
		fM = o
		fN = qv
		fO = ag
		goto E
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j0 {
		goto bh
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j1
	if j1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bh:
	j2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j2 {
		goto bi
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j3
	if j3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < j4 {
		goto bj
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = j5
	if j5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	qw = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[49])))
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if j7 == 0 {
		goto dz
	}
	qy = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, l0, j6)
	a = m.M
	aW = qy
dA:
	qA = m.G5
	if aW != 0 {
		goto dB
	}
	j8 = 0
	q = b
	r = j8
	s = d
	t = g
	u = e
	v = 2458
	w = j8
	x = f
	y = h
	z = i
	A = qA
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dz:
	qz = m.Env.PyObject_GetAttr(m, l0, j6)
	a = m.M
	aW = qz
	goto dA
dB:
	qB = m.G5
	H = Fn7988(m, aW, c)
	a = m.M
	if H == 0 {
		dK = 0
		bm = b
		bn = dK
		bo = d
		bp = g
		bq = e
		br = 2458
		bs = dK
		bt = f
		bu = h
		bv = i
		bw = dK
		bx = aW
		by = qB
		bz = o
		bA = k
		bB = c
		bC = l
		bD = j
		bE = dK
		goto m
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < j9 {
		goto bk
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ka
	if ka != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bk:
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = kb + 1
dC:
	qC = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < kc {
		goto bl
	}
	qD = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = kd
	if kd != 0 {
		goto bl
	}
	qE = m.G5
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
bl:
	qF = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[47])))
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(qG)+72))
	if kf == 0 {
		goto dD
	}
	qH = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l0, ke)
	a = m.M
	aX = qH
dE:
	kg = 2458
	kh = 0
	if aX != 0 {
		goto dF
	}
	mM = d
	mN = kg
	mO = H
	mP = kh
	mQ = f
	mR = h
	mS = i
	mT = H
	mU = o
	mV = k
	mW = c
	mX = l
	mY = j
	goto bU
dD:
	qI = m.Env.PyObject_GetAttr(m, l0, ke)
	a = m.M
	aX = qI
	goto dE
dF:
	qJ = m.Env.PyObject_SetItem(m, aX, o, H)
	a = m.M
	if !(0 <= qJ) {
		dW = 0
		dX = d
		dY = kg
		dZ = H
		d0 = kh
		d1 = f
		d2 = h
		d3 = i
		d4 = aX
		d5 = H
		d6 = o
		d7 = k
		d8 = c
		d9 = l
		ea = j
		goto k
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ki {
		goto bm
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kj
	if kj != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bm:
	kk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kk {
		n = H
		goto j
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kl
	if kl != 0 {
		n = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	n = H
	goto j
bd:
	q = b
	r = lm
	s = d
	t = g
	u = e
	v = 2460
	w = 0
	x = f
	y = h
	z = i
	A = n
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dv:
	qN = m.G24
	if e4 != qN {
		goto dG
	}
	qO = m.G24
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+44))
	qQ = m.T0[qP].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	dL = qQ
bn:
	if dL != 0 {
		ah = dL
		goto be
	}
	lC = aa
	lD = 2460
	lE = 0
	lF = j
	lG = l
	lH = c
	lI = k
	lJ = o
	lK = n
	goto cK
dG:
	qR = m.G25
	if e4 == qR {
		qS = m.G25
		qT = *(*int32)(unsafe.Add(a, uint32(qS)+44))
		qU = m.T0[qT].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		dL = qU
		goto bn
	}
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[46])))
	qX = m.Env.PyObject_Format(m, c, qW)
	a = m.M
	dL = qX
	goto bn
dw:
	qZ = m.G24
	if e5 != qZ {
		goto dH
	}
	q0 = m.G24
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+44))
	q2 = m.T0[q1].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dM = q2
bo:
	if dM != 0 {
		aq = dM
		goto bf
	}
	ko = 0
	fy = d
	fz = aa
	fA = g
	fB = e
	fC = 2460
	fD = ko
	fE = ah
	fF = f
	fG = h
	fH = i
	fI = j
	fJ = l
	fK = c
	fL = k
	fM = o
	fN = n
	fO = ko
	goto E
dH:
	q3 = m.G25
	if e5 == q3 {
		q4 = m.G25
		q5 = *(*int32)(unsafe.Add(a, uint32(q4)+44))
		q6 = m.T0[q5].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		dM = q6
		goto bo
	}
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[46])))
	q9 = m.Env.PyObject_Format(m, n, q8)
	a = m.M
	dM = q9
	goto bo
dx:
	ku = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ku {
		goto bp
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kv
	if kv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kw {
		goto bq
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kx
	if kx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	re = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	rf = m.G27
	if re == rf {
		goto dI
	}
	bZ = aa
	kC = -2147483647
	fa = 0
	kD = dC
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	O = Fn7993(m, bZ, kD, kC)
	a = m.M
	Fn7968(m, fa)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kE {
		goto br
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kF
	if kF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
br:
	kG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kG {
		goto bs
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = kH
	if kH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bs:
	fb = 0
	if O == fb {
		lm = fb
		goto bd
	}
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[43])))
	ab = Fn7987(m, rh)
	a = m.M
	if ab == 0 {
		ll = fb
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ri = m.G26
	if fc != ri {
		goto dK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kI {
		ai = k
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kI + 1
	ai = k
bu:
	fd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ru = m.G26
	if fd != ru {
		goto dL
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		ar = n
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = kJ + 1
	ar = n
bv:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	kL = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	rI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	rJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fe = 2
	kM = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	kN = 25
	kO = 31
	kP = 7
	b0 = Fn8172(m, b+48, 3, rI+rJ+fe, kM<<(uint(kN)%32)>>(uint(kO)%32)+int32(uint32(kM)>>(uint(fe)%32))&kP|(kL<<(uint(kN)%32)>>(uint(kO)%32)+int32(uint32(kL)>>(uint(fe)%32))&kP))
	a = m.M
	if b0 != 0 {
		goto dM
	}
	bm = b
	bn = 0
	bo = d
	bp = g
	bq = e
	br = 2461
	bs = O
	bt = f
	bu = h
	bv = i
	bw = ar
	bx = ai
	by = n
	bz = o
	bA = k
	bB = c
	bC = l
	bD = j
	bE = ab
	goto m
dI:
	e8 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < ky {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = ky + 1
dN:
	kz = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < kz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = kz + 1
dO:
	kA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kA {
		goto bw
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kB
	if kB != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bw:
	bZ = e8
	kC = 2
	fa = e9
	kD = b + 40
	goto dJ
bt:
	q = b
	r = ll
	s = d
	t = g
	u = e
	v = 2461
	w = O
	x = f
	y = h
	z = i
	A = n
	B = o
	C = k
	D = c
	E = l
	F = j
	goto a
dK:
	rj = m.G24
	if fc != rj {
		goto dP
	}
	rk = m.G24
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+44))
	rm = m.T0[rl].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dN = rm
bx:
	if dN != 0 {
		ai = dN
		goto bu
	}
	c0 = b
	c1 = 0
	c2 = d
	c3 = g
	c4 = e
	c5 = 2461
	c6 = O
	c7 = f
	c8 = h
	c9 = i
	da = n
	db = o
	dc = k
	dd = c
	de = l
	df = j
	dg = ab
	goto Y
dP:
	rn = m.G25
	if fc == rn {
		ro = m.G25
		rp = *(*int32)(unsafe.Add(a, uint32(ro)+44))
		rq = m.T0[rp].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		dN = rq
		goto bx
	}
	rr = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[46])))
	rt = m.Env.PyObject_Format(m, k, rs)
	a = m.M
	dN = rt
	goto bx
dL:
	rv = m.G24
	if fd != rv {
		goto dQ
	}
	rw = m.G24
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+44))
	ry = m.T0[rx].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	dO = ry
by:
	if dO != 0 {
		ar = dO
		goto bv
	}
	kK = 0
	bm = b
	bn = kK
	bo = d
	bp = g
	bq = e
	br = 2461
	bs = O
	bt = f
	bu = h
	bv = i
	bw = kK
	bx = ai
	by = n
	bz = o
	bA = k
	bB = c
	bC = l
	bD = j
	bE = ab
	goto m
dQ:
	rz = m.G25
	if fd == rz {
		rA = m.G25
		rB = *(*int32)(unsafe.Add(a, uint32(rA)+44))
		rC = m.T0[rB].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		dO = rC
		goto by
	}
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[46])))
	rF = m.Env.PyObject_Format(m, n, rE)
	a = m.M
	dO = rF
	goto by
dM:
	kQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kQ {
		goto bz
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kR
	if kR != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bz:
	kS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kS {
		goto bA
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kT
	if kT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bA:
	rK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	rL = m.G27
	if rK == rL {
		goto dR
	}
	kY = -2147483647
	fh = 0
	kZ = dC
	b1 = ab
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b0
	P = Fn7993(m, b1, kZ, kY)
	a = m.M
	Fn7968(m, fh)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k0 {
		goto bB
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k1
	if k1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bB:
	k2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < k2 {
		goto bC
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = k3
	if k3 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bC:
	if P != 0 {
		goto dT
	}
	ll = 0
	goto bt
dR:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < kU {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = kU + 1
dU:
	kV = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < kV {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = kV + 1
dV:
	kW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kW {
		goto bD
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kX
	if kX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bD:
	kY = 2
	fh = fg
	kZ = b + 40
	b1 = ff
	goto dS
dT:
	K = m.Env.PyList_New(m, int32(6))
	a = m.M
	if K == 0 {
		q = b
		r = P
		s = d
		t = g
		u = e
		v = 2463
		w = O
		x = f
		y = h
		z = i
		A = n
		B = o
		C = k
		D = c
		E = l
		F = j
		goto a
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k4 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k4 + 1
dW:
	k5 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(k5))) = j
	k6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k6 {
		fi = k5
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = k6 + 1
	rM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fi = rM
dX:
	*(*int32)(unsafe.Add(a, uint32(fi)+4)) = l
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k7 {
		fj = fi
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k7 + 1
	rN = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fj = rN
dY:
	*(*int32)(unsafe.Add(a, uint32(fj)+8)) = c
	k8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k8 {
		fk = fj
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = k8 + 1
	rO = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fk = rO
dZ:
	*(*int32)(unsafe.Add(a, uint32(fk)+12)) = k
	k9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k9 {
		fl = fk
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = k9 + 1
	rP = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = rP
d0:
	*(*int32)(unsafe.Add(a, uint32(fl)+16)) = O
	la = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < la {
		lb = fl
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = la + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	lb = rQ
d1:
	*(*int32)(unsafe.Add(a, uint32(lb)+20)) = P
	rR = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[52])))
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(rS)+72))
	if ld == 0 {
		goto d2
	}
	rT = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, l0, lc)
	a = m.M
	aY = rT
d3:
	le = 2463
	lf = 0
	if aY != 0 {
		goto d4
	}
	dW = P
	dX = d
	dY = le
	dZ = K
	d0 = O
	d1 = f
	d2 = h
	d3 = i
	d4 = lf
	d5 = n
	d6 = o
	d7 = k
	d8 = c
	d9 = l
	ea = j
	goto k
d2:
	rU = m.Env.PyObject_GetAttr(m, l0, lc)
	a = m.M
	aY = rU
	goto d3
d4:
	rV = m.Env.PyObject_SetItem(m, aY, P, K)
	a = m.M
	if !(0 <= rV) {
		f7 = P
		f8 = d
		f9 = g
		ga = e
		gb = le
		cI = K
		gc = O
		gd = f
		ge = h
		gf = i
		gg = 0
		gh = lf
		gi = n
		gj = o
		gk = k
		gl = c
		gm = l
		gn = j
		gp = aY
		goto W
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lg {
		goto bE
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lh
	if lh != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bE:
	li = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < li {
		goto bF
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lj
	if lj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bF:
	lk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lk {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lk + 1
d5:
	nw = P
	nx = b
	dh = P
	di = d
	dj = g
	dk = e
	dl = O
	dm = f
	dn = h
	do = i
	dp = n
	dq = o
	dr = k
	ds = c
	dt = l
	du = j
	goto bW
cv:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR == 0 {
		goto d6
	}
	rY = m.G13
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_GivenExceptionMatches(m, lR, rZ)
	a = m.M
	if r0 == 0 {
		fu = aw
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	lS = Fn8003(m, fp)
	a = m.M
	if lS == 0 {
		fu = aw
		goto L
	}
	as = lS
	goto ar
cw:
	r4 = m.Env.PyObject_GetAttr(m, as, lT)
	a = m.M
	at = r4
	goto cx
cy:
	lV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lV {
		goto bG
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lW
	if lW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bG:
	r5 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	r6 = m.G27
	if r5 == r6 {
		goto d7
	}
	l3 = -2147483645
	b5 = at
	bf = 0
	l4 = b + 48 | 4
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	l5 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r8
	a0 = Fn7993(m, b5, l4, l3)
	a = m.M
	if bf == 0 {
		goto R
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < l6 {
		goto R
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = l7
	if l7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	l8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < l8 {
		goto bH
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = l9
	if l9 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bH:
	ma = 0
	if a0 != 0 {
		goto d9
	}
	dR = 0
	dS = ma
	bg = aw
	goto K
d7:
	fq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(at)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < lX {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = lX + 1
ea:
	lY = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < lY {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = lY + 1
eb:
	lZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lZ {
		goto bI
	}
	l2 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = l2
	if l2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bI:
	l3 = 4
	b5 = fq
	bf = fr
	l4 = b + 48
	goto d8
d9:
	r9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r9 <= fs {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fs + 1
	sa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(sa+fs<<2))) = a0
	dQ = 0
S:
	if dQ == 0 {
		aT = lM
		V = aw
		goto cr
	}
	dR = a0
	dS = ma
	bg = aw
	goto K
ec:
	ft = m.Env.PyList_Append(m, f, a0)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mb {
		dQ = ft
		goto S
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mc
	if mc != 0 {
		dQ = ft
		goto S
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dQ = ft
	goto S
ch:
	se = m.Env.PyObject_GetAttr(m, a1, mq)
	a = m.M
	Q = se
	goto ci
cj:
	sf = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[55])))
	sg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(sg)+64))
	if mt == 0 {
		goto ed
	}
	sh = m.G1
	si = m.Env.Py_EnterRecursiveCall(m, sh+12537)
	a = m.M
	if si != 0 {
		b6 = Q
		b7 = dT
		goto e
	}
	mu = m.T0[mt].(func(*base.Module, int32, int32, int32) int32)(m, Q, ms, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if mu != 0 {
		bh = mu
		goto bJ
	}
	sj = m.Env.PyErr_Occurred(m)
	a = m.M
	if sj != 0 {
		b6 = Q
		b7 = dT
		goto e
	}
	sk = m.G1
	sl = m.G16
	sm = *(*int32)(unsafe.Add(a, uint32(sl)))
	m.Env.PyErr_SetString(m, sm, sk+50997)
	a = m.M
	b6 = Q
	b7 = dT
	goto e
bJ:
	mw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mw {
		goto bK
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mx
	if mx != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bK:
	my = 0
	a2 = Fn8131(m, bh, my, my)
	a = m.M
	if a2 != 0 {
		goto ee
	}
	ni = bh
	goto ab
ed:
	fv = 0
	mv = m.Env.PyObject_Call(m, Q, ms, fv)
	a = m.M
	if mv == fv {
		b6 = Q
		b7 = fv
		goto e
	}
	bh = mv
	goto bJ
ee:
	mz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mz {
		goto bL
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mA
	if mA != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bL:
	sn = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if sn <= fw {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = fw + 1
	so = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(so+fw<<2))) = a2
	dU = 0
T:
	if dU == 0 {
		ac = a1
		aS = mn
		goto cd
	}
	goto cm
ef:
	fx = m.Env.PyList_Append(m, p, a2)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mB {
		dU = fx
		goto T
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mC
	if mC != 0 {
		dU = fx
		goto T
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	dU = fx
	goto T
}
func Fn10116(m *base.Module, l0 int32) int32 {
	a := m.M
	var ib, b, ic, cR, id, ie, ig, cS, cT, bw, b2, cU, cV, cW, cX, cY int32
	var cZ, b3, ih, ii, ij, ik, b4, c0, b5, c1, il, c2, b6, im, c3, in int32
	var c4, c5, c6, c7, c8, c9, da, b7, r, a4, db, dc, b8, io, ip, ay int32
	var bx, aj, iq, ir, dd, de, is, df, dg, b9, a5, it, iu, ca, by, cb int32
	var cc, bz, bA, cd, ce, bB, cf, iv, dh, di, bC, iw, bD, dj, dk, ix int32
	var dl, dm, cg, bE, dn, iy, do, dp, ch, ci, dq, dr, ds, dt, du, cj int32
	var dv, iz, iA, iB, dw, bF, iC, dx, dy, iD, dz, iE, dA, a6, dB, dC int32
	var dD, dE, iF, iG, dF, iH, iI, iJ, dG, iK, a7, a8, dH, dI, dJ, dK int32
	var dL, iL, dM, iM, iN, iO, iP, ck, iQ, iR, iS, iT, cl, iU, iV, dN int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, dO, i5, dP, i6, ak, dQ, i7 int32
	var dR, az, dS, i8, i9, ja, dT, dU, dV, dW, I, jb, jc, jd, je, jf int32
	var jg, jh, aA, V, ji, jj, jk, jl, jm, jn, cm, dX, aB, jo, jp, jq int32
	var dY, dZ, d0, d1, d2, d3, jr, d4, js, al, d5, jt, d6, aC, d7, ju int32
	var jv, jw, d8, d9, ea, eb, ec, jx, ed, jy, am, ee, jz, ef, aD, eg int32
	var jA, jB, jC, eh, ei, ej, ek, el, jD, cn, jE, an, em, jF, en, aE int32
	var eo, jG, jH, jI, ep, eq, er, es, co, jJ, jK, jL, J, et, eu, bG int32
	var ev, aF, ew, jM, jN, jO, ex, ey, aG, ez, jP, jQ, jR, eA, eB, eC int32
	var eD, eE, jS, eF, jT, ao, eG, jU, eH, aH, eI, jV, jW, jX, eJ, eK int32
	var eL, eM, eN, jY, s, jZ, ap, eO, j0, eP, aI, eQ, j1, j2, j3, eR int32
	var eS, eT, eU, cp, j4, j5, j6, j7, j8, j9, K, ka, kb, kc, kd, eV int32
	var eW, eX, eY, eZ, e0, ke, kf, aq, e1, kg, e2, aJ, e3, kh, ki, kj int32
	var e4, e5, e6, e7, kk, kl, ar, km, kn, aK, cq, e8, ko, as, e9, aL int32
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, W, fj, kp, kq, kr, fk, fl int32
	var ks, kt, t, X, ku, kv, at, kw, kx, aM, fm, L, fn, fo, fp, fq int32
	var ky, kz, ai, kA, kB, aN, kC, aO, fr, fs, aP, ft, fu, fv, fw, kD int32
	var aQ, fx, fy, fz, fA, aR, cr, fB, fC, fD, fE, fF, fG, kE, kF, kG int32
	var fH, fI, kH, kI, Y, bH, D, cs, kJ, kK, kL, kM, E, fJ, fK, kN int32
	var kO, kP, fL, fM, kQ, kR, kS, fN, fO, kT, kU, kV, ct, a9, kW, kX int32
	var kY, kZ, Z, k0, k1, cu, fP, fQ, fR, fS, fT, fU, fV, fW, aS, fX int32
	var fY, fZ, f0, f1, f2, k2, k3, k4, f3, f4, k5, k6, au, aa, f5, f6 int32
	var k7, k8, k9, f7, f8, la, lb, lc, cv, ba, ld, le, lf, lg, av, lh int32
	var bb, f9, aT, ga, gb, gc, gd, ge, gf, li, lj, lk, gg, gh, x, cw int32
	var bI, ll, lm, ln, lo, y, gi, gj, lp, lq, lr, gk, gl, ls, lt, lu int32
	var gm, gn, lv, lw, lx, gp, bc, ly, lz, lA, lB, N, lC, lD, cx, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, lE, lF, lG, gz, gA, cy, lH, lI int32
	var lJ, lK, cz, lL, lM, lN, lO, cA, lP, lQ, lR, lS, cB, lT, lU, lV int32
	var lW, gB, cC, lX, gC, lY, c, bJ, F, gD, lZ, l1, l2, gE, l3, l4 int32
	var l5, bd, l6, l7, l8, l9, ab, ma, be, mb, mc, md, gF, me, mf, gG int32
	var gH, gI, gJ, u, gK, bK, gL, mg, mh, mi, gM, gN, mj, mk, ml, gO int32
	var gP, mm, mn, mo, gQ, bf, mp, mq, mr, ms, ac, mt, bg, mu, mv, mw int32
	var gR, mx, my, gS, gT, gU, bh, v, gV, mz, mA, mB, gW, mC, mD, mE int32
	var gX, mF, mG, mH, bi, mI, gY, mJ, mK, mL, ad, mM, bj, mN, mO, mP int32
	var gZ, mQ, mR, g0, g1, g2, g3, w, g4, bL, g5, mS, mT, mU, g6, g7 int32
	var mV, mW, mX, g8, g9, mY, mZ, m0, ha, bk, m1, m2, m3, m4, ae, m5 int32
	var bl, m6, m7, m8, hb, m9, na, hc, hd, he, bM, G, hf, nb, nc, nd int32
	var hg, ne, nf, ng, bm, nh, hh, ni, nj, nk, af, nl, bn, nm, nn, no int32
	var hi, np, nq, hj, hk, hl, hm, q, hn, aU, ho, nr, ns, nt, hp, hq int32
	var nu, nv, nw, hr, hs, nx, ny, nz, ht, hu, nA, nB, nC, hv, hw, nD int32
	var nE, nF, hx, bo, nG, nH, nI, nJ, ag, nK, bp, nL, nM, nN, hy, nO int32
	var nP, hz, hA, hB, hC, nQ, nR, hD, nS, aw, nT, hE, nU, nV, nW, hF int32
	var hG, hH, hI, aV, hJ, hK, nX, nY, nZ, hL, hM, cD, aW, aX, aY, hN int32
	var cE, hO, bN, z, A, B, C, cF, cG, cH, cI, cJ, O, P, hP, bO int32
	var bP, bQ, bR, hQ, Q, R, H, S, T, U, hR, hS, cK, bS, bT, bU int32
	var bV, bW, bX, hT, hU, aZ, a0, a1, a2, a3, k, l, n, o, p, hV int32
	var hW, bq, br, bs, ax, hX, hY, g, h, i, j, hZ, h0, bt, bu, bv int32
	var bY, bZ, b0, cL, h1, h2, h3, n0, n1, n2, cM, cN, h4, h5, e, d int32
	var f, n3, h6, n4, n5, cO, h7, b1, n6, h8, h9, n7, n8, n9, oa, ah int32
	var ob, oc, ia, cP, cQ int32
	var od, oe, of, og, oh, oi int64
	_, _, _, _, _, _, _, _, _, _, _ = il, k0, lh, lC, ma, mt, mM, m5, nl, nK, nT
	ib = m.G0
	b = ib - 256
	m.G0 = b
	ic = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[56])))
	if cR == 0 {
		goto aQ
	}
	if cR != l0 {
		goto aR
	}
	cP = 0
	cQ = b
B:
	m.G0 = cQ + 256
	return cP
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cS + 1
aS:
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[56]))) = l0
	bw = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[57]))) = bw
	b2 = 0
	if bw != 0 {
		goto aT
	}
	e = b2
	d = b
	f = 1
a:
	n3 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[56])))
	if h6 == 0 {
		goto aU
	}
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[57])))
	if e^1|base.B2i32(n5 == 0) != 0 {
		b1 = h6
		goto aV
	}
	cO = m.G1
	Fn10133(m, cO+35967, f, cO+2413)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[56])))
	if h7 == 0 {
		ah = d
		goto h
	}
	b1 = h7
aV:
	n6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[56]))) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h8 {
		ah = d
		goto h
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = h9
	if h9 != 0 {
		ah = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	ah = d
h:
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[56])))
	if oc != 0 {
		goto aW
	}
	ia = -1
aX:
	cP = ia
	cQ = ah
	goto B
aR:
	id = m.G1
	ie = m.G6
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	m.Env.PyErr_SetString(m, ig, id+119026)
	a = m.M
	cP = -1
	cQ = b
	goto B
aT:
	cU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cU + 1
aY:
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[58]))) = cW
	if cW == 0 {
		e = b2
		d = b
		f = 1
		goto a
	}
	cX = m.G1
	cY = m.Env.PyImport_AddModuleRef(m, cX+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[59]))) = cY
	if cY == 0 {
		e = b2
		d = b
		f = 1
		goto a
	}
	cZ = 0
	b3 = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[56])))
	ii = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	ij = m.Env.PyObject_SetAttrString(m, ih, b3+93996, ii)
	a = m.M
	if !(cZ <= ij) {
		e = cZ
		d = b
		f = 1
		goto a
	}
	ik = m.G7
	b4 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if b4&-65536 == 51314688 {
		goto aZ
	}
	c0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(b4) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(b4)>>(uint(c0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	b5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5 + 35972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5 + 53884
	c1 = b + 48
	il = m.Env.PyOS_snprintf(m, c1, int32(200), b5+71310, b+c0)
	a = m.M
	c2 = 1
	b6 = 0
	im = m.Env.PyErr_WarnEx(m, b6, c1, c2)
	a = m.M
	if im < b6 {
		e = b6
		d = b
		f = c2
		goto a
	}
aZ:
	c3 = 0
	in = m.G1
	c4 = m.Env.PyTuple_New(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[60]))) = c4
	if c4 == 0 {
		e = c3
		d = b
		f = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, c6+122704, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[61]))) = c7
	if c7 == 0 {
		e = c5
		d = b
		f = 1
		goto a
	}
	c8 = 0
	c9 = m.G1
	da = m.Env.PyUnicode_FromStringAndSize(m, c9+122704, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[62]))) = da
	if da == 0 {
		e = c8
		d = b
		f = 1
		goto a
	}
	b7 = 0
	r = m.Env.PyBytes_FromStringAndSize(m, b7, int32(4760))
	a = m.M
	if r == b7 {
		e = b7
		d = b
		f = 1
		goto a
	}
	a4 = r + 16
	db = 0
	dc = db
	b8 = db
a0:
	io = m.G1
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io+679856+b8))))
	ay = dc
	bx = ip | 65280
	aj = b8 + 1
a1:
	if bx&1 == 0 {
		goto a2
	}
	iq = m.G1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq+679856+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a4+ay))) = uint8(ir)
	dd = 1
	bz = ay + dd
	bA = aj + dd
a3:
	if 4760 <= uint32(bz) {
		goto a4
	}
	if bx&512 == 0 {
		dc = bz
		b8 = bA
		goto a0
	}
	ay = bz
	bx = int32(uint32(bx) >> 1)
	aj = bA
	goto a1
a4:
	if bA != 3067 {
		goto a5
	}
	cd = 0
	ce = cd
	bB = cd
	cf = cd
a6:
	iv = m.G1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(iv+678976+bB))))
	di = 0
	bC = m.Env.PyUnicode_DecodeUTF8(m, a4+ce, dh, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	if bC == di {
		bD = bC
		goto C
	}
	if uint32(cf) < 33 {
		bD = bC
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bD = iw
C:
	if bD != 0 {
		goto a7
	}
	dj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dj {
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dk
	if dk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	e = 0
	d = b
	f = 1
	goto a
a2:
	de = aj + 2
	is = m.G1
	df = is + 679856 + aj
	dg = int32(*(*int8)(unsafe.Add(a, uint32(df))))
	b9 = dg & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(df+1))))
	if dg <= -1 {
		goto a8
	}
	ca = de
	by = a5
	cb = b9
E:
	cc = by + 3
	if cc == 0 {
		goto a9
	}
	base.MemoryCopy(m, a4+ay, a4+(ay-(cb+by))+-3, cc)
a9:
	bz = cc + ay
	bA = ca
	goto a3
a8:
	if !(base.I32_extend8_s(a5) < 0) {
		ca = de
		by = a5 & 31
		cb = a5<<2&384 + b9
		goto E
	}
	it = m.G1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it+679856+aj+2))))
	ca = aj + 3
	by = iu
	cb = a5<<7&16256 + b9
	goto E
a5:
	n0 = m.G1
	n1 = m.G6
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	m.Env.PyErr_SetString(m, n2, n0+70322)
	a = m.M
	cM = 0
	cN = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h4 {
		e = cM
		d = b
		f = cN
		goto a
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h5
	if h5 != 0 {
		e = cM
		d = b
		f = cN
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = cM
	d = b
	f = cN
	goto a
ba:
	cg = dl
	bE = -60
bb:
	dn = m.G1
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(dn+679792+bE+60))))
	do = iy & 1023
	dp = m.Env.PyBytes_FromStringAndSize(m, a4+cg, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn+998084+bE+1056))) = dp
	if dp != 0 {
		goto bc
	}
	ch = 0
	ci = 1
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dq {
		e = ch
		d = b
		f = ci
		goto a
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dr
	if dr != 0 {
		e = ch
		d = b
		f = ci
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = ch
	d = b
	f = ci
	goto a
a7:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix+998084+bB+184))) = bD
	dl = ce + dh
	dm = cf + 1
	if dm != 203 {
		ce = dl
		bB = bB + 4
		cf = dm
		goto a6
	}
	goto ba
bd:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dt {
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	cj = 184
be:
	dv = 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz+998084+cj)))
	iB = m.Env.PyObject_Hash(m, iA)
	a = m.M
	if iB == -1 {
		goto bf
	}
	dw = cj + 4
	if dw != 1056 {
		cj = dw
		goto be
	}
	bF = 0
	iC = m.G1
	dx = m.Env.PyLong_FromLong(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[63]))) = dx
	if dx == bF {
		e = bF
		d = b
		f = dv
		goto a
	}
	dy = 1
	iD = m.G1
	dz = m.Env.PyLong_FromLong(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[64]))) = dz
	if dz == 0 {
		e = bF
		d = b
		f = dy
		goto a
	}
	iE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	dA = 1
	a6 = m.Env.PyTuple_Pack(m, dA, b)
	a = m.M
	if a6 == 0 {
		goto bg
	}
	dB = m.G1
	dC = Fn10117(m, 0, dB+880768, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[65]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dD {
		dF = dC
		goto bh
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dE
	if dE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bi:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[65])))
	dF = iG
bh:
	if dF != 0 {
		goto G
	}
bg:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto G
	}
	e = 1
	d = b
	f = dA
	goto a
bc:
	ds = bE + 4
	if ds != 0 {
		cg = cg + do
		bE = ds
		goto bb
	}
	goto bd
d:
	h3 = 1
	e = h3
	d = b
	f = h3
	goto a
H:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[66])))
	if iP == 0 {
		goto bj
	}
	ck = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[56])))
	iR = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[67])))
	iS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[68])))
	iT = m.Env.PyObject_SetAttr(m, iQ, iR, iS)
	a = m.M
	if iT < 0 {
		goto d
	}
bj:
	cl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cl == 0 {
		goto d
	}
	iU = m.G1
	iV = m.Env.PyDict_GetItemString(m, cl, iU+35972)
	a = m.M
	if iV != 0 {
		goto bk
	}
	dN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[56])))
	iX = m.Env.PyDict_SetItemString(m, cl, dN+35972, iW)
	a = m.M
	if iX < 0 {
		goto d
	}
bk:
	iY = Fn10118(m)
	a = m.M
	if iY < 0 {
		goto d
	}
	iZ = Fn10119(m)
	a = m.M
	if iZ < 0 {
		goto d
	}
	i0 = Fn10120(m)
	a = m.M
	if i0 < 0 {
		goto d
	}
	i1 = Fn10121(m)
	a = m.M
	if i1 < 0 {
		goto d
	}
	i2 = Fn10122(m)
	a = m.M
	if i2 < 0 {
		goto d
	}
	i3 = Fn10123(m)
	a = m.M
	if i3 < 0 {
		goto d
	}
	i4 = Fn10124(m)
	a = m.M
	if i4 < 0 {
		goto d
	}
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i5
	dP = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[70])))
	ak = Fn10125(m, i6, b+48, dP)
	a = m.M
	if ak != 0 {
		goto bl
	}
	e = 1
	d = b
	f = dP
	goto a
bf:
	e = 0
	d = b
	f = dv
	goto a
G:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI != 0 {
		goto d
	}
	iJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iJ != 0 {
		goto d
	}
	dG = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dG == 0 {
		goto p
	}
	iK = m.G1
	a7 = m.Env.PyUnicode_FromStringAndSize(m, iK+102922, int32(9))
	a = m.M
	if a7 == 0 {
		goto p
	}
	a8 = m.Env.PyObject_GetItem(m, dG, a7)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dH {
		goto I
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dI
	if dI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
I:
	if a8 == 0 {
		goto p
	}
	dJ = m.Env.PyObject_IsTrue(m, a8)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
J:
	if dJ != -1 {
		iL = m.G1
		*(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[71]))) = dJ
		goto H
	}
p:
	dM = 1
	iM = m.G1
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[71]))) = dM
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto H
	}
	e = 1
	d = b
	f = dM
	goto a
bl:
	dQ = 1
	i7 = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[69])))
	az = Fn10126(m, ak, dR)
	a = m.M
	if az == 0 {
		O = dQ
		P = ak
		goto f
	}
	dS = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[57])))
	ja = m.Env.PyDict_SetItem(m, i9, dR, az)
	a = m.M
	if ja < dS {
		z = dQ
		A = az
		B = ak
		C = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dT {
		goto K
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
K:
	dV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dV {
		goto L
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dW
	if dW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	I = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = je
	od = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = od
	jf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jf
	oe = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = of
	jg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	aA = Fn10125(m, jh, b+48, 12)
	a = m.M
	if aA != 0 {
		goto bm
	}
	e = 1
	d = b
	f = 2
	goto a
M:
	cL = 1
	h1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h1 {
		e = cL
		d = bY
		f = bZ
		goto a
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = h2
	if h2 != 0 {
		e = cL
		d = bY
		f = bZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	e = cL
	d = bY
	f = bZ
	goto a
k:
	if bv != 0 {
		bY = bt
		bZ = bu
		b0 = bv
		goto M
	}
	e = 1
	d = bt
	f = bu
	goto a
b:
	hZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hZ {
		bt = g
		bu = h
		bv = i
		goto k
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h0
	if h0 != 0 {
		bt = g
		bu = h
		bv = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bt = g
	bu = h
	bv = i
	goto k
l:
	if ax == 0 {
		goto q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hX {
		goto q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hY
	if hY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
q:
	if bs == 0 {
		bt = b
		bu = bq
		bv = br
		goto k
	}
	g = b
	h = bq
	i = br
	j = bs
	goto b
c:
	hV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hV {
		bq = k
		br = l
		bs = n
		ax = p
		goto l
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hW
	if hW != 0 {
		bq = k
		br = l
		bs = n
		ax = p
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bq = k
	br = l
	bs = n
	ax = p
	goto l
j:
	if a2 == 0 {
		bq = aZ
		br = a0
		bs = a1
		ax = a3
		goto l
	}
	k = aZ
	l = a0
	n = a1
	o = a2
	p = a3
	goto c
N:
	hT = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hT {
		aZ = bS
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto j
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hU
	if hU != 0 {
		aZ = bS
		a0 = bU
		a1 = bV
		a2 = bW
		a3 = bX
		goto j
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	aZ = bS
	a0 = bU
	a1 = bV
	a2 = bW
	a3 = bX
	goto j
g:
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hR {
		goto O
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hS
	if hS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	cK = 0
	if R == cK {
		aZ = Q
		a0 = cK
		a1 = S
		a2 = T
		a3 = U
		goto j
	}
	bS = Q
	bT = R
	bU = cK
	bV = S
	bW = T
	bX = U
	goto N
m:
	hQ = 0
	Q = bO
	R = hQ
	H = bP
	S = bQ
	T = hQ
	U = bR
	goto g
f:
	hP = 0
	bO = O
	bP = P
	bQ = hP
	bR = hP
	goto m
r:
	Q = cF
	R = cG
	H = cH
	S = cI
	T = 0
	U = cJ
	goto g
e:
	cF = z
	cG = A
	cH = B
	cI = C
	cJ = 0
	goto r
bm:
	V = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jl
	og = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = og
	jm = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jm
	oh = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = oi
	jn = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jn
	cm = 0
bn:
	dX = *(*int32)(unsafe.Add(a, uint32(b+48+cm)))
	aB = Fn10126(m, aA, dX)
	a = m.M
	if aB == 0 {
		goto P
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[57])))
	jq = m.Env.PyDict_SetItem(m, jp, dX, aB)
	a = m.M
	if jq < 0 {
		goto P
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dY {
		goto Q
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dZ
	if dZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	d0 = cm + 4
	if d0 != 48 {
		cm = d0
		goto bn
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto R
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
R:
	d3 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jr
	d4 = 1
	js = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[83])))
	al = Fn10125(m, js, b+48, d4)
	a = m.M
	if al != 0 {
		goto bo
	}
	e = d4
	d = b
	f = 4
	goto a
S:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto T
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if eX == 0 {
		goto n
	}
	e0 = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[85])))
	aq = Fn10125(m, kf, b+48, 1)
	a = m.M
	if aq != 0 {
		goto bp
	}
	e = 1
	d = b
	f = 14
	goto a
P:
	z = 2
	A = aB
	B = aA
	C = 0
	goto e
bo:
	d5 = 4
	jt = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[82])))
	aC = Fn10126(m, al, d6)
	a = m.M
	if aC == 0 {
		O = d5
		P = al
		goto f
	}
	d7 = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[57])))
	jw = m.Env.PyDict_SetItem(m, jv, d6, aC)
	a = m.M
	if jw < d7 {
		z = d5
		A = aC
		B = al
		C = d7
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d8 {
		goto U
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9
	if d9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	ea = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ea {
		goto V
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eb
	if eb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	ec = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jx
	ed = 1
	jy = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[87])))
	am = Fn10125(m, jy, b+48, ed)
	a = m.M
	if am == 0 {
		e = ed
		d = b
		f = 5
		goto a
	}
	ee = 5
	jz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[86])))
	aD = Fn10126(m, am, ef)
	a = m.M
	if aD == 0 {
		O = ee
		P = am
		goto f
	}
	eg = 0
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[57])))
	jC = m.Env.PyDict_SetItem(m, jB, ef, aD)
	a = m.M
	if jC < eg {
		z = ee
		A = aD
		B = am
		C = eg
		goto e
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	ej = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	el = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jD
	cn = 1
	jE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[89])))
	an = Fn10125(m, jE, b+48, cn)
	a = m.M
	if an == 0 {
		e = cn
		d = b
		f = 6
		goto a
	}
	em = 6
	jF = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[88])))
	aE = Fn10126(m, an, en)
	a = m.M
	if aE == 0 {
		O = em
		P = an
		goto f
	}
	eo = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[57])))
	jI = m.Env.PyDict_SetItem(m, jH, en, aE)
	a = m.M
	if jI < eo {
		z = em
		A = aE
		B = an
		C = eo
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ep {
		goto Y
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eq
	if eq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Y:
	er = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < er {
		goto Z
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = es
	if es != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	co = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	J = Fn10125(m, jL, b+48, 2)
	a = m.M
	if J == 0 {
		e = cn
		d = b
		f = 7
		goto a
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[91])))
	bG = 7
	ev = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[90])))
	aF = Fn10126(m, J, ev)
	a = m.M
	if aF == 0 {
		O = bG
		P = J
		goto f
	}
	ew = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[57])))
	jO = m.Env.PyDict_SetItem(m, jN, ev, aF)
	a = m.M
	if jO < ew {
		z = bG
		A = aF
		B = J
		C = ew
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ex {
		goto aa
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ey
	if ey != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	aG = Fn10126(m, J, eu)
	a = m.M
	if aG == 0 {
		O = bG
		P = J
		goto f
	}
	ez = 0
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[57])))
	jR = m.Env.PyDict_SetItem(m, jQ, eu, aG)
	a = m.M
	if jR < ez {
		z = bG
		A = aG
		B = J
		C = ez
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eB
	if eB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ab:
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eD
	if eD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	eE = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jS
	eF = 1
	jT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[85])))
	ao = Fn10125(m, jT, b+48, eF)
	a = m.M
	if ao == 0 {
		e = eF
		d = b
		f = 8
		goto a
	}
	eG = 8
	jU = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[93])))
	aH = Fn10126(m, ao, eH)
	a = m.M
	if aH == 0 {
		O = eG
		P = ao
		goto f
	}
	eI = 0
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[57])))
	jX = m.Env.PyDict_SetItem(m, jW, eH, aH)
	a = m.M
	if jX < eI {
		z = eG
		A = aH
		B = ao
		C = eI
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto ad
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	eL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eL {
		goto ae
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eM
	if eM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	eN = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jY
	s = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[95])))
	ap = Fn10125(m, jZ, b+48, s)
	a = m.M
	if ap == 0 {
		e = s
		d = b
		f = 9
		goto a
	}
	eO = 9
	j0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[94])))
	aI = Fn10126(m, ap, eP)
	a = m.M
	if aI == 0 {
		O = eO
		P = ap
		goto f
	}
	eQ = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[57])))
	j3 = m.Env.PyDict_SetItem(m, j2, eP, aI)
	a = m.M
	if j3 < eQ {
		z = eO
		A = aI
		B = ap
		C = eQ
		goto e
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eR {
		goto af
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eS
	if eS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
af:
	eT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eT {
		goto ag
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eU
	if eU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ag:
	cp = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[57])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[96])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[97])))
	j7 = m.Env.PyDict_SetItem(m, j4, j5, j6)
	a = m.M
	if !(0 <= j7) {
		e = s
		d = b
		f = 11
		goto a
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[72])))
	K = Fn10127(m, j9)
	a = m.M
	if K == 0 {
		e = s
		d = b
		f = 13
		goto a
	}
	ka = m.G22
	if K == ka {
		goto ah
	}
	kb = m.G21
	if K == kb {
		goto ah
	}
	kc = m.G5
	if K != kc {
		goto bq
	}
ah:
	kd = m.G22
	eX = base.B2i32(K == kd)
	goto S
bq:
	eV = 0
	eW = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eV <= eW {
		eX = eW
		goto S
	}
	bO = 13
	bP = K
	bQ = eV
	bR = 0
	goto m
o:
	Q = bH
	R = 0
	H = Y
	S = E
	T = bN
	U = D
	goto g
s:
	hO = 0
	bS = 25
	bT = aa
	bU = au
	bV = hO
	bW = cE
	bX = hO
	goto N
i:
	hN = 0
	k = aW
	l = aX
	n = hN
	o = aY
	p = hN
	goto c
n:
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[80])))
	Y = Fn10127(m, kI)
	a = m.M
	if Y != 0 {
		goto br
	}
	e = s
	d = b
	f = 20
	goto a
bp:
	e1 = 14
	kg = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[84])))
	aJ = Fn10126(m, aq, e2)
	a = m.M
	if aJ == 0 {
		O = e1
		P = aq
		goto f
	}
	e3 = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[57])))
	kj = m.Env.PyDict_SetItem(m, ki, e2, aJ)
	a = m.M
	if kj < e3 {
		z = e1
		A = aJ
		B = aq
		C = e3
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto ai
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ai:
	e6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e6 {
		goto aj
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e7
	if e7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aj:
	kk = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[79])))
	ar = Fn10127(m, kl)
	a = m.M
	if ar == 0 {
		e = 1
		d = b
		f = 16
		goto a
	}
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[84])))
	aK = Fn10127(m, kn)
	a = m.M
	if aK == 0 {
		aW = 16
		aX = 0
		aY = ar
		goto i
	}
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	e8 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ko
	as = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[99])))
	if as == cq {
		fh = ar
		fi = aK
		goto bs
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e9 + 1
bt:
	aL = m.Env.PyObject_Vectorcall(m, ar, b+52, int32(-2147483647), as)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fa {
		goto ak
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fb
	if fb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ak:
	fc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fc {
		goto al
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fd
	if fd != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto am
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
am:
	if aL != 0 {
		goto bu
	}
	fg = 0
	fh = fg
	fi = fg
bs:
	aZ = 16
	a0 = 0
	a1 = cq
	a2 = fh
	a3 = fi
	goto j
bu:
	W = 0
	fj = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[57])))
	kq = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[98])))
	kr = m.Env.PyDict_SetItem(m, kp, kq, aL)
	a = m.M
	if !(W <= kr) {
		z = 16
		A = W
		B = aL
		C = 0
		goto e
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fk {
		goto an
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fl
	if fl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
an:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[100])))
	t = Fn10127(m, kt)
	a = m.M
	if t == 0 {
		e = 1
		d = b
		f = 17
		goto a
	}
	X = 17
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[101])))
	at = Fn10127(m, kv)
	a = m.M
	if at == 0 {
		z = X
		A = W
		B = t
		C = 0
		goto e
	}
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[73])))
	aM = Fn10127(m, kx)
	a = m.M
	if aM == 0 {
		fm = 0
		Q = X
		R = W
		H = t
		S = fm
		T = at
		U = fm
		goto g
	}
	L = Fn10128(m, at, aM)
	a = m.M
	if L == 0 {
		Q = X
		R = W
		H = t
		S = aM
		T = at
		U = 0
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ao:
	fp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fq
	if fq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[75])))
	ai = Fn10127(m, kz)
	a = m.M
	if ai == 0 {
		cF = X
		cG = W
		cH = t
		cI = 0
		cJ = L
		goto r
	}
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[73])))
	aN = Fn10127(m, kB)
	a = m.M
	if aN == 0 {
		cF = X
		cG = W
		cH = t
		cI = ai
		cJ = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	kC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kC
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aO == 0 {
		Q = X
		R = W
		H = t
		S = ai
		T = aN
		U = L
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fr {
		goto aq
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fs
	if fs != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aq:
	aP = Fn10128(m, ai, aO)
	a = m.M
	if aP == 0 {
		Q = X
		R = aO
		H = t
		S = ai
		T = 0
		U = L
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ft {
		goto ar
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fu
	if fu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ar:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto as
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fw
	if fw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kD
	aQ = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if aQ == 0 {
		Q = X
		R = W
		H = t
		S = 0
		T = aP
		U = L
		goto g
	}
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto at
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fz {
		goto au
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fA
	if fA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
au:
	aR = Fn10128(m, t, aQ)
	a = m.M
	if aR == 0 {
		cr = 0
		Q = X
		R = aQ
		H = t
		S = cr
		T = cr
		U = cr
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fB {
		goto av
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fC
	if fC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aw
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fE
	if fE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aw:
	fF = 0
	fG = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[57])))
	kF = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[102])))
	kG = m.Env.PyDict_SetItem(m, kE, kF, aR)
	a = m.M
	if !(fF <= kG) {
		aW = 17
		aX = fF
		aY = aR
		goto i
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fH {
		goto n
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fI
	if fI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto n
br:
	bH = 20
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		O = bH
		P = Y
		goto f
	}
	cs = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[103])))
	kL = m.G5
	kM = m.Env.PyDict_SetItem(m, D, kK, kL)
	a = m.M
	if kM < cs {
		bO = bH
		bP = Y
		bQ = cs
		bR = D
		goto m
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bO = bH
		bP = Y
		bQ = cs
		bR = D
		goto m
	}
	fJ = 0
	fK = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[104])))
	kO = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[105])))
	kP = m.Env.PyDict_SetItem(m, E, kN, kO)
	a = m.M
	if kP < fJ {
		bN = fJ
		goto o
	}
	fL = 0
	fM = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[103])))
	kR = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[106])))
	kS = m.Env.PyDict_SetItem(m, E, kQ, kR)
	a = m.M
	if kS < fL {
		bN = fL
		goto o
	}
	fN = 0
	fO = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[107])))
	kU = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[108])))
	kV = m.Env.PyDict_SetItem(m, E, kT, kU)
	a = m.M
	if kV < fN {
		bN = fN
		goto o
	}
	ct = 0
	a9 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[109])))
	kX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[110])))
	kY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[57])))
	kZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	Z = Fn10129(m, a9+880624, kW, ct, kX, kY, kZ)
	a = m.M
	if Z == ct {
		bN = ct
		goto o
	}
	k0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	k1 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cu
	fP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(Z)+68)) = D
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fQ + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = E
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fR {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fR + 1
bx:
	fS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fS {
		goto ax
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fT
	if fT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	fU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fU {
		goto ay
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fV
	if fV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	aS = Fn10130(m, Y, b+52, -2147483647, fW)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		goto az
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
az:
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fZ {
		goto aA
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f0
	if f0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	if aS == 0 {
		e = s
		d = b
		f = 20
		goto a
	}
	f1 = 0
	f2 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[57])))
	k3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[109])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aS)
	a = m.M
	if !(f1 <= k4) {
		aW = 20
		aX = f1
		aY = aS
		goto i
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto aB
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aB:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[80])))
	au = Fn10127(m, k6)
	a = m.M
	if au == 0 {
		e = s
		d = b
		f = 25
		goto a
	}
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		bY = b
		bZ = 25
		b0 = au
		goto M
	}
	f5 = 0
	f6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[104])))
	k8 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[113])))
	k9 = m.Env.PyDict_SetItem(m, aa, k7, k8)
	a = m.M
	if k9 < f5 {
		cE = f5
		goto s
	}
	f7 = 0
	f8 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[107])))
	lb = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[113])))
	lc = m.Env.PyDict_SetItem(m, aa, la, lb)
	a = m.M
	if lc < f7 {
		cE = f7
		goto s
	}
	cv = 0
	ba = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[109])))
	le = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[110])))
	lf = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57])))
	lg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[114])))
	av = Fn10129(m, ba+880640, ld, cv, le, lf, lg)
	a = m.M
	if av == cv {
		cE = cv
		goto s
	}
	lh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = aa
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
	if bb == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aT = Fn10130(m, au, b+52, -2147483647, f9)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ga {
		goto aC
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gb
	if gb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aC:
	gc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gc {
		goto aD
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gd
	if gd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aD:
	if aT == 0 {
		e = s
		d = b
		f = 25
		goto a
	}
	ge = 0
	gf = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[57])))
	lj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[109])))
	lk = m.Env.PyDict_SetItem(m, li, lj, aT)
	a = m.M
	if !(ge <= lk) {
		aW = 25
		aX = ge
		aY = aT
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gg {
		goto aE
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gh
	if gh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aE:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		e = s
		d = b
		f = 30
		goto a
	}
	cw = 0
	bI = 30
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[103])))
	ln = m.G5
	lo = m.Env.PyDict_SetItem(m, x, lm, ln)
	a = m.M
	if lo < cw {
		aW = bI
		aX = cw
		aY = x
		goto i
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		aW = bI
		aX = cw
		aY = x
		goto i
	}
	gi = 0
	gj = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[104])))
	lq = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[115])))
	lr = m.Env.PyDict_SetItem(m, y, lp, lq)
	a = m.M
	if lr < gi {
		cD = gi
		goto u
	}
	gk = 0
	gl = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[103])))
	lt = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[106])))
	lu = m.Env.PyDict_SetItem(m, y, ls, lt)
	a = m.M
	if lu < gk {
		cD = gk
		goto u
	}
	gm = 0
	gn = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[107])))
	lw = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[73])))
	lx = m.Env.PyDict_SetItem(m, y, lv, lw)
	a = m.M
	if lx < gm {
		cD = gm
		goto u
	}
	gp = 0
	bc = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[109])))
	lz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[110])))
	lA = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[57])))
	lB = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[116])))
	N = Fn10129(m, bc+880656, ly, gp, lz, lA, lB)
	a = m.M
	if N != 0 {
		goto by
	}
	k = bI
	l = y
	n = 0
	o = x
	p = gp
	goto c
u:
	k = bI
	l = y
	n = cD
	o = x
	p = 0
	goto c
by:
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	lD = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = cx
	gq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < gq {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = gq + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = x
	gr = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gr {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gr + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = y
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gs + 1
bB:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto aF
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	gv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gv {
		goto aG
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gw
	if gw != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	gx = 0
	gy = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[57])))
	lF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[109])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, N)
	a = m.M
	if !(gx <= lG) {
		g = b
		h = 30
		i = gx
		j = N
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto aH
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	cy = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[57])))
	lI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[117])))
	lJ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[118])))
	lK = m.Env.PyDict_SetItem(m, lH, lI, lJ)
	a = m.M
	if !(0 <= lK) {
		e = s
		d = b
		f = 54
		goto a
	}
	cz = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[57])))
	lM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[119])))
	lN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[120])))
	lO = m.Env.PyDict_SetItem(m, lL, lM, lN)
	a = m.M
	if !(0 <= lO) {
		e = s
		d = b
		f = 55
		goto a
	}
	cA = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[57])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[121])))
	lR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[122])))
	lS = m.Env.PyDict_SetItem(m, lP, lQ, lR)
	a = m.M
	if !(0 <= lS) {
		e = s
		d = b
		f = 56
		goto a
	}
	cB = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[57])))
	lU = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[123])))
	lV = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[124])))
	lW = m.Env.PyDict_SetItem(m, lT, lU, lV)
	a = m.M
	if !(0 <= lW) {
		e = s
		d = b
		f = 57
		goto a
	}
	gB = 0
	cC = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[60])))
	gC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[125])))
	lY = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[110])))
	c = Fn10131(m, gB, lX, gC, gC, lY)
	a = m.M
	if c == 0 {
		e = s
		d = b
		f = 60
		goto a
	}
	bJ = 61
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		g = b
		h = bJ
		i = gB
		j = c
		goto b
	}
	gD = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[126])))
	l1 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[113])))
	l2 = m.Env.PyDict_SetItem(m, F, lZ, l1)
	a = m.M
	if !(0 <= l2) {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	gE = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[103])))
	l4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[106])))
	l5 = m.Env.PyDict_SetItem(m, F, l3, l4)
	a = m.M
	if !(0 <= l5) {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	bd = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[110])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[128])))
	ab = Fn10129(m, bd+880672, l6, 0, l7, l8, l9)
	a = m.M
	if ab == 0 {
		g = b
		h = bJ
		i = F
		j = c
		goto b
	}
	ma = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = F
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be + 1
	if be == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mc = m.G9
	md = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[129])))
	if mb != mc {
		goto bC
	}
	me = m.Env.PyDict_SetItem(m, c, gF, ab)
	a = m.M
	gG = me
bD:
	gH = 0
	if gH <= gG {
		goto bE
	}
	k = 61
	l = gH
	n = c
	o = ab
	p = 0
	goto c
bC:
	mf = m.Env.PyObject_SetItem(m, c, gF, ab)
	a = m.M
	gG = mf
	goto bD
bE:
	gI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gI {
		goto aI
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gJ
	if gJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aI:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		g = b
		h = 128
		i = 0
		j = c
		goto b
	}
	gK = 0
	bK = 128
	gL = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[130])))
	mh = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[73])))
	mi = m.Env.PyDict_SetItem(m, u, mg, mh)
	a = m.M
	if !(gK <= mi) {
		k = bK
		l = gK
		n = c
		o = u
		p = 0
		goto c
	}
	gM = 0
	gN = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[131])))
	mk = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[73])))
	ml = m.Env.PyDict_SetItem(m, u, mj, mk)
	a = m.M
	if !(gM <= ml) {
		k = bK
		l = gM
		n = c
		o = u
		p = 0
		goto c
	}
	gO = 0
	gP = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[107])))
	mn = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[90])))
	mo = m.Env.PyDict_SetItem(m, u, mm, mn)
	a = m.M
	if !(gO <= mo) {
		k = bK
		l = gO
		n = c
		o = u
		p = 0
		goto c
	}
	gQ = 0
	bf = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[132])))
	mq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[110])))
	mr = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	ms = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[133])))
	ac = Fn10129(m, bf+880688, mp, gQ, mq, mr, ms)
	a = m.M
	if ac == 0 {
		k = bK
		l = 0
		n = c
		o = u
		p = gQ
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = u
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	if bg == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = m.G9
	mw = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[134])))
	if mu != mv {
		goto bF
	}
	mx = m.Env.PyDict_SetItem(m, c, gR, ac)
	a = m.M
	gS = mx
bG:
	if 0 <= gS {
		goto bH
	}
	g = b
	h = 128
	i = ac
	j = c
	goto b
bF:
	my = m.Env.PyObject_SetItem(m, c, gR, ac)
	a = m.M
	gS = my
	goto bG
bH:
	gT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gT {
		goto aJ
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gU
	if gU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	bh = 132
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		g = b
		h = bh
		i = 0
		j = c
		goto b
	}
	gV = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[130])))
	mA = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[73])))
	mB = m.Env.PyDict_SetItem(m, v, mz, mA)
	a = m.M
	if mB < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	gW = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[131])))
	mD = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[73])))
	mE = m.Env.PyDict_SetItem(m, v, mC, mD)
	a = m.M
	if mE < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	gX = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[107])))
	mG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[73])))
	mH = m.Env.PyDict_SetItem(m, v, mF, mG)
	a = m.M
	if mH < 0 {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	bi = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[135])))
	gY = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[110])))
	mK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[57])))
	mL = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[136])))
	ad = Fn10129(m, bi+880704, mI, gY, mJ, mK, mL)
	a = m.M
	if ad == gY {
		g = b
		h = bh
		i = v
		j = c
		goto b
	}
	mM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = v
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bj {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj + 1
	if bj == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mO = m.G9
	mP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[137])))
	if mN != mO {
		goto bI
	}
	mQ = m.Env.PyDict_SetItem(m, c, gZ, ad)
	a = m.M
	g0 = mQ
bJ:
	g1 = 0
	if g1 <= g0 {
		goto bK
	}
	k = 132
	l = g1
	n = c
	o = ad
	p = 0
	goto c
bI:
	mR = m.Env.PyObject_SetItem(m, c, gZ, ad)
	a = m.M
	g0 = mR
	goto bJ
bK:
	g2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g2 {
		goto aK
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g3
	if g3 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		g = b
		h = 136
		i = 0
		j = c
		goto b
	}
	g4 = 0
	bL = 136
	g5 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[130])))
	mT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[138])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if !(g4 <= mU) {
		k = bL
		l = g4
		n = c
		o = w
		p = 0
		goto c
	}
	g6 = 0
	g7 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[131])))
	mW = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[139])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(g6 <= mX) {
		k = bL
		l = g6
		n = c
		o = w
		p = 0
		goto c
	}
	g8 = 0
	g9 = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[107])))
	mZ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[139])))
	m0 = m.Env.PyDict_SetItem(m, w, mY, mZ)
	a = m.M
	if !(g8 <= m0) {
		k = bL
		l = g8
		n = c
		o = w
		p = 0
		goto c
	}
	ha = 0
	bk = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[140])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[110])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[57])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	ae = Fn10129(m, bk+880720, m1, ha, m2, m3, m4)
	a = m.M
	if ae == 0 {
		k = bL
		l = 0
		n = c
		o = w
		p = ha
		goto c
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
	if bl == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m7 = m.G9
	m8 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[142])))
	if m6 != m7 {
		goto bL
	}
	m9 = m.Env.PyDict_SetItem(m, c, hb, ae)
	a = m.M
	hc = m9
bM:
	if 0 <= hc {
		goto bN
	}
	g = b
	h = 136
	i = ae
	j = c
	goto b
bL:
	na = m.Env.PyObject_SetItem(m, c, hb, ae)
	a = m.M
	hc = na
	goto bM
bN:
	hd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hd {
		goto aL
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = he
	if he != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	bM = 179
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		g = b
		h = bM
		i = 0
		j = c
		goto b
	}
	hf = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[143])))
	nc = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[90])))
	nd = m.Env.PyDict_SetItem(m, G, nb, nc)
	a = m.M
	if nd < 0 {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	hg = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[107])))
	nf = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[73])))
	ng = m.Env.PyDict_SetItem(m, G, ne, nf)
	a = m.M
	if ng < 0 {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	bm = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[144])))
	hh = 0
	ni = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	nk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[145])))
	af = Fn10129(m, bm+880736, nh, hh, ni, nj, nk)
	a = m.M
	if af == hh {
		g = b
		h = bM
		i = G
		j = c
		goto b
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = G
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bn + 1
	if bn == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
z:
	nm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nn = m.G9
	no = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[146])))
	if nm != nn {
		goto bO
	}
	np = m.Env.PyDict_SetItem(m, c, hi, af)
	a = m.M
	hj = np
bP:
	hk = 0
	if hk <= hj {
		goto bQ
	}
	k = 179
	l = hk
	n = c
	o = af
	p = 0
	goto c
bO:
	nq = m.Env.PyObject_SetItem(m, c, hi, af)
	a = m.M
	hj = nq
	goto bP
bQ:
	hl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hl {
		goto aM
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hm
	if hm != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		g = b
		h = 208
		i = 0
		j = c
		goto b
	}
	hn = 0
	aU = 208
	ho = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[147])))
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[139])))
	nt = m.Env.PyDict_SetItem(m, q, nr, ns)
	a = m.M
	if !(hn <= nt) {
		k = aU
		l = hn
		n = c
		o = q
		p = 0
		goto c
	}
	hp = 0
	hq = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[148])))
	nv = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[149])))
	nw = m.Env.PyDict_SetItem(m, q, nu, nv)
	a = m.M
	if !(hp <= nw) {
		k = aU
		l = hp
		n = c
		o = q
		p = 0
		goto c
	}
	hr = 0
	hs = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[150])))
	ny = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[149])))
	nz = m.Env.PyDict_SetItem(m, q, nx, ny)
	a = m.M
	if !(hr <= nz) {
		k = aU
		l = hr
		n = c
		o = q
		p = 0
		goto c
	}
	ht = 0
	hu = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[103])))
	nB = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[106])))
	nC = m.Env.PyDict_SetItem(m, q, nA, nB)
	a = m.M
	if !(ht <= nC) {
		k = aU
		l = ht
		n = c
		o = q
		p = 0
		goto c
	}
	hv = 0
	hw = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[107])))
	nE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[105])))
	nF = m.Env.PyDict_SetItem(m, q, nD, nE)
	a = m.M
	if !(hv <= nF) {
		k = aU
		l = hv
		n = c
		o = q
		p = 0
		goto c
	}
	hx = 0
	bo = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[151])))
	nH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[110])))
	nI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[57])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
	ag = Fn10129(m, bo+880752, nG, hx, nH, nI, nJ)
	a = m.M
	if ag == 0 {
		k = aU
		l = 0
		n = c
		o = q
		p = hx
		goto c
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = q
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp + 1
	if bp == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nM = m.G9
	nN = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[91])))
	if nL != nM {
		goto bR
	}
	nO = m.Env.PyDict_SetItem(m, c, hy, ag)
	a = m.M
	hz = nO
bS:
	if 0 <= hz {
		goto bT
	}
	g = b
	h = 208
	i = ag
	j = c
	goto b
bR:
	nP = m.Env.PyObject_SetItem(m, c, hy, ag)
	a = m.M
	hz = nP
	goto bS
bT:
	hA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hA {
		goto aN
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hB
	if hB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aN:
	hC = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[60])))
	nR = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[125])))
	hD = 60
	nS = m.G8
	aw = Fn10132(m, nS, nR, nQ, c)
	a = m.M
	if aw == 0 {
		g = b
		h = hD
		i = 0
		j = c
		goto b
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	hE = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[57])))
	nV = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[125])))
	nW = m.Env.PyDict_SetItem(m, nU, nV, aw)
	a = m.M
	if nW < 0 {
		g = b
		h = hD
		i = aw
		j = c
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto aO
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aO:
	hH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hH {
		goto aP
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hI
	if hI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto d
	}
	hJ = 0
	hK = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[57])))
	nY = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[153])))
	nZ = m.Env.PyDict_SetItem(m, nX, nY, aV)
	a = m.M
	if !(hJ <= nZ) {
		g = b
		h = 1
		i = hJ
		j = aV
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hL {
		ah = b
		goto h
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hM
	if hM != 0 {
		ah = b
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ah = b
	goto h
aU:
	n7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n7 != 0 {
		ah = d
		goto h
	}
	n8 = m.G1
	n9 = m.G3
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	m.Env.PyErr_SetString(m, oa, n8+35967)
	a = m.M
	ah = d
	goto h
aW:
	ia = 0
	goto aX
}
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eX, lW, b, du, cM, eY, dv, eZ, dw, e0, dx, e1, dy, e2, dz, e3 int32
	var dA, lX, lY, dB, e4, dC, e5, dD, e6, dE, e7, dF, e8, cN, lZ, l4 int32
	var l5, dG, l6, l7, e9, dH, fa, dI, l8, fb, fc, dJ, a6, a7, l9, ma int32
	var mb, mc, fd, fe, cO, aq, dK, dL, ff, j, fg, md, fh, fi, a8, me int32
	var mf, fj, fk, fl, fm, fn, g, fo, fp, mg, fq, mh, fr, mi, mj, au int32
	var fs, ft, fu, fv, fw, mk, ml, cP, z, mm, mn, mo, mp, mq, mr, fx int32
	var fy, dM, ms, mt, fz, mu, mv, dN, mw, mx, fA, my, fB, mz, mA, mB int32
	var mC, k, dO, cQ, bC, fC, fD, fE, mD, dP, mE, bD, fF, fG, mF, mG int32
	var mH, fH, A, mI, mJ, mK, mL, fI, fJ, fK, fL, fM, fN, dQ, fO, fP int32
	var fQ, mM, mN, dR, mO, mP, fR, mQ, mR, dS, mS, mT, fS, mU, fT, mV int32
	var mW, mX, mY, bE, fU, fV, mZ, fW, fX, fY, fZ, c, f0, m0, m1, m2 int32
	var m3, m4, f1, f2, m5, dT, m6, bF, f3, f4, m7, m8, m9, f5, f6, na int32
	var dU, nb, bG, f7, f8, nc, nd, ne, f9, cR, dV, h, dW, ga, e, gb int32
	var gc, gd, ge, dX, gf, bH, nf, cS, ng, nh, cT, gg, dY, ni, f, gh int32
	var dZ, nj, nk, nl, d, gi, nm, nn, gj, gk, gl, no, d0, np, bI, gm int32
	var gn, nq, nr, ns, gp, E, nt, gq, nu, gr, nv, nw, av, a9, nx, ny int32
	var d1, d2, gs, gt, gu, gv, aw, ba, gw, gx, nz, nA, nB, ax, gy, F int32
	var gz, gA, gB, gC, gD, gE, gF, gG, d3, gH, gI, gJ, cU, X, cV, gK int32
	var gL, nC, nD, nE, d4, gM, nF, nG, nH, bJ, nI, nJ, nK, nL, bb, bK int32
	var nM, nN, d5, d6, gN, gO, gP, gQ, gR, bc, gS, bL, gT, ay, gU, gV int32
	var gW, gX, gY, gZ, nO, nP, nQ, g0, nR, nS, g1, g2, g3, g4, g5, nT int32
	var d7, nU, bM, g6, g7, nV, nW, nX, g8, G, nY, g9, nZ, ha, n0, n1 int32
	var az, bd, n2, n3, d8, d9, hb, hc, hd, he, be, hf, aA, hg, n4, n5 int32
	var n6, aB, hh, H, hi, hj, hk, hl, hm, hn, ho, hp, ea, hq, hr, hs int32
	var ht, Y, bf, hu, hv, n7, n8, n9, eb, hw, oa, ob, oc, bN, od, oe int32
	var of, og, bg, bO, oh, oi, ec, ed, hx, hy, hz, hA, hB, ee, hC, bP int32
	var aC, hD, hE, hF, hG, oj, ok, ol, hH, om, on, hI, hJ, hK, hL, aD int32
	var ef, oo, op, Z, oq, or, bh, os, ot, eg, eh, hM, hN, hO, hP, hQ int32
	var bi, hR, cW, ou, ov, ow, aE, hS, I, hT, hU, hV, hW, hX, hY, ei int32
	var hZ, h0, h1, h2, aa, cX, h3, h4, ox, oy, oz, h5, h6, oA, oB, oC int32
	var ej, bQ, oD, oE, oF, oG, bj, bR, oH, oI, ek, el, h7, h8, h9, ia int32
	var bS, em, ib, ic, aF, id, ie, ig, ih, oJ, oK, oL, ii, oM, oN, ij int32
	var ik, il, im, ab, en, oO, oP, ac, oQ, oR, bk, oS, oT, eo, ep, in int32
	var io, ip, iq, bl, ir, is, cY, oU, oV, oW, aG, it, x, iu, iv, iw int32
	var ix, iy, iz, eq, iA, iB, iC, cZ, B, iD, iE, oX, oY, oZ, iF, iG int32
	var o0, o1, o2, er, bT, o3, o4, o5, o6, bm, bU, o7, o8, es, et, iH int32
	var iI, iJ, iK, iL, eu, iM, bV, aH, iN, iO, iP, iQ, o9, pa, pb, iR int32
	var pc, pd, iS, iT, iU, iV, c0, ev, i, ew, iW, iX, n, iY, iZ, C int32
	var ex, pe, pf, pg, v, c1, c2, c3, ey, i0, ph, pi, i1, i2, pj, pk int32
	var ar, pl, i3, pm, i4, pn, po, aI, i5, i6, i7, pp, pq, aJ, i8, i9 int32
	var pr, ps, pt, ja, pu, pv, jb, jc, jd, je, pw, px, aK, jf, py, pz int32
	var pA, jg, pB, pC, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, pD, pE int32
	var l, bW, jr, js, jt, ju, jv, jw, pF, pG, y, ez, jx, pH, pI, J int32
	var pJ, jy, pK, jz, pL, pM, ad, jA, pN, jB, pO, jC, pP, pQ, bn, bX int32
	var jD, jE, pR, pS, eA, eB, jF, jG, jH, jI, bY, jJ, eC, jK, aL, jL int32
	var jM, jN, jO, eD, eE, ae, jP, jQ, pT, pU, pV, pW, pX, pY, pZ, jR int32
	var p0, jS, eF, p1, p2, eG, eH, jT, jU, jV, jW, eI, jX, jY, bZ, aM int32
	var jZ, j0, j1, j2, j3, j4, p3, j5, p4, j6, p5, p6, j7, j8, aN, j9 int32
	var ka, kb, kc, kd, p7, p8, p9, as, ke, kf, kg, kh, ki, kj, eJ, kk int32
	var kl, km, kn, ko, kp, eK, eL, eM, eN, kq, kr, ks, kt, ku, kv, eO int32
	var c4, kw, kx, ky, kz, kA, kB, kC, kD, c5, kE, eP, kF, kG, kH, kI int32
	var b0, b1, b2, b3, kJ, kK, o, p, q, r, s, t, u, eQ, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, kL, kM, kN, bo, D, K, L, N int32
	var O, P, Q, R, S, T, U, V, kO, kP, eR, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, kQ, kR, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, kS int32
	var kT, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, kU, kV, aO, aP, cD, aQ, cE int32
	var cF, dh, aR, cG, aS, aT, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, ap, qa, qb, eS, eT, la, lb, lc, ld, cH, le, lf int32
	var bB, qc, qd, lg, cI, lh, li, lj, lk, di, ll, lm, W, ln, lo, lp int32
	var lq, eU, eV, eW, lr, aU, aV, aW, aX, aY, ls, lt, aZ, a0, a1, a2 int32
	var lu, lv, a3, a4, lw, at, w, a5, lx, ly, dj, lz, lA, dk, lB, lC int32
	var dl, lD, lE, dm, lF, lG, dn, lH, lI, cJ, do, qe, qf, qg, dp, lJ int32
	var lK, dq, lL, lM, dr, lN, lO, ds, lP, lQ, dt, lR, lS, lT, cK, cL int32
	var lU, qh, qi, qj, lV int64
	_, _, _ = l5, me, qg
	eX = 0
	lW = m.G0
	b = lW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eX
	lU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lU
	du = m.G1
	qh = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(du)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qj
	if l3 == eX {
		goto Z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cM < 0 {
		goto j
	}
	if cM == 0 {
		goto Z
	}
	eY = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	cN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN + 27185
	lZ = m.G10
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_Format(m, l4, cN+122245, b)
	a = m.M
k:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dq == 0 {
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lL {
		goto p
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lM
	if lM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
p:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dr == 0 {
		goto q
	}
	lN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lN {
		goto q
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lO
	if lO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
q:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ds == 0 {
		goto r
	}
	lP = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lP {
		goto r
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lQ
	if lQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
r:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dt == 0 {
		goto s
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lR {
		goto s
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lS
	if lS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
s:
	lT = m.G1
	Fn10133(m, lT+51254, 208, lT+2413)
	a = m.M
	cK = 0
	cL = b
l:
	m.G0 = cL + 128
	return cK
j:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dp == 0 {
		goto k
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lJ {
		goto k
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lK
	if lK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do + 51324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = do + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = do + 27185
	qe = m.G10
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, do+122245, b+32)
	a = m.M
	goto j
bI:
	cJ = a7 + 2
	goto g
bJ:
	cJ = a7 + 3
	goto g
m:
	fe = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[157])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fg = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[158])))
	if fg < 1 {
		goto ae
	}
	md = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	if md != 20 {
		goto ae
	}
	fh = m.G1
	fi = fg + -1
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[158]))) = fi
	a8 = *(*int32)(unsafe.Add(a, uint32(fh+998084+fi<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = 0
	lV = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = lV
	*(*int64)(unsafe.Add(a, uint32(a8))) = lV
	me = m.Env.PyObject_Init(m, a8, cO)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	g = a8
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dL
	fo = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < fo {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = fo + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dK
	fp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < fp {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = fp + 1
bM:
	mg = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[159])))
	mh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if fr == 0 {
		goto bN
	}
	mi = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, j, fq)
	a = m.M
	au = mi
bO:
	if au != 0 {
		goto bP
	}
	a3 = 209
	a4 = g
e:
	lw = m.G1
	Fn10133(m, lw+51254, a3, lw+2413)
	a = m.M
	at = 0
	w = b
	a5 = a4
n:
	lx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < lx {
		goto af
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ly
	if ly != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if dj == 0 {
		goto t
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lz {
		goto t
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lA
	if lA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
t:
	dk = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if dk == 0 {
		goto u
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lB {
		goto u
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lC
	if lC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
u:
	dl = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if dl == 0 {
		goto v
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lD {
		goto v
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lE
	if lE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
v:
	dm = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if dm == 0 {
		goto w
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lF {
		goto w
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lG
	if lG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
w:
	dn = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if dn == 0 {
		cK = at
		cL = w
		goto l
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lH {
		cK = at
		cL = w
		goto l
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lI
	if lI != 0 {
		cK = at
		cL = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	cK = at
	cL = w
	goto l
ag:
	e9 = (1 - l2) & 3
	if e9 == 0 {
		dJ = l2
		goto bQ
	}
	dH = b + 96 + l2<<2
	fa = e9
	dI = l2
bR:
	l8 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if l8 == 0 {
		cJ = dI
		goto g
	}
	fb = dI + 1
	fc = fa + -1
	if fc != 0 {
		dH = dH + 4
		fa = fc
		dI = fb
		goto bR
	}
	dJ = fb
bQ:
	if uint32(l2+-2) < 3 {
		goto m
	}
	a6 = b + 96 + dJ<<2
	a7 = dJ
bS:
	l9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if l9 == 0 {
		cJ = a7
		goto g
	}
	ma = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if ma != 0 {
		goto bT
	}
	cJ = a7 + 1
	goto g
bF:
	dG = 0
	l6 = m.G1
	l7 = Fn10199(m, l3, eY, b+64, dG, b+96, l2, cM, l6+51324, dG)
	a = m.M
	if l7 < dG {
		goto j
	}
	goto ag
Z:
	if l2 != 5 {
		goto bH
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < e4 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = e4 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < e5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = e5 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e6 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < e7 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = e7 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < e8 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = e8 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dF
	goto m
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < e3 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = e3 + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = 0
	lX = m.G1
	lY = Fn10199(m, l3, eY, b+64, dA, b+96, l2, cM, lX+51324, dA)
	a = m.M
	if lY < dA {
		goto j
	}
	if 4 < uint32(l2) {
		goto m
	}
	goto ag
ab:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < e2 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = e2 + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	goto aa
ac:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < e1 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = e1 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	goto ab
ad:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < e0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = e0 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dw
	goto ac
bG:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eZ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dv
	goto ad
bT:
	mb = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	if mb == 0 {
		goto bI
	}
	mc = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if mc == 0 {
		goto bJ
	}
	fd = a7 + 4
	if fd != 5 {
		a6 = a6 + 16
		a7 = fd
		goto bS
	}
	goto m
ae:
	mf = *(*int32)(unsafe.Add(a, uint32(cO)+152))
	fj = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, cO, 0)
	a = m.M
	if fj != 0 {
		g = fj
		goto bK
	}
	fk = 208
	fl = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < fm {
		a3 = fk
		a4 = fl
		goto e
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = fm + 1
	a3 = fk
	a4 = fn
	goto e
bN:
	mj = m.Env.PyObject_GetAttr(m, j, fq)
	a = m.M
	au = mj
	goto bO
bP:
	fs = m.Env.PyObject_Size(m, au)
	a = m.M
	if fs != -1 {
		goto b4
	}
	ft = 0
	fK = au
	fL = ft
	fM = 209
	fN = ft
b5:
	dQ = 0
	o = fK
	p = dQ
	q = fL
	r = fM
	s = fN
	t = dQ
	u = dQ
a:
	eQ = 0
	af = o
	ag = eQ
	ah = eQ
	ai = p
	aj = q
	ak = r
	al = s
	am = t
	an = u
	ao = eQ
c:
	kL = 0
	D = af
	K = ag
	L = kL
	N = ah
	O = ai
	P = aj
	Q = ak
	R = al
	S = am
	T = an
	U = ao
	V = kL
d:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto ah
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	eR = 0
	if R == eR {
		cg = K
		ch = L
		ci = N
		cj = O
		ck = P
		cl = Q
		cm = S
		cn = T
		co = eR
		cp = U
		cq = V
		goto x
	}
	b4 = K
	b5 = L
	b6 = N
	b7 = O
	b8 = P
	b9 = Q
	ca = R
	cb = S
	cc = T
	cd = eR
	ce = U
	cf = V
ai:
	kQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kQ {
		cg = b4
		ch = b5
		ci = b6
		cj = b7
		ck = b8
		cl = b9
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		goto x
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kR
	if kR != 0 {
		cg = b4
		ch = b5
		ci = b6
		cj = b7
		ck = b8
		cl = b9
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cg = b4
	ch = b5
	ci = b6
	cj = b7
	ck = b8
	cl = b9
	cm = cb
	cn = cc
	co = cd
	cp = ce
	cq = cf
x:
	if cj == 0 {
		cr = cg
		cs = ch
		ct = b
		cu = ci
		cv = g
		cw = ck
		cx = cl
		cy = cm
		cz = cn
		cA = co
		cB = cp
		cC = cq
		goto y
	}
	c6 = cg
	c7 = ch
	c8 = ci
	c9 = cj
	da = ck
	db = cl
	dc = cm
	dd = cn
	de = co
	df = cp
	dg = cq
b6:
	kS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kS {
		cr = c6
		cs = c7
		ct = b
		cu = c8
		cv = g
		cw = da
		cx = db
		cy = dc
		cz = dd
		cA = de
		cB = df
		cC = dg
		goto y
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kT
	if kT != 0 {
		cr = c6
		cs = c7
		ct = b
		cu = c8
		cv = g
		cw = da
		cx = db
		cy = dc
		cz = dd
		cA = de
		cB = df
		cC = dg
		goto y
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	cr = c6
	cs = c7
	ct = b
	cu = c8
	cv = g
	cw = da
	cx = db
	cy = dc
	cz = dd
	cA = de
	cB = df
	cC = dg
y:
	if cy == 0 {
		aO = cr
		aP = cs
		cD = ct
		aQ = cu
		cE = cv
		cF = cw
		dh = cx
		aR = cz
		cG = cA
		aS = cB
		aT = cC
		goto z
	}
	bp = cr
	bq = cs
	br = ct
	bs = cu
	bt = cv
	bu = cw
	bv = cx
	bw = cy
	bx = cz
	by = cA
	bz = cB
	bA = cC
A:
	kU = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kU {
		aO = bp
		aP = bq
		cD = br
		aQ = bs
		cE = bt
		cF = bu
		dh = bv
		aR = bx
		cG = by
		aS = bz
		aT = bA
		goto z
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kV
	if kV != 0 {
		aO = bp
		aP = bq
		cD = br
		aQ = bs
		cE = bt
		cF = bu
		dh = bv
		aR = bx
		cG = by
		aS = bz
		aT = bA
		goto z
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aO = bp
	aP = bq
	cD = br
	aQ = bs
	cE = bt
	cF = bu
	dh = bv
	aR = bx
	cG = by
	aS = bz
	aT = bA
z:
	if aR == 0 {
		goto B
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kW {
		goto B
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kX
	if kX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	if aS == 0 {
		goto C
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kY {
		goto C
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kZ
	if kZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	if aO == 0 {
		goto D
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < k0 {
		goto D
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = k1
	if k1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
D:
	if aQ == 0 {
		goto E
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < k2 {
		goto E
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k3
	if k3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if aP == 0 {
		goto F
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < k4 {
		goto F
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = k5
	if k5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
F:
	if aT == 0 {
		goto G
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < k6 {
		goto G
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = k7
	if k7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	k8 = m.G1
	Fn10133(m, k8+51254, dh, k8+2413)
	a = m.M
	k9 = 0
	if cF != 0 {
		aU = k9
		aV = cD
		aW = cE
		aX = cF
		aY = cG
		goto h
	}
	aZ = k9
	a0 = cD
	a1 = cE
	a2 = cG
H:
	if a2 == 0 {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	lu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lu {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lv
	if lv != 0 {
		at = aZ
		w = a0
		a5 = a1
		goto n
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	at = aZ
	w = a0
	a5 = a1
	goto n
h:
	ls = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ls {
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aY
		goto H
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lt
	if lt != 0 {
		aZ = aU
		a0 = aV
		a1 = aW
		a2 = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aY
	goto H
I:
	lr = m.G1
	Fn10133(m, lr+51254, eU, lr+2413)
	a = m.M
	aU = 0
	aV = b
	aW = g
	aX = eV
	aY = eW
	goto h
aj:
	eU = lp
	eV = k
	eW = lq
	goto I
ak:
	lp = 214
	lq = 0
	goto aj
b:
	ln = m.G1
	Fn10133(m, ln+51254, W, ln+2413)
	a = m.M
	lo = 0
	aU = lo
	aV = b
	aW = g
	aX = c
	aY = lo
	goto h
J:
	qa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	qb = m.G27
	if qa == qb {
		goto b7
	}
	cH = ap
	le = -2147483647
	lf = b + 68
	bB = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qd
	lg = 0
	cI = Fn10130(m, cH, lf, le, lg)
	a = m.M
	if bB == lg {
		goto K
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lh {
		goto K
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = li
	if li != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	lj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lj {
		goto al
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lk
	if lk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
al:
	di = 221
	if cI == 0 {
		W = di
		goto b
	}
	Fn10214(m, cI, 0)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ll {
		W = di
		goto b
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lm
	if lm != 0 {
		W = di
		goto b
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	W = di
	goto b
am:
	bo = 0
	D = f
	K = bo
	L = bo
	N = bo
	O = kM
	P = c
	Q = 226
	R = e
	S = kN
	T = bo
	U = bo
	V = bo
	goto d
an:
	fP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fP {
		goto ao
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fQ
	if fQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	if fO == 0 {
		goto b9
	}
	c = k
f:
	f0 = 220
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[147])))
	m2 = m.Env.PyObject_HasAttrWithError(m, c, m1)
	a = m.M
	switch m2 + 1 {
	case 0:
		W = f0
		goto b
	case 1:
		goto ca
	default:
	}
cb:
	f2 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[57])))
	dT = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[88])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, m5, dT, m6)
	a = m.M
	if bF == 0 {
		goto cc
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f3 {
		ap = bF
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f3 + 1
	ap = bF
	goto J
b4:
	fu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fu {
		goto ap
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = fs
	fw = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[110])))
	ml = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[161])))
	cP = 211
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		a3 = cP
		a4 = g
		goto e
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[162])))
	mo = m.Env.PyObject_SetItem(m, z, mn, mk)
	a = m.M
	if mo < 0 {
		goto cd
	}
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[163])))
	mr = m.Env.PyObject_SetItem(m, z, mq, ml)
	a = m.M
	if -1 < mr {
		goto ce
	}
cd:
	fx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fx {
		a3 = cP
		a4 = g
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fy
	if fy != 0 {
		a3 = cP
		a4 = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	a3 = cP
	a4 = g
	goto e
ce:
	dM = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[164])))
	mt = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fz = b + 64 | 4
	mu = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[165])))
	mv = m.G8
	dN = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	if mu != dN {
		goto cf
	}
	fA = 24
cg:
	my = m.G8
	fB = *(*int32)(unsafe.Add(a, uint32(my+fA)))
	if fB == 0 {
		goto aq
	}
	mz = m.G8
	mA = m.T0[fB].(func(*base.Module, int32, int32, int32, int32) int32)(m, mz, fz, -2147483645, 0)
	a = m.M
	k = mA
ch:
	dO = 0
	if k != 0 {
		goto ci
	}
	cQ = 0
	o = z
	p = cQ
	q = cQ
	r = 211
	s = cQ
	t = dO
	u = cQ
	goto a
aq:
	mB = m.G8
	mC = m.Env.PyObject_VectorcallDict(m, mB, fz, int32(-2147483645), int32(0))
	a = m.M
	k = mC
	goto ch
cf:
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+85)))
	if mw&8 == 0 {
		goto aq
	}
	mx = *(*int32)(unsafe.Add(a, uint32(dN)+28))
	fA = mx
	goto cg
ci:
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC + 1
	if bC == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	fC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fC {
		goto ar
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fD
	if fD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	fE = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[57])))
	dP = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[72])))
	mE = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, mD, dP, mE)
	a = m.M
	if bD == 0 {
		goto cj
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fF {
		A = bD
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fF + 1
	A = bD
as:
	mI = m.G22
	if A == mI {
		goto at
	}
	mJ = m.G21
	if A == mJ {
		goto at
	}
	mK = m.G5
	if A != mK {
		goto ck
	}
at:
	mL = m.G22
	fO = base.B2i32(A == mL)
	goto an
cj:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cl
	}
	mF = m.G13
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_GivenExceptionMatches(m, fG, mG)
	a = m.M
	if mH == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	fH = Fn10136(m, dP)
	a = m.M
	if fH == 0 {
		goto ak
	}
	A = fH
	goto as
ck:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fI <= fJ {
		fO = fJ
		goto an
	}
	fK = A
	fL = k
	fM = 214
	fN = fI
	goto b5
b9:
	mM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+87)))
	if mN&32 == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	dR = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mP
	fR = b + 64 | 4
	mQ = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[165])))
	mR = m.G8
	dS = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	if mQ != dS {
		goto cn
	}
	fS = 24
co:
	mU = m.G8
	fT = *(*int32)(unsafe.Add(a, uint32(mU+fS)))
	if fT == 0 {
		goto au
	}
	mV = m.G8
	mW = m.T0[fT].(func(*base.Module, int32, int32, int32, int32) int32)(m, mV, fR, -2147483645, 0)
	a = m.M
	bE = mW
cp:
	if bE != 0 {
		goto cq
	}
	lp = 216
	lq = 0
	goto aj
av:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = fZ
	goto f
cm:
	mZ = m.G5
	if aq != mZ {
		goto cr
	}
	c = k
	goto f
au:
	mX = m.G8
	mY = m.Env.PyObject_VectorcallDict(m, mX, fR, int32(-2147483645), int32(0))
	a = m.M
	bE = mY
	goto cp
cn:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+85)))
	if mS&8 == 0 {
		goto au
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dS)+28))
	fS = mT
	goto co
cq:
	fU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fU {
		c = bE
		goto f
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fV
	if fV == 0 {
		fZ = bE
		goto av
	}
	c = bE
	goto f
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fW {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW + 1
cs:
	fX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fX {
		c = aq
		goto f
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fY
	if fY != 0 {
		c = aq
		goto f
	}
	fZ = aq
	goto av
ct:
	f6 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[57])))
	dU = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[90])))
	nb = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, na, dU, nb)
	a = m.M
	if bG == 0 {
		goto cu
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f7 {
		cR = bG
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7 + 1
	cR = bG
aw:
	dV = 226
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h != 0 {
		goto cv
	}
	dW = 0
	o = cR
	p = dW
	q = c
	r = dV
	s = dW
	t = dO
	u = dW
	goto a
ca:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[167])))
	f1 = m.Env.PyObject_HasAttrWithError(m, c, m4)
	a = m.M
	if f1 == 0 {
		goto ct
	}
	if f1 == -1 {
		W = f0
		goto b
	}
	goto cb
cc:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto ax
	}
	m7 = m.G13
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, f4, m8)
	a = m.M
	if m9 != 0 {
		goto cw
	}
	W = 221
	goto b
ax:
	f5 = Fn10136(m, dT)
	a = m.M
	if f5 != 0 {
		ap = f5
		goto J
	}
	W = 221
	goto b
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
cu:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto ay
	}
	nc = m.G13
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, f8, nd)
	a = m.M
	if ne != 0 {
		goto cx
	}
	W = 226
	goto b
ay:
	f9 = Fn10136(m, dU)
	a = m.M
	if f9 != 0 {
		cR = f9
		goto aw
	}
	W = 226
	goto b
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cv:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cR
	ga = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ga + 1
cy:
	e = Fn10244(m, h)
	a = m.M
	if e == 0 {
		gb = 0
		o = h
		p = h
		q = c
		r = dV
		s = gb
		t = dO
		u = gb
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gc {
		goto az
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gd
	if gd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
az:
	ge = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= ge {
		goto cz
	}
	dY = 0
cA:
	ni = m.G8
	if dY != 0 {
		goto cB
	}
	f = ni
cC:
	gh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gh {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gh + 1
cD:
	dZ = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[168])))
	nk = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[169])))
	nl = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[110])))
	d = Fn10131(m, f, e, nj, nk, nl)
	a = m.M
	if d != 0 {
		goto cE
	}
	kM = h
	kN = 0
	goto am
aA:
	kK = 0
	o = f
	p = kK
	q = c
	r = 227
	s = e
	t = d
	u = kK
	goto a
i:
	kJ = 0
	af = f
	ag = kJ
	ah = b0
	ai = b1
	aj = c
	ak = b2
	al = e
	am = d
	an = b3
	ao = kJ
	goto c
aB:
	kI = 0
	b0 = kG
	b1 = kI
	b2 = kH
	b3 = kI
	goto i
M:
	kF = 0
	af = f
	ag = kF
	ah = X
	ai = eP
	aj = c
	ak = a9
	al = e
	am = d
	an = kF
	ao = F
	goto c
o:
	kE = 0
	o = f
	p = kE
	q = c
	r = c5
	s = e
	t = d
	u = kE
	goto a
aC:
	kD = 0
	o = f
	p = kD
	q = c
	r = 234
	s = e
	t = d
	u = kD
	goto a
aD:
	kC = 0
	D = f
	K = kC
	L = kw
	N = kx
	O = ky
	P = c
	Q = kz
	R = e
	S = d
	T = kA
	U = kB
	V = kC
	goto d
N:
	c4 = 0
	D = f
	K = c4
	L = c4
	N = Y
	O = eO
	P = c
	Q = bd
	R = e
	S = d
	T = c4
	U = c4
	V = H
	goto d
aE:
	o = f
	p = ku
	q = c
	r = kv
	s = e
	t = d
	u = 0
	goto a
aF:
	b0 = kr
	b1 = ks
	b2 = kt
	b3 = 0
	goto i
O:
	kq = 0
	af = f
	ag = I
	ah = aa
	ai = eN
	aj = c
	ak = aD
	al = e
	am = d
	an = kq
	ao = kq
	goto c
P:
	D = f
	K = v
	L = eK
	N = eL
	O = eM
	P = c
	Q = 262
	R = e
	S = d
	T = C
	U = n
	V = 0
	goto d
aG:
	kp = 0
	bp = kk
	bq = kl
	br = b
	bs = km
	bt = g
	bu = c
	bv = kn
	bw = y
	bx = kp
	by = l
	bz = kp
	bA = ko
	goto A
aH:
	eJ = 0
	kk = eJ
	kl = eJ
	km = eJ
	kn = ki
	ko = kj
	goto aG
aI:
	kh = 0
	bp = kh
	bq = ke
	br = b
	bs = kf
	bt = g
	bu = c
	bv = eE
	bw = y
	bx = kh
	by = l
	bz = aL
	bA = kg
	goto A
cF:
	p7 = m.G1
	p8 = m.G10
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	m.Env.PyErr_SetString(m, p9, p7+24229)
	a = m.M
	as = 0
	b4 = as
	b5 = as
	b6 = as
	b7 = h
	b8 = c
	b9 = 226
	ca = e
	cb = as
	cc = as
	cd = as
	ce = as
	cf = as
	goto ai
cz:
	dX = e + 16
	gf = ge
	bH = 0
cG:
	nf = *(*int32)(unsafe.Add(a, uint32(dX)))
	cS = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	if bH != 0 {
		goto cH
	}
	cT = cS
aJ:
	gg = gf + -1
	if gg != 0 {
		dX = dX + 4
		gf = gg
		bH = cT
		goto cG
	}
	dY = cT
	goto cA
cH:
	ng = m.Env.PyType_IsSubtype(m, bH, cS)
	a = m.M
	if ng != 0 {
		cT = bH
		goto aJ
	}
	nh = m.Env.PyType_IsSubtype(m, cS, bH)
	a = m.M
	if nh == 0 {
		goto cF
	}
	cT = cS
	goto aJ
cB:
	f = dY
	goto cC
cE:
	if e == h {
		goto cI
	}
	gi = 0
	nm = m.G1
	nn = m.Env.PyDict_SetItemString(m, d, nm+95045, h)
	a = m.M
	if nn < gi {
		o = f
		p = h
		q = c
		r = dV
		s = e
		t = d
		u = gi
		goto a
	}
cI:
	gj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gj {
		goto aK
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gk
	if gk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aK:
	gl = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[57])))
	d0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[82])))
	np = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, no, d0, np)
	a = m.M
	if bI == 0 {
		goto cJ
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gm {
		E = bI
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gm + 1
	E = bI
aL:
	nt = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[170])))
	nu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if gr == 0 {
		goto cK
	}
	nv = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, j, gq)
	a = m.M
	av = nv
cL:
	a9 = 227
	if av == 0 {
		kG = E
		kH = a9
		goto aB
	}
	nx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ny = m.G27
	if nx == ny {
		goto cM
	}
	aw = 0
	ba = E
	gw = -2147483647
	gx = b + 64 | 4
cN:
	nz = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = nz
	nA = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	nB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[171])))
	if ax == 0 {
		gH = aw
		gI = av
		gJ = ba
		goto cO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gy {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gy + 1
cP:
	F = m.Env.PyObject_Vectorcall(m, ba, gx, gw, ax)
	a = m.M
	if aw == 0 {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	gB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gB {
		goto aM
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gC
	if gC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto aN
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gE
	if gE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	gF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gF {
		goto aO
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG
	if gG != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aO:
	if F != 0 {
		goto cQ
	}
	d3 = 0
	gH = d3
	gI = d3
	gJ = d3
cO:
	cU = 0
	D = f
	K = gH
	L = gI
	N = gJ
	O = cU
	P = c
	Q = a9
	R = e
	S = d
	T = cU
	U = cU
	V = cU
	goto d
cJ:
	gn = m.Env.PyErr_Occurred(m)
	a = m.M
	if gn == 0 {
		goto cR
	}
	nq = m.G13
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_GivenExceptionMatches(m, gn, nr)
	a = m.M
	if ns == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	gp = Fn10136(m, d0)
	a = m.M
	if gp == 0 {
		goto aA
	}
	E = gp
	goto aL
cK:
	nw = m.Env.PyObject_GetAttr(m, j, gq)
	a = m.M
	av = nw
	goto cL
cM:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < gs {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = gs + 1
cS:
	gt = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gt {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gt + 1
cT:
	gu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gu {
		goto aP
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gv
	if gv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	aw = d2
	ba = d1
	gw = 2
	gx = b + 64
	goto cN
cQ:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		cV = 0
		af = f
		ag = cV
		ah = cV
		ai = cV
		aj = c
		ak = a9
		al = e
		am = d
		an = cV
		ao = F
		goto c
	}
	gK = 0
	gL = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[172])))
	nD = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[173])))
	nE = m.Env.PyDict_SetItem(m, X, nC, nD)
	a = m.M
	if nE < gK {
		eP = gK
		goto M
	}
	d4 = 0
	gM = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[107])))
	nG = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[173])))
	nH = m.Env.PyDict_SetItem(m, X, nF, nG)
	a = m.M
	if nH < d4 {
		eP = d4
		goto M
	}
	bJ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[174])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[110])))
	nK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	nL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[175])))
	bb = Fn10129(m, bJ+882264, nI, g, nJ, nK, nL)
	a = m.M
	if bb == 0 {
		eP = d4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = X
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK + 1
	if bK == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	nM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nN = m.G27
	if nM == nN {
		goto cU
	}
	gR = b + 68
	bc = 0
	gS = -2147483647
	bL = F
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	gT = 0
	ay = Fn10130(m, bL, gR, gS, gT)
	a = m.M
	if bc == gT {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gU {
		goto S
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gV
	if gV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
S:
	gW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aQ:
	gY = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gY {
		goto aR
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gZ
	if gZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aR:
	if ay == 0 {
		c5 = a9
		goto o
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nP = m.G9
	nQ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[176])))
	if nO != nP {
		goto cW
	}
	nR = m.Env.PyDict_SetItem(m, d, g0, ay)
	a = m.M
	g1 = nR
cX:
	g2 = 0
	if g1 < g2 {
		o = f
		p = ay
		q = c
		r = a9
		s = e
		t = d
		u = g2
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g3 {
		goto aS
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g4
	if g4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aS:
	g5 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[57])))
	d7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[82])))
	nU = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, nT, d7, nU)
	a = m.M
	if bM == 0 {
		goto cY
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g6 {
		G = bM
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6 + 1
	G = bM
aT:
	nY = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[177])))
	nZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if ha == 0 {
		goto cZ
	}
	n0 = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, j, g9)
	a = m.M
	az = n0
c0:
	bd = 234
	if az == 0 {
		kG = G
		kH = bd
		goto aB
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n3 = m.G27
	if n2 == n3 {
		goto c1
	}
	be = G
	hf = b + 64 | 4
	aA = 0
	hg = -2147483647
c2:
	n4 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n4
	n5 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	n6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[171])))
	if aB == 0 {
		hq = az
		hr = be
		hs = aA
		goto c3
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hh + 1
c4:
	H = m.Env.PyObject_Vectorcall(m, be, hf, hg, aB)
	a = m.M
	if aA == 0 {
		goto T
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto T
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hj
	if hj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	hk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hk {
		goto aU
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hl
	if hl != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	hm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hm {
		goto aV
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hn
	if hn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	ho = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ho {
		goto aW
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hp
	if hp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aW:
	if H != 0 {
		goto c5
	}
	ea = 0
	hq = ea
	hr = ea
	hs = ea
c3:
	ht = 0
	kw = hq
	kx = hr
	ky = ht
	kz = bd
	kA = hs
	kB = ht
	goto aD
cU:
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < gN {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = gN + 1
c6:
	gO = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gO {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gO + 1
c7:
	gP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gP {
		goto aX
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gQ
	if gQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	gR = b + 64
	bc = d6
	gS = 2
	bL = d5
	goto cV
cW:
	nS = m.Env.PyObject_SetItem(m, d, g0, ay)
	a = m.M
	g1 = nS
	goto cX
cY:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto c8
	}
	nV = m.G13
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, g7, nW)
	a = m.M
	if nX == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	g8 = Fn10136(m, d7)
	a = m.M
	if g8 == 0 {
		goto aC
	}
	G = g8
	goto aT
cZ:
	n1 = m.Env.PyObject_GetAttr(m, j, g9)
	a = m.M
	az = n1
	goto c0
c1:
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < hb {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = hb + 1
c9:
	hc = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = hc + 1
da:
	hd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hd {
		goto aY
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = he
	if he != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	be = d8
	hf = b + 64
	aA = d9
	hg = 2
	goto c2
c5:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		bf = 0
		D = f
		K = bf
		L = bf
		N = bf
		O = bf
		P = c
		Q = bd
		R = e
		S = d
		T = bf
		U = bf
		V = H
		goto d
	}
	hu = 0
	hv = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[172])))
	n8 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[178])))
	n9 = m.Env.PyDict_SetItem(m, Y, n7, n8)
	a = m.M
	if n9 < hu {
		eO = hu
		goto N
	}
	eb = 0
	hw = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[107])))
	ob = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[178])))
	oc = m.Env.PyDict_SetItem(m, Y, oa, ob)
	a = m.M
	if oc < eb {
		eO = eb
		goto N
	}
	bN = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[179])))
	oe = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[110])))
	of = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[57])))
	og = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[180])))
	bg = Fn10129(m, bN+882280, od, g, oe, of, og)
	a = m.M
	if bg == 0 {
		eO = eb
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = Y
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bO {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO + 1
	if bO == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	oh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oi = m.G27
	if oh == oi {
		goto db
	}
	hB = b + 68
	ee = 0
	hC = -2147483647
	bP = H
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	aC = Fn10130(m, bP, hB, hC, 0)
	a = m.M
	Fn10115(m, ee)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aZ:
	hF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hF {
		goto a0
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hG
	if hG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a0:
	if aC == 0 {
		c5 = bd
		goto o
	}
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G9
	ol = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[181])))
	if oj != ok {
		goto dd
	}
	om = m.Env.PyDict_SetItem(m, d, hH, aC)
	a = m.M
	hI = om
de:
	hJ = 0
	if hI < hJ {
		o = f
		p = aC
		q = c
		r = bd
		s = e
		t = d
		u = hJ
		goto a
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hK {
		goto a1
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hL
	if hL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a1:
	aD = 243
	ef = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[82])))
	Z = Fn10127(m, op)
	a = m.M
	if Z == ef {
		ku = ef
		kv = aD
		goto aE
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[121])))
	bh = Fn10127(m, or)
	a = m.M
	if bh == 0 {
		kr = Z
		ks = ef
		kt = aD
		goto aF
	}
	os = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ot = m.G27
	if os == ot {
		goto df
	}
	hQ = b + 64 | 4
	bi = Z
	hR = -2147483647
	cW = 0
dg:
	ou = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ou
	ov = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ov
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	ow = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[171])))
	if aE == 0 {
		hZ = bh
		h0 = bi
		h1 = cW
		goto dh
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hS {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hS + 1
di:
	I = m.Env.PyObject_Vectorcall(m, bi, hQ, hR, aE)
	a = m.M
	Fn10115(m, cW)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a2:
	hV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hV {
		goto a3
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hW
	if hW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a3:
	hX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hX {
		goto a4
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hY
	if hY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a4:
	if I != 0 {
		goto dj
	}
	ei = 0
	hZ = ei
	h0 = ei
	h1 = ei
dh:
	h2 = 0
	kw = hZ
	kx = h0
	ky = h2
	kz = aD
	kA = h2
	kB = h1
	goto aD
db:
	ec = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < hx {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = hx + 1
dk:
	hy = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hy {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = hy + 1
dl:
	hz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hz {
		goto a5
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hA
	if hA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a5:
	hB = b + 64
	ee = ed
	hC = 2
	bP = ec
	goto dc
dd:
	on = m.Env.PyObject_SetItem(m, d, hH, aC)
	a = m.M
	hI = on
	goto de
df:
	eg = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < hM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = hM + 1
dm:
	hN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hN + 1
dn:
	hO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hO {
		goto a6
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hP
	if hP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a6:
	hQ = b + 64
	bi = eg
	hR = 2
	cW = eh
	goto dg
dj:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		cX = 0
		af = f
		ag = I
		ah = cX
		ai = cX
		aj = c
		ak = aD
		al = e
		am = d
		an = cX
		ao = cX
		goto c
	}
	h3 = 0
	h4 = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[172])))
	oy = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[182])))
	oz = m.Env.PyDict_SetItem(m, aa, ox, oy)
	a = m.M
	if oz < h3 {
		eN = h3
		goto O
	}
	h5 = 0
	h6 = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[107])))
	oB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[105])))
	oC = m.Env.PyDict_SetItem(m, aa, oA, oB)
	a = m.M
	if oC < h5 {
		eN = h5
		goto O
	}
	ej = 0
	bQ = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[183])))
	oE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	oF = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[57])))
	oG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[184])))
	bj = Fn10129(m, bQ+882296, oD, ej, oE, oF, oG)
	a = m.M
	if bj == ej {
		eN = ej
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = aa
	bR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bR {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR + 1
	if bR == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bR
	if bR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	oH = *(*int32)(unsafe.Add(a, uint32(I)+4))
	oI = m.G27
	if oH == oI {
		goto do
	}
	bS = I
	em = 0
	ib = b + 68
	ic = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	aF = Fn10130(m, bS, ib, ic, 0)
	a = m.M
	Fn10115(m, em)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < id {
		goto a7
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ie
	if ie != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a7:
	ig = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ig {
		goto a8
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ih
	if ih != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a8:
	if aF == 0 {
		c5 = aD
		goto o
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oK = m.G9
	oL = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[185])))
	if oJ != oK {
		goto dq
	}
	oM = m.Env.PyDict_SetItem(m, d, ii, aF)
	a = m.M
	ij = oM
dr:
	ik = 0
	if ij < ik {
		o = f
		p = aF
		q = c
		r = aD
		s = e
		t = d
		u = ik
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < il {
		goto a9
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = im
	if im != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	ab = 252
	en = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[82])))
	ac = Fn10127(m, oP)
	a = m.M
	if ac == en {
		ku = en
		kv = ab
		goto aE
	}
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[123])))
	bk = Fn10127(m, oR)
	a = m.M
	if bk == 0 {
		kr = ac
		ks = en
		kt = ab
		goto aF
	}
	oS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oT = m.G27
	if oS == oT {
		goto ds
	}
	bl = ac
	ir = b + 64 | 4
	is = -2147483647
	cY = 0
dt:
	oU = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = oU
	oV = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oV
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	oW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[171])))
	if aG == 0 {
		iA = bk
		iB = bl
		iC = cY
		goto du
	}
	it = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < it {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = it + 1
dv:
	x = m.Env.PyObject_Vectorcall(m, bl, ir, is, aG)
	a = m.M
	Fn10115(m, cY)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto ba
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ba:
	iw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iw {
		goto bb
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ix
	if ix != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	iy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iy {
		goto bc
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iz
	if iz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bc:
	if x != 0 {
		goto dw
	}
	eq = 0
	iA = eq
	iB = eq
	iC = eq
du:
	cZ = 0
	D = f
	K = cZ
	L = iA
	N = iB
	O = cZ
	P = c
	Q = ab
	R = e
	S = d
	T = cZ
	U = cZ
	V = iC
	goto d
do:
	ek = *(*int32)(unsafe.Add(a, uint32(I)+8))
	el = *(*int32)(unsafe.Add(a, uint32(I)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < h7 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = h7 + 1
dx:
	h8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < h8 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = h8 + 1
dy:
	h9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h9 {
		goto bd
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ia
	if ia != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bd:
	bS = ek
	em = el
	ib = b + 64
	ic = 2
	goto dp
dq:
	oN = m.Env.PyObject_SetItem(m, d, ii, aF)
	a = m.M
	ij = oN
	goto dr
ds:
	eo = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	in = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < in {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = in + 1
dz:
	io = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < io {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = io + 1
dA:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto be
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
be:
	bl = eo
	ir = b + 64
	is = 2
	cY = ep
	goto dt
dw:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		o = f
		p = 0
		q = c
		r = ab
		s = e
		t = d
		u = x
		goto a
	}
	iD = 0
	iE = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[172])))
	oY = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[182])))
	oZ = m.Env.PyDict_SetItem(m, B, oX, oY)
	a = m.M
	if oZ < iD {
		b0 = B
		b1 = iD
		b2 = ab
		b3 = x
		goto i
	}
	iF = 0
	iG = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[107])))
	o1 = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[105])))
	o2 = m.Env.PyDict_SetItem(m, B, o0, o1)
	a = m.M
	if o2 < iF {
		b0 = B
		b1 = iF
		b2 = ab
		b3 = x
		goto i
	}
	er = 0
	bT = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[186])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[110])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[57])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[187])))
	bm = Fn10129(m, bT+882312, o3, er, o4, o5, o6)
	a = m.M
	if bm == er {
		b0 = B
		b1 = er
		b2 = ab
		b3 = x
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = B
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU + 1
	if bU == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	o7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o8 = m.G27
	if o7 == o8 {
		goto dB
	}
	iL = b + 68
	eu = 0
	iM = -2147483647
	bV = x
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	aH = Fn10130(m, bV, iL, iM, 0)
	a = m.M
	Fn10115(m, eu)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iN {
		goto bf
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iO
	if iO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bf:
	iP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bg:
	if aH == 0 {
		c5 = ab
		goto o
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pa = m.G9
	pb = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[188])))
	if o9 != pa {
		goto dD
	}
	pc = m.Env.PyDict_SetItem(m, d, iR, aH)
	a = m.M
	iS = pc
dE:
	iT = 0
	if iS < iT {
		o = f
		p = aH
		q = c
		r = ab
		s = e
		t = d
		u = iT
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iU {
		goto bh
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iV
	if iV != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bh:
	c0 = 261
	ev = 0
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i != 0 {
		goto dF
	}
	ew = 0
	c1 = ew
	c2 = ew
	c3 = ew
X:
	ey = 0
	D = f
	K = ey
	L = ev
	N = ey
	O = c1
	P = c
	Q = c0
	R = e
	S = d
	T = c2
	U = c3
	V = ey
	goto d
dB:
	es = *(*int32)(unsafe.Add(a, uint32(x)+8))
	et = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iH {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = iH + 1
dG:
	iI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iI {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = iI + 1
dH:
	iJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iJ {
		goto bi
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iK
	if iK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bi:
	iL = b + 64
	eu = et
	iM = 2
	bV = es
	goto dC
dD:
	pd = m.Env.PyObject_SetItem(m, d, iR, aH)
	a = m.M
	iS = pd
	goto dE
dI:
	if n == i {
		goto dJ
	}
	i0 = 0
	ph = m.G1
	pi = m.Env.PyDict_SetItemString(m, v, ph+95045, i)
	a = m.M
	if pi < i0 {
		af = f
		ag = v
		ah = i0
		ai = i
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
dJ:
	i1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i1 {
		goto bj
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i2
	if i2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bj:
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[86])))
	ar = Fn10127(m, pk)
	a = m.M
	if ar != 0 {
		goto dK
	}
	i5 = 0
dL:
	eK = ev
	eL = 0
	eM = i5
	goto P
dF:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iW + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	iX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iX {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iX + 1
dN:
	n = Fn10244(m, i)
	a = m.M
	if n == 0 {
		c1 = i
		c2 = i
		c3 = 0
		goto X
	}
	iY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iY {
		goto bk
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iZ
	if iZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bk:
	C = Fn10245(m, n)
	a = m.M
	if C == 0 {
		c1 = i
		c2 = 0
		c3 = n
		goto X
	}
	ex = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[166])))
	pf = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[189])))
	pg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[110])))
	v = Fn10131(m, C, n, pe, pf, pg)
	a = m.M
	if v != 0 {
		goto dI
	}
	c1 = i
	c2 = C
	c3 = n
	goto X
dO:
	i6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i6 {
		goto bl
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i7
	if i7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bl:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[190])))
	aJ = Fn10246(m, c, pq, aI)
	a = m.M
	if aJ != 0 {
		goto dP
	}
	eK = ev
	eL = aI
	eM = 0
	goto P
dK:
	pl = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[191])))
	pm = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if i4 == 0 {
		goto dQ
	}
	pn = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, ar, i3)
	a = m.M
	aI = pn
dR:
	if aI != 0 {
		goto dO
	}
	i5 = ar
	goto dL
dQ:
	po = m.Env.PyObject_GetAttr(m, ar, i3)
	a = m.M
	aI = po
	goto dR
dP:
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i8 {
		goto bm
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i9
	if i9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bm:
	pr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ps = m.G9
	pt = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[190])))
	if pr != ps {
		goto dS
	}
	pu = m.Env.PyDict_SetItem(m, v, ja, aJ)
	a = m.M
	jb = pu
dT:
	jc = 0
	if jc <= jb {
		goto dU
	}
	eK = 0
	eL = jc
	eM = aJ
	goto P
dS:
	pv = m.Env.PyObject_SetItem(m, v, ja, aJ)
	a = m.M
	jb = pv
	goto dT
dU:
	jd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jd {
		goto bn
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = je
	if je != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bn:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[166])))
	aK = Fn10132(m, C, px, n, v)
	a = m.M
	if aK == 0 {
		jf = 0
		af = f
		ag = v
		ah = jf
		ai = jf
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pz = m.G9
	pA = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[166])))
	if py != pz {
		goto dV
	}
	pB = m.Env.PyDict_SetItem(m, d, jg, aK)
	a = m.M
	jh = pB
dW:
	ji = 0
	if jh < ji {
		af = f
		ag = v
		ah = ji
		ai = aK
		aj = c
		ak = c0
		al = e
		am = d
		an = C
		ao = n
		goto c
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jj {
		goto bo
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jk
	if jk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bo:
	jl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jl {
		goto bp
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jm
	if jm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bp:
	jn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jn {
		goto bq
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jo
	if jo != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bq:
	jp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jp {
		goto br
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jq
	if jq != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
br:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[168])))
	l = Fn10132(m, f, pE, e, d)
	a = m.M
	if l != 0 {
		goto dX
	}
	kM = 0
	kN = d
	goto am
dV:
	pC = m.Env.PyObject_SetItem(m, d, jg, aK)
	a = m.M
	jh = pC
	goto dW
dX:
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
	if bW == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jr {
		goto bs
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = js
	if js != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bs:
	jt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jt {
		goto bt
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ju
	if ju != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bt:
	jv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jv {
		goto bu
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jw
	if jw != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bu:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[91])))
	y = Fn10127(m, pG)
	a = m.M
	if y == 0 {
		eU = 264
		eV = c
		eW = l
		goto I
	}
	ez = 0
	jx = 264
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[94])))
	J = Fn10127(m, pI)
	a = m.M
	if J == ez {
		ki = jx
		kj = ez
		goto aH
	}
	pJ = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[192])))
	pK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jz == 0 {
		goto dY
	}
	pL = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, j, jy)
	a = m.M
	ad = pL
dZ:
	if ad != 0 {
		goto d0
	}
	jA = 0
	kk = J
	kl = jA
	km = jA
	kn = jx
	ko = ez
	goto aG
dY:
	pM = m.Env.PyObject_GetAttr(m, j, jy)
	a = m.M
	ad = pM
	goto dZ
d0:
	pN = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[67])))
	pO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if jC == 0 {
		goto d1
	}
	pP = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, ad, jB)
	a = m.M
	bn = pP
d2:
	if bn != 0 {
		goto d3
	}
	bX = 0
	c6 = J
	c7 = bX
	c8 = bX
	c9 = ad
	da = c
	db = 264
	dc = y
	dd = bX
	de = l
	df = bX
	dg = bX
	goto b6
d1:
	pQ = m.Env.PyObject_GetAttr(m, ad, jB)
	a = m.M
	bn = pQ
	goto d2
d3:
	jD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jD {
		goto bv
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jE
	if jE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bv:
	pR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pS = m.G27
	if pR == pS {
		goto d4
	}
	bY = J
	jJ = b + 68
	eC = 0
	jK = -2147483647
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	aL = Fn10130(m, bY, jJ, jK, 0)
	a = m.M
	Fn10115(m, eC)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jL {
		goto bw
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jM
	if jM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	jN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jN {
		goto bx
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jO
	if jO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bx:
	eD = 0
	eE = 264
	if aL == eD {
		ki = eE
		kj = eD
		goto aH
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto d6
	}
	jP = 0
	ke = jP
	kf = jP
	kg = eD
	goto aI
d4:
	eA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jF {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jF + 1
d7:
	jG = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jG {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jG + 1
d8:
	jH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
by:
	bY = eA
	jJ = b + 64
	eC = eB
	jK = 2
	goto d5
d6:
	jQ = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[193])))
	pV = m.Env.PyDict_SetItem(m, ae, pU, l)
	a = m.M
	if !(jQ <= pV) {
		ke = 0
		kf = ae
		kg = jQ
		goto aI
	}
	pW = m.G5
	if ff != pW {
		goto d9
	}
	pX = m.G1
	pY = m.G10
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	m.Env.PyErr_SetString(m, pZ, pX+61584)
	a = m.M
	jS = 0
ea:
	eF = 0
	bp = ae
	bq = eF
	br = b
	bs = eF
	bt = g
	bu = c
	bv = eE
	bw = y
	bx = eF
	by = l
	bz = aL
	bA = jS
	goto A
eb:
	p1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p2 = m.G27
	if p1 == p2 {
		goto ec
	}
	eI = 0
	jX = -2147483647
	jY = b + 68
	bZ = y
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aM = Fn10130(m, bZ, jY, jX, ae)
	a = m.M
	Fn10115(m, eI)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jZ {
		goto bz
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j0
	if j0 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bz:
	j1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j1 {
		goto bA
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j2
	if j2 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	j3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < j3 {
		goto bB
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j4
	if j4 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bB:
	if aM != 0 {
		goto ee
	}
	eU = 264
	eV = c
	eW = l
	goto I
d9:
	jR = 0
	p0 = Fn10242(m, ae, ff)
	a = m.M
	if jR <= p0 {
		goto eb
	}
	jS = jR
	goto ea
ec:
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jT = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < jT {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = jT + 1
ef:
	jU = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jU {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jU + 1
eg:
	jV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jV {
		goto bC
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jW
	if jW != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	eI = eH
	jX = 2
	jY = b + 64
	bZ = eG
	goto ed
ee:
	p3 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[194])))
	p4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(p4)+76))
	if j6 == 0 {
		goto eh
	}
	p5 = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, j, j5, aM)
	a = m.M
	j7 = p5
ei:
	j8 = 0
	if j8 <= j7 {
		goto ej
	}
	aN = 0
	b4 = aN
	b5 = aN
	b6 = aN
	b7 = aN
	b8 = c
	b9 = 264
	ca = aM
	cb = aN
	cc = aN
	cd = l
	ce = aN
	cf = j8
	goto ai
eh:
	p6 = m.Env.PyObject_SetAttr(m, j, j5, aM)
	a = m.M
	j7 = p6
	goto ei
ej:
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j9 {
		goto bD
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ka
	if ka != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bD:
	kb = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < kc {
		aU = kb
		aV = b
		aW = g
		aX = c
		aY = l
		goto h
	}
	kd = m.G5
	*(*int32)(unsafe.Add(a, uint32(kd))) = kc + 1
	aU = kd
	aV = b
	aW = g
	aX = c
	aY = l
	goto h
b7:
	eS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	la = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < la {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = la + 1
ek:
	lb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lb {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lb + 1
el:
	lc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lc {
		goto bE
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ld
	if ld != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bE:
	cH = eS
	le = 2
	lf = b + 64
	bB = eT
	goto b8
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var as, kV, b, ed, ee, kW, ef, eg, kX, c1, kY, aY, eh, ei, kZ, k0 int32
	var k1, ej, c2, at, k2, ek, k3, el, k4, k5, G, em, en, eo, k6, k7 int32
	var bW, c3, ep, eq, er, es, et, aZ, eu, ev, k8, k9, la, lb, ew, lc int32
	var bX, ex, ey, ez, eA, eB, bY, eC, eD, ld, le, lf, lg, H, c4, lh int32
	var li, bZ, c5, eE, eF, eG, eH, a0, c6, eI, eJ, lj, lk, aI, eK, eL int32
	var c7, b0, eM, eN, ll, lm, b1, eO, eP, eQ, eR, eS, ln, c8, lo, a1 int32
	var eT, eU, lp, lq, lr, ls, lt, eV, j, eW, lu, c9, lv, a2, eX, eY int32
	var lw, lx, ly, eZ, lz, da, lA, e0, e1, au, e2, lB, lC, e3, lD, lE int32
	var lF, ai, lG, e4, a3, e5, e6, e7, lH, db, lI, a4, e8, e9, lJ, lK int32
	var lL, fa, lM, dc, lN, fb, lO, lP, b2, dd, fc, fd, fe, ff, fg, a5 int32
	var fh, fi, fj, lQ, b3, fk, fl, fm, fn, de, fo, fp, df, fq, fr, fs int32
	var lR, lS, a6, o, lT, ft, lU, fu, lV, d, lW, lX, lY, lZ, fv, fw int32
	var fx, fy, fz, av, a7, l8, fA, dg, fB, y, fC, z, D, A, l9, fD int32
	var a8, fE, a9, e, B, C, f, aw, fF, ma, k, fG, fH, h, fI, fJ int32
	var dh, fK, mb, di, mc, ba, fL, fM, md, me, mf, fN, I, mg, mh, b4 int32
	var dj, fO, fP, fQ, fR, fS, bb, fT, fU, fV, mi, b5, fW, fX, fY, fZ int32
	var aJ, f0, J, mj, mk, ml, mm, f1, f2, f3, f4, l, f5, f6, mn, mo int32
	var mp, f7, mq, mr, ms, mt, mu, mv, mw, f8, f9, ga, mx, b6, gb, gc int32
	var gd, my, b7, ge, gf, gg, mz, mA, mB, mC, gh, gi, gj, b8, mD, mE int32
	var K, b9, mF, mG, aK, mH, mI, aL, aM, gk, gl, dk, dl, gm, gn, bc int32
	var ca, ax, cb, gp, aN, gq, gr, gs, gt, gu, gv, gw, mJ, mK, mL, gx int32
	var gy, dm, mM, mN, L, gz, mO, mP, aO, bd, gA, gB, dn, do, gC, gD int32
	var ay, be, cc, cd, gE, az, gF, gG, dp, dq, mQ, mR, N, mS, mT, ce int32
	var cf, gH, gI, gJ, gK, gL, bf, dr, gM, mU, aj, gN, c, gO, gP, gQ int32
	var gR, gS, gT, mV, mW, gU, gV, cg, gW, mX, ds, ch, gX, mY, gY, ci int32
	var gZ, g0, bg, mZ, m0, m1, m2, dt, g1, g2, m3, m4, m5, bh, g3, bi int32
	var g4, bj, g5, bk, bl, bm, g6, g7, n, g8, g9, m6, cj, bn, m7, bo int32
	var m8, bp, m9, ha, na, nb, hb, hc, hd, he, hf, hg, i, ak, g, bq int32
	var nc, nd, ne, nf, ck, hh, hi, hj, ng, nh, ni, nj, nk, nl, nm, hk int32
	var cl, nn, hl, no, np, du, dv, hm, hn, dw, dx, ho, hp, cm, cn, hq int32
	var co, cp, hr, hs, ht, hu, hv, hw, cq, cr, dy, dz, dA, dB, dC, hx int32
	var hy, hz, nq, nr, ns, nt, nu, hA, al, am, dD, aP, aQ, br, bs, bt int32
	var cs, hB, hC, hD, bu, hE, hF, hG, hH, nv, dE, nw, bv, hI, hJ, nx int32
	var ny, nz, hK, dF, aA, nA, hL, nB, hM, nC, nD, O, ct, hN, hO, dG int32
	var nE, hP, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, bw, aB, hQ int32
	var nQ, nR, nS, hR, aR, hS, hT, nT, nU, nV, aS, bx, hU, hV, dH, dI int32
	var hW, hX, an, aC, cu, cv, nW, nX, hY, by, hZ, h0, h1, h2, h3, h4 int32
	var dJ, h5, h6, nY, nZ, aD, n0, dK, aE, n1, h7, dL, h8, dM, h9, n2 int32
	var P, aT, Q, ia, n3, n4, ib, ic, cw, id, n5, ie, dN, ig, ih, bz int32
	var dO, n6, n7, n8, n9, dP, ii, ij, oa, ob, oc, bA, ik, dQ, il, p int32
	var od, dR, aF, im, oe, of, in, io, E, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, dS, og, oh, iD, iE, cx, iF, iG, oi int32
	var iH, iI, iJ, iK, oj, iL, iM, iN, ok, iO, cy, cz, iP, ol, iQ, om int32
	var bB, iR, iS, bC, iT, iU, iV, iW, on, iX, iY, oo, op, oq, ao, ap int32
	var cA, iZ, i0, R, aU, i1, cB, i2, i3, i4, cC, i5, i6, i7, i8, i9 int32
	var ja, jb, or, cD, aG, aq, os, jc, ot, ou, ov, ow, ox, dT, jd, dU int32
	var je, oy, jf, dV, jg, oz, oA, dW, jh, aV, ji, jj, jk, oB, dX, oC int32
	var bD, jl, jm, oD, oE, oF, jn, S, oG, oH, aW, bE, jo, jp, dY, dZ int32
	var jq, jr, aH, cE, cF, cG, oI, oJ, js, bF, cH, jt, ju, jv, jw, jx int32
	var jy, jz, bG, jA, cI, jB, jC, jD, T, d0, oK, jE, jF, jG, d1, jH int32
	var bH, jI, d2, jJ, jK, bI, bJ, jL, jM, jN, cJ, jO, jP, jQ, jR, jS int32
	var jT, aX, cK, cL, oL, oM, cM, jU, jV, jW, jX, jY, jZ, d3, ar, j0 int32
	var cN, j1, j2, j3, j4, bK, j5, j6, q, r, j7, j8, j9, cO, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ka, kb, s, t, u, v, kc, kd, ke int32
	var kf, kg, cP, cQ, cR, cS, cT, cU, F, U, V, w, x, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, cV, kh, ki, cW, kj, kk, cX int32
	var kl, km, kn, ko, kp, kq, cY, kr, ks, kt, cZ, c0, ku, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU int32
	_, _, _, _, _, _, _ = m2, m5, nu, n9, oc, oq, oM
	as = 0
	kV = m.G0
	b = kV - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ee {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ee + 1
bD:
	kW = m.G5
	if l6 == kW {
		goto bE
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ef
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[195])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[196])))
	kY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kX, c1, kY)
	a = m.M
	if aY == ef {
		goto bF
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	at = aY
bH:
	k2 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[197])))
	k3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if el == 0 {
		goto bI
	}
	k4 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, at, ek)
	a = m.M
	G = k4
bJ:
	em = 1002
	if G == 0 {
		kb = em
		goto at
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k7 = m.G27
	if k6 == k7 {
		goto bK
	}
	et = 0
	aZ = G
	eu = b + 100
	ev = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	k8 = m.G23
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k9
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	ew = 0
	lc = Fn11107(m, aZ, eu, ev, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lc
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == ew {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		s = l2
		t = l5
		u = ez
		v = em
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
bE:
	ld = m.G5
	if l2 == ld {
		goto bM
	}
	le = m.G5
	if l1 == le {
		goto bN
	}
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[199])))
	H = Fn11106(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	c4 = 1006
	if H == 0 {
		kb = c4
		goto at
	}
	lh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	li = m.G27
	if lh == li {
		goto bO
	}
	a0 = H
	c6 = 0
	eI = b + 100
	eJ = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lk
	aI = Fn11107(m, a0, eI, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	Fn11087(m, c6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ax:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	if aI == c7 {
		s = l2
		t = l5
		u = c7
		v = c4
		goto b
	}
	b0 = 0
	Fn11156(m, aI, b0, b0, b0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = l2
	t = l5
	u = b0
	v = c4
b:
	kc = s
	kd = t
	ke = u
	kf = 0
	kg = v
bQ:
	cP = kc
	cQ = kd
	cR = ke
	cS = kf
	cT = kg
	cU = 0
p:
	F = 0
	U = cP
	V = cQ
	w = cR
	x = cS
	W = F
	X = cT
	Y = F
	Z = F
	aa = F
	ab = F
	ac = cU
	ad = F
	ae = F
	af = F
	ag = F
	ah = F
c:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cV == 0 {
		goto q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kh {
		goto q
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ki
	if ki != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
q:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cW == 0 {
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kj {
		goto r
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kk
	if kk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cX == 0 {
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kl {
		goto s
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = km
	if km != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kn {
		goto t
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ko
	if ko != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kp {
		goto u
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kq
	if kq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cY == 0 {
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kr {
		goto v
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ks
	if ks != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	kt = m.G1
	Fn11121(m, kt+51307, X, kt+2982)
	a = m.M
	cZ = U
	c0 = V
	ku = 0
	bL = W
	bM = Y
	bN = Z
	bO = aa
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
bR:
	if bV == 0 {
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		goto w
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
w:
	if bU == 0 {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto x
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ky
	if ky != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto z
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kC
	if kC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kD {
		goto A
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kE
	if kE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bP == 0 {
		goto B
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto B
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kG
	if kG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kJ {
		goto D
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kK
	if kK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bS == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
E:
	if bR == 0 {
		goto F
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kN {
		goto F
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kO
	if kO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kP {
		goto G
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kQ
	if kQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
az:
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kT {
		goto aA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kU
	if kU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aA:
	m.G0 = b + 160
	return ku
at:
	s = l2
	t = l5
	u = 0
	v = kb
	goto b
bF:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aB
	}
	kZ = m.G13
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, ei, k0)
	a = m.M
	if k1 != 0 {
		goto bS
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	s = l2
	t = l5
	u = ej
	v = 1002
	goto b
aB:
	c2 = Fn11124(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if c2 != 0 {
		at = c2
		goto bH
	}
	s = l2
	t = l5
	u = 0
	v = 1002
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bI:
	k5 = m.Env.PyObject_GetAttr(m, at, ek)
	a = m.M
	G = k5
	goto bJ
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ep {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ep + 1
bT:
	eq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eq + 1
bU:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	et = bW
	aZ = c3
	eu = b + 96
	ev = 3
	goto bL
aD:
	s = ka
	t = l5
	u = 0
	v = 1010
	goto b
g:
	lW = m.G22
	if l5 == lW {
		goto aE
	}
	lX = m.G21
	if l5 == lX {
		goto aE
	}
	lY = m.G5
	if l5 != lY {
		goto bV
	}
aE:
	lZ = m.G22
	fx = base.B2i32(l5 == lZ)
bW:
	if fx == 0 {
		goto bX
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fy {
		y = l5
		goto bY
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fz
	fA = l5
	dg = fz
bZ:
	if 1073741823 < dg {
		goto aF
	}
	fB = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fB
	if fB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aF:
	y = fA
bY:
	fC = 0
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto b0
	}
	s = d
	t = y
	u = fC
	v = 1014
	goto b
bM:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[195])))
	c8 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[201])))
	lo = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ln, c8, lo)
	a = m.M
	if a1 == eR {
		goto b1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eT {
		j = a1
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT + 1
	j = a1
aG:
	eW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[195])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[202])))
	lv = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lu, c9, lv)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	au = a2
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lB = m.G9
	lC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[203])))
	if e2 == lB {
		goto b5
	}
	lD = m.G33
	if e2 != lD {
		goto b6
	}
b5:
	lE = Fn11266(m, au, e3)
	a = m.M
	ai = lE
b7:
	lG = m.G5
	e4 = 0
	a3 = 1010
	if ai != 0 {
		goto b8
	}
	cP = lG
	cQ = l5
	cR = 0
	cS = j
	cT = a3
	cU = e4
	goto p
bN:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&4 != 0 {
		d = l2
		goto g
	}
	b1 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 != 0 {
		goto b9
	}
	s = l2
	t = l5
	u = 0
	v = 1008
	goto b
bO:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eE {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eE + 1
ca:
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eF + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	eG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	a0 = bZ
	c6 = c5
	eI = b + 96
	eJ = 2
	goto bP
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eO + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = l2
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = b1
	goto g
b1:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cd
	}
	lp = m.G13
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.G5
	ls = m.Env.PyErr_GivenExceptionMatches(m, eU, lq)
	a = m.M
	if ls == 0 {
		ka = lr
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	lt = m.G5
	eV = Fn11124(m, c8)
	a = m.M
	if eV == 0 {
		ka = lt
		goto aD
	}
	j = eV
	goto aG
b2:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aJ
	}
	lw = m.G13
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_GivenExceptionMatches(m, eY, lx)
	a = m.M
	if ly != 0 {
		goto ce
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	lz = m.G5
	e0 = lz
	e1 = eZ
cf:
	kc = e0
	kd = l5
	ke = e1
	kf = j
	kg = 1010
	goto bQ
aJ:
	da = Fn11124(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	lA = m.G5
	if da != 0 {
		au = da
		goto b4
	}
	e0 = lA
	e1 = 0
	goto cf
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b6:
	lF = m.Env.PyObject_GetItem(m, au, e3)
	a = m.M
	ai = lF
	goto b7
b8:
	e5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e5 {
		goto aK
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e6
	if e6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	e7 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[195])))
	db = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[204])))
	lI = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lH, db, lI)
	a = m.M
	if a4 == 0 {
		goto cg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e8 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	fb = a4
ci:
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = m.G27
	if lO == lP {
		goto cj
	}
	fg = 0
	a5 = j
	fh = b + 100
	fi = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = 0
	lQ = Fn11107(m, a5, fh, fi, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lQ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b3 == fj {
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aL:
	de = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fo = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aM:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto aN
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lR = m.G5
	if fs == 0 {
		s = lR
		t = l5
		u = df
		v = a3
		goto b
	}
	lS = m.G5
	a6 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto cl
	}
	o = 0
	U = lS
	V = l5
	w = df
	x = o
	W = o
	X = a3
	Y = o
	Z = o
	aa = o
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = o
	ah = o
	goto c
cg:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto aO
	}
	lJ = m.G13
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, e9, lK)
	a = m.M
	if lL != 0 {
		goto cm
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	lM = m.G5
	cP = lM
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = fa
	goto p
aO:
	dc = Fn11124(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	lN = m.G5
	if dc != 0 {
		fb = dc
		goto ci
	}
	cP = lN
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = e4
	goto p
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cj:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fc + 1
cn:
	fd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fd + 1
co:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	fg = b2
	a5 = dd
	fh = b + 96
	fi = 3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lT = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < ft {
		d = a6
		goto g
	}
	lU = m.G5
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = fu
	if fu != 0 {
		d = a6
		goto g
	}
	lV = m.G5
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
	d = a6
	goto g
bV:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fv <= fw {
		fx = fw
		goto bW
	}
	s = d
	t = l5
	u = fv
	v = 1012
	goto b
bX:
	av = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	if av == 0 {
		s = d
		t = l5
		u = 0
		v = 1012
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
	if a7 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fA = av
	dg = l8
	goto bZ
b0:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		A = 0
		U = d
		V = y
		w = fC
		x = A
		W = A
		X = 1015
		Y = A
		Z = A
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		ag = A
		ah = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	l9 = m.Env.PyDict_Size(m, l7)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fD + 1
cp:
	a8 = b + 100
	fE = b + 96 | 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	e = a9
	B = a9
	C = a9
	f = a9
cq:
	aw = 0
	fF = 1
	ma = Fn11264(m, l7, l9, b+144, b+156, b+148, fF)
	a = m.M
	switch ma + fF {
	case 0:
		U = d
		V = y
		w = aw
		x = l7
		W = aw
		X = 1017
		Y = e
		Z = B
		aa = C
		ab = f
		ac = aw
		ad = aw
		ae = aw
		af = aw
		ag = D
		ah = z
		goto c
	case 1:
		goto cr
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[195])))
	di = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[205])))
	mc = *(*int32)(unsafe.Add(a, uint32(di)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mb, di, mc)
	a = m.M
	if ba == dh {
		goto cs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		I = ba
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
	I = ba
aQ:
	mg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mh = m.G27
	if mg == mh {
		goto ct
	}
	fS = 0
	bb = I
	fT = -2147483647
	fU = a8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fV = 0
	mi = Fn11107(m, bb, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mi
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b5 == fV {
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fW {
		goto L
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fX
	if fX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aR:
	aJ = 0
	f0 = 1018
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if J == aJ {
		q = aJ
		r = f0
		goto a
	}
	mj = m.G22
	if J == mj {
		goto aS
	}
	mk = m.G21
	if J == mk {
		goto aS
	}
	ml = m.G5
	if J != ml {
		goto cv
	}
aS:
	mm = m.G22
	hE = base.B2i32(J == mm)
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hE != 0 {
		goto cx
	}
	hH = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[195])))
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[196])))
	nw = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dE, nw)
	a = m.M
	if bv == 0 {
		goto cy
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	aA = bv
cA:
	nA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[197])))
	nB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hM == 0 {
		goto cB
	}
	nC = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aA, hL)
	a = m.M
	O = nC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	ct = 1019
	if O == 0 {
		q = aJ
		r = ct
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aU
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nE = m.G26
	if dG != nE {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aB = k
cF:
	hQ = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	nS = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aR = Fn11274(m, b+132, 3, nS+52, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	if aR == 0 {
		q = aJ
		r = ct
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G27
	if nT == nU {
		goto cG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	an = 0
	aC = nV
	cu = -2147483646
	cv = a8
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	nW = m.G23
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nX
	hY = 0
	by = Fn11107(m, aC, cv, cu, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if an == hY {
		goto N
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto N
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	h1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < h1 {
		goto aW
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = h2
	if h2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	if by == dJ {
		q = dJ
		r = ct
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h5 {
		goto aY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h6
	if h6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
cx:
	nY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&4 == 0 {
		goto cH
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	dK = n0
cI:
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if aE == 0 {
		goto cJ
	}
	n1 = m.G5
	if aE != n1 {
		goto cK
	}
cJ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if h7 != 0 {
		dK = h7
		goto cI
	}
	dL = 0
	P = dL
	aT = dL
	Q = dL
cL:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n3 = m.G29
	if ia == n3 {
		goto cM
	}
	n4 = m.G28
	if ia != n4 {
		goto cN
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ib != 2 {
		bz = ib
		goto aZ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < id {
		ie = ic
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = id + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ie = n5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	dN = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ig {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ig + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	E = cw
O:
	if e == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == ir {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iv
	if P == iv {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if aT == 0 {
		goto S
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iy {
		goto S
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iz
	if iz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	iC = m.G22
	dS = base.B2i32(E == iC)
	if E == iC {
		cx = dS
		goto U
	}
	og = m.G21
	if E == og {
		cx = dS
		goto U
	}
	oh = m.G5
	if E == oh {
		cx = dS
		goto U
	}
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iE < iD {
		goto cQ
	}
	cx = iE
U:
	iO = cx
	cy = E
	cz = is
cR:
	if iO == 0 {
		goto a0
	}
	iP = 0
	ol = m.Env.PyDict_SetItem(m, D, k, cy)
	a = m.M
	if iP <= ol {
		goto a0
	}
	iR = iP
	iS = 1033
cS:
	bC = 0
	d4 = iR
	d5 = bC
	d6 = iS
	d7 = cy
	d8 = cz
	d9 = bC
	ea = bC
	eb = bC
	ec = bC
a1:
	U = d
	V = y
	w = d4
	x = l7
	W = d5
	X = d6
	Y = d7
	Z = h
	aa = k
	ab = d8
	ac = d9
	ad = ea
	ae = eb
	af = ec
	ag = D
	ah = z
	goto c
a2:
	cO = 0
	d4 = j7
	d5 = cO
	d6 = j8
	d7 = e
	d8 = f
	d9 = j9
	ea = cO
	eb = cO
	ec = cO
	goto a1
a:
	j7 = q
	j8 = r
	j9 = 0
	goto a2
a3:
	q = aw
	r = 1018
	goto a
e:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == i1 {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
V:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == i4 {
		goto W
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i7
	if R == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	or = m.G17
	cD = 1022
	if jb == ja {
		ar = cD
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(or)))
	if aG == aq {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(os)+84))
	if jc&67108864 == 0 {
		goto cT
	}
	ot = Fn11303(m, aG, aq)
	a = m.M
	dW = ot
a4:
	if dW == 0 {
		ar = cD
		goto j
	}
Y:
	jh = m.G1
	Fn11121(m, jh+51307, 1022, jh+2982)
	a = m.M
	Fn11293(m, aD, b+152, b+148, b+128)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ji + 1
cU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jj
	jk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[195])))
	dX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[199])))
	oC = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dX, oC)
	a = m.M
	if bD == jj {
		goto cV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jl {
		S = bD
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jl + 1
	S = bD
a5:
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oH = m.G27
	if oG == oH {
		goto cW
	}
	aH = S
	cE = -2147483647
	cF = 0
	cG = a8
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oJ
	js = 0
	bF = Fn11107(m, aH, cG, cE, js)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cH == js {
		goto aa
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto a6
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	if bF == 0 {
		goto h
	}
	jx = 0
	Fn11156(m, bF, jx, jx, aV)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto h
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jA
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI == jA {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	jD = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	T = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if T == d0 {
		goto cX
	}
	oK = m.G5
	if T != oK {
		goto cY
	}
cX:
	jE = 0
	if T == jE {
		goto ac
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jF {
		goto ac
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jG
	if jG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jJ = 0
	jK = jE
	bI = jJ
	bJ = jJ
cZ:
	Fn11293(m, bG, b+124, b+120, b+116)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jL {
		goto a7
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jM
	if jM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a7:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jK
	if cJ == 0 {
		goto ad
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jO {
		goto ad
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ad:
	if bI == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jQ {
		goto ae
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jR
	if jR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ae:
	if bJ == 0 {
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jS {
		goto af
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jT
	if jT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == 0 {
		goto a8
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if oL == aX {
		goto a8
	}
	oM = m.Env.PyException_SetTraceback(m, cL, aX)
	a = m.M
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = cL
	if cM == 0 {
		goto ag
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto ag
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	if cK == 0 {
		goto ah
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jW {
		goto ah
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jX
	if jX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if aX == 0 {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	ar = 1024
j:
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = aT
	if cN == 0 {
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto aj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aj:
	if P == 0 {
		goto ak
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j3 {
		goto ak
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j4
	if j4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	bK = 0
	if Q == bK {
		q = bK
		r = ar
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		q = bK
		r = ar
		goto a
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		q = bK
		r = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = bK
	r = ar
	goto a
i:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cA == 0 {
		R = ao
		aU = ap
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		R = ao
		aU = ap
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		R = ao
		aU = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	R = ao
	aU = ap
	goto e
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ba
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	iW = aD + 92
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	on = Fn11275(m)
	a = m.M
	if on != 0 {
		R = aF
		aU = iW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iT
	iX = m.G1
	if aF != 0 {
		goto c0
	}
	iY = 27185
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iX + iY
	oo = m.G17
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, iX+52540, b+32)
	a = m.M
	ao = aF
	ap = iW
	goto i
cQ:
	bB = 0
	d4 = iD
	d5 = bB
	d6 = 1032
	d7 = E
	d8 = is
	d9 = bB
	ea = bB
	eb = bB
	ec = bB
	goto a1
c2:
	iR = iQ
	iS = 1034
	goto cS
cr:
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
bb:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto c3
	}
	f5 = 0
	hC = f5
	hD = f5
c4:
	bu = 0
	U = d
	V = y
	w = hC
	x = hD
	W = bu
	X = 1036
	Y = e
	Z = B
	aa = C
	ab = f
	ac = bu
	ad = bu
	ae = bu
	af = bu
	ag = D
	ah = z
	goto c
cs:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c5
	}
	md = m.G13
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, fM, me)
	a = m.M
	if mf == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fN = Fn11124(m, di)
	a = m.M
	if fN == 0 {
		goto a3
	}
	I = fN
	goto aQ
ct:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fO {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fO + 1
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fP + 1
c7:
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto bc
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	fS = b4
	bb = dj
	fT = 2
	fU = b + 96
	goto cu
cv:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if f1 <= f2 {
		hE = f2
		goto cw
	}
	j7 = 0
	j8 = f0
	j9 = f1
	goto a2
c3:
	f6 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[209])))
	mp = m.Env.PyDict_SetItem(m, l, mo, D)
	a = m.M
	if mp < f6 {
		hB = f6
		goto bd
	}
	f7 = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[210])))
	ms = m.Env.PyDict_SetItem(m, l, mr, l3)
	a = m.M
	if ms < f7 {
		hB = f7
		goto bd
	}
	mt = m.G22
	if l4 == mt {
		goto be
	}
	mu = m.G21
	if l4 == mu {
		goto be
	}
	mv = m.G5
	if l4 != mv {
		goto c8
	}
be:
	mw = m.G22
	ga = base.B2i32(l4 == mw)
c9:
	if ga == 0 {
		goto k
	}
	mx = m.G1
	b6 = Fn11279(m, mx+1007628, l, l4)
	a = m.M
	if b6 != 0 {
		goto da
	}
	gb = 0
	br = gb
	bs = gb
	bt = 1038
l:
	cs = 0
	U = d
	V = y
	w = br
	x = bs
	W = l
	X = bt
	Y = e
	Z = B
	aa = C
	ab = f
	ac = cs
	ad = cs
	ae = cs
	af = cs
	ag = D
	ah = z
	goto c
bd:
	hC = hB
	hD = l
	goto c4
c8:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f8 <= f9 {
		ga = f9
		goto c9
	}
	br = f8
	bs = 0
	bt = 1037
	goto l
k:
	my = m.G1
	b7 = Fn11279(m, my+1007628, l, z)
	a = m.M
	if b7 != 0 {
		goto db
	}
	ge = 0
	br = ge
	bs = ge
	bt = 1039
	goto l
da:
	gc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto k
db:
	gf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bf:
	mz = m.G22
	if l1 == mz {
		goto bg
	}
	mA = m.G21
	if l1 == mA {
		goto bg
	}
	mB = m.G5
	if l1 != mB {
		goto dc
	}
bg:
	mC = m.G22
	gj = base.B2i32(l1 == mC)
dd:
	if gj == 0 {
		goto al
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[211])))
	K = Fn11106(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	b9 = 1041
	if K == b8 {
		aP = b8
		aQ = b9
		goto f
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[212])))
	aK = Fn11106(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK == 0 {
		aP = b8
		aQ = b9
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mI = m.G27
	if mH == mI {
		goto de
	}
	bc = 0
	ca = -2147483646
	ax = K
	cb = a8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	gp = 0
	aN = Fn11107(m, ax, cb, ca, gp)
	a = m.M
	Fn11087(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gq {
		goto bh
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gr
	if gr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bh:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gt {
		goto bi
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gu
	if gu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bi:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	if aN == gv {
		aP = gs
		aQ = b9
		goto f
	}
	gw = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[213])))
	mL = m.Env.PyDict_SetItem(m, l, mK, aN)
	a = m.M
	if mL < gw {
		br = gw
		bs = aN
		bt = b9
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[214])))
	L = Fn11106(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	gz = 1042
	if L == dm {
		aP = dm
		aQ = gz
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mP = m.G27
	if mO == mP {
		goto df
	}
	ay = L
	be = 0
	cc = -2147483647
	cd = a8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	gE = 0
	az = Fn11107(m, ay, cd, cc, gE)
	a = m.M
	Fn11087(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gF {
		goto bj
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gG
	if gG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bj:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	if az == dp {
		aP = dp
		aQ = gz
		goto f
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[215])))
	N = Fn11106(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	if N == dq {
		hA = dq
		goto bk
	}
	mS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mT = m.G27
	if mS == mT {
		goto dg
	}
	gL = -2147483646
	bf = N
	dr = 0
	gM = fE
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	mU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	if aj == 0 {
		goto di
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN + 1
dj:
	c = m.Env.PyObject_Vectorcall(m, bf, gM, gL, aj)
	a = m.M
	Fn11087(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		goto bl
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gP
	if gP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto dk
	}
di:
	gS = 0
	al = gS
	am = gS
d:
	dD = 0
	U = d
	V = y
	w = al
	x = am
	W = l
	X = 1043
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dD
	ad = dD
	ae = dD
	af = az
	ag = D
	ah = z
	goto c
f:
	br = aP
	bs = 0
	bt = aQ
	goto l
dc:
	gh = 0
	gi = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gh <= gi {
		gj = gi
		goto dd
	}
	aP = gh
	aQ = 1040
	goto f
de:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gk + 1
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gl + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	dk = 3
	dl = b + 96
	gm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gm {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gn
	if gn != 0 {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bc = aL
	ca = dk
	ax = aM
	cb = dl
	goto am
df:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gA + 1
dn:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	dn = 2
	do = b + 96
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gD
	if gD != 0 {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ay = aO
	be = bd
	cc = dn
	cd = do
	goto an
bk:
	al = hA
	am = 0
	goto d
dg:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gH {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gH + 1
dp:
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bn
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	gL = 3
	bf = cf
	dr = ce
	gM = b + 96
	goto dh
dk:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G29
	if gT == mV {
		goto dr
	}
	mW = m.G28
	if gT != mW {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU != 3 {
		bg = gU
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gW {
		ds = gV
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = mX
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		gY = ds
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gY = mY
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	bk = ci
	bl = ch
	bm = cg
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		i = bk
		ak = bl
		g = bm
		goto m
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 == 0 {
		hd = c
		he = bk
		hf = bl
		hg = bm
		goto bq
	}
	i = bk
	ak = bl
	g = bm
m:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if az == d {
		goto br
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[217])))
	ne = m.Env.PyObject_SetItem(m, ak, nd, d)
	a = m.M
	if 0 <= ne {
		goto br
	}
	dy = bq
	dz = 1045
	dA = i
bs:
	U = d
	V = y
	w = dy
	x = 0
	W = l
	X = dz
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dA
	ad = ak
	ae = g
	af = az
	ag = D
	ah = z
	goto c
ao:
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		goto bt
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bt:
	hz = 0
	nq = Fn11275(m)
	a = m.M
	if nq != 0 {
		hA = hz
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	nr = m.G1
	ns = m.G17
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+52540, b+80)
	a = m.M
	al = hz
	am = 0
	goto d
bq:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	i = he
	ak = hf
	g = hg
	goto m
ds:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto dw
	}
	al = 0
	am = c
	goto d
dx:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = g3 + 1
dy:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = g4 + 1
dz:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		bk = bj
		bl = bi
		bm = bh
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5 + 1
	bk = bj
	bl = bi
	bm = bh
	goto bp
bo:
	if bg < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mZ = m.G1
	m0 = m.G17
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, mZ+122329, b+48)
	a = m.M
	al = 0
	am = c
	goto d
dr:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 == 3 {
		goto dx
	}
	bg = g0
	goto bo
dA:
	dt = 0
	if bg < dt {
		al = dt
		am = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	g1 = m.G1
	if bg == 1 {
		goto dB
	}
	g2 = 27185
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	m3 = m.G17
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, g1+52540, b+64)
	a = m.M
	al = dt
	am = c
	goto d
dB:
	g2 = 122704
	goto dC
dw:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(m6)+112))
	bn = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	m7 = m.G1
	if bn == 0 {
		dB = m7 + 27185
		dC = 0
		goto ao
	}
	bo = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	m8 = m.G1
	if bo == 0 {
		dB = m8 + 122704
		dC = 1
		goto ao
	}
	bp = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	m9 = m.G1
	if bp == 0 {
		dB = m9 + 27185
		dC = 2
		goto ao
	}
	ha = 0
	na = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nb = Fn11276(m, na, 3)
	a = m.M
	if nb < ha {
		al = n
		am = ha
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hb {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hc
	if hc != 0 {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hd = n
	he = bp
	hf = bo
	hg = bn
	goto bq
br:
	nf = m.G1
	ck = Fn11279(m, nf+1007628, l, ak)
	a = m.M
	if ck == 0 {
		dy = bq
		dz = 1046
		dA = i
		goto bs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto bv
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hj {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hj + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	ng = m.G5
	if i != ng {
		goto dE
	}
	nh = m.G1
	ni = m.G10
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	m.Env.PyErr_SetString(m, nj, nh+61584)
	a = m.M
	nk = m.G5
	cq = 0
	cr = nk
ap:
	dy = cq
	dz = 1047
	dA = cr
	goto bs
dE:
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nm = m.G9
	if nl != nm {
		goto dF
	}
	hk = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hk
	if hk == 0 {
		cq = 0
		cr = i
		goto ap
	}
dG:
	no = *(*int32)(unsafe.Add(a, uint32(g)+4))
	np = m.G27
	if no != np {
		cm = -2147483645
		cn = fE
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hm + 1
dH:
	hn = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hn {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hn + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	dw = 4
	dx = b + 96
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ho {
		cm = dw
		cn = dx
		goto aq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hp
	if hp != 0 {
		cm = dw
		cn = dx
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cm = dw
	cn = dx
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hq
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hr = Fn11107(m, co, cn, cm, cp)
	a = m.M
	Fn11087(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bx:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hw
	if hr != 0 {
		cZ = d
		c0 = y
		ku = hr
		bL = l
		bM = e
		bN = B
		bO = C
		bP = f
		bQ = i
		bR = ak
		bS = g
		bT = az
		bU = D
		bV = z
		goto bR
	}
	cq = hw
	cr = i
	goto ap
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	nn = m.G9
	hl = Fn11107(m, nn, b+100, -2147483647, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hl
	if hl == cl {
		cq = cl
		cr = i
		goto ap
	}
	goto dG
cy:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto by
	}
	nx = m.G13
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, hJ, ny)
	a = m.M
	if nz != 0 {
		goto dJ
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hK
	q = hK
	r = 1019
	goto a
by:
	dF = Fn11124(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	if dF != 0 {
		aA = dF
		goto cA
	}
	q = aJ
	r = 1019
	goto a
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
cB:
	nD = m.Env.PyObject_GetAttr(m, aA, hL)
	a = m.M
	O = nD
	goto cC
cD:
	nF = m.G24
	if dG != nF {
		goto dK
	}
	nG = m.G24
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+44))
	nI = m.T0[nH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bw = nI
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw == 0 {
		q = aJ
		r = ct
		goto a
	}
	aB = bw
	goto cF
dK:
	nJ = m.G25
	if dG == nJ {
		nK = m.G25
		nL = *(*int32)(unsafe.Add(a, uint32(nK)+44))
		nM = m.T0[nL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bw = nM
		goto bz
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[218])))
	nP = m.Env.PyObject_Format(m, k, nO)
	a = m.M
	bw = nP
	goto bz
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU + 1
dL:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hV + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	dH = 3
	dI = b + 96
	hW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hW {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hX
	if hX != 0 {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	an = bx
	aC = aS
	cu = dH
	cv = dI
	goto M
cH:
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < iG {
		goto dN
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = iG + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iH + 1
dO:
	if e == 0 {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iK
	oj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == iK {
		goto as
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iL {
		goto as
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iM
	if iM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iN
	ok = m.G5
	iO = iN
	cy = ok
	cz = oj
	goto cR
cK:
	h8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = h8 + 1
dP:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = h9 + 1
dQ:
	n2 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	P = dM
	aT = aE
	Q = n2
	goto cL
dR:
	R = 0
	aU = aD + 92
	goto e
dS:
	ao = aF
	ap = aD + 92
	goto i
cN:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	if p == 0 {
		goto dR
	}
	od = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(od)+112))
	aF = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	if aF != 0 {
		goto dT
	}
	iT = 0
	goto a9
dU:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	ik = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ik {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik + 1
dV:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dQ
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		E = bA
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
	E = bA
	goto O
aZ:
	dO = aD + 92
	if bz < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n6 = m.G1
	n7 = m.G17
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, n6+122329, b)
	a = m.M
	ao = 0
	ap = dO
	goto i
cM:
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih == 2 {
		goto dU
	}
	bz = ih
	goto aZ
dW:
	dP = 0
	if bz < dP {
		ao = dP
		ap = dO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ii = m.G1
	if bz == 1 {
		goto dX
	}
	ij = 27185
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	oa = m.G17
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_Format(m, ob, ii+52540, b+16)
	a = m.M
	ao = dP
	ap = dO
	goto i
dX:
	ij = 122704
	goto dY
dT:
	im = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = im
	if im == 0 {
		iT = 1
		goto a9
	}
	oe = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	of = Fn11276(m, oe, 2)
	a = m.M
	if of < 0 {
		goto dS
	}
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	E = aF
	goto O
a0:
	iQ = 0
	om = m.Env.PyDict_SetItem(m, z, k, cz)
	a = m.M
	if iQ <= om {
		e = cy
		B = h
		C = k
		f = cz
		goto cq
	}
	goto c2
c0:
	iY = 122704
	goto c1
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+84))
	if -1 < ov {
		goto n
	}
	if -1 < jc {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if ow&1073741824 == 0 {
		goto n
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ox&64 == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dT == 0 {
		goto dZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jd < 1 {
		ar = cD
		goto j
	}
	dU = dT + 16
	je = jd
d0:
	oy = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oy == aq {
		goto Y
	}
	jf = je + -1
	if jf == 0 {
		ar = cD
		goto j
	}
	dU = dU + 4
	je = jf
	goto d0
n:
	oA = m.Env.PyErr_GivenExceptionMatches(m, aG, aq)
	a = m.M
	dW = oA
	goto a4
dZ:
	dV = aG
d1:
	if dV == 0 {
		goto d2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jg != aq {
		dV = jg
		goto d1
	}
	goto Y
d2:
	oz = m.G15
	dW = base.B2i32(aq == oz)
	goto a4
cV:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto d3
	}
	oD = m.G13
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, jm, oE)
	a = m.M
	if oF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jn = Fn11124(m, dX)
	a = m.M
	if jn == 0 {
		goto h
	}
	S = jn
	goto a5
cW:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	bE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = jo + 1
d4:
	jp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jp {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp + 1
d5:
	dY = 2
	dZ = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aH = bE
	cE = dY
	cF = aW
	cG = dZ
	goto Z
cY:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jH {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jH + 1
d6:
	bH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bH != 0 {
		goto d7
	}
	d2 = 0
bB:
	jK = T
	bI = d1
	bJ = d2
	goto cZ
d7:
	jI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jI {
		d2 = bH
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI + 1
	d2 = bH
	goto bB
}
