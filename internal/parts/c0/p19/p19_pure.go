//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p18"
	"unsafe"
)

func Fn738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var lt, b, e7, lu, e8, lv, d1, lw, cm, e9, fa, lx, ly, lz, fb, ah int32
	var lA, lB, d2, d3, fc, fd, fe, ff, fg, cn, fh, bk, fi, dw, fj, fk int32
	var fl, fm, lC, fn, lD, fo, lE, c, fp, lF, aX, fq, lG, lH, d, fr int32
	var fs, ft, fu, fv, lI, lJ, lK, lL, fw, fx, d4, fy, lM, fz, fA, fB int32
	var dx, lN, lO, Y, fC, fD, lP, fE, fF, lQ, lR, lS, fG, lT, fH, lU int32
	var co, fI, fJ, fK, lV, d5, lW, dy, fL, fM, lX, lY, lZ, d6, fN, l2 int32
	var l3, l4, l5, fO, fP, fQ, fR, l6, l7, fS, fT, d7, l8, l9, bl, fU int32
	var ma, mb, fV, fW, fX, fY, mc, md, ak, me, mf, d8, d9, fZ, f0, f1 int32
	var f2, ea, cp, f3, f4, f5, f6, f7, l, mg, f8, mh, f9, mi, mj, e int32
	var ga, dz, mk, ml, f, aY, mm, gb, mn, gc, mo, mp, aZ, eb, mq, mr int32
	var gd, ge, gf, ms, gg, mt, gh, mu, mv, a0, dA, mw, mx, bm, gi, gj int32
	var gk, my, mz, Z, gl, gm, mA, mB, gn, gp, gq, mC, dB, ec, gr, al int32
	var gs, gt, gu, bn, gv, gw, gx, mD, mE, ac, mF, gy, mG, gz, mH, mI int32
	var a1, gA, gB, ed, mJ, mK, cq, gC, gD, mL, mM, ee, ef, gE, gF, gG int32
	var gH, eg, gI, gJ, cr, gK, mN, mO, dC, gL, gM, gN, gO, gP, gQ, w int32
	var mP, gR, mQ, gS, mR, mS, a2, mT, mU, gT, gU, gV, gW, eh, mV, mW int32
	var bo, bp, gX, gY, ei, mX, mY, bq, gZ, g0, g1, mZ, m0, aa, g2, g3 int32
	var m1, m2, g4, g5, g6, m3, dD, ej, g7, am, g8, g9, ha, br, hb, hc int32
	var hd, m4, m5, ad, he, ek, m6, m7, bs, cs, hf, m8, m9, ct, hg, hh int32
	var na, nb, el, em, hi, hj, hk, hl, en, hm, cu, hn, ho, nc, nd, dE int32
	var hp, hq, hr, hs, ht, hu, x, ne, hv, nf, hw, ng, nh, a3, ni, nj int32
	var hx, hy, hz, hA, bt, hB, hC, hD, nk, nl, ab, hE, nm, nn, bu, no int32
	var np, bv, hF, hG, nq, nr, bw, hH, hI, ns, nt, bx, hJ, hK, cv, nu int32
	var nv, eo, ep, hL, hM, hN, hO, eq, hP, hQ, cw, nw, nx, dF, hR, hS int32
	var hT, hU, hV, hW, hX, hY, y, ny, hZ, nz, h0, nA, nB, a4, nC, nD int32
	var h1, h2, h3, by, nE, nF, bz, h4, h5, h6, h7, h8, h9, nG, nH, N int32
	var ia, nI, nJ, bA, nK, nL, a5, ib, ic, id, bB, ie, nM, nN, cx, ig int32
	var ih, nO, nP, er, es, ii, ij, ik, il, et, im, in, cy, nQ, nR, dG int32
	var io, ip, iq, ir, is, it, iu, iv, z, iw, nS, nT, an, nU, nV, eu int32
	var ev, ix, iy, iz, iA, cz, ew, iB, iC, g, iD, iE, ex, nW, iF, nX int32
	var iG, nY, nZ, ae, cA, n0, iH, n1, iI, n2, n3, k, bC, n4, iJ, n5 int32
	var iK, n6, n7, a6, iL, n8, n9, iM, iN, iO, iP, dH, iQ, iR, i, oa int32
	var ey, iS, ob, oc, ez, od, oe, iT, eA, iU, eB, j, ai, ao, ap, cB int32
	var of, og, eC, eD, iV, iW, iX, iY, eE, iZ, i0, cC, n, i1, i2, i3 int32
	var i4, cD, i5, i6, oh, oi, i7, i8, dI, i9, oj, ja, eF, jb, jc, cE int32
	var ok, ol, om, on, jd, je, oo, op, oq, dJ, jf, eG, jg, jh, eH, ji int32
	var cF, cG, jj, jk, O, jl, jm, or, eI, a7, cH, os, ot, jn, jo, jp int32
	var jq, jr, p, h, ou, ov, js, jt, a8, ju, jv, jw, bD, bE, jx, jy int32
	var ow, ox, bF, jz, jA, oy, oz, oA, bG, jB, jC, oB, oC, bH, jD, jE int32
	var af, jF, jG, oD, oE, oF, oG, jH, jI, jJ, jK, oH, oI, eJ, jL, jM int32
	var oJ, oK, jN, jO, oL, oM, aj, oN, oO, jP, jQ, jR, q, r, s, t int32
	var u, jS, cI, jT, P, bI, oP, oQ, eK, eL, jU, jV, jW, jX, eM, jY int32
	var cJ, jZ, oR, oS, dK, j0, j1, j2, j3, j4, j5, cK, cL, cM, cN, cO int32
	var cP, cQ, dL, dM, dN, j6, j7, j8, oT, j9, ka, oU, oV, oW, dO, dP int32
	var dQ, bJ, dR, dS, kb, kc, kd, ke, kf, kg, eN, kh, ki, kj, kk, kl int32
	var bK, km, dT, bL, o, Q, R, S, T, U, V, kn, eO, oX, oY, v int32
	var ko, kp, kq, oZ, o0, cR, kr, o1, o2, ks, bM, kt, ku, kv, o3, o4 int32
	var bN, kw, kx, o5, ky, o6, kz, o7, o8, kA, kB, kC, kD, bO, bP, bQ int32
	var bR, bS, W, X, bT, eP, eQ, eR, eS, eT, eU, kE, kF, aq, kG, ar int32
	var kH, kI, kJ, dU, dV, dW, bU, dX, dY, dZ, d0, kK, kL, cS, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, kM, kN, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, kO, kP, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, a9, ba, bb int32
	var bc, bd, be, bf, cj, bg, bh, bi, bj, k5, dj, aG, aH, aI, A, B int32
	var C, D, E, F, G, H, I, J, K, L, k6, aJ, aK, aL, aM, ag int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, k7, k8, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, aW, ck, cl, lr, ls int32
	var o9 float64
	_, _, _ = on, oq, oW
	lt = m.G0
	b = lt - 64
	m.G0 = b
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e7 + 1
bL:
	lu = m.G5
	if l1 != lu {
		c = l1
		goto v
	}
	e8 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[0])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	lw = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, lv, d1, lw)
	a = m.M
	if cm == 0 {
		goto bM
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e9 {
		ah = cm
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e9 + 1
	ah = cm
N:
	lA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	lB = m.G43
	if lA == lB {
		goto bN
	}
	fg = b + 52
	cn = ah
	fh = -2147483648
	bk = 0
bO:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	dw = Fn400(m, cn, fg, fh)
	a = m.M
	if bk == fi {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto w
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fk
	if fk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
w:
	fl = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fl {
		goto O
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fm
	if fm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
O:
	if dw == 0 {
		goto x
	}
	lC = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < fn {
		c = dw
		goto v
	}
	lD = m.G5
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = fo
	if fo != 0 {
		c = dw
		goto v
	}
	lE = m.G5
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	c = dw
v:
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fp {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	lF = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[2])))
	if aX == 0 {
		goto bQ
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq + 1
bR:
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[3])))
	d = m.Env.PyObject_VectorcallMethod(m, lH, b+48, int32(-2147483647), aX)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fr {
		goto P
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fs
	if fs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
P:
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto Q
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	if d != 0 {
		goto bS
	}
	fv = m.G1
	Fn389(m, fv+42655, 3108, fv+2451)
	a = m.M
	aW = c
	ck = b
	cl = 0
j:
	lr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lr {
		goto R
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ls
	if ls != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
R:
	m.G0 = ck + 64
	return cl
S:
	if dn == 0 {
		goto y
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < k9 {
		goto y
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = la
	if la != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
y:
	if dp == 0 {
		goto z
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lb {
		goto z
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lc
	if lc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
z:
	if dv == 0 {
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ld {
		goto A
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = le
	if le != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
A:
	if du == 0 {
		goto B
	}
	lf = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < lf {
		goto B
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = lg
	if lg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
B:
	if dt == 0 {
		goto C
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lh {
		goto C
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = li
	if li != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
C:
	if dk == 0 {
		goto D
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lj {
		goto D
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lk
	if lk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
D:
	if ds == 0 {
		goto E
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ll {
		goto E
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lm
	if lm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
E:
	if dq == 0 {
		goto F
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ln {
		goto F
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lo
	if lo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
F:
	if do == 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lp {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lq
	if lq != 0 {
		aW = dl
		ck = dm
		cl = dr
		goto j
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	aW = dl
	ck = dm
	cl = dr
	goto j
d:
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k7 {
		goto T
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k8
	if k8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
T:
	dk = aK
	dl = aL
	dm = aM
	dn = aN
	do = aO
	dp = aP
	dq = aQ
	dr = aR
	ds = aS
	dt = aT
	du = aU
	dv = aV
	goto S
U:
	aJ = 0
	aK = aJ
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = aJ
	aP = aJ
	aQ = aJ
	aR = d
	aS = aJ
	aT = aJ
	aU = aJ
	aV = aJ
	goto d
a:
	k6 = m.G1
	Fn389(m, k6+42655, H, k6+2451)
	a = m.M
	aK = A
	aL = B
	aM = b
	ag = C
	aN = D
	aO = E
	aP = F
	aQ = G
	aR = 0
	aS = I
	aT = J
	aU = K
	aV = L
	goto d
e:
	aI = 0
	A = aI
	B = c
	C = d
	D = aI
	E = aG
	F = aI
	G = aI
	H = aH
	I = aI
	J = aI
	K = aI
	L = aI
	goto a
g:
	k5 = m.G1
	Fn389(m, k5+42655, cj, k5+2451)
	a = m.M
	dj = 0
	if bc == dj {
		dk = a9
		dl = ba
		dm = bb
		dn = bd
		do = dj
		dp = be
		dq = bf
		dr = dj
		ds = bg
		dt = bh
		du = bi
		dv = bj
		goto S
	}
	aK = a9
	aL = ba
	aM = bb
	ag = bc
	aN = bd
	aO = dj
	aP = be
	aQ = bf
	aR = dj
	aS = bg
	aT = bh
	aU = bi
	aV = bj
	goto d
V:
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
	a9 = k1
	ba = kS
	bb = kT
	bc = kU
	bd = kV
	be = kX
	bf = kY
	cj = kZ
	bg = kW
	bh = k2
	bi = k3
	bj = k4
	goto g
m:
	kQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kQ {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kR
	if kR != 0 {
		a9 = b7
		ba = b8
		bb = b
		bc = b9
		bd = ca
		be = cb
		bf = cc
		cj = cd
		bg = cf
		bh = cg
		bi = ch
		bj = ci
		goto g
	}
	kS = b8
	kT = b
	kU = b9
	kV = ca
	kW = cf
	kX = cb
	kY = cc
	kZ = cd
	k0 = ce
	k1 = b7
	k2 = cg
	k3 = ch
	k4 = ci
	goto V
k:
	if b2 == 0 {
		a9 = bV
		ba = bW
		bb = b
		bc = bX
		bd = bY
		be = bZ
		bf = b0
		cj = b1
		bg = b3
		bh = b4
		bi = b5
		bj = b6
		goto g
	}
	b7 = bV
	b8 = bW
	b9 = bX
	ca = bY
	cb = bZ
	cc = b0
	cd = b1
	ce = b2
	cf = b3
	cg = b4
	ch = b5
	ci = b6
	goto m
G:
	kO = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < kO {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = kP
	if kP != 0 {
		bV = c6
		bW = c7
		bX = c8
		bY = c9
		bZ = da
		b0 = db
		b1 = dc
		b2 = dd
		b3 = de
		b4 = df
		b5 = dg
		b6 = dh
		goto k
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	bV = c6
	bW = c7
	bX = c8
	bY = c9
	bZ = da
	b0 = db
	b1 = dc
	b2 = dd
	b3 = de
	b4 = df
	b5 = dg
	b6 = dh
	goto k
n:
	if c5 == 0 {
		bV = cT
		bW = cU
		bX = cV
		bY = cW
		bZ = cX
		b0 = cY
		b1 = cZ
		b2 = c0
		b3 = c1
		b4 = c2
		b5 = c3
		b6 = c4
		goto k
	}
	c6 = cT
	c7 = cU
	c8 = cV
	c9 = cW
	da = cX
	db = cY
	dc = cZ
	dd = c0
	de = c1
	df = c2
	dg = c3
	dh = c4
	di = c5
	goto G
h:
	kM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kM {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kN
	if kN != 0 {
		cT = as
		cU = at
		cV = au
		cW = av
		cX = aw
		cY = ax
		cZ = ay
		c0 = az
		c1 = aA
		c2 = aB
		c3 = aC
		c4 = aD
		c5 = aF
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	cT = as
	cU = at
	cV = au
	cW = av
	cX = aw
	cY = ax
	cZ = ay
	c0 = az
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
	c5 = aF
	goto n
W:
	if e5 == 0 {
		cT = eV
		cU = c
		cV = d
		cW = eW
		cX = eX
		cY = eY
		cZ = eZ
		c0 = e0
		c1 = e1
		c2 = e2
		c3 = e3
		c4 = e4
		c5 = e6
		goto n
	}
	as = eV
	at = c
	au = d
	av = eW
	aw = eX
	ax = eY
	ay = eZ
	az = e0
	aA = e1
	aB = e2
	aC = e3
	aD = e4
	aE = e5
	aF = e6
	goto h
o:
	kK = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kK {
		goto X
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kL
	if kL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
X:
	cS = 0
	eV = cS
	eW = dV
	eX = dW
	eY = cS
	eZ = dX
	e0 = dY
	e1 = cS
	e2 = cS
	e3 = cS
	e4 = 0
	e5 = dZ
	e6 = d0
	goto W
Y:
	dU = 0
	dV = dU
	dW = dU
	bU = kH
	dX = kI
	dY = kJ
	dZ = dU
	d0 = dU
	goto o
Z:
	ar = 0
	aK = ar
	aL = c
	aM = b
	ag = d
	aN = 0
	aO = ar
	aP = ar
	aQ = ar
	aR = dy
	aS = ar
	aT = ar
	aU = ar
	aV = ar
	goto d
aa:
	aG = kG
	aH = 3114
	goto e
ab:
	aq = 0
	aK = aq
	aL = c
	aM = b
	ag = d
	aN = aq
	aO = kE
	aP = aq
	aQ = aq
	aR = kF
	aS = aq
	aT = aq
	aU = aq
	aV = aq
	goto d
H:
	dV = e
	dW = f
	bU = eR
	dX = eS
	dY = eT
	dZ = 0
	d0 = eU
	goto o
I:
	eR = eP
	eS = 3136
	eT = eQ
	eU = 0
	goto H
c:
	bT = 0
	A = bT
	B = c
	C = d
	D = e
	E = W
	F = f
	G = bT
	H = X
	I = bT
	J = bT
	K = bT
	L = bT
	goto a
ac:
	W = 0
	X = 3136
	goto c
ad:
	W = 0
	X = 3138
	goto c
i:
	bS = 0
	as = bS
	at = c
	au = d
	av = e
	aw = f
	ax = bS
	ay = bO
	az = bP
	aA = bS
	aB = bS
	aC = bS
	aD = bS
	aE = bQ
	aF = bR
	goto h
f:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kn {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kn + 1
bT:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[4])))
	v = m.Env.PyObject_VectorcallMethod(m, oY, b+48, int32(-2147483647), eO)
	a = m.M
	Fn369(m, c)
	a = m.M
	if v != 0 {
		goto bU
	}
	A = V
	B = c
	C = o
	D = e
	E = eO
	F = f
	G = T
	H = 3169
	I = U
	J = Q
	K = R
	L = S
	goto a
p:
	bL = 0
	o = dT
	Q = bL
	R = bL
	S = bL
	T = bL
	U = bL
	V = bL
	goto f
ae:
	W = 0
	X = 3139
	goto c
af:
	bO = 3139
	bP = ei
	bQ = km
	bR = 0
	goto i
ag:
	W = 0
	X = 3141
	goto c
ah:
	W = 0
	X = 3142
	goto c
ai:
	W = 0
	X = 3144
	goto c
aj:
	bK = 0
	c6 = bK
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bK
	dc = kj
	dd = kk
	de = bK
	df = bK
	dg = bK
	dh = bK
	di = kl
	goto G
ak:
	bO = 3144
	bP = 0
	bQ = ki
	bR = ab
	goto i
al:
	eR = kh
	eS = 3144
	eT = 0
	eU = ab
	goto H
am:
	W = 0
	X = 3145
	goto c
an:
	W = 0
	X = 3147
	goto c
ao:
	eN = 0
	A = eN
	B = c
	C = d
	D = e
	E = kf
	F = f
	G = eN
	H = kg
	I = eN
	J = k
	K = ae
	L = g
	goto a
q:
	kb = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kb {
		goto ap
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kc
	if kc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ap:
	kd = m.G1
	Fn389(m, kd+42655, dP, kd+2451)
	a = m.M
	ke = 0
	aK = dO
	aL = c
	aM = b
	ag = d
	aN = e
	aO = ke
	aP = f
	aQ = dQ
	aR = ke
	aS = dR
	aT = k
	aU = dS
	aV = g
	goto d
aq:
	j7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j7 {
		goto ar
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j8
	if j8 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	oT = Fn555(m)
	a = m.M
	if oT != 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j6
	j9 = m.G1
	if a7 != 0 {
		goto bW
	}
	ka = 30796
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j9 + ka
	oU = m.G25
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j9+60307, b+32)
	a = m.M
bV:
	eV = j
	eW = e
	eX = f
	eY = ao
	eZ = 3160
	e0 = 0
	e1 = ap
	e2 = k
	e3 = i
	e4 = g
	e5 = a7
	e6 = 0
	goto W
r:
	dO = j
	dP = 3161
	dQ = p
	bJ = dN
	dR = h
	dS = i
	goto q
s:
	A = j
	B = c
	C = d
	D = e
	E = dL
	F = f
	G = p
	H = dM
	I = h
	J = k
	K = i
	L = g
	goto a
as:
	dL = cD
	dM = 3161
	goto s
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = cK
	Q = cL
	R = cM
	S = cN
	T = cO
	U = cP
	V = cQ
	goto f
J:
	oP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oQ = m.G43
	if oP == oQ {
		goto bY
	}
	eM = 0
	jY = -2147483645
	cJ = aj
	jZ = iU
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	dK = Fn400(m, cJ, jZ, jY)
	a = m.M
	Fn369(m, eM)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j0 {
		goto at
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j1
	if j1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
at:
	j2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < j2 {
		goto au
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j3
	if j3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
au:
	if dK != 0 {
		goto b0
	}
	dL = 0
	dM = jO
	goto s
b:
	jS = *(*int32)(unsafe.Add(a, uint32(u)))
	if jS <= 1073741823 {
		goto b1
	}
	cI = 0
	a9 = cI
	ba = c
	bb = b
	bc = q
	bd = r
	be = s
	bf = 0
	cj = t
	bg = cI
	bh = cI
	bi = cI
	bj = cI
	goto g
av:
	if fz == 0 {
		goto b2
	}
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fA + 1
	goto U
x:
	fy = m.G1
	Fn389(m, fy+42655, 3105, fy+2451)
	a = m.M
	lM = m.G5
	aW = lM
	ck = b
	cl = 0
	goto j
bM:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto b3
	}
	lx = m.G11
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, fa, ly)
	a = m.M
	if lz == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	fb = Fn411(m, d1)
	a = m.M
	if fb == 0 {
		goto x
	}
	ah = fb
	goto N
bN:
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fc {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fc + 1
b4:
	fd = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fd {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fd + 1
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto aw
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ff
	if ff != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	fg = b + 48
	cn = d2
	fh = 1
	bk = d3
	goto bO
bQ:
	d4 = 0
	q = d4
	r = d4
	s = d4
	t = 3108
	u = l0
	goto b
bS:
	lI = m.G31
	if d == lI {
		goto ax
	}
	lJ = m.G30
	if d == lJ {
		goto ax
	}
	lK = m.G5
	if d != lK {
		goto b6
	}
ax:
	lL = m.G31
	fz = base.B2i32(d == lL)
	goto av
b6:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fw <= fx {
		fz = fx
		goto av
	}
	aG = fw
	aH = 3109
	goto e
b2:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fB {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB + 1
b7:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Y = m.Env.PyObject_VectorcallMethod(m, lO, b+48, int32(-2147483647), dx)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ay:
	if Y == 0 {
		aG = dx
		aH = 3113
		goto e
	}
	lP = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[7])))
	if Y != fE {
		goto b8
	}
	co = 1
t:
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fI {
		goto az
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fJ
	if fJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if co == 0 {
		goto b9
	}
	fK = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	d5 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[8])))
	lW = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	dy = m.Env.X_PyDict_GetItem_KnownHash(m, lV, d5, lW)
	a = m.M
	if dy == 0 {
		goto ca
	}
	fL = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fL {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fL + 1
	goto Z
b8:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	lQ = m.G36
	if fF != lQ {
		goto cb
	}
	lR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lR&-6 != 10 {
		co = 0
		goto t
	}
	lU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	co = base.B2i32(lU == 1)
	goto t
cb:
	lS = m.G35
	if fF == lS {
		o9 = *(*float64)(unsafe.Add(a, uint32(Y)+8))
		co = base.F64_eq(o9, float64(-1))
		goto t
	}
	fG = 0
	lT = m.Env.PyObject_RichCompare(m, Y, fE, int32(2))
	a = m.M
	fH = Fn424(m, lT)
	a = m.M
	if fG <= fH {
		co = fH
		goto t
	}
	kH = Y
	kI = 3113
	kJ = fG
	goto Y
b9:
	l2 = m.G31
	if l0 == l2 {
		goto aA
	}
	l3 = m.G30
	if l0 == l3 {
		goto aA
	}
	l4 = m.G5
	if l0 != l4 {
		goto cc
	}
aA:
	l5 = m.G31
	fQ = base.B2i32(l0 == l5)
cd:
	if fQ != 0 {
		goto ce
	}
	fR = 0
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[9])))
	fS = Fn383(m, l7)
	a = m.M
	if fS != 0 {
		kE = fR
		kF = fS
		goto ab
	}
	aG = fR
	aH = 3118
	goto e
ca:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto cf
	}
	lX = m.G11
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fM, lY)
	a = m.M
	if lZ == 0 {
		kG = dx
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d6 = 0
	fN = Fn411(m, d5)
	a = m.M
	if fN == d6 {
		kG = d6
		goto aa
	}
	kE = d6
	kF = fN
	goto ab
cc:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto cd
	}
	aG = fO
	aH = 3117
	goto e
ce:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cg:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[6])))
	bl = m.Env.PyObject_VectorcallMethod(m, l9, b+48, int32(-2147483647), d7)
	a = m.M
	Fn369(m, l0)
	a = m.M
	if bl == 0 {
		aG = d7
		aH = 3121
		goto e
	}
	fU = 0
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[10])))
	fV = Fn548(m, bl, mb, 1)
	a = m.M
	if !(fU <= fV) {
		kH = bl
		kI = 3121
		kJ = fU
		goto Y
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fW {
		goto aB
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fX
	if fX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aB:
	if fV == 0 {
		goto ch
	}
	fY = 3122
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[11])))
	ak = Fn383(m, md)
	a = m.M
	if ak != 0 {
		goto ci
	}
	aG = 0
	aH = fY
	goto e
ch:
	mg = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[12])))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if f9 == 0 {
		goto cj
	}
	mi = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, c, f8)
	a = m.M
	e = mi
ck:
	if e != 0 {
		goto cl
	}
	aG = 0
	aH = 3128
	goto e
ci:
	me = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mf = m.G43
	if me == mf {
		goto cm
	}
	ea = 0
	cp = ak
	f3 = b + 52
	f4 = -2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	f5 = Fn400(m, cp, f3, f4)
	a = m.M
	Fn369(m, ea)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < f6 {
		goto aC
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = f7
	if f7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aC:
	l = 0
	if f5 != 0 {
		aK = l
		aL = c
		aM = b
		ag = d
		aN = l
		aO = l
		aP = l
		aQ = l
		aR = f5
		aS = l
		aT = l
		aU = l
		aV = l
		goto d
	}
	A = l
	B = c
	C = d
	D = l
	E = l
	F = l
	G = l
	H = fY
	I = l
	J = l
	K = l
	L = l
	goto a
cm:
	d8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fZ {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fZ + 1
co:
	f0 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < f0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = f0 + 1
cp:
	f1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f1 {
		goto aD
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f2
	if f2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	ea = d9
	cp = d8
	f3 = b + 48
	f4 = 2
	goto cn
cj:
	mj = m.Env.PyObject_GetAttr(m, c, f8)
	a = m.M
	e = mj
	goto ck
cl:
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ga {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga + 1
cq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[13])))
	f = m.Env.PyObject_VectorcallMethod(m, ml, b+48, int32(-2147483647), dz)
	a = m.M
	Fn369(m, l0)
	a = m.M
	if f == 0 {
		aY = 0
		A = aY
		B = c
		C = d
		D = e
		E = dz
		F = aY
		G = aY
		H = 3129
		I = aY
		J = aY
		K = aY
		L = aY
		goto a
	}
	mm = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[14])))
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if gc == 0 {
		goto cr
	}
	mo = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, l0, gb)
	a = m.M
	aZ = mo
cs:
	if aZ != 0 {
		goto ct
	}
	W = dz
	X = 3136
	goto c
cr:
	mp = m.Env.PyObject_GetAttr(m, l0, gb)
	a = m.M
	aZ = mp
	goto cs
ct:
	eb = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[5])))
	gd = Fn548(m, aZ, mr, eb)
	a = m.M
	if gd < eb {
		eP = aZ
		eQ = eb
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ge {
		goto aE
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gf
	if gf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aE:
	if gd == 0 {
		goto aF
	}
	ms = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[15])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gh == 0 {
		goto cu
	}
	mu = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	a0 = mu
cv:
	if a0 == 0 {
		goto ac
	}
	dA = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[10])))
	bm = Fn549(m, a0, mx, 1, dA)
	a = m.M
	if bm == dA {
		eP = a0
		eQ = dA
		goto I
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gi {
		goto aG
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gj
	if gj != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aG:
	gk = 3136
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[16])))
	Z = Fn702(m, bm, mz, 3)
	a = m.M
	if Z != 0 {
		goto cw
	}
	q = d
	r = e
	s = f
	t = gk
	u = bm
	goto b
aF:
	mP = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[14])))
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if gS == 0 {
		goto cx
	}
	mR = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, l0, gR)
	a = m.M
	a2 = mR
cy:
	if a2 == 0 {
		goto ae
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[10])))
	gT = Fn548(m, a2, mU, 1)
	a = m.M
	if 0 <= gT {
		goto cz
	}
	q = d
	r = e
	s = f
	t = 3139
	u = a2
	goto b
cu:
	mv = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	a0 = mv
	goto cv
cw:
	gl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gl {
		goto aH
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gm
	if gm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aH:
	mA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mB = m.G17
	if mA != mB {
		goto cA
	}
	gn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gn <= 1073741823 {
		goto cB
	}
	al = Z
K:
	gs = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if gs != -1 {
		goto cC
	}
	q = d
	r = e
	s = f
	t = gk
	u = al
	goto b
aI:
	if 1073741823 < ec {
		al = dB
		goto K
	}
	gr = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gr
	if gr != 0 {
		al = dB
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	al = dB
	goto K
cA:
	gq = m.Env.PyObject_Str(m, Z)
	a = m.M
	if gq == 0 {
		eP = Z
		eQ = dA
		goto I
	}
	mC = *(*int32)(unsafe.Add(a, uint32(Z)))
	dB = gq
	ec = mC
	goto aI
cB:
	gp = gn + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gp
	dB = Z
	ec = gp
	goto aI
cC:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto aJ
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	bn = m.Env.PyLong_FromSsize_t(m, gs)
	a = m.M
	if bn == 0 {
		goto ac
	}
	gv = Fn403(m, f, bn)
	a = m.M
	if !(0 <= gv) {
		q = d
		r = e
		s = f
		t = 3136
		u = bn
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gw {
		goto aK
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gx
	if gx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aK:
	if gv == 0 {
		goto aF
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[17])))
	ac = Fn383(m, mE)
	a = m.M
	if ac == 0 {
		goto ad
	}
	mF = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[15])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if gz == 0 {
		goto cD
	}
	mH = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	a1 = mH
cE:
	gA = 3138
	if a1 != 0 {
		goto cF
	}
	gB = 0
	bO = gA
	bP = gB
	bQ = ac
	bR = gB
	goto i
cD:
	mI = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	a1 = mI
	goto cE
cF:
	ed = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[10])))
	cq = Fn549(m, a1, mK, 1, ed)
	a = m.M
	if cq == ed {
		bO = gA
		bP = ed
		bQ = ac
		bR = a1
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gC {
		goto aL
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gD
	if gD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = m.G43
	if mL == mM {
		goto cG
	}
	eg = 0
	gI = b + 48 | 4
	gJ = -2147483645
	cr = ac
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eg
	gK = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	dC = Fn400(m, cr, gI, gJ)
	a = m.M
	Fn369(m, eg)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gL {
		goto aM
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = gM
	if gM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aM:
	gN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gN {
		goto aN
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO
	if gO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aN:
	if dC == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gP {
		dT = dC
		goto p
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gQ
	w = 0
	if gQ == w {
		cK = dC
		cL = w
		cM = w
		cN = w
		cO = w
		cP = w
		cQ = w
		goto l
	}
	o = dC
	Q = w
	R = w
	S = w
	T = w
	U = w
	V = w
	goto f
cG:
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gE + 1
cI:
	gF = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gF + 1
cJ:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aO:
	eg = ef
	gI = b + 48
	gJ = 4
	cr = ee
	goto cH
cx:
	mS = m.Env.PyObject_GetAttr(m, l0, gR)
	a = m.M
	a2 = mS
	goto cy
cz:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto aP
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	if gT == 0 {
		goto aQ
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
cK:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[19])))
	bo = m.Env.PyObject_VectorcallMethod(m, mW, b+48, int32(-2147483647), eh)
	a = m.M
	Fn369(m, c)
	a = m.M
	if bo != 0 {
		goto cL
	}
	W = eh
	X = 3139
	goto c
aQ:
	ne = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[14])))
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if hw == 0 {
		goto cM
	}
	ng = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	a3 = ng
cN:
	if a3 == 0 {
		goto ah
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[5])))
	hx = 0
	hy = Fn548(m, a3, nj, hx)
	a = m.M
	if hx <= hy {
		goto cO
	}
	q = d
	r = e
	s = f
	t = 3142
	u = a3
	goto b
cL:
	bp = m.Env.PyNumber_Negative(m, bo)
	a = m.M
	if bp == 0 {
		q = d
		r = e
		s = f
		t = 3139
		u = bo
		goto b
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gX {
		goto aR
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gY
	if gY != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aR:
	ei = 0
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[10])))
	bq = Fn549(m, bp, mY, 1, ei)
	a = m.M
	if bq == ei {
		km = bp
		goto af
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gZ {
		goto aS
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = g0
	if g0 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aS:
	g1 = 3139
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[16])))
	aa = Fn702(m, bq, m0, 3)
	a = m.M
	if aa == 0 {
		q = d
		r = e
		s = f
		t = g1
		u = bq
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g2 {
		goto aT
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g3
	if g3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	m1 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	m2 = m.G17
	if m1 != m2 {
		goto cP
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if g4 <= 1073741823 {
		goto cQ
	}
	am = aa
L:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if g8 != -1 {
		goto cR
	}
	q = d
	r = e
	s = f
	t = g1
	u = am
	goto b
aU:
	if 1073741823 < ej {
		am = dD
		goto L
	}
	g7 = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g7
	if g7 != 0 {
		am = dD
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	am = dD
	goto L
cP:
	g6 = m.Env.PyObject_Str(m, aa)
	a = m.M
	if g6 == 0 {
		km = aa
		goto af
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	dD = g6
	ej = m3
	goto aU
cQ:
	g5 = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g5
	dD = aa
	ej = g5
	goto aU
cR:
	g9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g9 {
		goto aV
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ha
	if ha != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aV:
	br = m.Env.PyLong_FromSsize_t(m, g8)
	a = m.M
	if br == 0 {
		goto ae
	}
	hb = Fn403(m, f, br)
	a = m.M
	if !(0 <= hb) {
		q = d
		r = e
		s = f
		t = 3139
		u = br
		goto b
	}
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto aW
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	if hb == 0 {
		goto aQ
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[17])))
	ad = Fn383(m, m5)
	a = m.M
	if ad == 0 {
		goto ag
	}
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < he {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = he + 1
cS:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[19])))
	bs = m.Env.PyObject_VectorcallMethod(m, m7, b+48, int32(-2147483647), ek)
	a = m.M
	Fn369(m, c)
	a = m.M
	if bs == 0 {
		cs = 0
		b7 = cs
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = cs
		cd = 3141
		ce = ad
		cf = cs
		cg = cs
		ch = cs
		ci = ek
		goto m
	}
	hf = 0
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[10])))
	ct = Fn394(m, bs, m9, 1, hf)
	a = m.M
	if ct == 0 {
		eR = bs
		eS = 3141
		eT = ad
		eU = hf
		goto H
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hg {
		goto aX
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hh
	if hh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aX:
	na = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nb = m.G43
	if na == nb {
		goto cT
	}
	en = 0
	hm = b + 48 | 4
	cu = ad
	hn = -2147483645
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	ho = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	dE = Fn400(m, cu, hm, hn)
	a = m.M
	Fn369(m, en)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hp {
		goto aY
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hq
	if hq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aY:
	hr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aZ:
	if dE == 0 {
		goto ag
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		dT = dE
		goto p
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hu
	x = 0
	if hu == x {
		cK = dE
		cL = x
		cM = x
		cN = x
		cO = x
		cP = x
		cQ = x
		goto l
	}
	o = dE
	Q = x
	R = x
	S = x
	T = x
	U = x
	V = x
	goto f
cT:
	el = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	em = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hi {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hi + 1
cV:
	hj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hj {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hj + 1
cW:
	hk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hk {
		goto a0
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hl
	if hl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	en = em
	hm = b + 48
	cu = el
	hn = 4
	goto cU
cM:
	nh = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	a3 = nh
	goto cN
cO:
	hz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hz {
		goto a1
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hA
	if hA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a1:
	if hy == 0 {
		goto a2
	}
	bt = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bt == 0 {
		goto ah
	}
	hB = Fn575(m, f, bt)
	a = m.M
	if 0 <= hB {
		goto cX
	}
	q = d
	r = e
	s = f
	t = 3142
	u = bt
	goto b
a2:
	ny = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[14])))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if h0 == 0 {
		goto cY
	}
	nA = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, l0, hZ)
	a = m.M
	a4 = nA
cZ:
	if a4 == 0 {
		goto am
	}
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[10])))
	h1 = Fn548(m, a4, nD, 1)
	a = m.M
	if 0 <= h1 {
		goto c0
	}
	q = d
	r = e
	s = f
	t = 3145
	u = a4
	goto b
cX:
	hC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hC {
		goto a3
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hD
	if hD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a3:
	if hB == 0 {
		goto a2
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[17])))
	ab = Fn383(m, nl)
	a = m.M
	if ab == 0 {
		goto ai
	}
	hE = 0
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[10])))
	bu = Fn394(m, e, nn, 1, hE)
	a = m.M
	if bu == 0 {
		kj = 3144
		kk = hE
		kl = ab
		goto aj
	}
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[20])))
	bv = m.Env.PyNumber_Multiply(m, np, bu)
	a = m.M
	if bv == 0 {
		ki = bu
		goto ak
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hF {
		goto a4
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hG
	if hG != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a4:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[18])))
	bw = m.Env.PyNumber_Add(m, nr, bv)
	a = m.M
	if bw == 0 {
		kh = bv
		goto al
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hH {
		goto a5
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI
	if hI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a5:
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[18])))
	bx = m.Env.PyNumber_Add(m, bw, nt)
	a = m.M
	if bx == 0 {
		ki = bw
		goto ak
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hJ {
		goto a6
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hK
	if hK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a6:
	cv = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if cv == 0 {
		kh = bx
		goto al
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	nv = m.G43
	if nu == nv {
		goto c1
	}
	eq = 0
	hP = b + 48 | 4
	hQ = -2147483645
	cw = ab
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cv
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	dF = Fn400(m, cw, hP, hQ)
	a = m.M
	Fn369(m, eq)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a7:
	hT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hT {
		goto a8
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hU
	if hU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a8:
	hV = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hV {
		goto a9
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hW
	if hW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a9:
	if dF == 0 {
		goto ai
	}
	hX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hX {
		dT = dF
		goto p
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hY
	y = 0
	if hY == y {
		cK = dF
		cL = y
		cM = y
		cN = y
		cO = y
		cP = y
		cQ = y
		goto l
	}
	o = dF
	Q = y
	R = y
	S = y
	T = y
	U = y
	V = y
	goto f
c1:
	eo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < hL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = hL + 1
c3:
	hM = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < hM {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = hM + 1
c4:
	hN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hN {
		goto ba
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hO
	if hO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ba:
	eq = ep
	hP = b + 48
	hQ = 4
	cw = eo
	goto c2
cY:
	nB = m.Env.PyObject_GetAttr(m, l0, hZ)
	a = m.M
	a4 = nB
	goto cZ
c0:
	h2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h2 {
		goto bb
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h3
	if h3 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bb:
	if h1 == 0 {
		goto bc
	}
	by = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if by == 0 {
		goto am
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[10])))
	bz = Fn394(m, by, nF, 1, 0)
	a = m.M
	if bz != 0 {
		goto c5
	}
	q = d
	r = e
	s = f
	t = 3145
	u = by
	goto b
bc:
	iw = 3150
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[21])))
	an = Fn383(m, nT)
	a = m.M
	if an != 0 {
		goto c6
	}
	W = 0
	X = iw
	goto c
c5:
	h4 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bd:
	h6 = 0
	h7 = Fn575(m, f, bz)
	a = m.M
	if !(h6 <= h7) {
		kj = 3145
		kk = h6
		kl = bz
		goto aj
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h8 {
		goto be
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = h9
	if h9 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
be:
	if h7 == 0 {
		goto bc
	}
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[17])))
	N = Fn383(m, nH)
	a = m.M
	if N == 0 {
		goto an
	}
	ia = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[10])))
	bA = Fn549(m, e, nJ, 1, ia)
	a = m.M
	if bA == 0 {
		bO = 3147
		bP = ia
		bQ = N
		bR = 0
		goto i
	}
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[22])))
	a5 = m.Env.PyNumber_Multiply(m, nL, bA)
	a = m.M
	if a5 == 0 {
		ib = 0
		dV = e
		dW = f
		bU = bA
		dX = 3147
		dY = ib
		dZ = N
		d0 = ib
		goto o
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ic {
		goto bf
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = id
	if id != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bf:
	bB = m.Env.PyNumber_Negative(m, e)
	a = m.M
	if bB == 0 {
		bO = 3147
		bP = a5
		bQ = N
		bR = 0
		goto i
	}
	ie = 0
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[10])))
	cx = Fn394(m, bB, nN, 1, ie)
	a = m.M
	if cx == 0 {
		dV = e
		dW = f
		bU = bB
		dX = 3147
		dY = a5
		dZ = N
		d0 = ie
		goto o
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto bg
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ih
	if ih != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bg:
	nO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	nP = m.G43
	if nO == nP {
		goto c7
	}
	et = 0
	im = b + 48 | 4
	in = -2147483645
	cy = N
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cx
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	dG = Fn400(m, cy, im, in)
	a = m.M
	Fn369(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < io {
		goto bh
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ip
	if ip != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	iq = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iq {
		goto bi
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ir
	if ir != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bi:
	is = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < is {
		goto bj
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = it
	if it != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bj:
	if dG == 0 {
		goto an
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		dT = dG
		goto p
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	z = 0
	if iv == z {
		cK = dG
		cL = z
		cM = z
		cN = z
		cO = z
		cP = z
		cQ = z
		goto l
	}
	o = dG
	Q = z
	R = z
	S = z
	T = z
	U = z
	V = z
	goto f
c7:
	er = *(*int32)(unsafe.Add(a, uint32(N)+8))
	es = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ii {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ii + 1
c9:
	ij = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ij {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ij + 1
da:
	ik = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ik {
		goto bk
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = il
	if il != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	et = es
	im = b + 48
	in = 4
	cy = er
	goto c8
c6:
	nU = *(*int32)(unsafe.Add(a, uint32(an)+4))
	nV = m.G43
	if nU == nV {
		goto db
	}
	cz = an
	ew = 0
	iB = b + 52
	iC = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ew
	g = Fn400(m, cz, iB, iC)
	a = m.M
	Fn369(m, ew)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iD {
		goto bl
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iE
	if iE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bl:
	ex = 0
	if g == ex {
		W = ex
		X = iw
		goto c
	}
	nW = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[23])))
	nX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if iG == 0 {
		goto dd
	}
	nY = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, g, iF)
	a = m.M
	ae = nY
de:
	if ae != 0 {
		goto df
	}
	cA = 0
	A = cA
	B = c
	C = d
	D = e
	E = ex
	F = f
	G = cA
	H = 3151
	I = cA
	J = cA
	K = cA
	L = g
	goto a
db:
	eu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ix {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = ix + 1
dg:
	iy = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < iy {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = iy + 1
dh:
	iz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iz {
		goto bm
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iA
	if iA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bm:
	cz = eu
	ew = ev
	iB = b + 48
	iC = 2
	goto dc
dd:
	nZ = m.Env.PyObject_GetAttr(m, g, iF)
	a = m.M
	ae = nZ
	goto de
df:
	n0 = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[24])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if iI == 0 {
		goto di
	}
	n2 = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, g, iH)
	a = m.M
	k = n2
dj:
	if k != 0 {
		goto dk
	}
	bC = 0
	c6 = bC
	c7 = c
	c8 = d
	c9 = e
	da = f
	db = bC
	dc = 3151
	dd = bC
	de = bC
	df = bC
	dg = bC
	dh = g
	di = ae
	goto G
di:
	n3 = m.Env.PyObject_GetAttr(m, g, iH)
	a = m.M
	k = n3
	goto dj
dk:
	n4 = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[25])))
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if iK == 0 {
		goto dl
	}
	n6 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, g, iJ)
	a = m.M
	a6 = n6
dm:
	if a6 != 0 {
		goto dn
	}
	kf = 0
	kg = 3152
	goto ao
dl:
	n7 = m.Env.PyObject_GetAttr(m, g, iJ)
	a = m.M
	a6 = n7
	goto dm
dn:
	iL = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[10])))
	iM = Fn548(m, a6, n9, 1)
	a = m.M
	if !(iL <= iM) {
		iN = 0
		dO = iN
		dP = 3152
		dQ = iL
		bJ = a6
		dR = iN
		dS = ae
		goto q
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iO {
		goto bn
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iP
	if iP != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bn:
	if iM != 0 {
		goto do
	}
	i = ae
M:
	oa = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[16])))
	iS = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < iS {
		ez = ey
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = iS + 1
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[16])))
	ez = oc
dp:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[26])))
	iT = Fn383(m, oe)
	a = m.M
	if iT != 0 {
		goto dq
	}
	eA = 0
	A = ez
	B = c
	C = d
	D = e
	E = eA
	F = f
	G = eA
	H = 3160
	I = eA
	J = k
	K = i
	L = g
	goto a
do:
	dH = m.Env.PyNumber_Negative(m, ae)
	a = m.M
	if dH == 0 {
		kf = 0
		kg = 3153
		goto ao
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iQ {
		i = dH
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iR
	if iR != 0 {
		i = dH
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = dH
	goto M
dq:
	iU = b + 48 | 4
	eB = 0
	j = ez
	ai = iT
	ao = eB
	ap = eB
dr:
	cB = Fn627(m, e, j)
	a = m.M
	if cB != 0 {
		goto ds
	}
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = ao
	ay = 3160
	az = eB
	aA = ap
	aB = k
	aC = i
	aD = g
	aE = ai
	aF = 0
	goto h
dt:
	jO = 3165
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[17])))
	aj = Fn383(m, oM)
	a = m.M
	if aj == 0 {
		dL = cD
		dM = jO
		goto s
	}
	oN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oO = m.G17
	if oN != oO {
		goto du
	}
	jP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jP {
		bI = h
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jP + 1
	bI = h
	goto J
dv:
	A = eJ
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = p
	H = i5
	I = h
	J = k
	K = i
	L = g
	goto a
ds:
	of = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	og = m.G43
	if of == og {
		goto dw
	}
	eE = 0
	iZ = -2147483645
	i0 = iU
	cC = ai
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cB
	n = Fn400(m, cC, i0, iZ)
	a = m.M
	Fn369(m, eE)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i1 {
		goto bo
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2
	if i2 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bo:
	i3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i3 {
		goto bp
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i4
	if i4 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bp:
	cD = 0
	i5 = 3160
	if n != 0 {
		goto dy
	}
	A = j
	B = c
	C = d
	D = e
	E = cD
	F = f
	G = ao
	H = i5
	I = ap
	J = k
	K = i
	L = g
	goto a
dw:
	eC = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < iV {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = iV + 1
dz:
	iW = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iW {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iW + 1
dA:
	iX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iX {
		goto bq
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iY
	if iY != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bq:
	eE = eD
	iZ = 4
	i0 = b + 48
	cC = eC
	goto dx
dy:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oh = m.G21
	if i6 == oh {
		goto dB
	}
	oi = m.G20
	if i6 != oi {
		goto dC
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i7 != 2 {
		cE = i7
		goto br
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i9 {
		ja = i8
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = i9 + 1
	oj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ja = oj
dD:
	eF = *(*int32)(unsafe.Add(a, uint32(ja)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if jb <= 1073741823 {
		jh = jb
		eH = eF
		ji = dI
		goto bs
	}
	cF = eF
	cG = dI
bt:
	jj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jj {
		p = cF
		h = cG
		goto u
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jk
	if jk == 0 {
		jp = n
		jq = cF
		jr = cG
		goto bu
	}
	p = cF
	h = cG
u:
	Fn369(m, ap)
	a = m.M
	Fn369(m, ao)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ov = m.G17
	if ou != ov {
		goto dE
	}
	js = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < js {
		a8 = h
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = js + 1
	a8 = h
bv:
	ju = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if ju == -1 {
		dN = a8
		goto r
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jv {
		goto bw
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jw
	if jw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bw:
	bD = m.Env.PyLong_FromSsize_t(m, ju)
	a = m.M
	if bD == 0 {
		goto as
	}
	bE = Fn678(m, bD, e)
	a = m.M
	if bE == 0 {
		dN = bD
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jx {
		goto bx
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jy
	if jy != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bx:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[10])))
	bF = Fn394(m, bE, ox, 1, 0)
	a = m.M
	if bF != 0 {
		goto dF
	}
	b7 = j
	b8 = c
	b9 = d
	ca = e
	cb = f
	cc = p
	cd = 3161
	ce = bE
	cf = h
	cg = k
	ch = i
	ci = g
	goto m
bu:
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
	p = jq
	h = jr
	goto u
dG:
	jl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jl {
		goto by
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jm
	if jm != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
by:
	or = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(or)+112))
	a7 = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if a7 != 0 {
		goto dH
	}
	j6 = 0
	goto aq
bz:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dC:
	O = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if O != 0 {
		goto dG
	}
	goto bz
bs:
	*(*int32)(unsafe.Add(a, uint32(eH))) = jh + 1
	cF = eH
	cG = ji
	goto bt
dI:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jf {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jf + 1
dJ:
	eG = *(*int32)(unsafe.Add(a, uint32(n)+20))
	jg = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741824 <= jg {
		cF = eG
		cG = dJ
		goto bt
	}
	jh = jg
	eH = eG
	ji = dJ
	goto bs
br:
	if cE < 3 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ok = m.G1
	ol = m.G25
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, ok+124907, b)
	a = m.M
	goto bz
dB:
	jc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jc == 2 {
		goto dI
	}
	cE = jc
	goto br
dK:
	if cE < 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	jd = m.G1
	if cE == 1 {
		goto dM
	}
	je = 30796
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jd + je
	oo = m.G25
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, jd+60307, b+16)
	a = m.M
dL:
	dO = j
	dP = 3160
	dQ = ao
	bJ = n
	dR = ap
	dS = i
	goto q
dM:
	je = 125401
	goto dN
dH:
	cH = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if cH == 0 {
		j6 = 1
		goto aq
	}
	os = m.T0[eI].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ot = Fn558(m, os)
	a = m.M
	if !(0 <= ot) {
		as = j
		at = c
		au = d
		av = e
		aw = f
		ax = ao
		ay = 3160
		az = cH
		aA = ap
		aB = k
		aC = i
		aD = g
		aE = a7
		aF = O
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jn {
		p = cH
		h = a7
		goto u
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jo
	if jo != 0 {
		p = cH
		h = a7
		goto u
	}
	jp = O
	jq = cH
	jr = a7
	goto bu
dE:
	jt = m.Env.PyObject_Str(m, h)
	a = m.M
	if jt == 0 {
		goto as
	}
	a8 = jt
	goto bv
dF:
	jz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jz {
		goto bA
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jA
	if jA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bA:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[27])))
	oA = m.G5
	bG = m.Env.PyNumber_Power(m, oz, bF, oA)
	a = m.M
	if bG == 0 {
		dN = bF
		goto r
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jB {
		goto bB
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jC
	if jC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bB:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[28])))
	bH = Fn570(m, oC, bG, 5)
	a = m.M
	if bH == 0 {
		b7 = j
		b8 = c
		b9 = d
		ca = e
		cb = f
		cc = p
		cd = 3161
		ce = bG
		cf = h
		cg = k
		ch = i
		ci = g
		goto m
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jD {
		goto bC
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jE
	if jE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bC:
	af = m.Env.PyNumber_Remainder(m, h, bH)
	a = m.M
	if af == 0 {
		dN = bH
		goto r
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jF {
		goto bD
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jG
	if jG != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	oD = m.G31
	if af == oD {
		goto bE
	}
	oE = m.G30
	if af == oE {
		goto bE
	}
	oF = m.G5
	if af != oF {
		goto dO
	}
bE:
	oG = m.G31
	jI = base.B2i32(af == oG)
dP:
	jJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jJ {
		goto bF
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jK
	if jK != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bF:
	if jI != 0 {
		goto dt
	}
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[16])))
	eJ = Fn549(m, j, oI, 3, 1)
	a = m.M
	if eJ != 0 {
		goto dQ
	}
	dL = cD
	dM = 3163
	goto s
dO:
	jH = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= jH {
		jI = jH
		goto dP
	}
	bV = j
	bW = c
	bX = d
	bY = e
	bZ = f
	b0 = p
	b1 = 3161
	b2 = af
	b3 = h
	b4 = k
	b5 = i
	b6 = g
	goto k
dQ:
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jL {
		goto bG
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jM
	if jM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[26])))
	jN = Fn383(m, oK)
	a = m.M
	if jN != 0 {
		j = eJ
		ai = jN
		ao = p
		ap = h
		goto dr
	}
	goto dv
du:
	jQ = m.Env.PyObject_Str(m, h)
	a = m.M
	if jQ != 0 {
		bI = jQ
		goto J
	}
	jR = 0
	as = j
	at = c
	au = d
	av = e
	aw = f
	ax = p
	ay = 3165
	az = jR
	aA = h
	aB = k
	aC = i
	aD = g
	aE = aj
	aF = jR
	goto h
b1:
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jT
	P = 0
	if jT != 0 {
		a9 = P
		ba = c
		bb = b
		bc = q
		bd = r
		be = s
		bf = P
		cj = t
		bg = P
		bh = P
		bi = P
		bj = P
		goto g
	}
	kS = c
	kT = b
	kU = q
	kV = r
	kW = P
	kX = s
	kY = P
	kZ = t
	k0 = u
	k1 = P
	k2 = P
	k3 = P
	k4 = P
	goto V
bY:
	eK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jU {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = jU + 1
dR:
	jV = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jV {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jV + 1
dS:
	jW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jW {
		goto bH
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jX
	if jX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bH:
	eM = eL
	jY = 4
	cJ = eK
	jZ = b + 48
	goto bZ
b0:
	j4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j4 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j5
	if j5 != 0 {
		o = dK
		Q = k
		R = i
		S = g
		T = p
		U = h
		V = j
		goto f
	}
	cK = dK
	cL = k
	cM = i
	cN = g
	cO = p
	cP = h
	cQ = j
	goto l
bW:
	ka = 125401
	goto bX
bU:
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ko {
		goto bI
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kp
	if kp != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bI:
	kq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kq {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kq + 1
dT:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[29])))
	cR = Fn383(m, o0)
	a = m.M
	if cR == 0 {
		kr = 0
		as = V
		at = v
		au = o
		av = e
		aw = f
		ax = T
		ay = 3170
		az = kr
		aA = U
		aB = Q
		aC = R
		aD = S
		aE = v
		aF = kr
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	ks = 0
	bM = m.Env.PyObject_VectorcallMethod(m, o2, b+48, int32(-2147483646), ks)
	a = m.M
	Fn369(m, v)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kt {
		goto bJ
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ku
	if ku != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bJ:
	if bM != 0 {
		goto dU
	}
	kC = ks
	kD = 3170
dV:
	A = V
	B = v
	C = o
	D = e
	E = kC
	F = f
	G = T
	H = kD
	I = U
	J = Q
	K = R
	L = S
	goto a
dU:
	kv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kv {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kv + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[31])))
	bN = m.Env.PyObject_VectorcallMethod(m, o4, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn369(m, o)
	a = m.M
	if bN == 0 {
		kC = bM
		kD = 3171
		goto dV
	}
	kw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kw {
		goto bK
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kx
	if kx != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bK:
	o5 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[32])))
	o6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(o6)+76))
	if kz == 0 {
		goto dX
	}
	o7 = m.T0[kz].(func(*base.Module, int32, int32, int32) int32)(m, v, ky, bM)
	a = m.M
	kA = o7
dY:
	if 0 <= kA {
		goto dZ
	}
	A = V
	B = v
	C = bN
	D = e
	E = bM
	F = f
	G = T
	H = 3172
	I = U
	J = Q
	K = R
	L = S
	goto a
dX:
	o8 = m.Env.PyObject_SetAttr(m, v, ky, bM)
	a = m.M
	kA = o8
	goto dY
dZ:
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = kB + 1
d0:
	aK = V
	aL = v
	aM = b
	ag = bN
	aN = e
	aO = bM
	aP = f
	aQ = T
	aR = bN
	aS = U
	aT = Q
	aU = R
	aV = S
	goto d
}
func Fn5957(m *base.Module, l0 int32) int32 {
	a := m.M
	var wU, b, wV, jH, wW, wX, wY, jI, jJ, gr, g6, jK, jL, jM, jN, jO int32
	var jP, g7, wZ, w0, w1, w2, g8, jQ, g9, jR, w3, jS, ha, w4, jT, w5 int32
	var jU, jV, jW, jX, jY, jZ, j0, hb, aj, e5, j1, j2, hc, w6, w7, dJ int32
	var gs, cd, w8, w9, j3, j4, xa, j5, j6, hd, e6, xb, xc, he, gt, hf int32
	var hg, gu, gv, hh, gw, hi, hj, xd, xe, j7, j8, gx, xf, gy, j9, ka int32
	var xg, kb, kc, xh, bK, kd, xi, ke, xj, kf, xk, kg, xl, kh, xm, ki int32
	var xn, kj, xo, kk, kl, km, hk, kn, ko, xp, xq, xr, kp, xs, kq, xt int32
	var kr, e7, ks, kt, ku, kv, xu, xv, hl, xw, xx, xy, kw, kx, ky, kz int32
	var kA, kB, kC, xz, xA, xB, xC, xD, xE, hm, xF, xG, xH, xI, hn, xJ int32
	var xK, kD, xL, xM, ba, ho, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW int32
	var xX, xY, xZ, x0, hp, x1, x2, hq, x3, aR, kE, kF, gz, kG, dK, kH int32
	var x4, x5, x6, kI, kJ, dL, kK, x7, x8, x9, kL, kM, kN, kO, kP, ya int32
	var hr, hs, yb, ce, kQ, yc, kR, dM, kS, yd, ye, yf, kT, kU, kV, kW int32
	var e8, yg, yh, yi, gA, kX, yj, u, e9, kY, kZ, k0, k1, aS, k2, dN int32
	var k3, yk, yl, ym, k4, k5, dO, k6, yn, yo, yp, k7, k8, dP, k9, yq int32
	var yr, ys, la, lb, dQ, lc, yt, yu, yv, ld, le, dR, lf, yw, yx, yy int32
	var lg, lh, li, lj, ht, yz, lk, yA, yB, cf, ll, yC, lm, dS, ln, yD int32
	var yE, yF, lo, lp, lq, lr, hu, yG, ls, yH, yI, cg, lt, yJ, lu, dT int32
	var lv, yK, yL, yM, lw, lx, ly, lz, hv, yN, aw, yO, yP, ch, lA, yQ int32
	var lB, dU, lC, yR, yS, yT, lD, lE, lF, lG, yU, yV, aT, yW, yX, yY int32
	var yZ, lH, lI, lJ, lK, lL, hw, y0, y1, lM, y2, ci, lN, y3, lO, dV int32
	var lP, y4, y5, y6, lQ, lR, lS, lT, lU, y7, y8, fa, lV, y9, za, dW int32
	var lW, lX, lY, lZ, zb, zc, zd, l1, l2, ze, zf, dX, hx, zg, l3, zh int32
	var cj, l4, dY, l5, l6, l7, l8, l9, fb, ma, mb, zi, zj, zk, mc, md int32
	var zl, zm, dZ, hy, zn, me, zo, ck, mf, d0, mg, mh, mi, mj, mk, gB int32
	var cl, ml, zp, zq, zr, mm, mn, zs, zt, aU, gC, zu, zv, bb, zw, zx int32
	var cm, gD, zy, zz, d1, hz, d2, hA, mo, mp, mq, mr, H, ms, mt, mu int32
	var mv, mw, mx, my, hB, i, hC, mz, mA, hD, r, hE, hF, mB, zA, zB int32
	var f, mC, zC, zD, mD, mE, gE, bc, mF, mG, zE, zF, zG, hG, fc, zH int32
	var zI, zJ, zK, bd, zL, fd, zM, zN, zO, mH, zP, zQ, mI, mJ, mK, mL int32
	var gF, be, hH, mM, zR, zS, zT, fe, zU, zV, zW, zX, bf, zY, ff, zZ int32
	var z0, z1, mN, z2, z3, mO, mP, mQ, mR, hI, d3, z4, z5, bL, bg, mS int32
	var hJ, mT, z6, z7, z8, fg, z9, Aa, Ab, Ac, cn, Ad, fh, mU, co, mV int32
	var mW, mX, mY, Ae, Af, Ag, mZ, Ah, Ai, m0, m1, m2, m3, gG, m4, Aj int32
	var Ak, cp, Al, m5, m6, Am, An, Ao, m7, m8, m9, na, nb, nc, nd, ne int32
	var Ap, Aq, aV, nf, hK, Ar, As, bh, At, Au, cq, hL, ng, Av, Aw, d4 int32
	var d5, nh, ni, nj, nk, P, nl, nm, nn, no, np, nq, nr, gH, D, ns int32
	var nt, hM, Y, nu, hN, nv, Ax, Ay, I, nw, Az, AA, nx, ny, nz, hO int32
	var AB, AC, cr, bi, nA, nB, AD, AE, AF, hP, nC, AG, AH, AI, fi, AJ int32
	var AK, AL, AM, cs, AN, fj, nD, ct, nE, nF, nG, nH, AO, AP, AQ, nI int32
	var AR, AS, nJ, nK, nL, nM, hQ, AT, AU, cu, AV, nN, nO, AW, AX, AY int32
	var nP, nQ, nR, nS, nT, nU, nV, nW, AZ, A0, cv, hR, nX, A1, A2, d6 int32
	var bj, nY, nZ, n0, n1, hS, hT, A3, A4, cw, n2, A5, A6, d7, d8, n3 int32
	var n4, n5, n6, n7, J, n8, n9, oa, ob, oc, ak, od, oe, of, aW, gI int32
	var hU, hV, og, A7, A8, bk, oh, A9, Ba, oi, oj, gJ, Bb, Bc, cx, Bd int32
	var ok, ol, Be, Bf, Bg, om, on, oo, op, oq, or, os, ot, Bh, Bi, cy int32
	var Bj, Bk, d9, ea, ou, ov, ow, ox, Q, oy, oz, oA, gK, al, oB, oC int32
	var hW, aX, hX, hY, oD, Bl, Bm, bl, oE, Bn, Bo, oF, oG, hZ, Bp, Bq int32
	var cz, Br, oH, oI, Bs, Bt, Bu, oJ, oK, oL, oM, oN, oO, oP, oQ, Bv int32
	var Bw, cA, oR, oS, Bx, By, eb, oT, oU, oV, oW, ec, oX, oY, oZ, o0 int32
	var o1, o2, K, h0, o3, o4, o5, am, o6, o7, o8, o9, h1, aY, h2, h3 int32
	var pa, Bz, BA, bm, pb, BB, BC, pc, pd, pe, gL, BD, BE, cB, BF, pf int32
	var pg, BG, BH, BI, ph, pi, pj, pk, pl, pm, pn, po, ax, BJ, BK, cC int32
	var pp, h4, BL, BM, ed, ay, pq, pr, ps, pt, h5, bM, BN, BO, cD, BP int32
	var BQ, ee, bn, pu, pv, pw, px, h6, BR, BS, cE, BT, BU, ef, eg, py int32
	var pz, pA, pB, R, pC, pD, pE, pF, pG, pH, pI, h7, v, pJ, pK, h8 int32
	var S, pL, h9, pM, BV, BW, E, pN, BX, BY, pO, pP, pQ, ia, BZ, B0 int32
	var bN, bo, ib, pR, pS, B1, B2, B3, fk, B4, B5, B6, B7, cF, B8, fl int32
	var pT, cG, pU, pV, pW, pX, pY, B9, Ca, Cb, pZ, Cc, Cd, p0, p1, p2 int32
	var p3, p4, gM, Ce, Cf, cH, Cg, p5, p6, Ch, Ci, Cj, p7, p8, p9, qa int32
	var qb, qc, qd, qe, Ck, Cl, cI, qf, ic, Cm, Cn, eh, T, qg, qh, qi int32
	var qj, qk, gN, g, ql, qm, id, h, ie, ig, qn, Co, Cp, e, qo, Cq int32
	var Cr, qp, qq, bp, qr, qs, qt, qu, Cs, Ct, Cu, ih, fm, Cv, Cw, Cx int32
	var Cy, bq, Cz, fn, CA, CB, CC, qv, CD, CE, qw, qx, qy, qz, ii, br int32
	var qA, ij, qB, CF, CG, CH, fo, CI, CJ, CK, CL, bs, CM, fp, CN, CO int32
	var CP, qC, CQ, CR, qD, qE, qF, qG, CS, CT, bt, gO, aP, ik, qH, qI int32
	var CU, CV, CW, il, qJ, CX, CY, CZ, fq, C0, C1, C2, C3, bO, C4, C5 int32
	var im, qK, fr, qL, cJ, qM, qN, qO, qP, C6, C7, C8, qQ, C9, Da, qR int32
	var qS, qT, qU, in, Db, Dc, cK, Dd, qV, qW, De, Df, Dg, qX, qY, qZ int32
	var q0, q1, q2, q3, q4, Dh, Di, cL, q5, io, Dj, Dk, ei, U, q6, q7 int32
	var q8, q9, ra, ip, s, rb, rc, iq, L, rd, ir, re, Dl, Dm, w, rf int32
	var Dn, Do, rg, rh, Dp, Dq, bu, gP, aQ, ri, rj, rk, Dr, Ds, Dt, is int32
	var rl, Du, Dv, Dw, fs, Dx, Dy, Dz, DA, cM, DB, ft, rm, cN, rn, ro int32
	var rp, rq, rr, DC, DD, DE, rs, DF, DG, rt, ru, rv, rw, rx, gQ, DH int32
	var DI, cO, DJ, ry, rz, DK, DL, DM, rA, rB, rC, rD, rE, rF, rG, rH int32
	var DN, DO, cP, rI, it, DP, DQ, ej, V, rJ, rK, rL, rM, rN, gR, N int32
	var rO, rP, iu, ac, iv, iw, rQ, DR, DS, W, rR, DT, DU, rS, rT, DV int32
	var DW, cQ, bP, rU, rV, DX, DY, DZ, fu, D0, D1, D2, D3, cR, D4, fv int32
	var rW, cS, rX, rY, rZ, r0, D5, D6, D7, r1, D8, D9, r2, r3, r4, r5 int32
	var ix, Ea, Eb, cT, Ec, r6, r7, Ed, Ee, Ef, r8, r9, sa, sb, sc, sd int32
	var se, sf, Eg, Eh, ek, Ei, cU, sg, sh, Ej, Ek, el, em, si, sj, sk int32
	var sl, iy, sm, El, Em, En, sn, so, Eo, Ep, en, Eq, cV, sp, sq, Er int32
	var Es, eo, ep, sr, ss, st, su, iz, sv, Et, Eu, Ev, sw, sx, Ew, Ex int32
	var eq, Ey, cW, sy, sz, iA, sA, Ez, EA, er, es, sB, sC, sD, sE, iB int32
	var sF, EB, EC, ED, sG, sH, EE, EF, et, EG, cX, sI, sJ, EH, EI, eu int32
	var ev, sK, sL, sM, sN, iC, sO, EJ, EK, EL, sP, sQ, EM, EN, ew, EO int32
	var cY, sR, sS, EP, EQ, ex, ey, sT, sU, sV, sW, iD, sX, ER, ES, ET int32
	var sY, sZ, EU, EV, ez, EW, cZ, s0, s1, iE, s2, EX, EY, eA, eB, s3 int32
	var s4, s5, s6, gS, s7, EZ, E0, E1, s8, s9, E2, E3, aZ, ta, E4, E5 int32
	var bv, E6, E7, c0, E8, E9, eC, tb, eD, tc, td, te, tf, tg, O, th int32
	var ti, tj, tk, tl, tm, tn, gT, j, iF, to, tp, tq, F, iG, tr, iH int32
	var ts, Fa, Fb, t, tt, tu, Fc, Fd, tv, tw, tx, iI, Fe, Ff, a0, an int32
	var ty, gU, tz, Fg, Fh, Fi, tA, tB, Fj, Fk, Fl, iJ, tC, Fm, Fn, Fo int32
	var fw, Fp, Fq, Fr, Fs, bQ, Ft, Fu, iK, tD, fx, tE, c1, tF, tG, tH int32
	var tI, Fv, Fw, Fx, tJ, Fy, Fz, tK, tL, tM, tN, iL, FA, FB, c2, FC int32
	var tO, tP, FD, FE, FF, tQ, tR, tS, tT, tU, tV, tW, tX, FG, FH, c3 int32
	var FI, FJ, eE, eF, tY, tZ, t0, t1, t2, G, t3, t4, t5, iM, Z, t6 int32
	var t7, t8, t9, ao, FK, FL, az, ua, ub, uc, FM, X, ud, ue, FN, FO int32
	var uf, ug, uh, iN, FP, FQ, bR, bw, iO, ui, uj, FR, FS, FT, fy, FU int32
	var FV, FW, FX, c4, FY, fz, uk, c5, ul, um, un, uo, up, FZ, F0, F1 int32
	var uq, F2, F3, ur, us, ut, uu, F4, F5, c6, iP, F6, uv, uw, F7, F8 int32
	var F9, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, aa, Ga, Gb, ad, uH int32
	var iQ, Gc, uI, Gd, ab, fA, uJ, Ge, Gf, c7, bS, uK, uL, Gg, Gh, Gi int32
	var fB, Gj, Gk, Gl, Gm, c8, Gn, fC, uM, c9, uN, uO, uP, uQ, Go, Gp int32
	var Gq, uR, Gr, Gs, uS, uT, uU, uV, uW, uX, Gt, Gu, da, Gv, uY, uZ int32
	var Gw, Gx, Gy, u0, u1, u2, u3, u4, u5, u6, u7, Gz, GA, eG, GB, db int32
	var u8, u9, va, vb, GC, GD, eH, vc, eI, vd, ve, vf, vg, vh, vi, GE int32
	var GF, GG, vj, vk, eJ, vl, vm, GH, GI, GJ, vn, vo, vp, vq, vr, vs int32
	var vt, iR, iS, iT, iU, iV, iW, vu, vv, iX, iY, iZ, i0, bT, bU, bV int32
	var bW, bX, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, i1 int32
	var vJ, eK, aA, aB, aC, vK, bY, bZ, b0, b1, b2, b3, fD, fE, fF, fG int32
	var vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, fH int32
	var fI, fJ, fK, fL, eL, eM, eN, eO, eP, eQ, ap, aq, ar, as, at, au int32
	var av, v0, fM, fN, fO, fP, v1, v2, i2, i3, i4, i5, i6, v3, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, v4, v5, v6, jg, v7, v8, v9, wa, dc int32
	var dd, de, gV, gW, gX, gY, wb, jh, ji, jj, jk, jl, wc, jm, wd, jn int32
	var jo, jp, jq, jr, we, wf, wg, wh, ae, af, ag, ah, ai, wi, eR, eS int32
	var eT, eU, eV, eW, eX, js, jt, ju, wj, df, dg, dh, di, dj, dk, jv int32
	var jw, fQ, fR, fS, fT, fU, jx, gZ, g0, g1, g2, g3, wk, wl, wm, wn int32
	var wo, k, l, n, o, p, q, jy, bx, by, aD, aE, aF, aG, jz, dl int32
	var dm, dn, do, dp, dq, dr, wp, bz, bA, bB, fV, ds, dt, du, dv, dw int32
	var dx, dy, dz, b4, b5, b6, b7, b8, b9, ca, cb, cc, wq, wr, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, jA, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ws, wt, f4, f5, f6, f7, f8, f9, ga, gb, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, wu, wv, eY, eZ, e0, e1, e2, e3, e4, dA, dB, dC, dD, dE int32
	var dF, dG, ww, wx, gc, gd, ge, gf, gg, gh, x, y, z, A, B, C int32
	var wy, wz, gi, gj, gk, gl, gm, aH, aI, aJ, aK, aL, wA, wB, gn, gp int32
	var gq, dH, wC, wD, aM, aN, aO, wE, wF, g4, dI, wG, wH, wI, jB, jC int32
	var wJ, wK, GK, GL, GM, jD, jE, wL, wM, wN, wO, c, d, GN, wP, GO int32
	var GP, jF, wQ, g5, GQ, wR, wS, GR, GS, GT, GU, GV, GW, wT, jG int32
	var GX int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = w3, zL, zY, Ad, Al, AN, AV, Bd, Br, BF, B8, Cg, Cz, CM, C4, Dd
	_, _, _, _, _, _, _, _, _, _ = DB, DJ, D4, Ec, Ft, FC, FY, F6, Gn, Gv
	wU = m.G0
	b = wU - 256
	m.G0 = b
	wV = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[33])))
	if jH == 0 {
		goto d3
	}
	if jH != l0 {
		goto d4
	}
	jG = 0
am:
	m.G0 = b + 256
	return jG
d3:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jI {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jI + 1
d5:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[33]))) = l0
	gr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[34]))) = gr
	g6 = 0
	if gr != 0 {
		goto d6
	}
	c = g6
	d = 1
a:
	GN = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[33])))
	if wP == 0 {
		goto d7
	}
	GO = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[34])))
	if c^1|base.B2i32(GP == 0) != 0 {
		g5 = wP
		goto d8
	}
	jF = m.G1
	Fn5984(m, jF+25790, d, jF+1449)
	a = m.M
	wQ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[33])))
	if wQ == 0 {
		goto m
	}
	g5 = wQ
d8:
	GQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[33]))) = 0
	wR = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < wR {
		goto m
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = wS
	if wS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
m:
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[33])))
	if GW != 0 {
		goto d9
	}
	wT = -1
ea:
	jG = wT
	goto am
d4:
	wW = m.G1
	wX = m.G6
	wY = *(*int32)(unsafe.Add(a, uint32(wX)))
	m.Env.PyErr_SetString(m, wY, wW+120675)
	a = m.M
	jG = -1
	goto am
d6:
	jK = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < jK {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = jK + 1
eb:
	jL = m.G1
	jM = m.Env.PyImport_AddModuleRef(m, jL+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[35]))) = jM
	if jM == 0 {
		c = g6
		d = 1
		goto a
	}
	jN = m.G1
	jO = m.Env.PyImport_AddModuleRef(m, jN+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[36]))) = jO
	if jO == 0 {
		c = g6
		d = 1
		goto a
	}
	jP = 0
	g7 = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[33])))
	w0 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[35])))
	w1 = m.Env.PyObject_SetAttrString(m, wZ, g7+106005, w0)
	a = m.M
	if !(jP <= w1) {
		c = jP
		d = 1
		goto a
	}
	w2 = m.G7
	g8 = *(*int32)(unsafe.Add(a, uint32(w2)))
	if g8&-65536 == 51314688 {
		goto ec
	}
	jQ = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(g8) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(g8)>>(uint(jQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	g9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g9 + 25795
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g9 + 61814
	jR = b + 48
	w3 = m.Env.PyOS_snprintf(m, jR, int32(200), g9+92658, b+jQ)
	a = m.M
	jS = 1
	ha = 0
	w4 = m.Env.PyErr_WarnEx(m, ha, jR, jS)
	a = m.M
	if w4 < ha {
		c = ha
		d = jS
		goto a
	}
ec:
	jT = 0
	w5 = m.G1
	jU = m.Env.PyTuple_New(m, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[37]))) = jU
	if jU == 0 {
		c = jT
		d = 1
		goto a
	}
	jV = 0
	jW = m.G1
	jX = m.Env.PyBytes_FromStringAndSize(m, jW+125401, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[38]))) = jX
	if jX == 0 {
		c = jV
		d = 1
		goto a
	}
	jY = 0
	jZ = m.G1
	j0 = m.Env.PyUnicode_FromStringAndSize(m, jZ+125401, jY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[39]))) = j0
	if j0 == 0 {
		c = jY
		d = 1
		goto a
	}
	hb = 0
	aj = m.Env.PyBytes_FromStringAndSize(m, hb, int32(2983))
	a = m.M
	if aj == hb {
		c = hb
		d = 1
		goto a
	}
	e5 = aj + 16
	j1 = 0
	j2 = j1
	hc = j1
ed:
	w6 = m.G1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(w6+376944+hc))))
	dJ = j2
	gs = w7 | 65280
	cd = hc + 1
ee:
	if gs&1 == 0 {
		goto ef
	}
	w8 = m.G1
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(w8+376944+cd))))
	*(*uint8)(unsafe.Add(a, uint32(e5+dJ))) = uint8(w9)
	j3 = 1
	gu = dJ + j3
	gv = cd + j3
eg:
	if 2983 <= uint32(gu) {
		goto eh
	}
	if gs&512 == 0 {
		j2 = gu
		hc = gv
		goto ed
	}
	dJ = gu
	gs = int32(uint32(gs) >> 1)
	cd = gv
	goto ee
eh:
	if gv != 1530 {
		goto ei
	}
	hh = 0
	gw = hh
	hi = hh
	hj = hh
ej:
	xd = m.G1
	xe = int32(*(*uint16)(unsafe.Add(a, uint32(xd+376448+gw))))
	j7 = xe & 511
	j8 = 0
	gx = m.Env.PyUnicode_DecodeUTF8(m, e5+hi, j7, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gx
	if gx == j8 {
		gy = gx
		goto an
	}
	if uint32(hj) < 25 {
		gy = gx
		goto an
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gy = xf
an:
	if gy != 0 {
		goto ek
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < j9 {
		goto ao
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ka
	if ka != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	c = 0
	d = 1
	goto a
ef:
	j4 = cd + 2
	xa = m.G1
	j5 = xa + 376944 + cd
	j6 = int32(*(*int8)(unsafe.Add(a, uint32(j5))))
	hd = j6 & 255
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(j5+1))))
	if j6 <= -1 {
		goto el
	}
	he = j4
	gt = e6
	hf = hd
ap:
	hg = gt + 3
	if hg == 0 {
		goto em
	}
	base.MemoryCopy(m, e5+dJ, e5+(dJ-(hf+gt))+-3, hg)
em:
	gu = hg + dJ
	gv = he
	goto eg
el:
	if !(base.I32_extend8_s(e6) < 0) {
		he = j4
		gt = e6 & 31
		hf = e6<<2&384 + hd
		goto ap
	}
	xb = m.G1
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(xb+376944+cd+2))))
	he = cd + 3
	gt = xc
	hf = e6<<7&16256 + hd
	goto ap
aq:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	c = wN
	d = wO
	goto a
ei:
	GK = m.G1
	GL = m.G6
	GM = *(*int32)(unsafe.Add(a, uint32(GL)))
	m.Env.PyErr_SetString(m, GM, GK+90949)
	a = m.M
	jD = 1
	jE = 0
	wL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wL {
		c = jE
		d = jD
		goto a
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wM
	if wM != 0 {
		c = jE
		d = jD
		goto a
	}
	wN = jE
	wO = jD
	goto aq
en:
	xh = m.G1
	bK = e5 + kb
	kd = m.Env.PyBytes_FromStringAndSize(m, bK, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[40]))) = kd
	if kd == 0 {
		goto n
	}
	xi = m.G1
	ke = m.Env.PyBytes_FromStringAndSize(m, bK+10, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[41]))) = ke
	if ke == 0 {
		goto n
	}
	xj = m.G1
	kf = m.Env.PyBytes_FromStringAndSize(m, bK+15, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[42]))) = kf
	if kf == 0 {
		goto n
	}
	xk = m.G1
	kg = m.Env.PyBytes_FromStringAndSize(m, bK+22, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[43]))) = kg
	if kg == 0 {
		goto n
	}
	xl = m.G1
	kh = m.Env.PyBytes_FromStringAndSize(m, bK+29, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[44]))) = kh
	if kh == 0 {
		goto n
	}
	xm = m.G1
	ki = m.Env.PyBytes_FromStringAndSize(m, bK+34, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[45]))) = ki
	if ki == 0 {
		goto n
	}
	xn = m.G1
	kj = m.Env.PyBytes_FromStringAndSize(m, bK+46, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[46]))) = kj
	if kj == 0 {
		goto n
	}
	xo = m.G1
	kk = m.Env.PyBytes_FromStringAndSize(m, bK+56, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[47]))) = kk
	if kk == 0 {
		goto n
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kl {
		goto ar
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = km
	if km != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	hk = 240
eo:
	kn = 1
	ko = 0
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp+959476+hk)))
	xr = m.Env.PyObject_Hash(m, xq)
	a = m.M
	if xr == -1 {
		c = ko
		d = kn
		goto a
	}
	kp = hk + 4
	if kp != 764 {
		hk = kp
		goto eo
	}
	xs = m.G1
	kq = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[48]))) = kq
	if kq == 0 {
		c = ko
		d = kn
		goto a
	}
	xt = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = xt
	kr = 1
	e7 = m.Env.PyTuple_Pack(m, kr, b)
	a = m.M
	if e7 == 0 {
		goto ep
	}
	ks = m.G1
	kt = Fn5958(m, 0, ks+764896, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[49]))) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < ku {
		hl = kt
		goto eq
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kv
	if kv != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
er:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[49])))
	hl = xv
eq:
	if hl != 0 {
		kw = hl
		goto as
	}
ep:
	xw = m.Env.PyErr_Occurred(m)
	a = m.M
	if xw == 0 {
		goto es
	}
	c = kr
	d = 1
	goto a
ek:
	xg = m.G1
	*(*int32)(unsafe.Add(a, uint32(xg+959476+gw+240))) = gy
	kb = hi + j7
	kc = hj + 1
	if kc != 123 {
		gw = gw + 4
		hi = kb
		hj = kc
		goto ej
	}
	goto en
n:
	jB = 1
	jC = 0
	wJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < wJ {
		c = jC
		d = jB
		goto a
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = wK
	if wK == 0 {
		wN = jC
		wO = jB
		goto aq
	}
	c = jC
	d = jB
	goto a
as:
	kx = m.G1
	ky = 0
	kz = Fn5958(m, kw, kx+764984, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[50]))) = kz
	if kz == ky {
		goto et
	}
	kA = m.G1
	kB = 0
	kC = Fn5958(m, kB, kA+765004, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[51]))) = kC
	if kC != 0 {
		goto eu
	}
et:
	xz = m.Env.PyErr_Occurred(m)
	a = m.M
	if xz != 0 {
		goto b
	}
eu:
	xA = m.Env.PyErr_Occurred(m)
	a = m.M
	if xA != 0 {
		goto b
	}
	xB = m.Env.PyErr_Occurred(m)
	a = m.M
	if xB != 0 {
		goto b
	}
	xC = m.Env.PyErr_Occurred(m)
	a = m.M
	if xC != 0 {
		goto b
	}
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[52])))
	if xE == 0 {
		goto ev
	}
	hm = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[33])))
	xG = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[53])))
	xH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[54])))
	xI = m.Env.PyObject_SetAttr(m, xF, xG, xH)
	a = m.M
	if xI < 0 {
		goto b
	}
ev:
	hn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hn == 0 {
		goto b
	}
	xJ = m.G1
	xK = m.Env.PyDict_GetItemString(m, hn, xJ+25795)
	a = m.M
	if xK != 0 {
		goto ew
	}
	kD = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[33])))
	xM = m.Env.PyDict_SetItemString(m, hn, kD+25795, xL)
	a = m.M
	if xM < 0 {
		goto b
	}
ew:
	ba = m.G1
	ho = m.G9
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[55]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[57]))) = ho
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[58]))) = ba + 960204
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[59]))) = ba + 960156
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[60]))) = ba + 960144
	xN = Fn5959(m)
	a = m.M
	if xN < 0 {
		goto b
	}
	xO = Fn5960(m)
	a = m.M
	if xO < 0 {
		goto b
	}
	xP = Fn5961(m)
	a = m.M
	if xP < 0 {
		goto b
	}
	xQ = Fn5962(m)
	a = m.M
	if xQ < 0 {
		goto b
	}
	xR = Fn5963(m)
	a = m.M
	if xR < 0 {
		goto b
	}
	xS = Fn5964(m)
	a = m.M
	if xS < 0 {
		goto b
	}
	xT = Fn5965(m)
	a = m.M
	if xT < 0 {
		goto b
	}
	xU = Fn5966(m)
	a = m.M
	if xU < 0 {
		goto b
	}
	xV = Fn5967(m)
	a = m.M
	if xV < 0 {
		goto b
	}
	xW = Fn5968(m)
	a = m.M
	if xW < 0 {
		goto b
	}
	xX = Fn5969(m)
	a = m.M
	if xX < 0 {
		goto b
	}
	xY = Fn5970(m)
	a = m.M
	if xY < 0 {
		goto b
	}
	xZ = Fn5971(m)
	a = m.M
	if xZ < 0 {
		goto b
	}
	x0 = Fn5972(m)
	a = m.M
	if x0 < 0 {
		goto b
	}
	hp = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x2
	hq = 0
	x3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[63])))
	aR = Fn5973(m, x3, b+48, 2, hq, hq)
	a = m.M
	if aR != 0 {
		goto ex
	}
	c = 1
	d = 3
	goto a
es:
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[49])))
	kw = xy
	goto as
b:
	wI = 1
	c = wI
	d = wI
	goto a
ex:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[62])))
	gz = 3
	kG = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[61])))
	dK = Fn5974(m, aR, kG)
	a = m.M
	if dK == 0 {
		bz = gz
		bA = hq
		bB = aR
		goto k
	}
	kH = 0
	x4 = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[34])))
	x6 = m.Env.PyDict_SetItem(m, x5, kG, dK)
	a = m.M
	if x6 < kH {
		aD = dK
		aE = gz
		aF = kH
		aG = aR
		goto g
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kI {
		goto at
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = kJ
	if kJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
at:
	dL = Fn5974(m, aR, kF)
	a = m.M
	if dL == 0 {
		bx = gz
		by = aR
		goto l
	}
	kK = 0
	x7 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[34])))
	x9 = m.Env.PyDict_SetItem(m, x8, kF, dL)
	a = m.M
	if x9 < kK {
		aD = dL
		aE = gz
		aF = kK
		aG = aR
		goto g
	}
	kL = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kL {
		goto au
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = kM
	if kM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
au:
	kN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kN {
		goto av
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kO
	if kO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
av:
	kP = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ya
	hr = 0
	hs = 1
	yb = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[65])))
	ce = Fn5973(m, yb, b+48, hs, hr, hr)
	a = m.M
	if ce != 0 {
		goto ey
	}
	c = hs
	d = 4
	goto a
E:
	if dI == 0 {
		goto O
	}
	wG = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < wG {
		goto O
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = wH
	if wH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
O:
	c = 1
	d = g4
	goto a
i:
	wE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < wE {
		g4 = aM
		dI = aN
		goto E
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = wF
	if wF != 0 {
		g4 = aM
		dI = aN
		goto E
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	g4 = aM
	dI = aN
	goto E
F:
	if dH == 0 {
		goto P
	}
	wC = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < wC {
		goto P
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = wD
	if wD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
P:
	if gq == 0 {
		g4 = gn
		dI = gp
		goto E
	}
	aM = gn
	aN = gp
	aO = gq
	goto i
j:
	wA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < wA {
		gn = aH
		gp = aI
		gq = aJ
		dH = aK
		goto F
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = wB
	if wB != 0 {
		gn = aH
		gp = aI
		gq = aJ
		dH = aK
		goto F
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	gn = aH
	gp = aI
	gq = aJ
	dH = aK
	goto F
G:
	if gm == 0 {
		gn = gi
		gp = gj
		gq = gk
		dH = gl
		goto F
	}
	aH = gi
	aI = gj
	aJ = gk
	aK = gl
	aL = gm
	goto j
d:
	wy = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < wy {
		gi = x
		gj = y
		gk = z
		gl = B
		gm = C
		goto G
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = wz
	if wz != 0 {
		gi = x
		gj = y
		gk = z
		gl = B
		gm = C
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	gi = x
	gj = y
	gk = z
	gl = B
	gm = C
	goto G
H:
	if gf == 0 {
		gi = gc
		gj = gd
		gk = ge
		gl = gg
		gm = gh
		goto G
	}
	x = gc
	y = gd
	z = ge
	A = gf
	B = gg
	C = gh
	goto d
z:
	ww = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ww {
		gc = dA
		gd = dB
		ge = dC
		gf = dD
		gg = dF
		gh = dG
		goto H
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = wx
	if wx != 0 {
		gc = dA
		gd = dB
		ge = dC
		gf = dD
		gg = dF
		gh = dG
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	gc = dA
	gd = dB
	ge = dC
	gf = dD
	gg = dF
	gh = dG
	goto H
A:
	if e2 == 0 {
		gc = eY
		gd = eZ
		ge = e0
		gf = e1
		gg = e3
		gh = e4
		goto H
	}
	dA = eY
	dB = eZ
	dC = e0
	dD = e1
	dE = e2
	dF = e3
	dG = e4
	goto z
q:
	wu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wu {
		eY = bC
		eZ = bD
		e0 = bE
		e1 = bF
		e2 = bG
		e3 = bI
		e4 = bJ
		goto A
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wv
	if wv != 0 {
		eY = bC
		eZ = bD
		e0 = bE
		e1 = bF
		e2 = bG
		e3 = bI
		e4 = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	eY = bC
	eZ = bD
	e0 = bE
	e1 = bF
	e2 = bG
	e3 = bI
	e4 = bJ
	goto A
I:
	if f9 == 0 {
		eY = f4
		eZ = f5
		e0 = f6
		e1 = f7
		e2 = f8
		e3 = ga
		e4 = gb
		goto A
	}
	bC = f4
	bD = f5
	bE = f6
	bF = f7
	bG = f8
	bH = f9
	bI = ga
	bJ = gb
	goto q
o:
	ws = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ws {
		f4 = a2
		f5 = a3
		f6 = a4
		f7 = a5
		f8 = a6
		f9 = a7
		ga = a8
		gb = a9
		goto I
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = wt
	if wt != 0 {
		f4 = a2
		f5 = a3
		f6 = a4
		f7 = a5
		f8 = a6
		f9 = a7
		ga = a8
		gb = a9
		goto I
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	f4 = a2
	f5 = a3
	f6 = a4
	f7 = a5
	f8 = a6
	f9 = a7
	ga = a8
	gb = a9
	goto I
J:
	jA = 0
	if fW == jA {
		f4 = fX
		f5 = jA
		f6 = fY
		f7 = fZ
		f8 = f0
		f9 = f1
		ga = f2
		gb = f3
		goto I
	}
	a1 = fW
	a2 = fX
	a3 = jA
	a4 = fY
	a5 = fZ
	a6 = f0
	a7 = f1
	a8 = f2
	a9 = f3
	goto o
v:
	wq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wq {
		fW = b4
		fX = b5
		fY = b6
		fZ = b7
		f0 = b9
		f1 = ca
		f2 = cb
		f3 = cc
		goto J
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = wr
	if wr != 0 {
		fW = b4
		fX = b5
		fY = b6
		fZ = b7
		f0 = b9
		f1 = ca
		f2 = cb
		f3 = cc
		goto J
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	fW = b4
	fX = b5
	fY = b6
	fZ = b7
	f0 = b9
	f1 = ca
	f2 = cb
	f3 = cc
	goto J
r:
	b4 = 0
	b5 = ds
	b6 = dt
	b7 = du
	b8 = dv
	b9 = dw
	ca = dx
	cb = dy
	cc = dz
	goto v
k:
	fV = 0
	ds = bz
	dt = bA
	du = fV
	dv = bB
	dw = fV
	dx = fV
	dy = fV
	dz = fV
	goto r
s:
	wp = 0
	b4 = dl
	b5 = dm
	b6 = dn
	b7 = do
	b8 = dp
	b9 = wp
	ca = wp
	cb = dq
	cc = dr
	goto v
g:
	jz = 0
	dl = aD
	dm = aE
	dn = aF
	do = jz
	dp = aG
	dq = jz
	dr = jz
	goto s
l:
	bz = bx
	bA = 0
	bB = by
	goto k
ey:
	kQ = 4
	yc = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[64])))
	dM = Fn5974(m, ce, kR)
	a = m.M
	if dM == 0 {
		bz = kQ
		bA = hr
		bB = ce
		goto k
	}
	kS = 0
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[34])))
	yf = m.Env.PyDict_SetItem(m, ye, kR, dM)
	a = m.M
	if yf < kS {
		aD = dM
		aE = kQ
		aF = kS
		aG = ce
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kT {
		goto aw
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kU
	if kU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aw:
	kV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kV {
		goto ax
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kW
	if kW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ax:
	e8 = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yh
	yi = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yi
	GX = *(*int64)(unsafe.Add(a, uint32(e8)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = GX
	gA = 0
	kX = 5
	yj = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[70])))
	u = Fn5973(m, yj, b+48, kX, gA, gA)
	a = m.M
	if u == gA {
		c = hs
		d = kX
		goto a
	}
	e9 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[71])))
	kZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[69])))
	k0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[68])))
	k1 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[67])))
	aS = 5
	k2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[66])))
	dN = Fn5974(m, u, k2)
	a = m.M
	if dN == 0 {
		bz = aS
		bA = gA
		bB = u
		goto k
	}
	k3 = 0
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[34])))
	ym = m.Env.PyDict_SetItem(m, yl, k2, dN)
	a = m.M
	if ym < k3 {
		aD = dN
		aE = aS
		aF = k3
		aG = u
		goto g
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k4 {
		goto ay
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = k5
	if k5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ay:
	dO = Fn5974(m, u, k1)
	a = m.M
	if dO == 0 {
		bx = aS
		by = u
		goto l
	}
	k6 = 0
	yn = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[34])))
	yp = m.Env.PyDict_SetItem(m, yo, k1, dO)
	a = m.M
	if yp < k6 {
		aD = dO
		aE = aS
		aF = k6
		aG = u
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < k7 {
		goto az
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = k8
	if k8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
az:
	dP = Fn5974(m, u, k0)
	a = m.M
	if dP == 0 {
		bx = aS
		by = u
		goto l
	}
	k9 = 0
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[34])))
	ys = m.Env.PyDict_SetItem(m, yr, k0, dP)
	a = m.M
	if ys < k9 {
		aD = dP
		aE = aS
		aF = k9
		aG = u
		goto g
	}
	la = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < la {
		goto aA
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = lb
	if lb != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
aA:
	dQ = Fn5974(m, u, kZ)
	a = m.M
	if dQ == 0 {
		bx = aS
		by = u
		goto l
	}
	lc = 0
	yt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[34])))
	yv = m.Env.PyDict_SetItem(m, yu, kZ, dQ)
	a = m.M
	if yv < lc {
		aD = dQ
		aE = aS
		aF = lc
		aG = u
		goto g
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ld {
		goto aB
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = le
	if le != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aB:
	dR = Fn5974(m, u, kY)
	a = m.M
	if dR == 0 {
		bx = aS
		by = u
		goto l
	}
	lf = 0
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[34])))
	yy = m.Env.PyDict_SetItem(m, yx, kY, dR)
	a = m.M
	if yy < lf {
		aD = dR
		aE = aS
		aF = lf
		aG = u
		goto g
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < lg {
		goto aC
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lh
	if lh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aC:
	li = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < li {
		goto aD
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = lj
	if lj != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	ht = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yz
	lk = 1
	yA = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[73])))
	yB = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[74])))
	cf = Fn5973(m, yA, b+48, lk, yB, 2)
	a = m.M
	if cf == 0 {
		c = lk
		d = 7
		goto a
	}
	ll = 7
	yC = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[72])))
	dS = Fn5974(m, cf, lm)
	a = m.M
	if dS == 0 {
		bx = ll
		by = cf
		goto l
	}
	ln = 0
	yD = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[34])))
	yF = m.Env.PyDict_SetItem(m, yE, lm, dS)
	a = m.M
	if yF < ln {
		aD = dS
		aE = ll
		aF = ln
		aG = cf
		goto g
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < lo {
		goto aE
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = lp
	if lp != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aE:
	lq = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lq {
		goto aF
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lr
	if lr != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aF:
	hu = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yG
	ls = 1
	yH = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[76])))
	yI = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[77])))
	cg = Fn5973(m, yH, b+48, ls, yI, 2)
	a = m.M
	if cg == 0 {
		c = ls
		d = 8
		goto a
	}
	lt = 8
	yJ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[75])))
	dT = Fn5974(m, cg, lu)
	a = m.M
	if dT == 0 {
		bx = lt
		by = cg
		goto l
	}
	lv = 0
	yK = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[34])))
	yM = m.Env.PyDict_SetItem(m, yL, lu, dT)
	a = m.M
	if yM < lv {
		aD = dT
		aE = lt
		aF = lv
		aG = cg
		goto g
	}
	lw = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lw {
		goto aG
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = lx
	if lx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
aG:
	ly = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ly {
		goto aH
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lz
	if lz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aH:
	hv = m.G1
	yN = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yN
	aw = 1
	yO = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
	yP = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[80])))
	ch = Fn5973(m, yO, b+48, aw, yP, aw)
	a = m.M
	if ch == 0 {
		c = aw
		d = 9
		goto a
	}
	lA = 9
	yQ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[78])))
	dU = Fn5974(m, ch, lB)
	a = m.M
	if dU == 0 {
		bx = lA
		by = ch
		goto l
	}
	lC = 0
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[34])))
	yT = m.Env.PyDict_SetItem(m, yS, lB, dU)
	a = m.M
	if yT < lC {
		aD = dU
		aE = lA
		aF = lC
		aG = ch
		goto g
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lD {
		goto aI
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lE
	if lE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
aI:
	lF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lF {
		goto aJ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = lG
	if lG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[66])))
	aT = Fn5975(m, yV)
	a = m.M
	if aT == 0 {
		c = aw
		d = 11
		goto a
	}
	yW = m.G31
	if aT == yW {
		goto aK
	}
	yX = m.G30
	if aT == yX {
		goto aK
	}
	yY = m.G5
	if aT != yY {
		goto ez
	}
aK:
	yZ = m.G31
	lJ = base.B2i32(aT == yZ)
eA:
	lK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lK {
		goto aL
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lL
	if lL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aL:
	if lJ == 0 {
		goto K
	}
	hw = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y0
	y1 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[82])))
	lM = 1
	y2 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[83])))
	ci = Fn5973(m, y1, b+48, lM, y2, lM)
	a = m.M
	if ci != 0 {
		goto eB
	}
	c = 1
	d = 12
	goto a
ez:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if lH <= lI {
		lJ = lI
		goto eA
	}
	bz = 11
	bA = lH
	bB = aT
	goto k
K:
	lU = 14
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[71])))
	fa = Fn5975(m, y8)
	a = m.M
	if fa == 0 {
		c = aw
		d = lU
		goto a
	}
	lV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lV
	y9 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = za
	dW = Fn5976(m, fa, b+52, -2147483647, lV)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < lW {
		goto aM
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = lX
	if lX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
aM:
	if dW == 0 {
		c = aw
		d = lU
		goto a
	}
	lY = 0
	lZ = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[34])))
	zc = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[84])))
	zd = m.Env.PyDict_SetItem(m, zb, zc, dW)
	a = m.M
	if lY <= zd {
		goto eC
	}
	bz = 14
	bA = lY
	bB = dW
	goto k
eB:
	lN = 12
	y3 = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[81])))
	dV = Fn5974(m, ci, lO)
	a = m.M
	if dV == 0 {
		bx = lN
		by = ci
		goto l
	}
	lP = 0
	y4 = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[34])))
	y6 = m.Env.PyDict_SetItem(m, y5, lO, dV)
	a = m.M
	if y6 < lP {
		aD = dV
		aE = lN
		aF = lP
		aG = ci
		goto g
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < lQ {
		goto aN
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lR
	if lR != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
aN:
	lS = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lS {
		goto K
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lT
	if lT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto K
eC:
	l1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < l1 {
		goto aO
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = l2
	if l2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
aO:
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[71])))
	dX = Fn5975(m, zf)
	a = m.M
	if dX == 0 {
		c = aw
		d = 15
		goto a
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hx
	zg = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zg
	l3 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zh
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[86])))
	if cj == hx {
		l9 = dX
		goto eD
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l4 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = l4 + 1
eE:
	dY = m.Env.PyObject_Vectorcall(m, dX, b+52, int32(-2147483647), cj)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < l5 {
		goto aP
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = l6
	if l6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	l7 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l7 {
		goto aQ
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = l8
	if l8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aQ:
	if dY != 0 {
		goto eF
	}
	l9 = 0
eD:
	fb = 0
	fW = l9
	fX = 15
	fY = hx
	fZ = fb
	f0 = fb
	f1 = fb
	f2 = fb
	f3 = fb
	goto J
eF:
	ma = 0
	mb = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[34])))
	zj = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[85])))
	zk = m.Env.PyDict_SetItem(m, zi, zj, dY)
	a = m.M
	if !(ma <= zk) {
		bz = 15
		bA = ma
		bB = dY
		goto k
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < mc {
		goto aR
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = md
	if md != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aR:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[71])))
	dZ = Fn5975(m, zm)
	a = m.M
	if dZ == 0 {
		c = aw
		d = 16
		goto a
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hy
	zn = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zn
	me = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zo
	ck = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[88])))
	if ck == hy {
		mk = dZ
		goto eG
	}
	mf = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mf {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mf + 1
eH:
	d0 = m.Env.PyObject_Vectorcall(m, dZ, b+52, int32(-2147483647), ck)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mg {
		goto aS
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mh
	if mh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aS:
	mi = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mi {
		goto aT
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mj
	if mj != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aT:
	if d0 != 0 {
		goto eI
	}
	mk = 0
eG:
	gB = 0
	eY = 16
	eZ = hy
	e0 = gB
	e1 = gB
	e2 = mk
	e3 = gB
	e4 = gB
	goto A
eI:
	cl = 0
	ml = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[34])))
	zq = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[87])))
	zr = m.Env.PyDict_SetItem(m, zp, zq, d0)
	a = m.M
	if !(cl <= zr) {
		bz = 16
		bA = cl
		bB = d0
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mm {
		goto aU
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mn
	if mn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
aU:
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[78])))
	aU = Fn5975(m, zt)
	a = m.M
	if aU == 0 {
		c = aw
		d = 20
		goto a
	}
	gC = 20
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[75])))
	bb = Fn5975(m, zv)
	a = m.M
	if bb == 0 {
		bz = gC
		bA = cl
		bB = aU
		goto k
	}
	zw = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[68])))
	cm = Fn5975(m, zx)
	a = m.M
	if cm == 0 {
		gD = 0
		ds = gC
		dt = cl
		du = gD
		dv = aU
		dw = bb
		dx = gD
		dy = gD
		dz = gD
		goto r
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[85])))
	d1 = Fn5975(m, zz)
	a = m.M
	if d1 == 0 {
		hz = 0
		ds = gC
		dt = cl
		du = hz
		dv = aU
		dw = bb
		dx = cm
		dy = hz
		dz = hz
		goto r
	}
	d2 = Fn5977(m, cm, d1)
	a = m.M
	if d2 == 0 {
		hA = 0
		b4 = d1
		b5 = gC
		b6 = cl
		b7 = hA
		b8 = aU
		b9 = bb
		ca = cm
		cb = hA
		cc = hA
		goto v
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mo {
		goto aV
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = mp
	if mp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aV:
	mq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < mq {
		goto aW
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = mr
	if mr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	H = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if H != 0 {
		goto eJ
	}
	fQ = 19
	fR = cl
	fS = d2
	fT = aU
	fU = bb
L:
	jx = 0
	ds = fQ
	dt = fR
	du = fS
	dv = fT
	dw = fU
	dx = jx
	dy = jx
	dz = jx
	goto r
c:
	jy = 0
	a1 = k
	a2 = l
	a3 = jy
	a4 = jy
	a5 = n
	a6 = o
	a7 = p
	a8 = jy
	a9 = q
	goto o
aX:
	wo = 0
	k = wk
	l = wl
	n = wo
	o = wm
	p = wn
	q = wo
	goto c
M:
	k = gZ
	l = g0
	n = g1
	o = g2
	p = g3
	q = 0
	goto c
eJ:
	ms = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ms {
		goto aY
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mt
	if mt != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aY:
	mu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mu {
		goto aZ
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mv
	if mv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aZ:
	mw = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < mw {
		goto a0
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = mx
	if mx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
a0:
	my = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < my {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = my + 1
eK:
	hB = 19
	i = Fn5978(m, H)
	a = m.M
	if i == 0 {
		hC = 0
		k = H
		l = hB
		n = H
		o = hC
		p = hC
		q = hC
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mz {
		goto a1
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mA
	if mA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	hD = 0
	r = Fn5979(m, hD, i)
	a = m.M
	if r == hD {
		wk = H
		wl = hB
		wm = i
		wn = hD
		goto aX
	}
	hE = 0
	hF = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[89])))
	zA = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[90])))
	zB = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[91])))
	f = Fn5980(m, r, i, mB, mB, hE, zA, zB)
	a = m.M
	if f == hE {
		gZ = H
		g0 = hB
		g1 = r
		g2 = i
		g3 = hE
		goto M
	}
	if i == H {
		goto a2
	}
	mC = 0
	zC = m.G1
	zD = m.Env.PyDict_SetItemString(m, f, zC+106098, H)
	a = m.M
	if mC <= zD {
		goto a2
	}
	df = H
	dg = 19
	dh = mC
	di = r
	dj = f
	dk = i
w:
	jv = 0
	b4 = df
	b5 = dg
	b6 = dh
	b7 = di
	b8 = dj
	b9 = dk
	ca = jv
	cb = jv
	cc = jv
	goto v
Q:
	fQ = jw
	fR = 0
	fS = r
	fT = f
	fU = i
	goto L
a2:
	mD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < mD {
		goto a3
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = mE
	if mE != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a3:
	gE = 32
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		jw = gE
		goto Q
	}
	mF = 0
	mG = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[92])))
	zF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[93])))
	zG = m.Env.PyDict_SetItem(m, bc, zE, zF)
	a = m.M
	if zG < mF {
		df = bc
		dg = gE
		dh = mF
		di = r
		dj = f
		dk = i
		goto w
	}
	hG = 0
	fc = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[94])))
	zI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[90])))
	zJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[34])))
	zK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[95])))
	bd = Fn5981(m, fc+764688, hG, zH, zI, zJ, zK)
	a = m.M
	if bd == hG {
		df = bc
		dg = gE
		dh = hG
		di = r
		dj = f
		dk = i
		goto w
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = bc
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd + 1
	if fd == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fd
	if fd != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
R:
	zM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	zN = m.G9
	zO = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[96])))
	if zM != zN {
		goto eL
	}
	zP = m.Env.PyDict_SetItem(m, f, mH, bd)
	a = m.M
	mI = zP
eM:
	mJ = 0
	if mI < mJ {
		js = gE
		jt = mJ
		ju = bd
		goto S
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mK {
		goto a4
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mL
	if mL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a4:
	gF = 35
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		jw = gF
		goto Q
	}
	hH = 0
	mM = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[92])))
	zS = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[85])))
	zT = m.Env.PyDict_SetItem(m, be, zR, zS)
	a = m.M
	if zT < hH {
		js = gF
		jt = hH
		ju = be
		goto S
	}
	fe = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[97])))
	zV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[90])))
	zW = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[34])))
	zX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[98])))
	bf = Fn5981(m, fe+764704, 8, zU, zV, zW, zX)
	a = m.M
	if bf == 0 {
		js = gF
		jt = hH
		ju = be
		goto S
	}
	zY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = be
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ff {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ff + 1
	if ff == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
T:
	zZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z0 = m.G9
	z1 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[99])))
	if zZ != z0 {
		goto eN
	}
	z2 = m.Env.PyDict_SetItem(m, f, mN, bf)
	a = m.M
	mO = z2
eO:
	mP = 0
	if mO < mP {
		df = bf
		dg = gF
		dh = mP
		di = r
		dj = f
		dk = i
		goto w
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mQ {
		goto a5
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mR
	if mR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a5:
	hI = 0
	d3 = 41
	z4 = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[62])))
	bL = Fn5975(m, z5)
	a = m.M
	if bL == hI {
		fQ = d3
		fR = hI
		fS = r
		fT = f
		fU = i
		goto L
	}
	bg = m.Env.PyDict_New(m)
	a = m.M
	if bg != 0 {
		goto eP
	}
	mS = 0
	ds = d3
	dt = hI
	du = r
	dv = f
	dw = i
	dx = mS
	dy = mS
	dz = bL
	goto r
eL:
	zQ = m.Env.PyObject_SetItem(m, f, mH, bd)
	a = m.M
	mI = zQ
	goto eM
S:
	wj = 0
	ds = js
	dt = jt
	du = r
	dv = f
	dw = i
	dx = ju
	dy = wj
	dz = wj
	goto r
eN:
	z3 = m.Env.PyObject_SetItem(m, f, mN, bf)
	a = m.M
	mO = z3
	goto eO
eP:
	hJ = 0
	mT = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[92])))
	z7 = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[85])))
	z8 = m.Env.PyDict_SetItem(m, bg, z6, z7)
	a = m.M
	if z8 < hJ {
		eR = d3
		eS = hJ
		eT = r
		eU = f
		eV = i
		eW = bg
		eX = bL
		goto x
	}
	fg = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[100])))
	Aa = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[90])))
	Ab = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[34])))
	Ac = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[101])))
	cn = Fn5981(m, fg+764720, 8, z9, Aa, Ab, Ac)
	a = m.M
	if cn == 0 {
		eR = d3
		eS = hJ
		eT = r
		eU = f
		eV = i
		eW = bg
		eX = bL
		goto x
	}
	Ad = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = bg
	fh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fh {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fh + 1
	if fh == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fh
	if fh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
U:
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	co = Fn5976(m, bL, b+52, -2147483647, mU)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mV {
		goto a6
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = mW
	if mW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a6:
	mX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < mX {
		goto a7
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mY
	if mY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a7:
	if co == 0 {
		jw = d3
		goto Q
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Af = m.G9
	Ag = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[102])))
	if Ae != Af {
		goto eQ
	}
	Ah = m.Env.PyDict_SetItem(m, f, mZ, co)
	a = m.M
	m0 = Ah
eR:
	m1 = 0
	if m0 < m1 {
		df = co
		dg = d3
		dh = m1
		di = r
		dj = f
		dk = i
		goto w
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < m2 {
		goto a8
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = m3
	if m3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a8:
	gG = 0
	m4 = 19
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[89])))
	cp = Fn5982(m, r, Ak, i, f, gG, gG)
	a = m.M
	if cp == gG {
		fQ = m4
		fR = gG
		fS = r
		fT = f
		fU = i
		goto L
	}
	Al = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	m5 = 0
	m6 = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[34])))
	An = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[89])))
	Ao = m.Env.PyDict_SetItem(m, Am, An, cp)
	a = m.M
	if Ao < m5 {
		df = cp
		dg = m4
		dh = m5
		di = r
		dj = f
		dk = i
		goto w
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < m7 {
		goto a9
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = m8
	if m8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a9:
	m9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ba:
	nb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bb:
	nd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nd {
		goto bc
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ne
	if ne != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bc:
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[78])))
	aV = Fn5975(m, Aq)
	a = m.M
	if aV != 0 {
		goto eS
	}
	c = aw
	d = 55
	goto a
x:
	ds = eR
	dt = eS
	du = eT
	dv = eU
	dw = eV
	dx = 0
	dy = eW
	dz = eX
	goto r
eQ:
	Ai = m.Env.PyObject_SetItem(m, f, mZ, co)
	a = m.M
	m0 = Ai
	goto eR
eS:
	nf = 55
	hK = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[75])))
	bh = Fn5975(m, As)
	a = m.M
	if bh == hK {
		we = nf
		wf = aV
		wg = hK
		goto bd
	}
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[68])))
	cq = Fn5975(m, Au)
	a = m.M
	if cq == 0 {
		jo = nf
		jp = bh
		jq = aV
		jr = hK
		goto V
	}
	hL = 0
	ng = 55
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[87])))
	d4 = Fn5975(m, Aw)
	a = m.M
	if d4 == hL {
		fQ = ng
		fR = hL
		fS = bh
		fT = cq
		fU = aV
		goto L
	}
	d5 = Fn5977(m, cq, d4)
	a = m.M
	if d5 == 0 {
		df = d4
		dg = ng
		dh = hL
		di = bh
		dj = cq
		dk = aV
		goto w
	}
	nh = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nh {
		goto be
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ni
	if ni != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
be:
	nj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nj {
		goto bf
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nk
	if nk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	P = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if P != 0 {
		goto eT
	}
	ae = 54
	af = bh
	ag = aV
	ah = 0
	ai = d5
e:
	wi = 0
	dA = ae
	dB = wi
	dC = wi
	dD = af
	dE = ag
	dF = ah
	dG = ai
	goto z
bd:
	wh = 0
	ae = we
	af = wh
	ag = wf
	ah = wh
	ai = wg
	goto e
V:
	ae = jo
	af = jp
	ag = jq
	ah = 0
	ai = jr
	goto e
eT:
	nl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nl {
		goto bg
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nm
	if nm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bg:
	nn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < nn {
		goto bh
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = no
	if no != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bh:
	np = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < np {
		goto bi
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = nq
	if nq != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bi:
	nr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nr {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = nr + 1
eU:
	gH = 54
	D = Fn5978(m, P)
	a = m.M
	if D == 0 {
		jm = P
		wd = gH
		goto bj
	}
	ns = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ns {
		goto bk
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nt
	if nt != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bk:
	hM = 0
	Y = Fn5979(m, hM, D)
	a = m.M
	if Y == hM {
		ji = P
		jj = gH
		jk = D
		jl = hM
		goto W
	}
	nu = 0
	hN = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[103])))
	Ax = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[90])))
	Ay = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[104])))
	I = Fn5980(m, Y, D, nv, nv, nu, Ax, Ay)
	a = m.M
	if I != 0 {
		goto eV
	}
	k = P
	l = gH
	n = D
	o = 0
	p = nu
	q = Y
	goto c
bj:
	jn = 0
	k = jm
	l = wd
	n = jn
	o = jn
	p = jn
	q = jm
	goto c
W:
	wc = 0
	k = ji
	l = jj
	n = jk
	o = wc
	p = jl
	q = wc
	goto c
eV:
	if D == P {
		goto eW
	}
	nw = 0
	Az = m.G1
	AA = m.Env.PyDict_SetItemString(m, I, Az+106098, P)
	a = m.M
	if AA < nw {
		k = P
		l = gH
		n = D
		o = I
		p = nw
		q = Y
		goto c
	}
eW:
	nx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nx {
		goto bl
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ny
	if ny != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bl:
	nz = 64
	hO = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[62])))
	cr = Fn5975(m, AC)
	a = m.M
	if cr == hO {
		ae = nz
		af = D
		ag = I
		ah = hO
		ai = Y
		goto e
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		dA = nz
		dB = 0
		dC = cr
		dD = D
		dE = I
		dF = hO
		dG = Y
		goto z
	}
	nA = 0
	nB = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[105])))
	AE = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[87])))
	AF = m.Env.PyDict_SetItem(m, bi, AD, AE)
	a = m.M
	if AF < nA {
		jh = nA
		goto X
	}
	hP = 0
	nC = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[92])))
	AH = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[106])))
	AI = m.Env.PyDict_SetItem(m, bi, AG, AH)
	a = m.M
	if AI < hP {
		jh = hP
		goto X
	}
	fi = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[107])))
	AK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[90])))
	AL = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[34])))
	AM = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[108])))
	cs = Fn5981(m, fi+764736, 8, AJ, AK, AL, AM)
	a = m.M
	if cs == 0 {
		jh = hP
		goto X
	}
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bi
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fj + 1
	if fj == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cs
	ct = Fn5976(m, cr, b+52, -2147483647, nD)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < nE {
		goto bm
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nF
	if nF != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bm:
	nG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nG {
		goto bn
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nH
	if nH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bn:
	if ct != 0 {
		goto eX
	}
	ae = 64
	af = D
	ag = I
	ah = 0
	ai = Y
	goto e
X:
	bC = 64
	bD = jh
	bE = cr
	bF = D
	bG = I
	bH = bi
	bI = 0
	bJ = Y
	goto q
eX:
	AO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	AP = m.G9
	AQ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[109])))
	if AO != AP {
		goto eY
	}
	AR = m.Env.PyDict_SetItem(m, I, nI, ct)
	a = m.M
	nJ = AR
eZ:
	nK = 0
	if nK <= nJ {
		goto e0
	}
	k = ct
	l = 64
	n = D
	o = I
	p = nK
	q = Y
	goto c
eY:
	AS = m.Env.PyObject_SetItem(m, I, nI, ct)
	a = m.M
	nJ = AS
	goto eZ
e0:
	nL = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nL {
		goto bo
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nM
	if nM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bo:
	hQ = 0
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[103])))
	cu = Fn5982(m, Y, AU, D, I, hQ, hQ)
	a = m.M
	if cu == 0 {
		ae = 54
		af = D
		ag = I
		ah = hQ
		ai = Y
		goto e
	}
	AV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	nN = 0
	nO = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[34])))
	AX = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[103])))
	AY = m.Env.PyDict_SetItem(m, AW, AX, cu)
	a = m.M
	if !(nN <= AY) {
		k = cu
		l = 54
		n = D
		o = I
		p = nN
		q = Y
		goto c
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < nP {
		goto bp
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nQ
	if nQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bp:
	nR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nR {
		goto bq
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nS
	if nS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	nT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nT {
		goto br
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nU
	if nU != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
br:
	nV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nV {
		goto bs
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nW
	if nW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bs:
	AZ = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ)+uint32(_consts[89])))
	cv = Fn5975(m, A0)
	a = m.M
	if cv == 0 {
		c = aw
		d = 78
		goto a
	}
	hR = 0
	nX = 78
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[84])))
	d6 = Fn5975(m, A2)
	a = m.M
	if d6 == hR {
		dc = nX
		dd = hR
		de = cv
		goto t
	}
	bj = Fn5977(m, cv, d6)
	a = m.M
	if bj == 0 {
		fM = nX
		fN = hR
		fO = cv
		fP = d6
		goto B
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nY {
		goto bt
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = nZ
	if nZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bt:
	n0 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < n0 {
		goto bu
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = n1
	if n1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bu:
	hS = 78
	hT = 0
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[103])))
	cw = Fn5975(m, A4)
	a = m.M
	if cw != 0 {
		goto e1
	}
	n2 = 0
	ae = hS
	af = n2
	ag = bj
	ah = hT
	ai = n2
	goto e
N:
	wb = 0
	x = gV
	y = gW
	z = gX
	A = gY
	B = wb
	C = wb
	goto d
t:
	gV = dc
	gW = dd
	gX = 0
	gY = de
	goto N
bv:
	ae = v7
	af = 0
	ag = v8
	ah = v9
	ai = wa
	goto e
bw:
	jg = 0
	k = v4
	l = v5
	n = jg
	o = v6
	p = jg
	q = jg
	goto c
Z:
	k = jb
	l = jc
	n = 0
	o = jd
	p = je
	q = jf
	goto c
aa:
	ja = 0
	k = i7
	l = i8
	n = ja
	o = ja
	p = i9
	q = ja
	goto c
ab:
	v3 = 0
	k = i3
	l = i4
	n = v3
	o = v3
	p = i5
	q = i6
	goto c
bx:
	gV = v2
	gW = 0
	gX = i2
	gY = i2
	goto N
B:
	v1 = 0
	x = fM
	y = fN
	z = v1
	A = fO
	B = v1
	C = fP
	goto d
e1:
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[84])))
	d7 = Fn5975(m, A6)
	a = m.M
	if d7 == 0 {
		v7 = hS
		v8 = bj
		v9 = hT
		wa = cw
		goto bv
	}
	d8 = Fn5977(m, cw, d7)
	a = m.M
	if d8 == 0 {
		ae = hS
		af = d7
		ag = bj
		ah = hT
		ai = cw
		goto e
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < n3 {
		goto by
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = n4
	if n4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
by:
	n5 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < n5 {
		goto bz
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = n6
	if n6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bj
	n7 = 77
	J = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if J == 0 {
		v4 = d8
		v5 = n7
		v6 = bj
		goto bw
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < n8 {
		goto bA
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = n9
	if n9 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bA:
	oa = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < oa {
		goto bB
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ob
	if ob != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bB:
	oc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oc {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = oc + 1
e2:
	ak = Fn5978(m, J)
	a = m.M
	if ak == 0 {
		ji = J
		jj = n7
		jk = J
		jl = 0
		goto W
	}
	od = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < od {
		goto bC
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oe
	if oe != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bC:
	of = 0
	aW = Fn5979(m, of, ak)
	a = m.M
	if aW == 0 {
		ae = 77
		af = J
		ag = ak
		ah = 0
		ai = of
		goto e
	}
	gI = 77
	hU = 0
	hV = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[110])))
	A7 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[90])))
	A8 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[111])))
	bk = Fn5980(m, aW, ak, og, og, hU, A7, A8)
	a = m.M
	if bk == hU {
		gZ = aW
		g0 = gI
		g1 = J
		g2 = ak
		g3 = hU
		goto M
	}
	if ak == J {
		goto e3
	}
	oh = 0
	A9 = m.G1
	Ba = m.Env.PyDict_SetItemString(m, bk, A9+106098, J)
	a = m.M
	if Ba < oh {
		k = aW
		l = gI
		n = J
		o = ak
		p = oh
		q = bk
		goto c
	}
e3:
	oi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < oi {
		goto bD
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = oj
	if oj != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	gJ = 0
	Bb = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[110])))
	cx = Fn5982(m, aW, Bc, ak, bk, gJ, gJ)
	a = m.M
	if cx == gJ {
		jb = aW
		jc = gI
		jd = ak
		je = gJ
		jf = bk
		goto Z
	}
	Bd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	ok = 0
	ol = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[34])))
	Bf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[110])))
	Bg = m.Env.PyDict_SetItem(m, Be, Bf, cx)
	a = m.M
	if Bg < ok {
		k = aW
		l = gI
		n = cx
		o = ak
		p = ok
		q = bk
		goto c
	}
	om = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < om {
		goto bE
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = on
	if on != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bE:
	oo = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oo {
		goto bF
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = op
	if op != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	oq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oq {
		goto bG
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = or
	if or != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	os = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < os {
		goto bH
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ot
	if ot != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bH:
	Bh = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[89])))
	cy = Fn5975(m, Bi)
	a = m.M
	if cy == 0 {
		c = aw
		d = 86
		goto a
	}
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[85])))
	d9 = Fn5975(m, Bk)
	a = m.M
	if d9 != 0 {
		goto e4
	}
	oT = 86
	oU = 0
	oV = cy
e5:
	oW = 0
	ae = oT
	af = oU
	ag = oV
	ah = oW
	ai = oW
	goto e
f:
	v0 = 0
	a1 = ap
	a2 = aq
	a3 = v0
	a4 = ar
	a5 = as
	a6 = at
	a7 = au
	a8 = v0
	a9 = av
	goto o
y:
	ap = eL
	aq = eM
	ar = eN
	as = 0
	at = eO
	au = eP
	av = eQ
	goto f
C:
	eL = fH
	eM = fI
	eN = fJ
	eO = 0
	eP = fK
	eQ = fL
	goto y
bI:
	vZ = 0
	a1 = vS
	a2 = vT
	a3 = vZ
	a4 = vU
	a5 = vZ
	a6 = vV
	a7 = vW
	a8 = vX
	a9 = vY
	goto o
bJ:
	vS = vM
	vT = vN
	vU = vO
	vV = 0
	vW = vP
	vX = vQ
	vY = vR
	goto bI
D:
	vL = 0
	eL = fD
	eM = fE
	eN = fF
	eO = vL
	eP = vL
	eQ = fG
	goto y
p:
	ap = bY
	aq = bZ
	ar = b0
	as = b1
	at = 0
	au = b2
	av = b3
	goto f
h:
	vK = 0
	aH = aA
	aI = vK
	aJ = vK
	aK = aB
	aL = aC
	goto j
e6:
	ec = Fn5977(m, cA, eb)
	a = m.M
	if ec == 0 {
		jo = oR
		jp = oS
		jq = cA
		jr = eb
		goto V
	}
	oX = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < oX {
		goto bK
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = oY
	if oY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bK:
	oZ = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < oZ {
		goto bL
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = o0
	if o0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec
	o1 = 0
	o2 = 93
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K != 0 {
		goto e7
	}
	h0 = 0
	x = o2
	y = o1
	z = h0
	A = ec
	B = h0
	C = h0
	goto d
e4:
	ea = Fn5977(m, cy, d9)
	a = m.M
	if ea == 0 {
		v4 = d9
		v5 = 86
		v6 = cy
		goto bw
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ou {
		goto bM
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ov
	if ov != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bM:
	ow = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ow {
		goto bN
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ox
	if ox != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ea
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		aA = 86
		aB = 0
		aC = ea
		goto h
	}
	oy = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < oy {
		goto bO
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = oz
	if oz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bO:
	oA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oA {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = oA + 1
e8:
	gK = 86
	al = Fn5978(m, Q)
	a = m.M
	if al == 0 {
		jm = Q
		wd = gK
		goto bj
	}
	oB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oB {
		goto bP
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oC
	if oC != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bP:
	hW = 0
	aX = Fn5979(m, hW, al)
	a = m.M
	if aX == hW {
		wk = Q
		wl = gK
		wm = al
		wn = hW
		goto aX
	}
	hX = 0
	hY = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[112])))
	Bl = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[90])))
	Bm = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[113])))
	bl = Fn5980(m, aX, al, oD, oD, hX, Bl, Bm)
	a = m.M
	if bl == hX {
		jb = Q
		jc = gK
		jd = al
		je = hX
		jf = aX
		goto Z
	}
	if al == Q {
		goto e9
	}
	oE = 0
	Bn = m.G1
	Bo = m.Env.PyDict_SetItemString(m, bl, Bn+106098, Q)
	a = m.M
	if Bo < oE {
		k = Q
		l = gK
		n = bl
		o = al
		p = oE
		q = aX
		goto c
	}
e9:
	oF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oF {
		goto bQ
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = oG
	if oG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bQ:
	hZ = 0
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[112])))
	cz = Fn5982(m, aX, Bq, al, bl, hZ, hZ)
	a = m.M
	if cz == 0 {
		ae = 86
		af = bl
		ag = al
		ah = hZ
		ai = aX
		goto e
	}
	Br = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	oH = 0
	oI = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[34])))
	Bt = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[112])))
	Bu = m.Env.PyDict_SetItem(m, Bs, Bt, cz)
	a = m.M
	if !(oH <= Bu) {
		k = cz
		l = 86
		n = bl
		o = al
		p = oH
		q = aX
		goto c
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < oJ {
		goto bR
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = oK
	if oK != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bR:
	oL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oL {
		goto bS
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oM
	if oM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bS:
	oN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < oN {
		goto bT
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = oO
	if oO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bT:
	oP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oP {
		goto bU
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oQ
	if oQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bU:
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[103])))
	cA = Fn5975(m, Bw)
	a = m.M
	if cA == 0 {
		c = 1
		d = 93
		goto a
	}
	oR = 93
	oS = 0
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[87])))
	eb = Fn5975(m, By)
	a = m.M
	if eb != 0 {
		goto e6
	}
	oT = oR
	oU = oS
	oV = cA
	goto e5
e7:
	o3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < o3 {
		goto bV
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = o4
	if o4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bV:
	o5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o5 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = o5 + 1
fa:
	am = Fn5978(m, K)
	a = m.M
	if am == 0 {
		o6 = 0
		x = o2
		y = o1
		z = o6
		A = K
		B = o6
		C = K
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o7 {
		goto bW
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = o8
	if o8 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bW:
	o9 = 93
	h1 = 0
	aY = Fn5979(m, h1, am)
	a = m.M
	if aY == h1 {
		v7 = o9
		v8 = am
		v9 = h1
		wa = K
		goto bv
	}
	h2 = 0
	h3 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[114])))
	Bz = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[90])))
	BA = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[115])))
	bm = Fn5980(m, aY, am, pa, pa, h2, Bz, BA)
	a = m.M
	if bm == h2 {
		ae = o9
		af = aY
		ag = am
		ah = h2
		ai = K
		goto e
	}
	if am == K {
		goto fb
	}
	pb = 0
	BB = m.G1
	BC = m.Env.PyDict_SetItemString(m, bm, BB+106098, K)
	a = m.M
	if !(pb <= BC) {
		k = bm
		l = 93
		n = aY
		o = am
		p = pb
		q = K
		goto c
	}
fb:
	pc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pc {
		goto bX
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pd
	if pd != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bX:
	pe = 93
	gL = 0
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[114])))
	cB = Fn5982(m, aY, BE, am, bm, gL, gL)
	a = m.M
	if cB == gL {
		gZ = bm
		g0 = pe
		g1 = aY
		g2 = am
		g3 = gL
		goto M
	}
	BF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	pf = 0
	pg = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[34])))
	BH = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[114])))
	BI = m.Env.PyDict_SetItem(m, BG, BH, cB)
	a = m.M
	if BI < pf {
		k = bm
		l = pe
		n = aY
		o = am
		p = pf
		q = cB
		goto c
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ph {
		goto bY
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = pi
	if pi != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bY:
	pj = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pj {
		goto bZ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pk
	if pk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bZ:
	pl = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pl {
		goto b0
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pm
	if pm != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b0:
	pn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < pn {
		goto b1
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = po
	if po != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
b1:
	ax = 1
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[112])))
	cC = Fn5975(m, BK)
	a = m.M
	if cC == 0 {
		c = ax
		d = 101
		goto a
	}
	pp = 101
	h4 = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[84])))
	ed = Fn5975(m, BM)
	a = m.M
	if ed == h4 {
		we = pp
		wf = cC
		wg = h4
		goto bd
	}
	ay = Fn5977(m, cC, ed)
	a = m.M
	if ay == 0 {
		jo = pp
		jp = ed
		jq = cC
		jr = h4
		goto V
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < pq {
		goto b2
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = pr
	if pr != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b2:
	ps = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ps {
		goto b3
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = pt
	if pt != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
b3:
	h5 = 102
	bM = 0
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[114])))
	cD = Fn5975(m, BO)
	a = m.M
	if cD == bM {
		i7 = ay
		i8 = h5
		i9 = bM
		goto aa
	}
	BP = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[84])))
	ee = Fn5975(m, BQ)
	a = m.M
	if ee == 0 {
		ji = ay
		jj = h5
		jk = cD
		jl = bM
		goto W
	}
	bn = Fn5977(m, cD, ee)
	a = m.M
	if bn == 0 {
		gZ = ay
		g0 = h5
		g1 = cD
		g2 = ee
		g3 = bM
		goto M
	}
	pu = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pu {
		goto b4
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pv
	if pv != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
b4:
	pw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < pw {
		goto b5
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = px
	if px != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
b5:
	h6 = 103
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[110])))
	cE = Fn5975(m, BS)
	a = m.M
	if cE == 0 {
		i3 = ay
		i4 = h6
		i5 = bM
		i6 = bn
		goto ab
	}
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[84])))
	ef = Fn5975(m, BU)
	a = m.M
	if ef == 0 {
		jb = ay
		jc = h6
		jd = cE
		je = bM
		jf = bn
		goto Z
	}
	eg = Fn5977(m, cE, ef)
	a = m.M
	if eg == 0 {
		k = ay
		l = h6
		n = ef
		o = cE
		p = bM
		q = bn
		goto c
	}
	py = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < py {
		goto b6
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pz
	if pz != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
b6:
	pA = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < pA {
		goto b7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = pB
	if pB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	R = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if R == 0 {
		eL = ay
		eM = 100
		eN = eg
		eO = 0
		eP = bM
		eQ = bn
		goto y
	}
	pC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < pC {
		goto b8
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = pD
	if pD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b8:
	pE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pE {
		goto b9
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pF
	if pF != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b9:
	pG = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < pG {
		goto ca
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = pH
	if pH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ca:
	pI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pI {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = pI + 1
fc:
	h7 = 100
	v = Fn5978(m, R)
	a = m.M
	if v == 0 {
		v2 = h7
		i2 = R
		goto bx
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pJ {
		goto cb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pK
	if pK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cb:
	h8 = 0
	S = Fn5979(m, h8, v)
	a = m.M
	if S == h8 {
		fM = h7
		fN = h8
		fO = R
		fP = v
		goto B
	}
	pL = 0
	h9 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[116])))
	BV = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[90])))
	BW = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[117])))
	E = Fn5980(m, S, v, pM, pM, pL, BV, BW)
	a = m.M
	if E == 0 {
		x = h7
		y = pL
		z = S
		A = R
		B = 0
		C = v
		goto d
	}
	if v == R {
		goto fd
	}
	pN = 0
	BX = m.G1
	BY = m.Env.PyDict_SetItemString(m, E, BX+106098, R)
	a = m.M
	if !(pN <= BY) {
		ap = E
		aq = 100
		ar = S
		as = R
		at = 0
		au = pN
		av = v
		goto f
	}
fd:
	pO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < pO {
		goto cc
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = pP
	if pP != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
cc:
	pQ = 110
	ia = 0
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[62])))
	bN = Fn5975(m, B0)
	a = m.M
	if bN == ia {
		fH = E
		fI = pQ
		fJ = S
		fK = ia
		fL = v
		goto C
	}
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		vM = E
		vN = pQ
		vO = S
		vP = ia
		vQ = bN
		vR = v
		goto bJ
	}
	ib = 0
	pR = 110
	pS = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[92])))
	B2 = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[106])))
	B3 = m.Env.PyDict_SetItem(m, bo, B1, B2)
	a = m.M
	if B3 < ib {
		dl = E
		dm = pR
		dn = S
		do = ib
		dp = bo
		dq = bN
		dr = v
		goto s
	}
	fk = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[118])))
	B5 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[90])))
	B6 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[34])))
	B7 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[119])))
	cF = Fn5981(m, fk+764752, 8, B4, B5, B6, B7)
	a = m.M
	if cF == 0 {
		dl = E
		dm = pR
		dn = S
		do = ib
		dp = bo
		dq = bN
		dr = v
		goto s
	}
	B8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = bo
	fl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fl {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl + 1
	if fl == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fl
	if fl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ac:
	pT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	cG = Fn5976(m, bN, b+52, -2147483647, pT)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < pU {
		goto cd
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = pV
	if pV != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	pW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pW {
		goto ce
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pX
	if pX != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ce:
	pY = 110
	if cG == 0 {
		fD = E
		fE = pY
		fF = S
		fG = v
		goto D
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Ca = m.G9
	Cb = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[120])))
	if B9 != Ca {
		goto fe
	}
	Cc = m.Env.PyDict_SetItem(m, E, pZ, cG)
	a = m.M
	p0 = Cc
ff:
	p1 = 0
	if p0 < p1 {
		bY = E
		bZ = pY
		b0 = S
		b1 = cG
		b2 = p1
		b3 = v
		goto p
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < p2 {
		goto cf
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = p3
	if p3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cf:
	p4 = 100
	gM = 0
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[116])))
	cH = Fn5982(m, S, Cf, v, E, gM, gM)
	a = m.M
	if cH == gM {
		fH = E
		fI = p4
		fJ = S
		fK = gM
		fL = v
		goto C
	}
	Cg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	p5 = 0
	p6 = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[34])))
	Ci = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[116])))
	Cj = m.Env.PyDict_SetItem(m, Ch, Ci, cH)
	a = m.M
	if Cj < p5 {
		bY = E
		bZ = p4
		b0 = S
		b1 = cH
		b2 = p5
		b3 = v
		goto p
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < p7 {
		goto cg
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = p8
	if p8 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cg:
	p9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < p9 {
		goto ch
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qa
	if qa != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ch:
	qb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < qb {
		goto ci
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = qc
	if qc != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	qd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < qd {
		goto cj
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = qe
	if qe != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cj:
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[78])))
	cI = Fn5975(m, Cl)
	a = m.M
	if cI != 0 {
		goto fg
	}
	c = ax
	d = 120
	goto a
fe:
	Cd = m.Env.PyObject_SetItem(m, E, pZ, cG)
	a = m.M
	p0 = Cd
	goto ff
fg:
	qf = 120
	ic = 0
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[75])))
	eh = Fn5975(m, Cn)
	a = m.M
	if eh == ic {
		aA = qf
		aB = ic
		aC = cI
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cI
	T = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if T == 0 {
		aH = qf
		aI = 0
		aJ = eh
		aK = ic
		aL = cI
		goto j
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < qg {
		goto ck
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = qh
	if qh != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ck:
	qi = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qi {
		goto cl
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qj
	if qj != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cl:
	qk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qk {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = qk + 1
fh:
	gN = 120
	g = Fn5978(m, T)
	a = m.M
	if g == 0 {
		i1 = T
		vJ = gN
		goto cm
	}
	ql = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ql {
		goto cn
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qm
	if qm != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cn:
	id = 0
	h = Fn5979(m, id, g)
	a = m.M
	if h == id {
		i3 = T
		i4 = gN
		i5 = id
		i6 = g
		goto ab
	}
	ie = 0
	ig = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[121])))
	Co = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[90])))
	Cp = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[122])))
	e = Fn5980(m, h, g, qn, qn, ie, Co, Cp)
	a = m.M
	if e == ie {
		fH = T
		fI = gN
		fJ = h
		fK = ie
		fL = g
		goto C
	}
	if g == T {
		goto fi
	}
	qo = 0
	Cq = m.G1
	Cr = m.Env.PyDict_SetItemString(m, e, Cq+106098, T)
	a = m.M
	if Cr < qo {
		bY = T
		bZ = gN
		b0 = h
		b1 = e
		b2 = qo
		b3 = g
		goto p
	}
fi:
	qp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qp {
		goto co
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qq
	if qq != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
co:
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp != 0 {
		goto fj
	}
	qr = 0
	x = 128
	y = qr
	z = h
	A = e
	B = qr
	C = g
	goto d
cm:
	eK = 0
	a1 = i1
	a2 = vJ
	a3 = eK
	a4 = i1
	a5 = eK
	a6 = eK
	a7 = eK
	a8 = eK
	a9 = eK
	goto o
fj:
	qs = 0
	qt = 128
	qu = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[92])))
	Ct = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[121])))
	Cu = m.Env.PyDict_SetItem(m, bp, Cs, Ct)
	a = m.M
	if Cu < qs {
		bY = bp
		bZ = qt
		b0 = h
		b1 = e
		b2 = qs
		b3 = g
		goto p
	}
	ih = 0
	fm = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[123])))
	Cw = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[90])))
	Cx = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[34])))
	Cy = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[124])))
	bq = Fn5981(m, fm+764768, ih, Cv, Cw, Cx, Cy)
	a = m.M
	if bq == ih {
		bY = bp
		bZ = qt
		b0 = h
		b1 = e
		b2 = ih
		b3 = g
		goto p
	}
	Cz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = bp
	fn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fn + 1
	if fn == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	CA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CB = m.G9
	CC = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[96])))
	if CA != CB {
		goto fk
	}
	CD = m.Env.PyDict_SetItem(m, e, qv, bq)
	a = m.M
	qw = CD
fl:
	qx = 0
	if qx <= qw {
		goto fm
	}
	x = 128
	y = qx
	z = h
	A = e
	B = bq
	C = g
	goto d
fk:
	CE = m.Env.PyObject_SetItem(m, e, qv, bq)
	a = m.M
	qw = CE
	goto fl
fm:
	qy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qy {
		goto cp
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = qz
	if qz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cp:
	ii = 131
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		qA = 0
		x = ii
		y = qA
		z = h
		A = e
		B = qA
		C = g
		goto d
	}
	ij = 0
	qB = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[92])))
	CG = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[125])))
	CH = m.Env.PyDict_SetItem(m, br, CF, CG)
	a = m.M
	if CH < ij {
		x = ii
		y = ij
		z = h
		A = e
		B = br
		C = g
		goto d
	}
	fo = m.G1
	CI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[126])))
	CJ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[90])))
	CK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[34])))
	CL = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[127])))
	bs = Fn5981(m, fo+764784, 8, CI, CJ, CK, CL)
	a = m.M
	if bs == 0 {
		x = ii
		y = ij
		z = h
		A = e
		B = br
		C = g
		goto d
	}
	CM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = br
	fp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fp {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fp + 1
	if fp == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fp
	if fp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	CN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	CO = m.G9
	CP = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[99])))
	if CN != CO {
		goto fn
	}
	CQ = m.Env.PyDict_SetItem(m, e, qC, bs)
	a = m.M
	qD = CQ
fo:
	qE = 0
	if qE <= qD {
		goto fp
	}
	ap = bs
	aq = 131
	ar = h
	as = e
	at = 0
	au = qE
	av = g
	goto f
fn:
	CR = m.Env.PyObject_SetItem(m, e, qC, bs)
	a = m.M
	qD = CR
	goto fo
fp:
	qF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qF {
		goto cq
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qG
	if qG != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cq:
	CS = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[62])))
	bt = Fn5975(m, CT)
	a = m.M
	if bt == 0 {
		goto cr
	}
	gO = 137
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP != 0 {
		goto fq
	}
	ik = 0
	bC = gO
	bD = ik
	bE = h
	bF = e
	bG = ik
	bH = bt
	bI = ik
	bJ = g
	goto q
cr:
	vI = 0
	x = 137
	y = vI
	z = h
	A = e
	B = vI
	C = g
	goto d
fq:
	qH = 0
	qI = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[128])))
	CV = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[129])))
	CW = m.Env.PyDict_SetItem(m, aP, CU, CV)
	a = m.M
	if !(qH <= CW) {
		bC = gO
		bD = qH
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	il = 0
	qJ = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[92])))
	CY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[125])))
	CZ = m.Env.PyDict_SetItem(m, aP, CX, CY)
	a = m.M
	if !(il <= CZ) {
		bC = gO
		bD = il
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	fq = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[130])))
	C1 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[90])))
	C2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[34])))
	C3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[131])))
	bO = Fn5981(m, fq+764800, 8, C0, C1, C2, C3)
	a = m.M
	if bO == 0 {
		bC = gO
		bD = il
		bE = h
		bF = e
		bG = aP
		bH = bt
		bI = 0
		bJ = g
		goto q
	}
	C4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	C5 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = im
	qK = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qK {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = qK + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aP
	fr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fr {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr + 1
	if fr == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
af:
	qL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	cJ = Fn5976(m, bt, b+52, -2147483647, qL)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < qM {
		goto cs
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = qN
	if qN != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cs:
	qO = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < qO {
		goto ct
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = qP
	if qP != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ct:
	if cJ == 0 {
		goto cr
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C7 = m.G9
	C8 = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[102])))
	if C6 != C7 {
		goto fs
	}
	C9 = m.Env.PyDict_SetItem(m, e, qQ, cJ)
	a = m.M
	qR = C9
ft:
	qS = 0
	if qS <= qR {
		goto fu
	}
	ap = cJ
	aq = 137
	ar = h
	as = e
	at = 0
	au = qS
	av = g
	goto f
fs:
	Da = m.Env.PyObject_SetItem(m, e, qQ, cJ)
	a = m.M
	qR = Da
	goto ft
fu:
	qT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < qT {
		goto cu
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = qU
	if qU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
cu:
	in = 0
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[121])))
	cK = Fn5982(m, h, Dc, g, e, in, in)
	a = m.M
	if cK == 0 {
		x = 120
		y = in
		z = h
		A = e
		B = 0
		C = g
		goto d
	}
	Dd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	qV = 0
	qW = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[34])))
	Df = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[121])))
	Dg = m.Env.PyDict_SetItem(m, De, Df, cK)
	a = m.M
	if !(qV <= Dg) {
		ap = cK
		aq = 120
		ar = h
		as = e
		at = 0
		au = qV
		av = g
		goto f
	}
	qX = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < qX {
		goto cv
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = qY
	if qY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
cv:
	qZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < qZ {
		goto cw
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q0
	if q0 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cw:
	q1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q1 {
		goto cx
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q2
	if q2 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cx:
	q3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q3 {
		goto cy
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q4
	if q4 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cy:
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[78])))
	cL = Fn5975(m, Di)
	a = m.M
	if cL == 0 {
		c = ax
		d = 153
		goto a
	}
	q5 = 153
	io = 0
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[75])))
	ei = Fn5975(m, Dk)
	a = m.M
	if ei == io {
		aA = q5
		aB = io
		aC = cL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cL
	U = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if U == 0 {
		aH = q5
		aI = 0
		aJ = ei
		aK = io
		aL = cL
		goto j
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < q6 {
		goto cz
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = q7
	if q7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
cz:
	q8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < q8 {
		goto cA
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = q9
	if q9 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
cA:
	ra = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ra {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ra + 1
fv:
	ip = 153
	s = Fn5978(m, U)
	a = m.M
	if s == 0 {
		v2 = ip
		i2 = U
		goto bx
	}
	rb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rb {
		goto cB
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rc
	if rc != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cB:
	iq = 0
	L = Fn5979(m, iq, s)
	a = m.M
	if L == iq {
		fM = ip
		fN = iq
		fO = U
		fP = s
		goto B
	}
	rd = 0
	ir = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[133])))
	Dl = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[90])))
	Dm = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[134])))
	w = Fn5980(m, L, s, re, re, rd, Dl, Dm)
	a = m.M
	if w == 0 {
		x = ip
		y = rd
		z = L
		A = U
		B = 0
		C = s
		goto d
	}
	if s == U {
		goto fw
	}
	rf = 0
	Dn = m.G1
	Do = m.Env.PyDict_SetItemString(m, w, Dn+106098, U)
	a = m.M
	if !(rf <= Do) {
		ap = w
		aq = 153
		ar = L
		as = U
		at = 0
		au = rf
		av = s
		goto f
	}
fw:
	rg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < rg {
		goto cC
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = rh
	if rh != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cC:
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[62])))
	bu = Fn5975(m, Dq)
	a = m.M
	if bu == 0 {
		fD = w
		fE = 156
		fF = L
		fG = s
		goto D
	}
	gP = 156
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		ri = 0
		dl = w
		dm = gP
		dn = L
		do = ri
		dp = bu
		dq = ri
		dr = s
		goto s
	}
	rj = 0
	rk = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[105])))
	Ds = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[125])))
	Dt = m.Env.PyDict_SetItem(m, aQ, Dr, Ds)
	a = m.M
	if Dt < rj {
		dl = w
		dm = gP
		dn = L
		do = rj
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	is = 0
	rl = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[92])))
	Dv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[106])))
	Dw = m.Env.PyDict_SetItem(m, aQ, Du, Dv)
	a = m.M
	if Dw < is {
		dl = w
		dm = gP
		dn = L
		do = is
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	fs = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[135])))
	Dy = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[90])))
	Dz = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[34])))
	DA = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[136])))
	cM = Fn5981(m, fs+764816, 8, Dx, Dy, Dz, DA)
	a = m.M
	if cM == 0 {
		dl = w
		dm = gP
		dn = L
		do = is
		dp = bu
		dq = aQ
		dr = s
		goto s
	}
	DB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = aQ
	ft = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ft {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ft + 1
	if ft == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ft
	if ft != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ag:
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cM
	cN = Fn5976(m, bu, b+52, -2147483647, rm)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < rn {
		goto cD
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = ro
	if ro != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cD:
	rp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rp {
		goto cE
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rq
	if rq != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cE:
	rr = 156
	if cN == 0 {
		fD = w
		fE = rr
		fF = L
		fG = s
		goto D
	}
	DC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	DD = m.G9
	DE = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[109])))
	if DC != DD {
		goto fx
	}
	DF = m.Env.PyDict_SetItem(m, w, rs, cN)
	a = m.M
	rt = DF
fy:
	ru = 0
	if rt < ru {
		bY = w
		bZ = rr
		b0 = L
		b1 = cN
		b2 = ru
		b3 = s
		goto p
	}
	rv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < rv {
		goto cF
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = rw
	if rw != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cF:
	rx = 153
	gQ = 0
	DH = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[133])))
	cO = Fn5982(m, L, DI, s, w, gQ, gQ)
	a = m.M
	if cO == gQ {
		fH = w
		fI = rx
		fJ = L
		fK = gQ
		fL = s
		goto C
	}
	DJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	ry = 0
	rz = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[34])))
	DL = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[133])))
	DM = m.Env.PyDict_SetItem(m, DK, DL, cO)
	a = m.M
	if DM < ry {
		bY = w
		bZ = rx
		b0 = L
		b1 = cO
		b2 = ry
		b3 = s
		goto p
	}
	rA = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < rA {
		goto cG
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = rB
	if rB != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cG:
	rC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rC {
		goto cH
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rD
	if rD != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cH:
	rE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rE {
		goto cI
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rF
	if rF != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cI:
	rG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < rG {
		goto cJ
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = rH
	if rH != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cJ:
	DN = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[121])))
	cP = Fn5975(m, DO)
	a = m.M
	if cP != 0 {
		goto fz
	}
	c = ax
	d = 165
	goto a
fx:
	DG = m.Env.PyObject_SetItem(m, w, rs, cN)
	a = m.M
	rt = DG
	goto fy
fz:
	rI = 165
	it = 0
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[133])))
	ej = Fn5975(m, DQ)
	a = m.M
	if ej == it {
		aA = rI
		aB = it
		aC = cP
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	V = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if V == 0 {
		aH = rI
		aI = 0
		aJ = ej
		aK = it
		aL = cP
		goto j
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rJ {
		goto cK
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rK
	if rK != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cK:
	rL = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < rL {
		goto cL
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = rM
	if rM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cL:
	rN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rN {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = rN + 1
fA:
	gR = 165
	N = Fn5978(m, V)
	a = m.M
	if N == 0 {
		i1 = V
		vJ = gR
		goto cm
	}
	rO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rO {
		goto cM
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rP
	if rP != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cM:
	iu = 0
	ac = Fn5979(m, iu, N)
	a = m.M
	if ac == iu {
		i3 = V
		i4 = gR
		i5 = iu
		i6 = N
		goto ab
	}
	iv = 0
	iw = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[137])))
	DR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[90])))
	DS = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[138])))
	W = Fn5980(m, ac, N, rQ, rQ, iv, DR, DS)
	a = m.M
	if W == iv {
		fH = V
		fI = gR
		fJ = ac
		fK = iv
		fL = N
		goto C
	}
	if N == V {
		goto fB
	}
	rR = 0
	DT = m.G1
	DU = m.Env.PyDict_SetItemString(m, W, DT+106098, V)
	a = m.M
	if DU < rR {
		bY = V
		bZ = gR
		b0 = ac
		b1 = W
		b2 = rR
		b3 = N
		goto p
	}
fB:
	rS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < rS {
		goto cN
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = rT
	if rT != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cN:
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[62])))
	cQ = Fn5975(m, DW)
	a = m.M
	if cQ == 0 {
		goto cO
	}
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP != 0 {
		goto fC
	}
	bT = 168
	bU = ac
	bV = W
	bW = cQ
	bX = N
u:
	vw = 0
	dA = bT
	dB = vw
	dC = bU
	dD = bV
	dE = bW
	dF = vw
	dG = bX
	goto z
cO:
	vH = 0
	x = 168
	y = vH
	z = ac
	A = W
	B = vH
	C = N
	goto d
cP:
	bC = 168
	bD = rU
	bE = ac
	bF = W
	bG = cQ
	bH = bP
	bI = 0
	bJ = N
	goto q
cQ:
	vG = 0
	aH = vD
	aI = vG
	aJ = vE
	aK = vG
	aL = vF
	goto j
cR:
	ap = vx
	aq = vy
	ar = vz
	as = vA
	at = vB
	au = 0
	av = vC
	goto f
fC:
	rU = 0
	rV = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[92])))
	DY = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[106])))
	DZ = m.Env.PyDict_SetItem(m, bP, DX, DY)
	a = m.M
	if DZ < rU {
		goto cP
	}
	fu = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[139])))
	D1 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[90])))
	D2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[34])))
	D3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[140])))
	cR = Fn5981(m, fu+764832, 8, D0, D1, D2, D3)
	a = m.M
	if cR == 0 {
		goto cP
	}
	D4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = bP
	fv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fv {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fv + 1
	if fv == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fv
	if fv != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ah:
	rW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	cS = Fn5976(m, cQ, b+52, -2147483647, rW)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < rX {
		goto cS
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = rY
	if rY != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cS:
	rZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < rZ {
		goto cT
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = r0
	if r0 != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
cT:
	if cS == 0 {
		goto cO
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	D6 = m.G9
	D7 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[120])))
	if D5 != D6 {
		goto fD
	}
	D8 = m.Env.PyDict_SetItem(m, W, r1, cS)
	a = m.M
	r2 = D8
fE:
	r3 = 0
	if r3 <= r2 {
		goto fF
	}
	ap = cS
	aq = 168
	ar = ac
	as = W
	at = 0
	au = r3
	av = N
	goto f
fD:
	D9 = m.Env.PyObject_SetItem(m, W, r1, cS)
	a = m.M
	r2 = D9
	goto fE
fF:
	r4 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < r4 {
		goto cU
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = r5
	if r5 != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cU:
	ix = 0
	Ea = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[137])))
	cT = Fn5982(m, ac, Eb, N, W, ix, ix)
	a = m.M
	if cT == 0 {
		x = 165
		y = ix
		z = ac
		A = W
		B = 0
		C = N
		goto d
	}
	Ec = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	r6 = 0
	r7 = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[34])))
	Ee = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[137])))
	Ef = m.Env.PyDict_SetItem(m, Ed, Ee, cT)
	a = m.M
	if !(r6 <= Ef) {
		ap = cT
		aq = 165
		ar = ac
		as = W
		at = 0
		au = r6
		av = N
		goto f
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < r8 {
		goto cV
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = r9
	if r9 != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cV:
	sa = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < sa {
		goto cW
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = sb
	if sb != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cW:
	sc = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < sc {
		goto cX
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = sd
	if sd != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cX:
	se = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < se {
		goto cY
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sf
	if sf != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cY:
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[89])))
	ek = Fn5975(m, Eh)
	a = m.M
	if ek == 0 {
		c = ax
		d = 180
		goto a
	}
	Ei = m.G37
	cU = Fn5977(m, ek, Ei)
	a = m.M
	if cU == 0 {
		aA = 180
		aB = 0
		aC = ek
		goto h
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < sg {
		goto cZ
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = sh
	if sh != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cZ:
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[121])))
	el = Fn5975(m, Ek)
	a = m.M
	if el == 0 {
		aM = 180
		aN = 0
		aO = cU
		goto i
	}
	em = Fn5983(m, cU, el)
	a = m.M
	if em == 0 {
		vD = 180
		vE = cU
		vF = el
		goto cQ
	}
	si = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < si {
		goto c0
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = sj
	if sj != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
c0:
	sk = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < sk {
		goto c1
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sl
	if sl != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
c1:
	iy = 0
	sm = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[34])))
	Em = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[141])))
	En = m.Env.PyDict_SetItem(m, El, Em, em)
	a = m.M
	if !(iy <= En) {
		dc = 179
		dd = iy
		de = em
		goto t
	}
	sn = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sn {
		goto c2
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = so
	if so != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
c2:
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[103])))
	en = Fn5975(m, Ep)
	a = m.M
	if en == 0 {
		c = ax
		d = 184
		goto a
	}
	Eq = m.G37
	cV = Fn5977(m, en, Eq)
	a = m.M
	if cV == 0 {
		dc = 184
		dd = iy
		de = en
		goto t
	}
	sp = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < sp {
		goto c3
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sq
	if sq != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
c3:
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[133])))
	eo = Fn5975(m, Es)
	a = m.M
	if eo == 0 {
		aA = 184
		aB = 0
		aC = cV
		goto h
	}
	ep = Fn5983(m, cV, eo)
	a = m.M
	if ep == 0 {
		fM = 184
		fN = 0
		fO = eo
		fP = cV
		goto B
	}
	sr = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < sr {
		goto c4
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ss
	if ss != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
c4:
	st = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < st {
		goto c5
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = su
	if su != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
c5:
	iz = 0
	sv = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[34])))
	Eu = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[142])))
	Ev = m.Env.PyDict_SetItem(m, Et, Eu, ep)
	a = m.M
	if !(iz <= Ev) {
		aM = 183
		aN = iz
		aO = ep
		goto i
	}
	sw = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < sw {
		goto c6
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = sx
	if sx != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
c6:
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[110])))
	eq = Fn5975(m, Ex)
	a = m.M
	if eq == 0 {
		c = ax
		d = 187
		goto a
	}
	Ey = m.G37
	cW = Fn5977(m, eq, Ey)
	a = m.M
	if cW == 0 {
		aM = 187
		aN = iz
		aO = eq
		goto i
	}
	sy = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < sy {
		goto c7
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = sz
	if sz != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
c7:
	iA = 0
	sA = 187
	Ez = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[137])))
	er = Fn5975(m, EA)
	a = m.M
	if er == iA {
		dc = sA
		dd = iA
		de = cW
		goto t
	}
	es = Fn5983(m, cW, er)
	a = m.M
	if es == 0 {
		gV = sA
		gW = iA
		gX = er
		gY = cW
		goto N
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < sB {
		goto c8
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = sC
	if sC != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
c8:
	sD = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < sD {
		goto c9
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = sE
	if sE != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
c9:
	iB = 0
	sF = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[34])))
	EC = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[143])))
	ED = m.Env.PyDict_SetItem(m, EB, EC, es)
	a = m.M
	if !(iB <= ED) {
		aA = 187
		aB = iB
		aC = es
		goto h
	}
	sG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < sG {
		goto da
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = sH
	if sH != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
da:
	EE = m.G1
	EF = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[112])))
	et = Fn5975(m, EF)
	a = m.M
	if et == 0 {
		c = ax
		d = 189
		goto a
	}
	EG = m.G37
	cX = Fn5977(m, et, EG)
	a = m.M
	if cX == 0 {
		aA = 189
		aB = iB
		aC = et
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < sI {
		goto db
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = sJ
	if sJ != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
db:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[121])))
	eu = Fn5975(m, EI)
	a = m.M
	if eu == 0 {
		aM = 189
		aN = 0
		aO = cX
		goto i
	}
	ev = Fn5983(m, cX, eu)
	a = m.M
	if ev == 0 {
		vD = 189
		vE = cX
		vF = eu
		goto cQ
	}
	sK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < sK {
		goto dc
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = sL
	if sL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dc:
	sM = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < sM {
		goto dd
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sN
	if sN != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
dd:
	iC = 0
	sO = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[34])))
	EK = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[144])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, ev)
	a = m.M
	if !(iC <= EL) {
		dc = 189
		dd = iC
		de = ev
		goto t
	}
	sP = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < sP {
		goto de
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = sQ
	if sQ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
de:
	EM = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[114])))
	ew = Fn5975(m, EN)
	a = m.M
	if ew == 0 {
		c = ax
		d = 191
		goto a
	}
	EO = m.G37
	cY = Fn5977(m, ew, EO)
	a = m.M
	if cY == 0 {
		dc = 191
		dd = iC
		de = ew
		goto t
	}
	sR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < sR {
		goto df
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = sS
	if sS != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
df:
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[133])))
	ex = Fn5975(m, EQ)
	a = m.M
	if ex == 0 {
		aA = 191
		aB = 0
		aC = cY
		goto h
	}
	ey = Fn5983(m, cY, ex)
	a = m.M
	if ey == 0 {
		fM = 191
		fN = 0
		fO = ex
		fP = cY
		goto B
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < sT {
		goto dg
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = sU
	if sU != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
dg:
	sV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < sV {
		goto dh
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = sW
	if sW != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
dh:
	iD = 0
	sX = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[34])))
	ES = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[145])))
	ET = m.Env.PyDict_SetItem(m, ER, ES, ey)
	a = m.M
	if !(iD <= ET) {
		aM = 191
		aN = iD
		aO = ey
		goto i
	}
	sY = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < sY {
		goto di
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = sZ
	if sZ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
di:
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[116])))
	ez = Fn5975(m, EV)
	a = m.M
	if ez == 0 {
		c = ax
		d = 193
		goto a
	}
	EW = m.G37
	cZ = Fn5977(m, ez, EW)
	a = m.M
	if cZ == 0 {
		aM = 193
		aN = iD
		aO = ez
		goto i
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < s0 {
		goto dj
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = s1
	if s1 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
dj:
	iE = 0
	s2 = 193
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[137])))
	eA = Fn5975(m, EY)
	a = m.M
	if eA == iE {
		dc = s2
		dd = iE
		de = cZ
		goto t
	}
	eB = Fn5983(m, cZ, eA)
	a = m.M
	if eB == 0 {
		gV = s2
		gW = iE
		gX = eA
		gY = cZ
		goto N
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < s3 {
		goto dk
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = s4
	if s4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dk:
	s5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < s5 {
		goto dl
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = s6
	if s6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dl:
	gS = 0
	s7 = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[34])))
	E0 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[146])))
	E1 = m.Env.PyDict_SetItem(m, EZ, E0, eB)
	a = m.M
	if !(gS <= E1) {
		aA = 193
		aB = gS
		aC = eB
		goto h
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < s8 {
		goto dm
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = s9
	if s9 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dm:
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[78])))
	aZ = Fn5975(m, E3)
	a = m.M
	if aZ == 0 {
		c = ax
		d = 196
		goto a
	}
	ta = 196
	E4 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[75])))
	bv = Fn5975(m, E5)
	a = m.M
	if bv == 0 {
		aA = ta
		aB = gS
		aC = aZ
		goto h
	}
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[68])))
	c0 = Fn5975(m, E7)
	a = m.M
	if c0 == 0 {
		aH = ta
		aI = 0
		aJ = bv
		aK = gS
		aL = aZ
		goto j
	}
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[85])))
	eC = Fn5975(m, E9)
	a = m.M
	if eC == 0 {
		tb = 0
		x = 196
		y = tb
		z = bv
		A = c0
		B = tb
		C = aZ
		goto d
	}
	eD = Fn5977(m, c0, eC)
	a = m.M
	if eD == 0 {
		tc = 0
		ap = eC
		aq = 196
		ar = bv
		as = c0
		at = tc
		au = tc
		av = aZ
		goto f
	}
	td = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < td {
		goto dn
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = te
	if te != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dn:
	tf = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < tf {
		goto do
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = tg
	if tg != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
do:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	O = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if O == 0 {
		bT = 196
		bU = bv
		bV = 0
		bW = eD
		bX = aZ
		goto u
	}
	th = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < th {
		goto dp
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ti
	if ti != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
dp:
	tj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tj {
		goto dq
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tk
	if tk != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
dq:
	tl = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < tl {
		goto dr
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = tm
	if tm != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dr:
	tn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tn {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = tn + 1
fG:
	gT = 196
	j = Fn5978(m, O)
	a = m.M
	if j == 0 {
		iF = 0
		k = O
		l = gT
		n = iF
		o = O
		p = iF
		q = iF
		goto c
	}
	to = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < to {
		goto ds
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tp
	if tp != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ds:
	tq = 0
	F = Fn5979(m, tq, j)
	a = m.M
	if F == 0 {
		iG = 0
		ap = O
		aq = gT
		ar = j
		as = tq
		at = iG
		au = iG
		av = iG
		goto f
	}
	tr = 0
	iH = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[147])))
	Fa = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[90])))
	Fb = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[148])))
	t = Fn5980(m, F, j, ts, ts, tr, Fa, Fb)
	a = m.M
	if t == 0 {
		tt = 0
		ap = O
		aq = gT
		ar = j
		as = tr
		at = F
		au = tt
		av = tt
		goto f
	}
	if j == O {
		goto fH
	}
	tu = 0
	Fc = m.G1
	Fd = m.Env.PyDict_SetItemString(m, t, Fc+106098, O)
	a = m.M
	if Fd < tu {
		vx = O
		vy = gT
		vz = j
		vA = tu
		vB = F
		vC = t
		goto cR
	}
fH:
	tv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < tv {
		goto dt
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = tw
	if tw != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dt:
	tx = 199
	iI = 0
	Fe = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[62])))
	a0 = Fn5975(m, Ff)
	a = m.M
	if a0 == iI {
		bT = tx
		bU = j
		bV = iI
		bW = F
		bX = t
		goto u
	}
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		dA = tx
		dB = 0
		dC = j
		dD = iI
		dE = F
		dF = a0
		dG = t
		goto z
	}
	ty = 0
	gU = 199
	tz = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[149])))
	Fh = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[150])))
	Fi = m.Env.PyDict_SetItem(m, an, Fg, Fh)
	a = m.M
	if Fi < ty {
		eR = gU
		eS = j
		eT = ty
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	tA = 0
	tB = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[151])))
	Fk = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[152])))
	Fl = m.Env.PyDict_SetItem(m, an, Fj, Fk)
	a = m.M
	if Fl < tA {
		eR = gU
		eS = j
		eT = tA
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	iJ = 0
	tC = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[92])))
	Fn = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[106])))
	Fo = m.Env.PyDict_SetItem(m, an, Fm, Fn)
	a = m.M
	if Fo < iJ {
		eR = gU
		eS = j
		eT = iJ
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	fw = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[153])))
	Fq = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[90])))
	Fr = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[34])))
	Fs = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[154])))
	bQ = Fn5981(m, fw+764848, 8, Fp, Fq, Fr, Fs)
	a = m.M
	if bQ == 0 {
		eR = gU
		eS = j
		eT = iJ
		eU = an
		eV = F
		eW = a0
		eX = t
		goto x
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	Fu = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = iK
	tD = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < tD {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = tD + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = an
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fx + 1
	if fx == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fx
	if fx != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	tE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	c1 = Fn5976(m, a0, b+52, -2147483647, tE)
	a = m.M
	tF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tF {
		goto du
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tG
	if tG != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
du:
	tH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < tH {
		goto dv
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = tI
	if tI != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
dv:
	if c1 == 0 {
		bT = 199
		bU = j
		bV = 0
		bW = F
		bX = t
		goto u
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fw = m.G9
	Fx = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[156])))
	if Fv != Fw {
		goto fJ
	}
	Fy = m.Env.PyDict_SetItem(m, t, tJ, c1)
	a = m.M
	tK = Fy
fK:
	tL = 0
	if tL <= tK {
		goto fL
	}
	eL = c1
	eM = 199
	eN = j
	eO = F
	eP = tL
	eQ = t
	goto y
fJ:
	Fz = m.Env.PyObject_SetItem(m, t, tJ, c1)
	a = m.M
	tK = Fz
	goto fK
fL:
	tM = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < tM {
		goto dw
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = tN
	if tN != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dw:
	iL = 0
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[147])))
	c2 = Fn5982(m, F, FB, j, t, iL, iL)
	a = m.M
	if c2 == 0 {
		bT = 196
		bU = j
		bV = iL
		bW = F
		bX = t
		goto u
	}
	FC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	tO = 0
	tP = m.G1
	FD = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[34])))
	FE = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[147])))
	FF = m.Env.PyDict_SetItem(m, FD, FE, c2)
	a = m.M
	if !(tO <= FF) {
		eL = c2
		eM = 196
		eN = j
		eO = F
		eP = tO
		eQ = t
		goto y
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < tQ {
		goto dx
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = tR
	if tR != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dx:
	tS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < tS {
		goto dy
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = tT
	if tT != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dy:
	tU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < tU {
		goto dz
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = tV
	if tV != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dz:
	tW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < tW {
		goto dA
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = tX
	if tX != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dA:
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[68])))
	c3 = Fn5975(m, FH)
	a = m.M
	if c3 == 0 {
		c = ax
		d = 212
		goto a
	}
	FI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[85])))
	eE = Fn5975(m, FJ)
	a = m.M
	if eE == 0 {
		aM = 212
		aN = 0
		aO = c3
		goto i
	}
	eF = Fn5977(m, c3, eE)
	a = m.M
	if eF == 0 {
		tY = 0
		bT = 212
		bU = c3
		bV = tY
		bW = eE
		bX = tY
		goto u
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < tZ {
		goto dB
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = t0
	if t0 != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dB:
	t1 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < t1 {
		goto dC
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = t2
	if t2 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eF
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		aA = 212
		aB = 0
		aC = eF
		goto h
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < t3 {
		goto dD
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = t4
	if t4 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dD:
	t5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < t5 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = t5 + 1
fM:
	iM = 212
	Z = Fn5978(m, G)
	a = m.M
	if Z == 0 {
		t6 = 0
		ae = iM
		af = t6
		ag = G
		ah = t6
		ai = G
		goto e
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < t7 {
		goto dE
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = t8
	if t8 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dE:
	t9 = 0
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		bT = iM
		bU = Z
		bV = t9
		bW = G
		bX = 0
		goto u
	}
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[61])))
	az = Fn5975(m, FL)
	a = m.M
	if az == 0 {
		bT = iM
		bU = Z
		bV = t9
		bW = G
		bX = ao
		goto u
	}
	ua = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[157])))
	FM = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[90])))
	X = Fn5980(m, az, Z, uc, uc, ao, FM, ua)
	a = m.M
	if X != 0 {
		goto fN
	}
	ud = 0
	iX = ua
	iY = G
	iZ = ud
	i0 = ud
dF:
	a1 = az
	a2 = 212
	a3 = 0
	a4 = Z
	a5 = iX
	a6 = iY
	a7 = iZ
	a8 = i0
	a9 = ao
	goto o
fN:
	if Z == G {
		goto fO
	}
	ue = 0
	FN = m.G1
	FO = m.Env.PyDict_SetItemString(m, X, FN+106098, G)
	a = m.M
	if FO < ue {
		vu = ue
		vv = G
		goto dG
	}
fO:
	uf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < uf {
		goto dH
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ug
	if ug != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dH:
	uh = 213
	iN = 0
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[62])))
	bR = Fn5975(m, FQ)
	a = m.M
	if bR == iN {
		iR = az
		iS = uh
		iT = Z
		iU = iN
		iV = X
		iW = ao
		goto aj
	}
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		vq = uh
		vr = bR
		vs = iN
		goto dI
	}
	iO = 0
	ui = 213
	uj = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[92])))
	FS = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[158])))
	FT = m.Env.PyDict_SetItem(m, bw, FR, FS)
	a = m.M
	if iO <= FT {
		goto fP
	}
	b4 = az
	b5 = ui
	b6 = Z
	b7 = bR
	b8 = bw
	b9 = iO
	ca = 0
	cb = X
	cc = ao
	goto v
dG:
	iX = vu
	iY = vv
	iZ = 0
	i0 = X
	goto dF
aj:
	vS = iR
	vT = iS
	vU = iT
	vV = iU
	vW = 0
	vX = iV
	vY = iW
	goto bI
dI:
	vt = 0
	a1 = az
	a2 = vq
	a3 = vt
	a4 = Z
	a5 = vr
	a6 = vs
	a7 = vt
	a8 = X
	a9 = ao
	goto o
fP:
	fy = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[159])))
	FV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[90])))
	FW = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[34])))
	FX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[160])))
	c4 = Fn5981(m, fy+764864, 8, FU, FV, FW, FX)
	a = m.M
	if c4 == 0 {
		b4 = az
		b5 = ui
		b6 = Z
		b7 = bR
		b8 = bw
		b9 = iO
		ca = 0
		cb = X
		cc = ao
		goto v
	}
	FY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bw
	fz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fz {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz + 1
	if fz == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fz
	if fz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ak:
	uk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uk
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = Fn5976(m, bR, b+52, -2147483647, uk)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ul {
		goto dJ
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = um
	if um != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dJ:
	un = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < un {
		goto dK
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = uo
	if uo != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dK:
	up = 213
	if c5 == 0 {
		vM = az
		vN = up
		vO = Z
		vP = 0
		vQ = X
		vR = ao
		goto bJ
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	F0 = m.G9
	F1 = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[161])))
	if FZ != F0 {
		goto fQ
	}
	F2 = m.Env.PyDict_SetItem(m, X, uq, c5)
	a = m.M
	ur = F2
fR:
	us = 0
	if ur < us {
		vq = up
		vr = us
		vs = c5
		goto dI
	}
	ut = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ut {
		goto dL
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = uu
	if uu != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
dL:
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[157])))
	c6 = Fn5982(m, az, F5, Z, X, ao, 1)
	a = m.M
	if c6 != 0 {
		goto fS
	}
	iP = 0
	iX = iP
	iY = iP
	iZ = iP
	i0 = X
	goto dF
fQ:
	F3 = m.Env.PyObject_SetItem(m, X, uq, c5)
	a = m.M
	ur = F3
	goto fR
fS:
	F6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	uv = 0
	uw = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[34])))
	F8 = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[157])))
	F9 = m.Env.PyDict_SetItem(m, F7, F8, c6)
	a = m.M
	if F9 < uv {
		vu = uv
		vv = c6
		goto dG
	}
	ux = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ux {
		goto dM
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = uy
	if uy != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
dM:
	uz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < uz {
		goto dN
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = uA
	if uA != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dN:
	uB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < uB {
		goto dO
	}
	uC = uB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = uC
	if uC != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dO:
	uD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < uD {
		goto dP
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = uE
	if uE != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
dP:
	uF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < uF {
		goto dQ
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = uG
	if uG != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
dQ:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		c = 1
		d = 223
		goto a
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[61])))
	ad = Fn5975(m, Gb)
	a = m.M
	if ad == 0 {
		aM = 223
		aN = 0
		aO = aa
		goto i
	}
	uH = 0
	iQ = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[37])))
	uI = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[162])))
	Gd = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[90])))
	ab = Fn5980(m, ad, Gc, uI, uI, aa, Gd, uH)
	a = m.M
	if ab == 0 {
		aH = 223
		aI = 0
		aJ = aa
		aK = uH
		aL = ad
		goto j
	}
	fA = 224
	uJ = 0
	Ge = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[62])))
	c7 = Fn5975(m, Gf)
	a = m.M
	if c7 == 0 {
		eL = ab
		eM = fA
		eN = aa
		eO = uJ
		eP = 0
		eQ = ad
		goto y
	}
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		vx = ab
		vy = fA
		vz = aa
		vA = c7
		vB = uJ
		vC = ad
		goto cR
	}
	uK = 0
	uL = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[92])))
	Gh = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[137])))
	Gi = m.Env.PyDict_SetItem(m, bS, Gg, Gh)
	a = m.M
	if Gi < uK {
		goto dR
	}
	fB = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[163])))
	Gk = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[90])))
	Gl = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[34])))
	Gm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[164])))
	c8 = Fn5981(m, fB+764880, 8, Gj, Gk, Gl, Gm)
	a = m.M
	if c8 == 0 {
		goto dR
	}
	Gn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = bS
	fC = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fC + 1
	if fC == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
al:
	uM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	c9 = Fn5976(m, c7, b+52, -2147483647, uM)
	a = m.M
	uN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < uN {
		goto dS
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = uO
	if uO != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
dS:
	uP = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < uP {
		goto dT
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = uQ
	if uQ != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
dT:
	if c9 == 0 {
		fD = ab
		fE = fA
		fF = aa
		fG = ad
		goto D
	}
	Go = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	Gp = m.G9
	Gq = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[161])))
	if Go != Gp {
		goto fT
	}
	Gr = m.Env.PyDict_SetItem(m, ab, uR, c9)
	a = m.M
	uS = Gr
fU:
	uT = 0
	if uS < uT {
		iR = ab
		iS = fA
		iT = aa
		iU = uT
		iV = c9
		iW = ad
		goto aj
	}
	uU = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < uU {
		goto dU
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = uV
	if uV != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
dU:
	uW = 223
	uX = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[162])))
	Gu = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[37])))
	da = Fn5982(m, ad, Gt, Gu, ab, aa, 1)
	a = m.M
	if da == 0 {
		fD = ab
		fE = uW
		fF = aa
		fG = ad
		goto D
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	uY = 0
	uZ = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[34])))
	Gx = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[162])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, da)
	a = m.M
	if Gy < uY {
		iR = ab
		iS = uW
		iT = aa
		iU = uY
		iV = da
		iW = ad
		goto aj
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < u0 {
		goto dV
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = u1
	if u1 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dV:
	u2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < u2 {
		goto dW
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = u3
	if u3 != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
dW:
	u4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < u4 {
		goto dX
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = u5
	if u5 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dX:
	u6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u6 {
		goto dY
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = u7
	if u7 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dY:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[157])))
	eG = Fn5975(m, GA)
	a = m.M
	if eG != 0 {
		goto fV
	}
	c = 1
	d = 236
	goto a
dR:
	vp = 0
	a1 = ab
	a2 = fA
	a3 = bS
	a4 = aa
	a5 = c7
	a6 = uK
	a7 = vp
	a8 = vp
	a9 = ad
	goto o
fT:
	Gs = m.Env.PyObject_SetItem(m, ab, uR, c9)
	a = m.M
	uS = Gs
	goto fU
fV:
	GB = m.G37
	db = Fn5977(m, eG, GB)
	a = m.M
	if db == 0 {
		aM = 236
		aN = 0
		aO = eG
		goto i
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < u8 {
		goto dZ
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = u9
	if u9 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dZ:
	va = 236
	vb = 0
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[162])))
	eH = Fn5975(m, GD)
	a = m.M
	if eH == 0 {
		vc = 0
		aH = va
		aI = vb
		aJ = vc
		aK = vc
		aL = db
		goto j
	}
	eI = Fn5983(m, db, eH)
	a = m.M
	if eI == 0 {
		aH = va
		aI = vb
		aJ = eH
		aK = 0
		aL = db
		goto j
	}
	vd = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vd {
		goto d0
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = ve
	if ve != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
d0:
	vf = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < vf {
		goto d1
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = vg
	if vg != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
d1:
	vh = 0
	vi = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[34])))
	GF = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[165])))
	GG = m.Env.PyDict_SetItem(m, GE, GF, eI)
	a = m.M
	if !(vh <= GG) {
		i7 = eI
		i8 = 235
		i9 = vh
		goto aa
	}
	vj = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < vj {
		goto d2
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = vk
	if vk != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d2:
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		goto b
	}
	vl = 0
	vm = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[34])))
	GI = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[166])))
	GJ = m.Env.PyDict_SetItem(m, GH, GI, eJ)
	a = m.M
	if !(vl <= GJ) {
		i7 = eJ
		i8 = 1
		i9 = vl
		goto aa
	}
	vn = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < vn {
		goto m
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = vo
	if vo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	goto m
d7:
	GR = m.Env.PyErr_Occurred(m)
	a = m.M
	if GR != 0 {
		goto m
	}
	GS = m.G1
	GT = m.G3
	GU = *(*int32)(unsafe.Add(a, uint32(GT)))
	m.Env.PyErr_SetString(m, GU, GS+25790)
	a = m.M
	goto m
d9:
	wT = 0
	goto ea
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dF, sW, b, it, dG, iu, sX, iv, iw, cL, sY, sZ, ix, iy, iz, iA int32
	var iB, iC, c, fL, iD, iE, s0, iF, iG, s1, s2, s3, s4, bg, iH, s5 int32
	var s6, co, fM, iI, iJ, iK, s7, s8, s9, ta, tb, tc, td, te, tf, fN int32
	var iL, tg, th, fO, ti, fP, iM, tj, tk, iN, iO, tl, bC, fQ, fR, iP int32
	var iQ, dH, tm, iR, iS, tn, to, tp, tq, cp, iT, tr, ts, cM, ar, iU int32
	var iV, dI, tt, iW, iX, tu, tv, tw, tx, cq, iY, iZ, ax, ty, tz, fS int32
	var ay, i0, i1, h, j, i2, tA, fT, tB, cN, i3, i4, tC, tD, tE, i5 int32
	var fU, cO, i6, i7, i8, i9, bD, ja, tF, i, jb, f, aM, jc, cP, aZ int32
	var tG, jd, tH, tI, dJ, je, tJ, tK, tL, tM, bh, jf, tN, tO, fV, tP int32
	var jg, tQ, jh, tR, tS, aG, tT, ji, jj, jk, tU, tV, jl, jm, jn, jo int32
	var fW, tW, tX, jp, tY, tZ, fX, dK, dL, jq, dM, cQ, cR, t0, E, K int32
	var g, F, B, d, e, S, bi, t1, t2, jr, t3, fY, js, fZ, jt, f0 int32
	var ju, dN, f1, jv, t4, t5, t6, jw, jx, jy, t7, cr, jz, t8, t9, ua int32
	var ub, uc, ud, ue, jA, jB, jC, uf, jD, ug, jE, uh, ui, aH, jF, uj int32
	var uk, ul, um, jG, jH, jI, jJ, jK, un, jL, uo, jM, up, uq, az, f2 int32
	var f3, jN, ur, us, jO, jP, jQ, dO, ut, jR, uu, f4, dP, dQ, dR, jS int32
	var dS, O, cS, jT, jU, a0, jV, Q, bj, bk, bl, uv, uw, jW, ux, f5 int32
	var jX, f6, jY, jZ, f7, dT, f8, j0, uy, uz, uA, j1, j2, j3, dU, J int32
	var j4, j5, cT, uB, f9, bE, uC, j6, ga, j7, gb, j8, uD, bF, bG, bH int32
	var uE, uF, uG, j9, uH, uI, a1, uJ, cs, uK, uL, uM, uN, uO, ka, gc int32
	var kb, kc, gd, kd, ke, kf, uP, kg, kh, ki, kj, kk, kl, km, kn, ko int32
	var uQ, uR, uS, ge, uT, kp, kq, uU, dV, uV, uW, dW, gf, kr, ks, bI int32
	var kt, uX, ku, kv, uY, uZ, u0, T, ct, kw, kx, ky, u1, u2, kz, kA int32
	var dX, kB, u3, kC, dY, kD, kE, cU, u4, u5, u6, u7, gg, kF, kG, u8 int32
	var u9, va, cV, kH, cW, kI, gh, gi, kJ, kK, aA, kL, kM, gj, vb, gk int32
	var cu, cX, kN, kO, kP, gl, vc, vd, ve, kQ, kR, R, aB, kS, kT, kU int32
	var kV, kW, vf, vg, vh, vi, kX, kY, kZ, k0, vj, vk, vl, k1, k2, k3 int32
	var k4, gm, bm, k5, k6, vm, dZ, k7, vn, vo, vp, vq, k8, vr, k9, vs int32
	var vt, ab, gn, vu, gp, la, lb, vv, vw, vx, vy, vz, vA, vB, vC, vD int32
	var vE, vF, cY, vG, bJ, gq, lc, gr, vH, ld, vI, vJ, vK, vL, vM, vN int32
	var vO, vP, vQ, vR, vS, cZ, bK, vT, d0, le, vU, vV, vW, vX, lf, vY int32
	var lg, vZ, v0, ac, gs, v1, lh, li, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, d1, wd, d2, gt, lj, aI, gu, we, lk, wf, wg, wh, wi int32
	var wj, wk, wl, wm, wn, wo, wp, c0, bL, wq, wr, ll, lm, ws, wt, wu int32
	var wv, d3, d4, d5, d6, ln, lo, a2, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, d7, ly, ww, wx, lz, lA, G, H, I, C, wy, d8, lB, wz, wA int32
	var wB, wC, lC, wD, lD, wE, wF, ad, bn, gv, wG, gw, lE, lF, wH, wI int32
	var wJ, wK, wL, wM, wN, wO, wP, wQ, wR, c1, wS, gx, bM, lG, wT, lH int32
	var wU, lI, wV, wW, ae, gy, wX, gz, lJ, lK, wY, wZ, w0, w1, w2, w3 int32
	var w4, w5, w6, w7, w8, c2, w9, gA, d9, lL, xa, ea, lM, xb, xc, xd int32
	var xe, lN, xf, lO, xg, xh, af, gB, xi, lP, lQ, xj, xk, xl, xm, xn int32
	var xo, xp, xq, xr, xs, xt, eb, xu, ec, gC, lR, aN, lS, lT, xv, xw int32
	var xx, gD, gE, gF, gG, lU, N, lV, lW, lX, gH, lY, lZ, l3, l4, xy int32
	var xz, xA, xB, l5, l6, l7, gI, l8, gJ, xC, xD, bo, l9, xE, xF, ma int32
	var xG, xH, gK, mb, mc, md, me, gL, mf, mg, xI, xJ, xK, c3, mh, c4 int32
	var gM, xL, mi, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, c5, mj int32
	var bN, xX, mk, xY, ml, xZ, x0, bO, c6, mm, mn, as, mo, mp, gN, x1 int32
	var mq, mr, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, ed, yd, ee int32
	var gO, ms, aO, mt, ye, yf, mu, mv, yg, yh, yi, ef, gP, gQ, gR, mw int32
	var gS, mx, my, mz, mA, eg, yj, mB, yk, yl, c7, gT, gU, gV, mC, mD int32
	var mE, mF, cv, cw, cx, cy, cz, bp, bq, br, bs, bt, bu, mG, D, aJ int32
	var mH, mI, c8, ym, gW, bP, yn, mJ, gX, mK, gY, mL, yo, bQ, bR, bS int32
	var yp, yq, yr, mM, ys, yt, U, gZ, yu, yv, yw, mN, yx, mO, yy, mP int32
	var mQ, g0, mR, mS, g1, mT, mU, mV, yz, yA, mW, mX, mY, mZ, m0, m1 int32
	var m2, m3, m4, yB, yC, yD, g2, yE, m5, m6, yF, eh, yG, yH, ei, g3 int32
	var m7, yI, yJ, m8, yK, m9, yL, yM, na, yN, yO, yP, yQ, yR, cA, nb int32
	var nc, yS, yT, yU, yV, yW, yX, yY, nd, ne, nf, ng, g4, cB, a3, yZ int32
	var y0, y1, y2, y3, g5, nh, ni, cC, nj, nk, nl, y4, nm, y5, nn, y6 int32
	var y7, aC, no, np, y8, y9, bT, nq, g6, nr, ns, nt, g7, nu, nv, za int32
	var zb, zc, zd, g8, ze, nw, nx, zf, ej, zg, g9, ek, ny, zh, zi, zj int32
	var zk, zl, nz, nA, nB, zm, ha, zn, c9, nC, nD, zo, zp, zq, nE, hb int32
	var da, nF, nG, nH, nI, zr, nJ, zs, nK, zt, zu, aD, nL, nM, zv, zw int32
	var bU, nN, hc, nO, nP, nQ, aP, nR, nS, nT, zx, hd, zy, db, he, nU int32
	var nV, zz, zA, zB, nW, el, nX, zC, em, dc, nY, zD, zE, zF, zG, nZ int32
	var n0, n1, zH, en, n2, zI, zJ, zK, zL, n3, zM, n4, zN, zO, ag, hf int32
	var zP, hg, n5, n6, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, dd int32
	var z1, hh, bV, n7, z2, n8, hi, z3, n9, z4, z5, ah, hj, z6, oa, z7 int32
	var z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, de, bW, ob, oc, Ai, eo int32
	var od, Aj, Ak, Al, Am, oe, An, of, Ao, Ap, ai, hk, Aq, og, oh, Ar int32
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, ep, AC, eq, hl, oi, aQ int32
	var AD, AE, oj, ok, AF, AG, AH, er, hm, hn, ho, ol, om, on, oo, op int32
	var oq, or, os, df, ot, es, ou, AI, AJ, AK, et, ov, ow, bX, bY, hp int32
	var hq, hr, ox, bZ, oy, eu, oz, AL, AM, AN, ev, oA, oB, oC, b0, AO int32
	var AP, AQ, AR, oD, oE, oF, AS, oG, hs, oH, oI, V, W, b1, oJ, AT int32
	var oK, oL, AU, AV, AW, dg, P, oM, oN, oO, oP, AX, AY, oQ, oR, ew int32
	var oS, AZ, oT, ex, oU, oV, dh, A0, A1, A2, A3, ht, oW, oX, A4, A5 int32
	var A6, di, oY, dj, oZ, dk, dl, o0, o1, aE, o2, o3, A7, hu, ey, hv int32
	var A8, A9, o4, o5, L, aF, o6, o7, o8, o9, pa, Ba, Bb, Bc, Bd, pb int32
	var pc, pd, pe, pf, pg, Be, hw, ph, pi, aR, Bf, Bg, Bh, Bi, pj, pk int32
	var pl, Bj, ez, pm, Bk, Bl, Bm, Bn, pn, Bo, po, Bp, Bq, aj, hx, Br int32
	var hy, pp, pq, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, BA, BB, BC, dm, BD int32
	var hz, b2, pr, hA, BE, ps, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO int32
	var BP, eA, at, BQ, eB, pt, BR, BS, BT, BU, pu, BV, pv, BW, BX, ak int32
	var hB, BY, hC, pw, px, BZ, B0, B1, B2, B3, B4, B5, B6, B7, B8, B9 int32
	var dn, Ca, eC, hD, py, hE, Cb, pz, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj int32
	var Ck, Cl, Cm, do, eD, Cn, Co, pA, pB, Cp, Cq, Cr, Cs, eE, eF, eG int32
	var eH, pC, pD, a4, pE, pF, pG, pH, hF, pI, pJ, hG, pK, pL, pM, eI int32
	var pN, Ct, Cu, pO, eJ, pP, Cv, Cw, pQ, pR, cD, hH, pS, pT, pU, pV int32
	var pW, eK, eL, eM, eN, eO, pX, pY, pZ, eP, Cx, p0, p1, Cy, Cz, CA int32
	var hI, hJ, hK, hL, hM, p2, CB, CC, CD, CE, p3, p4, CF, CG, CH, CI int32
	var CJ, eQ, p5, CK, CL, CM, CN, p6, CO, p7, CP, CQ, al, bv, a5, hN int32
	var CR, p8, CS, CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, dp, b3, p9 int32
	var qa, C3, dq, hO, C4, C5, C6, hP, eR, C7, eS, qb, C8, C9, Da, qc int32
	var Db, qd, Dc, qe, Dd, De, am, hQ, Df, qf, qg, Dg, Dh, Di, Dj, Dk int32
	var Dl, Dm, Dn, Do, Dp, Dq, eT, Dr, eU, hR, qh, aS, qi, qj, Ds, Dt int32
	var Du, hS, hT, hU, hV, qk, hW, ql, qm, hX, qn, qo, qp, qq, eV, Dv int32
	var qr, Dw, Dx, Dy, Dz, DA, qs, DB, DC, DD, DE, eW, qt, DF, DG, DH int32
	var qu, DI, qv, DJ, qw, DK, DL, an, bw, b4, hY, DM, qx, qy, DN, DO int32
	var DP, DQ, DR, DS, DT, DU, DV, DW, DX, eX, DY, eY, hZ, qz, au, DZ int32
	var eZ, D0, D1, D2, qA, aT, D3, e0, qB, D4, D5, D6, D7, qC, D8, qD int32
	var D9, Ea, ao, h0, Eb, qE, Ec, Ed, Ee, Ef, Eg, Eh, Ei, Ej, Ek, El int32
	var Em, dr, e1, qF, qG, qH, qI, En, Eo, Ep, h1, h2, h3, h4, qJ, qK int32
	var qL, qM, qN, qO, h5, qP, qQ, ds, qR, Eq, Er, qS, Es, Et, h6, Eu int32
	var Ev, Ew, e2, qT, Ex, Ey, Ez, qU, EA, qV, EB, qW, EC, ED, ap, bx int32
	var a6, h7, EE, h8, qX, qY, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO int32
	var EP, dt, EQ, b5, h9, qZ, ER, du, ia, ES, ET, EU, ib, b6, EV, e3 int32
	var q0, EW, EX, EY, q1, EZ, q2, E0, q3, E1, E2, aq, ic, E3, q4, q5 int32
	var E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, e4, Ff, e5, id, q6 int32
	var aU, q7, q8, Fg, Fh, Fi, ie, ig, ih, ii, q9, ij, ra, rb, rc, rd int32
	var re, rf, e6, rg, Fj, rh, Fk, Fl, ri, rj, ik, e7, Fm, rk, Fn, Fo int32
	var rl, rm, rn, ro, rp, Fp, il, rq, Fq, Fr, Fs, e8, by, e9, Ft, Fu int32
	var Fv, rr, av, Fw, rs, Fx, rt, Fy, Fz, bz, ru, fa, rv, FA, rw, rx int32
	var b7, FB, FC, ry, rz, rA, rB, bA, rC, rD, FD, dv, FE, FF, FG, FH int32
	var FI, cE, rE, rF, im, cF, dw, rG, rH, rI, rJ, rK, rL, rM, rN, rO int32
	var FJ, dx, rP, FK, FL, FM, in, b8, rQ, rR, rS, FN, FO, rT, FP, FQ int32
	var io, rU, rV, rW, rX, ip, rY, rZ, r0, r1, dy, b9, ca, a7, a8, a9 int32
	var FR, r2, FS, FT, iq, aK, aL, r3, X, Y, Z, aa, r4, r5, r6, r7 int32
	var r8, bB, cb, cc, ba, ir, r9, sa, sb, aV, aW, aX, aY, bb, bc, bd int32
	var be, bf, dz, dA, dB, dC, dD, dE, sc, sd, se, sf, is, cG, cH, cI int32
	var cJ, aw, k, n, o, l, p, q, r, s, t, u, v, w, x, y int32
	var z, A, fb, sg, sh, fc, si, sj, fd, sk, sl, fe, sm, sn, so, sp int32
	var sq, sr, ss, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int32
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var st, su, fI, cd, fJ, cK, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS int32
	var sT, FU, FV, sU, sV, fK int64
	var FW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sY, s3, tp, tw, tL, ua, u0, u7, va, vl, vp, vW, wB, xd, yU, zK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = Al, AW, A3, A6, Bm, BT, CA, CM, Da, DH, D6, Ez, EY, FB
	dF = 0
	sW = m.G0
	b = sW - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dF
	it = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[167])))
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[168])))
	if iu < 1 {
		goto aB
	}
	sX = *(*int32)(unsafe.Add(a, uint32(dG)+16))
	if sX != 16 {
		goto aB
	}
	iv = m.G1
	iw = iu + -1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[168]))) = iw
	cL = *(*int32)(unsafe.Add(a, uint32(iv+978756+iw<<2)+1872))
	sT = 0
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = sT
	*(*int64)(unsafe.Add(a, uint32(cL))) = sT
	sY = m.Env.PyObject_Init(m, cL, dG)
	a = m.M
	m.Env.PyObject_GC_Track(m, cL)
	a = m.M
	c = cL
do:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fL
	iD = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < iD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = iD + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	iE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < iE {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = iE + 1
dq:
	s0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(s0)+20))
	if iF != 0 {
		goto dr
	}
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = iG + 11432
	s1 = m.G15
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_Format(m, s2, iG+77819, b)
	a = m.M
	cH = c
	cI = 0
	cJ = 149
o:
	aw = 0
	k = aw
	n = aw
	o = cH
	l = cI
	p = cJ
	q = aw
	r = aw
	s = aw
	t = aw
	u = aw
	v = aw
	w = aw
	x = aw
	y = aw
	z = aw
	A = aw
a:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if fb == 0 {
		goto w
	}
	sg = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < sg {
		goto w
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = sh
	if sh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
w:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if fc == 0 {
		goto x
	}
	si = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < si {
		goto x
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = sj
	if sj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
x:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if fd == 0 {
		goto y
	}
	sk = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < sk {
		goto y
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = sl
	if sl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
y:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if fe == 0 {
		goto z
	}
	sm = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < sm {
		goto z
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = sn
	if sn != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	so = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < so {
		goto A
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = sp
	if sp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	sq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < sq {
		goto B
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = sr
	if sr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	ss = m.G1
	Fn8873(m, ss+20197, p, ss+775)
	a = m.M
	ff = n
	fg = 0
	fh = o
	fi = q
	fj = r
	fk = s
	fl = t
	fm = u
	fn = v
	fo = w
	fp = x
	fq = y
	fr = z
	fs = A
aC:
	if fi == 0 {
		fI = b
		cd = ff
		fJ = fg
		cK = fh
		ce = fj
		cf = fk
		cg = fl
		ch = fm
		ci = fn
		cj = fo
		ck = fp
		cl = fq
		cm = fr
		cn = fs
		goto C
	}
	ft = b
	fu = ff
	fv = fg
	fw = fh
	fx = fi
	fy = fj
	fz = fk
	fA = fl
	fB = fm
	fC = fn
	fD = fo
	fE = fp
	fF = fq
	fG = fr
	fH = fs
ds:
	st = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < st {
		fI = ft
		cd = fu
		fJ = fv
		cK = fw
		ce = fy
		cf = fz
		cg = fA
		ch = fB
		ci = fC
		cj = fD
		ck = fE
		cl = fF
		cm = fG
		cn = fH
		goto C
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = su
	if su != 0 {
		fI = ft
		cd = fu
		fJ = fv
		cK = fw
		ce = fy
		cf = fz
		cg = fA
		ch = fB
		ci = fC
		cj = fD
		ck = fE
		cl = fF
		cm = fG
		cn = fH
		goto C
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
	fI = ft
	cd = fu
	fJ = fv
	cK = fw
	ce = fy
	cf = fz
	cg = fA
	ch = fB
	ci = fC
	cj = fD
	ck = fE
	cl = fF
	cm = fG
	cn = fH
C:
	if ce == 0 {
		goto D
	}
	sv = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < sv {
		goto D
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = sw
	if sw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	sx = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < sx {
		goto E
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = sy
	if sy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if cm == 0 {
		goto F
	}
	sz = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < sz {
		goto F
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = sA
	if sA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
F:
	if cl == 0 {
		goto G
	}
	sB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < sB {
		goto G
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = sC
	if sC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
G:
	if ck == 0 {
		goto H
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < sD {
		goto H
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = sE
	if sE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
H:
	if cj == 0 {
		goto I
	}
	sF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < sF {
		goto I
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = sG
	if sG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
I:
	if ci == 0 {
		goto J
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < sH {
		goto J
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = sI
	if sI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	if cd == 0 {
		goto K
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < sJ {
		goto K
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = sK
	if sK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
K:
	if ch == 0 {
		goto L
	}
	sL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < sL {
		goto L
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = sM
	if sM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
L:
	if cg == 0 {
		goto M
	}
	sN = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < sN {
		goto M
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sO
	if sO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
M:
	if cf == 0 {
		goto N
	}
	sP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < sP {
		goto N
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = sQ
	if sQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
N:
	sR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < sR {
		goto aD
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = sS
	if sS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aD:
	m.G0 = fI + 528
	return fJ
aB:
	sZ = *(*int32)(unsafe.Add(a, uint32(dG)+152))
	ix = m.T0[sZ].(func(*base.Module, int32, int32) int32)(m, dG, 0)
	a = m.M
	if ix != 0 {
		c = ix
		goto do
	}
	iy = 0
	iz = 148
	iA = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < iB {
		cH = iA
		cI = iy
		cJ = iz
		goto o
	}
	iC = m.G5
	*(*int32)(unsafe.Add(a, uint32(iC))) = iB + 1
	cH = iC
	cI = iy
	cJ = iz
	goto o
dr:
	s4 = m.G5
	if iF == s4 {
		goto dt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	s5 = m.G36
	s6 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[169])))
	if iH != s5 {
		goto du
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if fM&1 == 0 {
		goto dv
	}
	iI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iI {
		fQ = co
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iI + 1
	fQ = co
aE:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fQ
	iP = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < iP {
		goto aF
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = iQ
	if iQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
aF:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dH
	tm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iR = *(*int32)(unsafe.Add(a, uint32(tm)+20))
	if iR != 0 {
		goto dw
	}
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS + 11432
	tn = m.G15
	to = *(*int32)(unsafe.Add(a, uint32(tn)))
	tp = m.Env.PyErr_Format(m, to, iS+77819, b+416)
	a = m.M
	cH = c
	cI = dH
	cJ = 151
	goto o
O:
	i2 = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[170])))
	fT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[171])))
	tB = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, tA, fT, tB)
	a = m.M
	if cN == 0 {
		goto dx
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = i3 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cN
	cO = cN
dz:
	i6 = m.Env.PyObject_IsInstance(m, l1, cO)
	a = m.M
	if i6 == -1 {
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < i7 {
		goto aH
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = i8
	if i8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aH:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i9
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i6 == i9 {
		goto dA
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ja {
		i = bD
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ja + 1
	tF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = tF
dB:
	jb = 0
	f = m.Env.PyList_New(m, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f
	if f != 0 {
		goto dC
	}
	aM = 0
	k = aM
	n = aM
	o = c
	l = jb
	p = 158
	q = h
	r = j
	s = aM
	t = aM
	u = aM
	v = aM
	w = aM
	x = aM
	y = aM
	z = aM
	A = i
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bC
	if bC != 0 {
		fQ = bC
		goto aE
	}
	cH = c
	cI = 0
	cJ = 150
	goto o
dD:
	iN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if iJ != 0 {
		goto dE
	}
	iO = iN
dF:
	tl = m.Env.PyLong_FromLong(m, iO+1)
	a = m.M
	bC = tl
	goto p
dt:
	tf = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[172])))
	iL = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < iL {
		fO = fN
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = iL + 1
	tg = m.G1
	th = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[172])))
	fO = th
dG:
	ti = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[173])))
	iM = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iM {
		h = fO
		j = fP
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iM + 1
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[173])))
	h = fO
	j = tk
	goto O
du:
	tc = m.G35
	if iH != tc {
		goto dH
	}
	FW = *(*float64)(unsafe.Add(a, uint32(bg)+8))
	td = m.Env.PyFloat_FromDouble(m, base.F64_add(FW, float64(1)))
	a = m.M
	bC = td
	goto p
dv:
	iJ = fM & 2
	iK = int32(uint32(fM) >> 3)
	if iK == 1 {
		goto dD
	}
	if iK != 2 {
		goto dI
	}
	FU = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+16)))
	FV = int64(*(*uint32)(unsafe.Add(a, uint32(bg)+12)))
	sU = FU<<30 | FV
	if iJ != 0 {
		goto dJ
	}
	sV = sU
dK:
	s7 = m.Env.PyLong_FromLongLong(m, sV+1)
	a = m.M
	bC = s7
	goto p
dI:
	s8 = m.G36
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+48))
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.T0[ta].(func(*base.Module, int32, int32) int32)(m, bg, co)
	a = m.M
	bC = tb
	goto p
dJ:
	sV = 0 - sU
	goto dK
dH:
	te = m.Env.PyNumber_InPlaceAdd(m, bg, co)
	a = m.M
	bC = te
	goto p
dE:
	iO = 0 - iN
	goto dF
dw:
	tq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cp = Fn9025(m, iR, tq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cp
	iT = 151
	if cp == 0 {
		cH = c
		cI = dH
		cJ = iT
		goto o
	}
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[174])))
	cM = m.Env.PyNumber_Add(m, ts, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cM
	if cM == 0 {
		ar = 0
		k = ar
		n = ar
		o = c
		l = dH
		p = iT
		q = ar
		r = ar
		s = ar
		t = ar
		u = ar
		v = ar
		w = ar
		x = ar
		y = ar
		z = ar
		A = ar
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iU {
		goto aI
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iV
	if iV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aI:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dI
	tt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(tt)+20))
	if iW != 0 {
		goto dL
	}
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iX + 11432
	tu = m.G15
	tv = *(*int32)(unsafe.Add(a, uint32(tu)))
	tw = m.Env.PyErr_Format(m, tv, iX+77819, b+432)
	a = m.M
	iZ = 152
dM:
	ax = 0
	k = ax
	n = ax
	o = c
	l = dI
	p = iZ
	q = cM
	r = ax
	s = ax
	t = ax
	u = ax
	v = ax
	w = ax
	x = ax
	y = ax
	z = ax
	A = ax
	goto a
dN:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[175])))
	fS = m.Env.PyNumber_Add(m, tz, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fS
	if fS != 0 {
		goto dO
	}
	ay = 0
	k = ay
	n = ay
	o = c
	l = dI
	p = iY
	q = cM
	r = ay
	s = ay
	t = ay
	u = ay
	v = ay
	w = ay
	x = ay
	y = ay
	z = ay
	A = ay
	goto a
dL:
	tx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cq = Fn9025(m, iW, tx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cq
	iY = 152
	if cq != 0 {
		goto dN
	}
	iZ = iY
	goto dM
dO:
	i0 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i0 {
		goto aJ
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i1
	if i1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	h = cM
	j = fS
	goto O
P:
	cG = 0
	k = ji
	n = cG
	o = c
	l = cG
	p = jj
	q = h
	r = j
	s = cG
	t = cG
	u = cG
	v = cG
	w = fV
	x = is
	y = cP
	z = f
	A = i
	goto a
aK:
	sf = 0
	k = sf
	n = sc
	o = c
	l = sd
	p = se
	q = h
	r = j
	s = sf
	t = K
	u = g
	v = D
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
q:
	k = dz
	n = U
	o = c
	l = dA
	p = dB
	q = h
	r = j
	s = dC
	t = K
	u = dD
	v = D
	w = e
	x = B
	y = dE
	z = f
	A = i
	goto a
f:
	dz = bb
	dA = bc
	dB = bd
	dC = 0
	dD = be
	dE = bf
	goto q
aL:
	bb = g4
	bc = 0
	bd = 172
	be = g
	bf = d
	goto f
d:
	bb = 0
	bc = aV
	bd = aW
	be = aX
	bf = aY
	goto f
aM:
	dz = r9
	dA = sa
	dB = sb
	dC = 0
	dD = bT
	dE = d
	goto q
Q:
	r9 = 0
	sa = g7
	sb = ir
	goto aM
i:
	ba = 0
	ff = ba
	fg = cb
	fh = c
	fi = h
	fj = j
	fk = cc
	fl = ba
	fm = ba
	fn = ba
	fo = ba
	fp = ba
	fq = ba
	fr = ba
	fs = ba
	goto aC
aN:
	bB = 0
	k = r4
	n = bB
	o = c
	l = r5
	p = r6
	q = h
	r = j
	s = r7
	t = r8
	u = bB
	v = bB
	w = bB
	x = bB
	y = bB
	z = bB
	A = bB
	goto a
b:
	r4 = X
	r5 = Y
	r6 = Z
	r7 = aa
	r8 = 0
	goto aN
c:
	r3 = 0
	X = r3
	Y = r3
	Z = aK
	aa = aL
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = ip
	FR = m.G30
	r2 = *(*int32)(unsafe.Add(a, uint32(FR)))
	if 1073741823 < r2 {
		goto dQ
	}
	FS = m.G30
	*(*int32)(unsafe.Add(a, uint32(FS))) = r2 + 1
dQ:
	FT = m.G30
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = FT
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iq
	cb = dy
	cc = iq
	goto i
g:
	X = a7
	Y = a8
	Z = a9
	aa = 0
	goto b
j:
	a7 = 0
	a8 = b9
	a9 = ca
	goto g
dA:
	p2 = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	if p2&33554432 == 0 {
		goto dR
	}
	CB = m.G31
	if l1 == CB {
		goto aO
	}
	CC = m.G30
	if l1 == CC {
		goto aO
	}
	CD = m.G5
	if l1 != CD {
		goto dS
	}
aO:
	CE = m.G31
	ro = base.B2i32(l1 == CE)
dT:
	if ro != 0 {
		goto dU
	}
	rp = 0
	Fp = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[176])))
	rq = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < rq {
		cb = il
		cc = rp
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = rq + 1
	Fq = m.G1
	Fr = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[176])))
	cb = Fr
	cc = rp
	goto i
dC:
	jc = 0
	cP = m.Env.PyList_New(m, jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cP
	if cP != 0 {
		goto dV
	}
	aZ = 0
	k = aZ
	n = aZ
	o = c
	l = jc
	p = 159
	q = h
	r = j
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = aZ
	x = aZ
	y = aZ
	z = f
	A = i
	goto a
aG:
	b9 = 0
	ca = 156
	goto j
dx:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto aP
	}
	tC = m.G11
	tD = *(*int32)(unsafe.Add(a, uint32(tC)))
	tE = m.Env.PyErr_GivenExceptionMatches(m, i4, tD)
	a = m.M
	if tE != 0 {
		goto dW
	}
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i5
	b9 = i5
	ca = 156
	goto j
aP:
	fU = Fn8880(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fU
	if fU == 0 {
		goto aG
	}
	cO = fU
	goto dz
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	tG = m.G31
	jd = *(*int32)(unsafe.Add(a, uint32(tG)))
	if 1073741823 < jd {
		goto dX
	}
	tH = m.G31
	*(*int32)(unsafe.Add(a, uint32(tH))) = jd + 1
dX:
	tI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(tI)+12))
	if dJ == 0 {
		je = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = je + 29555
		tJ = m.G15
		tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
		tL = m.Env.PyErr_Format(m, tK, je+77819, b+112)
		a = m.M
		tM = m.G31
		bh = 0
		k = bh
		n = bh
		o = c
		l = bh
		p = 161
		q = h
		r = j
		s = bh
		t = bh
		u = bh
		v = bh
		w = bh
		x = tM
		y = cP
		z = f
		A = i
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jf {
		fV = dJ
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jf + 1
	tN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+12))
	fV = tO
dY:
	tP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[177])))
	tQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(tQ)+72))
	if jh == 0 {
		goto dZ
	}
	tR = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	aG = tR
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aG
	tT = m.G31
	ji = 0
	jj = 162
	if aG == ji {
		is = tT
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	tU = m.G20
	if jk == tU {
		goto d1
	}
	tV = m.G21
	if jk != tV {
		goto d2
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aG
	jl = 0
	jm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jm {
		dM = jl
		cQ = jl
		goto R
	}
	jn = jm + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jn
	jo = 0
	fX = jn
	dK = jo
	dL = jo
d3:
	if 1073741823 < fX {
		dM = dK
		cQ = dL
		goto R
	}
	jq = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jq
	if jq != 0 {
		dM = dK
		cQ = dL
		goto R
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dM = dK
	cQ = dL
R:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cR
	t0 = m.G31
	E = cR
	K = cR
	g = cR
	F = cR
	B = t0
	d = cP
	e = fV
	S = dM
e:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cQ != 0 {
		goto d4
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	t2 = m.G20
	jr = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if t1 != t2 {
		goto d5
	}
	if jr <= S {
		goto s
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(t3+S<<2)))
	js = *(*int32)(unsafe.Add(a, uint32(fY)))
	if js < 1073741824 {
		f0 = fY
		ju = js
		goto aQ
	}
	dN = fY
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dN
	D = dN
	aJ = S + 1
d6:
	if F == 0 {
		goto S
	}
	mH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mH {
		goto S
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = mI
	if mI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	c8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(c8)+92))
	gW = ym
d7:
	bP = *(*int32)(unsafe.Add(a, uint32(gW)))
	if bP == 0 {
		goto d8
	}
	yn = m.G5
	if bP != yn {
		goto d9
	}
d8:
	mJ = *(*int32)(unsafe.Add(a, uint32(gW)+4))
	if mJ != 0 {
		gW = mJ
		goto d7
	}
	gX = 0
	bQ = gX
	bR = gX
	bS = gX
ea:
	yp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(yp)+87)))
	if yq&16 == 0 {
		goto aS
	}
	yr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(yr)+72))
	if mM == 0 {
		goto aS
	}
	ys = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, l1, D)
	a = m.M
	U = ys
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = U
	if U != 0 {
		goto ec
	}
	gZ = 0
	Fn8847(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gZ
	yu = m.G4
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = Fn9026(m, c8, yv)
	a = m.M
	if yw == gZ {
		goto ed
	}
	mN = m.G1
	Fn8873(m, mN+20197, 164, mN+775)
	a = m.M
	Fn9027(m, c8, b+516, b+508, b+504)
	a = m.M
	yx = m.G31
	mO = *(*int32)(unsafe.Add(a, uint32(yx)))
	if 1073741823 < mO {
		goto ee
	}
	yy = m.G31
	*(*int32)(unsafe.Add(a, uint32(yy))) = mO + 1
ee:
	mP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mP {
		goto aT
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mQ
	if mQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	mR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < mR {
		goto aU
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = mS
	if mS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	mT = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < mT {
		goto aV
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = mU
	if mU != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
aV:
	mV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = mV
	yz = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn8847(m, yz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mV
	Fn9028(m, c8, bQ, bR, bS)
	a = m.M
	yA = m.G31
	F = D
	e = yA
	S = aJ
	goto e
dZ:
	tS = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	aG = tS
	goto d0
d2:
	fW = m.Env.PyObject_GetIter(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fW
	tW = m.G31
	if fW == 0 {
		is = tW
		goto P
	}
	tX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(tX)+112))
	tY = m.G31
	if jp == 0 {
		is = tY
		goto P
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	fX = tZ
	dK = -1
	dL = jp
	goto d3
h:
	mG = 0
	k = mG
	n = bp
	o = c
	l = bq
	p = br
	q = h
	r = j
	s = mG
	t = bs
	u = g
	v = bt
	w = e
	x = bu
	y = d
	z = f
	A = i
	goto a
m:
	bp = cv
	bq = 0
	br = cw
	bs = cx
	bt = cy
	bu = cz
	goto h
s:
	jw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jw {
		goto aW
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jx
	if jx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aW:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jy
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(t7)+16))
	if cr != 0 {
		goto ef
	}
	jz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jz + 27251
	t8 = m.G15
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.Env.PyErr_Format(m, t9, jz+77819, b+272)
	a = m.M
	bp = E
	bq = jy
	br = 195
	bs = K
	bt = F
	bu = B
	goto h
d4:
	f1 = m.T0[cQ].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f1
	if f1 != 0 {
		D = f1
		aJ = S
		goto d6
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto s
	}
	t4 = m.G22
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	t6 = Fn8895(m, jv, t5)
	a = m.M
	if t6 == 0 {
		cv = E
		cw = jj
		cx = K
		cy = F
		cz = B
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aQ:
	*(*int32)(unsafe.Add(a, uint32(f0))) = ju + 1
	dN = f0
	goto aR
d5:
	if jr <= S {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bi+S<<2+16)))
	jt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < jt {
		dN = fZ
		goto aR
	}
	f0 = fZ
	ju = jt
	goto aQ
ef:
	ub = m.G31
	if cr == ub {
		goto aX
	}
	uc = m.G30
	if cr == uc {
		goto aX
	}
	ud = m.G5
	if cr != ud {
		goto eg
	}
aX:
	ue = m.G31
	jC = base.B2i32(cr == ue)
eh:
	if jC == 0 {
		G = E
		H = K
		I = F
		C = B
		goto T
	}
	uf = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[178])))
	ug = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(ug)+72))
	if jE == 0 {
		goto ei
	}
	uh = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, l1, jD)
	a = m.M
	aH = uh
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = aH
	jF = 195
	if aH == 0 {
		cv = E
		cw = jF
		cx = K
		cy = F
		cz = B
		goto m
	}
	uj = m.G31
	if aH == uj {
		goto aY
	}
	uk = m.G30
	if aH == uk {
		goto aY
	}
	ul = m.G5
	if aH != ul {
		goto ek
	}
aY:
	um = m.G31
	jH = base.B2i32(aH == um)
el:
	jI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jI {
		goto aZ
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jJ
	if jJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aZ:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jK
	if jH == jK {
		G = E
		H = K
		I = F
		C = B
		goto T
	}
	un = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[178])))
	uo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(uo)+72))
	if jM == 0 {
		goto em
	}
	up = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, l1, jL)
	a = m.M
	az = up
en:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = az
	f2 = 0
	f3 = 196
	if az == f2 {
		goto a0
	}
	jN = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ur = m.G20
	if jN == ur {
		goto eo
	}
	us = m.G21
	if jN != us {
		goto ep
	}
eo:
	jO = *(*int32)(unsafe.Add(a, uint32(az)))
	if jO <= 1073741823 {
		goto eq
	}
	dS = 0
	O = az
	cS = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	jT = E
	jU = dS
	a0 = K
	jV = F
	Q = B
er:
	bj = jT
	bk = jU
	bl = jV
a1:
	if cS != 0 {
		goto es
	}
	uv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	uw = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uv != uw {
		goto et
	}
	if jW <= bk {
		goto t
	}
	ux = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(ux+bk<<2)))
	jX = *(*int32)(unsafe.Add(a, uint32(f5)))
	if jX < 1073741824 {
		jZ = jX
		f7 = f5
		goto a2
	}
	dT = f5
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dT
	dU = bk + 1
	J = dT
eu:
	if bl == 0 {
		goto V
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j4 {
		goto V
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j5
	if j5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	uB = *(*int32)(unsafe.Add(a, uint32(cT)+92))
	f9 = uB
ev:
	bE = *(*int32)(unsafe.Add(a, uint32(f9)))
	if bE == 0 {
		goto ew
	}
	uC = m.G5
	if bE != uC {
		goto ex
	}
ew:
	j6 = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	if j6 != 0 {
		f9 = j6
		goto ev
	}
	ga = 0
	bF = ga
	bG = ga
	bH = ga
ey:
	uE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(uE)+87)))
	if uF&16 == 0 {
		goto a4
	}
	uG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(uG)+72))
	if j9 == 0 {
		goto a4
	}
	uH = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	a1 = uH
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = a1
	if a1 != 0 {
		goto eA
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn8847(m, uJ)
	a = m.M
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cs
	uK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	Fn8847(m, uK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cs
	uL = *(*int32)(unsafe.Add(a, uint32(b)+516))
	Fn8847(m, uL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cs
	Fn8847(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cs
	uM = m.G4
	uN = *(*int32)(unsafe.Add(a, uint32(uM)))
	uO = Fn9026(m, cT, uN)
	a = m.M
	if uO == cs {
		goto eB
	}
	ka = m.G1
	Fn8873(m, ka+20197, 198, ka+775)
	a = m.M
	Fn9027(m, cT, b+512, b+504, b+508)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+512))
	kb = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < kb {
		goto a5
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = kc
	if kc != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(b)+504))
	kd = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kd {
		goto a6
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = ke
	if ke != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
a6:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kf
	uP = *(*int32)(unsafe.Add(a, uint32(b)+508))
	Fn8847(m, uP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kf
	Fn9028(m, cT, bF, bG, bH)
	a = m.M
	bk = dU
	bl = J
	goto a1
eg:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, cr)
	a = m.M
	if jA <= jB {
		jC = jB
		goto eh
	}
	bp = E
	bq = jA
	br = 195
	bs = K
	bt = F
	bu = B
	goto h
a0:
	mF = 0
	k = f2
	n = E
	o = c
	l = mF
	p = f3
	q = h
	r = j
	s = mF
	t = K
	u = g
	v = F
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
a7:
	k = mC
	n = mD
	o = c
	l = O
	p = mE
	q = h
	r = j
	s = 0
	t = a0
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
W:
	k = gT
	n = a1
	o = c
	l = O
	p = gU
	q = h
	r = j
	s = gV
	t = a0
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
X:
	gT = 0
	gU = 203
	gV = ct
	goto W
r:
	gT = c7
	gU = 203
	gV = 0
	goto W
k:
	k = 0
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
T:
	wy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(wy)+28))
	if d8 != 0 {
		goto eC
	}
	lB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lB + 20515
	wz = m.G15
	wA = *(*int32)(unsafe.Add(a, uint32(wz)))
	wB = m.Env.PyErr_Format(m, wA, lB+77819, b+288)
	a = m.M
	bp = G
	bq = 0
	br = 206
	bs = H
	bt = I
	bu = C
	goto h
ei:
	ui = m.Env.PyObject_GetAttr(m, l1, jD)
	a = m.M
	aH = ui
	goto ej
ek:
	jG = m.Env.PyObject_IsTrue(m, aH)
	a = m.M
	if 0 <= jG {
		jH = jG
		goto el
	}
	bp = E
	bq = 0
	br = jF
	bs = K
	bt = F
	bu = B
	goto h
em:
	uq = m.Env.PyObject_GetAttr(m, l1, jL)
	a = m.M
	az = uq
	goto en
a8:
	if 1073741823 < f4 {
		dS = dP
		O = dQ
		cS = dR
		goto U
	}
	jS = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jS
	if jS != 0 {
		dS = dP
		O = dQ
		cS = dR
		goto U
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	dS = dP
	O = dQ
	cS = dR
	goto U
ep:
	dO = m.Env.PyObject_GetIter(m, az)
	a = m.M
	if dO == 0 {
		goto a0
	}
	ut = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(ut)+112))
	if jR != 0 {
		goto eD
	}
	k = f2
	n = E
	o = c
	l = dO
	p = f3
	q = h
	r = j
	s = 0
	t = K
	u = g
	v = F
	w = e
	x = B
	y = d
	z = f
	A = i
	goto a
eq:
	jP = jO + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = jP
	jQ = 0
	f4 = jP
	dP = jQ
	dQ = az
	dR = jQ
	goto a8
eD:
	uu = *(*int32)(unsafe.Add(a, uint32(az)))
	f4 = uu
	dP = -1
	dQ = dO
	dR = jR
	goto a8
a9:
	if k1 != 0 {
		goto eE
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k2 < 1073741824 {
		k4 = k2
		gm = Q
		goto ba
	}
	bm = Q
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bm
	k5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < k5 {
		goto bc
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = k6
	if k6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	vm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(vm)+28))
	if dZ != 0 {
		goto eF
	}
	k7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = k7 + 20515
	vn = m.G15
	vo = *(*int32)(unsafe.Add(a, uint32(vn)))
	vp = m.Env.PyErr_Format(m, vo, k7+77819, b+336)
	a = m.M
	goto k
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kN
	kZ = m.G1
	if cu != 0 {
		goto eH
	}
	k0 = 30796
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kZ + k0
	vj = m.G25
	vk = *(*int32)(unsafe.Add(a, uint32(vj)))
	vl = m.Env.PyErr_Format(m, vk, kZ+60307, b+400)
	a = m.M
	c7 = gl
	goto r
eB:
	Fn9028(m, cT, bF, bG, bH)
	a = m.M
	mC = 0
	mD = bj
	mE = 198
	goto a7
eJ:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = bI
	kt = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kt {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = kt + 1
eK:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(uX)+8))
	if ku != 0 {
		goto eL
	}
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = kv + 20235
	uY = m.G15
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	u0 = m.Env.PyErr_Format(m, uZ, kv+77819, b+320)
	a = m.M
	c7 = 0
	goto r
t:
	j2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < j2 {
		goto bd
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = j3
	if j3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	G = bj
	H = a0
	I = bl
	C = Q
	goto T
es:
	f8 = m.T0[cS].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f8
	if f8 != 0 {
		dU = bk
		J = f8
		goto eu
	}
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto t
	}
	uy = m.G22
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	uA = Fn8895(m, j0, uz)
	a = m.M
	if uA != 0 {
		goto eM
	}
	j1 = 0
	k = j1
	n = bj
	o = c
	l = O
	p = f3
	q = h
	r = j
	s = j1
	t = a0
	u = g
	v = bl
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
a2:
	*(*int32)(unsafe.Add(a, uint32(f7))) = jZ + 1
	dT = f7
	goto a3
et:
	if jW <= bk {
		goto t
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(O+16+bk<<2)))
	jY = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < jY {
		dT = f6
		goto a3
	}
	jZ = jY
	f7 = f6
	goto a2
eM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ex:
	j7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < j7 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = j7 + 1
eN:
	gb = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < j8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = j8 + 1
eO:
	uD = m.Env.PyException_GetTraceback(m, bE)
	a = m.M
	bF = gb
	bG = bE
	bH = uD
	goto ey
a4:
	uI = m.Env.PyObject_GetAttr(m, l1, J)
	a = m.M
	a1 = uI
	goto ez
eA:
	if bj == 0 {
		goto Y
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kg {
		goto Y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kh
	if kh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Y:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ki
	if bF == ki {
		goto Z
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kj {
		goto Z
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kk
	if kk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
Z:
	if bG == 0 {
		goto aa
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kl {
		goto aa
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = km
	if km != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aa:
	if bH == 0 {
		goto ab
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kn {
		goto ab
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ko
	if ko != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	uQ = m.G5
	if a1 != uQ {
		goto eP
	}
	uR = m.Env.PyObject_GetOptionalAttr(m, i, J, b+436)
	a = m.M
	if uR != 0 {
		goto eQ
	}
	uS = m.G61
	ge = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < ge {
		kq = ge
		goto eR
	}
	uT = m.G61
	kp = ge + 1
	*(*int32)(unsafe.Add(a, uint32(uT))) = kp
	kq = kp
eR:
	uU = m.G61
	dW = uU
	gf = kq
eS:
	if 1073741823 < gf {
		goto be
	}
	kr = gf + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ks = m.G5
	if dW == ks {
		bj = ks
		bk = dU
		bl = J
		goto a1
	}
eP:
	goto eJ
eQ:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dV
	uV = m.G5
	if dV == 0 {
		mC = 0
		mD = uV
		mE = 201
		goto a7
	}
	uW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = dV
	gf = uW
	goto eS
eL:
	T = Fn9024(m, ku, a1, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = T
	ct = 0
	if T == ct {
		goto X
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kw {
		goto bf
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kx
	if kx != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ky = *(*int32)(unsafe.Add(a, uint32(T)+4))
	u1 = m.G21
	if ky == u1 {
		goto eT
	}
	u2 = m.G20
	if ky != u2 {
		goto eU
	}
	kz = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kz != 2 {
		cU = kz
		goto bg
	}
	kA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(kA)))
	kB = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < kB {
		kC = kA
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = kB + 1
	u3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kC = u3
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < kD {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = kD + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dY
	gh = dX
	gi = dY
bh:
	kJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kJ {
		goto bi
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kK
	if kK != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	R = gh
	aB = gi
ac:
	kS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kS {
		goto bj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kT
	if kT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bj:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kU
	if a0 == kU {
		goto ad
	}
	kV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kV {
		goto ad
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kW
	if kW != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	vf = m.G31
	if Q == vf {
		goto bk
	}
	vg = m.G30
	if Q == vg {
		goto bk
	}
	vh = m.G5
	if Q != vh {
		goto eX
	}
bk:
	vi = m.G31
	k1 = base.B2i32(Q == vi)
	goto a9
eU:
	aA = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if aA == 0 {
		goto X
	}
	kL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kL {
		goto bl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kM
	if kM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bl:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gj
	vb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(vb)+112))
	cu = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cu
	if cu == gj {
		kN = gj
		goto eY
	}
	cX = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cX
	if cX != 0 {
		goto eZ
	}
	kN = 1
eY:
	kO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kO {
		goto bm
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kP
	if kP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bm:
	gl = 0
	vc = Fn8997(m)
	a = m.M
	if vc == gl {
		goto eG
	}
	c7 = gl
	goto r
e0:
	cV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cV
	kH = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kH {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kH + 1
e1:
	cW = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cW
	kI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kI {
		gh = cV
		gi = cW
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kI + 1
	gh = cV
	gi = cW
	goto bh
bg:
	if cU < 3 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 2
	u4 = m.G1
	u5 = m.G25
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = m.Env.PyErr_Format(m, u6, u4+124907, b+368)
	a = m.M
	goto X
eT:
	kE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kE == 2 {
		goto e0
	}
	cU = kE
	goto bg
e2:
	gg = 0
	if cU < gg {
		c7 = gg
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cU
	kF = m.G1
	if cU != 0 {
		goto e3
	}
	kG = 30796
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = kF + kG
	u8 = m.G25
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = m.Env.PyErr_Format(m, u9, kF+60307, b+384)
	a = m.M
	c7 = gg
	goto r
e3:
	kG = 125401
	goto e4
eZ:
	vd = m.T0[gk].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	ve = Fn8996(m, vd)
	a = m.M
	if !(0 <= ve) {
		gT = aA
		gU = 203
		gV = 0
		goto W
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kQ {
		R = cu
		aB = cX
		goto ac
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kR
	if kR != 0 {
		R = cu
		aB = cX
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	R = cu
	aB = cX
	goto ac
eX:
	kX = 0
	kY = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if kX <= kY {
		k1 = kY
		goto a9
	}
	k = kX
	n = R
	o = c
	l = O
	p = 204
	q = h
	r = j
	s = 0
	t = aB
	u = g
	v = J
	w = e
	x = Q
	y = d
	z = f
	A = i
	goto a
eH:
	k0 = 125401
	goto eI
ba:
	*(*int32)(unsafe.Add(a, uint32(gm))) = k4 + 1
	bm = gm
	goto bb
eE:
	k3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < k3 {
		bm = aB
		goto bb
	}
	k4 = k3
	gm = aB
	goto ba
eF:
	vq = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[179])))
	vr = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(vr)+72))
	if k9 == 0 {
		goto e5
	}
	vs = m.T0[k9].(func(*base.Module, int32, int32) int32)(m, dZ, k8)
	a = m.M
	ab = vs
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ab
	if ab == 0 {
		goto k
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	vu = m.G17
	if gn != vu {
		goto e7
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gp {
		lb = gp
		goto e8
	}
	la = gp + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = la
	lb = la
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ab
	bJ = ab
	gq = lb
e9:
	if 1073741823 < gq {
		goto bn
	}
	lc = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lc
	if lc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	vH = m.G17
	if gr != vH {
		goto fa
	}
	ld = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ld {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ld + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = J
	bK = J
fc:
	vT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(vT)+28))
	if d0 != 0 {
		goto fd
	}
	le = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = le + 20515
	vU = m.G15
	vV = *(*int32)(unsafe.Add(a, uint32(vU)))
	vW = m.Env.PyErr_Format(m, vV, le+77819, b+352)
	a = m.M
	goto k
e5:
	vt = m.Env.PyObject_GetAttr(m, dZ, k8)
	a = m.M
	ab = vt
	goto e6
e7:
	vv = m.G36
	if gn != vv {
		goto fe
	}
	vw = m.G36
	vx = *(*int32)(unsafe.Add(a, uint32(vw)+44))
	vy = m.T0[vx].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	cY = vy
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cY
	if cY == 0 {
		goto k
	}
	vG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bJ = cY
	gq = vG
	goto e9
fe:
	vz = m.G35
	if gn == vz {
		vA = m.G35
		vB = *(*int32)(unsafe.Add(a, uint32(vA)+44))
		vC = m.T0[vB].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cY = vC
		goto bo
	}
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[180])))
	vF = m.Env.PyObject_Format(m, ab, vE)
	a = m.M
	cY = vF
	goto bo
fa:
	vI = m.G36
	if gr != vI {
		goto ff
	}
	vJ = m.G36
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+44))
	vL = m.T0[vK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	cZ = vL
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cZ
	if cZ == 0 {
		goto k
	}
	bK = cZ
	goto fc
ff:
	vM = m.G35
	if gr == vM {
		vN = m.G35
		vO = *(*int32)(unsafe.Add(a, uint32(vN)+44))
		vP = m.T0[vO].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		cZ = vP
		goto bp
	}
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[180])))
	vS = m.Env.PyObject_Format(m, J, vR)
	a = m.M
	cZ = vS
	goto bp
fd:
	vX = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[181])))
	vY = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if lg == 0 {
		goto fg
	}
	vZ = m.T0[lg].(func(*base.Module, int32, int32) int32)(m, d0, lf)
	a = m.M
	ac = vZ
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ac
	if ac == 0 {
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	v1 = m.G17
	if gs != v1 {
		goto fi
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if lh <= 1073741823 {
		goto fj
	}
	aI = ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	we = m.G17
	if gu != we {
		goto fk
	}
	lk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lk {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = lk + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = R
	bL = R
fm:
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = wr
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bJ
	ll = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = bK
	lm = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = aI
	ws = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	wt = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	wu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	wv = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	d3 = 25
	d4 = 31
	d5 = 2
	d6 = 7
	ln = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	a2 = Fn9029(m, b+448, 5, ws+wt+wu+wv+1, lm<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lm)>>(uint(d5)%32))&d6|(ll<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ll)>>(uint(d5)%32))&d6)|(ln<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(ln)>>(uint(d5)%32))&d6)|(lo<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(lo)>>(uint(d5)%32))&d6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = a2
	if a2 != 0 {
		goto fn
	}
	k = aI
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
fg:
	v0 = m.Env.PyObject_GetAttr(m, d0, lf)
	a = m.M
	ac = v0
	goto fh
bq:
	if 1073741823 < gt {
		aI = d2
		goto ae
	}
	lj = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lj
	if lj != 0 {
		aI = d2
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aI = d2
	goto ae
fi:
	v2 = m.G36
	if gs != v2 {
		goto fo
	}
	v3 = m.G36
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+44))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	d1 = v5
br:
	if d1 == 0 {
		goto k
	}
	wd = *(*int32)(unsafe.Add(a, uint32(ac)))
	d2 = d1
	gt = wd
	goto bq
fj:
	li = lh + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = li
	d2 = ac
	gt = li
	goto bq
fo:
	v6 = m.G35
	if gs == v6 {
		v7 = m.G35
		v8 = *(*int32)(unsafe.Add(a, uint32(v7)+44))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, ac)
		a = m.M
		d1 = v9
		goto br
	}
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[180])))
	wc = m.Env.PyObject_Format(m, ac, wb)
	a = m.M
	d1 = wc
	goto br
fk:
	wf = m.G36
	if gu != wf {
		goto fp
	}
	wg = m.G36
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+44))
	wi = m.T0[wh].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	c0 = wi
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c0
	if c0 != 0 {
		bL = c0
		goto fm
	}
	k = aI
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
fp:
	wj = m.G35
	if gu == wj {
		wk = m.G35
		wl = *(*int32)(unsafe.Add(a, uint32(wk)+44))
		wm = m.T0[wl].(func(*base.Module, int32) int32)(m, R)
		a = m.M
		c0 = wm
		goto bs
	}
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[180])))
	wp = m.Env.PyObject_Format(m, R, wo)
	a = m.M
	c0 = wp
	goto bs
fn:
	lp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lp {
		goto bt
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lq
	if lq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lr {
		goto bu
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ls
	if ls != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	lt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lt {
		goto bv
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lu
	if lu != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bv:
	lv = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lv {
		goto bw
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lw
	if lw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lx <= d7 {
		goto bx
	}
	if d7 <= lx>>1 {
		goto bx
	}
	ly = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ly {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ly + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d7 + 1
	ww = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ww+d7<<2))) = a2
fr:
	lz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lz {
		goto by
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lA
	if lA != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	jT = R
	jU = dU
	a0 = aB
	jV = J
	Q = bm
	goto er
bx:
	wx = m.Env.PyList_Append(m, f, a2)
	a = m.M
	if wx != -1 {
		goto fr
	}
	k = 0
	n = R
	o = c
	l = O
	p = 205
	q = h
	r = j
	s = ct
	t = aB
	u = g
	v = J
	w = e
	x = bm
	y = d
	z = f
	A = i
	goto a
eC:
	wC = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[183])))
	wD = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(wD)+72))
	if lD == 0 {
		goto fs
	}
	wE = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, d8, lC)
	a = m.M
	ad = wE
ft:
	bn = 206
	if ad == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wG = m.G17
	if gv != wG {
		goto fu
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gw {
		lF = gw
		goto fv
	}
	lE = gw + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lE
	lF = lE
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ad
	gx = lF
	bM = ad
fw:
	if 1073741823 < gx {
		goto bz
	}
	lG = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lG
	if lG != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bz:
	wT = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[184])))
	wU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(wU)+72))
	if lI == 0 {
		goto fx
	}
	wV = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, i, lH)
	a = m.M
	ae = wV
fy:
	if ae == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gy = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	wX = m.G17
	if gy != wX {
		goto fz
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		lK = gz
		goto fA
	}
	lJ = gz + 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lJ
	lK = lJ
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ae
	gA = lK
	d9 = ae
fB:
	if 1073741823 < gA {
		goto bA
	}
	lL = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lL
	if lL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bA:
	xa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(xa)+28))
	if ea != 0 {
		goto fC
	}
	lM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lM + 20515
	xb = m.G15
	xc = *(*int32)(unsafe.Add(a, uint32(xb)))
	xd = m.Env.PyErr_Format(m, xc, lM+77819, b+304)
	a = m.M
	cv = G
	cw = bn
	cx = H
	cy = I
	cz = C
	goto m
fs:
	wF = m.Env.PyObject_GetAttr(m, d8, lC)
	a = m.M
	ad = wF
	goto ft
fu:
	wH = m.G36
	if gv != wH {
		goto fD
	}
	wI = m.G36
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)+44))
	wK = m.T0[wJ].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	c1 = wK
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = c1
	if c1 != 0 {
		goto fE
	}
	bp = G
	bq = ad
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fD:
	wL = m.G35
	if gv == wL {
		wM = m.G35
		wN = *(*int32)(unsafe.Add(a, uint32(wM)+44))
		wO = m.T0[wN].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		c1 = wO
		goto bB
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[180])))
	wR = m.Env.PyObject_Format(m, ad, wQ)
	a = m.M
	c1 = wR
	goto bB
fE:
	wS = *(*int32)(unsafe.Add(a, uint32(ad)))
	gx = wS
	bM = c1
	goto fw
fx:
	wW = m.Env.PyObject_GetAttr(m, i, lH)
	a = m.M
	ae = wW
	goto fy
fz:
	wY = m.G36
	if gy != wY {
		goto fF
	}
	wZ = m.G36
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+44))
	w1 = m.T0[w0].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	c2 = w1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c2
	if c2 != 0 {
		goto fG
	}
	bp = G
	bq = ae
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fF:
	w2 = m.G35
	if gy == w2 {
		w3 = m.G35
		w4 = *(*int32)(unsafe.Add(a, uint32(w3)+44))
		w5 = m.T0[w4].(func(*base.Module, int32) int32)(m, ae)
		a = m.M
		c2 = w5
		goto bC
	}
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[180])))
	w8 = m.Env.PyObject_Format(m, ae, w7)
	a = m.M
	c2 = w8
	goto bC
fG:
	w9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	gA = w9
	d9 = c2
	goto fB
fC:
	xe = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[181])))
	xf = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if lO == 0 {
		goto fH
	}
	xg = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, ea, lN)
	a = m.M
	af = xg
fI:
	if af == 0 {
		cv = G
		cw = bn
		cx = H
		cy = I
		cz = C
		goto m
	}
	gB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	xi = m.G17
	if gB != xi {
		goto fJ
	}
	lP = *(*int32)(unsafe.Add(a, uint32(af)))
	if lP <= 1073741823 {
		goto fK
	}
	aN = af
af:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bM
	lS = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = d9
	lT = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aN
	xv = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	xw = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	xx = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	gD = 25
	gE = 31
	gF = 2
	gG = 7
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	N = Fn9029(m, b+436, 3, xv+xw+xx, lT<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lT)>>(uint(gF)%32))&gG|(lS<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lS)>>(uint(gF)%32))&gG)|(lU<<(uint(gD)%32)>>(uint(gE)%32)+int32(uint32(lU)>>(uint(gF)%32))&gG))
	a = m.M
	if N != 0 {
		goto fL
	}
	lV = 0
	k = aN
	n = G
	o = c
	l = lV
	p = bn
	q = h
	r = j
	s = lV
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fH:
	xh = m.Env.PyObject_GetAttr(m, ea, lN)
	a = m.M
	af = xh
	goto fI
bD:
	if 1073741823 < gC {
		aN = ec
		goto af
	}
	lR = gC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lR
	if lR != 0 {
		aN = ec
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aN = ec
	goto af
fJ:
	xj = m.G36
	if gB != xj {
		goto fM
	}
	xk = m.G36
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+44))
	xm = m.T0[xl].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	eb = xm
bE:
	if eb != 0 {
		goto fN
	}
	bp = G
	bq = af
	br = bn
	bs = H
	bt = I
	bu = C
	goto h
fK:
	lQ = lP + 1
	*(*int32)(unsafe.Add(a, uint32(af))) = lQ
	ec = af
	gC = lQ
	goto bD
fM:
	xn = m.G35
	if gB == xn {
		xo = m.G35
		xp = *(*int32)(unsafe.Add(a, uint32(xo)+44))
		xq = m.T0[xp].(func(*base.Module, int32) int32)(m, af)
		a = m.M
		eb = xq
		goto bE
	}
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[180])))
	xt = m.Env.PyObject_Format(m, af, xs)
	a = m.M
	eb = xt
	goto bE
fN:
	xu = *(*int32)(unsafe.Add(a, uint32(af)))
	ec = eb
	gC = xu
	goto bD
fL:
	lW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lW {
		goto bF
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lX
	if lX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(b)+508))
	lY = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < lY {
		goto bG
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = lZ
	if lZ != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < l3 {
		goto bH
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = l4
	if l4 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bH:
	xy = m.G31
	if C == xy {
		goto bI
	}
	xz = m.G30
	if C == xz {
		goto bI
	}
	xA = m.G5
	if C != xA {
		goto fO
	}
bI:
	xB = m.G31
	l7 = base.B2i32(C == xB)
fP:
	if l7 == 0 {
		goto bJ
	}
	gI = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if l8 != -1 {
		goto fQ
	}
	k = gI
	n = G
	o = c
	l = 0
	p = 207
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fO:
	l5 = 0
	l6 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if l5 <= l6 {
		l7 = l6
		goto fP
	}
	k = 0
	n = G
	o = c
	l = l5
	p = 207
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
bJ:
	gM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	xL = m.G17
	if gM != xL {
		goto fR
	}
	mi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mi {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = mi + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h
	bN = h
fT:
	xX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[185])))
	xY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(xY)+72))
	if ml == 0 {
		goto fU
	}
	xZ = m.T0[ml].(func(*base.Module, int32, int32) int32)(m, j, mk)
	a = m.M
	bO = xZ
fV:
	c6 = 209
	if bO != 0 {
		goto fW
	}
	mm = 0
	k = mm
	n = G
	o = c
	l = mm
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fQ:
	if 3 < l8 {
		goto bJ
	}
	gJ = 208
	xC = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[173])))
	bo = m.Env.PyUnicode_Join(m, xD, f)
	a = m.M
	if bo == 0 {
		k = gI
		n = G
		o = c
		l = 0
		p = gJ
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	l9 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = xE
	xF = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = N
	ma = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bo
	xG = *(*int32)(unsafe.Add(a, uint32(N)+8))
	xH = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	gK = 2
	mb = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	mc = 25
	md = 31
	me = 7
	gL = Fn9029(m, b+480, 4, xG+xH+gK, mb<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(mb)>>(uint(gK)%32))&me|(ma<<(uint(mc)%32)>>(uint(md)%32)+int32(uint32(ma)>>(uint(gK)%32))&me))
	a = m.M
	if gL == 0 {
		k = gI
		n = G
		o = c
		l = bo
		p = gJ
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mf {
		goto bK
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mg
	if mg != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bK:
	xI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	xJ = m.G31
	xK = m.G30
	if xI != 0 {
		goto fX
	}
	c3 = xJ
fY:
	mh = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mh {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = mh + 1
fZ:
	c4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c4
	if c4 != 0 {
		goto f0
	}
	k = gL
	n = G
	o = c
	l = c3
	p = gJ
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
fX:
	c3 = xK
	goto fY
f0:
	*(*int32)(unsafe.Add(a, uint32(c4)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(c4)+16)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ff = G
	fg = c4
	fh = c
	fi = h
	fj = j
	fk = N
	fl = H
	fm = g
	fn = I
	fo = e
	fp = C
	fq = d
	fr = f
	fs = i
	goto aC
fR:
	xM = m.G36
	if gM != xM {
		goto f1
	}
	xN = m.G36
	xO = *(*int32)(unsafe.Add(a, uint32(xN)+44))
	xP = m.T0[xO].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c5 = xP
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = c5
	if c5 != 0 {
		bN = c5
		goto fT
	}
	mj = 0
	k = mj
	n = G
	o = c
	l = mj
	p = 209
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
f1:
	xQ = m.G35
	if gM == xQ {
		xR = m.G35
		xS = *(*int32)(unsafe.Add(a, uint32(xR)+44))
		xT = m.T0[xS].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		c5 = xT
		goto bL
	}
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[180])))
	xW = m.Env.PyObject_Format(m, h, xV)
	a = m.M
	c5 = xW
	goto bL
fU:
	x0 = m.Env.PyObject_GetAttr(m, j, mk)
	a = m.M
	bO = x0
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = mn
	as = Fn8871(m, bO, b+524, -2147483647, mn)
	a = m.M
	if as == 0 {
		k = 0
		n = G
		o = c
		l = bO
		p = c6
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mo {
		goto bM
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mp
	if mp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bM:
	gN = *(*int32)(unsafe.Add(a, uint32(as)+4))
	x1 = m.G17
	if gN != x1 {
		goto f2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(as)))
	if mq <= 1073741823 {
		goto f3
	}
	aO = as
ag:
	mt = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ye
	yf = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = yf
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = N
	mu = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bN
	mv = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = aO
	yg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	yh = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	yi = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	ef = 2
	gP = 25
	gQ = 31
	gR = 7
	mw = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	gS = Fn9029(m, b+448, 5, yg+yh+yi+ef, mv<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mv)>>(uint(ef)%32))&gR|(mu<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mu)>>(uint(ef)%32))&gR)|(mw<<(uint(gP)%32)>>(uint(gQ)%32)+int32(uint32(mw)>>(uint(ef)%32))&gR))
	a = m.M
	if gS != 0 {
		goto f4
	}
	k = 0
	n = G
	o = c
	l = aO
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
bN:
	if 1073741823 < gO {
		aO = ee
		goto ag
	}
	ms = gO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ms
	if ms != 0 {
		aO = ee
		goto ag
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aO = ee
	goto ag
f2:
	x2 = m.G36
	if gN != x2 {
		goto f5
	}
	x3 = m.G36
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+44))
	x5 = m.T0[x4].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	ed = x5
bO:
	if ed != 0 {
		goto f6
	}
	k = as
	n = G
	o = c
	l = 0
	p = c6
	q = h
	r = j
	s = N
	t = H
	u = g
	v = I
	w = e
	x = C
	y = d
	z = f
	A = i
	goto a
f3:
	mr = mq + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = mr
	ee = as
	gO = mr
	goto bN
f5:
	x6 = m.G35
	if gN == x6 {
		x7 = m.G35
		x8 = *(*int32)(unsafe.Add(a, uint32(x7)+44))
		x9 = m.T0[x8].(func(*base.Module, int32) int32)(m, as)
		a = m.M
		ed = x9
		goto bO
	}
	ya = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[180])))
	yc = m.Env.PyObject_Format(m, as, yb)
	a = m.M
	ed = yc
	goto bO
f6:
	yd = *(*int32)(unsafe.Add(a, uint32(as)))
	ee = ed
	gO = yd
	goto bN
f4:
	mx = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < mx {
		goto bP
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = my
	if my != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	mz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < mz {
		goto bQ
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = mA
	if mA != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bQ:
	eg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eg == 0 {
		k = gS
		n = G
		o = c
		l = 0
		p = c6
		q = h
		r = j
		s = N
		t = H
		u = g
		v = I
		w = e
		x = C
		y = d
		z = f
		A = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+16)) = gS
	yj = m.G30
	mB = *(*int32)(unsafe.Add(a, uint32(yj)))
	if 1073741823 < mB {
		goto f7
	}
	yk = m.G30
	*(*int32)(unsafe.Add(a, uint32(yk))) = mB + 1
f7:
	yl = m.G30
	*(*int32)(unsafe.Add(a, uint32(eg)+20)) = yl
	ft = b
	fu = G
	fv = eg
	fw = c
	fx = h
	fy = j
	fz = N
	fA = H
	fB = g
	fC = I
	fD = e
	fE = C
	fF = d
	fG = f
	fH = i
	goto ds
d9:
	mK = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mK {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = mK + 1
f8:
	gY = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < mL {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = mL + 1
f9:
	yo = m.Env.PyException_GetTraceback(m, bP)
	a = m.M
	bQ = gY
	bR = bP
	bS = yo
	goto ea
aS:
	yt = m.Env.PyObject_GetAttr(m, l1, D)
	a = m.M
	U = yt
	goto eb
bR:
	if ng != 0 {
		V = g
		W = d
		goto ah
	}
	g4 = 0
	cB = m.Env.PyList_New(m, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cB
	if cB == g4 {
		goto aL
	}
	a3 = m.Env.PyObject_RichCompare(m, U, cB, int32(2))
	a = m.M
	if a3 == 0 {
		goto aL
	}
	yZ = m.G31
	if a3 == yZ {
		goto bS
	}
	y0 = m.G30
	if a3 == y0 {
		goto bS
	}
	y1 = m.G5
	if a3 != y1 {
		goto ga
	}
bS:
	y2 = m.G31
	g5 = base.B2i32(a3 == y2)
gb:
	nh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nh {
		goto bT
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ni
	if ni != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bT:
	cC = 0
	if cC <= g5 {
		goto gc
	}
	bb = cC
	bc = 0
	bd = 172
	be = g
	bf = d
	goto f
ed:
	Fn9028(m, c8, bQ, bR, bS)
	a = m.M
	sc = E
	sd = 0
	se = 164
	goto aK
ec:
	if E == 0 {
		goto ai
	}
	mW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < mW {
		goto ai
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mX
	if mX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = mY
	if bQ == mY {
		goto aj
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mZ {
		goto aj
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m0
	if m0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aj:
	if bR == 0 {
		goto ak
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < m1 {
		goto ak
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = m2
	if m2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ak:
	if bS == 0 {
		goto al
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < m3 {
		goto al
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = m4
	if m4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
al:
	yB = m.G5
	if U != yB {
		goto bU
	}
	yC = m.Env.PyObject_GetOptionalAttr(m, i, D, b+436)
	a = m.M
	if yC != 0 {
		goto gd
	}
	yD = m.G61
	g2 = *(*int32)(unsafe.Add(a, uint32(yD)))
	if 1073741823 < g2 {
		m6 = g2
		goto ge
	}
	yE = m.G61
	m5 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(yE))) = m5
	m6 = m5
ge:
	yF = m.G61
	ei = yF
	g3 = m6
gf:
	if 1073741823 < g3 {
		goto bV
	}
	m7 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = m7
	if m7 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	yI = m.G5
	if ei != yI {
		goto bU
	}
	yJ = m.G31
	m8 = *(*int32)(unsafe.Add(a, uint32(yJ)))
	if 1073741823 < m8 {
		goto gg
	}
	yK = m.G31
	*(*int32)(unsafe.Add(a, uint32(yK))) = m8 + 1
gg:
	m9 = *(*int32)(unsafe.Add(a, uint32(e)))
	yL = m.G31
	yM = m.G5
	if 1073741823 < m9 {
		E = yM
		F = D
		e = yL
		S = aJ
		goto e
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = na
	yN = m.G31
	yO = m.G5
	if na != 0 {
		E = yO
		F = D
		e = yN
		S = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	yP = m.G31
	yQ = m.G5
	E = yQ
	F = D
	e = yP
	S = aJ
	goto e
bU:
	yR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(yR)+24))
	if cA != 0 {
		goto gh
	}
	nb = m.G1
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nb + nc
	yS = m.G15
	yT = *(*int32)(unsafe.Add(a, uint32(yS)))
	yU = m.Env.PyErr_Format(m, yT, nb+77819, b+128)
	a = m.M
	nf = nc
gi:
	aV = nf
	aW = 171
	aX = g
	aY = d
	goto d
gd:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eh
	yG = m.G5
	if eh == 0 {
		sc = yG
		sd = 0
		se = 168
		goto aK
	}
	yH = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = eh
	g3 = yH
	goto gf
gh:
	yV = m.G31
	if cA == yV {
		goto bW
	}
	yW = m.G30
	if cA == yW {
		goto bW
	}
	yX = m.G5
	if cA != yX {
		goto gj
	}
bW:
	yY = m.G31
	ng = base.B2i32(cA == yY)
	goto bR
gj:
	nd = 0
	ne = m.Env.PyObject_IsTrue(m, cA)
	a = m.M
	if nd <= ne {
		ng = ne
		goto bR
	}
	nf = nd
	goto gi
am:
	E = hI
	K = hJ
	g = hK
	F = D
	B = hL
	d = hM
	S = aJ
	goto e
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b1
	oJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oJ {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = oJ + 1
gk:
	AT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oK = *(*int32)(unsafe.Add(a, uint32(AT)+8))
	if oK != 0 {
		goto gl
	}
	oL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oL + 20235
	AU = m.G15
	AV = *(*int32)(unsafe.Add(a, uint32(AU)))
	AW = m.Env.PyErr_Format(m, AV, oL+77819, b+144)
	a = m.M
	aV = 0
	aW = 189
	aX = V
	aY = W
	goto d
ga:
	y3 = m.Env.PyObject_IsTrue(m, a3)
	a = m.M
	g5 = y3
	goto gb
gc:
	nj = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < nj {
		goto bX
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = nk
	if nk != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bX:
	nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nl
	if g5 == nl {
		goto gm
	}
	y4 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[188])))
	y5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(y5)+72))
	if nn == 0 {
		goto gn
	}
	y6 = m.T0[nn].(func(*base.Module, int32, int32) int32)(m, i, nm)
	a = m.M
	aC = y6
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aC
	if aC != 0 {
		goto gq
	}
	bb = cC
	bc = 0
	bd = 173
	be = g
	bf = d
	goto f
an:
	AO = m.G31
	if e == AO {
		goto bY
	}
	AP = m.G30
	if e == AP {
		goto bY
	}
	AQ = m.G5
	if e != AQ {
		goto gr
	}
bY:
	AR = m.G31
	oF = base.B2i32(e == AR)
gs:
	if oF != 0 {
		V = b0
		W = d
		goto ah
	}
	AS = m.Env.PyList_Extend(m, f, d)
	a = m.M
	if AS != -1 {
		goto gt
	}
	bb = cC
	bc = 0
	bd = 187
	be = b0
	bf = d
	goto f
bZ:
	hI = U
	hJ = K
	hK = oC
	hL = B
	hM = d
	goto am
b0:
	if ox != 0 {
		E = U
		g = bT
		F = D
		S = aJ
		goto e
	}
	bZ = m.Env.PyObject_Repr(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bZ
	if bZ != 0 {
		goto gu
	}
	ir = 176
	goto Q
gm:
	nB = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[170])))
	ha = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[189])))
	zn = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, zm, ha, zn)
	a = m.M
	if c9 == 0 {
		goto gv
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nC {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = nC + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c9
	da = c9
gx:
	nF = m.Env.PyObject_IsInstance(m, U, da)
	a = m.M
	if nF == -1 {
		goto b1
	}
	nG = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nG {
		goto b2
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nH
	if nH != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b2:
	nI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nI
	if nF == nI {
		b0 = g
		goto an
	}
	zr = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[188])))
	zs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(zs)+72))
	if nK == 0 {
		goto gy
	}
	zt = m.T0[nK].(func(*base.Module, int32, int32) int32)(m, i, nJ)
	a = m.M
	aD = zt
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aD
	if aD != 0 {
		goto gA
	}
	bb = cC
	bc = 0
	bd = 179
	be = g
	bf = d
	goto f
gn:
	y7 = m.Env.PyObject_GetAttr(m, i, nm)
	a = m.M
	aC = y7
	goto gp
gq:
	no = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < no {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = no + 1
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	np = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = y8
	y9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aC
	bT = m.Env.PyObject_VectorcallMethod(m, y9, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bT
	nq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if nq < 1073741824 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
ao:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g7
	if bT != 0 {
		goto gD
	}
	aV = g7
	aW = 173
	aX = g
	aY = d
	goto d
gC:
	g6 = nq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g6
	if g6 == 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	ns = g6
gF:
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nt
	if nt != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto ao
gE:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	nr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nr {
		goto ao
	}
	ns = nr
	goto gF
gD:
	if g == 0 {
		goto ap
	}
	nu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nu {
		goto ap
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nv
	if nv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	za = m.G1
	zb = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[192])))
	zc = m.Env.PyObject_GetOptionalAttr(m, bT, zb, b+436)
	a = m.M
	if zc != 0 {
		goto gG
	}
	zd = m.G61
	g8 = *(*int32)(unsafe.Add(a, uint32(zd)))
	if 1073741823 < g8 {
		nx = g8
		goto gH
	}
	ze = m.G61
	nw = g8 + 1
	*(*int32)(unsafe.Add(a, uint32(ze))) = nw
	nx = nw
gH:
	zf = m.G61
	g9 = nx
	ek = zf
gI:
	if 1073741823 < g9 {
		goto b3
	}
	ny = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ny
	if ny != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	zh = m.G20
	if ek == zh {
		goto gJ
	}
	b0 = bT
	goto an
gG:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ej
	if ej == 0 {
		ir = 174
		goto Q
	}
	zg = *(*int32)(unsafe.Add(a, uint32(ej)))
	g9 = zg
	ek = ej
	goto gI
gJ:
	zi = m.G31
	if e == zi {
		goto b4
	}
	zj = m.G30
	if e == zj {
		goto b4
	}
	zk = m.G5
	if e != zk {
		goto gK
	}
b4:
	zl = m.G31
	ox = base.B2i32(e == zl)
	goto b0
gK:
	nz = 0
	nA = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nz <= nA {
		ox = nA
		goto b0
	}
	r9 = nz
	sa = 0
	sb = 175
	goto aM
gy:
	zu = m.Env.PyObject_GetAttr(m, i, nJ)
	a = m.M
	aD = zu
	goto gz
b1:
	bb = cC
	bc = 0
	bd = 178
	be = g
	bf = d
	goto f
gv:
	nD = m.Env.PyErr_Occurred(m)
	a = m.M
	if nD == 0 {
		goto b5
	}
	zo = m.G11
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, nD, zp)
	a = m.M
	if zq != 0 {
		goto gL
	}
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nE
	aV = nE
	aW = 178
	aX = g
	aY = d
	goto d
b5:
	hb = Fn8880(m, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hb
	if hb == 0 {
		goto b1
	}
	da = hb
	goto gx
gL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
gA:
	nL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nL {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = nL + 1
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = D
	nM = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = zv
	zw = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aD
	bU = m.Env.PyObject_VectorcallMethod(m, zw, b+436, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bU
	nN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if nN < 1073741824 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
aq:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aP
	if bU != 0 {
		goto gO
	}
	aV = aP
	aW = 179
	aX = g
	aY = d
	goto d
gN:
	hc = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hc
	if hc == 0 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nP = hc
gQ:
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nQ
	if nQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto aq
gP:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	nO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nO {
		goto aq
	}
	nP = nO
	goto gQ
gO:
	if g == 0 {
		goto ar
	}
	nR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nR {
		goto ar
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nS
	if nS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	nT = m.G1
	zx = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[170])))
	hd = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[193])))
	zy = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	db = m.Env.X_PyDict_GetItem_KnownHash(m, zx, hd, zy)
	a = m.M
	if db == 0 {
		goto gR
	}
	he = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < he {
		em = he
		dc = db
		goto b6
	}
	nU = he + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = nU
	em = nU
	dc = db
b6:
	if 1073741823 < em {
		goto b7
	}
	nY = em + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nY
	if nY != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	if bU == dc {
		goto gS
	}
	b0 = bU
	goto an
as:
	dz = hp
	dA = hq
	dB = hr
	dC = 0
	dD = bU
	dE = d
	goto q
l:
	hp = 0
	hq = bX
	hr = bY
	goto as
gR:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto b8
	}
	zz = m.G11
	zA = *(*int32)(unsafe.Add(a, uint32(zz)))
	zB = m.Env.PyErr_GivenExceptionMatches(m, nV, zA)
	a = m.M
	if zB != 0 {
		goto gT
	}
	nW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nW
	nX = nW
gU:
	bX = nX
	bY = 180
	goto l
gV:
	zC = *(*int32)(unsafe.Add(a, uint32(el)))
	em = zC
	dc = el
	goto b6
b8:
	el = Fn8880(m, hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = el
	if el != 0 {
		goto gV
	}
	nX = aP
	goto gU
gT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
gS:
	zD = m.G31
	if e == zD {
		goto b9
	}
	zE = m.G30
	if e == zE {
		goto b9
	}
	zF = m.G5
	if e != zF {
		goto gW
	}
b9:
	zG = m.G31
	n1 = base.B2i32(e == zG)
gX:
	if n1 != 0 {
		E = U
		g = bU
		F = D
		S = aJ
		goto e
	}
	zH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	en = *(*int32)(unsafe.Add(a, uint32(zH)+28))
	if en != 0 {
		goto gY
	}
	n2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = n2 + 20515
	zI = m.G15
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)))
	zK = m.Env.PyErr_Format(m, zJ, n2+77819, b+240)
	a = m.M
	bX = aP
	bY = 183
	goto l
gW:
	nZ = 0
	n0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if nZ <= n0 {
		n1 = n0
		goto gX
	}
	hp = nZ
	hq = 0
	hr = 181
	goto as
gY:
	zL = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[183])))
	zM = *(*int32)(unsafe.Add(a, uint32(en)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(zM)+72))
	if n4 == 0 {
		goto gZ
	}
	zN = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, en, n3)
	a = m.M
	ag = zN
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ag
	if ag == 0 {
		goto u
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	zP = m.G17
	if hf != zP {
		goto g1
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hg {
		n6 = hg
		goto g2
	}
	n5 = hg + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n5
	n6 = n5
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ag
	hh = n6
	bV = ag
g3:
	if 1073741823 < hh {
		goto ca
	}
	n7 = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = n7
	if n7 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ca:
	z2 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[184])))
	hi = *(*int32)(unsafe.Add(a, uint32(U)+4))
	z3 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if n9 == 0 {
		goto g4
	}
	z4 = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, hi, n8)
	a = m.M
	ah = z4
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ah
	if ah == 0 {
		goto u
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	z6 = m.G17
	if hj != z6 {
		goto g6
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = oa + 1
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ah
	bW = ah
g8:
	ob = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ob {
		goto cb
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = oc
	if oc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	Ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(Ai)+28))
	if eo != 0 {
		goto g9
	}
	od = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = od + 20515
	Aj = m.G15
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)))
	Al = m.Env.PyErr_Format(m, Ak, od+77819, b+256)
	a = m.M
	bX = aP
	bY = 184
	goto l
gZ:
	zO = m.Env.PyObject_GetAttr(m, en, n3)
	a = m.M
	ag = zO
	goto g0
u:
	bX = aP
	bY = 183
	goto l
g1:
	zQ = m.G36
	if hf != zQ {
		goto ha
	}
	zR = m.G36
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+44))
	zT = m.T0[zS].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	dd = zT
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dd
	if dd == 0 {
		goto u
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	hh = z1
	bV = dd
	goto g3
ha:
	zU = m.G35
	if hf == zU {
		zV = m.G35
		zW = *(*int32)(unsafe.Add(a, uint32(zV)+44))
		zX = m.T0[zW].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		dd = zX
		goto cc
	}
	zY = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[180])))
	z0 = m.Env.PyObject_Format(m, ag, zZ)
	a = m.M
	dd = z0
	goto cc
g4:
	z5 = m.Env.PyObject_GetAttr(m, hi, n8)
	a = m.M
	ah = z5
	goto g5
g6:
	z7 = m.G36
	if hj != z7 {
		goto hb
	}
	z8 = m.G36
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+44))
	Aa = m.T0[z9].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	de = Aa
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = de
	if de == 0 {
		goto u
	}
	bW = de
	goto g8
hb:
	Ab = m.G35
	if hj == Ab {
		Ac = m.G35
		Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+44))
		Ae = m.T0[Ad].(func(*base.Module, int32) int32)(m, ah)
		a = m.M
		de = Ae
		goto cd
	}
	Af = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(Af)+uint32(_consts[180])))
	Ah = m.Env.PyObject_Format(m, ah, Ag)
	a = m.M
	de = Ah
	goto cd
g9:
	Am = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[181])))
	An = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	of = *(*int32)(unsafe.Add(a, uint32(An)+72))
	if of == 0 {
		goto hc
	}
	Ao = m.T0[of].(func(*base.Module, int32, int32) int32)(m, eo, oe)
	a = m.M
	ai = Ao
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ai
	if ai != 0 {
		goto he
	}
	bX = aP
	bY = 184
	goto l
hc:
	Ap = m.Env.PyObject_GetAttr(m, eo, oe)
	a = m.M
	ai = Ap
	goto hd
he:
	hk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Aq = m.G17
	if hk != Aq {
		goto hf
	}
	og = *(*int32)(unsafe.Add(a, uint32(ai)))
	if og <= 1073741823 {
		goto hg
	}
	aQ = ai
at:
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = AE
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bV
	oj = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bW
	ok = *(*int32)(unsafe.Add(a, uint32(bW)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aQ
	AF = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	AH = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	er = 2
	hm = 25
	hn = 31
	ho = 7
	ol = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	om = Fn9029(m, b+480, 4, AF+AG+AH+er, ok<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(ok)>>(uint(er)%32))&ho|(oj<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(oj)>>(uint(er)%32))&ho)|(ol<<(uint(hm)%32)>>(uint(hn)%32)+int32(uint32(ol)>>(uint(er)%32))&ho))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = om
	if om != 0 {
		goto hh
	}
	hp = aQ
	hq = aP
	hr = 183
	goto as
ce:
	if 1073741823 < hl {
		aQ = eq
		goto at
	}
	oi = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oi
	if oi != 0 {
		aQ = eq
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aQ = eq
	goto at
hf:
	Ar = m.G36
	if hk != Ar {
		goto hi
	}
	As = m.G36
	At = *(*int32)(unsafe.Add(a, uint32(As)+44))
	Au = m.T0[At].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ep = Au
cf:
	if ep != 0 {
		goto hj
	}
	bX = aP
	bY = 184
	goto l
hg:
	oh = og + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oh
	eq = ai
	hl = oh
	goto ce
hi:
	Av = m.G35
	if hk == Av {
		Aw = m.G35
		Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+44))
		Ay = m.T0[Ax].(func(*base.Module, int32) int32)(m, ai)
		a = m.M
		ep = Ay
		goto cf
	}
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[180])))
	AB = m.Env.PyObject_Format(m, ai, AA)
	a = m.M
	ep = AB
	goto cf
hj:
	AC = *(*int32)(unsafe.Add(a, uint32(ai)))
	eq = ep
	hl = AC
	goto ce
hh:
	on = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < on {
		goto cg
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = oo
	if oo != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < op {
		goto ch
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = oq
	if oq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	or = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < or {
		goto ci
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = os
	if os != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ci:
	df = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ot = *(*int32)(unsafe.Add(a, uint32(d)+16))
	es = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ot <= es {
		goto cj
	}
	if es <= ot>>1 {
		goto cj
	}
	ou = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ou {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ou + 1
hk:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = es + 1
	AI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AI+es<<2))) = df
	et = df
hl:
	ov = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ov {
		goto ck
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ow
	if ow != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oC = bU
	goto bZ
cj:
	AJ = m.Env.PyList_Append(m, d, df)
	a = m.M
	if AJ == -1 {
		bX = aP
		bY = 182
		goto l
	}
	AK = *(*int32)(unsafe.Add(a, uint32(b)+504))
	et = AK
	goto hl
gu:
	oy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oy <= eu {
		goto cl
	}
	if eu <= oy>>1 {
		goto cl
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oz {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = oz + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eu + 1
	AL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(AL+eu<<2))) = bZ
	ev = bZ
hn:
	oA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < oA {
		goto cm
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = oB
	if oB != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oC = bT
	goto bZ
cl:
	AM = m.Env.PyList_Append(m, d, bZ)
	a = m.M
	if AM == -1 {
		ir = 176
		goto Q
	}
	AN = *(*int32)(unsafe.Add(a, uint32(b)+504))
	ev = AN
	goto hn
gr:
	oD = 0
	oE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if oD <= oE {
		oF = oE
		goto gs
	}
	aV = oD
	aW = 186
	aX = b0
	aY = d
	goto d
gt:
	oG = 0
	hs = m.Env.PyList_New(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hs
	if hs == 0 {
		aV = oG
		aW = 188
		aX = b0
		aY = d
		goto d
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oH {
		goto cn
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oI
	if oI != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cn:
	V = b0
	W = hs
	goto ah
gl:
	dg = 0
	P = Fn9024(m, oK, U, b1)
	a = m.M
	if P == 0 {
		oM = 0
		dz = oM
		dA = oM
		dB = 189
		dC = dg
		dD = V
		dE = W
		goto q
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oN {
		goto co
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oO
	if oO != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	AX = m.G21
	if oP == AX {
		goto ho
	}
	AY = m.G20
	if oP != AY {
		goto hp
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oQ != 2 {
		dh = oQ
		goto cp
	}
	oR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(oR)))
	oS = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oS {
		oT = oR
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = oS + 1
	AZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	oT = AZ
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < oU {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = oU + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ex
	dk = ew
	dl = ex
cq:
	o0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o0 {
		L = dk
		aF = dl
		goto au
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o1
	if o1 != 0 {
		L = dk
		aF = dl
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	L = dk
	aF = dl
au:
	o6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < o6 {
		goto cr
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = o7
	if o7 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = o8
	if K == o8 {
		goto av
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < o9 {
		goto av
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pa
	if pa != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	Ba = m.G31
	if B == Ba {
		goto cs
	}
	Bb = m.G30
	if B == Bb {
		goto cs
	}
	Bc = m.G5
	if B != Bc {
		goto hs
	}
cs:
	Bd = m.G31
	pd = base.B2i32(B == Bd)
ht:
	if pd != 0 {
		goto hu
	}
	pe = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pe {
		aR = B
		goto hv
	}
	pf = pe + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = pf
	hw = pf
	ph = B
hw:
	if 1073741823 < hw {
		goto ct
	}
	pi = hw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pi
	if pi != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ct:
	aR = ph
hv:
	Bf = m.G31
	if e == Bf {
		goto cu
	}
	Bg = m.G30
	if e == Bg {
		goto cu
	}
	Bh = m.G5
	if e != Bh {
		goto hx
	}
cu:
	Bi = m.G31
	pl = base.B2i32(e == Bi)
hy:
	if pl == 0 {
		goto hz
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(Bj)+28))
	if ez != 0 {
		goto hA
	}
	pm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pm + 20515
	Bk = m.G15
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	Bm = m.Env.PyErr_Format(m, Bl, pm+77819, b+160)
	a = m.M
	hH = 192
cv:
	pS = 0
	eK = pS
	eL = pS
	eM = hH
	eN = dg
	eO = aR
aw:
	k = eK
	n = L
	o = c
	l = eL
	p = eM
	q = h
	r = j
	s = eN
	t = aF
	u = V
	v = D
	w = e
	x = eO
	y = W
	z = f
	A = i
	goto a
cw:
	pY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < pY {
		goto cx
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = pZ
	if pZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cx:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eP
	Cx = Fn8997(m)
	a = m.M
	if Cx == eP {
		goto hB
	}
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
hC:
	o2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < o2 {
		goto cy
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = o3
	if o3 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cy:
	A7 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(A7)+112))
	ey = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ey
	if ey != 0 {
		goto hD
	}
	pX = 0
	goto cw
cz:
	dz = P
	dA = 0
	dB = 189
	dC = dg
	dD = V
	dE = W
	goto q
hp:
	aE = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = aE
	if aE != 0 {
		goto hC
	}
	goto cz
hE:
	di = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = di
	oY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < oY {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = oY + 1
hF:
	dj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dj
	oZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oZ {
		dk = di
		dl = dj
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = oZ + 1
	dk = di
	dl = dj
	goto cq
cp:
	if dh < 3 {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	A0 = m.G1
	A1 = m.G25
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)))
	A3 = m.Env.PyErr_Format(m, A2, A0+124907, b+192)
	a = m.M
	goto cz
ho:
	oV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if oV == 2 {
		goto hE
	}
	dh = oV
	goto cp
hG:
	ht = 0
	if !(ht <= dh) {
		bb = P
		bc = ht
		bd = 189
		be = V
		bf = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh
	oW = m.G1
	if dh != 0 {
		goto hH
	}
	oX = 30796
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = oW + oX
	A4 = m.G25
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)))
	A6 = m.Env.PyErr_Format(m, A5, oW+60307, b+208)
	a = m.M
	bb = P
	bc = ht
	bd = 189
	be = V
	bf = W
	goto f
hH:
	oX = 125401
	goto hI
hD:
	hv = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hv
	if hv == 0 {
		pX = 1
		goto cw
	}
	A8 = m.T0[hu].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	A9 = Fn8996(m, A8)
	a = m.M
	if !(0 <= A9) {
		aV = 0
		aW = 189
		aX = V
		aY = W
		goto d
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < o4 {
		goto cA
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = o5
	if o5 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	L = ey
	aF = hv
	goto au
cB:
	pW = 0
	eK = pW
	eL = pT
	eM = pU
	eN = pW
	eO = pV
	goto aw
hs:
	pb = 0
	pc = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if pb <= pc {
		pd = pc
		goto ht
	}
	pT = pb
	pU = 190
	pV = B
	goto cB
hu:
	pg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pg {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = pg + 1
hJ:
	Be = *(*int32)(unsafe.Add(a, uint32(B)))
	hw = Be
	ph = aF
	goto hw
hx:
	pj = 0
	pk = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if pj <= pk {
		pl = pk
		goto hy
	}
	pT = pj
	pU = 191
	pV = aR
	goto cB
cC:
	hH = 192
	goto cv
n:
	eK = cD
	eL = 0
	eM = 192
	eN = dg
	eO = aR
	goto aw
cD:
	pQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pQ {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pR
	if pR != 0 {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	hI = L
	hJ = aF
	hK = V
	hL = aR
	hM = W
	goto am
hz:
	pO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pO <= eJ {
		goto cE
	}
	if eJ <= pO>>1 {
		goto cE
	}
	pP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pP {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pP + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eJ + 1
	Cv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Cv+eJ<<2))) = L
	hI = L
	hJ = aF
	hK = V
	hL = aR
	hM = W
	goto am
hA:
	Bn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[195])))
	Bo = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	po = *(*int32)(unsafe.Add(a, uint32(Bo)+72))
	if po == 0 {
		goto hL
	}
	Bp = m.T0[po].(func(*base.Module, int32, int32) int32)(m, ez, pn)
	a = m.M
	aj = Bp
hM:
	if aj == 0 {
		goto cC
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Br = m.G17
	if hx != Br {
		goto hN
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hy {
		pq = hy
		goto hO
	}
	pp = hy + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pp
	pq = pp
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = aj
	hz = pq
	b2 = aj
hP:
	if 1073741823 < hz {
		goto cF
	}
	pr = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = pr
	if pr != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cF:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	BE = m.G17
	if hA != BE {
		goto hQ
	}
	ps = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ps {
		at = D
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ps + 1
	at = D
cG:
	BQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(BQ)+28))
	if eB != 0 {
		goto hR
	}
	pt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = pt + 20515
	BR = m.G15
	BS = *(*int32)(unsafe.Add(a, uint32(BR)))
	BT = m.Env.PyErr_Format(m, BS, pt+77819, b+176)
	a = m.M
	cD = at
	goto n
hL:
	Bq = m.Env.PyObject_GetAttr(m, ez, pn)
	a = m.M
	aj = Bq
	goto hM
hN:
	Bs = m.G36
	if hx != Bs {
		goto hS
	}
	Bt = m.G36
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+44))
	Bv = m.T0[Bu].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	dm = Bv
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dm
	if dm == 0 {
		cD = aj
		goto n
	}
	BD = *(*int32)(unsafe.Add(a, uint32(aj)))
	hz = BD
	b2 = dm
	goto hP
hS:
	Bw = m.G35
	if hx == Bw {
		Bx = m.G35
		By = *(*int32)(unsafe.Add(a, uint32(Bx)+44))
		Bz = m.T0[By].(func(*base.Module, int32) int32)(m, aj)
		a = m.M
		dm = Bz
		goto cH
	}
	BA = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[180])))
	BC = m.Env.PyObject_Format(m, aj, BB)
	a = m.M
	dm = BC
	goto cH
hQ:
	BF = m.G36
	if hA != BF {
		goto hT
	}
	BG = m.G36
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+44))
	BI = m.T0[BH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	eA = BI
cI:
	if eA == 0 {
		goto cC
	}
	at = eA
	goto cG
hT:
	BJ = m.G35
	if hA == BJ {
		BK = m.G35
		BL = *(*int32)(unsafe.Add(a, uint32(BK)+44))
		BM = m.T0[BL].(func(*base.Module, int32) int32)(m, D)
		a = m.M
		eA = BM
		goto cI
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[180])))
	BP = m.Env.PyObject_Format(m, D, BO)
	a = m.M
	eA = BP
	goto cI
hR:
	BU = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[181])))
	BV = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	pv = *(*int32)(unsafe.Add(a, uint32(BV)+72))
	if pv == 0 {
		goto hU
	}
	BW = m.T0[pv].(func(*base.Module, int32, int32) int32)(m, eB, pu)
	a = m.M
	ak = BW
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ak
	if ak == 0 {
		cD = at
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	BY = m.G17
	if hB != BY {
		goto hW
	}
	hC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hC {
		px = hC
		goto hX
	}
	pw = hC + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = pw
	px = pw
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ak
	eC = ak
	hD = px
hY:
	if 1073741823 < hD {
		goto cJ
	}
	py = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = py
	if py != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Cb = m.G17
	if hE != Cb {
		goto hZ
	}
	pz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pz {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pz + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = L
	eD = L
h1:
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = Co
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b2
	pA = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = at
	pB = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eC
	Cp = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Cr = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	Cs = *(*int32)(unsafe.Add(a, uint32(eD)+8))
	eE = 25
	eF = 31
	eG = 2
	eH = 7
	pC = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	pD = *(*int32)(unsafe.Add(a, uint32(eD)+16))
	a4 = Fn9029(m, b+448, 5, Cp+Cq+Cr+Cs+1, pB<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pB)>>(uint(eG)%32))&eH|(pA<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pA)>>(uint(eG)%32))&eH)|(pC<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pC)>>(uint(eG)%32))&eH)|(pD<<(uint(eE)%32)>>(uint(eF)%32)+int32(uint32(pD)>>(uint(eG)%32))&eH))
	a = m.M
	if a4 == 0 {
		cD = at
		goto n
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pE {
		goto cK
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pF
	if pF != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	pG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < pG {
		goto cL
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pH
	if pH != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cL:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+508))
	pI = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < pI {
		goto cM
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = pJ
	if pJ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(b)+504))
	pK = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < pK {
		goto cN
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = pL
	if pL != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 0
	pM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if pM <= eI {
		goto cO
	}
	if eI <= pM>>1 {
		goto cO
	}
	pN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pN {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = pN + 1
h2:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eI + 1
	Ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(Ct+eI<<2))) = a4
	goto cD
hU:
	BX = m.Env.PyObject_GetAttr(m, eB, pu)
	a = m.M
	ak = BX
	goto hV
hW:
	BZ = m.G36
	if hB != BZ {
		goto h3
	}
	B0 = m.G36
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+44))
	B2 = m.T0[B1].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	dn = B2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dn
	if dn == 0 {
		cD = at
		goto n
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	eC = dn
	hD = Ca
	goto hY
h3:
	B3 = m.G35
	if hB == B3 {
		B4 = m.G35
		B5 = *(*int32)(unsafe.Add(a, uint32(B4)+44))
		B6 = m.T0[B5].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		dn = B6
		goto cP
	}
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[180])))
	B9 = m.Env.PyObject_Format(m, ak, B8)
	a = m.M
	dn = B9
	goto cP
hZ:
	Cc = m.G36
	if hE != Cc {
		goto h4
	}
	Cd = m.G36
	Ce = *(*int32)(unsafe.Add(a, uint32(Cd)+44))
	Cf = m.T0[Ce].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	do = Cf
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = do
	if do == 0 {
		cD = at
		goto n
	}
	eD = do
	goto h1
h4:
	Cg = m.G35
	if hE == Cg {
		Ch = m.G35
		Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+44))
		Cj = m.T0[Ci].(func(*base.Module, int32) int32)(m, L)
		a = m.M
		do = Cj
		goto cQ
	}
	Ck = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[180])))
	Cm = m.Env.PyObject_Format(m, L, Cl)
	a = m.M
	do = Cm
	goto cQ
cO:
	Cu = m.Env.PyList_Append(m, f, a4)
	a = m.M
	if Cu != -1 {
		goto cD
	}
	eK = 0
	eL = a4
	eM = 192
	eN = dg
	eO = aR
	goto aw
cE:
	Cw = m.Env.PyList_Append(m, f, L)
	a = m.M
	if Cw != -1 {
		E = L
		K = aF
		g = V
		F = D
		B = aR
		d = W
		S = aJ
		goto e
	}
	hH = 194
	goto cv
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pX
	p0 = m.G1
	if ey != 0 {
		goto h5
	}
	p1 = 30796
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = p0 + p1
	Cy = m.G25
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)))
	CA = m.Env.PyErr_Format(m, Cz, p0+60307, b+224)
	a = m.M
	aV = eP
	aW = 189
	aX = V
	aY = W
	goto d
h5:
	p1 = 125401
	goto h6
dR:
	CF = m.G5
	CG = m.G1
	if l1 == CF {
		goto cR
	}
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[196])))
	CI = m.G59
	if bD == CI {
		goto cR
	}
	if l1 != CH {
		goto h7
	}
cR:
	CJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(CJ)+28))
	if eQ != 0 {
		goto h8
	}
	p5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p5 + 20515
	CK = m.G15
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	CM = m.Env.PyErr_Format(m, CL, p5+77819, b+80)
	a = m.M
	b9 = 0
	ca = 215
	goto j
dS:
	p3 = 0
	p4 = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if p3 <= p4 {
		ro = p4
		goto dT
	}
	b9 = p3
	ca = 211
	goto j
cS:
	X = rl
	Y = 0
	Z = rm
	aa = rn
	goto b
h7:
	Dy = m.G35
	if bD == Dy {
		goto v
	}
	if p2&16777216 != 0 {
		goto v
	}
	Dz = m.G35
	DA = m.Env.PyType_IsSubtype(m, bD, Dz)
	a = m.M
	if DA != 0 {
		goto v
	}
	qs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	DB = m.G52
	if qs == DB {
		goto v
	}
	DC = m.G52
	DD = m.Env.PyType_IsSubtype(m, qs, DC)
	a = m.M
	if DD == 0 {
		goto h9
	}
v:
	DE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(DE)+28))
	if eW != 0 {
		goto ia
	}
	qt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qt + 20515
	DF = m.G15
	DG = *(*int32)(unsafe.Add(a, uint32(DF)))
	DH = m.Env.PyErr_Format(m, DG, qt+77819, b+16)
	a = m.M
	qu = 0
	a7 = qu
	a8 = qu
	a9 = 217
	goto g
h8:
	CN = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[197])))
	CO = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	p7 = *(*int32)(unsafe.Add(a, uint32(CO)+72))
	if p7 == 0 {
		goto ib
	}
	CP = m.T0[p7].(func(*base.Module, int32, int32) int32)(m, eQ, p6)
	a = m.M
	al = CP
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = al
	bv = 0
	a5 = 215
	if al == bv {
		aK = a5
		aL = bv
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	CR = m.G17
	if hN != CR {
		goto id
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p8 {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = p8 + 1
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = al
	b3 = al
ig:
	p9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < p9 {
		goto cT
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = qa
	if qa != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cT:
	C3 = m.G1
	dq = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if dq != 0 {
		goto ih
	}
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hO
	a7 = hO
	a8 = hO
	a9 = a5
	goto g
ib:
	CQ = m.Env.PyObject_GetAttr(m, eQ, p6)
	a = m.M
	al = CQ
	goto ic
id:
	CS = m.G36
	if hN != CS {
		goto ii
	}
	CT = m.G36
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+44))
	CV = m.T0[CU].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	dp = CV
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dp
	if dp == 0 {
		aK = a5
		aL = bv
		goto c
	}
	b3 = dp
	goto ig
ii:
	CW = m.G35
	if hN == CW {
		CX = m.G35
		CY = *(*int32)(unsafe.Add(a, uint32(CX)+44))
		CZ = m.T0[CY].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		dp = CZ
		goto cU
	}
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[180])))
	C2 = m.Env.PyObject_Format(m, al, C1)
	a = m.M
	dp = C2
	goto cU
ih:
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[180])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	C6 = m.G17
	if C5 != C6 {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dq
	eR = dq
ik:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(C7)+28))
	if eS != 0 {
		goto il
	}
	qb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = qb + 20515
	C8 = m.G15
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)))
	Da = m.Env.PyErr_Format(m, C9, qb+77819, b+96)
	a = m.M
	qc = 0
	X = qc
	Y = qc
	Z = a5
	aa = bv
	goto b
ij:
	hP = Fn9012(m, dq, C4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hP
	if hP == 0 {
		aK = a5
		aL = bv
		goto c
	}
	eR = hP
	goto ik
il:
	Db = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[181])))
	Dc = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(Dc)+72))
	if qe == 0 {
		goto im
	}
	Dd = m.T0[qe].(func(*base.Module, int32, int32) int32)(m, eS, qd)
	a = m.M
	am = Dd
in:
	if am == 0 {
		aK = a5
		aL = bv
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Df = m.G17
	if hQ != Df {
		goto io
	}
	qf = *(*int32)(unsafe.Add(a, uint32(am)))
	if qf <= 1073741823 {
		goto ip
	}
	aS = am
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b3
	qi = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eR
	qj = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aS
	Ds = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	Dt = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Du = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	hS = 25
	hT = 31
	hU = 2
	hV = 7
	qk = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	hW = Fn9029(m, b+436, 3, Ds+Dt+Du, qj<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qj)>>(uint(hU)%32))&hV|(qi<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qi)>>(uint(hU)%32))&hV)|(qk<<(uint(hS)%32)>>(uint(hT)%32)+int32(uint32(qk)>>(uint(hU)%32))&hV))
	a = m.M
	if hW == 0 {
		rl = aS
		rm = a5
		rn = bv
		goto cS
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ql {
		goto cV
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qm
	if qm != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+508))
	qn = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < qn {
		goto cW
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = qo
	if qo != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	qp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < qp {
		goto cX
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = qq
	if qq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cX:
	eV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eV != 0 {
		goto iq
	}
	a7 = 0
	a8 = hW
	a9 = a5
	goto g
im:
	De = m.Env.PyObject_GetAttr(m, eS, qd)
	a = m.M
	am = De
	goto in
cY:
	if 1073741823 < hR {
		aS = eU
		goto ax
	}
	qh = hR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qh
	if qh != 0 {
		aS = eU
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	aS = eU
	goto ax
io:
	Dg = m.G36
	if hQ != Dg {
		goto ir
	}
	Dh = m.G36
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+44))
	Dj = m.T0[Di].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	eT = Dj
cZ:
	if eT != 0 {
		goto is
	}
	X = 0
	Y = am
	Z = a5
	aa = bv
	goto b
ip:
	qg = qf + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = qg
	eU = am
	hR = qg
	goto cY
ir:
	Dk = m.G35
	if hQ == Dk {
		Dl = m.G35
		Dm = *(*int32)(unsafe.Add(a, uint32(Dl)+44))
		Dn = m.T0[Dm].(func(*base.Module, int32) int32)(m, am)
		a = m.M
		eT = Dn
		goto cZ
	}
	Do = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[180])))
	Dq = m.Env.PyObject_Format(m, am, Dp)
	a = m.M
	eT = Dq
	goto cZ
is:
	Dr = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = eT
	hR = Dr
	goto cY
iq:
	*(*int32)(unsafe.Add(a, uint32(eV)+16)) = hW
	Dv = m.G31
	qr = *(*int32)(unsafe.Add(a, uint32(Dv)))
	if 1073741823 < qr {
		goto it
	}
	Dw = m.G31
	*(*int32)(unsafe.Add(a, uint32(Dw))) = qr + 1
it:
	Dx = m.G31
	*(*int32)(unsafe.Add(a, uint32(eV)+20)) = Dx
	cb = eV
	cc = 0
	goto i
c0:
	X = 0
	Y = au
	Z = b4
	aa = bw
	goto b
c1:
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
h9:
	Eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(Eu)+87)))
	if Ev&24 == 0 {
		goto iu
	}
	Ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(Ew)+28))
	if e2 != 0 {
		goto iv
	}
	qT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qT + 20515
	Ex = m.G15
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)))
	Ez = m.Env.PyErr_Format(m, Ey, qT+77819, b+48)
	a = m.M
	qU = 0
	a7 = qU
	a8 = qU
	a9 = 219
	goto g
ia:
	DI = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[198])))
	DJ = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	qw = *(*int32)(unsafe.Add(a, uint32(DJ)+72))
	if qw == 0 {
		goto iw
	}
	DK = m.T0[qw].(func(*base.Module, int32, int32) int32)(m, eW, qv)
	a = m.M
	an = DK
ix:
	bw = 0
	b4 = 217
	if an == bw {
		aK = b4
		aL = bw
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(an)+4))
	DM = m.G17
	if hY != DM {
		goto iy
	}
	qx = *(*int32)(unsafe.Add(a, uint32(an)))
	if qx <= 1073741823 {
		goto iz
	}
	au = an
ay:
	DZ = m.G1
	eZ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if eZ == 0 {
		goto c0
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[180])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	D2 = m.G17
	if D1 == D2 {
		aT = eZ
		goto iA
	}
	qA = Fn9012(m, eZ, D0)
	a = m.M
	if qA == 0 {
		goto c0
	}
	aT = qA
iA:
	D3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(D3)+28))
	if e0 != 0 {
		goto iB
	}
	qB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qB + 20515
	D4 = m.G15
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_Format(m, D5, qB+77819, b+32)
	a = m.M
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iw:
	DL = m.Env.PyObject_GetAttr(m, eW, qv)
	a = m.M
	an = DL
	goto ix
c2:
	if 1073741823 < hZ {
		au = eY
		goto ay
	}
	qz = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = qz
	if qz != 0 {
		au = eY
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	au = eY
	goto ay
iy:
	DN = m.G36
	if hY != DN {
		goto iC
	}
	DO = m.G36
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+44))
	DQ = m.T0[DP].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	eX = DQ
c3:
	if eX != 0 {
		goto iD
	}
	X = an
	Y = 0
	Z = b4
	aa = bw
	goto b
iz:
	qy = qx + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = qy
	eY = an
	hZ = qy
	goto c2
iC:
	DR = m.G35
	if hY == DR {
		DS = m.G35
		DT = *(*int32)(unsafe.Add(a, uint32(DS)+44))
		DU = m.T0[DT].(func(*base.Module, int32) int32)(m, an)
		a = m.M
		eX = DU
		goto c3
	}
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[180])))
	DX = m.Env.PyObject_Format(m, an, DW)
	a = m.M
	eX = DX
	goto c3
iD:
	DY = *(*int32)(unsafe.Add(a, uint32(an)))
	eY = eX
	hZ = DY
	goto c2
iB:
	D7 = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[181])))
	D8 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(D8)+72))
	if qD == 0 {
		goto iE
	}
	D9 = m.T0[qD].(func(*base.Module, int32, int32) int32)(m, e0, qC)
	a = m.M
	ao = D9
iF:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ao
	if ao == 0 {
		goto c1
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Eb = m.G17
	if h0 != Eb {
		goto iG
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qE {
		goto iH
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = qE + 1
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ao
	e1 = ao
iI:
	qF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qF {
		goto c4
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qG
	if qG != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = au
	qH = *(*int32)(unsafe.Add(a, uint32(au)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aT
	qI = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = e1
	En = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	Eo = *(*int32)(unsafe.Add(a, uint32(au)+8))
	Ep = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	h1 = 25
	h2 = 31
	h3 = 2
	h4 = 7
	qJ = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	qK = Fn9029(m, b+436, 3, En+Eo+Ep, qI<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qI)>>(uint(h3)%32))&h4|(qH<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qH)>>(uint(h3)%32))&h4)|(qJ<<(uint(h1)%32)>>(uint(h2)%32)+int32(uint32(qJ)>>(uint(h3)%32))&h4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = qK
	if qK != 0 {
		goto iJ
	}
	X = aT
	Y = au
	Z = b4
	aa = bw
	goto b
iE:
	Ea = m.Env.PyObject_GetAttr(m, e0, qC)
	a = m.M
	ao = Ea
	goto iF
iG:
	Ec = m.G36
	if h0 != Ec {
		goto iK
	}
	Ed = m.G36
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+44))
	Ef = m.T0[Ee].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	dr = Ef
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dr
	if dr == 0 {
		goto c1
	}
	e1 = dr
	goto iI
iK:
	Eg = m.G35
	if h0 == Eg {
		Eh = m.G35
		Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+44))
		Ej = m.T0[Ei].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		dr = Ej
		goto c5
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[180])))
	Em = m.Env.PyObject_Format(m, ao, El)
	a = m.M
	dr = Em
	goto c5
iJ:
	qL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qL {
		goto c6
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qM
	if qM != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
c6:
	qN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qN {
		goto c7
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qO
	if qO != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
c7:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	qP = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < qP {
		goto c8
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = qQ
	if qQ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c8:
	ds = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ds
	if ds == 0 {
		qR = 0
		X = qR
		Y = qR
		Z = b4
		aa = bw
		goto b
	}
	Eq = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(ds)+16)) = Eq
	Er = m.G31
	qS = *(*int32)(unsafe.Add(a, uint32(Er)))
	if 1073741823 < qS {
		goto iL
	}
	Es = m.G31
	*(*int32)(unsafe.Add(a, uint32(Es))) = qS + 1
iL:
	Et = m.G31
	*(*int32)(unsafe.Add(a, uint32(ds)+20)) = Et
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = h6
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h6
	cb = ds
	cc = h6
	goto i
iu:
	ri = 0
	rj = 220
	ik = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if ik != 0 {
		goto iM
	}
	a7 = ri
	a8 = 0
	a9 = rj
	goto g
iv:
	EA = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[199])))
	EB = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(EB)+72))
	if qW == 0 {
		goto iN
	}
	EC = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, e2, qV)
	a = m.M
	ap = EC
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ap
	bx = 0
	a6 = 219
	if ap == bx {
		aK = a6
		aL = bx
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	EE = m.G17
	if h7 != EE {
		goto iP
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < h8 {
		qY = h8
		goto iQ
	}
	qX = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qX
	qY = qX
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ap
	b5 = ap
	h9 = qY
iR:
	if 1073741823 < h9 {
		goto c9
	}
	qZ = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = qZ
	if qZ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	ER = m.G1
	du = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if du != 0 {
		goto iS
	}
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ia
	a7 = ia
	a8 = ia
	a9 = a6
	goto g
iN:
	ED = m.Env.PyObject_GetAttr(m, e2, qV)
	a = m.M
	ap = ED
	goto iO
iP:
	EF = m.G36
	if h7 != EF {
		goto iT
	}
	EG = m.G36
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+44))
	EI = m.T0[EH].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	dt = EI
da:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dt
	if dt == 0 {
		aK = a6
		aL = bx
		goto c
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b5 = dt
	h9 = EQ
	goto iR
iT:
	EJ = m.G35
	if h7 == EJ {
		EK = m.G35
		EL = *(*int32)(unsafe.Add(a, uint32(EK)+44))
		EM = m.T0[EL].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		dt = EM
		goto da
	}
	EN = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(EN)+uint32(_consts[180])))
	EP = m.Env.PyObject_Format(m, ap, EO)
	a = m.M
	dt = EP
	goto da
iS:
	ES = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[180])))
	ET = *(*int32)(unsafe.Add(a, uint32(du)+4))
	EU = m.G17
	if ET != EU {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = du
	b6 = du
iV:
	EV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(EV)+28))
	if e3 != 0 {
		goto iW
	}
	q0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q0 + 20515
	EW = m.G15
	EX = *(*int32)(unsafe.Add(a, uint32(EW)))
	EY = m.Env.PyErr_Format(m, EX, q0+77819, b+64)
	a = m.M
	q1 = 0
	X = q1
	Y = q1
	Z = a6
	aa = bx
	goto b
iU:
	ib = Fn9012(m, du, ES)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ib
	if ib == 0 {
		aK = a6
		aL = bx
		goto c
	}
	b6 = ib
	goto iV
iW:
	EZ = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[181])))
	E0 = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(E0)+72))
	if q3 == 0 {
		goto iX
	}
	E1 = m.T0[q3].(func(*base.Module, int32, int32) int32)(m, e3, q2)
	a = m.M
	aq = E1
iY:
	if aq == 0 {
		aK = a6
		aL = bx
		goto c
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	E3 = m.G17
	if ic != E3 {
		goto iZ
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if q4 <= 1073741823 {
		goto i0
	}
	aU = aq
az:
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	q7 = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	q8 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = aU
	Fg = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Fh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	Fi = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ie = 25
	ig = 31
	ih = 2
	ii = 7
	q9 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ij = Fn9029(m, b+436, 3, Fg+Fh+Fi, q8<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q8)>>(uint(ih)%32))&ii|(q7<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q7)>>(uint(ih)%32))&ii)|(q9<<(uint(ie)%32)>>(uint(ig)%32)+int32(uint32(q9)>>(uint(ih)%32))&ii))
	a = m.M
	if ij != 0 {
		goto i1
	}
	X = 0
	Y = aU
	Z = a6
	aa = bx
	goto b
iX:
	E2 = m.Env.PyObject_GetAttr(m, e3, q2)
	a = m.M
	aq = E2
	goto iY
db:
	if 1073741823 < id {
		aU = e5
		goto az
	}
	q6 = id + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q6
	if q6 != 0 {
		aU = e5
		goto az
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aU = e5
	goto az
iZ:
	E4 = m.G36
	if ic != E4 {
		goto i2
	}
	E5 = m.G36
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)+44))
	E7 = m.T0[E6].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	e4 = E7
dc:
	if e4 == 0 {
		rl = aq
		rm = a6
		rn = bx
		goto cS
	}
	Ff = *(*int32)(unsafe.Add(a, uint32(aq)))
	e5 = e4
	id = Ff
	goto db
i0:
	q5 = q4 + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = q5
	e5 = aq
	id = q5
	goto db
i2:
	E8 = m.G35
	if ic == E8 {
		E9 = m.G35
		Fa = *(*int32)(unsafe.Add(a, uint32(E9)+44))
		Fb = m.T0[Fa].(func(*base.Module, int32) int32)(m, aq)
		a = m.M
		e4 = Fb
		goto dc
	}
	Fc = m.G1
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[180])))
	Fe = m.Env.PyObject_Format(m, aq, Fd)
	a = m.M
	e4 = Fe
	goto dc
i1:
	ra = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < ra {
		goto dd
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rb
	if rb != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rc {
		goto de
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rd
	if rd != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = 0
	re = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < re {
		goto df
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = rf
	if rf != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	e6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e6 == 0 {
		rg = 0
		X = ij
		Y = rg
		Z = a6
		aa = rg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e6)+16)) = ij
	Fj = m.G31
	rh = *(*int32)(unsafe.Add(a, uint32(Fj)))
	if 1073741823 < rh {
		goto i3
	}
	Fk = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fk))) = rh + 1
i3:
	Fl = m.G31
	*(*int32)(unsafe.Add(a, uint32(e6)+20)) = Fl
	cb = e6
	cc = 0
	goto i
iM:
	e7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e7 == 0 {
		a7 = ri
		a8 = ik
		a9 = rj
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = ik
	Fm = m.G31
	rk = *(*int32)(unsafe.Add(a, uint32(Fm)))
	if 1073741823 < rk {
		goto i4
	}
	Fn = m.G31
	*(*int32)(unsafe.Add(a, uint32(Fn))) = rk + 1
i4:
	Fo = m.G31
	*(*int32)(unsafe.Add(a, uint32(e7)+20)) = Fo
	cb = e7
	cc = 0
	goto i
dU:
	Fs = m.G1
	e8 = 0
	by = 213
	e9 = m.Env.PyObject_Str(m, h)
	a = m.M
	if e9 == e8 {
		aK = by
		aL = e8
		goto c
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[180])))
	Fu = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	Fv = m.G17
	if Fu != Fv {
		goto i5
	}
	av = e9
i6:
	Fw = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[185])))
	Fx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(Fx)+72))
	if rt == 0 {
		goto i7
	}
	Fy = m.T0[rt].(func(*base.Module, int32, int32) int32)(m, j, rs)
	a = m.M
	bz = Fy
i8:
	if bz != 0 {
		goto i9
	}
	X = 0
	Y = av
	Z = by
	aa = e8
	goto b
i5:
	rr = Fn9012(m, e9, Ft)
	a = m.M
	if rr == 0 {
		aK = by
		aL = e8
		goto c
	}
	av = rr
	goto i6
i7:
	Fz = m.Env.PyObject_GetAttr(m, j, rs)
	a = m.M
	bz = Fz
	goto i8
i9:
	ru = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[200])))
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[201])))
	if rv < 1 {
		goto dg
	}
	FA = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if FA != 32 {
		goto dg
	}
	rw = m.G1
	rx = rv + -1
	*(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[201]))) = rx
	b7 = *(*int32)(unsafe.Add(a, uint32(rw+978756+rx<<2)+1908))
	fK = 0
	*(*int64)(unsafe.Add(a, uint32(b7)+24)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = fK
	*(*int64)(unsafe.Add(a, uint32(b7))) = fK
	FB = m.Env.PyObject_Init(m, b7, fa)
	a = m.M
	m.Env.PyObject_GC_Track(m, b7)
	a = m.M
	bA = b7
ja:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = c
	rC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rC {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = rC + 1
jb:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = l1
	rD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rD {
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = rD + 1
jc:
	FD = m.G2
	dv = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[202])))
	FF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[203])))
	FG = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[204])))
	FH = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[205])))
	FI = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[206])))
	cE = Fn9031(m, FE, FD+5541, FF, bA, FG, FH, FI)
	a = m.M
	if cE == 0 {
		dw = bA
		goto aA
	}
	rE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rE {
		goto dh
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = rF
	if rF != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cE
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = im
	cF = Fn8871(m, bz, b+452, -2147483647, im)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cF
	if cF == 0 {
		r4 = bz
		r5 = av
		r6 = by
		r7 = 0
		r8 = im
		goto aN
	}
	rL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < rL {
		goto di
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = rM
	if rM != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
di:
	rN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rN {
		goto dj
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rO
	if rO != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
dj:
	FJ = m.G1
	dx = m.Env.PyObject_Str(m, cF)
	a = m.M
	if dx != 0 {
		goto jd
	}
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rP
	a7 = rP
	a8 = av
	a9 = by
	goto g
aA:
	rG = 213
	rH = m.G1
	Fn8873(m, rH+32876, rG, rH+775)
	a = m.M
	rI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < rI {
		goto dk
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = rJ
	if rJ != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
dk:
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = rK
	X = bz
	Y = av
	Z = rG
	aa = rK
	goto b
dg:
	FC = *(*int32)(unsafe.Add(a, uint32(fa)+152))
	ry = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, fa, 0)
	a = m.M
	if ry != 0 {
		bA = ry
		goto ja
	}
	rz = m.G5
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < rA {
		dw = rz
		goto aA
	}
	rB = m.G5
	*(*int32)(unsafe.Add(a, uint32(rB))) = rA + 1
	dw = rB
	goto aA
jd:
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[180])))
	FL = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	FM = m.G17
	if FL != FM {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dx
	b8 = dx
jf:
	rQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < rQ {
		goto dl
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = rR
	if rR != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
dl:
	rS = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = FN
	FO = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = FO
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = av
	rT = *(*int32)(unsafe.Add(a, uint32(av)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b8
	FP = *(*int32)(unsafe.Add(a, uint32(av)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	io = 2
	rU = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	rV = 25
	rW = 31
	rX = 7
	ip = Fn9029(m, b+480, 4, FP+FQ+io, rU<<(uint(rV)%32)>>(uint(rW)%32)+int32(uint32(rU)>>(uint(io)%32))&rX|(rT<<(uint(rV)%32)>>(uint(rW)%32)+int32(uint32(rT)>>(uint(io)%32))&rX))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ip
	if ip == 0 {
		b9 = av
		ca = by
		goto j
	}
	rY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < rY {
		goto dm
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rZ
	if rZ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
dm:
	r0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < r0 {
		goto dn
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = r1
	if r1 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dn:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dy
	if dy != 0 {
		goto dP
	}
	b9 = 0
	ca = by
	goto j
je:
	in = Fn9012(m, dx, FK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = in
	if in == 0 {
		b9 = av
		ca = by
		goto j
	}
	b8 = in
	goto jf
}
