//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p34"
	"unsafe"
)

func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jr, b, b9, js, ca, cb, cT, cc, cU, cd, cV, ce, cW, cf, jt, ju int32
	var cX, jv, cY, jw, cZ, bs, c0, jx, c1, jy, c2, bt, jz, cg, jA, ch int32
	var bu, c3, c4, bv, c5, ci, cj, ck, c6, cl, c7, jB, c8, jC, c9, cm int32
	var jD, da, jE, db, aO, jF, dc, dd, jG, jH, jI, r, A, T, de, e int32
	var df, dg, dh, jJ, cn, jK, aP, di, dj, jL, jM, jN, dk, H, jO, jP int32
	var co, cp, dl, dm, dn, do, dp, ax, Z, dq, jQ, jR, aa, dr, d, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, bw, dB, dC, jS, dD, jT, cq, jU int32
	var aQ, dE, dF, jV, jW, jX, jY, jZ, dG, I, j0, j1, cr, cs, dH, dI int32
	var dJ, dK, dL, aR, ay, dM, dN, dO, dP, dQ, dR, dS, j2, j3, dT, j4 int32
	var dU, j5, c, j6, j7, dV, j8, dW, j9, ka, ct, kb, kc, dX, kd, dY int32
	var ke, f, kf, dZ, kg, d0, kh, ki, s, d1, d2, kj, kk, kl, km, d3 int32
	var d4, d5, d6, d7, kn, d8, ko, d9, kp, kq, t, kr, ks, kt, ku, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, kv, kw, ej, q, ek, el, kx, ky int32
	var kz, kA, em, en, eo, ep, eq, er, cu, kB, kC, B, es, et, eu, kD int32
	var kE, kF, kG, ev, ew, ex, ey, ez, eA, cv, kH, kI, C, eB, eC, kJ int32
	var kK, kL, kM, eD, eE, eF, eG, eH, eI, cw, kN, kO, D, eJ, eK, eL int32
	var kP, kQ, kR, kS, eM, eN, eO, eP, eQ, eR, bx, kT, kU, E, eS, eT int32
	var kV, kW, kX, kY, eU, eV, eW, eX, eY, eZ, kZ, k0, U, k1, k2, cx int32
	var cy, e0, e1, e2, e3, e4, aS, cz, e5, e6, e7, e8, e9, fa, k3, k4 int32
	var aT, cA, fb, k5, k6, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, h int32
	var fm, cB, k7, k8, V, fn, fo, k9, fp, la, fq, lb, lc, J, cC, fr int32
	var fs, ft, ld, fu, le, fv, lf, lg, ab, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, fF, lh, li, aU, fG, fH, lj, lk, fI, fJ, fK, fL, fM, fN int32
	var ll, lm, ln, lo, fO, fP, fQ, lp, lq, F, lr, fR, ls, fS, lt, lu int32
	var ac, fT, fU, lv, fV, lw, fW, lx, ly, az, lz, lA, cD, cE, fX, fY int32
	var fZ, f0, aV, f1, cF, f2, lB, lC, G, f3, f4, f5, f6, f7, f8, f9 int32
	var lD, lE, cG, ga, gb, gc, lF, gd, cH, lG, lH, i, ge, gf, lI, gg int32
	var lJ, gh, lK, lL, ad, gi, gj, gk, gl, gm, lM, lN, aW, gn, lO, lP int32
	var gp, gq, gr, gs, gt, lQ, gu, lR, gv, lS, lT, ae, gw, aA, gx, gy int32
	var lU, lV, af, gz, gA, lW, gB, lX, gC, lY, lZ, ag, gD, gE, gF, gG int32
	var gH, gI, gJ, l4, l5, aX, gK, l6, l7, gL, gM, gN, gO, gP, gQ, l8 int32
	var gR, l9, gS, ma, mb, aB, mc, md, g, gT, gU, gV, gW, gX, gY, me int32
	var mf, ah, gZ, g0, mg, g1, mh, g2, mi, mj, ai, g3, g4, g5, g6, g7 int32
	var g8, mk, ml, aY, g9, mm, mn, ha, hb, hc, hd, he, mo, hf, mp, hg int32
	var mq, mr, aj, hh, hi, hj, ak, ms, hk, mt, hl, mu, mv, al, hm, hn int32
	var ho, hp, hq, hr, hs, mw, mx, aZ, ht, my, mz, hu, hv, hw, hx, hy int32
	var mA, mB, mC, mD, hz, hA, hB, hC, mE, mF, am, hD, hE, mG, hF, mH int32
	var hG, mI, mJ, an, hH, hI, hJ, hK, hL, hM, hN, hO, hP, mK, mL, a0 int32
	var mM, mN, by, hQ, hR, hS, hT, hU, hV, mO, hW, mP, hX, mQ, mR, W int32
	var mS, hY, mT, hZ, mU, mV, ao, h0, h1, h2, h3, h4, h5, h6, mW, mX int32
	var a1, mY, mZ, bz, h7, h8, h9, ia, ib, ic, id, m0, m1, a2, m2, m3 int32
	var bA, ie, ig, ih, ii, ij, ik, il, m4, m5, a3, im, in, io, ip, iq int32
	var ir, cI, is, it, iu, iv, iw, m6, ix, bB, bC, bD, iy, iz, u, v int32
	var w, x, y, z, iA, iB, bE, bF, bG, bH, bI, bJ, bK, iC, bL, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, cJ, iL, iM, iN, iO, cK, cL, cM, cN int32
	var cO, a4, cP, cQ, cR, cS, iP, iQ, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, iR, iS, a5, a6, a7, a8, a9, ba, bb, bc, K, L, N, O, P int32
	var Q, R, S, iT, iU, bd, be, bf, bg, bh, bi, bj, aC, aD, aE, aF int32
	var aG, aH, aI, iV, iW, iX, j, k, l, n, o, p, iY, X, ap, aq int32
	var ar, as, at, m7, bk, aJ, aK, aL, bl, aM, aN, iZ, bm, bn, bo, bp int32
	var bq, bV, bW, bX, bY, bZ, i0, i1, Y, au, av, aw, i2, i3, i4, i5 int32
	var i6, i7, b0, i8, i9, b1, ja, jb, b2, jc, jd, b3, je, jf, jg, b4 int32
	var m8, m9, na, b5, jh, ji, b6, jj, jk, b7, jl, jm, b8, jn, jo, jp int32
	var br int32
	var jq, nb, nc int64
	_, _, _ = jF, jI, na
	jr = m.G0
	b = jr - 112
	m.G0 = b
	jq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jq
	b9 = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = js
	nb = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nc
	if l3 == 0 {
		goto E
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca < 0 {
		goto o
	}
	if ca == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 66724
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO + 30434
	jF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bD
	}
	dc = aO + 6331
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc
	if l2 < 2 {
		goto bF
	}
	dd = 4
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	jG = m.G10
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_Format(m, jH, aO+123345, b)
	a = m.M
h:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 == 0 {
		goto p
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jj {
		goto p
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jk
	if jk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
p:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b7 == 0 {
		goto q
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jl {
		goto q
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jm
	if jm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b8 == 0 {
		goto r
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jn {
		goto r
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo
	if jo != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
r:
	jp = m.G1
	Fn388(m, jp+66705, 2600, jp+2422)
	a = m.M
	br = 0
i:
	m.G0 = b + 112
	return br
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b5 == 0 {
		goto h
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jh {
		goto h
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ji
	if ji != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b4 + 66724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4 + 30434
	m8 = m.G10
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, b4+123345, b+32)
	a = m.M
	goto o
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = de + 1
bH:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = df + 1
bI:
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dg + 1
bJ:
	dh = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[4])))
	jK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, cn, jK)
	a = m.M
	if aP == 0 {
		goto bK
	}
	di = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < di {
		H = aP
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = di + 1
	H = aP
K:
	jO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jP = m.G43
	if jO == jP {
		goto bL
	}
	dp = b + 68
	ax = H
	Z = 0
	dq = -2147483647
bM:
	jQ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	jR = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[5])))
	if aa == 0 {
		dz = ax
		dA = Z
		goto bN
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dr + 1
bO:
	d = m.Env.PyObject_Vectorcall(m, ax, dp, dq, aa)
	a = m.M
	if Z == 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ds {
		goto s
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dt
	if dt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	du = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < du {
		goto L
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dv
	if dv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dw {
		goto M
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dx
	if dx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	if d != 0 {
		goto bP
	}
	dy = 0
	dz = dy
	dA = dy
bN:
	bw = 0
	cK = bw
	cL = r
	cM = A
	cN = dz
	cO = bw
	a4 = dA
	cP = T
	cQ = 2605
	cR = bw
	cS = bw
bQ:
	if a4 == 0 {
		goto t
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iP {
		goto t
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iQ
	if iQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	if cN == 0 {
		a5 = cK
		a6 = cL
		a7 = cM
		a8 = cO
		a9 = cP
		ba = cQ
		bb = cR
		bc = cS
		goto u
	}
	bM = cK
	bN = cL
	bO = cM
	bP = cN
	bQ = cO
	bR = cP
	bS = cQ
	bT = cR
	bU = cS
bR:
	iR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iR {
		a5 = bM
		a6 = bN
		a7 = bO
		a8 = bQ
		a9 = bR
		ba = bS
		bb = bT
		bc = bU
		goto u
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iS
	if iS != 0 {
		a5 = bM
		a6 = bN
		a7 = bO
		a8 = bQ
		a9 = bR
		ba = bS
		bb = bT
		bc = bU
		goto u
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a5 = bM
	a6 = bN
	a7 = bO
	a8 = bQ
	a9 = bR
	ba = bS
	bb = bT
	bc = bU
u:
	if bb == 0 {
		bd = a5
		be = a6
		bf = a7
		bg = a8
		bh = a9
		bi = ba
		bj = bc
		goto v
	}
	K = a5
	L = a6
	N = a7
	O = a8
	P = a9
	Q = ba
	R = bb
	S = bc
d:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		bd = K
		be = L
		bf = N
		bg = O
		bh = P
		bi = Q
		bj = S
		goto v
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		bd = K
		be = L
		bf = N
		bg = O
		bh = P
		bi = Q
		bj = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bd = K
	be = L
	bf = N
	bg = O
	bh = P
	bi = Q
	bj = S
v:
	if bj == 0 {
		j = bd
		k = be
		l = bf
		n = bg
		o = bh
		p = bi
		goto a
	}
	aC = bd
	aD = be
	aE = bf
	aF = bg
	aG = bh
	aH = bi
	aI = bj
w:
	iV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iV {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		goto a
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iW
	if iW != 0 {
		j = aC
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	j = aC
	k = aD
	l = aE
	n = aF
	o = aG
	p = aH
a:
	iY = m.G1
	Fn388(m, iY+66705, p, iY+2422)
	a = m.M
	X = j
	ap = 0
	aq = k
	ar = l
	as = n
	at = o
f:
	if X == 0 {
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		goto x
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(X)))
	bk = X
	aJ = ap
	aK = aq
	aL = ar
	bl = m7
	aM = as
	aN = at
y:
	if 1073741823 < bl {
		bm = aJ
		bn = aK
		bo = aL
		bp = aM
		bq = aN
		goto x
	}
	iZ = bl + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iZ
	if iZ != 0 {
		bm = aJ
		bn = aK
		bo = aL
		bp = aM
		bq = aN
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bm = aJ
	bn = aK
	bo = aL
	bp = aM
	bq = aN
x:
	if bp == 0 {
		Y = bm
		au = bn
		av = bo
		aw = bq
		goto j
	}
	bV = bm
	bW = bn
	bX = bo
	bY = bp
	bZ = bq
bS:
	i0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < i0 {
		Y = bV
		au = bW
		av = bX
		aw = bZ
		goto j
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = i1
	if i1 != 0 {
		Y = bV
		au = bW
		av = bX
		aw = bZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	Y = bV
	au = bW
	av = bX
	aw = bZ
j:
	i2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i2 {
		goto N
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i3
	if i3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	i4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i4 {
		goto O
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i5
	if i5 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
O:
	i6 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i6 {
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i7
	if i7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 == 0 {
		goto z
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i8 {
		goto z
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i9
	if i9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
z:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b1 == 0 {
		goto A
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ja {
		goto A
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb
	if jb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
A:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b2 == 0 {
		goto B
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jc {
		goto B
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jd
	if jd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
B:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b3 == 0 {
		br = Y
		goto i
	}
	je = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < je {
		br = Y
		goto i
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jf
	if jf != 0 {
		br = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	br = Y
	goto i
E:
	ch = 0
	switch l2 + -2 {
	case 0:
		ci = ch
		cj = ch
		goto Q
	case 1:
		c4 = ch
		goto R
	case 2:
		goto bT
	default:
		goto bC
	}
F:
	cf = 0
	jt = m.G1
	ju = Fn524(m, l3, l1+l2<<2, b+64, cf, b+96, l2, ca, jt+66724, cf)
	a = m.M
	if ju < cf {
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cX != 0 {
		bs = cX
		goto bU
	}
	jv = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < cY {
		goto bV
	}
	jw = m.G5
	*(*int32)(unsafe.Add(a, uint32(jw))) = cY + 1
bV:
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	bs = cZ
bU:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c0 != 0 {
		bt = c0
		goto bW
	}
	jx = m.G5
	c1 = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < c1 {
		goto bX
	}
	jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(jy))) = c1 + 1
bX:
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	bt = c2
bW:
	if 1 < uint32(l2) {
		r = bs
		A = bt
		goto e
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jz == 0 {
		jg = l2
		goto J
	}
	cg = l2 + 1
	if cg == 2 {
		r = bs
		A = bt
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b+96+cg<<2)))
	if jA == 0 {
		jg = cg
		goto J
	}
	r = bs
	A = bt
	goto e
G:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cW + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ce
	goto F
H:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cV {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cV + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	goto G
I:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < cU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = cU + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	goto H
bB:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < cT {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = cT + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	goto I
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < c6 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = c6 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < c7 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = c7 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	if ci != 0 {
		cm = ci
		goto b4
	}
	jB = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < c8 {
		goto b5
	}
	jC = m.G5
	*(*int32)(unsafe.Add(a, uint32(jC))) = c8 + 1
b5:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	cm = c9
b4:
	if cj != 0 {
		r = cm
		A = cj
		goto e
	}
	jD = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < da {
		goto b6
	}
	jE = m.G5
	*(*int32)(unsafe.Add(a, uint32(jE))) = da + 1
b6:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	r = cm
	A = db
	goto e
R:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c5 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c5 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	ci = bv
	cj = c4
	goto Q
bT:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < c3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = c3 + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu
	c4 = bu
	goto R
bD:
	dc = aO + 7301
	goto bE
bF:
	dd = 2
	goto bG
S:
	iX = 0
	j = iX
	k = r
	l = A
	n = iX
	o = T
	p = 2605
	goto a
bK:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto b9
	}
	jL = m.G11
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, dj, jM)
	a = m.M
	if jN == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dk = Fn410(m, cn)
	a = m.M
	if dk == 0 {
		goto S
	}
	H = dk
	goto K
bL:
	co = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dl {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dl + 1
ca:
	dm = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dm + 1
cb:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto T
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	dp = b + 64
	ax = co
	Z = cp
	dq = 2
	goto bM
bP:
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto U
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	jS = m.G5
	if A != jS {
		c = A
		goto cc
	}
	dD = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[3])))
	cq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[6])))
	jU = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jT, cq, jU)
	a = m.M
	if aQ == 0 {
		goto cd
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dE {
		I = aQ
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dE + 1
	I = aQ
V:
	j0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j1 = m.G43
	if j0 == j1 {
		goto ce
	}
	dL = b + 68
	aR = I
	ay = 0
	dM = -2147483648
cf:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	dO = Fn399(m, aR, dL, dM)
	a = m.M
	if ay == dN {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
C:
	dR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dR {
		goto W
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dS
	if dS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
W:
	j2 = m.G5
	if dO == 0 {
		cJ = j2
		goto D
	}
	j3 = m.G5
	dT = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < dT {
		goto X
	}
	j4 = m.G5
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = dU
	if dU != 0 {
		goto X
	}
	j5 = m.G5
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
X:
	c = dO
cc:
	j6 = m.G5
	if r != j6 {
		f = r
		goto Y
	}
	j7 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[7])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dW == 0 {
		goto cg
	}
	j9 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	ct = j9
ch:
	kb = m.G5
	if ct != 0 {
		goto ci
	}
	iL = kb
	iM = c
	iN = 2610
cj:
	iO = 0
	j = iO
	k = iL
	l = iM
	n = iO
	o = d
	p = iN
	goto a
D:
	iL = r
	iM = cJ
	iN = 2608
	goto cj
cd:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto ck
	}
	jV = m.G11
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.G5
	jY = m.Env.PyErr_GivenExceptionMatches(m, dF, jW)
	a = m.M
	if jY == 0 {
		cJ = jX
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	jZ = m.G5
	dG = Fn410(m, cq)
	a = m.M
	if dG == 0 {
		cJ = jZ
		goto D
	}
	I = dG
	goto V
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dH {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dH + 1
cl:
	dI = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dI {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dI + 1
cm:
	dJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dJ {
		goto Z
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dK
	if dK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	dL = b + 64
	aR = cr
	ay = cs
	dM = 1
	goto cf
Y:
	kf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[8])))
	kg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if d0 == 0 {
		goto cn
	}
	kh = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, e, dZ)
	a = m.M
	s = kh
co:
	d1 = 2612
	d2 = 0
	if s != 0 {
		goto cp
	}
	j = 0
	k = f
	l = c
	n = d2
	o = d
	p = d1
	goto a
cg:
	ka = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	ct = ka
	goto ch
ci:
	kc = m.G5
	dX = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < dX {
		goto aa
	}
	kd = m.G5
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = dY
	if dY != 0 {
		goto aa
	}
	ke = m.G5
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
aa:
	f = ct
	goto Y
cn:
	ki = m.Env.PyObject_GetAttr(m, e, dZ)
	a = m.M
	s = ki
	goto co
cp:
	kj = m.G31
	if s == kj {
		goto ab
	}
	kk = m.G30
	if s == kk {
		goto ab
	}
	kl = m.G5
	if s != kl {
		goto cq
	}
ab:
	km = m.G31
	d5 = base.B2i32(s == km)
cr:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d6 {
		goto ac
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if d5 != 0 {
		goto ad
	}
	kn = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[8])))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if d9 == 0 {
		goto cs
	}
	kp = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, d, d8)
	a = m.M
	t = kp
ct:
	if t != 0 {
		goto cu
	}
	j = 0
	k = f
	l = c
	n = d2
	o = d
	p = d1
	goto a
ae:
	iJ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iJ {
		goto af
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iK
	if iK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
af:
	cK = iC
	cL = f
	cM = c
	cN = iD
	cO = iI
	a4 = iE
	cP = d
	cQ = iF
	cR = iG
	cS = iH
	goto bQ
k:
	iC = bE
	bL = bF
	iD = bG
	iE = bH
	iF = bI
	iG = bJ
	iH = 0
	iI = bK
	goto ae
ag:
	iB = 0
	bE = h
	bF = V
	bG = iB
	bH = iB
	bI = cC
	bJ = J
	bK = fs
	goto k
ah:
	j = h
	k = f
	l = c
	n = 0
	o = d
	p = 2629
	goto a
b:
	iA = 0
	bE = v
	bF = w
	bG = iA
	bH = x
	bI = y
	bJ = iA
	bK = z
	goto k
c:
	j = g
	k = f
	l = c
	n = i
	o = d
	p = u
	goto a
ai:
	aC = g
	aD = f
	aE = c
	aF = i
	aG = d
	aH = iy
	aI = iz
	goto w
l:
	K = g
	L = f
	N = c
	O = i
	P = d
	Q = bB
	R = bC
	S = bD
	goto d
aj:
	aC = g
	aD = f
	aE = c
	aF = i
	aG = d
	aH = ix
	aI = c
	goto w
ak:
	m6 = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = g
	aJ = iw
	aK = f
	aL = c
	bl = m6
	aM = i
	aN = d
	goto y
al:
	u = 2644
	goto c
am:
	bB = 2644
	bC = iv
	bD = 0
	goto l
an:
	v = g
	w = c
	x = 0
	y = iu
	z = i
	goto b
ao:
	bk = cI
	aJ = cI
	aK = f
	aL = c
	bl = is
	aM = it
	aN = d
	goto y
ap:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fm + 1
cv:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	V = m.Env.PyObject_VectorcallMethod(m, k8, b+64, int32(-2147483647), cB)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fn {
		goto aq
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fo
	if fo != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if V != 0 {
		goto cw
	}
	j = h
	k = f
	l = c
	n = cB
	o = d
	p = 2624
	goto a
ad:
	ei = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ei {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ei + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ej = 0
	q = m.Env.PyObject_VectorcallMethod(m, kw, b+64, int32(-2147483645), ej)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if q != 0 {
		goto cy
	}
	j = 0
	k = f
	l = c
	n = ej
	o = d
	p = 2613
	goto a
as:
	eh = 0
	v = ef
	w = eg
	x = eh
	y = 2612
	z = eh
	goto b
cq:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if d4 < d3 {
		ef = d3
		eg = s
		goto as
	}
	d5 = d4
	goto cr
cs:
	kq = m.Env.PyObject_GetAttr(m, d, d8)
	a = m.M
	t = kq
	goto ct
cu:
	kr = m.G31
	if t == kr {
		goto at
	}
	ks = m.G30
	if t == ks {
		goto at
	}
	kt = m.G5
	if t != kt {
		goto cz
	}
at:
	ku = m.G31
	ec = base.B2i32(t == ku)
cA:
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if ec != 0 {
		goto ad
	}
	h = 0
	goto ap
cz:
	ea = 0
	eb = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if eb < ea {
		ef = ea
		eg = t
		goto as
	}
	ec = eb
	goto cA
cy:
	kx = m.G31
	if q == kx {
		goto av
	}
	ky = m.G30
	if q == ky {
		goto av
	}
	kz = m.G5
	if q != kz {
		goto cB
	}
av:
	kA = m.G31
	eo = base.B2i32(q == kA)
cC:
	if eo == 0 {
		goto cD
	}
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if ep <= 1073741823 {
		goto cE
	}
	Y = q
	au = f
	av = c
	aw = d
	goto j
cB:
	em = 0
	en = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if em <= en {
		eo = en
		goto cC
	}
	j = q
	k = f
	l = c
	n = em
	o = d
	p = 2614
	goto a
cD:
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = er + 1
cF:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, kC, b+64, int32(-2147483647), cu)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto aw
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = et
	if et != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	eu = 2617
	if B == 0 {
		j = q
		k = f
		l = c
		n = cu
		o = d
		p = eu
		goto a
	}
	kD = m.G31
	if B == kD {
		goto ax
	}
	kE = m.G30
	if B == kE {
		goto ax
	}
	kF = m.G5
	if B != kF {
		goto cG
	}
ax:
	kG = m.G31
	ex = base.B2i32(B == kG)
cH:
	ey = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ey {
		goto ay
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ez
	if ez != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	if ex != 0 {
		goto cI
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eA {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eA + 1
cJ:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, kI, b+64, int32(-2147483647), cv)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto az
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	if C == 0 {
		j = q
		k = f
		l = c
		n = cv
		o = d
		p = eu
		goto a
	}
	kJ = m.G31
	if C == kJ {
		goto aA
	}
	kK = m.G30
	if C == kK {
		goto aA
	}
	kL = m.G5
	if C != kL {
		goto cK
	}
aA:
	kM = m.G31
	eF = base.B2i32(C == kM)
cL:
	eG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eG {
		goto aB
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eH
	if eH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if eF == 0 {
		h = q
		goto ap
	}
cI:
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eI + 1
cM:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, kO, b+64, int32(-2147483647), cw)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eJ {
		goto aC
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eK
	if eK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	eL = 2618
	if D == 0 {
		j = q
		k = f
		l = c
		n = cw
		o = d
		p = eL
		goto a
	}
	kP = m.G31
	if D == kP {
		goto aD
	}
	kQ = m.G30
	if D == kQ {
		goto aD
	}
	kR = m.G5
	if D != kR {
		goto cN
	}
aD:
	kS = m.G31
	eO = base.B2i32(D == kS)
cO:
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	if eO == 0 {
		goto aF
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eR {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eR + 1
cP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, kU, b+64, int32(-2147483647), bx)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eS {
		goto aG
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eT
	if eT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	if E == 0 {
		j = q
		k = f
		l = c
		n = bx
		o = d
		p = eL
		goto a
	}
	kV = m.G31
	if E == kV {
		goto aH
	}
	kW = m.G30
	if E == kW {
		goto aH
	}
	kX = m.G5
	if E != kX {
		goto cQ
	}
aH:
	kY = m.G31
	eW = base.B2i32(E == kY)
cR:
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto aI
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aI:
	if eW == 0 {
		goto aF
	}
	eZ = 2619
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[12])))
	U = Fn382(m, k0)
	a = m.M
	if U == 0 {
		j = q
		k = f
		l = c
		n = bx
		o = d
		p = eZ
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k2 = m.G43
	if k1 == k2 {
		goto cS
	}
	e4 = b + 68
	aS = U
	cz = 0
	e5 = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cz
	e6 = Fn399(m, aS, e4, e5)
	a = m.M
	Fn368(m, cz)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aJ:
	e9 = 0
	if e6 != 0 {
		X = q
		ap = e6
		aq = f
		ar = c
		as = e9
		at = d
		goto f
	}
	j = q
	k = f
	l = c
	n = e9
	o = d
	p = eZ
	goto a
cE:
	eq = ep + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eq
	cI = q
	is = eq
	it = 0
	goto ao
aK:
	v = q
	w = fk
	x = 0
	y = 2617
	z = fl
	goto b
cG:
	ev = 0
	ew = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if ew < ev {
		fk = B
		fl = ev
		goto aK
	}
	ex = ew
	goto cH
cK:
	eD = 0
	eE = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if eE < eD {
		fk = C
		fl = eD
		goto aK
	}
	eF = eE
	goto cL
aL:
	v = q
	w = fi
	x = 0
	y = 2618
	z = fj
	goto b
cN:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eN < eM {
		fi = D
		fj = eM
		goto aL
	}
	eO = eN
	goto cO
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cU:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[13])))
	aT = Fn382(m, k4)
	a = m.M
	if aT != 0 {
		goto cV
	}
	cA = 0
	bM = q
	bN = f
	bO = c
	bP = c
	bQ = cA
	bR = d
	bS = 2620
	bT = cA
	bU = cA
	goto bR
cQ:
	eU = 0
	eV = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if eV < eU {
		fi = E
		fj = eU
		goto aL
	}
	eW = eV
	goto cR
cS:
	cx = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = e0 + 1
cW:
	e1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e1 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e1 + 1
cX:
	e2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e2 {
		goto aM
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e3
	if e3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aM:
	e4 = b + 64
	aS = cx
	cz = cy
	e5 = 2
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	fb = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fc = m.Env.PyObject_VectorcallMethod(m, k6, b+64, int32(-2147483645), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aN
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aN:
	ff = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ff {
		goto aO
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fg
	if fg != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aO:
	fh = 0
	if fc != 0 {
		X = q
		ap = fc
		aq = f
		ar = c
		as = fh
		at = d
		goto f
	}
	j = q
	k = f
	l = c
	n = fh
	o = d
	p = 2620
	goto a
cw:
	k9 = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[16])))
	la = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if fq == 0 {
		goto cY
	}
	lb = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, d, fp)
	a = m.M
	J = lb
cZ:
	cC = 2624
	if J != 0 {
		goto c0
	}
	fr = 0
	v = h
	w = V
	x = fr
	y = cC
	z = fr
	goto b
cY:
	lc = m.Env.PyObject_GetAttr(m, d, fp)
	a = m.M
	J = lc
	goto cZ
c0:
	fs = 0
	ft = Fn646(m, V, J)
	a = m.M
	if ft < fs {
		goto ag
	}
	if ft != 0 {
		goto c1
	}
	fA = 1
c2:
	fB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fB {
		goto aP
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fC
	if fC != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto aQ
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if fA == 0 {
		goto c3
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fF {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fF + 1
c4:
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[13])))
	aU = Fn382(m, li)
	a = m.M
	if aU != 0 {
		goto c5
	}
	fG = 0
	v = h
	w = c
	x = fG
	y = 2625
	z = fG
	goto b
c1:
	ld = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[17])))
	le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fv == 0 {
		goto c6
	}
	lf = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, c, fu)
	a = m.M
	ab = lf
c7:
	if ab == 0 {
		goto ag
	}
	fw = 0
	fx = Fn646(m, J, ab)
	a = m.M
	if fw <= fx {
		goto c8
	}
	bE = h
	bF = V
	bG = ab
	bH = 0
	bI = cC
	bJ = J
	bK = fw
	goto k
c6:
	lg = m.Env.PyObject_GetAttr(m, c, fu)
	a = m.M
	ab = lg
	goto c7
c8:
	fy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	fA = base.B2i32(fx == 0)
	goto c2
c3:
	ll = m.G31
	if e == ll {
		goto aS
	}
	lm = m.G30
	if e == lm {
		goto aS
	}
	ln = m.G5
	if e != ln {
		goto c9
	}
aS:
	lo = m.G31
	fQ = base.B2i32(e == lo)
da:
	if fQ != 0 {
		goto db
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[18])))
	F = Fn382(m, lq)
	a = m.M
	if F == 0 {
		goto ah
	}
	lr = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[19])))
	ls = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fS == 0 {
		goto dc
	}
	lt = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, e, fR)
	a = m.M
	ac = lt
dd:
	fT = 2629
	fU = 0
	if ac != 0 {
		goto de
	}
	v = h
	w = F
	x = 0
	y = fT
	z = fU
	goto b
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	fH = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	fI = m.Env.PyObject_VectorcallMethod(m, lk, b+64, int32(-2147483645), int32(0))
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto aT
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fK
	if fK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	fL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fL {
		goto aU
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fM
	if fM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aU:
	fN = 0
	if fI != 0 {
		X = h
		ap = fI
		aq = f
		ar = c
		as = fN
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = fN
	o = d
	p = 2625
	goto a
c9:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fO <= fP {
		fQ = fP
		goto da
	}
	j = h
	k = f
	l = c
	n = fO
	o = d
	p = 2628
	goto a
db:
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gd {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gd + 1
df:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, lH, b+64, int32(-2147483647), cH)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ge {
		goto aV
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gf
	if gf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	if i != 0 {
		goto dg
	}
	j = h
	k = f
	l = c
	n = cH
	o = d
	p = 2632
	goto a
dc:
	lu = m.Env.PyObject_GetAttr(m, e, fR)
	a = m.M
	ac = lu
	goto dd
de:
	lv = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[16])))
	lw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fW == 0 {
		goto dh
	}
	lx = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, d, fV)
	a = m.M
	az = lx
di:
	if az == 0 {
		v = h
		w = F
		x = ac
		y = fT
		z = fU
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lA = m.G43
	if lz == lA {
		goto dj
	}
	aV = F
	f1 = b + 64 | 4
	cF = 0
	f2 = -2147483645
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	G = Fn399(m, aV, f1, f2)
	a = m.M
	Fn368(m, cF)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f3 {
		goto aW
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f4
	if f4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aW:
	f5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f5 {
		goto aX
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = f6
	if f6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aX:
	f7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aY:
	if G == 0 {
		goto ah
	}
	Fn368(m, h)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f9 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f9 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cG = 0
	ga = m.Env.PyObject_VectorcallMethod(m, lE, b+64, int32(-2147483646), cG)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aZ:
	if ga == 0 {
		goto dm
	}
	lF = *(*int32)(unsafe.Add(a, uint32(G)))
	bk = G
	aJ = ga
	aK = f
	aL = c
	bl = lF
	aM = cG
	aN = d
	goto y
dh:
	ly = m.Env.PyObject_GetAttr(m, d, fV)
	a = m.M
	az = ly
	goto di
dj:
	cD = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fX + 1
dn:
	fY = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fY {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fY + 1
do:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto a0
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	aV = cD
	f1 = b + 64
	cF = cE
	f2 = 4
	goto dk
dm:
	j = G
	k = f
	l = c
	n = cG
	o = d
	p = 2630
	goto a
dg:
	lI = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[17])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gh == 0 {
		goto dp
	}
	lK = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, c, gg)
	a = m.M
	ad = lK
dq:
	if ad != 0 {
		goto dr
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2633
	goto a
dp:
	lL = m.Env.PyObject_GetAttr(m, c, gg)
	a = m.M
	ad = lL
	goto dq
dr:
	gi = 0
	gj = Fn559(m, i, ad)
	a = m.M
	if !(gi <= gj) {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = 2633
		R = ad
		S = gi
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto a1
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a1:
	if gj == 0 {
		goto ds
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gm {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gm + 1
dt:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[13])))
	aW = Fn382(m, lN)
	a = m.M
	if aW != 0 {
		goto du
	}
	v = h
	w = c
	x = 0
	y = 2634
	z = i
	goto b
ds:
	lQ = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[16])))
	lR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if gv == 0 {
		goto dv
	}
	lS = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, d, gu)
	a = m.M
	ae = lS
dw:
	if ae != 0 {
		goto dx
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2636
	goto a
du:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	gn = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gp = m.Env.PyObject_VectorcallMethod(m, lP, b+64, int32(-2147483645), int32(0))
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto a2
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gs {
		goto a3
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gt
	if gt != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a3:
	if gp != 0 {
		X = h
		ap = gp
		aq = f
		ar = c
		as = i
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2634
	goto a
dv:
	lT = m.Env.PyObject_GetAttr(m, d, gu)
	a = m.M
	ae = lT
	goto dw
dx:
	gw = 0
	aA = Fn394(m, i, ae, gw)
	a = m.M
	if aA == 0 {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = 2636
		R = ae
		S = gw
		goto d
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gx {
		goto a4
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gy
	if gy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a4:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[25])))
	af = Fn547(m, aA, lV, 1, 0)
	a = m.M
	if af == 0 {
		aC = h
		aD = f
		aE = c
		aF = i
		aG = d
		aH = 2636
		aI = aA
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gz {
		goto a5
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gA
	if gA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	lW = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[26])))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(lX)+72))
	if gC == 0 {
		goto dy
	}
	lY = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	ag = lY
dz:
	gD = 2636
	if ag != 0 {
		goto dA
	}
	K = h
	L = f
	N = c
	O = i
	P = d
	Q = gD
	R = af
	S = 0
	goto d
dy:
	lZ = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	ag = lZ
	goto dz
dA:
	gE = Fn559(m, af, ag)
	a = m.M
	if !(0 <= gE) {
		K = h
		L = f
		N = c
		O = i
		P = d
		Q = gD
		R = af
		S = ag
		goto d
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a6:
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a7:
	if gE == 0 {
		goto dB
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gJ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gJ + 1
dC:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[13])))
	aX = Fn382(m, l5)
	a = m.M
	if aX != 0 {
		goto dD
	}
	K = h
	L = f
	N = c
	O = i
	P = d
	Q = 2637
	R = c
	S = 0
	goto d
dB:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gQ {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gQ + 1
dE:
	l8 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[16])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gS == 0 {
		goto dF
	}
	ma = m.T0[gS].(func(*base.Module, int32, int32) int32)(m, d, gR)
	a = m.M
	aB = ma
dG:
	if aB != 0 {
		goto dH
	}
	v = h
	w = e
	x = 0
	y = 2640
	z = i
	goto b
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	gK = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gL = m.Env.PyObject_VectorcallMethod(m, l7, b+64, int32(-2147483645), int32(0))
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	gO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gO {
		goto a9
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gP
	if gP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	if gL != 0 {
		X = h
		ap = gL
		aq = f
		ar = c
		as = i
		at = d
		goto f
	}
	j = h
	k = f
	l = c
	n = i
	o = d
	p = 2637
	goto a
dF:
	mb = m.Env.PyObject_GetAttr(m, d, gR)
	a = m.M
	aB = mb
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, md, b+64, int32(-2147483645), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gT {
		goto ba
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gU
	if gU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ba:
	gV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gV {
		goto bb
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gW
	if gW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bb:
	if g == 0 {
		j = h
		k = f
		l = c
		n = i
		o = d
		p = 2640
		goto a
	}
	Fn368(m, h)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gX {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gX + 1
dI:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gY
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ah = m.Env.PyObject_VectorcallMethod(m, mf, b+64, int32(-2147483647), gY)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gZ {
		goto bc
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g0
	if g0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bc:
	if ah == 0 {
		u = 2641
		goto c
	}
	mg = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[17])))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if g2 == 0 {
		goto dJ
	}
	mi = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, c, g1)
	a = m.M
	ai = mi
dK:
	if ai != 0 {
		goto dL
	}
	iy = 2641
	iz = ah
	goto ai
dJ:
	mj = m.Env.PyObject_GetAttr(m, c, g1)
	a = m.M
	ai = mj
	goto dK
dL:
	g3 = Fn559(m, ah, ai)
	a = m.M
	if !(0 <= g3) {
		bB = 2641
		bC = ai
		bD = ah
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g4 {
		goto bd
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g5
	if g5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g6 {
		goto be
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g7
	if g7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
be:
	if g3 == 0 {
		goto dM
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
dN:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[13])))
	aY = Fn382(m, ml)
	a = m.M
	if aY != 0 {
		goto dO
	}
	ix = 2642
	goto aj
dM:
	mo = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[29])))
	mp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if hg == 0 {
		goto dP
	}
	mq = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, g, hf)
	a = m.M
	aj = mq
dQ:
	if aj == 0 {
		goto al
	}
	hh = m.Env.PyObject_Size(m, aj)
	a = m.M
	if hh == -1 {
		iv = aj
		goto am
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bf:
	ak = m.Env.PyLong_FromSsize_t(m, hh)
	a = m.M
	if ak == 0 {
		goto al
	}
	ms = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[26])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hl == 0 {
		goto dR
	}
	mu = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	al = mu
dS:
	if al == 0 {
		iv = ak
		goto am
	}
	hm = 0
	hn = Fn675(m, ak, al)
	a = m.M
	if hm <= hn {
		goto dT
	}
	bE = g
	bF = al
	bG = 0
	bH = hm
	bI = 2644
	bJ = ak
	bK = i
	goto k
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	g9 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ha = m.Env.PyObject_VectorcallMethod(m, mn, b+64, int32(-2147483645), int32(0))
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto bg
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bg:
	hd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hd {
		goto bh
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = he
	if he != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bh:
	if ha != 0 {
		iw = ha
		goto ak
	}
	u = 2642
	goto c
dP:
	mr = m.Env.PyObject_GetAttr(m, g, hf)
	a = m.M
	aj = mr
	goto dQ
dR:
	mv = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	al = mv
	goto dS
dT:
	ho = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ho {
		goto bi
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hp
	if hp != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bi:
	hq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hq {
		goto bj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hr
	if hr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bj:
	if hn == 0 {
		goto dU
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hs {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hs + 1
dV:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[13])))
	aZ = Fn382(m, mx)
	a = m.M
	if aZ != 0 {
		goto dW
	}
	bB = 2645
	bC = c
	bD = 0
	goto l
dU:
	mA = m.G31
	if g == mA {
		goto bk
	}
	mB = m.G30
	if g == mB {
		goto bk
	}
	mC = m.G5
	if g != mC {
		goto dX
	}
bk:
	mD = m.G31
	hA = base.B2i32(g == mD)
dY:
	if hA == 0 {
		goto g
	}
	hB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hB {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hB + 1
dZ:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hC
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	am = m.Env.PyObject_VectorcallMethod(m, mF, b+64, int32(-2147483647), hC)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hD {
		goto bl
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hE
	if hE != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bl:
	if am == 0 {
		goto bm
	}
	mG = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[30])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hG == 0 {
		goto d0
	}
	mI = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, c, hF)
	a = m.M
	an = mI
d1:
	hH = 2649
	hI = 0
	if an != 0 {
		goto d2
	}
	v = g
	w = am
	x = hI
	y = hH
	z = i
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	ht = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	hu = m.Env.PyObject_VectorcallMethod(m, mz, b+64, int32(-2147483645), int32(0))
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto bn
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hx {
		goto bo
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy
	if hy != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bo:
	if hu != 0 {
		iw = hu
		goto ak
	}
	u = 2645
	goto c
g:
	mO = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[16])))
	mP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hX == 0 {
		goto d3
	}
	mQ = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, g, hW)
	a = m.M
	W = mQ
d4:
	if W != 0 {
		goto d5
	}
	u = 2651
	goto c
d0:
	mJ = m.Env.PyObject_GetAttr(m, c, hF)
	a = m.M
	an = mJ
	goto d1
bm:
	u = 2649
	goto c
dX:
	hz = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if hz < 0 {
		goto bm
	}
	hA = hz
	goto dY
d2:
	hJ = Fn573(m, am, an)
	a = m.M
	if !(0 <= hJ) {
		hK = 0
		iC = g
		bL = am
		iD = hK
		iE = hI
		iF = hH
		iG = hK
		iH = an
		iI = i
		goto ae
	}
	hL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hL {
		goto bp
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hM
	if hM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	hN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hN {
		goto bq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hO
	if hO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bq:
	if hJ == 0 {
		goto g
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hP {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hP + 1
d6:
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[31])))
	a0 = Fn382(m, mL)
	a = m.M
	if a0 == 0 {
		iu = 2650
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	by = m.Env.PyObject_VectorcallMethod(m, mN, b+64, int32(-2147483646), int32(0))
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hQ {
		goto br
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hR
	if hR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
br:
	hS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hS {
		goto bs
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hT
	if hT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bs:
	if by == 0 {
		u = 2650
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hU {
		goto g
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hV
	if hV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
d3:
	mR = m.Env.PyObject_GetAttr(m, g, hW)
	a = m.M
	W = mR
	goto d4
d5:
	mS = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[16])))
	mT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if hZ == 0 {
		goto d7
	}
	mU = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, e, hY)
	a = m.M
	ao = mU
d8:
	if ao != 0 {
		goto d9
	}
	iy = 2651
	iz = W
	goto ai
d7:
	mV = m.Env.PyObject_GetAttr(m, e, hY)
	a = m.M
	ao = mV
	goto d8
d9:
	h0 = Fn559(m, W, ao)
	a = m.M
	if !(0 <= h0) {
		bB = 2651
		bC = ao
		bD = W
		goto l
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h1 {
		goto bt
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h2
	if h2 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bt:
	h3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h3 {
		goto bu
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h4
	if h4 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bu:
	if h0 == 0 {
		goto m
	}
	h5 = Fn630(m, g, e)
	a = m.M
	if 0 <= h5 {
		goto ea
	}
	u = 2652
	goto c
m:
	il = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < il {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = il + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a3 = m.Env.PyObject_VectorcallMethod(m, m5, b+64, int32(-2147483646), int32(0))
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < im {
		goto bv
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = in
	if in != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bv:
	if a3 != 0 {
		goto ec
	}
	u = 2658
	goto c
ea:
	if h5 == 0 {
		goto n
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
ed:
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[32])))
	a1 = Fn382(m, mX)
	a = m.M
	if a1 != 0 {
		goto ee
	}
	ix = 2653
	goto aj
n:
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < id {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = id + 1
ef:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[33])))
	a2 = Fn382(m, m1)
	a = m.M
	if a2 != 0 {
		goto eg
	}
	iu = 2654
	goto an
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	mY = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, mZ, b+64, int32(-2147483646), int32(0))
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		goto bw
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	h9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bx:
	if bz == 0 {
		u = 2653
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ib {
		goto n
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ic
	if ic != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto n
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bA = m.Env.PyObject_VectorcallMethod(m, m3, b+64, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto by
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	ih = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ih {
		goto bz
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ii
	if ii != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bz:
	if bA == 0 {
		u = 2654
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ij {
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik
	if ik != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto m
ec:
	io = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < io {
		goto bA
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ip
	if ip != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bA:
	iq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if !(iq <= 1073741823) {
		bV = a3
		bW = f
		bX = c
		bY = i
		bZ = d
		goto bS
	}
	ir = iq + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir
	cI = a3
	is = ir
	it = i
	goto ao
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, d7, b, bd, aI, aJ, be, aK, bf, aL, bg, aM, d8, d9, bh, ea int32
	var ag, bi, ah, eb, aN, ec, ai, bj, aO, aP, bk, aQ, bl, ed, aj, bm int32
	var Z, ee, bn, bo, ef, eg, eh, x, s, t, bp, ei, bq, ej, br, ek int32
	var el, H, bs, bt, em, bu, en, bv, eo, ep, I, F, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, aR, bG, d, e, eq, bH, er, bI, es, et int32
	var v, bJ, aS, eu, ev, aT, bK, bL, aU, ew, aa, aV, bM, ab, bN, bO int32
	var bP, ak, ex, ey, bQ, ez, aW, eA, c, eB, bR, eC, bS, eD, eE, w int32
	var bT, eF, eG, aX, bU, bV, aY, eH, ac, aZ, bW, ad, bX, bY, bZ, al int32
	var eI, eJ, b0, eK, eL, f, eM, b1, eN, b2, eO, eP, am, J, eQ, eR int32
	var eS, b3, b4, eT, b5, b6, eU, eV, eW, b7, eX, b8, b9, eY, eZ, e0 int32
	var e1, h, ca, e2, e3, cb, a0, e4, cc, cd, e5, e6, e7, e8, e9, fa int32
	var fb, fc, ce, cf, fd, k, cg, ch, a1, V, ci, cj, ck, cl, cm, cn int32
	var co, fe, a2, a3, cp, ae, cq, g, cr, a4, cs, ct, cu, cv, cw, ff int32
	var cx, fg, cy, fh, fi, K, an, a5, u, cz, cA, cB, fj, fk, cC, a6 int32
	var fl, cD, cE, fm, fn, fo, fp, fq, fr, fs, ft, cF, cG, fu, y, cH int32
	var cI, a7, cJ, cK, cL, cM, cN, cO, fv, cP, fw, fx, cQ, cR, fy, cS int32
	var fz, cT, fA, fB, cU, cV, fC, cW, fD, cX, fE, fF, z, L, a8, fG int32
	var cY, fH, cZ, fI, fJ, N, fK, c0, fL, c1, fM, fN, O, a9, W, c2 int32
	var c3, c4, c5, fO, fP, fQ, X, c6, c7, P, c8, c9, da, db, dc, fR int32
	var dd, fS, de, fT, fU, df, dg, dh, di, fV, dj, fW, dk, fX, fY, G int32
	var dl, ao, ap, fZ, dm, f0, dn, f1, f2, do, dp, dq, dr, aq, ds, dt int32
	var du, ba, dv, ar, bb, A, B, C, D, E, Y, i, j, l, n, o int32
	var p, r, q, as, dw, dx, at, dy, dz, dA, dB, dC, dD, dE, bc, au int32
	var av, aw, ax, ay, az, dF, dG, Q, R, S, T, U, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, aA, dP, dQ, aB, dR, dS, aC, dT, dU, dV, aD, f3 int32
	var f4, f5, aE, dW, dX, aF, dY, dZ, aG, d0, d1, d2, af int32
	var f6, f7, f8, f9, d3, d4, ga, gb, d5, d6 int64
	var gc, gd float64
	_, _, _ = ee, eh, f5
	aH = 0
	d7 = m.G0
	b = d7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bd = m.G1
	f6 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	if l3 == aH {
		goto A
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto k
	}
	if aI == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 67444
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 30434
	ee = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto al
	}
	bn = Z + 6331
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 2 {
		goto an
	}
	bo = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, Z+123345, b)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto l
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dY {
		goto l
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dZ
	if dZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		goto m
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d0 {
		goto m
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	d2 = m.G1
	Fn388(m, d2+67433, 5723, d2+2422)
	a = m.M
	af = 0
h:
	m.G0 = b + 96
	return af
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dW {
		goto g
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dX
	if dX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD + 67444
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aD + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD + 30434
	f3 = m.G10
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aD+123345, b+32)
	a = m.M
	goto k
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	ei = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[37])))
	ej = *(*int32)(unsafe.Add(a, uint32(t)+4))
	br = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if br == bp {
		goto ap
	}
	ek = m.T0[br].(func(*base.Module, int32, int32) int32)(m, t, bq)
	a = m.M
	H = ek
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bs = 5728
	bt = 0
	if H == bt {
		goto F
	}
	em = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[37])))
	en = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(en)+72))
	if bv == 0 {
		goto ar
	}
	eo = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, s, bu)
	a = m.M
	I = eo
as:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	if I == 0 {
		goto F
	}
	F = 0
	bw = Fn573(m, H, I)
	a = m.M
	if bw < F {
		i = F
		j = F
		l = F
		n = F
		o = F
		p = F
		r = bs
		q = F
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	if bw == 0 {
		goto at
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bB + 1
au:
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if bC < 1073741824 {
		bF = bC
		aR = t
		bG = s
		goto I
	}
	d = t
	e = s
J:
	eq = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[38])))
	er = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bI == 0 {
		goto av
	}
	es = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, e, bH)
	a = m.M
	v = es
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	bJ = 5740
	aS = 0
	if v == aS {
		ar = aS
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ev = m.G17
	if eu != ev {
		goto ax
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		bL = aT
		goto ay
	}
	bK = aT + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	bL = bK
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aa = v
	aV = bL
az:
	if 1073741823 < aV {
		goto K
	}
	bM = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bN == -1 {
		ar = ab
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	ak = m.Env.PyLong_FromSsize_t(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	if ak == 0 {
		ar = ab
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ey = m.G36
	if ex == ey {
		c = ak
		goto M
	}
	bQ = 0
	ez = Fn707(m, b+64)
	a = m.M
	if bQ <= ez {
		goto aA
	}
	aW = 0
	A = bQ
	B = aW
	C = aW
	D = bJ
	E = aW
b:
	i = 0
	j = A
	l = d
	n = e
	o = B
	p = C
	r = D
	q = E
a:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	if j == 0 {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto p
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dC {
		goto q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	if dD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	dE = m.G1
	Fn388(m, dE+67433, r, dE+2422)
	a = m.M
	bc = 0
	if n == bc {
		Q = bc
		R = l
		S = o
		T = p
		U = q
		goto r
	}
	au = bc
	av = l
	aw = n
	ax = o
	ay = p
	az = q
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dF {
		Q = au
		R = av
		S = ax
		T = ay
		U = az
		goto r
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if dG != 0 {
		Q = au
		R = av
		S = ax
		T = ay
		U = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	Q = au
	R = av
	S = ax
	T = ay
	U = az
r:
	if R == 0 {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dJ {
		goto t
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dK
	if dK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if S == 0 {
		goto u
	}
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dL {
		goto u
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dM
	if dM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if U == 0 {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto v
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aB == 0 {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == 0 {
		af = Q
		goto h
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dT {
		af = Q
		goto h
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dU
	if dU != 0 {
		af = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = Q
	goto h
A:
	switch l2 + -2 {
	case 0:
		aO = aH
		goto N
	case 1:
		goto aC
	default:
		goto ak
	}
B:
	aM = 0
	d8 = m.G1
	d9 = Fn524(m, l3, l1+l2<<2, b+64, aM, b+80, l2, aI, d8+67444, aM)
	a = m.M
	if d9 < aM {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh != 0 {
		ah = bh
		goto aD
	}
	ea = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[36])))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bi {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bi + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = ag
aD:
	if 1 < uint32(l2) {
		x = ah
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if eb == 0 {
		dV = l2
		goto E
	}
	aN = l2 + 1
	if aN == 2 {
		x = ah
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b+80+aN<<2)))
	if ec == 0 {
		dV = aN
		goto E
	}
	x = ah
	goto d
C:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	goto C
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	goto D
N:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bk {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bk + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if aO != 0 {
		x = aO
		goto d
	}
	ed = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[36])))
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	x = aj
	goto d
aC:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bj + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	aO = ai
	goto N
al:
	bn = Z + 7301
	goto am
an:
	bo = 2
	goto ao
ap:
	el = m.Env.PyObject_GetAttr(m, t, bq)
	a = m.M
	H = el
	goto aq
F:
	Y = 0
	i = Y
	j = Y
	l = Y
	n = Y
	o = bt
	p = Y
	r = bs
	q = Y
	goto a
ar:
	ep = m.Env.PyObject_GetAttr(m, s, bu)
	a = m.M
	I = ep
	goto as
I:
	*(*int32)(unsafe.Add(a, uint32(aR))) = bF + 1
	d = aR
	e = bG
	goto J
at:
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bD + 1
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		d = s
		e = t
		goto J
	}
	bF = bE
	aR = s
	bG = t
	goto I
av:
	et = m.Env.PyObject_GetAttr(m, e, bH)
	a = m.M
	v = et
	goto aw
i:
	bb = 0
	A = bb
	B = ar
	C = bb
	D = bJ
	E = bb
	goto b
ax:
	aU = m.Env.PyObject_Str(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	if aU == 0 {
		ar = aS
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = aU
	aV = ew
	goto az
M:
	eB = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[38])))
	eC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if bS == 0 {
		goto aN
	}
	eD = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	w = eD
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bT = 5741
	if w == 0 {
		ba = ab
		goto y
	}
	eF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eG = m.G17
	if eF != eG {
		goto aP
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		bV = aX
		goto aQ
	}
	bU = aX + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	bV = bU
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	ac = w
	aZ = bV
aR:
	if 1073741823 < aZ {
		goto O
	}
	bW = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	bX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bX == -1 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	al = m.Env.PyLong_FromSsize_t(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	if al == 0 {
		goto P
	}
	eI = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eJ = m.G36
	if eI == eJ {
		f = al
		goto aS
	}
	b0 = 0
	eK = Fn707(m, b+92)
	a = m.M
	if eK < b0 {
		ba = b0
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	f = eL
aS:
	eM = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[37])))
	eN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b2 == 0 {
		goto aT
	}
	eO = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, e, b1)
	a = m.M
	am = eO
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	J = 5742
	if am == 0 {
		ao = J
		ap = ad
		goto j
	}
	eQ = m.G5
	if c == eQ {
		goto aV
	}
	eR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eS = m.G36
	if eR != eS {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(b3) {
		goto aW
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 15 < uint32(b4) {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b5 = eT * (1 - b4&3)
	if b5 != 0 {
		goto aX
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	h = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	if h == 0 {
		ao = J
		ap = ad
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e2 = m.G36
	e3 = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[39])))
	if ca != e2 {
		goto aY
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a0&1 == 0 {
		goto aZ
	}
	e4 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	k = e4
e:
	if k == 0 {
		ao = J
		ap = ad
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	V = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	if V == a1 {
		A = k
		B = f
		C = c
		D = J
		E = a1
		goto b
	}
	ci = 0
	cj = Fn400(m, k, V)
	a = m.M
	if cj < ci {
		i = V
		j = k
		l = d
		n = e
		o = f
		p = c
		r = J
		q = ci
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	if cj == 0 {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if cm < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ae = k
a2:
	cq = 0
	g = Fn590(m, am, ae, cq)
	a = m.M
	if g != 0 {
		goto a3
	}
	cr = 0
	i = cq
	j = cr
	l = d
	n = e
	o = f
	p = c
	r = J
	q = cr
	goto a
aA:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = eA
	goto M
aN:
	eE = m.Env.PyObject_GetAttr(m, d, bR)
	a = m.M
	w = eE
	goto aO
y:
	dv = 0
	A = dv
	B = ba
	C = c
	D = bT
	E = dv
	goto b
aP:
	aY = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY
	if aY == 0 {
		ba = ab
		goto y
	}
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = aY
	aZ = eH
	goto aR
P:
	du = 0
	A = du
	B = du
	C = c
	D = bT
	E = ad
	goto b
aT:
	eP = m.Env.PyObject_GetAttr(m, e, b1)
	a = m.M
	am = eP
	goto aU
a4:
	fZ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[37])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(f0)+76))
	if dn == 0 {
		goto a5
	}
	f1 = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, e, dm, G)
	a = m.M
	do = f1
a6:
	dp = 0
	if do < dp {
		i = G
		j = dp
		l = d
		n = e
		o = f
		p = c
		r = dl
		q = g
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dq {
		goto U
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dr
	if dr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	aq = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aq != 0 {
		goto a7
	}
	A = 0
	B = f
	C = c
	D = 5749
	E = g
	goto b
j:
	A = 0
	B = f
	C = c
	D = ao
	E = ap
	goto b
aV:
	e0 = m.G5
	e1 = m.Env.PyNumber_Subtract(m, e0, x)
	a = m.M
	h = e1
	goto c
z:
	eZ = Fn421(m, c, x, 0)
	a = m.M
	h = eZ
	goto c
R:
	eX = m.G36
	b8 = *(*int32)(unsafe.Add(a, uint32(eX)+48))
	if b8 == 0 {
		goto z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if b9 == 0 {
		goto z
	}
	eY = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	h = eY
	goto c
aW:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if eW&1 == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		h = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
	h = c
	goto c
aX:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = m.Env.PyLong_FromSsize_t(m, eU*(1-b3&3)-b5)
	a = m.M
	h = eV
	goto c
a8:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cc != 0 {
		goto a9
	}
	cf = ce
ba:
	fd = m.Env.PyLong_FromLong(m, cf+-2)
	a = m.M
	k = fd
	goto e
aY:
	fa = m.G35
	if ca != fa {
		goto bb
	}
	gc = *(*float64)(unsafe.Add(a, uint32(h)+8))
	fb = m.Env.PyFloat_FromDouble(m, base.F64_add(gc, float64(-2)))
	a = m.M
	k = fb
	goto e
aZ:
	cc = a0 & 2
	cd = int32(uint32(a0) >> 3)
	if cd == 1 {
		goto a8
	}
	if cd != 2 {
		goto bc
	}
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	d3 = f8<<30 | f9
	if cc != 0 {
		goto bd
	}
	d4 = d3
be:
	e5 = m.Env.PyLong_FromLongLong(m, d4+-2)
	a = m.M
	k = e5
	goto e
bc:
	e6 = m.G36
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+48))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	e9 = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, h, cb)
	a = m.M
	k = e9
	goto e
bd:
	d4 = 0 - d3
	goto be
bb:
	fc = m.Env.PyNumber_Subtract(m, h, cb)
	a = m.M
	k = fc
	goto e
a9:
	cf = 0 - ce
	goto ba
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	if 1073741823 < a3 {
		goto W
	}
	cp = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cp
	if cp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	ae = a2
	goto a2
a0:
	co = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	if co != 0 {
		goto bf
	}
	A = k
	B = f
	C = c
	D = J
	E = 0
	goto b
a1:
	cn = cm + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	a2 = k
	a3 = cn
	goto V
bf:
	fe = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = co
	a3 = fe
	goto V
a3:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	ff = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[37])))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if cy == cw {
		goto bg
	}
	fh = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, d, cx)
	a = m.M
	K = fh
bh:
	an = 5743
	a5 = 0
	if K != 0 {
		goto bi
	}
	i = a5
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = an
	q = g
	goto a
bg:
	fi = m.Env.PyObject_GetAttr(m, d, cx)
	a = m.M
	K = fi
	goto bh
bi:
	u = Fn644(m, f, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == 0 {
		i = a5
		j = K
		l = d
		n = e
		o = f
		p = c
		r = an
		q = g
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cz {
		goto Z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cA
	if cA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fj = m.G36
	fk = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[25])))
	if cB != fj {
		goto bj
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a6&1 == 0 {
		goto bk
	}
	fl = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	y = fl
f:
	if y != 0 {
		goto bl
	}
	i = a5
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = an
	q = g
	goto a
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cD != 0 {
		goto bn
	}
	cG = cF
bo:
	fu = m.Env.PyLong_FromLong(m, cG+-1)
	a = m.M
	y = fu
	goto f
bj:
	fr = m.G35
	if cB != fr {
		goto bp
	}
	gd = *(*float64)(unsafe.Add(a, uint32(u)+8))
	fs = m.Env.PyFloat_FromDouble(m, base.F64_add(gd, float64(-1)))
	a = m.M
	y = fs
	goto f
bk:
	cD = a6 & 2
	cE = int32(uint32(a6) >> 3)
	if cE == 1 {
		goto bm
	}
	if cE != 2 {
		goto bq
	}
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(u)+16)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(u)+12)))
	d5 = ga<<30 | gb
	if cD != 0 {
		goto br
	}
	d6 = d5
bs:
	fm = m.Env.PyLong_FromLongLong(m, d6+-1)
	a = m.M
	y = fm
	goto f
bq:
	fn = m.G36
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+48))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fq = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, u, cC)
	a = m.M
	y = fq
	goto f
br:
	d6 = 0 - d5
	goto bs
bp:
	ft = m.Env.PyNumber_Subtract(m, u, cC)
	a = m.M
	y = ft
	goto f
bn:
	cG = 0 - cF
	goto bo
bl:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cH {
		goto aa
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cI
	if cI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	cJ = Fn573(m, y, g)
	a = m.M
	if cJ < a7 {
		i = a7
		j = y
		l = d
		n = e
		o = f
		p = c
		r = an
		q = g
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cK {
		goto ab
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cL
	if cL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	if cJ == 0 {
		goto ac
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[25])))
	cO = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[38])))
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fv)+76))
	if cP == 0 {
		goto bt
	}
	fw = m.T0[cP].(func(*base.Module, int32, int32, int32) int32)(m, d, cO, cN)
	a = m.M
	cQ = fw
bu:
	cR = 0
	if cR <= cQ {
		goto bv
	}
	A = cR
	B = f
	C = c
	D = 5744
	E = g
	goto b
ac:
	fC = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[38])))
	fD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cX == 0 {
		goto bw
	}
	fE = m.T0[cX].(func(*base.Module, int32, int32) int32)(m, e, cW)
	a = m.M
	z = fE
bx:
	L = 5747
	a8 = 0
	if z != 0 {
		goto by
	}
	i = a8
	j = 0
	l = d
	n = e
	o = f
	p = c
	r = L
	q = g
	goto a
bt:
	fx = m.Env.PyObject_SetAttr(m, d, cO, cN)
	a = m.M
	cQ = fx
	goto bu
bv:
	fy = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[37])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fz)+76))
	if cT == 0 {
		goto bz
	}
	fA = m.T0[cT].(func(*base.Module, int32, int32, int32) int32)(m, d, cS, g)
	a = m.M
	cU = fA
bA:
	cV = 0
	if cV <= cU {
		goto ac
	}
	A = cV
	B = f
	C = c
	D = 5745
	E = g
	goto b
bz:
	fB = m.Env.PyObject_SetAttr(m, d, cS, g)
	a = m.M
	cU = fB
	goto bA
bw:
	fF = m.Env.PyObject_GetAttr(m, e, cW)
	a = m.M
	z = fF
	goto bx
by:
	fG = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[37])))
	fH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cZ == 0 {
		goto bB
	}
	fI = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, e, cY)
	a = m.M
	N = fI
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if N == 0 {
		i = a8
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	fK = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[37])))
	fL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if c1 == 0 {
		goto bD
	}
	fM = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, d, c0)
	a = m.M
	O = fM
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	if O == 0 {
		i = a8
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	a9 = 0
	W = Fn394(m, N, O, a9)
	a = m.M
	if W == a9 {
		i = a9
		j = z
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[40])))
	fQ = m.G5
	X = m.Env.PyNumber_Power(m, fP, W, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = X
	if X != 0 {
		goto bF
	}
	i = W
	j = z
	l = d
	n = e
	o = f
	p = c
	r = L
	q = g
	goto a
bB:
	fJ = m.Env.PyObject_GetAttr(m, e, cY)
	a = m.M
	N = fJ
	goto bC
bD:
	fN = m.Env.PyObject_GetAttr(m, d, c0)
	a = m.M
	O = fN
	goto bE
bF:
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c6 {
		goto af
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c7
	if c7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	P = Fn572(m, z, X, 1)
	a = m.M
	if P == 0 {
		A = z
		B = f
		C = c
		D = L
		E = g
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dc
	fR = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[38])))
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if de == dc {
		goto bG
	}
	fT = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, e, dd, P)
	a = m.M
	df = fT
bH:
	dg = 0
	if df < dg {
		i = P
		j = dg
		l = d
		n = e
		o = f
		p = c
		r = L
		q = g
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dh {
		goto ai
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = di
	if di != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ai:
	fV = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[37])))
	fW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dk == 0 {
		goto bI
	}
	fX = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, d, dj)
	a = m.M
	G = fX
bJ:
	dl = 5748
	if G != 0 {
		goto a4
	}
	ao = dl
	ap = g
	goto j
bG:
	fU = m.Env.PyObject_SetAttr(m, e, dd, P)
	a = m.M
	df = fU
	goto bH
bI:
	fY = m.Env.PyObject_GetAttr(m, d, dj)
	a = m.M
	G = fY
	goto bJ
a5:
	f2 = m.Env.PyObject_SetAttr(m, e, dm, G)
	a = m.M
	do = f2
	goto a6
a7:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ds + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = t
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dt + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = s
	au = aq
	av = d
	aw = e
	ax = f
	ay = c
	az = g
	goto aB
}
func Fn2459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn11083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, i6, b, cI, bH, bI, cJ, bJ, cK, bK, cL, i7, i8, cM, i9, cN int32
	var ja, cO, aZ, jb, bL, jc, a0, cP, bM, bN, cQ, bO, cR, jd, cS, je int32
	var cT, aw, jf, cU, cV, jg, jh, ji, e, aj, c, L, cW, bP, jj, jk int32
	var jl, jm, a1, jn, jo, cX, jp, cY, jq, jr, Y, bQ, a2, js, ax, cZ int32
	var jt, ju, jv, bR, ay, c0, c1, jw, jx, ak, c2, c3, c4, bS, jy, jz int32
	var al, c5, c6, c7, a3, c8, c9, jA, da, jB, db, jC, jD, x, dc, jE int32
	var jF, jG, jH, dd, de, df, dg, dh, di, dj, jI, dk, dl, jJ, dm, jK int32
	var dn, jL, jM, Z, do, dp, dq, dr, ds, dt, du, dv, dw, jN, dx, jO int32
	var dy, jP, jQ, j, bT, a4, bU, jR, bV, dz, dA, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, az, j3, aA, bW, dB, j4, j5, aB, dC, dD int32
	var bX, dE, j6, j7, am, dF, dG, a5, dH, dI, dJ, dK, j8, dL, j9, dM int32
	var ka, kb, a6, dN, dO, d, kc, dP, kd, dQ, ke, kf, y, dR, kg, kh int32
	var ki, kj, dS, dT, dU, dV, dW, dX, kk, dY, kl, dZ, km, kn, z, ko int32
	var kp, kq, kr, d0, d1, d2, d3, d4, d5, ks, d6, kt, d7, ku, kv, aa int32
	var d8, kw, bY, kx, aC, d9, ea, ky, kz, kA, eb, N, kB, ec, kC, ed int32
	var kD, kE, ab, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, kF int32
	var bZ, kG, aD, eq, er, kH, kI, kJ, es, O, kK, et, kL, eu, kM, kN int32
	var F, ev, ew, ex, kO, kP, a7, a8, ey, ez, eA, eB, an, aE, eC, eD int32
	var kQ, kR, aF, eE, eF, eG, eH, eI, eJ, eK, eL, kS, eM, kT, eN, kU int32
	var kV, k, b0, b1, eO, kW, kX, ao, b2, eP, eQ, eR, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, eS, eT, k6, ac, ap, eU, eV, eW, k7, eX, k8, eY int32
	var k9, la, eZ, e0, e1, e2, e3, e4, e5, lb, e6, lc, e7, ld, le, A int32
	var e8, lf, lg, lh, li, e9, fa, fb, fc, fd, o, lj, b3, ad, lk, fe int32
	var b4, ff, b5, fg, ll, aG, l, n, lm, fh, ln, fi, lo, lp, r, fj int32
	var lq, lr, fk, ls, lt, lu, p, fl, fm, lv, lw, lx, ly, fn, fo, fp int32
	var fq, lz, a9, lA, ba, lB, lC, B, fr, fs, lD, lE, aH, ft, b6, fu int32
	var fv, fw, fx, fy, fz, lF, lG, s, fA, fB, lH, lI, aI, fC, b7, fD int32
	var fE, fF, fG, fH, fI, fJ, lJ, fK, lK, fL, bb, fM, fN, fO, fP, lL int32
	var fQ, lM, fR, lN, lO, fS, fT, fU, b8, fV, fW, aJ, fX, P, b9, fY int32
	var lP, i, lQ, ae, lR, C, lS, lT, lU, aK, ca, cb, fZ, f0, cc, cd int32
	var f1, ce, lV, cf, f2, lW, f3, cg, f4, ch, ci, f5, f6, cj, f7, lX int32
	var t, bc, lY, lZ, f8, f9, ga, l4, gb, l5, gc, l6, l7, af, ck, l8 int32
	var gd, l9, ge, ma, mb, aq, mc, md, bd, gf, gg, gh, gi, gj, gk, gl int32
	var gm, be, gn, gp, gq, bf, gr, gs, gt, bg, gu, gv, gw, bh, gx, gy int32
	var gz, gA, gB, gC, gD, me, gE, mf, gF, mg, gG, mh, cl, V, G, mi int32
	var gH, mj, mk, ml, mm, mn, gI, cm, gJ, cn, co, gK, gL, cp, gM, mo int32
	var aL, gN, mp, cq, gO, u, gP, mq, gQ, mr, gR, ms, mt, D, gS, mu int32
	var mv, bi, gT, cr, gU, gV, gW, gX, gY, mw, gZ, mx, cs, g0, g1, ct int32
	var g2, g3, g4, cu, g5, bj, g6, g7, my, mz, mA, mB, mC, mD, cv, g8 int32
	var mE, cw, mF, mG, mH, mI, mJ, g9, ha, hb, hc, mK, mL, mM, mN, mO int32
	var mP, mQ, hd, v, he, hf, hg, mR, mS, bk, hh, hi, hj, hk, mT, hl int32
	var mU, cx, hm, hn, cy, ho, hp, hq, cz, hr, bl, hs, ht, mV, mW, mX int32
	var mY, mZ, m0, cA, cB, cC, cD, cE, bm, m1, bn, aM, m2, cF, hu, bo int32
	var hv, m3, m4, E, H, hw, m5, m6, hx, bp, hy, m7, hz, m8, m9, na int32
	var hA, bq, hB, hC, hD, hE, hF, hG, nb, hH, nc, hI, nd, ne, W, hJ int32
	var cG, ar, aN, br, nf, hK, ng, hL, nh, ni, ag, as, hM, hN, hO, hP int32
	var hQ, ah, hR, hS, hT, hU, nj, hV, nk, hW, nl, nm, hX, hY, hZ, h0 int32
	var h1, cH, nn, no, aO, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, X, np, ih, ii, ij, at, au, av, ik, bs, il, im, in int32
	var io, aP, ip, iq, ir, is, it, iu, iv, iw, I, J, K, f, g, h int32
	var ix, Q, R, S, T, U, iy, aQ, aR, aS, aT, aU, aV, iz, iA, ai int32
	var bt, bu, bv, bw, iB, iC, aW, aX, iD, iE, bx, iF, iG, by, iH, iI int32
	var iJ, iK, iL, iM, iN, q, w, iO, iP, bz, iQ, iR, bA, iS, iT, bB int32
	var iU, iV, iW, bC, nq, nr, ns, bD, iX, iY, bE, iZ, i0, bF, i1, i2 int32
	var i3, aY int32
	var nt, nu, nv, nw, i4, i5 int64
	var nx float64
	_, _, _ = jf, ji, ns
	bG = 0
	i6 = m.G0
	b = i6 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = m.G1
	nt = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nu
	if l3 == bG {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bH < 0 {
		goto t
	}
	if bH == 0 {
		goto W
	}
	switch l2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 46696
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw + 30434
	jf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bt
	}
	cU = aw + 6331
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	if l2 < 2 {
		goto bv
	}
	cV = 3
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	jg = m.G10
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = m.Env.PyErr_Format(m, jh, aw+123345, b)
	a = m.M
k:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == 0 {
		goto u
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iZ {
		goto u
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = i0
	if i0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
u:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bF == 0 {
		goto v
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < i1 {
		goto v
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = i2
	if i2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
v:
	i3 = m.G1
	Fn10781(m, i3+46520, 1282, i3+933)
	a = m.M
	aY = 0
l:
	m.G0 = b + 128
	return aY
t:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bD == 0 {
		goto k
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iX {
		goto k
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iY
	if iY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto k
aa:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bC + 46696
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC + 30434
	nq = m.G10
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, bC+123345, b+32)
	a = m.M
	goto t
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(bP)+84))
	jk = m.G38
	if bP == jk {
		goto m
	}
	if jj&134217728 != 0 {
		goto m
	}
	jl = m.G38
	jm = m.Env.PyType_IsSubtype(m, bP, jl)
	a = m.M
	if jm != 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jn = m.G82
	if a1 == jn {
		goto m
	}
	jo = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[43])))
	jp = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if cY == 0 {
		goto by
	}
	jq = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, a1, cX)
	a = m.M
	Y = jq
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	bQ = 1285
	a2 = 0
	if Y == a2 {
		f = e
		g = a2
		h = bQ
		goto a
	}
	js = m.G1
	ax = m.Env.PyObject_Repr(m, Y)
	a = m.M
	if ax != 0 {
		goto bA
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	f = e
	g = cZ
	h = bQ
a:
	ix = 0
	Q = ix
	R = ix
	S = f
	T = g
	U = h
f:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if iy == 0 {
		ai = Q
		bt = R
		bu = S
		bv = T
		bw = U
		goto w
	}
	aQ = Q
	aR = R
	aS = iy
	aT = S
	aU = T
	aV = U
ab:
	iz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iz {
		ai = aQ
		bt = aR
		bu = aT
		bv = aU
		bw = aV
		goto w
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iA
	if iA != 0 {
		ai = aQ
		bt = aR
		bu = aT
		bv = aU
		bw = aV
		goto w
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ai = aQ
	bt = aR
	bu = aT
	bv = aU
	bw = aV
w:
	if ai == 0 {
		goto x
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iB {
		goto x
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iC
	if iC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	aW = bt
	aX = bv
	iD = bu
	iE = bw
bB:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bx == 0 {
		goto y
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iF {
		goto y
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iG
	if iG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
y:
	by = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if by == 0 {
		goto z
	}
	iH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iH {
		goto z
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iI
	if iI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto A
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aX == 0 {
		goto B
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iL {
		goto B
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iM
	if iM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
B:
	iN = m.G1
	Fn10781(m, iN+46520, iE, iN+933)
	a = m.M
	q = 0
	w = iD
d:
	iO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iO {
		goto ac
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iP
	if iP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bz == 0 {
		goto C
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iQ {
		goto C
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = iR
	if iR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bA == 0 {
		goto D
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iS {
		goto D
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iT
	if iT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bB == 0 {
		aY = q
		goto l
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iU {
		aY = q
		goto l
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iV
	if iV != 0 {
		aY = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	aY = q
	goto l
W:
	switch l2 + -2 {
	case 0:
		bM = bG
		goto ad
	case 1:
		goto bC
	default:
		goto bs
	}
X:
	i7 = m.G1
	i8 = Fn10947(m, l3, l1+l2<<2, b+64, b+80, l2, bH, i7+46696)
	a = m.M
	if i8 < 0 {
		goto t
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cM != 0 {
		aZ = cM
		goto bD
	}
	i9 = m.G5
	cN = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < cN {
		goto bE
	}
	ja = m.G5
	*(*int32)(unsafe.Add(a, uint32(ja))) = cN + 1
bE:
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cO
	aZ = cO
bD:
	if 1 < uint32(l2) {
		e = aZ
		goto g
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if jb == 0 {
		iW = l2
		goto aa
	}
	bL = l2 + 1
	if bL == 2 {
		e = aZ
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b+80+bL<<2)))
	if jc == 0 {
		iW = bL
		goto aa
	}
	e = aZ
	goto g
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cL {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cL + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto X
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cK {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cK + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	goto Y
br:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cJ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cJ + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	goto Z
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cR {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cR + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	if bM != 0 {
		e = bM
		goto g
	}
	jd = m.G5
	cS = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < cS {
		goto bK
	}
	je = m.G5
	*(*int32)(unsafe.Add(a, uint32(je))) = cS + 1
bK:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cT
	e = cT
	goto g
bC:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cP {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cP + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a0
	bM = a0
	goto ad
bt:
	cU = aw + 7301
	goto bu
bv:
	cV = 2
	goto bw
c:
	aW = 0
	aX = I
	iD = J
	iE = K
	goto bB
m:
	jA = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[44])))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if db == 0 {
		goto bM
	}
	jC = m.T0[db].(func(*base.Module, int32, int32) int32)(m, c, da)
	a = m.M
	x = jC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	dc = 0
	if x != 0 {
		goto bO
	}
	I = dc
	J = e
	K = 1287
	goto c
by:
	jr = m.Env.PyObject_GetAttr(m, a1, cX)
	a = m.M
	Y = jr
	goto bz
bA:
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[45])))
	ju = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	jv = m.G17
	if ju != jv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	ay = ax
bQ:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c0 {
		goto ae
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c1
	if c1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ae:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[46])))
	ak = m.Env.PyUnicode_Concat(m, jx, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	c2 = 1284
	if ak == 0 {
		f = e
		g = a2
		h = c2
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
af:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	jy = m.G10
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	al = Fn10786(m, jz, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ag:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	if al == c7 {
		f = e
		g = bS
		h = c2
		goto a
	}
	a3 = 0
	Fn10831(m, al, a3, a3, a3)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		goto ah
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = a3
	J = e
	K = 1284
	goto c
bP:
	bR = Fn10985(m, ax, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	if bR == 0 {
		f = e
		g = a2
		h = bQ
		goto a
	}
	ay = bR
	goto bQ
bM:
	jD = m.Env.PyObject_GetAttr(m, c, da)
	a = m.M
	x = jD
	goto bN
bO:
	jE = m.G31
	if x == jE {
		goto ai
	}
	jF = m.G30
	if x == jF {
		goto ai
	}
	jG = m.G5
	if x != jG {
		goto bR
	}
ai:
	jH = m.G31
	df = base.B2i32(x == jH)
bS:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	if df == 0 {
		d = e
		goto ak
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = di + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	dj = 0
	jI = m.G5
	dk = Fn11084(m, e, jI)
	a = m.M
	if dj <= dk {
		goto bU
	}
	dl = 0
	aQ = dj
	aR = dl
	aS = e
	aT = e
	aU = dl
	aV = 1288
	goto ab
bR:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dd <= de {
		df = de
		goto bS
	}
	f = e
	g = dd
	h = 1287
	goto a
al:
	f = iv
	g = 0
	h = iw
	goto a
ak:
	kc = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[47])))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if dQ == 0 {
		goto bV
	}
	ke = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, c, dP)
	a = m.M
	y = ke
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = y
	dR = 1293
	if y == 0 {
		I = dc
		J = d
		K = dR
		goto c
	}
	kg = m.G31
	if y == kg {
		goto am
	}
	kh = m.G30
	if y == kh {
		goto am
	}
	ki = m.G5
	if y != ki {
		goto bX
	}
am:
	kj = m.G31
	dU = base.B2i32(y == kj)
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto an
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	if dU == dX {
		goto ao
	}
	kk = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[44])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if dZ == 0 {
		goto bZ
	}
	km = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	z = km
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	if z != 0 {
		goto b1
	}
	I = 0
	J = d
	K = dR
	goto c
bU:
	if dk == 0 {
		goto b2
	}
	jJ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[44])))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dn == 0 {
		goto b3
	}
	jL = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	Z = jL
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	do = 1288
	if Z == 0 {
		iv = e
		iw = do
		goto al
	}
	dp = 0
	dq = Fn11084(m, e, Z)
	a = m.M
	if dq < dp {
		f = e
		g = dp
		h = do
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto aq
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dv
	if dq == dv {
		goto n
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	jN = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[44])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if dy == dw {
		goto b5
	}
	jP = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	j = jP
b6:
	bT = 1290
	a4 = 0
	if j == a4 {
		f = e
		g = a4
		h = bT
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jR = m.G17
	if bU != jR {
		goto b7
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bV {
		dA = bV
		goto b8
	}
	dz = bV + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dz
	dA = dz
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	aA = j
	bW = dA
b9:
	if 1073741823 < bW {
		goto ar
	}
	dB = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[48])))
	aB = m.Env.PyUnicode_Concat(m, j5, aA)
	a = m.M
	if aB == 0 {
		f = e
		g = a4
		h = bT
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dC {
		goto as
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dD
	if dD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bX
	dE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	j6 = m.G25
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	am = Fn10786(m, j7, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	Fn10759(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bX
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if am != 0 {
		goto ca
	}
	f = e
	g = bX
	h = 1289
	goto a
n:
	j8 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[44])))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if dM == 0 {
		goto cb
	}
	ka = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	a6 = ka
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 != 0 {
		goto cd
	}
	I = 0
	J = e
	K = 1291
	goto c
b2:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto n
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto n
b3:
	jM = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	Z = jM
	goto b4
b5:
	jQ = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	j = jQ
	goto b6
b7:
	jS = m.G36
	if bU != jS {
		goto ce
	}
	jT = m.G36
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+44))
	jV = m.T0[jU].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	az = jV
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	if az != 0 {
		goto cf
	}
	Q = j
	R = 0
	S = e
	T = a4
	U = bT
	goto f
ce:
	jW = m.G35
	if bU == jW {
		jX = m.G35
		jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
		jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		az = jZ
		goto au
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[45])))
	j2 = m.Env.PyObject_Format(m, j, j1)
	a = m.M
	az = j2
	goto au
cf:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = az
	bW = j3
	goto b9
ca:
	a5 = 0
	Fn10831(m, am, a5, a5, a5)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dH {
		goto av
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	I = a5
	J = e
	K = 1289
	goto c
cb:
	kb = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	a6 = kb
	goto cc
cd:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto aw
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	d = a6
	goto ak
bV:
	kf = m.Env.PyObject_GetAttr(m, c, dP)
	a = m.M
	y = kf
	goto bW
ax:
	f = d
	g = iu
	h = 1293
	goto a
bX:
	dS = 0
	dT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dT < dS {
		iu = dS
		goto ax
	}
	dU = dT
	goto bY
ay:
	f = d
	g = 0
	h = 1294
	goto a
az:
	it = 0
	Q = ir
	R = it
	S = d
	T = it
	U = is
	goto f
aA:
	f = d
	g = 0
	h = 1295
	goto a
ao:
	lb = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[49])))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if e7 == 0 {
		goto cg
	}
	ld = m.T0[e7].(func(*base.Module, int32, int32) int32)(m, c, e6)
	a = m.M
	A = ld
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	e8 = 1299
	if A == 0 {
		iv = d
		iw = e8
		goto al
	}
	lf = m.G31
	if A == lf {
		goto aB
	}
	lg = m.G30
	if A == lg {
		goto aB
	}
	lh = m.G5
	if A != lh {
		goto ci
	}
aB:
	li = m.G31
	fb = base.B2i32(A == li)
cj:
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if fb != 0 {
		goto h
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	b3 = lj
ck:
	ad = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ad == 0 {
		goto cl
	}
	lk = m.G5
	if ad != lk {
		goto cm
	}
cl:
	fe = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if fe != 0 {
		b3 = fe
		goto ck
	}
	b4 = 0
	aG = b4
	l = b4
	n = b4
cn:
	lm = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[50])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if fi == 0 {
		goto co
	}
	lo = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, c, fh)
	a = m.M
	r = lo
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	if r != 0 {
		goto cq
	}
	aJ = 1302
o:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fX
	P = aJ
p:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	fY = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if fY == b9 {
		i = b9
		goto cr
	}
	lP = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	i = lP
cr:
	lQ = m.G80
	ae = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = m.G79
	if i == ae {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(lR)))
	if i == C {
		goto E
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+84))
	if -1 < lT {
		goto aD
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lU&64 == 0 {
		goto aD
	}
	if ae == 0 {
		goto cs
	}
	aK = 1
	if i == ae {
		t = aK
		goto b
	}
	if i == C {
		t = aK
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ca != 0 {
		goto ct
	}
	cb = i
cu:
	if cb == 0 {
		goto cv
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cb)+128))
	if fZ != ae {
		cb = fZ
		goto cu
	}
	t = aK
b:
	bc = t
F:
	f8 = bc
cw:
	if f8 == 0 {
		goto cx
	}
E:
	f9 = m.G1
	Fn10781(m, f9+46520, P, f9+933)
	a = m.M
	Fn10782(m, o, b+120, b+116, b+124)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ga {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ga + 1
cy:
	l4 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[51])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if gc == 0 {
		goto cz
	}
	l6 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, gb)
	a = m.M
	af = l6
cA:
	ck = 1308
	if af != 0 {
		goto cB
	}
	at = c
	au = 0
	av = ck
aE:
	ik = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = aG
	if bs == 0 {
		goto G
	}
	il = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < il {
		goto G
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = im
	if im != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if l == 0 {
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < in {
		goto H
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = io
	if io != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	aP = 0
	if n == aP {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	ip = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ip {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iq
	if iq != 0 {
		Q = aP
		R = at
		S = d
		T = au
		U = av
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	Q = aP
	R = at
	S = d
	T = au
	U = av
	goto f
bZ:
	kn = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	z = kn
	goto b0
b1:
	ko = m.G31
	if z == ko {
		goto aF
	}
	kp = m.G30
	if z == kp {
		goto aF
	}
	kq = m.G5
	if z != kq {
		goto cC
	}
aF:
	kr = m.G31
	d2 = base.B2i32(z == kr)
cD:
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto aG
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aG:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d5
	if d2 == d5 {
		goto ao
	}
	ks = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[47])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if d7 == 0 {
		goto cE
	}
	ku = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	aa = ku
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	if aa != 0 {
		goto cG
	}
	I = 0
	J = d
	K = 1294
	goto c
cC:
	d0 = 0
	d1 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d1 < d0 {
		iu = d0
		goto ax
	}
	d2 = d1
	goto cD
cE:
	kv = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	aa = kv
	goto cF
cG:
	d8 = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[52])))
	bY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[53])))
	kx = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, kw, bY, kx)
	a = m.M
	if aC == 0 {
		goto cH
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d9 {
		N = aC
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = d9 + 1
	N = aC
aH:
	kB = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[54])))
	kC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if ed == 0 {
		goto cI
	}
	kD = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, N, ec)
	a = m.M
	ab = kD
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ee = 1294
	if ab == 0 {
		ir = N
		is = ee
		goto az
	}
	ef = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	eh = 0
	ei = Fn11058(m, aa, ab)
	a = m.M
	if ei < eh {
		f = d
		g = eh
		h = ee
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < el {
		goto aK
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = em
	if em != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	if ei == en {
		goto I
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eo
	ep = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[52])))
	bZ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	kG = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kF, bZ, kG)
	a = m.M
	if aD == eo {
		goto cK
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eq {
		O = aD
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eq + 1
	O = aD
aL:
	kK = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[56])))
	kL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if eu == 0 {
		goto cL
	}
	kM = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, O, et)
	a = m.M
	F = kM
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ev = 1295
	if F == 0 {
		ir = O
		is = ev
		goto az
	}
	ew = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ew {
		goto aM
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ex
	if ex != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aM:
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kP = m.G43
	if kO == kP {
		goto cN
	}
	an = 0
	aE = F
	eC = b + 68
	eD = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	aF = Fn10786(m, aE, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	if an == 0 {
		goto J
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto J
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eH {
		goto aN
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eI
	if eI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eJ
	if aF == eJ {
		f = d
		g = eG
		h = ev
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eK {
		goto I
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eL
	if eL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
I:
	kS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[47])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eN == 0 {
		goto cP
	}
	kU = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	k = kU
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	b0 = 1296
	b1 = 0
	if k == b1 {
		f = d
		g = b1
		h = b0
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kW = m.G36
	kX = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[58])))
	if eO != kW {
		goto cR
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if b2&1 == 0 {
		goto cS
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eP {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	ap = ao
cU:
	eU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eU {
		goto aO
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eV
	if eV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aO:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eW
	k7 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(k8)+76))
	if eY == eW {
		goto cV
	}
	k9 = m.T0[eY].(func(*base.Module, int32, int32, int32) int32)(m, c, eX, ap)
	a = m.M
	eZ = k9
cW:
	e0 = 0
	if eZ < e0 {
		f = d
		g = e0
		h = b0
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e1 {
		goto aP
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e2
	if e2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		q = e3
		w = d
		goto d
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	q = e5
	w = d
	goto d
cH:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cX
	}
	ky = m.G11
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_GivenExceptionMatches(m, ea, kz)
	a = m.M
	if kA == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	eb = Fn10802(m, bY)
	a = m.M
	if eb == 0 {
		goto ay
	}
	N = eb
	goto aH
cI:
	kE = m.Env.PyObject_GetAttr(m, N, ec)
	a = m.M
	ab = kE
	goto cJ
cK:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto cY
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, er, kI)
	a = m.M
	if kJ == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	es = Fn10802(m, bZ)
	a = m.M
	if es == 0 {
		goto aA
	}
	O = es
	goto aL
cL:
	kN = m.Env.PyObject_GetAttr(m, O, et)
	a = m.M
	F = kN
	goto cM
cN:
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ey {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ey + 1
cZ:
	ez = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ez {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ez + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	eA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eA {
		goto aQ
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aQ:
	an = a7
	aE = a8
	eC = b + 64
	eD = 2
	goto cO
cP:
	kV = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	k = kV
	goto cQ
i:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	if ac == 0 {
		f = d
		g = b1
		h = b0
		goto a
	}
	ap = ac
	goto cU
c1:
	eS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eQ != 0 {
		goto c2
	}
	eT = eS
c3:
	k6 = m.Env.PyLong_FromLong(m, eT+1)
	a = m.M
	ac = k6
	goto i
cR:
	k3 = m.G35
	if eO != k3 {
		goto c4
	}
	nx = *(*float64)(unsafe.Add(a, uint32(k)+8))
	k4 = m.Env.PyFloat_FromDouble(m, base.F64_add(nx, float64(1)))
	a = m.M
	ac = k4
	goto i
cS:
	eQ = b2 & 2
	eR = int32(uint32(b2) >> 3)
	if eR == 1 {
		goto c1
	}
	if eR != 2 {
		goto c5
	}
	nv = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	i4 = nv<<30 | nw
	if eQ != 0 {
		goto c6
	}
	i5 = i4
c7:
	kY = m.Env.PyLong_FromLongLong(m, i5+1)
	a = m.M
	ac = kY
	goto i
c5:
	kZ = m.G36
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+48))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, k, ao)
	a = m.M
	ac = k2
	goto i
c6:
	i5 = 0 - i4
	goto c7
c4:
	k5 = m.Env.PyNumber_InPlaceAdd(m, k, ao)
	a = m.M
	ac = k5
	goto i
c2:
	eT = 0 - eS
	goto c3
cV:
	la = m.Env.PyObject_SetAttr(m, c, eX, ap)
	a = m.M
	eZ = la
	goto cW
cg:
	le = m.Env.PyObject_GetAttr(m, c, e6)
	a = m.M
	A = le
	goto ch
ci:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fa < e9 {
		f = d
		g = e9
		h = e8
		goto a
	}
	fb = fa
	goto cj
aR:
	at = 0
	au = ii
	av = ij
	goto aE
aS:
	ii = 0
	ij = ih
	goto aR
e:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Fn10783(m, o, l, aG, n)
	a = m.M
	np = m.G5
	q = np
	w = d
	goto d
aT:
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ie
	ig = b + 92
	if ie != 0 {
		X = ig
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	X = ig
	goto e
aU:
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ib
	ic = b + 112
	if ib != 0 {
		X = ic
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	X = ic
	goto e
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	if bn != 0 {
		goto c8
	}
	f = d
	g = 0
	h = 1320
	goto a
c9:
	m1 = m.Env.PyObject_GetAttr(m, c, gE)
	a = m.M
	bn = m1
	goto aV
cx:
	gG = *(*int32)(unsafe.Add(a, uint32(o)+88))
	mh = m.G67
	cl = 0
	if gG == cl {
		cw = cl
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	G = *(*int32)(unsafe.Add(a, uint32(mh)))
	if V == G {
		goto da
	}
	mi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(mi)+84))
	if gH&67108864 == 0 {
		goto db
	}
	mj = Fn10800(m, V, G)
	a = m.M
	cq = mj
aW:
	if cq == 0 {
		goto dc
	}
da:
	gO = m.G1
	Fn10781(m, gO+46520, P, gO+933)
	a = m.M
	Fn10782(m, o, b+124, b+116, b+120)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gP + 1
dd:
	mq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[59])))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gR == 0 {
		goto de
	}
	ms = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, c, gQ)
	a = m.M
	D = ms
df:
	if D == 0 {
		goto aX
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gS + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bi = m.Env.PyObject_VectorcallMethod(m, mv, b+64, int32(-2147483646), int32(0))
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gT {
		goto L
	}
	cr = gT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		gV = cr
		goto dh
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gU {
		goto L
	}
	gV = gU
dh:
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	if bi == 0 {
		goto aX
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gX {
		goto aY
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gY
	if gY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aY:
	mw = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < gZ {
		goto di
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = gZ + 1
di:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < g0 {
		goto aZ
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = g1
	if g1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	g2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g2 {
		goto a0
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = g3
	if g3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if g4 < 1073741824 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	X = b + 92
	goto e
h:
	me = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[49])))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if gF == 0 {
		goto c9
	}
	mg = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, c, gE)
	a = m.M
	bn = mg
	goto aV
cm:
	ff = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ff {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ff + 1
dk:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fg {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fg + 1
dl:
	ll = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	aG = ad
	l = b5
	n = ll
	goto cn
co:
	lp = m.Env.PyObject_GetAttr(m, c, fh)
	a = m.M
	r = lp
	goto cp
cq:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lq = m.G9
	lr = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[61])))
	if fj == lq {
		goto dm
	}
	ls = m.G28
	if fj != ls {
		goto dn
	}
dm:
	lt = Fn11085(m, r, fk)
	a = m.M
	p = lt
do:
	if p == 0 {
		goto dp
	}
	fl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fl {
		goto a1
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fm
	if fm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a1:
	lv = m.G31
	if p == lv {
		goto a2
	}
	lw = m.G30
	if p == lw {
		goto a2
	}
	lx = m.G5
	if p != lx {
		goto dq
	}
a2:
	ly = m.G31
	fo = base.B2i32(p == ly)
dr:
	fp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fp {
		goto a3
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fq
	if fq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a3:
	lz = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[62])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fo == 0 {
		goto ds
	}
	if ba == 0 {
		goto dt
	}
	lB = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	B = lB
du:
	fr = 1303
	if B == 0 {
		aJ = fr
		goto o
	}
	fs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fs {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fs + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	aH = m.Env.PyObject_VectorcallMethod(m, lE, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	if ft < 1073741824 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
M:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fx
	if aH == fx {
		aJ = fr
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fy {
		goto q
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fz
	if fz == 0 {
		fJ = aH
		goto a4
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	lJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < fK {
		goto dx
	}
	lK = m.G5
	*(*int32)(unsafe.Add(a, uint32(lK))) = fK + 1
dx:
	fL = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bb = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = aG
	if bb == 0 {
		goto N
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fM {
		goto N
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fN
	if fN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
N:
	if l == 0 {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fO {
		goto O
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fP
	if fP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	lL = m.G5
	if n == 0 {
		q = lL
		w = d
		goto d
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(n)))
	lM = m.G5
	if 1073741823 < fQ {
		q = lM
		w = d
		goto d
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fR
	lN = m.G5
	if fR != 0 {
		q = lN
		w = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	lO = m.G5
	q = lO
	w = d
	goto d
dn:
	lu = m.Env.PyObject_GetItem(m, r, fk)
	a = m.M
	p = lu
	goto do
dp:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fU
	b8 = 1302
	fV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fV {
		P = b8
		goto p
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fW
	if fW != 0 {
		P = b8
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	P = b8
	goto p
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fS {
		goto a5
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fT
	if fT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	P = 1302
	goto p
dq:
	fn = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fn < 0 {
		goto dy
	}
	fo = fn
	goto dr
a4:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	goto q
ds:
	if ba == 0 {
		goto dz
	}
	lF = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	s = lF
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	fA = 1305
	if s == 0 {
		aJ = fA
		goto o
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fB {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fB + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aI = m.Env.PyObject_VectorcallMethod(m, lI, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	fC = *(*int32)(unsafe.Add(a, uint32(s)))
	if fC < 1073741824 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
P:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fG
	if aI == fG {
		aJ = fA
		goto o
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fH {
		goto q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fI
	if fI != 0 {
		goto q
	}
	fJ = aI
	goto a4
dt:
	lC = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	B = lC
	goto du
dw:
	b6 = ft + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b6
	if b6 == 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fv = b6
dE:
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	if fw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto M
dD:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu
	goto dE
dz:
	lG = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	s = lG
	goto dA
dC:
	b7 = fC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 == 0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fE = b7
dG:
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fF
	if fF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto P
dF:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD
	goto dG
aD:
	lY = m.Env.PyErr_GivenExceptionMatches(m, i, ae)
	a = m.M
	if lY != 0 {
		goto E
	}
	lZ = m.Env.PyErr_GivenExceptionMatches(m, i, C)
	a = m.M
	f8 = lZ
	goto cw
cs:
	f3 = 1
	if i == C {
		t = f3
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cg == 0 {
		goto dH
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if 1 <= f4 {
		goto dI
	}
	bc = 0
	goto F
cv:
	lV = m.G14
	if ae == lV {
		t = aK
		goto b
	}
	cf = i
dJ:
	if cf == 0 {
		goto dK
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cf)+128))
	if f2 != C {
		cf = f2
		goto dJ
	}
	t = aK
	goto b
ct:
	f0 = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if !(1 <= f0) {
		bc = 0
		goto F
	}
	cc = ca + 16
	cd = f0 + -1
dL:
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = base.B2i32(f1 == ae) | base.B2i32(f1 == C)
	if ce != 0 {
		t = ce
		goto b
	}
	if cd != 0 {
		cc = cc + 4
		cd = cd + -1
		goto dL
	}
	t = ce
	goto b
dK:
	lW = m.G14
	bc = base.B2i32(C == lW)
	goto F
dH:
	cj = i
dM:
	if cj == 0 {
		goto dN
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(cj)+128))
	if f7 != C {
		cj = f7
		goto dM
	}
	t = f3
	goto b
dI:
	ch = cg + 16
	ci = f4 + -1
dO:
	f5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	f6 = base.B2i32(f5 == C)
	if f5 == C {
		t = f6
		goto b
	}
	if ci != 0 {
		ch = ch + 4
		ci = ci + -1
		goto dO
	}
	t = f6
	goto b
dN:
	lX = m.G14
	t = base.B2i32(C == lX)
	goto b
cz:
	l7 = m.Env.PyObject_GetAttr(m, c, gb)
	a = m.M
	af = l7
	goto cA
cB:
	l8 = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[65])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if ge == 0 {
		goto dP
	}
	ma = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	aq = ma
dQ:
	if aq == 0 {
		at = c
		au = af
		av = ck
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bd = m.Env.PyObject_VectorcallMethod(m, md, b+64, int32(-2147483645), int32(0))
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gf {
		goto a6
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gg
	if gg != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	gh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gh {
		goto a7
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gi
	if gi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	gj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gj {
		goto a8
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gk
	if gk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a8:
	if bd == 0 {
		ih = ck
		goto aS
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gl {
		goto a9
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gm
	if gm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a9:
	be = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if be == 0 {
		goto Q
	}
	gn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gn {
		goto Q
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gp
	if gp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
Q:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gq
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == gq {
		goto R
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gr {
		goto R
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gs
	if gs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
R:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gt
	bg = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bg == gt {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gu {
		goto S
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gv
	if gv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
S:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aG
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	if bh == gx {
		goto T
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gy {
		goto T
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gz
	if gz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gA {
		goto U
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gB
	if gB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gD
	if gD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
dP:
	mb = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	aq = mb
	goto dQ
V:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(cB))) = bm
	*(*int32)(unsafe.Add(a, uint32(cE))) = bm
	*(*int32)(unsafe.Add(a, uint32(cC))) = bm
	ii = bm
	ij = cD
	goto aR
K:
	mF = m.G75
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.G74
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn10835(m, cw, mI, mG)
	a = m.M
	if mJ == 0 {
		goto dR
	}
	g9 = m.G1
	Fn10781(m, g9+46520, P, g9+933)
	a = m.M
	ha = b + 120
	hb = b + 116
	hc = b + 124
	Fn10782(m, o, ha, hb, hc)
	a = m.M
	mK = m.Env.PyThreadState_Get(m)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10827(m, mK, mL, mM, mN)
	a = m.M
	cB = hb
	cC = hc
	cD = 1313
	cE = ha
	goto V
dc:
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if g8 == 0 {
		cw = cl
		goto K
	}
	mE = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	cw = mE
	goto K
db:
	mk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if -1 < ml {
		goto r
	}
	if -1 < gH {
		goto r
	}
	mm = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if mm&1073741824 == 0 {
		goto r
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if mn&64 == 0 {
		goto r
	}
	gI = 1
	if V == G {
		aL = gI
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cm == 0 {
		goto dS
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if 1 <= gJ {
		goto dT
	}
	gN = 0
dU:
	cq = gN
	goto aW
r:
	mp = m.Env.PyErr_GivenExceptionMatches(m, V, G)
	a = m.M
	cq = mp
	goto aW
j:
	gN = aL
	goto dU
dS:
	cp = V
dV:
	if cp == 0 {
		goto dW
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cp)+128))
	if gM != G {
		cp = gM
		goto dV
	}
	aL = gI
	goto j
dT:
	cn = cm + 16
	co = gJ + -1
dX:
	gK = *(*int32)(unsafe.Add(a, uint32(cn)))
	gL = base.B2i32(gK == G)
	if gK == G {
		aL = gL
		goto j
	}
	if co != 0 {
		cn = cn + 4
		co = co + -1
		goto dX
	}
	aL = gL
	goto j
dW:
	mo = m.G14
	aL = base.B2i32(G == mo)
	goto j
de:
	mt = m.Env.PyObject_GetAttr(m, c, gQ)
	a = m.M
	D = mt
	goto df
aX:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn10976(m, bj, b+100, b+96, b+92)
	a = m.M
	Fn10782(m, bj, b+112, b+108, b+104)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g6 {
		goto ba
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g7
	if g7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ba:
	my = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10783(m, bj, my, mz, mA)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn10827(m, bj, mB, mC, mD)
	a = m.M
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cB = b + 96
	cC = b + 92
	cD = 1310
	cE = b + 100
	goto V
dj:
	cu = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cu
	if cu != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		id = cu
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if g5 <= 1073741823 {
		id = g5
		goto aT
	}
	X = b + 92
	goto e
dR:
	mO = m.G70
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = Fn10780(m, o, mP)
	a = m.M
	if mQ == 0 {
		ih = P
		goto aS
	}
	hd = m.G1
	Fn10781(m, hd+46520, P, hd+933)
	a = m.M
	Fn10782(m, o, b+124, b+116, b+120)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	he = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < he {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = he + 1
dY:
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hf + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	hg = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, mS, b+64, int32(-2147483645), int32(0))
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto bb
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bb:
	if bk == 0 {
		goto d0
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hj {
		goto bc
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hk
	if hk != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bc:
	mT = m.G5
	hl = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < hl {
		goto d1
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = hl + 1
d1:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hm {
		goto bd
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hn
	if hn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ho = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ho {
		goto be
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = hp
	if hp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(v)))
	if hq < 1073741824 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	X = b + 112
	goto e
d0:
	bl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn10976(m, bl, b+104, b+108, b+112)
	a = m.M
	Fn10782(m, bl, b+92, b+96, b+100)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hs {
		goto bf
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ht
	if ht != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bf:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn10783(m, bl, mV, mW, mX)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10827(m, bl, mY, mZ, m0)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = b + 108
	cC = b + 112
	cD = 1315
	cE = b + 104
	goto V
d2:
	cz = hq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
		ia = cz
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(v)))
	if hr <= 1073741823 {
		ia = hr
		goto aU
	}
	X = b + 112
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	m2 = m.G37
	cF = Fn10786(m, m2, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	hu = 1320
	if cF == aM {
		I = aM
		J = d
		K = hu
		goto c
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	if bo == 0 {
		I = aM
		J = d
		K = hu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = cF
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hv {
		E = bn
		H = bo
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hv + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	E = m3
	H = m4
d3:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = d
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hw
	m5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m6 = m.G20
	if m5 != m6 {
		goto d4
	}
	hx = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if hx <= bp {
		goto bg
	}
	if bp <= hx>>1 {
		goto bg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hy {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hy + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bp + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(m7+bp<<2))) = H
s:
	hD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hF {
		goto bi
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hG
	if hG != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bi:
	nb = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[69])))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if hI == 0 {
		goto d6
	}
	nd = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	W = nd
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W != 0 {
		goto d8
	}
	I = 0
	J = d
	K = 1321
	goto c
bj:
	f = d
	g = h9
	h = 1320
	goto a
d4:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	hA = 0
	bq = m.Env.PyObject_VectorcallMethod(m, na, b+64, int32(-2147483646), hA)
	a = m.M
	if bq == hA {
		h9 = hw
		goto bj
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hB {
		goto s
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hC
	if hC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto s
bg:
	hz = 0
	m8 = m.Env.PyList_Append(m, E, H)
	a = m.M
	if hz <= m8 {
		goto s
	}
	h9 = hz
	goto bj
d6:
	ne = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	W = ne
	goto d7
d8:
	hJ = m.Env.PyObject_Size(m, aj)
	a = m.M
	if hJ == -1 {
		cG = 0
		aQ = cG
		aR = cG
		aS = W
		aT = d
		aU = cG
		aV = 1321
		goto ab
	}
	ar = m.Env.PyLong_FromSsize_t(m, hJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	aN = 1321
	br = 0
	if ar == br {
		f = d
		g = br
		h = aN
		goto a
	}
	nf = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[71])))
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(ng)+72))
	if hL == 0 {
		goto d9
	}
	nh = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, c, hK)
	a = m.M
	ag = nh
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if ag == 0 {
		f = d
		g = br
		h = aN
		goto a
	}
	as = Fn11086(m, ar, ag)
	a = m.M
	if as == 0 {
		f = d
		g = br
		h = aN
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hM {
		goto bk
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hN
	if hN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bk:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hP {
		goto bl
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hQ
	if hQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bl:
	ah = Fn11013(m, W, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	if ah != 0 {
		goto eb
	}
	Q = as
	R = 0
	S = d
	T = hO
	U = aN
	goto f
d9:
	ni = m.Env.PyObject_GetAttr(m, c, hK)
	a = m.M
	ag = ni
	goto ea
eb:
	hR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hR {
		goto bm
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hS
	if hS != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hT {
		goto bn
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hU
	if hU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bn:
	nj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[69])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nk)+76))
	if hW == 0 {
		goto ec
	}
	nl = m.T0[hW].(func(*base.Module, int32, int32, int32) int32)(m, c, hV, ah)
	a = m.M
	hX = nl
ed:
	hY = 0
	if hX < hY {
		f = d
		g = hY
		h = aN
		goto a
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hZ {
		goto bo
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = h0
	if h0 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h1 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h1 + 1
ee:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, no, b+64, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h2 {
		goto bp
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h3
	if h3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	if aO != 0 {
		goto ef
	}
	f = d
	g = cH
	h = 1322
	goto a
ec:
	nm = m.Env.PyObject_SetAttr(m, c, hV, ah)
	a = m.M
	hX = nm
	goto ed
ef:
	h4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < h4 {
		goto bq
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = h5
	if h5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		q = h6
		w = d
		goto d
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	q = h8
	w = d
	goto d
}
func Fn11091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jD, b, jE, cb, cc, dq, jF, jG, ah, bw, jH, jI, jJ, bx, dr int32
	var c, C, D, E, jK, ds, jL, dt, jM, jN, F, du, cd, jO, jP, jQ int32
	var jR, dv, dw, dx, dy, dz, jS, dA, jT, dB, jU, jV, u, R, dC, dD int32
	var jW, jX, h, dE, ce, dF, dG, dH, P, dI, jY, jZ, dJ, dK, a4, dL int32
	var j0, dM, cf, dN, dO, a5, j1, j2, j3, j4, cg, dP, dQ, j5, j6, j7 int32
	var a6, dR, ch, dS, dT, dU, ci, a7, a8, dV, v, dW, dX, cj, j8, ck int32
	var au, a9, dY, dZ, d0, cl, j9, d1, d2, ka, kb, kc, d3, kd, ke, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ba, d, e, ee, ef, eg, eh int32
	var ei, ej, kf, ek, kg, el, kh, ki, ai, av, em, aw, kj, en, kk, eo int32
	var kl, km, aj, ax, ep, eq, er, es, ak, et, eu, ev, ew, ex, kn, ey int32
	var ko, ez, kp, kq, eA, eB, eC, eD, w, kr, cm, al, ks, eE, cn, eF int32
	var co, eG, kt, W, f, g, ku, eH, kv, eI, kw, kx, G, eJ, ky, kz int32
	var eK, kA, kB, kC, n, eL, eM, kD, kE, kF, kG, eN, eO, eP, eQ, kH int32
	var by, kI, bz, kJ, kK, H, eR, eS, kL, kM, bb, eT, cp, eU, eV, eW int32
	var eX, eY, eZ, kN, kO, I, e0, e1, kP, kQ, bc, e2, cq, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, cr, fk int32
	var fl, bd, fm, x, cs, fn, kR, j, kS, am, kT, J, kU, kV, kW, be int32
	var ct, cu, fo, fp, cv, cw, fq, cx, kX, cy, fr, kY, fs, cz, ft, cA int32
	var cB, fu, fv, cC, fw, kZ, y, bA, k0, k1, fx, cD, fy, k2, fz, k3 int32
	var k4, s, cE, cF, fA, an, fB, fC, k5, k6, bB, fD, fE, fF, fG, fH int32
	var fI, ay, fJ, fK, k7, fL, k8, fM, k9, la, Q, az, fN, ao, lb, fO int32
	var lc, fP, ld, le, ap, aA, fQ, fR, fS, fT, aq, fU, fV, fW, fX, lf int32
	var fY, lg, fZ, lh, li, f0, f1, f2, f3, cG, f4, f5, cH, f6, f7, f8 int32
	var bC, f9, ga, gb, bD, gc, gd, ge, gf, gg, gh, gi, k, l, gj, bE int32
	var lj, lk, bf, gk, gl, bF, ll, cI, ar, X, lm, gm, ln, lo, lp, lq int32
	var lr, cJ, gn, cK, gp, ls, gq, cL, gr, lt, lu, cM, lv, cN, gs, lw int32
	var i, lx, as, ly, K, lz, lA, lB, bg, cO, cP, gt, gu, cQ, cR, gv int32
	var cS, lC, cT, gw, lD, gx, cU, gy, cV, cW, gz, gA, cX, gB, lE, z int32
	var bG, lF, lG, gC, gD, gE, aB, bH, bI, lH, lI, bJ, gF, gG, gH, gI int32
	var bK, bL, bM, bN, gJ, gK, gL, lJ, bh, at, Y, lK, gM, lL, lM, lN int32
	var lO, lP, cY, gN, cZ, gO, lQ, gP, c0, gQ, lR, lS, c1, gR, A, gS int32
	var gT, gU, lT, lU, bO, gV, gW, gX, gY, lV, gZ, lW, c2, g0, g1, g2 int32
	var g3, c3, g4, g5, g6, g7, g8, bi, g9, S, c4, lX, ha, hb, c5, hc int32
	var bj, hd, c6, he, hf, lY, hg, lZ, hh, l4, l5, L, hi, l6, l7, l8 int32
	var l9, hj, hk, hl, hm, hn, ma, ho, mb, hp, mc, md, t, c7, c8, hq int32
	var me, hr, mf, hs, mg, mh, aC, mi, mj, bk, ht, hu, hv, hw, hx, hy int32
	var bP, hz, hA, mk, hB, ml, hC, mm, mn, N, hD, mo, mp, mq, mr, hE int32
	var hF, hG, hH, hI, hJ, hK, ms, mt, mu, hL, bl, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, aD, c9, aE, hU, hV, hW, bQ, hX, hY, hZ, h0, h1, h2 int32
	var aF, bR, bS, mv, mw, bT, h3, h4, h5, h6, h7, h8, da, h9, B, ia int32
	var mx, ib, my, ic, mz, mA, O, id, mB, mC, bU, ie, db, ig, ih, ii int32
	var ij, ik, mD, il, mE, dc, im, in, io, ip, dd, iq, ir, is, bm, it int32
	var T, de, mF, iu, iv, df, iw, bn, ix, dg, iy, iz, iA, iB, bo, iC int32
	var iD, bV, iE, iF, iG, iH, mG, iI, mH, iJ, mI, mJ, aG, aH, aI, iK int32
	var aJ, dh, aK, iL, iM, iN, bW, iO, iP, iQ, iR, iS, iT, aL, bX, bY int32
	var mK, mL, bZ, iU, iV, iW, iX, iY, iZ, di, aM, aN, aO, aP, b0, bp int32
	var bq, i0, i1, dj, dk, i2, b1, b2, b3, b4, Z, aa, ab, ac, ad, ae int32
	var af, ag, i3, b5, i4, i5, i6, i7, i8, i9, ja, o, p, q, r, dl int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, U, V, jb, jc, jd, je, aY, aZ int32
	var dm, dn, do, a0, a1, a2, b6, jf, jg, jh, ji, b7, jj, jk, b8, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, br, a3, bs, bt, ju, jv, jw, jx int32
	var b9, jy, jz, jA, jB, ca, mM, mN, mO, jC, bu, bv int32
	var mP int64
	_, _, _, _, _, _, _, _ = jJ, j4, j7, kc, lI, mw, mL, mO
	dp = 0
	jD = m.G0
	b = jD - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	jE = m.G1
	mP = *(*int64)(unsafe.Add(a, uint32(jE)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mP
	if l3 == dp {
		goto as
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto e
	}
	if cb == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 3725
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 123923
	mM = m.G10
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, ca+123345, b+48)
	a = m.M
e:
	jC = m.G1
	Fn10781(m, jC+3674, 1324, jC+933)
	a = m.M
	bu = 0
	bv = b
n:
	m.G0 = bv + 160
	return bu
bE:
	if ah == 0 {
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jA {
		goto e
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jB
	if jB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
y:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	D = C
	E = C
o:
	jK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[49])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if dt == 0 {
		goto bF
	}
	jM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	F = jM
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	du = 1325
	cd = 0
	if F == cd {
		U = du
		V = cd
		goto d
	}
	jO = m.G31
	if F == jO {
		goto au
	}
	jP = m.G30
	if F == jP {
		goto au
	}
	jQ = m.G5
	if F != jQ {
		goto bH
	}
au:
	jR = m.G31
	dx = base.B2i32(F == jR)
bI:
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if dx != 0 {
		goto bJ
	}
	k = E
	l = D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
bK:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, lk, b+112, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto aw
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gl
	if gl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bf != 0 {
		goto bL
	}
	o = k
	p = 1347
	q = bE
	r = l
a:
	dl = 0
	aQ = dl
	aR = b
	aS = o
	aT = p
	aU = q
	aV = dl
	aW = r
	aX = dl
h:
	aY = aQ
	aZ = aR
	dm = aW
	dn = aS
	do = aT
	a0 = aU
	a1 = aV
	a2 = aX
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	if b6 == 0 {
		goto z
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jf {
		goto z
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jg
	if jg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
z:
	if a2 == 0 {
		goto A
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jh {
		goto A
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ji
	if ji != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	if b7 == 0 {
		goto B
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jj {
		goto B
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jk
	if jk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+148))
	if b8 == 0 {
		goto C
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jl {
		goto C
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm
	if jm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	if a0 == 0 {
		goto D
	}
	jn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jn {
		goto D
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jo
	if jo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	if a1 == 0 {
		goto E
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jp {
		goto E
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jq
	if jq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jr {
		goto F
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = js
	if js != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	jt = m.G1
	Fn10781(m, jt+3674, do, jt+933)
	a = m.M
	br = 0
	a3 = aZ
	bs = dm
	bt = dn
bM:
	if bt == 0 {
		goto G
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ju {
		goto G
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jv
	if jv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jw {
		goto H
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jx
	if jx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+108))
	if b9 == 0 {
		bu = br
		bv = a3
		goto n
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jy {
		bu = br
		bv = a3
		goto n
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jz
	if jz != 0 {
		bu = br
		bv = a3
		goto n
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bu = br
	bv = a3
	goto n
as:
	if l2 != 1 {
		goto bD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	c = bx
	goto y
at:
	jF = m.G1
	jG = Fn10947(m, l3, l1+l2<<2, b+112, b+108, l2, cb, jF+3725)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jG < 0 {
		goto bE
	}
	if l2 != 0 {
		c = ah
		goto y
	}
	if ah != 0 {
		c = ah
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw + 3725
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw + 123923
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, bw+123345, b+80)
	a = m.M
	goto e
bC:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	goto at
ay:
	je = 0
	aY = je
	aZ = b
	dm = D
	dn = E
	do = jb
	a0 = jc
	a1 = jd
	a2 = je
	goto ax
d:
	jb = U
	jc = V
	jd = 0
	goto ay
az:
	ja = 0
	aQ = ja
	aR = b
	aS = d
	aT = av
	aU = P
	aV = ja
	aW = e
	aX = aw
	goto h
i:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = W
	if b5 == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i8 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i9
	if i9 != 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aQ = Z
	aR = aa
	aS = ab
	aT = ac
	aU = ad
	aV = ae
	aW = af
	aX = ag
	goto h
q:
	Z = b1
	aa = b
	ab = d
	ac = b2
	ad = b3
	ae = b4
	af = e
	ag = 0
	goto i
K:
	i2 = 0
	b1 = dj
	b2 = dk
	b3 = i2
	b4 = i2
	goto q
aA:
	i1 = 0
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = i1
	ae = i1
	af = e
	ag = Q
	goto i
j:
	i0 = 0
	b1 = i0
	b2 = bp
	b3 = bq
	b4 = i0
	goto q
f:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0
	*(*int32)(unsafe.Add(a, uint32(aM))) = b0
	bp = aO
	bq = b0
	goto j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	Fn10782(m, bm, b+144, b+140, b+136)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aC
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	iN = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dh
	if bW == 0 {
		goto L
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto L
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP
	if iP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iQ {
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iR
	if iR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	if aJ == 0 {
		goto N
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iS {
		goto N
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iT
	if iT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto aD
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if mK == aL {
		goto aD
	}
	mL = m.Env.PyException_SetTraceback(m, bY, aL)
	a = m.M
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = bY
	if bZ == 0 {
		goto O
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iU {
		goto O
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iV
	if iV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if bX == 0 {
		goto P
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iW {
		goto P
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX
	if iX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
P:
	if aL == 0 {
		goto Q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iY {
		goto Q
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iZ
	if iZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = di
	aM = b + 124
	aN = b + 128
	aO = 1338
	aP = b + 132
	goto f
r:
	iK = 0
	aJ = iK
	dh = de
	aK = iK
	goto aB
g:
	br = aG
	a3 = b
	bs = aI
	bt = aH
	goto bM
k:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = W
	if bV == iC {
		goto R
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iE {
		goto R
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iF
	if iF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
R:
	if f == 0 {
		goto S
	}
	iG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iG {
		goto S
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iH
	if iH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	mG = m.G5
	if g == 0 {
		aG = mG
		aH = d
		aI = e
		goto g
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	mH = m.G5
	if 1073741823 < iI {
		aG = mH
		aH = d
		aI = e
		goto g
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iJ
	mI = m.G5
	if iJ != 0 {
		aG = mI
		aH = d
		aI = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	mJ = m.G5
	aG = mJ
	aH = d
	aI = e
	goto g
aE:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	bo = iA
	goto k
s:
	h9 = m.G1
	Fn10781(m, h9+3674, x, h9+933)
	a = m.M
	Fn10782(m, w, b+156, b+152, b+148)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ia = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ia {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ia + 1
bP:
	mx = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[59])))
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if ic == 0 {
		goto bQ
	}
	mz = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	O = mz
bR:
	if O == 0 {
		goto aF
	}
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = id + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bU = m.Env.PyObject_VectorcallMethod(m, mC, b+112, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ie {
		goto T
	}
	db = ie + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		ih = db
		goto bT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ig {
		goto T
	}
	ih = ig
bT:
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ii
	if ii != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if bU == 0 {
		goto aF
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	mD = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < il {
		goto bU
	}
	mE = m.G5
	*(*int32)(unsafe.Add(a, uint32(mE))) = il + 1
bU:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	im = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aI
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iq = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iq {
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ir
	if ir != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if is <= 1073741823 {
		goto bV
	}
	bo = b + 124
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn10782(m, bi, b+124, b+128, b+132)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	hW = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c9
	if bQ == 0 {
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hX {
		goto U
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY
	if hY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
U:
	if aE == 0 {
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if aD == 0 {
		goto W
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h1 {
		goto W
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h2
	if h2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto aM
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mv == aF {
		goto aM
	}
	mw = m.Env.PyException_SetTraceback(m, bS, aF)
	a = m.M
aM:
	bT = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = bS
	if bT == 0 {
		goto X
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h3 {
		goto X
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h4
	if h4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if aF == 0 {
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h7 {
		goto Z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h8
	if h8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = da
	aM = b + 144
	aN = b + 140
	aO = 1343
	aP = b + 136
	goto f
t:
	hT = 0
	aD = hT
	c9 = c4
	aE = hT
	goto aK
bL:
	he = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < he {
		goto aN
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hf
	if hf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	lY = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[49])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hh == 0 {
		goto bW
	}
	l4 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	L = l4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	hi = 1348
	if L == 0 {
		o = k
		p = hi
		q = bE
		r = l
		goto a
	}
	l6 = m.G31
	if L == l6 {
		goto aO
	}
	l7 = m.G30
	if L == l7 {
		goto aO
	}
	l8 = m.G5
	if L != l8 {
		goto bY
	}
aO:
	l9 = m.G31
	hl = base.B2i32(L == l9)
bZ:
	hm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hm {
		goto aP
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hn
	if hn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hl != 0 {
		goto aa
	}
	ma = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[75])))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if hp == 0 {
		goto b0
	}
	mc = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	t = mc
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	c7 = 1349
	c8 = 0
	if t == c8 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hq + 1
b2:
	me = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[51])))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if hs == 0 {
		goto b3
	}
	mg = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	aC = mg
b4:
	if aC == 0 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	bk = m.Env.PyObject_VectorcallMethod(m, mj, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto aQ
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hu
	if hu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hv {
		goto aR
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hw
	if hw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		goto aS
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aS:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bk == bP {
		o = k
		p = c7
		q = bP
		r = l
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto aT
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	mk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[77])))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hC == 0 {
		goto b5
	}
	mm = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, c, hB)
	a = m.M
	N = mm
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	hD = 1350
	if N == 0 {
		o = k
		p = hD
		q = bP
		r = l
		goto a
	}
	mo = m.G31
	if N == mo {
		goto aU
	}
	mp = m.G30
	if N == mp {
		goto aU
	}
	mq = m.G5
	if N != mq {
		goto b7
	}
aU:
	mr = m.G31
	hG = base.B2i32(N == mr)
b8:
	hH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hH {
		goto aV
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hI
	if hI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hJ
	if hG == hJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
b9:
	ms = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ms
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	hL = 0
	bl = m.Env.PyObject_VectorcallMethod(m, mu, b+112, int32(-2147483646), hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hM {
		goto aW
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	if hN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bl != 0 {
		goto ca
	}
	o = k
	p = 1351
	q = hL
	r = l
	goto a
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ll = m.G67
	cI = 0
	if bF == cI {
		i = cI
		goto aX
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	X = *(*int32)(unsafe.Add(a, uint32(ll)))
	if ar == X {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lm)+84))
	if gm&67108864 == 0 {
		goto cc
	}
	ln = Fn10800(m, ar, X)
	a = m.M
	cM = ln
aY:
	if cM != 0 {
		goto s
	}
	lv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	cN = lv
cd:
	if cN == 0 {
		i = cI
		goto aX
	}
	gs = cN
ce:
	lw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	i = lw
aX:
	lx = m.G74
	as = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = m.G75
	if i == as {
		goto ab
	}
	K = *(*int32)(unsafe.Add(a, uint32(ly)))
	if i == K {
		goto ab
	}
	lz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto aZ
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lB&64 == 0 {
		goto aZ
	}
	if as == 0 {
		goto cf
	}
	bg = 1
	if i == as {
		z = bg
		goto b
	}
	if i == K {
		z = bg
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cO != 0 {
		goto cg
	}
	cP = i
ch:
	if cP == 0 {
		goto ci
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gt != as {
		cP = gt
		goto ch
	}
	z = bg
b:
	bG = z
ac:
	gC = bG
cj:
	if gC == 0 {
		goto ck
	}
ab:
	gD = m.G1
	Fn10781(m, gD+3674, x, gD+933)
	a = m.M
	Fn10782(m, w, b+148, b+152, b+156)
	a = m.M
	gE = m.Env.PyThreadState_Get(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == 0 {
		goto a0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lH == aB {
		goto a0
	}
	lI = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(gE)+88))
	*(*int32)(unsafe.Add(a, uint32(gE)+88)) = bI
	if bJ == 0 {
		goto ad
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gF {
		goto ad
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gG
	if gG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	if bH == 0 {
		goto ae
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		goto ae
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	bK = 1341
	bL = b + 156
	bM = b + 152
	bN = b + 148
	if aB == 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gJ {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gK
	if gK != 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aM = bL
	aN = bM
	aO = bK
	aP = bN
	goto f
l:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	fn = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if fn == cs {
		j = cs
		goto cl
	}
	kR = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	j = kR
cl:
	kS = m.G80
	am = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = m.G79
	if j == am {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(kT)))
	if j == J {
		goto af
	}
	kU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+84))
	if -1 < kV {
		goto a1
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kW&64 == 0 {
		goto a1
	}
	if am == 0 {
		goto cm
	}
	be = 1
	if j == am {
		y = be
		goto c
	}
	if j == J {
		y = be
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ct != 0 {
		goto cn
	}
	cu = j
co:
	if cu == 0 {
		goto cp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fo != am {
		cu = fo
		goto co
	}
	y = be
c:
	bA = y
ag:
	fx = bA
cq:
	if fx == 0 {
		goto cb
	}
af:
	cD = m.G1
	Fn10781(m, cD+3674, x, cD+933)
	a = m.M
	Fn10782(m, w, b+148, b+152, b+156)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[49])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fz == 0 {
		goto cr
	}
	k3 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	s = k3
cs:
	cE = 1334
	cF = 0
	if s == cF {
		dj = cF
		dk = cE
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fA + 1
ct:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto cu
	}
	b1 = cF
	b2 = cE
	b3 = s
	b4 = s
	goto q
m:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	x = bd
	goto l
cv:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fj
	cr = 1329
	fk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fk {
		x = cr
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fl
	if fl != 0 {
		x = cr
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = cr
	goto l
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto a2
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	x = 1329
	goto l
bF:
	jN = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	F = jN
	goto bG
bH:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dv <= dw {
		dx = dw
		goto bI
	}
	jb = du
	jc = 0
	jd = dv
	goto ay
bJ:
	jS = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[49])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dB == 0 {
		goto cx
	}
	jU = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	u = jU
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	R = 1326
	if u == 0 {
		U = R
		V = cd
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dC + 1
cz:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	h = m.Env.PyObject_VectorcallMethod(m, jX, b+112, int32(-2147483647), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto ah
	}
	ce = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		dG = ce
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ah
	}
	dG = dF
cA:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	if h == P {
		U = R
		V = P
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jY = m.G21
	if dI == jY {
		goto cB
	}
	jZ = m.G20
	if dI != jZ {
		goto cC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dJ != 2 {
		a5 = dJ
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dL {
		dM = dK
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = j0
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dN <= 1073741823 {
		dT = dN
		dU = a4
		ci = cf
		goto a4
	}
	a7 = a4
	a8 = cf
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if dV <= 1073741823 {
		goto cE
	}
	ba = b + 156
	d = a7
	e = a8
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee
	if E == ee {
		goto ai
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto ai
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if D == eh {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	kf = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[69])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if el == 0 {
		goto cF
	}
	kh = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	ai = kh
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	av = 1327
	if ai == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	em = m.Env.PyObject_Size(m, d)
	a = m.M
	if em == -1 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	aw = m.Env.PyLong_FromSsize_t(m, em)
	a = m.M
	if aw == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	kj = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[71])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if eo == 0 {
		goto cH
	}
	kl = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	aj = kl
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto az
	}
	ax = Fn11086(m, aw, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	if ax == 0 {
		goto az
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto a6
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto a7
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	ak = Fn11068(m, ai, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if ak == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto a8
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto a9
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kn = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[69])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ko)+76))
	if ez == ex {
		goto cJ
	}
	kp = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, ak)
	a = m.M
	eA = kp
cK:
	eB = 0
	if eA < eB {
		o = d
		p = av
		q = eB
		r = e
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto ba
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cm = kr
cL:
	al = *(*int32)(unsafe.Add(a, uint32(cm)))
	if al == 0 {
		goto cM
	}
	ks = m.G5
	if al != ks {
		goto cN
	}
cM:
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if eE != 0 {
		cm = eE
		goto cL
	}
	cn = 0
	W = cn
	f = cn
	g = cn
cO:
	ku = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[50])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eI == 0 {
		goto cP
	}
	kw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	G = kw
cQ:
	if G != 0 {
		goto cR
	}
	bd = 1329
	goto m
cx:
	jV = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	u = jV
	goto cy
bb:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	ba = eb
	d = ec
	e = ed
	goto u
cE:
	d8 = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 156
	if d8 != 0 {
		ba = d9
		d = a7
		e = a8
		goto u
	}
	ea = h
	eb = d9
	ec = a7
	ed = a8
	goto bb
cC:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if v == 0 {
		U = R
		V = P
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto bc
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	au = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	if au == cj {
		dY = cj
		goto cS
	}
	a9 = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 != 0 {
		goto cT
	}
	dY = 1
cS:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto bd
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	if d0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cl
	j9 = Fn10962(m)
	a = m.M
	if j9 != 0 {
		U = R
		V = cl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	d1 = m.G1
	if au != 0 {
		goto cU
	}
	d2 = 30434
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1 + d2
	ka = m.G25
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, d1+59554, b+32)
	a = m.M
	U = R
	V = cl
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dT + 1
	a7 = dU
	a8 = ci
	goto a5
cW:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dR {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
cX:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= dS {
		a7 = a6
		a8 = ch
		goto a5
	}
	dT = dS
	dU = a6
	ci = ch
	goto a4
a3:
	if a5 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+123429, b)
	a = m.M
	U = R
	V = P
	goto d
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dO == 2 {
		goto cW
	}
	a5 = dO
	goto a3
cY:
	cg = 0
	if a5 < cg {
		U = R
		V = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	dP = m.G1
	if a5 == 1 {
		goto cZ
	}
	dQ = 30434
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP + dQ
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, dP+59554, b+16)
	a = m.M
	U = R
	V = cg
	goto d
cZ:
	dQ = 123923
	goto c0
cT:
	d3 = 0
	kd = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn10961(m, kd, 2)
	a = m.M
	if d3 <= ke {
		goto c1
	}
	d4 = 0
	aY = d4
	aZ = b
	dm = D
	dn = E
	do = R
	a0 = d4
	a1 = d3
	a2 = a9
	goto ax
cU:
	d2 = 123923
	goto cV
c1:
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(d5 <= 1073741823) {
		ba = b + 148
		d = au
		e = a9
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	d7 = b + 148
	if d6 == 0 {
		ea = v
		eb = d7
		ec = au
		ed = a9
		goto bb
	}
	ba = d7
	d = au
	e = a9
	goto u
cF:
	ki = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	ai = ki
	goto cG
cH:
	km = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	aj = km
	goto cI
cJ:
	kq = m.Env.PyObject_SetAttr(m, c, ey, ak)
	a = m.M
	eA = kq
	goto cK
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eF + 1
c2:
	co = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eG {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eG + 1
c3:
	kt = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	W = al
	f = co
	g = kt
	goto cO
cP:
	kx = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	G = kx
	goto cQ
cR:
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ky = m.G9
	kz = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[61])))
	if eJ == ky {
		goto c4
	}
	kA = m.G28
	if eJ != kA {
		goto c5
	}
c4:
	kB = Fn11085(m, G, eK)
	a = m.M
	n = kB
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if n == 0 {
		goto cw
	}
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto be
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	kD = m.G31
	if n == kD {
		goto bf
	}
	kE = m.G30
	if n == kE {
		goto bf
	}
	kF = m.G5
	if n != kF {
		goto c7
	}
bf:
	kG = m.G31
	eO = base.B2i32(n == kG)
c8:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto bg
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bg:
	kH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[62])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eO == 0 {
		goto c9
	}
	if bz == 0 {
		goto da
	}
	kJ = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	H = kJ
db:
	eR = 1330
	if H == 0 {
		bd = eR
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eS + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = m.Env.PyObject_VectorcallMethod(m, kM, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if eT < 1073741824 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
ak:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	if bb == eX {
		bd = eR
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eZ
	if eZ == 0 {
		e9 = bb
		goto bh
	}
v:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	if f == fa {
		goto al
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto al
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if W == 0 {
		goto am
	}
	fd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fd {
		goto am
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	if g == 0 {
		D = e
		E = d
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		D = e
		E = d
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		D = e
		E = d
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = e
	E = d
	goto o
c5:
	kC = m.Env.PyObject_GetItem(m, G, eK)
	a = m.M
	n = kC
	goto c6
c7:
	eN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eN < 0 {
		goto cv
	}
	eO = eN
	goto c8
bh:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto v
c9:
	if bz == 0 {
		goto de
	}
	kN = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	I = kN
df:
	e0 = 1332
	if I == 0 {
		bd = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e1 + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	bc = m.Env.PyObject_VectorcallMethod(m, kQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e2 < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
an:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e6
	if bc == e6 {
		bd = e0
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		goto v
	}
	e9 = bc
	goto bh
da:
	kK = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	H = kK
	goto db
dd:
	cp = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eV = cp
dj:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto ak
di:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU
	goto dj
de:
	kO = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	I = kO
	goto df
dh:
	cq = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e4 = cq
dl:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto an
dk:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3
	goto dl
a1:
	k0 = m.Env.PyErr_GivenExceptionMatches(m, j, am)
	a = m.M
	if k0 != 0 {
		goto af
	}
	k1 = m.Env.PyErr_GivenExceptionMatches(m, j, J)
	a = m.M
	fx = k1
	goto cq
cm:
	fs = 1
	if j == J {
		y = fs
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cz == 0 {
		goto dm
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if 1 <= ft {
		goto dn
	}
	bA = 0
	goto ag
cp:
	kX = m.G14
	if am == kX {
		y = be
		goto c
	}
	cy = j
do:
	if cy == 0 {
		goto dp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	if fr != J {
		cy = fr
		goto do
	}
	y = be
	goto c
cn:
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if !(1 <= fp) {
		bA = 0
		goto ag
	}
	cv = ct + 16
	cw = fp + -1
dq:
	fq = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = base.B2i32(fq == am) | base.B2i32(fq == J)
	if cx != 0 {
		y = cx
		goto c
	}
	if cw != 0 {
		cv = cv + 4
		cw = cw + -1
		goto dq
	}
	y = cx
	goto c
dp:
	kY = m.G14
	bA = base.B2i32(J == kY)
	goto ag
dm:
	cC = j
dr:
	if cC == 0 {
		goto ds
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if fw != J {
		cC = fw
		goto dr
	}
	y = fs
	goto c
dn:
	cA = cz + 16
	cB = ft + -1
dt:
	fu = *(*int32)(unsafe.Add(a, uint32(cA)))
	fv = base.B2i32(fu == J)
	if fu == J {
		y = fv
		goto c
	}
	if cB != 0 {
		cA = cA + 4
		cB = cB + -1
		goto dt
	}
	y = fv
	goto c
ds:
	kZ = m.G14
	y = base.B2i32(J == kZ)
	goto c
cr:
	k4 = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	s = k4
	goto cs
cu:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
du:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = d
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fC + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bB = m.Env.PyObject_VectorcallMethod(m, k6, b+112, int32(-2147483646), int32(0))
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto bi
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	fF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fF {
		goto bj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fG
	if fG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bj:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bk:
	ay = 0
	if bB == ay {
		dj = ay
		dk = cE
		goto K
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fJ {
		goto bl
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fK
	if fK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bl:
	k7 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[69])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fM == 0 {
		goto dw
	}
	k9 = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c, fL)
	a = m.M
	Q = k9
dx:
	az = 1335
	if Q == 0 {
		dj = ay
		dk = az
		goto K
	}
	fN = m.Env.PyObject_Size(m, d)
	a = m.M
	if fN == -1 {
		goto aA
	}
	ao = m.Env.PyLong_FromSsize_t(m, fN)
	a = m.M
	if ao == 0 {
		goto aA
	}
	lb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[71])))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if fP == 0 {
		goto dy
	}
	ld = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ap = ld
dz:
	if ap != 0 {
		goto dA
	}
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = 0
	ae = ao
	af = e
	ag = Q
	goto i
dw:
	la = m.Env.PyObject_GetAttr(m, c, fL)
	a = m.M
	Q = la
	goto dx
dy:
	le = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ap = le
	goto dz
dA:
	aA = Fn11086(m, ao, ap)
	a = m.M
	if aA == 0 {
		Z = ap
		aa = b
		ab = d
		ac = az
		ad = 0
		ae = ao
		af = e
		ag = Q
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto bm
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	fS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fS {
		goto bn
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fT
	if fT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	aq = Fn11013(m, Q, aA)
	a = m.M
	if aq == 0 {
		Z = ay
		aa = b
		ab = d
		ac = az
		ad = aA
		ae = 0
		af = e
		ag = Q
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto bo
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	fW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fW {
		goto bp
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fX
	if fX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	lf = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[69])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lg)+76))
	if fZ == 0 {
		goto dB
	}
	lh = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aq)
	a = m.M
	f0 = lh
dC:
	f1 = 0
	if f1 <= f0 {
		goto dD
	}
	b1 = aq
	b2 = az
	b3 = f1
	b4 = 0
	goto q
dB:
	li = m.Env.PyObject_SetAttr(m, c, fY, aq)
	a = m.M
	f0 = li
	goto dC
dD:
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f2 {
		goto bq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f3
	if f3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f4 {
		goto br
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = f5
	if f5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f6 {
		goto bs
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f7
	if f7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bs:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f8
	bC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bC == f8 {
		goto ao
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = W
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gc
	if bD == gc {
		goto ap
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gd {
		goto ap
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ge
	if ge != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ap:
	if f == 0 {
		goto aq
	}
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aq
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if g == 0 {
		k = d
		l = e
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gh {
		k = d
		l = e
		goto p
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gi
	if gi != 0 {
		k = d
		l = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = d
	l = e
	goto p
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if -1 < lp {
		goto w
	}
	if -1 < gm {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if lq&1073741824 == 0 {
		goto w
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if lr&64 == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	if cJ == 0 {
		goto dE
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if gn < 1 {
		gs = bF
		goto ce
	}
	cK = cJ + 16
	gp = gn
dF:
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if ls == X {
		goto s
	}
	gq = gp + -1
	if gq == 0 {
		cN = bF
		goto cd
	}
	cK = cK + 4
	gp = gq
	goto dF
w:
	lu = m.Env.PyErr_GivenExceptionMatches(m, ar, X)
	a = m.M
	cM = lu
	goto aY
dE:
	cL = ar
dG:
	if cL == 0 {
		goto dH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gr == X {
		goto s
	}
	cL = gr
	goto dG
dH:
	lt = m.G14
	cM = base.B2i32(X == lt)
	goto aY
ck:
	gL = *(*int32)(unsafe.Add(a, uint32(w)+88))
	lJ = m.G70
	bh = 0
	if gL == bh {
		bp = x
		bq = bh
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if at == Y {
		goto ar
	}
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lK)+84))
	if gM&67108864 == 0 {
		goto dI
	}
	lL = Fn10800(m, at, Y)
	a = m.M
	c1 = lL
bt:
	if c1 == 0 {
		bp = x
		bq = bh
		goto j
	}
ar:
	gR = m.G1
	Fn10781(m, gR+3674, x, gR+933)
	a = m.M
	Fn10782(m, w, b+156, b+152, b+148)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gS {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gS + 1
dJ:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gT + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	gU = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, lU, b+112, int32(-2147483645), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto bu
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	if bO == 0 {
		goto dL
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto bv
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bv:
	lV = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < gZ {
		goto dM
	}
	lW = m.G5
	*(*int32)(unsafe.Add(a, uint32(lW))) = gZ + 1
dM:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto bw
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = g1
	if g1 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g2 {
		goto bx
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g3
	if g3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < g4 {
		goto by
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = g5
	if g5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g6 <= 1073741823 {
		goto dN
	}
	bo = b + 144
	goto k
aZ:
	lF = m.Env.PyErr_GivenExceptionMatches(m, i, as)
	a = m.M
	if lF != 0 {
		goto ab
	}
	lG = m.Env.PyErr_GivenExceptionMatches(m, i, K)
	a = m.M
	gC = lG
	goto cj
cf:
	gx = 1
	if i == K {
		z = gx
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cU == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 1 <= gy {
		goto dP
	}
	bG = 0
	goto ac
ci:
	lC = m.G14
	if as == lC {
		z = bg
		goto b
	}
	cT = i
dQ:
	if cT == 0 {
		goto dR
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if gw != K {
		cT = gw
		goto dQ
	}
	z = bg
	goto b
cg:
	gu = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if !(1 <= gu) {
		bG = 0
		goto ac
	}
	cQ = cO + 16
	cR = gu + -1
dS:
	gv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = base.B2i32(gv == as) | base.B2i32(gv == K)
	if cS != 0 {
		z = cS
		goto b
	}
	if cR != 0 {
		cQ = cQ + 4
		cR = cR + -1
		goto dS
	}
	z = cS
	goto b
dR:
	lD = m.G14
	bG = base.B2i32(K == lD)
	goto ac
dO:
	cX = i
dT:
	if cX == 0 {
		goto dU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if gB != K {
		cX = gB
		goto dT
	}
	z = gx
	goto b
dP:
	cV = cU + 16
	cW = gy + -1
dV:
	gz = *(*int32)(unsafe.Add(a, uint32(cV)))
	gA = base.B2i32(gz == K)
	if gz == K {
		z = gA
		goto b
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dV
	}
	z = gA
	goto b
dU:
	lE = m.G14
	z = base.B2i32(K == lE)
	goto b
dI:
	lM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+84))
	if -1 < lN {
		goto x
	}
	if -1 < gM {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if lO&1073741824 == 0 {
		goto x
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lP&64 == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if cY == 0 {
		goto dW
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if gN < 1 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cY + 16
	gO = gN
dX:
	lQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if lQ == Y {
		goto ar
	}
	gP = gO + -1
	if gP == 0 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cZ + 4
	gO = gP
	goto dX
x:
	lS = m.Env.PyErr_GivenExceptionMatches(m, at, Y)
	a = m.M
	c1 = lS
	goto bt
dW:
	c0 = at
dY:
	if c0 == 0 {
		goto dZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gQ != Y {
		c0 = gQ
		goto dY
	}
	goto ar
dZ:
	lR = m.G14
	c1 = base.B2i32(Y == lR)
	goto bt
dL:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	S = *(*int32)(unsafe.Add(a, uint32(g9)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(g9))) = c4
	if S == c4 {
		goto d0
	}
	lX = m.G5
	if S != lX {
		goto d1
	}
d0:
	if S == 0 {
		goto t
	}
	ha = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto t
dN:
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g7
	g8 = b + 144
	if g7 == 0 {
		iA = g8
		iB = A
		goto aE
	}
	bo = g8
	goto k
d1:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hc {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hc + 1
d2:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bj != 0 {
		goto d3
	}
	c6 = 0
bz:
	aD = c6
	c9 = S
	aE = c5
	goto aK
d3:
	hd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hd {
		c6 = bj
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hd + 1
	c6 = bj
	goto bz
bW:
	l5 = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	L = l5
	goto bX
bY:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if hk < hj {
		o = k
		p = hi
		q = hj
		r = l
		goto a
	}
	hl = hk
	goto bZ
aa:
	hQ = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < hR {
		aG = hQ
		aH = k
		aI = l
		goto g
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = hR + 1
	aG = hS
	aH = k
	aI = l
	goto g
b0:
	md = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	t = md
	goto b1
b3:
	mh = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	aC = mh
	goto b4
b5:
	mn = m.Env.PyObject_GetAttr(m, c, hB)
	a = m.M
	N = mn
	goto b6
b7:
	hE = 0
	hF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if hF < hE {
		o = k
		p = hD
		q = hE
		r = l
		goto a
	}
	hG = hF
	goto b8
ca:
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto bA
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aa
bQ:
	mA = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	O = mA
	goto bR
bV:
	iy = is + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	iz = b + 124
	if iy != 0 {
		bo = iz
		goto k
	}
	iA = iz
	iB = B
	goto aE
aF:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	T = *(*int32)(unsafe.Add(a, uint32(it)))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(it))) = de
	if T == de {
		goto d4
	}
	mF = m.G5
	if T != mF {
		goto d5
	}
d4:
	if T == 0 {
		goto r
	}
	iu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iu {
		goto r
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iv
	if iv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto r
d5:
	df = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iw {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = iw + 1
d6:
	bn = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bn != 0 {
		goto d7
	}
	dg = 0
bB:
	aJ = dg
	dh = T
	aK = df
	goto aB
d7:
	ix = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ix {
		dg = bn
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ix + 1
	dg = bn
	goto bB
}
func Fn11260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iH, b, cR, iI, a1, cS, bL, cT, bM, cU, iJ, iK, bN, cV, bO, cW int32
	var a2, iL, iM, iN, iO, iP, cX, bP, bQ, cY, iQ, cZ, c0, bR, ad, ae int32
	var iR, iS, iT, iU, c1, c, l, at, c2, iV, c3, iW, c4, iX, iY, L int32
	var c5, c6, iZ, i0, c7, i1, c8, i2, i3, n, c9, da, bS, i4, i5, au int32
	var db, bT, dc, dd, de, df, dg, dh, di, i6, dj, i7, dk, i8, i9, ja int32
	var jb, dl, dm, jc, dn, jd, do, je, jf, d, av, jg, bU, N, jh, dp int32
	var bV, dq, bW, dr, ji, O, h, i, jj, ds, dt, jk, bX, jl, aw, du int32
	var dv, jm, jn, jo, dw, q, jp, dx, jq, dy, jr, js, P, dz, dA, jt int32
	var ju, ax, dB, dC, dD, dE, dF, dG, dH, dI, jv, jw, ay, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, jx, dR, jy, dS, jz, dT, dU, bY, bZ, dV, dW int32
	var C, af, a3, dX, dY, dZ, d0, jA, Q, D, jB, d1, jC, jD, jE, jF int32
	var jG, b0, d2, b1, d3, jH, d4, b2, d5, jI, jJ, b3, d6, g, d7, jK int32
	var d8, jL, d9, ea, eb, ec, jM, b4, jN, az, ed, ee, jO, jP, jQ, ef int32
	var z, jR, eg, jS, eh, jT, jU, ag, ei, ej, ek, el, jV, jW, a4, em int32
	var en, eo, ep, eq, er, es, et, jX, b5, jY, aA, eu, ev, jZ, j0, j1 int32
	var ew, A, j2, ex, j3, ey, j4, j5, R, ez, eA, eB, eC, eD, eE, eF int32
	var eG, b6, eH, eI, b7, eJ, eK, eL, eM, j6, ah, eN, j7, j8, eO, a5 int32
	var eP, eQ, eR, eS, eT, j9, ka, eU, a6, eV, eW, eX, eY, kb, eZ, kc int32
	var b8, e0, e1, b9, e2, e3, e4, ca, e5, e6, e7, e8, a7, e9, fa, fb int32
	var fc, cb, kd, fd, ke, fe, kf, kg, kh, o, ki, cc, ff, fg, kj, kk int32
	var x, fh, cd, fi, fj, fk, ce, kl, km, kn, ko, kp, fl, fm, kq, fn int32
	var fo, fp, cf, kr, fq, ks, fr, kt, ku, p, kv, a8, fs, ft, kw, kx int32
	var ai, fu, cg, fv, fw, fx, a9, ky, kz, fy, kA, fz, kB, kC, S, kD int32
	var ch, j, kE, fA, fB, fC, fD, ci, fE, kF, cj, kG, aB, fF, fG, kH int32
	var kI, kJ, ba, kK, ck, kL, T, kM, fH, kN, fI, kO, kP, y, kQ, cl int32
	var cm, fJ, fK, fL, kR, kS, bb, kT, kU, kV, kW, kX, kY, aj, kZ, k0 int32
	var k1, bc, cn, fM, fN, fO, fP, aC, fQ, fR, fS, k2, k3, k4, bd, fT int32
	var fU, co, fV, fW, fX, fY, be, k5, fZ, f0, e, k6, f1, k7, f2, k8 int32
	var k9, f, la, f3, f4, f5, cp, lb, lc, ak, f6, f7, ld, f8, bf, le int32
	var lf, al, f9, ga, lg, lh, U, gb, li, lj, aD, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, cq, gm, gn, lk, gp, gq, ll, gr, lm, gs, ln int32
	var lo, V, lp, bg, bh, lq, lr, E, ls, lt, gt, lu, gu, lv, lw, W int32
	var lx, gv, gw, cr, gx, ly, gy, gz, gA, gB, lz, lA, lB, cs, ct, F int32
	var lC, gC, lD, gD, lE, lF, G, lG, gE, gF, lH, gG, lI, gH, lJ, lK int32
	var gI, gJ, lL, gK, gL, gM, lM, gN, lN, gO, lO, lP, k, lQ, cu, gP int32
	var gQ, cv, lR, lS, aE, gR, gS, gT, lT, lU, lV, aF, gU, gV, gW, gX int32
	var gY, gZ, cw, lW, g0, g1, g2, cx, lX, lY, aG, g3, g4, lZ, g5, g6 int32
	var g7, g8, cy, l4, l5, aH, g9, ha, l6, hb, hc, hd, he, hf, hg, hh int32
	var cz, cA, cB, cC, cD, bi, bj, bk, cE, X, Y, Z, aa, hi, hj, hk int32
	var am, an, ao, cF, r, s, t, u, v, w, ab, hl, hm, hn, cG, cH int32
	var cI, ho, cJ, bl, bm, bn, bo, bp, aI, aJ, aK, aL, hp, hq, aM, bq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, B, cK, l7, hA, hB, cL, hC int32
	var aN, hD, cM, hE, aO, aP, hF, hG, hH, hI, br, hJ, hK, hL, hM, hN int32
	var hO, ap, bs, bt, l8, l9, bu, hP, hQ, hR, hS, hT, hU, cN, ma, aQ int32
	var aR, aS, hV, bv, hW, hX, hY, hZ, h0, h1, h2, bw, cO, h3, h4, h5 int32
	var h6, h7, h8, h9, bx, aq, by, ar, bz, bA, bB, cP, as, bC, bD, ia int32
	var ib, ic, id, bE, ie, ig, bF, ih, ii, ij, ik, il, im, in, cQ, aT int32
	var aU, aV, aW, aX, aY, io, ip, ac, H, I, J, K, iq, ir, is, it int32
	var iu, iv, iw, ix, bG, iy, iz, bH, iA, iB, aZ, bI, mb, mc, md, bJ int32
	var iC, iD, bK, iE, iF, iG, a0 int32
	var me int64
	var mf, mg float64
	_, _, _ = iN, l9, md
	iH = m.G0
	b = iH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cR = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iI
	me = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = me
	if l3 == 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto e
	}
	if a1 == 0 {
		goto af
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bs
	case 1:
		goto ag
	case 2:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 70870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2 + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 30434
	iL = m.G10
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, a2+123345, b)
	a = m.M
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto o
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iE {
		goto o
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iF
	if iF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
o:
	iG = m.G1
	Fn11106(m, iG+70841, 571, iG+2272)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 112
	return a0
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == 0 {
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iC {
		goto f
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iD
	if iD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 70870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI + 30434
	mb = m.G10
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, bI+123345, b+32)
	a = m.M
	goto e
bv:
	aZ = ad + 2
	goto d
bw:
	aZ = ad + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c2 + 1
bx:
	iV = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[83])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if c4 == 0 {
		goto by
	}
	iX = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	L = iX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto bA
	}
	cO = 572
ah:
	h3 = 0
	h4 = cO
bB:
	h5 = 0
	h6 = h5
	h7 = h3
	h8 = h4
	h9 = h5
bC:
	bx = 0
	aq = h6
	by = l
	ar = h7
	bz = bx
	bA = bx
	bB = bx
	cP = h8
	as = h9
	bC = bx
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ia {
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ib
	if ib != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ic {
		goto q
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = id
	if id != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE == 0 {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ie {
		goto r
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ig
	if ig != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF == 0 {
		goto s
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ih {
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ii
	if ii != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	ij = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ij {
		goto t
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ik
	if ik != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if aq == 0 {
		goto u
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < il {
		goto u
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = im
	if im != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	in = m.G1
	Fn11106(m, in+70841, cP, in+2272)
	a = m.M
	cQ = 0
	if bz == cQ {
		ac = by
		H = cQ
		I = bA
		J = bB
		K = bC
		goto i
	}
	aT = by
	aU = cQ
	aV = bz
	aW = bA
	aX = bB
	aY = bC
aj:
	io = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < io {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ip
	if ip != 0 {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ac = aT
	H = aU
	I = aW
	J = aX
	K = aY
i:
	if I == 0 {
		goto v
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iq {
		goto v
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ir
	if ir != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	is = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < is {
		goto w
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = it
	if it != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	iw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iw {
		goto ak
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ix
	if ix != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bG == 0 {
		goto y
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iy {
		goto y
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iz
	if iz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == 0 {
		a0 = H
		goto g
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iA {
		a0 = H
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iB
	if iB != 0 {
		a0 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a0 = H
	goto g
al:
	cX = (2 - l2) & 3
	if cX == 0 {
		bR = l2
		goto bD
	}
	bP = l2
	bQ = b + 56 + l2<<2
	cY = cX
bE:
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iQ == 0 {
		aZ = bP
		goto d
	}
	cZ = bP + 1
	c0 = cY + -1
	if c0 != 0 {
		bP = cZ
		bQ = bQ + 4
		cY = c0
		goto bE
	}
	bR = cZ
bD:
	if uint32(l2+1) < 3 {
		goto h
	}
	ad = bR
	ae = b + 56 + bR<<2
bF:
	iR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if iR == 0 {
		aZ = ad
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if iS != 0 {
		goto bG
	}
	aZ = ad + 1
	goto d
bs:
	iO = m.G1
	iP = Fn11177(m, l3, cS, b+64, b+56, l2, a1, iO+70870)
	a = m.M
	if iP < 0 {
		goto e
	}
	goto al
af:
	if l2 != 2 {
		goto bu
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cW {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cW + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	goto h
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	iJ = m.G1
	iK = Fn11177(m, l3, cS, b+64, b+56, l2, a1, iJ+70870)
	a = m.M
	if iK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto al
bt:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	goto ag
bG:
	iT = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if iT == 0 {
		goto bv
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if iU == 0 {
		goto bw
	}
	c1 = ad + 4
	if c1 != 2 {
		ad = c1
		ae = ae + 16
		goto bF
	}
	goto h
by:
	iY = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	L = iY
	goto bz
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iZ = m.G5
	if L == iZ {
		goto an
	}
	i0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[83])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if c8 == 0 {
		goto bL
	}
	i2 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	n = i2
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c9 = 573
	if n == 0 {
		cO = c9
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bN:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	au = m.Env.PyObject_VectorcallMethod(m, i5, b+64, int32(-2147483647), bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto z
	}
	bT = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		dd = bT
		goto bO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc
bO:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if au != 0 {
		goto bP
	}
	df = 0
	h6 = bS
	h7 = df
	h8 = c9
	h9 = df
	goto bC
an:
	jc = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[85])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if do == 0 {
		goto bQ
	}
	je = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	d = je
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bS
	}
	cO = 576
	goto ah
bL:
	i3 = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	n = i3
	goto bM
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	i6 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[83])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(i7)+76))
	if dk == di {
		goto bT
	}
	i8 = m.G5
	i9 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, i8)
	a = m.M
	dl = i9
bU:
	dm = 0
	if dm <= dl {
		goto an
	}
	h3 = dm
	h4 = 574
	goto bB
bT:
	ja = m.G5
	jb = m.Env.PyObject_SetAttr(m, c, dj, ja)
	a = m.M
	dl = jb
	goto bU
bQ:
	jf = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	d = jf
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bU = jg
bV:
	N = *(*int32)(unsafe.Add(a, uint32(bU)))
	if N == 0 {
		goto bW
	}
	jh = m.G5
	if N != jh {
		goto bX
	}
bW:
	dp = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dp != 0 {
		bU = dp
		goto bV
	}
	bV = 0
	O = bV
	h = bV
	i = bV
bY:
	jj = m.G5
	if l != jj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
b0:
	dt = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[86])))
	bX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[87])))
	jl = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bX, jl)
	a = m.M
	if aw == 0 {
		goto b1
	}
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		q = aw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
	q = aw
ap:
	jp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[88])))
	jq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if dy == 0 {
		goto b2
	}
	jr = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, q, dx)
	a = m.M
	P = jr
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		goto b4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ax != 0 {
		goto b5
	}
	bY = 579
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C = bY
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == af {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	jA = m.G11
	if d0 == dZ {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(jA)))
	if Q == D {
		goto C
	}
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(jB)+84))
	if d1&67108864 == 0 {
		goto b6
	}
	jC = Fn11120(m, Q, D)
	a = m.M
	b3 = jC
au:
	if b3 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
C:
	d6 = m.G1
	Fn11106(m, d6+70841, C, d6+2272)
	a = m.M
	Fn11107(m, av, b+108, b+100, b+104)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d7 + 1
b7:
	jK = m.G5
	d8 = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < d8 {
		goto b8
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = d8 + 1
b8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
b9:
	ec = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[86])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[87])))
	jN = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jM, b4, jN)
	a = m.M
	if az == 0 {
		goto ca
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		z = az
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ed + 1
	z = az
aw:
	jR = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[90])))
	jS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if eh == 0 {
		goto cb
	}
	jT = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	ag = jT
cc:
	ei = 586
	if ag != 0 {
		goto cd
	}
	ej = 0
	bl = ej
	bm = z
	bn = c
	bo = ej
	bp = ei
D:
	aI = bl
	aJ = bm
	aK = bn
	aL = bo
	hp = 0
	hq = bp
ce:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if aK == bq {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	if aJ == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	if aL == 0 {
		goto G
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto G
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hw
	if hw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	B = *(*int32)(unsafe.Add(a, uint32(hz)))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(hz))) = cK
	if B == cK {
		goto cf
	}
	l7 = m.G5
	if B != l7 {
		goto cg
	}
cf:
	if B == 0 {
		goto I
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hA {
		goto I
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hB
	if hB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	hE = 0
	aO = hE
	aP = hE
	hF = cK
ch:
	Fn11107(m, aM, b+96, b+92, b+88)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	br = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hF
	if br == 0 {
		goto J
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hJ {
		goto J
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hK
	if hK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
J:
	if aO == 0 {
		goto K
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hL {
		goto K
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hM
	if hM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	if aP == 0 {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hN {
		goto L
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hO
	if hO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		goto ay
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if l8 == ap {
		goto ay
	}
	l9 = m.Env.PyException_SetTraceback(m, bt, ap)
	a = m.M
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = bt
	if bu == 0 {
		goto M
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hP {
		goto M
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hQ
	if hQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bs == 0 {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto N
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if ap == 0 {
		goto O
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hT {
		goto O
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hU
	if hU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	ma = m.G5
	aQ = ma
	aR = hp
	aS = hq
j:
	hV = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = O
	if bv == 0 {
		goto P
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hW {
		goto P
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hX
	if hX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	if h == 0 {
		goto Q
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hY {
		goto Q
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hZ
	if hZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	h0 = 0
	if i == h0 {
		goto R
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto R
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h2
	if h2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bw = 0
	aq = bw
	by = aQ
	ar = h0
	bz = d
	bA = bw
	bB = aR
	cP = aS
	as = bw
	bC = bw
	goto ai
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dq + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dr + 1
cj:
	ji = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	h = bW
	i = ji
	goto bY
az:
	cJ = 0
	bl = cJ
	bm = cJ
	bn = c
	bo = cJ
	bp = 586
	goto D
S:
	ho = 0
	bl = cH
	bm = eq
	bn = ho
	bo = ho
	bp = cI
	goto D
aA:
	cH = 0
	cI = 587
	goto S
aB:
	cG = 0
	aI = hm
	aJ = cG
	aK = cG
	aL = cG
	hp = ah
	hq = hn
	goto ce
k:
	hl = 0
	if d != 0 {
		aT = ab
		aU = ab
		aV = d
		aW = hl
		aX = ah
		aY = cb
		goto aj
	}
	ac = ab
	H = ab
	I = hl
	J = ah
	K = cb
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	ki = m.G5
	cc = 595
	if o == 0 {
		hj = ki
		hk = cc
		goto aD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ff + 1
ck:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if fh < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
T:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	kl = m.G5
	if x == ce {
		am = kl
		an = ce
		ao = cc
		goto c
	}
	km = m.G31
	if x == km {
		goto aE
	}
	kn = m.G30
	if x == kn {
		goto aE
	}
	ko = m.G5
	if x != ko {
		goto cm
	}
aE:
	kp = m.G31
	fn = base.B2i32(x == kp)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if fn == cf {
		e = cf
		goto aG
	}
	kr = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[92])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fr == 0 {
		goto co
	}
	kt = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	p = kt
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	kv = m.G5
	a8 = 596
	if p == 0 {
		hj = kv
		hk = a8
		goto aD
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fs + 1
cq:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ft
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, kx, b+64, int32(-2147483647), ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if fu < 1073741824 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
U:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ky = m.G5
	if ai == a9 {
		am = ky
		an = a9
		ao = a8
		goto c
	}
	kz = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[94])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fz == 0 {
		goto cs
	}
	kB = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	S = kB
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	kD = m.G5
	if S == 0 {
		am = kD
		an = a9
		ao = a8
		goto c
	}
	ch = 0
	j = Fn11261(m, ai, S, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	kE = m.G5
	if j == ch {
		am = kE
		an = ch
		ao = a8
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	fC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	fE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[86])))
	cj = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[95])))
	kG = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cj, kG)
	a = m.M
	if aB == ci {
		goto cu
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fF + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	T = aB
cw:
	kM = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[96])))
	kN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fI == 0 {
		goto cx
	}
	kO = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, T, fH)
	a = m.M
	y = kO
cy:
	kQ = m.G5
	cl = 597
	cm = 0
	if y == cm {
		X = kQ
		Y = cm
		Z = cl
		aa = j
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G35
	kS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[97])))
	if fL != kR {
		goto cz
	}
	kT = m.G5
	if bb == kT {
		goto cA
	}
	mf = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	mg = *(*float64)(unsafe.Add(a, uint32(j)+8))
	kU = m.Env.PyFloat_FromDouble(m, base.F64_mul(mf, mg))
	a = m.M
	aj = kU
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	kZ = m.G5
	if aj != 0 {
		goto cB
	}
	r = y
	s = kZ
	t = cm
	u = cl
	v = 0
	w = j
a:
	aq = r
	by = s
	ar = t
	bz = d
	bA = ay
	bB = 0
	cP = u
	as = v
	bC = w
	goto ai
cC:
	kh = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	o = kh
	goto aC
l:
	bZ = 579
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		C = bZ
		goto A
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		C = bZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = bZ
	goto A
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto l
bZ:
	Fn11178(m, l)
	a = m.M
	bY = 581
	goto at
b1:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto cD
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, dv, jn)
	a = m.M
	if jo == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dw = Fn11122(m, bX)
	a = m.M
	if dw == 0 {
		goto aK
	}
	q = dw
	goto ap
b2:
	js = m.Env.PyObject_GetAttr(m, q, dx)
	a = m.M
	P = js
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dT {
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dU
	if dU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
b5:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
cE:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay == 0 {
		bY = 583
		goto at
	}
	if h == 0 {
		goto W
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if O == 0 {
		goto X
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto X
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if i == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	jx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[92])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dS == 0 {
		goto cC
	}
	jz = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	o = jz
	goto aC
b6:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < jE {
		goto m
	}
	if -1 < d1 {
		goto m
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if jF&1073741824 == 0 {
		goto m
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if jG&64 == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if b0 == 0 {
		goto cF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if d2 < 1 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b0 + 16
	d3 = d2
cG:
	jH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if jH == D {
		goto C
	}
	d4 = d3 + -1
	if d4 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b1 + 4
	d3 = d4
	goto cG
m:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, Q, D)
	a = m.M
	b3 = jJ
	goto au
cF:
	b2 = Q
cH:
	if b2 == 0 {
		goto cI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if d5 != D {
		b2 = d5
		goto cH
	}
	goto C
cI:
	jI = m.G14
	b3 = base.B2i32(D == jI)
	goto au
ca:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto cJ
	}
	jO = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ee, jP)
	a = m.M
	if jQ == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	ef = Fn11122(m, b4)
	a = m.M
	if ef == 0 {
		goto az
	}
	z = ef
	goto aw
cb:
	jU = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	ag = jU
	goto cc
cd:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aN
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	eq = 0
	if a4 == 0 {
		cH = 0
		cI = ei
		goto S
	}
	er = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < er {
		goto aQ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = es
	if es != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aQ:
	et = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[86])))
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[99])))
	jY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b5, jY)
	a = m.M
	if aA == 0 {
		goto cK
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		A = aA
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
	A = aA
aR:
	j2 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[100])))
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if ey == 0 {
		goto cL
	}
	j4 = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, A, ex)
	a = m.M
	R = j4
cM:
	ez = 587
	if R == 0 {
		cH = A
		cI = ez
		goto S
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aS
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	eC = m.Env.PyObject_IsInstance(m, g, R)
	a = m.M
	if eC != -1 {
		goto cN
	}
	eD = 0
	bl = eD
	bm = eq
	bn = eD
	bo = R
	bp = ez
	goto D
cK:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cO
	}
	jZ = m.G11
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, ev, j0)
	a = m.M
	if j1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ew = Fn11122(m, b5)
	a = m.M
	if ew == 0 {
		goto aA
	}
	A = ew
	goto aR
cL:
	j5 = m.Env.PyObject_GetAttr(m, A, ex)
	a = m.M
	R = j5
	goto cM
cN:
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aT
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if eC == 0 {
		goto cP
	}
	eG = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[101])))
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eH {
		ah = b6
		goto aU
	}
	eK = eG + 982028
	eL = eH
	eM = b6
cQ:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	ah = j6
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eO = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483645), eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aV
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	if a5 != 0 {
		goto cS
	}
	hm = eO
	hn = 591
	goto aB
cP:
	eI = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[103])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eJ {
		ah = b7
		goto aU
	}
	eK = eI + 982024
	eL = eJ
	eM = b7
	goto cQ
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto aW
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eT + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eU = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, ka, b+64, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if a6 == 0 {
		hm = eU
		hn = 592
		goto aB
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	kb = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < eZ {
		goto cU
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = eZ + 1
cU:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e0 {
		goto aZ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e1
	if e1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e2 {
		goto a0
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = e3
	if e3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e4 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
Z:
	e8 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = O
	if a7 == 0 {
		goto aa
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if h == 0 {
		goto ab
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ab
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cb = 0
	kd = m.G5
	if i == cb {
		ab = kd
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	ke = m.G5
	if 1073741823 < fd {
		ab = ke
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	kf = m.G5
	if fe != 0 {
		ab = kf
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	kg = m.G5
	ab = kg
	goto k
cV:
	ca = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e6 = ca
cX:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto Z
cW:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5
	goto cX
c:
	cF = 0
	r = cF
	s = am
	t = an
	u = ao
	v = cF
	w = cF
	goto a
aD:
	am = hj
	an = 0
	ao = hk
	goto c
cl:
	cd = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fj = cd
cZ:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto T
cY:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi
	goto cZ
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	kq = m.G5
	if fm < fl {
		am = kq
		an = fl
		ao = cc
		goto c
	}
	fn = fm
	goto cn
b:
	hi = 0
	r = hi
	s = X
	t = Y
	u = Z
	v = hi
	w = aa
	goto a
n:
	cE = 0
	r = cE
	s = bi
	t = cE
	u = bj
	v = cE
	w = bk
	goto a
aG:
	k6 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[105])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if f2 == 0 {
		goto c0
	}
	k8 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	f = k8
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	la = m.G5
	f3 = 600
	if f == 0 {
		bi = la
		bj = f3
		bk = e
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
c2:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f5 + 1
c3:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, lc, b+64, int32(-2147483647), cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	ld = m.G5
	if ak != 0 {
		goto c4
	}
	r = f
	s = ld
	t = cp
	u = 601
	v = 0
	w = e
	goto a
co:
	ku = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	p = ku
	goto cp
cr:
	cg = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fw = cg
c6:
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto U
c5:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv
	goto c6
cs:
	kC = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	S = kC
	goto ct
cu:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto a2
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fG, kI)
	a = m.M
	if kJ != 0 {
		goto c7
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	kK = m.G5
	r = ba
	s = kK
	t = ba
	u = 597
	v = ba
	w = j
	goto a
a2:
	ck = Fn11122(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	kL = m.G5
	if ck != 0 {
		T = ck
		goto cw
	}
	bi = kL
	bj = 597
	bk = j
	goto n
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cx:
	kP = m.Env.PyObject_GetAttr(m, T, fH)
	a = m.M
	y = kP
	goto cy
cz:
	kW = m.G36
	if fL != kW {
		goto c8
	}
	kX = Fn11263(m, j, bb)
	a = m.M
	aj = kX
	goto V
cA:
	kV = Fn11262(m, j)
	a = m.M
	aj = kV
	goto V
c8:
	kY = m.Env.PyNumber_Multiply(m, j, bb)
	a = m.M
	aj = kY
	goto V
cB:
	k0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k1 = m.G43
	if k0 == k1 {
		goto c9
	}
	aC = y
	fQ = -2147483645
	fR = 0
	fS = b + 64 | 4
da:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	k4 = Fn11117(m, aC, fS, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k4
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fV {
		goto a3
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fW
	if fW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a4:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k5 = m.G5
	if be == 0 {
		bi = k5
		bj = cl
		bk = j
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = j
	goto aG
c9:
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM + 1
db:
	fN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fN {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
dc:
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto a6
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	aC = cn
	fQ = 4
	fR = bc
	fS = b + 64
	goto da
c0:
	k9 = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	f = k9
	goto c1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f8 + 1
dd:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = m.Env.PyObject_VectorcallMethod(m, lf, b+64, int32(-2147483647), bf)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	lg = m.G5
	if al == 0 {
		r = f
		s = lg
		t = 0
		u = 602
		v = bf
		w = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	lh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[109])))
	if U == 0 {
		gm = f
		gn = al
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gb + 1
df:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[110])))
	aD = m.Env.PyObject_VectorcallMethod(m, lj, b+64, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gc {
		goto a8
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gd
	if gd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto bb
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto bc
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bc:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	if aD != 0 {
		goto dg
	}
	gm = cq
	gn = cq
de:
	lk = m.G5
	r = gm
	s = lk
	t = gn
	u = f3
	v = bf
	w = e
	goto a
dg:
	gp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	ll = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[111])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if gs == 0 {
		goto dh
	}
	ln = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	V = ln
di:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	lp = m.G5
	bg = 604
	bh = 0
	if V == bh {
		X = lp
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[112])))
	E = Fn11110(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ls = m.G5
	if E == 0 {
		X = ls
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lt = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[113])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gu == 0 {
		goto dj
	}
	lv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, E, gt)
	a = m.M
	W = lv
dk:
	lx = m.G5
	if W == 0 {
		X = lx
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		goto be
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gw
	if gw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	gx = Fn11229(m, V, W)
	a = m.M
	ly = m.G5
	if gx < cr {
		cA = ly
		cB = cr
		cC = bg
		cD = W
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto bf
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto bg
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	if gx == 0 {
		goto ae
	}
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[112])))
	lB = m.G5
	cs = 605
	ct = 0
	F = Fn11110(m, lA)
	a = m.M
	if F == ct {
		X = lB
		Y = ct
		Z = cs
		aa = e
		goto b
	}
	lC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[114])))
	lD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if gD == 0 {
		goto dl
	}
	lE = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, F, gC)
	a = m.M
	G = lE
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	lG = m.G5
	if G == 0 {
		cA = lG
		cB = ct
		cC = cs
		cD = F
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto bh
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bh:
	lH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[111])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gH == 0 {
		goto dn
	}
	lJ = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, c, gG, G)
	a = m.M
	gI = lJ
do:
	gJ = 0
	lL = m.G5
	if gI < gJ {
		X = lL
		Y = gJ
		Z = cs
		aa = e
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bi
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bi:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gM
	lM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[115])))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if gO == gM {
		goto dp
	}
	lO = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	k = lO
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	lQ = m.G5
	cu = 606
	if k == 0 {
		bi = lQ
		bj = cu
		bk = e
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gP + 1
dr:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
ds:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aE = m.Env.PyObject_VectorcallMethod(m, lS, b+64, int32(-2147483647), cv)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gT
	lT = m.G5
	if aE == gT {
		cA = lT
		cB = cv
		cC = cu
		cD = k
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aF = m.Env.PyObject_VectorcallMethod(m, lV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gU {
		goto bk
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gV
	if gV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto bl
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	gY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gY {
		goto bm
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gZ
	if gZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	lW = m.G5
	if aF == cw {
		X = lW
		Y = cw
		Z = cu
		aa = e
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto ae
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + 1
dt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, lY, b+64, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto bn
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lZ = m.G5
	if aG != 0 {
		goto du
	}
	g5 = 0
	r = g5
	s = lZ
	t = cx
	u = 607
	v = g5
	w = e
	goto a
dh:
	lo = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	V = lo
	goto di
dj:
	lw = m.Env.PyObject_GetAttr(m, E, gt)
	a = m.M
	W = lw
	goto dk
ad:
	r = 0
	s = cA
	t = cB
	u = cC
	v = cD
	w = e
	goto a
dl:
	lF = m.Env.PyObject_GetAttr(m, F, gC)
	a = m.M
	G = lF
	goto dm
dn:
	lK = m.Env.PyObject_SetAttr(m, c, gG, G)
	a = m.M
	gI = lK
	goto do
dp:
	lP = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	k = lP
	goto dq
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto bo
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bo:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
dv:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto bp
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ha
	if ha != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l6 = m.G5
	if aH == 0 {
		hb = 0
		r = hb
		s = l6
		t = cy
		u = 608
		v = hb
		w = e
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hc {
		goto bq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hd
	if hd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = he
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		cz = hf
		goto dw
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	cz = hh
dw:
	aT = cz
	aU = cz
	aV = d
	aW = ay
	aX = he
	aY = e
	goto aj
cg:
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hC {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hC + 1
dx:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aN != 0 {
		goto dy
	}
	cM = 0
br:
	aO = cL
	aP = cM
	hF = B
	goto ch
dy:
	hD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hD {
		cM = aN
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD + 1
	cM = aN
	goto br
}
func Fn11307(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, f, hT, cA, hU, hV, hW, cB, cC, bh, bB, cD, cE, cF, cG, cH int32
	var cI, bC, hX, hY, hZ, h0, bD, cJ, bE, cK, h1, cL, bF, h2, cM, h3 int32
	var cN, cO, cP, cQ, cR, cS, cT, bG, y, aI, cU, cV, bH, h4, h5, ay int32
	var bi, ad, h6, h7, cW, cX, h8, cY, cZ, bI, aJ, h9, ia, bJ, bj, bK int32
	var bL, bk, bl, bM, bN, bm, bO, ib, ic, c0, c1, bn, id, bo, c2, c3 int32
	var ie, c4, c5, bP, bp, c6, c7, c8, bQ, bR, c9, da, db, dc, dd, bS int32
	var de, ig, ih, ii, df, aK, ij, dg, bT, ik, dh, il, di, im, dj, aL int32
	var dk, dl, dm, dn, in, io, bU, ip, iq, ir, do, dp, dq, dr, ds, dt int32
	var du, is, it, dv, iu, aM, aN, dw, dx, dy, dz, dA, iv, dB, iw, ix int32
	var iy, iz, iA, iB, bV, iC, iD, iE, iF, bW, iG, iH, dC, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bX, iW, iX, iY, iZ int32
	var aO, i0, i1, bq, az, bY, dD, i2, i3, i4, dE, dF, bZ, i5, i6, dG int32
	var i7, ae, dH, i8, dI, aA, dJ, i9, ja, jb, dK, dL, dM, dN, b0, jc int32
	var jd, dO, je, af, dP, jf, dQ, aB, dR, jg, jh, ji, dS, dT, dU, dV int32
	var b1, jj, jk, dW, jl, ag, dX, jm, dY, aC, dZ, jn, jo, jp, d0, d1 int32
	var d2, d3, b2, jq, jr, d4, js, ah, d5, jt, d6, aD, d7, ju, jv, jw int32
	var d8, d9, ea, eb, b3, jx, jy, ec, jz, ai, ed, jA, ee, aE, ef, jB int32
	var jC, jD, eg, eh, ei, ej, jE, jF, E, jG, ek, jH, el, jI, jJ, aj int32
	var em, en, b4, eo, jK, jL, jM, ep, eq, jN, jO, F, jP, er, jQ, es int32
	var jR, jS, ak, et, eu, b5, ev, jT, jU, jV, ew, ex, jW, jX, G, jY int32
	var ey, jZ, ez, j0, j1, al, eA, eB, b6, eC, j2, j3, j4, eD, eE, j5 int32
	var j6, H, j7, eF, j8, eG, j9, ka, B, eH, eI, eJ, b7, kb, kc, I int32
	var eK, kd, eL, ke, eM, kf, kg, am, eN, eO, t, eP, eQ, eR, eS, eT int32
	var g, eU, eV, eW, aF, eX, h, eY, b8, eZ, kh, ki, c, e0, kj, kk int32
	var e1, e2, e3, p, b9, aP, kl, km, kn, ko, C, kp, kq, kr, ks, kt int32
	var e4, ku, kv, e5, e6, e7, ca, aQ, kw, kx, ky, kz, J, kA, kB, kC int32
	var kD, e8, kE, kF, e9, fa, fb, cb, aR, kG, kH, kI, kJ, K, kK, kL int32
	var kM, kN, fc, kO, kP, fd, fe, ff, cc, aS, kQ, kR, kS, kT, L, kU int32
	var kV, kW, kX, fg, kY, kZ, fh, fi, fj, cd, aT, k0, k1, k2, k3, N int32
	var k4, k5, k6, k7, fk, k8, k9, fl, fm, fn, ce, aU, la, lb, lc, ld int32
	var O, le, lf, lg, lh, fo, li, lj, fp, fq, fr, cf, aV, lk, ll, lm int32
	var ln, P, lo, lp, lq, lr, fs, ls, lt, ft, fu, fv, cg, aW, lu, lv int32
	var lw, lx, Q, ly, lz, lA, lB, fw, lC, lD, fx, fy, fz, lE, lF, R int32
	var lG, fA, fB, fC, fD, lH, lI, lJ, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var ch, ci, lK, fM, lL, b, fN, aX, cj, lM, lN, lO, lP, S, lQ, lR int32
	var lS, lT, fO, lU, lV, fP, fQ, fR, fS, fT, br, aY, lW, lX, lY, lZ int32
	var T, l1, l2, l3, l4, fU, l5, l6, fV, fW, fX, fY, ck, bs, aZ, l7 int32
	var l8, l9, ma, aG, mb, cl, mc, md, an, fZ, f0, me, mf, mg, f1, mh int32
	var mi, f2, f3, f4, f5, f6, cm, a0, mj, mk, ml, mm, U, mn, mo, mp int32
	var mq, f7, mr, ms, f8, f9, ga, gb, gc, bt, a1, mt, mu, mv, mw, V int32
	var mx, my, mz, mA, gd, mB, mC, ge, gf, gg, gh, gi, bu, a2, mD, mE int32
	var mF, mG, W, mH, mI, mJ, mK, gj, mL, mM, gk, gl, gm, gn, gp, bv int32
	var a3, mN, mO, mP, mQ, X, mR, mS, mT, mU, gq, mV, mW, gr, gs, gt int32
	var gu, gv, cn, a4, mX, mY, mZ, m0, Y, m1, m2, m3, m4, gw, m5, m6 int32
	var gx, gy, gz, gA, gB, co, a5, m7, m8, m9, na, Z, nb, nc, nd, ne int32
	var gC, nf, ng, gD, gE, gF, gG, gH, cp, a6, nh, ni, nj, nk, aa, nl int32
	var nm, nn, no, gI, np, nq, gJ, gK, gL, gM, gN, cq, a7, nr, ns, nt int32
	var nu, D, nv, nw, cr, gO, nx, ny, nz, gP, nA, nB, gQ, gR, gS, gT int32
	var gU, nC, nD, gV, nE, ao, nF, gW, gX, nG, nH, nI, gY, gZ, g0, g1 int32
	var cs, a8, nJ, nK, nL, nM, A, nN, nO, nP, g2, g3, g4, nQ, nR, ab int32
	var nS, g5, nT, g6, nU, nV, ct, g7, g8, g9, ha, nW, nX, hb, hc, nY int32
	var nZ, n0, hd, he, bw, a9, n1, n2, n3, n4, z, n5, n6, n7, hf, hg int32
	var hh, n8, n9, ac, cu, oa, hi, ob, hj, oc, od, cv, hk, hl, hm, oe int32
	var of, hn, ho, og, oh, oi, hp, hq, aH, hr, hs, oj, ok, ol, ht, hu int32
	var bx, by, bz, hv, u, v, w, x, ba, bb, q, r, s, hw, ap, aq int32
	var ar, as, at, j, i, k, l, n, o, hx, hy, bc, bd, be, bf, bg int32
	var hz, hA, au, av, aw, ax, hB, hC, hD, hE, hF, hG, hH, om, on, oo int32
	var cw, cx, hI, hJ, hK, hL, hM, d, e, op, hN, oq, or, cy, hO, bA int32
	var os, hP, hQ, ot, ou, ov, ow, ox, oy, hR, cz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, kp, kq, kA, kK, kU, k4, le, lo, ly, lG, lQ, l1, mb, mn, mx
	_, _, _, _, _, _, _, _, _ = mH, mR, m1, nb, nl, nv, nF, nN, n5
	hS = m.G0
	f = hS - 256
	m.G0 = f
	hT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[119])))
	if cA == 0 {
		goto aA
	}
	if cA != l0 {
		goto aB
	}
	cz = 0
n:
	m.G0 = f + 256
	return cz
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB + 1
aC:
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[119]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[120]))) = bh
	bB = 0
	if bh != 0 {
		goto aD
	}
	d = bB
	e = 1
a:
	op = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[119])))
	if hN == 0 {
		goto aE
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[120])))
	if d^1|base.B2i32(or == 0) != 0 {
		bA = hN
		goto aF
	}
	cy = m.G1
	Fn11333(m, cy+23140, e, cy+1119)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[119])))
	if hO == 0 {
		goto f
	}
	bA = hO
aF:
	os = m.G1
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[119]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hP {
		goto f
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hQ
	if hQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
f:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[119])))
	if oy != 0 {
		goto aG
	}
	hR = -1
aH:
	cz = hR
	goto n
aB:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+118364)
	a = m.M
	cz = -1
	goto n
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cD + 1
aI:
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[121]))) = cF
	if cF == 0 {
		d = bB
		e = 1
		goto a
	}
	cG = m.G1
	cH = m.Env.PyImport_AddModuleRef(m, cG+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[122]))) = cH
	if cH == 0 {
		d = bB
		e = 1
		goto a
	}
	cI = 0
	bC = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[119])))
	hY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[121])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bC+104650, hY)
	a = m.M
	if !(cI <= hZ) {
		d = cI
		e = 1
		goto a
	}
	h0 = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bD&-65536 == 51314688 {
		goto aJ
	}
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(bD)>>(uint(cJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bE + 23145
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bE + 61061
	cK = f + 48
	h1 = m.Env.PyOS_snprintf(m, cK, int32(200), bE+91543, f+cJ)
	a = m.M
	cL = 1
	bF = 0
	h2 = m.Env.PyErr_WarnEx(m, bF, cK, cL)
	a = m.M
	if h2 < bF {
		d = bF
		e = cL
		goto a
	}
aJ:
	cM = 0
	h3 = m.G1
	cN = m.Env.PyTuple_New(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[123]))) = cN
	if cN == 0 {
		d = cM
		e = 1
		goto a
	}
	cO = 0
	cP = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, cP+123923, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[124]))) = cQ
	if cQ == 0 {
		d = cO
		e = 1
		goto a
	}
	cR = 0
	cS = m.G1
	cT = m.Env.PyUnicode_FromStringAndSize(m, cS+123923, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[125]))) = cT
	if cT == 0 {
		d = cR
		e = 1
		goto a
	}
	bG = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bG, int32(2939))
	a = m.M
	if y == bG {
		d = bG
		e = 1
		goto a
	}
	aI = y + 16
	cU = 0
	cV = cU
	bH = cU
aK:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+530096+bH))))
	ay = cV
	bi = h5 | 65280
	ad = bH + 1
aL:
	if bi&1 == 0 {
		goto aM
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+530096+ad))))
	*(*uint8)(unsafe.Add(a, uint32(aI+ay))) = uint8(h7)
	cW = 1
	bk = ay + cW
	bl = ad + cW
aN:
	if 2939 <= uint32(bk) {
		goto aO
	}
	if bi&512 == 0 {
		cV = bk
		bH = bl
		goto aK
	}
	ay = bk
	bi = int32(uint32(bi) >> 1)
	ad = bl
	goto aL
aO:
	if bl != 1767 {
		goto aP
	}
	bM = 0
	bN = bM
	bm = bM
	bO = bM
aQ:
	ib = m.G1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib+529328+bm))))
	c0 = ic & 63
	c1 = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aI+bN, c0, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bn
	if bn == c1 {
		bo = bn
		goto o
	}
	if uint32(bO) < 22 {
		bo = bn
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bo = id
o:
	if bo != 0 {
		goto aR
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	hM = 1
aS:
	d = 0
	e = hM
	goto a
aM:
	cX = ad + 2
	h8 = m.G1
	cY = h8 + 530096 + ad
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	bI = cZ & 255
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	if cZ <= -1 {
		goto aT
	}
	bJ = cX
	bj = aJ
	bK = bI
q:
	bL = bj + 3
	if bL == 0 {
		goto aU
	}
	base.MemoryCopy(m, aI+ay, aI+(ay-(bK+bj))+-3, bL)
aU:
	bk = bL + ay
	bl = bJ
	goto aN
aT:
	if !(base.I32_extend8_s(aJ) < 0) {
		bJ = cX
		bj = aJ & 31
		bK = aJ<<2&384 + bI
		goto q
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+530096+ad+2))))
	bJ = ad + 3
	bj = ia
	bK = aJ<<7&16256 + bI
	goto q
r:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = hK
	e = hL
	goto a
aP:
	om = m.G1
	on = m.G6
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+89834)
	a = m.M
	cw = 1
	cx = 0
	hI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hI {
		d = cx
		e = cw
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hJ
	if hJ != 0 {
		d = cx
		e = cw
		goto a
	}
	hK = cx
	hL = cw
	goto r
aV:
	bP = c4
	bp = -76
aW:
	c6 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+530016+bp+76))))
	c8 = m.Env.PyBytes_FromStringAndSize(m, aI+bP, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6+983780+bp+1016))) = c8
	if c8 != 0 {
		goto aX
	}
	bQ = 1
	bR = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		d = bR
		e = bQ
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da == 0 {
		hK = bR
		hL = bQ
		goto r
	}
	d = bR
	e = bQ
	goto a
aR:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+983780+bm+260))) = bo
	c4 = bN + c0
	c5 = bO + 1
	if c5 != 170 {
		bN = c4
		bm = bm + 4
		bO = c5
		goto aQ
	}
	goto aV
aY:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bS = 260
aZ:
	de = 1
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig+983780+bS)))
	ii = m.Env.PyObject_Hash(m, ih)
	a = m.M
	if ii == -1 {
		hM = de
		goto aS
	}
	df = bS + 4
	if df != 1016 {
		bS = df
		goto aZ
	}
	aK = 0
	ij = m.G1
	dg = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[126]))) = dg
	if dg == aK {
		d = aK
		e = de
		goto a
	}
	bT = 1
	ik = m.G1
	dh = m.Env.PyLong_FromLong(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[127]))) = dh
	if dh == 0 {
		d = aK
		e = bT
		goto a
	}
	il = m.G1
	di = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[128]))) = di
	if di == 0 {
		d = aK
		e = bT
		goto a
	}
	im = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = im
	dj = 1
	aL = m.Env.PyTuple_Pack(m, dj, f)
	a = m.M
	if aL == 0 {
		goto a0
	}
	dk = m.G1
	dl = Fn11308(m, 0, dk+847120, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[129]))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dm {
		bU = dl
		goto a1
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dn
	if dn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[129])))
	bU = io
a1:
	if bU != 0 {
		do = bU
		goto t
	}
a0:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto a3
	}
	d = dj
	e = 1
	goto a
aX:
	db = bp + 4
	if db != 0 {
		bP = bP + c7
		bp = db
		goto aW
	}
	goto aY
t:
	dp = m.G1
	dq = 0
	dr = Fn11308(m, do, dp+847208, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[130]))) = dr
	if dr == dq {
		goto a4
	}
	ds = m.G1
	dt = 0
	du = Fn11308(m, dt, ds+847228, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[131]))) = du
	if du != 0 {
		goto a5
	}
a4:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto d
	}
a5:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it != 0 {
		goto d
	}
	dv = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dv == 0 {
		goto i
	}
	iu = m.G1
	aM = m.Env.PyUnicode_FromStringAndSize(m, iu+112791, int32(9))
	a = m.M
	if aM == 0 {
		goto i
	}
	aN = m.Env.PyObject_GetItem(m, dv, aM)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if aN == 0 {
		goto i
	}
	dy = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if dy == -1 {
		goto i
	}
	iv = m.G1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[132]))) = dy
a6:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto d
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		goto d
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[133])))
	if iB == 0 {
		goto a7
	}
	bV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[119])))
	iD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[134])))
	iE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[135])))
	iF = m.Env.PyObject_SetAttr(m, iC, iD, iE)
	a = m.M
	if iF < 0 {
		goto d
	}
a7:
	bW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bW == 0 {
		goto d
	}
	iG = m.G1
	iH = m.Env.PyDict_GetItemString(m, bW, iG+23145)
	a = m.M
	if iH != 0 {
		goto a8
	}
	dC = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[119])))
	iJ = m.Env.PyDict_SetItemString(m, bW, dC+23145, iI)
	a = m.M
	if iJ < 0 {
		goto d
	}
a8:
	iK = Fn11309(m)
	a = m.M
	if iK < 0 {
		goto d
	}
	iL = Fn11310(m)
	a = m.M
	if iL < 0 {
		goto d
	}
	iM = Fn11311(m)
	a = m.M
	if iM < 0 {
		goto d
	}
	iN = Fn11312(m)
	a = m.M
	if iN < 0 {
		goto d
	}
	iO = Fn11313(m)
	a = m.M
	if iO < 0 {
		goto d
	}
	iP = Fn11314(m)
	a = m.M
	if iP < 0 {
		goto d
	}
	iQ = Fn11315(m)
	a = m.M
	if iQ < 0 {
		goto d
	}
	iR = Fn11316(m)
	a = m.M
	if iR < 0 {
		goto d
	}
	iS = Fn11317(m)
	a = m.M
	if iS < 0 {
		goto d
	}
	iT = Fn11318(m)
	a = m.M
	if iT < 0 {
		goto d
	}
	iU = Fn11319(m)
	a = m.M
	if iU < 0 {
		goto d
	}
	iV = Fn11320(m)
	a = m.M
	if iV < 0 {
		goto d
	}
	bX = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[120])))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[136])))
	iY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if iZ < 0 {
		goto d
	}
	aO = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[138])))
	bq = 0
	az = Fn11321(m, i1, bq, bq, bq, bq)
	a = m.M
	if az != 0 {
		goto a9
	}
	d = aO
	e = 3
	goto a
a3:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[129])))
	do = ir
	goto t
d:
	hH = 1
	d = hH
	e = hH
	goto a
i:
	dB = 1
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[132]))) = dB
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto a6
	}
	d = dB
	e = 1
	goto a
a9:
	bY = 0
	dD = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[120])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[138])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, az)
	a = m.M
	if bY <= i4 {
		goto ba
	}
	q = 3
	r = az
	s = bY
c:
	hw = 0
	ap = q
	aq = r
	ar = s
	as = hw
	at = hw
g:
	j = ap
	i = aq
	k = ar
	l = as
	n = at
	o = 0
b:
	hx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hx {
		goto w
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hy
	if hy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if k == 0 {
		au = j
		av = l
		aw = n
		ax = o
		goto j
	}
	bc = j
	bd = k
	be = l
	bf = n
	bg = o
x:
	hz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hz {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hA
	if hA != 0 {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	au = bc
	av = be
	aw = bf
	ax = bg
j:
	if av == 0 {
		goto k
	}
	hB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hB {
		goto k
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hC
	if hC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	if aw == 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto l
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if ax == 0 {
		d = aO
		e = au
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hF {
		d = aO
		e = au
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hG
	if hG != 0 {
		d = aO
		e = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aO
	e = au
	goto a
ba:
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	bZ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[140])))
	dG = 1
	i7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[141])))
	ae = Fn11321(m, i6, f+48, dG, i7, dG)
	a = m.M
	if ae == 0 {
		d = 1
		e = 5
		goto a
	}
	dH = 5
	i8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[139])))
	aA = Fn11322(m, ae, dI)
	a = m.M
	if aA == 0 {
		q = dH
		r = ae
		s = bY
		goto c
	}
	dJ = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[120])))
	jb = m.Env.PyDict_SetItem(m, ja, dI, aA)
	a = m.M
	if !(dJ <= jb) {
		ap = dH
		aq = ae
		ar = aA
		as = dJ
		at = 0
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	b0 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
	dO = 1
	je = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[141])))
	af = Fn11321(m, jd, f+48, dO, je, dO)
	a = m.M
	if af == 0 {
		d = 1
		e = 6
		goto a
	}
	dP = 6
	jf = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[142])))
	aB = Fn11322(m, af, dQ)
	a = m.M
	if aB == 0 {
		ba = dP
		bb = af
		goto h
	}
	dR = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[120])))
	ji = m.Env.PyDict_SetItem(m, jh, dQ, aB)
	a = m.M
	if ji < dR {
		u = dP
		v = af
		w = aB
		x = dR
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	b1 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[140])))
	dW = 1
	jl = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[141])))
	ag = Fn11321(m, jk, f+48, dW, jl, dW)
	a = m.M
	if ag != 0 {
		goto bb
	}
	d = 1
	e = 7
	goto a
h:
	q = ba
	r = bb
	s = 0
	goto c
e:
	ap = u
	aq = v
	ar = w
	as = x
	at = 0
	goto g
bb:
	dX = 7
	jm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[143])))
	aC = Fn11322(m, ag, dY)
	a = m.M
	if aC == 0 {
		ba = dX
		bb = ag
		goto h
	}
	dZ = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[120])))
	jp = m.Env.PyDict_SetItem(m, jo, dY, aC)
	a = m.M
	if jp < dZ {
		u = dX
		v = ag
		w = aC
		x = dZ
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto D
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d2 {
		goto E
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d3
	if d3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	b2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[140])))
	d4 = 1
	js = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[141])))
	ah = Fn11321(m, jr, f+48, d4, js, d4)
	a = m.M
	if ah == 0 {
		d = 1
		e = 8
		goto a
	}
	d5 = 8
	jt = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[144])))
	aD = Fn11322(m, ah, d6)
	a = m.M
	if aD == 0 {
		ba = d5
		bb = ah
		goto h
	}
	d7 = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[120])))
	jw = m.Env.PyDict_SetItem(m, jv, d6, aD)
	a = m.M
	if jw < d7 {
		u = d5
		v = ah
		w = aD
		x = d7
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	b3 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[146])))
	ec = 1
	jz = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[147])))
	ai = Fn11321(m, jy, f+48, ec, jz, ec)
	a = m.M
	if ai == 0 {
		d = 1
		e = 9
		goto a
	}
	ed = 9
	jA = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[145])))
	aE = Fn11322(m, ai, ee)
	a = m.M
	if aE == 0 {
		ba = ed
		bb = ai
		goto h
	}
	ef = 0
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[120])))
	jD = m.Env.PyDict_SetItem(m, jC, ee, aE)
	a = m.M
	if jD < ef {
		u = ed
		v = ai
		w = aE
		x = ef
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[138])))
	E = Fn11323(m, jF)
	a = m.M
	if E == 0 {
		d = 1
		e = 12
		goto a
	}
	jG = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[148])))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if el == 0 {
		goto bc
	}
	jI = m.T0[el].(func(*base.Module, int32, int32) int32)(m, E, ek)
	a = m.M
	aj = jI
bd:
	if aj != 0 {
		goto be
	}
	q = 12
	r = E
	s = 0
	goto c
bc:
	jJ = m.Env.PyObject_GetAttr(m, E, ek)
	a = m.M
	aj = jJ
	goto bd
be:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	b4 = 0
	eo = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[120])))
	jL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[148])))
	jM = m.Env.PyDict_SetItem(m, jK, jL, aj)
	a = m.M
	if b4 <= jM {
		goto bf
	}
	bx = 12
	by = aj
	bz = b4
m:
	hv = 0
	bc = bx
	bd = by
	be = bz
	bf = hv
	bg = hv
	goto x
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[138])))
	F = Fn11323(m, jO)
	a = m.M
	if F == 0 {
		d = 1
		e = 13
		goto a
	}
	jP = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[149])))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if es == 0 {
		goto bg
	}
	jR = m.T0[es].(func(*base.Module, int32, int32) int32)(m, F, er)
	a = m.M
	ak = jR
bh:
	if ak != 0 {
		goto bi
	}
	bx = 13
	by = F
	bz = b4
	goto m
bg:
	jS = m.Env.PyObject_GetAttr(m, F, er)
	a = m.M
	ak = jS
	goto bh
bi:
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	b5 = 0
	ev = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[120])))
	jU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[149])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, ak)
	a = m.M
	if !(b5 <= jV) {
		q = 13
		r = ak
		s = b5
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[138])))
	G = Fn11323(m, jX)
	a = m.M
	if G == 0 {
		d = 1
		e = 14
		goto a
	}
	jY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[150])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ez == 0 {
		goto bj
	}
	j0 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, G, ey)
	a = m.M
	al = j0
bk:
	if al != 0 {
		goto bl
	}
	q = 14
	r = G
	s = b5
	goto c
bj:
	j1 = m.Env.PyObject_GetAttr(m, G, ey)
	a = m.M
	al = j1
	goto bk
bl:
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	b6 = 0
	eC = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[120])))
	j3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[150])))
	j4 = m.Env.PyDict_SetItem(m, j2, j3, al)
	a = m.M
	if !(b6 <= j4) {
		bx = 14
		by = al
		bz = b6
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[143])))
	H = Fn11323(m, j6)
	a = m.M
	if H == 0 {
		d = 1
		e = 17
		goto a
	}
	j7 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[151])))
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eG == 0 {
		goto bm
	}
	j9 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, H, eF)
	a = m.M
	B = j9
bn:
	if B != 0 {
		goto bo
	}
	bx = 17
	by = H
	bz = b6
	goto m
bm:
	ka = m.Env.PyObject_GetAttr(m, H, eF)
	a = m.M
	B = ka
	goto bn
bo:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	eJ = 18
	b7 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[142])))
	I = Fn11323(m, kc)
	a = m.M
	if I == 0 {
		eK = 0
		ap = eJ
		aq = B
		ar = eK
		as = eK
		at = b7
		goto g
	}
	kd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[152])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eM == 0 {
		goto bp
	}
	kf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, I, eL)
	a = m.M
	am = kf
bq:
	if am != 0 {
		goto br
	}
	ap = eJ
	aq = B
	ar = I
	as = 0
	at = b7
	goto g
bp:
	kg = m.Env.PyObject_GetAttr(m, I, eL)
	a = m.M
	am = kg
	goto bq
br:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		goto Q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	t = m.Env.PyTuple_FromArray(m, f+48, int32(2))
	a = m.M
	if t == 0 {
		ap = 17
		aq = B
		ar = 0
		as = am
		at = b7
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eT + 1
bs:
	g = Fn11324(m, t)
	a = m.M
	if g == 0 {
		eU = 0
		bc = 17
		bd = t
		be = t
		bf = eU
		bg = eU
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aF = 17
	eX = 0
	h = Fn11325(m, g)
	a = m.M
	if h == 0 {
		eY = 0
		j = aF
		i = g
		k = t
		l = eY
		n = eY
		o = eX
		goto b
	}
	b8 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[153])))
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[154])))
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[155])))
	c = Fn11326(m, h, g, eZ, eZ, kh, ki)
	a = m.M
	if c == 0 {
		j = aF
		i = g
		k = t
		l = h
		n = 0
		o = eX
		goto b
	}
	if g == t {
		goto bt
	}
	e0 = 0
	kj = m.G1
	kk = m.Env.PyDict_SetItemString(m, c, kj+104743, t)
	a = m.M
	if kk < e0 {
		j = aF
		i = g
		k = t
		l = h
		n = c
		o = e0
		goto b
	}
bt:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	e3 = 0
	p = m.Env.PyList_New(m, e3)
	a = m.M
	if p == 0 {
		j = aF
		i = g
		k = 0
		l = h
		n = c
		o = e3
		goto b
	}
	b9 = 0
	aP = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[156])))
	km = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[154])))
	kn = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[120])))
	ko = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[157])))
	C = Fn11327(m, aP+846784, b9, kl, b9, km, kn, ko)
	a = m.M
	if C == 0 {
		j = 21
		i = g
		k = p
		l = h
		n = c
		o = b9
		goto b
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kq = m.Env.PyList_Append(m, p, C)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G9
	kt = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[158])))
	if kr != ks {
		goto bu
	}
	ku = m.Env.PyDict_SetItem(m, c, e4, C)
	a = m.M
	e5 = ku
bv:
	if 0 <= e5 {
		goto bw
	}
	j = 21
	i = g
	k = p
	l = h
	n = c
	o = C
	goto b
bu:
	kv = m.Env.PyObject_SetItem(m, c, e4, C)
	a = m.M
	e5 = kv
	goto bv
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	ca = 0
	aQ = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[159])))
	kx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[154])))
	ky = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
	kz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
	J = Fn11327(m, aQ+846800, ca, kw, ca, kx, ky, kz)
	a = m.M
	if J == 0 {
		j = 30
		i = g
		k = p
		l = h
		n = c
		o = ca
		goto b
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kC = m.G9
	kD = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[161])))
	if kB != kC {
		goto bx
	}
	kE = m.Env.PyDict_SetItem(m, c, e8, J)
	a = m.M
	e9 = kE
by:
	if 0 <= e9 {
		goto bz
	}
	j = 30
	i = g
	k = p
	l = h
	n = c
	o = J
	goto b
bx:
	kF = m.Env.PyObject_SetItem(m, c, e8, J)
	a = m.M
	e9 = kF
	goto by
bz:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cb = 0
	aR = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[162])))
	kH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	kI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[120])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[163])))
	K = Fn11327(m, aR+846816, cb, kG, cb, kH, kI, kJ)
	a = m.M
	if K == 0 {
		j = 40
		i = g
		k = p
		l = h
		n = c
		o = cb
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = m.G9
	kN = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[164])))
	if kL != kM {
		goto bA
	}
	kO = m.Env.PyDict_SetItem(m, c, fc, K)
	a = m.M
	fd = kO
bB:
	if 0 <= fd {
		goto bC
	}
	j = 40
	i = g
	k = p
	l = h
	n = c
	o = K
	goto b
bA:
	kP = m.Env.PyObject_SetItem(m, c, fc, K)
	a = m.M
	fd = kP
	goto bB
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto X
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cc = 0
	aS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[165])))
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[154])))
	kS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[120])))
	kT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[166])))
	L = Fn11327(m, aS+846832, cc, kQ, cc, kR, kS, kT)
	a = m.M
	if L == 0 {
		j = 64
		i = g
		k = p
		l = h
		n = c
		o = cc
		goto b
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kW = m.G9
	kX = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[167])))
	if kV != kW {
		goto bD
	}
	kY = m.Env.PyDict_SetItem(m, c, fg, L)
	a = m.M
	fh = kY
bE:
	if 0 <= fh {
		goto bF
	}
	j = 64
	i = g
	k = p
	l = h
	n = c
	o = L
	goto b
bD:
	kZ = m.Env.PyObject_SetItem(m, c, fg, L)
	a = m.M
	fh = kZ
	goto bE
bF:
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cd = 0
	aT = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[168])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[154])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[120])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[169])))
	N = Fn11327(m, aT+846848, cd, k0, cd, k1, k2, k3)
	a = m.M
	if N == 0 {
		j = 74
		i = g
		k = p
		l = h
		n = c
		o = cd
		goto b
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k6 = m.G9
	k7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[170])))
	if k5 != k6 {
		goto bG
	}
	k8 = m.Env.PyDict_SetItem(m, c, fk, N)
	a = m.M
	fl = k8
bH:
	if 0 <= fl {
		goto bI
	}
	j = 74
	i = g
	k = p
	l = h
	n = c
	o = N
	goto b
bG:
	k9 = m.Env.PyObject_SetItem(m, c, fk, N)
	a = m.M
	fl = k9
	goto bH
bI:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ce = 0
	aU = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[171])))
	lb = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[154])))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[120])))
	ld = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[172])))
	O = Fn11327(m, aU+846864, ce, la, ce, lb, lc, ld)
	a = m.M
	if O == 0 {
		j = 104
		i = g
		k = p
		l = h
		n = c
		o = ce
		goto b
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lg = m.G9
	lh = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[173])))
	if lf != lg {
		goto bJ
	}
	li = m.Env.PyDict_SetItem(m, c, fo, O)
	a = m.M
	fp = li
bK:
	if 0 <= fp {
		goto bL
	}
	j = 104
	i = g
	k = p
	l = h
	n = c
	o = O
	goto b
bJ:
	lj = m.Env.PyObject_SetItem(m, c, fo, O)
	a = m.M
	fp = lj
	goto bK
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	cf = 0
	aV = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[174])))
	ll = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[154])))
	lm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[120])))
	ln = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[175])))
	P = Fn11327(m, aV+846880, cf, lk, cf, ll, lm, ln)
	a = m.M
	if P == 0 {
		j = 108
		i = g
		k = p
		l = h
		n = c
		o = cf
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G9
	lr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[176])))
	if lp != lq {
		goto bM
	}
	ls = m.Env.PyDict_SetItem(m, c, fs, P)
	a = m.M
	ft = ls
bN:
	if 0 <= ft {
		goto bO
	}
	j = 108
	i = g
	k = p
	l = h
	n = c
	o = P
	goto b
bM:
	lt = m.Env.PyObject_SetItem(m, c, fs, P)
	a = m.M
	ft = lt
	goto bN
bO:
	fu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	cg = 0
	aW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[177])))
	lv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[154])))
	lw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[120])))
	lx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[178])))
	Q = Fn11327(m, aW+846896, cg, lu, cg, lv, lw, lx)
	a = m.M
	if Q == 0 {
		j = 113
		i = g
		k = p
		l = h
		n = c
		o = cg
		goto b
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lA = m.G9
	lB = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[179])))
	if lz != lA {
		goto bP
	}
	lC = m.Env.PyDict_SetItem(m, c, fw, Q)
	a = m.M
	fx = lC
bQ:
	if 0 <= fx {
		goto bR
	}
	j = 113
	i = g
	k = p
	l = h
	n = c
	o = Q
	goto b
bP:
	lD = m.Env.PyObject_SetItem(m, c, fw, Q)
	a = m.M
	fx = lD
	goto bQ
bR:
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto ac
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[153])))
	R = Fn11328(m, h, lF, g, c)
	a = m.M
	if R == 0 {
		ap = aF
		aq = g
		ar = p
		as = h
		at = c
		goto g
	}
	lG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	Fn11329(m, p, R)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	fC = 0
	fD = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[120])))
	lI = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[153])))
	lJ = m.Env.PyDict_SetItem(m, lH, lI, R)
	a = m.M
	if lJ < fC {
		j = aF
		i = g
		k = fC
		l = h
		n = c
		o = R
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto ae
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto af
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fI {
		goto ag
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fJ
	if fJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	ch = 0
	ci = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[123])))
	fM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[180])))
	lL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[154])))
	b = Fn11326(m, ch, lK, fM, fM, lL, ch)
	a = m.M
	if b == 0 {
		d = 1
		e = 118
		goto a
	}
	fN = 119
	aX = m.G1
	cj = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	lN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[154])))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[120])))
	lP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[182])))
	S = Fn11327(m, aX+846912, cj, lM, cj, lN, lO, lP)
	a = m.M
	if S == cj {
		q = fN
		r = b
		s = ch
		goto c
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lS = m.G9
	lT = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[158])))
	if lR != lS {
		goto bS
	}
	lU = m.Env.PyDict_SetItem(m, b, fO, S)
	a = m.M
	fP = lU
bT:
	fQ = 0
	if fP < fQ {
		u = fN
		v = b
		w = fQ
		x = S
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	fT = 128
	br = 0
	aY = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	lX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[154])))
	lY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[120])))
	lZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[184])))
	T = Fn11327(m, aY+846928, br, lW, br, lX, lY, lZ)
	a = m.M
	if T == br {
		q = fT
		r = b
		s = br
		goto c
	}
	l1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l3 = m.G9
	l4 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[161])))
	if l2 != l3 {
		goto bU
	}
	l5 = m.Env.PyDict_SetItem(m, b, fU, T)
	a = m.M
	fV = l5
bV:
	fW = 0
	if fV < fW {
		u = fT
		v = b
		w = fW
		x = T
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	ck = 131
	bs = 0
	aZ = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[120])))
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[186])))
	aG = Fn11327(m, aZ+846944, bs, l7, bs, l8, l9, ma)
	a = m.M
	if aG == bs {
		q = ck
		r = b
		s = bs
		goto c
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aG
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cl
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[187])))
	an = Fn11330(m, md, f+52, -2147483647, cl)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fZ {
		goto ak
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f0
	if f0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if an == 0 {
		q = ck
		r = b
		s = cl
		goto c
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mf = m.G9
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[188])))
	if me != mf {
		goto bW
	}
	mh = m.Env.PyDict_SetItem(m, b, f1, an)
	a = m.M
	f2 = mh
bX:
	f3 = 0
	if f2 < f3 {
		u = ck
		v = b
		w = f3
		x = an
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f4 {
		goto al
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f5
	if f5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	f6 = 135
	cm = 0
	a0 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[189])))
	mk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[154])))
	ml = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[120])))
	mm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[190])))
	U = Fn11327(m, a0+846960, 8, mj, cm, mk, ml, mm)
	a = m.M
	if U == cm {
		q = f6
		r = b
		s = cm
		goto c
	}
	mn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mp = m.G9
	mq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[191])))
	if mo != mp {
		goto bY
	}
	mr = m.Env.PyDict_SetItem(m, b, f7, U)
	a = m.M
	f8 = mr
bZ:
	f9 = 0
	if f8 < f9 {
		u = f6
		v = b
		w = f9
		x = U
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto am
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	gc = 139
	bt = 0
	a1 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[192])))
	mu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[154])))
	mv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[120])))
	mw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[193])))
	V = Fn11327(m, a1+846976, bt, mt, bt, mu, mv, mw)
	a = m.M
	if V == bt {
		q = gc
		r = b
		s = bt
		goto c
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mz = m.G9
	mA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[194])))
	if my != mz {
		goto b0
	}
	mB = m.Env.PyDict_SetItem(m, b, gd, V)
	a = m.M
	ge = mB
b1:
	gf = 0
	if ge < gf {
		u = gc
		v = b
		w = gf
		x = V
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto an
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	gi = 142
	bu = 0
	a2 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[195])))
	mE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[154])))
	mF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[120])))
	mG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[196])))
	W = Fn11327(m, a2+846992, bu, mD, bu, mE, mF, mG)
	a = m.M
	if W == bu {
		q = gi
		r = b
		s = bu
		goto c
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mJ = m.G9
	mK = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[197])))
	if mI != mJ {
		goto b2
	}
	mL = m.Env.PyDict_SetItem(m, b, gj, W)
	a = m.M
	gk = mL
b3:
	gl = 0
	if gk < gl {
		u = gi
		v = b
		w = gl
		x = W
		goto e
	}
	gm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gm {
		goto ao
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gn
	if gn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	gp = 145
	bv = 0
	a3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[198])))
	mO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[154])))
	mP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[120])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[199])))
	X = Fn11327(m, a3+847008, bv, mN, bv, mO, mP, mQ)
	a = m.M
	if X == bv {
		q = gp
		r = b
		s = bv
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mT = m.G9
	mU = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[200])))
	if mS != mT {
		goto b4
	}
	mV = m.Env.PyDict_SetItem(m, b, gq, X)
	a = m.M
	gr = mV
b5:
	gs = 0
	if gr < gs {
		u = gp
		v = b
		w = gs
		x = X
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	gv = 148
	cn = 0
	a4 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[201])))
	mY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[154])))
	mZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120])))
	m0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[202])))
	Y = Fn11327(m, a4+847024, 8, mX, cn, mY, mZ, m0)
	a = m.M
	if Y == cn {
		q = gv
		r = b
		s = cn
		goto c
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m3 = m.G9
	m4 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[203])))
	if m2 != m3 {
		goto b6
	}
	m5 = m.Env.PyDict_SetItem(m, b, gw, Y)
	a = m.M
	gx = m5
b7:
	gy = 0
	if gx < gy {
		u = gv
		v = b
		w = gy
		x = Y
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto aq
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	gB = 168
	co = 0
	a5 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[204])))
	m8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[154])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[120])))
	na = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[205])))
	Z = Fn11327(m, a5+847040, 8, m7, co, m8, m9, na)
	a = m.M
	if Z == co {
		q = gB
		r = b
		s = co
		goto c
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G9
	ne = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[206])))
	if nc != nd {
		goto b8
	}
	nf = m.Env.PyDict_SetItem(m, b, gC, Z)
	a = m.M
	gD = nf
b9:
	gE = 0
	if gD < gE {
		u = gB
		v = b
		w = gE
		x = Z
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto ar
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	gH = 171
	cp = 0
	a6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[207])))
	ni = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
	nj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[120])))
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[208])))
	aa = Fn11327(m, a6+847056, 8, nh, cp, ni, nj, nk)
	a = m.M
	if aa == cp {
		q = gH
		r = b
		s = cp
		goto c
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nn = m.G9
	no = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[209])))
	if nm != nn {
		goto ca
	}
	np = m.Env.PyDict_SetItem(m, b, gI, aa)
	a = m.M
	gJ = np
cb:
	gK = 0
	if gJ < gK {
		u = gH
		v = b
		w = gK
		x = aa
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	gN = 188
	cq = 0
	a7 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[210])))
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[154])))
	nt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[120])))
	nu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[211])))
	D = Fn11327(m, a7+847072, 8, nr, cq, ns, nt, nu)
	a = m.M
	if D == cq {
		q = gN
		r = b
		s = cq
		goto c
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	nw = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = cr
	gO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO + 1
cc:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ny = m.G9
	nz = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[213])))
	if nx != ny {
		goto cd
	}
	nA = m.Env.PyDict_SetItem(m, b, gP, D)
	a = m.M
	gQ = nA
ce:
	gR = 0
	if gQ < gR {
		u = gN
		v = b
		w = gR
		x = D
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	gU = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[123])))
	nD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[180])))
	gV = 118
	nE = m.G8
	ao = Fn11328(m, nE, nD, nC, b)
	a = m.M
	if ao == 0 {
		ba = gV
		bb = b
		goto h
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gW = 0
	gX = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[120])))
	nH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[180])))
	nI = m.Env.PyDict_SetItem(m, nG, nH, ao)
	a = m.M
	if nI < gW {
		u = gV
		v = b
		w = gW
		x = ao
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto au
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g0 {
		goto av
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	if g1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	cs = 0
	a8 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[214])))
	nK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[154])))
	nL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[120])))
	nM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[215])))
	A = Fn11327(m, a8+847088, 8, nJ, cs, nK, nL, nM)
	a = m.M
	if A != 0 {
		goto cf
	}
	d = 1
	e = 206
	goto a
bS:
	lV = m.Env.PyObject_SetItem(m, b, fO, S)
	a = m.M
	fP = lV
	goto bT
bU:
	l6 = m.Env.PyObject_SetItem(m, b, fU, T)
	a = m.M
	fV = l6
	goto bV
bW:
	mi = m.Env.PyObject_SetItem(m, b, f1, an)
	a = m.M
	f2 = mi
	goto bX
bY:
	ms = m.Env.PyObject_SetItem(m, b, f7, U)
	a = m.M
	f8 = ms
	goto bZ
b0:
	mC = m.Env.PyObject_SetItem(m, b, gd, V)
	a = m.M
	ge = mC
	goto b1
b2:
	mM = m.Env.PyObject_SetItem(m, b, gj, W)
	a = m.M
	gk = mM
	goto b3
b4:
	mW = m.Env.PyObject_SetItem(m, b, gq, X)
	a = m.M
	gr = mW
	goto b5
b6:
	m6 = m.Env.PyObject_SetItem(m, b, gw, Y)
	a = m.M
	gx = m6
	goto b7
b8:
	ng = m.Env.PyObject_SetItem(m, b, gC, Z)
	a = m.M
	gD = ng
	goto b9
ca:
	nq = m.Env.PyObject_SetItem(m, b, gI, aa)
	a = m.M
	gJ = nq
	goto cb
cd:
	nB = m.Env.PyObject_SetItem(m, b, gP, D)
	a = m.M
	gQ = nB
	goto ce
cf:
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[216])))
	g2 = 0
	g3 = m.Env.PyObject_CallObject(m, nP, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = g3
	g4 = 206
	if g3 == g2 {
		q = g4
		r = A
		s = cs
		goto c
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[143])))
	ab = Fn11323(m, nR)
	a = m.M
	if ab != 0 {
		goto cg
	}
	g7 = 0
ch:
	g8 = 0
	j = 207
	i = A
	k = cs
	l = g7
	n = g8
	o = g8
	goto b
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g9 {
		goto aw
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ha
	if ha != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	nW = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = ct
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = nX + 6992
	hb = 0
	hc = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[120])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[214])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, A)
	a = m.M
	if n0 < hb {
		q = g4
		r = A
		s = hb
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hd {
		goto ax
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = he
	if he != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	bw = 0
	a9 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[217])))
	n2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[154])))
	n3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	n4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[218])))
	z = Fn11327(m, a9+847104, 8, n1, bw, n2, n3, n4)
	a = m.M
	if z != 0 {
		goto cj
	}
	d = 1
	e = 218
	goto a
cg:
	nS = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[219])))
	nT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if g6 == 0 {
		goto ck
	}
	nU = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, ab, g5)
	a = m.M
	ct = nU
cl:
	if ct != 0 {
		goto ci
	}
	g7 = ab
	goto ch
ck:
	nV = m.Env.PyObject_GetAttr(m, ab, g5)
	a = m.M
	ct = nV
	goto cl
cj:
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[216])))
	hf = 0
	hg = m.Env.PyObject_CallObject(m, n7, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = hg
	hh = 218
	if hg == hf {
		q = hh
		r = z
		s = bw
		goto c
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[143])))
	ac = Fn11323(m, n9)
	a = m.M
	if ac == 0 {
		cu = 0
		j = 219
		i = z
		k = bw
		l = cu
		n = cu
		o = cu
		goto b
	}
	oa = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[219])))
	ob = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hj == 0 {
		goto cm
	}
	oc = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, ac, hi)
	a = m.M
	cv = oc
cn:
	if cv != 0 {
		goto co
	}
	hk = 0
	j = 219
	i = z
	k = bw
	l = hk
	n = hk
	o = ac
	goto b
cm:
	od = m.Env.PyObject_GetAttr(m, ac, hi)
	a = m.M
	cv = od
	goto cn
co:
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hl {
		goto ay
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hm
	if hm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	oe = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(oe)+8)) = cv
	of = m.G2
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = of + 6993
	hn = 0
	ho = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[120])))
	oh = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[217])))
	oi = m.Env.PyDict_SetItem(m, og, oh, z)
	a = m.M
	if oi < hn {
		q = hh
		r = z
		s = hn
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto az
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		goto d
	}
	hr = 0
	hs = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[120])))
	ok = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[220])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aH)
	a = m.M
	if !(hr <= ol) {
		q = 1
		r = aH
		s = hr
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ht {
		goto f
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hu
	if hu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
aE:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot != 0 {
		goto f
	}
	ou = m.G1
	ov = m.G3
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	m.Env.PyErr_SetString(m, ow, ou+23140)
	a = m.M
	goto f
aG:
	hR = 0
	goto aH
}
